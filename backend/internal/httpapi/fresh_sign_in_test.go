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
	admin.want(200, "POST", authenticatorApp, nil)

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
