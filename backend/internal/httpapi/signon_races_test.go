package httpapi_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

func (in *instance) holds(rows string, args ...any) (release func()) {
	in.t.Helper()
	ctx := context.WithoutCancel(in.t.Context())
	tx, err := in.pool.Begin(ctx)
	if err != nil {
		in.t.Fatal(err)
	}
	if held, err := tx.Exec(ctx, `SELECT 1 FROM `+rows+` FOR UPDATE`, args...); err != nil || held.RowsAffected() == 0 {
		in.t.Fatalf("hold %s: %v %v", rows, held, err)
	}
	return func() { _ = tx.Rollback(ctx) }
}

func (in *instance) wantWaiting(want int) {
	in.t.Helper()
	var waiting int
	for range 500 {
		waiting = in.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`)
		if waiting == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	in.t.Errorf("%d requests wait for a lock, want %d", waiting, want)
}

func (in *instance) sessionsAt(p signInProvider) int {
	in.t.Helper()
	return in.count(`SELECT count(*) FROM sessions WHERE provider_id = $1`, p.id)
}

func (p signInProvider) pauses() (asked <-chan bool, answer func()) {
	arrived, release := make(chan bool), make(chan bool)
	p.Tamper(func(openidtest.Claims) {
		p.Tamper(nil)
		arrived <- true
		<-release
	})
	return arrived, func() { close(release) }
}

func (p signInProvider) turns(on bool) {
	p.in.t.Helper()
	p.admin.want(200, "PATCH", identityProviders+"/"+p.id, object{"enabled": on})
}

func (p signInProvider) joins(account *client) {
	p.in.t.Helper()
	browser := p.in.visitor()
	browser.wantStep("connect", p.signIn(browser))
	browser.want(200, "POST", "/auth/attempt/connect", object{"email": account.email, "password": secret})
}

func TestAProviderTurnedOffDuringASignIn(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira, olive := idp.registers("mira"), in.register("olive", nil)
	phone := in.visitor()
	callback := idp.departs(phone)
	arrive := func(browser *client) {
		asked, answer := idp.pauses()
		var arriving sync.WaitGroup
		arriving.Go(func() { browser.send("GET", callback.String(), nil) })
		<-asked
		idp.turns(false)
		answer()
		arriving.Wait()
	}
	arrive(phone)
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	if n := in.sessionsAt(idp); n != 0 {
		t.Errorf("%d sessions at a provider that is off", n)
	}

	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	idp.turns(true)
	callback = idp.departs(phone)
	arrive(phone)
	phone.refused(401, "unauthenticated", "PATCH", identityProviders+"/"+idp.id, object{"enabled": true})
	if admin.want(200, "GET", identityProviders+"/"+idp.id, nil).value("enabled") != false {
		t.Error("an administrator of the provider turned it on again")
	}

	idp.turns(true)
	callback = idp.as("subject-olive", "olive@provider.test", true).
		Authorize(t, olive.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url"))
	arrive(olive)
	if in.connected(olive.userID) != 0 {
		t.Error("an account was connected to a provider that is off")
	}
}

func TestTheConnectStepWhileAProviderCloses(t *testing.T) {
	t.Parallel()
	for _, closing := range []struct {
		name, method string
		body         any
		status       int
	}{{"turned off", "PATCH", object{"enabled": false}, 200}, {"removed", "DELETE", nil, 204}} {
		for _, path := range []string{"/auth/attempt/register", "/auth/attempt/connect"} {
			t.Run(closing.name+path, func(t *testing.T) {
				t.Parallel()
				in, admin, idp := startWithProvider(t)
				idp.registers("mira")
				olive := in.register("olive", nil)
				browser := in.visitor()
				browser.wantStep("connect", idp.as("subject-new", "new@provider.test", true).signIn(browser))
				body := object{"name": "New"}
				if strings.HasSuffix(path, "connect") {
					body = object{"email": olive.email, "password": secret}
				}
				release := in.holds(`sessions WHERE provider_id = $1`, idp.id)
				var running sync.WaitGroup
				var closed, entered response
				running.Go(func() { closed = admin.send(closing.method, identityProviders+"/"+idp.id, closing.body) })
				in.wantWaiting(1)
				running.Go(func() { entered = browser.send("POST", path, body) })
				in.wantWaiting(2)
				release()
				running.Wait()
				if closed.StatusCode != closing.status || entered.StatusCode != 409 || !strings.Contains(string(entered.body), "sign_in_stopped") {
					t.Errorf("closing = %d %s, entering = %d %s", closed.StatusCode, closed.body, entered.StatusCode, entered.body)
				}
				browser.refused(401, "unauthenticated", "GET", "/me", nil)
				if in.sessionsAt(idp) != 0 || in.count(`SELECT count(*) FROM user_identities WHERE subject = 'subject-new'`) != 0 {
					t.Error("a session or a connection was made at a provider that closed")
				}
			})
		}
	}
}

func TestDisconnectingEndsSignInsThatRun(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive := in.register("olive", nil)
	idp.as("subject-olive", "olive@provider.test", true).joins(olive)
	thief, phone := in.visitor(), in.visitor()
	thief.wantStep("signed_in", idp.signIn(thief))
	callback := idp.departs(phone)

	release := in.holds(`sessions WHERE provider_id = $1`, idp.id)
	var running sync.WaitGroup
	var left, arrived response
	running.Go(func() { left = olive.send("DELETE", "/me/providers/"+idp.id, nil) })
	in.wantWaiting(1)
	running.Go(func() { arrived = phone.send("GET", callback.String(), nil) })
	in.wantWaiting(2)
	release()
	running.Wait()
	if left.StatusCode != 204 || arrived.StatusCode != 303 {
		t.Errorf("disconnecting = %d %s, arriving = %d %s", left.StatusCode, left.body, arrived.StatusCode, arrived.body)
	}
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	if n := in.sessionsAt(idp); n != 0 {
		t.Errorf("%d sessions outlived the connection", n)
	}
}

func TestSigningInAndDisconnectingDoNotBlockEachOther(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive, phone := in.register("olive", nil), in.visitor()
	idp.as("subject-olive", "olive@provider.test", true).joins(olive)
	callback := idp.departs(phone)
	asked, answer := idp.pauses()
	var running sync.WaitGroup
	var left, arrived response
	running.Go(func() { arrived = phone.send("GET", callback.String(), nil) })
	<-asked
	release := in.holds(`sign_in_attempts WHERE stage = 'returned'`)
	answer()
	in.wantWaiting(1)
	running.Go(func() { left = olive.send("DELETE", "/me/providers/"+idp.id, nil) })
	in.wantWaiting(2)
	release()
	running.Wait()
	if left.StatusCode != 204 || arrived.StatusCode != 303 {
		t.Errorf("disconnecting = %d %s, arriving = %d %s", left.StatusCode, left.body, arrived.StatusCode, arrived.body)
	}
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
	if n := in.sessionsAt(idp); n != 0 {
		t.Errorf("%d sessions outlived the connection", n)
	}
}

func TestDisconnectingFromAProviderThatIsRemoved(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	idp.registers("mira")
	olive, phone := in.register("olive", nil), in.visitor()
	idp.as("subject-olive", "olive@provider.test", true).joins(olive)
	phone.wantStep("signed_in", idp.signIn(phone))
	release := in.holds(`user_identities WHERE subject = 'subject-mira'`)
	var running sync.WaitGroup
	var removed, left response
	running.Go(func() { removed = admin.send("DELETE", identityProviders+"/"+idp.id, nil) })
	in.wantWaiting(1)
	running.Go(func() { left = olive.send("DELETE", "/me/providers/"+idp.id, nil) })
	in.wantWaiting(2)
	release()
	running.Wait()
	if removed.StatusCode != 204 || left.StatusCode != 404 {
		t.Errorf("removing = %d %s, disconnecting = %d %s", removed.StatusCode, removed.body, left.StatusCode, left.body)
	}
}

func TestSignInsAndDisconnectsAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive := in.register("olive", nil)
	idp.as("subject-olive", "olive@provider.test", true)
	for round := range 8 {
		idp.joins(olive)
		phone := in.visitor()
		callback := idp.departs(phone)
		start := make(chan bool)
		var running sync.WaitGroup
		var left, arrived response
		running.Go(func() { <-start; left = olive.send("DELETE", "/me/providers/"+idp.id, nil) })
		running.Go(func() { <-start; arrived = phone.send("GET", callback.String(), nil) })
		close(start)
		running.Wait()
		if left.StatusCode != 204 || arrived.StatusCode != 303 {
			t.Errorf("round %d: disconnecting = %d, arriving = %d", round, left.StatusCode, arrived.StatusCode)
		}
		if n := in.sessionsAt(idp); n != 0 {
			t.Fatalf("round %d: %d sessions outlived the connection", round, n)
		}
	}
}

func connectedTwice(t *testing.T) (in *instance, mira *client, one, two signInProvider) {
	t.Helper()
	first, second := openidtest.Start(t), openidtest.Start(t)
	in = start(t, "PARCEL_OIDC_PRIVATE_ORIGINS="+first.Issuer+","+second.Issuer)
	admin := in.firstAccount()
	one, two = admin.addProvider(first, "One"), admin.addProvider(second, "Two")
	mira = one.registers("mira")
	mira.arrives(two.as("subject-mira", "mira@second.test", true).
		Authorize(t, mira.want(200, "POST", "/me/providers/"+two.id+"/connect", nil).str("authorization_url")))
	mira.wantStep("connected", mira.step())
	return in, mira, one, two
}

func TestAnAdministratorCannotCloseBothWaysIn(t *testing.T) {
	t.Parallel()
	in, mira, one, two := connectedTwice(t)
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, mira.userID)
	phone := in.visitor()
	phone.wantStep("signed_in", one.signIn(phone))

	release := in.holds(`sessions WHERE provider_id = $1 AND id <> (SELECT id FROM sessions WHERE user_id = $2 ORDER BY created_at LIMIT 1)`, one.id, mira.userID)
	var running sync.WaitGroup
	var answers [2]response
	off := object{"enabled": false}
	running.Go(func() { answers[0] = mira.send("PATCH", identityProviders+"/"+one.id, off) })
	in.wantWaiting(1)
	running.Go(func() { answers[1] = mira.send("PATCH", identityProviders+"/"+two.id, off) })
	in.wantWaiting(2)
	release()
	running.Wait()
	if answers[0].StatusCode != 200 || answers[1].StatusCode != 409 {
		t.Errorf("turning both off = %d and %d %s", answers[0].StatusCode, answers[1].StatusCode, answers[1].body)
	}
	if n := in.count(`SELECT count(*) FROM identity_providers WHERE enabled`); n != 1 {
		t.Errorf("%d providers are on, want 1", n)
	}
}

func TestDisconnectingBothProvidersAtOnce(t *testing.T) {
	t.Parallel()
	in, mira, one, two := connectedTwice(t)
	release := in.holds(`user_identities WHERE user_id = $1`, mira.userID)
	var running sync.WaitGroup
	var answers [2]response
	for i, p := range []signInProvider{one, two} {
		running.Go(func() { answers[i] = mira.send("DELETE", "/me/providers/"+p.id, nil) })
		in.wantWaiting(i + 1)
	}
	release()
	running.Wait()
	if answers[0].StatusCode != 204 || answers[1].StatusCode != 409 || answers[1].str("code") != "last_sign_in_method" {
		t.Errorf("disconnecting both = %d and %d %s", answers[0].StatusCode, answers[1].StatusCode, answers[1].body)
	}
	if n := in.connected(mira.userID); n != 1 {
		t.Errorf("%d connections are left, want 1", n)
	}
}

func TestStartingASignInWhileItsProviderIsRemoved(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	olive, release := in.register("olive", nil), in.holds(`identity_providers WHERE id = $1`, idp.id)
	var running sync.WaitGroup
	var removed response
	var starts [2]response
	running.Go(func() { removed = admin.send("DELETE", identityProviders+"/"+idp.id, nil) })
	in.wantWaiting(1)
	running.Go(func() { starts[0] = in.visitor().send("POST", "/auth/providers/"+idp.id+"/start", object{}) })
	in.wantWaiting(2)
	running.Go(func() { starts[1] = olive.send("POST", "/me/providers/"+idp.id+"/connect", nil) })
	in.wantWaiting(3)
	release()
	running.Wait()
	if removed.StatusCode != 204 {
		t.Fatalf("removing = %d %s", removed.StatusCode, removed.body)
	}
	for _, r := range starts {
		if r.StatusCode != 404 || r.str("code") != "not_found" {
			t.Errorf("%s = %d %s", r.Request.URL.Path, r.StatusCode, r.body)
		}
	}
}

func TestTurningAProviderOffStopsItsSignIns(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	idp.registers("mira")
	olive := in.register("olive", nil)
	leaving, connecting, arriving := in.visitor(), in.visitor(), in.visitor()
	callback := idp.departs(leaving)
	connecting.wantStep("connect", idp.as("subject-new", "new@provider.test", true).signIn(connecting))
	idp.turns(false)
	idp.turns(true)
	if n := in.count(`SELECT count(*) FROM sign_in_attempts`); n != 0 {
		t.Errorf("%d sign-ins outlived the provider", n)
	}
	leaving.arrives(callback)
	leaving.wantStep("none", leaving.step())
	connecting.wantStep("none", connecting.step())
	connecting.refused(409, "sign_in_stopped", "POST", "/auth/attempt/register", object{"name": "New"})

	for _, c := range []struct {
		browser              *client
		start, person, after string
	}{{arriving, "/auth/providers/" + idp.id + "/start", "mira", "none"}, {olive, "/me/providers/" + idp.id + "/connect", "olive", "signed_in"}} {
		callback := idp.Authorize(t, c.browser.want(200, "POST", c.start, object{}).str("authorization_url"))
		idp.as("subject-"+c.person, c.person+"@provider.test", true)
		asked, answer := idp.pauses()
		var running sync.WaitGroup
		running.Go(func() { c.browser.send("GET", callback.String(), nil) })
		<-asked
		idp.turns(false)
		idp.turns(true)
		answer()
		running.Wait()
		c.browser.wantStep(c.after, c.browser.step())
	}
	arriving.refused(401, "unauthenticated", "GET", "/me", nil)
	if in.connected(olive.userID) != 0 || in.sessionsAt(idp) != 0 {
		t.Error("a sign-in went on after its provider was off")
	}
}

func TestASignInThatWasReplacedLeavesTheNewOneAlone(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	idp.as("subject-new", "new@provider.test", true)
	browser := in.visitor()
	first := idp.departs(browser)
	asked, answer := idp.pauses()
	var running sync.WaitGroup
	running.Go(func() { browser.send("GET", first.String(), nil) })
	<-asked
	second := idp.departs(browser)
	answer()
	running.Wait()
	browser.arrives(second)
	browser.wantStep("connect", browser.step())
}

func (in *instance) changesDuring(running func() response, account, change string, args ...any) response {
	in.t.Helper()
	return in.changesWhile(running, "users", account, change, args...)
}

func (in *instance) changesWhile(running func() response, table, held, change string, args ...any) response {
	in.t.Helper()
	ctx := context.WithoutCancel(in.t.Context())
	tx, err := in.pool.Begin(ctx)
	if err != nil {
		in.t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM `+table+` WHERE id = $1 FOR UPDATE`, held); err != nil {
		in.t.Fatal(err)
	}
	var wait sync.WaitGroup
	var answer response
	wait.Go(func() { answer = running() })
	in.wantWaiting(1)
	if _, err := tx.Exec(ctx, change, args...); err != nil {
		in.t.Error(err)
	}
	if err := tx.Commit(ctx); err != nil {
		in.t.Error(err)
	}
	wait.Wait()
	return answer
}

func TestASignInChecksTheAccountAgain(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	for name, change := range map[string]struct{ sql, code string }{
		"mira": {`UPDATE users SET password_hash = 'changed' WHERE id = $1`, "invalid_credentials"},
		"zoe":  {`UPDATE users SET disabled_at = now() WHERE id = $1`, "account_disabled"},
	} {
		account, phone := in.register(name, nil), in.visitor()
		login := func() response {
			return phone.send("POST", "/auth/login", object{"email": account.email, "password": secret})
		}
		if r := in.changesDuring(login, account.userID, change.sql, account.userID); r.StatusCode < 400 || r.str("code") != change.code {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
		phone.refused(401, "unauthenticated", "GET", "/me", nil)
	}
}

func TestAnEndedSessionConnectsNoProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive := in.register("olive", nil)
	browser := func() *client {
		b := in.visitor()
		b.want(200, "POST", "/auth/login", object{"email": olive.email, "password": secret})
		return b
	}
	ends := `DELETE FROM sessions WHERE user_id = $1`
	thief := browser()
	callback := idp.as("subject-thief", "thief@provider.test", true).
		Authorize(t, thief.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url"))
	arrived := in.changesDuring(func() response { return thief.send("GET", callback.String(), nil) }, olive.userID, ends, olive.userID)
	if in.connected(olive.userID) != 0 {
		t.Fatal("a session that ended connected a provider")
	}
	if arrived.StatusCode != 303 || thief.attempt().str("step") != "none" {
		t.Errorf("arriving = %d %s", arrived.StatusCode, arrived.body)
	}

	idp.as("subject-olive", "olive@provider.test", true).joins(olive)
	thief = browser()
	left := in.changesDuring(func() response { return thief.send("DELETE", "/me/providers/"+idp.id, nil) }, olive.userID, ends, olive.userID)
	if left.StatusCode != 401 || in.connected(olive.userID) != 1 {
		t.Errorf("a session that ended disconnected a provider: %d %s", left.StatusCode, left.body)
	}
}

func TestConnectingAProviderTwiceAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	olive := in.register("olive", nil)
	idp.as("subject-olive", "olive@provider.test", true)
	callback := idp.Authorize(t, olive.want(200, "POST", "/me/providers/"+idp.id+"/connect", nil).str("authorization_url"))
	other := in.visitor()
	other.wantStep("connect", idp.signIn(other))

	release := in.holds(`sessions WHERE user_id = $1`, olive.userID)
	var running sync.WaitGroup
	var signedIn response
	running.Go(func() { olive.send("GET", callback.String(), nil) })
	in.wantWaiting(1)
	running.Go(func() {
		signedIn = other.send("POST", "/auth/attempt/connect", olive.credentials(), "Cookie: parcel_session="+olive.cookie("parcel_session"))
	})
	in.wantWaiting(2)
	release()
	running.Wait()
	signedIn.is(409, "provider_connected_elsewhere")
	olive.wantStep("connected", olive.step())
	if n := in.connected(olive.userID); n != 1 {
		t.Errorf("connected %d times", n)
	}
}

func TestAddingAWayInWhileTheSessionEnds(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	for name, path := range map[string]string{
		"olive": "/me/providers/" + idp.id + "/connect", "mira": authenticatorApp, "zoe": "/me/passkeys/challenge",
	} {
		account := in.register(name, nil)
		release := in.holds(`sessions WHERE user_id = $1`, account.userID)
		var running sync.WaitGroup
		var left, started response
		running.Go(func() { left = account.send("POST", "/auth/logout", nil) })
		in.wantWaiting(1)
		running.Go(func() { started = account.send("POST", path, nil) })
		in.wantWaiting(2)
		release()
		running.Wait()
		left.is(204, "")
		started.is(401, "unauthenticated")
	}
}

func TestASignInWaitsForItsProviderFirst(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	idp.registers("mira")
	olive, browser := in.register("olive", nil), in.visitor()
	for _, c := range []struct {
		browser              *client
		start, person, after string
	}{{browser, "/auth/providers/" + idp.id + "/start", "mira", "none"}, {olive, "/me/providers/" + idp.id + "/connect", "olive", "signed_in"}} {
		idp.as("subject-"+c.person, c.person+"@provider.test", true)
		callback := idp.Authorize(t, c.browser.want(200, "POST", c.start, object{}).str("authorization_url"))
		release := in.holds(`identity_providers WHERE id = $1`, idp.id)
		var running sync.WaitGroup
		for i, on := range []bool{false, true} {
			running.Go(func() { admin.send("PATCH", identityProviders+"/"+idp.id, object{"enabled": on}) })
			in.wantWaiting(i + 1)
		}
		running.Go(func() { c.browser.send("GET", callback.String(), nil) })
		in.wantWaiting(3)
		release()
		running.Wait()
		c.browser.wantStep(c.after, c.browser.step())
	}
	browser.refused(401, "unauthenticated", "GET", "/me", nil)
	if admin.want(200, "GET", identityProviders+"/"+idp.id, nil).value("enabled") != true || in.connected(olive.userID) != 0 || in.sessionsAt(idp) != 0 {
		t.Error("a sign-in went on although its provider was turned off while it waited")
	}
}

func TestSeveralAccountsAreLockedInOneOrder(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	olive := in.furnished("olive")
	mira := olive.join("mira", "owner")
	for _, owner := range []*client{mira, olive.client} {
		idp.as("subject-"+owner.userID, owner.email, true).joins(owner)
		idp.signIn(in.visitor())
	}
	olive.publish()
	in.visitor().want(202, "POST", "/abuse-reports", complaint(olive.publicURL("secret.txt")))
	id := admin.onlyCase("")
	if n := in.sessionsAt(idp); n != 2 {
		t.Fatalf("%d sessions of the provider, want 2", n)
	}
	first, last := min(mira.userID, olive.userID), max(mira.userID, olive.userID)

	for _, step := range []struct {
		name    string
		request func() (method, path string, body any)
	}{
		{"provider turned off", func() (string, string, any) {
			return "PATCH", identityProviders + "/" + idp.id, object{"enabled": false}
		}},
		{"owners disabled", func() (string, string, any) {
			return "POST", moderated + "/cases/" + id + "/actions", admin.decision(id, object{"action": "suspend_owner", "disable_accounts": true})
		}},
		{"owners enabled", func() (string, string, any) { return "DELETE", admin.suspension(olive.org), nil }},
	} {
		in.exec(`UPDATE users SET name = name WHERE id = $1`, first)
		method, path, body := step.request()
		release := in.holds(`users WHERE id = $1`, first)
		var running sync.WaitGroup
		var answer response
		running.Go(func() { answer = admin.send(method, path, body) })
		in.wantWaiting(1)
		if n := in.count(`WITH free AS (SELECT 1 FROM users WHERE id = $1 FOR UPDATE SKIP LOCKED) SELECT count(*) FROM free`, last); n != 1 {
			t.Errorf("%s: the last account was locked before the first", step.name)
		}
		release()
		running.Wait()
		if answer.StatusCode/100 != 2 {
			t.Errorf("%s = %d %s", step.name, answer.StatusCode, answer.body)
		}
	}
}
