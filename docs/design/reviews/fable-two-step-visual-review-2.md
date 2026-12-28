# Two-step sign-in and passkeys, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 28 Dec 2026. For GitHub issue #24, two-step sign-in and passkeys. Against `docs/design/DESIGN.md` 0.20: sections 7.3, 13, 15.1, 15.23, 15.31, 15.32 and the capture list of 17.1. DESIGN.md 0.21 is not built yet and is left out of this review.

Reviewed: branch `feat/sign-on-web` at `1fe06d1`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, on backend `1ec1b5a`. The captures are in that worktree, in `docs/design/reviews/screens/phase2-two-step/` and `docs/design/reviews/screens/phase2-signon/`, taken between 00:33 and 00:48 on 28 Dec 2026. While I worked, the branch moved to `de7ee27` and files under `web/src/account/security/` were being edited. I read the source with `git show 1fe06d1`. No capture changed after 00:48.

## Verdict

**APPROVED.**

All twenty findings of review 1 are closed. The four states that were missing are there. The stage film is there and shows what the brief asks. Nothing regressed in either folder. Five small things are left, and none of them stops the merge. They can come with the 0.21 work, and its delta review can check them.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 1 | N21 |
| Nits | 2 | N22, N23 |
| Captures to retake | 2 | N24, N25 |
| Notes | 5 | N26 to N30 |

**What the approval covers.** The interface at `1fe06d1` against 0.20, from the captures and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**What it does not cover.** DESIGN.md 0.21. The leave dialog of the codes sheet as a whole picture, because the mask covers it in every file (N24): I approve it from its source and from the one file where it is nearly whole. The server and the contract, which I read only where a sentence on screen depends on them.

## What was reviewed

Two-step: 1,205 files, which are 1,197 stills and 8 films. 130 states, each at 1440, 1024, 768 and 390 in light and dark. 32 of them also at 320 in both themes, and 31 also at 1440 by 900 in light and at 200 % zoom (720 by 450) in both themes. Sign-on: 663 stills. 76 states at the same eight sizes, and 11 of them with the same three variants. Together 1,860 stills and 8 films.

Twelve states are new: `app-remove-required`, `codes-leave`, `example-recovery`, `example-setup`, `members-all-without`, `notice-seen`, `org-many-page`, `org-recovery-toast`, `recent-with-passkey`, `security-wrong-mixed`, `security-wrong-no-address` and `security-wrong-provider`. No state of review 1 is gone.

| Pass | Files | How |
| --- | --- | --- |
| Comparison with review 1 | The 118 and 76 states of review 1, at 390 and 1440 in both themes, 768 dark and 1024 light | I rebuilt the sheets of review 1 from the new files and compared them tile by tile |
| Changed and new states | 72 states | Each at 390 light in full size, and on sheets at 390 dark and 1440 dark |
| Stage | The eight second-step states | Also at 768 dark and 1024 light |
| Variants | Every 320, 1440 by 900 and zoom file of two-step, except `setup-app` at 1440 by 900. The 320 light and zoom light files of sign-on | On sheets. The other variant files of sign-on were not opened |
| Films | All eight | Frame strips of the two changes of step and of the hand-over to the workspace, at 390 and at 1440 |
| Source | `web/src/auth/`, `web/src/account/security/`, `web/src/organization/Requirement.tsx`, `web/src/shell/App.tsx` | Read at `1fe06d1`, for N2, N3, N20 and N21 |

**The comparison.** Two-step: 46 of the 118 old states are the same picture at all six sizes. About 25 more differ by fewer than 100 pixels, which are dates, ports and relative times. Every other difference is one of the fixes below. Sign-on: 59 of 76 are the same picture. The differences that mean something are in `provider-pending` (N16), `recent-password` (N6), `workspace-expired-provider` (the new sentence of section 13) and `security-offline` (N19).

## The findings of review 1

| Finding | State | Where it shows |
| --- | --- | --- |
| N1. The review counts from a list cut at ten | Closed | `org-many`: "8 of 22 members use it already.", "14 members do not.", ten names, "and 4 more". `org-many-page`: 14 in the heading and "All 14 in Members". `members-all-without`: Members with the filter on. `Requirement.tsx` takes the number from `total` and `using` |
| N2. The browser forgets which notice it has shown | Closed | `account.ts`: the page opens while `notice_pending` is true, and no memory is kept in the browser. `Events.tsx` marks the notices as shown when a callout is drawn. `notice-seen` shows the page that was asked for after the next sign-in |
| N3. A sign-in-again dialog can leave the page | Closed | `org-recovery-toast`: the review stays open, and a toast says "You signed in with a recovery code. 9 of 10 are left." `Recent.tsx` no longer opens another page |
| N4. The removal names the wrong sessions | Closed | "Other sessions that used it or added it are signed out." in `app-remove-last`, `passkey-remove` and `passkey-remove-other` |
| N5. "Required by" stands twice | Closed | `security-required`: the line stands once |
| N6. The other ways stand in two places | Closed | Title, sentence, field, links, buttons. The links are in one row at the left, and the close button is in both steps. `security-recent` has no "Use a passkey", and `recent-with-passkey` has it |
| N7. "Leave organization" does not read as a link | Closed | `blocked`, `blocked-provider`: a kit link with its underline |
| N8. A passkey's reason is squeezed into a column | Closed | `security-limited`, `passkey-only`, `security-notices`: the reason stands under the whole row |
| N9. Titles break inside "two-step" and "sign-in" | Closed | `org-stop`, `people-confirm`, `people-last-method` at 390, and `org-many`, `org-review` at 320: every break is at a space |
| N10. "Enter your code" over a page with no field | Closed | `second-help`, `second-none`: "Ask the operator" |
| N11. Three looks for one kind of answer | Closed | `passkey-cancelled`, `passkey-exists`, `passkey-timeout`, `passkey-unavailable`: one small red line, and the second sentence of the timeout in the secondary colour. See N27 for the words of the last one |
| N12. The loading state is not the page's shape | Closed | `two-step-loading`: three short groups |
| N13. Focus is on the close button | Closed | `setup-stopped`, `replace-stopped`: the focus ring is on "Start again" |
| N14. Small things in the review dialog | Closed | The paragraph about providers is in body size, "and 4 more" is at the left, and in `org-owner-off` the reason stands under its button |
| N15. "Back to project" without a project | Closed | `people-denied`: "Back to Parcel" |
| N16. The passkey button greys alone | Closed | `provider-pending`: "Sign in" and "Sign in with a passkey" wait together |
| N17. What no file shows | Closed | See the next section |
| N18. What is masked | Closed | `example-recovery` and `example-setup` show demo values without a mask |
| N19. A broken wordmark in one offline file | Closed | `security-offline-1440-dark`: the wordmark is whole |
| N20. The browser's own box guards the codes sheet | Closed in the source | `Codes.tsx:40` to `:50`: a kit dialog, "Leave without storing these recovery codes?", "You won't be able to see them again.", "Cancel" with the focus, and "Leave". The capture is spoiled (N24) |

## The four states and the film

- **The wrong-codes notice that names a provider.** `security-wrong-provider`: "They had already signed in at Keycloak." and "check your account at Keycloak." `security-wrong-mixed` shows the notice for an account with a password and a provider.
- **A known browser without an address.** `security-wrong-no-address`: "from Firefox on Linux." and no address.
- **`409` `two_step_required_by_organization` in the removal.** `app-remove-required`: the confirmation stays open and shows the server's sentence, "You cannot turn two-step sign-in off while you are a member of an organization that requires it: Acme."
- **What was masked.** `example-recovery`: ten codes in code font, two columns of five from 720 up and one column at 390 and 320, and no code breaks. `example-setup`: the QR code on its white square in the dark dialog, and the key in code font, on two lines at 320.

**The film.** Eight files: `stage-desktop-1440`, `stage-tablet-1024`, `stage-tablet-768` and `stage-phone-390`, each in light and dark. Each is H.264 at 60 frames per second in the size of its window, between 334 and 393 frames long, which is 5.6 to 6.6 seconds. Section 17.1 asks for desktop and phone, so the two tablet sizes are more than was asked.

Each film runs through the password, the second step and the workspace:

1. "Sign in to Parcel". The stage button goes pending and keeps its width.
2. A stage with the heading "Signing in" and nothing under the address (N23, N26).
3. "Enter your code". The form fades in under the heading.
4. "Signing in" again.
5. The workspace, with a cut.

The mark, the heading line and the address stay in one place through steps 1 to 4, at every size and in both themes. That is what section 15.1 asks: "It is the next step on the same stage. The heading changes and the mark stays." At 1440 the film and the still `second-app-1440` have the column in the same place.

## Should fix

### N21. The second step keeps the position of another window size

Files: `second-app`, `second-wrong`, `second-recovery`, `second-recovery-wrong` and `second-help` at 1024, 768, 390, 320 and at 200 % zoom. Source: `web/src/auth/Stage.tsx:201` to `:205`, `web/src/auth/Stage.module.css:40`.

When the sign-in form is sent, the page measures where the column stands, in pixels, and the second step takes that distance as its top margin, up to a quarter of the window's height. That is what keeps the mark still in the film. The measure is taken once. If the window changes size before the code is entered, the column keeps a distance that belongs to the old size.

The capture run signs in once at 1440 and then changes the size, so these five states show that case and not what a person sees who signs in at that width:

| Size | The still against the film |
| --- | --- |
| 1440 | The same place |
| 1024 | About 17 px lower |
| 768 | About 16 px higher |
| 390 | About 110 px lower: the mark is at about 343 px, and at about 230 px in the film |
| 320 | No film. The mark is at about 333 px in `second-app` and at about 196 px in `second-choices` |

At 390 "Cancel" ends about 30 px above the bottom edge in the still. At 200 % zoom, `second-app` has "Continue" cut by the lower edge of the window, while `second-choices`, which has no such distance, shows the button and a link.

Nothing is lost, because the page scrolls. It is a small fault for a person who turns a phone or changes the window between the two steps. It is a larger fault of the evidence: at every width but 1440, five stills show a position that a sign-in at that width does not give.

Want:

- The distance does not outlive a change of the window's size. It is dropped or measured again.
- The five states are captured after a sign-in at each width, so the stills and the film agree.

`second-choices`, `second-none` and `second-rate` are opened without a sign-in, so they have no such distance and stand in the middle. That is right for a page that was loaded again. It is why two files with the same content, `second-help` and `second-none`, stand at different heights. A line in the capture notes would save the next reader the question.

## Nits

### N22. The number in a heading breaks at 320

Files: `org-provider-320-light`, `org-provider-320-dark`. The heading "Members without two-step sign-in" takes two lines, and the count beside it breaks into "1" over "4". At 390 and wider it is whole. A number never breaks.

### N23. "Signing in" stands for a quarter of a second between the two steps

Files: the eight films. Between the password and the second step, the heading reads "Signing in" for about a quarter of a second, and then "Enter your code". The heading changes twice inside half a second, and section 15.1 asks for one change: "The heading changes and the mark stays." The form can stay with its pending button, which is how the kit waits (section 11.1), until the second step is ready. Before the workspace, the "Signing in" stage is right (N26).

## Captures to retake

### N24. The mask covers the leave dialog

Files: `codes-leave-*`, thirteen files, of which I opened eleven. The capture masks the recovery codes, and the mask is drawn over the dialog that lies above them. At 390 and 320 its bars cut through the title. At 768, 1024 and 1440 the dialog cannot be read at all. `codes-leave-zoom-200-light` is the best one: the body, "Cancel" and "Leave" are whole, and two bars touch the title.

Want: the state captured over the demo codes of `example-recovery`, which need no mask.

### N25. Five variant files do not show their state

Files: `org-second-1440-compact-light`, `org-second-zoom-200-light`, `security-second-1440-compact-light`, `security-second-zoom-200-light`, `security-second-zoom-200-dark`. Each shows the page or the review dialog without the dialog "Enter your code". `org-second-zoom-200-dark` and all files at the four main widths and at 320 show it. I take it for a slip of timing in the capture run and did not verify that.

The code that took the variants is not in the branch. `web/tests/sharing/captures/capture.mjs:177` adds 320 for four states only, and no test in the worktree names a file `compact` or `zoom`. The folder holds 32 states at 320 and the two other variants. The run that made them should be in the branch, so the files can be taken again.

## Notes

### N26. The "Signing in" stage is not briefed

Source: `web/src/shell/App.tsx:28` to `:38` and `:206`. While the session and the list of projects are read after a sign-in, the stage stays, with the heading "Signing in" and the address. It takes the place of the general loading state on the way from the stage into the workspace. I think it is right: the mark does not move, and nothing else is drawn between the stage and the workspace. DESIGN.md does not know it yet.

### N27. The server's sentence about passkeys speaks to the operator

Files: `passkey-unavailable-*`. Source: `web/src/account/security/Passkeys.tsx:41`. The built page answers N11 by showing the server's sentence alone: "Passkeys need https and a host name in the address of this instance." The callout of 0.19, "Passkeys do not work on storage.acme.dev at the moment. Only its operator can change that.", is hidden while that sentence stands, so the fact is said once. 0.19 asks for the server's sentence here, so the build is right. The sentence itself tells a member nothing they can do, and the callout does. `security-none` still shows the callout. A choice for the next version of the brief.

### N28. The reason in the providers table is still inside a column

Files: `security-wrong-provider`, `security-wrong-mixed` at 1440 and 768. "This is your only way to sign in. Add a password first." stands inside the column "Signed in there as". 0.20 moved the reason under the whole row for passkeys only, and the same rule fits here.

### N29. Toasts stand at the bottom centre on a light ground

Files: `org-recovery-toast`, and `account-switched` and `org-left`, which review 1 passed. Section 11.10 asks for the bottom right on a desktop, on `bg-inverse`. Every toast in both folders is at the bottom centre on a light surface. It is older than this work and the same everywhere. One new behaviour is good: on a phone the toast moves to the top while a sheet is open, so it does not cover the buttons of the sheet.

### N30. Small things seen on the way

- `app-remove-required` shows a request id with a copy button under the server's sentence. `passkey-remove-refused` shows none, because its answer is a test answer without one. The id does no harm. At 320 it takes two lines.
- `org-recent` still has the callout "Not saved. The members changed while this dialog was open." under the sign-in dialog. It is left over from the step before in the capture run, as in review 1.
- The key and token sheet, `web/src/access/Keys.tsx:73`, still asks through the browser's own confirm box. It is another feature and outside this review. N20 fixed the codes sheet only.
- `people-denied` has no shell around it, as in review 1.
- In the phone film the Overview page moves "Recent activity" up by about 90 px when "Set up this project" arrives. It is the Overview page and outside this review.

## What holds

- **The second step on the stage.** Every method, a wrong code, the wait, the recovery code and its refusal, "Ask the operator", in both themes, and now in motion.
- **Sign in again.** One order in every dialog: title, sentence, field, the other ways in a row, buttons. After the session ended: "Your session ended. Sign in to continue." with "Go to sign-in" beside the primary button.
- **Sign-in and security.** The notices in all their forms, alone and together. The removal with its true sentence about sessions and with both refusals of the server. The codes sheet and the set-up dialog with real-looking values in both themes.
- **The organization.** True numbers at 22 members, the list of ten, the link to Members with the filter on, and the review that stays open through a recovery code.
- **Narrow and zoomed windows.** At 320 and at 200 % zoom the sheets, the dialogs and the long sentences hold. "two-step" and "sign-in" never break. The review dialog scrolls its list and keeps its buttons in view.
- **The sign-on pages.** No regression in 76 states, and the four changes are the ones that were asked for.
- **Themes.** Dark grounds are tinted and layered. No black surface and no loose colour.

## DESIGN.md

It needs no new version for this review. These lines can go into the next one that is written:

1. **Section 15.1.** The "Signing in" stage: when it stands, and that it does not stand between the password and the second step (N23, N26).
2. **Section 15.1.** The position of the second step after the window changed size (N21).
3. **Section 15.31.** The words of the leave dialog of the codes sheet. The build has "Leave without storing these recovery codes?" and "You won't be able to see them again.", and the sheet itself says "They cannot be shown again." One wording for both (N24).
4. **Section 15.31.** Passkeys that stopped working: the callout or the server's sentence (N27).
5. **Section 15.31.** The reason under the whole row in the providers table too (N28).
6. **Section 11.10.** Where a toast stands and on which ground, as built or as written (N29).

## Summary

Approved against 0.20. N1 to N20 are closed, the four missing states and the film are there, and nothing regressed. One thing should be fixed with the 0.21 work: the second step keeps a position from another window size, and five stills at four widths show that position (N21). Two nits: a number that breaks at 320 (N22) and a heading that flashes between the two steps (N23). Two sets of captures should be taken again: the leave dialog under its mask (N24) and five variant files without their dialog (N25).

## Delta 1: DESIGN.md 0.21 and the fixes of N21 to N25

Date: 28 Dec 2026. Reviewed: branch `feat/sign-on-web` at `b80d5b2`, on backend `d61627a`. `6fbc143` builds 0.21, and `b80d5b2` fixes N21 to N25 and adds the capture run. Against `docs/design/DESIGN.md` 0.21 as committed in `28e52fe`, section 15.31 and its capture list in 17.1.

### Verdict

**APPROVED.**

0.21 is built word for word. N21 to N25 are closed, and the two sets of captures were taken again and are whole. Nothing regressed. No finding is left to fix. Two notes, N31 and N32, ask for nothing.

It is the design review only, as above.

### What was reviewed

Two-step: 1,284 files, which are 1,276 stills and 8 films, in 138 states. 306 stills are new or taken again, in 32 states, between 01:21 and 01:26, and all 8 films are new. The other 970 stills are the files of review 2. The sign-on folder has its 663 files of review 2, and none changed.

Eight states are new: `app-removed-provider`, `passkey-removed-one`, `passkey-removed-provider`, `security-reset-returned`, `sessions-failed`, `sessions-none`, `sessions-pending` and `sessions-three`.

| Pass | Files | How |
| --- | --- | --- |
| The result of a removal | Ten states: the five results, the four states of the button, and the returned notice | Each at 390 light in full size, on sheets at 1440 in both themes, and the callout cut out at 1024 light and 768 dark |
| The notices | `security-notices`, `security-reset`, `security-reset-provider`, `security-reset-returned`, the three `security-wrong-*`, `notice-seen` | At 390, light or dark |
| N21 to N25 | `second-app`, `second-wrong`, `second-recovery`, `second-recovery-wrong`, `second-help`, `org-provider`, `codes-leave`, `org-second`, `security-second` | The mark measured in stills and films. All thirteen files of `codes-leave`. The variant files of the other states |
| Films | All eight | The row of the mark in every third frame of each film. Every frame of the 390 light film split by heading, and the frames around each change at 390 and 1440 by eye |
| Source | `web/src/account/security/Events.tsx`, `Methods.tsx`, `Security.tsx`, `description.ts`, `web/src/auth/Stage.tsx`, `web/src/auth/providers/attempt.ts`, `web/src/shell/App.tsx`, `web/src/organization/Requirement.tsx`, and the contract | `git diff 1fe06d1 b80d5b2` |

### 0.21

| Asked | State | Where it shows |
| --- | --- | --- |
| The result never lets 0 read as "nobody else was signed in" | Built | `app-removed`, `passkey-removed-provider`, `app-removed-provider`: "Other sessions may still be signed in." stands alone. `passkey-removed`, `passkey-removed-one`: "1 other session was signed out. Others may still be signed in." |
| The second line names the method | Built | "If you did not add this passkey yourself, sign them out." and "If you did not add this authenticator app yourself, sign them out." |
| The advice line, only where it applies | Built | See the table below |
| "Sign out all other sessions" | Built | A secondary button at the right of the sentences, under them at 390. One request, `DELETE /me/sessions`, and no dialog before or over it. The contract asks for a session and nothing more |
| While it works | Built | `sessions-pending`: the spinner stands in place of the icon, and the button keeps its width |
| Success | Built | `sessions-three`: "3 other sessions were signed out." The button and the first two lines are gone, and the last line takes the condition: "If you did not add this authenticator app yourself, change your password." |
| Success with 0 | Built | `sessions-none`: "No other session was signed in." |
| Failure | Built | `sessions-failed`: "The other sessions were not signed out. Try again." in the error colour under the button, which stays |
| In the result alone | Built | `app-remove-last`, `passkey-remove`, `passkey-remove-other`: the confirmation has its sentence of 0.20 and no second act |
| Both notices together | Built | `security-notices`, `security-reset-provider`: the reset first, then the wrong codes, each in its own callout |
| The reset notice comes back | Built | `security-reset-returned`: two-step sign-in was turned off again, and the callout stands with its date, "On 28 Dec 2026, 06:22 UTC", under the result of the removal. `security-resumed` shows the page without it while two-step sign-in is on |
| `through`, as the server gave it | Built, in the source | `description.ts:3` to `:9` picks the later of the two times and returns the string unchanged. `Events.tsx:23` to `:27` sends it. A page without a notice sends nothing |

The advice line in each case:

| File | Password | Two-step sign-in after the removal | Third line |
| --- | --- | --- | --- |
| `passkey-removed-one` | Yes | On | "Then change your password and create new recovery codes." |
| `passkey-removed`, `app-removed` | Yes | Off | "Then change your password." |
| `app-removed-provider` | No | On | "Then create new recovery codes." |
| `passkey-removed-provider` | No | Off | Absent |

Every sentence is the one of section 15.31. The titles are "Passkey "Travel key" removed", "Authenticator app removed" and "Two-step sign-in is off." The ten states hold at 1440, 1024, 768 and 390 in both themes. Section 17.1 asks for nine captures of 0.21, and all nine are there.

### N21 to N25

| Finding | State | Where it shows |
| --- | --- | --- |
| N21. The second step keeps the position of another window size | Closed | `App.tsx:76` to `:79` drops the distance when the window changes size. The five states are now captured after a sign-in at each size. The mark's top row is the same in still and film at every size and in both themes: 234 at 1440, 204 at 1024, 266 at 768, 210 at 390. At 390 it is 210 in all five states and 212 in `second-choices`, and at 200 % zoom 113 in both |
| N22. The number in a heading breaks at 320 | Closed | `org-provider-320-light`, `-dark`: the heading takes two lines and "14" is whole |
| N23. "Signing in" between the two steps | Closed | In the films the form waits with its pending button, and the next heading is "Enter your code". "Signing in" stands only before the workspace, for about 0.6 seconds. The capture run now fails if that heading shows between the steps, or if the mark moves by more than a pixel (`web/tests/auth/steps/fixture.mjs:104` to `:121`) |
| N24. The mask covers the leave dialog | Closed | All thirteen files of `codes-leave` show the dialog whole, over a sheet whose codes are hidden: title, sentence, "Cancel" and "Leave", in both themes, as a sheet at 390 and 320. N20 is now closed in the captures too |
| N25. Five variant files without their dialog | Closed | `org-second` and `security-second` show "Enter your code" in every variant file. The run that takes the variants is in the branch, `web/tests/sharing/captures/capture.mjs` and `web/tests/auth/run.mjs` |

One correction to review 2: the capture run shows that `1440-compact` is the compact density at 1440 by 900. Review 2 named that variant by its size only.

### The sweep

- **What was taken again.** 24 states of review 2 have new files. Apart from the fixes they show what they showed: the confirmations of a removal, both refusals, the three forms of the wrong-codes notice, the reset notices, the sign-in-again dialog after a session ended, and the second step in a dialog.
- **What was not.** 970 stills and the sign-on folder are the files of review 2, so they show the build at `1fe06d1`. For them the sweep is the source: between the two commits `web/src` changes in nine files. One holds the types of the contract, and each change in the other eight is one of the items above. A result that is a plain sentence, such as "Two-step sign-in is on.", takes the same path as before in `Security.tsx:74` to `:78`.
- **The films.** The mark holds one row through the whole stage in all eight.

### Notes

#### N31. The heading is lighter for four frames

Files: `stage-phone-390-light` frames 87 to 90, `stage-desktop-1440-light` frames 105 to 108. About a sixth of a second after "Enter your code" appears, the heading and the address are drawn in a lighter tone for four frames, which is 67 milliseconds, and then return. It cannot be seen at speed. I could not tell whether the page or the recording does it, and I did not look for it in the other six films.

#### N32. A pointer rests on a link in two files

Files: `second-app-390-light`, `second-app-390-dark`. "Use a recovery code" is underlined, because the pointer of the capture run stayed where "Sign in" was pressed and the link now stands there. The same state at 320 and the four other states at 390 have no underline. It is the capture and no fault of the page.

### DESIGN.md

No new version is needed for this delta. The six lines listed above still wait for the next one. The first two are built now: the "Signing in" stage stands only before the workspace, and the distance is dropped when the window changes size. The brief should say both as rules.

### Summary

Approved against 0.21. The result of a removal says what 0.21 asks in every case, with the advice line under its two conditions, and "Sign out all other sessions" works, waits, succeeds, reports 0 truthfully and fails as written. Both notices stand together, and the reset notice returns. N21 to N25 are closed, with the leave dialog and the second-step dialogs now whole in every file. Nothing regressed.
