package attached

import (
	"cmp"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/policy"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/config"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/egress"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/sealing"
)

func execute(t *testing.T, pool *pgxpool.Pool, statement string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), statement, args...); err != nil {
		t.Fatal(err)
	}
}

func attachments(t *testing.T, organizations, each int, endpoint string) *Service {
	t.Helper()
	pool := databasetest.New(t)
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	vault, err := sealing.New(strings.Repeat("k", 64), "")
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{
		pool: pool, vault: vault, policy: policy.NewStore(pool, nil), anyAddress: egress.NewClient(true), cfg: config.Attachments{TrustedEndpoints: []string{endpoint}},
		log: slog.New(slog.DiscardHandler), slice: sliceTime,
	}
	if err := s.policy.Start(t.Context(), "", false); err != nil {
		t.Fatal(err)
	}
	for org := range organizations {
		var id, project string
		err := pool.QueryRow(t.Context(), `
			WITH org AS (INSERT INTO organizations (name, slug, kind) VALUES ($1, $1, 'team') RETURNING id)
			INSERT INTO projects (organization_id, name, slug) SELECT id, 'App', 'app' FROM org RETURNING organization_id::text, id::text`, fmt.Sprintf("org-%d", org)).Scan(&id, &project)
		if err != nil {
			t.Fatal(err)
		}
		for bucket := range each {
			name := fmt.Sprintf("bucket-%d", bucket)
			var bucketID string
			if err := pool.QueryRow(t.Context(), `INSERT INTO buckets (organization_id, project_id, name) VALUES ($1, $2, $3) RETURNING id::text`, id, project, name).Scan(&bucketID); err != nil {
				t.Fatal(err)
			}
			sealed, err := s.seal(bucketID, Credentials{"x", "x"})
			if err != nil {
				t.Fatal(err)
			}
			execute(t, pool, `
				INSERT INTO bucket_attachments (bucket_id, organization_id, endpoint, region, remote_bucket, prefix, path_style, sealed_credentials, access_key_hint, trusted)
				VALUES ($1, $2, $3, 'us-east-1', $4, 'in/', true, $5, '', true)`, bucketID, id, endpoint, name, sealed)
		}
	}
	return s
}

func TestClaimsOfOneOrganizationDoNotOverlap(t *testing.T) {
	t.Parallel()
	s := attachments(t, 1, 6, "https://s3.example.com")
	for round := range 60 {
		execute(t, s.pool, `UPDATE bucket_attachments SET sync_state = 'pending', sync_run = NULL, sync_not_before = now()`)
		var group sync.WaitGroup
		claimed := make([]bool, parallelSyncs)
		for i := range claimed {
			group.Go(func() {
				var err error
				if _, claimed[i], err = s.claim(t.Context()); err != nil {
					t.Error(err)
				}
			})
		}
		group.Wait()
		running := 0
		for _, one := range claimed {
			if one {
				running++
			}
		}
		if running != 1 {
			t.Fatalf("round %d: %d syncs of one organization at once", round, running)
		}
	}
}

func TestSyncsOfSuspendedOrganizationsWait(t *testing.T) {
	t.Parallel()
	s := attachments(t, 1, 1, "https://s3.example.com")
	execute(t, s.pool, `
		WITH opened AS (INSERT INTO moderation_cases (category, source, bucket_id, object_key) SELECT 'other', 'report', id, 'a.txt' FROM buckets RETURNING id)
		INSERT INTO organization_suspensions (organization_id, case_id, reason) SELECT o.id, c.id, 'abuse' FROM organizations o, opened c`)
	if _, found, err := s.claim(t.Context()); found || err != nil {
		t.Errorf("a bucket of a suspended organization was claimed: %t %v", found, err)
	}
	execute(t, s.pool, `DELETE FROM organization_suspensions`)
	if _, found, err := s.claim(t.Context()); !found || err != nil {
		t.Errorf("after the suspension: %t %v", found, err)
	}
}

type pages struct {
	mu    sync.Mutex
	asked []string
	keys  []string
}

func (p *pages) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.mu.Lock()
	defer p.mu.Unlock()
	q := r.URL.Query()
	after := strings.TrimPrefix(cmp.Or(q.Get("continuation-token"), q.Get("start-after")), "in/")
	p.asked = append(p.asked, r.URL.Path[1:]+">"+after)
	next := slices.IndexFunc(p.keys, func(key string) bool { return key > after })
	fmt.Fprintf(w, "<ListBucketResult><Prefix>in/</Prefix><IsTruncated>%t</IsTruncated><NextContinuationToken>in/%s</NextContinuationToken>", next < len(p.keys)-1, url.QueryEscape(p.keys[next]))
	fmt.Fprintf(w, "<EncodingType>url</EncodingType><Contents><Key>in/%s</Key><LastModified>2026-01-02T03:04:05Z</LastModified><ETag>x</ETag><Size>1</Size></Contents></ListBucketResult>", url.QueryEscape(p.keys[next]))
}

func (p *pages) serve(t *testing.T) string {
	server := httptest.NewServer(p)
	t.Cleanup(server.Close)
	return server.URL
}

func (s *Service) step(t *testing.T) {
	t.Helper()
	j, found, err := s.claim(t.Context())
	if !found || err != nil {
		t.Fatalf("claim = %t %v", found, err)
	}
	if err := s.run(t.Context(), j); err != nil {
		t.Fatal(err)
	}
}

func (s *Service) progress(t *testing.T) string {
	t.Helper()
	return s.text(t, `
		SELECT string_agg(concat_ws(' ', b.name, sync_state, found_objects, skipped_objects, object_count), ', ' ORDER BY b.name)
		FROM bucket_attachments a JOIN buckets b ON b.id = a.bucket_id`)
}

func TestLongSyncsTakeTurns(t *testing.T) {
	t.Parallel()
	source := &pages{keys: []string{"a", "b\x00", "b\xff", "c", "d"}}
	s := attachments(t, 1, 2, source.serve(t))
	s.slice = 0
	for range 10 {
		s.step(t)
	}
	if _, found, err := s.claim(t.Context()); found || err != nil {
		t.Errorf("after the last page = %t %v", found, err)
	}
	var want []string
	for _, after := range []string{"", "a", "b\x00", "b\xff", "c"} {
		want = append(want, "bucket-0>"+after, "bucket-1>"+after)
	}
	slices.Sort(source.asked[:2])
	if slices.Sort(source.asked[2:4]); !slices.Equal(source.asked[:4], want[:4]) || len(source.asked) != 10 {
		t.Errorf("asked %q, want %q", source.asked, want)
	}
	if now := s.progress(t); now != "bucket-0 ready 3 2 3, bucket-1 ready 3 2 3" {
		t.Errorf("after the syncs: %s", now)
	}
}

func TestASyncGoesOnWhereItStopped(t *testing.T) {
	t.Parallel()
	source := &pages{keys: []string{"a", "b", "c"}}
	s := attachments(t, 1, 1, source.serve(t))
	s.slice = 0
	s.step(t)
	s.step(t)
	if now := s.progress(t); now != "bucket-0 syncing 2 0 0" {
		t.Errorf("between two slices: %s", now)
	}
	execute(t, s.pool, `UPDATE bucket_attachments SET sync_state = 'pending', sync_run = NULL`)
	s.step(t)
	if now := s.progress(t); now != "bucket-0 syncing 1 0 0" || source.asked[2] != "bucket-0>" {
		t.Errorf("new credentials go on in the middle: %s, %q", now, source.asked)
	}
	s.step(t)
	s.step(t)
	execute(t, s.pool, `UPDATE bucket_attachments SET sync_not_before = now()`)
	s.step(t)
	if last := source.asked[len(source.asked)-1]; last != "bucket-0>" {
		t.Errorf("the next sync starts at %q", last)
	}

	execute(t, s.pool, `UPDATE bucket_attachments SET sync_position = jsonb_set(sync_position, '{worked}', to_jsonb($1::bigint))`, maxSyncTime)
	s.step(t)
	if now := s.text(t, `SELECT sync_state || ' ' || last_error FROM bucket_attachments`); now != "failed too_slow" {
		t.Errorf("a sync without end: %s", now)
	}
}

func (s *Service) text(t *testing.T, query string) string {
	t.Helper()
	var out string
	if err := s.pool.QueryRow(t.Context(), query).Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out
}
