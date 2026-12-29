package quotas

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
)

type Counted struct {
	UsedBytes       int64 `json:"used_bytes"`
	ReservedBytes   int64 `json:"reserved_bytes"`
	ObjectCount     int64 `json:"object_count"`
	ReservedObjects int64 `json:"reserved_objects"`
}

type Limit struct {
	LimitBytes   *int64 `json:"limit_bytes"`
	LimitObjects *int64 `json:"limit_objects"`
}

type Total struct {
	Limit
	Counted
	State State `json:"state"`
}

type Project struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	BucketCount int64  `json:"bucket_count"`
	Counted
}

type Usage struct {
	paging.List[Project]
	Total Total `json:"total"`
}

const (
	sums = `coalesce(sum(c.used_bytes), 0)::bigint AS used, coalesce(sum(c.reserved_bytes), 0)::bigint AS reserved,
		coalesce(sum(c.object_count), 0)::bigint AS files, coalesce(sum(c.reserved_objects), 0)::bigint AS uploads`
	limit   = `l.limit_bytes, l.limit_objects`
	counted = `u.used, u.reserved, u.files, u.uploads`
	state   = `quota_state(l.limit_bytes, u.used + u.reserved, l.limit_objects, u.files + u.uploads)`
)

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
		rows, err := tx.Query(ctx, `
			SELECT `+limit+`, `+counted+`, `+state+`
			FROM organization_limits l CROSS JOIN LATERAL (SELECT `+sums+` FROM counted_buckets c WHERE c.organization_id = l.organization_id) u
			WHERE l.organization_id = $1`, orgID)
		if err != nil {
			return fmt.Errorf("add up organization: %w", err)
		}
		if out.Total, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Total]); err != nil {
			return fmt.Errorf("add up organization: %w", err)
		}
		rows, err = tx.Query(ctx, `
			SELECT p.id::text, p.slug, p.name, u.buckets, `+counted+`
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
