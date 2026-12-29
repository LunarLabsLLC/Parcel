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
	service *Service
	loc     Location
	key     string
	id      string
	most    int64
	covered int64
	renewed time.Time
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
	size = max(size, r.covered)
	err := database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, r.loc.BucketID); err != nil {
			return err
		}
		var before, after buckets.Usage
		err := tx.QueryRow(ctx, `SELECT bytes, objects FROM upload_reservations WHERE id = nullif($1, '')::uuid`, r.id).Scan(&before.Reserved, &before.ReservedObjects)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read reservation: %w", err)
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO upload_reservations (id, organization_id, project_id, bucket_id, replaces, bytes, objects, expires_at)
			SELECT coalesce(nullif($1, '')::uuid, gen_random_uuid()), b.organization_id, b.project_id, b.id, o.id, $4,
				CASE WHEN $3 = '' OR o.id IS NOT NULL THEN 0 ELSE 1 END, now() + $5::interval
			FROM buckets b LEFT JOIN objects o ON o.bucket_id = b.id AND o.key = $3 AND NOT EXISTS (SELECT 1 FROM upload_reservations u WHERE u.replaces = o.id)
			WHERE b.id = $2
			ON CONFLICT (id) DO UPDATE SET bytes = EXCLUDED.bytes, expires_at = EXCLUDED.expires_at
			RETURNING id::text, bytes, objects`,
			r.id, r.loc.BucketID, r.key, size, reservationLease).Scan(&r.id, &after.Reserved, &after.ReservedObjects); err != nil {
			return fmt.Errorf("reserve space for an upload: %w", err)
		}
		return buckets.AdjustUsage(ctx, tx, r.loc.BucketID,
			buckets.Usage{Reserved: after.Reserved - before.Reserved, ReservedObjects: after.ReservedObjects - before.ReservedObjects})
	})
	if err == nil {
		r.covered, r.renewed = size, time.Now()
	}
	return err
}

func (r *reservation) take(ctx context.Context, tx pgx.Tx) (freed buckets.Usage, err error) {
	err = tx.QueryRow(ctx, `DELETE FROM upload_reservations WHERE id = nullif($1, '')::uuid RETURNING -bytes, -objects`, r.id).Scan(&freed.Reserved, &freed.ReservedObjects)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return freed, fmt.Errorf("take reservation: %w", err)
	}
	return freed, nil
}

func (r *reservation) release(ctx context.Context, failed ...leftover) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	err := database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, r.loc.BucketID); err != nil && !errors.Is(err, problem.NotFound("bucket")) {
			return err
		}
		freed, err := r.take(ctx, tx)
		if err != nil {
			return err
		}
		for _, l := range failed {
			if err := enqueueCleanup(ctx, tx, r.loc, l); err != nil {
				return err
			}
		}
		return buckets.AdjustUsage(ctx, tx, r.loc.BucketID, freed)
	})
	if err != nil {
		r.service.log.WarnContext(ctx, "the space of a failed upload stays reserved until its lease ends", "error", err)
	}
}

func (s *Service) ExpireReservations(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM upload_reservations WHERE bucket_id IS NULL AND expires_at <= now()`); err != nil {
		return fmt.Errorf("drop expired reservations: %w", err)
	}
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT bucket_id::text FROM upload_reservations WHERE bucket_id IS NOT NULL AND expires_at <= now()`)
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
