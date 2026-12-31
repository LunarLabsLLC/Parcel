package buckets

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
	"github.com/LunarLabsLLC/Parcel/backend/internal/quotas"
)

type Visibility string

const (
	Private Visibility = "private"
	Public  Visibility = "public"
)

type Bucket struct {
	ID         string     `json:"id"`
	ProjectID  string     `json:"project_id"`
	Name       string     `json:"name"`
	Visibility Visibility `json:"visibility"`
	quotas.Limits
	quotas.Counted
	quotas.Standing
	PublicBaseURL *string   `json:"public_base_url"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Attachment *Attachment `json:"attachment"`
}

type Attachment struct {
	Endpoint       string     `json:"endpoint"`
	Region         string     `json:"region"`
	Bucket         string     `json:"bucket"`
	Prefix         string     `json:"prefix"`
	PathStyle      bool       `json:"path_style"`
	AccessKeyHint  string     `json:"access_key_hint"`
	Trusted        bool       `json:"trusted"`
	Shareable      bool       `json:"shareable"`
	SyncState      string     `json:"sync_state"`
	LastError      *string    `json:"last_error"`
	SyncedAt       *time.Time `json:"synced_at"`
	LastAttemptAt  *time.Time `json:"last_attempt_at"`
	FoundObjects   int64      `json:"found_objects"`
	SkippedObjects int64      `json:"skipped_objects"`
}

const columns = `id::text, project_id::text, name, visibility, quota_bytes, quota_objects, used_bytes, reserved_bytes, deleting_bytes, object_count, reserved_objects,
	(SELECT to_jsonb(s) FROM quota_standing(quota_bytes, used_bytes + reserved_bytes + deleting_bytes, quota_objects, object_count + reserved_objects) s), created_at, updated_at, (
	SELECT jsonb_build_object('endpoint', a.endpoint, 'region', a.region, 'bucket', a.remote_bucket, 'prefix', a.prefix, 'path_style', a.path_style,
		'access_key_hint', a.access_key_hint, 'trusted', a.trusted, 'sync_state', a.sync_state, 'last_error', a.last_error, 'synced_at', a.synced_at,
		'last_attempt_at', a.last_attempt_at, 'found_objects', a.found_objects, 'skipped_objects', a.skipped_objects)
	FROM bucket_attachments a WHERE a.bucket_id = buckets.id)`

type Service struct {
	LinkPolicy
	pool       *pgxpool.Pool
	policy     *policy.Store
	contentURL string
}

func New(pool *pgxpool.Pool, policyStore *policy.Store, links LinkPolicy, contentURL string) *Service {
	return &Service{LinkPolicy: links, pool: pool, policy: policyStore, contentURL: contentURL}
}

func (s *Service) ClosedAttachments(ctx context.Context) ([]string, error) {
	return ClosedAttachments(ctx, s.pool, s.LinkPolicy)
}

func PublicBaseURL(contentURL, bucketID string) string {
	return contentURL + "/c/" + bucketID + "/"
}

func scan(row pgx.CollectableRow) (Bucket, error) {
	var b Bucket
	err := row.Scan(&b.ID, &b.ProjectID, &b.Name, &b.Visibility, &b.Bytes, &b.Objects, &b.UsedBytes, &b.ReservedBytes, &b.DeletingBytes, &b.ObjectCount, &b.ReservedObjects, &b.Standing, &b.CreatedAt, &b.UpdatedAt, &b.Attachment)
	return b, err
}

func (s *Service) linked(b Bucket, p policy.Policy, rules LinkRules) Bucket {
	if b.Attachment != nil {
		b.Attachment.Shareable = rules.CheckAttached(b.Attachment.Trusted) == nil
	}
	if b.Visibility == Public && p.Exposure.PublicLinks && (b.Attachment == nil || b.Attachment.Shareable) {
		base := PublicBaseURL(s.contentURL, b.ID)
		b.PublicBaseURL = &base
	}
	return b
}

func one(rows pgx.Rows, err error) (Bucket, error) {
	if err != nil {
		return Bucket{}, fmt.Errorf("query bucket: %w", err)
	}
	b, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return Bucket{}, problem.NotFound("bucket")
	}
	return b, err
}

func (s *Service) List(ctx context.Context, grant authz.Grant, page paging.Page) (paging.List[Bucket], error) {
	at, id, err := page.After()
	if err != nil {
		return paging.List[Bucket]{}, err
	}
	p, err := s.policy.Current(ctx)
	if err != nil {
		return paging.List[Bucket]{}, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+columns+` FROM buckets
		WHERE organization_id = $1 AND project_id = $2 AND ($3::timestamptz IS NULL OR (created_at, id) < ($3, $4::uuid))
		ORDER BY created_at DESC, id DESC
		LIMIT $5`, grant.OrgID, grant.ProjectID, at, id, page.Limit+1)
	if err != nil {
		return paging.List[Bucket]{}, fmt.Errorf("list buckets: %w", err)
	}
	found, err := pgx.CollectRows(rows, scan)
	if err != nil {
		return paging.List[Bucket]{}, fmt.Errorf("read buckets: %w", err)
	}
	for i := range found {
		var rules LinkRules
		if found[i].Attachment != nil {
			if rules, err = s.LinkRules(ctx, grant.OrgID, grant.ProjectID, found[i].ID); err != nil {
				return paging.List[Bucket]{}, err
			}
		}
		found[i] = s.linked(found[i], p, rules)
	}
	return paging.Cut(found, page.Limit, func(b Bucket) paging.TimeCursor {
		return paging.TimeCursor{At: b.CreatedAt, ID: b.ID}
	}), nil
}

func (s *Service) Reachable(ctx context.Context, grant authz.Grant) ([]Bucket, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+columns+` FROM buckets
		WHERE organization_id = $1 AND ($2 = '' OR project_id = nullif($2, '')::uuid) AND ($3 = '' OR id = nullif($3, '')::uuid)
		ORDER BY name`, grant.OrgID, grant.ProjectID, grant.BucketID)
	if err != nil {
		return nil, fmt.Errorf("list reachable buckets: %w", err)
	}
	found, err := pgx.CollectRows(rows, scan)
	if err != nil {
		return nil, fmt.Errorf("read reachable buckets: %w", err)
	}
	return found, nil
}

func (s *Service) Named(ctx context.Context, orgID, name string) (authz.Target, error) {
	target := authz.Target{Org: orgID}
	err := s.pool.QueryRow(ctx, `SELECT project_id::text, id::text FROM buckets WHERE organization_id = $1 AND name = $2`, orgID, name).
		Scan(&target.Project, &target.Bucket)
	if errors.Is(err, pgx.ErrNoRows) {
		return authz.Target{}, problem.NotFound("bucket")
	}
	if err != nil {
		return authz.Target{}, fmt.Errorf("find bucket by name: %w", err)
	}
	return target, nil
}

func (s *Service) Get(ctx context.Context, grant authz.Grant) (Bucket, error) {
	p, err := s.policy.Current(ctx)
	if err != nil {
		return Bucket{}, err
	}
	rules, err := s.LinkRules(ctx, grant.OrgID, grant.ProjectID, grant.BucketID)
	if err != nil {
		return Bucket{}, err
	}
	bucket, err := one(s.pool.Query(ctx, `SELECT `+columns+` FROM buckets WHERE organization_id = $1 AND id = $2`, grant.OrgID, grant.BucketID))
	return s.linked(bucket, p, rules), err
}

type Dependents struct {
	S3Keys     int64 `json:"s3_keys"`
	APIKeys    int64 `json:"api_keys"`
	ShareLinks int64 `json:"share_links"`
}

func (s *Service) Dependents(ctx context.Context, grant authz.Grant) (Dependents, error) {
	var d Dependents
	err := s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM s3_access_keys
				WHERE organization_id = $1 AND bucket_id = $2 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())),
			(SELECT count(*) FROM api_keys
				WHERE organization_id = $1 AND bucket_id = $2 AND revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now())),
			(SELECT count(*) FROM share_links
				WHERE organization_id = $1 AND bucket_id = $2 AND revoked_at IS NULL AND object_id IS NOT NULL
					AND (expires_at IS NULL OR expires_at > now()) AND (max_downloads IS NULL OR downloads < max_downloads))`,
		grant.OrgID, grant.BucketID).Scan(&d.S3Keys, &d.APIKeys, &d.ShareLinks)
	if err != nil {
		return Dependents{}, fmt.Errorf("count what depends on the bucket: %w", err)
	}
	return d, nil
}

func (s *Service) Create(ctx context.Context, grant authz.Grant, userID, name string, visibility Visibility, quota quotas.Limits) (Bucket, error) {
	return s.create(ctx, grant, userID, name, visibility, quota, nil)
}

func (s *Service) CreateAttached(ctx context.Context, grant authz.Grant, userID, name string, attach func(ctx context.Context, tx pgx.Tx, bucketID string) error) (Bucket, error) {
	return s.create(ctx, grant, userID, name, Private, quotas.Limits{}, attach)
}

func (s *Service) create(ctx context.Context, grant authz.Grant, userID, name string, visibility Visibility, quota quotas.Limits, attach func(context.Context, pgx.Tx, string) error) (Bucket, error) {
	if visibility == "" {
		visibility = Private
	}
	var fields validate.Fields
	name = fields.Slug("name", name, 3, 63)
	checkVisibility(&fields, visibility)
	quota.Validate(&fields)
	if err := fields.Err(); err != nil {
		return Bucket{}, err
	}
	rules, err := s.LinkRules(ctx, grant.OrgID, grant.ProjectID, grant.BucketID)
	if err != nil {
		return Bucket{}, err
	}
	var bucket Bucket
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := quotas.Decide(ctx, tx, grant, quotas.Limits{}, quota); err != nil {
			return err
		}
		p, err := s.policy.Lock(ctx, tx)
		if err != nil {
			return err
		}
		if visibility == Public && !p.Exposure.PublicLinks {
			return policy.ExposureBlocked()
		}
		bucket, err = one(tx.Query(ctx, `
			INSERT INTO buckets (organization_id, project_id, name, visibility, quota_bytes, quota_objects, created_by)
			VALUES ($1, $2, $3, $4, $5, $6, nullif($7, '')::uuid) RETURNING `+columns, grant.OrgID, grant.ProjectID, name, visibility, quota.Bytes, quota.Objects, userID))
		if err != nil {
			return err
		}
		action := "bucket.create"
		if attach != nil {
			action = "bucket.attach"
			if err := attach(ctx, tx, bucket.ID); err != nil {
				return err
			}
			if bucket, err = one(tx.Query(ctx, `SELECT `+columns+` FROM buckets WHERE id = $1`, bucket.ID)); err != nil {
				return err
			}
		}
		bucket = s.linked(bucket, p, rules)
		return record(ctx, tx, action, grant, bucket)
	})
	if _, taken := database.UniqueViolation(err); taken {
		return Bucket{}, problem.Conflict("bucket_name_taken", "This organization already has a bucket with this name.")
	}
	return bucket, err
}

type Change struct {
	Visibility *Visibility
	Quota      quotas.Change
}

func (s *Service) Update(ctx context.Context, grant authz.Grant, change Change) (Bucket, error) {
	var fields validate.Fields
	if change.Visibility == nil && change.Quota.Empty() {
		fields.Add("body", "must change at least one field")
	}
	if change.Visibility != nil {
		checkVisibility(&fields, *change.Visibility)
	}
	change.Quota.Validate(&fields)
	if err := fields.Err(); err != nil {
		return Bucket{}, err
	}
	rules, err := s.LinkRules(ctx, grant.OrgID, grant.ProjectID, grant.BucketID)
	if err != nil {
		return Bucket{}, err
	}
	var bucket Bucket
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		before, err := one(tx.Query(ctx, `SELECT `+columns+` FROM buckets WHERE organization_id = $1 AND id = $2 FOR UPDATE`, grant.OrgID, grant.BucketID))
		if err != nil {
			return err
		}
		if change.Quota.Outdated(before.Limits) {
			return quotas.Changed()
		}
		quota := change.Quota.Apply(before.Limits)
		if before.Attachment != nil && quota != (quotas.Limits{}) {
			field := "quota_bytes"
			if quota.Bytes == nil {
				field = "quota_objects"
			}
			return problem.InvalidField(field, "does not apply to an attached bucket")
		}
		if err := quotas.Decide(ctx, tx, grant, before.Limits, quota); err != nil {
			return err
		}
		if before.Attachment != nil && change.Visibility != nil && *change.Visibility == Public {
			if err := rules.CheckAttached(before.Attachment.Trusted); err != nil {
				return err
			}
		}
		p, err := s.policy.Lock(ctx, tx)
		if err != nil {
			return err
		}
		if change.Visibility != nil && *change.Visibility == Public && before.Visibility != Public && !p.Exposure.PublicLinks {
			return policy.ExposureBlocked()
		}
		bucket, err = one(tx.Query(ctx, `
			UPDATE buckets SET visibility = coalesce($3, visibility), quota_bytes = $4, quota_objects = $5, updated_at = now()
			WHERE organization_id = $1 AND id = $2 RETURNING `+columns,
			grant.OrgID, grant.BucketID, change.Visibility, quota.Bytes, quota.Objects))
		if err != nil {
			return err
		}
		bucket = s.linked(bucket, p, rules)
		if change.Visibility != nil {
			if err := policy.Queue(ctx, tx, p, bucket.ID); err != nil {
				return err
			}
			if err := record(ctx, tx, "bucket.update", grant, bucket); err != nil {
				return err
			}
		}
		if quota.Equal(before.Limits) {
			return nil
		}
		event := audit.Entry{Action: "bucket.quota_update", ProjectID: bucket.ProjectID, Resource: audit.Resource{Type: "bucket", ID: &bucket.ID, Name: bucket.Name}}
		return quotas.Record(ctx, tx, grant, event, before.Limits, quota)
	})
	if conflict := quotas.Changed(); errors.Is(err, conflict) {
		if conflict.Current.Bucket, err = s.Get(ctx, grant); err != nil {
			return Bucket{}, err
		}
		return Bucket{}, conflict
	}
	if err == nil && change.Visibility != nil {
		s.policy.Wake()
	}
	return bucket, err
}

func ReadOnly() error {
	return problem.Conflict("bucket_read_only", "This bucket shows files from attached storage. Change them there.")
}

func (s *Service) Delete(ctx context.Context, grant authz.Grant, detach func(ctx context.Context, tx pgx.Tx, bucketID string) error) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		bucket, err := one(tx.Query(ctx, `SELECT `+columns+` FROM buckets WHERE organization_id = $1 AND id = $2 FOR UPDATE`, grant.OrgID, grant.BucketID))
		if err != nil {
			return err
		}
		action := "bucket.delete"
		if bucket.Attachment != nil {
			action = "bucket.detach"
			if err := detach(ctx, tx, bucket.ID); err != nil {
				return err
			}
		} else if bucket.ObjectCount > 0 {
			return problem.Conflict("bucket_not_empty", "Delete the objects in this bucket first.")
		}
		var aborted int64
		if err := tx.QueryRow(ctx, `
			WITH aborted AS (DELETE FROM multipart_uploads WHERE bucket_id = $1 RETURNING id, storage_key, storage_upload_id),
				queued AS (INSERT INTO storage_cleanup (storage_key, storage_upload_id, not_before, bytes, organization_id, project_id, bucket_id)
					SELECT storage_key, storage_upload_id, now(), (SELECT coalesce(sum(p.bytes), 0) FROM counted_parts p WHERE p.upload_id = aborted.id), $2, $3, $1 FROM aborted
					ON CONFLICT (storage_key) DO UPDATE SET storage_upload_id = EXCLUDED.storage_upload_id, not_before = now(), bytes = EXCLUDED.bytes
					RETURNING bytes)
			SELECT coalesce(sum(bytes), 0)::bigint FROM queued`,
			bucket.ID, grant.OrgID, bucket.ProjectID).Scan(&aborted); err != nil {
			return fmt.Errorf("abort uploads: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM buckets WHERE id = $1`, grant.BucketID); err != nil {
			return fmt.Errorf("delete bucket: %w", err)
		}
		if err := LockAlsoDeleted(ctx, tx, grant.OrgID, bucket.ProjectID, bucket.ID); err != nil {
			return err
		}
		if err := RecordUsage(ctx, tx, bucket.ID, Usage{Deleting: bucket.DeletingBytes + aborted}); err != nil {
			return err
		}
		return record(ctx, tx, action, grant, bucket)
	})
}

type Usage struct {
	Used            int64
	Reserved        int64
	Deleting        int64
	Objects         int64
	ReservedObjects int64
}

func RecordUsage(ctx context.Context, tx pgx.Tx, bucketID string, delta Usage) error {
	adjusted, err := tx.Exec(ctx, `
		UPDATE buckets SET used_bytes = used_bytes + $2, reserved_bytes = reserved_bytes + $3, deleting_bytes = deleting_bytes + $4,
			object_count = object_count + $5, reserved_objects = reserved_objects + $6
		WHERE id = $1`, bucketID, delta.Used, delta.Reserved, delta.Deleting, delta.Objects, delta.ReservedObjects)
	if err != nil {
		return fmt.Errorf("adjust bucket usage: %w", err)
	}
	if adjusted.RowsAffected() > 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `
		MERGE INTO deleted_buckets d USING (SELECT $1::uuid AS id) b ON b.id = d.id
		WHEN MATCHED AND d.deleting_bytes + $2 = 0 THEN DELETE
		WHEN MATCHED THEN UPDATE SET deleting_bytes = d.deleting_bytes + $2`, bucketID, delta.Deleting); err != nil {
		return fmt.Errorf("adjust usage of a deleted bucket: %w", err)
	}
	return nil
}

func AdjustUsage(ctx context.Context, tx pgx.Tx, bucketID string, delta Usage) error {
	if err := RecordUsage(ctx, tx, bucketID, delta); err != nil {
		return err
	}
	grows := delta.Used+delta.Reserved+delta.Deleting > 0 || delta.Objects+delta.ReservedObjects > 0
	saves := delta.Used > 0 || delta.Objects > 0
	if !grows && !saves {
		return nil
	}
	levels, err := quotas.Lock(ctx, tx, bucketID)
	if err != nil {
		return err
	}
	if grows {
		if err := levels.Exceeded(); err != nil {
			return err
		}
	}
	if saves {
		return levels.Notice(ctx, tx, bucketID)
	}
	return nil
}

func RemoveFile(ctx context.Context, tx pgx.Tx, bucketID, objectID string, size, deleting int64) error {
	replacing, err := tx.Exec(ctx, `UPDATE upload_reservations SET replaces = NULL, objects = 1 WHERE replaces = $1`, objectID)
	if err != nil {
		return fmt.Errorf("give the place of a file to its replacement: %w", err)
	}
	return AdjustUsage(ctx, tx, bucketID, Usage{Used: -size, Deleting: deleting, Objects: -1, ReservedObjects: replacing.RowsAffected()})
}

func Lock(ctx context.Context, tx pgx.Tx, bucketID string) error {
	var id string
	err := tx.QueryRow(ctx, `SELECT id::text FROM buckets WHERE id = $1 FOR UPDATE`, bucketID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem.NotFound("bucket")
	}
	if err != nil {
		return fmt.Errorf("lock bucket: %w", err)
	}
	return nil
}

func LockAlsoDeleted(ctx context.Context, tx pgx.Tx, orgID, projectID, bucketID string) error {
	err := Lock(ctx, tx, bucketID)
	if !errors.Is(err, problem.NotFound("bucket")) {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO deleted_buckets AS d (id, organization_id, project_id) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET deleting_bytes = d.deleting_bytes`, bucketID, orgID, projectID); err != nil {
		return fmt.Errorf("lock deleted bucket: %w", err)
	}
	return nil
}

func checkVisibility(fields *validate.Fields, v Visibility) {
	if v != Private && v != Public {
		fields.Add("visibility", "must be private or public")
	}
}

func record(ctx context.Context, tx pgx.Tx, action string, grant authz.Grant, bucket Bucket) error {
	metadata := map[string]any{"visibility": bucket.Visibility, "quota_bytes": bucket.Bytes, "quota_objects": bucket.Objects}
	if a := bucket.Attachment; a != nil {
		metadata = map[string]any{"visibility": bucket.Visibility, "endpoint": a.Endpoint, "remote_bucket": a.Bucket, "prefix": a.Prefix}
	}
	return audit.Record(ctx, tx, audit.Entry{
		Action:    action,
		OrgID:     grant.OrgID,
		ProjectID: bucket.ProjectID,
		Resource:  audit.Resource{Type: "bucket", ID: &bucket.ID, Name: bucket.Name},
		Metadata:  metadata,
	})
}
