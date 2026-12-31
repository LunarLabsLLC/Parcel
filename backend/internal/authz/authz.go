package authz

import (
	"cmp"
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
	RecentSignIn = time.Hour
	FreshSignIn  = 5 * time.Minute
	IdleTimeout  = 7 * 24 * time.Hour
)

type Principal struct {
	UserID     string
	UserName   string
	SessionID  string
	SignedInAt time.Time
	APIKey     *APIKeyPrincipal

	ServiceAccountID   string
	ServiceAccountName string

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
	Prefix    string
	PublicID  string
	ExpiresAt *time.Time

	ShareLifetime *int64
}

func (k APIKeyPrincipal) allows(grant Grant) bool {
	return k.OrgID == grant.OrgID && (k.ProjectID == "" || k.ProjectID == grant.ProjectID) && (k.BucketID == "" || k.BucketID == grant.BucketID)
}

func (k APIKeyPrincipal) limit(p Principal) Set {
	switch {
	case k.S3 && p.ServiceAccountID != "":
		return k.Scopes.Intersect(ServiceAccountS3Scopes)
	case k.S3:
		return k.Scopes.Intersect(S3Scopes).WithListing()
	case p.ServiceAccountID != "":
		return k.Scopes.Intersect(ServiceAccountScopes)
	}
	return k.Scopes.Intersect(Scopes)
}

func (p Principal) actorID() string {
	return cmp.Or(p.UserID, p.ServiceAccountID)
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

func (p Principal) SignedInWithin(limit time.Duration) bool {
	return time.Since(p.SignedInAt) <= limit
}

func (p Principal) NeedsSignInWithin(limit time.Duration) error {
	if p.SignedInWithin(limit) {
		return nil
	}
	minutes := int(limit.Minutes())
	refusal := problem.Forbidden("recent_sign_in_required", fmt.Sprintf("Sign in again to do this. It needs a sign-in from the last %d minutes.", minutes))
	refusal.SignInMaxAge = minutes
	return refusal
}

func (p Principal) SignInChangeLimit() time.Duration {
	if p.InstanceAdmin {
		return FreshSignIn
	}
	return RecentSignIn
}

func (p Principal) StillSignedIn(ctx context.Context, db database.Querier) error {
	held, err := db.Exec(ctx, `SELECT 1 FROM sessions WHERE id = $1 FOR NO KEY UPDATE`, p.SessionID)
	if err != nil {
		return fmt.Errorf("check session: %w", err)
	}
	if held.RowsAffected() == 0 {
		return Unauthenticated()
	}
	return nil
}

func Unauthenticated() error {
	return problem.New(http.StatusUnauthorized, "unauthenticated", "Sign in or send an API key.")
}

func StillInstanceAdmin(ctx context.Context, db database.Querier, userID string) error {
	var is bool
	if err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE id = $1 AND instance_admin AND disabled_at IS NULL)`, userID).Scan(&is); err != nil {
		return fmt.Errorf("check administrator: %w", err)
	}
	if !is {
		return InstanceAdminRequired()
	}
	return nil
}

func InstanceAdminRequired() error {
	return problem.Forbidden("instance_admin_required", "Only an administrator of this instance can do this.")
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

	AnyProject bool

	TeamID string
	AsLead bool
}

type Grant struct {
	OrgID            string
	ProjectID        string
	BucketID         string
	UserID           string
	ServiceAccountID string
	Permissions      Set
	RolePermissions  Set

	TeamID string
	AsLead bool

	orgRole  Set
	keyLimit Set
}

func (g Grant) ActorID() string {
	return cmp.Or(g.UserID, g.ServiceAccountID)
}

func (g Grant) KeepServiceAccount(ctx context.Context, tx pgx.Tx) error {
	if g.ServiceAccountID == "" {
		return nil
	}
	kept, err := tx.Exec(ctx, `SELECT 1 FROM service_accounts WHERE id = $1 FOR KEY SHARE`, g.ServiceAccountID)
	if err != nil {
		return fmt.Errorf("keep service account: %w", err)
	}
	if kept.RowsAffected() == 0 {
		return Unauthenticated()
	}
	return nil
}

func (g Grant) with(projectAccess Set) Grant {
	g.RolePermissions = g.orgRole.Union(projectAccess.Intersect(InProject))
	g.Permissions = g.RolePermissions
	if g.keyLimit != nil {
		g.Permissions = g.RolePermissions.WithListing().Intersect(g.keyLimit)
	}
	return g
}

func (g Grant) ReachesProjects() bool {
	return len(g.RolePermissions.Intersect(InProject)) > 0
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
	return problem.Forbidden("permission_denied", fmt.Sprintf("This needs the %s permission.", strings.Join(names(anyOf), " or ")))
}

func names(permissions []Permission) []string {
	names := make([]string, len(permissions))
	for i, p := range permissions {
		names[i] = string(p)
	}
	return names
}

type Authorizer struct {
	db database.Querier
}

func New(db database.Querier) *Authorizer {
	return &Authorizer{db: db}
}

func (a *Authorizer) Authorize(ctx context.Context, p Principal, target Target, anyOf ...Permission) (Grant, error) {
	if p.actorID() == "" || target.Org == "" || (target.Bucket != "" && target.Project == "") {
		return Grant{}, Unauthenticated()
	}
	grant, projectAccess, err := a.resolve(ctx, p, target)
	if err != nil {
		return Grant{}, err
	}
	if p.APIKey != nil {
		if !p.APIKey.allows(grant) {
			return Grant{}, notFound(target)
		}
		grant.keyLimit = p.APIKey.limit(p)
	}
	if target.AnyProject {
		if grant.keyLimit != nil {
			err = require(grant.keyLimit, anyOf)
		}
		return grant.with(nil), err
	}
	grant = grant.with(projectAccess)
	if target.Project != "" && !grant.ReachesProjects() {
		return Grant{}, notFound(target)
	}
	err = grant.Require(anyOf...)
	if err != nil && target.AsLead && p.APIKey == nil {
		grant.TeamID = target.TeamID
		if grant.AsLead, err = a.leads(ctx, grant); err == nil && !grant.AsLead {
			err = grant.Require(anyOf...)
		}
	}
	return grant, err
}

func (a *Authorizer) leads(ctx context.Context, grant Grant) (bool, error) {
	if grant.TeamID != "" && !validate.UUID(grant.TeamID) {
		return false, nil
	}
	var leads bool
	err := a.db.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM team_members WHERE organization_id = $1 AND user_id = $2 AND lead AND ($3 = '' OR team_id = nullif($3, '')::uuid))`,
		grant.OrgID, grant.UserID, grant.TeamID).Scan(&leads)
	if err != nil {
		return false, fmt.Errorf("find led teams: %w", err)
	}
	return leads, nil
}

func (a *Authorizer) resolve(ctx context.Context, p Principal, target Target) (grant Grant, projectAccess Set, err error) {
	orgID, orgSlug := reference(target.Org)
	projectID, projectSlug := reference(target.Project)
	bucketID, bucketName := reference(target.Bucket)
	grant.UserID, grant.ServiceAccountID = p.UserID, p.ServiceAccountID
	var suspended, shutOut bool
	err = a.db.QueryRow(ctx, `
		SELECT o.id::text, coalesce(p.id::text, ''), coalesce(b.id::text, ''), r.permissions,
			ARRAY(SELECT DISTINCT unnest(a.permissions) FROM project_permissions a WHERE a.organization_id = o.id AND a.actor_id = m.actor_id AND a.project_id = p.id),
			EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = o.id),
			$8 AND o.two_step_required_at IS NOT NULL AND NOT uses_two_step(m.user_id)
		FROM (
			SELECT organization_id, role_id, user_id AS actor_id, user_id FROM memberships WHERE user_id = nullif($1, '')::uuid
			UNION ALL
			SELECT organization_id, role_id, id, NULL FROM service_accounts WHERE id = nullif($9, '')::uuid AND disabled_at IS NULL
		) m
		JOIN organizations o ON o.id = m.organization_id
		JOIN roles r ON r.id = m.role_id AND (r.organization_id IS NULL OR r.organization_id = o.id)
		LEFT JOIN projects p ON p.organization_id = o.id AND (p.id = $4 OR p.slug = $5)
		LEFT JOIN buckets b ON b.organization_id = o.id AND b.project_id = p.id AND (b.id = $6 OR b.name = $7)
		WHERE o.id = $2 OR o.slug = $3`,
		p.UserID, orgID, orgSlug, projectID, projectSlug, bucketID, bucketName, p.APIKey == nil, p.ServiceAccountID,
	).Scan(&grant.OrgID, &grant.ProjectID, &grant.BucketID, &grant.orgRole, &projectAccess, &suspended, &shutOut)
	if errors.Is(err, pgx.ErrNoRows) {
		return Grant{}, nil, notFound(target)
	}
	if err != nil {
		return Grant{}, nil, fmt.Errorf("resolve access: %w", err)
	}
	if suspended {
		return Grant{}, nil, problem.Forbidden("organization_suspended", "The operator of this instance has suspended this organization.")
	}
	if shutOut && !target.Leaving {
		return Grant{}, nil, problem.Forbidden("two_step_required", "This organization requires two-step sign-in. Set up a passkey or an authenticator app to open it.")
	}
	if (target.Project != "" && grant.ProjectID == "") || (target.Bucket != "" && grant.BucketID == "") {
		return Grant{}, nil, notFound(target)
	}
	return grant, projectAccess, nil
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
