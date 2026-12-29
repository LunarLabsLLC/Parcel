package httpapi_test

import (
	"fmt"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (c *client) founds(slug string) string {
	c.in.t.Helper()
	return c.want(201, "POST", "/orgs", object{"name": slug, "slug": slug}).str("id")
}

func (c *client) cannotCreate(count, limit int, sentence string) {
	c.in.t.Helper()
	if me := c.want(200, "GET", "/me", nil); me.value("organization_limit.created") != float64(count) || me.value("organization_limit.limit") != float64(limit) {
		c.in.t.Errorf("me = %s", me.body)
	}
	r := c.refused(409, "organization_limit_reached", "POST", "/orgs", object{"name": "More", "slug": "more"})
	if r.str("detail") != sentence {
		c.in.t.Errorf("detail = %s, want %s", r.body, sentence)
	}
}

const fiveOfFive = "You created 5 organizations that still exist, and your limit is 5. Delete one, or ask the operator of this instance for more."

func TestAPersonCreatesAsManyOrganizationsAsTheLimit(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	nora := in.tenant("nora")
	olive := in.register("olive", nil)
	olive.want(200, "POST", "/auth/invitations/accept", object{"token": nora.invite("olive@example.test", "owner")})
	var made []string
	for n := range 5 {
		made = append(made, olive.founds(fmt.Sprintf("olive-%d", n)))
	}
	olive.cannotCreate(5, 5, fiveOfFive)
	_, token := nora.key(authz.Set{authz.OrgRead}, nil)
	if me := in.keyClient(token).want(200, "GET", "/me", nil); me.value("organization_limit") != nil {
		t.Errorf("a key is told about a limit: %s", me.body)
	}
	account := admin.want(200, "GET", "/admin/accounts?email=olive@example.test", nil)
	if account.value("data.0.organizations_created") != 5.0 || account.value("data.0.organization_limit") != 5.0 || account.value("data.0.organization_limit_override") != nil {
		t.Errorf("account = %s", account.body)
	}

	olive.want(204, "DELETE", "/orgs/"+made[0], nil)
	olive.founds("olive-again")
	olive.cannotCreate(5, 5, fiveOfFive)

	handed := tenant{client: olive, org: made[1]}
	pia := handed.join("pia", "owner")
	olive.cannotCreate(5, 5, fiveOfFive)
	pia.want(200, "PATCH", handed.within("/members/"+olive.userID), object{"role_id": handed.role("admin")})
	olive.cannotCreate(5, 5, fiveOfFive)
	pia.want(204, "DELETE", handed.within("/members/"+olive.userID), nil)
	olive.cannotCreate(5, 5, fiveOfFive)
	for n := range 5 {
		pia.founds(fmt.Sprintf("pia-%d", n))
	}
	pia.cannotCreate(5, 5, fiveOfFive)
	if n := in.count(`SELECT count(*) FROM organizations WHERE slug = 'more'`); n != 0 {
		t.Error("a refused organization exists")
	}
}

func TestOnlyTheOperatorChangesTheOrganizationLimitOfAPerson(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	in.boot("PARCEL_ORGANIZATIONS_PER_ACCOUNT=1")
	olive, nora := in.register("olive", nil), in.register("nora", nil)
	target := "/admin/accounts/" + olive.userID + "/organization-limit"
	olive.founds("olive-1")
	olive.cannotCreate(1, 1, "You created 1 organization that still exists, and your limit is 1. Delete one, or ask the operator of this instance for more.")

	olive.refused(403, "instance_admin_required", "PUT", target, object{"organization_limit": 100})
	for _, body := range []object{{}, {"organization_limit": -1}, {"organization_limit": 10_001}} {
		admin.refused(422, "validation_failed", "PUT", target, body)
	}
	for _, unknown := range []string{"olive", "00000000-0000-4000-8000-000000000000"} {
		admin.refused(404, "not_found", "PUT", "/admin/accounts/"+unknown+"/organization-limit", object{"organization_limit": 3})
	}
	if n := in.logged(nil, "account.organization_limit_update"); n != 0 {
		t.Errorf("refused changes left %d events", n)
	}

	set := func(limit any, effective float64) {
		t.Helper()
		r := admin.want(200, "PUT", target, object{"organization_limit": limit})
		if r.value("organization_limit") != effective || r.value("organization_limit_default") != 1.0 || r.str("id") != olive.userID {
			t.Errorf("account = %s", r.body)
		}
	}
	set(3, 3)
	olive.founds("olive-2")
	olive.founds("olive-3")
	olive.cannotCreate(3, 3, "You created 3 organizations that still exist, and your limit is 3. Delete one, or ask the operator of this instance for more.")
	set(2, 2)
	olive.cannotCreate(3, 2, "You created 3 organizations that still exist, and your limit is 2. Delete 2, or ask the operator of this instance for more.")
	set(nil, 1)
	olive.cannotCreate(3, 1, "You created 3 organizations that still exist, and your limit is 1. Delete 3, or ask the operator of this instance for more.")
	set(0, 0)
	olive.cannotCreate(3, 0, "You created 3 organizations that still exist, and your limit is 0. Ask the operator of this instance for more.")
	nora.founds("nora-1")
	admin.want(200, "PUT", "/admin/accounts/"+nora.userID+"/organization-limit", object{"organization_limit": 0})
	nora.cannotCreate(1, 0, "You created 1 organization that still exists, and your limit is 0. Ask the operator of this instance for more.")
	if n := len(olive.want(200, "GET", "/orgs", nil).items("data", "id")); n != 4 {
		t.Errorf("olive has %d organizations", n)
	}
	if got := in.text(`SELECT string_agg(concat_ws(' ', coalesce(metadata->>'from', 'default'), coalesce(metadata->>'to', 'default')), ', ' ORDER BY created_at)
		FROM audit_events WHERE organization_id IS NULL AND action = 'account.organization_limit_update' AND actor_id = $1 AND resource_id = $2`, admin.userID, olive.userID); got != "default 3, 3 2, 2 default, default 0" {
		t.Errorf("events = %s", got)
	}
}

func TestAHelperAccountDoesNotFreeAPlace(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	in.boot("PARCEL_ORGANIZATIONS_PER_ACCOUNT=2")
	alice, bob := in.register("alice", nil), in.register("bob", nil)
	for n := range 2 {
		made := tenant{client: alice, org: alice.founds(fmt.Sprintf("alice-%d", n))}
		bob.want(200, "POST", "/auth/invitations/accept", object{"token": made.invite("bob@example.test", "owner")})
		bob.want(200, "PATCH", made.within("/members/"+alice.userID), object{"role_id": made.role("admin")})
	}
	alice.cannotCreate(2, 2, "You created 2 organizations that still exist, and your limit is 2. Delete one, or ask the operator of this instance for more.")
	if me := bob.want(200, "GET", "/me", nil); me.value("organization_limit.created") != 0.0 {
		t.Errorf("an organization that somebody else created counts: %s", me.body)
	}
	bob.want(204, "DELETE", "/orgs/alice-0", nil)
	alice.founds("alice-again")
}

func TestSimultaneousOrganizationsDoNotPassTheLimit(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	in.boot("PARCEL_ORGANIZATIONS_PER_ACCOUNT=2")
	olive := in.register("olive", nil)
	accepted, refused := in.race(12, func(n int) response {
		return olive.send("POST", "/orgs", object{"name": "Team", "slug": fmt.Sprintf("team-%d", n)})
	})
	if len(accepted) != 2 || refused["organization_limit_reached"] != 10 {
		t.Errorf("%d created, refused %v", len(accepted), refused)
	}
}
