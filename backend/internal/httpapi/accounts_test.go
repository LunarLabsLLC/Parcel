package httpapi_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestFirstAccountNeedsSetupToken(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_REGISTRATION=invite_only")
	visitor := in.visitor()
	if mode := visitor.want(200, "GET", "/auth/config", nil).str("registration"); mode != "setup" {
		t.Errorf("registration = %s before setup", mode)
	}
	account := object{"email": "first@example.test", "password": secret, "name": "First"}
	visitor.refused(403, "setup_token_invalid", "POST", "/auth/register", account)
	account["setup_token"] = "wrong-setup-token"
	visitor.refused(403, "setup_token_invalid", "POST", "/auth/register", account)
	account["setup_token"] = setupToken
	if admin := visitor.want(201, "POST", "/auth/register", account).value("user.instance_admin"); admin != true {
		t.Errorf("first account instance_admin = %v", admin)
	}
	if mode := in.visitor().want(200, "GET", "/auth/config", nil).str("registration"); mode != "invite_only" {
		t.Errorf("registration = %s after setup", mode)
	}
	account["email"] = "second@example.test"
	in.visitor().refused(403, "registration_closed", "POST", "/auth/register", account)
	delete(account, "setup_token")
	in.visitor().refused(403, "registration_closed", "POST", "/auth/register", account)
}

func TestOnlyOneFirstAccount(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_REGISTRATION=invite_only")
	var wg sync.WaitGroup
	statuses := make([]int, 5)
	for i := range statuses {
		visitor := in.visitor()
		wg.Go(func() {
			statuses[i] = visitor.send("POST", "/auth/register", object{
				"email": strings.Repeat("x", i+1) + "@example.test", "password": secret, "name": "Racer", "setup_token": setupToken,
			}).StatusCode
		})
	}
	wg.Wait()
	created := 0
	for _, status := range statuses {
		if status == http.StatusCreated {
			created++
		}
	}
	if created != 1 || in.count(`SELECT count(*) FROM users`) != 1 {
		t.Errorf("statuses %v, %d users, want exactly one account", statuses, in.count(`SELECT count(*) FROM users`))
	}
}

func TestRegistrationValidation(t *testing.T) {
	t.Parallel()
	in := start(t)
	first := in.firstAccount()
	in.visitor().refused(409, "email_taken", "POST", "/auth/register", object{"email": "ADMIN@example.test ", "password": secret, "name": "Again"})
	for name, change := range map[string]object{
		"short password": {"password": "short"},
		"no at sign":     {"email": "nobody"},
		"blank name":     {"name": "  "},
		"null in name":   {"name": "a\x00b"},
	} {
		body := object{"email": "new@example.test", "password": secret, "name": "New"}
		for k, v := range change {
			body[k] = v
		}
		if r := in.visitor().send("POST", "/auth/register", body); r.StatusCode != 422 {
			t.Errorf("%s = %d: %s", name, r.StatusCode, r.body)
		}
	}
	in.visitor().refused(400, "malformed_json", "POST", "/auth/register", object{"email": "a@example.test", "password": secret, "name": "A", "instance_admin": true})
	in.visitor().refused(415, "unsupported_media_type", "POST", "/auth/register", `{"email":"a@example.test"}`)
	if n := in.count(`SELECT count(*) FROM users`); n != 1 {
		t.Errorf("%d users after refused registrations", n)
	}
	if first.want(200, "GET", "/me", nil).str("user.email") != "admin@example.test" {
		t.Error("the first account changed")
	}
}

func TestSessionLifecycle(t *testing.T) {
	t.Parallel()
	in := start(t)
	first := in.firstAccount()
	laptop, phone := in.visitor(), in.visitor()
	login := object{"email": "Admin@Example.test", "password": secret}
	r := laptop.want(200, "POST", "/auth/login", login)
	cookie := r.Cookies()[0]
	if cookie.Name != "parcel_session" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Secure {
		t.Errorf("http cookie = %+v", cookie)
	}
	if strings.Contains(string(r.body), cookie.Value) || strings.Contains(in.logs.String(), cookie.Value) {
		t.Error("the session token leaked into a body or a log")
	}
	if in.count(`SELECT count(*) FROM sessions WHERE token_hash = $1`, []byte(cookie.Value)) != 0 {
		t.Error("the session token is stored in the clear")
	}
	phone.want(200, "POST", "/auth/login", login)
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": "admin@example.test", "password": "wrong wrong wrong"})
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": "ghost@example.test", "password": secret})

	sessions := laptop.want(200, "GET", "/me/sessions", nil)
	if n := len(sessions.items("data", "id")); n != 3 {
		t.Fatalf("%d sessions, want 3", n)
	}
	for i, id := range sessions.items("data", "id") {
		if sessions.value("data."+string(rune('0'+i))+".current") == true {
			continue
		}
		laptop.want(204, "DELETE", "/me/sessions/"+id, nil)
	}
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	first.refused(401, "unauthenticated", "GET", "/me", nil)
	laptop.want(204, "POST", "/auth/logout", object{})
	laptop.refused(401, "unauthenticated", "GET", "/me", nil)
	in.visitor().refused(401, "unauthenticated", "GET", "/me", nil, "Cookie: parcel_session="+cookie.Value)
}

func TestSessionsOfOthersCannotBeEnded(t *testing.T) {
	t.Parallel()
	in := start(t)
	alice := in.firstAccount()
	bob := in.register("bob", nil)
	id := alice.want(200, "GET", "/me/sessions", nil).str("data.0.id")
	bob.send("DELETE", "/me/sessions/"+id, nil)
	alice.want(200, "GET", "/me", nil)
	bob.refused(404, "not_found", "DELETE", "/me/sessions/not-a-uuid", nil)
}

func TestExpiredAndDisabledAccountsAreSignedOut(t *testing.T) {
	t.Parallel()
	in := start(t)
	idle, old, disabled := in.firstAccount(), in.register("old", nil), in.register("disabled", nil)
	in.exec(`UPDATE sessions SET last_seen_at = now() - interval '8 days' WHERE user_id = $1`, idle.userID)
	in.exec(`UPDATE sessions SET expires_at = now() - interval '1 second' WHERE user_id = $1`, old.userID)
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, disabled.userID)
	for _, c := range []*client{idle, old, disabled} {
		c.refused(401, "unauthenticated", "GET", "/me", nil)
	}
	if r := in.visitor().refused(403, "account_disabled", "POST", "/auth/login", object{"email": disabled.email, "password": secret}); strings.Contains(string(r.body), "notice") {
		t.Errorf("an account without a suspension has a notice: %s", r.body)
	}
	in.app.Maintain(t.Context())
	if n := in.count(`SELECT count(*) FROM sessions WHERE user_id = ANY ($1::uuid[])`, []string{idle.userID, old.userID}); n != 0 {
		t.Errorf("%d expired sessions are still stored", n)
	}
}

func TestPasswordChangeEndsOtherSessions(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	here, elsewhere := in.visitor(), in.visitor()
	login := object{"email": "admin@example.test", "password": secret}
	here.want(200, "POST", "/auth/login", login)
	elsewhere.want(200, "POST", "/auth/login", login)
	here.refused(422, "validation_failed", "POST", "/me/password", object{"current_password": "not the password", "new_password": "a brand new secret"})
	here.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": "a brand new secret"})
	here.want(200, "GET", "/me", nil)
	elsewhere.refused(401, "unauthenticated", "GET", "/me", nil)
	elsewhere.refused(401, "invalid_credentials", "POST", "/auth/login", login)
	login["password"] = "a brand new secret"
	elsewhere.want(200, "POST", "/auth/login", login)
	if name := here.want(200, "PATCH", "/me", object{"name": " Luna "}).str("name"); name != "Luna" {
		t.Errorf("name = %q", name)
	}
}

func TestAStolenSessionCannotGuessThePassword(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	thief, tried := mira.signsIn(), 0
	for ; tried < 30; tried++ {
		thief.ip = in.visitor().ip
		r := thief.send("POST", "/me/password", object{"current_password": wrongSecret, "new_password": newSecret})
		if r.StatusCode == http.StatusTooManyRequests {
			break
		}
	}
	if tried < 10 || tried == 30 {
		t.Errorf("a session was limited after %d wrong passwords", tried)
	}
	mira.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": newSecret})
}

func TestCredentialGuessingIsSlowedDown(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	guesser := in.visitor()
	guess := object{"email": "ghost@example.test", "password": "wrong wrong wrong"}
	attempts := 0
	for ; attempts < 30; attempts++ {
		r := guesser.send("POST", "/auth/login", guess)
		if r.StatusCode == http.StatusTooManyRequests {
			if r.Header.Get("Retry-After") == "" {
				t.Error("no Retry-After header")
			}
			break
		}
	}
	if attempts < 10 || attempts == 30 {
		t.Errorf("guessing was limited after %d attempts", attempts)
	}
	var r response
	for range 3 {
		if r = in.visitor().send("POST", "/auth/login", guess); r.StatusCode == http.StatusTooManyRequests {
			break
		}
		guesser.limited("/auth/login", guess)
	}
	r.is(429, "rate_limited")
	in.visitor().want(200, "POST", "/auth/login", object{"email": "admin@example.test", "password": secret})
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	t.Parallel()
	in := start(t)
	owner := in.firstAccount()
	org := object{"name": "Forged", "slug": "forged"}
	owner.refused(403, "cross_origin_request", "POST", "/orgs", org, "Sec-Fetch-Site: cross-site", "Origin: https://evil.test")
	owner.refused(403, "cross_origin_request", "POST", "/orgs", org, "Origin: https://evil.test")
	owner.refused(403, "cross_origin_request", "POST", "/orgs", org, "Sec-Fetch-Site: same-site", "Origin: "+contentOrigin)
	in.visitor().refused(403, "cross_origin_request", "POST", "/auth/login", object{"email": "a@example.test", "password": secret}, "Origin: https://evil.test")
	owner.want(200, "GET", "/orgs", nil, "Sec-Fetch-Site: cross-site")
	owner.want(201, "POST", "/orgs", org, "Sec-Fetch-Site: same-origin", "Origin: "+appOrigin)
}

func TestSecureCookieOnHTTPS(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_PUBLIC_URL=https://parcel.test")
	r := in.visitor().want(201, "POST", "/auth/register", object{"email": "a@example.test", "password": secret, "name": "A", "setup_token": setupToken})
	for i, name := range []string{"__Host-parcel_session", "__Host-parcel_device"} {
		if cookie := r.Cookies()[i]; cookie.Name != name || !cookie.Secure || !cookie.HttpOnly || cookie.Path != "/" || cookie.Domain != "" {
			t.Errorf("https cookie = %+v", cookie)
		}
	}
}

func TestDisabledAccountIsToldOnlyAfterTheRightPassword(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	second := owner
	second.org = owner.want(201, "POST", "/orgs", object{"name": "Second", "slug": "second"}).str("id")
	second.project = owner.want(201, "POST", "/orgs/"+second.org+"/projects", object{"name": "App", "slug": "app"}).str("id")
	second.bucket = owner.want(201, "POST", "/orgs/"+second.org+"/projects/"+second.project+"/buckets", object{"name": "files", "visibility": "private"}).str("id")
	for i, tn := range []tenant{owner, second} {
		tn.put("a.txt", harmless)
		in.report(tn.publicURL("a.txt"), []string{"other", "illegal"}[i])
	}
	first, later := admin.onlyCase("?category=other"), admin.onlyCase("?category=illegal")
	admin.act(first, object{"action": "suspend_owner", "disable_accounts": true, "note": "internal reasoning", "owner_notice": "Write to us."})
	login := object{"email": owner.email, "password": secret}

	told := in.visitor().refused(403, "account_disabled", "POST", "/auth/login", login)
	if told.str("notice") != "Write to us." || len(told.Cookies()) != 0 || strings.Contains(string(told.body), "internal") {
		t.Errorf("answer = %v %s", told.Header, told.body)
	}
	wrong := in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": owner.email, "password": "not the password"})
	unknown := in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": "nobody@example.test", "password": "not the password"})
	if a, b := wrong.str("request_id"), unknown.str("request_id"); strings.ReplaceAll(string(wrong.body), a, "") != strings.ReplaceAll(string(unknown.body), b, "") {
		t.Errorf("a wrong password tells that the account exists: %s %s", wrong.body, unknown.body)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'account.login' AND actor_id = $1`, owner.userID); n != 0 {
		t.Errorf("%d refused sign-ins were recorded as sign-ins", n)
	}

	admin.act(later, object{"action": "suspend_owner", "disable_accounts": true})
	if r := in.visitor().refused(403, "account_disabled", "POST", "/auth/login", login); r.str("notice") != "Write to us." {
		t.Errorf("a suspension without a notice hides the older one: %s", r.body)
	}
	admin.want(204, "DELETE", admin.suspension(owner.org), nil)
	if r := in.visitor().refused(403, "account_disabled", "POST", "/auth/login", login); strings.Contains(string(r.body), "notice") {
		t.Errorf("the notice of a lifted suspension is still shown: %s", r.body)
	}
	admin.want(204, "DELETE", admin.suspension(second.org), nil)
	in.visitor().want(200, "POST", "/auth/login", login)
}

func TestAdministrationNeedsARecentSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, member := in.firstAccount(), in.register("olive", nil)
	admin.want(200, "GET", moderated+"/summary", nil)
	in.exec(`UPDATE sessions SET created_at = now() - interval '61 minutes'`)
	for _, r := range adminRoutes(in) {
		target := strings.NewReplacer("{case_id}", admin.userID, "{organization_id}", admin.userID, "{provider_id}", admin.userID, "{account_id}", admin.userID, "{invitation_id}", admin.userID).Replace(r.Path)
		admin.refused(403, "recent_sign_in_required", r.Method, target, nil)
		member.refused(403, "instance_admin_required", r.Method, target, nil)
	}
	admin.want(200, "GET", "/me", nil)

	stolen := in.visitor()
	origin, err := url.Parse(appOrigin)
	if err != nil {
		t.Fatal(err)
	}
	stolen.http.Jar.SetCookies(origin, admin.http.Jar.Cookies(origin))
	stolen.want(200, "GET", "/me", nil)
	admin.want(200, "POST", "/auth/login", object{"email": admin.email, "password": secret})
	admin.want(200, "GET", moderated+"/summary", nil)
	stolen.refused(401, "unauthenticated", "GET", "/me", nil)
	if n := len(admin.want(200, "GET", "/me/sessions", nil).items("data", "id")); n != 1 {
		t.Errorf("%d sessions after signing in again, want 1", n)
	}
}

func TestEndingAllOtherSessions(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, zoe := in.register("mira", nil), in.register("zoe", nil)
	enters := func(account *client) *client {
		b := account.browser()
		b.want(200, "POST", "/auth/login", account.credentials())
		return b
	}
	phone, laptop, idle, other := enters(mira), enters(mira), enters(mira), enters(zoe)
	in.exec(`UPDATE sessions SET last_seen_at = now() - interval '8 days' WHERE id = $1`, idle.sessionID())
	phone.ages()
	if r := phone.want(200, "DELETE", "/me/sessions", nil); r.value("ended_sessions") != 2.0 {
		t.Errorf("ended = %s", r.body)
	}
	for _, ended := range []*client{mira, laptop, idle} {
		ended.refused(401, "unauthenticated", "GET", "/me", nil)
		ended.refused(401, "unauthenticated", "DELETE", "/me/sessions", nil)
	}
	if n := in.count(`SELECT count(*) FROM sessions WHERE user_id = $1`, mira.userID); n != 1 {
		t.Errorf("%d sessions are left, want 1", n)
	}
	phone.want(200, "GET", "/me", nil)
	zoe.want(200, "GET", "/me", nil)
	other.want(200, "GET", "/me", nil)
	if r := phone.want(200, "DELETE", "/me/sessions", nil); r.value("ended_sessions") != 0.0 {
		t.Errorf("ended again = %s", r.body)
	}
	recorded := in.text(`SELECT string_agg(concat_ws(' ', actor_id, resource_id, metadata::text), ', ' ORDER BY created_at) FROM audit_events WHERE action = 'account.sessions_end'`)
	if want := mira.userID + " " + mira.userID + ` {"ended_sessions": 2}, ` + mira.userID + " " + mira.userID + ` {"ended_sessions": 0}`; recorded != want {
		t.Errorf("recorded = %s, want %s", recorded, want)
	}

	laptop = enters(mira)
	session := phone.sessionID()
	in.changesDuring(func() response { return phone.send("DELETE", "/me/sessions", nil) }, mira.userID, `DELETE FROM sessions WHERE id = $1`, session).is(401, "unauthenticated")
	laptop.want(200, "GET", "/me", nil)
}

func TestEndingAllOtherSessionsStopsHalfASignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, zoe := in.register("mira", nil).setsUpApp(), in.register("zoe", nil).setsUpApp()
	pending, other := mira.reachesSecondStep(), zoe.reachesSecondStep()
	mira.want(200, "DELETE", "/me/sessions", nil)
	pending.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", mira.fresh()))
	pending.refused(401, "unauthenticated", "GET", "/me", nil)
	other.want(200, "POST", "/auth/attempt/code", with("authenticator_app", zoe.fresh()))
	mira.entersWith("authenticator_app", mira.fresh())
}

func TestTheCleanupSkipsSessionsInUse(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, zoe, rita := in.register("mira", nil), in.register("zoe", nil), in.register("rita", nil)
	in.exec(`UPDATE sessions SET last_seen_at = now() - interval '8 days' WHERE user_id = ANY ($1::uuid[])`, []string{mira.userID, zoe.userID})
	left := func(want int) {
		t.Helper()
		if n := in.count(`SELECT count(*) FROM sessions WHERE user_id = ANY ($1::uuid[])`, []string{mira.userID, zoe.userID, rita.userID}); n != want {
			t.Errorf("%d sessions are left, want %d", n, want)
		}
	}
	release := in.holds(`sessions WHERE user_id = $1`, mira.userID)
	ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	in.app.Maintain(ctx)
	left(2)
	release()
	in.app.Maintain(t.Context())
	left(1)
	rita.want(200, "GET", "/me", nil)
}
