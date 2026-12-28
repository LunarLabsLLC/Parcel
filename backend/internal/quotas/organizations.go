package quotas

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type Owner struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
}

type Organization struct {
	ID            string    `json:"id"`
	Slug          string    `json:"slug"`
	Name          string    `json:"name"`
	Kind          string    `json:"kind"`
	Owners        []Owner   `json:"owners"`
	Suspended     bool      `json:"suspended"`
	ProjectCount  int64     `json:"project_count"`
	QuotaBytes    *int64    `json:"quota_bytes"`
	UsedBytes     int64     `json:"used_bytes"`
	ReservedBytes int64     `json:"reserved_bytes"`
	ObjectCount   int64     `json:"object_count"`
	State         State     `json:"state"`
	CreatedAt     time.Time `json:"created_at"`
}

type Organizations struct {
	paging.List[Organization]
	NewOrganizations *int64 `json:"new_organization_quota_bytes"`
}

type Filter struct {
	Search string
	State  State
}

const organizations = `
	SELECT o.id::text, o.slug, o.name, o.kind,
		(SELECT coalesce(jsonb_agg(jsonb_build_object('user_id', w.id, 'name', w.name) ORDER BY m.created_at, w.id), '[]')
			FROM memberships m JOIN roles r ON r.id = m.role_id JOIN users w ON w.id = m.user_id
			WHERE m.organization_id = o.id AND r.organization_id IS NULL AND r.key = '` + authz.RoleOwner + `'),
		EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = o.id),
		(SELECT count(*) FROM projects p WHERE p.organization_id = o.id),
		q.quota_bytes, u.used, u.reserved, u.files, quota_state(q.quota_bytes, u.used + u.reserved), o.created_at
	FROM organizations o LEFT JOIN organization_quotas q ON q.organization_id = o.id
	CROSS JOIN LATERAL (SELECT ` + sums + ` FROM counted_buckets c WHERE c.organization_id = o.id) u `

func (s *Service) Organizations(ctx context.Context, f Filter, page paging.Page) (Organizations, error) {
	if f.State != "" && !slices.Contains(states, f.State) {
		return Organizations{}, problem.InvalidField("state", "must be no_limit, ok, near_limit or reached")
	}
	if utf8.RuneCountInString(f.Search) > 100 {
		return Organizations{}, problem.InvalidField("search", "must have at most 100 characters")
	}
	at, id, err := page.After()
	if err != nil {
		return Organizations{}, err
	}
	rows, err := s.pool.Query(ctx, organizations+`
		WHERE (position(lower($1) IN lower(o.name)) > 0 OR position(lower($1) IN o.slug) > 0)
			AND ($2 = '' OR quota_state(q.quota_bytes, u.used + u.reserved) = $2)
			AND ($3::timestamptz IS NULL OR (o.created_at, o.id) < ($3, $4::uuid))
		ORDER BY o.created_at DESC, o.id DESC LIMIT $5`, f.Search, f.State, at, id, page.Limit+1)
	if err != nil {
		return Organizations{}, fmt.Errorf("list organizations: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Organization])
	if err != nil {
		return Organizations{}, fmt.Errorf("read organizations: %w", err)
	}
	return Organizations{NewOrganizations: s.newOrganizations, List: paging.Cut(found, page.Limit, func(o Organization) paging.TimeCursor {
		return paging.TimeCursor{At: o.CreatedAt, ID: o.ID}
	})}, nil
}

func (s *Service) Organization(ctx context.Context, orgID string) (Organization, error) {
	if !validate.UUID(orgID) {
		return Organization{}, problem.NotFound("organization")
	}
	return find(ctx, s.pool, orgID)
}

func find(ctx context.Context, db database.Querier, orgID string) (Organization, error) {
	rows, err := db.Query(ctx, organizations+`WHERE o.id = $1`, orgID)
	if err != nil {
		return Organization{}, fmt.Errorf("find organization: %w", err)
	}
	o, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Organization])
	if errors.Is(err, pgx.ErrNoRows) {
		return Organization{}, problem.NotFound("organization")
	}
	return o, err
}

func (s *Service) Set(ctx context.Context, orgID string, quota, expected *int64) (Organization, error) {
	if !validate.UUID(orgID) {
		return Organization{}, problem.NotFound("organization")
	}
	if quota != nil && *quota < 1 {
		return Organization{}, problem.InvalidField("quota_bytes", "must be a positive number or null")
	}
	var after Organization
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, orgID); err != nil {
			return fmt.Errorf("lock organization: %w", err)
		}
		before, err := find(ctx, tx, orgID)
		if err != nil {
			return err
		}
		if !same(before.QuotaBytes, expected) {
			conflict := problem.Conflict("quota_changed", "This quota changed after you loaded it, so nothing was saved. Look at it again, then decide.")
			conflict.Current.Organization = before
			return conflict
		}
		if quota == nil {
			_, err = tx.Exec(ctx, `DELETE FROM organization_quotas WHERE organization_id = $1`, orgID)
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO organization_quotas (organization_id, quota_bytes, noticed_state) VALUES ($1, $2, quota_state($2, $3))
				ON CONFLICT (organization_id) DO UPDATE SET quota_bytes = EXCLUDED.quota_bytes, noticed_state = EXCLUDED.noticed_state`,
				orgID, *quota, before.UsedBytes+before.ReservedBytes)
		}
		if err != nil {
			return fmt.Errorf("set quota: %w", err)
		}
		if after, err = find(ctx, tx, orgID); err != nil {
			return err
		}
		change := audit.Entry{
			Action: "organization.quota_update", Resource: audit.Resource{Type: "organization", ID: &orgID, Name: before.Name},
			Metadata: map[string]any{"from": before.QuotaBytes, "to": quota, "used_bytes": after.UsedBytes, "reserved_bytes": after.ReservedBytes},
		}
		if err := audit.Record(ctx, tx, change); err != nil {
			return err
		}
		return audit.TellOwner(ctx, tx, change.Action, orgID, "", change.Resource, change.Metadata)
	})
	return after, err
}

func same(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}
