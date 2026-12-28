package quotas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
)

type Total struct {
	QuotaBytes    *int64 `json:"quota_bytes"`
	UsedBytes     int64  `json:"used_bytes"`
	ReservedBytes int64  `json:"reserved_bytes"`
	ObjectCount   int64  `json:"object_count"`
	State         State  `json:"state"`
}

type Project struct {
	ID            string `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	BucketCount   int64  `json:"bucket_count"`
	UsedBytes     int64  `json:"used_bytes"`
	ReservedBytes int64  `json:"reserved_bytes"`
	ObjectCount   int64  `json:"object_count"`
}

type Usage struct {
	paging.List[Project]
	Total Total `json:"total"`
}

const sums = `coalesce(sum(c.used_bytes), 0)::bigint AS used, coalesce(sum(c.reserved_bytes), 0)::bigint AS reserved, coalesce(sum(c.object_count), 0)::bigint AS files`

type sizeCursor struct {
	Bytes int64  `json:"b"`
	ID    string `json:"i"`
}

func (s *Service) Usage(ctx context.Context, orgID string, page paging.Page) (Usage, error) {
	var after pgtype.Int8
	var id pgtype.UUID
	if page.Cursor != "" {
		var c sizeCursor
		if err := paging.Decode(page.Cursor, &c); err != nil {
			return Usage{}, err
		}
		if id.Scan(c.ID) != nil {
			return Usage{}, paging.Malformed()
		}
		after = pgtype.Int8{Int64: c.Bytes, Valid: true}
	}
	var out Usage
	snapshot := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT q.quota_bytes, u.used, u.reserved, u.files, quota_state(q.quota_bytes, u.used + u.reserved)
			FROM (SELECT `+sums+` FROM counted_buckets c WHERE c.organization_id = $1) u
			LEFT JOIN organization_quotas q ON q.organization_id = $1`, orgID).
			Scan(&out.Total.QuotaBytes, &out.Total.UsedBytes, &out.Total.ReservedBytes, &out.Total.ObjectCount, &out.Total.State); err != nil {
			return fmt.Errorf("add up organization: %w", err)
		}
		rows, err := tx.Query(ctx, `
			SELECT p.id::text, p.slug, p.name, u.buckets, u.used, u.reserved, u.files
			FROM projects p CROSS JOIN LATERAL (SELECT count(*) AS buckets, `+sums+` FROM counted_buckets c WHERE c.project_id = p.id) u
			WHERE p.organization_id = $1 AND ($2::bigint IS NULL OR (u.used + u.reserved, p.id) < ($2, $3::uuid))
			ORDER BY u.used + u.reserved DESC, p.id DESC LIMIT $4`, orgID, after, id, page.Limit+1)
		if err != nil {
			return fmt.Errorf("add up projects: %w", err)
		}
		projects, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Project])
		if err != nil {
			return fmt.Errorf("read projects: %w", err)
		}
		out.List = paging.Cut(projects, page.Limit, func(p Project) sizeCursor {
			return sizeCursor{Bytes: p.UsedBytes + p.ReservedBytes, ID: p.ID}
		})
		return nil
	})
	return out, err
}
