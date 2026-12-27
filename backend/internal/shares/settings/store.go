package settings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type View struct {
	Settings  Settings          `json:"settings"`
	Effective Effective         `json:"effective"`
	Sources   map[string]Source `json:"sources"`
	UpdatedAt *time.Time        `json:"updated_at"`
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

type level struct {
	Settings
	at *time.Time
}

type levels [3]level

func depth(projectID, bucketID string) int {
	switch {
	case bucketID != "":
		return 2
	case projectID != "":
		return 1
	}
	return 0
}

func (l levels) effective() Effective {
	return Resolve(l[0].Settings, l[1].Settings).forBucket(l[2].Settings)
}

func (l levels) view(depth int) View {
	e := l.effective()
	return View{Settings: l[depth].Settings, Effective: e, Sources: e.Sources, UpdatedAt: l[depth].at}
}

func load(ctx context.Context, db database.Querier, orgID, projectID, bucketID string) (levels, error) {
	rows, err := db.Query(ctx, `
		SELECT num_nonnulls(s.project_id, s.bucket_id), CASE WHEN $2 = '' OR b.project_id = nullif($2, '')::uuid THEN b.id::text END,
			s.default_expires_in_seconds, s.max_expires_in_seconds, s.visibility, s.require_password, s.naming, s.folder, s.date_pattern,
			s.projects_may_override, s.members_may_override, s.require_revocable_links, s.share_attached_files, s.updated_at
		FROM share_settings s LEFT JOIN buckets b ON b.id = s.default_bucket_id
		WHERE s.organization_id = $1 AND (s.project_id IS NULL OR s.project_id = nullif($2, '')::uuid)
			AND (s.bucket_id IS NULL OR s.bucket_id = nullif($3, '')::uuid)`, orgID, projectID, bucketID)
	if err != nil {
		return levels{}, fmt.Errorf("query sharing settings: %w", err)
	}
	var out levels
	var own int
	var s Settings
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&own, &s.DefaultBucketID, &s.DefaultExpiry, &s.MaxExpiry, &s.Visibility, &s.RequirePassword,
		&s.Naming, &s.Folder, &s.DatePattern, &s.ProjectsMayOverride, &s.MembersMayOverride,
		&s.RevocableOnly, &s.ShareAttachedFiles, &at}, func() error {
		updated := at
		out[own] = level{s, &updated}
		return nil
	})
	if err != nil {
		return levels{}, fmt.Errorf("read sharing settings: %w", err)
	}
	return out, nil
}

func For(ctx context.Context, db database.Querier, orgID, projectID string) (Effective, error) {
	found, err := load(ctx, db, orgID, projectID, "")
	return found.effective(), err
}

func (s *Store) For(ctx context.Context, orgID, projectID string) (Effective, error) {
	return For(ctx, s.pool, orgID, projectID)
}

func (s *Store) LinkRules(ctx context.Context, orgID, projectID, bucketID string) (buckets.LinkRules, error) {
	found, err := load(ctx, s.pool, orgID, projectID, bucketID)
	if err != nil {
		return buckets.LinkRules{}, err
	}
	e := found.effective()
	return buckets.LinkRules{
		AttachedFiles: e.ShareAttachedFiles, Longest: time.Duration(e.longest) * time.Second, RevocableOnly: e.RevocableOnly,
		PasswordsOnly: e.mostOpen() != Public,
	}, nil
}

func (s *Store) Read(ctx context.Context, grant authz.Grant) (View, error) {
	found, err := load(ctx, s.pool, grant.OrgID, grant.ProjectID, grant.BucketID)
	return found.view(depth(grant.ProjectID, grant.BucketID)), err
}

func (s *Store) Update(ctx context.Context, grant authz.Grant, change func(*Settings)) (View, error) {
	var asked Settings
	change(&asked)
	if err := asked.checkLevel(grant.ProjectID != "", grant.BucketID != ""); err != nil {
		return View{}, err
	}
	if err := asked.check(); err != nil {
		return View{}, err
	}
	var view View
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := checkBucket(ctx, tx, grant, asked.DefaultBucketID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO share_settings (organization_id, project_id, bucket_id) VALUES ($1, nullif($2, '')::uuid, nullif($3, '')::uuid)
			ON CONFLICT (organization_id, project_id, bucket_id) DO UPDATE SET updated_at = now()`, grant.OrgID, grant.ProjectID, grant.BucketID); err != nil {
			return fmt.Errorf("lock sharing settings: %w", err)
		}
		found, err := load(ctx, tx, grant.OrgID, grant.ProjectID, grant.BucketID)
		if err != nil {
			return err
		}
		own := depth(grant.ProjectID, grant.BucketID)
		target := &found[own].Settings
		before := *target
		change(target)
		if err := checkUpdate(found[0].Settings, before, *target, grant.ProjectID != ""); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE share_settings SET default_bucket_id = $3, default_expires_in_seconds = $4, max_expires_in_seconds = $5, visibility = $6,
				require_password = $7, naming = $8, folder = $9, date_pattern = $10, projects_may_override = $11, members_may_override = $12,
				require_revocable_links = $13, share_attached_files = $14
			WHERE organization_id = $1 AND project_id IS NOT DISTINCT FROM nullif($2, '')::uuid AND bucket_id IS NOT DISTINCT FROM nullif($15, '')::uuid`,
			grant.OrgID, grant.ProjectID,
			target.DefaultBucketID, target.DefaultExpiry, target.MaxExpiry, target.Visibility, target.RequirePassword, target.Naming,
			target.Folder, target.DatePattern, target.ProjectsMayOverride, target.MembersMayOverride,
			target.RevocableOnly, target.ShareAttachedFiles, grant.BucketID); err != nil {
			return fmt.Errorf("change sharing settings: %w", err)
		}
		view = found.view(own)
		return record(ctx, tx, grant, before, *target)
	})
	return view, err
}

func checkUpdate(organization, before, after Settings, ofProject bool) error {
	var v violations
	result := Resolve(organization, Settings{})
	if ofProject {
		if !result.ProjectsMayOverride {
			for _, own := range []struct {
				field   string
				changed bool
			}{
				{"default_expires_in_seconds", sets(before.DefaultExpiry, after.DefaultExpiry)},
				{"visibility", sets(before.Visibility, after.Visibility)},
				{"naming", sets(before.Naming, after.Naming)},
				{"folder", sets(before.Folder, after.Folder)},
				{"date_pattern", sets(before.DatePattern, after.DatePattern)},
			} {
				if own.changed {
					v.add(own.field, "is decided by the organization")
				}
			}
		}
		if sets(before.MaxExpiry, after.MaxExpiry) {
			v.checkLifetime("max_expires_in_seconds", *after.MaxExpiry, result.MaxExpiry)
		}
		if sets(before.RequirePassword, after.RequirePassword) && result.RequirePassword && !*after.RequirePassword {
			v.add("require_password", "must stay true, because the organization requires it")
		}
		if sets(before.MembersMayOverride, after.MembersMayOverride) && !result.MembersMayOverride && *after.MembersMayOverride {
			v.add("members_may_override", "must stay false, because the organization requires it")
		}
		if sets(before.RevocableOnly, after.RevocableOnly) && result.RevocableOnly && !*after.RevocableOnly {
			v.add("require_revocable_links", "must stay true, because the organization requires it")
		}
		result = Resolve(organization, after)
	}
	if sets(before.DefaultExpiry, after.DefaultExpiry) {
		v.checkLifetime("default_expires_in_seconds", *after.DefaultExpiry, result.MaxExpiry)
	}
	if sets(before.Visibility, after.Visibility) && result.RequirePassword {
		v.checkOpenness("visibility", *after.Visibility, Password)
	}
	return v.err()
}

func sets[T comparable](before, after *T) bool {
	return after != nil && (before == nil || *before != *after)
}

func checkBucket(ctx context.Context, tx pgx.Tx, grant authz.Grant, bucketID *string) error {
	if bucketID == nil {
		return nil
	}
	var id string
	err := tx.QueryRow(ctx, `
		SELECT id::text FROM buckets WHERE organization_id = $1 AND id = $2 AND ($3 = '' OR project_id = nullif($3, '')::uuid) FOR KEY SHARE`,
		grant.OrgID, bucketID, grant.ProjectID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem.InvalidField("default_bucket_id", "is not a bucket in this organization or project")
	}
	if err != nil {
		return fmt.Errorf("check default bucket: %w", err)
	}
	return nil
}

func CheckKeyLifetime(ctx context.Context, db database.Querier, orgID string, projectID *string, lifetime *Lifetime) error {
	if lifetime == nil {
		return nil
	}
	var fields validate.Fields
	checkLifetime(&fields, "share_expires_in_seconds", lifetime)
	if err := fields.Err(); err != nil {
		return err
	}
	var project string
	if projectID != nil {
		project = *projectID
	}
	rules, err := For(ctx, db, orgID, project)
	if err != nil {
		return err
	}
	var v violations
	v.checkLifetime("share_expires_in_seconds", *lifetime, rules.longest)
	return v.err()
}

func record(ctx context.Context, tx pgx.Tx, grant authz.Grant, before, after Settings) error {
	resource := audit.Resource{Type: "organization", ID: &grant.OrgID}
	query := `SELECT name FROM organizations WHERE id = $1`
	switch depth(grant.ProjectID, grant.BucketID) {
	case 1:
		resource = audit.Resource{Type: "project", ID: &grant.ProjectID}
		query = `SELECT name FROM projects WHERE id = $1`
	case 2:
		resource = audit.Resource{Type: "bucket", ID: &grant.BucketID}
		query = `SELECT name FROM buckets WHERE id = $1`
	}
	if err := tx.QueryRow(ctx, query, resource.ID).Scan(&resource.Name); err != nil {
		return fmt.Errorf("name the owner of the sharing settings: %w", err)
	}
	return audit.Record(ctx, tx, audit.Entry{
		Action: "share_settings.update", OrgID: grant.OrgID, ProjectID: grant.ProjectID, Resource: resource,
		Metadata: map[string]any{"before": before, "after": after},
	})
}
