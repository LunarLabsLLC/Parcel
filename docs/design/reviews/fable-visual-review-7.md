# Seventh visual review: the Moderation area, third round

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | By GPT-6.3 Astra: the 1,178 captures of the third Moderation round in [`screens/`](screens/) (`mod-*`), with their mapping in the [QA record](astra-qa.md#moderation-round-3) |
| Previous review | [Sixth visual review](fable-visual-review-6.md) |
| Contract | [DESIGN.md](../DESIGN.md) version 0.7. This review does not change it. What it owes is in [section 8](#8-owed-by-the-contract) |
| Verdict | **The Moderation area is APPROVED.** N56 and N57 are fixed. Of N58 to N71, thirteen are fixed and one is fixed at two widths and open at a third: [N63 at 1440](#6-what-stays-open). Z7 to Z16 are as version 0.7 has them. The exception on N69 is [accepted](#4-n69-the-ruling) |

The two defects that held the area are gone. A refusal inside a dialog puts its offer under its text at every width, and `PARCEL_CLOUDFLARE_ATTESTATION` is whole at 320. The frame stays in the window in every scrolled capture: the scope bar, the page header, the tab row and the sidebar, at five widths and in both themes.

The ten states of version 0.7 are built and captured, and their words are the contract's.

One thing is not finished. N63 asked that "Columns" never stand alone on a second row of the queue's toolbar. That is so now at 1024 and at 834, and no longer so at 1440, where it stands alone in every state of the queue. By the rank of the earlier reviews it does not hold the area: nothing is cut, hidden or wrong. It is the first thing to do next.

## 1. What was looked at

This review is from the captures. The interface was not run. Keyboard order, screen readers, Firefox and WebKit, the axe results, the 44 px targets, what the server answered, the 30 seconds of Z13 and whether a field is read only are as the QA record reports them and were not checked here.

| Set | Coverage |
| --- | --- |
| `mod-*` | 1,228 files in 134 states: the 1,178 of this round in 129 states, and the 50 of the five sharing and signed-link groups, which did not change and were approved in the sixth review |
| Sizes | Every file is the size of its window: 1440 × 900 (252), 1024 × 900 (238), 834 × 1112 (238), 390 × 844 (248), 320 × 800 (248), 1680 × 900 (2), 720 × 450 (2) |

How they were looked at:

- **The frame, in numbers.** The top 32 px of the 1,224 captures at the five widths were compared, pixel by pixel, with the queue's capture of the same width and theme. The four at 1680 and 720 were seen. For the fourteen scrolled states the header strip, the tab row and the whole sidebar column were compared with the same page unscrolled. The results are in section 2.
- **The frame, by eye.** Seven of the fourteen scrolled states in contact sheets of all ten captures, and eleven scrolled captures at full size.
- **Phone dialogs.** Every state of this round that shows a dialog or a sheet on a phone, and the menu of a suspension: 60 states, at full size at 390 and at 320, one theme at each width, the themes alternating from state to state. The four states that N56 named were seen in all four phone captures. The four dialogs of the unchanged sharing groups were not looked at again.
- **Pages.** The 36 states without a dialog in contact sheets at 1440 dark, 834 light and 390 dark, with the queue and the case page at full size.
- **The new dialogs away from phones.** Twelve states at 1440 and at 834, one theme at each width.
- **Words.** All 1,228 captures were turned into text with Tesseract and searched for the sentences of each finding and of version 0.7, and for the sentences that should be gone. It is a check across the set. Every verdict below rests on a capture that was seen.
- **Code**, to say what a capture shows: the rule that fixes N57 in `web/src/admin/Admin.module.css` and the shared class in `packages/ui/src/base.css`; the refusal `object_gone` in `backend/internal/moderation/cases/actions.go` and `web/src/admin/cases/Decision.tsx`; the 30 seconds in `web/src/api/client.ts`; the toolbar in `web/src/admin/queue/Queue.module.css`.

## 2. The two must-fix items of the sixth review

### N56. A refusal inside a dialog on a phone: fixed

| Capture | What it shows |
| --- | --- |
| `mod-give-forbidden-390-*`, `-320-*` | `PARCEL_CLOUDFLARE_ATTESTATION` whole on one line at both widths. The sentence takes the width of the callout and "Reload policy" stands under it |
| `mod-suspension-changed-390-*`, `-320-*` | Two sentences in three and five full lines, "Reload suspensions" under them. No column of single words |
| `mod-decision-refused-390-*`, `-320-*` | The sentence in two lines, "Reload case" under it |
| `mod-decision-no-answer-390-*`, `-320-*` | The same form in the danger tone |

The three things asked:

- The offer stands under the text below `sm`. It does so at 834 and 1440 too, which is simpler than what was asked and is accepted.
- A name in `code` does not break inside itself.
- One form draws every refusal. It was seen for a decision, a lift, the review of the policy, a failed check and "Give attestation", in 24 states, and it is the form of the `case_changed` callout.

No dialog at 390 or 320 has a button beside its text, a word broken inside itself, or a column narrower than its sentence needs. Sheets taller than the phone scroll under buttons that stay in place, as before.

### N57. The frame in scrolled states: fixed

The QA record answers the three questions of the sixth review.

1. **How it arose.** A person could reach it: by the wheel at the end of the content, by "Skip to content", and by `Tab` to a control low on the page. The capture script reached it too. The record gives the cause as boxes positioned outside the element that scrolls, which made the document taller than the window, and gives the heights it measured before and after.
2. **The fix** is one rule: the content scroller of the instance shell is a positioning context (`.instance main > :global(.scroll)` in `Admin.module.css`). I read the rule and did not run the build. What this review verifies is the result in the captures.
3. **The retakes** are there, with two states the sixth review asked for: `mod-case-tab-*` and `mod-policy-tab-*`, taken after `Tab` had reached the last control of each page.

What the captures show, for the fourteen scrolled states `mod-case-evidence`, `-case-report`, `-case-copyright`, `-case-tab`, `mod-policy-upload`, `-types`, `-largest`, `-422`, `-no-effect`, `-no-scanner`, `-attested`, `-forbidden`, `-forbidden-record` and `-policy-tab`, ten captures each:

| Part of the frame | Compared with | Result in 140 captures |
| --- | --- | --- |
| Scope bar, the top 32 px | The queue at the same width and theme | Identical to the pixel in all 140 |
| Page header, and the tab row on Policy | The same page unscrolled | Identical in 110. In the 30 of `-types`, `-largest` and `-no-scanner` the one difference is the number beside "Queue" |
| Sidebar, its whole height, at 1440, 1024 and 834 | The same page unscrolled | Identical in 74. In 10 captures at 1440 the one difference is the number beside "Moderation". No strip of bare ground under it |

`mod-case-contrast-1440-*`, the fifteenth state of the sixth review's list, has the bar, the header and the sidebar to the foot of the window. The bars of the five high contrast pages are identical to each other.

By width, in the scrolled captures:

| Width | In place |
| --- | --- |
| 1440 | Scope bar with "Exit admin", sidebar to the foot, header with the breadcrumb, the chevrons and the three decisions, tab row on Policy, save bar when a change is unsaved |
| 1024 | The same with the icon rail |
| 834 | Scope bar, rail, header with breadcrumb and chevrons, tab row on Policy, "Decide" at the foot of the case page |
| 390 and 320 | Scope bar, header, tab row on Policy, "Decide" at the foot of the case page |

Across the 1,224 captures at the five widths: outside dialogs, where the scrim lies over an intact bar, outside pages of the project shell, which have no bar, outside high contrast, which has its own colours, and outside the two tooltip states of [section 7](#7-later), the scope bar is identical in every capture. The four captures at 1680 and 720 have it. No capture of this round shows the frame moved.

Not checked here, and accepted from the record: the wheel, touch and `Tab` runs themselves, and Firefox and WebKit. The browser's own "Find in page" was outside the record's check. If the document is as tall as the window, as the record measures, there is nothing for it to move.

## 3. The should-fix items of the sixth review

| Item | Verdict | Seen in |
| --- | --- | --- |
| N58 A cut name that still wraps at 320 | **Fixed.** "che…scan.txt", "arc…test.com", "dia…stic.bin": cut in the middle, one line each, also behind the menu. Whole at 390 | `mod-restricted-320-light`, `mod-restricted-menu-320-dark`, `mod-restricted-390-light` |
| N59 Three loading states of the same eight bars | **Fixed.** The case page loads as a title block, the reach line, two sections and the rail. Policy loads as headed groups. Restricted objects loads as a title, a header and rows. Two counts differ from the contract: [section 7](#7-later) | `mod-case-loading-1440-light`, `-390-dark`, `mod-policy-loading-1440-light`, `-834-dark`, `-320-light`, `mod-restricted-loading-1440-light`, `-390-light` |
| N60 Error states without a request id | **Fixed.** "This case could not be read." and "Restricted objects could not be read.", the request id in mono with a copy button, and "Try again" once | `mod-case-error-390-light`, `-834-light`, `-1440-dark`, `mod-restricted-error-320-dark`, `-834-light` |
| N61 A 12-hour time, and two forms for two errors | **Fixed.** "Too many attempts. Try again at 15:45." with the icon and the place of "The password is wrong." No "AM" or "PM" in any capture | `mod-step-up-rate-390-*`, `-320-light`, `mod-step-up-wrong-390-light`, `-320-dark` |
| N62 The server's fragment under the retention field | **Fixed.** "Enter 1 to 3,650 days." on one line, clear of the unit | `mod-policy-422-1024-light`, `-390-light`, `-320-dark` |
| N63 "Columns" alone on a second row | **Fixed at 1024 and 834, open at 1440.** At 1024 and 834 the field takes the second row with the reload button and "Columns" at its end. At 1680 everything is one row. At 1440 "Columns" stands alone on the second row: [section 6](#6-what-stays-open) | `mod-queue-1024-light`, `mod-queue-834-light`, `mod-queue-wide-1680-light`, `mod-queue-1440-*` |
| N64 "Filters · 0" | **Fixed.** "Filters" with nothing active, then "Filters · 1", "· 2" and "· 4" | `mod-queue-390-dark`, `mod-queue-filters-320-light`, `mod-queue-filtered-390-dark`, `mod-empty-390-dark` |
| N65 "Report 1 report" | **Fixed.** One fact with its icon: "1 report", "3 reports", or "Scanner". It stands clear of the opening time, and takes its own line at 320 | `mod-case-1440-light`, `mod-case-834-light`, `mod-case-390-dark`, `mod-case-previous-320-dark` |
| N66 Two things to press that did not look it | **Fixed.** "All cases of this organization" is an underlined link. "3 new cases" is a button of the toolbar, beside the field | `mod-case-evidence-1440-light`, `-834-dark`, `-390-light`, `mod-queue-new-390-*`, `-834-light`, `-1440-dark` |
| N67 The storage key in six uneven lines | **Fixed.** Five full lines of 22 characters and a rest in the rail at 1440, two lines at 834, lines that fill at 390 and 320 | `mod-case-evidence-1440-light`, `-834-dark`, `-390-light`, `-320-dark` |
| N68 Two rows of the details sheet without a label | **Fixed.** "Slug · north-studios" and "Suspended · 27 Dec 2026, 15:32 UTC", in the form of "Owners disabled · 2" | `mod-suspensions-details-390-dark`, `-320-light` |
| N69 Words that differ from the contract | **Fixed**, with one exception that is accepted: [section 4](#4-n69-the-ruling). The four sentences are in every capture of their states, and "including links already sent" and "To change that" are in none | `mod-policy-review-*`, `mod-policy-ceiling-*`, `mod-give-statement-*`, `mod-decision-refused-*` |
| N70 "Try again" on a filter the server refuses | **Fixed.** "Clear filters" | `mod-error-1440-light`, `-1024-dark`, `-390-light` |
| N71 "Mixed alphabets" in the caution tone | **Fixed.** An icon and the words in `text-secondary` | `mod-case-mixed-390-light`, `-834-light`, `-1440-dark` |

## 4. N69: the ruling

**The exception is accepted.** It is what the sixth review asked for: "If a refusal can be true while Parcel holds a copy, the contract's sentence is the one to change, and that is to be said."

The code says so. "Quarantine object" answers `object_gone` whenever the object is not in its bucket, and that is also the case when Parcel kept a copy. "Remove object" and "Place legal hold" answer it only when the object is neither in the bucket nor kept (`actions.go`, `quarantine`, `remove`, `placeHold`). So ", and Parcel holds no copy." is true for two decisions and can be false for the third. A sentence that may be false about where evidence is does more harm than a shorter one.

The words, for the build and for the contract:

| Decision | Refusal `409` `object_gone` | Offer |
| --- | --- | --- |
| Quarantine object | The object is no longer in the bucket. | Reload case |
| Remove object, Place legal hold | The object is no longer in the bucket, and Parcel holds no copy. | Reload case |

The build has both (`Decision.tsx`). The second is captured in `mod-decision-refused-*`. The first has no capture and was read in code.

Nothing is added to the first sentence. The answer does not say which of the two is true, and "Reload case" shows it in the row "Kept" of the page.

The other three parts of N69 are word for word the contract's:

- "Nothing leaves this instance without a sign-in. Public buckets and signed download links answer 403 with the next request, also links that were already sent. Members keep their previews."
- "… This page can only choose something stricter. To loosen it, change the variable and restart Parcel."
- "What you checked: the zone, and the address that receives Cloudflare's notifications. For example: On for files.example.com. abuse@example.com reads the emails. It goes into the audit log with your name, the time and the address you sent it from, and cannot be changed later."

## 5. Version 0.7

All ten are as the contract has them. Each was seen at 390 and 320, and twelve of the dialogs also at 1440 and 834.

| | Verdict | Seen in |
| --- | --- | --- |
| Z7 A decision pressed on a case that changed | **As 0.7.** "This case changed since this page loaded it.", then "Category is now Copyright, and severity is now Routine." and "2 new reports." No button in the callout, the confirming button enabled, no "Not saved." | `mod-decision-open-changed-*` |
| Z8 The refusal `case_changed` | **As 0.7.** "Not saved. This case changed while this dialog was open.", then what changed: "A legal hold was placed." The confirming button is disabled until "Review decision again". After it the callout keeps its lines and loses its button, and the confirming button is enabled. In "Suspend organization" the notice and the checkbox are kept and the typed slug is empty | `mod-decision-changed-*`, `mod-decision-reviewed-*`, `mod-decision-suspend-changed-*` |
| Z9 A decision that no longer applies | **As 0.7.** Pressed on the page: a dialog titled "Case 9e636676 changed" with the lines, "Dismiss case no longer applies." and "Close" alone. After a refusal: the callout ends with that sentence, the note stays, "Close" alone | `mod-decision-obsolete-*`, `mod-decision-obsolete-refused-*` |
| Z10 The tone of a refusal | **As 0.7.** Every `409` seen is caution: a decision, a lift, the review, "Give attestation". No answer is danger | `mod-decision-refused-*`, `mod-suspension-changed-*`, `mod-give-forbidden-*`, `mod-decision-no-answer-*` |
| Z11 A lift refused | **As 0.7.** One callout: "Not lifted. This organization was suspended again after this list was loaded." and "The suspension now in force began 27 Dec 2026, 15:32 UTC, from case d89c8772.", the reference in mono. `404`: "This suspension was already lifted." Neither has a confirming button | `mod-suspension-changed-*`, `mod-suspension-lifted-*` |
| Z12 A lift without an answer | **As 0.7.** "Parcel got no answer. The suspension may have been lifted." in danger, and "Lift suspension" stays | `mod-suspension-no-answer-*` |
| Z13 `idempotency_in_progress` | **As 0.7**, as far as a still can say. The state after the limit is the row "No response" with the confirming button enabled. The limit of 30 seconds is in `client.ts`, and the record measured 30.28 seconds with one key | `mod-decision-timeout-*` |
| Z14 The rebuilt review | **As 0.7.** "Retention · 90 days → 45 days. Your change is not sent." with "Nothing is left to save." and "Close" alone. "Retention · 65 days → 120 days. The same as your change." with the other change still to save. A setting this person did not touch has no ending. After a lost answer and "Reload policy": "The same as your change.", "Nothing is left to save.", "Close" | `mod-policy-conflict-*`, `mod-policy-same-*`, `mod-policy-changed-*`, `mod-policy-no-answer-*`, `mod-policy-reloaded-*` |
| Z15 `policy_changed` inside "Give attestation" | **As 0.7.** "Not saved. The policy was changed at 15:50 UTC, after you opened this page." with the statement kept and "Give attestation" offered again. Or the callout ends "An attestation can no longer be given here.", with "Reload policy" and "Close" alone. No answer: the danger callout, and after the reload the page with the record | `mod-give-changed-*`, `mod-give-changed-blocked-*`, `mod-give-no-answer-*`, `mod-give-reloaded-*` |
| Z16 The Policy page under an attestation | **As 0.7.** The second line with the `warning` icon and "Weaker": "An attestation is in effect. With this off, files in public buckets are served without any scan." The review of that change ends "The attestation keeps public buckets open, and their files are then served without any scan." | `mod-policy-attested-*`, `mod-give-reloaded-*`, `mod-policy-attested-review-*` |

The nine capture groups that 0.7 added to section 17.1 are all present: the dialog on a changed case; `case_changed` before and after "Review decision again"; a decision that no longer applies, both ways; a decision without an answer while the connection is up, with its button enabled; the three answers to a lift; the three endings of the rebuilt review; `policy_changed` inside "Give attestation", both outcomes; a save without an answer and what "Reload policy" shows; the Policy page under an attestation.

The sentences of the build before 0.7 are in no capture: "Review it before deciding again", "Review it before lifting it", "The current suspension started".

## 6. What stays open

### N63 at 1440. "Columns" stands alone on a second row

`mod-queue-1440-*`, `mod-queue-category-1440-light`, `mod-queue-contrast-1440-light`, `mod-queue-empty-1440-dark`, `mod-queue-filtered-1440-*`, `mod-queue-focus-1440-dark`, `mod-queue-menu-1440-dark`, `mod-queue-new-1440-dark`, `mod-empty-1440-dark`, `mod-error-1440-light`, `mod-loading-1440-dark`, `mod-offline-1440-dark`.

At 1440 the four menus, the reference field and the reload button fill the first row of the toolbar, and "Columns" stands alone at the left of a second row. It is the defect N63 described at 1024, at another width. At 1680 the six controls share one row. At 1024 and 834 the field shares the second row with the reload button and "Columns", which is what was asked.

What I can say of the reason, from the capture and the style sheet: the field has a least width of 22rem from 768 px up (`Queue.module.css`), and by my measure of the still the six controls then miss the content column of 1440 by a few pixels. With longer values in the menus, as in `mod-queue-filtered-1440-*`, they miss it by more.

It does not hold the area. The rank of the earlier reviews holds an area for a defect that breaks a control or a row at an approval width, or that tells a person something the contract does not allow. Here every control is whole, named and in reach, and the row wraps as it does at 1024 with one control on the wrong side of the wrap. N47 of the fifth review was the same kind of thing at two approval widths, and it was a should-fix.

It is still the default state of the first page of the area at the desktop width, and it reads as an accident.

Wanted:

- From `md` up "Columns" is never alone on a row. It ends the row that holds the reference field, as at 1024, or it ends the first row, as at 1680.
- That holds with the default values and with the longest values of the four menus, and with "3 new cases" in the row.
- Shown by `mod-queue-1440-*`, `mod-queue-filtered-1440-*` and `mod-queue-new-1440-*`, light and dark.

No eighth review is needed for it. The six retakes say whether it is done.

## 7. Later

New in this review. None of it was asked before, none of it blocks, and none of it is counted against this round.

| | What | Seen in |
| --- | --- | --- |
| L1 | The tooltip of `‹` and `›` opens upward and lies over "Exit admin" in the scope bar while it shows, at every width. A tooltip that opens downward leaves the bar whole | `mod-case-next-*`, `mod-case-previous-*` |
| L2 | At 320 the save bar of Policy breaks its count, "1 unsaved change" or "2 unsaved changes", into two lines beside its two buttons | `mod-policy-types-320-light`, `mod-policy-checking-320-dark`, `mod-policy-422-320-dark` |
| L3 | The skeleton of Policy has four groups where the page has five and the contract says five. The skeleton of Restricted objects has six rows where the contract says eight | `mod-policy-loading-*`, `mod-restricted-loading-*` |
| L4 | The rule that fixes N57 is on the instance shell. The shared scroll class has none. Whether a page of the project shell can be moved in the same way was not measured by the record and cannot be seen here, because no capture of a project page is scrolled. One measurement on Restricted objects and on a long bucket list answers it | `Admin.module.css`, `packages/ui/src/base.css` |
| L5 | No test in `web/tests` mentions scrolling. One check that the document's offset is zero after `Tab` has reached the last control of the case page and of Policy keeps N57 from coming back | `web/tests/` |
| L6 | The refusal of a quarantine with `object_gone` has no capture. One state closes it | `Decision.tsx` |
| L7 | A filter the server refuses shows the server's fragment in lower case: "organization id must be a UUID". It is the kind of sentence N62 replaced for the retention field | `mod-error-*` |

## 8. Owed by the contract

DESIGN.md is revised separately. These are for its next version.

- The row `409` `object_gone` of the decisions becomes the two rows of [section 4](#4-n69-the-ruling).
- The toolbar of the queue: say that "Columns" ends the row that holds the reference field, so that N63 is a rule and not a finding.
- "Mixed alphabets": the build now has the form the sixth review asked for. The contract still has no words for it.
- How the facts of a title block are parted: the build parts them by space and gives a fact its own line at 320. That is right and should be written down.
- A refusal's offer stands under its text at every width. The sixth review asked for it below `sm` only. The build's choice is the better rule.
- Carried from the sixth review and unchanged: the sort menu without an icon, the struck-through disabled option of a segmented control, the lock line for a limit of `disabled`, the decisions that collapse into "Decide" at 834, events signed "Parcel", and the two links that open the repository until the documentation is published.

## 9. Notes on the QA record

- Its entry for N63 names the capture at 1024 and is right for that width. The captures of the same pass at 1440 show the row of section 6. The contact sheets of all 129 states did not catch it.
- Its entry for N59 says the loading state follows the policy's groups. It follows four of five.
- Its count is right: 1,178 files of this round and 50 kept, 1,228 in all, every one the size of its window.
- Its answer to N57 is what the sixth review asked for: how the state arose, that a person could reach it, the fix, the measurements, and retakes by the wheel and by the keyboard.

## 10. Verdict per area

| Area | Verdict |
| --- | --- |
| Instance scope: bar, sidebar, rail, ink accent, breadcrumb, scope line of dialogs | Approved, scrolled pages included |
| Queue, with its filters, row menu, focus, new cases, empty and error states | Approved at 1024, 834, 390, 320 and 1680. Approved at 1440 with N63 open |
| Case page, top and scrolled: evidence, uploader, organization, long report, copyright report | Approved at five widths |
| Case page: loading, error, offline, missing, mixed alphabets | Approved |
| The six decision dialogs, Decide sheet, results, counter | Approved |
| Refusals inside dialogs | Approved at five widths |
| Decisions on an outdated case, a decision without an answer, the 30 second limit | Approved |
| Suspensions, with menu, details sheet, empty state and disabled owners | Approved at five widths |
| Lifting a suspension: changed, already lifted, without an answer | Approved |
| Scanners | Approved |
| Policy page, top and scrolled, with its `422`, type list and size states | Approved at five widths |
| Policy page under an attestation, and where the server forbids one | Approved |
| Policy review, result, the states of version 0.6, the rebuilt review | Approved |
| Give and withdraw attestation, with their refusals | Approved |
| Sign in again for instance administration | Approved |
| Restricted objects, overview rows, bucket callout | Approved at five widths |
| "Create bucket" and "Create signed URL" with sharing closed | Approved in the sixth review, unchanged |
| Permission denied, missing case | Approved |

## 11. Verdict

**The Moderation area: APPROVED.**

There is no must-fix list.

What is closed:

- N56 and N57, the two items that held the area.
- N58 to N62, N64 to N71: thirteen should-fix items.
- Z7 to Z16 and the nine capture groups of version 0.7.
- The exception on N69: accepted, with its words in section 4.

What is open, and does not hold the area:

1. **N63 at 1440.** "Columns" stands alone on a second row of the queue's toolbar in every state of the queue at that width. Wanted before the next capture pass, with six retakes.

Then the seven items of section 7, in any order, and the six lines of section 8 in the next version of the contract.

The rules of the area hold: metadata only in the instance scope, outside text as text, no default decision, a note with every decision, icon and word for severity and status, the scope bar on every page. They were not the subject of this review and nothing seen in 1,228 captures goes against them.
