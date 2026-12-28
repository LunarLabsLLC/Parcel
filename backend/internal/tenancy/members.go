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
)

type Role struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Name        string    `json:"name"`
	BuiltIn     bool      `json:"built_in"`
	Permissions authz.Set `json:"permissions"`
}

type Member struct {
	UserID   string    `json:"user_id"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Role     RoleRef   `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
	TwoStep  *string   `json:"two_step"`
}

const twoStepOn = "on"

func (s *Service) ListRoles(ctx context.Context, orgID string) (paging.List[Role], error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id::text, key, name, organization_id IS NULL, permissions
		FROM roles WHERE organization_id IS NULL OR organization_id = $1
		ORDER BY position, name`, orgID)
	if err != nil {
		return paging.List[Role]{}, fmt.Errorf("list roles: %w", err)
	}
	roles, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Role])
	return paging.Whole(roles), err
}

func roleForGrant(ctx context.Context, db database.Querier, grant authz.Grant, roleID string) (Role, error) {
	rows, err := db.Query(ctx, `
		SELECT id::text, key, name, organization_id IS NULL, permissions
		FROM roles WHERE id = $1 AND (organization_id IS NULL OR organization_id = $2)`, roleID, grant.OrgID)
	if err != nil {
		return Role{}, fmt.Errorf("get role: %w", err)
	}
	role, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[Role])
	if errors.Is(err, pgx.ErrNoRows) {
		return Role{}, problem.InvalidField("role_id", "is not a role in this organization")
	}
	if err != nil {
		return Role{}, fmt.Errorf("get role: %w", err)
	}
	return role, mayManage(grant, role)
}

func mayManage(grant authz.Grant, role Role) error {
	if !grant.Permissions.Covers(role.Permissions) {
		return problem.Forbidden("role_exceeds_your_own", fmt.Sprintf("The %s role has permissions you do not have.", role.Name))
	}
	return nil
}

const memberColumns = `u.id::text, u.email, u.name, r.id::text, r.key, r.name, m.created_at,
	CASE WHEN uses_two_step(u.id) THEN 'on' WHEN o.two_step_required_at IS NOT NULL THEN 'shut_out' ELSE 'off' END`

const memberSource = ` FROM memberships m JOIN users u ON u.id = m.user_id JOIN roles r ON r.id = m.role_id JOIN organizations o ON o.id = m.organization_id `

func scanMember(row pgx.CollectableRow) (Member, error) {
	var m Member
	return m, row.Scan(&m.UserID, &m.Email, &m.Name, &m.Role.ID, &m.Role.Key, &m.Role.Name, &m.JoinedAt, &m.TwoStep)
}

func (s *Service) ListMembers(ctx context.Context, grant authz.Grant, withoutTwoStep bool, page paging.Page) (paging.List[Member], error) {
	refusal := grant.Require(authz.MemberManage)
	if withoutTwoStep && refusal != nil {
		return paging.List[Member]{}, refusal
	}
	at, id, err := page.After()
	if err != nil {
		return paging.List[Member]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+memberColumns+memberSource+`
		WHERE m.organization_id = $1 AND ($2::timestamptz IS NULL OR (m.created_at, m.user_id) > ($2, $3::uuid))
			AND (NOT $5 OR NOT uses_two_step(m.user_id))
		ORDER BY m.created_at, m.user_id
		LIMIT $4`, grant.OrgID, at, id, page.Limit+1, withoutTwoStep)
	if err != nil {
		return paging.List[Member]{}, fmt.Errorf("list members: %w", err)
	}
	members, err := pgx.CollectRows(rows, scanMember)
	if err != nil {
		return paging.List[Member]{}, fmt.Errorf("read members: %w", err)
	}
	if refusal != nil {
		for i := range members {
			members[i].TwoStep = nil
		}
	}
	return paging.Cut(members, page.Limit, func(m Member) paging.TimeCursor {
		return paging.TimeCursor{At: m.JoinedAt, ID: m.UserID}
	}), nil
}

func (s *Service) SetMemberRole(ctx context.Context, grant authz.Grant, userID, roleID string) (Member, error) {
	var member Member
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		before, err := lockManagedMember(ctx, tx, grant, userID)
		if err != nil {
			return err
		}
		role, err := roleForGrant(ctx, tx, grant, roleID)
		if err != nil {
			return err
		}
		if before.Role.Key == authz.RoleOwner && role.Key != authz.RoleOwner {
			if err := requireAnotherOwner(ctx, tx, grant.OrgID, userID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE memberships SET role_id = $3 WHERE organization_id = $1 AND user_id = $2`,
			grant.OrgID, userID, role.ID); err != nil {
			return fmt.Errorf("change role: %w", err)
		}
		member = before
		member.Role = RoleRef{ID: role.ID, Key: role.Key, Name: role.Name}
		return recordMember(ctx, tx, "member.update", grant.OrgID, member, map[string]any{"from": before.Role.Key, "to": role.Key})
	})
	return member, err
}

func (s *Service) RemoveMember(ctx context.Context, grant authz.Grant, userID string, leaving bool) error {
	if leaving {
		grant.Permissions = authz.All
	} else if err := grant.Require(authz.MemberManage); err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		member, err := lockManagedMember(ctx, tx, grant, userID)
		if err != nil {
			return err
		}
		if member.Role.Key == authz.RoleOwner {
			if err := requireAnotherOwner(ctx, tx, grant.OrgID, userID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE api_keys SET revoked_at = now() WHERE organization_id = $1 AND created_by = $2 AND revoked_at IS NULL`,
			grant.OrgID, userID); err != nil {
			return fmt.Errorf("revoke member keys: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM memberships WHERE organization_id = $1 AND user_id = $2`, grant.OrgID, userID); err != nil {
			return fmt.Errorf("remove member: %w", err)
		}
		return recordMember(ctx, tx, "member.remove", grant.OrgID, member, nil)
	})
}

func lockManagedMember(ctx context.Context, tx pgx.Tx, grant authz.Grant, userID string) (Member, error) {
	if err := lockOrg(ctx, tx, grant.OrgID); err != nil {
		return Member{}, err
	}
	rows, err := tx.Query(ctx, `SELECT `+memberColumns+memberSource+`WHERE m.organization_id = $1 AND m.user_id = $2`, grant.OrgID, userID)
	if err != nil {
		return Member{}, fmt.Errorf("get member: %w", err)
	}
	member, err := pgx.CollectExactlyOneRow(rows, scanMember)
	if errors.Is(err, pgx.ErrNoRows) {
		return Member{}, problem.NotFound("member")
	}
	if err != nil {
		return Member{}, fmt.Errorf("get member: %w", err)
	}
	_, err = roleForGrant(ctx, tx, grant, member.Role.ID)
	return member, err
}

func requireAnotherOwner(ctx context.Context, tx pgx.Tx, orgID, exceptUserID string) error {
	var others bool
	err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM memberships m JOIN roles r ON r.id = m.role_id
			WHERE m.organization_id = $1 AND m.user_id <> $2 AND r.organization_id IS NULL AND r.key = $3
		)`, orgID, exceptUserID, authz.RoleOwner).Scan(&others)
	if err != nil {
		return fmt.Errorf("count owners: %w", err)
	}
	if !others {
		return problem.Conflict("last_owner", "An organization needs at least one owner.")
	}
	return nil
}

func recordMember(ctx context.Context, tx pgx.Tx, action, orgID string, member Member, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{
		Action:   action,
		OrgID:    orgID,
		Resource: audit.Resource{Type: "member", ID: &member.UserID, Name: member.Email},
		Metadata: metadata,
	})
}
