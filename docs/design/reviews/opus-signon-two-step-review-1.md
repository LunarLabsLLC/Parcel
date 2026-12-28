# Two-step sign-in security review 1

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `afecbd5..73e9aee` on `feat/sign-on`, for issue #24. The provider sign-in of #23 only where this range changes it
- Compared with: ADR 0009, the [threat model](../../security/threat-model.md), `docs/self-hosting/single-node.md`, all as of `73e9aee`

**Verdict: GO at `73e9aee`. No must-fix, 4 should-fix, 7 notes.**

- I found no way to skip the second step, to use it for another account, or to guess it.
- Fix S1 and S3 before the merge. Both need a column in migration `0012` or `0013`, and a migration cannot change once it was applied.
- S2 is one line. S4 can also be accepted, if the threat model says so.

**How to read the evidence**

- **Reproduced**: a throwaway Go test ran against the real server and PostgreSQL 18.7 on `parcel-build`, from a scratch copy.
- **Read**: follows from the source and was not run.
- **Fix, tried**: the fix ran in the scratch copy. The probe then failed to attack, and the 8 or 9 existing tests closest to it passed. The full suite did not run with any of them.
- Line numbers belong to `73e9aee`. Paths start in `backend/internal/identity/`, unless they start with `backend/`.

---

## 1. Must fix

None.

---

## 2. Should fix

### S1. The second step makes an old provider sign-in "recent"

`secondstep.go:62`, `awaitSecondStep`, and `secondstep.go:89`, `finish` · Reproduced · Same cause as S6 in review 3 of #23

**What happens.** The provider says when it last checked the person. `awaitSecondStep` does not save that time, and `finish` opens the session without it. `sessions.authenticated_at` stays empty, so the hour starts now.

**Failure scenario.** The provider last checked Mira 48 hours ago and lets the browser through without asking.

| Mira's account | `GET /admin/authentication` | Start to add another app |
| --- | --- | --- |
| Without two-step sign-in | `403` | Not measured |
| With it, after a code of the app | `200` | `200` |

Someone at the unlocked computer needs only one code to manage the instance and to change how Mira signs in. The threat model (line 152) says that a provider that lets a remembered person through does not give a recent sign-in.

**Limits.** The second step itself is fresh, so this is not a way around it.

**Fix, tried.** Add `authenticated_at timestamptz` to `sign_in_attempts`, save it in `awaitSecondStep` and use it in `finish`. Both requests then answer `403`. The column that review 3 asks for in S6 is the same one, so fix both together.

If a fresh second step should count as recent, write that into ADR 0009 and the threat model instead.

### S2. A session that has ended can still set the first password

`accounts.go:410`, `Service.ChangePassword` · Reproduced

**What happens.** Every other change of a sign-in method checks under the lock that its session still exists. This one does not.

**Failure scenario.** Mira signs in through a provider and has no password. A thief has a recent session.

1. The thief sends `POST /me/password` without `current_password`, and it is still running.
2. An administrator resets Mira's account, which ends every session.
3. The request answers `204`. The password is saved.
4. The thief signs in with it: `200`. After the reset there is no second step any more.

The thief can stretch step 1. The session is checked before the body is read, and the server waits up to 30 seconds for the body (`backend/internal/app/app.go:296`). That part is read, my test used a lock.

The threat model says: "A session that has ended can no longer add or remove a way to sign in, even if its request is already running."

**Limits.** The session must be recent and the account must have no password. Such a thief could also have set the password before the reset, and a reset does not remove passwords.

**Fix, tried.** Start the transaction with the existing helper. The request then answers `401`, and the thief cannot sign in.

```go
if _, err := twostep.LockOwn(ctx, tx, principal); err != nil {
	return err
}
```

### S3. A passkey that cannot work still counts as a way to sign in

`backend/internal/platform/database/migrations/0013_two_step_sign_in.sql:76`, `can_sign_in_without`, and `twostep/twostep.go:184`, `Store.Methods` · Reproduced

**What happens.** A passkey belongs to the host name it was made for. The table does not store that name, so Parcel counts passkeys of an old host name, and also counts them where passkeys are off.

**Failure scenario.** Mira has a provider and one passkey, and no password. The operator changes the host name in `PARCEL_PUBLIC_URL`.

| Request | Answer | Result |
| --- | --- | --- |
| `GET /me/providers` | `can_disconnect: true` | Wrong |
| `DELETE /me/providers/{id}` | `204` | The old passkey answers `401`. Mira has no way in |
| As an administrator, turn off the only provider | `200` | Same for the administrator |

A reset does not help: with only a passkey left it is refused with `409 last_sign_in_method` (read). `GET /auth/attempt` also offers `passkey` as a second step on an instance where passkeys are off.

**Limits.** This needs a new host name. The documents say that passkeys stop working then. They do not say that Parcel lets people remove their last working way in.

**Fix, not tried.** Store the host name with each passkey. Count and offer only passkeys of the current host name, and none while passkeys are off. `uses_two_step` should keep counting all of them, so that a new host name does not turn the second step off.

### S4. Removing a passkey leaves its sessions open

`passkeys/passkeys.go:239`, `Store.Remove`, and `twostep/authenticator.go:117`, `Store.RemoveApp` · Reproduced for passkeys, read for the app

**What happens.** Disconnecting a provider ends the sessions that began there. Removing a passkey does not.

**Failure scenario.** Mira's laptop is stolen, and the thief can unlock it.

1. The thief signs in with the passkey on it. That is a complete sign-in.
2. Mira removes the passkey: `204`.
3. The thief's session still works: `GET /me` answers `200`.
4. During the first hour the thief can start to add an app: `200`. With that, access would last.

The list of sessions does not show which one used the passkey.

**Fix, tried for passkeys.** End the other sessions with that second step when a method is removed. The thief then gets `401`. It needs no new column, but it also ends sessions of the person's other passkeys. `passkey_id` on `sessions` would be exact.

```sql
DELETE FROM sessions WHERE user_id = $1 AND second_step = $2 AND id <> $3
```

If the owner prefers to accept S4, the threat model should say it, and the answer should tell the person to check their sessions.

---

## 3. Notes

| | Finding | Evidence |
| --- | --- | --- |
| N1 | **`500` when the session ends while a set-up starts.** `twostep/authenticator.go:66` and `passkeys/passkeys.go:150` save the set-up for a session that is gone. Nothing is saved wrongly. Use `database.ForeignKeyViolation` and answer `401` | Reproduced for both |
| N2 | **Nobody learns about wrong codes.** Five wrong codes and the wait after them write no audit event and no log line besides the requests. A wrong code after a right password means that someone knows the password. Record it once the account has to wait, and show it to the owner | Reproduced |
| N3 | **A reset is hard to see afterwards.** `twostep/twostep.go:225` records it without an organization, and the only audit API is per organization (`backend/internal/httpapi/routes.go:264`). So it is only in the database. The person is not told at the next sign-in. Looking up an account by email is not recorded at all | Read |
| N4 | **Turning the requirement off needs no recent sign-in.** `backend/internal/httpapi/routes.go:248`: an owner's session from 5 hours ago gets `403` for its own methods, but `200` for `PUT /orgs/{org}/two-step` with `required: false`. Add the same check | Reproduced |
| N5 | **A member who is shut out cannot leave.** `DELETE /orgs/{org}/members/{own id}` answers `403 two_step_required`. An owner has to remove them, or they set up a method first | Reproduced |
| N6 | **A replaced sign-in stays valid until it expires.** Starting a passkey sign-in (`secondstep.go:108`) replaces the cookie but not the row of the old one. The old cookie with the right password still finished the connect step. It needs both and lasts 10 minutes at most. Delete the old row | Reproduced |
| N7 | **Three rules have no test**, see [section 4](#4-mutation-check). The code is right | Reproduced, mutation |

---

## 4. Mutation check

I broke 92 rules of #24, one at a time, on `73e9aee`. The list is my own, not the implementer's 83.

| Result | Count |
| --- | --- |
| A test failed | 89 |
| No test failed | 3 |
| Control without a change, 3 runs | All passed |

- Every failure came from a check in a test, not from a time-out.
- One failure proves little: without the library's own time limit for challenges, no passkey can be added at all.
- **Correction:** in the first run 8 changes had not reached the code, because of a mistake in my script. I found it because they "survived", repaired them and ran them again. All 8 then failed a test. The numbers above include that.

**No test failed for these**, also with a wider set of sign-in tests:

| Changed rule | Where | What a test needs |
| --- | --- | --- |
| Codes up to 60 seconds off are accepted, instead of 30 | `twostep/authenticator.go:202` | A code of 60 seconds ago and one 60 seconds ahead. The test uses 2 minutes |
| The passkey is not locked while it is checked | `passkeys/passkeys.go:310` | Two answers with the same counter at the same moment |
| Removing the last passkey ignores the requirement of an organization | `passkeys/passkeys.go:259` | The case of `TestRequiringTwoStepSignIn` with a passkey. It covers only the app |

My own probes confirm the first and the third in the real code: codes 60 seconds off get `401`, and removing the last passkey gets `409 two_step_required_by_organization`.

---

## 5. What I checked and found right

| Topic | Result | Evidence |
| --- | --- | --- |
| **One place opens sessions** | `signIn` (`accounts.go:331`) locks the account, reads its state again and refuses without the second step. Password, provider, connect step and invitation all go through it | Mutations |
| **Swapping accounts** | The account is fixed when the second step begins. A passkey of someone else is refused | Read, existing test |
| **Attempt in the wrong step** | Codes work only for an attempt that waits for the second step. An attempt works once and expires | Mutations |
| **Reusing a code** | A code works once, also the one from the set-up and with 4 requests at once. A code of the next period also ends the current one | Mutations, reproduced |
| **Guessing** | 24 wrong codes at once: 5 were checked, 19 got `429`. The count belongs to the account. Every step is also limited per address | Reproduced |
| **Recovery codes** | 80 random bits, stored as SHA-256, used in one atomic step that also checks the account. Comparing by hash in the database gives no useful timing | Read, mutations |
| **Secrets** | The app's key is sealed with the account as context and is re-encrypted with a new `PARCEL_SECRET_KEY`. Answers with secrets have `no-store` | Read, reproduced |
| **WebAuthn** | `go-webauthn` 0.18.2. Exact origin and host name, the person is always checked, copied passkeys are refused | Read, mutations |
| **Passkey challenge** | Bound to one attempt and browser, for 5 minutes. 6 equal answers at once opened exactly 1 session, 10 times out of 10 | Reproduced |
| **Other people's passkeys** | Renaming and removing check the owner | Mutations |
| **Requests from other sites** | The 5 new public routes I tried answer `403 cross_origin_request` | Reproduced |
| **Requirement of an organization** | Checked at each request, so it also covers sessions that are open already, and previews. Only owners can change it, only with a session. Keys keep working, as documented | Read, mutations |
| **Administrator** | Look-up and reset need an instance administrator with a recent sign-in. The email in the address is in no log or trace | Read |
| **Finding out who has an account** | The second step and "disabled" are told only after the right password or provider | Mutations |
| **Lock order** | Follows ADR 0009. 28 seconds of sign-ins while methods, providers, the requirement and resets changed: no deadlock and no session without its second step. The 6 answers with `500` are N1 | Reproduced |
| **Dependencies** | OSV lists no known vulnerability for the 10 new modules, on 2026-12-27 | Query |

`go vet` and the unit tests of `identity`, `authz`, `platform/sealing` and `platform/database` pass with the race detector.

---

## 6. Limits of this review

- I did not run the full suite. It needs S3 and ClamAV, and the sandbox was shared and almost full. I ran 33 API tests around #24, the unit tests above and my probes.
- No real security key or phone was used, only the project's device in software.
- The web app has no pages for this yet, so there was nothing to review.
- Migration `0012` does not change in this range. Only `0013` is new.
