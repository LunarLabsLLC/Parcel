package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

func (s *Server) listInstanceInvitations(rq *transport.Request) error {
	page, err := rq.Page()
	if err != nil {
		return err
	}
	list, err := s.Tenancy.ListInstanceInvitations(rq.Context(), page)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, list)
}

func (s *Server) createInstanceInvitation(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Email string `json:"email"`
	}](rq)
	if err != nil {
		return err
	}
	if wait, ok := s.credentials.Allow("inviter:"+rq.Principal.UserID, time.Now()); !ok {
		return tooManyRequests(rq.W, wait)
	}
	invitation, token, err := s.Tenancy.InviteToInstance(rq.Context(), rq.Principal.UserID, in.Email)
	if err != nil {
		return err
	}
	return s.handOver(rq, invitation, token)
}

func (s *Server) revokeInstanceInvitation(rq *transport.Request) error {
	id, err := pathID(rq, "invitation_id", "invitation")
	if err != nil {
		return err
	}
	if err := s.Tenancy.RevokeInstanceInvitation(rq.Context(), id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) setInstanceAdmin(rq *transport.Request) error {
	id, err := pathID(rq, "account_id", "account")
	if err != nil {
		return err
	}
	in, err := transport.Decode[struct {
		InstanceAdmin *bool `json:"instance_admin"`
	}](rq)
	if err != nil {
		return err
	}
	if in.InstanceAdmin == nil {
		return problem.InvalidField("instance_admin", "is required")
	}
	if strings.EqualFold(id, rq.Principal.UserID) {
		return problem.Forbidden("self_instance_admin", "This is your account. Another administrator has to change this.")
	}
	account, err := s.Accounts.SetInstanceAdmin(rq.Context(), rq.Principal.UserID, id, *in.InstanceAdmin)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, account)
}
