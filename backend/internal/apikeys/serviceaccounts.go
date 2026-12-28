package apikeys

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys/notices"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const DefaultGrace = 24 * time.Hour

func (s *Service) ListOf(ctx context.Context, grant authz.Grant, accountID string, page paging.Page) (paging.List[Key], error) {
	if _, err := access.New(s.pool).ServiceAccount(ctx, grant, accountID); err != nil {
		return paging.List[Key]{}, err
	}
	return s.List(ctx, grant.OrgID, accountID, page)
}

func (s *Service) issue(ctx context.Context, grant authz.Grant, accountID string, change func(pgx.Tx, authz.Grant, access.ServiceAccount) error) error {
	return tenancy.Administer(ctx, s.pool, grant, authz.ServiceAccountManage, func(tx pgx.Tx, grant authz.Grant) error {
		account, err := access.ManagedServiceAccount(ctx, tx, grant, accountID)
		if err != nil {
			return err
		}
		if account.DisabledAt != nil {
			return problem.Conflict("service_account_disabled", "This service account is disabled. Enable it before you make a new secret for it.")
		}
		return change(tx, grant, account)
	})
}

func (in *NewKey) check(ctx context.Context, tx pgx.Tx, grant authz.Grant, account access.ServiceAccount, kind access.KeyKind, allowed authz.Set) error {
	limited, err := in.place(ctx, tx, grant)
	if err != nil {
		return err
	}
	ends, err := access.KeyEnd(ctx, tx, grant.OrgID, in.ExpiresAt)
	if err != nil {
		return err
	}
	in.ExpiresAt = &ends
	if err := checkNew(limited, in, allowed); err != nil {
		return err
	}
	return access.RequireRoomForKey(ctx, tx, kind, account.ID)
}

func (s *Service) CreateFor(ctx context.Context, grant authz.Grant, accountID string, in NewKey) (Key, string, error) {
	var key Key
	var full string
	err := s.issue(ctx, grant, accountID, func(tx pgx.Tx, grant authz.Grant, account access.ServiceAccount) error {
		err := in.check(ctx, tx, grant, account, access.APIKeys, authz.ServiceAccountScopes)
		if err != nil {
			return err
		}
		if key, full, err = insert(ctx, tx, grant.OrgID, owner{serviceAccountID: account.ID}, in); err != nil {
			return err
		}
		if err := notices.Plan(ctx, tx, access.APIKeys, key.ID); err != nil {
			return err
		}
		return record(ctx, tx, "api_key.create", grant.OrgID, "api_key", key.ID, key.Name, key.ProjectID, about(account, key.terms()))
	})
	return key, full, err
}

type renewal struct {
	kind      access.KeyKind
	projectID *string
	scopes    authz.Set
	ended     bool
}

func (r renewal) end(ctx context.Context, tx pgx.Tx, grant authz.Grant, account access.ServiceAccount, asked *time.Time) (time.Time, error) {
	limited := grant
	if r.projectID != nil {
		var err error
		if limited, err = grant.In(ctx, tx, *r.projectID); err != nil {
			return time.Time{}, err
		}
	}
	if !limited.Permissions.WithListing().Covers(r.scopes) {
		return time.Time{}, problem.Forbidden("scopes_exceed_your_own", "This key has scopes that you do not have yourself. Make a new key.")
	}
	if r.ended {
		if err := access.RequireRoomForKey(ctx, tx, r.kind, account.ID); err != nil {
			return time.Time{}, err
		}
	}
	return access.KeyEnd(ctx, tx, grant.OrgID, asked)
}

func (s *Service) RotateFor(ctx context.Context, grant authz.Grant, accountID, keyID string, grace time.Duration, expiresAt *time.Time) (Key, string, error) {
	if err := checkGrace(grace); err != nil {
		return Key{}, "", err
	}
	var key Key
	var full string
	err := s.issue(ctx, grant, accountID, func(tx pgx.Tx, grant authz.Grant, account access.ServiceAccount) error {
		current, err := lockKey(ctx, tx, grant.OrgID, account.ID, keyID)
		if err != nil {
			return err
		}
		ends, err := renewal{access.APIKeys, current.ProjectID, current.Scopes, current.ExpiresAt.Before(time.Now())}.end(ctx, tx, grant, account, expiresAt)
		if err != nil {
			return err
		}
		if key, full, err = rotate(ctx, tx, current, grace, &ends); err != nil {
			return err
		}
		if err := notices.Plan(ctx, tx, access.APIKeys, key.ID); err != nil {
			return err
		}
		return record(ctx, tx, "api_key.rotate", grant.OrgID, "api_key", key.ID, key.Name, key.ProjectID, about(account, map[string]any{
			"grace_period_seconds": int(grace.Seconds()), "expires_at": key.ExpiresAt,
		}))
	})
	return key, full, err
}

func (s *Service) RevokeFor(ctx context.Context, grant authz.Grant, accountID, keyID string) error {
	account, err := access.New(s.pool).ServiceAccount(ctx, grant, accountID)
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		key, err := lockKey(ctx, tx, grant.OrgID, account.ID, keyID)
		if err != nil {
			return err
		}
		return revoke(ctx, tx, grant.OrgID, key, about(account, nil))
	})
}

func about(account access.ServiceAccount, metadata map[string]any) map[string]any {
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadata["service_account"] = map[string]any{"id": account.ID, "name": account.Name}
	return metadata
}
