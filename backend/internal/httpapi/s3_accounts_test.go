package httpapi_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func created(in *instance, r response) s3Client {
	return s3Client{client: in.visitor(), keyID: r.str("s3_key.id"), accessKey: r.str("s3_key.access_key_id"), secret: r.str("secret_access_key")}
}

func (tn tenant) serviceS3(account string, scopes any, limits object) s3Client {
	tn.in.t.Helper()
	return created(tn.in, tn.want(201, "POST", tn.within("/service-accounts/"+account+"/s3-keys"), extended(object{"name": "s3", "scopes": scopes, "bucket_id": tn.bucket}, limits)))
}

func TestScopesOfS3KeysOfServiceAccounts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "a")
	person := owner.s3(authz.S3Scopes, nil, nil)
	anything := authz.Set{}
	needs := map[string]authz.Set{
		"HeadBucket": anything, "CreateBucket": anything, "GetBucketLocation": anything, "GetBucketVersioning": anything,
		"ListObjects": {authz.ObjectList}, "ListObjectsV2": {authz.ObjectList}, "ListMultipartUploads": {authz.ObjectList, authz.ObjectWrite},
		"GetObject": {authz.ObjectRead}, "HeadObject": {authz.ObjectRead}, "GetObjectTagging": {authz.ObjectRead},
		"PutObject": {authz.ObjectWrite}, "CopyObject": {authz.ObjectWrite, authz.ObjectRead}, "UploadPartCopy": {authz.ObjectWrite, authz.ObjectRead},
		"CreateMultipartUpload": {authz.ObjectWrite}, "UploadPart": {authz.ObjectWrite}, "ListParts": {authz.ObjectWrite},
		"CompleteMultipartUpload": {authz.ObjectWrite}, "AbortMultipartUpload": {authz.ObjectWrite},
		"DeleteObject": {authz.ObjectDelete}, "DeleteObjects": {authz.ObjectDelete},
	}
	all := authz.ServiceAccountS3Scopes
	for subset := 1; subset < 1<<len(all); subset++ {
		var scopes authz.Set
		for i, scope := range all {
			if subset&(1<<i) != 0 {
				scopes = append(scopes, scope)
			}
		}
		key := owner.serviceS3(owner.serviceAccount(fmt.Sprint("robot ", subset), owner.role("developer")), scopes, nil)
		_, upload, _ := strings.Cut(person.multipart("big.bin"), "uploadId=")
		requests := s3Requests("files", upload)
		for _, name := range slices.Backward(slices.Sorted(maps.Keys(requests))) {
			r := requests[name]
			for _, how := range []signing{{}, presigned} {
				answer := key.sign(how, r.method, r.path, r.body, r.headers...)
				denied := answer.s3Code() == "AccessDenied" || r.method == "HEAD" && answer.StatusCode == 403
				if want := name == "ListBuckets" || !scopes.Covers(needs[name]); denied != want {
					t.Errorf("%s with %v (presigned %v) = %d %s, want denied %v", name, scopes, how == presigned, answer.StatusCode, answer.body, want)
				}
			}
		}
	}
}

func TestPrefixOfAnS3Key(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	for _, key := range []string{"team-a/in.txt", "team-a/deep/in.txt", "team-abc/out.txt", "team-b/out.txt", "out.txt"} {
		owner.put(key, "content of "+key)
	}
	key := owner.serviceS3(owner.serviceAccount("ci", owner.role("developer")), authz.ServiceAccountS3Scopes, object{"prefix": "team-a/"})
	person := owner.s3(authz.S3Scopes, nil, nil)
	foreign := person.multipart("team-b/big.bin")
	upload := foreign[strings.Index(foreign, "uploadId="):]
	list := func(keys ...string) string {
		out := "<Delete>"
		for _, key := range keys {
			out += "<Object><Key>" + key + "</Key></Object>"
		}
		return out + "</Delete>"
	}
	const inside, outside = "X-Amz-Copy-Source: /files/team-a/in.txt", "X-Amz-Copy-Source: /files/team-b/out.txt"

	refused := []s3Request{
		{method: "GET", path: "/files"}, {method: "GET", path: "/files?prefix="}, {method: "GET", path: "/files?prefix=team-a"}, {method: "GET", path: "/files?prefix=team-abc/"},
		{method: "GET", path: "/files?prefix=team-&delimiter=/"}, {method: "GET", path: "/files?marker=team-a/"},
		{method: "GET", path: "/files?list-type=2"}, {method: "GET", path: "/files?list-type=2&prefix=team-a"}, {method: "GET", path: "/files?list-type=2&start-after=team-a/"},
		{method: "GET", path: "/files?uploads"}, {method: "GET", path: "/files?uploads&prefix=team-b/"}, {method: "GET", path: "/files?uploads&key-marker=team-a/"},
		{method: "PUT", path: "/files/new.txt", headers: []string{inside}}, {method: "PUT", path: "/files/team-a/stolen.txt", headers: []string{outside}},
		{method: "PUT", path: "/files/team-a", body: "planted"},
	}
	for _, target := range []string{"/files/out.txt", "/files/team-b/out.txt", "/files/team-abc/out.txt"} {
		refused = append(refused, s3Request{method: "GET", path: target}, s3Request{method: "HEAD", path: target}, s3Request{method: "GET", path: target + "?tagging"},
			s3Request{method: "PUT", path: target, body: "planted"}, s3Request{method: "DELETE", path: target}, s3Request{method: "POST", path: target + "?uploads"})
	}
	refused = append(refused, s3Request{method: "PUT", path: foreign, body: "planted"}, s3Request{method: "PUT", path: foreign, headers: []string{inside}},
		s3Request{method: "GET", path: "/files/team-b/big.bin?" + upload}, s3Request{method: "DELETE", path: "/files/team-b/big.bin?" + upload},
		s3Request{method: "POST", path: "/files/team-b/big.bin?" + upload, body: `<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"x"</ETag></Part></CompleteMultipartUpload>`},
		s3Request{method: "PUT", path: key.multipart("team-a/stolen.bin"), headers: []string{outside}})
	untouched := in.fingerprint(owner.org)
	for _, r := range refused {
		for _, how := range []signing{{}, presigned} {
			key.refusedS3(403, "AccessDenied", how, r.method, r.path, r.body, r.headers...)
		}
	}
	key.refusedS3(404, "NoSuchUpload", signing{}, "PUT", "/files/team-a/x?partNumber=1&"+upload, "planted")
	if answer := key.sign(signing{}, "GET", "/files/team-a/../team-b/out.txt", ""); answer.StatusCode < 400 || strings.Contains(string(answer.body), "content of") {
		t.Errorf("a path with dots leaves the prefix: %d %s", answer.StatusCode, answer.body)
	}
	if answer := key.sign(signing{}, "GET", "/files?prefix=team-a/&prefix=", ""); answer.StatusCode != 400 {
		t.Errorf("two prefixes = %d %s", answer.StatusCode, answer.body)
	}
	if after := in.fingerprint(owner.org); !maps.Equal(untouched, after) {
		t.Errorf("a refused request changed the organization:\nbefore %v\nafter  %v", untouched, after)
	}

	for _, path := range []string{"/files?prefix=team-a/", "/files?list-type=2&prefix=team-a/", "/files?list-type=2&prefix=team-a/&start-after=a"} {
		for _, how := range []signing{{}, presigned} {
			answer := string(key.sign(how, "GET", path, "").body)
			if !strings.Contains(answer, "<Key>team-a/in.txt</Key>") || !strings.Contains(answer, "<Key>team-a/deep/in.txt</Key>") || strings.Contains(answer, "out.txt") {
				t.Errorf("%s = %s", path, answer)
			}
		}
	}
	if answer := string(key.okS3("GET", "/files?prefix=team-a/deep/", "").body); strings.Contains(answer, "<Key>team-a/in.txt</Key>") || !strings.Contains(answer, "deep/in.txt") {
		t.Errorf("a longer prefix = %s", answer)
	}
	if answer := string(key.okS3("GET", "/files?uploads&prefix=team-a/", "").body); strings.Contains(answer, "team-b") || !strings.Contains(answer, "team-a/stolen.bin") {
		t.Errorf("uploads = %s", answer)
	}
	if got := string(key.okS3("GET", "/files/team-a/in.txt", "").body); got != "content of team-a/in.txt" {
		t.Errorf("own file = %q", got)
	}
	key.okS3("PUT", "/files/team-a/new.txt", "new")
	if answer := key.sign(signing{}, "PUT", "/files/team-a/copy.txt", "", inside); answer.StatusCode != 200 {
		t.Errorf("a copy inside = %d %s", answer.StatusCode, answer.body)
	}
	answer := string(key.okS3("POST", "/files?delete", list("team-a/new.txt", "team-b/out.txt", "out.txt", "team-a/copy.txt")).body)
	if strings.Count(answer, "<Deleted>") != 2 || strings.Count(answer, "<Code>AccessDenied</Code>") != 2 {
		t.Errorf("delete = %s", answer)
	}
	if n := in.count(`SELECT count(*) FROM objects WHERE key IN ('team-b/out.txt', 'out.txt')`); n != 2 {
		t.Error("a file outside of the prefix is gone")
	}
}

func TestS3KeysOfServiceAccounts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	other := owner.secondProject()
	owner.put("a.txt", "a")
	other.put("a.txt", "a")
	account := owner.serviceAccount("Deploys", owner.role("developer"))
	keys := owner.within("/service-accounts/" + account + "/s3-keys")
	body := object{"name": "ci", "scopes": []string{"object:read"}, "bucket_id": owner.bucket}
	for field, wrong := range map[string][]any{
		"bucket_id":  {nil, stranger.bucket, owner.project, "files"},
		"prefix":     {"", "team-a", "/team-a/", "../team-a/", "a\x00/", strings.Repeat("x", 1024) + "/"},
		"scopes":     {[]string{}, []string{"bucket:read"}, []string{"object:read", "object:read"}, []string{"shares.create"}},
		"expires_at": {nil, time.Now(), time.Now().Add(367 * 24 * time.Hour)},
		"name":       {""},
	} {
		for _, value := range wrong {
			owner.refused(422, "validation_failed", "POST", keys, extended(body, object{field: value})).refuses(field)
		}
	}
	if _, err := in.pool.Exec(t.Context(), `INSERT INTO s3_access_keys (organization_id, service_account_id, name, access_key_id, sealed_secret, scopes) VALUES ($1, $2, 'x', 'PCLX', '\x00', '{object:read}')`, owner.org, account); err == nil {
		t.Error("the database takes a key without an end and without a bucket")
	}

	made := owner.want(201, "POST", keys, extended(body, object{"scopes": authz.ServiceAccountS3Scopes}))
	made.lasts("s3_key.expires_at", 90*24*3600)
	key := created(in, made)
	if made.str("s3_key.created_by.id") != account || made.str("s3_key.bucket_id") != owner.bucket || made.str("s3_key.project_id") != owner.project || made.value("s3_key.prefix") != nil || made.str("s3.endpoint") != s3Origin {
		t.Errorf("created = %s", made.body)
	}
	key.okS3("GET", "/files/a.txt", "")
	key.okS3("PUT", "/files/b.txt", "b")
	key.refusedS3(404, "NoSuchBucket", signing{}, "GET", "/other-files/a.txt", "")
	key.refusedS3(404, "NoSuchBucket", signing{}, "PUT", "/files/c.txt", "", "X-Amz-Copy-Source: /other-files/a.txt")
	event := owner.want(200, "GET", owner.within("/audit-events?action=object.upload&limit=1"), nil)
	if event.str("data.0.actor.type") != "service_account" || event.str("data.0.actor.id") != account || event.str("data.0.metadata.used_key.id") != key.keyID {
		t.Errorf("event = %s", event.body)
	}
	if r := owner.want(200, "GET", owner.within("/service-accounts/"+account), nil); r.value("working_s3_key_count") != 1.0 || r.value("working_key_count") != 0.0 || r.value("last_used_at") == nil {
		t.Errorf("account = %s", r.body)
	}
	if r := owner.want(200, "GET", owner.at("/dependents"), nil); r.value("s3_keys") != 1.0 {
		t.Errorf("dependents = %s", r.body)
	}
	listed := owner.want(200, "GET", keys, nil)
	if !slices.Equal(listed.items("data", "id"), []string{key.keyID}) || strings.Contains(string(listed.body), key.secret) {
		t.Errorf("keys = %s", listed.body)
	}
	if got := owner.want(200, "GET", owner.within("/s3-keys"), nil).items("data", "id"); len(got) != 0 {
		t.Errorf("the keys of people list %v", got)
	}
	owner.refused(404, "not_found", "DELETE", owner.within("/s3-keys/"+key.keyID), nil)
	another := owner.within("/service-accounts/" + owner.serviceAccount("Another", owner.role("viewer")) + "/s3-keys/")
	owner.refused(404, "not_found", "DELETE", another+key.keyID, nil)
	owner.refused(404, "not_found", "POST", another+key.keyID+"/rotate", object{})

	rotate := keys + "/" + key.keyID + "/rotate"
	for _, wrong := range []object{{"grace_period_seconds": 604801}, {"grace_period_seconds": -1}} {
		owner.refused(422, "validation_failed", "POST", rotate, wrong).refuses("grace_period_seconds")
	}
	owner.refused(422, "validation_failed", "POST", rotate, object{"expires_at": nil}).refuses("expires_at")
	rotated := owner.want(200, "POST", rotate, object{})
	next := created(in, rotated)
	if next.keyID != key.keyID || next.accessKey == key.accessKey || next.secret == key.secret {
		t.Error("a rotation keeps the old pair")
	}
	left := func(want int) {
		t.Helper()
		if got := in.count(`SELECT extract(epoch FROM previous_expires_at - now())::int FROM s3_access_keys WHERE id = $1`, key.keyID); got > want || got < want-60 {
			t.Errorf("the old pair works for %d seconds, want %d", got, want)
		}
	}
	left(24 * 3600)
	for _, pair := range []s3Client{key, next} {
		pair.okS3("GET", "/files/a.txt", "")
	}
	mixed := key
	mixed.secret = next.secret
	mixed.refusedS3(403, "SignatureDoesNotMatch", signing{}, "GET", "/files/a.txt", "")
	in.exec(`UPDATE s3_access_keys SET previous_expires_at = now() WHERE id = $1`, key.keyID)
	key.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	next.okS3("GET", "/files/a.txt", "")
	in.exec(`UPDATE s3_access_keys SET expires_at = now() + interval '1 hour' WHERE id = $1`, key.keyID)
	third := created(in, owner.want(200, "POST", rotate, object{"grace_period_seconds": 604800}))
	left(3600)
	fourth := created(in, owner.want(200, "POST", rotate, object{"grace_period_seconds": 0}))
	for _, pair := range []s3Client{key, next, third} {
		pair.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	}
	in.exec(`UPDATE s3_access_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, key.keyID)
	fourth.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	fifth := created(in, owner.want(200, "POST", rotate, object{"grace_period_seconds": 60}))
	fourth.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	sixth := created(in, owner.want(200, "POST", rotate, object{}))

	owner.want(200, "POST", owner.within("/service-accounts/"+account+"/disable"), nil)
	for _, pair := range []s3Client{fifth, sixth} {
		pair.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	}
	owner.refused(409, "service_account_disabled", "POST", keys, body)
	owner.refused(409, "service_account_disabled", "POST", rotate, object{})
	owner.want(200, "POST", owner.within("/service-accounts/"+account+"/enable"), nil)
	for _, pair := range []s3Client{fifth, sixth} {
		pair.okS3("GET", "/files/a.txt", "")
	}
	for range 2 {
		owner.want(204, "DELETE", keys+"/"+key.keyID, nil)
	}
	for _, pair := range []s3Client{fifth, sixth} {
		pair.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	}
	owner.refused(409, "s3_key_revoked", "POST", rotate, object{})
	if n := in.count(`SELECT count(*) FROM s3_access_keys WHERE sealed_secret IS NOT NULL OR previous_sealed_secret IS NOT NULL`); n != 0 {
		t.Error("a revoked key keeps a secret")
	}
	for action, times := range map[string]int{"s3_key.create": 1, "s3_key.rotate": 5, "s3_key.revoke": 1} {
		var details struct {
			AccessKeyID    string                    `json:"access_key_id"`
			ServiceAccount struct{ ID, Name string } `json:"service_account"`
		}
		if in.events(action) != times {
			t.Errorf("%d events %s, want %d", in.events(action), action, times)
		}
		if times == 1 {
			if in.event(action, key.keyID, &details); details.ServiceAccount.ID != account || details.ServiceAccount.Name != "Deploys" || details.AccessKeyID == "" {
				t.Errorf("%s = %+v", action, details)
			}
		}
	}
	audit := string(owner.want(200, "GET", owner.within("/audit-events"), nil).body)
	for _, pair := range []s3Client{key, next, third, fourth, fifth, sixth} {
		if strings.Contains(audit, pair.secret) || strings.Contains(in.logs.String(), pair.secret) {
			t.Error("a secret is in the audit log or in the server log")
		}
	}

	for range 10 {
		owner.serviceS3(account, authz.Set{authz.ObjectRead}, nil)
	}
	owner.refused(409, "limit_reached", "POST", keys, body)
	owner.serviceKey(account, authz.Set{authz.ObjectRead}, nil)
	elsewhere := owner.serviceAccount("Elsewhere", owner.role("developer"))
	gone := other.serviceS3(elsewhere, authz.ServiceAccountS3Scopes, nil)
	gone.okS3("DELETE", "/other-files/a.txt", "")
	owner.want(204, "DELETE", other.at(""), nil)
	gone.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/other-files/a.txt", "")
	owner.want(204, "DELETE", owner.within("/service-accounts/"+account), nil)
	if n := in.count(`SELECT count(*) FROM s3_access_keys`); n != 0 {
		t.Errorf("%d keys stay after their bucket or account", n)
	}
}

func TestAnS3KeyIsNoWayToMoreAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	owner.put("a.txt", "a")
	other.put("a.txt", "a")
	read, write := object{"name": "x", "scopes": []string{"object:list", "object:read"}, "bucket_id": owner.bucket}, object{"name": "x", "scopes": []string{"object:write"}, "bucket_id": owner.bucket}
	path := func(account string) string { return owner.within("/service-accounts/" + account + "/s3-keys") }

	viewer := owner.serviceAccount("viewer", owner.role("viewer"))
	owner.refused(422, "validation_failed", "POST", path(viewer), write).refuses("scopes")
	owner.want(201, "POST", path(viewer), read)

	nowhere := owner.serviceAccount("nowhere", owner.role("project-member"))
	owner.refused(422, "validation_failed", "POST", path(nowhere), read).refuses("scopes")
	entry := owner.give("service_account", nowhere, owner.role("developer"))
	key := owner.serviceS3(nowhere, authz.ServiceAccountS3Scopes, nil)
	key.okS3("PUT", "/files/b.txt", "b")
	owner.refused(422, "validation_failed", "POST", path(nowhere), extended(read, object{"bucket_id": other.bucket})).refuses("scopes")
	owner.want(200, "PATCH", owner.within("/projects/app/access/"+entry), object{"role_id": owner.role("viewer")})
	key.refusedS3(403, "AccessDenied", signing{}, "PUT", "/files/b.txt", "c")
	key.refusedS3(403, "AccessDenied", signing{}, "DELETE", "/files/b.txt", "")
	key.okS3("GET", "/files/b.txt", "")
	key.refusedS3(403, "AccessDenied", presigned, "GET", "/files/b.txt", "")
	owner.want(204, "DELETE", owner.within("/projects/app/access/"+entry), nil)
	key.refusedS3(404, "NoSuchBucket", signing{}, "GET", "/files/b.txt", "")

	stella := owner.newcomer("stella", authz.ServiceAccountManage, authz.MemberRead, authz.APIKeyRead, authz.ProjectRead, authz.ObjectRead)
	weak := owner.serviceAccount("weak", owner.customRole("Reader", authz.ProjectRead, authz.ObjectRead))
	const exceeds = "role_exceeds_your_own"
	stella.refused(403, exceeds, "POST", path(viewer), read)
	stella.refused(403, exceeds, "POST", path(viewer)+"/"+owner.serviceS3(viewer, authz.Set{authz.ObjectRead}, nil).keyID+"/rotate", object{})
	stella.refused(422, "validation_failed", "POST", path(weak), write).refuses("scopes")
	mine := stella.serviceS3(weak, authz.Set{authz.ObjectRead, authz.ObjectList}, nil)
	mine.okS3("GET", "/files", "")
	owner.want(200, "PATCH", owner.within("/service-accounts/"+weak), object{"role_id": owner.role("developer")})
	strong := owner.serviceS3(weak, authz.Set{authz.ObjectWrite}, nil)
	mine.refusedS3(403, "AccessDenied", signing{}, "PUT", "/files/c.txt", "c")
	owner.want(200, "PATCH", owner.within("/service-accounts/"+weak), object{"role_id": owner.role("project-member")})
	strong.refusedS3(404, "NoSuchBucket", signing{}, "PUT", "/files/c.txt", "c")
	stella.refused(403, "scopes_exceed_your_own", "POST", path(weak)+"/"+strong.keyID+"/rotate", object{})
	stella.want(200, "POST", path(weak)+"/"+mine.keyID+"/rotate", object{})

	rita := owner.newcomer("rita", authz.APIKeyRevoke, authz.APIKeyRead)
	rita.want(200, "GET", path(weak), nil)
	rita.refused(403, "permission_denied", "POST", path(weak), read)
	rita.want(204, "DELETE", path(weak)+"/"+strong.keyID, nil)
	_, token := owner.serviceKey(owner.serviceAccount("admin", owner.role("admin")), authz.ServiceAccountScopes, nil)
	in.keyClient(token).refused(403, "session_required", "POST", path(weak), read)

	owner.want(200, "PUT", owner.within("/service-account-settings"), object{"max_key_lifetime_days": 2})
	owner.want(201, "POST", path(viewer), read).lasts("s3_key.expires_at", 2*24*3600)
	owner.refused(422, "validation_failed", "POST", path(viewer), extended(read, object{"expires_at": time.Now().Add(3 * 24 * time.Hour)})).refuses("expires_at")
}
