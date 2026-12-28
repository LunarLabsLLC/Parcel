package httpapi_test

import (
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func TestANewRotationEndsTheOldSecretBeforeIt(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("Deploys", owner.role("developer"))
	accounts := owner.within("/service-accounts/" + account)
	week := object{"grace_period_seconds": 604800}

	mine, first := owner.key([]string{"object:read"}, nil)
	theirs, second := owner.serviceKey(account, authz.Set{authz.ObjectRead}, nil)
	for path, token := range map[string]string{owner.within("/api-keys/" + mine): first, accounts + "/keys/" + theirs: second} {
		tokens := []string{token}
		for range 2 {
			tokens = append(tokens, owner.want(200, "POST", path+"/rotate", week).str("token"))
		}
		in.keyClient(tokens[0]).refused(401, "invalid_api_key", "GET", owner.at("/objects"), nil)
		for _, token := range tokens[1:] {
			in.keyClient(token).want(200, "GET", owner.at("/objects"), nil)
		}
	}

	pairs := []s3Client{owner.serviceS3(account, authz.Set{authz.ObjectList}, nil)}
	for range 2 {
		pairs = append(pairs, created(in, owner.want(200, "POST", accounts+"/s3-keys/"+pairs[0].keyID+"/rotate", week)))
	}
	pairs[0].refusedS3(403, "InvalidAccessKeyId", signing{}, "GET", "/files", "")
	for _, pair := range pairs[1:] {
		pair.okS3("GET", "/files", "")
	}
}

func TestAKeyShowsWhenItsOldSecretEnds(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("Deploys", owner.role("developer"))
	accounts := owner.within("/service-accounts/" + account)
	owner.key([]string{"object:read"}, nil)
	owner.serviceKey(account, authz.Set{authz.ObjectRead}, nil)
	owner.serviceS3(account, authz.Set{authz.ObjectRead}, nil)
	owner.s3([]string{"object:read"}, nil, nil)
	if got := owner.want(200, "GET", owner.within("/s3-keys"), nil); got.value("data.0.previous_secret_expires_at") != nil {
		t.Errorf("a key of a person = %s", got.body)
	}

	for _, kind := range []struct {
		keys, table, field string
		ends               bool
	}{{owner.within("/api-keys"), "api_keys", "api_key", false}, {accounts + "/keys", "api_keys", "api_key", true}, {accounts + "/s3-keys", "s3_access_keys", "s3_key", true}} {
		listed := func() response {
			t.Helper()
			return owner.want(200, "GET", kind.keys, nil)
		}
		none := func(when string) {
			t.Helper()
			if got := listed(); got.value("data.0.previous_secret_expires_at") != nil {
				t.Errorf("%s: an old secret %s = %s", kind.keys, when, got.body)
			}
		}
		id := listed().str("data.0.id")
		rotate := func(in object, seconds int) {
			t.Helper()
			made := owner.want(200, "POST", kind.keys+"/"+id+"/rotate", in)
			if seconds == 0 {
				if made.value(kind.field+".previous_secret_expires_at") != nil {
					t.Errorf("rotated = %s", made.body)
				}
				none("without an overlap")
				return
			}
			made.lasts(kind.field+".previous_secret_expires_at", seconds)
			listed().lasts("data.0.previous_secret_expires_at", seconds)
		}
		none("before a rotation")
		rotate(object{"grace_period_seconds": 0}, 0)
		rotate(object{"grace_period_seconds": 7200}, 7200)
		rotate(object{"grace_period_seconds": 0}, 0)
		rotate(object{"grace_period_seconds": 7200}, 7200)
		if kind.ends {
			rotate(object{}, 24*3600)
			rotate(object{"grace_period_seconds": 7200, "expires_at": inDays(1.0 / 24)}, 3600)
			rotate(object{"grace_period_seconds": 7200, "expires_at": inDays(1)}, 3600)
		}
		in.exec(`UPDATE `+kind.table+` SET previous_expires_at = now() WHERE id = $1`, id)
		none("after the overlap")
		rotate(object{"grace_period_seconds": 7200}, 7200)
		owner.want(204, "DELETE", kind.keys+"/"+id, nil)
		none("of a revoked key")
	}
}
