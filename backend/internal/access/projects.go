package access

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

type HolderType string

const (
	TeamHolder           HolderType = "team"
	MemberHolder         HolderType = "member"
	ServiceAccountHolder HolderType = "service_account"
)

type Holder struct {
	Type HolderType `json:"type"`
	ID   string     `json:"id"`
	Name string     `json:"name"`
}

type ProjectAccess struct {
	ID        string          `json:"id"`
	Holder    Holder          `json:"holder"`
	Role      tenancy.RoleRef `json:"role"`
	CreatedAt time.Time       `json:"created_at"`
}

type ProjectRef struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type HolderAccess struct {
	ID        string          `json:"id"`
	Project   ProjectRef      `json:"project"`
	Role      tenancy.RoleRef `json:"role"`
	Team      *TeamRef        `json:"team"`
	CreatedAt time.Time       `json:"created_at"`
}

type TeamRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type MemberAccess struct {
	Role tenancy.RoleRef `json:"role"`
	paging.List[HolderAccess]
}

const selectAccess = `
	SELECT a.id::text, CASE WHEN a.team_id IS NOT NULL THEN 'team' WHEN a.user_id IS NOT NULL THEN 'member' ELSE 'service_account' END,
		coalesce(a.team_id, a.user_id, a.service_account_id)::text, coalesce(t.name, u.name, s.name), r.id::text, r.key, r.name, a.created_at
	FROM project_access a
	JOIN roles r ON r.id = a.role_id
	LEFT JOIN teams t ON t.id = a.team_id
	LEFT JOIN users u ON u.id = a.user_id
	LEFT JOIN service_accounts s ON s.id = a.service_account_id
	WHERE a.organization_id = $1 AND a.project_id = $2 `

func scanAccess(row pgx.CollectableRow) (ProjectAccess, error) {
	var a ProjectAccess
	return a, row.Scan(&a.ID, &a.Holder.Type, &a.Holder.ID, &a.Holder.Name, &a.Role.ID, &a.Role.Key, &a.Role.Name, &a.CreatedAt)
}

func (s *Service) ListProjectAccess(ctx context.Context, grant authz.Grant, page paging.Page) (paging.List[ProjectAccess], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[ProjectAccess]{}, err
	}
	rows, err := s.pool.Query(ctx, selectAccess+`AND ($3::timestamptz IS NULL OR (a.created_at, a.id) > ($3, $4::uuid)) ORDER BY a.created_at, a.id LIMIT $5`,
		grant.OrgID, grant.ProjectID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[ProjectAccess]{}, fmt.Errorf("list project access: %w", err)
	}
	list, err := pgx.CollectRows(rows, scanAccess)
	if err != nil {
		return paging.List[ProjectAccess]{}, fmt.Errorf("read project access: %w", err)
	}
	return paging.Cut(list, page.Limit, func(a ProjectAccess) paging.TimeCursor {
		return paging.TimeCursor{At: a.CreatedAt, ID: a.ID}
	}), nil
}

func (s *Service) ProjectsOf(ctx context.Context, grant authz.Grant, holder authz.Holder, page paging.Page) (paging.List[HolderAccess], error) {
	var err error
	if holder.TeamID != "" {
		_, err = findTeam(ctx, s.pool, grant, holder.TeamID)
	} else {
		_, err = findServiceAccount(ctx, s.pool, grant.OrgID, holder.ServiceAccountID)
	}
	if err != nil {
		return paging.List[HolderAccess]{}, err
	}
	return s.accessOf(ctx, grant, holder, page)
}

func (s *Service) AccessOfMember(ctx context.Context, grant authz.Grant, userID string, page paging.Page) (MemberAccess, error) {
	var access MemberAccess
	err := s.pool.QueryRow(ctx, `SELECT r.id::text, r.key, r.name FROM memberships m JOIN roles r ON r.id = m.role_id WHERE m.organization_id = $1 AND m.user_id = $2`,
		grant.OrgID, userID).Scan(&access.Role.ID, &access.Role.Key, &access.Role.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return access, problem.NotFound("member")
	}
	if err != nil {
		return access, fmt.Errorf("read role of member: %w", err)
	}
	access.List, err = s.accessOf(ctx, grant, authz.Holder{UserID: userID}, page)
	return access, err
}

func (s *Service) accessOf(ctx context.Context, grant authz.Grant, holder authz.Holder, page paging.Page) (paging.List[HolderAccess], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[HolderAccess]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id::text, p.id::text, p.slug, p.name, r.id::text, r.key, r.name, t.id::text, t.name, a.created_at
		FROM project_access a JOIN projects p ON p.id = a.project_id JOIN roles r ON r.id = a.role_id LEFT JOIN teams t ON t.id = a.team_id
		WHERE a.organization_id = $1 AND (a.team_id = nullif($2, '')::uuid OR a.service_account_id = nullif($3, '')::uuid OR a.user_id = nullif($10, '')::uuid
			OR a.team_id IN (SELECT m.team_id FROM team_members m WHERE m.organization_id = $1 AND m.user_id = nullif($10, '')::uuid))
			AND ($4::timestamptz IS NULL OR (a.created_at, a.id) > ($4, $5::uuid))
			AND ($7 OR EXISTS (SELECT 1 FROM project_permissions o WHERE o.organization_id = $1 AND o.project_id = a.project_id AND o.actor_id = $8 AND o.permissions && $9))
		ORDER BY a.created_at, a.id LIMIT $6`,
		grant.OrgID, holder.TeamID, holder.ServiceAccountID, at, id, page.Limit+1, grant.ReachesProjects(), grant.ActorID(), authz.InProject, holder.UserID)
	if err != nil {
		return paging.List[HolderAccess]{}, fmt.Errorf("list projects with access: %w", err)
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (HolderAccess, error) {
		var a HolderAccess
		var teamID, teamName *string
		err := row.Scan(&a.ID, &a.Project.ID, &a.Project.Slug, &a.Project.Name, &a.Role.ID, &a.Role.Key, &a.Role.Name, &teamID, &teamName, &a.CreatedAt)
		if teamID != nil && teamName != nil {
			a.Team = &TeamRef{ID: *teamID, Name: *teamName}
		}
		return a, err
	})
	if err != nil {
		return paging.List[HolderAccess]{}, fmt.Errorf("read projects with access: %w", err)
	}
	return paging.Cut(list, page.Limit, func(a HolderAccess) paging.TimeCursor {
		return paging.TimeCursor{At: a.CreatedAt, ID: a.ID}
	}), nil
}

func (s *Service) GiveProjectAccess(ctx context.Context, grant authz.Grant, holder Holder, roleID string) (ProjectAccess, error) {
	var fields validate.Fields
	if holder.Type != TeamHolder && holder.Type != MemberHolder && holder.Type != ServiceAccountHolder {
		fields.Add("holder.type", "must be team, member or service_account")
	}
	if !validate.UUID(holder.ID) {
		fields.Add("holder.id", "must be an ID")
	}
	if !validate.UUID(roleID) {
		fields.Add("role_id", "must be a role ID")
	}
	if err := fields.Err(); err != nil {
		return ProjectAccess{}, err
	}
	holder.ID = strings.ToLower(holder.ID)
	var given ProjectAccess
	err := tenancy.Administer(ctx, s.pool, grant, authz.ProjectGrant, func(tx pgx.Tx, grant authz.Grant) error {
		if err := checkHolder(grant, holder); err != nil {
			return err
		}
		role, err := roleForProject(ctx, tx, grant, roleID)
		if err != nil {
			return err
		}
		column, err := holderColumn(ctx, tx, grant.OrgID, holder)
		if err != nil {
			return err
		}
		if err := requireRoom(ctx, tx, maxPerProject, "teams, members and service accounts with access to a project", `project_access WHERE project_id = $1`, grant.ProjectID); err != nil {
			return err
		}
		if err := requireRoom(ctx, tx, maxPerHolder, "projects for one team, member or service account",
			`project_access WHERE organization_id = $1 AND `+column+` = $2`, grant.OrgID, holder.ID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO project_access (organization_id, project_id, role_id, `+column+`) VALUES ($1, $2, $3, $4) RETURNING id::text`,
			grant.OrgID, grant.ProjectID, role.ID, holder.ID).Scan(&id); err != nil {
			return fmt.Errorf("give project access: %w", err)
		}
		if given, err = findAccess(ctx, tx, grant, id); err != nil {
			return err
		}
		return recordAccess(ctx, tx, "project_access.create", grant, given, map[string]any{"role": given.Role.Label()})
	})
	if constraint, _ := database.UniqueViolation(err); constraint == "project_access_once" {
		return ProjectAccess{}, problem.Conflict("access_exists", "They already have access to this project. Change their role instead.")
	}
	return given, err
}

func (s *Service) ChangeProjectAccess(ctx context.Context, grant authz.Grant, accessID, roleID string) (ProjectAccess, error) {
	if !validate.UUID(roleID) {
		return ProjectAccess{}, problem.InvalidField("role_id", "must be a role ID")
	}
	var after ProjectAccess
	err := tenancy.Administer(ctx, s.pool, grant, authz.ProjectGrant, func(tx pgx.Tx, grant authz.Grant) error {
		before, err := managedAccess(ctx, tx, grant, accessID)
		if err != nil {
			return err
		}
		if err := checkHolder(grant, before.Holder); err != nil {
			return err
		}
		role, err := roleForProject(ctx, tx, grant, roleID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE project_access SET role_id = $2 WHERE id = $1`, before.ID, role.ID); err != nil {
			return fmt.Errorf("change project access: %w", err)
		}
		after = before
		after.Role = role.Ref()
		return recordAccess(ctx, tx, "project_access.update", grant, after, map[string]any{"from": before.Role.Label(), "to": after.Role.Label()})
	})
	return after, err
}

func (s *Service) EndProjectAccess(ctx context.Context, grant authz.Grant, accessID string) error {
	return tenancy.Administer(ctx, s.pool, grant, authz.ProjectGrant, func(tx pgx.Tx, grant authz.Grant) error {
		access, err := managedAccess(ctx, tx, grant, accessID)
		if err != nil {
			return err
		}
		if grant.ServiceAccountID != "" {
			if err := checkHolder(grant, access.Holder); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM project_access WHERE id = $1`, access.ID); err != nil {
			return fmt.Errorf("end project access: %w", err)
		}
		return recordAccess(ctx, tx, "project_access.delete", grant, access, map[string]any{"role": access.Role.Label()})
	})
}

func checkHolder(grant authz.Grant, holder Holder) error {
	if holder.Type == MemberHolder && holder.ID == grant.UserID || holder.Type == ServiceAccountHolder && grant.ServiceAccountID != "" {
		return ownAccess()
	}
	return nil
}

func holderColumn(ctx context.Context, tx pgx.Tx, orgID string, holder Holder) (string, error) {
	table, column, key := "teams", "team_id", "id"
	switch holder.Type {
	case MemberHolder:
		table, column, key = "memberships", "user_id", "user_id"
	case ServiceAccountHolder:
		table, column, key = "service_accounts", "service_account_id", "id"
	}
	var known bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM `+table+` WHERE organization_id = $1 AND `+key+` = $2)`, orgID, holder.ID).Scan(&known); err != nil {
		return "", fmt.Errorf("find holder: %w", err)
	}
	if !known {
		return "", problem.InvalidField("holder.id", "is not in this organization")
	}
	return column, nil
}

func roleForProject(ctx context.Context, tx pgx.Tx, grant authz.Grant, roleID string) (tenancy.Role, error) {
	role, err := tenancy.FindRole(ctx, tx, grant.OrgID, roleID)
	if errors.Is(err, problem.NotFound("role")) {
		return tenancy.Role{}, problem.InvalidField("role_id", "is not a role in this organization")
	}
	if err != nil {
		return tenancy.Role{}, err
	}
	if role.Key == authz.RoleOwner {
		return tenancy.Role{}, problem.InvalidField("role_id", "is the Owner role, which is for the whole organization")
	}
	role.Permissions = role.Permissions.Intersect(authz.InProject)
	if len(role.Permissions) == 0 {
		return tenancy.Role{}, problem.InvalidField("role_id", "has no permission that counts in a project")
	}
	return role, tenancy.MayManage(grant, role)
}

func findAccess(ctx context.Context, tx pgx.Tx, grant authz.Grant, accessID string) (ProjectAccess, error) {
	rows, err := tx.Query(ctx, selectAccess+`AND a.id = $3`, grant.OrgID, grant.ProjectID, accessID)
	if err != nil {
		return ProjectAccess{}, fmt.Errorf("get project access: %w", err)
	}
	access, err := pgx.CollectExactlyOneRow(rows, scanAccess)
	if errors.Is(err, pgx.ErrNoRows) {
		return ProjectAccess{}, problem.NotFound("project access")
	}
	return access, err
}

func managedAccess(ctx context.Context, tx pgx.Tx, grant authz.Grant, accessID string) (ProjectAccess, error) {
	access, err := findAccess(ctx, tx, grant, accessID)
	if err != nil {
		return ProjectAccess{}, err
	}
	role, err := tenancy.FindRole(ctx, tx, grant.OrgID, access.Role.ID)
	if err != nil {
		return ProjectAccess{}, err
	}
	role.Permissions = role.Permissions.Intersect(authz.InProject)
	return access, tenancy.MayManage(grant, role)
}

func recordAccess(ctx context.Context, tx pgx.Tx, action string, grant authz.Grant, a ProjectAccess, details map[string]any) error {
	details["holder"] = a.Holder
	return audit.Record(ctx, tx, audit.Entry{
		Action: action, OrgID: grant.OrgID, ProjectID: grant.ProjectID,
		Resource: audit.Resource{Type: "project_access", ID: &a.ID, Name: a.Holder.Name}, Metadata: details,
	})
}
