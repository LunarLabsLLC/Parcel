package httpapi_test

import (
	"bufio"
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func sum(content string) string {
	digest := sha256.Sum256([]byte(content))
	return hex.EncodeToString(digest[:])
}

func (in *instance) storedFiles() int {
	in.t.Helper()
	files := 0
	err := filepath.WalkDir(in.files, func(_ string, entry os.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			files++
		}
		return err
	})
	if err != nil {
		in.t.Fatal(err)
	}
	return files
}

func (in *instance) sweep() {
	in.t.Helper()
	in.exec(`UPDATE storage_cleanup SET not_before = now() WHERE not_before < now() + interval '10 minutes'`)
	in.app.Maintain(in.t.Context())
}

func md5Tag(content string) string {
	return fmt.Sprintf(`"%x"`, md5.Sum([]byte(content)))
}

func TestObjectRoundTrip(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	const key, body = "docs/Résumé & notes?.txt", "hello parcel"
	at := func(route string) string { return owner.at(route + "?key=" + url.QueryEscape(key)) }

	stored := owner.want(201, "PUT", at("/objects/content"), body, "X-Checksum-Sha256: "+sum(body))
	if stored.str("checksum_sha256") != sum(body) || stored.str("etag") != md5Tag(body) || !strings.HasPrefix(stored.str("content_type"), "text/plain") || stored.value("size") != float64(len(body)) {
		t.Errorf("stored = %s", stored.body)
	}
	got := owner.want(200, "GET", at("/objects/content"), nil)
	digest := sha256.Sum256([]byte(body))
	if string(got.body) != body || got.Header.Get("Repr-Digest") != "sha-256=:"+base64.StdEncoding.EncodeToString(digest[:])+":" {
		t.Errorf("download = %q %v", got.body, got.Header)
	}
	if disposition := got.Header.Get("Content-Disposition"); !strings.HasPrefix(disposition, "attachment") || got.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("disposition = %s", disposition)
	}
	if head := owner.want(200, "HEAD", at("/objects/content"), nil); head.ContentLength != int64(len(body)) || len(head.body) != 0 {
		t.Errorf("head length = %d", head.ContentLength)
	}
	for header, want := range map[string]string{"bytes=0-4": "hello", "bytes=6-": "parcel", "bytes=-6": "parcel", "bytes=6-999": "parcel"} {
		if part := owner.want(206, "GET", at("/objects/content"), nil, "Range: "+header); string(part.body) != want {
			t.Errorf("%s = %q, want %q", header, part.body, want)
		}
	}
	owner.want(416, "GET", at("/objects/content"), nil, "Range: bytes=500-600")
	owner.want(304, "GET", at("/objects/content"), nil, "If-None-Match: "+got.Header.Get("ETag"))
	owner.want(200, "GET", at("/objects/content"), nil, "Range: bytes=0-4", `If-Range: "stale"`)

	owner.refused(412, "object_exists", "PUT", at("/objects/content"), "other", "If-None-Match: *")
	owner.refused(422, "checksum_mismatch", "PUT", at("/objects/content"), "other", "X-Checksum-Sha256: "+sum(body))
	owner.refused(422, "validation_failed", "PUT", at("/objects/content"), "other", "X-Checksum-Sha256: zz")
	owner.refused(422, "validation_failed", "PUT", at("/objects/content"), "other", `If-None-Match: "abc"`)
	if again := owner.want(200, "GET", at("/objects/content"), nil); string(again.body) != body {
		t.Errorf("a refused upload changed the object to %q", again.body)
	}
	replaced := owner.want(200, "PUT", at("/objects/content"), "v2")
	if replaced.str("id") != stored.str("id") {
		t.Error("replacing an object changed its ID")
	}
	if usage := owner.want(200, "GET", owner.at(""), nil); usage.value("used_bytes") != 2.0 || usage.value("object_count") != 1.0 {
		t.Errorf("bucket = %s", usage.body)
	}
	owner.want(204, "DELETE", at("/objects"), nil)
	owner.refused(404, "not_found", "GET", at("/objects/content"), nil)
	owner.refused(404, "not_found", "DELETE", at("/objects"), nil)
	if usage := owner.want(200, "GET", owner.at(""), nil); usage.value("used_bytes") != 0.0 || usage.value("object_count") != 0.0 {
		t.Errorf("bucket = %s", usage.body)
	}
	in.sweep()
	if files, queued := in.storedFiles(), in.count(`SELECT count(*) FROM storage_cleanup`); files != 0 || queued != 0 {
		t.Errorf("%d files and %d queue entries left", files, queued)
	}
}

func TestObjectKeysCannotLeaveTheBucket(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	for _, key := range []string{"", "/etc/passwd", "../secret", "a/../../b", "a/./b", "a/..", "nul\x00l", "line\nbreak", "\xff\xfe", strings.Repeat("a", 1025), "a\U0010FFFF"} {
		if r := owner.send("PUT", owner.at("/objects/content?key="+url.QueryEscape(key)), "x"); r.StatusCode != 422 {
			t.Errorf("key %q = %d: %s", key, r.StatusCode, r.body)
		}
	}
	for _, key := range []string{"..hidden", "a..b", `C:\windows\system32`, "a//b", "trailing/", "%2e%2e/x", "emoji-📦", " space "} {
		owner.put(key, key)
		if got := owner.want(200, "GET", owner.at("/objects/content?key="+url.QueryEscape(key)), nil); string(got.body) != key {
			t.Errorf("key %q returned %q", key, got.body)
		}
	}
	err := filepath.WalkDir(in.files, func(path string, _ os.DirEntry, err error) error {
		for _, word := range []string{"hidden", "windows", "emoji", "trailing"} {
			if strings.Contains(path, word) {
				t.Errorf("an object key reached the filesystem: %s", path)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewNamesHaveNoInvisibleCharacters(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	for _, hidden := range []string{"\u202e", "\u202d", "\u2066", "\u2069", "\u200b", "\u200d", "\u200e", "\u00ad", "\ufeff", "\U000E0041"} {
		name := "a" + hidden + "b.txt"
		for path, body := range map[string]any{
			"/multipart-uploads": object{"key": name},
			"/presign":           object{"key": name, "method": "PUT", "expires_in_seconds": 60},
			"/shares?filename=" + url.QueryEscape(name): "x",
			"/shares?folder=" + url.QueryEscape(name):   "x",
		} {
			owner.refused(422, "validation_failed", "POST", owner.at(path), body)
		}
		owner.refused(422, "validation_failed", "PUT", owner.at("/objects/content?key="+url.QueryEscape(name)), "x")
	}

	const old = "a\u202eb.txt"
	owner.put("a.txt", harmless)
	in.exec(`UPDATE objects SET key = $1 WHERE bucket_id = $2`, old, owner.bucket)
	query := "?key=" + url.QueryEscape(old)
	owner.want(200, "GET", owner.at("/objects/content"+query), nil)
	signed := owner.want(200, "POST", owner.at("/presign"), object{"key": old, "method": "GET", "expires_in_seconds": 60})
	in.visitor().want(200, "GET", signed.str("url"), nil)
	owner.want(200, "PATCH", owner.at("/objects/metadata"+query), object{"cache_control": "no-store"})
	owner.want(204, "DELETE", owner.at("/objects"+query), nil)
}

func TestObjectMetadata(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("page.html", "<h1>hi</h1>", "Content-Type: text/html; charset=utf-8")
	target := owner.at("/objects/metadata?key=page.html")
	owner.want(200, "PATCH", target, object{"metadata": object{"build": "42"}, "cache_control": "max-age=60"})
	kept := owner.want(200, "PATCH", target, object{"content_type": "text/plain"})
	if kept.str("metadata.build") != "42" || kept.str("cache_control") != "max-age=60" || kept.str("content_type") != "text/plain" {
		t.Errorf("a partial update lost fields: %s", kept.body)
	}
	cleared := owner.want(200, "PATCH", target, object{"cache_control": nil, "metadata": object{}})
	if cleared.value("cache_control") != nil || len(cleared.value("metadata").(map[string]any)) != 0 {
		t.Errorf("cleared = %s", cleared.body)
	}
	for name, body := range map[string]object{
		"nothing":        {},
		"bad type":       {"content_type": "nonsense"},
		"header split":   {"cache_control": "no-cache\r\nSet-Cookie: a=b"},
		"type injection": {"content_type": "text/plain\r\nX: y"},
		"metadata key":   {"metadata": object{"Upper Case": "x"}},
		"metadata value": {"metadata": object{"ok": "line\nbreak"}},
	} {
		if r := owner.send("PATCH", target, body); r.StatusCode != 422 {
			t.Errorf("%s = %d: %s", name, r.StatusCode, r.body)
		}
	}
}

func TestListingObjects(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	keys := []string{"a.txt", "builds/1/app.zip", "builds/1/sum.txt", "builds/2/app.zip", "builds/readme.md", "builds0", "c_d.txt", "cXd.txt", "é.txt"}
	for _, key := range keys {
		owner.put(key, key)
	}
	walk := func(query string) (objects, prefixes []string) {
		t.Helper()
		cursor := ""
		for range 20 {
			page := owner.want(200, "GET", owner.at("/objects?"+query+cursor), nil)
			objects = append(objects, page.items("data", "key")...)
			prefixes = append(prefixes, page.items("prefixes", "")...)
			next, more := page.value("next_cursor").(string)
			if !more {
				return objects, prefixes
			}
			cursor = "&cursor=" + url.QueryEscape(next)
		}
		t.Fatalf("?%s never ends", query)
		return nil, nil
	}
	for _, limit := range []int{1, 2, 3, 100} {
		check := func(query string, wantKeys, wantPrefixes []string) {
			t.Helper()
			gotKeys, gotPrefixes := walk(fmt.Sprintf("limit=%d&%s", limit, query))
			if !slices.Equal(gotKeys, wantKeys) || !slices.Equal(gotPrefixes, wantPrefixes) {
				t.Errorf("limit %d ?%s = %q %q, want %q %q", limit, query, gotKeys, gotPrefixes, wantKeys, wantPrefixes)
			}
		}
		sorted := slices.Sorted(slices.Values(keys))
		check("", sorted, nil)
		check("prefix=builds/", []string{"builds/1/app.zip", "builds/1/sum.txt", "builds/2/app.zip", "builds/readme.md"}, nil)
		check("delimiter=/", []string{"a.txt", "builds0", "cXd.txt", "c_d.txt", "é.txt"}, []string{"builds/"})
		check("prefix=builds/&delimiter=/", []string{"builds/readme.md"}, []string{"builds/1/", "builds/2/"})
		check("prefix=c_", []string{"c_d.txt"}, nil)
		check("prefix=%25", nil, nil)
	}
	owner.refused(422, "validation_failed", "GET", owner.at("/objects?cursor=%21%21"), nil)
	owner.refused(422, "validation_failed", "GET", owner.at("/objects?limit=1001"), nil)
}

func TestQuotaHoldsUnderConcurrency(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitBucket(object{"quota_bytes": 1000})
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			owner.send("PUT", owner.at(fmt.Sprintf("/objects/content?key=%d", i)), strings.Repeat("x", 300))
		})
	}
	wg.Wait()
	bucket := owner.want(200, "GET", owner.at(""), nil)
	if bucket.value("used_bytes") != 900.0 || bucket.value("object_count") != 3.0 {
		t.Errorf("bucket = %s", bucket.body)
	}
	if real := in.count(`SELECT sum(size) FROM objects`); real != 900 {
		t.Errorf("objects hold %d bytes", real)
	}
	owner.refused(507, "quota_exceeded", "PUT", owner.at("/objects/content?key=big"), strings.Repeat("x", 101))
	owner.refused(507, "quota_exceeded", "PUT", owner.at("/objects/content?key=chunked"), io.MultiReader(strings.NewReader(strings.Repeat("x", 101))))
	owner.want(201, "PUT", owner.at("/objects/content?key=fits"), strings.Repeat("x", 100))
	var kept string
	if err := in.pool.QueryRow(t.Context(), `SELECT key FROM objects WHERE size = 300 LIMIT 1`).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	owner.refused(507, "quota_exceeded", "PUT", owner.at("/objects/content?key="+kept), strings.Repeat("y", 300))
	owner.limitBucket(object{"quota_bytes": nil})
	owner.want(200, "PUT", owner.at("/objects/content?key="+kept), strings.Repeat("y", 300))
	owner.want(201, "PUT", owner.at("/objects/content?key=big"), strings.Repeat("x", 5000))
	in.sweep()
	if files := in.storedFiles(); files != 5 {
		t.Errorf("%d files on disk for 5 objects", files)
	}
}

func TestUploadLimit(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_MAX_UPLOAD_BYTES=1048576")
	in.firstAccount()
	owner := in.tenant("olive")
	big := bytes.Repeat([]byte("x"), 1<<20+1)
	owner.refused(413, "upload_too_large", "PUT", owner.at("/objects/content?key=big"), big)
	owner.refused(413, "upload_too_large", "PUT", owner.at("/objects/content?key=big"), io.MultiReader(bytes.NewReader(big)))
	owner.want(201, "PUT", owner.at("/objects/content?key=big"), big[1:])
	in.sweep()
	if files := in.storedFiles(); files != 1 {
		t.Errorf("%d files on disk", files)
	}
}

func TestInterruptedUploadLeavesNothing(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("report.txt", "first version")
	for _, key := range []string{"report.txt", "new.txt"} {
		req := owner.request("PUT", owner.at("/objects/content?key="+key), io.MultiReader(strings.NewReader("half"), iotest.ErrReader(io.ErrClosedPipe)))
		if res, err := owner.http.Do(req); err == nil {
			res.Body.Close()
			t.Fatalf("interrupted upload = %d", res.StatusCode)
		}
	}
	if got := owner.want(200, "GET", owner.at("/objects/content?key=report.txt"), nil); string(got.body) != "first version" {
		t.Errorf("object = %q", got.body)
	}
	owner.refused(404, "not_found", "GET", owner.at("/objects/content?key=new.txt"), nil)
	in.eventually("failed uploads are cleaned up", func() bool {
		in.sweep()
		return in.storedFiles() == 1
	})
}

func TestAShortUploadIsTheFaultOfItsSender(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	sender := in.keyClient(second(owner.key([]string{"shares.create", "object:read", "object:write"}, nil)))
	body, header := form(t, "file", "a.txt", "text/plain", strings.Repeat("x", 600))
	for way, req := range map[string]*http.Request{
		"file": sender.request("PUT", owner.file("a.txt"), strings.NewReader(strings.Repeat("x", 600))),
		"form": sender.request("POST", owner.at("/shares"), bytes.NewReader(body[:500]), header),
	} {
		req.ContentLength += 400
		var sent bytes.Buffer
		_ = req.Write(&sent)
		conn := must[net.Conn](t)(new(net.Dialer).DialContext(t.Context(), "tcp", in.server.Listener.Addr().String()))
		defer conn.Close()
		must[int](t)(conn.Write(sent.Bytes()))
		if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
			t.Fatal(err)
		}
		res, err := http.ReadResponse(bufio.NewReader(conn), req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if told := string(must[[]byte](t)(io.ReadAll(res.Body))); res.StatusCode != 400 || !strings.Contains(told, "upload_interrupted") {
			t.Errorf("%s = %d %s", way, res.StatusCode, told)
		}
	}
	sender.refused(400, "upload_interrupted", "POST", owner.at("/shares"), body[:len(body)-20], header)
}

func TestReplacedContentIsRemovedLater(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "one")
	owner.put("a.txt", "two")
	in.app.Maintain(t.Context())
	if files := in.storedFiles(); files != 2 {
		t.Errorf("%d files right after a replace, want 2 so that running downloads finish", files)
	}
	in.sweep()
	if files := in.storedFiles(); files != 1 {
		t.Errorf("%d files after cleanup", files)
	}
	if got := owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil); string(got.body) != "two" {
		t.Errorf("object = %q", got.body)
	}
}

func TestBucketRules(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	buckets := "/orgs/" + owner.org + "/projects/" + owner.project + "/buckets"
	owner.refused(409, "bucket_name_taken", "POST", buckets, object{"name": "files", "visibility": "private"})
	for name, body := range map[string]object{
		"name":       {"name": "No Spaces", "visibility": "private"},
		"visibility": {"name": "ok-name", "visibility": "secret"},
		"quota":      {"name": "ok-name", "visibility": "private", "quota_bytes": -1},
	} {
		if r := owner.send("POST", buckets, body); r.StatusCode != 422 {
			t.Errorf("%s = %d: %s", name, r.StatusCode, r.body)
		}
	}
	if owner.want(200, "GET", owner.at(""), nil).value("public_base_url") != nil {
		t.Error("a private bucket has a public URL")
	}
	owner.want(200, "PATCH", owner.at(""), object{"visibility": "public"})
	if base := owner.want(200, "GET", owner.at(""), nil).str("public_base_url"); base != contentOrigin+"/c/"+owner.bucket+"/" {
		t.Errorf("public URL = %s", base)
	}
	_, writeOnly := owner.key(authz.Set{authz.ObjectWrite}, nil)
	in.keyClient(writeOnly).want(201, "PUT", owner.at("/objects/content?key=drop.txt"), "x")
	in.keyClient(writeOnly).refused(403, "permission_denied", "GET", owner.at("/objects/content?key=drop.txt"), nil)
}
