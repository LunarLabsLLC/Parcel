package buckets

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

func (s *Service) Recount(ctx context.Context, orgID, orgName string) (counted, corrected int, err error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text FROM counted_buckets WHERE organization_id = $1 AND id IS NOT NULL ORDER BY id`, orgID)
	if err != nil {
		return 0, 0, fmt.Errorf("list buckets to count: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, 0, fmt.Errorf("list buckets to count: %w", err)
	}
	var stopped error
	for _, id := range ids {
		wrong, err := s.recount(ctx, orgID, id)
		if errors.Is(err, problem.NotFound("bucket")) {
			continue
		}
		if err != nil {
			stopped = err
			break
		}
		counted++
		if wrong {
			corrected++
		}
	}
	ctx = context.WithoutCancel(ctx)
	return counted, corrected, errors.Join(stopped, database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		return audit.Record(ctx, tx, audit.Entry{
			Action: "organization.recount", Resource: audit.Resource{Type: "organization", ID: &orgID, Name: orgName},
			Metadata: map[string]any{"buckets_counted": counted, "buckets_corrected": corrected, "finished": stopped == nil},
		})
	}))
}

func (u Usage) terms() map[string]int64 {
	return map[string]int64{"used_bytes": u.Used, "reserved_bytes": u.Reserved, "object_count": u.Objects, "reserved_objects": u.ReservedObjects}
}

func (s *Service) recount(ctx context.Context, orgID, bucketID string) (wrong bool, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := Lock(ctx, tx, bucketID); err != nil {
			return err
		}
		var name, projectID string
		var before, after Usage
		if err := tx.QueryRow(ctx, `
			SELECT b.name, b.project_id::text, b.used_bytes, b.reserved_bytes, b.object_count, b.reserved_objects, files.bytes, files.count,
				(SELECT coalesce(sum(parts.bytes), 0) FROM multipart_uploads m CROSS JOIN LATERAL (SELECT sum(bytes) AS bytes FROM counted_parts WHERE upload_id = m.id) parts WHERE m.bucket_id = b.id)
				+ (SELECT coalesce(sum(bytes), 0) FROM upload_reservations WHERE bucket_id = b.id),
				(SELECT count(*) FROM multipart_uploads WHERE bucket_id = b.id)
				+ (SELECT coalesce(sum(objects), 0) FROM upload_reservations WHERE bucket_id = b.id)
			FROM buckets b CROSS JOIN LATERAL (SELECT coalesce(sum(size), 0) AS bytes, count(*) AS count FROM objects WHERE bucket_id = b.id) files
			WHERE b.id = $1`, bucketID).
			Scan(&name, &projectID, &before.Used, &before.Reserved, &before.Objects, &before.ReservedObjects,
				&after.Used, &after.Objects, &after.Reserved, &after.ReservedObjects); err != nil {
			return fmt.Errorf("count bucket: %w", err)
		}
		if wrong = before != after; !wrong {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE buckets SET used_bytes = $2, reserved_bytes = $3, object_count = $4, reserved_objects = $5 WHERE id = $1`,
			bucketID, after.Used, after.Reserved, after.Objects, after.ReservedObjects); err != nil {
			return fmt.Errorf("correct bucket: %w", err)
		}
		return audit.TellOwner(ctx, tx, "bucket.recount", orgID, projectID, audit.Resource{Type: "bucket", ID: &bucketID, Name: name},
			map[string]any{"before": before.terms(), "after": after.terms()})
	})
	return wrong, err
}
