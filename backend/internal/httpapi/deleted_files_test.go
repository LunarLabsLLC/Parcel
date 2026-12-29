package httpapi_test

import (
	"strings"
	"sync"
	"testing"
)

func (tn tenant) deleting(bytes float64) {
	tn.in.t.Helper()
	if total := tn.want(200, "GET", tn.within("/usage"), nil); total.value("total.deleting_bytes") != bytes {
		tn.in.t.Errorf("%v bytes are being deleted, want %v: %s", total.value("total.deleting_bytes"), bytes, total.body)
	}
}

func TestDeletedFilesCountUntilTheyAreGone(t *testing.T) {
	t.Parallel()
	const size, quota = 40_000, 100_000
	content := strings.Repeat("x", size)
	for name, limit := range map[string]func(admin *client, owner tenant) (code string){
		"bucket": func(_ *client, owner tenant) string {
			owner.limitBucket(object{"quota_bytes": quota})
			return "quota_exceeded"
		},
		"project": func(_ *client, owner tenant) string {
			owner.limitProject(object{"quota_bytes": quota})
			return "project_quota_exceeded"
		},
		"organization": func(admin *client, owner tenant) string {
			admin.quota(owner.org, nil, quota)
			return "organization_quota_exceeded"
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			if name != "organization" {
				in.boot(withoutDefaults...)
			}
			place := owner.uploads()
			code := limit(admin, owner)
			full := func(stored int64) {
				t.Helper()
				for _, way := range ways {
					if way != "S3 copy" {
						place.isRefused(way, "a", content, code, "does not fit in the storage quota")
					}
				}
				if on := in.storedBytes(); on != stored {
					t.Errorf("%d bytes on disk, want %d", on, stored)
				}
				in.adds()
			}
			place.put("source-40000", content)
			var wg sync.WaitGroup
			for i := range 20 {
				wg.Go(func() { place.send("S3 copy", "a", content) })
				if i%5 == 4 {
					wg.Wait()
				}
				if on := in.storedBytes(); on > quota {
					t.Fatalf("%d bytes on disk within a quota of %d", on, quota)
				}
			}
			wg.Wait()
			full(2 * size)

			owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
			owner.uses(size, 0)
			owner.deleting(size)
			full(2 * size)
			place.s3.okS3("DELETE", "/files/source-40000", "")
			owner.uses(0, 0)
			owner.deleting(2 * size)
			full(2 * size)
			in.sweep()
			owner.deleting(0)

			owner.want(201, "PUT", owner.file("a"), content)
			owner.want(200, "PUT", owner.file("a"), content)
			owner.uses(size, 0)
			owner.deleting(size)
			full(2 * size)
			in.sweep()
			if on := in.storedBytes(); on != size {
				t.Errorf("%d bytes on disk", on)
			}
		})
	}
}

func TestDeletedFilesOfADeletedBucketStillCount(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	places := owner.buckets(2)
	admin.quota(owner.org, nil, 100_000)
	for i, place := range places {
		upload := place.begin("parts")
		place.part(upload, 1, []byte(strings.Repeat("p", 20_000)))
		if i == 0 {
			place.want(204, "DELETE", upload, nil)
		}
		place.put("a", strings.Repeat("x", 20_000))
		place.want(204, "DELETE", place.at("/objects?key=a"), nil)
		place.want(204, "DELETE", place.at(""), nil)
		if i == 1 {
			place.want(204, "DELETE", place.within("/projects/"+place.project), nil)
		}
	}
	owner.uses(0, 0)
	owner.deleting(80_000)
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("a"), strings.Repeat("x", 20_001))
	project := owner.want(200, "GET", owner.within("/projects/"+owner.project+"/usage"), nil)
	if project.value("deleting_bytes") != 40_000.0 || project.value("bucket_count") != 1.0 {
		t.Errorf("project = %s", project.body)
	}
	if listed := admin.want(200, "GET", "/admin/organizations?search=olive&state=near_limit", nil); listed.value("data.0.deleting_bytes") != 80_000.0 {
		t.Errorf("organizations = %s", listed.body)
	}

	owner.want(204, "DELETE", owner.at(""), nil)
	owner.want(204, "DELETE", owner.within("/projects/"+owner.project), nil)
	owner.refused(409, "organization_not_empty", "DELETE", owner.within(""), nil)
	in.sweep()
	if on := in.storedBytes(); on != 0 {
		t.Errorf("%d bytes on disk", on)
	}
	owner.want(204, "DELETE", owner.within(""), nil)
}

func TestAnUploadThatIsNotPublishedCountsUntilItIsGone(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	place := owner.uploads()
	admin.quota(owner.org, nil, 100_000)
	in.exec(`ALTER TABLE objects ADD CONSTRAINT outage CHECK (size <> 30000) NOT VALID`)
	for i, way := range []string{"browser", "S3"} {
		if r := place.send(way, "a", strings.Repeat("x", 30_000)); r.StatusCode != 500 {
			t.Errorf("%s = %d %s", way, r.StatusCode, r.body)
		}
		owner.uses(0, 0)
		owner.deleting(float64(30_000 * (i + 1)))
	}
	place.isRefused("browser", "b", strings.Repeat("x", 40_001), "organization_quota_exceeded", "does not fit")
	place.isRefused("S3", "b", strings.Repeat("x", 40_001), "organization_quota_exceeded", "does not fit")
	in.sweep()
	owner.deleting(0)
	owner.refused(422, "checksum_mismatch", "PUT", owner.file("a"), strings.Repeat("x", 50_000), "X-Checksum-Sha256: "+sum("other"))
	owner.deleting(0)
	owner.want(201, "PUT", owner.file("b"), strings.Repeat("x", 100_000))
	if waiting := in.count(`SELECT count(*) FROM storage_cleanup WHERE bytes > 0`); waiting != 0 {
		t.Errorf("%d uploads still wait", waiting)
	}
}

func TestReportedFilesCountUntilTheOperatorDecides(t *testing.T) {
	t.Parallel()
	const size = 20_000
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	place := owner.uploads()
	admin.quota(owner.org, nil, 5*size)
	owner.limitBucket(object{"quota_bytes": 5 * size})
	owner.limitProject(object{"quota_bytes": 5 * size})
	content := func(key string) string { return key + strings.Repeat("x", size-len(key)) }
	drop := map[string]func(key string){
		"deleted-over-rest":  func(key string) { owner.want(204, "DELETE", owner.at("/objects?key="+key), nil) },
		"deleted-over-s3":    func(key string) { place.s3.okS3("DELETE", "/files/"+key, "") },
		"replaced-over-rest": func(key string) { owner.want(200, "PUT", owner.file(key), "") },
		"replaced-over-s3":   func(key string) { place.s3.okS3("PUT", "/files/"+key, "") },
	}
	for key, away := range drop {
		owner.put(key, content(key))
		in.report(owner.publicURL(key), "illegal")
		away(key)
	}
	in.sweep()
	owner.uses(0, 0)
	full := func(held float64) {
		t.Helper()
		in.sweep()
		in.sweep()
		owner.deleting(held)
		for _, at := range []string{owner.at(""), owner.within("/projects/" + owner.project + "/usage")} {
			if r := owner.want(200, "GET", at, nil); r.value("deleting_bytes") != held {
				t.Errorf("%s = %s", at, r.body)
			}
		}
		for _, way := range []string{"browser", "S3"} {
			place.isRefused(way, "more", strings.Repeat("x", 5*size+1-int(held)), "quota_exceeded", "does not fit in the storage quota")
		}
		in.adds()
	}
	full(4 * size)

	decide := func(key string, actions ...string) {
		t.Helper()
		id := in.text(`SELECT id::text FROM moderation_cases WHERE object_key = $1`, key)
		for _, action := range actions {
			admin.act(id, object{"action": action})
		}
	}
	decide("deleted-over-rest", "place_hold")
	full(4 * size)
	decide("deleted-over-rest", "remove")
	full(3 * size)
	decide("deleted-over-s3", "dismiss")
	full(2 * size)
	in.exec(`UPDATE moderation_cases SET retain_until = now() WHERE object_key = 'replaced-over-rest'`)
	full(size)
	if on := in.storedBytes(); on != 2*size {
		t.Errorf("%d bytes on disk, want one file under review and one on hold", on)
	}

	for _, key := range []string{"replaced-over-rest", "replaced-over-s3"} {
		owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
	}
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.want(204, "DELETE", owner.within("/projects/"+owner.project), nil)
	owner.deleting(size)
	owner.refused(409, "organization_not_empty", "DELETE", owner.within(""), nil)
	decide("replaced-over-s3", "remove")
	owner.deleting(0)
	owner.want(204, "DELETE", owner.within(""), nil)
}

func TestAQuotaSetDuringAReplacementCountsBothFiles(t *testing.T) {
	t.Parallel()
	const size = 40_000
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	in.boot(withoutDefaults...)
	place := owner.uploads()
	place.put("a", strings.Repeat("a", size))
	browser, inS3 := place.hold(place.file("a"), size, 4096), place.s3.hold(place.signedS3("a"), size, 4096)
	in.eventually("both uploads arrive", func() bool { return in.temporary() == 2 })
	owner.uses(size, 0)
	admin.quota(owner.org, nil, 2*size-1)
	if r := browser.finish(size - 4096); r.StatusCode != 507 || r.str("code") != "organization_quota_exceeded" {
		t.Errorf("a replacement = %d %s", r.StatusCode, r.body)
	}
	if r := inS3.finish(size - 4096); r.StatusCode != 403 || r.s3Code() != "QuotaExceeded" {
		t.Errorf("a replacement over S3 = %d %s", r.StatusCode, r.body)
	}
	owner.uses(size, 0)
	in.adds()
}
