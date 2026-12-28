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
