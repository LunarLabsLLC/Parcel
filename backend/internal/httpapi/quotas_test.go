package httpapi_test

import (
	"fmt"
	"io"
	"maps"
	"strings"
	"sync"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/authz"
)

const outOfRoom = "This upload does not fit in the storage quota of the organization. Delete files, or ask the operator of this instance for more."

func quotaChange(from, to limits) object {
	return object{"quota_bytes": to.bytes, "quota_objects": to.files, "expected_quota_bytes": from.bytes, "expected_quota_objects": from.files}
}

type limits struct{ bytes, files any }

func (l limits) object() object { return object{"quota_bytes": l.bytes, "quota_objects": l.files} }

func (tn tenant) seen(place string, change object) object {
	tn.in.t.Helper()
	at, prefix := place, ""
	switch {
	case place == tn.within("/quota"):
		at, prefix = tn.within("/usage"), "total."
	case strings.HasSuffix(place, "/quota"):
		at = strings.TrimSuffix(place, "/quota") + "/usage"
	}
	current := tn.want(200, "GET", at, nil)
	seen := maps.Clone(change)
	for _, name := range []string{"quota_bytes", "quota_objects"} {
		if _, changes := change[name]; changes {
			seen["expected_"+name] = current.value(prefix + name)
		}
	}
	return seen
}

func (tn tenant) limitAt(place string, change object) response {
	tn.in.t.Helper()
	return tn.want(200, "PATCH", place, tn.seen(place, change))
}

func (tn tenant) limitOwn(change object) response {
	tn.in.t.Helper()
	return tn.limitAt(tn.within("/quota"), change)
}

func (tn tenant) limitProject(change object) response {
	tn.in.t.Helper()
	return tn.limitAt(tn.within("/projects/"+tn.project+"/quota"), change)
}

func (tn tenant) limitBucket(change object) response {
	tn.in.t.Helper()
	return tn.limitAt(tn.at(""), change)
}

func (c *client) limits(org string, from, to limits) response {
	c.in.t.Helper()
	return c.want(200, "PUT", "/admin/organizations/"+org+"/quota", quotaChange(from, to))
}

func (c *client) quota(org string, from, to any) response {
	c.in.t.Helper()
	return c.limits(org, limits{bytes: from}, limits{bytes: to})
}

func (tn tenant) file(key string) string { return tn.at("/objects/content?key=" + key) }

func (tn tenant) buckets(n int) []tenant {
	tn.in.t.Helper()
	places := make([]tenant, n)
	for i := range places {
		if places[i] = tn; i%2 == 1 {
			places[i].project = tn.want(201, "POST", tn.within("/projects"), object{"name": "Other", "slug": fmt.Sprintf("other-%d", i)}).str("id")
		}
		places[i].bucket = tn.want(201, "POST", tn.within("/projects/"+places[i].project+"/buckets"), object{"name": fmt.Sprintf("bucket-%d", i), "visibility": "private"}).str("id")
	}
	return places
}

func (tn tenant) siblings(n int) []tenant {
	tn.in.t.Helper()
	places := make([]tenant, n)
	for i := range places {
		places[i] = tn
		places[i].bucket = tn.want(201, "POST", tn.within("/projects/"+tn.project+"/buckets"), object{"name": fmt.Sprintf("sibling-%d", i), "visibility": "private"}).str("id")
	}
	return places
}

func (tn tenant) uses(used, reserved float64) {
	tn.in.t.Helper()
	var total response
	tn.in.eventually(fmt.Sprintf("%v bytes stored and %v reserved", used, reserved), func() bool {
		total = tn.want(200, "GET", tn.within("/usage"), nil)
		return total.value("total.used_bytes") == used && total.value("total.reserved_bytes") == reserved
	})
}

func (in *instance) addsUp() {
	in.t.Helper()
	if wrong := in.text(`
		SELECT coalesce(string_agg(format('%s: %s used, %s reserved, %s objects, %s uploads', b.name, b.used_bytes, b.reserved_bytes, b.object_count, b.reserved_objects), '; '), '') FROM buckets b
		WHERE b.used_bytes <> (SELECT coalesce(sum(size), 0) FROM objects WHERE bucket_id = b.id)
			OR b.object_count <> (SELECT count(*) FROM objects WHERE bucket_id = b.id)
			OR b.reserved_bytes <> (SELECT coalesce(sum(bytes), 0) FROM counted_parts WHERE upload_id IN (SELECT id FROM multipart_uploads WHERE bucket_id = b.id))
				+ (SELECT coalesce(sum(bytes), 0) FROM upload_reservations WHERE bucket_id = b.id)
			OR b.reserved_objects <> (SELECT count(*) FROM multipart_uploads WHERE bucket_id = b.id)
				+ (SELECT coalesce(sum(objects), 0) FROM upload_reservations WHERE bucket_id = b.id)`); wrong != "" {
		in.t.Errorf("wrong numbers: %s", wrong)
	}
	if wrong := in.text(`
		WITH waiting AS (
			SELECT organization_id, project_id, bucket_id, bytes FROM storage_cleanup c WHERE NOT EXISTS (SELECT 1 FROM upload_reservations r WHERE r.id = c.reservation_id)
			UNION ALL
			SELECT organization_id, project_id, bucket_id, size FROM moderation_cases WHERE status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL
		), kept AS (
			SELECT organization_id, project_id, id, deleting_bytes FROM buckets
			UNION ALL
			SELECT organization_id, project_id, id, deleting_bytes FROM deleted_buckets
		)
		SELECT coalesce(string_agg(format('%s: %s in the sum, %s in the rows', coalesce(k.id, w.bucket_id), k.deleting_bytes, w.bytes), '; '), '') FROM kept k
		FULL JOIN (SELECT organization_id, project_id, bucket_id, sum(bytes) AS bytes FROM waiting GROUP BY 1, 2, 3 HAVING sum(bytes) > 0) w
			ON w.bucket_id = k.id AND w.organization_id = k.organization_id AND w.project_id = k.project_id
		WHERE coalesce(k.deleting_bytes, 0) <> coalesce(w.bytes, 0) OR k.deleting_bytes = 0 AND NOT EXISTS (SELECT 1 FROM buckets b WHERE b.id = k.id)`); wrong != "" {
		in.t.Errorf("wrong sums of deleted files: %s", wrong)
	}
}

func (in *instance) adds() {
	in.t.Helper()
	in.addsUp()
	if waiting := in.count(`SELECT count(*) FROM storage_cleanup WHERE num_nulls(organization_id, project_id, bucket_id) > 0`); waiting != 0 {
		in.t.Errorf("%d files wait for the cleanup and belong to nobody", waiting)
	}
	if strings.Contains(in.logs.String(), `"level":"ERROR"`) {
		in.t.Error("the log has errors")
	}
}

func TestAnOrganizationQuotaHoldsAcrossBuckets(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner, neighbour := in.tenant("olive"), in.tenant("nora")
	places := owner.buckets(6)
	content := strings.Repeat("x", 300)
	owner.want(201, "PUT", owner.file("source"), content)
	admin.quota(owner.org, nil, 1300)
	s3Key := owner.s3(authz.S3Scopes, nil, nil)
	var wg sync.WaitGroup
	for i := range 40 {
		place := places[i%len(places)]
		wg.Go(func() {
			var answer response
			switch key := fmt.Sprint(i); i % 5 {
			case 0:
				answer = place.send("PUT", place.file(key), content)
			case 1:
				answer = place.send("PUT", place.file(key), io.MultiReader(strings.NewReader(content)))
			case 2:
				answer = place.send("POST", place.at("/shares?filename="+key), content)
			case 3:
				answer = s3Key.sign(signing{}, "PUT", fmt.Sprintf("/bucket-%d/%s", i%len(places), key), "", "X-Amz-Copy-Source: /files/source")
			case 4:
				upload := place.begin(key)
				if answer = place.send("PUT", upload+"/parts/1", content); answer.StatusCode == 200 {
					answer = place.send("POST", upload+"/complete", object{"parts": []object{{"number": 1, "checksum_sha256": answer.str("checksum_sha256")}}})
				}
			}
			if answer.StatusCode >= 300 && !strings.Contains(string(answer.body), outOfRoom) {
				t.Errorf("upload %d = %d %s", i, answer.StatusCode, answer.body)
			}
		})
	}
	wg.Wait()
	if stored := in.count(`SELECT sum(size) FROM objects`); stored != 1200 {
		t.Errorf("%d bytes are stored within a quota of 1300", stored)
	}
	owner.uses(1200, 0)
	in.adds()
	for _, place := range places {
		if r := place.refused(507, "organization_quota_exceeded", "PUT", place.file("more"), content); r.str("detail") != outOfRoom {
			t.Errorf("refusal = %s", r.body)
		}
	}
	neighbour.want(201, "PUT", neighbour.file("big"), strings.Repeat("x", 5000))
	places[0].want(201, "PUT", places[0].file("fits"), strings.Repeat("x", 100))
	places[1].refused(507, "organization_quota_exceeded", "PUT", places[1].file("byte"), "x")
	places[1].want(201, "PUT", places[1].file("empty"), "")
}

func TestUploadsUnderWayHoldTheirRoom(t *testing.T) {
	t.Parallel()
	elsewhere := func(owner tenant) tenant { return owner.buckets(2)[1] }
	for name, tc := range map[string]struct {
		limit func(admin *client, owner tenant)
		code  string
		other func(owner tenant) tenant
	}{
		"bucket":       {func(_ *client, owner tenant) { owner.limitBucket(object{"quota_bytes": 100_000}) }, "quota_exceeded", func(owner tenant) tenant { return owner }},
		"project":      {func(_ *client, owner tenant) { owner.limitProject(object{"quota_bytes": 100_000}) }, "project_quota_exceeded", func(owner tenant) tenant { return owner.siblings(1)[0] }},
		"its owners":   {func(_ *client, owner tenant) { owner.limitOwn(object{"quota_bytes": 100_000}) }, "organization_quota_exceeded", elsewhere},
		"organization": {func(admin *client, owner tenant) { admin.quota(owner.org, nil, 100_000) }, "organization_quota_exceeded", elsewhere},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			other := tc.other(owner)
			tc.limit(admin, owner)
			first := owner.hold(owner.file("first"), 40_000, 4096)
			owner.uses(0, 40_000)
			second := other.hold(other.file("second"), 40_000, 4096)
			owner.uses(0, 80_000)
			owner.refused(507, tc.code, "PUT", owner.file("third"), strings.Repeat("x", 40_000))
			owner.refused(507, tc.code, "PUT", owner.file("third"), io.MultiReader(strings.NewReader(strings.Repeat("x", 40_000))))
			owner.uses(0, 80_000)
			third := other.hold(other.file("third"), -1, 4096)
			owner.uses(0, 88_192)
			if r := third.finish(20_000); r.StatusCode != 507 || r.str("code") != tc.code {
				t.Errorf("a stream that outgrows the room = %d %s", r.StatusCode, r.body)
			}
			owner.uses(0, 80_000)
			third = other.hold(other.file("third"), -1, 4096)
			for i, held := range []sending{first, second} {
				if r := held.finish(40_000 - 4096); r.StatusCode != 201 {
					t.Errorf("upload %d = %d %s", i, r.StatusCode, r.body)
				}
			}
			if r := third.finish(20_000 - 4096); r.StatusCode != 201 {
				t.Errorf("a stream that fits = %d %s", r.StatusCode, r.body)
			}
			owner.uses(100_000, 0)
			in.sweep()
			if stored := in.storedBytes(); stored != 100_000 {
				t.Errorf("%d bytes on disk", stored)
			}
			in.adds()
		})
	}
}

func TestReplacingAFileNeedsRoomForBoth(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	key := owner.s3(authz.S3Scopes, nil, nil)
	admin.quota(owner.org, nil, 100_000)
	owner.want(201, "PUT", owner.file("a"), strings.Repeat("a", 60_000))
	first := owner.hold(owner.file("a"), 30_000, 4096)
	owner.uses(60_000, 30_000)
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("a"), strings.Repeat("b", 10_001))
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("a"), io.MultiReader(strings.NewReader(strings.Repeat("b", 10_001))))
	key.refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/a", strings.Repeat("b", 10_001))
	if r := first.finish(30_000 - 4096); r.StatusCode != 200 {
		t.Errorf("replacement = %d %s", r.StatusCode, r.body)
	}
	owner.uses(30_000, 0)
	in.sweep()
	key.okS3("PUT", "/files/a", strings.Repeat("c", 70_000))
	owner.uses(70_000, 0)
	in.sweep()

	upload := owner.begin("parts")
	part := owner.part(upload, 1, []byte(strings.Repeat("p", 15_000)))
	held := owner.hold(owner.file("held"), 5_000, 4096)
	owner.uses(70_000, 20_000)
	admin.quota(owner.org, 100_000, 50_000)
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("new"), "x")
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("a"), "x")
	owner.refused(507, "organization_quota_exceeded", "PUT", upload+"/parts/2", "x")
	key.refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/a", "x")
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{part}})
	if r := held.finish(5_000 - 4096); r.StatusCode != 201 {
		t.Errorf("an upload that had its room = %d %s", r.StatusCode, r.body)
	}
	owner.uses(90_000, 0)
	if got := owner.want(200, "GET", owner.file("a"), nil); len(got.body) != 70_000 {
		t.Errorf("%d bytes downloaded", len(got.body))
	}
	owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
	in.sweep()
	owner.want(201, "PUT", owner.file("new"), strings.Repeat("x", 30_000))
	in.adds()
}

func TestFailedUploadsGiveTheirRoomBack(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100_000)
	content := strings.Repeat("x", 90_000)
	owner.refused(422, "checksum_mismatch", "PUT", owner.file("a"), content, "X-Checksum-Sha256: "+sum("other"))
	owner.uses(0, 0)
	for _, length := range []int{90_000, -1} {
		broken := owner.hold(owner.file("a"), length, 70_000)
		in.eventually("the upload has its room", func() bool { return owner.reserved() >= 70_000 })
		_ = broken.body.CloseWithError(io.ErrUnexpectedEOF)
		<-broken.answer
		owner.uses(0, 0)
	}
	upload := owner.begin("parts")
	owner.part(upload, 1, []byte(content))
	owner.uses(0, 90_000)
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("a"), content)
	owner.want(204, "DELETE", upload, nil)
	owner.uses(0, 0)
	in.sweep()
	owner.part(owner.begin("forgotten"), 1, []byte(content))
	in.exec(`UPDATE multipart_uploads SET expires_at = now()`)
	in.sweep()
	in.sweep()
	owner.uses(0, 0)

	held := owner.hold(owner.file("a"), 90_000, 4096)
	late := owner.hold(owner.file("b"), 9_000, 4096)
	owner.uses(0, 99_000)
	in.exec(`UPDATE upload_reservations SET expires_at = now() WHERE bytes = 90000`)
	in.sweep()
	owner.uses(0, 9_000)
	in.exec(`UPDATE upload_reservations SET expires_at = now()`)
	in.sweep()
	owner.uses(0, 0)
	owner.want(201, "PUT", owner.file("c"), content)
	if r := held.finish(90_000 - 4096); r.StatusCode != 408 || r.str("code") != "upload_timeout" {
		t.Errorf("an upload that lost its room = %d %s", r.StatusCode, r.body)
	}
	owner.deleting(90_000)
	in.sweep()
	if r := late.finish(9_000 - 4096); r.StatusCode != 408 || r.str("code") != "upload_timeout" {
		t.Errorf("an upload that lost its room and still fits = %d %s", r.StatusCode, r.body)
	}
	in.sweep()
	owner.want(201, "PUT", owner.file("b"), content[:9_000])
	owner.uses(99_000, 0)

	other := owner.buckets(1)[0]
	gone := other.hold(other.file("a"), 1_000, 600)
	owner.uses(99_000, 1_000)
	owner.want(204, "DELETE", other.at(""), nil)
	if r := gone.finish(400); r.StatusCode != 404 {
		t.Errorf("an upload to a deleted bucket = %d %s", r.StatusCode, r.body)
	}
	owner.uses(99_000, 0)
	in.sweep()
	if stored := in.storedBytes(); stored != 99_000 {
		t.Errorf("%d bytes on disk", stored)
	}
	in.adds()
	in.exec(`ALTER TABLE objects ADD CONSTRAINT outage CHECK (size <> 7) NOT VALID`)
	owner.refused(500, "internal_error", "PUT", owner.file("seven"), "7 bytes")
	owner.uses(99_000, 0)
}

func TestARefusalNamesTheQuotaWithLessRoom(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	key := owner.s3(authz.S3Scopes, nil, nil)
	owner.want(201, "PUT", owner.file("source"), strings.Repeat("x", 60))
	upload := owner.begin("parts")
	content := strings.Repeat("x", 60)
	var organization any
	for _, tc := range []struct {
		bucket, organization any
		code, message        string
	}{
		{nil, 100, "organization_quota_exceeded", outOfRoom},
		{200, 100, "organization_quota_exceeded", outOfRoom},
		{100, 100, "quota_exceeded", "This upload does not fit in the storage quota of the bucket. Delete files, or ask an owner of the organization for more."},
		{100, 200, "quota_exceeded", "This upload does not fit in the storage quota of the bucket. Delete files, or ask an owner of the organization for more."},
		{100, nil, "quota_exceeded", "This upload does not fit in the storage quota of the bucket. Delete files, or ask an owner of the organization for more."},
	} {
		admin.quota(owner.org, organization, nil)
		owner.limitBucket(object{"quota_bytes": tc.bucket})
		admin.quota(owner.org, nil, tc.organization)
		organization = tc.organization
		for _, answer := range []response{
			owner.refused(507, tc.code, "PUT", owner.file("more"), content),
			owner.refused(507, tc.code, "PUT", owner.file("more"), io.MultiReader(strings.NewReader(content))),
			owner.refused(507, tc.code, "PUT", upload+"/parts/1", content),
			owner.refused(507, tc.code, "POST", owner.at("/shares?filename=more"), content),
			key.refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/more", content),
			key.refusedS3(403, "QuotaExceeded", presigned, "PUT", "/files/more", content),
			key.refusedS3(403, "QuotaExceeded", signing{}, "PUT", "/files/copy", "", "X-Amz-Copy-Source: /files/source"),
		} {
			if !strings.Contains(string(answer.body), tc.message) {
				t.Errorf("bucket %v and organization %v: %s", tc.bucket, tc.organization, answer.body)
			}
		}
	}
	in.adds()
}

func TestLocksOfQuotasDoNotBlockEachOther(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	places := owner.buckets(4)
	admin.quota(owner.org, nil, 1_000_000)
	accounts := make([]string, 8)
	for i := range accounts {
		accounts[i] = owner.serviceAccount(fmt.Sprintf("robot %d", i), owner.role("developer"))
	}
	var wg sync.WaitGroup
	for i, account := range accounts {
		_, token := owner.serviceKey(account, authz.Set{authz.ObjectWrite}, nil)
		place := places[i%len(places)]
		robot := place
		robot.client = in.keyClient(token)
		wg.Go(func() {
			for n := range 6 {
				robot.send("PUT", place.file(fmt.Sprint("robot-", i, "-", n%3)), strings.Repeat("r", 1000*(n+1)))
			}
		})
		wg.Go(func() {
			for n := range 6 {
				begun := place.send("POST", place.at("/multipart-uploads"), object{"key": fmt.Sprint("parts-", i)})
				if begun.StatusCode == 507 {
					continue
				}
				upload := place.at("/multipart-uploads/" + begun.str("id"))
				_ = place.send("PUT", upload+"/parts/1", strings.Repeat("p", 500*(n+1)))
				if n%2 == 0 {
					place.want(204, "DELETE", upload, nil)
				}
			}
		})
		wg.Go(func() { owner.want(204, "DELETE", owner.within("/service-accounts/"+account), nil) })
	}
	wg.Go(func() {
		for n := range 10 {
			admin.quota(owner.org, 1_000_000+n, 1_000_001+n)
		}
	})
	wg.Go(func() {
		for range 5 {
			if r := admin.want(200, "POST", "/admin/organizations/"+owner.org+"/recount", nil); r.value("buckets_corrected") != 0.0 {
				t.Errorf("a recount found wrong numbers: %s", r.body)
			}
			in.app.Maintain(t.Context())
		}
	})
	wg.Go(func() {
		for n := range 10 {
			owner.limitOwn(object{"quota_bytes": 60_000 + 10_000*n})
			for _, place := range places {
				place.limitProject(object{"quota_bytes": 40_000 + 10_000*n, "quota_objects": 5 + n})
				place.limitBucket(object{"quota_bytes": 30_000 + 10_000*n})
			}
		}
	})
	wg.Go(func() {
		for n := range 10 {
			short := owner
			short.project = owner.want(201, "POST", owner.within("/projects"), object{"name": "Short", "slug": fmt.Sprintf("short-%d", n)}).str("id")
			short.bucket = short.want(201, "POST", owner.within("/projects/"+short.project+"/buckets"), object{"name": fmt.Sprintf("short-%d", n), "quota_objects": 1}).str("id")
			short.limitProject(object{"quota_objects": 1})
			_ = short.send("PUT", short.file("a"), "x")
			_ = short.send("DELETE", short.at("/objects?key=a"), nil)
			short.want(204, "DELETE", short.at(""), nil)
			short.want(204, "DELETE", owner.within("/projects/"+short.project), nil)
		}
	})
	wg.Go(func() {
		owner.want(200, "PATCH", owner.within(""), object{"name": "Renamed"})
	})
	wg.Wait()
	in.adds()
}
