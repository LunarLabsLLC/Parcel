# Invitations to the instance and administrators: security review 1

Reviewer: Claude Opus 5.6. Issue #74, branch `feat/instance-invitations` at `6151bed`, changes since `09147ae`. Read against ADR 0004, ADR 0009, the threat model, DESIGN.md section 15.42 Part B and decision 31. Review only; the code was not changed.

## Verdict: GO

**There is no must-fix.** No invitation made an administrator, on any path I tried. The instance always kept an administrator, also while eight of them removed each other for 12 seconds. A link worked once, and no link was in a list, a log or a repeated answer.

Two things should be fixed:

- **S1, before the web app gets the button:** someone with a stolen session of an administrator can take over the instance for good and lock the owner out.
- **S2, best before the merge:** links of a former administrator work again when that person gets the right back. One of them can be a recovery link for another administrator. A small fix is tested below.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | A stolen session makes a lasting administrator, who then removes the owner | Test on PG18 and PG16. Trial fix tested, it needs more than a few lines |
| S2 | Should fix | Invitations and recovery links come back with the right of their sender | Test on both versions. Fix tested |
| N1 | Nit | A session that ends while its request waits still makes an administrator | Test on both versions. Fix tested |
| N2 | Nit | A disabled administrator keeps the right, and has it again when enabled | Test on both versions. Fix tested |
| N3 | Nit | `500` when an email address was changed by hand in the database | Test on both versions. Fix tested |
| N4 | Nit | Four places in the documents | Read, one of them tested |

Paths are relative to `backend/internal/` unless they begin with `docs/`, `web/` or `packages/`.

## Should fix

### S1. A stolen session can take over the instance

`httpapi/routes.go:427`

Whoever has the session of an administrator can do everything during the hour after its sign-in. Until now that ended with the session. Now it can last.

**Reproduced** with one administrator, whose sign-in was 50 minutes old:

1. The thief invites an address of their own, creates the account, and makes it an administrator: `200`.
2. The owner signs in again, ends all other sessions and sets a new password. The stolen session is gone: `401`.
3. The account of the thief is still an administrator. The list of invitations is empty.
4. The thief takes the right away from the owner: `200`. The owner gets `403`, and only the database helps.

**Why it is not a must-fix:** it needs the session of an administrator within that hour, and each step is in the audit log. The branch documents it in the threat model and in the guide. With two administrators a thief could already get in for good with a recovery link, but then the other administrator lost their password and noticed. This way is quiet.

**The fix I tried** asks for a sign-in from the last five minutes. A thief who has only the cookie cannot sign in again:

```diff
+	if time.Since(rq.Principal.SignedInAt) > 5*time.Minute {
+		return identity.RecentSignInRequired("Sign in again to do this.")
+	}
```

| Check | Grant, 10 minutes after the sign-in | Around it, with a recovery link for the second administrator |
| --- | --- | --- |
| None, as on the branch | `200` | `200` |
| Only for `setInstanceAdmin` | `403` | **`200`** |
| Also for `createRecoveryLink` | `403` | `403`, no link |

**I did not put it on the branch, because it is more than a few lines.** The existing helper knows one limit, the hour. A second one also needs:

- **The recovery link.** It is in the web app already, and without it the check can be avoided, as the table shows.
- **Sign-in with a provider.** Some providers do not check a person again when Parcel asks. With one that had checked 40 minutes before, three new sign-ins succeeded and the grant was refused each time, without a reason. `identity/attempts.go:234` explains this only after an hour. ADR 0009 says that Google behaves like that.
- **The dialog.** It says "from the last hour" (`web/src/auth/steps/Recent.tsx:97`).

This should be its own issue. Five minutes is a proposal.

### S2. Links come back with the right

`identity/administrators.go:38`, `tenancy/instanceinvitations.go:23`, `identity/recovery.go:30`

An invitation and a recovery link work only while their sender is an administrator. They are not deleted when the right is taken away, so they wait.

**Reproduced** with two administrators, Ada and Zoe:

1. Someone with Zoe's session creates a recovery link for Ada and an invitation.
2. Ada takes the right away from Zoe. Both links answer `404`.
3. Ada gives it back. Both links work again.
4. The recovery link sets a new password for Ada, and the sign-in with it is an administrator.

Taking the right away is what an administrator does first when a session was stolen. In the meantime, no page shows the recovery link: `recovery_link_expires_at` is null while it cannot work. A new password of Zoe ends the recovery link, but not the invitation. An account that signs in with a provider only has no password to change.

**Why it is not a must-fix:** the right has to come back within 24 hours for a recovery link, or 7 days for an invitation. An invitation alone opens an ordinary account. The contract and the ADR say that links work again.

**My answer to open point 6: they should end for good.** The person who gives the right back does not know what is waiting. Whoever still needs a link can make a new one.

**Fix**, tested on both versions. Afterwards both links stay dead, and the list of invitations is empty:

```diff
--- a/backend/internal/identity/administrators.go
+++ b/backend/internal/identity/administrators.go
@@ SetInstanceAdmin
 	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
+		if err := tenancy.HoldNewAccounts(ctx, tx); err != nil {
+			return err
+		}
 		if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE instance_admin OR id = $1 ORDER BY id FOR NO KEY UPDATE`, accountID); err != nil {
@@
 		if err != nil || admin == before {
 			return err
 		}
+		if !admin {
+			if _, err := tx.Exec(ctx, `DELETE FROM instance_invitations WHERE invited_by = $1`, accountID); err != nil {
+				return fmt.Errorf("end invitations: %w", err)
+			}
+			if _, err := tx.Exec(ctx, `DELETE FROM recovery_links WHERE issued_by = $1 AND used_at IS NULL`, accountID); err != nil {
+				return fmt.Errorf("end recovery links: %w", err)
+			}
+		}
```

- **The lock at the start is needed.** Without it, a registration with such a link and this change waited for each other, and the registration got `500`, on both versions.
- **`InviteToInstance` should look at the right again after its lock**, as `SetInstanceAdmin` does. On the branch, a former administrator whose request was waiting got `201`. That dead link replaced a working one from Ada. With the check the answer was `403`, and Ada's link stayed.
- A recovery link that is being created at that very moment can still be left over. I did not test that.
- `TestInstanceInvitationsThatDoNotWork` and `TestUsingAnInstanceInvitationAtTheSameMoment` check the old rule and need a change. So do `packages/contracts/openapi.yaml:3562` and `docs/adr/0004-tenancy-and-authz.md`.

## Nits

**N1. A session that ends while its request waits.** `identity/administrators.go:15`. The change checks again whether the caller is an administrator, but not whether the session still exists. I ended the session while the request waited for the lock: `200`, and the account was an administrator. The time for this is very short. **Fix:** pass the principal instead of its ID, and call `StillSignedIn` after the lock, as changes to the own account do. The answer is then `401`.

**N2. A disabled administrator.** `identity/administrators.go:35`. `409 account_disabled` also stops taking the right away. When the account is enabled, it is an administrator again, and its old session works. So the right can be removed only after it is back. This is rare: a suspension never disables an administrator, so it takes a change by hand in the database. **Fix:** `case disabled && admin:`. The right is then gone while the account is still disabled.

**N3. An address that was changed by hand.** `tenancy/invitations.go:212`. Parcel has no way to change an email address, so an operator may do it in the database. If the new address has an open invitation to the instance, `POST /auth/invitations/accept` answers `500`. Nothing is changed. **Fix**, gives `404 invitation_invalid`:

```diff
+	if p.orgID == "" {
+		return Organization{}, invitationInvalid()
+	}
 	if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR KEY SHARE`, p.orgID); err != nil {
```

**N4. The documents.**

- `docs/self-hosting/single-node.md`, "If somebody else had the session of an administrator": step 2 looks at the open invitations only. One that the thief has used is not in that list (tested), and its account stays. Add `?action_prefix=instance_invitation.`, and say first that the owner has to end the other sessions.
- "Nobody else is an administrator who can sign in" (`docs/adr/0004-tenancy-and-authz.md:157`, and the same in the guide and the threat model) is more than the server checks. It counts every administrator who is not disabled, also one who has lost every way in.
- `docs/design/DESIGN.md:7752` and section 15.42 still say that the route is missing and that administrators are made in the database. For the next version of the brief.
- `docs/readiness.md:32` says that sending an invitation to an organization is API only. The web app can do it since `09147ae`. Older than this branch.

## The open points of the implementer

| # | Point | Judgement |
| --- | --- | --- |
| 1 | The answer is `{invitation, token, url}` | **Accepted.** The same as for an organization, so the web app needs one sheet. It has everything the brief asks for |
| 2 | The limit is per administrator | **Accepted**, the brief asks for it. It does not limit looking up accounts: 40 searches with `GET /admin/accounts` all answered. That is fine, because each one is recorded |
| 3 | `account_disabled` when taking the right away | **Better without it**, see N2 |
| 4 | Inviting shares a lock with registration | **Right, and needed.** Without the lock, an open invitation was left for an account. The password is hashed before the lock, so it is held only for a few queries |
| 5 | A stolen session makes an administrator | **Should be fixed, not here**, see S1 |
| 6 | A link comes back with the right | **It should end for good**, see S2 |
| 7 | Reading the list is not recorded | **Accepted.** It shows addresses that administrators typed, and `instance_invitation.create` has the same ones. It has no IP address and says nothing about accounts |
| 8 | The web app shows "Join null" | **Confirmed** by reading `web/src/auth/Invite.tsx:80`. Line 132 would say "has been invited as null". The accept page has to change before anybody sends such a link to a person |

## What I checked

Unless it says otherwise, everything ran on PG18.7 and PG16.16 with the same result.

### 1. Becoming an administrator

- **By invitation:** the new account is never an administrator. 48 rounds had two registrations with one link, one with another address, and in part a revocation, a replacement and the loss of the right, all at the same moment. No address got two accounts, no open invitation was left for an account, and every account has its invitation in `account.register`.
- **With a provider:** the tests of the branch cover a new account, another address and an account that is connected already. I read the path and found no other way in.
- **As the first account:** only an empty table of accounts makes an administrator, and an invitation needs an administrator who sent it.
- **With a repeated request:** the same key and body gives `409 idempotency_secret_not_replayable`, and another body `422`. The key of one administrator gives another one nothing. After the right is gone, the answer is `403`.
- **On the own account:** `403`, also with the ID in capitals.

### 2. The last administrator

- Eight administrators changed each other at random for 12 seconds, 2,611 requests on PG18 and 2,479 on PG16. There was never less than one, no server error, and the events add up to the final state.
- A suspension and a grant at the same moment: whichever comes first counts, and no account was both disabled and an administrator. For the suspension I used its SQL statement, not the request.

### 3. The link

- 256 random bits, and only a SHA-256 hash in the database. The link is in the fragment of the address.
- Unknown, used, expired, replaced and revoked links, and those of a disabled or former administrator, get the same `404 invitation_invalid`. Two registrations at the same moment are the exception: the second one gets `409 email_taken`. That tells only the holder of the link that the account exists. I did not measure times.

### 4. Other websites

- `POST`, `PUT` and `DELETE` with a foreign `Origin`, with `null` and with the content address, and with `Sec-Fetch-Site: cross-site` or `same-site`: `403`, 21 of 21.
- `GET` with `Sec-Fetch-Site` from another site: `403`. With only a foreign `Origin` it answers, as every `GET` does. The other site cannot read it, and it records nothing.
- A body that is not JSON: `415`.

### 5. The audit log

- Inviting, revoking, giving and taking the right, and `account_exists` each have an event in the same transaction. A request that changes nothing has none.
- An invitation that expires, is replaced or ends because its address registered in another way has no event of its own. The ADR says so for the first two. The `account.register` of that address shows the third.

### 6. Do the tests notice?

I removed 14 rules, one at a time, on PG18. **A test failed each time**, and all passed without a change. The rules: the address, the sender's right at the preview and at the use, the two locks between inviting and registering, the end of an invitation with an account, the lock and three checks of `SetInstanceAdmin`, the withheld answer, the key of the limit, `account.look_up` and the expiry.

### 7. Suites

| Suite | PG18 | PG16 |
| --- | --- | --- |
| `httpapi` with `-race`, 514 tests | 512 passed, 1 skipped, 1 see below | 512 passed, 1 skipped, 1 see below |
| The 29 other packages with tests, with `-race` | Passed | Passed |
| Race reports | 0 | 0 |

- `TestSigningInAgainAndAgainIsLimitedOnAKnownDevice` failed once on each version while both suites and my tests ran together. Its 90 sign-ins then took about two minutes, so the limit filled up again in between. Alone, it passed twice on each version. It has nothing to do with this branch.
- The skipped test, `TestAFinishedFileHidesNoParts`, needs a storage setting that the test setup does not have.
- `golangci-lint`, `go vet`, `gofmt`, the web types, the web lint and 104 web tests pass. The generated types match the contract.
- The full suite did not run with the fixes. For S2, the tests of the last administrator and of links at the same moment ran on both versions. Only the check of the old rule failed.
- **Not checked:** a real server with a browser, because the web app has no page for this yet, and several servers on one database.
- My extra tests are not on the branch.

## Fixes

Added on 2026-12-31 by the implementer. Nobody has reviewed these changes.

| # | Result | What changed |
| --- | --- | --- |
| S1 | Fixed later | Issue #76, with five minutes as proposed, also for taking the right away. A passkey, a provider or a first password that a thief adds to the stolen account led around it too, so an administrator needs the five minutes for those as well. `TestAStolenSessionMakesNoAdministrator`, `TestAStolenSessionOfAnAdministratorAddsNoWayIn`, `TestAProviderThatDoesNotAskAgain` |
| S2 | Fixed | As proposed: taking the right away deletes the open invitations and recovery links of that person, and inviting looks at the right again after its lock. Used recovery links stay, because their accounts can still replace the password. `TestMakingAnInstanceAdministrator`, `TestInstanceInvitationsThatDoNotWork`, `TestUsingAnInstanceInvitationAtTheSameMoment` |
| S2, the link that is being created | Fixed too | The review left this open. Creating a recovery link now takes the same lock and looks at the right again: `403 instance_admin_required`. `TestAFormerAdministratorLeavesNoLink` |
| N1 | Fixed | As proposed. `TestAdministratorsRemoveEachOtherAtTheSameMoment` |
| N2 | Fixed | As proposed. `TestWhoCannotBeMadeAnAdministrator` |
| N3 | Fixed | As proposed. `TestInvitingAnAddressThatHasAnAccount` |
| N4 | Fixed | The guide, ADR 0004, the threat model, DESIGN.md as version 0.42, and the readiness page |

- **Two administrators who create links for each other** at the same moment now take turns. `TestAdministratorsRecoverEachOtherAtTheSameMoment` checked that they do not wait for each other, and now checks that both succeed.
- **When somebody takes the right away by hand in the database, no link is deleted.** The links do not work, but come back with the right. ADR 0004 says so.

The full suite ran with these changes and `-race`, one version after the other:

| | PG18.7 | PG16.16 |
| --- | --- | --- |
| `httpapi`, 515 tests | 514 passed, 1 skipped | 514 passed, 1 skipped |
| The 29 other packages with tests | Passed | Passed |
| Race reports | 0 | 0 |

- The skipped test is `TestAFinishedFileHidesNoParts`, as before. `golangci-lint`, `go vet` and `gofmt` report nothing, and the generated types match the contract.
- Each of 19 rules of these changes was removed or moved before its lock, one at a time, on PG18 and without the race detector. A test failed each time, and all passed without a change.
- **Not checked:** several servers on one database.
