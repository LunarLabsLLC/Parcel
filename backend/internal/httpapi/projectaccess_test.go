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
	for _, path := range []string{"/audit-events", "/members", "/teams", "/service-accounts", "/api-keys", "/invitations"} {
		vera.refused(403, "permission_denied", "GET", owner.within(path), nil)
	}
	for _, path := range []string{"/projects/other", "/projects/other/access"} {
		vera.refused(404, "not_found", "GET", owner.within(path), nil)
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
	vera.refused(422, "validation_failed", "POST", keys, key(object{"project_id": other.project})).refuses("project_id")
	vera.refused(422, "validation_failed", "POST", keys, object{"name": "mine", "scopes": []string{"object:read"}, "bucket_id": other.bucket, "expires_at": nil}).refuses("bucket_id")
	inProject := in.keyClient(vera.want(201, "POST", keys, key(object{"project_id": owner.project})).str("token"))
	inBucket := in.keyClient(vera.want(201, "POST", keys, object{"name": "mine", "scopes": []string{"object:read"}, "bucket_id": owner.bucket, "expires_at": nil}).str("token"))
	for _, client := range []*client{inProject, inBucket} {
		client.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
		client.refused(404, "not_found", "GET", other.at("/objects"), nil)
	}
	in.exec(`UPDATE project_access SET role_id = $1`, in.tenant("mallory").customRole("Theirs", authz.ProjectRead, authz.ObjectRead))
	vera.refused(404, "not_found", "GET", owner.at("/objects/content?key=a.txt"), nil)
	in.exec(`UPDATE project_access SET role_id = $1`, owner.role("admin"))
	vera.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	owner.want(204, "DELETE", owner.within("/projects/app/access/"+entry), nil)
	for _, client := range []*client{inProject, inBucket, vera.client} {
		client.refused(404, "not_found", "GET", owner.at("/objects/content?key=a.txt"), nil)
	}
}

func TestAProjectMemberSeesOnlyTheirProjects(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	hidden := owner.secondProject()
	hidden.put("secret.txt", "hidden")
	pia, dave := owner.join("pia", "project-member"), owner.colleague("dave", "developer")
	_, token := dave.key(authz.Set{authz.ProjectRead, authz.ObjectRead}, nil)
	key, storage := in.keyClient(token), dave.s3(authz.S3Scopes, nil, nil)
	owner.want(200, "PATCH", owner.within("/members/"+dave.userID), object{"role_id": owner.role("project-member")})
	nowhere := owner
	nowhere.project, nowhere.bucket = owner.userID, owner.userID
	sees := func(who *client, slugs ...string) {
		t.Helper()
		if got := who.want(200, "GET", owner.within("/projects"), nil).items("data", "slug"); !slices.Equal(got, slugs) {
			t.Errorf("projects = %v, want %v", got, slugs)
		}
	}
	closed := func(tn tenant) {
		t.Helper()
		for _, r := range tenantRoutes(in) {
			if !strings.Contains(r.Path, "{project}") {
				continue
			}
			unknown := pia.refused(404, "not_found", r.Method, nowhere.fill(r.Path), attack(owner, r))
			answer := pia.refused(404, "not_found", r.Method, tn.fill(r.Path), attack(owner, r))
			if answer.str("detail") != unknown.str("detail") {
				t.Errorf("%s %s says %q about a hidden project and %q about none", r.Method, r.Path, answer.str("detail"), unknown.str("detail"))
			}
		}
		key.refused(404, "not_found", "GET", tn.at("/objects/content?key=secret.txt"), nil)
	}
	sees(pia)
	sees(key)
	closed(owner)
	closed(hidden)
	storage.refusedS3(404, "NoSuchBucket", signing{}, "GET", "/files/secret.txt", "")
	storage.refusedS3(403, "AccessDenied", signing{}, "GET", "/", "")

	owner.give("member", pia.userID, owner.role("viewer"))
	owner.give("team", owner.team("Guests", dave.userID), owner.role("viewer"))
	sees(pia, "app")
	sees(key, "app")
	pia.want(200, "GET", owner.at("/objects/content?key=secret.txt"), nil)
	key.want(200, "GET", owner.at("/objects/content?key=secret.txt"), nil)
	pia.refused(403, "permission_denied", "PUT", owner.at("/objects/content?key=b.txt"), "b")
	storage.okS3("GET", "/files/secret.txt", "")
	storage.refusedS3(404, "NoSuchBucket", signing{}, "GET", "/other-files/secret.txt", "")
	closed(hidden)
	for _, r := range tenantRoutes(in) {
		if r.Method != "GET" {
			continue
		}
		if answer := pia.send("GET", owner.fill(r.Path), nil); strings.Contains(string(answer.body), hidden.project) || strings.Contains(string(answer.body), hidden.bucket) {
			t.Errorf("GET %s shows a hidden project: %s", r.Path, answer.body)
		}
	}
	pia.want(200, "GET", "/me", nil).allows("organizations.0.permissions", "org:read")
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
	lena.refused(404, "not_found", "POST", other.within("/projects/other/access"), body("member", vera.userID, viewer))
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
	lena.refused(404, "not_found", "GET", list, nil)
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

func TestWhatAMemberCanReach(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	other := owner.secondProject()
	vera := owner.colleague("vera", "project-member")
	viewer, developer := owner.role("viewer"), owner.role("developer")
	design, both, idle := owner.team("Design", vera.userID), owner.team("Both", vera.userID, owner.userID), owner.team("Idle")
	direct := owner.give("member", vera.userID, developer)
	viaDesign := owner.give("team", design, viewer)
	viaBoth := other.want(201, "POST", other.within("/projects/other/access"), object{"holder": object{"type": "team", "id": both}, "role_id": viewer}).str("id")
	owner.give("team", idle, viewer)
	owner.give("service_account", owner.serviceAccount("ci", viewer), viewer)
	path := owner.within("/members/" + vera.userID + "/access")

	all := owner.want(200, "GET", path, nil)
	if all.str("role.key") != "project-member" || !slices.Equal(all.items("data", "id"), []string{direct, viaDesign, viaBoth}) ||
		!slices.Equal(all.items("data", "project.slug"), []string{"app", "app", "other"}) || !slices.Equal(all.items("data", "role.key"), []string{"developer", "viewer", "viewer"}) ||
		all.value("data.0.team") != nil || all.str("data.1.team.id") != design || all.str("data.2.team.name") != "Both" {
		t.Errorf("access = %s", all.body)
	}
	var pages []string
	for next := any(""); next != nil; {
		page := owner.want(200, "GET", path+"?limit=1&cursor="+next.(string), nil)
		pages, next = append(pages, page.items("data", "id")...), page.value("next_cursor")
		if page.str("role.key") != "project-member" {
			t.Errorf("page = %s", page.body)
		}
	}
	if !slices.Equal(pages, []string{direct, viaDesign, viaBoth}) {
		t.Errorf("pages = %v", pages)
	}
	if own := owner.want(200, "GET", owner.within("/members/"+owner.userID+"/access"), nil); own.str("role.key") != "owner" || !slices.Equal(own.items("data", "id"), []string{viaBoth}) {
		t.Errorf("access of the owner = %s", own.body)
	}

	vera.refused(403, "permission_denied", "GET", path, nil)
	reader := owner.newcomer("rita", authz.MemberRead)
	if got := reader.want(200, "GET", path, nil); len(got.items("data", "id")) != 0 || got.str("role.key") != "project-member" {
		t.Errorf("someone without projects reads %s", got.body)
	}
	owner.want(204, "PUT", owner.within("/teams/"+both+"/members/"+reader.userID), nil)
	if got := reader.want(200, "GET", path, nil).items("data", "id"); !slices.Equal(got, []string{viaBoth}) {
		t.Errorf("someone with one project reads %v", got)
	}
	owner.refused(404, "not_found", "GET", owner.within("/members/"+stranger.userID+"/access"), nil)
	owner.refused(404, "not_found", "GET", owner.within("/members/vera/access"), nil)
	stranger.refused(404, "not_found", "GET", stranger.within("/members/"+vera.userID+"/access"), nil)
	stranger.refused(404, "not_found", "GET", path, nil)

	theirs := stranger.team("Theirs")
	stranger.give("team", theirs, stranger.role("viewer"))
	stranger.rejoins(vera, "project-member")
	stranger.want(204, "PUT", stranger.within("/teams/"+theirs+"/members/"+vera.userID), nil)
	stranger.give("member", vera.userID, stranger.role("viewer"))
	if got := owner.want(200, "GET", path, nil).items("data", "id"); len(got) != 3 {
		t.Errorf("access in another organization is in the list: %v", got)
	}
	owner.want(204, "DELETE", owner.within("/teams/"+design), nil)
	if got := owner.want(200, "GET", path, nil).items("data", "id"); !slices.Equal(got, []string{direct, viaBoth}) {
		t.Errorf("access without the team = %v", got)
	}
}
