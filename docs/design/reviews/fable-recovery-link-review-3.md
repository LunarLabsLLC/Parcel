# Recovery link, visual review 3

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026 (UTC). For GitHub issue #61, the recovery link. Against `docs/design/DESIGN.md` 0.34, sections 15.39 and 15.2.

Reviewed: branch `feat/recovery-link-web` at `7aa417f`, "fix(web): keep recovery headings visible across sign-in". The films are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-recovery-link-r2/`: 13 films, 1440 × 960 or narrower, 25 frames a second, all in light.

This is a re-check of [review 2](fable-recovery-link-review-2.md). It covers N5, N15 and the mark, from the films, and nothing else.

## Verdict

**CHANGES.** One thing, not seen before this build: the mark blinks.

1. **N5 is closed.** In ten takes of ten, "Sign in to Parcel" is whole in the first frame of the sign-in form and stays whole to the end. Both takes at 4× CPU are among them.
2. **N15 is closed.** After "Forgot?" and after "Back to sign-in", at 1440, 768 and 390, no frame is without a heading, and the text under it is in within 360 ms.
3. **N17, new.** In three takes of ten, the mark is missing from the first frame of the sign-in form after "Set password". It is one frame, 40 ms. Section 15.2 says the mark never disappears between steps. Review 2 found the mark in place in every frame of the films of the build before this one.
4. **The mark in dark is not checked.** All 13 films are in light, and the film step can make no other.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 1 | N17 |
| Not checked | 1 | The mark in dark |
| Closed | 2 | N5, N15 |
| Fixed in source, not seen | 1 | N16 |

**What a re-check needs.** Films alone. "Set password" ten times at 1440 in light and ten times in dark, two of each at 4× CPU, and "Forgot?" and back in dark at 1440, 768 and 390.

**What this covers.** The design review alone, from the films and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was checked

| Pass | Files | How |
| --- | --- | --- |
| Films, by measure | All 13: ten of `set-password-1440-light`, three of `forgot-and-back` | Every frame's mark, heading, address and button label compared with one settled frame of the same film |
| Films, by eye | Seven sheets at all 25 frames a second, in `docs/design/reviews/screens/phase2-recovery-link-review-3/` of my worktree | Takes 1, 2, 3 and 8 at the change, take 1 with the whole column, "Forgot?" and "Back" at 1440 |
| The mark against the earlier build | `forgot-and-back` at 1440, 768 and 390, this build against `phase2-recovery-link-r1` | The mark of one settled frame of each compared |
| Source | The diff `9973139..7aa417f` of `web/` | Read in full |

**The measure.** As in review 2: the signal-to-noise ratio of a region of each frame against the same region of a settled frame, made with ffmpeg in the `parcel-web` sandbox. A region that is whole reads 43 dB or more. A mark that is absent reads 13 dB, an empty heading line 10 dB, and another heading 11 dB. Nothing ran on the workstation. The sandbox is suspended and my files in it are removed.

**Limits.** A film has one frame each 40 ms, so a gap shorter than that can pass unseen. Ten takes that all pass leave about a 3% chance of missing a fault that shows in three takes of ten.

## Should fix

### N17. The mark is missing for one frame after "Set password"

**What the films show.** In takes 1, 3 and 8 the first frame of the sign-in form has the new heading and the address, and no mark. The next frame has the mark, and it stays.

| Take | Frames | First frame of the sign-in form | Mark in that frame | Lowest mark after first paint |
| --- | --- | --- | --- | --- |
| 1 | 94 | 51 | **absent, 13 dB** | 13 dB |
| 2 | 128 | 61 | whole | 48 dB |
| 3 | 97 | 54 | **absent, 13 dB** | 13 dB |
| 4 | 132 | 65 | whole | 48 dB |
| 5 | 143 | 77 | whole | 51 dB |
| 6 | 95 | 52 | whole | 48 dB |
| 7 | 94 | 51 | whole | 50 dB |
| 8 | 93 | 49 | **absent, 13 dB** | 13 dB |
| 9, 4× CPU | 108 | 66 | whole | 50 dB |
| 10, 4× CPU | 113 | 72 | whole | 50 dB |

Sheets: `mark-take-1.png`, `mark-take-3.png` and `mark-take-8.png` show the empty frame, and `mark-take-2.png` shows a take without it. `change-take-1.png` shows the whole column of take 1.

**The rule.** Section 15.2: "The mark never disappears or jumps between steps, and its seam stays open." Section 15.39: "The heading changes and the mark stays", and "The mark stays where it is through every state of this page and on into the sign-in form."

**Why it counts.** The mark is the one thing on this stage that is meant to hold still while everything else changes. A blink of it, on the screen that tells a person their new password is set, reads as a reload. It was not seen before: review 2 found the mark in place in every frame of all 14 films of `9973139`, seven of them of this passage. Seven clean films do not prove the blink is new, so I call it not seen before and no more.

**What is certain, from the source.**

- `/recover` draws `Recover` and `/login` draws `Auth` (`web/src/shell/App.tsx:119` and `:132`). They are two components, so the stage and the `<img>` of the mark are built again at this change.
- This change no longer runs in a view transition (`web/src/auth/recovery/Recover.tsx:245`).
- The four marks are now imported with `?no-inline` (`web/src/auth/Stage.tsx:6` to `:9`), and the `<img>` sets no `decoding`.
- "Forgot?" and "Back to sign-in" still run in a view transition (`Stage.tsx:288`, `Recover.tsx:135` and `:237`). Those six changes show the mark in every frame. Six is too few to set against three in ten.

**What is not established.** Which of these makes the empty frame. I ran nothing that tells them apart.

**The fix.** Astra's to choose. Two leads, neither tried:

1. One mark that outlives the change: the `Logo` of the stage sits above the switch between `/recover` and `/login`, so it is not built again. This is what the brief describes.
2. `decoding="sync"` on the `<img>` in `Logo`.

Do not bring back the view transition for the heading. N5 is closed without it.

**Done when.** In ten takes of "Set password" in light and ten in dark, at 1440, two of each at 4× CPU, the region of the mark never reads under 40 dB between first paint and the last frame. The heading stays as it is now.

## Not checked: the mark in dark

The lead asked whether the mark still looks right in both themes. The films answer for light alone.

**Light: right.** The mark of this build against the mark of the earlier build, same state, different films: 51 dB at 1440, 53 dB at 768 and 48 dB at 390. Two frames of one film of the earlier build give 53, 53 and 51 dB, and the heading across the two builds gives 50, 52 and 47 dB. So the mark, its size and its place are as they were. At first paint the mark is never later than the address, in all 13 films.

**Dark: no film.** The film step sets `colorScheme: "light"` and writes `-light` into the name (`web/tests/auth/steps/recovery.mjs:72` and `:70`). From the source alone: `Logo` takes `reverse.svg` in dark, and the commit does not touch `packages/brand/`. That is not a look at the screen.

**Done when.** The film step takes a theme, and the dark films named under "What a re-check needs" exist. The mark is whole from first paint in each.

**Not covered by any film.** A change of theme while the stage is open, which is the moment the low-priority preload is for. It is not a condition. One film of it in each direction would settle it.

## Closed

### N5. The heading after "Set password"

In all ten takes the form's heading is whole until the frame before the change, and "Sign in to Parcel" reads 46 dB in the first frame of the sign-in form and never less to the last frame. No take has a frame without a heading. The change frames are in the table under N17.

In take 1, by eye, the callout arrives whole in that frame and the fields and the button follow one frame later. By measure, in takes 1, 2, 9 and 10 the column under the heading is in within 280 ms.

The label of "Set password" is whole from the arrival of the form to the change in all ten takes, so N6 holds too. The one exception is the frame of the press, which reads 26 dB, neither whole nor gone. It is two frames in the takes at 4× CPU.

### N15. The stage after "Forgot?"

| Width | Last frame of the old heading | First frame of "Ask the operator" | Text under it settled | First frame of "Sign in to Parcel" after "Back" | Lowest mark |
| --- | --- | --- | --- | --- | --- |
| 1440 | 37 | 38 | frame 46, 320 ms | 64 | 47 dB |
| 768 | 45 | 46 | frame 55, 360 ms | 75 | 45 dB |
| 390 | 30 | 31 | frame 39, 320 ms | 57 | 43 dB |

No frame is without a heading in either direction, and the mark is whole from first paint to the end. After "Back" the form is in within 360 ms. Review 2 measured 320 to 440 ms of empty stage and 640 to 720 ms for the change. Both are inside section 15.39 now: at most 480 ms, with text arriving in every frame.

Sheets: `forgot-forward-1440.png` and `back-1440.png`.

## Notes

- **Headings now cut.** The old heading is whole in one frame and the new one is whole in the next, and the text under it fades in. That meets the motion rule, and it reads as one change. Accepted.
- **N16.** `web/src/admin/people/People.module.css` now rounds the ring of the expiry time. This round has no stills, so it is fixed in source and not seen. A still of the focused expiry time would show it.
- **The film and capture steps are committed** in `web/tests/auth/steps/recovery.mjs`, as review 2 asked.
- **K1 and K2** stay with #67.

## For Astra

1. N17: keep the mark on screen through the change from "Set password" to the sign-in form.
2. Give the film step a theme, so it can record in dark.
3. Record "Set password" ten times in light and ten in dark at 1440, two of each at 4× CPU, and "Forgot?" and back in dark at 1440, 768 and 390.
