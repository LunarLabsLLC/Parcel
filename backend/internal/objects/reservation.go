package objects

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	reservationLease   = 15 * time.Minute
	reservationRenewal = 5 * time.Minute
	reservationStep    = 16 << 20
)

type reservation struct {
	service         *Service
	loc             Location
	key, storageKey string
	most, covered   int64
	renewed         time.Time
}

func (r *reservation) follow(ctx context.Context, read int64) error {
	if read <= r.covered && time.Since(r.renewed) < reservationRenewal {
		return nil
	}
	if read > r.covered && r.cover(ctx, min(2*read, read+reservationStep, r.most)) == nil {
		return nil
	}
	return r.cover(ctx, read)
}

func (r *reservation) cover(ctx context.Context, size int64) error {
	covered := r.covered
	err := database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, r.loc.BucketID); err != nil {
			return err
		}
		var replaces *string
		if r.renewed.IsZero() {
			err := tx.QueryRow(ctx, `
				SELECT id::text, size FROM objects o
				WHERE bucket_id = $1 AND key = $2 AND NOT EXISTS (SELECT 1 FROM upload_reservations u WHERE u.replaces = o.id)`,
				r.loc.BucketID, r.key).Scan(&replaces, &covered)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("find what the upload replaces: %w", err)
			}
		}
		more := max(0, size-covered)
		covered += more
		var files int64
		if r.renewed.IsZero() && replaces == nil {
			files = 1
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO upload_reservations (storage_key, organization_id, bucket_id, replaces, bytes, objects, expires_at) VALUES ($1, $2, $3, $4, $5, $6, now() + $7::interval)
			ON CONFLICT (storage_key) DO UPDATE SET bytes = upload_reservations.bytes + EXCLUDED.bytes, expires_at = EXCLUDED.expires_at`,
			r.storageKey, r.loc.OrgID, r.loc.BucketID, replaces, more, files, reservationLease); err != nil {
			return fmt.Errorf("reserve space for an upload: %w", err)
		}
		return buckets.AdjustUsage(ctx, tx, r.loc.BucketID, buckets.Usage{Reserved: more, ReservedObjects: files})
	})
	if err == nil {
		r.covered, r.renewed = covered, time.Now()
	}
	return err
}

func (r *reservation) release(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	err := database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, r.loc.BucketID); err != nil {
			return err
		}
		freed, err := takeReservation(ctx, tx, r.storageKey)
		if err != nil {
			return err
		}
		return buckets.AdjustUsage(ctx, tx, r.loc.BucketID, freed)
	})
	if err != nil && !errors.Is(err, problem.NotFound("bucket")) {
		r.service.log.WarnContext(ctx, "the space of a failed upload stays reserved until its lease ends", "error", err)
	}
}

func takeReservation(ctx context.Context, tx pgx.Tx, storageKey string) (freed buckets.Usage, err error) {
	err = tx.QueryRow(ctx, `DELETE FROM upload_reservations WHERE storage_key = $1 RETURNING -bytes, -objects`, storageKey).Scan(&freed.Reserved, &freed.ReservedObjects)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return freed, fmt.Errorf("take reservation: %w", err)
	}
	return freed, nil
}

func (s *Service) ExpireReservations(ctx context.Context) error {
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT bucket_id::text FROM upload_reservations WHERE expires_at <= now()`)
	if err != nil {
		return fmt.Errorf("find expired reservations: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return fmt.Errorf("find expired reservations: %w", err)
	}
	for _, bucketID := range found {
		err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			if err := buckets.Lock(ctx, tx, bucketID); err != nil {
				return err
			}
			var freed buckets.Usage
			if err := tx.QueryRow(ctx, `
				WITH gone AS (DELETE FROM upload_reservations WHERE bucket_id = $1 AND expires_at <= now() RETURNING bytes, objects)
				SELECT -coalesce(sum(bytes), 0)::bigint, -coalesce(sum(objects), 0)::bigint FROM gone`, bucketID).Scan(&freed.Reserved, &freed.ReservedObjects); err != nil {
				return fmt.Errorf("drop expired reservations: %w", err)
			}
			return buckets.AdjustUsage(ctx, tx, bucketID, freed)
		})
		if err != nil && !errors.Is(err, problem.NotFound("bucket")) {
			return err
		}
	}
	return nil
}
