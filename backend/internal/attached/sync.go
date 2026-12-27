package attached

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/objects"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/background"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/problem"
)

const (
	syncInterval  = 15 * time.Minute
	syncLease     = 5 * time.Minute
	maxRunTime    = 4 * time.Minute
	parallelSyncs = 4
	sliceTime     = time.Minute
	maxSyncTime   = 20 * time.Minute
	pageTimeout   = time.Minute
	pageSize      = 1000
	maxObjects    = 1_000_000
	maxPages      = 20_000

	syncWork = "sync"
)

var (
	errSuperseded = errors.New("this run no longer owns the attachment")
	errUnfinished = errors.New("this run used up its time slice")
)

func (s *Service) wake() {
	select {
	case s.due <- struct{}{}:
	default:
	}
}

func (s *Service) Run(ctx context.Context) {
	background.Loop(ctx, parallelSyncs, s.due, func(int) { s.drain(ctx) })
}

func (s *Service) Sync(ctx context.Context) {
	background.Once(parallelSyncs, func(int) { s.drain(ctx) })
}

func (s *Service) drain(ctx context.Context) {
	for ctx.Err() == nil {
		j, found, err := s.claim(ctx)
		if err == nil && !found {
			return
		}
		if err == nil {
			s.wake()
			err = s.run(ctx, j)
		}
		if err != nil {
			if ctx.Err() == nil {
				s.log.ErrorContext(ctx, "sync of an attached bucket failed", "error", err)
			}
			return
		}
	}
}

type position struct {
	After    string        `json:"after"`
	Previous []byte        `json:"previous"`
	Files    int           `json:"files"`
	Skipped  int64         `json:"skipped"`
	Pages    int           `json:"pages"`
	Worked   time.Duration `json:"worked"`
}

type job struct {
	BucketID string
	OrgID    string
	Run      string
	Source
	Sealed []byte
	At     position
	Turn   background.Turn
}

func (s *Service) claim(ctx context.Context) (j job, found bool, err error) {
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := background.LockTurns(ctx, tx); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			UPDATE bucket_attachments SET sync_state = 'syncing', sync_run = gen_random_uuid(), last_error = NULL, sync_not_before = now() + $1::interval,
				found_objects = CASE WHEN sync_state = 'syncing' THEN found_objects ELSE 0 END,
				sync_position = CASE WHEN sync_state = 'syncing' THEN sync_position ELSE '{}' END
			WHERE bucket_id = (
				SELECT due.bucket_id FROM bucket_attachments due
				LEFT JOIN organization_turns turn ON turn.organization_id = due.organization_id AND turn.work = $2
				WHERE due.sync_not_before <= now() AND coalesce(turn.ends_at <= now(), true)
					AND NOT EXISTS (SELECT 1 FROM organization_suspensions s WHERE s.organization_id = due.organization_id)
				ORDER BY turn.ends_at NULLS FIRST, due.sync_not_before LIMIT 1 FOR UPDATE OF due SKIP LOCKED
			)
			RETURNING bucket_id::text, organization_id::text, sync_run::text, endpoint, region, remote_bucket, prefix, path_style, sealed_credentials, sync_position`,
			syncLease, syncWork).
			Scan(&j.BucketID, &j.OrgID, &j.Run, &j.Endpoint, &j.Region, &j.Bucket, &j.Prefix, &j.PathStyle, &j.Sealed, &j.At); err != nil {
			return err
		}
		j.Turn, err = background.TakeTurn(ctx, tx, j.OrgID, syncWork, syncLease)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return job{}, false, nil
	}
	if err != nil {
		return job{}, false, fmt.Errorf("claim attached bucket: %w", err)
	}
	return j, true, nil
}

func (s *Service) run(ctx context.Context, j job) (err error) {
	defer func() { err = errors.Join(err, j.Turn.End(ctx, s.pool)) }()
	ctx, cancel := context.WithTimeout(ctx, maxRunTime)
	defer cancel()
	skipped, err := s.walk(ctx, j)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, errUnfinished) {
		if _, err := s.pool.Exec(ctx, `UPDATE bucket_attachments SET sync_not_before = now() WHERE bucket_id = $1 AND sync_run = $2`, j.BucketID, j.Run); err != nil {
			return fmt.Errorf("pause sync: %w", err)
		}
		return nil
	}
	if errors.Is(err, errSuperseded) || errors.Is(err, problem.NotFound("bucket")) {
		return nil
	}
	state, why := "ready", (*string)(nil)
	if f, unreadable := errors.AsType[failure](err); unreadable {
		text := string(f.reason.public())
		state, why = "failed", &text
		s.log.WarnContext(ctx, "an attached bucket could not be read", "bucket_id", j.BucketID, "endpoint", j.Endpoint, "reason", f.reason)
	} else if err != nil {
		return err
	}
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, j.BucketID); err != nil {
			if errors.Is(err, problem.NotFound("bucket")) {
				return nil
			}
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE buckets SET (used_bytes, object_count) = (SELECT coalesce(sum(size), 0), count(*) FROM objects WHERE bucket_id = $1) WHERE id = $1`, j.BucketID); err != nil {
			return fmt.Errorf("count attached files: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			UPDATE bucket_attachments SET sync_state = $3, last_error = $4, skipped_objects = CASE WHEN $3 = 'ready' THEN $5 ELSE skipped_objects END,
				synced_at = CASE WHEN $3 = 'ready' THEN now() ELSE synced_at END, last_attempt_at = now(), sync_not_before = now() + $6::interval
			WHERE bucket_id = $1 AND sync_run = $2`, j.BucketID, j.Run, state, why, skipped, syncInterval); err != nil {
			return fmt.Errorf("finish sync: %w", err)
		}
		return nil
	})
}

func (s *Service) walk(ctx context.Context, j job) (skipped int64, err error) {
	from, err := s.reconnect(j.BucketID, j.Source, j.Sealed)
	if err != nil {
		return 0, failure{reasonOf(err)}
	}
	at, started := j.At, time.Now()
	worked := at.Worked
	var token *string
	for ; at.Pages < maxPages; at.Pages++ {
		page, cancel := context.WithTimeout(ctx, pageTimeout)
		out, err := from.list(page, query{token: token, after: string(at.Previous), limit: pageSize})
		cancel()
		if err != nil {
			return 0, failure{reasonOf(err)}
		}
		var files []file
		within := span{after: at.After, to: at.After, last: !aws.ToBool(out.IsTruncated), run: j.Run}
		for _, object := range out.Contents {
			f, err := from.decode(out, object)
			if err != nil {
				return 0, err
			}
			previous := string(at.Previous)
			if f.key == "" && previous == "" {
				continue
			}
			if f.key <= previous {
				return 0, failure{unexpected}
			}
			at.Previous = []byte(f.key)
			if !f.indexable() {
				at.Skipped++
				continue
			}
			files = append(files, f)
			within.to = f.key
		}
		if at.Files += len(files); at.Files > maxObjects {
			return 0, failure{tooManyObjects}
		}
		if token = out.NextContinuationToken; !within.last && aws.ToString(token) == "" {
			return 0, failure{unexpected}
		}
		at.After, at.Worked = within.to, worked+time.Since(started)
		refused, err := s.apply(ctx, j.BucketID, within, files, at)
		if err != nil {
			return 0, err
		}
		at.Skipped += refused
		switch {
		case within.last:
			return at.Skipped, nil
		case at.Worked > maxSyncTime:
			return 0, failure{tooSlow}
		case time.Since(started) >= s.slice:
			return 0, errUnfinished
		}
	}
	return 0, failure{unexpected}
}

type span struct {
	after, to  string
	last, only bool
	run        string
}

func (s *Service) apply(ctx context.Context, bucketID string, within span, files []file, at position) (refused int64, err error) {
	queued := false
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		if err := buckets.Lock(ctx, tx, bucketID); err != nil {
			return err
		}
		p, err := s.policy.Lock(ctx, tx)
		if err != nil {
			return err
		}
		count := len(files)
		keys, sizes, etags, times := make([]string, 0, count), make([]int64, 0, count), make([]string, 0, count), make([]time.Time, 0, count)
		types, storageKeys := make([]string, 0, count), make([]string, 0, count)
		refused = 0
		for _, f := range files {
			contentType := objects.ContentTypeOf(f.key)
			if p.CheckDeclaredType(contentType) != nil || p.CheckSize(f.size) != nil {
				refused++
				continue
			}
			keys, sizes, etags, times = append(keys, f.key), append(sizes, f.size), append(etags, f.etag), append(times, f.modified)
			types, storageKeys = append(types, contentType), append(storageKeys, newStorageKey(bucketID))
		}
		if within.run != "" {
			at.Skipped += refused
			at.Pages++
			owned, err := tx.Exec(ctx, `
				UPDATE bucket_attachments SET sync_not_before = now() + $3::interval, found_objects = $4, sync_position = $5 WHERE bucket_id = $1 AND sync_run = $2`,
				bucketID, within.run, syncLease, at.Files, at)
			if err != nil {
				return fmt.Errorf("extend sync: %w", err)
			}
			if owned.RowsAffected() == 0 {
				return errSuperseded
			}
		}
		scanned := p.ScanPrivate || p.ScanPublic
		rows, err := tx.Query(ctx, `
			UPDATE objects o SET size = f.size, etag = f.etag, updated_at = f.modified, storage_key = f.storage_key,
				hash_checked = false, scan_attempts = 0, scan_not_before = now(),
				moderation_state = CASE WHEN o.moderation_state = 'flagged' THEN 'flagged'
					WHEN $7 OR ($8 AND b.visibility = 'public') THEN 'pending' ELSE 'unscanned' END
			FROM objects was, buckets b, unnest($2::text[], $3::bigint[], $4::text[], $5::timestamptz[], $6::text[]) AS f (key, size, etag, modified, storage_key)
			WHERE o.bucket_id = $1 AND b.id = $1 AND was.id = o.id AND o.key = f.key AND o.moderation_state <> 'quarantined'
				AND (o.size, o.etag, o.updated_at) <> (f.size, f.etag, f.modified)
			RETURNING was.storage_key AS before, o.storage_key AS after, o.size`, bucketID, keys, sizes, etags, times, storageKeys, p.ScanPrivate, p.ScanPublic)
		if err != nil {
			return fmt.Errorf("update changed files: %w", err)
		}
		changed, err := pgx.CollectRows(rows, pgx.RowToStructByPos[cases.Replacement])
		if err != nil {
			return fmt.Errorf("update changed files: %w", err)
		}
		if err := cases.Follow(ctx, tx, changed); err != nil {
			return err
		}
		rows, err = tx.Query(ctx, `
			DELETE FROM objects
			WHERE bucket_id = $1 AND moderation_state <> 'quarantined' AND key <> ALL ($6)
				AND CASE WHEN $5 THEN key = $3 ELSE key > $2 AND ($4 OR key <= $3) END
			RETURNING storage_key`, bucketID, within.after, within.to, within.last, within.only, keys)
		if err != nil {
			return fmt.Errorf("forget deleted files: %w", err)
		}
		forgotten, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("forget deleted files: %w", err)
		}
		if err := cases.Lose(ctx, tx, forgotten); err != nil {
			return err
		}
		added, err := tx.Exec(ctx, `
			INSERT INTO objects (organization_id, bucket_id, key, size, content_type, checksum_type, etag, storage_key, updated_at, moderation_state)
			SELECT b.organization_id, b.id, f.key, f.size, f.content_type, 'unknown', f.etag, f.storage_key, f.modified,
				CASE WHEN $8 OR ($9 AND b.visibility = 'public') THEN 'pending' ELSE 'unscanned' END
			FROM buckets b, unnest($2::text[], $3::bigint[], $4::text[], $5::timestamptz[], $6::text[], $7::text[]) AS f (key, size, etag, modified, content_type, storage_key)
			WHERE b.id = $1
			ON CONFLICT (bucket_id, key) DO NOTHING`, bucketID, keys, sizes, etags, times, types, storageKeys, p.ScanPrivate, p.ScanPublic)
		if err != nil {
			return fmt.Errorf("index attached files: %w", err)
		}
		queued = scanned && (added.RowsAffected() > 0 || len(changed) > 0)
		return nil
	})
	if err == nil && queued {
		s.policy.Wake()
	}
	return refused, err
}
