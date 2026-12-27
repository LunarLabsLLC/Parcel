# Visual review of the first web slice

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | The 408 screenshots in [`screens/`](screens/) captured by GPT-6.3 Astra, with the [QA record](astra-qa.md) and the [critique](astra-critique.md) |
| Contract | [DESIGN.md](../DESIGN.md), changed to version 0.2 by the rulings in [section 5](#5-rulings) |
| Verdict | Not approved yet. 20 must-fix defects. The system itself is approved: colour, type, themes, stage and density |

## 1. What was looked at

This review is from screenshots only. Nothing was run, and no keyboard, screen reader or motion was checked.

| Set | Coverage |
| --- | --- |
| 1440 light | All 50 screens that have the capture. `navigation` and `themes` have none |
| 1440 dark | All 50. Seventeen at full size, the rest at two-thirds scale in sheets of four |
| 390 light | All 50 that have the capture. `compact` and `themes` have none |
| 834 | `overview-834-light`, `objects-834-light`, `details-834-light`, `activity-834-dark`, `buckets-834-dark` |
| 1024 | `details-1024-dark` |
| Themes | `themes-1440-oled` and `themes-1440-contrast-light` at full size; `contrast-dark`, `lunar` and `lamplight` at two-thirds scale; all five `themes-390-*` |
| Density | `compact-1440-light`, `compact-1440-dark`, `compact-320-light`, `compact-320-dark` |

Not looked at: the 50 captures at 390 dark and the other captures at 1024 and 834, about 190 files. A defect listed below is confirmed only for the files named beside it.

Measured from pixels:

- Fold coverage: 13.8% on `login-1440-light`, 14.0% to 14.1% on `setup`, `register` and `project` at 1440 dark, 23.0% on `welcome-1440-light`.
- Sidebar and canvas are the same colour with no line between them in `themes-1440-oled`, `themes-1440-contrast-light` and `themes-1440-contrast-dark`.
- The transfer bar's fill is 1 px wide at "6.22 MiB of 17 MiB" in `transfers-1440-light`.

## 2. The lead's four observations

| Observation | Ruling |
| --- | --- |
| Sign-in subtitle shows the raw host `127.0.0.1:5173` | Overruled as a defect. DESIGN.md 15.1 requires the host under the heading, and this value is the development address of the capture. Two changes follow: set the line in `code` because it is a machine value ([S6](#navigation-shell-and-stage)), and take approval captures on a named host |
| Audit actions render as identifiers | Confirmed. [M5](#m5-audit-actions-are-shown-as-identifiers) |
| The buckets table on a phone truncates names and squeezes storage | Confirmed. [M7](#m7-the-buckets-table-on-a-phone-truncates-names) |
| The overview's two-by-two block of numbers drifts toward a KPI grid | Not the banned pattern: there are no cards and no containers. It still repeats what the page says elsewhere. [S37](#overview-and-settings) |

## 3. Must fix

Ranked. Astra applies these before the next capture run.

### M1. Object table rows break apart

`details-1440-light`, `details-1440-dark`, `delete-many-1440-light`, `preview-1440-light`, `public-url-1440-light`, `edit-metadata-1440-light`, `signed-url-1440-light`, `unfinished-1440-light`, `conflict-1440-light`, `deleted-1440-light`. The table is clean in `objects-1440-light`, `prefix-1440-light`, `delete-object-1440-dark`, `compact-1440-light` and `objects-390-light`.

The header band stops short of the selection and menu columns. Within one row the hairline under the checkbox, the name and the Size, Type and Modified cells sits at three different heights, and the menu button is offset.

Fix: every cell of a row shares one box. Row height `--pc-row`, header `--pc-row-header`, one hairline per row across the full width including the selection and menu columns, content centred on the row's middle. The header band spans every column. The rules are under `.table[data-virtual]` in `packages/ui/src/table/Table.module.css`. Recapture every bucket browser screen at all five widths.

### M2. Long names are cut twice

`details-1440-light` ("artwork-camera-ready-very-… por…"), `objects-390-light` ("artwork-camera-read… po…"), `activity-834-dark` (resource column).

Fix: one ellipsis. Keep the start, then `…`, then the end with the whole extension, as in `builds/parcel-1.4.2-…-amd64.tar.gz`. Cut to the width of the cell, not to a character count, and show the whole name when it fits. One function for object tables and the Activity resource column. The full value stays in the tooltip, on focus and on copy.

### M3. The transfer bar does not show progress

`transfers-1440-light`, `conflict-1440-light`.

Fix: fill width is bytes sent divided by the total, at least 2 px once the first byte is sent. A finished row shows the status "Done" and no bar.

### M4. The transfers dock covers other controls

`transfers-1440-light` (covers the status line), `transfers-390-light` (covers the fixed Upload button).

Fix: the dock's bottom edge sits `--pc-space-2` above the status line, and on a phone `--pc-space-2` above the Upload button, inside the safe area.

### M5. Audit actions are shown as identifiers

`overview-1440-light`, `activity-1440-light`, `activity-834-dark`, `activity-390-light`, `audit-filtered-1440-light`. Source: `web/src/activity/Activity.tsx:137`.

Fix: one map from action to a sentence-case phrase, used by the overview, the Activity list and the Action filter.

| Action | Text |
| --- | --- |
| `object.upload`, `object.update`, `object.delete`, `object.presign` | Uploaded object, Edited object metadata, Deleted object, Created signed URL |
| `bucket.create`, `bucket.update`, `bucket.delete` | Created bucket, Changed bucket settings, Deleted bucket |
| `api_key.create`, `api_key.rotate`, `api_key.revoke` | Created API key, Rotated API key, Revoked API key |
| `project.create`, `project.update`, `project.delete` | Created project, Changed project settings, Deleted project |
| `organization.create`, `organization.update`, `organization.delete` | Created organization, Changed organization settings, Deleted organization |
| `member.join`, `member.update`, `member.remove` | Joined the organization, Changed member role, Removed member |
| `invitation.create`, `invitation.revoke` | Invited member, Revoked invitation |

An action missing from the map shows its identifier in sentence case with spaces. The identifier itself appears in mono in the event's details.

### M6. Activity filters ask for API vocabulary

`activity-1440-light`, `activity-834-dark`, `activity-390-light`. The fields are a free-text "Action" and an "Actor ID" that expects a UUID.

Fix: Action is a select listing the phrases of M5. Actor is a combo box of members and API keys by name. Resource type is a select: Object, Bucket, API key, Project, Organization, Member, Invitation. The request still sends identifiers. Nobody types one.

### M7. The buckets table on a phone truncates names

`overview-390-light`, `buckets-390-light` ("public-a…").

Fix: name column `minmax(0, 1fr)`, visibility and storage `max-content`. On a phone the storage cell shows the used figure only, with `white-space: nowrap`; the quota stays in the bar and its tooltip. The objects column moves into the row's expansion.

### M8. The inspector on a phone leaves a strip of the list

`details-390-light`, `preview-390-light`, `public-url-390-light`, `audit-details-390-light`. About 30 px of the list shows at the left.

Fix: below `md` details open as their own full-width route with a back control in the header (DESIGN.md 5.3, 11.5).

### M9. The phone drawer has no logo and no fixed foot

`navigation-390-light`. The header is the word "Parcel" in text. Transfers and the account row follow the navigation instead of sitting at the bottom.

Fix: the compact logo from `packages/brand`, the same as the desktop sidebar header. Transfers and the account row are pinned above the safe area and the navigation scrolls between.

### M10. The breadcrumb shows a route segment

`token-masked-1440-light` ("Object storage / create"), `token-masked-390-light` (header reads "create").

Fix: a breadcrumb is built from page titles, never from the path. Access pages read `Organization / Project / Access`, and the create page adds `Create API key`. The phone header shows the last crumb.

### M11. Dates come in three formats

`keys-1440-light` ("1/26/2027", "12/27/2026"), `key-details-1440-light` ("1/26/2027, 2:08:55 AM"), `details-1440-light`, `details-390-light` and `audit-details-1440-light` (raw ISO with microseconds).

Fix: one shared formatter (DESIGN.md 3.3). Created and expires in tables: `26 Jan 2027`. Last used and modified in lists: relative, with the ISO value in the tooltip and the `datetime` attribute. Facts in the inspector, key details and event details: `27 Dec 2026, 07:06:02 UTC`. Copy gives ISO 8601 without fractions of a second.

### M12. Dialog titles leave out what the thing is

`delete-bucket-1440-light` ("Delete delete-me?"), `revoke-key-1440-light` ("Revoke Media exporter?"), `edit-bucket-1440-light` ("Edit drafts"), `bucket-not-empty-1440-light` ("Empty artwork first"), `delete-object-1440-dark` ("Delete temporary.txt?").

Fix: verb, kind, name in quotes. `Delete bucket "delete-me"?`, `Revoke API key "Media exporter"?`, `Edit bucket "drafts"`, `Bucket "artwork" is not empty`, `Delete object "temporary.txt"?`.

### M13. The deletion result still asks the question

`deleted-1440-light`, `deleted-390-light`. After the job the dialog keeps the question as its title and the warning sentence.

Fix: title "Deleted 2 objects", or "Deleted 1 of 2 objects". No warning. Each row has a status icon and word: "Deleted", or "Failed" with the reason. One button, "Done".

### M14. Session expired shows two messages

`expired-1440-light`, `expired-1440-dark`, `expired-390-light`. Behind the dialog the page shows a danger callout, "Sign in or send an API key.", with "Try again".

Fix: on `401` the page keeps what it showed and renders no error of its own. The dialog is the only message, with the email address filled in. Text for a person in the browser never mentions sending an API key.

### M15. The overview has no "Needs attention"

`overview-1440-light`, `overview-1440-dark`, `overview-390-light`. DESIGN.md 15.4 makes this the centre of the page, and no implementation exists.

Fix: add the section between the figures and the buckets table, built from data the app already loads: a bucket at or above 90% of its quota (caution, danger at 100%), unfinished uploads holding quota, and for people who can read keys, a key that expires within 14 days. Each row has a status icon and word, the thing as a link and one action. With no conditions, the single line "Nothing needs attention".

### M16. Organization chooser rows are cramped

`organizations-1440-light`, `organizations-1440-dark`, `organizations-390-light`. Rows are 40 px in a 360 px column and the slug's descender touches the focus ring. "Create organization" is missing.

Fix: 48 px rows in a 480 px column (DESIGN.md 15.3). Tile 32, name in `small` at 600, slug in `code-small` beneath, role or a "Personal" tag at the right, focus ring 4 px clear of the text. "Create organization" under the list.

### M17. The sidebar has no edge in three themes

`themes-1440-oled`, `themes-1440-contrast-light`, `themes-1440-contrast-dark`.

Fix: `border-inline-end: var(--pc-border-hairline) solid var(--pc-border-subtle)` on the sidebar and the rail in every theme ([R9](#5-rulings)).

### M18. Appearance is filed under the project

`settings-1440-light`, `appearance-1440-light`, `shortcuts-1440-dark`. The breadcrumb reads "Web assets / Settings" for a page that changes how Parcel looks in this browser.

Fix: move the page to `/account/appearance` with the breadcrumb `Account / Appearance`, reached from the account row at the foot of the sidebar and from the palette. Remove Settings from project navigation until project settings exist ([R3](#5-rulings)).

### M19. Workspace dialogs stack full-width buttons

`another-project-1440-dark`, `expired-1440-light`, `bucket-not-empty-1440-light`.

Fix: actions in one row, right aligned, main action last, `--pc-space-2` apart (DESIGN.md 11.4). Full-width stacked buttons belong to the stage and to phone sheets.

### M20. Tablet layout follows the old breakpoints

`details-1024-dark`: the full sidebar plus the sheet leaves 416 px of dimmed list.

Fix: full sidebar from `80rem`. Rail from `48rem`, where `[` opens the sidebar as the drawer. Inspector docks from `64rem`, is a sheet from `48rem` and a route below ([R4](#5-rulings)). Recapture every screen at 1024 and 834.

## 4. Should fix

Ranked within each group.

### Navigation, shell and stage

| # | Defect | Seen in | Fix |
| --- | --- | --- | --- |
| S1 | The switcher is a centred dialog with a flat list, a tick at the left, no tiles and "Create project" repeated | `switcher-1440-light`, `switcher-390-light` | The popover of DESIGN.md 4.4: anchored to the header button, grouped by organization, tiles, tick at the right, one "Create project" per organization |
| S2 | The palette has no sections, tiles or key hints | `search-1440-light`, `search-390-light` | DESIGN.md 4.5: 640 wide in the top third, sections, 24 px tiles, footer keys. On a phone, full height with the field at the top |
| S3 | Tile initials read "MI" for Mira Evans and "NO" for North Studios | `overview-1440-light`, `another-project-1440-dark` | First letter of the first two words, "ME" and "NS". One word gives its first two letters |
| S4 | Key hints show "Ctrl / ⌘ K" | `shortcuts-1440-dark` | The modifier of the person's own platform |
| S5 | Visibility sits at the far right, away from the bucket name | `objects-1440-light` | The status label follows the bucket segment of the breadcrumb (DESIGN.md 15.5) |
| S6 | The host line is set in Archivo | `login-1440-light` and every stage screen | `--pc-text-code`, `text-secondary` |
| S7 | First-run setup offers "Already have an account? Sign in" | `setup-1440-dark` | Remove on setup; no account exists yet |
| S8 | "Group your buckets and files in Mira Evans." and "Create a bucket to store your first files." | `project-1440-dark`, `overview-empty-1440-light` | "A project groups buckets and their objects." and "…your first objects." ([R7](#5-rulings)) |

### Tables, lists and status

| # | Defect | Seen in | Fix |
| --- | --- | --- | --- |
| S9 | The buckets column is headed "Access" | `buckets-1440-light`, `buckets-834-dark` | "Visibility" |
| S10 | The quota bar sits under the figure and the figure leaves the row's baseline | `buckets-1440-light`, `buckets-834-dark` | Figure on the baseline, 4 px bar inline before it, at least 2 px of fill once anything is stored. No bar without a quota |
| S11 | "Revoked" carries the danger tone and a warning triangle | `keys-1440-light` | Neutral tone. Danger is for a failure, and a revoked key is a finished, intended state |
| S12 | The keys table has no scopes column | `keys-1440-light` | Scopes as tags (DESIGN.md 15.13), and the column headed "Limited to" |
| S13 | Key details are written as prose | `key-details-1440-light` | A facts list, then the key's events as a table |
| S14 | The create page sums up as "1 permission for Web assets" | `create-key-1440-light` | A sentence: "This key can read objects in Web assets. It expires on 26 Jan 2027." |
| S15 | Empty first-use pages show the same primary button twice and an empty toolbar with "0 loaded" | `keys-empty-1440-light`, `storage-empty-1440-light`, `browser-empty-1440-light` | One primary button, in the empty state. No toolbar or status line until there is a row. Titles match: "No buckets", "No objects", "No API keys" |
| S16 | Deleting two objects asks to type the bucket name | `delete-many-1440-dark` | No typing. Button "Delete 2 objects" ([R8](#5-rulings)) |
| S17 | "Some files already exist" and "1 matching keys" | `conflict-1440-light` | "1 object already exists", "3 objects already exist" |

### Inspector and browser

| # | Defect | Seen in | Fix |
| --- | --- | --- | --- |
| S18 | Details and Access are a segmented control | `details-1440-light`, `details-390-light` | Tabs (DESIGN.md 11.6) |
| S19 | Facts stack label over value, which doubles their height | `details-390-light` | Label and value on one row for short values; long values (key, ETag, SHA-256) keep their own line |
| S20 | "47 B (47 bytes)" | `details-390-light` | "47 B". Exact bytes in the tooltip when they differ from the display |
| S21 | A copy button beside an empty cache control | `details-390-light` | No button for an empty value |
| S22 | "Delete object" is a full-width button at the foot | `details-390-light` | In the `…` menu of the header (DESIGN.md 15.6). The header also gains the object's tile |
| S23 | An ETag checkbox in the toolbar | `objects-1440-light` | The Columns menu |
| S24 | Grid thumbnails are letterboxed and names are set in Inter | `grid-1440-light` | `object-fit: cover`; names in `code-small` as in the list |
| S25 | Two accent lines while refreshing, under the header and under the toolbar | `transfers-1440-light` | One 2 px bar under the page header |

### Activity and states

| # | Defect | Seen in | Fix |
| --- | --- | --- | --- |
| S26 | An "Audit log" heading under an "Activity" breadcrumb | `activity-1440-light`, `activity-834-dark` | Drop the heading. The scope control moves into the toolbar |
| S27 | Filters take about 290 px before the first row on a phone | `activity-390-light` | One "Filters" button with the count of active filters ([R10](#5-rulings)) |
| S28 | The overview's activity list shows addresses and absolute times | `overview-1440-light`, `overview-390-light` | No address column, relative time. On a phone each row is a sentence and a time |
| S29 | Event details show the project as a UUID | `audit-details-1440-light` | The project's name as a link |
| S30 | Permission denied and unavailable are danger callouts on a blank page | `permission-1440-light`, `unavailable-1440-light` | A neutral state in the page's layout with a status icon and word (DESIGN.md 13) |
| S31 | The offline callout does not say how old the data is and runs to the edge | `offline-1440-light` | "Connection lost. Showing data from 14:02. Reconnecting…", inset by `--pc-gutter` |

### Overview and settings

| # | Defect | Seen in | Fix |
| --- | --- | --- | --- |
| S32 | A custom accent does not reach the theme samples or the selected ring | `appearance-1440-light` | Samples and ring read the same accent properties as the page |
| S33 | Motion offers "System, On, Reduced"; the shortcut checkbox has no group | `settings-1440-light` | "System, Full, Reduced". A "Keyboard" group heading |
| S34 | The public-bucket callout's icon is off its text line, and the checkbox reads as a label | `edit-bucket-1440-light` | Icon on the first line's centre. "I understand that anyone with an object's URL can read it" |
| S35 | Stacked fields touch | `create-key-390-light` | `--pc-space-4` between fields |
| S36 | Column widths are set in `px` | `web/src` column definitions | `rem`, so columns grow with the text |
| S37 | Four figures, two of which the page repeats | `overview-1440-light`, `overview-390-light` | Keep storage used and objects in one row. The buckets heading carries its own count: "Object storage 4 · 1 public" |

## 5. Rulings

Every item Astra left open, decided. DESIGN.md 0.2 carries each one.

| # | Question | Ruling | DESIGN.md |
| --- | --- | --- | --- |
| R1 | `Space` was bound twice; `Ctrl L` takes the address bar | `Space` selects, `Ctrl Space` toggles, `Enter` opens details. Quick look is gone; the inspector holds the preview. `Ctrl L` is removed; the path row has an "Edit path" button, also in the palette. Single-key shortcuts do nothing inside a table or grid | 12.3, 14.4, 15.5 |
| R2 | A new organization key vanished from the project's list | Project Access lists every key that can reach the project, each row saying what it is limited to. After creation the list returns to the scope just created | 15.13 |
| R3 | Where appearance lives | In the account, at `/account/appearance`, stated as a preference of this browser. No account sync. Project Settings holds project settings and is absent until they exist | 4.3, 15.17, 16.3 |
| R4 | Sidebar and sheet at 1024 | Full sidebar from 1280. Rail from 768. Inspector docks from 1024, where the list keeps 608 px; a sheet at 768 to 1023; a route below | 5.1, 5.3, 11.5 |
| R5 | How much the folds may cover | A fifth on a screen with fields, a quarter on the welcome step | 15.1 |
| R6 | Stage button on a phone | At the bottom on a step with nothing to type. After the last field on a step with fields | 15.2 |
| R7 | File or object | A file is on a person's device. Once stored it is an object | 3.3 |
| R8 | Typing a name to confirm | Never for selected objects. Only where one confirmation removes a container and everything in it. A bucket, project or organization is deleted only when empty | 11.4 |
| R9 | Sidebar edge | A `border-subtle` hairline in every theme, drawn by the shell | 5.1 |
| R10 | Filters on a phone | Collapse into one labelled "Filters" button with a count. Tags stay visible | 12.2 |
| R11 | The host line | Stays, set in `code` | 15.1 |

Astra's five adjustments within the contract:

| Adjustment | Ruling |
| --- | --- |
| Keep bucket, visibility and prefix legible on a phone | Accepted, and seen in `objects-390-light` |
| Show reserved bytes apart from stored bytes | Accepted as a second, lighter segment of the same bar, per bucket. No combined project percentage |
| Count name collisions before upload; explain the multipart risk | Accepted. A file sent in parts is checked again before completion and the transfer stops and asks. The dialog states the remaining risk in one sentence (DESIGN.md 15.5) |
| Motionless reveal sheet; a signed URL is a credential too | Accepted. A signed URL never appears in a toast, a route, a log or an approval screenshot (DESIGN.md 15.6) |
| No false precision in audit scope | Accepted. Scope is an explicit control, seen in `activity-834-dark`, and the request carries it |

From the QA record's boundaries:

- Areas without an API are absent from navigation. Correct, and now written into DESIGN.md 4.3.
- Folder deletion, download of several objects, sorting of a paged list and filters by type are removed from the contract until the API has them (12.2, 15.5).
- Preferences in this browser: accepted (R3).
- The `rem` conversion: done, see [section 7](#7-token-change).

## 6. Verdict per screen

"Approved" means approved as seen in the files listed in section 1, subject to the cross-cutting fixes M1, M2, M11, M17 and M20 where they apply.

| Screen | Verdict |
| --- | --- |
| `login`, `register`, `welcome` | Approved. S6 |
| `setup` | Approved. S6, S7 |
| `project` | Approved. S8 |
| `organizations` | Fix M16 |
| `expired` | Fix M14, M19 |
| `navigation` | Fix M9 |
| `switcher` | S1 |
| `search` | S2 |
| `shortcuts` | Fix M18. S4 |
| `another-project` | Fix M19. S3 |
| `overview` | Fix M5, M7, M15. S28, S37 |
| `overview-empty` | Approved. S8 |
| `buckets` | Fix M7. S9, S10 |
| `storage-empty`, `browser-empty`, `keys-empty` | S15 |
| `create-bucket`, `prefix`, `no-results`, `compact` | Approved |
| `edit-bucket` | Fix M12. S34 |
| `delete-bucket`, `delete-object`, `revoke-key` | Fix M12 |
| `bucket-not-empty` | Fix M12, M19 |
| `objects` | Fix M2. S5, S23 |
| `grid` | S24 |
| `details` | Fix M1, M2, M8, M11, M20. S18 to S22 |
| `preview`, `public-url` | Fix M1, M8 |
| `signed-url`, `edit-metadata`, `unfinished` | Fix M1 |
| `delete-many` | Fix M1. S16 |
| `deleted` | Fix M1, M13 |
| `conflict` | Fix M1, M3. S17 |
| `transfers` | Fix M3, M4. S25 |
| `keys` | Fix M11. S11, S12 |
| `create-key` | Fix M10. S14, S35 |
| `token-masked` | Fix M10 |
| `key-details` | Fix M11. S13 |
| `activity`, `audit-filtered` | Fix M5, M6. S26, S27 |
| `audit-details` | Fix M8, M11. S29 |
| `permission`, `unavailable` | S30 |
| `offline` | S31 |
| `settings`, `appearance` | Fix M18. S32, S33 |
| `themes` | Fix M17. The seven themes are approved as palettes |

## 7. Token change

Type, line heights, control and row heights, icons, tiles and layout widths now ship in `rem`, as the [feasibility review](opus-feasibility.md#18-pixels-or-rem) ruled. Spacing, radius, borders, the focus ring, shadows and motion distances stay in `px`.

- Changed: `packages/tokens/scripts/build.ts` writes the unit. `tokens.json` and every token name are unchanged.
- Regenerated: `packages/tokens/tokens.css`, 53 values now in `rem`. `accent.json` and `docs/design/contrast.md` came out byte for byte the same.
- Checked: the build ran in the `parcel-build` sandbox and reported 7 themes and 1269 contrast pairs with no failure.
- Not checked: the web app was not rebuilt or looked at with the new tokens. Nothing in `web/` or `packages/ui` parses a token as a pixel number, and the virtual table measures its row height from layout, so no change in rendering is expected at a 16 px root. The next capture run confirms it.

## 8. Evidence still missing

DESIGN.md 17.1 asks for these and the capture set does not have them:

1. The bucket browser at desktop width in OLED, both high contrast themes, Lunar and Lamplight. The theme captures show Settings only.
2. A capture at 200% zoom for each template, and at 320 px for templates other than the compact list.
3. Compact density for every list screen. Only the object list has it.
4. The film of the stage at 60 frames per second on desktop and phone.
5. A second capture at a raised browser font size, 20 px, now that the tokens follow it.

Approval of the slice needs the must-fix list applied, a new capture run, and a second pass of this review.
