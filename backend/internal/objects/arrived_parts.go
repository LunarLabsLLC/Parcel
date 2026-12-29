package objects

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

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
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM upload_reservations WHERE storing_upload_id = $1 AND part_number = $2 AND expires_at > now())`,
			upload.ID, r.part).Scan(&busy); err != nil {
			return fmt.Errorf("find requests that store the same part: %w", err)
		}
		if busy {
			return problem.Conflict("part_in_progress", "Another request is storing this part. Try again when it has ended.")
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

func refuseSecondSmallPart(ctx context.Context, db database.Querier, uploadID string, number int, size int64) error {
	var second bool
	if err := db.QueryRow(ctx, `
		SELECT $3::bigint < $4 AND EXISTS (SELECT 1 FROM (
			SELECT number, size FROM multipart_parts WHERE upload_id = $1
			UNION ALL SELECT number, bytes FROM unsaved_parts WHERE upload_id = $1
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

func (s *Service) staysStored(ctx context.Context, loc Location, upload MultipartUpload, part storage.Part) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	_, err := findUpload(ctx, s.pool, loc, upload.ID, "")
	over := errors.Is(err, problem.NotFound("upload"))
	if over {
		err = s.driver.AbortMultipart(ctx, upload.storageKey, upload.storageUploadID)
	} else {
		err = s.driver.DeletePart(ctx, upload.storageKey, upload.storageUploadID, part)
	}
	if err != nil && !errors.Is(err, storage.ErrPartStays) {
		s.log.WarnContext(ctx, "a part that was not saved could not be deleted", "upload_id", upload.ID, "error", err)
	}
	return err != nil && !over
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
