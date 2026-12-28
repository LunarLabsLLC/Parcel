package access

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

type ServiceAccount struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Role        tenancy.RoleRef `json:"role"`
	WorkingKeys int             `json:"working_key_count"`
	WorkingS3   int             `json:"working_s3_key_count"`
	Projects    int             `json:"project_count"`
	LastUsedAt  *time.Time      `json:"last_used_at"`
	DisabledAt  *time.Time      `json:"disabled_at"`
	CreatedAt   time.Time       `json:"created_at"`
}

type ServiceAccountChange struct {
	Name        *string
	Description *string
	RoleID      *string
}

const workingKeys = `%s k WHERE k.service_account_id = %s AND k.revoked_at IS NULL AND k.expires_at > now()`

var selectServiceAccounts = `
	SELECT s.id::text, s.name, s.description, r.id::text, r.key, r.name, (SELECT count(*) FROM ` + fmt.Sprintf(workingKeys, APIKeys, "s.id") + `),
		(SELECT count(*) FROM ` + fmt.Sprintf(workingKeys, S3Keys, "s.id") + `),
		(SELECT count(*) FROM project_access a WHERE a.service_account_id = s.id AND ` + authz.Reached("a.project_id", 2) + `),
		greatest((SELECT max(k.last_used_at) FROM api_keys k WHERE k.service_account_id = s.id), (SELECT max(k.last_used_at) FROM s3_access_keys k WHERE k.service_account_id = s.id)), s.disabled_at, s.created_at
	FROM service_accounts s JOIN roles r ON r.id = s.role_id WHERE s.organization_id = $1 `

func scanServiceAccount(row pgx.CollectableRow) (ServiceAccount, error) {
	var a ServiceAccount
	return a, row.Scan(&a.ID, &a.Name, &a.Description, &a.Role.ID, &a.Role.Key, &a.Role.Name, &a.WorkingKeys, &a.WorkingS3, &a.Projects, &a.LastUsedAt, &a.DisabledAt, &a.CreatedAt)
}

func (s *Service) ListServiceAccounts(ctx context.Context, grant authz.Grant, page paging.Page) (paging.List[ServiceAccount], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[ServiceAccount]{}, err
	}
	rows, err := s.pool.Query(ctx, selectServiceAccounts+`AND ($3::timestamptz IS NULL OR (s.created_at, s.id) > ($3, $4::uuid)) ORDER BY s.created_at, s.id LIMIT $5`,
		grant.OrgID, grant.OnlyProjectsOf(), at, id, page.Limit+1)
	if err != nil {
		return paging.List[ServiceAccount]{}, fmt.Errorf("list service accounts: %w", err)
	}
	accounts, err := pgx.CollectRows(rows, scanServiceAccount)
	if err != nil {
		return paging.List[ServiceAccount]{}, fmt.Errorf("read service accounts: %w", err)
	}
	return paging.Cut(accounts, page.Limit, func(a ServiceAccount) paging.TimeCursor {
		return paging.TimeCursor{At: a.CreatedAt, ID: a.ID}
	}), nil
}

func (s *Service) ServiceAccount(ctx context.Context, grant authz.Grant, accountID string) (ServiceAccount, error) {
	return findServiceAccount(ctx, s.pool, grant, accountID)
}

func findServiceAccount(ctx context.Context, db database.Querier, grant authz.Grant, accountID string) (ServiceAccount, error) {
	rows, err := db.Query(ctx, selectServiceAccounts+`AND s.id = $3`, grant.OrgID, grant.OnlyProjectsOf(), accountID)
	if err != nil {
		return ServiceAccount{}, fmt.Errorf("get service account: %w", err)
	}
	account, err := pgx.CollectExactlyOneRow(rows, scanServiceAccount)
	if errors.Is(err, pgx.ErrNoRows) {
		return ServiceAccount{}, problem.NotFound("service account")
	}
	return account, err
}

func (c ServiceAccountChange) apply(ctx context.Context, tx pgx.Tx, grant authz.Grant, account ServiceAccount) (ServiceAccount, error) {
	var fields validate.Fields
	if c.Name != nil {
		account.Name = fields.Name("name", *c.Name)
	}
	if c.Description != nil {
		account.Description = fields.Description("description", *c.Description)
	}
	if c.RoleID != nil && !validate.UUID(*c.RoleID) {
		fields.Add("role_id", "must be a role ID")
	}
	if err := fields.Err(); err != nil || c.RoleID == nil {
		return account, err
	}
	role, err := tenancy.RoleForGrant(ctx, tx, grant, *c.RoleID)
	if err != nil {
		return account, err
	}
	if role.Key == authz.RoleOwner {
		return account, problem.InvalidField("role_id", "is the Owner role, which is for people")
	}
	account.Role = role.Ref()
	return account, nil
}

func (s *Service) CreateServiceAccount(ctx context.Context, grant authz.Grant, name, description, roleID string) (ServiceAccount, error) {
	var account ServiceAccount
	err := tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		var err error
		account, err = ServiceAccountChange{Name: &name, Description: &description, RoleID: &roleID}.apply(ctx, tx, grant, account)
		if err != nil {
			return err
		}
		if err := requireRoom(ctx, tx, maxServiceAccounts, "service accounts in an organization", `service_accounts WHERE organization_id = $1`, grant.OrgID); err != nil {
			return err
		}
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO service_accounts (organization_id, role_id, name, description) VALUES ($1, $2, $3, $4) RETURNING id::text`,
			grant.OrgID, account.Role.ID, account.Name, account.Description).Scan(&id); err != nil {
			return fmt.Errorf("create service account: %w", err)
		}
		if account, err = findServiceAccount(ctx, tx, grant, id); err != nil {
			return err
		}
		return account.record(ctx, tx, "service_account.create", grant.OrgID, map[string]any{"after": account.terms()})
	})
	return account, nameTaken(err)
}

func (s *Service) UpdateServiceAccount(ctx context.Context, grant authz.Grant, accountID string, change ServiceAccountChange) (ServiceAccount, error) {
	if change == (ServiceAccountChange{}) {
		return ServiceAccount{}, problem.InvalidField("body", "must change at least one field")
	}
	var after ServiceAccount
	err := tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		before, err := ManagedServiceAccount(ctx, tx, grant, accountID)
		if err != nil {
			return err
		}
		if after, err = change.apply(ctx, tx, grant, before); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE service_accounts SET name = $2, description = $3, role_id = $4 WHERE id = $1`,
			after.ID, after.Name, after.Description, after.Role.ID); err != nil {
			return fmt.Errorf("change service account: %w", err)
		}
		return after.record(ctx, tx, "service_account.update", grant.OrgID, map[string]any{"before": before.terms(), "after": after.terms()})
	})
	return after, nameTaken(err)
}

func (s *Service) SetServiceAccountDisabled(ctx context.Context, grant authz.Grant, accountID string, disabled bool) (ServiceAccount, error) {
	var account ServiceAccount
	err := tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		var err error
		action := "service_account.disable"
		if disabled {
			account, err = findServiceAccount(ctx, tx, grant, accountID)
		} else {
			action = "service_account.enable"
			account, err = ManagedServiceAccount(ctx, tx, grant, accountID)
		}
		if err != nil || disabled == (account.DisabledAt != nil) {
			return err
		}
		if err := tx.QueryRow(ctx, `UPDATE service_accounts SET disabled_at = CASE WHEN $2 THEN now() END WHERE id = $1 RETURNING disabled_at`,
			account.ID, disabled).Scan(&account.DisabledAt); err != nil {
			return fmt.Errorf("change service account: %w", err)
		}
		return account.record(ctx, tx, action, grant.OrgID, map[string]any{"working_keys": account.WorkingKeys + account.WorkingS3})
	})
	return account, err
}

func (s *Service) DeleteServiceAccount(ctx context.Context, grant authz.Grant, accountID string) error {
	return tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		account, err := ManagedServiceAccount(ctx, tx, grant, accountID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM service_accounts WHERE id = $1 FOR UPDATE`, account.ID); err != nil {
			return fmt.Errorf("lock service account: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			SELECT 1 FROM buckets WHERE id IN (SELECT bucket_id FROM share_links WHERE service_account_id = $1 OR revoked_by_service_account_id = $1)
			ORDER BY id FOR UPDATE`, account.ID); err != nil {
			return fmt.Errorf("lock buckets of its links: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM service_accounts WHERE id = $1`, account.ID); err != nil {
			return fmt.Errorf("delete service account: %w", err)
		}
		return account.record(ctx, tx, "service_account.delete", grant.OrgID, map[string]any{
			"before": account.terms(), "working_keys": account.WorkingKeys + account.WorkingS3, "projects": account.Projects,
		})
	})
}

func ManagedServiceAccount(ctx context.Context, tx pgx.Tx, grant authz.Grant, accountID string) (ServiceAccount, error) {
	account, err := findServiceAccount(ctx, tx, grant, accountID)
	if err != nil {
		return ServiceAccount{}, err
	}
	if _, err := tenancy.RoleForGrant(ctx, tx, grant, account.Role.ID); err != nil {
		return ServiceAccount{}, err
	}
	return account, grant.RequireAccessOf(ctx, tx, authz.Holder{ServiceAccountID: account.ID})
}

func (a ServiceAccount) terms() map[string]any {
	return map[string]any{"name": a.Name, "description": a.Description, "role": a.Role.Label()}
}

func (a ServiceAccount) record(ctx context.Context, tx pgx.Tx, action, orgID string, metadata map[string]any) error {
	return record(ctx, tx, action, orgID, "service_account", a.ID, a.Name, metadata)
}
