package httpapi_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

const instanceOrganizations = "/admin/organizations"

func (in *instance) logged(org any, action string) int {
	in.t.Helper()
	return in.count(`SELECT count(*) FROM audit_events WHERE organization_id IS NOT DISTINCT FROM $1::uuid AND action = $2`, org, action)
}

func TestOnlyTheOperatorSetsTheQuotaOfAnOrganization(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	in.boot(withoutDefaults...)
	target := instanceOrganizations + "/" + owner.org + "/quota"
	owner.want(201, "PUT", owner.file("a"), strings.Repeat("x", 700))
	upload := owner.begin("parts")
	owner.part(upload, 1, []byte(strings.Repeat("x", 100)))

	owner.refused(403, "instance_admin_required", "PUT", target, quotaChange(limits{}, limits{}))
	incomplete := []object{{}}
	for name := range quotaChange(limits{}, limits{}) {
		body := quotaChange(limits{}, limits{1, 1})
		delete(body, name)
		incomplete = append(incomplete, body)
	}
	for _, body := range append(incomplete, quotaChange(limits{}, limits{bytes: 0}), quotaChange(limits{}, limits{bytes: -5}), quotaChange(limits{}, limits{files: 0}), quotaChange(limits{}, limits{files: -5})) {
		admin.refused(422, "validation_failed", "PUT", target, body)
	}
	for _, unknown := range []string{admin.userID, "olive-org"} {
		admin.refused(404, "not_found", "PUT", instanceOrganizations+"/"+unknown+"/quota", quotaChange(limits{}, limits{bytes: 5}))
		admin.refused(404, "not_found", "POST", instanceOrganizations+"/"+unknown+"/recount", nil)
	}
	conflict := func(expected limits, current any) {
		t.Helper()
		r := admin.refused(409, "quota_changed", "PUT", target, quotaChange(expected, limits{5, 5}))
		if r.value("current_organization.quota_bytes") != current || r.str("current_organization.id") != owner.org {
			t.Errorf("conflict = %s", r.body)
		}
	}
	conflict(limits{bytes: 1000}, nil)
	conflict(limits{files: 1000}, nil)
	if n := in.count(`SELECT count(quota_bytes) + count(quota_objects) FROM organization_quotas`) + in.logged(nil, "organization.quota_update"); n != 0 {
		t.Errorf("refused changes left %d traces", n)
	}

	r := admin.quota(owner.org, nil, 1000)
	if r.value("quota_bytes") != 1000.0 || r.value("used_bytes") != 700.0 || r.value("reserved_bytes") != 100.0 || r.value("quota_state") != "near_limit" || r.str("owners.0.name") != "olive" {
		t.Errorf("organization = %s", r.body)
	}
	conflict(limits{}, 1000.0)
	conflict(limits{bytes: 999}, 1000.0)
	conflict(limits{1000, 1}, 1000.0)
	if r := admin.quota(owner.org, 1000, 800); r.value("quota_state") != "reached" {
		t.Errorf("organization = %s", r.body)
	}
	viewer := owner.join("pia", "project-member")
	for _, member := range []*client{owner.client, viewer} {
		for _, path := range []string{owner.within(""), "/orgs", "/me"} {
			if body := member.want(200, "GET", path, nil).body; strings.Count(string(body), `"quota_state":"reached"`) != 1 {
				t.Errorf("a member is not told that the quota is used up: %s", body)
			}
		}
	}
	if r := admin.quota(owner.org, 800, nil); r.value("quota_bytes") != nil || r.value("quota_state") != "no_limit" {
		t.Errorf("organization = %s", r.body)
	}
	if owner.want(200, "GET", owner.within(""), nil).value("quota_state") != "no_limit" {
		t.Error("an organization without a quota has used it up")
	}
	owner.want(201, "PUT", owner.file("b"), strings.Repeat("x", 5000))

	if in.logged(nil, "organization.quota_update") != 3 || in.logged(owner.org, "organization.quota_update") != 3 {
		t.Error("three changes are not three events in both logs")
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'organization.quota_update' AND organization_id IS NULL AND actor_id = $1 AND metadata->'from'->>'quota_bytes' = '1000' AND metadata->'to'->>'quota_bytes' = '800'
		AND metadata->'counted'->>'used_bytes' = '700' AND metadata->'counted'->>'reserved_bytes' = '100'`, admin.userID); n != 1 {
		t.Error("the instance log does not say who changed the quota and from what")
	}
	log := owner.want(200, "GET", owner.within("/audit-events?action=organization.quota_update"), nil)
	if strings.Contains(string(log.body), admin.userID) || strings.Contains(string(log.body), admin.ip) || log.str("data.0.actor.name") != "Instance operator" {
		t.Errorf("the organization reads who the administrator is: %s", log.body)
	}
}

func TestSimultaneousQuotaChangesDoNotOverwriteEachOther(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	change := func(from, to any) func() response {
		return func() response {
			return admin.send("PUT", instanceOrganizations+"/"+owner.org+"/quota", quotaChange(limits{bytes: from}, limits{bytes: to}))
		}
	}
	if got := statuses(in.inTurn(`organization_quotas WHERE organization_id = $1`, owner.org, change(nil, 1000), change(nil, 1000), change(nil, 1000))); got != "200 quota_changed quota_changed" {
		t.Errorf("three first quotas = %s", got)
	}
	if got := statuses(in.inTurn(`organization_quotas WHERE organization_id = $1`, owner.org, change(1000, 2000), change(1000, 3000), change(1000, nil))); got != "200 quota_changed quota_changed" {
		t.Errorf("three changes of one version = %s", got)
	}
	if n := in.logged(nil, "organization.quota_update"); n != 2 {
		t.Errorf("%d changes were saved", n)
	}
}

func TestTheOperatorSeesSizesAndNoContents(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	names := []string{"olive", "nora", "mira"}
	for i, name := range names {
		tn := in.tenant(name)
		in.exec(`UPDATE projects SET name = 'Hidden project' WHERE organization_id = $1`, tn.org)
		in.exec(`UPDATE buckets SET name = 'hidden-bucket' WHERE organization_id = $1`, tn.org)
		tn.want(201, "PUT", tn.file("hidden-file"), strings.Repeat("x", 300*i+300))
		if i > 0 {
			admin.quota(tn.org, nil, 1000)
		}
	}
	in.boot(withoutDefaults...)
	find := func(query string, want ...string) response {
		t.Helper()
		var found []string
		var r response
		for cursor := ""; ; {
			r = admin.want(200, "GET", instanceOrganizations+"?limit=2"+query+cursor, nil)
			found = append(found, r.items("data", "slug")...)
			if r.value("next_cursor") == nil {
				break
			}
			cursor = "&cursor=" + r.str("next_cursor")
		}
		if !slices.Equal(found, want) {
			t.Errorf("%q finds %v, want %v", query, found, want)
		}
		if strings.Contains(strings.ToLower(string(r.body)), "hidden") {
			t.Errorf("the operator reads names of a tenant: %s", r.body)
		}
		return r
	}
	find("", "mira-org", "mira", "nora-org", "nora", "olive-org", "olive", in.text(`SELECT slug FROM organizations WHERE personal_user_id = $1`, admin.userID))
	find("&search=ORG", "mira-org", "nora-org", "olive-org")
	find("&search=%20Nora%20", "nora-org", "nora")
	find("&search=%25")
	find("&state=near_limit", "mira-org")
	find("&state=ok", "nora-org")
	find("&state=reached")
	find("&state=no_limit&search=org", "olive-org")
	if r := find("&search=mira-org", "mira-org"); r.value("data.0.used_bytes") != 900.0 || r.value("data.0.object_count") != 1.0 || r.value("data.0.project_count") != 1.0 || r.value("data.0.suspended") != false {
		t.Errorf("organization = %s", r.body)
	}
	admin.refused(422, "validation_failed", "GET", instanceOrganizations+"?state=full", nil)
	admin.refused(422, "validation_failed", "GET", instanceOrganizations+"?search="+strings.Repeat("x", 101), nil)
	admin.refused(422, "validation_failed", "GET", instanceOrganizations+"?cursor=nonsense", nil)
}

func TestUsageOfAnOrganization(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, neighbour := in.tenant("olive"), in.tenant("nora")
	places := owner.buckets(4)
	for i, size := range []int{100, 400, 50, 200} {
		places[i].want(201, "PUT", places[i].file("a"), strings.Repeat("x", size))
	}
	places[1].part(places[1].begin("parts"), 1, []byte(strings.Repeat("x", 30)))
	neighbour.want(201, "PUT", neighbour.file("a"), strings.Repeat("x", 5000))
	in.exec(`INSERT INTO buckets (organization_id, project_id, name, visibility, used_bytes, object_count) VALUES ($1, $2, 'elsewhere', 'private', 9999, 7)`, owner.org, owner.project)
	in.exec(`INSERT INTO bucket_attachments (bucket_id, organization_id, endpoint, region, remote_bucket, prefix, path_style, sealed_credentials, access_key_hint, trusted)
		SELECT id, organization_id, 'https://s3.example.com', 'us-east-1', 'x', '', true, 'x', 'x', false FROM buckets WHERE name = 'elsewhere'`)
	admin.quota(owner.org, nil, 1000)
	var sizes []string
	for cursor := ""; ; {
		r := owner.want(200, "GET", owner.within("/usage?limit=1"+cursor), nil)
		if r.value("total.limit_bytes") != 1000.0 || r.value("total.used_bytes") != 750.0 || r.value("total.reserved_bytes") != 30.0 || r.value("total.object_count") != 4.0 || r.value("total.quota_state") != "near_limit" || r.value("total.bytes_notice_percent") != 75.0 || r.value("total.objects_notice_percent") != nil {
			t.Errorf("total = %s", r.body)
		}
		sizes = append(sizes, fmt.Sprint(r.str("data.0.slug"), " ", r.value("data.0.bucket_count"), " ", r.value("data.0.used_bytes"), " ", r.value("data.0.reserved_bytes"), " ", r.value("data.0.object_count")))
		if r.value("next_cursor") == nil {
			break
		}
		cursor = "&cursor=" + r.str("next_cursor")
	}
	if want := []string{"other-1 1 400 30 1", "other-3 1 200 0 1", "app 3 150 0 2"}; !slices.Equal(sizes, want) {
		t.Errorf("projects = %q, want %q", sizes, want)
	}
	places[0].want(201, "PUT", places[0].file("b"), strings.Repeat("x", 220))
	if r := owner.want(200, "GET", owner.within("/usage"), nil); r.value("total.quota_state") != "reached" {
		t.Errorf("total = %s", r.body)
	}
	owner.join("vera", "viewer").want(200, "GET", owner.within("/usage"), nil)
	owner.join("pia", "project-member").refused(403, "permission_denied", "GET", owner.within("/usage"), nil)
	_, everywhere := owner.key(authz.Set{authz.BucketRead}, nil)
	_, inOneProject := owner.key(authz.Set{authz.BucketRead}, owner.project)
	in.keyClient(everywhere).want(200, "GET", owner.within("/usage"), nil)
	if r := in.keyClient(inOneProject).send("GET", owner.within("/usage"), nil); r.StatusCode < 400 {
		t.Errorf("a key of one project reads the use of the organization: %s", r.body)
	}
	neighbour.refused(404, "not_found", "GET", owner.within("/usage"), nil)
	owner.refused(422, "validation_failed", "GET", owner.within("/usage?cursor=nonsense"), nil)
}

func TestUsageNamesOnlyTheProjectsOfTheCaller(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	places := owner.buckets(4)
	for i, size := range []int{100, 200, 50, 650} {
		places[i].put("a", strings.Repeat("x", size))
	}
	hidden := owner.want(201, "POST", owner.within("/projects"), object{"name": "Empty", "slug": "empty"}).str("id")
	sees := func(who *client, slugs ...string) {
		t.Helper()
		listed := []string{}
		for cursor := ""; ; {
			r := who.want(200, "GET", owner.within("/usage?limit=1"+cursor), nil)
			if r.value("total.used_bytes") != 1000.0 || r.value("total.object_count") != 4.0 || r.value("project_count") != float64(len(slugs)) {
				t.Errorf("use = %s", r.body)
			}
			listed = append(listed, r.items("data", "slug")...)
			for _, secret := range []string{"app", "other-1", "other-3", "empty", hidden, owner.project} {
				if len(slugs) == 0 && strings.Contains(string(r.body), secret) {
					t.Errorf("%s is named: %s", secret, r.body)
				}
			}
			if r.value("next_cursor") == nil {
				break
			}
			cursor = "&cursor=" + r.str("next_cursor")
		}
		if !slices.Equal(listed, slugs) {
			t.Errorf("projects = %q, want %q", listed, slugs)
		}
	}
	every := []string{"other-3", "other-1", "app", "empty"}
	sees(owner.client, every...)
	sees(owner.join("vera", "viewer"), every...)

	cara := owner.join("cara", "admin")
	hers := tenant{client: cara, org: owner.org}
	_, herBuckets := hers.key(authz.Set{authz.BucketRead}, nil)
	_, herProjects := hers.key(authz.Set{authz.BucketRead, authz.ProjectRead}, nil)
	owner.want(200, "PATCH", owner.within("/members/"+cara.userID), object{"role_id": owner.customRole("Accountant", authz.BucketRead)})
	sees(cara)
	if r := cara.want(200, "GET", owner.within("/projects"), nil); len(r.items("data", "id")) != 0 {
		t.Errorf("projects = %s", r.body)
	}
	places[1].give("member", cara.userID, owner.role("viewer"))
	sees(cara, "other-1")
	places[3].give("member", cara.userID, owner.role("viewer"))
	sees(cara, "other-3", "other-1")

	_, bucketsOnly := owner.key(authz.Set{authz.BucketRead}, nil)
	sees(in.keyClient(bucketsOnly))
	_, both := owner.key(authz.Set{authz.BucketRead, authz.ProjectRead}, nil)
	sees(in.keyClient(both), every...)
	sees(in.keyClient(herBuckets))
	sees(in.keyClient(herProjects), "other-3", "other-1")
}

func TestUsageOfOneProject(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, neighbour := in.tenant("olive"), in.tenant("nora")
	other := owner.buckets(2)[1]
	owner.put("a", strings.Repeat("x", 90))
	other.put("a", strings.Repeat("x", 5000))
	owner.limitOwn(object{"quota_bytes": 5555})
	owner.limitProject(object{"quota_bytes": 100})
	target := owner.within("/projects/app/usage")
	local := owner.join("lena", "project-member")
	local.refused(404, "not_found", "GET", target, nil)
	owner.give("member", local.userID, owner.role("viewer"))
	_, inProject := owner.key(authz.Set{authz.BucketRead}, owner.project)
	_, elsewhere := owner.key(authz.Set{authz.BucketRead}, other.project)
	_, namesOnly := owner.key(authz.Set{authz.ProjectRead}, owner.project)
	in.keyClient(namesOnly).refused(403, "permission_denied", "GET", target, nil)
	for _, who := range []*client{owner.client, local, in.keyClient(inProject)} {
		r := who.want(200, "GET", target, nil)
		if r.str("id") != owner.project || r.value("quota_bytes") != 100.0 || r.value("used_bytes") != 90.0 || r.value("object_count") != 1.0 || r.value("bucket_count") != 2.0 ||
			r.str("quota_state") != "near_limit" || r.value("bytes_notice_percent") != 90.0 || strings.Contains(string(r.body), "5555") {
			t.Errorf("use = %s", r.body)
		}
	}
	local.refused(404, "not_found", "GET", owner.within("/projects/"+other.project+"/usage"), nil)
	local.refused(403, "permission_denied", "GET", owner.within("/usage"), nil)
	in.keyClient(elsewhere).refused(404, "not_found", "GET", target, nil)
	neighbour.refused(404, "not_found", "GET", target, nil)
	neighbour.refused(404, "not_found", "GET", neighbour.within("/projects/"+owner.project+"/usage"), nil)
}

func TestARecountCorrectsWrongNumbers(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, neighbour := in.tenant("olive"), in.tenant("nora")
	places := owner.buckets(3)
	for _, place := range append(places, neighbour) {
		place.want(201, "PUT", place.file("a"), strings.Repeat("x", 100))
	}
	places[0].part(places[0].begin("parts"), 1, []byte(strings.Repeat("x", 40)))
	admin.quota(owner.org, nil, 100_000)
	held := places[0].hold(places[0].file("held"), 5000, 4096)
	owner.uses(300, 5040)
	in.exec(`UPDATE buckets SET used_bytes = 77, reserved_bytes = 88, object_count = 99 WHERE id = ANY($1)`, []string{places[0].bucket, neighbour.bucket})
	in.exec(`UPDATE buckets SET object_count = 5 WHERE id = $1`, places[1].bucket)

	r := admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil)
	if r.value("buckets_counted") != 4.0 || r.value("buckets_corrected") != 2.0 || r.value("organization.used_bytes") != 300.0 || r.value("organization.reserved_bytes") != 5040.0 || r.value("organization.object_count") != 3.0 {
		t.Errorf("recount = %s", r.body)
	}
	if r := held.finish(5000 - 4096); r.StatusCode != 201 {
		t.Errorf("an upload during the recount = %d %s", r.StatusCode, r.body)
	}
	owner.uses(5300, 40)
	if got := in.count(`SELECT used_bytes FROM buckets WHERE id = $1`, neighbour.bucket); got != 77 {
		t.Error("the recount changed another organization")
	}
	if in.logged(owner.org, "bucket.recount") != 2 || in.logged(nil, "organization.recount") != 1 {
		t.Error("the corrections are not in the logs")
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'bucket.recount' AND resource_id = $1 AND metadata->'before'->>'used_bytes' = '77' AND metadata->'after'->>'used_bytes' = '100' AND actor_name = 'Instance operator'`, places[0].bucket); n != 1 {
		t.Error("the event does not have the numbers before and after")
	}
	if r := admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil); r.value("buckets_corrected") != 0.0 {
		t.Errorf("second recount = %s", r.body)
	}
	owner.refused(403, "instance_admin_required", "POST", instanceOrganizations+"/"+owner.org+"/recount", nil)
}

func TestARecountWaitsForAChangeOfTheBucket(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a", strings.Repeat("x", 100))
	in.exec(`UPDATE buckets SET used_bytes = 150 WHERE id = $1`, owner.bucket)
	tx, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	for _, change := range []string{`DELETE FROM objects WHERE bucket_id = $1`, `UPDATE buckets SET used_bytes = used_bytes - 100, object_count = 0 WHERE id = $1`} {
		if _, err := tx.Exec(t.Context(), change, owner.bucket); err != nil {
			t.Fatal(err)
		}
	}
	answer := make(chan response, 1)
	go func() { answer <- admin.send("POST", instanceOrganizations+"/"+owner.org+"/recount", nil) }()
	in.wantWaiting(1)
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r := <-answer; r.StatusCode != 200 || r.value("organization.used_bytes") != 0.0 || r.value("organization.object_count") != 0.0 {
		t.Errorf("recount = %d %s", r.StatusCode, r.body)
	}
	in.adds()
}
