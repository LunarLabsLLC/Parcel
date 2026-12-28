package httpapi_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
)

const (
	listed    = "synthetic content that a synthetic list names"
	harmless  = "nothing to see here"
	moderated = "/admin/moderation"
)

func withHashList(t *testing.T, contents ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "hashes.txt")
	lines := make([]string, len(contents))
	for i, content := range contents {
		lines[i] = sum(content)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	return "PARCEL_HASH_LIST_FILE=" + path
}

func (tn tenant) state(key string) string {
	tn.in.t.Helper()
	return tn.want(200, "GET", tn.at("/objects/metadata?key="+url.QueryEscape(key)), nil).str("moderation_state")
}

func (tn tenant) publicURL(key string) string {
	return contentOrigin + "/c/" + tn.bucket + "/" + key
}

func (tn tenant) publish() {
	tn.in.t.Helper()
	tn.want(200, "PATCH", tn.at(""), object{"visibility": "public"})
}

func (in *instance) scan() {
	in.t.Helper()
	in.exec(`UPDATE objects SET scan_not_before = now() WHERE moderation_state IN ('pending', 'error')`)
	in.app.Scan(in.t.Context())
}

func (c *client) onlyCase(filter string) string {
	c.in.t.Helper()
	list := c.want(200, "GET", moderated+"/cases"+filter, nil)
	if ids := list.items("data", "id"); len(ids) != 1 {
		c.in.t.Fatalf("cases%s = %s", filter, list.body)
	}
	return list.str("data.0.id")
}

func (c *client) decision(caseID string, fields object) object {
	c.in.t.Helper()
	body := object{"note": "checked", "expected_updated_at": c.want(200, "GET", moderated+"/cases/"+caseID, nil).str("updated_at")}
	maps.Copy(body, fields)
	return body
}

func (c *client) act(caseID string, fields object) response {
	c.in.t.Helper()
	return c.want(200, "POST", moderated+"/cases/"+caseID+"/actions", c.decision(caseID, fields))
}

func (c *client) suspension(org string) string {
	c.in.t.Helper()
	list := c.want(200, "GET", moderated+"/suspensions", nil)
	i := slices.Index(list.items("data", "organization_id"), org)
	if i < 0 {
		c.in.t.Fatalf("%s is not suspended: %s", org, list.body)
	}
	return moderated + "/suspensions/" + org + "?expected_created_at=" + url.QueryEscape(list.str(fmt.Sprintf("data.%d.created_at", i)))
}

func complaint(link string) object {
	return object{"url": link, "category": "illegal", "description": "This file breaks the rules.", "good_faith": true}
}

func TestQuarantineBlocksEveryServingPath(t *testing.T) {
	t.Parallel()
	in := start(t, withHashList(t, listed))
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	visitor := in.visitor()
	const key = "bad.txt"
	content, public := owner.at("/objects/content?key="+key), owner.publicURL(key)

	owner.put(key, listed)
	owner.put("good.txt", harmless)
	etag := md5Tag(listed)
	if r := visitor.refused(503, "awaiting_scan", "GET", public, nil); r.Header.Get("Retry-After") == "" || r.Header.Get("ETag") != "" {
		t.Errorf("waiting headers = %v", r.Header)
	}
	signed := owner.presign(object{"key": key}).str("url")
	preview := owner.preview(key)
	share, locked := owner.link(key, nil).url, owner.link(key, object{"password": secret}).url
	unlocked := in.visitor()
	unlocked.want(303, "POST", locked, "password="+url.QueryEscape(secret), asForm)
	signedPut := owner.presign(object{"key": key, "method": "PUT"}).str("url")
	upload := owner.begin(key)
	part := owner.part(upload, 1, []byte("replacement"))
	if got := owner.want(200, "GET", preview, nil); string(got.body) != listed {
		t.Errorf("preview before the scan = %q", got.body)
	}

	direct := owner.s3(authz.S3Scopes, nil, nil)
	pendingPart := direct.multipart("copy.bin")
	direct.refusedS3(503, "ServiceUnavailable", presigned, "GET", "/files/"+key, "")
	direct.refusedS3(503, "ServiceUnavailable", presigned, "GET", "/files/"+key+"?tagging", "")
	if got := direct.okS3("GET", "/files/"+key, ""); string(got.body) != listed {
		t.Errorf("a member reads %q before the scan", got.body)
	}

	in.scan()
	visitor.want(200, "GET", owner.publicURL("good.txt"), nil)
	if got := direct.sign(presigned, "GET", "/files/good.txt", ""); string(got.body) != harmless {
		t.Errorf("presigned S3 GET = %d %s", got.StatusCode, got.body)
	}
	for _, tc := range []struct {
		status             int
		code               string
		how                signing
		method, path, body string
		headers            []string
	}{
		{403, "AccessDenied", signing{}, "GET", "/files/" + key, "", nil},
		{403, "AccessDenied", signing{}, "HEAD", "/files/" + key, "", nil},
		{403, "AccessDenied", signing{}, "GET", "/files/" + key, "", []string{"Range: bytes=0-3"}},
		{403, "AccessDenied", signing{}, "GET", "/files/" + key, "", []string{"If-None-Match: " + etag}},
		{403, "AccessDenied", signing{}, "GET", "/files/" + key, "", []string{"If-Match: \"other\""}},
		{404, "NoSuchKey", presigned, "GET", "/files/" + key, "", nil},
		{404, "NoSuchKey", presigned, "HEAD", "/files/" + key, "", nil},
		{404, "NoSuchKey", presigned, "GET", "/files/" + key + "?tagging", "", nil},
		{403, "AccessDenied", signing{}, "PUT", "/files/" + key, "clean", nil},
		{403, "AccessDenied", presigned, "PUT", "/files/" + key, "clean", nil},
		{403, "AccessDenied", signing{}, "DELETE", "/files/" + key, "", nil},
		{403, "AccessDenied", signing{}, "PUT", "/files/copy.txt", "", []string{"X-Amz-Copy-Source: /files/" + key}},
		{403, "AccessDenied", signing{}, "PUT", "/files/" + key, "", []string{"X-Amz-Copy-Source: /files/good.txt"}},
		{403, "AccessDenied", signing{}, "PUT", "/files/" + key, "", []string{"X-Amz-Copy-Source: /files/" + key, "X-Amz-Metadata-Directive: REPLACE"}},
		{403, "AccessDenied", signing{}, "PUT", pendingPart, "", []string{"X-Amz-Copy-Source: /files/" + key}},
	} {
		r := direct.refusedS3(tc.status, tc.code, tc.how, tc.method, tc.path, tc.body, tc.headers...)
		if strings.Contains(string(r.body), listed[:9]) || r.Header.Get("ETag") != "" || r.Header.Get("X-Amz-Checksum-Sha256") != "" {
			t.Errorf("%s %s leaks the file: %v %s", tc.method, tc.path, r.Header, r.body)
		}
	}
	if r := direct.okS3("POST", "/files?delete", "<Delete><Object><Key>"+key+"</Key></Object></Delete>"); !strings.Contains(string(r.body), "<Code>AccessDenied</Code>") {
		t.Errorf("multi-object delete = %s", r.body)
	}
	key403 := in.keyClient(second(owner.key([]string{"object:read", "object:write", "object:delete"}, nil)))
	for name, attempt := range map[string]func() response{
		"public GET":       func() response { return visitor.refused(404, "not_found", "GET", public, nil) },
		"public HEAD":      func() response { return visitor.want(404, "HEAD", public, nil) },
		"public range":     func() response { return visitor.refused(404, "not_found", "GET", public, nil, "Range: bytes=0-3") },
		"public cached":    func() response { return visitor.refused(404, "not_found", "GET", public, nil, "If-None-Match: "+etag) },
		"owner on content": func() response { return owner.refused(404, "not_found", "GET", public, nil) },
		"signed GET":       func() response { return visitor.refused(404, "not_found", "GET", signed, nil) },
		"signed HEAD":      func() response { return visitor.want(404, "HEAD", signed, nil) },
		"preview":          func() response { return owner.refused(403, "object_quarantined", "GET", preview, nil) },
		"preview HEAD":     func() response { return owner.want(403, "HEAD", preview, nil) },
		"preview cached": func() response {
			return owner.refused(403, "object_quarantined", "GET", preview, nil, "If-None-Match: "+etag)
		},
		"copied preview": func() response { return visitor.refused(403, "preview_session_required", "GET", preview, nil) },
		"API GET":        func() response { return owner.refused(403, "object_quarantined", "GET", content, nil) },
		"API HEAD":       func() response { return owner.want(403, "HEAD", content, nil) },
		"API cached": func() response {
			return owner.refused(403, "object_quarantined", "GET", content, nil, "If-None-Match: "+etag)
		},
		"API key": func() response { return key403.refused(403, "object_quarantined", "GET", content, nil) },
		"presign": func() response {
			return owner.refused(403, "object_quarantined", "POST", owner.at("/presign"), object{"method": "GET", "key": key, "expires_in_seconds": 60})
		},
		"share page":      func() response { return visitor.refused(404, "not_found", "GET", share, nil) },
		"share HEAD":      func() response { return visitor.want(404, "HEAD", share, nil) },
		"share browser":   func() response { return visitor.want(404, "GET", share, nil, browser) },
		"share file":      func() response { return visitor.refused(404, "not_found", "GET", share+"/raw", nil) },
		"share file HEAD": func() response { return visitor.want(404, "HEAD", share+"/raw", nil) },
		"share range": func() response {
			return visitor.refused(404, "not_found", "GET", share+"/raw", nil, "Range: bytes=0-3")
		},
		"share cached": func() response {
			return visitor.refused(404, "not_found", "GET", share+"/raw", nil, "If-None-Match: "+etag)
		},
		"share download":   func() response { return visitor.refused(404, "not_found", "GET", share+"/download", nil) },
		"share oembed":     func() response { return visitor.refused(404, "not_found", "GET", share+"/oembed", nil) },
		"unlocked page":    func() response { return unlocked.refused(404, "not_found", "GET", locked, nil) },
		"unlocked file":    func() response { return unlocked.refused(404, "not_found", "GET", locked+"/raw", nil) },
		"owner on a share": func() response { return owner.refused(404, "not_found", "GET", share+"/raw", nil) },
		"new share": func() response {
			return owner.refused(403, "object_quarantined", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": key})
		},
		"replace":        func() response { return owner.refused(403, "object_quarantined", "PUT", content, "clean") },
		"signed replace": func() response { return visitor.refused(403, "object_quarantined", "PUT", signedPut, "clean") },
		"multipart replace": func() response {
			return owner.refused(403, "object_quarantined", "POST", upload+"/complete", object{"parts": []object{part}})
		},
		"relabel": func() response {
			return owner.refused(403, "object_quarantined", "PATCH", owner.at("/objects/metadata?key="+key), object{"content_type": "image/png"})
		},
		"delete": func() response {
			return owner.refused(403, "object_quarantined", "DELETE", owner.at("/objects?key="+key), nil)
		},
	} {
		r := attempt()
		if strings.Contains(string(r.body), listed[:9]) || r.Header.Get("ETag") != "" {
			t.Errorf("%s leaks the file: %v %s", name, r.Header, r.body)
		}
	}
	if r := owner.want(200, "POST", owner.at("/previews"), object{"keys": []string{key, "good.txt"}}); r.value("data.0.url") != nil || r.value("data.1.url") == nil {
		t.Errorf("previews = %s", r.body)
	}
	listing := owner.want(200, "GET", owner.at("/objects"), nil)
	if listing.str("data.0.moderation_state") != "quarantined" || listing.value("data.0.public_url") != nil || listing.value("data.1.public_url") == nil {
		t.Errorf("listing = %s", listing.body)
	}
	owner.want(204, "DELETE", upload, nil)
	in.sweep()
	if !in.stores(listed) || in.stores("clean") || in.stores("replacement") {
		t.Error("the quarantined bytes must stay, and refused uploads must go")
	}
	if found := admin.want(200, "GET", moderated+"/cases/"+admin.onlyCase(""), nil); found.str("category") != "known_hash" || found.str("status") != "open" ||
		found.str("file.state") != "quarantined" || found.str("content") != "in_bucket" || found.str("uploaded_by.actor.id") != owner.userID || strings.Contains(string(found.body), listed[:9]) {
		t.Errorf("case = %s", found.body)
	}
}

func second[A, B any](_ A, b B) B { return b }

func (in *instance) stores(content string) bool {
	in.t.Helper()
	found := false
	err := filepath.WalkDir(in.files, func(path string, entry os.DirEntry, err error) error {
		if err != nil || !entry.Type().IsRegular() {
			return err
		}
		raw, err := os.ReadFile(path)
		found = found || string(raw) == content
		return err
	})
	if err != nil {
		in.t.Fatal(err)
	}
	return found
}

func TestOnlySharingStartsAScan(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	in.firstAccount()
	owner := in.tenant("olive")
	visitor := in.visitor()
	owner.put("a.txt", harmless)
	owner.put("b.txt", harmless)
	in.scan()
	if owner.state("a.txt") != "unscanned" || clamd.Scans.Load() != 0 {
		t.Fatalf("a private file was scanned: %s", owner.state("a.txt"))
	}
	owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)

	link := owner.presign(nil).str("url")
	visitor.refused(503, "awaiting_scan", "GET", link, nil)
	in.scan()
	visitor.want(200, "GET", link, nil)
	if owner.state("a.txt") != "clean" || owner.state("b.txt") != "unscanned" || clamd.Scans.Load() != 1 {
		t.Errorf("states = %s, %s after %d scans", owner.state("a.txt"), owner.state("b.txt"), clamd.Scans.Load())
	}

	owner.publish()
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
	visitor.refused(503, "awaiting_scan", "GET", owner.publicURL("b.txt"), nil)
	owner.want(200, "PATCH", owner.at(""), object{"visibility": "private"})
	if owner.state("b.txt") != "unscanned" {
		t.Errorf("a file that is private again is still %s", owner.state("b.txt"))
	}
	owner.publish()
	in.scan()
	visitor.want(200, "GET", owner.publicURL("b.txt"), nil)
	if got := clamd.Scans.Load(); got != 2 {
		t.Errorf("%d scans, want 2", got)
	}
}

func TestScannerOutage(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	visitor := in.visitor()
	clamd.Down.Store(true)
	owner.put("a.txt", harmless)
	in.scan()
	if owner.state("a.txt") != "error" || !strings.Contains(in.logs.String(), "scans failed and will be retried") {
		t.Errorf("state = %s", owner.state("a.txt"))
	}
	if r := admin.want(200, "GET", moderated+"/summary", nil); r.value("failing_scans") != 1.0 || r.value("waiting_for_scan") != 0.0 || r.value("open_cases") != 0.0 {
		t.Errorf("summary = %s", r.body)
	}
	if r := admin.want(200, "GET", moderated+"/scanners", nil); r.str("data.0.status") != "unavailable" || r.str("data.1.status") != "not_configured" || r.str("data.2.status") != "enrollment_required" {
		t.Errorf("scanners = %s", r.body)
	}
	visitor.refused(503, "awaiting_scan", "GET", owner.publicURL("a.txt"), nil)
	for _, wait := range []struct{ state, due, header, sentence string }{
		{"pending", "0 seconds", "5", "Try again in 5 seconds."},
		{"pending", "-6 minutes", "5", "Try again in 5 seconds."},
		{"pending", "150 seconds", "180", "Try again in 3 minutes."},
		{"pending", "3 hours", "600", "Try again in 10 minutes."},
		{"error", "-50 seconds", "", "Try again in "},
		{"error", "-210 seconds", "240", "Try again in 4 minutes."},
	} {
		in.exec(`UPDATE objects SET moderation_state = '` + wait.state + `', scan_not_before = now() - interval '` + wait.due + `'`)
		page := visitor.want(503, "GET", owner.publicURL("a.txt"), nil, "Accept: text/html")
		page.mentions(wait.sentence)
		if got := page.Header.Get("Retry-After"); wait.header != "" && got != wait.header || got == "" {
			t.Errorf("%s since %s: Retry-After = %q", wait.state, wait.due, got)
		}
	}
	in.exec(`UPDATE objects SET scan_not_before = now() + interval '1 minute'`)
	owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	if in.count(`SELECT count(*) FROM objects WHERE scan_not_before > now() + interval '50 seconds'`) != 1 {
		t.Error("the failed scan is not retried later")
	}

	admin.setPolicy(object{"public_without_scan": "allow"})
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
	admin.setPolicy(object{"public_without_scan": "block"})
	visitor.refused(503, "awaiting_scan", "GET", owner.publicURL("a.txt"), nil)

	clamd.Down.Store(false)
	in.scan()
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
	if r := admin.want(200, "GET", moderated+"/scanners", nil); r.str("data.0.status") != "ready" {
		t.Errorf("scanners = %s", r.body)
	}
}

func TestReplacedFileKeepsItsOwnVerdict(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", harmless)
	clamd.During.Store(func() {
		clamd.During.Store(func() {})
		owner.put("a.txt", clamavtest.Marker)
		in.exec(`UPDATE objects SET scan_not_before = now() + interval '1 hour'`)
	})
	in.scan()
	if owner.state("a.txt") == "clean" {
		t.Fatal("the new file got the verdict of the old one")
	}
	in.scan()
	if got := owner.state("a.txt"); got != "quarantined" {
		t.Errorf("state = %s", got)
	}
}

func TestMultipartUploadsAreScannedByContent(t *testing.T) {
	t.Parallel()
	in := start(t, withHashList(t, listed))
	in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	upload := owner.begin("big.bin")
	part := owner.part(upload, 1, []byte(listed))
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{part}})
	in.scan()
	if got := owner.state("big.bin"); got != "quarantined" {
		t.Errorf("state = %s", got)
	}
}

func TestFlaggedFilesWaitForReview(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	visitor := in.visitor()
	admin.setPolicy(object{"malware_action": "flag"})
	owner.put("a.txt", clamavtest.Marker)
	preview := owner.preview("a.txt")
	owner.want(200, "GET", preview, nil)
	in.scan()
	owner.refused(404, "not_found", "GET", preview, nil)
	if r := owner.want(200, "POST", owner.at("/previews"), object{"keys": []string{"a.txt"}}); r.value("data.0.url") != nil {
		t.Errorf("previews = %s", r.body)
	}
	public := owner.publicURL("a.txt")
	visitor.refused(404, "not_found", "GET", public, nil)
	owner.refused(409, "object_under_review", "POST", owner.at("/presign"), object{"method": "GET", "key": "a.txt", "expires_in_seconds": 60})
	owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	direct := owner.s3(authz.S3Scopes, nil, nil)
	for _, query := range []string{"", "?tagging"} {
		direct.refusedS3(404, "NoSuchKey", presigned, "GET", "/files/a.txt"+query, "")
		direct.okS3("GET", "/files/a.txt"+query, "")
	}

	id := admin.onlyCase("?status=open&category=malware")
	if r := admin.want(200, "GET", moderated+"/cases/"+id, nil); r.str("findings.0.scanner") != "clamav" || r.str("findings.0.label") != "Parcel.Synthetic" {
		t.Errorf("case = %s", r.body)
	}
	admin.act(id, object{"action": "quarantine", "owner_notice": "This file is malware."})
	if r := owner.want(200, "GET", owner.at("/objects/metadata?key=a.txt"), nil); r.str("moderation_state") != "quarantined" || r.str("moderation_notice") != "This file is malware." {
		t.Errorf("object = %s", r.body)
	}
	owner.refused(403, "object_quarantined", "GET", owner.at("/objects/content?key=a.txt"), nil)
	if r := admin.act(id, object{"action": "dismiss"}); r.str("status") != "dismissed" || r.str("file.state") != "clean" {
		t.Errorf("case = %s", r.body)
	}
	visitor.want(200, "GET", public, nil)
	admin.refused(409, "case_settled", "POST", moderated+"/cases/"+id+"/actions", admin.decision(id, object{"action": "quarantine", "note": "again"}))
	history := owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?resource_type=object", nil).items("data", "action")
	for _, action := range []string{"object.flag", "object.quarantine", "object.release"} {
		if !slices.Contains(history, action) {
			t.Errorf("the owner does not see %s in %v", action, history)
		}
	}

	clamd.Reply.Store("INSTREAM size limit exceeded. ERROR")
	owner.put("large.bin", harmless)
	in.scan()
	if got := owner.state("large.bin"); got != "flagged" {
		t.Errorf("unscannable file = %s", got)
	}
	admin.onlyCase("?category=unscannable")
	admin.setPolicy(object{"oversize_action": "allow"})
	owner.put("larger.bin", harmless)
	in.scan()
	if got := owner.state("larger.bin"); got != "clean" {
		t.Errorf("unscannable file with oversize_action allow = %s", got)
	}
}

func TestEvidenceIsKeptUntilRetentionAndHoldEnd(t *testing.T) {
	t.Parallel()
	in := start(t, withHashList(t, listed))
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", listed)
	in.scan()
	id := admin.onlyCase("")
	stored := in.storedFiles()
	expire := func() { in.exec(`UPDATE moderation_cases SET retain_until = now() - interval '1 second'`) }

	admin.act(id, object{"action": "place_hold"})
	admin.refused(409, "case_on_hold", "POST", moderated+"/cases/"+id+"/actions", admin.decision(id, object{"action": "dismiss", "note": "x"}))
	if r := admin.act(id, object{"action": "remove", "owner_notice": "Removed."}); r.str("content") != "retained" || r.str("status") != "removed" || r.value("file.state") != nil {
		t.Errorf("case = %s", r.body)
	}
	owner.refused(404, "not_found", "GET", owner.at("/objects/content?key=a.txt"), nil)
	if r := owner.want(200, "GET", owner.at(""), nil); r.value("used_bytes") != 0.0 || r.value("object_count") != 0.0 {
		t.Errorf("bucket = %s", r.body)
	}
	in.sweep()
	expire()
	in.sweep()
	if got := in.storedFiles(); got != stored {
		t.Fatalf("%d files under legal hold, want %d", got, stored)
	}
	admin.act(id, object{"action": "release_hold"})
	admin.refused(409, "case_not_on_hold", "POST", moderated+"/cases/"+id+"/actions", admin.decision(id, object{"action": "release_hold", "note": "x"}))
	in.sweep()
	in.sweep()
	if got := in.storedFiles(); got != stored-1 {
		t.Errorf("%d files after retention, want %d", got, stored-1)
	}
	if r := admin.want(200, "GET", moderated+"/cases/"+id, nil); r.str("content") != "deleted" {
		t.Errorf("case = %s", r.body)
	}
	admin.refused(409, "object_gone", "POST", moderated+"/cases/"+id+"/actions", admin.decision(id, object{"action": "place_hold", "note": "too late"}))
}

func TestOwnerCannotDestroyReportedEvidence(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", "version one")
	in.visitor().want(202, "POST", "/abuse-reports", complaint(owner.publicURL("a.txt")))
	owner.put("a.txt", "version two")
	owner.want(204, "DELETE", owner.at("/objects?key=a.txt"), nil)
	in.sweep()
	if got := in.storedFiles(); got != 1 {
		t.Fatalf("%d stored files, want only the reported version", got)
	}
	id := admin.onlyCase("")
	if r := admin.want(200, "GET", moderated+"/cases/"+id, nil); r.str("content") != "retained" || r.str("file.checksum_sha256") != sum("version one") {
		t.Errorf("case = %s", r.body)
	}
	admin.act(id, object{"action": "dismiss"})
	in.sweep()
	in.sweep()
	if got := in.storedFiles(); got != 0 {
		t.Errorf("%d stored files after the case was dismissed", got)
	}
}

func TestAbuseReports(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", harmless)
	link := owner.publicURL("a.txt")
	visitor := in.visitor()
	real := visitor.want(202, "POST", "/abuse-reports", complaint(link+"?expires=1&signature=leaked-signature"), "User-Agent: reporter-browser")
	missing := visitor.want(202, "POST", "/abuse-reports", complaint(owner.publicURL("missing.txt")))
	var a, b map[string]any
	if json.Unmarshal(real.body, &a) != nil || json.Unmarshal(missing.body, &b) != nil || len(a) != 2 || len(b) != 2 {
		t.Errorf("answers differ: %s %s", real.body, missing.body)
	}
	visitor.want(200, "GET", link, nil)

	report := complaint(link)
	report["category"] = "child_safety"
	in.visitor().want(202, "POST", "/abuse-reports", report)
	cases := admin.want(200, "GET", moderated+"/cases", nil)
	if len(cases.items("data", "id")) != 2 {
		t.Fatalf("cases = %s", cases.body)
	}
	id := admin.onlyCase("?category=child_safety")
	if r := admin.want(200, "GET", moderated+"/cases/"+id, nil); r.value("report_count") != 2.0 || r.value("reports.0.reporter_email") != nil || r.str("organization.id") != owner.org {
		t.Errorf("case = %s", r.body)
	}
	if r := admin.want(200, "GET", moderated+"/cases?category=illegal", nil); r.str("data.0.content") != "not_found" || r.value("data.0.file") != nil {
		t.Errorf("case = %s", r.body)
	}
	if in.count(`SELECT count(*) FROM audit_events WHERE resource_type = 'moderation_case' AND (ip IS NOT NULL OR user_agent <> '')`) != 0 {
		t.Error("a report stored the address or browser of the reporter")
	}
	dump := in.count(`SELECT count(*) FROM moderation_cases c JOIN abuse_reports r ON r.case_id = c.id WHERE c::text || r::text LIKE '%leaked-signature%'`)
	if dump != 0 {
		t.Error("a report stored the signature of the link")
	}

	validator := func(change func(object)) object {
		body := complaint(link)
		change(body)
		return body
	}
	for name, body := range map[string]object{
		"other site":        validator(func(o object) { o["url"] = "https://example.com/c/" + owner.bucket + "/a.txt" }),
		"not a file":        validator(func(o object) { o["url"] = contentOrigin + "/c/nothing/a.txt" }),
		"escaping key":      validator(func(o object) { o["url"] = contentOrigin + "/c/" + owner.bucket + "/%2e%2e/a.txt" }),
		"not in good faith": validator(func(o object) { o["good_faith"] = false }),
		"unknown category":  validator(func(o object) { o["category"] = "boring" }),
		"bad email":         validator(func(o object) { o["contact"] = object{"email": "nobody"} }),
		"unsigned copyright": validator(func(o object) {
			o["category"], o["contact"] = "copyright", object{"name": "Ann", "email": "ann@example.test"}
		}),
		"anonymous copyright": validator(func(o object) {
			o["category"], o["copyright"] = "copyright", object{"work": "A song", "signature": "Ann", "authorized": true}
		}),
	} {
		if r := in.visitor().send("POST", "/abuse-reports", body); r.StatusCode != 422 {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	signed := complaint(link)
	signed["category"], signed["contact"] = "copyright", object{"name": "Ann", "email": "Ann@Example.test"}
	signed["copyright"] = object{"work": "A song", "signature": "Ann Author", "authorized": true}
	in.visitor().want(202, "POST", "/abuse-reports", signed)
	if r := admin.want(200, "GET", moderated+"/cases/"+id, nil); r.str("reports.0.reporter_email") != "ann@example.test" || r.str("category") != "child_safety" {
		t.Errorf("case = %s", r.body)
	}
	admin.act(id, object{"action": "dismiss"})
	in.sweep()
	if in.count(`SELECT count(*) FROM abuse_reports WHERE reporter_email IS NOT NULL`) != 1 {
		t.Error("contact details were deleted too early")
	}
	in.exec(`UPDATE moderation_cases SET resolved_at = now() - interval '400 days'`)
	in.sweep()
	if in.count(`SELECT count(*) FROM abuse_reports WHERE reporter_email IS NOT NULL OR reporter_name IS NOT NULL OR copyright_signature IS NOT NULL`) != 0 {
		t.Error("contact details outlive the retention time")
	}
}

func TestAbuseReportsAreRateLimited(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	visitor := in.visitor()
	for range 5 {
		visitor.want(202, "POST", "/abuse-reports", complaint(owner.publicURL("a.txt")))
	}
	if r := visitor.refused(429, "rate_limited", "POST", "/abuse-reports", complaint(owner.publicURL("a.txt"))); r.Header.Get("Retry-After") == "" {
		t.Errorf("headers = %v", r.Header)
	}
	in.visitor().want(202, "POST", "/abuse-reports", complaint(owner.publicURL("a.txt")))
	if got := in.count(`SELECT count(*) FROM abuse_reports`); got != 6 {
		t.Errorf("%d reports stored, want 6", got)
	}
}

func adminRoutes(in *instance) []httpapi.Route {
	routes := slices.DeleteFunc(in.app.API.Routes(), func(r httpapi.Route) bool { return !r.InstanceAdmin })
	if len(routes) < 18 {
		in.t.Fatalf("only %d instance routes found", len(routes))
	}
	return routes
}

func TestModerationDataStaysWithInstanceAdmins(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", clamavtest.Marker)
	in.scan()
	report := complaint(owner.publicURL("a.txt"))
	report["contact"] = object{"name": "Rita Reporter", "email": "rita@example.test"}
	report["description"] = "Very secret description"
	in.visitor().want(202, "POST", "/abuse-reports", report)
	id := admin.onlyCase("")
	admin.act(id, object{"action": "quarantine", "note": "internal reasoning"})
	adminOrg := tenant{client: admin, org: admin.want(201, "POST", "/orgs", object{"name": "Ops", "slug": "ops"}).str("id")}
	_, token := adminOrg.key([]string{"org:read"}, nil)

	before := in.count(`SELECT count(*) FROM audit_events`)
	for _, r := range adminRoutes(in) {
		target := strings.NewReplacer("{case_id}", id, "{organization_id}", owner.org, "{provider_id}", id, "{account_id}", id).Replace(r.Path)
		var body any
		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			body = object{"action": "dismiss", "note": "mine now"}
		}
		in.visitor().refused(401, "unauthenticated", r.Method, target, body)
		owner.refused(403, "instance_admin_required", r.Method, target, body)
		in.keyClient(token).refused(403, "session_required", r.Method, target, body)
	}
	if after := in.count(`SELECT count(*) FROM audit_events`); after != before {
		t.Errorf("refused requests wrote %d audit events", after-before)
	}
	seen := string(owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events", nil).body) +
		string(owner.want(200, "GET", owner.at("/objects/metadata?key=a.txt"), nil).body) +
		string(owner.want(200, "GET", owner.at("/objects"), nil).body)
	for _, private := range []string{"Parcel.Synthetic", "Rita", "rita@", "Very secret", "internal reasoning", "moderation_case", id, "admin"} {
		if strings.Contains(seen, private) {
			t.Errorf("the owner can see %q", private)
		}
	}
	if !strings.Contains(seen, "object.quarantine") {
		t.Error("the owner cannot see that the file is quarantined")
	}
}

func TestSuspension(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, other := in.furnished("olive"), in.tenant("bob")
	owner.publish()
	owner.want(200, "PATCH", "/me", object{"name": "Olive"})
	signed := owner.presign(object{"key": "secret.txt"}).str("url")
	signedPut := owner.presign(object{"key": "new.txt", "method": "PUT"}).str("url")
	share := owner.link("secret.txt", nil).url + "/raw"
	preview := owner.preview("secret.txt")
	owner.want(200, "GET", preview, nil)
	visitor := in.visitor()
	visitor.want(200, "GET", signed, nil)
	visitor.want(202, "POST", "/abuse-reports", complaint(owner.publicURL("secret.txt")))
	id := admin.onlyCase("")
	if r := admin.act(id, object{"action": "suspend_owner", "owner_notice": "Repeated abuse."}); r.value("organization.suspended") != true || r.str("status") != "open" {
		t.Errorf("case = %s", r.body)
	}
	admin.refused(409, "already_suspended", "POST", moderated+"/cases/"+id+"/actions", admin.decision(id, object{"action": "suspend_owner", "note": "x"}))

	visitor.refused(404, "not_found", "GET", owner.publicURL("secret.txt"), nil)
	visitor.refused(404, "not_found", "GET", signed, nil)
	visitor.refused(404, "not_found", "GET", share, nil)
	owner.refused(404, "not_found", "GET", preview, nil)
	visitor.refused(404, "not_found", "PUT", signedPut, "x")
	key := in.keyClient(owner.apiKey)
	for _, r := range tenantRoutes(in) {
		body := any(nil)
		if r.Method != "GET" {
			body = object{}
		}
		owner.refused(403, "organization_suspended", r.Method, owner.fill(r.Path), body)
		other.refused(404, "not_found", r.Method, owner.fill(r.Path), body)
		if !r.SessionOnly {
			key.refused(403, "organization_suspended", r.Method, owner.fill(r.Path), body)
		}
	}
	other.put("b.txt", "still works")
	for _, path := range []string{"/me", "/orgs"} {
		if r := owner.want(200, "GET", path, nil); !strings.Contains(string(r.body), `"suspended":true,"suspension_notice":"Repeated abuse."`) || strings.Contains(string(r.body), "checked") {
			t.Errorf("%s = %s", path, r.body)
		}
	}
	list := admin.want(200, "GET", moderated+"/suspensions", nil)
	if list.str("data.0.organization_id") != owner.org || list.str("data.0.case_id") != id || list.str("data.0.reason") != "checked" || list.str("data.0.notice") != "Repeated abuse." {
		t.Errorf("suspensions = %s", list.body)
	}
	suspension := admin.suspension(owner.org)
	admin.want(204, "DELETE", suspension, nil)
	admin.refused(404, "not_found", "DELETE", suspension, nil)
	visitor.want(200, "GET", signed, nil)
	visitor.want(200, "GET", share, nil)

	admin.act(id, object{"action": "suspend_owner", "disable_accounts": true})
	owner.refused(401, "unauthenticated", "GET", "/me", nil)
	if got := admin.want(200, "GET", moderated+"/suspensions", nil).items("data.0.disabled_accounts", ""); !slices.Equal(got, []string{owner.userID}) {
		t.Errorf("disabled accounts = %v", got)
	}
	admin.want(200, "GET", "/me", nil)
	admin.want(204, "DELETE", admin.suspension(owner.org), nil)
	owner.want(200, "GET", "/orgs/"+owner.org, nil)
}

func TestUploadPolicy(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	content := func(key string) string { return owner.at("/objects/content?key=" + key) }
	const page = "<!DOCTYPE html><html><body>hi</body></html>"
	admin.refused(409, "no_scanner_configured", "PATCH", moderated+"/policy", admin.policyChange(object{"scan_public": true}))
	for name, body := range map[string]object{
		"nothing": {}, "bad choice": {"malware_action": "ignore"}, "bad pattern": {"blocked_content_types": []string{"*/*"}},
		"no time": {"retention_days": 0}, "no size": {"max_object_bytes": 0},
	} {
		if r := admin.send("PATCH", moderated+"/policy", admin.policyChange(body)); r.StatusCode != 422 {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	admin.setPolicy(object{"blocked_content_types": []string{"text/html"}, "max_object_bytes": 100})
	owner.refused(415, "content_type_not_allowed", "PUT", content("a.html"), page)
	owner.refused(415, "content_type_not_allowed", "PUT", content("a.txt"), page, "Content-Type: text/plain")
	owner.refused(413, "object_too_large", "PUT", content("a.txt"), strings.Repeat("x", 101))
	owner.want(201, "PUT", content("a.txt"), "just text")
	owner.refused(415, "content_type_not_allowed", "PATCH", owner.at("/objects/metadata?key=a.txt"), object{"content_type": "text/html"})
	owner.refused(415, "content_type_not_allowed", "POST", owner.at("/multipart-uploads"), object{"key": "b.html"})
	upload := owner.begin("b.bin")
	part := owner.part(upload, 1, []byte(page))
	owner.refused(415, "content_type_not_allowed", "POST", upload+"/complete", object{"parts": []object{part}})
	link := owner.presign(object{"method": "PUT", "key": "c.txt"}).str("url")
	in.visitor().refused(415, "content_type_not_allowed", "PUT", link, page, "Content-Type: text/plain")

	admin.setPolicy(object{"blocked_content_types": []string{}, "allowed_content_types": []string{"image/*"}, "max_object_bytes": nil})
	owner.refused(415, "content_type_not_allowed", "PUT", content("d.txt"), "text")
	owner.want(201, "PUT", content("d.png"), "png")
	if got := in.count(`SELECT count(*) FROM objects`); got != 2 {
		t.Errorf("%d objects stored, want 2", got)
	}
	if r := admin.want(200, "GET", moderated+"/policy", nil); r.value("max_object_bytes") != nil || r.value("scan_public") != false {
		t.Errorf("policy = %s", r.body)
	}
	if got := in.count(`SELECT count(*) FROM audit_events WHERE action = 'moderation.policy_update' AND organization_id IS NULL AND actor_type = 'user'`); got != 2 {
		t.Errorf("%d policy changes in the audit log, want 2", got)
	}
}

func TestEICAREndToEnd(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamavtest.Address(t))
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("eicar.com", clamavtest.EICAR())
	owner.put("fine.txt", harmless)
	in.scan()
	visitor := in.visitor()
	visitor.refused(404, "not_found", "GET", owner.publicURL("eicar.com"), nil)
	owner.refused(403, "object_quarantined", "GET", owner.at("/objects/content?key=eicar.com"), nil)
	visitor.want(200, "GET", owner.publicURL("fine.txt"), nil)
	admin.onlyCase("?category=malware")
}
