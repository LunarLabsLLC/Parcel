package httpapi_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

type limitedPlace struct {
	name, path, event string
	quota             func(tn tenant) limits
}

var limitedPlaces = []limitedPlace{
	{"organization", "/quota", "organization.own_quota_update", func(tn tenant) limits {
		r := tn.want(200, "GET", tn.within("/usage"), nil)
		return limits{r.value("total.quota_bytes"), r.value("total.quota_objects")}
	}},
	{"project", "/projects/app/quota", "project.quota_update", func(tn tenant) limits {
		r := tn.want(200, "GET", tn.within("/usage"), nil)
		return limits{r.value("data.0.quota_bytes"), r.value("data.0.quota_objects")}
	}},
	{"bucket", "/projects/app/buckets/files", "bucket.quota_update", func(tn tenant) limits {
		r := tn.want(200, "GET", tn.at(""), nil)
		return limits{r.value("quota_bytes"), r.value("quota_objects")}
	}},
}

func TestNobodyInAnOrganizationGetsAboveTheInstanceLimit(t *testing.T) {
	t.Parallel()
	for _, place := range limitedPlaces {
		t.Run(place.name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			target := owner.within(place.path)
			is := func(want limits) {
				t.Helper()
				if got := place.quota(owner); got != want {
					t.Errorf("quota = %v, want %v", got, want)
				}
			}
			refused := func(change object, fields ...string) {
				t.Helper()
				if r := owner.refused(422, "quota_above_instance_limit", "PATCH", target, owner.seen(target, change)); !slices.Equal(r.items("errors", "field"), fields) {
					t.Errorf("refusal names %v, want %v", r.items("errors", "field"), fields)
				}
			}
			admin.limits(owner.org, limits{}, limits{1000, 10})
			refused(object{"quota_bytes": 1001}, "quota_bytes")
			refused(object{"quota_objects": 11}, "quota_objects")
			refused(object{"quota_bytes": 5, "quota_objects": 11}, "quota_objects")
			refused(object{"quota_bytes": 1001, "quota_objects": 11}, "quota_bytes", "quota_objects")
			for _, body := range []object{{}, {"quota_bytes": 0}, {"quota_objects": 0}, {"quota_bytes": -1}, {"quota_bytes": 1.5}, {"quota_bytes": "5"}, {"quota_bytes": 5, "limit_bytes": 5}} {
				if r := owner.send("PATCH", target, owner.seen(target, body)); r.StatusCode != 422 && r.StatusCode != 400 {
					t.Errorf("%v = %d %s", body, r.StatusCode, r.body)
				}
			}
			is(limits{})
			if n := in.logged(owner.org, place.event); n != 0 {
				t.Errorf("refused changes wrote %d events", n)
			}

			owner.limitAt(target, object{"quota_bytes": 1000, "quota_objects": 10})
			is(limits{1000.0, 10.0})
			owner.limitAt(target, object{"quota_bytes": 900})
			is(limits{900.0, 10.0})
			owner.limitAt(target, object{"quota_bytes": 900, "quota_objects": 10})
			if n := in.logged(owner.org, place.event); n != 2 {
				t.Errorf("two changes wrote %d events", n)
			}
			if n := in.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND actor_id = $2 AND metadata = '{"from": {"quota_bytes": 1000, "quota_objects": 10}, "to": {"quota_bytes": 900, "quota_objects": 10}}'`, place.event, owner.userID); n != 1 {
				t.Error("the event does not say who changed the quota and from what")
			}

			admin.limits(owner.org, limits{1000, 10}, limits{500, 5})
			is(limits{900.0, 10.0})
			owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("a"), strings.Repeat("x", 501))
			owner.limitAt(target, object{"quota_bytes": 900, "quota_objects": 10})
			owner.limitAt(target, object{"quota_bytes": 900, "quota_objects": 4})
			refused(object{"quota_bytes": 899}, "quota_bytes")
			refused(object{"quota_objects": 6}, "quota_objects")
			is(limits{900.0, 4.0})
			admin.limits(owner.org, limits{500, 5}, limits{2000, 20})
			owner.want(201, "PUT", owner.file("a"), strings.Repeat("x", 900))
			if r := owner.send("PUT", owner.file("b"), "x"); r.StatusCode != 507 {
				t.Errorf("an upload above the quota inside the organization = %d %s", r.StatusCode, r.body)
			}
			owner.limitAt(target, object{"quota_bytes": nil})
			is(limits{nil, 4.0})
			owner.want(201, "PUT", owner.file("b"), strings.Repeat("x", 1100))
			owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("c"), "x")
		})
	}
}

func TestOnlyQuotaManagersSetQuotas(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("nora")
	developer := owner.join("dave", "developer")
	local := owner.join("lena", "project-member")
	localAccess := owner.give("member", local.userID, owner.role("admin"))
	everythingElse := owner.customRole("Everything else", authz.All.Without(authz.OwnerOnly).Without(authz.Set{authz.QuotaManage, authz.OrgRead})...)
	almost := owner.join("alma", "viewer")
	owner.want(200, "PATCH", owner.within("/members/"+almost.userID), object{"role_id": everythingElse})
	_, token := owner.key(authz.Scopes, nil)
	_, automated := owner.serviceKey(owner.serviceAccount("robot", owner.role("admin")), authz.ServiceAccountScopes, nil)
	ada := owner.join("ada", "admin")
	for _, place := range limitedPlaces {
		ada.want(200, "PATCH", owner.within(place.path), owner.seen(owner.within(place.path), object{"quota_bytes": 5}))
		ada.want(200, "PATCH", owner.within(place.path), owner.seen(owner.within(place.path), object{"quota_bytes": nil}))
	}
	untouched := in.fingerprint(owner.org)["organization_quotas"]
	change := quotaChange(limits{}, limits{1000, 10})
	for _, place := range limitedPlaces {
		target := owner.within(place.path)
		in.visitor().refused(401, "unauthenticated", "PATCH", target, change)
		stranger.refused(404, "not_found", "PATCH", target, change)
		stranger.refused(404, "not_found", "PATCH", stranger.within("/projects/"+owner.project+"/quota"), change)
		for _, member := range []*client{developer, almost, local} {
			member.refused(403, "permission_denied", "PATCH", target, change)
		}
		for _, token := range []string{token, automated} {
			code := "session_required"
			if place.name == "bucket" {
				code = "permission_denied"
			}
			in.keyClient(token).refused(403, code, "PATCH", target, change)
		}
		if got := place.quota(owner); got != (limits{}) {
			t.Errorf("quota of the %s = %v", place.name, got)
		}
	}
	if in.fingerprint(owner.org)["organization_quotas"] != untouched {
		t.Error("a refused change reached the quotas")
	}
	for i, body := range []object{{"quota_bytes": 5}, {"quota_objects": 5}} {
		body["name"] = fmt.Sprintf("limited-%d", i)
		for _, who := range []*client{developer, almost, local, in.keyClient(token), in.keyClient(automated)} {
			who.refused(403, "permission_denied", "POST", owner.within("/projects/app/buckets"), body)
		}
		owner.want(201, "POST", owner.within("/projects/app/buckets"), body)
	}

	owner.limitBucket(change)
	for i, who := range []*client{developer, almost, local, in.keyClient(token), in.keyClient(automated)} {
		visibility := []string{"public", "private"}[i%2]
		if r := who.want(200, "PATCH", owner.at(""), owner.seen(owner.at(""), object{"visibility": visibility, "quota_bytes": 1000, "quota_objects": 10})); r.str("visibility") != visibility {
			t.Errorf("bucket = %s", r.body)
		}
		who.refused(403, "permission_denied", "PATCH", owner.at(""), owner.seen(owner.at(""), object{"visibility": "private", "quota_bytes": nil}))
		who.refused(403, "permission_denied", "PATCH", owner.at(""), owner.seen(owner.at(""), object{"quota_objects": 9}))
	}
	if updates, changes := in.logged(owner.org, "bucket.update"), in.logged(owner.org, "bucket.quota_update"); updates != 5 || changes != 3 {
		t.Errorf("%d events for the visibility and %d for the quota", updates, changes)
	}

	in.refusesQuotaScope(owner)
	almost.refused(403, "role_exceeds_your_own", "POST", owner.within("/roles"), object{"name": "More", "permissions": []string{"org:read", "quota:manage"}})
	keeper := owner.customRole("Quota keeper", authz.BucketRead, authz.ProjectRead, authz.QuotaManage)
	owner.want(200, "PATCH", owner.within("/members/"+almost.userID), object{"role_id": keeper})
	owner.want(200, "PATCH", owner.within("/projects/app/access/"+localAccess), object{"role_id": keeper})
	for _, place := range limitedPlaces {
		local.refused(403, "permission_denied", "PATCH", owner.within(place.path), owner.seen(owner.within(place.path), object{"quota_bytes": 7000}))
		if place.name == "bucket" {
			almost.refused(403, "permission_denied", "PATCH", owner.within(place.path), owner.seen(owner.within(place.path), object{"quota_bytes": 7000}))
			continue
		}
		almost.want(200, "PATCH", owner.within(place.path), owner.seen(owner.within(place.path), object{"quota_bytes": 7000}))
	}
}

func (in *instance) refusesQuotaScope(owner tenant) {
	in.t.Helper()
	scopes := []string{"quota:manage"}
	owner.refused(422, "validation_failed", "POST", owner.within("/api-keys"), object{"name": "key", "scopes": scopes, "expires_at": nil})
	owner.refused(422, "validation_failed", "POST", owner.within("/s3-keys"), object{"name": "key", "scopes": scopes, "expires_at": nil})
	account := owner.serviceAccount("quota robot", owner.role("admin"))
	owner.refused(422, "validation_failed", "POST", owner.within("/service-accounts/"+account+"/keys"), owner.serviceKeyBody(scopes, nil))
}

func TestSimultaneousChangesOfDifferentQuotasBothCount(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	for i, table := range []string{"organization_quotas WHERE organization_id = $1", "projects WHERE organization_id = $1", "buckets WHERE organization_id = $1"} {
		place := limitedPlaces[i]
		target := owner.within(place.path)
		change := func(quota object) func() response {
			quota = owner.seen(target, quota)
			return func() response { return owner.send("PATCH", target, quota) }
		}
		if got := statuses(in.inTurn(table, owner.org, change(object{"quota_bytes": 700}), change(object{"quota_objects": 7}))); got != "200 200" {
			t.Errorf("changes = %s", got)
		}
		if got := place.quota(owner); got != (limits{700.0, 7.0}) {
			t.Errorf("quota of the %s = %v", place.name, got)
		}
	}
}

func TestAnOutdatedChangeOfAQuotaIsRefused(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	shown := map[string]string{"organization": "current_usage", "project": "current_project", "bucket": "current_bucket"}
	tables := map[string]string{"organization": "organization_quotas WHERE organization_id = $1", "project": "projects WHERE organization_id = $1", "bucket": "buckets WHERE organization_id = $1"}
	for _, place := range limitedPlaces {
		target := owner.within(place.path)
		conflict := func(change object, bytes, files any) {
			t.Helper()
			r := owner.refused(409, "quota_changed", "PATCH", target, change)
			at := shown[place.name] + "."
			if r.value(at+"quota_bytes") != bytes || r.value(at+"quota_objects") != files || r.value(at+"quota_state") == nil || strings.Contains(string(r.body), "current_organization") {
				t.Errorf("conflict = %s", r.body)
			}
		}
		for _, body := range []object{{"quota_bytes": 5}, {"quota_bytes": 5, "expected_quota_objects": nil}, {"quota_objects": 5, "expected_quota_bytes": nil}, {"expected_quota_bytes": nil}} {
			owner.refused(422, "validation_failed", "PATCH", target, body)
		}
		outdated := owner.seen(target, object{"quota_bytes": 700, "quota_objects": 7})
		owner.limitAt(target, object{"quota_bytes": 800})
		conflict(outdated, 800.0, nil)
		conflict(object{"quota_bytes": nil, "expected_quota_bytes": nil}, 800.0, nil)
		owner.want(200, "PATCH", target, object{"quota_objects": 8, "expected_quota_objects": nil, "expected_quota_bytes": 5})
		conflict(object{"quota_objects": nil, "expected_quota_objects": 7}, 800.0, 8.0)
		if got, n := place.quota(owner), in.logged(owner.org, place.event); got != (limits{800.0, 8.0}) || n != 2 {
			t.Errorf("quota of the %s = %v after %d events", place.name, got, n)
		}
		race := func(bytes int) func() response {
			change := owner.seen(target, object{"quota_bytes": bytes})
			return func() response { return owner.send("PATCH", target, change) }
		}
		if got := statuses(in.inTurn(tables[place.name], owner.org, race(500), race(600))); got != "200 quota_changed" {
			t.Errorf("simultaneous changes = %s", got)
		}
	}
	bucket := owner.at("")
	r := owner.refused(409, "quota_changed", "PATCH", bucket, object{"visibility": "public", "quota_bytes": 700, "expected_quota_bytes": nil})
	if r.str("current_bucket.id") != owner.bucket || r.str("current_bucket.visibility") != "private" || owner.want(200, "GET", bucket, nil).str("visibility") != "private" {
		t.Errorf("conflict = %s", r.body)
	}
	viewer := owner.join("vera", "viewer")
	viewer.refused(403, "permission_denied", "PATCH", bucket, object{"quota_bytes": 700, "expected_quota_bytes": nil})
	in.tenant("nora").refused(404, "not_found", "PATCH", bucket, object{"quota_bytes": 700, "expected_quota_bytes": nil})
}

func TestTheUseShowsWhoseLimitApplies(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.want(201, "PUT", owner.file("a"), strings.Repeat("x", 700))
	admin.limits(owner.org, limits{}, limits{1000, 10})
	shows := func(own, allowed, applies limits, state string) {
		t.Helper()
		r := owner.want(200, "GET", owner.within("/usage"), nil)
		if got := (limits{r.value("total.quota_bytes"), r.value("total.quota_objects")}); got != own {
			t.Errorf("own quota = %v, want %v", got, own)
		}
		if got := (limits{r.value("total.instance_quota_bytes"), r.value("total.instance_quota_objects")}); got != allowed {
			t.Errorf("allowed = %v, want %v", got, allowed)
		}
		if got := (limits{r.value("total.limit_bytes"), r.value("total.limit_objects")}); got != applies || r.str("total.quota_state") != state {
			t.Errorf("limit = %v and %s, want %v and %s", got, r.str("total.quota_state"), applies, state)
		}
	}
	shows(limits{}, limits{1000.0, 10.0}, limits{1000.0, 10.0}, "ok")
	if r := owner.limitOwn(object{"quota_bytes": 700}); r.value("quota_bytes") != 700.0 || r.value("limit_bytes") != 700.0 || r.value("used_bytes") != 700.0 || r.str("quota_state") != "reached" {
		t.Errorf("answer = %s", r.body)
	}
	shows(limits{700.0, nil}, limits{1000.0, 10.0}, limits{700.0, 10.0}, "reached")
	r := admin.want(200, "GET", instanceOrganizations+"?search=olive-org", nil)
	if r.value("data.0.limit_bytes") != 1000.0 || r.value("data.0.quota_bytes") != 1000.0 || r.str("data.0.quota_state") != "ok" || strings.Contains(string(r.body), "own_") {
		t.Errorf("the administrator sees %s", r.body)
	}
	owner.limitOwn(object{"quota_objects": 1})
	admin.limits(owner.org, limits{1000, 10}, limits{600, 10})
	shows(limits{700.0, 1.0}, limits{600.0, 10.0}, limits{600.0, 1.0}, "reached")

	if r := owner.limitProject(object{"quota_bytes": 600, "quota_objects": 2}); r.value("quota_bytes") != 600.0 || r.value("used_bytes") != 700.0 || r.str("quota_state") != "reached" || r.str("slug") != "app" {
		t.Errorf("answer = %s", r.body)
	}
	quiet := owner.want(201, "POST", owner.within("/projects"), object{"name": "Quiet", "slug": "quiet"}).str("id")
	r = owner.want(200, "GET", owner.within("/usage"), nil)
	if r.str("data.0.id") != owner.project || r.value("data.0.quota_objects") != 2.0 || r.str("data.0.quota_state") != "reached" || r.str("data.1.id") != quiet || r.value("data.1.quota_bytes") != nil || r.str("data.1.quota_state") != "no_limit" {
		t.Errorf("projects = %s", r.body)
	}
	owner.want(200, "GET", owner.file("a"), nil)
	owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
	in.sweep()
	owner.want(201, "PUT", owner.file("a"), strings.Repeat("x", 600))
	if n := in.count(`SELECT count(*) FROM audit_events WHERE organization_id IS NULL AND action IN ('organization.own_quota_update', 'project.quota_update')`); n != 0 {
		t.Error("the instance log shows what the owners decided")
	}
}
