# Sign-on, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. For GitHub issue #23, sign-in through OpenID Connect providers. Against `docs/design/DESIGN.md` 0.15: sections 15.1 (single sign-on, connect step), 15.30, 15.31, 9.4 and decision 17.

Reviewed: branch `feat/sign-on-web` at `d41c6d4`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`. The captures are in that worktree, in `docs/design/reviews/screens/phase2-signon/`. This follows [visual review 1](fable-signon-visual-review-1.md).

The branch moved to `afad0e6` while I reviewed. The two commits after `d41c6d4` bring DESIGN.md 0.15 and review 1 onto the branch and add the bulk drawing of `security-user` to the icon registry. No page draws that icon in bulk, and no capture changed.

## Verdict

**APPROVED, on one condition.**

N1 to N8 are fixed and seen in the captures. N10 is fixed too. Every state that review 1 asked for is captured. The sweep found no regression and no page that breaks. It opened 298 of the 560 files, and they cover all 70 states.

**The condition is N14.** The new page "Sign in again", which answers `sign_in_not_recent` for an account with a password, puts two small dialog buttons on the stage, and "Sign in" sits 4 px lower than "Cancel". The condition closes when I have seen the eight files of `return-not-recent-password` again. That is a check of eight files and not a third review.

| Severity | Count | Findings |
| --- | --- | --- |
| Condition | 1 | N14 |
| Should fix | 4 | N15, N16, N17, N18 |
| Notes | 3 | N19, N20, N21 |
| Open from review 1, not from this branch | 3 | N11, N12, N13 |

**What the approval covers.** The sign-in screen with providers, the connect step with its three steps, every line for a return from the provider, the page "Authentication" with its form and its three dialogs, and the group "Sign-in providers" with the password dialogs in the account. It is the creative director's approval and one of the three that a major interface decision needs.

**What it does not cover.** The states of N18, which no file shows. The contract and the server, which I read only where a sentence on screen depends on them.

## What was reviewed

560 files, 70 states, each at 1440, 1024, 768 and 390 in light and dark. The captures show the window only: 1440 × 960, 1024 × 900, 768 × 1024 and 390 × 844.

| Pass | Files | How |
| --- | --- | --- |
| Phone | All 70 states at 390 light and 390 dark | Full size |
| Wide, light | All 70 states at 1440 light | 60 % |
| Tablet, light | 64 states at 768 light | 66 % |
| Desktop, dark | 24 states at 1024 dark | 62 % |
| Close-ups | `login-providers`, `authentication`, `authentication-long` and `security-long` at 1440 light, `return-not-recent-password` at 1440 and 390 light, `only-provider` at 390 light | Full size |

298 of 560 files opened. Not opened: 1440 dark, 1024 light, 768 dark, 46 states at 1024 dark, and six states at 768 light (`connected-toast` and five of the `return-` lines).

Measured in the files, without opening them:

- The rules of the methods table, in `empty`, `off`, `authentication` and `authentication-long` at 1440 and 768 light, and in the last two at 1024 light.
- The header row of that table, compared pixel by pixel between `empty` and `authentication` at 1440, 1024 and 768 light.

Code read: the whole difference in `web/src` and `packages/ui/src` between `e9e1bfc` and `d41c6d4`, and `web/tests/auth/flows.mjs`, `states.mjs` and `run.mjs`. `e9e1bfc` is the commit of review 1 after the rebase. In those two folders it differs from `b854869` in the generated types only. From the contract I read the description of `sign_in_not_recent`.

**Limits of the evidence.**

- I ran nothing. The newest source file of `d41c6d4` was saved at 20:28:33, the first capture was written at 20:28:56, and the worktree was clean at `d41c6d4` when I began. That the captures show this code is an inference from those times.
- A capture shows the window, so a page that is taller is seen in part. `test-failed` and `edit` at 390 are scrolled to their buttons, and `continue-offline` at 390 ends one line below the window.
- The capture run stops when a page is wider than its window (`capture.mjs`, `verify`). All 560 files exist, so no page scrolled sideways in that run.
- Dark was opened at full size at 390 only. The 24 states at 1024 dark show the same grounds and the same marks.

## Review 1, finding by finding

| Finding | State | Seen in |
| --- | --- | --- |
| N1. The password step does not say what signing in does | **Fixed.** Heading "Sign in to your Parcel account", the line "After you sign in, this Dex sign-in opens your Parcel account.", the button "Sign in and connect", and "Back" and "Cancel" at the foot | `connect-password` and `connect-long` at 390 light and dark, 768 and 1440 light |
| N2. The states of the brief are not captured | **Fixed.** 47 new states. Each one that review 1 listed has its file | The table below |
| N3. The create step does not say which address the account gets | **Fixed.** "Your new account gets this address." under the address | `register`, `email-taken` |
| N4. A provider reads weaker than "Password" in the methods table | **Fixed.** The name is dark and semibold like "Password". Every row is 53 px at 1440, 1024 and 768, but for a name of two lines (N20). The header row of `empty` and of `authentication` is the same to the pixel at those three widths, so the columns keep their places | `authentication`, `off`, `empty`, `authentication-long` |
| N5. "Authentication" carries the lock | **Fixed.** `security-user` in the rail, seen at 1440, 1024 and 768. The phone menu and the registry have it too, from the code. "Sign-in and security" keeps `lock` | `authentication-1440-light`, `security-1440-light`; `Admin.tsx:159`, `Admin.tsx:172`, `Shell.tsx:45` |
| N6. A failed connect on the account page says "sign in another way" | **Fixed.** "Dex did not answer. Try again." The sign-in screen keeps the longer line | `security-provider-failed`, `return-provider-failed` |
| N7. The create-account screen offers no provider | **Fixed.** Both buttons stand under the form | `register-providers` at 390, 768 and 1440 |
| N8. The password dialogs name no provider | **Fixed.** "Dex stays connected and still signs in to this account.", and with two: "Dex and Northbridge University Research Services stay connected and still sign in to this account." | `add-password`, `change-password`, `password-providers` |
| N9. Wordings of the build that I accepted | Unchanged | |
| N10. The provider form | **Fixed.** "Kind" and "Issuer" are disabled after saving and look it. The checks stand under a heading "Test" | `edit`, `test-failed` |
| N11. No "Report a file" link on the sign-in screen | Open. Not from this branch | |
| N12. `danger-solid` in a dark theme is peach | Open. Not from this branch | `turn-off-390-dark`, `disconnect-390-dark` |
| N13. The host in the captures | Open. The captures say `parcel.localhost:4173` | |

**N2, state by state.**

| Asked for in review 1 | File |
| --- | --- |
| Two providers, and a name of 40 characters | `login-providers`, `register-providers`, `authentication-long` |
| An address of 49 characters at 390 | `connect-long`, `security-long` |
| The connect step without "Create a new account" | `connect-invite-only` |
| Each line for a return | Eleven `return-` states and `expired` |
| The refusal of the create step | `email-taken` |
| The toast after connecting | `connected-toast` |
| A failed test | `test-failed` |
| The row menu, "Turn off", and "Remove" without a lockout | `provider-menu`, `turn-off`, `turn-off-long`, `remove` |
| An invitation with a provider button | `invitation` |
| "Not connected. The sign-in at Dex was cancelled." | `security-cancelled` |
| Loading, error and offline | `login-`, `continue-`, `security-` and `authentication-`, three each |
| A provider button while the page leaves | `provider-pending` |

## The three security notes

All three still hold.

| Note | State | Seen in |
| --- | --- | --- |
| The connect step shows the address the provider reported, prominently | Met. Semibold, on its own line, on all three steps. A long address breaks after the "@" and nowhere else | `connect`, `connect-password`, `register`, `connect-long`; `Providers.tsx:8-18` |
| "Cancel" and "Sign out" clear the pending attempt | Met, from the code and the run. `flows.mjs` still asserts it for "Sign in another way", "Cancel" and "Sign out" (lines 107, 113 and 203), and the states captured after each of those lines exist | `flows.mjs:18-27` |
| Changing the password says that connected providers stay usable | Met, and now by name (N8) | `change-password`, `password-providers`, `password-off` |

Decision 17 holds. A provider is its name in text on every screen, and "Kind" is a select of two words. The run asserts that no provider button holds an image (`flows.mjs:89`, `states.mjs`).

## The two new behaviours

**Turned-off providers stay listed.** Right. In the account a connected provider that the instance turned off keeps its row. "Off" stands under its name, "Connect" is absent and "Disconnect" works. The password dialog says "Dex stays connected and can sign in again if turned on." A provider that is off and not connected is not listed, from the code. What the files show reads well at 390, 768 and 1440 (`security-off`, `password-off`, `password-changed-off`). One state of it is not captured, and its sentence is too short: N18.

**`sign_in_not_recent`.** The idea is right. The person asked for a change, went to the provider, and came back without having been asked who they are. The page says so and offers the ways out: the Parcel password where the account has one, the provider again, and "Cancel". For an account without a password the page is clean (`return-not-recent-provider`). For an account with one it carries the fault of N14.

## The condition

### N14. "Sign in again" on the stage uses the dialog's buttons, and they do not line up

`return-not-recent-password`. Seen in five of its eight files: 390 light and dark, 768 light, 1024 dark and 1440 light.

Under the password field stand a small "Cancel" and a small "Sign in", at the right. "Sign in" sits 4 px lower than "Cancel", measured at 1440 and at 390 light, and it is the same at 768 and in dark. Below them come "or" and "Continue with Dex" at the full width of the column.

Two things are wrong.

- The offset. `Stage.module.css:85-87` gives every submit button in the column a top margin. In a row with "Cancel" that margin moves one button of the pair.
- The language. Every other step on the stage has one stage button at the full width and its links at the foot. This step borrows the pair of the dialog. The same page for an account without a password already does it the stage's way, with "Cancel" as a link.

Fix. The stage button "Sign in" at the full width of the column. Then "or" and the provider buttons. Then "Cancel" as a link at the foot, as in `return-not-recent-provider`. `LoginForm` picks the dialog pair whenever it gets `resume` (`Stage.tsx:241-250`), so this page needs the stage form with a link.

## Should fix

### N15. "Last used" breaks into two lines in the account's table

`security-long` at 1440 light, 1024 dark and 768 light.

The header reads "Last" over "used" when a row has a long name and a long address and the time is short ("58 s ago"). With "1 min ago" in the same rows it stays whole (`disconnect-long`, `password-providers`). So the header moves with the clock.

Fix: the header cells of `.methods` do not wrap.

### N16. A provider button with a long name has no air

`login-providers` and `register-providers`, all widths.

"Continue with Northbridge University Research Services" takes two lines, as 0.15 asks, and nothing is cut. The button hardly grows, so the text stands about 4 px from the border above and below. The one-line button beside it has about three times that.

Fix: `space-2` above and below the text of a provider button, so that a second line adds its own height.

### N17. The sentence for `sign_in_not_recent`

"Dex did not check your identity again. Sign out of Dex before trying again." (`attempt.ts:35`). It is true, and "check your identity" is the server's way to say it.

Say what the person saw: "Dex did not ask you to sign in again. Sign out of Dex, then try again." With a password: "Or enter your Parcel password.", where the build says "You can also use your Parcel password."

### N18. States of the new behaviours that no file shows

| State | What the code does | Wanted |
| --- | --- | --- |
| An account whose only way to sign in is a provider that is turned off | The row shows "Off", "Disconnect" is disabled, and the reason shrinks to "Add a password first." (`Security.tsx:137`) | A capture, and a sentence that says what is at stake: "Dex is turned off, so this account has no way to sign in. Add a password." This is the person the dialog `Turn off "Dex"?` counts as locked out |
| The same account asks for a change after an hour | The dialog says "No connected provider is available. Contact the operator of …" (`SignInAgain.tsx:21`) | A capture |
| `sign_in_not_recent` after the session ended | The sign-in screen with the line above the form (`Continue.tsx:195-196`) | A capture |
| The session ends in the workspace, on an account without a password | The dialog "Sign in again" with one button for each provider of the instance (`Session.tsx:25-33`) | A capture |
| A connection that was never used | "Never used" | A capture |
| The form with the kind "Google" | The issuer is filled in and disabled | A capture |

None of these is part of the condition. Each is unapproved until a file shows it.

## Notes

### N19. A tooltip stands open in `provider-pending`

At 1440 light, 768 light and 1024 dark the capture shows the tooltip "Show password" while "Continue with Dex" is pending. At 390 it is absent. The capture script parks the pointer in the corner, so the tooltip did not come from hovering. I cannot tell from the files whether a person would see it. Check it in a browser: press "Continue with Dex" with the pointer and watch the password field. If the tooltip opens, focus has moved to the eye, and that is a fault.

### N20. A row with a two-line name is taller

`authentication-long` at 1024 and 768: the row of the long name is 65 px and the others are 53 px. That is right. A name is never cut, and the row grows for it. 0.15 says "Every row has one height", which was written about N4 and says too much. The brief should say it (see below).

### N21. The skeleton of the two tables

`authentication-loading` and `security-loading` show eight rows and no heading, for tables that hold one to three rows. It is the shared skeleton and no fault of this branch. The page jumps less if the heading stays while the rows load.

## What holds

- **The stage.** One logo, one column of 360 px, the folds in both corners, and tinted plum grounds in dark. 24 new states of it, and none drifts from the five that review 1 saw.
- **Long names.** A name of 40 characters wraps in its button, in the heading of the connect step, in two dialog titles and in both tables. Nothing is cut anywhere.
- **The return lines.** Each is one `info` callout above the form, names the provider where one is involved, and says what to do next. A disabled account gets its own page, with the operator's message when there is one.
- **The methods table.** Six columns that keep their places with and without a provider, one row height, a name that reads as strongly as "Password". At 390 each row is a short stack with "Last sign-in 11 s ago" spelled out.
- **The dialogs.** `Turn off "Dex"?` and `Remove "Dex"?` say how many accounts, who is locked out in semibold, and which sessions end. "Remove" asks for the name only when someone is locked out.
- **The form.** "New providers start off. Turn this one on from Sign-in methods after saving." stands under the fields. The three checks have names and the failed one has the server's sentence.
- **The account.** The reason of a disabled "Disconnect" stands under the address. Answers are `info` callouts and results are `success` callouts, as wide as the column.

## DESIGN.md

0.15 holds. Six lines would make a 0.16. I have not written them. They change nothing that is built, except where N14 to N18 are fixed.

- **Section 15.1, the return table.** A row for `sign_in_not_recent`: the page "Sign in again", its sentence (N17), the stage button "Sign in" for an account with a password, "or", the provider buttons, and "Cancel" as a link back to "Sign-in and security" (N14). A person whose session has ended gets the sentence above the sign-in form.
- **Section 15.1, the provider buttons.** A button with two lines keeps `space-2` above and below its text (N16).
- **Section 15.30, the account.** A connected provider that is turned off keeps its row, with "Off" under the name, without "Connect" and with "Disconnect". One that is off and not connected is not listed. The sentence for an account whose only provider is off (N18).
- **Section 15.30, both tables.** A header cell never wraps (N15). A row has one height, and grows only for a name that needs a second line (N20).
- **Section 15.31, the password dialogs.** The second sentence for a turned-off provider: "Keycloak stays connected and can sign in again if turned on."
- **Section 17.** The six captures of N18.

## Summary

N1 to N8 are fixed, and so is N10. The 47 new states cover what review 1 asked for, and 298 of the 560 files show no regression. One new page has a fault that is small in code and plain to the eye: "Sign in again" on the stage, where two dialog buttons stand 4 px out of line (N14). Fix it, capture `return-not-recent-password` again, and the approval is whole. N15 to N18 can go in the same change.

## Addendum: the condition

Date: 27 Dec 2026. Reviewed: `feat/sign-on-web` at `9470007`, which stands on `86ef2c9`, the commit that brings DESIGN.md 0.16 onto the branch. 608 captures, 76 states, in the same folder. Against DESIGN.md 0.16.

**The condition is closed. The sign-on pages are APPROVED.**

Three new findings, N22 to N24, should be fixed. None of them holds the approval back.

### What I looked at

- All eight files of each of the ten states asked for, 80 files: `return-not-recent-password`, `security-long`, `login-providers`, `provider-pending`, and the six new states `only-provider-off`, `recent-provider-off`, `return-not-recent-expired`, `workspace-expired-provider`, `security-never-used` and `create-google`. At full size, cropped to the part of the page that holds the content. `create-google` above 390 at about 80 %.
- A sweep of the 70 earlier states. The captures are not in git, so I compared the new files with the sheets of my own review: every file at 390, light and dark, pixel by pixel, and every file at 1440 light at 60 %. 100 of 140 and 51 of 70 are identical. The others are the states the fixes changed, `denied` (below), and values that move: the clock, "46 s ago", the id in the redirect address.
- Nothing was built or run by me. The capture files carry times from 21:05 to 21:20, after the last change under `web/src` and `packages/ui/src` (20:57).

### Status

| Finding | Status | Seen |
| --- | --- | --- |
| N14 | **Closed** | `return-not-recent-password`, all eight files. The stage button "Sign in" at the full width of the column, then "or", "Continue with Dex", and "Cancel" as a link at the foot. No pair of small buttons and no offset (`Stage.module.css:85`, `Continue.tsx:207-209`) |
| N15 | Fixed | `security-long`, all eight. "Last used" stands on one line with "45 s ago" under it (`Methods.module.css:52`). At 768 the long name takes three lines and the row grows. Nothing is cut |
| N16 | Fixed | `login-providers`, all eight, and `register-providers` at 390 light and 1440 dark. The button with two lines is 58 px tall, with `space-2` above and below the text (`Stage.module.css:178-180`) |
| N17 | Fixed | The words of 0.16, see below |
| N18 | Captured | All six states have their eight files. N22 to N24 come from them |
| N19 | Closed in the files | `provider-pending`, all eight: no tooltip. The flow now hovers the eye, presses "Continue with Dex", moves the pointer away and fails if a tooltip is still there (`flows.mjs:109-117`). I did not watch it in a browser |

### The words against 0.16

All four match word for word.

- "Dex did not ask you to sign in again. Sign out of Dex, then try again." (`attempt.ts:35`), and with a password "Or enter your Parcel password." (`Continue.tsx:205`). After the session ended the two sentences stand above the sign-in form (`return-not-recent-expired`).
- "Dex is turned off, so this account has no way to sign in. Add a password." (`Security.tsx:139`), with "Off" under the name, no "Connect" and a disabled "Disconnect" (`only-provider-off`).
- "Dex stays connected and can sign in again if turned on." (`Security.tsx:230`), unchanged.
- The ending "Add a password or a passkey." does not apply: this build offers no passkeys.

### New findings

**N22. "Never used" at 390 is drawn as body text.** Should fix. `security-never-used-390-light.png` and `security-never-used-390-dark.png`. "Never used" is larger and darker than "Connected 28 Dec 2026" above it. In every other row the last line is `caption` in `text-secondary`, as in "Last used 46 s ago". The phone style is given only to a cell that holds a time (`Methods.module.css:97-102`). Fix: the same style for the cell without one. The six wider files are right.

**N23. The hint under a fixed issuer asks for an address.** Should fix. `create-google`, all eight files. With the kind "Google" the issuer is filled in and cannot be typed in, and the line under it still reads "Use the provider's HTTPS address." (`ProviderForm.tsx:113`). Say "Google's address is fixed."

**N24. The dialog tells a locked-out person to sign in again.** Should fix. `recent-provider-off`, all eight files. The dialog reads "This change needs a sign-in from the last hour. Sign in again, then retry the change." and the callout under it says "No connected provider is available. Contact the operator of parcel.localhost:4173." The second sentence asks for what the dialog cannot offer. Where no connected provider is on, the dialog says "This change needs a sign-in from the last hour." alone, and the callout follows. The build follows 0.15 here (`Security.tsx:188`, `SignInAgain.tsx:21`). The brief did not think of this case.

**N25. A fixed issuer is hard to read.** Note, not from this change. `create-google` and `edit`, at 1440 light and dark. The address is drawn in the kit's disabled style. Sampled from the files it is `#BAABB7` on `#EDE4EA` in light, about 1.8 to 1, and `#897A87` on `#352D36` in dark, about 3.3 to 1. Review 2 passed it in `edit` under N10. An operator has to read this address and compare it with the provider's. A value that is fixed and must be read should be read-only text in `text-secondary`, not a disabled field. It is a matter for the kit and its own issue.

**`denied` changed, and is right.** Seen at 390 and 1440 light and at 768 dark. The page "Permission required" now stands inside the workspace, with "Kilgore Trout / Research / Authentication" above it. No source file of that page changed. The flow now gives the test account a project, "Research", and with a project the shell is drawn. The bare page of an account without a project is no longer captured. Reviews 1 and 2 saw it.

### DESIGN.md

0.16 holds. N23 and N24 would be two lines of a 0.17: the hint under a fixed issuer, and the dialog's sentence where no connected provider is on. I have not written them.

### Next

N22 to N24 are three small changes and need no third review. I can look at the 24 recaptured files of `security-never-used`, `create-google` and `recent-provider-off` when they exist.

## Second addendum: N22 to N24

Date: 27 Dec 2026. Reviewed: `feat/sign-on-web` at `cdd6679`, which stands on `437328a`, the commit that brings DESIGN.md 0.17 onto the branch. Against DESIGN.md 0.17.

**N22, N23 and N24 are closed. The sign-on pages stay APPROVED.**

One nit is new, N26. It holds nothing back.

### What I looked at

- The 24 recaptured files, all of them: `security-never-used`, `create-google` and `recent-provider-off` at 390, 768, 1024 and 1440, light and dark. At full size, cropped to the part of the page that holds the content.
- The change under `web/src` since `9470007`: three files, `Security.tsx`, `ProviderForm.tsx` and `Methods.module.css`. `packages/ui/src` did not change.
- The other 584 files were not captured again. Their times are still 21:05 to 21:20.
- Nothing was built or run by me. The 24 files carry times from 21:36 to 21:39, after the last change under `web/src` (21:32).

### Status

| Finding | Status | Seen |
| --- | --- | --- |
| N22 | **Closed** | `security-never-used`, all eight. At 390 "Never used" is `caption` in `text-secondary` under "Connected 28 Dec 2026", as "Last used 46 s ago" is in `security-long`. The six wider files look as before (`Security.tsx:151`, `Methods.module.css:98`) |
| N23 | **Closed** | `create-google`, all eight. Under the fixed issuer: "Google's address is fixed." (`ProviderForm.tsx:113-119`). The flow checks this sentence and the one for "OpenID Connect" (`flows.mjs:57`, `flows.mjs:61`) |
| N24 | **Closed** | `recent-provider-off`, all eight. The dialog reads "This change needs a sign-in from the last hour." alone, and the callout about the operator follows (`Security.tsx:188-191`). The second sentence stays for an account with a password or with a connected provider that is on. No file of those states was captured again. The flow asserts the full sentence in `recent-provider` (`flows.mjs:175-178`) |

All three match the words of 0.17.

### New finding

**N26. The two hints under the issuer have a straight apostrophe.** Nit. `create-google`, all eight files: "Google's" stands two lines under the typographic quotation marks of the hint for "Name". `ProviderForm.tsx:117-118`. Before this change the hint for "OpenID Connect" had the typographic apostrophe (U+2019), as the interface has in more than thirty other places. The cause is mine. DESIGN.md writes interface text with straight quotes, and the fix copied the line as written. Fix: the typographic apostrophe in both hints. It can go with any later change and needs no capture of its own.

### DESIGN.md

0.17 holds. N26 would be one line for the rules of writing: interface text uses typographic apostrophes and quotation marks, and DESIGN.md writes them straight. I have not written it.

### Open after this review

Nothing from this branch but N26. N11, N12 and N13 of review 1, N21 and N25 are not from this branch. N25 has its own issue.
