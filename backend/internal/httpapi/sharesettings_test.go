package httpapi_test

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
)

const (
	hour = 3600
	day  = 24 * hour

	outsidePolicy = "share_policy_violation"
)

func (tn tenant) settings(ofProject bool) string {
	if ofProject {
		return "/orgs/" + tn.org + "/projects/" + tn.project + "/share-settings"
	}
	return "/orgs/" + tn.org + "/share-settings"
}

func (tn tenant) allow(bucketLevel bool, value any) response {
	tn.in.t.Helper()
	address := tn.settings(true)
	if bucketLevel {
		address = tn.at("/share-settings")
	}
	return tn.want(200, "PATCH", address, object{"share_attached_files": value})
}

func (tn tenant) linkRules() buckets.LinkRules {
	tn.in.t.Helper()
	var policy buckets.LinkPolicy = settings.NewStore(tn.in.pool)
	rules, err := policy.LinkRules(tn.in.t.Context(), tn.org, tn.project, tn.bucket)
	if err != nil {
		tn.in.t.Fatal(err)
	}
	return rules
}

func (tn tenant) set(ofProject bool, change object) response {
	tn.in.t.Helper()
	return tn.want(200, "PATCH", tn.settings(ofProject), change)
}

func (tn tenant) colleague(name, role string) tenant {
	tn.in.t.Helper()
	tn.client = tn.join(name, role)
	return tn
}

func (r response) lasts(path string, seconds int) {
	r.t.Helper()
	at, err := time.Parse(time.RFC3339, r.str(path))
	if left := time.Until(at) - time.Duration(seconds)*time.Second; err != nil || left > time.Minute || left < -time.Minute {
		r.t.Errorf("%s = %v, want %d seconds from now", path, r.value(path), seconds)
	}
}

func (r response) refuses(fields ...string) {
	r.t.Helper()
	if got := r.items("errors", "field"); !slices.Equal(got, fields) {
		r.t.Errorf("refused fields = %v, want %v: %s", got, fields, r.body)
	}
}

func (r response) decides(field string, value any, source string) {
	r.t.Helper()
	if got := r.value("effective." + field); got != value || r.str("sources."+field) != source {
		r.t.Errorf("%s = %v from %s, want %v from %s", field, got, r.str("sources."+field), value, source)
	}
}

func (in *instance) event(action, id string, into any) {
	in.t.Helper()
	raw := in.text(`SELECT metadata::text FROM audit_events WHERE action = $1 AND resource_id = $2::uuid ORDER BY created_at DESC, id DESC LIMIT 1`, action, id)
	if err := json.Unmarshal([]byte(raw), into); err != nil {
		in.t.Fatal(err)
	}
}

func TestShareSettings(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	dave := owner.colleague("dave", "developer")
	first := owner.want(200, "GET", owner.settings(false), nil)
	first.decides("default_expires_in_seconds", 30.0*day, "default")
	first.decides("max_expires_in_seconds", 30.0*day, "default")
	first.decides("visibility", "public", "default")
	if first.value("updated_at") != nil || first.value("settings.folder") != nil {
		t.Errorf("untouched settings = %s", first.body)
	}

	owner.set(false, object{"max_expires_in_seconds": 7 * day, "default_expires_in_seconds": hour, "folder": "org", "naming": "original", "default_bucket_id": owner.bucket})
	seen := dave.want(200, "GET", dave.settings(true), nil)
	seen.decides("default_expires_in_seconds", 1.0*hour, "organization")
	seen.decides("folder", "org", "organization")
	seen.decides("default_bucket_id", owner.bucket, "organization")
	seen.decides("date_pattern", "none", "default")
	changed := owner.set(true, object{"default_expires_in_seconds": 2 * day, "max_expires_in_seconds": 3 * day, "folder": "", "require_password": true})
	changed.decides("default_expires_in_seconds", 2.0*day, "project")
	changed.decides("max_expires_in_seconds", 3.0*day, "project")
	changed.decides("folder", "", "project")
	changed.decides("naming", "original", "organization")
	changed.decides("visibility", "password", "project")
	owner.want(200, "GET", owner.settings(false), nil).decides("folder", "org", "organization")
	owner.set(true, object{"folder": nil, "require_password": nil}).decides("folder", "org", "organization")
	var recorded struct{ Before, After map[string]any }
	if in.event("share_settings.update", owner.project, &recorded); recorded.Before["folder"] != "" || recorded.After["folder"] != nil || recorded.Before["require_password"] != true || recorded.After["max_expires_in_seconds"] != 3.0*day {
		t.Errorf("audit = %+v", recorded)
	}

	owner.refused(422, outsidePolicy, "PATCH", owner.settings(true), object{"max_expires_in_seconds": 0}).refuses("max_expires_in_seconds")
	owner.refused(422, outsidePolicy, "PATCH", owner.settings(true), object{"default_expires_in_seconds": 4 * day}).refuses("default_expires_in_seconds")
	owner.refused(422, outsidePolicy, "PATCH", owner.settings(false), object{"default_expires_in_seconds": 0}).refuses("default_expires_in_seconds")
	owner.set(false, object{"require_password": true, "members_may_override": false, "projects_may_override": false})
	owner.refused(422, outsidePolicy, "PATCH", owner.settings(true), object{"require_password": false, "members_may_override": true}).refuses("require_password", "members_may_override")
	owner.refused(422, outsidePolicy, "PATCH", owner.settings(true), object{"folder": "own", "naming": "random"}).refuses("naming", "folder")
	owner.want(200, "GET", owner.settings(true), nil).decides("default_expires_in_seconds", 1.0*hour, "organization")

	other := in.tenant("carl")
	elsewhere := owner.want(201, "POST", "/orgs/"+owner.org+"/projects", object{"name": "Other", "slug": "other"}).str("id")
	inOther := owner
	inOther.project = elsewhere
	if r := inOther.want(200, "GET", inOther.settings(true), nil); r.value("effective.default_bucket_id") != nil {
		t.Errorf("a project defaults to a bucket of another one: %s", r.body)
	}
	outside := owner.want(201, "POST", "/orgs/"+owner.org+"/projects/"+elsewhere+"/buckets", object{"name": "outside", "visibility": "private"}).str("id")
	untouched := in.fingerprint(owner.org)
	for name, change := range map[string]object{
		"foreign bucket":     {"default_bucket_id": other.bucket},
		"other project":      {"default_bucket_id": outside},
		"not a bucket":       {"default_bucket_id": "files"},
		"too short":          {"default_expires_in_seconds": 59},
		"negative":           {"max_expires_in_seconds": -1},
		"unknown visibility": {"visibility": "link"},
		"unknown naming":     {"naming": "uuid"},
		"unknown pattern":    {"date_pattern": "DD.MM.YYYY"},
		"folder above":       {"folder": "../up"},
		"wrong level":        {"projects_may_override": false},
		"unknown setting":    {"delete_objects": true},
	} {
		if r := owner.send("PATCH", owner.settings(true), change); r.StatusCode != 422 && r.StatusCode != 400 {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	owner.refused(422, "validation_failed", "PATCH", owner.settings(false), object{"default_bucket_id": other.bucket}).refuses("default_bucket_id")
	for _, ofProject := range []bool{false, true} {
		dave.refused(403, "permission_denied", "PATCH", dave.settings(ofProject), object{"max_expires_in_seconds": 0})
	}
	dave.refused(403, "permission_denied", "GET", dave.settings(false), nil)
	if after := in.fingerprint(owner.org); after["share_settings"] != untouched["share_settings"] || after["audit_events"] != untouched["audit_events"] {
		t.Error("a refused change was stored")
	}

	owner.want(204, "DELETE", owner.at(""), nil)
	if r := owner.want(200, "GET", owner.settings(false), nil); r.value("settings.default_bucket_id") != nil || r.str("settings.folder") != "org" {
		t.Errorf("after the bucket was deleted = %s", r.body)
	}
}

func TestSharePolicyHoldsForEveryone(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	file := func(fields object) object {
		body := object{"bucket_id": owner.bucket, "key": "a.txt"}
		for name, value := range fields {
			body[name] = value
		}
		return body
	}
	owner.want(201, "POST", owner.sharing(""), file(nil)).lasts("expires_at", 30*day)
	for name, at := range map[string]any{"permanent": nil, "31 days": time.Now().Add(31 * day * time.Second)} {
		t.Log(name)
		owner.refused(422, outsidePolicy, "POST", owner.sharing(""), file(object{"expires_at": at})).refuses("expires_at")
	}
	owner.refused(422, "validation_failed", "POST", owner.sharing(""), object{"key": "a.txt"}).refuses("bucket_id")
	owner.refused(422, outsidePolicy, "POST", owner.sharing(""), file(object{"visibility": "password"})).refuses("password")

	owner.set(false, object{"max_expires_in_seconds": 0, "default_bucket_id": owner.bucket})
	permanent := owner.want(201, "POST", owner.sharing(""), object{"key": "a.txt", "expires_at": nil})
	if permanent.value("expires_at") != nil {
		t.Errorf("permanent = %s", permanent.body)
	}
	old, short := owner.sharing("/"+permanent.str("id")), owner.link("a.txt", object{"expires_at": time.Now().Add(time.Hour), "password": secret})
	owner.set(true, object{"max_expires_in_seconds": day, "require_password": true})
	owner.want(200, "PATCH", old, object{"show_sender": true})
	in.visitor().want(200, "GET", permanent.str("file_url"), nil)
	owner.refused(422, outsidePolicy, "PATCH", owner.sharing("/"+short.id), object{"expires_at": time.Now().Add(2 * day * time.Second)}).refuses("expires_at")
	owner.refused(422, outsidePolicy, "PATCH", owner.sharing("/"+short.id), object{"expires_at": nil, "password": nil}).refuses("expires_at", "password")
	owner.want(200, "PATCH", owner.sharing("/"+short.id), object{"expires_at": time.Now().Add(20 * time.Hour)})
	owner.want(200, "PATCH", old, object{"expires_at": time.Now().Add(100 * day * time.Second)})

	before := in.fingerprint(owner.org)
	owner.refused(422, outsidePolicy, "POST", owner.sharing(""), file(nil)).refuses("password")
	owner.refused(422, outsidePolicy, "POST", owner.at("/shares"), "text").refuses("password")
	owner.refused(422, outsidePolicy, "POST", owner.at("/shares?visibility=public"), "text").refuses("visibility")
	owner.refused(422, outsidePolicy, "POST", owner.at("/shares?expires_in_seconds=0"), "text", "X-Share-Password: "+secret).refuses("expires_in_seconds")
	if after := in.fingerprint(owner.org); after["objects"] != before["objects"] || after["share_links"] != before["share_links"] {
		t.Error("a refused request stored something")
	}
	guarded := owner.want(201, "POST", owner.at("/shares"), "text", "X-Share-Password: "+secret)
	if guarded.lasts("share.expires_at", day); guarded.value("share.password_protected") != true {
		t.Errorf("upload = %s", guarded.body)
	}
	if kept := owner.want(201, "POST", owner.at("/shares?visibility=members"), "text"); kept.value("share") != nil {
		t.Errorf("upload for members = %s", kept.body)
	}

	owner.set(true, object{"require_password": nil, "members_may_override": false, "folder": "inbox", "date_pattern": "YYYY/MM/DD", "naming": "original"})
	uploads := owner.at("/shares?filename=note.txt")
	if key := owner.want(201, "POST", uploads, "text").str("object.key"); !regexp.MustCompile(`^inbox/20\d\d/[01]\d/[0-3]\d/note\.txt$`).MatchString(key) {
		t.Errorf("key = %s", key)
	}
	owner.refused(422, outsidePolicy, "POST", uploads+"&folder=other&naming=random&date_pattern=none", "text").refuses("naming", "folder", "date_pattern")
	owner.want(201, "POST", owner.sharing(""), file(object{"expires_at": time.Now().Add(time.Hour)}))

	owner.set(true, object{"visibility": "members"})
	owner.refused(422, outsidePolicy, "POST", owner.sharing(""), file(nil)).refuses("visibility")
	owner.refused(422, outsidePolicy, "POST", owner.sharing(""), file(object{"visibility": "public"})).refuses("visibility")
	owner.refused(422, outsidePolicy, "POST", uploads+"&visibility=public", "text").refuses("visibility")
	owner.set(true, object{"members_may_override": nil})
	owner.refused(422, outsidePolicy, "POST", owner.sharing(""), file(nil)).refuses("visibility")
	owner.want(201, "POST", owner.sharing(""), file(object{"visibility": "public"}))
}

func TestFilesForMembersNeedAPrivateBucket(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.want(200, "PATCH", owner.at(""), object{"visibility": "public"})
	stored := in.fingerprint(owner.org)
	owner.refused(409, "bucket_is_public", "POST", owner.at("/shares?visibility=members"), "text")
	owner.refused(409, "bucket_is_public", "POST", owner.at("/sharex-config"), object{"name": "Desk", "expires_at": nil, "upload": object{"visibility": "members"}})
	if after := in.fingerprint(owner.org); after["objects"] != stored["objects"] || after["api_keys"] != stored["api_keys"] {
		t.Error("a refused request stored something")
	}
	owner.set(true, object{"visibility": "members"})
	owner.refused(409, "bucket_is_public", "POST", owner.at("/shares"), "text")
	owner.want(200, "PATCH", owner.at(""), object{"visibility": "private"})
	owner.want(201, "POST", owner.at("/shares"), "text")
}

func TestUploadLifetimeComesFromTheClosestLevel(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	dave, carl := owner.colleague("dave", "developer"), owner.colleague("carl", "developer")
	made := dave.want(201, "POST", dave.at("/sharex-config"), object{"name": "Desk", "expires_at": nil})
	key := in.keyClient(strings.TrimPrefix(made.str("Headers.Authorization"), "Bearer "))
	address := "/orgs/" + owner.org + "/api-keys/" + in.text(`SELECT id::text FROM api_keys WHERE name = 'Desk'`)
	uploads := owner.at("/shares")
	upload := func(query string, seconds int) {
		t.Helper()
		key.want(201, "POST", uploads+query, "text").lasts("share.expires_at", seconds)
	}
	upload("", 30*day)
	owner.set(false, object{"default_expires_in_seconds": 10 * day})
	upload("", 10*day)
	owner.set(true, object{"default_expires_in_seconds": 5 * day})
	upload("", 5*day)
	if r := dave.want(200, "PATCH", address, object{"share_expires_in_seconds": 20 * day}); r.value("share_expires_in_seconds") != 20.0*day {
		t.Errorf("key = %s", r.body)
	}
	upload("", 20*day)
	upload("?expires_in_seconds=7200", 2*hour)
	rotated := dave.want(200, "POST", address+"/rotate", object{"grace_period_seconds": 0})
	key = in.keyClient(rotated.str("token"))
	upload("", 20*day)
	owner.set(false, object{"max_expires_in_seconds": 15 * day})
	upload("", 15*day)
	key.refused(422, outsidePolicy, "POST", uploads+"?expires_in_seconds=1728000", "text").refuses("expires_in_seconds")

	dave.refused(422, outsidePolicy, "PATCH", address, object{"share_expires_in_seconds": 0}).refuses("share_expires_in_seconds")
	dave.refused(422, "validation_failed", "PATCH", address, object{"share_expires_in_seconds": 59}).refuses("share_expires_in_seconds")
	dave.refused(422, "validation_failed", "PATCH", address, object{}).refuses("share_expires_in_seconds")
	carl.refused(403, "permission_denied", "PATCH", address, object{"share_expires_in_seconds": 60})
	owner.refused(422, outsidePolicy, "POST", owner.at("/sharex-config"), object{"name": "Long", "expires_at": nil, "upload": object{"expires_in_seconds": 0}}).refuses("expires_in_seconds")
	owner.refused(422, outsidePolicy, "POST", "/orgs/"+owner.org+"/api-keys",
		object{"name": "Long", "scopes": []string{"shares.create"}, "expires_at": nil, "share_expires_in_seconds": 0}).refuses("share_expires_in_seconds")

	owner.set(false, object{"max_expires_in_seconds": 0})
	owner.want(200, "PATCH", address, object{"share_expires_in_seconds": 0})
	if r := key.want(201, "POST", uploads, "text"); r.value("share.expires_at") != nil {
		t.Errorf("a permanent link = %s", r.body)
	}
	if r := dave.want(201, "POST", "/orgs/"+owner.org+"/api-keys",
		object{"name": "Project", "scopes": []string{"shares.create"}, "project_id": owner.project, "expires_at": nil, "share_expires_in_seconds": hour}); r.value("api_key.share_expires_in_seconds") != 1.0*hour {
		t.Errorf("key = %s", r.body)
	} else {
		in.keyClient(r.str("token")).want(200, "GET", owner.settings(true), nil).decides("default_expires_in_seconds", 1.0*hour, "api_key")
	}
	var recorded struct{ Before, After map[string]any }
	if in.event("api_key.update", address[strings.LastIndex(address, "/")+1:], &recorded); recorded.Before["share_expires_in_seconds"] != 20.0*day || recorded.After["share_expires_in_seconds"] != 0.0 {
		t.Errorf("audit = %+v", recorded)
	}
	dave.want(200, "PATCH", address, object{"share_expires_in_seconds": nil})
	upload("", 5*day)
	owner.want(204, "DELETE", address, nil)
	dave.refused(409, "api_key_revoked", "PATCH", address, object{"share_expires_in_seconds": 60})
}

func TestAttachedFilesNeedAnExplicitPermission(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	dave, ofBucket := owner.colleague("dave", "developer"), owner.at("/share-settings")
	check := func(want bool, source string) {
		t.Helper()
		dave.want(200, "GET", ofBucket, nil).decides("share_attached_files", want, source)
		if got := owner.linkRules(); got.AttachedFiles != want || got.CheckAttached(false) == nil || (got.CheckAttached(true) == nil) != want {
			t.Errorf("rules = %+v, want attached files %v", got, want)
		}
	}
	check(false, "default")

	owner.refused(422, "validation_failed", "PATCH", owner.settings(false), object{"share_attached_files": true}).refuses("share_attached_files")
	owner.refused(422, "validation_failed", "PATCH", ofBucket, object{"share_attached_files": true, "max_expires_in_seconds": 0}).refuses("share_attached_files")
	for _, address := range []string{owner.settings(true), ofBucket} {
		dave.refused(403, "permission_denied", "PATCH", address, object{"share_attached_files": true})
		in.keyClient(second(owner.key([]string{"shares.create", "bucket:update"}, nil))).refused(403, "session_required", "PATCH", address, object{"share_attached_files": true})
	}
	check(false, "default")

	owner.allow(false, true).decides("share_attached_files", true, "project")
	check(true, "project")
	owner.allow(true, false).decides("share_attached_files", false, "bucket")
	check(false, "bucket")
	owner.allow(false, nil)
	owner.allow(true, true)
	check(true, "bucket")
	var recorded struct{ Before, After map[string]any }
	if in.event("share_settings.update", owner.bucket, &recorded); recorded.Before["share_attached_files"] != false || recorded.After["share_attached_files"] != true {
		t.Errorf("audit = %+v", recorded)
	}
	sibling := owner
	sibling.bucket = owner.want(201, "POST", "/orgs/"+owner.org+"/projects/"+owner.project+"/buckets", object{"name": "sibling", "visibility": "private"}).str("id")
	if sibling.linkRules().AttachedFiles || in.tenant("carl").linkRules().AttachedFiles {
		t.Error("allowing one bucket allowed another one")
	}
	owner.set(false, object{"max_expires_in_seconds": hour})
	if got := owner.linkRules(); got.Longest != time.Hour || !got.AttachedFiles {
		t.Errorf("rules = %+v, want those of the organization and the bucket", got)
	}
	owner.allow(true, nil)
	check(false, "default")

	sibling.allow(true, true)
	owner.want(204, "DELETE", sibling.at(""), nil)
	if left := in.count(`SELECT count(*) FROM share_settings WHERE bucket_id = $1`, sibling.bucket); left != 0 {
		t.Error("a deleted bucket left its sharing settings")
	}
}

func TestSignedURLsFollowTheSharingSettings(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "content")
	visitor := in.visitor()
	ask := func(method string, seconds int) object {
		return object{"method": method, "key": "a.txt", "expires_in_seconds": seconds}
	}
	methods := []string{"GET", "PUT"}

	viewer := owner.join("vera", "viewer")
	viewer.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	viewer.refused(403, "permission_denied", "POST", owner.at("/presign"), ask("GET", 60))
	for _, c := range []struct {
		scopes authz.Set
		method string
		open   bool
	}{
		{authz.Set{authz.ObjectRead}, "GET", false},
		{authz.Set{authz.ObjectWrite, authz.SharesCreate}, "GET", false},
		{authz.Set{authz.ObjectRead, authz.SharesCreate}, "GET", true},
		{authz.Set{authz.ObjectRead, authz.SharesCreate}, "PUT", false},
		{authz.Set{authz.ObjectWrite}, "PUT", true},
	} {
		_, token := owner.key(c.scopes, nil)
		if key := in.keyClient(token); c.open {
			key.want(200, "POST", owner.at("/presign"), ask(c.method, 60))
		} else {
			key.refused(403, "permission_denied", "POST", owner.at("/presign"), ask(c.method, 60))
		}
	}

	for _, change := range []object{
		{"max_expires_in_seconds": hour, "default_expires_in_seconds": nil, "members_may_override": nil},
		{"max_expires_in_seconds": day, "default_expires_in_seconds": hour, "members_may_override": false},
	} {
		owner.set(false, change)
		for _, method := range methods {
			owner.want(200, "POST", owner.at("/presign"), ask(method, hour))
			owner.refused(422, outsidePolicy, "POST", owner.at("/presign"), ask(method, hour+1)).refuses("expires_in_seconds")
		}
	}
	owner.set(false, object{"max_expires_in_seconds": 0, "default_expires_in_seconds": nil, "members_may_override": nil})
	owner.want(200, "POST", owner.at("/presign"), ask("GET", 7*day))

	read, write, link, preview := owner.presign(nil).str("url"), owner.presign(object{"method": "PUT", "key": "b.txt"}).str("url"), owner.link("a.txt", nil), owner.preview("a.txt")
	visitor.want(200, "GET", read, nil)
	refused := func(source string) {
		t.Helper()
		owner.want(200, "GET", owner.settings(true), nil).decides("require_revocable_links", true, source)
		for _, method := range methods {
			owner.refused(403, "presigned_links_off", "POST", owner.at("/presign"), ask(method, 60))
		}
		visitor.refused(403, "presigned_links_off", "GET", read, nil)
		visitor.refused(403, "presigned_links_off", "PUT", write, "planted")
		visitor.want(200, "GET", link.url+"/raw", nil)
		owner.want(200, "GET", preview, nil)
		owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	}
	owner.set(false, object{"require_revocable_links": true})
	refused("organization")
	owner.refused(422, outsidePolicy, "PATCH", owner.settings(true), object{"require_revocable_links": false}).refuses("require_revocable_links")
	owner.set(false, object{"require_revocable_links": nil})
	visitor.want(200, "GET", read, nil)
	owner.set(true, object{"require_revocable_links": true})
	refused("project")
	owner.want(404, "GET", owner.at("/objects/metadata?key=b.txt"), nil)
}

func TestSignedURLsCannotAvoidAPassword(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	visitor, elsewhere := in.visitor(), owner
	elsewhere.bucket = owner.want(201, "POST", "/orgs/"+owner.org+"/projects/"+owner.project+"/buckets", object{"name": "elsewhere"}).str("id")
	for _, tn := range []tenant{owner, elsewhere} {
		tn.put("a.txt", "content")
		tn.put("b.txt", "content")
	}
	type file struct {
		tenant
		key, read, write, preview string
	}
	sign := func(tn tenant, key string) file {
		return file{tn, key, tn.presign(object{"key": key}).str("url"), tn.presign(object{"key": key, "method": "PUT"}).str("url"), tn.preview(key)}
	}
	shared, sibling, namesake := sign(owner, "a.txt"), sign(owner, "b.txt"), sign(elsewhere, "a.txt")
	ask := func(f file, method string) object {
		return object{"method": method, "key": f.key, "expires_in_seconds": 60}
	}
	open := func(files ...file) {
		t.Helper()
		for _, f := range files {
			f.want(200, "POST", f.at("/presign"), ask(f, "GET"))
			visitor.want(200, "GET", f.read, nil)
			visitor.want(200, "HEAD", f.read, nil)
		}
	}
	closed := func(code string, files ...file) {
		t.Helper()
		for _, f := range files {
			f.refused(403, code, "POST", f.at("/presign"), ask(f, "GET"))
			visitor.refused(403, code, "GET", f.read, nil)
			visitor.refused(403, code, "GET", f.read, nil, "Range: bytes=0-0")
			visitor.want(403, "HEAD", f.read, nil)
			f.want(200, "POST", f.at("/presign"), ask(f, "PUT"))
			visitor.want(200, "PUT", f.write, "content")
			f.want(200, "GET", f.preview, nil)
			f.want(200, "GET", f.at("/objects/content?key="+f.key), nil)
		}
	}
	open(shared, sibling, namesake)

	const byPolicy, byLink = "unprotected_links_off", "object_password_protected"
	for _, c := range []struct {
		change object
		closed bool
	}{
		{object{"require_password": true}, true},
		{object{"visibility": "password", "members_may_override": false}, true},
		{object{"visibility": "members", "members_may_override": false}, true},
		{object{"visibility": "password"}, false},
		{object{"visibility": "members"}, false},
		{object{"members_may_override": false}, false},
	} {
		for _, ofProject := range []bool{false, true} {
			owner.set(ofProject, c.change)
			if c.closed {
				closed(byPolicy, shared, sibling, namesake)
			} else {
				open(shared, sibling, namesake)
			}
			owner.set(ofProject, object{"require_password": nil, "visibility": nil, "members_may_override": nil})
			open(shared, sibling, namesake)
		}
	}

	owner.link("a.txt", nil)
	open(shared, sibling, namesake)
	l := owner.link("a.txt", object{"password": secret})
	protected := func() {
		t.Helper()
		closed(byLink, shared)
		open(sibling, namesake)
	}
	protected()
	owner.publish()
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
	protected()
	owner.put("a.txt", "a newer version")
	protected()
	address := owner.sharing("/" + l.id)
	owner.want(204, "DELETE", address, nil)
	open(shared)
	owner.want(200, "POST", address+"/restore", nil)
	protected()
	owner.want(200, "PATCH", address, object{"password": nil})
	open(shared)
	owner.want(200, "PATCH", address, object{"password": secret})
	protected()
	for _, ends := range []string{"expires_at = now() - interval '1 second'", "max_downloads = 1, downloads = 1"} {
		in.exec(`UPDATE share_links SET `+ends+` WHERE id = $1`, l.id)
		open(shared)
		in.exec(`UPDATE share_links SET expires_at = NULL, max_downloads = NULL WHERE id = $1`, l.id)
		protected()
	}
	owner.want(204, "DELETE", owner.at("/objects?key=a.txt"), nil)
	owner.put("a.txt", "another file")
	open(shared)
}

func TestAStoppedSignedURLGivesNoReason(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, visitor := in.tenant("olive"), in.visitor()
	owner.put("a.txt", "content")
	signed := func(method string) string {
		return owner.presign(object{"method": method, "expires_in_seconds": 7200}).str("url")
	}
	read, write, preview := signed("GET"), signed("PUT"), owner.preview("a.txt")
	var first response
	stopped := func(code, address string) {
		t.Helper()
		page := visitor.want(403, "GET", address, nil, browser)
		page.mentions("<title>This link no longer works</title>", "<h1>This link no longer works</h1>", "Ask whoever sent it for a new one.")
		page.Header.Del("Date")
		page.Header.Del("X-Request-Id")
		if first.Response == nil {
			first = page
		}
		if string(page.body) != string(first.body) || !reflect.DeepEqual(page.Header, first.Header) {
			t.Errorf("the page for %s differs from that of another reason: %v, not %v", code, page.Header, first.Header)
		}
		if h := page.Header; h.Get("Content-Type") != "text/html; charset=utf-8" || h.Get("Cache-Control") != "no-store" || h.Get("Vary") != "Accept" || !strings.HasPrefix(h.Get("Content-Security-Policy"), "sandbox;") || len(page.Cookies()) != 0 {
			t.Errorf("page headers = %v", h)
		}
		if head := visitor.want(403, "HEAD", address, nil, browser); len(head.body) != 0 {
			t.Errorf("HEAD body = %s", head.body)
		}
		if r := visitor.refused(403, code, "GET", address, nil, "Accept: image/avif,*/*"); r.Header.Get("Vary") != "Accept" {
			t.Errorf("problem headers = %v", r.Header)
		}
		owner.want(200, "GET", preview, nil, browser)
	}
	short := owner.presign(object{"expires_in_seconds": 1}).str("url")
	in.eventually("the link expires", func() bool { return visitor.send("GET", short, nil).StatusCode == 403 })
	stopped("signature_expired", short)
	for _, wrong := range []string{read + "x", write, strings.Replace(read, "a.txt", "missing.txt", 1)} {
		stopped("signature_invalid", wrong)
	}
	visitor.refused(403, "signature_invalid", "PUT", read, "planted", browser)
	for code, change := range map[string]object{
		"presigned_links_off":    {"require_revocable_links": true},
		"unprotected_links_off":  {"require_password": true},
		"share_policy_violation": {"max_expires_in_seconds": 3600},
	} {
		owner.set(false, change)
		stopped(code, read)
		stopped("signature_expired", short)
		stopped("signature_invalid", read+"x")
		if code != "unprotected_links_off" {
			visitor.refused(403, code, "PUT", write, "planted", browser)
		}
		owner.set(false, object{"require_revocable_links": nil, "require_password": nil, "max_expires_in_seconds": nil})
		visitor.want(200, "GET", read, nil, browser)
	}
	owner.link("a.txt", object{"password": secret})
	stopped("object_password_protected", read)

	in.exec(`UPDATE objects SET moderation_state = 'quarantined' WHERE key = 'a.txt'`)
	visitor.want(404, "GET", read, nil, browser).mentions("<h1>This file is not available</h1>")
}
