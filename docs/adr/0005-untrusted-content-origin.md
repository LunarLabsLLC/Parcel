# ADR 0005: A separate origin for uploaded content

- Status: accepted and implemented
- Date: 2026-12-27. Previews changed the same day, see [Previews in the web app](#previews-in-the-web-app). [Share links](0008-sharing.md) were added later the same day

## Context

People upload HTML, SVG and PDF files. If a browser renders one of those on the same origin as the Parcel app, a script inside it can act as the signed-in user. Filtering file types does not fix this reliably.

## Decision

Uploaded content has its own origin, `PARCEL_CONTENT_URL`. The app and the API use `PARCEL_PUBLIC_URL`.

| | App origin | Content origin |
| --- | --- | --- |
| Serves | API, web app, `/report` | `/c/{bucket ID}/{key}`, `/s/{link}` and `POST /preview-session` |
| Cookies | Session cookie | Preview cookie, for previews only. A cookie for each share link with a password. Never the session cookie |
| Access | Session or API key | Public bucket, signed URL, share link, or preview URL with its cookie |
| Cross-origin reads | Refused | Allowed (`Access-Control-Allow-Origin: *`), without credentials |

When both are different hosts, each path works only on its own host. A request for any other host gets `421`.

### Protection on every content response

- `Content-Security-Policy: sandbox; default-src 'none'; …` stops scripts and forms even when a file is opened directly.
- `X-Content-Type-Options: nosniff` keeps the browser to the stored type.
- Only images, audio, video, plain text and PDF are shown in the browser. Everything else, including HTML, is a download.
- `Referrer-Policy: no-referrer` keeps signed URLs out of referrer headers.
- `Access-Control-Allow-Origin: *` is needed for more than downloads by scripts. The sandbox gives a page an opaque origin, and Chromium refuses to play audio and video there without this header.

### When a file cannot be shown

A browser gets a small page of Parcel's own: "This file is not available" with `404`, "This file is being checked" with `503`, "Public sharing is turned off on this server." with `403`, or "This link no longer works" with `403` for a signed URL whose signature is expired or wrong, whose key was revoked, or that the sharing settings or a link with a password stopped. It has no script and no cookie, and the same policy as above. Programs get a problem document. The page never says whether the file is missing, private or blocked, or why a signed URL was stopped.

The `503` page links to its own address, so a signed link keeps its signature. The sandbox lets this link work; checked in Chromium and Firefox. The page and `Retry-After` name the same time. It starts at 5 seconds and grows to 10 minutes while no scanner answers.

These pages use the system font and load nothing.

### The page of a share link

`/s/{link}` is a page of Parcel's own on the content origin, so it is the one page there without the sandbox: it needs a form for the password. Its policy allows no script at all, its own style by hash, and fonts, images, media and forms from the content origin only. Nobody can put it in a frame.

For this page the content origin also serves the fonts and the icon of Parcel, at the same `/report/{version}/…` addresses as the app origin. They are public files that never change under their address. Every other path of the app stays `404` there.

For a link with a password, the page sets a cookie that opens this one link for an hour. It is `Secure`, `HttpOnly` and `SameSite=Strict`, belongs to the content host alone and has the path of the link. [ADR 0008](0008-sharing.md#password) says what is in it and what ends it.

The page never contains a file as HTML. Text is escaped, SVG files are images, and the file itself comes from `/s/{link}/raw` with the full protection above. [ADR 0008](0008-sharing.md) has the rest.

### When there is only one host

If `PARCEL_CONTENT_URL` is not set, content is served from the app origin, always as a download and with the same policy. Parcel logs a warning at startup. Downloads through the authenticated API are always attachments, whatever the configuration.

### Choosing the content host

Best is a different registrable domain, for example `parcel.example.com` for the app and `parcel-content.example` for files. A sibling subdomain also works: the session cookie has the `__Host-` prefix on HTTPS and is not sent there, and cross-site checks refuse requests that change something, including requests from sibling subdomains. A separate domain also protects against anything else on the parent domain that uses broad cookies.

For local use, `http://localhost:8080` and `http://127.0.0.1:8080` are different origins, which is what the Compose file does.

### Signed URLs

A signed URL allows one method on one key until it expires, for at most seven days. An upload URL can also fix the content type and a maximum size. The signature is an HMAC-SHA-256 with a key derived from `PARCEL_SECRET_KEY`.

A signed URL made with an API key [ends with this key](0010-roles-teams-service-accounts.md#signed-urls-made-with-a-key). One made with a session keeps working until it expires, even if the person who made it loses access. To stop one early, delete the object, or replace `PARCEL_SECRET_KEY` without keeping the previous key, which ends every signed URL on the instance.

### Previews in the web app

The web app shows files only through URLs on the content origin, in `<img>`, `<audio>`, `<video>` and `<iframe>`. It never puts a file from the app origin into a page.

A preview is for the member who asked for it. It is not a link to share, so the operator's [rules for public exposure](0007-content-moderation.md#public-exposure) do not apply. In return, a copied URL must be useless to anyone else. The URL alone cannot ensure that, and the session cookie does not exist on the content origin. So a preview needs two things: **the URL and a cookie of its own**.

1. The app calls `POST …/previews` for up to 100 files. This needs a signed-in session with `object:read`. API keys are refused.
2. The answer has the URLs and a token for the session. The app sends the token to `POST /preview-session` on the content origin, which stores it as a cookie.
3. The browser loads the URLs and sends the cookie by itself.

Each request for a preview is checked in this order. Nothing about the file is looked up before the first three pass.

| Check | Fails for |
| --- | --- |
| The cookie is present, signed by Parcel and not expired | Anyone who only has the URL |
| The signature of the URL matches this method, bucket, file, expiry **and the session in the cookie** | Another user, and the same user in another browser |
| The session still exists, and the account is not disabled | After sign-out, a remote sign-out, or a password change elsewhere |
| The user may still read this bucket, by the same rules as the API | A removed member, a suspended organization. The bucket belongs to one project, so this also ties the URL to the project |
| The file is not flagged or quarantined | Files the moderation has stopped |

- URL, token and cookie last 15 minutes.
- The answer carries `Cache-Control: private, no-store` and the same protection as every other file.
- Every refusal by the first three checks looks the same: `403 preview_session_required`. An expired URL answers `403 signature_expired`.
- Previews write no audit event, because reading through the API writes none either.
- Without a separate content origin the call answers `409`.

**The cookie** is `HttpOnly`, and scripts in uploaded files do not run anyway. It allows nothing without a matching URL. `/preview-session` accepts only requests that the browser marks as coming from the app, so another site cannot plant a cookie.

| `PARCEL_CONTENT_URL` | Cookie | Works when |
| --- | --- | --- |
| `https://…` | `__Host-parcel_preview`, `Secure`, `SameSite=None`, `Partitioned` | Always, in browsers with [partitioned cookies](https://developer.mozilla.org/en-US/docs/Web/Privacy/Guides/Third-party_cookies/Partitioned_cookies). Without them, on a sibling subdomain of the app |
| `http://localhost…`, `http://127.0.0.1…` | `parcel_preview`, `Secure`, `SameSite=None`, `Partitioned` | The browser accepts `Secure` cookies from the own computer |
| Other `http://…` | `parcel_preview`, `SameSite=Lax` | App and content share a registrable domain, such as `parcel.example.lan` and `files.example.lan` |

`Partitioned` means that the browser keeps the cookie only for pages of the app. If a browser refuses it, previews do not load and downloads still work.

The app's own policy lists the content origin for images, media and frames, and the single address `/preview-session` for scripts. It allows nothing else outside the app.

**Not chosen**

- **Check only that the session behind the URL is still alive.** No cookie, but the URL would work for anyone until the member signs out.
- **Load files with a script and show them as `blob:` addresses.** No cookie either, but a `blob:` address belongs to the app origin. A frame with an uploaded file would then run there.
- **Bind the URL to an IP address.** People in one office share an address, and phones change theirs.

## Consequences

- A production setup needs two hostnames and certificates for both.
- Previews need two requests before the first file. The second one is a signature check without the database.
- A preview is made for a page of the app. In a tab of its own it works in some browsers and not in others.
- Pictures and videos that were already shown can stay in the memory of that browser after sign-out. The server refuses every new request.
- HTML pages in a bucket cannot be hosted as a website this way. Site hosting would need an origin per bucket and its own decision.
- Custom domains on the edge keep the same rules: a zone's hostname never serves the Parcel app.

## Evidence

`backend/internal/httpapi/content_test.go` and `server_test.go` cover the host separation, headers, forced downloads, signatures and the single-host fallback. `shares_test.go` covers the same for share links: `TestSharedFilesAreInert`, `TestSharesOnOneOriginAreDownloads`. `previews_test.go` covers previews: `TestPreviews`, `TestPreviewsBelongToOneSession`, `TestPreviewSessionStartsOnlyFromTheApp`. `signing`: `TestPreviewWorksForOneViewer`, `TestViewerToken`.

Checked by hand on 2026-12-27 with these headers: PNG, SVG, PDF, WebM and MP4 display in Chromium and Firefox, Ogg audio and plain text in Chromium. A script inside the SVG did not run. Safari has not been checked.

Previews checked by script on 2026-12-27 in Chromium 154 and Firefox 142, against the built server and its own policy, with public exposure `allowed`. Chromium on `localhost` was also checked with the closed default, where previews loaded and a signed link was refused:

| Setup | Chromium | Firefox |
| --- | --- | --- |
| `http://localhost` and `http://127.0.0.1` | Works, also with third-party cookies blocked | Works |
| HTTPS on two unrelated domains | Works with third-party cookies blocked | Works |
| Plain HTTP on two sibling hosts | Works | Not checked |

"Works" means: an image, a video and a text file loaded, the image did not load before `/preview-session`, a second browser got `403`, and the server answered `403` after sign-out. The PDF was served, but Firefox did not report it as loaded, and did the same with a plain signed URL. After sign-out Chromium and Firefox still played the video they had shown before, without asking the server. **Safari has not been checked.**
