package httpapi_test

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LunarLabsLLC/Parcel/backend/internal/storage"
)

var storages = map[string]func(t *testing.T) *instance{
	"filesystem": func(t *testing.T) *instance { return start(t) },
	"S3": func(t *testing.T) *instance {
		in, _ := onS3(t)
		return in
	},
}

func (in *instance) caseOf(key string) string {
	in.t.Helper()
	return in.text(`SELECT id::text FROM moderation_cases WHERE object_key = $1`, key)
}

func TestSumsOfDeletedFilesMatchTheirRows(t *testing.T) {
	t.Parallel()
	const size = 10_000
	content := strings.Repeat("x", size)
	for driver, open := range storages {
		for _, limited := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s, limited %t", driver, limited), func(t *testing.T) {
				t.Parallel()
				in := open(t)
				var stored atomic.Pointer[func()]
				in.wrap = func(d storage.Driver) storage.Driver {
					return slowStorage{d, func(context.Context) {
						if meanwhile := stored.Swap(nil); meanwhile != nil {
							(*meanwhile)()
						}
					}}
				}
				admin := in.firstAccount()
				owner := in.tenant("olive")
				if in.boot(); !limited {
					in.boot(withoutDefaults...)
				}
				owner.publish()
				place := owner.uploads()
				var waiting float64
				adds := func(step string, bytes float64) {
					t.Helper()
					waiting += bytes
					if total := owner.want(200, "GET", owner.within("/usage"), nil); total.value("total.deleting_bytes") != waiting {
						t.Errorf("%s: %v bytes are being deleted, want %v", step, total.value("total.deleting_bytes"), waiting)
					}
					in.addsUp()
				}

				place.put("source-10000", content)
				for _, way := range ways {
					if way == "share link" {
						continue
					}
					place.send(way, "a", content)
					adds("first by "+way, 0)
					place.send(way, "a", content)
					adds("replaced by "+way, size)
					owner.want(204, "DELETE", owner.at("/objects?key=a"), nil)
					adds("deleted after "+way, size)
				}
				place.s3.okS3("DELETE", "/files/source-10000", "")
				adds("deleted over S3", size)

				aborted := owner.begin("parts")
				owner.part(aborted, 1, []byte(content))
				owner.want(204, "DELETE", aborted, nil)
				adds("aborted", size)
				inS3 := place.startS3("parts")
				place.s3.okS3("PUT", "/files/"+inS3+"&partNumber=1", content)
				place.s3.okS3("DELETE", "/files/"+inS3, "")
				adds("aborted over S3", size)
				owner.part(owner.begin("forgotten"), 1, []byte(content))
				in.exec(`UPDATE multipart_uploads SET expires_at = now()`)
				in.app.Maintain(t.Context())
				waiting = 0
				in.sweep()
				adds("forgotten parts and all before", 0)

				owner.refused(422, "checksum_mismatch", "PUT", owner.file("a"), content, "X-Checksum-Sha256: "+sum("other"))
				adds("a wrong checksum", 0)
				in.exec(`ALTER TABLE objects ADD CONSTRAINT outage CHECK (size <> 10000) NOT VALID`)
				if r := place.send("browser", "a", content); r.StatusCode != 500 {
					t.Errorf("an upload that cannot be published = %d %s", r.StatusCode, r.body)
				}
				in.exec(`ALTER TABLE objects DROP CONSTRAINT outage`)
				adds("not published", size)
				if limited {
					expire := func() {
						in.exec(`UPDATE upload_reservations SET expires_at = now()`)
						in.app.Maintain(t.Context())
						in.addsUp()
						waiting = 0
					}
					stored.Store(&expire)
					owner.refused(408, "upload_timeout", "PUT", owner.file("a"), content)
					adds("an expired reservation", size)
				}
				gone := owner.siblings(1)[0]
				remove := func() {
					gone.want(204, "DELETE", gone.at(""), nil)
					in.addsUp()
				}
				stored.Store(&remove)
				gone.refused(404, "not_found", "PUT", gone.file("a"), content)
				adds("its bucket was deleted", size)

				if driver == "filesystem" {
					in.sweep()
					waiting = 0
					large := strings.Repeat("0123456789abcdef", 12<<16)
					owner.put("read", large)
					download := owner.download(owner.file("read"))
					owner.want(204, "DELETE", owner.at("/objects?key=read"), nil)
					in.sweep()
					in.sweep()
					adds("someone reads it", 12<<20)
					if _, err := io.Copy(io.Discard, download); err != nil {
						t.Error(err)
					}
					in.eventually("the reader has left", func() bool {
						in.sweep()
						return in.count(`SELECT count(*) FROM storage_cleanup`) == 0
					})
				} else {
					in.sweep()
				}
				waiting = 0
				adds("all are gone", 0)

				for _, key := range []string{"dismissed", "removed", "old", "held", "later"} {
					owner.put(key, key+content)
					in.report(owner.publicURL(key), "illegal")
				}
				admin.act(in.caseOf("held"), object{"action": "place_hold"})
				owner.put("removed-in-bucket", content)
				in.report(owner.publicURL("removed-in-bucket"), "illegal")
				admin.act(in.caseOf("removed-in-bucket"), object{"action": "remove"})
				adds("removed by the operator", 0)
				for _, key := range []string{"dismissed", "removed", "held"} {
					owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
					adds("under review: "+key, float64(size+len(key)))
				}
				for _, key := range []string{"old", "later"} {
					owner.want(200, "PUT", owner.file(key), "")
					adds("replaced under review: "+key, float64(size+len(key)))
				}
				admin.act(in.caseOf("held"), object{"action": "remove"})
				adds("a decided case on hold", -float64(size+len("held")))
				admin.act(in.caseOf("removed"), object{"action": "remove"})
				adds("a decided case", -float64(size+len("removed")))
				admin.act(in.caseOf("dismissed"), object{"action": "dismiss"})
				adds("a dismissed case", -float64(size+len("dismissed")))
				in.exec(`UPDATE moderation_cases SET retain_until = now() WHERE object_key IN ('dismissed', 'removed', 'old')`)
				in.app.Maintain(t.Context())
				in.addsUp()
				in.sweep()
				adds("evidence is gone", -float64(size+len("old")))

				for _, key := range []string{"old", "later"} {
					owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
				}
				owner.put("last", content)
				owner.want(204, "DELETE", owner.at("/objects?key=last"), nil)
				owner.part(owner.begin("open"), 1, []byte(content))
				adds("before the bucket goes", size)
				owner.want(204, "DELETE", owner.at(""), nil)
				adds("a deleted bucket", size)
				project := owner.want(200, "GET", owner.within("/projects/"+owner.project+"/usage"), nil)
				if project.value("deleting_bytes") != waiting {
					t.Errorf("project = %s", project.body)
				}
				in.sweep()
				waiting = 0
				adds("only a file under review is left of the bucket", float64(size+len("later")))
				admin.act(in.caseOf("later"), object{"action": "dismiss"})
				adds("nothing is left of the bucket", -waiting)
				in.sweep()
				in.sweep()
				if left := in.count(`SELECT (SELECT count(*) FROM storage_cleanup) + (SELECT count(*) FROM deleted_buckets)`); left != 0 {
					t.Errorf("%d rows are left", left)
				}
				if strings.Contains(in.logs.String(), "maintenance task failed") {
					t.Error("the maintenance failed")
				}
			})
		}
	}
}

func TestSumsOfDeletedFilesHoldUnderLoad(t *testing.T) {
	t.Parallel()
	for driver, open := range storages {
		t.Run(driver, func(t *testing.T) {
			t.Parallel()
			in := open(t)
			admin := in.firstAccount()
			owner := in.tenant("olive")
			places := make([]uploads, 3)
			for i, sibling := range owner.siblings(len(places)) {
				sibling.publish()
				places[i] = sibling.uploads()
				places[i].put("source-3000", strings.Repeat("s", 3000))
			}
			admin.quota(owner.org, nil, 40_000_000)
			var working, maintaining sync.WaitGroup
			for worker := range 6 {
				place := places[worker%len(places)]
				working.Go(func() {
					for n := range 12 {
						key := fmt.Sprint("shared-", n%2)
						place.send(ways[(worker+n)%len(ways)], key, strings.Repeat("x", 3000))
						switch n % 4 {
						case 0:
							place.client.send("DELETE", place.at("/objects?key="+key), nil)
						case 1:
							place.client.send("PUT", place.file(key), strings.Repeat("y", 2000), "X-Checksum-Sha256: "+sum("other"))
						case 2:
							upload := place.begin(key)
							place.part(upload, 1, []byte(strings.Repeat("p", 4000)))
							place.client.send("DELETE", upload, nil)
						case 3:
							own := fmt.Sprintf("reported-%d-%d", worker, n)
							place.put(own, own)
							in.report(place.publicURL(own), "illegal")
							place.want(204, "DELETE", place.at("/objects?key="+own), nil)
							admin.act(in.caseOf(own), object{"action": []string{"dismiss", "remove"}[worker%2]})
						}
					}
				})
			}
			working.Go(func() {
				for n := range 8 {
					short := owner
					short.bucket = owner.want(201, "POST", owner.within("/projects/"+owner.project+"/buckets"), object{"name": fmt.Sprintf("short-%d", n)}).str("id")
					short.put("a", strings.Repeat("x", 1000))
					short.part(short.begin("b"), 1, []byte("part"))
					short.want(204, "DELETE", short.at("/objects?key=a"), nil)
					short.want(204, "DELETE", short.at(""), nil)
				}
			})
			working.Go(func() {
				for range 10 {
					in.exec(`UPDATE upload_reservations SET expires_at = now() WHERE id IN (SELECT id FROM upload_reservations LIMIT 2)`)
					time.Sleep(20 * time.Millisecond)
				}
			})
			done := make(chan struct{})
			for range 2 {
				maintaining.Go(func() {
					for {
						in.exec(`UPDATE moderation_cases SET retain_until = now() WHERE status = 'removed' AND detached_at IS NOT NULL AND content_deleted_at IS NULL`)
						in.exec(`UPDATE storage_cleanup SET not_before = now() WHERE storage_key IN (SELECT storage_key FROM storage_cleanup WHERE not_before < now() + interval '10 minutes' FOR UPDATE SKIP LOCKED)`)
						in.app.Maintain(t.Context())
						select {
						case <-done:
							return
						default:
						}
					}
				})
			}
			maintaining.Go(func() {
				for {
					if r := admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil); r.value("buckets_corrected") != 0.0 {
						t.Errorf("a recount found wrong numbers: %s", r.body)
					}
					select {
					case <-done:
						return
					default:
					}
				}
			})
			working.Wait()
			close(done)
			maintaining.Wait()
			in.adds()
			if strings.Contains(in.logs.String(), "deadlock") {
				t.Error("PostgreSQL ended a transaction because of a deadlock")
			}
			in.exec(`UPDATE upload_reservations SET expires_at = now()`)
			in.sweep()
			in.sweep()
			in.adds()
			owner.deleting(0)
		})
	}
}

func TestTheCleanupLocksTheBucketBeforeItsFiles(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	for _, key := range []string{"a", "reported"} {
		owner.put(key, "x")
	}
	in.report(owner.publicURL("reported"), "illegal")
	for _, key := range []string{"a", "reported"} {
		owner.want(204, "DELETE", owner.at("/objects?key="+key), nil)
	}
	admin.act(in.caseOf("reported"), object{"action": "remove"})
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	in.exec(`UPDATE moderation_cases SET retain_until = now()`)
	in.whileLocked(`SELECT 1 FROM buckets WHERE id = $1 FOR UPDATE`, []any{owner.bucket}, func() { in.app.Maintain(t.Context()) },
		`SELECT 1 FROM moderation_cases, storage_cleanup FOR UPDATE NOWAIT`)
	in.sweep()
	owner.deleting(0)
	owner.put("last", "x")
	owner.want(204, "DELETE", owner.at("/objects?key=last"), nil)
	owner.want(204, "DELETE", owner.at(""), nil)
	owner.deleting(1)
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	in.whileLocked(`SELECT 1 FROM deleted_buckets WHERE id = $1 FOR UPDATE`, []any{owner.bucket}, func() { in.app.Maintain(t.Context()) },
		`SELECT 1 FROM storage_cleanup FOR UPDATE NOWAIT`)
	in.sweep()
	owner.deleting(0)
	in.adds()
}

func TestAFileCountsOnceWhenItsReservationEndsBeforeItsUpload(t *testing.T) {
	t.Parallel()
	const size = 30_000
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 100_000)
	var unlock func()
	in.wrap = func(d storage.Driver) storage.Driver {
		return slowStorage{d, func(context.Context) { unlock = in.holds(`buckets WHERE id = $1`, owner.bucket) }}
	}
	in.boot()
	var running sync.WaitGroup
	running.Go(func() {
		if r := owner.send("PUT", owner.file("a"), strings.Repeat("x", size)); r.StatusCode != 500 {
			t.Errorf("the upload = %d %s", r.StatusCode, r.body)
		}
	})
	in.wantWaiting(1)
	const blocked = `FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`
	saving := in.text(`SELECT pid || ' ' || query_start ` + blocked)
	in.exec(`UPDATE upload_reservations SET expires_at = now()`)
	running.Go(func() { in.app.Maintain(t.Context()) })
	in.wantWaiting(2)
	in.exec(`SELECT pg_cancel_backend(pid) `+blocked+` AND pid || ' ' || query_start = $1`, saving)
	in.eventually("the upload is not saved", func() bool {
		return in.count(`SELECT count(*) `+blocked+` AND pid || ' ' || query_start = $1`, saving) == 0
	})
	unlock()
	running.Wait()
	in.addsUp()
	in.sweep()
	owner.deleting(0)
	in.addsUp()
}

func TestADecisionLocksTheBucketBeforeItsCase(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	owner.publish()
	owner.put("reported", "x")
	in.report(owner.publicURL("reported"), "illegal")
	in.exec(`INSERT INTO moderation_cases (category, source, bucket_id, object_key) VALUES ('other', 'report', $1, 'without a file')`, owner.bucket)
	for _, key := range []string{"reported", "without a file"} {
		id := in.caseOf(key)
		decision := admin.decision(id, object{"action": "dismiss"})
		in.whileLocked(`SELECT 1 FROM buckets WHERE id = $1 FOR UPDATE`, []any{owner.bucket}, func() {
			admin.want(200, "POST", moderated+"/cases/"+id+"/actions", decision)
		}, `SELECT 1 FROM moderation_cases WHERE id = $1 FOR UPDATE NOWAIT`, id)
	}
	in.adds()
}

func TestQuotasDoNotReadTheRowsOfDeletedFiles(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	admin.quota(owner.org, nil, 1000)
	owner.limitProject(object{"quota_bytes": 900})
	owner.limitBucket(object{"quota_bytes": 800})
	gone := owner.siblings(1)[0]
	for _, place := range []tenant{owner, gone} {
		place.put("a", strings.Repeat("x", 100))
		place.want(204, "DELETE", place.at("/objects?key=a"), nil)
	}
	gone.want(204, "DELETE", gone.at(""), nil)
	tx, err := in.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), `LOCK TABLE storage_cleanup, moderation_cases IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	in.exec(`ALTER ROLE CURRENT_USER IN DATABASE ` + in.pool.Config().ConnConfig.Database + ` SET lock_timeout = '5s'`)
	in.pool.Reset()
	if counted := in.text(`SELECT string_agg(level || ' ' || counted, ', ' ORDER BY level) FROM quota_levels($1) WHERE kind = 'bytes'`, owner.bucket); counted != "bucket 100, instance 200, project 200" {
		t.Errorf("counted: %s", counted)
	}
	list := owner.want(200, "GET", owner.within("/projects/"+owner.project+"/buckets"), nil)
	if list.value("data.0.deleting_bytes") != 100.0 {
		t.Errorf("buckets = %s", list.body)
	}
	owner.deleting(200)
	owner.want(200, "GET", owner.within("/projects/"+owner.project+"/usage"), nil)
	admin.want(200, "GET", instanceOrganizations, nil)
}

func TestARecountCorrectsSumsOfDeletedFiles(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	places := owner.siblings(3)
	for i, place := range places {
		place.put("a", strings.Repeat("x", 100))
		place.want(204, "DELETE", place.at("/objects?key=a"), nil)
		if i > 0 {
			place.want(204, "DELETE", place.at(""), nil)
		}
	}
	in.exec(`UPDATE buckets SET deleting_bytes = 7 WHERE id = $1`, places[0].bucket)
	in.exec(`UPDATE deleted_buckets SET deleting_bytes = 8 WHERE id = $1`, places[1].bucket)
	in.exec(`DELETE FROM deleted_buckets WHERE id = $1`, places[2].bucket)
	in.exec(`INSERT INTO deleted_buckets (id, organization_id, project_id, deleting_bytes) VALUES (gen_random_uuid(), $1, $2, 9)`, owner.org, owner.project)
	owner.deleting(24)
	recount := func(corrected float64) {
		t.Helper()
		if r := admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil); r.value("buckets_corrected") != corrected {
			t.Errorf("recount = %s", r.body)
		}
		owner.deleting(300)
		in.adds()
	}
	recount(4)
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'bucket.recount' AND resource_id = $1 AND metadata->'before'->>'deleting_bytes' = '7' AND metadata->'after'->>'deleting_bytes' = '100'`, places[0].bucket); n != 1 {
		t.Error("the event does not have the numbers before and after")
	}
	if n := in.count(`SELECT count(*) FROM audit_events WHERE action = 'bucket.recount' AND resource_name = 'Deleted bucket'`); n != 3 {
		t.Errorf("%d events about deleted buckets", n)
	}
	recount(0)
	in.sweep()
	owner.deleting(0)
	in.adds()
}

func TestAWrongSumOnlyStopsTheCleanupOfItsBucket(t *testing.T) {
	t.Parallel()
	in := start(t)
	admin := in.firstAccount()
	owner := in.tenant("olive")
	places := owner.siblings(5)
	for _, place := range places {
		place.put("a", strings.Repeat("x", 100))
		place.want(204, "DELETE", place.at("/objects?key=a"), nil)
	}
	in.exec(`INSERT INTO storage_cleanup (storage_key, not_before, bytes, organization_id, project_id, bucket_id)
		SELECT 'aa/older-' || n, now() - interval '1 day', 1, organization_id, project_id, id FROM buckets, generate_series(1, 250) n WHERE id = $1`, places[2].bucket)
	in.exec(`UPDATE buckets SET deleting_bytes = 7 WHERE id = $1`, places[2].bucket)
	in.exec(`UPDATE storage_cleanup SET not_before = now() WHERE not_before > now()`)
	in.app.Maintain(t.Context())
	if left := in.text(`SELECT string_agg(DISTINCT bucket_id::text, ' ') FROM storage_cleanup`); left != places[2].bucket {
		t.Errorf("files of these buckets are left: %s", left)
	}
	if r := admin.want(200, "POST", instanceOrganizations+"/"+owner.org+"/recount", nil); r.value("buckets_corrected") != 1.0 {
		t.Errorf("recount = %s", r.body)
	}
	in.sweep()
	owner.deleting(0)
	in.addsUp()
}

func TestABusyBucketDoesNotStopTheCleanupOfOthers(t *testing.T) {
	t.Parallel()
	in := start(t)
	in.firstAccount()
	busy, other := in.tenant("olive"), in.tenant("nora")
	for _, place := range []tenant{busy, other} {
		place.put("a", "x")
		place.want(204, "DELETE", place.at("/objects?key=a"), nil)
	}
	in.exec(`UPDATE storage_cleanup SET not_before = now()`)
	release := in.holds(`buckets WHERE id = $1`, busy.bucket)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	in.app.Maintain(ctx)
	if ctx.Err() != nil {
		t.Error("the cleanup waited for the busy bucket")
	}
	other.deleting(0)
	busy.deleting(1)
	release()
	in.sweep()
	busy.deleting(0)
	in.addsUp()
}
