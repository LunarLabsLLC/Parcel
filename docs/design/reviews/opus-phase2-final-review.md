# Phase 2 merge: final security review

Reviewer: Claude Opus 5.6. Branch `merge/phase2-sharing-s3`. Reviewed at `6b15adf`; the branch moved to `b134972` during the review. The two new commits change only the web app and design documents, so every backend result holds for `b134972` as well. Review only: no code was changed.

## Verdict: go

There is no must-fix. The merge lost no guard of either side, and all nine decisions of the owner hold. Finding 1 is about another rule, the operator's switch for public sharing.

Fix findings 1 and 2 before a release. Both are small, and I tried both fixes in a throwaway copy.

| # | Rank | Finding | Evidence | Origin |
| --- | --- | --- | --- | --- |
| 1 | Should fix | Presigned S3 lists, tags and copies still work after the operator closed public sharing | Test | S3 branch, missed in S3 reviews 1 and 2 |
| 2 | Should fix | Quick share: after a cancel that failed, "Retry" makes a public link instead of one with a password | Test | Sharing work, web |
| 3 | Note | A presigned request for tags tells that a quarantined file exists | Test | S3 branch |
| 4 | Note | Settings that become stricter during an upload leave a file without a link | Test | Sharing work |
| 5 | Note | The ShareX guide does not say that a password does nothing in a public bucket | Test | Sharing work |
| 6 | Note | The main checkout has 149 uncommitted files that block the merge | Compared | Process |
| 7 | Note | Readiness and threat model still say "not reviewed" | Read | Docs |

Paths are relative to `backend/internal/` unless they start with `web/`. "Test" means a throwaway probe against the real handlers and PostgreSQL; the probes were deleted afterwards. "Trace" means read in the code, not run.

## Must fix

None.

## Should fix

### 1. Closed sharing does not close presigned lists, tags and copies

`s3api/api.go:checkPresigned:129`; called from `s3api/api.go:121` and `s3api/objects.go:source:162`

`checkPresigned` checks the role, the sharing settings and the trust in the endpoint. It never asks whether the instance serves signed links. Only `getObject` does, because it opens the file as `policy.SignedLink`.

Scenario, reproduced:

1. A member with `shares.create` presigns `GET /files?list-type=2` and sends the URL to someone outside.
2. The operator sets `public_exposure` to `disabled`.
3. The presigned URL of a file answers `403`. **The list still answers `200`, with the name, size, date and ETag of every file.** The ETag of a single upload is the MD5 of its content.

| Presigned request while sharing is closed | Answer |
| --- | --- |
| `GET` and `HEAD` of a file | 403 |
| `ListObjects`, `ListObjectsV2` | **200** with names, sizes, dates, ETags |
| `GET ?tagging` | **200** |
| `CopyObject`, `UploadPartCopy` | **200** |
| Any of them, organization suspended | 403 |

The same happens on a new instance without a hash scanner, where sharing is closed by default.

The documents promise more: "a presigned `GET` counts as a signed link" (threat model, section 20) and "A presigned copy needs a source that may be shared". `TestClosedExposureRefusesEveryPublicPath` checks only `GET` and `HEAD` of a file.

It is not a must-fix: no content leaves, the URL needs a person who may share, and it ends after seven days at most.

**Fix:** in `checkPresigned`, when `reads` is true, return `policy.ExposureBlocked()` unless `Exposure.Serves(policy.SignedLink)`. Add list, tagging and copy to that test. Tried in a copy: list and tags answer 403 after the switch, and the S3, presigned, exposure, attached, signed URL and password tests and all seven S3 clients still pass.

`ListBuckets` and `ListMultipartUploads` do not count as reads, so this fix leaves them open. They show names of buckets and of unfinished uploads. Decide whether they should close too.

### 2. A password can disappear from a quick share

`web/src/transfers/queue.ts:cancel:181`, `web/src/sharing/quick/upload.ts:transfer:43`

`cancel` deletes the password first and then ends the upload on the server. If that request fails, the transfer becomes "Failed" and offers "Retry". The retry finishes the upload and asks for a link with `visibility: password ? "password" : "public"`. The password is gone, so it asks for a public one.

Scenario, reproduced with the real queue and a server that answers the cancel with `503`:

1. Someone shares a file with a password. The file is larger than `max_upload_bytes`, so it goes up in parts.
2. They press Cancel. The server answers `503`.
3. They press Retry. The request for the link is `{"visibility":"public","password":null}`.
4. The transfer is "Done" and shows "Copy link". Nothing says that the password is missing.

Smaller files are safe: they send the chosen visibility, and the server refuses `password` without a password. A project that requires passwords is safe as well.

**Fix:** send `visibility: options.visibility`. Tried in a copy: the request is then `"password"` without a password, which the server refuses with `422` (`sharesettings_test.go:192`). Deleting the password only after `abort` succeeded would also let the retry work.

## Notes

### 3. Tags answer for files that are held back

`s3api/objects.go:getObjectTagging:65`. The presigned `GET` of a flagged or quarantined file answers `404`, and `?tagging` of the same file answers `200`. The file is also in the list. A presigned copy of a flagged file works, and the copy starts as `unscanned`. A quarantined source is refused. The holder of the URL learns that a file exists which `GET` denies. Finding 1 does not fix this.

### 4. A file without a link after a change of the settings

`httpapi/shares.go:uploadShare:313` stores the file, and `:320` creates the link. When an administrator tightens the settings while the file is on its way, the answer is `422 share_policy_violation`, and the file stays without a link. ADR 0008 says "An upload is refused before the file is stored", and the ShareX guide says "Nothing was stored". The file stays private, so nothing leaks. It uses quota, and a retry makes a second file. Reading the settings again just before `Put` makes the window small.

### 5. A password in a public bucket

`httpapi/shares.go:plan:241` refuses `visibility=members` in a public bucket, but not `password`. The link asks for the password, and the public address of the same file answers `200`. ADR 0008 says so ("Passwords do not reach public buckets"), and the address needs the name of the file, which is random by default. `docs/self-hosting/sharex.md` ("A password for every link") does not mention it. One sentence there is enough.

### 6. Merging into the main checkout

`/run/media/luna/Games/Scala Studios/Parcel` is at `e0c7ddc` with 149 changed or new files. They are the sharing work itself, so `git merge` will refuse to overwrite them. I compared all of them with the branch:

| Files | State |
| --- | --- |
| 103 | Identical to the branch |
| 41 | Identical to `8387bf7`, the snapshot that was merged |
| 5 | Other intermediate versions: `DESIGN.md`, `Activity.tsx`, `Case.tsx`, `audit.ts`, `rules.ts`. What differs is older than the branch |

Nothing would be lost, but compare again right before the merge. Clearing that tree needs the owner's word.

### 7. Documents to update after this review

`docs/readiness.md:51-60` ("Not reviewed together yet", "Not reviewed yet", "the third look is open") and the header of `docs/security/threat-model.md` ("No independent security review has happened yet"). Set "security-reviewed" only after findings 1 and 2 are closed.

## Decisions of the owner

| # | Decision | State | Evidence |
| --- | --- | --- | --- |
| 1 | Share permissions | Met | Members reach only their own links, others answer `404`. Four updates, a revoke and a restore of someone else's link: each in the audit log with `administrative`, the owner and the terms before and after, never a password. S3 keys and old API keys have no share right |
| 2 | Settings, 30 days, expiry deletes nothing | Met | Limits take the strictest value and a project can only be stricter. Without settings a link ends after 30 days. After expiry and a sweep: link `410`, file still there |
| 3 | Share cookie | Met | `Secure`, `HttpOnly`, `SameSite=Strict`, path `/s/{id}`, no domain, end time checked by the server, no password inside. No `nosec` or `nolint` in the tree. A planted `Secure: false` in `sharepages.go` is reported as G124, so the check is real |
| 4 | Trusted endpoints | Met | Default `trusted`. One identical answer for listed, unlisted, private and plain HTTP endpoints. The address is checked again for every connection. Changes to the list are in the audit log |
| 5 | Trust alone never shares | Met | A public bucket, a signed URL and a share link all need trust, `share_attached_files` and the permission. Taking either away stops links, signed and presigned URLs with the next request |
| 6 | Presigned URLs follow the policy | Met | `require_revocable_links`, the longest lifetime and `shares.create`, when a URL is made and at every use, for REST and S3 |
| 7 | No way around a password | Met | `unprotected_links_off` and `object_password_protected` on REST `GET` and `HEAD`, S3 `GET`, `HEAD`, tagging and the source of a copy, also for attached files and after a change at the source. A refusal carries no ETag, date, digest or name. The operator's switch is another gate, see finding 1 |
| 8 | One page for stopped URLs | Met for REST | Eight cases gave the same bytes and headers: tampered, malformed, unknown bucket, expired, too long, signed URLs off, password by policy, password link. Programs get JSON. The S3 endpoint always answers with an S3 error, as ADR 0008 says |
| 9 | Real ETags, separate checksums | Met | Single upload: MD5. Multipart: MD5 of the MD5s and `-n`. Attached: the ETag of the source. The SHA-256 is stored apart, and files from before the upgrade keep their old ETag |

## What the merge could have broken

| Question | Result |
| --- | --- |
| Lost guards | None. I read the combined diff of `449af26` for all backend files that are not tests |
| `LinkRules` without a bucket | None. All ten calls pass one. `buckets.Create` passes an empty one, because the bucket does not exist yet. The cache in `cases` now uses the bucket as its key; it used the project before |
| `reach` | Stored files, attached files that may not be shared and attached files that may: the list, the filter with pages of 1, 2, 3 and 100, and the answer to a visitor agree. `members_only` is a `404` for visitors |
| Links when trust or `share_attached_files` changes | They stop with the next request and work again when both return. Refused downloads are not counted. A changed file waits for its scan before it is served |
| `dependents` | Right for a mix of active, expired, revoked and used-up links and for keys. Detaching with three active links: `204`, links gone |
| Migrations | A fresh database, `main` and both development databases end in the same schema. An instance seeded by the code of `e0c7ddc` went from 6 to 11: old signed URLs, ETags, an open multipart upload, cases, roles and counters work, and a second start changes nothing |
| `content_changed` | In the API and the contract, `false` for old cases, `true` after a change at the source. A dismissal then does not release the new content |
| Quota and multipart with share uploads | An open multipart upload reserves space and a ShareX upload gets `507` with nothing stored. Twelve uploads into room for four: exactly four. A share upload against a multipart completion with the same name: one winner, no dangling link. A cut upload leaves nothing |
| Deadlocks | 12 seconds of links, uploads, deletes, settings, syncs, reports and case decisions at once: no 500, no database error, counters exact |

## Earlier reviews

All must-fix and should-fix findings are closed in the merged tree. Tests that replay the original attacks passed here, also with the race detector.

| Review | Finding | Tests |
| --- | --- | --- |
| Sharing 1 | M1 private upload into a public bucket | `TestFilesForMembersNeedAPrivateBucket` |
| | S1 deadlock | `TestLinksDoNotDeadlockWithTheirFile`, own stress run |
| | S2 sharing what a key may not read | `TestShareNeedsReadAccess`, `TestShareXKeyOnlyAddsFilesToItsBucket` |
| | S3 short lifetime and a slow upload | `TestLinkLifetimeStartsAfterTheUpload` |
| | S4 hidden file endings | `TestNamesCannotHideTheirEnding` |
| | S5 cookie after a restore | `TestSharePassword` |
| | N4, N5 | `TestClosedFilesAnswerAlike`, `TestReportsFollowTheFileNotItsName` |
| S3 1 | 1 outage wipes the index | `TestAnOutageOfTheStorageLosesNothing`, `TestAnOutageEndsNoShareLink` |
| | 2 hostile listing | `TestAListingIsBoundedByWhatWasAsked` |
| | 3 parallel parts and the quota | `TestParallelPartsStayWithinTheQuota`, `TestPartsAreReservedBeforeTheyAreStored` |
| | 4 to 8 | S3 review 2 checked 4, 6, 7 and 8; the rest of 5 is S3 2 below. Not attacked again here, except the order of the migrations (8) |
| S3 2 | 1 parts stay on the disk (must fix) | `TestLatePartsDoNotOutliveTheirUpload` with 60 rounds, `TestACrashWhileCompletingLeavesNoParts`. Trace: a late part no longer creates the directory again |
| | 2, 3 one slow source stops everyone | `TestASlowBucketDoesNotStopTheOthers`, `TestSlowAttachedFilesDoNotStopTheOthers`, `TestSlowSourcesAreGivenUp` |
| | 4 dismissal releases unscanned content | `TestADismissalDoesNotReleaseContentNobodyScanned` |
| | 5 second sync after new credentials | `TestOneOrganizationSyncsOneBucketAtATime` |

## Web app, security only

- **Signed URL form:** at `6b15adf` a refused download silently switched the form to "Upload", so a second press could make a URL that replaces the file. `89267a3` fixes it: the method stays, and the button is off until the person chooses. Read, not clicked.
- **Permissions:** the rules for changing, revoking and restoring links match the server. The server decides in every case; the app only hides.
- **Storage and markup:** `localStorage` holds view settings and the last project, no password, key or link. There is no raw HTML. Links open with `noopener`.

## What ran

All on `parcel-build`. Backend at `6b15adf`, web at `b134972`.

| Check | Result |
| --- | --- |
| `go vet`, `gofmt` | Clean |
| golangci-lint 2.16.0, the version of CI | 0 issues, 19 linters, gosec included |
| `go test ./...` with PostgreSQL, Versity S3 Gateway and ClamAV | Pass |
| `TestS3Clients`, checked that it is not skipped | Pass, 7 clients over HTTP and HTTPS |
| `go test -race` for all packages, `TestS3Clients` left out | Pass, no race |
| Web: `tsc --noEmit`, `bun test` | Clean, 62 pass |

**Not checked:** the web app in a browser, web lint and build, real ShareX or Flameshot, Safari, attached storage other than Versity S3 Gateway, more than one server on one database, and load beyond the 12 second run.
