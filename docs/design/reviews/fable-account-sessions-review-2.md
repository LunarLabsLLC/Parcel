# Sessions page, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #69, the page `/account/sessions`. Against `docs/design/DESIGN.md` 0.39: the part "Sessions" of section 15.40, with sections 12, 13 and 14, and [review 1](fable-account-sessions-review-1.md).

Reviewed: branch `feat/account-sessions` at `bd48b7d`. The fixes are `cd5bedd`, "fix(web): keep session feedback, focus and columns in place", and `bd48b7d`, "docs(design): record account-aware guidance for sessions". The captures are in the worktree `t3-30941367-673e90e7e62c2c35`, in `docs/design/reviews/screens/phase2-account-sessions/`.

## Summary

**Approved.** Every condition of review 1 is met: M1, C1 to C7 and the five captures of C8. The three nits N1 to N3 are fixed as well. The fixes brought no regression that I could find.

One correction of text is open, D1: three sentences of DESIGN 0.39 outside section 15.40 still say that the page is not built. It needs no capture and no third review.

| Finding of review 1 | State | Seen in |
| --- | --- | --- |
| M1. An error of the page under the session-ended dialog | Fixed | `expired`, `row-expired` |
| C1. The columns move when a row leaves | Fixed | `list`, `row-confirm`, `one`, measured |
| C2. The table misses the gutter at 768 | Fixed | `list-768`, `expanded-768`, measured |
| C3. The row of this browser counts seconds | Fixed | Every still with that row |
| C4. A failure moves the page title | Fixed | `all-error`, measured |
| C5. Step 2 names a password that the account does not have | Fixed, as the lead decided | `no-password` |
| C6. The link "Sessions" is one word alone | Fixed | `links/passkey-removed-*` |
| C7. The keyboard loses its place when a row leaves | Fixed | `row-confirm`, `one` |
| C8 (a) to (e). Captures | All five are there | `ipv6`, `ipv6-expanded`, `pending`, `links/passkey-removed-*`, `restored`, `links/sessions-*` |
| N1. The ring touches the name | Fixed | `expanded`, measured |
| N2. Two hairlines when the list is empty | Fixed | `empty`, measured |
| N3. The reason of a row is not tied to its button | Fixed | The source and the script. `row-error` looks as before |

| New in this review | Count | Findings |
| --- | --- | --- |
| Open, text only | 1 | D1 |
| Notes, not conditions | 3 | N4 to N6 |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

126 stills in the folder and 30 in `links/`.

| Pass | Files | How |
| --- | --- | --- |
| Desktop, 1440 | 19 states, light and dark: 38 stills | All 38. 5 whole at full size. 30 as the page without the sidebar, down to y 500, at full size in sheets of three. `expired` dark, `row-expired` light and `restored` dark whole at half size |
| Tablet, 768 | 21 states, light and dark: 42 stills | All 42. The top 500 px at full size in sheets of two to six. `expired` in both themes, `row-expired` light and `restored` dark whole. The lower half of `row-confirm` in both themes, of `restored` light and of `row-expired` dark, for the toast and the dialog |
| Phone, 390 | 21 states, light and dark: 42 stills | All 42. 10 whole. 32 down to y 780 of 844, at full size in sheets of eight |
| 320 px and 200% zoom | `list`, light and dark: 4 stills | Whole, at full size |
| `links/` | 23 of 30 | All 12 of `passkey-removed-one` and `passkey-removed-signed-out`. All 6 of `sessions`. `people` at 390 light and 1440 dark. `security` at 390 light, 768 light and 1440 dark |
| Positions | The left edges of the header labels in 9 states at each of 1440, 768 and 390, in both themes. The tag, the button, the status line and the expansion at 768. The focus ring and the name in `expanded`. The hairlines under the header in `list`, `all-error` and `empty` | Read from the pixels with a short script, good to one pixel. A text edge is the first pixel of ink, which for "B", "E" and "I" is 1 px inside the box |
| Colours | The failure line in `all-error-1440-light` and `-dark` | Sampled: `#681D0D` and `#FFB264`, the two values of `--pc-danger-text` |
| Copy | `Sessions.tsx`, `EndOthers.tsx` and `Events.tsx` at `cd5bedd` | Read against section 15.40 of 0.39 |
| Source | The whole diff of `cd5bedd` but for the captures, `Sessions.module.css`, the kit's `Table.module.css`, `account-sessions.mjs` whole, the change of `revoked.mjs`, and the diff of `bd48b7d` | Read |
| Widths of the new fixed columns | "59 min ago", "28 May 2027" and "28 May 2027, 04:15 UTC" in the cells of the phone and of a table 968 px wide | Rendered in Chromium in the sandbox `parcel-web`, on a static page with the product's font and the rules of these cells. See "Checked for regressions" |

**Limits of this pass.**

- I ran no test, and I did not run the capture script. That the script passed is not something I saw. I saw that every still exists which the script takes after an assertion.
- The stills are not in git. Their file times are 23:13 to 23:19, and `cd5bedd` was committed at 23:23. I take them to show the tree of that commit, because every fix of the commit shows in them.
- Seven stills of `links/` were not opened: `people` at 1440 light, 768 in both themes and 390 dark, and `security` at 1440 light, 768 dark and 390 dark. Neither page was changed by `cd5bedd` outside the result of a removal.
- The sandbox ran no dev server and no page of the app. It ran Chromium twice on one static file, and it is suspended again. Nothing was left running.
- Tooltips, hover and the announcements of a screen reader cannot be seen in a still.
- The sheets, the crops and the static file are in `docs/design/reviews/screens/phase2-account-sessions-review-2/`, which git ignores. They were made with Pillow on the workstation. Nothing was built there.

## The conditions of review 1

### M1. Fixed

- **Seen:** `account-sessions-expired-*` and `-row-expired-*`, six stills each.
- Under the dialog "Sign in again" the page shows what it showed, and no error. In `expired` the header keeps its 48 px, and the table follows the hairline directly. On the phone the table header follows the button at y 132, with no line between. In `row-expired` the row keeps "Sign out" and the status line reads "2 sessions".
- **Source:** `sessionFailure` in `EndOthers.tsx:19` leaves out a `401`, also one that arrives inside `NotSent`. The button and the row both use it. The script asserts that `main` has no alert while the dialog is open, for the button, for a row and after the sign-in (`account-sessions.mjs:161`, `:172` and `:185`).
- The button of section 15.31 uses the same component, so the older case that review 1 named is fixed with it.

### C1. Fixed

- **Seen:** `list`, `row-confirm` and `one`, and with them `ipv6`, `pending`, `restored` and `row-error`.
- The left edges of the header labels, the same in all seven states and in both themes:

  | Width | Browser | Address | Signed in | Last active | Expires |
  | --- | --- | --- | --- | --- | --- |
  | 1440 | 273 | 522 | 761 | 1000 | 1131 |
  | 768 | 81 | 267 | 388 | 566 | in the expansion |
  | 390 | 17 | – | – | 211 | in the expansion |

  A row that leaves moves nothing but the rows under it.
- **Source:** the kit's `table-layout: fixed` holds again, and each column has a share of the width: 22, 20, 20, 11 and 11 per cent from 1024 px, 29, 17, 25 and 12 per cent below it, and 4.75 rem and 6.75 rem for the last two columns on the phone. I proposed widths in rem. Shares of the width do the same work, and I checked their narrowest cases: see "Checked for regressions".

### C2. Fixed

- **Seen:** `list-768-*` and `expanded-768-*`.
- "Browser" starts at 81, "3 sessions" at 80, the heading of the steps at 81 and "Expires" in the expansion at 81. With the 1 px of the letters, all four stand on the gutter of 80. The tag "This browser" ends at 743, where the primary button ends.

### C3. Fixed

- **Seen:** every still that has the row of this browser. It reads "Just now" in all of them, among them the stills that read "10 s ago" to "59 s ago" in review 1.

### C4. Fixed

- **Seen:** `all-error-*`, six stills.
- At 1440 and 768 the header keeps its hairline at y 47, as in `list`, and "Account / Sessions" keeps its place. The sentence stands in a band of 32 px under the hairline, on one line, and it ends at the right edge of the button: from 1126 to 1414 at 1440, and from 454 to 742 at 768. "signed out" stays whole. On the phone the sentence is one line under the full button, as before.
- It is drawn in `--pc-danger-text` in both themes.

### C5. Fixed, as the lead decided

- **Seen:** `no-password-*`, six stills, and `list-*` for the account with a password.
- Without a password, step 2 reads "In Sign-in and security, remove any passkey, authenticator app or sign-in provider that you did not add." With one it reads as before. "Sign-in and security" is the link in both. At 1440 and 768 the sentence breaks before "did not add.", and on the phone it takes three lines. Both read well.
- **Source:** `Sessions.tsx:187` reads `password_changed_at`, which the contract gives as null "when the account has no password". The result and the notice of issue #62 read the same field (`Events.tsx:48`), so the page and the callout cannot disagree. The script asserts the whole sentence.

### C6. Fixed

- **Seen:** `links/passkey-removed-one-*` and `links/passkey-removed-signed-out-*`, twelve stills.
- The callout ends with "Sessions shows where you are signed in.", with "Sessions" as the link, before and after "Sign out all other sessions". At 1440 and 768 it is the last of five lines beside the button, and after the press the last of four. On the phone the button stands under it.

### C7. Fixed

- **Seen:** `row-confirm-*`: the row of Safari is gone and the focus ring stands on "Sign out" of "An unknown browser", at 1440, 768 and 390 in both themes. `one-1440-*` and `one-768-*`: with no other row left, the ring stands on "Sign out all other sessions".
- **Source:** `Sessions.tsx:44` to `49`. The script presses with the key and asserts the focus three times: on the next row, on the primary button, and on the row before when the last row leaves (`account-sessions.mjs:104`, `:109` and `:180`).
- `one-390-*` shows no ring. See N6: that is how the still was taken.

### C8. All five captures are there

- **(a) A long address.** `ipv6-*` and `ipv6-expanded-*`. `2001:db8:85a3:1d3f:1319:8a2e:3a70:7348` takes two lines at 1440, "…8a2e:" and "3a70:7348", and three at 768, "2001:db8:85a3:", "1d3f:1319:8a2e:" and "3a70:7348". Every break follows a colon, and no group is cut. In the expansion on the phone the address is one line, from x 89 to 363 of 374.
- **(b) Signing out with other rows on screen.** `pending-*`, with three other rows. The primary button has its spinner and keeps its width. Every "Sign out" stays plain text, with no grey block. The script asserts that the three are enabled.
- **(c) The result of a removal with its link.** See C6.
- **(d) The toast after the dialog.** `restored-*`, at all three widths: "All other sessions are signed out. Sessions, in your account, says what to check next.", on two lines over the page, at the bottom.
- **(e) `links/sessions-*`.** Taken again. The header labels stand where they stand in the main run, at 1440, 768 and 390.

### N1 to N3. Fixed

- **N1.** `expanded-*`. The ring ends at 55 and the name starts at 60 on the phone, and at 103 and 108 at 768.
- **N2.** `empty-*`. One hairline at y 47 and the canvas from y 48, at 1440 and 768 in both themes. The phone shows one line as well.
- **N3.** `Sessions.tsx:86` and `:115`: the sentence has an `id`, and the button names it in `aria-describedby` while the error stands. The script asserts both.

## DESIGN 0.39

`bd48b7d` puts all seven corrections that review 1 proposed into section 15.40, and each agrees with the stills:

- The sketch reads "Just now" in the row of this browser, and the bullet of that row says so.
- "A long IPv6 address breaks only after a colon."
- When a row leaves, the columns keep their places, and the order of the focus is given: the next row that has "Sign out", else the one before, else "Sign out all other sessions".
- The failure of "Sign out all other sessions" stands on one line at the right edge below the header's hairline from 768 px up, and the title stays in place.
- Step 2 follows the account, with the whole sentence for an account without a password.
- The result of a removal ends with "Sessions shows where you are signed in.", also after the press.
- The 0.36 holds of section 15.40 are lifted: the note at its head, the toast after the dialog, the sentence for the administrator's own account, and the two rows of the copy table.

The changelog has its row for 0.39.

## Still open

### D1. Three sentences outside section 15.40 still say that the page is not built

- **Where:** `docs/design/DESIGN.md`.
  - Section 4.6, line 311: "**0.36.** The page is not built with issue #62. It is issue #69".
  - Section 15.17, line 1991: "**0.36.** The page is issue #69, and no page links to it before then."
  - Section 15.23, line 3226: "**0.36.** Until the page Sessions exists (issue #69), that person has the button "Sign out all other sessions" of section 15.31."
- **What:** 0.39 says at the head of section 15.40 that issue #69 adds the page. These three were written for the time before it, and the first two are false once this branch merges. Sign-in and security and People link to the page now (`links/passkey-removed-*`, `links/people-*`).
- **Fix:** take the three 0.36 sentences out. The 0.35 sentence before each stands as it is. Text only.

## Checked for regressions

- **The fixed columns at their narrowest.** A fixed column no longer grows with its content, so I looked for the widest value in the narrowest column.
  - **Phone.** "Last active" is 76 px wide and has 68 px for its text. "10 min ago" to "59 min ago" are 69.14 px wide. A `time` does not wrap (`Sessions.module.css:23` to `27`), so the value stays on one line and runs 1 px into the 4 px of padding of its own cell. The tag starts 10 px after it. Nothing shows. See N4.
  - **1024 px.** The sidebar is a rail below 1280 px (`Shell.tsx:154`), so the table is 968 px wide at its narrowest. "Expires" has 82.5 px for its text, and the widest date, "28 May 2027", is 83.7 px: one line, and 1 px into a padding of 12. "Signed in" has 169.6 px for at most 158.6.
  - **How:** the widths and the single lines come from Chromium in the sandbox, on a static page with the product's font and the rules of these cells. Its positions agree with the stills: "Last active" at 210 and the tag at 289. No still of the page itself shows a session that was active 10 to 59 minutes ago.
- **The other states.** `loading`, `error`, `offline`, `denied`, `empty` and the three `confirm` stills look as they did in review 1, at all three widths and in both themes. The result callout stands 16 px under the header and 16 px above the table.
- **320 px and 200% zoom.** Nothing scrolls sideways. See N5.
- **Dark.** No ground is near black. The failure line and the row's sentence are `#FFB264` on plum.
- **Sign-in and security, and People.** Unchanged but for the last sentence of the result of a removal.

## Notes, not conditions

### N4. The phone column for "Last active" is 1 px short of its widest value

`Sessions.module.css:121`. 5 rem in place of 4.75 rem holds "59 min ago" inside the text area. Nothing shows today, so this is for the next time the file is opened.

### N5. At 320 px "An unknown browser" takes three lines

`account-sessions-list-320-light.png` and `-dark`. It took two lines in review 1. The name has 72 px now, because the two last columns keep their widths and the chevron stands 4 px further from the name (N1). "An" stands alone on the first line. The other two names take two lines, as before, and every break is at a space. This is the price of C1 at the smallest width, and I would pay it.

### N6. `one-390-*` shows no focus ring

`account-sessions-one-390-light.png` and `-dark`. The capture takes all three widths from one page. Under 768 px the primary button is drawn in another place (`EndOthers.tsx:87`), so the button that had the focus is gone when the page is made narrow. On a phone the button is not drawn again, and it carries the same mark that the row looks for. No still shows the focus on it there, and the script asserts it at 1440 alone.

## Shared or older, not conditions of #69

P1 to P5 of review 1 stand as they were: the wide hyphen in "Sign-in", the line of 95 characters, the heavy disabled quiet button, the status line at 200% zoom, and the raw time in the tooltip. None belongs to this branch.

## Verdict

**Approved.** M1, C1 to C7 and the five captures of C8 are met, at 1440, 768 and 390, in light and in dark.

**Open:** D1, three sentences of DESIGN. It is text, it needs no capture, and I do not need to see it again. N4 to N6 are notes.
