package httpapi_test

import (
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

var signs = authz.Set{authz.ObjectRead, authz.ObjectWrite, authz.SharesCreate}

func (tn tenant) signedBy(who *client, method string, seconds int) (link string, ends time.Time) {
	tn.in.t.Helper()
	r := who.want(200, "POST", tn.at("/presign"), object{"method": method, "key": "a.txt", "expires_in_seconds": seconds})
	ends, err := time.Parse(time.RFC3339, r.str("expires_at"))
	if err != nil {
		tn.in.t.Fatal(err)
	}
	return r.str("url"), ends
}

func TestASignedURLStopsWithTheKeyThatMadeIt(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "private text")
	visitor := in.visitor()
	const week = 7 * 24 * 3600
	works := func(name, read, write string) {
		t.Helper()
		if got := visitor.send("GET", read, nil); got.StatusCode != 200 || string(got.body) != "private text" {
			t.Errorf("%s: GET = %d %s", name, got.StatusCode, got.body)
		}
		if got := visitor.send("PUT", write, "private text"); got.StatusCode != 200 {
			t.Errorf("%s: PUT = %d %s", name, got.StatusCode, got.body)
		}
	}
	stopped := func(name, read, write string) {
		t.Helper()
		for method, link := range map[string]string{"GET": read, "HEAD": read, "PUT": write} {
			r := visitor.send(method, link, map[string]any{"PUT": "defaced"}[method])
			if r.StatusCode != 403 || method != "HEAD" && r.str("code") != "signature_revoked" {
				t.Errorf("%s: %s = %d %s", name, method, r.StatusCode, r.body)
			}
		}
		if page := visitor.send("GET", read, nil, browser); page.StatusCode != 403 || !strings.Contains(string(page.body), "This link no longer works") {
			t.Errorf("%s: a browser gets %d %s", name, page.StatusCode, page.body)
		}
	}

	accounts, access := owner.within("/service-accounts/"), owner.within("/projects/app/access/")
	member := owner.role("project-member")
	for name, r := range map[string]struct {
		stop, start func(account, key, entry string)
	}{
		"revoked": {stop: func(account, key, _ string) { owner.want(204, "DELETE", accounts+account+"/keys/"+key, nil) }},
		"ended": {stop: func(_, key, _ string) {
			in.exec(`UPDATE api_keys SET expires_at = now() WHERE id = $1`, key)
		}},
		"rotated": {stop: func(account, key, _ string) {
			owner.want(200, "POST", accounts+account+"/keys/"+key+"/rotate", object{"grace_period_seconds": 0})
		}},
		"rotated, and the overlap ended": {stop: func(account, key, _ string) {
			owner.want(200, "POST", accounts+account+"/keys/"+key+"/rotate", object{"grace_period_seconds": 60})
			in.exec(`UPDATE api_keys SET previous_expires_at = now() WHERE id = $1`, key)
		}},
		"disabled": {
			stop:  func(account, _, _ string) { owner.want(200, "POST", accounts+account+"/disable", nil) },
			start: func(account, _, _ string) { owner.want(200, "POST", accounts+account+"/enable", nil) },
		},
		"deleted":        {stop: func(account, _, _ string) { owner.want(204, "DELETE", accounts+account, nil) }},
		"without access": {stop: func(_, _, entry string) { owner.want(204, "DELETE", access+entry, nil) }},
		"with a smaller role": {
			stop: func(_, _, entry string) {
				owner.want(200, "PATCH", access+entry, object{"role_id": owner.customRole("Lister", authz.ProjectRead, authz.BucketRead)})
			},
			start: func(_, _, entry string) {
				owner.want(200, "PATCH", access+entry, object{"role_id": owner.role("developer")})
			},
		},
	} {
		account := owner.serviceAccount(name, member)
		entry := owner.give("service_account", account, owner.role("developer"))
		key, token := owner.serviceKey(account, signs, nil)
		robot := in.keyClient(token)
		read, _ := owner.signedBy(robot, "GET", week)
		write, _ := owner.signedBy(robot, "PUT", week)
		works(name+", before", read, write)
		r.stop(account, key, entry)
		stopped(name, read, write)
		if r.start != nil {
			r.start(account, key, entry)
			works(name+", and back", read, write)
		}
	}

	dave := owner.colleague("dave", "developer")
	_, token := dave.key(signs, nil)
	read, _ := owner.signedBy(in.keyClient(token), "GET", week)
	write, _ := owner.signedBy(in.keyClient(token), "PUT", week)
	own, _ := owner.signedBy(dave.client, "GET", week)
	works("key of a person", read, write)
	in.exec(`UPDATE users SET disabled_at = now() WHERE id = $1`, dave.userID)
	stopped("key of a disabled person", read, write)
	in.exec(`UPDATE users SET disabled_at = NULL WHERE id = $1`, dave.userID)
	works("key of a person who is back", read, write)
	owner.want(200, "PATCH", owner.within("/members/"+dave.userID), object{"role_id": owner.customRole("Uploader", authz.ProjectRead, authz.BucketRead, authz.ObjectRead, authz.ObjectWrite)})
	visitor.refused(403, "signature_revoked", "GET", read, nil)
	visitor.want(200, "PUT", write, "private text")
	owner.want(204, "DELETE", owner.within("/members/"+dave.userID), nil)
	stopped("key of someone who left", read, write)
	if got := visitor.want(200, "GET", own, nil); string(got.body) != "private text" {
		t.Errorf("a URL made with a session = %s", got.body)
	}
}

func TestASignedURLNeverOutlivesItsKey(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "private text")
	account, end := owner.serviceAccount("ci", owner.role("developer")), time.Now().Add(time.Hour)
	key, token := owner.serviceKey(account, signs, object{"expires_at": end})
	robot := in.keyClient(token)
	soon := func(ends, limit time.Time) bool { return !ends.After(limit) && ends.After(limit.Add(-5*time.Second)) }
	for _, method := range []string{"GET", "PUT"} {
		if _, ends := owner.signedBy(robot, method, 604800); !soon(ends, end) {
			t.Errorf("a %s URL ends at %s, its key at %s", method, ends, end)
		}
		if _, ends := owner.signedBy(robot, method, 60); !soon(ends, time.Now().Add(time.Minute)) {
			t.Errorf("a short %s URL ends at %s", method, ends)
		}
	}
	overlap := time.Now().Add(10 * time.Minute)
	next := in.keyClient(owner.want(200, "POST", owner.within("/service-accounts/"+account+"/keys/"+key+"/rotate"),
		object{"grace_period_seconds": 600, "expires_at": time.Now().Add(48 * time.Hour)}).str("token"))
	if _, ends := owner.signedBy(robot, "GET", 604800); !soon(ends, overlap.Add(2*time.Second)) {
		t.Errorf("a URL made with the old secret ends at %s, the old secret at %s", ends, overlap)
	}
	if _, ends := owner.signedBy(next, "GET", 604800); !soon(ends, time.Now().Add(48*time.Hour)) {
		t.Errorf("a URL made with the new secret ends at %s", ends)
	}
	_, forever := owner.key(signs, nil)
	if _, ends := owner.signedBy(in.keyClient(forever), "GET", 604800); !soon(ends, time.Now().Add(7*24*time.Hour)) {
		t.Errorf("a URL of a key without an end stops at %s", ends)
	}

	link, _ := owner.signedBy(next, "GET", 600)
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := owner.signedBy(in.keyClient(forever), "GET", 600)
	theirs, err := url.Parse(other)
	if err != nil {
		t.Fatal(err)
	}
	visitor := in.visitor()
	for name, signer := range map[string]string{"no key": "", "another key": theirs.Query().Get("signer")} {
		q := parsed.Query()
		q.Set("signer", signer)
		if signer == "" {
			q.Del("signer")
		}
		forged := *parsed
		forged.RawQuery = q.Encode()
		visitor.refused(403, "signature_invalid", "GET", forged.String(), nil)
		if t.Failed() {
			t.Log(name)
		}
	}
	visitor.want(200, "GET", link, nil)
}

func TestTheAuditLogNamesTheKeyBehindASignedUpload(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	account := owner.serviceAccount("ci", owner.role("developer"))
	key, first := owner.serviceKey(account, signs, nil)
	mine, own := owner.key(signs, nil)
	second := owner.want(200, "POST", owner.within("/service-accounts/"+account+"/keys/"+key+"/rotate"), object{"grace_period_seconds": 600}).str("token")
	upload := func(who *client) (event response, signer string) {
		t.Helper()
		link, _ := owner.signedBy(who, "PUT", 600)
		parsed, err := url.Parse(link)
		if err != nil {
			t.Fatal(err)
		}
		if r := in.visitor().send("PUT", link, "text"); r.StatusCode >= 300 {
			t.Fatalf("PUT = %d %s", r.StatusCode, r.body)
		}
		event = owner.want(200, "GET", owner.within("/audit-events?action=object.upload&limit=1"), nil)
		if event.str("data.0.actor.type") != "signed_url" {
			t.Errorf("actor = %s", event.body)
		}
		return event, parsed.Query().Get("signer")
	}
	for token, id := range map[string]string{first: key, second: key, own: mine} {
		event, signer := upload(in.keyClient(token))
		secret, signed := strings.CutPrefix(token, signer+"_")
		if !signed || strings.Contains(string(event.body), secret) {
			t.Errorf("the event shows the secret of %s: %s", signer, event.body)
		}
		want := map[string]any{"id": id, "name": in.text(`SELECT name FROM api_keys WHERE id = $1`, id), "prefix": signer}
		if got := event.value("data.0.metadata.used_key"); !reflect.DeepEqual(got, want) {
			t.Errorf("key = %v, want %v", got, want)
		}
	}
	if event, _ := upload(owner.client); strings.Contains(string(event.body), "used_key") {
		t.Errorf("a URL made with a session names a key: %s", event.body)
	}
}

func TestASignedURLCountsAsUseOfItsKey(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", "text")
	key, token := owner.serviceKey(owner.serviceAccount("ci", owner.role("developer")), signs, nil)
	owner.key(signs, nil)
	used := func() string {
		t.Helper()
		return in.text(`SELECT coalesce(last_used_at::text, 'never') FROM api_keys WHERE id = $1`, key)
	}
	read, _ := owner.signedBy(in.keyClient(token), "GET", 600)
	write, _ := owner.signedBy(in.keyClient(token), "PUT", 600)
	for method, link := range map[string]string{"GET": read, "HEAD": read, "PUT": write} {
		for name, r := range map[string]struct {
			before, link string
			counts       bool
		}{
			"the first use":       {"NULL", link, true},
			"after two minutes":   {"now() - interval '2 minutes'", link, true},
			"after half a minute": {"now() - interval '30 seconds'", link, false},
			"a forged signature":  {"NULL", link + "0", false},
		} {
			in.exec(`UPDATE api_keys SET last_used_at = `+r.before+` WHERE id = $1`, key)
			before := used()
			in.visitor().send(method, r.link, map[string]any{"PUT": "text"}[method])
			if after := used(); (after != before) != r.counts {
				t.Errorf("%s, %s: last used %s, and before %s", method, name, after, before)
			}
		}
	}
	if n := in.count(`SELECT count(*) FROM api_keys WHERE id <> $1 AND last_used_at IS NOT NULL`, key); n != 0 {
		t.Error("another key counts as used")
	}
}
