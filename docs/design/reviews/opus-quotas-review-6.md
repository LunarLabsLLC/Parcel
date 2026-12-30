# Organization quotas: security review 6

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas` at `4f871cd`, changes since `2fa4cb9`, after [review 5](opus-quotas-review-5.md). A narrow check of the fix for M5. Review only; the branch was not changed.

## Verdict: NO-GO

**M5 is fixed.** I found no leftover file and no hidden part after senders left, on MinIO and on Versity S3 Gateway.

One must-fix is left, and it answers question 3: **the lease of a completion that is never renewed does matter, with MinIO** (M6). A completion that takes longer than 15 minutes lets parts in again, and they end up uncounted inside the finished file. A sender can make it take that long with their own uploads, on a disk as fast as a hard drive and with a quota of about 12 to 35 GiB.

There is also a rare loss of data in the new cleanup (S14).

**For a GO:** fix M6 (about 25 lines, tested below), or let the owner accept in writing that quotas do not hold with MinIO on slow storage. I would fix S14 in the same commit, because it is one query. The nits can wait.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M6 | Must fix | MinIO: a completion that takes longer than 15 minutes takes parts again and hides them in the finished file | Real server, two ways, real 15 minutes |
| S14 | Should fix | A published file loses its content if its upload expires while two requests complete it | Test, 3 of 3 |
| N23 | Nit | `TestTheStorageFinishesWhatASenderLeaves` fails now and then under load | 1 of 36 runs, and once in a full suite |
| N24 | Nit | Two completions could get the same lease | Closest pair 4 µs apart. Not seen |

Numbers go on from review 5. Paths are relative to `backend/internal/` unless they begin with `docs/`.

## Must fix

### M6. A completion that takes longer than 15 minutes hides parts that nobody counts

`objects/arrived_parts.go:72` (sets the lease once), `objects/reservation.go:23`, `objects/multipart.go:438`, `storage/s3/s3.go:171` to `:181` (one request after the other for each left-out part)

Before it completes an upload, the driver overwrites each left-out part with one byte. An upload can have 9,999 of them. After 15 minutes the lease ends, although the completion is still running. Parcel then stores parts again. If their number was already overwritten, nobody looks at them again. MinIO keeps them in the finished file, and Parcel counts only the listed part.

**Scenario:** someone with `object:write`, on MinIO.

1. Upload many parts, and complete the upload with only the last one. Stay connected.
2. Meanwhile, save small files again and again, to keep the disk busy.
3. After 15 minutes, send the first parts again until the completion ends.

| Run | Left-out parts | First part accepted after | Hidden parts | On the disk of MinIO | Parcel counts |
| --- | --- | --- | --- | --- | --- |
| **A.** Server as reviewed, parts of 5 MiB, 18 s delay for each storage request | 59 | 15m23s | 43 | 230,698,467 | 5,242,880 |
| **B.** No delay. Disk limited to 120 operations a second, 48 connections of one user, default rate limit | 9,999 | 15m02s | 242 | 64,497,276 | 433,152 |
| **B with the fix below** | 9,999 | Never, 847 refused | 0 | 1,056,734 | 433,152 |

- For run B, I lowered the minimum size of a part to 16 KiB in the test server, so that 9,999 parts fit on my disk. Everything else was as reviewed. The parts that I sent again had 256 KiB.
- After the first part had been accepted for 2½ minutes, I lifted the limit of the disk in run B, so that both completions could end.
- Deleting the finished file freed the hidden bytes.

**How much quota it takes.** The time for one left-out part decides, because 15 minutes must pass:

| Disk limited to 120 operations a second | Time for each part | Parts in 15 minutes | Quota |
| --- | --- | --- | --- |
| No other load | 15 to 18 ms | Not reached. 9,999 parts take 3 minutes | – |
| 24 connections with 2 KB files, sandbox busy with other tests | 126 ms | 7,100 | 35 GiB |
| 48 connections, sandbox busy with other tests | 215 ms | 4,200 | 20 GiB |
| 48 connections, sandbox idle | 357 ms | 2,500 | 12 GiB |

By the same sum, storage that needs 90 ms for each request, such as a MinIO in another region, gets there with 9,999 parts (49 GiB) and no load at all. I calculated that and did not run it.

**Why it is a must-fix.** One round takes more than 15 minutes and hides at most about one quota. But the hidden bytes stay until the file is deleted, the room is free again at once, and nothing limits the number of rounds. The limit of the disk is my stand-in for a hard drive.

**What does not help:**

- The 10 minutes after a sender has left are below the 15 minutes. The sender only has to stay connected.
- The S3 API sends a blank every 10 seconds while it completes (`s3api/respond.go:43`), so a proxy with an idle timeout does not end the request.

Versity S3 Gateway is not affected in the same way, because it does not keep left-out parts (review 5, M4).

**Fix:** renew the lease while the storage completes, like `reservation.keep` does for parts. In `refuseParts`, after the transaction:

```go
kept, cancel := context.WithCancel(context.WithoutCancel(ctx))
ended := make(chan struct{})
go func() {
	defer close(ended)
	renewal := time.NewTicker(s.Pace.Renewal)
	defer renewal.Stop()
	for {
		select {
		case <-kept.Done():
			return
		case <-renewal.C:
		}
		if err := s.pool.QueryRow(kept, `
			UPDATE multipart_uploads SET completing_until = array_replace(completing_until, $2, now() + $3::interval)
			WHERE id = $1 RETURNING now() + $3::interval`, uploadID, until, completingLease).Scan(&until); err != nil && kept.Err() == nil {
			s.log.WarnContext(kept, "the lease of a completion could not be renewed", "upload_id", uploadID, "error", err)
		}
	}
}()
stop = func() { cancel(); <-ended }
```

Return `stop` too, and call it right after `s.driver.CompleteMultipart` in `multipart.go:438`, before `acceptAgain`.

- I would not put a time limit on the request to the storage instead. A storage that copies the parts together would then never finish a very large file.
- The test: in the `completing` hook, with a short `Pace.Renewal`, wait until `completing_until[1]` is later than before. It fails on `4f871cd` and passes with the fix.
- Until this is fixed, two sentences are not true: "While an upload is being completed, it takes no parts" (`docs/adr/0011-organization-quotas.md:165`) and "no part is stored while its upload is being completed" (`docs/security/threat-model.md:379`).

## Should fix

### S14. A published file loses its content if its upload expires while two requests complete it

`objects/arrived_parts.go:129` (`eraseIfOver`), called from `objects/multipart.go:435`

`eraseIfOver` asks `findUpload` whether the upload is over. That also says "not found" when the upload has only expired and its row is still there. Another completion may be waiting to publish the same file at that moment.

**Scenario:**

1. Two requests complete the same upload. The first has assembled the file and waits for the lock of the bucket.
2. The upload reaches its seven days.
3. The second request fails, for example because the answer of the storage was lost. It finds no upload and no published file, so it deletes the file.
4. The first request gets the lock. Its transaction began before the upload expired, so it publishes the file and answers `200`.

Every download of that file then breaks off (`unexpected EOF`). In a test with the helpers `holds` and `wantWaiting`, this happened 3 of 3 times. The same test passes on `2fa4cb9`, so `8125873` brought it in.

It needs two completions within the moment of the expiry, so it is very rare. But the file is gone, and the client was told that it is stored.

**Fix:** ask only whether the row is still there. An upload that has expired is cleaned up by `ExpireMultipart` anyway.

```go
var open bool
if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM multipart_uploads WHERE id = $1)`, upload.ID).Scan(&open); err != nil || open {
	return false
}
```

With it, the test passes 3 of 3 times, and so do the tests of late parts and of files that outlive their upload.

## Nits

### N23. `TestTheStorageFinishesWhatASenderLeaves` fails now and then under load

`httpapi/storage_test.go:281`

It failed once in a full suite, and in 1 of 36 runs of its own. In the failed run, the server had saved the upload before it noticed that the sender had left. So there was nothing to abort, and Parcel knew and counted the upload. **This is not a leak.** The test expects an abort that is not always needed.

**Fix:** hold the lock of the bucket while the storage answers, so that the server always notices first:

```go
finish = leaves("POST", "uploads", owner.at("/multipart-uploads"), `{"key":"c"}`)
release := in.holds(`buckets WHERE id = $1`, owner.bucket)
finish()
in.eventually("the storage has no upload that Parcel does not know", func() bool { return aborted.Load() == 1 })
release()
```

With this, 0 of 36 runs failed.

### N24. Two completions could get the same lease

`objects/arrived_parts.go:72`

The lease is known only by its time, and `now()` is the start of the transaction, before it waits for the lock. Two completions that start in the same microsecond would share one value, and `array_remove` would end both. In 300 pairs that I started together, the closest were 4 µs apart and none were equal.

**Fix:** `clock_timestamp()` instead of `now()` in that line. It is read under the lock, so the values differ. I did not run this change.

## Answers to the questions

### 1. Does the stored data match what Parcel counts?

**Yes, after senders leave, on both storages.** To be sure that the test can find the bug, I ran it on `2fa4cb9` first: 66 leftover files with 545,278,209 bytes after 12 seconds.

| Test on `4f871cd` | MinIO, PG16 | Versity, PG18 |
| --- | --- | --- |
| Senders who left while a part was stored, 6 at a time | 532 | 515 |
| Leftovers in `.minio.sys/tmp`, without its trash | 0 bytes of parts | – |
| Bytes on the disk after aborting | 0 | 0 |
| Uploads completed while a part was on its way | 367 | 337 |
| Hidden parts | 0 | 0 |
| Senders who left while a whole file was stored | 237 | 242 |
| Left on the disk, compared with Parcel | 16,821,463 and 16,800,367 bytes. MinIO adds checksums | The same: 65,200,337 bytes |

A finished file can contain a part that was not counted only through M6.

MinIO kept up to 1.1 GB in its trash meanwhile, which is S11 and documented. After a restart of MinIO, the trash was emptied for the first time after 5 minutes, although `MINIO_API_DELETE_CLEANUP_INTERVAL` was 5 seconds.

### 2. Are the 10 minutes bounded correctly?

**Yes.**

| Question | Result |
| --- | --- |
| Is the reserved room always within the quota? | In 1,921 samples during the attacks on MinIO, Parcel counted at most 64,600,367 of 67,108,864 bytes. The disk was never more than 20,941 bytes above that |
| Does the request end after 10 minutes? | Storage that never answers: 761 requests were still open after 9m30s, and all were cancelled at 10m20s. Slow storage: ended after 10m01s |
| Does renewing stop when the storage call ends? | Yes. No reservation was left in any run. Parts whose fate was unknown still counted, until their upload ended |
| Are goroutines and connections released? | See below |

| 1,989 senders who left, while the storage hung | Goroutines | Open files |
| --- | --- | --- |
| Before | 26 | 15 |
| While it hung | 5,949 | 3,965 |
| 8 seconds after it answered again | 45 | 26 |

- Another upload meanwhile answered `201` after 176 ms.
- With storage that works, 5,765 senders who left cost nothing that I could measure 5 seconds later (28 goroutines, 7 MB).
- Before the fix, senders who left held nothing. Now each holds about 3 goroutines and 2 connections for as long as the storage hangs, for at most 10 minutes. I would accept that.

### 3. Are the cleanup after an abort and the lease of a completion correct?

- **The cleanup works**, except for S14. With two completions and an abort at the same time, 84 uploads were completed and 59 aborted on MinIO, and 176 and 132 on Versity. Every completed file had the right content, and no file without an owner stayed.
- **One lease for each completion works.** A refusal ends only its own lease. The list stays short: 49 entries after about 15,000 completions whose sender left.
- **That it is never renewed matters.** See M6.
- **Migration `0032`** keeps a running lease and turns an empty one into `{}`. I tried it on PG18 and PG16 with uploads that were not finished.

### 4. Test runs

All in the sandbox `parcel-build`, from this worktree.

| Run | Result |
| --- | --- |
| `go vet ./...` | Clean |
| Full suite with `-race`, PG18 with Versity | 574 passed, 1 skipped, no data race |
| Full suite with `-race`, PG16 with MinIO | 575 passed, no data race |
| `TestS3Clients`, 14 parts | 14 of 14 on MinIO (PG16) and on Versity (PG18) |
| aws-cli 2.44.8 with the copy script, rclone 1.76.1, restic 0.20.0, real server on MinIO | Pass. No upload or reservation was left |
| Mutation pass, 16 changes to the new rules | 16 caught |
| Both fixes above together, with `-race`, tests of uploads and quotas | 37 of 37 on MinIO (PG16), 36 on Versity (PG18), 1 skipped |

- **I ran some of this more than once, and these are the reasons.** Both full suites at the same time used up the memory, and PG16 was killed before its end. N23 is from that run. I repeated PG16 alone and in full. On PG18, `TestNoOtherCodeOpensConnections` failed because my test program was in the tree. It passes without it.
- Two copy tests of `TestS3Clients` failed at first with `507`, because my disk for MinIO was full. The repeated run passed.
- The skipped test, `TestAFinishedFileHidesNoParts`, needs the disk of the storage. It ran on MinIO.
- `TestS3Clients` ran from a copy that points the test server at S3 storage, as in review 5.

### Documentation

`59b5777`, `e98edc4`, `16736ce` and `308648a` say what review 5 asked for in S12, S13, N19 and N20. N21 and N22 are fixed. Only the two sentences named in M6 are not true yet.

## Not checked

- M6 with a real hard drive, or with storage in another region.
- M6 with parts of 5 MiB and 2,500 left-out parts or more. My disk was too small.
- A request that is older than 24 hours. Its reservation is no longer renewed, even if the storage still takes the part.
- Garage, Amazon S3, Cloudflare R2 and RustFS.
- The web app.

## Notes for the lead

- An earlier run of this review was stopped after 40 minutes. It had left servers and containers running in the sandbox. I stopped them by PID and by name, and used its test program after reading it. Every number here is from my own runs. Its files are still in `/data/r6` of the sandbox.
- To get 5 GB free, I emptied the Go build cache on `/data`. `/data` then had between 5.4 and 9 GB free. `/` had 2.8 GB when I came and has 2.9 GB now. What could be deleted there are images and volumes of others, so I left them.
