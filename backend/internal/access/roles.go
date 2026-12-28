package access

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

type RoleChange struct {
	ExpectedUpdatedAt *time.Time

	Name        *string
	Description *string
	Permissions *authz.Set
}

func (c RoleChange) apply(role tenancy.Role) (tenancy.Role, error) {
	var fields validate.Fields
	if c.Name != nil {
		role.Name = fields.Name("name", *c.Name)
		if authz.IsBuiltInRoleName(role.Name) {
			fields.Add("name", "is the name of a built-in role")
		}
	}
	if c.Description != nil {
		role.Description = fields.Description("description", *c.Description)
	}
	if c.Permissions != nil {
		for _, p := range *c.Permissions {
			switch {
			case !authz.All.Has(p):
				fields.Add("permissions", fmt.Sprintf("has %q, which does not exist", p))
			case authz.OwnerOnly.Has(p):
				fields.Add("permissions", fmt.Sprintf("has %q, which only the Owner role can have", p))
			}
		}
		if !c.Permissions.Has(authz.OrgRead) {
			fields.Add("permissions", fmt.Sprintf("must have %q", authz.OrgRead))
		}
		role.Permissions = authz.All.Intersect(*c.Permissions)
	}
	return role, fields.Err()
}

func (s *Service) CreateRole(ctx context.Context, grant authz.Grant, name, description string, permissions authz.Set) (tenancy.Role, error) {
	role, err := RoleChange{Name: &name, Description: &description, Permissions: &permissions}.apply(tenancy.Role{})
	if err != nil {
		return tenancy.Role{}, err
	}
	err = tenancy.Administer(ctx, s.pool, grant, authz.RoleManage, func(tx pgx.Tx, grant authz.Grant) error {
		if err := tenancy.MayManage(grant, role); err != nil {
			return err
		}
		if err := requireRoom(ctx, tx, maxRoles, "custom roles in an organization", `roles WHERE organization_id = $1`, grant.OrgID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO roles (id, organization_id, key, name, description, permissions)
			SELECT id, $1, 'custom-' || id, $2, $3, $4 FROM gen_random_uuid() id RETURNING id::text`,
			grant.OrgID, role.Name, role.Description, role.Permissions).Scan(&id); err != nil {
			return fmt.Errorf("create role: %w", err)
		}
		if role, err = tenancy.FindRole(ctx, tx, grant, id); err != nil {
			return err
		}
		return record(ctx, tx, "role.create", grant.OrgID, "role", role.ID, role.Name, map[string]any{"after": roleTerms(role)})
	})
	return role, nameTaken(err)
}

func (s *Service) UpdateRole(ctx context.Context, grant authz.Grant, roleID string, change RoleChange) (tenancy.Role, error) {
	var fields validate.Fields
	if change == (RoleChange{ExpectedUpdatedAt: change.ExpectedUpdatedAt}) {
		fields.Add("body", "must change at least one field")
	}
	if change.ExpectedUpdatedAt == nil {
		fields.Add("expected_updated_at", "must be the updated_at of the role you change")
	}
	if err := fields.Err(); err != nil {
		return tenancy.Role{}, err
	}
	var after tenancy.Role
	err := tenancy.Administer(ctx, s.pool, grant, authz.RoleManage, func(tx pgx.Tx, grant authz.Grant) error {
		before, err := managedRole(ctx, tx, grant, roleID)
		if err != nil {
			return err
		}
		if !before.UpdatedAt.Equal(*change.ExpectedUpdatedAt) {
			conflict := problem.Conflict("role_changed", "This role changed after you loaded it, so nothing was saved. Read it again, then decide.")
			conflict.Current.Role = before
			return conflict
		}
		if after, err = change.apply(before); err != nil {
			return err
		}
		if err := tenancy.MayManage(grant, after); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			UPDATE roles SET name = $2, description = $3, permissions = $4, updated_at = clock_timestamp() WHERE id = $1 RETURNING updated_at`,
			after.ID, after.Name, after.Description, after.Permissions).Scan(&after.UpdatedAt); err != nil {
			return fmt.Errorf("change role: %w", err)
		}
		return record(ctx, tx, "role.update", grant.OrgID, "role", after.ID, after.Name, map[string]any{"before": roleTerms(before), "after": roleTerms(after)})
	})
	return after, nameTaken(err)
}

func (s *Service) DeleteRole(ctx context.Context, grant authz.Grant, roleID string) error {
	return tenancy.Administer(ctx, s.pool, grant, authz.RoleManage, func(tx pgx.Tx, grant authz.Grant) error {
		role, err := managedRole(ctx, tx, grant, roleID)
		if err != nil {
			return err
		}
		inUse := problem.Conflict("role_in_use", "Members, invitations, service accounts or project access still use this role. Give them another one first.")
		if role.Assigned > 0 {
			return inUse
		}
		if _, err := tx.Exec(ctx, `DELETE FROM roles WHERE id = $1`, role.ID); err != nil {
			if _, used := database.ForeignKeyViolation(err); used {
				return inUse
			}
			return fmt.Errorf("delete role: %w", err)
		}
		return record(ctx, tx, "role.delete", grant.OrgID, "role", role.ID, role.Name, map[string]any{"before": roleTerms(role)})
	})
}

func managedRole(ctx context.Context, tx pgx.Tx, grant authz.Grant, roleID string) (tenancy.Role, error) {
	role, err := tenancy.FindRole(ctx, tx, grant, roleID)
	if err != nil {
		return tenancy.Role{}, err
	}
	if role.BuiltIn {
		return tenancy.Role{}, problem.Conflict("built_in_role", "The built-in roles cannot be changed.")
	}
	if grant.ServiceAccountID != "" {
		var own bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM service_accounts WHERE id = $1 AND role_id = $2)
				OR EXISTS (SELECT 1 FROM project_access WHERE service_account_id = $1 AND role_id = $2)`, grant.ServiceAccountID, role.ID).Scan(&own); err != nil {
			return tenancy.Role{}, fmt.Errorf("check own role: %w", err)
		}
		if own {
			return tenancy.Role{}, ownAccess()
		}
	}
	return role, tenancy.MayManage(grant, role)
}

func roleTerms(role tenancy.Role) map[string]any {
	return map[string]any{"name": role.Name, "description": role.Description, "permissions": role.Permissions}
}

func nameTaken(err error) error {
	switch constraint, _ := database.UniqueViolation(err); constraint {
	case "roles_custom_name_key", "teams_name_key", "service_accounts_name_key":
		return problem.Conflict("name_taken", "This name is already in use in the organization.")
	}
	return err
}
