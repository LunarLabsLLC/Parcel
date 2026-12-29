package objects

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const eraseTimeout = 10 * time.Minute

type arrivingPart struct {
	io.Reader
	admit func() error
}

func (p arrivingPart) Read(buffer []byte) (int, error) {
	n, err := p.Reader.Read(buffer)
	if err == io.EOF {
		if refused := p.admit(); refused != nil {
			return n, refused
		}
	}
	return n, err
}

func (r *reservation) admit(ctx context.Context, upload MultipartUpload, size int64) error {
	return database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if _, err := lockUpload(ctx, tx, r.loc, upload.ID); err != nil {
			return err
		}
		if err := refuseSecondSmallPart(ctx, tx, upload.ID, *r.part, size); err != nil {
			return err
		}
		var busy bool
		if err := tx.QueryRow(ctx, `
			SELECT now() < ANY(completing_until)
				OR EXISTS (SELECT 1 FROM upload_reservations WHERE storing_upload_id = $1 AND part_number = $2 AND expires_at > now())
			FROM multipart_uploads WHERE id = $1`, upload.ID, r.part).Scan(&busy); err != nil {
			return fmt.Errorf("find requests that store the same part: %w", err)
		}
		if busy {
			return problem.Conflict("part_in_progress", "Another request is storing this part, or completing the upload. Try again when it has ended.")
		}
		var endedBy string
		err := tx.QueryRow(ctx, `
			UPDATE upload_reservations SET storing_upload_id = $2, expires_at = now() + $3::interval WHERE id = $1 RETURNING coalesce(ended_by, '')`,
			r.id, upload.ID, reservationLease).Scan(&endedBy)
		if errors.Is(err, pgx.ErrNoRows) {
			return ended(endedByLease)
		}
		if err != nil {
			return fmt.Errorf("begin to store a part: %w", err)
		}
		return ended(endedBy)
	})
}

func (s *Service) refuseParts(ctx context.Context, loc Location, uploadID string) (stop, acceptAgain func(), err error) {
	var until time.Time
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := lockUpload(ctx, tx, loc, uploadID); err != nil {
			return err
		}
		var storing bool
		if err := tx.QueryRow(ctx, `
			SELECT clock_timestamp() + $2::interval, EXISTS (SELECT 1 FROM upload_reservations WHERE storing_upload_id = $1 AND expires_at > now())`,
			uploadID, completingLease).Scan(&until, &storing); err != nil {
			return fmt.Errorf("find parts that are being stored: %w", err)
		}
		if storing {
			return problem.Conflict("part_in_progress", "A part of this upload is still being stored. Try again when it has ended.")
		}
		if _, err := tx.Exec(ctx, `
			UPDATE multipart_uploads SET completing_until = ARRAY(SELECT u FROM unnest(completing_until) u WHERE u > now()) || $2::timestamptz WHERE id = $1`,
			uploadID, until); err != nil {
			return fmt.Errorf("begin to complete an upload: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return s.keepRefusing(ctx, uploadID, &until), func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
		defer cancel()
		if _, err := s.pool.Exec(ctx, `UPDATE multipart_uploads SET completing_until = array_remove(completing_until, $2) WHERE id = $1`, uploadID, until); err != nil {
			s.log.WarnContext(ctx, "an upload takes no parts until its lease ends", "upload_id", uploadID, "error", err)
		}
	}, nil
}

func (s *Service) keepRefusing(ctx context.Context, uploadID string, until *time.Time) (stop func()) {
	completing, stopRenewing := context.WithCancel(context.WithoutCancel(ctx))
	renewal := time.NewTicker(s.Pace.Renewal)
	renew := func() error {
		conn, err := s.pool.Acquire(completing)
		if err != nil {
			return err
		}
		defer conn.Release()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
		defer cancel()
		return conn.QueryRow(ctx, `
			UPDATE multipart_uploads SET completing_until = array_remove(completing_until, $2) || (clock_timestamp() + $3::interval)
			WHERE id = $1 RETURNING completing_until[cardinality(completing_until)]`, uploadID, *until, completingLease).Scan(until)
	}
	var renewing sync.WaitGroup
	renewing.Go(func() {
		defer renewal.Stop()
		for {
			select {
			case <-completing.Done():
				return
			case <-renewal.C:
			}
			err := renew()
			if errors.Is(err, pgx.ErrNoRows) {
				return
			}
			if err != nil && completing.Err() == nil {
				s.log.WarnContext(ctx, "the lease of a completion could not be renewed", "upload_id", uploadID, "error", err)
				renewal.Reset(min(time.Second, s.Pace.Renewal))
				continue
			}
			renewal.Reset(s.Pace.Renewal)
		}
	})
	return func() {
		stopRenewing()
		renewing.Wait()
	}
}

func refuseSecondSmallPart(ctx context.Context, db database.Querier, uploadID string, number int, size int64) error {
	var second bool
	if err := db.QueryRow(ctx, `
		SELECT $3::bigint < $4 AND EXISTS (SELECT 1 FROM (
			SELECT number, size FROM multipart_parts WHERE upload_id = $1
			UNION ALL SELECT number, bytes FROM unsaved_parts u WHERE upload_id = $1
				AND NOT EXISTS (SELECT 1 FROM multipart_parts p WHERE p.upload_id = u.upload_id AND p.number = u.number)
			UNION ALL SELECT part_number, bytes FROM upload_reservations WHERE storing_upload_id = $1 AND expires_at > now()
		) parts WHERE number <> $2 AND size < $4)`,
		uploadID, number, size, minPartBytes).Scan(&second); err != nil {
		return fmt.Errorf("find small parts: %w", err)
	}
	if second {
		return problem.InvalidField("part_number", "must not be a second part below 5 MiB, because only the last part of an upload can be that small")
	}
	return nil
}

func (s *Service) staysStored(ctx context.Context, upload MultipartUpload, part storage.Part) bool {
	if s.eraseIfOver(ctx, upload) {
		return false
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	err := s.driver.DeletePart(ctx, upload.storageKey, upload.storageUploadID, part)
	if err != nil && !errors.Is(err, storage.ErrPartStays) {
		s.log.WarnContext(ctx, "a part that was not saved could not be deleted", "upload_id", upload.ID, "error", err)
	}
	return err != nil
}

func (s *Service) eraseIfOver(ctx context.Context, upload MultipartUpload) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), eraseTimeout)
	defer cancel()
	open := true
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM multipart_uploads WHERE id = $1)`, upload.ID).Scan(&open); err != nil {
		s.log.WarnContext(ctx, "what arrived after the end of an upload may be left in the storage", "upload_id", upload.ID, "storage_key", upload.storageKey, "error", err)
	}
	if open {
		return false
	}
	if err := s.erase(ctx, upload.storageKey, &upload.storageUploadID, false); err != nil {
		s.log.WarnContext(ctx, "what arrived after the end of an upload could not be deleted", "upload_id", upload.ID, "error", err)
	}
	return true
}

func countUnsaved(ctx context.Context, tx pgx.Tx, uploadID string, number int, bytes int64) (added int64, err error) {
	var before, after int64
	const counted = `SELECT coalesce(sum(bytes), 0)::bigint FROM counted_parts WHERE upload_id = $1 AND number = $2`
	if err := tx.QueryRow(ctx, counted, uploadID, number).Scan(&before); err != nil {
		return 0, fmt.Errorf("count part: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO unsaved_parts (upload_id, number, bytes) SELECT id, $2, $3 FROM multipart_uploads WHERE id = $1
		ON CONFLICT (upload_id, number) DO UPDATE SET bytes = greatest(unsaved_parts.bytes, EXCLUDED.bytes)`, uploadID, number, bytes); err != nil {
		return 0, fmt.Errorf("keep the room of a part that was not saved: %w", err)
	}
	if err := tx.QueryRow(ctx, counted, uploadID, number).Scan(&after); err != nil {
		return 0, fmt.Errorf("count part: %w", err)
	}
	return after - before, nil
}
