# OIDC sign-on security review 1

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `2699c28..618e3ae` on `feat/sign-on`, for issue #23
- Compared with: [ADR 0009](../../adr/0009-sign-on.md), [ADR 0004](../../adr/0004-tenancy-and-authz.md), the [threat model](../../security/threat-model.md), `packages/contracts/openapi.yaml`

**Verdict: no-go as found. 1 must-fix, 4 should-fix, 8 notes.**

It becomes a go when M1 is fixed with a test, and S1 to S4 are fixed or accepted by the owner. S3 has to be decided before the merge, because an applied migration cannot be edited later.

No attack from outside opened an account: not through state, code, nonce, a second provider, a forged token, an email address, a redirect or an internal address. The must-fix is about leaving: a provider that an administrator turns off can still open sessions for a while.

**How to read the evidence**

- **Reproduced**: a throwaway Go test ran against the real server and PostgreSQL 18 on `parcel-build`, from a scratch copy of `618e3ae`.
- **Read**: follows from the source and was not run.
- Line numbers belong to `618e3ae`.

---

## 1. Must fix

### M1. A provider that was turned off still opens sessions

`backend/internal/identity/attempts.go:191`, `returning.signIn` · Reproduced

**What happens.** `ReturnFromProvider` checks `enabled` once, at line 142. Then it waits for the provider's token endpoint. The transaction that starts the session does not look again. The provider decides how long the wait is, up to the limit of 15 seconds for each request.

1. A callback arrives. Parcel asks the token endpoint, and the provider holds the answer back.
2. An administrator turns the provider off. The answer is `200`, and the sessions of the provider are deleted.
3. The provider answers. Parcel starts a new session.

| Probe | Result |
| --- | --- |
| Turned off during the token request | One session at the provider that is off, `GET /me` = `200` |
| The provider holds its answer for 13 seconds | The session opened 12.7 seconds after the provider was turned off |
| The account is an instance administrator | `GET /admin/authentication` = `200`, and turning the provider on again = `200` |

**Why it matters.** Turning a provider off is what an operator does when that provider is compromised, so the attacker controls the delay. They keep callbacks waiting all the time. The session that slips through lasts up to 14 days and counts as a recent sign-in. If the account is an instance administrator, the attacker turns the provider on again.

The [threat model](../../security/threat-model.md#3-credential-compromise) (line 150) and ADR 0009 (line 28) both say that turning a provider off ends its sessions.

**The same gap in two more places**

- `attempts.go:356`, `useAttempt`: registering in the connect step while the provider is turned off. `register` = `201`, `GET /me` = `200`. The window is only as long as the administrator's transaction. Reproduced with a held lock.
- `attempts.go:238`, `returning.connect`: a signed-in person still gets a connection to the provider that is off. Reproduced. By the code, it opens the account once the provider is on again.

Deleting a provider is safe: the callback redirects and nobody is signed in. Reproduced.

**Why the tests miss it.** In `TestTurningAProviderOff` the waiting callback arrives after the change. No test turns the provider off while a callback is running.

**Fix, tried in the scratch copy.** Lock the provider first in each transaction that ends a sign-in, and stop when it is off:

```sql
SELECT true FROM identity_providers WHERE id = $1 AND enabled FOR SHARE
```

- In `returning.signIn` and `returning.connect`: as the first statement, before `user_identities` is touched. No row means `refuse(provider_failed)`.
- In `useAttempt`: `FOR UPDATE OF a FOR SHARE OF p` instead of `FOR UPDATE OF a`.

`Store.Update` already holds the row `FOR UPDATE`. So either the session exists before the deletion and is deleted, or the sign-in sees that the provider is off. With this change every probe above ended without a session, and the sign-on tests passed.

`idp.Tamper` with two channels, as in `TestCallbackWorksOnce`, is enough for the missing test.

---

## 2. Should fix

### S1. A sign-in can outlive a disconnect, and the two block each other

`backend/internal/identity/attempts.go:192`, `returning.signIn`, and `backend/internal/identity/connections.go:94`, `Service.Disconnect` · Reproduced

**A session that stays.** `signIn` finds the connection at line 178, outside the transaction. The `UPDATE user_identities` at line 192 then changes no row if the connection is gone, and nobody checks the count.

**A deadlock.** `signIn` locks the connection and then needs the user row. `Disconnect` locks the user row and then needs the connection. PostgreSQL stops one of them, and that person gets a `500`.

25 rounds through the API, with the sign-in and the disconnect at the same moment:

| | As committed | With the fix |
| --- | --- | --- |
| Sessions that outlived the disconnect | 8 | 0 |
| Answers with `500`, each a deadlock in the log | 15 | 0 |

**Failure scenario.** A thief connected their own provider to an account. The owner sees it and disconnects it. A sign-in of the thief at that moment keeps a session for up to 14 days, or the owner's disconnect fails with `500`. The thief cannot see the moment, but can repeat sign-ins.

**Fix.** Refuse when the `UPDATE` changes no row. In `Disconnect`, lock the user `FOR NO KEY UPDATE` instead of `FOR UPDATE`.

### S2. A provider ID in capital letters makes the client secret unreadable

`backend/internal/identity/providers/providers.go:207`, `Store.Create`, and `:252`, `Store.Update` · Reproduced

The ID is part of the encryption. Both functions seal with the ID as the caller typed it, and `open` uses the ID as PostgreSQL writes it, in small letters. `validate.UUID` accepts both.

| Request | Result |
| --- | --- |
| `PATCH …/providers/{ID in capitals}` with a new `client_secret` | `200`, then every start of a sign-in = `500` |
| `POST …/providers` with an `id` in capitals | `201`, then its test = `500` |

**Failure scenario.** `uuidgen` on macOS prints capital letters, and today an administrator has to use the API by hand. A `200` for a new secret locks out everyone who has only this provider. Nothing in the answer says why. Sending the secret again with the ID in small letters repairs it.

**Fix.** Seal with the stored ID: `before.ID` in `Update`, and a canonical form of `in.ID` in `Create`.

### S3. The upgrade reads the whole audit log once for each account

`backend/internal/platform/database/migrations/0012_single_sign_on.sql:31` · Reproduced

The subquery filters by `actor_id`, which has no index. The time grows with accounts × audit events. The server does not answer during it, and `users` and `sessions` are locked.

| Accounts | Audit events | Migration 0012 | Same lookup by `resource_id` |
| --- | --- | --- | --- |
| 200 | 100,000 | 1.5 s | 54 ms |
| 400 | 100,000 | 2.0 s | 38 ms |
| 400 | 200,000 | 4.1 s | 70 ms |

**Failure scenario.** At this rate, 2,000 accounts and 2 million events take more than 3 minutes (calculated, not measured). The health check of the image reports the container as unhealthy after about 2 minutes. An orchestrator that restarts it starts the migration again from the beginning.

**Fix.** Use `e.resource_id = u.id`. `recordAccount` on `main` writes the account's ID there too, and `audit_events_resource_idx` covers it. Change it before the merge: `migrate` refuses a migration that was changed after it was applied.

### S4. An administrator can turn off both of their ways in

`backend/internal/identity/providers/providers.go:290`, `closeProvider` · Reproduced

Each request locks only its own provider. Two requests at the same time each see the other provider still on. An administrator without a password, connected to two providers, turned off both in 14 of 20 tries (13 of 20 in an earlier run).

**Failure scenario.** Two quick clicks on two switches. The current session stays, so it can be repaired until that session ends. After that, nobody can sign in if this was the only administrator. The threat model says that nobody can remove their only way in.

**Fix.** Lock the administrator's row `FOR NO KEY UPDATE` before `can_sign_in_without`. With it: 0 of 20.

---

## 3. Notes

| | Finding | Evidence |
| --- | --- | --- |
| N1 | **`email_verified` as text locks out connected people.** `openid.go`, `discovery.identify`: `"email_verified": "true"` fails the whole token, also for an account that is connected. ADR 0009 says such an account keeps working because `sub` decides. Read the flag leniently, and count everything except `true` as not verified | Reproduced: `refused provider_failed` |
| N2 | **Claim names ignore capital letters.** A signed token with `"sub": "thief"` and then `"SUB": "victim"` signs in as the victim. `EMAIL_VERIFIED` works the same way. It needs a provider that lets people choose the names of claims, and `go-oidc` itself reads `sub` this way. Comparing `sub` with an exact read of the payload closes it | Reproduced |
| N3 | **Creating an account leaves the old session alive.** `signon.go:89`, `registerWithProvider`, and `accounts.go:149`, `createAccount`: signing in replaces the browser's old session, registering does not. The old cookie still answered `200`. Registering with a password does the same on `main` | Reproduced |
| N4 | **A wrong ID gives `500` instead of `404`.** `validate.go:61`, `UUID`, accepts any character in place of a hyphen, and PostgreSQL then refuses the value. The function is older than this work, but `POST /auth/providers/{id}/start` now offers it to everyone, with an `ERROR` line in the log each time | Reproduced |
| N5 | **"Recent sign-in" can be silent.** Parcel sends no `max_age` and does not read `auth_time`. Someone at an unlocked computer gets the instance scope with one click if the provider remembers the person. The gap is documented, and I agree with the text. The next step would be `max_age` and a check of `auth_time` when a recent sign-in is asked for | Read |
| N6 | **Changing the password does not remove a thief's provider.** A provider that was connected with a stolen session still signs in after the owner changes the password. The threat model names the connecting, but not this. Add the sentence, and show the connected providers where the password is changed | Reproduced |
| N7 | **The upgrade stops if `user_identities` has a row.** Nothing on `main` writes to that table, so only rows entered by hand matter. The transaction is rolled back and no data is lost | Reproduced |
| N8 | **Look-alike letters in reported addresses.** `ToLower` turns the Kelvin sign into `k`, so `mi` + U+212A + `e@example.test` is stored as `mike@example.test`. That alone opens nothing. It could occupy an address, or match an invitation whose token has leaked. The function is older than this work | Reproduced (the change of the address only) |

**For the pages of the web app.** The connect step must show the reported address clearly. On a shared computer, the sign-in of the person before can wait there for 10 minutes, and whoever enters their password then connects that person's sign-in to their own account. `DELETE /auth/attempt` belongs on "Cancel" and on signing out.

---

## 4. What held

| Attack | Result | Evidence |
| --- | --- | --- |
| Sign-in forced from another site | 16 of 16 cross-site and same-site requests to `start`, `connect` and `register` = `403` | Reproduced |
| Fixed, stolen or missing `state` | Changes nothing | Existing tests, mutation |
| Same answer twice, also at the same time | One session | Existing test, mutation |
| Code of another person | Refused through PKCE and the nonce | Existing tests, mutation |
| PKCE downgrade | A provider that offers only `plain` is refused. The challenge is always `S256` | Existing test, mutation |
| Mix-up of two providers, with and without `iss` | Refused at both callbacks. Each provider has its own redirect address | Reproduced |
| `none`, `HS256` with the client secret or the public key, foreign key with a known `kid` | Refused | Existing tests, `go-oidc` 3.22.0 read |
| JWKS requests forced by an unknown `kid` | Only the provider itself can cause one, through the token endpoint. Requests at the same time are joined | Read |
| Redirects, private addresses, metadata services, IPv6 and mapped forms, `user@`, similar host names | 22 addresses: none was reached. Redirects are not followed | Reproduced, existing tests |
| DNS rebinding | The address is checked when the connection opens | Existing test, read |
| Open redirect | Always `/login/continue` or `/account/security`, whatever the query or `X-Forwarded-Host` says | Reproduced |
| Unverified address, changed address, same address with another `sub`, same `sub` at another provider | No access to the account | Reproduced, existing tests |
| Connection finished in another session, or after a password change | Refused. 0 connections | Reproduced, mutation |
| Session fixation | Every sign-in makes a new token | Read, see N3 |
| Secrets in logs, answers and the audit log | No client secret, code, `state` or ID token. Text of the provider is cut and escaped | Reproduced |
| Admin API without rights | All 7 operations: `401` for visitors, `403` for members and for an administrator whose sign-in is older than an hour | Reproduced |
| Guessing in the connect step | Limited by address and by account, together with the normal sign-in | Existing test |
| Migration on a new database and from `main` | Works, keeps accounts and sessions, and a second run does nothing | Reproduced, see S3 |

**The implementer's caveats.** Tests were written after the code, so I broke 18 controls one at a time: nonce, `iss`, `azp`, PKCE, `state`, single use, provider binding, session binding, verified address, provider off (callback and connect step), ending sessions (off and disconnect), recent sign-in (connect and first password), expiry, redirects and private addresses. **The tests caught all 18.** They cover the rules well. What they lack is two things happening at the same time, which is where M1, S1 and S4 are.

---

## 5. What ran

| Check | Result |
| --- | --- |
| `go build`, `go vet`, `gofmt` | Pass |
| All 219 tests of `httpapi` with `-race`, with PostgreSQL, S3, ClamAV and Dex | Pass |
| `TestSignInWithDex` on its own | Pass |
| All other packages of `backend` and `packages` with `-race` | Pass |

**Not checked:** `golangci-lint`, a real Google account, a real browser, the generated `web/src/api/schema.ts`, and whether traces are free of codes. For traces I only read that `finish` clears the query.
