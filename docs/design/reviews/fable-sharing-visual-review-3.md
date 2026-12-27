# Sharing, visual review 3

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. Against `docs/design/DESIGN.md` 0.12. Follows [visual review 2](fable-sharing-visual-review-2.md).

## Verdict

**CHANGES REQUIRED.**

One thing stops approval. The route line of a link's page is still cut at 768 when the link has a password (S48). It is what is left of S34. Everything else from review 2 is fixed, and the sweep found no regression.

| Severity | Count | Findings |
| --- | --- | --- |
| Must-fix | 1 | S48 |
| Should-fix | 5 | S49 to S53 |
| Note | 2 | S54, S55 |

S48 is a few lines of CSS and one assertion. When `detail-password-768-light.png` and `detail-password-768-dark.png` show the whole line, the visual design of these screens is approved. That check needs those two files and no fourth sweep.

This verdict covers the visual design only, and leaves out three things by earlier ruling: the Settings tab (S28, not built), the transfers dock (S32 and S47, its own review) and the dark danger tokens (S30 and S31, a question for the brief).

## What was reviewed

524 files in `docs/design/reviews/screens/phase2-sharing/`: the 65 states of review 2 at 1440, 1024, 768 and 390, light and dark, plus `links-rest` and `links-hover` at 1440 in both themes.

| Pass | States | How |
| --- | --- | --- |
| 390 light | All 65 | Every file, at full size |
| 390 dark | All 65 | Every file, at full size |
| 1024 light | All 65 | Every file at half size. The files named in this review at full size |
| 1024 dark | All 65 | Every file at 37.5 % |
| 768 light | All 65 | Every file at about 40 %. The route line of the seven link-page states at full size |
| 768 dark | 2 | `detail-revoked`, `detail-password` |
| 1440 | 14 | `links`, `links-rest`, `links-hover`, `links-error`, `links-summary`, `detail-revoked`, `detail-password`, `detail-error`, `tools-error`, `quick-conflict`, `quick-results`, `quick-policy`, `reveal-curl`, `edit-latest` |

Code read: `web/src/sharing`, `web/src/access`, `web/src/shell`, `packages/ui/src` and `web/tests/sharing/captures`. Nothing was built or run.

**Limits of the evidence.**

- 1024 dark and 768 were swept at reduced size. A label cut by a few letters can pass unseen at that size. S48 was found in a full-size crop, not in the sweep.
- 768 dark was not swept. Two files were opened.
- 1440 was checked for the states the fixes touched, as asked, and not swept.
- No capture shows the row menu of the Links table on a phone. See S55.

## Touch emulation and layout assertions

Touch emulation at 390 is confirmed from the capture code. `web/tests/sharing/captures/capture.mjs:103-109` turns on `Emulation.setTouchEmulationEnabled` at 390 and waits until `(pointer: coarse)` matches. The other widths wait for `(hover: hover) and (pointer: fine)`.

The script asserts these before it saves a picture (`capture.mjs:37-84`):

- Every state: the window has the asked width and the page does not scroll sideways.
- `links`: no Status column at 390, every row 56 px high at 390, no object name cut at 1440 and 390.
- The link-page states, `revoked-undo` and `revoke-other`: the document is no taller than the window, and the route line is not cut from below.
- `links-rest` and `links-hover` (`capture.mjs:86-97`): no "Open page" at rest, one on the hovered row.

Two gaps, both behind findings of this review:

- The route line is measured top to bottom only (`capture.mjs:78-81`). A line cut at the side passes. See S48.
- The check for a second scroll measures the document (`capture.mjs:71`). `.shell` is `height: 100dvh; overflow: hidden` (`web/src/shell/Shell.module.css:9-12`), so the part that scrolls is `.main`, not the document. This is read from the CSS and was not run. See S51.

## S34 to S47

| Finding | Result | Shown by |
| --- | --- | --- |
| S34 Route line cut off | **Fixed at 390, 1024 and 1440. Not fixed at 768 with a password** (S48) | `detail-390-light.png`, `detail-revoked-390-dark.png`, `detail-revoked-1024-light.png`, `revoked-undo-1024-dark.png`, `detail-revoked-1440-light.png`. Cut in `detail-password-768-light.png` |
| S35 Object names cut | Fixed | `links-390-light.png`: two-line rows, names whole, status under the name, no Status column. `links-rest-1440-light.png`, `links-768-light.png`. "deploym…otes.txt" stays at 1024, as accepted |
| S36 Generic error sentence | Fixed | `links-error-390-light.png` "The links could not be loaded.", `tools-error-390-dark.png` "The upload keys could not be loaded.", `detail-error-390-light.png` "This link could not be loaded." |
| S37 "Not shared yet" over two links | Fixed | `quick-conflict-390-light.png`, `quick-conflict-1024-light.png`, `quick-conflict-1440-dark.png`: "2 of 3 shared" |
| S38 Primary button of results | Fixed | `quick-results-390-light.png`, `quick-results-1440-light.png`: "Copy all links" primary, "Done" default. `quick-policy-390-dark.png`: "Change and try again" primary |
| S39 Typed 16 px, chosen 13 px | Fixed | `tools-390-light.png`. The placeholder was missed: S49 |
| S40 cURL block on a phone | Fixed | `reveal-curl-390-light.png`: block full width, icon-only copy. 1024 and 1440 keep "Copy command" |
| S41 Restore line is a well | Fixed | `detail-revoked-1024-light.png`, `detail-revoked-390-dark.png`, `detail-undo-expired-390-light.png`: neutral callout, border, `info-circle`, full width |
| S42 Facts rows drift, summary avatar | Fixed | `detail-revoked-1024-light.png`, `detail-revoked-768-dark.png`, `links-summary-390-light.png`, `links-summary-1440-light.png` |
| S43 Sheet footer edge | Fixed | `create-390-light.png` |
| S44 Edit-latest label gap | Fixed | `edit-latest-390-light.png`, `edit-latest-1440-light.png` |
| S45 No mouse-at-rest capture | Fixed | `links-rest-1440-light.png`: no "Open page". `links-hover-1440-light.png`, `links-hover-1440-dark.png`: one, on the hovered row |
| S46 Two `info-circle` menu rows | Applied, from code only | `web/src/sharing/links/Links.tsx:183-184`: "Link summary" keeps `info-circle`, "Open details" has `arrow-right3`. No picture: S55 |
| S47 Empty transfers dock | Deferred by the lead | Still visible in `object-replace-1024-light.png` |

Nothing regressed.

## Must-fix

### S48. The route line is cut at 768 when the link has a password

`detail-password-768-light.png`, `detail-password-768-dark.png`.

The third step reads "Anyone with the link and the passw", cut by the edge of the page, with no ellipsis. The same line is whole at 1024 (`detail-password-1024-light.png`), at 1440 (`detail-password-1440-light.png`) and stacked at 390 (`detail-password-390-light.png`). The other six link-page states are whole at 768, because their third step is shorter.

The third step is the only place on the page that says in words who can reach the object. It is the step that must never be cut.

Cause, `web/src/sharing/Sharing.module.css:107-120`. Each step is `flex: none; white-space: nowrap`, and the line is `overflow-x: auto`. A line wider than the page therefore scrolls sideways, and the capture hides the scrollbar. The stacked form starts below 768 (`Sharing.module.css:195`, `max-width: 47.9375rem`), so 768 itself gets the row.

The width is not the real fault. No step can give way, so the line breaks whenever its text is long. A bucket name may be 63 characters (`packages/contracts/openapi.yaml:2026`). The captures use one of 15. With a long name the same cut follows at 1024 and 1440. That is read from the CSS. No capture shows it.

Fix:

1. Take `overflow-x: auto` off `.route`. The line never scrolls sideways.
2. Steps one and two may shrink: `flex: 0 1 auto; min-width: 0`, and their name line ends in an ellipsis. Both values stand in full in the facts below, as Bucket and File address.
3. The third step keeps `flex: none` and is never shortened.
4. In the stacked form no step is wider than the line: `max-width: 100%`, same ellipsis.
5. In `capture.mjs:78-81`, also assert `line.scrollWidth <= line.clientWidth + 1`.
6. Add one state with a 63-character bucket name and a password, at all four widths.

## Should-fix

### S49. On a phone the placeholder is 13 px beside 16 px values

`links-390-light.png` ("Search key or address…" beside "Status"), `create-390-light.png` ("Start typing an object key…" under the bucket), `edit-preview-390-light.png`.

S39 raised typed and chosen values to 16 px on a coarse pointer (`packages/ui/src/controls/Fields.module.css:117-122`). The placeholder keeps `var(--pc-text-small)` (`Fields.module.css:40-43`), so an empty field is set smaller than a filled one beside it.

Fix: in the same `@media (pointer: coarse)` block, give `input::placeholder` and `textarea::placeholder` `font-size: inherit`.

### S50. The files table of quick share cuts a name beside empty space

`quick-files-390-light.png`, `quick-files-390-dark.png`.

"deploym… otes.txt" is cut in the middle while about 80 px stand empty between Size and the remove button. The Name column is fixed at 36 % (`web/src/sharing/quick/Quick.module.css:54-55`) in a `table-layout: fixed` table.

Fix: below 640 px the table has no Kind column. The extension in the name already says the kind. Size is 72 px, the remove button keeps `--pc-control-lg`, and Name takes the rest. At 640 px and wider nothing changes.

### S51. The key form scrolls inside itself on a phone

`key-create-390-light.png`, `key-create-390-dark.png`.

Two scrollbars stand side by side at the right edge, and the heading "Create API key" is cut at the top. Two parts scroll: `.main` (`web/src/shell/Shell.module.css:14-21`, `overflow: auto`) and the `.scroll` area inside it (`packages/ui/src/base.css:165-170`). The form is `<div className="scroll">` at `web/src/access/Access.tsx:349`. What makes `.main` taller than the window was not found.

Fix: one part scrolls, the `.scroll` area. Find what overflows `.main` at 390 and remove it. Then assert, for every state at every width, that `.main` does not scroll when it holds a `.scroll` child: `main.scrollHeight <= main.clientHeight + 1`.

### S52. The share-link permissions pair unrelated boxes on a phone

`key-create-390-light.png`.

In two columns the seven boxes read Create and Read own, Read all and Update own, Update all and Revoke own, then Revoke all alone. Each row pairs two different verbs, so "own" and "all" of one verb never sit together. The order is `shares.create`, then own and all per verb (`Access.tsx:290-297`), and the grid drops to two columns below 448 px (`web/src/access/Access.module.css:25-32`).

Fix: in that media query, `.scopes label:first-child { grid-column: 1 / -1; }`. Create stands alone, and each row below is one verb: own, all.

### S53. In the stacked route line the last step starts further left

`detail-390-light.png`, `detail-revoked-390-dark.png`, `detail-password-390-light.png`.

The first two steps have a 24 px tile, the last has none. Stacked, "Anyone with the link" and "Nobody" therefore start 32 px left of the two names above.

Fix: in the stacked form (`Sharing.module.css:195-204`) the last step is indented by a tile and its gap, so the three names share one left edge.

## Notes

### S54. Five states show a scrollbar the others do not

`create-policy-changed`, `key-create`, `tools-revoke`, `tools-rotate` and `tools-rotated` at 390 in both themes, and the three `tools-` states at 1024. Example: `tools-rotate-390-light.png`.

A classic scrollbar about 15 px wide narrows the content. Every other state has none, and `web/tests/sharing/captures/run.mjs:21` passes `--hide-scrollbars`. No scrollbar is styled in `packages/ui/src`, `packages/tokens` or `web/src`. Why these five differ was not found. It is likely an artefact of the capture and not of the product, but that is a guess. Worth a look, because the content of those pictures is 15 px narrower than a person would see.

### S55. No picture of the phone row menu

S46 is confirmed from code only. Add `links-menu-390-light.png` and `links-menu-390-dark.png` with the row menu open, so the two icons are seen.

## Still open by earlier ruling

- S28: the Settings tab is not built.
- S30, S31: in dark, danger reads as orange, also on solid buttons, and a disabled primary button reads as a quiet one. Both are token questions and mine to settle in the brief.
- S32, S47: the transfers dock covers the list and stays open when empty. Its own review.

Seen and not raised: the "Revoked" toast covers one fact row in `revoked-undo-768-light.png` until it leaves. `links-offline-1024-light.png` shows "Open page" on one row, which agrees with a focused row.

## Icon audit

The registry holds 58 glyphs, unchanged since review 2. `tick` and `close` are the only two drawn in-house. No code comment in `web/src/sharing`, `web/src/transfers`, `packages/ui/src` or `web/tests/sharing/captures`.

## What the brief owes

One line, in section 11.15, for S48: a route line that does not fit never scrolls sideways. The names of the earlier steps end in an ellipsis and the last step stays whole.

Not added here. This task writes one file.

## What passed

- The Links table on a phone: two-line rows of 56 px, the whole name, the status under it.
- The route line stacked on a phone, with its three steps whole.
- Error states that say what failed, with the request id and "Try again".
- The titles and primary buttons of a finished batch, in all three outcomes.
- 16 px values on a coarse pointer, the cURL block at full width, the restore line as a callout.
- "Open page" on hover only, shown at rest and on hover.

## Summary

Of the thirteen findings sent back, S35 to S45 are fixed and S46 is applied. S47 is deferred. S34 is fixed at three widths and open at one: at 768 a link with a password cuts the last step of the route line. That is the one must-fix, S48, and its fix also covers long bucket names, which no capture tests today. Five should-fix items and two notes do not block. The sweep of all 65 states at 390 and 1024 in both themes found no regression.
