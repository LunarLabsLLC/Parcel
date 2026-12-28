package httpapi

import (
	"context"
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

func (s *Server) listTeams(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Access.ListTeams(rq.Context(), rq.Grant, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createTeam(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}](rq)
	if err != nil {
		return err
	}
	team, err := s.Access.CreateTeam(rq.Context(), rq.Grant, in.Name, in.Description)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, team)
}

func (s *Server) getTeam(rq *transport.Request) error {
	id, err := pathID(rq, "team_id", "team")
	if err != nil {
		return err
	}
	team, err := s.Access.Team(rq.Context(), rq.Grant, id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, team)
}

func (s *Server) updateTeam(rq *transport.Request) error {
	id, err := pathID(rq, "team_id", "team")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}](rq)
	if err != nil {
		return err
	}
	team, err := s.Access.UpdateTeam(rq.Context(), rq.Grant, id, in.Name, in.Description)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, team)
}

func (s *Server) deleteTeam(rq *transport.Request) error {
	id, err := pathID(rq, "team_id", "team")
	if err != nil {
		return err
	}
	if err := s.Access.DeleteTeam(rq.Context(), rq.Grant, id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listTeamMembers(rq *transport.Request) error {
	id, err := pathID(rq, "team_id", "team")
	if err != nil {
		return err
	}
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Access.TeamMembers(rq.Context(), rq.Grant, id, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) addTeamMember(rq *transport.Request) error {
	return s.changeTeamMember(rq, s.Access.AddToTeam)
}

func (s *Server) setTeamLead(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Lead *bool `json:"lead"`
	}](rq)
	if err != nil {
		return err
	}
	if in.Lead == nil {
		return problem.InvalidField("lead", "is required")
	}
	return s.changeTeamMember(rq, func(ctx context.Context, grant authz.Grant, teamID, userID string) error {
		return s.Access.SetTeamLead(ctx, grant, teamID, userID, *in.Lead)
	})
}

func (s *Server) removeTeamMember(rq *transport.Request) error {
	return s.changeTeamMember(rq, s.Access.RemoveFromTeam)
}

func (s *Server) changeTeamMember(rq *transport.Request, change func(ctx context.Context, grant authz.Grant, teamID, userID string) error) error {
	teamID, err := pathID(rq, "team_id", "team")
	if err != nil {
		return err
	}
	userID, err := pathID(rq, "user_id", "member")
	if err != nil {
		return err
	}
	if err := change(rq.Context(), rq.Grant, teamID, userID); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listTeamProjects(rq *transport.Request) error {
	id, err := pathID(rq, "team_id", "team")
	if err != nil {
		return err
	}
	return s.listProjectsOf(rq, authz.Holder{TeamID: id})
}
