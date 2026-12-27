# Frontend architecture and feasibility review

- Date: 2026-12-27
- Reviewer: Claude Opus 5.6
- Reviewed: `docs/design/DESIGN.md`, `packages/tokens`, `packages/contracts/openapi.yaml`, `backend/internal`, ADR 0001, 0004 and 0005, and the parts of `web/` and `packages/ui` that existed on this date
- Method: source reading, contrast calculation, bundle measurement on the build server, and small off-screen browser tests in Chromium and Firefox

**Verdict: DESIGN.md can be built, after the fixes in [section 4](#4-required-changes-to-designmd).** Sections 1 to 3 are the implementation instructions.

**Limits**

- No running Parcel interface existed, so this is not a visual approval.
- Safari was not tested. Sections that depend on it say so.
- The contract and the web tree were changing during the review. Line-level remarks in [section 6](#6-corrections-to-code-already-in-the-tree) describe a snapshot.
- `docs/security/threat-model.md` and `docs/readiness.md` are named in `AGENTS.md` but do not exist yet. ADR 0005 was used for content isolation.

**Do these first**

1. Set `parseSearch` and `stringifySearch` on the router ([3.4](#34-routes)). The defaults break object names such as `2024`.
2. Point the dev proxy at `http://localhost:8080` and remove its `/c/` entry ([section 6](#6-corrections-to-code-already-in-the-tree)).
3. Never send an `Authorization` header from the web app ([3.3](#33-session-and-csrf)).
4. Preview media only from the content origin ([1.4](#14-preview-safety)).
5. Build the object table on React Aria's `Table` and `Virtualizer`, without TanStack Virtual ([1.1](#11-table-engine)).

---

## 1. Answers to section 16.4

### 1.1 Table engine

**React Aria owns the table. TanStack Table only describes columns.**

| Concern | Owner |
| --- | --- |
| DOM, focus, keyboard, selection, sort announcements, column resizing | React Aria `Table` 1.23.0 |
| Virtualization | React Aria `Virtualizer` with `TableLayout`. Do not add TanStack Virtual |
| Column definitions, order, visibility, client-side sorted rows | TanStack Table 8.21.3 |
| Selection and sort state | One `useState` each in the page, passed to React Aria. Do not enable TanStack's selection or sizing state |

- Use `selectionBehavior="replace"` and `onRowAction`. A click selects one row, `Ctrl` toggles, `Shift` extends, and double click or `Enter` opens. The checkbox always toggles, also in this mode.
- The inspector shows the row when exactly one is selected. List rows already contain the whole object, so it needs no request.
- Always virtualize the object browser. Never virtualize short, bounded lists such as members or keys. Do not switch at 200 rows: that remounts the table and loses focus.
- `TableLayout` needs `rowHeight` in pixels. Measure one hidden probe element with a `ResizeObserver`, so density, coarse pointers and `rem` all apply.
- The API returns objects in byte order and has no sort parameter. Load pages of 200 up to 1,000 entries. If the folder is then complete, sort, filter and folders-first work on the client. If not, disable sorting, keep the server's order, and offer only "Names starting with…", which uses `prefix`.

### 1.2 Context menus

**Use `useContextMenu` from `react-aria` 3.54.0 with one controlled `Popover` per table.**

- Pass the pointer position to the popover through `getTargetRect`. Do not render a menu per row.
- One function, `rowActions(row)`, returns the items. The row's `⋯` button and the context menu both call it.
- If the row is not selected, select it first. If it is part of the selection, act on the selection.
- Do not bind it on coarse pointers. On iOS the hook uses a long press, which section 15.5 gives to selection. Touch users have the `⋯` button.

### 1.3 Public pages

**Yes, render them on the server, with Go `html/template` inside `parcel-server`.** No Node process and no React server rendering, which keeps the single-binary rule.

- They share `tokens.css` and use a small stylesheet of their own. Scripts only add copy buttons and platform detection.
- Use one-letter paths, `/d/…` for downloads and `/s/…` for shares. Slugs have at least two characters, so these cannot collide with an organization.
- Sanitize release notes on the server.
- Build nothing yet. The contract has no releases and no sharing.

### 1.4 Preview safety

**User bytes never become a document on the app origin.** ADR 0005 already provides the content origin. The app must use it like this:

| Type | How to show it |
| --- | --- |
| Image, including SVG | `<img>` with a content-origin URL. A test SVG with a script rendered and the script did not run |
| Audio, video | `<audio>` or `<video>` with a content-origin URL |
| PDF | `<iframe>` with a content-origin URL and **no `sandbox` attribute**. The server's `sandbox` header still applies. With the attribute, Chromium and Firefox showed no PDF. Safari untested: always show "Open in a new tab" beside it |
| Text, code, JSON, HTML source, SVG source | `fetch` of `/objects/content` with a `Range` of at most 256 KiB, rendered as React text |
| Anything else | Tile, type and size |

- The URL is `public_url` in a public bucket, otherwise a signed `GET` that lives for 15 minutes.
- If that URL's origin equals `location.origin`, the instance has no content origin. Show the "Not configured" state, name `PARCEL_CONTENT_URL`, and keep the text preview.
- Every signature writes an `object.presign` audit event. Request one only after a row has stayed selected for 300 ms, and cache it by bucket, key and ETag until shortly before it expires.
- Grid thumbnails would write one audit event per image. Leave Grid view out until the server has a preview endpoint ([section 5](#5-requests-to-the-backend)).
- Forbidden: `dangerouslySetInnerHTML`, `srcdoc`, `blob:` or `data:` documents made from user bytes, and pdf.js on the app origin.

### 1.5 Resumable transfers

**Uploads survive a lost connection. They do not survive a reload.** The dock must never say otherwise.

| Case | Behaviour |
| --- | --- |
| Up to 16 MiB | One `PUT` through `XMLHttpRequest`, which reports progress. No pause button; "Retry" starts again |
| Larger | Multipart. Part size is the larger of 8 MiB and size ÷ 10,000, rounded up to a whole MiB. Pause and resume work per part |
| Connection lost | Keep finished parts and retry the rest when the API answers |
| Reload or closed tab | The `File` is gone. `beforeunload` asks first while a transfer runs |
| After a reload | "Unfinished uploads" lists what the server holds. Resuming means choosing the same file again, hashing its finished parts and comparing them with the server's `checksum_sha256`. Any mismatch offers a new upload |

- At most four requests run at once across all transfers.
- On plain HTTP `crypto.subtle` does not exist. Send no checksum header there, and offer Abort instead of resume.
- If the answer to "complete" is lost, read the object's metadata before retrying.
- Conflicts: send `If-None-Match: *` on single uploads when the choice is Skip. Multipart has no such condition, so check the key's metadata at the start and again just before completing. A small race remains until the backend closes it.
- Do not use the File System Access API. It works in one browser family only.

### 1.6 Icon registry

**Bundle it. No sprite, no lazy loading.** The budget is 20 KB gzip.

- The registry in the tree has 44 icons in three styles and costs 27.4 KB gzip. Bold and bulk are most of it: 12.5 and 13.8 KB, against 4.9 KB for linear.
- Register a style only where it is used: linear for all, bold for current navigation and status, bulk for tiles.
- Round coordinates to two decimals. With all three styles that alone gives 18.9 KB.

### 1.7 Charts

**Build none now.** The contract has no analytics, and AGENTS.md forbids invented figures. When it does, draw SVG with `d3-scale` 4.0.3 and `d3-shape` 3.2.1 (19.5 KB gzip together) in a lazy chunk. No chart component library.

### 1.8 Pixels or rem

**Move to `rem`.** Browser zoom works with pixels, but the browser's default font size does not.

| Unit | Tokens |
| --- | --- |
| `rem` | Font sizes, line heights, control heights, row heights, icons, tiles, layout widths, breakpoints |
| `px` | Spacing, radius, borders, focus ring, shadows |

- The change belongs in `px()` in `packages/tokens/scripts/build.ts`. Token names and `tokens.json` values stay. The token owner makes it.
- Media queries cannot read custom properties. Allow the five breakpoints as literals in the lint rule and nothing else.
- Inputs use at least 16 px text on coarse pointers. Safari on iOS zooms the page when a smaller field gets focus.

### 1.9 Two-piece stage button

**One `<button>`, one fill, and a painted seam.** Do not build it from two elements or a `clip-path`: a clipped button also clips its focus ring. A prototype rendered correctly at 36, 40 and 48 px.

```html
<svg viewBox="0 0 44 40" preserveAspectRatio="none" aria-hidden="true">
  <path vector-effect="non-scaling-stroke" fill="none" stroke-width="2"
        d="M2 42C6 27 12 21 21 20C31 19 38 13 42 -2"/>
</svg>
```

- Seam: 44 px wide, full height, 36 px from the inline end, `pointer-events: none`, stroke `--pc-bg-canvas`. Arrow: 20 px, 14 px from the inline end. Label: 76 px of padding at the inline end.
- Hit area and focus ring are those of the button: a 2 px outline with a 2 px offset.
- No motion of its own. The normal press scale applies and reduced motion removes it.
- Forced colours: stroke `Canvas`. Right to left: mirror the seam and the arrow.
- While pending, the spinner replaces the arrow and the label stays.

---

## 2. Rulings on flagged items

| Item | Ruling |
| --- | --- |
| Dark solid `#D3327C` at 2.70:1 on raised ground | **Keep both colours.** The label reads at more than 4.5:1 and identifies the control, so WCAG 1.4.11 does not require 3:1 for the fill. No raised ground with an OKLCH lightness of 0.30 or more reaches 3:1, and a darker one would merge with the surface (0.294). Record the hover (2.34) and pressed (2.01) values in the contrast report as well. Never signal a state by the fill alone |
| Pixel type tokens | **Change to `rem`**, as in [1.8](#18-pixels-or-rem) |
| Stage button | **Approved**, with the technique in [1.9](#19-two-piece-stage-button) |
| Custom accent at runtime | **Approved.** 1,509 seed colours in 7 themes gave 10,563 results and no contrast failure. One pick takes 0.67 ms. Set the values on every theme sample too: a nested `data-theme` overrides the root's inline values, so samples would otherwise show Berry |
| Own `tick` and `close` glyphs | **Accepted, and no more.** Iconsax has only the circled versions. These two match the inner strokes of `tick-circle` and `close-circle`, enlarged at the same 1.5 px stroke |

Also check each bold and linear navigation pair by eye. `setting-2` is a hexagonal nut in linear and a cog in bold, so its shape changes when the page becomes current.

---

## 3. Architecture

### 3.1 Folders

Keep the names already in the tree. Create a folder when its first file arrives.

```text
web/
  scripts/generate.ts      contract to types
  src/
    main.tsx  router.tsx
    api/                   client, schema.ts (generated), error handling
    auth/                  sign in, register, invitation, expired-session dialog
    onboarding/  shell/    first project; sidebar, header, palette, shortcuts
    organization/          projects, members, roles, audit log, general
    storage/
      buckets/  browser/  object/  preview/
    transfers/             queue, multipart, dock
    access/  activity/  account/
packages/ui/src/
  controls/  layout/  feedback/  table/  icons/  format/
```

- `packages/ui` knows nothing about the API, the router or permissions. A component that needs them lives in `web/`.
- Feature folders do not import from each other. Shared parts move to `api/`, `shell/` or `packages/ui`.
- Styling is CSS Modules plus one `@layer` order: reset, tokens, base, components, utilities. This settles the open point in section 16.2.
- Lint and format with Biome 2.6.12. Use Stylelint 18.3.0 for the rule against literal colours, radii, durations, shadows and z-index.

### 3.2 Types and client

- Keep `openapi-typescript` 7.13.0 on the root TypeScript 5.9.3. It needs the compiler API, and TypeScript 7.1.2 does not export one. The app itself is checked with 7.1.2.
- Commit `web/src/api/schema.ts`. CI runs the generator and fails on a difference.
- Use `openapi-fetch` 0.17.0 inside `api/client.ts`, with `baseUrl: "/api/v1"`. Today `request<T>(path)` accepts any path and any `T`, so a mistake in either compiles. Keep the existing wrappers for errors, offline and expired sessions around it.

### 3.3 Session and CSRF

- The session is an `HttpOnly` cookie. The app never reads, stores or logs a token.
- There is no CSRF token. The server checks `Sec-Fetch-Site` and `Origin`, so the app and the API must share one origin.
- **Never send `Authorization`.** That header overrides the cookie and turns the cross-origin check off.
- `401` during use opens the sign-in dialog over the page. If a different account signs in, drop all cached data and reload instead of continuing.
- `403` refetches `/me`, because the role may have changed.
- Logout answers with `Clear-Site-Data: "cache", "storage"`, which also deletes `parcel.preferences`. Read the preferences first, call logout, write only them back, then do a full page load of `/login`.
- Follow `next` only if it starts with `/`, does not start with `//` or `/\`, and still resolves to `location.origin`.
- Send `Idempotency-Key` on creating requests, and reuse the key only when retrying the same body after a network failure. Generate it with `crypto.getRandomValues`; `crypto.randomUUID` is missing on plain HTTP.
- Creating or rotating an API key is the exception. If that answer is lost, a retry returns `409 idempotency_secret_not_replayable`. Say that the key exists but its secret cannot be shown, and offer to rotate or revoke it.
- Secrets shown once live in component state only: not in the query cache, the URL, storage or a toast.

### 3.4 Routes

```text
/login  /register  /invite  /welcome  /orgs
/account/{profile,security,sessions,appearance,accessibility}
/$org/-/{projects,members,roles,credentials,audit,general}
/$org/$project
/$org/$project/storage
/$org/$project/storage/$bucket            ?prefix= &object=
/$org/$project/storage/$bucket/object     ?key=
/$org/$project/{access,settings}
```

- `-` cannot be a slug, so organization pages never collide with a project.
- **Keep prefixes and keys in the query string, not the path.** Keys may contain `//`, `?`, `#`, `%` and a trailing `/`.
- **Replace the router's search serializer.** By default it treats strings as JSON: the key `2024` is written as `?object=%222024%22`, and `usePage` then reads it back with the quotes. Tested replacement:

```ts
parseSearch: (text) => Object.fromEntries(new URLSearchParams(text)),
stringifySearch: (values) => {
  const text = new URLSearchParams(values).toString()
  return text ? `?${text}` : ""
},
```

- The server reserves no slugs, and a personal workspace takes its slug from the email address. `admin@…` or `login@…` can therefore produce a slug that is also an app route. Link to such an organization by its UUID, which the API accepts. Set Vite's `assetsDir` to `_app` for the same reason.
- Resolve slugs from `/me` and the project list once, in the route loader. Everything below uses UUIDs.

### 3.5 Data and cache

- One `QueryClient`, never persisted. Query keys are API paths with UUIDs, so invalidating a path prefix works as `refresh()` does now.
- Retry `GET` twice on `5xx` and `429`, and respect `Retry-After`. Do not retry other `4xx`. Retry a mutation only as described in 3.3.
- After a change, invalidate its list and its parent: an upload or deletion touches the object list and the bucket, whose usage changed.
- Do not poll object lists, and do not refetch them on window focus.
- Optimistic updates only where one field changes and can revert: a role, a name, a description. Never for deletion.

### 3.6 Errors

Map by problem `code`. Always keep `request_id` available to copy.

| Response | Interface |
| --- | --- |
| No response | Offline callout with the time of the last data. Writes disabled. Uploads wait |
| `401 unauthenticated` | Sign-in dialog; form input is kept |
| `403 permission_denied` | Names the permission and the owners, from the member list, which every role may read |
| `404 not_found` | "This does not exist, or you do not have access to it." Never claims which |
| `412`, `409` | The conflict in words, with Replace, Skip or Reload |
| `422` | `errors[]` passed to React Aria's `Form` as `validationErrors` |
| `429` | "Try again in N seconds", from `Retry-After` |
| `507 quota_exceeded`, `storage_full` | Danger callout; uploads disabled with the reason |
| `5xx` | "Parcel could not finish this", request ID, "Try again" |

Hide or disable controls from `permissions` in `/me`, but always handle the server's refusal as well.

### 3.7 Root attributes

- The attributes in section 16.3 are correct. The inline head script stays, and it must carry the CSP nonce.
- Preferences belong to this browser, in `parcel.preferences`. The contract has no preferences endpoint, so remove "Preferences sync to the account".
- `data-scope` is set by the shell from the matched route.
- Letter shortcuts do nothing while focus is inside a grid. React Aria uses letters there to jump to a row, and its `Table` does not let us turn that off. Also skip events with `defaultPrevented`.

### 3.8 Content security policy

`parcel-server` sends this with `index.html`, and `Cache-Control: no-store`, with a new nonce each time:

```text
default-src 'none'; script-src 'self' 'nonce-N'; style-src 'self' 'nonce-N';
font-src 'self'; connect-src 'self'; img-src 'self' data: CONTENT;
media-src CONTENT; frame-src CONTENT; manifest-src 'self';
form-action 'self'; base-uri 'none'; frame-ancestors 'none'
```

`CONTENT` is the content origin, and is left out when none is set. Also send `Cross-Origin-Opener-Policy: same-origin`, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`.

Set Vite's `html.cspNonce` to a placeholder that the server replaces. React Aria inserts `<style>` elements and reads the nonce from the `csp-nonce` meta tag that Vite writes, so no `'unsafe-inline'` is needed.

### 3.9 Performance budgets

JavaScript, gzip, in total for a first visit. The floors are measured with all React Aria locales included.

| Route | Measured floor (libraries only) | Budget |
| --- | --- | --- |
| Sign in and other stage pages | 108.6 KB | 160 KB |
| Workspace shell | 184.7 KB | 230 KB |
| Object browser | 269.0 KB | 320 KB |
| Any other lazy route | | 40 KB more than the shell |

- Split by route. Table, virtualizer and drag and drop load with the first page that has a table. The transfer engine loads on the first upload.
- Use `@react-aria/optimize-locales-plugin` 2.1.1 and keep only the locales Parcel ships.
- Scrolling 1,000 objects keeps fewer than 100 rows in the DOM.
- CI fails when a budget is exceeded.

---

## 4. Required changes to DESIGN.md

DESIGN.md was not edited. Until it is, these rules win.

### 4.1 Unsafe

| Section | Problem | Fix |
| --- | --- | --- |
| 13, permission denied | "Never a generic 404 for something that exists" would reveal hidden resources. The server answers `404` for both cases on purpose (ADR 0004) | Use the neutral `404` text from [3.6](#36-errors). Name a permission only on `403` |
| 15.5, previews | "The same authorised request as a download" puts user bytes on the app origin, and that endpoint always answers with an attachment | [1.4](#14-preview-safety) |
| 16.3, head script | An inline script without a nonce would force `'unsafe-inline'` | Nonce, as in [3.8](#38-content-security-policy) |

### 4.2 Contradicts the contract

| Section | Problem | Fix |
| --- | --- | --- |
| 11.4, 15.14 | Typed deletion of a non-empty bucket, project or organization. The server refuses with `bucket_not_empty`, `project_not_empty` or `organization_not_empty` | A dialog that says what is still inside and links to it. When empty, one plain confirmation |
| 12.2 | Paged lists are sorted by the server, and the header offers "Select all 12,480 matching". The API has neither | Sort only complete lists, as in [1.1](#11-table-engine). The header box selects loaded rows |
| 12.3, 14.3 | `F2` renames and dragging rows into a folder moves them. The API has neither operation | Leave both out |
| 15.5 | Folder deletion, multi-file download, select all matching, and filters by type or date do not exist | Leave them out. Bulk delete covers loaded, selected rows only and runs as a visible job with a result per row |
| 15.5 | Unfinished uploads show parts and size, but the list returns neither | Show key and start time. Load parts when a row is opened |
| 15.6, 15.13, 15.16 | Audit events cannot be filtered by project or resource | Leave out project Activity and the object's Activity tab. A key's page may filter by `actor_id`. Do not filter one loaded page and present it as complete. Only Owner and Admin have `audit:read` |
| 15.4 | Project quota, traffic, releases and CDN figures do not exist | Overview shows buckets with their own usage, real conditions such as a bucket near its quota, and setup steps. Add the rest with its API |
| 15.14 | Slugs cannot be changed, and the server sends no email | Show the slug read-only. Always say that the invitation link must be sent by hand |
| 15.13 | The key list has no project filter | Load all pages, then filter. Include organization-wide keys, marked as such, because they also reach the project |
| 13, 15.17 | No instance status page, picture, email verification, passkeys, second factor or notification settings | Leave them out |

### 4.3 Does not work as written

| Section | Problem | Fix |
| --- | --- | --- |
| 12.3, 15.5 | `Space` both selects a row and opens quick look | `Space` selects, `Ctrl Space` toggles, `Enter` opens. Drop quick look; the inspector has the preview |
| 14.5 | React Aria blocks text selection on pressable rows | Say "text can be selected everywhere except table rows", and offer Copy in the row menu and inspector |
| 14.4 | `u`, `c`, `g`, `[` and `]` collide with row search inside a grid | Inactive there, as in [3.7](#37-root-attributes). `Ctrl K` still works |
| 15.5 | `Ctrl L` takes the browser's address bar shortcut | Remove it. Put an "Edit path" button on the breadcrumb and in the palette |
| 14.3 | React Aria's table has no selection by dragging a rectangle | Leave it out. `Shift` with click or arrows covers it |

---

## 5. Requests to the backend

In order of value to the web app. None may be worked around by weakening a control.

1. **Serve the web app** from `parcel-server`: embedded files, fallback to `index.html`, and the policy in [3.8](#38-content-security-policy). Unknown paths currently answer `404 no_such_route`.
2. Audit filters `project_id` and `resource_id`.
3. In `/auth/config` or `/me`: the content origin, whether it is isolated, and the maximum upload size.
4. Batch preview URLs that do not count as `object.presign`. This unlocks Grid view.
5. Reserved slugs for app routes.

Later: `If-None-Match` when completing a multipart upload; part count and size in the upload list; prefix deletion as a server job; `Retry-After` in the contract; server-side sorting.

---

## 6. Corrections to code already in the tree

Snapshot of 2026-12-27. Check whether each still applies.

| File | Problem | Fix |
| --- | --- | --- |
| `web/src/shell/location.ts` | Reads `searchStr` with `URLSearchParams`, but the router writes JSON-quoted strings | Serializer in [3.4](#34-routes) |
| `web/vite.config.ts` | The target `http://127.0.0.1:8080` is the content host in the Compose defaults, so API calls get `404`. Without Compose they get `421 unknown_host` | Default to `http://localhost:8080` |
| `web/vite.config.ts` | Proxying `/c/` puts user content on the app's origin in development | Remove that entry |
| `web/vite.config.ts`, `web/index.html` | No nonce for the inline script | `html.cspNonce` |
| `packages/ui/src/controls/Button.tsx` | `Copy` always fails on plain HTTP, where `navigator.clipboard` does not exist | Fall back to a temporary `<textarea>` and `document.execCommand("copy")` |
| `packages/ui/src/controls/Button.tsx` | The seam lacks `vector-effect` and a forced-colours rule. The spinner appears beside the arrow | [1.9](#19-two-piece-stage-button) |
| `packages/ui/src/icons/glyphs.tsx` | All three styles for all icons | [1.6](#16-icon-registry) |

---

## 7. Summary

1. DESIGN.md can be built. Three points are unsafe as written and must change: `404` wording, previews on the app origin, and the inline script without a nonce.
2. React Aria owns tables, selection and virtualization; TanStack Table only describes columns. Public pages come from Go templates, later.
3. Colours stay, type and control sizes move to `rem`, the stage button and custom accent are approved, and `tick` and `close` are the only glyphs outside Iconsax.
4. Fix two bugs in the tree now: the router's search serializer and the development proxy target.
5. The backend's first job for the web app is to serve it with the policy in 3.8. Project activity and Grid view wait for new API support.
