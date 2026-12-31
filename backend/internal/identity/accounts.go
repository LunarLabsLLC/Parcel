package identity

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/password"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const RegistrationSetup = "setup"

type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	InstanceAdmin bool      `json:"instance_admin"`
	CreatedAt     time.Time `json:"created_at"`

	PasswordChangedAt        *time.Time `json:"password_changed_at"`
	PasswordFromRecoveryLink bool       `json:"password_from_recovery_link"`
}

const userColumns = `id::text, email, name, instance_admin, created_at, password_changed_at, ` + passwordFromLink

type Service struct {
	pool          *pgxpool.Pool
	organizations *tenancy.Service
	hasher        *password.Hasher
	registration  config.Registration
	setupToken    string
	sessionTTL    time.Duration
	providers     *providers.Store
	openid        *openid.Client
	twoStep       *twostep.Store
	passkeys      *passkeys.Store
	log           *slog.Logger
	claimed       atomic.Bool
}

func New(pool *pgxpool.Pool, organizations *tenancy.Service, registration config.Registration, setupToken string, sessionTTL time.Duration, store *providers.Store, client *openid.Client, twoStep *twostep.Store, keys *passkeys.Store, log *slog.Logger) *Service {
	return &Service{
		pool: pool, organizations: organizations, hasher: password.NewHasher(), registration: registration, setupToken: setupToken, sessionTTL: sessionTTL,
		providers: store, openid: client, twoStep: twoStep, passkeys: keys, log: log,
	}
}

func (s *Service) Claimed(ctx context.Context) (bool, error) {
	if s.claimed.Load() {
		return true, nil
	}
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&exists); err != nil {
		return false, fmt.Errorf("check for accounts: %w", err)
	}
	if exists {
		s.claimed.Store(true)
	}
	return exists, nil
}

func (s *Service) RegistrationMode(ctx context.Context) (string, error) {
	claimed, err := s.Claimed(ctx)
	if err != nil {
		return "", err
	}
	if !claimed {
		return RegistrationSetup, nil
	}
	registration, _, err := s.EffectiveRegistration(ctx, s.pool)
	return string(registration), err
}

func (s *Service) EffectiveRegistration(ctx context.Context, db database.Querier) (effective config.Registration, missing []string, err error) {
	if s.registration != config.RegistrationOpen {
		return s.registration, []string{}, nil
	}
	missing, err = quotas.MissingForOpenRegistration(ctx, db)
	if err != nil || len(missing) > 0 {
		return config.RegistrationInviteOnly, missing, err
	}
	return config.RegistrationOpen, missing, nil
}

type Registration struct {
	Email           string
	Password        string
	Name            string
	SetupToken      string
	InvitationToken string
}

func (s *Service) Register(ctx context.Context, r Registration, replacedSession string) (User, NewSession, error) {
	var fields validate.Fields
	r.Email = fields.Email("email", r.Email)
	r.Name = fields.Name("name", r.Name)
	if !password.Acceptable(r.Password) {
		fields.Add("password", passwordRule)
	}
	if err := fields.Err(); err != nil {
		return User{}, NewSession{}, err
	}
	in := newAccount{email: r.Email, name: r.Name, setupToken: r.SetupToken, invitation: hashOf(r.InvitationToken)}
	if err := s.mayRegister(ctx, in); err != nil {
		return User{}, NewSession{}, err
	}
	hash, err := s.hasher.Hash(ctx, r.Password)
	if err != nil {
		return User{}, NewSession{}, err
	}
	in.passwordHash = &hash
	var user User
	var session NewSession
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		user, session, err = s.createAccount(ctx, tx, in, arrival{method: methodPassword, replaces: replacedSession})
		return err
	})
	return user, session, emailTaken(err)
}

type newAccount struct {
	email        string
	name         string
	passwordHash *string
	setupToken   string
	invitation   []byte
}

func hashOf(secret string) []byte {
	if secret == "" {
		return nil
	}
	return token.Hash(secret)
}

func emailTaken(err error) error {
	if constraint, taken := database.UniqueViolation(err); taken && constraint == "users_email_key" {
		return problem.Conflict("email_taken", "An account with this email address already exists.")
	}
	return err
}

func (s *Service) createAccount(ctx context.Context, tx pgx.Tx, in newAccount, by arrival) (User, NewSession, error) {
	user, err := s.insertUser(ctx, tx, in)
	if err != nil {
		return User{}, NewSession{}, err
	}
	if _, err := s.organizations.CreatePersonalWorkspace(ctx, tx, user.ID, user.Name, user.Email); err != nil {
		return User{}, NewSession{}, err
	}
	registered := by.describe()
	origin, err := tenancy.UseInstanceInvitation(ctx, tx, in.invitation, user.Email)
	if err != nil {
		return User{}, NewSession{}, err
	}
	if origin != nil {
		registered["instance_invitation"] = origin
	} else if in.invitation != nil {
		if _, err := tenancy.AcceptInvitation(ctx, tx, in.invitation, user.ID, user.Email); err != nil {
			return User{}, NewSession{}, err
		}
	}
	if user.InstanceAdmin {
		registered["instance_admin"] = true
	}
	if err := recordAccount(ctx, tx, "account.register", user, registered); err != nil {
		return User{}, NewSession{}, err
	}
	if by.connects != nil {
		if err := connect(ctx, tx, user, *by.connects); err != nil {
			return User{}, NewSession{}, err
		}
	}
	session, err := s.startSession(ctx, tx, user.ID, by)
	return user, session, err
}

func (s *Service) mayRegister(ctx context.Context, in newAccount) error {
	mode, err := s.RegistrationMode(ctx)
	if err != nil {
		return err
	}
	switch {
	case mode == RegistrationSetup:
		if s.setupToken == "" || subtle.ConstantTimeCompare([]byte(in.setupToken), []byte(s.setupToken)) != 1 {
			return problem.Forbidden("setup_token_invalid", "The first account needs the setup token from the server configuration or log.")
		}
	case mode == string(config.RegistrationOpen):
	case in.invitation != nil:
		preview, err := s.organizations.PreviewInvitation(ctx, in.invitation)
		if err != nil {
			return err
		}
		if preview.Email != in.email {
			return problem.Forbidden("invitation_for_another_email", "This invitation was sent to a different email address.")
		}
	default:
		return problem.Forbidden("registration_closed", "This instance accepts new accounts by invitation only.")
	}
	return nil
}

func (s *Service) insertUser(ctx context.Context, tx pgx.Tx, in newAccount) (User, error) {
	if err := tenancy.HoldNewAccounts(ctx, tx); err != nil {
		return User{}, err
	}
	var first bool
	if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM users)`).Scan(&first); err != nil {
		return User{}, fmt.Errorf("check for accounts: %w", err)
	}
	registration, _, err := s.EffectiveRegistration(ctx, tx)
	if err != nil {
		return User{}, err
	}
	if !first && in.setupToken != "" && in.invitation == nil && registration != config.RegistrationOpen {
		return User{}, problem.Forbidden("registration_closed", "This instance was already set up.")
	}
	return oneUser(tx.Query(ctx, `
		INSERT INTO users (email, name, password_hash, password_changed_at, instance_admin)
		VALUES ($1, $2, $3, CASE WHEN $3::text IS NOT NULL THEN now() END, $4) RETURNING `+userColumns,
		in.email, in.name, in.passwordHash, first))
}

func oneUser(rows pgx.Rows, err error) (User, error) {
	if err != nil {
		return User{}, fmt.Errorf("query user: %w", err)
	}
	user, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[User])
	if err != nil {
		return User{}, fmt.Errorf("query user: %w", err)
	}
	return user, nil
}

type Account struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	InstanceAdmin bool      `json:"instance_admin"`
	Disabled      bool      `json:"disabled"`
	TwoStep       bool      `json:"two_step"`
	CreatedAt     time.Time `json:"created_at"`

	RecoveryLinkExpiresAt *time.Time `json:"recovery_link_expires_at"`

	OrganizationsCreated      int  `json:"organizations_created"`
	OrganizationLimit         int  `json:"organization_limit"`
	OrganizationLimitOverride *int `json:"organization_limit_override"`
	OrganizationLimitDefault  int  `json:"organization_limit_default"`
}

const accountColumns = `id::text, email, name, instance_admin, disabled_at IS NOT NULL, uses_two_step(id), created_at,
	(SELECT l.expires_at FROM recovery_links l WHERE l.user_id = users.id AND ` + recoveryLinkWorks + `),
	organizations_created(id), coalesce(organization_limit, $1), organization_limit, $1::integer`

func (s *Service) WithEmail(ctx context.Context, email string) (found []Account, err error) {
	var fields validate.Fields
	email = fields.Email("email", email)
	if err := fields.Err(); err != nil {
		return nil, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+accountColumns+` FROM users WHERE email = $2`, s.organizations.PerAccount(), email)
		if err != nil {
			return fmt.Errorf("find account: %w", err)
		}
		if found, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Account]); err != nil {
			return fmt.Errorf("find account: %w", err)
		}
		looked := audit.Entry{Action: "account.look_up", Resource: audit.Resource{Type: "account"}, Metadata: map[string]any{"found": len(found) > 0}}
		if len(found) > 0 {
			looked.Resource.ID, looked.Resource.Name = &found[0].ID, found[0].Email
		}
		return audit.Record(ctx, tx, looked)
	})
	return found, err
}

func (s *Service) SetOrganizationLimit(ctx context.Context, accountID string, limit *int) (account Account, err error) {
	if !validate.UUID(accountID) {
		return Account{}, problem.NotFound("account")
	}
	if limit != nil && (*limit < 0 || *limit > 10_000) {
		return Account{}, problem.InvalidField("organization_limit", "must be a whole number from 0 to 10000, or null for the default")
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var before *int
		err := tx.QueryRow(ctx, `SELECT organization_limit FROM users WHERE id = $1 FOR NO KEY UPDATE`, accountID).Scan(&before)
		if errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound("account")
		}
		if err != nil {
			return fmt.Errorf("read organization limit: %w", err)
		}
		account, err = oneAccount(tx.Query(ctx, `UPDATE users SET organization_limit = $3, updated_at = now() WHERE id = $2 RETURNING `+accountColumns, s.organizations.PerAccount(), accountID, limit))
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action: "account.organization_limit_update", Resource: audit.Resource{Type: "account", ID: &account.ID, Name: account.Email},
			Metadata: map[string]any{"from": before, "to": limit, "default": s.organizations.PerAccount()},
		})
	})
	return account, err
}

func oneAccount(rows pgx.Rows, err error) (Account, error) {
	if err != nil {
		return Account{}, fmt.Errorf("query account: %w", err)
	}
	account, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Account])
	if err != nil {
		return Account{}, fmt.Errorf("query account: %w", err)
	}
	return account, nil
}

type SignIn struct {
	User       User
	Session    NewSession
	SecondStep *NewAttempt
}

func (s *Service) Login(ctx context.Context, email, secret string, endsOthers bool, replacedSession string) (in SignIn, err error) {
	userID, checked, err := s.checkPassword(ctx, email, secret)
	if err != nil {
		return SignIn{}, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		in, err = s.signIn(ctx, tx, userID, arrival{method: methodPassword, password: checked, endsOthers: endsOthers, replaces: replacedSession})
		return err
	})
	return in, err
}

func (s *Service) checkPassword(ctx context.Context, email, secret string) (userID string, hash *string, err error) {
	email = new(validate.Fields).Email("email", email)
	err = s.pool.QueryRow(ctx, `SELECT id::text, password_hash FROM users WHERE email = $1`, email).Scan(&userID, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", nil, fmt.Errorf("find account: %w", err)
	}
	valid, err := s.hasher.Verify(ctx, hash, secret)
	if err != nil {
		return "", nil, err
	}
	if !valid {
		return "", nil, invalidCredentials()
	}
	return userID, hash, nil
}

func invalidCredentials() error {
	return problem.New(http.StatusUnauthorized, "invalid_credentials", "The email address or password is wrong.")
}

const (
	methodPassword = "password"
	methodProvider = "provider"
	methodPasskey  = "passkey"
)

type arrival struct {
	method       string
	password     *string
	secondStep   *string
	methodID     *string
	providerID   *string
	providerName string
	replaces     string
	endsOthers   bool
	connects     *link
	invitation   []byte

	authenticatedAt *time.Time
}

func (a arrival) describe() map[string]any {
	out := map[string]any{"method": a.method}
	if a.providerID != nil {
		out["provider_id"], out["provider"] = *a.providerID, a.providerName
	}
	if a.secondStep != nil {
		out["second_step"] = *a.secondStep
	}
	return out
}

func keepAccount(ctx context.Context, tx pgx.Tx, userID string, endsOthers bool) error {
	lock := "SHARE"
	if endsOthers {
		lock = "NO KEY UPDATE"
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR `+lock, userID); err != nil {
		return fmt.Errorf("lock account: %w", err)
	}
	return nil
}

func (s *Service) signIn(ctx context.Context, tx pgx.Tx, userID string, by arrival) (SignIn, error) {
	if err := keepAccount(ctx, tx, userID, by.endsOthers); err != nil {
		return SignIn{}, err
	}
	var usesTwoStep, disabled, passwordChanged, methodRemoved bool
	err := tx.QueryRow(ctx, `
		SELECT uses_two_step(id), disabled_at IS NOT NULL, $2::text IS NOT NULL AND password_hash IS DISTINCT FROM $2,
			$3::uuid IS NOT NULL AND NOT EXISTS (SELECT 1 FROM passkeys k WHERE k.id = $3 AND k.user_id = u.id)
				AND NOT EXISTS (SELECT 1 FROM authenticator_apps a WHERE a.id = $3 AND a.user_id = u.id)
		FROM users u WHERE id = $1`, userID, by.password, by.methodID).Scan(&usesTwoStep, &disabled, &passwordChanged, &methodRemoved)
	if err != nil {
		return SignIn{}, fmt.Errorf("read account: %w", err)
	}
	if passwordChanged {
		return SignIn{}, invalidCredentials()
	}
	if methodRemoved && *by.secondStep == twostep.Passkey {
		return SignIn{}, passkeys.Refused()
	}
	if methodRemoved {
		return SignIn{}, twostep.InvalidCode()
	}
	if usesTwoStep && by.secondStep == nil {
		next, err := awaitSecondStep(ctx, tx, userID, by)
		return SignIn{SecondStep: &next}, err
	}
	if disabled {
		return SignIn{}, accountDisabled(ctx, tx, userID)
	}
	if by.method == methodPassword {
		if err := ownsPassword(ctx, tx, userID); err != nil {
			return SignIn{}, err
		}
	}
	user, err := oneUser(tx.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, userID))
	if err != nil {
		return SignIn{}, err
	}
	if by.connects != nil {
		if err := connect(ctx, tx, user, *by.connects); err != nil {
			return SignIn{}, err
		}
	}
	if by.invitation != nil {
		if _, err := tenancy.AcceptInvitation(ctx, tx, by.invitation, user.ID, user.Email); err != nil && !errors.Is(err, tenancy.AlreadyMember()) {
			return SignIn{}, err
		}
	}
	session, err := s.startSession(ctx, tx, userID, by)
	if err != nil {
		return SignIn{}, err
	}
	if err := recordAccount(ctx, tx, "account.login", user, by.describe()); err != nil {
		return SignIn{}, err
	}
	if by.endsOthers {
		err = endOthersAtSignIn(ctx, tx, user, session)
	}
	return SignIn{User: user, Session: session}, err
}

func accountDisabled(ctx context.Context, db database.Querier, userID string) error {
	refusal := problem.Forbidden("account_disabled", "The operator of this instance has disabled this account.")
	err := db.QueryRow(ctx, `
		SELECT notice FROM organization_suspensions WHERE $1::uuid = ANY (disabled_accounts) AND notice IS NOT NULL
		ORDER BY created_at DESC LIMIT 1`, userID).Scan(&refusal.Notice)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("read suspension notice: %w", err)
	}
	return refusal
}

func (s *Service) User(ctx context.Context, userID string) (User, error) {
	return oneUser(s.pool.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, userID))
}

func (s *Service) CountWithPassword(ctx context.Context) (count int64, err error) {
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE password_hash IS NOT NULL`).Scan(&count); err != nil {
		return 0, fmt.Errorf("count accounts with a password: %w", err)
	}
	return count, nil
}

func (s *Service) Rename(ctx context.Context, userID, name string) (User, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	if err := fields.Err(); err != nil {
		return User{}, err
	}
	return oneUser(s.pool.Query(ctx, `UPDATE users SET name = $2, updated_at = now() WHERE id = $1 RETURNING `+userColumns, userID, name))
}

const passwordRule = "must have at least 12 characters and at most 256 bytes"

func (s *Service) ChangePassword(ctx context.Context, principal authz.Principal, current, next string) (user User, err error) {
	userID := principal.UserID
	if !password.Acceptable(next) {
		return User{}, problem.InvalidField("new_password", passwordRule)
	}
	var stored *string
	var fromLink bool
	if err := s.pool.QueryRow(ctx, `SELECT password_hash, `+passwordFromLink+` FROM users WHERE id = $1`, userID).Scan(&stored, &fromLink); err != nil {
		return User{}, fmt.Errorf("read password: %w", err)
	}
	fromLink = fromLink && current == ""
	if stored == nil || fromLink {
		if !principal.SignedInRecently() {
			return User{}, RecentSignInRequired("Sign in again to set a password.")
		}
	} else if valid, err := s.hasher.Verify(ctx, stored, current); err != nil {
		return User{}, err
	} else if !valid {
		return User{}, problem.InvalidField("current_password", "is wrong")
	}
	hash, err := s.hasher.Hash(ctx, next)
	if err != nil {
		return User{}, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		changed, err := tx.Exec(ctx, `
			UPDATE users SET password_hash = $2, password_changed_at = now(), updated_at = now()
			WHERE id = $1 AND password_hash IS NOT DISTINCT FROM $3 AND (NOT $4 OR `+passwordFromLink+`)`, userID, hash, stored, fromLink)
		if err != nil {
			return fmt.Errorf("change password: %w", err)
		}
		if changed.RowsAffected() == 0 {
			return problem.Conflict("password_changed_elsewhere", "The password was changed by another request.")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND id <> $2`, userID, principal.SessionID); err != nil {
			return fmt.Errorf("end other sessions: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE user_id = $1`, userID); err != nil {
			return fmt.Errorf("end sign-in attempts: %w", err)
		}
		if err := ownsPassword(ctx, tx, userID); err != nil {
			return err
		}
		cancelled, err := cancelRecoveryLink(ctx, tx, account)
		if err != nil {
			return err
		}
		if cancelled {
			if err := account.Record(ctx, tx, recoveryLinkRevoked, nil); err != nil {
				return err
			}
		}
		user, err = oneUser(tx.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, userID))
		if err != nil {
			return err
		}
		var replaced map[string]any
		if fromLink {
			replaced = map[string]any{"replaced_recovery_link_password": true}
		}
		return recordAccount(ctx, tx, "account.password_change", user, replaced)
	})
	return user, err
}

func (s *Service) HasPasswordFrom(ctx context.Context, email string, at time.Time) (same bool, err error) {
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1 AND password_changed_at = $2)`, email, at).Scan(&same); err != nil {
		return false, fmt.Errorf("compare password time: %w", err)
	}
	return same, nil
}

func RecentSignInRequired(detail string) error {
	return problem.Forbidden("recent_sign_in_required", detail)
}

func recordAccount(ctx context.Context, tx pgx.Tx, action string, user User, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action:   action,
		Actor:    &audit.Actor{Type: "user", ID: &user.ID, Name: user.Name},
		Resource: audit.Resource{Type: "account", ID: &user.ID, Name: user.Email},
		Metadata: metadata,
	})
}

func SetupToken(configured string) string {
	if configured != "" {
		return configured
	}
	return token.New()
}
