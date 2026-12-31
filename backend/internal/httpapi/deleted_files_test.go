package httpapi_test

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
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

func (c *client) download(target string) io.Reader {
	c.in.t.Helper()
	res, err := c.http.Do(c.request("GET", target, nil))
	if err != nil {
		c.in.t.Fatal(err)
	}
	c.in.t.Cleanup(func() { res.Body.Close() })
	if res.StatusCode != 200 {
		c.in.t.Fatalf("GET %s = %d", target, res.StatusCode)
	}
	return res.Body
}

func (in *instance) namelessBytes() (total int64) {
	in.t.Helper()
	const open = "/proc/self/fd"
	files, err := os.ReadDir(open)
	if err != nil {
		in.t.Fatal(err)
	}
	for _, file := range files {
		at := filepath.Join(open, file.Name())
		if name, err := os.Readlink(at); err != nil || !strings.HasPrefix(name, in.files) || !strings.HasSuffix(name, " (deleted)") {
			continue
		}
		if info, err := os.Stat(at); err == nil {
			total += info.Size()
		}
	}
	return total
}

func TestDeletedFilesCountWhileSomeoneDownloadsThem(t *testing.T) {
	t.Parallel()
	const size = 12 << 20
	content := strings.Repeat("0123456789abcdef", size/16)
	for name, takesTooLong := range map[string]bool{"until the download has finished": false, "for as long as a slow line needs": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in := start(t)
			in.firstAccount()
			owner := in.tenant("olive")
			running := map[string]io.Reader{}
			places := map[string]uploads{}
			siblings := owner.siblings(3)
			for i, way := range []string{"browser", "S3", "signed URL"} {
				place := siblings[i].uploads()
				place.limitBucket(object{"quota_bytes": size + size/2})
				place.put("a", content)
				switch places[way] = place; way {
				case "browser":
					running[way] = place.download(place.file("a"))
					place.want(204, "DELETE", place.at("/objects?key=a"), nil)
				case "S3":
					running[way] = place.s3.download(place.s3.prepare(presigned, "GET", "/"+place.name+"/a", "").URL.String())
					place.s3.okS3("DELETE", "/"+place.name+"/a", "")
				case "signed URL":
					running[way] = in.visitor().download(place.presign(object{"method": "GET", "key": "a"}).str("url"))
					place.want(200, "PUT", place.file("a"), "")
				}
			}
			counts := func(deleting float64, upload int) {
				t.Helper()
				in.sweep()
				for way, place := range places {
					if bucket := place.want(200, "GET", place.at(""), nil); bucket.value("deleting_bytes") != deleting {
						t.Errorf("%s: bucket = %s", way, bucket.body)
					}
					if r := place.client.send("PUT", place.file("b"), content); r.StatusCode != upload {
						t.Errorf("%s: another upload = %d %s", way, r.StatusCode, r.body)
					}
				}
				if held := in.namelessBytes(); held != 0 {
					t.Errorf("%d bytes on the disk that nothing counts", held)
				}
			}
			counts(size, 507)
			for range 3 {
				in.sweep()
			}
			if soon := in.count(`SELECT count(*) FROM storage_cleanup WHERE bytes > 0 AND not_before BETWEEN now() + interval '1 minute' AND now() + interval '3 minutes'`); soon != len(places) {
				t.Errorf("%d files are tried again soon", soon)
			}
			if takesTooLong {
				in.exec(`UPDATE storage_cleanup SET created_at = now() - interval '8 minutes'`)
				counts(size, 507)
				in.exec(`UPDATE storage_cleanup SET created_at = now() - interval '9 minutes'`)
				counts(0, 201)
			}
			for way, download := range running {
				got, err := io.ReadAll(download)
				if takesTooLong && (!errors.Is(err, io.ErrUnexpectedEOF) || len(got) >= size) {
					t.Errorf("%s: %d bytes arrived after nine minutes: %v", way, len(got), err)
				}
				if !takesTooLong && (err != nil || string(got) != content) {
					t.Errorf("%s: %d bytes arrived: %v", way, len(got), err)
				}
			}
			if !takesTooLong {
				in.eventually("the downloads close their files", func() bool {
					in.sweep()
					return in.count(`SELECT count(*) FROM storage_cleanup`) == 0
				})
				counts(0, 201)
			}
		})
	}
}

func TestTheLogTellsACutDownloadFromADamagedFile(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	breaks := func(message string, end func()) {
		t.Helper()
		owner.put("a", strings.Repeat("0123456789abcdef", 12<<16))
		download := owner.download(owner.file("a"))
		end()
		if got, err := io.ReadAll(download); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("%d bytes arrived: %v", len(got), err)
		}
		in.eventually(message, func() bool { return strings.Contains(in.logs.String(), message) })
	}
	breaks(`"level":"INFO","msg":"download of a deleted file ended"`, func() {
		owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
		in.exec(`UPDATE storage_cleanup SET created_at = now() - interval '1 hour', not_before = now()`)
		in.sweep()
	})
	in.adds()
	breaks(`"level":"ERROR","msg":"download stopped early"`, func() {
		at := filepath.Join(in.files, "objects", in.text(`SELECT storage_key FROM objects`))
		if err := os.Truncate(at, 100); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLargeDeletedFilesWaitAnHourAtMost(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.put("a", strings.Repeat("0123456789abcdef", 12<<16))
	owner.download(owner.file("a"))
	owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
	for _, age := range []struct {
		bytes   int64
		minutes int
		waits   int
	}{{180 << 20, 52, 1}, {1 << 40, 54, 1}, {1 << 40, 55, 0}} {
		in.exec(`UPDATE storage_cleanup SET bytes = $1, created_at = now() - make_interval(mins => $2), not_before = now()`, age.bytes, age.minutes)
		in.exec(`UPDATE buckets SET deleting_bytes = $1`, age.bytes)
		in.sweep()
		if waiting := in.count(`SELECT count(*) FROM storage_cleanup`); waiting != age.waits {
			t.Errorf("%d files of %d MiB wait after %d minutes, want %d", waiting, age.bytes>>20, age.minutes, age.waits)
		}
	}
}

func TestAVisitorCannotStopAnOwnerFromPublishing(t *testing.T) {
	t.Parallel()
	const size, versions = 8 << 20, 16
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	owner.limitBucket(object{"quota_bytes": 8 * size})
	content := strings.Repeat("0123456789abcdef", size/16)
	for version := range versions {
		if r := owner.send("PUT", owner.file("nightly"), content); r.StatusCode >= 300 {
			t.Fatalf("version %d = %d %s", version+1, r.StatusCode, r.body)
		}
		in.visitor().download(owner.presign(object{"method": "GET", "key": "nightly"}).str("url"))
		for range 3 {
			in.exec(`UPDATE storage_cleanup SET created_at = created_at - interval '2 minutes', not_before = not_before - interval '2 minutes'`)
			in.sweep()
		}
	}
}

func TestADownloadKeepsItsTimeAfterALateCleanup(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	owner := in.tenant("olive")
	content := strings.Repeat("0123456789abcdef", 12<<16)
	upload := owner.begin("a")
	owner.want(200, "POST", upload+"/complete", object{"parts": []object{owner.part(upload, 1, []byte(content))}})
	in.exec(`UPDATE storage_cleanup SET created_at = now() - interval '2 hours'`)
	if waiting := in.count(`SELECT count(*) FROM storage_cleanup`); waiting != 1 {
		t.Fatalf("%d cleanups wait after the upload", waiting)
	}
	download := owner.download(owner.file("a"))
	owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
	in.sweep()
	if got, err := io.ReadAll(download); err != nil || string(got) != content {
		t.Errorf("%d bytes arrived: %v", len(got), err)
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

func TestAStoredFileCountsWhenItsUploadCannotBeSettled(t *testing.T) {
	t.Parallel()
	const size = 30_000
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100_000)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	var unlock func()
	in.wrap = func(d storage.Driver) storage.Driver {
		return slowStorage{d, func(sending context.Context) {
			if ctx.Err() != nil {
				return
			}
			unlock = in.holds(`buckets WHERE id = $1`, owner.bucket)
			leave()
			<-sending.Done()
		}}
	}
	in.boot()
	res, err := owner.http.Do(owner.request("PUT", owner.file("a"), strings.NewReader(strings.Repeat("x", size))).WithContext(ctx))
	if err == nil {
		res.Body.Close()
		t.Fatalf("the client got %d", res.StatusCode)
	}
	in.wantWaiting(1)
	in.exec(`SELECT pg_cancel_backend(pid) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`)
	in.eventually("nobody settles the upload", func() bool { return strings.Contains(in.logs.String(), "stays reserved until its lease ends") })
	unlock()
	owner.uses(0, size)
	owner.deleting(0)
	in.exec(`UPDATE upload_reservations SET expires_at = now()`)
	in.sweep()
	owner.uses(0, 0)
	owner.deleting(size)
	if on := in.storedBytes(); on != size {
		t.Errorf("%d bytes on the disk", on)
	}
	owner.refused(507, "organization_quota_exceeded", "PUT", owner.file("b"), strings.Repeat("x", 70_001))
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	in.sweep()
	owner.deleting(0)
	if on := in.storedBytes(); on != 0 {
		t.Errorf("%d bytes on the disk after the cleanup", on)
	}
	in.adds()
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

func TestFilesOfDecidedCasesCountWhileSomeoneReadsThem(t *testing.T) {
	t.Parallel()
	const size = 12 << 20
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	content := strings.Repeat("0123456789abcdef", size/16)
	owner.put("a", content)
	in.report(owner.publicURL("a"), "illegal")
	in.report(owner.publicURL("a"), "copyright")
	download := owner.download(owner.file("a"))
	owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
	in.sweep()
	owner.deleting(size)
	admin.act(in.text(`SELECT id::text FROM moderation_cases`), object{"action": "dismiss"})
	in.sweep()
	in.sweep()
	owner.deleting(size)
	if on := in.storedBytes(); on != size {
		t.Errorf("%d bytes on the disk", on)
	}
	in.adds()
	if got, err := io.ReadAll(download); err != nil || string(got) != content {
		t.Errorf("%d bytes arrived: %v", len(got), err)
	}
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	in.eventually("the file is gone", func() bool {
		in.sweep()
		return in.storedBytes() == 0
	})
	owner.deleting(0)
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
