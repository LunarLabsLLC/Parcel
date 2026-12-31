package identity

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

func (s *Service) SetInstanceAdmin(ctx context.Context, callerID, accountID string, admin bool) (account Account, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE instance_admin OR id = $1 ORDER BY id FOR NO KEY UPDATE`, accountID); err != nil {
			return fmt.Errorf("lock administrators: %w", err)
		}
		var before, disabled, anotherRemains, callerIsAdmin bool
		err := tx.QueryRow(ctx, `
			SELECT u.instance_admin, u.disabled_at IS NOT NULL,
				EXISTS (SELECT 1 FROM users a WHERE a.instance_admin AND a.disabled_at IS NULL AND a.id <> u.id),
				EXISTS (SELECT 1 FROM users a WHERE a.instance_admin AND a.disabled_at IS NULL AND a.id = $2)
			FROM users u WHERE u.id = $1`, accountID, callerID).Scan(&before, &disabled, &anotherRemains, &callerIsAdmin)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return problem.NotFound("account")
		case err != nil:
			return fmt.Errorf("read administrators: %w", err)
		case !admin && !anotherRemains:
			return problem.Conflict("last_instance_admin", "This instance needs at least one administrator.")
		case !callerIsAdmin:
			return InstanceAdminRequired()
		case disabled:
			return problem.Conflict("account_disabled", "This account is disabled.")
		}
		account, err = oneAccount(tx.Query(ctx, `UPDATE users SET instance_admin = $3, updated_at = now() WHERE id = $2 RETURNING `+accountColumns, s.organizations.PerAccount(), accountID, admin))
		if err != nil || admin == before {
			return err
		}
		action := "account.instance_admin_revoke"
		if admin {
			action = "account.instance_admin_grant"
		}
		return audit.Record(ctx, tx, audit.Entry{Action: action, Resource: audit.Resource{Type: "account", ID: &account.ID, Name: account.Email}})
	})
	return account, err
}

func InstanceAdminRequired() error {
	return problem.Forbidden("instance_admin_required", "Only an administrator of this instance can do this.")
}
