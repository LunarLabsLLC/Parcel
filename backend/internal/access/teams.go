package access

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
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

type Team struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Members     int       `json:"member_count"`
	Projects    int       `json:"project_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type TeamMember struct {
	UserID  string    `json:"user_id"`
	Email   string    `json:"email"`
	Name    string    `json:"name"`
	AddedAt time.Time `json:"added_at"`
}

const selectTeams = `
	SELECT t.id::text, t.name, t.description, (SELECT count(*) FROM team_members m WHERE m.team_id = t.id),
		(SELECT count(*) FROM project_access a WHERE a.team_id = t.id), t.created_at
	FROM teams t WHERE t.organization_id = $1 `

func (s *Service) ListTeams(ctx context.Context, orgID string, page paging.Page) (paging.List[Team], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Team]{}, err
	}
	rows, err := s.pool.Query(ctx, selectTeams+`AND ($2::timestamptz IS NULL OR (t.created_at, t.id) > ($2, $3::uuid)) ORDER BY t.created_at, t.id LIMIT $4`,
		orgID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[Team]{}, fmt.Errorf("list teams: %w", err)
	}
	teams, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Team])
	if err != nil {
		return paging.List[Team]{}, fmt.Errorf("read teams: %w", err)
	}
	return paging.Cut(teams, page.Limit, func(t Team) paging.TimeCursor {
		return paging.TimeCursor{At: t.CreatedAt, ID: t.ID}
	}), nil
}

func (s *Service) Team(ctx context.Context, orgID, teamID string) (Team, error) {
	return findTeam(ctx, s.pool, orgID, teamID)
}

func findTeam(ctx context.Context, db database.Querier, orgID, teamID string) (Team, error) {
	rows, err := db.Query(ctx, selectTeams+`AND t.id = $2`, orgID, teamID)
	if err != nil {
		return Team{}, fmt.Errorf("get team: %w", err)
	}
	team, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Team])
	if errors.Is(err, pgx.ErrNoRows) {
		return Team{}, problem.NotFound("team")
	}
	return team, err
}

func (s *Service) CreateTeam(ctx context.Context, grant authz.Grant, name, description string) (Team, error) {
	var fields validate.Fields
	name, description = fields.Name("name", name), fields.Description("description", description)
	if err := fields.Err(); err != nil {
		return Team{}, err
	}
	var team Team
	err := tenancy.Administer(ctx, s.pool, grant, authz.TeamManage, func(tx pgx.Tx, grant authz.Grant) error {
		if err := requireRoom(ctx, tx, maxTeams, "teams in an organization", `teams WHERE organization_id = $1`, grant.OrgID); err != nil {
			return err
		}
		var id string
		err := tx.QueryRow(ctx, `INSERT INTO teams (organization_id, name, description) VALUES ($1, $2, $3) RETURNING id::text`,
			grant.OrgID, name, description).Scan(&id)
		if err != nil {
			return fmt.Errorf("create team: %w", err)
		}
		if team, err = findTeam(ctx, tx, grant.OrgID, id); err != nil {
			return err
		}
		return record(ctx, tx, "team.create", grant.OrgID, "team", team.ID, team.Name, map[string]any{"after": team.terms()})
	})
	return team, nameTaken(err)
}

func (s *Service) UpdateTeam(ctx context.Context, grant authz.Grant, teamID string, name, description *string) (Team, error) {
	if name == nil && description == nil {
		return Team{}, problem.InvalidField("body", "must change at least one field")
	}
	var after Team
	err := tenancy.Administer(ctx, s.pool, grant, authz.TeamManage, func(tx pgx.Tx, grant authz.Grant) error {
		before, err := findTeam(ctx, tx, grant.OrgID, teamID)
		if err != nil {
			return err
		}
		after = before
		var fields validate.Fields
		if name != nil {
			after.Name = fields.Name("name", *name)
		}
		if description != nil {
			after.Description = fields.Description("description", *description)
		}
		if err := fields.Err(); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE teams SET name = $2, description = $3 WHERE id = $1`, after.ID, after.Name, after.Description); err != nil {
			return fmt.Errorf("change team: %w", err)
		}
		return record(ctx, tx, "team.update", grant.OrgID, "team", after.ID, after.Name, map[string]any{"before": before.terms(), "after": after.terms()})
	})
	return after, nameTaken(err)
}

func (t Team) terms() map[string]any {
	return map[string]any{"name": t.Name, "description": t.Description}
}

func (s *Service) DeleteTeam(ctx context.Context, grant authz.Grant, teamID string) error {
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, team Team) error {
		if _, err := tx.Exec(ctx, `DELETE FROM teams WHERE id = $1`, team.ID); err != nil {
			return fmt.Errorf("delete team: %w", err)
		}
		return record(ctx, tx, "team.delete", grant.OrgID, "team", team.ID, team.Name, map[string]any{"members": team.Members, "projects": team.Projects})
	})
}

func (s *Service) changeTeam(ctx context.Context, grant authz.Grant, teamID string, change func(pgx.Tx, Team) error) error {
	return tenancy.Administer(ctx, s.pool, grant, authz.TeamManage, func(tx pgx.Tx, grant authz.Grant) error {
		team, err := findTeam(ctx, tx, grant.OrgID, teamID)
		if err != nil {
			return err
		}
		if err := grant.RequireAccessOf(ctx, tx, authz.Holder{TeamID: team.ID}); err != nil {
			return err
		}
		return change(tx, team)
	})
}

func (s *Service) TeamMembers(ctx context.Context, orgID, teamID string, page paging.Page) (paging.List[TeamMember], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[TeamMember]{}, err
	}
	if _, err := s.Team(ctx, orgID, teamID); err != nil {
		return paging.List[TeamMember]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT u.id::text, u.email, u.name, m.created_at FROM team_members m JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1 AND m.team_id = $2 AND ($3::timestamptz IS NULL OR (m.created_at, m.user_id) > ($3, $4::uuid))
		ORDER BY m.created_at, m.user_id LIMIT $5`, orgID, teamID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[TeamMember]{}, fmt.Errorf("list team members: %w", err)
	}
	members, err := pgx.CollectRows(rows, pgx.RowToStructByPos[TeamMember])
	if err != nil {
		return paging.List[TeamMember]{}, fmt.Errorf("read team members: %w", err)
	}
	return paging.Cut(members, page.Limit, func(m TeamMember) paging.TimeCursor {
		return paging.TimeCursor{At: m.AddedAt, ID: m.UserID}
	}), nil
}

func (s *Service) AddToTeam(ctx context.Context, grant authz.Grant, teamID, userID string) error {
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, team Team) error {
		member, err := memberOf(ctx, tx, grant.OrgID, team.ID, userID)
		if err != nil || member.inTeam {
			return err
		}
		if err := requireRoom(ctx, tx, maxTeamMembers, "members in a team", `team_members WHERE team_id = $1`, team.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO team_members (team_id, organization_id, user_id) VALUES ($1, $2, $3)`, team.ID, grant.OrgID, userID); err != nil {
			return fmt.Errorf("add to team: %w", err)
		}
		return record(ctx, tx, "team.member_add", grant.OrgID, "team", team.ID, team.Name, member.terms())
	})
}

func (s *Service) RemoveFromTeam(ctx context.Context, grant authz.Grant, teamID, userID string) error {
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, team Team) error {
		member, err := memberOf(ctx, tx, grant.OrgID, team.ID, userID)
		if err != nil {
			return err
		}
		if !member.inTeam {
			return problem.NotFound("member")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM team_members WHERE team_id = $1 AND user_id = $2`, team.ID, userID); err != nil {
			return fmt.Errorf("remove from team: %w", err)
		}
		return record(ctx, tx, "team.member_remove", grant.OrgID, "team", team.ID, team.Name, member.terms())
	})
}

type candidate struct {
	id, email string
	inTeam    bool
}

func (c candidate) terms() map[string]any {
	return map[string]any{"member": map[string]any{"id": c.id, "name": c.email}}
}

func memberOf(ctx context.Context, tx pgx.Tx, orgID, teamID, userID string) (candidate, error) {
	var c candidate
	err := tx.QueryRow(ctx, `
		SELECT u.id::text, u.email, EXISTS (SELECT 1 FROM team_members t WHERE t.team_id = $2 AND t.user_id = u.id)
		FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.organization_id = $1 AND m.user_id = $3`, orgID, teamID, userID).
		Scan(&c.id, &c.email, &c.inTeam)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, problem.NotFound("member")
	}
	if err != nil {
		return c, fmt.Errorf("get member: %w", err)
	}
	return c, nil
}
