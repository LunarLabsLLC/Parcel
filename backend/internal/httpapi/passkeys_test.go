package httpapi_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys/passkeytest"
)

const localOrigin = "http://localhost:8080"

type passkeyOwner struct {
	*client
	device *passkeytest.Device
	id     string
	codes  []string
}

func startWithPasskeys(t *testing.T) (*instance, *client) {
	t.Helper()
	in := start(t, "PARCEL_PUBLIC_URL="+localOrigin)
	return in, in.firstAccount()
}

func (c *client) challenge(path string) any {
	c.in.t.Helper()
	return c.want(200, "POST", path+"/challenge", nil).value("options")
}

func (c *client) creates(device *passkeytest.Device) object {
	c.in.t.Helper()
	return object{"name": "Laptop", "credential": device.Create(c.creationOptions())}
}

func (c *client) creationOptions() any { return c.challenge("/me/passkeys") }

func (c *client) addsPasskey() *passkeyOwner {
	c.in.t.Helper()
	p := &passkeyOwner{client: c, device: passkeytest.New(c.in.t, c.in.env["PARCEL_PUBLIC_URL"])}
	r := c.want(201, "POST", "/me/passkeys", c.creates(p.device))
	p.id = r.str("passkey.id")
	if r.value("recovery_codes") != nil {
		p.codes = r.items("recovery_codes", "")
	}
	return p
}

func (p *passkeyOwner) signs(b *client, options any) response {
	p.in.t.Helper()
	p.device.Count++
	return b.send("POST", "/auth/attempt/passkey", object{"credential": p.device.Sign(options)})
}

func (r response) is(status int, code string) {
	r.t.Helper()
	if r.StatusCode != status || code != "" && r.str("code") != code {
		r.t.Errorf("%s %s = %d %s, want %d %s", r.Request.Method, r.Request.URL.Path, r.StatusCode, r.body, status, code)
	}
}

func TestPasskeySignIn(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	if in.visitor().want(200, "GET", "/auth/config", nil).value("passkeys") != true {
		t.Error("passkeys are not offered")
	}
	mira := in.register("mira", nil)
	old := mira.browser()
	old.want(200, "POST", "/auth/login", mira.credentials())
	device := passkeytest.New(t, localOrigin)
	options := mira.want(200, "POST", "/me/passkeys/challenge", nil)
	if options.str("options.rp.id") != "localhost" || options.str("options.authenticatorSelection.userVerification") != "required" ||
		options.str("options.authenticatorSelection.residentKey") != "required" || options.str("options.user.name") != mira.email {
		t.Errorf("options = %s", options.body)
	}
	added := mira.want(201, "POST", "/me/passkeys", object{"name": " Laptop ", "credential": device.Create(options.value("options"))})
	if added.str("passkey.name") != "Laptop" || added.value("passkey.last_used_at") != nil || len(added.items("recovery_codes", "")) != 10 || added.value("ended_sessions") != 1.0 {
		t.Errorf("added = %s", added.body)
	}
	old.refused(401, "unauthenticated", "GET", "/me", nil)
	p := &passkeyOwner{client: mira, device: device, id: added.str("passkey.id")}

	alone := in.visitor()
	r := p.signs(alone, alone.challenge("/auth/passkey"))
	r.is(200, "")
	if r.str("user.id") != mira.userID || alone.signedInAs() != mira.userID || alone.attemptCookie() != "" {
		t.Errorf("signed in = %s", r.body)
	}
	if got := in.text(`SELECT metadata::text FROM audit_events WHERE action = 'account.login' ORDER BY created_at DESC LIMIT 1`); got != `{"method": "passkey", "second_step": "passkey"}` {
		t.Errorf("recorded = %s", got)
	}

	b := mira.reachesSecondStep()
	if methods := b.attempt().items("second_step.methods", ""); !slices.Equal(methods, []string{"passkey", "recovery_code"}) {
		t.Errorf("methods = %v", methods)
	}
	p.signs(b, b.challenge("/auth/attempt/passkey")).is(200, "")
	mira.setsUpApp()
	b = mira.reachesSecondStep()
	if methods := b.attempt().items("second_step.methods", ""); !slices.Equal(methods, []string{"authenticator_app", "passkey", "recovery_code"}) {
		t.Errorf("methods = %v", methods)
	}

	list := mira.want(200, "GET", twoStep, nil)
	if list.str("passkeys.0.id") != p.id || list.value("passkeys.0.last_used_at") == nil || list.value("passkeys.0.can_remove") != true {
		t.Errorf("list = %s", list.body)
	}
	if r := mira.want(200, "PATCH", "/me/passkeys/"+p.id, object{"name": "Key"}); r.str("name") != "Key" {
		t.Errorf("renamed = %s", r.body)
	}
	mira.refused(422, "validation_failed", "PATCH", "/me/passkeys/"+p.id, object{"name": " "})
	other := in.register("zoe", nil)
	other.refused(404, "not_found", "PATCH", "/me/passkeys/"+p.id, object{"name": "Mine"})
	other.refused(404, "not_found", "DELETE", "/me/passkeys/"+p.id, nil)
	if name := in.text(`SELECT name FROM passkeys WHERE id = $1`, p.id); name != "Key" {
		t.Errorf("the name is %q after someone else renamed it", name)
	}
	mira.want(200, "DELETE", "/me/passkeys/"+p.id, nil)
	mira.refused(404, "not_found", "DELETE", "/me/passkeys/"+p.id, nil)
	gone := in.visitor()
	p.signs(gone, gone.challenge("/auth/passkey")).is(401, "passkey_refused")
}

func TestPasskeysOfAnotherOriginAreRefused(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	for name, change := range map[string]func(){
		"another site":                    func() { p.device.Origin = "https://evil.test" },
		"another port":                    func() { p.device.Origin = "http://localhost:9090" },
		"another scheme":                  func() { p.device.Origin = "https://localhost:8080" },
		"another relying party":           func() { p.device.RPID = "evil.test" },
		"another challenge":               func() { p.device.Challenge = strings.Repeat("A", 43) },
		"another key":                     func() { p.device.Forged = true },
		"a person who was not checked":    func() { p.device.Unverified = true },
		"the handle of a different user":  func() { p.device.UserHandle = "AAAAAAAAAAAAAAAAAAAAAA" },
		"a handle that is not an account": func() { p.device.UserHandle = "AAAA" },
	} {
		fresh := *p.device
		change()
		alone, second := in.visitor(), p.reachesSecondStep()
		p.signs(alone, alone.challenge("/auth/passkey")).is(401, "passkey_refused")
		p.signs(second, second.challenge("/auth/attempt/passkey")).is(401, "passkey_refused")
		alone.refused(401, "unauthenticated", "GET", "/me", nil)
		second.refused(401, "unauthenticated", "GET", "/me", nil)
		if t.Failed() {
			t.Fatalf("accepted from %s", name)
		}
		count := p.device.Count
		*p.device = fresh
		p.device.Count = count
	}
	again := in.visitor()
	p.signs(again, again.challenge("/auth/passkey")).is(200, "")
}

func TestPasskeyRegistrationIsChecked(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil)
	for name, spoil := range map[string]func(*passkeytest.Device){
		"another site":                 func(d *passkeytest.Device) { d.Origin = "https://evil.test" },
		"another relying party":        func(d *passkeytest.Device) { d.RPID = "evil.test" },
		"another challenge":            func(d *passkeytest.Device) { d.Challenge = strings.Repeat("A", 43) },
		"a person who was not checked": func(d *passkeytest.Device) { d.Unverified = true },
	} {
		device := passkeytest.New(t, localOrigin)
		spoil(device)
		mira.ip = in.visitor().ip
		if r := mira.send("POST", "/me/passkeys", mira.creates(device)); r.StatusCode != 422 {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	device := passkeytest.New(t, localOrigin)
	answer := mira.creates(device)
	other := mira.browser()
	other.want(200, "POST", "/auth/login", mira.credentials())
	other.refused(409, "setup_stopped", "POST", "/me/passkeys", answer)
	in.exec(`UPDATE sign_in_method_setups SET expires_at = now() - interval '1 second'`)
	mira.refused(409, "setup_stopped", "POST", "/me/passkeys", answer)

	answer = mira.creates(device)
	mira.want(201, "POST", "/me/passkeys", answer)
	mira.refused(409, "setup_stopped", "POST", "/me/passkeys", answer)
	if n := len(mira.want(200, "POST", "/me/passkeys/challenge", nil).items("options.excludeCredentials", "id")); n != 1 {
		t.Errorf("%d passkeys are excluded, want 1", n)
	}

	in.exec(`UPDATE passkeys SET credential_id = 'taken'`)
	zoe := in.register("zoe", nil)
	answer = zoe.creates(passkeytest.New(t, localOrigin))
	in.exec(`UPDATE passkeys SET credential_id = decode(replace(replace($1, '-', '+'), '_', '/') || '=', 'base64')`, answer["credential"].(map[string]any)["id"])
	zoe.refused(409, "passkey_exists", "POST", "/me/passkeys", answer)
	if zoe.want(200, "GET", twoStep, nil).value("on") != false {
		t.Error("a refused passkey turned two-step sign-in on")
	}
	mira.refused(422, "validation_failed", "POST", "/me/passkeys", object{"name": "Laptop", "credential": object{"id": "x"}})
}

func TestPasskeyChallengesWorkOnce(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	b := in.visitor()
	options := b.challenge("/auth/passkey")
	thief := in.visitor()
	p.signs(thief, options).is(409, "sign_in_stopped")
	thief.challenge("/auth/passkey")
	p.signs(thief, options).is(401, "passkey_refused")
	p.signs(b, options).is(200, "")
	p.signs(b, options).is(409, "sign_in_stopped")

	b = p.reachesSecondStep()
	p.signs(b, options).is(409, "sign_in_stopped")
	options = b.challenge("/auth/attempt/passkey")
	p.device.Forged = true
	p.signs(b, options).is(401, "passkey_refused")
	p.device.Forged = false
	p.signs(b, options).is(409, "sign_in_stopped")
	options = b.challenge("/auth/attempt/passkey")
	in.exec(`UPDATE sign_in_attempts SET ceremony = jsonb_set(ceremony, '{expires}', to_jsonb(now() - interval '1 second'))`)
	p.signs(b, options).is(401, "passkey_refused")
	b.wantStep("second_step", b.step())
	p.signs(b, b.challenge("/auth/attempt/passkey")).is(200, "")

	b = p.reachesSecondStep()
	options = b.challenge("/auth/attempt/passkey")
	in.exec(`UPDATE sign_in_attempts SET expires_at = now() - interval '1 second'`)
	in.exec(`UPDATE passkeys SET last_used_at = NULL`)
	p.signs(b, options).is(409, "sign_in_stopped")
	if n := in.count(`SELECT count(*) FROM passkeys WHERE last_used_at IS NOT NULL`); n != 0 {
		t.Error("the passkey was used for a sign-in that had ended")
	}

	stranger := in.visitor()
	stranger.refused(409, "sign_in_stopped", "POST", "/auth/attempt/passkey/challenge", nil)
	stranger.challenge("/auth/passkey")
	stranger.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("recovery_code", p.codes[0]))
	stranger.refused(409, "sign_in_stopped", "POST", "/auth/attempt/passkey/challenge", nil)
	stranger.wantStep("none", stranger.step())
	stranger.refused(422, "validation_failed", "POST", "/auth/attempt/passkey", object{"credential": object{"id": "x"}})
}

func TestACopiedPasskeyIsRefused(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	sign := func(count uint32) response {
		b := in.visitor()
		options := b.challenge("/auth/passkey")
		p.device.Count = count
		return b.send("POST", "/auth/attempt/passkey", object{"credential": p.device.Sign(options)})
	}
	sign(7).is(200, "")
	for _, count := range []uint32{7, 6, 0} {
		sign(count).is(401, "passkey_refused")
	}
	b := p.reachesSecondStep()
	options := b.challenge("/auth/attempt/passkey")
	p.device.Count = 3
	b.send("POST", "/auth/attempt/passkey", object{"credential": p.device.Sign(options)}).is(401, "passkey_refused")
	if n := in.count(`SELECT sign_count FROM passkeys`); n != 7 {
		t.Errorf("counter = %d after refused answers", n)
	}
	if !strings.Contains(in.logs.String(), "may have been copied") {
		t.Error("the operator does not learn about it")
	}
	sign(8).is(200, "")

	in.exec(`UPDATE passkeys SET sign_count = 0`)
	sign(0).is(200, "")
	sign(0).is(200, "")
}

func TestAPasskeyAndItsCopyAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	p.device.Count = 7
	browsers, answers := []*client{in.visitor(), in.visitor(), in.visitor()}, map[*client]object{}
	for _, b := range browsers {
		answers[b] = object{"credential": p.device.Sign(b.challenge("/auth/passkey"))}
	}
	results := in.atOnce(`passkeys`, browsers, func(b *client) response { return b.send("POST", "/auth/attempt/passkey", answers[b]) })
	if !slices.Equal(results, []int{200, 401, 401}) {
		t.Errorf("one counter at the same time = %v", results)
	}
}

func TestThePasskeyOfAnotherAccountIsNoSecondStep(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira, zoe := in.register("mira", nil).addsPasskey(), in.register("zoe", nil).addsPasskey()
	b := mira.reachesSecondStep()
	zoe.signs(b, b.challenge("/auth/attempt/passkey")).is(401, "passkey_refused")
	b.refused(401, "unauthenticated", "GET", "/me", nil)
	zoe.device.UserHandle = in.text(`SELECT rtrim(translate(encode(decode(replace($1, '-', ''), 'hex'), 'base64'), '+/', '-_'), '=')`, mira.userID)
	zoe.signs(b, b.challenge("/auth/attempt/passkey")).is(401, "passkey_refused")
	zoe.device.UserHandle = ""
	alone := in.visitor()
	if r := zoe.signs(alone, alone.challenge("/auth/passkey")); r.StatusCode != 200 || r.str("user.id") != zoe.userID {
		t.Errorf("signed in = %s", r.body)
	}
}

func TestPasskeysNeedASecureAddress(t *testing.T) {
	t.Parallel()
	for _, address := range []string{appOrigin, "http://192.0.2.7:8080", "https://192.0.2.7"} {
		in := start(t, "PARCEL_PUBLIC_URL="+address)
		admin := in.visitor()
		if admin.want(200, "GET", "/auth/config", nil).value("passkeys") != false {
			t.Errorf("%s offers passkeys", address)
		}
		admin.refused(409, "passkeys_unavailable", "POST", "/auth/passkey/challenge", nil)
	}
	in := start(t)
	in.firstAccount().refused(409, "passkeys_unavailable", "POST", "/me/passkeys/challenge", nil)
}

func TestADisabledAccountCannotUseItsPasskey(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, p.userID)
	b := in.visitor()
	p.signs(b, b.challenge("/auth/passkey")).is(403, "account_disabled")
	b.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestTheOnlyWayInCannotBeRemoved(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	mira := idp.registers("mira")
	mira.refused(409, "last_sign_in_method", "DELETE", "/me/providers/"+idp.id, nil)
	p := mira.addsPasskey()
	list := mira.want(200, "GET", twoStep, nil)
	if list.value("passkeys.0.can_remove") != true {
		t.Errorf("with a provider = %s", list.body)
	}
	if r := mira.want(200, "GET", "/me/providers", nil); r.value("data.0.can_disconnect") != true {
		t.Errorf("with a passkey = %s", r.body)
	}
	mira.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	if list = mira.want(200, "GET", twoStep, nil); list.value("passkeys.0.can_remove") != false {
		t.Errorf("without a provider = %s", list.body)
	}
	mira.refused(409, "last_sign_in_method", "DELETE", "/me/passkeys/"+p.id, nil)
	spare := mira.addsPasskey()
	if r := mira.want(200, "DELETE", "/me/passkeys/"+p.id, nil); r.value("ended_sessions") != 0.0 {
		t.Errorf("removing the passkey of this session = %s", r.body)
	}
	mira.refused(409, "last_sign_in_method", "DELETE", "/me/passkeys/"+spare.id, nil)
	mira.ages()
	mira.refused(403, "recent_sign_in_required", "POST", "/me/password", object{"new_password": "another long password"})
	spare.signs(mira, mira.challenge("/auth/passkey")).is(200, "")
	mira.want(204, "POST", "/me/password", object{"new_password": "another long password"})
	mira.want(200, "DELETE", "/me/passkeys/"+spare.id, nil)
	if n := in.count(`SELECT count(*) FROM recovery_codes`); n != 0 {
		t.Errorf("%d recovery codes are left", n)
	}
}

func TestPasskeysOfAnOldHostNameAreNoWayIn(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL=https://parcel.test")
	mira := idp.registers("mira")
	old := mira.addsPasskey()
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	enters := func(code int, methods ...string) *client {
		b := mira.browser()
		b.wantStep("second_step", idp.signIn(b))
		if got := b.attempt().items("second_step.methods", ""); !slices.Equal(got, methods) {
			t.Errorf("methods = %v, want %v", got, methods)
		}
		b.want(200, "POST", "/auth/attempt/code", with("recovery_code", old.codes[code]))
		return b
	}
	stays := func(b *client) {
		t.Helper()
		if r := b.want(200, "GET", "/me/providers", nil); r.value("data.0.can_disconnect") != false {
			t.Errorf("providers = %s", r.body)
		}
		b.refused(409, "last_sign_in_method", "DELETE", "/me/providers/"+idp.id, nil)
		if r := b.want(200, "GET", identityProviders+"/"+idp.id, nil); r.value("accounts_without_another_way") != 1.0 {
			t.Errorf("provider = %s", r.body)
		}
		b.refused(409, "last_sign_in_method", "PATCH", identityProviders+"/"+idp.id, object{"enabled": false})
	}

	in.boot("PARCEL_PUBLIC_URL=" + appOrigin)
	stays(enters(0, "recovery_code"))

	in.boot("PARCEL_PUBLIC_URL=" + localOrigin)
	b := enters(1, "recovery_code")
	stays(b)
	if r := b.want(200, "GET", twoStep, nil); r.value("on") != true || r.value("passkeys.0.usable") != false || r.value("passkeys.0.can_remove") != true {
		t.Errorf("methods = %s", r.body)
	}
	pending := mira.browser()
	pending.wantStep("second_step", idp.signIn(pending))
	pending.refused(409, "passkeys_unavailable", "POST", "/auth/attempt/passkey/challenge", nil)

	fresh := b.addsPasskey().id
	enters(2, "passkey", "recovery_code")
	b.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	r := b.want(200, "GET", twoStep, nil)
	if !slices.Equal(r.items("passkeys", "id"), []string{old.id, fresh}) || r.value("passkeys.0.can_remove") != true ||
		r.value("passkeys.1.usable") != true || r.value("passkeys.1.can_remove") != false {
		t.Errorf("methods = %s", r.body)
	}
	b.refused(409, "last_sign_in_method", "DELETE", "/me/passkeys/"+fresh, nil)
	b.want(200, "DELETE", "/me/passkeys/"+old.id, nil)
}
