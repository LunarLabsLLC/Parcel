# Sums of deleted files: security review 1

Reviewer: Claude Opus 5.6. Issue #64, branch `perf/deleting-sums` at `17b3b66`, changes since `03f5f54`. Read against ADR 0011, the threat model and the seven reviews of organization quotas.

## Verdict: GO with the fix in `5e245ee`

**`17b3b66` alone is a NO-GO.** It had one must-fix (M1): one member with a large bucket could hold up the cleanup of every organization with four requests at a time. The fix has three lines and a test. The brief allows that for a must-fix, so I added it in `5e245ee`. **I wrote it myself, so someone else should read it before the merge.**

**I found no way to make the sums drift**, and so no way around a quota. They matched the rows after about 3,900 database connections had been cut in the middle of uploads, deletions, decisions and cleanups, and after a server was killed and upgraded under load. PostgreSQL reported no deadlock.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M1 | Must fix, **fixed in `5e245ee`** | One busy bucket stops the cleanup for all organizations | Test on `main`, on the branch and with the fix |
| S1 | Should fix, mostly also on `main` | Three other maintenance tasks still wait for a busy bucket, and one stops at the first wrong bucket | Test on `main` and on the branch |
| N1 | Nit | Without a limit, a lost database connection also leaves a file that nobody counts | Test |
| N2 | Nit | The guides do not say how to notice that an old server kept running | Both servers on one database |
| N3 | Nit | The cleanup is two to three times slower on Postgres 18 too | Measured |
| N4 | Nit | Two rules of this change have no test | Mutation pass, tests tried |

Paths are relative to `backend/internal/` unless they begin with `docs/`. Line numbers are those of `5e245ee`.

## Must fix

### M1. One busy bucket stops the cleanup for all organizations

`objects/cleanup.go:135` (`finish`), called from `:130`

The cleanup now locks a bucket before it removes the rows of its files, and it waited for that lock without a limit. One task cleans up for all organizations, one bucket after the other. On `main` it does not lock buckets.

**Scenario:** someone who may change a bucket, on an instance that allows public sharing and scans public files, which is the default with a scanner.

1. Fill a bucket with many small files.
2. Change its visibility again and again, with four requests at a time. Each change updates every file under the lock of the bucket. With 300,000 files, one took 3.8 seconds.
3. Delete a file now and then, so that each run of the cleanup has one from this bucket.

The files of all other organizations wait behind it. They count until they are gone, so organizations at their limit cannot upload, however long ago they deleted something. The tasks that come after the cleanup in the same run wait too.

| | `main` | `17b3b66` | With the fix |
| --- | --- | --- | --- |
| Cleanup of 1,000 files of another organization, 100,000 files in the busy bucket, PG16 | 0.5 s | **Not done after 45 s**, 307 left | 12.0 s |
| The same, PG18 | – | – | 12.9 s |
| Four runs with one file each, 150,000 files in the busy bucket, PG18 | 2 to 13 ms | **1.1 to 10.9 s** | 1.0 to 1.1 s |
| Three runs, 300,000 files in the busy bucket, PG18 | – | **5.7 to 35.6 s** | – |

- I turned on the scan of public files in the database of the test. No scanner ran.
- Another test suite ran beside these measurements, so read them as sizes and not as exact times.

**Fix, in `5e245ee`:** the transaction waits one second at most, and then the cleanup goes on with the next bucket. `CleanUp` already went on after an error. The rows of the busy bucket stay and count until the next attempt.

```diff
 	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
+		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '1s'`); err != nil {
+			return err
+		}
```

`TestABusyBucketDoesNotStopTheCleanupOfOthers` fails without these lines and passes with them.

**What it does not do:**

- Each busy bucket can still cost one second for every 100 files. Four busy buckets make that four seconds.
- The files of a busy bucket wait 5 minutes for the next attempt, then 10, and up to 5 hours if it is busy each time. Only its own organization notices.
- The log then says `maintenance task failed` with `canceling statement due to lock timeout`.

## Should fix

### S1. Other maintenance tasks still wait for a busy bucket

`objects/reservation.go:270`, `objects/cleanup.go:208` and `:246`

`ExpireReservations`, `ExpireEvidence` and `ExpireMultipart` lock buckets without a limit too, and run one after the other in the same task as the cleanup. For reservations and multipart uploads, `main` does the same. For evidence, the lock is new.

- **Waiting:** on `main`, with a bucket locked by a test and an expired reservation or multipart upload in it, the whole maintenance was still waiting after 6 seconds. So the scenario of M1 is possible without this change, but it takes preparation: a multipart upload expires after seven days, and a reservation is left over only when an upload cannot be settled.
- **Stopping:** `ExpireReservations` returns at the first error. I made `reserved_bytes` of one of six organizations too low by hand. In every run, on `main` and on the branch, the expired reservations of one or two other organizations stayed after three rounds of maintenance. Only numbers that are already wrong cause this, and I found no way to get there through the API.

**Fix:** the same timeout in these three, and collect the errors and go on, as `CleanUp` does.

## Nits

### N1. A lost connection also leaves a file that nobody counts

`objects/cleanup.go:50`, `objects/reservation.go:247`, `docs/adr/0011-organization-quotas.md:50`

This is the second open point of the implementer. The ADR says that without a limit a file counts for nobody "if the server stops before that". A database connection that breaks while the failed upload is being settled does the same. In the test, 50,000 bytes were on the disk, the row had 0 bytes, and it was due in 23 hours. The log said that "the space of a failed upload stays reserved until its lease ends", but nothing was reserved.

It is acceptable: there is no limit to get around. Only a limit that is set within those 24 hours starts too low, and the file is deleted in the end. With a limit, the reservation keeps the room and the file counts when it ends. Add the case to the ADR.

### N2. How to notice that an old server kept running

`docs/self-hosting/single-node.md:472`, `docs/adr/0011-organization-quotas.md`, "Migration"

The instruction to stop old servers is right. I ran an old and a new server on one database under load, twice on PG18 and once on PG16. After 6 seconds, every sum was 6 to 12% lower than its rows. So **the quotas let too much in until someone counts again**. The recount corrected all of them.

The guide could add how to recognize it:

- The old server answers `500` for buckets, and logs `function deleting_bytes(uuid, uuid) does not exist`.
- The new one can log `buckets_deleting_not_negative` for a bucket whose sum is too low.

### N3. The cleanup is slower on both versions

`docs/adr/0011-organization-quotas.md`, "Consequences"

The ADR says 1.0 second instead of 0.9 on Postgres 18, measured once. I could not repeat that:

| Cleanup of | PG16, `main` | PG16, branch | PG18, `main` | PG18, branch |
| --- | --- | --- | --- | --- |
| 5,000 files of 41 buckets, 200,000 others wait, two runs | 0.5 and 0.8 s | 1.0 and 1.3 s | 0.5 and 0.7 s | 1.4 and 1.5 s |
| 5,000 files of 5,000 buckets, 200,000 others wait | 0.4 s | 2.3 s | 1.1 s | 2.2 s |
| 50,000 files of 41 buckets | 5.5 s | 12.5 s | 7.0 s | 15.0 s |

That is no problem. The time grows in step with the number of files, and even the slowest case cleans up more than 2,000 files in a second. Only the sentence should change.

### N4. Two rules have no test

I made 7 changes to the code, apart from the 36 of the implementer. The tests noticed 5. The code is right in both other places, on PG16 and PG18:

| Change that no test noticed | What it would do | Test that finds it |
| --- | --- | --- |
| `objects/reservation.go:254`: drop expired reservations of deleted buckets without looking for a stored file | The file counts for nobody until it is deleted | Reservation with a stored file, delete the bucket, let the reservation end, expect the bytes in `deleting_bytes` |
| `moderation/cases/cases.go:427`: count every kept file and not only those of open cases | The sum stays too high | Dismiss a case, place a hold, delete the file, expect 0 |

I tried both tests. They pass, and each fails with its change. To see whether a test of the repository notices, I ran those about uploads, quotas, buckets and deleted files for the first change, and those about moderation and deleted files for the second, not the full suite.

## The other open points of the implementer

- **Two changes that survive.** I agree that they are harmless. The cleanup can take a row that still holds a reservation in the last 15 minutes of a reservation that was renewed for 24 hours. I made it do that: the sums stayed right, on both versions.
- **Old servers.** See N2.

## What I checked

### 1. Drift

I read every place that adds, changes or removes a row that counts: replacing, copying, deleting, aborting, completing, failing uploads, ending reservations, the cleanup, waiting for a reader, moderation, evidence, bucket deletion and recount. Each one changes the sum in the same transaction and under the lock of the bucket or of its row in `deleted_buckets`. The one write without that lock (`countUnpublished`) only touches rows that do not count yet, and it cannot bring back a row whose reservation has ended.

Then I cut random database connections during load, while two maintenance loops ran:

| Load | Version | Connections cut | Requests | Sums and rows |
| --- | --- | --- | --- | --- |
| Uploads, deletions, aborts, with a limit | PG18, PG16 | 891, 885 | 838, 865 | Equal |
| The same without a limit | PG18, PG16 | 651, 688 | 722, 774 | Equal |
| Buckets that are deleted during uploads and decisions | PG18, PG16 | 398, 406 | 44 and 38 buckets deleted, 13 and 11 cases decided | Equal |

- In the first two rows, every file on the disk had a row that knows it.
- After everything had expired, no row, no sum and no deleted bucket was left.

### 2. Locks

The order is the one of ADR 0011: bucket, then its files, cases and reservations. The row in `deleted_buckets` takes the place of the bucket. A cleanup that waits for a bucket that is being deleted finds that row afterwards. Nothing locks it before the bucket.

### 3. The migration on a live database

I used the real servers, 8 clients that upload, delete and abort, and 100,000 more waiting files.

- **Killed and upgraded:** the old server got `SIGKILL` under load and the new one started. That took 0.5 seconds on PG18 and 0.7 on PG16, with the migration. After 6 more seconds of load, all sums, used bytes and reserved bytes were right.
- **With the old server still running:** the migration waited for open transactions and finished in 1.0 to 1.6 seconds. See N2 for what happened after that.

### 4. The goal of the issue

With 200,000 waiting files, an upload took 6.6 ms on PG18 and 5.2 ms on PG16, and 7.7 and 5.0 ms in an organization without any. The list of 41 buckets took 6.1 and 3.8 ms. The number of waiting files no longer matters.

### 5. Test runs

All in the sandbox `parcel-build`.

| Run | Result |
| --- | --- |
| Full suite of `./backend/...` with `-race`, PG18.7, `17b3b66` without the fix | Passed, except `TestS3Clients`: the test storage was full |
| `TestS3Clients` alone with `-race`, PG18, with the fix | Passed |
| Full suite with `-race`, PG16.16, `5e245ee` | 29 packages passed. `httpapi`: 487 tests passed, 1 skipped, no data race |
| The same, first try | Three tests of `httpapi` failed while the disk was full, see below |
| Those three alone with `-race`, PG16, with the fix, three times | Passed each time |
| Tests of uploads, quotas, buckets, cleanup, cases, evidence and parts with `-race`, PG18, with the fix | 127 passed, 1 skipped, no data race |
| `go vet ./backend/...`, and `golangci-lint` on `objects` and `httpapi` | Clean |

- **One failure has no explanation.** In the first try on PG16, `TestPartsOnS3StorageCountUntilTheirUploadEnds` got `200` for a part whose reservation had just expired, and expected `408 upload_timeout`. The bytes that the test compares after that were right, so nothing drifted. I could not make it happen again: 13 runs of the test with the fix and 9 on `main`, then the step alone 2,368 times with the fix and 2,308 times on `main`, on disk and on S3 storage, partly under load. So I cannot say whether this branch has anything to do with it. **If CI shows it again, it needs a closer look.**
- The other two got `507 storage_full`, because the disk of the sandbox was full. My copies and the Go build cache had filled it. I kept only the last 45 lines of that try, so I ran all of it again.
- The skipped test is `TestAFinishedFileHidesNoParts`. It needs the disk of the storage.
- Another suite also ran beside the measurements of N3 and of section 4, so those are sizes too and not exact times.

## Not checked

- M1 from outside with a real scanner, and with more than four requests at a time.
- S1 as an attack. I read that part, and tested only the waiting and the stopping.
- The loads with cut connections on S3 storage. The tests of the branch cover S3 without them.
- The full suite on PG18 with the fix. Only the tests in the table ran there.
- The web app. Its change is one label.

## Notes for the lead

- **I deleted about 4 GB of the shared Go build cache in the sandbox** when its disk was full. It held only compiled output that nobody had used for an hour. The next build there takes longer.
- I started five containers that were stopped (`pg16`, and `postgres`, `s3`, `dex` and `clamav` of `parcel-test`), and stopped them again at the end.
