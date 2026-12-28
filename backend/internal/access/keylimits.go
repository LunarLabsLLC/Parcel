package access

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const (
	defaultKeyDays = 90
	longestKeyDays = 366
	day            = 24 * time.Hour
)

type KeyLifetimes struct {
	MaxDays     int `json:"max_key_lifetime_days"`
	DefaultDays int `json:"default_key_lifetime_days"`
}

func keyLifetimes(ctx context.Context, db database.Querier, orgID string) (KeyLifetimes, error) {
	var l KeyLifetimes
	if err := db.QueryRow(ctx, `SELECT service_key_max_days FROM organizations WHERE id = $1`, orgID).Scan(&l.MaxDays); err != nil {
		return l, fmt.Errorf("read key lifetimes: %w", err)
	}
	l.DefaultDays = min(defaultKeyDays, l.MaxDays)
	return l, nil
}

func (s *Service) KeyLifetimes(ctx context.Context, orgID string) (KeyLifetimes, error) {
	return keyLifetimes(ctx, s.pool, orgID)
}

func (s *Service) LimitKeyLifetimes(ctx context.Context, grant authz.Grant, maxDays int) (KeyLifetimes, error) {
	if maxDays < 1 || maxDays > longestKeyDays {
		return KeyLifetimes{}, problem.InvalidField("max_key_lifetime_days", fmt.Sprintf("must be from 1 to %d", longestKeyDays))
	}
	var after KeyLifetimes
	err := tenancy.Administer(ctx, s.pool, grant, authz.OrgSecurityManage, func(tx pgx.Tx, grant authz.Grant) error {
		before, err := keyLifetimes(ctx, tx, grant.OrgID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE organizations SET service_key_max_days = $2 WHERE id = $1`, grant.OrgID, maxDays); err != nil {
			return fmt.Errorf("change key lifetimes: %w", err)
		}
		if after, err = keyLifetimes(ctx, tx, grant.OrgID); err != nil || after == before {
			return err
		}
		return record(ctx, tx, "service_account.settings_update", grant.OrgID, "organization", grant.OrgID, "Service accounts", map[string]any{"before": before, "after": after})
	})
	return after, err
}

func KeyEnd(ctx context.Context, tx pgx.Tx, orgID string, asked *time.Time) (time.Time, error) {
	limits, err := keyLifetimes(ctx, tx, orgID)
	if err != nil {
		return time.Time{}, err
	}
	if asked == nil {
		return time.Now().Add(time.Duration(limits.DefaultDays) * day), nil
	}
	if left := time.Until(*asked); left <= 0 || left > time.Duration(limits.MaxDays)*day {
		return time.Time{}, problem.InvalidField("expires_at", fmt.Sprintf("must be in the future and at most %d days ahead", limits.MaxDays))
	}
	return *asked, nil
}

type KeyKind string

const (
	APIKeys KeyKind = "api_keys"
	S3Keys  KeyKind = "s3_access_keys"
)

func RequireRoomForKey(ctx context.Context, tx pgx.Tx, kind KeyKind, accountID string) error {
	return requireRoom(ctx, tx, maxServiceKeys, "working keys of one kind for a service account", fmt.Sprintf(workingKeys, kind, "$1"), accountID)
}
