package tenancy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Role struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	BuiltIn     bool      `json:"built_in"`
	Permissions authz.Set `json:"permissions"`
	Holders     Holders   `json:"holders"`
	Assigned    int       `json:"assigned"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Holders struct {
	Members         int `json:"members"`
	Teams           int `json:"teams"`
	ServiceAccounts int `json:"service_accounts"`
}

func (r Role) Ref() RoleRef {
	return RoleRef{ID: r.ID, Key: r.Key, Name: r.Name}
}

func (r RoleRef) Label() string {
	if authz.IsBuiltInRoleName(r.Name) {
		return r.Key
	}
	return r.Name
}

var selectRoles = `
	SELECT r.id::text, r.key, r.name, r.description, r.organization_id IS NULL, r.permissions, (
			SELECT jsonb_build_object('members', count(DISTINCT user_id), 'teams', count(DISTINCT team_id), 'service_accounts', count(DISTINCT service_account_id))
			FROM (
				SELECT user_id, team_id, service_account_id FROM project_access a WHERE role_id = r.id AND organization_id = $1 AND ` + authz.Reached("a.project_id", 2) + `
				UNION ALL SELECT user_id, NULL, NULL FROM memberships WHERE role_id = r.id AND organization_id = $1
				UNION ALL SELECT NULL, NULL, id FROM service_accounts WHERE role_id = r.id AND organization_id = $1
			) h
		),
		(SELECT count(*) FROM memberships m WHERE m.role_id = r.id AND m.organization_id = $1)
		+ (SELECT count(*) FROM invitations i WHERE i.role_id = r.id AND i.organization_id = $1 AND i.expires_at > now())
		+ (SELECT count(*) FROM service_accounts s WHERE s.role_id = r.id AND s.organization_id = $1)
		+ (SELECT count(*) FROM project_access a WHERE a.role_id = r.id AND a.organization_id = $1 AND ` + authz.Reached("a.project_id", 2) + `),
		r.updated_at
	FROM roles r WHERE (r.organization_id IS NULL OR r.organization_id = $1) `

func (s *Service) ListRoles(ctx context.Context, grant authz.Grant) (paging.List[Role], error) {
	rows, err := s.pool.Query(ctx, selectRoles+`ORDER BY r.position, r.name, r.id`, grant.OrgID, grant.OnlyProjectsOf())
	if err != nil {
		return paging.List[Role]{}, fmt.Errorf("list roles: %w", err)
	}
	roles, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Role])
	return paging.Whole(roles), err
}

func FindRole(ctx context.Context, db database.Querier, grant authz.Grant, roleID string) (Role, error) {
	rows, err := db.Query(ctx, selectRoles+`AND r.id = $3`, grant.OrgID, grant.OnlyProjectsOf(), roleID)
	if err != nil {
		return Role{}, fmt.Errorf("get role: %w", err)
	}
	role, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Role])
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, problem.NotFound("role")
	}
	return role, err
}

func RoleForGrant(ctx context.Context, db database.Querier, grant authz.Grant, roleID string) (Role, error) {
	role, err := FindRole(ctx, db, grant, roleID)
	if errors.Is(err, problem.NotFound("role")) {
		return Role{}, problem.InvalidField("role_id", "is not a role in this organization")
	}
	if err != nil {
		return Role{}, err
	}
	return role, MayManage(grant, role)
}

func MayManage(grant authz.Grant, role Role) error {
	if !grant.Permissions.Covers(role.Permissions) {
		return problem.Forbidden("role_exceeds_your_own", fmt.Sprintf("The %s role has permissions you do not have.", role.Name))
	}
	return nil
}
