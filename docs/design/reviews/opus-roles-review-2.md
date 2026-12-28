# Roles, teams and service accounts: security review 2

Reviewer: Claude Opus 5.6. Issue #25, branch `feat/roles-teams-service-accounts`, the fixes `95c8f7d..bedb607`. Re-check of [review 1](opus-roles-review-1.md). Review only; the branch was not changed.

## Verdict: GO

No must-fix. S1 to S4 are fixed as reported, on PostgreSQL 18.7 and 16.16. The fixes and the new fields open no way to more access, and the design of S4 is sound.

I found two more should-fix items. Both were already there at `95c8f7d`, and review 1 missed them. The fixes did not cause them.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S5 | Should fix | Deleting a service account can still fail with `500` when a file or bucket that has several of its links goes at the same moment | Test, PG18 and PG16 |
| S6 | Should fix, or accept in writing | A custom role with `api_key:read` sees the ID of hidden projects and buckets, and key prefixes, in the lists of keys. `audit:read` shows the names too | Test |

| From review 1 | Result |
| --- | --- |
| S1 deleting an account that makes or revokes links | Fixed. The rest is S5 |
| S2 accepting an invitation while it is sent again | Fixed |
| S3 counts of hidden projects | Fixed for all counts. S6 is about other lists |
| S4 signed URLs outlive their key | Fixed. Design agreed |
| N1, N2, N4 | Done, and they behave as described |
| N3 | Unchanged, accepted |
| N5, N6 | Read: a note in the ADR and the 30 minutes in CI |

Paths are relative to `backend/internal/`. "Test" means a throwaway probe against the real handlers and PostgreSQL; the probes are deleted. "Forced" means that the probe holds a lock so that the two requests meet in a chosen order.

## Should fix

### S5. Deleting an account can still deadlock with its files

`access/serviceaccounts.go:187`, against `objects/objects.go:630` (delete), `objects/objects.go:493` (replace) and `buckets/buckets.go:361`

Deleting the account changes all rows in `share_links` that name it. Deleting a file or a bucket deletes some of the same rows. Each takes them in its own order, so with several links they can wait for each other. PostgreSQL ends one of them with `40P01`, and the answer is `500`. The log of PostgreSQL names these statements against each other.

**Scenario:** an admin deletes an account while someone deletes or replaces a file that has six of its links. 60 rounds each:

| At the same moment | Deleting the account failed, PG18 / PG16 | The other request failed, PG18 / PG16 |
| --- | --- | --- |
| File deleted | 3 / 4 | 3 / 1 |
| File replaced by an upload | 6 / 4 | 0 / 1 |
| Bucket deleted | 10 / 8 | 0 / 0 |
| File deleted, and its links are changed too | 2 / 7 | 2 / 7 |

When the deletion fails, the account and its keys keep working until someone tries again.

It is not a must-fix, because someone with a leaked key cannot use it to stay. With five clients that upload, make links and delete without a pause, 2 of 14 deletions failed on PG18 and 1 of 13 on PG16, never two in a row. The slowest took 2.7 s. At `95c8f7d` on PG16 it was 6 of 18. Disabling the account and revoking the key never failed.

**Fix:** in `DeleteServiceAccount`, before the `DELETE`, take the account and then the buckets of its links:

```sql
SELECT 1 FROM service_accounts WHERE id = $1 FOR UPDATE;
SELECT 1 FROM buckets WHERE id IN (
  SELECT bucket_id FROM share_links WHERE service_account_id = $1 OR revoked_by_service_account_id = $1
) ORDER BY id FOR UPDATE;
```

I tried this in a copy: 0 failures in every case above, in the attack and in the unforced cases of S1, on both versions. The slowest deletion under the attack took 439 ms. The mixed stress run (3,653 operations, PG18) and 24 of your race tests (PG16) passed. By reading, every path that deletes files or a bucket locks the bucket first (objects, moderation, sync of attached buckets, buckets), so the order stays the same everywhere.

ADR 0010 line 235 says "so neither ends the other". That is true for making, changing and revoking links, and becomes true for files and buckets with this fix.

### S6. Lists of keys and the audit log name hidden projects

`apikeys/apikeys.go:141` `List`, `apikeys/s3keys.go:102` `ListS3`

Both lists return `project_id`, `bucket_id` and `prefix` of every key and do not check whether the caller reaches the project.

**Scenario:** a member has a custom role with `api_key:read` and no permission in projects. The project "Zebra" answers `404` to them. These show its ID, the ID of its bucket and an S3 prefix such as `zebra/`:

- `GET /service-accounts/{id}/keys` and `/s3-keys`
- `GET /api-keys`, and the list of personal S3 keys, which runs the same query

With `audit:read`, the audit log also shows the name of the project. A key of a service account with such a role sees the same.

What limits it: no built-in role is affected, only custom roles and keys that someone gave these permissions. Nobody can open anything with it, and no secret is shown. Project Member, a role with only `member:read`, and team leads get `403` on these lists. I called 22 list and detail routes of the organization as callers without the project; the others showed nothing.

It contradicts `docs/security/threat-model.md:126`: "It is in none of their lists, also not in the projects of a team, a service account or another member."

**Fix, pick one:**

1. Recommended: write it down. Say in ADR 0010 and in the threat model that `api_key:read` and `audit:read` show where keys and events belong in the whole organization, and say it in the description of both permissions. Someone who looks after keys has to see all of them to revoke them.
2. Or leave out keys that are limited to a project the caller cannot reach, with `authz.Reached`, as for the counts. Then a key can exist that the person looking after keys does not see.

## The fixes

### S1: fixed

| Case | PG18 | PG16 | `95c8f7d` |
| --- | --- | --- | --- |
| Forced: create, change, revoke, restore a link, in both orders | 0 of 8 wrong | 0 of 8 | 4 of 8 (PG18) |
| Not forced: delete, disable, revoke the key, delete while it revokes its own links | 0 of 60 each | 0 of 60 each | see review 1 |
| Five clients make links without a pause | 0 of 12 deletions failed | 0 of 12 | see review 1 |

If the link comes first, both requests succeed. If the deletion comes first, the link gets `401`. The slowest deletion took 547 ms on PG18 and 753 ms on PG16.

### S2: fixed

| Case | PG18 | PG16 | `95c8f7d` |
| --- | --- | --- | --- |
| Forced: accept and register, in both orders | 0 of 4 wrong | 0 of 4 | 2 of 4 (PG18) |
| Not forced: accept | 0 of 60 failed | 0 of 60 | 20 of 60 (PG16) |
| Not forced: register | 0 of 30 | 0 of 30 | not run |
| Accept twice, send again, withdraw and remove the sender, all at once | 0 of 40 | 0 of 40 | 13 of 40 (PG16) |

If the new invitation comes first, the old link gets `404 invitation_invalid` and no account is made. If accepting comes first, the sender gets `409 already_member`. No round ended with a wrong membership. Changing and deleting the role while someone accepts: 0 of 40 failed (PG18).

### S3: fixed

Someone who cannot see the project gets 0 for the team, the account, `holders` and `assigned`; at `95c8f7d` it was 1, 1 and 2. Someone with one of two projects sees one. The owner sees all. Same on both versions. A key of the owner that is limited to one project gets `404` for the team.

### S4: fixed, and I agree with the design

**It works.** On both versions, URLs asked for with 7 days end when a key with 1 hour left ends. After the key is revoked or the account is disabled or deleted, `GET` and `PUT` answer `403 signature_revoked`, also with a range or `If-None-Match`. The answers carry `Cache-Control: private, no-store`.

A random run changed keys, roles, access and accounts 324 times (PG18). It compared "the URL opens" with "the key may do this now" 1,944 times: 806 open, 1,138 closed, 0 differences.

**Can someone forge or strip `signer`? No.** The signature covers it. 102 changed requests per version opened nothing: removed, empty, another key, a key of another organization, given twice, other upper and lower case, other encoding, a NUL byte, moved into `type`, used on the preview, put on a URL made with a session, used for another file. The signature is checked before the key is looked up, so nobody can use the endpoint to ask which prefixes exist.

**Does the prefix leak anything useful? No.** The prefix is the public half of the token. Alone, or with a wrong secret, it gets the same `401 invalid_api_key` as a prefix that does not exist, with no useful difference in time (about 25 to 27 ms each). 600 wrong tries did not lock the real key out. Whoever holds the URL learns two things: which URLs come from the same key, and, from `signature_revoked`, that the key has ended or lost access. Both are fine.

**Prefix or key ID?** The prefix is the better choice. A rotation makes a new prefix, so the URLs of the old secret end with the old secret. With the ID they would live on after a rotation because of a leak.

**People's keys too?** Yes, it is the same risk and the same rule.

**Old URLs.** Tested across a real upgrade: a URL that the old server made with a key still opens after the upgrade and after the key is revoked, for up to 7 days, as the docs say. The organization's rule `require_revocable_links` stops all of them at once (`403 presigned_links_off`). That is the answer for someone who revokes a leaked key in the week after the upgrade; the upgrade notes should name it.

### N1, N2, N4 and the new fields

- **N1:** giving access, a key of an account or a personal key while the project goes, and an S3 key while the bucket goes, answer `404` (PG16; your test ran on both).
- **N2:** 11 kinds of hand-made roles upgrade without an error on both versions, among them equal names with the same time, very long names, Unicode, empty names, and the keys `owner`, `admin` and `project-member`. Permissions stay the same.
- **N4:** a second rotation ends the first secret (`401`); the second and third work. As documented.
- **`previous_secret_expires_at`** is only in lists that already show the key. No new reader.
- **`unseen`** counts only the caller's own notices, with the same filter as the list.

## What I attacked and what held

- **Random search for more access:** 2,356 requests on PG18 (197 accepted) and 1,732 on PG16 (160 accepted). After each accepted one it compared what everybody may do. Nobody gained what they could not give.
- **Hidden or missing:** 200 pairs of answers, for a hidden project and for one that does not exist, are the same (PG16). The S3 endpoint answers the same for both when someone creates a bucket.
- **IDs of another organization** in bodies, the last owner, and the life of a key from creation to rotation and revocation (PG16).
- **Mixed stress:** invitations, links, keys, roles, access and deletions at once. 5,071 operations on PG18 and 8,154 on PG16, no `5xx` and no error in the log.

## Upgrade from main

Real servers: `main` with people, hand-made roles, keys and invitations, then `bedb607` on the same database, on both versions.

- 933 answers of 18 callers, before and after. 73 changed, the same on both versions, and **nobody can open more or less than before**:
  - 66 for two people whose hand-made roles have no permission in projects. `403` became `404`, and the list of projects became empty.
  - 4 for API keys that tried to invite someone: now `session_required`.
  - 3 for the S3 key of a removed member: `404` became `403`.
- Hand-made roles keep their permissions and get a new key or a suffix where the name was taken.
- Upgrade and start took 0.5 to 0.6 s. A second start changes nothing.
- The old server refuses the new database and asks to upgrade Parcel.

`0014` and `0016` were edited, so their checksums changed. A development database that already ran the older version of this branch will refuse to start and has to be made again. Databases on `main` are not affected. Do not edit them again after the merge.

## Test runs

| Run at `bedb607` | PG18 | PG16 |
| --- | --- | --- |
| `httpapi` with `-race` | 360 of 360 passed, 0 skipped, 528 s | 360 of 360, 0 skipped, 592 s |
| All other packages with `-race` | 119 of 119, 0 skipped | 119 of 119, 0 skipped |
| `TestS3Clients` | ran and passed | ran and passed |
| Data races, tests and probes | 0 | 0 |

The numbers are top-level tests. My probes ran beside the suite, so the times are on the high side.

**Mutation pass:** 32 changes that each remove or weaken one check, 26 in the new code and 6 in older guards. The tests caught all 32 (PG18).

## Notes

- **N7. The audit log does not name the key behind a URL.** An upload through a signed URL is logged as "Signed URL". The server now knows the key, so its name or prefix could go into the details. That would help after a leak.
- **N8. A signed URL does not count as use of the key.** `last_used_at` stays the same after an upload. Someone could revoke a key that looks unused and end working URLs. Update it, or say so in the docs.
- **N9. Three places say that the fixes had no review:** ADR 0010 line 306, `docs/security/threat-model.md:7` and `docs/readiness.md:8`. They can link to this review now.

## Not covered

- The pages in the web app.
- An invitation accepted through a sign-on provider: I read the code (same function, same order of locks) and did not race it.
- Rate limits.

## State

GO for `bedb607`. Open: S5 and S6, both should-fix.

Next: put the two `SELECT … FOR UPDATE` lines of S5 into `DeleteServiceAccount`.
