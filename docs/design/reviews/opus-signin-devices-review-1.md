# Known devices at sign-in: security review 1

Reviewer: Claude Opus 5.6. Issue #68, branch `security/signin-device-cookies` at `fe7e81f`, changes since `450774c`. Read against ADR 0009 with its addendum "Known devices", the threat model, finding N5 in `opus-end-sessions-review-1.md`, and the [OWASP page on device cookies](https://community.owasp.org/Slow_Down_Online_Guessing_Attacks_with_Device_Cookies). Review only; the code was not changed.

## Verdict: GO

**There is no must-fix.** The cookie cannot be forged, works for one account only, and gives no access. During a flood from 30 addresses, a known browser signed in and a new one was refused, on PG18 and PG16. The full `-race` suite passes on both.

Four things should be fixed. Only S1 comes from the new code:

- **S1, best before the merge:** one address with several accounts can now keep all password checks busy, so other people wait. A small fix is tested below.
- **S2, older, soon:** anyone can fill the memory of the server with very long email addresses.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | One address with 12 accounts made an uninvolved owner wait 16 to 19 seconds | Test on both versions. 3.5 to 3.8 seconds with the fix |
| S2 | Should fix, older than this branch | The limiter keeps email addresses of up to 2 MB in memory | Test on both versions and on `main`. Stops with the fix |
| S3 | Should fix | With two-step sign-in, a known device still shares the limit of its address | Test on both versions. Stops with the fix |
| S4 | Should fix, older than this branch | A stolen session can guess the password without a limit for the account | Test on both versions and on `main`. Stops with the fix |
| N1 | Nit | A browser that signed in before the update is not known yet | Test on both versions |
| N2 | Nit | Three rules are not checked by the tests | 16 changes to the code |
| N3 | Nit | Several cookies of one account can use up the shared limit | Test on both versions |
| N4 | Nit, older than this branch | Three pages say that the web app cannot end other sessions | Read |

Paths are relative to `backend/internal/` unless they begin with `docs/` or `web/`.

## The three choices

| Choice | Judgement |
| --- | --- |
| Ending sessions keeps device cookies | **Right.** A thief who keeps the cookie gets 10 tries, and then 10 an hour. Without any cookie, everyone already has 10 a minute. Ending the cookies would give a thief with a session the lockout back. A new password ends them, and a stolen session normally needs the current password to set one |
| 30 a minute for all known devices of an account | **Right, and needed**, because every sign-in gives a new cookie with new tries. The order is right too: a cookie without tries left does not count here. See N3 for what remains |
| Known devices skip the limit of the address | **Right for one account, too much for many.** Nothing limits how many accounts use it from one address, see S1. It also stops at the second step, see S3 |

## Should fix

### S1. One address can keep all password checks busy

`httpapi/devices.go:44-59`

Before, one address could cause 10 password checks a minute. Now each account adds 30 a minute, because a known device skips the limit of the address. Only a few checks run at the same time (`identity/password/password.go:34`), and all others wait in one queue. That includes the owner who has a known device.

**Reproduced** with 12 accounts from one address, on 4 processors:

| | `main` | Branch | With the fix |
| --- | --- | --- | --- |
| Password checks out of 324 tries at once | Not measured | 324 | 70 |
| An uninvolved owner with a known device then waits, PG18 | Not measured | 16.4 s | 3.5 s |
| The same, PG16 | Not measured | 19.0 s | 3.8 s |
| Password checks out of 384 tries, one after the other for each account | 10 | 384 | 73 |

The server managed about 18 checks a second. By calculation, 36 accounts keep it busy without a pause.

This needs accounts. Registration is `invite_only` by default, so there the attacker is a member. Someone with many addresses could already do the same without an account.

**Fix.** Give known devices their own, higher limit for each address. Above it they count like any other browser, so nobody is refused for that alone:

```diff
--- a/backend/internal/httpapi/devices.go
+++ b/backend/internal/httpapi/devices.go
@@ fromKnownDevice
 	if _, ok := s.devices.Allow(device.ID, now); !ok {
 		return false, nil
 	}
+	if _, ok := s.deviceAddresses.Allow(ratelimit.ClientKey(reqctx.From(r.Context()).ClientIP), now); !ok {
+		return false, nil
+	}
 	_, ok := s.allDevices.Allow(email, now)
--- a/backend/internal/httpapi/server.go
+++ b/backend/internal/httpapi/server.go
@@ New
+		deviceAddresses: ratelimit.New(60.0/60, 60),
```

`Server` needs the field `deviceAddresses` too. The number 60 is a proposal.

A neighbour then needs several accounts of their own to use it up. `docs/adr/0009-sign-on.md:233` needs the new number.

### S2. Long email addresses stay in memory

`httpapi/devices.go:38`. **Older than this branch.**

The limiter for accounts uses the email address as its key, before anything checks the length. A JSON body can have 2 MiB. Each key stays for at least 10 minutes.

**Reproduced:** 100 sign-ins with addresses of 2 MB, sent from 10 client addresses, all within their limits. The heap grew from 5 to 199 MiB and stayed there after the garbage collector ran. PG18, PG16 and `main` gave the same numbers.

By calculation, one client address can hold about 200 MiB, and 40 can hold 8 GiB. No account is needed. The limiter forgets everything at 100,000 keys, which is far too late here.

**Fix:** one line. The heap then stays at 8 MiB:

```diff
-	if wait, ok := s.credentials.Allow("account:"+email, time.Now()); !ok {
+	if wait, ok := s.credentials.Allow("account:"+string(token.Hash(email)), time.Now()); !ok {
```

The keys of the new limiters are safe: they are used only after the signature of the cookie was checked.

### S3. The second step still counts the address

`httpapi/routes.go:255-257`, `docs/adr/0009-sign-on.md:233`

The ADR says that nobody in the same network can use up the limit of a known device. That is true for the password only. The code and the passkey of the second step still count against the address.

**Reproduced:** a neighbour at the same address uses up its 10 tries. The known device sends the right password and goes on to the second step. The right code then gets `429`.

The attacker must share the address. If `PARCEL_TRUSTED_PROXIES` is missing, everyone does. The branch did not cause this, but accounts with two-step sign-in do not get what the ADR promises.

**Fix:** limit these three routes by the hash of the sign-in attempt cookie instead of the address. Such an attempt needs the right password first, and wrong codes have their own limit for each account. Use a separate limiter: anyone can invent these cookies, and they must not push out the keys of the other limits. With this, the code was accepted. If the code should stay as it is, correct the sentence in the ADR.

### S4. A stolen session can guess the password

`httpapi/accounts.go:241`, `httpapi/routes.go:262`. **Older than this branch.**

`POST /me/password` checks the current password and is limited for each address only. The ADR rejects exactly this for the sign-in: "Someone with many addresses could guess the password of one account without a limit."

**Reproduced:** one session sent 60 wrong current passwords from 6 addresses, and all 60 were checked. A right guess lets the thief set a new password, which ends every other session and every device cookie of the owner.

**Fix:** a limit for each session, before `ChangePassword`. Then 10 were checked and 50 refused. The session of the owner has its own limit, so a thief cannot use it up:

```diff
+	if wait, ok := s.credentials.Allow("session:"+rq.Principal.SessionID, time.Now()); !ok {
+		return tooManyRequests(rq.W, wait)
+	}
 	user, err := s.Accounts.ChangePassword(rq.Context(), rq.Principal, in.CurrentPassword, in.NewPassword)
```

## Nits

### N1. Browsers from before the update

`docs/self-hosting/single-node.md:485`, `docs/security/threat-model.md:230`

Both say that a browser is known if it signed in during the last year. After the update no browser is known until its next sign-in, because a request with an open session sets no device cookie. The table in the guide also leaves out that another account in the same browser takes its place.

**Fix:** add both to the guide, and the first to the threat model.

### N2. Three rules are not checked

I made 16 changes to the code, one at a time or in groups that do not affect each other. The tests noticed 13. For the other three, all tests of `httpapi` ran, except `TestS3Clients`:

| Change | Fix |
| --- | --- |
| A cookie gets 10 new tries a minute instead of 10 an hour | A test that a used-up cookie has no new tries after a few minutes, with a set time |
| The connect step counts the address again for a known device | The test for the neighbour, also at the connect step |
| Sign-in without a cookie does not count the address | One address that tries 11 different accounts. The limit moved from the route into the handler, so it can now get lost without a sign |

The code is right in all three places.

### N3. Several cookies can use up the shared limit

`docs/adr/0009-sign-on.md:231`

The ADR says that one copied cookie cannot use up the limit for all known devices. That is right. With five valid cookies of one account, 34 wrong passwords were checked, and a known device of the owner then got `429` during a flood.

Someone who added a passkey or a provider to the account can make such cookies again and again. A new password does not stop that. They have full access anyway, so the risk is small.

**Fix:** name it in the gaps of the threat model, next to the passkey that a thief added.

### N4. The web app can end other sessions

`docs/security/threat-model.md:230`, `docs/readiness.md:49`, `docs/self-hosting/single-node.md:178`. **Older than this branch.**

These pages say that the web app has neither the choice at sign-in nor the button for administrators. Commit `a0e4a16` added both. I only read the code for this.

## The open points of the implementer

| Point | Judgement |
| --- | --- |
| A new browser is refused during a flood | Accepted, and part of the pattern. The page of OWASP names it too. A recovery link makes the browser known, as OWASP suggests |
| A browser remembers only the last account | Accepted. Confirmed in Chromium: after a sign-in to another account, the owner got `429` there during a flood |
| Limits are in memory for each process | Accepted, and documented in ADR 0001 and the threat model. A restart gives a copied cookie 10 new tries |
| Nothing was tried in a real browser | Done in this review, see below |

## What I checked

Everything ran on PG18.7 and PG16.16, unless it says otherwise.

### 1. Forgery and replay

- **Signature:** HMAC-SHA256 over a fixed purpose, the ID, the time of the password, the end and the email address. The key comes from `PARCEL_SECRET_KEY`. By reading, no other token of Parcel can be passed off as a device cookie: each begins with another purpose.
- **Changed text of the same signature** gives no new tries, because the tries belong to the signed ID.
- **Another account:** a cookie of account A is not accepted for account B, so own accounts give no tries for others. The tests of the branch check this.
- **Replay:** an older cookie works until its year ends or the password changes. It keeps its own few tries.

### 2. Where the cookie goes

- With HTTPS: `__Host-parcel_device`, `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, no `Domain`, 365 days. With plain HTTP the prefix and `Secure` are missing, as for the session. The answer has `Cache-Control: no-store`.
- It does not name the account, and the log of the real server never had it.
- **Other sites cannot spend the tries:** 30 requests marked as from another site got `403`, and the cookie still had its tries.

### 3. Finding out who has an account

- The answers are the same for real and unknown addresses. The median times were 103 and 105 ms on PG18, and 103 and 101 ms on PG16. With a cookie of another account, they were within 1 ms of each other.
- The extra database query runs only after the signature for that address was right.

### 4. Limiter and proxies

- The new limits have their own tables. By reading, a flood that fills the table for addresses and accounts does not give a copied cookie new tries.
- The client address comes from `PARCEL_TRUSTED_PROXIES` as before. The real server ran behind a proxy with HTTPS.

### 5. Real server and Chromium 154

The web app, behind a proxy with HTTPS, with 30 addresses that sent wrong passwords:

| Browser | Answer |
| --- | --- |
| Signed in before, then signed out | `200` |
| New | `429`, and the page says when to try again |
| Known, after 12 requests from a page of another site | `200`. The requests carried no cookie |
| Known, after another account signed in there | `429` |

Scripts on the page could not see the cookie, and it stayed after the sign-out. No server errors. Firefox and Safari were not tried.

### 6. Suites

| Suite | PG18 | PG16 |
| --- | --- | --- |
| `httpapi` with `-race` | 495 passed, 1 skipped | 495 passed, 1 skipped |
| The 29 other packages with tests, with `-race` | Passed | Passed |
| Race reports | 0 | 0 |
| 28 tests for sign-in and limits, with the fixes of S1 to S4 together | Passed | Passed |

- The skipped test, `TestAFinishedFileHidesNoParts`, needs a storage setting that the test setup does not have.
- `TestSumsOfDeletedFilesHoldUnderLoad` failed once with `408` while three suites ran at the same time. It passed alone and in both full runs. It has nothing to do with this branch.
- The full suite did not run with the fixes.
- **Not checked:** several servers on one database.

## Fixes

Added on 2026-12-30 by the implementer. Nobody has reviewed these changes.

| # | Result | What changed |
| --- | --- | --- |
| S1 | Fixed | As proposed: all known devices at one client address share 60 tries a minute. Above that, a known device counts like any other browser. `TestKnownDevicesOfOneAddressAreLimitedTogether` |
| S2 | Fixed, in another place | The limiter itself keeps a SHA-256 of each key. So no caller can store a long key, now or later. `TestLongKeysDoNotStayInMemory` |
| S3 | Fixed in the code | The two passkey routes and the code route of the second step allow 10 tries a minute for each running sign-in, not for the address. Requests without the cookie of a sign-in still count for the address. The ADR now also says what a neighbour can still do: use up the limit of S1 with two or more accounts. `TestAKnownDeviceDoesNotShareTheLimitOfItsAddress`, `TestTheSecondStepIsLimitedForEachSignIn` |
| S4 | Fixed | As proposed: `POST /me/password` allows 10 tries a minute for each session, next to the limit of the address. `TestAStolenSessionCannotGuessThePassword` |
| N1 | Documented | In the guide, the ADR and the threat model. The guide also says that a browser knows only the last account |
| N2 | Fixed | A used-up cookie is tried again at set times. The test for the neighbour also covers the connect step. `TestOneAddressCannotTryManyAccounts` signs in without a cookie |
| N3 | Documented | In the gaps of the threat model. A fix would have to tell the cookies of the owner from those of a thief with full access |
| N4 | Fixed | The three pages and the date line of the ADR. Read in the web app: the choice at sign-in, **Sign out everywhere** under **People**, and the notice |

The full suite ran with these changes and `-race`, on both versions at the same time:

| | PG18.7 | PG16.16 |
| --- | --- | --- |
| `httpapi` | 499 passed, 1 skipped | 499 passed, 1 skipped |
| The 29 other packages with tests | Passed | Passed |
| Race reports | 0 | 0 |

- The skipped test is `TestAFinishedFileHidesNoParts`, as before. `golangci-lint` reports nothing.
- Each of 11 rules of these changes was removed, on PG18. A test failed each time, also for the three changes of N2.
- Not repeated: the waiting times of S1, and the attempts in Chromium.
