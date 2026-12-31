package database_test

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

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

func TestNobodysAccessChangesWithTheRolesMigration(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0014")
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO roles (key, name, permissions) VALUES ('owner', 'Owner', '{org:read,member:manage}'), ('viewer', 'Viewer', '{org:read}');
		INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team');
		INSERT INTO users (email, name) VALUES ('olive@example.test', 'Olive'), ('vera@example.test', 'Vera'), ('mallory@example.test', 'Mallory');
		INSERT INTO roles (organization_id, key, name, permissions) SELECT id, 'viewer', 'Lookalike', '{org:read}' FROM organizations;
		INSERT INTO roles (organization_id, key, name, permissions) SELECT id, 'linker', 'Linker', '{org:read,shares.create}' FROM organizations;
		INSERT INTO memberships (organization_id, user_id, role_id) SELECT o.id, u.id, r.id FROM organizations o
			JOIN (VALUES ('olive@example.test', 'Owner'), ('vera@example.test', 'Viewer'), ('mallory@example.test', 'Lookalike')) v (email, role) ON true
			JOIN users u USING (email) JOIN roles r ON r.name = v.role;
		INSERT INTO invitations (organization_id, email, role_id, token_hash, invited_by, expires_at)
			SELECT o.id, 'guest@example.test', r.id, 'hash', u.id, now() + interval '1 day' FROM organizations o, users u, roles r WHERE u.name = 'Olive' AND r.name = 'Linker';
		INSERT INTO api_keys (organization_id, created_by, name, prefix, secret_hash, scopes) SELECT o.id, u.id, 'forever', 'pcl_a', 'hash', '{org:read}' FROM organizations o, users u WHERE u.name = 'Olive'`); err != nil {
		t.Fatal(err)
	}
	access := func() (state string) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), `
			SELECT string_agg(line, E'\n' ORDER BY line) FROM (
				SELECT u.email || ' ' || r.name || ' ' || r.permissions::text AS line FROM memberships m JOIN users u ON u.id = m.user_id JOIN roles r ON r.id = m.role_id
				UNION ALL SELECT i.email || ' ' || r.name || ' ' || i.expires_at FROM invitations i JOIN roles r ON r.id = i.role_id
				UNION ALL SELECT k.name || ' ' || k.scopes::text || ' ' || k.created_by || ' ' || coalesce(k.expires_at::text, 'never') FROM api_keys k
			) lines`).Scan(&state); err != nil {
			t.Fatal(err)
		}
		return state
	}
	before := access()
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	if after := access(); after != before || strings.Count(after, "\n") != 4 {
		t.Errorf("access before:\n%s\nafter:\n%s", before, after)
	}
	var extra, imitations int
	if err := pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM project_permissions),
		(SELECT count(*) FROM roles WHERE organization_id IS NOT NULL AND key IN ('owner', 'admin', 'developer', 'viewer'))`).Scan(&extra, &imitations); err != nil || extra != 0 || imitations != 0 {
		t.Errorf("%d people have access to single projects and %d roles have the key of a built-in role: %v", extra, imitations, err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE roles SET key = 'owner' WHERE name = 'Linker'`); err == nil {
		t.Error("a custom role can have the key of a built-in role")
	}
}

func TestS3KeysOfFormerMembersAreRevoked(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0015")
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO roles (key, name, permissions) VALUES ('viewer', 'Viewer', '{org:read}');
		INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team'), ('other', 'Other', 'team');
		INSERT INTO users (email, name) VALUES ('member@example.test', 'Member'), ('former@example.test', 'Former');
		INSERT INTO memberships (organization_id, user_id, role_id) SELECT o.id, u.id, r.id FROM organizations o, users u, roles r WHERE u.name = 'Member' OR o.slug = 'other';
		INSERT INTO s3_access_keys (organization_id, created_by, name, access_key_id, sealed_secret, scopes)
			SELECT o.id, u.id, u.name || ' of ' || o.slug, o.slug || u.name, 'sealed', '{object:read}' FROM organizations o, users u`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var working string
	if err := pool.QueryRow(t.Context(), `SELECT string_agg(name, ', ' ORDER BY name) FROM s3_access_keys WHERE revoked_at IS NULL`).Scan(&working); err != nil || working != "Former of other, Member of acme, Member of other" {
		t.Errorf("working keys: %s %v", working, err)
	}
}

func TestRolesMadeByHandDoNotStopTheUpgrade(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0014")
	long := strings.Repeat("x", 100)
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team'), ('other', 'Other', 'team')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO roles (organization_id, key, name, permissions, created_at)
		SELECT o.id, v.key, v.name, v.permissions::text[], now() + v.n * interval '1 second' FROM organizations o
		JOIN (VALUES ('acme', 1, 'first', 'Support', '{org:read}'), ('acme', 2, 'second', 'SUPPORT', '{org:read,member:read}'), ('acme', 3, 'third', 'support', '{org:read,audit:read}'),
			('acme', 4, 'long-one', $1, '{org:read}'), ('acme', 5, 'long-two', upper($1), '{org:read,object:read}'),
			('acme', 6, 'project-member', 'Freelancer', '{org:read,project:read}'), ('other', 7, 'project-member', 'Support', '{org:read}')) v (slug, n, key, name, permissions) USING (slug)`, long); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT string_agg(replace(name, left(id::text, 8), '<id>') || ' ' || replace(key, id::text, '<id>') || ' ' || permissions::text, E'\n' ORDER BY created_at) FROM roles`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := strings.Join([]string{
		"Support first {org:read}", "SUPPORT <id> second {org:read,member:read}", "support <id> third {org:read,audit:read}",
		long + " long-one {org:read}", strings.Repeat("X", 91) + " <id> long-two {org:read,object:read}",
		"Freelancer custom-<id> {org:read,project:read}", "Support custom-<id> {org:read}",
	}, "\n"); got != want {
		t.Errorf("roles after the upgrade:\n%s\nwant:\n%s", got, want)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE roles SET key = 'project-member' WHERE key LIKE 'custom-%'`); err == nil {
		t.Error("a custom role can have the key of Project Member")
	}
}

func TestOrganizationsKeepTheirRoomWithTheQuotasMigration(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0017")
	if _, err := pool.Exec(t.Context(), `
		WITH org AS (INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team') RETURNING id),
			project AS (INSERT INTO projects (organization_id, slug, name) SELECT id, 'app', 'App' FROM org RETURNING id, organization_id)
		INSERT INTO buckets (organization_id, project_id, name, visibility, quota_bytes, used_bytes, reserved_bytes, object_count)
		SELECT organization_id, id, name, 'private', 1000, 700, 50, 3 FROM project, unnest(ARRAY['one', 'two']) name`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT concat_ws(' ', (SELECT count(*) FROM organization_quotas WHERE quota_bytes IS NULL AND quota_objects IS NULL), (SELECT count(*) FROM upload_reservations),
			(SELECT string_agg(concat_ws('/', quota_bytes, coalesce(quota_objects, 0), used_bytes, reserved_bytes, object_count, reserved_objects), ' ') FROM buckets))`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "1 0 1000/0/700/50/3/0 1000/0/700/50/3/0"; got != want {
		t.Errorf("after the upgrade: %s, want %s", got, want)
	}
}

func TestTheAuditLogTellsWhoCreatedAnOrganization(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0018")
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO roles (key, name, permissions) VALUES ('owner', 'Owner', '{org:read}'), ('admin', 'Admin', '{org:read}');
		WITH person AS (INSERT INTO users (email, name) VALUES ('olive@example.test', 'Olive'), ('nora@example.test', 'Nora') RETURNING id, name),
			org AS (INSERT INTO organizations (slug, name, kind, personal_user_id)
				SELECT v.slug, v.creator, v.kind, CASE WHEN v.kind = 'personal' THEN p.id END
				FROM (VALUES ('own', 'Olive', 'team'), ('handed', 'Olive', 'team'), ('unknown', 'Pia', 'team'), ('home', 'Olive', 'personal')) v (slug, creator, kind)
				LEFT JOIN person p ON p.name = v.creator RETURNING id, slug, name),
			member AS (INSERT INTO memberships (organization_id, user_id, role_id)
				SELECT o.id, p.id, r.id FROM org o CROSS JOIN person p JOIN roles r ON r.organization_id IS NULL
					AND r.key = CASE WHEN o.slug = 'handed' AND p.name = 'Olive' THEN 'admin' ELSE 'owner' END)
		INSERT INTO audit_events (organization_id, actor_type, actor_id, actor_name, action, resource_type, resource_name)
		SELECT o.id, 'user', p.id, p.name, 'organization.create', 'organization', o.name FROM org o JOIN person p ON p.name = o.name`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT string_agg(concat_ws(' ', o.slug, coalesce(u.name, 'nobody')), ', ' ORDER BY o.slug)
			|| (SELECT string_agg(concat_ws(' ', '', name, organizations_created(id)), '' ORDER BY name) FROM users)
		FROM organizations o LEFT JOIN users u ON u.id = o.created_by`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "handed Olive, home Olive, own Olive, unknown nobody Nora 0 Olive 2"; got != want {
		t.Errorf("after the upgrade: %s, want %s", got, want)
	}
}

func TestUnfinishedUploadsCountAfterTheUpgrade(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0019")
	if _, err := pool.Exec(t.Context(), `
		WITH org AS (INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team'), ('other', 'Other', 'team') RETURNING id, slug),
			quota AS (INSERT INTO organization_quotas (organization_id, quota_bytes) SELECT id, 5000 FROM org WHERE slug = 'acme'),
			project AS (INSERT INTO projects (organization_id, slug, name) SELECT id, 'app', 'App' FROM org RETURNING id, organization_id),
			bucket AS (INSERT INTO buckets (organization_id, project_id, name, visibility)
				SELECT organization_id, id, name, 'private' FROM project, unnest(ARRAY['one', 'two']) name RETURNING id, organization_id, name),
			reservation AS (INSERT INTO upload_reservations (storage_key, organization_id, bucket_id, bytes, expires_at)
				SELECT id::text, organization_id, id, 5, now() FROM bucket)
		INSERT INTO multipart_uploads (organization_id, bucket_id, key, content_type, metadata, storage_key, storage_upload_id, expires_at)
		SELECT organization_id, id, 'a', 'text/plain', '{}', id::text || n, 'x', now() FROM bucket, generate_series(1, 3) n WHERE name = 'one'`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT string_agg(concat_ws(' ', o.slug, b.name, b.reserved_objects, coalesce(q.quota_bytes, 0), (SELECT sum(r.objects) FROM upload_reservations r WHERE r.bucket_id = b.id)), ', ' ORDER BY o.slug, b.name)
		FROM buckets b JOIN organizations o ON o.id = b.organization_id JOIN organization_quotas q ON q.organization_id = o.id`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "acme one 3 5000 0, acme two 0 5000 0, other one 3 0 0, other two 0 0 0"; got != want {
		t.Errorf("after the upgrade: %s, want %s", got, want)
	}
}

func TestPartsUnderWayEndWithTheUpgrade(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0023")
	if _, err := pool.Exec(t.Context(), `
		WITH org AS (INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team') RETURNING id),
			project AS (INSERT INTO projects (organization_id, slug, name) SELECT id, 'app', 'App' FROM org RETURNING id, organization_id),
			bucket AS (INSERT INTO buckets (organization_id, project_id, name, visibility, reserved_bytes, reserved_objects)
				SELECT organization_id, id, name, 'private', bytes, 2 FROM project, (VALUES ('one', 137), ('two', 7)) v (name, bytes) RETURNING id, organization_id, name),
			reservation AS (INSERT INTO upload_reservations (storage_key, organization_id, bucket_id, bytes, objects, expires_at)
				SELECT id::text, organization_id, id, 7, 1, now() FROM bucket)
		INSERT INTO multipart_uploads (organization_id, bucket_id, key, content_type, metadata, storage_key, storage_upload_id, expires_at, pending_bytes)
		SELECT organization_id, id, 'a', 'text/plain', '{}', id::text || n, 'x', now(), n * 10 FROM bucket, generate_series(1, 4) n WHERE name = 'one'`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT string_agg(concat_ws(' ', b.name, b.reserved_bytes, b.reserved_objects, r.bytes, r.objects), ', ' ORDER BY b.name)
		FROM buckets b JOIN upload_reservations r ON r.bucket_id = b.id AND r.project_id = b.project_id`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "one 37 2 7 1, two 7 2 7 1"; got != want {
		t.Errorf("after the upgrade: %s, want %s", got, want)
	}
}

func TestWaitingFilesCountAfterTheUpgrade(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0035")
	if _, err := pool.Exec(t.Context(), `
		WITH org AS (INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team') RETURNING id),
			project AS (INSERT INTO projects (organization_id, slug, name) SELECT id, 'app', 'App' FROM org RETURNING id, organization_id),
			bucket AS (INSERT INTO buckets (organization_id, project_id, name, visibility)
				SELECT organization_id, id, name, 'private' FROM project, unnest(ARRAY['one', 'two', 'three']) name RETURNING id, organization_id, project_id, name),
			reservation AS (INSERT INTO upload_reservations (id, organization_id, project_id, bucket_id, bytes, objects, expires_at)
				SELECT '00000000-0000-0000-0000-00000000000a', organization_id, project_id, id, 5, 1, now() FROM bucket WHERE name = 'one'),
			place AS (SELECT id, organization_id, project_id, name FROM bucket
				UNION ALL SELECT '00000000-0000-0000-0000-000000000001', organization_id, id, 'gone' FROM project),
			waiting AS (INSERT INTO storage_cleanup (storage_key, not_before, bytes, organization_id, project_id, bucket_id, reservation_id)
				SELECT v.storage_key, now(), v.bytes, p.organization_id, p.project_id, p.id, v.reservation::uuid
				FROM (VALUES ('one', 'a', 10, NULL), ('one', 'b', 20, NULL), ('one', 'arriving', 40, '00000000-0000-0000-0000-00000000000a'),
					('one', 'lost', 80, '00000000-0000-0000-0000-00000000000b'), ('two', 'c', 0, NULL), ('gone', 'd', 300, NULL)) v (bucket, storage_key, bytes, reservation)
				JOIN place p ON p.name = v.bucket),
			nameless AS (INSERT INTO storage_cleanup (storage_key, not_before) VALUES ('old', now()))
		INSERT INTO moderation_cases (status, category, source, bucket_id, object_key, organization_id, organization_name, project_id, bucket_name, object_id, size,
			content_type, checksum_sha256, checksum_type, storage_key, detached_at, content_deleted_at)
		SELECT v.status, 'illegal', 'report', p.id, v.key, p.organization_id, 'Acme', p.project_id, p.name, gen_random_uuid(), v.size, 'text/plain', '', 'full', v.key, v.detached, v.deleted
		FROM (VALUES ('one', 'open', 'e', 1000, now(), NULL), ('one', 'removed', 'f', 2000, now(), NULL), ('one', 'open', 'g', 4000, NULL, NULL),
			('one', 'open', 'h', 8000, now(), now()), ('gone', 'open', 'i', 16000, now(), NULL)) v (bucket, status, key, size, detached, deleted)
		JOIN place p ON p.name = v.bucket`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := pool.QueryRow(t.Context(), `
		SELECT concat_ws(', ', (SELECT string_agg(name || ' ' || deleting_bytes, ', ' ORDER BY name) FROM buckets),
			(SELECT string_agg(d.id || ' ' || d.deleting_bytes || CASE WHEN p.organization_id = d.organization_id THEN '' ELSE ' elsewhere' END, ', ')
				FROM deleted_buckets d JOIN projects p ON p.id = d.project_id),
			(SELECT 'all ' || sum(deleting_bytes) FROM counted_buckets), (SELECT count(*) FROM storage_cleanup WHERE reservation_id IS NOT NULL))`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "one 1110, three 0, two 0, 00000000-0000-0000-0000-000000000001 16300, all 17410, 1"; got != want {
		t.Errorf("after the upgrade: %s, want %s", got, want)
	}
}

func TestTheUpgradeCountsAFileThatIsBeingDeleted(t *testing.T) {
	t.Parallel()
	pool := upgradedTo(t, "0035")
	if _, err := pool.Exec(t.Context(), `
		WITH org AS (INSERT INTO organizations (slug, name, kind) VALUES ('acme', 'Acme', 'team') RETURNING id),
			project AS (INSERT INTO projects (organization_id, slug, name) SELECT id, 'app', 'App' FROM org RETURNING id, organization_id)
		INSERT INTO buckets (organization_id, project_id, name, visibility) SELECT organization_id, id, 'files', 'private' FROM project`); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), `SELECT 1 FROM buckets FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	var group errgroup.Group
	group.Go(func() error {
		_, err := database.Migrate(t.Context(), pool)
		return err
	})
	for waits, deadline := false, time.Now().Add(10*time.Second); !waits; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the upgrade did not wait for the bucket")
		}
		if err := pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock')`).Scan(&waits); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.Exec(t.Context(), `
		INSERT INTO storage_cleanup (storage_key, not_before, bytes, organization_id, project_id, bucket_id)
		SELECT 'a', now(), 100, organization_id, project_id, id FROM buckets`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := group.Wait(); err != nil {
		t.Fatal(err)
	}
	var waiting int
	if err := pool.QueryRow(t.Context(), `SELECT deleting_bytes FROM buckets`).Scan(&waiting); err != nil || waiting != 100 {
		t.Errorf("%d bytes are counted, %v", waiting, err)
	}
}

func TestTheServerRemembersItsTrustedEndpointsAfterTheUpgrade(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ events, want string }{
		"nothing listed": {want: `{} true`},
		"listed": {
			events: `INSERT INTO audit_events (organization_id, action, actor_type, actor_name, resource_type, metadata, created_at) VALUES
				(NULL, 'attachments.endpoints_update', 'system', 'Parcel', 'server_config', '{"after": {"endpoints": ["https://old.example.com"], "only_trusted": true}}', now() - interval '2 days'),
				(NULL, 'attachments.endpoints_update', 'system', 'Parcel', 'server_config', '{"after": {"endpoints": ["http://a.internal:9000", "https://b.example.com"], "only_trusted": false}}', now() - interval '1 day'),
				(gen_random_uuid(), 'attachments.endpoints_update', 'user', 'Mallory', 'server_config', '{"after": {"endpoints": ["https://mallory.example.com"], "only_trusted": true}}', now())`,
			want: `{http://a.internal:9000,https://b.example.com} false`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pool := upgradedTo(t, "0037")
			if _, err := pool.Exec(t.Context(), tc.events); err != nil {
				t.Fatal(err)
			}
			if _, err := database.Migrate(t.Context(), pool); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := pool.QueryRow(t.Context(), `SELECT trusted_endpoints::text || ' ' || CASE WHEN only_trusted THEN 'true' ELSE 'false' END FROM attachment_settings`).Scan(&got); err != nil || got != tc.want {
				t.Errorf("settings = %s %v, want %s", got, err, tc.want)
			}
		})
	}
}
