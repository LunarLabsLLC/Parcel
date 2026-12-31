package httpapi_test

import (
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func instanceAdministrator(accountID string) string {
	return "/admin/accounts/" + accountID + "/instance-admin"
}

func (c *client) makes(account *client, admin bool) {
	c.in.t.Helper()
	r := c.want(200, "PUT", instanceAdministrator(account.userID), object{"instance_admin": admin})
	if r.str("id") != account.userID || r.value("instance_admin") != admin {
		c.in.t.Errorf("the account = %s", r.body)
	}
}

func TestMakingAnInstanceAdministrator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, mira, olive := in.firstAccount(), in.register("zoe", nil), in.register("mira", nil), in.register("olive", nil)
	zoe.refused(403, "instance_admin_required", "GET", instanceAudit, nil)
	admin.makes(zoe, true)
	zoe.want(200, "GET", "/admin/accounts?email="+mira.email, nil)
	if zoe.want(200, "GET", "/me", nil).value("user.instance_admin") != true {
		t.Error("the new administrator does not see it")
	}
	link := zoe.recovers(mira)
	in.visitor().want(204, "POST", useRecovery, recovering(zoe.recovers(olive), newSecret))
	_, token := zoe.invitesPerson("kai@example.test")
	admin.makes(zoe, true)
	about := " account " + zoe.userID + " zoe@example.test {}"
	if got, want := in.recorded("account.instance_admin_grant"), "user "+admin.userID+about; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}

	admin.makes(zoe, false)
	admin.makes(zoe, false)
	if got, want := in.recorded("account.instance_admin_revoke"), "user "+admin.userID+about; got != want {
		t.Errorf("recorded = %s, want %s", got, want)
	}
	if n := in.logged(nil, "account.instance_admin_grant") + in.logged(nil, "account.instance_admin_revoke"); n != 2 {
		t.Errorf("%d changes are in the log of the instance, want 2", n)
	}
	zoe.refused(403, "instance_admin_required", "GET", instanceAudit, nil)
	if zoe.want(200, "GET", "/me", nil).value("user.instance_admin") != false {
		t.Error("the account still says that it is an administrator")
	}
	admin.want(200, "GET", instanceAudit, nil)

	admin.makes(zoe, true)
	in.invalid(link)
	in.visitor().refused(404, "invitation_invalid", "POST", previewInvitation, object{"token": token})
	if left := admin.invited(); len(left) != 0 {
		t.Errorf("still pending: %v", left)
	}
	if n := in.count(`SELECT count(*) FROM recovery_links WHERE user_id = $1 AND used_at IS NOT NULL`, olive.userID); n != 1 {
		t.Error("the owner of an account cannot replace the password of a used link any more")
	}
}

func TestAFormerAdministratorLeavesNoLink(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, mira := in.firstAccount(), in.register("zoe", nil), in.register("mira", nil)
	removes := func() response {
		return admin.send("PUT", instanceAdministrator(zoe.userID), object{"instance_admin": false})
	}
	creates := []func() response{
		func() response { return zoe.send("POST", instanceInvitations, object{"email": "kai@example.test"}) },
		func() response { return zoe.send("POST", recoveryLink(mira.userID), nil) },
	}
	const held = `users WHERE id = $1`

	_, token := admin.invitesPerson("kai@example.test")
	link := admin.recovers(mira)
	for _, create := range creates {
		admin.makes(zoe, true)
		answers := in.inTurn(held, zoe.userID, removes, create)
		answers[0].is(200, "")
		answers[1].is(403, "instance_admin_required")
	}
	in.visitor().want(200, "POST", previewInvitation, object{"token": token})
	in.visitor().want(204, "POST", checkRecovery, object{"token": link})

	for _, create := range creates {
		admin.makes(zoe, true)
		answers := in.inTurn(held, zoe.userID, create, removes)
		answers[0].is(201, "")
		answers[1].is(200, "")
	}
	if n := in.count(`SELECT (SELECT count(*) FROM instance_invitations) + (SELECT count(*) FROM recovery_links)`); n != 0 {
		t.Errorf("%d links are left", n)
	}

	in.exec(`UPDATE users SET instance_admin = true, disabled_at = now() WHERE id = $1`, zoe.userID)
	if err := authz.StillInstanceAdmin(t.Context(), in.pool, zoe.userID); err == nil {
		t.Error("a disabled account still counts as an administrator")
	}
}

func TestWhoCannotBeMadeAnAdministrator(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, mira := in.firstAccount(), in.register("zoe", nil), in.register("mira", nil)
	admin.makes(zoe, true)
	for _, id := range []string{admin.userID, strings.ToUpper(admin.userID)} {
		for _, wanted := range []bool{true, false} {
			admin.refused(403, "self_instance_admin", "PUT", instanceAdministrator(id), object{"instance_admin": wanted})
		}
	}
	for _, id := range []string{"mira", "00000000-0000-0000-0000-000000000000"} {
		admin.refused(404, "not_found", "PUT", instanceAdministrator(id), object{"instance_admin": true})
	}
	for _, body := range []object{{}, {"instance_admin": nil}} {
		if r := admin.refused(422, "validation_failed", "PUT", instanceAdministrator(zoe.userID), body); r.str("errors.0.field") != "instance_admin" {
			t.Errorf("without a value = %s", r.body)
		}
	}
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = ANY ($1)`, []string{zoe.userID, mira.userID})
	admin.refused(409, "account_disabled", "PUT", instanceAdministrator(mira.userID), object{"instance_admin": true})
	admin.makes(mira, false)
	admin.makes(zoe, false)
	if names := in.text(`SELECT string_agg(name, ' ' ORDER BY name) FROM users WHERE instance_admin`); names != "admin" {
		t.Errorf("administrators = %s", names)
	}
	if n := in.logged(nil, "account.instance_admin_grant") + in.logged(nil, "account.instance_admin_revoke"); n != 2 {
		t.Errorf("%d changes are recorded, want 2", n)
	}
}

func TestAdministratorsRemoveEachOtherAtTheSameMoment(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin, zoe, mira := in.firstAccount(), in.register("zoe", nil), in.register("mira", nil)
	removes := func(by, account *client) func() response {
		return func() response {
			return by.send("PUT", instanceAdministrator(account.userID), object{"instance_admin": false})
		}
	}
	administrators := func(want string) {
		t.Helper()
		if got := in.text(`SELECT string_agg(name, ' ' ORDER BY name) FROM users WHERE instance_admin AND disabled_at IS NULL`); got != want {
			t.Errorf("administrators = %s, want %s", got, want)
		}
	}
	held := `users WHERE instance_admin AND $1 <> ''`

	admin.makes(zoe, true)
	answers := in.inTurn(held, "all", removes(admin, zoe), removes(zoe, admin))
	answers[0].is(200, "")
	answers[1].is(409, "last_instance_admin")
	administrators("admin")

	admin.makes(zoe, true)
	in.exec(`UPDATE users SET instance_admin = true, disabled_at = now() WHERE id = $1`, mira.userID)
	answers = in.inTurn(held, "all", removes(admin, zoe), removes(zoe, admin))
	answers[0].is(200, "")
	answers[1].is(409, "last_instance_admin")
	administrators("admin")

	in.exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, mira.userID)
	admin.makes(zoe, true)
	answers = in.inTurn(held, "all", removes(admin, zoe), removes(zoe, admin))
	answers[0].is(200, "")
	answers[1].is(403, "instance_admin_required")
	administrators("admin mira")

	admin.makes(zoe, true)
	olive := in.register("olive", nil)
	answers = in.inTurn(held, "all", removes(admin, zoe), func() response {
		return zoe.send("PUT", instanceAdministrator(olive.userID), object{"instance_admin": true})
	})
	answers[0].is(200, "")
	answers[1].is(403, "instance_admin_required")
	administrators("admin mira")

	const disable = `UPDATE users SET disabled_at = now() WHERE id = $1`
	in.changesDuring(func() response {
		return admin.send("PUT", instanceAdministrator(olive.userID), object{"instance_admin": true})
	}, olive.userID, disable, olive.userID).is(409, "account_disabled")
	administrators("admin mira")

	admin.makes(zoe, true)
	in.changesDuring(removes(zoe, mira), zoe.userID, disable, zoe.userID).is(403, "instance_admin_required")
	administrators("admin mira")

	in.changesDuring(removes(admin, mira), mira.userID, `DELETE FROM sessions WHERE user_id = $1`, admin.userID).is(401, "unauthenticated")
	administrators("admin mira")
}
