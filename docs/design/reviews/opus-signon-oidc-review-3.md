# OIDC sign-on security review 3

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6, independent of the implementation
- Reviewed: `9388d9d..afecbd5` on `feat/sign-on`, for issue #23
- Compared with: [review 1](opus-signon-oidc-review-1.md), [review 2](opus-signon-oidc-review-2.md), [ADR 0009](../../adr/0009-sign-on.md), the [threat model](../../security/threat-model.md), `packages/contracts/openapi.yaml`

**Verdict: go at `afecbd5`. No must-fix, 1 should-fix, 4 notes.**

- M2 and S5 of review 2 are closed. The original attacks and new variants of them no longer work.
- N9 to N13 are closed.
- S6 is new to the reviews, but not to the code: `9388d9d` has it too. It does not block. It is cheapest to fix before the merge, because the fix needs a column in `0012`, and a migration cannot change once it was applied.
- Asking for `auth_time` on every sign-in is right. Asking only sometimes would be unsafe, see [section 3](#3-asking-for-auth_time-on-every-sign-in).

**How to read the evidence**

- **Reproduced**: a throwaway Go test or script ran against the real server on `parcel-build`, from scratch copies.
- **Control**: the same probe on `9388d9d`, to show that it finds the old defect.
- **Read**: follows from the source or from documentation and was not run.
- Line numbers belong to `afecbd5`.

---

## 1. Should fix

### S6. Creating an account with a silent sign-in counts as recent

`backend/internal/identity/attempts.go:261`, `returning.offer`, and `attempts.go:415`, `Service.useAttempt` · Reproduced · Also at `9388d9d`

**What happens.** The provider says when it last checked the person. Parcel uses that time when it signs in a connected person. When the person has to create an account first, `offer` does not save the time, and `useAttempt` starts the session without it. So the session counts as checked just now.

**Failure scenario, run with the test provider.** Mira has no Parcel account. The provider last checked who Mira is 5 hours ago, and says so.

| Step | Answer |
| --- | --- |
| Someone at Mira's unlocked computer signs in and creates the account | `201` |
| They set the first password of the account | `204` |
| Mira signs in through the provider later | `signed_in`, into this account |
| The other person signs in with the password from another computer | `200` |

They keep access to everything Mira puts there. The threat model (line 152) says that a provider that lets a remembered person through does not give a recent sign-in.

**Limits.**

- Only people without a Parcel account. An account that exists is safe, also when it is connected with its password.
- Registration must be open. With `invite_only`, the default, an open invitation for this address is needed too.
- For a provider that never sends `auth_time`, this is the gap that ADR 0009 accepts already.

**Fix, tried.**

- Add `authenticated_at timestamptz` to `sign_in_attempts` in `0012`.
- Save the time in `offer`, read it in `readAttempt`, and hand it on in `useAttempt`.
- Clear it in `ConnectWithPassword`, because the password was typed just then.

With it the first password is refused with `403 recent_sign_in_required`. The sign-on tests I ran against it passed, except `TestSignInWithDex`: it counts sessions with a time and now finds 2 instead of 1, which is correct. Someone who registers with an old session at the provider then has to sign in there again before setting a password.

If the owner prefers to accept S6, the threat model must say it.

---

## 2. Notes

| | Finding | Evidence |
| --- | --- | --- |
| N14 | **`states_auth_time` can be switched on by anyone, and nobody can see it or switch it off.** `providers.go:166`, `Store.CheckedAt`, runs before Parcel looks for an account. One sign-in with the time, by a stranger without an account or a verified address, was enough: a connected administrator without a password went from `200` to `403`. New client credentials and turning the provider off and on do not reset it. Removing the provider does, but deletes all connections. This matters only where a provider sends the time sometimes, for example when an operator tries Google's setting and turns it off again. Show it on the page of the provider or log it the first time, and put the way back into the setup guide | Reproduced |
| N15 | **`404` says the wrong thing when the session ends while connecting starts.** `attempts.go:117`, `Service.leaveForProvider`: `ForeignKeyViolation` is also true for `session_id`. Someone who is signed out at that moment reads "This sign-in provider does not exist". It was `500` before. Check which key failed and answer `401` | Reproduced |
| N16 | **Some blank characters are still accepted, and one refusal gives a wrong reason.** `validate.go:68`, `invisible`: U+2800 (Braille blank) looks like a gap and passes, as do U+1D159, U+16FE4, U+13441 and U+13442. ADR 0009 says that characters nobody can see are refused. They make a different address and open nothing. Also, a verified address that Parcel refuses ends in `email_unverified`, "the provider did not report a verified email address", and the server log says nothing. Log it | Reproduced |
| N17 | **No test covers the order of the two checks in `attempts.go:184`, `returning.keepOpen`.** It must lock the provider first and then look for the attempt. The code is right. With the order reversed, all tests for turning off still pass | Reproduced, mutation |

---

## 3. Asking for `auth_time` on every sign-in

**The implementer is right.** I changed a scratch copy to ask through `claims` only when a recent sign-in is needed, and used a provider that sends the time only for `claims`, like Google:

| Sign-in | Result when asking only sometimes |
| --- | --- |
| The first one, checked 5 hours ago | Administration `200`, first password `204`. S5 is open again |
| A later one, checked a minute ago | `403`. An honest person is refused |

Both follow from the rules:

- Every sign-in opens a session that may count as recent, also the first one. Parcel does not know yet what the person will do with it.
- "A provider that has sent it once must always send it" is only fair if Parcel always asks.

**It should not break providers.** This is from documentation, except Dex:

- [The standard](https://openid.net/specs/openid-connect-core-1_0.html#ClaimsParameter) says that support for `claims` is optional, and that a missing claim must not cause an error, also an essential one.
- Google documents [exactly this value](https://developers.google.com/identity/siwg/security-bundle). Without the setting, the claim is missing.
- Dex 2.46.1 accepts it. Reproduced with `TestSignInWithDex`.

**The ADR does not say this.** It gives only one reason, that Google needs `claims`. One sentence with the two points above would keep someone from "optimizing" it later.

---

## 4. The findings of review 2

### M2, closed

A developer creates projects, buckets and organizations whose names are made from the IDs of real ones. The owner then uses those names:

| Shape of the name | `9388d9d` | `afecbd5` |
| --- | --- | --- |
| Hyphens replaced by `x` | The real bucket is public, the file in it is deleted | Only the decoy changes |
| Hyphens replaced by `0`, only the first or last hyphen replaced, 32 digits without hyphens, a hyphen moved | Not measured one by one. The probe stops at the first open shape | Only the decoy changes |

- Every name opens what has this name, also for organizations.
- IDs in capitals still work.
- `authz.reference` and `validate.Slug` now use the same function, so the two cannot disagree. I searched the backend for other places that read IDs. The only one left is the cursor, see below.

### S5, closed

The person was last checked 5 hours ago. I edited the address in 9 ways: without `max_age`, without `claims`, without both, an empty `max_age`, a year as `max_age`, broken `claims`, `claims` for something else, with `prompt=none`, and unchanged. Each with 4 kinds of provider, once in a new browser and once signed in:

| Provider sends the time | `9388d9d` | `afecbd5` |
| --- | --- | --- |
| By the standard, for `max_age` or `claims` | Open with 6 of 9 | Closed with all 9 |
| For `max_age` only | Open with 6 of 9 | Closed with all 9 |
| For `claims` only | Open with 9 of 9, also unchanged | Closed with all 9 |
| Always | Closed | Closed |

- "Closed" means `403` for administration and for the first password. The second sign-in ended in `sign_in_not_recent` every time.
- An honest sign-in a minute ago still gives `200` with all 4.
- **No gap at the start.** Connecting an account goes through `CheckedAt` too. So when a provider answers the request, Parcel knows it before the first account is connected.
- **At the same moment:** 150 sign-ins, always 10 at once with the column reset and an administrator changing the provider. No error, no deadlock, none counted as recent.

### Notes

| | Check | Result |
| --- | --- | --- |
| **N9** | 40 pairs of disconnects at once | Never both. Without the lock, `TestDisconnectingBothProvidersAtOnce` fails |
| **N10** | Starting while the provider is removed | `404`. For the session see N15 |
| **N11** | Registering while the provider is turned off and on, 25 rounds | Never possible afterwards, no session left |
| **N12** | All 65 control characters in `sub`, `email` and `name`, 10 odd subjects, 9 odd values of `auth_time` | Always the redirect, no error in the log |
| **N13** | See section 5 | Closed, except N16 |

One thing next to N12: a subject with half a Unicode character is read as U+FFFD, so two such subjects became the same person. That needs a provider that breaks the standard, which allows only ASCII. Refusing U+FFFD would close it.

---

## 5. Regressions I looked for

### The strict address rules lock nobody out

I tried 16 kinds of addresses, for accounts that exist already and for new ones. The 13 refused kinds: soft hyphen, zero-width space, joiner and non-joiner, text direction, variation selector, two fillers, C1, private use, unassigned, grapheme joiner and tag.

| Situation with a refused address | Result |
| --- | --- |
| Account exists, signs in with its password | Works, also with capitals and spaces around it |
| Account is connected, the provider starts to report such an address | Works. Parcel keeps the old address |
| Account exists and accepts an invitation from before the upgrade | Works |
| Someone new, with a password or a provider | Refused |
| Account exists and connects a provider that reports the address | Refused. The account keeps its password |
| Inviting an account that exists | Refused with `422` |

The last two are new limits for accounts that exist. I think they are acceptable, because such addresses are very rare.

**Who could notice:** U+200C and U+200D are real letters of spelling in Persian and in Indian scripts, and [allowed in domain names](https://www.rfc-editor.org/rfc/rfc5892#appendix-A.1) in some places. For the domain, the `xn--` form works. For the part before the `@` nothing does. Indian vowel signs and accents work. ADR 0009 should name this choice.

I also tried all 1.1 million characters. Every accepted address is accepted again after saving.

### The lenient parser in `TimeCursor.Position` is harmless

`backend/internal/platform/paging/paging.go:66` · Reproduced

It still accepts other characters in place of the hyphens. But the ID is only a position in a list. It never decides what someone may see:

- With `x`, a quote, a null character or nothing for the hyphens, and in capitals, the page is the same as with the real ID.
- With the ID of another organization, only the caller's own projects come back. Every list checks on its own what the caller may see.
- Wrong lengths, other types and missing IDs give `422`. The years 0 and 9999 give `200`. Nothing gives `500`.

It can stay. Using `validate.UUID` there would only make the rule the same everywhere.

### Locks

- A mixed run for 35 seconds with 12 workers and 6,682 operations: sign-in with and without a time, connect, disconnect, password change, two providers turned off and on, both cleanups. No error, no deadlock, no session without its connection. After both providers were off, no session and no attempt was left.
- `closeProvider` now also deletes attempts, and the cleanup of expired sessions deletes them too, in another order. With 400 sessions that expire while they are connecting, turning off failed with a deadlock in 14 of 15 rounds. That does not happen in practice: connecting needs a sign-in from the last hour, and sessions last 14 days by default. With 3,000 expired attempts and no such sessions it failed in 0 of 15.

### Database

Real servers of `1924d31` and `afecbd5` on PostgreSQL 18.7:

| Check | Result |
| --- | --- |
| New database, 0001 to 0012 | Works |
| Upgrade from `main` | Only 0012 is applied. Accounts, sessions, audit log, organizations and invitations are unchanged |
| Tables of both | Identical |
| Second start | Applies nothing |
| Old server on the new database | Refuses to start |
| Session from before | Still works, also for administration |

`0012` changed since review 2. A development database that already has the old `0012` refuses to start and must be made again.

---

## 6. What ran

| Check | Result |
| --- | --- |
| `gofmt`, `go vet` on the changed packages | Pass |
| `golangci-lint` on `identity`, `platform` and `authz` | 0 issues |
| All packages of `backend` and `packages` except `httpapi`, with `-race` | Pass |
| All 238 tests of `httpapi` with `-race`, with PostgreSQL 18.7, S3, ClamAV and Dex | 237 pass, no data race. `TestS3Clients/http/aws-copy` failed with `StorageFull`, because the disk of the sandbox was almost full. Run alone with free space, it passed twice, with HTTP and HTTPS |
| My own 14 mutations of the fixes | 13 caught, 1 survived (N17) |

**Not checked:** a real Google or Auth0 account, a real browser, PostgreSQL 16, and the pages of the web app. I did not repeat the implementer's 39 mutations.
