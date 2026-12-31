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
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	cleanupBatch = 100

	inUseRetry   = 2 * time.Minute
	readersLeave = 55 * time.Minute

	slowestReader = 64 << 10
)

type leftover struct {
	storageKey  string
	uploadID    *string
	reservation string
	bytes       int64
	notBefore   time.Time
}

func enqueueCleanup(ctx context.Context, db database.Querier, loc Location, l leftover) (deleting int64, err error) {
	err = db.QueryRow(ctx, `
		WITH before AS (SELECT bytes FROM storage_cleanup WHERE storage_key = $1 AND reservation_id IS NULL)
		INSERT INTO storage_cleanup (storage_key, storage_upload_id, not_before, bytes, organization_id, project_id, bucket_id, reservation_id)
		VALUES ($1, $2, $3, $4, nullif($5, '')::uuid, nullif($6, '')::uuid, nullif($7, '')::uuid, nullif($8, '')::uuid)
		ON CONFLICT (storage_key) DO UPDATE SET not_before = EXCLUDED.not_before, bytes = EXCLUDED.bytes, created_at = now(),
			organization_id = EXCLUDED.organization_id, project_id = EXCLUDED.project_id, bucket_id = EXCLUDED.bucket_id, reservation_id = EXCLUDED.reservation_id,
			storage_upload_id = coalesce(EXCLUDED.storage_upload_id, storage_cleanup.storage_upload_id)
		RETURNING CASE WHEN reservation_id IS NULL THEN bytes ELSE 0 END - coalesce((SELECT bytes FROM before), 0)`,
		l.storageKey, l.uploadID, l.notBefore, l.bytes, loc.OrgID, loc.ProjectID, loc.BucketID, l.reservation).Scan(&deleting)
	if err != nil {
		return 0, fmt.Errorf("queue storage cleanup: %w", err)
	}
	return deleting, nil
}

func (s *Service) countUnpublished(ctx context.Context, storageKey string, bytes int64) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	if _, err := s.pool.Exec(ctx, `UPDATE storage_cleanup SET bytes = $2 WHERE storage_key = $1 AND reservation_id IS NOT NULL`, storageKey, bytes); err != nil {
		return fmt.Errorf("record the size of a stored file: %w", err)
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

type place struct{ OrgID, ProjectID, BucketID string }

type cleanup struct {
	StorageKey string
	UploadID   *string
	NotBefore  time.Time
	place
	CutReaders bool
}

func (s *Service) CleanUp(ctx context.Context) error {
	var unfinished error
	for {
		n, err := s.cleanBatch(ctx)
		if unfinished == nil {
			unfinished = err
		}
		if n < cleanupBatch {
			return unfinished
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
		RETURNING storage_key, storage_upload_id, not_before, coalesce(organization_id::text, ''), coalesce(project_id::text, ''), coalesce(bucket_id::text, ''),
			created_at <= now() - least($2::interval, $3::interval + bytes / $4 * interval '1 second')`, cleanupBatch, readersLeave, replaceGrace, slowestReader)
	if err != nil {
		return 0, fmt.Errorf("claim storage cleanup: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[cleanup])
	if err != nil {
		return 0, fmt.Errorf("claim storage cleanup: %w", err)
	}
	erased := map[place][]cleanup{}
	for _, it := range items {
		err := s.erase(ctx, it.StorageKey, it.UploadID, it.CutReaders)
		if errors.Is(err, storage.ErrInUse) {
			if _, err := s.pool.Exec(ctx, `UPDATE storage_cleanup SET attempts = 1, not_before = now() + $3::interval WHERE storage_key = $1 AND not_before = $2`,
				it.StorageKey, it.NotBefore, inUseRetry); err != nil {
				return 0, fmt.Errorf("wait for the readers of a deleted file: %w", err)
			}
			continue
		}
		if err != nil {
			s.log.WarnContext(ctx, "storage cleanup failed and will be retried", "storage_key", it.StorageKey, "error", err)
			if _, err := s.pool.Exec(ctx, `UPDATE storage_cleanup SET last_error = $2 WHERE storage_key = $1`, it.StorageKey, err.Error()); err != nil {
				return 0, fmt.Errorf("record cleanup failure: %w", err)
			}
			continue
		}
		erased[it.place] = append(erased[it.place], it)
	}
	var unfinished error
	for in, files := range erased {
		unfinished = errors.Join(unfinished, s.finish(ctx, in, files))
	}
	return len(items), unfinished
}

func (s *Service) finish(ctx context.Context, in place, files []cleanup) error {
	keys, claims := make([]string, len(files)), make([]time.Time, len(files))
	for i, file := range files {
		keys[i], claims[i] = file.StorageKey, file.NotBefore
	}
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '1s'`); err != nil {
			return err
		}
		if in.BucketID != "" {
			if err := buckets.LockAlsoDeleted(ctx, tx, in.OrgID, in.ProjectID, in.BucketID); err != nil {
				return err
			}
		}
		var gone int64
		if err := tx.QueryRow(ctx, `
			WITH gone AS (
				DELETE FROM storage_cleanup c USING unnest($1::text[], $2::timestamptz[]) AS e (storage_key, not_before)
				WHERE c.storage_key = e.storage_key AND c.not_before = e.not_before RETURNING c.bytes, c.reservation_id
			)
			SELECT coalesce(sum(bytes) FILTER (WHERE reservation_id IS NULL), 0)::bigint FROM gone`, keys, claims).Scan(&gone); err != nil {
			return err
		}
		if in.BucketID == "" {
			return nil
		}
		return buckets.RecordUsage(ctx, tx, in.BucketID, buckets.Usage{Deleting: -gone})
	})
	if err != nil {
		return fmt.Errorf("finish storage cleanup: %w", err)
	}
	return nil
}

func (s *Service) erase(ctx context.Context, storageKey string, uploadID *string, cutReaders bool) error {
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
	return s.driver.Delete(ctx, storageKey, cutReaders)
}

func retire(ctx context.Context, tx pgx.Tx, loc Location, o Object) (deleting int64, err error) {
	kept, deleting, err := cases.Detach(ctx, tx, o.storageKey)
	if err != nil || kept {
		return deleting, err
	}
	return enqueueCleanup(ctx, tx, loc, leftover{storageKey: o.storageKey, bytes: o.Size, notBefore: time.Now().Add(replaceGrace)})
}

func (s *Service) ExpireEvidence(ctx context.Context) error {
	if err := cases.ForgetReporters(ctx, s.pool); err != nil {
		return err
	}
	holders, err := cases.HoldersOfExpired(ctx, s.pool)
	if err != nil {
		return err
	}
	for _, in := range holders {
		if err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			if err := buckets.LockAlsoDeleted(ctx, tx, in.OrgID, in.ProjectID, in.BucketID); err != nil {
				return err
			}
			expired, err := cases.Expire(ctx, tx, in.BucketID)
			if err != nil {
				return err
			}
			var usage buckets.Usage
			for _, file := range expired {
				deleting, err := enqueueCleanup(ctx, tx, Location{OrgID: in.OrgID, ProjectID: in.ProjectID, BucketID: in.BucketID},
					leftover{storageKey: file.StorageKey, bytes: file.Size, notBefore: time.Now()})
				if err != nil {
					return err
				}
				usage.Deleting += deleting - file.UnderReview
			}
			return buckets.RecordUsage(ctx, tx, in.BucketID, usage)
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ExpireMultipart(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `
		SELECT m.id::text, b.organization_id::text, b.project_id::text, b.id::text FROM multipart_uploads m JOIN buckets b ON b.id = m.bucket_id
		WHERE m.expires_at <= now() ORDER BY m.expires_at LIMIT 1000`)
	if err != nil {
		return fmt.Errorf("find expired uploads: %w", err)
	}
	type expired struct{ ID, OrgID, ProjectID, BucketID string }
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
			return abandon(ctx, tx, Location{OrgID: e.OrgID, ProjectID: e.ProjectID, BucketID: e.BucketID}, upload)
		})
		if err != nil {
			s.log.WarnContext(ctx, "could not expire multipart upload", "upload_id", e.ID, "error", err)
		}
	}
	return nil
}
