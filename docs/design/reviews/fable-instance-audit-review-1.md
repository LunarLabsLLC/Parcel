# Instance audit log, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issue #59, the audit log of the instance. Against `docs/design/DESIGN.md` 0.37: section 15.41, with sections 7.3, 13, 15.16 and the capture list of 17.1.

Reviewed: branch `feat/instance-audit-web` at `90b1e77`, based on `a59f735`. The captures are in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, in `docs/design/reviews/screens/phase2-instance-audit/`: 180 stills and one film. I read the source with `git show 90b1e77`.

Decisions of the lead that this review takes as given: every extra that the brief marked as cuttable is kept, "Configuration" is the two single actions with the policy under Moderation, and the page names no age and has no export.

## Verdict

**CHANGES.**

The page is the brief. The list, the filters, the line about reading, the picker, the chips, every sentence and all 45 actions are there, in both themes, and nothing reaches the address. Three things stop the merge: the list has almost no room in a short window, a row with a link breaks its line on touch, and the details of a changed policy join two sentences with "to". The rest is small. Seven of the findings are places where the brief was open or wrong, and DESIGN.md 0.38 corrects them.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 3 | F1, F2, F3 |
| Should fix | 10 | F4 to F13 |
| Nits | 6 | F14 to F19 |
| Captures to add | 1 | F20 |
| Notes | 5 | N1 to N5 |

**What the verdict covers.** The interface at `90b1e77` against 0.37, from the captures, and from the source where no capture shows a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**What I did not check.** The count of requests for question 58 (f): that is Astra's check and I did not repeat it. I did not run the app, and I did not run the fixes below. They follow from the source.

## What was reviewed

29 states at 1440, 768 and 390 in light and dark, and the row at 1536, at 320 and at 200% zoom (720 by 450). No capture is at 1024 (F20).

| Pass | Files | How |
| --- | --- | --- |
| Tablet | 25 of the 29 states at 768 light, in full size | One by one. `end`, `filtered`, `load` and `recent-enter` on the dark sheets |
| Desktop | Six states at 1440 light and the row at 1536 light, in full size | One by one |
| Phone | 12 states at 390 light, and 320 and zoom light, in full size | Sheets of three, and the two variants one by one |
| Dark | All 29 states at 1440, 768 and 390 | One sheet for each state at two thirds, built with ffmpeg in `parcel-web`. The dark files of 1536, 320 and zoom were not opened |
| Measures | 31 samples of text and ground in `audit-detail-1440-*`, five enlarged crops | ffmpeg and a script in `parcel-web` |
| Words | The 77 events of the instance in `backend/internal/httpapi/testdata/instance-audit.txt` | Rendered through `words()` and `facts()` with `bun test` in `parcel-web`, and read against the tables |
| Film | `audit-1440-light.webm`, 10 s | A strip of two frames a second |
| Source | `web/src/admin/audit/`, `web/src/activity/`, `web/src/api/audit.ts`, `web/src/api/Feedback.tsx`, `web/src/admin/Admin.tsx`, `web/tests/admin/instance.mjs` | Read at `90b1e77` |

## Must fix

### F1. The list has no room in a short window

Captures: `audit-wide-zoom-200-light.png`, `audit-by-about-390-light.png` and `-dark.png`.

At 200% zoom the list is a strip of 96 px in a window of 450 px: one and a half rows, before any filter is set. On the phone with five chips it has two and a half to three rows. The list is its own scroller (`.scroll`: `flex: 1`, `min-height: 0`), and everything above it stays: the time, the button, "Filters", the chips at 44 px each and the four lines about reading. Each row of chips takes 56 px more from the list. The brief asked for each of these parts and never said what scrolls. That is the brief's fault, and 0.38 says it.

Fix: on a phone and in a window less than 40 rem high the page scrolls as one.

```css
@media (max-width: 47.9375rem), (max-height: 40rem) {
  .list.list {
    flex: none;
    overflow: visible;
  }
}
```

In `Audit.module.css`, with `s.list` on both `.scroll` containers of `Audit.tsx` (the rows and the skeleton). `a.body` already has `overflow: auto`, so it becomes the scroller, the day headings stay sticky in it, and the status line ends the list. `log.position` is then read from and restored to `a.body` where the list does not scroll.

### F2. A row with a link breaks its line

Captures: `audit-events-390-light.png`, `audit-events-768-light.png`, `audit-events-1440-light.png`, first row ("Added sign-in provider", "Keycloak").

| Width | Row with a link | Other rows | The target against the words |
| --- | --- | --- | --- |
| 390, touch | 80 px | 58 px | 12 px lower |
| 768, mouse | 64 px | 58 px | 3 px lower |
| 1440 | 1 px to the left of every other row | | level |

Every row of a case and of a saved provider has a link: 13 of the 45 actions. The link is an `inline-grid` box of 24 px, and of 44 px on touch, in a line of 20 px. The words are aligned to the top of the cell and the link to its middle. The 1 px comes from the row being a `div` without the border of a button.

Fix, in `Activity.module.css`:

```css
.linked a {
  position: relative;
  color: inherit;
  padding-block: calc((var(--pc-control-sm) - 1lh) / 2);
}
.linked .event {
  align-items: center;
  gap: var(--pc-space-2);
  border: var(--pc-border-hairline) solid transparent;
  border-block-end-color: var(--pc-border-subtle);
}
```

Delete `display`, `align-items`, `min-block-size`, `max-inline-size` and `vertical-align` of `.linked a`, and its `@media (pointer: coarse)` block: `--pc-control-sm` is 2.75 rem on touch already. Padding on an inline box makes the target larger and leaves the line as it is.

### F3. A changed policy joins two sentences with "to"

No capture. From the fixtures, rendered:

- "Reason: PARCEL_CLOUDFLARE_ATTESTATION is forbidden, so nobody can attest on this instance. An earlier attestation opens nothing and can be withdrawn. to PARCEL_CLOUDFLARE_ATTESTATION is permitted."
- "Sharing: No scanner compares files with known hashes. Set PARCEL_HASH_LIST_FILE. ClamAV does not count. to public_exposure is allowed, so files are shared without a check against known hashes."
- "Attestation: Turned on for this zone. to None"

The brief gave "Keycloak to Company" for every value. It did not see that some values are sentences. 0.38 corrects it.

Fix, in `changes()` of `facts.ts`:

```ts
const from = value(key, before[key]);
const to = value(key, after[key]);
const sentence = [before[key], after[key]].some((item) => item && typeof item === "object" && !Array.isArray(item));
fields[names[key] ?? key] = sentence ? "Before: " + from + "\nAfter: " + to : from + " to " + to;
```

`.facts` has `white-space: pre-wrap`, as the two lists of endpoints use.

## Should fix

### F4. The current row looks disabled

Captures: `audit-detail-1440-light.png`, `audit-detail-1440-dark.png`, `audit-read-filters-1440-light.png`.

| | Name and words | Time and address | Rows beside it |
| --- | --- | --- | --- |
| Light | 5.03:1 | 5.60:1 | 16.63:1 |
| Dark | 5.26:1 | 6.69:1 | 14.38:1 |

It passes 4.5:1. But the row that is being read is the faintest on the page, and its name is fainter than its time. The rule of Activity sets `color: var(--pc-accent-text)`, which is a brand colour in an organization and mid ink here. The brief named the ground and not the text. 0.38 does.

Fix, in `Activity.module.css`:

```css
.event.event[data-instance][aria-current="true"],
.hit[aria-current="true"] + .event[data-instance] {
  color: var(--pc-text-primary);
}
```

### F5. Parcel's events have "An unknown browser"

From the source. No capture has Parcel's row at 1536 or Parcel's details. `user_agent` is an empty string where Parcel wrote the event by itself, and `browserName("")` answers "An unknown browser". The log then states a client that never was.

Fix: `browser: e.user_agent ? browserName(e.user_agent) : ""` in `Audit.tsx`, and `Browser: event.user_agent ? browserName(event.user_agent) : undefined` in `Details.tsx`.

### F6. Dates break in the middle

Captures: `audit-read-filters-1440-light.png` ("older than 26 Nov" / "2026, 10:00:00 UTC"), `audit-wide-1536-light.png`, `audit-wide-320-light.png`.

The brief says that a time never breaks inside itself. At 320 a whole date with its time does not fit the column, so 0.38 lets it break after the comma and nowhere else.

Fix, in `words.ts`: `date(value).replaceAll(" ", "\u00a0") + ", " + iso(value).slice(11, 19) + "\u00a0UTC"`.

### F7. "Show only" and "Apply these filters" read as text

Captures: `audit-detail-768-light.png`, `audit-read-filters-768-light.png`, sheet `phone-light-02`.

They are quiet buttons without the weight of a label: indented lines of plain text in a column of facts. Fix: delete `font: var(--pc-text-small);` from `.show.show` in `Audit.module.css`. The button has that size already, with its semibold.

### F8. Every value in the details is mono

Captures: `audit-detail-768-light.png` ("password", "authenticator app", "Safari on macOS"), and the sentences of F3.

The brief keeps `code-small` for what was sent. Here the interface's own words are mono too, so nothing tells a word of Parcel from a value of the server.

Fix, in `render` of `Details.tsx`: plain `<span className="grow">` for every key, and `<code>` only for "Actor ID", "Target ID", "Creator ID", "Provider ID", "Issuer", "Client ID", "Report reference", "Accounts enabled", "Address", "Client", "Request ID", "Action" and "Event ID", for "Target" where `words(event).mono`, and for "Added" and "Removed" of `attachments.endpoints_update`. In `Read`, the words are plain and the identifier or the ID after " · " is `<code>`.

### F9. Straight apostrophes and quotation marks

Section 7.3, from 0.18. Six strings:

| File | Now | Fix |
| --- | --- | --- |
| `Audit.tsx` | `organization's own log` | `organization’s` |
| `Details.tsx` | `the server's configuration` | `server’s` |
| `facts.ts` | `Owners' accounts disabled` | `Owners’` |
| `facts.ts` | `as "…", by "Instance operator".` | `“…”`, `“Instance operator”` |
| `words.ts` | `Cloudflare's CSAM Scanning Tool` | `Cloudflare’s` |
| `words.ts` | `owners' accounts disabled` | `owners’` |

`instance.test.ts` expects the fourth with its straight marks, at line 90.

### F10. The offline callout gives another time

Captures: `audit-offline-768-light.png` ("As of 14:56:53 UTC" beside "Showing data from 14:57"), `audit-not-loaded-768-light.png` ("Showing data from 15:01" above "The events are not loaded.").

`Offline` takes its time from the other requests of the app, in local time. On this page it is not the time of the list, and it shows where no list is loaded.

Fix: `Offline` gets a prop that leaves out "Showing data from", and `Admin.tsx` sets it for `/admin/audit`. The callout reads "Connection lost. Reconnecting…".

### F11. The error of a later page is a callout in the status line

Captures: `audit-later-error-1440-light.png`, `audit-later-error-768-light.png`.

The status area grows from 36 px to 120 px and takes three rows from the list. The brief says "in the status line".

Fix, in `Audit.tsx`: for `failed === "older"` render one line in `.status` in place of `Failure`: "Older events did not load." in `danger-text`, the request ID in `<code>` with `Copy`, and `<Button variant="quiet" size="sm">Try again</Button>`. On the phone it stands under the count, with the button at full width. A `422` and a `429` keep `Failure`.

### F12. Six cases of the words

Capture for the first: `audit-events-1440-light.png`, third row. The others are from the fixtures and the source. The brief was open on the last four, and 0.38 has them.

| Action | Now | Fix |
| --- | --- | --- |
| `account.register`, first account | "password, first account, administrator of the instance" | "password · first account, administrator of the instance" |
| `moderation.case_open` | "from a report, Other" | "from a report · Other" |
| `identity_provider.delete`, no account | "0 accounts were connected" | "no account was connected" |
| `organization.recount`, stopped, none wrong | "stopped after 6 buckets, 0 was wrong" | "stopped after 6 buckets, none was wrong" |
| `account.two_step_reset`, nothing removed | the row ends "· Nothing" | "nothing was set up" |
| `organization.quota_update`, one kind the same | "Object quota: none to none" | "Object quota: none, not changed" |

### F13. "Filters" of a read is a second heading

Captures: `audit-read-filters-768-light.png`, `audit-read-filters-1440-light.png`.

"Filters" has the size of the event's own heading, and "Page", "Address" and all that follows read as filters. The pane has two rows named "Action" at one level.

Fix, in `Read` of `Details.tsx`: `<small>Filters</small>` in place of the `h3`, the rows of the filters in a `div` with `padding-inline-start: var(--pc-space-4)`, and "Page" outside it.

## Nits

- **F14. Rows stand 8 px left of the day headings** in a list narrower than 45 rem with a mouse (`audit-events-768-light.png`: rows at 72, headings at 80; the skeleton is at 80 too). Activity has it as well. Fix: `padding-inline: var(--pc-gutter)` in the `45rem` rule of `.event.event`.
- **F15. The found account is a wide outlined button with its text in the middle** (`audit-account-found-1440-light.png`). It reads as an empty field. Fix: give it the props of a chip (`variant="quiet" size="sm"`) inside `<div className={"row wrap " + s.chips}>`.
- **F16. "The events are not loaded." is body text**, and "No events match these filters." beside it is `title-3` (`audit-not-loaded-768-light.png`). Fix: `<h3>`.
- **F17. The focus ring of the heading touches its text and the edge of the pane** (`audit-detail-1440-light.png`). A heading that a script focused is no control. Fix: `outline: none` on that `h3`.
- **F18. The list of "Action" is 295 px wide at every width**: 61 px narrower than its field on the phone (sheet `phone-light-08`) and wider than it at 1440 (`audit-picker-1440-dark.png`). Fix: the width of the field as its least.
- **F19. Two raw values.** "Public sharing limit: None to allowed": use `values[item] ?? String(item)` in `value()`. A read with a type and no ID, which only the API can send, says "about account".

## Captures to add

### F20. What section 17.1 asks for and the folder does not have

- **1024**, light and dark: the list, and the details docked with rows of two lines.
- **Rows of each table under "Words".** The folder shows sign-ins, new accounts, look-ups, one provider, two defaults and the reads. No row of Moderation, of Organizations, of a changed or tested provider, or of Parcel's change of the policy.
- **Details** of a changed provider, of a changed policy by an administrator and by Parcel, of an event that an organization also reads, of a read with every filter with a name beside an ID and without one, and of a read without a filter.
- The picker narrowed by typing, "Find account" refused, and a `422` with fields.
- After the fixes: F1 at 390, 320 and zoom with five chips, F2 at 768 and 390 with touch, F4 in both themes.

## Notes

- **N1.** The 768 captures have a mouse. A tablet with touch gets controls of 44 px and a gutter of 16 px, and no capture shows it. This is the harness of every review so far.
- **N2.** The two date fields show "mm/dd/yyyy, --:-- --" beside "(UTC)". They are the browser's own control in the locale of the capture, as in Activity.
- **N3.** `127.0.0.1` is the address of the capture browser on the real server. Seeded rows use the documentation ranges.
- **N4.** `422` and `429` come from patched answers. The page cannot produce them by itself.
- **N5.** The film shows no slide at two frames a second. Finer motion I did not judge.

## What holds

- **The address.** No filter, cursor or open event is written to it or read from it. `Admin.tsx` drops a query before the first request, the phone's details use the state of the history, and no link to `/admin/audit` carries a filter. The harness asserts the path, the query and the fragment after each counted read, and the first request of a link with `?action=…&project_id=…&cursor=…` is `limit=100` alone.
- **The words.** All 45 actions have their label, and all match the tables except the cases of F12. The picker has the six headings, the eight rows for groups in the order of the brief, "Sign-ins" in second place and not twice, and "Configuration" as the two single actions.
- **The copy.** The line about reading, the hint under "Account", the five blank and end sentences, the two error sentences, the sentence of Parcel's own changes and the sentence of what an organization reads are word for word.
- **Contrast.** `text-secondary` is 6.51:1 on the page in light and 9.33:1 in dark. Day headings are 15.43:1 and 16.11:1. The dark theme is layered aubergine, not black.
- **States.** Opening, applying, newest, older, empty, no results, end, both errors, `422`, `429`, offline, not loaded, sign in again on entering and over the rows, session ended and permission are there at three widths in both themes.
- **The grid.** The new CSS spaces with the tokens of the 4 px scale. Its only literals are the 44 px of a target and the widths of the columns in rem. On the phone the chips, the buttons and the choice of two are 44 px high.
- **No tone and no rank.** No row has a colour or an icon for its action.

## DESIGN.md

0.38 is on the branch `docs/instance-audit-design-corrections`, from `docs/instance-audit-design`, as commit `c128018`. It is not pushed. It changes section 15.41, one sentence of 17.1 and the change log:

- One scroll on a phone and in a window less than 40 rem high (F1).
- A linked target shares the line of the words, and rows keep the gutter (F2, F14).
- A change of a sentence stands as "Before" and "After" (F3).
- The current row keeps the colours of its text (F4).
- No browser without `user_agent` (F5).
- A date with its time breaks only after the comma (F6).
- Words are text and `code-small` is for what a person copies; quiet buttons keep their weight (F7, F8).
- The offline callout without its time, and the error of a later page as one line (F10, F11).
- The cases of none, and " · " before "first account" and before a category (F12).
- "Filters" of a read as a label with its rows indented (F13).

## Summary

CHANGES, for F1, F2 and F3. F4 to F13 should come in the same pass: each is a few lines. Then a delta review needs the captures of F20 and nothing else.
