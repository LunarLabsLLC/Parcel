# Verification of the sign-on fixes

- Date: 2026-12-28 (UTC)
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `feat/sign-on` at `24853b0`: the fixes of #23 (`c73398a..ad2e0f7`), the fixes of #24 (`a578ea5..addc9f8`), `583d0ed` and `24853b0`
- Compared with: [provider review 3](opus-signon-oidc-review-3.md), [two-step review 1](opus-signon-two-step-review-1.md), [ADR 0009](../../adr/0009-sign-on.md), the [threat model](../../security/threat-model.md)

**Verdict: GO at `24853b0`. No must-fix, 1 should-fix, 7 notes.**

- The scenario of every S finding is closed. N1 and N6 are closed only in part (N18, N19).
- S7 is a gap in the fix of S4. It needs 3 lines and no migration, so it can also follow after the merge.
- I found no way around the self-reset rule, and the new session count shows nothing about other people.

**How to read the evidence**

- **Reproduced**: a throwaway Go test ran against the real server and PostgreSQL 18.7 on `parcel-build`, from a scratch copy.
- **Read**: follows from the source and was not run.
- **Fix, tried**: the fix ran in the scratch copy, and the attack or error was gone.
- New findings continue the numbers of review 3. Line numbers belong to `24853b0`. Paths start in `backend/internal/`, unless they start with another folder of the repository.

---

## 1. Must fix

None.

---

## 2. Should fix

### S7. Replacing the app hides the session that did it

`identity/twostep/authenticator.go:119`, `ConfirmApp` · Reproduced · Gap in the fix of S4

**What happens.** A session remembers the ID of the method that finished it. When a session replaces the app, it goes on, but it keeps the ID of the old app, which no longer exists. No later removal matches it.

**Failure scenario.** A thief has Mira's password and her authenticator app.

1. The thief signs in with a code and replaces the app with their own.
2. Mira still has a session. She sees an app that she does not know and removes it.
3. Parcel answers `{"ended_sessions": 0}`. The thief's `GET /me` still answers `200`.
4. During the first hour, the thief can add a passkey of their own.

The count makes it worse: `0` tells Mira that nobody was signed in with that app.

**Limits.** ADR 0009 (line 130) says that the session that makes a change goes on, so the code does what is written. A password change or the session list still ends the thief's session. A thief who removes a stolen passkey, instead of replacing the app, also stays signed in. The fix below does not change that.

**Fix, tried.** The session that replaces the app moves to the new one, before the other sessions end:

```go
if replaced != nil {
	if _, err := tx.Exec(ctx, `UPDATE sessions SET second_step_method_id = $3 WHERE id = $1 AND second_step_method_id = $2`, principal.SessionID, *replaced, id); err != nil {
		return fmt.Errorf("mark session: %w", err)
	}
```

The thief then gets `401` in step 3.

---

## 3. Notes

### N18. A finished password sign-in or registration leaves the old attempt

`httpapi/accounts.go:192` and `:149` · Reproduced · Rest of N6

A new provider, passkey or two-step sign-in ends the attempt that it replaces. Two paths do not:

| Path | Cookie | Attempt in the database |
| --- | --- | --- |
| Password sign-in without a second step | Cleared | Stays up to 10 minutes |
| Registration with a password | **Stays** | Stays up to 10 minutes |

**Failure scenario.** Someone leaves a provider sign-in at the connect step in a shared browser. Mira registers there with a password. The browser is still at the connect step. If she enters her password there within 10 minutes, the stranger's provider account is connected to hers (`200`), and the stranger can sign in to her account.

After a password sign-in, the same needs a copy of the old cookie.

**Fix, tried.** In `welcome`, call `DropAttempt` and clear the cookie if there is one. Remove the separate `clearCookie` calls at `accounts.go:192` and `signon.go:106`. The old attempt then gives `409` and connects nothing.

### N19. Reading two-step sign-in answers `500` when the session ends in between

`identity/twostep/twostep.go:203`, `Status` · Reproduced with a table lock · Same class as N1, older than these fixes

`GET /me/two-step` and `PATCH /me/passkeys/{id}` answer `500` instead of `401` if the session ends after the request was let in. Nothing leaks.

**Fix, tried.** Return `authz.Unauthenticated()` for `pgx.ErrNoRows`.

### N20. The reset message comes back

`identity/secondstep.go:53` · Reproduced · Part of N3

`reset_at` is hidden while two-step sign-in is on, not removed. If Mira turns it on after a reset and later turns it off herself, she reads again, for up to 30 days, that an administrator reset it. The ADR (line 144) and the threat model (line 168) say "until they turn two-step sign-in on again".

**Fix.** Show it only if no method was added after the reset, or correct the two sentences.

### N21. Two tabs can lose both sign-ins

`identity/attempts.go:286`, `offer` · Reproduced · New with N6

The second sign-in in a browser ends the first. If the first one then comes back from the provider, its `UPDATE` changes no row, but the answer still sets a cookie. That cookie replaces the one of the second sign-in, so both are lost. It fails closed and only costs the person another try.

**Fix, tried.** Return an empty `Return{}` if `RowsAffected()` is 0. The second sign-in then reaches the connect step.

### N22. `ended_sessions` counts sessions that had already expired

`identity/twostep/twostep.go:137` · Reproduced

One live session and two expired ones, not yet cleaned up, gave `3`. Only the person's own sessions are counted.

**Fix.** Count only rows with `expires_at > now()`. `DELETE … RETURNING expires_at > now()` gives both.

### N23. One rule of N16 has no test

`identity/attempts.go:196` · Mutation

Without `&& r.identity.EmailVerified`, a refused address that is not verified would be logged too. No test fails. The effect is one more log line.

### N24. `TestProviderSignInIsLimited` depends on the speed of the machine

`httpapi/signon_test.go:451` · Reproduced

The limiter gives back one try every 6 seconds (`httpapi/server.go:103`). If that happens between the last guess and the sign-in that must be refused, the sign-in is allowed and the test fails. This happened once, in the full suite on PostgreSQL 18 with the race detector. The test passed in 11 other runs: 8 repeats alone and 3 full suites. A probe got `429` at once and `200` after 6.1 seconds. The limiter works as designed.

**Fix.** On a `200`, guess again until the answer is `429` and repeat the check, at most three times.

---

## 4. The fixes, one by one

| Finding | Result | What I checked beyond the tests |
| --- | --- | --- |
| S6 | Closed | A sign-in from 5 hours ago, then registering, also by invitation: first password, app, connecting and administration all `403`. Also when the provider stops sending the time. Allowed at 59:58, refused 3 seconds later |
| S1 | Closed | A provider sign-in from 48 hours ago with app, recovery code and passkey: 8 sensitive requests, each `403`. A passkey alone still counts as recent |
| S2 | Closed | The body of the request was held open, the account was reset, then the body was finished: `401`, no password saved |
| S3 | Closed | 144 combinations of methods and requirement, each with passkeys on and off for this host: `can_remove` and `can_disconnect` always matched the real answer, and nobody lost their last way in. A valid passkey of another host is refused and not offered |
| S4 | Closed, except S7 | Only sessions of the removed method end. Both races that the fix closes are covered |
| N1 | Closed for the three routes | N19 is the same class on two others |
| N2 | Closed | `wrong_codes` reaches only the owner: not organization owners, administrators, member lists, the audit list, `/auth/attempt` or API keys. Broken and very long `User-Agent` values neither fail nor stop the counter |
| N3 | Closed, except N20 | |
| N4 | Closed | An old session gets `403` for on and off. Someone without the permission learns nothing from it |
| N5 | Closed | A shut-out member can leave, but cannot remove others. The last owner cannot leave (`409`) |
| N6 | Closed in part | N18 and N21 |
| N7, N14, N15, N16, N17 | Closed | Tests and mutations only |

**`583d0ed`, the session count.** The count is limited to the caller's own account. I gave a session of another account the same method ID: it did not end and was not counted. Another person's passkey and one that does not exist give the same `404`. A refused removal shows no count and ends nothing.

**`24853b0`, the self-reset.** I sent the caller's own ID in 29 spellings. Lower, upper and mixed case and percent-encoded forms that decode to it gave `403 self_reset`. All others gave `404` or `307`. Two-step sign-in stayed on each time. The rule also closes a way for administrators around `two_step_required_by_organization`.

## 5. The three deviations

1. **N3 shows the reset after the sign-in: right.** After a reset there is no second step at which to show it, and showing it before would tell someone who is not signed in. The web app must read `GET /me/two-step` after each sign-in, or nobody sees it.
2. **N6 applies to every kind of sign-in: right.** It misses the two paths in N18.
3. **S4 also answers `401 invalid_code` in a race: right, and needed.** Without it, a method that was just removed can still open a session. A test fails when the check is removed.

## 6. Other checks

**Full test suite**

| Commit | PostgreSQL | `httpapi` tests | Other packages |
| --- | --- | --- | --- |
| `24853b0` | 18.7, race detector | 287 passed, 1 failed (N24) | All passed |
| `24853b0` | 16.16 | 288 passed | All passed |
| `583d0ed` | 18.7, race detector | 287 passed | All passed |
| `583d0ed` | 16.16 | 287 passed | All passed |

No test was skipped. S3, ClamAV, Dex and the S3 clients were running. At `24853b0`, Go took the results of packages that had not changed from its cache of the runs at `583d0ed`.

**Migrations**, with real servers, `main` to `583d0ed`, on PostgreSQL 18 and 16 (`24853b0` changes none):

- Only `0012` and `0013` ran. Users, organizations, sessions and audit entries were unchanged, and an old session still worked.
- The schema after the upgrade is identical to that of a new database.
- A second start changes nothing. The old server refuses the new database.

**Locks.** 12 workers for 35 seconds on `583d0ed`, about 1,000 requests on each of PostgreSQL 18 and 16: sign-ins, removals, resets, turning providers and the requirement on and off, password changes. No `5xx`, no deadlock and no session without its second step. The order of locks matches ADR 0009.

**Mutations.** I removed or changed 51 rules of these fixes, one at a time. A test failed for 50. The other one is N23.

**API types.** Generated again from the contract at `583d0ed`, they match `web/src/api/schema.ts`.

**My tried fixes.** With the fixes of S7, N18, N19 and N21 together on `583d0ed`, the `httpapi` tests about signing in, accounts, sessions and providers passed on PostgreSQL 18. The full suite did not run with them.

## 7. What I did not check

- A real provider, a real security key or phone, a browser. Dex and a passkey in software only.
- `golangci-lint`: it is not installed in the sandbox. `go vet` on four package trees and `gofmt` were clean at `addc9f8`.
- The web app. It has no pages for this yet.
- An upgrade under traffic or with two servers running at once.

## 8. An incident during this review

Around 03:53 UTC I stopped processes on `parcel-build` by name and not by process ID. That killed a test run that was not mine: `/data/signon`, `httpapi.test`, PID 3851803, the tests of administrators and routes. Discard the result of that run. Another one started there at 03:54:18, and I did not touch it. I told the lead at once and used only process IDs from then on.

## 9. For the lead

1. Decide on S7: before the merge, or as the first change after it.
2. Update `docs/readiness.md`: this review covers the fixes, and nobody has reviewed fixes to S7 or N18 to N24.
