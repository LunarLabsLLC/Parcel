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
	YouLead     bool      `json:"you_lead"`
}

type TeamMember struct {
	UserID  string    `json:"user_id"`
	Email   string    `json:"email"`
	Name    string    `json:"name"`
	AddedAt time.Time `json:"added_at"`
	Lead    bool      `json:"lead"`
}

var selectTeams = `
	SELECT t.id::text, t.name, t.description, (SELECT count(*) FROM team_members m WHERE m.team_id = t.id),
		(SELECT count(*) FROM project_access a WHERE a.team_id = t.id AND ` + authz.Reached("a.project_id", 3) + `), t.created_at,
		EXISTS (SELECT 1 FROM team_members m WHERE m.team_id = t.id AND m.user_id = nullif($2, '')::uuid AND m.lead) AS you_lead
	FROM teams t WHERE t.organization_id = $1 `

func (s *Service) ListTeams(ctx context.Context, grant authz.Grant, page paging.Page) (paging.List[Team], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Team]{}, err
	}
	rows, err := s.pool.Query(ctx, selectTeams+`
		AND ($4::timestamptz IS NULL OR (t.created_at, t.id) > ($4, $5::uuid))
		AND (NOT $7 OR EXISTS (SELECT 1 FROM team_members m WHERE m.team_id = t.id AND m.user_id = nullif($2, '')::uuid AND m.lead))
		ORDER BY t.created_at, t.id LIMIT $6`,
		grant.OrgID, grant.UserID, grant.OnlyProjectsOf(), at, id, page.Limit+1, grant.AsLead)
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

func (s *Service) Team(ctx context.Context, grant authz.Grant, teamID string) (Team, error) {
	return findTeam(ctx, s.pool, grant, teamID)
}

func findTeam(ctx context.Context, db database.Querier, grant authz.Grant, teamID string) (Team, error) {
	rows, err := db.Query(ctx, selectTeams+`AND t.id = $4`, grant.OrgID, grant.UserID, grant.OnlyProjectsOf(), teamID)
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
		if team, err = findTeam(ctx, tx, grant, id); err != nil {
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
		before, err := findTeam(ctx, tx, grant, teamID)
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
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, grant authz.Grant, team Team) error {
		if _, err := tx.Exec(ctx, `DELETE FROM teams WHERE id = $1`, team.ID); err != nil {
			return fmt.Errorf("delete team: %w", err)
		}
		return record(ctx, tx, "team.delete", grant.OrgID, "team", team.ID, team.Name, map[string]any{"members": team.Members, "projects": team.Projects})
	})
}

func (s *Service) changeTeam(ctx context.Context, grant authz.Grant, teamID string, change func(pgx.Tx, authz.Grant, Team) error) error {
	return tenancy.Administer(ctx, s.pool, grant, authz.TeamManage, func(tx pgx.Tx, grant authz.Grant) error {
		team, err := findTeam(ctx, tx, grant, teamID)
		if err != nil {
			return err
		}
		if err := grant.RequireAccessOf(ctx, tx, authz.Holder{TeamID: team.ID}); err != nil {
			return err
		}
		return change(tx, grant, team)
	})
}

func (s *Service) TeamMembers(ctx context.Context, grant authz.Grant, teamID string, page paging.Page) (paging.List[TeamMember], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[TeamMember]{}, err
	}
	if _, err := s.Team(ctx, grant, teamID); err != nil {
		return paging.List[TeamMember]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT u.id::text, u.email, u.name, m.created_at, m.lead FROM team_members m JOIN users u ON u.id = m.user_id
		WHERE m.organization_id = $1 AND m.team_id = $2 AND ($3::timestamptz IS NULL OR (m.created_at, m.user_id) > ($3, $4::uuid))
		ORDER BY m.created_at, m.user_id LIMIT $5`, grant.OrgID, teamID, at, id, page.Limit+1)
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
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, grant authz.Grant, team Team) error {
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
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, grant authz.Grant, team Team) error {
		member, err := memberOf(ctx, tx, grant.OrgID, team.ID, userID)
		if err != nil {
			return err
		}
		if !member.inTeam {
			return problem.NotFound("member")
		}
		if member.lead && member.id != grant.UserID {
			if err := grant.Require(authz.TeamManage); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM team_members WHERE team_id = $1 AND user_id = $2`, team.ID, userID); err != nil {
			return fmt.Errorf("remove from team: %w", err)
		}
		return record(ctx, tx, "team.member_remove", grant.OrgID, "team", team.ID, team.Name, member.terms())
	})
}

func (s *Service) SetTeamLead(ctx context.Context, grant authz.Grant, teamID, userID string, lead bool) error {
	return s.changeTeam(ctx, grant, teamID, func(tx pgx.Tx, grant authz.Grant, team Team) error {
		member, err := memberOf(ctx, tx, grant.OrgID, team.ID, userID)
		if err != nil {
			return err
		}
		if !member.inTeam {
			return problem.NotFound("member")
		}
		if lead || member.id != grant.UserID {
			if err := grant.Require(authz.TeamManage); err != nil {
				return err
			}
		}
		if member.lead == lead {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE team_members SET lead = $3 WHERE team_id = $1 AND user_id = $2`, team.ID, userID, lead); err != nil {
			return fmt.Errorf("change team lead: %w", err)
		}
		action := "team.lead_remove"
		if lead {
			action = "team.lead_add"
		}
		return record(ctx, tx, action, grant.OrgID, "team", team.ID, team.Name, member.terms())
	})
}

type candidate struct {
	id, email    string
	inTeam, lead bool
}

func (c candidate) terms() map[string]any {
	return map[string]any{"member": map[string]any{"id": c.id, "name": c.email}}
}

func memberOf(ctx context.Context, tx pgx.Tx, orgID, teamID, userID string) (candidate, error) {
	var c candidate
	err := tx.QueryRow(ctx, `
		SELECT u.id::text, u.email, t.user_id IS NOT NULL, coalesce(t.lead, false)
		FROM memberships m JOIN users u ON u.id = m.user_id LEFT JOIN team_members t ON t.team_id = $2 AND t.user_id = u.id
		WHERE m.organization_id = $1 AND m.user_id = $3`, orgID, teamID, userID).
		Scan(&c.id, &c.email, &c.inTeam, &c.lead)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, problem.NotFound("member")
	}
	if err != nil {
		return c, fmt.Errorf("get member: %w", err)
	}
	return c, nil
}
