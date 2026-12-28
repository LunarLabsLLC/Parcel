package objects

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

const cleanupBatch = 100

func enqueueCleanup(ctx context.Context, tx pgx.Tx, storageKey string, storageUploadID *string, notBefore time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO storage_cleanup (storage_key, storage_upload_id, not_before) VALUES ($1, $2, $3)
		ON CONFLICT (storage_key) DO UPDATE SET not_before = EXCLUDED.not_before,
			storage_upload_id = coalesce(EXCLUDED.storage_upload_id, storage_cleanup.storage_upload_id)`,
		storageKey, storageUploadID, notBefore)
	if err != nil {
		return fmt.Errorf("queue storage cleanup: %w", err)
	}
	return nil
}

func releaseLease(ctx context.Context, tx pgx.Tx, storageKey string) error {
	released, err := tx.Exec(ctx, `DELETE FROM storage_cleanup WHERE storage_key = $1 AND attempts = 0`, storageKey)
	if err != nil {
		return fmt.Errorf("release storage lease: %w", err)
	}
	if released.RowsAffected() == 0 {
		return errors.New("upload outlived its storage lease")
	}
	return nil
}

func (s *Service) discard(ctx context.Context, storageKey string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	if _, err := s.pool.Exec(ctx, `UPDATE storage_cleanup SET not_before = now() WHERE storage_key = $1`, storageKey); err != nil {
		s.log.WarnContext(ctx, "failed upload stays leased until its lease ends", "error", err)
	}
}

func (s *Service) CleanUp(ctx context.Context) error {
	for {
		n, err := s.cleanBatch(ctx)
		if err != nil || n < cleanupBatch {
			return err
		}
	}
}

func (s *Service) cleanBatch(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `
		UPDATE storage_cleanup SET attempts = attempts + 1, not_before = now() + least(attempts + 1, 60) * interval '5 minutes'
		WHERE storage_key IN (
			SELECT storage_key FROM storage_cleanup WHERE not_before <= now()
			ORDER BY not_before LIMIT $1 FOR UPDATE SKIP LOCKED
		)
		RETURNING storage_key, storage_upload_id, not_before`, cleanupBatch)
	if err != nil {
		return 0, fmt.Errorf("claim storage cleanup: %w", err)
	}
	type item struct {
		StorageKey string
		UploadID   *string
		NotBefore  time.Time
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[item])
	if err != nil {
		return 0, fmt.Errorf("claim storage cleanup: %w", err)
	}
	for _, it := range items {
		if err := s.erase(ctx, it.StorageKey, it.UploadID); err != nil {
			s.log.WarnContext(ctx, "storage cleanup failed and will be retried", "storage_key", it.StorageKey, "error", err)
			if _, err := s.pool.Exec(ctx, `UPDATE storage_cleanup SET last_error = $2 WHERE storage_key = $1`, it.StorageKey, err.Error()); err != nil {
				return 0, fmt.Errorf("record cleanup failure: %w", err)
			}
			continue
		}
		if _, err := s.pool.Exec(ctx, `DELETE FROM storage_cleanup WHERE storage_key = $1 AND not_before = $2`, it.StorageKey, it.NotBefore); err != nil {
			return 0, fmt.Errorf("finish storage cleanup: %w", err)
		}
	}
	return len(items), nil
}

func (s *Service) erase(ctx context.Context, storageKey string, uploadID *string) error {
	if uploadID != nil {
		if err := s.driver.AbortMultipart(ctx, storageKey, *uploadID); err != nil {
			return err
		}
	}
	var referenced bool
	if err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM objects WHERE storage_key = $1)
			OR EXISTS (SELECT 1 FROM moderation_cases WHERE storage_key = $1 AND detached_at IS NOT NULL AND content_deleted_at IS NULL)`, storageKey).Scan(&referenced); err != nil {
		return fmt.Errorf("check references: %w", err)
	}
	if referenced && uploadID != nil {
		return nil
	}
	if referenced {
		return errors.New("stored object is still referenced")
	}
	return s.driver.Delete(ctx, storageKey)
}

func retire(ctx context.Context, tx pgx.Tx, storageKey string) error {
	kept, err := cases.Detach(ctx, tx, storageKey)
	if err != nil || kept {
		return err
	}
	return enqueueCleanup(ctx, tx, storageKey, nil, time.Now().Add(replaceGrace))
}

func (s *Service) ExpireEvidence(ctx context.Context) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		expired, err := cases.Expire(ctx, tx)
		if err != nil {
			return err
		}
		for _, storageKey := range expired {
			if err := enqueueCleanup(ctx, tx, storageKey, nil, time.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) ExpireMultipart(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT id::text, bucket_id::text FROM multipart_uploads WHERE expires_at <= now() ORDER BY expires_at LIMIT 1000`)
	if err != nil {
		return fmt.Errorf("find expired uploads: %w", err)
	}
	type expired struct{ ID, BucketID string }
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[expired])
	if err != nil {
		return fmt.Errorf("find expired uploads: %w", err)
	}
	for _, e := range found {
		err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			if err := buckets.Lock(ctx, tx, e.BucketID); err != nil {
				return err
			}
			upload, err := oneUpload(tx.Query(ctx, `SELECT `+uploadColumns+` FROM multipart_uploads m WHERE m.id = $1 FOR UPDATE`, e.ID))
			if err != nil {
				return err
			}
			freed, err := dropUpload(ctx, tx, upload)
			if err != nil {
				return err
			}
			return buckets.AdjustUsage(ctx, tx, e.BucketID, buckets.Usage{Reserved: -freed})
		})
		if err != nil {
			s.log.WarnContext(ctx, "could not expire multipart upload", "upload_id", e.ID, "error", err)
		}
	}
	return nil
}
