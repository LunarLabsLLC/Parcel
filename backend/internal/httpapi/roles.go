package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
)

func (s *Server) createRole(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name        string    `json:"name"`
		Description string    `json:"description"`
		Permissions authz.Set `json:"permissions"`
	}](rq)
	if err != nil {
		return err
	}
	role, err := s.Access.CreateRole(rq.Context(), rq.Grant, in.Name, in.Description, in.Permissions)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, role)
}

func (s *Server) updateRole(rq *transport.Request) error {
	id, err := pathID(rq, "role_id", "role")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		ExpectedUpdatedAt *time.Time `json:"expected_updated_at"`

		Name        *string    `json:"name"`
		Description *string    `json:"description"`
		Permissions *authz.Set `json:"permissions"`
	}](rq)
	if err != nil {
		return err
	}
	role, err := s.Access.UpdateRole(rq.Context(), rq.Grant, id, access.RoleChange(in))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, role)
}

func (s *Server) deleteRole(rq *transport.Request) error {
	id, err := pathID(rq, "role_id", "role")
	if err != nil {
		return err
	}
	if err := s.Access.DeleteRole(rq.Context(), rq.Grant, id); err != nil {
		return err
	}
	return rq.NoContent()
}
