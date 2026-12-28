package identity

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/providers"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type link struct {
	providerID   string
	providerName string
	subject      string
	email        string
}

func connectedElsewhere() error {
	return problem.Conflict("provider_connected_elsewhere", "That sign-in is connected to another Parcel account.")
}

func alreadyConnected() error {
	return problem.Conflict("provider_already_connected", "This account is already connected to another sign-in at this provider.")
}

func connect(ctx context.Context, tx pgx.Tx, user User, l link) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO user_identities (provider_id, subject, user_id, email, last_used_at) VALUES ($1, $2, $3, $4, now())`,
		l.providerID, l.subject, user.ID, l.email)
	switch constraint, _ := database.UniqueViolation(err); {
	case constraint == "user_identities_pkey":
		return connectedElsewhere()
	case constraint == "user_identities_one_per_provider":
		return alreadyConnected()
	case err != nil:
		return fmt.Errorf("connect provider: %w", err)
	}
	return recordAccount(ctx, tx, "account.provider_connect", user, l.describe())
}

func (l link) describe() map[string]any {
	return map[string]any{"provider_id": l.providerID, "provider": l.providerName, "signed_in_as": l.email}
}

type ProviderConnection struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Enabled       bool        `json:"enabled"`
	Connection    *Connection `json:"connection"`
	CanDisconnect bool        `json:"can_disconnect"`
}

type Connection struct {
	Email       string     `json:"email"`
	ConnectedAt time.Time  `json:"connected_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
}

func (s *Service) Connections(ctx context.Context, userID string) ([]ProviderConnection, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id::text, p.name, p.enabled, i.email, i.created_at, i.last_used_at, i.user_id IS NOT NULL AND can_sign_in_without($1, p.id, $2)
		FROM identity_providers p LEFT JOIN user_identities i ON i.provider_id = p.id AND i.user_id = $1
		WHERE p.enabled OR i.user_id IS NOT NULL ORDER BY p.created_at, p.id`, userID, s.passkeys.Host())
	if err != nil {
		return nil, fmt.Errorf("list connected providers: %w", err)
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ProviderConnection, error) {
		var c ProviderConnection
		var email *string
		var since, used *time.Time
		err := row.Scan(&c.ID, &c.Name, &c.Enabled, &email, &since, &used, &c.CanDisconnect)
		if email != nil && since != nil {
			c.Connection = &Connection{Email: *email, ConnectedAt: *since, LastUsedAt: used}
		}
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("list connected providers: %w", err)
	}
	return found, nil
}

func (s *Service) Disconnect(ctx context.Context, principal authz.Principal, providerID string) error {
	if !validate.UUID(providerID) {
		return providers.NotFound()
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM identity_providers WHERE id = $1 FOR SHARE`, providerID); err != nil {
			return fmt.Errorf("lock identity provider: %w", err)
		}
		user, err := oneUser(tx.Query(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1 FOR NO KEY UPDATE`, principal.UserID))
		if err != nil {
			return err
		}
		if err := principal.StillSignedIn(ctx, tx); err != nil {
			return err
		}
		var removed link
		var alternative bool
		err = tx.QueryRow(ctx, `
			SELECT p.id::text, p.name, i.email, can_sign_in_without(i.user_id, p.id, $3)
			FROM user_identities i JOIN identity_providers p ON p.id = i.provider_id
			WHERE i.user_id = $1 AND i.provider_id = $2`, user.ID, providerID, s.passkeys.Host()).Scan(
			&removed.providerID, &removed.providerName, &removed.email, &alternative)
		if errors.Is(err, pgx.ErrNoRows) {
			return providers.NotFound()
		}
		if err != nil {
			return fmt.Errorf("read connected provider: %w", err)
		}
		if !alternative {
			return providers.OnlyWayIn()
		}
		if _, err := tx.Exec(ctx, `DELETE FROM user_identities WHERE user_id = $1 AND provider_id = $2`, user.ID, providerID); err != nil {
			return fmt.Errorf("disconnect provider: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1 AND provider_id = $2 AND id <> $3`, user.ID, providerID, principal.SessionID); err != nil {
			return fmt.Errorf("end sessions of the provider: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sign_in_attempts WHERE user_id = $1 AND provider_id = $2`, user.ID, providerID); err != nil {
			return fmt.Errorf("end sign-in attempts at the provider: %w", err)
		}
		return recordAccount(ctx, tx, "account.provider_disconnect", user, removed.describe())
	})
}
