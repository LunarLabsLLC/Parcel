package httpapi_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys/passkeytest"
)

const (
	twoStep          = "/me/two-step"
	authenticatorApp = twoStep + "/authenticator-app"
	recoveryCodes    = twoStep + "/recovery-codes"
)

type authenticator struct {
	*client
	key   string
	codes []string
}

func codeAt(t *testing.T, key string, at time.Time) string {
	t.Helper()
	code, err := totp.GenerateCode(key, at)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

func (a *authenticator) now() string {
	a.in.t.Helper()
	return codeAt(a.in.t, a.key, time.Now())
}

func (a *authenticator) fresh() string {
	a.in.t.Helper()
	a.in.exec(`UPDATE authenticator_apps SET last_step = 0 WHERE user_id = $1`, a.userID)
	return a.now()
}

func (a *authenticator) wrong() string {
	a.in.t.Helper()
	valid := []string{}
	for _, shift := range []time.Duration{-time.Minute, -30 * time.Second, 0, 30 * time.Second, time.Minute} {
		valid = append(valid, codeAt(a.in.t, a.key, time.Now().Add(shift)))
	}
	for n := 100000; ; n++ {
		if code := strconv.Itoa(n); !slices.Contains(valid, code) {
			return code
		}
	}
}

func (c *client) setsUpApp() *authenticator {
	c.in.t.Helper()
	a := &authenticator{client: c, key: c.want(200, "POST", authenticatorApp, nil).str("key")}
	if r := c.want(200, "POST", authenticatorApp+"/confirm", object{"code": a.now()}); r.value("recovery_codes") != nil {
		a.codes = r.items("recovery_codes", "")
	}
	return a
}

func (c *client) credentials() object { return object{"email": c.email, "password": secret} }

func (c *client) browser() *client {
	b := c.in.visitor()
	b.userID, b.email = c.userID, c.email
	return b
}

func (c *client) sessionID() string {
	c.in.t.Helper()
	return c.in.text(`SELECT id::text FROM sessions WHERE token_hash = sha256(convert_to($1, 'UTF8'))`, c.cookie("parcel_session"))
}

func (c *client) reachesSecondStep() *client {
	c.in.t.Helper()
	b := c.browser()
	b.refused(401, "second_step_required", "POST", "/auth/login", c.credentials())
	return b
}

func (c *client) entersWith(method, code string) *client {
	c.in.t.Helper()
	b := c.reachesSecondStep()
	b.want(200, "POST", "/auth/attempt/code", with(method, code))
	return b
}

func with(method, code string) object { return object{"method": method, "code": code} }

func enters(code object) func(*client) response {
	return func(b *client) response { return b.send("POST", "/auth/attempt/code", code) }
}

func (in *instance) atOnce(rows string, browsers []*client, enter func(*client) response) []int {
	in.t.Helper()
	release := in.holds(rows)
	var wait sync.WaitGroup
	results := make([]int, len(browsers))
	for i, b := range browsers {
		wait.Go(func() { results[i] = enter(b).StatusCode })
	}
	in.wantWaiting(len(browsers))
	release()
	wait.Wait()
	slices.Sort(results)
	return results
}

func TestTwoStepSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	if r := mira.want(200, "GET", twoStep, nil); r.value("on") != false || r.value("authenticator_app") != nil || r.value("recovery_codes") != nil {
		t.Errorf("before = %s", r.body)
	}
	app := mira.setsUpApp()
	r := mira.want(200, "GET", twoStep, nil)
	if r.value("on") != true || r.value("authenticator_app.can_remove") != true || r.value("recovery_codes.left") != 10.0 || r.value("used_recovery_code") != false {
		t.Errorf("after = %s", r.body)
	}
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": mira.email, "password": "wrong wrong wrong"})

	phone := mira.browser()
	due := phone.refused(401, "second_step_required", "POST", "/auth/login", mira.credentials())
	if len(due.Cookies()) != 1 || due.Cookies()[0].Name != "parcel_sign_in" || !due.Cookies()[0].HttpOnly {
		t.Errorf("cookies = %v", due.Cookies())
	}
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	r = phone.attempt()
	if r.str("step") != "second_step" || !slices.Equal(r.items("second_step.methods", ""), []string{"authenticator_app", "recovery_code"}) || r.value("provider") != nil {
		t.Errorf("attempt = %s", r.body)
	}
	phone.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	code := app.fresh()
	r = phone.want(200, "POST", "/auth/attempt/code", with("authenticator_app", " "+code[:3]+"-"+code[3:]+" "))
	if r.str("user.id") != mira.userID || phone.signedInAs() != mira.userID || phone.attemptCookie() != "" {
		t.Errorf("signed in = %s", r.body)
	}
	if got := in.text(`SELECT metadata->>'second_step' FROM audit_events WHERE action = 'account.login' ORDER BY created_at DESC LIMIT 1`); got != "authenticator_app" {
		t.Errorf("recorded second step = %s", got)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'account.login'`); n != 1 {
		t.Errorf("%d sign-ins were recorded, want 1", n)
	}
	phone.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	if mira.want(200, "GET", twoStep, nil).value("authenticator_app.last_used_at") == nil {
		t.Error("the use of the app was not recorded")
	}

	pending := mira.reachesSecondStep()
	if r := mira.want(200, "DELETE", authenticatorApp, nil); r.value("ended_sessions") != 1.0 {
		t.Errorf("removing the app = %s", r.body)
	}
	pending.wantStep("none", pending.step())
	if r := mira.want(200, "GET", twoStep, nil); r.value("on") != false || r.value("recovery_codes") != nil {
		t.Errorf("after removing = %s", r.body)
	}
	in.visitor().want(200, "POST", "/auth/login", mira.credentials())
	mira.refused(404, "not_found", "DELETE", authenticatorApp, nil)
	mira.refused(409, "two_step_off", "POST", recoveryCodes, nil)
}

func TestAuthenticatorAppSetup(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	r := mira.want(200, "POST", authenticatorApp, nil)
	key, err := otp.NewKeyFromURL(r.str("uri"))
	if err != nil || key.Secret() != r.str("key") || key.Issuer() != "parcel.test" || key.AccountName() != mira.email || len(key.Secret()) != 32 ||
		r.str("issuer") != "parcel.test" || r.str("account") != mira.email {
		t.Errorf("set-up = %s, %v", r.body, err)
	}
	drawn, isPNG := strings.CutPrefix(r.str("qr_code"), "data:image/png;base64,")
	picture, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(drawn)))
	if !isPNG || err != nil || picture.Bounds().Dx() < 200 {
		t.Errorf("code to scan = %.40s, %v", drawn, err)
	}
	pending := &authenticator{client: mira, key: key.Secret()}
	in.visitor().want(200, "POST", "/auth/login", mira.credentials())
	mira.refused(422, "validation_failed", "POST", authenticatorApp+"/confirm", object{"code": pending.wrong()})
	mira.refused(422, "validation_failed", "POST", authenticatorApp+"/confirm", object{"code": ""})
	if mira.want(200, "GET", twoStep, nil).value("on") != false {
		t.Error("a wrong code turned it on")
	}

	other := mira.browser()
	other.want(200, "POST", "/auth/login", mira.credentials())
	other.refused(409, "setup_stopped", "POST", authenticatorApp+"/confirm", object{"code": pending.now()})
	in.exec(`UPDATE sign_in_method_setups SET expires_at = now() - interval '1 second'`)
	mira.refused(409, "setup_stopped", "POST", authenticatorApp+"/confirm", object{"code": pending.now()})

	app := mira.setsUpApp()
	mira.refused(409, "setup_stopped", "POST", authenticatorApp+"/confirm", object{"code": app.fresh()})
	for what, column := range map[string]string{"app": `SELECT sealed_secret FROM authenticator_apps`, "code": `SELECT code_hash FROM recovery_codes LIMIT 1`} {
		var stored []byte
		if err := in.pool.QueryRow(t.Context(), column).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(stored), app.key) || slices.ContainsFunc(app.codes, func(code string) bool { return strings.Contains(string(stored), code) }) {
			t.Errorf("the %s is stored in the clear", what)
		}
	}
	logs := in.logs.String()
	for _, private := range append([]string{app.key, key.Secret()}, app.codes...) {
		if strings.Contains(logs, private) || in.count(`SELECT count(*) FROM audit_events WHERE metadata::text LIKE '%' || $1 || '%'`, private) != 0 {
			t.Error("a secret was logged or recorded")
		}
	}

	replaced := mira.want(200, "POST", authenticatorApp, nil).str("key")
	mira.reachesSecondStep().want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	next := &authenticator{client: mira, key: replaced}
	if r := mira.want(200, "POST", authenticatorApp+"/confirm", object{"code": next.now()}); r.value("recovery_codes") != nil || r.value("ended_sessions") != 1.0 {
		t.Errorf("replaced = %s", r.body)
	}
	b := mira.reachesSecondStep()
	b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", next.fresh()))
}

func TestAuthenticatorCodesWorkOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	app := in.register("mira", nil).setsUpApp()
	confirmed := app.now()
	b := app.reachesSecondStep()
	b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", confirmed))

	code := app.fresh()
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", code))
	thief := app.reachesSecondStep()
	thief.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", code))
	thief.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", codeAt(t, app.key, time.Now().Add(-30*time.Second))))
	thief.refused(401, "unauthenticated", "GET", "/me", nil)

	in.exec(`UPDATE authenticator_apps SET failures = 0`)
	late := app.reachesSecondStep()
	late.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", codeAt(t, app.key, time.Now().Add(-2*time.Minute))))
	late.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", codeAt(t, app.key, time.Now().Add(2*time.Minute))))

	code = app.fresh()
	browsers := []*client{app.reachesSecondStep(), app.reachesSecondStep(), app.reachesSecondStep(), app.reachesSecondStep()}
	if results := in.atOnce(`authenticator_apps`, browsers, enters(with("authenticator_app", code))); !slices.Equal(results, []int{200, 401, 401, 401}) {
		t.Errorf("one code at the same time = %v", results)
	}
}

func TestAuthenticatorCodesCannotBeGuessed(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	app := in.register("mira", nil).setsUpApp()
	guesser := app.reachesSecondStep()
	for range 5 {
		guesser.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
	}
	right := app.fresh()
	b := app.reachesSecondStep()
	r := b.refused(429, "rate_limited", "POST", "/auth/attempt/code", with("authenticator_app", right))
	if wait, err := strconv.Atoi(r.Header.Get("Retry-After")); err != nil || wait < 20 || wait > 31 {
		t.Errorf("Retry-After = %q", r.Header.Get("Retry-After"))
	}
	in.boot()
	b.refused(429, "rate_limited", "POST", "/auth/attempt/code", with("authenticator_app", right))

	waits := []float64{}
	for i := range 14 {
		if i%7 == 0 {
			guesser = app.reachesSecondStep()
		}
		in.exec(`UPDATE authenticator_apps SET blocked_until = now()`)
		guesser.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
		waits = append(waits, float64(in.count(`SELECT round(extract(epoch FROM blocked_until - now()))::int FROM authenticator_apps`)))
	}
	if waits[0] < 55 || waits[0] > 61 || waits[1] < 115 || waits[len(waits)-1] < 86000 || waits[len(waits)-1] > 86401 {
		t.Errorf("waits = %v", waits)
	}
	app.reachesSecondStep().want(200, "POST", "/auth/attempt/code", with("recovery_code", app.codes[0]))
	in.exec(`UPDATE authenticator_apps SET blocked_until = now()`)
	app.reachesSecondStep().want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	app.reachesSecondStep().refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
	app.reachesSecondStep().want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
}

func TestTheOwnerLearnsAboutWrongCodes(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	app := in.register("mira", nil).setsUpApp()
	waits := `SELECT count(*) FROM audit_events WHERE action = 'account.two_step_wait' AND resource_id = $1`
	guesser := app.reachesSecondStep()
	guess := func() response {
		return guesser.send("POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
	}
	for range 4 {
		guess().is(401, "invalid_code")
	}
	if r := app.want(200, "GET", twoStep, nil); r.value("wrong_codes") != nil || in.count(waits, app.userID) != 0 {
		t.Errorf("before the wait = %s", r.body)
	}
	guess().is(401, "invalid_code")
	guess().is(429, "rate_limited")
	recorded := in.text(`SELECT concat_ws(' ', actor_type, resource_name, metadata::text, host(ip)) FROM audit_events WHERE action = 'account.two_step_wait'`)
	if recorded != "system "+app.email+` {"wrong_codes": 5} `+guesser.ip {
		t.Errorf("recorded = %s", recorded)
	}
	r := app.want(200, "GET", twoStep, nil)
	if at, err := time.Parse(time.RFC3339, r.str("wrong_codes.at")); err != nil || time.Since(at) > time.Minute || r.str("wrong_codes.ip") != guesser.ip || r.str("wrong_codes.user_agent") == "" || r.value("notice_pending") != true {
		t.Errorf("the owner reads %s", r.body)
	}
	line := regexp.MustCompile(`\{[^\n]*"msg":"an account has to wait after wrong codes"[^\n]*`).FindString(in.logs.String())
	var logged map[string]any
	if err := json.Unmarshal([]byte(line), &logged); err != nil || logged["level"] != "WARN" || logged["user_id"] != app.userID || logged["wrong_codes"] != 5.0 || logged["request_id"] == "" || len(logged) != 6 {
		t.Errorf("logged = %s", line)
	}

	in.exec(`UPDATE authenticator_apps SET blocked_until = now()`)
	guess().is(401, "invalid_code")
	if n := in.count(waits, app.userID); n != 2 {
		t.Errorf("two waits were recorded %d times", n)
	}
	zoe := in.register("zoe", nil).setsUpApp()
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
		VALUES ('account.two_step_wait', 'system', 'Parcel', 'account', $1, now() - interval '31 days')`, zoe.userID)
	if r := zoe.want(200, "GET", twoStep, nil); r.value("wrong_codes") != nil || r.value("notice_pending") != false {
		t.Errorf("after a month = %s", r.body)
	}
}

func TestEveryStepIsLimited(t *testing.T) {
	t.Parallel()
	in, admin := startWithPasskeys(t)
	mira := in.register("mira", nil)
	for _, step := range []struct {
		by   *client
		path string
		body any
	}{
		{in.visitor(), "/auth/attempt/code", with("recovery_code", "0000-0000-0000-0000")},
		{in.visitor(), "/auth/attempt/passkey", object{"credential": object{}}},
		{in.visitor(), "/auth/attempt/passkey/challenge", nil},
		{in.visitor(), "/auth/passkey/challenge", nil},
		{mira, authenticatorApp, nil},
		{mira, authenticatorApp + "/confirm", object{"code": "000000"}},
		{mira, recoveryCodes, nil},
		{mira, "/me/passkeys/challenge", nil},
		{mira, "/me/passkeys", object{"name": "Laptop", "credential": object{}}},
		{in.visitor(), checkRecovery, object{"token": "unknown"}},
		{in.visitor(), useRecovery, recovering("unknown", newSecret)},
		{admin, recoveryLink(mira.userID), nil},
	} {
		step.by.ip = in.visitor().ip
		step.by.limited(step.path, step.body)
	}
}

func TestTheSecondStepIsLimitedForEachSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	app := in.register("mira", nil).setsUpApp()
	guesser, tried := app.reachesSecondStep(), 0
	for ; tried < 30; tried++ {
		guesser.ip = in.visitor().ip
		if guesser.send("POST", "/auth/attempt/code", with("recovery_code", "0000-0000-0000-0000")).StatusCode == 429 {
			break
		}
	}
	if tried < 10 || tried == 30 {
		t.Errorf("a sign-in was limited after %d wrong codes", tried)
	}
	app.entersWith("recovery_code", app.codes[0])
}

func TestRecoveryCodesWorkOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	app := in.register("mira", nil).setsUpApp()
	shape := regexp.MustCompile(`^[0-9a-hjkmnp-tv-z]{4}(-[0-9a-hjkmnp-tv-z]{4}){3}$`)
	if len(app.codes) != 10 || slices.ContainsFunc(app.codes, func(c string) bool { return !shape.MatchString(c) }) || len(slices.Compact(slices.Sorted(slices.Values(app.codes)))) != 10 {
		t.Fatalf("codes = %v", app.codes)
	}
	b := app.reachesSecondStep()
	copied := "Cookie: parcel_sign_in=" + b.attemptCookie()
	b.want(200, "POST", "/auth/attempt/code", with("recovery_code", app.codes[0]))
	in.visitor().refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("recovery_code", app.codes[9]), copied)
	if r := b.want(200, "GET", twoStep, nil); r.value("used_recovery_code") != true || r.value("recovery_codes.left") != 9.0 || r.value("recovery_codes.total") != 10.0 {
		t.Errorf("after one code = %s", r.body)
	}
	thief := app.reachesSecondStep()
	thief.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("recovery_code", app.codes[0]))
	thief.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.codes[1]))
	thief.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("recovery_code", app.fresh()))
	typed := strings.ToUpper(strings.ReplaceAll(strings.ReplaceAll(app.codes[1], "-", " "), "0", "o"))
	thief.want(200, "POST", "/auth/attempt/code", with("recovery_code", typed))

	browsers := []*client{app.reachesSecondStep(), app.reachesSecondStep(), app.reachesSecondStep()}
	if results := in.atOnce(`recovery_codes`, browsers, enters(with("recovery_code", app.codes[2]))); !slices.Equal(results, []int{200, 401, 401}) {
		t.Errorf("one code at the same time = %v", results)
	}

	zoe := in.register("zoe", nil).setsUpApp()
	zoe.reachesSecondStep().refused(401, "invalid_code", "POST", "/auth/attempt/code", with("recovery_code", app.codes[3]))
	fresh := app.want(200, "POST", recoveryCodes, nil).items("recovery_codes", "")
	b = app.reachesSecondStep()
	b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("recovery_code", app.codes[3]))
	b.want(200, "POST", "/auth/attempt/code", with("recovery_code", fresh[3]))
	in.exec(`UPDATE recovery_codes SET used_at = now() WHERE user_id = $1`, app.userID)
	b = app.reachesSecondStep()
	if methods := b.attempt().items("second_step.methods", ""); !slices.Equal(methods, []string{"authenticator_app"}) {
		t.Errorf("methods without codes = %v", methods)
	}
	b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("recovery_code", fresh[4]))
	thief.setsUpApp()
	if r := thief.want(200, "GET", twoStep, nil); r.value("used_recovery_code") != true {
		t.Errorf("after adding a method = %s", r.body)
	}
}

func TestTheSecondStepCannotBeSkipped(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	app := in.register("mira", nil).setsUpApp()
	b := app.reachesSecondStep()
	in.visitor().refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	b.refused(409, "sign_in_stopped", "POST", "/auth/attempt/register", object{"name": "Thief"})
	b.refused(409, "sign_in_stopped", "POST", "/auth/attempt/connect", app.credentials())
	b.refused(422, "validation_failed", "POST", "/auth/attempt/code", with("password", app.fresh()))
	b.refused(401, "unauthenticated", "GET", "/me", nil)
	in.exec(`UPDATE sign_in_attempts SET expires_at = now() - interval '1 second'`)
	b.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	b.wantStep("none", b.step())

	connecting := in.visitor()
	connecting.wantStep("connect", idp.as("subject-thief", "thief@provider.test", true).signIn(connecting))
	connecting.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))

	thief := app.reachesSecondStep()
	app.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": "another long password"})
	thief.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
}

func TestProvidersAskForTheSecondStep(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	app := mira.setsUpApp()
	b := mira.browser()
	b.wantStep("second_step", idp.as("subject-mira", mira.email, true).signIn(b))
	if r := b.attempt(); r.str("provider.id") != idp.id || r.value("reported") != nil {
		t.Errorf("attempt = %s", r.body)
	}
	b.refused(401, "unauthenticated", "GET", "/me", nil)
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	if b.signedInAs() != mira.userID || in.count(`SELECT count(*) FROM sessions WHERE provider_id = $1 AND second_step IS NOT NULL`, idp.id) != 2 {
		t.Error("the session does not belong to the provider")
	}

	zoe := in.register("zoe", nil).setsUpApp()
	b = zoe.browser()
	b.wantStep("connect", idp.as("subject-zoe", "zoe@provider.test", true).signIn(b))
	b.refused(401, "second_step_required", "POST", "/auth/attempt/connect", zoe.credentials())
	if in.connected(zoe.userID) != 0 {
		t.Fatal("the provider was connected before the second step")
	}
	b.wantStep("second_step", b.step())
	b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", zoe.wrong()))
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", zoe.fresh()))
	if in.connected(zoe.userID) != 1 {
		t.Error("the provider was not connected after the second step")
	}
	b = zoe.browser()
	b.wantStep("second_step", idp.signIn(b))
	idp.admin.want(200, "PATCH", identityProviders+"/"+idp.id, object{"enabled": false})
	b.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", zoe.fresh()))
}

func TestASecondStepIsNoRecentSignIn(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	app := mira.setsUpApp()
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	finishes := func(ago time.Duration) *client {
		idp.SignInAs(openidtest.Claims{"sub": "subject-mira", "email": mira.email, "email_verified": true, "auth_time": time.Now().Add(-ago).Unix()})
		b := mira.browser()
		b.wantStep("second_step", idp.signIn(b))
		b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
		return b
	}
	old := finishes(48 * time.Hour)
	old.want(200, "GET", "/me", nil)
	old.refused(403, "recent_sign_in_required", "GET", "/admin/authentication", nil)
	old.refused(403, "recent_sign_in_required", "POST", authenticatorApp, nil)
	recent := finishes(time.Minute)
	recent.want(200, "GET", "/admin/authentication", nil)
	recent.want(200, "POST", authenticatorApp, nil)

	olive := in.register("olive", nil).setsUpApp()
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, olive.userID)
	idp.SignInAs(openidtest.Claims{"sub": "subject-olive", "email": olive.email, "email_verified": true, "auth_time": time.Now().Add(-48 * time.Hour).Unix()})
	b := olive.browser()
	b.wantStep("connect", idp.signIn(b))
	b.refused(401, "second_step_required", "POST", "/auth/attempt/connect", olive.credentials())
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", olive.fresh()))
	b.want(200, "GET", "/admin/authentication", nil)
}

func TestInvitationsSurviveTheSecondStep(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	owner := in.tenant("olive")
	mira := idp.registers("mira")
	app := mira.setsUpApp()
	b := mira.browser()
	b.wantStep("second_step", idp.signIn(b, owner.invite(mira.email, "viewer")))
	members := `SELECT count(*) FROM memberships WHERE organization_id = $1 AND user_id = $2`
	if in.count(members, owner.org, mira.userID) != 0 {
		t.Error("joined before the second step")
	}
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	if in.count(members, owner.org, mira.userID) != 1 {
		t.Error("did not join after the second step")
	}
}

func TestADisabledAccountIsToldOnlyAfterTheSecondStep(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	owner := in.tenant("olive")
	app := owner.setsUpApp()
	owner.arrives(idp.as("subject-olive", owner.email, true).Authorize(t, owner.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url")))
	owner.put("a.txt", harmless)
	in.report(owner.publicURL("a.txt"), "other")
	admin.act(admin.onlyCase(""), object{"action": "suspend_owner", "disable_accounts": true, "note": "internal reasoning", "owner_notice": "Write to us."})

	b := app.reachesSecondStep()
	if r := b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong())); strings.Contains(string(r.body), "disabled") {
		t.Errorf("a wrong code tells it: %s", r.body)
	}
	if r := b.attempt(); r.value("notice") != nil {
		t.Errorf("the attempt tells it: %s", r.body)
	}
	if r := b.refused(403, "account_disabled", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh())); r.str("notice") != "Write to us." {
		t.Errorf("answer = %s", r.body)
	}
	b.refused(401, "unauthenticated", "GET", "/me", nil)
	b = owner.browser()
	b.wantStep("second_step", idp.signIn(b))
	b.refused(403, "account_disabled", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
}

func TestTurningItOnEndsOtherSessions(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, bystander := in.register("mira", nil), in.register("zoe", nil)
	old := mira.browser()
	old.want(200, "POST", "/auth/login", mira.credentials())
	key := mira.want(200, "POST", authenticatorApp, nil).str("key")
	r := mira.want(200, "POST", authenticatorApp+"/confirm", object{"code": codeAt(t, key, time.Now())})
	if r.value("ended_sessions") != 1.0 {
		t.Errorf("answer = %s", r.body)
	}
	old.refused(401, "unauthenticated", "GET", "/me", nil)
	mira.want(200, "GET", "/me", nil)
	bystander.want(200, "GET", "/me", nil)
	if n := in.count(`SELECT count(*) FROM sessions s WHERE uses_two_step(s.user_id) AND s.second_step IS NULL`); n != 0 {
		t.Errorf("%d sessions without a second step are left", n)
	}
}

func TestRemovingAMethodEndsItsSessions(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil)
	app, stolen, spare := mira.setsUpApp(), mira.addsPasskey(), mira.addsPasskey()
	withPasskey := func(p *passkeyOwner) *client {
		b := mira.browser()
		p.signs(b, b.challenge("/auth/passkey")).is(200, "")
		return b
	}
	after := func(change string, ended *client, open ...*client) {
		t.Helper()
		ended.refused(401, "unauthenticated", "GET", "/me", nil)
		for i, b := range open {
			if r := b.send("GET", "/me", nil); r.StatusCode != 200 {
				t.Errorf("%s ended session %d of the others", change, i)
			}
		}
	}
	thief, second, own := withPasskey(stolen), mira.reachesSecondStep(), withPasskey(spare)
	stolen.signs(second, second.challenge("/auth/attempt/passkey")).is(200, "")
	other, phone, code := withPasskey(spare), mira.entersWith("authenticator_app", app.fresh()), mira.entersWith("recovery_code", app.codes[0])
	removes := func(path string, sessions float64) {
		t.Helper()
		if r := own.want(200, "DELETE", path, nil); r.value("ended_sessions") != sessions {
			t.Errorf("DELETE %s = %s, want %v ended sessions", path, r.body, sessions)
		}
	}

	removes("/me/passkeys/"+stolen.id, 3)
	after("removing a passkey", thief, own, other, phone, code)
	second.refused(401, "unauthenticated", "GET", "/me", nil)
	mira.refused(401, "unauthenticated", "GET", "/me", nil)

	replaced := &authenticator{client: own, key: own.want(200, "POST", authenticatorApp, nil).str("key")}
	if r := own.want(200, "POST", authenticatorApp+"/confirm", object{"code": replaced.now()}); r.value("ended_sessions") != 1.0 {
		t.Errorf("replacing the app = %s", r.body)
	}
	after("replacing the app", phone, own, other, code)

	phone = mira.entersWith("authenticator_app", replaced.fresh())
	removes(authenticatorApp, 1)
	after("removing the app", phone, own, other, code)
	removes("/me/passkeys/"+spare.id, 1)
	after("removing the last method", other, own, code)
}

func TestRemovingAMethodEndsTheSessionThatAddedIt(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	for i, enter := range []func(app *authenticator, key *passkeyOwner) *client{
		func(app *authenticator, _ *passkeyOwner) *client {
			return app.entersWith("recovery_code", app.codes[1])
		},
		func(app *authenticator, _ *passkeyOwner) *client {
			return app.entersWith("authenticator_app", app.fresh())
		},
		func(_ *authenticator, key *passkeyOwner) *client {
			b := key.browser()
			key.signs(b, b.challenge("/auth/passkey")).is(200, "")
			return b
		},
	} {
		for added, add := range map[string]func(*client) string{
			"app":     func(b *client) string { b.setsUpApp(); return authenticatorApp },
			"passkey": func(b *client) string { return "/me/passkeys/" + b.addsPasskey().id },
		} {
			mira := in.register(fmt.Sprintf("mira-%d-%s", i, added), nil)
			app, key := mira.setsUpApp(), mira.addsPasskey()
			own, thief := app.entersWith("recovery_code", app.codes[0]), enter(app, key)
			if r := own.want(200, "DELETE", add(thief), nil); r.value("ended_sessions") != 1.0 {
				t.Errorf("thief %d, removing the unknown %s = %s", i, added, r.body)
			}
			if r := thief.send("GET", "/me", nil); r.StatusCode != 401 {
				t.Errorf("thief %d is still signed in after their %s is gone", i, added)
			}
			own.want(200, "GET", "/me", nil)
		}
	}
}

func TestAStolenPasskeyCannotHideBehindANewApp(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil)
	app, stolen := mira.setsUpApp(), mira.addsPasskey()
	own, thief := app.entersWith("recovery_code", app.codes[0]), mira.browser()
	stolen.signs(thief, thief.challenge("/auth/passkey")).is(200, "")
	thief.setsUpApp()
	if r := own.want(200, "DELETE", "/me/passkeys/"+stolen.id, nil); r.value("ended_sessions") != 1.0 {
		t.Errorf("removing the stolen passkey = %s", r.body)
	}
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestOnlyLiveSessionsAreCounted(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil)
	signsInThreeTimes := func(enter func(*client)) {
		t.Helper()
		for _, change := range []string{`user_agent = 'live'`, `expires_at = now() - interval '1 second'`, `last_seen_at = now() - interval '7 days'`} {
			b := mira.browser()
			enter(b)
			in.exec(`UPDATE sessions SET `+change+` WHERE token_hash = sha256(convert_to($1, 'UTF8'))`, b.cookie("parcel_session"))
		}
	}
	onlyOne := func(r response) {
		t.Helper()
		if left := in.count(`SELECT count(*) FROM sessions WHERE user_id = $1`, mira.userID); r.value("ended_sessions") != 1.0 || left != 1 {
			t.Errorf("%s %s = %s, %d sessions are left", r.Request.Method, r.Request.URL.Path, r.body, left)
		}
	}
	signsInThreeTimes(func(b *client) { b.want(200, "POST", "/auth/login", mira.credentials()) })
	p := &passkeyOwner{client: mira, device: passkeytest.New(t, localOrigin)}
	added := mira.want(201, "POST", "/me/passkeys", mira.creates(p.device))
	onlyOne(added)
	signsInThreeTimes(func(b *client) { p.signs(b, b.challenge("/auth/passkey")).is(200, "") })
	onlyOne(mira.want(200, "DELETE", "/me/passkeys/"+added.str("passkey.id"), nil))
}

func TestMethodsNeedARecentSignIn(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_PUBLIC_URL="+localOrigin)
	in.firstAccount()
	mira := in.register("mira", nil)
	mira.setsUpApp()
	mira.ages()
	for _, r := range [][2]string{
		{"POST", authenticatorApp}, {"POST", authenticatorApp + "/confirm"}, {"DELETE", authenticatorApp}, {"POST", recoveryCodes},
		{"POST", "/me/passkeys/challenge"}, {"POST", "/me/passkeys"}, {"DELETE", "/me/passkeys/" + mira.userID},
	} {
		mira.refused(403, "recent_sign_in_required", r[0], r[1], nil)
	}
	if r := mira.want(200, "GET", twoStep, nil); r.value("on") != true || r.value("recovery_codes.left") != 10.0 {
		t.Errorf("after = %s", r.body)
	}
	tn := in.tenant("olive")
	_, token := tn.key([]string{"org:read"}, nil)
	in.keyClient(token).refused(403, "session_required", "GET", twoStep, nil)
	in.keyClient(token).refused(403, "session_required", "POST", authenticatorApp, nil)
	in.keyClient(token).refused(403, "session_required", "DELETE", "/me/sessions", nil)
}

func TestAuthenticatorAppsSurviveANewSecretKey(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	app := in.register("mira", nil).setsUpApp()
	old := in.env["PARCEL_SECRET_KEY"]
	in.boot("PARCEL_SECRET_KEY="+strings.Repeat("n", 32), "PARCEL_SECRET_KEY_PREVIOUS="+old)
	in.boot("PARCEL_SECRET_KEY_PREVIOUS=")
	app.reachesSecondStep().want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))

	in.boot("PARCEL_SECRET_KEY=" + strings.Repeat("o", 32))
	b := app.reachesSecondStep()
	b.refused(500, "internal_error", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	b.want(200, "POST", "/auth/attempt/code", with("recovery_code", app.codes[0]))
	again := b.setsUpApp()
	again.reachesSecondStep().want(200, "POST", "/auth/attempt/code", with("authenticator_app", again.fresh()))
}
