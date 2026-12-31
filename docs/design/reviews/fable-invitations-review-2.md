# Organization invitations, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 31 Dec 2026. For GitHub issue #65, Part A: invitations to an organization, and the accept page. Against `docs/design/DESIGN.md` 0.40, section 15.42, with sections 17.1 and 17.3, and against [review 1](fable-invitations-review-1.md).

Reviewed: branch `feat/invitations-web` at `be0b970`, with the three commits since review 1: `8a6ac9a`, `e0d328e` and `be0b970`. The captures are in the worktree `t3-08e173ad-2ac0164a2c6ac3e5`, in `docs/design/reviews/screens/phase2-invitations-recheck/`, which git ignores. Its `report.md` maps each finding to its stills.

## Summary

**Approved after fixes.** Every condition of review 1 is met, C1 to C7. Two small things remain. R1 is a regression of the fix for C4: at 768 the wider "Expires" column took its room from "Email", and an address of 17 characters now stands in two lines. R2 follows from DESIGN 0.41, which names two headings that Astra rightly left alone until the brief had them. Neither is a redesign, and neither needs a third review of the whole set.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 2 | R1, R2 |
| Nits, not conditions | 3 | N10 to N12 |
| Shared or older, not conditions | 8 | P1 to P5 as they were, P6 corrected, P7 and P8 new |

| What the lead asked | Answer |
| --- | --- |
| Every condition, from the stills | C1 to C7 are met. The table under "The conditions of review 1" has the measure for each |
| Regressions in other tables with a row menu | None found. Roles and Organizations are shown at four widths in both themes, and their menus hang under their buttons with the gutter of the page. The object browser has no still: by the source its menu still anchors to its button today. N12 |
| Regressions in other disabled list items | None found. The Organizations menu, offline, has three disabled items, and each reason reads in the secondary colour under a label in the disabled tint, light and dark. The kit has two places that draw such a line, the menu and the select, and both are shown |
| Astra's reasons for the four nits that were kept | All four hold. N2 is closed as built. N6 and N7 waited for the brief, which now has them: R2. N9 is the kit's |
| D1 to D5 | D1, D3, D4 and D5 are in DESIGN 0.41. D2 is withdrawn: review 1 was wrong about the separator. See "DESIGN corrections" |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

1,060 stills in four folders: 500 of invitations after the fixes, 264 of the recovery case `manage` after them, 264 of the same case before them, and 32 of the held first loads before them.

| Pass | Files | How |
| --- | --- | --- |
| Every invitation still | 500, and the 32 from before | As thumbnails, on the 13 contact sheets. Enough to see a blank, half-drawn or wrong page. Not enough to read text |
| The stills of each condition | About 35 | Full size, one by one or as crops side by side |
| Positions | The callout and the band of the table, the border of the row menu, the list of the role select, the left edges of the columns at 768, 1024 and 1440, the menu button in three tables | Read from the pixels, good to one pixel |
| Contrast | The reason and the label of a disabled item, light and dark | Sampled from the stills and computed |
| The recovery sheet | Ten states of the case `manage`, before the fixes against after them: 78 pairs of stills | Pixel difference, at 1024, 768, 390 and 320 in both themes. Three stills at full size, and two of the five contact sheets of the later run |
| The recovery sheet against issue #61 | The stills of #61 that review 1 had copied, against the run of this commit | Side by side, at 1440 and 390 |
| Sizes and pairs | All 1,060 | By script: every still has its twin in the other theme, and the desktop stills of the new runs are 1440 × 900 |
| Source | The diff `402d96b..be0b970` of `packages/ui` and `web/src`, with `Table.tsx`, `Layers.tsx`, `Choices.tsx`, `base.css`, `Members.tsx`, `Pending.tsx`, `Permissions.tsx`, `Browser.tsx` and `Stage.module.css` | Read |
| The table library | `useTableCell` and `VirtualizerItem` of react-aria 3.54.0, and `Virtualizer` of react-aria-components 1.23.0 | Read in the sandbox, for N12 |

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. No still was missing or doubtful, so the harness was not run.
- The sandbox `parcel-web` was resumed three times to read the library under `node_modules`. I started no server, browser or container in it. It is paused again.
- About 470 of the 500 invitation stills were seen as thumbnails alone.
- The 104 tests, the build and the audits of axe are read from `web-checks.log`, `run.log` and `report.md`. I did not run them.
- Hover, tooltips, the order of focus and the announcements of a screen reader cannot be seen in a still.
- The crops of this pass were made with ImageMagick and Pillow on the workstation, outside the repository. They are not kept.

## The conditions of review 1

| Condition | Result | Measured in the stills |
| --- | --- | --- |
| C1. The callout touches the table | Met | `revoke-missing-*`: the callout has 16 px above it and 16 px under it at 1440, 768 and 390, in both themes. At 1440 the line of the tabs is at y 96, the callout from 113 to 158, the band of the table from 175 |
| C2. The row menu against the edge of the window | Met | `replace-disabled-*` and `replace-disabled-button-*`: the right border of the menu is at x 1415 of 1440, 743 of 768 and 373 of 390, which is the gutter of the page. Opened with Shift+F10 and opened by its button, the still is the same to the pixel at 768 and 390. At 1440 and 1024 the two differ in the seconds of "Sent" and in the focus ring |
| C3. The role list half as wide as its select | Met | `invite-disabled-role-*`: field and list are both 510 px at 1440, from x 465 to 975. On the phone the list is as wide as the field and opens above it. `organizations-state-*`: a narrow select still opens whole, about 127 px for its longest entry |
| C4. "Expires soon" over its time at 768 | Met, at a cost | `pending-768-*` and `sort-*-768-*`: one line, "Expires soon · 09:20 UTC", and every row is 36 px. On the phone the label stands above its time, as the brief has it. The cost is R1 |
| C5. The reason under a disabled item | Met | `replace-disabled-*`, `invite-disabled-role-*`, `organizations-menu-*`: the reason is `#68596A` on white, 6.51 to 1, and `#D7C9D3` on `#3C2F40`, 7.88 to 1. The label keeps the disabled tint, 2.19 and 3.11 to 1, so the item still reads as unavailable |
| C6. Three parts load without a boundary | Met | `before/loading-*` against `invitations/loading-*`: before the fix the page gave way to its own skeleton three times. Now `loading-Pending` keeps the header, the tabs with "Invitations 4" and the button over the skeleton of the table, and `loading-Revoke` and `loading-MemberAccess` keep the table. N10 for the fourth part |
| C7 (a). The recovery sheet at this commit | Met | `manage/run.log` and `recovery/run.log`: the case ran before the fixes and after them, 25 states each. Between the two runs the sheet differs in the letters of the link and in times of day, and in nothing else, at 1024, 768, 390 and 320. See "The recovery sheet" |
| C7 (b). No answer while online | Met | `create-unanswered-*`: "The request got no answer." with "Try again" enabled and no offline banner. `accept-no-answer-*`: "Cannot reach the server" with "Try again" enabled. That heading is the brief's. Review 1 asked for the sentence of the dialog on this page too, and that was my error |
| C7 (c). The first load of each lazy part | Met | Four parts, each held on its first request, eight stills each, with the same four from before the fixes |
| C7 (d). The page behind "Activity has each one." | Met | `activity-*`: the list with "Invited member" and "Revoked invitation", filtered to "Invitation". `pending-no-audit-*`: the sentence is absent for a reader without `audit:read`. The page has no row in the sidebar: D4 |
| C7 (e). The table under strain | Met | `pending-320-*`, `pending-zoom-200-*`, `pending-1440-compact-*`, `pending-scrolled-*` with 35 rows, and the five `-long` states with an address of 53 characters. Nothing is cut and nothing scrolls sideways. The question mark of both confirmations stays with the address |
| C7 (f). States with no still | Met | `link-session-ended-*` and `link-signed-in-*`, `create-role-exceeded-*`, `replace-already-member-*` with "Close" alone, `revoke-pending-*` with a button that keeps its width, and `invite-custom-role-*` with the separator and the description |
| C7 (g). Another table with a row menu | Met | `roles-menu-*` and `organizations-menu-*`, eight stills each. Both menus hang under their buttons, at the gutter of the page |

**The nits of review 1.** N1, N3, N4, N5 and N8 are fixed and shown: "invited by Mira Okafor" on one line at 390, the frozen address in the kit's fixed style, both callouts 16 px under the tabs, "check that it is complete." balanced into two even lines, and desktop stills of 900 px. N2, N6, N7 and N9 were kept. Their reasons are judged below.

## The recovery sheet

Review 1 could not show that the refactor left the recovery sheet alone. Now it can be shown, in three steps.

- **The source.** `5d8d83e` moves `Reveal` and its styles word for word. I read the diff again for this review. The eight dots, the tick at the left with "Done" at the right, and "Expires" on one line with its time were all in `Recovery.tsx` before that commit, since `9973139` of issue #61.
- **Before and after the fixes of this branch.** The two runs of the case `manage` give the same sheet. I laid ten states over each other at 1024, 768, 390 and 320 in both themes: `create-link`, `link-hidden`, `link-shown`, `link-copied`, `link-leave`, `sheet-offline`, `sheet-session-ended`, `replace-link`, `revoke-link` and `people-recent`. Of the 78 pairs, 41 are the same to the pixel. The others differ in one time of day, a field of 30 × 11 px; in the time of the offline banner, "Showing data from 05:53" against "06:19"; in the letters of the link in `link-shown`; and in one speck of 2 × 5 px at the edge of `sheet-session-ended-320-dark`. The desktop stills cannot be laid over each other, because the first run is 960 px high and the second 900.
- **Against issue #61.** Beside the stills of #61 after its first fixes, the sheet of this commit has the same rows and the same breaks at 1440 and 390. One thing differs: the block of the eyebrow and the title is taller, by about 8 px at 1440 and about 20 px at 390, read from the two side by side. This branch is not the cause: its whole change to `Layers.tsx` is one property, `restoreFocus`. The one other commit on that file since those stills is `969ce25` on `main`, older than this branch, which keeps the close button of a locked dialog in the title row, hidden, where it was left out before.

One note on the stills of #61 that review 1 copied. There are two sets. The one named `old-recovery` is from before the fixes of #61: it has the tick beside "Done" and "Expires" over its time, and beside this commit it looks like a regression that is not one. The comparison above uses the other set, `old-recovery-r1`.

## Should fix

### R1. At 768 the address pays for the wider "Expires" column

- **Where:** `pending-no-audit-768-light.png`, `create-not-replayable-768-light.png`, `create-unanswered-768-light.png`, `pending-long-768-light.png` and their dark twins. Against `create-not-replayable-768-light.png` of review 1, in `screens/phase2-invitations/`.
- **What:** `casey@example.org`, 17 characters, stands in two lines, "casey@" and "example.org", and its row is 49 px beside rows of 36 px. In review 1 the same address in the same state stood on one line. "Role" began at x 275 then and begins at x 232 now: the column "Email" lost 43 px, from 207 to 164, and holds about 16 characters. The four addresses of `pending-768-*` have 15 at most, so that still does not show it. C4 took the two lines out of one row in its last 24 hours and put them into every row with an ordinary address. The address is the row header and the identity of the row. It is the last cell that should break.
- **Cause:** `web/src/organization/invitations/Pending.tsx:112`. "Expires" grew from `24cqi` to `30cqi`, 214 px of a table of 712. "Role" at `:92` and "Invited by" at `:99` kept 18% and 20%, so the whole of it came out of "Email", which has no width of its own.
- **Fix:** take it from the two columns in the middle. "Role" at `14%` and "Invited by" at `16%` give "Email" about 220 px of the 712 at 768, room for some 24 characters and more than the 214 of "Expires", and they give it more at 1024 and 1440. A first set, not run. "Developer" and "Mira Okafor" should still fit. "Project Member" and a long name will break at 768, and that is the right order: DESIGN 0.41 says that "Email" is the widest column from `sm` and that "Role" and "Invited by" give way before the address does. If the three cannot all hold, the label over its time at 768 is the last thing to give, before the address.
- **Check:** `pending-no-audit` and `pending` at 768, both themes, with `casey@example.org` on one line and "Expires soon · 09:20 UTC" on one line.

### R2. Two headings follow DESIGN 0.41

- **Where:** `accept-already-member-*` and `replace-gone-*`. They are N6 and N7 of review 1.
- **What:** the accept page of a person who is a member has the heading "Join Acme" over "You are a member of Acme already." The replace dialog of a row that is gone asks "Replace the invitation link for ana@example.org?" and answers that the invitation is no longer pending, with "Close" alone. Both were the words of DESIGN 0.40, and Astra kept them until the brief changed. It has changed.
- **Fix:** in `web/src/auth/Invite.tsx:77`, for `already_member`, the heading "You are a member of Acme already", and the paragraph at `:114` goes, because it would say the same. In `web/src/organization/invitations/InviteMember.tsx:120`, where the row is gone, the title "This invitation is no longer pending", and at `:141` the text "It was accepted or revoked, or it expired." `web/tests/auth/steps/invitations.mjs:58` waits for "Join Acme" and needs a look. Not run.
- **Not changed:** the dialog after `409` `already_member` at a replace keeps its question as its title. There the person did answer it, and the server refused. `replace-already-member-*` shows the server's sentence with "Nothing was changed." and "Close" alone, as the brief has it.
- **Check:** `accept-already-member` at 1440 and 390, and `replace-gone` at 1440 and 390, both themes.

## Nits

Not conditions.

### N10. The invite dialog loads over a skeleton at the foot of the page

`loading-InviteMember-1440-light.png`: while the part with the dialog loads, eight grey bars stand at the lower end of the page, under the table, and the dialog is not there yet. `web/src/organization/Members.tsx:117` gives that boundary the fallback `<Loading />`. Its two neighbours at `:112` and `:164` have `fallback={null}` since this round, and a dialog that is about to open needs no skeleton in the page. One word. Review 1 saw that this part had a boundary and did not look at what it draws. Four older pages do the same with a dialog of their own: `Buckets.tsx:277`, `Tools.tsx:373`, `Links.tsx:462` and `Admin.tsx:297`.

### N11. The row menu with both items enabled has no still

Every still of the menu has "Replace link" disabled, so focus or the pointer lies on "Revoke invitation". One still as an Owner, with the menu open and focus on "Replace link", would show the two items and the hairline between them as most people meet them. DESIGN 0.41 lists it in section 17.1.

### N12. The keyboard path finds the menu button by its place

`packages/ui/src/table/Table.tsx:92` looks for the first button in a last grid cell of the row. In the 16 tables that are not virtual that is the menu button and nothing else. The object browser is the one virtual table. There the library wraps each cell in an element of its own, so every grid cell is a last child, and the first button of any of them is taken. Today that is still the menu button: the button with the name stands in the row header, which is no grid cell, and "Size", "Type", "Modified" and "ETag" hold no button. A button in one of those cells would take the menu with it. A mark on the menu button that the selector asks for would not depend on its place. For the kit, and no still shows the object browser with Shift+F10: one at 1440 in the next run would close it.

## Astra's reasons for the nits that were kept

- **N2, the opening order below 1024.** Kept as "Sent", newest first, because section 15.42 says so and another default is a design decision. Right. The decision is to keep it: newest first is what a person expects of a list of things they sent, and the brief stays as it is. Closed.
- **N6 and N7, the two headings.** Kept because they belonged to D5. Right: a build does not run ahead of its brief. The brief has them now, and they are R2.
- **N9, the loading skeleton.** Kept because columns in the proportions of this table would change the kit or need a skeleton of its own. Right, and review 1 said the same. One correction: review 1 described the skeleton as five bars of one width. It is eight rows of five bars, the first one wider, which is the eight rows the brief asks for.

## Shared or older, not conditions

- **P1 to P5** stand as in review 1. None was touched, and none got worse.
- **P6, corrected. The row menu does have its separator.** Review 1 said that the kit's menu has none to give. It has: `packages/ui/src/base.css:276` draws a hairline above every item in the danger tone. `replace-disabled-button-1440-light.png` shows it at y 269, one row of `#EDE4EA`. In every still the focus ring or the hover ground lies on that item, at the edge where the line is, which is how review 1 missed it. What remains is small: the line is `border-subtle`, 1.25 to 1 on white, and the divider of the select at `:268` is `border-default`. The stronger one would read as a separator. For the kit.
- **P7. In a sentence, a long address stands as a block.** `revoke-long-390-light.png` and `link-long-320-dark.png`: after "alexandra.montgomery-williams@" and "engineering.example.org" the words "does not join Acme" start a new line, though the line had room. `web/src/auth/Stage.module.css:66` makes every address an inline block, since `969ce25`. In a title that is what keeps the question mark with the address. In a paragraph it leaves one short line. Seen only with an address that is too long for its line.
- **P8. The hint under a select shows as half letters over its list.** `invite-disabled-role-1440-dark.png`, and at 1024 and 768: the list starts 8 px under the field, and the tops of "You cannot give permissions you do not have." show in that gap. It holds for every select of the kit that has a hint. A gap of 4 px would let the list cover the hint whole. Not run.

## What passed and needs no change

- **The three kit changes in other places.** The Roles table and the Organizations table of the instance, each at four widths in both themes: the menu hangs under its button, its border at the gutter of the page. The Organizations menu, offline, with three disabled items and three readable reasons. The State filter, a narrow select, with a list that fits its longest entry.
- **The loading boundaries.** The tabs keep their counts and the button stays real while `Pending` loads. A member's row and "Revoke invitation" leave the table in place while their parts load.
- **The long values.** 53 characters in the table at every width, in the duplicate hint, in the title of the sheet and in both confirmations. The address breaks after "@" where it can and inside a word where it must. Nothing is cut at 320.
- **The session.** The sign-in dialog stands over the open sheet, and after signing in the sheet is there with the same link.
- **The conflicts.** `403` `role_exceeds_your_own` and `409` `already_member` at a replace both show the server's sentence with "Nothing was changed.", and neither leaves a confirming button that could be pressed.
- **The Activity of the organization.** The rows read "Invited member" and "Revoked invitation", the filter chip reads "Invitation", and on the phone each event is two lines.
- **Dark.** Every new state holds its three layers of plum. No ground is near black.

## DESIGN corrections

Applied to `docs/design/DESIGN.md` as version 0.41, in a commit of its own.

- **D1, applied.** The description under the role select is there where the role has one: a custom role that was given one, and "Project Member". The sketch no longer shows one for Developer.
- **D2, withdrawn.** The separator stays in the brief. 0.41 says what it is: the hairline that the kit draws above an item in the danger tone. See P6.
- **D3, applied.** "Expires soon" and its time share a line from `sm` and stand in two lines below it. The table of widths adds that "Email" is the widest column from `sm`, which is the rule behind R1.
- **D4, applied in part.** The sentence names its page: `/:org/-/activity` with the filter "Resource type" set to "Invitation", the list of section 15.16 for the whole organization, for a reader with `audit:read`. The brief says that the page has no row in the sidebar. It does not decide the row. See "Still open".
- **D5, applied.** The two headings of R2.
- **Section 17.1** gains the captures that showed these.

## Verdict

**Approved after fixes.** The conditions are R1 and R2. The nits N10 to N12 and the points P1 to P8 are not conditions.

**What a re-check needs.** Twelve stills, and no review of the whole set.

- `pending-no-audit` and `pending` at 768, both themes, for R1.
- `accept-already-member` and `replace-gone` at 1440 and 390, both themes, for R2.

If the same run can add them: the row menu of an Owner with both items enabled, for N11, and the object browser with its menu opened by Shift+F10, for N12.

**Still open, and not for this branch.**

- **The name and the sidebar row of the organization's audit page.** Section 4 lists "Audit log" in the sidebar of an organization. The page that this branch built is titled "Activity", has no row, and is reached from one sentence. My recommendation is "Activity", in the place section 4 gives, for a person with `audit:read`: section 15.16 already lets a project's Activity show the whole organization, and two names for one list would cost more than they tell. It is a change to the navigation, so by section 18.1 it needs its own review. Until then the page is as built.
- **The fallback of a dialog that loads on demand,** N10, in the four older pages.
