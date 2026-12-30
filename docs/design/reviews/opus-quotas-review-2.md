# Organization quotas: security review 2

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas` at `c80355f`, after [review 1](opus-quotas-review-1.md) of `29f325c`. Most checks ran on `faa580a`; what I repeated for the last commit is under [The last commit](#the-last-commit-c80355f). Review only; the branch was not changed.

## Verdict: NO-GO

One must-fix. **Whoever keeps a slow download open can delete the file, and its bytes stay on the disk without counting** (M2). With a quota of 64 MiB, a real server had 240 MiB on the disk after five minutes and counted almost nothing. Each round adds the whole quota again, and nothing limits the number of rounds.

It has the same effect as M1 and S3 of review 1. The fix is small: I tried its main part in a copy, about 30 changed lines, and it stopped the attack.

Everything else is in good shape. Ten of the eleven findings of review 1 are closed. S4 is closed for empty parts only. Under load, no quota was passed by one byte or one file.

**For a GO:** fix M2. S8 needs a fix or a decision by the owner. The nits can wait.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M2 | Must fix | Deleted files that someone is still downloading stay on the disk and count for nothing | Test and real server, PG18 and PG16 |
| S8 | Should fix, or accept in writing | Parts of one byte get around the file quota, as empty parts did (rest of S4) | Test, PG18 and PG16 |
| N4 | Nit | An ended upload is saved after all if its lease ran out while it was being stored | Test, PG18 and PG16 |
| N5 | Nit | If the bucket is locked for 5 seconds while an upload fails, its file stays for a day without counting | Test, PG18 and PG16 |
| N6 | Nit | `running-uploads` shows people and keys to a role that may not see either | Test, PG18 and PG16 |
| N7 | Nit | The contract says that replacing a file counts the difference | Test, PG18 and PG16 |
| N8 | Nit | The contract leaves deleted files out of `quota_state` | Test, PG18 and PG16 |
| N9 | Nit | Many deleted files make each check of a quota slow | Test, PG18 and PG16 |

Numbers go on from review 1. Paths are relative to `backend/internal/`. "Test" means a throwaway probe against the real handlers and PostgreSQL; the probes are deleted.

## Must fix

### M2. Deleted files that are being downloaded stay on the disk and do not count

`storage/filesystem/filesystem.go:106-114` (`Delete`), `:72-90` (`Open`), `objects/cleanup.go:87` and `:112`, `httpapi/transport/recorder.go:47-50`

The cleanup removes the name of the file and then its row, so the bytes stop counting. But Linux keeps the bytes of a removed file until the last reader closes it. A download is such a reader, and the server ends a download only if a single write takes longer than a minute. Someone who reads slowly keeps the file for as long as they like.

**Scenario:** someone with `object:read`, `object:write` and `object:delete`. With open registration, that is every visitor in their personal workspace.

1. Upload a file as large as the quota.
2. Start to download it and read slowly.
3. Delete it and wait for the cleanup.
4. Repeat.

| Where | Quota | Rounds | On the disk | Parcel counts |
| --- | --- | --- | --- | --- |
| Test, downloads over REST, S3 and a signed URL | 25,165,824 | 8 | 201,326,592 | 0 |
| Real server | 67,108,864 | 4, measured after 304 seconds | 251,658,240 | 70,000 |

- The 70,000 bytes are another file, which waits for moderation.
- On the real server I set the five minutes of the grace period to zero in the database. The cleanup ran by itself, once a minute.
- All four connections were still open at the end. Each read at most 7.5 KB every 5 seconds.
- `c80355f` changes nothing here: two rounds left 125,829,120 bytes on the disk, and Parcel counted 70,000.
- With the real grace period, a round takes about six minutes, so a day adds up to 240 times the quota. At the speed above, one connection holds 60 MiB for over 11 hours. Both are calculations, not measurements.
- Neither the owner nor the operator can see these bytes or end these downloads. A restart frees them.

The documents promise the opposite: "Deleted and replaced files count until they are gone from the disk" (threat model, line 366), and the sum of the quotas bounds the disk "with three things on top" (ADR 0011, line 338).

**Fix:**

1. `Open` takes a shared lock (`flock`) on the file. `Delete` asks for the exclusive one without waiting, and returns an error if someone is reading. The cleanup row then stays, its bytes count, and the cleanup tries again. `Open` has to check after locking that the file still has a name.
2. Give downloads of deleted files an end, for example one hour. After that, cut the file to zero bytes before removing it. Without this, a stranger with a public link and a slow connection can keep the room of an owner.
3. Try busy files again every few minutes. Today each attempt waits five minutes longer than the one before, up to five hours (`objects/cleanup.go:61`).
4. Correct the ADR and the threat model with what you choose.

I tried point 1 in a copy, on both versions. While the download ran, the file counted and the next upload got `507`. The download still finished with all its bytes. After that the room came back and the next upload got `201`. The tests of the storage drivers and 112 tests for files, parts, quotas, S3, sharing and moderation passed, without `-race`. I did not try points 2 and 3.

## Should fix

### S8. Parts of one byte get around the file quota

`objects/multipart.go:267` and `:308-315`

This is the rest of S4. Only parts with 0 bytes are refused. A part with 1 byte costs the same file and the same row.

**Scenario:** the quota is 1 file. One upload with 300 parts of 1 byte puts 300 files on the disk and 300 rows into the database. Parcel counts 1 file and 300 bytes. By the constants in the code, one upload can hold 10,000 such parts for 7 days.

**Fix:** an upload that can be completed has at most one part below 5 MiB, the last one. So refuse a second small part while the upload has one. This covers empty parts too and replaces their rule.

I tried it in a copy: 1 of the 300 parts was accepted, and `TestS3Clients` passed with all clients. Nine existing tests store several small parts in one upload and would need larger ones. S3 itself refuses small parts only at the end, so this is stricter than S3. If you do not want that, count each further small part as a file, or write the number into the ADR.

## Nits

- **N4. An ended upload can be saved after all.** `objects/reservation.go:155-169`, `:206-229`. `ended_by` is in the reservation. If the lease of 15 minutes runs out while the driver still stores the file, the maintenance deletes the reservation, and the end with it. The owner had got `ended`, and the upload answered `201`. I simulated the slow driver; it needs a storage that takes 10 to 15 minutes after the last byte has arrived. Fix: if an upload held a reservation and it is gone at the end, refuse to save.
- **N5. A failed upload can lose its bytes.** `objects/reservation.go:183-204`, `objects/objects.go:477-484`. `release` gives up after 5 seconds. I kept the bucket locked for longer while the client disconnected: 900,000 bytes counted at first, 0 after the lease, and the file stayed. Its cleanup row says 0 bytes, in 23 hours. The threat model names this only for a server that stops. I found no way for an attacker to hold the lock that long: changing the visibility of a bucket with 300,000 files took 0.1 seconds. Fix: write the size into the row that is there from the start, when the file is stored.
- **N6. A role with only `quota:manage` sees people and keys.** `quotas/running.go:93-121`. `GET /members`, `/api-keys`, `/s3-keys`, `/service-accounts` and `/audit-events` answer `403`. `GET /running-uploads` shows the ID and name of the sender, the name and prefix of an API key, the whole access key ID of an S3 key, and who owns the key. Project, bucket and file name are hidden, as documented. No secret is shown, and built-in roles with `quota:manage` see all of this anyway. The ADR wants the sender to be visible, so this is a choice for custom roles. Fix: hide `prefix` and `owner` without the permission to read keys, or add a sentence to the ADR.
- **N7. "Replacing a file counts the difference" is wrong.** `packages/contracts/openapi.yaml:97`. With a quota of 1,000 bytes and a file of 900, replacing it with 950 bytes gets `507`, and so does replacing it with 500. The whole new file needs room, as the ADR says. The sentence "A change that needs neither more bytes nor more files always works" (lines 99-100) invites the same mistake. Found by Fable, confirmed.
- **N8. `quota_state` counts deleted files, its description does not.** `packages/contracts/openapi.yaml:5010-5016`, `buckets/buckets.go:62`. "What is stored and what is reserved counts." After deleting the only file, used 0, reserved 0 and deleting 900 of 1,000 gave `near_limit`. The code is right, the text is not. Found by Fable, confirmed.
- **N9. Many deleted files make checks slow.** `platform/database/migrations/0025_files_until_they_are_gone.sql`. Each check adds up all rows that wait for the cleanup. With 200,000 of them in one organization, an upload took 0.2 to 0.3 seconds instead of 0.02, and the list of 41 buckets about 2 seconds. The index is by organization, so others should not notice, but I did not measure that. Fix when it matters: a sum for each bucket, as for `reserved_bytes`.

## Findings of review 1

All attacks ran again on PostgreSQL 18 and 16, with the same result. Unless noted, the quota was 1,000,000 bytes.

| # | Now | Result |
| --- | --- | --- |
| M1 | Closed | Abort, abort over S3, complete, and delete of the replaced file, 8 rounds each: only the first request goes on, the others get `507`. Never more on the disk than the quota. Deleted buckets: 4 of 5 refused |
| S1 | Closed | Limit 2, with a helper as Owner: Alice creates 2 of 12. `/me` says 2 of 2 |
| S2 | Closed | 10 requests with one signed URL: 3 hold room, 7 get `429 too_many_uploads`, and other buckets go on working. An upload that sends almost nothing ends with `408`, with shortened constants |
| S3 | Closed for copies | 60 copies onto one key: none accepted, because two files of 490,000 bytes already count. 980,000 bytes on the disk and counted. Slow readers are M2 |
| S4 | Partly | 1 of 300 empty parts is accepted. Parts of one byte are S8 |
| S5 | Closed | A custom role and a key with only `bucket:read` get no project, and `project_count` 0. With access to one project they see that one |
| S6 | Closed | Real server, an upload and a part under way, `kill -9`, start. After I ended the leases in the database, one round of the maintenance removed both temporary files and gave the room back. The finished part stayed |
| S7 | Closed | 5 rounds of reporting and deleting: 1 accepted, 1,000,000 bytes on the disk and counted |
| N1 | Closed | A second server without default quotas: the first one answers `registration_closed` |
| N2 | Closed | 20 MiB announced, connection closed: no notice |
| N3 | Closed | The ADR says that attached files are rows in the database, and how many |

## The gaps you named

| Gap | My judgement |
| --- | --- |
| Signed URLs that a session made are not checked again | **Acceptable.** The threat model accepts it for these URLs in general. An upload went on after its maker had left the organization and after the organization was suspended. The operator could end it, and owners can end every upload on their list. When you next work here, check at each renewal that the maker is still a member and the organization is not suspended |
| Uploads without a quota are not listed or limited | **Acceptable.** They hold no room, and nothing is promised without a quota |
| An API key at minimum speed can hold room for 24 hours | **Acceptable.** Owners see it, can end it and can revoke the key |
| `deleting_bytes` hints that something is under review | **Acceptable.** The alternative is S7. The contract says it openly |

I do not object to the three choices of the lead. A replacement that reserves its whole size is what closes M1.

## The last commit, `c80355f`

**It is fine.** I found no way to use the limit of five seconds. It starts only after the handler has returned, so nothing that arrives later can be saved.

I sent raw requests to a real server with its real times, on both versions:

| What the sender does | Result |
| --- | --- |
| 600 of 1,000 bytes, then silence. The same without a length | `408 upload_timeout` after 60 seconds, nothing saved |
| Replaces a file, sends 999 of 1,000 bytes, then silence | `408`, and the old file is unchanged |
| 600 of 1,000 bytes, then closes its side | `400 upload_interrupted`, nothing saved |
| Sends one byte every half second, and an owner ends the upload | The room is free after 5 seconds, and the sender gets `403 upload_ended` about 5 seconds later |
| Its upload was ended, and it sends all missing bytes at once | `403 upload_ended`, nothing saved |
| Is refused at once and goes on slowly | Gets the answer after 5 seconds, and the connection closes |
| Is refused at once and later sends a rest that looks like a new request | The connection closes, and the hidden request does not run. If the rest arrives in time, it is skipped, and the next real request works |
| Saves a file, waits 8 seconds, then sends another one over 8 seconds on the same connection | Both saved, with the right content. The limit does not reach the next request |

At the end no room was held, no reservation and no temporary file was left, and the log had no error. The new tests cover silent and slow senders over S3 too.

I also repeated the attacks on M1, S1, S3 to S5, S7, N1 and N2, ending against finishing, and the load test on this commit. The results are the same as below.

## What held

| Attack | Result |
| --- | --- |
| IDs of uploads of another organization, random and malformed IDs | `not_running` for both of the first, without a difference, or `422`. The routes of other organizations answer `404`. The foreign upload went on and was saved |
| Roles on the new routes | Owner and Admin `200`. Developer, Viewer and Project Member `403`. Admin routes `403` for an owner |
| What the operator sees | Three numbers. No name, key or bucket, also not in the events |
| Ending against finishing, 160 rounds with new files, replacements, parts and S3, by an owner and by the operator | 16 saved, 144 ended, never both. The numbers added up |
| 12 workers for 45 seconds, twice on each version: uploads, streams, copies, parts, completes, aborts, deletes, broken connections, ended uploads, reports, recounts; limits on the organization, a project and a bucket | 1,993 requests accepted and 5,389 refused. At most 60,000 of 60,000 bytes and 48 of 48 files counted, at most 59,999 bytes on the disk. At the end no reservation and no cleanup row was left, `deleting_bytes` was 0 apart from open cases, and the stored bytes were equal to the files |
| The same with leases that end early | No limit passed, numbers added up |
| The same with decided moderation cases | Up to 70,470 bytes on the disk with a quota of 60,000. That is the evidence that the ADR excludes |
| Replaced empty files, quota of 2 files | About 200 files on the disk after 10 seconds, all gone after the cleanup. The ADR says that deleted files do not count as files |

`deleting_bytes` cannot be negative: a constraint of the table forbids it, and I found no path that counts a file twice.

**Upgrade from main `0dfccff` with real binaries, on both versions.** Main had files, a replaced and a deleted one, a reported and deleted one, an unfinished upload with two parts, and two requests under way when I stopped it with `kill -9`. The new server then:

- ran the twelve new migrations, and none at the next start,
- removed the temporary files of the crash and gave back the room of the missing part,
- counted the reported file, 70,000 bytes, as `deleting_bytes`,
- set no quota by itself, and completed the upload that main had begun,
- closed the open registration until both defaults were set,
- refused another organization to someone who had 6, and left the 6 alone.

Files that main had deleted, and that still waited for the cleanup, do not count. They are gone minutes later.

## Test runs

| Suite, with `-race` | PG18 | PG16 |
| --- | --- | --- |
| `httpapi` at `faa580a` | 417 passed, 0 failed, 0 skipped | 417 passed, 0 failed, 0 skipped |
| All other packages at `faa580a` | 128 passed, 0 failed, 0 skipped | 128 passed, 0 failed, 0 skipped |
| `httpapi` at `c80355f` | 419 passed, 0 failed, 0 skipped | 419 passed, 0 failed, 0 skipped |
| All other packages at `c80355f` | 128 passed, 0 failed, 0 skipped | 128 passed, 0 failed, 0 skipped |

No data race. `TestS3Clients` ran with all seven clients over HTTP and HTTPS, `TMPDIR` on `/data`. `go vet` had nothing to say.

**Mutation pass:** I changed 30 rules one at a time, in a copy, and ran the 65 tests of the files about quotas, uploads and limits, each on one of the two versions. A test failed for all 30. They cover ending an upload, the limit for one URL, the lease, the minimum speed, asking for the permission again, giving room back, the place of a replaced file, the bytes of deleted, aborted and failed files, open cases, empty parts, what `running-uploads` hides, uploads of other organizations, temporary files in use, expected values, and the limit of organizations. I also broke each of the five changed places in `c80355f`, and a test failed for each.

These tests do not cover M2 and S8: `TestDeletedFilesCountUntilTheyAreGone` compares the use with the files in the directory, and a removed file is no longer there.

## Not checked

- The web app. The branch has no pages for quotas.
- M2 with the S3 storage driver. Parcel then keeps no file open on its own disk; what the other storage does is its own matter.
- Two servers under load on one database.
- The limits of S2 with the real constants, 5 minutes and 24 hours.
