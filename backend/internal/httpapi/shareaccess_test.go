package httpapi_test

import (
	"slices"
	"strings"
	"testing"
)

func TestShareLinksBelongToTheirOwner(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	dave, carl, ada := owner.colleague("dave", "developer"), owner.colleague("carl", "developer"), owner.colleague("ada", "admin")
	owner.put("a.txt", harmless)
	theirs, own := dave.link("a.txt", object{"password": secret}), carl.link("a.txt", nil)
	address, missing := dave.sharing("/"+theirs.id), dave.sharing("/00000000-0000-4000-8000-000000000000")
	requests := []struct {
		method, suffix string
		body           any
	}{{"GET", "", nil}, {"PATCH", "", object{"password": nil}}, {"DELETE", "", nil}, {"POST", "/restore", nil}}

	untouched := in.fingerprint(owner.org)
	for _, r := range requests {
		hidden, absent := carl.refused(404, "not_found", r.method, address+r.suffix, r.body), carl.refused(404, "not_found", r.method, missing+r.suffix, r.body)
		if hidden.str("detail") != absent.str("detail") || hidden.str("title") != absent.str("title") {
			t.Errorf("%s tells a hidden link from a missing one: %s %s", r.method, hidden.body, absent.body)
		}
	}
	for query, want := range map[string][]string{"": {own.id}, "?bucket_id=" + owner.bucket + "&key=a.txt": {own.id}, "?search=" + theirs.url: {}, "?created_by=" + dave.userID: {}} {
		if got := carl.want(200, "GET", carl.sharing(query), nil).items("data", "id"); !slices.Equal(got, want) {
			t.Errorf("list%s = %v, want %v", query, got, want)
		}
	}
	if after := in.fingerprint(owner.org); after["share_links"] != untouched["share_links"] || after["audit_events"] != untouched["audit_events"] {
		t.Error("a refused request changed a link")
	}
	if got := ada.want(200, "GET", ada.sharing(""), nil).items("data", "id"); !slices.Equal(got, []string{own.id, theirs.id}) {
		t.Errorf("an administrator sees %v", got)
	}

	type event struct {
		Owner struct {
			ID, Name string
		}
		Before, After   map[string]any
		Administrative  bool
		PasswordChanged bool `json:"password_changed"`
	}
	latest := func(action string) event {
		t.Helper()
		var e event
		in.event(action, theirs.id, &e)
		if e.Owner.ID != dave.userID || e.Owner.Name != "dave" {
			t.Errorf("%s names the owner %+v", action, e.Owner)
		}
		return e
	}
	dave.want(200, "PATCH", address, object{"max_downloads": 5})
	if e := latest("share.update"); e.Administrative || e.PasswordChanged || e.Before["max_downloads"] != nil || e.After["max_downloads"] != 5.0 {
		t.Errorf("own change = %+v", e)
	}
	ada.want(200, "PATCH", address, object{"max_downloads": 9, "password": nil})
	if e := latest("share.update"); !e.Administrative || !e.PasswordChanged || e.Before["max_downloads"] != 5.0 || e.After["max_downloads"] != 9.0 || e.Before["password_protected"] != true || e.After["password_protected"] != false {
		t.Errorf("administrative change = %+v", e)
	}
	if actor := in.text(`SELECT actor_id::text FROM audit_events WHERE action = 'share.update' ORDER BY created_at DESC, id DESC LIMIT 1`); actor != ada.userID {
		t.Errorf("actor = %s", actor)
	}

	ada.want(204, "DELETE", address, nil)
	if e := latest("share.revoke"); !e.Administrative || e.Before["status"] != "active" || e.After["status"] != "revoked" {
		t.Errorf("administrative revocation = %+v", e)
	}
	if r := dave.want(200, "GET", address, nil); r.str("revoked_by.id") != ada.userID || r.str("owner.id") != dave.userID {
		t.Errorf("revoked link = %s", r.body)
	}
	dave.refused(403, "permission_denied", "POST", address+"/restore", nil).mentions("shares.update.all")
	in.visitor().refused(410, "share_revoked", "GET", theirs.url+"/raw", nil)
	ada.want(200, "POST", address+"/restore", nil)
	dave.want(204, "DELETE", address, nil)
	if e := latest("share.revoke"); e.Administrative {
		t.Errorf("own revocation = %+v", e)
	}
	if r := dave.want(200, "POST", address+"/restore", nil); r.value("revoked_by") != nil {
		t.Errorf("restored = %s", r.body)
	}

	owner.want(204, "DELETE", "/orgs/"+owner.org+"/members/"+dave.userID, nil)
	dave.refused(404, "not_found", "GET", address, nil)
	in.exec(`UPDATE share_links SET created_by = NULL WHERE id = $1`, theirs.id)
	carl.refused(404, "not_found", "DELETE", address, nil)
	if r := ada.want(200, "GET", address, nil); r.value("owner") != nil {
		t.Errorf("a link without an owner = %s", r.body)
	}
	ada.want(204, "DELETE", address, nil)
}

func TestKeysReachOnlyWhatTheirOwnerCan(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	dave, ada := owner.colleague("dave", "developer"), owner.colleague("ada", "admin")
	owner.put("a.txt", harmless)
	theirs := owner.link("a.txt", nil)
	address := owner.sharing("/" + theirs.id)
	with := func(who tenant, scopes ...string) *client {
		t.Helper()
		return in.keyClient(second(who.key(scopes, nil)))
	}

	made := with(dave, "shares.create", "object:read").want(201, "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
	if made.str("owner.id") != dave.userID || made.str("created_by.type") != "api_key" {
		t.Errorf("a link made by a key = %s", made.body)
	}
	byKey := owner.sharing("/" + made.str("id"))
	dave.want(200, "PATCH", byKey, object{"max_downloads": 3})
	with(dave, "shares.read.own").want(200, "GET", byKey, nil)
	with(dave, "shares.read.own").refused(403, "permission_denied", "DELETE", byKey, nil)
	with(dave, "shares.update.own", "object:read").refused(403, "permission_denied", "PATCH", byKey, object{"max_downloads": 4}).mentions("shares.read.all")
	blind := with(dave, "shares.read.own", "shares.update.own", "shares.revoke.own")
	blind.refused(403, "permission_denied", "PATCH", byKey, object{"password": nil}).mentions("object:read")
	blind.refused(403, "permission_denied", "POST", byKey+"/restore", nil).mentions("object:read")
	with(dave, "shares.revoke.own").want(204, "DELETE", byKey, nil)

	for _, scope := range []string{"shares.read.all", "shares.update.all", "shares.revoke.all", "shares.settings.manage"} {
		dave.refused(422, "validation_failed", "POST", "/orgs/"+owner.org+"/api-keys", object{"name": "wide", "scopes": []string{scope}, "expires_at": nil})
	}
	owner.refused(422, "validation_failed", "POST", "/orgs/"+owner.org+"/api-keys", object{"name": "wide", "scopes": []string{"shares.settings.manage"}, "expires_at": nil})
	planted := with(dave, "shares.read.own")
	in.exec(`UPDATE api_keys SET scopes = scopes || $1 WHERE created_by = $2`, []string{"shares.read.all", "shares.update.all", "shares.revoke.all", "shares.settings.manage"}, dave.userID)
	planted.refused(404, "not_found", "GET", address, nil)
	planted.refused(403, "permission_denied", "DELETE", address, nil)
	planted.refused(403, "session_required", "PATCH", owner.settings(true), object{"max_expires_in_seconds": 0})

	narrow := with(ada, "object:read", "shares.read.own", "shares.update.own", "shares.revoke.own")
	narrow.refused(404, "not_found", "GET", address, nil)
	narrow.refused(404, "not_found", "PATCH", address, object{"max_downloads": 1})
	narrow.refused(404, "not_found", "DELETE", address, nil)
	with(ada, "object:read", "shares.read.all", "shares.update.own", "shares.revoke.own").refused(403, "permission_denied", "PATCH", address, object{"max_downloads": 1}).mentions("shares.update.all")
	wide := with(ada, "object:read", "shares.read.all", "shares.update.all", "shares.revoke.all")
	wide.want(200, "PATCH", address, object{"max_downloads": 7})
	owner.want(200, "PATCH", "/orgs/"+owner.org+"/members/"+ada.userID, object{"role_id": owner.role("developer")})
	wide.refused(403, "permission_denied", "GET", address, nil)
	wide.refused(403, "permission_denied", "DELETE", address, nil)

	in.exec(`INSERT INTO roles (organization_id, key, name, permissions) VALUES ($1, 'linker', 'Linker', $2)`, owner.org,
		[]string{"org:read", "project:read", "bucket:read", "object:read", "api_key:read", "api_key:create", "shares.create", "shares.read.own"})
	owner.want(200, "PATCH", "/orgs/"+owner.org+"/members/"+ada.userID, object{"role_id": owner.role("linker")})
	ada.want(201, "POST", owner.sharing(""), object{"bucket_id": owner.bucket, "key": "a.txt"})
	stored := in.fingerprint(owner.org)["objects"]
	uploader := in.keyClient(strings.TrimPrefix(ada.want(201, "POST", owner.at("/sharex-config"), object{"name": "Desk", "expires_at": nil}).str("Headers.Authorization"), "Bearer "))
	for _, who := range []*client{ada.client, uploader} {
		who.refused(403, "permission_denied", "POST", owner.at("/shares"), "text").mentions("object:write")
	}
	if in.fingerprint(owner.org)["objects"] != stored {
		t.Error("someone who may not write stored a file")
	}
}
