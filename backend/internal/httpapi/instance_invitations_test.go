package httpapi_test

import (
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	instanceInvitations = "/admin/invitations"
	previewInvitation   = "/auth/invitations/preview"
	inviteOnly          = "PARCEL_REGISTRATION=invite_only"
)

func (c *client) invitesPerson(email string) (id, token string) {
	c.in.t.Helper()
	r := c.want(201, "POST", instanceInvitations, object{"email": email})
	return r.str("invitation.id"), r.str("token")
}

func (c *client) invited() []string {
	c.in.t.Helper()
	return c.want(200, "GET", instanceInvitations, nil).items("data", "email")
}

func joining(email, token string) object {
	return object{"email": email, "password": secret, "name": "Kai", "invitation_token": token}
}

func (in *instance) deadInvitation(email, token string) {
	in.t.Helper()
	b := in.visitor()
	b.refused(404, "invitation_invalid", "POST", previewInvitation, object{"token": token})
	b.refused(404, "invitation_invalid", "POST", "/auth/register", joining(email, token))
	if n := in.count(`SELECT count(*) FROM users WHERE email = $1 AND name = 'Kai'`, email); n != 0 {
		in.t.Errorf("%s got an account with a link that does not work", email)
	}
}

func (c *client) registersWith(token string) *client {
	c.in.t.Helper()
	c.email = "kai@example.test"
	c.userID = c.want(201, "POST", "/auth/register", joining(c.email, token)).str("user.id")
	return c
}

func (c *client) belongsNowhere() {
	c.in.t.Helper()
	me := c.want(200, "GET", "/me", nil)
	if me.value("user.instance_admin") != false || !slices.Equal(me.items("organizations", "organization.kind"), []string{"personal"}) {
		c.in.t.Errorf("the new account = %s", me.body)
	}
	c.refused(403, "instance_admin_required", "GET", instanceInvitations, nil)
}

func (in *instance) registeredBy(c *client) string {
	in.t.Helper()
	return in.text(`SELECT metadata::text FROM audit_events WHERE action = 'account.register' AND actor_id = $1`, c.userID)
}

func TestInvitingAPersonToTheInstance(t *testing.T) {
	t.Parallel()
	in := start(t, inviteOnly)
	admin := in.firstAccount()
	r := admin.want(201, "POST", instanceInvitations, object{"email": " Kai@Example.test "})
	id, token := r.str("invitation.id"), r.str("token")
	if r.str("url") != appOrigin+"/invite#"+token || len(token) != 43 || r.Header.Get("Cache-Control") != "no-store" ||
		r.str("invitation.email") != "kai@example.test" || r.str("invitation.invited_by") != "admin" {
		t.Errorf("created = %s", r.body)
	}
	ends, err := time.Parse(time.RFC3339, r.str("invitation.expires_at"))
	if left := time.Until(ends); err != nil || left > 7*24*time.Hour || left < 7*24*time.Hour-time.Minute {
		t.Errorf("the link ends at %v", ends)
	}
	if got, want := in.recorded("instance_invitation.create"), "user "+admin.userID+" instance_invitation "+id+" kai@example.test {}"; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	list := admin.want(200, "GET", instanceInvitations, nil)
	if list.str("data.0.id") != id || list.str("data.0.expires_at") != r.str("invitation.expires_at") || strings.Contains(string(list.body), token) {
		t.Errorf("the list = %s", list.body)
	}

	preview := in.visitor().want(200, "POST", previewInvitation, object{"token": token})
	if preview.value("organization_name") != nil || preview.value("role_name") != nil || preview.str("email") != "kai@example.test" ||
		preview.value("account_exists") != false || preview.value("requires_two_step") != false || preview.str("expires_at") != r.str("invitation.expires_at") {
		t.Errorf("preview = %s", preview.body)
	}
	in.visitor().refused(403, "registration_closed", "POST", "/auth/register", object{"email": "kai@example.test", "password": secret, "name": "Kai"})
	in.visitor().refused(403, "invitation_for_another_email", "POST", "/auth/register", joining("thief@example.test", token))
	admin.refused(403, "invitation_for_another_email", "POST", "/auth/invitations/accept", object{"token": token})

	kai := in.visitor().registersWith(token)
	kai.belongsNowhere()
	if got, want := in.registeredBy(kai), `{"method": "password", "instance_invitation": {"id": "`+id+`", "invited_by": "`+admin.userID+`", "invited_by_name": "admin"}}`; got != want {
		t.Errorf("registered = %s, want %s", got, want)
	}
	in.deadInvitation("thief@example.test", token)
	kai.refused(404, "invitation_invalid", "POST", "/auth/invitations/accept", object{"token": token})
	if left := admin.invited(); len(left) != 0 {
		t.Errorf("still pending: %v", left)
	}
	admin.refused(404, "not_found", "DELETE", instanceInvitations+"/"+id, nil)
}

func TestWhoInvitesToTheInstance(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, member := in.firstAccount(), in.register("mira", nil)
	_, key := admin.workspace().key([]string{"org:read"}, nil)
	body := object{"email": "kai@example.test"}
	for _, r := range []struct {
		method, target string
		body           any
	}{
		{"GET", instanceInvitations, nil}, {"POST", instanceInvitations, body}, {"DELETE", instanceInvitations + "/" + member.userID, nil},
		{"PUT", instanceAdministrator(member.userID), object{"instance_admin": true}},
	} {
		in.visitor().refused(401, "unauthenticated", r.method, r.target, r.body)
		member.refused(403, "instance_admin_required", r.method, r.target, r.body)
		in.keyClient(key).refused(403, "session_required", r.method, r.target, r.body)
		for _, site := range []string{"cross-site", "same-site"} {
			admin.refused(403, "cross_origin_request", r.method, r.target, r.body, "Sec-Fetch-Site: "+site)
		}
	}
	admin.ages()
	admin.refused(403, "recent_sign_in_required", "POST", instanceInvitations, body)
	admin.refused(403, "recent_sign_in_required", "PUT", instanceAdministrator(member.userID), object{"instance_admin": true})
	if n := in.count(`SELECT count(*) FROM instance_invitations`) + in.count(`SELECT count(*) FROM audit_events WHERE action LIKE 'instance_invitation.%' OR action LIKE 'account.instance_admin_%'`); n != 0 {
		t.Errorf("refused requests left %d rows", n)
	}
	if n := in.count(`SELECT count(*) FROM users WHERE instance_admin`); n != 1 {
		t.Errorf("%d administrators", n)
	}
}

func TestInstanceInvitationsThatDoNotWork(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, owner := in.firstAccount(), in.register("zoe", nil), in.tenant("olive")
	admin.makes(zoe, true)
	in.boot(inviteOnly)
	for name, ends := range map[string]func(id, email string){
		"expired": func(id, _ string) {
			in.exec(`UPDATE instance_invitations SET expires_at = now() WHERE id = $1`, id)
			admin.refused(404, "not_found", "DELETE", instanceInvitations+"/"+id, nil)
		},
		"revoked": func(id, email string) {
			admin.want(204, "DELETE", instanceInvitations+"/"+id, nil)
			if got, want := in.recorded("instance_invitation.revoke"), "user "+admin.userID+" instance_invitation "+id+" "+email+" {}"; got != want {
				t.Errorf("recorded = %s, want %s", got, want)
			}
			admin.refused(404, "not_found", "DELETE", instanceInvitations+"/"+id, nil)
		},
		"overtaken": func(id, email string) {
			joined := in.register("overtaken", object{"invitation_token": owner.invite(email, "viewer")})
			if got := in.registeredBy(joined); got != `{"method": "password"}` {
				t.Errorf("an invitation of an organization registered = %s", got)
			}
			admin.refused(404, "not_found", "DELETE", instanceInvitations+"/"+id, nil)
		},
	} {
		email := name + "@example.test"
		id, token := zoe.invitesPerson(email)
		in.visitor().want(200, "POST", previewInvitation, object{"token": token})
		ends(id, email)
		in.deadInvitation(email, token)
		if left := admin.invited(); len(left) != 0 {
			t.Errorf("%s: still pending: %v", name, left)
		}
	}

	const email = "kai@example.test"
	firstID, first := admin.invitesPerson(email)
	secondID, second := zoe.invitesPerson(email)
	in.deadInvitation(email, first)
	if r := admin.want(200, "GET", instanceInvitations, nil); firstID == secondID || !slices.Equal(r.items("data", "id"), []string{secondID}) || r.str("data.0.invited_by") != "zoe" {
		t.Errorf("after a new invitation = %s", r.body)
	}
	admin.refused(404, "not_found", "DELETE", instanceInvitations+"/"+firstID, nil)
	admin.refused(404, "not_found", "DELETE", instanceInvitations+"/kai", nil)
	for _, unknown := range []string{"", "x", strings.Repeat("x", 43), second + "x", second[:42]} {
		in.visitor().refused(404, "invitation_invalid", "POST", previewInvitation, object{"token": unknown})
	}

	for off, on := range map[string]string{
		`UPDATE users SET disabled_at = now() WHERE id = $1`:    `UPDATE users SET disabled_at = NULL WHERE id = $1`,
		`UPDATE users SET instance_admin = false WHERE id = $1`: `UPDATE users SET instance_admin = true WHERE id = $1`,
	} {
		in.exec(off, zoe.userID)
		in.deadInvitation(email, second)
		in.exec(on, zoe.userID)
		in.visitor().want(200, "POST", previewInvitation, object{"token": second})
	}
	admin.makes(zoe, false)
	admin.makes(zoe, true)
	in.deadInvitation(email, second)

	thirdID, third := zoe.invitesPerson(email)
	in.exec(`UPDATE instance_invitations SET expires_at = now() WHERE id = $1`, thirdID)
	_, fourth := zoe.invitesPerson(email)
	in.deadInvitation(email, third)
	in.visitor().registersWith(fourth).belongsNowhere()
}

func TestInvitingAnAddressThatHasAnAccount(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, mira := in.firstAccount(), in.register("mira", nil)
	for _, address := range []string{"", "mira", "mira@example.test, zoe@example.test", "k\u0430i@example.test\u200b", strings.Repeat("a", 250) + "@example.test"} {
		if r := admin.refused(422, "validation_failed", "POST", instanceInvitations, object{"email": address}); r.str("errors.0.field") != "email" {
			t.Errorf("%q = %s", address, r.body)
		}
	}
	_, token := admin.invitesPerson("kai@example.test")
	if got := in.recorded("account.look_up"); got != "" {
		t.Errorf("recorded without an account = %s", got)
	}
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, mira.userID)
	again := "Idempotency-Key: invitation"
	looked := "user " + admin.userID + " account " + mira.userID + ` mira@example.test {"found": true}`
	for n := range 2 {
		r := admin.refused(409, "account_exists", "POST", instanceInvitations, object{"email": "Mira@example.test"}, again)
		if strings.Contains(string(r.body), mira.userID) {
			t.Errorf("the refusal says %s", r.body)
		}
		if got, want := in.recorded("account.look_up"), strings.Repeat(looked+", ", n)+looked; got != want {
			t.Errorf("recorded = %s, want %s", got, want)
		}
	}
	if left := admin.invited(); !slices.Equal(left, []string{"kai@example.test"}) || in.logged(nil, "instance_invitation.create") != 1 {
		t.Errorf("pending = %v", left)
	}

	in.exec(`UPDATE users SET disabled_at = NULL, email = 'kai@example.test' WHERE id = $1`, mira.userID)
	mira.refused(404, "invitation_invalid", "POST", "/auth/invitations/accept", object{"token": token})
}

func TestTheListOfInstanceInvitations(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	for _, name := range []string{"a", "b", "c", "d"} {
		admin.invitesPerson(name + "@example.test")
	}
	in.exec(`UPDATE instance_invitations SET created_at = '2026-12-01' WHERE email <> 'a@example.test'`)
	admin.invitesPerson("b@example.test")
	var seen []string
	for target := instanceInvitations + "?limit=1"; len(seen) < 5; {
		r := admin.want(200, "GET", target, nil)
		seen = append(seen, r.items("data", "email")...)
		next, more := r.value("next_cursor").(string)
		if !more {
			break
		}
		target = instanceInvitations + "?limit=1&cursor=" + next
	}
	if len(seen) != 4 || seen[0] != "b@example.test" || seen[1] != "a@example.test" || seen[2] == seen[3] {
		t.Errorf("in pages = %v", seen)
	}
	admin.refused(422, "validation_failed", "GET", instanceInvitations+"?cursor=x", nil)
}

func TestInstanceInvitationsStaySecret(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	again, body := []string{"Idempotency-Key: invitation"}, object{"email": "kai@example.test"}
	token := admin.want(201, "POST", instanceInvitations, body, again...).str("token")
	admin.refused(409, "idempotency_secret_not_replayable", "POST", instanceInvitations, body, again...)
	in.visitor().want(200, "POST", previewInvitation, object{"token": token})
	in.visitor().registersWith(token)
	_, waiting := admin.invitesPerson("noor@example.test")
	places := map[string]string{"the log": in.logs.String()}
	for _, table := range []string{"audit_events", "instance_invitations", "idempotency_keys"} {
		places[table] = in.text(`SELECT coalesce(string_agg(t::text, ' '), '') FROM ` + table + ` t`)
	}
	for place, text := range places {
		if text == "" || strings.Contains(text, token) || strings.Contains(text, waiting) {
			t.Errorf("%s is empty or holds a link", place)
		}
	}
}

func TestInvitingIsLimitedForEachAdministrator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe := in.firstAccount(), in.register("zoe", nil)
	admin.makes(zoe, true)
	created := 0
	for ; created < 30; created++ {
		admin.ip = in.visitor().ip
		if r := admin.send("POST", instanceInvitations, object{"email": "kai@example.test"}); r.StatusCode != 201 {
			r.is(429, "rate_limited")
			if r.Header.Get("Retry-After") == "" {
				t.Error("the answer does not say when to try again")
			}
			break
		}
	}
	if created < 10 || created == 30 {
		t.Errorf("limited after %d invitations", created)
	}
	zoe.ip = admin.ip
	zoe.invitesPerson("kai@example.test")
}

func TestAnInstanceInvitationAndAProvider(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	mira := in.register("mira", nil)
	idp.as("subject-mira", mira.email, true).joins(mira)
	in.boot(inviteOnly)
	id, token := admin.invitesPerson("kai@provider.test")

	other := in.visitor()
	other.wantStep("connect", idp.as("subject-other", "other@provider.test", true).signIn(other, token))
	if other.attempt().value("may_register") != false {
		t.Error("the invitation opens an account for another address")
	}
	other.refused(403, "invitation_for_another_email", "POST", "/auth/attempt/register", object{"name": "Other"})
	known := in.visitor()
	known.wantStep("refused invitation_for_another_email", idp.as("subject-mira", mira.email, true).signIn(known, token))

	kai := in.visitor()
	kai.wantStep("connect", idp.as("subject-kai", "kai@provider.test", true).signIn(kai, token))
	if kai.attempt().value("may_register") != true {
		t.Error("the invitation does not open an account")
	}
	kai.userID = kai.want(201, "POST", "/auth/attempt/register", object{"name": "Kai"}).str("user.id")
	kai.belongsNowhere()
	want := `"instance_invitation": {"id": "` + id + `", "invited_by": "` + admin.userID + `", "invited_by_name": "admin"}`
	if got := in.registeredBy(kai); !strings.Contains(got, want) || !strings.Contains(got, `"method": "provider"`) {
		t.Errorf("registered = %s", got)
	}
	in.deadInvitation("thief@provider.test", token)
	in.visitor().refused(404, "invitation_invalid", "POST", "/auth/providers/"+idp.id+"/start", object{"invitation_token": token})
	again := in.visitor()
	again.wantStep("signed_in", idp.signIn(again))
}

func TestAnInstanceInvitationWhileRegistrationIsOpen(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	id, token := admin.invitesPerson("kai@example.test")
	in.visitor().refused(403, "invitation_for_another_email", "POST", "/auth/register", joining("thief@example.test", token))
	kai := in.visitor().registersWith(token)
	kai.belongsNowhere()
	if got := in.registeredBy(kai); !strings.Contains(got, id) {
		t.Errorf("registered = %s", got)
	}

	_, token = admin.invitesPerson("late@example.test")
	in.exec(`UPDATE instance_invitations SET expires_at = now() WHERE email = 'late@example.test'`)
	in.deadInvitation("late@example.test", token)

	id, token = admin.invitesPerson("noor@example.test")
	noor := in.register("noor", nil)
	if got := in.registeredBy(noor); got != `{"method": "password"}` {
		t.Errorf("registered without the link = %s", got)
	}
	in.visitor().refused(404, "invitation_invalid", "POST", previewInvitation, object{"token": token})
	admin.refused(404, "not_found", "DELETE", instanceInvitations+"/"+id, nil)
}

func TestUsingAnInstanceInvitationAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe := in.firstAccount(), in.register("zoe", nil)
	admin.makes(zoe, true)
	in.boot(inviteOnly)

	_, token := admin.invitesPerson("twice@example.test")
	results := in.atOnce(`instance_invitations WHERE email = 'twice@example.test'`, []*client{in.visitor(), in.visitor()}, func(b *client) response {
		return b.send("POST", "/auth/register", joining("twice@example.test", token))
	})
	if results[0] != 201 || results[1] != 409 {
		t.Errorf("two people with one link = %v", results)
	}

	for name, change := range map[string]struct {
		rows   string
		held   func(id string) string
		sends  func(id, email string) response
		first  int
		second int
	}{
		"revoked": {`instance_invitations WHERE id = $1`, func(id string) string { return id }, func(id, _ string) response {
			return admin.send("DELETE", instanceInvitations+"/"+id, nil)
		}, 204, 404},
		"demoted": {`users WHERE id = $1`, func(string) string { return zoe.userID }, func(string, string) response {
			return admin.send("PUT", instanceAdministrator(zoe.userID), object{"instance_admin": false})
		}, 200, 200},
		"replaced": {`instance_invitations WHERE id = $1`, func(id string) string { return id }, func(_, email string) response {
			return admin.send("POST", instanceInvitations, object{"email": email})
		}, 201, 409},
	} {
		for _, changeFirst := range []bool{true, false} {
			in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, zoe.userID)
			email := name + "-last@example.test"
			if changeFirst {
				email = name + "-first@example.test"
			}
			id, token := zoe.invitesPerson(email)
			changes := func() response { return change.sends(id, email) }
			registers := func() response { return in.visitor().send("POST", "/auth/register", joining(email, token)) }
			if changeFirst {
				answers := in.inTurn(change.rows, change.held(id), changes, registers)
				answers[0].is(change.first, "")
				answers[1].is(404, "invitation_invalid")
			} else {
				answers := in.inTurn(change.rows, change.held(id), registers, changes)
				answers[0].is(201, "")
				answers[1].is(change.second, "")
			}
			if n, want := in.count(`SELECT count(*) FROM users WHERE email = $1`, email), map[bool]int{true: 0, false: 1}[changeFirst]; n != want {
				t.Errorf("%s, change first %v: %d accounts, want %d", name, changeFirst, n, want)
			}
		}
	}
	if left := admin.invited(); !slices.Equal(left, []string{"replaced-first@example.test"}) {
		t.Errorf("still pending: %v", left)
	}
}

func TestTheCleanupRemovesOldInstanceInvitations(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	admin.invitesPerson("old@example.test")
	in.exec(`UPDATE instance_invitations SET expires_at = now()`)
	_, token := admin.invitesPerson("kai@example.test")
	in.app.Maintain(t.Context())
	if left := in.text(`SELECT string_agg(email, ' ') FROM instance_invitations`); left != "kai@example.test" {
		t.Errorf("the cleanup left %s", left)
	}
	in.visitor().want(200, "POST", previewInvitation, object{"token": token})
}
