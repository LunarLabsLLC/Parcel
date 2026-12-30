# Ending sessions, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #62, ending sessions. Against `docs/design/DESIGN.md` 0.36, section 15.40, and the findings of `fable-end-sessions-review-1.md`.

Reviewed: branch `feat/end-sessions-web` at `dafb240`, "fix(web): show sign-out advice after session recovery". The captures are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-end-sessions-r1/`.

This is a re-check of my own findings alone. Decisions of the lead that it takes as given: the People result keeps its count, P1 is issue #67, and P2 to P4 are issue #70.

## Verdict

**APPROVE.** The one must fix, the three should fix and the missing captures are all done, and the captures show each of them. Two small things are left as follow-up nits. Neither is a condition.

| Finding of review 1 | State | Seen in |
| --- | --- | --- |
| M1. The toast points to advice that the page does not show | Fixed | Captures and source |
| C1. The ticked box fades at the press | Fixed | Captures and source |
| C2. The time breaks inside itself in the toast | Fixed | Captures and source |
| C3. The sentence stands between the two paragraphs | Fixed | Captures and source |
| C4. Captures that are missing | Supplied | Captures |
| N1. On the phone the page arrives one frame early | Fixed | Source alone |
| N2. Two words alone on the second line | Fixed | Source, and one capture |
| N3. The number parts from its noun | Fixed | Source alone |
| N4. "sign-in" can break at its hyphen | Fixed in five of six places | Source, and two captures |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

96 stills, no film.

| Pass | Files | How |
| --- | --- | --- |
| The eight states of M1 and C1 to C4 at 768 and 390, light and dark | `expired-recovered`, `expired-result`, `expired-provider-result`, `expired-provider-security`, `login-pending`, `connect-checked`, `expired-notice`, `expired-second-stopped-unchecked`: 32 stills | Eight sheets, each still at full size |
| Desktop | `expired-result`, `login-pending`, `expired-second-stopped-unchecked`, `connect-checked` at 1440, light and dark: 8 stills | Four sheets |
| 320 px and 200% zoom | `login`, `login-checked`, `login-provider-checked`, light and dark: 12 stills | Three sheets |
| 1024 | `login-provider-checked`, light and dark: 2 stills | One sheet |
| Source | The diff from `a0e4a16` to `dafb240` in `web/src` and `web/tests` | Read |

54 of the 96 stills.

**Limits of this pass.**

- 42 stills were not opened: the desktop stills of `expired-recovered`, `expired-notice` and the two `expired-provider` states, the four sign-in states at 1440, 768 and 390, three of them at 1024, and `login-provider` at 320 and zoom. The sign-in states at 1440, 768 and 390 passed in review 1 and their source did not change.
- The folder has no film, so N1 is checked from the source and from its new assertion, not seen in motion.
- `people-signed-out` and the `second-*` states were not captured again, so N3 and most of N2 are checked from the source.
- I ran no test. What the tests assert is read from their source.
- The workstation ran no image tool. The sheets were made with `ffmpeg` in the sandbox `parcel-web` and are in `docs/design/reviews/screens/phase2-end-sessions-review-2/` of my worktree.

## The findings, one by one

### M1. Fixed

- **Captures:** `expired-recovered-768-light.png`, `-768-dark`, `-390-light`, `-390-dark`: the callout "All other sessions are signed out" stands on Sign-in and security at once, above the recovery code notice, with the toast over it. `expired-result-768-*`, `-390-*` and `-1440-*`: the same, above the administrator's notice. `expired-provider-result-*`: after the return from Dex the toast stands on Activity, the page that the person left. `expired-provider-security-*`: when Sign-in and security is opened after that, the callout is there.
- **Order:** result, then the administrator's notice, then the recovery code. That is the order of section 15.40.
- **Source:** `Recent.tsx:54` leaves the word, `Continue.tsx:92` passes `end` for a sign-in that began in the dialog, `Security.tsx:35` reads the word while the page is open and `:36` removes it when the page closes. `account.ts:38` and `:39` keep one key for all three.
- **Tests, read:** the result is asserted on the page that is open under the dialog, and on the page opened after the return through Dex (`sessions.mjs:527`). A second opening of the page is asserted to be without it. The case after a recovery code I saw in its capture.

### C1. Fixed

- **Captures:** `login-pending-768-light.png`, `-768-dark`, `-390-light`, `-390-dark`, `-1440-light`, `-1440-dark`. While "Sign in" spins, the tick is solid and the label and the hint keep their full strength.
- **Source:** `Sessions.tsx:23`, `isReadOnly={busy}`.

### C2. Fixed

- **Captures:** `expired-notice-768-*` and `-390-*`, `expired-result-768-*`, `-390-*` and `-1440-*`, both `expired-provider` states. "30 Dec 2026, 09:30 UTC." stands whole on one line in every one.
- **Source:** `sessionToast.ts:23`. `sessions.mjs:259` asserts the no-break spaces.
- **What it left:** see F1.

### C3. Fixed

- **Captures:** `connect-checked-768-*`, `-390-*`, `-1440-*`. The column reads "Dex signed you in as…", then "This sign-in is not connected…", then the sentence about sessions, then the buttons. The sentence is one line in the column of 360 px, as 0.36 says, and two even lines on the phone.
- **Source:** `Continue.tsx:152` to `157`. `sessions.mjs:282` asserts that the element directly above the button holds the sentence.

### C4. Supplied

- **The long stopped callout in the dialog:** `expired-second-stopped-unchecked-768-*`, `-390-*`, `-1440-*`. The five sentences fit the dialog of 400 px. On the phone the sheet holds the title, the callout, the account, the field, the box with its hint, "Use a passkey" and both buttons inside 844 px, with nothing cut. The box is unticked and the field has the focus ring. The words are those of section 15.40.
- **320 px:** `login-320-*`, `login-checked-320-*`, `login-provider-checked-320-*`. The label is one line and the hint two, inside the column of 272 px. The focus ring holds the whole row.
- **200% zoom:** the same three states. The box, its label and its hint are whole. With the box the button is below the fold of 450 px. The capture is of the viewport alone, so I did not see the page scrolled to it.
- **1024:** `login-provider-checked-1024-*`. The same column of 360 px as at 768 and 1440.

### N1. Fixed, from the source

`Security.tsx:94` draws the notices when the two reads have settled. `sessions.mjs:57` holds the providers request and asserts that no result is drawn before it lands. No film in this folder, so I did not see the arrival.

### N2. Fixed

`Stage.module.css:106`. `connect-checked-390-*` shows the sentence in two even lines: "When you are signed in, all" and "other sessions are signed out." The `second-*` states were not captured again. They draw the same paragraph.

### N3. Fixed, from the source

`SignOut.tsx:16` has the no-break space between the number and its noun. No new capture.

### N4. Fixed in five of six places

`SignOut.tsx:25`, `:69` and `:75`, `Events.tsx:73`, and the advice sentence through `Events.tsx:52`. `expired-provider-security-768-*` and `-390-*` show "sign-in" whole where the line turns, with "provider" on the next line. The advice holds the term at most once (`description.ts`), so the split at `:53` loses no text. One place is left: see F2.

## Follow-up nits, not conditions

### F1. The toast ends with one word alone

- **Where:** `expired-notice-768-light.png`, `-390-light`, `expired-result-768-light`, `-390-light`, `-1440-light`, both `expired-provider` states, and their dark twins.
- **What:** the last line of the toast is "more." alone. In the longer toast the second line also ends early, at "everywhere on". It comes with the fix of C2: the time moves down whole, and the sentence runs one line longer.
- **Fix:** `text-wrap: balance` on the text of the toast, as `.ending` has it. Not run. The toast is a shared control, so this belongs with #70 or its own issue, not with this branch.

### F2. One "sign-in" of N4 is still a plain word

`Sessions.tsx:47`, the title "This sign-in was stopped. Start again." The term is the second word of the title, so no width that the product supports can break it. `{signIn}` there when the file is next touched.

## What I did not look at again

P1 to P4, the count of the People result, the films, the fix for the notice and every state that review 1 passed. Review 1 stands for those.

## DESIGN

No correction. The build agrees with 0.36 in every point that this pass read.
