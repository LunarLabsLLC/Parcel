package httpapi_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func (tn tenant) presign(fields object) response {
	tn.in.t.Helper()
	body := object{"method": "GET", "key": "a.txt", "expires_in_seconds": 600}
	for k, v := range fields {
		body[k] = v
	}
	return tn.want(200, "POST", tn.at("/presign"), body)
}

func TestSignedDownloads(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "private text")
	owner.put("b & c?.txt", "odd name")
	visitor := in.visitor()
	bare := contentOrigin + "/c/" + owner.bucket + "/a.txt"
	visitor.refused(404, "not_found", "GET", bare, nil)

	link := owner.presign(nil).str("url")
	got := visitor.want(200, "GET", link, nil)
	if string(got.body) != "private text" || got.Header.Get("Cache-Control") != "private, no-store" {
		t.Errorf("signed download = %q %v", got.body, got.Header)
	}
	visitor.want(200, "HEAD", link, nil)
	if odd := visitor.want(200, "GET", owner.presign(object{"key": "b & c?.txt"}).str("url"), nil); string(odd.body) != "odd name" {
		t.Errorf("odd key = %q", odd.body)
	}

	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	tamper := func(change func(u *url.URL, q url.Values)) string {
		u, q := *parsed, parsed.Query()
		change(&u, q)
		u.RawQuery = q.Encode()
		return u.String()
	}
	later := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
	for name, forged := range map[string]string{
		"later expiry":    tamper(func(_ *url.URL, q url.Values) { q.Set("expires", later) }),
		"other key":       tamper(func(u *url.URL, _ url.Values) { u.Path = strings.Replace(u.Path, "a.txt", "b & c?.txt", 1) }),
		"empty signature": tamper(func(_ *url.URL, q url.Values) { q.Set("signature", "") }),
		"no expiry":       tamper(func(_ *url.URL, q url.Values) { q.Del("expires") }),
		"added size":      tamper(func(_ *url.URL, q url.Values) { q.Set("max", "1") }),
	} {
		if r := visitor.send("GET", forged, nil); r.StatusCode != 403 {
			t.Errorf("%s = %d: %s", name, r.StatusCode, r.body)
		}
	}
	visitor.refused(403, "signature_invalid", "PUT", link, "overwrite")

	short := owner.presign(object{"expires_in_seconds": 1}).str("url")
	in.eventually("the link expires", func() bool { return visitor.send("GET", short, nil).StatusCode == 403 })
	visitor.refused(403, "signature_expired", "GET", short, nil)
	for _, seconds := range []int{0, -1, 604801} {
		owner.refused(422, "validation_failed", "POST", owner.at("/presign"), object{"method": "GET", "key": "a.txt", "expires_in_seconds": seconds})
	}
}

func TestSignedUploads(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	visitor := in.visitor()
	r := owner.presign(object{"method": "PUT", "key": "in/shot.png", "content_type": "image/png", "max_size_bytes": 10})
	link := r.str("url")
	if r.str("headers.Content-Type") != "image/png" {
		t.Errorf("headers = %s", r.body)
	}
	visitor.refused(403, "signature_invalid", "GET", link, nil)
	visitor.refused(403, "content_type_mismatch", "PUT", link, "<html>", "Content-Type: text/html")
	visitor.refused(413, "upload_too_large", "PUT", link, "eleven byte", "Content-Type: image/png")
	visitor.refused(403, "signature_required", "PUT", contentOrigin+"/c/"+owner.bucket+"/in/shot.png", "x")
	visitor.want(201, "PUT", link, "0123456789", "Content-Type: image/png")
	if got := owner.want(200, "GET", owner.at("/objects/metadata?key=in/shot.png"), nil); got.str("content_type") != "image/png" {
		t.Errorf("object = %s", got.body)
	}
	event := owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?action=object.upload", nil)
	if event.str("data.0.actor.type") != "signed_url" {
		t.Errorf("actor = %s", event.body)
	}
}

func TestSigningKeyRotation(t *testing.T) {
	t.Parallel()
	before := start(t)
	before.firstAccount()
	owner := before.tenant("olive")
	owner.put("a.txt", "x")
	link := owner.presign(object{"expires_in_seconds": 3600}).str("url")
	query := link[strings.Index(link, "?"):]
	for name, tc := range map[string]struct {
		previous string
		want     int
	}{"kept": {strings.Repeat("k", 32), 404}, "dropped": {strings.Repeat("z", 32), 403}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			after := start(t, "PARCEL_SECRET_KEY="+strings.Repeat("n", 32), "PARCEL_SECRET_KEY_PREVIOUS="+tc.previous)
			if r := after.visitor().send("GET", contentOrigin+"/c/"+owner.bucket+"/a.txt"+query, nil); r.StatusCode != tc.want {
				t.Errorf("link signed with the old key = %d, want %d: %s", r.StatusCode, tc.want, r.body)
			}
		})
	}
}

func TestPublicContentIsIsolatedFromTheApp(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.want(200, "PATCH", owner.at(""), object{"visibility": "public"})
	owner.put("page.html", "<script>alert(1)</script>")
	owner.put("logo.svg", "<svg/>", "Content-Type: image/svg+xml")
	owner.put("cached.txt", "text")
	owner.want(200, "PATCH", owner.at("/objects/metadata?key=cached.txt"), object{"cache_control": "public, max-age=31536000, immutable"})
	base := contentOrigin + "/c/" + owner.bucket + "/"
	visitor := in.visitor()

	for name, disposition := range map[string]string{"page.html": "attachment", "logo.svg": "inline", "cached.txt": "inline"} {
		r := visitor.want(200, "GET", base+name, nil)
		if !strings.HasPrefix(r.Header.Get("Content-Disposition"), disposition) || !strings.HasPrefix(r.Header.Get("Content-Security-Policy"), "sandbox;") || r.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s headers = %v", name, r.Header)
		}
	}
	if got := visitor.want(200, "GET", base+"cached.txt", nil).Header.Get("Cache-Control"); got != "public, max-age=31536000, immutable" {
		t.Errorf("Cache-Control = %s", got)
	}
	owner.refused(404, "not_found", "GET", appOrigin+"/c/"+owner.bucket+"/page.html", nil)
	owner.refused(404, "not_found", "GET", contentOrigin+"/api/v1/me", nil)
	if owner.want(200, "GET", base+"page.html", nil).Header.Get("Set-Cookie") != "" {
		t.Error("the content origin sets cookies")
	}
	if preflight := visitor.want(204, "OPTIONS", base+"page.html", nil); preflight.Header.Get("Access-Control-Allow-Credentials") != "" || preflight.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("preflight = %v", preflight.Header)
	}
	visitor.refused(405, "method_not_allowed", "DELETE", base+"page.html", nil)
	visitor.refused(404, "not_found", "GET", base+"missing.txt", nil)
	visitor.refused(404, "not_found", "GET", contentOrigin+"/c/not-a-bucket/x", nil)

	owner.want(200, "PATCH", owner.at(""), object{"visibility": "private"})
	visitor.refused(404, "not_found", "GET", base+"cached.txt", nil)
}

func TestSharedOriginNeverRendersUploads(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_CONTENT_URL="+appOrigin)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("photo.png", "png")
	r := in.visitor().want(200, "GET", owner.presign(object{"key": "photo.png"}).str("url"), nil)
	if !strings.HasPrefix(r.Header.Get("Content-Disposition"), "attachment") || !strings.HasPrefix(r.Header.Get("Content-Security-Policy"), "sandbox;") {
		t.Errorf("headers = %v", r.Header)
	}
}
