# OIDC sign-on security review 2

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `618e3ae..9388d9d` on `feat/sign-on`, for issue #23
- Compared with: [review 1](opus-signon-oidc-review-1.md), [ADR 0009](../../adr/0009-sign-on.md), the [threat model](../../security/threat-model.md), `packages/contracts/openapi.yaml`

**Verdict: no-go at `9388d9d`. 1 must-fix, 1 should-fix, 5 notes.**

It becomes a go when M2 is fixed with a test, and S5 is fixed or accepted by the owner. Both fixes are small, and both worked in a scratch copy. The numbers continue those of review 1.

M1 and S1 to S4 of review 1 are closed. The original attacks no longer work, also not at the same moment. The notes are closed too, with two exceptions:

- The fix of N4 changed one of two places that tell an ID from a name. Now the two disagree, and that is the must-fix M2.
- The fix of N5 can be bypassed at some providers. That is S5.

**How to read the evidence**

- **Reproduced**: a throwaway Go test or script ran against the real server on `parcel-build`, from scratch copies.
- **Control**: the same probe on `618e3ae`, to show that it finds the old defect.
- **Read**: follows from the source or from documentation and was not run.
- Line numbers belong to `9388d9d`. In the scratch copies the limit for sign-in attempts was raised, otherwise the probes with many rounds stop at `429`.

---

## 1. Must fix

### M2. A name can point to another bucket, project or organization

`backend/internal/authz/authz.go:172`, `reference`, and `backend/internal/platform/validate/validate.go:70`, `UUID` · Reproduced · New since `7f15a49`

**What happens.** The API accepts an ID or a name in `{org}`, `{project}` and `{bucket}`. Two functions decide what an ID looks like:

| Function | Used for | Accepts `68a254e5x4c64x4523x9ea0x1e8bc4384927` as an ID |
| --- | --- | --- |
| `validate.UUID` | Refusing names that look like an ID | Before: yes. Now: no |
| `authz.reference` | Finding the thing in the address | Yes, unchanged |

So this name can now be created. Everyone who uses it afterwards reaches the thing with that **ID**, not the thing with that name.

**Failure scenario, run with real roles.** A developer may create projects and buckets, but not delete them.

1. A developer takes the ID of the real project, replaces the hyphens, and creates a project with that slug, named "Old copy, delete me".
2. The owner deletes it through the API by its slug: `204`.
3. The real project is gone. The decoy is still there.

| The owner uses the name of the decoy | Result |
| --- | --- |
| `DELETE …/projects/{slug}` | The real project is deleted |
| `DELETE …/buckets/{name}/objects?key=secret.txt` | The file in the real bucket is deleted |
| `PATCH …/buckets/{name}` with `visibility: public` | The real bucket is public, the decoy stays private |

An organization with such a slug cannot be opened by it: creating it gives `201`, reading it `404`.

**Limits.** The web app sends IDs, so only scripts and other API callers are affected. Nobody gets into an organization they do not belong to, because membership is still checked.

**Control.** On `618e3ae` the name is refused with `422`.

**Why before the merge.** Names that were created in the meantime stay in the database. The fix makes them ordinary names again, so nothing has to be cleaned up if it lands together with this branch.

**Fix, tried.** Use the same rule in both places:

```go
if validate.UUID(ref) && id.Scan(ref) == nil {
```

With it the decoy resolves to itself, and the tests for slugs, malformed IDs and isolation passed. The missing test creates such a name and reads it back.

---

## 2. Should fix

### S5. Removing `max_age` from the address makes a silent sign-in "recent"

`backend/internal/identity/openid/openid.go:155`, `claimSet.authenticatedAt`, and `backend/internal/identity/attempts.go:200`, `returning.signIn` · Reproduced with the test provider · The decision about N5

**What happens.** Parcel asks for `max_age` in an address that goes through the browser. [The standard](https://openid.net/specs/openid-connect-core-1_0.html#IDToken) requires `auth_time` only when `max_age` was asked for. So the person at the browser can delete `max_age`, and a provider that follows the standard may then leave `auth_time` out. Parcel reads "no `auth_time`" as "checked just now".

The person was last checked at the provider 5 hours ago:

| Second sign-in | Answer | `GET /admin/authentication` | First password |
| --- | --- | --- | --- |
| As Parcel sends it | `sign_in_not_recent` | `403` | `403` |
| Without `max_age` in the address | `signed_in` | `200` | `204`, set |

**Failure scenario.** Someone at an unlocked computer edits one address. They get the instance scope, or set the first password of the account and keep access for good. The threat model (line 151) says that a provider that lets a remembered person through does not give a recent sign-in.

**Which providers.**

| Provider | `auth_time` | Open to this |
| --- | --- | --- |
| Dex 2.46.1 | Also without `max_age` | No. Reproduced |
| Auth0 | [Sent for `max_age` or `prompt=login`](https://auth0.com/docs/authenticate/login/max-age-reauthentication). The same page warns that parameters can be stripped in the browser | Likely. Read |
| Google | [Only when asked for through `claims`](https://developers.google.com/identity/openid-connect/reference). Parcel does not do that, so it never arrives | Already open without any edit. Read |

### Decision on N5: change it, but only for providers that can do better

**Accept** the documented gap for a provider that never sends `auth_time`. The implementer is right that refusing there locks out administrators without a password: they could neither manage the instance nor set a password.

**Do not accept** a missing `auth_time` from a provider that has sent one before. Parcel always asks for it, so a gap there means that the request was changed. Refusing locks nobody out, because the normal way still works. The exception is a provider whose operator switches the claim off later: then an administrator with a password has to help, which the setup guide already recommends to keep.

**Fix, tried.**

- A column in `0012`: `identity_providers.states_auth_time boolean NOT NULL DEFAULT false`.
- After the token is checked: if it has `auth_time`, set the column. If it has none and the column is true, count the sign-in as long ago.
- Set the column outside the transaction that calls `KeepOpen`. Two sign-ins that both hold the row `FOR SHARE` and then both want to change it block each other.

With it the edited address ends in `sign_in_not_recent` and `403`. The last case of `TestARecentSignInAtAProvider` has to change: there, a provider stops sending `auth_time` and still counts as recent.

If the owner prefers to accept S5, the threat model and ADR 0009 must say that the check can be removed at some providers.

**Later, for Google:** ask with `claims={"id_token":{"auth_time":{"essential":true}}}`. Google also needs [a setting for it](https://developers.google.com/identity/siwg/security-bundle), so this needs a real Google account.

---

## 3. Notes

| | Finding | Evidence |
| --- | --- | --- |
| N9 | **No test covers two disconnects at once.** The lock on the account in `connections.go:98`, `Service.Disconnect`, is right, but the tests for sign-on at the same moment pass without it, and no other test disconnects twice at once. Without the lock, 27 of 40 pairs of disconnects removed both ways in, and 21 of 40 pairs of "turn off" and "disconnect" | Reproduced, mutation |
| N10 | **Starting a sign-in while its provider is removed gives `500`.** `attempts.go:114`, `leaveForProvider`: the provider is gone when the attempt is saved. It happened 3 times in the mixed run of 1,667 operations. Answer `404` when the foreign key refuses. Nothing is opened | Reproduced |
| N11 | **Turning a provider off and on again keeps a sign-in in the connect step.** `providers.go:302`, `closeProvider`: registering was `409` while the provider was off and `201` after it was on again. ADR 0009 says that turning off stops sign-ins that are running. After a repair of a compromised provider, a forged identity stays usable for up to 10 minutes. Delete the attempts of the provider in `closeProvider` | Reproduced |
| N12 | **A null character in `sub` ends in JSON on the callback.** `openid.go:131`, `discovery.identify`: `422 invalid_text` instead of the redirect, and the reason is lost. ADR 0009 promises the redirect whatever the provider answers. Only a faulty provider does this | Reproduced |
| N13 | **Invisible characters in addresses are accepted.** `validate.go:53`, `Fields.Email`: `mi` + U+00AD + `ke@example.test` registers next to `mike@example.test` and looks the same. U+200B, U+200D and U+202E work too. It is a different address and opens nothing, like the Cyrillic letters that ADR 0009 allows. Refusing format characters would be stricter without hurting real addresses | Reproduced |

---

## 4. The findings of review 1

| | Original attack, run again | `618e3ae` | `9388d9d` |
| --- | --- | --- | --- |
| **M1** | Turned off while the provider holds the token back, for a known person, a new one and a connection in progress | Known person: session, `GET /admin/authentication` = `200` | No session, no connection |
| | The same with the provider removed | – | No session, no connection |
| | Sign-in, register, connect with a password and connect while signed in, all while it is turned off | Sessions left in 60 of 80 rounds | 0 of 80 |
| | Connect with a password, timed to the password check | – | 0 of 40 half done. 21 entered before, 19 were refused |
| **S1** | Four sign-ins and one disconnect at once | 61 sessions left, 21 deadlocks in 15 rounds | 0 and 0 in 80 rounds |
| **S2** | New secret, sign-in, callback, test, off, connect, disconnect and remove with the ID in capitals, and a new provider with one | `500` in review 1 | All work, no error in the log |
| **S3** | 400 accounts, 200,000 events | 6.6 s | 0.35 s |
| | 2,000 accounts, 400,000 events | Stopped after 40 s | 0.36 s |
| **S4** | An administrator closes both ways in: off, remove and disconnect in 6 pairs | 17 to 21 of 40 locked out in the 5 pairs with a provider that closes | 0 of 240 |
| **N1** | `"true"`, `1`, a list as address | Refused in review 1 | Connected people get in, new ones are refused |
| **N2** | `SUB`, `Sub`, `ſub`, `\u0053ub`, `NONCE`, `AUD`, `AZP` | The victim's account in review 1 | Refused |
| | `EMAIL_VERIFIED: true` after `email_verified: false` | Counted in review 1 | Not verified |
| **N3** | Old cookie after registering | `200` in review 1 | `401`, with a password and with a provider |
| **N4** | Malformed IDs in paths, bodies and filters | `500` in review 1 | `404` or `422`. **But see M2** |
| **N5** | – | – | **See S5** |
| **N6, N7** | Documentation | – | Present and correct |
| **N8** | All 1.1 million characters in an address | Kelvin sign became `k` | No character becomes ASCII, no two meet, and every accepted address is accepted again |

A name that appears twice in a token, such as two `sub`, is read as the last one. [RFC 7519](https://www.rfc-editor.org/rfc/rfc7519#section-4) allows exactly that.

---

## 5. Regressions I looked for

**Locks.** A mixed run for 40 seconds had 14 workers and 1,667 operations: sign-in, connect, disconnect, register, password sign-in, password change, two administrators turning two providers on and off, new client secrets, removing and adding providers, ending expired sessions, and the account lock that lifting a suspension takes.

- 0 deadlocks.
- 0 sessions at a provider that is off, and 0 sessions without their connection.
- 3 errors, all of them N10.

I also read every place that locks. The provider always comes first. One place differs from the text of ADR 0009: `returning.signIn` changes the connection before the new session refers to the account. That is safe, because this reference does not conflict with the account lock of `Disconnect` and `closeProvider`. The moderation code locks accounts, but no provider, connection or session.

**Turning a provider off under load.** Sign-ins share their lock, so a stream of them could keep an administrator waiting. With 24 sign-ins running all the time it took 35 to 195 ms, and 3 to 26 ms when quiet.

**Upgrade.** A real server of `b90b979` ran, got accounts, sessions, a password change and invitations, and was replaced by a real server of `9388d9d`. PostgreSQL 18.7 and 16:

| Check | Result |
| --- | --- |
| New database, 0001 to 0012 | Works |
| Upgrade from `main` | Only 0012 is applied. Accounts, sessions and the audit log keep their size |
| Tables of both | Identical |
| Second start | Applies nothing |
| Old server on the new database | Refuses to start |
| Session from before | Still works, also for administration |

**Addresses that exist already.** Nothing is rewritten, so nothing collides, and nobody is locked out:

| Account made on `main` with | After the upgrade |
| --- | --- |
| Kelvin sign, `é` in two parts, full-width letter, dotted `İ`, soft hyphen | All sign in with what they typed before |
| An open invitation for an address that is now refused | Someone new gets `422` and needs a new invitation. An account that exists can accept it |

**Stricter IDs.** Capitals still work everywhere. No caller breaks except through M2.

---

## 6. What ran

| Check | Result |
| --- | --- |
| `gofmt`, `go vet` on the backend | Pass |
| `golangci-lint` on `identity`, `platform` and `authz` | 0 issues |
| All packages of `backend` and `packages` except `httpapi`, without `-race` | Pass |
| All 233 tests of `httpapi` with `-race`, with PostgreSQL 18, S3, ClamAV and Dex | 232 pass, no data race. `TestS3Clients/https/aws-copy` failed once because the sandbox had no space left (`The storage backend is full`), and passed twice alone |
| My own 21 mutations of the fixes | 19 caught, 2 survived |

**The two that survived.** The account lock in `Disconnect` is N9. The row lock in `useAttempt` is a second safeguard: without it, the unique keys on addresses and connections still allow only one account.

**Not checked:** a real Google or Auth0 account, a real browser, the race suite on PostgreSQL 16, and the pages of the web app. I did not repeat the implementer's 28 mutations.
