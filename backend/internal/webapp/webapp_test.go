package webapp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/LunarLabsLLC/Parcel/backend/internal/webapp"
)

const index = `<head><meta property="csp-nonce" nonce="PLACEHOLDER"><script nonce="PLACEHOLDER">start()</script></head>`

func built(t *testing.T, contentOrigin string) *webapp.App {
	t.Helper()
	app, err := webapp.New(fstest.MapFS{
		"index.html":       {Data: []byte(index)},
		"favicon.svg":      {Data: []byte("<svg/>")},
		"_app/main-abc.js": {Data: []byte("start()")},
	}, contentOrigin)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func visit(app *webapp.App, method, path, accept string) (*httptest.ResponseRecorder, bool) {
	r := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	r.Header.Set("Accept", accept)
	w := httptest.NewRecorder()
	return w, app.Serve(w, r)
}

const browser = "text/html,application/xhtml+xml,*/*;q=0.8"

func TestPageGetsAFreshNonce(t *testing.T) {
	app := built(t, "https://content.test")
	seen := map[string]bool{}
	for _, path := range []string{"/", "/acme/website/storage", "/login", "/index.html"} {
		w, served := visit(app, http.MethodGet, path, browser)
		policy := w.Header().Get("Content-Security-Policy")
		match := regexp.MustCompile(`script-src 'self' 'nonce-([A-Z2-7]{26})'; style-src 'self' 'nonce-([A-Z2-7]{26})'`).FindStringSubmatch(policy)
		if !served || match == nil || match[1] != match[2] || seen[match[1]] {
			t.Fatalf("GET %s: served %v, policy %q", path, served, policy)
		}
		seen[match[1]] = true
		if want := strings.ReplaceAll(index, "PLACEHOLDER", match[1]); w.Body.String() != want {
			t.Errorf("GET %s = %s", path, w.Body)
		}
		if strings.Contains(policy, "unsafe") || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Cross-Origin-Opener-Policy") != "same-origin" {
			t.Errorf("GET %s headers = %v", path, w.Header())
		}
	}
}

func TestContentOriginInPolicy(t *testing.T) {
	isolated, _ := visit(built(t, "https://content.test"), http.MethodGet, "/", browser)
	if !strings.HasSuffix(isolated.Header().Get("Content-Security-Policy"), "img-src 'self' data: https://content.test; media-src https://content.test; frame-src https://content.test") {
		t.Errorf("isolated policy = %s", isolated.Header().Get("Content-Security-Policy"))
	}
	if policy := isolated.Header().Get("Content-Security-Policy"); !strings.Contains(policy, "connect-src 'self' https://content.test/preview-session;") {
		t.Errorf("isolated policy = %s", policy)
	}
	shared, _ := visit(built(t, ""), http.MethodGet, "/", browser)
	if policy := shared.Header().Get("Content-Security-Policy"); !strings.HasSuffix(policy, "img-src 'self' data:") || strings.Contains(policy, "frame-src") || !strings.Contains(policy, "connect-src 'self';") {
		t.Errorf("shared policy = %s", policy)
	}
}

func TestFilesAndFallback(t *testing.T) {
	app := built(t, "")
	for path, cache := range map[string]string{"/favicon.svg": "public, max-age=3600", "/_app/main-abc.js": "public, max-age=31536000, immutable"} {
		if w, served := visit(app, http.MethodGet, path, "*/*"); !served || w.Code != 200 || w.Header().Get("Cache-Control") != cache {
			t.Errorf("GET %s = %v %d %v", path, served, w.Code, w.Header())
		}
	}
	for _, refused := range [][3]string{
		{http.MethodGet, "/_app/gone-def.js", browser},
		{http.MethodGet, "/api/v2/anything", browser},
		{http.MethodGet, "/missing.png", "image/*"},
		{http.MethodGet, "/acme", "*/*"},
		{http.MethodPost, "/login", browser},
	} {
		if w, served := visit(app, refused[0], refused[1], refused[2]); served {
			t.Errorf("%s %s was served: %s", refused[0], refused[1], w.Body)
		}
	}
}

func TestMissingBuildAndMissingNonce(t *testing.T) {
	empty, err := webapp.New(fstest.MapFS{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, served := visit(empty, http.MethodGet, "/", browser); served {
		t.Error("a server without a web app served a page")
	}
	if _, err := webapp.New(fstest.MapFS{"index.html": {Data: []byte("<script>start()</script>")}}, ""); err == nil {
		t.Error("a build without a nonce was accepted")
	}
}
