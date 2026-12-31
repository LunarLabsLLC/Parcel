package httpapi_test

import (
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys/passkeytest"
)

func (c *client) signedInAgo(minutes int) {
	c.in.t.Helper()
	c.in.exec(`UPDATE sessions SET created_at = now() - make_interval(mins => $2) WHERE user_id = $1`, c.userID, minutes)
}

func (c *client) needsSignIn(minutes float64, method, target string, body any, headers ...string) {
	c.in.t.Helper()
	r := c.refused(403, "recent_sign_in_required", method, target, body, headers...)
	if got := r.value("sign_in_max_age_minutes"); got != minutes {
		c.in.t.Errorf("%s %s asks for a sign-in from the last %v minutes, want %v", method, target, got, minutes)
	}
}

func (p signInProvider) checked(name string, at time.Time) signInProvider {
	p.SignInAs(openidtest.Claims{
		"sub": "subject-" + name, "email": name + "@provider.test", "email_verified": true, "auth_time": at.Unix(),
	})
	return p
}

func TestAStolenSessionMakesNoAdministrator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, thief := in.firstAccount(), in.register("zoe", nil), in.register("thief", nil)
	admin.makes(zoe, true)
	grant, key := object{"instance_admin": true}, "Idempotency-Key: one-link"
	kept := admin.recovers(zoe)
	events := in.count(`SELECT count(*) FROM audit_events`)

	admin.signedInAgo(10)
	admin.needsSignIn(5, "PUT", instanceAdministrator(thief.userID), grant)
	admin.needsSignIn(5, "PUT", instanceAdministrator(zoe.userID), object{"instance_admin": false})
	admin.needsSignIn(5, "POST", recoveryLink(zoe.userID), nil, key)
	thief.refused(403, "instance_admin_required", "GET", instanceAudit, nil)
	in.visitor().want(204, "POST", checkRecovery, object{"token": kept})
	if n := in.count(`SELECT count(*) FROM audit_events`); n != events {
		t.Errorf("refused requests recorded %d events", n-events)
	}
	admin.want(200, "GET", "/admin/accounts?email="+thief.email, nil)
	admin.want(204, "DELETE", recoveryLink(zoe.userID), nil)
	admin.want(200, "DELETE", sessionsOf(thief.userID), nil)
	admin.signedInAgo(61)
	admin.needsSignIn(60, "GET", instanceAudit, nil)
	admin.needsSignIn(5, "PUT", instanceAdministrator(thief.userID), grant)

	stolen := "Cookie: parcel_session=" + admin.cookie("parcel_session")
	admin.want(200, "POST", "/auth/login", admin.credentials())
	in.visitor().refused(401, "unauthenticated", "PUT", instanceAdministrator(thief.userID), grant, stolen)
	admin.signedInAgo(4)
	admin.makes(thief, true)
	admin.want(201, "POST", recoveryLink(zoe.userID), nil, key)
}

func TestAStolenSessionReleasesNoLegalHold(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, owner := in.firstAccount(), in.tenant("olive")
	owner.publish()
	owner.put("a.txt", harmless)
	in.report(owner.publicURL("a.txt"), "other")
	id := admin.onlyCase("")
	admin.act(id, object{"action": "place_hold"})
	admin.act(id, object{"action": "remove"})
	in.exec(`UPDATE moderation_cases SET retain_until = now() - interval '1 second'`)
	stored, release, key := in.storedFiles(), admin.decision(id, object{"action": "release_hold"}), "Idempotency-Key: one-release"

	admin.signedInAgo(10)
	admin.needsSignIn(5, "POST", decisions(id), release, key)
	in.sweep()
	in.sweep()
	if n := in.storedFiles(); n != stored || in.events("moderation.release_hold") != 0 {
		t.Errorf("%d of %d files are left after a refused release", n, stored)
	}
	admin.signedInAgo(4)
	if r := admin.want(200, "POST", decisions(id), release, key); r.value("legal_hold") != false {
		t.Errorf("case = %s", r.body)
	}

	admin.signedInAgo(10)
	owner.put("b.txt", harmless)
	in.report(owner.publicURL("b.txt"), "other")
	other := in.text(`SELECT id::text FROM moderation_cases WHERE object_key = 'b.txt'`)
	for _, action := range []string{"quarantine", "dismiss", "place_hold"} {
		admin.act(other, object{"action": action})
	}
}

func TestAStolenSessionOfAnAdministratorAddsNoWayIn(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	admin, member := in.register("zoe", nil), in.register("mira", nil)
	atProvider := idp.registers("olive")
	in.exec(`UPDATE users SET instance_admin = true WHERE id = ANY ($1)`, []string{admin.userID, atProvider.userID})
	connect, password := "/me/providers/"+idp.id+"/connect", object{"new_password": newSecret}

	started := admin.creationOptions()
	for _, c := range []*client{admin, atProvider, member} {
		c.signedInAgo(10)
	}
	admin.want(201, "POST", "/me/passkeys", object{"name": "Laptop", "credential": passkeytest.New(t, localOrigin).Create(started)})
	admin.signedInAgo(61)
	admin.needsSignIn(5, "POST", "/me/passkeys/challenge", nil)
	admin.signedInAgo(10)
	admin.needsSignIn(5, "POST", "/me/passkeys/challenge", nil)
	admin.needsSignIn(5, "POST", connect, nil)
	atProvider.needsSignIn(5, "POST", "/me/passkeys/challenge", nil)
	atProvider.needsSignIn(5, "POST", "/me/password", password)
	admin.needsSignIn(5, "POST", authenticatorApp, nil)

	member.want(200, "POST", connect, nil)
	p := member.addsPasskey()
	member.signedInAgo(61)
	member.needsSignIn(60, "POST", "/me/passkeys/challenge", nil)
	member.needsSignIn(60, "POST", connect, nil)
	p.signs(member, member.challenge("/auth/passkey")).is(200, "")

	atProvider.wantStep("signed_in", idp.checked("olive", time.Now()).signIn(atProvider))
	atProvider.addsPasskey()
	atProvider.want(204, "POST", "/me/password", password)
}

func TestAStolenSessionOfAnAdministratorKeepsTheSecondStep(t *testing.T) {
	t.Parallel()
	in, first, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	admin, member, locked := in.register("zoe", nil), in.register("mira", nil), in.register("olive", nil).setsUpApp()
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, admin.userID)
	changes := func(account *client) [][2]string {
		idp.as("subject-"+account.userID, account.email, true).joins(account)
		account.setsUpApp()
		return [][2]string{
			{"POST", authenticatorApp}, {"POST", recoveryCodes}, {"DELETE", "/me/passkeys/" + account.addsPasskey().id},
			{"DELETE", authenticatorApp}, {"DELETE", "/me/providers/" + idp.id},
		}
	}

	refused, allowed := changes(admin), changes(member)
	confirms := object{"code": codeAt(t, admin.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())}
	for _, c := range []*client{first, admin, member} {
		c.signedInAgo(10)
	}
	admin, member = in.visitorAs(admin), in.visitorAs(member)
	before := in.count(`SELECT count(*) FROM audit_events`)
	for _, r := range refused {
		admin.needsSignIn(5, r[0], r[1], nil)
	}
	reset := "/admin/accounts/" + locked.userID + "/two-step"
	first.needsSignIn(5, "DELETE", reset, nil)
	if n := in.count(`SELECT count(*) FROM audit_events`); n != before {
		t.Errorf("refused requests recorded %d events", n-before)
	}
	admin.want(200, "POST", authenticatorApp+"/confirm", confirms)

	for _, r := range allowed {
		member.signedInAgo(61)
		member.needsSignIn(60, r[0], r[1], nil)
		member.signedInAgo(10)
		if answer := member.send(r[0], r[1], nil); answer.StatusCode >= 300 {
			t.Errorf("%s %s of a person who is no administrator = %d %s", r[0], r[1], answer.StatusCode, answer.body)
		}
	}
	admin.signedInAgo(4)
	for _, r := range refused {
		if answer := admin.send(r[0], r[1], nil); answer.StatusCode >= 300 {
			t.Errorf("%s %s after signing in again = %d %s", r[0], r[1], answer.StatusCode, answer.body)
		}
	}
	first.signedInAgo(4)
	first.want(204, "DELETE", reset, nil)
}

func TestAStolenSessionChangesNoSignInProvider(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := idp.registers("mira")
	provider, another := identityProviders+"/"+idp.id, admin.newProvider(idp.Provider, "Google")
	requests := []struct {
		method, target string
		body           any
		status         int
	}{
		{"PATCH", provider, object{"enabled": false}, 200}, {"DELETE", provider, nil, 204}, {"POST", identityProviders, another, 201},
	}

	admin.signedInAgo(10)
	for _, r := range requests {
		admin.needsSignIn(5, r.method, r.target, r.body)
	}
	admin.want(200, "GET", "/admin/authentication", nil)
	admin.want(200, "GET", provider, nil)
	admin.want(200, "POST", provider+"/test", nil)
	mira.want(200, "GET", "/me", nil)
	if names := in.text(`SELECT string_agg(name || ' ' || enabled, ', ') FROM identity_providers`); names != "Keycloak true" {
		t.Errorf("providers = %s", names)
	}
	admin.signedInAgo(4)
	for _, r := range requests {
		admin.want(r.status, r.method, r.target, r.body)
	}
}

func TestAProviderThatDoesNotAskEveryoneElseAgain(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira, owner := idp.registers("mira"), in.tenant("olive")
	idp.checked("mira", time.Now().Add(-10*time.Minute))
	mira.wantStep("signed_in", idp.signIn(mira))
	mira.wantStep("signed_in", idp.signIn(mira))

	mira.wantStep("signed_in", idp.signIn(mira, owner.invite(mira.email, "viewer")))
	mira.want(200, "GET", owner.within(""), nil)

	phone := in.visitor()
	phone.wantStep("signed_in", idp.signIn(phone))
	start := mira.want(200, "POST", "/auth/providers/"+idp.id+"/start", ending(object{}))
	mira.arrives(idp.Authorize(t, start.str("authorization_url")))
	mira.wantStep("signed_in", mira.step())
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	if n := in.count(`SELECT count(*) FROM sessions WHERE user_id = $1`, mira.userID); n != 1 {
		t.Errorf("%d sessions are left, want 1", n)
	}

	idp.checked("mira", time.Now().Add(-2*time.Hour))
	mira.wantStep("refused sign_in_not_recent", idp.signIn(mira))
}

func TestAProviderThatDoesNotAskAgain(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira, zoe := idp.registers("mira"), in.register("zoe", nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	began, target, revoke := time.Now(), instanceAdministrator(zoe.userID), object{"instance_admin": false}
	refused := func() {
		t.Helper()
		mira.needsSignIn(5, "PUT", target, object{"instance_admin": true})
	}
	signsIn := func(step string, ago time.Duration) {
		t.Helper()
		mira.ip = in.visitor().ip
		mira.wantStep(step, idp.checked("mira", began.Add(-ago)).signIn(mira))
	}

	mira.signedInAgo(180)
	signsIn("refused sign_in_not_recent", 2*time.Hour)
	mira.signedInAgo(50)
	signsIn("signed_in", 40*time.Minute)
	refused()
	session := mira.cookie("parcel_session")
	for range 3 {
		signsIn("refused sign_in_not_recent", 40*time.Minute)
		refused()
	}
	signsIn("refused sign_in_not_recent", 45*time.Minute)
	if mira.cookie("parcel_session") != session {
		t.Error("a sign-in that brings nothing replaced the session")
	}
	mira.want(200, "GET", instanceAudit, nil)
	signsIn("signed_in", 20*time.Minute)
	refused()

	signsIn("signed_in", time.Minute)
	signsIn("signed_in", time.Minute)
	mira.makes(zoe, true)
	mira.want(204, "POST", "/me/password", object{"new_password": secret})
	mira.want(200, "POST", "/auth/login", object{"email": mira.email, "password": secret})
	mira.signedInAgo(10)
	signsIn("refused sign_in_not_recent", 40*time.Minute)
	mira.needsSignIn(5, "PUT", target, revoke)
	mira.want(200, "POST", "/auth/login", object{"email": mira.email, "password": secret})
	mira.want(200, "PUT", target, revoke)

	other := in.visitor()
	other.wantStep("signed_in", idp.signIn(other))
	if other.signedInAs() != mira.userID {
		t.Error("a first sign-in in a browser is refused")
	}
}
