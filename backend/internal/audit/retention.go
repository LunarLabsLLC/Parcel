package audit

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	retentionUpdate = "instance.audit_retention_update"

	shortestRetention = 30
	longestRetention  = 3650

	expiredBatch = 1000
)

type Settings struct {
	RetentionDays int `json:"retention_days"`
}

func CurrentSettings(ctx context.Context, db database.Querier) (Settings, error) {
	return readSettings(ctx, db, "")
}

func readSettings(ctx context.Context, db database.Querier, suffix string) (s Settings, err error) {
	if err := db.QueryRow(ctx, `SELECT retention_days FROM audit_settings `+suffix).Scan(&s.RetentionDays); err != nil {
		return s, fmt.Errorf("read audit settings: %w", err)
	}
	return s, nil
}

func Change(ctx context.Context, pool *pgxpool.Pool, after Settings) error {
	if after.RetentionDays < shortestRetention || after.RetentionDays > longestRetention {
		return problem.InvalidField("retention_days", fmt.Sprintf("must be from %d to %d", shortestRetention, longestRetention))
	}
	return database.InTx(ctx, pool, func(tx pgx.Tx) error {
		before, err := readSettings(ctx, tx, "FOR UPDATE")
		if err != nil || before == after {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE audit_settings SET retention_days = $1`, after.RetentionDays); err != nil {
			return fmt.Errorf("change audit settings: %w", err)
		}
		return Record(ctx, tx, Entry{
			Action: retentionUpdate, Resource: instanceLog,
			Metadata: map[string]any{"from": before.RetentionDays, "to": after.RetentionDays},
		})
	})
}

func DeleteExpired(ctx context.Context, pool *pgxpool.Pool) error {
	for deleted := int64(expiredBatch); deleted == expiredBatch; {
		gone, err := pool.Exec(ctx, `
			DELETE FROM audit_events WHERE id = ANY (ARRAY(
				SELECT e.id FROM audit_events e
				WHERE e.organization_id IS NULL AND e.created_at < now() - make_interval(days => (SELECT retention_days FROM audit_settings))
					AND e.created_at < now() - make_interval(days => CASE e.action WHEN $2 THEN (e.metadata->>'from')::integer ELSE 0 END)
					AND NOT EXISTS (
						SELECT 1 FROM moderation_cases c WHERE c.id = e.resource_id
							AND (c.status IN ('open', 'quarantined') OR c.legal_hold OR (c.detached_at IS NOT NULL AND c.content_deleted_at IS NULL)))
				ORDER BY e.organization_id DESC, e.created_at LIMIT $1 FOR UPDATE OF e SKIP LOCKED
			))`, expiredBatch, retentionUpdate)
		if err != nil {
			return fmt.Errorf("delete expired audit events: %w", err)
		}
		deleted = gone.RowsAffected()
	}
	return nil
}
