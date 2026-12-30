# Instance audit log, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #59, the audit log of the instance. Against `docs/design/DESIGN.md` 0.38, section 15.41. It follows `fable-instance-audit-review-1.md`.

Reviewed: branch `feat/instance-audit-web` at `5630fa6`. The captures are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-instance-audit-r1/`: 172 stills. I read the changes with `git diff 90b1e77 5630fa6`.

Scope, as the lead set it: the 20 findings of review 1 and the captures that F20 asked for. I looked for nothing else.

## Verdict

**APPROVE**, with one check before the merge (F21).

F1 to F19 are fixed, each as review 1 asked or closer to the brief. The captures of F20 are there, with one gap: at 768 and 390 the picture of a refused "Find account" shows no "Sign in again". I could not tell from the pictures and the source whether the page or the capture is at fault. So that one state at those two widths is not approved until its picture shows the dialog. Two small things are new and go to a follow-up.

| Kind | Count | Items |
| --- | --- | --- |
| Fixed | 19 | F1 to F19 |
| Captures added | 1 | F20, with the gap of F21 |
| Check before the merge | 1 | F21 |
| Follow-up nits, no condition | 2 | F22, F23 |
| Notes | 4 | N1 to N4 |

**What the verdict covers.** The interface at `5630fa6` against 0.38, from the captures, and from the source where no capture shows a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**What I did not check.** I did not run the app, the browser harness or `bun test` in this round. The count of requests for question 58 (f), the focus traces and the axe run are Astra's checks. I opened 67 of the 172 stills. The other 105 are the same states at the widths and themes I did not open.

## What was reviewed

| Pass | Files | How |
| --- | --- | --- |
| Full size | 41 stills: the five chips at 390, 320 and zoom, the linked rows with touch, the list at 1024, 1440 and 1536, and the details, errors, picker and found account, mostly at 768 light | One by one |
| Sheets | 26 stills on 8 sheets: dark at 1440, 768 and 390 for six states, and four phone stills in each theme | Built with ffmpeg in `parcel-web` |
| Measures | Contrast of the current row and of the later-page error in both themes. Row heights at 390 and 768 with touch, at 768 with a mouse, at 1024 and at 1440. The left edge of rows and day headings. The ground of three captures for F21 | ffmpeg and a script in `parcel-web` |
| Source | The diff of 16 files, and `Layers.tsx`, `Recent.tsx`, `capture.mjs` and `review.mjs` for F21 | Read at `5630fa6` |

## The findings of review 1

| Finding | State | Evidence |
| --- | --- | --- |
| F1. No room for the list in a short window | Fixed | `audit-five-390`, `audit-five-320`, `audit-five-zoom-200` and their `-scroll-` pairs: the filters, the chips and the line about reading scroll away with the rows, and the day heading stays under the header. The rule is `(height < 40rem)`, which is the brief's "less than 40 rem" |
| F2. A row with a link breaks its line | Fixed | Measured: rows with a link are 58 px at 390 with touch and at 768 with touch, as the rows beside them. At 1440 rows with a link and rows without start at the same pixel. `audit-linked-touch-390`, `audit-linked-touch-768`, `audit-events-1440` |
| F3. Two sentences joined with "to" | Fixed | `audit-policy-start-768-light.png`: "Reason" and "Sharing" stand as "Before:" and "After:". `audit-policy-admin-1440-light.png`: "Before: Turned on for this zone." and "After: None" |
| F4. The current row looks disabled | Fixed | Measured in `audit-detail-1440`: name and words 14.30:1 in light and 10.31:1 in dark, where they were 5.03:1 and 5.26:1. The time stays secondary at 5.60:1 and 6.69:1 |
| F5. "An unknown browser" for Parcel | Fixed | `audit-events-1536-light.png`: Parcel's five rows have no address and no browser. `audit-policy-start-768-light.png`: no "Address", "Browser" or "Client". Fixed once in `browserName`, for both callers |
| F6. Dates break in the middle | Fixed | `audit-read-filters-768-light.png`: "Events older than 26 Nov 2026," then "10:00:00 UTC". The rows of reads in `audit-found-1440-light.png` break after the comma as well |
| F7. "Show only" reads as text | Fixed | `audit-detail-1440` in both themes: semibold |
| F8. Every value is mono | Fixed | `audit-detail-1440-light.png`: "password", "authenticator app", "Safari on macOS" and the address of the account are text. IDs, "Address", "Client" and "Action" are mono. In a read, the name is text and the identifier is mono (`audit-read-named-768-light.png`) |
| F9. Straight apostrophes and quotation marks | Fixed | All six strings in the diff. Seen in `audit-organization-768-light.png`, `audit-suspension-768-light.png` and `audit-policy-start-768-light.png` |
| F10. The offline callout gives another time | Fixed | `audit-offline-768-light.png` and `audit-not-loaded-768-light.png`: "Connection lost. Reconnecting…" and no time |
| F11. The later-page error is a callout | Fixed | `audit-later-error-768-light.png` and `-1440-dark.png`: one line in the status line, with the request ID, its copy button and "Try again". Measured 11.86:1 in light and 8.35:1 in dark. On the phone it stands under the count (`audit-later-error-390-light.png`) |
| F12. Six cases of the words | Fixed | Seen: "password · first account, administrator of the instance" and "from a report · Other" in `audit-events-1440-light.png`, "none, not changed" in `audit-quota-768-light.png`. The other three are in the diff and in `instance.test.ts` |
| F13. "Filters" is a second heading | Fixed | `audit-read-filters-768`, `audit-read-named-768`, `audit-read-ids-768`, `audit-read-none-768`: a small label, its rows indented, "Page" outside |
| F14. Rows 8 px left of the day headings | Fixed | Measured at 768 with a mouse: rows and day heading start at the same pixel |
| F15. The found account as a wide button | Fixed | `audit-found-1440-light.png`, `audit-found-768-light.png` and the dark sheet: a chip |
| F16. "The events are not loaded." as body text | Fixed | `audit-not-loaded-768-light.png`: `title-3` |
| F17. The ring of the heading | Fixed | `audit-detail-1440` in both themes: no ring |
| F18. The list of "Action" at a fixed width | Fixed | `audit-picker-390-light.png`: the list is as wide as the field. At 1440 it is wider, as its rows need |
| F19. Two raw values | Fixed | "None to Without a hash check" in `audit-policy-start-768-light.png`. "about accounts" is in the diff and in `instance.test.ts` |
| F20. Captures to add | Added, but for F21 | 1024 in both themes with the details docked. Rows of Moderation, Organizations, a changed and a tested provider and Parcel's four changes. Details of a changed provider, of the policy by an administrator and by Parcel, of an event that an organization reads, and of reads with names, with IDs only and without a filter. The picker narrowed, and a `422` with its field |

## Check before the merge

### F21. A refused "Find account" at 768 and 390 shows no "Sign in again"

Captures: `audit-lookup-refused-768-light.png`, `audit-lookup-refused-768-dark.png`, `audit-lookup-refused-390-light.png`. `audit-lookup-refused-1440-light.png` is right: the dialog stands over the page, and the typed address stays in its field.

At 768 and 390 "Filters" is a sheet. The pictures show that sheet with the typed address and nothing else. Measured in `audit-lookup-refused-768-light.png`: the page beside the sheet is `#9c989e` and the sheet is `#ffffff`, the same as in `audit-picker-tab-768-light.png` and `audit-found-768-light.png`. So no second layer is painted there, above the sheet or under it.

What speaks for the page: the harness waits for the heading "Sign in again" before this capture, and right after it signs in through that dialog with a click at 768. Both layers are the same `Panel` with one `z-index`, so I expected the later one above.

I found no cause in `Layers.tsx`, `Recent.tsx` or `capture.mjs`, and I did not run the page. So I do not know which of the two is wrong.

Check: in `web/tests/admin/audit/review.mjs`, give that capture a `prepare`. It runs at each width and theme. `verify` in `capture.mjs` has the same test for "settings-changed".

```js
await snap(
  "lookup-refused",
  async () =>
    assert.ok(
      await role(p, "heading", "Sign in again").evaluate((el) => {
        const box = el.getBoundingClientRect();
        return el.contains(document.elementFromPoint(box.left + 2, box.top + 2));
      }),
    ),
  views,
);
```

- If it passes and the three pictures then show the dialog, the state is approved. It needs no further review from me.
- If it fails, the dialog is not visible above the sheet on a tablet and on a phone: an administrator presses "Find account" and sees nothing. That is a defect of the page, and it blocks the merge. I cannot name the fix before the cause is known.

## Follow-up nits

No condition. Both are small and neither is in a finding of review 1.

### F22. A separator with nothing before it

Captures: `audit-events-1440-light.png`, `audit-events-1024-light.png` and `audit-configuration-768-light.png` (the row "Moderation policy changed" has "· at the start of the server" in its fourth place). `audit-policy-start-768-light.png`, `audit-provider-1024-light.png` and `audit-suspension-768-light.png` (a line of the heading starts with "·").

Parcel's change of the policy has words after the label and no target, and `line()` puts " · " before the words in every case. It is the only action of the 45 with that shape. In the headings the break falls before the dot.

Fix, in `words()` of `words.ts`: `sentence = true;` in the branch of `moderation.policy_update` for `e.actor.type === "system"`. The row is then one line over both places, "Moderation policy changed · at the start of the server", as the three rows of Parcel beside it.

Fix, in `line()` of `Details.tsx`, so that no line starts with the dot:

```tsx
const qualifier = extra && (
  <>
    {"\u00a0· "}
    {visibleName(extra)}
  </>
);
```

and `{heading && target && "\u00a0· "}`. The same for " · " inside the strings of `words.ts`.

### F23. Parcel's rows are 4 px lower than the rows of people

Captures: `audit-linked-touch-768-light.png`, `audit-events-768-light.png`. Measured in the layout of two lines: 58 px for a row of a person, 54 px for a row of Parcel. At 1024 and 1440 every row of one line is 36 px.

The avatar is higher than Parcel's mark. This is not from this round: `Events.tsx` did not change, and review 1 missed it.

Fix, in `Activity.module.css`: `.actor { min-block-size: var(--pc-tile-size-sm); }`.

## Notes

- **N1. The open axe flag.** `aria-hidden-focus` while the list of "Action" is open. I see no design problem in it. `audit-picker-tab-768-light.png` shows the list closed and the ring on "Account" after Tab, and the harness asserts that the focused field is in no hidden region. It stays a note.
- **N2. Where Astra went another way than my text.** F1 uses `(height < 40rem)` for my `(max-height: 40rem)`. F2 adds half a step to the padding of the link. F5 is fixed in `browserName` and not at its two callers. F19 maps the value for `public_exposure_limit` only. All four are right.
- **N3. The header at 200% zoom.** In `audit-five-zoom-200-light.png` "As of" and "Load newest events" stand at 16 px and the body at 24 px. The diff of this round does not touch the header. It is outside this review.
- **N4. The tests.** `instance.test.ts` now asserts the cases of F3, F5, F6, F9, F12 and F19. I read them and did not run them.

## DESIGN.md

No change in this round. 0.38 holds. If F22 is taken, section 15.41 gets one sentence with it: words without a target follow the label as one sentence, and no line starts with " · ".

## Summary

APPROVE. F1 to F19 are fixed and the captures of F20 are there. Before the merge, Astra runs the check of F21 and takes the three pictures again. F22 and F23 go to a follow-up issue.
