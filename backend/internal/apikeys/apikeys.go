package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/token"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
	"github.com/LunarLabsLLC/Parcel/backend/internal/tenancy"
)

const TokenPrefix = "pcl_"

const maxGrace = 7 * 24 * time.Hour

type Key struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	Scopes     authz.Set  `json:"scopes"`
	ProjectID  *string    `json:"project_id"`
	BucketID   *string    `json:"bucket_id"`
	CreatedBy  Creator    `json:"created_by"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`

	ExpiresSoon       bool               `json:"expires_soon"`
	PreviousExpiresAt *time.Time         `json:"previous_secret_expires_at"`
	ShareLifetime     *settings.Lifetime `json:"share_expires_in_seconds"`
}

type Creator struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Service struct {
	pool  *pgxpool.Pool
	vault *sealing.Vault
}

func New(pool *pgxpool.Pool, vault *sealing.Vault) *Service {
	return &Service{pool: pool, vault: vault}
}

var ErrInvalid = errors.New("API key is unknown, expired or revoked")

func mint() (prefix, full string) {
	prefix = TokenPrefix + strings.ToLower(rand.Text()[:12])
	return prefix, prefix + "_" + token.New()
}

func split(full string) (prefix string, ok bool) {
	rest, found := strings.CutPrefix(full, TokenPrefix)
	if !found {
		return "", false
	}
	id, secret, found := strings.Cut(rest, "_")
	return TokenPrefix + id, found && id != "" && secret != ""
}

func (s *Service) Authenticate(ctx context.Context, full string) (authz.Principal, error) {
	prefix, ok := split(full)
	if !ok {
		return authz.Principal{}, ErrInvalid
	}
	p, hash, stale, err := s.working(ctx, prefix)
	if err != nil {
		return authz.Principal{}, err
	}
	if subtle.ConstantTimeCompare(hash, token.Hash(full)) != 1 {
		return authz.Principal{}, ErrInvalid
	}
	return p, s.touch(ctx, p, stale)
}

func (s *Service) Signer(ctx context.Context, publicID string) (authz.Principal, error) {
	p, _, stale, err := s.working(ctx, publicID)
	if err != nil {
		return p, err
	}
	return p, s.touch(ctx, p, stale)
}

func (s *Service) touch(ctx context.Context, p authz.Principal, stale bool) error {
	if !stale {
		return nil
	}
	if _, err := s.pool.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, p.APIKey.ID); err != nil {
		return fmt.Errorf("touch API key: %w", err)
	}
	return nil
}

func (s *Service) working(ctx context.Context, prefix string) (p authz.Principal, hash []byte, stale bool, err error) {
	key := authz.APIKeyPrincipal{PublicID: prefix}
	p.APIKey = &key
	err = s.pool.QueryRow(ctx, `
		SELECT k.id::text, k.name, k.organization_id::text, coalesce(k.project_id::text, ''), coalesce(k.bucket_id::text, ''), k.scopes, k.share_expires_in_seconds,
			coalesce(u.id::text, ''), coalesce(u.name, ''), coalesce(sa.id::text, ''), coalesce(sa.name, ''),
			CASE WHEN k.prefix = $1 THEN k.secret_hash ELSE k.previous_secret_hash END,
			k.last_used_at IS NULL OR k.last_used_at < now() - interval '1 minute', least(k.expires_at, CASE WHEN k.prefix <> $1 THEN k.previous_expires_at END)
		FROM `+keySource+`
		WHERE (k.prefix = $1 OR (k.previous_prefix = $1 AND k.previous_expires_at > now()))
			AND k.revoked_at IS NULL AND (k.expires_at IS NULL OR k.expires_at > now()) AND u.disabled_at IS NULL AND sa.disabled_at IS NULL`,
		prefix).Scan(&key.ID, &key.Name, &key.OrgID, &key.ProjectID, &key.BucketID, &key.Scopes, &key.ShareLifetime,
		&p.UserID, &p.UserName, &p.ServiceAccountID, &p.ServiceAccountName, &hash, &stale, &key.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil, false, ErrInvalid
	}
	if err != nil {
		return p, nil, false, fmt.Errorf("read API key: %w", err)
	}
	return p, hash, stale, nil
}

const keyOwner = `LEFT JOIN users u ON u.id = k.created_by LEFT JOIN service_accounts sa ON sa.id = k.service_account_id`

const keySource = `api_keys k ` + keyOwner

const expiresSoon = `k.revoked_at IS NULL AND k.expires_at IS NOT NULL AND k.expires_at > now() AND k.expires_at <= now() + interval '14 days'`

const previousEnd = `CASE WHEN k.revoked_at IS NULL AND k.previous_expires_at > now() THEN k.previous_expires_at END`

const keyColumns = `k.id::text, k.name, k.prefix, k.scopes, k.project_id::text, k.bucket_id::text, coalesce(u.id, sa.id)::text, coalesce(u.name, sa.name), k.created_at, k.expires_at, k.last_used_at, k.revoked_at, k.share_expires_in_seconds, ` + expiresSoon + `, ` + previousEnd

func scanKey(row pgx.CollectableRow) (Key, error) {
	var k Key
	return k, row.Scan(&k.ID, &k.Name, &k.Prefix, &k.Scopes, &k.ProjectID, &k.BucketID, &k.CreatedBy.ID, &k.CreatedBy.Name, &k.CreatedAt, &k.ExpiresAt, &k.LastUsedAt, &k.RevokedAt, &k.ShareLifetime, &k.ExpiresSoon, &k.PreviousExpiresAt)
}

func (s *Service) List(ctx context.Context, orgID, serviceAccountID string, page paging.Page) (paging.List[Key], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Key]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+keyColumns+` FROM `+keySource+`
		WHERE k.organization_id = $1 AND k.service_account_id IS NOT DISTINCT FROM nullif($5, '')::uuid
			AND ($2::timestamptz IS NULL OR (k.created_at, k.id) < ($2, $3::uuid))
		ORDER BY k.created_at DESC, k.id DESC
		LIMIT $4`, orgID, at, id, page.Limit+1, serviceAccountID)
	if err != nil {
		return paging.List[Key]{}, fmt.Errorf("list API keys: %w", err)
	}
	keys, err := pgx.CollectRows(rows, scanKey)
	if err != nil {
		return paging.List[Key]{}, fmt.Errorf("read API keys: %w", err)
	}
	return paging.Cut(keys, page.Limit, func(k Key) paging.TimeCursor {
		return paging.TimeCursor{At: k.CreatedAt, ID: k.ID}
	}), nil
}

type NewKey struct {
	Name      string
	Scopes    authz.Set
	ProjectID *string
	BucketID  *string
	Prefix    *string
	ExpiresAt *time.Time

	ShareLifetime *settings.Lifetime
}

func (s *Service) Create(ctx context.Context, grant authz.Grant, in NewKey) (Key, string, error) {
	var key Key
	var full string
	err := tenancy.Administer(ctx, s.pool, grant, authz.APIKeyCreate, func(tx pgx.Tx, grant authz.Grant) error {
		limited, err := in.place(ctx, tx, grant)
		if err != nil {
			return err
		}
		if err := checkNew(limited, &in, authz.Scopes); err != nil {
			return err
		}
		if key, full, err = insert(ctx, tx, grant.OrgID, owner{userID: grant.UserID}, in); err != nil {
			return err
		}
		return record(ctx, tx, "api_key.create", grant.OrgID, "api_key", key.ID, key.Name, key.ProjectID, key.terms())
	})
	return key, full, err
}

type owner struct{ userID, serviceAccountID string }

func (k Key) terms() map[string]any {
	return map[string]any{"scopes": k.Scopes, "expires_at": k.ExpiresAt, "bucket_id": k.BucketID, "share_expires_in_seconds": k.ShareLifetime}
}

func (in *NewKey) place(ctx context.Context, db database.Querier, grant authz.Grant) (authz.Grant, error) {
	if in.ProjectID == nil && in.BucketID == nil {
		return grant, nil
	}
	unknown := problem.InvalidField("project_id", "is not a project in this organization")
	if in.BucketID != nil {
		unknown = problem.InvalidField("bucket_id", "is not a bucket in this organization and project")
	}
	if in.ProjectID != nil && !validate.UUID(*in.ProjectID) || in.BucketID != nil && !validate.UUID(*in.BucketID) {
		return grant, unknown
	}
	err := db.QueryRow(ctx, `
		SELECT p.id::text FROM projects p LEFT JOIN buckets b ON b.project_id = p.id AND b.id = $3
		WHERE p.organization_id = $1 AND ($2::uuid IS NULL OR p.id = $2) AND ($3::uuid IS NULL OR b.id IS NOT NULL)`,
		grant.OrgID, in.ProjectID, in.BucketID).Scan(&in.ProjectID)
	if errors.Is(err, pgx.ErrNoRows) {
		return grant, unknown
	}
	if err != nil {
		return grant, fmt.Errorf("find place of key: %w", err)
	}
	limited, err := grant.In(ctx, db, *in.ProjectID)
	if err == nil && !limited.ReachesProjects() {
		err = unknown
	}
	return limited, err
}

func (in NewKey) withoutPlace(err error) error {
	if _, gone := database.ForeignKeyViolation(err); !gone {
		return err
	}
	if in.BucketID != nil {
		return problem.NotFound("bucket")
	}
	return problem.NotFound("project")
}

func insert(ctx context.Context, tx pgx.Tx, orgID string, by owner, in NewKey) (Key, string, error) {
	if err := settings.CheckKeyLifetime(ctx, tx, orgID, in.ProjectID, in.ShareLifetime); err != nil {
		return Key{}, "", err
	}
	prefix, full := mint()
	key, err := oneKey(tx.Query(ctx, `
		WITH k AS (
			INSERT INTO api_keys (organization_id, project_id, bucket_id, created_by, service_account_id, name, prefix, secret_hash, scopes, expires_at, share_expires_in_seconds)
			VALUES ($1, $2, $3, nullif($4, '')::uuid, nullif($5, '')::uuid, $6, $7, $8, $9, $10, $11) RETURNING *
		) SELECT `+keyColumns+` FROM k `+keyOwner,
		orgID, in.ProjectID, in.BucketID, by.userID, by.serviceAccountID, in.Name, prefix, token.Hash(full), in.Scopes, in.ExpiresAt, in.ShareLifetime))
	return key, full, in.withoutPlace(err)
}

func checkNew(grant authz.Grant, in *NewKey, allowed authz.Set) error {
	var fields validate.Fields
	in.Name = fields.Name("name", in.Name)
	if len(in.Scopes) == 0 {
		fields.Add("scopes", "must have at least one scope")
	}
	held, seen := grant.Permissions.WithListing(), authz.Set{}
	for _, scope := range in.Scopes {
		switch {
		case !allowed.Has(scope):
			fields.Add("scopes", fmt.Sprintf("has %q, which this kind of key cannot carry", scope))
		case !held.Has(scope):
			fields.Add("scopes", fmt.Sprintf("has %q, which you do not have yourself", scope))
		case seen.Has(scope):
			fields.Add("scopes", fmt.Sprintf("lists %q twice", scope))
		case in.BucketID != nil && !authz.BucketScopes.Union(authz.ServiceAccountS3Scopes).Has(scope):
			fields.Add("scopes", fmt.Sprintf("has %q, which does nothing in a key for one bucket", scope))
		}
		seen = append(seen, scope)
	}
	if in.ExpiresAt != nil && !in.ExpiresAt.After(time.Now()) {
		fields.Add("expires_at", "must be in the future")
	}
	return fields.Err()
}

func (s *Service) Rotate(ctx context.Context, orgID, userID, keyID string, grace time.Duration) (Key, string, error) {
	if err := checkGrace(grace); err != nil {
		return Key{}, "", err
	}
	var key Key
	var full string
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		current, err := lockKey(ctx, tx, orgID, "", keyID)
		if err != nil {
			return err
		}
		if current.CreatedBy.ID != userID {
			return problem.Forbidden("not_key_creator", "Only the person who created this key can rotate it.")
		}
		if key, full, err = rotate(ctx, tx, current, grace, current.ExpiresAt); err != nil {
			return err
		}
		return record(ctx, tx, "api_key.rotate", orgID, "api_key", key.ID, key.Name, key.ProjectID, map[string]any{"grace_period_seconds": int(grace.Seconds())})
	})
	return key, full, err
}

func checkGrace(grace time.Duration) error {
	if grace < 0 || grace > maxGrace {
		return problem.InvalidField("grace_period_seconds", "must be from 0 to 604800")
	}
	return nil
}

func rotate(ctx context.Context, tx pgx.Tx, current Key, grace time.Duration, expiresAt *time.Time) (Key, string, error) {
	if current.RevokedAt != nil {
		return Key{}, "", problem.Conflict("api_key_revoked", "A revoked key cannot be rotated.")
	}
	prefix, full := mint()
	key, err := oneKey(tx.Query(ctx, `
		WITH k AS (
			UPDATE api_keys SET
				previous_prefix = CASE WHEN $4 THEN prefix END,
				previous_secret_hash = CASE WHEN $4 THEN secret_hash END,
				previous_expires_at = CASE WHEN $4 THEN least($5::timestamptz, expires_at, $6) END,
				prefix = $2, secret_hash = $3, expires_at = $6
			WHERE id = $1 RETURNING *
		) SELECT `+keyColumns+` FROM k `+keyOwner,
		current.ID, prefix, token.Hash(full), grace > 0, time.Now().Add(grace), expiresAt))
	return key, full, err
}

func (s *Service) SetShareLifetime(ctx context.Context, grant authz.Grant, keyID string, lifetime *settings.Lifetime) (Key, error) {
	var key Key
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		before, err := lockKey(ctx, tx, grant.OrgID, "", keyID)
		if err != nil {
			return err
		}
		if before.CreatedBy.ID != grant.UserID {
			if err := grant.Require(authz.SharesSettingsManage); err != nil {
				return err
			}
		}
		if before.RevokedAt != nil {
			return problem.Conflict("api_key_revoked", "A revoked key cannot be changed.")
		}
		if err := settings.CheckKeyLifetime(ctx, tx, grant.OrgID, before.ProjectID, lifetime); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE api_keys SET share_expires_in_seconds = $2 WHERE id = $1`, keyID, lifetime); err != nil {
			return fmt.Errorf("change API key: %w", err)
		}
		key = before
		key.ShareLifetime = lifetime
		return record(ctx, tx, "api_key.update", grant.OrgID, "api_key", key.ID, key.Name, key.ProjectID, map[string]any{
			"before": map[string]any{"share_expires_in_seconds": before.ShareLifetime}, "after": map[string]any{"share_expires_in_seconds": lifetime},
		})
	})
	return key, err
}

func (s *Service) Revoke(ctx context.Context, grant authz.Grant, userID, keyID string) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		key, err := lockKey(ctx, tx, grant.OrgID, "", keyID)
		if err != nil {
			return err
		}
		if key.CreatedBy.ID != userID {
			if err := grant.Require(authz.APIKeyRevoke); err != nil {
				return err
			}
		}
		return revoke(ctx, tx, grant.OrgID, key, nil)
	})
}

func revoke(ctx context.Context, tx pgx.Tx, orgID string, key Key, metadata map[string]any) error {
	if key.RevokedAt != nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE api_keys SET revoked_at = now() WHERE id = $1`, key.ID); err != nil {
		return fmt.Errorf("revoke API key: %w", err)
	}
	return record(ctx, tx, "api_key.revoke", orgID, "api_key", key.ID, key.Name, key.ProjectID, metadata)
}

func lockKey(ctx context.Context, tx pgx.Tx, orgID, serviceAccountID, keyID string) (Key, error) {
	return oneKey(tx.Query(ctx, `
		SELECT `+keyColumns+` FROM `+keySource+`
		WHERE k.organization_id = $1 AND k.service_account_id IS NOT DISTINCT FROM nullif($2, '')::uuid AND k.id = $3 FOR UPDATE OF k`,
		orgID, serviceAccountID, keyID))
}

func oneKey(rows pgx.Rows, err error) (Key, error) {
	if err != nil {
		return Key{}, fmt.Errorf("query API key: %w", err)
	}
	key, err := pgx.CollectExactlyOneRow(rows, scanKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return Key{}, problem.NotFound("API key")
	}
	return key, err
}

func record(ctx context.Context, tx pgx.Tx, action, orgID, kind, id, name string, projectID *string, metadata map[string]any) error {
	entry := audit.Entry{
		Action:   action,
		OrgID:    orgID,
		Resource: audit.Resource{Type: kind, ID: &id, Name: name},
		Metadata: metadata,
	}
	if projectID != nil {
		entry.ProjectID = *projectID
	}
	return audit.Record(ctx, tx, entry)
}
