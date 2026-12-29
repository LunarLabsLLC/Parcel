# Organization quotas: security review 4

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas` at `59978e7`, after [review 3](opus-quotas-review-3.md) of `e182f30`. Review only; the branch was not changed.

## Verdict: NO-GO

One must-fix, and only with MinIO. **Parts that are left out when an upload is completed stay inside the finished file and count for nothing** (M4). With a quota of 64 MiB, 8 uploads left 419,692,544 bytes in MinIO while Parcel counted 8 bytes. This is older than the branch: the server at `e182f30` does the same.

**M3, S10 and N10 to N13 are closed, and S9 is closed as far as the ADR says.** With the filesystem driver and Versity S3 Gateway, I found no way past the quota that the ADR does not name.

**For a GO:** fix M4, or let the owner accept in writing that quotas do not hold with MinIO. S11 needs a fix or the same decision. The nits can wait.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M4 | Must fix | MinIO: parts left out at completing stay stored and do not count | Real server, MinIO with PG16 |
| S11 | Should fix, or accept in writing | MinIO: replaced parts stay in its trash for up to 5 minutes and do not count | Real server, MinIO with PG16 |
| N14 | Nit | After a crash, `aws s3 cp` now fails where it used to survive | Real aws-cli, Versity S3 Gateway with PG18 |
| N15 | Nit | A broken connection to the storage is blamed on the client and not logged | Real server, both storages |
| N16 | Nit | Versity S3 Gateway: a part sent while its upload completes can answer `500` | Real server, PG18 |
| N17 | Nit | A small part whose answer was lost still blocks the last part after it was replaced with a large one | Real server, PG18 |
| N18 | Nit | The ADR says that a visitor can block publishing for files above 188 MiB. It also works with smaller ones | Real server, PG18 and PG16 |

Numbers go on from review 3. Paths are relative to `backend/internal/`.

## Must fix

### M4. With MinIO, parts that are left out at completing stay stored and do not count

`storage/s3/s3.go:159` (`CompleteMultipart`), `objects/multipart.go:429` (completes), `:450` and `:522` (`dropUpload` gives all parts back)

A client may complete an upload with only some of its saved parts. Parcel then publishes the listed ones and stops counting the others. Versity S3 Gateway and the filesystem driver delete the others. MinIO keeps them on its disk, next to the finished object, until the object is deleted.

**Scenario:** someone with `object:write`. The quota is 67,108,864 bytes.

1. Begin an upload. Send part 1 with 1 byte and part 2 with 52,428,800 bytes. Both get `200`.
2. Complete it with part 1 only. It answers `200`, and the file has 1 byte.
3. Repeat with another key, 8 times in all.

| Storage | Server | Stored | Parcel counts |
| --- | --- | --- | --- |
| MinIO, PG16, REST | `59978e7` | 419,692,544 | 8 |
| MinIO, PG16, S3 API | `59978e7` | 419,680,256 | 8 |
| MinIO, PG16, REST | `e182f30` | 419,680,256 | 8 |
| Versity S3 Gateway, PG18 | `59978e7` | 32,768 | 8 |
| Filesystem driver, PG18 | `59978e7` | 86,016 | 8 |

- The maintenance and a recount change nothing. The recount corrected 0 buckets.
- There is no time limit. The bytes go when the file is deleted. Nothing in Parcel shows that they are there.
- MinIO does this without Parcel too: the object says 1 byte, and `part.2` stays on the disk.

**A race does the same without leaving a part out.** A part that is stored while its upload completes can end up in the finished object. In 25 seconds, 126 uploads hid 16 parts: 271,134,720 bytes stored, 126 counted, and the next upload of 50 MiB was accepted. So a check of the list alone is not enough.

**Fix.** I tried both points together in a copy:

1. Before it completes, the S3 driver reads all pages of `ListParts` and overwrites every part that is not in the list with an empty one.
2. A column `completing_until` in `multipart_uploads`. Under the lock of the upload, completing answers `409 part_in_progress` while one of its parts is being stored, and otherwise sets the column. `admit` refuses parts while it is set. It is cleared when completing returns, and ends by itself after 15 minutes.

| With the fix | MinIO, PG16 | Versity S3 Gateway, PG18 |
| --- | --- | --- |
| 8 uploads with a part left out | 212,992 stored | Not affected, before and after |
| Race, 25 seconds, completing again after `409` | 60 uploads, no hidden part | 64 uploads, no hidden part |
| aws-cli, rclone, restic, `mc`, s3cmd, SDK | All passed | All passed |

- With point 1 alone, the race still hid 2 parts of 53.
- 69 tests for parts, S3, quotas, copies and storage passed on each version of PostgreSQL. One failed: `TestLatePartsDoNotOutliveTheirUpload` completes while parts are being stored and expects `200`. It now gets `409`, so it has to try again.
- The price: after a crash, completing can answer `409` for up to 15 minutes if a part was being stored.
- The overwritten parts go to MinIO's trash first (S11).

```go
func (d *Driver) emptyLeftOut(ctx context.Context, key, uploadID string, parts []storage.Part) error {
	pages := s3.NewListPartsPaginator(d.client, &s3.ListPartsInput{Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return translate(err)
		}
		for _, p := range page.Parts {
			listed := slices.ContainsFunc(parts, func(part storage.Part) bool { return int32(part.Number) == aws.ToInt32(p.PartNumber) })
			if listed || aws.ToInt64(p.Size) == 0 {
				continue
			}
			if _, err := d.client.UploadPart(ctx, &s3.UploadPartInput{
				Bucket: &d.cfg.Bucket, Key: d.key(key), UploadId: &uploadID, PartNumber: p.PartNumber, Body: bytes.NewReader(nil), ContentLength: aws.Int64(0),
			}); err != nil {
				return translate(err)
			}
		}
	}
	return nil
}
```

**Or accept it:** ADR 0002 already advises against MinIO for new installations. If you do not want to fix this, write into ADR 0002, ADR 0011 and the threat model that quotas do not bound what MinIO stores. A test has to look at the disk of MinIO, because its API does not show these parts.

## Should fix

### S11. MinIO keeps replaced parts in its trash, and nothing counts them

`docs/adr/0011-organization-quotas.md:359`, `docs/storage/s3-compatibility.md:33`

MinIO moves replaced and deleted data to `.minio.sys/tmp/.trash` and empties it every 5 minutes. A part that is sent again counts once, which is right for the finished file, but every earlier copy is in the trash.

**Scenario:** quota 67,108,864. Send the same part of 16 MiB again and again. 66 times in 12 seconds put 1,091,051,520 bytes into the trash, while Parcel counted 16,777,216. The speed of the line is the only limit. The server at `e182f30` does the same: 856,064,000 bytes in 8 seconds. The trash was empty after the interval.

**Fix:** `MINIO_API_DELETE_CLEANUP_INTERVAL=5s`. With it the trash was empty within 3 seconds after the sending stopped, and still grew to 503,562,240 bytes while 70 parts were sent in 12 seconds. MinIO only follows it after its first 5 minutes. Put the setting into `docs/storage/s3-compatibility.md`, and name the trash in the list of the ADR and in the threat model. No document of Parcel mentions it.

## Nits

- **N14. The 15 minutes after a crash break `aws s3 cp`.** `objects/arrived_parts.go:44`, `objects/reservation.go:21`. I killed the server with `kill -9` while aws-cli sent 96 MiB to a slow storage, and started it at once. With `e182f30`, aws-cli ended with 0 and the file was right. With `59978e7` it ended with 1 and `AWS_ERROR_S3_SLOW_DOWN`. One run each. The contract names the 15 minutes, but not this effect. An idea that I did not try: a lease of a minute or two while a part is being stored, renewed more often.
- **N15. A broken connection to the storage looks like a fault of the client.** `objects/objects.go:763`. `uploadFailure` turns every `io.ErrUnexpectedEOF` into `400 upload_interrupted`, "The upload ended before all bytes arrived", also the one of the storage. The client had sent everything, and the log has no `ERROR` line. The bytes do count. Fix: map the error where the body is read, not where the driver returns.
- **N16. `500` instead of `404` with Versity S3 Gateway.** `objects/multipart.go:296`. 2 of 129 parts that were sent while their upload completed got `500 internal_error`, with an `ERROR` line. The request to the gateway had failed three times. Nothing stayed hidden. Point 2 of the fix for M4 closes this too: none of 64 with it.
- **N17. A small unsaved part stays small for ever.** `objects/arrived_parts.go:66`. Part 2 was sent with 1 byte, and the client left while it was being stored. Then part 2 was sent again with 6 MiB and saved. The last part with 4 bytes got `422`, "must not be a second part below 5 MiB". The upload has only one small part. The way out is a new upload. Fix: leave out rows of `unsaved_parts` whose number has a saved part.
- **N18. The limit of 188 MiB in the ADR is not a limit.** `docs/adr/0011-organization-quotas.md:46`. What matters is whether the quota has room for all versions of the time that a file is held. With files of 100 MiB, a quota of 512 MiB and a new version every six minutes, a visitor stopped 4 of 16. Such a file is held for about 32 minutes. Fix the sentence.

## Findings of review 3

| # | Now | Result |
| --- | --- | --- |
| M3 | Closed on both storages | See below |
| S9 | Closed for small files. Accepted in writing for large ones, see N18 | See below |
| S10 | Closed | See below |
| N10 | Closed | Three decided cases with a reader each: 37,748,736 bytes on the disk and 37,748,736 counted. A new file of 24 MiB got `507`. After 56 minutes, both were 0. PG18 and PG16 |
| N11 | Closed | 200 downloads that were cut off wrote 200 `INFO` lines and no `ERROR`. A file that I damaged on the disk wrote one `ERROR`. PG18 and PG16 |
| N12 | Closed for what it named | The list has five points now. Missing is what M4 and S11 describe |
| N13 | Closed | With `false` passed on, `TestDeletingCutsReadersOnlyWhenAsked` fails now |

### M3 again

Real server, quota 134,217,728. "Stored" is what was on the disk of the storage.

| Attack | Versity S3 Gateway, PG18 | MinIO, PG16 |
| --- | --- | --- |
| 30 refused small parts | 4,096 stored, 1 counted | 12,288 stored, 1 counted |
| 4 parts of 24 MiB, ended before the last byte | `403 upload_ended`, 0 stored | `403 upload_ended`, about 4 KB more |
| 4 parts ended while they are being stored | `not_running`, all got `200`. 100,663,296 stored and counted | The same, 100,696,064 stored |
| One number, 48 times, 8 at once | 38 `part_in_progress`, one part stored and counted | 37 `part_in_progress`, one part counted, the others in the trash (S11) |
| A saved part sent again and refused or cut off | Completes with the right content | The same |
| Answer of the storage lost, or the client left | Counts. Sent again, it counts once | The same |
| Everything deleted | 0 stored, 0 counted | 0 counted, the rest in the trash (S11) |

A recount corrected nothing on either one, and there was no `ERROR` line.

### The new design under attack

| Question | Result |
| --- | --- |
| Can `part_in_progress` block someone else? | Not another organization (`404`) and not a visitor (`401`). A request that has not sent its last byte blocks nobody |
| Someone with a signed URL of the same part | Three loops kept the owner from sending that number for 13 seconds with Versity S3 Gateway and 3 seconds with MinIO. Other parts and other uploads went on, and the owner could abort. By the code, whoever holds that URL can overwrite the part anyway |
| The storage hangs | The next sender gets `503 SlowDown`. The number was free 0.25 seconds after the first client had left |
| The 15 minutes as a denial of service | It needs a crash. After `kill -9`, the number answered `409` for 898 seconds. Other numbers, a new upload of the same file and aborting worked at once. Then it worked also before the maintenance ran |
| `SIGTERM` while a part is being stored | The server waits for 30 seconds and stops. The number was taken for another 868 seconds |
| Crash with parts that are stored and not saved | Both storages: never more stored than counted. After the lease, 4 parts moved to `unsaved_parts`. Completing with the part from before the crash got `409`, after sending it again `200` with the right content |
| The same with the filesystem driver, PG18 and PG16 | Completing worked at once. A part that was sent again is on the disk twice and counts once, as the ADR says |
| 8 senders, 35 to 45 seconds, also with 8 times `kill -9` | No wrong content, recount 0, no `ERROR`. With Versity S3 Gateway at most 73,714 bytes more stored than counted |
| Upgrade from `e182f30` with real binaries and `kill -9` | The sums stayed the same, an old upload could be completed, recount 0. Versity S3 Gateway with PG18, filesystem with PG16 |

In the runs with 8 senders, the filesystem driver on PG16 had 3,301,075 bytes more on the disk than counted in one sample. It added up at the end. I did not look for the reason. MinIO had up to 25,579,019 more, which is M4.

### S9 again

A new version every six minutes, and one slow download of each. I shifted the times in the database. PG18 and PG16 gave the same result.

| File and quota | Without the visitor | With the visitor |
| --- | --- | --- |
| 8 MiB, 64 MiB | 16 of 16 published | 16 of 16 |
| 100 MiB, 512 MiB | Not run | 12 of 16 (N18) |
| 200 MiB, 1 GiB | 12 of 12 | 6 of 12, as the ADR says |

### S10 again

Two files of 30 MiB in each round, two readers with about 100 KB in a second for each, straight to the gateway, cleanup 6 minutes ahead.

| Server | Most stored without counting | Gone |
| --- | --- | --- |
| `e182f30` | 125,829,120 after 2 rounds | Not within 90 seconds. All readers went on |
| `59978e7` | 62,914,560 after 2 rounds | About 10 seconds after the last cleanup. All 8 downloads ended with an `INFO` line |

**In real time, nothing went past the quota.** An attacker with a quota of 67,108,864 uploaded, read slowly and deleted for more than 8 minutes, with no times shifted. 4 files were accepted, 185 refused. All 4 readers of the first two files were cut off after 414 seconds. In no sample, one every 2 to 3 seconds, was more stored than counted.

**A replaced object never mixed content.** I replaced the object in the storage while a download was running, with the same length, shorter, longer and with the same content. Versity S3 Gateway and MinIO: every byte that arrived was from the old object, the download broke off, and the log had an `ERROR`. With the same content it went on to the end. A reader who took 133 seconds for the first 20 MB got the whole file right. In that time the storage sent 17 to 18 MB more after the first range, so slow readers do not make it send the same bytes again and again.

**The overhead is acceptable.** One file of 256 MiB:

| | `e182f30` | `59978e7` |
| --- | --- | --- |
| Versity S3 Gateway, one download, MiB/s | 2,150 and 2,640 | 1,253 and 1,494 |
| Versity S3 Gateway, four at once | 3,165 and 3,214 | 2,399 and 2,441 |
| MinIO, one download | 2,344 and 895 | 1,142 and 594 |
| 1 MiB from the middle, both storages | 6 to 12 ms | 8 to 13 ms |
| Storage that answers after 20 ms, one download | 1,062 | 219 |
| Storage that answers after 60 ms, one download | 1,019 | 102 |

So one download gets at most 8 MiB for each answer time of the storage. That matters only for a fast line to a distant storage. One sentence in `docs/storage/s3-compatibility.md` would help.

### M1 and M2 with the filesystem driver

Real server, quota 67,108,864, PG18 and PG16 with the same result.

| | Result |
| --- | --- |
| M2: slow readers over REST, signed S3 and public URL for 40 seconds | 5 files accepted, 44 refused. At most 62,914,560 bytes on the disk, none without a name |
| M1: 40 MiB arrive while the upload is aborted or completed, or the replaced file or the bucket is deleted, 6 times each | Only the first of the 6 had room, the other 5 got `507`. At most 48,234,496 bytes on the disk |
| Everything deleted | 0 on the disk, 0 counted, recount 0, no `ERROR` |

## Test runs

| Suite, with `-race` | PG18, Versity S3 Gateway | PG16, MinIO |
| --- | --- | --- |
| `httpapi` | 432 passed, 0 failed, 0 skipped | 431 passed, 1 failed, 0 skipped |
| All other packages | 136 passed, 0 failed, 0 skipped | 136 passed, 0 failed, 0 skipped |

No data race. `TestS3Clients` ran with all 14 subtests on both, `TMPDIR` on `/data`. `go vet` had nothing to say.

**The failure:** `TestAnUploadEndsWithTheAccessOfItsSender` (`httpapi/running_uploads_test.go:307`). After a service account was disabled, its upload ended with `404 not_found` instead of `invalid_api_key`. Alone, the test passed 12 of 12 times on PG16. Both suites ran at the same time, so I take it for a race in the test; I did not prove it. The upload ended either way.

**Real clients against a real server:** aws-cli, rclone, restic, `mc`, s3cmd and the SDK, with Versity S3 Gateway on PG18, MinIO on PG16 and the filesystem driver on PG18. All passed. No upload, reservation or unsaved part was left, recount 0, no `ERROR`.

**Mutation pass:** I changed 35 rules one at a time, in copies, 21 on PG18 with Versity S3 Gateway and 14 on PG16 with MinIO. They cover the check before storing, unsaved parts, the lease, the time by size, ranges, the log lines, evidence and `cutReaders`. A test failed for all 35. Without a change, the same tests passed on PG18.

## Not checked

- The web app.
- Garage, Amazon S3 and Cloudflare R2, also for M4 and S11.
- Downloads from attached buckets on a real server. They have a client of their own (`attached/remote.go`), so the ranged reads do not apply to them, and their files do not count.
- S9 and N10 in real time. I shifted the times in the database.
- What the fix for M4 does when the server stops while completing.
