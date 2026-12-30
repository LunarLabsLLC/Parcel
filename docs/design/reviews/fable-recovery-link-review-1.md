# Recovery link, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #61, the recovery link. Against `docs/design/DESIGN.md` 0.33 (`7cb695c`), section 15.39 and the capture list of 17.1.

Reviewed: branch `feat/recovery-link-web` at `293e556`, "fix(web): distinguish recovery links from two-step resets". The captures are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-recovery-link/` (the first build) and `phase2-recovery-link-s2/` (the notice and the password form of the second build, which replace the first build's captures of those states).

## Verdict

**CHANGES.** Ten things to fix, none of them a redesign. Each has its file and its fix below.

The page does what section 15.39 asks. The sentences of the section are on screen word for word, in every state that I read. The two dialogs say what the link does before anything is pressed, the link is shown once, the recovery page names no account, and no state says "Not sent" for a password that may be set. Light and dark hold in every state, and I found no fault that belongs to a tablet width alone.

What keeps it from approval is finish on the surfaces a person meets first: the hidden link breaks into two lines, a button has gaps between its words, two terms break at their hyphens, and the stage moves three times where the brief says that nothing moves.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 10 | N1 to N10 |
| Nits | 2 | N11, N12 |
| Shared control, not a condition | 1 | N13 |
| Captures | 1 | N14 |

**What a re-check needs.** New captures of the states that N1 to N10 name, at 1440, 768 and 390 in light and dark, and the two films of N14. I do not need the other states again.

**What this covers.** The design review alone, from the captures, the two recordings and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

580 files: 44 states at six sizes in two themes in the first folder, four states at six sizes in two themes in `-s2`, and two recordings in each. The sizes are 1440 by 960, 1024 by 900, 768 by 1024, 390 by 844, 320 by 780 and 200% zoom (720 by 450).

| Pass | Files | How |
| --- | --- | --- |
| People, the fact and the actions | `people-none`, `people-waiting`, `people-self`, `disabled`, `revoked`, `revoke-missing`, `person-gone`, `people-denied`: 15 files | Full size |
| The dialogs and the sheet | `create-link`, `replace-link`, `creating-link`, `link-hidden`, `link-shown`, `link-leave`, `revoke-link`, `disabled-refused`, `provider-only`, `passkey-only`, `people-recent`, `create-limited`, `create-unanswered`, `create-already-issued`, `sheet-offline`, `sheet-session-ended`: 28 files | Full size |
| The recovery page | All 17 states, `offline` among them: 31 files | Full size |
| Sign-in and security, second build | All four states of `-s2`: 7 files | Full size |
| The recordings | Both films of `-s2`, 272 and 276 frames | One sheet of each at two frames a second, and two sheets of the desktop film at all 25 frames a second: the first second, and the second around "Set password" |
| Copy | `Recover.tsx`, `Recovery.tsx`, `People.tsx`, `Events.tsx`, `Security.tsx`, `Stage.tsx` at `293e556` | Read against section 15.39, sentence by sentence |
| Contrast | Nine pairs of text and ground in light and dark | Computed from `packages/tokens/tokens.css` |

81 of the 576 stills, and every state at least once, the three security states in their `-s2` captures. 48 of them are tablet captures: 20 at 1024 and 28 at 768.

**Limits of this pass.** The workstation was short of memory, so I ran no image tool on it. I made no crops and no pixel compare. Positions are read off the full-size captures and are good to about a pixel. The frame sheets were made with `ffmpeg` in the sandbox `parcel-web` and are in `docs/design/reviews/screens/phase2-recovery-link-review-1/` of my worktree. I did not look at the first folder's recordings, which the `-s2` ones replace.

## Should fix

### N1. The hidden link breaks into two lines

- **Where:** `link-hidden-1440-light.png`, `link-hidden-390-light.png`, `link-hidden-320-dark.png`, `sheet-offline-768-light.png`.
- **What:** the 20 dots wrap at any character, so 13 stand on the first line and 7 alone on the second. A longer address than `localhost:4364` leaves more of them there. It is the first thing the administrator reads in the sheet, and it looks broken.
- **Fix:** `Recovery.tsx:203`. Eight dots in one run that cannot break: `{link.url.split("#")[0]}#<span className="term">••••••••</span>`. `term` is the class of `main.css:7`. Where the run does not fit beside the address, it moves to the next line whole. The brief drew 20 dots, and 0.34 corrects it.

### N2. "Reset two-step sign-in" has gaps between its words

- **Where:** `provider-only-1440-light.png`, `provider-only-768-light.png`, `provider-only-390-dark.png`.
- **What:** the label reads "Reset  two-step  sign-in". The three parts of the label are three children of the button, so its 8 px gap stands between them in place of a word space.
- **Fix:** `Recovery.tsx:155`. `<Button onPress={reset}><span>Reset {twoStepSignIn}</span></Button>`, as `People.tsx:240` and `:347` do.

### N3. Two terms break at their hyphen

- **Where:** "Two-" then "step sign-in" in the callout: `new-password-set-1024-light.png`, `new-password-set-768-dark.png`, `new-password-set-390-light.png`. "sign-" then "in provider" in the confirmation: `create-link-1440-light.png`, `create-link-1024-light.png`, `replace-link-768-dark.png`, and every other capture of that dialog at 560 px.
- **What:** the product keeps "two-step" and "sign-in" whole everywhere else, with `term`. These three sentences are plain strings.
- **Fix:**
  - `Stage.tsx:374`: `Your new password is set. Sign in with it. <span className="term">Two-step</span> {signIn} is off for this account now.`
  - `Recovery.tsx:112`: `a connected {signIn} provider stays connected.`
  - `Events.tsx:58`: `any connected {signIn} providers.` No capture shows this one broken, and the rule is the same.

### N4. The address jumps when the heading arrives

- **Where:** `film-1440-check-to-form.png`, frames 4 to 12 of `from-link-to-security-1440-light.webm` (0.12 s to 0.44 s). The first frame of `film-390-overview.png` shows the same on the phone. The `checking` stills show the state after 400 ms only.
- **What:** while the link is checked, the heading is hidden and takes no room, so the address stands directly under the mark. When the heading arrives, the address drops by about 44 px. Every link that is opened shows this.
- **Fix:** keep the heading's line while it is empty. `Stage.tsx:84` to `:86`: no `sr` on the `h1`, and its text hidden inside it, `{title || <span className="sr">Checking your link</span>}`. `Stage.module.css`: `.stage[data-recovery] .heading h1 { min-block-size: 1lh; }`. The address then stands at one height in every state.

### N5. The heading enters twice after "Set password"

- **Where:** `film-1440-set-to-signin.png`, frames 19 to 23 of the same film (about 4.08 s to 4.24 s).
- **What:** frame 19 shows "Sign in to Parcel" at part opacity over a callout that reads "Your new password is set." alone. In frames 20 and 21 the heading is gone and the callout has grown to its two lines. In frame 22 the heading enters again with the fields. That is one stage drawn, dropped and drawn again in 200 ms, and a callout that changes its sentence on the way.
- **Why:** `Recover.tsx:95` draws the stage of "another account" before `/me` has answered, and then `/login` draws the sign-in form.
- **Fix:** while `used` is true and `session` has no answer, keep the form with its pending button. On `null`, go to `/login`. On an address, show the state of `another-account`. The stage then changes once, and "Your new password is set." alone is seen only where it belongs.

### N6. The stage button jumps 8 px when it is pressed

- **Where:** `setting-password-1440-light.png`, button top at 520, against `set-password-1440-light.png` at 528. `setting-password-1024-light.png` at 490 against `offline-1024-light.png` at 498. Frames 13 and 14 of `film-1440-set-to-signin.png`. The phone film shows it for "Sign in" too.
- **Why, checked in the sandbox:** `react-aria-components` 1.23.0 gives a submit button `type="button"` while it is pending (`dist/private/Button.js:90`). `Stage.module.css:107` gives the stage button its 8 px top margin through `[type="submit"][data-variant="stage"]`, so the margin goes at the press.
- **Fix:** `Stage.module.css:107`: `.column .form [data-variant="stage"]`. It is the sign-in form's rule, so this fixes both.

### N7. The mark stands 22 px lower on the sign-in screen than on the recovery page

- **Where:** mark top at 234 in `sign-in-forgot-1440-light.png` and at 212 in `set-password-1440-light.png`. At 204 in `sign-in-forgot-1024-dark.png` and at 182 in `checking-1024-light.png`. At 265 in `sign-in-forgot-768-light.png` and at 243 in `ask-operator-768-light.png`.
- **What:** "Forgot?" leads to "Ask the operator", and "Back to sign-in" leads back. On both presses the mark moves 22 px. Within the link's own path it holds: the form, the dead link and the sign-in form with the callout share one height. I did not compare the two at 390.
- **Why:** the sign-in screen centres its column, and the recovery page sets its own offset from a fixed number (`Stage.module.css:46` to `:49`).
- **Fix, the criterion:** in one window the mark has the same top on `/login` and on `/recover`. One way: "Forgot?" stores the column's offset as the form's submit does (`Stage.tsx:226` to `:231`), `App.tsx:79` keeps `--sign-in-offset` on `/recover` as it does on `/login/continue`, and the recovery column takes `var(--sign-in-offset, max(0px, calc(50svh - 20rem)))`, so the fixed number is left for a link that is opened cold.

### N8. On a phone "Expires" stands apart from its time

- **Where:** `link-shown-390-light.png`, `link-hidden-390-light.png`, `link-hidden-320-dark.png`, `link-shown-zoom-200-light.png`.
- **What:** the label and the time are two rows of the grid, 32 px apart, with the same gap between them as between the label and the field above it. The label belongs to nothing. At 200% zoom it stands alone in a line of 700 px.
- **Fix:** "Expires" and its time on one line, label first, 8 px apart, as at the wider widths. A start, not tested: in the phone block of `People.module.css`, `.secret { grid-template-columns: max-content 1fr auto auto; }`, the "Show" button in column 3, and `.secret > time { grid-column: 2 / -1; }`.

### N9. The notice says "contact the operator"

- **Where:** `security-reset-after-link-1440-light.png`, `-768-dark`, `-390-light` in `-s2`.
- **What:** the last sentence is "If you do not know the current password, contact the operator of localhost:4362." The product says "tell" and "ask" of the operator, never "contact", and the sentence does not say what the operator can do.
- **Fix:** `Events.tsx:61`: "If you do not know the current password, ask the operator of storage.acme.dev for a recovery link." That is the one thing that helps, and it ends the sessions of whoever has the password.
- **The rest of the notice is right** and I have taken it into the brief. See "The notice of the second build" below.

### N10. "Cannot reach localhost:4367" says the address twice

- **Where:** `cannot-reach-1024-dark.png`, `cannot-reach-768-light.png`, `cannot-reach-320-light.png`.
- **What:** the heading holds the address in display type, and the same address stands under it in `code`. At 320 px the 14 characters of `localhost:4367` take 216 of the column's 272 px, so an ordinary address will not fit one line. This one is my brief's fault: 0.33 asked for that heading.
- **Fix:** `Recover.tsx:162`: the heading "Cannot reach the server". The address stays under it, as in every state. 0.34 says so.

## Nits

| # | Where | What | Fix |
| --- | --- | --- | --- |
| N11 | `link-hidden-1440-light.png`, `link-shown-768-light.png`, `link-shown-390-light.png` | "I have copied the link." stands beside "Done" at the right. The brief draws it at the left edge, under the sentence, where the eye is | `margin-inline-end: auto` on the box in that row |
| N12 | `people-waiting-1440-light.png`, `people-waiting-768-dark.png` | "Not used yet  · expires": about 9 px before the dot and 4 px after it | `People.module.css:42`: `content: "·"; margin-inline-end: var(--pc-space-2);` |

## Shared control, not a condition

**N13. A pending button without an icon grows by 24 px.** `creating-link-1024-light.png` has "Cancel" at 513 to 583 and the button at 591 to 767. `create-link-1024-light.png` has them at 537 to 607 and 615 to 767. The spinner is put before the label, so the button grows and "Cancel" moves. Section 11.1 says that a pending button keeps its width. This is `Button.tsx` as it was before this branch, and every dialog has it, so I do not make it a condition here. It needs its own change to the kit, and a line in section 11.1 for a button that has no icon to replace.

## Captures

**N14. What the folders do not show.**

- A check, a use and a create that got no answer **while the browser is online**. `cannot-reach`, `use-unanswered` and `create-unanswered` were all taken offline, so each shows "Connection lost." and a disabled button. The state with "Try again" enabled is not on screen.
- A film from the sign-in screen through "Forgot?" and back, for N7.
- The films start after the page has loaded. For N4 they should start before its first frame.
- A focus ring on the buttons of People, "Revoke link", "Show", the copy button and the box. The rings that are on screen are right: the field of the stage in light and dark, the eye button in `too-short-768-light.png`, and the fields of both sign-in-again dialogs.
- The copy button after a press, the tooltip with the relative time, and reduced motion.
- `link-shown-*` shows a whole link of `localhost:4364`. Section 17.1 asks that each link is used or revoked before its capture is kept. I cannot check that from here. Astra, confirm it.

0.34 adds the first three to section 17.1.

## The notice of the second build

The second build gives a used link its own notice. 0.33 gave it the reset notice word for word, and question 56 (e) asked for the word that would allow better. `reset_by` is that word.

- **"Someone used a recovery link"** is right. Whoever used the link may not be the owner, and the title does not pretend to know.
- **It names no method that was removed.** Right too: the server does not know whether the account had one, and the sections under the notice show "Off" and "No passkeys added."
- **"You can change your password without knowing the current one."** is true exactly when it is shown, and `security-replace-password-1024-light.png` has "Change password" with "New password" alone. `security-current-password-768-dark.png` has both fields when the flag is false.
- One sentence changes: N9.

## What holds

- **People.** "Recovery link" stands under "Two-step sign-in", reads "None" as plain text, and reads "Not used yet" in `info` with `refresh-circle`, the expiry in `text-secondary` and "Revoke link" at the end of the row. The row with the button is 8 px taller than its neighbours, on the grid. The action reads "Create recovery link" or "Replace recovery link", with no icon. The administrator's own account has the one sentence and "Change organization limit". A disabled account has the button disabled and the reason under the row.
- **The confirmation.** 560 px, the scope line, the address in the title, the second paragraph in semibold, the ink primary button. Replacing adds its one sentence first. The four refusals each show the server's sentence with "Nothing was changed." and no confirming button, and each offers the action that works.
- **The sheet.** Scope line, the sentence of section 15.13, the field on `bg-sunken` in `code`, the address readable up to the `#`, "Show" and "Hide", the absolute expiry, one sentence about handing it over, and "Done" disabled until the box is ticked. Shown in full, the link wraps and is not cut. It stays whole when the browser is offline and under the session-ended dialog.
- **Revoking.** 400 px, `danger-solid`, the `success` callout above the form after it, and the `caution` callout for `404`.
- **The recovery page.** One column of 360 px, the mark in one place through every state of the link's path, the sentence above the field, one field with show and hide, the hint with the minimum, and the Berry stage button. The dead link has the secondary button alone, and the stage button only after a use that got no answer. "Ask the operator" gives no address and has its link at the foot.
- **Widths.** At 390 the fact stacks as the brief says and the three buttons stand at full width in their order. The dialogs are sheets from the bottom edge. Only the upper folds are drawn. At 320 the heading takes two lines and the mark does not move. At 320 and at 200% zoom nothing is cut at the right edge in any capture that I read.
- **Dark.** The grounds are the theme's plum, and nothing is black. The stage button is `#D3327C` with a white label. `danger` is the theme's amber in dark, which is the token and not a fault of this page.

**Contrast**, from the tokens:

| Pair | Light | Dark |
| --- | --- | --- |
| The expiry, `text-secondary` on the canvas | 6.51 | 9.33 |
| "Not used yet", `info-text` on the canvas | 5.88 | 7.36 |
| "Revoke link" and the errors, `danger-text` on the canvas | 11.86 | 8.35 |
| "Revoke link" in a dialog, `danger-text` on `bg-raised` | 11.86 | 7.06 |
| The link, `text-primary` on `bg-sunken` | 15.43 | 16.11 |
| The stage button, white on Berry | 6.09 | 4.65 |
| The notice, `text-primary` on `caution-subtle` | 14.43 | 10.36 |
| The callout, `text-primary` on `success-subtle` | 14.58 | 10.27 |

All are above 4.5. The white label on the dark Berry is the closest, and it is 16 px semibold.

## Tablet

I read 20 captures at 1024 and 28 at 768, strictly.

- **People, 1024 and 768.** The column is capped at the form width. The fact, the expiry and "Revoke link" share one line, and "Revoke link" ends at the column's right edge with "Find account". The three buttons fit in one row at both. 0.33 said that they wrap at 768. They do not need to, because the navigation is a rail there, and 0.34 corrects the brief.
- **Dialogs and the sheet.** 560 and 400 px, centred in the window, at both widths and in both themes. The sheet's four parts stand on one line, and the link shown in full takes two lines.
- **The recovery page.** The 360 px column between both groups of folds. Neither fold comes near the column at 768.
- **Sign-in and security.** The notice spans the form's column at both, in both wordings.

No finding belongs to a tablet width alone. N1 to N6, N9 and N10 are at the tablet widths as they are at the others.

## Changes since the brief

| Change | On screen | In the brief |
| --- | --- | --- |
| The server never says whose link it is | The page names no account, as 0.33 had it | Part (b) of question 56 is answered in 0.34 |
| Using a link signs nobody in | "Set password" leads to the sign-in form with the callout, as 0.33 had it | No change |
| A link also stops when its creator has a new password, or when a provider alone opens the account | Both read as the one dead-link state, and the fact on People reads "None" | 0.34 lists the four reasons, and part (g) of question 56 is answered |
| `reset_by` and `password_from_recovery_link` | The notice and the password form of `-s2` | 0.34 takes the notice into section 15.39, with the sentence of N9 |

## Design-doc corrections

Version 0.34 is on the branch `docs/recovery-link-design-corrections`, one commit on `docs/recovery-link-design`: `c39c50c`, "docs(design): correct the recovery link brief in version 0.34". It is not pushed. It changes `docs/design/DESIGN.md` alone: sections 15.31 and 15.39, parts (b), (e) and (g) of question 56, section 17.1 and the change log.

Its change-log row links to this file, which is in my worktree and not committed.

## For Astra

1. N1: eight dots in one `term` span, `Recovery.tsx:203`.
2. N2: wrap the label in a `span`, `Recovery.tsx:155`.
3. N3: `term` and `{signIn}` in `Stage.tsx:374`, `Recovery.tsx:112` and `Events.tsx:58`.
4. N4: keep the empty heading's line, `Stage.tsx:84` and `Stage.module.css`.
5. N5: hold the form until `/me` has answered, `Recover.tsx:95`.
6. N6: drop `[type="submit"]`, `Stage.module.css:107`.
7. N7: one mark height on `/login` and `/recover`.
8. N8: "Expires" and its time on one line on a phone.
9. N9: the notice's last sentence, `Events.tsx:61`.
10. N10: "Cannot reach the server", `Recover.tsx:162`.
11. N11 and N12 if they are cheap.
12. The captures of N14.
