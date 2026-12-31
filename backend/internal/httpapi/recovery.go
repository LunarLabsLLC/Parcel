package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

type createdRecoveryLink struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Server) createRecoveryLink(rq *transport.Request) error {
	id, err := pathID(rq, "account_id", "account")
	if err != nil {
		return err
	}
	if strings.EqualFold(id, rq.Principal.UserID) {
		return problem.Forbidden("self_recovery", "This is your account. Another administrator has to create the link.")
	}
	link, err := s.Accounts.CreateRecoveryLink(rq.Context(), rq.Principal.UserID, id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, createdRecoveryLink{URL: s.cfg.PublicURL.String() + "/recover#" + link.Token, ExpiresAt: link.ExpiresAt})
}

func (s *Server) revokeRecoveryLink(rq *transport.Request) error {
	id, err := pathID(rq, "account_id", "account")
	if err != nil {
		return err
	}
	if err := s.Accounts.RevokeRecoveryLink(rq.Context(), id); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) checkRecoveryLink(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Token string `json:"token"`
	}](rq)
	if err != nil {
		return err
	}
	if _, err := s.Accounts.CheckRecoveryLink(rq.Context(), in.Token); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) useRecoveryLink(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}](rq)
	if err != nil {
		return err
	}
	user, err := s.Accounts.UseRecoveryLink(rq.Context(), in.Token, in.NewPassword)
	if err != nil {
		return err
	}
	s.rememberDevice(rq.W, user)
	return rq.NoContent()
}
