package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

type shelf struct {
	storage.Driver
	arrived chan string
	release chan struct{}
	open    atomic.Int64
}

func (s *shelf) Open(ctx context.Context, key string, _, _ int64) (io.ReadCloser, error) {
	if !strings.HasPrefix(key, "attached/") {
		return io.NopCloser(strings.NewReader("quick")), nil
	}
	s.open.Add(1)
	defer s.open.Add(-1)
	s.arrived <- key
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.release:
		return io.NopCloser(strings.NewReader("slow")), nil
	}
}

type hashes struct{ scan.Scanner }

func (hashes) Name() string                          { return "hash_list" }
func (hashes) Finds() string                         { return scan.KnownHash }
func (hashes) Check(context.Context) (string, error) { return "", nil }
func (hashes) Scan(ctx context.Context, subject *scan.Subject) (*scan.Match, error) {
	_, err := subject.FullSHA256(ctx)
	return nil, err
}

func execute(t *testing.T, pool *pgxpool.Pool, statement string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), statement, args...); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, pool *pgxpool.Pool, query string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func scanning(t *testing.T) (*Worker, *shelf) {
	t.Helper()
	pool := databasetest.New(t)
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	scanners := []scan.Scanner{hashes{}}
	store := policy.NewStore(pool, scanners)
	if err := store.Start(t.Context(), "", false); err != nil {
		t.Fatal(err)
	}
	files := &shelf{arrived: make(chan string, 100), release: make(chan struct{})}
	w, err := New(pool, files, store, scanners, slog.New(slog.DiscardHandler), prometheus.NewRegistry())
	if err != nil {
		t.Fatal(err)
	}
	return w, files
}

func (w *Worker) organization(t *testing.T, slug string) {
	t.Helper()
	execute(t, w.pool, `
		WITH org AS (INSERT INTO organizations (name, slug, kind) VALUES ($1, $1, 'team') RETURNING id),
			project AS (INSERT INTO projects (organization_id, name, slug) SELECT id, 'App', 'app' FROM org RETURNING id, organization_id),
			bucket AS (INSERT INTO buckets (organization_id, project_id, name) SELECT organization_id, id, $1 FROM project RETURNING id, organization_id)
		INSERT INTO bucket_attachments (bucket_id, organization_id, endpoint, region, remote_bucket, prefix, path_style, sealed_credentials, access_key_hint, trusted)
		SELECT id, organization_id, 'https://s3.example.com', 'x', 'x', '', true, '', '', true FROM bucket`, slug)
}

func (w *Worker) file(t *testing.T, slug, key, prefix string, size int64) {
	t.Helper()
	execute(t, w.pool, `
		INSERT INTO objects (organization_id, bucket_id, key, size, content_type, checksum_type, etag, storage_key, moderation_state)
		SELECT organization_id, id, $2, $4, 'text/plain', 'unknown', 'x', $3 || $1 || '/' || $2, 'pending' FROM buckets WHERE name = $1`, slug, key, prefix, size)
}

func (w *Worker) eventually(t *testing.T, query string, want int) {
	t.Helper()
	for range 100 {
		if count(t, w.pool, query) == want {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("%s = %d, want %d", query, count(t, w.pool, query), want)
}

func (w *Worker) start(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		w.Run(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		stop()
		<-done
	})
}

func TestSlowAttachedFilesDoNotStopTheOthers(t *testing.T) {
	t.Parallel()
	w, files := scanning(t)
	for _, slug := range []string{"olive", "nora", "paul", "quinn", "rosa", "sam"} {
		w.organization(t, slug)
		w.file(t, slug, "slow.bin", "attached/", 10)
	}
	w.start(t)
	<-files.arrived
	for _, key := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
		w.file(t, "olive", key, "", 10)
	}
	w.policy.Wake()
	w.eventually(t, `SELECT count(*) FROM objects WHERE key LIKE '%.txt' AND moderation_state = 'clean'`, 4)
	close(files.release)
	w.eventually(t, `SELECT count(*) FROM objects WHERE moderation_state = 'clean'`, 10)
}

func TestAnOrganizationScansOneAttachedFileAtATime(t *testing.T) {
	t.Parallel()
	w, files := scanning(t)
	w.organization(t, "olive")
	for _, key := range []string{"a", "b", "c"} {
		w.file(t, "olive", key, "attached/", 10)
	}
	w.start(t)
	<-files.arrived
	execute(t, w.pool, `UPDATE objects SET storage_key = storage_key || '2', scan_attempts = 0, scan_not_before = now()`)
	for range 20 {
		w.policy.Wake()
		time.Sleep(20 * time.Millisecond)
	}
	if open := files.open.Load(); open != 1 {
		t.Errorf("%d attached files of one organization are read at once", open)
	}
	close(files.release)
	w.eventually(t, `SELECT count(*) FROM objects WHERE moderation_state = 'clean'`, 3)
}

type dripping struct {
	ctx  context.Context
	each time.Duration
	left int
}

func (d *dripping) Read(p []byte) (int, error) {
	select {
	case <-d.ctx.Done():
		return 0, d.ctx.Err()
	case <-time.After(d.each):
	}
	if d.left == 0 {
		return 0, io.EOF
	}
	d.left--
	return copy(p, "x"), nil
}

type drip struct {
	storage.Driver
	each  time.Duration
	bytes int
}

func (d drip) Open(ctx context.Context, _ string, _, _ int64) (io.ReadCloser, error) {
	return io.NopCloser(&dripping{ctx, d.each, d.bytes}), nil
}

func TestSlowSourcesAreGivenUp(t *testing.T) {
	t.Parallel()
	w := &Worker{scanners: []scan.Scanner{hashes{}}, pause: 100 * time.Millisecond, driver: drip{each: 10 * time.Millisecond, bytes: 1000}}
	started := time.Now()
	if v := w.scan(t.Context(), job{Size: 1000, Attached: true}); !errors.Is(v.failure, errTooSlow) || v.hashChecked {
		t.Errorf("a source with 100 bytes per second = %+v", v)
	}
	if took := time.Since(started); took > 5*time.Second {
		t.Errorf("the scan was given up after %s", took)
	}
	w.driver = drip{bytes: 1000}
	if v := w.scan(t.Context(), job{Size: 1000, Attached: true}); v.failure != nil || !v.hashChecked {
		t.Errorf("a quick source = %+v", v)
	}
}

func TestHugeAttachedFilesAreNotRead(t *testing.T) {
	t.Parallel()
	w, files := scanning(t)
	w.organization(t, "olive")
	w.file(t, "olive", "huge.bin", "attached/", maxAttachedBytes+1)
	w.Drain(t.Context())
	if len(files.arrived) != 0 || count(t, w.pool, `SELECT count(*) FROM moderation_cases WHERE category = 'unscannable'`) != 1 ||
		count(t, w.pool, `SELECT count(*) FROM objects WHERE moderation_state = 'flagged' AND NOT hash_checked`) != 1 {
		t.Error("a file above the limit was read or not flagged")
	}
}
