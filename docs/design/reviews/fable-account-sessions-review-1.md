# Sessions page, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #69, the page `/account/sessions`. Against `docs/design/DESIGN.md` 0.38: the part "Sessions" of section 15.40, with sections 12, 13 and 14, and the two reviews of issue #62, `fable-end-sessions-review-1.md` and `-2.md`.

Reviewed: branch `feat/account-sessions` at `a76ed4d`, "feat(web): let people review and sign out account sessions". The captures are in the worktree `t3-30941367-673e90e7e62c2c35`, in `docs/design/reviews/screens/phase2-account-sessions/`.

## Summary

**Approved after fixes.** One thing must be fixed, seven should be, and five captures are missing or stale. None is a redesign. Each has its file and its fix below.

The page does what the brief asks. The table, the tag "This browser", the quiet "Sign out" in every other row, the primary button, the result callout, the toast and the four steps are all there, in the order of the sketch. Every sentence that I read on screen is the sentence of section 15.40, word for word. The steps are no card and carry no icon, and they stand in every state. Light and dark hold in every state, and the phone layout is right.

What keeps it from a plain approval: when the session has ended, the page shows an error of its own under the dialog, which section 13 forbids. The rest is finish: the columns move when a row leaves, the table misses the gutter at 768, the row of this browser counts seconds, and a failure moves the page title.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 1 | M1 |
| Should fix | 7 | C1 to C7 |
| Captures | 1 | C8, five points |
| Nits, not conditions | 3 | N1 to N3 |
| Shared or older, not conditions of #69 | 5 | P1 to P5 |

| What the lead asked | Answer |
| --- | --- |
| Hierarchy, density, spacing, type ramp | Pass, with C2 and C4. Rows of 36 px on desktop and 53 px on the phone. Header row in `caption`, rows in `small`, the name at 600, the heading of the steps in `title-3`, the list in `body` |
| The mark of the current session | The tag passes. C3 |
| Sign-out feedback | One row: pass, with C1 and C7. All others: pass, with C4 and C8 (b) |
| The four steps | The words are exact. C5, and P2 for the line length |
| Loading, empty, error, permission, offline | All five are there and pass. N2 for empty, P3 for offline |
| Phone | Pass. N1 |
| Dark tint | Pass. No ground is near black |
| Copy | Pass. C5 and C6 |
| Accessibility in the shots | Pass for contrast, targets and the focus ring. C7 and N3 come from the source |
| Consistency with the #62 dialog and notice | The dialog is the same control. M1 and C5 |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

98 stills in the folder, and 18 in `links/`. The note said 99 files: the 99th entry is the folder `links`. No film.

| Pass | Files | How |
| --- | --- | --- |
| Desktop, 1440 | 15 states, light and dark: 30 stills | 19 at full size, one by one. 11 in two sheets of six, at about two thirds of their size |
| Tablet, 768 | 16 states, light and dark: 32 stills | 14 at full size, one by one. 18 at full size in sheets of two |
| Phone, 390 | 16 states, light and dark: 32 stills | 15 at full size, one by one. 17 at full size in sheets of four |
| 320 px and 200% zoom | `list`, light and dark: 4 stills | Full size |
| `links/` | 13 of 18: `people` at 768 and 390 in both themes and at 1440 in light, `security` at 390 in both themes, at 768 in dark and at 1440 in light, `sessions` at 390 in both themes and at 768 and 1440 in light | Full size, alone or in sheets |
| Positions | The left and right edges of text and the hairlines in `list`, `row-confirm`, `one`, `all-error`, `empty`, `expanded` and `list-zoom-200` | Read from the pixels with a short script, good to one pixel |
| Colours | Canvas, sunken ground and both accent buttons in `list-1440-light` and `-dark` | Sampled from the stills |
| Contrast | Twelve pairs of text and ground in light and dark | Computed from `packages/tokens/tokens.css` |
| Copy | `Sessions.tsx`, `EndOthers.tsx`, `Events.tsx`, `People.tsx`, `sessionToast.ts` at `a76ed4d` | Read against section 15.40, sentence by sentence |
| Source | `Sessions.module.css`, `account-sessions.mjs`, the kit's `Table.module.css`, `Button.module.css`, `base.css` and `format/index.tsx` | Read |

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. The sandbox `parcel-web` was not started.
- Five stills of `links/` were not opened: `people-1440-dark`, `security-1440-dark`, `security-768-light`, `sessions-1440-dark` and `sessions-768-dark`.
- C6, C7, C8 (a) and C8 (b) come from the source. No still shows them. Each says so where it stands.
- Tooltips, hover and the announcements of a screen reader cannot be seen in a still.
- The crops and sheets were made with `vips` on the workstation. Nothing was built there. They are in `docs/design/reviews/screens/phase2-account-sessions-review-1/`, which git ignores.

## Must fix

### M1. Under the session-ended dialog the page shows an error of its own

- **Where:** `account-sessions-expired-1440-light.png`, `-768-light`, `-390-light` and their dark twins.
- **What:** the person presses "Sign out all other sessions" in a session that has ended. The dialog "Sign in again" opens, and under it the page reads "The other sessions were not signed out. Try again." At 1440 and 768 the header also grows from 48 to 85 px behind the dialog. Section 13 says of this state: "The page underneath keeps what it showed and adds no error of its own; the dialog is the only message." The line has `role="alert"`, so it is announced beside the dialog.
- **Cause:** `EndOthers.tsx:59` draws the line for every error, the `401` among them. The line is removed when the session is back (`EndOthers.tsx:26`), so it lives exactly as long as the dialog does. A row does the same at `Sessions.tsx:91` and `:108`, and nothing removes that line afterwards.
- **Fix:**
  - `EndOthers.tsx:59`: no line while the error is a `401`. For example `action.isError && !(action.error instanceof ApiError && action.error.problem.status === 401)`. `Failure` in `web/src/api/Feedback.tsx:103` has the same test.
  - `Sessions.tsx:91` and `:108`: the same test for the row.
  - `account-sessions.mjs:125`: before the capture, assert that the page has no alert while the dialog is open.
  - Not run.
- **Older than this branch:** the button of section 15.31 had the same line before (`Events.tsx` at `622356b`). It is a condition here because this page makes it the primary act, and because the capture shows it.

## Should fix

### C1. The columns move when a row leaves

- **Where:** `account-sessions-list-1440-light.png`, `-row-confirm-1440-light` and `-one-1440-light`, with their dark twins. The same at 768 and, less, at 390.
- **What:** the left edges of the header labels at 1440:

  | Still | Rows | Address | Signed in | Last active | Expires |
  | --- | --- | --- | --- | --- | --- |
  | `list` | 3 | 522 | 704 | 980 | 1113 |
  | `row-confirm` | 2 | 539 | 657 | 950 | 1091 |
  | `one` | 1 | 504 | 627 | 928 | 1076 |

  One press on "Sign out" moves four columns by 17 to 47 px. The brief says that the row leaves without a slide. A row that leaves and takes the columns with it reads as a page that was drawn again. On the phone "Last active" moves from 210 to 195.
- **Cause:** `Sessions.module.css:3`, `table-layout: auto`. Each column follows its widest cell, and the address in `code` is the widest.
- **Fix:** from 768 px up, take line 3 out, so that the kit's `table-layout: fixed` holds, and give every column but the last a width. The last one takes the rest, with its content at the right edge as now. A first set, not run: 16rem, 10rem, 13rem, 7rem and 7rem from 1024 px, and 13rem, 7.5rem, 11rem and 5.5rem below it. This also draws the facts nearer to the name at 1440, as the sketch of the brief has them. The phone has two columns and can stay as it is.

### C2. At 768 the table does not stand on the gutter

- **Where:** `account-sessions-list-768-light.png` and every other still at 768. `account-sessions-expanded-768-light.png` for the expansion.
- **What:** the label "Browser" starts at x 72. The breadcrumb, "3 sessions" and the steps start at 80. At the other end the tag "This browser" runs to 752, and the primary button above it ends at 744. So the table is 8 px wider than the page on both sides. "Expires" in the expansion starts at 72 as well. At 1440 and at 390 all of these stand on one line.
- **Cause:** `Sessions.module.css:71`, `:75` and `:78` use `--pc-space-4` and `--pc-space-2`. The kit's table uses `--pc-gutter` (`Table.module.css:17` to `21`), which is 24 px here and 16 px on the phone.
- **Fix:** `var(--pc-gutter)` on lines 75 and 78, and `calc(var(--pc-gutter) - var(--pc-space-2))` on line 71, so that the chevron keeps its place under the label. Nothing changes on the phone. Not run.

### C3. The row of this browser counts seconds

- **Where:** `account-sessions-row-error-1440-light.png` reads "10 s ago". `-row-confirm` reads "17 s ago", `-one` "25 s ago", `-all-error` "32 s ago", `-pending` "42 s ago", `-confirm-3` "49 s ago" and `-confirm-0` "59 s ago". The same at 768 and 390.
- **What:** the row with the tag "This browser" says that this browser was last active 42 seconds ago, while the person is using it. The sketch of the brief has "Now" in that row. Where the server writes `last_seen_at` less often, the row can read minutes.
- **Fix:** `Sessions.tsx:70`. For the row that has `current`, the cell reads "Just now", the word that `Time` already has. The other rows keep `<Time value={last_seen_at} />`.

### C4. A failure of "Sign out all other sessions" moves the page title

- **Where:** `account-sessions-all-error-1440-light.png`, `-768-light` and their dark twins.
- **What:** the line stands under the button, as the brief says. But the header bar grows from 48 to 85 px, and "Account / Sessions" moves down by 18 px to stay in its middle. The sentence is held to the width of the button, 215 px, and breaks as "The other sessions were not signed" and "out. Try again.", which parts "signed" from "out". On the phone the line is one line under the full button, and that is right: `account-sessions-all-error-390-light.png`.
- **Fix:** from 768 px up the line leaves the header bar. It stands directly under the header's hairline, at the right edge under the button, on one line, where the result callout stands after a success. The header keeps its 48 px and the title keeps its place. One way: `EndOthers` gets a way to leave the line to its page, and `Sessions.tsx:140` draws it beside the result. The phone stays as it is. Not run.

### C5. Step 2 names the password on an account that has none

- **Where:** every still. `Sessions.tsx:193`.
- **What:** step 2 reads "In Sign-in and security, change your password." for everyone. The result and the notice of issue #62 follow the account: they name the password only where there is one (`description.ts:16`, section 15.40, "The second paragraph follows the account"). A person who signs in with a provider or with a passkey alone is sent to change a password that they do not have. The account of the captures has a password, so no still shows it. The brief did not say it either. See "DESIGN corrections".
- **Fix:** `Shell.tsx:460` passes whether the account has a password, as it passes the address. Without one, step 2 reads "In Sign-in and security, remove any passkey, authenticator app or sign-in provider that you did not add." The rest of the step can stay the same for every account: "any … that you did not add" is true where there is none.

### C6. The link "Sessions" in the result of a removal is one word alone, and has no capture

- **Where:** no still. `Events.tsx:198`. `links/security-*` shows Sign-in and security at rest, without a result.
- **What:** from the source, the callout "Passkey … removed" now ends with the one word "Sessions" as a link, on a line of its own under the advice. A word alone does not say why a person would follow it.
- **Fix:** one sentence, last in the callout, before and after the press: "Sessions shows where you are signed in.", with "Sessions" as the link. Capture it: see C8 (c).

### C7. The keyboard loses its place when a row leaves

- **Where:** no still can show it. `Sessions.tsx:43` to `46`.
- **What:** from the source, "Sign out" removes its own row and moves no focus. The button that had the focus is gone, so a person at the keyboard starts again from the top of the page. Every other removal in the product closes a dialog, which returns the focus. This one asks nothing first, so it has to place the focus itself. I did not test it in a browser.
- **Fix:** when the row has left, the focus goes to "Sign out" of the row that took its place, else of the row before it, else to "Sign out all other sessions". Add the assertion to `account-sessions.mjs` where line 74 signs the row out, with the key and not with a click.

### C8. Captures that are missing or stale

- **(a) A long address.** Every address in the stills is `::1` or `198.51.100.24`. A whole IPv6 address has up to 39 characters, about 280 px in `code`. From the widths in `list-768` I expect it to break inside itself at 768, and to leave one or two characters alone on a second line in the expansion on the phone. Capture `list` at 1440 and 768 and `expanded` at 390 with `2001:db8:85a3:1d3f:1319:8a2e:3a70:7348`. If it breaks inside a group, the fix is a `<wbr>` after each colon in `Sessions.tsx:30`, so that an address breaks between two groups and nowhere else.
- **(b) Signing out with other rows on screen.** `pending-*` was taken with one row. From `Sessions.tsx:82` the "Sign out" of every row is disabled while the request runs, and a disabled button takes a filled ground (`offline-1440-light.png`). So I expect each row button to flash to a grey block for the length of the request, as the tick faded at the press in issue #62 (C1 there). Capture `pending` with two other rows at 1440 and 390. If it flashes, take `busy` out of `isDisabled`: a press in that moment gets `404`, which the row already treats as "had ended".
- **(c) The result of a removal with its link**, before and after "Sign out all other sessions", at 1440 and 390. For C6.
- **(d) The toast after the session-ended dialog on this page**, at 768 and 390. `account-sessions.mjs:132` asserts its words, "Sessions, in your account, says what to check next.", and no still shows it over the page.
- **(e) `links/sessions-*` is stale.** It was taken three minutes before the main run. "Browser" starts 8 px from the edge of the page there (`links/sessions-768-light.png`, x 64) and 16 px in the main run (x 72), so it shows an older stylesheet. Take it again or delete it.

## Nits, not conditions

### N1. The focus ring of the chevron touches the name

- **Where:** `account-sessions-expanded-390-light.png`, `-768-light` and their dark twins.
- **What:** the ring ends at x 55 and "Safari on macOS" starts at 56. At 768 it ends at 95 and the name starts at 96.
- **Fix:** `Sessions.tsx:53`. `row` in place of `row tight`, which gives the name 8 px.

### N2. Two hairlines under the header when the list is empty

- **Where:** `account-sessions-empty-1440-light.png`, `-768-light` and their dark twins. `empty-top.png` in my crops.
- **What:** the line under "Account / Sessions" is 2 px: the header's own and the top line of "No sessions to show." The server never gives an empty list to a signed-in person, so nobody meets it.
- **Fix:** no top line on the status line while there is no table above it.

### N3. The reason of a row is not tied to its button

- **Where:** `account-sessions-row-error-1440-light.png` looks right. `Sessions.tsx:77` and `:109`.
- **What:** section 12.2 asks that a row's sentence "is tied to the control for assistive technology". The sentence is an alert and has no tie to "Sign out".
- **Fix:** an `id` on the paragraph and `aria-describedby` on the button while the error stands.

## Shared or older, not conditions of #69

### P1. The hyphen is drawn wide in running text

`account-sessions-list-1440-light.png`, steps 2 and 4, and `hyphen.png` in my crops: "Sign - in" and "sign - in" have space on both sides of the hyphen. `links/people-1440-light.png` shows the same in "Two-step sign-in" and in the sentence under the facts. The sidebar and the headings draw it close. `packages/ui/src/base.css:41` sets `font-variant-numeric: tabular-nums` on the whole body. I did not test whether that is the cause. One issue for the kit.

### P2. "72 characters" is 95

The widest line of the steps has 95 characters. `Sessions.module.css:62` sets `max-width: 72ch`, and the kit sets the same on every paragraph (`base.css:63`). `ch` is the width of a zero, which is wider than the average letter. Section 7 says "at most 72 characters per line". The page agrees with the kit, so this is one decision for the kit and for section 7, not for this branch.

### P3. A disabled quiet button is heavier than an enabled one

`account-sessions-offline-1440-light.png`, `-390-light` and `offline-edge.png` in my crops. "Sign out" is plain text while it works and a filled block of 70 by 44 px on the phone while it does not (`Button.module.css:91`). In dark the block is faint and reads well. One issue for the kit.

### P4. Under 768 px with a mouse, the status line stands 8 px to the right

`account-sessions-list-zoom-200-light.png` and `-dark`: "3 sessions" starts at x 24, and the header label and the steps at 17. `.status` takes `--pc-gutter`, and `.content` takes `--pc-space-4` under 768 px (`base.css:143` and `:309`). On a phone both are 16 px. Every page with a status line has this at 200% zoom.

### P5. The tooltip of "Last active" is a raw time

The brief asks for the absolute time in the tooltip. `Time` gives the string of the server in a native `title` (`packages/ui/src/format/index.tsx:38`), which a keyboard and a touch screen cannot reach. No still shows a tooltip, so this is from the source.

## What passed and needs no change

- **The table.** Five columns at 1440, four at 768 with "Expires" in the expansion, and "Browser" and "Last active" on the phone with the rest in the expansion. "Sign out" stays in the row at every width. The raw text of a browser is shown nowhere: the row of the test reads "An unknown browser", with an en dash for its address.
- **The tag "This browser".** It stands where the other rows have their button, so the last column reads as "what I can do with this row". It is text in a hairline box, and no colour carries it alone.
- **One row.** "No other session is signed in." in `small` under the row, and the steps stay.
- **Signing out one row.** The row leaves, the count goes from "3 sessions" to "2 sessions", and the toast reads "Signed out Safari on macOS." with no Undo.
- **Signing out all others.** The button keeps its width with the spinner in place of the icon. The three results read "3 other sessions were signed out.", "1 other session was signed out." and "No other session was signed in.", each with "API keys and S3 access keys still work." The callout stands 16 px under the header and 16 px above the table. On the phone it takes two lines.
- **A row that was not signed out.** The sentence runs under the whole row, also under an open expansion, in the danger text of the theme.
- **Loading, error and offline.** The skeleton has the header row and three rows, and the button and the steps are real. The error has its sentence, the request ID with a copy button and "Try again", and the button and the steps stay. Offline has the shared callout with the time of the data, and both kinds of button are disabled.
- **Permission and empty.** The brief has neither, and the build draws both from the shared states. The steps stay in both.
- **The steps.** The heading and all four sentences are those of the sketch. "Sign-in and security" is the one link. Step 4 names the real host. "sign-in" stays whole at every line end, at 320 px too.
- **The phone.** The button stands under the header at full width. Rows are 53 px high and the chevron and "Sign out" are 44 px. The expansion lists "Address", "Signed in" and "Expires" in three lines.
- **320 px and 200% zoom.** Nothing scrolls sideways. At 320 the names take two lines and break at a space.
- **Dark.** The canvas is `#302333`, the sidebar and the header row `#241B28`, and the dialog `#3C2F40`. All three are plum, in layers, and none is near black. The primary button is `#D3327C` with a white label.
- **Contrast.** Every pair passes. Text 16.63 in light and 14.38 in dark, secondary text 6.51 and 9.33, the danger text of the row 11.86 and 8.35, the link 6.09 and 7.33, text on the three callout grounds from 10.27 to 14.58, the focus ring 8.52 and 7.33.
- **The session-ended dialog.** It is the dialog of issue #62: the title, the sentence, the account, the field with the focus, the box unticked with its hint on two lines, "Use a passkey", "Go to sign-in" and "Sign in". A dialog of 400 px at 1440 and 768, and a sheet on the phone. Only what stands under it is wrong (M1).
- **People.** `links/people-*`: "This is your account. Change your own password and two-step sign-in in Sign-in and security, and sign out your other sessions in Sessions.", with both links in ink. This is the sentence of the brief.
- **The sidebar.** "Sessions" stands between "Sign-in and security" and "Appearance", with `monitor`.

## DESIGN corrections, proposed and not made

I changed nothing in `docs/design/DESIGN.md`. If the lead agrees, these go into the next version:

- The page Sessions is built. The 0.36 sentences that held until then end: the toast after the dialog and the sentence for the administrator's own account have the words of 0.35 again.
- Step 2 follows the account, as the result and the notice do (C5).
- In the row of the session that asks, "Last active" reads "Just now" (C3).
- From 768 px up, the failure of "Sign out all other sessions" stands under the page header, at the right edge under the button, on one line (C4).
- The result of a removal ends with "Sessions shows where you are signed in." (C6).
- When a row leaves, the focus goes to the next "Sign out" (C7).
- An address breaks between two groups and nowhere else (C8 (a)), if the capture shows the need.

## Verdict

**Approved after fixes.** The conditions are M1, C1 to C7 and the captures of C8. The nits and P1 to P5 are not conditions.

**What a re-check needs.** At 1440, 768 and 390, light and dark: `expired` (M1), `list`, `row-confirm` and `one` (C1 and C3), `all-error` (C4), and the five points of C8. At 768 also `expanded` (C2). `list` at 1440 and 390 on an account without a password (C5). I do not need the other states again.
