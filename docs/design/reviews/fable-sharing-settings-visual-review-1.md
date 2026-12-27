# Sharing settings, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. Against `docs/design/DESIGN.md` 0.13, and 0.14 for the two sections changed with this review. Follows [sharing, visual review 4](fable-sharing-visual-review-4.md).

## Verdict

**CHANGES REQUIRED.**

Two must-fix findings, S58 and S59. Both are small in code.

The table of rules, the locked lines, the save review and the form "Create signed URL" follow the brief and read well at four widths. S56 and S57 of review 4 are fixed. The earlier sharing screens show no regression.

## What was reviewed

774 files in `docs/design/reviews/screens/phase2-sharing/`, taken at 16:24 and 16:34 on 27 Dec 2026: 99 names. 29 of them are in this review: the 27 new ones, and `signed-url-disabled` and `signed-url-expiry`. Also the 8 files in `docs/design/reviews/screens/phase2-moderation-change/`.

| Pass | States | How |
| --- | --- | --- |
| The two pages | `policy`, `settings`, `settings-locked` | 1440 light at full size. `policy` and `settings` at 390 in both themes, `settings` at 768 in both themes |
| Save review | `policy-review`, `settings-review`, `settings-saving` | 1440, 768 and 390 at full size, light and dark |
| Page states | `settings-changed`, `-invalid`, `-offline`, `-readonly`, `-error`, `-loading`, `-no-bucket`, `-activity`, `-signed`, `policy-denied`, `policy-signed` | 1024 at full size. `settings-changed` and `settings-offline` also at 1440, 768 and 390 |
| Create signed URL | The ten `signed-url` states | 1024 light and 390 at full size |
| Defaults and locks | `tools-locked`, `tools-expiry`, `key-create`, `create-password`, `create-policy-changed`, `quick-policy`, `tools-off`, `create-required`, `edit-other` | Full size. The first six at 1024 light, the next two at 1440 light. `tools-locked`, `edit-other` and `create-password` also at 390 |
| Dismiss dialog | `moderation-changed` | 1440 light, 1024 dark, 768 light, 390 light and dark |
| Dark | All 29 | 1024 dark, every file, at about 45 % |
| Tablet | All 29 | 768 light, every file, at about 48 % |
| Regression | The 69 earlier states that have a 1024 file | 1024 light, every file, at about 45 % |

Code read: `web/src/sharing/settings/`, `web/src/storage/object/Sign.tsx`, `web/src/sharing/Fields.tsx`, `web/src/admin/cases/Decision.tsx` and `decisions.ts`, `web/tests/sharing/settings.mjs`, `packages/ui/src/controls/Fields.module.css`, `backend/internal/shares/settings/settings.go`, `backend/internal/httpapi/content.go`. Nothing was built or run.

**Limits of the evidence.**

- The sweeps were at reduced size. A label cut by a few letters can pass unseen at that size.
- Most new states were not opened at 1440 dark or at 390 dark.
- The earlier states were swept at one width in one theme.
- Not captured, so not reviewed: see S77.

## What holds

- **The organization's page.** Two columns, four group lines on `bg-sunken`, every rule a select whose first option reads "Parcel's default: 30 days", the three lines at the foot. `policy-1440-light.png`.
- **The project's tab.** Four columns. "From" shows the organization's tile and name, "This project" or "Parcel's default". `settings-1440-light.png`.
- **Locked lines.** All four sentences, as text with `lock`, never a disabled control. "This project's own value, desktop, is not used." stands under a locked row. `settings-locked-1440-light.png`.
- **Save review.** Only the rules that differ. "Looser" and "Stops links" in the `caution` tone. The sentence of each stopping change stands above the four fixed ones. "From" reads "Not saved" behind the dialog and "Applies here" keeps the saved value. `policy-review-1440-dark.png`, `settings-review-1440-light.png`.
- **Phone.** A rule is a block: name, value, "From" in `caption`, control. Nothing scrolls sideways. `settings-390-light.png`.
- **Read-only tab.** Three columns, no button, and the line that names the permission. `settings-readonly-1024-light.png`.
- **Activity.** "Changed sharing settings", with one row for each rule that differs. `settings-activity-1024-light.png`.
- **Create signed URL.** The lifetime limit under "Expires", the locked line with "Create link", the result with "It can stop earlier when the sharing settings change." The URL is masked in the captures. `signed-url-upload-1024-light.png`, `signed-url-disabled-1024-light.png`, `signed-url-created-1024-light.png`.
- **S56, fixed.** After `presigned_links_off` the form gives way to the locked line, with "Close" and "Create link". `signed-url-disabled-390-dark.png`, `signed-url-fallback-1024-light.png`.
- **S57, fixed.** The lifetime refusal is the field's own message and the refused period is no longer chosen. `signed-url-expiry-1024-light.png`.
- **The password line of section 15.25.** "While this link is active, signed URLs that download this object stop working. They would open it without the password." stands under the help while the field holds a password. `create-password-1024-light.png`.
- **Upload tools.** "Follow the project · 7 days now", the limit with a link to its level, and locked "File names" and "Folder". `tools-locked-1024-light.png`.
- **Expiry of one credential.** The dialog "Link expiry of …" for an upload key, and "Links this key creates" in "Create API key". Both offer "Follow the project · 30 days now" first and name the limit. `tools-expiry-1024-light.png`, `key-create-1024-light.png`.
- **Icons.** The registry holds 58 glyphs, unchanged. No code comment in the directories read.

## Must fix

### S58. A refused download turns the form into an upload form, with the button armed

`signed-url-password-object-1024-light.png`, `signed-url-password-object-390-light.png`, `signed-url-password-policy-1024-light.png`, `signed-url-password-policy-390-dark.png`.

A person chooses "Download" and presses "Create signed URL". The server refuses. The dialog then shows "Upload" chosen, "This URL allows replacing the current object.", the two upload fields filled in, and the same primary button, enabled. A second press, which is what people do after a failure, creates a URL that lets anyone replace the object. The person asked for a URL to read it.

Cause: `web/src/storage/object/Sign.tsx:112` moves the method to `PUT` whenever a download is disabled, also when a refusal disabled it (`:101`).

The build follows 0.13, which says both "the form keeps its values" and "the rows above apply from then on". The brief was not clear, and the fault is mine. The rule: **a refusal never changes what the primary button does.**

Fix:

1. After a refused download, "Download" stays chosen and is disabled. The upload fields do not appear.
2. The primary button is disabled until the person chooses "Upload".
3. The method moves to "Upload" by itself only when the download was not available when the form opened. That is the pattern of section 15.21 and it stays.
4. Capture both states again. Assert that the button is disabled and that "Maximum size in bytes" is absent.

### S59. "These settings changed while this page was open." appears where nobody sees it

`settings-changed-1440-light.png`, `settings-changed-1024-light.png`, `settings-changed-768-light.png`, `settings-changed-390-light.png`.

None of the four shows the callout. Each shows the table scrolled down and a toast, "Sharing settings saved", from the save before. "Save changes" is in the page header and always in reach. The callout is placed above the table (`web/src/sharing/settings/Settings.tsx:275`), so a person who changed a rule further down presses the button and sees nothing happen, while values in the table change.

The capture script waits for the sentence and does not ask whether it is in view (`web/tests/sharing/settings.mjs:73-74`). The state cannot be approved from these files.

Fix:

1. When the callout appears, scroll it into view and move focus to it.
2. Take the "saved" toast away when a new save starts, so the two never stand together.
3. Do the same for a failed save, which is placed at the same spot (`Settings.tsx:277`).
4. Capture again, and assert that the callout is inside the viewport.

## Should fix

### S60. "Not set here" names the wrong level when the project's own limit shortens the value

`settings-changed-1440-light.png`, `settings-changed-768-light.png`, `settings-offline-1440-light.png`.

A project sets "Longest lifetime" to 7 days and no expiry of its own. The server then applies 7 days to "Links expire after" and gives it the source of the limit, the project. The row reads "7 days", "This project", and the select reads "Acme's value: 7 days". Acme never said 7 days. With the choice taken from projects, the same row reads "This project" beside "Acme decides this for every project."

This is the most common thing a project does with these settings, so the row must be right. Cause: `Settings.tsx:160-167` joins the organization's name with the value that applies.

Fix:

1. The first option names the level above and that level's value, read from the organization's answer the page already loads: "Acme's value: 30 days" or "Parcel's default: 30 days".
2. When `sources` says `project` and the project has no value of its own for the rule, one `caption` line stands under the control or the locked line: "Shortened to this project's longest lifetime, 7 days." For "New links open for" with a password required by the project: "This project requires a password."

The brief owes this line, and its sketch of the project's page shows a state the server never answers: "Links expire after" 30 days beside "Longest lifetime" 7 days.

### S61. Three rule names break before their last word at 768

`settings-768-light.png`, `settings-768-dark.png`, `settings-review-768-dark.png`.

"New links open / for", "Quick shares go / to" and "Members may / choose". The first column is 19 % of the table (`Settings.module.css:39-41`), which is 126 px at 768.

Fix: `width: max(19%, 9.75rem)` for the first column. Assert that every row header of the table is one line at 768 and wider.

### S62. Plain text in the last column stands 8 px above its row

`settings-readonly-1024-light.png`, `settings-no-bucket-1024-light.png`.

In the read-only tab every value of "From" stands higher than the rule and its value. In the editing tab the same happens to "This project has no bucket."

Cause: `Settings.module.css:59-62` gives the larger top padding to every cell but the last one, which is right only when the last cell holds a control.

Fix: give the padding to the first three cells by position (`td:nth-child(-n+3)`), and give the line "This project has no bucket." the padding of a locked line (`.lock`).

### S63. Offline, the controls look live, and the page says it twice

`settings-offline-1440-light.png`, `settings-offline-1024-dark.png`, `settings-offline-390-light.png`.

1. The selects and "Folder" are disabled and look as they do when they work. A control that looks live and does not open reads as broken. `packages/ui/src/controls/Fields.module.css` has no rule for a disabled field or select. They take `--pc-bg-disabled` and `--pc-text-disabled`, as section 6 says for disabled controls.
2. Two `caution` callouts stand one above the other: the shell's "Connection lost…" and the page's "Reconnect to change these settings. Your choices are kept." The second repeats the first, and a person cannot reconnect by will. Replace it with one line in `small`, `text-secondary`, above the table: "Your choices are kept. You can save them when Parcel is connected again."
3. At 390 the page's callout runs from edge to edge with no gutter, because the page drops its side padding there (`Settings.module.css:106-109`). Give every callout of the page the gutter. This holds for S59 too.

### S64. The loading error does not say what failed, and is inset twice

`settings-error-1024-light.png`.

"Parcel could not finish this request." The Links tab says "The links could not be loaded." (`links-error-1024-light.png`). The callout also starts 24 px inside the page gutter, where the one of the Links tab starts at the gutter.

Fix: pass `failure` to `Result` at `Settings.tsx:49`: "The sharing settings could not be loaded." and, on the organization's page, "The sharing policy could not be loaded." Align the callout with the tabs.

### S65. The message under "Folder" is a fragment

`settings-invalid-1024-light.png`, `settings-invalid-390-light.png`.

"must be a path such as screenshots/desk without a slash at either end". It starts in lower case and has no full stop. It is the server's text (`backend/internal/shares/settings/settings.go:108`), shown as it comes.

Fix, in the backend: "A folder is a path such as screenshots/desk, with no slash at either end." It is the one message of that file a person can cause from this page; the others belong to selects.

### S66. A space stands before the full stop of "Set by Acme ."

`tools-locked-1024-light.png`, `tools-locked-390-light.png`, `tools-off-1440-light.png`, `create-required-1440-light.png`.

"Set by Acme ." and "Required by Web assets ." The words, the link and the full stop are three items of one flex row, so the row's gap falls between them (`web/src/sharing/Fields.tsx:182-186` and `:226-229`).

Fix: put the sentence in one element, so the row holds the icon and the sentence. The callout at the top of `tools-off-1440-light.png` already reads right: "Set by Web assets."

### S67. The sentence about a download that is not available stands in two places and reads as help

`signed-url-protected-1024-light.png`, `signed-url-password-object-1024-light.png`, `signed-url-requires-password-1024-light.png`.

1. For an object with a password link, the sentence stands under "Expires", at the foot of an upload form (`Sign.tsx:272`). 0.13 puts it under the method, where the disabled "Download" is. Move it.
2. "Not created." is a `caution` callout in `signed-url-disabled-1024-light.png`, `create-policy-changed-1024-light.png` and `quick-policy-1024-light.png`. In the two password refusals it is a plain paragraph. Make it the same callout, directly under the method.

The sentence known in advance stays plain text under the method, as section 15.21 has it for the operator's rule. 0.13 says "Under the form" for `object_password_protected`. That was wrong, and the brief owes the correction.

### S68. A disabled segment is struck through

`signed-url-protected-1024-light.png`, `signed-url-requires-password-390-dark.png`.

"Download" has a line through it (`packages/ui/src/controls/Fields.module.css:104-107`). A struck word reads as removed or as an old price, and no other disabled control in Parcel is struck. This is the first capture of a disabled segment.

Fix: `color: var(--pc-text-disabled)` and no line. The reason stays under the control.

### S69. In the result, "Done" is the primary button and the copy is quiet

`signed-url-created-1024-light.png`, `signed-url-created-390-light.png`.

A full-width primary "Done", and "Copy signed URL" as a quiet button inside the well. The person opened the form to get the URL. "Link created" settled this in review 2 (S38): the copy is the primary button, and "Done" is the default one.

Fix: "Copy signed URL" primary, "Done" default, both in the dialog's action row (`Sign.tsx:152-163`).

### S70. The dismiss dialog for a changed object: wording, and one wrong case

`moderation-changed-1440-light.png`, `moderation-changed-390-light.png`, `moderation-changed-768-light.png`.

The dialog holds at four widths in both themes. Two points:

1. **Wording.** "The current file awaits a new scan or stays unscanned if scanning is off. Public and signed links may remain unavailable." "May" leaves the administrator to guess, and where scanning is off the object does not stay closed: it is available again. Section 15.19 of 0.14 now has the body. Use it at `web/src/admin/cases/Decision.tsx:56-57`.
2. **An object that was not blocked.** The build shows the changed-object body for every object in its bucket. For one that is neither flagged nor quarantined the server changes nothing, so "awaits a new scan" is false there. 0.14 has a shorter body for it.

Also: the line in "What is different" reads "The file changed after the finding." (`decisions.ts:69`). 0.14: "The object changed at its source after the finding." The section says "object" throughout.

## Notes

### S71. "From This project"

`settings-390-light.png`, `settings-locked-390-light.png`. On a phone the word "From" stands before the source, and the capital in the middle reads as a slip. Wrap "This project" in an element and set it in lower case below 48rem.

### S72. "None" is set in `code`

`settings-1440-light.png`. "Folder by date" shows "None" and "Parcel's default: None" in the mono face (`Settings.module.css:63-65`). Only the five patterns are the server's spelling. "None" and the words before the colon are prose.

### S73. The lock stands in the middle of a three-line sentence

`signed-url-disabled-390-dark.png`. Align the icon with the first line (`Sign.tsx:173`).

### S74. The review table at 390 leaves 9 px between two columns

`settings-review-390-light.png`. "Attached storage" nearly touches "Members only". Give the first column 40 % below 48rem.

### S75. The chosen option is cut in three places

`settings-390-light.png`, `settings-768-light.png`, `settings-changed-1024-light.png`. "Acme's value: Anyone with the link and…". Accepted: the full value stands in "Applies here" beside it.

### S76. A heading stands on its field label

`key-create-1024-light.png`. About 8 px separate "Links this key creates" from the label "Links from this key expire after". "Set up a device" has about 24 px above "Tool" (`tools-locked-1024-light.png`). Use the same space under both.

### S77. Not captured

| Missing | Why it matters |
| --- | --- |
| The notice "This link no longer works" | New in section 15.22. A public page, so it needs its four widths and both themes, with the public pages |
| The Edit dialog while a link gets its first password | The line of section 15.25 also stands there |
| The form for a person with one method | The method is then a line of text, not a control |
| "Create signed URL" disabled in the row menu | The reason must be readable on touch |
| An open select with disabled options | "Longer than the longest lifetime." and "A password is required." |
| The organization's page with values of its own, and for a personal organization | The first option then reads "Parcel's default" alone; the last group is absent |
| The bucket's own choice, and the label "Members only" | They arrive with attached buckets and are not on this branch |

## What the brief owes

These need a go-ahead, because this round allowed two sections.

| Finding | Section | Line |
| --- | --- | --- |
| S58 | 15.37, and 15.21 for the operator's refusal | After a refusal the method is one of the values the form keeps. The primary button is disabled while the chosen method is not available |
| S60 | 15.37 | The first option names the level above with that level's value. A value shortened by the project's own stricter rule gets its `caption` line. The sketch is corrected |
| S63 | 15.37 | Offline: one line above the table, not a second callout |
| S67 | 15.37 | Every sentence about a download stands under the method. "Not created." is a `caution` callout |

## DESIGN.md, 0.14

Changed with this review, as allowed:

- **Section 15.22.** A fourth notice, "Stopped": `403` with `presigned_links_off`, `unprotected_links_off` or `object_password_protected` gives a browser "This link no longer works" and "Ask whoever sent it for a new one.", the same page for all three, with no link. A program and a signed upload keep the problem document. "Sharing off" comes first, which `content.go:122-127` confirms. An expired or wrong signature stays with open decision 15.
- **Section 15.19.** The body of "Dismiss case" for an object that changed at its source, for a blocked object and for one that was not blocked. The two sentences of its result. The line in "What is different".
- Version 0.14 and its changelog row.

## Summary

The sharing settings are built as briefed and hold at four widths in both themes. Two things stop the approval. A refused signed download leaves an armed upload form (S58), which the brief caused and the build can close in a few lines. The notice that settings changed appears out of view, and no capture shows it (S59). Eleven should-fix findings follow, most of them one line each: a wrong level in the "not set here" option, rule names that break at 768, a misaligned column, controls that look live while offline, a generic error, a fragment from the server, a stray space, and three details of the signed URL form. Seven states are not captured. The brief was raised to 0.14 for the fourth notice and the changed-object dialog, and owes four more lines.
