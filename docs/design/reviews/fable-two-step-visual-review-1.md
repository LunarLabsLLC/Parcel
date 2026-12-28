# Two-step sign-in and passkeys, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 28 Dec 2026. For GitHub issue #24, two-step sign-in and passkeys. Against `docs/design/DESIGN.md` 0.19: sections 15.1, 15.23, 15.30, 15.31, 15.32, 15.38 and the capture list of 17.1.

Reviewed: branch `feat/sign-on-web` at `e08b47b`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, on backend `f337363`. The review began at `d0c01c2`. The two heads differ in one test file, `web/tests/auth/steps/exceptions.mjs`, and no capture changed. The captures are in that worktree, in `docs/design/reviews/screens/phase2-two-step/` and `docs/design/reviews/screens/phase2-signon/`.

## Verdict

**CHANGES.**

The pages are close. All 118 states match 0.19 in layout, words, tone and theme, at four widths in light and dark, and the sign-on pages did not regress. One fault stops the approval, and two faults of behaviour should be fixed in the same pass.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 1 | N1 |
| Should fix, before the merge | 2 | N2, N3 |
| Should fix | 5 | N4, N5, N6, N7, N8 |
| Nits | 8 | N9 to N16 |
| Notes | 4 | N17 to N20 |

**Why it is not approved.** The review dialog that an owner reads before they shut members out counts those members from a list that the server cuts at ten (N1). With fourteen members the built page says ten. The capture `org-many` shows the right number only because its test data is not shaped like the server's answer. That dialog is the consent for a change that locks people out, so its numbers must be true.

**What the next look needs.** N1 to N3 fixed, and the files named under N1. That is a check of about 30 files and not a second full review. N4 to N8 need wording from DESIGN.md 0.20 and can come in the same pass or the next one.

**What this review does not cover.** Motion: no film of the stage is in either folder (N17). The recovery codes, the QR code and the set-up key: they are masked in the captures on purpose, so I read their styles in the source and did not see them (N18). The server and the contract, which I read only where a sentence on screen depends on them.

## What was reviewed

Two-step: 946 files, 118 states, each at 1440, 1024, 768 and 390 in light and dark, plus `codes-first` at 320 in both themes. Sign-on: 608 files, 76 states at the same eight sizes.

| Pass | Files | How |
| --- | --- | --- |
| Two-step, phone, light | All 118 states at 390 light | Full size |
| Two-step, wide, light | 112 states at 1440 light | 55 % |
| Two-step, phone, dark | All 118 states at 390 dark | 60 % |
| Two-step, wide, dark | All 118 states at 1440 dark | 36 % |
| Two-step, tablet | All 118 states at 768 dark and at 1024 light | 40 % and 50 % |
| Two-step, spot checks | 12 states at 768 light and at 1024 dark, `codes-first` at 320 in both themes | 50 %, 38 % and full size |
| Two-step, close-ups | The three steps of the sign-in-again dialog at 1440 light, the dialog titles at 390 light | Full size |
| Sign-on, sweep | All 76 states at 390 light and at 1440 dark | 60 % and 36 % |
| Sign-on, the new fact | `edit` at 390 in both themes, 768 in both themes, 1024 light and 1440 dark | Full size down to 50 % |

728 of 946 two-step files and 158 of 608 sign-on files opened. Not opened: 106 states at 768 light and at 1024 dark, six stage states at 1440 light (seen at 1440 dark and 1024 light), and the sign-on states at 390 dark, 768, 1024 and 1440 light, apart from `edit`.

I also read the web source of the feature at `e08b47b` in full (`web/src/account/security/`, `web/src/auth/steps/`, `web/src/admin/people/`, `web/src/organization/Requirement.tsx` and `Blocked.tsx`), the capture scripts in `web/tests/auth/steps/`, and `backend/internal/tenancy/requirement.go` at `f337363`. Nothing was built or run for this review.

## The capture list of 17.1

Every state that the five 0.19 lines and the three older lines name has files, with the exceptions in N17. In short:

| Line of 17.1 | Files |
| --- | --- |
| Notices on Sign-in and security | `security-reset`, `security-reset-provider`, `security-notices`, `security-limited` |
| Methods that do not work | `security-limited`, `security-none`, `passkey-unavailable`, `passkey-only` |
| Authenticator app | `app-menu`, `replace-app`, `setup-stopped`, `replace-stopped`, `app-replaced`, `app-remove-last` |
| Passkeys | `passkey-name`, `passkey-rename`, `passkey-timeout`, `passkey-added`, `passkey-remove`, `passkey-removed` |
| Recovery codes | `codes-first` at 1440, 390 and 320, `codes-passkey`, `codes-renew`, `codes-regenerated` |
| Sign in again | `security-recent`, `security-second`, `security-second-wrong`, `security-second-wait`, `people-recent`, `people-second`, `people-second-wrong`, `people-second-wait`, `account-switched`, `second-rate` |
| Single sign-on | `provider-reported`, `provider-unreported`, and `edit` in the sign-on folder |
| Requiring two-step sign-in | `org-provider`, `org-two-providers`, `org-many`, `org-three`, `blocked-provider`, `blocked-leave`, `blocked-owner`, `org-recent` |
| People | `people`, `people-result`, `people-off`, `people-disabled`, `people-self`, `people-missing`, `people-confirm`, `people-reset`, `people-last-method`, `people-recent`, `people-loading`, `people-error`, `people-offline` |
| Older lines | `second-app`, `second-key`, `second-recovery`, `second-wrong`, `security-off`, `security-on`, `security-all`, `security-required`, `org-optional`, `org-required`, `blocked`, `org-switcher` |

## The three behaviours that changed after 0.19

**`reset_at` stays null once two-step sign-in is on again.** The copy fits. 0.19 already says "The server clears the notice when two-step sign-in is on again, or after 30 days." `security-reset` shows the notice on an account that has not set it up again, which is the only time it can show.

**`ended_sessions` also counts sessions that added the removed method.** The results fit: "1 other session was signed out." and "3 other sessions were signed out." are true for both kinds of session. Two sentences no longer fit:

- The confirmation says "Other sessions that you opened with it are signed out." A session that added the passkey and never signed in with it now ends too. That is N4.
- The browser that is signed out reads "Your session expired. Sign in to continue." (`expired-after-removal`). The session did not expire. It was ended. The interface cannot tell the two apart, so the sentence should be true for both: "Your session ended. Sign in to continue." This is a line for 0.20 and no fault of the build.

**An administrator's own reset is refused with `403` `self_reset`.** The copy fits. `people-self` hides the button and shows "This is your account. Change your own two-step sign-in in Sign-in and security." `people-self-refused` shows the same sentence when the server refuses. DESIGN.md has the server's refusal since `6f6e086`.

## Must fix

### N1. The review counts members from a list that the server cuts at ten

Files: `org-many-*`, `org-provider-*`, all eight sizes of each.

The contract says of `members.without`: "The first 10 of the others, by name. `GET /orgs/{org}/members?without_two_step=true` lists all of them." The server does that in `backend/internal/tenancy/requirement.go:20` and `:90`. `total` and `using` are the full numbers.

`web/src/organization/Requirement.tsx` counts from the list:

- `:97` and `:199`: the review says "{blocked.length} members do not", so at most "10 members do not".
- `:209`: "and {blocked.length - 10} more" shows only above ten, so it never shows.
- `:163` to `:166`: the heading of the page's table counts the same list, so at most 10.
- `:217`: the link closes the dialog and moves focus to that table, which holds the same ten.

With 22 members of whom 8 use two-step sign-in, the built page says "8 of 22 members use two-step sign-in." and, below it, a table headed 10. The review says "8 of 22 members use it already. 10 members do not." Four people are shut out whom the owner never saw. The captures show 14 and "and 4 more" because `web/tests/auth/steps/org.mjs` mocks the answer with 14 entries in `without`, which the server never sends.

Wanted:

- The number of members without it is `total - using`, in the review and in the heading of the table.
- The review lists the server's ten names and then "and 4 more", where 4 is `total - using - 10`.
- The link "and 4 more" closes the dialog and opens Members with "Without two-step sign-in" turned on, which lists everyone. Nothing typed is lost.
- The page's table shows the server's ten. Under it stands the link "All 14 in Members", to the same place.
- The test data of `org-many` has the server's shape: `total` 22, `using` 8 and ten entries in `without`. A second capture shows the page itself with more than ten.

0.19 says "with a link to the table". That was written before the cut at ten was in the contract, so 0.20 must say where the link goes.

## Should fix, before the merge

### N2. The browser forgets which notice it has shown

Source: `web/src/auth/steps/account.ts:8` to `:17`.

0.19: "A reset or a wait that this browser has not shown yet opens Sign-in and security in place of the page that was asked for, once. It remembers the time of the newest notice it has shown for the account, and signing out must not make it forget."

The memory is a `Map` in the module. It is empty after every load of the page. The server keeps `wrong_codes` for 30 days. So for 30 days each sign-in in a new tab or after a reload opens Sign-in and security in place of the page that was asked for. A notice that comes every time is a notice that people learn to skip.

Wanted: the time is kept in the browser's local storage, one entry for each account id. It is a time and nothing else. Question 50 (b) still asks the server to keep it.

### N3. A sign-in-again dialog can leave the page

Source: `web/src/auth/steps/Recent.tsx:42` to `:48`.

After a sign-in inside a dialog, `finish()` goes to `/account/security` when a notice is new or a recovery code was used. The dialog stands over an open decision: a moderation decision with its note, the review of N1, a change in the account. Section 15.23 keeps that decision: "The note, the notice and the typed confirmation are kept. After the sign-in the decision is not sent again by itself: the person presses the confirming button." Going to another page drops it. With N2, the first sign-in-again of every loaded page does this while a notice is set.

Wanted: a sign-in-again dialog closes onto the page it was opened from, always. The notice waits on Sign-in and security and opens that page after the next sign-in from the sign-in screen. Where a recovery code was used inside the dialog, a toast says so. The words are a line for 0.20.

## Should fix

### N4. The confirmation of a removal names the wrong sessions

Files: `app-remove-last-*`, `passkey-remove-*`, `passkey-remove-other-*`, `passkey-remove-refused-*`. Source: `web/src/account/security/Methods.tsx:356`.

"Other sessions that you opened with it are signed out." is the sentence of 0.19, and the server now also ends sessions that added the method. Proposed for 0.20, for the app and for a passkey: "Other sessions that used it or added it are signed out."

### N5. The line of "Required by" stands twice

Files: `security-required-*`. Source: `Methods.tsx:188` and `:231`.

"Acme requires two-step sign-in. You cannot turn it off while you are a member." stands under the group's sentence and again under the row "Authenticator app", about 100 px lower. Section 15.31 asks for one line: "one line names every such organization… The control stays, disabled, with that line as its reason." 0.19 then says the reason "stands under the row", which reads like a second copy. That is my wording and 0.20 will fix it.

Wanted: the sentence shows once, under the group's sentence. The disabled "Remove" of the last method is described by that line and repeats nothing.

### N6. The other ways to sign in stand in two places inside the dialogs

Files: `security-second*`, `expired-second-*`, `org-second-*`, `people-second*`, against `security-recent-*`, `expired-after-removal-*`, `org-recent-*`, `people-recent-*`.

- In the password step "Use a passkey" stands under the field and above the buttons. In the second step "Use a passkey" and "Use a recovery code" stand under the buttons. In "Use your passkey" the order is title, buttons, links.
- The links are centred and about 48 px apart, which is the stage's rhythm. A dialog is left-aligned and tighter, so they float.
- In the account's and the organization's dialog, "Sign in again" has a close button and the second step has none.

Wanted, one order for every step of the dialog: title, sentence, field, the links, then the buttons last. The links are left-aligned with the field, in one row that may wrap, with the dialog's own gap. Where the first step has a close button, it stays through all steps.

### N7. "Leave organization" does not read as a link

Files: `blocked-*`, `blocked-provider-*`. Source: `web/src/organization/Blocked.tsx:63` to `:70`.

"Switch organization" is an underlined link in the accent colour. "Leave organization" beside it is grey semibold text with no underline, made from a button with an inline colour. The two look like different kinds of thing, and at 390 the second drops to its own line and reads like a label. 0.19 asks for `text-secondary` and means the colour only.

Wanted: the same link as its neighbour, underline included, in `text-secondary`, from the kit and without an inline style.

### N8. A passkey's reason is squeezed into the name column

Files: `security-limited`, `security-notices` and `passkey-only` at 1440, 1024 and 768, both themes.

"Made for another address of this instance. Remove it and add a new one." and "This is your only way to sign in. Add another one first." wrap into three or four lines inside the column "Name", which is about 160 px wide, while the row has free width beside it. At 390 the same text has the full width and reads well.

Wanted: the reason runs under the row at the row's width, as a second line of the row.

## Nits

### N9. Dialog titles break inside "two-step" and "sign-in"

Files: `org-stop-390-*` (`Stop requiring two- / step sign-in for "Acme"?`), `org-review-390-*`, `people-confirm-390-*` and `people-last-method-390-*` ("Reset two-step sign- / in for jon@example.org?"). A title may break between words and never inside these two.

### N10. "Enter your code" over a page with no field

Files: `second-help-*`, `second-none-*`. The page says "Only the operator of localhost:4193 can reset your sign-in. Write to them." and keeps the heading of the step before. Proposed for 0.20: "Ask the operator".

### N11. Three looks for one kind of answer

Files: `passkey-cancelled-*` and `passkey-exists-*` (small red text), `passkey-timeout-*` (body text in the primary colour, then small text), `passkey-unavailable-*` (the server's sentence in red under a caution callout about the same fact). A passkey that was not added is one kind of answer. One look: the small error line, with the second sentence of the timeout in `text-secondary` under it.

### N12. The loading state is not the page's shape

Files: `two-step-loading-*`. Four tall blocks stand where three short groups will be, and at 390 they run past the window. The skeleton should have the rows of the groups it stands for.

### N13. After a stopped set-up, focus is on the close button

Files: `setup-stopped-*`, `replace-stopped-*`. The tooltip "Close" is open in every file I opened, so focus is on the close button. It belongs on "Start again", which is the one thing to do there.

### N14. Small things in the review dialog

Files: `org-provider-*`, `org-many-*`, `org-owner-off-*`.

- The paragraph about providers is small and muted, above lines in body size. It is the part that surprises people, so it should not be the quietest. Body size, `text-secondary` at most.
- "and 4 more" is centred under a left-aligned list.
- In `org-owner-off` the reason "Set up two-step sign-in for your own account first." is parted from the disabled button by the paragraph about providers. A reason stands next to its control.

### N15. The refusal of People for a person without a project

Files: `people-denied-*`. The page has no shell at all, and its one button reads "Back to project" for an account that has no project. `denied` in the sign-on folder shows the same refusal inside the person's shell. Here the button should name where it goes, for example "Back to Parcel".

### N16. The passkey button greys alone

Files: `provider-pending-*` in the sign-on folder. While "Continue with Dex" is busy, "Sign in with a passkey" takes the disabled look and "Sign in" above it keeps its full look. Both wait or neither does.

## Notes

### N17. What no file shows

- **The film.** Section 17.1 asks for "the stage film … through password, second step and workspace", at 60 frames per second on desktop and phone. Neither folder holds a film. The stills do not show how the stage moves from the password to the second step, so that motion is not reviewed.
- **The wrong-codes notice that names a provider.** "They had already signed in at Keycloak." and "…entered your password or signed in at Keycloak." have no file. `security-reset-provider` shows the fallback "your provider", because its account has neither a password nor a connected provider.
- **A known browser without an address.** `security-limited` shows an unknown browser and no address together. Neither is shown alone.
- **`409` `two_step_required_by_organization` inside the removal dialog.** `passkey-remove-refused` shows `last_sign_in_method` only.

### N18. What is masked

The recovery codes, the QR code and the set-up key are grey blocks, on purpose. I could not see the form of a code, how a code wraps at 320, or the QR code on its white square in a dark theme. I read them in the source: `.scan img` has a white background, and the list of codes is two columns that fall to one on a narrow window. The sheet itself is right at all three widths: ten rows, "Copy codes", "Download as .txt", the checkbox, and "Done" disabled until it is ticked.

### N19. A broken wordmark in one offline file

File: `security-offline-1440-dark` in the sign-on folder. The wordmark in the sidebar is a broken image with its alt text. The light file and the other offline states are whole. It looks like the dark wordmark was asked for after the connection was cut. I did not verify that. If so, a change of theme while offline breaks the wordmark for real people too, and it is worth one check.

### N20. The browser's own box guards the codes sheet

Source: `web/src/account/security/Codes.tsx`. Leaving the sheet before the codes are stored asks through the browser's own confirm box. It cannot be captured and does not look like Parcel. The guard itself is right. A kit dialog can wait until someone meets it.

## What holds

- **The second step on the stage**, with each method, a wrong code, the wait with its two links kept and "Continue" disabled, the recovery code, a refused passkey, a stopped sign-in, a disabled account and a second tab. `account-switched` shows the toast "You are now signed in as mira@example.org."
- **Sign-in and security.** Both notices in the fixed order, with the address in `code` and "an unknown browser" where the device is not recognised. `security-none` in the danger look with "None left" and the operator's line. Set-up and replace with their stopped states. The menu "Replace" and "Remove". Results with one and with three ended sessions. "Name this passkey" with "Skip", and "Rename passkey". Typographic quotes in every title that names a thing.
- **The organization.** The page before and after, the review with one and three members, both wordings about providers, the owner who must set it up first, the member who cannot change it, the stale review, stopping, the shut-out state with its sentence about the provider, leaving and its refusal, "Set-up needed" in the switcher and the chooser, and "On" and "Shut out" in Members.
- **People.** Every state of section 15.38, inside the instance scope with its bar and ink buttons, and the sign-in-again dialog over the confirmation.
- **"Sign-in time".** `edit`, `provider-reported` and `provider-unreported` have the label, the status and the sentence of 0.19 word for word, under "Redirect address", with `auth_time` in `code`. The fact is absent from the forms that create a provider, as asked.
- **The sign-on pages.** No regression in the 76 states. The account page now carries the groups "Two-step sign-in" and "Passkeys" above "Sign-in providers", and the sign-in screen has "Sign in with a passkey".
- **Themes.** Dark grounds are tinted and layered throughout. No black surface, no loose colour.

## DESIGN.md

**It needs a 0.20.** These lines:

1. **Section 15.32.** The numbers of the review and of the page are `total` and `using`. The names are the server's first ten. "and 4 more" and "All 14 in Members" open Members with the filter on (N1).
2. **Section 15.31, after the sign-in.** The time of the newest notice shown is kept in the browser's storage for each account. A sign-in-again dialog never opens another page. A recovery code used inside a dialog is told with a toast, and the words of that toast (N2, N3).
3. **Section 15.31, Remove.** "Other sessions that used it or added it are signed out." (N4).
4. **Section 15.31, Required by.** The line shows once and describes the disabled control (N5).
5. **Section 15.23.** The order inside the dialog: title, sentence, field, links, buttons. The links are left-aligned in one row, and the close button stays through all steps (N6).
6. **Section 15.23, the expired session.** "Your session ended. Sign in to continue."
7. **Section 15.23, a passkey instead.** While the session is alive, the interface knows the account's passkeys, so "Use a passkey" shows only where the account has one that can be used. After an expired session it cannot know and shows the link wherever the sign-in screen does. The build offers the link to every account with a password, as 0.19 asks.
8. **Section 15.32, Leaving.** The link has the underline of its neighbour (N7).
9. **Section 15.31, passkeys.** A row's reason runs under the row at its full width (N8).
10. **Small ones.** Titles do not break inside "two-step" or "sign-in" (N9), and the heading "Ask the operator" (N10).

I have not edited DESIGN.md. Say the word and I write 0.20.

## Summary

CHANGES. One must-fix: the review that shuts members out counts them from a list of ten (N1). Two faults of behaviour to fix with it: the notice memory that does not last (N2) and the dialog that leaves the page (N3). Five should-fixes and eight nits wait on DESIGN.md 0.20. The three behaviours that changed after 0.19 fit the copy, apart from two sentences about ended sessions. The sign-on pages hold, and "Sign-in time" is as briefed.
