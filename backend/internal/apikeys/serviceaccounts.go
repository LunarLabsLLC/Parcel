package apikeys

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const longestServiceKey = 366 * 24 * time.Hour

func checkEnd(expiresAt *time.Time) error {
	if expiresAt == nil || !expiresAt.After(time.Now()) || time.Until(*expiresAt) > longestServiceKey {
		return problem.InvalidField("expires_at", "must be in the future and at most 366 days ahead, because a key of a service account always ends")
	}
	return nil
}

func (s *Service) ListOf(ctx context.Context, orgID, accountID string, page paging.Page) (paging.List[Key], error) {
	if _, err := access.New(s.pool).ServiceAccount(ctx, orgID, accountID); err != nil {
		return paging.List[Key]{}, err
	}
	return s.List(ctx, orgID, accountID, page)
}

func (s *Service) CreateFor(ctx context.Context, grant authz.Grant, accountID string, in NewKey) (Key, string, error) {
	if err := checkEnd(in.ExpiresAt); err != nil {
		return Key{}, "", err
	}
	var key Key
	var full string
	err := tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		account, err := access.ManagedServiceAccount(ctx, tx, grant, accountID)
		if err != nil {
			return err
		}
		limited, err := in.place(ctx, tx, grant)
		if err != nil {
			return err
		}
		if err := checkNew(limited, &in, authz.ServiceAccountScopes); err != nil {
			return err
		}
		if err := access.RequireRoomForKey(ctx, tx, account.ID); err != nil {
			return err
		}
		if key, full, err = insert(ctx, tx, grant.OrgID, owner{serviceAccountID: account.ID}, in); err != nil {
			return err
		}
		return recordFor(ctx, tx, "api_key.create", grant.OrgID, account, key, key.terms())
	})
	return key, full, err
}

func (s *Service) RotateFor(ctx context.Context, grant authz.Grant, accountID, keyID string, grace time.Duration, expiresAt *time.Time) (Key, string, error) {
	if err := checkGrace(grace); err != nil {
		return Key{}, "", err
	}
	if err := checkEnd(expiresAt); err != nil {
		return Key{}, "", err
	}
	var key Key
	var full string
	err := tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		account, err := access.ManagedServiceAccount(ctx, tx, grant, accountID)
		if err != nil {
			return err
		}
		current, err := lockKey(ctx, tx, grant.OrgID, account.ID, keyID)
		if err != nil {
			return err
		}
		limited := grant
		if current.ProjectID != nil {
			if limited, err = grant.In(ctx, tx, *current.ProjectID); err != nil {
				return err
			}
		}
		if !limited.Permissions.Covers(current.Scopes) {
			return problem.Forbidden("scopes_exceed_your_own", "This key has scopes that you do not have yourself. Make a new key.")
		}
		if current.ExpiresAt.Before(time.Now()) {
			if err := access.RequireRoomForKey(ctx, tx, account.ID); err != nil {
				return err
			}
		}
		if key, full, err = rotate(ctx, tx, current, grace, expiresAt); err != nil {
			return err
		}
		return recordFor(ctx, tx, "api_key.rotate", grant.OrgID, account, key, map[string]any{
			"grace_period_seconds": int(grace.Seconds()), "expires_at": key.ExpiresAt,
		})
	})
	return key, full, err
}

func (s *Service) RevokeFor(ctx context.Context, grant authz.Grant, accountID, keyID string) error {
	account, err := access.New(s.pool).ServiceAccount(ctx, grant.OrgID, accountID)
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		key, err := lockKey(ctx, tx, grant.OrgID, account.ID, keyID)
		if err != nil {
			return err
		}
		return revoke(ctx, tx, grant.OrgID, key, accountTerms(account))
	})
}

func accountTerms(account access.ServiceAccount) map[string]any {
	return map[string]any{"service_account": map[string]any{"id": account.ID, "name": account.Name}}
}

func recordFor(ctx context.Context, tx pgx.Tx, action, orgID string, account access.ServiceAccount, key Key, metadata map[string]any) error {
	metadata["service_account"] = accountTerms(account)["service_account"]
	return record(ctx, tx, action, orgID, "api_key", key.ID, key.Name, key.ProjectID, metadata)
}
