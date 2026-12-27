# Sharing, visual review 1

Reviewer: Claude Fable 5.2, creative direction. Date: 2026-12-27.
Subject: the Phase 2 sharing screens as built, against `docs/design/DESIGN.md` 0.10, sections 15.25 (Sharing), 15.26 (Quick share) and 15.27 (Upload tools), with the 0.9 rules on sharing settings and permissions where they reach these screens.

## Verdict

**CHANGES REQUIRED.**

The visual system holds: grounds, type, tiles, status words, dialogs and the dark theme are right, and most of the brief's states and sentences are on screen. Eight things block approval. Three show the wrong message or hide the one fact a control exists for, three are layout faults visible at a glance, one is a set of glyphs that say something else, and one required state was never captured.

| Severity | Count | Findings |
| --- | --- | --- |
| Must-fix | 8 | S1 to S8 |
| Should-fix | 19 | S9 to S27 |
| Note | 6 | S28 to S33 |

A must-fix blocks approval. A should-fix is owed before the area is called complete and does not need a second full capture run. A note asks for no change in this round.

## What was reviewed

Screens: `docs/design/reviews/screens/phase2-sharing/`, 464 files, 58 states at 1440, 1024, 768 and 390 px, light and dark. File names below are relative to that folder.

| Pass | Coverage |
| --- | --- |
| 1440 light | All 58 states, full frame |
| 390 light | All 58 states |
| 390 dark | All 58 states |
| 768 dark | All 58 states |
| 1024 light | Six states where the layout changes: links, detail, snippet, key-create, tools, quick-dock |
| 1440 dark | Crops and colour samples of five states: links, links-moderation, links-offline, create, detail-revoked. Not full frames |

Code read for what a screenshot cannot show: `web/src/sharing`, `web/src/access/Keys.tsx`, `web/src/transfers`, `packages/ui/src/icons`, `packages/ui/src/controls`, and the capture flow in `web/tests/sharing/flows.mjs`.

Two limits of the evidence:

- The 390 px captures were taken with a fine pointer. Rows are 36 px high in them, so the 44 px targets of section 5.5 and the "Paste here" field of a coarse pointer are in the code (`Quick.tsx:42`) and in no picture.
- No capture shows a server error. See S8.

## Must-fix

### S1. A refused link shows the server's sentence twice and not the field's

`create-policy-changed-1440-light.png`, and the same state at 1024, 768 and 390 in both themes.

The caution callout at the top is right: "Not created. The sharing settings of Web assets changed." Below the form a second callout in the danger tone repeats the refusal in the server's voice, twice, with a request id: "The sharing settings do not allow this: visibility must protect the link with a password." and "visibility must protect the link with a password". The Password field shows "Required by Web assets." and no error. At 390 the danger callout is below the fold, so the person sees a callout and a form that looks unchanged.

Fix, as the table in section 15.25 has it:

1. Keep the one caution callout. Remove the danger callout for `share_policy_violation`.
2. Under Password, in `danger-text` with the `danger` icon: "A password is required now." Focus moves to the Password field, and a sheet scrolls it into view.
3. The server's `detail` is shown only for a field the interface does not know, once, above the buttons, with no request id.
4. `rules.ts:64` maps `visibility` to the password sentence only when the settings in memory already require a password. Read the settings again first, then map.

### S2. A refused quick share stacks two callouts and says "15 B of 15 B" beside "Nothing was stored"

`quick-policy-1440-light.png`, and the same state at the other widths and in dark.

A caution callout says "A password is required now.", the row says "Failed", and inside the row a danger callout says "Nothing was stored. The sharing settings do not allow this: visibility must protect the link with a password." The progress line still reads "15 B of 15 B". The footer offers "Review settings" and "Continue in the background" while nothing is running.

Fix:

1. One callout, the caution one, with the sentence of S1: "Not created. The sharing settings of Web assets changed."
2. The row keeps "Failed" and gets one line in `danger-text`, no box: "Nothing was stored. A password is required now."
3. Remove the progress figure from a row that stored nothing.
4. "Review settings" becomes "Change and try again". It reopens the form with the Password field in error, as S1.
5. With no upload running, the second button is "Close", not "Continue in the background".

### S3. Filter labels shrink to "St…", "Pa…" and "O…" on a phone

`links-filter-empty-390-light.png`, `links-filter-empty-390-dark.png`. At 768 the refresh button wraps alone onto a second line: `links-filter-empty-768-dark.png`.

When "Clear filters" joins the toolbar, the three menus are squeezed until their labels are one or two letters. A label that cannot be read is a control that cannot be chosen.

Fix:

1. Under `sm`, the search field takes the first row. The three menus take a second row that scrolls sideways with a fade at the edge and never truncates a label.
2. "Clear filters" appears once, in the sentence of the empty state. Remove it from the toolbar at every width.
3. The refresh button stays at the end of the search row at every width.

### S4. Results and the dock show the host and hide the link

`quick-results-390-light.png`, `quick-conflict-390-light.png`, `quick-dock-390-light.png`, `quick-dock-1024-light.png`, and `quick-results-1440-light.png`, where the address is cut although the row has free width.

The address is truncated at its end, so a phone shows "http://127.0.0.1:180…". Every row shows the same host and none shows which link it is.

Fix:

1. Results and dock rows show the path of `url` in `code-small` ("/s/Xk3pQ9aT2mLd"), as the Links table does. "Copy link" still copies `url` whole.
2. The name column is `minmax(0, 1fr)` and truncates in the middle. The address column is `max-content`. At 1440 nothing is cut.

### S5. "· you" is cut to "· y…" in the Owner column

`links-1024-light.png`, `links-1024-dark.png`.

"you" is how a person with `shares.read.all` tells their own rows from the rest. At 1024 the cell reads "Mira Okafor · y…".

Fix: the name is one span that shrinks and truncates at the end. "· you" is a second span that never shrinks. The same for the key's line under it: the `key` icon stays, the key's name truncates.

### S6. The two columns of the snippet form do not line up

`snippet-1440-light.png`, `snippet-1024-light.png`, `snippet-768-dark.png`.

Each row of the grid is centred against its neighbour. "Expires" sits 18 px above "Password (optional)", and the "Goes to" line floats at the middle of the Name field.

Fix:

1. The grid aligns its cells to the start. Every cell is label, control line, help, in that order, so labels share a line and help text hangs below.
2. "Goes to" becomes a cell like the others: the label in `caption` on the label line, the value and "Change" on the 36 px control line.

### S7. Five glyphs say something else

Every glyph in the registry is from Iconsax (see the icon audit below). Five are the wrong one for their place.

| Where | Screens | Built | Problem | Fix |
| --- | --- | --- | --- | --- |
| "Open page", in the title block and the row | `detail-1440-light.png`, `links-1440-light.png` | `export-arrow` | It is the Upload glyph of section 9.4, the same one as on "Upload files" | Add `export-arrow2`, the box with an arrow leaving it, and use it for every link that opens a new tab |
| "All links" | `detail-1440-light.png`, `detail-revoked-1440-dark.png` | `arrow-left4` | In the set this is an arrow inside a square, not a chevron | Add `arrow-left3` and use it. See S15 on the button itself |
| Sorted column, expanded row | `Table.tsx:179`, `Buckets.tsx:124` | `arrow-up4` | In the set this is an arrow inside a circle. Its pair `arrow-down4` is a plain chevron | Add `arrow-up3` and use it |
| ShareX and Flameshot segments, the tile of the keys table | `tools-1440-light.png`, `tools-keys-1440-light.png` | No icon on the segments, `key` on the tile | Section 15.27 gives both the `monitor` icon | Add `monitor`. The tile of an upload key takes it. The segments stay words alone: three segments with two icons would look uneven. Section 15.27 is amended to match |
| "Link summary" in the row menu on a phone | `Links.tsx:170` | `arrow-down4` | A disclosure chevron beside a command | `info-circle` |

Section 9.4 is wrong where it calls the chevrons "`arrow-down4` and its `up`, `left`, `right` siblings". The numbers do not match across directions in the set: the four chevrons are `arrow-down4`, `arrow-up3`, `arrow-left3` and `arrow-right4`. That line of the brief is mine to correct.

### S8. The error state was not captured

`links-error-1440-light.png` and its seven siblings.

The capture is the offline callout with a network failure under it. No screen shows a refusal from the server with its request id in `code` and a copy button, which section 13 requires of every feature. The callout also reads "Showing data from 19:06" above a page that shows no data, and the page then repeats the cause in a second block.

Fix:

1. Rename this capture `links-offline-empty`. With nothing loaded, the callout reads "Connection lost. Reconnecting…" and the body keeps its skeleton. No second block.
2. Capture `links-error`, `detail-error` and `tools-error` from a `500` with a request id: the error state of section 13, with "Try again".

## Should-fix

### Links

**S9. The address column shows four characters.** `links-1024-light.png`, `links-768-dark.png`. "/s/5w…" identifies nothing. From `lg` the column fits the whole path, and Object gives up the width. Below `lg` the cell is the copy button alone under the header "Link", as on a phone today. Section 15.25 is amended: Address as text from `lg`.

**S10. The status label sits 1 px above its row.** `links-1440-light.png`, `tools-keys-1440-light.png`. "Active" and the `lock` with "Set" ride higher than "in 30 d" and "None" beside them. Give the label the same line box as the other cells so the baselines meet.

**S11. A date wraps and makes one row taller.** `links-1024-light.png`, `links-768-dark.png`. "27 Dec 2026" breaks after "Dec". The Expires cell does not wrap, and the column is as wide as "27 Dec 2026".

**S12. The skeleton is not the table.** `links-loading-1440-light.png`. Inset rounded blocks stand where section 13 asks for the final layout. Draw the tab row, the toolbar, the header row and eight rows at row height, with blocks at the size of the cells.

**S13. Two shapes of callout.** `links-off-1440-light.png`, `tools-off-768-dark.png`. "Share links are turned off…" is a band from edge to edge with no border, larger type and a linear icon. `Sharing.tsx:34` builds it from a `div`. Use the `Notice` component in the `info` tone inside the same inset as the closed notice, as section 11.9 describes.

**S14. The empty filter result outweighs its control.** `links-filter-empty-1440-light.png`. The sentence is larger than "Clear filters" beside it. Sentence in `body`, the control as a link in the same line.

### A link's page

**S15. "All links" at the foot repeats the breadcrumb.** `detail-1440-light.png`. Remove the button. "Sharing" in the breadcrumb is the way back.

**S16. The facts lose their values under `xl`.** `detail-1024-light.png`, `detail-768-dark.png`. Label at the left edge and value at the right edge of a 920 px column leave 800 px between them. Under `xl` the facts use the 120 px label column of "Link preview", value beside label, in two columns from `md`.

**S17. Figures and facts against the brief.** `detail-1440-light.png`, `detail-limit-1440-light.png`, `detail-revoked-1440-light.png`.

- "Last downloaded 27 Dec 2026, 18:46 UTC" becomes a second figure: label "Last download" in `caption`, value relative in `title-2`, the absolute time in the tooltip.
- "File address" is one line, truncated in the middle, with its copy button. Today it is stacked and breaks inside the token.
- The 4 px bar of a limit is 240 px wide, not the width of the column.
- "Owner" and "Revoked by" both take a 20 px avatar. Today one has 32 px and the other none.
- "Revoked Just now." reads "Revoked just now."
- At 768 the route line breaks inside "shares-18507521". A step of the route does not wrap. The line scrolls sideways when it does not fit.

### Create, edit and revoke

**S18. "Parcel allows at most 30 days."** `create-1440-light.png`, `snippet-1024-light.png`, `tools-1024-light.png`. The level that `sources` names is the instance, and "Parcel" is the product. Write "This instance allows at most 30 days."

**S19. The created link's primary action.** `created-1440-light.png`. Focus lands on "Copy link" and `Enter` copies, yet "Done" has the fill. "Copy link" is the primary button and "Done" a default one. The sketch in section 15.25 is amended to say so.

**S20. Revoking someone else's link leaves out three facts.** `revoke-other-1440-light.png`, `Revoke.tsx:178`. Use the text of section 15.25 whole:

```text
This is Jon Abel's link. It stops working at once for everyone who has it.
2 of 5 downloads were used. A download that is already running is not cut off.
The audit log records that you revoked it. You can restore it for 10 minutes.
```

The first and third sentences stay in the `info` callout. The second is the body.

**S21. Revoking several.** `bulk-revoke-1440-light.png`, `Revoke.tsx:197`.

- "1 downloads in total" reads "1 download in total".
- "Downloads already running will finish." takes the brief's words: "A download that is already running is not cut off."
- The sentence for other people's links is built as "A, B, and C and 1 others". Name up to three people and close with "1 other person" or "N other people", joined by `Intl.ListFormat("en-GB")` so there is one "and" and no comma before it.
- No capture has links of several owners. Add `bulk-revoke-others`.

**S22. Missing captures of built variants.** Add `create-no-password` ("Create without a password", `Fields.tsx:158`) and the edit dialog with the line "The latest is …: 30 days after this link was created." (`Fields.tsx:77`).

### Quick share

**S23. Two fields the brief does not have.** `quick-paste-1440-light.png`, `snippet-1440-light.png`. "Folder (optional)" and "Date folder (UTC)" are always open, which takes the snippet dialog to eight controls against the six of section 11.4. The folder belongs to "Goes to": "shares / screenshots / YYYY-MM · Private", and "Change" opens bucket and folder together. The placeholder "screenshots/desk" goes, since it reads as a value.

**S24. The pasted picture.** `quick-paste-1440-light.png`. The thumbnail is centred in its 96 px square. The line under the name says the kind in words, "PNG image · 1.2 MiB", not the MIME type. The table of several files takes the header of the page tables.

**S25. A name that is taken.** `quick-conflict-1440-light.png`, `quick-conflict-390-light.png`. The reason comes before the action, as one line in `danger-text` with no box. Names in the list are all in `code-small`. With nothing running, the title is "Not shared yet" and the second button is "Close".

### Upload tools and keys

**S26. The reveal sheets.** `reveal-sharex-768-dark.png`, `reveal-flameshot-768-dark.png`, `reveal-curl-768-dark.png`, `tools-rotated-768-dark.png`.

- One word for the secret in this area: "key". Today the sheets say "token", "key" and "secret" for the same thing. Titles: "Save this now. It cannot be shown again." on all four. Checkbox: "I have stored the key." or "I have stored the file."
- The masked row on the Flameshot sheet gets a label: "Key, for your own script".
- The cURL command does not wrap at a hyphen ("curl -" / "fsS"). The block scrolls sideways, as section 11.13 has it. "Copy command" sits at the right of the block.

**S27. The forms.** `tools-1024-light.png`, `tools-off-768-dark.png`, `tools-expiry-768-dark.png`, `key-create-1024-light.png`, `snippet-390-dark.png`.

- A typed value is in `body` and a chosen one in `small` (`Fields.module.css:29` and `:18`), so "ShareX" is larger than "shares-ed44457e · Private" beside it. One size for both: `small`.
- "Tool" is the only field with its label at the left and its control at the far right. Label above, control below, at the left.
- The locked lines of `tools-off` read as footnotes: "Folder · Top of bucket · none". Each is a row with the label of its field, the value, and "Set by Web assets." with the `lock` icon.
- `tools-expiry` says twice that nothing is deleted. Keep "Counts for links this key creates from now on. Links that exist keep their expiry. No object is deleted." and drop "Expiry does not delete the object." from this dialog.
- The "Share links" row of `key-create` puts seven checkboxes at 8 px gaps beside rows on an 88 px grid. Use the same columns, on two lines: Create, Read own, Read all, then Update own, Update all, Revoke own, Revoke all. The row label aligns with the first line.
- On a phone the buttons of a sheet are pinned above the safe area (section 11.4). In `snippet-390` they scroll away with the form.
- The tab row on a phone spreads "Links" and "Upload tools" to the two edges (`Admin.module.css:75`). Tabs start at the left with their usual gap.

## Notes

**S28. The Settings tab is not built.** Section 15.25 gives the area three tabs, and the API for sharing settings is implemented. The 58 states hold no Settings tab, so "Set by Web assets." and "Required by Web assets." are plain text with nowhere to lead. That is correct until the tab exists. `docs/readiness.md` should say that the sharing interface is without its Settings tab, and that tab is the next capture set.

**S29. A revoked row still says "in 30 d".** `links-1440-light.png`. The brief asks for exactly this, and it reads as a contradiction beside "Revoked". Amendment proposed for a later version, not part of 0.11: on a row whose link has ended, Expires is in `text-tertiary`.

**S30. Danger in dark is orange.** `links-moderation-1440-dark.png`, `tools-revoke-768-dark.png`. `--pc-danger-text` is `#FFB264` and `--pc-caution-text` is `#C1BA77`. The icons differ, as section 6.4 requires, so nothing is wrong on these screens. The two hues are close, and that is a question for the token set, not for this build.

**S31. A disabled primary button in dark reads as a quiet one.** `links-offline-1440-dark.png`. "Create link" uses `bg-disabled` and `text-disabled` as section 11 asks. The same token question as S30.

**S32. The transfers dock covers the list.** `quick-dock-390-light.png`, `quick-dock-1024-light.png`. At 1024 it hides the row menus of eight rows, and on a phone most of the list. The dock is an older component and is not judged here beyond S4. It needs its own pass.

**S33. Paste on a touch device.** `quick-clipboard-390-light.png`. The brief's line names a key chord, and a phone has none. Amendment proposed for a later version, not part of 0.11: on a coarse pointer the line reads "Paste a picture, a file or text into the field." Capture the phone states again with a coarse pointer, which also shows the 44 px rows.

## Icon audit

The registry, `packages/ui/src/icons/glyphs.tsx`, holds 55 glyphs. `index.tsx` draws two more by hand, `tick` and `close`, the two that section 9.5 allows. Feature code under `web/src/sharing`, `transfers`, `access`, `shell` and `storage/browser` passes icons by registry name only: no inline SVG and no other icon package.

| Check | Result |
| --- | --- |
| Each of the 55 names looked up on the Iconsax server | 55 found |
| Path data of the linear style compared with the registry | 15 compared, 15 equal: `3-dots-more`, `arrow-down4`, `arrow-left4`, `arrow-right3`, `arrow-right4`, `arrow-up4`, `command`, `export-arrow`, `import-arrow`, `refresh-arrow`, `refresh-circle`, `shield-security`, `sidebar-left`, `slash`, `sort` |
| The other 40 | Confirmed by name only. Their paths were not compared |
| Glyphs drawn in house | `tick` and `close`, nothing else |
| Named in section 9.4 for this area and absent from the registry | `monitor`, `clipboard-text` |
| Wrong glyph for the meaning | Five, in S7 |

No name on these screens comes from outside the set. For 40 glyphs that rests on the name, so a path comparison of the whole registry is still worth one scripted run. What remains for design is S7.

## Rulings on the four known items

**(a) The reach filter narrows loaded pages.** Accepted until the server takes `reach`. `Links.tsx:87` keeps asking for pages until one holds a match or the list ends, so the empty state is never false. Two conditions: the skeleton stays up for the whole walk, and the walk gets an upper bound that Opus sets, since one choice can cost as many requests as the project has pages. The loop goes when the query exists.

**(b) 269.9 of 270 KB.** Design asks for no raise. S7 adds four or five glyphs to the shared registry, and the other fixes mostly remove markup. If the registry pushes a route over, the budget is Opus's decision, with the number in `docs/readiness.md`.

**(c) Flameshot steps left out.** Accepted. Section 15.27 says that a step nobody tried is not shown. The same holds for ShareX, whose sheet also has no steps. Upload tools is not marked tested, and the checklist line "The steps for ShareX and Flameshot were tried against the tool's current release" stays open, until both were tried and their steps are on the sheets.

**(d) Revoked rows have no checkbox.** Accepted. Revoke is the only action of a selection, and a revoked link cannot take it. Expired and used-up rows keep theirs, rightly, since revoking them still matters if someone extends them. "Select all" must count and announce the rows it selected.

## What passed

- **Own and all.** `links-own` is "Your links" with no Owner column, no owner filter and no Activity in the sidebar. `links` is "All links of Web assets" with the Owner column, a round avatar, "· you" and the key's line with the `key` icon.
- **Acting on someone else's link.** Edit and the preview dialog open with the `info` callout first. Revoke asks, with the `danger-solid` button. One's own revoke acts at once and offers Undo for ten minutes.
- **Statuses.** All ten labels appear with icon and word, read from `reach`.
- **States.** Empty first use, empty filter result, offline with "Create link" disabled, closed by the instance, turned off by the project, permission denied with `shares.read.own` named, object deleted, limit reached, policy changed, undo expired.
- **Dialogs and sheets.** Dialogs are centred from 768 and are bottom sheets at 390. The reveal sheets cannot be closed and enable "Done" only after the tick. The cURL command carries `$PARCEL_UPLOAD_KEY` and never the key.
- **Phone.** The table keeps Object, the copy button and Status, so the address is always copyable, and the summary sheet holds the rest.
- **Dark.** Ground `#302333`, sidebar and table header `#241B28`, dialogs `#3C2F40`, as section 6.6 sets them. Nothing is near black.
- **Focus.** The 2 px ring with its offset is visible on the search field, the password field and the snippet text in both themes.
- **Code.** No comments in `web/src/sharing`, `web/src/transfers` or `web/src/access`.

## Summary

Astra built the brief's structure and nearly all of its sentences, inside the system the owner prefers, and the dark theme is correct to the token. Approval waits on eight fixes: the two policy refusals that speak in the server's voice (S1, S2), the phone toolbar that truncates its own labels (S3), addresses that show the host and not the link (S4), "· you" cut off in the one column this release adds (S5), the misaligned snippet form (S6), five glyphs with the wrong meaning (S7), and the missing error captures (S8). The 19 should-fix items are spacing, copy and alignment against the brief, and none needs a new design decision. Four lines of the brief change with this review, and they are mine: the chevron names in 9.4, the `monitor` icon on the segments in 15.27, the Address column's breakpoint and the primary button of the created link in 15.25. They are made in version 0.11 of the brief.

Next: fix S1 to S8, capture the affected states again at the four widths in both themes, with the 390 px set on a coarse pointer, and send them for review 2.
