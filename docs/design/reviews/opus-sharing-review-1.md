# Sharing and ShareX security review 1

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: the uncommitted sharing work on `main` as of 13:19 EST, before the change to `shares.*` permissions, sharing settings and the cookie. Later edits, including migration 0008 and `sharesettings.go`, are **not** covered
- Compared with: [ADR 0005](../../adr/0005-untrusted-content-origin.md), [ADR 0007](../../adr/0007-content-moderation.md), [ADR 0008](../../adr/0008-sharing.md), the [threat model](../../security/threat-model.md), [DESIGN.md](../DESIGN.md) sections 15.11, 15.25 to 15.27 and 16.4

**Verdict: no-go as found. 1 must-fix, 5 should-fix, 5 notes.**

It becomes a go when M1 is fixed, S1 to S5 are fixed or accepted by the owner, and the new permission model has had its own review.

No way was found around the moderation gate, the password, the download limit, revocation or tenant isolation. The must-fix is a file that a person asked to keep private and that Parcel serves to anyone.

**How to read the evidence**

- **Reproduced**: a throwaway Go test ran against the real server and Postgres on `parcel-build`, from a frozen copy of the tree.
- **Read**: follows from the source and was not run.
- Line numbers belong to the frozen copy. The function name is given because lines are moving.

---

## 1. Must fix

### M1. A "private" upload to a public bucket is public

`backend/internal/httpapi/shares.go:263` and `:279`, `uploadShare` · Reproduced

**What happens.** `visibility=private` only skips the share link. It never looks at the bucket. In a public bucket the file is served to everyone at `/c/{bucket}/{key}`.

1. The bucket is public. A ShareX key uploads with `?visibility=private&naming=original&filename=payroll.txt`.
2. The answer is `201`, with the address "for members" in `url`.
3. An anonymous `GET /c/{bucket}/payroll.txt` answers `200` with the content.

The [ShareX guide](../../self-hosting/sharex.md) promises "stores the file for members only", and the contract says the address "asks for a sign-in". With `naming=original` the name can be guessed, and the bucket ID is part of every public address of that bucket. With `naming=random` the name has 60 random bits, which hides the file but does not close it.

**Fix.** Refuse `visibility=private` in a public bucket before the file is read, for example `409 bucket_is_public`. `loc.Public` is already loaded. Do the same in `createShareXConfig`, so a broken setup is noticed when it is made. The bucket can still become public later, so the guide needs one sentence about that.

**Related, for the interface.** A password, a limit, an end or a revocation protects the link and not the file. For a file in a public bucket, the protected link answered `403` while `/c/{bucket}/{key}` answered `200`. The create dialog should say so for a public bucket.

---

## 2. Should fix

### S1. Creating a link while the file is replaced or deleted deadlocks, and one of the two answers 500

`backend/internal/shares/shares.go:236` to `:247`, `Create` · Reproduced, fix tried

**What happens.** `Create` locks the object (`FOR KEY SHARE OF o`), and then the foreign key check locks the bucket. Uploads and deletions lock in the other order: `buckets.Lock` takes the bucket `FOR UPDATE`, then the object. Postgres ends one of them with `40P01`, which becomes `500 internal_error`. `InTx` does not try again. When the upload loses, the whole file has to be sent again.

Two clients creating links and two changing files, for 6 seconds:

| Case | Links, of which 500 | Changes, of which 500 |
| --- | --- | --- |
| Same file replaced | 9, 6 failed | 8, 3 failed |
| Same file deleted and uploaded | 47, 6 failed | 16, 6 failed |
| Control: another file in the bucket | 648, 0 failed | 487, 0 failed |
| Same file replaced, with the fix | 863, 0 failed | 675, 0 failed |
| Same file deleted and uploaded, with the fix | 914, 0 failed | 395, 0 failed |

A release script that replaces `latest.zip` while someone shares it can hit this. Parallel ShareX uploads do not, because each has its own file.

**Fix.** Call `buckets.Lock(ctx, tx, loc.BucketID)` first in the transaction of `Create`. That is the change measured above.

### S2. `share:write` alone opens files that the key may not read

`backend/internal/httpapi/shares.go:122` `updateShare` and `:158` `restoreShare` · Reproduced

**What happens.** `createShare` asks for `object:read`, "so nobody shares a file they cannot open". Changing and restoring do not. A key with only `share:write` got `403` for the file. It then restored a revoked link (`200`), removed its password (`200`), received the address in the answer, and downloaded the file without any credential.

It needs the ID of the link, which `share:read` lists. The built-in roles always have `object:read`, so this concerns keys with few scopes. The threat model names it as a remaining risk.

**Fix, in the new permission model.** Ask for `object:read` on every change that can open a link: a new or removed password, a later end, a higher limit and restore. Revoking should stay possible without it. With own and all variants, check who made the link inside the same transaction that locks its row.

### S3. A slow upload with a short lifetime is stored without a link

`backend/internal/httpapi/shares.go:243`, `uploadShare`, and `backend/internal/shares/shares.go:129`, `Check` · Reproduced

**What happens.** The end of the link is computed before the body is read, and checked again after the file is stored. With `expires_in_seconds=60` and an upload of 63 seconds, the answer was `422 validation_failed` for `expires_at`. One object was stored and no link exists.

The person sees an error and tries again, which stores another copy under another random name. An upload key cannot delete them, and they count against the quota.

**Fix.** Compute `ExpiresAt` after `Objects.Put`. The lifetime then also starts when the link exists.

### S4. A file name can hide its real extension on the share page

`backend/internal/objects/objects.go:177`, `CheckKey`, shown by `backend/internal/publicpage/templates/share.html` · Reproduced, seen in Chromium

**What happens.** `CheckKey` refuses control characters but not Unicode direction marks. A file named `invoice`, U+202E, `fdp.exe` is shown by Parcel's own page as **invoiceexe.pdf**, with "PDF document" under it, because the uploader also chooses the type. Section 16.4, answer 21 says a stranger should see the whole name before a download. What each browser then calls the saved file was not checked.

The title, the chat preview and the custom embed title take the same characters.

**Fix.** Remove or visibly replace U+202A to U+202E and U+2066 to U+2069 where the page and the preview print a name. Refusing them in new keys and in `line()` for the embed texts is better, but changes the rules for all uploads. Joiners such as U+200D must stay, because emoji and several scripts need them.

### S5. The cookie of a link still works after revoke and restore

`backend/internal/shares/visit.go:76`, `Unlock` and `Unlocked` · Reproduced

**What happens.** The token is bound to the link and the stored hash, and not to the revocation. After unlock, revoke (`410`) and restore, the old cookie got `200`. [Section 15.25](../DESIGN.md#1525-sharing) says: "Someone who entered its password before enters it again." The window is at most the hour of the cookie.

**Fix.** Decide which is right. Either correct the sentence in the design, or bind the token to a value that `Restore` changes.

**For the change to the cookie flags.** `HttpOnly`, `SameSite=Lax` and the path of one link are right and should stay. A cookie that is always `Secure` is refused by browsers on plain HTTP outside the own computer. A right password would then lead back to the password form, so such an instance needs a clear refusal or a documented end of support. (Read)

---

## 3. Notes

### N1. Rate limits fill up again after 10 quiet minutes

`backend/internal/platform/ratelimit/ratelimit.go:57`, `sweep`; used in `httpapi/server.go`, `New` · Reproduced in a unit test

`sweep` forgets a counter after 10 idle minutes, even when it needs longer to refill. Five bursts, 12 minutes apart, wrote 5 `share.password_limit_reached` events in one hour. ADR 0008 and answer 23 promise one. Guesses for one link reach 180 in an hour, where the documented numbers allow at most 140 or so. **Fix:** forget a counter only after the time it needs to refill, `burst / perSecond`, and never before 10 minutes.

### N2. Whole downloads that are not counted, on links without a limit

`backend/internal/httpapi/sharepages.go:138`, `sendShare` · Reproduced

The count looks at the text of `Range`. `bytes=00-`, `bytes= 0-`, `bytes=-10000` for a file of 10,000 bytes, and `bytes=5-` with an outdated `If-Range` all sent the whole file and left `downloads` at 0. The contract says a request counts when it asks for the file from its first byte. **Links with a limit are not affected:** they drop these headers, and the second attempt got `410`. **Fix:** count everything except a clear later part (`^bytes=[1-9]\d*-\d*$` without `If-Range`) and the probe for two bytes.

### N3. An upload key can ask about names and their moderation state

`backend/internal/httpapi/shares.go:264`, `uploadShare` · Reproduced

With `naming=original`, a taken name answers `412 object_exists`, which is documented. A flagged one answers `409 object_under_review` and a quarantined one `403 object_quarantined`, because `PrepareLink` runs before the check for an existing name. **Fix:** before the upload, only check that sharing is open. The full check runs again in `share` after the file is stored.

### N4. The JSON answer tells apart what the page keeps together

`backend/internal/httpapi/sharepages.go:80`, `visitedShare` · Reproduced

| Link | `detail` for programs | Page for people |
| --- | --- | --- |
| Never existed | This **share link** does not exist… | 404, 9,566 bytes |
| File quarantined | This **object** does not exist… | 404, 9,566 bytes |
| Organization suspended | This **bucket** does not exist… | 404, 9,566 bytes |

Only someone who already has the 80 random bits can ask, so nothing can be enumerated. It still tells them that an organization was suspended, which section 15.11 rules out. **Fix:** return one `NotFound` from `visitedShare` for all of them.

### N5. A report about an ended link can hit an innocent file

`backend/internal/shares/visit.go:33`, `Reported` · Reproduced

A link whose file was deleted still reports its bucket and key. When a new file has the same key, the case is about the new file, and quarantining it blocked the new file. Administrators see only metadata, so they cannot notice from the content. **Fix:** when `ObjectID` is empty, treat the address like an unknown link.

---

## 4. What held

| Area | Checked | Result |
| --- | --- | --- |
| Moderation and exposure gate | Page, `/raw`, `/download`, `/oembed`, `HEAD`, ranges, `If-None-Match`, unlock, text snippets, upload with a link, attestation, suspension | Every path goes through `Objects.Content`. Closed exposure is refused before the link is looked up |
| Files that run | HTML, XHTML, SVG, JS, XML as text, PDF, one shared origin | Attachment or `sandbox`, `nosniff`, no script in the policy of the page, text escaped |
| Password | Argon2id with a constant-time comparison; limits are taken before the check; the right password is refused as well above the limit | No oracle found. See N1 |
| Cookie | `__Secure-` and `Secure` on HTTPS, `HttpOnly`, `Lax`, path of one link, bound to link, hash and end | Not usable for another link. See S5 |
| Download limit | One SQL statement; 40 requests at once with mixed ranges on a limit of 3 | Exactly 3 served |
| Revocation | `no-store` on all answers, no signed URL handed out, `Claim` checks the state again | Works with the next request. A running download goes on, as documented |
| Key for one bucket | Every route in the table, other buckets, project, organization, `/me` | Refused. Deleting the bucket deletes the key |
| Tenants and link IDs | Queries always carry organization and project; foreign IDs under the own path | `404` |
| Server-side requests, redirects | No outgoing request; the only redirect uses the stored ID of the link | Nothing to abuse |
| Secrets | The existing tests search logs, audit events and stored idempotent answers for key, password and link | None found |
| `idempotency_secret_not_replayable` | Runs after authorization; a repeat gets `409`; a refused request frees the key; the secret is not stored | Correct |
| Migration 0007 | Applied to a database with 20,000 keys | 0.14 s in one transaction, no rows changed. Writes to `api_keys`, `buckets`, `objects`, `projects` and `users` wait for that time |

**Tests that ran on the frozen copy**

- All 118 existing `httpapi` tests, with Postgres, S3 and ClamAV: pass
- `signing`, `publicpage`, `authz` and `platform/...`: pass
- Share tests and the two gate tests with the race detector: pass

**Not checked:** Safari, the real ShareX and Flameshot, real chat apps, several servers at once, linting, the web app.

---

## 5. Ranked list

| ID | Rank | Where | Failure |
| --- | --- | --- | --- |
| M1 | Must fix | `httpapi/shares.go:263` `uploadShare` | A `visibility=private` upload to a public bucket is readable by anyone |
| S1 | Should fix | `shares/shares.go:236` `Create` | Link creation against replace or delete of the same file deadlocks: `500`, upload lost |
| S2 | Should fix | `httpapi/shares.go:122`, `:158` | A key without `object:read` removes a password or restores a link, then reads the file |
| S3 | Should fix | `httpapi/shares.go:243` `uploadShare` | Upload slower than its lifetime: `422`, file stored without a link |
| S4 | Should fix | `objects/objects.go:177` `CheckKey`, `share.html` | `invoice…fdp.exe` is shown as `invoiceexe.pdf` |
| S5 | Should fix | `shares/visit.go:76` `Unlock` | The old cookie opens a restored link, against the design |
| N1 | Note | `ratelimit/ratelimit.go:57` `sweep` | 5 guessing events an hour, not 1; more guesses than documented |
| N2 | Note | `httpapi/sharepages.go:138` `sendShare` | Whole file sent, count stays 0, on links without a limit |
| N3 | Note | `httpapi/shares.go:264` `uploadShare` | An upload key learns that a name is flagged or quarantined |
| N4 | Note | `httpapi/sharepages.go:80` `visitedShare` | JSON tells unknown, blocked and suspended apart |
| N5 | Note | `shares/visit.go:33` `Reported` | A report on an ended link leads to a new file with the same key |
