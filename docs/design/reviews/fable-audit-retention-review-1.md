# How long the audit log is kept, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 31 Dec 2026. For GitHub issue #75, the web part: the page `/admin/audit/retention`, the confirmation before a shorter limit, the fresh sign-in, the pending deletion date on the setting and on `/admin/audit`, the entry under Configuration and the words of the event. Against `docs/design/DESIGN.md` 0.46, section 15.41 with the part "0.46. Retention", sections 15.18 and 15.23, decision 30 of section 18.2, the part "How long events are kept" of ADR 0004, and the [security review](opus-audit-retention-review-1.md) with its fixes.

Reviewed: branch `feat/audit-retention-web` at `6efd96b`, "feat(web): let administrators set audit log retention", over `5fc07d2`. The captures are in the worktree `t3-665b5bd9-59d0ad045e604b68`, in `docs/design/reviews/screens/phase2-audit-retention/`.

## Summary

**Not approved yet. One thing must be fixed, and eight should be.** None is a redesign. Each has its still and its fix below.

The feature does what the server asks. The field takes 30 to 3,650 whole days and names 365 as the default. Nothing offers "forever". A shorter limit asks first, names the day on which deletion begins and says that there are seven days to go back. Setting the old limit again ends the wait, and the page says so. The fresh sign-in names 5 minutes and returns to the confirmation. Every sentence of the 0.46 part of section 15.41 is on screen as written.

What is wrong is where the warning stands. The seven days exist so that somebody notices a shorter limit and sets the old one again. On the audit log, the page that administrators read, the waiting deletion is one muted sentence in the corner of the status line. It is a caution callout only on the Retention page, which nobody opens without a reason. And that callout tells the reader to restore a limit that it does not name.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 1 | M1 |
| Should fix | 8 | S1 to S8. S1 needs one field of the contract |
| Nits, not conditions | 6 | N1 to N6 |
| Shared or older, not conditions of #75 | 4 | P1 to P4 |
| Captures for review 2 | 6 points | K1 to K6 |

| What the lead asked | Answer |
| --- | --- |
| A page of its own, or on the audit page | A page of its own is right, as a child of Audit log. See "The place of the setting". Its way in needs S2, and the log needs M1 |
| The copy of the confirmation | Pass for a shorter limit: the date, the seven days, the limit to go back to, "Deleted events cannot be recovered." and the name in the log. S1 for a change while a deletion waits |
| The copy of the pending notice | The first sentence passes. The second names no number: S1. On the log it is not a notice at all: M1 |
| Every refusal | Pass in words. `422` shows the server's sentence, "Nothing was changed." and "Close" alone. `429` gives the time. `403` leaves the instance scope with "Permission required". `401` asks to sign in and returns to the confirmation. S4 for the save that got no answer |
| The fresh sign-in | Pass. "This change needs a sign-in from the last 5 minutes. Sign in again, then retry the change." in the instance dialog with "Cancel". The confirmation is back afterwards, and the script counts one `PUT` before the second press. Entering after two hours asks for the hour, over the skeleton |
| Loading, empty, error, permission denied, offline | All are there, for the page and for the log. Loading needs S8. An empty log still ends with the limit, as the brief asks |
| Phone | Pass. One column, the field at 16 px or more, the button at full width and 44 px, the dialogs as sheets from the bottom edge. S2 for the link on the log |
| Dark tint | Pass. Plum in three layers, the content at `#302333`, nothing near black. The caution and success callouts keep their tint |
| Visible accessibility | Pass for contrast, focus rings and names in the stills. S2 for the target, S3 for the error while typing. P1 is the known axe flag |
| Consistency with instance settings and `/admin/audit` | The dialog, the scope line, the callouts and the breadcrumb are the shared ones, and "Review change" follows "Review changes" of the moderation policy. S3, S7 and S8 are where the page departs from its neighbours |
| Missing or doubtful stills | No blank or half-drawn still among 186. Six kinds are missing: K1 to K6 |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

186 stills: 31 states in light and dark at 1440, 768 and 390. `run.log` with the axe result of each. No film.

| Pass | Files | How |
| --- | --- | --- |
| Every still | 186 | As thumbnails, in three sheets. Enough to see a blank, half-drawn or wrong page. Not enough to read text |
| Desktop, 1440, light | 22 states | Full size. Not opened: `empty`, `extend`, `extended`, `filtered`, `event-details`, `log-empty`, `log-loading`, `log-no-results`, `log-offline` |
| Desktop, 1440, dark | `default`, `pending`, `extended`, `event-details`, and four more | The four at full size. `save-error`, `refused`, `recent` and `load-error` in one sheet at 80% |
| Tablet, 768 | `default`, `pending`, `filtered`, `event-details`, `extend-pending` in light, `shorten`, `configuration`, `log-pending` in dark | Full size |
| Phone, 390, light | 28 states | Full size, four of them alone and 24 in sheets of four |
| Phone, 390, dark | `pending`, `recent`, `invalid` | Full size |
| Positions | The field and its button, the header of the log, the ink of the link "Retention", the widths of the three parts of the status line | Read from the pixels |
| Contrast | The last sentence of the log, light and dark | Computed from the pixels of the stills |
| Copy | `Retention.tsx`, `Audit.tsx`, `words.ts`, `facts.ts`, `Filters.tsx` and `api/audit.ts` at `6efd96b` | Read against section 15.41 and ADR 0004, sentence by sentence |
| Source | The diff `5fc07d2..6efd96b`, with the kit's `States.tsx` and `Choices.tsx`, `api/Feedback.tsx`, `organization/Actions.tsx`, `people/People.module.css`, `backend/internal/audit/retention.go`, the contract of `/admin/audit-settings` and the capture script `web/tests/admin/audit/retention.mjs` | Read |

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. The sandbox `parcel-web` was not resumed.
- 117 stills were seen as thumbnails alone. Among them are most of dark and most of 768.
- Six states are intercepted answers and not Parcel's own: `401`, `403`, `422`, `429`, `500` and the empty log. `refused` therefore shows "Enter 30 to 3,650 days." under a title that asks for 3,650 days, which the server would never answer.
- All stills are from one day, so the preview of a confirmation and the waiting date are both 7 Jan 2027. No still shows the two dates apart.
- S3, the second half of S6, and the place of the status line on a phone with a long list come from the source. Each says so where it stands.
- Hover, tooltips, the order of focus and the announcements of a screen reader cannot be seen in a still.
- The sheets and crops were made with ImageMagick on the workstation, in `/tmp`. Nothing was built there.

## The place of the setting

**A page of its own, under Audit log, is right.** Four reasons:

- **Reading the setting is not reading the log.** Each opening of `/admin/audit` is an event with the reader's name. `GET /admin/audit-settings` is not recorded. The script opens the page, changes the limit and counts no read of the log.
- **The flow already has two layers.** "Review change" opens a confirmation, and the confirmation can turn into the sign-in. A field in a dialog on the log would put a third layer under them.
- **The waiting state needs room and an address.** The self-hosting guide and a second administrator can be sent to `/admin/audit/retention`. A dialog has no address.
- **Each area of the instance keeps its own settings.** The moderation policy is under Moderation, and a provider is a child page of Authentication with the same breadcrumb.

**Not a tab.** People has two tabs because both are lists of the same weight. This is one number, and "Events" beside "Retention" would give it half the page.

**Two conditions come with it.** A child page is out of sight, so the log has to carry what matters (M1), and the way in has to read as one (S2).

## Must fix

### M1. A waiting deletion is the quietest line of the audit log

- **Where:** `log-pending-1440-light.png` and its five twins. The same line in `log-offline-*`, `filtered-*` and `event-details-*`.
- **What:** at 1440 and 768 "Events older than 30 days will be deleted on 7 Jan 2027." stands in the bottom right corner in `small` and `text-secondary`, in the type of "No older events." beside it. It measures 6.51:1 in light and 9.33:1 in dark, so it can be read. It cannot be noticed. On a phone the status line follows the last row and scrolls with it (`Audit.tsx`, the body scrolls below 48 rem). With a page of 100 events it is 100 rows down, under "Load older events". The Retention page shows the same sentence in a caution callout.
- **Why it must be fixed:** the wait is there so that another person sees the change and sets the old limit again. The security review says of its own fix: "It helps only if somebody looks." Parcel sends no message about it, so the interface is the only notice. The log is the page that administrators open. As built, the warning is loud where nobody is and quiet where everybody is. A stolen session that sets 30 days, or 30 typed for 300, passes a week of normal work unseen, and after that week the evidence is gone for good.
- **"No tone and no rank" does not forbid it.** That rule of section 15.41 is about rows: a sign-in is not good news and a suspension is not an alarm. A waiting deletion is a state of the log, not an event in it.
- **Fix:** while `deletion_starts_at` is set, `/admin/audit` shows the caution `Notice` of the Retention page between the page header and the filters, where "Connection lost." stands, and after it when both show.
  - Words: **"Events older than 30 days will be deleted on 7 Jan 2027."** and the link "Review retention", which opens the page.
  - In every state that shows the filters: loaded, no results, empty, offline, an error and "The events are not loaded."
  - It cannot be dismissed. The last sentence of the status line stays as it is.
  - The log reads the setting when it opens: `useRetention(online)` for `useRetention(false)` at `Audit.tsx:32`. The contract says that this read is not recorded, and it is not a read of the log, so "one press, one request, one event" holds. A deletion that another administrator scheduled then shows without "Load newest events". Opus should confirm this request. Not run.
- **For the lead, not a condition:** the same read would let the row "Audit log" of the sidebar carry a caution mark while a deletion waits. An administrator who came for Moderation would then see it too. It is a new element of the shell, so it is a decision of its own.

## Should fix

### S1. The notice says to restore a limit that it does not name

- **Where:** `pending-*`, `still-pending-*`, `extend-pending-*`, `shorten-again-*`.
- **What:** the second line of the callout reads "To cancel the deletion, restore the limit from before the first reduction." The page does not say what that limit was. By the design of the wait, the person who has to act is not the person who changed it. They open the log, set Action to the entry under Configuration, find the first of perhaps several changes and read "365 days to 30 days". Each step is a recorded read.
  - `extend-pending` has the same gap: "Restoring the original limit or a longer one cancels the scheduled deletion. Otherwise the date stays the same." It gives the rule and leaves the person to work out which half holds for 90 days.
  - One number has three names: "the limit from before the first reduction", "the original limit" and "the current limit of 365 days".
- **Cause:** `InstanceAuditSettings` has `retention_days` and `deletion_starts_at` alone. The server keeps the number, as `audit_settings.replaced_days` (`backend/internal/audit/retention.go:59`, migration `0037`). The security review asked for it: the page "should show the last change with the name and the day on which it begins to delete."
- **Fix:** `replaced_days` in the setting, null when nothing waits. This is a change of the contract, so it is for Opus and the lead. With it:
  - The callout, line 2: "To cancel the deletion, set 365 days or more." and the quiet button "Restore 365 days", which fills the field and opens the review.
  - A value of at least that: "This cancels the deletion scheduled for 7 Jan 2027. No event is deleted."
  - A value in between: **"Events older than 90 days will be deleted on 7 Jan 2027."** then "The date does not change. To cancel the deletion, set 365 days or more."
  - A shorter value again: after "The seven-day wait starts again.", "Setting 365 days or more before then cancels the deletion."
  - The name and the day of the change stay in the log. With the number here and M1 there, that is enough.
- **If the contract stays closed for this pull request:** line 2 becomes "To cancel the deletion, set the earlier limit or a longer one. The audit log has the change under Configuration." Not run.

### S2. "Retention" reads as part of the time, and is a small target on a phone

- **Where:** the header of `log-pending-1440-light.png`, `-768-dark` and `-390-light`.
- **What:** at 1440 and 768 the header reads "Retention As of 15:08:16 UTC": 9 px between the link and the time, the same size and the same tone. The underline alone says that the first word is something else. On the phone the ink of the link is 58 by 12 px, and `Audit.tsx:131` gives it no padding. Section 15.41 asks for 44 px on a phone. Axe passes it for 24 px by the space around it.
- **Fix:** the quiet button "Retention" in `sm`, last in the header after "Load newest events" at 1440 and 768. The time then stays beside its button, as section 15.41 wants. On the phone it keeps the row of the time and gets 44 px of height from padding. Not run.

### S3. Every change of the number passes through an error

- **Where:** `empty-*` and `invalid-*`.
- **What:** the field shows "Enter a whole number from 30 to 3,650." on each keystroke. No value from 30 to 3,650 can be typed without an empty field or a number below 30 on the way. So the field turns red and the hint with the default goes away each time somebody changes it, before they have finished. From the source: the stills show the state and not the sequence. The field "Retention" of the moderation policy shows its error after "Review changes".
- **Cause:** `Retention.tsx:69`. `invalid` is read from the text alone.
- **Fix:** the hint stays while the person types. The error shows when the field loses focus or on Enter. "Review change" stays disabled for a value out of range, as now. Not run.

### S4. A save without an answer does not say whether a deletion is scheduled

- **Where:** `save-error-*`.
- **What:** "Parcel got no answer. The change may have been saved." For this setting that means "a deletion may now be scheduled". The dialog stays, the page behind keeps the old number, and nothing reads again.
- **Fix:** after a failure without an answer, read the setting again. That read is not recorded.
  - It has the new value: close the dialog and show the result as after a save.
  - It has the old one: "Parcel got no answer. The limit is still 365 days." with "Save limit" as it is. The security review found that the same `PUT` twice changes nothing the second time.
  - Opus should confirm it. Not run.

### S5. "Organizations keep their own events." reads two ways

- **Where:** the line under the title, `default-*`.
- **What:** it can mean that organizations hold their events themselves, or that organizations keep them and the instance does not. An administrator who is about to set 30 days wants to know one thing: whether this deletes the events of organizations. ADR 0004 and the contract say that it does not.
- **Fix:** "This limit is for the audit log of the instance. Events inside an organization are not deleted." "Events inside an organization" is how the log's own empty result says it.

### S6. The action's label is cut in its field, and "retention" does not find it

- **Where:** `log-1440-light.png` and its dark twin, the field "Action".
- **What:** with the filter set, the field reads "Changed how long this log". "is kept" is cut at the button, with no ellipsis. The chip under it has the whole label. The label has 33 characters and the field is 222 px. The first review of the instance invitations settled the same cut in this field at 21 characters (its C6).
  - The second half is from the source. The page is "Retention" in the header of the log, in the breadcrumb and in the title. The list of "Action" matches the label alone (`Choices.tsx`, `textValue={item.label}`), so typing "retention" finds nothing. The capture script types "kept".
- **Fix:** "Changed log retention", 21 characters, at `web/src/api/audit.ts:126`. The row reads "Changed log retention · 365 days to 30 days". Not run.

### S7. The field and its button are 4 px apart

- **Where:** `default-1440-light.png`, `default-768-light.png` and every still of the page at these widths.
- **What:** the field stands from 188 to 220 px and "Review change" from 192 to 224. Both are 32 px high. On a page with two controls the step shows.
- **Cause:** `Retention.tsx:8` borrows `.search` from `people/People.module.css`, whose button has `margin-block-start: var(--pc-space-6)`. The label row here is 20 px. Line 56 adds an inline `maxWidth` to it.
- **Fix:** the filter row of the log aligns "Email address" and "Find account" to the pixel, both from 117 to 148 in `log-1440-light`. Use its rule in the stylesheet of the audit pages, and drop the inline style. Look at People with the same eyes. Not run.

### S8. The skeleton promises four sections

- **Where:** `loading-*` and `recent-entry-*`.
- **What:** eight blocks, 684 px high at 1440 and past the fold at 390. The page that follows is one title, one line and one field, about 180 px. Section 11.12 asks for blocks "at the size and position of the content".
- **Cause:** `Result` with `layout="form"` (`Retention.tsx:15`), which is made for a form of several groups.
- **Fix:** one title line and one field block. `Loading` takes `lines`, and `Result` does not pass it on. Not run.

## Nits, not conditions

- **N1. "canceled".** `restored-*`: "Scheduled deletion canceled." The app and DESIGN write "cancelled" (`auth/providers/attempt.ts`, section 15.30).
- **N2. A save that keeps the date says nothing.** `still-pending-*`: after 90 days are saved while 30 wait, the only sign is the number in the callout. One line more, once: "The limit is now 90 days. The date did not change."
- **N3. The status line has a floating middle.** `log-1440-light.png`: the count at the left, "No older events match these filters." alone in the middle, the limit at the right. The end of the list and the limit are cause and effect. Set them together at the right.
- **N4. The field is 267 px for four digits.** "days" stands 190 px from the number. 8 rem at 1440 and 768 brings the unit to its value. The phone keeps the full width.
- **N5. The deadline has no time.** The wait ends at a minute, and "7 Jan 2027" is a day in UTC. The callout of the Retention page can say "7 Jan 2027, 15:08 UTC" with `date(value, true)`. The last sentence of the log keeps the day alone.
- **N6. The dialog for a longer limit does not name the old one.** `extend-*`: "The longer limit applies immediately." The row of the event says "365 days to 3,650 days", and the dialog can say the same.

## Shared or older, not conditions of #75

- **P1. The open axe flag.** `aria-hidden-focus` on `configuration-1440-light` and `-dark`, with the list of "Action" open. It is issue #72 and note N1 of the second review of the audit log. 184 of 186 scans are clean, and the Tab assertion passed in all six combinations. The harness exits with 1 because of it.
- **P2. The load error is wider than the page.** `load-error-1440-light.png`: the callout spans 1,144 px over a form column of 720. It is the shared `Result`.
- **P3. "Try again in 150 seconds."** `rate-limited-*`. The shared sentence. "2 minutes 30 seconds" reads faster.
- **P4. "Back to project" on a page of the instance.** `denied-*`. The shared `AdminDenied`.

## Captures for review 2

- **K1. The log with the notice of M1:** loaded, no results, empty and offline, at every width, both themes.
- **K2. 1024.** Section 17.1 names 1440, 1024, 768 and 390 for the audit log. This set has no 1024. With the details docked the list keeps 608 px, and the three parts of the status line in `filtered-1440-light` measure 82, 202 and 320 px, 604 together, so they wrap there. No still shows how.
- **K3. A log of more than one page:** the status line with "Load older events" and the limit, at 390 and at 1024.
- **K4. Two dates apart:** `shorten-again` with a waiting date that is not today plus seven, so that the callout and the confirmation show different days.
- **K5. Focus and zoom:** the ring on "Retention" and on "Review change", and the header of the log at 200% zoom with its third item.
- **K6. `refused` with a sentence that the server sends,** or a note in the README that it is a fixture.

## DESIGN.md

For version 0.47. I changed nothing in it.

- **D1. The notice on the log (M1).** The part "0.46. Retention" of section 15.41, the table of states, the row "Status line" of the responsive table, and the line of section 17.3 "The end of the list names the limit and any pending deletion date". Add the notice, its words, its link, its place, the states that show it, and that the log reads the setting when it opens.
- **D2. The page has three paragraphs and no brief.** Add its sketch, its table of states, the four bodies of the confirmation, the two sentences of success, the second line of the callout, when the field shows its error (S3) and what a save without an answer does (S4). Today these words are in `Retention.tsx` alone.
- **D3. The contract (S1).** A part (h) of question 58: `replaced_days` while a deletion waits, and what the page says until then.
- **D4. The words (S6, S5, N1).** "Changed log retention" in the table of words and in the row "Configuration" of the filters. The sentence under the title. "cancelled".
- **D5. The header (S2).** The row "Page header" of the responsive table: "Retention" is a quiet button after "Load newest events", and 44 px high on a phone.
- **D6. The route.** The table of section 4.6 has `/admin/audit` and not `/admin/audit/retention`. It carries no query either: `Admin.tsx` removes one.
- **D7. The captures.** Section 17.1 has no entry for 0.46. Name the states, the four widths and the zoom.
- **D8. Section 15.18.** The row "Audit log" of the table of pages can name Retention as its child page.

## Verdict

**Changes needed. Not approved at `6efd96b`.**

- **M1 is the condition that matters.** The wait protects nothing if the log does not show it.
- **S1 to S8 are conditions of the approval too.** S1 is met by `replaced_days`, or by its second sentence if the contract stays closed for this pull request. S2 to S8 need no change of the server.
- **The nits and P1 to P4 are not conditions.**
- **Approval comes from new stills,** K1 to K5 with the fixes, at 1440, 1024, 768 and 390, light and dark.

The place of the setting, the confirmation for a shorter limit, the fresh sign-in, the refusals, the words of the event and the entry under Configuration stand as built.
