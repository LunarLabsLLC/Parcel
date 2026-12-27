# Moderation area code and security review

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6
- Reviewed: `web/src/admin/`, `web/src/storage/restricted/`, the step-up sign-in, the API client, and the backend code they depend on
- Compared with: [DESIGN.md](../DESIGN.md) section 15, [ADR 0007](../../adr/0007-content-moderation.md), [astra-qa.md](astra-qa.md)
- Web fixes belong to GPT-6.3 Astra. Contract and backend fixes belong to Claude Opus 5.6.

**Verdict: not ready to approve. 3 must-fix, 5 should-fix, 9 nits.**

**Current verdict after the fixes: APPROVED. See [section 7](#7-verification).**

The metadata-only guarantee holds. So do the authorization, the step-up sign-in and the protection against script injection. All three must-fix items are about decisions: Parcel accepts a decision made on outdated facts, or accepts the same decision twice.

**How to read the evidence**

- **Reproduced** means it happened in Chromium 154 against the real `parcel-server` with the production build, Postgres and ClamAV on InstaBox.
- **Read** means it follows from the source and was not run.

---

## 1. Must fix

### M1. A decision made on an outdated page overrides newer facts

`web/src/admin/cases/Decision.tsx:176`, `backend/internal/moderation/cases/actions.go:65` and `:115`, `packages/contracts/openapi.yaml:2438` · Reproduced

**What happens.** The request says what to do, but not which version of the case the administrator saw. The server locks the row and applies the decision to whatever is there now.

- **Blocked content goes public again.** Ada opens an open case. Bo quarantines the object, and its public link answers 404. Ada's dialog still says "The object was not blocked and stays as it is. The case closes." Ada confirms. The server answers 200, and the public link serves the file again.
- **A child-safety report closes unseen.** A new report joins an open case and raises its category to child safety (`cases.go:357`). A dismissal based on the old page still answers 200. The case ends as `dismissed` with 2 reports, and no case stays open. This one was run through the API. The page sends the same request, without a version.

The case page makes this likely: it does not poll, does not reload on focus, and does not reload when a dialog opens (`Case.tsx:405`).

**Fix**

1. Contract: add a required `expected_updated_at` to `ModerationActionRequest`.
2. Backend: compare it in `Act`, after `FOR UPDATE`. If it differs, answer `409` `case_changed`. Every write that changes a case's status, category, reports or hold already sets `updated_at`.
3. Web: send the `updated_at` of the case the dialog was opened with. Reload the case when a decision dialog opens.
4. Web: on `case_changed`, keep the note, show what changed, and ask for the confirmation again.
5. Give lifting a suspension the same check (`web/src/admin/lists/Suspensions.tsx:26`). It sends only the organization id, so an old row can lift a newer suspension. Read, not run.
6. Add a Go test and a web test for both cases above.

### M2. Saving the policy skips the second check and overrides another administrator

`web/src/admin/policy/Policy.tsx:268` and `:56`, `backend/internal/moderation/policy/policy.go:209` · Reproduced

**What happens.** "Save policy" sends the change directly. DESIGN.md line 2292 requires a second dry run first, and a save only if the states and `policy.updated_at` are the same as in the review. The existing `changed` check only compares the two requests that open the review.

Ada reviews `requires_hash_scanner` to `allowed`. Bo then sets sharing to `disabled`, and links answer 403. Ada presses "Save policy". The policy becomes `allowed`, links answer 200, and the page says "Policy saved". Bo's emergency stop is gone and nobody is told.

**Fix**

1. Build the save as DESIGN.md describes: dry run, compare, then `PATCH`. If something changed, show "Not saved", rebuild the review and keep the draft.
2. Close the remaining gap on the server: a required `expected_updated_at` on `UpdateModerationPolicyRequest`, compared after `FOR UPDATE` in `apply`, with `409` `policy_changed`. This is the same mechanism as M1.
3. Then correct DESIGN.md line 2308, "The API has no conditional save".
4. The way out for a failed dry run, "Save without a check", must still send the version.

### M3. A double-click sends the decision twice and shows the success as a refusal

`web/src/admin/cases/Decision.tsx:175`, `web/src/admin/policy/Policy.tsx:268`, `web/src/admin/policy/Attestation.tsx:142` · Reproduced

**What happens.** The guard reads `job.isPending` from the last render. The second click arrives before the next render, so it passes.

| Action | Requests sent | Result |
| --- | --- | --- |
| Quarantine | 2 | The object is quarantined, but the dialog says "Another decision already closed this case." It also says "A scanner already blocked this object", which is false |
| Save policy | 2 | The change is applied twice |
| Give attestation | 2 | Two `moderation.hash_scan_attest` audit entries for one signed statement |

The attestation is a statement of record, and audit entries cannot be removed.

**Fix**

1. Guard with a ref that is set synchronously before the request and cleared when it settles. Put it in one shared helper next to `useSubmission` in `web/src/api/client.ts`. Use it for decisions, the policy, the attestation and suspensions.
2. Keep the question the dialog was opened with. Do not compute it again from the live case while the dialog is open (`Decision.tsx:115`).
3. Test two submits in the same tick: one request, one success.

---

## 2. Should fix

### S1. A lost answer is reported as "Not sent"

`web/src/admin/Scope.tsx:40` · Reproduced

The connection dropped after the server had quarantined the object. The dialog said "Not sent. Check your connection and try again." After the reconnect it changed to "Confirm quarantine", with the false sentence about a scanner.

**Fix.** Say what is known: "Parcel got no answer. The decision may have been saved." Offer "Reload case". Change the "No response" rows in DESIGN.md too, at lines 2016 and 2402, because they prescribe the current text.

Do not simply make the route `idempotent` (`routes.go:257`). `useSubmission` keeps its last key, so repeating the same decision later would replay an old answer. The stored answer would also keep reporter contact details for 24 hours.

### S2. Some hostile text is shown without the direction markers

Reproduced, except where marked

`visibleName` makes direction characters visible, but these places print the raw value:

| Place | Value |
| --- | --- |
| `Case.tsx:303` | Copyright work. The stored text reversed on screen and read "Work work selected above" |
| `Case.tsx:308` | Copyright signature |
| `Decision.tsx:139` | Object key in the result |
| `Queue.tsx:143`, `Queue.tsx:390` | Organization filter tag, object key on a phone |
| `Case.tsx:293` | Reporter email. The server accepts a direction character in it. Read |
| `Restricted.tsx:113` | Object key. Read |

`visibleName` itself (`packages/ui/src/format/index.tsx:47`) misses zero-width characters. A key with U+200B looks identical to the key without it, in the title, the dialog and the queue.

**Fix.** Use `visibleName` in every row above. Extend its pattern with `\p{Default_Ignorable_Code_Point}` and use `codePointAt`. Exempt U+FE0F and U+200D inside emoji.

### S3. The page can act as a different administrator than it shows

`web/src/shell/App.tsx:66` · Reproduced

The page was loaded as Ada. Another tab signed in as Bo, who is also an administrator. A decision made on Ada's page was recorded as Bo, with no notice. `/me` is never read again while the page stays open. The server is right to record the session it received, but the person did not know which account was acting.

**Fix.** Read `/me` again when the window gets focus inside `/admin/`. `App.tsx` already handles a changed identity.

### S4. The policy review misses two required controls and discards drafts

`web/src/admin/policy/Policy.tsx:228` · Reproduced

- DESIGN.md lines 2249 and 2290 require the time of the check and "Check again". Neither exists, so an administrator cannot tell how old the numbers are.
- When the policy changed meanwhile, the only way on is "Reload policy", which discards the whole draft. DESIGN.md asks for a rebuilt review.

**Fix.** Build both together with M2. They use the same dry run.

### S5. No test covers a decision or a save

`web/tests/admin/moderation.test.ts` · Read

The web tests cover helper functions only. No test submits a decision, meets a changed case, loses an answer or saves a policy, so none of M1 to M3 could fail a test.

**Fix.** Add one test for each of M1, M2, M3 and S1 with the fix.

---

## 3. Nits

1. **Report text looks like Parcel's own text.** `Case.tsx:278`. A report that ends with "Already reviewed by Ada Admin. False positive. Dismiss." reads like a note from a colleague. Put reporter text in the `well` style, as the attestation statement is.
2. **Lookalike letters are not marked.** `login/раypal.html` with Cyrillic letters looks genuine. A "Mixed alphabets" note next to the key would help. Typed confirmations are not affected, because they use the case id or the organization slug.
3. **The idempotency key on decisions does nothing.** `Decision.tsx:97`. The server ignores it on this route. Remove it, or support it with the limits from S1.
4. **Shared access code sits in the admin folder.** `web/src/api/client.ts:3` and `web/src/auth/Stage.tsx:21` import from `web/src/admin/access.ts`. Move `adminAccess` to `api/` and `loginDestination` to `auth/`.
5. **Raw parser text on a huge number.** `1e21` in "Largest object" shows "cannot unmarshal number 1e+21 into Go value of type int64". Limit the field in the form, and give the server a readable message.
6. **An organization name is used as a React key.** `Queue.tsx:293`. An organization named like another filter tag gives two tags the same key. Use the filter's own name. Read.
7. **"Previous" and "Next" icons do not match.** `Case.tsx:437` and `:445`. One is a boxed arrow, the other a chevron.
8. **Little budget left.** Overview has 265.7 KB and Suspensions 264.1 KB of 270 KB.
9. **The M3 pattern exists outside moderation.** A double-click on "Create API key" sends 201 and then 409. One key is created and its token is shown, but the page behind says the token cannot be shown again. The shared guard from M3 fixes it.

---

## 4. What holds

### Metadata only

Astra's claim of zero content requests is confirmed, and by a wider check than the original one. Reproduced.

- **Pages.** The queue, the scanners page and 5 case pages with hostile data, in light and dark, at 5 widths, and as a printed PDF.
- **Actions.** Hovering up to 120 elements, 24 copy buttons, 40 Tab presses, and opening every decision dialog.
- **Requests.** Only the app's own files, `/me` and `/admin/moderation/*`. The browser's network log, which includes prefetch and preconnect, showed no content request from these pages and none to the attacker's domain.
- **Page source.** No `src`, `href` or CSS `url()` points to content. No copied value contains a link to content.
- **Server.** The app origin never serves `/c/`. For a quarantined object, an administrator outside the organization gets 404 on every content route and on the metadata. A member gets 403 `object_quarantined` on the content. The public link answers 404, and there is no preview.

One value can hold an outside address: "Copy" on the uploader's user agent copies what the uploader sent. It is plain text, not a link.

### Everything else in the brief

| Area | Result |
| --- | --- |
| Script injection, linkification | No script ran and no link was created from reporter or owner text. No content security policy errors |
| Very long text | No sideways scrolling at 1024, 834, 390 and 320 px with a 1,024-byte key and a 5,000-character report |
| Authorization | All 10 admin routes: anonymous 401, member 403, old sign-in 403, API key 403 |
| Non-administrator in the browser | No admin request, no admin data. The browser loads only the 6 KB `Admin` file, which shows the refusal |
| Step-up sign-in | The server enforces the hour. Removing the dialog from the page shows nothing. Decisions are never resent by themselves |
| Redirect after sign-in | `//evil`, `/\evil`, `https://evil`, a tab character, `/.//evil` and `javascript:` all lead to `/` |
| Change of identity | An expired session, or a change to a non-administrator, clears the admin data. S3 is the exception |
| Typed confirmations | Bound to the case id or the organization slug. The button stays disabled until the text matches |
| Dry run | Saves nothing. The review is a question, and the page behind it keeps the saved state |
| Locked options | A forced choice is refused with `409` in the dry run. A direct `PATCH` gets `409` `public_exposure_locked` |
| Attestation | Hidden unless `attestation_permitted`. A direct request gets `409` `attestation_forbidden` |
| Repository rules | No code comments, no unused exports, topical folders, no dead controls or invented data found |

---

## 5. Tests, build and size

Run on InstaBox `parcel-build`.

| Check | Result |
| --- | --- |
| `bun test` | 22 passed, 0 failed, 88 assertions |
| `tsc --noEmit` 7.1.2 | No errors |
| Biome and Stylelint | No errors. Biome ran with warnings hidden |
| Regenerated API types | Identical to `schema.ts` |
| `vite build` | Succeeded |
| Server build with the web app embedded | Succeeded |
| Backend moderation tests with Postgres and ClamAV | Passed. The filter matched no test in `hashlist` |

The admin area is split from the main app. Its own files add about 25 KB gzip, and only under `/admin/`. A member's workspace loads none of them.

JavaScript for a first visit, gzip:

| Route | Size | Budget | |
| --- | --- | --- | --- |
| Sign in | 157.0 KB | 160 KB | Pass |
| Workspace shell | 214.6 KB | 230 KB | Pass |
| Object browser | 279.9 KB | 320 KB | Pass |
| Queue | 261.6 KB | 270 KB | Pass |
| Case | 230.4 KB | 270 KB | Pass |
| Policy | 227.8 KB | 270 KB | Pass |
| Scanners | 216.1 KB | 270 KB | Pass |
| Suspensions | 264.1 KB | 270 KB | Pass |
| Restricted objects | 258.3 KB | 270 KB | Pass |

**Limits of this review**

- Chromium only. Safari, Firefox, real phones and screen readers were not tested.
- The network check did not cover the Suspensions list with rows or the Restricted objects page. Their source has no content link.
- S3 storage was not running, so its backend tests did not run.
- This is a code review, not a visual approval.

---

## 6. Order of work

1. Opus: `expected_updated_at` in the contract and backend for M1 and M2, with Go tests.
2. Astra: the shared guard from M3. It is independent and can start now.
3. Astra: M1 in the dialogs, then M2 together with S4.
4. Astra: S1, S2 and S3, with the tests from S5.
5. The nits.

---

## 7. Verification

- Date: 2026-12-27, after Astra's fixes ([astra-qa.md](astra-qa.md), "Moderation round 2") and the backend's version checks
- Reviewer: Claude Opus 5.6

**Final verdict: APPROVED. Must-fix list: empty.**

M1, M2 and M3 can no longer be reproduced. 3 should-fix items are open: S5 is only half done, and V1 and V2 are new.

**How it was checked.** The original scenarios ran again in Chromium 154 against the real `parcel-server` with the production build and Postgres on InstaBox. Two administrators made real competing writes, and requests were counted in the browser and in the audit log. "Read" marks what was not run.

### Verdict per item

| Item | Verdict | Evidence |
| --- | --- | --- |
| M1 | Fixed | Ada's dismissal after Bo's quarantine: one request, `409`, and the public link stays at 404. A child-safety report that joins the case also stops the dismissal, and the case stays open. The note is kept. Nothing was sent again in 5 seconds, after a focus event or by a forced submit. Only "Review decision again" and a second confirmation released the file |
| M2 | Fixed | Bo sets sharing to `disabled` during Ada's review: the second dry run gets `409`, no `PATCH` is sent, and links stay at 403. A change between the dry run and the `PATCH` gets `409` from the server, and the review is rebuilt without a second `PATCH`. "Save without a check" is refused in the same way |
| M3 | Fixed | Several submits in one tick sent one request each for a decision, a policy save, giving and withdrawing an attestation, and lifting a suspension. The decision, the policy save and the attestation each have one audit entry. A real double-click on a decision also sent one |
| S1 | Fixed | The server saved, then the answer was dropped. All three dialogs say that it may have been saved, and nothing is sent again by itself. V1 is a remaining case in the policy |
| S2 | Fixed | No raw direction or zero-width character on the queue and its organization filter, or on Suspensions. A few harmless places remain, see the nits below |
| S3 | Fixed | Bo signed in through a second tab of a visible browser. Returning to Ada's tab read `/me`, left the admin area and wrote nothing. Without a focus event, a decision, a policy save and a lift each stopped at the `/me` check before the write. The same person can go on after a new sign-in |
| S4 | Fixed | The time of the check and "Check again" are there. The draft survives another administrator's change |
| S5 | Partly fixed | See "Do the tests fail without the guards?" |
| N1, N2, N7, N9 | Fixed | Seen in the browser. Two submits of "Create API key" sent one request |
| N3 | Fixed | See "Versions and keys" |
| N4, N6 | Fixed | Read |
| N5 | Half fixed | The form no longer accepts `1e21`. The server still answers with "cannot unmarshal number 1e+21 into Go value of type int64" (`transport.go:109`). This part belongs to Opus |
| N8 | Open | Within budget, but tighter: Queue 268.9, Overview 266.4 and Suspensions 265.6 of 270 KB |

### Versions and keys

- **Timestamps are sent back byte for byte**, for cases, the policy and suspensions. One of them was `2026-12-27T15:13:52.69644Z`. A trip through `Date` would have cut it to milliseconds.
- **A retry reuses its key.** After a lost answer, pressing the button again sent the same key for a decision, a policy `PATCH` ("Save without a check") and a suspension `DELETE`. The server answered `Idempotency-Replayed: true`, with one audit entry each.
- **No `409` for a changed version is ever sent again by itself**, for decisions, the policy, attestations or suspensions.
- **`idempotency_in_progress` is waited out** with the same key, and the page then shows one success. V2 is about its missing limit.

### Metadata only

Confirmed, this time by running both pages that were only read before.

- **Suspensions and Restricted objects:** 7 loads each, at 5 widths, in light and dark, and in the print layout, with hostile names, notices, reasons, images, HTML and video. Hovering, 25 Tab presses, menus and dialogs were included.
- **Result:** Chromium's own network log has no request or connection to the content address or to the attacker's domain. No attribute or style points there. A control request to the content address did show up in the log, so the check can see one.
- **Queue and 3 case pages** were run again in the same way, with the same result.
- **Leaving Restricted objects:** "Open object" goes to the member's own object page. It asks for a preview of a flagged object, which members may download, and for none of a quarantined one.

### Do the tests fail without the guards?

Each guard was removed in a copy and the tests were run again.

| Guards | Result |
| --- | --- |
| Backend: version of a case, the policy and a suspension, and replay of decisions | 4 of 4 removals fail a test |
| Web, shared code: double submit, account check before a write, in-progress retry, no resend after `case_changed`, key reuse, second dry run, policy version, invisible characters | 11 of 11 removals fail a test |
| Web, pages: `Decision.tsx`, `decisions.ts`, `Suspensions.tsx`, `Scope.tsx`, `App.tsx` | **0 of 11 removals fail a test** |

The web tests use their own small form (`submissions.test.tsx`), not the real pages. They stay green if a page stops using the guards.

### Open: should fix

**S5. The pages themselves are not tested.** Owner: Astra

The one that matters most is `Decision.tsx:222`. If it sent the version of the live case instead of `item.updated_at`, the server would accept a decision on facts the administrator never saw. That is M1 again, and all 34 tests would pass.

Test the real `Decisions` component for: the version it sends after the case changed behind the dialog, the reload on opening, and the disabled button after `case_changed`. Add one test for the lift, one for the "may have been saved" text and one for `/me` on focus.

**V1. A saved policy is called "Not saved" after a lost answer.** `review.ts:40`, `ReviewDialog.tsx:90` · Reproduced · Owner: Astra, and Fable for the wording in DESIGN.md

1. The server saves the change and the answer is lost. The dialog correctly says that it may have been saved.
2. The administrator presses "Save policy" again. The dry run runs first and gets `409`, because the administrator's own save changed the version.
3. The dialog says "Not saved. The policy was changed at 15:15 UTC" and "Your change is not sent". Both are false.

The policy itself is right and is saved once. Fix: after a lost answer, send the same `PATCH` with the same key first. The server either replays it or answers `policy_changed`, and then "Not saved" is true.

**V2. Waiting for a running request has no limit.** `client.ts:123` · Reproduced · Owner: Astra

With the case locked for 47 seconds, the page kept asking for 42 seconds until it got its answer. DESIGN.md 0.7 allows 30 seconds and then the text for no answer. That rule was written after this code. The decision was still made once.

### Open: nits

1. Opening a dialog on an old page says "Not saved." although nothing was sent, and needs an extra click (`Decision.tsx:279`). DESIGN.md 0.7 describes it differently. Compare the rest of section 15.19 with 0.7 as well.
2. If the connection fails during the `/me` check before a write, the page says the decision may have been saved. Nothing was sent.
3. The operator's notice (`Feedback.tsx:17`), the initials in the organization tile (`format/index.tsx:59`) and the member's own workspace name can still hold a raw direction character.
4. `TestWebAppIsServedOnTheAppOriginOnly` fails when the web app was built into the source tree first, as the `web` task does. Owner: Opus.

### Checks on InstaBox

| Check | Result |
| --- | --- |
| `bun test` | 34 passed, 0 failed, 126 assertions |
| `tsc --noEmit` 7.1.2 | No errors |
| Biome and Stylelint | No errors. Biome ran with warnings hidden |
| Regenerated API types | Identical to `schema.ts` |
| `vite build` and size budgets | Passed |
| Go tests with `-race`, Postgres, S3 and ClamAV | Passed. The first run had one failure, caused by nit 4. `httpapi` passed in full without the embedded build |
| `gofmt`, `go vet`, `golangci-lint` | No issues |

**Limits**

- Chromium only. Astra's results in Firefox and WebKit were not repeated.
- An account change in the moment between the `/me` check and the write is not caught. The server then records the account that really acted. Read.
- This is a code review, not a visual approval.
