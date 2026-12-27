package httpapi_test

import (
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/webapp"
)

func (in *instance) eventually(what string, done func() bool) {
	in.t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		if done() {
			return
		}
	}
	in.t.Fatalf("timed out: %s", what)
}

func TestUnknownHostsAreRefused(t *testing.T) {
	t.Parallel()
	visitor := start(t, "PARCEL_ALLOWED_HOSTS=parcel.internal").visitor()
	for _, host := range []string{"evil.test", "parcel.test.evil.test", "parcel.test:81", "127.0.0.1"} {
		visitor.refused(421, "unknown_host", "GET", appOrigin+"/api/v1/auth/config", nil, "Host: "+host)
	}
	for _, host := range []string{"PARCEL.test", "parcel.internal"} {
		visitor.want(200, "GET", "/auth/config", nil, "Host: "+host)
	}
	visitor.want(200, "GET", appOrigin+"/healthz", nil, "Host: 10.0.0.1:8080")
}

func TestReadinessFollowsDependencies(t *testing.T) {
	t.Parallel()
	in := start(t)
	visitor := in.visitor()
	visitor.want(200, "GET", appOrigin+"/readyz", nil)
	in.pool.Close()
	visitor.want(503, "GET", appOrigin+"/readyz", nil)
	visitor.want(200, "GET", appOrigin+"/healthz", nil)
}

func TestForwardedAddressIsOnlyTrustedFromProxies(t *testing.T) {
	t.Parallel()
	recorded := func(in *instance, header string) string {
		t.Helper()
		visitor := in.visitor()
		visitor.ip = header
		visitor.want(201, "POST", "/auth/register", object{"email": "a@example.test", "password": secret, "name": "A", "setup_token": setupToken})
		var ip string
		if err := in.pool.QueryRow(t.Context(), `SELECT host(ip) FROM audit_events ORDER BY created_at DESC LIMIT 1`).Scan(&ip); err != nil {
			t.Fatal(err)
		}
		return ip
	}
	if ip := recorded(start(t, "PARCEL_TRUSTED_PROXIES="), "198.51.100.7"); ip != "127.0.0.1" {
		t.Errorf("without trusted proxies the client chose its address: %s", ip)
	}
	if ip := recorded(start(t, "PARCEL_TRUSTED_PROXIES=127.0.0.0/8,10.0.0.0/8"), "6.6.6.6, 198.51.100.7, 10.1.2.3"); ip != "198.51.100.7" {
		t.Errorf("behind two proxies the address is %s", ip)
	}
}

func TestGeneralRateLimit(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_RATE_LIMIT_PER_SECOND=1")
	busy := in.visitor()
	limited := false
	for range 6 {
		limited = limited || busy.send("GET", "/auth/config", nil).StatusCode == 429
	}
	if !limited {
		t.Error("one address was never limited")
	}
	in.visitor().want(200, "GET", "/auth/config", nil)
}

func TestErrorsDoNotLeakInternals(t *testing.T) {
	t.Parallel()
	in := start(t)
	owner := in.firstAccount()
	in.exec(`ALTER TABLE organizations RENAME TO broken`)
	r := owner.refused(500, "internal_error", "GET", "/orgs", nil)
	if r.str("detail") != "Something went wrong on the server. Quote the request ID when you report this." || r.str("request_id") != r.Header.Get("X-Request-Id") {
		t.Errorf("problem = %s", r.body)
	}
}

func TestWebAppIsServedOnTheAppOriginOnly(t *testing.T) {
	t.Parallel()
	in := start(t)
	visitor := in.visitor()
	const browser = "Accept: text/html"
	visitor.refused(404, "no_such_route", "GET", appOrigin+"/login", nil, browser)
	var err error
	in.app.API.Web, err = webapp.New(fstest.MapFS{"index.html": {Data: []byte(`<meta property="csp-nonce" nonce="N">`)}}, contentOrigin)
	if err != nil {
		t.Fatal(err)
	}
	page := visitor.want(200, "GET", appOrigin+"/acme/website", nil, browser)
	policy := page.Header.Get("Content-Security-Policy")
	if !strings.Contains(policy, "script-src 'self' 'nonce-") || page.Header.Get("X-Content-Type-Options") != "nosniff" || page.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("page headers = %v", page.Header)
	}
	visitor.want(200, "GET", "/auth/config", nil, browser)
	visitor.refused(404, "no_such_route", "GET", "/nothing/here", nil, browser)
	visitor.refused(404, "no_such_route", "GET", appOrigin+"/login", nil)
	visitor.refused(404, "not_found", "GET", contentOrigin+"/login", nil, browser)
	visitor.refused(404, "not_found", "GET", appOrigin+"/c/x/y", nil, browser)
}
