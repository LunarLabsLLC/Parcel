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
