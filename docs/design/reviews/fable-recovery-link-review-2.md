# Recovery link, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026 (UTC). For GitHub issue #61, the recovery link. Against `docs/design/DESIGN.md` 0.34, section 15.39 and the capture list of 17.1.

Reviewed: branch `feat/recovery-link-web` at `9973139`, "fix(web): keep recovery stages and link controls aligned". The captures are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-recovery-link-r1/`: 180 stills and 14 films.

This is a re-check of [review 1](fable-recovery-link-review-1.md). It covers the findings N1 to N12 and the captures that N14 asked for, and nothing else.

## Verdict

**CHANGES.** Two things, both in how the stage changes. Every still passes.

Eleven of the twelve findings are closed, in the source, in the stills and in the films. The hidden link, the button label, the terms, the notice, the phone sheet and the two nits are as review 1 asked. The mark and the address keep their place in every frame of all 14 films.

What is left:

1. **N5 is closed in six films of seven.** In the desktop film in light, the heading "Sign in to Parcel" shows, is gone for 200 ms and shows again.
2. **N15, new, from the film that N14 asked for.** After "Forgot?" the stage holds the mark and the address alone for 320 to 440 ms, in all seven films, and the change takes 640 to 720 ms where motion is on. Section 15.39 allows a change of state 480 ms in all, with text leaving or arriving in every frame.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 2 | N5 (part), N15 |
| Nits | 1 | N16 |
| Shared control, not a condition | 2 | K1, K2, for #67 |
| Closed | 11 | N1 to N4, N6 to N12 |

**What a re-check needs.** Films alone. The passage from "Set password" to the sign-in form ten times at 1440 in light, and "Forgot?" and back once at each of 1440, 768 and 390. No stills.

**What this covers.** The design review alone, from the captures, the films and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was checked

| Pass | Files | How |
| --- | --- | --- |
| Stills | 54 of 180: all 30 states at least once, 17 at 1440, 17 at 768, 20 at 390, light and dark | Full size |
| Films, by measure | All 14: seven of `from-link-to-security`, seven of `forgot-and-back`, two of them in reduced motion | Each frame's mark, address and heading compared with one settled frame of the same film |
| Films, by eye | Seven sheets, in `docs/design/reviews/screens/phase2-recovery-link-review-2/` of my worktree | Two at five frames a second, five at all 25 frames a second |
| Source | The diff `293e556..9973139` of `web/` and `packages/ui/` | Read in full |
| Test | `web/tests/auth/steps/recovery.mjs` at `9973139` | Read |

**The measure.** `ffmpeg` in the sandbox `parcel-web` crops one region from every frame and reports its PSNR against the same region of a reference frame. A region that keeps its place and its text stays at 45 dB or more once the page's first paint has faded in, which takes up to seven frames. A region whose content is gone reads far lower: the heading's line reads 10 dB when it is empty, the mark's region 13 dB without the mark, and the address's region 20 dB without the address. The moves of review 1 were 8, 22 and 44 px, so each would read as content that is gone. The regions at 1440 are the mark (`80:64:680:200`), the address (`160:24:640:316`), the heading (`240:40:600:272`) and the label of the stage button (`120:24:630:536`).

```
ffmpeg -i film.webm -i film.webm -filter_complex "[0:v]crop=240:40:600:272[a];[1:v]trim=start_frame=136:end_frame=137,setpts=PTS-STARTPTS,loop=loop=-1:size=1:start=0,crop=240:40:600:272[b];[a][b]psnr=stats_file=heading.log:shortest=1" -f null -
```

**Limits of this pass.** No image tool ran on the workstation. Positions in the stills are read by eye off the full-size captures. I ran no build and made no new capture. The sandbox is suspended again and its scratch files are removed.

## Should fix

### N5. The heading still drops out once after "Set password"

- **Where:** `from-link-to-security-1440-light.webm`, frames 104 to 114 (4.16 s to 4.56 s). Sheets `set-to-signin-1440-light.png` and `heading-1440-light-full.png`.
- **What is fixed:** the form now stays, with its pending button, until `/me` has answered. The callout arrives whole, with both sentences. In six of the seven films the heading enters once: it climbs for about eight frames and stays, or lands at once in reduced motion.
- **What is left:** in this one film the stage changes at frame 104. The heading arrives in frames 106 to 108, is absent in frames 109 to 113 and is whole in frame 114. The fields, the callout, the mark and the address stay through all of it. The line is kept, so nothing moves, but the display heading blinks on the first screen after a password was set.

| Film | The heading against its settled frame, in dB, frame by frame from the first frame of the new stage |
| --- | --- |
| 1440 light | 10, 10, 12, 17, 24, **10, 10, 10, 10, 10**, 46 |
| 1440 dark | 11, 11, 15, 19, 27, 33, 37, 44, 44, 51 |
| 768 dark | 11, 11, 14, 19, 24, 33, 36, 37, 43, 51 |

- **What the film says about the cause.** Not much. The heading is whole again about where an unbroken entry ends in the other films, ten frames after the change. So the entry seems to keep its time while the heading is not painted for five frames. One film in seven shows it, at the same width where the dark film is clean, so I take it for a matter of timing and not of width or theme. I did not find the cause in the source, and I did not reproduce it.
- **Where I would look first, not a diagnosis:** the heading is the one part of this arrival that two things animate. It carries `view-transition-name: stage-heading` (`Stage.module.css:70`) through the `<Navigate … viewTransition />` of `Recover.tsx:245`, and `.stage[data-recovery] .heading h1` has its own `enter` animation (`Stage.module.css:58` to `:61`). `Stage.module.css:103` switches `enter` off during a view transition for the form that has a transition name. The heading has no such rule.
- **Done when:** ten films of this passage at 1440 in light, two of them with the processor slowed four times, show no frame without the heading after the first frame that has it. The measure above finds it.
- **And:** commit the step that records the films. `recovery.mjs` at `9973139` has no step for them, so the passage cannot be recorded again from the branch.

### N15. After "Forgot?" the stage stands empty

- **Where:** all seven `forgot-and-back-*.webm`. Sheet `forgot-1440-light.png`, frames 47 to 58.
- **What:** the sign-in form leaves at once. Then the stage holds the mark and the address alone. Then "Ask the operator" and its text arrive.

| Film | No heading | From the old heading's last frame to the settled new one |
| --- | --- | --- |
| 1440 light | 9 frames, 360 ms | 640 ms |
| 1440 dark | 11 frames, 440 ms | 680 ms |
| 768 light and dark | 11 frames, 440 ms | 680 and 720 ms |
| 390 light and dark | 11 frames, 440 ms | 720 ms |
| 390 reduced | 8 frames, 320 ms | 320 ms |

In the film at 1440 in light, "Back to sign-in" is alone under the address in the ninth of those frames. "Settled" is the first frame at 45 dB or more.

- **The rule:** section 15.39, Motion: "A change of state takes at most 480 ms, and the text of the old state is leaving or the text of the new one is arriving in every frame." The way back keeps it: "Sign in to Parcel" is whole in the first frame after "Back to sign-in", in all seven films.
- **Why:** `App.tsx:20` loads `Recover` lazily, and `App.tsx:121` to `:127` shows a stage with an empty heading until it is there. Reduced motion has the same gap, so the gap is not the length of an animation. React 19.3.1 has a throttle of 300 ms on replacing a fallback that it has just shown (`FALLBACK_THROTTLE_MS` in `react-dom-client`, read in the installed package), which fits what the films show. I did not instrument the page, so take that as the likely reason and not a proven one.
- **Fix, not tried:** import `Recover` with the sign-in stage and drop the `Suspense` of `App.tsx:121`. It is one small form on a template that is already loaded. "Forgot?" then changes the stage in one step, as the way back does.
- **Done when:** in a film of "Forgot?" at each width, no frame shows the stage without a heading, and the heading is settled within 480 ms of the press.

## Nit

### N16. The ring of the expiry time has square corners

- **Where:** `people-expiry-tooltip-1440-light.png`, `-768-light.png`, `-390-dark.png`.
- **What:** the time is a tab stop now, which is right: the tooltip can be reached from the keyboard, and it reads "in 24 hours". Its ring is the system ring, but square, and its left edge touches "expires".
- **Fix:** `People.module.css`: `.expiry time { border-radius: var(--pc-radius-sm); }`. The ring may stay close to the word.

## Shared controls, for #67

Neither is a condition of #61. Both are in the kit and show wherever the control is used.

- **K1. The seam of the stage button moves 4 px when it is pending.** `set-password-*` against `setting-password-*` at all three sizes: at 1440 the curve runs from about x 821 to 860 at rest and from about 825 to 864 while pending, read by eye. The arrow is 20 px and the spinner 16 px (`Button.tsx:55` and `:57`), and the seam is laid out from the end. Give the spinner the arrow's box. Not tried.
- **K2. The ring of the check box has square corners.** `link-focus-acknowledge-390-light.png`, `-1440-dark.png`. The ring is drawn around the label, and `.check` (`Fields.module.css:71`) has no radius. `border-radius: var(--pc-radius-sm)`.

## Closed

| Finding | State | Seen in |
| --- | --- | --- |
| N1 hidden link | Eight dots on the line of the address, at every width | `link-hidden-1440-light`, `-768-dark`, `-390-light`, `sheet-offline-390-light` |
| N2 button label | "Reset two-step sign-in" with plain word spaces | `provider-only-768-light`, `-390-dark` |
| N3 terms | "Two-step" and "sign-in" stay whole in the callout, both confirmations and the notice | `new-password-set-768-light`, `-390-dark`, `create-link-768-light`, `replace-link-390-light`, `security-reset-after-link-768-light` |
| N4 address | The heading's line is kept. Once the first paint has faded in, the address holds 45 dB or more to the last frame of the stage, in all seven link films, through "Checking your link" and the form | `checking-768-light`, `-390-dark`, the measure |
| N6 stage button | Once the form has arrived, the label holds 51 dB or more from rest through pending in all seven link films. One frame at the press differs in four of them, and the next is at 52 dB or more again, so the label did not move | `set-password-*`, `setting-password-*`, the measure, `recovery.mjs:90` to `:94` |
| N7 mark | One height on `/login` and `/recover`. The mark holds 45 dB or more through sign-in, "Ask the operator" and back in all seven films, and from the form to the sign-in form in the other seven | `sign-in-forgot-*`, `ask-operator-*`, `set-password-*`, `new-password-set-*`, the measure, `recovery.mjs:50` to `:58` |
| N8 phone sheet | "Expires 31 Dec 2026, 03:15 UTC" on one line | `link-hidden-390-light`, `link-shown-390-dark` |
| N9 notice | "…ask the operator of localhost:4361 for a recovery link." | `security-reset-after-link-768-light`, `-390-dark` |
| N10 heading | "Cannot reach the server", with "Try again" enabled | `cannot-reach-1440-dark`, `-390-light` |
| N11 box | The box at the left, "Done" at the right | `link-hidden-*`, `link-focus-acknowledge-*` |
| N12 dot | Even spaces on both sides of the dot | `people-waiting-1440-light`, `people-focus-replace-768-dark` |

N13 is #67 and was not a condition.

One note on N10: at 390 "Cannot reach the server" takes two lines, as "This recovery link does not work" does, and the address stands one line lower in those two states. The mark does not move. That is fine. The sentence of 0.34, "The address stands at one height in every state", is true of headings that fit one line, and the next version of the brief should say so.

## The captures of N14

| Asked for | State |
| --- | --- |
| The no-answer states while online | There. `create-unanswered` has "The request got no answer." with "Try again" enabled. `use-unanswered` has "Your password may be set already." with "Set password" enabled and "Go to sign-in". `cannot-reach` is the heading of N10 |
| A film of "Forgot?" and back | There, at three widths and in reduced motion. It shows N15 |
| Films that start before the page has loaded | There. Each film opens on blank frames, between one and thirteen of them |
| Focus rings | There and right: the four buttons of People, "Revoke link", "Show", the copy button with its tooltip, and the box. In the admin scope they are ink, 2 px, in light and dark. K2 is their one flaw |
| The copy button after a press | There. The icon changes for 1.5 s and "Copied" goes to a status line for assistive technology (`Button.tsx:117` and `:130`). The change is small, and it is the kit's |
| The tooltip with the relative time | There. N16 |
| Reduced motion | There. Nothing moves in either film, and the mark holds 49 dB or more with no dip at a change. The states cut from one frame to the next. Section 15.39 says that they cross-fade. I accept the cut: nothing is lost, and nothing moves. The next version of the brief should say "change in place" |
| A whole link in `link-shown-*` | `recovery.mjs:161` to `:168` revokes the link, sends its token to `/auth/recovery-links/check` and asserts `404` `recovery_link_invalid` before `link-shown` is captured. The link in the captures is of a test server on `localhost:4364`. I cannot ask that server from here. The order of the test is the evidence |

The steps for the focus, copied and tooltip stills are not in `recovery.mjs` at `9973139` either. Section 17.1 lists those captures, so the steps belong in the branch.

## For Astra

1. N5: find why the heading drops out in the desktop film in light, and show ten clean films.
2. N15: import `Recover` with the sign-in stage, `App.tsx:20` and `:121`.
3. Commit the steps that record the films and the stills of N14.
4. N16 if it is cheap.
5. K1 and K2 go to #67.
