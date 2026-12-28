package access

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	maxRoles           = 50
	maxTeams           = 100
	maxTeamMembers     = 500
	maxServiceAccounts = 100
	maxServiceKeys     = 10
	maxPerProject      = 200
	maxPerHolder       = 200
)

type Service struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

func requireRoom(ctx context.Context, tx pgx.Tx, most int, what, source string, args ...any) error {
	var used int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM `+source, args...).Scan(&used); err != nil {
		return fmt.Errorf("count %s: %w", what, err)
	}
	if used >= most {
		return problem.Conflict("limit_reached", fmt.Sprintf("There can be at most %d %s.", most, what))
	}
	return nil
}

func ownAccess() error {
	return problem.Forbidden("own_access", "Nobody can give themselves access, and a service account cannot change what service accounts may do.")
}

func record(ctx context.Context, tx pgx.Tx, action, orgID, kind, id, name string, metadata map[string]any) error {
	return audit.Record(ctx, tx, audit.Entry{Action: action, OrgID: orgID, Resource: audit.Resource{Type: kind, ID: &id, Name: name}, Metadata: metadata})
}
