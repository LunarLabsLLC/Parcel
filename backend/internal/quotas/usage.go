package quotas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Counted struct {
	UsedBytes       int64 `json:"used_bytes"`
	ReservedBytes   int64 `json:"reserved_bytes"`
	DeletingBytes   int64 `json:"deleting_bytes"`
	ObjectCount     int64 `json:"object_count"`
	ReservedObjects int64 `json:"reserved_objects"`
}

func (c Counted) bytes() int64 {
	return c.UsedBytes + c.ReservedBytes + c.DeletingBytes
}

type Limit struct {
	LimitBytes   *int64 `json:"limit_bytes"`
	LimitObjects *int64 `json:"limit_objects"`
}

type Allowed struct {
	AllowedBytes   *int64 `json:"instance_quota_bytes"`
	AllowedObjects *int64 `json:"instance_quota_objects"`
}

type Total struct {
	Limits
	Allowed
	Limit
	Counted
	Standing
}

type Project struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	BucketCount int64  `json:"bucket_count"`
	Limits
	Counted
	Standing
}

type Usage struct {
	paging.List[Project]
	Total          Total   `json:"total"`
	ProjectCount   int64   `json:"project_count"`
	NoticePercents []int32 `json:"notice_percents"`
}

const (
	sums = `coalesce(sum(c.used_bytes), 0)::bigint AS used, coalesce(sum(c.reserved_bytes), 0)::bigint AS reserved, coalesce(sum(c.deleting_bytes), 0)::bigint AS deleting,
		coalesce(sum(c.object_count), 0)::bigint AS files, coalesce(sum(c.reserved_objects), 0)::bigint AS uploads`
	counted  = `u.used, u.reserved, u.deleting, u.files, u.uploads`
	bytesOf  = `u.used + u.reserved + u.deleting`
	standing = `s.quota_state, s.bytes_notice_percent, s.objects_notice_percent`

	StandingOfOrganization = `(
		SELECT to_jsonb(s) FROM organization_limits l CROSS JOIN LATERAL (SELECT ` + sums + ` FROM counted_buckets c WHERE c.organization_id = l.organization_id) u
		CROSS JOIN LATERAL quota_standing(l.limit_bytes, ` + bytesOf + `, l.limit_objects, u.files + u.uploads) s WHERE l.organization_id = o.id)`

	projects = `
		SELECT p.id::text, p.slug, p.name, u.buckets, p.quota_bytes, p.quota_objects, ` + counted + `, ` + standing + `
		FROM projects p CROSS JOIN LATERAL (SELECT count(c.id) AS buckets, ` + sums + ` FROM counted_buckets c WHERE c.organization_id = p.organization_id AND c.project_id = p.id) u
		CROSS JOIN LATERAL quota_standing(p.quota_bytes, ` + bytesOf + `, p.quota_objects, u.files + u.uploads) s
		WHERE p.organization_id = $1 `

	readable = `($2 OR EXISTS (
		SELECT 1 FROM project_permissions r WHERE r.organization_id = p.organization_id AND r.project_id = p.id AND r.actor_id = nullif($3, '')::uuid AND 'project:read' = ANY (r.permissions)))`
)

func total(ctx context.Context, db database.Querier, orgID string) (Total, error) {
	rows, err := db.Query(ctx, `
		SELECT l.own_bytes, l.own_objects, l.instance_bytes, l.instance_objects, l.limit_bytes, l.limit_objects, `+counted+`, `+standing+`
		FROM organization_limits l CROSS JOIN LATERAL (SELECT `+sums+` FROM counted_buckets c WHERE c.organization_id = l.organization_id) u
		CROSS JOIN LATERAL quota_standing(l.limit_bytes, `+bytesOf+`, l.limit_objects, u.files + u.uploads) s
		WHERE l.organization_id = $1`, orgID)
	if err != nil {
		return Total{}, fmt.Errorf("add up organization: %w", err)
	}
	t, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Total])
	if err != nil {
		return Total{}, fmt.Errorf("add up organization: %w", err)
	}
	return t, nil
}

func project(ctx context.Context, db database.Querier, grant authz.Grant) (Project, error) {
	rows, err := db.Query(ctx, projects+`AND p.id = $2`, grant.OrgID, grant.ProjectID)
	if err != nil {
		return Project{}, fmt.Errorf("add up project: %w", err)
	}
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Project])
	if errors.Is(err, pgx.ErrNoRows) {
		return Project{}, problem.NotFound("project")
	}
	return p, err
}

type sizeCursor struct {
	Bytes int64  `json:"b"`
	ID    string `json:"i"`
}

func (s *Service) Project(ctx context.Context, grant authz.Grant) (Project, error) {
	return project(ctx, s.pool, grant)
}

func (s *Service) Usage(ctx context.Context, grant authz.Grant, page paging.Page) (Usage, error) {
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
	every, onlyOf := grant.ReadsProjects()
	out := Usage{NoticePercents: s.notices}
	snapshot := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot, func(tx pgx.Tx) error {
		var err error
		if out.Total, err = total(ctx, tx, grant.OrgID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM projects p WHERE p.organization_id = $1 AND `+readable, grant.OrgID, every, onlyOf).Scan(&out.ProjectCount); err != nil {
			return fmt.Errorf("count projects: %w", err)
		}
		rows, err := tx.Query(ctx, projects+`AND `+readable+`
			AND ($4::bigint IS NULL OR (`+bytesOf+`, p.id) < ($4, $5::uuid))
			ORDER BY `+bytesOf+` DESC, p.id DESC LIMIT $6`, grant.OrgID, every, onlyOf, after, id, page.Limit+1)
		if err != nil {
			return fmt.Errorf("add up projects: %w", err)
		}
		found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Project])
		if err != nil {
			return fmt.Errorf("read projects: %w", err)
		}
		out.List = paging.Cut(found, page.Limit, func(p Project) sizeCursor {
			return sizeCursor{Bytes: p.bytes(), ID: p.ID}
		})
		return nil
	})
	return out, err
}
