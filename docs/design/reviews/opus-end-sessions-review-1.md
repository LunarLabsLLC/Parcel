# Ending other sessions: security review 1

Reviewer: Claude Opus 5.6. Issue #62, branch `feat/end-sessions` at `0a63898`, changes since `720106c`. Read against ADR 0009 with its addendum "Ending a stolen session", the threat model, and finding N35 in `opus-signon-last-batch.md`. Review only; the branch was not changed.

## Verdict: GO

**There is no must-fix.** When a sign-in began with the choice, the owner stayed signed in and the stolen session ended every time, on PG18 and PG16. The full `-race` suite passes on both.

One thing should be fixed:

- **S1, best before the merge:** after an administrator ends the sessions of a person, the web app sends that person to the security page at every sign-in for 30 days, and never says why. A small fix in the web app is tested below.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | The new notice redirects every sign-in and is never shown or marked | Real server and Chromium on both versions. Stops with the fix |
| N1 | Nit | With a second step, the first of two sign-ins stays, not the later one | The branch's own test |
| N2 | Nit | "They could begin again" is not always true for the exemption | Test on both versions, and read |
| N3 | Nit | The guide stops at the password, and the contract leaves out the choice for administrators | Real server on both versions, and read |
| N4 | Nit | Two rules are not checked reliably by the tests | Mutation pass on PG18 |
| N5 | Nit, older than this branch | Wrong passwords from many addresses keep an owner with only a password out | Real server on both versions |

Paths are relative to `backend/internal/` unless they begin with `docs/`, `web/` or `packages/`.

## Should fix

### S1. The new notice redirects every sign-in and is never shown

`identity/twostep/twostep.go:250`, `web/src/auth/steps/account.ts:24`, `web/src/account/security/Events.tsx:23-25`

`sessions_ended_at` now counts for `notice_pending`. After a sign-in, the web app goes to `/account/security` while `notice_pending` is true. That page draws and marks only `reset_at` and `wrong_codes`, so this notice stays pending until it is 30 days old.

`docs/readiness.md` says that the web app does not show the notice yet. It does not say that the app redirects because of it.

**Reproduced** with the real server and Chromium, on PG18 and PG16:

1. A person signs in with `/login?next=/account/appearance` and lands on `/account/appearance`.
2. An administrator ends their sessions.
3. The person signs in the same way three times. Each time they land on `/account/security`. Nothing on the page mentions the administrator, and no `notices/seen` request is sent.
4. `GET /me/two-step` still answers `notice_pending: true`.

**Fix.** Draw the notice, and include its time in what is marked:

```diff
--- a/web/src/account/security/Events.tsx
+++ b/web/src/account/security/Events.tsx
@@ Events
-  const { wrong_codes: wrong, reset_at: reset, used_recovery_code: used, recovery_codes: codes } = state;
-  const through = newestNotice(reset, wrong?.at);
+  const {
+    wrong_codes: wrong,
+    reset_at: reset,
+    used_recovery_code: used,
+    recovery_codes: codes,
+    sessions_ended_at: ended,
+  } = state;
+  const through = newestNotice(newestNotice(reset, wrong?.at) ?? null, ended ?? undefined);
@@
-          current?.reset_at === reset && current.wrong_codes?.at === wrong?.at
+          current?.reset_at === reset &&
+          current.wrong_codes?.at === wrong?.at &&
+          current.sessions_ended_at === ended
@@
-  }, [state.notice_pending, through, wrong?.at, reset]);
+  }, [state.notice_pending, through, wrong?.at, reset, ended]);
@@
     <>
+      {ended && (
+        <Notice tone="caution">
+          <strong>An administrator signed you out everywhere</strong>
+          <p>On {date(ended, true)}. Your ways to sign in and your API keys did not change.</p>
+        </Notice>
+      )}
```

With it, the first sign-in after step 2 shows the notice and marks it. The second and third land on `/account/appearance`, and `notice_pending` is `false`. The 93 web tests, the linter and the build pass. I ran this browser check on PG16 only. The wording is a proposal and needs the usual design review.

If the page should wait, leave `sessions_ended_at` out of `notice_pending` until it exists. The field itself can stay. I did not test this variant.

## Nits

### N1. Which of two sign-ins stays

`docs/adr/0009-sign-on.md:206`

The ADR says: "Of two at the same moment, the later one stays signed in." That is true when the first step already finishes the sign-in. With a second step, the first one to finish stays and the later one gets `409 sign_in_stopped`. `httpapi/end_sessions_test.go:344` (`TestEveryWayInEndsOthersOneAtATime`) checks exactly that.

**Fix:** "One of two at the same moment stays signed in: the later one, or with a second step the one that finishes first."

### N2. The reason given for the exemption

`docs/adr/0009-sign-on.md:205`

The ADR says that the exemption gives nobody more than they had, because "they could begin again". Someone who had access to a provider only once cannot begin again. Their half sign-in now survives when the owner uses `DELETE /me/sessions`. I confirmed that such a sign-in with the choice survives, and finishes with a right code.

The risk is small. The second step is still needed, the sign-in ends 10 minutes after it began, and a sign-in of the owner with the choice stops it.

**Fix:** give these limits as the reason, instead of "they could begin again".

### N3. The guide and the contract each leave out a step

`docs/self-hosting/single-node.md:184`, `packages/contracts/openapi.yaml:3450`

- **Guide:** it shows only `POST /api/v1/auth/login`. With two-step sign-in this answers `401 second_step_required`, and no session has ended yet. The owner must continue with `POST /api/v1/auth/attempt/code` and the cookie from the first answer. Fix: add this step.
- **Contract:** the text for `self_sessions` sends administrators to `DELETE /me/sessions`. An administrator whose own session was stolen has the problem of N35 there. Fix: name `end_other_sessions` as well, as the ADR does.

### N4. Two rules are not checked reliably

I made 28 changes to the new code, one at a time. The tests noticed 25. The other three:

| Change | Result |
| --- | --- |
| `identity/twostep/twostep.go:250`: the notice replaces an earlier pending one instead of adding to it | No test failed. Fix: a test with new wrong codes beside a `sessions_ended_at` that is already marked |
| `identity/sessions.go:43`: sessions of the own account are locked first | Causes real deadlocks, but `TestTwoAccountsThatSwapBrowsers` failed in only 17 of 40 runs. Fix: run the swap several times inside the test |
| `identity/sessions.go:43`: no `ORDER BY` | 0 failures in 40 runs. `docs/readiness.md` already records this |

The code is right in all three places.

### N5. Wrong passwords can keep an owner out

`httpapi/accounts.go:185`, `httpapi/server.go:111`. **Older than this branch.**

Sign-in is limited to 10 tries a minute for each account, no matter who tries. Someone who knows the address of the owner can use up these tries. The choice does not help then, because the right password gets `429`.

| Wrong passwords from | Right password accepted | Refused with `429` |
| --- | --- | --- |
| 2 addresses | 7 | 10 |
| 30 addresses | 1 | 16 |

Both versions gave the same numbers, over about 22 seconds for each row. Each address stayed within its own limit. Passkeys and providers do not use this limit, and an administrator can still end the stolen session.

**Fix:** add this to the gaps in `docs/security/threat-model.md`. Changing the limit is a separate issue.

## What I checked

Everything ran on PG18.7 and PG16.16, unless it says otherwise.

### 1. The new session always survives

- **Under attack:** 12 ways to sign in, 12 rounds each, against 9 parallel workers that keep ending sessions with the stolen one. These are the nine ways of the branch, plus a recovery code, a provider with a passkey, and the connect step with a passkey. The owner was in, the thief was out and one session was left, each time. No deadlocks and no errors.
- **Real server:** without the choice, the owner was signed out within a second in 3 of 3 sign-ins. With it, the owner stayed and the thief got `401`, for a password alone and for a password with a code 3 seconds later.
- **Ending one session:** each session gets a new random ID, and every request checks its session again. A request that ends a single session cannot name the new one before it exists.
- **Choice made only at the passkey,** also 12 rounds: until then the sign-in is an ordinary one, so the thief can still stop it, and the owner gets `409`. If it finished, only the owner's session was left. This is as documented.
- **Sign-ins that fail end nothing:** a wrong password, a disabled account, a provider sign-in that is too old, a provider that is already connected, and a registration.

### 2. The exemption for `DELETE /me/sessions`

- It covers only sign-ins with the choice. Ordinary ones are removed.
- It does not extend the 10 minutes, also not with new passkey challenges or wrong codes.
- A half sign-in gives no access. An expired one answers `409`, ends nothing and is cleaned up.
- A reset, an administrator, a used recovery link, a new password, turning two-step sign-in off, disconnecting the provider and turning the provider off each stop it.

### 3. The action of an administrator

- **Who:** only an instance administrator with a session and a sign-in from the last hour. API keys get `403 session_required`, a former administrator `403`, and an older sign-in `403 recent_sign_in_required`.
- **Own account:** `403 self_sessions`, also with the ID in capitals.
- **Service accounts:** `404`, and nothing is recorded.
- **Untouched:** I compared users, API keys, S3 keys, passkeys, authenticator apps, recovery codes, connected providers, recovery links, service accounts and memberships before and after. They were identical, and the keys still worked.
- **Audit log:** `account.sessions_revoke` with the administrator, the account and the number of sessions.
- **Notice:** there after 29 days 23 h 59 min, gone after 30 days 1 min. Marking an older notice leaves it pending. Ending your own sessions creates none.

### 4. Locks

- **Mixed load without the race detector:** sign-ins with and without the choice, provider sign-ins, administrators, password changes and sign-outs. 49,089 operations in 90 seconds on PG18 and 23,560 in 60 seconds on PG16, with no deadlock and no server error. For this I used a copy with a higher sign-in limit and a cheaper password hash. The test under attack in part 1 also ran in a copy with the higher limit.
- **Administrators who end each other's sessions,** and the cleanup job during a sign-in: no deadlock.
- **By reading:** I found no cycle in the order of the locks.

### 5. Contract and documents

- `web/src/api/schema.ts` matches the contract. The rename to `SessionsEnded` is safe: the field is the same, and the old name is used nowhere in the repository.
- All tests that the threat model names exist. Apart from S1 and N1 to N3, the documents match what I saw.

### 6. Suites

| Suite | PG18 | PG16 |
| --- | --- | --- |
| Full Go suite with `-race` | Passed, see below | Passed: 469 tests in `httpapi`, 1 skipped, and all other packages |
| Race reports | 0 | 0 |
| Mutation pass, 28 changes | 25 noticed, see N4 | Not run |
| Web: 93 tests, linter, types, build | Passed, no database needed | |

- **PG18:** in the full run, `TestS3Clients` failed with `StorageFull`, because `/tmp` in the sandbox is too small. It passed alone with a larger temporary directory. I did not repeat the full run on PG18.
- **PG16:** `httpapi` ran in two halves at the same time. The skipped test, `TestAFinishedFileHidesNoParts`, needs a storage setting that the test setup does not have.
- **Not checked:** the choice in the web app, which does not exist yet, and several servers on one database.
