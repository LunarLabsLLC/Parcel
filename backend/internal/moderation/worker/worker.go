package worker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/LunarLabsLLC/Parcel/backend/internal/attached"
	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/background"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

const (
	parallelScans  = 4
	baseScanTime   = 5 * time.Minute
	leaseMargin    = time.Minute
	bytesPerSecond = 10 << 20

	resultSuperseded = "superseded"
)

type Worker struct {
	pool     *pgxpool.Pool
	driver   storage.Driver
	policy   *policy.Store
	scanners []scan.Scanner
	log      *slog.Logger
	results  *prometheus.CounterVec
	pause    time.Duration
}

func New(pool *pgxpool.Pool, driver storage.Driver, store *policy.Store, scanners []scan.Scanner, log *slog.Logger, reg prometheus.Registerer) (*Worker, error) {
	w := &Worker{pool: pool, driver: driver, policy: store, scanners: scanners, log: log, pause: sourcePause, results: prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "parcel_moderation_scans_total",
		Help: "Finished file scans by result.",
	}, []string{"result"})}
	if err := reg.Register(w.results); err != nil {
		return nil, fmt.Errorf("register scan metrics: %w", err)
	}
	return w, nil
}

func (w *Worker) Run(ctx context.Context) {
	background.Loop(ctx, parallelScans, w.policy.Due(), func(worker int) { w.drain(ctx, worker < attachedScans) })
}

func (w *Worker) Drain(ctx context.Context) {
	background.Once(parallelScans, func(worker int) { w.drain(ctx, worker < attachedScans) })
}

func (w *Worker) drain(ctx context.Context, attachedToo bool) {
	if len(w.scanners) == 0 {
		return
	}
	failed, lastFailure := 0, error(nil)
	for ctx.Err() == nil {
		claimed, found, err := w.next(ctx, attachedToo)
		if found {
			w.policy.Wake()
			err = w.process(ctx, claimed)
		}
		if err != nil {
			failed, lastFailure = failed+1, err
		}
		if !found {
			break
		}
	}
	if failed > 0 && ctx.Err() == nil {
		w.log.WarnContext(ctx, "scans failed and will be retried", "count", failed, "last_error", lastFailure)
	}
}

type job struct {
	ObjectID   string
	BucketID   string
	Key        string
	Size       int64
	SHA256     []byte
	StorageKey string
	OrgID      string
	Attached   bool

	turn background.Turn
}

func (w *Worker) scanTime(j job) time.Duration {
	if j.Attached {
		reading := sourcePause + time.Duration(min(j.Size, maxAttachedBytes)/minSourceSpeed)*time.Second
		return baseScanTime + time.Duration(len(w.scanners))*reading
	}
	return baseScanTime + time.Duration(j.Size/bytesPerSecond)*time.Second
}

func (w *Worker) next(ctx context.Context, attachedToo bool) (job, bool, error) {
	if attachedToo {
		if j, found, err := w.claimAttached(ctx); found || err != nil {
			return j, found, err
		}
	}
	return w.claim(ctx)
}

func (w *Worker) claim(ctx context.Context) (job, bool, error) {
	rows, err := w.pool.Query(ctx, `
		UPDATE objects SET scan_attempts = scan_attempts + 1,
			scan_not_before = now() + $1::interval + size / $2::bigint * interval '1 second'
		WHERE id = (
			SELECT id FROM objects WHERE moderation_state IN ('pending', 'error') AND scan_not_before <= now() AND storage_key NOT LIKE '`+attached.KeyPrefix+`%'
			ORDER BY scan_not_before LIMIT 1 FOR UPDATE SKIP LOCKED
		)
		RETURNING id::text, bucket_id::text, key, size, CASE WHEN checksum_type = 'full' THEN checksum_sha256 END, storage_key, organization_id::text, false`,
		baseScanTime+leaseMargin, int64(bytesPerSecond))
	if err != nil {
		return job{}, false, fmt.Errorf("claim scan: %w", err)
	}
	claimed, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[job])
	if errors.Is(err, pgx.ErrNoRows) {
		return job{}, false, nil
	}
	if err != nil {
		return job{}, false, fmt.Errorf("claim scan: %w", err)
	}
	return claimed, true, nil
}

type verdict struct {
	match       *scan.Match
	scanner     string
	tooLarge    string
	hashChecked bool
	failure     error
}

func (w *Worker) scan(ctx context.Context, j job) verdict {
	if j.Attached && j.Size > maxAttachedBytes {
		return verdict{tooLarge: w.scanners[0].Name()}
	}
	ctx, cancel := context.WithTimeout(ctx, w.scanTime(j))
	defer cancel()
	subject := &scan.Subject{Size: j.Size, SHA256: j.SHA256, Open: func(ctx context.Context) (io.ReadCloser, error) {
		if j.Attached {
			return w.openAttached(ctx, j.StorageKey)
		}
		return w.driver.Open(ctx, j.StorageKey, 0, storage.ToEnd)
	}}
	var v verdict
	for _, scanner := range w.scanners {
		match, err := scanner.Scan(ctx, subject)
		v.hashChecked = v.hashChecked || (err == nil && scanner.Finds() == scan.KnownHash)
		switch {
		case match != nil:
			return verdict{match: match, scanner: scanner.Name(), hashChecked: v.hashChecked}
		case errors.Is(err, scan.ErrTooLarge):
			v.tooLarge = scanner.Name()
		case err != nil:
			v.failure = errors.Join(v.failure, fmt.Errorf("%s: %w", scanner.Name(), err))
		}
	}
	return v
}

func (w *Worker) process(ctx context.Context, j job) (err error) {
	if j.Attached {
		defer func() { err = errors.Join(err, j.turn.End(ctx, w.pool)) }()
	}
	v := w.scan(ctx, j)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	result, err := w.settle(ctx, j, v)
	if err != nil {
		return err
	}
	w.results.WithLabelValues(result).Inc()
	if result == string(policy.Failed) {
		return v.failure
	}
	return nil
}

func decide(p policy.Policy, v verdict) (policy.State, *cases.Finding, string) {
	switch {
	case v.match != nil:
		state := policy.Quarantined
		if v.match.Category == scan.Malware && p.MalwareAction == policy.Flag {
			state = policy.Flagged
		}
		return state, &cases.Finding{Scanner: v.scanner, Label: v.match.Label, FoundAt: time.Now()}, v.match.Category
	case v.failure != nil:
		return policy.Failed, nil, ""
	case v.tooLarge != "" && p.OversizeAction == policy.Flag:
		return policy.Flagged, &cases.Finding{Scanner: v.tooLarge, Label: "Too large or too deeply nested to scan", FoundAt: time.Now()}, cases.CategoryUnscannable
	default:
		return policy.Clean, nil, ""
	}
}

func (w *Worker) settle(ctx context.Context, j job, v verdict) (result string, err error) {
	result = resultSuperseded
	err = database.InTx(ctx, w.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, j.BucketID); err != nil {
			if errors.Is(err, problem.NotFound("bucket")) {
				return nil
			}
			return err
		}
		p, err := w.policy.Lock(ctx, tx)
		if err != nil {
			return err
		}
		state, finding, category := decide(p, v)
		var orgID, projectID, bucketName string
		err = tx.QueryRow(ctx, `
			UPDATE objects o SET moderation_state = $3, hash_checked = $4,
				scan_not_before = CASE WHEN $3 = 'error' THEN now() + least(scan_attempts, 10) * interval '1 minute' ELSE scan_not_before END
			FROM buckets b
			WHERE o.id = $1 AND o.storage_key = $2 AND o.moderation_state IN ('pending', 'error') AND b.id = o.bucket_id
			RETURNING o.organization_id::text, b.project_id::text, b.name`, j.ObjectID, j.StorageKey, string(state), v.hashChecked).Scan(&orgID, &projectID, &bucketName)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("store scan result: %w", err)
		}
		result = string(state)
		if finding == nil {
			return nil
		}
		if _, err := cases.Open(ctx, tx, cases.Opening{
			BucketID: j.BucketID, Key: j.Key, Category: category, Source: cases.SourceScanner, Finding: finding,
		}); err != nil {
			return err
		}
		action := "object.flag"
		if state == policy.Quarantined {
			action = "object.quarantine"
		}
		return audit.TellOwner(ctx, tx, action, orgID, projectID, audit.Resource{Type: "object", ID: &j.ObjectID, Name: j.Key},
			map[string]any{"bucket": bucketName, "bucket_id": j.BucketID, "notice": nil})
	})
	return result, err
}
