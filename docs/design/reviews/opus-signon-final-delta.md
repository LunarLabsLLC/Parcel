# Final review of the sign-on fixes

- Date: 2026-12-28 (UTC)
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `feat/sign-on`, `24853b0..1ec1b5a`: the fixes of the last review, `f337363` and `1ec1b5a`
- Compared with: [fix verification](opus-signon-fix-verification.md), [ADR 0009](../../adr/0009-sign-on.md), the [threat model](../../security/threat-model.md)

**Verdict: GO for merging `1ec1b5a`. No must-fix, 1 should-fix, 6 notes.**

- S7 and N18 to N24 are closed. The same probes fail at `24853b0` where they should.
- The list of methods holds: a session never gets a method that it did not use or add, and only the caller's own sessions end or are counted.
- `1ec1b5a` is sound: only a session of the account can mark its notices, a new one shows again, and the endpoint tells nothing. The accepted limit is fine (N29).
- **S8 is new in this delta and worth fixing before the merge.** It changes one function and needs no migration. Nobody gets access through it, but ending a session can fail.

**How to read the evidence**

- **Reproduced**: a throwaway Go test ran against the real server on `parcel-build`, from a scratch copy, on PostgreSQL 18.7 and 16 unless stated.
- **Read**: follows from the source and was not run.
- **Fix, tried**: the fix ran in the scratch copy and the error was gone.
- Finding numbers continue those of the fix verification. Line numbers belong to `1ec1b5a`. Paths start in `backend/internal/`, unless they start with another folder of the repository.

---

## 1. Must fix

None.

---

## 2. Should fix

### S8. Ending a session can fail while that session confirms an app

`identity/twostep/authenticator.go:103` and `identity/twostep/twostep.go:86` · Reproduced · New in this delta for every account that already uses two-step sign-in

**What happens.** The two sides lock the same two rows in opposite order:

| Request | First | Then |
| --- | --- | --- |
| Confirming an app | Deletes the row in `sign_in_method_setups` | Updates the row in `sessions` (new: at every added method) |
| Ending that session | Deletes the row in `sessions` | Deletes its set-up, through the foreign key |

PostgreSQL stops one of them after a second, and that request answers `500`. Until `24853b0`, the update ran only for the first method of an account.

**Failure scenario.** A thief is signed in as Mira and confirms an app of their own. At the same moment, Mira ends the thief's session in her list. She reads `500`, the thief's app is saved and the thief stays signed in until she tries again.

**How often.** I sent both requests at the same time, without any artificial lock:

| | Rounds | Deadlocks | Of these, ending the session failed |
| --- | --- | --- | --- |
| `f337363`, PostgreSQL 18 | 400 | 49 | 45 |
| `f337363`, PostgreSQL 16 | 150 | 23 | 21 |
| `1ec1b5a`, PostgreSQL 18 | 150 | 31 | 29 |
| `24853b0`, PostgreSQL 18 | 150 | 0 | 0 |
| `f337363` with the fix, PostgreSQL 18 | 400 | 0 | 0 |

Under mixed load it is rare: 2 deadlocks in about 1,100 requests to end a session. Signing out and turning a provider off hit the same deadlock, and the provider then stays on.

**Fix, tried.** `StillSignedIn` in `authz/authz.go:66` locks the session, so both sides start with it:

```go
held, err := db.Exec(ctx, `SELECT 1 FROM sessions WHERE id = $1 FOR NO KEY UPDATE`, p.SessionID)
if err != nil {
	return fmt.Errorf("check session: %w", err)
}
if held.RowsAffected() == 0 {
	return Unauthenticated()
}
return nil
```

All three callers are inside a transaction and have locked the account before. The fix also closes an older gap: today a session can end between this check and the change, and the new passkey is still saved after the owner read `204`. I reproduced that by holding a table lock.

With this fix and that of N27 on `f337363`, the 111 tests about signing in, accounts and providers passed on PostgreSQL 18 with the race detector.

Add `sign_in_method_setups` after the sessions to the order of locks in ADR 0009, line 148.

---

## 3. Notes

### N25. A session can still untie itself from what it brought in

`identity/twostep/twostep.go:141`, `endSessions` · Reproduced · Limit of the design, not new

ADR 0009 (line 130) says that someone with a stolen recovery code who added a method "is out when the owner removes that method". That is true for the session that added it, but not for this chain:

1. The thief signs in with the recovery code and adds passkey A.
2. They sign in with A in a second browser and add passkey B there.
3. In the first browser they remove A. The second session ends, the first goes on.
4. Mira sees only B and removes it. She reads `{"ended_sessions": 0}`, and the first session still answers `200`. During its first hour it can add another passkey.

The same works after a sign-in with a stolen passkey. It gives the thief nothing that a session without any added method would not have. The fix verification already named the root: the session that makes a change goes on.

**Fix.** No code. Correct the sentence in the ADR, and let the web app offer to end all other sessions when someone removes a method that they do not know. `0` must not read like "nobody else was signed in".

### N26. Whoever signs in first can remove the message about a reset

`identity/twostep/twostep.go:238`, `Status` · Reproduced · New with the fix of N20

**Failure scenario.** Someone knows Mira's password and talks an administrator into resetting her two-step sign-in. They sign in, add an app and remove it again. Mira then signs in without a second step and reads `reset_at: null`. At `24853b0` she would have read the time of the reset. The threat model (line 168) counts on this message.

**Fix.** Go back to hiding the message only while two-step sign-in is on, and say in the ADR (line 144), the threat model (line 168) and the contract that it returns for the rest of the 30 days if the person turns it off. That is the other option from N20. A message that comes back is harmless, above all now that `1ec1b5a` opens the page only once for it.

### N27. Turning a provider off can deadlock with a new app in another session

`identity/providers/providers.go:336`, `closeProvider` · Reproduced by holding one row · Older than this delta

`closeProvider` ends sessions of many accounts but locks only the administrator's own account. ADR 0009 says that accounts come before sessions. If a person has two sessions from that provider and confirms an app in one of them, one side answers `500`. When the administrator loses, the provider stays on.

**Fix.** Lock the affected accounts in one statement and in a fixed order: `SELECT 1 FROM users WHERE id = $1 OR id IN (SELECT user_id FROM sessions WHERE provider_id = $2) ORDER BY id FOR NO KEY UPDATE`. Tried together with S8: the provider goes off and the other request gets `401`.

### N28. The threat model does not know the new rule

`docs/security/threat-model.md:163` · Read

It says that removing a method ends the sessions "that it opened". Since `f337363` it also ends those that added it. The ADR and the contract are right.

### N29. A notice can be marked as seen although it appears only afterwards

`identity/twostep/twostep.go:247`, `SeeNotices` · Reproduced by holding one row · Slightly more than the accepted limit

A notice carries the time at which its transaction began, and marking stores the time of the call. So a notice that is saved a moment after `POST /me/two-step/notices/seen` can still count as seen. I got `notice_pending: false` that way for a wait after wrong codes and for a reset.

**The accepted limit is fine, also with this.**

- Only the automatic opening is lost. `wrong_codes` stays on the page for 30 days, and `reset_at` until a method is added.
- The next wait makes it pending again. An attacker who goes on guessing cannot stay hidden.
- After a reset, the old session gets `401`. So only a call that is already running can mark the reset.
- Someone who only guesses codes has no session and cannot mark anything.

**Fix, optional.** Let the web app send the time of the newest notice that it drew, and store that time, but never a later one than `now()`. This closes both windows.

### N30. No test covers the first notice of an account

`identity/twostep/twostep.go:233`, `isNew` · Mutation

`TestNoticesArePendingUntilTheyAreSeen` marks the notices before the first one arrives. If `seen == nil` counted as "not new", nobody who never marked anything would get a notice opened, and no test would fail. That is the usual case. The code is right: a first wait and a first reset both gave `notice_pending: true` on both PostgreSQL versions.

**Fix.** Check `notice_pending` once for an account that never called the endpoint. My probe for this fails with the mutation.

---

## 4. The findings, one by one

| Finding | Result | What I checked beyond the tests |
| --- | --- | --- |
| S7 | Closed | Two replacements in a row from two thief sessions: each ends when its app goes. `24853b0` gave `0` and `200` |
| N18 | Closed | 12 ways in, see section 5 |
| N19 | Closed | Covered by the new test for both routes, and by mutation |
| N20 | Closed as described, but see N26 | A second reset shows again, and one older than 30 days does not |
| N21 | Closed | Also with an account that is already connected, and when the sign-in in between was a password: no cookie is set |
| N22 | Closed | The count equals the list of sessions minus the current one, with sessions that expired, are idle for 7 days, and for one minute less |
| N23 | Closed | Without the check, the test now fails |
| N24 | Closed | Passed in both full suites under load. Without the limit, the test still fails |

**The two places where the implementer went further**

- *Idle sessions in N22: right.* `GET /me/sessions` hides them too, so the two numbers agree.
- *`audit.About` with several actions: right.* Without an action it still returns everything, which the moderation cases need. Mutations of both parts fail a test.

**`1ec1b5a`, the notices**

| Question | Result |
| --- | --- |
| Who can mark | A session of the account. An API key of the owner gets `403` `session_required`. Signed out, and before the second step: `401`. From another site or origin: `403` |
| For whom | Only for themselves. Zoe sent the ID of Rita in the body: Zoe was marked, Rita was not |
| New notices | The first one, another wait and another reset are pending, also after earlier ones were marked |
| Leaks | The answer is an empty `204` with the same headers, with and without two-step sign-in or a notice |

A thief with a session of the account can mark notices too. That hides nothing on the page. Removing the message about a reset is N26.

---

## 5. The questions of the lead

**Can the list get a method that the session never used?** No.

- The ID comes from the row that the same transaction saves, and the session is the one of the request.
- Adding a method in one session leaves the lists of the account's other sessions alone. A wrong code and a refused removal change nothing.
- I wrote a passkey of Mira into the list of a session of Zoe by hand. Mira removed it: Zoe's session went on and was not counted.

**Is there a race on the list?** No. Every change locks the account first.

- Adding and removing at once, in both orders: the thief's session ended each time. If the removal came first, nothing was added.
- 10 workers for 45 seconds at a time, on both versions: about 2,900 passkeys added and 1,170 removed. After 447 of these removals I checked at once: no other session still had the removed method. No session was left without its second step.

**Does the order of locks match ADR 0009?** Not fully: S8 and N27.

**Index or scan?** The query uses `sessions_user_idx` and then looks only at the sessions of that account. A GIN index is not needed.

**Does the count stay in the account?** Yes, see the first answer.

**Does a way in drop an attempt that it still needs?** No. After each of these, no attempt and no cookie was left:

- password, registration, registration with an invitation, provider, passkey alone
- password with a code, password with a passkey, provider with a recovery code
- connecting with a password, connecting with an invitation and a code or a passkey, registering with a provider and an invitation

With an invitation, the person also became a member and the provider was connected, so both survived the second step. A wrong password, a taken address and a wrong code keep the attempt. Accepting an invitation while connecting a provider keeps it too. A stranger left a provider sign-in open and someone else signed in with a password, alone and with a code: the stranger's provider account was not connected.

---

## 6. Other checks

**Full test suite**, with the race detector and without cached results. None failed and none was skipped:

| Commit | PostgreSQL 18.7 | PostgreSQL 16 |
| --- | --- | --- |
| `1ec1b5a` | 408 passed | 408 passed |
| `f337363` | 407 passed | 407 passed |

S3, ClamAV, Dex and the S3 clients were running. `go vet` and `gofmt` are clean.

**Migrations** with real servers, on PostgreSQL 18 and 16:

- `main` to `1ec1b5a` ran only `0012` and `0013`. In every old column of 26 tables nothing changed, except for the new permission `org.security.manage` of owners. An empty, unused table lost a column, as planned.
- An old session and an old password still worked. Every old session starts with an empty list.
- The schema is identical to that of a new database.
- A second start changes neither schema nor data.
- The server of `main` refuses the new database and changes nothing.
- A database with the earlier `0013` is refused with a clear message, as the commit says.

**Mutations.** One rule removed or changed at a time:

- 25 rules of the fixes: a test failed for each.
- 10 rules of `1ec1b5a`: a test failed for 8. One of the other two is N30. The other changes nothing: a message about a reset and a newer wait cannot be there at the same time, because a wait needs a new app, and a new app ends the message.

**Contract.** Until `f337363` only descriptions changed, and the generator removes them. For `1ec1b5a` I generated `web/src/api/schema.ts` again: it is identical.

---

## 7. What I did not check

- `golangci-lint`: not installed in the sandbox.
- A real provider, security key or browser. The web app has no pages for this yet.
- An upgrade under traffic, or two servers at once.
- The full suite with the fixes of S8 and N27.

## 8. For the lead

1. Decide on S8: I would take it before the merge. As its test: hold `authenticator_apps`, confirm an app, end that session, release, and expect no `500`.
2. Choose between the message that returns and the one that can be removed (N26).
3. Update `docs/readiness.md`: this review covers S7, N18 to N24, `f337363` and `1ec1b5a`. Fixes to S8 and N25 to N30 would be new.
