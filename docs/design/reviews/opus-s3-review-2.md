# S3 endpoint and attached buckets: security review 2

Reviewer: Claude Opus 5.6. Branch `feat/s3-endpoint-attached-buckets` at `5c1ca79`, 33 commits on `e0c7ddc`. Review only; no code was changed.

## Verdict: no-go, one must-fix left

Parts of finished uploads can stay on the disk for good, outside the quota. The fix is small. After it, this branch can merge while the sharing policy is not connected.

Fix findings 2 to 5 before the sharing policy is connected or `scan_private` is turned on.

| # | Rank | Finding | Evidence | Origin |
| --- | --- | --- | --- | --- |
| 1 | Must fix | Parts that arrive while an upload completes, or that a crash leaves behind, stay on the disk uncounted | Test | Race: older. Crash case: new in this branch |
| 2 | Should fix | One slow bucket stops every sync of the instance | Test | Rest of review 1, #5 |
| 3 | Should fix | One slow or very large attached file stops every scan of the instance | Test | Older worker, but attached files make it reachable |
| 4 | Should fix | Dismissing a flagged attached file releases content that nobody scanned | Test | New in this branch |
| 5 | Should fix | Changing credentials starts a second sync of the same organization | Test | New in this branch |

Paths are relative to `backend/internal/`. "Test" means a throwaway probe against the real handlers and PostgreSQL, with a fake S3 server; the probes were deleted afterwards. "Trace" means read in the code, not run.

## Findings of review 1

| # | State | Original attack, run again |
| --- | --- | --- |
| 1 | Fixed | 15 kinds of outage, `GET` and `HEAD` over a public URL and S3 with a range, then a sync. No row changed, every file was back at once, the case stayed `in_bucket`, and no visitor got the error page |
| 2 | Fixed | 31 MiB of `<Contents/>`: peak heap 35 MiB, 1 MiB above the start (was 938 MiB). A full page of 1,000 long keys plus 50,000 empty elements: peak 36 MiB |
| 3 | Fixed as described, but see finding 1 | Six parts of 9 MiB at once, half of them over S3, quota 10 MiB, three rounds: one accepted per round, never more than 9 MiB on disk (was 144 MiB). A refused replacement keeps the accepted part |
| 4 | Fixed | Complete with part 1 and `If-None-Match: *`: 412. Then with part 2: 200, with the bytes and ETag of part 2. Another list afterwards: `NoSuchUpload` |
| 5 | Partly | The claim race is gone (60 rounds, also with the race detector). The harm to other tenants is not, see findings 2 and 5 |
| 6 | Fixed | 67 bucket names, 5 endpoints, 6 regions, both path styles: no request left the endpoint |
| 7 | Fixed | 2^62, 5 TiB + 1 and -1 bytes are skipped and the sync ends `ready`. 1,000,000 files of 5 TiB still fit into `bigint` |
| 8 | Fixed | 0009 and 0010 apply before and after the uncommitted 0007, 0008 and 0011 of the sharing work. S3 audit entries work in both orders |

The notes of review 1 are handled: several ranges, suspended organizations, audited tests and refusals, the `read_object` check and the MD5 backfill. Slow uploads and the number of parts are documented as gaps.

## Decisions of the owner

| # | Decision | State | Evidence |
| --- | --- | --- | --- |
| 1 | Trusted endpoints only, generic errors, SSRF guard | Met | Default `trusted`. `TestAttachRefusesInternalEndpoints` gets one identical answer for listed, unlisted, private and plain HTTP endpoints. The cause is only in the server log |
| 2 | Trust alone never shares | Met. One question in the notes | Forced to `public` in the database with `StandardLinks{}`: nothing leaked, see below |
| 3 | No evidence copy | Met | `remove` and `place_hold` answer `409 file_not_stored_here`; ADR 0007 says so |
| 4 | Audit of changes to the endpoint list | Met | One entry per real change, with time, `system` as actor, revision, before and after. A change to `public` counts too. Same list in another order: no entry. An endpoint with a user name or password is refused at the start (trace) |
| 5 | Presigned URLs follow the policy | Met for S3, partly for REST | Limit cut from none to 1 minute: S3 URLs of 1 hour answer 403, REST URLs of 1 hour still work. Revocable links only: both refused, for reads and writes |
| 6 | Real ETags, independent checksums | Met | Single upload: MD5. Multipart: MD5 of MD5s and `-n`. Attached: passed on and only compared. All 10 algorithms of the AWS SDK are known, and combined CRCs match for 3,000 random files in random parts |

**Unconnected hook.** `app/app.go:Run:229` passes `StandardLinks{}`, which allows nothing. I set the bucket to `public` and its files to `clean` directly in the database, and kept a signed URL from a time when sharing was allowed. Public URL, signed URL, preview without a session, ranges, conditional requests, anonymous and presigned S3 reads and listings, and another organization: every answer was an error without content, ETag or file names. `public_url` was `null` and the presign route answered `attachment_sharing_off`.

## Must fix

### 1. Parts stay on the disk for good, outside the quota

`storage/filesystem/filesystem.go:PutPart:125`, `:writeAtomic:243` (creates the directory again), `:CompleteMultipart:154` and `:168`, `objects/multipart.go:CompleteMultipart:437-453`, `:dropUpload:529`

Completing removes the directory of the upload, then commits. The commit gives back all reserved space and queues no cleanup. Three ways lead to files that no row, quota or job knows about.

**A part arrives between the removal and the commit.** The write creates the directory again and is accepted.

Scenario: a writer sends all but the last byte of three parts, completes the upload with another part, and sends the last bytes. They repeat this.

| 900 rounds, 31 s, parts of 1 MiB | |
| --- | --- |
| Quota | 4 MiB |
| Used and reserved | 1 byte, 0 bytes |
| On disk after the cleanup job | 71 MiB |

Nothing stops further rounds, and larger parts leave more per hit. This is the harm of finding 3 in review 1: one writer can fill the disk of a single-node server.

**A part arrives during the removal.** `RemoveAll` fails with `directory not empty`, and the client gets 500 although the object is assembled: 37 of those 900 completes. The retry succeeds and leaves the directory behind.

**The server stops after assembling.** No attack is needed. The client repeats the complete and gets 200, but every part stays: an object of 1 MiB took 2 MiB, with 0 bytes reserved and no cleanup job. For an upload of 100 GB that is 100 GB lost. This is new: on `e0c7ddc` the repeat assembled again and removed the parts (trace). Now line 154 returns early, because the object already exists.

Fix:

1. Rename the directory away in one step, then delete it. `PutPart` must not create the directory again, so a late part fails with `ErrInvalidUpload`.
2. Remove the parts on the repeat path too.
3. Queue the cleanup of the upload in the commit, for a crash in between. `objects/cleanup.go:erase:98` has to delete the parts even when the object is in use; today it stops there.

## Should fix

### 2. One slow bucket stops every sync

`attached/sync.go:Sync:61-83`, `attached/sync.go:Run:47-59`

`Run` starts four workers and waits for all of them. Workers without work end at once. If one bucket is slow, no new round starts until it is done, so the other three slots help nobody.

One page of one bucket was held for 12 s. A bucket of another tenant that normally syncs in 0.1 s then waited 12.0 s.

In production a page may take 60 s and a slice another 60 s, so each round can last two minutes. More slow organizations add to it, and a user can create any number of them (trace).

`docs/security/threat-model.md:300` says that an organization with slow storage does not stop the others. `TestLongSyncsTakeTurns` claims by hand and never runs the loop, so it misses this.

Fix: let each worker claim and wait on its own, without a shared round.

### 3. One slow attached file stops every scan

`moderation/worker/worker.go:Drain:71-99`, `moderation/worker/worker.go:scanTime:115`

The scan worker has the same shape, and a scan may take 5 minutes plus 1 second for every 10 MiB of announced size.

Scenario, with `scan_private: true`: a tenant attaches a bucket with one file of 5 TiB, and the source sends one byte per second.

| Upload of another tenant to a public bucket | |
| --- | --- |
| Before | `clean` after 0.2 s |
| While the one file is read | Still `pending` after 15 s, visitors get 503 |
| Time the scan may take | 6 days, 1 hour |

- Honest storage does this too. A real file of several terabytes on a trusted endpoint takes hours to hash.
- `docs/security/threat-model.md:428` calls it five minutes or longer, for many files, and only with `PARCEL_ATTACH_ENDPOINTS=public`. One file is enough, and the default mode is affected.
- It needs `scan_private`, which is off by default, or a connected sharing policy.

Fix: independent workers as in finding 2, at most one scan of attached files per organization at a time, and a stop when a source is slower than a minimum speed. Treat attached files above a size limit as too large to scan.

### 4. A dismissal releases content that nobody scanned

`attached/sync.go:apply:280-287`, `moderation/cases/actions.go:dismiss:155-157`

A flagged file that changes at the source stays `flagged` with the new content. It gets no new scan, and the case moves to the new version. `dismiss` then sets `clean`.

Scenario with ClamAV, `malware_action: flag`, `public_exposure: allowed` and a connected policy:

1. ClamAV flags version 1 of `a.txt`. The tenant replaces it with version 2, which is malware too.
2. An administrator dismisses the case as a false alarm.
3. The file is `clean` and a visitor downloads version 2. ClamAV ran once, for version 1.

- The case does not say that the file changed. It shows the finding of version 1 next to the size of version 2.
- The same steps with a file that Parcel stores lead to `pending` and a new scan.
- With the default `requires_hash_scanner` and a hash list, the file was scanned again and quarantined. The default is safe.
- The sharing policy is not connected yet, so today the result is only a wrong `clean` state.

Fix: when a flagged file changed since its finding, `dismiss` sets `pending` or `unscanned`, as for a new version. Add an event to the case when `Follow` moves it.

### 5. New credentials start a second sync

`attached/attached.go:SetCredentials:212-214`, `attached/sync.go:claim:114-116`

`PATCH …/attachment` sets the bucket back to `pending`. The old worker still waits for its page, up to 60 s, but `claim` no longer sees the organization as busy.

Three changes of credentials during one slow page: four workers listed the same bucket at once. The limit of 10 requests per minute allows this all the time. Detaching and attaching again should have the same effect (trace).

Today finding 2 hides it, because one slow bucket already stops everything. With independent workers it becomes the way to hold all four.

Fix: end the running request when its run is replaced, or keep the claim of the organization until the old worker lets go.

## Notes

- **Who may share an attached file** (test, question for the owner): a `viewer` can create a signed link to an attached file, because `presign` asks only for `object:read` (`httpapi/objects.go:presignObject:158`). Files that Parcel stores work the same way. The sharing work has `shares.create`; decision 2 suggests asking for it here.
- **Signed REST URLs keep their lifetime** when the limit gets shorter (test): `httpapi/content.go:121` checks with a lifetime of 0. `docs/storage/s3-compatibility.md:215` says so openly. Refusing a URL whose remaining time is above the limit would close the gap without a new field.
- **Presigned copy** (test): a presigned `PUT` with `X-Amz-Copy-Source` copies a file out of a members-only bucket, although a presigned `GET` of it is refused (`s3api/objects.go:source:144`). The key owner chose both ends and the copy is scanned as a new file, so this is no leak by itself. `loc.CheckShareable()` on the source of presigned requests would make both consistent.
- **Dry run of the policy** (trace): `moderation/policy/dryrun.go:14` counts a trusted attached bucket as public even when the sharing policy closes it.
- **Trusted endpoints include their subdomains** (trace): `attached/remote.go:RoundTrip:114` allows `<bucket>.<endpoint>`, with the client that may reach private addresses. An operator should list a host name that is used for storage only. Worth a line in the self-hosting guide.
- **Connection tests share four slots** (trace): `attached/check.go:try:53`, 20 s each. Two organizations with slow endpoints can keep the others at 429.
- **Lost commit answer** (trace): `objects/multipart.go:releasePart:334`. If the connection breaks while a part commits, Parcel may give the space back twice and delete the accepted part. The check on `pending_bytes` catches most cases, and completing then fails instead of storing wrong data.
- **`docs/readiness.md:50-51`** says that the findings of the review are fixed. Update it after finding 1.

## Merging with the sharing work

- The merge into main is a fast-forward today.
- The uncommitted `buckets/links.go` on main has a third argument, `bucketID`, in `LinkRules`, and no `StandardLinks`. Take that version and change the eight calls in `buckets`, `objects`, `httpapi`, `s3api` and `moderation/cases`.
- Main still has the old `group.Wait` in the scan worker, so finding 3 has to be fixed on either side before the policy is connected.
- `shares/list.go:reach` still asks only `p.Access`. It needs the members-only rule, as review 1 said.

## Checked and sound

- **Crash between reserving and writing** (test): the reserved space and the file go away when the upload completes, is aborted or expires.
- **Presign checks** (test): every presigned S3 method follows the policy, and requests signed in the header are not affected.
- **Roles** (test): a `viewer` cannot test an endpoint or make a bucket public.
- **Style:** no comments in the added code, `gofmt` and `go vet` clean, commit headers within 72 characters, one author, no attribution lines.

## What ran

On the sandbox `parcel-build`, Go 1.27.5:

- `go test ./...`: all 22 packages with tests pass.
- With the race detector: `httpapi` without the client test, `attached`, `s3api`, `storage`, `egress` and `sealing` pass.
- `TestS3Clients` with a freshly built image: all 14 runs pass over HTTP and HTTPS (AWS CLI, AWS SDK for JavaScript, s3cmd, MinIO client, rclone, restic). The image was removed.
- Not run: `golangci-lint` (not installed there), the web tests, the mutation checks that `docs/readiness.md` lists, and anything against AWS or another real provider.
