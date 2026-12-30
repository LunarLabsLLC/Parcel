package authz

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type Holder struct {
	TeamID           string
	UserID           string
	ServiceAccountID string
}

func Reached(projectID string, only int) string {
	return fmt.Sprintf(`($%[2]d::uuid IS NULL OR EXISTS (
		SELECT 1 FROM project_permissions o WHERE o.organization_id = $1 AND o.project_id = %[1]s AND o.actor_id = $%[2]d AND o.permissions && '{%[3]s}'))`,
		projectID, only, strings.Join(names(InProject), ","))
}

func (g Grant) OnlyProjectsOf() *string {
	if len(g.orgRole.Intersect(InProject)) > 0 {
		return nil
	}
	actorID := g.ActorID()
	return &actorID
}

func (g Grant) ReadsProjects() (every bool, onlyOf string) {
	if g.Permissions.Has(ProjectRead) {
		return true, ""
	}
	if g.WithAccess(Set{ProjectRead}).Has(ProjectRead) {
		return false, g.ActorID()
	}
	return false, ""
}

func (g Grant) WithAccess(projectAccess Set) Set {
	return g.with(projectAccess).Permissions
}

func (g Grant) In(ctx context.Context, db database.Querier, projectID string) (Grant, error) {
	var projectAccess Set
	err := db.QueryRow(ctx, `SELECT ARRAY(SELECT DISTINCT unnest(permissions) FROM project_permissions WHERE organization_id = $1 AND project_id = $2 AND actor_id = $3)`,
		g.OrgID, projectID, g.ActorID()).Scan(&projectAccess)
	if err != nil {
		return Grant{}, fmt.Errorf("read project access: %w", err)
	}
	return g.with(projectAccess), nil
}

func (g Grant) RequireAccessOf(ctx context.Context, db database.Querier, holder Holder) error {
	rows, err := db.Query(ctx, `
		SELECT r.permissions, ARRAY(
			SELECT DISTINCT unnest(o.permissions) FROM project_permissions o WHERE o.organization_id = $1 AND o.project_id = a.project_id AND o.actor_id = $5)
		FROM project_access a JOIN roles r ON r.id = a.role_id
		WHERE a.organization_id = $1 AND (a.team_id = nullif($2, '')::uuid OR a.user_id = nullif($3, '')::uuid OR a.service_account_id = nullif($4, '')::uuid
			OR a.team_id IN (SELECT t.team_id FROM team_members t WHERE t.organization_id = $1 AND t.user_id = nullif($3, '')::uuid))`,
		g.OrgID, holder.TeamID, holder.UserID, holder.ServiceAccountID, g.ActorID())
	if err != nil {
		return fmt.Errorf("read project access: %w", err)
	}
	var theirs, own Set
	_, err = pgx.ForEachRow(rows, []any{&theirs, &own}, func() error {
		if !g.WithAccess(own).Covers(theirs.Intersect(InProject)) {
			return problem.Forbidden("role_exceeds_your_own", "This includes access to a project that you do not have yourself.")
		}
		return nil
	})
	return err
}
