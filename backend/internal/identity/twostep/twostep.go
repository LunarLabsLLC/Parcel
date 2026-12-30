package twostep

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
)

const (
	AuthenticatorApp = "authenticator_app"
	Passkey          = "passkey"
	RecoveryCode     = "recovery_code"

	RecoveryLinkUsed = "account.recovery_link_use"
	SessionsRevoked  = "account.sessions_revoke"

	reset     = "account.two_step_reset"
	waited    = "account.two_step_wait"
	newsLasts = 30 * 24 * time.Hour
)

type Store struct {
	pool        *pgxpool.Pool
	vault       *sealing.Vault
	issuer      string
	passkeyHost string
	log         *slog.Logger
}

func New(pool *pgxpool.Pool, vault *sealing.Vault, publicURL *url.URL, passkeyHost string, log *slog.Logger) *Store {
	return &Store{pool: pool, vault: vault, issuer: publicURL.Hostname(), passkeyHost: passkeyHost, log: log}
}

type Account struct {
	ID     string
	Email  string
	UsesIt bool
}

func Lock(ctx context.Context, tx pgx.Tx, userID string) (Account, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR UPDATE`, userID); err != nil {
		return Account{}, fmt.Errorf("lock account: %w", err)
	}
	a := Account{ID: userID}
	err := tx.QueryRow(ctx, `SELECT email, uses_two_step(id) FROM users WHERE id = $1`, userID).Scan(&a.Email, &a.UsesIt)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, problem.NotFound("account")
	}
	if err != nil {
		return a, fmt.Errorf("read account: %w", err)
	}
	return a, nil
}

func LockOwn(ctx context.Context, tx pgx.Tx, principal authz.Principal) (Account, error) {
	account, err := Lock(ctx, tx, principal.UserID)
	if err != nil {
		return account, err
	}
	return account, principal.StillSignedIn(ctx, tx)
}

func (a Account) Record(ctx context.Context, tx pgx.Tx, action string, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{Action: action, Resource: audit.Resource{Type: "account", ID: &a.ID, Name: a.Email}, Metadata: metadata})
}

type Added struct {
	RecoveryCodes []string `json:"recovery_codes"`
	EndedSessions int64    `json:"ended_sessions"`
}

func (a Account) MethodAdded(ctx context.Context, tx pgx.Tx, principal authz.Principal, method, methodID string) (Added, error) {
	if _, err := tx.Exec(ctx, `
		UPDATE sessions SET second_step_method_ids = array_append(second_step_method_ids, $2), second_step = CASE WHEN $3 THEN second_step ELSE $4 END
		WHERE id = $1`, principal.SessionID, methodID, a.UsesIt, method); err != nil {
		return Added{}, fmt.Errorf("tie session to the method: %w", err)
	}
	if a.UsesIt {
		return Added{}, nil
	}
	ended, err := a.EndSessions(ctx, tx, principal.SessionID, nil)
	if err != nil {
		return Added{}, err
	}
	codes, err := a.newRecoveryCodes(ctx, tx)
	return Added{RecoveryCodes: codes, EndedSessions: ended}, err
}

type Removed struct {
	EndedSessions int64 `json:"ended_sessions"`
}

func (a Account) MethodRemoved(ctx context.Context, tx pgx.Tx, principal authz.Principal, methodID string) (Removed, error) {
	ended, err := a.EndSessions(ctx, tx, principal.SessionID, &methodID)
	if err != nil {
		return Removed{}, err
	}
	removed := Removed{EndedSessions: ended}
	var uses bool
	if err := tx.QueryRow(ctx, `SELECT uses_two_step($1)`, a.ID).Scan(&uses); err != nil {
		return Removed{}, fmt.Errorf("check for other methods: %w", err)
	}
	if uses {
		return removed, nil
	}
	requiring, err := requiredBy(ctx, tx, a.ID)
	if err != nil {
		return Removed{}, err
	}
	if len(requiring) > 0 {
		names := make([]string, len(requiring))
		for i, org := range requiring {
			names[i] = org.Name
		}
		return Removed{}, problem.Conflict("two_step_required_by_organization",
			"You cannot turn two-step sign-in off while you are a member of an organization that requires it: "+strings.Join(names, ", ")+".")
	}
	if _, err := tx.Exec(ctx, `DELETE FROM recovery_codes WHERE user_id = $1`, a.ID); err != nil {
		return Removed{}, fmt.Errorf("delete recovery codes: %w", err)
	}
	return removed, a.EndSignIns(ctx, tx)
}

func (a Account) EndSignIns(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE user_id = $1`, a.ID); err != nil {
		return fmt.Errorf("end sign-in attempts: %w", err)
	}
	return nil
}

func (a Account) EndSessions(ctx context.Context, tx pgx.Tx, keep string, methodID *string) (live int64, err error) {
	err = tx.QueryRow(ctx, `
		WITH ended AS (
			DELETE FROM sessions WHERE user_id = $1 AND id IS DISTINCT FROM nullif($2, '')::uuid AND ($3::uuid IS NULL OR $3 = ANY (second_step_method_ids))
			RETURNING expires_at > now() AND last_seen_at > $4 AS live
		) SELECT count(*) FILTER (WHERE live) FROM ended`, a.ID, keep, methodID, time.Now().Add(-authz.IdleTimeout)).Scan(&live)
	if err != nil {
		return 0, fmt.Errorf("end other sessions: %w", err)
	}
	return live, nil
}

type Organization struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func requiredBy(ctx context.Context, db database.Querier, userID string) ([]Organization, error) {
	rows, err := db.Query(ctx, `
		SELECT o.id::text, o.slug, o.name FROM organizations o JOIN memberships m ON m.organization_id = o.id
		WHERE m.user_id = $1 AND o.two_step_required_at IS NOT NULL ORDER BY o.name, o.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list organizations that require two-step sign-in: %w", err)
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Organization])
}

type App struct {
	AddedAt    time.Time  `json:"added_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CanRemove  bool       `json:"can_remove"`
}

type Codes struct {
	Left      int        `json:"left"`
	Total     int        `json:"total"`
	CreatedAt *time.Time `json:"created_at"`
}

type WrongCodes struct {
	At        time.Time `json:"at"`
	IP        *string   `json:"ip"`
	UserAgent string    `json:"user_agent"`
}

type Status struct {
	App              *App           `json:"authenticator_app"`
	Codes            *Codes         `json:"recovery_codes"`
	RequiredBy       []Organization `json:"required_by"`
	UsedRecoveryCode bool           `json:"used_recovery_code"`
	WrongCodes       *WrongCodes    `json:"wrong_codes"`
	ResetAt          *time.Time     `json:"reset_at"`
	ResetBy          *string        `json:"reset_by"`
	SessionsEndedAt  *time.Time     `json:"sessions_ended_at"`
	NoticePending    bool           `json:"notice_pending"`
	OtherWayIn       bool           `json:"-"`
}

func (s *Store) Status(ctx context.Context, principal authz.Principal) (Status, error) {
	var on bool
	var added, used, seen *time.Time
	var codes Codes
	var status Status
	err := s.pool.QueryRow(ctx, `
		SELECT a.created_at, a.last_used_at, coalesce(s.second_step = $3, false), c.unused, c.total, c.created_at,
			u.password_hash IS NOT NULL OR EXISTS (
				SELECT 1 FROM user_identities i JOIN identity_providers p ON p.id = i.provider_id WHERE i.user_id = u.id AND p.enabled),
			uses_two_step(u.id), u.two_step_notices_seen_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		LEFT JOIN authenticator_apps a ON a.user_id = s.user_id
		CROSS JOIN LATERAL (
			SELECT count(*) FILTER (WHERE used_at IS NULL) AS unused, count(*) AS total, max(created_at) AS created_at FROM recovery_codes WHERE user_id = s.user_id
		) c
		WHERE s.id = $1 AND s.user_id = $2`, principal.SessionID, principal.UserID, RecoveryCode,
	).Scan(&added, &used, &status.UsedRecoveryCode, &codes.Left, &codes.Total, &codes.CreatedAt, &status.OtherWayIn, &on, &seen)
	if errors.Is(err, pgx.ErrNoRows) {
		return status, authz.Unauthenticated()
	}
	if err != nil {
		return status, fmt.Errorf("read two-step sign-in: %w", err)
	}
	if added != nil {
		status.App = &App{AddedAt: *added, LastUsedAt: used}
	}
	if codes.Total > 0 {
		status.Codes = &codes
	}
	if status.RequiredBy, err = requiredBy(ctx, s.pool, principal.UserID); err != nil {
		return status, err
	}
	wrong, err := s.lately(ctx, principal.UserID, waited)
	if err != nil {
		return status, err
	}
	isNew := func(notice time.Time) bool { return seen == nil || notice.After(*seen) }
	if wrong != nil {
		status.NoticePending = isNew(wrong.CreatedAt)
		status.WrongCodes = &WrongCodes{At: wrong.CreatedAt, IP: wrong.IP, UserAgent: wrong.UserAgent}
	}
	revoked, err := s.lately(ctx, principal.UserID, SessionsRevoked)
	if err != nil {
		return status, err
	}
	if revoked != nil {
		status.NoticePending = status.NoticePending || isNew(revoked.CreatedAt)
		status.SessionsEndedAt = &revoked.CreatedAt
	}
	if on {
		return status, nil
	}
	ended, err := s.lately(ctx, principal.UserID, reset, RecoveryLinkUsed)
	if ended != nil {
		by := "administrator"
		if ended.Action == RecoveryLinkUsed {
			by = "recovery_link"
		}
		status.ResetAt, status.ResetBy = &ended.CreatedAt, &by
		status.NoticePending = status.NoticePending || isNew(ended.CreatedAt)
	}
	return status, err
}

func (s *Store) SeeNotices(ctx context.Context, userID string, through time.Time) error {
	if _, err := s.pool.Exec(ctx, `
		UPDATE users SET two_step_notices_seen_at = greatest(two_step_notices_seen_at, least($2, now())) WHERE id = $1`, userID, through); err != nil {
		return fmt.Errorf("mark two-step notices as seen: %w", err)
	}
	return nil
}

func (s *Store) lately(ctx context.Context, userID string, actions ...string) (*audit.Event, error) {
	events, err := audit.About(ctx, s.pool, "account", userID, 1, actions...)
	if err != nil || len(events) == 0 || time.Since(events[0].CreatedAt) > newsLasts {
		return nil, err
	}
	return &events[0], nil
}

func (s *Store) Methods(ctx context.Context, userID string) ([]string, error) {
	methods := []string{}
	for _, m := range []struct {
		name, query string
		args        []any
	}{
		{AuthenticatorApp, `SELECT EXISTS (SELECT 1 FROM authenticator_apps WHERE user_id = $1)`, []any{userID}},
		{Passkey, `SELECT EXISTS (SELECT 1 FROM passkeys WHERE user_id = $1 AND host = $2)`, []any{userID, s.passkeyHost}},
		{RecoveryCode, `SELECT EXISTS (SELECT 1 FROM recovery_codes WHERE user_id = $1 AND used_at IS NULL)`, []any{userID}},
	} {
		var has bool
		if err := s.pool.QueryRow(ctx, m.query, m.args...).Scan(&has); err != nil {
			return nil, fmt.Errorf("list second steps: %w", err)
		}
		if has {
			methods = append(methods, m.name)
		}
	}
	return methods, nil
}

func (s *Store) Reset(ctx context.Context, accountID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := Lock(ctx, tx, accountID)
		if err != nil {
			return err
		}
		if !account.UsesIt {
			return off("This account does not use two-step sign-in.")
		}
		methods, err := account.RemoveMethods(ctx, tx)
		if err != nil {
			return err
		}
		if err := account.KeepsAWayIn(ctx, tx, s.passkeyHost, "A passkey is the only way to sign in to this account, so resetting it would lock the person out."); err != nil {
			return err
		}
		return account.Record(ctx, tx, reset, map[string]any{"methods": methods})
	})
}

func (a Account) RemoveMethods(ctx context.Context, tx pgx.Tx) (methods []string, err error) {
	err = tx.QueryRow(ctx, `
		SELECT coalesce(array_agg(method ORDER BY method), '{}') FROM (
			SELECT $2::text AS method FROM authenticator_apps WHERE user_id = $1 UNION SELECT $3::text FROM passkeys WHERE user_id = $1
		) held`, a.ID, AuthenticatorApp, Passkey).Scan(&methods)
	if err != nil {
		return nil, fmt.Errorf("read methods: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT reset_two_step($1)`, a.ID); err != nil {
		return nil, fmt.Errorf("reset two-step sign-in: %w", err)
	}
	return methods, nil
}

func (a Account) KeepsAWayIn(ctx context.Context, tx pgx.Tx, passkeyHost, refusal string) error {
	var remains bool
	if err := tx.QueryRow(ctx, `SELECT can_sign_in_without($1, NULL, $2)`, a.ID, passkeyHost).Scan(&remains); err != nil {
		return fmt.Errorf("check for another way to sign in: %w", err)
	}
	if !remains {
		return problem.Conflict("last_sign_in_method", refusal)
	}
	return nil
}

func off(detail string) error {
	return problem.Conflict("two_step_off", detail)
}

func SetupStopped() error {
	return problem.Conflict("setup_stopped", "This set-up took too long and was stopped. Start again.")
}

func InvalidCode() error {
	return problem.New(http.StatusUnauthorized, "invalid_code", "That code did not work, or was used before.")
}
