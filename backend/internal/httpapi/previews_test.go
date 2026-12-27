package httpapi_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	urlsigning "github.com/LunarLabsLLC/Parcel/backend/internal/signing"
)

const (
	previewSessions = contentOrigin + "/preview-session"
	previewCookie   = "__Host-parcel_preview"
)

func (c *client) startPreviews(list response) *http.Cookie {
	c.in.t.Helper()
	r := c.want(204, "POST", list.str("session.url"), list.str("session.token"), "Origin: "+appOrigin)
	return r.Cookies()[0]
}

func (tn tenant) preview(key string) string {
	tn.in.t.Helper()
	list := tn.want(200, "POST", tn.at("/previews"), object{"keys": []string{key}})
	tn.startPreviews(list)
	return list.str("data.0.url")
}

func TestPreviews(t *testing.T) {
	t.Parallel()
	in := start(t, byDefault)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("photo.png", "png", "Content-Type: image/png")
	owner.put("page.html", "<script>alert(1)</script>", "Content-Type: text/html")
	recorded := in.count(`SELECT count(*) FROM audit_events`)
	r := owner.want(200, "POST", owner.at("/previews"), object{"keys": []string{"photo.png", "page.html", "missing.png"}})
	if got := in.count(`SELECT count(*) FROM audit_events`); got != recorded {
		t.Errorf("previews wrote %d audit events", got-recorded)
	}
	if r.str("data.0.key") != "photo.png" || r.value("data.1.url") != nil || r.value("data.2.url") != nil {
		t.Errorf("previews = %s", r.body)
	}
	expires, err := time.Parse(time.RFC3339, r.str("expires_at"))
	if err != nil || time.Until(expires) > 15*time.Minute {
		t.Errorf("expires_at = %s", r.str("expires_at"))
	}
	link := r.str("data.0.url")
	owner.refused(403, "preview_session_required", "GET", link, nil)
	cookie := owner.startPreviews(r)
	if cookie.Name != previewCookie || !cookie.HttpOnly || cookie.Path != "/" || cookie.Domain != "" || !cookie.Expires.Equal(expires) {
		t.Errorf("cookie = %+v", cookie)
	}
	shown := owner.want(200, "GET", link, nil)
	h := shown.Header
	if string(shown.body) != "png" || !strings.HasPrefix(link, contentOrigin+"/c/") || !strings.HasPrefix(h.Get("Content-Disposition"), "inline") ||
		h.Get("Cache-Control") != "private, no-store" || h.Get("Cloudflare-CDN-Cache-Control") != "" || !strings.HasPrefix(h.Get("Content-Security-Policy"), "sandbox;") {
		t.Errorf("%s = %q %v", link, shown.body, h)
	}
	if part := owner.want(206, "GET", link, nil, "Range: bytes=1-1"); string(part.body) != "n" {
		t.Errorf("range = %q", part.body)
	}
	viewer, _, err := in.app.API.Signer.VerifyViewer(cookie.Value, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ended := in.app.API.Signer.Query(urlsigning.Claims{Method: "GET", BucketID: owner.bucket, Key: "photo.png", ExpiresAt: time.Now().Add(-time.Second), Viewer: viewer})
	owner.refused(403, "signature_expired", "GET", contentOrigin+"/c/"+owner.bucket+"/photo.png?"+ended.Encode(), nil, browser)
	owner.refused(404, "not_found", "GET", strings.Replace(link, contentOrigin, appOrigin, 1), nil)
	owner.refused(403, "preview_session_required", "GET", strings.Replace(link, "photo.png", "page.html", 1), nil)
	owner.put("photo.png", "<script>alert(1)</script>", "Content-Type: text/html")
	if r := owner.want(200, "GET", link, nil); !strings.HasPrefix(r.Header.Get("Content-Disposition"), "attachment") {
		t.Errorf("a file that became HTML is %s", r.Header.Get("Content-Disposition"))
	}
	for _, keys := range [][]string{{}, {"a", "../b"}, strings.Split(strings.Repeat("k,", 101), ",")} {
		owner.refused(422, "validation_failed", "POST", owner.at("/previews"), object{"keys": keys})
	}

	shared := start(t, "PARCEL_CONTENT_URL="+appOrigin)
	shared.firstAccount()
	other := shared.tenant("olive")
	other.refused(409, "content_origin_required", "POST", other.at("/previews"), object{"keys": []string{"photo.png"}})
	other.refused(404, "no_such_route", "POST", appOrigin+"/preview-session", "x")
	if other.want(200, "GET", "/auth/config", nil).value("content_origin") != nil {
		t.Error("a shared origin is announced as separate")
	}
}

func TestPreviewsBelongToOneSession(t *testing.T) {
	t.Parallel()
	in := start(t, byDefault)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("bob")
	colleague := tenant{client: owner.join("carl", "viewer"), org: owner.org, project: owner.project, bucket: owner.bucket}
	elsewhere := owner
	elsewhere.client = in.visitor()
	elsewhere.want(200, "POST", "/auth/login", object{"email": owner.email, "password": secret})
	for _, tn := range []tenant{owner, stranger} {
		tn.put("a.txt", harmless)
	}
	link := owner.preview("a.txt")
	const code = "preview_session_required"
	refused := func(situation string) {
		t.Helper()
		t.Log(situation)
		in.visitor().refused(403, code, "GET", link, nil)
		in.visitor().refused(403, code, "GET", link, nil, "Accept: text/html")
		for _, other := range []tenant{stranger, colleague, elsewhere} {
			other.want(200, "GET", other.preview("a.txt"), nil)
			other.refused(403, code, "GET", link, nil)
			other.want(403, "HEAD", link, nil)
		}
	}
	owner.want(200, "GET", link, nil)
	refused("while the owner is signed in")
	owner.want(200, "GET", link, nil)
	owner.refused(403, code, "GET", strings.Replace(link, owner.bucket, stranger.bucket, 1), nil)
	stranger.refused(404, "not_found", "POST", owner.at("/previews"), object{"keys": []string{"a.txt"}})

	owner.want(204, "POST", "/auth/logout", nil)
	target, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	if cookies := owner.http.Jar.Cookies(target); len(cookies) != 1 || cookies[0].Name != previewCookie {
		t.Fatalf("the browser must still hold the preview cookie, it has %v", cookies)
	}
	owner.refused(403, code, "GET", link, nil)
	refused("after the owner signed out")

	owner.want(200, "POST", "/auth/login", object{"email": owner.email, "password": secret})
	owner.want(200, "GET", owner.preview("a.txt"), nil)
	owner.refused(403, code, "GET", link, nil)

	revoked, removed := elsewhere.preview("a.txt"), colleague.preview("a.txt")
	elsewhere.want(200, "GET", revoked, nil)
	colleague.want(200, "GET", removed, nil)
	owner.want(204, "DELETE", "/me/sessions/"+owner.want(200, "GET", "/me/sessions", nil).str("data.1.id"), nil)
	elsewhere.refused(403, code, "GET", revoked, nil)
	in.exec(`DELETE FROM memberships WHERE user_id = $1`, colleague.userID)
	colleague.refused(404, "not_found", "GET", removed, nil)
}

func TestPreviewSessionStartsOnlyFromTheApp(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	list := owner.want(200, "POST", owner.at("/previews"), object{"keys": []string{"a.txt"}})
	token, fromApp := list.str("session.token"), "Origin: "+appOrigin
	if list.str("session.url") != previewSessions {
		t.Errorf("session = %s", list.body)
	}
	for _, r := range []response{
		owner.refused(403, "cross_origin_request", "POST", previewSessions, token),
		owner.refused(403, "cross_origin_request", "POST", previewSessions, token, "Origin: https://evil.test"),
		owner.refused(403, "cross_origin_request", "POST", previewSessions, token, "Origin: null"),
		owner.refused(403, "preview_session_required", "POST", previewSessions, "", fromApp),
		owner.refused(403, "preview_session_required", "POST", previewSessions, token+"x", fromApp),
		owner.refused(403, "preview_session_required", "POST", previewSessions, strings.Repeat("x", 1000), fromApp),
		owner.refused(405, "method_not_allowed", "GET", previewSessions, nil, fromApp),
		owner.refused(404, "no_such_route", "POST", appOrigin+"/preview-session", token, fromApp),
	} {
		if len(r.Cookies()) != 0 {
			t.Errorf("a refused request sets %v", r.Cookies())
		}
	}
	r := owner.want(204, "POST", previewSessions, token, fromApp)
	if h := r.Header; h.Get("Access-Control-Allow-Origin") != appOrigin || h.Get("Access-Control-Allow-Credentials") != "true" || h.Get("Cache-Control") != "no-store" {
		t.Errorf("headers = %v", h)
	}
	for origin, want := range map[string]string{
		contentOrigin:           previewCookie,
		"http://127.0.0.1:8080": "parcel_preview",
		"http://localhost:8080": "parcel_preview",
	} {
		in.boot("PARCEL_CONTENT_URL=" + origin)
		list := owner.want(200, "POST", owner.at("/previews"), object{"keys": []string{"a.txt"}})
		host := origin[strings.Index(origin, "//")+2:]
		r := owner.want(204, "POST", previewSessions, list.str("session.token"), fromApp, "Host: "+host)
		if cookie := r.Cookies()[0]; cookie.Name != want || !cookie.Secure || !cookie.HttpOnly || !cookie.Partitioned || cookie.SameSite != http.SameSiteNoneMode || cookie.Domain != "" || cookie.Path != "/" {
			t.Errorf("%s: cookie = %v", origin, r.Header["Set-Cookie"])
		}
	}
}
