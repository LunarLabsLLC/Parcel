package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/password"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const (
	sessionCookie = "parcel_session"
	attemptCookie = "parcel_sign_in"
)

func (s *Server) cookieName(base string) string {
	if s.cfg.SecureCookies() {
		return "__Host-" + base
	}
	return base
}

func (s *Server) cookieValue(r *http.Request, base string) string {
	cookie, err := r.Cookie(s.cookieName(base))
	if err != nil {
		return ""
	}
	return cookie.Value
}

func (s *Server) setCookie(w http.ResponseWriter, base, value string, expires time.Time) {
	cookie := &http.Cookie{
		Name:     s.cookieName(base),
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

func (s *Server) clearCookie(w http.ResponseWriter, base string) {
	s.setCookie(w, base, "", time.Unix(1, 0))
}

func (s *Server) sessionPrincipal(r *http.Request) (authz.Principal, error) {
	value := s.cookieValue(r, sessionCookie)
	if value == "" {
		return authz.Principal{}, authz.Unauthenticated()
	}
	principal, err := s.Accounts.Authenticate(r.Context(), value)
	if errors.Is(err, identity.ErrNoSession) {
		return authz.Principal{}, authz.Unauthenticated()
	}
	return principal, err
}

type authConfig struct {
	Registration      string             `json:"registration"`
	PasswordMinLength int                `json:"password_min_length"`
	OIDCProviders     []providers.Button `json:"oidc_providers"`
	Passkeys          bool               `json:"passkeys"`
	ContentOrigin     *string            `json:"content_origin"`
	MaxUploadBytes    int64              `json:"max_upload_bytes"`
	PublicSharing     publicSharing      `json:"public_sharing"`
	S3                *s3Access          `json:"s3"`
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
	buttons, err := s.Providers.Buttons(rq.Context())
	if err != nil {
		return err
	}
	out := authConfig{Registration: mode, PasswordMinLength: password.MinLength, OIDCProviders: buttons, Passkeys: s.Passkeys.Available(),
		MaxUploadBytes: s.cfg.MaxUploadBytes, S3: s.s3Access(),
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
	OrganizationLimit *tenancy.CreationLimit       `json:"organization_limit"`
}

func (s *Server) writeMe(rq *transport.Request, status int, user identity.User, principal authz.Principal) error {
	access, err := s.Tenancy.AccessOf(rq.Context(), principal)
	if err != nil {
		return err
	}
	body := me{AuthenticatedWith: "session", User: user, Organizations: access}
	if principal.APIKey != nil {
		body.AuthenticatedWith = "api_key"
	} else {
		own, err := s.Tenancy.CreationLimit(rq.Context(), user.ID)
		if err != nil {
			return err
		}
		body.OrganizationLimit = &own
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
	user, session, err := s.Accounts.Register(rq.Context(), identity.Registration(in), s.cookieValue(rq.Request, sessionCookie))
	if err != nil {
		return err
	}
	return s.welcome(rq, http.StatusCreated, user, session)
}

func (s *Server) welcome(rq *transport.Request, status int, user identity.User, session identity.NewSession) error {
	if unfinished := s.cookieValue(rq.Request, attemptCookie); unfinished != "" {
		if err := s.Accounts.DropAttempt(rq.Context(), unfinished); err != nil {
			return err
		}
		s.clearCookie(rq.W, attemptCookie)
	}
	s.setCookie(rq.W, sessionCookie, session.Token, session.ExpiresAt)
	s.rememberDevice(rq.W, user)
	return s.writeMe(rq, status, user, authz.Principal{UserID: user.ID})
}

type passwordSignIn struct {
	Email    string `json:"email"`
	Password string `json:"password"`

	EndOtherSessions bool `json:"end_other_sessions"`
}

func (s *Server) login(rq *transport.Request) error {
	return s.withPassword(rq, func(in passwordSignIn, replaced string) (identity.SignIn, error) {
		return s.Accounts.Login(rq.Context(), in.Email, in.Password, in.EndOtherSessions, replaced)
	})
}

func (s *Server) withPassword(rq *transport.Request, check func(in passwordSignIn, replaced string) (identity.SignIn, error)) error {
	in, err := transport.Decode[passwordSignIn](rq)
	if err != nil {
		return err
	}
	if err := s.limitPassword(rq, in.Email); err != nil {
		return err
	}
	signedIn, err := check(in, s.cookieValue(rq.Request, sessionCookie))
	return s.enter(rq, signedIn, err)
}

func (s *Server) enter(rq *transport.Request, in identity.SignIn, err error) error {
	if err != nil {
		if _, rejected := errors.AsType[*problem.Error](err); rejected {
			s.loginResults.WithLabelValues("rejected").Inc()
		}
		return err
	}
	if in.SecondStep != nil {
		s.loginResults.WithLabelValues("second_step").Inc()
		if err := s.replaceAttempt(rq, *in.SecondStep); err != nil {
			return err
		}
		return problem.New(http.StatusUnauthorized, "second_step_required", "This account uses two-step sign-in. Finish with the second step.")
	}
	s.loginResults.WithLabelValues("accepted").Inc()
	return s.welcome(rq, http.StatusOK, in.User, in.Session)
}

func (s *Server) logout(rq *transport.Request) error {
	if err := s.Accounts.EndSession(rq.Context(), rq.Principal.UserID, rq.Principal.SessionID); err != nil {
		return err
	}
	s.clearCookie(rq.W, sessionCookie)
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
	if wait, ok := s.credentials.Allow("session:"+rq.Principal.SessionID, time.Now()); !ok {
		return tooManyRequests(rq.W, wait)
	}
	user, err := s.Accounts.ChangePassword(rq.Context(), rq.Principal, in.CurrentPassword, in.NewPassword)
	if err != nil {
		return err
	}
	s.rememberDevice(rq.W, user)
	return rq.NoContent()
}

func (s *Server) listSessions(rq *transport.Request) error {
	sessions, err := s.Accounts.Sessions(rq.Context(), rq.Principal.UserID, rq.Principal.SessionID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, sessions)
}

func (s *Server) endOtherSessions(rq *transport.Request) error {
	ended, err := s.Accounts.EndOtherSessions(rq.Context(), rq.Principal)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, map[string]int64{"ended_sessions": ended})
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
	preview, err := s.Tenancy.PreviewInvitation(rq.Context(), token.Hash(in.Token))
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
	org, err := s.Tenancy.AcceptInvitation(rq.Context(), token.Hash(in.Token), user.ID, user.Email)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, org)
}
