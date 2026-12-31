package tenancy

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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

const invitationLifetime = 7 * 24 * time.Hour

type Invitation struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Role      RoleRef   `json:"role"`
	InvitedBy string    `json:"invited_by"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type InvitationPreview struct {
	OrganizationName *string   `json:"organization_name"`
	Email            string    `json:"email"`
	RoleName         *string   `json:"role_name"`
	AccountExists    bool      `json:"account_exists"`
	RequiresTwoStep  bool      `json:"requires_two_step"`
	ExpiresAt        time.Time `json:"expires_at"`
}

const invitationColumns = `i.id::text, i.email, r.id::text, r.key, r.name, u.name, i.created_at, i.expires_at`

func scanInvitation(row pgx.CollectableRow) (Invitation, error) {
	var i Invitation
	return i, row.Scan(&i.ID, &i.Email, &i.Role.ID, &i.Role.Key, &i.Role.Name, &i.InvitedBy, &i.CreatedAt, &i.ExpiresAt)
}

func (s *Service) ListInvitations(ctx context.Context, orgID string, page paging.Page) (paging.List[Invitation], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Invitation]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+invitationColumns+`
		FROM invitations i JOIN roles r ON r.id = i.role_id JOIN users u ON u.id = i.invited_by
		WHERE i.organization_id = $1 AND i.expires_at > now()
			AND ($2::timestamptz IS NULL OR (i.created_at, i.id) < ($2, $3::uuid))
		ORDER BY i.created_at DESC, i.id DESC
		LIMIT $4`, orgID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[Invitation]{}, fmt.Errorf("list invitations: %w", err)
	}
	invitations, err := pgx.CollectRows(rows, scanInvitation)
	if err != nil {
		return paging.List[Invitation]{}, fmt.Errorf("read invitations: %w", err)
	}
	return paging.Cut(invitations, page.Limit, func(i Invitation) paging.TimeCursor {
		return paging.TimeCursor{At: i.CreatedAt, ID: i.ID}
	}), nil
}

func (s *Service) Invite(ctx context.Context, grant authz.Grant, inviterID, email, roleID string) (Invitation, string, error) {
	var fields validate.Fields
	email = fields.Email("email", email)
	if !validate.UUID(roleID) {
		fields.Add("role_id", "must be a role ID")
	}
	if err := fields.Err(); err != nil {
		return Invitation{}, "", err
	}
	secret := token.New()
	var invitation Invitation
	err := Administer(ctx, s.pool, grant, authz.MemberManage, func(tx pgx.Tx, grant authz.Grant) error {
		org, err := getOrg(ctx, tx, grant.OrgID)
		if err != nil {
			return err
		}
		if org.Kind == KindPersonal {
			return problem.Conflict("personal_workspace", "A personal workspace cannot be shared. Create an organization instead.")
		}
		role, err := RoleForGrant(ctx, tx, grant, roleID)
		if err != nil {
			return err
		}
		var member bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM memberships m JOIN users u ON u.id = m.user_id WHERE m.organization_id = $1 AND u.email = $2)`,
			grant.OrgID, email).Scan(&member); err != nil {
			return fmt.Errorf("check membership: %w", err)
		}
		if member {
			return AlreadyMember()
		}
		rows, err := tx.Query(ctx, `
			WITH i AS (
				INSERT INTO invitations (organization_id, email, role_id, token_hash, invited_by, expires_at)
				VALUES ($1, $2, $3, $4, $5, $6)
				ON CONFLICT (organization_id, email) DO UPDATE SET
					id = gen_random_uuid(), role_id = EXCLUDED.role_id, token_hash = EXCLUDED.token_hash,
					invited_by = EXCLUDED.invited_by, created_at = now(), expires_at = EXCLUDED.expires_at
				RETURNING *
			)
			SELECT `+invitationColumns+` FROM i JOIN roles r ON r.id = i.role_id JOIN users u ON u.id = i.invited_by`,
			grant.OrgID, email, role.ID, token.Hash(secret), inviterID, time.Now().Add(invitationLifetime))
		if err != nil {
			return fmt.Errorf("create invitation: %w", err)
		}
		if invitation, err = pgx.CollectExactlyOneRow(rows, scanInvitation); err != nil {
			return fmt.Errorf("create invitation: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action:   "invitation.create",
			OrgID:    grant.OrgID,
			Resource: audit.Resource{Type: "invitation", ID: &invitation.ID, Name: email},
			Metadata: map[string]any{"role": role.Ref().Label()},
		})
	})
	return invitation, secret, err
}

func (s *Service) RevokeInvitation(ctx context.Context, orgID, invitationID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var email string
		err := tx.QueryRow(ctx, `DELETE FROM invitations WHERE organization_id = $1 AND id = $2 RETURNING email`, orgID, invitationID).Scan(&email)
		if errors.Is(err, pgx.ErrNoRows) {
			return problem.NotFound("invitation")
		}
		if err != nil {
			return fmt.Errorf("revoke invitation: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			Action:   "invitation.revoke",
			OrgID:    orgID,
			Resource: audit.Resource{Type: "invitation", ID: &invitationID, Name: email},
		})
	})
}

type pendingInvitation struct {
	id, orgID, orgName, email, roleID, roleKey, roleName string
	requiresTwoStep                                      bool
	expiresAt                                            time.Time
}

func findInvitation(ctx context.Context, db database.Querier, secretHash []byte) (pendingInvitation, error) {
	var p pendingInvitation
	err := db.QueryRow(ctx, `
		SELECT i.id::text, o.id::text, o.name, i.email, r.id::text, r.key, r.name, o.two_step_required_at IS NOT NULL, i.expires_at
		FROM invitations i
		JOIN organizations o ON o.id = i.organization_id
		JOIN roles r ON r.id = i.role_id
		JOIN memberships m ON m.organization_id = i.organization_id AND m.user_id = i.invited_by
		JOIN roles inviter ON inviter.id = m.role_id
		WHERE i.token_hash = $1 AND i.expires_at > now()
			AND $2 = ANY (inviter.permissions) AND inviter.permissions @> r.permissions`,
		secretHash, authz.MemberManage,
	).Scan(&p.id, &p.orgID, &p.orgName, &p.email, &p.roleID, &p.roleKey, &p.roleName, &p.requiresTwoStep, &p.expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return findInstanceInvitation(ctx, db, secretHash)
	}
	if err != nil {
		return p, fmt.Errorf("find invitation: %w", err)
	}
	return p, nil
}

func invitationInvalid() error {
	return problem.New(http.StatusNotFound, "invitation_invalid", "This invitation has expired, was revoked, or was already used.")
}

func (s *Service) PreviewInvitation(ctx context.Context, secretHash []byte) (InvitationPreview, error) {
	p, err := findInvitation(ctx, s.pool, secretHash)
	if err != nil {
		return InvitationPreview{}, err
	}
	preview := InvitationPreview{Email: p.email, RequiresTwoStep: p.requiresTwoStep, ExpiresAt: p.expiresAt}
	if p.orgID != "" {
		preview.OrganizationName, preview.RoleName = &p.orgName, &p.roleName
	}
	err = s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, p.email).Scan(&preview.AccountExists)
	return preview, err
}

func (s *Service) AcceptInvitation(ctx context.Context, secretHash []byte, userID, email string) (Organization, error) {
	var org Organization
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		org, err = AcceptInvitation(ctx, tx, secretHash, userID, email)
		return err
	})
	return org, err
}

func AcceptInvitation(ctx context.Context, tx pgx.Tx, secretHash []byte, userID, email string) (Organization, error) {
	p, err := findInvitation(ctx, tx, secretHash)
	if err != nil {
		return Organization{}, err
	}
	if p.email != email {
		return Organization{}, problem.Forbidden("invitation_for_another_email", "This invitation was sent to a different email address.")
	}
	if p.orgID == "" {
		return Organization{}, invitationInvalid()
	}
	if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR KEY SHARE`, p.orgID); err != nil {
		return Organization{}, fmt.Errorf("lock organization: %w", err)
	}
	if p, err = findInvitation(ctx, tx, secretHash); err != nil {
		return Organization{}, err
	}
	used, err := tx.Exec(ctx, `DELETE FROM invitations WHERE id = $1`, p.id)
	if err != nil {
		return Organization{}, fmt.Errorf("use invitation: %w", err)
	}
	if used.RowsAffected() == 0 {
		return Organization{}, problem.New(http.StatusNotFound, "invitation_invalid", "This invitation was already used.")
	}
	added, err := tx.Exec(ctx, `
		INSERT INTO memberships (organization_id, user_id, role_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, p.orgID, userID, p.roleID)
	if err != nil {
		return Organization{}, fmt.Errorf("join organization: %w", err)
	}
	if added.RowsAffected() == 0 {
		return Organization{}, AlreadyMember()
	}
	if err := audit.Record(ctx, tx, audit.Entry{
		Action:   "member.join",
		OrgID:    p.orgID,
		Actor:    &audit.Actor{Type: "user", ID: &userID, Name: email},
		Resource: audit.Resource{Type: "member", ID: &userID, Name: email},
		Metadata: map[string]any{"role": RoleRef{Key: p.roleKey, Name: p.roleName}.Label()},
	}); err != nil {
		return Organization{}, err
	}
	return getOrg(ctx, tx, p.orgID)
}

func AlreadyMember() error {
	return problem.Conflict("already_member", "This person is already a member.")
}
