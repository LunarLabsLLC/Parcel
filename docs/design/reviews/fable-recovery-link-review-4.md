# Recovery link, visual review 4

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026 (UTC). For GitHub issue #61, the recovery link. Against `docs/design/DESIGN.md` 0.34, sections 15.39 and 15.2.

Reviewed: branch `feat/recovery-link-web` at `4c5cd62`, "fix(web): keep the mark mounted through password recovery". The evidence is in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-recovery-link-r3/`: 23 films and one still.

This is the last re-check of [review 3](fable-recovery-link-review-3.md). It covers N17, the mark in dark and N16, and nothing else.

## Verdict

**APPROVE.** No conditions.

1. **N17 is closed.** The mark is whole in the first frame of the sign-in form in 20 takes of 20, ten in light and ten in dark, four of them at 4× CPU. In all 23 films the mark never reads under 45.29 dB after first paint.
2. **The mark in dark is right.** It is the reverse mark, with its seam open, at the same size and place at 1440, 768 and 390. It measures the same as the dark mark of the build whose stills passed in review 2.
3. **N16 is closed.** The ring of the focused expiry time has round corners.
4. **Astra's figures hold.** My count is the same 2,098 frames after first paint, and none is under 43.27 dB.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 0 | |
| Closed | 3 | N17, the mark in dark, N16 |
| Follow-up nits, not conditions | 2 | F1, F2 |
| Shared control, not a condition | 2 | K1, K2, with #67 |

**What the approval rests on.** The stills of `9973139`, which all passed in review 2. The films of `7aa417f`, which closed N5 and N15 in review 3. The films and the still of `4c5cd62`, here. The stills were not taken again at `4c5cd62`, apart from the one for N16. See "The stage did not move" for why I take them as standing.

**What this covers.** The design review alone, from the films, the still and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was checked

| Pass | Files | How |
| --- | --- | --- |
| Films, by measure | All 23 | Every frame's mark, address and heading compared with one settled frame of the same film |
| Films, by eye | Eight sheets, in `docs/design/reviews/screens/phase2-recovery-link-review-4/` of my worktree | The change in light takes 1 and 8 and dark takes 1 and 9, "Forgot?" and "Back" in dark at 1440, 768 and 390, and the mark at 3× in both themes |
| Against earlier builds | The dark mark against `9973139`, the light stage against `7aa417f` | One settled frame of each compared |
| Still | `people-expiry-tooltip-1440-light.png` | Full size, and the ring at 4×, `expiry-zoom.png` |
| Source | The diff `7aa417f..4c5cd62` of `web/` | Read in full. It changes no stylesheet and nothing in `packages/` |

**The measure.** As in reviews 2 and 3: the signal-to-noise ratio of a region of each frame against the same region of a settled frame, made with ffmpeg in the `parcel-web` sandbox. A region that is whole reads 40 dB or more. Before first paint the mark's region reads 13 dB in light and 15 dB in dark. Nothing ran on the workstation. The sandbox is suspended and my files in it are removed.

**Sample or all.** The lead asked for a sample if Astra's numbers held. The measure is cheap, so I ran it on all 23 films. Astra's 43.27 dB is against another settled frame than mine, and I did not reproduce that figure itself. Against my frame the lowest reading is 45.29 dB, in `forgot-and-back-768-dark` at frame 75.

**Limits.** I count 40 ms a frame: a film of review 3, from the same film step, measured 25 frames a second, and I did not measure these again. A gap shorter than a frame can pass unseen. If the fault of review 3 still showed in three takes of ten, 20 clean takes would come up less than once in a thousand runs.

## Closed

### N17. The mark after "Set password"

| Take | Light: first frame of the sign-in form | Mark in that frame | Lowest mark | Dark: first frame of the sign-in form | Mark in that frame | Lowest mark |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 60 | 56.0 dB | 49.0 dB | 60 | 56.7 dB | 48.2 dB |
| 2 | 63 | 55.0 dB | 48.7 dB | 59 | 56.5 dB | 47.8 dB |
| 3 | 57 | 55.2 dB | 48.8 dB | 58 | 56.1 dB | 48.3 dB |
| 4 | 55 | 55.4 dB | 50.2 dB | 57 | 56.1 dB | 47.9 dB |
| 5 | 55 | 55.3 dB | 50.2 dB | 52 | 56.7 dB | 50.6 dB |
| 6 | 56 | 55.5 dB | 48.3 dB | 57 | 56.7 dB | 48.1 dB |
| 7 | 52 | 55.6 dB | 50.1 dB | 52 | 56.9 dB | 47.8 dB |
| 8 | 52 | 55.2 dB | 47.6 dB | 53 | 56.6 dB | 47.9 dB |
| 9, 4× CPU | 67 | 55.5 dB | 50.4 dB | 69 | 56.3 dB | 49.9 dB |
| 10, 4× CPU | 64 | 55.5 dB | 50.0 dB | 68 | 56.5 dB | 50.2 dB |

"Lowest mark" is from first paint to the last frame. In every take it falls within three frames of first paint, and never at the change.

**The headings stay as they were.** In all 20 takes the form's heading is whole from its first frame to the frame before the change, 46.1 dB at the lowest, and "Sign in to Parcel" is whole from the change to the end, 46.5 dB at the lowest. No take has a frame without a heading. The address never reads under 46.1 dB after its first frame.

**By eye.** `light-mark-take-1.png`, `light-mark-take-8.png`, `dark-mark-take-9-4x.png` and `dark-change-take-1.png` show the mark in every frame across the change.

**From the source.** `App` now draws `Auth` for `/recover` as for `/login` (`web/src/shell/App.tsx:73` and `:133`), and `Auth` draws a `Stage` around either (`web/src/auth/Stage.tsx:374`). The heading moved into `StageHeading`. As I read it, the `Logo` at `Stage.tsx:99` is therefore kept across the change. The `<img>` also has `decoding="sync"` (`Stage.tsx:33`). The test now asserts that the mark found before "Set password" is still in the page after the sign-in form shows (`web/tests/auth/steps/recovery.mjs:158`). I read that test and did not run it. Which of the two changes removed the empty frame is not established, and it does not need to be.

### The mark in dark

**By eye.** `mark-close.png` shows the mark at 3× in light at 1440 and in dark at 1440, 768 and 390. In dark it is the reverse mark: the lighter fold on the plum ground, the seam open, the same size and the same place above the heading.

**Against the earlier build.** The dark mark of this build against the dark mark of `9973139`, on the settled sign-in form: 53.7 dB at 1440, 53.5 dB at 768 and 52.0 dB at 390. Two frames of one film of `9973139` give 53.6, 53.8 and 52.5 dB. So it is the mark whose dark stills passed in review 2, in the same place.

**In motion.** "Forgot?" and back, in dark:

| Width | First frame of "Ask the operator" | Text under it reads whole | First frame of "Sign in to Parcel" after "Back" | Mark in that frame | Lowest mark, first paint to the end |
| --- | --- | --- | --- | --- | --- |
| 1440 | 43 | after 280 ms | 70 | 50.8 dB | 46.5 dB |
| 768 | 43 | after 360 ms | 72 | 48.1 dB | 45.3 dB |
| 390 | 43 | after 360 ms | 70 | 52.2 dB | 46.5 dB |

The lowest reading bounds every frame, so the mark is whole at "Forgot?" as well. No frame is without a heading in either direction, so N15 holds in dark too. Sheets: `dark-forgot-1440.png`, `dark-forgot-768.png` and `dark-forgot-390.png`.

**At first paint.** The mark is never later than the address. It comes one or two frames before it in 22 films and with it in one.

**The films are in dark.** The sheets show it, and the film step now takes `PARCEL_STAGE_THEME` and asserts the theme of the page (`recovery.mjs:68` and `:100`).

### N16. The ring of the expiry time

`people-expiry-tooltip-1440-light.png` shows the focused time with its tooltip "in 24 hours". The ring has round corners. Closed.

## The stage did not move

The fix changes which component draws the heading, so I checked that nothing shifted. This build against `7aa417f`, in light takes 2, 6 and 9:

| State | Region | Reading |
| --- | --- | --- |
| "Set a new password", 12 frames before the change | Mark, heading and address | 59.0 to 59.8 dB |
| The same | The paragraph under them | 51.8 to 52.2 dB |
| "Sign in to Parcel", at the end | Mark, heading and address | 59.5 to 59.7 dB |

The diff changes no stylesheet. From those two facts I take the stills of review 2 as standing for the states the films do not show. That is an inference: those states were not captured again.

## Follow-up nits, not conditions

### F1. The ring of the expiry time has no room

In `expiry-zoom.png` the ring touches the "s" of "expires" on its left, and the tooltip touches the ring below. It reads, and it passes. A step of room on both would be cleaner. With the other ring notes in #67.

### F2. No film of a change of theme

Carried from review 3. A change of theme while the stage is open is the one moment that swaps the mark's file, and no film shows it. One film in each direction would settle it.

## Notes

- **The fade starts faint.** Under "Ask the operator", and under "Sign in to Parcel" after "Back", the first one or two frames of the text are too faint to see in the dark sheets, 40 to 80 ms. The change still ends inside 480 ms, and the new heading is whole throughout. Seen, and inside the motion rule.
- **K1 and K2** stay with #67.
- **The two preloads in `web/index.html`.** The films cannot show whether a browser uses them. They show the result, which is right: the mark is never later than the address in either theme.

## For the lead

1. The visual review of #61 is done: APPROVE at `4c5cd62`.
2. F1 goes to #67. F2 is one film, whenever the film step runs next.
