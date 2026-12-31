package httpapi

import (
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
)

const (
	continuePath = "/login/continue"
	securityPath = "/account/security"
)

type departure struct {
	AuthorizationURL string `json:"authorization_url"`
}

func (s *Server) replaceAttempt(rq *transport.Request, next identity.NewAttempt) error {
	if err := s.Accounts.DropAttempt(rq.Context(), s.cookieValue(rq.Request, attemptCookie)); err != nil {
		return err
	}
	s.setCookie(rq.W, attemptCookie, next.Token, next.ExpiresAt)
	return nil
}

func (s *Server) depart(rq *transport.Request, address string, attempt identity.NewAttempt) error {
	if err := s.replaceAttempt(rq, attempt); err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, departure{AuthorizationURL: address})
}

func (s *Server) startSignIn(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		InvitationToken  string `json:"invitation_token"`
		EndOtherSessions bool   `json:"end_other_sessions"`
	}](rq)
	if err != nil {
		return err
	}
	address, attempt, err := s.Accounts.StartSignIn(rq.Context(), rq.PathValue("provider_id"), in.InvitationToken, in.EndOtherSessions, s.cookieValue(rq.Request, sessionCookie))
	if err != nil {
		return err
	}
	return s.depart(rq, address, attempt)
}

func (s *Server) returnFromProvider(rq *transport.Request) error {
	back, err := s.Accounts.ReturnFromProvider(rq.Context(), rq.PathValue("provider_id"),
		s.cookieValue(rq.Request, attemptCookie), rq.URL.Query(), s.cookieValue(rq.Request, sessionCookie))
	if err != nil {
		return err
	}
	if back.Attempt != nil {
		s.setCookie(rq.W, attemptCookie, back.Attempt.Token, back.Attempt.ExpiresAt)
	}
	if back.Session != nil {
		s.clearCookie(rq.W, attemptCookie)
		s.setCookie(rq.W, sessionCookie, back.Session.Token, back.Session.ExpiresAt)
		s.rememberDevice(rq.W, back.User)
	}
	path := continuePath
	if back.Connecting {
		path = securityPath
	}
	rq.W.Header().Set("Cache-Control", "no-store")
	rq.W.Header().Set("Location", path)
	rq.W.WriteHeader(http.StatusSeeOther)
	return nil
}

func (s *Server) getSignInAttempt(rq *transport.Request) error {
	view, err := s.Accounts.Attempt(rq.Context(), s.cookieValue(rq.Request, attemptCookie), s.cookieValue(rq.Request, sessionCookie))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, view)
}

func (s *Server) dropSignInAttempt(rq *transport.Request) error {
	if err := s.Accounts.DropAttempt(rq.Context(), s.cookieValue(rq.Request, attemptCookie)); err != nil {
		return err
	}
	s.clearCookie(rq.W, attemptCookie)
	return rq.NoContent()
}

func (s *Server) connectWithPassword(rq *transport.Request) error {
	return s.withPassword(rq, func(in passwordSignIn, replaced string) (identity.SignIn, error) {
		return s.Accounts.ConnectWithPassword(rq.Context(), s.cookieValue(rq.Request, attemptCookie), in.Email, in.Password, in.EndOtherSessions, replaced)
	})
}

func (s *Server) registerWithProvider(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name string `json:"name"`
	}](rq)
	if err != nil {
		return err
	}
	user, session, err := s.Accounts.RegisterWithProvider(rq.Context(), s.cookieValue(rq.Request, attemptCookie), in.Name, s.cookieValue(rq.Request, sessionCookie))
	if err != nil {
		return err
	}
	return s.welcome(rq, http.StatusCreated, user, session)
}

func (s *Server) listMyProviders(rq *transport.Request) error {
	connections, err := s.Accounts.Connections(rq.Context(), rq.Principal.UserID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, paging.Whole(connections))
}

func (s *Server) connectProvider(rq *transport.Request) error {
	address, attempt, err := s.Accounts.StartConnecting(rq.Context(), rq.Principal, rq.PathValue("provider_id"))
	if err != nil {
		return err
	}
	return s.depart(rq, address, attempt)
}

func (s *Server) disconnectProvider(rq *transport.Request) error {
	if err := s.Accounts.Disconnect(rq.Context(), rq.Principal, rq.PathValue("provider_id")); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) slowDryRuns(rq *transport.Request) error {
	if wait, ok := s.dryRuns.Allow(rq.Principal.ID(), time.Now()); !ok {
		return tooManyRequests(rq.W, wait)
	}
	return nil
}
