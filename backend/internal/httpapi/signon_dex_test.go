package httpapi_test

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

const dexProvider = "5f0c1c52-6a8e-4d0b-9a56-0d1c8e2b7a11"

func followDex(t *testing.T, address string) *url.URL {
	t.Helper()
	var callback *url.URL
	browser := &http.Client{CheckRedirect: func(r *http.Request, _ []*http.Request) error {
		if strings.HasPrefix(r.URL.String(), appOrigin) {
			callback = r.URL
			return http.ErrUseLastResponse
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := browser.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if callback == nil {
		t.Fatalf("Dex stopped with %s at %s", res.Status, res.Request.URL.Path)
	}
	return callback
}

func TestSignInWithDex(t *testing.T) {
	t.Parallel()
	issuer := os.Getenv("PARCEL_TEST_OIDC_ISSUER")
	if issuer == "" {
		if testing.Short() {
			t.Skip("integration test")
		}
		t.Fatal("PARCEL_TEST_OIDC_ISSUER is not set; run with -short to skip integration tests")
	}
	origin, err := url.Parse(issuer)
	if err != nil {
		t.Fatal(err)
	}
	in := start(t, "PARCEL_OIDC_PRIVATE_ORIGINS="+origin.Scheme+"://"+origin.Host)
	admin := in.firstAccount()
	admin.want(201, "POST", identityProviders, object{
		"id": dexProvider, "name": "Dex", "kind": "oidc", "issuer": issuer, "client_id": openidtest.ClientID, "client_secret": openidtest.ClientSecret,
	})
	admin.want(200, "PATCH", identityProviders+"/"+dexProvider, object{"enabled": true})
	if r := admin.want(200, "POST", identityProviders+"/"+dexProvider+"/test", nil); strings.Join(r.items("checks", "result"), " ") != "passed passed passed" {
		t.Errorf("test = %s", r.body)
	}
	goes := func(c *client) string {
		address := c.want(200, "POST", "/auth/providers/"+dexProvider+"/start", object{}).str("authorization_url")
		c.arrives(followDex(t, address))
		return c.step()
	}
	first, again := in.visitor(), in.visitor()
	first.wantStep("connect", goes(first))
	created := first.want(201, "POST", "/auth/attempt/register", object{"name": "Kilgore"})
	if created.str("user.email") != "kilgore@kilgore.trout" {
		t.Errorf("account = %s", created.body)
	}
	again.wantStep("signed_in", goes(again))
	if again.signedInAs() != created.str("user.id") {
		t.Error("the second sign-in opened another account")
	}
	if n := in.count(`SELECT count(*) FROM sessions WHERE authenticated_at > now() - interval '1 minute'`); n != 1 {
		t.Error("Dex does not say when it checked the person, although Parcel asks for it")
	}
}
