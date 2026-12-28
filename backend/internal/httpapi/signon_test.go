package httpapi_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

const identityProviders = "/admin/authentication/providers"

type signInProvider struct {
	*openidtest.Provider
	in    *instance
	admin *client
	id    string
	name  string
}

func startWithProvider(t *testing.T, env ...string) (*instance, *client, signInProvider) {
	t.Helper()
	idp := openidtest.Start(t)
	in := start(t, append(env, "PARCEL_OIDC_PRIVATE_ORIGINS="+idp.Issuer)...)
	admin := in.firstAccount()
	return in, admin, admin.addProvider(idp, "Keycloak")
}

func (c *client) newProvider(idp *openidtest.Provider, name string) object {
	c.in.t.Helper()
	return object{
		"id": c.want(200, "GET", "/admin/authentication", nil).str("new_provider.id"), "name": name, "kind": "oidc", "issuer": idp.Issuer,
		"client_id": openidtest.ClientID, "client_secret": openidtest.ClientSecret,
	}
}

func (c *client) addProvider(idp *openidtest.Provider, name string) signInProvider {
	c.in.t.Helper()
	p := signInProvider{Provider: idp, in: c.in, admin: c, name: name}
	p.id = c.want(201, "POST", identityProviders, c.newProvider(idp, name)).str("id")
	c.want(200, "PATCH", identityProviders+"/"+p.id, object{"enabled": true})
	return p
}

func (p signInProvider) as(subject, email string, verified bool) signInProvider {
	p.SignInAs(openidtest.Claims{"sub": subject, "email": email, "email_verified": verified, "name": "Mira"})
	return p
}

func (p signInProvider) departs(c *client, invitation ...string) *url.URL {
	c.in.t.Helper()
	body := object{}
	if len(invitation) > 0 {
		body["invitation_token"] = invitation[0]
	}
	return p.Authorize(c.in.t, c.want(200, "POST", "/auth/providers/"+p.id+"/start", body).str("authorization_url"))
}

func (c *client) arrives(callback *url.URL, headers ...string) response {
	c.in.t.Helper()
	r := c.want(303, "GET", callback.String(), nil, headers...)
	if r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("Referrer-Policy") != "no-referrer" || len(r.body) != 0 {
		c.in.t.Errorf("the redirect has headers %v and body %q", r.Header, r.body)
	}
	return r
}

func (c *client) attempt() response {
	c.in.t.Helper()
	return c.want(200, "GET", "/auth/attempt", nil)
}

func (c *client) step() string {
	c.in.t.Helper()
	r := c.attempt()
	if reason := r.value("reason"); reason != nil {
		return r.str("step") + " " + reason.(string)
	}
	return r.str("step")
}

func (p signInProvider) signIn(c *client, invitation ...string) string {
	c.in.t.Helper()
	c.arrives(p.departs(c, invitation...))
	return c.step()
}

func (c *client) wantStep(want, got string) {
	c.in.t.Helper()
	if got != want {
		c.in.t.Fatalf("step = %s, want %s", got, want)
	}
}

func (p signInProvider) registers(name string) *client {
	p.in.t.Helper()
	c := p.in.visitor()
	c.email = name + "@provider.test"
	c.wantStep("connect", p.as("subject-"+name, c.email, true).signIn(c))
	c.userID = c.want(201, "POST", "/auth/attempt/register", object{"name": name}).str("user.id")
	return c
}

func (c *client) signedInAs() string {
	c.in.t.Helper()
	return c.want(200, "GET", "/me", nil).str("user.id")
}

func (c *client) attemptCookie() string {
	c.in.t.Helper()
	return c.cookie("parcel_sign_in")
}

func (c *client) cookie(name string) string {
	c.in.t.Helper()
	origin, err := url.Parse(c.in.env["PARCEL_PUBLIC_URL"])
	if err != nil {
		c.in.t.Fatal(err)
	}
	for _, cookie := range c.http.Jar.Cookies(origin) {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

func TestSignInWithAProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	if r := in.visitor().want(200, "GET", "/auth/config", nil); r.str("oidc_providers.0.id") != idp.id || r.str("oidc_providers.0.name") != "Keycloak" {
		t.Errorf("config = %s", r.body)
	}
	mira := in.visitor()
	callback := idp.as("subject-mira", "Mira@Provider.test", true).departs(mira)
	if r := mira.arrives(callback); r.Header.Get("Location") != "/login/continue" || r.Header.Get("Set-Cookie") == "" {
		t.Errorf("redirect = %v", r.Header)
	}
	r := mira.attempt()
	if r.str("step") != "connect" || r.str("reported.email") != "mira@provider.test" || r.str("reported.name") != "Mira" ||
		r.value("may_register") != true || r.str("provider.name") != "Keycloak" {
		t.Errorf("attempt = %s", r.body)
	}
	mira.refused(401, "unauthenticated", "GET", "/me", nil)
	r = mira.want(201, "POST", "/auth/attempt/register", object{"name": "Mira"})
	if r.str("user.email") != "mira@provider.test" || r.value("user.password_changed_at") != nil || r.value("user.instance_admin") != false {
		t.Errorf("account = %s", r.body)
	}
	id := r.str("user.id")
	if mira.attemptCookie() != "" || mira.step() != "signed_in" {
		t.Error("the sign-in did not end")
	}

	again := in.visitor()
	again.wantStep("signed_in", idp.signIn(again))
	if again.signedInAs() != id {
		t.Error("the second sign-in opened another account")
	}
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": "mira@provider.test", "password": secret})
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": "mira@provider.test", "password": ""})
	if n := in.count(`SELECT count(*) FROM audit_events WHERE actor_id = $1 AND action IN ('account.register', 'account.login')
		AND metadata ->> 'method' = 'provider' AND metadata ->> 'provider_id' = $2`, id, idp.id); n != 2 {
		t.Errorf("%d audit events name the provider, want 2", n)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE actor_id = $1 AND action = 'account.provider_connect'
		AND metadata ->> 'signed_in_as' = 'mira@provider.test'`, id); n != 1 {
		t.Errorf("%d audit events for the connection", n)
	}
	if n := in.count(`SELECT count(*) FROM sign_in_attempts`); n != 0 {
		t.Errorf("%d attempts are left", n)
	}
}

func TestProviderSecretsStayInside(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := in.visitor()
	r := mira.want(200, "POST", "/auth/providers/"+idp.id+"/start", object{})
	cookie := r.Cookies()[0]
	if cookie.Name != "parcel_sign_in" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Expires.IsZero() {
		t.Errorf("cookie = %+v", cookie)
	}
	if strings.Contains(string(r.body), cookie.Value) {
		t.Error("the authorization address carries the browser's secret")
	}
	callback := idp.Authorize(t, r.str("authorization_url"))
	mira.arrives(callback)
	next := mira.attemptCookie()
	if next == "" || next == cookie.Value {
		t.Error("the cookie does not change after the provider")
	}
	mira.want(201, "POST", "/auth/attempt/register", object{"name": "Mira"})
	idp.RefuseWith("invalid_client")
	in.visitor().wantStep("refused provider_failed", idp.signIn(in.visitor()))
	seen := in.logs.String() + string(admin.want(200, "GET", "/admin/authentication", nil).body) +
		string(admin.want(200, "GET", identityProviders+"/"+idp.id, nil).body) +
		in.text(`SELECT string_agg(e::text, ' ') FROM audit_events e`) + in.text(`SELECT string_agg(a::text, ' ') FROM sign_in_attempts a`)
	for name, private := range map[string]string{
		"client secret": openidtest.ClientSecret, "code": callback.Query().Get("code"), "state": callback.Query().Get("state"),
		"cookie": cookie.Value, "second cookie": next, "access token": "access-token-for-tests", "text of the provider": "text of the provider",
	} {
		if strings.Contains(seen, private) {
			t.Errorf("the %s is in a log, an answer or the audit log", name)
		}
	}
	if !strings.Contains(in.logs.String(), "invalid_client") {
		t.Error("the log does not say why a sign-in failed")
	}
	if in.count(`SELECT count(*) FROM identity_providers WHERE position($1 in encode(sealed_client_secret, 'escape')) > 0`, openidtest.ClientSecret) != 0 {
		t.Error("the client secret is stored in the clear")
	}
}

func TestSignInBelongsToTheBrowserThatBeganIt(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	attacker := idp.registers("attacker")

	callback := idp.as("subject-attacker", attacker.email, true).departs(attacker)
	fresh := in.visitor()
	fresh.arrives(callback)
	fresh.wantStep("none", fresh.step())
	fresh.refused(401, "unauthenticated", "GET", "/me", nil)

	victim := in.register("victim", nil)
	victim.arrives(callback)
	if victim.signedInAs() != victim.userID {
		t.Error("a link of the attacker changed who is signed in")
	}

	own := idp.departs(victim)
	victim.arrives(callback)
	if victim.signedInAs() != victim.userID || in.count(`SELECT count(*) FROM sign_in_attempts WHERE stage = 'provider'`) != 2 {
		t.Error("the answer of another browser was used")
	}
	forged := *callback
	query := forged.Query()
	query.Del("state")
	forged.RawQuery = query.Encode()
	victim.arrives(&forged)
	if victim.signedInAs() != victim.userID {
		t.Error("an answer without a state was used")
	}
	own.RawQuery = strings.Replace(own.RawQuery, "code="+own.Query().Get("code"), "code="+callback.Query().Get("code"), 1)
	victim.arrives(own)
	victim.wantStep("refused provider_failed", victim.step())
	if victim.signedInAs() != victim.userID {
		t.Error("a code of the attacker signed the victim in")
	}
}

func TestANewSignInEndsTheOldOne(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	mira := in.register("mira", nil)
	app := in.register("zoe", nil).setsUpApp()
	for name, starts := range map[string]func(*client){
		"a passkey":                 func(b *client) { b.challenge("/auth/passkey") },
		"a provider":                func(b *client) { idp.departs(b) },
		"a password":                func(b *client) { b.refused(401, "second_step_required", "POST", "/auth/login", app.credentials()) },
		"a password that is enough": func(b *client) { b.want(200, "POST", "/auth/login", mira.credentials()) },
		"a new account": func(b *client) {
			b.want(201, "POST", "/auth/register", object{"email": "next@example.test", "password": secret, "name": "Next"})
		},
	} {
		b := in.visitor()
		b.wantStep("connect", idp.as("subject-new", "new@provider.test", true).signIn(b))
		old := "Cookie: parcel_sign_in=" + b.attemptCookie()
		starts(b)
		if b.cookie("parcel_session") != "" && b.attemptCookie() != "" {
			t.Errorf("signing in with %s leaves the cookie of the old sign-in", name)
		}
		if r := in.visitor().send("POST", "/auth/attempt/connect", mira.credentials(), old); r.StatusCode != 409 || r.str("code") != "sign_in_stopped" {
			t.Errorf("after starting with %s = %d %s", name, r.StatusCode, r.body)
		}
	}
	if in.connected(mira.userID) != 0 {
		t.Error("a sign-in that was replaced connected a provider")
	}
}

func TestCallbackWorksOnce(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	idp.AcceptCodesAgain()
	browser, thief := in.visitor(), in.visitor()
	callback := idp.departs(browser)
	copied := "Cookie: parcel_sign_in=" + browser.attemptCookie()
	asked, answer := idp.pauses()
	var wg sync.WaitGroup
	wg.Go(func() { browser.arrives(callback) })
	<-asked
	during := thief.arrives(callback, copied)
	answer()
	wg.Wait()
	after := thief.arrives(callback, copied)
	if during.Header.Get("Set-Cookie") != "" || after.Header.Get("Set-Cookie") != "" {
		t.Error("a second use of the same answer opened a session")
	}
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
	if browser.signedInAs() != mira.userID || in.count(`SELECT count(*) FROM sessions WHERE user_id = $1`, mira.userID) != 2 {
		t.Error("the first use did not open exactly one session")
	}
}

func TestSignInsExpire(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	idp.registers("mira")
	expire := func() { in.exec(`UPDATE sign_in_attempts SET expires_at = now() - interval '1 second'`) }
	late := in.visitor()
	callback := idp.departs(late)
	expire()
	late.arrives(callback)
	late.wantStep("none", late.step())
	late.refused(401, "unauthenticated", "GET", "/me", nil)

	idp.as("subject-late", "late@provider.test", true)
	late.wantStep("connect", idp.signIn(late))
	expire()
	late.wantStep("none", late.step())
	late.refused(409, "sign_in_stopped", "POST", "/auth/attempt/register", object{"name": "Late"})
	late.refused(409, "sign_in_stopped", "POST", "/auth/attempt/connect", object{"email": "admin@example.test", "password": secret})
	running := in.visitor()
	idp.departs(running)
	in.app.Maintain(t.Context())
	if n := in.count(`SELECT count(*) FROM sign_in_attempts`); n != 1 {
		t.Errorf("%d attempts after the clean-up, want the running one", n)
	}
}

func TestAnswersOfAnotherProvider(t *testing.T) {
	t.Parallel()
	honest, evil := openidtest.Start(t), openidtest.Start(t)
	in := start(t, "PARCEL_OIDC_PRIVATE_ORIGINS="+honest.Issuer+","+evil.Issuer)
	admin := in.firstAccount()
	first, second := admin.addProvider(honest, "Honest"), admin.addProvider(evil, "Evil")
	victim := first.registers("victim")

	browser := in.visitor()
	callback := first.departs(browser)
	moved := *callback
	moved.Path = strings.Replace(moved.Path, first.id, second.id, 1)
	browser.arrives(&moved)
	browser.wantStep("none", browser.step())
	browser.refused(401, "unauthenticated", "GET", "/me", nil)
	query := callback.Query()
	query.Set("iss", evil.Issuer)
	callback.RawQuery = query.Encode()
	browser.arrives(callback)
	browser.wantStep("refused provider_failed", browser.step())

	thief := in.visitor()
	thief.wantStep("connect", second.as("subject-victim", victim.email, true).signIn(thief))
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestForgedTokensDoNotSignIn(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	for name, tamper := range map[string]func(openidtest.Claims){
		"audience": func(c openidtest.Claims) { c["aud"] = "another-client" },
		"issuer":   func(c openidtest.Claims) { c["iss"] = "https://attacker.test" },
		"nonce":    func(c openidtest.Claims) { c["nonce"] = "replayed" },
		"expiry":   func(c openidtest.Claims) { c["exp"] = 1 },
	} {
		idp.Tamper(tamper)
		browser := in.visitor()
		if step := idp.signIn(browser); step != "refused provider_failed" {
			t.Errorf("a forged %s = %s", name, step)
		}
		browser.refused(401, "unauthenticated", "GET", "/me", nil)
	}
	if n := in.count(`SELECT count(*) FROM sessions WHERE user_id = $1`, mira.userID); n != 1 {
		t.Errorf("%d sessions after forged tokens", n)
	}
}

func TestNullCharactersFromAProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	for claim, want := range map[string]string{"sub": "refused provider_failed", "email": "refused email_unverified", "name": "connect"} {
		idp.as("subject-mira", "mira@provider.test", true)
		idp.Tamper(func(c openidtest.Claims) { c[claim] = "mi\x00ra" })
		browser := in.visitor()
		browser.wantStep(want, idp.signIn(browser))
	}
}

func TestCancelledSignIn(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	browser := in.visitor()
	callback := idp.departs(browser)
	callback.RawQuery = url.Values{"error": {"access_denied"}, "state": {callback.Query().Get("state")}, "iss": {idp.Issuer}}.Encode()
	browser.arrives(callback)
	browser.wantStep("refused cancelled", browser.step())
	browser.wantStep("refused cancelled", browser.step())
	browser.want(204, "DELETE", "/auth/attempt", nil)
	browser.wantStep("none", browser.step())
	browser.want(204, "DELETE", "/auth/attempt", nil)
}

func TestProviderCookiesOverHTTPS(t *testing.T) {
	t.Parallel()
	idp := openidtest.Start(t)
	in := start(t, "PARCEL_OIDC_PRIVATE_ORIGINS="+idp.Issuer)
	p := in.firstAccount().addProvider(idp, "Keycloak")
	in.boot("PARCEL_PUBLIC_URL=https://parcel.test")
	const base = "https://parcel.test" + httpapi.Prefix
	r := in.visitor().want(200, "POST", base+"/auth/providers/"+p.id+"/start", object{})
	cookie := r.Cookies()[0]
	if cookie.Name != "__Host-parcel_sign_in" || !cookie.Secure || !cookie.HttpOnly || cookie.Path != "/" || cookie.Domain != "" {
		t.Errorf("https cookie = %+v", cookie)
	}
	if redirect := p.Authorize(t, r.str("authorization_url")); !strings.HasPrefix(redirect.String(), base+"/auth/providers/"+p.id+"/callback?") {
		t.Errorf("redirect address = %s", redirect)
	}
}

func TestProviderSignInIsLimited(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	in.visitor().limited("/auth/providers/"+idp.id+"/start", object{})
	oneAddress, answered := in.visitor(), 0
	for ; answered < 30; answered++ {
		email := fmt.Sprintf("person-%d@example.test", answered)
		if oneAddress.send("POST", "/auth/attempt/connect", object{"email": email, "password": secret}).StatusCode == http.StatusTooManyRequests {
			break
		}
	}
	if answered == 30 {
		t.Error("connecting many accounts from one address is not limited")
	}
	in.visitor().limited("/auth/attempt/register", object{"name": "Mira"})
	mira := in.register("mira", nil)
	mira.limited("/me/providers/"+idp.id+"/connect", nil)

	guessesUntilLimited := func() {
		for range 40 {
			browser := in.visitor()
			browser.wantStep("connect", idp.as("subject-guess", "guess@provider.test", true).signIn(browser))
			if browser.send("POST", "/auth/attempt/connect", object{"email": mira.email, "password": "wrong wrong wrong"}).StatusCode == http.StatusTooManyRequests {
				return
			}
		}
		t.Fatal("guessing one account's password from many addresses is not limited")
	}
	var r response
	for range 3 {
		guessesUntilLimited()
		if r = in.visitor().send("POST", "/auth/login", mira.credentials()); r.StatusCode != http.StatusOK {
			break
		}
	}
	r.is(429, "rate_limited")
}

func TestRegisteringReplacesTheSession(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	for name, register := range map[string]func(*client){
		"password": func(c *client) {
			c.want(201, "POST", "/auth/register", object{"email": "next@example.test", "password": secret, "name": "Next"})
		},
		"provider": func(c *client) {
			c.wantStep("connect", idp.as("subject-next", "next@provider.test", true).signIn(c))
			c.want(201, "POST", "/auth/attempt/register", object{"name": "Next"})
		},
	} {
		before := in.register("before-"+name, nil)
		old := "Cookie: parcel_session=" + before.cookie("parcel_session")
		in.visitor().want(200, "GET", "/me", nil, old)
		register(before)
		in.visitor().refused(401, "unauthenticated", "GET", "/me", nil, old)
		if before.signedInAs() == before.userID {
			t.Errorf("registering with a %s did not change who is signed in", name)
		}
	}
}

func TestARecentSignInAtAProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	at := func(when any) {
		idp.SignInAs(openidtest.Claims{"sub": "subject-mira", "email": mira.email, "email_verified": true, "auth_time": when})
	}
	ago := func(d time.Duration) int64 { return time.Now().Add(-d).Unix() }
	asks := func(c *client) string {
		address, err := url.Parse(c.want(200, "POST", "/auth/providers/"+idp.id+"/start", object{}).str("authorization_url"))
		if err != nil {
			t.Fatal(err)
		}
		return address.Query().Get("max_age") + " " + address.Query().Get("claims")
	}
	const administration = "/admin/authentication"
	const essential = ` {"id_token":{"auth_time":{"essential":true}}}`

	unaware := in.visitor()
	unaware.wantStep("signed_in", idp.signIn(unaware))
	unaware.want(200, "GET", administration, nil)

	at(ago(2 * time.Hour))
	browser := in.visitor()
	if got := asks(browser); got != "31536000"+essential {
		t.Errorf("a first sign-in asks for %s", got)
	}
	browser.wantStep("signed_in", idp.signIn(browser))
	browser.refused(403, "recent_sign_in_required", "GET", administration, nil)
	browser.refused(403, "recent_sign_in_required", "POST", "/me/password", object{"new_password": secret})
	browser.want(200, "GET", "/me", nil)

	if got := asks(browser); got != "60"+essential {
		t.Errorf("a repeated sign-in asks for %s", got)
	}
	browser.wantStep("refused sign_in_not_recent", idp.signIn(browser))
	browser.refused(403, "recent_sign_in_required", "GET", administration, nil)
	if browser.signedInAs() != mira.userID {
		t.Error("the session ended although nobody signed in")
	}
	at(ago(time.Minute))
	browser.wantStep("signed_in", idp.signIn(browser))
	browser.want(200, "GET", administration, nil)
	at(ago(2 * time.Hour))
	browser.wantStep("refused sign_in_not_recent", idp.signIn(browser))
	browser.want(200, "GET", administration, nil)

	for name, when := range map[string]any{"text": "just now", "the past": 0, "a negative number": -5, "too much": 1e300} {
		at(when)
		other := in.visitor()
		other.wantStep("signed_in", idp.signIn(other))
		other.refused(403, "recent_sign_in_required", "GET", administration, nil)
		if t.Failed() {
			t.Fatalf("auth_time is %s", name)
		}
	}
	at(ago(-48 * time.Hour))
	early := in.visitor()
	early.wantStep("signed_in", idp.signIn(early))
	if n := in.count(`SELECT count(*) FROM sessions WHERE authenticated_at > now()`); n != 0 {
		t.Error("a time in the future makes a sign-in recent for longer")
	}
	idp.SignInAs(openidtest.Claims{"sub": "subject-mira", "email": mira.email, "email_verified": true})
	silent := in.visitor()
	silent.wantStep("signed_in", idp.signIn(silent))
	silent.refused(403, "recent_sign_in_required", "GET", administration, nil)
	silent.wantStep("refused sign_in_not_recent", idp.signIn(silent))
	silent.refused(403, "recent_sign_in_required", "GET", administration, nil)
	at(ago(time.Minute))
	silent.wantStep("signed_in", idp.signIn(silent))
	silent.want(200, "GET", administration, nil)
}

func TestAnAccountFromASilentSignIn(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	checked := func(name string, ago time.Duration) {
		idp.SignInAs(openidtest.Claims{
			"sub": "subject-" + name, "email": name + "@provider.test", "email_verified": true, "auth_time": time.Now().Add(-ago).Unix(),
		})
	}
	stranger := in.visitor()
	checked("mira", 5*time.Hour)
	stranger.wantStep("connect", idp.signIn(stranger))
	mira := stranger.want(201, "POST", "/auth/attempt/register", object{"name": "Mira"}).str("user.id")
	stranger.refused(403, "recent_sign_in_required", "POST", "/me/password", object{"new_password": secret})
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira)
	stranger.refused(403, "recent_sign_in_required", "GET", "/admin/authentication", nil)

	checked("mira", time.Minute)
	stranger.wantStep("signed_in", idp.signIn(stranger))
	stranger.want(204, "POST", "/me/password", object{"new_password": secret})

	olive, browser := in.register("olive", nil), in.visitor()
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, olive.userID)
	checked("olive", 5*time.Hour)
	browser.wantStep("connect", idp.signIn(browser))
	browser.want(200, "POST", "/auth/attempt/connect", object{"email": olive.email, "password": secret})
	browser.want(200, "GET", "/admin/authentication", nil)
}
