# Third visual review of the first web slice

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | Round 3 by GPT-6.3 Astra: the 454 screenshots, 12 films and 12 frame sheets written to [`screens/`](screens/) for round 3, with the round 3 mapping in the [QA record](astra-qa.md) |
| Previous review | [Second visual review of the first web slice](fable-visual-review-2.md) |
| Contract | [DESIGN.md](../DESIGN.md) version 0.3 |
| Verdict | **Not approved yet.** The four must-fix defects of round 2 are fixed. Two new ones block approval: [N21 and N22](#3-must-fix) |

All four blocking defects of the second review are fixed: the Activity filters, the key list, the moderation owner states and the travelling mark. Of the sixteen should-fix items, fourteen are fixed and two are fixed in part. S25 and S34 are closed. Round 3 also brought two defects that were not in round 2: the grid view now cuts object names without an ellipsis, and eleven tablet captures show a sidebar state the contract does not have.

## 1. What was looked at

This review is from the captures. The interface was not run, and no keyboard or screen reader was checked. The QA record was used as an index only; every verdict below comes from the file named beside it.

| Set | Coverage |
| --- | --- |
| Stage motion | All twelve films (`stage-desktop`, `stage-tablet`, `stage-phone`, each light and dark, each full and `-reduced`) decoded with ffmpeg to their 48 frames. The mark's box was measured in every frame of every film. Frames 10 to 48 of the desktop film, and frames around the step change of the other films, were viewed. The committed `*-proof.png` sheets were not relied on |
| Activity | `activity`, `audit-filtered`, `audit-details`, `activity-filters` at 1440, 1024, 834, 390 and 320, light and dark; `font-activity-1440-light` |
| Key list | `keys`, `key-details`, `revoke-key` at 1024 and 834, light and dark; `zoom-keys-720`; `keys-320`, `key-details-320` |
| Moderation | `owner-list`, `owner-grid`, `unscanned`, `scan-complete`, `scanning`, `scan-delayed`, `under-review`, `flagged-link`, `pending-link`, `quarantine`, `quarantine-plain`, `quarantine-link`, `signed-link-closed`, `delete-many`, `skipped-quarantined`, `replacement-blocked`, `upload-refusals`, `removed`, `removed-notice`, `suspended`, `suspended-chooser`, `suspended-switcher`, `suspension-lifted`, `account-disabled`, against DESIGN.md 15.21 |
| Should-fix items | The captures named for N5 to N20, S25 and S34 in the second review, and the same screens at the other widths where round 3 retook them |

Text was read at full size in at least one theme for every state. The other theme and the other widths were checked in contact sheets with file names, which show layout and the parity of light and dark, not single characters.

Code was read in two places only, to locate what the captures show: the name component in `packages/ui/src/format/index.tsx` and the shell in `web/src/shell/Shell.tsx` with `Shell.module.css`.

Limits:

- The films were sampled from a paused animation timeline, as the QA record says. They show choreography, not playback speed.
- A tooltip, a focus ring and the reason on a disabled control are judged from the text beside them, not from hover.
- What the QA record reports about answers of the server (401 against 403 at sign-in, 403 on a closed signed URL) was not checked here.
- Captures of the public report form and of closed links (`report-*`, `closed-link-*`) arrived in the folder while this review was written. They are outside this slice and were not reviewed.

Measured from pixels:

| What | Result |
| --- | --- |
| The mark in the full-motion films at 1440 and 1024, light and dark | 90 px wide through frame 15, 44 px at rest. Largest change between two frames: 7 px in width, 11 px in the height of its centre. At rest by frame 41 at the latest, about 433 ms after the step change |
| The mark in the full-motion films at 390, light and dark | 90 px to 46 px. Largest change between two frames: 6 px in width, 1 px in its centre |
| The mark in the six reduced-motion films | New size in one frame, at frame 15. Text, fields and buttons cross-fade over frames 15 to 20 |
| Frames in which the mark is absent | None, in 12 films of 48 frames |
| Refresh bar | One accent band, 2 px high, at y 48 to 49, 1192, 968 and 390 px wide in `refreshing-1440-dark`, `refreshing-1024-light`, `refreshing-390-dark` |
| Grid tile | 129 px wide at 1440 with eight tiles in a row, 153 px at 1024, 149 px at 834, 140 px at 320. Round 2: 178 px at 1440 with six in a row (`compact-grid-1440-light`) |
| Sidebar in the eleven captures of N22 | About 155 px wide on the page's own ground. The rail in the other tablet captures is 56 px on the sunken ground |
| Operator rows in `activity-1440-light` | The action starts 14 px and the resource 27 px to the right of the same columns in the rows above and below |

## 2. The items of the second review

### Must fix, N1 to N4

| Item | Verdict | Evidence |
| --- | --- | --- |
| N1 Activity filter row | **Fixed.** With the inspector docked the page shows one "Filters (1)" button and the tag "Uploaded object"; no select wraps. The full row is drawn on one line only where it fits, and the date fields show their whole placeholder | `audit-details-1440-light`, `-dark`, `audit-details-1024-light`, `-dark`, `audit-filtered-1440-*`, `activity-1440-*`, `activity-1024-*`, `audit-filtered-1024-*`, `activity-filters-390-*`, `activity-filters-320-*`, `font-activity-1440-light` |
| N2 Key prefix and scope | **Fixed.** Every prefix and "Whole organization" sit on one line; the Name column gives up the width | `keys-834-light`, `-dark`, `keys-1024-light`, `-dark`, `zoom-keys-720-light`, `key-details-1024-*`, `key-details-834-light`, `revoke-key-834-light`, `revoke-key-1024-light` |
| N3 Moderation owner states | **Fixed.** Details in the table below | The moderation set of section 1 |
| N4 Travelling mark | **Fixed.** The mark is seen shrinking and rising over about fifteen frames with no step larger than 7 px, on desktop, tablet and phone, light and dark. It is in every frame. The two-piece button keeps its seam in every frame viewed | The twelve films |

N3 against DESIGN.md 15.21:

| State | Captured | Verdict |
| --- | --- | --- |
| Awaiting scan | `info` with `refresh-circle`; "This object is waiting for a scan. Its public and signed links may answer 503 until the scan finishes. Members can open it here." | As written |
| Scan delayed | `caution`; "The last scan of this object did not finish. Parcel tries again on its own. Its public and signed links may answer 503 until a scan succeeds." | As written |
| Under review | `caution`; the sentence of 15.21; Signed URL disabled with its reason beside it, Download enabled | As written |
| Quarantined, with a message | `danger`; the sentence names the operator; "Message from the operator" over its own sunken block with the line breaks kept; "To contest this, write to the operator of parcel.localhost:18088."; Download, Signed URL and Edit metadata disabled with the reason; "A quarantined object has no preview." | As written |
| Quarantined, without a message | No block and no stand-in text (`quarantine-plain-*`) | As written |
| Title block, facts, route line | The status badge sits beside the visibility badge; a "Scan" row reads "Not scanned" or "Nothing found" in plain text with no green tick; the route line ends with the status label and "Links closed" | As written |
| Access tab | "This object has no public link while it is under review." and the quarantined form; a pending public object keeps its URL with the label and "This link may answer 503 until the scan finishes." | As written |
| List and grid | The label follows the name (`owner-list-*`); the label sits under the name in a tile (`owner-grid-*`) | As written. The names in the tiles fall under [N21](#3-must-fix) |
| Bulk deletion | The count and the size cover the eligible objects only ("Delete 1 object?"), the other row reads "Skipped: quarantined", and the result reads "Deleted 1 of 2 objects" | As written |
| Replacement and upload refusals | "A quarantined object cannot be replaced."; "This instance does not accept this type of file."; "Too large for this instance. This instance accepts files of at most 1048576 bytes." Each offers Remove only | As written |
| Removed object | "This does not exist, or you do not have access to it." with the link "See what the operator removed"; the event's details carry the operator's message, the actor "Instance operator" and no address or client | As written |
| Suspended organization | The status label, a title that names the host and the organization, the two sentences, the message, the contest line and "Switch organization"; the sidebar keeps the switcher and the account only; the chooser and the switcher mark the organization "Suspended"; `suspension-lifted-*` shows the event | As written |
| Disabled account at sign-in | A `danger` callout "The operator of this instance has disabled this account.", the message block and the contest line (`account-disabled-*`) | Approved as captured. See below |

The disabled-account screen follows the login contract in `packages/contracts/openapi.yaml`, which answers 403 `account_disabled` after the right password only. That settles open decision 9; the decision is recorded in the [feasibility review](opus-feasibility-moderation.md) and in the threat model. DESIGN.md 0.3 section 15.1 still says the screen cannot say this. The text is owed by the contract, not the build.

### Should fix, N5 to N20, S25 and S34

| Item | Verdict | Evidence |
| --- | --- | --- |
| N5 | Fixed. Bucket names stay on one line and truncate at the end | `overview-320-light`, `-dark` |
| N6 | Fixed in the list: no gap after the ellipsis, the tail keeps the extension and four characters. **Regressed in the grid**: see [N21](#3-must-fix) | `details-1440-light`, `objects-834-light`, `objects-320-light`; `grid-*` |
| N7, S34 | Fixed. The callout icon sits on the first line. S34 is closed | `edit-bucket-1440-light`, `edit-bucket-390-dark`, `key-recovery-1024-light`, `key-recovery-390-light` |
| N8 | Fixed. The link has its own line | `key-recovery-1440-light`, `key-recovery-390-light` |
| N9 | Fixed: "1 part · 6 B". The 834 and 320 captures were not retaken | `unfinished-1440-light` |
| N10 | Fixed: "Visibility" in both dialogs | `create-bucket-1024-light`, `edit-bucket-1440-light` |
| N11 | Fixed. Each project carries its own initials | `switcher-1440-light` |
| N12 | Fixed. Keys are mono in Activity, the overview and the delete dialogs; the scope is a mono tag in key details | `activity-1440-light`, `overview-1440-light`, `delete-many-1440-light`, `key-details-1024-light` |
| N13 | Fixed. Cancel is the outlined button in both dialogs | `create-organization-1024-light`, `another-project-1024-light` |
| N14 | Fixed in part. The fields no longer clip. The date order went the wrong way: see [N24](#4-should-fix) | `activity-1440-light`, `font-activity-1440-light`, `activity-filters-390-light` |
| N15 | Fixed. The expiry opens on 30 days | `create-key-1440-light`, `font-create-key-1440-light` |
| N16 | Fixed in part. The viewer's toolbar is gone. A dark frame is left: see [N28](#4-should-fix) | `scanning-1440-light` |
| N17 | Fixed. The sentence is centred under the heading | `invitation-1024-light`, `invitation-login-1024-light` |
| N18 | Fixed. A failed transfer offers Retry and Remove | `failed-transfer-1024-light`, `sign-out-1440-light` |
| N19 | Fixed. The note sits under the filter | `keys-320-light` |
| N20 | Fixed: the cache-control dash is aligned; the delete dialog names the object once; the path field has a placeholder; "Created API key" is on one line at 390; the grid has two columns at 320. The narrower tile that gave two columns is the cause of N21 | `details-1440-light`, `delete-object-1024-light`, `edit-path-1024-light`, `key-details-390-light`, `grid-320-light` |
| S25 | Fixed and measured: one 2 px accent band under the top bar while a list reloads. Closed | `refreshing-1440-dark`, `refreshing-1024-light`, `refreshing-390-dark` |

## 3. Must fix

A defect is ranked here when it breaks a control or a row at an approval width, or when it tells a person something the contract does not allow.

### N21. The grid cuts object names without an ellipsis

`grid-1440-light`, `grid-1440-dark`, `owner-grid-1440-light`, `-dark`, `owner-grid-834-light`, `-dark`, `grid-1024-light`, `grid-834-light`, `grid-320-light`, `owner-grid-320-light`.

At 1440 the grid shows names that no object has:

| Shown | The object's name |
| --- | --- |
| `Rsumé.txt` | `Résumé.txt` |
| `brint.png` | `blueprint.png` |
| `fdark.png` | `folio-dark.png` |
| `fight.png` | `folio-light.png` |
| `fest.json` | `manifest.json` |
| `trary.txt` | `temporary.txt` |
| `arait.txt` | `artwork-camera-ready-…-portrait.txt` |
| `hbook.pdf`, `ioice.txt`, `poofs.txt` | `handbook.pdf`, `invoice.txt`, `proofs.txt` |

No ellipsis is drawn in any of them; one tile in the same row shows `c…elog.md` with its ellipsis. At 1024, 834 and 320 the ellipsis is drawn, but names of twelve to fourteen characters are still cut to one, two or three leading characters: `h…book.pdf`, `i…oice.txt`, `m…fest.json`, `fo…dark.png`, `fo…ight.png`.

DESIGN.md 7.3 says a key truncates in the middle and that there is one ellipsis. Section 2.2 says the object is the interface. A person looking for `folio-dark.png` in this grid finds `fdark.png`, and cannot tell a cut name from a whole one. 1440 and 834 are approval widths.

This is a regression. In round 2 a tile was 178 px wide with six in a row at 1440, and every one of these names was drawn whole. In round 3 a tile is 129 px wide with eight in a row. The name is built in `packages/ui/src/format/index.tsx`, which gives the leading part a width counted in whole characters; where that width is one character the captures show the cut with no ellipsis.

`zoom-grid-720-light`, `font-grid-1440-light` and `compact-grid-1440-light` were not retaken in round 3 and still show the old grid.

Fix: ruling [R15](#5-new-rulings). A name that fits is drawn whole. A cut name always shows its one ellipsis and keeps at least four characters before it. A tile is wide enough to draw a name of about twenty characters, or the name takes two lines before it is cut. Two columns at 320 stay. Recapture `grid` and `owner-grid` at five widths, light and dark, with `zoom-grid`, `font-grid` and `compact-grid`.

### N22. Eleven tablet captures show a squeezed full sidebar where the rail belongs

At 834: `activity-filters`, `buckets`, `create-key`, `grid`, `overview`. At 1024: the same five and `objects`. Light and dark.

These captures show the full sidebar with the wordmark, the switcher and the labelled items, beside the page and about 155 px wide. It has the page's own ground, no padding at the window's edge and no line between it and the page. The other captures of the shell at these widths, 66 at 834 and 64 at 1024 in Light, show the 56 px rail on the sunken ground. The second review measured the rail on these same screens.

DESIGN.md 5.3 gives the rail at `md` and `lg`. The full sidebar may appear at `lg` over the page, on `[`; it is never beside the page at these widths, and it is 248 px wide when it is drawn. What the captures show is neither state.

The cause is not established. `Shell.tsx` sets the rail from the window's width and listens for a change of width, so the state should not be reachable by resizing alone. `Shell.module.css` has a rule for a sidebar that is not a rail below 80 rem, with no ground, no padding and no border, and that rule matches what the captures show. Either a person can reach this state, and then the shell is broken at an approval width, or the way the captures were made produced it, and then these eleven screens have no valid capture at 834 and 1024.

Fix: say how these captures were made. If the state can be reached in the interface, repair it so that the rail holds at `md` and `lg`. In both cases recapture the eleven screens at 834 and 1024, light and dark.

## 4. Should fix

None of these blocks approval. They are ranked by how often a person meets them.

| Item | Defect | Evidence | Wanted |
| --- | --- | --- | --- |
| N23 | Rows whose actor is the instance operator leave the column grid of the Activity list: the action starts 14 px and the resource 27 px to the right of the other rows, and the actor's name 8 px to the left, because the 16 px shield stands where a 24 px avatar stands. "Object removed by the operator" wraps to two lines at 834 and with the inspector docked at 1440 while the resource column has room | `activity-1440-light`, `activity-1024-light`, `activity-834-light`, `-dark`, `removed-notice-1440-light`, `font-activity-1440-light` | The shield in a 24 px box. Fixed columns for action and resource in every row. The action on one line |
| N24 | Activity writes dates in the American order: "Dec 27, 2026" in day headings and tags, "Dec 27, 2026, 11:51:18 UTC" in an event's details. Access, object details and the overview write "27 Dec 2026, 11:47:19 UTC". N14 asked for "one date order across the page" and was read as the order of the browser's field; that wording was mine and it was wrong | `activity-*`, `audit-details-*`, `removed-notice-*`, `suspension-lifted-*` against `key-details-1024-light`, `details-1440-light` | Ruling [R14](#5-new-rulings): "27 Dec 2026" everywhere, as DESIGN.md 3.3 says |
| N25 | In full motion at 1440 and 1024 the heading and the sentence travel across the "Project name" field for about six frames while that field already stands at full strength in its final place. In frame 18 the sentence is drawn inside the focused field. The phone films do not show it | Frames 17 to 22 of `stage-desktop.mp4`, `stage-desktop-dark.mp4`, `stage-tablet.mp4`, `stage-tablet-dark.mp4` | The new fields fade in after the old text has left their place, or the old text fades out before it reaches them |
| N26 | The button reads "Filters (0)" when nothing is applied | `activity-1024-light`, `activity-834-light`, `activity-390-light`, `activity-320-light` | "Filters". The count appears from one |
| N27 | A date tag does not say which bound it is: "× Dec 20, 2026, 18:14:00 UTC" | `removed-notice-1440-light` | "From 20 Dec 2026, 18:14 UTC" and "Until …" |
| N28 | The PDF preview has a near-black frame, 3 px of `#1F1F1F`, on its top, left and right edges in Light, and none at the bottom. At 834 the capture caught the preview while loading: "Loading preview…" in Light and an empty dark block in Dark | `scanning-1440-light`, `scanning-1024-light`, `scanning-390-light`, `scanning-834-light`, `-dark` | The page on the sunken ground with the standard border, the same in both themes while it loads |
| N29 | Small things: the last step of the route line falls to a second line (`quarantine-link-1440-light`, `pending-link-1440-light`, `flagged-link-834-dark`); the operator's message block hugs its text on the suspended page and spans the column in the inspector (`suspended-1440-light` against `quarantine-1440-light`); a refused upload shows a full accent bar under "Failed" (`upload-refusals-*`); two scope tags stack with about 3 px between them at 1024 (`keys-1024-light`); three history cells wrap at 320 (`key-details-320-light`); the closed signed URL dialog has only its close button and no "Done" (`signed-link-closed-*`); the "Resource unavailable" block is indented about 20 px from the link under it (`removed-1440-light`) | | |

## 5. New rulings

| Ruling | Decision |
| --- | --- |
| R14 | A written date follows DESIGN.md 3.3 on every page: "27 Dec 2026", with a time "27 Dec 2026, 14:02 UTC". The browser's own date field keeps the order the browser gives it, and that difference is accepted. This replaces the wording of N14 |
| R15 | A name that fits its place is drawn whole. A cut name shows exactly one ellipsis, keeps at least four characters before it, and keeps its extension with four characters before that. Where there is no room for this, the place is made wider or the name takes a second line; the name is never cut without its ellipsis. This extends R13 and DESIGN.md 7.3 |

Owed by the contract, not the build, and not changed by this review because DESIGN.md is being revised to 0.4 separately:

- Section 15.1 and open decision 9: the disabled-account state at sign-in, as captured.
- Section 15.2: under reduced motion the mark is redrawn at its new size and place in one frame, with no travel. The films show this and it is what "changes size in place" means.
- Section 15.21: the sentence in a signed URL dialog for a closed object reads "This object has no public link while it is quarantined." A signed URL is not a public link; "This object cannot be shared while it is quarantined." is the better text.
- Rulings R12 to R15, and "Revoked" in section 6.4, as the second review said.

## 6. Verdict per area

Areas that round 3 did not touch keep the verdict of the second review and were not looked at again.

| Area | Verdict |
| --- | --- |
| Design system: colour, type, seven themes, density, breakpoints | Approved in round 2 |
| Authentication, onboarding, organization chooser, invitations, as stills | Approved in round 2 |
| Stage step change, as motion, with reduced motion | Approved. N25 is noted |
| Sign-in for a disabled account | Approved as captured |
| Shell: drawer, switcher, palette, shortcuts | Approved in round 2 |
| Shell: the rail at 834 and 1024 | Blocked by N22 |
| Overview | Approved at 1440, 390 and 320. At 834 and 1024 it waits on N22 |
| Object storage: buckets, list, columns, prefix, empty and filtered states | Approved. `buckets` and `objects` at 834 and 1024 wait on N22 |
| Object storage: the grid | Blocked by N21 |
| Object details, preview, public URL, signed URL, metadata | Approved |
| Uploads, transfers, conflicts, unfinished uploads, deletion | Approved |
| Moderation owner states: list, details, links, deletion, refusals, removed object, suspended organization | Approved |
| Access: key list, create key, token, key details, recovery, revoke | Approved. `create-key` at 834 and 1024 waits on N22 |
| Activity: list, filters, details, phone sheet | Approved. N23 and N24 are noted |
| Account appearance and settings | Approved in round 2 |
| Session expired, sign out, permission, unavailable, offline | Approved in round 2 |

## 7. Evidence still missing

1. The grid after N21: `grid` and `owner-grid` at five widths, light and dark, with `zoom-grid-720`, `font-grid-1440` and `compact-grid-1440`.
2. The eleven screens of N22 at 834 and 1024, light and dark, with a note of how they were captured.
3. Round 3 changed the name component, which every list of objects uses. These captures were not retaken and still show round 2: `compact-*`, `zoom-objects`, `zoom-details`, `font-objects`, `font-details`, `search`, `prefix`, `preview`, `transfers`, `conflict`, `delete-many-320`, `revoke-key-320`, `unfinished-834` and `unfinished-320`. The list is correct in the round 3 captures at five widths, so this does not block; the stale files should be retaken with N21 so that the folder shows one build.
4. Keyboard order, focus rings and screen reader output. They are outside a review from stills and belong to the accessibility pass. The QA record lists them as unverified, with other browsers and live playback of the stage.
5. The public report form and the closed-link pages, which arrived during this review, need their own review.

## 8. Verdict

**NOT APPROVED for the shipped slice.** Remaining must-fix list:

1. **N21** The grid view cuts object names without an ellipsis at 1440, and cuts names that would fit at every width.
2. **N22** Eleven captures at 834 and 1024 show a squeezed full sidebar where the rail belongs. Explain the captures, repair the state if a person can reach it, and recapture.

Everything the second review blocked is now approved: the stage motion with its reduced variant, the Activity filters, the key list, and the whole set of moderation owner states with the suspended organization and the disabled account. A fourth review looks only at the captures of items 1 and 2 in section 7. When those pass, the slice from sign-in through the bucket browser, keys, activity, settings and the owner moderation states is approved.
