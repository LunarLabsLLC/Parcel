package identity

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	attemptLifetime = 10 * time.Minute

	anyAge   = 365 * 24 * time.Hour
	freshAge = time.Minute

	stepNone       = "none"
	stepConnect    = "connect"
	stepConnected  = "connected"
	stepRefused    = "refused"
	stepSignedIn   = "signed_in"
	stepSecondStep = "second_step"

	stagePasskey = "passkey"

	reasonCancelled          = "cancelled"
	reasonProviderFailed     = "provider_failed"
	reasonEmailUnverified    = "email_unverified"
	reasonAccountDisabled    = "account_disabled"
	reasonConnectedElsewhere = "connected_elsewhere"
	reasonAlreadyConnected   = "already_connected"
	reasonSignedOut          = "signed_out"
	reasonNotRecent          = "sign_in_not_recent"
)

type NewAttempt struct {
	Token     string
	ExpiresAt time.Time
}

type attempt struct {
	method       *string
	providerID   *string
	providerName *string
	sessionID    *string
	invitation   []byte
	stage        string
	reason       *string
	subject      *string
	email        *string
	name         *string
	userID       *string
	endsOthers   bool

	authenticatedAt *time.Time
}

func newAttempt() NewAttempt {
	return NewAttempt{Token: token.New(), ExpiresAt: time.Now().Add(attemptLifetime)}
}

func (s *Service) StartSignIn(ctx context.Context, providerID, invitationToken string, endsOthers bool, currentSession string) (string, NewAttempt, error) {
	invitation := hashOf(invitationToken)
	if invitation != nil {
		if _, err := s.organizations.PreviewInvitation(ctx, invitation); err != nil {
			return "", NewAttempt{}, err
		}
	}
	maxAge := freshAge
	if _, err := s.Authenticate(ctx, currentSession); errors.Is(err, ErrNoSession) {
		maxAge = anyAge
	} else if err != nil {
		return "", NewAttempt{}, err
	}
	return s.leaveForProvider(ctx, providerID, nil, invitation, endsOthers, maxAge)
}

func (s *Service) StartConnecting(ctx context.Context, principal authz.Principal, providerID string) (string, NewAttempt, error) {
	if !validate.UUID(providerID) {
		return "", NewAttempt{}, providers.NotFound()
	}
	var connected bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_identities WHERE user_id = $1 AND provider_id = $2)`,
		principal.UserID, providerID).Scan(&connected)
	if err != nil {
		return "", NewAttempt{}, fmt.Errorf("check connected provider: %w", err)
	}
	if connected {
		return "", NewAttempt{}, alreadyConnected()
	}
	return s.leaveForProvider(ctx, providerID, &principal.SessionID, nil, false, anyAge)
}

func (s *Service) leaveForProvider(ctx context.Context, providerID string, sessionID *string, invitation []byte, endsOthers bool, maxAge time.Duration) (string, NewAttempt, error) {
	provider, connection, err := s.providers.Open(ctx, providerID)
	if err != nil {
		return "", NewAttempt{}, err
	}
	started := newAttempt()
	address, err := s.openid.AuthorizationURL(ctx, connection, openid.ProofFor(started.Token), maxAge)
	if err != nil {
		s.log.WarnContext(ctx, "sign-in provider is unavailable", "request_id", reqctx.From(ctx).RequestID, "provider_id", provider.ID, "error", err)
		return "", NewAttempt{}, problem.New(http.StatusBadGateway, "provider_unavailable", "This sign-in provider did not answer. Try again, or sign in another way.")
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sign_in_attempts (token_hash, provider_id, session_id, invitation_hash, ends_other_sessions, expires_at) VALUES ($1, $2, $3, $4, $5, $6)`,
		token.Hash(started.Token), provider.ID, sessionID, invitation, endsOthers, started.ExpiresAt)
	switch missing, _ := database.ForeignKeyViolation(err); {
	case missing == "sign_in_attempts_session_id_fkey":
		return "", NewAttempt{}, authz.Unauthenticated()
	case missing == "sign_in_attempts_provider_id_fkey":
		return "", NewAttempt{}, providers.NotFound()
	case err != nil:
		return "", NewAttempt{}, fmt.Errorf("start sign-in attempt: %w", err)
	}
	return address, started, nil
}

type Return struct {
	Connecting bool
	User       User
	Session    *NewSession
	Attempt    *NewAttempt
}

type returning struct {
	attempt
	accounts       *Service
	id, name       string
	secret         string
	currentSession string
	identity       openid.Identity
}

func (s *Service) ReturnFromProvider(ctx context.Context, providerID, secret string, answer url.Values, currentSession string) (Return, error) {
	proof := openid.ProofFor(secret)
	if secret == "" || !proof.Started(answer.Get("state")) || !validate.UUID(providerID) {
		return Return{}, nil
	}
	r := returning{id: providerID, accounts: s, secret: secret, currentSession: currentSession}
	err := s.pool.QueryRow(ctx, `
		UPDATE sign_in_attempts SET stage = 'returned' WHERE token_hash = $1 AND provider_id = $2 AND stage = 'provider' AND expires_at > now()
		RETURNING session_id::text, invitation_hash, ends_other_sessions`, token.Hash(secret), providerID).Scan(&r.sessionID, &r.invitation, &r.endsOthers)
	if errors.Is(err, pgx.ErrNoRows) {
		return Return{}, nil
	}
	if err != nil {
		return Return{}, fmt.Errorf("claim sign-in attempt: %w", err)
	}
	provider, connection, err := s.providers.Open(ctx, providerID)
	if errors.Is(err, providers.NotFound()) {
		return r.refuse(ctx, reasonProviderFailed, nil)
	}
	if err != nil {
		return Return{}, err
	}
	r.id, r.name = provider.ID, provider.Name
	r.identity, err = s.openid.Finish(ctx, connection, proof, answer)
	if errors.Is(err, openid.ErrCancelled) {
		return r.refuse(ctx, reasonCancelled, nil)
	}
	if err != nil {
		s.log.WarnContext(ctx, "sign-in at a provider failed", "request_id", reqctx.From(ctx).RequestID, "provider_id", providerID, "error", err)
		return r.refuse(ctx, reasonProviderFailed, nil)
	}
	if r.identity.AuthenticatedAt, err = s.providers.CheckedAt(ctx, providerID, r.identity.AuthenticatedAt); err != nil {
		return Return{}, err
	}
	if r.sessionID != nil {
		return r.connect(ctx)
	}
	return r.signIn(ctx)
}

func (r returning) refuse(ctx context.Context, reason string, userID *string) (Return, error) {
	return Return{Connecting: r.sessionID != nil}, r.accounts.settleAttempt(ctx, r.secret, stepRefused, &reason, userID)
}

func (r returning) refuseEmail(ctx context.Context) (Return, error) {
	var fields validate.Fields
	fields.Email("email", r.identity.Email)
	if refused, known := errors.AsType[*problem.Error](fields.Err()); known && r.identity.EmailVerified {
		r.accounts.log.WarnContext(ctx, "a sign-in provider reported a verified address that Parcel does not accept",
			"request_id", reqctx.From(ctx).RequestID, "provider_id", r.id, "reason", refused.Fields[0].Detail)
	}
	return r.refuse(ctx, reasonEmailUnverified, nil)
}

func (r returning) keepOpen(ctx context.Context, tx pgx.Tx) error {
	if err := providers.KeepOpen(ctx, tx, r.id); err != nil {
		return err
	}
	var running bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM sign_in_attempts WHERE token_hash = $1)`, token.Hash(r.secret)).Scan(&running); err != nil {
		return fmt.Errorf("check sign-in attempt: %w", err)
	}
	if !running {
		return providers.NotFound()
	}
	return nil
}

func (r returning) verifiedEmail() string {
	if !r.identity.EmailVerified {
		return ""
	}
	return normalEmail(r.identity.Email)
}

func (r returning) signIn(ctx context.Context) (Return, error) {
	var userID string
	err := r.accounts.pool.QueryRow(ctx, `SELECT user_id::text FROM user_identities WHERE provider_id = $1 AND subject = $2`, r.id, r.identity.Subject).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return r.offer(ctx)
	}
	if err != nil {
		return Return{}, fmt.Errorf("find connected account: %w", err)
	}
	if stated := r.identity.AuthenticatedAt; stated != nil {
		current, err := r.accounts.Authenticate(ctx, r.currentSession)
		if err != nil && !errors.Is(err, ErrNoSession) {
			return Return{}, err
		}
		checked := authz.Principal{SignedInAt: *stated}
		gainsNothing := current.InstanceAdmin && !checked.SignedInWithin(authz.FreshSignIn) && !stated.After(current.SignedInAt)
		if current.UserID == userID && (gainsNothing || !checked.SignedInWithin(authz.RecentSignIn)) {
			return r.refuse(ctx, reasonNotRecent, nil)
		}
	}
	var in SignIn
	err = database.InTx(ctx, r.accounts.pool, func(tx pgx.Tx) error {
		if err := r.keepOpen(ctx, tx); err != nil {
			return err
		}
		if err := keepAccount(ctx, tx, userID, r.endsOthers); err != nil {
			return err
		}
		touched, err := tx.Exec(ctx, `
			UPDATE user_identities SET last_used_at = now(), email = coalesce(nullif($4, ''), email)
			WHERE provider_id = $1 AND subject = $2 AND user_id = $3`, r.id, r.identity.Subject, userID, r.verifiedEmail())
		if err != nil {
			return fmt.Errorf("touch connected provider: %w", err)
		}
		if touched.RowsAffected() == 0 {
			return providers.NotFound()
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE token_hash = $1`, token.Hash(r.secret)); err != nil {
			return fmt.Errorf("end sign-in attempt: %w", err)
		}
		in, err = r.accounts.signIn(ctx, tx, userID, arrival{
			method: methodProvider, providerID: &r.id, providerName: r.name, replaces: r.currentSession, endsOthers: r.endsOthers, invitation: r.invitation,
			authenticatedAt: r.identity.AuthenticatedAt,
		})
		return err
	})
	if errors.Is(err, providers.NotFound()) {
		return r.refuse(ctx, reasonProviderFailed, nil)
	}
	if refusal, known := errors.AsType[*problem.Error](err); known {
		return r.refuse(ctx, refusal.Code, &userID)
	}
	if err != nil || in.SecondStep != nil {
		return Return{Attempt: in.SecondStep}, err
	}
	return Return{User: in.User, Session: &in.Session}, nil
}

func (r returning) offer(ctx context.Context) (Return, error) {
	email := r.verifiedEmail()
	if email == "" {
		return r.refuseEmail(ctx)
	}
	next := newAttempt()
	kept, err := r.accounts.pool.Exec(ctx, `
		UPDATE sign_in_attempts SET token_hash = $2, stage = 'connect', subject = $3, email = $4, name = $5, expires_at = $6, authenticated_at = $7 WHERE token_hash = $1`,
		token.Hash(r.secret), token.Hash(next.Token), r.identity.Subject, email, displayName(r.identity.Name), next.ExpiresAt, r.identity.AuthenticatedAt)
	if err != nil {
		return Return{}, fmt.Errorf("keep provider sign-in: %w", err)
	}
	if kept.RowsAffected() == 0 {
		return Return{}, nil
	}
	return Return{Attempt: &next}, nil
}

func (r returning) connect(ctx context.Context) (Return, error) {
	principal, err := r.accounts.Authenticate(ctx, r.currentSession)
	if errors.Is(err, ErrNoSession) || err == nil && principal.SessionID != *r.sessionID {
		return r.refuse(ctx, reasonSignedOut, nil)
	}
	if err != nil {
		return Return{}, err
	}
	email := r.verifiedEmail()
	if email == "" {
		return r.refuseEmail(ctx)
	}
	err = database.InTx(ctx, r.accounts.pool, func(tx pgx.Tx) error {
		if err := r.keepOpen(ctx, tx); err != nil {
			return err
		}
		user, err := oneUser(tx.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1 FOR NO KEY UPDATE`, principal.UserID))
		if err != nil {
			return err
		}
		if err := principal.StillSignedIn(ctx, tx); err != nil {
			return err
		}
		return connect(ctx, tx, user, link{providerID: r.id, providerName: r.name, subject: r.identity.Subject, email: email})
	})
	switch {
	case errors.Is(err, providers.NotFound()):
		return r.refuse(ctx, reasonProviderFailed, nil)
	case errors.Is(err, authz.Unauthenticated()):
		return r.refuse(ctx, reasonSignedOut, nil)
	case errors.Is(err, connectedElsewhere()):
		return r.refuse(ctx, reasonConnectedElsewhere, nil)
	case errors.Is(err, alreadyConnected()):
		return r.refuse(ctx, reasonAlreadyConnected, nil)
	case err != nil:
		return Return{}, err
	}
	return Return{Connecting: true}, r.accounts.settleAttempt(ctx, r.secret, stepConnected, nil, nil)
}

func (s *Service) settleAttempt(ctx context.Context, secret, stage string, reason, userID *string) error {
	_, err := s.pool.Exec(ctx, `UPDATE sign_in_attempts SET stage = $2, reason = $3, user_id = $4 WHERE token_hash = $1`,
		token.Hash(secret), stage, reason, userID)
	if err != nil {
		return fmt.Errorf("settle sign-in attempt: %w", err)
	}
	return nil
}

func normalEmail(reported string) string {
	var fields validate.Fields
	email := fields.Email("email", reported)
	if fields.Err() != nil {
		return ""
	}
	return email
}

func displayName(reported string) string {
	name := strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, reported))
	if runes := []rune(name); len(runes) > 100 {
		name = strings.TrimSpace(string(runes[:100]))
	}
	return name
}

type AttemptView struct {
	Step        string            `json:"step"`
	Reason      *string           `json:"reason"`
	Notice      *string           `json:"notice"`
	Provider    *providers.Button `json:"provider"`
	Reported    *Reported         `json:"reported"`
	MayRegister bool              `json:"may_register"`
	SecondStep  *SecondStep       `json:"second_step"`
}

type Reported struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

const liveAttempt = `
	SELECT a.method, a.provider_id::text, p.name, a.session_id::text, a.invitation_hash, a.stage, a.reason, a.subject, a.email, a.name, a.user_id::text, a.ends_other_sessions, a.authenticated_at
	FROM sign_in_attempts a LEFT JOIN identity_providers p ON p.id = a.provider_id
	WHERE a.token_hash = $1 AND a.expires_at > now() AND a.stage = ANY ($2) AND (a.provider_id IS NULL OR p.enabled)`

func signInStopped() error {
	return problem.Conflict("sign_in_stopped", "This sign-in took too long and was stopped. Start again.")
}

func readAttempt(ctx context.Context, db database.Querier, secret, lock string, stages ...string) (attempt, error) {
	var a attempt
	err := db.QueryRow(ctx, liveAttempt+lock, token.Hash(secret), stages).Scan(
		&a.method, &a.providerID, &a.providerName, &a.sessionID, &a.invitation, &a.stage, &a.reason, &a.subject, &a.email, &a.name, &a.userID, &a.endsOthers, &a.authenticatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, signInStopped()
	}
	if err != nil {
		return a, fmt.Errorf("read sign-in attempt: %w", err)
	}
	return a, nil
}

func (s *Service) Attempt(ctx context.Context, secret, currentSession string) (AttemptView, error) {
	a, err := readAttempt(ctx, s.pool, secret, "", stepConnect, stepConnected, stepRefused, stepSecondStep)
	if _, stopped := errors.AsType[*problem.Error](err); stopped {
		if _, err := s.Authenticate(ctx, currentSession); err == nil {
			return AttemptView{Step: stepSignedIn}, nil
		} else if !errors.Is(err, ErrNoSession) {
			return AttemptView{}, err
		}
		return AttemptView{Step: stepNone}, nil
	}
	if err != nil {
		return AttemptView{}, err
	}
	view := AttemptView{Step: a.stage, Reason: a.reason}
	if a.providerID != nil {
		view.Provider = &providers.Button{ID: *a.providerID, Name: *a.providerName}
	}
	if a.reason != nil && *a.reason == reasonAccountDisabled {
		if disabled, ok := errors.AsType[*problem.Error](accountDisabled(ctx, s.pool, *a.userID)); ok {
			view.Notice = disabled.Notice
		}
	}
	if a.stage == stepSecondStep {
		methods, err := s.twoStep.Methods(ctx, *a.userID)
		if err != nil {
			return AttemptView{}, err
		}
		view.SecondStep = &SecondStep{Methods: methods}
	}
	if a.stage == stepConnect {
		view.Reported = &Reported{Email: *a.email, Name: *a.name}
		err := s.mayRegister(ctx, newAccount{email: *a.email, invitation: a.invitation})
		if _, refused := errors.AsType[*problem.Error](err); err != nil && !refused {
			return AttemptView{}, err
		}
		view.MayRegister = err == nil
	}
	return view, nil
}

func (s *Service) DropAttempt(ctx context.Context, secret string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM sign_in_attempts WHERE token_hash = $1`, token.Hash(secret)); err != nil {
		return fmt.Errorf("drop sign-in attempt: %w", err)
	}
	return nil
}

func (s *Service) useAttempt(ctx context.Context, tx pgx.Tx, secret string, userID *string, endsOthers bool, stages ...string) (attempt, arrival, error) {
	a, err := readAttempt(ctx, tx, secret, "", stages...)
	if err != nil {
		return a, arrival{}, err
	}
	endsOthers = endsOthers || a.endsOthers
	if a.providerID != nil {
		if err := providers.KeepOpen(ctx, tx, *a.providerID); errors.Is(err, providers.NotFound()) {
			return a, arrival{}, signInStopped()
		} else if err != nil {
			return a, arrival{}, err
		}
	}
	if userID != nil {
		if err := keepAccount(ctx, tx, *userID, endsOthers); err != nil {
			return a, arrival{}, err
		}
	}
	a, err = readAttempt(ctx, tx, secret, " FOR UPDATE OF a", stages...)
	if err != nil {
		return a, arrival{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE token_hash = $1`, token.Hash(secret)); err != nil {
		return a, arrival{}, fmt.Errorf("use sign-in attempt: %w", err)
	}
	by := arrival{endsOthers: endsOthers, invitation: a.invitation, authenticatedAt: a.authenticatedAt}
	if a.subject != nil {
		by.connects = &link{providerID: *a.providerID, providerName: *a.providerName, subject: *a.subject, email: *a.email}
	}
	return a, by, nil
}

func (s *Service) ConnectWithPassword(ctx context.Context, attemptSecret, email, secret string, endsOthers bool, replacedSession string) (in SignIn, err error) {
	if _, err := readAttempt(ctx, s.pool, attemptSecret, "", stepConnect); err != nil {
		return SignIn{}, err
	}
	userID, checked, err := s.checkPassword(ctx, email, secret)
	if err != nil {
		return SignIn{}, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		_, by, err := s.useAttempt(ctx, tx, attemptSecret, &userID, endsOthers, stepConnect)
		if err != nil {
			return err
		}
		by.method, by.password, by.replaces, by.authenticatedAt = methodPassword, checked, replacedSession, nil
		in, err = s.signIn(ctx, tx, userID, by)
		return err
	})
	return in, err
}

func (s *Service) RegisterWithProvider(ctx context.Context, attemptSecret, name, replacedSession string) (User, NewSession, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	if err := fields.Err(); err != nil {
		return User{}, NewSession{}, err
	}
	a, err := readAttempt(ctx, s.pool, attemptSecret, "", stepConnect)
	if err != nil {
		return User{}, NewSession{}, err
	}
	in := newAccount{email: *a.email, name: name, invitation: a.invitation}
	if err := s.mayRegister(ctx, in); err != nil {
		return User{}, NewSession{}, err
	}
	var user User
	var session NewSession
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		a, by, err := s.useAttempt(ctx, tx, attemptSecret, nil, false, stepConnect)
		if err != nil {
			return err
		}
		by.method, by.providerID, by.providerName, by.replaces = methodProvider, a.providerID, *a.providerName, replacedSession
		user, session, err = s.createAccount(ctx, tx, in, by)
		return err
	})
	return user, session, emailTaken(err)
}
