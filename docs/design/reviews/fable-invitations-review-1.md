# Organization invitations, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 31 Dec 2026. For GitHub issue #65, Part A: invitations to an organization, and the accept page. Against `docs/design/DESIGN.md` 0.40, section 15.42, with sections 17.1 and 17.3, and the four reviews of the recovery link of issue #61, `fable-recovery-link-review-1.md` to `-4.md`.

Reviewed: branch `feat/invitations-web` at `6291076`, "feat(web): manage organization invitations and accept links", with the two commits under it, `1c9b87c` and `5d8d83e`. The captures are in the worktree `t3-08e173ad-2ac0164a2c6ac3e5`, in `docs/design/reviews/screens/phase2-invitations/`.

## Summary

**Approved after fixes.** Nothing must be fixed. Six things should be, and seven captures are missing. None is a redesign. Each has its file and its fix below.

The feature does what the brief asks. The two tabs, the header button, the pending table, the invite dialog, the sheet that shows the link once, both confirmations and the accept page are all there, in the order of section 15.42. Every sentence that I read on screen is the sentence of the brief, word for word. The sheet is the recovery sheet, shared and not copied. Light and dark hold in every state, and the phone layout is right.

What keeps it from a plain approval is finish and proof. A caution callout touches the table under it. The row menu, opened from the keyboard, lies against the edge of the window. The role list is half as wide as its select. The reason under a disabled item cannot be read. Three parts of the page load without a boundary of their own. And the recovery sheet, which the refactor moved, has no still of its own at this commit.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 6 | C1 to C6 |
| Captures | 1 | C7, seven points |
| Nits, not conditions | 9 | N1 to N9 |
| Shared or older, not conditions of #65 | 6 | P1 to P6 |

| What the lead asked | Answer |
| --- | --- |
| The tabs and the header button | Pass. "Members 3" and "Invitations 4" with plain counts, no count while loading or after a failure, "0" when empty. The button is in the header for `member:manage` and absent without it, and so is the second tab |
| The pending table, sorting, "Expires soon" | Pass, with C4. Five columns in the order of the brief, opened by "Sent", newest first. Each header sorts rightly. "Expires soon" in the caution tone with its time, "Expired" in the tertiary tone |
| The invite dialog, disabled roles, both warnings | Pass, with C3 and C5. 560 px. The duplicate hint with "Replace invitation", "This person is already a member." beside the field, and the callout about two-step sign-in are all there and exact |
| The sheet that shows the link once | Pass. Link, Role and Expires, both paragraphs, the tick and "Done", hidden, shown, leaving and offline, down to 320 px |
| The recovery sheet unchanged after the refactor | Unchanged by the source, and the shared sheet is pixel for pixel the old one. But no still of the recovery sheet itself exists at this commit: C7 (a) |
| "Replace link" and the revoke confirmation | Pass, with C1 and C2. Both dialogs are 400 px with the words of the brief, the toast reads "Revoked the invitation for sam@example.org" |
| The accept page | Pass, with C7 (b). Seven states, both themes, four widths. N5 and N6 |
| Loading, empty, error, permission denied, offline | All five are there and pass. C6 for a sixth kind of loading that no still shows. N4 and N9 |
| Phone | Pass. N1 and P1 |
| Dark tint | Pass. Canvas, sidebar and dialog are three layers of plum. No ground is near black |
| Copy | Pass. No "resend", "send", "magic link" or "token" in the new screens |
| Accessibility in the shots | Pass for the focus ring, targets and the contrast of the two tags. C5 fails for contrast, C2 is the keyboard path |
| Consistency with People and Sessions | The dialog, the sheet, the confirmations and the toast are the same controls. P2 for the two tabs of this very page |
| Astra's note: the chooser opens when the name is ambiguous | Right as built. "Open Acme" goes to the organization when exactly one of the person's organizations has that name, and to the chooser otherwise (`web/src/auth/Invite.tsx`). No still shows the second case, and none is needed |
| Missing captures or timing faults | No timing fault in any of the 304 stills. Seven things are missing: C7 |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

304 stills: 37 states in light and dark at 1440, 1024, 768 and 390, which is 296, and the four `link-` states in both themes at 320, which is 8. The note said 1440, 768 and 390; the folder has 1024 and 320 as well. No film.

| Pass | Files | How |
| --- | --- | --- |
| Every still | 304 | As thumbnails, each state in its eight variants side by side. Enough to see a blank, half-drawn or wrong page. Not enough to read text |
| Desktop, 1440, light | 29 of the 30 states of the organization | Full size, one by one. The five `sort-` stills again as crops of the header and the rows |
| Desktop, 1440, dark | `pending` and 15 more states | `pending` at full size, the others at 62% |
| Tablet, 1024 and 768 | 4 stills at 1024, 6 at 768 | 1024 at 80%, 768 at full size |
| Phone, 390, light | 28 states of the organization | Full size, in sheets of four |
| Accept page | 12 of the 14 stills at 390, and `checking`, `offline` and `no-answer` at 1440 in both themes | Full size |
| 320 px | All 8 | Full size |
| Positions | Dialog widths, the left edges of the five columns as rows leave, the callout over the table, the edge of the row menu, the width of the role list, the row heights at 768 | Read from the pixels, good to one pixel |
| Contrast | "Expired", "Expires soon" and the reason of a disabled item, light and dark | Computed from `packages/tokens/tokens.css` |
| The recovery sheet | The stills of #61 against `link-hidden` and `link-shown` of this branch at 1440 and 390, both themes | ImageMagick `compare`, region by region |
| Copy | `Pending.tsx`, `InviteMember.tsx`, `Revoke.tsx`, `Members.tsx` and `auth/Invite.tsx` at `6291076` | Read against section 15.42, sentence by sentence |
| Source | The diff `33e6af6..6291076`, with the kit's `Table.tsx`, `Table.module.css`, `Choices.tsx`, `Layers.tsx` and `base.css`, and the two capture scripts | Read |

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. The capture harness has no documented command, and I did not guess one.
- The sandbox `parcel-web` was resumed four times to list, read and copy the stills of #61. I started no server, browser or container in it. It is paused again.
- About 195 stills were seen as thumbnails alone. Among them are most of 1024, most of 768 and most of the dark phone stills.
- C6, C7 and the points P4 and P5 come from the source. No still shows them. Each says so where it stands.
- Hover, tooltips, the order of focus and the announcements of a screen reader cannot be seen in a still.
- The crops and sheets were made with `vips` and ImageMagick on the workstation. Nothing was built there. They are in `docs/design/reviews/screens/phase2-invitations-review-1/`, which git ignores.

## Must fix

None.

## Should fix

### C1. The callout after a revoke that found nothing touches the table

- **Where:** `revoke-missing-1440-light.png`, `-768-light`, `-390-light` and their dark twins.
- **What:** the caution callout "No invitation was revoked. It was accepted, replaced or revoked already, or it had expired." stands 16 px under the tabs, and its lower border lies on the sunken band of the table header. At 1440 the border is at y 158 and the band starts at 159. Two tinted fields with no space between them read as one broken block. The result callout of Sessions has 16 px above it and 16 px under it.
- **Cause:** `web/src/admin/Admin.module.css:65`, `.inset { margin: var(--pc-space-4) var(--pc-gutter) 0; }`. The class is made for a callout over plain content. Here a full-width band follows it.
- **Fix:** 16 px under this callout: a lower margin of `var(--pc-space-4)` on the wrapper at `Members.tsx:79`. `Accounts.tsx:139`, `:196` and `:208` use the same class over a table; if they show the same contact, change the shared rule instead. Not run.

### C2. Opened from the keyboard, the row menu lies against the edge of the window

- **Where:** `replace-disabled-1440-light.png`, `-768-light`, `-390-light` and their dark twins.
- **What:** the script opens the menu with Shift+F10. The menu's right border is at x 1439 of 1440, at 767 of 768 and at 389 of 390, with no gutter. Every other popup of the product keeps the gutter. Opened by its button, the menu hangs under the button: that path is read from the source, no still shows it.
- **Cause:** `packages/ui/src/table/Table.tsx:92` and `:93`. The keyboard path anchors the menu to the whole row, and with `placement="bottom end"` (`:261`) its end is the end of the row, which is the edge of the window. The button path at `:220` anchors to the button.
- **Fix:** anchor the keyboard path to the row's menu button and fall back to the row: `const at = row.querySelector<HTMLElement>("td:last-child button") ?? row`, then `anchor.current = at` and `rect: at.getBoundingClientRect()`. Not run.
- **Older than this branch:** these two lines were there before. The branch changed how the keyboard and the context-menu handlers are joined (`mergeProps`), and this is the first capture that shows the result. It is a condition here because the capture shows it.

### C3. The role list is half as wide as its select

- **Where:** `invite-disabled-role-1440-light.png`, `-1024-light`, `-768-light`, `-390-light` and their dark twins.
- **What:** the select is 510 px wide and its list about 240 px. The hint "You cannot give permissions you do not have." and the paragraph of the dialog show beside the open list, so the list reads as a tooltip and not as the field's own. On the phone it is the same: a list of about 240 px over a field of 356 px.
- **Cause:** `packages/ui/src/controls/Choices.tsx:72`, `<Popover className="popup">` with no width. The grouped select in the same file, at `:183`, sets `minInlineSize: "var(--trigger-width)"`.
- **Fix:** the same style on line 72. Every `Choose` of the product gets a list as wide as its field; look at one narrow select, such as a page-size choice, before it lands. Not run.

### C4. At 768 "Expires soon" stands over its time

- **Where:** `pending-768-light.png`, `sort-expires-768-light.png` and the other `sort-` stills at 768, with their dark twins.
- **What:** in the row of `ana@example.org` the tag "Expires soon" stands on one line and "08:25 UTC" on the next. That row is 49 px high and its neighbours 36 px. The widths table of section 15.42 has the tag above its time on the phone alone. At 1440 and 1024 it is one line, "Expires soon · 08:25 UTC".
- **Cause:** `Pending.module.css:28` joins the two with the dot from a table width of 60rem, and at 768 the table is narrower. The column is `clamp(8rem, 24cqi, 15rem)` (`Pending.tsx:112`), about 171 px there, too narrow for one line.
- **Fix:** the join from `42.5625rem`, the same value as the rule above it in that file, and the column at `clamp(8rem, 28cqi, 15rem)`. A first set, not run. If one line does not fit beside four columns at 768, say so and the brief takes the two lines for the tablet: D3.

### C5. The reason under a disabled item cannot be read

- **Where:** `invite-disabled-role-1440-light.png` and `replace-disabled-1440-light.png`, at every width and in both themes.
- **What:** a role above the person's own is disabled and carries the line "Has permissions you do not have." A "Replace link" that the person may not use carries "The Owner role has permissions you do not have." Both lines are drawn in the disabled tint: `#BAABB7` on white is 2.19 to 1, and `#897A87` on `#3C2F40` in dark is 3.11 to 1. A disabled label may be faint. The reason is the sentence that explains it, and it is the only place where the page says why. It needs 4.5 to 1.
- **Cause:** `packages/ui/src/base.css:267`, `.option[data-disabled] > .stack small { color: inherit; }`, which takes the disabled colour of line 265.
- **Fix:** `color: var(--pc-text-secondary)` on line 267. `#68596A` on white is well above 4.5 to 1. The label of the item stays in the disabled tint, so the item still reads as unavailable. Not run.
- **Older than this branch:** the rule is the kit's and holds for every menu. It is a condition here because these two sentences carry the role ceiling of section 15.42.

### C6. Three parts of the page load without a boundary of their own

- **Where:** no still. From `web/src/organization/Members.tsx:16` to `:19`, `:92`, `:109`, `:112` and `:159`, and `web/src/shell/Shell.tsx:458`.
- **What:** `Pending`, `Revoke`, `MemberAccess` and `Invite` are loaded on demand. `Invite` alone stands in a `Suspense` of its own. The other three have none, so the nearest boundary above them is the one of the whole page in `Shell.tsx:458`. By React's rule for a lazy part that is not ready, that boundary shows its fallback: the tabs, the table and the header button would give way to the loading state of the page, the first time the Invitations tab is opened, the first time "Revoke invitation" is pressed and the first time a member's row is opened. Section 15.42 says of loading: the header, the tabs and the button are real. `MemberAccess` was a plain import before this branch, so the Members tab got this from the branch.
- **Fix:** a boundary for each. `Pending` in a `Suspense` whose fallback is the table skeleton that `Result` shows. `Revoke` in a `Suspense` with `fallback={null}`, as `Shell.tsx:573` does for its dialogs. `MemberAccess` as it was, or in a boundary of its inspector. Not run.
- **Proof:** C7 (c). Opus's review should confirm the reading of the boundaries.

### C7. Captures that are missing

- **(a) The recovery sheet at this commit.** `5d8d83e` lifted the sheet out of `Recovery.tsx`. The harness has a case for it, `PARCEL_RECOVERY_CASE=manage`, with new assertions on the sheet. The only run log of the recovery harness in the sandbox lists the labels of the case `stage` alone. So the case that guards the refactor has no record of a run, and the folder has no still of it. Needed: `link-hidden`, `link-shown` and `link-leave` of People at 1440, 390 and 320, both themes. What I could establish without it stands under "What passed".
- **(b) "No answer" while online.** `create-unanswered` and `accept-no-answer` both show "Try again" disabled with "Connection lost." beside it. The script drops the request in a way that the app reads as being offline, and the accept page then tries again by itself. The state of the brief is another one: the browser is online, one request got no answer, the callout reads "The request got no answer." and "Try again" can be pressed. Needed: both, at 1440 and 390, with the one request failed and the connection up.
- **(c) The first load of each lazy part,** with its chunk held back: the Invitations tab, "Revoke invitation" and a member's row, at 1440. See C6.
- **(d) The page that "Activity has each one." opens.** The branch adds the Activity page of an organization and links to it with the filter for invitations. It has no entry in the sidebar and no still. Needed: that page with a row "Invited member" and a row "Revoked invitation", at 1440 and 390, both themes, and the text under the table for a person without `audit:read`, where that sentence is left out.
- **(e) The table under strain.** Section 17.1 asks for 320 px, 200% zoom, compact density and data that is real in shape. Needed: the pending table at 320 and at 200%, once in compact density, and once with an address of about 50 characters, a long custom role name and a long name of the person who invited, with the invite dialog's duplicate hint, the sheet's title and both confirmations for that address. Also a list long enough to scroll.
- **(f) States of the brief with no still.** The session-ended dialog over the open sheet, and the sheet after signing in again with the same link. `403` `role_exceeds_your_own` at "Create invitation". `409` `already_member` at a replace, with "Nothing was changed." and "Close" alone. A confirmation while it waits, with its button pending. The role select with a custom role, which shows the separator and the description under the field.
- **(g) Another table with a row menu.** The branch widens the menu column of every kit table from 3.75rem to 4rem (`Table.tsx:191`). Needed: one still of a table outside this feature, such as People, to show that nothing else moved.

## Nits

Not conditions.

### N1. On the phone one row breaks inside a name

`pending-390-light.png`: under `jon@acme.dev` the line reads "Developer · invited by Mira" and then "Okafor". The other three rows fit on one line. The "Expires" column holds 8rem at least, and the first column gets the rest. A lower floor of about 7.5rem at `Pending.tsx:112` would give the line its last word. Not run.

### N2. At 768 and 390 the opening order has no mark

The table opens sorted by "Sent", and "Sent" is hidden below 1024. So no header carries the arrow until the person sorts, and the order looks arbitrary. It is the right order. Either leave it, or let the phone and the tablet open by "Expires", which is visible and says what needs attention. A choice for the brief, not a fault.

### N3. After "cannot be shown again" the address looks open and the role looks shut

`create-not-replayable-1440-light.png`: the address is read only but drawn as an open white field, and the role select under it is disabled and sunken. Both are frozen for the same reason. Give the read-only field the sunken ground of the select.

### N4. Two callouts, two distances under the tabs

`list-error-1440-light.png` has its callout 24 px under the tabs, `revoke-missing-1440-light.png` 16 px. One value, 16.

### N5. A line of two words on the accept page

`accept-dead-1440-light.png` and `-390-light`: "If you copied the link by hand, check that it" and then "is complete." alone. `text-wrap: pretty` on the paragraphs of the stage would hold it.

### N6. "Join Acme" over "You are a member of Acme already."

`accept-already-member-*`: the heading still invites, the sentence says it is done, and the button says "Open Acme". The brief gives no heading for this state: D5.

### N7. The dialog for a row that is gone keeps its question

`replace-gone-1440-light.png`: the title asks "Replace the invitation link for ana@example.org?", the text answers "This invitation is no longer pending. It was accepted or revoked, or it expired.", and the only button is "Close". The words are the brief's. A title that is no question would read better: D5.

### N8. The desktop stills are 960 px high

Section 17.1 says 1440 × 900. Nothing is lost here. Use 900 in the next round so that sets can be compared.

### N9. The loading skeleton says little about the table

`loading-1440-light.png`: an empty header band and five bars of one width. It is the kit's skeleton, and it is honest. Bars in the widths of the five columns would hold the page stiller when the rows arrive. For the kit, not for this branch.

## Shared or older, not conditions

- **P1. On the phone the kit table starts 8 px from the edge.** The tabs, the sentence under the table and the header stand at 16 px. `packages/ui/src/table/Table.module.css:84` to `:96` sets 8 px for every kit table below 42.5rem. Seen in `pending-390-*`. A fix belongs to the kit and moves every table of the product.
- **P2. The two tabs of this page speak two table languages.** `members-1440-light.png` has an inset list with a plain header and rows of 61 px. `pending-1440-light.png` has the kit table, edge to edge, with a sunken header band and rows of 36 px. Switching tabs moves the header and the left edge of the text. The Members list is older than this branch. It should move to the kit table in an issue of its own.
- **P3. The link field draws a gap in `http://`.** In `link-shown-*` the address reads "http: //localhost". The stills of the recovery sheet of #61 show the same, so it came with the shared sheet. I have not established the cause. A ligature or alternate of the mono face is my guess; `font-variant-ligatures: none` on the `output` is the first thing to try.
- **P4. Times carry a native tooltip with the raw ISO value.** From the source of `Time`. Not seen in a still.
- **P5. "Sent" counts seconds.** `pending-1440-light.png` reads "14 s ago" beside "3 min ago". The Sessions review has the same remark for the kit's `Time`. A list of invitations does not need seconds; "Just now" under a minute would do.
- **P6. The row menu has no separator.** The brief asks for one before "Revoke invitation". The kit's `ActionMenu` has none to give. With two items, an icon each and the danger tone on the second, nothing is unclear: D2.

## What passed and needs no change

- **The tabs.** A navigation with two links, the current one underlined, on the shared `nav.tabs` that Project Access uses. Counts are plain numbers.
- **The table at 1440 and 1024.** The five columns keep their left edges, 272, 567, 782, 1020 and 1148 at 1440, when rows leave after a revoke. Nothing slides.
- **Sorting.** Email from A to Z, Role, Invited by, Expires by time, Sent both ways. The arrow stands on the sorted header alone.
- **The two tags.** "Expires soon" is `#6F6600` on white, 5.87 to 1, with a dot that is not the only signal. "Expired" is `#6D5F6F`, 5.98 to 1.
- **The two sentences under the table,** with "Activity has each one." as a link.
- **The invite dialog.** 560 px. The field hint, the role hint, the duplicate hint that turns the button into "Replace invitation", the error beside the field for a member, and the info callout about two-step sign-in. On the phone it is a sheet with its buttons at the foot.
- **The sheet.** The title names the address. The link is hidden behind dots after the `#` until "Show". "Done" is disabled until the tick. Leaving asks "Leave without copying this link?". At 320 the link breaks inside its box and nothing is cut.
- **The recovery sheet, as far as it can be shown without C7 (a).** `5d8d83e` moves `Reveal` and its styles word for word. The one added rule, `.secret > bdi`, matches nothing in the recovery sheet, whose facts are a `span` and a `time`. Against the stills of #61 after its fixes, the "Show" and copy region of the sheet at 1440 differs in 0 pixels in both themes, the link row differs in the text of the address alone, and at 390 the box and the row with "Done" are the same. The left edges agree to the pixel: "Link" at 465, the field at 522, "Show" at 895.
- **Both confirmations.** 400 px. "Replace link" is primary, "Revoke invitation" is the solid danger button. The words are exact.
- **Empty, error, denied, offline.** "No pending invitations" with its sentence and its button. The failure callout with "Try again" and the request ID. "Permission required" naming `member:manage`. The offline banner with the button disabled and the table kept.
- **The accept page.** Seven states on the stage with the mark and the waves. The person who is signed in as another account sees which one, and "Sign in and join". "Checking your invitation" shows no field.
- **Dark.** Sidebar, canvas and raised ground are three steps of one plum. The waves keep their hue.
- **The reuse table of the brief** is followed: `Reveal`, `nav.tabs`, `Confirm` and `RoleChoice` are the shared ones.

## DESIGN corrections, proposed and not made

- **D1. The description under the role select.** The brief says "the description of the chosen role under it". The built-in roles carry none from the server, so nothing shows for them. Write "where the role has one", or give the built-in roles a sentence each in section 15.33.
- **D2. The separator of the row menu.** Drop it from the row of section 15.42. See P6.
- **D3. "Expires soon" on one line.** Name the width from which the tag and its time share a line. Today the table of widths names the phone alone. See C4.
- **D4. Where "Activity has each one." leads.** Name the page: the Activity of the organization, filtered to invitations. Say whether it gets a place in the sidebar. Today it can be reached by this link alone.
- **D5. Two headings.** For `409` `already_member` on the accept page, a heading that does not invite, such as "You are in Acme". For the replace dialog of a row that is gone, a title that is no question, such as "This invitation is no longer pending", with the second sentence as its text.

## Verdict

**Approved after fixes.** The conditions are C1 to C6 and the seven points of C7. The nits and the points P1 to P6 are not conditions.

**What a re-check needs.**

- `revoke-missing` at 1440, 768 and 390, both themes, for C1.
- `replace-disabled` opened with Shift+F10 and once by its button, at 1440 and 390, for C2 and C5.
- `invite-disabled-role` at 1440 and 768, both themes, for C3 and C5.
- `pending` at 768, both themes, for C4.
- The seven points of C7, with the run log of the recovery case `manage`.
