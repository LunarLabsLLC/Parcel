package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

func TestShareLinksFollowTheRulesOfTheirBucket(t *testing.T) {
	t.Parallel()
	away := storageElsewhere(t)
	in := start(t, trusting(away.source["endpoint"]))
	admin := in.firstAccount()
	away.put("a.txt", "members only")
	owner := in.tenant("olive").attachTo(away.source)
	owner.allow(true, true)
	owner.synced("ready", 1)
	stored, links := in.storedFiles(), in.count(`SELECT count(*) FROM share_links`)
	for _, options := range []string{"", "&visibility=members"} {
		owner.refused(409, "bucket_read_only", "POST", owner.at("/shares?filename=b.txt"+options), "x")
	}
	owner.refused(409, "bucket_read_only", "POST", owner.at("/sharex-config"), object{"name": "Desk", "expires_at": nil})
	if in.storedFiles() != stored || in.count(`SELECT count(*) FROM share_links`) != links {
		t.Error("an upload into an attached bucket left a file or a link")
	}

	owner.publish()
	visitor, signed := in.visitor(), owner.presign(nil).str("url")
	direct := owner.s3(authz.S3Scopes, nil, nil)
	l, asked := owner.link("a.txt", nil), object{"bucket_id": owner.bucket, "key": "a.txt"}
	reach := func(want string) {
		t.Helper()
		if r := owner.want(200, "GET", owner.sharing("/"+l.id), nil); r.str("reach") != want {
			t.Errorf("reach = %s, want %s", r.str("reach"), want)
		}
		if r := owner.want(200, "GET", owner.sharing(""), nil); r.str("data.0.reach") != want {
			t.Errorf("reach in the list = %s, want %s", r.str("data.0.reach"), want)
		}
		for _, filter := range []string{"open", "members_only", "under_review", "sharing_closed", "ended"} {
			if r := owner.want(200, "GET", owner.sharing("?reach="+filter), nil); (len(r.items("data", "id")) == 1) != (filter == want) {
				t.Errorf("reach=%s while the reach is %s = %s", filter, want, r.body)
			}
		}
	}
	seen := func(shareable bool) {
		t.Helper()
		list := owner.want(200, "GET", "/orgs/"+owner.org+"/projects/"+owner.project+"/buckets?limit=1", nil)
		if list.value("data.0.attachment.shareable") != shareable || (list.value("data.0.public_base_url") != nil) != shareable {
			t.Errorf("the list of buckets = %s, want shareable %v", list.body, shareable)
		}
		if r := admin.want(200, "GET", moderated+"/cases", nil); (r.str("data.0.reach.signed_links") != "blocked") != shareable {
			t.Errorf("the case = %s, want shareable %v", r.body, shareable)
		}
		counted := 0.0
		if shareable {
			counted = 1
		}
		if r := admin.want(200, "GET", moderated+"/summary", nil); r.value("public_buckets") != counted {
			t.Errorf("the summary = %s, want %v public buckets", r.body, counted)
		}
	}
	in.report(l.url, "copyright")
	served := func() {
		t.Helper()
		for _, address := range l.addresses() {
			visitor.want(200, "GET", address, nil)
		}
		visitor.want(200, "GET", signed, nil)
		if r := direct.sign(presigned, "GET", "/elsewhere/a.txt", ""); r.StatusCode != 200 {
			t.Errorf("presigned S3 GET = %d %s", r.StatusCode, r.body)
		}
		if r := direct.sign(presigned, "PUT", "/files/copy.txt", "", "X-Amz-Copy-Source: /elsewhere/a.txt"); r.StatusCode != 200 {
			t.Errorf("presigned S3 copy = %d %s", r.StatusCode, r.body)
		}
		visitor.want(200, "GET", owner.want(200, "GET", owner.at(""), nil).str("public_base_url")+"a.txt", nil)
		reach("open")
		seen(true)
	}
	served()

	trust := func(trusted bool) func() {
		return func() { in.exec(`UPDATE bucket_attachments SET trusted = $1`, trusted) }
	}
	allow := func(ofBucket bool, value any) func() { return func() { owner.allow(ofBucket, value) } }
	key := in.keyClient(second(owner.key([]string{"shares.create", "object:read"}, nil)))
	for _, closing := range []struct {
		code       string
		end, renew func()
	}{
		{"attachment_not_trusted", trust(false), trust(true)},
		{"attachment_sharing_off", allow(true, false), allow(true, true)},
		{"attachment_sharing_off", allow(true, nil), allow(false, true)},
		{"attachment_sharing_off", allow(true, false), allow(true, nil)},
	} {
		closing.end()
		owner.refused(403, closing.code, "POST", owner.sharing(""), asked)
		key.refused(403, closing.code, "POST", owner.sharing(""), asked)
		if r := direct.sign(presigned, "GET", "/elsewhere/a.txt", ""); r.StatusCode != 403 || strings.Contains(string(r.body), "members only") {
			t.Errorf("presigned S3 GET = %d %s", r.StatusCode, r.body)
		}
		direct.refusedS3(403, "AccessDenied", presigned, "PUT", "/files/copy.txt", "", "X-Amz-Copy-Source: /elsewhere/a.txt")
		unknown := visitor.refused(404, "not_found", "GET", contentOrigin+"/s/aaaaaaaaaaaaaaaa", nil)
		before := in.count(`SELECT downloads FROM share_links WHERE id = $1`, l.id)
		for _, address := range append(l.addresses(), signed, owner.publicURL("a.txt")) {
			if r := visitor.refused(404, "not_found", "GET", address, nil); r.str("detail") != unknown.str("detail") {
				t.Errorf("%s tells why: %s", address, r.body)
			}
			if r := visitor.send("HEAD", address, nil); r.StatusCode != 404 || r.Header.Get("ETag") != "" {
				t.Errorf("HEAD %s = %d %v", address, r.StatusCode, r.Header)
			}
			if r := visitor.want(404, "GET", address, nil, browser); strings.Contains(string(r.body), "members only") || strings.Contains(string(r.body), "a.txt") {
				t.Errorf("the page of %s shows the file: %s", address, r.body)
			}
		}
		if after := in.count(`SELECT downloads FROM share_links WHERE id = $1`, l.id); after != before {
			t.Errorf("refused downloads were counted: %d, then %d", before, after)
		}
		reach("members_only")
		seen(false)
		if r := owner.want(200, "GET", owner.at(""), nil); r.value("public_base_url") != nil || r.str("visibility") != "public" || r.value("attachment.shareable") != false {
			t.Errorf("a public bucket that cannot be shared = %s", r.body)
		}
		if r := owner.want(200, "GET", owner.at("/dependents"), nil); r.value("share_links") != 1.0 {
			t.Errorf("a link that can work again is not counted: %s", r.body)
		}

		closing.renew()
		served()
	}

	owner.set(false, object{"require_revocable_links": true})
	visitor.refused(403, "presigned_links_off", "GET", signed, nil)
	if r := direct.sign(presigned, "GET", "/elsewhere/a.txt", ""); r.StatusCode != 403 || !strings.Contains(string(r.body), "revoked one by one") {
		t.Errorf("presigned S3 GET = %d %s", r.StatusCode, r.body)
	}
	visitor.want(200, "GET", l.url+"/raw", nil)
	reach("open")

	away.put("a.txt", "a newer version")
	owner.synced("ready", 1)
	if r := visitor.want(200, "GET", l.url+"/raw", nil); string(r.body) != "a newer version" {
		t.Errorf("the link does not follow a change in the other storage: %q", r.body)
	}
	if _, err := away.DeleteObject(t.Context(), &s3.DeleteObjectInput{Bucket: &away.bucket, Key: away.key("a.txt")}); err != nil {
		t.Fatal(err)
	}
	owner.synced("ready", 0)
	away.put("a.txt", "another file")
	owner.synced("ready", 1)
	visitor.refused(404, "not_found", "GET", l.url+"/raw", nil)
	reach("ended")
}

func TestAnOutageEndsNoShareLink(t *testing.T) {
	t.Parallel()
	files, source := newShelf(t, "content", "a.txt")
	in := start(t, trusting(source["endpoint"]))
	in.firstAccount()
	owner := in.tenant("olive").attachTo(source)
	owner.allow(false, true)
	owner.synced("ready", 1)
	visitor := in.visitor()
	limited, open := owner.link("a.txt", object{"max_downloads": 1}), owner.link("a.txt", nil)

	files.breakDown(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	for _, l := range []link{limited, open} {
		visitor.refused(502, "attachment_unavailable", "GET", l.url+"/raw", nil)
	}
	in.sync()
	visitor.refused(502, "attachment_unavailable", "GET", limited.url+"/raw", nil)
	for _, l := range []link{limited, open} {
		if r := owner.want(200, "GET", owner.sharing("/"+l.id), nil); r.str("status") != "active" || r.str("reach") != "open" || r.value("downloads") != 0.0 {
			t.Errorf("a link during the outage = %s", r.body)
		}
	}

	files.breakDown(nil)
	for _, l := range []link{limited, open} {
		if r := visitor.want(200, "GET", l.url+"/raw", nil); string(r.body) != "content" {
			t.Errorf("a link after the outage serves %q", r.body)
		}
	}
	visitor.refused(410, "share_limit_reached", "GET", limited.url+"/raw", nil)
}

func TestDependentsOfABucket(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a.txt", harmless)
	keys := "/orgs/" + owner.org + "/api-keys"
	for range 2 {
		owner.link("a.txt", nil)
		owner.want(201, "POST", keys, object{"name": "bucket", "scopes": []string{"shares.create"}, "bucket_id": owner.bucket, "expires_at": nil})
	}
	owner.key([]string{"object:read"}, nil)
	owner.s3(authz.S3Scopes, nil, owner.bucket)
	for _, ended := range []string{"revoked_at = now()", "expires_at = now() - interval '1 second'", "max_downloads = 1, downloads = 1", "object_id = NULL"} {
		in.exec(`UPDATE share_links SET `+ended+` WHERE id = $1`, owner.link("a.txt", nil).id)
	}
	in.exec(`UPDATE api_keys SET revoked_at = now() WHERE id = (SELECT min(id::text)::uuid FROM api_keys WHERE bucket_id IS NOT NULL)`)
	r := owner.want(200, "GET", owner.at("/dependents"), nil)
	if r.value("s3_keys") != 1.0 || r.value("api_keys") != 1.0 || r.value("share_links") != 2.0 {
		t.Errorf("dependents = %s, want 1 S3 key, 1 API key and 2 links", r.body)
	}
}
