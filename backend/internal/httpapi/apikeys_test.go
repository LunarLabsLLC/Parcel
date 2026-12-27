package httpapi_test

import (
	"strings"
	"testing"
	"time"
)

func TestAPIKeyLifecycle(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	keys := "/orgs/" + owner.org + "/api-keys"
	id, token := owner.key([]string{"object:read", "bucket:read"}, nil)
	if !strings.HasPrefix(token, "pcl_") {
		t.Errorf("token = %s", token)
	}
	list := owner.want(200, "GET", keys, nil)
	if !strings.HasPrefix(token, list.str("data.0.prefix")) || strings.Contains(string(list.body), token) {
		t.Errorf("list = %s", list.body)
	}
	if in.count(`SELECT count(*) FROM api_keys WHERE secret_hash = $1`, []byte(token)) != 0 || strings.Contains(in.logs.String(), token) {
		t.Error("the token is stored or logged in the clear")
	}
	key := in.keyClient(token)
	key.want(200, "GET", owner.at(""), nil)
	if with := key.want(200, "GET", "/me", nil).str("authenticated_with"); with != "api_key" {
		t.Errorf("authenticated_with = %s", with)
	}
	if owner.want(200, "GET", keys, nil).value("data.0.last_used_at") == nil {
		t.Error("last_used_at was not recorded")
	}

	rotated := owner.want(200, "POST", keys+"/"+id+"/rotate", object{"grace_period_seconds": 3600}).str("token")
	key.want(200, "GET", owner.at(""), nil)
	in.keyClient(rotated).want(200, "GET", owner.at(""), nil)
	in.exec(`UPDATE api_keys SET previous_expires_at = now() - interval '1 second'`)
	key.refused(401, "invalid_api_key", "GET", owner.at(""), nil)

	again := owner.want(200, "POST", keys+"/"+id+"/rotate", object{"grace_period_seconds": 0}).str("token")
	in.keyClient(rotated).refused(401, "invalid_api_key", "GET", owner.at(""), nil)
	in.keyClient(again).want(200, "GET", owner.at(""), nil)
	in.keyClient(again+"A").refused(401, "invalid_api_key", "GET", owner.at(""), nil)

	owner.want(204, "DELETE", keys+"/"+id, nil)
	owner.want(204, "DELETE", keys+"/"+id, nil)
	in.keyClient(again).refused(401, "invalid_api_key", "GET", owner.at(""), nil)
	owner.refused(409, "api_key_revoked", "POST", keys+"/"+id+"/rotate", object{"grace_period_seconds": 0})
}

func TestAPIKeyLimits(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	keys := "/orgs/" + owner.org + "/api-keys"
	developer := tenant{client: owner.join("dave", "developer"), org: owner.org, project: owner.project, bucket: owner.bucket}
	past, soon := time.Now().Add(-time.Minute), time.Now().Add(time.Hour)
	for name, body := range map[string]object{
		"no scopes":        {"name": "x", "scopes": []string{}, "expires_at": nil},
		"unknown scope":    {"name": "x", "scopes": []string{"everything"}, "expires_at": nil},
		"session scope":    {"name": "x", "scopes": []string{"member:manage"}, "expires_at": nil},
		"scope beyond own": {"name": "x", "scopes": []string{"bucket:delete"}, "expires_at": nil},
		"repeated scope":   {"name": "x", "scopes": []string{"org:read", "org:read"}, "expires_at": nil},
		"past expiry":      {"name": "x", "scopes": []string{"org:read"}, "expires_at": past},
		"missing expiry":   {"name": "x", "scopes": []string{"org:read"}},
	} {
		if r := developer.send("POST", keys, body); r.StatusCode != 422 {
			t.Errorf("%s = %d: %s", name, r.StatusCode, r.body)
		}
	}
	created := developer.want(201, "POST", keys, object{"name": "ci", "scopes": []string{"object:read", "object:write"}, "expires_at": soon})
	id, key := created.str("api_key.id"), in.keyClient(created.str("token"))
	key.want(201, "PUT", owner.at("/objects/content?key=a.txt"), "a")

	owner.refused(403, "not_key_creator", "POST", keys+"/"+id+"/rotate", object{"grace_period_seconds": 0})
	ownersKey, _ := owner.key([]string{"org:read"}, nil)
	developer.refused(403, "permission_denied", "DELETE", keys+"/"+ownersKey, nil)

	owner.want(200, "PATCH", "/orgs/"+owner.org+"/members/"+developer.userID, object{"role_id": owner.role("viewer")})
	key.refused(403, "permission_denied", "PUT", owner.at("/objects/content?key=b.txt"), "b")
	key.want(200, "GET", owner.at("/objects/content?key=a.txt"), nil)

	in.exec(`UPDATE api_keys SET expires_at = now() - interval '1 second' WHERE id = $1`, id)
	key.refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)
	in.exec(`UPDATE api_keys SET expires_at = NULL WHERE id = $1`, id)
	key.want(200, "GET", owner.at("/objects"), nil)
	owner.want(204, "DELETE", "/orgs/"+owner.org+"/members/"+developer.userID, nil)
	key.refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)
	owner.want(201, "POST", "/orgs/"+owner.org+"/invitations", object{"email": developer.email, "role_id": owner.role("developer")})
}

func TestIdempotencyKeys(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	projects, keys := "/orgs/"+owner.org+"/projects", "/orgs/"+owner.org+"/api-keys"
	body := object{"name": "Web", "slug": "web"}
	first := owner.want(201, "POST", projects, body, "Idempotency-Key: create-web-1")
	second := owner.want(201, "POST", projects, body, "Idempotency-Key: create-web-1")
	if string(first.body) != string(second.body) || second.Header.Get("Idempotency-Replayed") != "true" || first.Header.Get("Idempotency-Replayed") != "" {
		t.Errorf("replay = %s %s", second.Header, second.body)
	}
	owner.refused(422, "idempotency_key_reused", "POST", projects, object{"name": "Other", "slug": "other"}, "Idempotency-Key: create-web-1")
	owner.refused(422, "validation_failed", "POST", projects, body, "Idempotency-Key: short")

	owner.refused(409, "slug_taken", "POST", projects, body, "Idempotency-Key: create-web-2")
	in.exec(`DELETE FROM projects WHERE slug = 'web'`)
	owner.want(201, "POST", projects, body, "Idempotency-Key: create-web-2")

	bob := owner.join("bob", "developer")
	bob.want(201, "POST", projects, object{"name": "Bob", "slug": "bob"}, "Idempotency-Key: create-web-1")

	request := object{"name": "ci", "scopes": []string{"org:read"}, "expires_at": nil}
	token := owner.want(201, "POST", keys, request, "Idempotency-Key: create-key-1").str("token")
	owner.refused(409, "idempotency_secret_not_replayable", "POST", keys, request, "Idempotency-Key: create-key-1")
	if n := in.count(`SELECT count(*) FROM idempotency_keys WHERE position($1::bytea in response_body) > 0`, []byte(token)); n != 0 {
		t.Error("a stored response holds an API key token")
	}
	if n := in.count(`SELECT count(*) FROM api_keys`); n != 1 {
		t.Errorf("%d keys were created", n)
	}
	in.exec(`UPDATE idempotency_keys SET created_at = now() - interval '25 hours'`)
	in.app.Maintain(t.Context())
	if n := in.count(`SELECT count(*) FROM idempotency_keys`); n != 0 {
		t.Errorf("%d expired keys are still stored", n)
	}
}
