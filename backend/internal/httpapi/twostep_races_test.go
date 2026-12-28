package httpapi_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/passkeys/passkeytest"
)

func TestSignInsCannotOvertakeAChange(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira, zoe := in.register("mira", nil), in.register("zoe", nil)
	app, key := zoe.setsUpApp(), zoe.addsPasskey()
	pending, alone, second := zoe.reachesSecondStep(), in.visitor(), zoe.reachesSecondStep()
	challenges := map[*client]any{alone: alone.challenge("/auth/passkey"), second: second.challenge("/auth/attempt/passkey")}
	signs := func(b *client) func() response { return func() response { return key.signs(b, challenges[b]) } }
	code := app.fresh()

	b := in.visitor()
	in.changesDuring(func() response { return b.send("POST", "/auth/login", mira.credentials()) }, mira.userID,
		`INSERT INTO authenticator_apps (user_id, sealed_secret, last_step) VALUES ($1, 'x', 0)`, mira.userID).is(401, "second_step_required")
	b.refused(401, "unauthenticated", "GET", "/me", nil)

	in.changesDuring(signs(second), zoe.userID, `DELETE FROM passkeys WHERE id = $1`, key.id).is(401, "passkey_refused")
	second.refused(401, "unauthenticated", "GET", "/me", nil)

	in.changesDuring(func() response { return pending.send("POST", "/auth/attempt/code", with("authenticator_app", code)) },
		zoe.userID, `SELECT reset_two_step($1)`, zoe.userID).is(409, "sign_in_stopped")
	pending.refused(401, "unauthenticated", "GET", "/me", nil)

	rita := in.register("rita", nil)
	replaced := rita.setsUpApp()
	rita.addsPasskey()
	half, digits := rita.reachesSecondStep(), replaced.fresh()
	in.changesDuring(func() response { return half.send("POST", "/auth/attempt/code", with("authenticator_app", digits)) },
		rita.userID, `DELETE FROM authenticator_apps WHERE user_id = $1`, rita.userID).is(401, "invalid_code")
	half.refused(401, "unauthenticated", "GET", "/me", nil)

	key = in.register("rosa", nil).addsPasskey()
	in.changesDuring(func() response { return key.signs(alone, challenges[alone]) }, key.userID, `SELECT reset_two_step($1)`, key.userID).is(401, "passkey_refused")
	alone.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestASignInWaitsForTheSetup(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	old, racing := mira.browser(), mira.browser()
	old.want(200, "POST", "/auth/login", mira.credentials())
	code := codeAt(t, mira.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())
	release := in.holds(`sessions WHERE user_id = $1 AND token_hash = sha256(convert_to($2, 'UTF8'))`, mira.userID, old.cookie("parcel_session"))
	var running sync.WaitGroup
	var confirmed, entered response
	running.Go(func() { confirmed = mira.send("POST", authenticatorApp+"/confirm", object{"code": code}) })
	in.wantWaiting(1)
	running.Go(func() { entered = racing.send("POST", "/auth/login", mira.credentials()) })
	in.wantWaiting(2)
	release()
	running.Wait()
	confirmed.is(200, "")
	entered.is(401, "second_step_required")
	racing.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestReadingTheMethodsWhileTheSessionEnds(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil).addsPasskey()
	for method, path := range map[string]string{"GET": twoStep, "PATCH": "/me/passkeys/" + mira.id} {
		b := mira.browser()
		mira.signs(b, b.challenge("/auth/passkey")).is(200, "")
		ctx := context.WithoutCancel(t.Context())
		held, err := in.pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := held.Exec(ctx, `LOCK TABLE recovery_codes`); err != nil {
			t.Fatal(err)
		}
		var running sync.WaitGroup
		var read response
		running.Go(func() { read = b.send(method, path, object{"name": "Key"}) })
		in.wantWaiting(1)
		in.exec(`DELETE FROM sessions WHERE user_id = $1`, mira.userID)
		_ = held.Rollback(ctx)
		running.Wait()
		read.is(401, "unauthenticated")
	}
}

func TestAnEndedSessionChangesNoMethod(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil).addsPasskey()
	mira.setsUpApp()
	device := passkeytest.New(t, localOrigin)
	for _, request := range []struct {
		method, path string
		body         func(c *client) any
	}{
		{"POST", "/me/passkeys", func(c *client) any { return c.creates(device) }},
		{"POST", authenticatorApp + "/confirm", func(c *client) any {
			return object{"code": codeAt(t, c.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())}
		}},
		{"DELETE", authenticatorApp, func(*client) any { return nil }},
		{"POST", recoveryCodes, func(*client) any { return nil }},
		{"DELETE", "/me/passkeys/" + mira.id, func(*client) any { return nil }},
	} {
		thief := in.visitor()
		mira.signs(thief, thief.challenge("/auth/passkey")).is(200, "")
		body := request.body(thief)
		before := in.text(`SELECT concat((SELECT count(*) FROM passkeys), ' ', (SELECT xmin FROM authenticator_apps), ' ', (SELECT max(created_at) FROM recovery_codes))`)
		r := in.changesDuring(func() response { return thief.send(request.method, request.path, body) }, mira.userID, `DELETE FROM sessions WHERE user_id = $1`, mira.userID)
		if r.StatusCode != 401 && r.StatusCode != 409 {
			t.Errorf("%s %s = %d %s", request.method, request.path, r.StatusCode, r.body)
		}
		if after := in.text(`SELECT concat((SELECT count(*) FROM passkeys), ' ', (SELECT xmin FROM authenticator_apps), ' ', (SELECT max(created_at) FROM recovery_codes))`); after != before {
			t.Errorf("%s %s changed %s to %s", request.method, request.path, before, after)
		}
	}
}

func TestASessionThatIsEndingSavesNoPasskey(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil)
	body := mira.creates(passkeytest.New(t, localOrigin))
	release := in.holds(`users WHERE id = $1`, mira.userID)
	var running sync.WaitGroup
	var added response
	running.Go(func() { added = mira.send("POST", "/me/passkeys", body) })
	in.wantWaiting(1)
	ctx := context.WithoutCancel(t.Context())
	ending, err := in.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ending.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, mira.userID); err != nil {
		t.Fatal(err)
	}
	release()
	for range 500 {
		if in.count(`SELECT count(*) FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid))`, ending.Conn().PgConn().PID()) == 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := ending.Commit(ctx); err != nil {
		t.Error(err)
	}
	running.Wait()
	added.is(401, "unauthenticated")
	if n := in.count(`SELECT count(*) FROM passkeys`); n != 0 {
		t.Error("a session that ended saved a passkey")
	}
}

func TestEndingASessionThatConfirmsAnApp(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil).setsUpApp()
	thief := mira.entersWith("recovery_code", mira.codes[0])
	session := in.text(`SELECT id::text FROM sessions WHERE second_step = 'recovery_code'`)
	code := codeAt(t, thief.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())

	release := in.holds(`authenticator_apps WHERE user_id = $1`, mira.userID)
	var running sync.WaitGroup
	var confirmed, ended response
	running.Go(func() { confirmed = thief.send("POST", authenticatorApp+"/confirm", object{"code": code}) })
	in.wantWaiting(1)
	running.Go(func() { ended = mira.send("DELETE", "/me/sessions/"+session, nil) })
	in.wantWaiting(2)
	release()
	running.Wait()
	confirmed.is(200, "")
	ended.is(204, "")
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestTurningAProviderOffWhileASessionConfirmsAnApp(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	app := mira.setsUpApp()
	enters := func() *client {
		b := mira.browser()
		b.wantStep("second_step", idp.signIn(b))
		b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
		return b
	}
	enters()
	phone := enters()
	enters()
	code := codeAt(t, phone.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())

	release := in.holds(`authenticator_apps WHERE user_id = $1`, mira.userID)
	var running sync.WaitGroup
	var confirmed, closed response
	running.Go(func() { confirmed = phone.send("POST", authenticatorApp+"/confirm", object{"code": code}) })
	in.wantWaiting(1)
	running.Go(func() { closed = idp.admin.send("PATCH", identityProviders+"/"+idp.id, object{"enabled": false}) })
	in.wantWaiting(2)
	release()
	running.Wait()
	confirmed.is(200, "")
	closed.is(200, "")
	if n := in.sessionsAt(idp); n != 0 {
		t.Errorf("%d sessions of the provider are left", n)
	}
	phone.refused(401, "unauthenticated", "GET", "/me", nil)
}

func TestTurningAProviderOffWhileASessionAddsItsFirstMethod(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := idp.registers("mira")
	code := codeAt(t, mira.want(200, "POST", authenticatorApp, nil).str("key"), time.Now())
	release := in.holds(`sign_in_method_setups`)
	var running sync.WaitGroup
	var confirmed, closed response
	running.Go(func() { confirmed = mira.send("POST", authenticatorApp+"/confirm", object{"code": code}) })
	in.wantWaiting(1)
	running.Go(func() { closed = admin.send("PATCH", identityProviders+"/"+idp.id, object{"enabled": false}) })
	in.wantWaiting(2)
	release()
	running.Wait()
	confirmed.is(200, "")
	closed.is(200, "")
	if n := in.sessionsAt(idp); n != 0 {
		t.Errorf("%d sessions of the provider are left", n)
	}
}

func TestAnEndedSessionSetsNoPassword(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	first := object{"new_password": "another long password"}
	r := in.changesDuring(func() response { return mira.send("POST", "/me/password", first) }, mira.userID, `DELETE FROM sessions WHERE user_id = $1`, mira.userID)
	r.is(401, "unauthenticated")
	if n := in.count(`SELECT count(*) FROM users WHERE id = $1 AND password_hash IS NOT NULL`, mira.userID); n != 0 {
		t.Error("a session that ended set the first password")
	}
	in.visitor().refused(401, "invalid_credentials", "POST", "/auth/login", object{"email": mira.email, "password": "another long password"})

	zoe := in.register("zoe", nil)
	change := object{"current_password": secret, "new_password": "another long password"}
	in.changesDuring(func() response { return zoe.send("POST", "/me/password", change) }, zoe.userID, `DELETE FROM sessions WHERE user_id = $1`, zoe.userID).is(401, "unauthenticated")
	zoe.want(200, "POST", "/auth/login", zoe.credentials())
}

func TestASecondStepWhileThingsChange(t *testing.T) {
	t.Parallel()
	password := object{"current_password": secret, "new_password": "another long password"}
	for _, change := range []struct {
		name string
		make func(p signInProvider, mira *client) response
	}{
		{"password changed", func(_ signInProvider, mira *client) response { return mira.send("POST", "/me/password", password) }},
		{"disconnected", func(p signInProvider, mira *client) response {
			return mira.send("DELETE", "/me/providers/"+p.id, nil)
		}},
		{"provider turned off", func(p signInProvider, _ *client) response {
			return p.admin.send("PATCH", identityProviders+"/"+p.id, object{"enabled": false})
		}},
		{"provider removed", func(p signInProvider, _ *client) response {
			return p.admin.send("DELETE", identityProviders+"/"+p.id, nil)
		}},
	} {
		t.Run(change.name, func(t *testing.T) {
			t.Parallel()
			in, _, idp := startWithProvider(t)
			mira := idp.registers("mira")
			mira.want(204, "POST", "/me/password", object{"new_password": secret})
			app := mira.setsUpApp()
			phone, pending := mira.browser(), mira.browser()
			phone.wantStep("second_step", idp.signIn(phone))
			phone.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
			pending.wantStep("second_step", idp.signIn(pending))
			code := app.fresh()

			release := in.holds(`sessions WHERE second_step = 'authenticator_app' AND id <> (SELECT id FROM sessions WHERE user_id = $1 ORDER BY created_at LIMIT 1)`, mira.userID)
			var running sync.WaitGroup
			var changed, finished response
			running.Go(func() { changed = change.make(idp, mira) })
			in.wantWaiting(1)
			running.Go(func() { finished = pending.send("POST", "/auth/attempt/code", with("authenticator_app", code)) })
			in.wantWaiting(2)
			release()
			running.Wait()
			if changed.StatusCode/100 != 2 || finished.StatusCode != 409 || !strings.Contains(string(finished.body), "sign_in_stopped") {
				t.Errorf("changing = %d %s, finishing = %d %s", changed.StatusCode, changed.body, finished.StatusCode, finished.body)
			}
			pending.refused(401, "unauthenticated", "GET", "/me", nil)
		})
	}
}

func TestHalfASignInEndsWithItsProvider(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t)
	mira := idp.registers("mira")
	mira.want(204, "POST", "/me/password", object{"new_password": secret})
	app := mira.setsUpApp()
	pending, own := mira.browser(), mira.reachesSecondStep()
	pending.wantStep("second_step", idp.signIn(pending))
	idp.turns(false)
	idp.turns(true)
	pending.wantStep("none", pending.step())
	pending.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))

	own.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))

	pending.wantStep("second_step", idp.signIn(pending))
	in.exec(`UPDATE identity_providers SET enabled = false`)
	pending.wantStep("none", pending.step())
	in.exec(`UPDATE identity_providers SET enabled = true`)
	other := mira.reachesSecondStep()
	own.want(204, "DELETE", "/me/providers/"+idp.id, nil)
	pending.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
	other.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
}
