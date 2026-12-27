# Web app code review

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6
- Reviewed: `web/`, `packages/ui`, the generated client, and the backend code the client depends on
- Baseline: [opus-feasibility.md](opus-feasibility.md), called "the rulings" below
- Fixes belong to GPT-6.3 Astra, except where another owner is named

**Verdict: not ready to approve. 5 must-fix, 15 should-fix, 15 nits.**

The security basics are sound: no script injection, no token leak, no content security policy violation and no open redirect was found. The must-fix items are in uploads, error recovery and large folders.

**How to read the evidence**

- **Reproduced** means it happened in Chromium 154 against the real `parcel-server` with the production build, its content security policy, Postgres and filesystem storage.
- **Read** means it follows from the source and was not run.

---

## 1. Must fix

### M1. Dropping a folder takes the whole app offline, in a loop

`web/src/transfers/upload.ts:65`, `web/src/transfers/Transfers.tsx:79`, `web/src/storage/browser/Browser.tsx:147` · Reproduced

**What happens.** Any `XMLHttpRequest` error calls `disconnected()`. The app shows "Connection lost" and disables every write. Four seconds later the health check succeeds, the job restarts, fails again, and the loop repeats until the user cancels the job.

Dropping a folder triggers it, because the browser cannot read a folder as a file. In 16 seconds the app sent 5 failing requests and showed the offline banner in 64 of 64 samples. By reading, a file that is deleted or changed after it was chosen takes the same path.

DESIGN.md section 15.5 says folders can be dropped.

**Fix**

1. In `onerror`, request `/auth/config` before deciding. Only if that fails too, call `disconnected()` and set "Waiting".
2. Otherwise set "Failed" with "The browser could not send this file. Choose it again." Do not retry by itself.
3. In `drop()`, expand folders with `webkitGetAsEntry()` and keep the relative path. If that waits, refuse folders with a message.

### M2. Any upload freezes a large folder

`web/src/transfers/Transfers.tsx:39` and `:155`, `web/src/storage/browser/Browser.tsx:103`, `web/src/shell/Shell.tsx:55` · Reproduced

**What happens.** Each progress event replaces the `jobs` array and creates a new context value. That re-renders the shell and the folder, including all 1,000 rows.

| Page open during one 40 MB upload | Main thread busy |
| --- | --- |
| Settings | 10% |
| Bucket with a few files | 34% |
| Folder with 1,000 loaded objects, list | **100%**, longest task 195 ms |
| The same folder, grid | **100%**, longest task 868 ms |

With no upload running, the list and the grid are at 0%.

**Fix**

1. Keep jobs in a small store outside React and read it with `useSyncExternalStore`. Only the dock subscribes to progress.
2. Keep the context value stable: `add`, `resume`, `show`. Expose the number of active jobs separately, since it changes rarely.
3. Publish progress at most four times a second.

### M3. A page that fails to load destroys running uploads

`web/src/shell/Shell.tsx:24` and `:232`, `web/src/shell/App.tsx:18` and `:76`, `web/src/main.tsx:25` · Reproduced

**What happens.** Pages load on demand and nothing catches a failed load. The router then replaces the whole app with "Something went wrong! Show Error". The transfer list lives inside that tree, so it is gone, also after going back.

Two ordinary causes:

- The user goes offline and opens a page for the first time. This also breaks the rule that every feature has an offline state.
- The server is updated while a tab is open, so the old file names no longer exist (read).

**Fix**

1. Put an error boundary around the `Suspense` in `Shell`, below `Transfers`. Show the offline or "Reload to get the new version" state with a button.
2. `React.lazy` remembers a failure, so "Try again" needs a new import or a reload.
3. Give `Expired` its own `Suspense`, or import it directly. Today its first load hides the whole app.
4. Set an `errorComponent` on the root route in Parcel's own style.

### M4. A failed upload can block signing out

`web/src/transfers/upload.ts:81`, `web/src/transfers/Transfers.tsx:142`, `web/src/shell/Shell.tsx:170` · Reproduced

**What happens.** "Cancel" deletes the upload on the server. If it no longer exists there, the server answers `404` and the job returns to "Failed". "Retry" fails too, and "Clear finished" ignores failed jobs. "Sign out" is disabled while any job is unfinished, so it stays disabled until the page is reloaded.

Steps used: pause a large upload, open "Unfinished uploads", abort it there, then press Cancel in the dock. By reading, an upload that expires after seven days ends the same way.

**Fix**

1. In `abort()`, treat `404` as success.
2. Never disable "Sign out" because of transfers. Ask "Stop 2 uploads and sign out?", then abort them and sign out.
3. Add "Remove" for failed jobs.

### M5. Grid view is not virtualized

`web/src/storage/browser/Grid.tsx:32` · Reproduced

**What happens.** All 1,000 loaded items are in the page: 17,182 elements, against 1,135 for the list. The first item appears after 2.3 s, against 1.1 s. Rulings 1.1 and 3.9 require virtualization and fewer than 100 rows.

`usePreviews` also requests links for every image in the folder, 100 at a time in sequence, before it shows any.

**Fix.** Wrap `GridList` in `Virtualizer` with `GridLayout`. Request previews only for visible items.

---

## 2. Should fix

### Transfers

| # | Where | Failure | Fix |
| --- | --- | --- | --- |
| S1 | `Transfers.tsx:87`, `client.ts:167` | **Reproduced.** Every finished file reloads the bucket, the object list and all previews. 300 small files caused 398 extra requests, and 2 were still waiting after 38 s. M2 adds to that time. An open image preview got a new address and loaded again when an unrelated upload ended. By reading, a playing video restarts the same way | Refresh at most every 2 s while uploads run, and once at the end. Leave `/previews` out of the refresh |
| S2 | `Transfers.tsx:121`, `Unfinished.tsx:29` | **Reproduced.** "Unfinished uploads" lists uploads running in this tab. Resuming one starts a second job that sends the same parts. One job ends "Done", the other "Failed", which then triggers M4 | Mark uploads that are in the dock as "In progress" and offer no resume. Refuse a duplicate upload ID in `resume()` |
| S3 | `upload.ts:55` | **Reproduced.** If the answer to a small upload is lost, the retry reports "An object with this key already exists", although the upload worked | After a network failure, read the metadata first. If size and SHA-256 match, set "Done" |
| S4 | `upload.ts:48` | **Read.** The client never sends `X-Checksum-Sha256` or compares the checksum it gets back, so damaged data is stored without notice. Ruling 1.5 only exempts plain HTTP | When `crypto.subtle` exists, hash each part and send the header |

### Accounts and secrets

| # | Where | Failure | Fix |
| --- | --- | --- | --- |
| S5 | `client.ts:68`, `Access.tsx:221` | **Reproduced.** Each attempt gets a new `Idempotency-Key`. When the answer to "Create API key" was lost, a second click left two active keys. The message only said "Cannot reach localhost". The same applies to projects, buckets and multipart uploads | Create the key once per form submission and reuse it for the same body. On `idempotency_secret_not_replayable`, say that the key exists, its secret cannot be shown, and offer to revoke it (ruling 3.3) |
| S6 | `Access.tsx:329` | **Reproduced.** The browser's Back button closes the token dialog without asking, and the token is lost. `beforeunload` does not cover navigation inside the app | Use the router's `useBlocker` until "I have stored the token" is ticked |
| S7 | `Session.tsx:15`, `App.tsx:32` | **Reproduced.** The session expires during an upload and a different person signs in. The reload triggers "Leave site?". Choosing Stay leaves the first person's data behind the dialog while the cookie belongs to the second. By reading, waiting uploads would then run as the second person. The cache is also kept when `/me` returns a different user | Before reloading, stop all jobs, remove the `beforeunload` handler and clear the cache. Do the same whenever the user ID in `/me` changes |
| S8 | `main.tsx:11` | **Read.** The API creates links to `/invite#token` (`organizations.go:163`), but the app has no such page. Registration defaults to invitation only, so a second person cannot join through the web app. The QA report does not list this gap | Add the page, or list the gap in `docs/readiness.md` and show a clear message at `/invite` |

### Object browser

| # | Where | Failure | Fix |
| --- | --- | --- | --- |
| S9 | `Browser.tsx:112` and `:346` | **Reproduced.** Text typed into the filter before a large folder has loaded disappears. It goes to `q`, then the field switches to `start` | Use one parameter, and decide after loading whether it filters locally or on the server |
| S10 | `List.tsx:20`, `Browser.tsx:55` | **Reproduced.** Typing 7 letters in a large folder sent 35 list requests | Wait 250 ms after the last key. Load one page of 1,000, which the contract allows, instead of five of 200 |
| S11 | `Browser.tsx:133` | **Reproduced.** Each selected row adds a history entry and requests a preview: 20 arrow presses gave 20 of each. Back then steps through rows instead of leaving the folder | Replace the entry when the selection changes. Load the preview after 300 ms on a row (ruling 1.4) |
| S12 | `Layers.tsx:24`, `Unfinished.tsx:61` | **Reproduced.** After confirming "Abort upload", focus falls to the page body and `Escape` no longer closes the dialog behind it | Return focus to the remaining dialog when the control that had it is removed |

### Foundations

| # | Where | Failure | Fix |
| --- | --- | --- | --- |
| S13 | `packages/tokens/scripts/build.ts`, `Browser.tsx:426`, `Table.tsx:155` | **Reproduced.** With a 32 px browser default, body text stays at 14 px. Ruling 1.8 is not implemented. The QA report says so | **Token owner:** emit `rem`. **Astra:** then remove the pixel column widths and `parseInt(c.width)` |
| S14 | `client.ts:103`, 20 call sites | **Read.** All reads use `request<T>(path)` with a type chosen by the caller. No `api.GET` exists. A wrong path or type compiles (ruling 3.2) | Build `useGet`, `usePages` and `useCollection` on the typed client |
| S15 | `.github/workflows/ci.yml:101`, `web/package.json` | **Read.** CI only regenerates the types and builds. No script, hook or CI job runs the 4 tests. Biome and Stylelint are installed without configuration, and no size budget is checked. The tests cover helper functions only, not the upload flow where M1, M4, S2 and S3 are | Add `test` and `lint` scripts and run them in CI with the budgets from ruling 3.9. Add tests of `upload()` for a network error, a `404` on abort, a lost answer and a duplicate resume |

---

## 3. Nits

All from reading the source.

**Behaviour**

1. `App.tsx:55`: a deep link opened while signed out is forgotten after sign-in. If `next` is added, follow the rules in ruling 3.3.
2. `Browser.tsx:570`: in a bulk delete, an object that is already gone counts as a failure, so the dialog never reaches "Done". Treat `404` as deleted.
3. `upload.ts:91`: `verify()` recalculates the part size. An upload started by another client with a different part size is reported as "a different file". Use the size of the first stored part.
4. `Browser.tsx:168`: pasting a file while a dialog is open still starts an upload.
5. `Button.tsx:112`: "Copy failed" disappears after 1.5 s, because the timer reads the old state.
6. `Shell.tsx:57`: signing out with an expired session shows an error. Treat `401` as signed out.
7. `client.ts:76`: `Retry-After` has no upper limit, so a page can show a skeleton for a long time.
8. `Stage.tsx:235`: if the project list is not loaded, creating a project caches a list that contains only the new one. Invalidate instead.

**Security hygiene**

9. `format/index.tsx:21`: names may contain characters that reverse text direction, so `invoice[U+202E]gpj.exe` can look like a `.jpg` in lists and delete dialogs. Show these characters visibly.
10. `Shell.tsx:59`: browsers ignore `Clear-Site-Data` on plain HTTP, so `parcel.last.<user id>` stays after sign-out. Remove the `parcel.last.*` and `parcel.view.*` entries in code.
11. `web/scripts/generate.ts:5`: `bunx` downloads the generator's own dependencies outside the lockfile, also in CI.

**Structure and reuse**

12. `Table.tsx:223` repeats the menu from `Layers.tsx:67`, and `Table.tsx:45` repeats the checkbox from `Choices.tsx:17`. Share one of each.
13. `base.split("/buckets/")[0] + "/buckets"` appears in `Transfers.tsx:87` and `Unfinished.tsx:69`. Put the path in `Destination`.
14. `Activity.tsx` holds both the project overview and the audit log, and imports from `storage/`. `api/Feedback.tsx` imports from `shell/`. Ruling 3.1 forbids imports between features. `Browser.tsx` has 620 lines, and `Deletion` can move out.
15. Biome with its default rules reports 19 errors. Six are drag handlers on plain elements, four are effect dependencies. Check these ten by hand; the rest is mostly style.

---

## 4. What conforms

| Topic | Result | Evidence |
| --- | --- | --- |
| Content security policy and nonce | Pass | Eight pages under the production policy, no violation in the console |
| User content off the app origin | Pass | Media loads from the content origin only. `isolated()` in `media.tsx:6` refuses the app origin. HTML and SVG appear as text |
| Script injection | Pass | An object named `<img src=x onerror=…>`, an HTML file and an SVG with a script: nothing ran. The code has no `dangerouslySetInnerHTML`, `srcdoc` or `eval` |
| One-time API key | Pass, except S5 and S6 | Not in storage, the address, history or inputs. In the page only while "Show" is on, and gone after leaving |
| Session and CSRF | Pass | Cookie only. No `Authorization` header anywhere in the client |
| Signed links | Pass | Kept in component state, not cached or logged |
| Open redirects | Pass | `//example.org/x`, `/%2F/example.org/x` and `/\example.org/x` all stayed on the app |
| Local storage | Pass | Preferences, last project and view mode. No secret |
| Search serialization | Pass | Matches ruling 3.4. Tests cover literal keys |
| React Aria owns the table | Pass | 28 rows in the page with 1,000 loaded. TanStack Table only sorts |
| Rem sizing | **Fail** | S13 |
| No code comments | Pass | None in `web/`, `packages/ui` or the generated client |
| No dead buttons or fake data | Pass | Every control found in the source has a real action. Figures come from the API |
| TypeScript 7 native | Pass | `tsc` 7.1.2 is the native Linux binary |

---

## 5. Tests, build and size

Run on the `parcel-build` sandbox from a clean install with the frozen lockfile.

| Check | Result |
| --- | --- |
| `bun test` | 4 passed, 0 failed, 18 assertions |
| `tsc --noEmit` 7.1.2 | No errors |
| `vite build` 8.4.6 | Succeeded |
| Regenerated API types | Identical to `schema.ts` |
| `bun audit` | No known vulnerabilities in 145 packages |
| Server build with the web app embedded | Succeeded |

JavaScript for a first visit, gzip, against the budgets in ruling 3.9:

| Route | Size | Budget | |
| --- | --- | --- | --- |
| Sign in | 149.9 KB | 160 KB | Pass |
| Workspace shell | 199.3 KB | 230 KB | Pass |
| Object browser | 255.5 KB | 320 KB | Pass |
| Overview | 245.3 KB | 270 KB | Pass |
| API keys | 243.1 KB | 270 KB | Pass |
| Buckets | 242.7 KB | 270 KB | Pass |
| Settings | 200.3 KB | 270 KB | Pass |

For the last four routes the budget is the shell's 230 KB plus 40 KB. Overview, API keys and Buckets are 43 to 46 KB above the shell as measured, so they have little room left.

Pages are split by route. The icon source is 10 KB gzip, within its 20 KB budget.

**Limits of this review**

- Chromium only. Safari, Firefox, real phones and screen readers were not tested.
- Storage was the filesystem driver on the same machine. S3 storage and a real network were not tested.
- Timings come from a sandbox with 4 cores and no graphics card. Compare them with each other, not with a user's computer.
- This is a code review, not a visual approval.

---

## 6. Order of work

1. M1, M4, S2 and S3 together. They are all in `web/src/transfers/`, and the tests from S15 belong with them.
2. M2 and S1, then measure the 1,000-object folder during an upload again.
3. M3.
4. M5.
5. S5 to S8, then the rest.
