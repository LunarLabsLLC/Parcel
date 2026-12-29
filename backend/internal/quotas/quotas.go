package quotas

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type State string

const (
	NoLimit   State = "no_limit"
	OK        State = "ok"
	NearLimit State = "near_limit"
	Reached   State = "reached"
)

type Standing struct {
	State         State `json:"quota_state"`
	BytesNotice   *int  `json:"bytes_notice_percent"`
	ObjectsNotice *int  `json:"objects_notice_percent"`
}

type Service struct {
	pool     *pgxpool.Pool
	defaults Defaults
	notices  []int32
}

func New(pool *pgxpool.Pool, defaults Defaults, notices []int32) *Service {
	return &Service{pool: pool, defaults: defaults, notices: notices}
}

type Limits struct {
	Bytes   *int64 `json:"quota_bytes"`
	Objects *int64 `json:"quota_objects"`
}

func (l Limits) Validate(fields *validate.Fields) {
	if l.Bytes != nil && *l.Bytes < 1 {
		fields.Add("quota_bytes", "must be a positive number or null")
	}
	if l.Objects != nil && *l.Objects < 1 {
		fields.Add("quota_objects", "must be a positive number or null")
	}
}

func (l Limits) Equal(other Limits) bool {
	return same(l.Bytes, other.Bytes) && same(l.Objects, other.Objects)
}

func same(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

type Change struct {
	SetBytes, SetObjects bool
	Limits
	Expected Limits
}

func (c Change) Outdated(current Limits) bool {
	return c.SetBytes && !same(c.Expected.Bytes, current.Bytes) || c.SetObjects && !same(c.Expected.Objects, current.Objects)
}

func Changed() *problem.Error {
	return problem.Conflict("quota_changed", "This quota changed after you loaded it, so nothing was saved. Look at it again, then decide.")
}

func (c Change) Empty() bool {
	return !c.SetBytes && !c.SetObjects
}

func (c Change) Apply(current Limits) Limits {
	if c.SetBytes {
		current.Bytes = c.Bytes
	}
	if c.SetObjects {
		current.Objects = c.Objects
	}
	return current
}

const (
	bytes   = "bytes"
	objects = "objects"
)

type level struct {
	Name      string
	SubjectID string
	Kind      string
	Quota     int64
	Counted   int64
	Stored    int64
	Reached   int
	Noticed   int
}

func (l level) place() string {
	if l.Name == "instance" {
		return "organization"
	}
	return l.Name
}

type Levels []level

type Room struct {
	Left     int64
	Exceeded error
}

func (l level) exceeded() error {
	code, refusal := "quota_exceeded", "This upload does not fit in the storage quota of the %s."
	if l.Kind == objects {
		code, refusal = "object_quota_exceeded", "The %s has as many files as its quota allows."
	}
	helper := "an owner of the organization"
	if l.Name == "instance" {
		helper = "the operator of this instance"
	}
	if l.Name != "bucket" {
		code = l.place() + "_" + code
	}
	return problem.New(http.StatusInsufficientStorage, code, fmt.Sprintf(refusal+" Delete files, or ask %s for more.", l.place(), helper))
}

func (levels Levels) tightest(kind string) *Room {
	var least *Room
	for _, l := range levels {
		if l.Kind == kind && (least == nil || l.Quota-l.Counted < least.Left) {
			least = &Room{Left: l.Quota - l.Counted, Exceeded: l.exceeded()}
		}
	}
	return least
}

func levels(ctx context.Context, db database.Querier, bucketID string) (Levels, error) {
	rows, err := db.Query(ctx, `
		SELECT l.level, l.subject_id::text, l.kind, l.quota, l.counted, l.stored, coalesce(quota_notice(l.quota, l.stored), 0),
			CASE WHEN n.quota IS NULL THEN -1 WHEN n.quota = l.quota THEN n.percent ELSE 0 END
		FROM quota_levels($1) l LEFT JOIN quota_notices n ON n.subject_id = l.subject_id AND n.kind = l.kind`, bucketID)
	if err != nil {
		return nil, fmt.Errorf("read quotas: %w", err)
	}
	found, err := pgx.CollectRows(rows, pgx.RowToStructByPos[level])
	if err != nil {
		return nil, fmt.Errorf("read quotas: %w", err)
	}
	return found, nil
}

func Storage(ctx context.Context, db database.Querier, bucketID string) (room *Room, limited bool, err error) {
	found, err := levels(ctx, db, bucketID)
	return found.tightest(bytes), len(found) > 0, err
}

func Lock(ctx context.Context, tx pgx.Tx, bucketID string) (Levels, error) {
	if _, err := tx.Exec(ctx, `
		SELECT 1 FROM organization_quotas q
		JOIN buckets b ON b.organization_id = q.organization_id JOIN projects p ON p.id = b.project_id JOIN organization_limits l ON l.organization_id = q.organization_id
		WHERE b.id = $1 AND num_nonnulls(l.limit_bytes, l.limit_objects, p.quota_bytes, p.quota_objects) > 0 FOR UPDATE OF q`, bucketID); err != nil {
		return nil, fmt.Errorf("lock quota: %w", err)
	}
	return levels(ctx, tx, bucketID)
}

func (levels Levels) Exceeded() error {
	for _, kind := range []string{bytes, objects} {
		if room := levels.tightest(kind); room != nil && room.Left < 0 {
			return room.Exceeded
		}
	}
	return nil
}
