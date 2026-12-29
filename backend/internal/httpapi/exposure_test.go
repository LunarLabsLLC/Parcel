package httpapi_test

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/moderation/scan/clamav/clamavtest"
)

const (
	byDefault  = "PARCEL_PUBLIC_EXPOSURE="
	attestable = "PARCEL_CLOUDFLARE_ATTESTATION=permitted"
)

func (c *client) policyChange(fields object) object {
	c.in.t.Helper()
	body := object{"expected_updated_at": c.want(200, "GET", moderated+"/policy", nil).value("updated_at")}
	maps.Copy(body, fields)
	return body
}

func (c *client) setPolicy(fields object) response {
	c.in.t.Helper()
	return c.want(200, "PATCH", moderated+"/policy", c.policyChange(fields))
}

func (c *client) exposed(publicLinks, signedLinks bool, reasons ...string) {
	c.in.t.Helper()
	told := c.in.visitor().want(200, "GET", "/auth/config", nil)
	if told.value("public_sharing.public_links") != publicLinks || told.value("public_sharing.signed_links") != signedLinks {
		c.in.t.Errorf("a visitor reads %s, want public %v, signed %v", told.body, publicLinks, signedLinks)
	}
	if body := strings.ToLower(string(told.body)); strings.Contains(body, "hash") || strings.Contains(body, "scan") || strings.Contains(body, "attest") {
		c.in.t.Errorf("a visitor learns the reason: %s", told.body)
	}
	r := c.want(200, "GET", moderated+"/policy", nil)
	if r.value("exposure.public_links") != publicLinks || r.value("exposure.signed_links") != signedLinks || !slices.Equal(r.items("exposure.reasons", "code"), reasons) {
		c.in.t.Errorf("exposure = %s, want public %v, signed %v because of %v", r.body, publicLinks, signedLinks, reasons)
	}
}

type links struct{ public, signed, signedPut, share string }

func (tn tenant) share(key string) links {
	tn.in.t.Helper()
	return links{
		public:    tn.publicURL(key),
		signed:    tn.presign(object{"key": key, "expires_in_seconds": 3600}).str("url"),
		signedPut: tn.presign(object{"key": "inbox.txt", "method": "PUT", "expires_in_seconds": 3600}).str("url"),
		share:     tn.link(key, nil).url,
	}
}

var s3Reads = []string{
	"ListBuckets", "HeadBucket", "GetBucketLocation", "GetBucketVersioning", "ListObjects", "ListObjectsV2", "ListMultipartUploads",
	"GetObject", "HeadObject", "GetObjectTagging", "CopyObject", "UploadPartCopy",
}

func TestClosedExposureRefusesEveryPublicPath(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	list := withHashList(t, listed)
	in := start(t, byDefault, attestable, "PARCEL_CLAMAV_ADDR="+clamd.Addr, list)
	admin := in.firstAccount()
	admin.setPolicy(object{"public_exposure": "allowed"})
	owner, closed, other := in.furnished("olive"), in.tenant("carl"), in.furnished("bob")
	owner.publish()
	owner.put("a.txt", harmless)
	closed.put("a.txt", harmless)
	in.scan()
	link, preview := owner.share("a.txt"), owner.preview("a.txt")
	direct, overS3 := owner.s3(authz.S3Scopes, nil, nil), s3Requests("files", owner.upload)
	visitor, key := in.visitor(), in.keyClient(owner.apiKey)
	previewed := func(situation string) {
		t.Helper()
		visitor.refused(403, "preview_session_required", "GET", preview, nil)
		for _, url := range []string{preview, owner.preview("a.txt")} {
			if r := owner.want(200, "GET", url, nil); string(r.body) != harmless {
				t.Errorf("%s: the owner previews %q", situation, r.body)
			}
		}
	}
	project := "/orgs/" + owner.org + "/projects/" + owner.project
	created := 0

	served := func(situation string) {
		t.Helper()
		in.scan()
		for name, url := range map[string]string{"public": link.public, "signed": link.signed, "share": link.share + "/raw", "share download": link.share + "/download"} {
			if r := visitor.send("GET", url, nil); r.StatusCode != 200 || string(r.body) != harmless {
				t.Errorf("%s: %s link = %d %s", situation, name, r.StatusCode, r.body)
			}
		}
		if page := visitor.want(200, "GET", link.share, nil, browser); !strings.Contains(string(page.body), harmless) {
			t.Errorf("%s: share page = %s", situation, page.body)
		}
		visitor.want(200, "GET", link.share+"/oembed", nil)
		if r := direct.sign(presigned, "GET", "/files/a.txt", ""); string(r.body) != harmless || r.Header.Get("Cache-Control") != "private, no-store" {
			t.Errorf("%s: presigned S3 GET = %d %s", situation, r.StatusCode, r.body)
		}
		for _, name := range s3Reads {
			if r := direct.sign(presigned, overS3[name].method, overS3[name].path, "", overS3[name].headers...); r.StatusCode != 200 {
				t.Errorf("%s: presigned %s = %d %s", situation, name, r.StatusCode, r.body)
			}
		}
		previewed(situation)
	}
	refused := func(situation string) {
		t.Helper()
		t.Log(situation)
		const code = "public_exposure_blocked"
		etag := "If-None-Match: " + md5Tag(harmless)
		answers := map[string]bool{}
		for _, r := range []response{
			visitor.refused(403, code, "GET", link.public, nil),
			visitor.refused(403, code, "GET", link.public, nil, "Range: bytes=0-3"),
			visitor.refused(403, code, "GET", link.public, nil, etag),
			owner.refused(403, code, "GET", link.public, nil),
			visitor.refused(403, code, "GET", owner.publicURL("missing.txt"), nil),
			visitor.refused(403, code, "GET", closed.publicURL("a.txt"), nil),
			visitor.refused(403, code, "GET", contentOrigin+"/c/00000000-0000-4000-8000-000000000000/a.txt", nil),
			visitor.refused(403, code, "GET", link.signed, nil),
			visitor.refused(403, code, "GET", link.signed+"0", nil),
			owner.refused(403, code, "GET", link.signed, nil),
			visitor.refused(403, code, "GET", link.share, nil),
			visitor.refused(403, code, "GET", link.share+"/raw", nil),
			visitor.refused(403, code, "GET", link.share+"/raw", nil, "Range: bytes=0-3"),
			visitor.refused(403, code, "GET", link.share+"/download", nil),
			visitor.refused(403, code, "GET", link.share+"/oembed", nil),
			visitor.refused(403, code, "POST", link.share, nil),
			visitor.refused(403, code, "GET", contentOrigin+"/s/aaaaaaaaaaaaaaaa", nil),
			owner.refused(403, code, "GET", link.share, nil),
		} {
			if r.Header.Get("ETag") != "" || r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("Cloudflare-CDN-Cache-Control") != "" {
				t.Errorf("%s: headers = %v", situation, r.Header)
			}
			answers[r.str("detail")] = true
		}
		if len(answers) != 1 {
			t.Errorf("%s: answers differ: %v", situation, answers)
		}
		for _, url := range []string{link.public, link.signed, link.share, link.share + "/raw"} {
			visitor.want(403, "HEAD", url, nil)
			if page := visitor.want(403, "GET", url, nil, "Accept: text/html"); !strings.Contains(string(page.body), "Public sharing is turned off on this server.") {
				t.Errorf("%s: page = %s", situation, page.body)
			}
		}
		for _, name := range s3Reads {
			if r := direct.refusedS3(403, "AccessDenied", presigned, overS3[name].method, overS3[name].path, "", overS3[name].headers...); r.Header.Get("ETag") != "" {
				t.Errorf("%s: presigned %s headers = %v", situation, name, r.Header)
			}
		}
		for _, name := range []string{"PutObject", "ListParts"} {
			if r := direct.sign(presigned, overS3[name].method, overS3[name].path, overS3[name].body); r.StatusCode != 200 {
				t.Errorf("%s: presigned %s = %d %s", situation, name, r.StatusCode, r.body)
			}
		}
		if r := direct.sign(presigned, "DELETE", "/files/missing.txt", ""); r.StatusCode != 204 {
			t.Errorf("%s: presigned DeleteObject = %d %s", situation, r.StatusCode, r.body)
		}
		if got := direct.okS3("GET", "/files/a.txt", ""); string(got.body) != harmless {
			t.Errorf("%s: a member reads %q over S3", situation, got.body)
		}
		if got := direct.okS3("GET", "/files?list-type=2", ""); !strings.Contains(string(got.body), "<Key>a.txt</Key>") {
			t.Errorf("%s: a member lists %s over S3", situation, got.body)
		}
		for _, who := range []*client{owner.client, key} {
			for _, r := range []response{
				who.refused(403, code, "POST", project+"/buckets", object{"name": "planted", "visibility": "public"}),
				who.refused(403, code, "PATCH", closedBucket(owner), object{"visibility": "public"}),
				who.refused(403, code, "POST", owner.at("/presign"), object{"method": "GET", "key": "a.txt", "expires_in_seconds": 60}),
				who.refused(403, code, "POST", owner.at("/presign"), object{"method": "GET", "key": "missing.txt", "expires_in_seconds": 60}),
				who.refused(403, code, "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"}),
				who.refused(403, code, "POST", owner.at("/shares"), "planted upload"),
			} {
				if body := strings.ToLower(string(r.body)); strings.Contains(body, "hash") || strings.Contains(body, "scan") {
					t.Errorf("%s: a member learns the reason: %s", situation, r.body)
				}
			}
			if got := who.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil); string(got.body) != harmless {
				t.Errorf("%s: a member reads %q", situation, got.body)
			}
			if r := who.want(200, "GET", owner.at(""), nil); r.str("visibility") != "public" || r.value("public_base_url") != nil {
				t.Errorf("%s: bucket = %s", situation, r.body)
			}
			if r := who.want(200, "GET", project+"/buckets", nil); r.value("data.0.public_base_url") != nil || r.value("data.1.public_base_url") != nil {
				t.Errorf("%s: buckets = %s", situation, r.body)
			}
			if r := who.want(200, "GET", owner.at("/objects/metadata?key=a.txt"), nil); r.value("public_url") != nil {
				t.Errorf("%s: object = %s", situation, r.body)
			}
			if r := who.want(200, "PATCH", owner.at(""), owner.seen(owner.at(""), object{"visibility": "public", "quota_bytes": 1 << 20})); r.value("public_base_url") != nil {
				t.Errorf("%s: changed bucket = %s", situation, r.body)
			}
		}
		previewed(situation)
		key.refused(403, "session_required", "POST", owner.at("/previews"), object{"keys": []string{"a.txt"}})
		if r := visitor.send("PUT", link.signedPut, "upload"); r.StatusCode != 200 && r.StatusCode != 201 {
			t.Errorf("%s: signed upload = %d %s", situation, r.StatusCode, r.body)
		}
		owner.presign(object{"method": "PUT", "key": "b.txt"})
		created++
		owner.want(201, "POST", project+"/buckets", object{"name": "private-" + strings.Repeat("x", created)})
		for _, r := range tenantRoutes(in) {
			body := attack(other, r)
			if r.Method == "GET" {
				body = nil
			}
			other.refused(404, "not_found", r.Method, owner.fill(r.Path), body)
		}
	}
	owner.want(201, "POST", project+"/buckets", object{"name": "drafts", "visibility": "private"})
	served("allowed")

	admin.setPolicy(object{"public_exposure": "disabled", "hash_scan_attestation": object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}})
	admin.exposed(false, false, "disabled_by_policy")
	refused("disabled")

	admin.setPolicy(object{"public_exposure": "requires_hash_scanner", "hash_scan_attestation": nil})
	admin.exposed(true, true, "hash_scanner_ready")
	served("hash scanner ready")

	path := strings.TrimPrefix(list, "PARCEL_HASH_LIST_FILE=")
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	admin.exposed(false, false, "hash_scanner_unavailable")
	refused("broken hash list")
	if err := os.WriteFile(path, good, 0o600); err != nil {
		t.Fatal(err)
	}
	served("repaired hash list")

	admin.setPolicy(object{"scan_public": false})
	admin.exposed(false, false, "public_scans_off")
	refused("scans turned off")
	admin.setPolicy(object{"scan_public": true})
	served("scans turned on")

	in.boot("PARCEL_HASH_LIST_FILE=")
	admin.exposed(false, false, "hash_scanner_missing")
	if r := admin.want(200, "GET", moderated+"/scanners", nil); r.str("data.0.status") != "ready" {
		t.Errorf("ClamAV must work here: %s", r.body)
	}
	refused("ClamAV alone")
	admin.setPolicy(object{"public_exposure": "allowed"})
	admin.exposed(true, true, "allowed_by_policy")
	served("allowed again")
	if in.stores("planted upload") {
		t.Error("an upload that could not be shared was stored")
	}
}

func closedBucket(tn tenant) string {
	return "/orgs/" + tn.org + "/projects/" + tn.project + "/buckets/drafts"
}

func TestFreshInstanceSharesNothing(t *testing.T) {
	t.Parallel()
	in := start(t, byDefault)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	owner.refused(403, "public_exposure_blocked", "PATCH", owner.at(""), object{"visibility": "public"})
	owner.refused(403, "public_exposure_blocked", "POST", owner.at("/presign"), object{"method": "GET", "key": "a.txt", "expires_in_seconds": 60})
	owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(200, "GET", owner.preview("a.txt"), nil)
	if r := admin.want(200, "GET", moderated+"/policy", nil); r.str("public_exposure") != "requires_hash_scanner" || r.value("public_exposure_limit") != nil {
		t.Errorf("policy = %s", r.body)
	}
	admin.exposed(false, false, "hash_scanner_missing")
}

func TestHashScannerSharesOnlyCheckedFiles(t *testing.T) {
	t.Parallel()
	clamd := clamavtest.Start(t)
	in := start(t, "PARCEL_CLAMAV_ADDR="+clamd.Addr)
	admin := in.firstAccount()
	owner, private := in.tenant("olive"), in.tenant("bob")
	owner.publish()
	owner.put("old.txt", harmless)
	owner.put("known.txt", listed)
	owner.want(200, "PATCH", owner.at("/objects/metadata?key=old.txt"), object{"cache_control": "public, max-age=31536000"})
	private.put("a.txt", harmless)
	private.put("untouched.txt", harmless)
	link := private.share("a.txt")
	in.scan()
	visitor := in.visitor()
	for _, url := range []string{owner.publicURL("old.txt"), owner.publicURL("known.txt"), link.signed, link.share + "/raw"} {
		visitor.want(200, "GET", url, nil)
	}
	in.report(link.public, "other")

	in.boot(withHashList(t, listed), "PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner")
	if got := owner.state("old.txt"); got != "pending" {
		t.Errorf("a public file without a hash check is %s after the start", got)
	}
	admin.setPolicy(object{"public_without_scan": "allow"})
	reach := func() string {
		return admin.want(200, "GET", moderated+"/cases/"+admin.onlyCase("?category=other"), nil).str("reach.signed_links")
	}
	for _, url := range []string{owner.publicURL("old.txt"), owner.publicURL("known.txt")} {
		visitor.refused(503, "awaiting_scan", "GET", url, nil)
	}
	if got := reach(); got != "awaiting_scan" {
		t.Errorf("reach before the check = %s", got)
	}
	visitor.refused(503, "awaiting_scan", "GET", link.signed, nil)
	for _, path := range []string{"", "/raw", "/download", "/oembed"} {
		if r := visitor.refused(503, "awaiting_scan", "GET", link.share+path, nil); r.Header.Get("Retry-After") == "" {
			t.Errorf("share%s has no Retry-After", path)
		}
	}
	for _, key := range []string{"a.txt", "untouched.txt"} {
		private.want(200, "GET", private.preview(key), nil)
	}
	in.scan()
	served := visitor.want(200, "GET", owner.publicURL("old.txt"), nil)
	if served.Header.Get("Cache-Control") != "public, no-cache" || served.Header.Get("Cloudflare-CDN-Cache-Control") != "public, no-cache" {
		t.Errorf("caches can keep a file that may be withdrawn: %v", served.Header)
	}
	visitor.refused(404, "not_found", "GET", owner.publicURL("known.txt"), nil)
	visitor.want(200, "GET", link.signed, nil)
	if got := reach(); got != "open" {
		t.Errorf("reach after the check = %s", got)
	}
	if got := private.state("untouched.txt"); got != "unscanned" {
		t.Errorf("a private file nobody shared is %s", got)
	}

	private.put("a.txt", listed)
	in.report(link.public, "phishing")
	replaced := admin.onlyCase("?category=phishing")
	admin.act(replaced, object{"action": "quarantine"})
	admin.act(replaced, object{"action": "dismiss"})
	if got := private.state("a.txt"); got != "clean" {
		t.Errorf("a dismissed file is %s", got)
	}
	visitor.refused(503, "awaiting_scan", "GET", link.signed, nil)
	in.scan()
	visitor.refused(404, "not_found", "GET", link.signed, nil)

	admin.act(admin.onlyCase("?category=known_hash&organization_id="+owner.org), object{"action": "dismiss"})
	visitor.want(200, "GET", owner.publicURL("known.txt"), nil)
	owner.put("old.txt", "a new version")
	visitor.refused(503, "awaiting_scan", "GET", owner.publicURL("old.txt"), nil)
	clamd.Down.Store(true)
	in.scan()
	visitor.refused(503, "awaiting_scan", "GET", owner.publicURL("old.txt"), nil)
}

func TestAttestationOpensPublicBucketsOnly(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner", attestable)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	visitor := in.visitor()
	statement := "The tool is on for files.example.com, and abuse@example.com reads the mails."
	attestation := object{"service": "cloudflare_csam", "statement": statement}
	for name, wrong := range map[string]object{
		"other service": {"service": "homemade", "statement": statement}, "no statement": {"service": "cloudflare_csam", "statement": "   ok   "},
	} {
		if r := admin.send("PATCH", moderated+"/policy", admin.policyChange(object{"hash_scan_attestation": wrong})); r.StatusCode != 422 {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	owner.refused(403, "instance_admin_required", "PATCH", moderated+"/policy", object{"hash_scan_attestation": attestation})
	owner.refused(403, "public_exposure_blocked", "PATCH", owner.at(""), object{"visibility": "public"})

	r := admin.setPolicy(object{"hash_scan_attestation": attestation})
	if r.str("hash_scan_attestation.attested_by.id") != admin.userID || r.str("hash_scan_attestation.statement") != statement {
		t.Errorf("policy = %s", r.body)
	}
	admin.exposed(true, false, "hash_scanner_missing", "attested")
	owner.publish()
	if got := owner.want(200, "GET", owner.at("/objects/metadata?key=a.txt"), nil); got.str("public_url") != owner.publicURL("a.txt") {
		t.Errorf("object = %s", got.body)
	}
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)
	owner.refused(403, "public_exposure_blocked", "POST", owner.at("/presign"), object{"method": "GET", "key": "a.txt", "expires_in_seconds": 60})
	visitor.refused(403, "public_exposure_blocked", "GET", owner.publicURL("a.txt")+"?signature=x", nil)
	owner.refused(403, "public_exposure_blocked", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
	visitor.refused(403, "public_exposure_blocked", "GET", contentOrigin+"/s/aaaaaaaaaaaaaaaa", nil)

	admin.setPolicy(object{"hash_scan_attestation": nil})
	admin.setPolicy(object{"hash_scan_attestation": nil})
	admin.exposed(false, false, "hash_scanner_missing")
	visitor.refused(403, "public_exposure_blocked", "GET", owner.publicURL("a.txt"), nil)
	for _, action := range []string{"moderation.hash_scan_attest", "moderation.hash_scan_withdraw"} {
		if got := in.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND actor_id = $2::uuid AND organization_id IS NULL
			AND ip IS NOT NULL AND metadata->'attestation'->>'statement' = $3 AND metadata->'attestation'->>'service' = 'cloudflare_csam'`,
			action, admin.userID, statement); got != 1 {
			t.Errorf("%d events for %s, want 1", got, action)
		}
	}
	if body := string(owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events", nil).body); strings.Contains(body, "hash_scan") || strings.Contains(body, statement) {
		t.Errorf("a tenant sees the attestation: %s", body)
	}
}

func TestForbiddenAttestationOpensNothing(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner")
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	visitor := in.visitor()
	attest := object{"hash_scan_attestation": object{"service": "cloudflare_csam", "statement": "Turned on for this zone."}}
	says := func(permitted bool, reason string, kept bool) {
		t.Helper()
		r := admin.want(200, "GET", moderated+"/policy", nil)
		if r.value("attestation_permitted") != permitted || r.str("attestation_reason.code") != reason || (r.value("hash_scan_attestation") != nil) != kept {
			t.Errorf("policy = %s", r.body)
		}
	}
	refused := func() {
		t.Helper()
		both := object{"retention_days": 30, "hash_scan_attestation": attest["hash_scan_attestation"]}
		admin.refused(409, "attestation_forbidden", "PATCH", moderated+"/policy", admin.policyChange(attest))
		admin.refused(409, "attestation_forbidden", "PATCH", moderated+"/policy", admin.policyChange(both))
		if r := admin.want(200, "GET", moderated+"/policy", nil); r.value("retention_days") != 365.0 {
			t.Errorf("a refused request changed the policy: %s", r.body)
		}
		owner.want(200, "PATCH", owner.at(""), object{"visibility": "private"})
		owner.refused(403, "public_exposure_blocked", "PATCH", owner.at(""), object{"visibility": "public"})
		visitor.refused(403, "public_exposure_blocked", "GET", owner.publicURL("a.txt"), nil)
	}
	events := func(action, actor string) int {
		return in.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND actor_type = $2`, action, actor)
	}

	says(false, "forbidden_by_configuration", false)
	refused()
	admin.exposed(false, false, "hash_scanner_missing")
	if events("moderation.hash_scan_attest", "user") != 0 {
		t.Error("a refused attestation is in the audit log")
	}

	in.boot(attestable)
	says(true, "permitted_by_configuration", false)
	admin.setPolicy(attest)
	owner.publish()
	admin.exposed(true, false, "hash_scanner_missing", "attested")
	visitor.want(200, "GET", owner.publicURL("a.txt"), nil)

	before := events("moderation.policy_update", "system")
	in.boot("PARCEL_CLOUDFLARE_ATTESTATION=")
	if got := events("moderation.policy_update", "system") - before; got != 1 {
		t.Errorf("%d audit events for the changed variable, want 1", got)
	}
	says(false, "forbidden_by_configuration", true)
	admin.exposed(false, false, "hash_scanner_missing")
	visitor.refused(403, "public_exposure_blocked", "GET", owner.publicURL("a.txt"), nil)
	admin.refused(409, "attestation_forbidden", "PATCH", moderated+"/policy", admin.policyChange(attest))

	admin.setPolicy(object{"hash_scan_attestation": nil})
	says(false, "forbidden_by_configuration", false)
	refused()
	if events("moderation.hash_scan_withdraw", "user") != 1 {
		t.Error("the withdrawal is not in the audit log")
	}
}

func TestSummaryCountsWhatWouldClose(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	expect := func(situation string, buckets, organizations float64) {
		t.Helper()
		if r := admin.want(200, "GET", moderated+"/summary", nil); r.value("public_buckets") != buckets || r.value("public_bucket_organizations") != organizations {
			t.Errorf("%s: summary = %s, want %v buckets of %v organizations", situation, r.body, buckets, organizations)
		}
	}
	expect("empty instance", 0, 0)
	olive, bob := in.tenant("olive"), in.tenant("bob")
	in.tenant("carl")
	expect("private buckets", 0, 0)
	olive.publish()
	olive.want(201, "POST", "/orgs/"+olive.org+"/projects/"+olive.project+"/buckets", object{"name": "site", "visibility": "public"})
	bob.publish()
	bob.put("a.txt", harmless)
	expect("three public buckets", 3, 2)
	admin.setPolicy(object{"public_exposure": "disabled"})
	expect("sharing closed", 3, 2)
	in.report(bob.publicURL("a.txt"), "other")
	admin.act(admin.onlyCase(""), object{"action": "suspend_owner"})
	expect("one owner suspended", 2, 1)
	olive.refused(403, "instance_admin_required", "GET", moderated+"/summary", nil)
	for _, path := range []string{"/auth/config", "/me"} {
		if r := olive.want(200, "GET", path, nil); strings.Contains(string(r.body), "public_bucket") {
			t.Errorf("%s tells a tenant about others: %s", path, r.body)
		}
	}
}

func TestConfigurationLimitsThePolicy(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner")
	admin := in.firstAccount()
	changes := func(actor string) int {
		return in.count(`SELECT count(*) FROM audit_events WHERE action = 'moderation.policy_update' AND actor_type = $1
			AND metadata->'before'->'exposure' IS NOT NULL AND metadata->'after'->>'public_exposure' IS NOT NULL`, actor)
	}
	expect := func(value string, limit any) {
		t.Helper()
		if r := admin.want(200, "GET", moderated+"/policy", nil); r.str("public_exposure") != value || r.value("public_exposure_limit") != limit {
			t.Errorf("policy = %s, want %s with limit %v", r.body, value, limit)
		}
	}
	admin.refused(409, "public_exposure_locked", "PATCH", moderated+"/policy", admin.policyChange(object{"public_exposure": "allowed"}))
	admin.refused(422, "validation_failed", "PATCH", moderated+"/policy", admin.policyChange(object{"public_exposure": "open"}))
	expect("requires_hash_scanner", "requires_hash_scanner")
	admin.setPolicy(object{"public_exposure": "disabled"})
	if changes("system") != 1 || changes("user") != 1 {
		t.Errorf("%d system and %d user changes, want 1 and 1", changes("system"), changes("user"))
	}

	in.boot()
	expect("disabled", "requires_hash_scanner")
	in.boot("PARCEL_PUBLIC_EXPOSURE=allowed")
	expect("disabled", "allowed")
	admin.setPolicy(object{"public_exposure": "allowed"})
	expect("allowed", "allowed")
	in.boot("PARCEL_PUBLIC_EXPOSURE=disabled")
	expect("disabled", "disabled")
	admin.refused(409, "public_exposure_locked", "PATCH", moderated+"/policy", admin.policyChange(object{"public_exposure": "requires_hash_scanner"}))
	in.boot(byDefault)
	expect("allowed", nil)
	if changes("system") != 4 {
		t.Errorf("%d configuration changes in the audit log, want 4", changes("system"))
	}
}
