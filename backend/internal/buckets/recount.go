package buckets

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
)

func (s *Service) Recount(ctx context.Context, orgID, orgName string) (counted, corrected int, err error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, project_id::text FROM counted_buckets WHERE organization_id = $1 AND id IS NOT NULL
		UNION SELECT id::text, project_id::text FROM deleted_buckets WHERE organization_id = $1
		UNION SELECT bucket_id::text, project_id::text FROM deleted_files WHERE organization_id = $1
		ORDER BY 1`, orgID)
	if err != nil {
		return 0, 0, fmt.Errorf("list buckets to count: %w", err)
	}
	type place struct{ BucketID, ProjectID string }
	places, err := pgx.CollectRows(rows, pgx.RowToStructByPos[place])
	if err != nil {
		return 0, 0, fmt.Errorf("list buckets to count: %w", err)
	}
	var stopped error
	for _, at := range places {
		wrong, err := s.recount(ctx, orgID, at.ProjectID, at.BucketID)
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
	return map[string]int64{"used_bytes": u.Used, "reserved_bytes": u.Reserved, "deleting_bytes": u.Deleting, "object_count": u.Objects, "reserved_objects": u.ReservedObjects}
}

func (u Usage) since(before Usage) Usage {
	return Usage{Used: u.Used - before.Used, Reserved: u.Reserved - before.Reserved, Deleting: u.Deleting - before.Deleting,
		Objects: u.Objects - before.Objects, ReservedObjects: u.ReservedObjects - before.ReservedObjects}
}

func (s *Service) recount(ctx context.Context, orgID, projectID, bucketID string) (wrong bool, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := LockAlsoDeleted(ctx, tx, orgID, projectID, bucketID); err != nil {
			return err
		}
		var name string
		var before, after Usage
		if err := tx.QueryRow(ctx, `
			SELECT b.name, b.used_bytes, b.reserved_bytes, b.deleting_bytes, b.object_count, b.reserved_objects, files.bytes, files.count,
				(SELECT coalesce(sum(bytes), 0)::bigint FROM deleted_files WHERE bucket_id = b.id),
				(SELECT coalesce(sum(parts.bytes), 0) FROM multipart_uploads m CROSS JOIN LATERAL (SELECT sum(bytes) AS bytes FROM counted_parts WHERE upload_id = m.id) parts WHERE m.bucket_id = b.id)
				+ (SELECT coalesce(sum(bytes), 0) FROM upload_reservations WHERE bucket_id = b.id),
				(SELECT count(*) FROM multipart_uploads WHERE bucket_id = b.id)
				+ (SELECT coalesce(sum(objects), 0) FROM upload_reservations WHERE bucket_id = b.id)
			FROM (
				SELECT id, name, used_bytes, reserved_bytes, deleting_bytes, object_count, reserved_objects FROM buckets
				UNION ALL SELECT id, 'Deleted bucket', 0, 0, deleting_bytes, 0, 0 FROM deleted_buckets
			) b CROSS JOIN LATERAL (SELECT coalesce(sum(size), 0) AS bytes, count(*) AS count FROM objects WHERE bucket_id = b.id) files
			WHERE b.id = $1`, bucketID).
			Scan(&name, &before.Used, &before.Reserved, &before.Deleting, &before.Objects, &before.ReservedObjects,
				&after.Used, &after.Objects, &after.Deleting, &after.Reserved, &after.ReservedObjects); err != nil {
			return fmt.Errorf("count bucket: %w", err)
		}
		if err := RecordUsage(ctx, tx, bucketID, after.since(before)); err != nil {
			return err
		}
		if wrong = before != after; !wrong {
			return nil
		}
		return audit.TellOwner(ctx, tx, "bucket.recount", orgID, projectID, audit.Resource{Type: "bucket", ID: &bucketID, Name: name},
			map[string]any{"before": before.terms(), "after": after.terms()})
	})
	return wrong, err
}
