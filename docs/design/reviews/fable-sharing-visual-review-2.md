# Sharing, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. Against `docs/design/DESIGN.md` 0.11. Follows [visual review 1](fable-sharing-visual-review-1.md).

## Verdict

**CHANGES REQUIRED.**

The fixes of review 1 hold. Two things stop approval: the route line of a link's page is cut off wherever the page is taller than the window, and object names in the Links table are cut to one or two letters on a phone.

| Severity | Count | Findings |
| --- | --- | --- |
| Must-fix | 2 | S34, S35 |
| Should-fix | 9 | S36 to S44 |
| Note | 3 | S45 to S47 |

Of S1 to S27, 26 are fixed. S17 is fixed in five of its six points, and the sixth regressed (S34). S29 and S33 are applied. S28, S30, S31 and S32 were notes and are unchanged.

## What was reviewed

520 files in `docs/design/reviews/screens/phase2-sharing/`: 65 states at 1440, 1024, 768 and 390, light and dark. Seven states are new: `bulk-revoke-others`, `create-no-password`, `detail-error`, `edit-latest`, `links-offline-empty`, `quick-policy-retry`, `tools-error`. `links-error` is now a refusal from the server.

| Pass | States | What was looked at |
| --- | --- | --- |
| 390 dark | All 65 | Every file |
| 1024 light | All 65 | Every file |
| 1440 | 13 | `links`, `tools-keys`, `detail-limit`, `key-create` in light. `detail-revoked`, `links-error` and the seven new states in dark |
| 768 | 8 | `detail`, `links`, `links-filter-empty`, `snippet`, `reveal-curl`, `tools-off`, `quick-conflict` in dark. `detail-revoked` in light |
| 390 light | 7 | `links`, `detail`, `detail-revoked`, `snippet`, `reveal-curl`, `quick-conflict`, `links-filter-empty` |

That is 158 of the 520 files. The other 362 were not opened.

Code read: `web/src/sharing`, `packages/ui/src` and `web/src/api/Feedback.tsx`. Nothing was built or run.

**Limits of the evidence.**

- No capture script in the repository names this folder, so touch emulation at 390 could not be confirmed from code. The pictures agree with it: 44 px controls, 48 px rows and the "Paste here" field.
- No capture shows a row at rest under a mouse. See S45.
- The headers of the Links table are not sort controls, so no picture shows a sorted column. That part of S7 is confirmed from code.

## S1 to S33

| Finding | Result | Seen in |
| --- | --- | --- |
| S1 Refused link | Fixed | `create-policy-changed-390-dark.png`, `-1024-light.png`. One caution callout, "A password is required now." under the field. The settings are read again on refusal (`Editor.tsx:146`) |
| S2 Refused quick share | Fixed | `quick-policy-1024-light.png`, `quick-policy-retry-1440-dark.png`. The weight of its buttons is S38 |
| S3 Filter labels | Fixed | `links-filter-empty-390-light.png`, `-768-dark.png` |
| S4 Host in place of the link | Fixed | `quick-results-1024-light.png`, `quick-dock-1024-light.png`, `quick-conflict-390-light.png` |
| S5 "· you" cut | Fixed | `links-1024-light.png`: "Mira Ok… · you" |
| S6 Snippet columns | Fixed | `snippet-1024-light.png`, `snippet-768-dark.png`, `quick-policy-retry-1440-dark.png` |
| S7 Five glyphs | Fixed | "Open page" in `detail-limit-1440-light.png`, the key tile in `tools-keys-1440-light.png`. `Table.tsx:179` and `Buckets.tsx:124` use `arrow-up3`, `Links.tsx:175` uses `info-circle`. `arrow-up4` and `arrow-left4` are gone from the registry |
| S8 Error state | Fixed | `links-error-1440-dark.png`, `detail-error-1440-dark.png`, `tools-error-1440-dark.png`, `links-offline-empty-1440-dark.png`. The sentence is S36 |
| S9 Address column | Fixed | `links-1024-light.png` shows the path whole. `links-768-dark.png` shows the copy button under "Link" |
| S10 Status baseline | Fixed | `links-1440-light.png` at 400 %: under half a pixel |
| S11 Date wraps | Fixed | `links-1024-light.png`, `links-768-dark.png` |
| S12 Skeleton | Fixed | `links-loading-1024-light.png`, `links-offline-empty-1440-dark.png` |
| S13 Two callouts | Fixed | `links-off-1024-light.png`, `tools-off-768-dark.png`. One block is left: S41 |
| S14 Empty filter result | Fixed | `links-filter-empty-768-dark.png` |
| S15 "All links" | Fixed | `detail-limit-1440-light.png` |
| S16 Facts under `xl` | Fixed | `detail-1024-light.png`, `detail-768-dark.png`. The rows drift: S42 |
| S17 Figures and facts | Five of six fixed. **The route line regressed** | `detail-limit-1440-light.png`, `detail-revoked-768-light.png`. See S34 |
| S18 "This instance allows…" | Fixed | `object-create-1024-light.png`, `tools-1024-light.png` |
| S19 Primary of a created link | Fixed | `created-1024-light.png`, `quick-created-1024-light.png` |
| S20 Revoking another's link | Fixed | `revoke-other-1024-light.png` |
| S21 Revoking several | Fixed | `bulk-revoke-1024-light.png`, `bulk-revoke-others-1440-dark.png` |
| S22 Missing captures | Fixed | `create-no-password-1440-dark.png`, `edit-latest-1440-dark.png` |
| S23 Folder fields | Fixed | `quick-paste-1024-light.png`, `snippet-1024-light.png` |
| S24 Pasted picture | Fixed | `quick-paste-1024-light.png`, `quick-files-1024-light.png` |
| S25 Name taken | Fixed as written | `quick-conflict-768-dark.png`. The title I asked for is wrong in this state: S37 |
| S26 Reveal sheets | Fixed | `reveal-curl-768-dark.png`, `reveal-flameshot-1024-light.png`, `reveal-sharex-1024-light.png`, `tools-rotated-1024-light.png`. The phone block is S40 |
| S27 Forms | Fixed | `tools-1024-light.png`, `tools-off-768-dark.png`, `tools-expiry-1024-light.png`, `key-create-1440-light.png`, `snippet-390-light.png`. On touch the two sizes part again: S39 |
| S28 Settings tab | Unchanged, note | `Sharing.tsx` has two tabs |
| S29 Ended row "in 30 d" | Applied | `links-1440-light.png` |
| S30 Danger in dark is orange | Unchanged, note | Now also the confirming button in `bulk-revoke-others-1440-dark.png` and the callout in `detail-error-1440-dark.png` |
| S31 Disabled primary in dark | Unchanged, note | `create-no-password-1440-dark.png`: beside a bordered "Cancel" it reads as a quiet button |
| S32 Dock covers the list | Unchanged, note | `quick-dock-1024-light.png` |
| S33 Paste on touch | Applied | `quick-clipboard-390-dark.png`. 1024 keeps "Press Ctrl V" |

## Must-fix

### S34. The route line is cut off when the page is taller than the window

`detail-390-light.png`, `detail-revoked-390-light.png`, and at 390 also `detail-limit`, `detail-password`, `detail-undo-expired`, `revoked-undo` and `revoke-other`. At 1024: `detail-revoked-1024-light.png`, `detail-undo-expired-1024-light.png`, `revoked-undo-1024-light.png`.

On a phone the line shows "shares-2c121014" and a sliver of a tile between two rules. The link, its status and who can open it are gone. At 1024 the third step, "Nobody" and "Revoked", is sliced by the rules. The line is whole at 768 and 1440 only because those pages fit their window. A shorter laptop window would cut it there too.

This regressed with S17, which asked for a line that scrolls sideways.

Cause, read from the code and not run: `.route` takes `overflow-x: auto` (`Sharing.module.css:96`) and is a direct child of `.content.scroll`, a column flex box of fixed height (`base.css:157` to `170`). The line is the one child allowed to shrink below its content.

Fix:

1. `.route` gets `flex: none`.
2. The stacked form under 768 px is already written (`Sharing.module.css:183` to `192`) and section 11.15 asks for it on a phone. Capture it: no picture shows it yet.
3. Capture `detail-revoked` at all four widths again.

### S35. Object names are cut to one or two letters

`links-390-light.png`, `links-390-dark.png`, `quick-conflict-390-light.png`. Also `links-1440-light.png` and `links-1024-light.png`.

On a phone `q4-report.pdf`, 13 characters, reads "q… port.pdf". The others read "f… m6f5.txt", "de…otes.txt", "ol…otes.txt", "ch… elog.txt". The name is the row's identity, and four rows read the same.

At 1440 `deployment-notes.txt` reads "deploym… otes.txt" in a row that is 1192 px wide. At 768 the same name is whole (`links-768-dark.png`).

Cause: Object is the one column without a width (`Links.tsx:364`), so it gets what six fixed columns leave.

Fix:

1. **Phone.** The status label moves under the name, inside the Object cell: name on the first line, status on the second in `caption`. The Status column goes and the row is 56 px high. The row still shows object, status and the copy button, as section 15.25 asks.
2. **From `xl`.** Status, Expires, Downloads, Password and Created take their compact widths at every width (`Links.tsx:391` to `438`). That frees 80 px for Object. Owner keeps 11 rem.
3. **At `lg`.** "deploym…otes.txt" at 1024 is accepted.
4. The gap after the ellipsis differs from row to row ("de…otes.txt", "q… port.pdf"). Look at it again once the widths are right.

## Should-fix

**S36. The error does not say what failed.** `links-error-1440-dark.png`, `detail-error-1440-dark.png`, `tools-error-1440-dark.png`. All three read "Parcel could not finish this request." Section 13 asks for what failed in plain words. `Failure` already takes a `failure` sentence (`Feedback.tsx:126`). Pass "The links could not be loaded.", "This link could not be loaded." and "The upload keys could not be loaded."

**S37. "Not shared yet" above two links that work.** `quick-conflict-1024-light.png`, `quick-conflict-390-light.png`. Two files got a link and one failed. The title of S25 was mine and did not cover this case. With at least one link created the title counts: "2 of 3 shared". "Not shared yet" stays for a batch with no link at all.

**S38. The result's main action is not the filled one.** By the rule of 0.11 the button that copies is primary.

- `quick-results-1024-light.png`: "Copy all links" is primary and "Done" a default button. Today it is the reverse.
- `quick-policy-1024-light.png`: "Change and try again" is primary. Today both buttons are default ones.

**S39. On touch a typed value is 16 px and a chosen one 13 px.** `tools-390-dark.png`, and `reveal-curl-390-light.png` behind the sheet: "cURL" beside "shares-86e717ce · Private". The rule for a coarse pointer names `input` alone (`Fields.module.css:117`). Give the select's value and the textarea the same `max(1rem, 16px)`.

**S40. A phone shows 17 characters of the command.** `reveal-curl-390-light.png`: "printf 'Authorization: Bea". "Copy command" takes half the block. Under `sm` the copy button is the icon alone at the top right, as section 11.13 has it, with "Copy command" as its tooltip and name. The block keeps its sideways scroll.

**S41. The restore line is the last block that is not a callout.** `detail-revoked-768-light.png`, `revoked-undo-1024-light.png`, `detail-revoked-1440-dark.png`. "Revoked just now. It can be restored until 19:58 UTC." is a `well` with no border and no icon, about half the width of the page (`Detail.tsx:173`). Section 15.25 calls it a neutral callout. Let `Notice` take the `neutral` tone (`States.tsx:18` excludes it): `bg-sunken`, 1 px `border-default`, `info-circle` in `text-secondary`, full width.

**S42. Facts.**

- `detail-768-dark.png`, `detail-1024-light.png`: a row with a copy button is taller, so "Scan" and "File address", "Expires" and "Limit" sit 3 px apart. Every row of the facts is 28 px high.
- `links-summary-390-dark.png`, `links-summary-1024-light.png`: the Owner's avatar is larger than in the table and on the link's page. 20 px, as S17.

**S43. A sheet's pinned buttons have no edge.** `create-390-dark.png`, `quick-files-390-dark.png`. The form is cut through a checkbox right above "Cancel". While content lies under the buttons, their bar takes a 1 px `border-subtle` line at the top.

**S44. "Date and time (UTC)" clings to the select above it.** `edit-latest-1440-dark.png`, `edit-latest-390-dark.png`. About 8 px where fields stand 16 px apart. Give it the gap of a field. The "mm/dd/yyyy" in the field is the capture browser's own format and is not a finding.

## Notes

**S45. No picture shows a row at rest under a mouse.** "Open page" is hidden until hover or focus on a fine pointer (`Sharing.module.css:71`), as section 15.25 asks. Every capture from 1024 up shows it on all rows, so the capture browser did not report a fine pointer that hovers. Add `links` at 1440 with a mouse, once at rest and once with a row hovered.

**S46. Two rows of a phone's menu carry `info-circle`.** `Links.tsx:175` and `176`: "Link summary" and "Open details". The first was my fix in S7. "Open details" takes `arrow-right3`, the Go to glyph of section 9.4.

**S47. An empty transfers dock stands open beside a dialog.** `object-replace-1024-light.png`, `object-replace-own-1024-light.png`: "0 of 0" and "No transfers in this session." It belongs to the dock's own pass, with S32.

## Icon audit

- The registry holds 58 glyphs: the 55 of review 1, less `arrow-up4` and `arrow-left4`, plus `arrow-up3`, `arrow-left3`, `export-arrow2`, `monitor` and `clipboard-text`.
- `arrow-up3`, `arrow-left3`, `export-arrow2` and `clipboard-text` match the Iconsax server's linear paths. `monitor` was found on the server by name and not compared by path.
- `tick` and `close` are still the only in-house glyphs.
- No inline SVG and no other icon package in `web/src/sharing` or `web/src/transfers`.
- No code comments in `web/src/sharing`, `web/src/transfers` or `packages/ui/src`.

## What the brief owes

The build is ahead of 0.11 in two places, and three findings here set a rule the brief lacks. These are mine to write into the next version:

1. S29: on a row whose link has ended, Expires is in `text-tertiary`.
2. S33: the paste line and the "Paste here" field on a coarse pointer.
3. S35: the two-line row on a phone.
4. S37: the title of a batch that partly failed.
5. S38: "Copy all links" as the primary button of several files.

S30 and S31 are token questions. They weigh more now that a destructive button and an error callout are amber in dark, and the same version should settle them.

## What passed

- The three error states, the offline state with nothing loaded and the retry of a refused quick share all read as the brief asks.
- All 65 states hold at 1024. Dialogs, the key form and the tables fit without wrapping or overlap.
- The created-link dialogs, the revoke dialogs and the reveal sheets match their text in sections 15.25 to 15.27.
- Dark grounds and the callout shape are consistent across the set, S41 apart.

## Summary

Review 1 asked for 27 fixes. 26 are in and hold at every width that was checked. One fix brought a regression: the route line of a link's page collapses when the page scrolls (S34). One defect is new: object names are unreadable on a phone and cut at 1440 (S35). Both are small in code.

The nine should-fix items are copy, button weight and spacing. None needs a new component.

After S34 and S35, capture `detail`, `detail-revoked` and `links` at all four widths again, and add the two mouse captures of S45. Review 3 can then be short.
