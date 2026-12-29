package httpapi_test

import (
	"slices"
	"strings"
	"testing"
)

func TestInvitations(t *testing.T) {
	t.Parallel()
	in := start(t, "PARCEL_REGISTRATION=invite_only")
	in.firstAccount()
	in.exec(`UPDATE users SET email = 'admin@example.test'`)
	admin := in.visitor()
	admin.want(200, "POST", "/auth/login", object{"email": "admin@example.test", "password": secret})
	owner := tenant{client: admin, org: admin.want(201, "POST", "/orgs", object{"name": "Team", "slug": "team"}).str("id")}
	token := owner.invite("guest@example.test", "developer")

	preview := in.visitor().want(200, "POST", "/auth/invitations/preview", object{"token": token})
	if preview.str("organization_name") != "Team" || preview.str("role_name") != "Developer" || preview.value("account_exists") != false {
		t.Errorf("preview = %s", preview.body)
	}
	in.visitor().refused(403, "invitation_for_another_email", "POST", "/auth/register",
		object{"email": "thief@example.test", "password": secret, "name": "Thief", "invitation_token": token})
	guest := in.register("guest", object{"invitation_token": token})
	if role := guest.want(200, "GET", "/orgs/team/members", nil).items("data", "email"); !slices.Contains(role, "guest@example.test") {
		t.Errorf("members = %v", role)
	}
	in.visitor().refused(404, "invitation_invalid", "POST", "/auth/invitations/preview", object{"token": token})
	guest.refused(404, "invitation_invalid", "POST", "/auth/invitations/accept", object{"token": token})
	owner.refused(409, "already_member", "POST", "/orgs/team/invitations", object{"email": "guest@example.test", "role_id": owner.role("viewer")})

	second := admin.want(201, "POST", "/orgs", object{"name": "Second", "slug": "second"}).str("id")
	invited := owner.want(201, "POST", "/orgs/"+second+"/invitations", object{"email": "guest@example.test", "role_id": owner.role("viewer")})
	if !strings.HasPrefix(invited.str("url"), appOrigin+"/invite#") {
		t.Errorf("url = %s", invited.str("url"))
	}
	if strings.Contains(string(owner.want(200, "GET", "/orgs/second/invitations", nil).body), invited.str("token")) {
		t.Error("the invitation list shows the token")
	}
	admin.refused(403, "invitation_for_another_email", "POST", "/auth/invitations/accept", object{"token": invited.str("token")})
	if slug := guest.want(200, "POST", "/auth/invitations/accept", object{"token": invited.str("token")}).str("slug"); slug != "second" {
		t.Errorf("joined %s", slug)
	}
}

func TestInvitationsStopWorking(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	preview := func(token string) {
		t.Helper()
		in.visitor().refused(404, "invitation_invalid", "POST", "/auth/invitations/preview", object{"token": token})
	}
	replaced := owner.invite("a@example.test", "viewer")
	owner.invite("a@example.test", "viewer")
	preview(replaced)

	expired := owner.invite("b@example.test", "viewer")
	in.exec(`UPDATE invitations SET expires_at = now() - interval '1 second' WHERE email = 'b@example.test'`)
	preview(expired)

	revoked := owner.want(201, "POST", "/orgs/"+owner.org+"/invitations", object{"email": "c@example.test", "role_id": owner.role("viewer")})
	owner.want(204, "DELETE", "/orgs/"+owner.org+"/invitations/"+revoked.str("invitation.id"), nil)
	preview(revoked.str("token"))

	admin := tenant{client: owner.join("ada", "admin"), org: owner.org}
	demoted := admin.invite("d@example.test", "admin")
	owner.want(200, "PATCH", "/orgs/"+owner.org+"/members/"+admin.userID, object{"role_id": owner.role("viewer")})
	preview(demoted)
}

func TestRoleChangesCannotEscalate(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	admin := tenant{client: owner.join("ada", "admin"), org: owner.org}
	viewer := owner.join("vera", "viewer")
	members := "/orgs/" + owner.org + "/members/"
	admin.refused(403, "role_exceeds_your_own", "PATCH", members+admin.userID, object{"role_id": owner.role("owner")})
	admin.refused(403, "role_exceeds_your_own", "PATCH", members+owner.userID, object{"role_id": owner.role("viewer")})
	admin.refused(403, "role_exceeds_your_own", "DELETE", members+owner.userID, nil)
	admin.refused(403, "role_exceeds_your_own", "POST", "/orgs/"+owner.org+"/invitations", object{"email": "x@example.test", "role_id": owner.role("owner")})
	admin.want(200, "PATCH", members+viewer.userID, object{"role_id": owner.role("developer")})

	owner.refused(409, "last_owner", "PATCH", members+owner.userID, object{"role_id": owner.role("viewer")})
	owner.refused(409, "last_owner", "DELETE", members+owner.userID, nil)
	owner.want(200, "PATCH", members+admin.userID, object{"role_id": owner.role("owner")})
	owner.want(204, "DELETE", members+owner.userID, nil)
	owner.refused(404, "not_found", "GET", "/orgs/"+owner.org, nil)
	viewer.want(204, "DELETE", members+viewer.userID, nil)
}

func TestOrganizationLifecycle(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	if in.count(`SELECT count(*) FROM organizations WHERE slug = 'admin'`) != 0 {
		t.Error("a personal workspace took a reserved slug")
	}
	personal := ""
	orgs := owner.want(200, "GET", "/orgs", nil)
	for i, kind := range orgs.items("data", "kind") {
		if kind == "personal" {
			personal = orgs.items("data", "id")[i]
		}
	}
	owner.refused(409, "personal_workspace", "POST", "/orgs/"+personal+"/invitations", object{"email": "x@example.test", "role_id": owner.role("viewer")})
	in.visitor().refused(401, "unauthenticated", "POST", "/orgs", object{"name": "X", "slug": "xyz"})
	owner.refused(409, "slug_taken", "POST", "/orgs", object{"name": "Again", "slug": owner.orgSlug})
	for _, slug := range []string{"UPPER", "-dash", "a b", "3f2b8c1e-4f5a-4b7c-8d9e-0a1b2c3d4e5f", strings.Repeat("a", 65), "", "login", "v2"} {
		if r := owner.send("POST", "/orgs", object{"name": "X", "slug": slug}); r.StatusCode != 422 {
			t.Errorf("slug %q = %d", slug, r.StatusCode)
		}
	}
	if name := owner.want(200, "PATCH", "/orgs/"+owner.orgSlug, object{"name": "Renamed"}).str("name"); name != "Renamed" {
		t.Errorf("name = %s", name)
	}
	owner.want(200, "PATCH", "/orgs/"+owner.org+"/projects/app", object{"description": "Desktop builds"})
	if r := owner.want(200, "GET", "/orgs/"+owner.org+"/projects/app", nil); r.str("name") != "App" || r.str("description") != "Desktop builds" {
		t.Errorf("project = %s", r.body)
	}
	if r := owner.send("DELETE", "/orgs/"+owner.org, nil); r.StatusCode != 409 {
		t.Errorf("deleting an organization with projects = %d", r.StatusCode)
	}
	if r := owner.send("DELETE", "/orgs/"+owner.org+"/projects/app", nil); r.StatusCode != 409 {
		t.Errorf("deleting a project with buckets = %d", r.StatusCode)
	}
	owner.put("a.txt", "a")
	if r := owner.send("DELETE", owner.at(""), nil); r.StatusCode != 409 {
		t.Errorf("deleting a bucket with objects = %d", r.StatusCode)
	}
	owner.want(204, "DELETE", owner.at("/objects?key=a.txt"), nil)
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.want(204, "DELETE", "/orgs/"+owner.org+"/projects/app", nil)
	in.sweep()
	owner.want(204, "DELETE", "/orgs/"+owner.org, nil)
	owner.refused(404, "not_found", "GET", "/orgs/"+owner.org, nil)
}

func TestPaginationWalksEveryItemOnce(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	want := []string{"app"}
	for _, slug := range []string{"p1", "p2", "p3", "p4"} {
		owner.want(201, "POST", "/orgs/"+owner.org+"/projects", object{"name": slug, "slug": slug})
		want = append(want, slug)
	}
	in.exec(`UPDATE projects SET created_at = '2026-01-01T00:00:00Z' WHERE slug IN ('p2', 'p3', 'p4')`)
	var got []string
	cursor := ""
	for range 10 {
		page := owner.want(200, "GET", "/orgs/"+owner.org+"/projects?limit=2"+cursor, nil)
		got = append(got, page.items("data", "slug")...)
		next, more := page.value("next_cursor").(string)
		if !more {
			break
		}
		cursor = "&cursor=" + next
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("walked %v, want %v", got, want)
	}
	for _, query := range []string{"limit=0", "limit=201", "limit=x", "cursor=%21", "cursor=e30"} {
		if r := owner.send("GET", "/orgs/"+owner.org+"/projects?"+query, nil); r.StatusCode != 422 {
			t.Errorf("?%s = %d: %s", query, r.StatusCode, r.body)
		}
	}
}

func TestAuditTrail(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	in.keyClient(owner.apiKey).want(201, "PUT", owner.at("/objects/content?key=by-key.txt"), "x", "User-Agent: ci/1.0")
	owner.want(204, "DELETE", owner.at("/objects?key=secret.txt"), nil)
	events := owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?limit=200", nil)
	actions := events.items("data", "action")
	for _, action := range []string{"organization.create", "project.create", "bucket.create", "object.upload", "object.delete", "api_key.create", "invitation.create", "member.join"} {
		if !slices.Contains(actions, action) {
			t.Errorf("%s is missing from %v", action, actions)
		}
	}
	byKey := owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?action=object.upload&limit=1", nil)
	if byKey.str("data.0.actor.type") != "api_key" || byKey.str("data.0.resource.name") != "by-key.txt" || !strings.HasPrefix(byKey.str("data.0.ip"), "203.0.") {
		t.Errorf("event = %s", byKey.body)
	}
	if strings.Contains(string(events.body), owner.apiKey) {
		t.Error("the audit log holds an API key token")
	}
	owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?actor_id="+owner.userID+"&since=2020-01-01T00:00:00Z&until=2099-01-01T00:00:00Z&resource_type=bucket", nil)
	for _, name := range []string{"actor_id", "project_id", "resource_id"} {
		owner.refused(422, "validation_failed", "GET", "/orgs/"+owner.org+"/audit-events?"+name+"=me", nil)
	}
	for query, want := range map[string]string{
		"project_id=" + owner.project + "&action=bucket.create": "files",
		"resource_id=" + owner.bucket:                           "files",
		"project_id=" + owner.org:                               "",
	} {
		if got := strings.Join(owner.want(200, "GET", "/orgs/"+owner.org+"/audit-events?"+query, nil).items("data", "resource.name"), ","); got != want {
			t.Errorf("events for %s = %q, want %q", query, got, want)
		}
	}
	owner.refused(422, "validation_failed", "GET", "/orgs/"+owner.org+"/audit-events?since=yesterday", nil)
	if _, err := in.pool.Exec(t.Context(), `UPDATE audit_events SET action = 'x'`); err == nil {
		t.Error("audit events can be rewritten")
	}
}
