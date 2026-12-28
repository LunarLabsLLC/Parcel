package apikeys

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

type S3Key struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	AccessKeyID string     `json:"access_key_id"`
	Scopes      authz.Set  `json:"scopes"`
	ProjectID   *string    `json:"project_id"`
	BucketID    *string    `json:"bucket_id"`
	CreatedBy   Creator    `json:"created_by"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
	LastUsedAt  *time.Time `json:"last_used_at"`
	RevokedAt   *time.Time `json:"revoked_at"`
}

type NewS3Key struct {
	NewKey
	BucketID *string
}

var SealedS3Secrets = sealing.Column{Table: "s3_access_keys", Owner: "id", Sealed: "sealed_secret"}

const s3KeyColumns = `k.id::text, k.name, k.access_key_id, k.scopes, k.project_id::text, k.bucket_id::text, u.id::text, u.name,
	k.created_at, k.expires_at, k.last_used_at, k.revoked_at`

func scanS3Key(row pgx.CollectableRow) (S3Key, error) {
	var k S3Key
	return k, row.Scan(&k.ID, &k.Name, &k.AccessKeyID, &k.Scopes, &k.ProjectID, &k.BucketID, &k.CreatedBy.ID, &k.CreatedBy.Name,
		&k.CreatedAt, &k.ExpiresAt, &k.LastUsedAt, &k.RevokedAt)
}

func oneS3Key(rows pgx.Rows, err error) (S3Key, error) {
	if err != nil {
		return S3Key{}, fmt.Errorf("query S3 access key: %w", err)
	}
	key, err := pgx.CollectExactlyOneRow(rows, scanS3Key)
	if errors.Is(err, pgx.ErrNoRows) {
		return S3Key{}, problem.NotFound("S3 access key")
	}
	return key, err
}

func (s *Service) AuthenticateS3(ctx context.Context, accessKeyID string, verify func(secret string) error) (authz.Principal, error) {
	var p authz.Principal
	key := authz.APIKeyPrincipal{S3: true}
	p.APIKey = &key
	var sealed []byte
	var stale bool
	err := s.pool.QueryRow(ctx, `
		SELECT k.id::text, k.name, k.organization_id::text, coalesce(k.project_id::text, ''), coalesce(k.bucket_id::text, ''), k.scopes,
			u.id::text, u.name, k.sealed_secret, k.last_used_at IS NULL OR k.last_used_at < now() - interval '1 minute'
		FROM s3_access_keys k JOIN users u ON u.id = k.created_by
		WHERE k.access_key_id = $1 AND k.revoked_at IS NULL AND (k.expires_at IS NULL OR k.expires_at > now()) AND u.disabled_at IS NULL`,
		accessKeyID).Scan(&key.ID, &key.Name, &key.OrgID, &key.ProjectID, &key.BucketID, &key.Scopes, &p.UserID, &p.UserName, &sealed, &stale)
	if errors.Is(err, pgx.ErrNoRows) {
		return authz.Principal{}, ErrInvalid
	}
	if err != nil {
		return authz.Principal{}, fmt.Errorf("read S3 access key: %w", err)
	}
	secret, err := s.vault.Open(key.ID, sealed)
	if err != nil {
		return authz.Principal{}, fmt.Errorf("open S3 access key %s: %w", key.ID, err)
	}
	if err := verify(secret); err != nil {
		return authz.Principal{}, err
	}
	if stale {
		if _, err := s.pool.Exec(ctx, `UPDATE s3_access_keys SET last_used_at = now() WHERE id = $1`, key.ID); err != nil {
			return authz.Principal{}, fmt.Errorf("touch S3 access key: %w", err)
		}
	}
	return p, nil
}

func (s *Service) ListS3(ctx context.Context, orgID string, page paging.Page) (paging.List[S3Key], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[S3Key]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+s3KeyColumns+` FROM s3_access_keys k JOIN users u ON u.id = k.created_by
		WHERE k.organization_id = $1 AND ($2::timestamptz IS NULL OR (k.created_at, k.id) < ($2, $3::uuid))
		ORDER BY k.created_at DESC, k.id DESC
		LIMIT $4`, orgID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[S3Key]{}, fmt.Errorf("list S3 access keys: %w", err)
	}
	keys, err := pgx.CollectRows(rows, scanS3Key)
	if err != nil {
		return paging.List[S3Key]{}, fmt.Errorf("read S3 access keys: %w", err)
	}
	return paging.Cut(keys, page.Limit, func(k S3Key) paging.TimeCursor {
		return paging.TimeCursor{At: k.CreatedAt, ID: k.ID}
	}), nil
}

func (s *Service) CreateS3(ctx context.Context, grant authz.Grant, in NewS3Key) (S3Key, string, error) {
	secret := (rand.Text() + rand.Text())[:40]
	var key S3Key
	err := tenancy.Administer(ctx, s.pool, grant, authz.APIKeyCreate, func(tx pgx.Tx, grant authz.Grant) error {
		limited, err := within(ctx, tx, grant, in.ProjectID, in.BucketID)
		if err != nil {
			return err
		}
		if err := checkNew(limited, &in.NewKey, authz.S3Scopes); err != nil {
			return err
		}
		if in.BucketID != nil && !validate.UUID(*in.BucketID) {
			return problem.InvalidField("bucket_id", "must be a bucket ID")
		}
		if err := checkProject(ctx, tx, grant.OrgID, in.ProjectID); err != nil {
			return err
		}
		if in.BucketID != nil {
			var projectID string
			err := tx.QueryRow(ctx, `SELECT project_id::text FROM buckets WHERE organization_id = $1 AND id = $2`, grant.OrgID, in.BucketID).Scan(&projectID)
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && in.ProjectID != nil && *in.ProjectID != projectID) {
				return problem.InvalidField("bucket_id", "is not a bucket in this organization or project")
			}
			if err != nil {
				return fmt.Errorf("check bucket: %w", err)
			}
			in.ProjectID = &projectID
		}
		var id string
		if err := tx.QueryRow(ctx, `SELECT gen_random_uuid()::text`).Scan(&id); err != nil {
			return fmt.Errorf("choose key ID: %w", err)
		}
		key, err = oneS3Key(tx.Query(ctx, `
			WITH k AS (
				INSERT INTO s3_access_keys (id, organization_id, project_id, bucket_id, created_by, name, access_key_id, sealed_secret, scopes, expires_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING *
			) SELECT `+s3KeyColumns+` FROM k JOIN users u ON u.id = k.created_by`,
			id, grant.OrgID, in.ProjectID, in.BucketID, grant.UserID, in.Name, "PCL"+rand.Text()[:17], s.vault.Seal(id, secret), in.Scopes, in.ExpiresAt))
		if err != nil {
			return err
		}
		return recordS3(ctx, tx, "s3_key.create", grant.OrgID, key, map[string]any{
			"access_key_id": key.AccessKeyID, "scopes": key.Scopes, "bucket_id": key.BucketID, "expires_at": key.ExpiresAt,
		})
	})
	return key, secret, err
}

func (s *Service) RevokeS3(ctx context.Context, grant authz.Grant, userID, keyID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		key, err := oneS3Key(tx.Query(ctx, `
			SELECT `+s3KeyColumns+` FROM s3_access_keys k JOIN users u ON u.id = k.created_by
			WHERE k.organization_id = $1 AND k.id = $2 FOR UPDATE OF k`, grant.OrgID, keyID))
		if err != nil {
			return err
		}
		if key.CreatedBy.ID != userID {
			if err := grant.Require(authz.APIKeyRevoke); err != nil {
				return err
			}
		}
		if key.RevokedAt != nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE s3_access_keys SET revoked_at = now(), sealed_secret = NULL WHERE id = $1`, keyID); err != nil {
			return fmt.Errorf("revoke S3 access key: %w", err)
		}
		return recordS3(ctx, tx, "s3_key.revoke", grant.OrgID, key, map[string]any{"access_key_id": key.AccessKeyID})
	})
}

func recordS3(ctx context.Context, tx pgx.Tx, action, orgID string, key S3Key, metadata map[string]any) error {
	return record(ctx, tx, action, orgID, "s3_key", key.ID, key.Name, key.ProjectID, metadata)
}
