package database_test

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database/databasetest"
)

func TestMigrateAppliesOnceUnderConcurrency(t *testing.T) {
	t.Parallel()
	pool := databasetest.New(t)
	runs := make([][]string, 4)
	var group errgroup.Group
	for i := range runs {
		group.Go(func() (err error) {
			runs[i], err = database.Migrate(t.Context(), pool)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		t.Fatal(err)
	}
	applied := 0
	for _, names := range runs {
		if len(names) > 0 {
			applied++
		}
	}
	if applied != 1 {
		t.Errorf("%d of %d concurrent starts applied migrations, want 1", applied, len(runs))
	}
}

func TestMigrateRefusesUnsafeHistory(t *testing.T) {
	t.Parallel()
	first := fstest.MapFS{"0001_a.sql": {Data: []byte("CREATE TABLE a (id int)")}}
	for name, tc := range map[string]struct {
		next fstest.MapFS
		want string
	}{
		"edited migration":  {fstest.MapFS{"0001_a.sql": {Data: []byte("CREATE TABLE a (id bigint)")}}, "was changed after it was applied"},
		"newer database":    {fstest.MapFS{}, "does not know"},
		"broken migration":  {fstest.MapFS{"0001_a.sql": first["0001_a.sql"], "0002_b.sql": {Data: []byte("CREATE TABLE b (id int); SELECT nope")}}, "apply migration 0002_b.sql"},
		"unchanged history": {first, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := databasetest.New(t)
			if _, err := database.MigrateFrom(t.Context(), pool, first); err != nil {
				t.Fatal(err)
			}
			_, err := database.MigrateFrom(t.Context(), pool, tc.next)
			if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
				t.Errorf("error = %v, want %q", err, tc.want)
			}
			var leftover bool
			if err := pool.QueryRow(t.Context(), `SELECT to_regclass('b') IS NOT NULL`).Scan(&leftover); err != nil || leftover {
				t.Errorf("failed migration left table b behind: %v %v", leftover, err)
			}
		})
	}
}

func upgradedTo(t *testing.T, version string) *pgxpool.Pool {
	t.Helper()
	pool := databasetest.New(t)
	names, err := fs.Glob(database.Embedded, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	before := fstest.MapFS{}
	for _, name := range names {
		if base := strings.TrimPrefix(name, "migrations/"); base < version {
			body, err := fs.ReadFile(database.Embedded, name)
			if err != nil {
				t.Fatal(err)
			}
			before[base] = &fstest.MapFile{Data: body}
		}
	}
	if _, err := database.MigrateFrom(t.Context(), pool, before); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestPasswordsKeepTheirAge(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0012")
	if _, err := pool.Exec(t.Context(), `
		WITH people AS (
			INSERT INTO users (email, name, password_hash, created_at) VALUES
				('changed@example.test', 'Changed', 'hash', '2026-01-01'), ('first@example.test', 'First', 'hash', '2026-02-01'), ('none@example.test', 'None', NULL, '2026-03-01')
			RETURNING id, email
		)
		INSERT INTO audit_events (action, actor_type, actor_id, actor_name, resource_type, resource_id, resource_name, user_agent, request_id, created_at)
		SELECT 'account.password_change', 'user', id, email, 'account', id, email, '', '', at::timestamptz
		FROM people, unnest(ARRAY['2026-04-01', '2026-05-01']) at WHERE email = 'changed@example.test'`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT string_agg(coalesce(to_char(password_changed_at, 'YYYY-MM-DD'), 'never'), ' ' ORDER BY email) FROM users`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "2026-05-01 2026-02-01 never" {
		t.Errorf("passwords changed at %s", got)
	}
}

func TestTheUpgradeDoesNotReadTheAuditLogForEachAccount(t *testing.T) {
	t.Parallel()
	const accounts, events = 100, 5000
	pool := upgradedTo(t, "0012")
	if _, err := pool.Exec(t.Context(), `
		WITH people AS (
			INSERT INTO users (email, name, password_hash) SELECT n || '@example.test', 'Person', 'hash' FROM generate_series(1, $1::int) n RETURNING id
		), numbered AS (SELECT id, row_number() OVER () AS n FROM people)
		INSERT INTO audit_events (action, actor_type, actor_id, actor_name, resource_type, resource_id)
		SELECT 'account.login', 'user', p.id, 'Person', 'account', p.id FROM generate_series(1, $2::int) e JOIN numbered p ON p.n = e % $1 + 1`,
		accounts, events); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var connections []*pgxpool.Conn
	for range pool.Config().MaxConns {
		c, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		connections = append(connections, c)
		if _, err := c.Exec(t.Context(), `SELECT pg_stat_force_next_flush()`); err != nil {
			t.Fatal(err)
		}
	}
	var read int
	err := connections[0].QueryRow(t.Context(), `SELECT seq_tup_read FROM pg_stat_user_tables WHERE relname = 'audit_events'`).Scan(&read)
	for _, c := range connections {
		c.Release()
	}
	if err != nil || read > 10*events {
		t.Errorf("the upgrade read %d audit events one after another for %d accounts: %v", read, accounts, err)
	}
}
