# Roles, teams and service accounts: security review 1

Reviewer: Claude Opus 5.6. Issue #25, branch `feat/roles-teams-service-accounts`, `666c95c..95c8f7d`. Review only; the branch was not changed.

## Verdict: GO

No must-fix. I found no way to gain access, to reach another organization, or to use a key that was revoked, disabled or has ended. S4 is about URLs that such a key signed earlier.

Four should-fix findings. Fix S1 and S2 in this branch if you can: both are lock cycles, each fix is a few lines, and I tried both fixes. ADR 0010 says that S2 cannot happen.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | Deleting a service account fails with `500` while its key makes or revokes share links, and the account keeps working | Test, PG18 and PG16 |
| S2 | Should fix | Accepting an invitation fails with `500` while the same address is invited again. New in this branch | Test, PG18 and PG16; base compared on PG18 |
| S3 | Should fix | `project_count`, `holders` and `assigned` count projects that the caller cannot see | Test |
| S4 | Should fix, or accept in writing | Signed REST URLs made by a service account work for up to 7 days after its key or the account is gone | Test, PG18 and PG16 |

Paths are relative to `backend/internal/`. "Test" means a throwaway probe against the real handlers and PostgreSQL; the probes are deleted.

## Should fix

### S1. Deleting a service account that is in use can fail, and the account survives

`access/serviceaccounts.go:187`, `shares/shares.go:299` with `:311`, `shares/shares.go:419` with `:436`

Making a share link locks the bucket, then needs the row of the service account for the foreign key. Deleting the account locks its row first, then waits for the bucket. PostgreSQL ends one of the two with `40P01`. `database.InTx` (`platform/database/database.go:39`) does not try again, so the answer is `500`. The PostgreSQL log names both statements.

**Scenario:** an admin deletes an account while its key creates share links.

| Case | PG18 | PG16 |
| --- | --- | --- |
| Delete, account makes links | 11 of 60 answered `500` | 7 of 60 |
| Same, and the key still worked afterwards | 11 | 7 |
| Delete, account revokes its own links | 3 of 50 answered `500` | 2 of 50 |
| **Disable** or **revoke the key** instead | 0 of 60 each | 0 of 60 each |

It is not a must-fix, because someone with a leaked key cannot use it to stay. With five clients making links without a pause, 5 of 17 deletions failed on each version, never more than 2 in a row, and the slowest answer took 2.2 s. Disabling and revoking always worked.

**Fix:** a service account takes its own row first in `shares.Create` and `shares.change`: `SELECT 1 FROM service_accounts WHERE id = $1 FOR KEY SHARE`, before the bucket or the link is locked. No row means `401`. I tried this in a copy: 0 failed deletions in all of these cases on both versions (the attack with five clients on PG18 only). Add a test that deletes an account while its key makes links.

### S2. Accepting an invitation can deadlock with a second invitation

`tenancy/invitations.go:205` and `:212`, against `:83` and `:108`

`Invite` now runs under the lock on the organization and then waits for the row of the old invitation. Accepting deletes that row first and then waits for the organization, through the foreign key of `memberships`.

**Scenario:** an admin sends the invitation again while the person clicks the first link.

- Forced order: 3 of 3 rounds end in `500` for the person who accepts.
- Without forcing: 14 of 60 rounds. The same test on `666c95c`: 0 of 60.
- Registering with the invitation has the same problem: `500`, and no account is created (forced on both versions; 0 of 30 without forcing).

The invitation that was sent again stays valid, so nobody is locked out for good. ADR 0010 says about accepting and the lock that "the two never get in each other's way". That holds for deleting a role, not for inviting again.

**Fix:** in `AcceptInvitation`, lock the organization `FOR KEY SHARE` after the first `findInvitation`, then read the invitation again. The account is still locked before the organization, as the ADR wants. I tried this in a copy: 0 of 60 on both versions, no `500` in the forced rounds, and registering answers `404 invitation_invalid`, because the first link was replaced. Correct the sentence in the ADR.

### S3. Counts include projects that the caller cannot see

`access/teams.go:39`, `access/serviceaccounts.go:43`, `tenancy/roles.go:50` and `:58`

This confirms the lead from the design brief, for teams and for service accounts. Role usage does the same. The lists leave hidden projects out (`access/projects.go:accessOf`), the counts do not.

**Who can see it:**

| Caller | Result |
| --- | --- |
| Custom role with `member:read` and without `project:read`, no projects | `GET /projects` is empty. `project_count` of a team and of a service account went from 0 to 1 when they got a project |
| Same role, one project given | Sees 1 project, `project_count` 2 for the team, and 1 for an account that has only the hidden project |
| Same, for a role: `GET /roles` | `holders.service_accounts` and `assigned` went from 0 to 1 when the role was given in a hidden project |
| Key of a service account with only `member:read` | `project_count` 2 |
| Project Member, not a lead | `403` for teams, service accounts and roles. **No leak** |
| Project Member who leads the team | The count matches the list, because a lead is in the team. One exception: after the role of the access lost its last project permission, the count stayed 1, the list was empty and the project answered `404` |

Only a number leaks, no name or ID. But the owner asked for "no other project in any list, count or search".

**Fix:** count with the condition that `accessOf` uses: all when the organization role reaches projects, otherwise only projects where the caller has a permission that counts. `selectServiceAccounts` needs the caller for that; today it gets only the organization. For roles, either filter in the same way or say in the ADR that usage counts are for the whole organization.

### S4. Signed REST URLs outlive the service account

`httpapi/objects.go:218`, `signing/signing.go:16`

`POST …/presign` does not look at the end of the key, and the URL does not name the key.

**Scenario:** a key that ends in one hour made a `GET` and a `PUT` URL for seven days. Then I revoked the key, disabled the account and deleted it. After each step the key answered `401`, and both URLs still worked: `GET` `200`, `PUT` `200` with new content. The upload is in the audit log as "Signed URL", without the account.

The threat model accepts this for signed URLs in general ("even after its creator loses access"). ADR 0010 does not mention it for service accounts, where the owner asked for immediate revocation and a maximum lifetime. **S3 presigned URLs are fine:** they stopped at once when the account was disabled, when it lost access, and when the key was revoked.

**Fix:** smallest step: a URL made with a key ends no later than the key. To stop URLs at once, put the ID of the key into the signed claims and check it at use, as the S3 endpoint does. Otherwise, write into ADR 0010 that disabling does not stop signed URLs, and what does (`require_revocable_links`).

## Notes

- **N1. `500` when something disappears in the same moment.** Giving access to a project, making an API key for it (service account or person), or making an S3 key for a bucket answers `500` when the project or bucket is deleted meanwhile (4 of 4 forced cases, SQLSTATE `23503`). Making a share link while the account is deleted can do the same. Nothing is saved. `database.ForeignKeyViolation` exists; map it to `404` or `409`. `access/projects.go:197`, `apikeys/apikeys.go:221`, `apikeys/s3keys.go:154`, `shares/shares.go:311`
- **N2. Roles made by hand in the database can stop the upgrade.** Two custom roles with the same name (upper and lower case count as the same) stop `0014`; a custom role with the key `project-member` stops `0016`. The transaction is rolled back. The old server has no route to make such roles, so this affects only people who wrote to the database. ADR 0010 mentions the keys of the older built-in roles, not these two. `migrations/0014…sql:7`, `migrations/0016…sql:4`
- **N3. Names of hidden buckets and projects can be guessed.** A Project Member with the role Developer in one project gets `409 bucket_name_taken` for the name of a bucket in a hidden project, and `201` for a free name. ADR 0010 accepts this. `buckets/buckets.go:266`
- **N4. A second rotation ends the first old secret at once,** also when its overlap of seven days has just begun. That is the safe direction, but the ADR says the old secret keeps working for the chosen time. `apikeys/apikeys.go:291`, `apikeys/s3accounts.go:97`
- **N5. A role with `project:create` and no permission that counts in a project** creates a project (`201`) and does not find it in the list afterwards.
- **N6. The race suite of `httpapi` is close to Go's limit of 10 minutes.** See the numbers below. CI runs `go test -race ./...` without `-timeout` (`.github/workflows/ci.yml:157`). Set one, or split the package.

## What I attacked, and what held

| Area | Result |
| --- | --- |
| **Privilege escalation** | A random search made role edits, grants, team changes, leads, member changes, account changes, keys, S3 keys and rotations with people and keys of random roles. After each request it compared what everyone can reach. PG18: 3,542 requests, 304 accepted. PG16: 6,143 and 345. **Nobody gained more than the actor had, nobody raised themselves, no key opened more than its maker had.** The search does find broken guards: with `RequireAccessOf`, `MayManage` or the check of the new role switched off, it reported 8, 151 and 2 violations |
| **Last owner** | Two owners who demote each other, or themselves, at the same moment: 6 of 6 rounds leave one owner, on both versions |
| **Cross-tenant** | Existing tests cover all tenant routes with foreign IDs in the path. I added 11 bodies with foreign teams, members, accounts, roles, projects and buckets, and members of another organization in team paths. A foreign ID and a missing ID give the same answer, and the other organization did not change |
| **Existence** | 200 pairs of requests, hidden against missing, for a member and a service account, by ID and by name, over REST and S3: same status, body and content type. Time per request: 27.1 to 28.4 ms hidden, 27.9 to 28.8 ms missing |
| **S3 paths** | 24 tricks with encoded slashes and dots, double encoding, upper case, backslash and repeated parameters, signed and presigned; 13 copy sources; 6 delete keys; tampered tokens and markers; 6 delimiters; another Unicode form of the prefix. No file or name outside of the prefix, nothing changed |
| **Key lifecycle** | Revoking during the overlap ends both secrets. Enabling an account does not bring back revoked or ended keys. Rotating an ended key does not revive the old secret. A revoked key cannot be rotated |
| **Locks** | Mixed stress with 7 workers on roles, access, teams, leads, members, accounts, rotations, notices, invitations, projects, shares and uploads: 1,687 operations on PG18 and 4,091 on PG16 with no server error. S1 and S2 need cases that this mix does not have. Deleting a project and an account together: 0 of 40 (PG18) |

## Migrations

I ran the real servers, not only the migrations. The server of `666c95c` created two organizations, members with each built-in role and with two roles made by hand, keys, a share link and an open invitation over HTTP. Then the server of `95c8f7d` started on the same database.

- **Access:** 780 answers of 15 actors before and after, on each version. I compared the status, the error code and the IDs in lists, apart from the new role in the list of roles. 40 changed on each version, and nobody can open more or less than before. On PG18 I listed every change:
  - 33 for one person whose hand-made role has no permission in projects: `404` instead of `403`, and an empty project list instead of `403`. The ADR describes the `404`.
  - 4 for API keys of people at `POST /invitations`: still refused, now with `session_required`, as the ADR says.
  - 3 for the S3 key of a removed member: still refused, now with `403` instead of `404`, because `0015` revokes it.
- **Second start:** same migrations, same schema, same answers.
- **Open invitation** from before the upgrade still worked, with its role.
- **Old server on the new database** stops with exit code 1 and says to upgrade instead of downgrading.

## Test runs

- **Race suite, PG18.7 and PG16.16, at `95c8f7d`:** every package passes on both. `httpapi`: 350 of 350 top-level tests on each, none skipped, `TestS3Clients` ran on both.
- **One timeout, caused by me:** the first run of `httpapi` hit Go's 10 minutes on both versions, because I ran both suites and probes at the same time on 4 cores. I ran the package again with a limit of 30 minutes: 505 s on PG18 and 623 s on PG16, still with other work beside it. A third run on PG18 with nothing beside it: 421 s, passed.
- **Mutation pass, PG18:** 40 guards switched off one at a time, 40 caught. They cover rule checks, owner-only permissions, the check under the lock and the lock itself, `expected_updated_at`, leads, `404` for hidden projects, S3 prefixes, key end and overlap, disabled accounts, the last owner, keys of former members, and `seen`.

## Not covered

- The web app, which has no pages for this yet.
- Sign-on and two-step sign-in, except where invitations touch them.
- Rate limits, and timing of requests other than reading a project.
- Combinations of three or more changes at the same moment beyond the random stress.
