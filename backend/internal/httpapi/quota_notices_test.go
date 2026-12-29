package httpapi_test

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) noticed(want ...string) {
	tn.in.t.Helper()
	got := strings.Fields(tn.in.text(`
		SELECT coalesce(string_agg(format('%s:%s:%s', resource_type, metadata->>'kind', metadata->>'percent'), ' ' ORDER BY created_at, resource_type), '')
		FROM audit_events WHERE organization_id = $1 AND action = resource_type || '.quota_notice'`, tn.org))
	if !slices.Equal(got, want) {
		tn.in.t.Errorf("notices = %v, want %v", got, want)
	}
}

func TestEachQuotaGivesNoticeOnceAtEachThreshold(t *testing.T) {
	t.Parallel()
	for name, limit := range map[string]func(admin *client, owner tenant, from, to limits){
		"bucket":  func(_ *client, owner tenant, _, to limits) { owner.want(200, "PATCH", owner.at(""), to.object()) },
		"project": func(_ *client, owner tenant, _, to limits) { owner.limitProject(to.object()) },
		"organization, by its owners": func(_ *client, owner tenant, _, to limits) {
			owner.limitOwn(to.object())
		},
		"organization, by the operator": func(admin *client, owner tenant, from, to limits) { admin.limits(owner.org, from, to) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			other := in.tenant("nora")
			place, _, _ := strings.Cut(name, ",")
			var seen []string
			notices := func(added ...string) {
				t.Helper()
				for _, notice := range added {
					seen = append(seen, place+":"+notice)
				}
				owner.noticed(seen...)
			}
			fill := func(key string, size int) { t.Helper(); owner.put(key, strings.Repeat("x", size)) }
			empty := func(key string) {
				t.Helper()
				owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
				in.sweep()
			}

			limit(admin, owner, limits{}, limits{1000, nil})
			fill("a", 749)
			notices()
			fill("b", 1)
			notices("bytes:75")
			fill("c", 149)
			notices()
			fill("d", 1)
			notices("bytes:90")
			fill("e", 99)
			notices()
			fill("f", 1)
			notices("bytes:100")
			if r := owner.send("PUT", owner.file("more"), "x"); r.StatusCode != 507 {
				t.Errorf("an upload above the quota = %d %s", r.StatusCode, r.body)
			}
			notices()

			empty("c")
			fill("c", 10)
			notices()
			fill("c", 49)
			notices("bytes:90")
			empty("a")
			fill("a", 10)
			fill("a", 700)
			notices("bytes:75")

			limit(admin, owner, limits{1000, nil}, limits{1100, nil})
			fill("c", 50)
			notices("bytes:75")
			limit(admin, owner, limits{1100, nil}, limits{10_000, 10})
			fill("g", 0)
			notices()
			fill("h", 0)
			notices("objects:75")
			fill("i", 0)
			notices("objects:90")
			fill("j", 0)
			notices("objects:100")
			empty("j")
			empty("i")
			empty("h")
			fill("h", 0)
			notices()
			fill("i", 0)
			notices("objects:90")

			r := owner.want(200, "GET", owner.within("/audit-events?action="+place+".quota_notice"), nil)
			if r.str("data.0.actor.name") != "Parcel" || r.value("data.0.ip") != nil || r.str("data.0.request_id") != "" || r.value("data.0.metadata.quota") != 10.0 || r.value("data.0.metadata.counted") != 9.0 {
				t.Errorf("event = %s", r.body)
			}
			want := map[string]string{"bucket": owner.bucket, "project": owner.project, "organization": owner.org}[place]
			name := map[string]string{"bucket": "files", "project": "App", "organization": "olive Org"}[place]
			if r.str("data.0.resource.id") != want || r.str("data.0.resource.name") != name || (r.value("data.0.project_id") == nil) != (place == "organization") {
				t.Errorf("event = %s", r.body)
			}
			other.noticed()
			in.adds()
		})
	}
}

func TestTheEffectiveLimitGivesTheNotice(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.limits(owner.org, limits{}, limits{1000, nil})
	owner.limitOwn(object{"quota_bytes": 1000})
	owner.put("a", strings.Repeat("x", 800))
	owner.noticed("organization:bytes:75")
	owner.limitOwn(object{"quota_bytes": 900})
	owner.put("b", strings.Repeat("x", 50))
	owner.noticed("organization:bytes:75", "organization:bytes:90")
	admin.limits(owner.org, limits{1000, nil}, limits{880, nil})
	owner.put("c", "x")
	owner.noticed("organization:bytes:75", "organization:bytes:90", "organization:bytes:90")
	owner.limitProject(object{"quota_bytes": 855})
	owner.want(200, "PATCH", owner.at(""), object{"quota_bytes": 853})
	owner.put("d", "xx")
	owner.noticed("organization:bytes:75", "organization:bytes:90", "organization:bytes:90", "bucket:bytes:100", "project:bytes:90")
	if n := in.count(`SELECT count(*) FROM quota_notices`); n != 3 {
		t.Errorf("%d notices are remembered", n)
	}
	for _, key := range []string{"a", "b", "c", "d"} {
		owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
	}
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.want(204, "DELETE", owner.within("/projects/app"), nil)
	if n := in.count(`SELECT count(*) FROM quota_notices WHERE subject_id <> $1`, owner.org); n != 0 {
		t.Errorf("%d notices of a deleted bucket and project are remembered", n)
	}
	in.sweep()
	owner.want(204, "DELETE", owner.within(""), nil)
	if n := in.count(`SELECT count(*) FROM quota_notices`); n != 0 {
		t.Errorf("%d notices of a deleted organization are remembered", n)
	}
}

func TestSimultaneousUploadsGiveOneNotice(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitOwn(object{"quota_bytes": 1000})
	owner.limitProject(object{"quota_bytes": 1000})
	owner.put("a", strings.Repeat("x", 740))
	places := append(owner.siblings(3), owner)
	uploads := make([]func() response, len(places))
	for i, place := range places {
		uploads[i] = func() response { return place.send("PUT", place.file("b"), strings.Repeat("x", 30)) }
	}
	if got := statuses(in.inTurn("organization_quotas WHERE organization_id = $1", owner.org, uploads...)); got != "201 201 201 201" {
		t.Errorf("uploads = %s", got)
	}
	got := strings.Fields(in.text(`SELECT string_agg(resource_type || ':' || (metadata->>'percent'), ' ' ORDER BY resource_type) FROM audit_events WHERE action LIKE '%.quota_notice'`))
	if !slices.Equal(got, []string{"organization:75", "project:75"}) {
		t.Errorf("notices = %v", got)
	}
}

func TestTheOperatorChoosesTheThresholds(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	percents := func(want ...any) {
		t.Helper()
		for _, r := range []response{admin.want(200, "GET", instanceOrganizations, nil), owner.want(200, "GET", owner.within("/usage"), nil)} {
			if got := r.value("notice_percents"); !slices.Equal(got.([]any), want) {
				t.Errorf("notice_percents = %v, want %v", got, want)
			}
		}
	}
	percents(75.0, 90.0, 100.0)
	for _, change := range []func(object) response{owner.limitOwn, owner.limitProject, func(o object) response { return owner.want(200, "PATCH", owner.at(""), o) }} {
		change(object{"quota_bytes": 1000, "quota_objects": 4})
	}
	admin.limits(owner.org, limits{}, limits{1000, 4})
	shows := func(state string, bytes, files any) {
		t.Helper()
		usage := owner.want(200, "GET", owner.within("/usage"), nil)
		me := owner.want(200, "GET", "/me", nil)
		member := fmt.Sprintf("organizations.%d.organization.", slices.Index(me.items("organizations", "organization.id"), owner.org))
		for _, at := range []struct {
			r    response
			path string
		}{
			{usage, "total."}, {usage, "data.0."}, {me, member}, {owner.want(200, "GET", owner.within(""), nil), ""}, {owner.want(200, "GET", owner.at(""), nil), ""},
			{owner.want(200, "GET", owner.within("/projects/app/buckets"), nil), "data.0."}, {admin.want(200, "GET", instanceOrganizations+"?search=olive-org&state="+state, nil), "data.0."},
		} {
			if at.r.value(at.path+"quota_state") != state || at.r.value(at.path+"bytes_notice_percent") != bytes || at.r.value(at.path+"objects_notice_percent") != files {
				t.Errorf("%s%s, want %s %v %v", at.path, at.r.body, state, bytes, files)
			}
		}
	}
	shows("ok", nil, nil)
	owner.put("a", strings.Repeat("x", 600))
	shows("ok", nil, nil)
	in.boot("PARCEL_QUOTA_NOTICE_PERCENTAGES=95,60")
	percents(60.0, 95.0, 100.0)
	shows("near_limit", 60.0, nil)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE organization_id IS NULL AND action = 'instance.quota_update' AND metadata = '{"kind": "notices", "from": [75, 90, 100], "to": [60, 95, 100]}'`); n != 1 {
		t.Error("the instance log does not show the new thresholds")
	}
	if r := owner.want(200, "GET", owner.within("/audit-events?action=instance.quota_update"), nil); len(r.items("data", "id")) != 0 {
		t.Errorf("the organization reads %s", r.body)
	}
	owner.put("b", strings.Repeat("x", 300))
	owner.noticed("bucket:bytes:60", "organization:bytes:60", "project:bytes:60")
	owner.put("c", "")
	shows("near_limit", 60.0, 60.0)
	owner.put("d", "")
	shows("reached", 60.0, 100.0)
	in.boot("PARCEL_QUOTA_NOTICE_PERCENTAGES=")
	percents(75.0, 90.0, 100.0)
	shows("reached", 90.0, 100.0)
}

func TestNoticesDoNotNameTheUploader(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitOwn(object{"quota_objects": 1})
	key := owner.s3(authz.S3Scopes, nil, nil)
	key.okS3("PUT", "/files/a", "x")
	owner.noticed("organization:objects:100")
	r := owner.want(200, "GET", owner.within("/audit-events?action=organization.quota_notice"), nil)
	if strings.Contains(string(r.body), key.keyID) || strings.Contains(string(r.body), owner.userID) || strings.Contains(string(r.body), owner.ip) {
		t.Errorf("event = %s", r.body)
	}
}

func TestOnlySavedFilesGiveNotice(t *testing.T) {
	t.Parallel()
	for name, announce := range map[string]func(place uploads) (held sending, finish func(uploaded response)){
		"browser": func(place uploads) (sending, func(response)) {
			return place.hold(place.file("large"), 90_000, 4096), nil
		},
		"S3": func(place uploads) (sending, func(response)) {
			return place.s3.hold(place.signedS3("large"), 90_000, 4096), nil
		},
		"browser in parts": func(place uploads) (sending, func(response)) {
			upload := place.begin("large")
			return place.hold(upload+"/parts/1", 90_000, 4096), func(r response) {
				place.want(200, "POST", upload+"/complete", object{"parts": []object{{"number": 1, "checksum_sha256": r.str("checksum_sha256")}}})
			}
		},
		"S3 in parts": func(place uploads) (sending, func(response)) {
			upload := place.startS3("large")
			return place.s3.hold(place.signedS3(upload+"&partNumber=1"), 90_000, 4096), func(r response) {
				place.s3.okS3("POST", "/"+place.name+"/"+upload, "<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"+r.Header.Get("ETag")+"</ETag></Part></CompleteMultipartUpload>")
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			in.firstAccount()
			owner := in.tenant("olive")
			place := owner.uploads()
			owner.limitOwn(object{"quota_bytes": 100_000, "quota_objects": 4})
			broken, _ := announce(place)
			owner.begin("never finished")
			in.eventually("the upload has its room", func() bool { return owner.reserved() >= 90_000 })
			owner.noticed()
			owner.put("small", "x")
			owner.noticed()
			_ = broken.body.CloseWithError(io.ErrUnexpectedEOF)
			<-broken.answer
			in.eventually("the room is free", func() bool { return owner.reserved() == 0 })
			owner.noticed()

			in.exec(`UPDATE multipart_uploads SET expires_at = now()`)
			in.sweep()
			held, finish := announce(place)
			r := held.finish(90_000 - 4096)
			if r.StatusCode >= 300 {
				t.Fatalf("the upload = %d %s", r.StatusCode, r.body)
			}
			if finish != nil {
				owner.noticed()
				finish(r)
			}
			owner.noticed("organization:bytes:90")
			owner.put("third", "")
			owner.noticed("organization:bytes:90", "organization:objects:75")
		})
	}
}
