package identity

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/password"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/twostep"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const (
	recoveryLinkRevoked = "account.recovery_link_revoke"

	recoveryLinkLifetime = 24 * time.Hour
	recoverySelector     = 16

	onlyProviderOpens = `u.password_hash IS NULL AND can_sign_in_without(u.id, NULL, NULL)`
	recoveryLinkWorks = `l.used_at IS NULL AND l.expires_at > now()
		AND EXISTS (SELECT 1 FROM users i WHERE i.id = l.issued_by AND i.instance_admin AND i.disabled_at IS NULL
			AND (i.password_changed_at IS NULL OR i.password_changed_at <= l.created_at))
		AND EXISTS (SELECT 1 FROM users u WHERE u.id = l.user_id AND u.disabled_at IS NULL AND NOT (` + onlyProviderOpens + `))`
	ownerMayReplaceFor = `interval '7 days'`
	passwordFromLink   = `EXISTS (SELECT 1 FROM recovery_links l WHERE l.user_id = users.id AND l.used_at > now() - ` + ownerMayReplaceFor + `)`
)

type RecoveryLink struct {
	Token     string
	ExpiresAt time.Time
}

func recoveryLinkInvalid() error {
	return problem.New(http.StatusNotFound, "recovery_link_invalid", "This recovery link has expired, was replaced or revoked, or was already used.")
}

func (s *Service) CreateRecoveryLink(ctx context.Context, issuer authz.Principal, accountID string) (RecoveryLink, error) {
	link := RecoveryLink{Token: token.New()}
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tenancy.HoldNewAccounts(ctx, tx); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = ANY ($1) ORDER BY id FOR NO KEY UPDATE`, []string{issuer.UserID, accountID}); err != nil {
			return fmt.Errorf("lock accounts: %w", err)
		}
		if err := issuer.StillSignedIn(ctx, tx); err != nil {
			return err
		}
		if err := authz.StillInstanceAdmin(ctx, tx, issuer.UserID); err != nil {
			return err
		}
		account := twostep.Account{ID: accountID}
		var disabled, atProvider bool
		err := tx.QueryRow(ctx, `
			SELECT u.email, u.disabled_at IS NOT NULL, `+onlyProviderOpens+`
			FROM users u WHERE u.id = $1`, accountID).Scan(&account.Email, &disabled, &atProvider)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return problem.NotFound("account")
		case err != nil:
			return fmt.Errorf("read account: %w", err)
		case disabled:
			return problem.Conflict("account_disabled", "This account is disabled, so a recovery link would not open it.")
		case atProvider:
			return problem.Conflict("provider_sign_in", "This person signs in with a provider and has no password. Reset two-step sign-in if they lost the second step.")
		}
		replaced, err := cancelRecoveryLink(ctx, tx, account)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO recovery_links (user_id, selector, token_hash, issued_by, expires_at) VALUES ($1, $2, $3, $4, $5) RETURNING expires_at`,
			accountID, []byte(link.Token[:recoverySelector]), token.Hash(link.Token), issuer.UserID, time.Now().Add(recoveryLinkLifetime)).Scan(&link.ExpiresAt)
		if err != nil {
			return fmt.Errorf("create recovery link: %w", err)
		}
		return account.Record(ctx, tx, "account.recovery_link_create", map[string]any{"replaced": replaced})
	})
	return link, err
}

func (s *Service) RevokeRecoveryLink(ctx context.Context, accountID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.Lock(ctx, tx, accountID)
		if err != nil {
			return err
		}
		outstanding, err := cancelRecoveryLink(ctx, tx, account)
		if err != nil {
			return err
		}
		if !outstanding {
			return problem.NotFound("recovery link")
		}
		return account.Record(ctx, tx, recoveryLinkRevoked, nil)
	})
}

func cancelRecoveryLink(ctx context.Context, tx pgx.Tx, account twostep.Account) (outstanding bool, err error) {
	err = tx.QueryRow(ctx, `DELETE FROM recovery_links WHERE user_id = $1 AND used_at IS NULL RETURNING expires_at > now()`, account.ID).Scan(&outstanding)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("cancel recovery link: %w", err)
	case !outstanding:
		return false, recordExpiredLink(ctx, tx, account)
	}
	return true, nil
}

func recordExpiredLink(ctx context.Context, tx pgx.Tx, account twostep.Account) error {
	return audit.Record(reqctx.With(ctx, reqctx.Info{}), tx, audit.Entry{
		Action: "account.recovery_link_expire", Actor: &audit.Actor{Type: "system", Name: "Parcel"},
		Resource: audit.Resource{Type: "account", ID: &account.ID, Name: account.Email},
	})
}

func ownsPassword(ctx context.Context, tx pgx.Tx, accountID string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM recovery_links WHERE user_id = $1 AND used_at IS NOT NULL`, accountID); err != nil {
		return fmt.Errorf("forget used recovery link: %w", err)
	}
	return nil
}

func (s *Service) expireRecoveryLinks(ctx context.Context) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM recovery_links WHERE used_at < now() - `+ownerMayReplaceFor); err != nil {
			return fmt.Errorf("delete used recovery links: %w", err)
		}
		rows, err := tx.Query(ctx, `
			WITH ended AS (DELETE FROM recovery_links WHERE used_at IS NULL AND expires_at < now() RETURNING user_id)
			SELECT u.id::text, u.email FROM ended JOIN users u ON u.id = ended.user_id`)
		if err != nil {
			return fmt.Errorf("delete expired recovery links: %w", err)
		}
		expired, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (account twostep.Account, err error) {
			return account, row.Scan(&account.ID, &account.Email)
		})
		if err != nil {
			return fmt.Errorf("delete expired recovery links: %w", err)
		}
		for _, account := range expired {
			if err := recordExpiredLink(ctx, tx, account); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) CheckRecoveryLink(ctx context.Context, secret string) (accountID string, err error) {
	if len(secret) < recoverySelector {
		return "", recoveryLinkInvalid()
	}
	var stored []byte
	err = s.pool.QueryRow(ctx, `SELECT l.user_id::text, l.token_hash FROM recovery_links l WHERE l.selector = $1 AND `+recoveryLinkWorks,
		[]byte(secret[:recoverySelector])).Scan(&accountID, &stored)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("find recovery link: %w", err)
	}
	if subtle.ConstantTimeCompare(stored, token.Hash(secret)) != 1 {
		return "", recoveryLinkInvalid()
	}
	return accountID, nil
}

func (s *Service) UseRecoveryLink(ctx context.Context, secret, next string) (user User, err error) {
	if !password.Acceptable(next) {
		return User{}, problem.InvalidField("new_password", passwordRule)
	}
	accountID, err := s.CheckRecoveryLink(ctx, secret)
	if err != nil {
		return User{}, err
	}
	hash, err := s.hasher.Hash(ctx, next)
	if err != nil {
		return User{}, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		account, err := twostep.Lock(ctx, tx, accountID)
		if err != nil {
			return err
		}
		var issuerID, issuerName string
		err = tx.QueryRow(ctx, `UPDATE recovery_links l SET used_at = now() WHERE l.user_id = $1 AND l.token_hash = $2 AND `+recoveryLinkWorks+`
			RETURNING l.issued_by::text, (SELECT i.name FROM users i WHERE i.id = l.issued_by)`, account.ID, token.Hash(secret)).Scan(&issuerID, &issuerName)
		if errors.Is(err, pgx.ErrNoRows) {
			return recoveryLinkInvalid()
		}
		if err != nil {
			return fmt.Errorf("use recovery link: %w", err)
		}
		methods, err := account.RemoveMethods(ctx, tx)
		if err != nil {
			return err
		}
		user, err = oneUser(tx.Query(ctx, `
			UPDATE users SET password_hash = $2, password_changed_at = now(), updated_at = now() WHERE id = $1 RETURNING `+userColumns, account.ID, hash))
		if err != nil {
			return err
		}
		return recordAccount(ctx, tx, twostep.RecoveryLinkUsed, user, map[string]any{"issued_by": issuerID, "issued_by_name": issuerName, "methods": methods})
	})
	return user, err
}
