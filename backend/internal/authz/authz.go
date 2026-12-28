package authz

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	recentSignIn = time.Hour
	IdleTimeout  = 7 * 24 * time.Hour
)

type Principal struct {
	UserID     string
	UserName   string
	SessionID  string
	SignedInAt time.Time
	APIKey     *APIKeyPrincipal

	InstanceAdmin bool
}

type APIKeyPrincipal struct {
	ID        string
	Name      string
	OrgID     string
	ProjectID string
	BucketID  string
	Scopes    Set
	S3        bool

	ShareLifetime *int64
}

func (k APIKeyPrincipal) allows(grant Grant) bool {
	return k.OrgID == grant.OrgID && (k.ProjectID == "" || k.ProjectID == grant.ProjectID) && (k.BucketID == "" || k.BucketID == grant.BucketID)
}

func (p Principal) ID() string {
	if p.APIKey != nil {
		return p.APIKey.ID
	}
	return p.UserID
}

func (p Principal) IsSessionOf(userID string) bool {
	return p.APIKey == nil && p.UserID == userID
}

func (p Principal) SignedInRecently() bool {
	return time.Since(p.SignedInAt) <= recentSignIn
}

func (p Principal) StillSignedIn(ctx context.Context, db database.Querier) error {
	var live bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sessions WHERE id = $1)`, p.SessionID).Scan(&live); err != nil {
		return fmt.Errorf("check session: %w", err)
	}
	if !live {
		return Unauthenticated()
	}
	return nil
}

func Unauthenticated() error {
	return problem.New(http.StatusUnauthorized, "unauthenticated", "Sign in or send an API key.")
}

type principalKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, p)
}

func PrincipalFrom(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey{}).(Principal)
	return p, ok
}

type Target struct {
	Org     string
	Project string
	Bucket  string
	Leaving bool
}

type Grant struct {
	OrgID           string
	ProjectID       string
	BucketID        string
	UserID          string
	Permissions     Set
	RolePermissions Set
}

func (g Grant) Require(anyOf ...Permission) error {
	return require(g.Permissions, anyOf)
}

func (g Grant) RequireOfRole(anyOf ...Permission) error {
	return require(g.RolePermissions, anyOf)
}

func require(held Set, anyOf []Permission) error {
	if slices.ContainsFunc(anyOf, held.Has) {
		return nil
	}
	return problem.Forbidden("permission_denied", fmt.Sprintf("This needs the %s permission.", join(anyOf)))
}

func join(permissions []Permission) string {
	names := make([]string, len(permissions))
	for i, p := range permissions {
		names[i] = string(p)
	}
	return strings.Join(names, " or ")
}

type Authorizer struct {
	db database.Querier
}

func New(db database.Querier) *Authorizer {
	return &Authorizer{db: db}
}

func (a *Authorizer) Authorize(ctx context.Context, p Principal, target Target, anyOf ...Permission) (Grant, error) {
	if p.UserID == "" || target.Org == "" || (target.Bucket != "" && target.Project == "") {
		return Grant{}, Unauthenticated()
	}
	grant, err := a.resolve(ctx, p, target)
	if err != nil {
		return Grant{}, err
	}
	grant.UserID, grant.RolePermissions = p.UserID, grant.Permissions
	if p.APIKey != nil {
		if !p.APIKey.allows(grant) {
			return Grant{}, notFound(target)
		}
		grant.Permissions = grant.Permissions.Intersect(p.APIKey.Scopes).Intersect(Scopes)
	}
	if err := grant.Require(anyOf...); err != nil {
		return Grant{}, err
	}
	return grant, nil
}

func (a *Authorizer) resolve(ctx context.Context, p Principal, target Target) (Grant, error) {
	orgID, orgSlug := reference(target.Org)
	projectID, projectSlug := reference(target.Project)
	bucketID, bucketName := reference(target.Bucket)
	var grant Grant
	var suspended, shutOut bool
	err := a.db.QueryRow(ctx, `
		SELECT o.id::text, coalesce(p.id::text, ''), coalesce(b.id::text, ''), r.permissions,
			EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = o.id),
			$8 AND o.two_step_required_at IS NOT NULL AND NOT uses_two_step(m.user_id)
		FROM memberships m
		JOIN organizations o ON o.id = m.organization_id
		JOIN roles r ON r.id = m.role_id AND (r.organization_id IS NULL OR r.organization_id = o.id)
		LEFT JOIN projects p ON p.organization_id = o.id AND (p.id = $4 OR p.slug = $5)
		LEFT JOIN buckets b ON b.organization_id = o.id AND b.project_id = p.id AND (b.id = $6 OR b.name = $7)
		WHERE m.user_id = $1 AND (o.id = $2 OR o.slug = $3)`,
		p.UserID, orgID, orgSlug, projectID, projectSlug, bucketID, bucketName, p.APIKey == nil,
	).Scan(&grant.OrgID, &grant.ProjectID, &grant.BucketID, &grant.Permissions, &suspended, &shutOut)
	if errors.Is(err, pgx.ErrNoRows) {
		return Grant{}, notFound(target)
	}
	if err != nil {
		return Grant{}, fmt.Errorf("resolve access: %w", err)
	}
	if suspended {
		return Grant{}, problem.Forbidden("organization_suspended", "The operator of this instance has suspended this organization.")
	}
	if shutOut && !target.Leaving {
		return Grant{}, problem.Forbidden("two_step_required", "This organization requires two-step sign-in. Set up a passkey or an authenticator app to open it.")
	}
	if (target.Project != "" && grant.ProjectID == "") || (target.Bucket != "" && grant.BucketID == "") {
		return Grant{}, notFound(target)
	}
	return grant, nil
}

func reference(ref string) (id pgtype.UUID, slug pgtype.Text) {
	if ref == "" {
		return id, slug
	}
	if validate.UUID(ref) && id.Scan(ref) == nil {
		return id, slug
	}
	return pgtype.UUID{}, pgtype.Text{String: ref, Valid: true}
}

func notFound(target Target) error {
	switch {
	case target.Bucket != "":
		return problem.NotFound("bucket")
	case target.Project != "":
		return problem.NotFound("project")
	default:
		return problem.NotFound("organization")
	}
}

func SyncBuiltInRoles(ctx context.Context, db database.Querier) error {
	for position, role := range builtInRoles {
		_, err := db.Exec(ctx, `
			INSERT INTO roles (key, name, permissions, position) VALUES ($1, $2, $3, $4)
			ON CONFLICT (organization_id, key) DO UPDATE
			SET name = EXCLUDED.name, permissions = EXCLUDED.permissions, position = EXCLUDED.position
			WHERE (roles.name, roles.permissions, roles.position) IS DISTINCT FROM (EXCLUDED.name, EXCLUDED.permissions, EXCLUDED.position)`,
			role.key, role.name, role.permissions, position)
		if err != nil {
			return fmt.Errorf("sync built-in role %s: %w", role.key, err)
		}
	}
	return nil
}
