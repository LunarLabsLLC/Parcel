# Recovery links: security review 1

Reviewer: Claude Opus 5.6. Issue #61, branch `feat/recovery-link` at `9d2ce1b`, changes since `0a1269e`. Read against ADR 0009 with its addendum, the threat model, and DESIGN.md section 15.39 at `7cb695c`. Review only; the branch was not changed.

## Verdict: GO

**There is no must-fix.** A link works once, also with 24 uses at the same moment. It ends every session, and every link that does not work gets the same answer. The full test suite passes on PG18 and PG16.

Two things should be fixed:

- **S1, best before the merge:** the links of an administrator keep working after that administrator changes their password. The fix is one condition, tested below.
- **S2, before the web pages are built:** the notice after a used link says something false to a person who never had two-step sign-in.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | Links made with a stolen administrator session outlive the administrator's new password | Test on PG18 and PG16. Stops with the fix |
| S2 | Should fix | `reset_at` cannot tell a used link from a reset, so the notice is wrong | Real server on both versions, and the text in the web app |
| N1 | Nit | A provider that is turned on again gets a password beside it | Test on both versions |
| N2 | Nit | A provider that a thief connected can use the exception first | Test on both versions |
| N3 | Nit | 3 of 38 changes to the new code are not noticed by the tests | Mutation pass |
| N4 | Nit | The guide sends the operator to the audit log, but does not say how to read it | Read |

Paths are relative to `backend/internal/` unless they begin with `docs/`, `web/` or `packages/`.

## Should fix

### S1. Links outlive the new password of the administrator who made them

`identity/recovery.go:29`

A link works while its creator is an administrator and is not disabled. Nothing else about the creator counts. If someone steals the session of an administrator, they can create links and keep them. The administrator then changes the password, which ends the stolen session. The links still work for up to 24 hours.

**Reproduced**, with two administrators, Ada and Zoe:

1. A thief with a session of Zoe creates a link for Ada.
2. Zoe changes her password. The thief is signed out (`401`).
3. The check of the link still answers `204`.
4. Zoe's account is also recovered with a link of its own. The thief's link still answers `204`, now at the use.
5. The thief signs in as Ada, with `instance_admin: true`.

**Why it is not a must-fix:** the thief needs a session from the last hour, and could have used the link at once. But an unused link is quiet. No page and no request lists open links; an administrator has to look up each account by its address.

**Fix.** A link also stops when its creator has changed the password since:

```diff
--- a/backend/internal/identity/recovery.go
+++ b/backend/internal/identity/recovery.go
@@ recoveryLinkWorks
-		AND EXISTS (SELECT 1 FROM users i WHERE i.id = l.issued_by AND i.instance_admin AND i.disabled_at IS NULL)
+		AND EXISTS (SELECT 1 FROM users i WHERE i.id = l.issued_by AND i.instance_admin AND i.disabled_at IS NULL
+			AND (i.password_changed_at IS NULL OR i.password_changed_at <= l.created_at))
```

With it, steps 3 and 4 answer `404`, and the thief cannot sign in as Ada. The existing recovery tests pass with it on PG18. I did not run the full suite with it.

- It does not cover an administrator who only ends their other sessions, or who has no password. For those, the self-hosting guide needs a command that deletes the open links of one administrator.
- The rule belongs in `docs/adr/0009-sign-on.md:160`, `docs/security/threat-model.md:198` and the description of `createRecoveryLink`.

### S2. The notice after a used link is wrong without two-step sign-in

`identity/twostep/twostep.go:245`, `web/src/account/security/Events.tsx:51`

A used link sets `reset_at`, also when the account had no two-step sign-in. The contract has no field that says which of the two it was. The web app of today already shows this notice:

> An administrator reset your two-step sign-in. [...] Your authenticator app, passkeys and recovery codes were removed. If you did not ask for this, change your password.

- **For an account without two-step sign-in this is false.** Nothing was reset and nothing was removed.
- **For everyone the important part is missing:** somebody set a new password with a link.
- **The advice fails for the person who needs it most.** If someone else used the link, the owner signs in with a provider and does not know the password. The API lets them replace it, but the form still asks for the current one (`web/src/account/security/Security.tsx:44`).

**Reproduced** on a real server with PG18 and PG16: an account with only a password uses a link and signs in. `GET /me/two-step` then has `reset_at` set, `notice_pending: true` and `on: false`. I read the text in the source and did not open the page.

**Fix:** add a field to `TwoStepSignIn`, for example `reset_by` with `administrator` or `recovery_link`. The event that sets `reset_at` already has its action, so the server knows the answer. The notice for a link then says that a recovery link set a new password, and names removed methods only if there were any. While `password_from_recovery_link` is true, the form leaves the current password out. Question 56 (e) in DESIGN.md asks for the same. I did not build this.

## Nits

**N1. A password beside a provider.** `identity/recovery.go:59`. An account that only a provider opens gets no link. That is checked when the link is created, not when it is used. I turned the provider off, created a link, turned the provider on and used the link: `204`, and the sign-in with the new password works. `docs/security/threat-model.md:204` says that no password appears next to the provider. **Fix:** say in the ADR and the threat model that such a link stays valid, or repeat the check at the use.

**N2. A provider that a thief connected.** `docs/security/threat-model.md:203`. A used link leaves connected providers alone, as documented. If a thief had connected their own, they can sign in after the use. Until the owner signs in with the new password, they can also replace it without knowing it: `204`, and the owner then gets `401`. The owner closes this by signing in at once. The thief could sign in before this change too, so this adds little. **Fix:** tell the person in the guide and in the threat model to sign in right away and to check the connected providers.

**N3. Changes that no test notices.** 35 of 38 changes made a test fail. These three did not:

| Change | What would break | Test to add |
| --- | --- | --- |
| A password sign-in with a second step does not end the exception (`identity/accounts.go:430`) | An owner who uses two-step sign-in keeps it for all 7 days, so a stolen session could replace the password | Set up an app through the provider, sign in with password and code, expect the flag to be false. My probe did this and noticed the change |
| Creating a link does not lock the account (`identity/recovery.go:51`) | Links created at the same moment, or while another is used, are no longer in order | Two creates at once, both `201`, one working link |
| The use keeps the old `password_changed_at` (`identity/recovery.go:194`) | The settings show an old date. With the fix for S1, links would also outlive a recovery of their creator | Compare `password_changed_at` before and after the use |

**N4. Reading the audit log.** `docs/self-hosting/single-node.md:189`. The guide says that the audit log tells what became of a link. These events belong to no organization, and the only request that reads the log is per organization (`httpapi/routes.go:349`). The threat model says so, the guide does not. **Fix:** add the SQL query to the guide.

## Answers to the questions of the brief

### 1. The token

| Question | Result |
| --- | --- |
| Randomness | 32 bytes from `crypto/rand`, 43 characters |
| Storage | SHA-256 of the whole token, plus its first 16 characters to find the row. That leaves 160 random bits for someone who reads the database |
| Leaks | None found in the server log at debug level, a dump of the database, the audit log, or the bodies of `404`, `422` and `500`. I forced four database errors for the last one |
| Comparison | Constant time in the check. The use passes the same check first, then matches the hash again in SQL |
| Same answer | One answer for all eight kinds: unknown, used, expired, revoked, replaced, disabled account, creator no administrator, right start with a wrong rest. Status, headers and body are the same except for the request ID |
| Timing | 400 requests of each kind to `check` and `use`. Medians lie between 451 and 482 µs, and the kinds differ by at most 19 µs in one run. A link whose row still exists takes up to 20 µs longer. Seeing that needs the first 16 characters, so it helps nobody guess |
| Limits | 10 requests per address, shared between check, use and sign-in. The next one gets `429` with `Retry-After` |

### 2. One use

- 6 rounds with 24 uses at once: one `204` and 23 `404` each time. Only the winning password works. The real server gave the same with 20 uses, on both versions.
- 24 rounds of a use against a new link: the use won 9 or 10 times, the new link won 14 or 15 times. The old link never worked after the new one was created, and the new one always did.

### 3. What the use does

- The password is set. The app, passkeys and recovery codes are gone, and so are set-ups that were not finished.
- **No session survives.** I sent 60 sign-ins with passkeys and recovery codes around five uses. 25 finished before a use, and their sessions were gone afterwards. The others were refused. Sign-ins with the old password that wait for a use are refused too. I read that in the code and did not test it separately.
- Parcel has no separate "remember me" token. API keys and connected providers stay, as documented.
- The audit log has creation, use, revocation and expiry, with the right people and without the token.

### 4. Who can do it

- Creating and revoking need an administrator, a session and a sign-in from the last hour. API keys cannot do it.
- Nobody creates a link for themselves. The server refuses it, also with the ID in capitals, and so does the database.
- Disabled accounts and accounts with only a provider are refused as documented, except for N1.
- A link stops when its creator is no administrator any more, also when that happens while the link is being created.
- **A hidden link that comes back is acceptable.** I suspended an owner with `disable_accounts` and lifted it: the link worked again, and so did the old session. The link is no stronger than what comes back anyway, it still ends after 24 hours, it can be revoked while hidden, and the ADR says so.

### 5. The exception for the owner

- It does not reach beyond its window. It ended after the first password sign-in, with and without a second step, and 7 days after the use. It was still there 10 seconds earlier.
- A link that nobody has used does not turn it on, also not after an earlier exception has ended.
- It needs a sign-in from the last hour and is checked again under the lock.
- It survives a sign-in that stopped before the second step, and a disabled account that is enabled again. Both are fine, because nobody got in with the password.
- Inside the window, everyone who can sign in without the password can use it. That is the purpose, and N2 is its price.

### 6. Contract and documents

The contract matches the server, and the generated types match the contract. The documents match except for S2, N1 and N4.

## What ran

Everything ran on `parcel-build`, from this worktree.

| Check | Result |
| --- | --- |
| Full suite with `-race`, PG18.7 | All packages pass. `httpapi` took 670 s |
| Full suite with `-race`, PG16.16 | All pass: 456 tests in `httpapi` and 29 other packages, no data race |
| Real server and database, PG18.7 and PG16.16 | Same results on both |
| 11 extra tests for this review | Ran on PG18 and PG16, without `-race`. They are not in the branch |
| Mutation pass, 38 changes | 35 noticed, 3 not. All on PG18, except one that did not compile at first and ran on PG16 |
| `go vet`, `gofmt`; web types, lint, 90 tests, build | Pass |

- On PG16 I split `httpapi` into two halves that ran at the same time. Together they ran all 457 tests.
- One test was skipped: `TestAFinishedFileHidesNoParts` needs `PARCEL_TEST_S3_DISK`. It has nothing to do with this change.
- **Not run:** `golangci-lint` (not installed on the sandbox) and the JavaScript budget.
- The test services are down, my files on the sandbox are deleted, and `parcel-build` is suspended.
