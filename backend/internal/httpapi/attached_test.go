package httpapi_test

import (
	"crypto/rand"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/buckets"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/storage/s3/s3test"
)

type elsewhere struct {
	t *testing.T
	*s3.Client
	bucket string
	source object
}

func storageElsewhere(t *testing.T) elsewhere {
	t.Helper()
	cfg := s3test.Config(t)
	return elsewhere{
		t: t, bucket: cfg.Bucket,
		Client: s3.New(s3.Options{
			Region: cfg.Region, BaseEndpoint: &cfg.Endpoint, UsePathStyle: true,
			Credentials: credentials.NewStaticCredentialsProvider(cfg.AccessKey, cfg.SecretKey, ""),
		}),
		source: object{
			"name": "elsewhere", "endpoint": cfg.Endpoint, "region": cfg.Region, "bucket": cfg.Bucket, "prefix": "attached-" + rand.Text() + "/",
			"access_key_id": cfg.AccessKey, "secret_access_key": cfg.SecretKey,
		},
	}
}

func (e elsewhere) key(key string) *string { return aws.String(e.source["prefix"].(string) + key) }

func (e elsewhere) put(key, content string) {
	e.t.Helper()
	if _, err := e.PutObject(e.t.Context(), &s3.PutObjectInput{Bucket: &e.bucket, Key: e.key(key), Body: strings.NewReader(content)}); err != nil {
		e.t.Fatal(err)
	}
}

func (e elsewhere) contents() map[string]string {
	e.t.Helper()
	list, err := e.ListObjectsV2(e.t.Context(), &s3.ListObjectsV2Input{Bucket: &e.bucket, Prefix: e.key("")})
	if err != nil {
		e.t.Fatal(err)
	}
	found := map[string]string{}
	for _, file := range list.Contents {
		found[*file.Key] = fmt.Sprint(*file.ETag, *file.Size, *file.LastModified)
	}
	return found
}

func trusting(endpoint any) string { return fmt.Sprint("PARCEL_ATTACH_TRUSTED_ENDPOINTS=", endpoint) }

func (tn tenant) attachTo(source object) tenant {
	tn.in.t.Helper()
	tn.bucket = tn.want(201, "POST", "/orgs/"+tn.org+"/projects/"+tn.project+"/attached-buckets", source).str("id")
	return tn
}

func (in *instance) sync() {
	in.t.Helper()
	in.exec(`UPDATE bucket_attachments SET sync_not_before = now()`)
	in.app.SyncAttached(in.t.Context())
}

func (tn tenant) synced(state string, objects float64) response {
	tn.in.t.Helper()
	tn.in.sync()
	r := tn.want(200, "GET", tn.at(""), nil)
	if r.str("attachment.sync_state") != state || r.value("object_count") != objects {
		tn.in.t.Fatalf("after the sync: %s, want %s with %v objects", r.body, state, objects)
	}
	return r
}

func TestAttachedBucketServesWithoutCopying(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, trusting(away.source["endpoint"]))
	in.firstAccount()
	away.put("a file+ä.txt", "hello from elsewhere")
	away.put("docs/page.html", "<p>page</p>")
	away.put("empty.bin", "")
	away.put("photo.png", "png")
	away.put("tab\tname.txt", "not a Parcel key")
	before := away.contents()
	in.rule(buckets.LinkRules{AttachedFiles: true})
	home := in.tenant("olive")
	stored := in.storedFiles()
	owner := home.attachTo(away.source)
	if fresh := owner.want(200, "GET", owner.at(""), nil); fresh.str("attachment.sync_state") != "pending" || fresh.str("visibility") != "private" {
		t.Errorf("before the sync: %s", fresh.body)
	}
	bucket := owner.synced("ready", 4)
	if bucket.value("attachment.skipped_objects") != 1.0 || bucket.value("used_bytes") != 34.0 || bucket.value("attachment.shareable") != true || bucket.value("attachment.synced_at") == nil {
		t.Errorf("bucket = %s", bucket.body)
	}

	list := owner.want(200, "GET", owner.at("/objects"), nil)
	if keys := list.items("data", "key"); !slices.Equal(keys, []string{"a file+ä.txt", "docs/page.html", "empty.bin", "photo.png"}) {
		t.Fatalf("keys = %q", keys)
	}
	if list.str("data.0.checksum_type") != "unknown" || list.value("data.0.checksum_sha256") != nil || list.str("data.1.content_type") != "text/html; charset=utf-8" {
		t.Errorf("list = %s", list.body)
	}
	const file = "a%20file%2B%C3%A4.txt"
	content := owner.at("/objects/content?key=" + file)
	got := owner.want(200, "GET", content, nil)
	if string(got.body) != "hello from elsewhere" || got.Header.Get("ETag") != md5Tag("hello from elsewhere") {
		t.Errorf("content = %q %v", got.body, got.Header)
	}
	owner.want(304, "GET", content, nil, "If-None-Match: "+got.Header.Get("ETag"))
	owner.want(200, "HEAD", content, nil)
	if part := owner.want(206, "GET", content, nil, "Range: bytes=6-9"); string(part.body) != "from" {
		t.Errorf("range = %q", part.body)
	}
	if empty := owner.want(200, "GET", owner.at("/objects/content?key=empty.bin"), nil); len(empty.body) != 0 {
		t.Errorf("empty file = %q", empty.body)
	}
	if shown := owner.want(200, "GET", owner.preview("photo.png"), nil); string(shown.body) != "png" {
		t.Errorf("preview = %q", shown.body)
	}

	visitor := in.visitor()
	if signed := visitor.want(200, "GET", owner.presign(object{"key": "docs/page.html"}).str("url"), nil); string(signed.body) != "<p>page</p>" {
		t.Errorf("signed = %q", signed.body)
	}
	visitor.refused(404, "not_found", "GET", owner.publicURL("docs/page.html"), nil)
	owner.publish()
	if public := visitor.want(200, "GET", owner.publicURL("docs/page.html"), nil); string(public.body) != "<p>page</p>" {
		t.Errorf("public = %q", public.body)
	}

	direct := owner.s3(authz.S3Scopes, nil, nil)
	if got := direct.okS3("GET", "/elsewhere/"+file, ""); string(got.body) != "hello from elsewhere" {
		t.Errorf("S3 GET = %q", got.body)
	}
	if got := direct.sign(presigned, "GET", "/elsewhere/"+file, ""); string(got.body) != "hello from elsewhere" {
		t.Errorf("presigned S3 GET = %d %q", got.StatusCode, got.body)
	}
	if got := direct.okS3("GET", "/elsewhere?list-type=2", ""); strings.Count(string(got.body), "<Contents>") != 4 {
		t.Errorf("S3 list = %s", got.body)
	}
	direct.refusedS3(403, "AccessDenied", signing{}, "GET", "/elsewhere/"+file, "", "Parcel-Attached: 1")
	direct.refusedS3(403, "AccessDenied", signing{}, "GET", "/elsewhere?list-type=2", "", "Parcel-Attached: 1")
	if in.storedFiles() != stored {
		t.Error("Parcel copied files of the attached bucket")
	}
	if copied := direct.sign(signing{}, "PUT", "/files/copy.txt", "", "X-Amz-Copy-Source: /elsewhere/"+file); copied.StatusCode != 200 {
		t.Errorf("S3 copy = %d %s", copied.StatusCode, copied.body)
	}
	if got := home.want(200, "GET", home.at("/objects/content?key=copy.txt"), nil); string(got.body) != "hello from elsewhere" {
		t.Errorf("copy = %q", got.body)
	}
	if after := away.contents(); !maps.Equal(before, after) {
		t.Errorf("the attached storage changed:\n%v\n%v", before, after)
	}
}

func TestAttachedBucketIsReadOnly(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, trusting(away.source["endpoint"]))
	in.firstAccount()
	away.put("a.txt", "original")
	before := away.contents()
	home := in.tenant("olive")
	home.put("mine.txt", "mine")
	signedPut := func(tn tenant) string { return tn.presign(object{"key": "a.txt", "method": "PUT"}).str("url") }(home)
	owner := home.attachTo(away.source)
	owner.synced("ready", 1)
	known := in.fingerprint(owner.org)

	owner.refused(409, "bucket_read_only", "PUT", owner.at("/objects/content?key=a.txt"), "changed")
	owner.refused(409, "bucket_read_only", "PUT", owner.at("/objects/content?key=new.txt"), "changed")
	owner.refused(409, "bucket_read_only", "PATCH", owner.at("/objects/metadata?key=a.txt"), object{"content_type": "text/html"})
	owner.refused(409, "bucket_read_only", "DELETE", owner.at("/objects?key=a.txt"), nil)
	owner.refused(409, "bucket_read_only", "POST", owner.at("/multipart-uploads"), object{"key": "a.txt"})
	owner.refused(409, "bucket_read_only", "POST", owner.at("/presign"), object{"method": "PUT", "key": "a.txt", "expires_in_seconds": 60})
	owner.refused(422, "validation_failed", "PATCH", owner.at(""), object{"quota_bytes": 10, "expected_quota_bytes": nil})
	in.visitor().refused(403, "signature_invalid", "PUT", strings.Replace(signedPut, home.bucket, owner.bucket, 1), "changed")
	direct := owner.s3(authz.S3Scopes, nil, nil)
	known["s3_access_keys"], known["audit_events"] = "", ""
	const file = "/elsewhere/a.txt"
	direct.refusedS3(403, "AccessDenied", signing{}, "PUT", file, "changed")
	direct.refusedS3(403, "AccessDenied", signing{}, "PUT", file, "", "X-Amz-Copy-Source: /files/mine.txt")
	direct.refusedS3(403, "AccessDenied", signing{}, "PUT", file, "", "X-Amz-Copy-Source: "+file, "X-Amz-Metadata-Directive: REPLACE")
	direct.refusedS3(403, "AccessDenied", signing{}, "DELETE", file, "")
	direct.refusedS3(403, "AccessDenied", signing{}, "POST", file+"?uploads", "")
	if r := direct.okS3("POST", "/elsewhere?delete", "<Delete><Object><Key>a.txt</Key></Object></Delete>"); !strings.Contains(string(r.body), "<Code>AccessDenied</Code>") {
		t.Errorf("multi-object delete = %s", r.body)
	}
	home.refused(409, "bucket_not_attached", "PATCH", home.at("/attachment"), object{"access_key_id": "x", "secret_access_key": "x"})
	home.refused(409, "bucket_not_attached", "POST", home.at("/attachment/sync"), nil)

	after := in.fingerprint(owner.org)
	after["s3_access_keys"], after["audit_events"] = "", ""
	if !maps.Equal(known, after) {
		t.Errorf("a refused change left traces:\n%v\n%v", known, after)
	}
	if now := away.contents(); !maps.Equal(before, now) {
		t.Errorf("the attached storage changed:\n%v\n%v", before, now)
	}
}

func TestAttachedFileThatChangedIsNotServedAsTheOldOne(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, trusting(away.source["endpoint"]))
	in.firstAccount()
	for _, key := range []string{"edited.txt", "gone.txt", "same.txt", "swept.txt"} {
		away.put(key, "first version")
	}
	owner := in.tenant("olive").attachTo(away.source)
	owner.synced("ready", 4)
	read := func(key string) string { return owner.at("/objects/content?key=" + key) }
	first := owner.idOf("same.txt")
	time.Sleep(1100 * time.Millisecond)

	away.put("edited.txt", "other version")
	away.put("same.txt", "first version")
	for _, key := range []string{"gone.txt", "swept.txt"} {
		if _, err := away.DeleteObject(t.Context(), &s3.DeleteObjectInput{Bucket: &away.bucket, Key: away.key(key)}); err != nil {
			t.Fatal(err)
		}
	}
	away.put("added.txt", "added")
	owner.refused(503, "object_changed", "GET", read("edited.txt"), nil, "Range: bytes=0-4")
	if now := owner.want(200, "GET", read("edited.txt"), nil); string(now.body) != "other version" || now.Header.Get("ETag") != md5Tag("other version") {
		t.Errorf("edited file = %q", now.body)
	}
	owner.refused(503, "object_changed", "GET", read("same.txt"), nil, "If-None-Match: "+md5Tag("first version"))
	if now := owner.idOf("same.txt"); now != first {
		t.Errorf("a file that was written again went from %s to %s", first, now)
	}
	owner.refused(503, "object_changed", "GET", read("gone.txt"), nil)
	owner.refused(404, "not_found", "GET", read("gone.txt"), nil)
	owner.refused(404, "not_found", "GET", read("added.txt"), nil)

	owner.want(202, "POST", owner.at("/attachment/sync"), nil)
	owner.synced("ready", 3)
	if keys := owner.want(200, "GET", owner.at("/objects"), nil).items("data", "key"); !slices.Equal(keys, []string{"added.txt", "edited.txt", "same.txt"}) {
		t.Errorf("keys = %q", keys)
	}
}

func TestDetachingChangesNothingInTheStorage(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, trusting(away.source["endpoint"]))
	in.firstAccount()
	away.put("a.txt", "stays")
	before := away.contents()
	home := in.tenant("olive")
	owner := home.attachTo(away.source)
	owner.synced("ready", 1)
	home.want(204, "DELETE", home.at(""), nil)
	owner.refused(409, "project_not_empty", "DELETE", "/orgs/"+owner.org+"/projects/"+owner.project, nil)
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.refused(404, "not_found", "GET", owner.at("/objects/content?key=a.txt"), nil)
	in.sweep()
	if left := in.count(`SELECT (SELECT count(*) FROM bucket_attachments) + (SELECT count(*) FROM objects) + (SELECT count(*) FROM storage_cleanup)`); left != 0 {
		t.Errorf("%d rows are left", left)
	}
	if after := away.contents(); !maps.Equal(before, after) {
		t.Errorf("detaching changed the storage:\n%v\n%v", before, after)
	}
	if in.events("bucket.attach") != 1 || in.events("bucket.detach") != 1 {
		t.Error("attaching and detaching must be in the audit log")
	}
}

func TestAttachedCredentialsStaySecret(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	away.put("a.txt", "content")
	in := start(t, trusting(away.source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive")
	accessKey, secretKey := away.source["access_key_id"].(string), away.source["secret_access_key"].(string)
	const wrong = "a-secret-that-does-not-work"
	target := "/orgs/" + owner.org + "/projects/" + owner.project + "/attached-buckets"
	attempt := maps.Clone(away.source)
	attempt["secret_access_key"] = wrong
	refusal := owner.refused(422, "attachment_refused", "POST", target, attempt)
	if refusal.str("errors.0.field") != "access_key_id" || refusal.str("errors.0.detail") != "access_denied" {
		t.Errorf("refusal = %s", refusal.body)
	}
	attached := owner.want(201, "POST", target, away.source, "Idempotency-Key: attach-0001")
	replayed := owner.want(201, "POST", target, away.source, "Idempotency-Key: attach-0001")
	if replayed.str("id") != attached.str("id") {
		t.Error("the repeated request attached the bucket twice")
	}
	owner.bucket = attached.str("id")
	owner.synced("ready", 1)
	content := owner.at("/objects/content?key=a.txt")
	unusable := object{"access_key_id": accessKey, "secret_access_key": wrong}
	refusal = owner.refused(422, "attachment_refused", "PATCH", owner.at("/attachment"), unusable)
	owner.want(200, "GET", content, nil)
	changed := owner.want(200, "PATCH", owner.at("/attachment"), object{"access_key_id": accessKey, "secret_access_key": secretKey})

	seen := []string{string(refusal.body), string(attached.body), string(replayed.body), string(changed.body), in.logs.String()}
	for _, path := range []string{owner.at(""), "/orgs/" + owner.org + "/projects/" + owner.project + "/buckets", "/orgs/" + owner.org + "/audit-events"} {
		seen = append(seen, string(owner.want(200, "GET", path, nil).body))
	}
	for _, table := range []string{"bucket_attachments", "audit_events", "idempotency_keys", "buckets"} {
		var dump string
		if err := in.pool.QueryRow(t.Context(), `SELECT coalesce(string_agg(t::text, '|'), '') FROM `+table+` t`).Scan(&dump); err != nil {
			t.Fatal(err)
		}
		seen = append(seen, dump)
	}
	for _, text := range seen {
		for _, value := range []string{secretKey, wrong, accessKey, fmt.Sprintf("%x", secretKey), fmt.Sprintf("%x", accessKey)} {
			if strings.Contains(text, value) {
				t.Errorf("%q is visible in %.300s", value, text)
			}
		}
	}

	old, next := strings.Repeat("k", 32), strings.Repeat("n", 32)
	in.boot("PARCEL_SECRET_KEY="+next, "PARCEL_SECRET_KEY_PREVIOUS="+old)
	owner.want(200, "GET", content, nil)
	in.boot("PARCEL_SECRET_KEY_PREVIOUS=")
	owner.want(200, "GET", content, nil)
	in.boot("PARCEL_SECRET_KEY=" + strings.Repeat("z", 32))
	in.sync()
	if r := in.count(`SELECT count(*) FROM bucket_attachments WHERE sync_state = 'failed' AND last_error = 'credentials_unreadable'`); r != 1 {
		t.Error("unreadable credentials must fail the sync")
	}
	if !strings.Contains(in.logs.String(), "credentials_unreadable") {
		t.Error("the operator is not told that the credentials cannot be read")
	}
}

func TestAttachRefusesInternalEndpoints(t *testing.T) {
	t.Parallel()
	var reached atomic.Int64
	internal := httptest.NewUnstartedServer(http.NotFoundHandler())
	internal.Config.ErrorLog = log.New(io.Discard, "", 0)
	internal.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			reached.Add(1)
		}
	}
	internal.StartTLS()
	t.Cleanup(internal.Close)
	in := start(t, "PARCEL_ATTACH_ENDPOINTS=public")
	in.firstAccount()
	owner := in.tenant("olive")
	target := "/orgs/" + owner.org + "/projects/" + owner.project + "/attached-buckets"
	source := object{"name": "elsewhere", "bucket": "files", "access_key_id": "x", "secret_access_key": "x"}
	for _, endpoint := range []string{
		"http://s3.example.com", internal.URL + "/path", "https://user:pass@s3.example.com", "https://s3.example.com?x=1", "ftp://s3.example.com",
		"file:///etc/passwd", "s3.example.com", "", "https://" + strings.Repeat("a", 300),
	} {
		source["endpoint"] = endpoint
		if r := owner.refused(422, "validation_failed", "POST", target, source); r.str("errors.0.field") != "endpoint" {
			t.Errorf("%q = %s", endpoint, r.body)
		}
	}
	in.boot()
	port := internal.URL[strings.LastIndex(internal.URL, ":"):]
	for _, endpoint := range []string{
		internal.URL, "https://localhost" + port, "https://[::1]" + port, "https://[::ffff:127.0.0.1]" + port, "https://0.0.0.0" + port,
		"https://169.254.169.254", "https://10.0.0.1", "https://192.168.0.1", "https://[fd00:ec2::254]",
	} {
		source["endpoint"], source["path_style"] = endpoint, true
		if r := owner.refused(422, "attachment_refused", "POST", target, source); r.str("errors.0.detail") != "endpoint_unavailable" {
			t.Errorf("%q = %s", endpoint, r.body)
		}
	}
	source["endpoint"] = internal.URL
	if r := owner.want(200, "POST", target+"/test", source); r.str("checks.0.reason") != "endpoint_unavailable" || r.str("checks.1.result") != "not_run" {
		t.Errorf("connection test = %s", r.body)
	}
	owner.limited(target+"/test", source)

	in.boot("PARCEL_ATTACH_ENDPOINTS=", trusting("https://storage.internal"))
	answers := map[string]bool{}
	for _, endpoint := range []string{internal.URL, "http://s3.example.com", "https://s3.example.com", "https://169.254.169.254", "https://storage.internal"} {
		source["endpoint"] = endpoint
		r := owner.refused(422, "attachment_refused", "POST", target, source)
		answers[r.str("detail")+r.str("errors.0.detail")] = true
	}
	if len(answers) != 1 {
		t.Errorf("the answers tell the endpoints apart: %v", answers)
	}
	if refused := strings.Count(in.logs.String(), `"reason":"endpoint_refused"`); refused != 4 {
		t.Errorf("%d of 4 endpoints were refused because they are not listed", refused)
	}
	if reached.Load() != 0 {
		t.Error("Parcel connected to an internal address")
	}
	in.boot(trusting(internal.URL))
	source["endpoint"] = internal.URL
	if r := owner.refused(422, "attachment_refused", "POST", target, source); r.str("errors.0.detail") != "endpoint_unavailable" {
		t.Errorf("an endpoint without a valid certificate = %s", r.body)
	}
	owner.limited(target, source)
	if reached.Load() == 0 {
		t.Error("the operator allowed this address, but Parcel did not connect")
	}
	seen := string(owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?limit=100", nil).body)
	for _, detail := range []string{"private_address", "endpoint_refused", "unreachable"} {
		if strings.Contains(seen, detail) || !strings.Contains(in.logs.String(), `"reason":"`+detail+`"`) {
			t.Errorf("%s belongs in the log of the operator only: %s", detail, seen)
		}
	}
	if !strings.Contains(seen, `"result":"endpoint_unavailable"`) || !strings.Contains(seen, "bucket.attach_refused") {
		t.Errorf("audit log = %s", seen)
	}
	if left := in.count(`SELECT count(*) FROM bucket_attachments`); left != 0 {
		t.Errorf("%d refused endpoints were stored", left)
	}
}

func TestConnectionTestStoresNothing(t *testing.T) {
	t.Parallel()
	refuse := func(w http.ResponseWriter, status int, code string) {
		w.WriteHeader(status)
		_, _ = fmt.Fprintf(w, "<Error><Code>%s</Code><Message>internal words</Message></Error>", code)
	}
	var read atomic.Int64
	source := pretender(t, func(w http.ResponseWriter, r *http.Request) {
		bucket, listed := strings.Split(r.URL.Path, "/")[1], r.URL.Query().Has("list-type")
		switch {
		case bucket == "locked":
			refuse(w, 403, "AccessDenied")
		case bucket == "no-storage":
			_, _ = io.WriteString(w, "internal words")
		case bucket == "empty" && listed:
			answerXML(w, listing{Prefix: "in/"})
		case listed:
			out := listed1("in/a b.txt")
			out.Prefix = "in/"
			answerXML(w, out)
		case r.URL.Path != "/"+bucket+"/in/a b.txt":
			t.Errorf("Parcel reads %q", r.URL.Path)
		case bucket == "unreadable":
			refuse(w, 403, "AccessDenied")
		case bucket == "archived":
			refuse(w, 403, "InvalidObjectState")
		case bucket == "vanished":
			refuse(w, 404, "NoSuchKey")
		case bucket == "replaced":
			_, _ = io.WriteString(w, "<html>")
		default:
			read.Add(1)
			served(w, `"etag"`, "text", modified)
		}
	})
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive")
	known := in.fingerprint(owner.org)
	target := "/orgs/" + owner.org + "/projects/" + owner.project + "/attached-buckets"
	for bucket, want := range map[string]string{
		"working":    "passed passed passed",
		"empty":      "passed passed not_run",
		"archived":   "passed passed not_run",
		"vanished":   "passed passed failed:endpoint_unavailable",
		"replaced":   "passed passed failed:endpoint_unavailable",
		"locked":     "passed failed:access_denied not_run",
		"unreadable": "passed passed failed:read_refused",
		"no-storage": "failed:endpoint_unavailable not_run not_run",
	} {
		source["bucket"], source["prefix"] = bucket, "in/"
		r := owner.want(200, "POST", target+"/test", source)
		var got []string
		for i := range r.items("checks", "name") {
			check := fmt.Sprintf("checks.%d.", i)
			result := r.str(check + "result")
			if (result == "failed") != (r.value(check+"reason") != nil && r.value(check+"detail") != nil) {
				t.Errorf("%s: a reason belongs to a failed check: %s", bucket, r.body)
			}
			if reason := r.value(check + "reason"); reason != nil {
				result += ":" + reason.(string)
			}
			got = append(got, result)
		}
		if strings.Join(got, " ") != want || strings.Contains(string(r.body), "internal words") {
			t.Errorf("%s = %s, want %s", bucket, r.body, want)
		}
	}
	if read.Load() != 1 {
		t.Errorf("Parcel read %d files", read.Load())
	}
	source["bucket"] = "unreadable"
	if r := owner.refused(422, "attachment_refused", "POST", target, source); r.str("errors.0.detail") != "read_refused" {
		t.Errorf("attaching without the right to read = %s", r.body)
	}
	source["region"] = "not a region"
	owner.refused(422, "validation_failed", "POST", target+"/test", source)
	after := in.fingerprint(owner.org)
	known["audit_events"], after["audit_events"] = "", ""
	if !maps.Equal(known, after) {
		t.Errorf("a connection test left traces:\n%v\n%v", known, after)
	}
	recorded := map[string]int{}
	for _, action := range owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?limit=100", nil).items("data", "action") {
		recorded[action]++
	}
	if recorded["bucket.attach_test"] != 8 || recorded["bucket.attach_refused"] != 1 {
		t.Errorf("audit log = %v", recorded)
	}
}

func TestSyncReportsItsProgress(t *testing.T) {
	t.Parallel()
	var owner tenant
	var broken atomic.Bool
	source := pretender(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case broken.Load():
			w.WriteHeader(403)
		case r.URL.Query().Get("max-keys") == "1":
			answerXML(w, listing{})
		case !r.URL.Query().Has("continuation-token"):
			if now := owner.want(200, "GET", owner.at(""), nil); now.value("attachment.found_objects") != 0.0 {
				t.Errorf("at the start of the sync: %s", now.body)
			}
			first := listed1("a.txt", "b.txt")
			first.IsTruncated, first.NextContinuationToken = true, "next"
			answerXML(w, first)
		default:
			if now := owner.want(200, "GET", owner.at(""), nil); now.str("attachment.sync_state") != "syncing" || now.value("attachment.found_objects") != 2.0 {
				t.Errorf("during the sync: %s", now.body)
			}
			answerXML(w, listed1("c.txt"))
		}
	})
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner = in.tenant("olive").attachTo(source)
	if fresh := owner.want(200, "GET", owner.at(""), nil); fresh.value("attachment.last_attempt_at") != nil || fresh.value("attachment.found_objects") != 0.0 {
		t.Errorf("before the sync: %s", fresh.body)
	}
	for range 2 {
		if done := owner.synced("ready", 3); done.value("attachment.found_objects") != 3.0 || done.str("attachment.last_attempt_at") != done.str("attachment.synced_at") {
			t.Errorf("after the sync: %s", done.body)
		}
	}
	broken.Store(true)
	if failed := owner.synced("failed", 3); failed.str("attachment.last_attempt_at") <= failed.str("attachment.synced_at") {
		t.Errorf("after a failed sync: %s", failed.body)
	}
}

func TestUntrustedAttachmentIsForMembersOnly(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, trusting(away.source["endpoint"]))
	in.firstAccount()
	away.put("a.txt", "members only")
	away.put("photo.png", "members only")
	in.rule(buckets.LinkRules{AttachedFiles: true})
	owner := in.tenant("olive").attachTo(away.source)
	owner.synced("ready", 2)
	owner.publish()
	visitor, direct := in.visitor(), owner.s3(authz.S3Scopes, nil, nil)
	signed, preview, content := owner.presign(nil).str("url"), owner.preview("photo.png"), owner.at("/objects/content?key=a.txt")
	for _, link := range []string{signed, owner.publicURL("a.txt")} {
		visitor.want(200, "GET", link, nil)
	}

	in.exec(`UPDATE bucket_attachments SET trusted = false`)
	for _, method := range []string{"GET", "HEAD"} {
		for _, link := range []string{signed, owner.publicURL("a.txt")} {
			if r := visitor.send(method, link, nil); r.StatusCode < 400 || strings.Contains(string(r.body), "members only") || r.Header.Get("ETag") != "" {
				t.Errorf("%s %s = %d %q %v", method, link, r.StatusCode, r.body, r.Header)
			}
		}
	}
	if r := direct.sign(presigned, "GET", "/elsewhere/a.txt", ""); r.StatusCode != 403 || strings.Contains(string(r.body), "members only") {
		t.Errorf("presigned S3 GET = %d %s", r.StatusCode, r.body)
	}
	owner.refused(403, "attachment_not_trusted", "POST", owner.at("/presign"), object{"method": "GET", "key": "a.txt", "expires_in_seconds": 60})
	if r := owner.want(200, "GET", owner.at(""), nil); r.value("public_base_url") != nil || r.value("attachment.shareable") != false {
		t.Errorf("bucket = %s", r.body)
	}
	if r := owner.want(200, "GET", owner.at("/objects"), nil); r.value("data.0.public_url") != nil {
		t.Errorf("objects = %s", r.body)
	}
	owner.want(200, "PATCH", owner.at(""), object{"visibility": "private"})
	owner.refused(403, "attachment_not_trusted", "PATCH", owner.at(""), object{"visibility": "public"})
	for _, read := range []response{owner.want(200, "GET", content, nil), owner.want(200, "GET", preview, nil), direct.okS3("GET", "/elsewhere/a.txt", "")} {
		if string(read.body) != "members only" {
			t.Errorf("a member reads %q", read.body)
		}
	}

	in.boot()
	if r := owner.want(200, "GET", owner.at(""), nil); r.value("attachment.shareable") != true {
		t.Errorf("trust follows the configuration at the start: %s", r.body)
	}
	in.boot(trusting(""))
	owner.refused(502, "attachment_unavailable", "GET", content, nil)
	if r := owner.synced("failed", 2); r.value("attachment.shareable") != false || r.str("attachment.last_error") != "endpoint_unavailable" {
		t.Errorf("without trust: %s", r.body)
	}
}

func TestAttachedFilesAreModerated(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, withHashList(t, listed), trusting(away.source["endpoint"]))
	admin := in.firstAccount()
	away.put("bad.txt", listed)
	away.put("good.txt", harmless)
	away.put("page.html", "<p>blocked type</p>")
	admin.setPolicy(object{"scan_private": true, "blocked_content_types": []string{"text/html"}})
	in.rule(buckets.LinkRules{AttachedFiles: true})
	owner := in.tenant("olive").attachTo(away.source)
	if r := owner.synced("ready", 2); r.value("attachment.skipped_objects") != 1.0 {
		t.Errorf("bucket = %s", r.body)
	}
	owner.publish()
	visitor, direct := in.visitor(), owner.s3(authz.S3Scopes, nil, nil)
	visitor.refused(503, "awaiting_scan", "GET", owner.publicURL("bad.txt"), nil)
	in.scan()
	visitor.want(200, "GET", owner.publicURL("good.txt"), nil)
	if owner.state("good.txt") != "clean" || owner.state("bad.txt") != "quarantined" {
		t.Fatalf("states = %s, %s", owner.state("good.txt"), owner.state("bad.txt"))
	}
	blocked := func() {
		t.Helper()
		visitor.refused(404, "not_found", "GET", owner.publicURL("bad.txt"), nil)
		owner.refused(403, "object_quarantined", "GET", owner.at("/objects/content?key=bad.txt"), nil)
		direct.refusedS3(403, "AccessDenied", signing{}, "GET", "/elsewhere/bad.txt", "")
	}
	blocked()
	caseID := admin.onlyCase("")
	if r := admin.want(200, "GET", moderated+"/cases/"+caseID, nil); r.value("file.attached") != true || r.value("file.checksum_sha256") != nil || r.str("content") != "in_bucket" {
		t.Errorf("case = %s", r.body)
	}
	for _, action := range []string{"remove", "place_hold"} {
		admin.refused(409, "file_not_stored_here", "POST", moderated+"/cases/"+caseID+"/actions", admin.decision(caseID, object{"action": action}))
	}

	away.put("bad.txt", harmless)
	owner.synced("ready", 2)
	blocked()
	admin.act(caseID, object{"action": "dismiss"})
	owner.synced("ready", 2)
	if state := owner.state("bad.txt"); state != "pending" {
		t.Errorf("after the dismissal the new version is %s, want pending", state)
	}
	in.scan()
	visitor.want(200, "GET", owner.publicURL("bad.txt"), nil)

	away.put("worse.txt", listed)
	owner.synced("ready", 3)
	in.scan()
	second := admin.onlyCase("?status=open")
	outdated := admin.decision(second, object{"action": "quarantine"})
	owner.want(204, "DELETE", owner.at(""), nil)
	admin.refused(409, "case_changed", "POST", moderated+"/cases/"+second+"/actions", outdated)
	if r := admin.want(200, "GET", moderated+"/cases/"+second, nil); r.str("content") != "deleted" || r.value("file.state") != nil {
		t.Errorf("case after detaching = %s", r.body)
	}
	admin.refused(409, "object_gone", "POST", moderated+"/cases/"+second+"/actions", admin.decision(second, object{"action": "quarantine"}))
	if _, stays := away.contents()[*away.key("worse.txt")]; !stays {
		t.Error("moderation deleted a file in the attached storage")
	}
}

func TestADismissalDoesNotReleaseContentNobodyScanned(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		policy object
		want   string
	}{
		"scans private files": {object{"malware_action": "flag", "scan_private": true}, "pending"},
		"scans public files":  {object{"malware_action": "flag"}, "pending"},
		"no longer scans":     {object{"scan_public": false}, "unscanned"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			clamd := clamavtest.Start(t)
			files, source := newShelf(t, clamavtest.Marker, "a.txt", "same.txt")
			in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr, trusting(source["endpoint"]))
			admin := in.firstAccount()
			admin.setPolicy(object{"malware_action": "flag"})
			in.rule(buckets.LinkRules{AttachedFiles: true})
			owner := in.tenant("olive").attachTo(source)
			owner.publish()
			owner.synced("ready", 2)
			in.scan()
			caseOf := func(key string) string {
				t.Helper()
				list := admin.want(200, "GET", moderated+"/cases?status=open", nil)
				return list.str(fmt.Sprintf("data.%d.id", slices.Index(list.items("data", "key"), key)))
			}
			first, same := caseOf("a.txt"), caseOf("same.txt")
			changed := func(id string, want bool) {
				t.Helper()
				if r := admin.want(200, "GET", moderated+"/cases/"+id, nil); r.value("content_changed") != want {
					t.Errorf("content_changed = %v, want %v", r.value("content_changed"), want)
				}
				list := admin.want(200, "GET", moderated+"/cases", nil)
				if i := slices.Index(list.items("data", "id"), id); list.value(fmt.Sprintf("data.%d.content_changed", i)) != want {
					t.Errorf("content_changed in the list is not %v: %s", want, list.body)
				}
			}
			changed(first, false)
			outdated := admin.decision(first, object{"action": "dismiss"})

			files.store("a.txt", version{content: clamavtest.Marker + " again", etag: `"second"`, at: modified.Add(time.Hour)})
			owner.synced("ready", 2)
			admin.refused(409, "case_changed", "POST", moderated+"/cases/"+first+"/actions", outdated)
			told := admin.want(200, "GET", moderated+"/cases/"+first, nil)
			if told.str("events.0.action") != "moderation.file_changed" || told.str("events.0.actor.type") != "system" || told.value("events.0.ip") != nil ||
				told.value("events.0.metadata.size") != told.value("file.size") {
				t.Errorf("the case does not say that its file changed: %s", told.body)
			}
			in.report(owner.publicURL("a.txt"), "other")
			changed(first, true)
			changed(same, false)
			admin.setPolicy(tc.policy)
			if r := admin.act(first, object{"action": "dismiss"}); r.str("file.state") != tc.want {
				t.Errorf("a new version is %s after the dismissal, want %s", r.str("file.state"), tc.want)
			}
			if r := admin.act(same, object{"action": "dismiss"}); r.str("file.state") != "clean" {
				t.Errorf("the version that was scanned is %s after the dismissal, want clean", r.str("file.state"))
			}
			if tc.want == "unscanned" {
				return
			}
			in.scan()
			in.visitor().refused(404, "not_found", "GET", owner.publicURL("a.txt"), nil)
			if state := owner.state("a.txt"); state != "flagged" {
				t.Fatalf("the new version is %s after its scan, want flagged", state)
			}
			changed(caseOf("a.txt"), false)
			if r := admin.act(caseOf("a.txt"), object{"action": "dismiss"}); r.str("file.state") != "clean" {
				t.Errorf("the scanned new version is %s after the dismissal, want clean", r.str("file.state"))
			}
		})
	}
}

func TestAFindingOnTheNewVersionCanBeDismissed(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	files, source := newShelf(t, harmless, "a.txt")
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr, trusting(source["endpoint"]))
	admin := in.firstAccount()
	admin.setPolicy(object{"malware_action": "flag"})
	in.rule(buckets.LinkRules{AttachedFiles: true})
	owner := in.tenant("olive").attachTo(source)
	owner.publish()
	owner.synced("ready", 1)
	in.scan()
	in.report(owner.publicURL("a.txt"), "other")
	files.store("a.txt", version{content: clamavtest.Marker, etag: `"second"`, at: modified.Add(time.Hour)})
	owner.synced("ready", 1)
	in.scan()
	if r := admin.act(admin.onlyCase(""), object{"action": "dismiss"}); r.str("file.state") != "clean" {
		t.Errorf("the file is %s, want clean: its content did not change after the finding", r.str("file.state"))
	}
}

type entry struct {
	Key          string
	LastModified time.Time
	ETag         string
	Size         int64
}

type listing struct {
	XMLName               xml.Name `xml:"ListBucketResult"`
	Name                  string   `xml:",omitempty"`
	Prefix                string
	Contents              []entry
	IsTruncated           bool
	NextContinuationToken string `xml:",omitempty"`
}

var modified = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func listed1(keys ...string) listing {
	var out listing
	for _, key := range keys {
		out.Contents = append(out.Contents, entry{Key: key, LastModified: modified, ETag: `"etag"`, Size: 4})
	}
	return out
}

func answerXML(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/xml")
	_ = xml.NewEncoder(w).Encode(body)
}

func pretender(t *testing.T, handle http.HandlerFunc) (source object) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Parcel-Attached") != "1" || r.Method != http.MethodGet && r.Method != http.MethodHead {
			t.Errorf("unexpected request %s %s %v", r.Method, r.URL, r.Header)
		}
		handle(w, r)
	}))
	t.Cleanup(server.Close)
	return object{"name": "elsewhere", "endpoint": server.URL, "bucket": "files", "access_key_id": "x", "secret_access_key": "x"}
}

func served(w http.ResponseWriter, etag, body string, at time.Time) {
	w.Header().Set("ETag", etag)
	w.Header().Set("Last-Modified", at.Format(http.TimeFormat))
	w.Header().Set("Content-Length", fmt.Sprint(len(body)))
	_, _ = io.WriteString(w, body)
}

func behave(w http.ResponseWriter, r *http.Request, out listing) {
	if r.URL.Query().Has("list-type") {
		answerXML(w, out)
		return
	}
	served(w, `"etag"`, "text", modified)
}

func TestStorageThatMisbehavesIsRefused(t *testing.T) {
	t.Parallel()
	page := func(more listing, token string) listing {
		more.IsTruncated, more.NextContinuationToken = true, token
		return more
	}
	for name, tc := range map[string]struct {
		reason string
		answer func(w http.ResponseWriter, call int64)
	}{
		"keys out of order": {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { answerXML(w, listed1("b", "a")) }},
		"a key twice":       {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { answerXML(w, listed1("a", "a")) }},
		"the same page":     {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { answerXML(w, page(listed1("a"), "next")) }},
		"no token":          {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { answerXML(w, page(listed1("a"), "")) }},
		"no XML":            {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { _, _ = io.WriteString(w, "<html>") }},
		"a text":            {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { _, _ = io.WriteString(w, "Back soon") }},
		"a web page":        {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { _, _ = io.WriteString(w, "<html><p>Back soon</p></html>") }},
		"nothing":           {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) {}},
		"a server error":    {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) { w.WriteHeader(500) }},
		"a refusal":         {"access_denied", func(w http.ResponseWriter, _ int64) { w.WriteHeader(403) }},
		"a missing bucket":  {"bucket_not_found", func(w http.ResponseWriter, _ int64) { w.WriteHeader(404) }},
		"a redirect": {"wrong_region", func(w http.ResponseWriter, _ int64) {
			w.Header().Set("Location", "http://169.254.169.254/")
			w.WriteHeader(301)
		}},
		"an endless listing": {"endpoint_unavailable", func(w http.ResponseWriter, _ int64) {
			_, _ = io.WriteString(w, "<ListBucketResult><IsTruncated>false</IsTruncated>")
			for range 40 << 10 {
				if _, err := io.WriteString(w, strings.Repeat("<x></x>", 150)); err != nil {
					return
				}
			}
			_, _ = io.WriteString(w, "</ListBucketResult>")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var broken atomic.Bool
			var calls atomic.Int64
			source := pretender(t, func(w http.ResponseWriter, r *http.Request) {
				if !broken.Load() {
					behave(w, r, listed1("kept.txt"))
					return
				}
				tc.answer(w, calls.Add(1))
			})
			in := start(t, trusting(source["endpoint"]))
			in.firstAccount()
			owner := in.tenant("olive").attachTo(source)
			owner.synced("ready", 1)
			broken.Store(true)
			in.sync()
			if r := owner.want(200, "GET", owner.at(""), nil); r.str("attachment.sync_state") != "failed" || r.value("attachment.last_error") != tc.reason {
				t.Errorf("bucket = %s, want %s", r.body, tc.reason)
			}
			owner.want(200, "GET", owner.at("/objects/metadata?key=kept.txt"), nil)
		})
	}
}

func TestOnlyTheIndexedVersionIsServed(t *testing.T) {
	t.Parallel()
	for name, get := range map[string]func(w http.ResponseWriter){
		"another tag":  func(w http.ResponseWriter) { served(w, `"other"`, "evil", modified) },
		"another date": func(w http.ResponseWriter) { served(w, `"etag"`, "evil", modified.Add(time.Hour)) },
		"another size": func(w http.ResponseWriter) { served(w, `"etag"`, "evil and longer", modified) },
		"no date":      func(w http.ResponseWriter) { w.Header().Set("ETag", `"etag"`); _, _ = io.WriteString(w, "evil") },
		"part of another": func(w http.ResponseWriter) {
			w.Header().Set("Content-Range", "bytes 0-3/9000")
			served(w, `"etag"`, "evil", modified)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var broken atomic.Bool
			source := pretender(t, func(w http.ResponseWriter, r *http.Request) {
				if broken.Load() && r.Method == http.MethodGet && !r.URL.Query().Has("list-type") {
					get(w)
					return
				}
				behave(w, r, listed1("a.txt"))
			})
			in := start(t, trusting(source["endpoint"]))
			in.firstAccount()
			owner := in.tenant("olive").attachTo(source)
			owner.synced("ready", 1)
			broken.Store(true)
			req := owner.request("GET", owner.at("/objects/content?key=a.txt"), nil)
			res, err := owner.http.Do(req)
			if err != nil {
				return
			}
			defer res.Body.Close()
			if body, _ := io.ReadAll(res.Body); strings.Contains(string(body), "evil") {
				t.Errorf("Parcel served %d %q", res.StatusCode, body)
			}
		})
	}
}

func TestOneOrganizationSyncsOneBucketAtATime(t *testing.T) {
	t.Parallel()
	source := pretender(t, func(w http.ResponseWriter, r *http.Request) { behave(w, r, listed1("a.txt")) })
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	first := in.tenant("olive").attachTo(source)
	source["name"] = "another"
	second := first.attachTo(source)
	in.exec(`INSERT INTO organization_turns (organization_id, work, holder, ends_at) VALUES ($1, 'sync', gen_random_uuid(), now() + interval '1 minute')`, first.org)
	in.app.SyncAttached(t.Context())
	for _, tn := range []tenant{first, second} {
		if r := tn.want(200, "GET", tn.at(""), nil); r.str("attachment.sync_state") != "pending" {
			t.Errorf("a bucket is synced while another run has the turn: %s", r.body)
		}
	}
	in.exec(`UPDATE organization_turns SET ends_at = now()`)
	second.synced("ready", 1)
	first.synced("ready", 1)
}

func TestSyncGivesWayToAChange(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		change string
		left   int
	}{
		"new credentials": {`UPDATE bucket_attachments SET sync_state = 'pending', sync_run = NULL, sync_not_before = now() + interval '1 hour'`, 1},
		"detached":        {`WITH gone AS (DELETE FROM objects) DELETE FROM buckets WHERE name = 'elsewhere'`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var in *instance
			var calls atomic.Int64
			source := pretender(t, func(w http.ResponseWriter, _ *http.Request) {
				switch calls.Add(1) {
				case 1:
					answerXML(w, listing{})
				case 2:
					first := listed1("a.txt")
					first.IsTruncated, first.NextContinuationToken = true, "next"
					answerXML(w, first)
				default:
					in.exec(tc.change)
					answerXML(w, listed1("b.txt"))
				}
			})
			in = start(t, trusting(source["endpoint"]))
			in.firstAccount()
			in.tenant("olive").attachTo(source)
			in.app.SyncAttached(t.Context())
			if left := in.count(`SELECT count(*) FROM objects`); left != tc.left {
				t.Errorf("%d objects, want %d", left, tc.left)
			}
			if finished := in.count(`SELECT count(*) FROM bucket_attachments WHERE sync_state <> 'pending' OR synced_at IS NOT NULL`); finished != 0 {
				t.Error("a run that lost its attachment reported a result")
			}
			if strings.Contains(in.logs.String(), `"level":"ERROR"`) {
				t.Errorf("logs = %s", in.logs)
			}
		})
	}
}

func TestAttachedFilesStayPrivateWithoutASharingPolicy(t *testing.T) {
	t.Parallel()
	_, source := newShelf(t, "members only", "a.txt", "photo.png")
	in := start(t, trusting(source["endpoint"]))
	admin := in.firstAccount()
	home := in.tenant("olive")
	home.put("mine.txt", "mine")
	owner := home.attachTo(source)
	owner.synced("ready", 2)
	visitor, direct := in.visitor(), owner.s3(authz.S3Scopes, nil, nil)
	sign := object{"method": "GET", "key": "a.txt", "expires_in_seconds": 60}
	if r := owner.want(200, "GET", owner.at(""), nil); r.value("attachment.trusted") != true || r.value("attachment.shareable") != false {
		t.Errorf("bucket = %s", r.body)
	}
	owner.refused(403, "attachment_sharing_off", "PATCH", owner.at(""), object{"visibility": "public"})
	owner.refused(403, "attachment_sharing_off", "POST", owner.at("/presign"), sign)

	in.rule(buckets.LinkRules{AttachedFiles: true})
	owner.publish()
	signed := owner.presign(nil).str("url")
	for _, link := range []string{signed, owner.publicURL("a.txt")} {
		visitor.want(200, "GET", link, nil)
	}
	if r := direct.sign(presigned, "GET", "/elsewhere?list-type=2", ""); r.StatusCode != 200 {
		t.Errorf("presigned list = %d %s", r.StatusCode, r.body)
	}
	in.report(owner.publicURL("a.txt"), "copyright")
	caseID := admin.onlyCase("")
	if r := admin.want(200, "GET", moderated+"/cases/"+caseID, nil); r.str("reach.signed_links") == "blocked" {
		t.Errorf("reach while shared = %s", r.body)
	}

	in.rule(buckets.LinkRules{})
	for _, link := range []string{signed, owner.publicURL("a.txt")} {
		if r := visitor.send("GET", link, nil); r.StatusCode < 400 || strings.Contains(string(r.body), "members only") || r.Header.Get("ETag") != "" {
			t.Errorf("GET %s = %d %q", link, r.StatusCode, r.body)
		}
	}
	for _, path := range []string{"/elsewhere/a.txt", "/elsewhere?list-type=2", "/elsewhere"} {
		if r := direct.sign(presigned, "GET", path, ""); r.StatusCode != 403 || strings.Contains(string(r.body), "a.txt</Key>") {
			t.Errorf("presigned %s = %d %s", path, r.StatusCode, r.body)
		}
	}
	for _, where := range []string{moderated + "/cases/" + caseID, moderated + "/cases"} {
		if r := admin.want(200, "GET", where, nil); !strings.Contains(string(r.body), `"signed_links":"blocked"`) {
			t.Errorf("reach after the policy changed = %s", r.body)
		}
	}
	bucket := owner.want(200, "GET", owner.at(""), nil)
	list := owner.want(200, "GET", "/orgs/"+owner.org+"/projects/"+owner.project+"/buckets", nil)
	if bucket.value("public_base_url") != nil || !strings.Contains(string(list.body), `"shareable":false`) || strings.Contains(string(list.body), `"shareable":true`) {
		t.Errorf("bucket = %s, list = %s", bucket.body, list.body)
	}
	for _, read := range []response{
		owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil), owner.want(200, "GET", owner.preview("photo.png"), nil), direct.okS3("GET", "/elsewhere/a.txt", ""),
	} {
		if string(read.body) != "members only" {
			t.Errorf("a member reads %q", read.body)
		}
	}
	if r := visitor.want(200, "GET", home.presign(object{"key": "mine.txt"}).str("url"), nil); string(r.body) != "mine" {
		t.Errorf("files that Parcel stores = %q", r.body)
	}
}

func TestPresignedURLsFollowTheSharingPolicy(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "content")
	key := owner.s3(authz.S3Scopes, nil, nil)
	visitor := in.visitor()
	ask := func(method string, seconds int) object {
		return object{"method": method, "key": "a.txt", "expires_in_seconds": seconds}
	}

	in.rule(buckets.LinkRules{Longest: time.Hour})
	for _, method := range []string{"GET", "PUT"} {
		owner.want(200, "POST", owner.at("/presign"), ask(method, 3600))
		if r := owner.refused(422, "share_policy_violation", "POST", owner.at("/presign"), ask(method, 3601)); r.str("errors.0.field") != "expires_in_seconds" {
			t.Errorf("%s = %s", method, r.body)
		}
	}
	if r := key.sign(signing{expires: time.Hour}, "GET", "/files/a.txt", ""); r.StatusCode != 200 {
		t.Errorf("within the limit = %d %s", r.StatusCode, r.body)
	}
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		if r := key.sign(signing{expires: time.Hour + time.Second}, method, "/files/a.txt", ""); r.StatusCode != 403 || !strings.Contains(string(r.body), "<Code>AccessDenied</Code>") || !strings.Contains(string(r.body), "at most 3600") {
			t.Errorf("%s beyond the limit = %d %s", method, r.StatusCode, r.body)
		}
	}
	earlier := owner.presign(nil).str("url")
	visitor.want(200, "GET", earlier, nil)

	in.rule(buckets.LinkRules{})
	long, upload := owner.presign(ask("GET", 7200)).str("url"), owner.presign(ask("PUT", 7200)).str("url")
	in.rule(buckets.LinkRules{Longest: time.Hour})
	visitor.refused(403, "share_policy_violation", "GET", long, nil)
	visitor.refused(403, "share_policy_violation", "PUT", upload, "changed")
	in.rule(buckets.LinkRules{Longest: 2 * time.Hour})
	visitor.want(200, "GET", long, nil)

	in.rule(buckets.LinkRules{RevocableOnly: true})
	for _, method := range []string{"GET", "PUT"} {
		owner.refused(403, "presigned_links_off", "POST", owner.at("/presign"), ask(method, 60))
	}
	if r := key.sign(presigned, "GET", "/files/a.txt", ""); r.StatusCode != 403 || !strings.Contains(string(r.body), "revoked one by one") {
		t.Errorf("presigned S3 GET = %d %s", r.StatusCode, r.body)
	}
	if r := visitor.send("GET", earlier, nil); r.StatusCode != 403 || r.str("code") != "presigned_links_off" {
		t.Errorf("a URL from before the policy = %d %s", r.StatusCode, r.body)
	}
	key.okS3("GET", "/files/a.txt", "")
	owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(200, "GET", owner.preview("a.txt"), nil)
}

func TestPresignedCopiesRespectTheirSource(t *testing.T) {
	t.Parallel()
	_, source := newShelf(t, harmless, "a.txt")
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive")
	owner.attachTo(source).synced("ready", 1)
	key := owner.s3(authz.S3Scopes, nil, nil)
	const from = "X-Amz-Copy-Source: /elsewhere/a.txt"
	copies := map[string]string{"copy": "/files/copy.txt", "part": key.multipart("part.txt")}
	for name, path := range copies {
		if r := key.sign(presigned, "PUT", path, "", from); r.StatusCode != 403 || !strings.Contains(string(r.body), "<Code>AccessDenied</Code>") {
			t.Errorf("presigned %s from a bucket for members only = %d %s", name, r.StatusCode, r.body)
		}
		if r := key.sign(signing{}, "PUT", path, "", from); r.StatusCode != 200 {
			t.Errorf("signed %s = %d %s", name, r.StatusCode, r.body)
		}
	}
	in.rule(buckets.LinkRules{AttachedFiles: true})
	for name, path := range copies {
		if r := key.sign(presigned, "PUT", path, "", from); r.StatusCode != 200 {
			t.Errorf("presigned %s from a shareable bucket = %d %s", name, r.StatusCode, r.body)
		}
	}
}
