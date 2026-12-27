package identity

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/password"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const (
	firstAccountLock = 7230418852

	RegistrationSetup = "setup"
)

type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	InstanceAdmin bool      `json:"instance_admin"`
	CreatedAt     time.Time `json:"created_at"`
}

const userColumns = `id::text, email, name, instance_admin, created_at`

type Service struct {
	pool         *pgxpool.Pool
	hasher       *password.Hasher
	registration config.Registration
	setupToken   string
	sessionTTL   time.Duration
	claimed      atomic.Bool
}

func New(pool *pgxpool.Pool, registration config.Registration, setupToken string, sessionTTL time.Duration) *Service {
	return &Service{pool: pool, hasher: password.NewHasher(), registration: registration, setupToken: setupToken, sessionTTL: sessionTTL}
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
	return string(s.registration), nil
}

type Registration struct {
	Email           string
	Password        string
	Name            string
	SetupToken      string
	InvitationToken string
}

func (s *Service) Register(ctx context.Context, r Registration) (User, NewSession, error) {
	var fields validate.Fields
	r.Email = fields.Email("email", r.Email)
	r.Name = fields.Name("name", r.Name)
	if !password.Acceptable(r.Password) {
		fields.Add("password", passwordRule)
	}
	if err := fields.Err(); err != nil {
		return User{}, NewSession{}, err
	}
	if err := s.mayRegister(ctx, r); err != nil {
		return User{}, NewSession{}, err
	}
	hash, err := s.hasher.Hash(ctx, r.Password)
	if err != nil {
		return User{}, NewSession{}, err
	}
	var user User
	var session NewSession
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if user, err = s.insertUser(ctx, tx, r, hash); err != nil {
			return err
		}
		if _, err := tenancy.CreatePersonalWorkspace(ctx, tx, user.ID, user.Name, user.Email); err != nil {
			return err
		}
		if r.InvitationToken != "" {
			if _, err := tenancy.AcceptInvitation(ctx, tx, r.InvitationToken, user.ID, user.Email); err != nil {
				return err
			}
		}
		if err := recordAccount(ctx, tx, "account.register", user); err != nil {
			return err
		}
		session, err = s.startSession(ctx, tx, user.ID)
		return err
	})
	if constraint, taken := database.UniqueViolation(err); taken && constraint == "users_email_key" {
		return User{}, NewSession{}, problem.Conflict("email_taken", "An account with this email address already exists.")
	}
	return user, session, err
}

func (s *Service) mayRegister(ctx context.Context, r Registration) error {
	mode, err := s.RegistrationMode(ctx)
	if err != nil {
		return err
	}
	switch {
	case mode == RegistrationSetup:
		if s.setupToken == "" || subtle.ConstantTimeCompare([]byte(r.SetupToken), []byte(s.setupToken)) != 1 {
			return problem.Forbidden("setup_token_invalid", "The first account needs the setup token from the server configuration or log.")
		}
	case mode == string(config.RegistrationOpen):
	case r.InvitationToken != "":
		preview, err := tenancy.New(s.pool).PreviewInvitation(ctx, r.InvitationToken)
		if err != nil {
			return err
		}
		if preview.Email != r.Email {
			return problem.Forbidden("invitation_for_another_email", "This invitation was sent to a different email address.")
		}
	default:
		return problem.Forbidden("registration_closed", "This instance accepts new accounts by invitation only.")
	}
	return nil
}

func (s *Service) insertUser(ctx context.Context, tx pgx.Tx, r Registration, hash string) (User, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, firstAccountLock); err != nil {
		return User{}, fmt.Errorf("lock registration: %w", err)
	}
	var first bool
	if err := tx.QueryRow(ctx, `SELECT NOT EXISTS (SELECT 1 FROM users)`).Scan(&first); err != nil {
		return User{}, fmt.Errorf("check for accounts: %w", err)
	}
	if !first && r.SetupToken != "" && r.InvitationToken == "" && s.registration != config.RegistrationOpen {
		return User{}, problem.Forbidden("registration_closed", "This instance was already set up.")
	}
	rows, err := tx.Query(ctx, `
		INSERT INTO users (email, name, password_hash, instance_admin) VALUES ($1, $2, $3, $4) RETURNING `+userColumns,
		r.Email, r.Name, hash, first)
	return oneUser(rows, err)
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

func (s *Service) Login(ctx context.Context, email, secret, replacedSession string) (User, NewSession, error) {
	email = new(validate.Fields).Email("email", email)
	var userID string
	var hash *string
	var disabled bool
	err := s.pool.QueryRow(ctx, `SELECT id::text, password_hash, disabled_at IS NOT NULL FROM users WHERE email = $1`, email).
		Scan(&userID, &hash, &disabled)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return User{}, NewSession{}, fmt.Errorf("find account: %w", err)
	}
	valid, err := s.hasher.Verify(ctx, hash, secret)
	if err != nil {
		return User{}, NewSession{}, err
	}
	if !valid {
		return User{}, NewSession{}, problem.New(http.StatusUnauthorized, "invalid_credentials", "The email address or password is wrong.")
	}
	if disabled {
		return User{}, NewSession{}, s.accountDisabled(ctx, userID)
	}
	var user User
	var session NewSession
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if user, err = oneUser(tx.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, userID)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, token.Hash(replacedSession)); err != nil {
			return fmt.Errorf("end replaced session: %w", err)
		}
		if session, err = s.startSession(ctx, tx, userID); err != nil {
			return err
		}
		return recordAccount(ctx, tx, "account.login", user)
	})
	return user, session, err
}

func (s *Service) accountDisabled(ctx context.Context, userID string) error {
	refusal := problem.Forbidden("account_disabled", "The operator of this instance has disabled this account.")
	err := s.pool.QueryRow(ctx, `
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

func (s *Service) Rename(ctx context.Context, userID, name string) (User, error) {
	var fields validate.Fields
	name = fields.Name("name", name)
	if err := fields.Err(); err != nil {
		return User{}, err
	}
	return oneUser(s.pool.Query(ctx, `UPDATE users SET name = $2, updated_at = now() WHERE id = $1 RETURNING `+userColumns, userID, name))
}

const passwordRule = "must have at least 12 characters and at most 256 bytes"

func (s *Service) ChangePassword(ctx context.Context, userID, sessionID, current, next string) error {
	if !password.Acceptable(next) {
		return problem.InvalidField("new_password", passwordRule)
	}
	var stored *string
	if err := s.pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&stored); err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	valid, err := s.hasher.Verify(ctx, stored, current)
	if err != nil {
		return err
	}
	if !valid {
		return problem.InvalidField("current_password", "is wrong")
	}
	hash, err := s.hasher.Hash(ctx, next)
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		changed, err := tx.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = now() WHERE id = $1 AND password_hash = $3`, userID, hash, stored)
		if err != nil {
			return fmt.Errorf("change password: %w", err)
		}
		if changed.RowsAffected() == 0 {
			return problem.Conflict("password_changed_elsewhere", "The password was changed by another request.")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND id <> $2`, userID, sessionID); err != nil {
			return fmt.Errorf("end other sessions: %w", err)
		}
		user, err := oneUser(tx.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, userID))
		if err != nil {
			return err
		}
		return recordAccount(ctx, tx, "account.password_change", user)
	})
}

func recordAccount(ctx context.Context, tx pgx.Tx, action string, user User) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action:   action,
		Actor:    &audit.Actor{Type: "user", ID: &user.ID, Name: user.Name},
		Resource: audit.Resource{Type: "account", ID: &user.ID, Name: user.Email},
	})
}

func SetupToken(configured string) string {
	if configured != "" {
		return configured
	}
	return token.New()
}
