package httpapi_test

import (
	"slices"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) team(name string, members ...string) string {
	tn.in.t.Helper()
	id := tn.want(201, "POST", tn.within("/teams"), object{"name": name}).str("id")
	for _, userID := range members {
		tn.want(204, "PUT", tn.within("/teams/"+id+"/members/"+userID), nil)
	}
	return id
}

func (tn tenant) give(holder, id, role string) string {
	tn.in.t.Helper()
	return tn.want(201, "POST", tn.within("/projects/"+tn.project+"/access"), object{"holder": object{"type": holder, "id": id}, "role_id": role}).str("id")
}

func (tn tenant) secondProject() tenant {
	tn.in.t.Helper()
	tn.project = tn.want(201, "POST", tn.within("/projects"), object{"name": "Other", "slug": "other"}).str("id")
	tn.bucket = tn.want(201, "POST", tn.within("/projects/other/buckets"), object{"name": "other-files", "visibility": "private"}).str("id")
	return tn
}

func (r response) allows(path string, sorted ...string) {
	r.t.Helper()
	got := r.items(path, "")
	slices.Sort(got)
	if !slices.Equal(got, sorted) {
		r.t.Errorf("%s = %v, want %v", path, got, sorted)
	}
}

func (tn tenant) newcomer(name string, permissions ...authz.Permission) tenant {
	tn.in.t.Helper()
	role := tn.customRole("Role of "+name, permissions...)
	newcomer := tn.colleague(name, "viewer")
	tn.want(200, "PATCH", tn.within("/members/"+newcomer.userID), object{"role_id": role})
	return newcomer
}

func TestTeams(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	vera, dave := owner.join("vera", "viewer"), owner.join("dave", "developer")
	teams := owner.within("/teams")
	made := owner.want(201, "POST", teams, object{"name": "Design", "description": "Pixels"})
	team := teams + "/" + made.str("id")
	owner.refused(409, "name_taken", "POST", teams, object{"name": "DESIGN"})
	owner.refused(422, "validation_failed", "POST", teams, object{"name": ""})
	owner.refused(422, "validation_failed", "PATCH", team, object{})
	if r := owner.want(200, "PATCH", team, object{"name": "Product design"}); r.str("name") != "Product design" || r.str("description") != "Pixels" {
		t.Errorf("changed = %s", r.body)
	}
	owner.team("Zoo")
	owner.refused(409, "name_taken", "PATCH", team, object{"name": "zoo"})
	stranger.team("Design")

	for range 2 {
		owner.want(204, "PUT", team+"/members/"+vera.userID, nil)
	}
	owner.want(204, "PUT", team+"/members/"+dave.userID, nil)
	owner.refused(404, "not_found", "PUT", team+"/members/"+stranger.userID, nil)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'team.member_add'`); n != 2 {
		t.Errorf("%d events for two new members", n)
	}
	if got := vera.want(200, "GET", team+"/members", nil).items("data", "email"); !slices.Equal(got, []string{vera.email, dave.email}) {
		t.Errorf("members = %v", got)
	}
	if r := vera.want(200, "GET", team, nil); r.value("member_count") != 2.0 || r.value("project_count") != 0.0 {
		t.Errorf("team = %s", r.body)
	}
	owner.want(204, "DELETE", team+"/members/"+vera.userID, nil)
	owner.refused(404, "not_found", "DELETE", team+"/members/"+vera.userID, nil)
	dave.want(204, "DELETE", owner.within("/members/"+dave.userID), nil)
	if got := owner.want(200, "GET", team+"/members", nil).items("data", "email"); len(got) != 0 {
		t.Errorf("members = %v after they left the organization", got)
	}
	owner.want(204, "DELETE", team, nil)
	owner.refused(404, "not_found", "GET", team, nil)
}

func TestTeamsGiveAccessToTheirProjects(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	owner.put("a.txt", "first")
	other.put("a.txt", "second")
	vera := owner.newcomer("vera")
	projects := func() []string {
		t.Helper()
		return vera.want(200, "GET", owner.within("/projects"), nil).items("data", "slug")
	}
	if got := projects(); len(got) != 0 {
		t.Errorf("projects = %v before the team has one", got)
	}
	vera.refused(404, "not_found", "GET", owner.at("/objects"), nil)

	team := owner.team("Design", vera.userID)
	access := owner.within("/projects/app/access/" + owner.give("team", team, owner.role("viewer")))
	if got := projects(); !slices.Equal(got, []string{"app"}) {
		t.Errorf("projects = %v", got)
	}
	vera.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	vera.refused(403, "permission_denied", "PUT", owner.at("/objects/content?key=b.txt"), "b")
	vera.refused(404, "not_found", "GET", other.at("/objects/content?key=a.txt"), nil)
	vera.want(200, "GET", owner.within("/projects/app"), nil).allows("permissions", "bucket:read", "object:read", "org:read", "project:read")
	owner.give("member", vera.userID, owner.customRole("Uploader", authz.ObjectWrite))
	vera.want(201, "PUT", owner.at("/objects/content?key=b.txt"), "b")

	owner.want(200, "PATCH", access, object{"role_id": owner.customRole("Blind", authz.BucketRead)})
	vera.refused(403, "permission_denied", "GET", owner.at("/objects/content?key=a.txt"), nil)
	if got := projects(); len(got) != 0 {
		t.Errorf("projects = %v without the permission to read one", got)
	}
	owner.want(200, "PATCH", access, object{"role_id": owner.role("viewer")})
	owner.want(204, "DELETE", owner.within("/teams/"+team+"/members/"+vera.userID), nil)
	vera.refused(403, "permission_denied", "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(204, "PUT", owner.within("/teams/"+team+"/members/"+vera.userID), nil)
	vera.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(204, "DELETE", access, nil)
	vera.refused(403, "permission_denied", "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.give("team", team, owner.role("viewer"))
	owner.want(204, "DELETE", owner.within("/teams/"+team), nil)
	vera.refused(403, "permission_denied", "GET", owner.at("/objects/content?key=a.txt"), nil)

	vera.want(204, "DELETE", owner.within("/members/"+vera.userID), nil)
	if n := in.count(`SELECT count(*) FROM project_access`); n != 0 {
		t.Errorf("%d entries stay after the member left", n)
	}
}

func TestATeamIsNoWayToMoreAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	team, idle := owner.team("Design"), owner.team("Idle")
	owner.give("team", team, owner.role("viewer"))
	tess := owner.newcomer("tess", authz.TeamManage, authz.MemberRead, authz.MemberManage)
	member := owner.join("vera", "viewer")
	inTeam := owner.newcomer("ines")
	owner.want(204, "PUT", owner.within("/teams/"+team+"/members/"+inTeam.userID), nil)
	other := owner.secondProject()
	owner.want(201, "POST", other.within("/projects/other/access"), object{"holder": object{"type": "member", "id": tess.userID}, "role_id": owner.role("viewer")})
	const denied = "role_exceeds_your_own"
	for _, who := range []string{tess.userID, member.userID} {
		tess.refused(403, denied, "PUT", owner.within("/teams/"+team+"/members/"+who), nil)
	}
	tess.refused(403, denied, "DELETE", owner.within("/teams/"+team+"/members/"+inTeam.userID), nil)
	tess.refused(403, denied, "DELETE", owner.within("/teams/"+team), nil)
	tess.refused(403, denied, "DELETE", owner.within("/members/"+inTeam.userID), nil)
	tess.want(200, "PATCH", owner.within("/teams/"+team), object{"name": "Product design"})
	tess.want(204, "PUT", owner.within("/teams/"+idle+"/members/"+tess.userID), nil)

	reach := func(slugs ...string) {
		t.Helper()
		if got := tess.want(200, "GET", owner.within("/teams/"+team+"/projects"), nil).items("data", "project.slug"); !slices.Equal(got, slugs) {
			t.Errorf("projects of the team = %v, want %v", got, slugs)
		}
	}
	reach()
	entry := owner.give("member", tess.userID, owner.role("viewer"))
	reach("app")
	tess.want(204, "PUT", owner.within("/teams/"+team+"/members/"+tess.userID), nil)
	owner.want(200, "PATCH", owner.within("/projects/app/access/"+entry), object{"role_id": owner.customRole("Less", authz.ProjectRead)})
	tess.want(204, "DELETE", owner.within("/members/"+inTeam.userID), nil)
	tess.want(204, "DELETE", owner.within("/teams/"+team+"/members/"+tess.userID), nil)
	tess.refused(403, denied, "PUT", owner.within("/teams/"+team+"/members/"+tess.userID), nil)
	tess.refused(403, denied, "DELETE", owner.within("/teams/"+team), nil)
	tess.want(204, "DELETE", owner.within("/teams/"+idle), nil)
}
