# Organization quotas: security review 1

Reviewer: Claude Opus 5.6. Issue #26, branch `feat/org-quotas`, `13ae8b5..29f325c`. Review only; the branch was not changed.

## Verdict: NO-GO

One must-fix. **An organization can put any amount of data on the disk while Parcel counts 0 bytes** (M1). The threat model lists a small part of this as a known gap, but the owner asked for no bypass through races, and it has no upper bound.

The counting itself is sound: under load on both versions of PostgreSQL, no quota was ever passed by one byte or one file.

**For a GO:** fix M1. S3 and S7 need a decision by the owner if they are not fixed. S1 is cheapest now, while its migration is not merged.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| M1 | Must fix | Bytes that are still arriving stop counting when their upload is aborted or completed, or when the file they replace is deleted or gets smaller | Test, PG18 and PG16 |
| S1 | Should fix | One helper account is enough to create organizations without end | Test, PG18 and PG16 |
| S2 | Should fix | An upload can hold its room for ever, and nobody in the organization can end it | Test, PG18 and PG16 |
| S3 | Should fix, or accept in writing | Server-side copies fill the disk at the speed of the disk, because replaced files stay uncounted for 5 minutes | Test, PG18 and PG16 |
| S4 | Should fix | Empty parts get around the file quota, 10,000 for each upload | Test, PG18 and PG16 |
| S5 | Should fix | `GET /orgs/{org}/usage` names every project to someone without `project:read` | Test, PG18 and PG16 |
| S6 | Should fix | After a crash, temporary files stay for ever, and parts keep their room until their upload ends | Real binary, `kill -9`, PG18 and PG16 |
| S7 | Should fix, or accept in writing | Someone can have moderation keep their files outside the quota, by reporting them | Test, PG18 and PG16 |

Paths are relative to `backend/internal/`. "Test" means a throwaway probe against the real handlers and PostgreSQL; the probes are deleted. Unless noted, the quota in the probes was 1,000,000 bytes.

## Must fix

### M1. Bytes that are still arriving stop counting, so the disk has no limit

`objects/multipart.go:539-549` (`dropUpload`), `objects/multipart.go:278`, `objects/reservation.go:46-55`, `objects/objects.go:651-675`

The room of a part belongs to its upload. `dropUpload` gives back `pending_bytes` as well, which is the room of parts that are still being written. The reader of a part has no `follow`, so the request never learns that its upload is gone, and keeps writing.

An upload that replaces a file reserves only the difference. When the old file is deleted, its bytes are subtracted, and the upload that counted on them now counts for nothing.

**Scenario:** someone with `object:write` and `object:delete`, also with an S3 key of a service account.

| What they do | Requests | On disk | Parcel counts |
| --- | --- | --- | --- |
| Start a part as large as the quota, abort the upload, go on sending | 20 | 19,999,980 bytes | 0 |
| The same over S3, signed `UploadPart` and `AbortMultipartUpload` | 8 | 7,999,992 bytes | 0 |
| Complete with a 1-byte part 1 while part 2 is arriving | 10 | 9,999,000 bytes | 10 |
| Replace a file, delete the old one meanwhile | 10 | 9,999,990 bytes | 0 |
| Upload to a bucket, delete the bucket meanwhile | 5 | 4,999,995 bytes | 0 |

- The bytes stay while the connection is open. One byte a minute keeps it open (`httpapi/transport/transport.go:23`).
- Each connection can hold up to `PARCEL_MAX_UPLOAD_BYTES`, 5 GiB by default, or the room that is left if that is less. A hundred connections are 500 GiB with a quota of 5 GiB.
- The last row ends by itself: the next renewal, after 5 minutes at most, finds no bucket. The others do not end. This is from reading the code.
- The threat model names parts that outlive their upload, "until the part ends". It does not say that the client decides when that is, and it does not name replaced files.

**Fix:** bytes that are arriving belong to their request, not to the upload or to the old file.

1. Give each part its own row in `upload_reservations`, with 0 files. Only `PutPart` or the end of the lease removes it. `dropUpload` then frees only parts that are stored. Give the reader a `follow`, so that the lease is renewed.
2. When a file is deleted or gets smaller while a reservation `replaces` it, move that room to the reservation in the same transaction. The sum does not change.
3. Do the same where moderation deletes a file (`moderation/cases/actions.go:206`).

I tried 1 and 2 in a copy, 64 changed lines. One test covers abort, complete, delete and "gets smaller": after each, another upload has to get `507`. On the branch all four got `201`; in the copy all four got `507`, the room came back afterwards, and the counters added up. The quota, multipart, copy, moderation and recount tests of the branch passed too. All of this on both versions, without `-race`. The copy did not cover deleted buckets or point 3.

## Should fix

### S1. The limit of organizations has no effect for someone with a helper account

`platform/database/migrations/0018_organizations_per_account.sql:12-17`, `tenancy/organizations.go:198`

Only organizations count in which the creator still is an Owner.

**Scenario:** the limit is 2. Alice creates an organization, invites Bob as Owner, and Bob makes Alice an Admin. Alice repeats this. After 12 organizations, `GET /me` says 0 of 2 for both. Alice is Admin in all 12, Bob owns 14 and could still create another one. Each has the full default quota.

The ADR says that this "needs a second account, and with a second account they could create it there". That is wrong: two accounts should give 2 × 5 organizations, and they give any number.

**You asked whether "created and still exist" should replace "created and still an Owner". Yes.** The operator pays for the organization as long as it exists, whoever owns it. Someone who really hands an organization over can delete another one, or the operator raises their limit, which this branch makes possible.

It is not a must-fix, because accounts are not scarce either: any owner can invite new addresses and gets the token in the answer, also with `invite_only`. The fix is small and the migration is not merged, so do it now.

**Fix:** drop the two joins and the role condition from `organizations_created`. Change the message to "You created %d organizations that still exist". Correct lines 97, 103 and 278 of the ADR and the gap in the threat model. I tried the new function in a copy on both versions: Alice stops at 2. `httpapi/organization_limit_test.go:56` expects that handing over frees a place and has to change.

### S2. An upload can hold its room for ever

`objects/reservation.go:30-38`, constants at `:16-20`

Each renewal gives another 15 minutes if one byte has arrived. There is no end and no minimum speed. The storage lease of 24 hours (`objects/objects.go:40`) ends, so the upload can no longer succeed, but its reservation is still renewed.

**Scenario 1:** a visitor has a signed URL for one avatar of at most 100,000 bytes. They open 10 requests with it. The whole quota is reserved after 6,000 bytes sent, and every other bucket of the organization answers `507 organization_quota_exceeded`.

**Scenario 2:** a signed URL is valid for 60 seconds. The request sends 4 KB, then 1 byte every 4 seconds. After 77 seconds it still held all 1,000,000 bytes. For this test I shortened the constants to 15 and 5 seconds and let the storage lease end.

Revoking the API key does not end the upload and does not give the room back. Owners cannot see or end such uploads. From the code, only a restart or deleting the bucket helps.

**Fix:**

1. Refuse a renewal after `uploadLease`. The upload is lost then anyway.
2. Ask for progress at each renewal, for example 1 MiB in 5 minutes.
3. Check at each renewal that the key or the account that signed is still valid.
4. Let a signed URL hold room for a few requests at a time, not for any number.

Points 1 and 2 are the important ones.

### S3. Server-side copies fill the disk within the cleanup window

`objects/objects.go:41` (`replaceGrace`), `objects/cleanup.go:114-120`

The ADR accepts that replaced and deleted files do not count for "about five minutes". It does not say how much that can be. An S3 copy sends no body, so the line of the client is no limit.

**Scenario:** one file of 490,000 bytes. 60 `CopyObject` requests onto the same key took 0.7 seconds. On disk: 29,890,000 bytes in 61 files. Counted: 980,000. Deleting and uploading 20 times added another 10,000,000 bytes.

With real sizes this is what the disk can write in 5 to 6 minutes. At 500 MB/s that is about 150 GB, with a quota of 10 GB. This is a calculation, not a measurement.

**Fix:** store the size in `storage_cleanup` and refuse new uploads and copies while the content that waits for an organization is larger than its quota. Shortening the grace for organizations with a limit is the smaller step. If you accept it, write the number into the ADR and the operator guide, not only "about five minutes".

### S4. Empty parts get around the file quota

`objects/multipart.go:247`, `:28`

An upload counts as one file, and an empty part changes no number, so nothing is checked.

**Scenario:** the quota is 1 file. One upload with 300 empty parts puts 300 files on the disk and 300 rows into the database, counted as 1. It works up to 10,000 parts and they stay for up to 7 days. An empty part is accepted when the organization is over its quota, too.

This is the "zero-byte files" case of the owner's list. An upload itself counts, so the file quota times 10,000 is the limit.

**Fix:** accept an empty part only as number 1 of an upload that has no other part, and refuse a second part then. An empty file needs exactly one empty part. Run `TestS3Clients` afterwards; I did not try this fix.

### S5. The usage of an organization names projects that the caller cannot open

`httpapi/routes.go:277`

The route needs `bucket:read` only. It answers with the ID, slug, name and sizes of every project.

**Scenario:** a custom role with `bucket:read`, without `project:read`.

| Request | Custom role | API key with only `bucket:read` |
| --- | --- | --- |
| `GET /orgs/{org}/projects` | `200`, empty | `403` |
| `GET /orgs/{org}/projects/{project}` | `403` | Not tested |
| `GET /orgs/{org}/usage` | `200`, **with the project** | `200`, **with the project** |

Project Members get `403`, as they should.

**Fix:** ask for `project:read` too, as an additional check in the handler. Or leave `data` empty without it and answer with `total` only.

### S6. After a crash, files stay on the disk and parts keep their room

`storage/filesystem/filesystem.go:36-54`, `:268-277`, `objects/multipart.go:333-341`

Files are written to `tmp/` under a random name. No row in the database knows this name, and nothing empties `tmp/`, not at the start and not in the maintenance.

**Scenario:** real binary, one upload of 3 MB and one part of 2 MB under way, `kill -9`, start again. I moved the leases and the cleanup times forward in the database instead of waiting.

| When | Reserved | In `tmp/` |
| --- | --- | --- |
| Before the crash | 5,000,000 | 3,500,000 bytes in 2 files |
| After the start | 5,000,000 | The same |
| Leases ended, cleanup done, no cleanup rows left | **2,000,000** | **The same** |
| Upload aborted | 0 | **The same** |

- The leftover files are older than this branch. But ADR 0011, line 137, says that the cleanup removes them, and the threat model says that they stay "for a day". Both are wrong.
- The room of the part comes back only when someone aborts the upload or after 7 days. The threat model says 15 minutes.

**Fix:** delete files in `tmp/` at the start, and in the maintenance those that nothing wrote to for 24 hours. The fix of M1 solves the second point, because each part then has its own lease.

### S7. Reported files are kept outside the quota

`moderation/cases/cases.go:408-421`, `objects/cleanup.go:114-118`

The ADR decides that files kept by moderation do not count, "the operator keeps them, not the organization". But the uploader decides how many there are. Reporting needs no account.

**Scenario:** upload a file as large as the quota, make it reachable, report it, delete it. Five rounds: 5,000,000 bytes on disk, 0 counted, kept for 365 days. Reports are limited to 5 at once and then one every 2 minutes for each address (`httpapi/server.go:110`), and one report can cover a file as large as the quota.

**Fix:** count kept files for the organization until the operator decides the case. Or set a total for kept files of one organization, and tell the administrator when it is reached. If you accept it, add it to the operator guide as a way to fill the disk.

## Nits

- **N1. The guard of registration knows only the configuration of its own process.** `identity/accounts.go:85`, `platform/config/config.go:119`, `quotas/defaults.go:38`. A second server on the same database, started without the default quotas, sets `quota_settings` to `NULL`. The first one goes on with `registration: open`, and the organization of a new account had no limit. Fix: `mayRegister` also reads `quota_settings`.
- **N2. Notices for uploads that never finished.** `quotas/quotas.go:170`. Someone announced 20 MiB, sent 5,000 bytes and closed the connection. A stream before that had reached 75%. The Activity says 75% and 100% for ever; nothing was ever stored. Fix: write the notice when an upload is saved, not when it reserves.
- **N3. Attached files are rows in the database.** ADR 0011 says "Parcel stores nothing". With a quota of 1 file, three attached buckets added 120 rows, counted as 0. Up to 1,000,000 rows are possible for each bucket (`attached/sync.go:29`), and the number of buckets has no limit. The threat model says so. Correct the ADR.

## What held

Every check ran on PostgreSQL 18 and 16.

| Attack | Result |
| --- | --- |
| 12 workers for 25 seconds: single uploads, streams, copies, REST, S3, signed URLs, parallel parts, completes, aborts, deletes, broken connections; limits on the organization, a project and two buckets | PG18: 298 accepted, 842 refused, at most 59,998 of 60,000 bytes and 48 of 48 files. PG16: 366 and 816, 59,689 and 48. No level was above its limit in 4,836 and 5,107 samples. No reservation or upload left, stored bytes equal the files on disk |
| The operator lowers a limit 10 times during uploads | Use never grew above the lowered limit, in 6,512 and 11,546 samples |
| 60 rounds of changes by the operator and by owners at the same moment, on all levels | The lowest limit always applied: exactly the limit is accepted, one more gets `507` |
| 6 accounts with 25 parallel creations each, while the limit changes | Never more than 5 organizations. The personal workspace does not count, a deleted organization gives its place back |
| IDs of other organizations on every new route | `403` or `404`, no difference between hidden and missing |
| `quota:manage` through custom roles, project access, keys and service accounts | Not possible. `PATCH` needs a session |
| Over the quota for bytes and files | Downloads in every way, links, deletes over REST, S3 and in bulk, and completing an upload that has its room all work. Empty files, copies and signed uploads are refused |
| 48 parallel uploads across all three levels | At most one notice for each quota and threshold. No notice names a person or an address |
| Project Member | `403` for the organization, `404` for hidden projects |

**Registration:** I read `TestRegistrationStaysClosedWithoutLimits`. It covers password, setup token, provider and invitation, and that the admin interface keeps working. With real binaries, `open` without defaults became `invite_only`, a stranger got `registration_closed`, and the log named both missing variables.

**Upgrade from `13ae8b5` with real binaries:** nobody lost a permission. Owners gained `quota:manage`, a Developer and a custom role gained nothing. The built-in Admin gains it too, as the ADR says (`authz/permission.go:139`); that I only read. Bucket numbers stayed the same, an upload from before the upgrade could be completed, and seven existing organizations stayed usable while the eighth was refused. Developers and custom roles with `bucket:update` can no longer change bucket quotas, as the ADR says. A second start wrote no event and ran no migration. The old server refuses the new database.

## Test runs

| Suite at `29f325c`, with `-race` | PG18 | PG16 |
| --- | --- | --- |
| `httpapi` | 396 passed, 0 failed, 0 skipped | 396 passed, 0 failed, 0 skipped |
| All other packages | 125 passed, 0 failed, 0 skipped | 125 passed, 0 failed, 0 skipped |

No data race. `TestS3Clients` ran with all seven clients over HTTP and HTTPS, `TMPDIR` on `/data`.

**Mutation pass:** I changed 39 rules one at a time, in a copy, and ran the quota, multipart, limit, registration, migration and permission tests, each on one of the two versions. A test failed for all 39. They cover the lock and the comparison in `Check`, both kinds of quota, `quota:manage`, the limit of the instance, reservations, room given back, expiry, the recount, the lock and the limit for creating organizations, the guard of registration, notices, and audit events. Two copies without a real change passed. One more mutation changed nothing by mistake; I repaired it and count it once. During the pass the disk of the sandbox filled up, so I repeated the last 13, with the same result.

These tests do not cover M1: `TestLatePartsDoNotOutliveTheirUpload` checks that late parts are deleted at the end, not that they count until then.

## Not checked

- The web app. The branch has no pages for quotas.
- M1 with the S3 storage driver. Its spool directory takes the arriving bytes, so I expect the same there.
- Two servers under load on one database. Only N1 used two.
- S2 with the real constants. It would take more than 24 hours.
