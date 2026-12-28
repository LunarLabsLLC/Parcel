package apikeys

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/access"
	"github.com/LunarLabsLLC/Parcel/backend/internal/apikeys/notices"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

func (s *Service) ListS3Of(ctx context.Context, grant authz.Grant, accountID string, page paging.Page) (paging.List[S3Key], error) {
	if _, err := access.New(s.pool).ServiceAccount(ctx, grant, accountID); err != nil {
		return paging.List[S3Key]{}, err
	}
	return s.ListS3(ctx, grant.OrgID, accountID, page)
}

func (s *Service) CreateS3For(ctx context.Context, grant authz.Grant, accountID string, in NewKey) (S3Key, string, error) {
	var fields validate.Fields
	if in.BucketID == nil {
		fields.Add("bucket_id", "is required, because an S3 access key of a service account is for one bucket")
	}
	if in.Prefix != nil {
		if reason := objects.CheckKey(*in.Prefix); reason != "" {
			fields.Add("prefix", reason)
		} else if !strings.HasSuffix(*in.Prefix, "/") {
			fields.Add("prefix", "must end with a slash")
		}
	}
	if err := fields.Err(); err != nil {
		return S3Key{}, "", err
	}
	var key S3Key
	var secret string
	err := s.issue(ctx, grant, accountID, func(tx pgx.Tx, grant authz.Grant, account access.ServiceAccount) error {
		err := in.check(ctx, tx, grant, account, access.S3Keys, authz.ServiceAccountS3Scopes)
		if err != nil {
			return err
		}
		if err := in.checkAccount(ctx, tx, grant.OrgID, account); err != nil {
			return err
		}
		if key, secret, err = s.insertS3(ctx, tx, grant.OrgID, owner{serviceAccountID: account.ID}, in); err != nil {
			return err
		}
		if err := notices.Plan(ctx, tx, access.S3Keys, key.ID); err != nil {
			return err
		}
		return recordS3(ctx, tx, "s3_key.create", grant.OrgID, key, about(account, key.terms()))
	})
	return key, secret, err
}

func (in *NewKey) checkAccount(ctx context.Context, tx pgx.Tx, orgID string, account access.ServiceAccount) error {
	key := authz.Principal{ServiceAccountID: account.ID, APIKey: &authz.APIKeyPrincipal{OrgID: orgID, Scopes: in.Scopes, S3: true}}
	can, err := authz.New(tx).Authorize(ctx, key, authz.Target{Org: orgID, Project: *in.ProjectID, Bucket: *in.BucketID}, in.Scopes...)
	if _, refused := errors.AsType[*problem.Error](err); err != nil && !refused {
		return err
	}
	if err != nil || !can.Permissions.Covers(in.Scopes) {
		return problem.InvalidField("scopes", "has a permission that the service account does not have in this project")
	}
	return nil
}

func (s *Service) RotateS3For(ctx context.Context, grant authz.Grant, accountID, keyID string, grace time.Duration, expiresAt *time.Time) (S3Key, string, error) {
	if err := checkGrace(grace); err != nil {
		return S3Key{}, "", err
	}
	accessKeyID, secret := mintS3()
	var key S3Key
	err := s.issue(ctx, grant, accountID, func(tx pgx.Tx, grant authz.Grant, account access.ServiceAccount) error {
		current, err := lockS3Key(ctx, tx, grant.OrgID, account.ID, keyID)
		if err != nil {
			return err
		}
		ends, err := renewal{access.S3Keys, current.ProjectID, current.Scopes, current.ExpiresAt.Before(time.Now())}.end(ctx, tx, grant, account, expiresAt)
		if err != nil {
			return err
		}
		if current.RevokedAt != nil {
			return problem.Conflict("s3_key_revoked", "A revoked key cannot be rotated.")
		}
		if key, err = oneS3Key(tx.Query(ctx, `
			WITH k AS (
				UPDATE s3_access_keys SET
					previous_access_key_id = CASE WHEN $4 THEN access_key_id END,
					previous_sealed_secret = CASE WHEN $4 THEN sealed_secret END,
					previous_expires_at = CASE WHEN $4 THEN least($5::timestamptz, expires_at, $6) END,
					access_key_id = $2, sealed_secret = $3, expires_at = $6
				WHERE id = $1 RETURNING *
			) SELECT `+s3KeyColumns+` FROM k `+keyOwner,
			current.ID, accessKeyID, s.vault.Seal(current.ID, secret), grace > 0, time.Now().Add(grace), ends)); err != nil {
			return err
		}
		if err := notices.Plan(ctx, tx, access.S3Keys, key.ID); err != nil {
			return err
		}
		return recordS3(ctx, tx, "s3_key.rotate", grant.OrgID, key, about(account, map[string]any{
			"access_key_id": key.AccessKeyID, "previous_access_key_id": current.AccessKeyID, "grace_period_seconds": int(grace.Seconds()), "expires_at": key.ExpiresAt,
		}))
	})
	return key, secret, err
}

func (s *Service) RevokeS3For(ctx context.Context, grant authz.Grant, accountID, keyID string) error {
	account, err := access.New(s.pool).ServiceAccount(ctx, grant, accountID)
	if err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		key, err := lockS3Key(ctx, tx, grant.OrgID, account.ID, keyID)
		if err != nil {
			return err
		}
		return revokeS3(ctx, tx, grant.OrgID, key, about(account, nil))
	})
}
