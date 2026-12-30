# Organization quotas: security review 3

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas` at `e182f30`, after [review 2](opus-quotas-review-2.md) of `c80355f`. Review only; the branch was not changed.

## Verdict: NO-GO

One must-fix, and only with the S3 storage driver. **Parts that Parcel refuses stay in the storage and count for nothing** (M3). With a quota of 64 MiB, one upload left 157 MB of refused parts in the storage while Parcel counted 1 byte. The rule for S8 opened the easiest way to do this. A second way, ending uploads, is older.

**With the filesystem driver, M2 is closed.** The disk never held more than the quota, with slow readers on all five ways to download. The lock held against everything I tried.

**For a GO:** fix M3. S9 and S10 need a fix or a decision by the owner. The nits can wait.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M3 | Must fix | S3 driver: refused and ended parts stay stored and do not count | Real server, Versity S3 Gateway with PG18 and MinIO with PG16 |
| S9 | Should fix, or accept in writing | A visitor with a share link can stop an owner from publishing | Real handlers, PG18 and PG16 |
| S10 | Should fix, or accept in writing | S3 driver with Versity S3 Gateway: M2 is still open | Real server, PG18 |
| N10 | Nit | Files of decided moderation cases with a reader stay up to an hour without counting | Real handlers, PG18 and PG16 |
| N11 | Nit | A download that was cut off on purpose looks like a damaged file in the log | Real server, PG16 |
| N12 | Nit | The ADR's list of what comes on top of the quotas is not complete | Real server, PG18 |
| N13 | Nit | No test notices when the metrics layer stops passing on `cutReaders` | Mutation pass |

Numbers go on from review 2. Paths are relative to `backend/internal/`.

## Must fix

### M3. With the S3 driver, refused parts stay in the storage and do not count

`storage/s3/s3.go:148-150` (`DeletePart`), `objects/multipart.go:285` (stores), `:306-313` (refuses), `:343-356` (`dropPart`)

`PutPart` stores the part first and checks it afterwards. If the check refuses it, `dropPart` asks the driver to delete it. The filesystem driver does. In the S3 driver, `DeletePart` returns `nil` and does nothing, because S3 has no request to delete one part. The room is given back all the same, and the log says nothing.

**Scenario:** someone with `object:write`. The quota is 67,108,864 bytes.

1. **Refused.** Begin an upload and send part 1 with one byte. Send parts 2 to 31 with 5 MiB − 1 byte each. All 30 get `422`.
2. **Ended.** Send parts of 40 MiB. End each one through `running-uploads/end` when its last byte has been sent. All 4 get `403`. This needs `quota:manage`, which everyone has in their own workspace.

| Storage | Way | Stored without counting | Parcel counts for the upload |
| --- | --- | --- | --- |
| Versity S3 Gateway 1.11.0, PG18 | 30 refused parts | 157,290,496 | 1 byte |
| Versity S3 Gateway 1.11.0, PG18 | 4 ended parts | 167,772,160 | 0 |
| MinIO, PG16 | 30 refused parts | 157,544,448 | 1 byte |
| MinIO, PG16 | 4 ended parts | 167,809,024 | 0 |
| Filesystem driver, PG18 | both | 8,192 and 4,096 | 1 byte and 0 |

- The maintenance does not help: after it had run, the bytes were still there. A new file of 12 MiB was accepted with `201`.
- They go when the upload is aborted, or after seven days.
- By the constants in the code, one upload can hold 10,000 such parts, about 52 GB. Each upload costs the quota one byte and one file. These are calculations, not measurements.
- **The first way is new.** The server at `c80355f` accepted 12 of the 30 parts, counted them, and refused the other 18 with `507`: 62,918,656 bytes stored. The second way worked there too.

**A side effect for honest clients:** a refused part also replaces the saved part with the same number in the storage. Parts 1 (6 MiB) and 2 (4 bytes) were saved. Then part 1 was sent again with 5 bytes and refused. Completing the upload with the saved parts gave `500 internal_error` with Versity S3 Gateway and `409 parts_changed` with MinIO. With the filesystem driver it gave `200` and the right content. Wrong content was never served.

**Fix.** I tried both points together in a copy:

1. Refuse a second small part before it is stored, from `in.Length`. Keep the check in the transaction for parts that arrive at the same time.
2. `DeletePart` of the S3 driver looks for the part in `ListParts`. If the part with this number still has the ETag of the refused part, overwrite it with an empty part. `dropPart` must first check that no saved part has the same number and ETag. Otherwise a repeated part that is refused destroys the saved one.

| With the fix | Versity S3 Gateway | MinIO |
| --- | --- | --- |
| 30 refused parts | 4,096 | 8,192 |
| 4 ended parts | 0 | 20,480 |
| 12 small parts at the same time, 1 accepted | 5,242,880 | 5,275,648 to 5,304,320 |
| Part 1 sent again with 5 bytes, then complete | `200`, right content | `200`, right content |

The `DeletePart` that I tried:

```go
func (d *Driver) DeletePart(ctx context.Context, key, uploadID string, part storage.Part) error {
	number := int32(part.Number)
	pages := s3.NewListPartsPaginator(d.client, &s3.ListPartsInput{Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return translate(err)
		}
		for _, p := range page.Parts {
			if aws.ToInt32(p.PartNumber) == number && strings.Trim(aws.ToString(p.ETag), `"`) == strings.Trim(part.ETag, `"`) {
				_, err := d.client.UploadPart(ctx, &s3.UploadPartInput{Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID, PartNumber: &number, Body: bytes.NewReader(nil), ContentLength: aws.Int64(0)})
				return translate(err)
			}
		}
	}
	return nil
}
```

- Read all pages of `ListParts`. My first version asked for one part after the number before it. When 12 parts arrived at the same time, MinIO kept 1 to 3 of the refused ones.
- aws-cli, rclone and restic passed with the fix on both storages, 24 steps each.
- 48 tests for parts, S3, quotas and storage passed. Two failed, `TestMultipartRefusesBadParts` and `TestPartsAreReservedBeforeTheyAreStored`: they use a second small part to get `checksum_mismatch`, and now get `validation_failed`. They need larger parts.
- Two gaps remain. An ended part with other bytes still replaces the saved one, so completing fails with `409` or `500`. And if a client sends the same number twice at the same time, the overwriting can hit the newer part; I did not test that. Completing would then fail, because the ETag is different.

The other way is to keep the refused bytes reserved until the upload ends. It needs a column, but no second request that can fail. I did not try it.

A test for this has to run against the S3 storage and count what is stored there, not what Parcel counts.

## Should fix

### S9. A visitor with a share link can stop an owner from publishing

`objects/cleanup.go:20-21`, `:82`

This is your question about the stranger. **Yes, it denies service to the owner, within limits.** The threat model names the hour (line 385), but not that someone can repeat it for each version.

**Scenario:** the quota is 64 MiB. The owner replaces a file of 8 MiB every six minutes, for example a nightly build. A visitor opens one slow download of each version.

| | Versions published |
| --- | --- |
| Without the visitor | 16 of 16 |
| With the visitor | 8, then `507 organization_quota_exceeded` with 58,720,256 bytes in `deleting_bytes` |

- I shifted the times in the database instead of waiting. Both versions of PostgreSQL gave the same result.
- Making the bucket private does not end the downloads. The owner cannot see them or end them.
- The owner could publish again 15 minutes later, when the oldest download was cut off.
- It costs the visitor one slow connection for each version. An owner is only affected if the versions of the last hour do not fit into the quota.

**Fix, partly:** give a deleted file the time that a slow but honest line needs, instead of always 55 minutes. In the query of `cleanBatch`:

```sql
created_at <= now() - least($2::interval, interval '5 minutes' + bytes / 65536 * interval '1 second')
```

I tried it on both versions, and all 16 versions were published. It allows 64 KiB in a second, so it changes nothing for files above about 188 MiB. For those, owners need a way to free the room at once, next to `running-uploads/end`. If you want neither, write into the threat model that a visitor can repeat this.

### S10. With Versity S3 Gateway, slow readers still keep deleted files

`storage/s3/s3.go:77` (`Open`), `:106` (`Delete` ignores `cutReaders`)

The gateway keeps a deleted file until its reader is gone, as Parcel did before M2 was fixed. Two files of 30 MiB in each round, quota 67,108,864:

| Round | Kept by the gateway without a name | Parcel counts |
| --- | --- | --- |
| 1 | 62,914,560 | 0 |
| 2 | 94,371,840 | 0 |
| 3 | 157,286,400 | 0 |

There is no end after an hour. **MinIO is not affected:** after I had emptied its trash, the bytes of both files were gone, and both slow readers were still connected. I did not test Garage.

The ADR says that this is up to the storage (line 46). The threat model says that slow downloads cannot fill the disk past the quota (line 366), without this exception. ADR 0002 lists this gateway as tested.

**Fix:** read objects in ranges of a few MiB instead of one long request, so that a deleted object ends the download at the next range. I did not try it. Or name the exception in the threat model and in the table of ADR 0002.

## Nits

- **N10. Decided cases with a reader do not count.** `objects/cleanup.go:155`. `ExpireEvidence` queues the file without its size and organization. If someone is still reading, the file stays up to 55 minutes. Quota 50,331,648, three rounds: 150,994,944 bytes on the disk, used 0, deleting 0. All gone after 56 minutes. An operator has to decide each case, or the retention has to end, so nobody can use this alone. Fix: let `cases.Expire` return the size and the place of the file, and pass them on.
- **N11. The log cannot tell a cut download from a damaged file.** `httpapi/transport/object.go:44`. See [the second flag](#b-the-log-line-of-a-cut-download).
- **N12. The list in the ADR is not complete.** `docs/adr/0011-organization-quotas.md:351` names three things on top of the quotas. Missing are parts that were stored and not saved when the server stopped, and S10. Line 186 and the threat model have the first one.
- **N13. No test covers `cutReaders` in the metrics layer.** `storage/instrumented/instrumented.go:89`. The server always uses this layer. I passed on `false` instead of the value, and all tests of the pass still succeeded. Without the value, the end after an hour never comes. It works today: on a real server the files were cut off. Fix: one test that deletes through `instrumented.Wrap`.

## Your two flags

### (a) A crash between storing a part and saving it

**Acceptable, no change needed in the code.** It needs a crash of the server, and nobody outside can cause one with this.

- Real server, PG18, `kill -9` while parts were being sent, four times with the bucket locked: 201,326,592 bytes on the disk and 0 counted.
- 12 times at random moments with 8 senders: 26 parts without a row, 178,282,496 bytes on the disk and 41,943,040 reserved.
- Aborting the upload freed everything, both times.
- Each crash can leave at most the room of the parts that were running at that moment.

The threat model says so already. Only the list in the ADR needs it (N12).

### (b) The log line of a cut download

**A nit (N11).** 1,000 cut downloads of one file wrote 1,000 `ERROR` lines, `download stopped early` with `unexpected EOF`. A file that I damaged by hand wrote the same line with the same fields. The only way to tell them apart is to look up `object_id`: the cut file is no longer in `objects` and has an `object.delete` in the audit log.

So a visitor can fill the log with false alarms, and a real one gets lost. Fix: when the read ends early, let the filesystem driver check whether the open file still has a name. If not, return an error of its own, and log it as `INFO`.

## The name of a service account in `sent_by`

**No finding. It is consistent with the permission model.** With `member:read` and without `api_key:read`, `sent_by` shows the ID and name of the service account. `GET /service-accounts` needs the same permission and gives the same name (`httpapi/routes.go:330`). The keys of the account need `api_key:read` and answered `403`.

One small effect: if a service account sent the upload, `sent_by` already says whose key it was. So `used_key.owner: null` hides nothing in that row. It still hides the prefix.

## Findings of review 2

| # | Now | Result |
| --- | --- | --- |
| M2 | Closed with the filesystem driver and MinIO. Open with Versity S3 Gateway (S10) | See below |
| S8 | Closed | 300 parts of one byte: 1 accepted. 12 small replacements at the same time, 5 rounds: always exactly 1 small part. The new rule opened M3 |
| N4 | Closed | Two changes to the new check each made a test fail. No probe of my own |
| N5 | Closed | Bucket locked for 9 seconds while the client left: 900,000 bytes reserved, then deleting, then gone. Server killed after a whole file was stored: 12,582,912 bytes count until the cleanup |
| N6 | Closed | See below |
| N7, N8 | Closed | The contract has the right text |
| N9 | Open | Now [issue 64](https://github.com/LunarLabsLLC/Parcel/issues/64), as the ADR says |

### M2 again

Real server, a disk of its own, quota 67,108,864, files of 12 MiB. Slow readers over REST, S3, signed URL, public URL and share link. Deleting over REST and S3, and replacing over both.

| Run | Accepted | Refused | Most on the disk |
| --- | --- | --- | --- |
| PG18, 5 minutes, times shifted in the database | 15 files, 188,743,680 bytes | 135 | 63,016,960 |
| PG16, the same | 14 files, 176,160,768 bytes | 135 | 63,012,864 |
| PG18, 62 minutes, nothing shifted | 10 files, 125,829,120 bytes | 741 | 62,988,288 |
| PG16, the same | 10 files, 125,829,120 bytes | 741 | 62,988,288 |

There were never bytes on the disk without a name.

In the 62 minutes, the first five files were accepted within seconds, and then nothing more until the hour was over. The downloads were cut off after 57 to 59 minutes, with 7 of 12 MiB sent, and the next five files were accepted. After that, uploads were refused again.

### The lock

| Attack | Result |
| --- | --- |
| Opening and deleting at the same time, two drivers on one directory, `-race` | 18,806 opens, 7,482 of them not found. No wrong content, and no open file without a name |
| A client that never reads | The server let go after 60 seconds |
| 300 readers | The file stayed until the last one had left. No open file was left over |
| 1,000 readers of one public file | 1,001 open files, 108 MB of memory. It counted all the time. At the end the room was free at once, and all files were closed 21 seconds later |
| Two servers on one disk | The second one could not delete a file that the first one was sending |
| New downloads after the deletion | `404` over public, share and signed links, so nobody can extend the hour |
| Upgrade from `c80355f` with real binaries, `kill -9`, both versions | The migration ran, waiting files kept counting, and an old upload with two small parts could be completed after one was replaced with a large part |

### N6: who sees what in `running-uploads`

Both versions of PostgreSQL gave the same result.

| Caller | Result |
| --- | --- |
| Only `quota:manage` | No sender, prefix or owner |
| With `member:read` | The sender |
| With `api_key:read` | Prefix and owner |
| With `audit:read` | Nothing more |
| Owner, Admin | `200` |
| Developer, Viewer | `403` |
| Owner of another organization, operator | `404` |
| Visitor, API key | `401`, `403` |
| IDs of another organization, ended from the own one | `not_running`, and all 4 uploads went on |

## Test runs

| Suite, with `-race` | PG18 | PG16 |
| --- | --- | --- |
| `httpapi` | 423 passed, 0 failed, 0 skipped | 423 passed, 0 failed, 0 skipped |
| All other packages | 130 passed, 0 failed, 0 skipped | 130 passed, 0 failed, 0 skipped |

No data race. `TestS3Clients` ran with all 14 subtests, `TMPDIR` on `/data`. `go vet` had nothing to say.

**Real clients against a real server:** aws-cli 2.44.8, rclone 1.76.1 and restic 0.20.0, with the filesystem driver and with MinIO. Chunks of 5 MB and 5 MiB, exact multiples, streams of unknown size, server copies, replacing, and a restic backup with a full check and restore. Every step passed, and the content was equal. No upload and no reservation was left.

**Mutation pass:** I changed 26 rules one at a time, in a copy, 13 on each version. They cover the lock, the hour, small parts, renewing, lost reservations, sizes of failed files, migration 0029 and what `running-uploads` hides. A test failed for 25. The last one is N13.

## Not checked

- The web app.
- S10 with Garage, Amazon S3 and Cloudflare R2. M3 there follows from the code of Parcel, but I did not run it.
- The fix for S10, and the second way to fix M3.
- S9 in real time. I shifted the times in the database.
