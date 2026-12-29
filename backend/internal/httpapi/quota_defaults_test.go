package httpapi_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) limit() [2]any {
	tn.in.t.Helper()
	r := tn.want(200, "GET", tn.within("/usage"), nil)
	return [2]any{r.value("total.limit_bytes"), r.value("total.limit_objects")}
}

func (c *client) workspace() tenant {
	c.in.t.Helper()
	tn := tenant{client: c, org: c.in.text(`SELECT id::text FROM organizations WHERE personal_user_id = $1`, c.userID)}
	tn.project = tn.want(201, "POST", tn.within("/projects"), object{"name": "Notes", "slug": "notes"}).str("id")
	tn.bucket = tn.want(201, "POST", tn.within("/projects/"+tn.project+"/buckets"), object{"name": "drafts", "visibility": "private"}).str("id")
	return tn
}

func TestOrganizationsFollowTheDefaultsOfTheInstance(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	olive, special := in.tenant("olive"), in.tenant("special")
	home := olive.workspace()
	in.boot(withoutDefaults...)
	none := [2]any{nil, nil}
	if olive.limit() != none || home.limit() != none {
		t.Errorf("limits without a configuration: %v and %v", olive.limit(), home.limit())
	}
	in.boot("PARCEL_ORGANIZATION_QUOTA_BYTES=1000", "PARCEL_ORGANIZATION_QUOTA_OBJECTS=3", "PARCEL_PERSONAL_QUOTA_OBJECTS=1")
	list := admin.want(200, "GET", instanceOrganizations, nil)
	if list.value("defaults.organization.quota_bytes") != 1000.0 || list.value("defaults.organization.quota_objects") != 3.0 || list.value("defaults.personal.quota_bytes") != 1000.0 ||
		list.value("defaults.personal.quota_objects") != 1.0 || list.value("organizations_per_account") != 5.0 {
		t.Errorf("defaults = %s", list.body)
	}
	if olive.limit() != [2]any{1000.0, 3.0} || home.limit() != [2]any{1000.0, 1.0} {
		t.Errorf("limits: %v and %v", olive.limit(), home.limit())
	}
	workspace := home.uploads()
	home.want(201, "PUT", home.file("source-0"), "")
	for _, way := range ways {
		workspace.isRefused(way, "b", "", "organization_object_quota_exceeded", fullOfFiles)
	}
	olive.want(201, "PUT", olive.file("a"), strings.Repeat("x", 900))
	olive.refused(507, "organization_quota_exceeded", "PUT", olive.file("b"), strings.Repeat("x", 101))
	followers := olive.uploads()
	olive.want(201, "PUT", olive.file("source-90"), strings.Repeat("x", 90))
	for _, way := range ways {
		followers.isRefused(way, "b", strings.Repeat("x", 90), "organization_quota_exceeded", outOfRoom)
	}
	olive.want(204, "DELETE", olive.at("/objects?key=source-90"), nil)
	fresh := in.tenant("nora")
	fresh.refused(507, "organization_quota_exceeded", "PUT", fresh.file("a"), strings.Repeat("x", 1001))

	r := admin.limits(special.org, limits{}, limits{bytes: 5000})
	if r.value("quota_bytes") != 5000.0 || r.value("quota_objects") != nil || r.value("limit_bytes") != 5000.0 || r.value("limit_objects") != 3.0 {
		t.Errorf("organization = %s", r.body)
	}
	in.boot("PARCEL_ORGANIZATION_QUOTA_BYTES=500", "PARCEL_ORGANIZATION_QUOTA_OBJECTS=9", "PARCEL_PERSONAL_QUOTA_BYTES=700")
	if special.limit() != [2]any{5000.0, 9.0} || olive.limit() != [2]any{500.0, 9.0} || home.limit() != [2]any{700.0, 1.0} {
		t.Errorf("limits: %v, %v and %v", special.limit(), olive.limit(), home.limit())
	}
	olive.refused(507, "organization_quota_exceeded", "PUT", olive.file("b"), "x")
	olive.want(200, "GET", olive.file("a"), nil)
	if r := admin.want(200, "GET", instanceOrganizations+"?state=reached&search=org", nil); !slices.Equal(r.items("data", "slug"), []string{"olive-org"}) {
		t.Errorf("above the new default: %s", r.body)
	}
	if r := admin.limits(special.org, limits{bytes: 5000}, limits{}); r.value("limit_bytes") != 500.0 {
		t.Errorf("organization = %s", r.body)
	}
	in.boot("PARCEL_ORGANIZATION_QUOTA_BYTES=", "PARCEL_ORGANIZATION_QUOTA_OBJECTS=", "PARCEL_PERSONAL_QUOTA_BYTES=", "PARCEL_PERSONAL_QUOTA_OBJECTS=")
	if olive.limit() != none || home.limit() != none {
		t.Errorf("limits after they were removed: %v and %v", olive.limit(), home.limit())
	}
	olive.want(201, "PUT", olive.file("b"), strings.Repeat("x", 5000))
}

func TestAChangedDefaultIsInTheActivityOfThoseItReaches(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	follows, storageOnly, both := in.tenant("follows"), in.tenant("storage-only"), in.tenant("both")
	home := follows.workspace()
	newcomer := in.register("newcomer", nil)
	reads := func(tn tenant, query string, want ...string) response {
		t.Helper()
		var got []string
		var r response
		for cursor := ""; ; {
			r = tn.want(200, "GET", tn.within("/audit-events?limit=1&action=instance.quota_update"+query+cursor), nil)
			for _, event := range r.value("data").([]any) {
				to := event.(map[string]any)["metadata"].(map[string]any)["to"].(map[string]any)
				got = append(got, strings.ReplaceAll(fmt.Sprint(to["quota_bytes"], "/", to["quota_objects"]), "<nil>", "none"))
			}
			if r.value("next_cursor") == nil {
				break
			}
			cursor = "&cursor=" + r.str("next_cursor")
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s reads %v, want %v", tn.org, got, want)
		}
		return r
	}
	events := func() int {
		return in.count(`SELECT count(*) FROM audit_events WHERE action = 'instance.quota_update'`)
	}
	in.boot(withoutDefaults...)
	before := events()
	in.boot()
	if n := events() - before; n != 0 {
		t.Errorf("a start without a change wrote %d events", n)
	}
	in.boot("PARCEL_ORGANIZATION_QUOTA_BYTES=1000", "PARCEL_PERSONAL_QUOTA_BYTES=70")
	in.boot()
	if n := events() - before; n != 2 {
		t.Errorf("one change for organizations and one for personal workspaces wrote %d events", n)
	}
	admin.limits(storageOnly.org, limits{}, limits{bytes: 5000})
	admin.limits(both.org, limits{}, limits{5000, 50})
	late := tenant{client: newcomer, org: newcomer.founds("late")}
	in.boot("PARCEL_ORGANIZATION_QUOTA_BYTES=2000")
	in.boot("PARCEL_ORGANIZATION_QUOTA_OBJECTS=30", "PARCEL_PERSONAL_QUOTA_OBJECTS=7")
	admin.limits(both.org, limits{5000, 50}, limits{})
	admin.limits(follows.org, limits{}, limits{1, 1})
	in.boot("PARCEL_ORGANIZATION_QUOTA_BYTES=3000")

	r := reads(follows, "", "2000/30", "2000/none", "1000/none", "none/none")
	if r.str("data.0.actor.name") != "Parcel" || r.value("data.0.ip") != nil || r.str("data.0.resource.name") != "Default quotas" || r.value("data.0.metadata.from.quota_bytes") != 1125899906842624.0 {
		t.Errorf("event = %s", r.body)
	}
	reads(storageOnly, "", "2000/30", "1000/none", "none/none")
	reads(both, "", "3000/30", "1000/none", "none/none")
	reads(late, "", "3000/30", "2000/30", "2000/none")
	reads(home, "", "70/7", "70/none", "none/none")
	reads(follows, "&resource_type=instance", "2000/30", "2000/none", "1000/none", "none/none")
	reads(follows, "&resource_type=bucket")
	reads(follows, "&project_id="+follows.project)

	everything := follows.want(200, "GET", follows.within("/audit-events?limit=200"), nil).items("data", "action")
	if !slices.Contains(everything, "instance.quota_update") || !slices.Contains(everything, "project.create") {
		t.Errorf("events = %v", everything)
	}
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_name, metadata) VALUES
		('organization.quota_update', 'user', 'Admin', 'organization', 'Other', '{"kind": "team", "from": {}, "to": {"quota_bytes": 1}}')`)
	if hidden := follows.want(200, "GET", follows.within("/audit-events?action=organization.quota_update"), nil).items("data", "id"); len(hidden) != 1 {
		t.Errorf("%d events about the quota of an organization", len(hidden))
	}
	follows.join("vera", "viewer").refused(403, "permission_denied", "GET", follows.within("/audit-events?action=instance.quota_update"), nil)
	late.refused(404, "not_found", "GET", follows.within("/audit-events?action=instance.quota_update"), nil)
	_, narrow := follows.key(authz.Set{authz.BucketRead}, nil)
	if r := in.keyClient(narrow).send("GET", follows.within("/audit-events"), nil); r.StatusCode != 403 {
		t.Errorf("a key without the scope reads the activity: %d %s", r.StatusCode, r.body)
	}
}
