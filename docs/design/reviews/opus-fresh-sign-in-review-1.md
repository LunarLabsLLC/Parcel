# A fresh sign-in for administrators: security review 1

Reviewer: Claude Opus 5.6. Issue #76, branch `security/fresh-sign-in-admin` at `c8bcd78`, changes since `2a5bba5`. Read against S1 of the [review of instance invitations](opus-instance-invitations-review-1.md), ADR 0004, ADR 0009, the threat model and DESIGN.md. Review only; the code was not changed.

## Verdict: GO

**There is no must-fix.** With only the copied cookie of an administrator, I found no way to the administrator right once the sign-in is older than five minutes. Nothing I tried made the sign-in younger without real credentials.

**`067cb90`, which goes beyond the issue, is right and needed.** Without it, a passkey, a provider or a first password on the stolen account gives the thief a fresh sign-in. It does not go far enough: S1 and S2 are the rest of the same idea.

Three things should be fixed, best before the merge. Each is one call or one condition for each place, and I tested all of them:

- **S1:** a thief can add their own sign-in provider to the instance with the hour. If the owner connects it, the thief is an administrator for good.
- **S2:** two-step sign-in can still be changed with the hour. That locks out the only administrator, or removes the second step for someone who knows the password.
- **S3:** people who are not administrators are affected after all: some of their sign-ins at a provider are refused now.

| # | Rank | Finding | Evidence |
| --- | --- | --- | --- |
| S1 | Should fix | A sign-in provider of the thief opens the account of the owner | Test on PG18 and PG16. Fix tested on both |
| S2 | Should fix | Two-step sign-in can be changed and reset with the hour | Test on both versions. Fix tested on both |
| S3 | Should fix | A repeated sign-in at a provider is refused for everyone, and an invitation in it is lost | Test on both versions, compared with the old rule. Fix tested on PG18 |
| N1 | Nit | A recovery link is still created after the session ended | Test on both versions. Fix tested on PG18 |
| N2 | Nit | Five minutes depend on two clocks | Test on both versions |
| N3 | Nit | Three places in the documents | Read |
| D | For the next version of the brief | 13 places in DESIGN.md | Read, [listed below](#corrections-for-designmd) |

Paths are relative to `backend/internal/` unless they begin with `docs/`, `web/` or `packages/`.

## Should fix

### S1. The sign-in provider of a thief

`httpapi/routes.go:430`, `:433`, `:434`

Connecting a provider to the own account needs five minutes. Adding a provider to the instance needs the hour. Whoever controls a provider can sign in to every account that is connected to it.

**Reproduced** with an owner who has a password and no second step. The sign-in of the stolen session was 10 minutes old:

1. The thief gets `403` for making an administrator, as intended.
2. The thief deletes the provider "Google", adds their own with the same name and turns it on: `204`, `201`, `200`.
3. The owner presses "Google". The thief's provider sends them back at once with the right email address. Parcel asks on its own page: connect this to your account with your password. The owner does.
4. The owner also ended all other sessions and set a new password.
5. The thief signs in with their provider. They are the owner, the sign-in is fresh, and making an administrator answers `200`.

- **Step 3 looks normal.** Deleting the real provider ended everybody's connection, so everybody is asked to connect again, and the page is the real one.
- **It works on every account** that connects, not only on that of the owner.
- **Deleting a provider also removes administrators.** A second administrator who signs in only there was signed out and had no way in left. ADR 0009:161 wants to prevent exactly that: a thief who first removes everyone who can stop them.
- With two-step sign-in on, the thief gets as far as the second step. See S2.

**Why it is not a must-fix:** the owner has to take part, and the log has `identity_provider.delete`, `identity_provider.create` and `account.provider_connect`. It is older than this branch.

**Fix**, tested: all three requests then answer `403` with `sign_in_max_age_minutes: 5`. Reading the settings keeps the hour.

```diff
-	s.handle("POST "+identityProviders, instanceAdmin, s.createIdentityProvider)
+	s.handle("POST "+identityProviders, instanceAdmin.withFreshSignIn(), s.createIdentityProvider)
-	s.handle("PATCH "+identityProviders+"/{provider_id}", instanceAdmin, s.updateIdentityProvider)
+	s.handle("PATCH "+identityProviders+"/{provider_id}", instanceAdmin.withFreshSignIn(), s.updateIdentityProvider)
-	s.handle("DELETE "+identityProviders+"/{provider_id}", instanceAdmin, s.deleteIdentityProvider)
+	s.handle("DELETE "+identityProviders+"/{provider_id}", instanceAdmin.withFreshSignIn(), s.deleteIdentityProvider)
```

The contract needs `x-parcel-fresh-sign-in: true` in the same three places. The dialog of the web app takes the minutes from the answer, so it should need no change. I read that and did not run it on this page.

### S2. Two-step sign-in with the hour

`httpapi/routes.go:285`, `:289` to `:296`, `:439`

`TestAStolenSessionOfAnAdministratorAddsNoWayIn` checks that an administrator can still begin to add an authenticator app after 10 minutes. An app opens nothing alone, but it can close the account. **Three results, each reproduced** with a sign-in that was 10 minutes old:

| Who | What they do | Result |
| --- | --- | --- |
| Has the cookie | Adds their own app, makes new recovery codes, removes the passkey of the owner, ends the other sessions | The owner has the right password and is asked for a code that only the thief has. If there is no second administrator, only the database helps |
| Has the cookie and the password | Removes the app of the owner, then signs in with the password | A fresh sign-in without the second step: making an administrator answers `200` |
| Has the cookie of one administrator and the password of another | Resets the two-step sign-in of the other one | The same, `200` |

The second step exists for the case that somebody knows the password. For an administrator, an old cookie should not take it away.

**Why it is not a must-fix:** the cookie alone gives no right. The first result locks out and does not take over. The threat model names a part of it as a gap: "It can also replace the authenticator app". It is older than this branch.

**Fix**, tested: `.toAddWayIn()` for the three requests that begin to add an app, remove it and make new codes, and for removing a passkey and disconnecting a provider. `.withFreshSignIn()` for `DELETE /admin/accounts/{account_id}/two-step`, with its mark in the contract. Confirming an app can keep the hour, as finishing a passkey does. Each of the six requests then answers `403` after 10 minutes. For people who are not administrators, the five on their own account keep the hour.

- `toAddWayIn` is then the wrong name, because it also covers removing.
- `fresh_sign_in_test.go:84` expects `200` and has to change. With all fixes of this review, it was the only test of `httpapi` on PG18 that failed because of them. The tests that need S3, ClamAV or Dex did not run then.

### S3. People who are not administrators

`identity/attempts.go:240`

A sign-in at a provider is refused when the provider checked the person more than five minutes ago and that is not newer than their session. This holds for everyone, although only an administrator ever needs five minutes. ADR 0009:158 says: "For everyone else the hour counts."

**Reproduced** with a person who is no administrator, whose provider had checked them 10 minutes before:

| What they do while signed in | Old rule | Branch |
| --- | --- | --- |
| Sign in with the provider again | `signed_in` | `sign_in_not_recent` |
| The same with an invitation to an organization | Joined | Refused, **not a member** |
| The same with `end_other_sessions` | 1 session left | Refused, **2 sessions left** |

In the web app this takes two tabs: one has the sign-in page open while the other one signs in. The page then tells the person to sign out at their provider, which they do not need. An open invitation page accepts without a new sign-in, so it is not affected for the same address.

**Fix**, tested: all three are as before, and `TestAProviderThatDoesNotAskAgain` and three older tests of a recent sign-in pass.

```diff
-		gainsNothing := !checked.SignedInWithin(authz.FreshSignIn) && !stated.After(current.SignedInAt)
+		gainsNothing := current.InstanceAdmin && !checked.SignedInWithin(authz.FreshSignIn) && !stated.After(current.SignedInAt)
```

ADR 0009:86 and `sign_in_not_recent` in the contract then need the words "for an administrator".

## Nits

**N1. A recovery link after the session ended.** `identity/recovery.go:48`. The age of the sign-in is checked before the body is read. With an `Idempotency-Key` the server waits for the body, up to 30 seconds (`app/app.go:318`). I began a request and held its body back. The owner ended every other session and set a new password, and the cookie answered `401`. Then I sent the rest: `201`, and the link opened the account of the second administrator. `SetInstanceAdmin` looks at the session again, this does not. The thief needs the cookie within the first five minutes and could create the link directly, so they only gain that the reaction comes too late. Older than this branch. **Fix:** pass the principal, lock both accounts in the order of their IDs, and call `StillSignedIn`, as `SetInstanceAdmin` does. The answer was then `401`, without a link. Locking both accounts first matters: the new link refers to the account of its creator, which ending sessions locks before the session. The threat model at line 202 says that this needs "a request at exactly that moment" and was not reproduced. Both change.

**N2. Two clocks.** `authz/authz.go:86`. For a password or passkey, the time of the sign-in comes from the clock of the database, and the server compares it with its own. A database that is 8 minutes ahead gives 13 minutes. With one that is 6 minutes behind, every such sign-in is too old at once, and the dialog asks again and again without a reason. I simulated both by moving the time of the sign-in. With the hour, nobody would have noticed. This matters only when the database runs on another machine without a correct clock. **Fix:** one sentence in the guide, or let the database calculate the age.

**N3. The documents.**

- `docs/security/threat-model.md:214`, `:215` and the gaps in line 248 say that the danger ends after five minutes. Until S1 and S2 are fixed, that is too much. With the fixes, the table in ADR 0009 and the list in the guide need the new rows.
- `docs/self-hosting/single-node.md:155`, "If somebody else had the session of an administrator": no step looks at the sign-in providers. Add `GET /api/v1/admin/audit-events?action_prefix=identity_provider.`, also after S1, because the thief can have had the first five minutes. A provider that nobody can explain has to be deleted, which also ends its connections.
- Step 1 there should also name the passkeys and the connected providers of the owner. The section "A stolen session" says it, and this one only links to it.

Everything else in the documents that I compared with the code is right: the limits, that they are checked before the `Idempotency-Key`, that adding a passkey is checked when it begins, and what is refused at a provider.

## Corrections for DESIGN.md

The implementer named sections 15.23 and 15.42. There are 13 places. **Section 15.42, item 1 at line 7221 is right and stays:** it is about invitations, and those keep the hour. Entries of old versions and answered questions stay as they are.

| Line | Section | Now | Should be |
| --- | --- | --- | --- |
| 319 | Routes | "Every page needs a sign-in from the last hour" | Add: "and a few changes one from the last five minutes" |
| 1128 | States | "because the sign-in is older than one hour" | "because the sign-in is older than the request allows: one hour, or five minutes for a few changes" |
| 1310 | 15.1 | The callout ends "Or enter your Parcel password." | With a password and a usable passkey: "Or use your Parcel password or a passkey." With a passkey alone: "Or use a passkey." With a password alone: as now. "Sign in with a passkey" stands between the password field and the provider buttons |
| 2009 | 15.18 | "when the sign-in is older than one hour, for reading as well as for decisions" and "The hour is fixed by the server" | Add: "Making or removing an administrator and creating a recovery link need one from the last five minutes. `sign_in_max_age_minutes` says which limit counts." Then "Both limits are fixed by the server" |
| 3181 | 15.23 | "Every route under `/admin/` needs a sign-in from the last hour" | Add the same two changes, and that the answer has `sign_in_max_age_minutes`, 60 or 5 |
| 3196 | 15.23, When | "or in the middle of work when the hour ends" | Add: "or when a change needs five minutes" |
| 3200 | 15.23, Title | One sentence, with the hour | For five minutes: "This change needs a sign-in from the last 5 minutes. Sign in again, then retry the change." |
| 3208 | 15.23, Buttons | "Exit admin", and `Esc` and the scrim do nothing | For five minutes the button is "Cancel". It, `Esc` and the close button return to the page and to the open decision, because the page can still be used |
| 3226 | 15.23, Not here | "The hour is fixed by the server." | "Both limits are fixed by the server." |
| 4323 | 15.31 | "This change needs a sign-in from the last hour.", twice | Add: "For an administrator of the instance, adding a passkey, connecting a provider and setting a password without the current one say 'from the last 5 minutes'." The same for the sentence that stands alone |
| 6217 | 15.39 | The dialog of section 15.23, for both requests | Creating or replacing a link: with five minutes and "Cancel". Revoking: with the hour |
| 6282 | 15.39 | "a sign-in during the last hour, as for a first password" | Add: ", and during the last five minutes for an administrator of the instance" |
| 7253 | 15.42 | "under the rule of every path of `/admin`" | Add: "but with a sign-in from the last five minutes, in both directions". The states at line 7217 then use the dialog with five minutes for these two changes, and the hour for invitations |

With S1 and S2, lines 2009, 3181 and 4323 also name the sign-in providers and the changes to two-step sign-in.

## The questions of the task

| Question | Answer |
| --- | --- |
| API keys and service accounts | **No way.** A key gets `403 session_required` for making an administrator, a recovery link and a passkey. An API key made with the stolen session still works after the sessions end. It opens an organization and never the administration, and the guide says to look at the keys |
| Two-step changes | **Open**, see S2 |
| Changing the email address | **There is no such request.** `PATCH /me` changes the name only |
| The recovery link of another administrator | **Closed**, except for N1. Old links cannot be read again, and a repeated `Idempotency-Key` does not return one |
| Connecting a provider | **Closed** for the own account. Open through the instance, see S1 |
| Invitation and registration | **Opens an ordinary account**, as before. The guide says to look for it |
| A provider that lets people through | **No fresh sign-in** when it says when it checked. One that has never sent `auth_time` gives one with a click, but only in a browser that is signed in there. The cookie of Parcel is not enough. ADR 0009 says so |
| A remembered device | **No way.** The device cookie alone gets `401` |
| A passkey from before the right | **Works, and is documented.** I added one with a stolen session that was 50 minutes old, then the account became an administrator, and the passkey made another one. The server cannot know that. The dialog of section 15.42 could ask the administrator to check with the person first |
| Something that refreshes the sign-in | **Nothing.** A new name, an app, new codes, removing the app, ending sessions and a new password all left it at 10 minutes |
| A slow request | See N1. `SetInstanceAdmin` is safe |
| Not administrators | **Affected**, see S3. The limits themselves stay at the hour for them |

## What I checked

### Do the tests notice?

I removed six rules, one at a time, on PG18: five minutes for the recovery link, for making an administrator, for connecting a provider, for a passkey and for a password, and the refusal of a sign-in that brings nothing. **A test failed each time.** In the web app I made the five minutes read as the hour and made "Cancel" leave the administration: three of the five new tests failed.

### Suites

| Suite | PG18.7 | PG16.16 |
| --- | --- | --- |
| `httpapi` | Passed, except `TestS3Clients`, see below | Passed, without the S3 programs |
| `httpapi`, tests of signing in, recovery and administrators, with `-race` | Not run | Passed, no race reports |
| The other packages | Passed | `identity` and `authz` passed, the rest not run |

- **`TestS3Clients` did not pass on PG18, and not on `main` either.** Its two parts `aws-copy` get "The storage backend is full" on `main`, because `/tmp` in the sandbox has only 985 MB. The run of this branch stopped with the same message. The other 12 parts pass on both. CI has to show the rest.
- `gofmt`, `go vet`, `golangci-lint`, the web types, the web lint and 109 web tests pass. The generated types match the contract.
- **Not checked:** the dialog in a real browser, a real Google account, and several servers on one database.
- My tests are not on the branch.

## Fixes

Added on 2026-12-31 by the implementer. Nobody has reviewed these changes.

| # | Result | What changed |
| --- | --- | --- |
| S1 | Fixed | As proposed: adding, changing and removing a provider need the five minutes, with their marks in the contract. Reading and testing keep the hour. `TestAStolenSessionChangesNoSignInProvider` |
| S2 | Fixed | As proposed, for the five requests on the own account of an administrator and for the reset of another person. Confirming an app keeps the hour, and so do the five requests of everyone else. `toAddWayIn` is now `toChangeSignIn`. `TestAStolenSessionOfAnAdministratorKeepsTheSecondStep`, `TestAStolenSessionOfAnAdministratorAddsNoWayIn` |
| S3 | Fixed | As proposed. Signing in again, with an invitation and with `end_other_sessions` work again for a person who is no administrator. A check that is more than an hour old is still refused for everyone. `TestAProviderThatDoesNotAskEveryoneElseAgain`, `TestAProviderThatDoesNotAskAgain` |
| N1 | Fixed | As proposed: `401` without a link, also when the password changes at the same moment. `TestARecoveryLinkOfASessionThatEnds` |
| N2 | Documented | In the [guide](../../self-hosting/single-node.md#when-a-sign-in-does-not-count), ADR 0009 and the gaps of the threat model. The calculation did not change |
| N3 | Fixed | The threat model, the table in ADR 0009 and the list in the guide have the new rows. The steps after a stolen session of an administrator begin with the passkeys and connected providers of the owner, then the sign-in providers of the instance |
| D | Fixed | The 13 places, as version 0.43 of DESIGN.md. Lines 2009, 3181 and 4323 also name the sign-in providers and two-step sign-in |

- **The gap of a link at the same moment as a password change is smaller, not closed.** The threat model says what is left.
- **The dialog of the web app needed no change.** A new test saves a provider with a sign-in that is too old, cancels the dialog, and finds the typed name still in the form.

The full suite ran with these changes and `-race`, one version after the other:

| | PG18.7 | PG16.16 |
| --- | --- | --- |
| `httpapi`, 522 tests | 521 passed, 1 skipped | 521 passed, 1 skipped |
| The 29 other packages with tests, 142 tests | Passed | Passed |
| Race reports | 0 | 0 |

- **`TestS3Clients` passed on both versions,** all 14 parts. The tests kept their files on the disk of the sandbox (`TMPDIR`) and not in `/tmp`, which is too small there.
- The skipped test is `TestAFinishedFileHidesNoParts`, which needs a storage setting that the test setup does not have.
- `golangci-lint`, `go vet` and `gofmt` report nothing. The web lint, 110 web tests, the build and the size budget pass, and the generated types match the contract.
- Each of 16 rules of these changes was removed or changed, one at a time, on PG18 and without the race detector. A test named above failed each time, and all passed without a change.
- **Not checked:** the dialog in a real browser, a real Google account, and several servers on one database.
