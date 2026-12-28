package httpapi_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) led(name, lead string, members ...string) (team string) {
	tn.in.t.Helper()
	team = tn.within("/teams/" + tn.team(name, append(members, lead)...))
	tn.want(204, "PATCH", team+"/members/"+lead, object{"lead": true})
	return team
}

func TestTheLeadOfATeam(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	lea, milo := owner.colleague("lea", "project-member"), owner.join("milo", "project-member")
	vera, dave := owner.join("vera", "viewer"), owner.join("dave", "developer")
	team := owner.led("Design", lea.userID, milo.userID)
	unrelated := owner.led("Unrelated", dave.userID)
	owner.give("team", team[len(owner.within("/teams/")):], owner.role("viewer"))
	owner.want(201, "POST", other.within("/projects/other/access"), object{"holder": object{"type": "team", "id": unrelated[len(owner.within("/teams/")):]}, "role_id": owner.role("viewer")})

	for range 2 {
		owner.want(204, "PATCH", team+"/members/"+lea.userID, object{"lead": true})
	}
	if n := in.events("team.lead_add"); n != 2 {
		t.Errorf("%d events for two leads", n)
	}
	owner.refused(422, "validation_failed", "PATCH", team+"/members/"+lea.userID, object{"lead": nil})
	owner.refused(404, "not_found", "PATCH", team+"/members/"+vera.userID, object{"lead": true})

	list := lea.want(200, "GET", owner.within("/teams?limit=1"), nil)
	if got := list.items("data", "name"); !slices.Equal(got, []string{"Design"}) || list.value("next_cursor") != nil || list.value("data.0.you_lead") != true {
		t.Errorf("teams of a lead = %s", list.body)
	}
	if got := owner.want(200, "GET", owner.within("/teams"), nil); len(got.items("data", "name")) != 2 || got.value("data.0.you_lead") != false {
		t.Errorf("teams of the owner = %s", got.body)
	}
	if got := dave.want(200, "GET", owner.within("/teams"), nil).items("data", "name"); len(got) != 2 {
		t.Errorf("a lead who can read members reads %v", got)
	}
	if r := lea.want(200, "GET", team, nil); r.value("you_lead") != true || r.value("project_count") != 1.0 {
		t.Errorf("team = %s", r.body)
	}
	if r := lea.want(200, "PATCH", team, object{"name": "Product design", "description": "Pixels"}); r.str("name") != "Product design" || r.value("you_lead") != true {
		t.Errorf("changed = %s", r.body)
	}
	if got := lea.want(200, "GET", team+"/projects", nil).items("data", "project.slug"); !slices.Equal(got, []string{"app"}) {
		t.Errorf("projects = %v", got)
	}
	lea.want(204, "PUT", team+"/members/"+vera.userID, nil)
	members := lea.want(200, "GET", team+"/members", nil)
	for i, email := range members.items("data", "email") {
		if lead := members.value("data").([]any)[i].(map[string]any)["lead"]; lead != (email == lea.email) {
			t.Errorf("%s has lead %v", email, lead)
		}
	}
	lea.want(204, "DELETE", team+"/members/"+vera.userID, nil)

	const denied = "permission_denied"
	untouched := in.fingerprint(owner.org)
	refused := func(method, path string, body any) {
		t.Helper()
		lea.refused(403, denied, method, path, body)
	}
	for _, elsewhere := range []string{unrelated, owner.within("/teams/00000000-0000-4000-8000-000000000000"), owner.within("/teams/design")} {
		refused("GET", elsewhere, nil)
		refused("PATCH", elsewhere, object{"name": "Defaced"})
		refused("GET", elsewhere+"/members", nil)
		refused("GET", elsewhere+"/projects", nil)
		refused("PUT", elsewhere+"/members/"+lea.userID, nil)
		refused("PATCH", elsewhere+"/members/"+dave.userID, object{"lead": false})
		refused("DELETE", elsewhere+"/members/"+dave.userID, nil)
	}
	refused("POST", owner.within("/teams"), object{"name": "Mine"})
	refused("DELETE", team, nil)
	refused("PATCH", team+"/members/"+lea.userID, object{"lead": true})
	refused("PATCH", team+"/members/"+milo.userID, object{"lead": true})
	for _, path := range []string{"/members", "/roles", "/service-accounts", "/service-account-settings", "/key-notices", "/projects/app/access", "/audit-events", "/invitations"} {
		refused("GET", owner.within(path), nil)
	}
	refused("PATCH", owner.within("/members/"+lea.userID), object{"role_id": owner.role("admin")})
	refused("POST", owner.within("/roles"), object{"name": "Mine", "permissions": []string{"org:read"}})
	refused("PUT", owner.within("/two-step"), object{"required": false})
	refused("POST", owner.within("/projects/app/access"), object{"holder": object{"type": "team", "id": team[len(owner.within("/teams/")):]}, "role_id": owner.role("viewer")})
	lea.refused(404, "not_found", "POST", owner.within("/projects/other/access"), object{"holder": object{"type": "team", "id": team[len(owner.within("/teams/")):]}, "role_id": owner.role("viewer")})
	milo.refused(403, denied, "GET", team, nil)
	milo.refused(403, denied, "PUT", team+"/members/"+vera.userID, nil)
	milo.refused(403, denied, "DELETE", team+"/members/"+milo.userID, nil)
	milo.refused(403, denied, "PATCH", team+"/members/"+milo.userID, object{"lead": false})
	if after := in.fingerprint(owner.org); !maps.Equal(untouched, after) {
		t.Errorf("a refused request changed the organization:\nbefore %v\nafter  %v", untouched, after)
	}

	owner.want(204, "PATCH", team+"/members/"+milo.userID, object{"lead": true})
	refused("DELETE", team+"/members/"+milo.userID, nil)
	refused("PATCH", team+"/members/"+milo.userID, object{"lead": false})
	lea.want(204, "PATCH", team+"/members/"+lea.userID, object{"lead": false})
	refused("GET", owner.within("/teams"), nil)
	refused("GET", team, nil)
	refused("DELETE", team+"/members/"+milo.userID, nil)
	milo.want(204, "DELETE", team+"/members/"+lea.userID, nil)
	milo.want(204, "DELETE", team+"/members/"+milo.userID, nil)
	milo.refused(403, denied, "GET", team, nil)
	owner.want(204, "PUT", team+"/members/"+milo.userID, nil)
	milo.refused(403, denied, "GET", team, nil)

	owner.want(204, "PATCH", team+"/members/"+milo.userID, object{"lead": true})
	milo.want(204, "DELETE", owner.within("/members/"+milo.userID), nil)
	milo.refused(404, "not_found", "GET", team, nil)
	owner.rejoins(tenant{client: milo}, "project-member")
	owner.want(204, "PUT", team+"/members/"+milo.userID, nil)
	milo.refused(403, denied, "GET", team, nil)
	if added, removed := in.events("team.lead_add"), in.events("team.lead_remove"); added != 4 || removed != 1 {
		t.Errorf("%d events for new leads and %d for a former one", added, removed)
	}
}

func TestLeadingATeamIsNoWayToMoreAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	const denied = "permission_denied"
	lea, dave := owner.colleague("lea", "project-member"), owner.colleague("dave", "developer")
	team := owner.led("Design", lea.userID, dave.userID)
	holder := object{"type": "team", "id": team[len(owner.within("/teams/")):]}
	access := owner.within("/projects/app/access")
	entry := owner.give("team", holder["id"].(string), owner.role("viewer"))

	tess := owner.newcomer("tess", authz.TeamManage, authz.MemberRead)
	tess.refused(403, "role_exceeds_your_own", "PATCH", team+"/members/"+dave.userID, object{"lead": true})
	tess.refused(403, "role_exceeds_your_own", "PATCH", team+"/members/"+lea.userID, object{"lead": false})

	owner.want(204, "PATCH", team+"/members/"+dave.userID, object{"lead": true})
	_, token := dave.key([]string{"object:read"}, nil)
	key := in.keyClient(token)
	for method, body := range map[string]any{"GET": nil, "PATCH": object{"name": "Defaced"}} {
		key.refused(403, denied, method, team, body)
	}
	key.refused(403, denied, "GET", owner.within("/teams"), nil)
	key.refused(403, denied, "PUT", team+"/members/"+tess.userID, nil)
	key.refused(403, denied, "DELETE", team+"/members/"+dave.userID, nil)

	granter := owner.customRole("Granter", authz.ProjectRead, authz.ProjectGrant)
	owner.give("member", lea.userID, granter)
	lea.refused(403, "role_exceeds_your_own", "PATCH", access+"/"+entry, object{"role_id": owner.role("developer")})
	lea.want(200, "PATCH", access+"/"+entry, object{"role_id": granter})
	lea.refused(403, "role_exceeds_your_own", "PATCH", access+"/"+entry, object{"role_id": owner.role("viewer")})

	theirs := stranger.within("/teams/" + stranger.team("Theirs"))
	stranger.rejoins(lea, "project-member")
	for _, path := range []string{stranger.within("/teams"), theirs, stranger.within("/teams/" + holder["id"].(string))} {
		lea.refused(403, denied, "GET", path, nil)
	}
	lea.refused(403, denied, "PUT", stranger.within("/teams/"+holder["id"].(string)+"/members/"+lea.userID), nil)
	lea.refused(404, "not_found", "PUT", team+"/members/"+stranger.userID, nil)
	stranger.refused(404, "not_found", "PATCH", stranger.within("/teams/"+holder["id"].(string)+"/members/"+lea.userID), object{"lead": true})
	stranger.refused(404, "not_found", "PATCH", theirs+"/members/"+dave.userID, object{"lead": true})
	stranger.refused(404, "not_found", "PATCH", team+"/members/"+lea.userID, object{"lead": false})

	for change, until := range map[string]string{
		`UPDATE team_members SET lead = false WHERE user_id = $1`: `UPDATE team_members SET lead = true WHERE user_id = $1`,
		`DELETE FROM team_members WHERE user_id = $1`:             ``,
	} {
		untouched := in.fingerprint(owner.org)
		for _, r := range []struct {
			method, path string
			body         any
		}{
			{"PATCH", team, object{"name": "Late"}},
			{"PUT", team + "/members/" + tess.userID, nil},
			{"DELETE", team + "/members/" + lea.userID, nil},
			{"PATCH", team + "/members/" + lea.userID, object{"lead": false}},
		} {
			owner.want(204, "PUT", team+"/members/"+lea.userID, nil)
			in.exec(`UPDATE team_members SET lead = true WHERE user_id = $1`, lea.userID)
			answer := in.changesWhile(func() response { return lea.send(r.method, r.path, r.body) }, "organizations", owner.org, change, lea.userID)
			if answer.StatusCode != 403 || answer.str("code") != denied {
				t.Errorf("%s %s after the end of the lead = %d %s", r.method, r.path, answer.StatusCode, answer.body)
			}
		}
		if until != "" {
			in.exec(until, lea.userID)
		}
		after := in.fingerprint(owner.org)
		for _, table := range []string{"team_members", "audit_events"} {
			delete(untouched, table)
			delete(after, table)
		}
		if !maps.Equal(untouched, after) {
			t.Errorf("a former lead changed something")
		}
	}
	if n := in.count(`SELECT count(*) FROM team_members WHERE user_id = $1`, tess.userID); n != 0 {
		t.Error("a former lead added a member")
	}
}
