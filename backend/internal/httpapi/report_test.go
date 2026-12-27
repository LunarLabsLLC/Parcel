package httpapi_test

import (
	"crypto/sha256"
	"encoding/base64"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const formType = "Content-Type: application/x-www-form-urlencoded"

func (c *client) submit(form url.Values, headers ...string) response {
	c.in.t.Helper()
	return c.send("POST", appOrigin+"/report", form.Encode(), append([]string{formType, "Origin: " + appOrigin}, headers...)...)
}

func reportForm(link string, more ...string) url.Values {
	form := url.Values{"url": {link}, "category": {"illegal"}, "description": {"This file breaks\r\nthe rules."}, "good_faith": {"true"}}
	for i := 0; i < len(more); i += 2 {
		form.Set(more[i], more[i+1])
	}
	return form
}

func (r response) mentions(texts ...string) {
	r.t.Helper()
	for _, text := range texts {
		if !strings.Contains(string(r.body), text) {
			r.t.Errorf("status %d page does not say %q", r.StatusCode, text)
		}
	}
}

func TestReportPageRunsOnlyItsOwnCode(t *testing.T) {
	t.Parallel()
	in := start(t)
	r := in.visitor().want(200, "GET", appOrigin+"/report", nil)
	r.mentions("<title>Report a file · parcel.test</title>", "deleted 365 days after the decision", `name="copyright_signature"`)
	if r.Header.Get("Content-Type") != "text/html; charset=utf-8" || r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("Referrer-Policy") != "same-origin" || len(r.Cookies()) != 0 {
		t.Errorf("headers = %v", r.Header)
	}
	policy := r.Header.Get("Content-Security-Policy")
	for _, name := range []string{"script", "style"} {
		inline := regexp.MustCompile(`(?s)<`+name+`>(.*?)</`+name+`>`).FindAllSubmatch(r.body, -1)
		if len(inline) != 1 {
			t.Fatalf("%d %s elements", len(inline), name)
		}
		digest := sha256.Sum256(inline[0][1])
		if want := name + "-src 'sha256-" + base64.StdEncoding.EncodeToString(digest[:]) + "'"; !strings.Contains(policy, want) {
			t.Errorf("policy %q does not allow %s", policy, want)
		}
	}
	if strings.Contains(policy, "unsafe") || strings.Contains(policy, "data:") || !strings.Contains(policy, "default-src 'none'") || !strings.Contains(policy, "frame-ancestors 'none'") {
		t.Errorf("policy = %q", policy)
	}
	for _, category := range loadSpec(t).doc.Components.Schemas["AbuseReportRequest"].Value.Properties["category"].Value.Enum {
		r.mentions(`<option value="` + category.(string) + `">`)
	}
	in.visitor().refused(404, "not_found", "GET", contentOrigin+"/report", nil)
	assets := regexp.MustCompile(`/report/[0-9a-f]{16}/[A-Za-z.-]+[a-z0-9]`).FindAllString(string(r.body), -1)
	slices.Sort(assets)
	if assets = slices.Compact(assets); len(assets) != 4 {
		t.Fatalf("assets = %v", assets)
	}
	for _, path := range assets {
		kind := "font/woff2"
		if strings.Contains(path, "favicon") {
			kind = "image/"
		}
		for _, origin := range []string{appOrigin, contentOrigin} {
			got := in.visitor().want(200, "GET", origin+path, nil)
			if !strings.HasPrefix(got.Header.Get("Content-Type"), kind) || got.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" || got.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("%s%s has headers %v", origin, path, got.Header)
			}
		}
	}
	for _, path := range []string{"/", "/index.html", "/login", "/healthy", "/api/v1/auth/config", "/report/", assets[0] + "x"} {
		in.visitor().refused(404, "not_found", "GET", contentOrigin+path, nil)
	}
	in.visitor().refused(404, "not_found", "POST", contentOrigin+assets[0], nil)
	for _, path := range []string{"/report/0000000000000000/favicon.svg", assets[0] + "x", regexp.MustCompile(`[^/]+$`).ReplaceAllString(assets[0], "..%2Fpublicpage.go")} {
		if got := in.visitor().refused(404, "not_found", "GET", appOrigin+path, nil); got.Header.Get("Cache-Control") != "no-store" {
			t.Errorf("%s has headers %v", path, got.Header)
		}
	}
	if r := in.visitor().refused(405, "method_not_allowed", "DELETE", appOrigin+"/report", nil); r.Header.Get("Allow") != "GET, HEAD, POST" {
		t.Errorf("Allow = %q", r.Header.Get("Allow"))
	}
	in.firstAccount().refused(422, "validation_failed", "POST", "/orgs", object{"name": "Report", "slug": "report"})
}

func TestReportFormWithoutJavaScript(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	link := owner.publicURL("a.txt")
	receipt := in.visitor().submit(reportForm(link+"?signature=leaked", "copyright_work", "left over from another reason"))
	if receipt.StatusCode != 202 {
		t.Fatalf("report = %d %s", receipt.StatusCode, receipt.body)
	}
	receipt.mentions("Report received", "<title>Report received · parcel.test</title>")
	detail := admin.want(200, "GET", moderated+"/cases/"+admin.onlyCase(""), nil)
	receipt.mentions(detail.str("reports.0.id"))
	if detail.str("reports.0.description") != "This file breaks\nthe rules." || detail.value("reports.0.reporter_name") != nil || detail.value("reports.0.copyright_work") != nil {
		t.Errorf("stored report = %s", detail.body)
	}

	copyright := reportForm(link, "category", "copyright", "reporter_name", "Ann", "reporter_email", "Ann@Example.test",
		"copyright_work", "A song", "copyright_authorized", "true", "copyright_signature", "Ann Author")
	if r := in.visitor().submit(copyright); r.StatusCode != 202 {
		t.Errorf("copyright report = %d %s", r.StatusCode, r.body)
	}
	if got := admin.want(200, "GET", moderated+"/cases/"+admin.onlyCase(""), nil); got.str("reports.0.copyright_signature") != "Ann Author" {
		t.Errorf("copyright report = %s", got.body)
	}
	missing := in.visitor().submit(reportForm(owner.publicURL("missing.txt")))
	reference := regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f-]{27}`)
	received := regexp.MustCompile(`<dd>[^<]*UTC</dd>`)
	same := func(r response) string {
		return received.ReplaceAllString(reference.ReplaceAllString(string(r.body), ""), "")
	}
	if missing.StatusCode != 202 || same(missing) != same(receipt) {
		t.Error("the page tells whether the reported file exists")
	}
}

func TestReportFormKeepsWhatWasTyped(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	visitor := in.visitor()
	hostile := `"><script>alert(1)</script>`
	r := visitor.submit(url.Values{"url": {hostile}, "category": {"copyright"}, "description": {"</textarea>" + hostile + strings.Repeat("x", 5000)}, "reporter_email": {"nobody\x00"}})
	if r.StatusCode != 422 {
		t.Fatalf("status = %d", r.StatusCode)
	}
	if strings.Contains(string(r.body), "<script>alert") || strings.Contains(string(r.body), "must ") {
		t.Errorf("page = %s", r.body)
	}
	r.mentions("&lt;/textarea&gt;", `value="copyright" selected`, `value="nobody"`,
		"Enter the whole address of a file on content.test.", "Shorten this to 5,000 characters.", "Enter your name. A copyright report needs it.",
		"Enter an email address such as name@example.org.", "Name the work that was copied.", "Tick this box to send a copyright report.",
		"Type your full name as your signature.", `<a href="#good_faith">I believe in good faith that this report is accurate and complete: Tick this box to send the report.</a>`)

	for range 7 {
		if got := visitor.submit(url.Values{}); got.StatusCode != 422 {
			t.Fatalf("an empty form = %d", got.StatusCode)
		}
	}
	link := in.tenant("olive").publicURL("a.txt")
	for range 5 {
		if got := visitor.submit(reportForm(link)); got.StatusCode != 202 {
			t.Fatalf("report = %d", got.StatusCode)
		}
	}
	limited := visitor.submit(reportForm(link, "description", "One report too many."))
	if limited.StatusCode != 429 || limited.Header.Get("Retry-After") == "" {
		t.Errorf("sixth report = %d %v", limited.StatusCode, limited.Header)
	}
	limited.mentions("Too many reports from your network.", "in 2 minutes", "One report too many.", link)
	visitor.refused(429, "rate_limited", "POST", "/abuse-reports", complaint(link))

	in.exec(`ALTER TABLE abuse_reports RENAME TO gone`)
	broken := in.visitor().submit(reportForm(link))
	if broken.StatusCode != 500 {
		t.Errorf("status without a table = %d", broken.StatusCode)
	}
	broken.mentions("nothing was stored", broken.Header.Get("X-Request-Id"), link)
	if large := in.visitor().submit(reportForm(link, "description", strings.Repeat("x", 300<<10))); large.StatusCode != 413 {
		t.Errorf("a form of 300 KiB = %d", large.StatusCode)
	}
	if r := in.visitor().send("POST", appOrigin+"/report", "url=%zz", formType, "Origin: "+appOrigin); r.StatusCode != 400 {
		t.Errorf("an unreadable form = %d", r.StatusCode)
	}
}

func TestReportFormRefusesOtherSites(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	link := in.tenant("olive").publicURL("a.txt")
	for _, headers := range [][]string{
		{"Origin: https://evil.example"}, {"Origin: null"}, {"Origin: https://evil.example", "Sec-Fetch-Site: cross-site"}, {"Origin: null", "Sec-Fetch-Site: cross-site"},
	} {
		if r := in.visitor().submit(reportForm(link), headers...); r.StatusCode != 403 {
			t.Errorf("%v = %d", headers, r.StatusCode)
		}
	}
	if n := in.count(`SELECT count(*) FROM abuse_reports`); n != 0 {
		t.Errorf("%d reports came from another site", n)
	}
}

func TestBrowsersGetAPageInPlaceOfAProblem(t *testing.T) {
	t.Parallel()
	in := start(t, withHashList(t, listed))
	admin := in.firstAccount()
	owner, private, suspended := in.tenant("olive"), in.tenant("bob"), in.tenant("sue")
	owner.publish()
	suspended.publish()
	for _, tn := range []tenant{owner, private, suspended} {
		tn.put("a.txt", harmless)
	}
	owner.put("flagged.txt", harmless)
	owner.put("quarantined.txt", harmless)
	in.exec(`UPDATE objects SET moderation_state = split_part(key, '.', 1) WHERE key IN ('flagged.txt', 'quarantined.txt')`)
	in.report(suspended.publicURL("a.txt"), "other")
	admin.act(admin.onlyCase(""), object{"action": "suspend_owner"})
	visitor := in.visitor()

	waiting := visitor.want(503, "GET", owner.publicURL("a.txt"), nil, browser)
	waiting.mentions("<h1>This file is being checked</h1>", "Try again in "+waiting.Header.Get("Retry-After")+" seconds.", `<a href="">Try again</a>`)
	gone := visitor.want(404, "GET", owner.publicURL("missing.txt"), nil, browser)
	gone.mentions("<h1>This file is not available</h1>", "Check the link, or ask whoever sent it to you.")
	for name, link := range map[string]string{
		"private": private.publicURL("a.txt"), "suspended": suspended.publicURL("a.txt"),
		"flagged": owner.publicURL("flagged.txt"), "quarantined": owner.publicURL("quarantined.txt"),
	} {
		if r := visitor.want(404, "GET", link, nil, browser); string(r.body) != string(gone.body) {
			t.Errorf("the page of a %s file differs from that of a missing one", name)
		}
	}
	for _, r := range []response{waiting, gone} {
		if r.Header.Get("Content-Type") != "text/html; charset=utf-8" || r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("Vary") != "Accept" ||
			!strings.HasPrefix(r.Header.Get("Content-Security-Policy"), "sandbox;") || regexp.MustCompile(`<script|url\([^#]|/report`).Match(r.body) || len(r.Cookies()) != 0 {
			t.Errorf("page headers = %v", r.Header)
		}
	}
	if r := visitor.want(404, "HEAD", owner.publicURL("missing.txt"), nil, browser); len(r.body) != 0 {
		t.Errorf("HEAD body = %s", r.body)
	}
	for _, accept := range []string{"Accept: */*", "Accept: image/avif,image/webp,*/*"} {
		if r := visitor.refused(404, "not_found", "GET", owner.publicURL("missing.txt"), nil, accept); r.Header.Get("Vary") != "Accept" {
			t.Errorf("problem headers = %v", r.Header)
		}
	}
}

func TestCloudflareKeepsPublicFilesUnderReview(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("a.txt", harmless)
	const header = "Cloudflare-CDN-Cache-Control"
	visitor := in.visitor()
	for own, want := range map[any]string{
		nil: "public, no-cache", "no-store": "public, no-cache", "Private, max-age=5": "public, no-cache", "public, max-age=60": "",
	} {
		owner.want(200, "PATCH", owner.at("/objects/metadata?key=a.txt"), object{"cache_control": own})
		if r := visitor.want(200, "GET", owner.publicURL("a.txt"), nil); r.Header.Get(header) != want {
			t.Errorf("a file with Cache-Control %v sends %q", own, r.Header.Get(header))
		}
	}
	owner.want(200, "PATCH", owner.at("/objects/metadata?key=a.txt"), object{"cache_control": nil})
	if r := visitor.want(200, "GET", owner.presign(object{"key": "a.txt"}).str("url"), nil); r.Header.Get(header) != "" {
		t.Errorf("a signed link sends %q", r.Header.Get(header))
	}
	in.exec(`UPDATE objects SET moderation_state = 'quarantined'`)
	if r := visitor.want(404, "GET", owner.publicURL("a.txt"), nil); r.Header.Get(header) != "" {
		t.Errorf("a blocked file sends %q", r.Header.Get(header))
	}
}
