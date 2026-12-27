# Fourth visual review of the first web slice

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | Round 4 by GPT-6.3 Astra: the 665 screenshots and 12 films written to [`screens/`](screens/) for round 4, with the round 4 mapping in the [QA record](astra-qa.md#round-4) |
| Previous review | [Third visual review of the first web slice](fable-visual-review-3.md) |
| Contract | [DESIGN.md](../DESIGN.md) version 0.5 |
| Verdict | **Not approved yet, by one defect in one area.** N21 and N22 are fixed, and so is every item of N23 to N29, N14 and N16. The sharing refusals are new in this round: their wording is right in all eleven places, and one layout defect blocks them: [N30](#5-must-fix) |

Both blocking defects of the third review are fixed. The grid draws names whole in 178 px tiles at 1440 and in two columns at 320. Every tablet capture shows the 56 px rail. The slice the third review named, from sign-in through the bucket browser, keys, activity, settings and the owner moderation states, is approved as that review promised.

Round 4 also added the states for sharing the instance does not allow. They get their first review here. Eight of their places are approved as captured. The places that show a public bucket whose links are closed stack two status labels where the contract puts them on one line, and at 320 that stack cuts every bucket name in the list to three or four characters.

## 1. What was looked at

This review is from the captures. The interface was not run, and no keyboard or screen reader was checked. The QA record was used as an index only.

| Set | Coverage |
| --- | --- |
| Grid | `grid` and `owner-grid` at 1440, 1024, 834, 390 and 320, light and dark; `zoom-grid-720`, `font-grid-1440` and `compact-grid-1440`, light and dark; `private-grid` at 1440, 834 and 390; `sharing-grid-blocked` at five widths |
| Tablet shell | `activity-filters`, `buckets`, `create-key`, `grid`, `overview` and `objects` at 834 and 1024, light and dark: 24 captures. `rail-drawer` at 834 and 1024. The sidebar's edge was measured in every capture at 834 and 1024 in the folder |
| N23 to N29, N14, N16 | `activity`, `activity-bounds`, `audit-details`, `removed-notice`, `details`, `scanning`, `pdf-tab`, `pending-link`, `flagged-link`, `quarantine-link`, `suspended`, `upload-refusals`, `keys`, `key-details`, `signed-link-closed` and `removed`, each at the widths round 4 captured, light and dark. Frames 15 to 26 of `stage-desktop.mp4` and `stage-tablet-dark.mp4`, decoded with ffmpeg |
| Sharing refusals | `sharing-create-blocked`, `sharing-bucket-blocked`, `sharing-link-blocked`, `sharing-preview-blocked`, `sharing-preview-unchecked`, `sharing-grid-blocked`, `sharing-buckets-closed`, `sharing-public-closed`, `sharing-access-blocked` and `sharing-menu-closed`, each at the widths round 4 captured, light and dark, against DESIGN.md 15.21 |

How they were looked at:

- Every capture named above was opened. One theme of each state was read at full size at 1440 or at the cited width, and the phone captures were read at full size four to a sheet. The other theme and the other widths were checked in sheets at 31 to 93 percent, which show layout and the parity of light and dark, not single characters.
- All 665 screenshots of round 4 were also turned into text with Tesseract, and that text was searched for the date order, the filter label and each sentence of section 15.21. This is a check across the whole set. It is not the source of any verdict: where the text index and the picture could differ, the picture was opened.
- Code was read in three places, to locate what the captures show: `Visibility` in `web/src/storage/buckets/Buckets.tsx`, the row menu in `web/src/storage/browser/Browser.tsx`, and the menu item in `packages/ui/src/layout/Layers.tsx`.

Limits:

- The phone and zoom captures of the grid show the first two or three rows. The names below the fold were not seen there. They are seen whole at 1440, 1024 and 834, and the longest of them, fifteen characters at 7.2 px each, needs 108 px of a 140 px tile.
- The folder `prints /` is drawn with a space before its slash in the list and in the grid, at every width. It is read as the fixture's own key and not as a defect of the name component. This was not checked against the fixture.
- A tooltip and the reason on a disabled menu item cannot be seen in a still. See [N32](#6-should-fix).
- The loading state of the PDF preview and a typed quota kept by the refused "Create bucket" dialog are reported in the QA record and are not in a capture.
- Section 15.24, the restricted objects on the overview, is outside this slice. `overview-*` was looked at for the rail only.
- What the QA record reports about answers of the server (`403` `public_exposure_blocked`, the 204 for the preview session) was not checked here.

Measured from pixels:

| What | Result |
| --- | --- |
| Grid tile | 178 px with six in a row at 1440; 172 px with five at 1024; 173 px with four at 834; 174 px with two at 390; 140 px with two at 320. Compact at 1440: 178 px, six. A 20 px root at 1440: 205 px, six. 200% zoom: 160 CSS px, four |
| Sidebar at 834 and 1024 | Its edge is at 56 px in all 326 captures of the shell at these widths. No capture shows a 155 px sidebar. The drawer in the four `rail-drawer` captures is 248 px |
| Activity columns in `activity-1440-light` | The icon starts at 375 or 376 px, the actor at 402, the action at 640 and the resource at 910, in member rows and operator rows alike |
| Dates in the 665 screenshots | None in the American order. 211 captures carry a date in the order of the contract |
| "Filters (0)" in the 665 screenshots | None. The button reads "Filters", "Filters (1)" or "Filters (2)" |
| Frame of the PDF preview | One pixel of the standard border on all four edges: `#EDE4EA` in Light, `#4B3A4D` in Dark |
| The two labels of N30 | "Public" on rows 6 to 17 and "Links closed" on rows 30 to 41 of the 48 px top bar, at 1440, 834, 390 and 320 |
| The name "artwork" in the bucket list at 320 | 45 px and whole in `buckets-320-light`; 26 px and cut to "art…" in `sharing-buckets-closed-320-light` |
| The callout of N31 | Its ground runs from 249 to 1438 px and starts at 49 px in `sharing-public-closed-1440-light`. The "Connection lost" callout in `offline-1440-light` runs from 273 to 1414 px and starts at 57 px |

## 2. The must-fix items of the third review

| Item | Verdict | Evidence |
| --- | --- | --- |
| N21 The grid cuts object names without an ellipsis | **Fixed.** `Résumé.txt`, `blueprint.png`, `changelog.md`, `folio-dark.png`, `folio-light.png`, `manifest.json` and `temporary.txt` are drawn whole at 1440, 1024 and 834, light and dark. Only the long artwork key is cut, and it follows R15: one ellipsis, ten to fifteen characters before it, and `rait.txt` after it (`artwork-camera-…rait.txt` from 390 up, `artwork-camer…rait.txt` with a 20 px root, `artwork-ca…rait.txt` at 320). The tile is 178 px with six in a row at 1440 again. 320 keeps two columns. The status label sits under the name in `owner-grid` at every width | `grid-*`, `owner-grid-*`, `zoom-grid-720-*`, `font-grid-1440-*`, `compact-grid-1440-*` |
| N22 A squeezed full sidebar where the rail belongs | **Fixed.** All 24 captures of the six views at 834 and 1024 show the 56 px rail on the sunken ground with its line. The QA record names the cause: the shell read the width once and began to listen for changes later, so a resize in between was missed. That is a state a person could reach, and the record says the shell now follows the media query itself. The full sidebar over the page is 248 px in `rail-drawer-1024-*` | The 24 captures of section 1, `rail-drawer-*` |

`rail-drawer-834-*` shows the same drawer at 834. DESIGN.md 5.3 gives it at `lg` only. It is the phone's drawer over the rail and it is accepted. The text is owed by the contract.

Round 3 asked that the captures of the old name component be retaken. They were: the `compact`, `zoom` and `font` sets, `search`, `prefix`, `preview`, `transfers`, `conflict`, `delete-many`, `revoke-key` and `unfinished`. The list cuts `artwork-camera-ready-…rait.txt` and `artwo…rait.txt` by R15 at 834 and 320.

## 3. The should-fix items of the third review

| Item | Verdict | Evidence |
| --- | --- | --- |
| N23 | Fixed and measured. The shield stands in the avatar's 24 px box, and the action and the resource start on the same pixel in every row. "Object removed by the operator" is on one line at 1440, at 1024, at 834 and with the inspector docked at 1440 | `activity-1440-light`, `activity-1024-*`, `activity-834-*`, `removed-notice-1440-light` |
| N24, N14, R14 | Fixed. Day headings and bucket dates read "27 Dec 2026"; event details, object details and key details read "27 Dec 2026, 13:15 UTC". No capture of round 4 writes a date in the American order. The browser's own date fields keep the browser's order, as R14 accepts | `activity-*`, `audit-details-*`, `removed-notice-*`, `details-*`, `key-details-*`, `buckets-1024-*` |
| N25 | Fixed. The project form is absent through frame 24 and fades in from frame 25, after the heading and the sentence have settled. No frame draws the sentence inside a field. The mark is in every frame viewed | Frames 15 to 26 of `stage-desktop.mp4` and `stage-tablet-dark.mp4` |
| N26 | Fixed. "Filters" with nothing applied; the count appears from one | `activity-834-*`, `activity-1024-*`, `activity-390-*`, `activity-320-*`, `audit-details-1440-light`, `activity-bounds-*` |
| N27 | Fixed. "From 20 Dec 2026, 18:14 UTC" and "Until 27 Dec 2026, 23:59 UTC" | `activity-bounds-320-*`, `activity-bounds-390-*`, `removed-notice-1440-light` |
| N28, N16 | Fixed. The preview has the standard border on four edges and no dark frame, in both themes. The document is loaded in every capture, the two at 834 among them | `scanning-*` at five widths, light and dark |
| N29 route line | Fixed. One line at 1440, 1024, 834, 390 and 320; the bucket's name gives up the width and the status label does not | `pending-link-*`, `flagged-link-*`, `quarantine-link-*` |
| N29 operator's message | Fixed. The block spans its column on the suspended page as it does in the inspector | `suspended-*` at five widths |
| N29 refused upload | Fixed. "Failed" with its icon, no bar and no percentage | `upload-refusals-*` at five widths |
| N29 scope tags | Fixed. 8 px between two stacked tags | `keys-1024-light`, `keys-1440-*` |
| N29 key history | Fixed. One line a row at 320 | `key-details-320-*` |
| N29 closed signing dialog | Fixed. "This object cannot be shared while it is quarantined." with "Done". See [N33](#6-should-fix) for the button | `signed-link-closed-*` at five widths |
| N29 missing object | Fixed. The heading, the sentence, "Go back" and the link share one left edge | `removed-*` at five widths |

`pdf-tab-*` is a new screen: "Open PDF in a new tab" opens a Parcel page with the bucket's breadcrumb, the key, "Object details" and the browser's own PDF viewer. It is accepted as captured in Chromium. The viewer's dark toolbar is the browser's. What other engines draw in that frame is not known, and it belongs to the cross-browser pass the QA record lists as open.

## 4. Sharing the instance does not allow

Against the table of DESIGN.md 15.21. "As written" means the sentence matches the contract word for word in every capture of the state, light and dark.

| Place | Captured | Verdict |
| --- | --- | --- |
| "Create bucket" dialog | The sentence stands under the visibility field. The dialog stays open with its name, "Public" stays chosen and the button stays enabled. No toast, no danger callout, no "Try again" | As written. `sharing-create-blocked-*` |
| Confirmation for making a bucket public | The body becomes the "Not changed." sentence. The confirming button is gone and "Close" remains | As written. `sharing-bucket-blocked-*` |
| "Create signed URL", download | The sentence stands under the form. "Download" and "1 hour" are kept and the button stays enabled | As written. `sharing-link-blocked-*` |
| Preview, `403` | The object's tile with the sentence beside it in `small`, in place of the preview. Download stays the primary button | As written. `sharing-preview-blocked-*` |
| Preview, null `url` | The same block with the sentence that says "may" | As written. `sharing-preview-unchecked-*` |
| Grid, `403` | Tiles in place of thumbnails and one line above the grid in `small`, `text-secondary` | As written. `sharing-grid-blocked-*` |
| Grid, null `url` for some objects | Not captured. `sharing-preview-unchecked-*` shows the list with the inspector | No verdict. See section 8 |
| Bucket list | "Public" stays and "Links closed" follows it under it, `caution` with its icon | The words are as written. At 320 the layout fails: [N30](#5-must-fix). `sharing-buckets-closed-*` |
| Breadcrumb badge and the object's title block | "Public" with "Links closed" under it | The words are as written. The stack is not: [N30](#5-must-fix). `sharing-public-closed-*`, `sharing-access-blocked-*` |
| Bucket page | One `caution` callout with the sentence and no action. "To ask about this, write to the operator of parcel.localhost:18088." is its second paragraph in `small` | As written. Its placement is [N31](#6-should-fix). `sharing-public-closed-*` |
| Public tab | No URL, the sentence, and the line "To ask about this…" in `small` | As written. `sharing-access-blocked-*` |
| Row menu | "Copy public URL" is disabled. The reason is not visible | The control is as written. The reason is [N32](#6-should-fix). `sharing-menu-closed-*` |
| Route line | Its last step is the status label "Links closed" | As written. `sharing-access-blocked-*` |

No capture names a scanner, a hash list or a decision about a person, and no sentence says "sharing" for the whole. `private-grid-*` shows thumbnails for a signed-in member while public sharing is off, which is what the server answered and what the QA record says.

## 5. Must fix

The rank is the one of the third review: a defect that breaks a control or a row at an approval width, or that tells a person something the contract does not allow.

### N30. "Public" and "Links closed" are stacked, and at 320 the stack cuts every bucket name

`sharing-public-closed-*` and `sharing-access-blocked-*` at 1440, 1024, 834, 390 and 320; `sharing-buckets-closed-320-light`, `-dark`. Light and dark.

Three places draw the visibility of a public bucket whose links are closed, and all three use one component that sets "Links closed" under "Public":

| Place | What the captures show |
| --- | --- |
| Top bar of the bucket page | Two labels one above the other beside the bucket's name, 6 px from the top of the 48 px bar and 6 px from its line. Neither sits on the line of the breadcrumb. At 1440 the bar has about 500 px free to the right of them |
| Title block of the object | "Public" on one line and "Links closed" on the next. The same block draws "Public" and "Awaiting scan", or "Public" and "Quarantined", side by side (`pending-link-1440-light`, `quarantine-link-1440-light`) |
| Bucket list at 320 | The Visibility column grows to the width of "Links closed". The names become `art…`, `dele…`, `rele…` and `pub…`. Without the label the same list draws `artwork`, `delete-me` and `releases` whole (`buckets-320-light`) |

DESIGN.md 15.21 says the visibility "is followed by the status label", and that the title block carries the status "beside the visibility badge". R15 says a cut name keeps at least four characters before its ellipsis, and that the place is made wider where there is no room. `art…` and `pub…` keep three. Two buckets named `releases` and `release-notes` would both read `rele…`.

The top bar is the row every page shares, and 1440, 834 and 390 are approval widths. One label closing links for one bucket takes the names from every other row of the list at 320.

Fix:

- In the top bar and in the title block, "Links closed" follows "Public" on the same line. The two wrap only where they do not fit beside the name, which is at 320.
- In the bucket list at 320, every name keeps the width it has in `buckets-320-*`. The label may take a second line of its row or the row may grow, as it does now; the name column does not pay for it.
- The stack in the Visibility cell from 390 up is accepted as captured.

## 6. Should fix

None of these blocks approval. N31 is on the screens that N30 retakes and is wanted in the same pass.

| Item | Defect | Evidence | Wanted |
| --- | --- | --- | --- |
| N31 | The callout of the bucket page touches the line of the top bar, the line of the sidebar and the right edge of the window, with rounded corners. The "Connection lost" callout of the same page stands 8 px under the bar inside the 24 px gutter | `sharing-public-closed-*` and `sharing-access-blocked-*` at five widths, against `offline-1440-light`, `offline-834-light`, `offline-390-light` | The place of the offline callout: inside the page's gutter, 8 px under the top bar |
| N32 | The reason "No public link at the moment." is not in the captures of the row menu. In the code it is a `title` attribute and text for screen readers. A `title` does not show on touch or for a keyboard. The same holds for the reasons of the moderation states in this menu | `sharing-menu-closed-*`, `packages/ui/src/layout/Layers.tsx` | The reason as a second line of the disabled item in `small`, or a tooltip of the system that opens on focus. For the accessibility pass |
| N33 | "Done" spans the closed signing dialog as a filled button. The sibling refusal has a compact outlined "Close" at the right | `signed-link-closed-1440-light`, `signed-link-closed-834-dark`, against `sharing-bucket-blocked-1440-light` | One footer for a dialog that only closes: the outlined button at the right, with one word. On a phone sheet it may span |
| N34 | At 320 an operator row of Activity leaves 4 px between "Object quarantined" and the resource, and "Object held for review" takes two lines beside a one-line resource | `activity-320-light`, `-dark`, `activity-bounds-320-*` | 8 px between the two at least; the action on one line or the resource aligned to its first line |
| N35 | With the details docked, the list does not mark the event that is open. In `audit-details-1440-*` the details belong to the first row and the only tinted row is the third, which is the pointer's hover | `audit-details-1440-light`, `-dark`, `removed-notice-1440-light` | The open row carries the selected ground while its details are shown |

## 7. Owed by the contract

Not changed by this review. DESIGN.md is revised separately.

- Section 15.21, the Signed tab of a closed object: the build writes "This object cannot be shared while it is quarantined.", which is the text the third review asked for. The contract still gives the sentence of the Public tab.
- Section 15.21: "To ask about this…" is the second paragraph of the callout on the bucket page, as captured; and the refused preview is the object's tile with the sentence beside it in `small`.
- Section 15.6: "Open PDF in a new tab" and the page it opens.
- Section 5.3: the full sidebar over the page on `[` at `md` as well as at `lg`.
- Rulings R14 and R15 of the third review, which sections 3.3 and 7.3 do not yet record.

## 8. Evidence still missing

1. After N30 and N31: `sharing-buckets-closed`, `sharing-public-closed` and `sharing-access-blocked` at five widths, light and dark, and `sharing-menu-closed` at its three.
2. The grid with a null `url` for some objects: tiles for those objects and no line above the grid. One capture at 1440 and one at 390.
3. These captures were not retaken in round 4 and show an object list of an earlier build: `columns`, `offline`, `deleted`, `no-results`, `edit-path`, `unscanned` and `scan-delayed`. The list is correct in the round 4 captures, so this does not block; they should be retaken so that the folder shows one build.
4. Keyboard order, focus rings, screen reader output, other browser engines and live playback of the stage. The QA record lists them as unverified. They belong to the accessibility and cross-browser passes, and N32 goes with them.

## 9. Verdict per area

| Area | Verdict |
| --- | --- |
| Design system, authentication, onboarding, chooser, invitations, stage motion, disabled account | Approved in rounds 2 and 3. N25 is fixed |
| Shell: rail at 834 and 1024, drawer, switcher, palette, shortcuts | Approved. N22 is fixed |
| Overview | Approved at five widths |
| Object storage: buckets, list, columns, prefix, empty and filtered states | Approved |
| Object storage: the grid | Approved. N21 is fixed |
| Object details, preview, PDF in a new tab, public URL, signed URL, metadata | Approved |
| Uploads, transfers, conflicts, unfinished uploads, deletion | Approved |
| Moderation owner states | Approved. Every item of N29 is fixed |
| Access: key list, create key, token, key details, recovery, revoke | Approved |
| Activity: list, filters, bounds, details, phone sheet | Approved. N34 and N35 are noted |
| Account appearance and settings; session expired, sign out, permission, unavailable, offline | Approved in round 2 |
| Sharing refusals: create bucket, make public, signed download link, previews, grid, Public tab, row menu, route line | Approved as captured. N32 and N33 are noted |
| Sharing refusals: a public bucket whose links are closed, in the bucket list, the top bar and the object's title block | Blocked by N30. N31 goes with it |

## 10. Verdict

**NOT APPROVED for the shipped slice as named**, because the sharing refusals are part of it. Remaining must-fix list:

1. **N30** "Public" and "Links closed" are stacked in the top bar and in the object's title block where the contract sets them on one line, and at 320 the stack cuts every bucket name in the list to three or four characters.

Everything else is approved and closed, and needs no further review: sign-in through the bucket browser with its grid, keys, activity, settings, the owner moderation states, and the sharing refusals in the dialogs, the previews, the grid, the Public tab, the row menu and the route line. N21 to N29, N14 and N16 are fixed.

A fifth review looks only at item 1 of section 8, about forty captures. When N30 passes there, the whole slice is approved.
