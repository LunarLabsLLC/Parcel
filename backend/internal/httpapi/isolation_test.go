package httpapi_test

import (
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi"
	"github.com/LunarLabsLLC/Parcel/backend/internal/identity/openid/openidtest"
)

func (in *instance) furnished(name string) tenant {
	in.t.Helper()
	tn := in.tenant(name)
	tn.put("secret.txt", name+" secret")
	tn.apiKeyID, tn.apiKey = tn.key(authz.Scopes, nil)
	tn.s3KeyID = tn.s3(authz.S3Scopes, nil, nil).keyID
	tn.invitationID = tn.want(201, "POST", "/orgs/"+tn.org+"/invitations",
		object{"email": "guest-of-" + name + "@example.test", "role_id": tn.role("viewer")}).str("invitation.id")
	tn.upload = tn.want(201, "POST", tn.at("/multipart-uploads"), object{"key": "big.bin"}).str("id")
	tn.shareID = tn.link("secret.txt", nil).id
	tn.member = tn.join(name+"-member", "developer").userID
	tn.roleID = tn.customRole("Auditor", authz.AuditRead)
	tn.teamID = tn.team("Design", tn.member)
	tn.accessID = tn.give("team", tn.teamID, tn.role("viewer"))
	tn.accountID = tn.serviceAccount("Deploys", tn.role("developer"))
	tn.serviceID, _ = tn.serviceKey(tn.accountID, authz.Set{authz.ObjectRead}, nil)
	tn.serviceS3ID = tn.serviceS3(tn.accountID, authz.Set{authz.ObjectRead}, nil).keyID
	return tn
}

func tenantRoutes(in *instance) []httpapi.Route {
	routes := slices.DeleteFunc(in.app.API.Routes(), func(r httpapi.Route) bool { return !r.Tenant })
	if len(routes) < 90 {
		in.t.Fatalf("only %d tenant routes found", len(routes))
	}
	return routes
}

func (tn tenant) fill(path string) string {
	key, s3Key := tn.apiKeyID, tn.s3KeyID
	if strings.Contains(path, "/service-accounts/") {
		key, s3Key = tn.serviceID, tn.serviceS3ID
	}
	filled := strings.NewReplacer(
		"{role_id}", tn.roleID, "{team_id}", tn.teamID, "{access_id}", tn.accessID, "{service_account_id}", tn.accountID,
		"{org}", tn.org, "{project}", tn.project, "{bucket}", tn.bucket, "{user_id}", tn.member,
		"{invitation_id}", tn.invitationID, "{api_key_id}", key, "{s3_key_id}", s3Key, "{upload_id}", tn.upload, "{share_id}", tn.shareID, "{part_number}", "1",
	).Replace(path)
	if strings.Contains(path, "/objects") {
		filled += "?key=secret.txt"
	}
	return filled
}

func attack(tn tenant, r httpapi.Route) any {
	if strings.HasSuffix(r.Path, "/{bucket}/shares") {
		return "planted"
	}
	if strings.Contains(r.Path, "/service-accounts/") {
		switch ends := time.Now().Add(24 * time.Hour); r.Method + " " + r.Path[strings.LastIndex(r.Path, "/")+1:] {
		case "POST keys":
			return object{"name": "planted", "scopes": []string{"object:read"}, "expires_at": ends}
		case "POST s3-keys":
			return object{"name": "planted", "scopes": []string{"object:read"}, "bucket_id": tn.bucket}
		case "POST rotate":
			return object{"expires_at": ends}
		}
	}
	if strings.HasSuffix(r.Path, "/teams/{team_id}/members/{user_id}") && r.Method == "PATCH" {
		return object{"lead": true}
	}
	switch r.Method + " " + r.Path[strings.LastIndex(r.Path, "/")+1:] {
	case "POST roles":
		return object{"name": "Planted", "permissions": []string{"org:read"}}
	case "POST teams":
		return object{"name": "Planted"}
	case "POST service-accounts":
		return object{"name": "Planted", "role_id": tn.role("viewer")}
	case "POST access":
		return object{"holder": object{"type": "service_account", "id": tn.accountID}, "role_id": tn.role("viewer")}
	case "PATCH {role_id}":
		return tn.edit(tn.roleID, object{"name": "Defaced"})
	case "PATCH {team_id}", "PATCH {service_account_id}":
		return object{"name": "Defaced"}
	case "PUT content", "PUT {part_number}":
		return "overwritten"
	case "POST presign":
		return object{"method": "GET", "key": "secret.txt", "expires_in_seconds": 60}
	case "POST previews":
		return object{"keys": []string{"secret.txt"}}
	case "POST multipart-uploads":
		return object{"key": "planted.bin"}
	case "POST complete":
		return object{"parts": []object{{"number": 1, "checksum_sha256": strings.Repeat("0", 64)}}}
	case "POST shares":
		return object{"bucket_id": tn.bucket, "key": "secret.txt"}
	case "PATCH share-settings":
		return object{"max_expires_in_seconds": 0}
	case "PATCH {api_key_id}":
		return object{"share_expires_in_seconds": 60}
	case "PATCH {share_id}":
		return object{"show_sender": true}
	case "POST sharex-config":
		return object{"name": "planted", "expires_at": nil}
	case "POST api-keys", "POST s3-keys":
		return object{"name": "planted", "scopes": []string{"object:read"}, "expires_at": nil}
	case "POST rotate":
		return object{"grace_period_seconds": 0}
	case "POST invitations":
		return object{"email": "mallory@example.test", "role_id": tn.role("viewer")}
	case "PATCH {user_id}", "PATCH {access_id}":
		return object{"role_id": tn.role("viewer")}
	case "PATCH metadata":
		return object{"content_type": "text/html"}
	case "PATCH {bucket}":
		return object{"visibility": "public"}
	case "POST projects":
		return object{"name": "Planted", "slug": "planted"}
	case "POST buckets":
		return object{"name": "planted", "visibility": "public"}
	case "POST attached-buckets", "POST test":
		return object{"name": "planted", "endpoint": "https://s3.example.com", "bucket": "planted", "access_key_id": "x", "secret_access_key": "x"}
	case "PATCH attachment":
		return object{"access_key_id": "x", "secret_access_key": "x"}
	case "POST seen":
		return object{"through": time.Now()}
	case "PUT service-account-settings":
		return object{"max_key_lifetime_days": 30}
	case "PUT two-step":
		return object{"required": false}
	case "PATCH quota":
		return object{"quota_bytes": 1}
	case "PATCH {org}", "PATCH {project}":
		return object{"name": "Defaced"}
	}
	return nil
}

func (in *instance) fingerprint(org string) map[string]string {
	in.t.Helper()
	out := map[string]string{}
	for table, filter := range map[string]string{
		"organizations": "id = $1", "projects": "organization_id = $1", "memberships": "organization_id = $1",
		"invitations": "organization_id = $1", "api_keys": "organization_id = $1", "s3_access_keys": "organization_id = $1", "bucket_attachments": "organization_id = $1", "share_links": "organization_id = $1", "share_settings": "organization_id = $1", "buckets": "organization_id = $1",
		"roles": "organization_id = $1", "teams": "organization_id = $1", "team_members": "organization_id = $1", "service_accounts": "organization_id = $1", "project_access": "organization_id = $1",
		"organization_quotas": "organization_id = $1", "upload_reservations": "organization_id = $1", "objects": "organization_id = $1", "multipart_uploads": "organization_id = $1", "audit_events": "organization_id = $1",
		"multipart_parts": "upload_id IN (SELECT id FROM multipart_uploads WHERE organization_id = $1)",
		"unsaved_parts":   "upload_id IN (SELECT id FROM multipart_uploads WHERE organization_id = $1)",
	} {
		var sum string
		err := in.pool.QueryRow(in.t.Context(), fmt.Sprintf(
			`SELECT count(*) || ':' || md5(coalesce(string_agg((to_jsonb(t) - 'last_used_at')::text, '|' ORDER BY t::text), '')) FROM %s t WHERE %s`, table, filter), org).Scan(&sum)
		if err != nil {
			in.t.Fatal(err)
		}
		out[table] = sum
	}
	return out
}

func TestEveryTenantRouteIsClosedToOutsiders(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice, mallory := in.furnished("alice"), in.furnished("mallory")
	malloryKey := in.keyClient(mallory.apiKey)
	anonymous := in.visitor()
	untouched := in.fingerprint(alice.org)
	for _, r := range tenantRoutes(in) {
		target, body := alice.fill(r.Path), attack(mallory, r)
		if r.Method == "GET" {
			body = nil
		}
		anonymous.refused(401, "unauthenticated", r.Method, target, body)
		mallory.refused(404, "not_found", r.Method, target, body)
		mallory.refused(404, "not_found", r.Method, strings.Replace(target, alice.org, alice.orgSlug, 1), body)
		if r.SessionOnly {
			malloryKey.refused(403, "session_required", r.Method, target, body)
		} else {
			malloryKey.refused(404, "not_found", r.Method, target, body)
		}
		in.keyClient(alice.apiKey+"x").refused(401, "invalid_api_key", r.Method, target, body)
	}
	if after := in.fingerprint(alice.org); !maps.Equal(untouched, after) {
		t.Errorf("an outsider changed the tenant:\nbefore %v\nafter  %v", untouched, after)
	}
}

func TestOwnOrganizationInThePathDoesNotOpenForeignResources(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice, mallory := in.furnished("alice"), in.furnished("mallory")
	untouched := in.fingerprint(alice.org)
	for _, r := range tenantRoutes(in) {
		for _, own := range [][]string{{"{org}"}, {"{org}", "{project}"}, {"{org}", "{project}", "{bucket}"}} {
			path := r.Path
			for _, placeholder := range own {
				path = strings.Replace(path, placeholder, mallory.fill(placeholder), 1)
			}
			if !strings.Contains(strings.ReplaceAll(path, "{part_number}", ""), "{") {
				continue
			}
			mallory.refused(404, "not_found", r.Method, alice.fill(path), attack(mallory, r))
		}
	}
	if after := in.fingerprint(alice.org); !maps.Equal(untouched, after) {
		t.Errorf("an outsider changed the tenant:\nbefore %v\nafter  %v", untouched, after)
	}
	for _, foreign := range []object{{"project_id": alice.project}, {"bucket_id": alice.bucket}, {"project_id": mallory.project, "bucket_id": alice.bucket}} {
		body := object{"name": "x", "scopes": []string{"object:read"}, "expires_at": nil}
		maps.Copy(body, foreign)
		field := "project_id"
		if foreign["bucket_id"] != nil {
			field = "bucket_id"
		}
		mallory.refused(422, "validation_failed", "POST", "/orgs/"+mallory.org+"/api-keys", body).mentions(`"` + field + `"`)
	}
	mallory.refused(404, "not_found", "POST", mallory.sharing(""), object{"bucket_id": alice.bucket, "key": "secret.txt"})
	for _, limit := range []object{{"project_id": alice.project}, {"bucket_id": alice.bucket}} {
		limit["name"], limit["scopes"], limit["expires_at"] = "x", []string{"object:read"}, nil
		mallory.refused(422, "validation_failed", "POST", "/orgs/"+mallory.org+"/s3-keys", limit)
	}
	if got := string(mallory.want(200, "GET", mallory.at("/objects/content?key=secret.txt"), nil).body); got != "mallory secret" {
		t.Errorf("own object = %q", got)
	}
}

func TestListsOnlyShowOwnTenant(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	alice, bob := in.furnished("alice"), in.furnished("bob")
	for _, r := range tenantRoutes(in) {
		if r.Method != "GET" || strings.HasSuffix(r.Path, "}") {
			continue
		}
		body := string(bob.want(200, r.Method, bob.fill(r.Path), nil).body)
		for _, foreign := range []string{alice.org, alice.project, alice.bucket, alice.userID, alice.apiKeyID, alice.s3KeyID, alice.upload, alice.member, alice.invitationID, alice.shareID,
			alice.roleID, alice.teamID, alice.accessID, alice.accountID, alice.serviceID, alice.serviceS3ID} {
			if strings.Contains(body, foreign) {
				t.Errorf("GET %s shows another tenant's ID %s", r.Path, foreign)
			}
		}
	}
	for _, who := range []*client{bob.client, in.keyClient(bob.apiKey)} {
		for _, path := range []string{"/orgs", "/me"} {
			if body := string(who.want(200, "GET", path, nil).body); strings.Contains(body, alice.org) {
				t.Errorf("GET %s shows another tenant", path)
			}
		}
	}
}

func TestRolesAreEnforcedOnEveryRoute(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	viewer, developer, admin := owner.join("vera", "viewer"), owner.join("dave", "developer"), owner.join("ada", "admin")
	viewerCan := authz.Set{authz.OrgRead, authz.MemberRead, authz.ProjectRead, authz.BucketRead, authz.ObjectRead}
	developerCannot := authz.Set{authz.OrgUpdate, authz.OrgDelete, authz.MemberManage, authz.APIKeyRevoke, authz.AuditRead, authz.ProjectDelete, authz.BucketDelete, authz.SharesSettingsManage,
		authz.RoleManage, authz.TeamManage, authz.ProjectGrant, authz.ServiceAccountManage, authz.QuotaManage}
	member := owner.join("pia", "project-member")
	untouched := in.fingerprint(owner.org)
	for _, r := range tenantRoutes(in) {
		target, body := owner.fill(r.Path), attack(owner, r)
		check := func(who *client, allowed bool) {
			t.Helper()
			switch {
			case !allowed:
				who.refused(403, "permission_denied", r.Method, target, body)
			case r.Method == "GET" && strings.HasSuffix(r.Path, "/{share_id}") && who == developer:
				who.refused(404, "not_found", r.Method, target, nil)
			case r.Method == "GET":
				who.want(200, r.Method, target, nil)
			}
		}
		check(viewer, slices.ContainsFunc(r.Permissions, viewerCan.Has))
		check(developer, slices.ContainsFunc(r.Permissions, func(p authz.Permission) bool { return !developerCannot.Has(p) }))
		check(admin, !slices.Equal(r.Permissions, authz.Set{authz.OrgDelete}))
		if strings.Contains(r.Path, "{project}") {
			member.refused(404, "not_found", r.Method, target, body)
		} else {
			check(member, r.Permissions.Has(authz.OrgRead) || r.Method == "GET" && r.Path == "/orgs/{org}/projects")
		}
	}
	viewer.refused(403, "permission_denied", "DELETE", "/orgs/"+owner.org+"/members/"+owner.member, nil)
	viewer.refused(403, "permission_denied", "POST", owner.at("/presign"), object{"method": "PUT", "key": "x", "expires_in_seconds": 60})
	if after := in.fingerprint(owner.org); !maps.Equal(untouched, after) {
		t.Errorf("a refused request changed the organization:\nbefore %v\nafter  %v", untouched, after)
	}
}

func TestAPIKeyScopesAreEnforcedOnEveryRoute(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	single := map[authz.Permission]*client{}
	for _, scope := range authz.Scopes {
		_, token := owner.key(authz.Set{scope}, nil)
		single[scope] = in.keyClient(token)
	}
	for _, r := range tenantRoutes(in) {
		target := owner.fill(r.Path)
		for scope, key := range single {
			switch {
			case r.SessionOnly:
				key.refused(403, "session_required", r.Method, target, attack(owner, r))
			case !r.Permissions.Has(scope):
				key.refused(403, "permission_denied", r.Method, target, attack(owner, r))
			case r.Method == "GET":
				key.want(200, r.Method, target, nil)
			}
		}
	}
}

func TestServiceAccountScopesAreEnforcedOnEveryRoute(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	single := map[authz.Permission]*client{}
	for _, scope := range authz.ServiceAccountScopes {
		single[scope] = in.keyClient(second(owner.serviceKey(owner.serviceAccount("only "+string(scope), owner.role("admin")), authz.Set{scope}, nil)))
	}
	untouched := in.fingerprint(owner.org)
	for _, r := range tenantRoutes(in) {
		target := owner.fill(r.Path)
		for scope, key := range single {
			switch {
			case r.SessionOnly:
				key.refused(403, "session_required", r.Method, target, attack(owner, r))
			case !r.Permissions.Has(scope):
				key.refused(403, "permission_denied", r.Method, target, attack(owner, r))
			case r.Method == "GET" && strings.HasSuffix(r.Path, "/{share_id}") && scope == authz.SharesReadOwn:
				key.refused(404, "not_found", r.Method, target, nil)
			case r.Method == "GET":
				key.want(200, r.Method, target, nil)
			}
		}
	}
	if after := in.fingerprint(owner.org); !maps.Equal(untouched, after) {
		t.Errorf("a refused request changed the organization:\nbefore %v\nafter  %v", untouched, after)
	}
}

func TestAServiceAccountCanUseEveryRouteForKeys(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	_, token := owner.serviceKey(owner.serviceAccount("everything", owner.role("admin")), authz.ServiceAccountScopes, nil)
	key := owner
	key.client = in.keyClient(token)
	removals := func(r httpapi.Route) int {
		if r.Method != "DELETE" {
			return 0
		}
		return 100 - strings.Count(r.Path, "/")
	}
	routes := tenantRoutes(in)
	slices.SortStableFunc(routes, func(a, b httpapi.Route) int { return removals(a) - removals(b) })
	for _, r := range routes {
		if r.SessionOnly || slices.Equal(r.Permissions, authz.Set{authz.OrgDelete}) {
			continue
		}
		if answer := key.send(r.Method, key.fill(r.Path), attack(owner, r)); answer.StatusCode >= 500 && answer.str("code") != "attachment_unavailable" || answer.StatusCode == 401 {
			t.Errorf("%s %s with a key of a service account = %d %s", r.Method, r.Path, answer.StatusCode, answer.body)
		}
	}
	for _, path := range []string{"/me", "/orgs"} {
		key.refused(403, "service_account_key", "GET", path, nil)
	}
	key.refused(403, "session_required", "POST", "/orgs", object{"name": "Mine", "slug": "mine"})
	if strings.Contains(in.logs.String(), `"level":"ERROR"`) {
		t.Error("a request of a service account is an error in the log")
	}
}

func TestProjectKeyStaysInItsProject(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	other := owner
	other.project = owner.want(201, "POST", "/orgs/"+owner.org+"/projects", object{"name": "Other", "slug": "other"}).str("id")
	other.bucket = owner.want(201, "POST", "/orgs/"+owner.org+"/projects/other/buckets", object{"name": "other-files", "visibility": "private"}).str("id")
	other.put("secret.txt", "other project")
	_, token := owner.key(authz.Scopes, owner.project)
	_, automated := owner.serviceKey(owner.serviceAccount("one project", owner.role("admin")), authz.ServiceAccountScopes, object{"project_id": owner.project})
	for name, token := range map[string]string{"person.txt": token, "service.txt": automated} {
		key := in.keyClient(token)
		for _, r := range tenantRoutes(in) {
			if r.SessionOnly {
				continue
			}
			if !strings.Contains(r.Path, "{project}") {
				key.refused(404, "not_found", r.Method, owner.fill(r.Path), attack(owner, r))
				continue
			}
			key.refused(404, "not_found", r.Method, other.fill(r.Path), attack(owner, r))
		}
		key.want(200, "GET", owner.at("/objects/content?key=secret.txt"), nil)
		key.want(201, "PUT", owner.at("/objects/content?key="+url.QueryEscape(name)), "new")
	}
}

func TestAPIKeyStaysInItsOrganization(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.furnished("olive")
	other := owner
	other.org = owner.want(201, "POST", "/orgs", object{"name": "Second", "slug": "second"}).str("id")
	other.project = owner.want(201, "POST", "/orgs/second/projects", object{"name": "App", "slug": "app"}).str("id")
	other.bucket = owner.want(201, "POST", "/orgs/second/projects/app/buckets", object{"name": "files", "visibility": "private"}).str("id")
	other.put("secret.txt", "second organization")
	key := in.keyClient(owner.apiKey)
	_, automated := owner.serviceKey(owner.serviceAccount("one organization", owner.role("admin")), authz.ServiceAccountScopes, nil)
	for _, r := range tenantRoutes(in) {
		if !r.SessionOnly {
			key.refused(404, "not_found", r.Method, other.fill(r.Path), attack(owner, r))
			in.keyClient(automated).refused(404, "not_found", r.Method, other.fill(r.Path), attack(owner, r))
		}
	}
	for _, path := range []string{"/orgs", "/me"} {
		if body := string(key.want(200, "GET", path, nil).body); strings.Contains(body, other.org) || !strings.Contains(body, owner.org) {
			t.Errorf("GET %s with a key = %s", path, body)
		}
	}
}

func TestANameMadeFromAnIDIsStillAName(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("secret.txt", "olive secret")
	developer := owner.join("dev", "developer")
	for _, between := range []string{"x", "0"} {
		disguised := func(id string) string { return strings.ReplaceAll(id, "-", between) }
		projects := "/orgs/" + owner.org + "/projects"
		project := developer.want(201, "POST", projects, object{"name": "Old copy", "slug": disguised(owner.project)}).str("id")
		buckets := projects + "/" + owner.project + "/buckets"
		bucket := developer.want(201, "POST", buckets, object{"name": disguised(owner.bucket), "visibility": "private"}).str("id")
		org := owner.want(201, "POST", "/orgs", object{"name": "Old copy", "slug": disguised(owner.org)}).str("id")

		for path, id := range map[string]string{
			"/orgs/" + disguised(owner.org): org, projects + "/" + disguised(owner.project): project, buckets + "/" + disguised(owner.bucket): bucket,
		} {
			if got := owner.want(200, "GET", path, nil).str("id"); got != id {
				t.Errorf("GET %s = %s, want %s", path, got, id)
			}
		}
		owner.refused(404, "not_found", "DELETE", buckets+"/"+disguised(owner.bucket)+"/objects?key=secret.txt", nil)
		owner.want(204, "DELETE", buckets+"/"+disguised(owner.bucket), nil)
		owner.want(204, "DELETE", projects+"/"+disguised(owner.project), nil)
		owner.want(204, "DELETE", "/orgs/"+disguised(owner.org), nil)
		owner.want(200, "GET", owner.at("/objects/metadata?key=secret.txt"), nil)
		if n := in.count(`SELECT count(*) FROM projects WHERE id = $1`, project); n != 0 {
			t.Error("the project with the disguised name is still there")
		}
	}
}

func TestMalformedIDsAreNotFound(t *testing.T) {
	t.Parallel()
	in, admin, idp := startWithProvider(t)
	tn := in.furnished("alice")
	in.exec(`UPDATE users SET instance_admin = true WHERE id = $1`, tn.userID)
	const malformed = "0198c0de-0000x7000-8000-000000000001"
	checked := 0
	for _, r := range in.app.API.Routes() {
		for _, name := range parameters(r.Path) {
			if name == "part_number" {
				continue
			}
			target := strings.NewReplacer("{provider_id}", idp.id, "{case_id}", idp.id, "{organization_id}", tn.org, "{session_id}", idp.id, "{passkey_id}", idp.id, "{account_id}", idp.id).
				Replace(tn.fill(strings.Replace(r.Path, "{"+name+"}", malformed, 1)))
			var body any
			if r.Method != "GET" && r.Method != "DELETE" {
				if body = attack(tn, r); body == nil {
					body = object{}
				}
			}
			checked++
			if answer := in.visitorAs(tn.client).send(r.Method, target, body); answer.StatusCode >= 500 || answer.StatusCode < 400 && answer.StatusCode != 303 {
				t.Errorf("%s %s with a malformed %s = %d %s", r.Method, r.Path, name, answer.StatusCode, answer.body)
			}
		}
	}
	if checked < 60 {
		t.Errorf("only %d parameters were checked", checked)
	}
	for target, body := range map[string]object{
		"/orgs/" + tn.org + "/invitations":                                {"email": "guest@example.test", "role_id": malformed},
		"/orgs/" + tn.org + "/api-keys":                                   {"name": "key", "scopes": []string{"object:read"}, "project_id": malformed, "expires_at": nil},
		"/orgs/" + tn.org + "/s3-keys":                                    {"name": "key", "scopes": []string{"object:read"}, "project_id": malformed, "expires_at": nil},
		"/orgs/" + tn.org + "/service-accounts":                           {"name": "account", "role_id": malformed},
		"/orgs/" + tn.org + "/service-accounts/" + tn.accountID + "/keys": {"name": "key", "scopes": []string{"object:read"}, "project_id": malformed, "expires_at": time.Now().Add(time.Hour)},
		"/orgs/" + tn.org + "/projects/" + tn.project + "/access":         {"holder": object{"type": "team", "id": malformed}, "role_id": tn.role("viewer")},
		"/orgs/" + tn.org + "/projects/" + tn.project + "/access?":        {"holder": object{"type": "team", "id": tn.teamID}, "role_id": malformed},
	} {
		if answer := tn.send("POST", target, body); answer.StatusCode != 404 && answer.StatusCode != 422 {
			t.Errorf("POST %s with a malformed ID = %d %s", target, answer.StatusCode, answer.body)
		}
	}
	provider := admin.newProvider(openidtest.Start(t), "Malformed")
	provider["id"] = malformed
	admin.refused(422, "validation_failed", "POST", identityProviders, provider)
	if strings.Contains(in.logs.String(), `"level":"ERROR"`) {
		t.Error("a malformed ID is an error in the log")
	}
}

func parameters(path string) (names []string) {
	for part := range strings.SplitSeq(path, "/") {
		if strings.HasPrefix(part, "{") {
			names = append(names, strings.Trim(part, "{}"))
		}
	}
	return names
}

func (in *instance) visitorAs(c *client) *client {
	in.t.Helper()
	fresh := *in.visitor()
	fresh.http, fresh.userID, fresh.email = c.http, c.userID, c.email
	return &fresh
}
