package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/password"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

func (s *Server) sessionCookie() string {
	if s.cfg.SecureCookies() {
		return "__Host-parcel_session"
	}
	return "parcel_session"
}

func (s *Server) setSession(w http.ResponseWriter, value string, expires time.Time) {
	cookie := &http.Cookie{
		Name:     s.sessionCookie(),
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies(),
		SameSite: http.SameSiteLaxMode,
	}
	if value == "" {
		cookie.MaxAge = -1
	}
	http.SetCookie(w, cookie)
}

func (s *Server) sessionPrincipal(r *http.Request) (authz.Principal, error) {
	unauthenticated := problem.New(http.StatusUnauthorized, "unauthenticated", "Sign in or send an API key.")
	cookie, err := r.Cookie(s.sessionCookie())
	if err != nil || cookie.Value == "" {
		return authz.Principal{}, unauthenticated
	}
	principal, err := s.Accounts.Authenticate(r.Context(), cookie.Value)
	if errors.Is(err, identity.ErrNoSession) {
		return authz.Principal{}, unauthenticated
	}
	return principal, err
}

type authConfig struct {
	Registration      string        `json:"registration"`
	PasswordMinLength int           `json:"password_min_length"`
	OIDCProviders     []string      `json:"oidc_providers"`
	ContentOrigin     *string       `json:"content_origin"`
	MaxUploadBytes    int64         `json:"max_upload_bytes"`
	PublicSharing     publicSharing `json:"public_sharing"`
	S3                *s3Access     `json:"s3"`
}

type publicSharing struct {
	PublicLinks bool `json:"public_links"`
	SignedLinks bool `json:"signed_links"`
}

func (s *Server) authConfig(rq *transport.Request) error {
	mode, err := s.Accounts.RegistrationMode(rq.Context())
	if err != nil {
		return err
	}
	current, err := s.Policy.Current(rq.Context())
	if err != nil {
		return err
	}
	out := authConfig{Registration: mode, PasswordMinLength: password.MinLength, OIDCProviders: []string{}, MaxUploadBytes: s.cfg.MaxUploadBytes, S3: s.s3Access(),
		PublicSharing: publicSharing{PublicLinks: current.Exposure.PublicLinks, SignedLinks: current.Exposure.SignedLinks}}
	if origin := s.cfg.IsolatedContentOrigin(); origin != "" {
		out.ContentOrigin = &origin
	}
	return rq.JSON(http.StatusOK, out)
}

type me struct {
	AuthenticatedWith string                       `json:"authenticated_with"`
	User              identity.User                `json:"user"`
	Organizations     []tenancy.OrganizationAccess `json:"organizations"`
}

func (s *Server) writeMe(rq *transport.Request, status int, user identity.User, principal authz.Principal) error {
	access, err := s.Tenancy.AccessOf(rq.Context(), principal)
	if err != nil {
		return err
	}
	body := me{AuthenticatedWith: "session", User: user, Organizations: access}
	if principal.APIKey != nil {
		body.AuthenticatedWith = "api_key"
	}
	if body.Organizations == nil {
		body.Organizations = []tenancy.OrganizationAccess{}
	}
	return rq.JSON(status, body)
}

func (s *Server) registerAccount(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Email           string `json:"email"`
		Password        string `json:"password"`
		Name            string `json:"name"`
		SetupToken      string `json:"setup_token"`
		InvitationToken string `json:"invitation_token"`
	}](rq)
	if err != nil {
		return err
	}
	user, session, err := s.Accounts.Register(rq.Context(), identity.Registration(in))
	if err != nil {
		return err
	}
	s.setSession(rq.W, session.Token, session.ExpiresAt)
	return s.writeMe(rq, http.StatusCreated, user, authz.Principal{UserID: user.ID})
}

func (s *Server) login(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}](rq)
	if err != nil {
		return err
	}
	if wait, ok := s.credentials.Allow("account:"+strings.ToLower(strings.TrimSpace(in.Email)), time.Now()); !ok {
		return tooManyRequests(rq.W, wait)
	}
	replaced := ""
	if cookie, err := rq.Cookie(s.sessionCookie()); err == nil {
		replaced = cookie.Value
	}
	user, session, err := s.Accounts.Login(rq.Context(), in.Email, in.Password, replaced)
	if err != nil {
		if _, rejected := errors.AsType[*problem.Error](err); rejected {
			s.loginResults.WithLabelValues("rejected").Inc()
		}
		return err
	}
	s.loginResults.WithLabelValues("accepted").Inc()
	s.setSession(rq.W, session.Token, session.ExpiresAt)
	return s.writeMe(rq, http.StatusOK, user, authz.Principal{UserID: user.ID})
}

func (s *Server) logout(rq *transport.Request) error {
	if err := s.Accounts.EndSession(rq.Context(), rq.Principal.UserID, rq.Principal.SessionID); err != nil {
		return err
	}
	s.setSession(rq.W, "", time.Unix(1, 0))
	rq.W.Header().Set("Clear-Site-Data", `"cache", "storage"`)
	return rq.NoContent()
}

func (s *Server) getMe(rq *transport.Request) error {
	user, err := s.Accounts.User(rq.Context(), rq.Principal.UserID)
	if err != nil {
		return err
	}
	return s.writeMe(rq, http.StatusOK, user, rq.Principal)
}

func (s *Server) updateMe(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name string `json:"name"`
	}](rq)
	if err != nil {
		return err
	}
	user, err := s.Accounts.Rename(rq.Context(), rq.Principal.UserID, in.Name)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, user)
}

func (s *Server) changePassword(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}](rq)
	if err != nil {
		return err
	}
	if err := s.Accounts.ChangePassword(rq.Context(), rq.Principal.UserID, rq.Principal.SessionID, in.CurrentPassword, in.NewPassword); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) listSessions(rq *transport.Request) error {
	sessions, err := s.Accounts.Sessions(rq.Context(), rq.Principal.UserID, rq.Principal.SessionID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, sessions)
}

func (s *Server) revokeSession(rq *transport.Request) error {
	id := rq.PathValue("session_id")
	if !validate.UUID(id) {
		return problem.NotFound("session")
	}
	if err := s.Accounts.EndSession(rq.Context(), rq.Principal.UserID, id); err != nil {
		return err
	}
	return rq.NoContent()
}

type invitationToken struct {
	Token string `json:"token"`
}

func (s *Server) previewInvitation(rq *transport.Request) error {
	in, err := transport.Decode[invitationToken](rq)
	if err != nil {
		return err
	}
	preview, err := s.Tenancy.PreviewInvitation(rq.Context(), in.Token)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, preview)
}

func (s *Server) acceptInvitation(rq *transport.Request) error {
	in, err := transport.Decode[invitationToken](rq)
	if err != nil {
		return err
	}
	user, err := s.Accounts.User(rq.Context(), rq.Principal.UserID)
	if err != nil {
		return err
	}
	org, err := s.Tenancy.AcceptInvitation(rq.Context(), in.Token, user.ID, user.Email)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, org)
}
