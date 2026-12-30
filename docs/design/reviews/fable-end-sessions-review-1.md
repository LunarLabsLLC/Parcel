# Ending sessions, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #62, ending sessions. Against `docs/design/DESIGN.md` 0.35 (`2c270b1`), section 15.40 and the capture list of 17.1.

Reviewed: branch `feat/end-sessions-web` at `a0e4a16`, based on `2c270b1`. The captures are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-end-sessions/`.

Decisions of the lead that this review takes as given: the page Sessions is cut from this issue and is issue #69, the toast after the dialog points to Sign-in and security, the sentence for the administrator's own account keeps its link, and the session-ended dialog keeps its box and its two toasts.

## Verdict

**CHANGES.** One thing must be fixed, three should be, and four captures are missing. None is a redesign. Each has its file and its fix below.

The pages do what section 15.40 asks. Every sentence that I read on screen is the sentence of the section, word for word: the box, its hint, the sentence of a sign-in that carries the choice, both stopped callouts, the result and its account variants, the notice, the People confirmation and its results, and the toasts as the lead decided them. The notices stand in the order of the section. Light and dark hold in every state, and I found no fault that belongs to a tablet width alone.

What keeps it from approval: after the session-ended dialog, the toast sends the person to advice that the page does not show. The other three are finish: the ticked box fades at the press, the time in the toast breaks inside itself, and on the connect step the sentence stands between two paragraphs.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 1 | M1 |
| Should fix | 3 | C1 to C3 |
| Captures | 1 | C4 |
| Nits, not conditions | 4 | N1 to N4 |
| Shared or older, not conditions of #62 | 4 | P1 to P4 |
| Open point for the lead | 1 | The count in the People result |

**What a re-check needs.** New captures of the states that M1 and C1 to C3 name, at 1440, 768 and 390 in light and dark, and the captures of C4. I do not need the other states again.

**What this covers.** The design review alone, from the captures, the films and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

270 stills: 45 states at 1440, 768 and 390 in light and dark. 12 films.

| Pass | Files | How |
| --- | --- | --- |
| Tablet and phone | All 45 states at 768 and 390, light and dark: 180 stills | 45 sheets, one per state, each still at full size |
| Desktop | `login-checked`, `login-offline`, `stopped`, `expired-second-stopped` in both themes as crops of the centre, and `people-actions-1440-light`, `people-confirm-sign-out-1440-dark`, `expired-result-1440-light`, `security-notices-1440-dark` whole: 12 of 90 stills | Full size |
| Films | `sign-in-768-light`, `sign-in-390-dark`: every frame around the press and the arrival. `notice-390-light`: the arrival. `sign-in-1440-light`, `notice-768-dark`, `notice-1440-light`: scene scores alone | `ffmpeg` in the sandbox |
| Copy | `Sessions.tsx`, `sessionToast.ts`, `Recent.tsx`, `Continue.tsx`, `Stage.tsx`, `Events.tsx`, `description.ts`, `SignOut.tsx`, `People.tsx` at `a0e4a16` | Read against section 15.40, sentence by sentence |
| Grid | `Stage.module.css` and the captures | Read |
| Contrast | Nine pairs of text, edge and ground in light and dark | Computed from `packages/tokens/tokens.css` |
| The fix for the notice | `Events.tsx`, `sessionToast.ts`, `web/tests/auth/steps/sessions.mjs` | Read, not run |

**Limits of this pass.**

- The workstation was short of memory, so no image tool ran on it. The sheets were made with `ffmpeg` in the sandbox `parcel-web` and are in `docs/design/reviews/screens/phase2-end-sessions-review-1/` of my worktree. I made no pixel compare. Positions are read off the captures and are good to about a pixel.
- 78 of the 90 desktop stills were not opened. The stage column and the dialogs are the same components at the same widths as at 768, and the desktop stills that I did open agree with that.
- Six films had no check at all: `sign-in-768-dark`, `sign-in-390-light`, `sign-in-1440-dark`, `notice-768-light`, `notice-1440-dark`, `notice-390-dark`. Three more had scene scores alone.
- I ran no test. What the tests assert is read from their source.
- The folder has no capture at 1024, at 320 or at 200% zoom. See C4.

## Must fix

### M1. The toast points to advice that the page does not show

- **Where:** `expired-recovered-768-light.png`, `-768-dark`, `-390-light`, `-390-dark`. Also `expired-result-768-light.png`, `-390-dark` and `-1440-light`.
- **What:** in the session-ended dialog the person ticks the box and signs in. The dialog closes onto Sign-in and security, and the toast reads "All other sessions are signed out. Sign-in and security says what to check next." The page under it has no callout "All other sessions are signed out", so it says nothing about what to check. In `expired-recovered` the page shows the recovery code notice alone. In `expired-result` it shows the administrator's notice alone, and the result should stand above it.
- **Cause:** the result callout is drawn from a word that the tab keeps. `account.ts:42` sets it in `signedIn`, on the sign-in screen. The dialog never sets it: `Recent.tsx:55` sends the toast alone, and `Continue.tsx:92` passes `end && !returning`, so a sign-in at a provider that began in the dialog leaves it out too. `Security.tsx:35` reads the word once, when the page mounts, so a page that is already open under the dialog would not see it.
- **Fix:**
  - `Recent.tsx:54`, before `done()`: `if (choice[0]) client.setQueryData(["ended-others"], me.user.id);`
  - `Continue.tsx:95`, in the same line as the toast: `if (returning && end) client.setQueryData(["ended-others"], me.user.id);`
  - `Security.tsx:35` to `37`: the page draws the callout when the word arrives while it is open, and when it next opens in this tab. Still once: gone after a reload, as `sessions.mjs:63` to `65` already asserts for the sign-in screen. How the page listens is the implementer's choice. I have not run one.
  - Add the assertion to `sessions.mjs`: after the dialog with the box ticked, the result callout is on Sign-in and security.
- **DESIGN:** 0.36 records it. See "DESIGN corrections" below.

## Should fix

### C1. The ticked box fades at the press

- **Where:** `login-pending-768-light.png`, `-390-light`, `-1440-light` and their dark twins. `zoom-pending.png` in my sheets. Frames 52 to 54 of `sign-in-768-light.webm` and 67 to 69 of `sign-in-390-dark.webm`.
- **What:** on "Sign in" the label goes to the disabled colour, 2.19:1 in light and 3.68:1 in dark, and the tick becomes a faint outline. The hint keeps its full strength, so the hint is stronger than its label. Then the box is drawn at full colour again for one frame before "Signing in". A tick that fades at the press reads as a choice that was dropped.
- **Fix:** `Sessions.tsx:23`. `isReadOnly={busy}` in place of `isDisabled={busy}`. The property exists in `react-aria-components` 1.23.0, checked in `dist/private/Checkbox.mjs` in the sandbox. Not run.
- **DESIGN:** 0.36 adds the rule: read only while the sign-in is sent, never disabled.

### C2. The time breaks inside itself in the toast

- **Where:** `expired-notice-768-light.png` and `-390-light`, with their dark twins: "on 30" then "Dec 2026, 08:52 UTC". `expired-result-768-light.png`, `-390-light`, `-1440-light` and their dark twins: "08:33" then "UTC."
- **What:** the date and the time are one fact. Split over two lines, "UTC." opens a line alone.
- **Fix:** `sessionToast.ts:23`. `date(ended, true).replaceAll(" ", "\u00a0")`. The time moves to the next line whole.

### C3. On the connect step the sentence stands between the two paragraphs

- **Where:** `connect-checked-768-light.png`, `-768-dark`, `-390-light`, `-390-dark`.
- **What:** the column reads "Dex signed you in as…", then "When you are signed in, all other sessions are signed out.", then "This sign-in is not connected to a Parcel account…". The sentence about sessions cuts the explanation in two, and it stands far from the buttons that it belongs to.
- **Fix:** `Continue.tsx:152`. On the step `choose`, move `<EndingSessions />` below the paragraph of lines 155 to 158, so that it stands last, directly above the buttons. `connect-password-checked` already has it directly above the fields, and that stays.

### C4. Captures that are missing

- The session-ended dialog with the stopped callout of a sign-in that began **without** the box, five sentences, at 768 and 390. `expired-second-stopped` shows the ticked variant alone, and the long one is the one that may not fit the dialog of 400 px.
- The sign-in screen with the box at 320 px, and once at 200% zoom. Section 17.1 asks for both.
- The sign-in screen with the box at 1024. Section 17.1 asks for 1440, 1024, 768 and 390, and the folder has no capture at 1024.

## Nits, not conditions

### N1. On the phone the page arrives one frame early

- **Where:** `film-arrival-390.png` in my sheets: frame 77 of `sign-in-390-dark.webm` and frame 58 of `notice-390-light.webm`. 40 ms each.
- **What:** for one frame the callout stands about 310 px lower, at y 382 in place of 72, and its advice reads "remove any authenticator app". The next frame reads "any passkey or authenticator app", one line longer. The words wait on two reads that land after the page (`Security.tsx:101` and `:102`). On a slow network this lasts as long as the request does. At 768 and 1440 the page arrives in one frame.
- **Fix:** `Security.tsx:96`. Draw `<Events>` when `useConfig` and `useProviders` have settled as well, for example `methods.data && !config.isPending && !list.isPending`. Not run.

### N2. Two words alone on the second line

- **Where:** `second-checked-390-light.png`, `second-passkey-390-light`, `second-recovery-390-light`, `expired-second-768-light`, and their dark twins.
- **What:** "signed out." stands alone under the sentence.
- **Fix:** `text-wrap: balance` on the paragraph of `Sessions.tsx:39`.

### N3. The People result parts the number from its noun on the phone

- **Where:** `people-signed-out-390-light.png` and `-390-dark`: "1" then "session ended." `people-signed-out-many-390-*` is at the same risk.
- **Fix:** `SignOut.tsx:15`. A no-break space between the number and "session". This falls away if the count goes. See the open point.

### N4. "sign-in" can break at its hyphen in six sentences

- **Where:** no capture shows one broken. The rule is that of the recovery link review, N3.
- **Fix:** `{signIn}` in place of the plain word in `Sessions.tsx:45`, `SignOut.tsx:24`, `:68` and `:74`, and `Events.tsx:63`. `description.ts:17` builds a string with "sign-in provider": wrap the term where `Events.tsx:66` and `:122` draw it.

## Shared or older, not conditions of #62

### P1. The pending button grows and "Cancel" moves

`people-confirm-sign-out-768-light.png` against `people-signing-out-768-light.png`: the button runs from 483 to 639, then from 459 to 639. This is issue #67.

### P2. A locked panel loses its "×" and shrinks

The same two captures: the dialog runs from 332 to 692, then from 336 to 688, and the paragraphs move 4 px. A locked panel unmounts its "×" (`packages/ui/src/layout/Layers.tsx:101`), and every dialog that locks while it sends does the same. Fix in the kit: keep the "×" in place and hidden while the panel is locked. One issue, not this branch.

### P3. The address breaks after "@" in the sheet title

`people-confirm-sign-out-390-light.png`, `people-sign-out-no-answer-390-light`, `people-sign-out-error-390-light` and their dark twins: "Sign out jon@" then "example.org everywhere?" `ProviderEmail` puts the break there on purpose, for long addresses. Fix in `ProviderEmail`: the address as an `inline-block` with `max-width: 100%`, so that it moves to the next line whole when it fits there. One issue, not this branch.

### P4. The mark is a broken image after a theme change offline

`login-offline-768-dark.png`, `-390-dark` and `-1440-dark` show the alt text "Parcel" in place of the mark. `Stage.tsx:6`, `:7` and `:33` swap the `src` of one `<img>` between `primary.svg` and `reverse.svg`, and the second file is fetched when the theme changes. The capture goes offline first and changes the theme after. The light captures are right. It is older than this branch. One issue: draw both and show one by theme, or preload the other.

## Open point for the lead: the count in the People result

Your note says "The People success message has no count, as you specified." Section 15.40 specifies the count: "Signed out jon@acme.dev everywhere. 3 sessions ended.", "1 session ended." for one, and no number when none was open. The build does that (`SignOut.tsx:15`), and the captures show it: `people-signed-out-*` reads "1 session ended." and `people-signed-out-many-*` reads "2 sessions ended."

So the build agrees with the brief, and I changed neither. If the count is to go, say so: `SignOut.tsx:15` and section 15.40 both change, and N3 falls away. My recommendation is to keep it. The number tells the administrator that the act reached something, and zero is already said without a number.

## The films

- The form becomes "Signing in" in one frame, and "Signing in" stands for about 320 ms at 768 (frames 55 to 62). The change of step is inside the 480 ms of the brief.
- The mark holds its place through the form and "Signing in", at 768 and at 390.
- At 768 the page arrives with its callout in one frame, so the callout comes with the step that it belongs to. The scene scores of the 1440 film show one change there as well.
- The one fault is N1, on the phone.

## The fix for the notice

Read from the source, not run.

- `Events.tsx` marks the notice when the page has drawn it, with the newest of the three times, and sets `notice_pending` to false only then.
- `sessions.mjs:72` to `78` waits for `notices/seen`, checks that `through` is `sessions_ended_at`, and checks that `notice_pending` is false after it.
- `sessions.mjs:376` to `394`: with three notices, `through` is the newest time.
- `sessions.mjs:482`: the toast marks nothing. `notice_pending` is still true after it.
- The captures `security-notice-*` and the `notice-*` films show the page open with the notice.

I saw no assertion and no capture of the page opened a second time without the notice. The lead can confirm it from the test run.

## What passed and needs no change

- The box, its label and its hint on every sign-in form and in the dialog. The form gap is 16 px above the box and under the hint, 4 px between the label and the hint, and the indicator sits 2 px down to meet the first line.
- A wrong password keeps the tick.
- Both stopped callouts, on the stage and in the dialog of 400 px.
- The sentence on the code, passkey and recovery code steps, and the connect password form with the box or with the sentence.
- The session-ended dialog and its bottom sheet on the phone.
- The result and the notice callouts with their account variants, and the order of the notices.
- People: three actions and one at 1440 and 768, stacked on the phone. The confirmation of 560 px and its sheet. The solid danger button in both themes.
- The People states: results, zero, own account, disabled, offline, recent sign-in, denied, missing, error and no answer.
- Focus: a visible ring on the fields, on the whole row of the box, and the ink ring in the instance scope.
- Contrast: every pair passes. Label 16.63 in light and 14.38 in dark, hint 6.51 and 9.33, the edge of the box 4.04 and 3.68, text on the three callout grounds from 10.27 to 14.58.

## DESIGN corrections

Branch `docs/end-sessions-design-0.36`, from `docs/end-sessions-design`. Commit `1a451c1`, "docs(design): correct ending sessions as version 0.36", by `ohemilyy <luna@pawful.dev>`. Not pushed. `docs/design/DESIGN.md` alone, 17 lines added and 14 removed.

- The version is 0.36.
- The page Sessions is issue #69: the route table, sections 15.17, 15.23 and 15.38, section 15.40 and question 51 say so. Its brief stays in 15.40, unchanged.
- While the sign-in is sent the box is read only and never disabled (C1).
- On the connect step the sentence stands last, directly above the buttons (C3).
- The toast after the dialog reads "All other sessions are signed out. Sign-in and security says what to check next.", and the dialog leaves the tab's word so that the result callout is drawn (M1).
- The time in the notice toast never breaks inside itself (C2).
- The widths of the sentence: one line at 360 px, two in the dialog of 400 px.
- Section 17.1: the Sessions captures wait for #69, and one state is added (C4, the first point).

Nothing in it changes the count of the People result.
