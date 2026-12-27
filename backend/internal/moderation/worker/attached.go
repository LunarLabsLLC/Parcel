package worker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/background"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	attachedScans    = parallelScans / 2
	maxAttachedBytes = 5 << 30
	minSourceSpeed   = 512 << 10
	sourcePause      = 30 * time.Second

	scanWork = "scan"
)

var errTooSlow = errors.New("the attached storage sends this file too slowly")

func (w *Worker) claimAttached(ctx context.Context) (j job, found bool, err error) {
	err = database.InTx(ctx, w.pool, func(tx pgx.Tx) error {
		if err := background.LockTurns(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT due.id::text, due.bucket_id::text, due.key, due.size, NULL::bytea, due.storage_key, org.id::text, true
			FROM (SELECT DISTINCT organization_id AS id FROM bucket_attachments) org
			LEFT JOIN organization_turns turn ON turn.organization_id = org.id AND turn.work = $1
			CROSS JOIN LATERAL (
				SELECT o.id, o.bucket_id, o.key, o.size, o.storage_key, o.scan_not_before FROM objects o
				WHERE o.organization_id = org.id AND o.moderation_state IN ('pending', 'error') AND o.scan_not_before <= now() AND o.storage_key LIKE '`+attached.KeyPrefix+`%'
				ORDER BY o.scan_not_before LIMIT 1
			) due
			WHERE coalesce(turn.ends_at <= now(), true)
			ORDER BY turn.ends_at NULLS FIRST, due.scan_not_before LIMIT 1`, scanWork)
		if err != nil {
			return err
		}
		if j, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[job]); err != nil {
			return err
		}
		lease := w.scanTime(j) + leaseMargin
		if _, err := tx.Exec(ctx, `UPDATE objects SET scan_attempts = scan_attempts + 1, scan_not_before = now() + $3::interval WHERE id = $1 AND storage_key = $2`,
			j.ObjectID, j.StorageKey, lease); err != nil {
			return err
		}
		j.turn, err = background.TakeTurn(ctx, tx, j.OrgID, scanWork, lease)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return job{}, false, nil
	}
	if err != nil {
		return job{}, false, fmt.Errorf("claim scan of an attached file: %w", err)
	}
	return j, true, nil
}

type steady struct {
	io.ReadCloser
	pause time.Duration
	ends  time.Time
	watch *time.Timer
	end   func() error
}

func (w *Worker) openAttached(ctx context.Context, storageKey string) (io.ReadCloser, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	watch := time.AfterFunc(w.pause, func() { cancel(errTooSlow) })
	end := func() error {
		cause := context.Cause(ctx)
		watch.Stop()
		cancel(nil)
		return cause
	}
	body, err := w.driver.Open(ctx, storageKey, 0, storage.ToEnd)
	if err != nil {
		return nil, errors.Join(err, end())
	}
	return &steady{ReadCloser: body, pause: w.pause, ends: time.Now().Add(w.pause), watch: watch, end: end}, nil
}

func (s *steady) Read(p []byte) (int, error) {
	n, err := s.ReadCloser.Read(p)
	if err != nil && err != io.EOF {
		return n, errors.Join(err, s.end())
	}
	s.ends = s.ends.Add(time.Duration(n) * time.Second / minSourceSpeed)
	if latest := time.Now().Add(s.pause); s.ends.After(latest) {
		s.ends = latest
	}
	s.watch.Reset(time.Until(s.ends))
	return n, err
}

func (s *steady) Close() error {
	_ = s.end()
	return s.ReadCloser.Close()
}
