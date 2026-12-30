package tenancy

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

const (
	KindPersonal = "personal"
	KindTeam     = "team"
)

type Organization struct {
	ID        string    `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Suspended bool      `json:"suspended"`
	Notice    *string   `json:"suspension_notice"`
	CreatedAt time.Time `json:"created_at"`

	RequiresTwoStep bool `json:"requires_two_step"`
	quotas.Standing
}

type RoleRef struct {
	ID   string `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
}

type OrganizationAccess struct {
	Organization Organization `json:"organization"`
	Role         RoleRef      `json:"role"`
	Permissions  authz.Set    `json:"permissions"`

	TwoStepSetupNeeded bool `json:"two_step_setup_needed"`
}

type Service struct {
	pool       *pgxpool.Pool
	perAccount int
}

func New(pool *pgxpool.Pool, perAccount int) *Service {
	return &Service{pool: pool, perAccount: perAccount}
}

func (s *Service) PerAccount() int {
	return s.perAccount
}

type CreationLimit struct {
	Created int `json:"created"`
	Limit   int `json:"limit"`
}

func (l CreationLimit) reached() error {
	noun, way := "organizations that still exist", "Delete one, or ask"
	if l.Created == 1 {
		noun = "organization that still exists"
	}
	if l.Limit == 0 {
		way = "Ask"
	} else if l.Created > l.Limit {
		way = fmt.Sprintf("Delete %d, or ask", l.Created-l.Limit+1)
	}
	return problem.Conflict("organization_limit_reached",
		fmt.Sprintf("You created %d %s, and your limit is %d. %s the operator of this instance for more.", l.Created, noun, l.Limit, way))
}

func (s *Service) created(ctx context.Context, db database.Querier, userID string) (own CreationLimit, err error) {
	err = db.QueryRow(ctx, `SELECT organizations_created(id), coalesce(organization_limit, $2) FROM users WHERE id = $1`, userID, s.perAccount).Scan(&own.Created, &own.Limit)
	if err != nil {
		return own, fmt.Errorf("count organizations of the account: %w", err)
	}
	return own, nil
}

func (s *Service) CreationLimit(ctx context.Context, userID string) (CreationLimit, error) {
	return s.created(ctx, s.pool, userID)
}

const orgColumns = `o.id::text, o.slug, o.name, o.kind,
	EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = o.id),
	(SELECT s.notice FROM organization_suspensions s WHERE s.organization_id = o.id), o.created_at, o.two_step_required_at IS NOT NULL,
	` + quotas.StandingOfOrganization

func scanOrg(row pgx.CollectableRow) (Organization, error) {
	var o Organization
	return o, row.Scan(&o.ID, &o.Slug, &o.Name, &o.Kind, &o.Suspended, &o.Notice, &o.CreatedAt, &o.RequiresTwoStep, &o.Standing)
}

func (s *Service) ListOrganizations(ctx context.Context, p authz.Principal, page paging.Page) (paging.List[Organization], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Organization]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+orgColumns+`
		FROM organizations o JOIN memberships m ON m.organization_id = o.id
		WHERE m.user_id = $1
			AND ($2 = '' OR o.id = nullif($2, '')::uuid)
			AND ($3::timestamptz IS NULL OR (o.created_at, o.id) > ($3, $4::uuid))
		ORDER BY o.created_at, o.id
		LIMIT $5`, p.UserID, keyOrg(p), at, id, page.Limit+1)
	if err != nil {
		return paging.List[Organization]{}, fmt.Errorf("list organizations: %w", err)
	}
	orgs, err := pgx.CollectRows(rows, scanOrg)
	if err != nil {
		return paging.List[Organization]{}, fmt.Errorf("read organizations: %w", err)
	}
	return paging.Cut(orgs, page.Limit, func(o Organization) paging.TimeCursor {
		return paging.TimeCursor{At: o.CreatedAt, ID: o.ID}
	}), nil
}

func keyOrg(p authz.Principal) string {
	if p.APIKey != nil {
		return p.APIKey.OrgID
	}
	return ""
}

func (s *Service) AccessOf(ctx context.Context, p authz.Principal) ([]OrganizationAccess, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+orgColumns+`, r.id::text, r.key, r.name, r.permissions, $3 AND o.two_step_required_at IS NOT NULL AND NOT uses_two_step(m.user_id)
		FROM memberships m
		JOIN organizations o ON o.id = m.organization_id
		JOIN roles r ON r.id = m.role_id
		WHERE m.user_id = $1 AND ($2 = '' OR o.id = nullif($2, '')::uuid)
		ORDER BY o.created_at, o.id`, p.UserID, keyOrg(p), p.APIKey == nil)
	if err != nil {
		return nil, fmt.Errorf("list access: %w", err)
	}
	access, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (OrganizationAccess, error) {
		var a OrganizationAccess
		err := row.Scan(&a.Organization.ID, &a.Organization.Slug, &a.Organization.Name, &a.Organization.Kind,
			&a.Organization.Suspended, &a.Organization.Notice, &a.Organization.CreatedAt, &a.Organization.RequiresTwoStep, &a.Organization.Standing,
			&a.Role.ID, &a.Role.Key, &a.Role.Name, &a.Permissions, &a.TwoStepSetupNeeded)
		if p.APIKey != nil {
			a.Permissions = a.Permissions.Intersect(p.APIKey.Scopes).Intersect(authz.Scopes)
		}
		return a, err
	})
	if err != nil {
		return nil, fmt.Errorf("read access: %w", err)
	}
	return access, nil
}

func (s *Service) GetOrganization(ctx context.Context, orgID string) (Organization, error) {
	return getOrg(ctx, s.pool, orgID)
}

func getOrg(ctx context.Context, db database.Querier, orgID string) (Organization, error) {
	rows, err := db.Query(ctx, `SELECT `+orgColumns+` FROM organizations o WHERE o.id = $1`, orgID)
	if err != nil {
		return Organization{}, fmt.Errorf("get organization: %w", err)
	}
	org, err := pgx.CollectExactlyOneRow(rows, scanOrg)
	if errors.Is(err, pgx.ErrNoRows) {
		return Organization{}, problem.NotFound("organization")
	}
	return org, err
}

func lockOrg(ctx context.Context, tx pgx.Tx, orgID string) error {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, orgID); err != nil {
		return fmt.Errorf("lock organization: %w", err)
	}
	return nil
}

func (s *Service) CreateOrganization(ctx context.Context, userID, name, slug string) (Organization, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	slug = fields.Slug("slug", slug, 2, 48)
	if reserved(slug) {
		fields.Add("slug", "is reserved by Parcel")
	}
	if err := fields.Err(); err != nil {
		return Organization{}, err
	}
	var org Organization
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
			return fmt.Errorf("lock account: %w", err)
		}
		own, err := s.created(ctx, tx, userID)
		if err != nil {
			return err
		}
		if own.Created >= own.Limit {
			return own.reached()
		}
		if org, err = insertOrg(ctx, tx, userID, name, slug, KindTeam); err != nil {
			return err
		}
		return recordOrg(ctx, tx, "organization.create", org)
	})
	if _, taken := database.UniqueViolation(err); taken {
		return Organization{}, slugTaken()
	}
	return org, err
}

func slugTaken() error {
	return problem.Conflict("slug_taken", "This slug is already in use.")
}

func insertOrg(ctx context.Context, tx pgx.Tx, ownerID, name, slug, kind string) (Organization, error) {
	var id string
	if err := tx.QueryRow(ctx, `
		INSERT INTO organizations (slug, name, kind, created_by, personal_user_id)
		VALUES ($1, $2, $3, $4, CASE WHEN $3 = 'personal' THEN $4::uuid END)
		RETURNING id::text`, slug, name, kind, ownerID).Scan(&id); err != nil {
		return Organization{}, fmt.Errorf("create organization: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO memberships (organization_id, user_id, role_id)
		SELECT $1, $2, id FROM roles WHERE organization_id IS NULL AND key = $3`, id, ownerID, authz.RoleOwner); err != nil {
		return Organization{}, fmt.Errorf("add owner: %w", err)
	}
	return getOrg(ctx, tx, id)
}

func reserved(slug string) bool {
	switch slug {
	case "account", "admin", "api", "app", "assets", "docs", "healthz", "help", "invite", "login", "logout", "metrics", "orgs",
		"readyz", "recover", "register", "report", "repository", "settings", "setup", "static", "support", "v1", "v2", "welcome":
		return true
	}
	return false
}

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

func (s *Service) CreatePersonalWorkspace(ctx context.Context, tx pgx.Tx, userID, name, email string) (Organization, error) {
	local, _, _ := strings.Cut(email, "@")
	base := strings.Trim(notSlug.ReplaceAllString(local, "-"), "-")
	if len(base) > 36 {
		base = strings.TrimRight(base[:36], "-")
	}
	if len(base) < 2 {
		base = "workspace"
	}
	var taken bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM organizations WHERE slug = $1)`, base).Scan(&taken); err != nil {
		return Organization{}, fmt.Errorf("check workspace slug: %w", err)
	}
	if taken || reserved(base) {
		base += "-" + strings.ToLower(rand.Text()[:8])
	}
	return insertOrg(ctx, tx, userID, name, base, KindPersonal)
}

func (s *Service) RenameOrganization(ctx context.Context, orgID, name string) (Organization, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	if err := fields.Err(); err != nil {
		return Organization{}, err
	}
	var org Organization
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE organizations SET name = $2, updated_at = now() WHERE id = $1`, orgID, name); err != nil {
			return fmt.Errorf("rename organization: %w", err)
		}
		var err error
		if org, err = getOrg(ctx, tx, orgID); err != nil {
			return err
		}
		return recordOrg(ctx, tx, "organization.update", org)
	})
	return org, err
}

func (s *Service) DeleteOrganization(ctx context.Context, orgID string) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		org, err := getOrg(ctx, tx, orgID)
		if err != nil {
			return err
		}
		if org.Kind == KindPersonal {
			return problem.Conflict("personal_workspace", "A personal workspace cannot be deleted.")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM organizations WHERE id = $1`, orgID); err != nil {
			return fmt.Errorf("delete organization: %w", err)
		}
		var left bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM counted_buckets WHERE organization_id = $1)`, orgID).Scan(&left); err != nil {
			return fmt.Errorf("find what is left of the organization: %w", err)
		}
		if left && org.State != quotas.NoLimit {
			return problem.Conflict("organization_not_empty", "Parcel is still receiving or deleting files of this organization. Try again in a few minutes. If this stays, ask the operator of this instance.")
		}
		return recordOrg(ctx, tx, "organization.delete", org)
	})
	if _, used := database.ForeignKeyViolation(err); used {
		return problem.Conflict("organization_not_empty", "Delete the projects in this organization first.")
	}
	return err
}

func recordOrg(ctx context.Context, tx pgx.Tx, action string, org Organization) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action:   action,
		OrgID:    org.ID,
		Resource: audit.Resource{Type: "organization", ID: &org.ID, Name: org.Name},
	})
}
