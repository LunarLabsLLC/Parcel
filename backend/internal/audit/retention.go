package audit

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	retentionUpdate = "instance.audit_retention_update"

	shortestRetention = 30
	longestRetention  = 3650

	shorterWaits     = 7 * 24 * time.Hour
	caseHistoryStays = 30 * 24 * time.Hour

	expiredBatch = 1000
)

type Settings struct {
	RetentionDays    int        `json:"retention_days"`
	DeletionStartsAt *time.Time `json:"deletion_starts_at"`
	ReplacedDays     *int       `json:"replaced_days"`
}

func CurrentSettings(ctx context.Context, db database.Querier) (Settings, error) {
	return readSettings(ctx, db, "")
}

func readSettings(ctx context.Context, db database.Querier, suffix string) (s Settings, err error) {
	if err := db.QueryRow(ctx, `
		SELECT retention_days, CASE WHEN deletion_starts_at > now() THEN deletion_starts_at END,
			CASE WHEN deletion_starts_at > now() THEN replaced_days END
		FROM audit_settings `+suffix).Scan(&s.RetentionDays, &s.DeletionStartsAt, &s.ReplacedDays); err != nil {
		return s, fmt.Errorf("read audit settings: %w", err)
	}
	return s, nil
}

func Change(ctx context.Context, pool *pgxpool.Pool, days int) (after Settings, err error) {
	if days < shortestRetention || days > longestRetention {
		return after, problem.InvalidField("retention_days", fmt.Sprintf("must be from %d to %d", shortestRetention, longestRetention))
	}
	err = database.InTx(ctx, pool, func(tx pgx.Tx) error {
		before, err := readSettings(ctx, tx, "FOR UPDATE")
		if err != nil {
			return err
		}
		if before.RetentionDays == days {
			after = before
			return nil
		}
		if _, err := tx.Exec(ctx, `
			UPDATE audit_settings s SET retention_days = $1, replaced_days = replaced.days, deletion_starts_at = CASE
				WHEN $1 >= replaced.days THEN NULL
				WHEN $1 < s.retention_days THEN now() + $2::interval
				ELSE s.deletion_starts_at END
			FROM (SELECT CASE WHEN deletion_starts_at > now() THEN replaced_days ELSE retention_days END AS days FROM audit_settings) replaced`,
			days, shorterWaits); err != nil {
			return fmt.Errorf("change audit settings: %w", err)
		}
		if after, err = CurrentSettings(ctx, tx); err != nil {
			return err
		}
		return Record(ctx, tx, Entry{
			Action: retentionUpdate, Resource: instanceLog,
			Metadata: map[string]any{"from": before.RetentionDays, "to": days},
		})
	})
	return after, err
}

func DeleteExpired(ctx context.Context, pool *pgxpool.Pool) error {
	for deleted := int64(expiredBatch); deleted == expiredBatch; {
		gone, err := pool.Exec(ctx, `
			DELETE FROM audit_events WHERE id = ANY (ARRAY(
				SELECT e.id FROM audit_events e
				WHERE e.organization_id IS NULL AND e.created_at < now() - make_interval(hours => 24 * (SELECT retention_days FROM audit_settings))
					AND (SELECT coalesce(deletion_starts_at <= now(), true) FROM audit_settings)
					AND e.created_at < now() - make_interval(hours => 24 * CASE e.action WHEN $2 THEN (e.metadata->>'from')::integer ELSE 0 END)
					AND NOT EXISTS (
						SELECT 1 FROM moderation_cases c WHERE c.id = e.resource_id
							AND (c.status IN ('open', 'quarantined') OR c.legal_hold OR (c.detached_at IS NOT NULL AND c.content_deleted_at IS NULL)
								OR c.updated_at > now() - $3::interval OR EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.case_id = c.id)))
				ORDER BY e.organization_id DESC, e.created_at LIMIT $1 FOR UPDATE OF e SKIP LOCKED
			))`, expiredBatch, retentionUpdate, caseHistoryStays)
		if err != nil {
			return fmt.Errorf("delete expired audit events: %w", err)
		}
		deleted = gone.RowsAffected()
	}
	return nil
}
