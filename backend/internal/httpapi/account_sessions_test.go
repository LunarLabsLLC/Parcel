package httpapi_test

import (
	"strings"
	"testing"
	"time"
)

func sessionsOf(accountID string) string { return "/admin/accounts/" + accountID + "/sessions" }

func TestAnAdministratorEndsTheSessionsOfAPerson(t *testing.T) {
	t.Parallel()
	in, admin := startWithPasskeys(t)
	olive := in.tenant("olive")
	zoe := in.register("zoe", nil)
	_, key := olive.key([]string{"org:read"}, nil)
	app := olive.setsUpApp()
	other, idle := app.entersWith("recovery_code", app.codes[0]), app.entersWith("recovery_code", app.codes[1])
	pending, chosen := app.reachesSecondStep(), app.browser()
	chosen.refused(401, "second_step_required", "POST", "/auth/login", ending(app.credentials()))
	in.exec(`UPDATE sessions SET last_seen_at = now() - interval '8 days' WHERE id = $1`, idle.sessionID())
	token := admin.recovers(olive.client)

	if r := admin.want(200, "DELETE", sessionsOf(olive.userID), nil); r.value("ended_sessions") != 2.0 {
		t.Errorf("ended = %s", r.body)
	}
	for _, ended := range []*client{olive.client, other, idle} {
		ended.refused(401, "unauthenticated", "GET", "/me", nil)
	}
	for _, b := range []*client{pending, chosen} {
		b.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("recovery_code", app.codes[2]))
	}
	if n := in.sessionsLeft(olive.userID); n != 0 {
		t.Errorf("%d sessions are left", n)
	}
	in.keyClient(key).want(200, "GET", "/orgs/"+olive.org, nil)
	in.visitor().want(204, "POST", checkRecovery, object{"token": token})
	for _, c := range []*client{admin, zoe} {
		if r := c.want(200, "GET", twoStep, nil); r.value("sessions_ended_at") != nil || r.value("notice_pending") != false {
			t.Errorf("somebody else is told: %s", r.body)
		}
	}
	want := "user " + admin.userID + " account " + olive.userID + " " + olive.email + ` {"ended_sessions": 2}`
	if got := in.recorded("account.sessions_revoke"); got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}

	b := app.entersWith("authenticator_app", app.fresh())
	r := b.want(200, "GET", twoStep, nil)
	at := r.str("sessions_ended_at")
	if when, err := time.Parse(time.RFC3339, at); err != nil || time.Since(when) > time.Minute || r.value("on") != true || r.value("notice_pending") != true || r.value("reset_at") != nil || r.value("reset_by") != nil {
		t.Errorf("after = %s", r.body)
	}
	b.want(204, "POST", twoStep+"/notices/seen", object{"through": at})
	if r := b.want(200, "GET", twoStep, nil); r.value("notice_pending") != false || r.str("sessions_ended_at") != at {
		t.Errorf("after it was seen = %s", r.body)
	}
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id)
		VALUES ('account.two_step_wait', 'system', 'Parcel', 'account', $1)`, olive.userID)
	r = b.want(200, "GET", twoStep, nil)
	if r.value("notice_pending") != true || r.str("sessions_ended_at") != at {
		t.Errorf("after wrong codes = %s", r.body)
	}
	b.want(204, "POST", twoStep+"/notices/seen", object{"through": r.str("wrong_codes.at")})
	if r := admin.want(200, "DELETE", sessionsOf(olive.userID), nil); r.value("ended_sessions") != 1.0 {
		t.Errorf("ended = %s", r.body)
	}
	if r := admin.want(200, "DELETE", sessionsOf(olive.userID), nil); r.value("ended_sessions") != 0.0 {
		t.Errorf("ended again = %s", r.body)
	}
	b = app.entersWith("authenticator_app", app.fresh())
	b.want(200, "DELETE", authenticatorApp, nil)
	if r := b.want(200, "GET", twoStep, nil); r.value("notice_pending") != true || r.str("sessions_ended_at") == at || r.value("on") != false {
		t.Errorf("after a newer one = %s", r.body)
	}
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
		VALUES ('account.sessions_revoke', 'system', 'Parcel', 'account', $1, now() - interval '31 days')`, zoe.userID)
	if r := zoe.want(200, "GET", twoStep, nil); r.value("sessions_ended_at") != nil || r.value("notice_pending") != false {
		t.Errorf("after a month = %s", r.body)
	}
}

func TestWhoEndsTheSessionsOfAPerson(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira, zoe := in.firstAccount(), in.register("mira", nil), in.register("zoe", nil)
	for _, id := range []string{admin.userID, strings.ToUpper(admin.userID)} {
		admin.refused(403, "self_sessions", "DELETE", sessionsOf(id), nil)
	}
	mira.refused(403, "instance_admin_required", "DELETE", sessionsOf(zoe.userID), nil)
	mira.refused(403, "instance_admin_required", "DELETE", sessionsOf(mira.userID), nil)
	in.visitor().refused(401, "unauthenticated", "DELETE", sessionsOf(mira.userID), nil)
	admin.refused(403, "cross_origin_request", "DELETE", sessionsOf(mira.userID), nil, "Sec-Fetch-Site: cross-site")
	for _, id := range []string{"mira", admin.want(200, "GET", "/admin/authentication", nil).str("new_provider.id")} {
		admin.refused(404, "not_found", "DELETE", sessionsOf(id), nil)
	}
	in.exec(`UPDATE sessions SET created_at = now() - interval '61 minutes' WHERE user_id = $1`, admin.userID)
	admin.refused(403, "recent_sign_in_required", "DELETE", sessionsOf(mira.userID), nil)
	for _, c := range []*client{admin, mira, zoe} {
		c.want(200, "GET", "/me", nil)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action LIKE 'account.sessions%'`); n != 0 {
		t.Errorf("refused requests recorded %d ends", n)
	}
}

func TestAnAdministratorEndsASessionThatEndsOthers(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, thief := in.firstAccount(), in.register("mira", nil)
	turns, stop := thief.keepsEndingSessions()
	turns(2)
	admin.want(200, "DELETE", sessionsOf(thief.userID), nil)
	owner := thief.signsIn()
	turns(2)
	stop()
	owner.want(200, "GET", "/me", nil)
	thief.refused(401, "unauthenticated", "GET", "/me", nil)
	if n := in.sessionsLeft(thief.userID); n != 1 {
		t.Errorf("%d sessions are left, want 1", n)
	}
}
