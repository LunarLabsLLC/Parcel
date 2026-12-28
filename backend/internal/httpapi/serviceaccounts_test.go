package httpapi_test

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func (tn tenant) serviceAccount(name, role string) string {
	tn.in.t.Helper()
	return tn.want(201, "POST", tn.within("/service-accounts"), object{"name": name, "role_id": role}).str("id")
}

func (tn tenant) serviceKeyBody(scopes any, limits object) object {
	body := object{"name": "deploy", "scopes": scopes, "expires_at": time.Now().Add(30 * 24 * time.Hour)}
	maps.Copy(body, limits)
	return body
}

func (tn tenant) serviceKey(account string, scopes any, limits object) (id, token string) {
	tn.in.t.Helper()
	r := tn.want(201, "POST", tn.within("/service-accounts/"+account+"/keys"), tn.serviceKeyBody(scopes, limits))
	return r.str("api_key.id"), r.str("token")
}

func TestServiceAccounts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	accounts := owner.within("/service-accounts")
	made := owner.want(201, "POST", accounts, object{"name": "Deploys", "description": "CI", "role_id": owner.role("developer")})
	account := accounts + "/" + made.str("id")
	if made.str("role.key") != "developer" || made.value("working_key_count") != 0.0 || made.value("last_used_at") != nil {
		t.Errorf("created = %s", made.body)
	}
	owner.refused(422, "validation_failed", "POST", accounts, object{"name": "Boss", "role_id": owner.role("owner")}).refuses("role_id")
	owner.refused(422, "validation_failed", "PATCH", account, object{"role_id": owner.role("owner")}).refuses("role_id")
	owner.refused(422, "validation_failed", "POST", accounts, object{"name": "", "role_id": owner.role("viewer")}).refuses("name")
	owner.refused(422, "validation_failed", "PATCH", account, object{})
	owner.refused(409, "name_taken", "POST", accounts, object{"name": "deploys", "role_id": owner.role("viewer")})
	vera := owner.join("vera", "viewer")
	if got := vera.want(200, "GET", accounts, nil).items("data", "name"); !slices.Equal(got, []string{"Deploys"}) {
		t.Errorf("accounts = %v", got)
	}
	vera.refused(403, "permission_denied", "GET", account+"/keys", nil)

	owner.put("a.txt", harmless)
	keyID, token := owner.serviceKey(made.str("id"), authz.Set{authz.ObjectRead, authz.ObjectWrite, authz.SharesCreate, authz.SharesReadOwn, authz.SharesUpdateOwn, authz.SharesRevokeOwn, authz.BucketCreate, authz.ProjectCreate}, nil)
	robot := owner
	robot.client = in.keyClient(token)
	robot.want(201, "PUT", owner.at("/objects/content?key=b.txt"), "b")
	robot.want(201, "POST", owner.within("/projects"), object{"name": "Made by CI", "slug": "ci"})
	robot.want(201, "POST", owner.within("/projects/app/buckets"), object{"name": "ci-files", "visibility": "private"})
	link := robot.want(201, "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
	if link.str("owner.id") != made.str("id") || link.str("owner.name") != "Deploys" || link.str("created_by.id") != keyID {
		t.Errorf("link = %s", link.body)
	}
	address := owner.sharing("/" + link.str("id"))
	if got := robot.want(200, "GET", owner.sharing(""), nil).items("data", "id"); !slices.Equal(got, []string{link.str("id")}) {
		t.Errorf("own links = %v", got)
	}
	robot.want(200, "PATCH", address, object{"max_downloads": 3})
	robot.want(204, "DELETE", address, nil)
	if r := owner.want(200, "GET", address, nil); r.str("revoked_by.id") != made.str("id") {
		t.Errorf("revoked = %s", r.body)
	}
	robot.want(200, "POST", address+"/restore", nil)
	dave := owner.colleague("dave", "developer")
	theirs := dave.link("a.txt", nil)
	robot.refused(404, "not_found", "GET", owner.sharing("/"+theirs.id), nil)

	event := owner.want(200, "GET", owner.within("/audit-events?action=object.upload&limit=1"), nil)
	if event.str("data.0.actor.type") != "service_account" || event.str("data.0.actor.id") != made.str("id") || event.str("data.0.actor.name") != "Deploys" ||
		event.str("data.0.metadata.used_key.id") != keyID || event.str("data.0.metadata.used_key.name") != "deploy" {
		t.Errorf("event = %s", event.body)
	}
	if got := owner.want(200, "GET", owner.within("/audit-events?actor_id="+made.str("id")), nil).items("data", "action"); len(got) != 7 {
		t.Errorf("what the account did = %v", got)
	}
	if r := owner.want(200, "GET", account, nil); r.value("working_key_count") != 1.0 || r.value("last_used_at") == nil {
		t.Errorf("account = %s", r.body)
	}

	owner.want(200, "PATCH", account, object{"role_id": owner.role("viewer")})
	robot.refused(403, "permission_denied", "PUT", owner.at("/objects/content?key=c.txt"), "c")
	robot.want(200, "GET", owner.at("/objects/content?key=b.txt"), nil)
	in.exec(`WITH opened AS (INSERT INTO moderation_cases (category, source, bucket_id, object_key) VALUES ('other', 'report', $2, 'a.txt') RETURNING id)
		INSERT INTO organization_suspensions (organization_id, case_id, reason) SELECT $1, id, 'abuse' FROM opened`, owner.org, owner.bucket)
	robot.refused(403, "organization_suspended", "GET", owner.at("/objects/content?key=b.txt"), nil)
	in.exec(`DELETE FROM organization_suspensions`)

	owner.want(204, "DELETE", account, nil)
	robot.refused(401, "invalid_api_key", "GET", owner.at("/objects/content?key=b.txt"), nil)
	in.visitor().want(200, "GET", link.str("url")+"/raw", nil)
	if r := owner.want(200, "GET", address, nil); r.value("owner") != nil {
		t.Errorf("link of a deleted account = %s", r.body)
	}
	if n := in.count(`SELECT count(*) FROM api_keys WHERE service_account_id IS NOT NULL`); n != 0 {
		t.Errorf("%d keys stay", n)
	}
}

func TestKeysOfServiceAccounts(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	other := owner.secondProject()
	owner.put("a.txt", "a")
	account := owner.serviceAccount("Deploys", owner.role("admin"))
	keys := owner.within("/service-accounts/" + account + "/keys")
	read := authz.Set{authz.ObjectRead}
	day := 24 * time.Hour
	for name, ends := range map[string]any{"never": nil, "now": time.Now(), "yesterday": time.Now().Add(-day), "in 367 days": time.Now().Add(367 * day)} {
		if r := owner.refused(422, "validation_failed", "POST", keys, owner.serviceKeyBody(read, object{"expires_at": ends})); r.StatusCode != 422 {
			t.Errorf("a key that ends %s", name)
		}
	}
	for _, scope := range []authz.Permission{authz.OrgDelete, authz.OrgSecurityManage, authz.ServiceAccountManage, authz.APIKeyCreate, authz.APIKeyRevoke, authz.SharesSettingsManage} {
		owner.refused(422, "validation_failed", "POST", keys, owner.serviceKeyBody(authz.Set{scope}, nil)).refuses("scopes")
	}
	owner.refused(422, "validation_failed", "POST", keys, owner.serviceKeyBody(authz.Set{authz.ProjectRead}, object{"bucket_id": owner.bucket})).refuses("scopes")
	if _, err := in.pool.Exec(t.Context(), `INSERT INTO api_keys (organization_id, service_account_id, name, prefix, secret_hash, scopes) VALUES ($1, $2, 'forever', 'pcl_x', '\x00', '{org:read}')`, owner.org, account); err == nil {
		t.Error("the database takes a key without an end")
	}
	in.exec(`UPDATE api_keys SET expires_at = NULL WHERE service_account_id IS NULL`)

	limited, token := owner.serviceKey(account, read, object{"project_id": owner.project, "expires_at": time.Now().Add(366*day - time.Minute)})
	in.keyClient(token).want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	in.keyClient(token).refused(404, "not_found", "GET", other.at("/objects"), nil)
	listed := owner.want(200, "GET", keys, nil)
	if !slices.Equal(listed.items("data", "id"), []string{limited}) || listed.str("data.0.created_by.id") != account || listed.str("data.0.created_by.name") != "Deploys" {
		t.Errorf("keys = %s", listed.body)
	}
	if got := owner.want(200, "GET", owner.within("/api-keys"), nil).items("data", "id"); len(got) != 0 {
		t.Errorf("the keys of people list %v", got)
	}
	for _, r := range []struct {
		method, path string
		body         any
	}{{"DELETE", "", nil}, {"PATCH", "", object{"share_expires_in_seconds": 60}}, {"POST", "/rotate", object{}}} {
		owner.refused(404, "not_found", r.method, owner.within("/api-keys/"+limited+r.path), r.body)
	}
	owner.want(200, "GET", owner.at("/dependents"), nil)

	soon := time.Now().Add(time.Hour)
	id, first := owner.serviceKey(account, read, object{"expires_at": soon})
	rotate := keys + "/" + id + "/rotate"
	owner.refused(422, "validation_failed", "POST", rotate, object{"expires_at": nil}).refuses("expires_at")
	owner.refused(422, "validation_failed", "POST", rotate, object{"expires_at": time.Now().Add(367 * day)}).refuses("expires_at")
	owner.refused(422, "validation_failed", "POST", rotate, object{"expires_at": time.Now().Add(-day)}).refuses("expires_at")
	owner.refused(422, "validation_failed", "POST", rotate, object{"expires_at": time.Now().Add(day), "grace_period_seconds": 604801}).refuses("grace_period_seconds")
	rotated := owner.want(200, "POST", rotate, object{"expires_at": time.Now().Add(60 * day), "grace_period_seconds": 604800})
	rotated.lasts("api_key.expires_at", 60*24*3600)
	for _, token := range []string{first, rotated.str("token")} {
		in.keyClient(token).want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	}
	if left := in.count(`SELECT extract(epoch FROM previous_expires_at - now())::int FROM api_keys WHERE id = $1`, id); left > 3600 {
		t.Errorf("the old secret works for %d seconds, longer than the key was made for", left)
	}
	again := owner.want(200, "POST", rotate, object{"expires_at": time.Now().Add(day), "grace_period_seconds": 0}).str("token")
	in.keyClient(rotated.str("token")).refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)
	in.keyClient(again).want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)
	in.exec(`UPDATE api_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, id)
	in.keyClient(again).refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)
	revived := owner.want(200, "POST", rotate, object{"expires_at": time.Now().Add(day), "grace_period_seconds": 60}).str("token")
	in.keyClient(again).refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)

	owner.want(204, "DELETE", keys+"/"+id, nil)
	in.keyClient(revived).refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)
	owner.refused(409, "api_key_revoked", "POST", rotate, object{"expires_at": time.Now().Add(day)})

	in.exec(`UPDATE api_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, limited)
	for range 10 {
		owner.serviceKey(account, read, nil)
	}
	owner.refused(409, "limit_reached", "POST", keys+"/"+limited+"/rotate", object{"expires_at": time.Now().Add(day)})
	another := owner.serviceAccount("Another", owner.role("viewer"))
	owner.refused(404, "not_found", "DELETE", owner.within("/service-accounts/"+another+"/keys/"+limited), nil)
	owner.refused(404, "not_found", "POST", owner.within("/service-accounts/"+another+"/keys/"+limited+"/rotate"), object{"expires_at": time.Now().Add(day)})
	var made struct {
		Scopes         []string
		ServiceAccount struct{ ID, Name string } `json:"service_account"`
	}
	in.event("api_key.create", limited, &made)
	if made.ServiceAccount.ID != account || made.ServiceAccount.Name != "Deploys" || !slices.Equal(made.Scopes, []string{"object:read"}) {
		t.Errorf("event = %+v", made)
	}
	for _, action := range []string{"api_key.rotate", "api_key.revoke"} {
		in.event(action, id, &made)
	}
}

func TestKeysOfServiceAccountsEnd(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	admin := owner.colleague("ada", "admin")
	account := owner.serviceAccount("Deploys", owner.role("viewer"))
	settings, keys := owner.within("/service-account-settings"), owner.within("/service-accounts/"+account+"/keys")
	limits := func(want string) {
		t.Helper()
		if got := strings.TrimSpace(string(admin.want(200, "GET", settings, nil).body)); got != want {
			t.Errorf("settings = %s, want %s", got, want)
		}
	}
	const day = 24 * 3600
	key := object{"name": "deploy", "scopes": []string{"object:read"}}
	made := admin.want(201, "POST", keys, key)
	made.lasts("api_key.expires_at", 90*day)
	rotate := keys + "/" + made.str("api_key.id") + "/rotate"
	rotated := admin.want(200, "POST", rotate, object{})
	rotated.lasts("api_key.expires_at", 90*day)
	if left := in.count(`SELECT extract(epoch FROM previous_expires_at - now())::int FROM api_keys`); left < day-60 || left > day {
		t.Errorf("the old secret works for %d seconds, want a day", left)
	}
	if rotated.value("api_key.expires_soon") != false {
		t.Error("a key with 90 days left ends soon")
	}

	admin.refused(403, "permission_denied", "PUT", settings, object{"max_key_lifetime_days": 366})
	for _, days := range []int{0, 367, -1} {
		owner.refused(422, "validation_failed", "PUT", settings, object{"max_key_lifetime_days": days}).refuses("max_key_lifetime_days")
	}
	limits(`{"max_key_lifetime_days":366,"default_key_lifetime_days":90}`)
	for range 2 {
		owner.want(200, "PUT", settings, object{"max_key_lifetime_days": 7})
	}
	limits(`{"max_key_lifetime_days":7,"default_key_lifetime_days":7}`)
	if in.events("service_account.settings_update") != 1 {
		t.Error("the same settings again are a second event")
	}
	if left := in.count(`SELECT extract(day FROM expires_at - now())::int FROM api_keys`); left != 89 {
		t.Errorf("an existing key has %d days left", left)
	}
	tooLong := time.Now().Add(8 * day * time.Second)
	admin.refused(422, "validation_failed", "POST", keys, extended(key, object{"expires_at": tooLong})).refuses("expires_at")
	admin.refused(422, "validation_failed", "POST", rotate, object{"expires_at": tooLong}).refuses("expires_at")
	short := admin.want(201, "POST", keys, key)
	short.lasts("api_key.expires_at", 7*day)
	if short.value("api_key.expires_soon") != true {
		t.Error("a key with 7 days left does not end soon")
	}
	in.exec(`UPDATE api_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, short.str("api_key.id"))
	admin.want(204, "DELETE", keys+"/"+made.str("api_key.id"), nil)
	in.exec(`UPDATE api_keys SET expires_at = now() + interval '1 day' WHERE id = $1`, made.str("api_key.id"))
	if got := admin.want(200, "GET", keys, nil); got.value("data.0.expires_soon") != false || got.value("data.1.expires_soon") != false {
		t.Errorf("a key that has ended ends soon: %s", got.body)
	}
	owner.ages()
	owner.refused(403, "recent_sign_in_required", "PUT", settings, object{"max_key_lifetime_days": 30})
}

func TestADisabledServiceAccount(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "a")
	accounts := owner.within("/service-accounts")
	account := accounts + "/" + owner.serviceAccount("Deploys", owner.role("viewer"))
	id := account[len(accounts)+1:]
	read := authz.Set{authz.ObjectRead}
	keyID, old := owner.serviceKey(id, read, nil)
	current := owner.want(200, "POST", account+"/keys/"+keyID+"/rotate", object{}).str("token")
	revokedID, revoked := owner.serviceKey(id, read, nil)
	owner.want(204, "DELETE", account+"/keys/"+revokedID, nil)
	expiredID, expired := owner.serviceKey(id, read, nil)
	in.exec(`UPDATE api_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, expiredID)
	uses := func(works bool, tokens ...string) {
		t.Helper()
		for _, token := range tokens {
			if answer := in.keyClient(token).send("GET", owner.at("/objects/content?key=a.txt"), nil); (answer.StatusCode == 200) != works || !works && answer.StatusCode != 401 {
				t.Errorf("a key answers %d, want it to work: %v", answer.StatusCode, works)
			}
		}
	}
	uses(true, old, current)
	uses(false, revoked, expired)

	stella := owner.newcomer("stella", authz.ServiceAccountManage, authz.MemberRead, authz.APIKeyRead)
	disabled := stella.want(200, "POST", account+"/disable", nil)
	if again := stella.want(200, "POST", account+"/disable", nil); again.str("disabled_at") != disabled.str("disabled_at") {
		t.Errorf("disabled again = %s, first %s", again.body, disabled.body)
	}
	uses(false, old, current, revoked, expired)
	owner.refused(409, "service_account_disabled", "POST", account+"/keys", owner.serviceKeyBody(read, nil))
	owner.refused(409, "service_account_disabled", "POST", account+"/keys/"+keyID+"/rotate", object{})
	owner.want(200, "PATCH", account, object{"name": "Asleep"})
	stella.refused(403, "role_exceeds_your_own", "POST", account+"/enable", nil)
	uses(false, old, current)

	for range 2 {
		if enabled := owner.want(200, "POST", account+"/enable", nil); enabled.value("disabled_at") != nil {
			t.Errorf("enabled = %s", enabled.body)
		}
	}
	uses(true, old, current)
	uses(false, revoked, expired)
	if in.events("service_account.disable") != 1 || in.events("service_account.enable") != 1 {
		t.Error("each change has to be one event")
	}
}

func TestAServiceAccountIsNoWayToMoreAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	accounts := owner.within("/service-accounts")
	stella := owner.newcomer("stella", authz.ServiceAccountManage, authz.MemberRead, authz.APIKeyRead, authz.ProjectRead)
	reader := owner.customRole("Reader", authz.ProjectRead)
	const denied = "role_exceeds_your_own"
	for _, role := range []string{"admin", "developer", "viewer"} {
		stella.refused(403, denied, "POST", accounts, object{"name": "Mine", "role_id": owner.role(role)})
	}
	strong := owner.serviceAccount("Strong", owner.role("viewer"))
	mine := stella.want(201, "POST", accounts, object{"name": "Mine", "role_id": reader}).str("id")
	reached := owner.serviceAccount("Reached", reader)
	owner.give("service_account", reached, owner.role("viewer"))
	for _, account := range []string{strong, reached} {
		stella.refused(403, denied, "POST", accounts+"/"+account+"/keys", owner.serviceKeyBody(authz.Set{authz.ProjectRead}, nil))
		stella.refused(403, denied, "PATCH", accounts+"/"+account, object{"name": "Renamed"})
		stella.refused(403, denied, "PATCH", accounts+"/"+account, object{"role_id": reader})
		stella.refused(403, denied, "DELETE", accounts+"/"+account, nil)
		id, _ := owner.serviceKey(account, authz.Set{authz.ProjectRead}, nil)
		stella.refused(403, denied, "POST", accounts+"/"+account+"/keys/"+id+"/rotate", object{"expires_at": time.Now().Add(time.Hour)})
		stella.want(204, "DELETE", accounts+"/"+account+"/keys/"+id, nil)
	}
	stella.refused(403, denied, "PATCH", accounts+"/"+mine, object{"role_id": owner.role("viewer")})
	stella.refused(422, "validation_failed", "POST", accounts+"/"+mine+"/keys", owner.serviceKeyBody(authz.Set{authz.ObjectRead}, nil)).refuses("scopes")
	keyID, token := stella.serviceKey(mine, authz.Set{authz.ProjectRead}, nil)
	in.keyClient(token).want(200, "GET", owner.within("/projects"), nil)

	owner.want(200, "PATCH", accounts+"/"+mine, object{"role_id": owner.role("admin")})
	in.keyClient(token).refused(403, "permission_denied", "GET", owner.within("/members"), nil)
	wide, wideToken := owner.serviceKey(mine, authz.Set{authz.ProjectRead, authz.AuditRead}, nil)
	in.keyClient(wideToken).want(200, "GET", owner.within("/audit-events"), nil)
	owner.want(200, "PATCH", accounts+"/"+mine, object{"role_id": reader})
	in.keyClient(wideToken).refused(403, "permission_denied", "GET", owner.within("/audit-events"), nil)
	stella.refused(403, "scopes_exceed_your_own", "POST", accounts+"/"+mine+"/keys/"+wide+"/rotate", object{"expires_at": time.Now().Add(time.Hour)})
	stella.want(200, "POST", accounts+"/"+mine+"/keys/"+keyID+"/rotate", object{"expires_at": time.Now().Add(time.Hour)})

	rita := owner.newcomer("rita", authz.APIKeyRevoke, authz.APIKeyRead)
	rita.refused(403, "permission_denied", "POST", accounts+"/"+mine+"/keys/"+keyID+"/rotate", object{"expires_at": time.Now().Add(time.Hour)})
	rita.want(204, "DELETE", accounts+"/"+mine+"/keys/"+keyID, nil)
	owner.give("member", stella.userID, owner.role("viewer"))
	stella.refused(422, "validation_failed", "POST", accounts+"/"+mine+"/keys", owner.serviceKeyBody(authz.Set{authz.ObjectRead}, nil)).refuses("scopes")
	stella.serviceKey(mine, authz.Set{authz.ObjectRead}, object{"project_id": owner.project})
	stella.want(204, "DELETE", accounts+"/"+mine, nil)
}

func TestAServiceAccountNeverChangesItsOwnAccess(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	powers := authz.Set{authz.RoleManage, authz.MemberManage, authz.TeamManage, authz.ProjectGrant, authz.MemberRead, authz.ProjectRead, authz.ObjectRead}
	steward := owner.customRole("Steward", powers...)
	reader, auditor := owner.customRole("Reader", authz.ProjectRead), owner.customRole("Auditor", authz.AuditRead)
	inProject := owner.customRole("In the project", authz.ProjectRead, authz.ObjectRead)
	account, friend := owner.serviceAccount("Steward", steward), owner.serviceAccount("Friend", reader)
	own := owner.give("service_account", account, inProject)
	theirs := owner.within("/projects/app/access/" + owner.give("service_account", friend, reader))
	_, token := owner.serviceKey(account, append(authz.Set{authz.OrgRead}, powers...), nil)
	robot := owner
	robot.client = in.keyClient(token)
	vera := owner.join("vera", "viewer")
	owner.want(200, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": reader})
	untouched := in.fingerprint(owner.org)

	access := owner.within("/projects/app/access")
	for _, role := range []string{steward, inProject} {
		robot.refused(403, "own_access", "PATCH", owner.within("/roles/"+role), owner.edit(role, object{"name": "Better"}))
		robot.refused(403, "own_access", "DELETE", owner.within("/roles/"+role), nil)
	}
	robot.refused(403, "own_access", "PATCH", access+"/"+own, object{"role_id": reader})
	robot.refused(403, "own_access", "DELETE", access+"/"+own, nil)
	robot.refused(403, "own_access", "PATCH", theirs, object{"role_id": inProject})
	robot.refused(403, "own_access", "DELETE", theirs, nil)
	for _, id := range []string{account, friend} {
		robot.refused(403, "own_access", "POST", access, object{"holder": object{"type": "service_account", "id": id}, "role_id": reader})
		robot.refused(403, "session_required", "PATCH", owner.within("/service-accounts/"+id), object{"role_id": reader})
		robot.refused(403, "session_required", "POST", owner.within("/service-accounts/"+id+"/keys"), owner.serviceKeyBody(authz.Set{authz.ProjectRead}, nil))
	}
	const denied = "role_exceeds_your_own"
	for _, role := range []string{"owner", "admin", "developer"} {
		robot.refused(403, denied, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": owner.role(role)})
	}
	robot.refused(403, denied, "PATCH", owner.within("/roles/"+auditor), owner.edit(auditor, object{"name": "Mine"}))
	robot.refused(403, denied, "POST", owner.within("/roles"), object{"name": "Mine", "permissions": []string{"org:read", "object:write"}})
	robot.refused(403, denied, "DELETE", owner.within("/members/"+owner.userID), nil)
	robot.refused(403, "session_required", "POST", owner.within("/invitations"), object{"email": "x@example.test", "role_id": reader})
	if after := in.fingerprint(owner.org); !maps.Equal(untouched, after) {
		t.Errorf("a refused request changed the organization:\nbefore %v\nafter  %v", untouched, after)
	}

	narrow := in.keyClient(second(owner.serviceKey(account, authz.Set{authz.OrgRead, authz.RoleManage, authz.MemberManage}, nil)))
	narrow.refused(403, denied, "PATCH", owner.within("/roles/"+reader), owner.edit(reader, object{"name": "Mine"}))
	narrow.refused(403, denied, "POST", owner.within("/roles"), object{"name": "Mine", "permissions": []string{"org:read", "project:read"}})
	narrow.refused(403, denied, "DELETE", owner.within("/members/"+vera.userID), nil)

	made := robot.want(201, "POST", owner.within("/roles"), object{"name": "Made by CI", "permissions": []string{"org:read", "object:read", "project:read"}}).str("id")
	robot.want(200, "PATCH", owner.within("/members/"+vera.userID), object{"role_id": made})
	team := robot.team("Made by CI", vera.userID)
	robot.want(201, "POST", access, object{"holder": object{"type": "team", "id": team}, "role_id": reader})
	robot.want(204, "DELETE", owner.within("/teams/"+team), nil)
	robot.want(204, "DELETE", owner.within("/members/"+vera.userID), nil)
	robot.want(204, "DELETE", owner.within("/roles/"+made), nil)
	if r := owner.want(200, "GET", owner.within("/audit-events?action=role.create&limit=1"), nil); r.str("data.0.actor.type") != "service_account" || r.str("data.0.actor.name") != "Steward" {
		t.Errorf("event = %s", r.body)
	}
}
