package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type passkeyChallenge struct {
	Options any `json:"options"`
}

func (s *Server) finishSignInWithCode(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Method string `json:"method"`
		Code   string `json:"code"`
	}](rq)
	if err != nil {
		return err
	}
	if in.Method != twostep.AuthenticatorApp && in.Method != twostep.RecoveryCode {
		return problem.InvalidField("method", "must be authenticator_app or recovery_code")
	}
	signedIn, err := s.Accounts.FinishWithCode(rq.Context(), s.cookieValue(rq.Request, attemptCookie), in.Method, in.Code, s.cookieValue(rq.Request, sessionCookie))
	if early, ok := errors.AsType[twostep.TooManyCodes](err); ok {
		err = tooManyRequests(rq.W, early.Wait)
	}
	return s.enter(rq, signedIn, err)
}

func (s *Server) startPasskeySignIn(rq *transport.Request) error {
	options, attempt, err := s.Accounts.StartPasskeySignIn(rq.Context())
	if err != nil {
		return err
	}
	if err := s.replaceAttempt(rq, attempt); err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, passkeyChallenge{Options: options})
}

func (s *Server) startSecondStepWithPasskey(rq *transport.Request) error {
	options, err := s.Accounts.StartSecondStepWithPasskey(rq.Context(), s.cookieValue(rq.Request, attemptCookie))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, passkeyChallenge{Options: options})
}

func (s *Server) finishSignInWithPasskey(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Credential       json.RawMessage `json:"credential"`
		EndOtherSessions bool            `json:"end_other_sessions"`
	}](rq)
	if err != nil {
		return err
	}
	signedIn, err := s.Accounts.FinishWithPasskey(rq.Context(), s.cookieValue(rq.Request, attemptCookie), in.Credential, in.EndOtherSessions, s.cookieValue(rq.Request, sessionCookie))
	return s.enter(rq, signedIn, err)
}

func (s *Server) getMyTwoStep(rq *transport.Request) error {
	status, err := s.Accounts.TwoStepSignIn(rq.Context(), rq.Principal)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, status)
}

func (s *Server) seeTwoStepNotices(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Through string `json:"through"`
	}](rq)
	if err != nil {
		return err
	}
	through, err := time.Parse(time.RFC3339, in.Through)
	if err != nil {
		return problem.InvalidField("through", "must be an RFC 3339 time such as 2026-01-31T12:00:00Z")
	}
	if err := s.TwoStep.SeeNotices(rq.Context(), rq.Principal.UserID, through); err != nil {
		return err
	}
	return rq.NoContent()
}

func (s *Server) startAuthenticatorApp(rq *transport.Request) error {
	setup, err := s.TwoStep.StartApp(rq.Context(), rq.Principal)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, setup)
}

func (s *Server) confirmAuthenticatorApp(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Code string `json:"code"`
	}](rq)
	if err != nil {
		return err
	}
	added, err := s.TwoStep.ConfirmApp(rq.Context(), rq.Principal, in.Code)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, added)
}

func (s *Server) removeAuthenticatorApp(rq *transport.Request) error {
	removed, err := s.TwoStep.RemoveApp(rq.Context(), rq.Principal)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, removed)
}

func (s *Server) replaceRecoveryCodes(rq *transport.Request) error {
	codes, err := s.TwoStep.ReplaceRecoveryCodes(rq.Context(), rq.Principal)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, struct {
		RecoveryCodes []string `json:"recovery_codes"`
	}{codes})
}

func (s *Server) startPasskey(rq *transport.Request) error {
	options, err := s.Passkeys.StartAdding(rq.Context(), rq.Principal)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, passkeyChallenge{Options: options})
}

func (s *Server) addPasskey(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name       string          `json:"name"`
		Credential json.RawMessage `json:"credential"`
	}](rq)
	if err != nil {
		return err
	}
	added, err := s.Passkeys.Add(rq.Context(), rq.Principal, in.Name, in.Credential)
	if err != nil {
		return err
	}
	passkey, err := s.Accounts.Passkey(rq.Context(), rq.Principal, added.ID)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusCreated, struct {
		Passkey passkeys.Passkey `json:"passkey"`
		twostep.Added
	}{passkey, added.Added})
}

func (s *Server) renamePasskey(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Name string `json:"name"`
	}](rq)
	if err != nil {
		return err
	}
	id := rq.PathValue("passkey_id")
	if err := s.Passkeys.Rename(rq.Context(), rq.Principal.UserID, id, in.Name); err != nil {
		return err
	}
	passkey, err := s.Accounts.Passkey(rq.Context(), rq.Principal, id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, passkey)
}

func (s *Server) removePasskey(rq *transport.Request) error {
	removed, err := s.Passkeys.Remove(rq.Context(), rq.Principal, rq.PathValue("passkey_id"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, removed)
}

func (s *Server) findAccounts(rq *transport.Request) error {
	found, err := s.Accounts.WithEmail(rq.Context(), rq.URL.Query().Get("email"))
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, paging.Whole(found))
}

func (s *Server) setOrganizationLimit(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		Limit transport.Optional[int] `json:"organization_limit"`
	}](rq)
	if err != nil {
		return err
	}
	if !in.Limit.Set {
		return problem.InvalidField("organization_limit", "is required; null means the default")
	}
	account, err := s.Accounts.SetOrganizationLimit(rq.Context(), rq.PathValue("account_id"), in.Limit.Value)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, account)
}

func (s *Server) endAccountSessions(rq *transport.Request) error {
	id, err := pathID(rq, "account_id", "account")
	if err != nil {
		return err
	}
	if strings.EqualFold(id, rq.Principal.UserID) {
		return problem.Forbidden("self_sessions", "This is your account. End your own sessions in your settings.")
	}
	ended, err := s.Accounts.EndAccountSessions(rq.Context(), id)
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, map[string]int64{"ended_sessions": ended})
}

func (s *Server) resetTwoStep(rq *transport.Request) error {
	id := rq.PathValue("account_id")
	if !validate.UUID(id) {
		return problem.NotFound("account")
	}
	if strings.EqualFold(id, rq.Principal.UserID) {
		return problem.Forbidden("self_reset", "This is your account. Change your own two-step sign-in in your settings.")
	}
	if err := s.TwoStep.Reset(rq.Context(), id); err != nil {
		return err
	}
	return rq.NoContent()
}
