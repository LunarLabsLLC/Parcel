# Fifth visual review: round 5 and the Moderation area

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | By GPT-6.3 Astra: the 80 captures of round 5 and the 382 captures of the Moderation build in [`screens/`](screens/) (`mod-*`), with their mapping in the [QA record](astra-qa.md#moderation-build) |
| Previous review | [Fourth visual review of the first web slice](fable-visual-review-4.md) |
| Contract | [DESIGN.md](../DESIGN.md) version 0.6. It changed while this review was written: see [section 7](#7-what-version-06-asks-that-this-build-does-not-have-yet) |
| Verdict | **(A) The earlier slice is APPROVED.** N30 is fixed, and so are N31 to N35. **(B) The Moderation area is NOT APPROVED**, by three defects at approval widths: [N36, N37 and N38](#5-must-fix). Everything an administrator must never see stays unseen, and the scope cannot be mistaken for an organization's |

The one defect that held the first slice is gone. "Public" and "Links closed" share a line in the top bar and in the object's title block, and the bucket list at 320 draws its names whole.

The Moderation area is close. Its rules hold in every capture: no page shows, links to or downloads a reported object, outside text is plain text, no decision is the default, and severity is an icon and a word everywhere. What blocks it is layout at two widths: a table that breaks words on a phone, the one action of the Suspensions page reduced to an unnamed icon on a phone, and a control whose label is cut at 834.

Version 0.6 of the contract landed after this build. It renames and rebuilds the review of a policy change and changes two dialogs of the workspace. That work is listed apart in section 7. It is not counted as a defect of this round.

## 1. What was looked at

This review is from the captures. The interface was not run, and no keyboard or screen reader was checked. The QA record was used as an index only.

| Set | Coverage |
| --- | --- |
| Round 5 | `sharing-buckets-closed`, `sharing-public-closed`, `sharing-access-blocked`, `sharing-menu-closed`, `signed-link-closed`, `sharing-grid-null`, `activity-operator` and `audit-details`, each at 1440, 1024, 834, 390 and 320, light and dark: 80 captures |
| Instance scope | `mod-queue`, `-queue-filtered`, `-queue-category`, `-queue-details`, `-loading`, `-empty`, `-error`, `-offline`, `-denied`; `mod-case`, `-case-scanner`, `-case-hold`, `-case-decided`, `-case-missing`; `mod-decide`, `-dismiss`, `-dismiss-held`, `-quarantine`, `-remove`, `-suspend`, `-hold`, `-release`, `-decision-saved`; `mod-suspensions`, `-lift`; `mod-scanners`; `mod-policy` and its ten variants, `-give`, `-withdraw`; `mod-step-up`, `-step-up-decision`; the seven `-contrast` pairs |
| Workspace | `mod-restricted`, `-restricted-details`, `-restricted-empty`, `mod-overview`, `mod-buckets`, `mod-sharing-closed-bucket`, `mod-sharing-closed-sign` |

How they were looked at:

- Every screen name was read at full size at 1440 in one theme, with its dialog cropped at full size where it has one, and at 390 at full size, four captures to a sheet. `mod-case` and `mod-queue-filtered` were also read at full size at 834.
- All 46 screens at 834 in Light and all 45 at 1024 in Dark were checked in sheets at 36 to 40 percent, and the high contrast pairs at 60 percent. The other theme of each width was checked in sheets at 25 to 50 percent. Sheets show layout and the parity of light and dark, not single characters. Where a sheet showed a difference, the capture was opened.
- All 462 captures were turned into text with Tesseract. That text was searched for addresses, for "Preview", "Download" and "Open object" on the pages of the instance scope, and for the sentences of states that should exist. It is a check across the set and not the source of any verdict.
- Code was read to locate what a capture shows, in `web/src/admin/cases/Case.tsx`, `cases/Decision.tsx`, `lists/Suspensions.tsx`, `queue/Queue.tsx` and `web/src/storage/buckets/Buckets.tsx`, and every file under `web/src/admin` was searched for an image, a preview or a link to a stored object.

Limits:

- Every capture is one viewport. The case page is taller than 900 px, so its groups "Uploaded by" and "Organization" are in no capture at any width, and "Evidence" is whole only at 834. The policy page is seen in pieces.
- The Moderation build has no capture at 320.
- A tooltip, a focus ring on a table row, a row menu and the order of the keyboard cannot be judged from these stills. Section 9 lists what is owed.
- What the QA record reports about requests, the server's answers and the 65 minute session was not checked here.

Measured from pixels:

| What | Result |
| --- | --- |
| "Public" and "Links closed" in the 48 px top bar | Both on rows 18 to 30 at 1440, 1024, 834 and 390. At 320, rows 8 to 20 and 28 to 40 |
| The bucket callout | Its ground runs from 273 to 1414 px at 1440, from 81 to 808 at 834 and from 25 to 364 at 390, and starts at 57 px. The "Connection lost" callout of round 4 ran from 273 to 1414 and started at 57 |
| Primary button in the instance scope | `#68596A` with a white label in Light, 6.51:1. `#807182` with a white label in Dark, 4.56:1 |
| "Sign in" and "Exit admin" in `mod-step-up-1440-light` | 40 px and 32 px high |
| The action of a row in `mod-suspensions-390-light` | A square of 28 px with an icon and no word |

## 2. Round 5

| Item | Verdict | Evidence |
| --- | --- | --- |
| N30 Stacked labels, cut bucket names | **Fixed.** One line in the top bar from 390 up and in the title block at every width. At 320 the two labels wrap beside the bucket's name, which the fourth review allowed. The bucket list at 320 draws `artwork`, `web` and `downloads` whole; "Links closed" takes two lines inside the Visibility cell and the name column does not pay for it | `sharing-public-closed-*`, `sharing-access-blocked-*`, `sharing-buckets-closed-*`, 30 captures |
| N31 Callout touching three edges | **Fixed.** Inside the gutter, 8 px under the bar, at five widths | The same captures |
| N32 Reason of a disabled menu item | **Fixed.** "Copy public URL" is disabled and "No public link at the moment." is its second line | `sharing-menu-closed-*` |
| N33 Footer of a dialog that only closes | **Fixed.** One outlined "Close" at the right, also on the phone sheet | `signed-link-closed-*` |
| N34 Operator rows at 320 | **Fixed.** The resource starts 51 px right of the action and on its first line | `activity-operator-320-*` |
| N35 The open event is not marked | **Fixed.** The row whose details are docked carries the selected ground, at 1440 and with two-line rows at 1024 | `audit-details-1440-*`, `audit-details-1024-*` |
| Grid with a null `url` for some objects | **Shown.** Three thumbnails, a tile for `scan-test.png` with "Under review" under its name, and no line above the grid, at five widths. The object without a preview is the one under review, which is the case version 0.6 keeps | `sharing-grid-null-*` |

One thing seen on the way, not a defect of these items: in `signed-link-closed-*` the dialog says that `incoming.txt` is quarantined and the list behind it shows that row without a label. See [N54](#6-should-fix).

**Verdict on the earlier slice: approved.** It is the slice the fourth review named, sign-in through the bucket browser with its grid, keys, activity, settings, the owner moderation states and the sharing refusals. Nothing in it needs another review. Version 0.6 changes two of its dialogs; that work is in section 7 and is checked with the Moderation area.

## 3. Moderation against its rules

Against DESIGN.md 15.18, 15.19, 15.23 and 15.24.

| Rule | Verdict | Evidence |
| --- | --- | --- |
| Metadata only | **Holds.** The object is a tile from its declared type in the queue, the row sheet, the title block and the result. No capture of the instance scope holds a preview, a thumbnail, a download or an address on the content origin. The sentence "Metadata only. Parcel never shows or downloads a reported object on this page." is in every case capture. The code under `web/src/admin` has no image, and its only links leave to the documentation | `mod-case*`, `mod-queue*`, `mod-decide*`, `mod-decision-saved*` |
| Outside text stays text | **Holds where captured.** The report in `mod-case-1440-*` keeps its line break, and `https://example.org/account` in it is plain text without a link. Keys, the scanner's label, notes, notices and the statement of an attestation are plain. The uploader's client string is not in a capture | `mod-case-1440-light`, `mod-case-decided-1440-light`, `mod-policy-attested-*` |
| No decision is the default | **Holds.** The header's decisions are secondary buttons of one weight. Colour appears only on the confirming button of a dialog | `mod-case-1440-*`, `mod-decide-390-*` |
| A note with every decision, nothing decided from the queue | **Holds.** Every dialog has the note with its help. The row sheet of the queue offers "Open case" and nothing else | The eight dialog sets, `mod-queue-details-390-*` |
| Severity never by colour alone | **Holds.** Critical is a triangle and a word, High a hexagon and a word, Routine a circle with a bar and a word, in Light, Dark and both high contrast themes. Reach, case status and scanner status follow the same form. In Dark, danger is amber beside an olive caution, and the two shapes keep them apart | `mod-queue-1440-*`, `mod-queue-contrast-1440-*`, `mod-scanners-*` |
| Quiet rows | **Holds.** No row is tinted | `mod-queue-*` |
| Instance scope cannot be mistaken | **Holds.** The 32 px bar with the shield, "Instance administration", the host and "Exit admin" is in every capture at every width. The sidebar header is the host with a neutral tile, the breadcrumb starts at "Instance", and no berry button or tab line appears: primary buttons and the tab line are ink. The workspace captures of the same build are berry. In high contrast the bar loses its tint and keeps its line, its shield and its words | All `mod-*` of the scope against `mod-restricted-*`, `mod-overview-*` |
| Every decision dialog names the scope | **Holds.** The shield and "Instance administration · parcel.localhost:18088" stand above the title of every dialog and sheet, the result and "Sign in again" among them | The dialog sets |
| Typed confirmation | **Holds.** Asked for removal, the release of a hold and suspension, and not for quarantine, a hold or a plain dismissal. The button is disabled until the text matches, and `A8CC9305` enables it for `a8cc9305`. The field is not in `code`: [N43](#6-should-fix) | `mod-remove-*`, `mod-release-*`, `mod-suspend-*` |
| Personal data stays on the case page | **Holds where captured.** The queue and its row sheet show the organization's name and nothing of a person. The reporter's name and address are on the case page only. The uploader's address and client are not in a capture | `mod-queue-details-390-*`, `mod-case-1440-*` |
| Reach carries no tone | **Holds.** Tick or cross in secondary text, the word, and the sentence about copies under the line | `mod-case-*` |
| Keyboard affordances visible | **Partly seen.** The focus ring is drawn on every focused field. The previous and next controls exist. A focused row, the row menu and the tooltips that name `j` and `k` are in no capture | Section 9 |

## 4. Screen by screen

| Screen | Captured | Verdict |
| --- | --- | --- |
| Queue, 1440 and 1024 | Severity first, the name in mono at 600, the columns the contract gives for `xl` and `lg`, the status line from the summary | Approved. [N45](#6-should-fix) and [N46](#6-should-fix) are noted |
| Queue, 834 | The same with five columns | Blocked by [N38](#5-must-fix) |
| Queue, 390 | Severity, tile, name and the row menu; the rest in the row sheet | Approved as captured. N46 is noted |
| Loading, no results, error, offline | Eight skeleton rows under the real toolbar; "No cases match these filters."; the error with its request id; the caution callout with Refresh disabled | Approved |
| Permission denied | One sentence and a link on an empty page | [N39](#6-should-fix) |
| Case, 1440, 1024 and 834 | Title block, callouts in the contract's order, Reach now, Findings, Reports, History with note and notice under their labels, the facts rail from `xl` and in the main column below it | Approved for what the captures hold. [N41](#6-should-fix) and [N42](#6-should-fix) are noted |
| Case, 390 | The same, stacked, with "Decide" fixed at the foot | Blocked by [N36](#5-must-fix). [N47](#6-should-fix) is noted |
| Decide sheet, held dismissal, result | Each decision with the first sentence of its dialog; "Case d311f6b4 is on legal hold" with "Close" alone; "Object quarantined" with "Next open case" | Approved |
| Decision dialogs | Titles, bodies, fields and confirming buttons as the contract's tables give them | Approved. N43 and [N44](#6-should-fix) are noted |
| Suspensions, 1440 to 834 | Organization, date, case, owners disabled, notice, reason, "Lift suspension" | Approved. [N49](#6-should-fix) is noted |
| Suspensions, 390 | Organization, case reference and an icon | Blocked by [N37](#5-must-fix) |
| Scanners | Three figures, the table with "Not in Parcel", "What these scanners do not find" | Approved at four widths |
| Policy page | "Sharing now", the three options, both limits with "Locked" and the lock line, the four other groups, the save bar | Approved as a layout. [N48](#6-should-fix), [N52](#6-should-fix) and [N53](#6-should-fix) are noted. Section 7 changes two of its rows and the attestation block |
| Review, result, give and withdraw | The review with "Weaker" and "Closes links", the result with the three rows, both attestation dialogs | Held for version 0.6: section 7 |
| Sign in again | Scope line, title, sentence, the account as text, the password with focus, "Exit admin" and "Sign in"; over a skeleton on entering and over a kept decision in the middle of work | Approved. [N51](#6-should-fix) is noted |
| Restricted objects, overview rows, bucket callout | The list with its two labels, the sheet with the operator's message, the one-line empty state, "Needs attention" with "5+" and "View all", the callout on the bucket list | Approved. [N50](#6-should-fix) is noted |
| "Create bucket" and "Create signed URL" with sharing closed | Both disabled in advance with their sentence | Held for version 0.6: section 7 |

## 5. Must fix

The rank is the one of the third and fourth reviews: a defect that breaks a control or a row at an approval width, or that tells a person something the contract does not allow. The approval widths are 1440, 834 and 390.

### N36. The Findings table breaks words on a phone

`mod-case-scanner-390-light`, `-dark`; `mod-case-decided-390-light`, `-dark`.

The table keeps three columns in 358 px. Its first header reads "Scann" and "er" on two lines, the scanner reads "ClamA" and "V", and the label reads `Parcel.Test.EICAR.UNOFF` and `ICIAL`. This is the evidence of the case, on the page where a person decides.

Fix:

- Below `sm` a finding is a block and not a table row: the scanner's name and the time on one line in `small`, the label under them in `code-small`.
- "Scanner", "ClamAV" and "Hash list" never break inside a word, at any width. Only the label may wrap, and it breaks after a dot before it breaks anywhere.

### N37. On a phone, "Lift suspension" is an unnamed icon

`mod-suspensions-390-light`, `-dark`.

The row keeps the organization, the case reference and a 28 px square with the `shield-tick` icon. That icon is "Dismiss case" on the case page (`mod-decide-390-*`), so one glyph stands for two different actions of one area, and here it has no word. Its name is in a tooltip, which a phone does not show. The date of the suspension, the notice and the reason have no place at this width, and nothing opens them.

Fix:

- The row keeps the organization and the date of the suspension, and a `3-dots-more` menu with "Lift suspension" and "Open case" as words. A button that says "Lift suspension" under the row is also accepted.
- The rest is in the row's expansion: the case reference as a link, the number of owners disabled, the notice and the reason in full.
- `shield-tick` is not used for this action at any width.
- The target is 44 px high on a coarse pointer.

### N38. The sort menu's label is cut at 834

`mod-queue-834-*`, `mod-queue-category-834-*`, `mod-loading-834-*`, `mod-offline-834-*`, `mod-empty-834-*`, `mod-error-834-*`.

The four menus share one row in equal parts, and the fourth reads "Most severe fi…". It is the default state of the first page of the area at an approval width. `mod-queue-filtered-834-*` holds "Newest first" and fits.

Fix:

- Each menu is as wide as its label. The row wraps when the four do not fit, and the reference field takes what is left of its row.
- No label of this toolbar is cut at any width from 320 up.

## 6. Should fix

None of these blocks approval. N39, N40, N45 and N46 are on screens that the must-fix items retake and are wanted in the same pass.

| Item | Defect | Evidence | Wanted |
| --- | --- | --- | --- |
| N39 | The permission state is one sentence and a link at the top left of an empty page: no shell, no heading, no status icon and word. The missing case is the same inside the scope's shell. Section 13 asks for a neutral state in the page's layout with a status icon and word | `mod-denied-*`, `mod-case-missing-*`, against `permission-1440-light` and `removed-1440-light` | The form of `permission-*`: the lock with "Permission required", the sentence, and "Back to project" as a secondary button, inside the person's own project shell. The missing case takes the form of `removed-*` with "Back to queue" |
| N40 | A sheet taller than the phone does not pin its buttons. In "Give attestation" the help text runs to the edge of the window and "Cancel" and "Give attestation" are below it | `mod-give-390-*`; `mod-suspend-390-*` fills the window to its last pixel | The body of the sheet scrolls and its buttons stay above the safe area, as 11.4 says, for every decision sheet |
| N41 | "Previous case" draws a square with an arrow and "Next case" a bare chevron. The code asks for `arrow-left4` and `arrow-right4`. On a phone the first is the glyph of "Back" in the workspace | `mod-case-1440-*`, `mod-case-390-*` | One pair of chevrons from the registry |
| N42 | "Legal hold" in the title block is a bordered box of 28 px beside two bare labels, and reads as a button | `mod-case-hold-1440-*`, `mod-case-hold-390-*` | The three as status badges of 11.7, 20 px high with `caption`: severity and status on their tone's subtle ground, the hold on `bg-sunken` with `border-strong` |
| N43 | The typed confirmation is set in the text face, although the code passes `mono`. The short reference is also in the text face in the field's label, the breadcrumb and the title of the row sheet | `mod-remove-1440-light`, `mod-release-*`, `mod-queue-details-390-*` | The field and every short reference in `code` |
| N44 | The suspend and lift dialogs name the organization by its slug alone, `Suspend organization "mira"?`, while the queue and the table call it "Mira Evans" and "North Studios" | `mod-suspend-*`, `mod-lift-*` | The name in the title, as 11.4 says. The slug stays what is typed, and the line says so: "Type mira to confirm" |
| N45 | The tag for Status set to All reads "All". After a wrong organization parameter the tag reads "Organization" | `mod-queue-filtered-*`, `mod-error-*` | "Status: All". A tag without a readable value is not drawn |
| N46 | "Category" and the sort menu are centred and "Category" is bold with a flag, while "Status" and "Legal hold" are left aligned in regular weight. On a phone the four menus and the field take three rows, where 12.2 collapses filters into one "Filters" button below `md` | `mod-queue-1024-*`, `mod-queue-390-*` | One treatment for the four: left aligned, label and value as in "Status · Open", no flag. Below `md`: "Filters" with its count, the sort menu and the reference field |
| N47 | The line of facts under the key wraps with its separator first: "· 1 report" starts the second line | `mod-case-390-*`, `mod-case-834-light` | A separator never starts a line |
| N48 | On a phone "Sharing now" keeps label beside value, so "Signed download links" takes two lines, and the record's statement is squeezed into a narrow block. The contract stacks these rows | `mod-policy-390-*`, `mod-policy-attested-390-*` | Label over value below `sm`, for "Sharing now", the attestation record and the rows of the review |
| N49 | "Owners disabled" breaks into two lines at every width. At 1024 the organization is cut to "North St…" while Notice and Reason keep their width. The case reference is not drawn as a link | `mod-suspensions-1440-*`, `mod-suspensions-1024-*` | The header on one line. The organization whole at every width; Reason leaves below `xl`. The reference underlined as the links of this scope are |
| N50 | At 1024 the list shows "Message from the operator", which the contract gives from `xl`. Its header takes two lines and the names are cut to `archiv…test.com`. The bucket is bold text and not drawn as a link | `mod-restricted-1024-*`, `mod-restricted-1440-*` | The column from `xl` only, names whole at 1024, the bucket as a link |
| N51 | "Sign in" is a large button, 40 px with `body` type, beside "Exit admin" at 32 px | `mod-step-up-*`, `mod-step-up-decision-*` | One size for the two |
| N52 | The area's callout keeps its link on the page the link opens: "Open policy" on Policy | `mod-policy-ceiling-*`, `mod-policy-needs-hash-*` | No action on the page it would open |
| N53 | Small things of the policy page. The help of a checkbox starts under the box and the help of a radio under the label. The lock icon is centred on a paragraph of three lines. `PARCEL_CLOUDFLARE_ATTESTATION` is in the text face beside `PARCEL_PUBLIC_EXPOSURE` in `code`. The sentence under the attestation record touches the Effect row. "Closes links" and "Weaker" sit 3 px above the baseline of their sentence. "Largest object" hides its number and unit while "No limit" is ticked | `mod-policy-1440-light`, `mod-policy-ceiling-1440-dark`, `mod-policy-attested-1440-light`, `mod-policy-review-1440-light`, `mod-policy-upload-1440-light` | Help under the label for both. The icon on the first line. Variables and values in `code`. 8 px above the sentence and 12 px above the button. One baseline. The number and unit stay, disabled |
| N54 | After the signing dialog was refused for a quarantined object, the list behind it still shows the row without its label. Whether the row is read again on "Close" is not in a capture | `signed-link-closed-*` | A refusal that names a state reads the object again, so the row carries "Quarantined" when the dialog closes |
| N55 | The help of the Statement field ends "with your name, time and address", one sentence after "the address that receives Cloudflare's notifications". Which address is meant cannot be told | `mod-give-*` | The contract's words: "with your name, the time and the address you sent it from" |

## 7. What version 0.6 asks that this build does not have yet

DESIGN.md read 0.5 when this review began and 0.6 before it ended. The build was made before that text. These are not defects of round 5. They are the next work, and the places they touch are held until they are captured. If 0.6 changes again before it is settled, this section is what moves.

| | Place | The build | Version 0.6 |
| --- | --- | --- | --- |
| Z1 | The block in the review of a policy change | Headed "What closes" or "What changes", with "Closes links" on the setting. States without glyphs, as "After a check → Closed". "7 files close. 0 files open." A row "Signed-in previews". "Counts reflect this moment." | Headed "Sharing after this change", with "Closes links" once in that heading. States with their glyph, in the words "Open", "Open after a check" and "Closed". Only the numbers that are not zero, or "No file opens or closes." No row for previews; "Previews in the app." stands in "Keeps working". "Checked 14:02 UTC" and "Check again" |
| Z2 | "Sharing now" | The second row is "Signed download links". No count of buckets | "Signed links". Under "Public buckets", how many buckets are set to public |
| Z3 | Attestation while the server forbids it | The server's sentence as running text, and "No effect now." in the record | "Not permitted on this instance.", then the lock icon and the reason with the variable in `code` and "Setup guide". The record reads "No effect.", without "now", and names the withdrawal |
| Z4 | "Give attestation", "What it opens" | The number first | "Open with the next request." first, then the number |
| Z5 | "Create bucket" with public buckets closed | "… at the moment. Create it as private.You can make it public later.", with no space after "private." | "The operator of this instance does not allow public buckets at the moment. You can make this bucket public later." |
| Z6 | "Create signed URL" with signed download links closed | "Download" stays chosen and the button is disabled, so the dialog offers nothing | "Download" is disabled, "Upload" is chosen, and the button works for an upload link |

Two notes on Z1, because they are the reason for the new words:

- "After a check" stands one line under a setting named "After a hash check" or "Without a hash check". In `mod-policy-weaker-*` a person who chose "Without a hash check" reads "Closed → After a check". "Open after a check" in 0.6 ends that.
- "0 files open" reads as a count of open files. 0.6 leaves a zero out.

Version 0.6 also adds states that need captures: the review while the dry run is out, the review when the dry run failed with "Save without a check", "Not saved. Sharing changed while this review was open.", "Changed since you opened this page", and the answer `429`.

## 8. Owed by the contract

Not changed by this review. DESIGN.md is revised separately.

- Section 15.19, the phone: the build collapses the decisions into "Decide" at 834 as well. Accepted as captured.
- Section 15.19, "Suspend organization": the help of the checkbox ends "Owners who enter the right password see the notice to members." It is shorter than the contract's sentence and says the same. Accepted.
- Section 15.19, "Lift suspension" with no disabled account: "… and no accounts need to be re-enabled." Accepted.
- Section 15.19, History: the system's events are signed "Parcel". The sketch says "System".
- Section 15.19, title block: severity, status and visibility are drawn as bare labels in every title block of the product since round 2, where 11.7 gives badges. N42 asks for badges here; the contract should say which form a title block takes everywhere.
- The link "Legal duties" and "Setup guide" open the repository, because the documentation is not published yet.

## 9. Evidence still missing

Section 13 counts a state as done when it is captured. None of these is a known defect. Items 1 and 2 are needed before the case page and the queue can be approved whole.

1. The case page scrolled to its end at 1440 and at 390, with "Evidence", "Uploaded by" with an address and a long client string, and "Organization" with "All cases of this organization". These hold the personal data of rule 7 and are in no capture.
2. The queue with a row focused from the keyboard, with its row menu open, and with the tooltip of the previous and next controls. One capture at a `2xl` width with the Reports and Organization columns. The "3 new cases" control. The first-use state "No open cases".
3. The case: loading, error and offline; a report longer than six lines with "Show whole report"; a copyright report; a kept copy with its typed dismissal; the `3-dots-more` menu open; a suspended organization's callout.
4. Decisions: one refusal that keeps the dialog open, and a text field past 1,800 characters with its counter.
5. Suspensions with nothing suspended, and a suspension that disabled owners.
6. Scanners with one scanner unavailable and the area's danger callout, and "Failing scans" above zero.
7. Policy: loading, offline, a `422`, the two checkboxes disabled for want of a scanner, a type list with entries and its error, "Largest object" with a value.
8. "Sign in again" with a wrong password, with `429`, and pending.
9. Restricted objects: loading, error and its row menu.
10. The Moderation area at 320, and the accessibility and cross-browser passes that the QA record lists as open.

## 10. Verdict per area

| Area | Verdict |
| --- | --- |
| Everything approved in rounds 2 to 4 | Approved and closed |
| Sharing refusals: a public bucket whose links are closed | Approved. N30 and N31 are fixed |
| Row menu reason, closed signing dialog, operator rows at 320, open event | Approved. N32 to N35 are fixed |
| Instance scope: bar, sidebar, rail, ink accent, breadcrumb, scope line of dialogs | Approved at four widths, light, dark and high contrast |
| Queue | Approved at 1440, 1024 and 390. Blocked at 834 by N38 |
| Case page | Approved at 1440, 1024 and 834 for what is captured. Blocked at 390 by N36. Item 1 of section 9 is owed |
| Decision dialogs, Decide sheet, results | Approved |
| Suspensions | Approved at 1440, 1024 and 834. Blocked at 390 by N37 |
| Scanners | Approved |
| Policy page | Approved as a layout. Z2 and Z3 are owed |
| Policy review, result, give and withdraw attestation | Held for Z1 and Z4 |
| Sign in again for instance administration | Approved |
| Restricted objects, overview rows, bucket callout | Approved |
| "Create bucket" and "Create signed URL" with sharing closed | Held for Z5 and Z6 |
| Permission denied, missing case | Not approved as a form. N39 |

## 11. Verdicts

**(A) The earlier slice: APPROVED.** N30 is fixed and measured. N31 to N35 are fixed. The grid with a null `url` is shown. No must-fix item remains.

**(B) The Moderation area: NOT APPROVED.** Must-fix list:

1. **N36** The Findings table breaks "Scanner", "ClamAV" and the label inside words at 390.
2. **N37** At 390 the only action of Suspensions is an icon without a word, and it is the icon of "Dismiss case". The date, the notice and the reason have no place.
3. **N38** At 834 the sort menu reads "Most severe fi…".

Wanted in the same pass, and needed before the places they touch are approved: Z1 to Z6 of section 7, and item 1 of section 9.

A sixth review looks at the retakes of N36 to N38 at their widths, the places of section 7 at four widths, and the scrolled case page: about seventy captures. The rules of the area need no second look. They hold.
