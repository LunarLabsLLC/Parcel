package httpapi_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

func (in *instance) connected(userID string) int {
	in.t.Helper()
	return in.count(`SELECT count(*) FROM user_identities WHERE user_id = $1`, userID)
}

func (c *client) ages() {
	c.in.t.Helper()
	c.in.exec(`UPDATE sessions SET created_at = now() - interval '61 minutes' WHERE user_id = $1`, c.userID)
}

func TestAnUnverifiedEmailOpensNothing(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	victim := in.register("victim", nil)
	for _, email := range []string{victim.email, "nobody@provider.test", ""} {
		thief := in.visitor()
		thief.wantStep("refused email_unverified", idp.as("subject-thief", email, false).signIn(thief))
		thief.refused(401, "unauthenticated", "GET", "/me", nil)
		thief.refused(409, "sign_in_stopped", "POST", "/auth/attempt/register", object{"name": "Thief"})
		thief.refused(409, "sign_in_stopped", "POST", "/auth/attempt/connect", object{"email": victim.email, "password": secret})
	}
	idp.SignInAs(map[string]any{"sub": "subject-thief", "email": victim.email})
	thief := in.visitor()
	thief.wantStep("refused email_unverified", idp.signIn(thief))

	idp.as("subject-thief", "thief@provider.test", false)
	victim.arrives(idp.Authorize(t, victim.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url")))
	victim.wantStep("refused email_unverified", victim.step())
	if n := in.count(`SELECT count(*) FROM user_identities`); n != 0 {
		t.Errorf("%d sign-ins are connected", n)
	}
}

func TestAVerifiedEmailNeverTakesAnAccount(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	victim := in.register("victim", nil)
	thief := in.visitor()
	thief.wantStep("connect", idp.as("subject-thief", victim.email, true).signIn(thief))
	if r := thief.attempt(); r.value("may_register") != true || r.value("notice") != nil {
		t.Errorf("attempt = %s", r.body)
	}
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
	thief.refused(409, "email_taken", "POST", "/auth/attempt/register", object{"name": "Thief"})
	thief.refused(401, "invalid_credentials", "POST", "/auth/attempt/connect", object{"email": victim.email, "password": "wrong wrong wrong"})
	thief.refused(401, "invalid_credentials", "POST", "/auth/attempt/connect", object{"email": "ghost@example.test", "password": secret})
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
	if in.connected(victim.userID) != 0 {
		t.Fatal("the account was connected without its password")
	}
	thief.wantStep("connect", thief.step())
	again := in.visitor()
	again.wantStep("connect", idp.signIn(again))

	owner := thief
	r := owner.want(200, "POST", "/auth/attempt/connect", object{"email": victim.email, "password": secret})
	if r.str("user.id") != victim.userID || in.connected(victim.userID) != 1 || owner.step() != "signed_in" {
		t.Errorf("connected as %s", r.body)
	}
	next := in.visitor()
	next.wantStep("signed_in", idp.signIn(next))
	if next.signedInAs() != victim.userID {
		t.Error("the connected sign-in opens another account")
	}
	again.refused(409, "provider_connected_elsewhere", "POST", "/auth/attempt/connect", object{"email": "admin@example.test", "password": secret})
	if n := in.count(`SELECT count(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.email = 'admin@example.test'`); n != 1 {
		t.Errorf("a refused connection left %d sessions", n)
	}
}

func TestOneSignInPerAccountAndProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := in.register("mira", nil)
	password := object{"email": mira.email, "password": secret}
	first := in.visitor()
	first.wantStep("connect", idp.as("subject-one", "one@provider.test", true).signIn(first))
	first.want(200, "POST", "/auth/attempt/connect", password)
	second := in.visitor()
	second.wantStep("connect", idp.as("subject-two", "two@provider.test", true).signIn(second))
	second.refused(409, "provider_already_connected", "POST", "/auth/attempt/connect", password)
	second.refused(401, "unauthenticated", "GET", "/me", nil)
	mira.refused(409, "provider_already_connected", "POST", "/me/providers/"+idp.id+"/connect", nil)
}

func TestAnAttemptMakesOneAccount(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := in.visitor()
	mira.wantStep("connect", idp.as("subject-mira", "mira@provider.test", true).signIn(mira))
	cookie := "Cookie: parcel_sign_in=" + mira.attemptCookie()
	var wg sync.WaitGroup
	for range 5 {
		browser := in.visitor()
		wg.Go(func() { browser.send("POST", "/auth/attempt/register", object{"name": "Mira"}, cookie) })
	}
	wg.Wait()
	if users, identities := in.count(`SELECT count(*) FROM users`), in.count(`SELECT count(*) FROM user_identities`); users != 2 || identities != 1 {
		t.Errorf("%d users and %d connections, want 2 and 1", users, identities)
	}
}

func TestConnectingWhileSignedIn(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := in.register("mira", nil)
	other := idp.registers("other")
	list := mira.want(200, "GET", "/me/providers", nil)
	if list.str("data.0.id") != idp.id || list.value("data.0.connection") != nil || list.value("data.0.can_disconnect") != false {
		t.Errorf("providers = %s", list.body)
	}
	leaves := func() string {
		return mira.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url")
	}

	callback := idp.as("subject-mira", "work@provider.test", true).Authorize(t, leaves())
	if r := mira.arrives(callback); r.Header.Get("Location") != "/account/security" {
		t.Errorf("location = %s", r.Header.Get("Location"))
	}
	mira.wantStep("connected", mira.step())
	mira.want(204, "DELETE", "/auth/attempt", nil)
	list = mira.want(200, "GET", "/me/providers", nil)
	if list.str("data.0.connection.email") != "work@provider.test" || list.value("data.0.can_disconnect") != true {
		t.Errorf("providers = %s", list.body)
	}
	phone := in.visitor()
	phone.wantStep("signed_in", idp.signIn(phone))
	if phone.signedInAs() != mira.userID {
		t.Error("the connected sign-in opens another account")
	}
	mira.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	mira.refused(404, "not_found", "DELETE", "/me/providers/"+idp.id, nil)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE actor_id = $1 AND action IN ('account.provider_connect', 'account.provider_disconnect')`, mira.userID); n != 2 {
		t.Errorf("%d audit events, want 2", n)
	}

	mira.arrives(idp.as("subject-other", other.email, true).Authorize(t, leaves()))
	mira.wantStep("refused connected_elsewhere", mira.step())

	callback = idp.as("subject-mira", "work@provider.test", true).Authorize(t, leaves())
	mirasAttempt := "Cookie: parcel_sign_in=" + mira.attemptCookie()
	if r := admin.arrives(callback, mirasAttempt); r.Header.Get("Location") != "/account/security" {
		t.Errorf("location = %s", r.Header.Get("Location"))
	}
	if r := admin.want(200, "GET", "/auth/attempt", nil, mirasAttempt); r.str("step") != "refused" || r.str("reason") != "signed_out" {
		t.Errorf("another account finished the connection: %s", r.body)
	}
	callback = idp.Authorize(t, leaves())
	mira.want(200, "POST", "/auth/login", object{"email": admin.email, "password": secret})
	mira.arrives(callback)
	mira.wantStep("signed_in", mira.step())
	if n := in.count(`SELECT count(*) FROM user_identities WHERE subject = 'subject-mira'`); n != 0 {
		t.Error("a sign-in was connected after the account in the browser changed")
	}
}

func TestConnectionsNeedARecentSession(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := in.tenant("mira")
	_, key := mira.key([]string{"org:read"}, nil)
	target := "/me/providers/" + idp.id
	in.keyClient(key).refused(403, "session_required", "GET", "/me/providers", nil)
	in.keyClient(key).refused(403, "session_required", "POST", target+"/connect", nil)
	in.keyClient(key).refused(403, "session_required", "DELETE", target, nil)
	in.visitor().refused(401, "unauthenticated", "POST", target+"/connect", nil)
	mira.ages()
	mira.want(200, "GET", "/me/providers", nil)
	mira.refused(403, "recent_sign_in_required", "POST", target+"/connect", nil)
	mira.refused(403, "recent_sign_in_required", "DELETE", target, nil)
	mira.refused(403, "cross_origin_request", "POST", target+"/connect", nil, "Sec-Fetch-Site: cross-site")
}

func TestTheLastWayToSignInStays(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	mira.refused(409, "last_sign_in_method", "DELETE", "/me/providers/"+idp.id, nil)
	if mira.want(200, "GET", "/me/providers", nil).value("data.0.can_disconnect") != false {
		t.Error("the only way in can be disconnected")
	}
	phone := in.visitor()
	phone.wantStep("signed_in", idp.signIn(phone))

	next := object{"new_password": secret}
	mira.ages()
	mira.refused(403, "recent_sign_in_required", "POST", "/me/password", next)
	mira.wantStep("signed_in", idp.signIn(mira))
	mira.want(204, "POST", "/me/password", next)
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	mira.refused(422, "validation_failed", "POST", "/me/password", object{"new_password": secret + "!"})
	mira.want(200, "POST", "/auth/login", object{"email": mira.email, "password": secret})
	if mira.want(200, "GET", "/me", nil).value("user.password_changed_at") == nil {
		t.Error("the account still has no password")
	}
	mira.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	stranger := in.visitor()
	stranger.wantStep("connect", idp.signIn(stranger))
}

func TestDisabledAccountAtAProvider(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	olive := in.furnished("olive")
	browser := in.visitor()
	browser.wantStep("connect", idp.as("subject-olive", "olive@provider.test", true).signIn(browser))
	browser.want(200, "POST", "/auth/attempt/connect", object{"email": olive.email, "password": secret})
	olive.publish()
	in.visitor().want(202, "POST", "/abuse-reports", complaint(olive.publicURL("secret.txt")))
	admin.act(admin.onlyCase(""), object{"action": "suspend_owner", "disable_accounts": true, "owner_notice": "Repeated abuse."})

	browser = in.visitor()
	browser.wantStep("refused account_disabled", idp.signIn(browser))
	if notice := browser.attempt().value("notice"); notice != "Repeated abuse." {
		t.Errorf("notice = %v", notice)
	}
	browser.refused(401, "unauthenticated", "GET", "/me", nil)
	browser.wantStep("connect", idp.as("subject-new", "new@provider.test", true).signIn(browser))
	r := browser.refused(403, "account_disabled", "POST", "/auth/attempt/connect", object{"email": olive.email, "password": secret})
	if !strings.Contains(string(r.body), "Repeated abuse.") || in.connected(olive.userID) != 1 {
		t.Errorf("a disabled account was connected: %s", r.body)
	}
}

func TestInvitationsThroughAProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	owner := in.tenant("olive")
	in.boot("PARCEL_REGISTRATION=invite_only")
	uninvited := in.visitor()
	uninvited.wantStep("connect", idp.as("subject-guest", "guest@provider.test", true).signIn(uninvited))
	if uninvited.attempt().value("may_register") != false {
		t.Error("anyone may register although registration is by invitation")
	}
	uninvited.refused(403, "registration_closed", "POST", "/auth/attempt/register", object{"name": "Guest"})
	uninvited.refused(404, "invitation_invalid", "POST", "/auth/providers/"+idp.id+"/start", object{"invitation_token": "wrong"})

	elsewhere := owner.invite("someone@provider.test", "viewer")
	thief := in.visitor()
	thief.wantStep("connect", idp.signIn(thief, elsewhere))
	if thief.attempt().value("may_register") != false {
		t.Error("an invitation for another address lets a person register")
	}
	thief.refused(403, "invitation_for_another_email", "POST", "/auth/attempt/register", object{"name": "Thief"})

	guest := in.visitor()
	guest.wantStep("connect", idp.signIn(guest, owner.invite("guest@provider.test", "viewer")))
	if guest.attempt().value("may_register") != true {
		t.Error("the invited person may not register")
	}
	if r := guest.want(201, "POST", "/auth/attempt/register", object{"name": "Guest"}); !strings.Contains(string(r.body), owner.orgSlug) {
		t.Errorf("the guest did not join: %s", r.body)
	}

	team := owner.want(201, "POST", "/orgs", object{"name": "Team", "slug": "team"}).str("id")
	second := tenant{client: owner.client, org: team}
	again := in.visitor()
	again.wantStep("signed_in", idp.signIn(again, second.invite("guest@provider.test", "viewer")))
	if r := again.want(200, "GET", "/me", nil); !strings.Contains(string(r.body), `"team"`) {
		t.Errorf("the guest did not join the second organization: %s", r.body)
	}
	wrong := in.visitor()
	wrong.wantStep("refused invitation_for_another_email", idp.signIn(wrong, elsewhere))
	wrong.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestConnectedAccountsDoNotNeedAVerifiedAddress(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	for _, flag := range []any{"true", "false", false, nil, 1, object{}} {
		idp.SignInAs(openidtest.Claims{"sub": "subject-mira", "email": "changed@provider.test", "email_verified": flag})
		browser := in.visitor()
		if step := idp.signIn(browser); step != "signed_in" || browser.signedInAs() != mira.userID {
			t.Errorf("email_verified %v = %s", flag, step)
		}
		idp.SignInAs(openidtest.Claims{"sub": "subject-stranger", "email": "stranger@provider.test", "email_verified": flag})
		if step := idp.signIn(in.visitor()); step != "none" && step != "refused email_unverified" {
			t.Errorf("a stranger with email_verified %v = %s", flag, step)
		}
	}
	if email := in.text(`SELECT email FROM user_identities WHERE subject = 'subject-mira'`); email != "mira@provider.test" {
		t.Errorf("an unverified address replaced the verified one: %s", email)
	}
}

func TestLookAlikeAddresses(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mike := in.register("mike", nil)
	for _, email := range []string{"mi\u212Ae@example.test", "\uFF4Dike@example.test", "mike@ex\u017Fample.test", "m\u0130ke@example.test", "mi\u00ADke@example.test", "mike@exam\u200Bple.test"} {
		in.visitor().refused(422, "validation_failed", "POST", "/auth/register", object{"email": email, "password": secret, "name": "Mike"})
		idp.as("subject-"+email, email, true)
		browser := in.visitor()
		browser.wantStep("refused email_unverified", idp.signIn(browser))
	}
	in.visitor().want(201, "POST", "/auth/register", object{"email": "\u017Dofie@p\u0159\u00EDklad.test", "password": secret, "name": "Zofie"})
	in.visitor().want(200, "POST", "/auth/login", object{"email": "\u017Eofie@P\u0158\u00CDKLAD.test", "password": secret})
	in.visitor().want(200, "POST", "/auth/login", object{"email": strings.ToUpper(mike.email), "password": secret})
	if n := in.count(`SELECT count(*) FROM users`); n != 3 {
		t.Errorf("%d accounts, want 3", n)
	}
}

func TestTheLogSaysWhyAVerifiedAddressWasRefused(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive := in.register("olive", nil)
	const told = "a sign-in provider reported a verified address that Parcel does not accept"
	says := func(reason string) string {
		return `"provider_id":"` + idp.id + `","reason":"` + reason + `"`
	}
	browser := in.visitor()
	for _, email := range []string{"plain@provider.test", "hidden-mi\u2800ke@provider.test"} {
		idp.as("subject-1", email, false)
		browser.wantStep("refused email_unverified", idp.signIn(browser))
	}
	if strings.Contains(in.logs.String(), told) {
		t.Error("an address that is not verified is in the log as verified")
	}
	for i, c := range []struct{ email, reason string }{
		{"hidden-mi\u2800ke@provider.test", "has a character that cannot be seen"},
		{"hidden-mi\u212Ae@provider.test", "has a character that looks like another one"},
		{"hidden", "must be an email address"},
	} {
		idp.as("subject-"+c.reason, c.email, true)
		browser.wantStep("refused email_unverified", idp.signIn(browser))
		if n := strings.Count(in.logs.String(), says(c.reason)); n != 1 {
			t.Errorf("the log has the reason %q %d times", c.reason, n)
		}
		olive.arrives(idp.Authorize(t, olive.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url")))
		olive.wantStep("refused email_unverified", olive.step())
		if n := strings.Count(in.logs.String(), says(c.reason)); n != 2 {
			t.Errorf("while connecting, the log has the reason %q %d times", c.reason, n)
		}
		if n := strings.Count(in.logs.String(), `"level":"WARN","msg":"`+told); n != 2*(i+1) {
			t.Errorf("the log tells it %d times", n)
		}
	}
	if strings.Contains(in.logs.String(), "hidden") {
		t.Error("the refused address is in the log")
	}
}

func TestProvidersThatAreOffStayInTheList(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive, other := in.register("olive", nil), in.register("other", nil)
	idp.as("subject-thief", "thief@provider.test", true).joins(olive)
	olive.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": secret + "!"})
	idp.turns(false)
	list := olive.want(200, "GET", "/me/providers", nil)
	if list.str("data.0.connection.email") != "thief@provider.test" || list.value("data.0.enabled") != false || list.value("data.0.can_disconnect") != true {
		t.Errorf("connections after a new password = %s", list.body)
	}
	if n := len(other.want(200, "GET", "/me/providers", nil).value("data").([]any)); n != 0 {
		t.Errorf("%d providers are listed for an account that is not connected", n)
	}
	olive.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	idp.turns(true)
	if olive.want(200, "GET", "/me/providers", nil).value("data.0.enabled") != true {
		t.Error("a provider that is on is not marked as on")
	}
	thief := in.visitor()
	thief.wantStep("connect", idp.signIn(thief))
}
