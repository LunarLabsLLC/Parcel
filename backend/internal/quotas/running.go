package quotas

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

const (
	endedByOrganization = "organization"
	EndedByInstance     = "instance"

	mostEndedAtOnce = 200

	running = `r.organization_id = $1 AND r.ended_by IS NULL AND r.storing_upload_id IS NULL AND r.expires_at > now()`
)

type RunningProject struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type RunningBucket struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type RunningUpload struct {
	ID            string          `json:"id"`
	Project       *RunningProject `json:"project"`
	Bucket        *RunningBucket  `json:"bucket"`
	Key           *string         `json:"key"`
	PartNumber    *int32          `json:"part_number"`
	HeldBytes     int64           `json:"held_bytes"`
	HeldObjects   int64           `json:"held_objects"`
	ReceivedBytes int64           `json:"received_bytes"`
	StartedAt     time.Time       `json:"started_at"`
	ProgressAt    time.Time       `json:"last_progress_at"`
	SentBy        *audit.Actor    `json:"sent_by"`
	UsedKey       *audit.UsedKey  `json:"used_key"`
}

type Held struct {
	Uploads int64 `json:"uploads"`
	Bytes   int64 `json:"held_bytes"`
	Objects int64 `json:"held_objects"`
}

type Running struct {
	paging.List[RunningUpload]
	Total Held `json:"total"`
}

type EndedUploads struct {
	Ended      []string `json:"ended"`
	NotRunning []string `json:"not_running"`
	Total      Held     `json:"total"`
}

func held(ctx context.Context, db database.Querier, orgID string) (Held, error) {
	var h Held
	if err := db.QueryRow(ctx, `SELECT count(*), coalesce(sum(r.bytes), 0)::bigint, coalesce(sum(r.objects), 0)::bigint FROM upload_reservations r WHERE `+running, orgID).
		Scan(&h.Uploads, &h.Bytes, &h.Objects); err != nil {
		return Held{}, fmt.Errorf("add up running uploads: %w", err)
	}
	return h, nil
}

func (s *Service) Running(ctx context.Context, grant authz.Grant, page paging.Page) (Running, error) {
	after, id, err := afterSize(page)
	if err != nil {
		return Running{}, err
	}
	var out Running
	snapshot := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err = pgx.BeginTxFunc(ctx, s.pool, snapshot, func(tx pgx.Tx) error {
		if out.Total, err = held(ctx, tx, grant.OrgID); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT r.id::text, r.object_key, r.part_number, r.bytes, r.objects, r.received_bytes, r.started_at, r.progress_at, r.sent_by, r.used_key,
				p.id::text, p.slug, p.name, b.id::text, b.name,
				ARRAY(SELECT DISTINCT unnest(a.permissions) FROM project_permissions a WHERE a.organization_id = $1 AND a.project_id = r.project_id AND a.actor_id = $5)
			FROM upload_reservations r LEFT JOIN projects p ON p.id = r.project_id LEFT JOIN buckets b ON b.id = r.bucket_id
			WHERE `+running+` AND ($2::bigint IS NULL OR (r.bytes, r.id) < ($2, $3::uuid))
			ORDER BY r.bytes DESC, r.id DESC LIMIT $4`, grant.OrgID, after, id, page.Limit+1, grant.ActorID())
		if err != nil {
			return fmt.Errorf("list running uploads: %w", err)
		}
		found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RunningUpload, error) {
			var u RunningUpload
			var key string
			var projectID, slug, project, bucketID, bucket *string
			var access authz.Set
			if err := row.Scan(&u.ID, &key, &u.PartNumber, &u.HeldBytes, &u.HeldObjects, &u.ReceivedBytes, &u.StartedAt, &u.ProgressAt, &u.SentBy, &u.UsedKey,
				&projectID, &slug, &project, &bucketID, &bucket, &access); err != nil {
				return u, err
			}
			allowed := grant.WithAccess(access)
			if projectID != nil && allowed.Has(authz.ProjectRead) {
				u.Project = &RunningProject{ID: *projectID, Slug: *slug, Name: *project}
			}
			if bucketID != nil && allowed.Has(authz.BucketRead) {
				u.Bucket = &RunningBucket{ID: *bucketID, Name: *bucket}
			}
			if allowed.Has(authz.ObjectRead) {
				u.Key = &key
			}
			if !grant.Permissions.Has(authz.MemberRead) {
				u.SentBy = nil
			}
			if u.UsedKey != nil && !grant.Permissions.Has(authz.APIKeyRead) {
				u.UsedKey.Prefix, u.UsedKey.Owner = nil, nil
			}
			return u, nil
		})
		if err != nil {
			return fmt.Errorf("read running uploads: %w", err)
		}
		out.List = paging.Cut(found, page.Limit, func(u RunningUpload) sizeCursor {
			return sizeCursor{Bytes: u.HeldBytes, ID: u.ID}
		})
		return nil
	})
	return out, err
}

func (s *Service) RunningIn(ctx context.Context, orgID string) (Held, error) {
	organization, err := s.Organization(ctx, orgID)
	if err != nil {
		return Held{}, err
	}
	return held(ctx, s.pool, organization.ID)
}

func (s *Service) EndRunning(ctx context.Context, grant authz.Grant, ids []string) (EndedUploads, error) {
	var fields validate.Fields
	if len(ids) == 0 || len(ids) > mostEndedAtOnce {
		fields.Add("ids", fmt.Sprintf("must list 1 to %d uploads", mostEndedAtOnce))
	}
	if slices.ContainsFunc(ids, func(id string) bool { return !validate.UUID(id) }) {
		fields.Add("ids", "must hold only IDs of uploads")
	}
	if err := fields.Err(); err != nil {
		return EndedUploads{}, err
	}
	out := EndedUploads{Ended: []string{}, NotRunning: []string{}}
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		uploads, err := end(ctx, tx, grant.OrgID, ids, endedByOrganization)
		if err != nil {
			return err
		}
		for _, u := range uploads {
			out.Ended = append(out.Ended, u.ID)
			out.Total = out.Total.with(u)
			metadata := map[string]any{"bucket": u.BucketName, "bucket_id": u.BucketID, "part_number": u.PartNumber, "held_bytes": u.Bytes, "held_objects": u.Objects,
				"received_bytes": u.Received, "started_at": u.StartedAt, "sent_by": u.SentBy, "sent_with": u.UsedKey}
			if err := audit.Record(ctx, tx, audit.Entry{
				Action: "upload.end", OrgID: grant.OrgID, ProjectID: u.ProjectID, Resource: audit.Resource{Type: "object", Name: u.Key}, Metadata: metadata,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	for _, id := range ids {
		id = strings.ToLower(id)
		if !slices.Contains(out.Ended, id) && !slices.Contains(out.NotRunning, id) {
			out.NotRunning = append(out.NotRunning, id)
		}
	}
	return out, err
}

func (s *Service) EndAllRunning(ctx context.Context, orgID string) (freed Held, err error) {
	organization, err := s.Organization(ctx, orgID)
	if err != nil {
		return Held{}, err
	}
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		uploads, err := end(ctx, tx, organization.ID, nil, EndedByInstance)
		if err != nil || len(uploads) == 0 {
			return err
		}
		for _, u := range uploads {
			freed = freed.with(u)
		}
		event := audit.Entry{
			Action: "organization.uploads_end", Resource: audit.Resource{Type: "organization", ID: &organization.ID, Name: organization.Name},
			Metadata: map[string]any{"uploads": freed.Uploads, "held_bytes": freed.Bytes, "held_objects": freed.Objects},
		}
		if err := audit.Record(ctx, tx, event); err != nil {
			return err
		}
		return audit.TellOwner(ctx, tx, event.Action, organization.ID, "", event.Resource, event.Metadata)
	})
	return freed, err
}

type endedUpload struct {
	ID         string
	ProjectID  string
	BucketID   *string
	BucketName *string
	Key        string
	PartNumber *int32
	Bytes      int64
	Objects    int64
	Received   int64
	StartedAt  time.Time
	SentBy     audit.Actor
	UsedKey    *audit.UsedKey
}

func (h Held) with(u endedUpload) Held {
	return Held{Uploads: h.Uploads + 1, Bytes: h.Bytes + u.Bytes, Objects: h.Objects + u.Objects}
}

func end(ctx context.Context, tx pgx.Tx, orgID string, only []string, by string) ([]endedUpload, error) {
	const chosen = running + ` AND ($2::uuid[] IS NULL OR r.id = ANY ($2))`
	if _, err := tx.Exec(ctx, `
		SELECT 1 FROM buckets WHERE organization_id = $1 AND id IN (SELECT r.bucket_id FROM upload_reservations r WHERE `+chosen+`) ORDER BY id FOR UPDATE`, orgID, only); err != nil {
		return nil, fmt.Errorf("lock the buckets of running uploads: %w", err)
	}
	rows, err := tx.Query(ctx, `
		WITH found AS MATERIALIZED (SELECT r.id FROM upload_reservations r WHERE `+chosen+` ORDER BY r.id FOR UPDATE),
			ended AS (UPDATE upload_reservations r SET ended_by = $3 FROM found WHERE r.id = found.id RETURNING r.*)
		SELECT e.id::text, e.project_id::text, b.id::text, b.name, e.object_key, e.part_number, e.bytes, e.objects, e.received_bytes, e.started_at, e.sent_by, e.used_key
		FROM ended e LEFT JOIN buckets b ON b.id = e.bucket_id ORDER BY e.bytes DESC, e.id`, orgID, only, by)
	if err != nil {
		return nil, fmt.Errorf("end running uploads: %w", err)
	}
	uploads, err := pgx.CollectRows(rows, pgx.RowToStructByPos[endedUpload])
	if err != nil {
		return nil, fmt.Errorf("end running uploads: %w", err)
	}
	return uploads, nil
}

type sizeCursor struct {
	Bytes int64  `json:"b"`
	ID    string `json:"i"`
}

func afterSize(page paging.Page) (after pgtype.Int8, id pgtype.UUID, err error) {
	if page.Cursor == "" {
		return after, id, nil
	}
	var c sizeCursor
	if err := paging.Decode(page.Cursor, &c); err != nil {
		return after, id, err
	}
	if id.Scan(c.ID) != nil {
		return after, id, paging.Malformed()
	}
	return pgtype.Int8{Int64: c.Bytes, Valid: true}, id, nil
}
