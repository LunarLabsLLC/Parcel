package httpapi_test

import (
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/s3api"
)

type s3Request struct {
	method, path, body string
	needs              authz.Permission
	headers            []string
}

func s3Requests(bucket, uploadID string) map[string]s3Request {
	at, object := "/"+bucket, "/"+bucket+"/secret.txt"
	part := "/" + bucket + "/big.bin?uploadId=" + uploadID
	from := []string{"X-Amz-Copy-Source: " + object}
	return map[string]s3Request{
		"ListBuckets":             {"GET", "/", "", authz.BucketRead, nil},
		"HeadBucket":              {"HEAD", at, "", "", nil},
		"CreateBucket":            {"PUT", at, "", "", nil},
		"GetBucketLocation":       {"GET", at + "?location", "", "", nil},
		"GetBucketVersioning":     {"GET", at + "?versioning", "", "", nil},
		"ListObjects":             {"GET", at, "", authz.ObjectRead, nil},
		"ListObjectsV2":           {"GET", at + "?list-type=2", "", authz.ObjectRead, nil},
		"ListMultipartUploads":    {"GET", at + "?uploads", "", authz.ObjectWrite, nil},
		"DeleteObjects":           {"POST", at + "?delete", "<Delete><Object><Key>secret.txt</Key></Object></Delete>", authz.ObjectDelete, nil},
		"GetObject":               {"GET", object, "", authz.ObjectRead, nil},
		"HeadObject":              {"HEAD", object, "", authz.ObjectRead, nil},
		"GetObjectTagging":        {"GET", object + "?tagging", "", authz.ObjectRead, nil},
		"PutObject":               {"PUT", object, "planted", authz.ObjectWrite, nil},
		"CopyObject":              {"PUT", at + "/copy.txt", "", authz.ObjectWrite, from},
		"DeleteObject":            {"DELETE", object, "", authz.ObjectDelete, nil},
		"CreateMultipartUpload":   {"POST", object + "?uploads", "", authz.ObjectWrite, nil},
		"UploadPart":              {"PUT", part + "&partNumber=1", "planted", authz.ObjectWrite, nil},
		"UploadPartCopy":          {"PUT", part + "&partNumber=1", "", authz.ObjectWrite, from},
		"ListParts":               {"GET", part, "", authz.ObjectWrite, nil},
		"CompleteMultipartUpload": {"POST", part, `<CompleteMultipartUpload><Part><PartNumber>1</PartNumber><ETag>"x"</ETag></Part></CompleteMultipartUpload>`, authz.ObjectWrite, nil},
		"AbortMultipartUpload":    {"DELETE", part, "", authz.ObjectWrite, nil},
	}
}

func TestS3AccessIsDeniedByDefault(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice, mallory := in.furnished("alice"), in.furnished("mallory")
	in.exec(`UPDATE buckets SET name = 'vault' WHERE id = $1`, alice.bucket)
	requests := s3Requests("vault", alice.upload)
	if names := slices.Sorted(maps.Keys(requests)); !slices.Equal(names, slices.Sorted(slices.Values(s3api.Operations()))) {
		t.Fatalf("the requests of this test and the operations of the server differ: %v", names)
	}
	good := alice.s3(authz.S3Scopes, nil, nil)
	forged, unknown, foreign := good, good, mallory.s3(authz.S3Scopes, nil, nil)
	forged.secret, unknown.accessKey = foreign.secret, "PCLAAAAAAAAAAAAAAAAA"
	elsewhere := alice.want(201, "POST", "/orgs/"+alice.org+"/projects", object{"name": "Other", "slug": "other"}).str("id")
	sibling := alice.want(201, "POST", "/orgs/"+alice.org+"/projects/"+alice.project+"/buckets", object{"name": "sibling"}).str("id")
	inOtherProject, inOtherBucket := alice.s3(authz.S3Scopes, elsewhere, nil), alice.s3(authz.S3Scopes, nil, sibling)
	limited := map[authz.Permission]s3Client{}
	for _, scope := range authz.S3Scopes {
		limited[scope] = alice.s3(slices.DeleteFunc(slices.Clone(authz.S3Scopes), func(p authz.Permission) bool { return p == scope }), nil, nil)
	}
	untouched := in.fingerprint(alice.org)
	now := time.Now()
	for name, r := range requests {
		refused := func(who s3Client, status int, code string, how signing) {
			t.Helper()
			if got := who.refusedS3(status, code, how, r.method, r.path, r.body, r.headers...); strings.Contains(string(got.body), "alice secret") {
				t.Errorf("%s leaks the file", name)
			}
		}
		refused(forged, 403, "SignatureDoesNotMatch", signing{})
		refused(forged, 403, "SignatureDoesNotMatch", presigned)
		refused(unknown, 403, "InvalidAccessKeyId", signing{})
		refused(good, 403, "RequestTimeTooSkewed", signing{at: now.Add(-16 * time.Minute)})
		refused(good, 403, "RequestTimeTooSkewed", signing{at: now.Add(16 * time.Minute)})
		refused(good, 403, "AccessDenied", signing{at: now.Add(-2 * time.Minute), expires: time.Minute})
		anonymous := good.deliver(good.request(r.method, s3Origin+r.path, strings.NewReader(r.body), r.headers...))
		if anonymous.StatusCode != 403 {
			t.Errorf("%s without a signature = %d %s", name, anonymous.StatusCode, anonymous.body)
		}
		if r.needs != "" {
			refused(limited[r.needs], 403, "AccessDenied", signing{})
			refused(limited[r.needs], 403, "AccessDenied", presigned)
		}
		if name != "ListBuckets" {
			for _, outsider := range []s3Client{foreign, inOtherProject, inOtherBucket} {
				refused(outsider, 404, "NoSuchBucket", signing{})
				refused(outsider, 404, "NoSuchBucket", presigned)
			}
		}
	}
	if after := in.fingerprint(alice.org); !maps.Equal(untouched, after) {
		t.Errorf("a refused request changed the tenant:\nbefore %v\nafter  %v", untouched, after)
	}
	if used := in.count(`SELECT count(*) FROM s3_access_keys WHERE access_key_id = $1 AND last_used_at IS NOT NULL`, good.accessKey); used != 0 {
		t.Error("requests that were not signed with the key count as its use")
	}

	fromVault := "X-Amz-Copy-Source: /vault/secret.txt"
	foreign.refusedS3(404, "NoSuchBucket", signing{}, "PUT", "/files/stolen.txt", "", fromVault)
	foreign.refusedS3(404, "NoSuchBucket", signing{}, "PUT", foreign.multipart("stolen.bin"), "", fromVault)
	limited[authz.ObjectRead].refusedS3(403, "AccessDenied", signing{}, "PUT", "/vault/stolen.txt", "", fromVault)
	for name, r := range s3Requests("files", alice.upload) {
		if strings.Contains(r.path, "uploadId") {
			if got := foreign.sign(signing{}, r.method, r.path, r.body, r.headers...); got.s3Code() != "NoSuchUpload" {
				t.Errorf("%s with a foreign upload = %d %s", name, got.StatusCode, got.body)
			}
		}
	}
	for who, want := range map[*s3Client]string{&good: "sibling,vault", &foreign: "files", &inOtherProject: "", &inOtherBucket: "sibling"} {
		names := bucketNames(t, *who)
		if strings.Join(names, ",") != want {
			t.Errorf("visible buckets = %v, want %s", names, want)
		}
	}
	if got := string(good.okS3("GET", "/vault/secret.txt", "").body); got != "alice secret" {
		t.Errorf("the owner reads %q", got)
	}
}

func bucketNames(t *testing.T, c s3Client) []string {
	t.Helper()
	list, err := c.sdk().ListBuckets(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(list.Buckets))
	for i, b := range list.Buckets {
		names[i] = *b.Name
	}
	return names
}

func TestPresignedReadsNeedThePermissionToShare(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.furnished("alice")
	dave := alice
	dave.client = alice.join("dave", "developer")
	key := dave.s3(authz.S3Scopes, nil, nil)
	reads := map[string]s3Request{}
	for name, r := range s3Requests("files", "") {
		if r.needs == authz.ObjectRead {
			reads[name] = r
		}
	}
	allowed := func(r s3Request, how signing) {
		t.Helper()
		if got := key.sign(how, r.method, r.path, r.body); got.StatusCode != 200 {
			t.Errorf("%s %s = %d %s", r.method, r.path, got.StatusCode, got.body)
		}
	}
	for _, r := range reads {
		allowed(r, presigned)
	}
	earlier := key.sign(presigned, "GET", "/files/secret.txt", "").Request.URL.String()

	in.exec(`INSERT INTO roles (organization_id, key, name, permissions) VALUES ($1, 'keeper', 'Keeper', $2)`, alice.org,
		[]string{"org:read", "project:read", "bucket:read", "object:read", "object:write"})
	alice.want(200, "PATCH", "/orgs/"+alice.org+"/members/"+dave.userID, object{"role_id": alice.role("keeper")})
	for _, r := range reads {
		allowed(r, signing{})
		key.refusedS3(403, "AccessDenied", presigned, r.method, r.path, r.body)
	}
	if got := key.deliver(key.request("GET", earlier, nil)); got.StatusCode != 403 || !strings.Contains(string(got.body), "shares.create") {
		t.Errorf("a URL from before the change of role = %d %s", got.StatusCode, got.body)
	}
	allowed(s3Request{method: "PUT", path: "/files/new.txt", body: "new"}, presigned)
	fromSecret := "X-Amz-Copy-Source: /files/secret.txt"
	key.refusedS3(403, "AccessDenied", presigned, "PUT", "/files/copy.txt", "", fromSecret)
	key.refusedS3(403, "AccessDenied", presigned, "PUT", key.multipart("copy.bin"), "", fromSecret)
}

func TestPresignedRequestsCannotAvoidAPassword(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.furnished("alice")
	target := alice
	target.project = alice.want(201, "POST", "/orgs/"+alice.org+"/projects", object{"name": "Other", "slug": "other"}).str("id")
	target.bucket = alice.want(201, "POST", "/orgs/"+alice.org+"/projects/"+target.project+"/buckets", object{"name": "target"}).str("id")
	alice.put("plain.txt", "plain")
	target.put("theirs.txt", "theirs")
	key := alice.s3(authz.S3Scopes, nil, nil)

	copied := func(path, from string) s3Request {
		return s3Request{method: "PUT", path: path, headers: []string{"X-Amz-Copy-Source: " + from}}
	}
	part := key.multipart("copy.bin")
	ofSecret := []s3Request{
		{method: "GET", path: "/files/secret.txt"}, {method: "HEAD", path: "/files/secret.txt"}, {method: "GET", path: "/files/secret.txt?tagging"},
		copied("/files/copy.txt", "/files/secret.txt"), copied("/target/copy.txt", "/files/secret.txt"), copied(part, "/files/secret.txt"),
	}
	ofPlain := []s3Request{
		{method: "GET", path: "/files/plain.txt"}, {method: "HEAD", path: "/files/plain.txt"}, {method: "GET", path: "/files"}, {method: "GET", path: "/files?list-type=2"},
		copied("/files/copy.txt", "/files/plain.txt"), copied("/target/copy.txt", "/files/plain.txt"), copied(part, "/files/plain.txt"),
	}
	ofTarget := []s3Request{
		{method: "GET", path: "/target/theirs.txt"}, {method: "HEAD", path: "/target/theirs.txt"}, {method: "GET", path: "/target"},
		copied("/files/copy.txt", "/target/theirs.txt"), copied(part, "/target/theirs.txt"),
	}
	writes := []s3Request{{method: "PUT", path: "/files/secret.txt", body: "alice secret"}, {method: "PUT", path: "/target/new.txt", body: "new"}}
	earlier := map[string]*http.Request{}
	for _, r := range slices.Concat(ofSecret, ofPlain, ofTarget) {
		if len(r.headers) == 0 {
			earlier[r.method+r.path] = key.sign(presigned, r.method, r.path, "").Request
		}
	}
	open := func(groups ...[]s3Request) {
		t.Helper()
		for _, r := range slices.Concat(groups...) {
			for _, how := range []signing{presigned, {}} {
				if got := key.sign(how, r.method, r.path, r.body, r.headers...); got.StatusCode != 200 || strings.Contains(string(got.body), "<Error>") {
					t.Errorf("%s %s %v = %d %s", r.method, r.path, r.headers, got.StatusCode, got.body)
				}
			}
		}
	}
	closed := func(groups ...[]s3Request) {
		t.Helper()
		for _, r := range slices.Concat(groups...) {
			got := key.refusedS3(403, "AccessDenied", presigned, r.method, r.path, r.body, r.headers...)
			if r.method != "HEAD" && !strings.Contains(string(got.body), "password") {
				t.Errorf("%s %s does not say why: %s", r.method, r.path, got.body)
			}
			if got := key.sign(signing{}, r.method, r.path, r.body, r.headers...); got.StatusCode != 200 {
				t.Errorf("%s %s signed in the header = %d %s", r.method, r.path, got.StatusCode, got.body)
			}
			if before := earlier[r.method+r.path]; before != nil {
				if got := key.deliver(key.request(r.method, before.URL.String(), nil)); got.StatusCode != 403 {
					t.Errorf("%s %s from before = %d %s", r.method, r.path, got.StatusCode, got.body)
				}
			}
		}
	}
	open(ofSecret, ofPlain, ofTarget, writes)

	l := alice.link("secret.txt", object{"password": secret})
	closed(ofSecret)
	open(ofPlain, ofTarget, writes)
	alice.want(204, "DELETE", alice.sharing("/"+l.id), nil)
	open(ofSecret)

	alice.set(true, object{"require_password": true})
	closed(ofSecret, ofPlain)
	open(ofTarget, writes)
	alice.set(true, object{"require_password": nil})
	target.set(true, object{"require_password": true})
	closed(ofTarget)
	open(ofSecret, ofPlain, writes)
	target.set(true, object{"require_password": nil})
	alice.set(false, object{"require_password": true})
	closed(ofSecret, ofPlain, ofTarget)
	open(writes)
	alice.set(false, object{"require_password": nil})
	open(ofSecret, ofPlain, ofTarget, writes)
}

func TestS3SignatureCoversTheWholeRequest(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.furnished("alice")
	key := alice.s3(authz.S3Scopes, nil, nil)
	link := func() *url.URL {
		return key.sign(presigned, "GET", "/files/secret.txt", "").Request.URL
	}
	if r := key.deliver(key.request("GET", link().String(), nil)); r.StatusCode != 200 || string(r.body) != "alice secret" {
		t.Fatalf("presigned GET = %d %s", r.StatusCode, r.body)
	}
	for name, change := range map[string]func(*http.Request){
		"method":        func(r *http.Request) { r.Method = "DELETE" },
		"path":          func(r *http.Request) { r.URL.Path = "/files/big.bin" },
		"bucket":        func(r *http.Request) { r.Host = "files.s3.test" },
		"new parameter": func(r *http.Request) { r.URL.RawQuery += "&uploads" },
		"longer validity": func(r *http.Request) {
			r.URL.RawQuery = strings.Replace(r.URL.RawQuery, "X-Amz-Expires=60", "X-Amz-Expires=600", 1)
		},
		"unsigned header": func(r *http.Request) { r.Header.Set("X-Amz-Copy-Source", "/files/secret.txt") },
	} {
		req := key.request("GET", link().String(), nil)
		change(req)
		if r := key.deliver(req); r.StatusCode != 403 {
			t.Errorf("a changed %s = %d %s", name, r.StatusCode, r.body)
		}
	}
	other := in.visitor()
	for name, req := range map[string]*http.Request{
		"session cookie": alice.request("GET", s3Origin+"/files/secret.txt", nil),
		"API key":        in.keyClient(alice.apiKey).request("GET", s3Origin+"/files/secret.txt", nil, "Authorization: Bearer "+alice.apiKey),
		"app route":      other.request("GET", s3Origin+"/api/v1/instance", nil),
		"health":         other.request("GET", s3Origin+"/healthz", nil),
	} {
		if r := other.deliver(req); r.StatusCode != 403 && r.StatusCode != 400 || r.s3Code() == "" {
			t.Errorf("%s on the S3 host = %d %s", name, r.StatusCode, r.body)
		}
	}
	on := key.request("GET", appOrigin+"/files/secret.txt", nil)
	on.Header = key.sign(signing{}, "GET", "/files/secret.txt", "").Request.Header
	if r := key.deliver(on); strings.Contains(string(r.body), "alice secret") {
		t.Error("the app origin answers S3 requests")
	}
}

func TestS3KeyLifecycle(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	alice.put("a.txt", "content")
	route := "/orgs/" + alice.org + "/s3-keys"
	key := alice.s3(authz.S3Scopes, nil, nil)
	read := func() response { return key.sign(signing{}, "GET", "/files/a.txt", "") }
	if r := read(); r.StatusCode != 200 {
		t.Fatalf("new key = %d %s", r.StatusCode, r.body)
	}
	list := alice.want(200, "GET", route, nil)
	if list.str("data.0.access_key_id") != key.accessKey || list.value("data.0.last_used_at") == nil {
		t.Errorf("list = %s", list.body)
	}
	audit := alice.want(200, "GET", "/orgs/"+alice.org+"/audit-events", nil)
	for name, text := range map[string]string{"list": string(list.body), "audit log": string(audit.body), "server log": in.logs.String()} {
		if strings.Contains(text, key.secret) {
			t.Errorf("the %s contains the secret", name)
		}
	}
	if n := in.count(`SELECT count(*) FROM s3_access_keys WHERE position($1::bytea IN sealed_secret) > 0`, []byte(key.secret)); n != 0 {
		t.Error("the database contains the secret")
	}
	bucketKey := alice.want(201, "POST", route, object{"name": "one bucket", "scopes": []string{"object:read"}, "bucket_id": alice.bucket, "expires_at": nil})
	if bucketKey.str("s3_key.project_id") != alice.project {
		t.Errorf("bucket key = %s", bucketKey.body)
	}
	for _, r := range []response{bucketKey, in.visitor().want(200, "GET", "/auth/config", nil)} {
		if r.str("s3.endpoint") != s3Origin || r.str("s3.region") != "us-east-1" || r.str("s3.addressing") != "path" {
			t.Errorf("S3 access = %s", r.body)
		}
	}
	for field, value := range map[string]any{
		"scopes": []string{"project:read"}, "bucket_id": alice.project, "project_id": alice.bucket, "expires_at": time.Now().Add(-time.Hour), "name": "",
	} {
		body := object{"name": "x", "scopes": []string{"object:read"}, "expires_at": nil}
		body[field] = value
		alice.refused(422, "validation_failed", "POST", route, body)
	}

	viewer := tenant{client: alice.join("vic", "viewer"), org: alice.org, project: alice.project, bucket: alice.bucket}
	viewer.refused(403, "permission_denied", "POST", route, object{"name": "x", "scopes": []string{"object:read"}, "expires_at": nil})
	viewer.refused(403, "permission_denied", "GET", viewer.at("/dependents"), nil)
	revoked := alice.s3(authz.S3Scopes, nil, alice.bucket)
	expired := alice.s3(authz.S3Scopes, nil, alice.bucket)
	alice.want(204, "DELETE", route+"/"+revoked.keyID, nil)
	in.exec(`UPDATE s3_access_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, expired.keyID)
	if r := alice.want(200, "GET", alice.at("/dependents"), nil); r.value("s3_keys") != 1.0 {
		t.Errorf("dependents = %s, want the one working key of this bucket", r.body)
	}
	developer := tenant{client: alice.join("dan", "developer"), org: alice.org, project: alice.project, bucket: alice.bucket}
	dans := developer.s3(authz.S3Scopes, nil, nil)
	dans.okS3("PUT", "/files/dan.txt", "x")
	alice.want(200, "PATCH", "/orgs/"+alice.org+"/members/"+developer.userID, object{"role_id": alice.role("viewer")})
	dans.refusedS3(403, "AccessDenied", signing{}, "PUT", "/files/dan.txt", "y")
	dans.okS3("GET", "/files/dan.txt", "")
	developer.refused(403, "permission_denied", "DELETE", route+"/"+key.keyID, nil)
	alice.want(204, "DELETE", "/orgs/"+alice.org+"/members/"+developer.userID, nil)
	dans.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/dan.txt", "")

	in.exec(`UPDATE s3_access_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, key.keyID)
	key.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	in.exec(`UPDATE s3_access_keys SET expires_at = NULL WHERE id = $1`, key.keyID)
	for range 2 {
		alice.want(204, "DELETE", route+"/"+key.keyID, nil)
	}
	key.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
	if n := in.count(`SELECT count(*) FROM s3_access_keys WHERE id = $1 AND sealed_secret IS NULL`, key.keyID); n != 1 {
		t.Error("a revoked key keeps its secret")
	}

	last := alice.s3(authz.S3Scopes, nil, nil)
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, alice.userID)
	last.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
}

func (tn tenant) rejoins(who tenant, role string) {
	tn.in.t.Helper()
	who.want(200, "POST", "/auth/invitations/accept", object{"token": tn.invite(who.email, role)})
}

func TestKeysEndWithTheMembership(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "content")
	content := owner.at("/objects/content?key=a.txt")
	dave := owner.colleague("dave", "developer")
	elsewhere := in.tenant("elsewhere")
	elsewhere.put("a.txt", "theirs")
	elsewhere.rejoins(dave, "developer")
	dave.org, dave.project, dave.bucket = elsewhere.org, elsewhere.project, elsewhere.bucket
	kept := dave.s3(authz.S3Scopes, nil, nil)
	dave.org, dave.project, dave.bucket = owner.org, owner.project, owner.bucket
	for name, leaves := range map[string]*client{"removed": owner.client, "left": dave.client} {
		s3Key := dave.s3(authz.S3Scopes, nil, nil)
		_, token := dave.key(authz.Set{authz.ObjectRead}, nil)
		s3Key.okS3("GET", "/files/a.txt", "")
		in.keyClient(token).want(200, "GET", content, nil)
		leaves.want(204, "DELETE", owner.within("/members/"+dave.userID), nil)
		owner.rejoins(dave, "developer")
		dave.want(200, "GET", content, nil)
		s3Key.refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files/a.txt", "")
		s3Key.refusedS3(403, "InvalidAccessKeyId", presigned, "GET", "/files/a.txt", "")
		in.keyClient(token).refused(401, "invalid_api_key", "GET", content, nil)
		if n := in.count(`SELECT count(*) FROM s3_access_keys WHERE id = $1 AND revoked_at IS NOT NULL AND sealed_secret IS NULL`, s3Key.keyID); n != 1 {
			t.Errorf("the S3 access key of someone who %s keeps its secret", name)
		}
	}
	kept.okS3("GET", "/files/a.txt", "")
}

func TestS3SecretsSurviveAChangedServerSecret(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice := in.tenant("alice")
	alice.put("a.txt", "content")
	account := alice.serviceAccount("ci", alice.role("viewer"))
	before := alice.serviceS3(account, authz.Set{authz.ObjectRead}, nil)
	keys := []s3Client{alice.s3(authz.S3Scopes, nil, nil), before,
		created(in, alice.want(200, "POST", alice.within("/service-accounts/"+account+"/s3-keys/"+before.keyID+"/rotate"), object{}))}
	old, next := strings.Repeat("k", 32), strings.Repeat("n", 32)
	for _, env := range [][]string{{"PARCEL_SECRET_KEY=" + next, "PARCEL_SECRET_KEY_PREVIOUS=" + old}, {"PARCEL_SECRET_KEY_PREVIOUS="}} {
		in.boot(env...)
		for _, key := range keys {
			key.okS3("GET", "/files/a.txt", "")
		}
	}
	in.boot("PARCEL_SECRET_KEY=" + strings.Repeat("z", 32))
	for _, key := range keys {
		key.refusedS3(500, "InternalError", signing{}, "GET", "/files/a.txt", "")
	}
}

func TestS3EndpointIsOffWithoutAnAddress(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_S3_API_URL=")
	in.firstAccount()
	alice := in.tenant("alice")
	alice.refused(409, "s3_endpoint_disabled", "POST", "/orgs/"+alice.org+"/s3-keys", object{"name": "x", "scopes": []string{"object:read"}, "expires_at": nil})
	account := alice.within("/service-accounts/" + alice.serviceAccount("ci", alice.role("viewer")) + "/s3-keys")
	alice.refused(409, "s3_endpoint_disabled", "POST", account, object{"name": "x", "scopes": []string{"object:read"}, "bucket_id": alice.bucket})
	alice.refused(409, "s3_endpoint_disabled", "POST", account+"/"+alice.bucket+"/rotate", object{})
	if config := in.visitor().want(200, "GET", "/auth/config", nil); config.value("s3") != nil {
		t.Errorf("config = %s", config.body)
	}
	c := s3Client{client: in.visitor(), accessKey: "PCLAAAAAAAAAAAAAAAAA", secret: "x"}
	if r := c.sign(signing{}, "GET", "/files/a.txt", ""); r.StatusCode != 421 && r.StatusCode != 404 && r.StatusCode != 400 {
		t.Errorf("S3 request = %d %s", r.StatusCode, r.body)
	}
}
