# Feasibility review: moderation

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6
- Reviewed: `docs/design/DESIGN.md` 0.3, sections 15.18 to 15.21, questions 10 to 15 of section 16.4 and open decisions 7 to 12; `backend/internal`, `packages/contracts/openapi.yaml`, ADR 0005 and ADR 0007
- Method: source reading, then building each approved answer with tests. The report page was run in Chromium against the real server

**Verdict: all six questions are answered with yes, and the server side of each is built and tested.** Section 15.19 can now be built in the web app. DESIGN.md needs the corrections in [section 4](#4-required-changes-to-designmd).

**Limits**

- The report page and the two content notices are built from DESIGN.md, but **Fable and Astra have not reviewed them**. This review checks function, not taste.
- Chromium only. Firefox and Safari were not tried.
- No page of section 15.19 or 15.21 exists yet, so nothing here approves one.

**Do these first in the web app**

1. Send `/report` in the development proxy to the server, and open it with a normal link, not through the router.
2. Handle `403 recent_sign_in_required` for the whole `/admin` scope ([2.1](#21-decision-8-recent-sign-in)).
3. Read `severity` and `reach` from the case. Delete any table that derives them.
4. Show `notice` from the sign-in answer ([2.2](#22-decision-9-disabled-accounts)).

---

## 1. Answers to section 16.4

### 1.1 Question 10: the report page

**The page is `/report` on the app's address, rendered by the server, and it works as an ordinary form.**

| Point | Ruling |
| --- | --- |
| Address | `/report`. No organization can use the slug any more. The content address answers `404` there |
| Rendering | Go `html/template` in `backend/internal/publicpage`, with `tokens.css` and one small stylesheet inside the page |
| Sending | The form posts to `/report` itself and gets HTML back. `POST /api/v1/abuse-reports` stays JSON only |
| One set of rules | Page and API share the same check, the same storage and the same rate limit |
| Origin check | Stays on for the form. It stops other sites from sending reports through their visitors. The page sends `Referrer-Policy: same-origin`, because with `no-referrer` a browser sends `Origin: null` and a plain HTTP instance would refuse its own form |
| Session | Never read. Someone who is signed in gets the same page |
| Script | Allowed by its exact hash. The policy has no `unsafe-inline` |
| `retention_days` | Read from the policy for each page. If it cannot be read, the sentence names no number |
| Copyright and child safety parts | Shown and hidden by CSS from the chosen reason, so this also works without JavaScript |

Answers of the form:

| Status | Page |
| --- | --- |
| `202` | The receipt, the same for every accepted report |
| `422` | The form with a summary and an error at each field. Nothing typed is lost |
| `429` | The form with the time to try again |
| `400`, `413`, `5xx` | The form with "Parcel could not take the report, and nothing was stored." and the request id |
| `403` | Problem document. The request came from another site |

A refused form does not use up the rate limit. A person who forgets a field three times can still send the report.

**Accepted links.** The address of a file, `/c/{bucket ID}/{key}`, on any host this instance answers: public, signed or preview. Query and fragment are dropped, so no signature is stored.

**Later pages:** a share link, a release and a package must each be added to `reportedFile` in `backend/internal/httpapi/moderation.go` before that page ships. The threat model keeps this as a gate.

### 1.2 Question 11: the reach line

**Yes, the server returns it.** Each case has `reach` with `members`, `public_link` and `signed_links`.

| Value | Meaning |
| --- | --- |
| `open` | Served |
| `unchecked` | Served, and no scanner has checked it |
| `awaiting_scan` | `503` until the scan is done |
| `blocked` | Not served |
| `none` | There is no such link, because the bucket is private |

- The function that decides whether to serve a file also produces this value, so the two cannot disagree.
- `reach` is `null` when the file is no longer in its bucket.
- For a suspended organization, every value is `blocked`.
- Like the design says, copies in browsers and caches are not part of it.

### 1.3 Question 12: the queue

**Yes, all four requests are in the API. The server owns severity.**

| Wish | Parameter |
| --- | --- |
| Critical cases first, across categories | `sort=severity`, the default. Inside a severity, the case that waits longest comes first |
| Oldest open case | `sort=oldest`; `newest` also exists |
| Several categories | Repeat `category` |
| Cases on hold | `legal_hold=true` |
| Reference from a reporter | `reference`, with the reference of a report or the id of a case. Whole value only |

- Each case has `severity`: `critical`, `high` or `routine`. The categories are grouped as in the table of section 15.19.
- There is no filter by severity. Send its categories instead.
- **A later report can raise a case.** If a file is reported as "other" and then for child safety, its case moves to the top. A weaker report never lowers it.
- A cursor belongs to its sort. With another sort it answers `422`.

### 1.4 Question 13: restricted objects of a project

**Yes:** `GET /orgs/{org}/projects/{project}/restricted-objects`, for everyone with `object:read` on the project.

- It returns flagged and quarantined objects with their bucket, newest change first.
- It covers one project, not the organization, because the overview shows one project and permissions work that way.
- It says nothing about the scanner, reporters or the administrator.

### 1.5 Question 14: pages for content links

**Yes, a browser gets a small page for `404` and for `503 awaiting_scan`.** Programs still get the problem document.

- The server decides by `Accept: text/html`, and sends `Vary: Accept`.
- "This file is not available" is the same page, byte for byte, for a file that is missing, private, under review or quarantined, and for a suspended organization.
- "This file is being checked. Try again in 5 seconds." takes its number from the same place as `Retry-After`.
- No script, no cookie, and the same sandbox policy as all content.
- `403` for an expired or wrong signature stays a problem document. DESIGN.md has no text for it.

### 1.6 Question 15

Both parts are approved and built. See the next section.

---

## 2. Open decisions

### 2.1 Decision 8: recent sign-in

**Approved for the whole instance scope, reading included.** A stolen session cookie must not open reporters' names or suspend an organization.

- Every route under `/admin/` answers `403 recent_sign_in_required` when the sign-in is older than **one hour**. An account without administrator rights still gets `instance_admin_required` first.
- To continue, the person signs in again through `POST /auth/login`. There is no second kind of session and no "elevated" flag.
- That sign-in **ends the old session**. A copied cookie therefore stops working and never gains the new hour.
- The hour is fixed. A setting would mostly be used to turn it off.

For the web app:

- Marker 5 of section 15.18 can be built. Ask for email address and password in a dialog over the page, and keep what was typed.
- Stop the 60 second refresh while the dialog is open.
- Another tab with the old cookie gets the new one with its next request, because tabs share cookies. A request already on its way can answer `401`; repeat it once.

### 2.2 Decision 9: disabled accounts

**Approved.** After the **right** password, a disabled account gets `403 account_disabled`. If a suspension disabled it, the answer carries the operator's `notice`.

- An unknown address and a wrong password still get the same `401 invalid_credentials`, after the same password work. So the answer tells only someone who already knows the password.
- No session is created.
- The per-account rate limit works as before.
- **When a second factor ships, this answer must wait until every factor was given.**

### 2.3 The others

| # | Result |
| --- | --- |
| 7 | **Closed by the owner:** administrators see metadata only and never open reported files |
| 10 | The table stands, now in the server. Changing it is a server change. Owner and counsel still have to confirm it |
| 11 | Open. There is no contact address and no appeal form |
| 12 | Closed by this review |

---

## 3. Problems found and fixed while building

| Problem | Effect | Fix |
| --- | --- | --- |
| Two suspensions could disable the same account | Lifting the first one enabled the account although the second still applied | An account stays disabled until its last suspension is lifted |
| An oversized form answered `500` | It looked like a fault of the server, in the logs too | `413` |
| All copyright errors had one field name | The page could not say which field was missing | `copyright_work`, `copyright_authorized` and `copyright_signature` |
| The page's script was changed by the template engine | An error while typing the description. The Go tests did not see it, Chromium did | The hash comes from the finished page, and a test compares the script byte for byte |
| `TestAPIKeyLifecycle` failed in about 1 of 16 runs | False alarm: the "wrong" key of the test was sometimes the right one | The test adds a character instead of replacing one |

---

## 4. Required changes to DESIGN.md

DESIGN.md was not edited. These lines no longer match the server.

| Section | Now | Change to |
| --- | --- | --- |
| 15.1 | A disabled account looks like a wrong password | `403 account_disabled` after the right password, with the operator's notice |
| 15.18, marker 5 | Not built, server has no check | Can be built. One hour, `recent_sign_in_required` |
| 15.19, rule 5 | Severity is derived by the interface | It is a field of the case |
| 15.19, Order and Toolbar | Newest first, one category at a time | Most severe first; several categories, legal hold, reference, sort |
| 15.19, reach labels | Derived from four fields | One label for each value of `reach` |
| 15.19, suspend dialog | "A disabled owner cannot sign in, and so cannot read the notice." | They read the notice at sign-in |
| 15.20, link error | "… a file on storage.acme.dev" | "… a file on files.acme.dev". Files live on the content address, and the page already says so |
| 15.20, copyright group | Always visible without JavaScript | Follows the chosen reason there too |
| 15.20, error names | `copyright` | The three names in section 3 |
| 15.20, content pages | Question to this review | Built, see [1.5](#15-question-14-pages-for-content-links) |
| 15.21, disabled owner | Sees nothing at sign-in | Sees the notice |
| 18.2 | Decisions 7, 8, 9 and 12 open | Closed |

Two gaps that only a designer can close:

1. The pages use the system font. The brand font is not embedded, because it would add its full size to every error page.
2. "This file is not available" is alone on its page, as the design asks. It has no link to `/report`.

---

## 5. Summary

1. `/report` works with and without JavaScript, on HTTPS and on plain HTTP.
2. Severity, reach, sorting and the needed filters come from the server. The web app derives none of them.
3. Entering the instance scope needs a sign-in from the last hour, and signing in again ends the old session.
4. A disabled account learns the reason, but only with the right password.
5. Still needed: a visual review of the public pages by Fable and Astra, and the corrections above.
