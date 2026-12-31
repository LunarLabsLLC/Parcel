package httpapi_test

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

const auditSettings = "/admin/audit-settings"

func keeping(days int) object { return object{"retention_days": days} }

func (in *instance) happened(name string, org any, ago string) {
	in.t.Helper()
	in.exec(`INSERT INTO audit_events (organization_id, action, actor_type, actor_name, resource_type, created_at)
		VALUES ($1::uuid, $2, 'user', 'Past', 'test', now() - $3::text::interval)`, org, name, ago)
}

func (in *instance) waited(time string) {
	in.t.Helper()
	in.exec(`UPDATE audit_settings SET deletion_starts_at = deletion_starts_at - $1::text::interval`, time)
}

func (c *client) deletionStartsIn(wait time.Duration, when string) {
	c.in.t.Helper()
	set, log := c.want(200, "GET", auditSettings, nil).value("deletion_starts_at"), c.want(200, "GET", instanceAudit+"?limit=1", nil).value("deletion_starts_at")
	if set != log {
		c.in.t.Errorf("%s: the setting says %v and the log says %v", when, set, log)
	}
	if wait == 0 {
		if set != nil {
			c.in.t.Errorf("%s: something is deleted from %v", when, set)
		}
		return
	}
	text, _ := set.(string)
	at, err := time.Parse(time.RFC3339, text)
	if off := time.Until(at) - wait; err != nil || off.Abs() > time.Minute {
		c.in.t.Errorf("%s: deletion starts at %v, want in %v", when, set, wait)
	}
}

func (in *instance) casesChanged(ago string) {
	in.t.Helper()
	in.exec(`ALTER TABLE moderation_cases DISABLE TRIGGER moderation_cases_advance`)
	in.exec(`UPDATE moderation_cases SET updated_at = now() - $1::text::interval`, ago)
	in.exec(`ALTER TABLE moderation_cases ENABLE TRIGGER moderation_cases_advance`)
}

func (in *instance) left() string {
	in.t.Helper()
	return in.text(`SELECT coalesce(string_agg(action, ' ' ORDER BY action), '') FROM audit_events WHERE actor_name = 'Past'`)
}

func (in *instance) keeps(want, when string) {
	in.t.Helper()
	in.app.Maintain(in.t.Context())
	if got := in.left(); got != want {
		in.t.Errorf("%s: %q is left, want %q", when, got, want)
	}
}

func TestEventsOfTheInstanceAreKeptForAYear(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	if days := admin.want(200, "GET", auditSettings, nil).value("retention_days"); days != 365.0 {
		t.Errorf("a new instance keeps events for %v days", days)
	}
	first := admin.want(200, "GET", instanceAudit+"?limit=1", nil)
	next := admin.want(200, "GET", instanceAudit+"?limit=1&cursor="+first.str("next_cursor"), nil)
	if first.value("retention_days") != 365.0 || next.value("retention_days") != 365.0 {
		t.Errorf("the log says %v and %v days", first.value("retention_days"), next.value("retention_days"))
	}

	admin.deletionStartsIn(0, "a new instance")

	recent := in.count(`SELECT count(*) FROM audit_events`)
	in.happened("a.new", nil, "1 second")
	in.happened("b.inside", nil, "364 days 23 hours")
	in.happened("c.outside", nil, "365 days 1 hour")
	in.happened("d.ancient", nil, "20 years")
	in.happened("e.organization", owner.org, "20 years")
	in.keeps("a.new b.inside e.organization", "after a year")
	if n := in.count(`SELECT count(*) FROM audit_events WHERE actor_name <> 'Past'`); n != recent {
		t.Errorf("%d of %d recent events are left", n, recent)
	}
}

func TestChangingHowLongEventsAreKept(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	says := func(days float64) {
		t.Helper()
		if set, log := admin.want(200, "GET", auditSettings, nil).value("retention_days"), admin.want(200, "GET", instanceAudit+"?limit=1", nil).value("retention_days"); set != days || log != days {
			t.Errorf("the setting is %v and the log says %v, want %v", set, log, days)
		}
	}
	for _, body := range []object{{}, keeping(0), keeping(-1), keeping(29), keeping(3651), {"retention_days": nil}} {
		admin.refused(422, "validation_failed", "PUT", auditSettings, body).refuses("retention_days")
	}
	says(365)
	if got := in.recorded("instance.audit_retention_update"); got != "" {
		t.Errorf("refused changes recorded %s", got)
	}

	in.happened("a.89", nil, "89 days")
	in.happened("b.91", nil, "91 days")
	in.keeps("a.89 b.91", "before the change")
	if days := admin.want(200, "PUT", auditSettings, keeping(90)).value("retention_days"); days != 90.0 {
		t.Errorf("the answer says %v days", days)
	}
	admin.want(200, "PUT", auditSettings, keeping(90))
	says(90)
	in.waited("7 days")
	in.keeps("a.89", "with 90 days")

	admin.want(200, "PUT", auditSettings, keeping(3650))
	in.happened("c.3649", nil, "3649 days")
	in.happened("d.3651", nil, "3651 days")
	in.keeps("a.89 c.3649", "with the longest time")

	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
		VALUES ('account.sessions_revoke', 'user', 'Admin', 'account', $1, now() - interval '29 days 23 hours')`, admin.userID)
	admin.want(200, "PUT", auditSettings, keeping(30))
	in.waited("7 days")
	in.keeps("", "with the shortest time")
	admin.want(200, "GET", twoStep, nil).str("sessions_ended_at")

	by := "user " + admin.userID + " audit_log Audit log of the instance "
	if got, want := in.recorded("instance.audit_retention_update"), by+`{"to": 90, "from": 365}, `+by+`{"to": 3650, "from": 90}, `+by+`{"to": 30, "from": 3650}`; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if n := in.logged(nil, "instance.audit_retention_update"); n != 3 {
		t.Errorf("%d changes are in the log of the instance, want 3", n)
	}
	if _, err := in.pool.Exec(t.Context(), `UPDATE audit_settings SET retention_days = 29`); err == nil {
		t.Error("the database accepts 29 days")
	}
	if _, err := in.pool.Exec(t.Context(), `UPDATE audit_settings SET retention_days = 3651`); err == nil {
		t.Error("the database accepts 3651 days")
	}
	in.exec(`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`)
	in.exec(`CREATE TRIGGER refuse BEFORE INSERT ON audit_events FOR EACH ROW WHEN (NEW.action = 'instance.audit_retention_update') EXECUTE FUNCTION refuse()`)
	admin.refused(500, "internal_error", "PUT", auditSettings, keeping(60))
	says(30)
}

func TestAuditSettingsNameTheLimitThatCancelsDeletion(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	check := func(days int, want any) {
		t.Helper()
		changed := admin.want(200, "PUT", auditSettings, keeping(days))
		before := in.count("SELECT count(*) FROM audit_events")
		current := admin.want(200, "GET", auditSettings, nil)
		if in.count("SELECT count(*) FROM audit_events") != before {
			t.Error("reading the settings wrote an event")
		}
		page := admin.want(200, "GET", instanceAudit+"?limit=1", nil)
		for _, answer := range []response{changed, current, page} {
			if got := answer.value("replaced_days"); got != want {
				t.Errorf("after setting %d days, replaced_days = %v, want %v", days, got, want)
			}
		}
	}
	check(730, nil)
	check(90, 730.0)
	check(30, 730.0)
	check(365, 730.0)
	check(730, nil)
	check(30, 730.0)
	in.waited("7 days")
	check(30, nil)
}

func TestAShorterTimeWaitsSevenDays(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	const week, hour = 7 * 24 * time.Hour, time.Hour
	set := func(days int, wait time.Duration, when string) {
		t.Helper()
		answer := admin.want(200, "PUT", auditSettings, keeping(days))
		admin.deletionStartsIn(wait, when)
		if now := admin.want(200, "GET", auditSettings, nil); answer.value("deletion_starts_at") != now.value("deletion_starts_at") || answer.value("retention_days") != float64(days) {
			t.Errorf("%s: the answer is %s and the setting %s", when, answer.body, now.body)
		}
	}
	admin.refused(400, "malformed_json", "PUT", auditSettings, object{"retention_days": 30, "deletion_starts_at": nil})

	set(30, week, "a shorter time")
	in.happened("a.29", nil, "29 days")
	in.happened("b.31", nil, "31 days")
	in.happened("c.364", nil, "364 days")
	in.happened("d.366", nil, "366 days")
	in.keeps("a.29 b.31 c.364 d.366", "right after a shorter time")
	in.waited("6 days 23 hours")
	set(30, hour, "the same time again")
	set(60, hour, "a longer time that is still shorter than before")
	in.keeps("a.29 b.31 c.364 d.366", "an hour before seven days are over")
	set(365, 0, "the time from before")
	in.keeps("a.29 b.31 c.364", "with the time from before")

	set(200, week, "a shorter time again")
	in.waited("6 days")
	set(30, week, "an even shorter time")
	in.waited("6 days")
	in.keeps("a.29 b.31 c.364", "six days after the last shorter time")
	set(364, 24*hour, "a day less than before both changes")
	set(366, 0, "more than before both changes")
	in.keeps("a.29 b.31 c.364", "with more than before")

	set(30, week, "the shorter time that stays")
	in.waited("7 days")
	admin.deletionStartsIn(0, "after seven days")
	in.keeps("a.29", "after seven days")
	set(60, 0, "a longer time after the deletion")
	set(30, week, "a shorter time after the deletion")
	set(60, 0, "back to the time after the deletion")
}

func TestDaysAreAlwaysTwentyFourHours(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	for _, zone := range []string{"Europe/Berlin", "Australia/Sydney"} {
		in.exec(`ALTER ROLE CURRENT_USER IN DATABASE ` + in.pool.Config().ConnConfig.Database + ` SET timezone = '` + zone + `'`)
		in.pool.Reset()
		days := in.count(`SELECT coalesce(min(d), 0) FROM generate_series(40, 730) d
			WHERE extract(epoch FROM now() - (now() - make_interval(days => d))) <> d * 86400`)
		if days == 0 {
			t.Fatalf("every day in %s has 24 hours", zone)
		}
		in.exec(`UPDATE audit_settings SET retention_days = $1`, days)
		in.happened("a.inside", nil, strconv.Itoa(24*days*60-30)+" minutes")
		in.happened("b.outside", nil, strconv.Itoa(24*days*60+30)+" minutes")
		in.keeps("a.inside", zone)

		in.exec(`UPDATE audit_settings SET retention_days = 30`)
		in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_name, metadata, created_at)
			SELECT 'instance.audit_retention_update', 'user', 'Changed', 'test', name, jsonb_build_object('from', $1::integer, 'to', 30), now() - make_interval(mins => 24 * 60 * $1::integer + minutes)
			FROM (VALUES ('inside', -30), ('outside', 30)) changed (name, minutes)`, days)
		in.keeps("", "with 30 days")
		if got := in.text(`SELECT coalesce(string_agg(resource_name, ' '), '') FROM audit_events WHERE actor_name = 'Changed'`); got != "inside" {
			t.Errorf("%s: of the changes %q is left", zone, got)
		}
		in.exec(`DELETE FROM audit_events WHERE actor_name = 'Changed'`)
	}
}

func TestTheRecordOfAShorterTimeStaysAsLongAsWhatItDeleted(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount().want(200, "PUT", auditSettings, keeping(30))
	in.waited("7 days")
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_name, metadata, created_at)
		SELECT action, 'user', 'Past', 'test', name, metadata::jsonb, now() - ago::interval FROM (VALUES
			('instance.audit_retention_update', 'shorter', '{"from": 365, "to": 30}', '364 days'),
			('instance.audit_retention_update', 'shorter, a year ago', '{"from": 365, "to": 30}', '366 days'),
			('instance.audit_retention_update', 'longer', '{"from": 30, "to": 365}', '31 days'),
			('instance.quota_update', 'quota', '{"from": [75, 90, 100]}', '31 days')) old (action, name, metadata, ago)`)
	in.app.Maintain(t.Context())
	if got := in.text(`SELECT coalesce(string_agg(resource_name, ', '), '') FROM audit_events WHERE actor_name = 'Past'`); got != "shorter" {
		t.Errorf("%q is left", got)
	}
}

func TestTwoChangesAtTheSameMomentAreBothRecorded(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	in.whileLocked(`SELECT 1 FROM audit_settings FOR UPDATE`, nil, func() {
		if r := admin.send("PUT", auditSettings, keeping(90)); r.StatusCode != 200 {
			t.Errorf("change = %d %s", r.StatusCode, r.body)
		}
	}, `UPDATE audit_settings SET retention_days = 200`)
	if got, want := in.recorded("instance.audit_retention_update"), "user "+admin.userID+` audit_log Audit log of the instance {"to": 90, "from": 200}`; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
}

func TestWhoChangesHowLongEventsAreKept(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe := in.firstAccount(), in.register("zoe", nil)
	owner := in.furnished("olive")
	_, adminKey := admin.workspace().key(authz.Set{authz.AuditRead}, nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
	zoe.want(200, "GET", auditSettings, nil)
	in.exec(`UPDATE users SET instance_admin = false WHERE id = $1`, zoe.userID)
	for method, body := range map[string]any{"GET": nil, "PUT": keeping(30)} {
		in.visitor().refused(401, "unauthenticated", method, auditSettings, body)
		owner.refused(403, "instance_admin_required", method, auditSettings, body)
		zoe.refused(403, "instance_admin_required", method, auditSettings, body)
		for _, key := range []string{owner.apiKey, adminKey} {
			in.keyClient(key).refused(403, "session_required", method, auditSettings, body)
		}
		for _, site := range []string{"cross-site", "same-site"} {
			admin.refused(403, "cross_origin_request", method, auditSettings, body, "Sec-Fetch-Site: "+site)
		}
	}
	admin.signedInAgo(10)
	admin.needsSignIn(5, "PUT", auditSettings, keeping(30))
	if days := admin.want(200, "GET", auditSettings, nil).value("retention_days"); days != 365.0 {
		t.Errorf("a refused request set %v days", days)
	}
	admin.signedInAgo(61)
	admin.needsSignIn(60, "GET", auditSettings, nil)
	if n := in.logged(nil, "instance.audit_retention_update"); n != 0 {
		t.Errorf("refused requests recorded %d changes", n)
	}
	admin.signedInAgo(4)
	admin.want(200, "PUT", auditSettings, keeping(30))
}

func (in *instance) watchesDeletions(then string) {
	in.t.Helper()
	in.exec(`CREATE TABLE batches (events bigint, tx bigint)`)
	in.exec(`CREATE FUNCTION note_batch() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN
		INSERT INTO batches SELECT count(*), txid_current() FROM gone HAVING count(*) > 0; ` + then + `; RETURN NULL; END $$`)
	in.exec(`CREATE TRIGGER note_batch AFTER DELETE ON audit_events REFERENCING OLD TABLE AS gone FOR EACH STATEMENT EXECUTE FUNCTION note_batch()`)
}

func (in *instance) manyExpired(events int) {
	in.t.Helper()
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, created_at)
		SELECT 'old', 'user', 'Past', 'test', now() - interval '400 days' - n * interval '1 second' FROM generate_series(1, $1::int) n`, events)
}

func TestALargeCleanupLeavesRoomForEveryoneElse(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	in.manyExpired(2500)
	in.happened("kept", nil, "364 days")
	in.watchesDeletions(`PERFORM pg_advisory_xact_lock(75)`)

	tx, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), `SELECT pg_advisory_xact_lock(75)`); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	var answered atomic.Bool
	group.Go(func() { in.app.Maintain(t.Context()) })
	in.untilBlocked("DELETE FROM audit_events")
	group.Go(func() {
		for _, r := range []struct {
			method, target string
			body           any
		}{
			{"POST", "/auth/login", admin.credentials()}, {"GET", instanceAudit, nil}, {"PUT", auditSettings, keeping(364)}, {"PUT", auditSettings, keeping(365)},
		} {
			if answer := admin.send(r.method, r.target, r.body); answer.StatusCode != 200 {
				t.Errorf("%s %s while events are deleted = %d %s", r.method, r.target, answer.StatusCode, answer.body)
			}
		}
		answered.Store(true)
	})
	in.eventually("a sign-in, a read and a change while events are deleted", answered.Load)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'old'`); n != 2500 {
		t.Errorf("%d old events before the first batch ended", n)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	group.Wait()

	if got := in.left(); got != "kept" {
		t.Errorf("%d events are left", in.count(`SELECT count(*) FROM audit_events WHERE actor_name = 'Past'`))
	}
	if got := in.text(`SELECT string_agg(events::text, ' ' ORDER BY events DESC) || ' in ' || count(DISTINCT tx) FROM batches`); got != "1000 1000 500 in 3" {
		t.Errorf("events were deleted in batches of %s transactions", got)
	}
}

func (in *instance) eventsReadInOrder() int {
	in.t.Helper()
	var held []*pgxpool.Conn
	defer func() {
		for _, c := range held {
			c.Release()
		}
	}()
	for range in.pool.Config().MaxConns {
		c, err := in.pool.Acquire(in.t.Context())
		if err != nil {
			in.t.Fatal(err)
		}
		held = append(held, c)
		if _, err := c.Exec(in.t.Context(), `SELECT pg_stat_force_next_flush()`); err != nil {
			in.t.Fatal(err)
		}
	}
	var read int
	if err := held[0].QueryRow(in.t.Context(), `SELECT seq_tup_read FROM pg_stat_user_tables WHERE relname = 'audit_events'`).Scan(&read); err != nil {
		in.t.Fatal(err)
	}
	return read
}

func TestTheCleanupDoesNotReadEventsThatStay(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, created_at)
		SELECT 'recent', 'user', 'Person', 'test', now() - n * interval '1 minute' FROM generate_series(1, 20000) n`)
	in.happened("old", nil, "400 days")
	in.exec(`ANALYZE audit_events`)
	before := in.eventsReadInOrder()
	in.app.Maintain(t.Context())
	if read := in.eventsReadInOrder() - before; read != 0 {
		t.Errorf("deleting 1 event read %d of 20000 one after another", read)
	}
	if got := in.left(); got != "" {
		t.Errorf("%q is left", got)
	}
}

func TestALongerTimeStopsARunningCleanup(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	in.manyExpired(2500)
	in.watchesDeletions(`UPDATE audit_settings SET retention_days = 3650`)
	in.app.Maintain(t.Context())
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'old'`); n != 1500 {
		t.Errorf("%d events are left after a longer time was set during the first batch, want 1500", n)
	}
}

func TestTwoCleanupsDoNotWaitForEachOther(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	for n := range 3 {
		in.happened("old."+strconv.Itoa(n), nil, "400 days")
	}
	tx, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), `DELETE FROM audit_events WHERE action = 'old.1'`); err != nil {
		t.Fatal(err)
	}
	limited, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	in.app.Maintain(limited)
	if got := in.left(); got != "old.1" {
		t.Errorf("%q is left while another server deletes old.1", got)
	}
}

func TestTheHistoryOfARunningCaseStays(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	id := map[string]string{}
	for _, key := range []string{"dismissed", "held", "open", "quarantined", "removed"} {
		owner.put(key, harmless)
		in.report(owner.publicURL(key), "other")
		id[key] = in.text(`SELECT id::text FROM moderation_cases WHERE object_key = $1`, key)
	}
	for key, action := range map[string]string{"dismissed": "dismiss", "held": "dismiss", "quarantined": "quarantine", "removed": "remove"} {
		admin.act(id[key], object{"action": action})
	}
	admin.act(id["held"], object{"action": "place_hold"})
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
		SELECT object_key, 'user', 'Past', 'moderation_case', id, now() - interval '400 days' FROM moderation_cases`)
	in.casesChanged("31 days")
	in.keeps("held open quarantined removed", "with an old history")
	if history := admin.want(200, "GET", moderated+"/cases/"+id["open"], nil).items("events", "action"); len(history) != 3 {
		t.Errorf("history = %v", history)
	}

	in.exec(`UPDATE moderation_cases SET retain_until = now() - interval '1 second'`)
	in.casesChanged("31 days")
	admin.act(id["open"], object{"action": "dismiss"})
	admin.act(id["held"], object{"action": "release_hold"})
	in.app.Maintain(t.Context())
	in.keeps("held open quarantined removed", "right after the cases ended")
	if history := admin.want(200, "GET", moderated+"/cases/"+id["held"], nil).items("events", "action"); len(history) != 6 {
		t.Errorf("history = %v", history)
	}
	in.casesChanged("29 days 23 hours")
	in.keeps("held open quarantined removed", "in the 30 days after the cases ended")
	in.casesChanged("30 days 1 hour")
	in.keeps("quarantined", "30 days after the cases ended")
}

func TestTheHistoryOfASuspensionStays(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	id := map[string]string{}
	for _, key := range []string{"other", "suspended"} {
		owner.put(key, harmless)
		in.report(owner.publicURL(key), "other")
		id[key] = in.text(`SELECT id::text FROM moderation_cases WHERE object_key = $1`, key)
	}
	admin.act(id["suspended"], object{"action": "suspend_owner"})
	admin.act(id["suspended"], object{"action": "dismiss"})
	admin.act(id["other"], object{"action": "dismiss"})
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
		SELECT object_key, 'user', 'Past', 'moderation_case', id, now() - interval '400 days' FROM moderation_cases`)
	in.casesChanged("31 days")
	in.keeps("suspended", "while the organization is suspended")

	admin.want(204, "DELETE", admin.suspension(owner.org), nil)
	in.keeps("suspended", "right after the suspension was lifted")
	in.casesChanged("31 days")
	in.keeps("", "a month after the suspension was lifted")
}
