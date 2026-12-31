package httpapi_test

import (
	"strings"
	"testing"
	"time"
)

const (
	checkRecovery = "/auth/recovery-links/check"
	useRecovery   = "/auth/recovery-links/use"
	newSecret     = "another long password"
)

func recoveryLink(accountID string) string { return "/admin/accounts/" + accountID + "/recovery-link" }

func (c *client) recovers(account *client) (token string) {
	c.in.t.Helper()
	address := c.want(201, "POST", recoveryLink(account.userID), nil).str("url")
	token, found := strings.CutPrefix(address, c.in.env["PARCEL_PUBLIC_URL"]+"/recover#")
	if !found || len(token) != 43 {
		c.in.t.Fatalf("url = %s", address)
	}
	return token
}

func (c *client) linkOf(account *client) any {
	c.in.t.Helper()
	return c.want(200, "GET", "/admin/accounts?email="+account.email, nil).value("data.0.recovery_link_expires_at")
}

func recovering(token, password string) object {
	return object{"token": token, "new_password": password}
}

func (c *client) hasNoPassword() {
	c.in.t.Helper()
	c.in.exec(`UPDATE users SET password_hash = NULL, password_changed_at = NULL WHERE id = $1`, c.userID)
}

func (in *instance) invalid(token string) {
	in.t.Helper()
	const detail = "This recovery link has expired, was replaced or revoked, or was already used."
	b := in.visitor()
	for _, r := range []response{
		b.refused(404, "recovery_link_invalid", "POST", checkRecovery, object{"token": token}),
		b.refused(404, "recovery_link_invalid", "POST", useRecovery, recovering(token, newSecret)),
	} {
		if r.str("detail") != detail {
			in.t.Errorf("%s says %s", r.Request.URL.Path, r.body)
		}
	}
}

func (in *instance) recorded(action string) string {
	in.t.Helper()
	return in.text(`SELECT coalesce(string_agg(concat_ws(' ', actor_type, actor_id, resource_type, resource_id, resource_name, metadata::text), ', ' ORDER BY created_at), '')
		FROM audit_events WHERE action = $1`, action)
}

func TestARecoveryLinkForALostPasskey(t *testing.T) {
	t.Parallel()
	in, admin := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	app := p.setsUpApp()
	zoe := in.register("zoe", nil)
	other := app.entersWith("recovery_code", p.codes[0])
	pending := p.reachesSecondStep()
	p.hasNoPassword()
	admin.refused(409, "last_sign_in_method", "DELETE", "/admin/accounts/"+p.userID+"/two-step", nil)
	if got := admin.linkOf(p.client); got != nil {
		t.Errorf("before the link = %v", got)
	}

	issued := admin.want(201, "POST", recoveryLink(p.userID), nil)
	_, token, _ := strings.Cut(issued.str("url"), "#")
	ends, err := time.Parse(time.RFC3339, issued.str("expires_at"))
	if left := time.Until(ends); err != nil || left > 24*time.Hour || left < 24*time.Hour-time.Minute || issued.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("issued = %s %v", issued.body, issued.Header)
	}
	if got := admin.linkOf(p.client); got != issued.str("expires_at") {
		t.Errorf("the administrator reads %v, want %s", got, issued.str("expires_at"))
	}
	if got, want := in.recorded("account.recovery_link_create"), "user "+admin.userID+" account "+p.userID+` mira@example.test {"replaced": false}`; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}

	b := in.visitor()
	for range 2 {
		if r := b.want(204, "POST", checkRecovery, object{"token": token}); len(r.body) != 0 {
			t.Errorf("the check says %s", r.body)
		}
	}
	p.want(200, "GET", "/me", nil)
	for _, weak := range []string{"", "too short", strings.Repeat("x", 257)} {
		if r := b.refused(422, "validation_failed", "POST", useRecovery, recovering(token, weak)); r.str("errors.0.field") != "new_password" {
			t.Errorf("a password of %d bytes = %s", len(weak), r.body)
		}
	}
	if r := b.want(204, "POST", useRecovery, recovering(token, newSecret)); len(r.body) != 0 || len(r.Cookies()) != 1 || r.Cookies()[0].Name != "parcel_device" {
		t.Errorf("using it = %s %v", r.body, r.Cookies())
	}

	for _, ended := range []*client{p.client, other, b} {
		ended.refused(401, "unauthenticated", "GET", "/me", nil)
	}
	zoe.want(200, "GET", "/me", nil)
	admin.want(200, "GET", "/me", nil)
	pending.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("recovery_code", p.codes[1]))
	p.signs(b, b.challenge("/auth/passkey")).is(401, "passkey_refused")
	b.refused(401, "invalid_credentials", "POST", "/auth/login", p.credentials())
	b.want(200, "POST", "/auth/login", object{"email": p.email, "password": newSecret})
	r := b.want(200, "GET", twoStep, nil)
	if at, err := time.Parse(time.RFC3339, r.str("reset_at")); err != nil || time.Since(at) > time.Minute || r.value("on") != false || r.value("notice_pending") != true || r.str("reset_by") != "recovery_link" ||
		r.value("recovery_codes") != nil || r.value("authenticator_app") != nil || len(r.items("passkeys", "id")) != 0 {
		t.Errorf("after = %s", r.body)
	}
	if n := in.count(`SELECT count(*) FROM recovery_codes`); n != 0 {
		t.Errorf("%d recovery codes are left", n)
	}
	want := "user " + p.userID + " account " + p.userID + ` mira@example.test {"methods": ["authenticator_app", "passkey"], "issued_by": "` + admin.userID + `", "issued_by_name": "admin"}`
	if got := in.recorded("account.recovery_link_use"); got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if got := admin.linkOf(p.client); got != nil {
		t.Errorf("after the link was used = %v", got)
	}
	in.invalid(token)
	b.ip = in.visitor().ip
	b.addsPasskey()
	if r := b.want(200, "GET", twoStep, nil); r.value("on") != true || r.value("reset_at") != nil || r.value("reset_by") != nil {
		t.Errorf("on again = %s", r.body)
	}
}

func TestARecoveryLinkForAForgottenPassword(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	olive := in.tenant("olive")
	_, key := olive.key([]string{"org:read"}, nil)
	olive.refused(422, "validation_failed", "POST", "/orgs", object{"name": "Recover", "slug": "recover"})
	changed := olive.want(200, "GET", "/me", nil).str("user.password_changed_at")
	in.visitor().want(204, "POST", useRecovery, recovering(admin.recovers(olive.client), newSecret))
	olive.refused(401, "unauthenticated", "GET", "/me", nil)
	in.keyClient(key).want(200, "GET", "/orgs/"+olive.org, nil)
	if r := olive.want(200, "POST", "/auth/login", object{"email": olive.email, "password": newSecret}); r.str("user.password_changed_at") == changed {
		t.Error("the password still has its old date")
	}
	if r := olive.want(200, "GET", twoStep, nil); r.value("reset_at") == nil || r.value("reset_by") != "recovery_link" || r.value("notice_pending") != true {
		t.Errorf("the person is not told: %s", r.body)
	}
	if got := in.recorded("account.recovery_link_use"); !strings.HasSuffix(got, `{"methods": [], "issued_by": "`+admin.userID+`", "issued_by_name": "admin"}`) {
		t.Errorf("recorded = %s", got)
	}
	olive.setsUpApp()
	admin.want(204, "DELETE", "/admin/accounts/"+olive.userID+"/two-step", nil)
	olive.want(200, "POST", "/auth/login", object{"email": olive.email, "password": newSecret})
	if r := olive.want(200, "GET", twoStep, nil); r.value("reset_by") != "administrator" {
		t.Errorf("after a reset that came later: %s", r.body)
	}
}

func TestRecoveryLinksThatDoNotWork(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	zoe := in.register("zoe", nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
	for name, ends := range map[string]func(mira *client, token string){
		"used": func(_ *client, token string) {
			in.visitor().want(204, "POST", useRecovery, recovering(token, secret))
		},
		"expired": func(mira *client, _ string) {
			in.exec(`UPDATE recovery_links SET expires_at = now() WHERE user_id = $1`, mira.userID)
		},
		"revoked": func(mira *client, _ string) {
			admin.want(204, "DELETE", recoveryLink(mira.userID), nil)
			if got, want := in.recorded("account.recovery_link_revoke"), "user "+admin.userID+" account "+mira.userID+" "+mira.email+" {}"; !strings.Contains(got, want) {
				t.Errorf("recorded = %s, want %s", got, want)
			}
		},
		"new-password": func(mira *client, _ string) {
			mira.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": secret})
			if got, want := in.recorded("account.recovery_link_revoke"), "user "+mira.userID+" account "+mira.userID+" "+mira.email+" {}"; !strings.Contains(got, want) {
				t.Errorf("recorded = %s, want %s", got, want)
			}
		},
	} {
		mira := in.register(name, nil)
		token := zoe.recovers(mira)
		ends(mira, token)
		in.invalid(token)
		if got := admin.linkOf(mira); got != nil {
			t.Errorf("%s: the administrator still reads %v", name, got)
		}
		admin.refused(404, "not_found", "DELETE", recoveryLink(mira.userID), nil)
		in.visitor().want(200, "POST", "/auth/login", mira.credentials())
	}

	mira := in.register("mira", nil)
	first := admin.recovers(mira)
	second := zoe.recovers(mira)
	if got := in.recorded("account.recovery_link_create"); !strings.HasSuffix(got, "user "+zoe.userID+" account "+mira.userID+` mira@example.test {"replaced": true}`) {
		t.Errorf("recorded = %s", got)
	}
	in.invalid(first)
	in.visitor().want(204, "POST", checkRecovery, object{"token": second})
	if _, err := in.pool.Exec(t.Context(), `INSERT INTO recovery_links (user_id, selector, token_hash, issued_by, expires_at)
		VALUES ($1, 'selector', sha256('token'), $2, now() + interval '1 day')`, mira.userID, admin.userID); err == nil {
		t.Error("the database lets two links wait for one account")
	}
	for _, unknown := range []string{"", "x", strings.Repeat("x", 43), first[:16] + second[16:], second[:16] + first[16:], second[:16], second + "x", second[:42], "\x00" + second[1:]} {
		in.invalid(unknown)
	}

	for name, change := range map[string]struct{ off, on, account string }{
		"the account is disabled":            {`UPDATE users SET disabled_at = now() WHERE id = $1`, `UPDATE users SET disabled_at = NULL WHERE id = $1`, mira.userID},
		"the issuer is disabled":             {`UPDATE users SET disabled_at = now() WHERE id = $1`, `UPDATE users SET disabled_at = NULL WHERE id = $1`, zoe.userID},
		"the issuer is no administrator now": {`UPDATE users SET instance_admin = false WHERE id = $1`, `UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID},
	} {
		in.exec(change.off, change.account)
		in.invalid(second)
		if got := admin.linkOf(mira); got != nil {
			t.Errorf("%s: the administrator reads %v", name, got)
		}
		in.exec(change.on, change.account)
		in.visitor().want(204, "POST", checkRecovery, object{"token": second})
	}
	in.visitor().want(204, "POST", useRecovery, recovering(second, newSecret))
	in.visitor().want(200, "POST", "/auth/login", object{"email": mira.email, "password": newSecret})

	third := admin.recovers(mira)
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, mira.userID)
	admin.want(204, "DELETE", recoveryLink(mira.userID), nil)
	in.exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, mira.userID)
	in.invalid(third)
}

func TestRecoveryLinksEndWithThePasswordOfTheirCreator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, mira, olive := in.firstAccount(), in.register("zoe", nil), in.register("mira", nil), in.register("olive", nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
	works := func(token string) {
		t.Helper()
		in.visitor().want(204, "POST", checkRecovery, object{"token": token})
	}
	another := admin.recovers(olive)

	before := zoe.recovers(mira)
	works(before)
	zoe.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": newSecret})
	in.invalid(before)
	if got := admin.linkOf(mira); got != nil {
		t.Errorf("the administrator still reads %v", got)
	}

	after := zoe.recovers(mira)
	works(after)
	in.visitor().want(204, "POST", useRecovery, recovering(admin.recovers(zoe), secret))
	in.invalid(after)
	in.visitor().want(200, "POST", "/auth/login", mira.credentials())
	works(another)
	admin.hasNoPassword()
	works(another)
}

func TestWhoGetsARecoveryLink(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	mira := in.register("mira", nil)
	for _, id := range []string{admin.userID, strings.ToUpper(admin.userID)} {
		admin.refused(403, "self_recovery", "POST", recoveryLink(id), nil)
	}
	mira.refused(403, "instance_admin_required", "POST", recoveryLink(admin.userID), nil)
	mira.refused(403, "instance_admin_required", "POST", recoveryLink(mira.userID), nil)
	mira.refused(403, "instance_admin_required", "DELETE", recoveryLink(mira.userID), nil)
	in.visitor().refused(401, "unauthenticated", "POST", recoveryLink(mira.userID), nil)
	admin.refused(403, "cross_origin_request", "POST", recoveryLink(mira.userID), nil, "Sec-Fetch-Site: cross-site")
	if _, err := in.pool.Exec(t.Context(), `INSERT INTO recovery_links (user_id, selector, token_hash, issued_by, expires_at)
		VALUES ($1, 'selector', sha256('token'), $1, now() + interval '1 day')`, admin.userID); err == nil {
		t.Error("the database lets an administrator recover their own account")
	}
	for _, id := range []string{idp.id, "mira"} {
		admin.refused(404, "not_found", "POST", recoveryLink(id), nil)
		admin.refused(404, "not_found", "DELETE", recoveryLink(id), nil)
	}
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, mira.userID)
	admin.refused(409, "account_disabled", "POST", recoveryLink(mira.userID), nil)
	in.exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, mira.userID)

	olive := idp.registers("olive")
	admin.refused(409, "provider_sign_in", "POST", recoveryLink(olive.userID), nil)
	olive.addsPasskey()
	admin.refused(409, "provider_sign_in", "POST", recoveryLink(olive.userID), nil)
	if n := in.count(`SELECT count(*) FROM recovery_links`) + in.count(`SELECT count(*) FROM audit_events WHERE action LIKE 'account.recovery_link%'`); n != 0 {
		t.Errorf("refused requests left %d rows", n)
	}
	idp.turns(false)
	admin.ip = in.visitor().ip
	token := admin.recovers(olive)
	idp.turns(true)
	in.invalid(token)
	if got := admin.linkOf(olive); got != nil {
		t.Errorf("while the provider is on again, the administrator reads %v", got)
	}
	idp.turns(false)
	in.visitor().want(204, "POST", useRecovery, recovering(token, newSecret))
	idp.turns(true)
	admin.recovers(olive)
	admin.recovers(mira)
}

func TestRecoveryLinksStaySecret(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira := in.firstAccount(), in.register("mira", nil)
	token := admin.recovers(mira)
	b := in.visitor()
	b.want(204, "POST", checkRecovery, object{"token": token})
	b.want(204, "POST", useRecovery, recovering(token, newSecret))
	in.invalid(token)

	again := []string{"Idempotency-Key: recovery"}
	_, kept, _ := strings.Cut(admin.want(201, "POST", recoveryLink(mira.userID), nil, again...).str("url"), "#")
	admin.refused(409, "idempotency_secret_not_replayable", "POST", recoveryLink(mira.userID), nil, again...)
	b.want(204, "POST", checkRecovery, object{"token": kept})
	admin.want(200, "GET", "/admin/accounts?email="+mira.email, nil)
	admin.want(204, "DELETE", recoveryLink(mira.userID), nil)
	b.want(200, "POST", "/auth/login", object{"email": mira.email, "password": newSecret})

	places := map[string]string{"the log": in.logs.String()}
	for _, table := range []string{"audit_events", "recovery_links", "idempotency_keys", "users", "sessions"} {
		places[table] = in.text(`SELECT coalesce(string_agg(t::text, ' '), '') FROM ` + table + ` t`)
	}
	for place, text := range places {
		for _, private := range []string{token, token[16:], kept, kept[16:], newSecret} {
			if strings.Contains(text, private) {
				t.Errorf("%s holds %q", place, private)
			}
		}
	}
	for _, place := range []string{"the log", "audit_events", "idempotency_keys"} {
		if places[place] == "" {
			t.Errorf("%s is empty", place)
		}
	}
	if strings.Contains(places["audit_events"], token[:16]) || strings.Contains(places["the log"], token[:16]) {
		t.Error("the start of the token was recorded")
	}
}

func TestOneRecoveryLinkAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira := in.firstAccount(), in.register("mira", nil)
	token := admin.recovers(mira)
	browsers := []*client{in.visitor(), in.visitor(), in.visitor()}
	password := func(b *client) string { return "password for " + b.ip }
	results := in.atOnce(`users WHERE email = 'mira@example.test'`, browsers, func(b *client) response {
		return b.send("POST", useRecovery, recovering(token, password(b)))
	})
	if results[0] != 204 || results[1] != 404 || results[2] != 404 {
		t.Errorf("results = %v", results)
	}
	entered := 0
	for _, b := range browsers {
		if b.send("POST", "/auth/login", object{"email": mira.email, "password": password(b)}).StatusCode == 200 {
			entered++
		}
	}
	if uses := in.count(`SELECT count(*) FROM audit_events WHERE action = 'account.recovery_link_use'`); entered != 1 || uses != 1 {
		t.Errorf("%d passwords work after %d uses", entered, uses)
	}
}

func TestTwoRecoveryLinksAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, mira := in.firstAccount(), in.register("zoe", nil), in.register("mira", nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
	answers := map[*client]*response{admin: {}, zoe: {}}
	results := in.atOnce(`users WHERE email = 'mira@example.test'`, []*client{admin, zoe}, func(b *client) response {
		*answers[b] = b.send("POST", recoveryLink(mira.userID), nil)
		return *answers[b]
	})
	if results[0] != 201 || results[1] != 201 {
		t.Fatalf("results = %v", results)
	}
	working := 0
	for _, r := range answers {
		_, token, _ := strings.Cut(r.str("url"), "#")
		if in.visitor().send("POST", checkRecovery, object{"token": token}).StatusCode == 204 {
			working++
		}
	}
	if working != 1 {
		t.Errorf("%d links work, want 1", working)
	}
}

func TestARecoveryLinkThatEndsWhileItIsUsed(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	for name, change := range map[string]string{
		"revoked":  `DELETE FROM recovery_links WHERE user_id = $1`,
		"expired":  `UPDATE recovery_links SET expires_at = now() WHERE user_id = $1`,
		"replaced": `UPDATE recovery_links SET token_hash = sha256('another') WHERE user_id = $1`,
		"disabled": `UPDATE users SET disabled_at = now() WHERE id = $1`,
	} {
		mira := in.register(name, nil)
		token := admin.recovers(mira)
		r := in.changesDuring(func() response { return in.visitor().send("POST", useRecovery, recovering(token, newSecret)) }, mira.userID, change, mira.userID)
		if r.StatusCode != 404 || r.str("code") != "recovery_link_invalid" {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
		in.exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, mira.userID)
		mira.want(200, "GET", "/me", nil)
		in.visitor().want(200, "POST", "/auth/login", mira.credentials())
	}
}

func TestAdministratorsRecoverEachOtherAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe := in.firstAccount(), in.register("zoe", nil)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
	zoe.recovers(admin)
	for _, r := range in.inTurn(`recovery_links WHERE user_id = $1`, admin.userID,
		func() response { return zoe.send("POST", recoveryLink(admin.userID), nil) },
		func() response { return admin.send("POST", recoveryLink(zoe.userID), nil) },
	) {
		r.is(201, "")
	}
	if n := in.count(`SELECT count(*) FROM recovery_links WHERE user_id <> issued_by`); n != 2 {
		t.Errorf("%d links, want 2", n)
	}
}

func TestARecoveryLinkOfASessionThatEnds(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira := in.firstAccount(), in.register("mira", nil)
	thief := func(password string) (*client, func() response) {
		b := admin.browser()
		b.want(200, "POST", "/auth/login", object{"email": admin.email, "password": password})
		return b, func() response { return b.send("POST", recoveryLink(mira.userID), nil) }
	}
	changes := func(from, to string) func() response {
		return func() response {
			return admin.send("POST", "/me/password", object{"current_password": from, "new_password": to})
		}
	}
	noLinks := func() {
		t.Helper()
		if n := in.count(`SELECT count(*) FROM recovery_links`) + in.count(`SELECT count(*) FROM audit_events WHERE action = 'account.recovery_link_create'`); n != 0 {
			t.Errorf("%d links or events are left", n)
		}
	}

	for _, held := range []*client{admin, mira} {
		stolen, creates := thief(secret)
		in.changesDuring(creates, held.userID, `DELETE FROM sessions WHERE id = $1`, stolen.sessionID()).is(401, "unauthenticated")
	}
	_, creates := thief(secret)
	answers := in.inTurn(`users WHERE id = $1`, admin.userID, changes(secret, newSecret), creates)
	answers[0].is(204, "")
	answers[1].is(401, "unauthenticated")
	noLinks()

	admin.recovers(mira)
	_, creates = thief(newSecret)
	answers = in.inTurn(`recovery_links WHERE user_id = $1`, mira.userID, creates, changes(newSecret, secret))
	answers[0].is(201, "")
	answers[1].is(204, "")
	_, token, _ := strings.Cut(answers[0].str("url"), "#")
	in.invalid(token)
}

func TestTheCleanupRemovesOldRecoveryLinks(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira, zoe, olive, noor := in.firstAccount(), in.register("mira", nil), in.register("zoe", nil), in.register("olive", nil), in.register("noor", nil)
	expires := func(c *client) { in.exec(`UPDATE recovery_links SET expires_at = now() WHERE user_id = $1`, c.userID) }
	expired := func(c *client) string { return "system account " + c.userID + " " + c.email + " {}" }
	admin.recovers(mira)
	expires(mira)
	admin.recovers(mira)
	if got := in.recorded("account.recovery_link_expire"); got != expired(mira) {
		t.Errorf("recorded = %s, want %s", got, expired(mira))
	}
	expires(mira)
	token := admin.recovers(zoe)
	for c, used := range map[*client]string{olive: "6 days 23 hours", noor: "7 days 1 minute"} {
		in.visitor().want(204, "POST", useRecovery, recovering(admin.recovers(c), newSecret))
		in.exec(`UPDATE recovery_links SET used_at = now() - $2::interval, expires_at = now() - interval '6 days' WHERE user_id = $1`, c.userID, used)
	}
	in.app.Maintain(t.Context())
	if got, want := in.recorded("account.recovery_link_expire"), expired(mira)+", "+expired(mira); got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'account.recovery_link_expire' AND (ip IS NOT NULL OR request_id <> '')`); n != 0 {
		t.Errorf("%d expired links name a request", n)
	}
	if n := in.count(`SELECT count(*) FROM recovery_links WHERE user_id = ANY ($1)`, []string{zoe.userID, olive.userID}); n != 2 || in.count(`SELECT count(*) FROM recovery_links`) != 2 {
		t.Errorf("the cleanup left the wrong links, %d of 2", n)
	}
	in.visitor().want(204, "POST", checkRecovery, object{"token": token})
}

func TestReplacingThePasswordOfARecoveryLink(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	const linkSecret, ownSecret = "set by whoever had the link", "chosen by the owner after"
	replace := object{"new_password": ownSecret}
	fromLink := func(c *client) bool {
		return c.want(200, "GET", "/me", nil).value("user.password_from_recovery_link") == true
	}
	recovered := func(name string) (*client, func() *client) {
		c := in.register(name, nil)
		at := idp.as("subject-"+name, c.email, true)
		at.joins(c)
		admin.ip = in.visitor().ip
		in.visitor().want(204, "POST", useRecovery, recovering(admin.recovers(c), linkSecret))
		return c, func() *client {
			b := in.visitor()
			b.userID, b.email = c.userID, c.email
			at.signIn(b)
			return b
		}
	}

	mira, atProvider := recovered("mira")
	owner, elsewhere := atProvider(), atProvider()
	if !fromLink(owner) {
		t.Error("the owner is not told that a link set the password")
	}
	in.visitor().refused(401, "unauthenticated", "POST", "/me/password", replace)
	owner.refused(422, "validation_failed", "POST", "/me/password", object{"current_password": "a wrong password", "new_password": ownSecret})
	in.exec(`UPDATE sessions SET authenticated_at = now() - interval '61 minutes' WHERE user_id = $1`, mira.userID)
	owner.refused(403, "recent_sign_in_required", "POST", "/me/password", replace)
	in.exec(`UPDATE sessions SET authenticated_at = now() WHERE user_id = $1`, mira.userID)
	token := admin.recovers(mira)
	owner.want(204, "POST", "/me/password", replace)
	in.invalid(token)
	elsewhere.refused(401, "unauthenticated", "GET", "/me", nil)
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": mira.email, "password": linkSecret})
	if got, want := in.recorded("account.password_change"), "user "+mira.userID+" account "+mira.userID+` mira@example.test {"replaced_recovery_link_password": true}`; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if fromLink(owner) {
		t.Error("the new password still counts as set by a link")
	}
	owner.refused(422, "validation_failed", "POST", "/me/password", object{"new_password": linkSecret})
	owner.want(204, "POST", "/me/password", object{"current_password": ownSecret, "new_password": secret})
	if got := in.recorded("account.password_change"); !strings.HasSuffix(got, " mira@example.test {}") {
		t.Errorf("recorded = %s", got)
	}

	zoe, atProvider := recovered("zoe")
	owner = atProvider()
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", zoe.credentials())
	if !fromLink(owner) {
		t.Error("a refused sign-in ended the way back")
	}
	if r := in.visitor().want(200, "POST", "/auth/login", object{"email": zoe.email, "password": linkSecret}); r.value("user.password_from_recovery_link") != false {
		t.Errorf("signed in = %s", r.body)
	}
	if r := owner.refused(422, "validation_failed", "POST", "/me/password", replace); r.str("errors.0.field") != "current_password" || fromLink(owner) {
		t.Errorf("after a sign-in with the password = %s", r.body)
	}

	olive, atProvider := recovered("olive")
	owner = atProvider()
	in.exec(`UPDATE recovery_links SET used_at = now() - interval '7 days' WHERE user_id = $1`, olive.userID)
	if r := owner.refused(422, "validation_failed", "POST", "/me/password", replace); r.str("errors.0.field") != "current_password" || fromLink(owner) {
		t.Errorf("after 7 days = %s", r.body)
	}

	ivo, atProvider := recovered("ivo")
	owner = atProvider()
	app := owner.setsUpApp()
	b := in.visitor()
	b.refused(401, "second_step_required", "POST", "/auth/login", object{"email": ivo.email, "password": linkSecret})
	if !fromLink(owner) {
		t.Error("a sign-in that stopped before the second step ended the way back")
	}
	b.want(200, "POST", "/auth/attempt/code", with("recovery_code", app.codes[0]))
	if fromLink(owner) {
		t.Error("a sign-in with the password and a second step did not end the way back")
	}

	noor, atProvider := recovered("noor")
	owner = atProvider()
	r := in.changesDuring(func() response { return owner.send("POST", "/me/password", replace) }, noor.userID,
		`DELETE FROM recovery_links WHERE user_id = $1`, noor.userID)
	r.is(409, "password_changed_elsewhere")
	in.visitor().want(200, "POST", "/auth/login", object{"email": noor.email, "password": linkSecret})
}
