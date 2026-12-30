package httpapi_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) within(path string) string { return "/orgs/" + tn.org + path }

func (tn tenant) customRole(name string, permissions ...authz.Permission) string {
	tn.in.t.Helper()
	return tn.want(201, "POST", tn.within("/roles"), object{"name": name, "permissions": append(authz.Set{authz.OrgRead}, permissions...)}).str("id")
}

func (tn tenant) edit(role string, change object) object {
	tn.in.t.Helper()
	at := tn.in.text(`SELECT to_json(updated_at AT TIME ZONE 'UTC') #>> '{}' || 'Z' FROM roles WHERE id = $1`, role)
	return extended(change, object{"expected_updated_at": at})
}

func extended(body, more object) object {
	body = maps.Clone(body)
	maps.Copy(body, more)
	return body
}

func TestCustomRoles(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	roles := owner.within("/roles")
	made := owner.want(201, "POST", roles, object{"name": " Release manager ", "description": "Ships", "permissions": []string{"object:read", "org:read", "audit:read"}})
	id := made.str("id")
	if made.str("name") != "Release manager" || made.str("key") != "custom-"+id || made.value("built_in") != false || made.value("assigned") != 0.0 ||
		!slices.Equal(made.items("permissions", ""), []string{"org:read", "audit:read", "object:read"}) {
		t.Errorf("created = %s", made.body)
	}
	if got := owner.want(200, "GET", roles, nil).items("data", "name"); !slices.Equal(got, []string{"Owner", "Admin", "Developer", "Viewer", "Project Member", "Release manager"}) {
		t.Errorf("roles = %v", got)
	}

	for name, body := range map[string]object{
		"name of a built-in role":  {"name": "oWNER", "permissions": []string{"org:read"}},
		"no name":                  {"name": " ", "permissions": []string{"org:read"}},
		"long description":         {"name": "Long", "description": strings.Repeat("x", 501), "permissions": []string{"org:read"}},
		"unknown permission":       {"name": "Odd", "permissions": []string{"org:read", "everything"}},
		"deleting":                 {"name": "Odd", "permissions": []string{"org:read", "org:delete"}},
		"security of organization": {"name": "Odd", "permissions": []string{"org:read", "org.security.manage"}},
		"cannot open anything":     {"name": "Odd", "permissions": []string{"object:read"}},
		"no permissions":           {"name": "Odd", "permissions": []string{}},
	} {
		if r := owner.refused(422, "validation_failed", "POST", roles, body); r.StatusCode != 422 {
			t.Errorf("a role with %s", name)
		}
		if name != "no permissions" && name != "cannot open anything" {
			owner.refused(422, "validation_failed", "PATCH", roles+"/"+id, owner.edit(id, body))
		}
	}
	owner.refused(409, "name_taken", "POST", roles, object{"name": "release MANAGER", "permissions": []string{"org:read"}})
	owner.refused(422, "validation_failed", "PATCH", roles+"/"+id, owner.edit(id, object{}))
	stranger.want(201, "POST", stranger.within("/roles"), object{"name": "Release manager", "permissions": []string{"org:read"}})
	for _, key := range []string{"owner", "admin", "developer", "viewer", "project-member"} {
		owner.refused(409, "built_in_role", "PATCH", roles+"/"+owner.role(key), owner.edit(owner.role(key), object{"name": "Boss"}))
		owner.refused(409, "built_in_role", "DELETE", roles+"/"+owner.role(key), nil)
	}

	vera := owner.join("vera", "viewer")
	owner.want(200, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": id})
	vera.want(200, "GET", owner.within("/audit-events"), nil)
	if got := vera.want(200, "GET", owner.within("/projects"), nil).items("data", "slug"); len(got) != 0 {
		t.Errorf("projects = %v without any access", got)
	}
	changed := owner.want(200, "PATCH", roles+"/"+id, owner.edit(id, object{"name": "Reader", "permissions": []string{"org:read", "project:read"}}))
	if changed.str("name") != "Reader" || changed.str("description") != "Ships" || changed.value("assigned") != 1.0 {
		t.Errorf("changed = %s", changed.body)
	}
	vera.refused(403, "permission_denied", "GET", owner.within("/audit-events"), nil)
	vera.want(200, "GET", owner.within("/projects"), nil)
	if got := owner.want(200, "GET", owner.within("/members"), nil).items("data", "role.name"); !slices.Equal(got, []string{"Owner", "Reader"}) {
		t.Errorf("members have %v", got)
	}

	var update struct {
		Before, After struct {
			Name        string
			Permissions []string
		}
	}
	in.event("role.update", id, &update)
	if update.Before.Name != "Release manager" || update.After.Name != "Reader" || !slices.Equal(update.Before.Permissions, []string{"org:read", "audit:read", "object:read"}) ||
		!slices.Equal(update.After.Permissions, []string{"org:read", "project:read"}) {
		t.Errorf("event = %+v", update)
	}
	var given struct{ From, To string }
	in.event("member.update", vera.userID, &given)
	if given.From != "viewer" || given.To != "Release manager" {
		t.Errorf("the event names the roles %+v", given)
	}
}

func TestHoldersOfARoleCountOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	other := owner.secondProject()
	role := owner.customRole("Shipper", authz.ProjectRead)
	vera, dave := owner.newcomer("vera"), owner.join("dave", "viewer")
	crew, robot := owner.team("Crew", vera.userID, dave.userID), owner.serviceAccount("deploy", role)
	holders := func(role string) string {
		r := owner.want(200, "GET", owner.within("/roles"), nil)
		return fmt.Sprint(r.value(fmt.Sprintf("data.%d.holders", slices.Index(r.items("data", "id"), role))))
	}
	if got := holders(role); got != "map[members:0 service_accounts:1 teams:0]" {
		t.Errorf("holders of a role that a service account has in the organization = %s", got)
	}
	owner.want(200, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": role})
	for _, tn := range []tenant{owner, other} {
		tn.give("member", vera.userID, role)
		tn.give("team", crew, role)
		tn.give("service_account", robot, role)
	}
	if got := holders(role); got != "map[members:1 service_accounts:1 teams:1]" {
		t.Errorf("holders of a role that everyone has in several places = %s", got)
	}
	viewer := owner.role("viewer")
	before := holders(viewer)
	stranger.want(201, "POST", stranger.within("/service-accounts"), object{"name": "theirs", "role_id": viewer})
	stranger.join("vito", "viewer")
	stranger.give("team", stranger.team("Theirs"), viewer)
	if got := holders(viewer); got != before {
		t.Errorf("holders of Viewer = %s after another organization used it, was %s", got, before)
	}
}

func TestAStaleRoleIsNotSaved(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	id := owner.customRole("Reader", authz.ObjectRead)
	path := owner.within("/roles/" + id)
	first := owner.edit(id, object{"permissions": []string{"org:read"}})
	owner.refused(422, "validation_failed", "PATCH", path, object{"name": "Blind"})
	changed := owner.want(200, "PATCH", path, owner.edit(id, object{"permissions": []string{"org:read", "object:write"}}))
	stale := owner.refused(409, "role_changed", "PATCH", path, first)
	stale.allows("current_role.permissions", "object:write", "org:read")
	if stale.str("current_role.updated_at") != changed.str("updated_at") {
		t.Errorf("the answer has version %s, want %s", stale.str("current_role.updated_at"), changed.str("updated_at"))
	}
	if got := in.text(`SELECT array_to_string(permissions, ',') FROM roles WHERE id = $1`, id); got != "org:read,object:write" {
		t.Errorf("a stale change saved %s", got)
	}
	if in.events("role.update") != 1 {
		t.Error("a change that was not saved is in the audit log")
	}
	change := func(name string) func() response {
		body := owner.edit(id, object{"name": name})
		return func() response { return owner.send("PATCH", path, body) }
	}
	answers := owner.together(change("One"), change("Two"))
	if got := statuses(answers); got != "200 role_changed" {
		t.Errorf("two changes of the same version answered %s", got)
	}
}

func TestARoleInUseCannotBeDeleted(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	viewer := owner.role("viewer")
	vera := owner.join("vera", "viewer")
	member, account, access := owner.within("/members/"+vera.userID), owner.within("/service-accounts/"+owner.serviceAccount("ci", viewer)), owner.within("/projects/app/access/"+owner.give("member", vera.userID, viewer))
	for use, free := range map[string]func(role string) (release func()){
		"a member": func(role string) func() {
			owner.want(200, "PATCH", member, object{"role_id": role})
			return func() { owner.want(200, "PATCH", member, object{"role_id": viewer}) }
		},
		"a service account": func(role string) func() {
			owner.want(200, "PATCH", account, object{"role_id": role})
			return func() { owner.want(200, "PATCH", account, object{"role_id": viewer}) }
		},
		"project access": func(role string) func() {
			owner.want(200, "PATCH", access, object{"role_id": role})
			return func() { owner.want(200, "PATCH", access, object{"role_id": viewer}) }
		},
		"an invitation": func(role string) func() {
			owner.want(201, "POST", owner.within("/invitations"), object{"email": "guest@example.test", "role_id": role})
			return func() { in.exec(`UPDATE invitations SET expires_at = now() - interval '1 second'`) }
		},
	} {
		role := owner.customRole("Role of "+use, authz.ProjectRead)
		release := free(role)
		if r := owner.refused(409, "role_in_use", "DELETE", owner.within("/roles/"+role), nil); r.StatusCode != 409 {
			t.Errorf("a role that %s has was deleted", use)
		}
		release()
		owner.want(204, "DELETE", owner.within("/roles/"+role), nil)
		owner.refused(404, "not_found", "DELETE", owner.within("/roles/"+role), nil)
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'role.delete'`); n != 4 {
		t.Errorf("%d roles were deleted", n)
	}
}

func TestNobodyRaisesThemselvesWithARole(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	steward := owner.customRole("Steward", authz.RoleManage, authz.MemberManage, authz.MemberRead, authz.ProjectRead)
	auditor := owner.customRole("Auditor", authz.AuditRead)
	reader := owner.customRole("Reader", authz.ProjectRead)
	stella := owner.colleague("stella", "viewer")
	vera := owner.join("vera", "viewer")
	owner.want(200, "PATCH", owner.within("/members/"+stella.userID), object{"role_id": steward})
	untouched := in.fingerprint(owner.org)

	const denied = "role_exceeds_your_own"
	stella.refused(403, denied, "POST", owner.within("/roles"), object{"name": "Mine", "permissions": []string{"org:read", "audit:read"}})
	stella.refused(403, denied, "PATCH", owner.within("/roles/"+steward), owner.edit(steward, object{"permissions": []string{"org:read", "role:manage", "member:manage", "member:read", "project:read", "project:grant"}}))
	stella.refused(403, denied, "PATCH", owner.within("/roles/"+reader), owner.edit(reader, object{"permissions": []string{"org:read", "object:read"}}))
	stella.refused(403, denied, "PATCH", owner.within("/roles/"+auditor), owner.edit(auditor, object{"permissions": []string{"org:read"}}))
	stella.refused(403, denied, "PATCH", owner.within("/roles/"+auditor), owner.edit(auditor, object{"name": "Harmless"}))
	stella.refused(403, denied, "DELETE", owner.within("/roles/"+auditor), nil)
	for _, role := range []string{auditor, owner.role("owner"), owner.role("admin"), owner.role("developer")} {
		stella.refused(403, denied, "PATCH", owner.within("/members/"+stella.userID), object{"role_id": role})
		stella.refused(403, denied, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": role})
		stella.refused(403, denied, "POST", owner.within("/invitations"), object{"email": "friend@example.test", "role_id": role})
	}
	stella.refused(403, denied, "PATCH", owner.within("/members/"+owner.userID), object{"role_id": reader})
	stella.refused(403, denied, "DELETE", owner.within("/members/"+owner.userID), nil)
	stella.refused(403, denied, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": reader})
	if after := in.fingerprint(owner.org); after["roles"] != untouched["roles"] || after["memberships"] != untouched["memberships"] || after["audit_events"] != untouched["audit_events"] {
		t.Error("a refused request changed something")
	}

	mine := stella.want(201, "POST", owner.within("/roles"), object{"name": "Lookout", "permissions": []string{"org:read", "member:read", "project:read"}}).str("id")
	stella.want(200, "PATCH", owner.within("/roles/"+mine), owner.edit(mine, object{"permissions": []string{"org:read", "project:read"}}))
	stella.want(200, "PATCH", owner.within("/roles/"+steward), owner.edit(steward, object{"permissions": []string{"org:read", "role:manage", "project:read"}}))
	stella.refused(403, "permission_denied", "GET", owner.within("/members"), nil)
	stella.refused(403, denied, "PATCH", owner.within("/roles/"+steward), owner.edit(steward, object{"permissions": []string{"org:read", "role:manage", "project:read", "member:manage"}}))
	stella.want(204, "DELETE", owner.within("/roles/"+mine), nil)
}

func TestOnlyTheOwnerRoleMakesAnOwner(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	ada := owner.colleague("ada", "admin")
	owner.want(200, "PATCH", owner.within("/members/"+ada.userID), object{"role_id": owner.customRole("Almost everything", authz.All.Without(append(authz.OwnerOnly, authz.OrgRead))...)})
	owner.refused(409, "last_owner", "DELETE", owner.within("/members/"+owner.userID), nil)
	owner.refused(409, "last_owner", "PATCH", owner.within("/members/"+owner.userID), object{"role_id": owner.role("admin")})
	ada.refused(403, "role_exceeds_your_own", "PATCH", owner.within("/members/"+ada.userID), object{"role_id": owner.role("owner")})
	ada.refused(403, "permission_denied", "DELETE", owner.within(""), nil)
	ada.refused(403, "permission_denied", "PUT", owner.within("/two-step"), object{"required": false})
}

func TestLimitsOfAnOrganization(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	viewer := owner.role("viewer")
	team, account := owner.team("Full"), owner.serviceAccount("ci", viewer)
	access := owner.within("/projects/app/access")
	numbered := func(n int) string { return fmt.Sprintf("generate_series(1, %d) n", n) }
	people := func(n int) {
		in.exec(`WITH u AS (INSERT INTO users (email, name) SELECT 'p' || n || '@example.test', 'Person' FROM `+numbered(n)+` ON CONFLICT DO NOTHING RETURNING id)
			INSERT INTO memberships (organization_id, user_id, role_id) SELECT $1, id, $2 FROM u`, owner.org, viewer)
	}
	people(500)
	ends := owner.serviceKeyBody(authz.Set{authz.ObjectRead}, nil)
	for _, limit := range []struct {
		what, fill string
		args       []any
		method     string
		path       string
		body       any
		status     int
	}{
		{"49 of 50 roles", `INSERT INTO roles (organization_id, key, name, permissions) SELECT $1, 'custom-' || n, 'Role ' || n, '{org:read}' FROM ` + numbered(49), []any{owner.org},
			"POST", owner.within("/roles"), object{"name": "Last", "permissions": []string{"org:read"}}, 201},
		{"99 of 100 teams", `INSERT INTO teams (organization_id, name) SELECT $1, 'Team ' || n FROM ` + numbered(98), []any{owner.org},
			"POST", owner.within("/teams"), object{"name": "Last"}, 201},
		{"99 of 100 service accounts", `INSERT INTO service_accounts (organization_id, role_id, name) SELECT $1, $2, 'Account ' || n FROM ` + numbered(98), []any{owner.org, viewer},
			"POST", owner.within("/service-accounts"), object{"name": "Last", "role_id": viewer}, 201},
		{"9 of 10 working keys", `INSERT INTO api_keys (organization_id, service_account_id, name, prefix, secret_hash, scopes, expires_at, revoked_at)
			SELECT $1, $2, 'key', 'pcl_' || n, '\x00', '{org:read}', now() + CASE WHEN n > 20 THEN '-1 day' ELSE '1 day' END::interval, CASE WHEN n BETWEEN 10 AND 20 THEN now() END FROM ` + numbered(30), []any{owner.org, account},
			"POST", owner.within("/service-accounts/" + account + "/keys"), ends, 201},
		{"199 of 200 with access to a project", `INSERT INTO project_access (organization_id, project_id, role_id, user_id)
			SELECT $1, $2, $3, user_id FROM memberships WHERE organization_id = $1 AND user_id <> $4 LIMIT 199`, []any{owner.org, owner.project, viewer, owner.userID},
			"POST", access, object{"holder": object{"type": "service_account", "id": account}, "role_id": viewer}, 201},
	} {
		in.exec(limit.fill, limit.args...)
		owner.want(limit.status, limit.method, limit.path, limit.body)
		body := limit.body.(object)
		if body["name"] != nil {
			body["name"] = "One more"
		} else {
			body["holder"] = object{"type": "team", "id": team}
		}
		if r := owner.refused(409, "limit_reached", limit.method, limit.path, body); r.StatusCode != 409 {
			t.Errorf("no limit after %s", limit.what)
		}
	}

	in.exec(`INSERT INTO team_members (organization_id, team_id, user_id) SELECT $1, $2, user_id FROM memberships WHERE organization_id = $1 AND user_id <> $3 LIMIT 499`, owner.org, team, owner.userID)
	left := in.text(`SELECT m.user_id::text FROM memberships m WHERE m.organization_id = $1 AND m.user_id <> $2 AND NOT EXISTS (SELECT 1 FROM team_members t WHERE t.user_id = m.user_id)`, owner.org, owner.userID)
	owner.want(204, "PUT", owner.within("/teams/"+team+"/members/"+left), nil)
	owner.refused(409, "limit_reached", "PUT", owner.within("/teams/"+team+"/members/"+owner.userID), nil)
	owner.want(204, "PUT", owner.within("/teams/"+team+"/members/"+left), nil)

	in.exec(`WITH p AS (INSERT INTO projects (organization_id, slug, name) SELECT $1, 'p-' || n, 'Project' FROM `+numbered(200)+` RETURNING id)
		INSERT INTO project_access (organization_id, project_id, role_id, team_id) SELECT $1, id, $2, $3 FROM p LIMIT 199`, owner.org, viewer, team)
	free := in.text(`SELECT slug FROM projects p WHERE organization_id = $1 AND slug <> 'app' AND NOT EXISTS (SELECT 1 FROM project_access a WHERE a.project_id = p.id)`, owner.org)
	in.exec(`INSERT INTO projects (organization_id, slug, name) VALUES ($1, 'extra', 'Project')`, owner.org)
	give := object{"holder": object{"type": "team", "id": team}, "role_id": viewer}
	owner.want(201, "POST", owner.within("/projects/"+free+"/access"), give)
	owner.refused(409, "limit_reached", "POST", owner.within("/projects/extra/access"), give)
}

func TestAnOrganizationWithCustomRolesCanBeDeleted(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	owner.want(200, "PATCH", owner.within("/members/"+owner.member), object{"role_id": owner.roleID})
	owner.want(200, "PATCH", owner.within("/service-accounts/"+owner.accountID), object{"role_id": owner.roleID})
	owner.refused(409, "organization_not_empty", "DELETE", owner.within(""), nil)
	owner.want(204, "DELETE", owner.at("/multipart-uploads/"+owner.upload), nil)
	owner.want(204, "DELETE", owner.at("/objects?key=secret.txt"), nil)
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.want(204, "DELETE", owner.within("/projects/app"), nil)
	in.sweep()
	owner.want(204, "DELETE", owner.within(""), nil)
	for table, sum := range in.fingerprint(owner.org) {
		if table != "audit_events" && !strings.HasPrefix(sum, "0:") {
			t.Errorf("%s keeps rows of the deleted organization: %s", table, sum)
		}
	}
}
