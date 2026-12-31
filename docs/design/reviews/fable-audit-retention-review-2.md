# How long the audit log is kept, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 31 Dec 2026. For GitHub issue #75, the web part. Against `docs/design/DESIGN.md` 0.47, section 15.41 with the part "0.47. Retention", sections 4.6, 15.18, 17.1 and 17.3, and question 58 (h). It follows [review 1](fable-audit-retention-review-1.md).

Reviewed: branch `feat/audit-retention-web` at `98520a8`, over `4c57d58`. Three commits: `d9dd5c6` for `replaced_days`, `8e48e62` for the page, the log and the sidebar, `98520a8` for DESIGN 0.47. The captures are in the worktree `t3-665b5bd9-59d0ad045e604b68`, in `docs/design/reviews/screens/phase2-audit-retention/`: 306 stills, eight contact sheets and `run.log`.

Scope, as the lead set it: every condition of review 1 against its stills, regressions on `/admin/audit`, and the edits of DESIGN 0.47. The lead's two decisions are taken as given: the server exposes `replaced_days` (S1), and the sidebar carries a caution mark.

## Verdict

**APPROVE at `98520a8`.**

M1 and S1 to S8 are fixed, each as review 1 asked. N1 to N6 are fixed too, though they were not conditions. K1 to K6 are captured. D1 to D8 are in DESIGN 0.47 and agree with what is built. I found no regression on `/admin/audit`.

Six small things are new or newly visible. None is a condition. One of them corrects a sentence of review 1: F1.

| Kind | Count | Items |
| --- | --- | --- |
| Conditions fixed | 9 | M1, S1 to S8 |
| Nits fixed | 6 | N1 to N6 |
| Captures added | 6 | K1 to K6 |
| DESIGN edits checked | 8 | D1 to D8 |
| Follow-ups, no condition | 6 | F1 to F6 |
| Shared or older, unchanged | 4 | P1 to P4 of review 1 |

**What the verdict covers.** The interface at `98520a8` against 0.47, from the captures, and from the source where a still cannot show a thing. It is the design review alone. It does not stand for a review by Astra or by Opus.

**What is still open, outside this verdict.**

- **Opus has not confirmed the two requests that review 1 sent to it:** the read of the setting when the log and the sidebar open (M1), and the read after a save without an answer (S4). `docs/design/reviews/` has no second security review. The capture script counts no read of the log around them, and the README names a server test. I ran neither.
- **The harness still exits with 1,** for the two known scans of issue #72 (P1).

## What was reviewed

306 stills: 38 states in light and dark at 1440, 1024, 768 and 390, and the header at 200% zoom in both themes. No still is blank or half drawn. `run.log` has 306 axe lines, 304 of them with 0 violations.

| Pass | Files | How |
| --- | --- | --- |
| Every still | 306 | The eight contact sheets, one per width and theme, and the two zoom stills. Enough to see a blank, half-drawn or wrong page. Not enough to read text |
| Full size | 41 stills | One by one or in sheets of four at full size. Each still that the README names for a finding, and at least one more width or theme for M1, S1, S2 and K3 |
| Crops | 21 stills | The header of the log at 1440, 1024, 768 and zoom. The status line at 1440, 1024 and 768, with and without the details. The mark of the sidebar and of the rail, enlarged, in both themes |
| Measures | 14 stills | Read from the pixels: the top and bottom of the field and of "Review change", the contrast of the notice, of its link and of the sidebar mark, the gaps around the two notices |
| Source | The diff `4c57d58..98520a8` of `Audit.tsx`, `Audit.module.css`, `Admin.tsx`, `Admin.module.css`, `log.ts`, `words.ts`, `Feedback.tsx`, `api/audit.ts`. `Retention.tsx` whole. `refused` in `organization/Actions.tsx`, `Filters.tsx`, the tokens for small controls, and the assertions of `web/tests/admin/audit/retention.mjs` | Read |
| DESIGN | The diff of `DESIGN.md` from 0.46 to 0.47, whole | Read against review 1, D1 to D8, and against the stills |

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. No still was missing or doubtful, so the sandbox `parcel-web` was not resumed and nothing was started.
- 265 stills were seen as thumbnails alone, or as a thumbnail and a crop. The contact sheets are Astra's. The 41 stills that I opened agree with them.
- The README describes a second run with an earlier limit of 730 days. It has no stills. Every still here restores 365 days.
- The stills of review 1 were replaced by this run. The check for regressions compares the new stills with the measures written in review 1, with section 15.41 and with the diff.
- Three things come from the source and the script, not from a still: that the hint stays while a person types (S3), that the notice shows over "The events are not loaded." (M1), and the sentence for a save and a read that both fail (F6).
- Hover, tooltips and the announcements of a screen reader cannot be seen in a still.
- The crops and measures were made with ImageMagick on the workstation, in `/tmp`. Nothing was built there.

## The conditions of review 1

| Finding | State | Evidence |
| --- | --- | --- |
| M1. A waiting deletion is the quietest line of the audit log | Fixed | `log-pending-1440-light`, `-1024-dark`, `-390-light`: the caution notice stands between the header and the filters with **"Events older than 30 days will be deleted on 7 Jan 2027."** and "Review retention". It has no way to dismiss it. The sentence measures 14.43:1 in light and 10.36:1 in dark. The same notice in `log-loading-768-dark`, `log-no-results-1024-dark`, `log-empty-390-light`, `log-error-1440-light` and `log-offline-*`, where it follows "Connection lost. Reconnecting…". The log without a waiting deletion has no notice (`log-1440-light`). `Audit.tsx` renders it before the filters in every state and reads the setting when it opens |
| S1. The notice says to restore a limit that it does not name | Fixed | `pending-1440-dark`: "To cancel the deletion, set 365 days or more." and the quiet button "Restore 365 days". `restore-1024-dark`: the button fills 365 and opens "This cancels the deletion scheduled for 5 Jan 2027. No event is deleted." `extend-pending-768-light`: **"Events older than 90 days will be deleted on 5 Jan 2027."** then "The date does not change. To cancel the deletion, set 365 days or more." `shorten-again-390-light`: "The seven-day wait starts again. Setting 365 days or more before then cancels the deletion." One number now has one name. The older sentence of review 1 remains for a server that sends no number |
| S2. "Retention" reads as part of the time | Fixed | The header crops at 1440, 1024 and 768: the time, then "Load newest events", then the quiet button "Retention". `retention-focus-390-light`: it shares the row of the time, and its focus ring spans 52 px, which is a target of 44 px and the ring. The script asserts 44 px at 390 |
| S3. Every change of the number passes through an error | Fixed | `empty-768-dark` after the field lost focus and `invalid-390-light` after Enter show the error. The script asserts that the error is absent before either, for five values. "Review change" stays disabled |
| S4. A save without an answer does not say whether a deletion is scheduled | Fixed | `save-error-1440-light`: "Parcel got no answer. The limit is still 365 days." with "Save limit". `extended-390-dark`: a save whose answer was lost closes the dialog and shows "This log now keeps events for 3,650 days." The source reads the setting once and does not write again |
| S5. "Organizations keep their own events." reads two ways | Fixed | `default-*`: "This limit is for the audit log of the instance. Events inside an organization are not deleted." |
| S6. The action's label is cut in its field | Fixed | `configuration-1440-light`: typing "retention" finds "Changed log retention" under Configuration. `filtered-1440-dark`: the field, the chip and the row carry the same whole label |
| S7. The field and its button are 4 px apart | Fixed | Measured in `default-1440`, `-1024` and `-768`: both stand from 188 to 219 px. The inline style is gone |
| S8. The skeleton promises four sections | Fixed | `loading-390-dark` and `recent-entry-1024-light`: one title line and one block |

## The nits of review 1

| Nit | State | Evidence |
| --- | --- | --- |
| N1. "canceled" | Fixed | `restored-768-light`: "Scheduled deletion cancelled. This log now keeps events for 365 days." |
| N2. A save that keeps the date says nothing | Fixed | `still-pending-390-dark`: "The limit is now 90 days. The date did not change." in the callout |
| N3. The status line has a floating middle | Fixed | The count stands at the left. The end of the list, or "Load older events", stands with the limit at the right, at 1440, 1024 and 768 |
| N4. The field is 267 px for four digits | Fixed | 128 px at 1440, 1024 and 768. Full width on the phone |
| N5. The deadline has no time | Fixed | `pending-390-light`: "7 Jan 2027, 15:44 UTC" in the callout of the page. The log keeps the day alone |
| N6. The dialog for a longer limit does not name the old one | Fixed | `extend-1024-light`: "The limit increases from 365 days to 3,650 days." |

## The captures

| Point | State | Evidence |
| --- | --- | --- |
| K1. The log with the notice | Added | Loaded, loading, no results, empty, offline and error, each at four widths in both themes |
| K2. 1024 | Added | All 38 states. `event-details-1024-dark`: with the details docked, the count and the end of the list share one line and the limit takes a second, at the right |
| K3. A log of more than one page | Added | `log-more-390-light` and `log-more-1024-dark` with "100 events loaded" and "Load older events". `log-end-390-dark` with "124 events loaded" and "No older events." |
| K4. Two dates apart | Added | `shorten-again-390-light`: the callout says 5 Jan 2027 and the confirmation says 7 Jan 2027 |
| K5. Focus and zoom | Added | The ring on "Retention" at every width and on "Review change" (`review-focus-768-dark`). `retention-focus-zoom-200-*`: at 200% the header keeps the time, "Retention" and "Load newest events" without a cut |
| K6. `refused` with a sentence that the server sends | Added. See F1 | `refused-768-dark` is the server's own answer to 3,651 days |

## The sidebar mark

The lead decided it. As built it passes.

- **Full sidebar:** `sidebar-1440-light`. A caution hexagon at the end of the row "Audit log", on a page that is not the log. It measures 5.45:1 on the sidebar in light and 8.36:1 in dark. The shape carries the meaning, not the colour alone.
- **Rail:** `sidebar-768-dark`, `sidebar-1024-*`. The same mark on the top corner of the icon, on its own tinted square.
- **Phone:** `sidebar-390-light`. The instance menu reads "Audit log · Deletion waiting". See F2.
- **Name:** the link is named "Audit log · Deletion waiting" in all three.
- **No mark without a waiting deletion:** `default-*`, `restored-*`.

## Regressions on `/admin/audit`

None found.

- **Header.** The order is the one of S2. Before the first answer, and after an error, "Retention" stands alone at the right (`log-loading-768-dark`, `log-error-1440-light`).
- **Filters.** `Filters.tsx` has no change. Inline at 1440, behind "Filters" at 1024, 768 and 390, as section 15.41 has them.
- **Rows.** One line at 1440 and 1024, two lines at 768 and 390, the day headings in place. The only change of words is "Changed log retention".
- **Details.** Docked at 1024 and 1440, over the list at 768, a page of its own at 390. "Before" 365 days and "After" 30 days.
- **States.** Loading, empty, no results, error and offline keep their words and their places. The notice is added above the filters and moves nothing else.
- **Status line.** Changed on purpose, by N3. No overlap and no cut at any width.
- **Without a waiting deletion.** `log-*`: no notice, no mark, and "This log keeps events for 365 days." at the end.

## Follow-ups, no condition

### F1. The server's own refusal is not a sentence

- **Where:** `refused-*`.
- **What:** the dialog shows "must be from 30 to 3650" and "Close". It has no subject, no capital, no full stop and no separator in 3,650. "Nothing was changed." is not there.
- **This corrects review 1.** Its table says that `422` "shows the server's sentence, 'Nothing was changed.' and 'Close' alone". That was read from a fixture. The real answer is a field error, and `refused` shows the `detail` of a field error bare (`organization/Actions.tsx:30`).
- **Why it is not a condition:** the page cannot send it. The field refuses the value and "Review change" stays disabled. The capture replaces the number in the request to get there. A person meets it only with a server and a page of different versions.
- **Fix:** for a `422` on `retention_days`, the dialog says "Enter 30 to 3,650 days. Nothing was changed." DESIGN 0.47 says "show the server's reason", so it changes with it. Not run.

### F2. On a phone the mark is inside the menu

- **Where:** `sidebar-390-light`.
- **What:** the words "Deletion waiting" show after the instance menu is opened. Its button shows nothing. An administrator who came for People on a phone sees no sign until the menu is open or the log is opened.
- **Fix, for the lead:** the caution mark on the corner of the menu button, as on the rail. It is a new element of the phone header, so it is a decision of its own.

### F3. Below 768 px the icon of the notice can stand above its sentence

- **Where:** `retention-focus-zoom-200-light` and `-dark`.
- **What:** at 720 px, the width of the zoom stills, the sentence and the link share a line. The icon is at 208 px and the sentence at 220. The row is 44 px high for the link, the sentence is centred in it and the icon stays at the top. At 390 the link wraps under the sentence and the icon is level with the first line. From 768 up the row is as high as its text.
- **Fix:** align the row of the notice to the start, or give the link its 44 px by padding that does not raise the row. Not run.

### F4. Two notices, two gaps

- **Where:** `log-offline-1440-light`, `log-offline-390-dark`.
- **What:** at 1440, "Connection lost." stands 8 px under the header. The deletion notice follows 24 px later. Alone, it stands 16 px under the header.
- **Fix:** 16 px above the first and 8 px between the two. Not run.

### F5. "Review retention" is the quietest thing in the notice

- **Where:** `log-pending-*`.
- **What:** the link is in secondary ink: 5.08:1 in light and 5.29:1 in dark. It passes. At 1440 it stands 640 px from the end of the sentence, at the far edge.
- **Fix:** primary ink for the link. Not run.

### F6. The sentence for two failures has no still and no control

- **Where:** `Retention.tsx:48`. From the source.
- **What:** when the save gets no answer and the read after it fails too, the dialog says "Parcel got no answer. Check the limit again to see whether a deletion is scheduled." Nothing in the dialog checks the limit. The person has to close it and load the page again.
- **Fix:** "Close this and reload the page to see the limit." or a button "Check again" that repeats the read. A still of it for the next capture. Not run.

## DESIGN 0.47

All eight edits that review 1 asked for are there, and each agrees with the stills.

| Edit | State | Where |
| --- | --- | --- |
| D1. The notice on the log | Done | Section 15.41, "Where the warning appears", the row "Deletion waiting" of the states and of the responsive table, the status line, and two lines of section 17.3 |
| D2. The brief of the page | Done | The sketch, "The field", "Confirmation" with its four bodies, and the table of nine states with both sentences of success and the save without an answer |
| D3. The contract | Done | Question 58 (h), with the sentence for a server that sends no number |
| D4. The words | Done | "Changed log retention" in the table of words and in the row "Configuration". The sentence under the title in the sketch. "cancelled" |
| D5. The header | Done | The sketch of the log and the row "Page header" |
| D6. The route | Done | Section 4.6, "No parameter or query" |
| D7. The captures | Done | Section 17.1, with the widths, the states, the focus and the zoom |
| D8. Section 15.18 | Done | The row "Audit log" names the child page and the mark "Deletion waiting" |

Three notes, none a condition:

- **"One press, one request, one event" is now a rule of the event list.** 0.47 says that the read of the setting is separate and adds no event. That is the reading of M1. It rests on the server, so it is Opus's to confirm.
- **The row "Refused or rate limited" says "show the server's reason".** It is what is built. It changes if the lead takes F1.
- **The row "Related" of the header** links the reviews of the instance audit log and not the two of retention. The history row of 0.47 links the first.

## Shared or older, unchanged

P1 to P4 of review 1 stand as they were. None was a condition of #75.

- **P1.** `aria-hidden-focus` on `configuration-1440-light` and `-dark`, issue #72. 304 of 306 scans are clean.
- **P2.** The load error is wider than the form column (`load-error-1440-light`).
- **P3.** "Try again in 150 seconds." (`rate-limited-*`).
- **P4.** "Back to project" on a page of the instance (`denied-*`).

## Verdict

**APPROVE at `98520a8`.**

- **Every condition of review 1 is met,** with a still for each.
- **F1 to F6 are follow-ups.** F1 and F2 are worth an issue each. F3 to F6 are small.
- **Opus's confirmation of the two reads is still open,** and it is not mine to give.
