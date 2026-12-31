package httpapi_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/LunarLabsLLC/Parcel/backend/internal/audit"
	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/cases"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/database"
	"github.com/LunarLabsLLC/Parcel/backend/internal/platform/paging"
)

const instanceAudit = "/admin/audit-events"

func (c *client) auditPages(target string) (events []audit.Event, raw string) {
	c.in.t.Helper()
	for cursor := ""; ; {
		r := c.want(200, "GET", target+cursor, nil)
		var page struct {
			Data       []audit.Event `json:"data"`
			NextCursor *string       `json:"next_cursor"`
		}
		if err := json.Unmarshal(r.body, &page); err != nil {
			c.in.t.Fatal(err)
		}
		events, raw = append(events, page.Data...), raw+string(r.body)
		if page.NextCursor == nil {
			return events, raw
		}
		next := "&cursor=" + *page.NextCursor
		if next == cursor {
			c.in.t.Fatalf("GET %s%s has itself as the next page", target, cursor)
		}
		cursor = next
	}
}

func (c *client) auditNames(target string) string {
	c.in.t.Helper()
	return strings.Join(c.want(200, "GET", target, nil).items("data", "resource.name"), " ")
}

func TestTheInstanceAuditLogIsForAdministrators(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe := in.firstAccount(), in.register("zoe", nil)
	owner := in.furnished("olive")
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
	next := "&cursor=" + zoe.want(200, "GET", instanceAudit+"?limit=1", nil).str("next_cursor")

	_, serviceKey := owner.serviceKey(owner.serviceAccount("Reader", owner.role("admin")), authz.Set{authz.AuditRead}, nil)
	workspace := admin.workspace()
	_, adminKey := workspace.key(authz.Set{authz.AuditRead}, nil)
	in.visitor().refused(401, "unauthenticated", "GET", instanceAudit, nil)
	in.visitor().refused(401, "invalid_api_key", "GET", instanceAudit, nil, "Authorization: Bearer wrong")
	for _, key := range []string{owner.apiKey, serviceKey, adminKey} {
		in.keyClient(key).refused(403, "session_required", "GET", instanceAudit, nil)
	}
	owner.refused(403, "instance_admin_required", "GET", instanceAudit, nil)
	owner.refused(403, "instance_admin_required", "GET", instanceAudit+"?actor_id="+owner.userID, nil)

	in.exec(`UPDATE users SET instance_admin = false WHERE id = $1`, zoe.userID)
	zoe.refused(403, "instance_admin_required", "GET", instanceAudit, nil)
	zoe.refused(403, "instance_admin_required", "GET", instanceAudit+"?limit=1"+next, nil)
	in.exec(`UPDATE users SET instance_admin = true, disabled_at = now() WHERE id = $1`, zoe.userID)
	zoe.refused(401, "unauthenticated", "GET", instanceAudit, nil)

	if r := admin.want(200, "GET", instanceAudit+"?limit=1", nil); r.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q", r.Header.Get("Cache-Control"))
	}
	admin.ages()
	admin.refused(403, "recent_sign_in_required", "GET", instanceAudit, nil)
}

func TestAnotherSiteCannotReadAsAnAdministrator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	for action, target := range map[string]string{"audit.read": instanceAudit + "?action=account.login", "account.look_up": "/admin/accounts?email=" + admin.email} {
		for _, site := range []string{"cross-site", "same-site"} {
			admin.refused(403, "cross_origin_request", "GET", target, nil, "Sec-Fetch-Site: "+site)
		}
		if got := in.recorded(action); got != "" {
			t.Errorf("another site recorded %s = %s", action, got)
		}
		admin.want(200, "GET", target, nil, "Sec-Fetch-Site: none")
		admin.want(200, "GET", target, nil, "Sec-Fetch-Site: same-origin")
		admin.want(200, "GET", target, nil)
		if n := in.logged(nil, action); n != 3 {
			t.Errorf("%d of 3 reads recorded %s", n, action)
		}
	}
}

func TestSearchingTheInstanceAuditLog(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira := in.firstAccount(), in.register("mira", nil)
	owner := in.furnished("olive")
	in.exec(`INSERT INTO audit_events (organization_id, action, actor_type, actor_id, actor_name, resource_type, resource_id, resource_name, created_at)
		SELECT e.org::uuid, e.action, 'user', e.actor::uuid, 'Someone', e.kind, e.about::uuid, e.name, e.at::timestamptz FROM (VALUES
			(NULL, 'account.look_up', $1, 'account', $2, 'first', '2020-01-01T00:00:00Z'),
			(NULL, 'account.look_up_more', $1, 'account', $1, 'second', '2020-01-02T00:00:00Z'),
			(NULL, 'accountxlook', $2, 'probe', $2, 'third', '2020-01-02T00:00:00Z'),
			(NULL, 'other.thing', $2, 'probe', NULL, 'fourth', '2020-01-02T00:00:00Z'),
			($3, 'account.look_up', $1, 'account', $2, 'hidden', '2020-01-02T00:00:00Z'),
			(NULL, 'other.last', $2, 'probe', NULL, 'fifth', '2020-01-03T00:00:00Z')
		) e (org, action, actor, kind, about, name, at)`, admin.userID, mira.userID, owner.org)
	const early = "&until=2021-01-01T00:00:00Z"
	for query, want := range map[string]string{
		"action=account.look_up":                           "first",
		"action_prefix=account.":                           "first second",
		"action_prefix=account.look_up":                    "first second",
		"action_prefix=other":                              "fifth fourth",
		"action_prefix=account_":                           "",
		"action_prefix=%25":                                "",
		"action_prefix=.":                                  "",
		"action_prefix=account.&action=other.thing":        "",
		"actor_id=" + admin.userID:                         "first second",
		"actor_id=" + strings.ToUpper(mira.userID):         "fifth fourth third",
		"actor_id=" + owner.userID:                         "",
		"resource_type=probe":                              "fifth fourth third",
		"resource_id=" + mira.userID:                       "first third",
		"resource_type=account&resource_id=" + mira.userID: "first",
		"since=2020-01-02T00:00:00Z":                       "fifth fourth second third",
		"since=2020-01-02T00:00:00.000001Z":                "fifth",
		"since=2020-01-01T00:00:00Z&actor_id=" + admin.userID + "&action_prefix=account.look_up_": "second",
	} {
		got := strings.Fields(admin.auditNames(instanceAudit + "?" + query + early))
		slices.Sort(got)
		if sorted := strings.Join(got, " "); sorted != want {
			t.Errorf("%s = %q, want %q", query, sorted, want)
		}
	}
	if got := admin.auditNames(instanceAudit + "?action_prefix=account.&until=2020-01-02T00:00:00Z"); got != "first" {
		t.Errorf("until a time = %q", got)
	}

	started := time.Now().UTC().Format(time.RFC3339Nano)
	before := "&until=" + started
	all, _ := admin.auditPages(instanceAudit + "?limit=200" + before)
	for _, limit := range []int{1, 2, 7} {
		walked, _ := admin.auditPages(fmt.Sprintf("%s?limit=%d%s", instanceAudit, limit, before))
		if !slices.EqualFunc(walked, all, func(a, b audit.Event) bool { return a.ID == b.ID }) {
			t.Errorf("pages of %d hold %d events, want %d in the same order", limit, len(walked), len(all))
		}
	}
	if !slices.IsSortedFunc(all, func(a, b audit.Event) int { return b.CreatedAt.Compare(a.CreatedAt) }) {
		t.Error("the newest events are not first")
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE organization_id IS NULL AND created_at < $1`, started); n != len(all) || n < 8 {
		t.Errorf("%d events are listed, %d belong to no organization", len(all), n)
	}

	beyondADay := base64.RawURLEncoding.EncodeToString([]byte(`{"t":"2026-01-01T00:00:00+24:00","i":"` + mira.userID + `"}`))
	for _, log := range []struct {
		reader *client
		target string
	}{{admin, instanceAudit}, {owner.client, owner.within("/audit-events")}} {
		for _, query := range []string{
			"actor_id=me", "resource_id=me", "project_id=me", "since=yesterday", "until=2020-01-01", "since=2026-01-01T00:00:00%2B24:00", "until=2026-01-01T00:00:00-24:00", "limit=0", "limit=201", "cursor=e30", "cursor=" + beyondADay,
			"action=%00", "action_prefix=a%00", "resource_type=%ff", "action=" + strings.Repeat("a", 65), "action_prefix=" + strings.Repeat("a", 65),
		} {
			log.reader.refused(422, "validation_failed", "GET", log.target+"?"+query, nil)
		}
	}
	for query, want := range map[string]string{
		"action_prefix=bucket.": "files", "action_prefix=account.": "hidden", "action_prefix=api_key.&action=bucket.create": "",
	} {
		if got := owner.auditNames(owner.within("/audit-events?" + query)); got != want {
			t.Errorf("in the organization, %s = %q, want %q", query, got, want)
		}
	}
}

func TestReadingTheInstanceAuditLogIsRecorded(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe := in.firstAccount(), in.register("zoe", nil)
	owner := in.furnished("olive")
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)

	owner.refused(403, "instance_admin_required", "GET", instanceAudit, nil)
	in.keyClient(owner.apiKey).refused(403, "session_required", "GET", instanceAudit, nil)
	in.visitor().refused(401, "unauthenticated", "GET", instanceAudit, nil)
	admin.refused(422, "validation_failed", "GET", instanceAudit+"?since=yesterday", nil)
	admin.refused(422, "validation_failed", "GET", instanceAudit+"?project_id="+owner.project, nil).refuses("project_id")
	owner.want(200, "GET", owner.within("/audit-events?action=bucket.create"), nil)
	if got := in.recorded("audit.read"); got != "" {
		t.Fatalf("recorded without a read of the log = %s", got)
	}

	next := admin.want(200, "GET", instanceAudit+"?limit=1", nil).str("next_cursor")
	admin.want(200, "GET", instanceAudit+"?limit=1&action_prefix=account.&cursor="+next, nil)
	reached, _, err := paging.Page{Cursor: next}.After()
	if err != nil {
		t.Fatal(err)
	}
	chosen := *paging.Encode(paging.TimeCursor{At: time.Date(2026, 3, 1, 8, 0, 1, 0, time.UTC), ID: zoe.userID})
	admin.want(200, "GET", instanceAudit+"?limit=1&cursor="+chosen, nil)
	zoe.want(200, "GET", instanceAudit+"?action=account.login&actor_id="+zoe.userID+"&since=2020-01-01T00:00:00Z", nil)
	admin.want(200, "GET", instanceAudit+"?resource_type=account&resource_id="+zoe.userID+"&until=2020-01-01T00:00:00Z", nil)
	read := func(reader *client, filters string, olderThan ...string) string {
		older := ""
		for _, at := range olderThan {
			older = `, "older_than": "` + at + `"`
		}
		return "user " + reader.userID + ` audit_log Audit log of the instance {"filters": {` + filters + `}` + older + `}`
	}
	want := strings.Join([]string{
		read(admin, ""), read(admin, `"action_prefix": "account."`, reached.Time.Format(time.RFC3339Nano)), read(admin, "", "2026-03-01T08:00:01Z"),
		read(zoe, `"since": "2020-01-01T00:00:00Z", "action": "account.login", "actor_id": "`+zoe.userID+`"`),
		read(admin, `"until": "2020-01-01T00:00:00Z", "resource_id": "`+zoe.userID+`", "resource_type": "account"`),
	}, ", ")
	if got := in.recorded("audit.read"); got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if n := in.logged(nil, "audit.read"); n != 5 {
		t.Errorf("%d reads are in the log of the instance, want 5", n)
	}

	reads := zoe.want(200, "GET", instanceAudit+"?action=audit.read", nil)
	if got := strings.Join(reads.items("data", "actor.name"), " "); got != "admin zoe admin admin admin" {
		t.Errorf("the log says that %q read it", got)
	}
	if slices.Contains(reads.items("data", "ip"), "") {
		t.Error("a read has no address")
	}

	in.exec(`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`)
	in.exec(`CREATE TRIGGER refuse BEFORE INSERT ON audit_events FOR EACH ROW WHEN (NEW.action = 'audit.read') EXECUTE FUNCTION refuse()`)
	if r := admin.refused(500, "internal_error", "GET", instanceAudit, nil); strings.Contains(string(r.body), zoe.email) {
		t.Error("a read that cannot be recorded shows events")
	}
}

func TestEveryEventOfTheInstance(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin, attestable, trusting("https://s3.example.com"))
	private := map[string]string{
		"the password": secret, "the new password": newSecret, "the setup token": setupToken, "the secret key": in.env["PARCEL_SECRET_KEY"],
		"the client secret": openidtest.ClientSecret, "a wrong client secret": "mistyped-client-secret",
	}

	zoe := in.register("zoe", nil)
	mira := in.register("mira", nil)
	passkey := mira.addsPasskey()
	app := mira.setsUpApp()
	private["the key of the app"] = app.key
	fresh := mira.want(200, "POST", recoveryCodes, nil).items("recovery_codes", "")
	for i, code := range slices.Concat(passkey.codes, fresh) {
		private[fmt.Sprintf("recovery code %d", i)] = code
	}
	guesser := app.reachesSecondStep()
	for range 5 {
		guesser.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
	}
	mira.want(200, "DELETE", authenticatorApp, nil)
	mira.want(200, "DELETE", "/me/passkeys/"+passkey.id, nil)
	mira.arrives(idp.as("subject-mira", mira.email, true).Authorize(t, mira.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url")))
	mira.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	mira.want(200, "DELETE", "/me/sessions", nil)
	mira.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": newSecret})
	mira.want(200, "POST", "/auth/login", ending(object{"email": mira.email, "password": newSecret}))
	idp.registers("noor")
	returning := in.visitor()
	returning.wantStep("signed_in", idp.signIn(returning))

	admin.want(200, "GET", "/admin/accounts?email="+mira.email, nil)
	admin.want(200, "GET", "/admin/accounts?email=nobody@example.test", nil)
	admin.want(200, "PUT", "/admin/accounts/"+mira.userID+"/organization-limit", object{"organization_limit": 2})
	admin.want(200, "DELETE", "/admin/accounts/"+mira.userID+"/sessions", nil)
	admin.makes(mira, true)
	admin.makes(mira, false)
	private["a used invitation"] = second(admin.invitesPerson("kai@example.test"))
	in.visitor().registersWith(private["a used invitation"])
	revoked, link := admin.invitesPerson("ivo@example.test")
	private["a revoked invitation"] = link
	admin.want(204, "DELETE", instanceInvitations+"/"+revoked, nil)
	idp.as("subject-zoe", zoe.email, true).joins(zoe)
	coded := zoe.setsUpApp()
	coded.entersWith("authenticator_app", coded.fresh())
	admin.want(204, "DELETE", "/admin/accounts/"+zoe.userID+"/two-step", nil)
	private["a cancelled link"] = admin.recovers(zoe)
	admin.want(204, "DELETE", recoveryLink(zoe.userID), nil)
	private["an expired link"] = admin.recovers(zoe)
	in.exec(`UPDATE recovery_links SET expires_at = now()`)
	private["a used link"] = admin.recovers(zoe)
	in.visitor().want(204, "POST", useRecovery, recovering(private["a used link"], newSecret))
	private["the password after a link"] = "chosen by zoe after the link"
	zoe.wantStep("signed_in", idp.as("subject-zoe", zoe.email, true).signIn(zoe))
	zoe.want(204, "POST", "/me/password", object{"new_password": private["the password after a link"]})
	for _, link := range []string{"a cancelled link", "an expired link", "a used link"} {
		private["the start of "+link], private["the end of "+link] = private[link][:16], private[link][16:]
	}

	connection := object{"kind": "oidc", "issuer": idp.Issuer, "client_id": openidtest.ClientID, "client_secret": "mistyped-client-secret"}
	admin.want(200, "POST", identityProviders+"/test", connection)
	admin.want(200, "POST", identityProviders+"/"+idp.id+"/test", nil)
	admin.want(200, "PATCH", identityProviders+"/"+idp.id, object{"name": "Company", "client_secret": "rotated-client-secret"})
	private["the rotated client secret"] = "rotated-client-secret"
	admin.want(204, "DELETE", identityProviders+"/"+idp.id, nil)

	owner := in.tenant("olive")
	_, private["an API key"] = owner.key(authz.Set{authz.ObjectRead}, nil)
	private["an S3 secret"] = owner.s3(authz.S3Scopes, nil, nil).secret
	owner.publish()
	for _, key := range []string{"dismissed", "changed", "kept", "removed", "suspended"} {
		owner.put(key, harmless)
	}
	admin.want(200, "PUT", "/admin/organizations/"+owner.org+"/quota", quotaChange(limits{}, limits{bytes: 1 << 40}))
	in.exec(`UPDATE buckets SET used_bytes = 7 WHERE id = $1`, owner.bucket)
	admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil)
	upload := owner.hold(owner.file("running"), 5000, 4096)
	in.eventually("an upload is running", func() bool { return in.count(`SELECT count(*) FROM upload_reservations`) == 1 })
	admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/running-uploads/end", nil)
	_ = upload.body.Close()

	caseOf := func(key string) string {
		in.report(owner.publicURL(key), "other")
		return in.text(`SELECT id::text FROM moderation_cases WHERE object_key = $1`, key)
	}
	admin.act(caseOf("dismissed"), object{"action": "dismiss"})
	admin.act(caseOf("removed"), object{"action": "remove"})
	kept := caseOf("kept")
	for _, action := range []string{"place_hold", "release_hold", "quarantine"} {
		admin.act(kept, object{"action": action, "note": "checked"})
	}
	caseOf("changed")
	stored := in.text(`SELECT storage_key FROM moderation_cases WHERE object_key = 'changed'`)
	if err := database.InTx(t.Context(), in.pool, func(tx pgx.Tx) error {
		return cases.Follow(t.Context(), tx, []cases.Replacement{{Before: stored, After: stored + "-2", Size: 5}})
	}); err != nil {
		t.Fatal(err)
	}
	admin.act(caseOf("suspended"), object{"action": "suspend_owner", "disable_accounts": true, "owner_notice": "Write to us."})
	admin.want(204, "DELETE", admin.suspension(owner.org), nil)
	admin.setPolicy(object{"hash_scan_attestation": object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}})
	admin.setPolicy(object{"hash_scan_attestation": nil})
	admin.want(200, "PUT", auditSettings, keeping(90))
	in.boot("PARCEL_QUOTA_NOTICE_PERCENTAGES=95,60", "PARCEL_CLAMAV_ADDR="+clamavtest.Start(t).Addr)
	owner.want(200, "POST", "/auth/login", owner.credentials())
	owner.put("infected", clamavtest.Marker)
	in.scan()
	for _, c := range []*client{admin, zoe, mira, owner.client} {
		private["the session of "+c.email] = c.cookie("parcel_session")
	}

	next := admin.want(200, "GET", instanceAudit+"?action_prefix=account.&since=2020-01-01T00:00:00Z&limit=1", nil).str("next_cursor")
	admin.want(200, "GET", instanceAudit+"?cursor="+next, nil)
	events, raw := admin.auditPages(instanceAudit + "?limit=200")
	for _, e := range events {
		if in.count(`SELECT count(*) FROM audit_events WHERE id = $1 AND organization_id IS NULL AND project_id IS NULL`, e.ID) != 1 || e.ProjectID != nil {
			t.Errorf("%s belongs to an organization", e.Action)
		}
		if e.Actor.Name == "" || e.Resource.Name == "" && e.Action != "account.look_up" {
			t.Errorf("%s cannot be shown: %+v %+v", e.Action, e.Actor, e.Resource)
		}
		if (e.Actor.Type == "user") != (e.IP != nil) && e.Action != "account.two_step_wait" {
			t.Errorf("%s by %s has the address %v", e.Action, e.Actor.Type, e.IP)
		}
	}
	told, rawTold := owner.auditPages(owner.within("/audit-events?limit=200"))
	told = slices.DeleteFunc(told, func(e audit.Event) bool { return e.Actor.Name != "Instance operator" })
	if strings.Contains(rawTold, admin.userID) || strings.Contains(rawTold, `"checked"`) {
		t.Error("the organization reads who decided, or the note")
	}

	raw += rawTold + in.text(`SELECT string_agg(e::text, ' ') FROM audit_events e`)
	for what, value := range private {
		if len(value) < 8 {
			t.Fatalf("%s is %q", what, value)
		}
		if strings.Contains(raw, value) {
			t.Errorf("the audit log holds %s", what)
		}
	}

	stable := strings.NewReplacer(idp.Issuer, "<issuer>")
	got := append(payloads(t, "instance", events, stable), payloads(t, "organization", told, stable)...)
	raw2, err := os.ReadFile("testdata/instance-audit.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSpace(string(raw2)), "\n")
	for _, line := range got {
		if !slices.Contains(want, line) {
			t.Errorf("not in testdata/instance-audit.txt: %s", line)
		}
	}
	for _, line := range want {
		if !slices.Contains(got, line) {
			t.Errorf("no longer recorded: %s", line)
		}
	}
}

var changing = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f-]{27}|\d{4}-\d\d-\d\dT[0-9:.]+Z|[0-9a-f]{64}`)

func payloads(t *testing.T, log string, events []audit.Event, stable *strings.Replacer) []string {
	t.Helper()
	lines := make([]string, len(events))
	for i, e := range events {
		metadata, err := json.Marshal(e.Metadata)
		if err != nil {
			t.Fatal(err)
		}
		lines[i] = changing.ReplaceAllString(stable.Replace(fmt.Sprintf("%s %s | %s %s | %s %s | %s",
			log, e.Action, e.Actor.Type, e.Actor.Name, e.Resource.Type, e.Resource.Name, metadata)), "*")
	}
	slices.Sort(lines)
	return slices.Compact(lines)
}

func TestARecountThatStopsNamesTheAdministrator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	places := append(owner.buckets(2), owner)
	in.exec(`UPDATE buckets SET object_count = 5`)
	slices.SortFunc(places, func(a, b tenant) int { return strings.Compare(a.bucket, b.bucket) })
	in.exec(`CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$`)
	in.exec(`CREATE TRIGGER refuse BEFORE UPDATE ON buckets FOR EACH ROW WHEN (OLD.id = '` + places[1].bucket + `') EXECUTE FUNCTION refuse()`)
	admin.refused(500, "internal_error", "POST", instanceOrganizations+"/"+owner.org+"/recount", nil)
	want := "user " + admin.userID + " organization " + owner.org + ` olive Org {"finished": false, "buckets_counted": 1, "buckets_corrected": 1}`
	if got := in.recorded("organization.recount"); got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if n := in.logged(owner.org, "bucket.recount"); n != 1 {
		t.Errorf("%d corrections are in the log of the organization, want 1", n)
	}
}

func TestARecountIsRecordedWhenTheAdministratorLeaves(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	release := in.holds(`buckets WHERE id = $1`, owner.bucket)
	defer release()
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	var sender sync.WaitGroup
	sender.Go(func() {
		admin.sendUnanswered(ctx, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil)
	})
	in.wantWaiting(1)
	leave()
	sender.Wait()
	want := "user " + admin.userID + " organization " + owner.org + ` olive Org {"finished": false, "buckets_counted": 0, "buckets_corrected": 0}`
	in.eventually("the recount is recorded", func() bool { return in.recorded("organization.recount") == want })
}

func TestAProviderTestIsRecordedWhenTheAdministratorLeaves(t *testing.T) {
	t.Parallel()
	asked := make(chan struct{})
	silent := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		close(asked)
		<-r.Context().Done()
	}))
	defer silent.Close()
	in := start(t, "PARCEL_OIDC_PRIVATE_ORIGINS="+silent.URL)
	admin := in.firstAccount()
	connection := must[[]byte](t)(json.Marshal(object{"kind": "oidc", "issuer": silent.URL, "client_id": openidtest.ClientID, "client_secret": openidtest.ClientSecret}))
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	var sender sync.WaitGroup
	sender.Go(func() { admin.sendUnanswered(ctx, "POST", identityProviders+"/test", connection) })
	<-asked
	leave()
	sender.Wait()
	want := "user " + admin.userID + " identity_provider " + silent.URL + ` {"issuer": "` + silent.URL + `", "result": "unreachable", "client_id": "` + openidtest.ClientID + `"}`
	in.eventually("the test is recorded", func() bool { return in.recorded("identity_provider.test") == want })
}

func TestDisabledAccountsAreInTheLogOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	second := owner
	second.org = owner.want(201, "POST", "/orgs", object{"name": "Second", "slug": "second"}).str("id")
	second.project = owner.want(201, "POST", second.within("/projects"), object{"name": "App", "slug": "app"}).str("id")
	second.bucket = owner.want(201, "POST", second.within("/projects/"+second.project+"/buckets"), object{"name": "files", "visibility": "private"}).str("id")
	for i, tn := range []tenant{owner, second} {
		tn.put("a.txt", harmless)
		in.report(tn.publicURL("a.txt"), []string{"other", "illegal"}[i])
	}
	first, later := admin.onlyCase("?category=other"), admin.onlyCase("?category=illegal")
	entry := func(caseID, org, name string) string {
		return "user " + admin.userID + " account " + owner.userID + " " + owner.email +
			` {"case_id": "` + caseID + `", "organization": {"id": "` + org + `", "name": "` + name + `", "type": "organization"}}`
	}
	recorded := func(action, want string) {
		t.Helper()
		if got := in.recorded(action); got != want {
			t.Errorf("%s = %s, want %s", action, got, want)
		}
	}

	admin.act(first, object{"action": "suspend_owner", "disable_accounts": true})
	recorded("account.disable", entry(first, owner.org, "olive Org"))
	admin.act(later, object{"action": "suspend_owner", "disable_accounts": true})
	recorded("account.disable", entry(first, owner.org, "olive Org"))
	admin.want(204, "DELETE", admin.suspension(owner.org), nil)
	recorded("account.enable", "")
	admin.want(204, "DELETE", admin.suspension(second.org), nil)
	recorded("account.enable", entry(later, second.org, "Second"))

	third := admin.onlyCase("?category=other")
	admin.act(third, object{"action": "suspend_owner"})
	recorded("account.disable", entry(first, owner.org, "olive Org"))
	for _, tn := range []tenant{owner, second} {
		in.exec(`UPDATE users SET disabled_at = NULL`)
		if n := in.logged(tn.org, "account.disable") + in.logged(tn.org, "account.enable"); n != 0 {
			t.Errorf("%d events about accounts are in the log of an organization", n)
		}
	}
}
