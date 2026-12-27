# Visual review of the public pages

| | |
| --- | --- |
| Reviewer | Claude Fable 5.2, creative direction |
| Date | 2026-12-27 |
| Subject | The report page and the closed-link notices that Claude Opus 5.6 built in `backend/internal/publicpage`, running on the real server: 77 screenshots in [`screens/`](screens/) |
| Built from | [DESIGN.md](../DESIGN.md) 0.3, sections 15.20 and its last paragraph |
| Reviewed against | [DESIGN.md](../DESIGN.md) 0.4, sections 15.20 and 15.22, written together with this review |
| Feasibility | [Moderation feasibility review](opus-feasibility-moderation.md) |
| Verdict | **Not approved yet.** Four must-fix defects: [M1 to M4](#3-must-fix). Function, wording, states and the path without JavaScript are approved as captured |

The pages do what the contract asks. Every state exists, nothing typed is lost, the form works as a plain post, and the notices leak nothing. What blocks approval is brand and touch: the pages carry neither Parcel's type nor its logo artwork, three targets are too small on a phone, and the copy button moves the link beside it.

Findings marked "new in 0.4" were not defects against version 0.3. They are design decisions of this review, now in the contract.

GPT-6.3 Astra has not reviewed these pages.

## 1. What was looked at

**How it ran.** The server was built in the InstaBox sandbox `parcel-build` from the working tree of 27 Dec 2026, 12:00 UTC, and run with `PARCEL_PUBLIC_URL=http://storage.acme.dev`, `PARCEL_CONTENT_URL=http://files.acme.dev`, a throwaway PostgreSQL and filesystem storage. `PARCEL_CLAMAV_ADDR` pointed at a port nobody listens on, so a file in a public bucket stayed `pending` and its link answered `503`. The `403` notice came from a second build of the tree at 12:13 UTC with `PARCEL_PUBLIC_EXPOSURE=disabled`, after `content.go` gained that answer. The templates were the same files in both builds.

Chromium 154, headless, was driven by `playwright-core` 1.66.1 inside the sandbox, with both hosts mapped to the server by a resolver rule. All captures show the whole page.

| Width | Viewport | Notes |
| --- | --- | --- |
| Desktop | 1440 × 900 | Light and dark |
| Phone | 390 × 844 | Light and dark, touch, coarse pointer |
| Narrow | 320 × 640 | Light and dark, touch |
| 200% zoom | 720 × 450 at 2× | Light |

**Captures**, each as `name-width-theme.png`:

| State | Name | Widths |
| --- | --- | --- |
| Empty form | `report-empty` | 1440, 390, 320, and `zoom-report-empty-720` |
| Arrived with a link in the fragment | `report-prefilled` | 1440, 390 |
| Invalid, sent empty | `report-invalid` | 1440, 390, 320, and `zoom-report-invalid-720` |
| Child safety chosen | `report-child-safety` | 1440, 390 |
| Copyright chosen, and sent empty | `report-copyright`, `report-copyright-invalid` | 1440, 390 |
| Rate limited | `report-rate-limited` | 1440, 390 |
| Server could not take it | `report-error`, and `report-error-secure` with the copy control | 1440, 390 |
| No connection | `report-offline` | 1440, 390 |
| Receipt | `report-receipt`, and `report-receipt-secure`, `report-receipt-copied` with the copy button | 1440, 390 |
| JavaScript off | `report-nojs-empty`, `-copyright`, `-invalid`, `-receipt`, `-rate-limited` | 1440 light |
| Keyboard focus | `report-focus-field`, `report-focus-button` | 1440 light |
| Not available, `404` | `closed-link-404` | 1440, 390, 320, and `zoom-closed-link-404-720` |
| Being checked, `503` | `closed-link-503` | 1440, 390, 320, and `zoom-closed-link-503-720` |
| Sharing off, `403` | `closed-link-403` | 1440, 390, 320 |

**Fixtures are made up:** the account `mira@example.org`, one text file `tools/setup-guide.txt`, a bucket id from the documentation, and the reporter "Jonas Weber". No capture holds real abuse material or a description of it.

**Code was read** to settle what a still cannot show: `report.html`, `notice.html`, `page.html`, `page.css`, `report.js`, and the two handlers in `backend/internal/httpapi`. No template was edited.

**Measured in the running page**

| What | Result |
| --- | --- |
| Column | 560 px at 1440. 16 px gutters at 390 and 320 |
| Horizontal scrolling at 320 | None. The document is 320 px wide |
| Logo | 113 × 24 px, one colour |
| Heading | 32/40 at 700. Tagline 16/24 at 500, `text-secondary` |
| Field label | 12/16 at 500, `text-secondary`. Legend 15/20 at 700 |
| Text field, select | 32 px high at 1440. 44 px high with 16 px text on a coarse pointer |
| Send report | 128 × 40 px at 1440, 128 × 48 px on a phone |
| Checkbox | 16 px box. Its label row is 44 px high on a coarse pointer |
| Field border on white | `#897A87`, 4.0 to 1. Invalid: `#BC6957`, 4.0 to 1 |
| Unchecked box in dark | Border `#858585` on `#302333`, 4.0 to 1 |
| Focus ring | 2 px, 2 px away from the control |
| Entries of the error summary on a phone | Lines 16 px high, 24 px from one to the next |
| "Report another file" on a phone | 131 × 20 px |
| "Copy reference" | 154 × 40 px. About 88 px wide while it reads "Copied" |
| Page size | Report 54 KB, a notice 42 KB, sent without compression. The report page is 11 KB when compressed with gzip |

**Limits**

- Chromium only. Firefox and Safari were not tried.
- The sandbox has no brand fonts, so the fallback in the captures is DejaVu Sans. On a visitor's machine it is that machine's system font.
- The instance ran on plain HTTP. A browser allows copying only on HTTPS, so the copy controls were captured with the browser told to treat the origin as secure.
- The sending state lasts a moment and was not captured. S3 is from the stylesheet.
- The server error was made with an oversized form (`413`). A real `5xx` was not produced.
- S11 is from the response headers. Headless Chromium loads no favicon.
- No screen reader, no forced colours and no high contrast theme was checked. The keyboard was checked for focus on load, the focus ring and the first steps of the tab order only.
- The links that will lead here from the sign-in screen and from the download and share pages do not exist yet.

## 2. What is right

Approved as captured:

1. **States.** Empty, filled in, invalid, rate limited, error, no connection and receipt all exist and use the contract's sentences.
2. **Without JavaScript** the form is an ordinary post. The copyright group and the child safety line follow the chosen reason through the stylesheet alone. Errors come back with everything that was typed.
3. **Errors.** The summary is the first thing in the form and takes focus. Each entry links to its field. Each field shows the `danger` icon and its sentence, and the border changes.
4. **The link from another page** arrives in the field, the fragment is cleared from the address and focus is in Reason.
5. **Receipt.** The same for every report. Focus moves to its heading.
6. **Status has a shape.** Caution is a hexagon, danger a triangle, received a ticked circle, each with words.
7. **Dark** is the plum ground of the theme, not black. Light and dark follow the visitor's setting.
8. **Phone.** Fields are 44 px high with 16 px text, the two contact fields stack, and nothing scrolls sideways at 320 px. 200% zoom holds.
9. **The notices** are one heading in a column that lines up with the report page. The heading wraps into two balanced lines on a phone. `404` is the same page for every closed file.

## 3. Must-fix

### M1. The report page is set in the system font

- **Seen in:** every `report-*` capture.
- **Rule:** rule 9 and section 7.1. Headings are Archivo, text is Inter.
- **Cause:** the stylesheet names Archivo and Inter, and the page loads no font file, so every line falls back.
- **Fix:** load Archivo and Inter from the app's address as cached files, with `font-display: swap`. They are linked, not embedded, so the page does not grow. The policy then needs `font-src 'self'`.
- **Not asked for** on the closed-link notices. Section 15.22 gives them the system font in writing, because the content address loads nothing.
- Open decision 14 holds the question of how the files reach this page.

### M2. The logo is the one-colour artwork

- **Seen in:** every capture. `logo.svg` is a copy of `logo/horizontal/currentColor.svg`.
- **Rule:** section 3.1. Public pages show `primary.svg` in light themes and `reverse.svg` in dark ones. `currentColor.svg` is for places where the logo must follow the text colour, such as forced colours.
- **Effect:** Folio's gradient is the only brand colour these pages would carry besides the button. Without it a notice is a black word on white.
- **Fix:** put `primary.svg` and `reverse.svg` inline and switch them by the visitor's colour scheme. Keep `currentColor.svg` for forced colours. This applies to the report page and the three notices.

### M3. Three targets are under 44 px on a phone

- **Rule:** section 15.20, Accessibility. Every target is at least 44 px high on a coarse pointer.

| Target | Size | Seen in |
| --- | --- | --- |
| Each entry of the error summary | Lines 16 px high, 24 px apart | `report-invalid-390-*`, `report-copyright-invalid-390-*` |
| "Report another file" | 131 × 20 px | `report-receipt-390-*` |
| "Copy" beside the request id | One line of text | `report-error-secure-390-dark` |

- **Fix:** give each a height of 44 px on a coarse pointer. In the summary each entry becomes a block of that height.

### M4. "Copy reference" changes its width and moves the link beside it

- **Seen in:** `report-receipt-secure-1440-light` and `report-receipt-copied-1440-light`.
- **What happens:** the button is 154 px wide. While it reads "Copied" it is about 88 px wide, and "Report another file" slides left into the place where the button was. A second press can land on that link, which leaves the only page that shows the reference.
- **Also:** "Copied" is not announced. The script changes the button's text and nothing else.
- **Rule:** section 11.2, a copy control announces "Copied". Section 15.20 in 0.4, the button keeps its width.
- **Fix:** keep the width of the first label. Announce "Copied" through a status region.

## 4. Should-fix

| # | Finding | Seen in | Fix |
| --- | --- | --- | --- |
| S1 | Field labels are the quietest text of the form and the legend of the optional group is the loudest. Labels are 12 px in `text-secondary`, and "Your contact details (optional)" is 15 px bold. New in 0.4 | `report-empty-*` | Labels in `body` at 600, `text-primary`. Help and errors stay `caption` |
| S2 | On a phone the reference breaks in the middle, after `b3eb-` | `report-receipt-390-*` | Below `sm`, put each label above its value. Let one tap select the whole reference. On plain HTTP there is no copy button, so selecting is the only way |
| S3 | While the report is sent, the button only turns darker | `page.css`, `.primary[aria-disabled]` | The 16 px spinner before the label, as section 11.1 says |
| S4 | The unchecked box is the browser's own. In dark it is a neutral grey square on the plum ground | `report-empty-390-dark` | Draw it from tokens: `border-strong` on `bg-canvas`, radius `sm`, as section 11.2 says |
| S5 | When the description has an error, "Do not attach or link copies of illegal material." disappears with the help | `report-invalid-*` | Keep that sentence in every state |
| S6 | The rate limit names the time in the browser's 12-hour form: "at 12:07 PM". The receipt on the same page says "12:05 UTC" | `report-rate-limited-*` | 24-hour time, as in the contract's example |
| S7 | "This file is not available" stands alone on an empty page and reads like a page that failed to load. New in 0.4 | `closed-link-404-*` | Add "Check the link, or ask whoever sent it to you." It is the same for every case |
| S8 | "Try again in 5 seconds." gives nothing to press. New in 0.4. While no scanner answers, the page says 5 seconds for hours | `closed-link-503-*` | A plain "Try again" link to the same address. Let `Retry-After` grow while no scanner answers, so the sentence stays true |
| S9 | "Public sharing is turned off on this instance." A visitor does not know the word | `closed-link-403-*` | "Public sharing is turned off on this server." |
| S10 | A notice of one sentence weighs 42 KB and the report page 54 KB, sent without compression. 34 KB of each is the token blocks of seven themes | Response sizes | Send the light and dark values only, or compress the answer |
| S11 | The report page links no favicon, and its policy has no `img-src`, so the tab shows no Folio | Response headers | Link the app's favicon and allow `img-src 'self'` |
| S12 | After a `413` the form comes back empty | `report-error-*`: the tick is gone | With JavaScript, keep the form that was on the page. Only a broken client sends a form this large, so this is the least urgent |

## 5. Answers to the two questions of the feasibility review

Section 4 of the [feasibility review](opus-feasibility-moderation.md#4-required-changes-to-designmd) left two gaps to a designer.

1. **The system font.** The report page must carry Archivo and Inter, loaded from the app's address and not embedded (M1). The closed-link notices keep the system font. Section 15.22 writes that exception down.
2. **No link to `/report` on "This file is not available".** It stays that way, and section 15.22 says so for all three notices. A file that is not served gives a visitor nothing to report, and a link would be the first thing that differs between the cases.

## 6. What approval needs

1. M1 to M4 fixed, and the same captures taken again at 1440 and 390, light and dark.
2. The receipt and the server error captured on HTTPS, so the copy controls are seen without a browser flag.
3. One capture with forced colours and one in a high contrast theme.
4. A review by GPT-6.3 Astra.
