package objects

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

const (
	reservationLease = 15 * time.Minute
	reservationStep  = 16 << 20
	completingLease  = 15 * time.Minute

	uploadsPerLink = 3

	endedByLease = "lease"
)

type Pace struct {
	Report   time.Duration
	Renewal  time.Duration
	Lease    time.Duration
	Progress int64
}

type Sender struct {
	Link         string
	StillAllowed func() error
}

type reservation struct {
	service  *Service
	loc      Location
	key      string
	part     *int
	sender   Sender
	most     int64
	id       string
	held     bool
	covered  int64
	arrived  int64
	started  time.Time
	renewed  time.Time
	reported time.Time

	unsavedIn string
}

func (s *Service) reserve(loc Location, key string, part *int, most int64, sender Sender) *reservation {
	now := time.Now()
	return &reservation{service: s, loc: loc, key: key, part: part, most: most, sender: sender, started: now, renewed: now, reported: now}
}

func (r *reservation) follow(ctx context.Context, read int64) error {
	if time.Since(r.reported) >= r.service.Pace.Report {
		if err := r.report(ctx, read); err != nil {
			return err
		}
	}
	if time.Since(r.renewed) >= r.service.Pace.Renewal {
		if err := r.renew(ctx, read); err != nil {
			return err
		}
	}
	if read <= r.covered || r.cover(ctx, min(2*read, read+reservationStep, r.most)) == nil {
		return nil
	}
	return r.cover(ctx, read)
}

func (r *reservation) keep(ctx context.Context) (stop context.CancelFunc) {
	if !r.held {
		return func() {}
	}
	ctx, stop = context.WithDeadline(context.WithoutCancel(ctx), r.started.Add(r.service.Pace.Lease))
	id, renewal := r.id, time.NewTicker(r.service.Pace.Renewal)
	go func() {
		defer renewal.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-renewal.C:
			}
			if _, err := r.service.pool.Exec(ctx, `UPDATE upload_reservations SET expires_at = now() + $2::interval WHERE id = $1`, id, reservationLease); err != nil && ctx.Err() == nil {
				r.service.log.WarnContext(ctx, "the space of an upload could not be kept while it is stored", "error", err)
			}
		}
	}()
	return stop
}

func (r *reservation) report(ctx context.Context, read int64) error {
	var endedBy string
	err := r.service.pool.QueryRow(ctx, `
		UPDATE upload_reservations SET received_bytes = $2, progress_at = now() WHERE id = nullif($1, '')::uuid RETURNING coalesce(ended_by, '')`,
		r.id, read).Scan(&endedBy)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("report the progress of an upload: %w", err)
	}
	r.reported = time.Now()
	return ended(endedBy)
}

func (r *reservation) renew(ctx context.Context, read int64) error {
	pace := r.service.Pace
	if time.Since(r.started) >= pace.Lease {
		return problem.New(http.StatusRequestTimeout, "upload_timeout",
			fmt.Sprintf("One request can take at most %.0f hours. Use a multipart upload for a large file.", pace.Lease.Hours()))
	}
	if read-r.arrived < min(pace.Progress, r.most-r.arrived) {
		return problem.New(http.StatusRequestTimeout, "upload_timeout",
			fmt.Sprintf("This upload was too slow. At least %d bytes have to arrive every %.0f minutes.", pace.Progress, pace.Renewal.Minutes()))
	}
	if r.sender.StillAllowed != nil {
		if err := r.sender.StillAllowed(); err != nil {
			return err
		}
	}
	if err := r.cover(ctx, read); err != nil {
		return err
	}
	r.arrived, r.renewed = read, time.Now()
	return nil
}

func (r *reservation) cover(ctx context.Context, size int64) error {
	size = max(size, r.covered)
	err := database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, r.loc.BucketID); err != nil {
			return err
		}
		link := sha256.Sum256([]byte(r.sender.Link))
		if r.id == "" && r.sender.Link != "" {
			var running int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM upload_reservations WHERE link_hash = $1`, link[:]).Scan(&running); err != nil {
				return fmt.Errorf("count the uploads of a link: %w", err)
			}
			if running >= uploadsPerLink {
				return problem.New(http.StatusTooManyRequests, "too_many_uploads",
					fmt.Sprintf("This link is receiving %d uploads already. Try again when one of them has ended.", running))
			}
		}
		var before, after buckets.Usage
		err := tx.QueryRow(ctx, `SELECT bytes, objects FROM upload_reservations WHERE id = nullif($1, '')::uuid`, r.id).Scan(&before.Reserved, &before.ReservedObjects)
		if errors.Is(err, pgx.ErrNoRows) && r.held {
			return ended(endedByLease)
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("read reservation: %w", err)
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO upload_reservations (id, organization_id, project_id, bucket_id, replaces, bytes, objects, expires_at,
				object_key, part_number, sent_by, used_key, link_hash)
			SELECT coalesce(nullif($1, '')::uuid, gen_random_uuid()), b.organization_id, b.project_id, b.id, o.id, $4,
				CASE WHEN $6::integer IS NULL AND o.id IS NULL THEN 1 ELSE 0 END, now() + $5::interval, $3, $6, $7, $8, CASE WHEN $9 THEN $10::bytea END
			FROM buckets b LEFT JOIN objects o ON $6::integer IS NULL AND o.bucket_id = b.id AND o.key = $3
				AND NOT EXISTS (SELECT 1 FROM upload_reservations u WHERE u.replaces = o.id)
			WHERE b.id = $2
			ON CONFLICT (id) DO UPDATE SET bytes = EXCLUDED.bytes, expires_at = EXCLUDED.expires_at
			RETURNING id::text, bytes, objects`,
			r.id, r.loc.BucketID, r.key, size, reservationLease, r.part, audit.ActorFrom(ctx), audit.KeyFrom(ctx), r.sender.Link != "", link[:]).
			Scan(&r.id, &after.Reserved, &after.ReservedObjects); err != nil {
			return fmt.Errorf("reserve space for an upload: %w", err)
		}
		return buckets.AdjustUsage(ctx, tx, r.loc.BucketID,
			buckets.Usage{Reserved: after.Reserved - before.Reserved, ReservedObjects: after.ReservedObjects - before.ReservedObjects})
	})
	if err == nil {
		r.held, r.covered = true, size
	}
	return err
}

func (r *reservation) take(ctx context.Context, tx pgx.Tx) (buckets.Usage, error) {
	freed, endedBy, err := r.drop(ctx, tx)
	if err == nil {
		err = ended(endedBy)
	}
	return freed, err
}

func (r *reservation) drop(ctx context.Context, tx pgx.Tx) (freed buckets.Usage, endedBy string, err error) {
	err = tx.QueryRow(ctx, `DELETE FROM upload_reservations WHERE id = nullif($1, '')::uuid RETURNING -bytes, -objects, coalesce(ended_by, '')`, r.id).
		Scan(&freed.Reserved, &freed.ReservedObjects, &endedBy)
	if errors.Is(err, pgx.ErrNoRows) && r.held {
		return freed, endedByLease, nil
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return freed, "", fmt.Errorf("take reservation: %w", err)
	}
	return freed, endedBy, nil
}

func ended(by string) error {
	switch by {
	case "":
		return nil
	case endedByLease:
		return problem.New(http.StatusRequestTimeout, "upload_timeout", "This upload took too long and lost the room that it held. Send it again.")
	case quotas.EndedByInstance:
		return problem.Forbidden("upload_ended_by_operator", "The operator of this instance ended this upload. Ask them before you send the file again.")
	default:
		return problem.Forbidden("upload_ended", "Someone who manages the quotas of the organization ended this upload. Ask an owner before you send the file again.")
	}
}

func (r *reservation) release(ctx context.Context, failed ...leftover) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
	defer cancel()
	err := database.InTx(ctx, r.service.pool, func(tx pgx.Tx) error {
		if err := buckets.LockAlsoDeleted(ctx, tx, r.loc.OrgID, r.loc.ProjectID, r.loc.BucketID); err != nil {
			return err
		}
		freed, _, err := r.drop(ctx, tx)
		if err != nil {
			return err
		}
		if r.unsavedIn != "" {
			unsaved, err := countUnsaved(ctx, tx, r.unsavedIn, *r.part, -freed.Reserved)
			if err != nil {
				return err
			}
			freed.Reserved += unsaved
		}
		for _, l := range failed {
			deleting, err := enqueueCleanup(ctx, tx, r.loc, l)
			if err != nil {
				return err
			}
			freed.Deleting += deleting
		}
		return buckets.RecordUsage(ctx, tx, r.loc.BucketID, freed)
	})
	if err != nil {
		r.service.log.WarnContext(ctx, "the space of a failed upload stays reserved until its lease ends", "error", err)
	}
}

func (s *Service) ExpireReservations(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `
		DELETE FROM upload_reservations r WHERE bucket_id IS NULL AND expires_at <= now()
			AND NOT EXISTS (SELECT 1 FROM storage_cleanup c WHERE c.reservation_id = r.id)`); err != nil {
		return fmt.Errorf("drop expired reservations: %w", err)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT r.organization_id::text, r.project_id::text, coalesce(r.bucket_id, c.bucket_id)::text
		FROM upload_reservations r LEFT JOIN storage_cleanup c ON c.reservation_id = r.id
		WHERE r.expires_at <= now() AND num_nonnulls(r.bucket_id, c.bucket_id) > 0`)
	if err != nil {
		return fmt.Errorf("find expired reservations: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[place])
	if err != nil {
		return fmt.Errorf("find expired reservations: %w", err)
	}
	for _, in := range found {
		err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
			if err := buckets.LockAlsoDeleted(ctx, tx, in.OrgID, in.ProjectID, in.BucketID); err != nil {
				return err
			}
			rows, err := tx.Query(ctx, `
				WITH expired AS (
					DELETE FROM upload_reservations r WHERE r.expires_at <= now() AND (r.bucket_id = $1
						OR r.bucket_id IS NULL AND EXISTS (SELECT 1 FROM storage_cleanup c WHERE c.reservation_id = r.id AND c.bucket_id = $1))
					RETURNING id, bytes, objects, storing_upload_id, part_number
				), stored AS (
					UPDATE storage_cleanup c SET reservation_id = NULL FROM expired e WHERE c.reservation_id = e.id RETURNING e.id, c.bytes
				)
				SELECT e.bytes, e.objects, coalesce(e.storing_upload_id::text, ''), coalesce(e.part_number, 0), coalesce(s.bytes, 0)
				FROM expired e LEFT JOIN stored s USING (id)`, in.BucketID)
			if err != nil {
				return fmt.Errorf("drop expired reservations: %w", err)
			}
			type expired struct {
				Bytes, Objects int64
				StoringIn      string
				Part           int
				Stored         int64
			}
			gone, err := pgx.CollectRows(rows, pgx.RowToStructByPos[expired])
			if err != nil {
				return fmt.Errorf("drop expired reservations: %w", err)
			}
			var freed buckets.Usage
			for _, e := range gone {
				freed.Reserved -= e.Bytes
				freed.ReservedObjects -= e.Objects
				freed.Deleting += e.Stored
				if e.StoringIn == "" {
					continue
				}
				unsaved, err := countUnsaved(ctx, tx, e.StoringIn, e.Part, e.Bytes)
				if err != nil {
					return err
				}
				freed.Reserved += unsaved
			}
			return buckets.RecordUsage(ctx, tx, in.BucketID, freed)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
