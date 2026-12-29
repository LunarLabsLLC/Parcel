# Organization quotas: security review 7

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas` at `820536a`, changes since `4f871cd`, after [review 6](opus-quotas-review-6.md). Final test verification before the merge. Review only; the branch was not changed.

## Verdict: NO-GO

**The fix for M6 works while the database answers.** A completion that took more than 16 minutes refused every part, and the disk of MinIO matched what Parcel counts. S14, N23 and N24 are fixed. All test suites pass.

One must-fix is left: **the lease is not renewed while the database connections are busy** (M7). Each renewal is one attempt of 5 seconds, and waiting for a free connection is part of those 5 seconds. One user kept the connections busy on a slow disk. All 18 renewals failed, and MinIO kept 24,538,848 bytes where Parcel counts 16,384.

**For a GO:** fix M7 (about 20 new lines together with S15, tested below), or let the owner accept in writing that quotas do not hold with MinIO when the database is on the same slow disk. The nits can wait.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M7 | Must fix | MinIO: the lease ends during a completion if the database connections are busy, and parts are hidden again | Real server, real 15 minutes, one run. Passes with the fix |
| S15 | Should fix | A late file stays forever if the check for its upload fails, and nothing is logged | Test with a hook in the storage driver |
| N25 | Nit | A panic in the storage driver leaves the renewal running | Test |
| N26 | Nit | A refused completion can keep its lease for up to 15 minutes | Test |
| N27 | Nit | With busy connections, the room of refused parts is freed only after 15 minutes | Seen in both runs of M7 |
| N28 | Nit | 6 of 17 changes to the new code are not noticed by the tests | Mutation pass |

Numbers go on from review 6. Paths are relative to `backend/internal/` unless they begin with `docs/`.

## Must fix

### M7. The lease is not renewed while the database connections are busy

`objects/arrived_parts.go:102` (5 seconds, including the wait for a connection), `:117` to `:123` (no second attempt), `objects/multipart.go:31`

A renewal is due every 5 minutes, and a lease lasts 15 minutes. So the lease ends after three failed renewals. The server has 20 database connections by default. When more requests wait than the database can serve, a renewal waits in the same queue and gives up after 5 seconds. The next attempt comes 5 minutes later.

**Scenario:** someone with `object:write`, on MinIO, with PostgreSQL on the same slow disk.

1. Upload many parts, and complete the upload six times at once with only the last part.
2. Keep sending the other parts with 1,500 connections. They are refused, but each one needs the database.
3. After 15 minutes the refusals stop, and the parts are stored.

Both servers ran at the same time, each with its own MinIO, PG16 and disk, and with the real times of 5 and 15 minutes:

| | `820536a` | With the fix below |
| --- | --- | --- |
| Renewals that failed | 18 of 18 | 0 |
| Leases still valid after 15 minutes | 0 of 6 | 6 of 6 |
| Parts refused with `409` | 9,542 | 9,932 |
| **Parts accepted during the completion** | **473** (30,998,528 bytes) | **0** |
| Completion answered `200` after | 20m29s | 19m40s |
| **Finished file on the disk of MinIO** | **24,538,848 bytes, 374 hidden parts** | 16,416 bytes |
| Parcel counts | 16,384 | 16,384 |

- Each disk was limited to 120 reads and 120 writes a second. I lifted the limit after 20m2s and 19m10s, so that the completions could end.
- I lowered the minimum size of a part to 16 KiB in the test servers, so that 9,999 parts fit on my disk. The parts that I sent again had 64 KiB. Everything else was as reviewed.
- All requests came from one user and one address, with the default rate limit.
- Low-priority tests ran beside these two servers. I had seen the failure before on an idle sandbox, with a renewal every 20 seconds: 30 of 30 failed.

**When it happens, and when not:**

| Setup | Failed renewals |
| --- | --- |
| Same slow disk, 6 completions, 1,500 connections | 18 of 18, and 30 of 30 with the short interval |
| Same slow disk, 6 completions, 300 connections, short interval, another suite running | 18 of about 30 |
| Same slow disk, 1 completion, 1,500 connections and 48 that save small files, short interval | 2 of 4 |
| **PostgreSQL on a fast disk**, 6 completions, 1,500 connections, short interval | 0 of 30 |

**How much quota it takes.** In this run, 4,333 left-out parts were overwritten in 13½ minutes, so about 4,800 in 15 minutes. With parts of 5 MiB, that is a quota of about 23 GiB. I calculated that and did not run it.

**Why it is a must-fix.** It is M6 again with one more condition. One round hides at most about one quota. But the hidden bytes stay until the file is deleted, and Parcel counted only 16,384 bytes for the file afterwards, so the next round can start. Nothing limits the number of rounds. I ran one round; that rounds add up is a conclusion. PostgreSQL and MinIO on one disk is the normal single-node setup, and the limit of the disk is my stand-in for a hard drive.

**Fix**, together with S15. A renewal waits for a connection as long as the completion runs, only the query itself has 5 seconds, and a failed renewal is repeated after a second:

```diff
--- a/backend/internal/objects/arrived_parts.go
+++ b/backend/internal/objects/arrived_parts.go
@@
+const eraseTimeout = 10 * time.Minute
+
@@ func (s *Service) keepRefusing(
-	stopped, renewal := make(chan struct{}), time.NewTicker(s.Pace.Renewal)
+	completing, stopRenewing := context.WithCancel(context.WithoutCancel(ctx))
+	renewal := time.NewTicker(s.Pace.Renewal)
 	renew := func() error {
+		conn, err := s.pool.Acquire(completing)
+		if err != nil {
+			return err
+		}
+		defer conn.Release()
 		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
 		defer cancel()
-		return s.pool.QueryRow(ctx, `
+		return conn.QueryRow(ctx, `
@@
-			case <-stopped:
+			case <-completing.Done():
 				return
 			case <-renewal.C:
 			}
@@
-			if err != nil {
+			if err != nil && completing.Err() == nil {
 				s.log.WarnContext(ctx, "the lease of a completion could not be renewed", "upload_id", uploadID, "error", err)
+				renewal.Reset(min(time.Second, s.Pace.Renewal))
+				continue
 			}
+			renewal.Reset(s.Pace.Renewal)
 		}
 	})
 	return func() {
-		close(stopped)
+		stopRenewing()
 		renewing.Wait()
 	}
@@ func (s *Service) eraseIfOver(
-	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settleTimeout)
+	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), eraseTimeout)
 	defer cancel()
-	var open bool
-	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM multipart_uploads WHERE id = $1)`, upload.ID).Scan(&open); err != nil || open {
+	open := true
+	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM multipart_uploads WHERE id = $1)`, upload.ID).Scan(&open); err != nil {
+		s.log.WarnContext(ctx, "what arrived after the end of an upload may be left in the storage", "upload_id", upload.ID, "storage_key", upload.storageKey, "error", err)
+	}
+	if open {
 		return false
 	}
```

- **What the fix still needs:** a free connection within 10 minutes. In the run above, the renewals were 16, 37 and 15 seconds late, worked out from the times of the leases. If the database does not answer at all for 10 minutes, the lease can still end. No part is accepted without the database, but a few could be accepted when it is back, until the next renewal. I did not run that.
- **The test:** complete an upload with a storage that waits, take all connections of the pool for longer than 5 seconds around the time of a renewal, and give them back. `completing_until[1]` must then move within a second. My version of this test takes 18 seconds, with a renewal every 10 seconds. It fails on `820536a` and passes with the fix.
- Until this is fixed, two sentences are not always true: "renewed every 5 minutes until the storage has answered" (`docs/adr/0011-organization-quotas.md:165`) and "no part is stored while its upload is being completed, however long the storage takes" (`docs/security/threat-model.md:379`).

## Should fix

### S15. A late file stays forever if the check for its upload fails

`objects/arrived_parts.go:163` to `:169` (`eraseIfOver`), called from `objects/multipart.go:435` and `objects/arrived_parts.go:153`

`eraseIfOver` deletes what the storage finished after the upload had ended. It first asks the database whether the upload is over, with the same 5 seconds. If that query fails, it returns `false` like for an open upload and logs nothing. Nobody asks again.

**Scenario:** an upload is aborted and cleaned up while the storage is still completing it. The file arrives after that, and no database connection is free for 5 seconds.

| | Files left after two cleanups | Bytes that Parcel counts | Warnings |
| --- | --- | --- | --- |
| Connection free | 0 | 0 | 0 |
| All connections busy for 6 seconds | **1** | 0 | **0** |
| The same with the fix from M7 | 0 | 0 | 0 |

**Why it is not a must-fix:** I reproduced it only with a hook in the filesystem driver, not from outside. From the code, I expect it to be much harder to reach on MinIO, because there the abort waits for the completion. I did not run that.

**Fix:** the last part of the diff above. It gives the check 10 minutes and logs the upload and its storage key if it still fails. The test of this table fails on `820536a` and passes with the fix.

## Nits

### N25. A panic in the storage driver leaves the renewal running

`objects/multipart.go:438` and `:439`. `stopRefusing` is not deferred. The server catches a panic of a request (`httpapi/server.go`, `observe`), but the renewal goes on, and the upload takes no parts until it ends. In my test, the goroutine was still renewing 700 ms after the panic. I know of no driver that panics.

**Fix:** `stopRefusing = sync.OnceFunc(stopRefusing)` and `defer stopRefusing()`, and keep the call after `CompleteMultipart`. I did not run this change.

### N26. A refused completion can keep its lease for up to 15 minutes

`objects/arrived_parts.go:91`. If the row of the upload is locked when a completion is refused, `acceptAgain` gives up after 5 seconds. In my test the answer took 15.0 seconds, and the lease stayed. Until it ends, the upload takes no parts. It can still be completed. This errs on the safe side, and the server logs it. I would leave it.

### N27. With busy connections, the room of refused parts is freed only after 15 minutes

`objects/reservation.go:220`. Freeing a reservation also has 5 seconds. After the runs of M7, 4,302 reservations with 281,935,872 bytes were left on `820536a`, and 4,506 with 295,305,216 bytes with the fix. They count too much, not too little, and their lease of 15 minutes ends them. So a member can block the free room of their own organization for that time. I would leave it.

### N28. Six changes to the new code are not noticed by the tests

| Change that survived | My test that notices it |
| --- | --- |
| A renewal drops the leases of other completions | Two completions of one upload. Both leases stay and both move |
| `stop` does not wait for a renewal that is running | 500 refused completions with a renewal every millisecond. The lease must be `{}` after every answer |
| Renewing goes on after the upload is gone | Abort during the completion. The goroutine must end before the storage answers |
| Renewing ends when the sender leaves | Cancel the request during the completion. The lease must still move |
| One failed renewal ends the renewing | Lock the row of the upload for 6 seconds around a renewal. The lease must move afterwards. I tried this test on the fix, with and without the change |
| A failed check counts as "the upload is over" | None. This change would delete a file that is still needed, so I would add a test with S15 |

**Fix:** add the first five with M7. They are short, and all five pass on `820536a`.

## Answers to the questions

### 1. A completion that takes longer than 15 minutes

**Every part is refused for the whole completion, and the disk matches, as long as the renewals get a connection.** Limiting the disk worked in the sandbox (cgroup `io.max` on a separate disk for each MinIO, 120 reads and 120 writes a second). All runs used PG16, MinIO and the real 15 minutes.

| | **A.** `820536a`, slow disk | **Control.** `4f871cd`, the same | **B.** `820536a`, unchanged binary, 18 s delay for each storage request |
| --- | --- | --- | --- |
| Parts, completed with only the last | 9,999 of 16 KiB | 9,999 of 16 KiB | 60 of 5 MiB |
| Completion took | 16m19s | 16m40s | 18m38s |
| Lease renewed after | 5, 10 and 15 minutes | Never, ended after 15m0s | 5, 10 and 15 minutes |
| Parts refused with `409` | 955 | 893 | 2,135 |
| **Parts accepted** | **0** | **42**, the first after 15m8s | **0** |
| Finished file on the disk | 16,416 | 11,027,808 | 5,243,040 |
| Parcel counts | 16,384 | 16,384 | 5,242,880 |

- In A and the control, the minimum size of a part was lowered to 16 KiB, 96 connections saved small files, 4 sent parts again, and PostgreSQL was not on the slow disk. So the renewals always got a connection, unlike in M7.
- The difference of 32 and 160 bytes is the checksum that MinIO adds, 32 bytes for each MiB.
- MinIO also keeps the overwritten parts with one byte each (999,546 bytes in A) and about 430 bytes of metadata for each file.
- All finished files that I downloaded had the bytes that I had sent.
- The PG18 suite ran at the same time as these three.

### 2. The renewal goroutine

**It ends in every case except a panic (N25), and never adds a lease after its completion has returned.**

| Case | Result |
| --- | --- |
| 40 completions each that succeed, are refused, lose the answer of the storage, or are aborted meanwhile | 7 goroutines before and 7 after each group, none renewing |
| Abort during the completion | The goroutine ended before the storage answered |
| 500 refused completions, renewal every millisecond | The lease was `{}` after every answer and 200 ms after the last |
| The sender leaves | Renewing goes on until the storage answers, then ends |
| Real servers from question 1, 30 seconds after the end | 44, 42 and 46 goroutines before, 28 after |
| Real servers from M7, 30 seconds after the end | 53 and 47 before, 26 after |

**Server shutdown**, with a real server, a renewal every second and a storage that does not answer: after `SIGTERM`, the lease was still renewed while the server waited for its requests. The process was gone after 30.1 seconds, and the lease did not move after that. After a restart, a part got `409` `part_in_progress`, the completion got `200`, and the download was right.

### 3. Completions that race with the expiry

**No published file lost its content.** Two or three completions for each upload, a third of the answers of the storage lost, uploads that expire at a random moment, cleanup running, and the lock of the bucket held at random times.

| | MinIO, PG16 | Versity, PG18 | Filesystem |
| --- | --- | --- | --- |
| Uploads | 104 | 115 | 107 |
| Published | 66 | 76 | 63 |
| **Published without content** | **0** | **0** | **0** |
| Files without an owner, after everything had expired | 0 | Not counted | 0 |

- With the old condition (`expires_at > now()`) in `eraseIfOver`, the same test on MinIO found a published file without content. So the test can find the bug.
- Completions of one upload with different lists of parts: 115 uploads on MinIO and 97 on Versity. Every published file had the content of one of the two lists.

### 4. Test runs

All in the sandbox `parcel-build`, from this worktree. The full suites ran one after the other.

| Run | Result |
| --- | --- |
| `go vet ./...` | Clean |
| Full suite with `-race`, PG18.7 with Versity 1.11.0 | 576 passed, 1 skipped, no data race |
| Full suite with `-race`, PG16.16 with MinIO 2026-12-21 | 577 passed, none skipped, no data race |
| `TestS3Clients` with S3 storage, 14 parts (aws-cli 2.44.8, rclone 1.76.1, restic 0.20.0) | 14 of 14 on MinIO (PG16) and on Versity (PG18) |
| Mutation pass, 17 changes to the changed code | 11 caught, 6 survived (N28) |
| Fix for M7 and S15 with `-race`, tests of uploads, storage and quotas | 109 passed and 1 skipped on Versity (PG18), 110 passed on MinIO (PG16), no data race |
| Fix for M7 and S15, my own tests | 8 of 8 passed |

- The skipped test is `TestAFinishedFileHidesNoParts`. It needs the disk of the storage and ran on MinIO.
- `TestS3Clients` ran from a copy that points the test server at S3 storage, as in reviews 5 and 6.
- **I ran some of my own checks more than once, and these are the reasons.** Two of my tests expected the wrong thing at first. The two tests for M7 and S15 only wrote down what happened at first, so I added the conditions and ran them again on both versions. The race test expired every upload at first and could not find the old bug, so I timed the expiry and held the lock. One mutation ran again because I had deleted its files on the test MinIO. A first try of M7 with one completion was too fast for 15 minutes, so I stopped it after 8 minutes. The shutdown script worked on the third try.
- No test of the repository failed in any of these runs, except where I had changed the code on purpose.

## Not checked

- M7 with parts of 5 MiB, with several rounds, with a real hard drive, or with more than 20 database connections.
- The fix with the full suite. Only the tests of uploads, storage and quotas ran with it.
- S15 on MinIO or from outside.
- Garage, Amazon S3, Cloudflare R2 and RustFS.
- The web app.

## Notes for the lead

- **The branch is behind `main`.** A trial merge with `88da00a` has one conflict, in `docs/readiness.md`. The suites above ran without the changes on `main`, so they should run again after the merge.
- **I cleaned up after the first try of this review.** The failed thread "Verification review 7" had left things running in the sandbox. I stopped its three servers by PID and its five containers (`r7-*`), unmounted its disks, deleted its copies of the source in `/data/r7/mut`, and cleared the Go build cache. Its logs are in `/data/r7/lane-logs`, and its other files are still in `/data/r7`. None of its numbers are in this review.
- **For a few minutes, `/data` had only 4.4 to 4.5 GB free**, below the 5 GB you asked for. I deleted my own files. At the very end it was at 4.8 GB again until I had cleaned up.
