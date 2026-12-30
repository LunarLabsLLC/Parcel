package httpapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

func (tn tenant) requirement() string { return "/orgs/" + tn.org + "/two-step" }

func (tn tenant) reviewed() object {
	tn.in.t.Helper()
	return object{"required": true, "review": tn.want(200, "GET", tn.requirement(), nil).str("members.review")}
}

func (tn tenant) requires() {
	tn.in.t.Helper()
	tn.want(200, "PUT", tn.requirement(), tn.reviewed())
}

func (c *client) accessTo(org string) (setupNeeded, requires any) {
	c.in.t.Helper()
	me := c.want(200, "GET", "/me", nil)
	i := slices.Index(me.items("organizations", "organization.id"), org)
	if i < 0 {
		c.in.t.Fatalf("%s is not a member of %s", c.email, org)
	}
	at := fmt.Sprintf("organizations.%d.", i)
	return me.value(at + "two_step_setup_needed"), me.value(at + "organization.requires_two_step")
}

func TestRequiringTwoStepSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	member := owner.join("mira", "developer")
	elsewhere := in.tenant("other")
	member.want(200, "POST", "/auth/invitations/accept", object{"token": elsewhere.invite(member.email, "viewer")})
	preview := object{"token": owner.invite("guest@example.test", "viewer")}

	r := owner.want(200, "GET", owner.requirement(), nil)
	if r.value("required") != false || r.value("since") != nil || r.value("members.total") != 3.0 || r.value("members.using") != 0.0 ||
		r.value("members.own_two_step") != false || r.value("provider_sign_in_counts") != false ||
		!slices.Equal(r.items("members.without", "name"), []string{"mira", "olive", "olive-member"}) {
		t.Errorf("before = %s", r.body)
	}
	owner.refused(409, "own_two_step_off", "PUT", owner.requirement(), owner.reviewed())
	owner.setsUpApp()
	stale := owner.reviewed()
	third := owner.join("third", "viewer")
	owner.refused(409, "members_changed", "PUT", owner.requirement(), stale)
	owner.refused(409, "members_changed", "PUT", owner.requirement(), object{"required": true})
	if needed, requires := member.accessTo(owner.org); needed != false || requires != false {
		t.Errorf("before = %v, %v", needed, requires)
	}
	third.want(200, "GET", "/orgs/"+owner.org, nil)

	r = owner.want(200, "PUT", owner.requirement(), owner.reviewed())
	if r.value("required") != true || r.value("since") == nil || r.str("required_by.id") != owner.userID || r.value("members.using") != 1.0 {
		t.Errorf("after = %s", r.body)
	}
	owner.want(200, "PUT", owner.requirement(), owner.reviewed())
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'organization.two_step_require' AND organization_id = $1 AND metadata->>'shut_out' = '3'`, owner.org); n != 1 {
		t.Errorf("recorded %d times", n)
	}
	if in.visitor().want(200, "POST", "/auth/invitations/preview", preview).value("requires_two_step") != true {
		t.Error("the invitation does not say so")
	}

	for _, route := range tenantRoutes(in) {
		member.refused(403, "two_step_required", route.Method, owner.fill(route.Path), attack(owner, route))
	}
	if needed, requires := member.accessTo(owner.org); needed != true || requires != true {
		t.Errorf("after = %v, %v", needed, requires)
	}
	if needed, _ := member.accessTo(elsewhere.org); needed != false {
		t.Error("another organization is affected")
	}
	member.want(200, "GET", "/orgs/"+elsewhere.org, nil)
	owner.want(200, "GET", "/orgs/"+owner.org, nil)

	member.setsUpApp()
	member.want(200, "GET", owner.at("/objects"), nil)
	if needed, _ := member.accessTo(owner.org); needed != false {
		t.Error("set-up is still needed")
	}
	member.refused(409, "two_step_required_by_organization", "DELETE", authenticatorApp, nil)
	r = member.want(200, "GET", twoStep, nil)
	if r.value("authenticator_app.can_remove") != false || !slices.Equal(r.items("required_by", "name"), []string{"olive Org"}) {
		t.Errorf("methods = %s", r.body)
	}
	member.want(204, "DELETE", "/orgs/"+owner.org+"/members/"+member.userID, nil)
	member.want(200, "DELETE", authenticatorApp, nil)

	r = owner.want(200, "PUT", owner.requirement(), object{"required": false})
	if r.value("required") != false || r.value("since") != nil || r.value("required_by") != nil {
		t.Errorf("stopped = %s", r.body)
	}
	third.want(200, "GET", "/orgs/"+owner.org, nil)
	owner.want(200, "PUT", owner.requirement(), object{"required": false})
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'organization.two_step_stop_requiring' AND organization_id = $1`, owner.org); n != 1 {
		t.Errorf("recorded %d times", n)
	}
}

func TestAMemberWhoIsShutOutCanLeave(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	member, other := owner.join("mira", "admin"), owner.join("zoe", "viewer")
	made := member.want(201, "POST", "/orgs/"+owner.org+"/api-keys", object{"name": "ci", "scopes": []string{"org:read"}, "project_id": nil, "expires_at": nil})
	owner.setsUpApp()
	owner.requires()
	membership := func(c *client) string { return "/orgs/" + owner.org + "/members/" + c.userID }
	member.refused(403, "two_step_required", "DELETE", membership(other), nil)
	member.refused(403, "two_step_required", "PATCH", membership(member), object{"role_id": owner.role("viewer")})
	in.keyClient(made.str("token")).refused(403, "permission_denied", "DELETE", membership(member), nil)
	in.tenant("stranger").refused(404, "not_found", "DELETE", membership(member), nil)
	member.want(204, "DELETE", membership(member), nil)
	member.refused(404, "not_found", "GET", "/orgs/"+owner.org, nil)
	other.refused(403, "two_step_required", "GET", "/orgs/"+owner.org, nil)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'member.remove' AND actor_id = $1 AND organization_id = $2`, member.userID, owner.org); n != 1 {
		t.Errorf("leaving was recorded %d times", n)
	}

	in.exec(`DELETE FROM authenticator_apps WHERE user_id = $1`, owner.userID)
	owner.refused(403, "two_step_required", "GET", "/orgs/"+owner.org, nil)
	owner.refused(409, "last_owner", "DELETE", membership(owner.client), nil)
}

func TestTheLastPasskeyStaysWhileItIsRequired(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	owner := in.tenant("olive")
	owner.setsUpApp()
	owner.requires()
	p := owner.join("mira", "developer").addsPasskey()
	if r := p.want(200, "GET", twoStep, nil); r.value("passkeys.0.can_remove") != false {
		t.Errorf("methods = %s", r.body)
	}
	p.refused(409, "two_step_required_by_organization", "DELETE", "/me/passkeys/"+p.id, nil)
	p.want(200, "GET", "/orgs/"+owner.org, nil)
	p.addsPasskey()
	p.want(200, "DELETE", "/me/passkeys/"+p.id, nil)
	p.want(200, "GET", "/orgs/"+owner.org, nil)
}

func TestOnlyOwnersRequireTwoStepSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	owner.setsUpApp()
	for _, role := range []string{"admin", "developer", "viewer"} {
		c := owner.join("a-"+role, role)
		c.setsUpApp()
		c.refused(403, "permission_denied", "PUT", owner.requirement(), object{"required": true, "review": "x"})
		if r := c.want(200, "GET", owner.requirement(), nil); r.value("required") != false || r.value("members") != nil {
			t.Errorf("%s reads %s", role, r.body)
		}
	}
	stranger := in.tenant("other")
	stranger.refused(404, "not_found", "GET", owner.requirement(), nil)
	stranger.refused(404, "not_found", "PUT", owner.requirement(), object{"required": false})
	owner.requires()
	key := in.keyClient(owner.apiKey)
	key.refused(403, "session_required", "PUT", owner.requirement(), object{"required": false})
	if r := key.want(200, "GET", owner.requirement(), nil); r.value("required") != true || r.value("members") != nil {
		t.Errorf("a key reads %s", r.body)
	}
	personal := tenant{client: owner.client, org: in.text(`SELECT id::text FROM organizations WHERE personal_user_id = $1`, owner.userID)}
	personal.refused(409, "personal_workspace", "PUT", personal.requirement(), personal.reviewed())
}

func TestTheRequirementNeedsARecentSignIn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.setsUpApp()
	owner.requires()
	reviewed := owner.reviewed()
	owner.ages()
	owner.refused(403, "recent_sign_in_required", "PUT", owner.requirement(), object{"required": false})
	owner.refused(403, "recent_sign_in_required", "PUT", owner.requirement(), reviewed)
	if r := owner.want(200, "GET", owner.requirement(), nil); r.value("required") != true {
		t.Errorf("after = %s", r.body)
	}
	viewer := owner.join("mira", "viewer")
	viewer.setsUpApp()
	viewer.ages()
	viewer.refused(403, "permission_denied", "PUT", owner.requirement(), object{"required": false})
}

func TestTheRequirementHasNoWayAround(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	admin := owner.join("mira", "admin")
	made := admin.want(201, "POST", "/orgs/"+owner.org+"/api-keys", object{"name": "ci", "scopes": []string{"object:read", "org:read"}, "project_id": nil, "expires_at": nil})
	preview := admin.want(200, "POST", owner.at("/previews"), object{"keys": []string{"secret.txt"}})
	owner.setsUpApp()
	owner.requires()

	admin.refused(403, "two_step_required", "POST", "/orgs/"+owner.org+"/api-keys", object{"name": "ci", "scopes": []string{"object:read"}, "project_id": nil, "expires_at": nil})
	admin.refused(403, "two_step_required", "POST", "/orgs/"+owner.org+"/api-keys/"+made.str("api_key.id")+"/rotate", object{"grace_period_seconds": 0})
	admin.refused(403, "two_step_required", "POST", "/orgs/"+owner.org+"/s3-keys", object{"name": "ci", "scopes": []string{"object:read"}, "project_id": nil, "expires_at": nil})
	if r := admin.send("GET", preview.str("data.0.url"), nil); r.StatusCode == http.StatusOK || strings.Contains(string(r.body), "olive secret") {
		t.Errorf("a preview from before still opens: %d", r.StatusCode)
	}

	admin.setsUpApp()
	owner.want(200, "GET", "/orgs/"+owner.org, nil)
	admin.want(200, "GET", "/orgs/"+owner.org, nil)
	in.exec(`DELETE FROM authenticator_apps WHERE user_id = $1`, admin.userID)
	admin.refused(403, "two_step_required", "GET", "/orgs/"+owner.org, nil)

	key := in.keyClient(made.str("token"))
	key.want(200, "GET", owner.at("/objects"), nil)
	if r := key.want(200, "GET", "/me", nil); r.value("organizations.0.two_step_setup_needed") != false {
		t.Errorf("a key needs a set-up: %s", r.body)
	}
	key.refused(403, "session_required", "GET", twoStep, nil)
}

func TestMembersShowOnlyWhetherItIsOn(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	developer := owner.join("mira", "developer")
	owner.join("zoe", "viewer")
	owner.setsUpApp()
	members := "/orgs/" + owner.org + "/members"
	if got := owner.want(200, "GET", members, nil).items("data", "two_step"); !slices.Equal(got, []string{"on", "off", "off"}) {
		t.Errorf("before = %v", got)
	}
	if r := developer.want(200, "GET", members, nil); r.value("data.0.two_step") != nil || r.value("data.1.two_step") != nil {
		t.Errorf("a developer reads %s", r.body)
	}
	developer.refused(403, "permission_denied", "GET", members+"?without_two_step=true", nil)
	owner.requires()
	if got := owner.want(200, "GET", members, nil).items("data", "two_step"); !slices.Equal(got, []string{"on", "shut_out", "shut_out"}) {
		t.Errorf("after = %v", got)
	}
	first := owner.want(200, "GET", members+"?without_two_step=true&limit=1", nil)
	next := owner.want(200, "GET", members+"?without_two_step=true&limit=1&cursor="+first.str("next_cursor"), nil)
	if first.str("data.0.name") != "mira" || next.str("data.0.name") != "zoe" || next.value("next_cursor") != nil {
		t.Errorf("filtered = %s %s", first.body, next.body)
	}
	owner.refused(422, "validation_failed", "GET", members+"?without_two_step=perhaps", nil)
	changed := owner.want(200, "PATCH", members+"/"+developer.userID, object{"role_id": owner.role("viewer")})
	if changed.str("two_step") != "shut_out" {
		t.Errorf("changed = %s", changed.body)
	}
	for i := range 11 {
		owner.join(fmt.Sprintf("guest-%02d", i), "viewer")
	}
	if r := owner.want(200, "GET", owner.requirement(), nil); len(r.items("members.without", "name")) != 10 || r.value("members.total") != 14.0 || r.value("members.using") != 1.0 {
		t.Errorf("review = %s", r.body)
	}
}

func TestAdministratorsDoNotResetThemselves(t *testing.T) {
	t.Parallel()
	admin := start(t).firstAccount()
	refused := func() {
		t.Helper()
		for _, id := range []string{admin.userID, strings.ToUpper(admin.userID)} {
			admin.refused(403, "self_reset", "DELETE", "/admin/accounts/"+id+"/two-step", nil)
		}
	}
	refused()
	admin.setsUpApp()
	refused()
	if r := admin.want(200, "GET", twoStep, nil); r.value("on") != true || r.value("reset_at") != nil {
		t.Errorf("after = %s", r.body)
	}
}

func TestTheNoticeOfAResetHidesWhileTwoStepSignInIsOn(t *testing.T) {
	t.Parallel()
	in, admin := startWithPasskeys(t)
	for name, turnsOn := range map[string]func(*client) (off string){
		"mira": func(c *client) string { c.setsUpApp(); return authenticatorApp },
		"zoe":  func(c *client) string { return "/me/passkeys/" + c.addsPasskey().id },
	} {
		account := in.register(name, nil)
		reads := func(when string, on, shown bool) string {
			t.Helper()
			r := account.want(200, "GET", twoStep, nil)
			if r.value("on") != on || (r.value("reset_at") != nil) != shown || r.value("notice_pending") != shown {
				t.Errorf("%s, %s: %s", name, when, r.body)
			}
			if !shown {
				return ""
			}
			return r.str("reset_at")
		}
		turnsOn(account)
		admin.want(204, "DELETE", "/admin/accounts/"+account.userID+"/two-step", nil)
		account.want(200, "POST", "/auth/login", account.credentials())
		at := reads("after the reset", false, true)
		off := turnsOn(account)
		reads("on again", true, false)
		account.want(200, "DELETE", off, nil)
		if again := reads("off again", false, true); again != at {
			t.Errorf("%s: reset at %s, then %s", name, at, again)
		}
	}
	rita := in.register("rita", nil)
	in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
		VALUES ('account.two_step_reset', 'system', 'Parcel', 'account', $1, now() - interval '31 days')`, rita.userID)
	if r := rita.want(200, "GET", twoStep, nil); r.value("reset_at") != nil {
		t.Errorf("after a month: %s", r.body)
	}
}

func TestNoticesArePendingUntilTheyAreSeen(t *testing.T) {
	t.Parallel()
	in, admin := startWithPasskeys(t)
	const seen = twoStep + "/notices/seen"
	zoe, app := in.register("zoe", nil), in.register("mira", nil).setsUpApp()
	other := app.entersWith("recovery_code", app.codes[0])
	pending := func(when string, want bool, notice string) {
		t.Helper()
		for _, b := range []*client{app.client, other} {
			if r := b.want(200, "GET", twoStep, nil); r.value("notice_pending") != want || notice != "" && r.value(notice) == nil {
				t.Errorf("%s: %s", when, r.body)
			}
		}
	}
	guesser := app.reachesSecondStep()
	waits := func(guesses int) {
		t.Helper()
		in.exec(`UPDATE authenticator_apps SET blocked_until = NULL`)
		for range guesses {
			guesser.refused(401, "invalid_code", "POST", "/auth/attempt/code", with("authenticator_app", app.wrong()))
		}
	}
	marks := func(notice string) {
		t.Helper()
		drawn := object{"through": app.want(200, "GET", twoStep, nil).str(notice)}
		for range 2 {
			app.want(204, "POST", seen, drawn)
		}
	}
	now := func() object { return object{"through": time.Now()} }

	app.want(204, "POST", seen, now())
	pending("nothing happened", false, "")
	waits(5)
	pending("after wrong codes", true, "wrong_codes")
	zoe.want(204, "POST", seen, now())
	in.visitor().refused(401, "unauthenticated", "POST", seen, now())
	app.refused(403, "cross_origin_request", "POST", seen, now(), "Sec-Fetch-Site: cross-site")
	pending("nobody else can mark them", true, "wrong_codes")
	app.ages()
	marks("wrong_codes.at")
	pending("after wrong codes were seen", false, "wrong_codes")
	waits(1)
	pending("after another wrong code", true, "wrong_codes")
	marks("wrong_codes.at")

	admin.want(204, "DELETE", "/admin/accounts/"+app.userID+"/two-step", nil)
	for _, b := range []*client{app.client, other} {
		b.want(200, "POST", "/auth/login", app.credentials())
	}
	pending("after a reset", true, "reset_at")
	marks("reset_at")
	pending("after the reset was seen", false, "reset_at")

	app.key = app.setsUpApp().key
	guesser = app.reachesSecondStep()
	waits(5)
	app.want(200, "DELETE", authenticatorApp, nil)
	other.want(200, "POST", "/auth/login", app.credentials())
	pending("wrong codes after the reset was seen", true, "wrong_codes")
	pending("wrong codes after the reset was seen", true, "reset_at")
}

func TestOnlyNoticesThatWereDrawnAreSeen(t *testing.T) {
	t.Parallel()
	in, _ := startWithPasskeys(t)
	mira := in.register("mira", nil)
	const seen = twoStep + "/notices/seen"
	arrives := func(ago string) {
		t.Helper()
		in.exec(`INSERT INTO audit_events (action, actor_type, actor_name, resource_type, resource_id, created_at)
			VALUES ('account.two_step_wait', 'system', 'Parcel', 'account', $1, now() - $2::interval)`, mira.userID, ago)
	}
	pending := func(when string, want bool) string {
		t.Helper()
		r := mira.want(200, "GET", twoStep, nil)
		if r.value("notice_pending") != want {
			t.Errorf("%s: %s", when, r.body)
		}
		return r.str("wrong_codes.at")
	}

	arrives("2 minutes")
	drawn := pending("the first notice", true)
	arrives("1 minute")
	mira.want(204, "POST", seen, object{"through": drawn})
	newest := pending("a notice arrived after the page was drawn", true)
	mira.want(204, "POST", seen, object{"through": newest})
	pending("the newest was drawn", false)
	mira.want(204, "POST", seen, object{"through": drawn})
	pending("an older page answers late", false)
	mira.want(204, "POST", seen, object{"through": time.Now().Add(time.Hour)})
	arrives("0")
	pending("a time in the future", true)

	for name, body := range map[string]any{
		"nothing": object{}, "null": object{"through": nil}, "a number": object{"through": 1}, "no time": object{"through": "yesterday"}, "a date": object{"through": "2026-12-28"},
	} {
		if r := mira.send("POST", seen, body); r.StatusCode != 422 || !strings.Contains(string(r.body), `"field":"through"`) {
			t.Errorf("%s = %d %s", name, r.StatusCode, r.body)
		}
	}
	mira.refused(400, "malformed_json", "POST", seen, "", "Content-Type: application/json")
	pending("nothing valid was sent", true)
}

func TestAnAdministratorResetsTwoStepSignIn(t *testing.T) {
	t.Parallel()
	in, admin := startWithPasskeys(t)
	p := in.register("mira", nil).addsPasskey()
	app := p.setsUpApp()
	pending := p.reachesSecondStep()
	found := admin.want(200, "GET", "/admin/accounts?email=Mira@example.test", nil)
	if found.str("data.0.id") != p.userID || found.value("data.0.two_step") != true || found.value("data.0.disabled") != false || len(found.items("data", "id")) != 1 {
		t.Errorf("found = %s", found.body)
	}
	if n := len(admin.want(200, "GET", "/admin/accounts?email=nobody@example.test", nil).items("data", "id")); n != 0 {
		t.Errorf("found %d accounts", n)
	}
	admin.refused(422, "validation_failed", "GET", "/admin/accounts?email=mira", nil)
	p.refused(403, "instance_admin_required", "GET", "/admin/accounts?email=mira@example.test", nil)
	lookedUp := in.text(`SELECT string_agg(concat_ws(' ', actor_id, resource_id, resource_name, metadata::text), ', ' ORDER BY created_at) FROM audit_events WHERE action = 'account.look_up'`)
	if want := admin.userID + " " + p.userID + ` mira@example.test {"found": true}, ` + admin.userID + `  {"found": false}`; lookedUp != want {
		t.Errorf("recorded = %s, want %s", lookedUp, want)
	}
	reset := func(id string) string { return "/admin/accounts/" + id + "/two-step" }
	admin.refused(404, "not_found", "DELETE", reset(admin.want(200, "GET", "/admin/authentication", nil).str("new_provider.id")), nil)
	p.refused(403, "instance_admin_required", "DELETE", reset(p.userID), nil)
	admin.want(204, "DELETE", reset(p.userID), nil)

	p.refused(401, "unauthenticated", "GET", "/me", nil)
	pending.refused(409, "sign_in_stopped", "POST", "/auth/attempt/code", with("recovery_code", p.codes[0]))
	b := in.visitor()
	p.signs(b, b.challenge("/auth/passkey")).is(401, "passkey_refused")
	p.want(200, "POST", "/auth/login", app.credentials())
	r := p.want(200, "GET", twoStep, nil)
	if at, err := time.Parse(time.RFC3339, r.str("reset_at")); err != nil || time.Since(at) > time.Minute || r.value("on") != false || r.value("recovery_codes") != nil || r.value("reset_by") != "administrator" {
		t.Errorf("after = %s", r.body)
	}
	recorded := in.text(`SELECT actor_id::text || ' ' || resource_id::text || ' ' || metadata::text FROM audit_events WHERE action = 'account.two_step_reset'`)
	if recorded != admin.userID+" "+p.userID+` {"methods": ["authenticator_app", "passkey"]}` {
		t.Errorf("recorded = %s", recorded)
	}
	admin.refused(409, "two_step_off", "DELETE", reset(p.userID), nil)
	p.setsUpApp()
	if r := p.want(200, "GET", twoStep, nil); r.value("on") != true || r.value("reset_at") != nil {
		t.Errorf("on again = %s", r.body)
	}

	only := in.register("zoe", nil).addsPasskey()
	in.exec(`UPDATE users SET password_hash = NULL, password_changed_at = NULL WHERE id = $1`, only.userID)
	admin.refused(409, "last_sign_in_method", "DELETE", reset(only.userID), nil)
	only.want(200, "GET", "/me", nil)
	if r := admin.want(200, "GET", "/admin/authentication", nil); r.value("passkeys.accounts") != 1.0 || r.value("passkeys.available") != true || r.value("passkeys.last_sign_in_at") != nil {
		t.Errorf("authentication = %s", r.body)
	}
}
