package httpapi_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func TestProjectAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	vera := owner.join("vera", "viewer")
	team, account := owner.team("Design"), owner.serviceAccount("ci", owner.role("viewer"))
	list := owner.within("/projects/app/access")
	viewer, developer := owner.role("viewer"), owner.role("developer")
	body := func(holder, id, role string) object {
		return object{"holder": object{"type": holder, "id": id}, "role_id": role}
	}
	for field, wrong := range map[string]object{
		"holder.type": body("robot", vera.userID, viewer),
		"holder.id":   body("member", team, viewer),
		"role_id":     body("team", team, stranger.customRole("Theirs", authz.ProjectRead)),
	} {
		owner.refused(422, "validation_failed", "POST", list, wrong).refuses(field)
	}
	owner.refused(422, "validation_failed", "POST", list, body("member", stranger.userID, viewer)).refuses("holder.id")
	owner.refused(422, "validation_failed", "POST", list, body("team", stranger.team("Theirs"), viewer)).refuses("holder.id")
	owner.refused(422, "validation_failed", "POST", list, body("service_account", stranger.serviceAccount("theirs", viewer), viewer)).refuses("holder.id")
	owner.refused(422, "validation_failed", "POST", list, body("team", team, owner.role("owner"))).refuses("role_id")
	owner.refused(422, "validation_failed", "POST", list, body("team", team, owner.customRole("Auditor", authz.AuditRead))).refuses("role_id")

	entry := owner.give("team", team, viewer)
	owner.give("member", vera.userID, developer)
	owner.give("service_account", account, viewer)
	owner.refused(409, "access_exists", "POST", list, body("team", team, developer))
	owner.refused(422, "validation_failed", "PATCH", list+"/"+entry, object{"role_id": owner.role("owner")})
	owner.refused(422, "validation_failed", "PATCH", list+"/"+entry, object{"role_id": "viewer"})
	if r := owner.want(200, "PATCH", list+"/"+entry, object{"role_id": developer}); r.str("role.key") != "developer" || r.str("holder.name") != "Design" {
		t.Errorf("changed = %s", r.body)
	}
	seen := vera.want(200, "GET", list, nil)
	if got := seen.items("data", "holder.type"); !slices.Equal(got, []string{"team", "member", "service_account"}) || !slices.Equal(seen.items("data", "role.key"), []string{"developer", "developer", "viewer"}) {
		t.Errorf("access = %s", seen.body)
	}
	for _, of := range []string{"/teams/" + team, "/service-accounts/" + account} {
		if got := owner.want(200, "GET", owner.within(of+"/projects"), nil).items("data", "project.slug"); !slices.Equal(got, []string{"app"}) {
			t.Errorf("projects of %s = %v", of, got)
		}
	}
	other := owner.secondProject()
	owner.refused(404, "not_found", "PATCH", other.within("/projects/other/access/"+entry), object{"role_id": viewer})
	owner.refused(404, "not_found", "DELETE", other.within("/projects/other/access/"+entry), nil)
	owner.want(204, "DELETE", list+"/"+entry, nil)
	owner.refused(404, "not_found", "DELETE", list+"/"+entry, nil)
	var update struct {
		From, To string
		Holder   struct{ Type, ID, Name string }
	}
	in.event("project_access.update", entry, &update)
	if update.From != "viewer" || update.To != "developer" || update.Holder.Type != "team" || update.Holder.ID != team || update.Holder.Name != "Design" {
		t.Errorf("event = %+v", update)
	}
	if got := owner.want(200, "GET", owner.within("/audit-events?resource_type=project_access&project_id="+owner.project), nil).items("data", "action"); len(got) != 5 {
		t.Errorf("events of the project = %v", got)
	}
	owner.want(201, "POST", owner.within("/projects/other/access"), object{"holder": object{"type": "team", "id": team}, "role_id": viewer})
	owner.want(204, "DELETE", other.at(""), nil)
	owner.want(204, "DELETE", owner.within("/projects/other"), nil)
	if n := in.count(`SELECT count(*) FROM project_access WHERE project_id = $1`, other.project); n != 0 {
		t.Errorf("%d entries outlive their project", n)
	}
}

func TestProjectAccessStaysInTheProject(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	vera := owner.newcomer("vera", authz.APIKeyCreate)
	entry := owner.give("member", vera.userID, owner.role("admin"))
	for path, body := range map[string]any{
		"/projects": object{"name": "Mine", "slug": "mine"}, "/roles": object{"name": "Mine", "permissions": []string{"org:read"}}, "/teams": object{"name": "Mine"},
		"/service-accounts": object{"name": "Mine", "role_id": owner.role("viewer")}, "/invitations": object{"email": "x@example.test", "role_id": owner.role("viewer")},
	} {
		vera.refused(403, "permission_denied", "POST", owner.within(path), body)
	}
	for _, path := range []string{"/audit-events", "/members", "/teams", "/service-accounts", "/api-keys", "/invitations", "/projects/other", "/projects/other/access"} {
		vera.refused(403, "permission_denied", "GET", owner.within(path), nil)
	}
	vera.refused(403, "permission_denied", "PATCH", owner.within(""), object{"name": "Mine"})
	vera.want(200, "GET", "/me", nil).allows("organizations.0.permissions", "api_key:create", "org:read")
	granted := vera.want(200, "GET", owner.within("/projects/app"), nil).items("permissions", "")
	for _, p := range granted {
		area := strings.FieldsFunc(p, func(r rune) bool { return r == ':' || r == '.' })[0]
		if p == "project:create" || !slices.Contains([]string{"project", "bucket", "object", "shares"}, area) && p != "org:read" && p != "api_key:create" {
			t.Errorf("project access gives %s", p)
		}
	}
	if !slices.Contains(granted, "project:grant") {
		t.Errorf("permissions in the project = %v", granted)
	}
	owner.put("a.txt", "a")

	keys := owner.within("/api-keys")
	key := func(limit object) object {
		body := object{"name": "mine", "scopes": []string{"object:read", "project:read"}, "expires_at": nil}
		for name, value := range limit {
			body[name] = value
		}
		return body
	}
	vera.refused(422, "validation_failed", "POST", keys, key(nil)).refuses("scopes", "scopes")
	vera.refused(422, "validation_failed", "POST", keys, key(object{"project_id": other.project})).refuses("scopes", "scopes")
	vera.refused(422, "validation_failed", "POST", keys, object{"name": "mine", "scopes": []string{"object:read"}, "bucket_id": other.bucket, "expires_at": nil}).refuses("scopes")
	inProject := in.keyClient(vera.want(201, "POST", keys, key(object{"project_id": owner.project})).str("token"))
	inBucket := in.keyClient(vera.want(201, "POST", keys, object{"name": "mine", "scopes": []string{"object:read"}, "bucket_id": owner.bucket, "expires_at": nil}).str("token"))
	for _, client := range []*client{inProject, inBucket} {
		client.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
		client.refused(404, "not_found", "GET", other.at("/objects"), nil)
	}
	in.exec(`UPDATE project_access SET role_id = $1`, in.tenant("mallory").customRole("Theirs", authz.ProjectRead, authz.ObjectRead))
	vera.refused(403, "permission_denied", "GET", owner.at("/objects/content?key=a.txt"), nil)
	in.exec(`UPDATE project_access SET role_id = $1`, owner.role("admin"))
	vera.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(204, "DELETE", owner.within("/projects/app/access/"+entry), nil)
	for _, client := range []*client{inProject, inBucket, vera.client} {
		client.refused(403, "permission_denied", "GET", owner.at("/objects/content?key=a.txt"), nil)
	}
}

func TestSomeoneWhoLeadsOneProject(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	viewer, developer := owner.role("viewer"), owner.role("developer")
	lena, vera := owner.newcomer("lena"), owner.join("vera", "viewer")
	lead := owner.customRole("Lead", authz.ProjectGrant, authz.ProjectRead, authz.BucketRead, authz.ObjectRead, authz.AuditRead)
	entry := owner.give("member", lena.userID, lead)
	list := owner.within("/projects/app/access")
	body := func(holder, id, role string) object {
		return object{"holder": object{"type": holder, "id": id}, "role_id": role}
	}
	given := lena.want(201, "POST", list, body("member", vera.userID, viewer)).str("id")
	lena.want(200, "PATCH", list+"/"+given, object{"role_id": lead})
	lena.want(200, "PATCH", list+"/"+given, object{"role_id": viewer})
	const denied = "role_exceeds_your_own"
	lena.refused(403, denied, "PATCH", list+"/"+given, object{"role_id": developer})
	lena.refused(403, denied, "POST", list, body("team", owner.team("Design"), developer))
	lena.refused(403, "permission_denied", "POST", other.within("/projects/other/access"), body("member", vera.userID, viewer))
	lena.refused(403, "own_access", "PATCH", list+"/"+entry, object{"role_id": viewer})

	stronger := owner.give("team", owner.team("Builders"), developer)
	lena.refused(403, denied, "PATCH", list+"/"+stronger, object{"role_id": viewer})
	lena.refused(403, denied, "DELETE", list+"/"+stronger, nil)
	lena.want(204, "DELETE", list+"/"+given, nil)

	admin := owner.colleague("ada", "admin")
	for _, id := range []string{admin.userID, strings.ToUpper(admin.userID)} {
		admin.refused(403, "own_access", "POST", list, body("member", id, viewer))
	}
	if n := in.count(`SELECT count(*) FROM project_access WHERE user_id = $1`, admin.userID); n != 0 {
		t.Error("an administrator gave themselves access")
	}
	lena.want(204, "DELETE", list+"/"+entry, nil)
	lena.refused(403, "permission_denied", "GET", list, nil)
}

func TestTheListOfProjectsShowsWhatTheCallerCanRead(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	for _, slug := range []string{"b1", "b2", "b3", "b4"} {
		owner.want(201, "POST", owner.within("/projects"), object{"name": slug, "slug": slug})
	}
	vera := owner.newcomer("vera", authz.APIKeyCreate)
	access := func(slug string) string { return owner.within("/projects/" + slug + "/access") }
	for _, slug := range []string{"b1", "b3", "b4"} {
		owner.want(201, "POST", access(slug), object{"holder": object{"type": "member", "id": vera.userID}, "role_id": owner.role("viewer")})
	}
	owner.want(201, "POST", access("b2"), object{"holder": object{"type": "member", "id": vera.userID}, "role_id": owner.customRole("Blind", authz.ObjectWrite)})
	first := vera.want(200, "GET", owner.within("/projects?limit=2"), nil)
	rest := vera.want(200, "GET", owner.within("/projects?limit=2&cursor="+first.str("next_cursor")), nil)
	if got := append(first.items("data", "slug"), rest.items("data", "slug")...); !slices.Equal(got, []string{"b4", "b3", "b1"}) || rest.value("next_cursor") != nil {
		t.Errorf("projects = %v", got)
	}
	first.allows("data.0.permissions", "api_key:create", "bucket:read", "object:read", "org:read", "project:read")
	if got := owner.want(200, "GET", owner.within("/projects"), nil).items("data", "slug"); len(got) != 5 {
		t.Errorf("the owner sees %v", got)
	}

	b1 := vera.want(200, "GET", owner.within("/projects/b1"), nil).str("id")
	vera.refused(422, "validation_failed", "POST", owner.within("/api-keys"), object{"name": "all", "scopes": []string{"project:read"}, "expires_at": nil})
	_, token := vera.key(authz.Set{authz.ProjectRead}, b1)
	in.keyClient(token).refused(404, "not_found", "GET", owner.within("/projects"), nil)
	in.exec(`UPDATE api_keys SET project_id = NULL`)
	if got := in.keyClient(token).want(200, "GET", owner.within("/projects"), nil); !slices.Equal(got.items("data", "slug"), []string{"b4", "b3", "b1"}) ||
		!slices.Equal(got.items("data.0.permissions", ""), []string{"project:read"}) {
		t.Errorf("a key sees %s", got.body)
	}
	in.exec(`UPDATE api_keys SET scopes = '{org:read}'`)
	in.keyClient(token).refused(403, "permission_denied", "GET", owner.within("/projects"), nil)
}
