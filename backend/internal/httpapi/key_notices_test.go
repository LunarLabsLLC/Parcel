package httpapi_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func inDays(days float64) time.Time {
	return time.Now().Add(time.Duration(days * 24 * float64(time.Hour)))
}

func (in *instance) passes(days float64) {
	in.t.Helper()
	for _, table := range []string{"api_keys", "s3_access_keys"} {
		in.exec(fmt.Sprintf(`UPDATE %s SET created_at = created_at - d, expires_at = expires_at - d, previous_expires_at = previous_expires_at - d,
			next_notice_at = next_notice_at - d, noticed_at = noticed_at - d FROM (SELECT $1 * interval '1 day' AS d) x`, table), days)
	}
	in.exec(`UPDATE memberships SET key_notices_seen_at = key_notices_seen_at - $1 * interval '1 day'`, days)
	in.app.Maintain(in.t.Context())
	if logs := in.logs.String(); strings.Contains(logs, "maintenance task failed") {
		in.t.Fatal(logs)
	}
}

func TestKeysThatEndSoonGiveANotice(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner, stranger := in.tenant("olive"), in.tenant("mallory")
	ada, dave := owner.colleague("ada", "admin"), owner.colleague("dave", "developer")
	notices := owner.within("/key-notices")
	account := owner.serviceAccount("Deploys", owner.role("developer"))
	keys := owner.within("/service-accounts/" + account + "/keys/")
	s3Keys := owner.within("/service-accounts/" + account + "/s3-keys/")
	key, token := owner.serviceKey(account, authz.Set{authz.ObjectRead}, object{"expires_at": inDays(90)})
	s3Key := owner.serviceS3(account, authz.Set{authz.ObjectRead}, nil).keyID
	owner.key([]string{"object:read"}, nil)
	owner.want(201, "POST", owner.within("/api-keys"), object{"name": "mine", "scopes": []string{"object:read"}, "expires_at": inDays(20)})
	short, _ := owner.serviceKey(account, authz.Set{authz.ObjectRead}, object{"expires_at": inDays(10)})
	shortest, _ := owner.serviceKey(account, authz.Set{authz.ObjectRead}, object{"expires_at": inDays(2)})

	listed := func(c *client) []string {
		t.Helper()
		return c.want(200, "GET", notices, nil).items("data", "key.id")
	}
	given := func(want int) {
		t.Helper()
		if got := in.events("api_key.expires_soon") + in.events("s3_key.expires_soon"); got != want {
			t.Fatalf("%d notices were given, want %d", got, want)
		}
	}
	notice := func(action, id string) (days int) {
		t.Helper()
		var details struct {
			ServiceAccount struct{ ID, Name string } `json:"service_account"`
			Days           int                       `json:"notice_days"`
		}
		if in.event(action, id, &details); details.ServiceAccount.ID != account || details.ServiceAccount.Name != "Deploys" {
			t.Errorf("%s = %+v", action, details)
		}
		return details.Days
	}
	in.passes(6.9)
	given(0)
	in.passes(0.2)
	given(1)
	if days := notice("api_key.expires_soon", short); days != 3 {
		t.Errorf("notice for %d days, want 3", days)
	}
	in.passes(68.8)
	given(1)
	in.passes(0.2)
	given(3)
	if a, b := notice("api_key.expires_soon", key), notice("s3_key.expires_soon", s3Key); a != 14 || b != 14 {
		t.Errorf("notices for %d and %d days, want 14", a, b)
	}
	if actor := in.text(`SELECT DISTINCT actor_type || ' ' || actor_name FROM audit_events WHERE action LIKE '%.expires_soon'`); actor != "system Parcel" {
		t.Errorf("actor = %s", actor)
	}
	in.passes(0)
	given(3)

	first := owner.want(200, "GET", notices, nil)
	if got := first.items("data", "key.id"); len(got) != 2 || !slices.Contains(got, key) || !slices.Contains(got, s3Key) || slices.Contains(got, shortest) {
		t.Errorf("notices = %s", first.body)
	}
	kind := map[string]string{key: "api_key", s3Key: "s3_key"}
	for i := range 2 {
		at := fmt.Sprintf("data.%d.", i)
		if first.str(at+"kind") != kind[first.str(at+"key.id")] || first.str(at+"service_account.id") != account || first.value(at+"seen") != false {
			t.Errorf("notice = %s", first.body)
		}
	}
	page := owner.want(200, "GET", notices+"?limit=1", nil)
	rest := owner.want(200, "GET", notices+"?limit=1&cursor="+page.str("next_cursor"), nil)
	if got := append(page.items("data", "key.id"), rest.items("data", "key.id")...); !slices.Equal(got, first.items("data", "key.id")) {
		t.Errorf("pages = %v", got)
	}
	if got := listed(ada.client); len(got) != 2 {
		t.Errorf("an administrator reads %v", got)
	}
	dave.refused(403, "permission_denied", "GET", notices, nil)
	dave.refused(403, "permission_denied", "POST", notices+"/seen", object{"through": inDays(0)})
	in.keyClient(token).refused(403, "session_required", "GET", notices, nil)
	if got := stranger.want(200, "GET", stranger.within("/key-notices"), nil).items("data", "key.id"); len(got) != 0 {
		t.Errorf("another organization reads %v", got)
	}

	seen := func(c *client) string {
		t.Helper()
		var out []string
		unseen := 0.0
		list := c.want(200, "GET", notices, nil)
		for _, value := range list.value("data").([]any) {
			seen := value.(map[string]any)["seen"]
			if seen == false {
				unseen++
			}
			out = append(out, fmt.Sprint(seen))
		}
		if list.value("unseen") != unseen {
			t.Errorf("unseen = %v, want %v", list.value("unseen"), unseen)
		}
		return strings.Join(out, " ")
	}
	for _, r := range []response{first, page, rest} {
		if r.value("unseen") != 2.0 {
			t.Errorf("unseen = %v on a page, want 2", r.value("unseen"))
		}
	}
	owner.refused(422, "validation_failed", "POST", notices+"/seen", object{"through": "0001-01-01T00:00:00Z"}).refuses("through")
	owner.want(204, "POST", notices+"/seen", object{"through": inDays(-1)})
	if got := seen(owner.client); got != "false false" {
		t.Errorf("seen = %s", got)
	}
	stranger.rejoins(tenant{client: owner.client}, "admin")
	if got := owner.want(200, "GET", stranger.within("/key-notices"), nil); len(got.items("data", "key.id")) != 0 || got.value("unseen") != 0.0 {
		t.Errorf("notices of one organization show in another: %s", got.body)
	}
	owner.want(204, "POST", stranger.within("/key-notices/seen"), object{"through": first.str("data.0.noticed_at")})
	if got := seen(owner.client); got != "false false" {
		t.Errorf("seen = %s after a mark in another organization", got)
	}
	owner.want(204, "POST", notices+"/seen", object{"through": rest.str("data.0.noticed_at")})
	if got := seen(owner.client); got != "false true" {
		t.Errorf("seen = %s after a mark up to the older notice", got)
	}
	owner.want(204, "POST", notices+"/seen", object{"through": first.str("data.0.noticed_at")})
	owner.want(204, "POST", notices+"/seen", object{"through": inDays(-1)})
	if mine, theirs := seen(owner.client), seen(ada.client); mine != "true true" || theirs != "false false" {
		t.Errorf("seen = %s and %s", mine, theirs)
	}
	owner.want(204, "POST", notices+"/seen", object{"through": inDays(300)})

	owner.want(200, "POST", s3Keys+s3Key+"/rotate", object{})
	if got := listed(owner.client); !slices.Equal(got, []string{key}) {
		t.Errorf("notices after a rotation = %v", got)
	}
	owner.want(200, "POST", owner.within("/service-accounts/"+account+"/disable"), nil)
	if got := listed(owner.client); len(got) != 0 || seen(ada.client) != "" {
		t.Errorf("notices of a disabled account = %v", got)
	}
	in.passes(11.1)
	given(3)
	owner.want(200, "POST", owner.within("/service-accounts/"+account+"/enable"), nil)
	in.passes(0)
	given(4)
	if days := notice("api_key.expires_soon", key); days != 3 || seen(owner.client) != "false" {
		t.Errorf("second notice for %d days, seen %s", days, seen(owner.client))
	}
	owner.want(200, "POST", keys+key+"/rotate", object{"expires_at": inDays(3.5)})
	if got := listed(owner.client); len(got) != 0 {
		t.Errorf("notices after a rotation = %v", got)
	}
	in.passes(0.6)
	given(5)
	owner.want(204, "DELETE", keys+key, nil)
	if got := listed(owner.client); len(got) != 0 {
		t.Errorf("notices of a revoked key = %v", got)
	}
	owner.want(204, "DELETE", s3Keys+s3Key, nil)
	in.passes(70)
	given(5)

	owner.serviceKey(account, authz.Set{authz.ObjectRead}, object{"expires_at": inDays(4)})
	in.passes(1.5)
	given(6)
	in.passes(3)
	if got := listed(owner.client); len(got) != 0 {
		t.Errorf("notices of a key that ended = %v", got)
	}
	owner.serviceKey(account, authz.Set{authz.ObjectRead}, object{"expires_at": inDays(4)})
	in.passes(5)
	given(6)
}

func TestEveryKeyGetsOneNotice(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("Deploys", owner.role("developer"))
	owner.serviceKey(account, authz.Set{authz.ObjectRead}, nil)
	in.exec(`INSERT INTO api_keys (organization_id, service_account_id, name, prefix, secret_hash, scopes, expires_at, next_notice_at)
		SELECT organization_id, service_account_id, name, prefix || n, secret_hash, scopes, now() + interval '13 days', now() FROM api_keys, generate_series(1, 250) n`)
	var running sync.WaitGroup
	for range 4 {
		running.Go(func() { in.app.Maintain(t.Context()) })
	}
	running.Wait()
	if got := in.events("api_key.expires_soon"); got != 250 {
		t.Errorf("%d notices for 250 keys", got)
	}
	if n := in.count(`SELECT count(DISTINCT resource_id) FROM audit_events WHERE action = 'api_key.expires_soon'`); n != 250 {
		t.Errorf("%d keys have a notice, want 250", n)
	}
}
