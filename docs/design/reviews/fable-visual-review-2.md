# Second visual review of the first web slice

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | Round 2 by GPT-6.3 Astra: the 649 screenshots, two frame sheets and two films in [`screens/`](screens/), with the round 2 mapping in the [QA record](astra-qa.md) |
| Previous review | [Visual review of the first web slice](fable-visual-review.md) |
| Contract | [DESIGN.md](../DESIGN.md) version 0.2 |
| Verdict | **Not approved yet.** Four must-fix defects remain: [N1 to N4](#4-must-fix). Everything else in the slice is approved as captured |

Of the 68 items of the first review, 66 are fixed, one is fixed in code but has no capture ([S25](#should-fix-s1-to-s37)) and one is partly fixed ([S34](#should-fix-s1-to-s37)). Nothing regressed. The four defects that block approval are new: two come from layouts the first review could not see, one from the moderation states added since, and one from the stage film.

## 1. What was looked at

This review is from the captures. The interface was not run, and no keyboard or screen reader was checked. The mapping in the QA record was used as an index only; every verdict below comes from the file named beside it.

| Set | Coverage |
| --- | --- |
| 1440, 1024, 834, 390, 320 | Every view, light and dark, in contact sheets with file names. Details were checked in full-size crops |
| Seven themes | `objects-1440-light`, `-dark`, `-oled`, `-contrast-light`, `-contrast-dark`, `-lunar`, `-lamplight`; the five `themes-1440-*` and five `themes-390-*` |
| Compact density | `compact-organizations`, `-overview`, `-buckets`, `-grid`, `-activity`, `-keys` at 1440 light, and `compact-*` of the browser at all five widths |
| 200% zoom | The twelve `zoom-*-720-light` |
| 20 px text | The twelve `font-*-1440-light` |
| Extra states | `navigation-390`, `navigation-320`, `activity-filters-390`, `activity-filters-320`, `columns-1440`, `columns-1024`, `columns-834`, light and dark |
| Stage motion | `stage-desktop.mp4` and `stage-phone.mp4`, decoded to their 48 frames each, and the two frame sheets |
| Moderation | `scanning-*` and `quarantine-*` at five widths, light and dark, against DESIGN.md 15.21 |

Code was read in three places only, to settle what a still cannot show: the moderation labels in `web/src/storage/object/Details.tsx`, the stage transition in `web/src/auth/Stage.module.css` and `web/src/shell/main.css`, and the refresh bar in `web/src/shell/Shell.tsx`.

Limits:

- The films were sampled from a paused animation timeline, as the QA record says. They show choreography, not playback speed.
- A tooltip, a focus ring and a disabled control's reason cannot be read from a still.
- No capture shows a created signed URL or a token in clear, which is the rule of the first review. `public-url-*` shows a public URL, which is allowed.

Measured from pixels:

| What | Result |
| --- | --- |
| Sidebar edge at x = 247 in `objects-1440-*` | A 1 px line in all seven themes: `#EDE4EA` light, `#4B3A4D` dark, `#241825` OLED, `#847E84` and `#676167` high contrast, `#1C234C` Lunar, `#EDE5D8` Lamplight |
| Rail edge in `objects-834-light` and `-dark` | A 1 px line at x = 55 |
| Transfer bar in `transfers-1440-light` | Fill 101 of 364 px, 27.7%, for 4.75 of 17 MiB, 27.9%. 4 px high |
| Transfers dock in `transfers-1440-light` | Ends 8 px above the status line |
| `details-1024-light` | Rail 56 px, list 608 px, inspector 360 px |
| Fold coverage, logo and button included | 13.4% `login-1440-light`, 13.4% `register` and `setup`, 22.7% `welcome-1440-light`, 8.5% `login-834-light`, 13.7% `welcome-834-light`, 9.5% `login-390-light`, 13.3% `welcome-390-light` |

## 2. The items of the first review

### Must fix, M1 to M20

| Item | Verdict | Evidence |
| --- | --- | --- |
| M1 Object table rows break apart | Fixed | `objects-1440-light`, `objects-1440-dark`, `details-1440-light`, `prefix-1440-light` |
| M2 Long names are cut twice | Fixed. The join has a new flaw, [N6](#5-should-fix) | `details-1440-light`, `objects-1024-light` |
| M3 The transfer bar does not show progress | Fixed, measured | `transfers-1440-light` |
| M4 The transfers dock covers other controls | Fixed | `transfers-1440-light`, `transfers-390-light`, `transfers-390-dark` |
| M5 Audit actions are shown as identifiers | Fixed. The identifier stays in the details, in mono | `activity-1440-light`, `overview-1440-light`, `audit-details-1440-light` |
| M6 Activity filters ask for API vocabulary | Fixed. The new row breaks when the list is narrow, [N1](#4-must-fix) | `activity-1440-light`, `audit-filtered-1440-light` |
| M7 The buckets table on a phone truncates names | Fixed at 390. At 320 the overview breaks names mid-word, [N5](#5-should-fix) | `buckets-390-light`, `overview-390-dark`, `buckets-320-light` |
| M8 The inspector on a phone leaves a strip of the list | Fixed | `details-390-light`, `preview-390-dark`, `public-url-390-light`, `audit-details-390-light` |
| M9 The phone drawer has no logo and no fixed foot | Fixed | `navigation-390-light`, `navigation-390-dark`, `navigation-320-light` |
| M10 The breadcrumb shows a route segment | Fixed | `create-key-1440-light`, `create-key-390-light` |
| M11 Dates come in three formats | Fixed | `keys-1440-light`, `details-1440-light`, `key-details-1440-light`, `audit-details-1440-light` |
| M12 Dialog titles leave out what the thing is | Fixed | `delete-bucket-1440-light`, `edit-bucket-1440-light`, `bucket-not-empty-1440-light`, `delete-object-390-light`, `revoke-key-1440-light` |
| M13 The deletion result still asks the question | Fixed | `deleted-1440-light`, `deleted-390-dark` |
| M14 Session expired shows two messages | Fixed | `expired-1440-light`, `expired-834-dark`, `expired-390-light` |
| M15 The overview has no "Needs attention" | Fixed, with its empty line | `overview-1440-light`, `overview-390-light`, `another-project-834-light` |
| M16 Organization chooser rows are cramped | Fixed | `organizations-1440-light`, `organizations-390-light`, `organizations-834-dark` |
| M17 The sidebar has no edge in three themes | Fixed, measured in seven themes | `objects-1440-oled`, `objects-1440-contrast-light`, `objects-1440-contrast-dark` |
| M18 Appearance is filed under the project | Fixed | `appearance-1440-light`, `settings-834-light`, `search-390-light` |
| M19 Workspace dialogs stack full-width buttons | Fixed | `create-bucket-1440-light`, `another-project-1440-light`, `edit-metadata-1440-light`, `expired-1440-light` |
| M20 Tablet layout follows the old breakpoints | Fixed, measured. The new widths expose [N2](#4-must-fix) | `details-1024-light`, `details-834-light`, `objects-834-light` |

### Should fix, S1 to S37

| Item | Verdict | Evidence |
| --- | --- | --- |
| S1 Switcher | Fixed. Project tiles still carry the organization's initials, [N11](#5-should-fix) | `switcher-1440-light`, `switcher-390-light` |
| S2 Palette | Fixed | `search-1440-light`, `search-1024-dark`, `search-390-light` |
| S3 Tile initials | Fixed: "ME", "NS" | `organizations-1440-light` |
| S4 Key hints | Fixed: "Ctrl K" | `shortcuts-1440-dark` |
| S5 Visibility beside the bucket name | Fixed | `objects-1440-light` |
| S6 Host line in mono | Fixed | `login-1440-light`, `invitation-1024-light` |
| S7 Sign-in link on first-run setup | Fixed | `setup-1440-dark`, `setup-320-light` |
| S8 Stage and empty-state sentences | Fixed | `project-1440-dark`, `overview-empty-1440-light` |
| S9 Column headed "Visibility" | Fixed in the table. The dialogs still say "Access", [N10](#5-should-fix) | `buckets-1440-light`, `buckets-834-dark` |
| S10 Quota bar on the row's baseline | Fixed | `buckets-1440-light`, `compact-buckets-1440-light` |
| S11 "Revoked" in a neutral tone | Fixed | `keys-1440-light`, `font-keys-1440-light` |
| S12 Scopes column, "Limited to" | Fixed | `keys-1440-light` |
| S13 Key details as facts and events | Fixed | `key-details-1440-light`, `key-details-1024-dark` |
| S14 The create page's sentence | Fixed | `create-key-1440-light`, `create-key-1024-light` |
| S15 Empty first-use pages | Fixed | `keys-empty-1440-light`, `storage-empty-1024-light`, `browser-empty-1024-light` |
| S16 No typing to delete selected objects | Fixed | `delete-many-1440-dark`, `delete-many-834-light` |
| S17 "1 object already exists" | Fixed | `conflict-1440-light`, `conflict-1024-light` |
| S18 Details and Access as tabs | Fixed | `details-1440-light`, `details-390-light` |
| S19 Facts on one row | Fixed | `details-390-light`, `details-320-light` |
| S20 "59 B" without the repeat | Fixed | `details-390-light` |
| S21 No copy button for an empty value | Fixed | `details-390-light` |
| S22 Delete in the header menu | Fixed | `details-390-light` |
| S23 ETag in the Columns menu | Fixed | `columns-1440-light`, `columns-1024-dark`, `columns-834-light` |
| S24 Grid thumbnails and names | Fixed | `grid-1440-light`, `grid-1024-dark`, `compact-grid-1440-light` |
| S25 One refresh bar | Fixed in code, not captured. `Shell.tsx` draws one bar of `--pc-space-half`. No capture shows a refresh under way | `web/src/shell/Shell.tsx`, `web/src/shell/main.css` |
| S26 No "Audit log" heading | Fixed | `activity-1440-light`, `activity-1024-dark` |
| S27 One "Filters" button on a phone | Fixed | `activity-390-light`, `audit-filtered-390-light`, `activity-filters-390-light` |
| S28 Overview activity without addresses | Fixed | `overview-1440-light`, `overview-390-light` |
| S29 Project named in event details | Fixed | `audit-details-1440-light` |
| S30 Permission and unavailable as neutral states | Fixed | `permission-1440-light`, `permission-834-light`, `unavailable-1024-dark`, `unavailable-320-light` |
| S31 The offline line | Fixed | `offline-1440-light`, `offline-834-dark`, `offline-320-light` |
| S32 Custom accent reaches samples and ring | Fixed | `appearance-1440-light`, `appearance-834-dark` |
| S33 "System, Full, Reduced" and a Keyboard group | Fixed | `settings-1440-light`, `themes-1440-oled` |
| S34 Public-bucket callout | Partly fixed. The text is right; the icon still sits about 4 px above the checkbox and its line | `edit-bucket-1440-light`, `edit-bucket-1024-dark`, `key-recovery-1024-light` |
| S35 Space between stacked fields | Fixed | `create-key-390-light` |
| S36 Column widths in `rem` | Fixed. Columns and breakpoints grow with the text | `font-objects-1440-light`, `font-keys-1440-light`, `font-buckets-1440-light` |
| S37 Two figures on the overview | Fixed | `overview-1440-light`, `overview-390-light` |

### Rulings, R1 to R11

| Ruling | Verdict | Evidence |
| --- | --- | --- |
| R1 Keys | Applied | `shortcuts-1440-light`, `shortcuts-834-dark`, `edit-path-1024-light` |
| R2 Project Access lists organization keys | Applied | `keys-1440-light`: "Project and organization keys", "Whole organization" |
| R3 Appearance lives in the account | Applied | `settings-1440-light`, `appearance-834-light` |
| R4 Sidebar and sheet | Applied, measured | `details-1024-light`, `details-834-light`, `objects-834-dark` |
| R5 Fold coverage | Applied, measured: at most 13.7% with fields, 22.7% on the welcome step | `login-1440-light`, `welcome-1440-light`, `welcome-834-light` |
| R6 Stage button on a phone | Applied | `login-390-light`, `welcome-390-light`, `project-320-light` |
| R7 File or object | Applied | `browser-empty-1440-light`, `conflict-1440-light` |
| R8 Typing a name to confirm | Applied | `delete-many-1440-light`, `bucket-not-empty-1440-light` |
| R9 Sidebar edge | Applied, measured | `objects-1440-*` in seven themes |
| R10 Filters on a phone | Applied at 390 and 320. Its rule must reach narrow lists at any width, [N1](#4-must-fix) | `audit-filtered-390-light`, `activity-filters-320-dark` |
| R11 The host line | Applied | `register-1440-dark`, `login-320-light` |

## 3. What the first review could not see

| Set | Finding |
| --- | --- |
| 390 dark | Matches light on every screen. No defect that exists in dark only |
| 1024 | The rail, the docked inspector and the 608 px list hold on every screen. Two defects: [N1](#4-must-fix) in `audit-filtered-1024-*` and `audit-details-1024-*`, [N2](#4-must-fix) in `keys-1024-*` |
| 834 | The rail and the 360 px inspector sheet hold. One defect: [N2](#4-must-fix) in `keys-834-*` |
| 320 | Dialogs become sheets, the inspector is a route, lists keep name and size. One defect: [N5](#5-should-fix) |
| Bucket browser in seven themes | All seven hold: rows, tiles, selection, the primary button and the sidebar edge. Approved |
| Appearance in the other five themes | `themes-1440-*` and `themes-390-*` hold. Approved |
| 200% zoom | The twelve templates fall to the phone layout and stay usable; nothing is clipped or overlaps. `zoom-keys-720-light` repeats [N2](#4-must-fix) |
| 20 px text | The layout drops to the rail at 1440, because breakpoints are in `rem`, and columns grow with the text. Approved. `font-activity-1440-light` clips the date fields, [N14](#5-should-fix) |
| Compact density | Seven list screens at 1440 and the browser at five widths. Rows tighten, nothing collides. Approved |
| Stage film | Not approved: [N4](#4-must-fix) |
| Moderation owner states | Not approved: [N3](#4-must-fix) |

## 4. Must fix

A defect is ranked here when it breaks a control or a row at an approval width, or when it tells a person something the contract does not allow.

### N1. The Activity filter row breaks when the list is narrow

`audit-details-1440-light`, `audit-details-1440-dark`, `audit-filtered-1024-light`, `audit-filtered-1024-dark`, `audit-details-1024-*`.

With the inspector docked, the list at 1440 is about 830 px wide. The chosen action wraps to two lines inside its select ("Uploaded" over "object"), that select grows to about 44 px and stands taller than its neighbours, its label sits 12 px above the other labels, the date fields are clipped, and Apply and Clear fall to a second row. At 1024 with details open the filters stack in two columns and take about 200 px before the first event.

The row needs about 1,100 px to sit on one line at its natural widths. Opening an event's details is the main thing a person does on this page, so the broken state is the page's normal state.

Fix: ruling [R12](#6-new-rulings). The inline row is drawn only when it fits on one line; otherwise the page shows the "Filters" button with its count, and the tags. A select's value never wraps.

### N2. The key prefix wraps in the middle of the token

`keys-834-light`, `keys-834-dark`, `keys-1024-light`, `keys-1024-dark`, `key-details-1024-light`, `revoke-key-1024-light`, `zoom-keys-720-light`.

At 834 the prefix column breaks `pcl_eg2a3ypm2pm4` into "pcl_eg2a3y" over "pm2pm4" and "Whole organization" into two lines, while the Name column beside them has about 250 px of empty space. At 1024 the last two characters of every prefix fall to a second line. A prefix is what a person reads against a secret they hold; split across two lines it cannot be compared or selected in one piece. 834 is an approval width.

Fix: ruling [R13](#6-new-rulings). The prefix and "Limited to" cells do not wrap. The Name column gives up the width and truncates first.

### N3. The moderation states do not follow section 15.21

`scanning-*` and `quarantine-*` at all five widths, light and dark. Source: `web/src/storage/object/Details.tsx`.

What is right: the three states show in the list and on a phone; "Quarantined" is `danger` with its triangle; "Under review" is `caution`; Download, Signed URL and Edit metadata are disabled on a quarantined object; a quarantined object shows no preview.

What breaches the contract:

| Where | Captured | Contract |
| --- | --- | --- |
| `pending`, label | "Scanning" | "Awaiting scan". Parcel does not know that a scan is running, only that one is owed |
| `pending`, tone and icon | `caution` with the warning hexagon, the same as "Under review" | `info` with `refresh-circle`. Waiting is not a warning, and two states must not look alike |
| `pending`, sentence | "Public and signed links may be unavailable until the scan finishes. Refresh to check again." | "This object is waiting for a scan. Its public and signed links may answer 503 until the scan finishes. Members can open it here." |
| `flagged`, sentence | "Sharing is unavailable while the operator reviews this object." | "The operator of this instance is reviewing this object. Its public and signed links are closed until they decide. Members can still download it." |
| `quarantined`, sentence | "This object cannot be opened, changed or deleted." | "The operator of this instance has blocked this object. Nobody can download, replace, change or delete it." The sentence must say who decided |
| Operator's message | A paragraph inside the callout | Its own block under the caption "Message from the operator", on `bg-sunken`, followed by "To contest this, write to the operator of <host>." |
| Inspector title block | Name only | A status badge beside the visibility badge |
| Facts list | No row | A "Scan" row |
| Route line | "releases → Private" | Its last step carries the status label and "Links closed" |
| Quarantined preview area | Nothing | The line "A quarantined object has no preview." |
| List row | The label sits at the far end of the name cell, about 110 px from the name in `scanning-1440-light` | The label follows the name |

The words matter more than the layout here. A person whose object is blocked reads this text to learn who blocked it and what to do; the captured text tells them neither.

Not built or not captured, and required by 15.21 and 17.1 before this area can be approved: a quarantined object with an operator's message, "Scan delayed", the suspended organization, "Skipped: quarantined" in a bulk deletion, the two upload refusals, and the removed object's notice. Nothing in `web/src` handles a suspended organization.

Fix: the labels, tones, icons and sentences of 15.21 as written, and captures of each state.

### N4. The stage film shows the mark jumping between steps

`stage-desktop.mp4`, `stage-phone.mp4`, `stage-desktop-proof.png`, `stage-phone-proof.png`.

Frames 1 to 14 hold the welcome step. In frame 15, one sixtieth of a second later, the mark is about half the size and about 90 px higher on desktop, the heading has changed to "Create a project" and the old sentence and button are gone. No frame lies between the two states. Fields and button then fade in over frames 16 to 22, and the folds change over frames 15 to 19.

DESIGN.md 15.2 says the mark never disappears or jumps between steps, and that it shrinks to head each step. That travelling mark is the centre of the stage. The code names the mark for a view transition of 480 ms on the spring curve (`Stage.module.css`, `main.css`), so the move is intended; the film does not show it. Either the sampling of a paused timeline does not record a view transition, or the transition does not run.

What the film does show correctly: the new fields and button fade in and are at full strength about 150 ms after the cut, well inside 480 ms; the folds draw back for the step with fields; the two-piece button keeps its seam in every frame that shows it.

Fix: record the step change by a method that captures view transitions, on desktop and phone, and include the reduced-motion variant. If the mark still jumps, the transition is broken and must be repaired. Approval needs a film in which the mark is seen moving.

## 5. Should fix

None of these blocks approval. They are ranked by how often a person meets them.

| Item | Defect | Evidence | Wanted |
| --- | --- | --- | --- |
| N5 | Bucket names break mid-word in the overview at 320: "artwo" over "rk", "delet" over "e-me" | `overview-320-light`, `overview-320-dark` | Break at a hyphen or truncate, as `buckets-320-light` does |
| N6 | The middle ellipsis leaves a gap before the tail, and cuts names that nearly fit | `objects-834-light` ("artwork-camera-re… portrait.txt"), `details-1024-light`, `grid-1440-light`, `activity-390-light`, `objects-320-light` ("folio-lig… .png") | No space after the ellipsis, as in `compact-1024-light`. Keep the extension and at least four characters before it |
| N7 | The remainder of S34: the callout icon sits above its text line | `edit-bucket-1440-light`, `key-recovery-1024-light` | Icon centred on the first line |
| N8 | "…cannot be shown again.Find and revoke the key" has no space | `key-recovery-1440-light`, `key-recovery-1024-light`, `key-recovery-390-light` | A space, or the link on its own line |
| N9 | "1 parts · 6 B" | `unfinished-1440-light` and the other widths | "1 part" |
| N10 | The bucket dialogs label the control "Access"; the table says "Visibility" | `create-bucket-1024-light`, `edit-bucket-1024-light` | "Visibility" in both |
| N11 | Every project row in the switcher carries its organization's initials | `switcher-1440-light`, `switcher-390-light` | The project's own initials on its tile |
| N12 | Object keys are set in Inter in Activity, in the overview's activity list and in the delete dialogs. A scope is sans in key details and a mono tag in the list | `activity-1440-light`, `overview-1440-light`, `delete-many-1440-light`, `key-details-1440-light` | A key and a scope are machine values: `code-small` everywhere |
| N13 | Cancel is plain text in two dialogs and outlined in the others | `create-organization-1024-light`, `another-project-1024-light` against `create-bucket-1024-light` | The outlined secondary button in every dialog |
| N14 | The date fields show the browser's "mm/dd/yyyy, --:-- --" beside dates written "27 Dec 2026", and clip at 1024 and at 20 px text | `activity-1024-light`, `font-activity-1440-light`, `activity-filters-390-light` | A field wide enough for its own placeholder, and one date order across the page |
| N15 | The empty expiry select reads "Select an item" | `font-create-key-1440-light`, `zoom-create-key-720-light` | "Choose an expiry", or a default of 30 days |
| N16 | The PDF preview shows the browser's own viewer toolbar inside the inspector | `scanning-1440-light` | The page only; Download is already in the header |
| N17 | The invitation sentence is left aligned in two lines under a centred heading | `invitation-1024-light`, `invitation-834-light`, `invitation-login-1024-light` | Centred with the heading, or one line |
| N18 | A failed transfer offers Retry, Remove and Cancel | `sign-out-1440-light`, `sign-out-1024-light` | Retry and Remove. Cancel belongs to a transfer that is running |
| N19 | The key filter is squeezed to about 80 px by the note beside it | `keys-320-light` | The note under the field at this width |
| N20 | Small things: the cache-control dash sits right of the copy column (`details-1440-light`); the object's name is repeated under a sentence that already names it (`delete-object-1024-light`); the edit-path field opens empty with no placeholder (`edit-path-1024-light`); "Created API key" wraps in `key-details-390-light`; the grid is one column at 320 (`grid-320-light`) | | |

One correction is owed by the contract, not the build: DESIGN.md 6.4 still lists "Revoked" among the `danger` examples, against S11. It will be removed in the next revision.

## 6. New rulings

| Ruling | Decision |
| --- | --- |
| R12 | A filter row is inline only when all its controls fit on one line at their natural widths. Otherwise the page shows the one "Filters" button with its count, and the active tags. The test is the width of the list, not of the window, so it holds with the inspector docked. This extends R10 |
| R13 | In a table cell a machine value, a status label and a scope never wrap. The name column gives up width and truncates first |

DESIGN.md is not changed by this review. Both rulings go into its next revision.

## 7. Verdict per area

| Area | Verdict |
| --- | --- |
| Design system: colour, type, seven themes, density, breakpoints | Approved |
| Authentication, onboarding, organization chooser, invitations, as stills | Approved |
| Stage step change, as motion | Blocked by N4 |
| Shell: sidebar, rail, drawer, switcher, palette, shortcuts | Approved |
| Overview | Approved |
| Object storage: buckets, browser, grid, columns, prefix, empty and filtered states | Approved |
| Object details, preview, public URL, signed URL, metadata | Approved |
| Uploads, transfers, conflicts, unfinished uploads, deletion | Approved |
| Moderation states in the browser and in object details | Blocked by N3 |
| Access: create key, token, key details, recovery, revoke | Approved |
| Access: the key list at 1024 and 834 | Blocked by N2 |
| Activity: the list and the phone filter sheet | Approved |
| Activity: filters with details open, and at 1024 | Blocked by N1 |
| Account appearance | Approved |
| Session expired, sign out, permission, unavailable, offline | Approved |

## 8. Evidence still missing

1. A film of the stage in which the mark is seen moving, on desktop and phone, with the reduced-motion variant.
2. Moderation: a quarantined object with the operator's message, "Scan delayed", the suspended organization, "Skipped: quarantined", both upload refusals and the removed object's notice, at 1440, 834 and 390, light and dark.
3. A capture of the refresh bar while a list reloads, to close S25.
4. Keyboard order, focus rings and screen reader output. They are outside a review from stills and belong to the accessibility pass.

## 9. Verdict

**NOT APPROVED for the shipped slice.** Remaining must-fix list:

1. **N1** The Activity filter row breaks when the list is narrow.
2. **N2** The key prefix and "Whole organization" wrap in the key list at 834 and 1024.
3. **N3** The moderation owner states do not use the labels, tones, icons and sentences of DESIGN.md 15.21, and the required states are not captured.
4. **N4** The stage film shows the mark jumping between steps.

The direction and the system are approved and need no further review. A third review looks only at the screens these four touch: `activity`, `audit-filtered` and `audit-details` at five widths; `keys`, `key-details` and `revoke-key` at 1024 and 834 with `zoom-keys`; the moderation set with its new states; and the two stage films. When those pass, the slice is approved.
