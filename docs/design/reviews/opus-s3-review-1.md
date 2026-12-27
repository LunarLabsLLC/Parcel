# S3 endpoint and attached buckets: security review 1

Reviewer: Claude Opus 5.6. Branch `feat/s3-endpoint-attached-buckets` at `58c8f4c`, 18 commits on merge base `85ab56a`. Review only; no code was changed.

## Verdict: no-go

Three defects block the merge. The signature check, credential scoping, SSRF guard and quarantine held up.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| 1 | Must fix | A read during an outage of the attached storage deletes files from the index and closes their moderation cases | Test |
| 2 | Must fix | One connection test with a hostile endpoint takes 938 MiB of heap | Test |
| 3 | Must fix | Parallel parts store any amount of data past the quota | Test |
| 4 | Should fix | After a refused conditional complete, an object can get the bytes of one part and the ETag of another | Test |
| 5 | Should fix | One user can hold all four sync workers | Test |
| 6 | Should fix | Some bucket names bypass the endpoint, and with it `PARCEL_ATTACH_ENDPOINTS=trusted` | Test |
| 7 | Should fix | Absurd file sizes keep a sync from ever finishing | Test |
| 8 | Should fix | Migration numbers clash with the sharing work | Test |

Paths are relative to `backend/internal/`. "Test" means a throwaway probe against the real handlers, PostgreSQL and a fake S3 server; the probes were deleted afterwards. "Trace" means read in the code, not run.

## Must fix

### 1. A read during an outage wipes the index

`attached/driver.go:size:94-114`, `attached/driver.go:open:123`, `attached/remote.go:changedAtSource:193`, `attached/sync.go:refresh:288`, `attached/sync.go:apply:252-266`

`size` takes any 404 to a HEAD, and any 200 without `Last-Modified`, as proof that the file is gone. `refresh` then deletes the row, and `cases.Lose` marks its cases as deleted. Commit 7620701 fixed this class of bug for listings only.

Scenario: the storage sits behind a proxy whose backend restarts. Every file somebody opens in that time disappears from Parcel. In a public bucket an anonymous visitor is enough.

Three files, one with an open report, one anonymous GET per file during the outage:

| Answer during the outage | Rows left | File when the storage is back | Case after the next sync |
| --- | --- | --- | --- |
| 404 from a proxy, plain text | 0 of 3 | 404 | `deleted` |
| 404 `NoSuchBucket` | 0 of 3 | 404 | `deleted` |
| 200 web page without a date | 0 of 3 | 404 | `deleted` |
| 200 static page with ETag and date | 3 of 3, replaced | 503 once | `deleted` |
| 503 | 3 of 3 | 200 | `in_bucket` |

- In the static page case the second visitor got `<html>Back soon</html>` with status 200 as the content of the file.
- The files return with the next sync, up to 15 minutes later. The case never does, so a review in progress is lost.
- It gets worse with the sharing work: `share_links.object_id` is `ON DELETE SET NULL`, and a link without it counts as `file_deleted`. One short outage would end every share link to the files that were opened. A normal edit at the source also replaces the row, with the same effect.

Fix: change the index only on S3 evidence. After a 404 or a mismatch, ask for that key with a checked `ListObjectsV2`. If the listing is valid and lacks the key, delete the row. If it shows another version, update the row. Otherwise answer `attachment_unavailable` and change nothing. Update a changed row in place so its ID survives.

### 2. One hostile listing exhausts the memory

`attached/remote.go:30` (`maxAnswerBytes`), `attached/remote.go:Do:99`, `attached/remote.go:list:146`, `attached/check.go:try:40`, `attached/sync.go:walk:150-183`

An answer may have 32 MiB, whatever was asked for. The SDK decodes all of it before Parcel counts anything.

Scenario: a member who may create buckets points `POST .../attached-buckets/test` at a server that answers with 31 MiB of `<Contents/>`. That request asks for one key.

Measured for one request: heap from 3 to 938 MiB, 2.9 GiB allocated, 1.75 s. The limit of 10 tests per minute applies per organization, and those 10 may run at once. Four syncs may do the same in parallel. A few such requests end a server with 2 to 4 GiB, and Parcel with it.

Fix: limit the bytes by the number of keys asked for, for example 64 KiB for a test and 4 MiB for a page of 1,000. Refuse a page with more entries than asked for. Allow only a few tests at a time for the whole instance.

### 3. Parallel parts bypass the quota

`objects/multipart.go:PutPart:231-299` (stored at 263, counted at 286, cleaned up only for a missing upload at 297)

The part is written first and counted afterwards. When the count fails, the caller gets `quota_exceeded`, but the bytes stay until the upload is aborted or expires after 7 days.

Scenario, quota 10 MiB: send six parts of 9 MiB at once, overwrite the accepted one with one byte, repeat.

| Round | Accepted / refused | Reserved | On disk |
| --- | --- | --- | --- |
| 1 | 1 / 5 | 9 MiB | 54 MiB |
| 2 | 1 / 5 | 9 MiB | 99 MiB |
| 3 | 1 / 5 | 9 MiB | 144 MiB |
| After the cleanup job | | 3 bytes | 135 MiB |

Nothing stops further rounds, so one writer can fill the disk of a single-node server.

The same order also breaks honest uploads. A refused replacement of part 1 had already removed the accepted part 1 from the disk. Completing the two accepted parts then failed with `parts_changed`.

The order is older than this branch: `85ab56a` has it too. It belongs here because S3 clients send parts in parallel by default, and `UploadPart` and `UploadPartCopy` are new ways in.

Fix: reserve the declared length in a transaction before writing, and settle the difference afterwards. Return the reservation when the write fails. Remove the old part only after the new one is committed.

## Should fix

### 4. Conditional complete assembles before it checks

`objects/multipart.go:CompleteMultipart:308-354` (assembled at 338, size-only check at 342, condition checked in the commit at 349)

Scenario, run through the S3 API with two parts of 100 bytes:

1. Complete with part 1 and `If-None-Match: *` on an existing key: 412, as it should be. Part 1 is already assembled.
2. Complete the same upload with part 2: 200.
3. The object has the ETag and checksum of part 2 and the bytes of part 1.

A client that verifies the ETag sees corruption; one that does not keeps wrong data. After step 1 the upload also refuses new parts with `NoSuchUpload`, although S3 keeps it usable.

The size-only check is older; conditions on complete are new here and make it easy to reach.

Fix: check the condition before assembling, and again in the commit. Store which parts were assembled and accept a repeat only for the same list.

### 5. One user can stop all syncs

`attached/sync.go:Sync:55`, `attached/sync.go:claim:86-98`, `attached/sync.go:24-25`

`claim` looks for a running sync of the same organization, but workers that claim at the same moment do not see each other. `SKIP LOCKED` only keeps them off the same row.

- Six due buckets of one organization: 36 of 60 rounds had two or more syncs of it at once.
- Without the race it is enough to own four organizations. Four slow buckets of one user held up another tenant for the whole 6.1 s the slow server took. The limit is 20 minutes per sync.

`docs/security/threat-model.md:297` says that an organization with slow storage does not stop the others. That is not true today. `TestOneOrganizationSyncsOneBucketAtATime` sets the state by hand, so it misses the race.

Fix: take a transaction lock per organization in `claim`. Give a slow sync back its place after a short slice, for example 1 minute, and continue it later.

### 6. Some bucket names leave the endpoint

`attached/attached.go:84` (`bucketPattern`), `attached/attached.go:checkSource:95`, `attached/remote.go:connect:115`

The AWS SDK sends names in the format of an Outposts access point alias (`...--op-s3`, 50 characters or more) to AWS and ignores the configured endpoint. The input check accepts them.

With only `https://s3.trusted.example` allowed, the listing of such a bucket went to `https://photos-e0123…--op-s3.ec2.s3-outposts.eu-central-1.amazonaws.com`, in both path styles. The names with `--x-s3`, `--xa-s3`, `--ol-s3`, `--table-s3`, `-s3alias` and `.mrap` that I tried stayed on the endpoint.

Scenario: the operator allows only their own storage. A tenant attaches a bucket on AWS under the trusted endpoint. Parcel marks it trusted and shareable and uses the client that may reach private addresses. The attacker needs an AWS Outpost, which is why this is not a must-fix. I did not try it against AWS.

Fix: in `boundedAnswers.Do`, refuse every request whose host is neither the endpoint nor the bucket name in front of it. This also covers rules that a later SDK version adds.

### 7. Sizes that overflow keep a sync running forever

`attached/sync.go:run:137`, `attached/sync.go:walk:177`

Scenario: a source lists three files of 2^62 bytes. The sum does not fit: `count attached files: ERROR: bigint out of range`. The attachment stays `syncing` and shows no reason, and the server logs an error at every retry, about every 5 minutes.

Fix: skip files above a sane size, such as the 5 TiB limit of S3, and count them as skipped.

### 8. Renumber the migrations

`platform/database/migrations/0007_s3_endpoint.sql`, `0008_attached_buckets.sql`

The uncommitted sharing work on main uses both numbers: `0007_sharing.sql` and `0008_sharing_policy.sql`.

Proposal: `0009_s3_endpoint.sql` and `0010_attached_buckets.sql`.

- Renumbered next to the two sharing files, all ten apply to a fresh database. The `database`, `app` and `httpapi` suites pass on it.
- The clash itself does not stop the migrator, because it goes by file name. All ten also apply with the double numbers. Rename anyway: the order is then only alphabetical chance.
- Rename before a shared database runs them. A database that knows the old names refuses to start with "database has migration …, which this version of Parcel does not know". Recreate development databases.

## Notes

- **Many ranges in one request** (test): `httpapi/transport/object.go:SendObject:33`. 100 ranges in one anonymous request caused 100 GETs to the attached storage, each up to the end of the file. Go ignores the header above 200 ranges. S3 serves one range only; doing the same removes this.
- **Slow uploads** (trace): `httpapi/transport/transport.go:Read:76` extends the deadline with every read, so one byte per minute keeps a connection and a temporary file open. There is no minimum speed and no limit on open uploads. Older than this branch, but XML bodies use it now too.
- **Cost of many parts** (trace): `s3api/multipart.go:detail:67` loads all parts for every `UploadPart`, up to 10,000 rows each time. Open uploads and attached buckets have no limit per organization.
- **Copy of a file under review** (trace): `s3api/objects.go:copyObject:161`. Quarantined sources are refused. A flagged source can be copied and the copy starts a new review, the same as a download and a new upload.
- **ETag of uploads in progress** (trace): `0007_s3_endpoint.sql` fills `checksum_md5` of existing parts with half of their SHA-256. Uploads open during the upgrade get an ETag that is no MD5. Mention it in the release notes.
- **Connection test** (trace): `attached/check.go:try:40` reports `read_object` as passed for any 200, also for a web page.
- **Encryption context** (trace): `platform/sealing` binds a secret to the row ID, not to table and column. The IDs are random UUIDs, so this is hardening only.
- **Suspended organizations** (trace): their attached buckets still sync. Failed attachments and connection tests leave no audit entry.

## Merging with the sharing work

- Rebase first: main is two commits ahead (`69dec67`, `e0c7ddc`). Until then a plain diff against main shows the license as removed.
- Both sides add `BucketID` to `APIKeyPrincipal` and change `objects.Upload`. The branch moved `openObject` and `sendObject` to `httpapi/transport/object.go`, while the sharing work still calls the old ones in `httpapi/content.go`. Keep the moved ones.
- `shares/list.go:50` asks only `p.Access`, so a share of a file in untrusted attached storage would be listed as open while visitors are refused. It has to use the members-only rule too.
- `GET .../dependents` should count share links before a detach.
- Fix finding 1 before the two meet.

## Checked and sound

Traced, and covered by tests of the branch that pass:

- **SigV4:** header and presigned form, both at once refused, duplicate headers and parameters refused, unsigned `x-amz-` headers refused, one decoded path for signing and routing, 15 minutes of skew, expiry from 1 second to 7 days, chunk signatures, trailers and decoded length enforced, `hmac.Equal` for every comparison. Replay within the window and `UNSIGNED-PAYLOAD` are documented risks.
- **Credentials:** rights are the scopes cut down to the current role of the owner, read again for every request. Revoked, expired, disabled, removed and suspended are refused. Buckets of other organizations answer `NoSuchBucket`.
- **Moderation:** quarantine blocks GET, HEAD, ranges, copy source, overwrite and delete. Presigned GET passes the exposure gate. Writes, copies and completed uploads get a new scan state.
- **SSRF:** the address is checked when the connection opens, which covers DNS rebinding. Mapped, 6to4, Teredo, NAT64, link-local and metadata addresses are refused, redirects are not followed, and the endpoint rule is checked again for every connection. Finding 6 is the only way around it I found.
- **Attached credentials:** sealed, never returned or logged; the API shows at most the last 4 characters.
- **Detach:** only List, Head and Get are ever sent to the source.
- **XML:** no external entities, 4 MiB limit, at most 1,000 deletes and 10,000 parts. Internal errors do not reach the client.

## What ran

On the sandbox `parcel-build`, Go 1.27.5:

- `go vet ./backend/...`: clean.
- All backend packages except `httpapi`: pass.
- `httpapi`: 126 of 126 top-level tests pass, none skipped, including the real S3 clients, ClamAV and the S3 server.
- The same with the renumbered migrations: 125 of 126 pass. `TestS3Clients` failed once with `StorageFull` because the disk of the sandbox was full, and passed when run again with free space.
- Not run: the race detector, the web tests, and anything against AWS or another real provider.
