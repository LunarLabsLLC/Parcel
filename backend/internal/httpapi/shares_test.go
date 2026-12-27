package httpapi_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

const (
	browser = "Accept: text/html,application/xhtml+xml;q=0.9,*/*;q=0.8"
	asForm  = "Content-Type: application/x-www-form-urlencoded"
)

type link struct{ id, url string }

func (tn tenant) sharing(path string) string {
	return "/orgs/" + tn.org + "/projects/" + tn.project + "/shares" + path
}

func (tn tenant) link(key string, fields object) link {
	tn.in.t.Helper()
	body := object{"bucket_id": tn.bucket, "key": key}
	maps.Copy(body, fields)
	r := tn.want(201, "POST", tn.sharing(""), body)
	return link{id: r.str("id"), url: r.str("url")}
}

func (l link) addresses() []string {
	return []string{l.url, l.url + "/raw", l.url + "/download", l.url + "/oembed"}
}

func (c *client) unlock(l link, password string, headers ...string) response {
	c.in.t.Helper()
	return c.send("POST", l.url, url.Values{"password": {password}}.Encode(), append([]string{asForm}, headers...)...)
}

func (in *instance) shareEvents(action, id string) int {
	in.t.Helper()
	return in.count(`SELECT count(*) FROM audit_events WHERE action = $1 AND resource_type = 'share' AND resource_id = $2::uuid`, action, id)
}

func TestShareLinks(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("notes/a.txt", harmless)
	visitor := in.visitor()
	l := owner.link("notes/a.txt", object{"show_sender": true, "embed": object{"title": "My <notes>", "description": "Read \"this\"", "color": "#1a2b3c"}})
	if !regexp.MustCompile(`^https://content\.test/s/[a-z2-7]{16}$`).MatchString(l.url) || strings.Contains(l.url, l.id) {
		t.Errorf("url = %s", l.url)
	}

	page := visitor.want(200, "GET", l.url, nil, browser)
	page.mentions("<h1>a.txt</h1>", "Text · 19 bytes · shared by olive", harmless, "Download · 19 bytes</a>", `<a href="`+l.url+`/raw">Open original</a>`, `href="`+l.url+`/download"`, `href="http://parcel.test/report#url=`+url.QueryEscape(l.url)+`"`,
		`<meta property="og:title" content="My &lt;notes&gt;">`, `content="Read &#34;this&#34;"`, `<meta name="theme-color" content="#1a2b3c">`,
		`type="application/json+oembed" href="`+l.url+`/oembed"`)
	if policy := page.Header.Get("Content-Security-Policy"); !strings.Contains(policy, "font-src 'self';") || !strings.Contains(string(page.body), `<span class="tile blue"><svg`) {
		t.Errorf("policy = %q, page = %s", policy, page.body)
	}
	for _, file := range regexp.MustCompile(`/report/[0-9a-f]{16}/[A-Za-z.-]+[a-z0-9]`).FindAllString(string(page.body), -1) {
		visitor.want(200, "GET", contentOrigin+file, nil)
	}
	if page.Header.Get("Cache-Control") != "no-store" || page.Header.Get("X-Robots-Tag") != "noindex" || page.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("page headers = %v", page.Header)
	}
	raw := visitor.want(200, "GET", l.url+"/raw", nil)
	if string(raw.body) != harmless || raw.Header.Get("Cache-Control") != "private, no-store" || raw.Header.Get("Cloudflare-CDN-Cache-Control") != "" {
		t.Errorf("raw = %q %v", raw.body, raw.Header)
	}
	if r := visitor.want(200, "GET", l.url+"/download", nil); r.Header.Get("Content-Disposition") != "attachment; filename=a.txt" {
		t.Errorf("download headers = %v", r.Header)
	}
	about := visitor.want(200, "GET", l.url+"/oembed", nil)
	if about.str("version") != "1.0" || about.str("type") != "link" || about.str("title") != "My <notes>" || about.str("author_name") != "olive" {
		t.Errorf("oembed = %s", about.body)
	}
	visitor.want(200, "HEAD", l.url+"/raw", nil)
	visitor.want(206, "GET", l.url+"/raw", nil, "Range: bytes=4-6")
	if r := owner.want(200, "GET", owner.sharing("/"+l.id), nil); r.value("downloads") != 3.0 || r.str("status") != "active" || r.str("reach") != "open" || r.str("file.content_type") != "text/plain; charset=utf-8" || r.str("created_by.type") != "user" || r.str("created_by.id") != owner.userID {
		t.Errorf("share = %s", r.body)
	}

	plain := owner.link("notes/a.txt", object{"embed": nil})
	if body := string(visitor.want(200, "GET", plain.url, nil, browser).body); strings.Contains(body, "og:") || strings.Contains(body, "oembed") || strings.Contains(body, "olive") {
		t.Errorf("a link without embed and sender says %s", body)
	}
	visitor.refused(404, "not_found", "GET", plain.url+"/oembed", nil)
	if list := owner.want(200, "GET", owner.sharing("?limit=1"), nil); list.str("data.0.id") != plain.id ||
		owner.want(200, "GET", owner.sharing("?limit=1&cursor="+list.str("next_cursor")), nil).str("data.0.id") != l.id {
		t.Errorf("list = %s", list.body)
	}
	for _, address := range []string{"/s/", "/s/short", "/s/aaaaaaaaaaaaaaaa", "/s/aaaaaaaaaaaaaaaa/raw", strings.TrimPrefix(l.url, contentOrigin) + "/secret", "/s/" + l.id} {
		visitor.refused(404, "not_found", "GET", contentOrigin+address, nil)
	}
	visitor.refused(404, "not_found", "GET", strings.Replace(l.url, contentOrigin, appOrigin, 1), nil)
	for _, method := range []string{"PUT", "DELETE"} {
		visitor.refused(404, "not_found", method, l.url, nil)
	}
	if strings.Contains(in.logs.String(), strings.TrimPrefix(l.url, contentOrigin+"/s/")) {
		t.Error("the log contains a share link")
	}
	if in.count(`SELECT count(*) FROM audit_events WHERE audit_events::text LIKE '%' || $1 || '%'`, strings.TrimPrefix(l.url, contentOrigin+"/s/")) != 0 {
		t.Error("the audit log contains a share link")
	}
}

func TestShareReachIsWhatAVisitorGets(t *testing.T) {
	t.Parallel()
	in := start(t, byDefault, withHashList(t, listed))
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	visitor := in.visitor()
	l := owner.link("a.txt", nil)
	reaches := func(want string, status int) {
		t.Helper()
		one, all := owner.want(200, "GET", owner.sharing("/"+l.id), nil), owner.want(200, "GET", owner.sharing(""), nil)
		if one.str("reach") != want || all.str("data.0.reach") != want {
			t.Errorf("reach = %s and %s in the list, want %s", one.str("reach"), all.str("data.0.reach"), want)
		}
		visitor.want(status, "GET", l.url+"/raw", nil)
		others := ""
		for _, reach := range []string{"open", "awaiting_scan", "scan_delayed", "under_review", "quarantined", "members_only", "sharing_closed", "ended"} {
			if reach != want {
				others += "&reach=" + reach
			}
		}
		if got := owner.want(200, "GET", owner.sharing("?reach="+want), nil).items("data", "id"); !slices.Equal(got, []string{l.id}) {
			t.Errorf("reach=%s finds %v", want, got)
		}
		if got := owner.want(200, "GET", owner.sharing("?"+others[1:]), nil).items("data", "id"); len(got) != 0 {
			t.Errorf("every reach but %s finds %v", want, got)
		}
	}
	reaches("awaiting_scan", 503)
	in.scan()
	reaches("open", 200)
	for state, want := range map[string]struct {
		reach  string
		status int
	}{
		"error": {"scan_delayed", 503}, "pending": {"awaiting_scan", 503}, "unscanned": {"awaiting_scan", 503}, "flagged": {"under_review", 404}, "quarantined": {"quarantined", 404},
	} {
		in.exec(`UPDATE objects SET moderation_state = $1 WHERE bucket_id = $2`, state, owner.bucket)
		reaches(want.reach, want.status)
	}
	in.exec(`UPDATE objects SET moderation_state = 'clean', hash_checked = false WHERE bucket_id = $1`, owner.bucket)
	reaches("awaiting_scan", 503)
	in.scan()
	if r := owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"max_downloads": 9}); r.str("reach") != "open" {
		t.Errorf("reach after a change = %s", r.body)
	}
	reaches("open", 200)
	admin.setPolicy(object{"public_exposure": "disabled"})
	reaches("sharing_closed", 403)
	in.exec(`UPDATE objects SET moderation_state = 'quarantined' WHERE bucket_id = $1`, owner.bucket)
	reaches("quarantined", 403)
	owner.want(204, "DELETE", owner.sharing("/"+l.id), nil)
	reaches("ended", 403)
	admin.setPolicy(object{"public_exposure": "requires_hash_scanner"})
	reaches("ended", 410)
}

func TestShareListFilters(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("Reports/Q4_100%.txt", harmless)
	owner.put("notes.txt", harmless)
	report, notes := owner.link("Reports/Q4_100%.txt", object{"password": secret}), owner.link("notes.txt", nil)
	ended := owner.link("notes.txt", nil)
	owner.want(204, "DELETE", owner.sharing("/"+ended.id), nil)
	keyID, token := owner.key([]string{"shares.create"}, owner.project)
	uploaded := in.keyClient(token).want(201, "POST", owner.at("/shares?naming=original&filename=upload.txt"), harmless)
	if uploaded.str("share.created_by.type") != "api_key" || uploaded.str("share.created_by.id") != keyID {
		t.Errorf("upload = %s", uploaded.body)
	}
	owner.want(200, "PATCH", owner.sharing("/"+uploaded.str("share.id")), object{"show_sender": true})
	in.visitor().want(200, "GET", uploaded.str("url"), nil, browser).mentions("shared by olive")

	slug := strings.TrimPrefix(notes.url, contentOrigin+"/s/")
	for query, want := range map[string][]string{
		"":                                     {uploaded.str("share.id"), ended.id, notes.id, report.id},
		"search=reports/q4_":                   {report.id},
		"search=" + url.QueryEscape("0%."):     {report.id},
		"search=%25":                           {report.id},
		"search=none":                          {},
		"search=" + url.QueryEscape(notes.url): {notes.id},
		"search=" + url.QueryEscape(notes.url+"/raw?x=1"): {notes.id},
		"search=" + slug:                                               {notes.id},
		"status=revoked":                                               {ended.id},
		"status=active&search=notes":                                   {notes.id},
		"password_protected=true":                                      {report.id},
		"password_protected=false&status=active":                       {uploaded.str("share.id"), notes.id},
		"created_by=" + keyID:                                          {uploaded.str("share.id")},
		"created_by=" + owner.userID:                                   {ended.id, notes.id, report.id},
		"bucket_id=" + owner.bucket + "&key=notes.txt":                 {ended.id, notes.id},
		"bucket_id=" + owner.bucket + "&key=notes.txt&status=active":   {notes.id},
		"bucket_id=00000000-0000-4000-8000-000000000000&key=notes.txt": {},
		"key=notes": {},
	} {
		if got := owner.want(200, "GET", owner.sharing("?"+query), nil).items("data", "id"); !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", query, got, want)
		}
	}
	first := owner.want(200, "GET", owner.sharing("?search=notes&limit=1"), nil)
	if second := owner.want(200, "GET", owner.sharing("?search=notes&limit=1&cursor="+first.str("next_cursor")), nil); first.str("data.0.id") != ended.id || second.str("data.0.id") != notes.id || second.value("next_cursor") != nil {
		t.Errorf("pages = %s %s", first.body, second.body)
	}

	other := owner.link("notes.txt", nil)
	for key, state := range map[string]string{"Reports/Q4_100%.txt": "flagged", "upload.txt": "quarantined"} {
		in.exec(`UPDATE objects SET moderation_state = $1 WHERE bucket_id = $2 AND key = $3`, state, owner.bucket, key)
	}
	for query, want := range map[string][]string{
		"reach=open":                                       {other.id, notes.id},
		"reach=ended":                                      {ended.id},
		"reach=ended&status=active":                        {},
		"reach=open&reach=ended&search=notes":              {other.id, ended.id, notes.id},
		"reach=under_review&password_protected=false":      {},
		"reach=open&reach=under_review":                    {other.id, notes.id, report.id},
		"reach=quarantined&reach=ended&reach=under_review": {uploaded.str("share.id"), ended.id, report.id},
	} {
		for limit := 1; limit <= 4; limit++ {
			got, cursor := []string{}, ""
			for page := 0; page == 0 || cursor != ""; page++ {
				r := owner.want(200, "GET", owner.sharing("?"+query+"&limit="+strconv.Itoa(limit)+cursor), nil)
				found := r.items("data", "id")
				got, cursor = append(got, found...), ""
				if next := r.value("next_cursor"); next != nil {
					cursor = "&cursor=" + next.(string)
					if len(found) != limit {
						t.Fatalf("%s has a page of %d before the last one, want %d", query, len(found), limit)
					}
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s in pages of %d = %v, want %v", query, limit, got, want)
			}
		}
	}
	for _, query := range []string{"status=open", "reach=closed", "reach=open&reach=", "password_protected=maybe", "created_by=me", "bucket_id=files", "search=%00", "search=" + strings.Repeat("a", 1025)} {
		owner.refused(422, "validation_failed", "GET", owner.sharing("?"+query), nil)
	}
	carl := in.tenant("carl")
	if got := carl.want(200, "GET", carl.sharing("?search="+slug), nil).items("data", "id"); len(got) != 0 {
		t.Errorf("another tenant finds %v", got)
	}
}

func TestPlaybackCountsOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("clip.mp4", strings.Repeat("frame", 2000), "Content-Type: video/mp4")
	l, visitor := owner.link("clip.mp4", nil), in.visitor()
	counted := func(want float64) (last any) {
		t.Helper()
		r := owner.want(200, "GET", owner.sharing("/"+l.id), nil)
		if last = r.value("last_downloaded_at"); r.value("downloads") != want || (last == nil) != (want == 0) {
			t.Errorf("share = %s, want %v downloads", r.body, want)
		}
		return last
	}
	visitor.want(200, "GET", l.url, nil, browser)
	visitor.want(200, "HEAD", l.url+"/raw", nil)
	if r := visitor.want(206, "GET", l.url+"/raw", nil, "Range: bytes=0-1"); string(r.body) != "fr" {
		t.Errorf("probe = %q", r.body)
	}
	counted(0)
	visitor.want(206, "GET", l.url+"/raw", nil, "Range: bytes=0-")
	first := counted(1)
	for _, part := range []string{"bytes=9000-", "bytes=1-4999", "bytes=5000-5999", "bytes=-500", "bytes=-9999"} {
		visitor.want(206, "GET", l.url+"/raw", nil, "Range: "+part)
	}
	if last := counted(1); last != first {
		t.Errorf("last download = %v, want %v", last, first)
	}
	visitor.want(206, "GET", l.url+"/raw", nil, "Range: bytes=0-9999")
	if last := counted(2); last == first {
		t.Errorf("last download is still %v", last)
	}
	for i, part := range []string{"bytes=00-", "bytes= 0-", "bytes=-10000", "bytes=-20000", "bytes=5-6,0-"} {
		if r := visitor.send("GET", l.url+"/raw", nil, "Range: "+part); r.StatusCode != 200 && r.StatusCode != 206 {
			t.Errorf("%s = %d", part, r.StatusCode)
		}
		counted(float64(3 + i))
	}
	if r := visitor.want(200, "GET", l.url+"/raw", nil, "Range: bytes=5-", `If-Range: "outdated"`); len(r.body) != 10000 {
		t.Errorf("an outdated range = %d bytes", len(r.body))
	}
	counted(8)
}

func TestShareIsRevokedAtOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	open, locked := owner.link("a.txt", nil), owner.link("a.txt", object{"password": secret})
	visitor := in.visitor()
	if r := visitor.unlock(locked, secret); r.StatusCode != 303 {
		t.Fatalf("unlock = %d %s", r.StatusCode, r.body)
	}
	for _, l := range []link{open, locked} {
		visitor.want(200, "GET", l.url+"/raw", nil)
		owner.want(204, "DELETE", owner.sharing("/"+l.id), nil)
		owner.want(204, "DELETE", owner.sharing("/"+l.id), nil)
		for _, address := range l.addresses() {
			visitor.refused(410, "share_revoked", "GET", address, nil)
			visitor.want(410, "HEAD", address, nil)
		}
		visitor.want(410, "GET", l.url, nil, browser).mentions("<h1>This link was turned off</h1>")
		visitor.refused(410, "share_revoked", "POST", l.url, "password="+url.QueryEscape(secret), asForm)
		owner.refused(409, "share_revoked", "PATCH", owner.sharing("/"+l.id), object{"max_downloads": 5})
		if got := in.shareEvents("share.revoke", l.id); got != 1 {
			t.Errorf("%d revoke events, want 1", got)
		}
	}

	if r := owner.want(200, "POST", owner.sharing("/"+open.id+"/restore"), nil); r.str("status") != "active" || r.value("revoked_at") != nil {
		t.Errorf("restored = %s", r.body)
	}
	visitor.want(200, "GET", open.url+"/raw", nil)
	owner.want(204, "DELETE", owner.sharing("/"+open.id), nil)
	in.exec(`UPDATE share_links SET revoked_at = now() - interval '11 minutes' WHERE id = $1`, open.id)
	owner.refused(409, "share_revoked", "POST", owner.sharing("/"+open.id+"/restore"), nil)
	visitor.refused(410, "share_revoked", "GET", open.url, nil)
	if created, restored := in.shareEvents("share.create", open.id), in.shareEvents("share.restore", open.id); created != 1 || restored != 1 {
		t.Errorf("%d create and %d restore events", created, restored)
	}
}

func TestShareExpires(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	visitor := in.visitor()
	owner.refused(422, "validation_failed", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt", "expires_at": time.Now().Add(-time.Second)})
	at := time.Now().Add(1500 * time.Millisecond)
	l := owner.link("a.txt", object{"expires_at": at})
	visitor.want(200, "GET", l.url, nil, browser).mentions("Expires on " + at.UTC().Format("2 Jan 2006, 15:04 UTC"))
	time.Sleep(time.Until(at) + 50*time.Millisecond)
	for _, address := range l.addresses() {
		visitor.refused(410, "share_expired", "GET", address, nil)
	}
	visitor.want(410, "GET", l.url, nil, browser).mentions("<h1>This link has expired</h1>", "Ask whoever sent it for a new one.")
	if r := owner.want(200, "GET", owner.sharing("/"+l.id), nil); r.str("status") != "expired" {
		t.Errorf("share = %s", r.body)
	}
	if r := owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil); string(r.body) != harmless {
		t.Errorf("the file behind the expired link = %q", r.body)
	}
	in.app.Maintain(t.Context())
	owner.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"expires_at": time.Now().Add(time.Hour)})
	visitor.want(200, "GET", l.url+"/raw", nil)
}

func TestSharePassword(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	owner.refused(422, "validation_failed", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt", "password": "short"})
	l := owner.link("a.txt", object{"password": secret, "embed": object{"title": "Payroll", "description": "Salaries"}})
	visitor := in.visitor()

	locked := visitor.want(403, "GET", l.url, nil, browser)
	locked.mentions("<h1>This file has a password</h1>", "Report this file", `type="password"`)
	for _, hidden := range []string{"a.txt", harmless, "Payroll", "Salaries", "og:", "oembed", "olive", "bytes"} {
		if strings.Contains(string(locked.body), hidden) {
			t.Errorf("the page shows %q before the password", hidden)
		}
	}
	for _, address := range []string{l.url, l.url + "/raw", l.url + "/download"} {
		visitor.refused(403, "share_password_required", "GET", address, nil)
	}
	visitor.refused(404, "not_found", "GET", l.url+"/oembed", nil)
	if r := visitor.want(303, "GET", l.url+"/raw", nil, browser); r.Header.Get("Location") != strings.TrimPrefix(l.url, contentOrigin) {
		t.Errorf("Location = %s", r.Header.Get("Location"))
	}

	if r := visitor.unlock(l, "not the password", browser); r.StatusCode != 403 || !strings.Contains(string(r.body), "That password is wrong.") || strings.Contains(string(r.body), "not the password") {
		t.Errorf("wrong password = %d %s", r.StatusCode, r.body)
	}
	r := visitor.unlock(l, secret)
	if r.StatusCode != 303 || len(r.Cookies()) != 1 {
		t.Fatalf("unlock = %d %v", r.StatusCode, r.Header)
	}
	cookie := r.Cookies()[0]
	if cookie.Name != "__Secure-parcel_share" || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode ||
		cookie.Domain != "" || cookie.Path != strings.TrimPrefix(l.url, contentOrigin) || time.Until(cookie.Expires) > time.Hour {
		t.Errorf("cookie = %s", r.Header.Get("Set-Cookie"))
	}
	hash := in.text(`SELECT password_hash FROM share_links WHERE id = $1`, l.id)
	if strings.Contains(cookie.Value, secret) || strings.Contains(cookie.Value, hash[strings.LastIndex(hash, "$")+1:]) {
		t.Errorf("the cookie carries the password: %s", cookie.Value)
	}
	unlocked := visitor.want(200, "GET", l.url, nil, browser)
	unlocked.mentions("<h1>a.txt</h1>", harmless)
	if strings.Contains(string(unlocked.body), "og:") {
		t.Error("a protected link has embed metadata")
	}
	visitor.want(200, "GET", l.url+"/raw", nil)

	other := owner.link("a.txt", object{"password": secret})
	grant := "Cookie: __Secure-parcel_share=" + cookie.Value
	stranger := in.visitor()
	stranger.want(200, "GET", l.url+"/raw", nil, grant)
	stranger.refused(403, "share_password_required", "GET", other.url+"/raw", nil, grant)
	stranger.refused(403, "share_password_required", "GET", l.url+"/raw", nil, grant+"x")
	expires, signature, _ := strings.Cut(cookie.Value, ".")
	stranger.refused(403, "share_password_required", "GET", l.url+"/raw", nil, "Cookie: __Secure-parcel_share=9"+expires+"."+signature)

	owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"max_downloads": 100})
	stranger.want(200, "GET", l.url+"/raw", nil, grant)
	owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"password": secret})
	stranger.refused(403, "share_password_required", "GET", l.url+"/raw", nil, grant)
	again := visitor.unlock(l, secret).Cookies()
	owner.want(204, "DELETE", owner.sharing("/"+l.id), nil)
	owner.want(200, "POST", owner.sharing("/"+l.id+"/restore"), nil)
	stranger.refused(403, "share_password_required", "GET", l.url+"/raw", nil, "Cookie: __Secure-parcel_share="+again[0].Value)
	if r := visitor.unlock(l, secret); r.StatusCode != 303 {
		t.Errorf("unlock after a restore = %d", r.StatusCode)
	}
	owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"password": nil})
	visitor.want(200, "GET", l.url+"/raw", nil)

	for _, given := range []string{secret, "another long password", "not the password"} {
		if strings.Contains(in.logs.String(), given) {
			t.Error("the log contains a password")
		}
	}
	if in.count(`SELECT count(*) FROM share_links WHERE share_links::text LIKE '%' || $1 || '%' OR password_hash NOT LIKE '$argon2id$%'`, secret) != 0 {
		t.Error("a password is stored in the clear")
	}
}

func TestSharePasswordNeedsHTTPS(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	locked, open := owner.link("a.txt", object{"password": secret}), owner.link("a.txt", nil)
	in.boot("PARCEL_CONTENT_URL=http://content.test")
	plain := link{id: locked.id, url: strings.Replace(locked.url, "https:", "http:", 1)}
	if r := in.visitor().unlock(plain, secret); r.StatusCode != 409 || r.str("code") != "share_password_needs_https" || len(r.Cookies()) != 0 {
		t.Errorf("unlock over plain HTTP = %d %s", r.StatusCode, r.body)
	}
	in.visitor().refused(403, "share_password_required", "GET", plain.url+"/raw", nil)
	owner.refused(409, "share_password_needs_https", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt", "password": secret})
	owner.refused(409, "share_password_needs_https", "PATCH", owner.sharing("/"+open.id), object{"password": secret})
	stored := in.fingerprint(owner.org)["objects"]
	owner.refused(409, "share_password_needs_https", "POST", owner.at("/shares"), "text", "X-Share-Password: "+secret)
	if in.fingerprint(owner.org)["objects"] != stored {
		t.Error("a refused upload was stored")
	}
	owner.want(200, "PATCH", owner.sharing("/"+locked.id), object{"password": nil})

	in.boot("PARCEL_CONTENT_URL=http://127.0.0.1:8080")
	local := link{url: strings.Replace(owner.link("a.txt", object{"password": secret}).url, "https:", "http:", 1)}
	cookies := in.visitor().unlock(local, secret).Cookies()
	if len(cookies) != 1 || cookies[0].Name != "parcel_share" || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Errorf("cookies on a loopback address = %v", cookies)
	}
}

func TestSharePasswordCannotBeGuessed(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	l, other := owner.link("a.txt", object{"password": secret}), owner.link("a.txt", object{"password": secret})
	guesser := in.visitor()
	for i := range 5 {
		if r := guesser.unlock(l, fmt.Sprintf("wrong guess %d", i)); r.StatusCode != 403 {
			t.Fatalf("guess %d = %d", i, r.StatusCode)
		}
	}
	right, wrong := guesser.unlock(l, secret), guesser.unlock(l, "wrong guess 6")
	if right.StatusCode != 429 || wrong.StatusCode != 429 || right.Header.Get("Retry-After") == "" || len(right.Cookies()) != 0 || right.str("code") != wrong.str("code") || right.str("detail") != wrong.str("detail") {
		t.Errorf("after 5 guesses: right = %d %s, wrong = %d %s", right.StatusCode, right.body, wrong.StatusCode, wrong.body)
	}
	if r := guesser.unlock(l, secret, browser); r.StatusCode != 429 || !strings.Contains(string(r.body), "Too many attempts. Try again in ") {
		t.Errorf("page = %d %s", r.StatusCode, r.body)
	}
	if r := guesser.unlock(other, secret); r.StatusCode != 303 {
		t.Errorf("another link is closed too: %d", r.StatusCode)
	}
	friend := in.visitor()
	if r := friend.unlock(l, secret); r.StatusCode != 303 {
		t.Errorf("another visitor is locked out after 5 guesses: %d", r.StatusCode)
	}

	var refused bool
	for range 30 {
		if r := in.visitor().unlock(l, "guess from many addresses"); r.StatusCode == 429 {
			refused = true
			break
		}
	}
	if !refused {
		t.Error("guesses from many addresses are not limited")
	}
	if r := in.visitor().unlock(l, secret); r.StatusCode != 429 {
		t.Errorf("a right password during the lock = %d", r.StatusCode)
	}
	friend.want(200, "GET", l.url+"/raw", nil)
	if got := in.shareEvents("share.password_limit_reached", l.id); got != 1 {
		t.Errorf("%d events for guessing, want 1", got)
	}
}

func TestShareDownloadLimitHoldsUnderConcurrency(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	owner.refused(422, "validation_failed", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt", "max_downloads": 0})
	l := owner.link("a.txt", object{"max_downloads": 3})
	visitor := in.visitor()
	for range 5 {
		page := visitor.want(200, "GET", l.url, nil, browser)
		page.mentions("0 of 3 downloads used", fmt.Sprintf("<code>%x</code>", sha256.Sum256([]byte(harmless))))
		if strings.Contains(string(page.body), harmless) || strings.Contains(string(page.body), "/raw") {
			t.Fatalf("the page of a limited link shows the file: %s", page.body)
		}
		visitor.want(200, "HEAD", l.url+"/raw", nil)
	}

	var group sync.WaitGroup
	statuses := make([]response, 40)
	for i := range statuses {
		who, address, headers := in.visitor(), l.addresses()[1+i%2], []string{}
		if i%4 == 0 {
			headers = []string{"Range: bytes=1-"}
		}
		if i%4 == 1 {
			headers = []string{`If-None-Match: "` + sum(harmless) + `"`}
		}
		group.Go(func() { statuses[i] = who.send("GET", address, nil, headers...) })
	}
	group.Wait()
	served := 0
	for _, r := range statuses {
		switch r.StatusCode {
		case 200:
			served++
			if string(r.body) != harmless {
				t.Errorf("a counted download is incomplete: %q", r.body)
			}
		case 410:
		default:
			t.Errorf("status = %d %s", r.StatusCode, r.body)
		}
	}
	if served != 3 {
		t.Errorf("%d downloads were served, want 3", served)
	}
	visitor.want(410, "GET", l.url, nil, browser).mentions("<h1>This link has been used up</h1>")
	visitor.want(410, "HEAD", l.url+"/raw", nil)
	if r := owner.want(200, "GET", owner.sharing("/"+l.id), nil); r.value("downloads") != 3.0 || r.str("status") != "limit_reached" {
		t.Errorf("share = %s", r.body)
	}
	if got := in.shareEvents("share.limit_reached", l.id); got != 1 {
		t.Errorf("%d limit events, want 1", got)
	}
	if in.count(`SELECT count(*) FROM audit_events WHERE action = 'share.limit_reached' AND (ip IS NOT NULL OR user_agent <> '')`) != 0 {
		t.Error("the event names the visitor")
	}
	owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"max_downloads": 4})
	visitor.want(200, "GET", l.url+"/raw", nil)
	visitor.refused(410, "share_limit_reached", "GET", l.url+"/raw", nil)
}

func TestSharedFilesAreInert(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	const script = `<script>alert(1)</script></code></pre><img src=x onerror=alert(2)>`
	visitor := in.visitor()
	for key, want := range map[string]struct{ kind, disposition string }{
		"page.html":  {"text/html; charset=utf-8", "attachment"},
		"page.xhtml": {"application/xhtml+xml", "attachment"},
		"code.js":    {"text/javascript; charset=utf-8", "attachment"},
		"style.css":  {"text/css; charset=utf-8", "attachment"},
		"setup.exe":  {"application/octet-stream", "attachment"},
		"image.svg":  {"image/svg+xml", "inline"},
		"image.png":  {"image/png", "inline"},
		"notes.txt":  {"text/plain; charset=utf-8", "inline"},
	} {
		owner.put(key, script, "Content-Type: "+want.kind)
		l := owner.link(key, nil)
		for address, disposition := range map[string]string{"/raw": want.disposition, "/download": "attachment"} {
			r := visitor.want(200, "GET", l.url+address, nil)
			if !strings.HasPrefix(r.Header.Get("Content-Security-Policy"), "sandbox; default-src 'none'") || r.Header.Get("X-Content-Type-Options") != "nosniff" ||
				r.Header.Get("Content-Type") != want.kind || !strings.HasPrefix(r.Header.Get("Content-Disposition"), disposition+"; filename=") {
				t.Errorf("%s%s headers = %v", key, address, r.Header)
			}
		}
		page := visitor.want(200, "GET", l.url, nil, browser)
		body, policy := string(page.body), page.Header.Get("Content-Security-Policy")
		if strings.Contains(body, "<script") || strings.Contains(body, "onerror=alert(2)>") || strings.Contains(policy, "script-src") || strings.Contains(policy, "unsafe") ||
			!strings.HasPrefix(policy, "default-src 'none';") || !strings.Contains(policy, "frame-ancestors 'none'") {
			t.Errorf("the page of %s can run its content: %s\n%s", key, policy, body)
		}
		if shown := strings.Contains(body, "&lt;script&gt;alert(1)"); shown != (strings.HasPrefix(want.kind, "text/") || strings.HasSuffix(key, ".xhtml")) {
			t.Errorf("%s: source shown = %v", key, shown)
		}
	}

	owner.put(`"><script>x</script>.txt`, "x")
	named := visitor.want(200, "GET", owner.link(`"><script>x</script>.txt`, object{"embed": object{"title": `"><script>x</script>`, "description": `"><script>`}}).url, nil, browser)
	if strings.Contains(string(named.body), "<script") {
		t.Errorf("a file name or title became markup: %s", named.body)
	}
	owner.refused(422, "validation_failed", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "notes.txt", "embed": object{"color": `red"`}})
	owner.put("binary.txt", "a\x00b")
	owner.put("latin.txt", "caf\xe9")
	for _, key := range []string{"binary.txt", "latin.txt"} {
		if page := visitor.want(200, "GET", owner.link(key, nil).url, nil, browser); strings.Contains(string(page.body), "<pre") {
			t.Errorf("%s is shown as text", key)
		}
	}
	owner.put("long.txt", strings.Repeat("ä", 200<<10))
	visitor.want(200, "GET", owner.link("long.txt", nil).url, nil, browser).mentions("Only the start of the file is shown.", "ää</code>")
}

func TestSharesOnOneOriginAreDownloads(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_CONTENT_URL="+appOrigin)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("image.svg", "<svg/>")
	l := owner.link("image.svg", nil)
	if !strings.HasPrefix(l.url, appOrigin+"/s/") {
		t.Errorf("url = %s", l.url)
	}
	if r := in.visitor().want(200, "GET", l.url+"/raw", nil); !strings.HasPrefix(r.Header.Get("Content-Disposition"), "attachment") || !strings.HasPrefix(r.Header.Get("Content-Security-Policy"), "sandbox;") {
		t.Errorf("headers = %v", r.Header)
	}
}

func TestShareFollowsItsObject(t *testing.T) {
	t.Parallel()
	in := start(t, withHashList(t, listed))
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	l := owner.link("a.txt", nil)
	visitor := in.visitor()
	visitor.refused(503, "awaiting_scan", "GET", l.url+"/raw", nil)
	visitor.want(503, "GET", l.url, nil, browser).mentions("<h1>This file is being checked</h1>")
	in.scan()
	visitor.want(200, "GET", l.url+"/raw", nil)

	owner.put("a.txt", listed)
	for _, address := range l.addresses() {
		visitor.refused(503, "awaiting_scan", "GET", address, nil)
	}
	in.scan()
	for _, address := range l.addresses() {
		visitor.refused(404, "not_found", "GET", address, nil)
	}
	if r := owner.want(200, "GET", owner.sharing("/"+l.id), nil); r.value("downloads") != 1.0 || r.str("file.moderation_state") != "quarantined" {
		t.Errorf("share = %s", r.body)
	}

	owner.put("b.txt", harmless)
	gone := owner.link("b.txt", nil)
	owner.want(204, "DELETE", owner.at("/objects?key=b.txt"), nil)
	visitor.refused(404, "not_found", "GET", gone.url+"/raw", nil)
	owner.put("b.txt", "a different file")
	in.scan()
	visitor.refused(404, "not_found", "GET", gone.url+"/raw", nil)
	if r := owner.want(200, "GET", owner.sharing("/"+gone.id), nil); r.str("status") != "file_deleted" || r.value("file") != nil {
		t.Errorf("share = %s", r.body)
	}
	owner.refused(404, "not_found", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "missing.txt"})
}

func TestShareNeedsReadAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	blind := in.keyClient(second(owner.key([]string{"shares.create"}, nil)))
	blind.refused(403, "permission_denied", "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
	in.keyClient(second(owner.key([]string{"shares.create", "object:read"}, nil))).
		want(201, "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
}

func form(t *testing.T, field, name, contentType, content string) (body []byte, header string) {
	t.Helper()
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	if err := writer.WriteField("note", "ignored"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {fmt.Sprintf(`form-data; name=%q; filename=%q`, field, name)}, "Content-Type": {contentType},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes(), "Content-Type: " + writer.FormDataContentType()
}

func TestShareXUploads(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	config := object{"name": "Desk", "expires_at": nil, "upload": object{"expires_in_seconds": 3600, "folder": "desk/shots"}}
	made := owner.want(201, "POST", owner.at("/sharex-config"), config, "Idempotency-Key: desk-config")
	owner.refused(409, "idempotency_secret_not_replayable", "POST", owner.at("/sharex-config"), config, "Idempotency-Key: desk-config")
	owner.refused(422, "validation_failed", "POST", owner.at("/sharex-config"), object{"name": "Desk", "expires_at": nil, "upload": object{"folder": "../up"}})
	if made.Header.Get("Content-Disposition") != "attachment; filename=parcel-files.sxcu" || made.str("Body") != "MultipartFormData" || made.str("FileFormName") != "file" || made.str("URL") != "{json:url}" {
		t.Errorf("configuration = %v %s", made.Header, made.body)
	}
	if parameters, ok := made.value("Parameters").(map[string]any); !ok || len(parameters) != 1 {
		t.Errorf("the file fixes more than what was chosen: %s", made.body)
	}
	target := made.str("RequestURL") + "?" + url.Values{"folder": {made.str("Parameters.folder")}}.Encode()
	token := strings.TrimPrefix(made.str("Headers.Authorization"), "Bearer ")
	sharex, visitor := in.keyClient(token), in.visitor()

	image, header := form(t, "file", "Bank statement.PNG", "image/png", "picture")
	r := sharex.want(201, "POST", target, image, header)
	if key := r.str("object.key"); !regexp.MustCompile(`^desk/shots/[a-z2-7]{12}\.png$`).MatchString(key) || strings.Contains(string(r.body), "Bank") {
		t.Errorf("random name = %s in %s", key, r.body)
	}
	if r.str("url") != r.str("share.url") || r.value("share.expires_at") == nil || r.str("share.created_by.type") != "api_key" || r.str("share.created_by.name") != "Desk" {
		t.Errorf("upload = %s", r.body)
	}
	if got := visitor.want(200, "GET", r.str("url")+"/raw", nil); string(got.body) != "picture" || got.Header.Get("Content-Type") != "image/png" {
		t.Errorf("shared image = %q %v", got.body, got.Header)
	}
	visitor.want(200, "GET", r.str("url"), nil, browser).mentions(`<meta property="og:image" content="`+r.str("share.file_url")+`">`, `<meta name="twitter:card" content="summary_large_image">`, `<img class="preview" src="`+r.str("share.file_url")+`"`)
	text, header := form(t, "file", "clipboard.txt", "text/plain", "<b>pasted</b>")
	visitor.want(200, "GET", sharex.want(201, "POST", target, text, header).str("url"), nil, browser).mentions("&lt;b&gt;pasted&lt;/b&gt;")

	uploads := owner.at("/shares")
	piped := sharex.want(201, "POST", uploads, "from a pipe", asForm, "Accept: text/plain")
	if address := string(piped.body); !strings.HasSuffix(address, "\n") || string(visitor.want(200, "GET", strings.TrimSpace(address)+"/raw", nil).body) != "from a pipe" {
		t.Errorf("piped = %q", address)
	}
	if r := sharex.want(201, "POST", uploads+"?naming=original&filename=notes.md", "# Notes"); r.str("object.key") != "notes.md" {
		t.Errorf("original name = %s", r.body)
	}
	sharex.refused(412, "object_exists", "POST", uploads+"?naming=original&filename=notes.md", "replaced")
	sharex.refused(412, "object_exists", "POST", uploads+"?naming=original&filename=secret.txt", "replaced")
	kept := sharex.want(201, "POST", uploads+"?visibility=members", "for members")
	if kept.value("share") != nil || kept.str("url") != appOrigin+"/"+owner.org+"/app/storage/files?object="+kept.str("object.key") {
		t.Errorf("upload for members = %s", kept.body)
	}
	guarded := sharex.want(201, "POST", uploads+"?max_downloads=1", "guarded", "X-Share-Password: "+secret)
	visitor.refused(403, "share_password_required", "GET", guarded.str("url")+"/raw", nil)
	if guarded.value("share.password_protected") != true || guarded.value("share.max_downloads") != 1.0 {
		t.Errorf("guarded = %s", guarded.body)
	}
	other, otherHeader := form(t, "upload", "a.txt", "text/plain", "x")
	for name, refused := range map[string]struct {
		target, header string
		body           any
	}{
		"no file field":     {uploads, otherHeader, other},
		"broken form":       {uploads, header, "nonsense"},
		"path as a name":    {uploads + "?naming=original&filename=..%2Fescape", asForm, "x"},
		"slash in a name":   {uploads + "?naming=original&filename=a%2Fb.txt", asForm, "x"},
		"folder above":      {uploads + "?folder=a%2F..%2F..", asForm, "x"},
		"folder from /":     {uploads + "?folder=%2Fetc", asForm, "x"},
		"folder with end /": {uploads + "?folder=a%2F", asForm, "x"},
		"long folder":       {uploads + "?folder=" + strings.Repeat("a", 513), asForm, "x"},
		"nameless binary":   {uploads, "Content-Type: image/png", "x"},
		"unknown option":    {uploads + "?visibility=everyone", asForm, "x"},
		"too short":         {uploads + "?expires_in_seconds=1", asForm, "x"},
		"members and timed": {uploads + "?visibility=members&max_downloads=1", asForm, "x"},
	} {
		if r := sharex.send("POST", refused.target, refused.body, refused.header); r.StatusCode != 422 && r.StatusCode != 400 {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	if logs := in.logs.String(); strings.Contains(logs, token) || strings.Contains(logs, strings.SplitN(token, "_", 3)[2]) || strings.Contains(logs, "Bank statement") {
		t.Error("the log contains the key or a file name")
	}
	if in.count(`SELECT count(*) FROM audit_events WHERE audit_events::text LIKE '%' || $1 || '%'`, token) != 0 {
		t.Error("the audit log contains the key")
	}
	if in.count(`SELECT count(*) FROM idempotency_keys WHERE position($1::bytea in response_body) > 0`, []byte(token)) != 0 {
		t.Error("a stored response contains the key")
	}
}

func TestShareXKeyOnlyAddsFilesToItsBucket(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	other := owner
	other.bucket = owner.want(201, "POST", "/orgs/"+owner.org+"/projects/"+owner.project+"/buckets", object{"name": "other", "visibility": "private"}).str("id")
	other.put("secret.txt", "other bucket")
	config := owner.want(201, "POST", owner.at("/sharex-config"), object{"name": "Desk", "expires_at": nil})
	sharex := in.keyClient(strings.TrimPrefix(config.str("Headers.Authorization"), "Bearer "))
	body := object{"name": "wide", "scopes": authz.BucketScopes, "bucket_id": owner.bucket, "expires_at": nil}
	created := owner.want(201, "POST", "/orgs/"+owner.org+"/api-keys", body)
	if created.str("api_key.bucket_id") != owner.bucket || created.str("api_key.project_id") != owner.project {
		t.Errorf("key = %s", created.body)
	}
	wide := in.keyClient(created.str("token"))
	untouched := in.fingerprint(owner.org)["objects"]
	for _, r := range tenantRoutes(in) {
		if r.SessionOnly {
			continue
		}
		for _, key := range []*client{sharex, wide} {
			key.refused(404, "not_found", r.Method, other.fill(r.Path), attack(other, r))
		}
		switch {
		case !strings.Contains(r.Path, "{bucket}"):
			sharex.refused(404, "not_found", r.Method, owner.fill(r.Path), attack(owner, r))
		case !r.Permissions.Has(authz.SharesCreate):
			sharex.refused(403, "permission_denied", r.Method, owner.fill(r.Path), attack(owner, r))
		}
	}
	if after := in.fingerprint(owner.org)["objects"]; after != untouched {
		t.Error("a key for one bucket changed something else")
	}
	for _, path := range []string{"/me", "/orgs"} {
		if r := sharex.refused(403, "bucket_key", "GET", path, nil); strings.Contains(string(r.body), owner.email) {
			t.Errorf("%s = %s", path, r.body)
		}
	}
	sharex.want(201, "POST", owner.at("/shares"), "fine")
	wide.want(200, "GET", owner.at("/objects/content?key=secret.txt"), nil)
	for _, scope := range authz.Scopes.Without(authz.BucketScopes) {
		body["scopes"] = authz.Set{scope}
		owner.refused(422, "validation_failed", "POST", "/orgs/"+owner.org+"/api-keys", body)
	}
	viewer := owner.join("vera", "viewer")
	viewer.refused(403, "permission_denied", "POST", owner.at("/sharex-config"), object{"name": "Desk", "expires_at": nil})
	in.exec(`DELETE FROM objects WHERE bucket_id = $1`, owner.bucket)
	in.exec(`UPDATE buckets SET used_bytes = 0, object_count = 0 WHERE id = $1`, owner.bucket)
	owner.want(204, "DELETE", owner.at("/multipart-uploads/"+owner.upload), nil)
	owner.want(204, "DELETE", owner.at(""), nil)
	sharex.refused(401, "invalid_api_key", "POST", owner.at("/shares"), "late")
}

func TestShareLinksCanBeReported(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	l := owner.link("a.txt", object{"password": secret})
	owner.want(204, "DELETE", owner.sharing("/"+l.id), nil)
	visitor := in.visitor()
	real := visitor.want(202, "POST", "/abuse-reports", complaint(l.url+"/raw?x=1"))
	unknown := visitor.want(202, "POST", "/abuse-reports", complaint(contentOrigin+"/s/aaaaaaaaaaaaaaaa"))
	var a, b map[string]any
	if json.Unmarshal(real.body, &a) != nil || json.Unmarshal(unknown.body, &b) != nil || !slices.Equal(slices.Sorted(maps.Keys(a)), slices.Sorted(maps.Keys(b))) {
		t.Errorf("answers differ: %s %s", real.body, unknown.body)
	}
	if r := visitor.submit(reportForm(l.url)); r.StatusCode != 202 {
		t.Errorf("form = %d %s", r.StatusCode, r.body)
	}
	visitor.refused(422, "validation_failed", "POST", "/abuse-reports", complaint(contentOrigin+"/s/nothing"))
	id := admin.onlyCase("?organization_id=" + owner.org)
	found := admin.want(200, "GET", moderated+"/cases/"+id, nil)
	if found.str("key") != "a.txt" || found.str("bucket_id") != owner.bucket || found.value("report_count") != 2.0 {
		t.Errorf("case = %s", found.body)
	}
	owner.want(200, "POST", owner.sharing("/"+l.id+"/restore"), nil)
	owner.want(200, "PATCH", owner.sharing("/"+l.id), object{"password": nil})
	visitor.want(200, "GET", l.url+"/raw", nil)
	admin.act(id, object{"action": "quarantine"})
	visitor.refused(404, "not_found", "GET", l.url+"/raw", nil)

	owner.put("b.txt", harmless)
	ended := owner.link("b.txt", nil)
	owner.want(204, "DELETE", owner.at("/objects?key=b.txt"), nil)
	owner.put("b.txt", "an innocent file")
	visitor.want(202, "POST", "/abuse-reports", complaint(ended.url))
	if in.count(`SELECT count(*) FROM moderation_cases WHERE object_key = 'b.txt'`) != 0 {
		t.Error("a report about an ended link opened a case about another file")
	}
}

func TestClosedFilesAnswerAlike(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, other := in.tenant("olive"), in.tenant("carl")
	owner.put("a.txt", harmless)
	other.put("a.txt", harmless)
	blocked, suspended, visitor := owner.link("a.txt", nil), other.link("a.txt", nil), in.visitor()
	in.exec(`UPDATE objects SET moderation_state = 'quarantined' WHERE bucket_id = $1`, owner.bucket)
	visitor.want(202, "POST", "/abuse-reports", complaint(suspended.url))
	admin.act(admin.onlyCase("?organization_id="+other.org), object{"action": "suspend_owner"})
	unknown := visitor.refused(404, "not_found", "GET", contentOrigin+"/s/aaaaaaaaaaaaaaaa", nil)
	for name, l := range map[string]link{"quarantined": blocked, "suspended": suspended} {
		for _, address := range l.addresses() {
			if r := visitor.refused(404, "not_found", "GET", address, nil); r.str("detail") != unknown.str("detail") {
				t.Errorf("%s says %q and an unknown link %q", name, r.str("detail"), unknown.str("detail"))
			}
		}
	}
	key := in.keyClient(second(owner.key([]string{"shares.create"}, nil)))
	for _, state := range []string{"quarantined", "flagged", "clean"} {
		in.exec(`UPDATE objects SET moderation_state = $1 WHERE bucket_id = $2`, state, owner.bucket)
		key.refused(412, "object_exists", "POST", owner.at("/shares?naming=original&filename=a.txt"), "x")
	}
}

func TestNamesCannotHideTheirEnding(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	const name = "invoice\u202efdp.exe"
	owner.put("a.txt", harmless, "Content-Type: application/pdf")
	in.exec(`UPDATE objects SET key = $1 WHERE bucket_id = $2`, name, owner.bucket)
	l, visitor := owner.link(name, nil), in.visitor()
	titled := owner.link(name, object{"embed": object{"title": "a\u2066b", "description": "c\u202dd"}})
	visitor.want(200, "GET", l.url, nil, browser).mentions("<h1>invoice\uFFFDfdp.exe</h1>", `og:title" content="invoice`+"\uFFFD"+`fdp.exe"`)
	for _, address := range []string{l.url, titled.url} {
		if body := string(visitor.want(200, "GET", address, nil, browser).body); strings.ContainsAny(body, "\u202e\u2066\u202d") {
			t.Errorf("the page can be reordered: %s", body)
		}
		if about := visitor.want(200, "GET", address+"/oembed", nil); strings.ContainsAny(about.str("title"), "\u202e\u2066") {
			t.Errorf("the preview can be reordered: %s", about.body)
		}
	}
	if header := visitor.want(200, "GET", l.url+"/download", nil).Header.Get("Content-Disposition"); strings.Contains(header, "%E2%80%AE") || !strings.Contains(header, "fdp.exe") {
		t.Errorf("Content-Disposition = %s", header)
	}
}

type slowly struct{ text string }

func (s *slowly) Read(p []byte) (int, error) {
	if s.text == "" {
		return 0, io.EOF
	}
	time.Sleep(time.Second)
	n := copy(p, s.text[:1])
	s.text = s.text[1:]
	return n, nil
}

func TestLinkLifetimeStartsAfterTheUpload(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	made := owner.want(201, "POST", owner.at("/shares?expires_in_seconds=60"), &slowly{"abc"})
	if in.count(`SELECT count(*) FROM share_links WHERE id = $1 AND expires_at - created_at > interval '59 seconds'`, made.str("share.id")) != 1 {
		t.Errorf("the upload used up the lifetime of its link: %s", made.body)
	}
}

func TestReportsFollowTheFileNotItsName(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, visitor := in.tenant("olive"), in.visitor()
	owner.put("a.txt", harmless)
	owner.put("b.txt", "an innocent file")
	l := owner.link("a.txt", nil)
	in.whileLocked(`SELECT 1 FROM buckets WHERE id = $1 FOR UPDATE`, []any{owner.bucket}, func() {
		if r := visitor.send("POST", "/abuse-reports", complaint(l.url)); r.StatusCode != 202 {
			t.Errorf("report = %d %s", r.StatusCode, r.body)
		}
	}, `WITH gone AS (DELETE FROM objects WHERE bucket_id = $1 AND key = 'a.txt' RETURNING id)
		UPDATE objects SET key = 'a.txt' WHERE bucket_id = $1 AND key = 'b.txt' AND EXISTS (SELECT 1 FROM gone)`, owner.bucket)
	if reports, blamed := in.count(`SELECT count(*) FROM abuse_reports`), in.count(`SELECT count(*) FROM moderation_cases WHERE object_id IS NOT NULL`); reports != 1 || blamed != 0 {
		t.Errorf("%d reports, %d cases about the new file with the old name", reports, blamed)
	}
}

func (in *instance) untilBlocked(statement string) {
	in.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); in.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock' AND strpos(query, $1) > 0`, statement) == 0; {
		if time.Now().After(deadline) {
			in.t.Fatalf("no %q waited for the lock", statement)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (in *instance) whileLocked(query string, args []any, request func(), then string, thenArgs ...any) {
	t := in.t
	t.Helper()
	tx, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	group.Go(request)
	in.untilBlocked("")
	if _, err := tx.Exec(t.Context(), then, thenArgs...); err != nil {
		t.Errorf("the request holds what the other side needs next: %v", err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Error(err)
	}
	group.Wait()
}

func TestPasswordChangeStopsADownloadThatIsStarting(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	l, visitor := owner.link("a.txt", object{"password": secret}), in.visitor()
	visitor.unlock(l, secret)
	in.whileLocked(`SELECT 1 FROM share_links WHERE id = $1 FOR UPDATE`, []any{l.id}, func() {
		if r := visitor.send("GET", l.url+"/raw", nil); r.StatusCode != 404 || strings.Contains(string(r.body), harmless) {
			t.Errorf("a download with the old password = %d %s", r.StatusCode, r.body)
		}
	}, `UPDATE share_links SET unlock_key = gen_random_uuid() WHERE id = $1`, l.id)
	visitor.refused(403, "share_password_required", "GET", l.url+"/raw", nil)
}

func TestLinksDoNotDeadlockWithTheirFile(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	lockBucket := `SELECT 1 FROM buckets WHERE id = $1 FOR UPDATE`
	in.whileLocked(lockBucket, []any{owner.bucket}, func() {
		if r := owner.send("POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"}); r.StatusCode != 201 {
			t.Errorf("link = %d %s", r.StatusCode, r.body)
		}
	}, `SELECT 1 FROM objects WHERE bucket_id = $1 FOR UPDATE NOWAIT`, owner.bucket)

	owner.set(true, object{"folder": "a"})
	in.whileLocked(lockBucket, []any{owner.bucket}, func() {
		if r := owner.send("PATCH", owner.settings(true), object{"default_bucket_id": owner.bucket}); r.StatusCode != 200 {
			t.Errorf("settings = %d %s", r.StatusCode, r.body)
		}
	}, `SELECT 1 FROM share_settings WHERE project_id = $1 FOR UPDATE NOWAIT`, owner.project)
}
