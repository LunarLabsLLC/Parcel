package twostep

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
)

const (
	period          = 30 * time.Second
	setupLifetime   = 10 * time.Minute
	pictureSize     = 400
	freeFailures    = 5
	firstWait       = 30 * time.Second
	longestWait     = 24 * time.Hour
	mostDoublings   = 12
	secondsInPeriod = int64(period / time.Second)
)

var SealedKeys = sealing.Column{Table: "authenticator_apps", Owner: "user_id", Sealed: "sealed_secret"}

type Setup struct {
	Key       string    `json:"key"`
	URI       string    `json:"uri"`
	Picture   string    `json:"qr_code"`
	Account   string    `json:"account"`
	Issuer    string    `json:"issuer"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Store) StartApp(ctx context.Context, principal authz.Principal) (Setup, error) {
	var email string
	if err := s.pool.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, principal.UserID).Scan(&email); err != nil {
		return Setup{}, fmt.Errorf("read account: %w", err)
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: s.issuer, AccountName: email})
	if err != nil {
		return Setup{}, fmt.Errorf("create authenticator key: %w", err)
	}
	drawn, err := key.Image(pictureSize, pictureSize)
	if err != nil {
		return Setup{}, fmt.Errorf("draw authenticator key: %w", err)
	}
	var picture bytes.Buffer
	if err := png.Encode(&picture, drawn); err != nil {
		return Setup{}, fmt.Errorf("draw authenticator key: %w", err)
	}
	setup := Setup{
		Key: key.Secret(), URI: key.URL(), Account: email, Issuer: s.issuer, ExpiresAt: time.Now().Add(setupLifetime),
		Picture: "data:image/png;base64," + base64.StdEncoding.EncodeToString(picture.Bytes()),
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO sign_in_method_setups (session_id, method, sealed_secret, expires_at) VALUES ($1, $2, $3, $4)
		ON CONFLICT (session_id, method) DO UPDATE SET sealed_secret = EXCLUDED.sealed_secret, expires_at = EXCLUDED.expires_at`,
		principal.SessionID, AuthenticatorApp, s.vault.Seal(principal.UserID, setup.Key), setup.ExpiresAt)
	if _, ended := database.ForeignKeyViolation(err); ended {
		return Setup{}, authz.Unauthenticated()
	}
	if err != nil {
		return Setup{}, fmt.Errorf("keep authenticator set-up: %w", err)
	}
	return setup, nil
}

func (s *Store) ConfirmApp(ctx context.Context, principal authz.Principal, code string) (added Added, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		var sealed []byte
		err = tx.QueryRow(ctx, `SELECT sealed_secret FROM sign_in_method_setups WHERE session_id = $1 AND method = $2 AND expires_at > now()`,
			principal.SessionID, AuthenticatorApp).Scan(&sealed)
		if errors.Is(err, pgx.ErrNoRows) {
			return SetupStopped()
		}
		if err != nil {
			return fmt.Errorf("read authenticator set-up: %w", err)
		}
		key, err := s.vault.Open(account.ID, sealed)
		if err != nil {
			return fmt.Errorf("open authenticator set-up: %w", err)
		}
		step, right := match(key, code, 0, time.Now())
		if !right {
			return problem.InvalidField("code", "did not work")
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sign_in_method_setups WHERE session_id = $1 AND method = $2`, principal.SessionID, AuthenticatorApp); err != nil {
			return fmt.Errorf("end authenticator set-up: %w", err)
		}
		replaced, err := account.removeApp(ctx, tx)
		if err != nil {
			return err
		}
		var id string
		err = tx.QueryRow(ctx, `INSERT INTO authenticator_apps (user_id, sealed_secret, last_step) VALUES ($1, $2, $3) RETURNING id::text`,
			account.ID, s.vault.Seal(account.ID, key), step).Scan(&id)
		if err != nil {
			return fmt.Errorf("save authenticator app: %w", err)
		}
		if added, err = account.MethodAdded(ctx, tx, principal, AuthenticatorApp, id); err != nil {
			return err
		}
		if replaced != nil {
			if _, err := tx.Exec(ctx, `UPDATE sessions SET second_step_method_id = $3 WHERE id = $1 AND second_step_method_id = $2`, principal.SessionID, *replaced, id); err != nil {
				return fmt.Errorf("mark session: %w", err)
			}
			if added.EndedSessions, err = account.endSessionsOf(ctx, tx, principal, *replaced); err != nil {
				return err
			}
		}
		return account.Record(ctx, tx, "account.authenticator_app_add", nil)
	})
	return added, err
}

func (s *Store) RemoveApp(ctx context.Context, principal authz.Principal) (removed Removed, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := LockOwn(ctx, tx, principal)
		if err != nil {
			return err
		}
		appID, err := account.removeApp(ctx, tx)
		if err != nil {
			return err
		}
		if appID == nil {
			return problem.NotFound("authenticator app")
		}
		if removed, err = account.MethodRemoved(ctx, tx, principal, *appID); err != nil {
			return err
		}
		return account.Record(ctx, tx, "account.authenticator_app_remove", nil)
	})
	return removed, err
}

func (a Account) removeApp(ctx context.Context, tx pgx.Tx) (removed *string, err error) {
	err = tx.QueryRow(ctx, `DELETE FROM authenticator_apps WHERE user_id = $1 RETURNING id::text`, a.ID).Scan(&removed)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("remove authenticator app: %w", err)
	}
	return removed, nil
}

type TooManyCodes struct {
	Wait time.Duration
}

func (t TooManyCodes) Error() string {
	return "too many wrong codes in a row"
}

func (s *Store) Check(ctx context.Context, userID, method, code string) (methodID *string, err error) {
	if method == RecoveryCode {
		return nil, s.useRecoveryCode(ctx, userID, code)
	}
	var refusal error
	var wrong int
	var until *time.Time
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var sealed []byte
		var last int64
		var failures int
		var blocked *time.Time
		account := Account{ID: userID}
		err := tx.QueryRow(ctx, `
			SELECT a.id::text, a.sealed_secret, a.last_step, a.failures, a.blocked_until, u.email
			FROM authenticator_apps a JOIN users u ON u.id = a.user_id WHERE a.user_id = $1 FOR UPDATE OF a`, userID).
			Scan(&methodID, &sealed, &last, &failures, &blocked, &account.Email)
		if errors.Is(err, pgx.ErrNoRows) {
			refusal = InvalidCode()
			return nil
		}
		if err != nil {
			return fmt.Errorf("read authenticator app: %w", err)
		}
		now := time.Now()
		if blocked != nil && now.Before(*blocked) {
			refusal = TooManyCodes{Wait: blocked.Sub(now)}
			return nil
		}
		key, err := s.vault.Open(userID, sealed)
		if err != nil {
			return fmt.Errorf("open authenticator key: %w", err)
		}
		step, right := match(key, code, last, now)
		if !right {
			refusal, wrong = InvalidCode(), failures+1
			until = blockedAfter(wrong, now)
			_, err = tx.Exec(ctx, `UPDATE authenticator_apps SET failures = $2, blocked_until = $3 WHERE user_id = $1`, userID, wrong, until)
		} else {
			_, err = tx.Exec(ctx, `
				UPDATE authenticator_apps SET last_step = $2, last_used_at = $3, failures = 0, blocked_until = NULL WHERE user_id = $1`, userID, step, now)
		}
		if err != nil {
			return fmt.Errorf("record authenticator code: %w", err)
		}
		if until != nil {
			return account.Record(ctx, tx, waited, map[string]any{"wrong_codes": wrong})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if until != nil {
		s.log.WarnContext(ctx, "an account has to wait after wrong codes", "request_id", reqctx.From(ctx).RequestID, "user_id", userID, "wrong_codes", wrong)
	}
	return methodID, refusal
}

func blockedAfter(failures int, now time.Time) *time.Time {
	if failures < freeFailures {
		return nil
	}
	until := now.Add(min(firstWait<<min(failures-freeFailures, mostDoublings), longestWait))
	return &until
}

func match(key, code string, after int64, now time.Time) (step int64, right bool) {
	code = strings.NewReplacer(" ", "", "-", "").Replace(code)
	for _, shift := range []time.Duration{0, -period, period} {
		at := now.Add(shift)
		if step := at.Unix() / secondsInPeriod; step > after {
			if valid, err := totp.ValidateCustom(code, key, at, totp.ValidateOpts{Period: uint(secondsInPeriod), Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1}); err == nil && valid {
				return step, true
			}
		}
	}
	return 0, false
}
