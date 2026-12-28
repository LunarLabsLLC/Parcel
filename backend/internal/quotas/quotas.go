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
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/reqctx"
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

func Exceeded() error {
	return problem.New(http.StatusInsufficientStorage, "organization_quota_exceeded",
		"This upload does not fit in the storage quota of the organization. Delete files, or ask the operator of this instance for more.")
}

func (s *Service) Start(ctx context.Context, tx pgx.Tx, orgID string) error {
	if s.newOrganizations == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, `INSERT INTO organization_quotas (organization_id, quota_bytes) VALUES ($1, $2)`, orgID, *s.newOrganizations); err != nil {
		return fmt.Errorf("set quota of new organization: %w", err)
	}
	return nil
}

func Check(ctx context.Context, tx pgx.Tx, orgID string) error {
	var quota, counted int64
	var noticed, state State
	err := tx.QueryRow(ctx, `SELECT quota_bytes, noticed_state FROM organization_quotas WHERE organization_id = $1 FOR UPDATE`, orgID).Scan(&quota, &noticed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("lock quota: %w", err)
	}
	if err := tx.QueryRow(ctx, `SELECT counted, quota_state($2, counted) FROM organization_counted_bytes($1) counted`, orgID, quota).Scan(&counted, &state); err != nil {
		return fmt.Errorf("add up organization: %w", err)
	}
	if counted > quota {
		return Exceeded()
	}
	if state == noticed {
		return nil
	}
	var name string
	if err := tx.QueryRow(ctx, `
		UPDATE organization_quotas q SET noticed_state = $2 FROM organizations o
		WHERE q.organization_id = $1 AND o.id = q.organization_id RETURNING o.name`, orgID, state).Scan(&name); err != nil {
		return fmt.Errorf("note quota state: %w", err)
	}
	if slices.Index(states, state) < slices.Index(states, noticed) {
		return nil
	}
	return audit.Record(reqctx.With(ctx, reqctx.Info{}), tx, audit.Entry{
		Action: "organization.quota_" + string(state), OrgID: orgID, Actor: &audit.Actor{Type: "system", Name: "Parcel"},
		Resource: audit.Resource{Type: "organization", ID: &orgID, Name: name},
		Metadata: map[string]any{"quota_bytes": quota, "counted_bytes": counted},
	})
}
