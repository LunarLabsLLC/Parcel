package tenancy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	openInstanceInvitations = `
		FROM instance_invitations i JOIN users a ON a.id = i.invited_by
		WHERE i.expires_at > now()`
	inviterIsAdministrator = ` AND a.instance_admin AND a.disabled_at IS NULL`

	newAccountsLock = 7230418852

	instanceInvitationColumns = `i.id::text, i.email, a.name, i.created_at, i.expires_at`
)

func HoldNewAccounts(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, newAccountsLock); err != nil {
		return fmt.Errorf("lock registration: %w", err)
	}
	return nil
}

type InstanceInvitation struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	InvitedBy string    `json:"invited_by"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Service) ListInstanceInvitations(ctx context.Context, page paging.Page) (paging.List[InstanceInvitation], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[InstanceInvitation]{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+instanceInvitationColumns+openInstanceInvitations+`
			AND ($1::timestamptz IS NULL OR (i.created_at, i.id) < ($1, $2::uuid))
		ORDER BY i.created_at DESC, i.id DESC
		LIMIT $3`, at, id, page.Limit+1)
	if err != nil {
		return paging.List[InstanceInvitation]{}, fmt.Errorf("list instance invitations: %w", err)
	}
	invitations, err := pgx.CollectRows(rows, pgx.RowToStructByPos[InstanceInvitation])
	if err != nil {
		return paging.List[InstanceInvitation]{}, fmt.Errorf("read instance invitations: %w", err)
	}
	return paging.Cut(invitations, page.Limit, func(i InstanceInvitation) paging.TimeCursor {
		return paging.TimeCursor{At: i.CreatedAt, ID: i.ID}
	}), nil
}

func (s *Service) InviteToInstance(ctx context.Context, inviterID, email string) (invitation InstanceInvitation, secret string, err error) {
	var fields validate.Fields
	email = fields.Email("email", email)
	if err := fields.Err(); err != nil {
		return InstanceInvitation{}, "", err
	}
	secret = token.New()
	var accountID string
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := HoldNewAccounts(ctx, tx); err != nil {
			return err
		}
		if err := authz.StillInstanceAdmin(ctx, tx, inviterID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `SELECT id::text FROM users WHERE email = $1`, email).Scan(&accountID)
		if err == nil {
			return audit.Record(ctx, tx, audit.Entry{
				Action: "account.look_up", Resource: audit.Resource{Type: "account", ID: &accountID, Name: email}, Metadata: map[string]any{"found": true},
			})
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("find account: %w", err)
		}
		rows, err := tx.Query(ctx, `
			WITH i AS (
				INSERT INTO instance_invitations (email, token_hash, invited_by, expires_at) VALUES ($1, $2, $3, $4)
				ON CONFLICT (email) DO UPDATE SET
					id = gen_random_uuid(), token_hash = EXCLUDED.token_hash, invited_by = EXCLUDED.invited_by,
					created_at = now(), expires_at = EXCLUDED.expires_at
				RETURNING *
			)
			SELECT `+instanceInvitationColumns+` FROM i JOIN users a ON a.id = i.invited_by`,
			email, token.Hash(secret), inviterID, time.Now().Add(invitationLifetime))
		if err != nil {
			return fmt.Errorf("create instance invitation: %w", err)
		}
		if invitation, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[InstanceInvitation]); err != nil {
			return fmt.Errorf("create instance invitation: %w", err)
		}
		return recordInstanceInvitation(ctx, tx, "instance_invitation.create", invitation.ID, email)
	})
	if err == nil && accountID != "" {
		err = problem.Conflict("account_exists", "An account with this email address already exists.")
	}
	return invitation, secret, err
}

func (s *Service) RevokeInstanceInvitation(ctx context.Context, invitationID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var email string
		err := tx.QueryRow(ctx, `DELETE FROM instance_invitations WHERE id = $1 AND expires_at > now() RETURNING email`, invitationID).Scan(&email)
		if errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound("invitation")
		}
		if err != nil {
			return fmt.Errorf("revoke instance invitation: %w", err)
		}
		return recordInstanceInvitation(ctx, tx, "instance_invitation.revoke", invitationID, email)
	})
}

func recordInstanceInvitation(ctx context.Context, tx pgx.Tx, action, invitationID, email string) error {
	return audit.Record(ctx, tx, audit.Entry{Action: action, Resource: audit.Resource{Type: "instance_invitation", ID: &invitationID, Name: email}})
}

func (s *Service) DeleteExpiredInstanceInvitations(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM instance_invitations WHERE expires_at < now()`); err != nil {
		return fmt.Errorf("delete expired instance invitations: %w", err)
	}
	return nil
}

func findInstanceInvitation(ctx context.Context, db database.Querier, secretHash []byte) (pendingInvitation, error) {
	var p pendingInvitation
	err := db.QueryRow(ctx, `SELECT i.id::text, i.email, i.expires_at`+openInstanceInvitations+inviterIsAdministrator+`
		AND i.token_hash = $1`, secretHash).Scan(&p.id, &p.email, &p.expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, invitationInvalid()
	}
	if err != nil {
		return p, fmt.Errorf("find instance invitation: %w", err)
	}
	return p, nil
}

type InstanceInvitationOrigin struct {
	ID            string `json:"id"`
	InvitedBy     string `json:"invited_by"`
	InvitedByName string `json:"invited_by_name"`
}

func UseInstanceInvitation(ctx context.Context, tx pgx.Tx, secretHash []byte, email string) (*InstanceInvitationOrigin, error) {
	var origin *InstanceInvitationOrigin
	var used InstanceInvitationOrigin
	err := tx.QueryRow(ctx, `SELECT i.id::text, a.id::text, a.name`+openInstanceInvitations+inviterIsAdministrator+`
		AND i.token_hash = $1 AND i.email = $2 FOR UPDATE OF i FOR SHARE OF a`, secretHash, email).Scan(&used.ID, &used.InvitedBy, &used.InvitedByName)
	switch {
	case err == nil:
		origin = &used
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("use instance invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM instance_invitations WHERE email = $1`, email); err != nil {
		return nil, fmt.Errorf("end instance invitation: %w", err)
	}
	return origin, nil
}
