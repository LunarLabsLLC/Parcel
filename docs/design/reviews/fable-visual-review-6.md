# Sixth visual review: the Moderation area, second round

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | By GPT-6.3 Astra: the 1,028 captures of the second Moderation round in [`screens/`](screens/) (`mod-*`), with their mapping in the [QA record](astra-qa.md#moderation-round-2) |
| Previous review | [Fifth visual review](fable-visual-review-5.md) |
| Contract | [DESIGN.md](../DESIGN.md) version 0.7. It moved from 0.6 to 0.7 with this review: see [section 9](#9-what-version-07-asks-that-this-build-does-not-have-yet) |
| Verdict | **The Moderation area is NOT APPROVED**, by two items: [N56 and N57](#7-must-fix). All 26 findings of the fifth review that carry a number of mine, N36 to N55 and Z1 to Z6, are fixed, and the ten capture groups that were owed are there |

Everything the fifth review asked for was done. The three defects that held the area are gone, the seventeen smaller ones are gone, the review of a policy change reads as version 0.6 wrote it, and every state that had no capture has one. The rules of the area hold in 1,028 captures.

Two things in the new captures hold the area. A refusal inside a dialog puts its button beside its text on a phone, which breaks the name of a variable in the middle at 390 and leaves a column of one word per line at 320. And every capture of a scrolled page shows the frame moved out of the window, the scope bar first. Either the build lets the scope bar leave the window, or these captures do not show what a person sees. In both cases the scrolled pages cannot be approved from them.

Version 0.7 of the contract was written while this build was reviewed, after the server's conditional changes. What it asks that the build does not show yet is in section 9. None of it is counted as a defect.

## 1. What was looked at

This review is from the captures. The interface was not run. Keyboard order, screen readers, Firefox and WebKit, the axe results, the 44 px targets and what the server answered are as the QA record reports them and were not checked here.

| Set | Coverage |
| --- | --- |
| `mod-*` | 1,028 files, 114 states. Most states have ten captures: 1440, 1024, 834, 390 and 320, light and dark. States that exist on a phone only have four (`mod-queue-details`, `-queue-filters`, `-restricted-details`, `-suspensions-details`, `-suspensions-menu`), `mod-decide` has six, `mod-case-menu` four at 1440 and 1024, `mod-queue-wide` two at 1680, `mod-suspensions-landscape` two at 720, and seven `-contrast` pairs at 1440 |
| Sizes | 1440 × 900, 1024 × 900, 834 × 1112, 390 × 844, 320 × 800 |

How they were looked at:

- Every finding of the fifth review was checked in the captures the QA record names for it and in at least one other width, at full size.
- Every state was seen in a contact sheet at one to three widths. Where a sheet showed a difference the capture was opened. Not all 1,028 were read at full size.
- All 1,028 captures were turned into text with Tesseract. That text was searched for addresses, for "Preview", "Download", "Open object" and "Thumbnail" on pages of the instance scope, for "Not sent", for 12-hour times, for the scope bar's words in every state, and for the sentences that versions 0.6 and 0.7 give. It is a check across the set and not the source of any verdict.
- Code was read to say what a capture shows and where 0.7 differs from the build: `web/src/admin/cases/Decision.tsx`, `web/src/admin/Scope.tsx`, `web/src/admin/lists/Suspensions.tsx`, `web/src/admin/policy/`, `web/src/api/client.ts`, and the frame in `web/src/admin/Admin.tsx` with its styles.

## 2. The three must-fix items of the fifth review

| Item | Verdict | Seen in |
| --- | --- | --- |
| N36 The Findings table breaks words on a phone | **Fixed.** A finding is a block: scanner and time on one line, the label whole in mono under them. Nothing breaks inside a word at 390 or 320 | `mod-case-scanner-390-light`, `-390-dark`, `-320-light` |
| N37 On a phone "Lift suspension" is an unnamed icon | **Fixed.** The row keeps the organization and the date, and a `3-dots-more` menu with "Suspension details", "Open case" and "Lift suspension" as words. The details sheet holds the case as a link, "Owners disabled · 2", the notice and the reason. `shield-tick` is gone from this action. The 44 px target is in the QA record and cannot be measured in a still | `mod-suspensions-390-*`, `mod-suspensions-menu-*`, `mod-suspensions-details-*` |
| N38 The sort menu's label is cut at 834 | **Fixed.** "Sort · Most severe first" is whole at 834 in the queue and in its loading, offline, empty, error and category states. No label of the toolbar is cut at 1440, 1024, 390 or 320 | `mod-queue-834-*`, `mod-loading-834-*`, `mod-offline-834-*`, `mod-empty-834-*`, `mod-error-834-*`, `mod-queue-category-834-*` |

One note on the QA record: its link for N36 "after a decision", `mod-case-decided-320-dark`, has no finding inside its viewport. The fix is shown by `mod-case-scanner-*`.

## 3. The should-fix items of the fifth review

All seventeen are fixed.

| Item | Verdict | Seen in |
| --- | --- | --- |
| N39 Permission and missing case | **Fixed.** The permission state stands in the person's project shell with the lock, "Permission required" and "Back to project". The missing case stands in the scope's shell: "Resource unavailable", "This case does not exist.", "Back to queue" | `mod-denied-*`, `mod-case-missing-*` |
| N40 Sheets taller than the phone | **Fixed.** The body scrolls under buttons that stay in place | `mod-give-390-*`, `mod-give-320-*`, `mod-give-statement-*`, `mod-suspend-390-*` |
| N41 Previous and next | **Fixed.** One pair of chevrons. The tooltips "Next case (j)" and "Previous case (k)" are captured | `mod-case-next-*`, `mod-case-previous-*` |
| N42 Badges of the title block | **Fixed.** Three badges of 20 px. The hold is on the sunken ground with the strong border | `mod-case-hold-*` |
| N43 References in mono | **Fixed.** The typed field and every short reference | `mod-remove-*`, `mod-release-*`, `mod-dismiss-kept-*`, `mod-queue-details-*` |
| N44 The organization's name in titles | **Fixed.** `Suspend organization "Mira Evans"?` with "Type `mira` to confirm", and `Lift the suspension of "North Studios"?` | `mod-suspend-*`, `mod-lift-*` |
| N45 Filter tags | **Fixed.** "Status: All". No tag without a value | `mod-queue-filtered-*`, `mod-error-*` |
| N46 One treatment for the four menus | **Fixed.** "Status · Open", "Category · All", "Legal hold · Any", "Sort · Most severe first". On phones: "Filters", the sort menu and the reference field, with the filters in a sheet | `mod-queue-1024-*`, `mod-queue-390-*`, `mod-queue-filters-*` |
| N47 A separator starts a line | **Fixed**, by leaving the separators out. See N65 for what that left | `mod-case-390-*`, `mod-case-834-*` |
| N48 Label over value on phones | **Fixed** for "Sharing now", the record and the rows of the review | `mod-policy-390-*`, `mod-policy-attested-390-*`, `mod-policy-review-390-*` |
| N49 Suspensions table | **Fixed.** The header is one line, the organization is whole at 1024, Reason shows at 1440 only, the case is underlined | `mod-suspensions-1440-*`, `mod-suspensions-1024-*` |
| N50 Restricted objects table | **Fixed.** The operator's message shows at 1440 only, names are whole at 1024, the bucket is underlined | `mod-restricted-1440-*`, `mod-restricted-1024-*` |
| N51 Button sizes of the sign-in | **Fixed.** One height | `mod-step-up-*` |
| N52 A callout that links to its own page | **Fixed** on Policy and on Scanners | `mod-policy-ceiling-*`, `mod-policy-needs-hash-*`, `mod-scanners-*` |
| N53 Small things of the policy page | **Fixed.** Help under the label, the lock on the first line, variables in code, the record's spacing, one baseline, and the size controls stay while "No limit" is ticked | `mod-policy-1440-*`, `mod-policy-ceiling-*`, `mod-policy-attested-*`, `mod-policy-review-*`, `mod-policy-upload-*` |
| N54 The row after a refused signing | **Fixed.** The row reads "Quarantined" behind the dialog and after it | `mod-signed-link-closed-*`, `mod-signed-refreshed-*` |
| N55 Which address the statement records | **Fixed.** "… with your name, the time and the address you sent it from". The contract's example sentence is not there: N69 | `mod-give-*` |

## 4. Version 0.6

| Item | Verdict | Seen in |
| --- | --- | --- |
| Z1 The block in the review of a policy change | **Fixed.** Headed "Sharing after this change" with "Closes links" once. States with their glyph in the words "Open", "Open after a check" and "Closed". Only numbers that are not zero. "Previews in the app." in "Keeps working". "Checked 14:47 UTC" and "Check again". The states 0.6 added are captured: checking, checked, "Not saved. Sharing changed while this review was open.", "Not saved. Too many checks in a row. Try again in 2 seconds.", a failed second check, "Save without a check", and the result | `mod-policy-review-*`, `-checking-*`, `-checked-*`, `-sharing-changed-*`, `-429-*`, `-recheck-failed-*`, `-unchecked-*`, `-saved-*` |
| Z2 "Sharing now" | **Fixed.** "Signed links", and "2 buckets of 1 organization are set to public." | `mod-policy-*` |
| Z3 Attestation while the server forbids it | **Fixed.** "Not permitted on this instance.", the lock, the reason with the variable in code, "Setup guide". A record from before reads "No effect." and names the withdrawal. The withdrawal of a record without effect has its primary button | `mod-policy-forbidden-*`, `mod-policy-forbidden-record-*`, `mod-withdraw-inactive-*` |
| Z4 "What it opens" | **Fixed.** "Open with the next request." stands before the number. Both results are captured | `mod-give-*`, `mod-given-*`, `mod-withdrawn-*` |
| Z5 "Create bucket" with public buckets closed | **Fixed.** Both sentences are the contract's | `mod-sharing-closed-bucket-*`, `mod-sharing-refused-bucket-*` |
| Z6 "Create signed URL" with download links closed | **Fixed.** "Download" is disabled, "Upload" is chosen, and the button works | `mod-sharing-closed-sign-*` |

## 5. The ten capture groups that were owed

All ten are present.

| | Group | Verdict |
| --- | --- | --- |
| 1 | The case page scrolled to its end | Present at five widths. "Evidence", "Uploaded by" with the address and a client string cut with an ellipsis, "Organization" with "All cases of this organization". The content is right. The frame around it is not where it belongs: N57 |
| 2 | Queue: focused row, row menu, tooltips, a `2xl` width, "3 new cases", "No open cases" | Present. The row menu holds no decision. Reports and Organization show at 1680 |
| 3 | Case: loading, error, offline, long report, copyright report, kept copy, decision menu, suspended organization | Present. "Show whole report" is there. The copyright report has "Work" and "Signed by", and hidden characters are drawn as `[U+202E]` and `[U+200B]`. The kept copy is dismissed with a typed reference and a danger button. In the menu, "Remove object" and "Suspend organization" are in the danger text |
| 4 | A refusal that keeps the dialog open; the counter | Present. The note is kept. "1,920 / 2,000" |
| 5 | Suspensions: empty, disabled owners | Present. "No organization is suspended." The lift names the two accounts |
| 6 | A scanner that cannot be reached, failing scans above zero | Present, with the area's callout and an icon beside the count |
| 7 | Policy: loading, offline, `422`, no scanner, type list, a largest size | Present. "Needs a scanner. None is configured." with a link to Scanners. "52,428,800 bytes" |
| 8 | "Sign in again": wrong password, `429`, pending | Present |
| 9 | Restricted objects: loading, error, row menu | Present |
| 10 | The area at 320 and in high contrast | Present. 320 is a full set. The seven high contrast pairs keep icon and word |

## 6. Moderation against its rules

They hold in every capture.

- No page of the instance scope shows, links to or downloads a reported object. The words "Preview", "Download", "Open object" and "Thumbnail" appear there only as "Can download" in the reach line, in the body of the quarantine dialog and in "Previews in the app."
- Outside text is text. The one address in 1,028 captures is `https://example.org/account.` inside a report, and it is not a link.
- No decision is the default, and a note goes with every decision.
- Severity and status are an icon and a word, also in high contrast.
- "Not sent" stands in no capture. A decision without an answer reads "Parcel got no answer. The decision may have been saved." in all ten captures of `mod-decision-no-answer`.
- The scope bar, the ink accent and the scope line of dialogs are on every page that is not scrolled. In the scrolled ones the bar is out of the window: N57.

## 7. Must fix

The rank is the one of the earlier reviews: a defect that breaks a control or a row at an approval width, or that tells a person something the contract does not allow. The approval widths are 1440, 834 and 390.

### N56. On a phone a refusal puts its button beside its text

`mod-give-forbidden-390-light`, `-390-dark`, `-320-light`; `mod-suspension-changed-390-light`, `-320-dark`; `mod-decision-refused-390-*`; `mod-decision-no-answer-390-*`.

The refusal of a dialog is one row: the sentence, then its offer. The button keeps its width and the sentence takes what is left.

- At 390, "Give attestation" refused by the configuration reads `PARCEL_CLOUDFLARE_ATTEST` and `ATION` on two lines. At 320 it reads `PARCEL_CLOUDFLA` and `RE_ATTESTATION`. The name of the variable is the one thing a person copies from this sentence.
- At 320, the refusal `suspension_changed` is a column of about 75 px with twelve lines of one or two words, beside "Reload suspensions". At 390 it is six narrow lines.
- The callout of `case_changed` in the same build puts its button under its text and reads well at every width (`mod-decision-changed-*`). Two forms of one thing stand in one area.

Fix:

- Below `sm` the offer stands under the text, as in the callout of `case_changed`. From `sm` up it may stay beside it.
- A name in `code` never breaks inside itself while a line can hold it. With the offer under the text, `PARCEL_CLOUDFLARE_ATTESTATION` has a line to itself at 390.
- One component draws every refusal of a dialog.

### N57. In every scrolled capture the frame has left the window

`mod-case-evidence-*`, `mod-case-report-*`, `mod-case-copyright-*`, `mod-case-contrast-1440-*`, `mod-policy-upload-*`, `mod-policy-types-*`, `mod-policy-largest-*`, `mod-policy-422-*`, `mod-policy-no-effect-*`, `mod-policy-no-scanner-*`, `mod-policy-attested-*`, `mod-policy-forbidden-*`, `mod-policy-forbidden-record-*`.

What the captures show:

- The scope bar, with "Instance administration" and "Exit admin", is in none of them, at any width.
- At 1440, 1024 and 834 the page header with the breadcrumb and the decisions is gone too, and on Policy the tab row.
- The sidebar ends above the bottom of the window, with a strip of bare ground under it. In `mod-case-evidence-1440-dark` it ends near y 790 of 900. In `mod-policy-upload-1440-light` near y 564. In `mod-case-contrast-1440-light` about 33 px are missing and the bar alone is gone. In `mod-case-report-834-light` about 270 px.
- At 390 the case header stays in place and only the bar is gone.

So the whole frame moved up by some amount, and not only the content inside it. The code says this cannot happen by scrolling: the bar, the header and the tabs stand outside the one element that scrolls. I have no verified explanation, and I do not offer a guess as one.

Why it holds the area: [section 15.18](../DESIGN.md) puts the scope bar across the top of the window on every page of the instance scope, and section 5 keeps the page header in place. If a person can bring the page into this state, they read an uploader's address with no mark of the scope and no "Exit admin", and the decisions of the case are out of reach. If a person cannot, these captures are not captures of the running interface, and the lower halves of the case page and the Policy page have no evidence.

Asked:

1. Say how the state arises: by the wheel, by a touch, by focus moving to a control low on the page, by "Skip to content", by a search on the page, or by the capture script alone.
2. If a person can reach it by any of these, fix it: only the content scrolls, at every width. Then show it: a capture after `Tab` has reached the last control of the case page and of the Policy page.
3. Retake the scrolled states the way a person scrolls, with the bar, the header and the tabs in place.

## 8. Should fix

None of these blocks approval. N58 is on screens that N56 retakes and is wanted in the same pass.

| Item | Defect | Evidence | Wanted |
| --- | --- | --- | --- |
| N58 | At 320 a name in Restricted objects is cut in the middle and still wraps: "che…scan.tx" and "t". It is whole or cleanly cut at 390 | `mod-restricted-320-*`, `mod-restricted-menu-320-*` | A name that is cut stays on one line |
| N59 | Three loading states are the same eight bars of two lengths. Section 11.12 asks for blocks at the size and position of the content, and section 15.19 for the title block, the reach line, two sections and the rail on the case page, and the groups on Policy | `mod-case-loading-*`, `mod-policy-loading-*`, `mod-restricted-loading-*` | The skeleton of each page's own layout |
| N60 | The error states of the case and of Restricted objects have no request id, and say "Try again" in the sentence and again on the button. On Restricted objects the sentence is "The project could not be read.", which names the project and not the list | `mod-case-error-*`, `mod-restricted-error-*` | Section 13: what failed, the request id in mono with a copy button, and "Try again" once. The filter error of the queue already has the id (`mod-error-*`) |
| N61 | "Too many attempts. Try again at 02:52 PM." The contract's sentence has a 24-hour time. This line has no icon, while "The password is wrong." has one | `mod-step-up-rate-*`, `mod-step-up-wrong-*` | "Try again at 14:52." One form for the two errors of this dialog |
| N62 | A wrong retention reads "must be from 1 to 3650", the server's fragment, wrapped under the number field | `mod-policy-422-*` | A sentence in the interface's words on one line, such as "Enter 1 to 3,650 days." |
| N63 | At 1024 "Columns" stands alone on a second row of the toolbar, and the reference field is about 244 px, narrower than a reference | `mod-queue-1024-*`, `mod-error-1024-*` | The field takes the second row with "Columns" at its end, or "Columns" ends the first row |
| N64 | On phones the button reads "Filters · 0" | `mod-queue-390-*`, `mod-queue-320-*` and the queue's other states at those widths | No count while none is active. A zero says nothing, as in the review block |
| N65 | The facts under the key read "Opened 27 Dec 2026, 14:43 UTC", an icon with "Report", then "1 report": "Report 1 report". N47 took the separators out and nothing parts the facts now | `mod-case-1440-*`, `mod-case-390-*` | One fact where the source and the count say the same. Facts apart by more than a word's space |
| N66 | "All cases of this organization" is bold grey text without an underline, in a scope whose links are underlined since N49 and N50. "3 new cases" does not look like something to press | `mod-case-evidence-*`, `mod-queue-new-*` | The first as a link. The second as a button of the toolbar |
| N67 | The storage key wraps after its hyphens into six lines of uneven length in the rail | `mod-case-evidence-1440-*` | It breaks after a slash first and then anywhere, so that lines fill |
| N68 | In the details sheet of a suspension the slug and the date stand without labels above labelled rows | `mod-suspensions-details-*` | A label for each, as for the rows under them |
| N69 | Words that differ from the contract. The consequence of "Off" reads "including links already sent" and leaves out "Members keep their previews." The lock line ends "To change that" where the contract has "To loosen it". The help of the Statement field has no example. The refusal `object_gone` reads "The object is no longer in the bucket." without ", and Parcel holds no copy." | `mod-policy-review-*`, `mod-policy-ceiling-*`, `mod-give-*`, `mod-decision-refused-*` | The contract's sentences. If a refusal can be true while Parcel holds a copy, the contract's sentence is the one to change, and that is to be said |
| N70 | A filter the server refuses offers "Try again", which sends the same filter | `mod-error-*` | "Clear filters" |
| N71 | The mark "Mixed alphabets" beside a name is in the caution tone. It is a fact about a name and not a finding | `mod-case-mixed-*` | No tone: an icon and the words in `text-secondary`. The contract has no brief for it: section 10 |

## 9. What version 0.7 asks that this build does not have yet

The server now refuses a decision, a save of the policy, its dry run and the lifting of a suspension when they were made on an outdated version, and answers a repeated request with the state as it is ([ADR 0007](../../adr/0007-content-moderation.md#decisions-on-outdated-facts)). DESIGN.md 0.7 describes what a person reads then. The build was made before that text. It already sends the versions and the keys, and its three conflict dialogs are captured. These rows are the difference. They are not defects of this round.

| | Place | The build | Version 0.7 |
| --- | --- | --- | --- |
| Z7 | A decision pressed on a case that changed | The dialog opens with "Not saved. This case changed. Review it before deciding again." and a disabled confirming button, although nothing was sent. Read in `Decision.tsx`; no capture tells this state from the refusal | "This case changed since this page loaded it.", then what is different. No button in the callout, the confirming button enabled, and never "Not saved." |
| Z8 | The refusal `case_changed` | "Not saved. This case changed. Review it before deciding again.", then the state as it is: "Malware · Open · 0 reports · 1 finding", "On legal hold". After "Review decision again" the callout is gone. The checkbox of "Suspend organization" is cleared | "Not saved. This case changed while this dialog was open.", then the lines of "What is different", which say what changed and not what is. The callout keeps its lines after "Review decision again" and loses only its button. The checkbox is kept; the typed confirmation is emptied |
| Z9 | A decision that no longer applies | Pressed on the page: nothing opens. After a refusal: the callout without a button and a disabled confirming button | A dialog titled "Case 4f9c21d8 changed" with the lines, "Dismiss case no longer applies." and "Close" alone. After a refusal the callout ends with that sentence, the note stays read only, and "Close" stands alone |
| Z10 | The tone of a refusal | `case_changed` is caution. Every other `409` is danger, like a request without an answer | Every `409` is caution, because the server answered correctly. Danger is for no answer and for an error of the server |
| Z11 | Lifting refused with `suspension_changed` | "The current suspension started 27 Dec 2026, 14:43 UTC for case f8792ba3. Review it before lifting it." above a callout with the server's sentence. "Lift suspension" is there, disabled. The answer `404` has no capture | One callout: "Not lifted. This organization was suspended again after this list was loaded." and "The suspension now in force began 27 Dec 2026, 14:43 UTC, from case f8792ba3." No confirming button. `404`: "This suspension was already lifted." |
| Z12 | A lift without an answer | "Parcel got no answer. The change may have been saved." Read in `Scope.tsx` and `Suspensions.tsx`; not captured | "Parcel got no answer. The suspension may have been lifted." |
| Z13 | `409` `idempotency_in_progress` | Sent again with the same key, without an end. Read in `client.ts` | Sent again with the same key for 30 seconds at most. Then it is "No response" |
| Z14 | The rebuilt review of a policy change | "Changed since you opened this page" with the setting, the old value and the new one. No line says what became of this person's own change | The line ends "Your change is not sent." or "The same as your change." When nothing is left: "Nothing is left to save." and "Close" alone |
| Z15 | `policy_changed` inside "Give attestation" | Not captured | "Not saved. The policy was changed at 09:31 UTC, after you opened this page." The statement is kept. Either "Give attestation" again, or "An attestation can no longer be given here." without a confirming button |
| Z16 | The Policy page under an attestation | One line under the checkbox for public objects | A second line with the `warning` icon and "Weaker": "An attestation is in effect. With this off, files in public buckets are served without any scan." The review of that change says the same when the dry run reports the attestation in effect |

Already as 0.7 has it:

- The caption under "While an object has no scan result" is word for word "No effect now. This setting counts only while public sharing is set to Without a hash check." (`mod-policy-no-effect-*`, `mod-policy-attested-*`). The caption of 0.6 is in no capture.
- "Parcel got no answer. The decision may have been saved." with "Reload case", in the danger tone (`mod-decision-no-answer-*`).
- The rebuilt review begins "Not saved. The policy was changed at 14:47 UTC, after you opened this page. This review uses the policy as it is now." (`mod-policy-changed-*`).

Captures that 0.7 adds to section 17.1 of the contract:

1. The dialog that opens on a changed case, apart from the refusal.
2. `case_changed` before and after "Review decision again", with the lines of "What is different".
3. A decision that no longer applies, pressed on the page and after a refusal.
4. A decision without an answer while the connection is up. `mod-decision-no-answer-*` was taken offline, so its confirming button is disabled for that reason, and the capture cannot show that the button stays.
5. `suspension_changed` and `404` in the words of 0.7, and a lift without an answer.
6. The review with "Your change is not sent.", with "The same as your change." and with "Nothing is left to save."
7. `policy_changed` inside "Give attestation", in both outcomes.
8. A save without an answer, and what "Reload policy" shows then.
9. The Policy page under an attestation with the second line.

## 10. Owed by the contract

DESIGN.md is revised separately. These are for its next version.

- "Mixed alphabets" (N71): the build marks a name that mixes scripts. The contract briefs the markers for hidden characters and says nothing of this one. It is a good idea and needs its words, its icon and its tone.
- The sort menu has no `sort` icon. With "Sort · " in front of the value none is needed. Accepted as captured.
- A disabled option of a segmented control is drawn struck through. Accepted here. Section 11 should say what a disabled option looks like everywhere.
- N47 was closed by leaving the separators out of the title block. The contract should say how the facts of a title block are parted (N65).
- The lock line for a limit of `disabled` has no words in the contract. The build's "Public sharing cannot be turned on from this page." is right and should be written down.
- Carried from the fifth review and unchanged: the decisions collapse into "Decide" at 834 as well; the system's events are signed "Parcel"; "Legal duties" and "Setup guide" open the repository until the documentation is published.

## 11. Verdict per area

| Area | Verdict |
| --- | --- |
| Instance scope: bar, sidebar, rail, ink accent, breadcrumb, scope line of dialogs | Approved on every page that is not scrolled. Scrolled pages: held by N57 |
| Queue, with its filters, row menu, focus, new cases, empty and error states | Approved at five widths |
| Case page, top of the page | Approved at five widths |
| Case page, scrolled: evidence, uploader, organization, long report, copyright report | Content approved. Held by N57 |
| The six decision dialogs, Decide sheet, results, counter | Approved |
| Refusals inside dialogs | Blocked at 390 by N56. Their tone and words: Z10 |
| Decisions on an outdated case, a decision without an answer | Held for Z7 to Z9 and Z13 |
| Suspensions, with menu, details sheet, empty state and disabled owners | Approved at five widths |
| Lifting a suspension that changed | Held for Z11 and Z12, and by N56 |
| Scanners | Approved |
| Policy page, top of the page | Approved |
| Policy page, scrolled | Content approved. Held by N57. Under an attestation: Z16 |
| Policy review, result, the states of version 0.6 | Approved. The rebuilt review: Z14 |
| Give and withdraw attestation | Approved, except the refusal on phones (N56). Z15 is owed |
| Sign in again for instance administration | Approved. N61 is wanted |
| Restricted objects, overview rows, bucket callout | Approved at 1440, 1024, 834 and 390. N58 at 320 |
| "Create bucket" and "Create signed URL" with sharing closed | Approved |
| Permission denied, missing case | Approved |

## 12. Verdict

**The Moderation area: NOT APPROVED.** Must-fix list:

1. **N56** On a phone a refusal inside a dialog puts its button beside its text. At 390 the variable `PARCEL_CLOUDFLARE_ATTESTATION` breaks inside its name, and at 320 the refusal `suspension_changed` is a column of one or two words per line.
2. **N57** In every scrolled capture the scope bar is out of the window, and at 1440, 1024 and 834 the page header and the tabs with it. Say how that arises, fix it if a person can reach it, and retake the scrolled states.

What is closed: N36 to N55 and Z1 to Z6 are fixed, all 26, and the ten capture groups are present. They need no second look.

Wanted in the same pass: N58, and the retakes of N57 at 1440, 834 and 390 in light and dark.

Next work, and not a condition of this verdict: Z7 to Z16 of section 9 with their captures. The places they touch stay held until they are captured.

A seventh review looks at the refusals of N56 at 390 and 320, the answer to N57 with its retakes, and the states of section 9: about a hundred captures. The rules of the area hold and are not looked at again.
