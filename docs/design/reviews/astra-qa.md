# Parcel web interface review

27 December 2026 · Chromium · [Design critique](astra-critique.md) · [Engineering decisions](opus-feasibility.md) · [Screenshot index](#screenshot-index)

Start with the [desktop file list](screens/objects-1440-light.png), [tablet inspector](screens/details-1024-dark.png) and [phone grid](screens/grid-390-light.png). The review covers a running Parcel instance with synthetic accounts and files in disposable PostgreSQL and filesystem storage. The browser used the Vite development server and the embedded production app at different stages of the review. No service responses were mocked.

## What passed

| Check | Evidence |
| --- | --- |
| Remote build | The dedicated parcel-web InstaBox ran the frozen install with scripts disabled, OpenAPI regeneration and byte comparison, TypeScript 7.1.2 with no emit, Vite 8.4.6 and the Go build with embedded web assets. Vite reported 152.08 kB gzip for the initial JavaScript chunk. |
| Transfer tests | Bun ran four tests with 18 assertions. They cover literal object keys, simple versus multipart selection, part-size boundaries and verification of saved parts before resuming. |
| Identity and access | Created an account and its first project, signed out and back in, switched organizations and projects, and recovered a session from Activity. A second user exercised a permission denial. Created, revealed, hid and revoked an API key. The evidence contains only the masked state. |
| Storage | Created and deleted buckets, changed visibility and quota, and checked nonempty deletion. Tested a file drop, conflict skip, an unfinished upload, pause and resume, individual and bulk deletion, metadata edits and a named download. A fresh 17,825,915-byte multipart upload returned the expected size and a composite checksum. |
| Links and previews | The copied public URL and the signed download each returned HTTP 200. Four private image previews loaded from a separate content origin under the embedded server's security policy. The signed URL capture ends before issuance. |
| Activity and preferences | The project filter returned five bucket creation events. Switched to organization scope, opened event details and cleared filters. Compact density, reduced motion and a custom accent survived navigation. |
| Large directories | With 1,001 API-created files, the browser rendered 28 rows at entry and 22 at the end of the first 1,000. The next page contained file 1,001. Searching from that page discarded the cursor and found all nine matching keys. |
| Keyboard and accessibility | Space selected the focused file, Enter opened its inspector, Escape dismissed it, and Ctrl+K focused the search input. The remote axe-core scan reported zero violations with WCAG 2.0 A/AA, 2.1 A/AA and 2.2 AA tags on sign-in, overview, settings, key creation, activity, buckets, the desktop and phone lists, and the phone inspector. |
| Recovery | Verified missing-resource and permission messages, offline recovery, session reauthentication and a nonempty bucket safeguard. A missing-key check before upload returns an expected 404 for a new name. |

## Changes after inspection

1. Fixed a redirect loop during onboarding, retained literal query values such as numeric keys and kept the organization picker usable when switching projects.
2. Fixed clipped actions at 320 px, restored visible selection marks and measured the virtual row height at the active density. Complete directories group folders across API pages. Larger ones retain key order and limit search to a prefix.
3. Kept the inspector out of the focus order while an action dialog is active, removed duplicate command IDs and kept the token masked during capture.
4. Corrected drag targets, quota feedback and the empty browser controls. Checked the transfer dock at phone width and kept preview requests off the management origin.
5. Split the session, authenticated shell, table and transfer code out of the initial route. The initial JavaScript chunk fell from 248.43 to 152.08 kB gzip.

## Boundaries

- CDN, Registries, Releases, Sharing and Analytics have no corresponding API areas in this slice. They are absent from navigation. Folder deletion, bulk downloads, slug editing and sorting or type filtering of incomplete directories remain unavailable.
- Multipart completion lacks a conditional write. Existence checks before initiation and completion narrow the replacement window. A concurrent write can still win between the final check and completion.
- Preferences live in the current browser. The shared token generator still emits pixel sizes for type and controls. The token owner can apply the rem conversion described in [section 1.8](opus-feasibility.md#18-pixels-or-rem).
- The screenshots are Chromium viewport captures, including phone and tablet sizes. Safari, Firefox, physical devices and screen readers remain unverified. Automated checks alone cannot establish WCAG 2.2 AA conformance. The screenshots await visual approval.

## Screenshot index

Each standard row links to Light and Dark at 1440 × 900, 1024 × 900, 834 × 1112 and 390 × 844. The extra tablet width shows the collapsed rail. The compact and additional theme passes appear at the end. I inspected all 408 captures in groups and opened individual screenshots for closer review. The browser, both API processes, Vite, the database and the three forwarded ports were closed after the review.

### Account and navigation

| View | 1440 | 1024 | 834 | 390 |
| --- | --- | --- | --- | --- |
| First administrator | [Light](screens/setup-1440-light.png) · [Dark](screens/setup-1440-dark.png) | [Light](screens/setup-1024-light.png) · [Dark](screens/setup-1024-dark.png) | [Light](screens/setup-834-light.png) · [Dark](screens/setup-834-dark.png) | [Light](screens/setup-390-light.png) · [Dark](screens/setup-390-dark.png) |
| Sign up | [Light](screens/register-1440-light.png) · [Dark](screens/register-1440-dark.png) | [Light](screens/register-1024-light.png) · [Dark](screens/register-1024-dark.png) | [Light](screens/register-834-light.png) · [Dark](screens/register-834-dark.png) | [Light](screens/register-390-light.png) · [Dark](screens/register-390-dark.png) |
| Sign in | [Light](screens/login-1440-light.png) · [Dark](screens/login-1440-dark.png) | [Light](screens/login-1024-light.png) · [Dark](screens/login-1024-dark.png) | [Light](screens/login-834-light.png) · [Dark](screens/login-834-dark.png) | [Light](screens/login-390-light.png) · [Dark](screens/login-390-dark.png) |
| Session expired | [Light](screens/expired-1440-light.png) · [Dark](screens/expired-1440-dark.png) | [Light](screens/expired-1024-light.png) · [Dark](screens/expired-1024-dark.png) | [Light](screens/expired-834-light.png) · [Dark](screens/expired-834-dark.png) | [Light](screens/expired-390-light.png) · [Dark](screens/expired-390-dark.png) |
| Personal workspace | [Light](screens/welcome-1440-light.png) · [Dark](screens/welcome-1440-dark.png) | [Light](screens/welcome-1024-light.png) · [Dark](screens/welcome-1024-dark.png) | [Light](screens/welcome-834-light.png) · [Dark](screens/welcome-834-dark.png) | [Light](screens/welcome-390-light.png) · [Dark](screens/welcome-390-dark.png) |
| First project | [Light](screens/project-1440-light.png) · [Dark](screens/project-1440-dark.png) | [Light](screens/project-1024-light.png) · [Dark](screens/project-1024-dark.png) | [Light](screens/project-834-light.png) · [Dark](screens/project-834-dark.png) | [Light](screens/project-390-light.png) · [Dark](screens/project-390-dark.png) |
| Choose organization | [Light](screens/organizations-1440-light.png) · [Dark](screens/organizations-1440-dark.png) | [Light](screens/organizations-1024-light.png) · [Dark](screens/organizations-1024-dark.png) | [Light](screens/organizations-834-light.png) · [Dark](screens/organizations-834-dark.png) | [Light](screens/organizations-390-light.png) · [Dark](screens/organizations-390-dark.png) |
| Switch project | [Light](screens/switcher-1440-light.png) · [Dark](screens/switcher-1440-dark.png) | [Light](screens/switcher-1024-light.png) · [Dark](screens/switcher-1024-dark.png) | [Light](screens/switcher-834-light.png) · [Dark](screens/switcher-834-dark.png) | [Light](screens/switcher-390-light.png) · [Dark](screens/switcher-390-dark.png) |
| Additional project | [Light](screens/another-project-1440-light.png) · [Dark](screens/another-project-1440-dark.png) | [Light](screens/another-project-1024-light.png) · [Dark](screens/another-project-1024-dark.png) | [Light](screens/another-project-834-light.png) · [Dark](screens/another-project-834-dark.png) | [Light](screens/another-project-390-light.png) · [Dark](screens/another-project-390-dark.png) |
| Command search | [Light](screens/search-1440-light.png) · [Dark](screens/search-1440-dark.png) | [Light](screens/search-1024-light.png) · [Dark](screens/search-1024-dark.png) | [Light](screens/search-834-light.png) · [Dark](screens/search-834-dark.png) | [Light](screens/search-390-light.png) · [Dark](screens/search-390-dark.png) |
| Keyboard shortcuts | [Light](screens/shortcuts-1440-light.png) · [Dark](screens/shortcuts-1440-dark.png) | [Light](screens/shortcuts-1024-light.png) · [Dark](screens/shortcuts-1024-dark.png) | [Light](screens/shortcuts-834-light.png) · [Dark](screens/shortcuts-834-dark.png) | [Light](screens/shortcuts-390-light.png) · [Dark](screens/shortcuts-390-dark.png) |
| Phone navigation | — | — | — | [Light](screens/navigation-390-light.png) · [Dark](screens/navigation-390-dark.png) |

### Project and access

| View | 1440 | 1024 | 834 | 390 |
| --- | --- | --- | --- | --- |
| New project | [Light](screens/overview-empty-1440-light.png) · [Dark](screens/overview-empty-1440-dark.png) | [Light](screens/overview-empty-1024-light.png) · [Dark](screens/overview-empty-1024-dark.png) | [Light](screens/overview-empty-834-light.png) · [Dark](screens/overview-empty-834-dark.png) | [Light](screens/overview-empty-390-light.png) · [Dark](screens/overview-empty-390-dark.png) |
| Project overview | [Light](screens/overview-1440-light.png) · [Dark](screens/overview-1440-dark.png) | [Light](screens/overview-1024-light.png) · [Dark](screens/overview-1024-dark.png) | [Light](screens/overview-834-light.png) · [Dark](screens/overview-834-dark.png) | [Light](screens/overview-390-light.png) · [Dark](screens/overview-390-dark.png) |
| No API keys | [Light](screens/keys-empty-1440-light.png) · [Dark](screens/keys-empty-1440-dark.png) | [Light](screens/keys-empty-1024-light.png) · [Dark](screens/keys-empty-1024-dark.png) | [Light](screens/keys-empty-834-light.png) · [Dark](screens/keys-empty-834-dark.png) | [Light](screens/keys-empty-390-light.png) · [Dark](screens/keys-empty-390-dark.png) |
| Create API key | [Light](screens/create-key-1440-light.png) · [Dark](screens/create-key-1440-dark.png) | [Light](screens/create-key-1024-light.png) · [Dark](screens/create-key-1024-dark.png) | [Light](screens/create-key-834-light.png) · [Dark](screens/create-key-834-dark.png) | [Light](screens/create-key-390-light.png) · [Dark](screens/create-key-390-dark.png) |
| One-time reveal, masked | [Light](screens/token-masked-1440-light.png) · [Dark](screens/token-masked-1440-dark.png) | [Light](screens/token-masked-1024-light.png) · [Dark](screens/token-masked-1024-dark.png) | [Light](screens/token-masked-834-light.png) · [Dark](screens/token-masked-834-dark.png) | [Light](screens/token-masked-390-light.png) · [Dark](screens/token-masked-390-dark.png) |
| API keys | [Light](screens/keys-1440-light.png) · [Dark](screens/keys-1440-dark.png) | [Light](screens/keys-1024-light.png) · [Dark](screens/keys-1024-dark.png) | [Light](screens/keys-834-light.png) · [Dark](screens/keys-834-dark.png) | [Light](screens/keys-390-light.png) · [Dark](screens/keys-390-dark.png) |
| Key details | [Light](screens/key-details-1440-light.png) · [Dark](screens/key-details-1440-dark.png) | [Light](screens/key-details-1024-light.png) · [Dark](screens/key-details-1024-dark.png) | [Light](screens/key-details-834-light.png) · [Dark](screens/key-details-834-dark.png) | [Light](screens/key-details-390-light.png) · [Dark](screens/key-details-390-dark.png) |
| Revoke key | [Light](screens/revoke-key-1440-light.png) · [Dark](screens/revoke-key-1440-dark.png) | [Light](screens/revoke-key-1024-light.png) · [Dark](screens/revoke-key-1024-dark.png) | [Light](screens/revoke-key-834-light.png) · [Dark](screens/revoke-key-834-dark.png) | [Light](screens/revoke-key-390-light.png) · [Dark](screens/revoke-key-390-dark.png) |

### Buckets

| View | 1440 | 1024 | 834 | 390 |
| --- | --- | --- | --- | --- |
| No buckets | [Light](screens/storage-empty-1440-light.png) · [Dark](screens/storage-empty-1440-dark.png) | [Light](screens/storage-empty-1024-light.png) · [Dark](screens/storage-empty-1024-dark.png) | [Light](screens/storage-empty-834-light.png) · [Dark](screens/storage-empty-834-dark.png) | [Light](screens/storage-empty-390-light.png) · [Dark](screens/storage-empty-390-dark.png) |
| Bucket list | [Light](screens/buckets-1440-light.png) · [Dark](screens/buckets-1440-dark.png) | [Light](screens/buckets-1024-light.png) · [Dark](screens/buckets-1024-dark.png) | [Light](screens/buckets-834-light.png) · [Dark](screens/buckets-834-dark.png) | [Light](screens/buckets-390-light.png) · [Dark](screens/buckets-390-dark.png) |
| Create bucket | [Light](screens/create-bucket-1440-light.png) · [Dark](screens/create-bucket-1440-dark.png) | [Light](screens/create-bucket-1024-light.png) · [Dark](screens/create-bucket-1024-dark.png) | [Light](screens/create-bucket-834-light.png) · [Dark](screens/create-bucket-834-dark.png) | [Light](screens/create-bucket-390-light.png) · [Dark](screens/create-bucket-390-dark.png) |
| Visibility and quota | [Light](screens/edit-bucket-1440-light.png) · [Dark](screens/edit-bucket-1440-dark.png) | [Light](screens/edit-bucket-1024-light.png) · [Dark](screens/edit-bucket-1024-dark.png) | [Light](screens/edit-bucket-834-light.png) · [Dark](screens/edit-bucket-834-dark.png) | [Light](screens/edit-bucket-390-light.png) · [Dark](screens/edit-bucket-390-dark.png) |
| Delete empty bucket | [Light](screens/delete-bucket-1440-light.png) · [Dark](screens/delete-bucket-1440-dark.png) | [Light](screens/delete-bucket-1024-light.png) · [Dark](screens/delete-bucket-1024-dark.png) | [Light](screens/delete-bucket-834-light.png) · [Dark](screens/delete-bucket-834-dark.png) | [Light](screens/delete-bucket-390-light.png) · [Dark](screens/delete-bucket-390-dark.png) |
| Nonempty bucket | [Light](screens/bucket-not-empty-1440-light.png) · [Dark](screens/bucket-not-empty-1440-dark.png) | [Light](screens/bucket-not-empty-1024-light.png) · [Dark](screens/bucket-not-empty-1024-dark.png) | [Light](screens/bucket-not-empty-834-light.png) · [Dark](screens/bucket-not-empty-834-dark.png) | [Light](screens/bucket-not-empty-390-light.png) · [Dark](screens/bucket-not-empty-390-dark.png) |

### Files and transfers

| View | 1440 | 1024 | 834 | 390 |
| --- | --- | --- | --- | --- |
| Empty bucket | [Light](screens/browser-empty-1440-light.png) · [Dark](screens/browser-empty-1440-dark.png) | [Light](screens/browser-empty-1024-light.png) · [Dark](screens/browser-empty-1024-dark.png) | [Light](screens/browser-empty-834-light.png) · [Dark](screens/browser-empty-834-dark.png) | [Light](screens/browser-empty-390-light.png) · [Dark](screens/browser-empty-390-dark.png) |
| List view | [Light](screens/objects-1440-light.png) · [Dark](screens/objects-1440-dark.png) | [Light](screens/objects-1024-light.png) · [Dark](screens/objects-1024-dark.png) | [Light](screens/objects-834-light.png) · [Dark](screens/objects-834-dark.png) | [Light](screens/objects-390-light.png) · [Dark](screens/objects-390-dark.png) |
| Grid view | [Light](screens/grid-1440-light.png) · [Dark](screens/grid-1440-dark.png) | [Light](screens/grid-1024-light.png) · [Dark](screens/grid-1024-dark.png) | [Light](screens/grid-834-light.png) · [Dark](screens/grid-834-dark.png) | [Light](screens/grid-390-light.png) · [Dark](screens/grid-390-dark.png) |
| Folder navigation | [Light](screens/prefix-1440-light.png) · [Dark](screens/prefix-1440-dark.png) | [Light](screens/prefix-1024-light.png) · [Dark](screens/prefix-1024-dark.png) | [Light](screens/prefix-834-light.png) · [Dark](screens/prefix-834-dark.png) | [Light](screens/prefix-390-light.png) · [Dark](screens/prefix-390-dark.png) |
| No matches | [Light](screens/no-results-1440-light.png) · [Dark](screens/no-results-1440-dark.png) | [Light](screens/no-results-1024-light.png) · [Dark](screens/no-results-1024-dark.png) | [Light](screens/no-results-834-light.png) · [Dark](screens/no-results-834-dark.png) | [Light](screens/no-results-390-light.png) · [Dark](screens/no-results-390-dark.png) |
| Object details | [Light](screens/details-1440-light.png) · [Dark](screens/details-1440-dark.png) | [Light](screens/details-1024-light.png) · [Dark](screens/details-1024-dark.png) | [Light](screens/details-834-light.png) · [Dark](screens/details-834-dark.png) | [Light](screens/details-390-light.png) · [Dark](screens/details-390-dark.png) |
| Media preview | [Light](screens/preview-1440-light.png) · [Dark](screens/preview-1440-dark.png) | [Light](screens/preview-1024-light.png) · [Dark](screens/preview-1024-dark.png) | [Light](screens/preview-834-light.png) · [Dark](screens/preview-834-dark.png) | [Light](screens/preview-390-light.png) · [Dark](screens/preview-390-dark.png) |
| Edit metadata | [Light](screens/edit-metadata-1440-light.png) · [Dark](screens/edit-metadata-1440-dark.png) | [Light](screens/edit-metadata-1024-light.png) · [Dark](screens/edit-metadata-1024-dark.png) | [Light](screens/edit-metadata-834-light.png) · [Dark](screens/edit-metadata-834-dark.png) | [Light](screens/edit-metadata-390-light.png) · [Dark](screens/edit-metadata-390-dark.png) |
| Public URL | [Light](screens/public-url-1440-light.png) · [Dark](screens/public-url-1440-dark.png) | [Light](screens/public-url-1024-light.png) · [Dark](screens/public-url-1024-dark.png) | [Light](screens/public-url-834-light.png) · [Dark](screens/public-url-834-dark.png) | [Light](screens/public-url-390-light.png) · [Dark](screens/public-url-390-dark.png) |
| Create signed URL | [Light](screens/signed-url-1440-light.png) · [Dark](screens/signed-url-1440-dark.png) | [Light](screens/signed-url-1024-light.png) · [Dark](screens/signed-url-1024-dark.png) | [Light](screens/signed-url-834-light.png) · [Dark](screens/signed-url-834-dark.png) | [Light](screens/signed-url-390-light.png) · [Dark](screens/signed-url-390-dark.png) |
| Transfer progress | [Light](screens/transfers-1440-light.png) · [Dark](screens/transfers-1440-dark.png) | [Light](screens/transfers-1024-light.png) · [Dark](screens/transfers-1024-dark.png) | [Light](screens/transfers-834-light.png) · [Dark](screens/transfers-834-dark.png) | [Light](screens/transfers-390-light.png) · [Dark](screens/transfers-390-dark.png) |
| Unfinished upload | [Light](screens/unfinished-1440-light.png) · [Dark](screens/unfinished-1440-dark.png) | [Light](screens/unfinished-1024-light.png) · [Dark](screens/unfinished-1024-dark.png) | [Light](screens/unfinished-834-light.png) · [Dark](screens/unfinished-834-dark.png) | [Light](screens/unfinished-390-light.png) · [Dark](screens/unfinished-390-dark.png) |
| Name conflict | [Light](screens/conflict-1440-light.png) · [Dark](screens/conflict-1440-dark.png) | [Light](screens/conflict-1024-light.png) · [Dark](screens/conflict-1024-dark.png) | [Light](screens/conflict-834-light.png) · [Dark](screens/conflict-834-dark.png) | [Light](screens/conflict-390-light.png) · [Dark](screens/conflict-390-dark.png) |
| Delete one file | [Light](screens/delete-object-1440-light.png) · [Dark](screens/delete-object-1440-dark.png) | [Light](screens/delete-object-1024-light.png) · [Dark](screens/delete-object-1024-dark.png) | [Light](screens/delete-object-834-light.png) · [Dark](screens/delete-object-834-dark.png) | [Light](screens/delete-object-390-light.png) · [Dark](screens/delete-object-390-dark.png) |
| Delete selected files | [Light](screens/delete-many-1440-light.png) · [Dark](screens/delete-many-1440-dark.png) | [Light](screens/delete-many-1024-light.png) · [Dark](screens/delete-many-1024-dark.png) | [Light](screens/delete-many-834-light.png) · [Dark](screens/delete-many-834-dark.png) | [Light](screens/delete-many-390-light.png) · [Dark](screens/delete-many-390-dark.png) |
| Deletion result | [Light](screens/deleted-1440-light.png) · [Dark](screens/deleted-1440-dark.png) | [Light](screens/deleted-1024-light.png) · [Dark](screens/deleted-1024-dark.png) | [Light](screens/deleted-834-light.png) · [Dark](screens/deleted-834-dark.png) | [Light](screens/deleted-390-light.png) · [Dark](screens/deleted-390-dark.png) |

### Activity, settings and recovery

| View | 1440 | 1024 | 834 | 390 |
| --- | --- | --- | --- | --- |
| Audit log | [Light](screens/activity-1440-light.png) · [Dark](screens/activity-1440-dark.png) | [Light](screens/activity-1024-light.png) · [Dark](screens/activity-1024-dark.png) | [Light](screens/activity-834-light.png) · [Dark](screens/activity-834-dark.png) | [Light](screens/activity-390-light.png) · [Dark](screens/activity-390-dark.png) |
| Filtered events | [Light](screens/audit-filtered-1440-light.png) · [Dark](screens/audit-filtered-1440-dark.png) | [Light](screens/audit-filtered-1024-light.png) · [Dark](screens/audit-filtered-1024-dark.png) | [Light](screens/audit-filtered-834-light.png) · [Dark](screens/audit-filtered-834-dark.png) | [Light](screens/audit-filtered-390-light.png) · [Dark](screens/audit-filtered-390-dark.png) |
| Event details | [Light](screens/audit-details-1440-light.png) · [Dark](screens/audit-details-1440-dark.png) | [Light](screens/audit-details-1024-light.png) · [Dark](screens/audit-details-1024-dark.png) | [Light](screens/audit-details-834-light.png) · [Dark](screens/audit-details-834-dark.png) | [Light](screens/audit-details-390-light.png) · [Dark](screens/audit-details-390-dark.png) |
| Appearance | [Light](screens/settings-1440-light.png) · [Dark](screens/settings-1440-dark.png) | [Light](screens/settings-1024-light.png) · [Dark](screens/settings-1024-dark.png) | [Light](screens/settings-834-light.png) · [Dark](screens/settings-834-dark.png) | [Light](screens/settings-390-light.png) · [Dark](screens/settings-390-dark.png) |
| Custom accent and density | [Light](screens/appearance-1440-light.png) · [Dark](screens/appearance-1440-dark.png) | [Light](screens/appearance-1024-light.png) · [Dark](screens/appearance-1024-dark.png) | [Light](screens/appearance-834-light.png) · [Dark](screens/appearance-834-dark.png) | [Light](screens/appearance-390-light.png) · [Dark](screens/appearance-390-dark.png) |
| Permission denied | [Light](screens/permission-1440-light.png) · [Dark](screens/permission-1440-dark.png) | [Light](screens/permission-1024-light.png) · [Dark](screens/permission-1024-dark.png) | [Light](screens/permission-834-light.png) · [Dark](screens/permission-834-dark.png) | [Light](screens/permission-390-light.png) · [Dark](screens/permission-390-dark.png) |
| Offline | [Light](screens/offline-1440-light.png) · [Dark](screens/offline-1440-dark.png) | [Light](screens/offline-1024-light.png) · [Dark](screens/offline-1024-dark.png) | [Light](screens/offline-834-light.png) · [Dark](screens/offline-834-dark.png) | [Light](screens/offline-390-light.png) · [Dark](screens/offline-390-dark.png) |
| Unavailable resource | [Light](screens/unavailable-1440-light.png) · [Dark](screens/unavailable-1440-dark.png) | [Light](screens/unavailable-1024-light.png) · [Dark](screens/unavailable-1024-dark.png) | [Light](screens/unavailable-834-light.png) · [Dark](screens/unavailable-834-dark.png) | [Light](screens/unavailable-390-light.png) · [Dark](screens/unavailable-390-dark.png) |

### Additional themes and compact layout

| Theme | 1440 | 390 |
| --- | --- | --- |
| OLED | [Desktop](screens/themes-1440-oled.png) | [Phone](screens/themes-390-oled.png) |
| High contrast light | [Desktop](screens/themes-1440-contrast-light.png) | [Phone](screens/themes-390-contrast-light.png) |
| High contrast dark | [Desktop](screens/themes-1440-contrast-dark.png) | [Phone](screens/themes-390-contrast-dark.png) |
| Lunar | [Desktop](screens/themes-1440-lunar.png) | [Phone](screens/themes-390-lunar.png) |
| Lamplight | [Desktop](screens/themes-1440-lamplight.png) | [Phone](screens/themes-390-lamplight.png) |

Compact density, Teal accent and reduced motion

- 1440 × 900 · [Light](screens/compact-1440-light.png) · [Dark](screens/compact-1440-dark.png)
- 320 × 800 · [Light](screens/compact-320-light.png) · [Dark](screens/compact-320-dark.png)

## Round 2

27 December 2026 · [Code review](opus-code-review.md) · [Visual review](fable-visual-review.md) · [Design contract 0.2](../DESIGN.md)

All 35 engineering items and 57 visual items are addressed. The eleven rulings below describe the implementation. Visual approval remains with the reviewer.

### Verification

The embedded production app ran at `parcel.localhost:18088` with a separate `media.localhost:18088` content host. PostgreSQL, disk storage, Bun, Chromium and the builds ran in the dedicated `parcel-web` sandbox. The changed development migration required a fresh disposable database. Fixtures used synthetic accounts and objects. The fault checks deliberately interrupted requests or responses. The UI evidence contains no revealed API token or generated signed URL.

| Check | Observed result |
| --- | --- |
| Install and contract | Frozen install with scripts disabled. The locked OpenAPI generator produced a byte-identical schema. TypeScript 5.9.3 supplies the generator API only. The web compiler reported 7.1.2. |
| Tests and build | 13 Bun tests, 38 assertions, zero failures. Biome and Stylelint passed. Native TypeScript no-emit check, Vite production build and embedded Go server build passed. These were sandbox runs. Hosted Actions did not run. |
| JavaScript budgets | Gzip sizes in decimal KB were 154.0 of 160 for sign-in, 154.9 of 160 for invitations, 210.5 of 230 for the shell and 272.6 of 320 for the browser. The other routes were at most 258.6 of 270. The icon registry source was 10.3 of 20. |
| Large folder | With 1,001 objects, the initial 1,000-item page mounted 28 list rows and 30 grid rows. Scrolling to the end left 22 and 28 respectively, with item 1,000 present. The grid started with 931 elements. |
| Transfer cost | Chromium TaskDuration divided by elapsed time from Pause becoming available through completion of an on-disk 40 MiB file at 5 MB/s. List 8.7% over 9.2 s, grid 4.7% over 8.9 s. The longest observed tasks were 132 ms and 90 ms. The earlier run including automation's in-memory file injection measured about 28% in both views. |
| Capture set | [Screens](screens/) replaces all 408 original captures. 59 views have light and dark at 1440, 1024, 834, 390 and 320. Phone navigation and mobile filters add two more views at 390 and 320. The Columns menu has three larger widths. The rest cover additional themes, density, zoom, type and film frames. Inspected contact sheets and full-size details in Chromium. Firefox, Safari, physical devices and screen readers remain unverified. |

### Engineering review

| ID | Change and evidence |
| --- | --- |
| OPUS-M1 | Read dropped directories in batches, retaining relative paths. A real Chromium directory drop uploaded three nested text files with no offline banner. A blocked PUT with a reachable config endpoint stopped as Failed. [Flow tests](../../../web/tests/transfers/flow.test.ts) cover both paths. |
| OPUS-M2 | A stable queue publishes progress at most four times per second. The dock observes jobs, badges observe counts and the unfinished list observes upload IDs. See the transfer cost measurement above. |
| OPUS-M3 | The page boundary sits inside the transfer provider. Expired-session UI has a separate loading boundary and the router has a recovery screen. Blocking the Activity chunk kept Resume available and the paused upload finished. |
| OPUS-M4 | A missing upload counts as cancelled. Remove releases failed jobs. [Stop and sign out](screens/sign-out-390-dark.png) ended the session after a failed send. A real multipart upload deleted by another client cancelled cleanly. |
| OPUS-M5 | GridLayout virtualizes the grid. Intersection observers gate thumbnail requests and the cache uses object path, key and ETag. [Grid](screens/grid-1440-dark.png) and the large-folder counts above. |
| OPUS-S1 | Bucket invalidations are grouped over two seconds with a final flush. Preview queries stay separate. A 300-file run completed with seven bucket and seven listing reads during transfer. |
| OPUS-S2 | [Unfinished uploads](screens/unfinished-1440-light.png) distinguishes jobs in this tab. The live check found no duplicate resume action. Two simultaneous resumes enqueued one job in the flow test. |
| OPUS-S3 | A lost small-file response triggers a metadata comparison. A committed PUT followed by an interrupted response reached Done after one send. Tests also cover reconciliation on explicit retry. |
| OPUS-S4 | When Web Crypto is available the shared PUT transport sends X-Checksum-Sha256 for a whole file or each part. The flow test checks the exact header. Verified resume still requires a secure context. |
| OPUS-S5 | Create forms retain the idempotency key for the same body. Multipart initiation uses the job ID. Two key submissions after a lost response used one idempotency key and created one record. [Recovery](screens/key-recovery-1440-light.png) opens the filtered list for explicit revocation. |
| OPUS-S6 | Router and unload guards protect [the masked token](screens/token-masked-390-dark.png). Back prompted once and dismissing the prompt preserved the reveal. Checking the acknowledgement released the guard. |
| OPUS-S7 | Changing identity stops jobs, clears the query cache and unmounts the workspace before redirect. Signing in as another account after expiry during a paused upload produced zero leave prompts and no previous names, objects or jobs. The same reset runs on a changed user ID from the session query. |
| OPUS-S8 | [Invitation registration](screens/invitation-1440-light.png), [existing-account sign-in](screens/invitation-login-390-dark.png) and [invalid invitation](screens/invitation-invalid-390-light.png). The fragment cleared, both account paths joined the organization and the viewer reached the permission state. |
| OPUS-S9 | One q parameter survives the first page load. With the response delayed 1.5 s, the typed prefix remained and returned ten objects. |
| OPUS-S10 | The field holds the draft locally for 250 ms. Seven characters produced one filtered list request after the 1,000-object page loaded. |
| OPUS-S11 | Selection replaces the current history entry and preview work waits 300 ms. Rapid keyboard movement added zero history entries and one preview request. Phone Back returned to the list. |
| OPUS-S12 | The shared panel restores focus to the remaining dialog if its trigger disappeared. After Abort the focused element was inside Unfinished uploads and Escape closed it. |
| OPUS-S13 | Virtual rows and column widths use measured rem dimensions with the token owner's regenerated stylesheet. [20 px browser default](screens/font-objects-1440-light.png) was verified from computed root style. |
| OPUS-S14 | Typed client calls supply the result of single, paged and collection reads. [Client](../../../web/src/api/client.ts) passed native typechecking against regenerated contracts. |
| OPUS-S15 | [CI](../../../.github/workflows/ci.yml) checks generation, lint, tests, typechecking, production output and [size budgets](../../../web/scripts/budget.ts). DOM counts were measured separately in Chromium. |

### Engineering nits

The original review numbered these 1 through 15. No items were declined.

| ID | Change and evidence |
| --- | --- |
| OPUS-N1 | Sign-in accepts same-origin relative destinations. A signed-out deep link returned to the requested bucket and archive prefix. |
| OPUS-N2 | Delete treats a missing object as success. Removing one selected object outside the dialog still produced [Deleted 2 objects](screens/deleted-390-dark.png). |
| OPUS-N3 | Verification uses the first stored part size. [Upload tests](../../../web/tests/transfers/upload.test.ts) include a 6 MiB first part on a client that would choose 8 MiB. |
| OPUS-N4 | Pasting a file with Delete open started zero transfers. Input fields also ignore file pastes. [Browser](../../../web/src/storage/browser/Browser.tsx) keeps the file picker as a keyboard alternative. |
| OPUS-N5 | [Copy feedback](../../../packages/ui/src/controls/Button.tsx) uses the resulting state for timing. Success lasts 1.5 s and failure lasts 5 s. |
| OPUS-N6 | A logout response of 401 completes sign-out. Clearing cookies before choosing Sign out returned to sign-in. |
| OPUS-N7 | The GET retry loop is limited to two retries with a five-second cap on each delay. See the shared client. |
| OPUS-N8 | Creating a project invalidates its organization collection. The new project and the existing one both appeared in the switcher. |
| OPUS-N9 | [Shared name formatting](../../../packages/ui/src/format/index.tsx) exposes bidirectional control characters as Unicode code points. Delete prompts and details use the same display convention. Copy retains original bytes. |
| OPUS-N10 | Explicit sign-out removes remembered workspace and browser-view keys. The live check found zero matching local storage entries. |
| OPUS-N11 | [Generation](../../../web/scripts/generate.ts) uses the lockfile installation. The regenerated schema compared equal. |
| OPUS-N12 | The [table](../../../packages/ui/src/table/Table.tsx) uses the shared checkbox and action-menu implementations. Exercised selection and row actions. |
| OPUS-N13 | Destination carries the bucket collection path. Abort and queue refresh use that path directly. |
| OPUS-N14 | [Overview](../../../web/src/shell/Overview.tsx) composes storage and recent activity in the shell. [Deletion](../../../web/src/storage/browser/Deletion.tsx) is separate and API feedback reads the router directly. |
| OPUS-N15 | Reviewed drag surfaces and effect dependencies. Drop handlers share one implementation and the file picker remains accessible. Biome reported zero errors and the real directory drop passed. |

### Visual review

| ID | Change and evidence |
| --- | --- |
| FABLE-M1 | [Object rows](screens/objects-1440-light.png) share one 32 px header and 36 px row height at default density. Measured all six cells on the same baseline grid with the inspector open and closed. |
| FABLE-M2 | [Long names](screens/details-1024-dark.png) have one ellipsis with the suffix retained. Accessible name, tooltip and copy preserve the full value. |
| FABLE-M3 | [Transfer progress](screens/transfers-1440-light.png) uses bytes sent. At 28% the measured fill was 28%. The minimum visible fill is 2 px and completed jobs have no bar. |
| FABLE-M4 | [Desktop dock](screens/transfers-1440-dark.png) and [phone dock](screens/transfers-390-light.png) left 8 px above the status row and Upload action respectively. |
| FABLE-M5 | [Event rows](screens/activity-1440-light.png) use sentence case and keep the API identifier in event details. |
| FABLE-M6 | [Activity filters](screens/audit-filtered-834-dark.png) accept action, resource and actor names. Uploaded object sent object.upload. Selecting a named actor and Object sent the expected user ID and resource type. |
| FABLE-M7 | The [phone bucket list](screens/buckets-390-light.png) fits public-assets at 390 and wraps at [320](screens/buckets-320-dark.png). Used storage has room beside the name and the row expands for more data. |
| FABLE-M8 | [Object](screens/details-390-light.png) and [event](screens/audit-details-390-dark.png) inspectors fill the phone width. Browser Back returned to the underlying list. |
| FABLE-M9 | [Phone navigation](screens/navigation-390-light.png) includes the compact mark and a fixed account area below scrollable links. |
| FABLE-M10 | The [API key breadcrumb](screens/create-key-1440-dark.png) reads Access / Create API key. |
| FABLE-M11 | [Relative timestamps](screens/overview-1440-light.png) and [absolute UTC facts](screens/audit-details-1440-dark.png) share formatters. Time copy returns ISO. |
| FABLE-M12 | Titles name and quote the affected [object](screens/delete-object-390-light.png), [bucket](screens/delete-bucket-1440-dark.png) or [key](screens/revoke-key-390-dark.png). |
| FABLE-M13 | The [deletion result](screens/deleted-1440-light.png) replaces the question with an outcome and per-object status. Done is the remaining action. |
| FABLE-M14 | [Expired sessions](screens/expired-390-light.png) present one prefilled sign-in. An incorrect password stayed inline and the original workspace survived a same-account sign-in. |
| FABLE-M15 | [Needs attention](screens/overview-1440-dark.png) links to a near-quota bucket and expiring key using actual fixture data, including reserved capacity. |
| FABLE-M16 | The [organization chooser](screens/organizations-1440-light.png) uses a 480 px column, 48 px rows with tiles and slugs, and [Create organization](screens/create-organization-390-dark.png). |
| FABLE-M17 | A subtle rule separates navigation in every theme, including [Lunar](screens/objects-1440-lunar.png) and [Lamplight](screens/objects-1440-lamplight.png). |
| FABLE-M18 | [Appearance](screens/appearance-1440-light.png) belongs to the account menu and palette at /account/appearance. The project navigation no longer includes Settings. |
| FABLE-M19 | Workspace dialogs group actions on the right. See [create bucket](screens/create-bucket-390-light.png) and [edit metadata](screens/edit-metadata-1440-dark.png). |
| FABLE-M20 | The [1024 layout](screens/details-1024-light.png) measures 56 px rail, 608 px list, 360 px inspector. [834](screens/details-834-dark.png) uses a sheet. The full sidebar starts at 80 rem. |

### Visual refinements

| ID | Change and evidence |
| --- | --- |
| FABLE-S1 | [Anchored grouped switcher](screens/switcher-1440-light.png) includes tiles, selection and one creation action. [Phone sheet](screens/switcher-390-dark.png). |
| FABLE-S2 | The [640 px palette](screens/search-1440-light.png) uses sections, tiles and keyboard hints. It opens [full screen on phone](screens/search-390-light.png). |
| FABLE-S3 | Initials come from separate words, as in ME and NS. See [the chooser](screens/organizations-1440-dark.png). |
| FABLE-S4 | [Shortcut hints](screens/shortcuts-1440-dark.png) show the current platform's modifier. |
| FABLE-S5 | [Visibility](screens/objects-1440-light.png) follows the bucket name. |
| FABLE-S6 | The [host](screens/login-1440-light.png) uses secondary code text. |
| FABLE-S7 | [First-run setup](screens/setup-1440-dark.png) omits the sign-in link. |
| FABLE-S8 | [New project](screens/project-1440-dark.png) and [empty overview](screens/overview-empty-390-light.png) use specific creation prompts. |
| FABLE-S9 | The [bucket heading](screens/buckets-834-dark.png) reads Visibility. |
| FABLE-S10 | [Quota figures](screens/buckets-1440-light.png) align with inline meters, including reserved storage. Unmetered buckets omit the bar. |
| FABLE-S11 | [Revoked](screens/keys-1440-light.png) uses neutral status treatment. |
| FABLE-S12 | [Key rows](screens/keys-1440-dark.png) include scope tags and Limited to. |
| FABLE-S13 | [Key details](screens/key-details-1440-light.png) separate facts from event rows. |
| FABLE-S14 | [New key](screens/create-key-1440-light.png) describes permissions, reach and expiry in a sentence. |
| FABLE-S15 | [Access](screens/keys-empty-1440-light.png), [storage](screens/storage-empty-390-dark.png) and [browser](screens/browser-empty-390-light.png) show one primary action without empty controls. |
| FABLE-S16 | [Delete 2 objects](screens/delete-many-1440-dark.png) requires no typing. |
| FABLE-S17 | [Conflicts](screens/conflict-1440-light.png) use the object count for singular and plural. |
| FABLE-S18 | [Details and Access](screens/details-1440-light.png) are tabs. |
| FABLE-S19 | [Short facts](screens/details-390-light.png) share a row. Hashes have their own line. |
| FABLE-S20 | [Object size](screens/details-390-dark.png) appears once. Rounded values expose exact bytes on hover. |
| FABLE-S21 | [Empty metadata](screens/details-1440-dark.png) omits Copy. |
| FABLE-S22 | The [inspector header](screens/details-390-light.png) includes the object tile and Delete in its overflow menu. |
| FABLE-S23 | The [Columns menu](screens/columns-1440-light.png) controls ETag visibility. |
| FABLE-S24 | [Grid](screens/grid-1440-light.png) crops thumbnails to fill and uses small code text for names. |
| FABLE-S25 | Refresh uses one header indicator. [Transfers](screens/transfers-1440-light.png). |
| FABLE-S26 | [Activity](screens/activity-834-dark.png) starts directly with filters. |
| FABLE-S27 | [Phone filters](screens/activity-filters-390-light.png) collapse under one counted button with [active tags](screens/audit-filtered-390-dark.png). |
| FABLE-S28 | [Recent activity](screens/overview-390-light.png) uses relative time and omits IP addresses. |
| FABLE-S29 | The [event inspector](screens/audit-details-1440-light.png) links the project by name. |
| FABLE-S30 | [Permission denied](screens/permission-1440-light.png) and [unavailable](screens/unavailable-390-dark.png) use neutral recovery states. |
| FABLE-S31 | The inset [offline notice](screens/offline-1440-light.png) shows when the data was last updated. |
| FABLE-S32 | [Accent changes](screens/appearance-1440-light.png) apply to samples and the selection ring. |
| FABLE-S33 | [Settings](screens/settings-1440-light.png) groups Keyboard separately and labels full motion Full. |
| FABLE-S34 | The [public access warning](screens/edit-bucket-1440-light.png) aligns the icon and gives the confirmation checkbox explicit text. |
| FABLE-S35 | [Stacked fields](screens/create-key-390-light.png) use the shared space-4 gap. |
| FABLE-S36 | Columns use rem and proportional widths. [20 px browser default](screens/font-buckets-1440-light.png). |
| FABLE-S37 | The [overview](screens/overview-390-dark.png) keeps storage and object totals, with other counts in section headings. |

### Design rulings

| ID | Applied decision and evidence |
| --- | --- |
| FABLE-R1 | Space selects, Ctrl Space toggles and Enter opens details in both list and grid checks. [Edit path](screens/edit-path-1440-light.png) is available in the toolbar and palette. The app leaves Ctrl L to the browser. |
| FABLE-R2 | [Access](screens/keys-1440-light.png) shows project keys and applicable organization keys with their reach. Just-created keys appear first. |
| FABLE-R3 | [Appearance](screens/settings-390-light.png) describes account preferences stored in this browser. |
| FABLE-R4 | The [rail](screens/objects-834-light.png) starts at 48 rem and [docking](screens/details-1024-dark.png) at 64 rem. |
| FABLE-R5 | Retained the approved fold treatment on [welcome](screens/welcome-1440-light.png) and [forms](screens/login-1440-dark.png). |
| FABLE-R6 | The [phone welcome action](screens/welcome-390-dark.png) sits low. [Sign-in](screens/login-390-light.png) follows the last field. |
| FABLE-R7 | The interface refers to local files during [upload](screens/browser-empty-1440-light.png) and [objects](screens/objects-390-light.png) once stored. |
| FABLE-R8 | [Selected objects](screens/delete-many-390-light.png) require a counted confirmation. [Nonempty buckets](screens/bucket-not-empty-1440-light.png) cannot be deleted. |
| FABLE-R9 | The shell draws a single edge in every theme. [OLED](screens/objects-1440-oled.png). |
| FABLE-R10 | [Phone Activity](screens/audit-filtered-390-light.png) keeps tags visible outside the filters sheet. |
| FABLE-R11 | The [named host](screens/register-1440-dark.png) stays visible in code text. |

### Additional capture evidence

| Coverage | Evidence |
| --- | --- |
| Browser at 1440 | [Light](screens/objects-1440-light.png) · [Dark](screens/objects-1440-dark.png) · [OLED](screens/objects-1440-oled.png) · [High contrast light](screens/objects-1440-contrast-light.png) · [High contrast dark](screens/objects-1440-contrast-dark.png) · [Lunar](screens/objects-1440-lunar.png) · [Lamplight](screens/objects-1440-lamplight.png) |
| Compact | [Organizations](screens/compact-organizations-1440-light.png) · [Overview](screens/compact-overview-1440-light.png) · [Buckets](screens/compact-buckets-1440-light.png) · [List](screens/compact-1440-light.png) · [Grid](screens/compact-grid-1440-light.png) · [Activity](screens/compact-activity-1440-light.png) · [Access](screens/compact-keys-1440-light.png) |
| Smallest width | [Setup](screens/setup-320-light.png) · [Buckets](screens/buckets-320-light.png) · [Inspector](screens/details-320-dark.png) · [Activity](screens/activity-320-dark.png) · [Create key](screens/create-key-320-light.png) |
| Zoom | Chromium tab zoom set to 200% on a 1440 × 900 viewport, measured as 720 × 450 CSS pixels with devicePixelRatio 2. Twelve captures under zoom-, including [object list](screens/zoom-objects-720-light.png), [details](screens/zoom-details-720-light.png) and [sign-in](screens/zoom-login-720-light.png). |
| Browser default | Chromium profile set to 20 px, measured at the document root. Twelve captures under font-, including [Access](screens/font-keys-1440-light.png), [details](screens/font-details-1440-light.png) and [settings](screens/font-settings-1440-light.png). |
| Stage motion | [Desktop film](screens/stage-desktop.mp4) · [Phone film](screens/stage-phone.mp4) · [Desktop frames](screens/stage-desktop-proof.png) · [Phone frames](screens/stage-phone-proof.png). The welcome-to-project transition was sampled from Chromium's paused animation timeline at 1/60 s intervals. Each film contains 48 frames over 0.8 s. Reviewed the decoded frames for motion and continuity. This measures choreography only. Live playback performance remains unmeasured. |

The capture set contains 649 interface screenshots, two frame sheets and two videos. The updated shared rem output supersedes the pixel limitation in the first review. The multipart replacement race noted there remains a server contract limitation.

### Object moderation

The browser shows [Scanning](screens/scanning-1440-light.png), failed scanning, Under review and [Quarantined](screens/quarantine-390-dark.png) states. Quarantine blocks content, metadata changes, sharing, deletion and replacement. A flagged object kept authorized download available and disabled sharing. A replacement attempt failed before sending content. The scanner states came from controlled database fixtures. An intercepted 503 awaiting_scan response showed a retry message in the signed URL dialog. A live external scanner and the separate moderation queue were outside this pass.

## Round 3

27 December 2026 · GPT-6.3 Astra · Chromium 154 on Debian 13 · [Second visual review](fable-visual-review-2.md) · [Owner states](../DESIGN.md#1521-moderation-states-in-the-workspace)

This pass addresses N1–N20, S25 and S34. The 454 screenshots, 12 films and 12 decoded frame sheets in this pass replace earlier captures with the same names. All use synthetic accounts and objects on the embedded production app in `parcel-web`. The earlier review verdict stands until the new evidence is reviewed.

### Approval blockers

| Finding | What changed and what was checked |
| --- | --- |
| N1 · R12 | Activity uses the list's width. The [full row](screens/audit-filtered-1440-light.png) needs 73 rem. Docking the inspector at [1440](screens/audit-details-1440-dark.png) or [1024](screens/audit-details-1024-light.png) leaves one Filters button, its count and the applied tags. The [sheet](screens/activity-filters-390-dark.png) uses the same fields. |
| N2 · R13 | Name yields space first. Prefixes, scope tokens and “Whole organization” stay on one line at [1024](screens/keys-1024-light.png), [834](screens/keys-834-dark.png) and [200% browser zoom](screens/zoom-keys-720-light.png). Chromium reported 720 × 450 CSS pixels and device pixel ratio 2 at zoom. See also [key details](screens/key-details-1024-dark.png) and [revocation](screens/revoke-key-834-light.png). |
| N3 | The list, grid, inspector, Activity, transfers and organization chooser use the API states. The [owner checks](#owner-checks) include operator decisions and the result of mixed deletion. |
| N4 | The welcome step now runs the route change inside a view transition. The Folio and heading move together. The [films](#stage-films) include full and reduced motion at each width. |

### Owner checks

The [list](screens/owner-list-1440-light.png), [320 px list](screens/owner-list-320-dark.png) and [grid](screens/owner-grid-390-light.png) keep the state with the object. The object and transfer examples below were captured at 1440, 1024, 834 and 390 px, light and dark. The filenames retain `scanning` for earlier links.

| State or action | Evidence |
| --- | --- |
| No badge | The Scan row says [Not scanned](screens/unscanned-834-light.png) or [Nothing found](screens/scan-complete-390-dark.png). |
| Awaiting scan and Scan delayed | [Awaiting scan](screens/scanning-1440-light.png) has the blue refresh-circle and the waiting sentence. [Scan delayed](screens/scan-delayed-834-dark.png) explains automatic retry. A [public URL](screens/pending-link-1024-dark.png) keeps its warning about 503 responses. |
| Under review | [Members can download](screens/under-review-390-light.png). Sharing is disabled and the [route ends in Links closed](screens/flagged-link-834-dark.png). |
| Quarantined | The inspector names the operator, explains the restrictions, replaces the preview and gives a contest address [with a message](screens/quarantine-390-dark.png) and [without one](screens/quarantine-plain-1440-light.png). The [public link is absent](screens/quarantine-link-390-light.png). Quarantining after the signed URL form opened produced a real 403 and [replaced the form](screens/signed-link-closed-1024-dark.png). |
| Delete and replace | The [confirmation](screens/delete-many-390-light.png) counts only eligible objects and bytes. [Skipped: quarantined](screens/skipped-quarantined-834-dark.png) stayed in the bucket while the other object was deleted, verified by listing it again. [Replacement](screens/replacement-blocked-1440-light.png) fails in Transfers. |
| Upload policy | The same dock shows [both type and byte-limit refusals](screens/upload-refusals-390-dark.png). Each offers only Remove. |
| Removed | A [missing key](screens/removed-834-dark.png) links to Activity filtered by `object.remove`. The [event](screens/removed-notice-1440-light.png) carries the operator's message. The 404 alone makes no claim about removal. |
| Suspended | A refresh in an open project returned 403 and replaced the work area with [Suspended](screens/suspended-1440-light.png). The [phone](screens/suspended-390-dark.png), [chooser](screens/suspended-chooser-834-light.png) and [switcher](screens/suspended-switcher-1440-dark.png) preserve the route back to the notice. Switching organizations, reopening Access and restoring access after the lift all worked. [Activity records the lift](screens/suspension-lifted-390-light.png). |
| Disabled owner | The [current login contract](../../../packages/contracts/openapi.yaml) supersedes the last sign-in sentence of §15.21. A wrong password returned 401. Only the right password produced 403 `account_disabled` and the [operator's notice](screens/account-disabled-390-dark.png). |

ClamAV, a local hash list of synthetic content and the moderation API produced the object states. Scanner unavailability produced the delayed scan. The test database deferred scan scheduling for selected files to hold the pending and delayed states during capture. The UI read the server's responses throughout. The admin queue and public report page were outside this review.

### Stage films

Each film contains 48 frames over 0.8 seconds. Chromium's animation timeline was paused and sampled at 1/60 second intervals. Across the full-motion runs, the Folio group measured 96, 93.66, 89.78, 84.59 and 78.75 px at samples 14–18, settling at 48 px. Reduced motion put the mark at 48 px immediately. These measurements establish continuity.

| Width | Light | Dark | Light, reduced | Dark, reduced |
| --- | --- | --- | --- | --- |
| 1440 | [Film](screens/stage-desktop.mp4) · [Frames](screens/stage-desktop-proof.png) | [Film](screens/stage-desktop-dark.mp4) · [Frames](screens/stage-desktop-dark-proof.png) | [Film](screens/stage-desktop-reduced.mp4) · [Frames](screens/stage-desktop-reduced-proof.png) | [Film](screens/stage-desktop-dark-reduced.mp4) · [Frames](screens/stage-desktop-dark-reduced-proof.png) |
| 1024 | [Film](screens/stage-tablet.mp4) · [Frames](screens/stage-tablet-proof.png) | [Film](screens/stage-tablet-dark.mp4) · [Frames](screens/stage-tablet-dark-proof.png) | [Film](screens/stage-tablet-reduced.mp4) · [Frames](screens/stage-tablet-reduced-proof.png) | [Film](screens/stage-tablet-dark-reduced.mp4) · [Frames](screens/stage-tablet-dark-reduced-proof.png) |
| 390 | [Film](screens/stage-phone.mp4) · [Frames](screens/stage-phone-proof.png) | [Film](screens/stage-phone-dark.mp4) · [Frames](screens/stage-phone-dark-proof.png) | [Film](screens/stage-phone-reduced.mp4) · [Frames](screens/stage-phone-reduced-proof.png) | [Film](screens/stage-phone-dark-reduced.mp4) · [Frames](screens/stage-phone-dark-reduced-proof.png) |

### Refinements

| Finding | Change and evidence |
| --- | --- |
| N5 | Narrow [overview bucket names](screens/overview-320-light.png) truncate on one line. |
| N6 | [List](screens/objects-834-light.png), [phone](screens/objects-320-light.png) and [grid](screens/grid-1440-dark.png) reserve the extension and four preceding characters. The ellipsis meets the suffix without a gap. |
| N7 · S34 | Icons align with the first text line in the [visibility warning](screens/edit-bucket-1024-dark.png) and [wrapped callout](screens/key-recovery-390-light.png). |
| N8 | [Recovery](screens/key-recovery-1440-light.png) puts the revoke link on its own line. Two submissions after a dropped response created one key, which was revoked through this flow. |
| N9 | A real [one-part upload](screens/unfinished-1440-light.png) reads “1 part”. |
| N10 | Both [create](screens/create-bucket-1024-light.png) and [edit](screens/edit-bucket-390-dark.png) use Visibility. |
| N11 | [Switcher tiles](screens/switcher-390-dark.png) use project initials. |
| N12 | Object keys use the small monospaced face in [Activity](screens/activity-1440-light.png), [Overview](screens/overview-1440-dark.png) and [deletion](screens/delete-many-1440-light.png). [Key details](screens/key-details-834-light.png) reuse the scope tags. |
| N13 | Cancel is outlined in [Create organization](screens/create-organization-1024-light.png) and [Create project](screens/another-project-1024-dark.png). |
| N14 | Activity dates follow browser order. Checked [1024](screens/activity-filters-1024-light.png) and [20 px browser text](screens/font-activity-1440-light.png). Applying a start time preserved the entered UTC minute in the URL. |
| N15 | New keys start at [30 days](screens/zoom-create-key-720-dark.png). |
| N16 | Chromium shows the [PDF page](screens/scanning-1024-light.png) without its embedded toolbar. |
| N17 | Both [invitation](screens/invitation-834-light.png) and [sign-in](screens/invitation-login-1024-dark.png) center the invitation sentence. |
| N18 | An interrupted send offers [Retry and Remove](screens/failed-transfer-1024-light.png). Checked that Cancel is absent and Remove clears the row. |
| N19 | At [320 px](screens/keys-320-light.png) the note sits below the key filter. |
| N20 | Aligned [empty cache control](screens/details-1440-light.png), removed the repeated [deletion name](screens/delete-object-1024-dark.png), added a [path hint](screens/edit-path-1024-light.png), kept [Created API key](screens/key-details-390-light.png) on one line and fit [two grid columns](screens/grid-320-dark.png). |
| S25 | Held the list request during refresh, counted exactly one [header bar](screens/refreshing-1440-dark.png), and verified it disappeared on completion. Also captured [1024](screens/refreshing-1024-light.png) and [390](screens/refreshing-390-dark.png). |

### Verification

TypeScript 7.1.2, Biome, Stylelint, 14 Bun tests with 44 assertions, the Vite production build and every gzip budget passed in `parcel-web`. Regenerating the API types into a temporary file matched the shared schema byte for byte. Browser checks included 200% zoom and a computed 20 px root size. Cross-browser rendering, screen reader output and live playback performance remain unverified.

## Round 4

27 December 2026 · GPT-6.3 Astra · Chromium 154.0.8037.57 on Debian 13 · [Third visual review](fable-visual-review-3.md)

N21–N29 and the remaining parts of N14 and N16 are implemented. No findings declined. The [evidence folder](screens/) contains 665 screenshots from this pass plus 12 replacement films and their 12 decoded frame sheets. The review verdict remains open.

### N21 · Grid names and R15

The shared name renderer leaves short names whole. For longer names the leading text gets one ellipsis, with room for at least four characters before it. The last four characters of the stem stay with the extension. The tail can move to a second line. The grid narrows its minimum tile width only below 23 rem.

At 1440 px, six tiles fit across with 178 px for each name. At 320 px, two fit with 140 px each. In both themes only the long artwork key overflowed its leading span. `Résumé.txt`, `blueprint.png`, both Folio names and `manifest.json` fit. Arrow Right moved focus to the next tile and Space selected the focused checkbox.

| Width | Grid | Grid with moderation states |
| --- | --- | --- |
| 1440 | [Light](screens/grid-1440-light.png) · [Dark](screens/grid-1440-dark.png) | [Light](screens/owner-grid-1440-light.png) · [Dark](screens/owner-grid-1440-dark.png) |
| 1024 | [Light](screens/grid-1024-light.png) · [Dark](screens/grid-1024-dark.png) | [Light](screens/owner-grid-1024-light.png) · [Dark](screens/owner-grid-1024-dark.png) |
| 834 | [Light](screens/grid-834-light.png) · [Dark](screens/grid-834-dark.png) | [Light](screens/owner-grid-834-light.png) · [Dark](screens/owner-grid-834-dark.png) |
| 390 | [Light](screens/grid-390-light.png) · [Dark](screens/grid-390-dark.png) | [Light](screens/owner-grid-390-light.png) · [Dark](screens/owner-grid-390-dark.png) |
| 320 | [Light](screens/grid-320-light.png) · [Dark](screens/grid-320-dark.png) | [Light](screens/owner-grid-320-light.png) · [Dark](screens/owner-grid-320-dark.png) |

Retook [200% zoom](screens/zoom-grid-720-light.png), [20 px browser text](screens/font-grid-1440-dark.png) and [compact density](screens/compact-grid-1440-light.png) in both themes. Also refreshed the compact sets, enlarged lists and details, [search](screens/search-834-dark.png), [prefix](screens/prefix-320-light.png), [preview](screens/preview-390-dark.png), [transfers](screens/transfers-1024-light.png), [conflict](screens/conflict-834-light.png), [bulk deletion](screens/delete-many-320-dark.png), [revocation](screens/revoke-key-320-light.png) and [unfinished uploads](screens/unfinished-834-dark.png).

### N22 · Reproducing the squeezed sidebar

Round 3 reused a Chromium page, returning it to 1440 px after each set. Navigation waited 420 ms. The capture helper waited another 165 ms, resized the viewport, switched the color scheme and waited for fonts. Activity resized to 1024 before opening Filters. Neither path checked the mounted navigation or its width.

The state was reachable. During startup, resizing from 1440 to 1024 without changing the theme left a 155 px labelled sidebar even though the tablet media query matched. It stayed at 155 px at 834. Opening directly at 1024 gave 56 px. The shell sampled the width in its initial state and installed its change listener later. A resize in between could be missed. There was no stored expanded preference. The old drawer styles also matched that misplaced sidebar.

The shell now subscribes to the current media query. A desktop collapse choice applies only from 80 rem up. Only the overlay gets drawer styling. Repeating the startup resize on all six routes gave 56 px at both tablet widths. Separate boundary checks covered 767, 768, 1279 and 1280 px. The [248 px drawer](screens/rail-drawer-1024-dark.png) opened over the rail with `[` and closed with Escape. The [phone drawer](screens/navigation-390-light.png) opened from the header.

All eleven disputed views and the object list at 834 were recaptured with a width assertion.

| View | 834 px | 1024 px |
| --- | --- | --- |
| Activity filters | [Light](screens/activity-filters-834-light.png) · [Dark](screens/activity-filters-834-dark.png) | [Light](screens/activity-filters-1024-light.png) · [Dark](screens/activity-filters-1024-dark.png) |
| Buckets | [Light](screens/buckets-834-light.png) · [Dark](screens/buckets-834-dark.png) | [Light](screens/buckets-1024-light.png) · [Dark](screens/buckets-1024-dark.png) |
| Create API key | [Light](screens/create-key-834-light.png) · [Dark](screens/create-key-834-dark.png) | [Light](screens/create-key-1024-light.png) · [Dark](screens/create-key-1024-dark.png) |
| Grid | [Light](screens/grid-834-light.png) · [Dark](screens/grid-834-dark.png) | [Light](screens/grid-1024-light.png) · [Dark](screens/grid-1024-dark.png) |
| Overview | [Light](screens/overview-834-light.png) · [Dark](screens/overview-834-dark.png) | [Light](screens/overview-1024-light.png) · [Dark](screens/overview-1024-dark.png) |
| Objects | [Light](screens/objects-834-light.png) · [Dark](screens/objects-834-dark.png) | [Light](screens/objects-1024-light.png) · [Dark](screens/objects-1024-dark.png) |

### N23–N29 · Refinements

| Finding | Change and evidence |
| --- | --- |
| N23 | The operator shield occupies the same 24 px as an avatar. Member and operator rows had identical column starts at [1440](screens/activity-1440-light.png), [1024](screens/activity-1024-dark.png) and [834](screens/activity-834-light.png). “Object removed by the operator” fit one line at those widths and with the [inspector docked](screens/removed-notice-1440-light.png). |
| N24 · N14 · R14 | [Day headings](screens/activity-834-dark.png), [event details](screens/audit-details-1440-light.png) and [object dates](screens/details-390-dark.png) use “27 Dec 2026” and “27 Dec 2026, 14:02 UTC”. Native date fields retain the browser's order. The event list still distinguishes seconds and copied timestamps keep their precision. |
| N25 | The project form fades in after the heading passes. In the [desktop film](screens/stage-desktop.mp4) the form stayed at zero opacity through sample 23 and reached 0.038 at 24. Checked the [tablet frames](screens/stage-tablet-dark-proof.png) and [reduced motion](screens/stage-phone-reduced-proof.png). All [twelve films and frame sheets](#stage-films) were replaced. Each film samples 48 frames at 1/60 second intervals on a paused animation timeline. |
| N26 | The [empty button](screens/activity-320-light.png) reads “Filters”. Applied and removed both date bounds and verified the count went from two to one to absent. |
| N27 | The [date tags](screens/activity-bounds-320-dark.png) distinguish “From 20 Dec 2026, 18:14 UTC” and “Until 27 Dec 2026, 23:59 UTC”. |
| N28 · N16 | The inspector uses a sunken loading surface and standard border. The PDF fits the width after resizing. Waited for the document before capturing [834 Light](screens/scanning-834-light.png), [834 Dark](screens/scanning-834-dark.png) and [390 Light](screens/scanning-390-light.png). The [new tab](screens/pdf-tab-1024-light.png) opens through Parcel and embeds the document from the isolated host. Direct navigation to that host had returned 403. Verified the new tab received a PDF and Object details returned to the inspector. |
| N29 | The route stays on one line for [pending](screens/pending-link-1440-light.png), [flagged](screens/flagged-link-834-dark.png) and [quarantined](screens/quarantine-link-320-light.png) objects. The [operator message](screens/suspended-1440-light.png) fills the column. [Failed uploads](screens/upload-refusals-390-dark.png) have no progress bar or percentage. [Scope tags](screens/keys-1024-light.png) have an 8 px gap. [Key history](screens/key-details-320-light.png) fits on one line. The [closed signing dialog](screens/signed-link-closed-320-dark.png) explains the restriction and Done closes it. The [missing object message](screens/removed-1440-light.png) aligns with its Activity link. |

### Sharing and previews

The sandbox ran with `PARCEL_PUBLIC_EXPOSURE=allowed`. Temporarily disabling public exposure through the moderation API produced real `403 public_exposure_blocked` responses. Restored the sandbox policy after the checks. Wording follows [section 15.21](../DESIGN.md#1521-moderation-states-in-the-workspace). No new refusal copy needs a ruling.

- [Create bucket](screens/sharing-create-blocked-390-light.png) kept the name and allowed Private. [Making a bucket public](screens/sharing-bucket-blocked-1440-dark.png) left it private and removed the confirmation. [Signed download](screens/sharing-link-blocked-834-light.png) kept its settings and switching to Upload cleared the message.
- A public bucket with no address retains Public and gains [Links closed](screens/sharing-buckets-closed-320-dark.png). The [bucket notice](screens/sharing-public-closed-1024-light.png), [Access tab and route](screens/sharing-access-blocked-390-dark.png) and [disabled menu item](screens/sharing-menu-closed-834-light.png) explain the missing link.
- With public exposure disabled, the current server still served all four [signed-in thumbnails](screens/private-grid-1440-light.png). The client checks both origins and establishes the preview session before loading media. Chromium observed 204 for session setup and 200 for PDF reads. Deliberately mismatched session and media origins produced no session POST.
- Browser interception exercised the separate preview responses. A 403 produced [one grid message](screens/sharing-grid-blocked-1440-dark.png) and an [inspector explanation](screens/sharing-preview-blocked-390-light.png) with Download enabled. A successful response with a null URL kept the tile without the grid message and gave the [qualified explanation](screens/sharing-preview-unchecked-834-dark.png).

### Round 4 verification

The embedded production app ran in `parcel-web` with synthetic accounts and objects. The pending PDF used a controlled test database fixture. TypeScript 7.1.2, Biome, Stylelint, 14 Bun tests with 44 assertions, the Vite production build and all gzip budgets passed there. Regenerating the schema to a temporary file matched the checked source byte for byte. Verified dimensions for every new screenshot and checked the copied files against their originals.

Stopped the app, Chromium and the two QA containers. No port forward was needed. Other browser engines, screen reader output and live animation performance remain unverified.

## Moderation build

The embedded production app in `parcel-web` used PostgreSQL and the ClamAV compose profile. The test account uploaded synthetic files, including the EICAR antivirus test file. Four reports went through the public `/report` form. The child safety report pointed to a text file containing a test sentence. No real abuse material or hash-list entries were used. The sessions, policy, cases, scanner findings, organization suspension and owner notices all came from the running service.

| Screen | 1440 | 1024 | 834 | 390 |
| --- | --- | --- | --- | --- |
| Queue | [Light](screens/mod-queue-1440-light.png) · [Dark](screens/mod-queue-1440-dark.png) | [Light](screens/mod-queue-1024-light.png) · [Dark](screens/mod-queue-1024-dark.png) | [Light](screens/mod-queue-834-light.png) · [Dark](screens/mod-queue-834-dark.png) | [Light](screens/mod-queue-390-light.png) · [Dark](screens/mod-queue-390-dark.png) |
| Filtered queue | [Light](screens/mod-queue-filtered-1440-light.png) · [Dark](screens/mod-queue-filtered-1440-dark.png) | [Light](screens/mod-queue-filtered-1024-light.png) · [Dark](screens/mod-queue-filtered-1024-dark.png) | [Light](screens/mod-queue-filtered-834-light.png) · [Dark](screens/mod-queue-filtered-834-dark.png) | [Light](screens/mod-queue-filtered-390-light.png) · [Dark](screens/mod-queue-filtered-390-dark.png) |
| Reported object | [Light](screens/mod-case-1440-light.png) · [Dark](screens/mod-case-1440-dark.png) | [Light](screens/mod-case-1024-light.png) · [Dark](screens/mod-case-1024-dark.png) | [Light](screens/mod-case-834-light.png) · [Dark](screens/mod-case-834-dark.png) | [Light](screens/mod-case-390-light.png) · [Dark](screens/mod-case-390-dark.png) |
| Scanner case | [Light](screens/mod-case-scanner-1440-light.png) · [Dark](screens/mod-case-scanner-1440-dark.png) | [Light](screens/mod-case-scanner-1024-light.png) · [Dark](screens/mod-case-scanner-1024-dark.png) | [Light](screens/mod-case-scanner-834-light.png) · [Dark](screens/mod-case-scanner-834-dark.png) | [Light](screens/mod-case-scanner-390-light.png) · [Dark](screens/mod-case-scanner-390-dark.png) |
| Held case | [Light](screens/mod-case-hold-1440-light.png) · [Dark](screens/mod-case-hold-1440-dark.png) | [Light](screens/mod-case-hold-1024-light.png) · [Dark](screens/mod-case-hold-1024-dark.png) | [Light](screens/mod-case-hold-834-light.png) · [Dark](screens/mod-case-hold-834-dark.png) | [Light](screens/mod-case-hold-390-light.png) · [Dark](screens/mod-case-hold-390-dark.png) |
| Suspensions | [Light](screens/mod-suspensions-1440-light.png) · [Dark](screens/mod-suspensions-1440-dark.png) | [Light](screens/mod-suspensions-1024-light.png) · [Dark](screens/mod-suspensions-1024-dark.png) | [Light](screens/mod-suspensions-834-light.png) · [Dark](screens/mod-suspensions-834-dark.png) | [Light](screens/mod-suspensions-390-light.png) · [Dark](screens/mod-suspensions-390-dark.png) |
| Scanners | [Light](screens/mod-scanners-1440-light.png) · [Dark](screens/mod-scanners-1440-dark.png) | [Light](screens/mod-scanners-1024-light.png) · [Dark](screens/mod-scanners-1024-dark.png) | [Light](screens/mod-scanners-834-light.png) · [Dark](screens/mod-scanners-834-dark.png) | [Light](screens/mod-scanners-390-light.png) · [Dark](screens/mod-scanners-390-dark.png) |
| Policy | [Light](screens/mod-policy-1440-light.png) · [Dark](screens/mod-policy-1440-dark.png) | [Light](screens/mod-policy-1024-light.png) · [Dark](screens/mod-policy-1024-dark.png) | [Light](screens/mod-policy-834-light.png) · [Dark](screens/mod-policy-834-dark.png) | [Light](screens/mod-policy-390-light.png) · [Dark](screens/mod-policy-390-dark.png) |
| Review | [Light](screens/mod-policy-review-1440-light.png) · [Dark](screens/mod-policy-review-1440-dark.png) | [Light](screens/mod-policy-review-1024-light.png) · [Dark](screens/mod-policy-review-1024-dark.png) | [Light](screens/mod-policy-review-834-light.png) · [Dark](screens/mod-policy-review-834-dark.png) | [Light](screens/mod-policy-review-390-light.png) · [Dark](screens/mod-policy-review-390-dark.png) |
| Sign in again | [Light](screens/mod-step-up-1440-light.png) · [Dark](screens/mod-step-up-1440-dark.png) | [Light](screens/mod-step-up-1024-light.png) · [Dark](screens/mod-step-up-1024-dark.png) | [Light](screens/mod-step-up-834-light.png) · [Dark](screens/mod-step-up-834-dark.png) | [Light](screens/mod-step-up-390-light.png) · [Dark](screens/mod-step-up-390-dark.png) |
| Restricted objects | [Light](screens/mod-restricted-1440-light.png) · [Dark](screens/mod-restricted-1440-dark.png) | [Light](screens/mod-restricted-1024-light.png) · [Dark](screens/mod-restricted-1024-dark.png) | [Light](screens/mod-restricted-834-light.png) · [Dark](screens/mod-restricted-834-dark.png) | [Light](screens/mod-restricted-390-light.png) · [Dark](screens/mod-restricted-390-dark.png) |

### Interaction checks

- Entered instance administration from the project account menu and returned to that project with Exit admin. A [non-administrator](screens/mod-denied-390-light.png) saw no instance navigation or password prompt. Checked the phone sheets for [a row](screens/mod-queue-details-390-dark.png), [Decide](screens/mod-decide-390-light.png) and [object details](screens/mod-restricted-details-390-light.png). The scope retains the instance name, shield and ink actions across the console and its dialogs.
- Opened the [category menu](screens/mod-queue-category-834-dark.png), selected two categories and verified both parameters in the address. Arrow keys moved focus, Shift+F10 opened the row menu, and Enter opened the case. The j and k keys followed the server order. Returning from a different case restored focus to its row. A short reference sent no request. A complete one found a single case and Enter opened it.
- Inspected the case DOM and requests. No reported file, download, preview, thumbnail or reporter URL was requested or linked. The reach line uses the server's three access results. A [held case refused dismissal](screens/mod-dismiss-held-390-dark.png). Confirmed a quarantine with a required note and a separate notice. Checked the [result](screens/mod-decision-saved-1440-dark.png), [case history](screens/mod-case-decided-1440-light.png) and [member view](screens/mod-restricted-1440-light.png).
- A test session aged by 65 minutes triggered the server's sign-in requirement on entry and [during removal](screens/mod-step-up-decision-390-dark.png). Checked wrong-password handling, repeated category parameters, case-insensitive typed confirmation with surrounding spaces, and preservation of the note, owner notice and confirmation. The network recorded only the original refused decision. Signing in sent no second write.
- Opened [Needs attention](screens/mod-overview-834-light.png), the [bucket callout](screens/mod-buckets-390-dark.png) and the project list. Enter opened the quarantined object with Download disabled. The “Removed objects are in Activity” link opened the project log filtered to `object.remove`. Checked the [empty project](screens/mod-restricted-empty-1024-dark.png).

### Policy and availability

The stricter review used the policy dry run and showed two public buckets belonging to one organization, seven files closing and zero opening. The server left signed-in previews open. Saved the change, inspected [closed sharing](screens/mod-policy-closed-1440-light.png), checked the [weaker review](screens/mod-policy-weaker-390-dark.png), and verified that the member controls for a [public bucket](screens/mod-sharing-closed-bucket-834-light.png) and [signed download](screens/mod-sharing-closed-sign-390-dark.png) were disabled before submission. Signed uploads remain available.

Tested both environment ceilings, [After a hash check](screens/mod-policy-ceiling-834-dark.png) and [Off](screens/mod-policy-disabled-390-light.png). With attestation permitted, gave a [statement](screens/mod-give-1440-dark.png), checked the [record](screens/mod-policy-attested-1024-light.png) and [withdrew it](screens/mod-withdraw-834-light.png). After restarting with permission forbidden, a [previous statement](screens/mod-policy-forbidden-record-834-dark.png) remained readable, opened nothing and could still be withdrawn. The Give action was absent. The sandbox used allowed exposure for open paths and disabled exposure for the refusal checks.

The [loading capture](screens/mod-loading-1440-light.png) delayed a real request. An unmatched category produced [no results](screens/mod-empty-390-dark.png), an invalid organization parameter produced a [server validation error](screens/mod-error-1024-light.png), and disconnecting Chromium kept the [loaded queue](screens/mod-offline-834-dark.png) with Refresh disabled. Also checked a [missing case](screens/mod-case-missing-390-light.png). The 1440 px high-contrast pass covered [Queue](screens/mod-queue-contrast-1440-dark.png), [Case](screens/mod-case-contrast-1440-light.png), [Suspensions](screens/mod-suspensions-contrast-1440-dark.png), [Scanners](screens/mod-scanners-contrast-1440-light.png), [Policy](screens/mod-policy-contrast-1440-dark.png), [sign-in](screens/mod-step-up-contrast-1440-light.png) and [restricted objects](screens/mod-restricted-contrast-1440-dark.png).

## Round 5

| Screen | 1440 | 1024 | 834 | 390 | 320 |
| --- | --- | --- | --- | --- | --- |
| Buckets | [Light](screens/sharing-buckets-closed-1440-light.png) · [Dark](screens/sharing-buckets-closed-1440-dark.png) | [Light](screens/sharing-buckets-closed-1024-light.png) · [Dark](screens/sharing-buckets-closed-1024-dark.png) | [Light](screens/sharing-buckets-closed-834-light.png) · [Dark](screens/sharing-buckets-closed-834-dark.png) | [Light](screens/sharing-buckets-closed-390-light.png) · [Dark](screens/sharing-buckets-closed-390-dark.png) | [Light](screens/sharing-buckets-closed-320-light.png) · [Dark](screens/sharing-buckets-closed-320-dark.png) |
| Public bucket | [Light](screens/sharing-public-closed-1440-light.png) · [Dark](screens/sharing-public-closed-1440-dark.png) | [Light](screens/sharing-public-closed-1024-light.png) · [Dark](screens/sharing-public-closed-1024-dark.png) | [Light](screens/sharing-public-closed-834-light.png) · [Dark](screens/sharing-public-closed-834-dark.png) | [Light](screens/sharing-public-closed-390-light.png) · [Dark](screens/sharing-public-closed-390-dark.png) | [Light](screens/sharing-public-closed-320-light.png) · [Dark](screens/sharing-public-closed-320-dark.png) |
| Object access | [Light](screens/sharing-access-blocked-1440-light.png) · [Dark](screens/sharing-access-blocked-1440-dark.png) | [Light](screens/sharing-access-blocked-1024-light.png) · [Dark](screens/sharing-access-blocked-1024-dark.png) | [Light](screens/sharing-access-blocked-834-light.png) · [Dark](screens/sharing-access-blocked-834-dark.png) | [Light](screens/sharing-access-blocked-390-light.png) · [Dark](screens/sharing-access-blocked-390-dark.png) | [Light](screens/sharing-access-blocked-320-light.png) · [Dark](screens/sharing-access-blocked-320-dark.png) |
| Row menu | [Light](screens/sharing-menu-closed-1440-light.png) · [Dark](screens/sharing-menu-closed-1440-dark.png) | [Light](screens/sharing-menu-closed-1024-light.png) · [Dark](screens/sharing-menu-closed-1024-dark.png) | [Light](screens/sharing-menu-closed-834-light.png) · [Dark](screens/sharing-menu-closed-834-dark.png) | [Light](screens/sharing-menu-closed-390-light.png) · [Dark](screens/sharing-menu-closed-390-dark.png) | [Light](screens/sharing-menu-closed-320-light.png) · [Dark](screens/sharing-menu-closed-320-dark.png) |
| Signing refused | [Light](screens/signed-link-closed-1440-light.png) · [Dark](screens/signed-link-closed-1440-dark.png) | [Light](screens/signed-link-closed-1024-light.png) · [Dark](screens/signed-link-closed-1024-dark.png) | [Light](screens/signed-link-closed-834-light.png) · [Dark](screens/signed-link-closed-834-dark.png) | [Light](screens/signed-link-closed-390-light.png) · [Dark](screens/signed-link-closed-390-dark.png) | [Light](screens/signed-link-closed-320-light.png) · [Dark](screens/signed-link-closed-320-dark.png) |
| Mixed grid | [Light](screens/sharing-grid-null-1440-light.png) · [Dark](screens/sharing-grid-null-1440-dark.png) | [Light](screens/sharing-grid-null-1024-light.png) · [Dark](screens/sharing-grid-null-1024-dark.png) | [Light](screens/sharing-grid-null-834-light.png) · [Dark](screens/sharing-grid-null-834-dark.png) | [Light](screens/sharing-grid-null-390-light.png) · [Dark](screens/sharing-grid-null-390-dark.png) | [Light](screens/sharing-grid-null-320-light.png) · [Dark](screens/sharing-grid-null-320-dark.png) |
| Operator events | [Light](screens/activity-operator-1440-light.png) · [Dark](screens/activity-operator-1440-dark.png) | [Light](screens/activity-operator-1024-light.png) · [Dark](screens/activity-operator-1024-dark.png) | [Light](screens/activity-operator-834-light.png) · [Dark](screens/activity-operator-834-dark.png) | [Light](screens/activity-operator-390-light.png) · [Dark](screens/activity-operator-390-dark.png) | [Light](screens/activity-operator-320-light.png) · [Dark](screens/activity-operator-320-dark.png) |
| Open event | [Light](screens/audit-details-1440-light.png) · [Dark](screens/audit-details-1440-dark.png) | [Light](screens/audit-details-1024-light.png) · [Dark](screens/audit-details-1024-dark.png) | [Light](screens/audit-details-834-light.png) · [Dark](screens/audit-details-834-dark.png) | [Light](screens/audit-details-390-light.png) · [Dark](screens/audit-details-390-dark.png) | [Light](screens/audit-details-320-light.png) · [Dark](screens/audit-details-320-dark.png) |

- **N30 and N31.** Public and Links closed share a line in the title block and in the bucket bar, with a compact wrap at 320 px. The narrow table wraps the warning inside Visibility. The names artwork, downloads and web draw whole. The bucket notice uses the offline notice's gutter and 8 px top inset.
- **N32 and N33.** Disabled menu items show their reason on a second line. Opened the signing dialog before ClamAV quarantined a replacement upload and submitted after the scan. The live refusal ended with a compact outlined Close button.
- **N34 and N35.** Narrow Activity rows have an 8 px column gap and top-aligned action and resource. The event with docked details carries the selected fill and `aria-current`.
- The mixed grid used three synthetic PNGs and one flagged upload. Its preview response had one null URL. The three images loaded through the authenticated preview session, the flagged object kept its tile, and the grid showed no global warning. This supersedes the intercepted preview refusals in round 4. Signed-in previews are independent of public sharing in the current contract.

### Verification

TypeScript 7.1.2, Biome, Stylelint, 22 Bun tests with 88 assertions, the Vite production build and every gzip budget passed in `parcel-web`. Regeneration matched the checked client schema byte for byte. The largest new route was Suspensions at 264.1 of 270 KB gzip. Reviewed the captures in light and dark and checked their dimensions and bytes after copying. Browser checks used Chromium, including Playwright CLI. Other engines and screen reader output remain unverified.

Stopped the embedded server, Chromium, PostgreSQL and ClamAV. The sandbox needed no port forward.

## Moderation round 2

27 December 2026 · [Visual review 5](fable-visual-review-5.md) · [Code review](opus-code-review-moderation.md) · [Design 0.6](../DESIGN.md)

The embedded production app ran in `parcel-web` with PostgreSQL and ClamAV. The [screens](screens/) use synthetic accounts, reports and files. This capture set contains 1,028 PNGs across 114 states named `mod-<state>-<width>-<theme>.png`. Each page has light and dark captures at 1440, 1024, 834, 390 and 320 px. Controls specific to a breakpoint appear at the widths that expose them. The wide queue uses 1680 px and the [landscape suspension list](screens/mod-suspensions-landscape-720-dark.png) uses 720 px. High contrast uses 1440 px in both color schemes.

### Visual review

| ID | Change and evidence |
| --- | --- |
| FABLE-N36 | [Findings at 390](screens/mod-case-scanner-390-light.png) and [after a decision](screens/mod-case-decided-320-dark.png) put the scanner beside the time and the label underneath. Break opportunities follow dots without adding characters to copied text. |
| FABLE-N37 | [Organization and date](screens/mod-suspensions-390-dark.png) stay in the row. Its [menu](screens/mod-suspensions-menu-390-light.png) names Open case and Lift suspension. [Details](screens/mod-suspensions-details-320-dark.png) include the linked case, disabled owners, notice and reason. The menu trigger measured 44 × 44 CSS px with a coarse pointer in all three engines. |
| FABLE-N38 | The [834 px toolbar](screens/mod-queue-834-light.png) fits “Sort · Most severe first” in full. Menus take their natural width. The reference field grows on the next line in [loading](screens/mod-loading-834-dark.png) and [offline](screens/mod-offline-834-light.png) states too. |
| FABLE-N39 | [Permission required](screens/mod-denied-1440-light.png) uses the project shell and Back to project. A non-admin session issued zero admin requests. A [missing case](screens/mod-case-missing-390-dark.png) keeps the instance shell and Back to queue. |
| FABLE-N40 | Scoped sheets scroll beneath actions pinned above the safe area. See [Give attestation](screens/mod-give-320-light.png), [its last field](screens/mod-give-statement-320-dark.png) and [Suspend organization](screens/mod-suspend-390-light.png). |
| FABLE-N41 | [Previous](screens/mod-case-previous-390-dark.png) and [Next](screens/mod-case-next-1440-light.png) use the same Iconsax chevron in opposite directions. |
| FABLE-N42 | [Legal hold](screens/mod-case-hold-390-dark.png) shares the 20 px caption badge treatment with severity and state. |
| FABLE-N43 | The [case reference](screens/mod-case-390-light.png), [row sheet](screens/mod-queue-details-390-dark.png), [typed label and entry](screens/mod-remove-390-light.png) use mono. Checked mixed-case confirmation with surrounding spaces. |
| FABLE-N44 | [Suspend](screens/mod-suspend-1440-dark.png) and [Lift](screens/mod-lift-390-light.png) use the organization name. Suspension still asks for its slug. |
| FABLE-N45 | [Status: All](screens/mod-queue-filtered-834-dark.png) includes the field name. An [invalid organization](screens/mod-error-834-light.png) has no empty tag. |
| FABLE-N46 | [Aligned menus](screens/mod-queue-category-834-light.png) share one treatment. [Phone filters](screens/mod-queue-filters-320-dark.png) leave sort and reference search visible on the queue. |
| FABLE-N47 | [Case facts](screens/mod-case-390-dark.png) wrap as words and values without stranded separators. |
| FABLE-N48 | [Sharing now](screens/mod-policy-390-light.png), the [attestation record](screens/mod-policy-attested-390-dark.png) and the [review](screens/mod-policy-review-320-light.png) stack labels above values. |
| FABLE-N49 | [Suspensions at 1024](screens/mod-suspensions-1024-light.png) preserves the organization, one-line owner count header and linked case. Reason appears at [1440](screens/mod-suspensions-1440-dark.png). |
| FABLE-N50 | [Restricted objects at 1024](screens/mod-restricted-1024-light.png) keeps room for names and underlines the bucket. The operator message appears at [1440](screens/mod-restricted-1440-dark.png). |
| FABLE-N51 | [Sign in and Exit admin](screens/mod-step-up-390-light.png) have matching heights, including [during a decision](screens/mod-step-up-decision-320-dark.png). |
| FABLE-N52 | [Policy with a ceiling](screens/mod-policy-ceiling-834-dark.png) and [Scanners during an outage](screens/mod-scanners-unavailable-1024-light.png) omit links to the current page. |
| FABLE-N53 | [Aligned help and disabled size controls](screens/mod-policy-upload-1024-light.png), [lock and variable](screens/mod-policy-forbidden-390-dark.png), [record spacing](screens/mod-policy-attested-1440-light.png) and [review labels](screens/mod-policy-weaker-834-dark.png). |
| FABLE-N54 | Replaced a synthetic text file while signing was open. ClamAV quarantined it. The [refusal](screens/mod-signed-link-closed-1440-light.png) refreshed the object list and [details after Close](screens/mod-signed-refreshed-390-dark.png). |
| FABLE-N55 | [Statement help](screens/mod-give-statement-390-light.png) distinguishes Cloudflare’s notification address from the address used to submit the statement. |

### Design 0.6

| ID | Change and evidence |
| --- | --- |
| Z1 | [Review](screens/mod-policy-review-1440-light.png) starts with a dry run. Sharing after this change shows states, affected counts, what keeps working and one Closes links mark. [Check again](screens/mod-policy-checked-390-dark.png) refreshes the timestamp. A save checks again. [Changed sharing](screens/mod-policy-sharing-changed-834-light.png) stops the write. [429](screens/mod-policy-429-320-dark.png) uses Retry-After. [Failed recheck](screens/mod-policy-recheck-failed-390-light.png) keeps the last result. [Save without a check](screens/mod-policy-unchecked-1440-dark.png) still sends the version. |
| Z2 | [Sharing now](screens/mod-policy-1024-light.png) counts public buckets and uses “Signed links”. [Review](screens/mod-policy-review-834-dark.png) keeps member previews separate. [After a hash check](screens/mod-policy-no-effect-390-light.png) explains when the unscanned setting counts. |
| Z3 | The server switch controls Give attestation. [Not permitted](screens/mod-policy-forbidden-320-light.png) explains the configuration. An [earlier record](screens/mod-policy-forbidden-record-390-dark.png) shows No effect and [can be withdrawn](screens/mod-withdraw-inactive-390-light.png). A [409](screens/mod-give-forbidden-390-dark.png) keeps the statement and offers Reload policy. |
| Z4 | [Give attestation](screens/mod-give-834-light.png) puts “Open with the next request” before the count. Verified [giving](screens/mod-given-1440-light.png) and [withdrawing](screens/mod-withdrawn-834-dark.png) against the running API. |
| Z5 | [Create bucket](screens/mod-sharing-closed-bucket-390-light.png) explains the private choice before submission. Verified the one-minute config refresh with a browser clock, refresh on focus and refresh after [403 public_exposure_blocked](screens/mod-sharing-refused-bucket-834-dark.png). |
| Z6 | [Create signed URL](screens/mod-sharing-closed-sign-390-dark.png) disables Download while signed downloads are closed. Upload was selected for a writer and creating an upload URL succeeded. |

### Code review

| ID | Change and evidence |
| --- | --- |
| OPUS-M1 | Opening a decision rereads the case. The write includes the exact reviewed timestamp. A second request placed a hold. The [409](screens/mod-decision-changed-390-dark.png) kept the note and required another review. A stale [suspension](screens/mod-suspension-changed-390-light.png) sent its original microsecond timestamp. The server refused the lift and the newer suspension remained. |
| OPUS-M2 | A [concurrent policy change](screens/mod-policy-changed-1440-light.png) rebuilds the review with only nonconflicting edits. Dry run and PATCH both send the original timestamp string. Tested conflicts from either endpoint and count-only changes. |
| OPUS-M3 | The synchronous guard accepted one of two same-tick submissions. Observed one decision POST with [one result](screens/mod-decision-saved-390-dark.png). The policy sent two dry runs and one PATCH through [Save](screens/mod-policy-saved-1440-dark.png). |
| OPUS-S1 | Dropped the response after the server committed a quarantine. [Reload case](screens/mod-decision-no-answer-390-light.png) recovered the decision. There was no automatic retry after the lost response. |
| OPUS-S2 | Object keys, names, reporter details, work, signature and notices use visible Unicode markers. [Copyright evidence](screens/mod-case-report-834-light.png) includes direction and zero-width marks. Tests preserve emoji joiners and variation selectors. |
| OPUS-S3 | Registered another account in a second tab with a decision open. Refocusing the first tab cleared the admin view and sent no decision. A separate test changed identity during the pre-write check and observed zero writes. |
| OPUS-S4 | [Check time and Check again](screens/mod-policy-checked-1440-dark.png) accompany the last answer. A concurrent retention edit preserved the public-sharing draft after closing and reopening review. |
| OPUS-S5 | [Submission tests](../../../web/tests/admin/submissions.test.tsx) cover duplicate actions, stale versions, a lost reply, account changes, successful replay, the order of policy requests, rate limits and failed checks. |
| OPUS-N1 | [Reporter prose](screens/mod-case-copyright-390-light.png) is inset in a well apart from administrator notes. |
| OPUS-N2 | [Mixed alphabets](screens/mod-case-mixed-390-dark.png) marks Latin and Cyrillic or Greek letters in one word. |
| OPUS-N3 | Decisions, policy PATCH and suspension DELETE use idempotency keys. A controlled in-progress response followed a real commit. The retry reused the key, received `Idempotency-Replayed: true`, displayed one success and left one quarantine event. |
| OPUS-N4 | [Access handling](../../../web/src/api/access.ts) lives with the API. [Login destinations](../../../web/src/auth/destination.ts) live with authentication. The moderation tests exercise both. |
| OPUS-N5 | [Largest object](screens/mod-policy-largest-320-dark.png) accepts whole digits and safe byte totals, including on unit changes. The form rejects exponential input. |
| OPUS-N6 | [Filter tags](screens/mod-queue-filtered-1440-light.png) use the filter identifier, so matching organization and category names do not collide. |
| OPUS-N7 | The [two case directions](screens/mod-case-previous-834-light.png) share the chevron described in FABLE-N41. |
| OPUS-N8 | All size budgets passed. Queue has 1.1 KB gzip headroom. Suspensions used 265.6 KB and Overview 266.4 KB of 270 KB each. |
| OPUS-N9 | Submitting the API key form twice in one tick produced one POST and one reveal dialog. Revoked the synthetic key immediately. No token was captured. |

### Ten outstanding capture groups

1. Scrolled [evidence at 1440](screens/mod-case-evidence-1440-dark.png) and [390](screens/mod-case-evidence-390-light.png) includes Uploaded by, loopback address, client string and Organization. No request for reported bytes or previews appeared during case inspection.
2. [Focused row](screens/mod-queue-focus-1440-light.png), [menu](screens/mod-queue-menu-390-dark.png), [previous](screens/mod-case-previous-390-light.png), [next](screens/mod-case-next-390-dark.png), [wide columns](screens/mod-queue-wide-1680-light.png), [3 new cases](screens/mod-queue-new-320-dark.png) and [No open cases](screens/mod-queue-empty-834-light.png).
3. Case [loading](screens/mod-case-loading-1440-light.png), [error](screens/mod-case-error-390-dark.png), [offline](screens/mod-case-offline-320-light.png), [long copyright report](screens/mod-case-copyright-834-dark.png), [expanded](screens/mod-case-report-390-light.png), [kept copy](screens/mod-dismiss-kept-320-dark.png), [decision menu](screens/mod-case-menu-1024-light.png) and [suspended organization](screens/mod-case-suspended-390-light.png).
4. [Refused decision with draft](screens/mod-decision-refused-390-dark.png) and [counter past 1,800 characters](screens/mod-decision-counter-1440-light.png).
5. [Empty suspensions](screens/mod-suspensions-empty-320-dark.png), [disabled owners](screens/mod-suspensions-disabled-834-light.png) and [lift consequences](screens/mod-lift-disabled-390-light.png).
6. [Scanner unavailable and failing count](screens/mod-scanners-unavailable-390-dark.png).
7. Policy [loading](screens/mod-policy-loading-1024-dark.png), [offline](screens/mod-policy-offline-390-light.png), [422](screens/mod-policy-422-1440-light.png), [no scanner](screens/mod-policy-no-scanner-834-dark.png), [type list error](screens/mod-policy-types-320-dark.png) and [size value](screens/mod-policy-largest-390-light.png).
8. Sign in again with a [wrong password](screens/mod-step-up-wrong-390-light.png), [429](screens/mod-step-up-rate-320-dark.png) and [pending](screens/mod-step-up-pending-834-light.png). An expired recent sign-in interrupted a removal. Both drafted fields survived and no second action was sent.
9. Restricted objects [loading](screens/mod-restricted-loading-1440-light.png), [error](screens/mod-restricted-error-390-dark.png) and [row menu](screens/mod-restricted-menu-320-light.png).
10. [320 px queue](screens/mod-queue-320-light.png), [case](screens/mod-case-320-dark.png), [suspensions](screens/mod-suspensions-320-light.png), [scanners](screens/mod-scanners-320-dark.png) and [policy](screens/mod-policy-320-light.png). High contrast includes [Queue](screens/mod-queue-contrast-1440-dark.png), [Case](screens/mod-case-contrast-1440-light.png), [Suspensions](screens/mod-suspensions-contrast-1440-dark.png), [Scanners](screens/mod-scanners-contrast-1440-light.png), [Policy](screens/mod-policy-contrast-1440-dark.png), [sign-in](screens/mod-step-up-contrast-1440-light.png) and [restricted objects](screens/mod-restricted-contrast-1440-dark.png).

### Verification and limits

The sandbox regenerated the API schema byte for byte. TypeScript 7.1.2, Biome, Stylelint, 34 Bun tests with 126 assertions, the Vite production build and every gzip budget passed. The browser checks used Playwright CLI and Playwright. Chromium 154, Firefox 159 and WebKit 27.2 opened the queue, entered a case from the keyboard, opened Decide and suspension details, and loaded Scanners, Policy and restricted objects. Chromium also exercised arrow navigation, Shift+F10, Escape, J/K and return focus. Axe reported zero violations for its WCAG 2 A, AA, 2.1 AA and 2.2 AA tags on those seven views after transitions settled. No physical device or screen reader was used.

Browser response overrides supplied empty lists, a changed queue count, disabled-owner counts, scanner failure and absence, retained and copyright metadata, a non-admin flag, selected refusals and rate limits, a sharing change and a dry-run outage. Delayed requests provided pending states. Server configuration supplied both ceilings and the forbidden attestation record. The case and policy races used real competing writes. The stale suspension used a backdated row with a real DELETE refusal.

Verified the screenshot dimensions and compared every copy byte for byte. Stopped Parcel, PostgreSQL, ClamAV and the browser sessions. No port forward was opened.

## Moderation round 3

27 December 2026 · [Visual review 6](fable-visual-review-6.md) · [Code review and verification](opus-code-review-moderation.md) · [Design 0.7](../DESIGN.md)

This pass refreshed 978 existing screenshots and added 200. The [1,178 new captures](screens/) cover 129 states in Chromium. Each changed view and each of the nine requested groups has light and dark images at 1440, 1024, 834, 390 and 320 px where the control exists. Breakpoint-specific controls appear at the widths that expose them. High contrast uses 1440 px, the wide queue 1680 px and landscape 720 px. The five unchanged sharing and signed-link groups retain their earlier 50 images.

### N57 · Why the frame moved

The previous capture script centered an element with `scrollIntoView({ block: "center" })`. In Chromium at 1440 × 900 this moved the document up 112 px for “Uploaded by” and 336 px for “Retention”. The bug was reachable without the script. The first wheel scroll moved the content. Continued scrolling at its end moved the document by up to 458 px on Case and 822 px on Policy. “Skip to content” moved it by 32 px. Tabbing on to the retention input took the document offset to 818 px.

The scroll container did not establish a positioning context for the absolutely positioned copy status and visually hidden field labels. Their boxes extended the document. The page measured 1,358 px on Case and 1,722 px on Policy. Making the [admin content scroller](../../../web/src/admin/Admin.module.css) their positioning ancestor reduced both to 900 px in the same viewport.

Retook the lower sections with wheel input. The scope bar, heading, actions, tabs and sidebar remained in place wherever present. Centering, repeated wheel input and simulated touch swipes at 1440 and 390 left the document offset at zero on both pages. Chromium’s `window.find` found the text without moving the document. Native browser search chrome was outside this check. At all five widths, “Skip to content” followed by Tab reached the last control on each page with the frame in place. These were [Copy reporter email](screens/mod-case-tab-390-light.png) and [Retention in days](screens/mod-policy-tab-320-dark.png).

| Area | Scrolled captures |
| --- | --- |
| Case | [Evidence](screens/mod-case-evidence-1440-dark.png), [phone](screens/mod-case-evidence-390-light.png), [copyright](screens/mod-case-copyright-320-dark.png), [expanded report](screens/mod-case-report-834-light.png), [high contrast](screens/mod-case-contrast-1440-light.png), [keyboard](screens/mod-case-tab-1440-light.png) |
| Policy | [Uploads](screens/mod-policy-upload-1440-light.png), [types](screens/mod-policy-types-390-dark.png), [largest object](screens/mod-policy-largest-320-light.png), [retention](screens/mod-policy-422-1024-light.png), [no effect](screens/mod-policy-no-effect-834-dark.png), [no scanner](screens/mod-policy-no-scanner-390-light.png), [attested](screens/mod-policy-attested-390-dark.png), [forbidden](screens/mod-policy-forbidden-834-light.png), [earlier record](screens/mod-policy-forbidden-record-320-dark.png), [keyboard](screens/mod-policy-tab-1024-dark.png) |

### Visual review

| ID | Change and evidence |
| --- | --- |
| N56 | The shared refusal places its offer under the message. [Give attestation](screens/mod-give-forbidden-390-light.png) keeps the variable intact even at [320](screens/mod-give-forbidden-320-dark.png). [Reload suspensions](screens/mod-suspension-changed-320-dark.png) leaves the full text width available. |
| N57 | Reproduced and fixed the moving frame. Measurements and captures appear above. |
| N58 | Restricted names truncate on one line in the [list](screens/mod-restricted-320-light.png) and behind its [menu](screens/mod-restricted-menu-320-dark.png). |
| N59 | Loading follows the [case title, reach, sections and rail](screens/mod-case-loading-1440-light.png), [policy groups](screens/mod-policy-loading-834-dark.png) and [restricted rows](screens/mod-restricted-loading-390-light.png). |
| N60 | [Case](screens/mod-case-error-390-light.png) and [Restricted objects](screens/mod-restricted-error-320-dark.png) name the failed read, expose a copyable request ID and offer one retry. |
| N61 | [Rate limit](screens/mod-step-up-rate-320-light.png) uses a 24-hour time and the same field error as [wrong password](screens/mod-step-up-wrong-390-dark.png). Editing the password clears the stale error. Retried sign-in successfully. |
| N62 | [Retention](screens/mod-policy-422-320-dark.png) says “Enter 1 to 3,650 days.” once, on one line clear of the unit. |
| N63 | At [1024](screens/mod-queue-1024-light.png) the reference field and Columns share a row. |
| N64 | [Filters](screens/mod-queue-320-dark.png) omits zero and shows the [active count](screens/mod-queue-filtered-390-light.png). |
| N65 | A [report](screens/mod-case-390-dark.png) contributes one fact with the count. The opening time is spaced separately. |
| N66 | [All cases of this organization](screens/mod-case-evidence-834-dark.png) is an underlined link. Following it selected all statuses for that organization. [3 new cases](screens/mod-queue-new-390-light.png) uses a toolbar button. |
| N67 | The [storage key](screens/mod-case-evidence-1440-light.png) has break opportunities after slashes and can fill a line inside a long segment. The 1440 px example fits five lines. Copy retains the server string. |
| N68 | [Suspension details](screens/mod-suspensions-details-320-light.png) labels the slug and suspension date. |
| N69 | Restored the [Off consequence](screens/mod-policy-review-1440-dark.png), [configuration wording](screens/mod-policy-ceiling-390-light.png), [statement example](screens/mod-give-statement-390-dark.png) and [removal refusal](screens/mod-decision-refused-320-light.png). The contract needs one qualification. [Quarantine](../../../backend/internal/moderation/cases/actions.go#L163) can return `object_gone` for a retained copy. Only removal and placing a hold can safely add “and Parcel holds no copy.” |
| N70 | The [rejected filter](screens/mod-error-1024-dark.png) offers Clear filters. Verified that it removed the invalid query and loaded the queue. |
| N71 | [Mixed alphabets](screens/mod-case-mixed-390-light.png) is a secondary text label with an icon. |

### Design 0.7 and the nine requested capture groups

| ID | Change and evidence |
| --- | --- |
| Z7 | [Changed before opening](screens/mod-decision-open-changed-390-dark.png) uses the newly read case and describes the differences. Entering a valid note enables confirmation immediately. |
| Z8 | A concurrent hold produced a real [refusal](screens/mod-decision-changed-1440-light.png). [Review decision again](screens/mod-decision-reviewed-390-dark.png) kept the differences and note, removed the review button and allowed one confirmation. [Suspend organization](screens/mod-decision-suspend-changed-320-light.png) retained the notice and checkbox and cleared the typed slug. |
| Z9 | An unavailable action offers only Close [on opening](screens/mod-decision-obsolete-834-dark.png) and [after refusal](screens/mod-decision-obsolete-refused-390-light.png). After refusal the original note is read-only. |
| Z10 | [409](screens/mod-decision-refused-390-dark.png) uses caution. [No answer while online](screens/mod-decision-no-answer-390-light.png) uses danger and keeps confirmation enabled. Reload read the committed quarantine. |
| Z11 | [Replaced suspension](screens/mod-suspension-changed-390-light.png) names the current start and case once. [404](screens/mod-suspension-lifted-320-dark.png) says it was already lifted. Neither offers another lift. |
| Z12 | [Unanswered lift](screens/mod-suspension-no-answer-390-dark.png) says the suspension may have been lifted. |
| Z13 | [At the 30-second deadline](screens/mod-decision-timeout-320-light.png) pending ends and the user can retry or reload. See V2 below. |
| Z14 | [Conflicting change](screens/mod-policy-conflict-390-dark.png) says “Your change is not sent.” [Matching change](screens/mod-policy-same-834-light.png) says “The same as your change.” and retains unrelated edits. After a [lost save response](screens/mod-policy-no-answer-390-light.png), [Reload policy](screens/mod-policy-reloaded-320-dark.png) identified the saved change, said “Nothing is left to save.” and offered only Close. |
| Z15 | In [Give attestation](screens/mod-give-changed-390-dark.png), a competing policy write kept the statement and a second press saved with the new version. When sharing was disabled, the [read-only statement](screens/mod-give-changed-blocked-320-light.png) remained with no confirmation. After [no answer](screens/mod-give-no-answer-390-light.png), a reload with no record kept the draft. With a saved record, it closed the dialog and [showed the record](screens/mod-give-reloaded-834-dark.png). |
| Z16 | [Public scanning under an attestation](screens/mod-policy-attested-390-light.png) warns that turning it off leaves public files unscanned. The [review](screens/mod-policy-attested-review-320-dark.png) repeats the consequence when the dry run reports an effective attestation. |

### Code review verification

| ID | Test and observed result |
| --- | --- |
| S5 | [Ten component tests](../../../web/tests/admin/pages.test.tsx) mount the real Decisions, Policy, Suspensions and App components. The harness uses a DOM, the router, the query client and controlled HTTP replies. In isolated sandbox copies, each of the 11 page mutations from the review failed at least one test. Four more mutations also failed tests, for 15 of 15 detected. |
| V1 | A real PATCH committed and the browser received an unreadable body. A second Save policy sent the same PATCH and key before any further dry run. The server returned `Idempotency-Replayed: true` and the page showed [Policy saved](screens/mod-policy-replayed-320-dark.png). The component test checks the request sequence, bodies and key. Reload takes the separate GET path in Z14. |
| V2 | Chromium received repeated `409 idempotency_in_progress` responses delayed by 2.3 seconds. From click to the visible no-answer message took 30.28 seconds. All 13 requests used one key. No further request appeared during capture. A component test also held a retry open through the deadline and checked that the button became usable again. |

The 11 original mutations substituted the live case version, rounded the case version, enabled confirmation after a conflict, skipped the read on opening, removed duplicate-submit protection, dropped the decision key, called a lost answer unsent, rounded the suspension time, dropped the lift key, skipped the focus check and ignored a changed account. The four additional mutations disabled replay before the dry run, skipped reconciliation on reload, replaced the policy key and extended the deadline to 90 seconds. The live-version mutation failed two tests, including the one that changes the page behind an open dialog.

### Checks and limits

The embedded production build ran in `parcel-web` with PostgreSQL, ClamAV and synthetic data. API type regeneration matched byte for byte. TypeScript 7.1.2, Biome at the repository’s error threshold, Stylelint, 44 Bun tests with 171 assertions, Vite and every gzip budget passed. Vite still warns about minified chunks over 500 kB. Queue used 269.3 of 270 KB gzip.

Playwright CLI opened the affected routes. Chromium 154, Firefox 159 and WebKit 27.2 entered a case from the queue with Enter, opened Decide and suspension details, and loaded Scanners, Policy and Restricted objects. Centering content on Case and Policy kept the document at offset zero in all three engines. Chromium also covered keyboard navigation, menu dismissal, return focus and the capture matrix. Axe reported zero violations on the seven Chromium views with the WCAG 2 A, 2 AA, 2.1 AA and 2.2 AA tags. No physical phone or screen reader was used.

Real competing writes exercised case and policy conflicts. A backdated suspension row led to a real DELETE refusal and the newer suspension remained. The server settings supplied the sharing ceilings. Browser overrides supplied selected metadata, empty and pending states, denied access, scanner outages, rate limits, obsolete actions, the lift 404 and malformed replies. The timeout used delayed in-progress responses. This pass records implementation evidence for review.

Reviewed contact sheets for all 129 states and individual captures of narrow, scrolled and conflict layouts. Verified dimensions, theme pairs and byte equality for all 1,178 copies. Stopped the server, PostgreSQL, ClamAV and the browser sessions. No port forward was opened.

### N63

At 1440 px the [default queue](screens/mod-queue-1440-light.png), [filtered queue](screens/mod-queue-filtered-1440-dark.png) and [3 new cases](screens/mod-queue-new-1440-light.png) fit on one line. With the [longest menu values and 3 new cases](screens/mod-queue-longest-new-1440-dark.png), the reference field, new cases, Refresh and Columns move together to the second line. The same holds with [Could not be scanned](screens/mod-queue-category-longest-1440-light.png) selected.

Reviewed both themes. The 1024 and 834 px toolbars matched the approved captures pixel for pixel. Chromium, Firefox and WebKit kept Columns at the end of the reference row at six widths from 768 to 1680 px. A simulated summary increase supplied the three new cases.
