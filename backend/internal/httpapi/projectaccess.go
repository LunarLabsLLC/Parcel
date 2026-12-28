package httpapi

import (
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
)

func (s *Server) listProjectAccess(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Access.ListProjectAccess(rq.Context(), rq.Grant, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) giveProjectAccess(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Holder struct {
			Type access.HolderType `json:"type"`
			ID   string            `json:"id"`
		} `json:"holder"`
		RoleID string `json:"role_id"`
	}](rq)
	if err != nil {
		return err
	}
	given, err := s.Access.GiveProjectAccess(rq.Context(), rq.Grant, access.Holder{Type: in.Holder.Type, ID: in.Holder.ID}, in.RoleID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, given)
}

func (s *Server) changeProjectAccess(rq *transport.Request) error {
	id, err := pathID(rq, "access_id", "project access")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		RoleID string `json:"role_id"`
	}](rq)
	if err != nil {
		return err
	}
	changed, err := s.Access.ChangeProjectAccess(rq.Context(), rq.Grant, id, in.RoleID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, changed)
}

func (s *Server) endProjectAccess(rq *transport.Request) error {
	id, err := pathID(rq, "access_id", "project access")
	if err != nil {
		return err
	}
	if err := s.Access.EndProjectAccess(rq.Context(), rq.Grant, id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listProjectsOf(rq *transport.Request, holder authz.Holder) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Access.ProjectsOf(rq.Context(), rq.Grant, holder, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) getMemberAccess(rq *transport.Request) error {
	userID, err := pathID(rq, "user_id", "member")
	if err != nil {
		return err
	}
	page, err := rq.Page()
	if err != nil {
		return err
	}
	access, err := s.Access.AccessOfMember(rq.Context(), rq.Grant, userID, page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, access)
}
