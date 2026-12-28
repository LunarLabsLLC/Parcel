# Sign-on, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. For GitHub issue #23, sign-in through OpenID Connect providers. Against `docs/design/DESIGN.md` 0.14: sections 15.1 (single sign-on, connect step), 15.30, 15.31, the rows of section 4 and decision 17.

Reviewed: branch `feat/sign-on-web` at `b854869`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`. That commit holds the security follow-up. The captures are in that worktree, in `docs/design/reviews/screens/phase2-signon/`.

## Verdict

**CHANGES REQUIRED.**

What is built is close. The three pages follow the brief, the three security notes are met, and no page breaks at any width in either theme. Two things stop the approval:

- **N1.** The step where a person types the password of a Parcel account does not say that signing in connects the provider to that account.
- **N2.** The states the brief asks for before approval are not captured. One provider with a short name stands for everything.

Five should-fix items and six notes follow.

This is the creative director's review. It does not stand for the feasibility review or for a security review of the flow.

## What was reviewed

184 files, 23 states, each at 1440, 1024, 768 and 390 in light and dark.

| Pass | Files | How |
| --- | --- | --- |
| Desktop, light | All 23 states at 1024 light | Full size |
| Phone | All 23 states at 390 light and 390 dark | Full size |
| Tablet | All 23 states at 768 light and 768 dark | 66 % |
| Wide, dark | All 23 states at 1440 dark | 47 % |
| Wide, light | `authentication`, `only-provider` | Full size, with one crop at 300 % |

Code read: `web/src/auth/providers/` (all five files), `web/src/auth/Stage.tsx`, `web/src/account/security/Security.tsx`, `web/src/admin/authentication/` (both files), the sign-out in `web/src/shell/Shell.tsx`, `web/tests/auth/flows.mjs` and `run.mjs`, and the sign-on schemas in `packages/contracts/openapi.yaml`.

**Limits of the evidence.**

- 44 files were not opened: the 23 at 1024 dark and 21 of the 23 at 1440 light.
- The tablet and wide passes were at reduced size. They show layout, not single letters.
- Nothing was built or run. That "Cancel" and "Sign out" clear the pending sign-in is read from code and from the test, not seen.
- The captures were written from 19:31:51 to 19:33:22. `Continue.tsx` was saved at 19:35:29 and committed at 19:38. The four states it draws read as the code at `b854869` does, with the bold address and the "Back" and "Cancel" links of the follow-up. I could not see what the last save changed.
- The run uses one provider, "Dex", one person, and a test host: `parcel.localhost:4173`, with the issuer `http://127.0.0.1:55556/dex`. So `create-1024-light.png` shows an `http` address above the hint "Use the provider's HTTPS address." That is the test set-up, not a fault of the page.

## The three security notes

| Note | State | Seen in |
| --- | --- | --- |
| The connect step shows the address the provider reported, prominently | **Met.** The address stands on its own line in bold, under "Dex signed you in as". It stays there on the password step and on the create step | `connect-1024-light.png`, `connect-password-1024-light.png`, `register-1024-light.png`, `connect-390-dark.png` |
| "Cancel" and "Sign out" clear the pending sign-in | **Met, by code and test.** "Sign in another way" and "Cancel" send `DELETE /auth/attempt` and then open the sign-in screen (`Continue.tsx:27-32`, `client.ts:209-212`). Sign out sends it too (`Shell.tsx:103-112`). The test asserts the `204` and the step `none` for all three (`flows.mjs:17-26`, `:93`, `:98`, `:186`). "Back" keeps the sign-in, which is right: it returns to the choice | `connect-password-1024-light.png`, `register-1024-light.png` |
| Changing the password says that connected providers stay usable | **Met.** "This signs you out of every other session. You can still sign in through connected providers.", in both dialogs, when a provider is connected (`Security.tsx:210-214`). See N8 for a sharper line | `change-password-1024-light.png`, `add-password-1024-light.png` |

## Decision 17 and section 4

| Rule | State |
| --- | --- |
| Decision 17: a provider is a name in text, with no mark and no icon | **Holds.** "Continue with Dex" is a plain secondary button of the column's width. The test asserts that it holds no image (`flows.mjs:87`). Tables, dialogs and callouts name the provider in text. `login-1024-light.png` |
| Section 4.6: `/login/continue`, `/admin/authentication`, `/account/security` | **Holds.** The three routes exist and the run uses them |
| Section 4.7: providers belong to the instance administrator | **Holds.** Someone else gets "Permission required. Only an administrator of this instance can open Authentication." `denied-1024-light.png` |
| Section 4.7: connected providers belong to the person | **Holds.** They are a group of Account, Sign-in and security. `security-1024-light.png` |
| Section 9.4: single sign-on takes `security-user` | **Not met.** See N5 |

## Must fix

### N1. The password step does not say what signing in does

`connect-password-1024-light.png`, `connect-password-390-light.png`.

A person who chose "Sign in to my Parcel account" gets the heading "Sign in to your Parcel account", the line "Dex signed you in as kilgore@kilgore.trout", two fields and the button "Sign in". The word "connect" is gone. Nothing on the step says that after this password the Dex sign-in opens the account for good.

This is the moment the person gives that right away. The case to guard against is plain: someone else is signed in to the provider in this browser. The bold address is the first guard. The sentence is the second.

The brief did not ask for this line. It should have.

Fix, in `Continue.tsx` and `Stage.tsx:254-260`:

1. On the password step, add one line under the address: "After you sign in, this Dex sign-in opens your Parcel account."
2. The stage button reads "Sign in and connect", as the invitation's button reads "Sign in and join".

### N2. The states the brief asks for are not captured

Section 17 of the brief names the captures a sign-on approval needs. `AGENTS.md` asks for loading, error and offline states of every feature. The run captures 23 states and leaves these out:

| Missing | Why it is needed |
| --- | --- |
| Two provider buttons, and a provider with a long name (about 40 characters) | The button, the heading "Connect … to Parcel" and the dialogs' titles were only seen with "Dex". The code lets the name wrap (`Stage.module.css`), and no file shows it |
| A long address (about 50 characters) on the connect step and in the providers table, at 390 | The address is the thing the person must read |
| The connect step where no account can be created | "New accounts need an invitation on this instance." (`Continue.tsx:114`) |
| Each line for a return from the provider | Only "This sign-in took too long and was stopped. Start again." is captured. Missing: cancelled, the provider did not answer, the address is not verified, the two invitation lines, and the disabled account |
| "An account with this address exists." on the create step | The one refusal of that step |
| The toast "Connected Dex to your account." | The result of the whole connect step (`App.tsx:140-143`) |
| A provider that fails its test | The run passes through it and takes no file (`flows.mjs:55-56`) |
| The row menu open, the "Turn off" dialog, and "Remove" where everyone has another way | Only the lockout case of "Remove" is captured |
| An invitation with a provider button | `Invite.tsx:76` |
| "Not connected. The sign-in at Dex was cancelled." on the account page | Section 15.30 names it |
| Loading, error and offline of the three pages, and the provider button while the page leaves | Required of every feature |

"One provider with passwords off" from section 17 is not owed: this contract has no way to turn passwords off.

Fix: add these states to the run and capture them at four widths in both themes.

## Should fix

### N3. The create step does not say which address the account gets

`register-1024-light.png`.

The step reads "Dex signed you in as kilgore@kilgore.trout", a name field and "Create account". The new account takes that address, as the contract says for `/auth/attempt/register`, and the page leaves the person to work it out.

Fix: one line under the address: "Your new account gets this address."

### N4. In the methods table a provider reads weaker than "Password"

`authentication-1440-light.png`, `authentication-1024-light.png`, `off-390-light.png`.

- "Password" is dark and semibold. "Dex" is grey and underlined, because it is a link in the accent colour of the scope (`Authentication.tsx:98`). The two are the same kind of thing, a method, and the one that can be opened looks like the lesser one.
- The rows have two heights at 1440: 46 px for "Password" and about 52 px for "Dex", which holds the menu button.
- With no provider the table has four columns and "Accounts" stands at the far right edge. With a provider it has six and "Accounts" stands in the middle. Compare `empty-1440-dark.png` and `off-1440-dark.png`.

Fix: draw the provider's name in `text-primary` and semibold, underlined on hover and focus only. The whole row already opens the page (`Methods.module.css:16-26`). Give every row the height of a row with a menu. Keep the columns where they are in the empty table, with the last two present and empty.

### N5. "Authentication" carries the lock

`authentication-1440-light.png`, `only-provider-1440-light.png`.

Section 9.4 gives single sign-on the icon `security-user`. The build uses `lock` for "Authentication" in the instance scope (`Admin.tsx:159`, `:172`) and for "Sign-in and security" in the account scope (`Shell.tsx:45`). `security-user` is not in the registry. `lock` already means a private bucket and a rule that a level above fixed.

Fix: add `security-user` to the registry from the Iconsax server, in linear and bold, and use it for "Authentication". "Sign-in and security" keeps `lock`: the brief names no icon for it, and I accept this one.

### N6. A failed connect on the account page says "sign in another way"

Code only: `attempt.ts:27`, `Security.tsx:73`. No capture.

When a signed-in person presses "Connect" and the provider does not answer, the callout reads "Dex did not answer. Try again, or sign in another way." The person is signed in already. The sentence belongs to the sign-in screen.

Fix: on the account page the line is "Dex did not answer. Try again."

### N7. The create-account screen offers no provider

Code only: `Stage.tsx:289`. No capture of `/register` with a provider.

The provider buttons stand on the sign-in screen and on an invitation. They are absent from "Create your account". A new person who opens that screen does not learn that the provider can make the account, though the connect step offers exactly that.

Fix: show the same buttons under the create form. The brief is silent on this, so I ask for it here and will write it into section 15.1.

## Notes

### N8. The password dialogs name no provider

`change-password-1024-light.png`.

"You can still sign in through connected providers." is true and general. A person who changes a password after a scare needs the names: those sign-ins still open the account.

Better: "Dex stays connected and still signs in to this account.", and with several: "Dex and Keycloak stay connected and still sign in to this account."

### N9. Where the build says it differently from the brief, and I accept the build

| Place | Brief | Build |
| --- | --- | --- |
| Connect step | Name and address on one line, as plain text | The name after "signed you in as", the address on its own line in bold. The security note asks for this |
| Connect step, later steps | One link, "Sign in another way" | "Back" and "Cancel" on the password and create steps |
| Password group of a provider-only account | "No password. You sign in with Keycloak." and "Set a password" | "No password set" and "Add password". The table under it names the provider |
| Reason of the disabled "Disconnect" | Beside the button, "Add a password or a passkey first." | Under the address, "Add a password first." Passkeys are not built |
| "Turn off" and "Remove" | "58 accounts sign in with Keycloak. 12 of them have no other way…" | "1 account is connected to Dex. **1 person has no other way to sign in and will be locked out until they get one.**" and "Sessions started with Dex will end, except your current session." |
| Sign in again on an account without a password | A passkey | "Continue with Dex". The dialog says "then retry the change", which is honest: the trip to the provider loses what was typed |
| Provider form | No kind | A "Kind" select, "OpenID Connect" or "Google", as the contract has. "Google" is a name in text, so decision 17 holds |
| Lines for a return from the provider | Four | Five more, for an address that is not verified, an account that is already connected, a session that ended and the two invitation cases. They read well: "Verify your email address at Dex and try again.", "This account is already connected to another sign-in at Dex.", "Your session ended. Sign in and try again." |

### N10. The provider form

`edit-1024-light.png`.

- "Issuer" cannot be changed after saving and looks like a field that can. "Kind", beside it, looks disabled. The hint says it, so this is small.
- The three rows of the test start under the hint of the redirect address with no heading. A line "Test" above them would tie them to the button.

### N11. No "Report a file" link on the sign-in screen

`login-1024-light.png`.

Section 15.1 puts that link at the foot of the column. It is absent here and on `main`, so it is not from this branch. It should not be lost.

### N12. "Disconnect" in a dark theme

`disconnect-390-dark.png`.

The confirming button is a pale orange with dark text. This is the open matter of the dark danger tokens from the sharing reviews, not a fault of this branch.

### N13. The host in the captures

The brief asks for approval captures on a named host. `parcel.localhost:4173` is a development address. The earlier reviews accepted the same, and I do here.

## What holds

- **The sign-in screen.** Host under the heading, the divider "or", one plain button "Continue with Dex", at four widths. `login-1024-light.png`, `login-390-dark.png`.
- **A stopped sign-in.** An `info` callout above the fields. `expired-1024-light.png`.
- **The connect step.** "Connect Dex to Parcel", the reported person, "This sign-in is not connected to a Parcel account. Parcel never connects accounts by email address.", the stage button, the secondary button, the link. Nothing says whether an account with that address exists. `connect-1024-light.png`.
- **The password step asks for an empty address.** The test asserts it (`flows.mjs:194`), and a wrong password gets "Check your email and password", which names neither.
- **Authentication.** The scope bar with the host and "Exit admin", ink buttons, one table of methods, "No sign-in provider is set up." `empty-1024-light.png`, `authentication-1024-light.png`.
- **The provider form.** The sentence under the name, the secret that is never shown again, the redirect address with its copy button, "New providers start off.", three checks with a status each. By the code, a change to any field clears the old test result (`ProviderForm.tsx:65-67`). `create-1024-light.png`, `edit-1024-light.png`.
- **Remove with a lockout.** The scope line, the numbers, the typed name, a disabled button until the name is right. `lockout-1024-light.png`, `lockout-390-light.png`.
- **Sign-in and security.** Two groups, one hairline, no card. The only way to sign in cannot be disconnected and says why. `only-provider-1024-light.png`, `only-provider-390-light.png`.
- **Results.** "Password added.", "Connected Dex." as `success`, "That Dex sign-in is connected to another Parcel account." without naming the account. `password-added-1024-light.png`, `connected-1024-light.png`, `refused-1024-light.png`.
- **Sign in again.** The account as text, one password field, as section 15.23 has it. `recent-password-1024-light.png`.
- **Phone.** Tables become labelled rows, dialogs become sheets, nothing is cut. **Dark.** Tinted grounds, no fault found.

## DESIGN.md

The brief owes these. I will write them as 0.15 on the lead's word:

1. Section 15.1: the address on its own line in bold, the line and the button of N1, "Back" and "Cancel", the line of N3, the five new lines for a return, and the provider buttons on the create screen (N7).
2. Section 15.30: the "Kind" field, the words of "Turn off" and "Remove" with the sessions that end, "Add password", the place of the reason, "No sign-ins".
3. Section 15.31: sign in again through a provider, and the line of the password dialogs.
4. Section 9.4: `lock` for "Sign-in and security".
5. Section 17: the capture with passwords off is not owed while the contract cannot turn them off.

## Summary

The sign-on pages are well made and follow the brief closely. The address the provider reported is bold on every step, cancelling and signing out drop the pending sign-in, and the password dialogs say that providers stay. Two things stop the approval. The step where a person types a Parcel password must say that this connects the provider for good (N1). And the run shows one short provider name and one happy path, where the brief asks for the refusals, the long names, the closed registration and the loading, error and offline states (N2). The should-fix items are small: one line on the create step, the look of a provider's row, the icon, one wrong sentence and the missing buttons on the create screen.
