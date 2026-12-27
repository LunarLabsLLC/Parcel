package background

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	turnLock   = 7230418853
	endTimeout = 5 * time.Second
)

type Turn struct {
	orgID, work, holder string
}

func LockTurns(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, turnLock); err != nil {
		return fmt.Errorf("lock turns: %w", err)
	}
	return nil
}

func TakeTurn(ctx context.Context, tx pgx.Tx, orgID, work string, atMost time.Duration) (Turn, error) {
	turn := Turn{orgID: orgID, work: work}
	err := tx.QueryRow(ctx, `
		INSERT INTO organization_turns (organization_id, work, holder, ends_at) VALUES ($1, $2, gen_random_uuid(), now() + $3::interval)
		ON CONFLICT (organization_id, work) DO UPDATE SET holder = EXCLUDED.holder, ends_at = EXCLUDED.ends_at
		RETURNING holder::text`, orgID, work, atMost).Scan(&turn.holder)
	if err != nil {
		return Turn{}, fmt.Errorf("take turn: %w", err)
	}
	return turn, nil
}

func (t Turn) End(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTimeout)
	defer cancel()
	if _, err := pool.Exec(ctx, `UPDATE organization_turns SET ends_at = now() WHERE organization_id = $1 AND work = $2 AND holder = $3`,
		t.orgID, t.work, t.holder); err != nil {
		return fmt.Errorf("end turn: %w", err)
	}
	return nil
}
