package httpapi_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const mySessions = "/me/sessions"

func ending(body object) object {
	body["end_other_sessions"] = true
	return body
}

func (c *client) signsIn() *client {
	c.in.t.Helper()
	b := c.browser()
	b.want(200, "POST", "/auth/login", c.credentials())
	return b
}

type wayIn struct {
	name  string
	owner *client
	halts bool
	begin func(b *client, ends bool) (finish func() response)
}

func waysIn(in *instance, idp signInProvider) []wayIn {
	in.t.Helper()
	choose := func(ends bool, body object) object {
		if ends {
			return ending(body)
		}
		return body
	}
	arrives := func(b, owner *client, ends bool) response {
		idp.as("subject-"+owner.userID, owner.email, true)
		return b.arrives(idp.Authorize(in.t, b.want(200, "POST", "/auth/providers/"+idp.id+"/start", choose(ends, object{})).str("authorization_url")))
	}
	atConnect := func(b, owner *client, ends bool) {
		in.exec(`DELETE FROM user_identities WHERE user_id = $1`, owner.userID)
		arrives(b, owner, ends)
		b.wantStep("connect", b.step())
	}
	halfway := func(r response) { r.is(401, "second_step_required") }
	code := func(b *client, app *authenticator) func() response {
		return func() response {
			return b.send("POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
		}
	}
	password, connects, chose, joined := in.register("password", nil), in.register("connects", nil), in.register("chose", nil), in.register("joined", nil)
	coded, both, connectsCoded, joinedCoded := in.register("coded", nil).setsUpApp(), in.register("both", nil).addsPasskey(), in.register("connects-coded", nil).setsUpApp(), in.register("joined-coded", nil).setsUpApp()
	alone := in.register("alone", nil).addsPasskey()
	idp.as("subject-"+joined.userID, joined.email, true).joins(joined)
	b := joinedCoded.browser()
	atConnect(b, joinedCoded.client, false)
	halfway(b.send("POST", "/auth/attempt/connect", joinedCoded.credentials()))
	b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", joinedCoded.fresh()))
	signs := func(p *passkeyOwner, b *client, options any, body object) response {
		p.device.Count++
		body["credential"] = p.device.Sign(options)
		return b.send("POST", "/auth/attempt/passkey", body)
	}
	return []wayIn{
		{"password", password, false, func(b *client, ends bool) func() response {
			return func() response { return b.send("POST", "/auth/login", choose(ends, password.credentials())) }
		}},
		{"password and code", coded.client, true, func(b *client, ends bool) func() response {
			halfway(b.send("POST", "/auth/login", choose(ends, coded.credentials())))
			return code(b, coded)
		}},
		{"password and passkey", both.client, true, func(b *client, ends bool) func() response {
			halfway(b.send("POST", "/auth/login", choose(ends, both.credentials())))
			return func() response {
				r := b.send("POST", "/auth/attempt/passkey/challenge", nil)
				if r.StatusCode != 200 {
					return r
				}
				return signs(both, b, r.value("options"), object{})
			}
		}},
		{"passkey", alone.client, false, func(b *client, ends bool) func() response {
			options := b.challenge("/auth/passkey")
			return func() response { return signs(alone, b, options, choose(ends, object{})) }
		}},
		{"provider", joined, false, func(b *client, ends bool) func() response {
			return func() response { return arrives(b, joined, ends) }
		}},
		{"provider and code", joinedCoded.client, true, func(b *client, ends bool) func() response {
			arrives(b, joinedCoded.client, ends)
			if ends {
				b.wantStep("second_step", b.step())
			}
			return code(b, joinedCoded)
		}},
		{"connecting a provider", connects, false, func(b *client, ends bool) func() response {
			atConnect(b, connects, false)
			return func() response { return b.send("POST", "/auth/attempt/connect", choose(ends, connects.credentials())) }
		}},
		{"connecting a provider, chosen before", chose, false, func(b *client, ends bool) func() response {
			atConnect(b, chose, ends)
			return func() response { return b.send("POST", "/auth/attempt/connect", chose.credentials()) }
		}},
		{"connecting a provider with a code, chosen before", connectsCoded.client, true, func(b *client, ends bool) func() response {
			atConnect(b, connectsCoded.client, ends)
			halfway(b.send("POST", "/auth/attempt/connect", connectsCoded.credentials()))
			return code(b, connectsCoded)
		}},
	}
}

func (in *instance) sessionsEnded(accountID string) string {
	in.t.Helper()
	return in.text(`SELECT coalesce(string_agg(concat_ws(' ', actor_type, actor_id, resource_type, resource_name, metadata::text), ', ' ORDER BY created_at), '')
		FROM audit_events WHERE action = 'account.sessions_end' AND resource_id = $1`, accountID)
}

func (in *instance) sessionsLeft(accountID string) int {
	in.t.Helper()
	return in.count(`SELECT count(*) FROM sessions WHERE user_id = $1`, accountID)
}

func TestASignInEndsAllOtherSessions(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	for _, way := range waysIn(in, idp) {
		owner := way.owner
		in.exec(`DELETE FROM sessions WHERE user_id = $1 AND id <> $2`, owner.userID, owner.sessionID())
		phone := owner.browser()
		if r := way.begin(phone, false)(); r.StatusCode >= 400 {
			t.Fatalf("%s = %d %s", way.name, r.StatusCode, r.body)
		}
		if n := in.sessionsLeft(owner.userID); n != 2 || in.sessionsEnded(owner.userID) != "" {
			t.Errorf("%s: a sign-in without the choice left %d sessions, want 2", way.name, n)
		}
		phone.want(200, "GET", "/me", nil)

		laptop := owner.browser()
		finish := way.begin(laptop, true)
		for _, b := range []*client{owner, phone} {
			b.want(200, "GET", "/me", nil)
		}
		if got := in.sessionsEnded(owner.userID); got != "" {
			t.Errorf("%s: recorded before the last step: %s", way.name, got)
		}
		if r := finish(); r.StatusCode >= 400 {
			t.Fatalf("%s = %d %s", way.name, r.StatusCode, r.body)
		}
		if got := laptop.signedInAs(); got != owner.userID {
			t.Errorf("%s: signed in as %s", way.name, got)
		}
		for _, ended := range []*client{owner, phone} {
			ended.refused(401, "unauthenticated", "GET", "/me", nil)
		}
		if n := in.sessionsLeft(owner.userID); n != 1 {
			t.Errorf("%s: %d sessions are left, want 1", way.name, n)
		}
		want := "user " + owner.userID + " account " + owner.email + ` {"at_sign_in": true, "ended_sessions": 2}`
		if got := in.sessionsEnded(owner.userID); got != want {
			t.Errorf("%s: recorded = %s, want %s", way.name, got, want)
		}
	}
	admin.want(200, "GET", "/me", nil)
}

func TestTheChoiceToEndOtherSessionsNeedsACompleteSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira, zoe := in.register("mira", nil), in.register("zoe", nil).setsUpApp()
	b := in.visitor()
	b.refused(401, "invalid_credentials", "POST", "/auth/login", ending(object{"email": mira.email, "password": "a wrong password"}))
	if r := b.refused(422, "validation_failed", "POST", "/auth/login", object{"email": mira.email, "password": secret, "end_other_sessions": "yes"}); r.str("errors.0.field") != "end_other_sessions" {
		t.Errorf("a choice that is no boolean = %s", r.body)
	}
	b.refused(401, "second_step_required", "POST", "/auth/login", ending(zoe.credentials()))
	b.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", zoe.wrong()))
	b.want(204, "DELETE", "/auth/attempt", nil)
	b.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("authenticator_app", zoe.fresh()))
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, mira.userID)
	b.refused(403, "account_disabled", "POST", "/auth/login", ending(mira.credentials()))
	in.exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, mira.userID)
	for _, c := range []*client{mira, zoe.client} {
		c.want(200, "GET", "/me", nil)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'account.sessions_end'`); n != 0 {
		t.Errorf("sign-ins that failed recorded %d ends", n)
	}

	in.exec(`UPDATE sessions SET last_seen_at = now() - interval '8 days' WHERE user_id = $1`, mira.userID)
	mira.want(200, "POST", "/auth/login", ending(mira.credentials()))
	mira.want(200, "POST", "/auth/login", ending(mira.credentials()))
	entry := "user " + mira.userID + " account " + mira.email + ` {"at_sign_in": true, "ended_sessions": 0}`
	if got := in.sessionsEnded(mira.userID); got != entry+", "+entry {
		t.Errorf("recorded = %s", got)
	}
}

func (c *client) keepsEndingSessions() (turns func(more int64), stop func()) {
	var done atomic.Bool
	var all, single atomic.Int64
	var running sync.WaitGroup
	running.Go(func() {
		for !done.Load() {
			c.send("DELETE", mySessions, nil)
			all.Add(1)
		}
	})
	running.Go(func() {
		for !done.Load() {
			if r := c.send("GET", mySessions, nil); r.StatusCode == 200 {
				for i, id := range r.items("data", "id") {
					if r.value(fmt.Sprintf("data.%d.current", i)) == false {
						c.send("DELETE", mySessions+"/"+id, nil)
					}
				}
			}
			single.Add(1)
		}
	})
	turns = func(more int64) {
		wantAll, wantSingle := all.Load()+more, single.Load()+more
		for range 2000 {
			if all.Load() >= wantAll && single.Load() >= wantSingle {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		c.in.t.Error("the thief does not get a turn")
	}
	return turns, func() { done.Store(true); running.Wait() }
}

func TestAStolenSessionCannotKeepTheOwnerOut(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	for _, way := range waysIn(in, idp) {
		for round := range 3 {
			thief := way.owner
			if round > 0 {
				thief = way.owner.browser()
				if r := way.begin(thief, false)(); r.StatusCode >= 400 {
					t.Fatalf("%s = %d %s", way.name, r.StatusCode, r.body)
				}
			}
			in.exec(`UPDATE sessions SET created_at = now() - interval '2 hours', authenticated_at = NULL WHERE user_id = $1`, way.owner.userID)
			turns, stop := thief.keepsEndingSessions()
			turns(1)
			if round == 0 {
				locked := way.owner.browser()
				finish := way.begin(locked, false)
				turns(2)
				r := finish()
				turns(2)
				if way.halts {
					r.is(409, "sign_in_stopped")
				}
				locked.refused(401, "unauthenticated", "GET", "/me", nil)
			}
			b := way.owner.browser()
			finish := way.begin(b, true)
			turns(int64(round % 2 * 2))
			r := finish()
			turns(2)
			stop()
			if r.StatusCode >= 400 {
				t.Fatalf("%s: the owner's sign-in = %d %s", way.name, r.StatusCode, r.body)
			}
			if got := b.signedInAs(); got != way.owner.userID {
				t.Errorf("%s: signed in as %s", way.name, got)
			}
			thief.refused(401, "unauthenticated", "GET", "/me", nil)
			thief.refused(401, "unauthenticated", "DELETE", mySessions, nil)
			if n := in.sessionsLeft(way.owner.userID); n != 1 {
				t.Errorf("%s: %d sessions are left, want the owner's only", way.name, n)
			}
		}
	}
}

func TestAStolenSessionWaitsBehindTheSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	for name, thiefFirst := range map[string]bool{"mira": false, "zoe": true} {
		thief := in.register(name, nil)
		owner := thief.browser()
		var entered, ended response
		requests := []func(){
			func() { entered = owner.send("POST", "/auth/login", ending(thief.credentials())) },
			func() { ended = thief.send("DELETE", mySessions, nil) },
		}
		if thiefFirst {
			slices.Reverse(requests)
		}
		release := in.holds(`users WHERE id = $1`, thief.userID)
		var running sync.WaitGroup
		for i, request := range requests {
			running.Go(request)
			in.wantWaiting(i + 1)
		}
		release()
		running.Wait()
		entered.is(200, "")
		if thiefFirst {
			ended.is(200, "")
		} else {
			ended.is(401, "unauthenticated")
		}
		owner.want(200, "GET", "/me", nil)
		thief.refused(401, "unauthenticated", "GET", "/me", nil)
	}
}

func TestTwoSignInsThatEndEachOther(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	mira := in.register("mira", nil)
	browsers := []*client{mira.browser(), mira.browser(), mira.browser()}
	results := in.atOnce(`users WHERE email = 'mira@example.test'`, browsers, func(b *client) response {
		return b.send("POST", "/auth/login", ending(mira.credentials()))
	})
	if !slices.Equal(results, []int{200, 200, 200}) {
		t.Errorf("results = %v", results)
	}
	alive := 0
	for _, b := range append(browsers, mira) {
		if b.send("GET", "/me", nil).StatusCode == 200 {
			alive++
		}
	}
	if n := in.sessionsLeft(mira.userID); alive != 1 || n != 1 {
		t.Errorf("%d browsers are signed in with %d sessions, want 1", alive, n)
	}
}

func TestEveryWayInEndsOthersOneAtATime(t *testing.T) {
	t.Parallel()
	in, _, idp := startWithProvider(t, "PARCEL_PUBLIC_URL="+localOrigin)
	for _, way := range waysIn(in, idp) {
		if strings.HasPrefix(way.name, "connecting") {
			continue
		}
		browsers := []*client{way.owner.browser(), way.owner.browser()}
		finish := []func() response{way.begin(browsers[0], true), way.begin(browsers[1], true)}
		answers := make([]response, len(browsers))
		release := in.holds(`users WHERE id = $1`, way.owner.userID)
		var running sync.WaitGroup
		for i := range browsers {
			running.Go(func() { answers[i] = finish[i]() })
			in.wantWaiting(i + 1)
		}
		release()
		running.Wait()
		alive := 0
		for i, b := range browsers {
			if way.halts && i > 0 {
				answers[i].is(409, "sign_in_stopped")
			} else if answers[i].StatusCode >= 400 {
				t.Errorf("%s = %d %s", way.name, answers[i].StatusCode, answers[i].body)
			}
			if b.send("GET", "/me", nil).StatusCode == 200 {
				alive++
			}
		}
		if n := in.sessionsLeft(way.owner.userID); alive != 1 || n != 1 {
			t.Errorf("%s: %d browsers are signed in with %d sessions, want 1", way.name, alive, n)
		}
	}
}

func TestTwoAccountsThatSwapBrowsers(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	for _, place := range []string{"00000000", "ffffffff"} {
		mira, zoe := in.register("mira-"+place, nil), in.register("zoe-"+place, nil)
		ofMira, ofZoe := mira.signsIn(), zoe.signsIn()
		mira.signsIn()
		zoe.signsIn()
		in.exec(`UPDATE sessions SET id = overlay(id::text placing $1::text from 1)::uuid WHERE id IN ($2, $3)`, place, ofMira.sessionID(), ofZoe.sessionID())
		release := in.holds(`sessions WHERE user_id IN ($1, $2) AND id::text NOT LIKE $3 || '%'`, mira.userID, zoe.userID, place)
		var running sync.WaitGroup
		var first, second response
		running.Go(func() { first = ofZoe.send("POST", "/auth/login", ending(mira.credentials())) })
		running.Go(func() { second = ofMira.send("POST", "/auth/login", ending(zoe.credentials())) })
		in.wantWaiting(2)
		release()
		running.Wait()
		first.is(200, "")
		second.is(200, "")
		if ofZoe.signedInAs() != mira.userID || ofMira.signedInAs() != zoe.userID || in.sessionsLeft(mira.userID) != 1 || in.sessionsLeft(zoe.userID) != 1 {
			t.Error("the browsers did not swap their accounts")
		}
	}
}

func TestWhatStopsHalfASignInThatEndsOtherSessions(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	const changed = "another long password"
	for name, change := range map[string]struct {
		make  func(app *authenticator)
		stops bool
	}{
		"other-sessions": {func(app *authenticator) { app.want(200, "DELETE", mySessions, nil) }, false},
		"password-change": {func(app *authenticator) {
			app.want(204, "POST", "/me/password", object{"current_password": secret, "new_password": changed})
		}, true},
		"another-sign-in": {func(app *authenticator) {
			b := app.browser()
			b.refused(401, "second_step_required", "POST", "/auth/login", ending(app.credentials()))
			b.want(200, "POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
		}, true},
	} {
		app := in.register(name, nil).setsUpApp()
		pending := app.browser()
		pending.refused(401, "second_step_required", "POST", "/auth/login", ending(app.credentials()))
		change.make(app)
		r := pending.send("POST", "/auth/attempt/code", with("authenticator_app", app.fresh()))
		if change.stops {
			r.is(409, "sign_in_stopped")
			pending.refused(401, "unauthenticated", "GET", "/me", nil)
			continue
		}
		r.is(200, "")
		if n := in.sessionsLeft(app.userID); n != 1 {
			t.Errorf("%s: %d sessions are left, want 1", name, n)
		}
	}
}
