package quotas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/validate"
)

type State string

const (
	NoLimit   State = "no_limit"
	OK        State = "ok"
	NearLimit State = "near_limit"
	Reached   State = "reached"
)

var states = []State{NoLimit, OK, NearLimit, Reached}

type Service struct {
	pool             *pgxpool.Pool
	newOrganizations *int64
}

func New(pool *pgxpool.Pool, newOrganizations int64) *Service {
	s := &Service{pool: pool}
	if newOrganizations > 0 {
		s.newOrganizations = &newOrganizations
	}
	return s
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

func (l Limits) equal(other Limits) bool {
	return same(l.Bytes, other.Bytes) && same(l.Objects, other.Objects)
}

func same(a, b *int64) bool {
	return a == nil && b == nil || a != nil && b != nil && *a == *b
}

type Change struct {
	SetBytes, SetObjects bool
	Limits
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

type level struct {
	Name string
	Limits
	CountedBytes   int64
	CountedObjects int64
}

type Room struct {
	Left     int64
	Exceeded error
}

func exceeded(level string, files bool) error {
	code, refusal := "quota_exceeded", "This upload does not fit in the storage quota of the %s."
	if files {
		code, refusal = "object_quota_exceeded", "The %s has as many files as its quota allows."
	}
	helper := "an owner of the organization"
	if level == "organization" {
		code, helper = "organization_"+code, "the operator of this instance"
	}
	return problem.New(http.StatusInsufficientStorage, code, fmt.Sprintf(refusal+" Delete files, or ask %s for more.", level, helper))
}

func tightest(levels []level, files bool) *Room {
	var least *Room
	for _, l := range levels {
		limit, counted := l.Bytes, l.CountedBytes
		if files {
			limit, counted = l.Objects, l.CountedObjects
		}
		if limit != nil && (least == nil || *limit-counted < least.Left) {
			least = &Room{Left: *limit - counted, Exceeded: exceeded(l.Name, files)}
		}
	}
	return least
}

func levels(ctx context.Context, db database.Querier, bucketID string) ([]level, error) {
	rows, err := db.Query(ctx, `SELECT level, limit_bytes, limit_objects, bytes, objects FROM quota_levels($1)`, bucketID)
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
	return tightest(found, false), len(found) > 0, err
}

func (s *Service) Start(ctx context.Context, tx pgx.Tx, orgID string) error {
	if s.newOrganizations == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE organization_quotas SET quota_bytes = $2 WHERE organization_id = $1`, orgID, *s.newOrganizations); err != nil {
		return fmt.Errorf("set quota of new organization: %w", err)
	}
	return nil
}

func Check(ctx context.Context, tx pgx.Tx, bucketID string) error {
	var orgID string
	var noticed State
	err := tx.QueryRow(ctx, `
		SELECT q.organization_id::text, q.noticed_state FROM organization_quotas q JOIN buckets b ON b.organization_id = q.organization_id
		WHERE b.id = $1 AND num_nonnulls(q.quota_bytes, q.quota_objects) > 0 FOR UPDATE OF q`, bucketID).Scan(&orgID, &noticed)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("lock quota: %w", err)
	}
	found, err := levels(ctx, tx, bucketID)
	if err != nil {
		return err
	}
	for _, files := range []bool{false, true} {
		if room := tightest(found, files); room != nil && room.Left < 0 {
			return room.Exceeded
		}
	}
	if orgID == "" {
		return nil
	}
	return notice(ctx, tx, orgID, noticed, found[len(found)-1])
}

func notice(ctx context.Context, tx pgx.Tx, orgID string, noticed State, l level) error {
	var name string
	var state State
	err := tx.QueryRow(ctx, `
		UPDATE organization_quotas q SET noticed_state = quota_state(q.quota_bytes, $3, q.quota_objects, $4) FROM organizations o
		WHERE q.organization_id = $1 AND o.id = q.organization_id AND quota_state(q.quota_bytes, $3, q.quota_objects, $4) <> $2
		RETURNING o.name, q.noticed_state`, orgID, noticed, l.CountedBytes, l.CountedObjects).Scan(&name, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("note quota state: %w", err)
	}
	if slices.Index(states, state) < slices.Index(states, noticed) {
		return nil
	}
	return audit.Record(reqctx.With(ctx, reqctx.Info{}), tx, audit.Entry{
		Action: "organization.quota_" + string(state), OrgID: orgID, Actor: &audit.Actor{Type: "system", Name: "Parcel"},
		Resource: audit.Resource{Type: "organization", ID: &orgID, Name: name},
		Metadata: map[string]any{"quota_bytes": l.Bytes, "counted_bytes": l.CountedBytes, "quota_objects": l.Objects, "counted_objects": l.CountedObjects},
	})
}
