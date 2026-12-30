# Organization quotas: security review 5

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas` at `2fa4cb9`, changes since `59978e7`, after [review 4](opus-quotas-review-4.md). Review only; the branch was not changed.

## Verdict: NO-GO

One must-fix, and only with MinIO. **A sender who leaves while a part is being stored leaves that part on the disk of MinIO, and Parcel stops counting it** (M5). With a quota of 64 MiB, 70 seconds of this left 8,699,251,968 bytes while Parcel counted 1,601. They were still there after 33 minutes. In rare cases the same moment hides a part in the finished file for good, which is the rest of the race in M4.

The code path is older than these changes, and the fix that review 4 proposed did not cover it.

**M4 is closed for parts that are left out. N15, N16 and N17 are closed. S11, N14 and N18 are documented as asked.** I found no way to use `completing_until` against another person's upload.

**For a GO:** fix M5 (about 10 lines, tried below), or let the owner accept in writing that quotas do not hold with MinIO. S12 and S13 need a few sentences in the docs. The nits can wait.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M5 | Must fix | MinIO: a sender who leaves while a part is being stored leaves bytes that nobody counts | Real server, MinIO with PG16 |
| S12 | Should fix, or accept in writing | Garage keeps deleted, replaced and left-out data for about 10 minutes. It does not count, and no document says so | Real server, Garage with PG18 |
| S13 | Should fix | After the update, credentials with the rights documented so far break every multipart completion with `500` | Real server, MinIO |
| N19 | Nit | The "single byte" of a left-out part is about 9 KB and 2 files on the disk of MinIO | Real server, MinIO with PG16 |
| N20 | Nit | A completion that fails has already destroyed the left-out parts, and the API still lists them | Real server, MinIO and Versity |
| N21 | Nit | Two refused completions at the same time can close an upload for parts for up to 15 minutes | Real server, MinIO and Versity |
| N22 | Nit | Two of the new rules have no test | Mutation pass |

Numbers go on from review 4. Paths are relative to `backend/internal/` unless they begin with `docs/`.

## Must fix

### M5. With MinIO, a sender who leaves while a part is being stored leaves bytes that nobody counts

`storage/s3/s3.go:139` (`UploadPart` runs with the context of the sender's request), `objects/multipart.go:276` to `:278` (gives the room back), `objects/arrived_parts.go:112` (`staysStored`)

The S3 driver first writes the part to its spool directory and then sends it to the storage. If the sender closes the connection during that second step, Parcel cancels its own request to the storage and gives the room back. MinIO is then in one of two states.

**a) The part stays as a leftover file.** MinIO keeps it in `.minio.sys/tmp/<id>`, not in its trash.

Scenario: someone with `object:write`. The quota is 67,108,864 bytes.

1. Begin an upload and send a part of 8 MiB.
2. Close the connection after the last byte, while Parcel hands the part to MinIO.
3. Repeat, with 6 senders at the same time.

| Run | Leftover files | Bytes left | Parcel counts |
| --- | --- | --- | --- |
| 8 senders, once each, uploads aborted and cleaned up | 8 | 67,110,912 | 0 |
| 6 senders, 70 seconds | 1,037 | 8,699,251,968 | 1,601 |

- Three other runs left 130, 208 and 258 files, up to 2,164,326,912 bytes. My first run filled the disk in less than a minute, and MinIO then refused to store anything (`507 XMinioStorageFull`).
- The files were still there after 33 minutes. A restart of MinIO removed them.
- MinIO's settings, read with `mc`, are `stale_uploads_expiry=24h` and `stale_uploads_cleanup_interval=6h`. With both at one minute the files were gone after about 3 minutes. That is no way out, because by its description the setting also ends unfinished uploads of that age. I did not wait 24 hours.
- `MINIO_API_DELETE_CLEANUP_INTERVAL`, which S11 recommends, does not help here.
- Uploads in one request leave nothing.

**b) The part is stored after all, and ends up hidden in the finished file.** This happens when MinIO commits the part in the moment in which the sender leaves. The room is given back at once, so completing with part 1 only is accepted, and the late part can arrive after Parcel has read the list of parts.

| Path between Parcel and MinIO | Uploads finished | Hidden parts of 8 MiB |
| --- | --- | --- |
| Small delay proxy, 10 ms round trip, 1 Gbit/s, under load | 553 | 3 |
| HAProxy 3.4.11, default settings | 456 and 1,070 | 1 and 2 |
| Direct, under load | 501 | 1 |
| Seven other runs | 4,515 | 0 |

That is 7 parts in 7,095 uploads: 58,722,048 bytes that stay until the file is deleted. It is too rare to fill a disk quickly, but it has no time limit, and Parcel does not show it.

**Other storage.** After 329 uploads, Versity S3 Gateway stored 24 parts (201 MB) more than Parcel counted. The next cleanup removed them, about a minute later. Garage hid no part in 261 uploads.

**Fix.** Let the request to the storage outlive the sender, but not the reservation. I tried this in a copy:

```go
const afterSender = 10 * time.Minute

func outlive(sender context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(sender))
	stop := context.AfterFunc(sender, func() { time.AfterFunc(afterSender, cancel) })
	return ctx, func() { stop(); cancel() }
}
```

In `PutPart`, inside the callback of `spool`:

```go
ctx, stop := outlive(ctx)
defer stop()
```

The 10 minutes must stay below the 15 minutes of the reservation, because `room.keep` stops renewing it when the sender leaves.

| With the fix, same attacks on MinIO | Result |
| --- | --- |
| Hidden parts | 0 in 3,829 uploads |
| Leftover files | 0 in every run |
| Tests, PG18 with Versity: `httpapi`, `storage`, `objects`, without `-race` | Pass |
| Tests, PG16 with MinIO: parts, uploads, S3 and quotas, without `-race` | Pass |

The fix needs a test: close the connection while a slow storage takes the part, then check that the storage request ends normally and that the room is held until then. A crash of Parcel at this point can still leave one part for each running upload. The ADR already names that.

## Should fix, or accept in writing

### S12. Garage keeps deleted, replaced and left-out data for about 10 minutes, and nobody counts it

`docs/adr/0011-organization-quotas.md:361` (the "six things on top"), `docs/storage/s3-compatibility.md:33`, `docs/adr/0002-storage-abstraction.md:105`

This is S11 with another server. Overwriting a left-out part makes it one byte in the API at once, but Garage deletes the old blocks later.

**Scenario:** Garage 2.5.0, quota 67,108,864 bytes. Send 8 uploads, each with a left-out part of 50 MiB, first over REST and then over S3. Garage stored 838,890,442 bytes more, and Parcel counted 16. About 10 minutes later, 835 MiB were still there. Less than two minutes after that, 32 MiB were left.

It ends by itself, so it is no must-fix. But the ADR says that the quotas bound the storage "with six things on top", and this is a seventh. The compatibility page lists Garage as passed, without a note.

**Fix:** name it in the list of the ADR, in the gaps of `docs/security/threat-model.md:385` and in both compatibility tables, and tell operators to leave free space. I did not look for a setting of Garage that shortens it.

### S13. Credentials with the rights documented so far break every multipart completion after the update

`storage/s3/s3.go:161` (`ListParts`), `docs/storage/s3-compatibility.md:24`, `docs/adr/0011-organization-quotas.md:321` (Migration)

Completing now needs `s3:ListMultipartUploadParts`. The list of rights has it, but nothing tells an operator who already runs Parcel to add it.

**Scenario:** MinIO with a key that has exactly the rights that `main` documents.

- Uploads in one request still answer `201`.
- Completing a multipart upload answers `500 internal_error`. The log says `ListParts` and `AccessDenied`.
- With `s3:ListMultipartUploadParts` added, completing answers `200`.

So small files keep working, and every multipart upload fails until someone reads the log.

**Fix:** say under "Migration" in the ADR and in the update notes: add `s3:ListMultipartUploadParts` before the update.

## Nits

### N19. The "single byte" of a left-out part is about 9 KB and 2 files on the disk of MinIO

`storage/s3/s3.go:172`

I made 12 uploads with 10 left-out parts each. The parts of 5 MiB were made with `UploadPartCopy`, so the client sent almost nothing. This took 18 seconds.

| | Allocated on the disk | Files | Parcel counts |
| --- | --- | --- | --- |
| 120 left-out parts in 12 files | 1,228,800 | 266 | 12 bytes, 12 files |
| 12 ordinary files of 1 byte | 147,456 | | 12 bytes, 12 files |

That is about 9,000 bytes for each left-out part, less than an ordinary file of 1 byte uses. **It is bounded, and I would not change the code.** Every left-out part needs 5 MiB of free room while its upload is open. With a quota of 64 MiB that is 12 for each file, so about 110 KB for a file that counts 1 byte. A limit of files bounds the total.

**Fix:** one sentence in the list of the ADR, next to the trash of MinIO.

### N20. A completion that fails has already destroyed the left-out parts, and the API still lists them

`storage/s3/s3.go:183` (`shrinkLeftOut` runs before `CompleteMultipartUpload`)

**Scenario:** an upload with parts 1, 2 and 3. Complete it with 1 and 3, while the storage answers `500` to `CompleteMultipartUpload`.

1. The API still lists part 2 with 5,242,880 bytes. The storage has 1 byte.
2. Completing with 1, 2 and 3 answers `409 parts_changed`, every time.
3. Sending part 2 again answers `409 part_in_progress` for up to 15 minutes. After that it works.

No wrong content was ever published. Only a client that changes its list after a failure notices this.

**Fix:** say in the contract (`packages/contracts/openapi.yaml:3314`) that parts left out of a completion are gone, also when it fails.

### N21. Two refused completions at the same time can close an upload for parts for up to 15 minutes

`objects/arrived_parts.go:88` (sets `completing_until` back to the value from before)

The second completion remembers the lease of the first one as "before". The first one ends, but its own update no longer matches. Then the second one ends and puts back the lease of the first, which nobody clears.

**Scenario:** take the upload from N20 and send its full list twice at the same moment. Both answer `409 parts_changed`. After 14 of 20 pairs on MinIO and 15 of 20 on Versity, the lease was still set and the upload refused parts with `409 part_in_progress`, although nothing was running. The ADR says that the lease is cleared when the storage refuses the list.

Only someone who may write to that upload can do this. An owner who hits it can begin a new upload.

**Fix:** keep the earlier lease only when its completion may still be running. For example, count the running completions instead of remembering a time.

### N22. Two of the new rules have no test

| Change that no test noticed | Place |
| --- | --- |
| `completingLease` is 15 seconds instead of 15 minutes | `objects/reservation.go:23` |
| `AND p.number = u.number` is gone, so any saved part hides every small part that was not saved | `objects/arrived_parts.go:100` |

**Fix:** one test that reads the lease after a completion without an answer, and one more case in the test of N17: a saved large part with another number must not lift the refusal.

## What I checked, and what held

### M4: parts that are left out

8 uploads with a left-out part of 50 MiB, over REST and then over S3. The content was right in all of them, and there was no `ERROR` line.

| Storage | Bytes added, REST | Bytes added, S3 | Parcel counts |
| --- | --- | --- | --- |
| MinIO, without its trash | 4,072 | 4,072 | 8, then 16 |
| MinIO, trash | 419,444,304 | the same again | – |
| Versity S3 Gateway | 8 | 8 | 8, then 16 |
| Garage | 419,445,228 | 419,445,214 | 8, then 16 |

MinIO emptied the trash by itself after 5 minutes, as S11 says. Garage is S12. The variant with a race is M5 b.

### `completing_until`

The results were the same with Versity on PG18 and with MinIO on PG16.

| Attack | Result |
| --- | --- |
| Completing someone else's upload: other organization, foreign S3 key, read-only key, visitor | `404`, `404 NoSuchUpload`, `403`, `401`. None sets the lease |
| Completing with a wrong list | `422`, and it sets no lease |
| Announcing a part and never sending its last byte | Does not block completing (`200`) |
| Sending 16 MiB again and again with a signed URL for one part, 3 and 8 at a time | The owner completed after 1.1 to 2.2 seconds, in 3 to 5 tries |
| Two completions with different lists at the same time, 60 rounds on each storage | No file with wrong content |

**After a crash or a lost answer, only new parts are blocked.** I tried a storage that hangs while the client leaves, and `kill -9` during completing. Both left a lease of about 15 minutes.

- Completing again answered `200` at once, with the right content.
- Aborting answered `204`, and a new upload of the same file worked at once.
- Parts answered `409 part_in_progress` until the lease ended, and `200` after that.

So the 15 minutes only hurt a client that has to send a part again. I would keep them.

### The flaky test

**The reasoning is right, and the 404 is harmless.** The key check and the permission check are two queries, and both require that the account is not disabled. If it is disabled between them, the second one finds nothing and answers `404`. It can only refuse. The answer has the same body as for a bucket that does not exist.

I disabled 96 accounts during an upload: 95 got `401`, 1 got `404`. No file was stored, no room stayed reserved, and every later request got `401`.

### The other fixes

| # | State | Evidence |
| --- | --- | --- |
| N15 | Closed | A broken storage connection gives `500` and an `ERROR` line. A client that breaks off is still told so. Three mutants were caught |
| N16 | Closed | Parts sent during completing get `409`. I saw no `500` |
| N17 | Closed | A large part that replaces the small one lifts the refusal. The missing case is N22 |
| S11, N14, N18 | Documented | The texts match what I measured in review 4 |

## Test runs

All in the sandbox `parcel-build`, from this worktree.

| Run | Result |
| --- | --- |
| `go vet ./...` | Clean |
| Full suite with `-race`, PG18 with Versity | 571 tests passed, 1 skipped, no data race |
| Full suite with `-race`, PG16 with MinIO | 571 tests passed, 1 failed, no data race |
| `TestS3Clients`, 14 parts | 14 of 14 on the filesystem driver, MinIO (PG16), Versity (PG18) and Garage (PG18) |
| aws-cli 2.44.8 with the copy script, rclone 1.76.1, restic 0.20.0, real servers | Pass on MinIO with PG16 and Versity with PG18. No upload or reservation was left |
| Mutation pass, 19 changes to the new rules | 17 caught, 2 not (N22) |
| Sums of all buckets counted again after the attacks | 28, 13 and 5 buckets, none wrong |

- **The one failure was my fault.** `TestPartsOnS3StorageCountUntilTheirUploadEnds` got `507 XMinioStorageFull`, because the attack of M5 had filled the disk. With free space, it passed 5 of 5 times with `-race`. I did not repeat the whole PG16 suite.
- The skipped test, `TestAFinishedFileHidesNoParts`, needs the disk of the storage. It ran on MinIO, and passed 5 of 5 times with `-race`.
- Some mutants and client runs also hit the full disk. I repeated them, and only the repeated runs count here.
- For MinIO, Versity and Garage I ran `TestS3Clients` from a copy of the repository that points the test server at S3 storage. The branch runs it on the filesystem driver only.

## Not checked

- Amazon S3, Cloudflare R2 and RustFS.
- Whether the leftovers of M5 go after 24 hours. I read the setting and saw it work at one minute.
- Completing with thousands of left-out parts. Each needs one request, about 15 ms on a local MinIO, and nothing renews the lease meanwhile.
- Aborting in the same moment as completing.
- Settings of Garage.
- The web app. S9 and N10 to N13 were not tried again.
