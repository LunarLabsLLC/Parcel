# Parcel design system and interface contract

| | |
| --- | --- |
| Status | Normative |
| Version | 0.39 |
| Last reviewed | 2026-12-30 |
| Applies to | `web/`, `packages/ui`, `packages/tokens`, the public download and share pages, the pages the server renders in `backend/internal/publicpage`, and every screenshot used for approval |
| Related | [Colour contrast report](contrast.md), `packages/brand/BRAND.md`, `packages/brand/design/colors.json`, `packages/tokens/tokens.json`, [engineering feasibility review](reviews/opus-feasibility.md), [visual review](reviews/fable-visual-review.md), [ADR 0007: content moderation](../adr/0007-content-moderation.md), [threat model](../security/threat-model.md), [moderation feasibility review](reviews/opus-feasibility-moderation.md), [review of the public pages](reviews/fable-public-pages-review.md), [guide to Cloudflare's CSAM Scanning Tool](../self-hosting/cloudflare-csam.md), [product requirements, phase 2](../architecture/prd.md#phase-2-storage-product), [ADR 0002: storage](../adr/0002-storage-abstraction.md), [ADR 0004: tenancy and authorization](../adr/0004-tenancy-and-authz.md), [ADR 0008: share links](../adr/0008-sharing.md), [S3 compatibility](../storage/s3-compatibility.md), [security review of the instance audit log](reviews/opus-instance-audit-review-1.md), [visual review of the instance audit log](reviews/fable-instance-audit-review-1.md) |

This page is the implementation contract for Parcel's interface. It is not a mood board. People and coding agents follow it unless a maintainer approves an exception in writing. When code and this page disagree, fix the code or change this page in the same pull request with the reason.

Parcel is a self-hostable platform for object storage, CDN delivery, asset management, file sharing, package registries and software releases. Tagline: Store anything. Deliver everywhere.

## Contents

1. [Rules that do not bend](#1-rules-that-do-not-bend)
2. [Design objective](#2-design-objective)
3. [Brand](#3-brand)
4. [Information architecture](#4-information-architecture)
5. [Layout](#5-layout)
6. [Colour](#6-colour)
7. [Typography](#7-typography)
8. [Shape, borders and elevation](#8-shape-borders-and-elevation)
9. [Iconography](#9-iconography)
10. [Motion](#10-motion)
11. [Components](#11-components)
12. [Tables and lists](#12-tables-and-lists)
13. [States](#13-states)
14. [Accessibility](#14-accessibility)
15. [Screen briefs](#15-screen-briefs)
16. [Implementation notes](#16-implementation-notes)
17. [Review and approval](#17-review-and-approval)
18. [Governance and open decisions](#18-governance-and-open-decisions)

---

## 1. Rules that do not bend

1. **Parcel is an engineering workspace.** Every screen helps someone find an object, check a state, compare rows or take a safe action. It never looks like a marketing page.
2. **Tables first.** Comparable things go in a table or list. A grid of cards is allowed only where the content is a picture (the asset and file grid views).
3. **Only tokens.** Product code uses `--pc-*` custom properties from `packages/tokens`. No hex value, pixel radius, duration or shadow is written in a feature file.
4. **One brand colour, one job.** The accent appears only on things a person can act on: primary buttons, links, selection, focus. It never decorates.
5. **Status has a shape.** Every status shows an icon and a word. Colour is the third signal, never the only one.
6. **Almost no boxes.** Group with space, alignment and one hairline. A bordered container needs a reason: it floats, it scrolls on its own, or it is a control.
7. **Behaviour comes from React Aria Components.** Styling is Parcel's own. No pre-styled component library is imported into a feature.
8. **Iconsax is the only icon system.** See [section 9](#9-iconography).
9. **Archivo for headings, Inter for text, JetBrains Mono for machine values.** Nothing else.
10. **Every action works.** No placeholder buttons, sample statistics, invented findings or fake charts. A feature that is not built is not in the interface.
11. **Every feature ships all its states**: loading, empty, error, permission denied, offline, partial and not configured. See [section 13](#13-states).
12. **Keyboard reaches everything.** Every drag has a non-drag path.
13. **Themes are data.** A new theme is a token block. No component contains a theme selector.
14. **Secrets are shown once.** Credentials appear in full at creation only, and never in logs, toasts, URLs or screenshots.
15. **Destructive actions name their target and state their effect** before they run.
16. **Sentence case, plain words.** No filler copy, no exclamation marks, no metaphors for ordinary actions.

---

## 2. Design objective

### 2.1 Who uses Parcel and for what

| Person | Typical question |
| --- | --- |
| Developer shipping software | Is the build uploaded, and what is its URL or install command? |
| Operator running the instance | Is storage healthy, is the edge serving, what is filling the disk? |
| Maintainer publishing releases | Which files are in this release, and is the download page correct? |
| Teammate sharing a file | How do I get a link that expires on Friday? |
| Visitor with a link | What is this file, is it safe, how do I download it? |

The first four work in the authenticated workspace. The fifth sees only the public pages and never needs an account.

### 2.2 Principles

1. **The object is the interface.** Paths, digests, versions, sizes and URLs are the content. Show them in full where there is room, truncate in the middle where there is not, and make every one copyable.
2. **Answer, then decorate, then delete the decoration.** A screen opens to answer one question. Anything that does not help answer it or act on it goes.
3. **Dense and calm.** Rows are 28 or 36 px high. Calm comes from alignment, a strict type ramp and few colours, not from empty space.
4. **Show the route.** Parcel's subject is how a stored thing reaches someone: bucket, zone, edge, visitor. Where a route exists, draw it as a plain left-to-right line of named steps.
5. **Safe by default.** Public exposure, deletion and credential scope are always visible next to the action that changes them.
6. **Same place, every time.** Filters sit above the table, primary action at top right, destructive actions last in a menu.
7. **The terminal is a peer.** Wherever a task has a CLI or API form, show the exact command beside the button.

### 2.3 Family

Parcel is a LunarLabs product. It shares the parent's type and motion and keeps its own colour and shapes.

| Aspect | Shared with LunarLabs | Parcel's own |
| --- | --- | --- |
| Type | Archivo headings, Inter text | A denser ramp that tops out at 24 px in the workspace |
| Colour | Accent reserved for interactive elements | Berry and its plum-tinted neutrals from `packages/brand` |
| Themes | Lunar and Lamplight themes take the parent's two colours | Light, Dark, OLED and both high contrast themes |
| Shape | 8 px controls, 12 px floating panels, 16 px dialogs, 4 pt spacing | Square two-tone tiles, no pills |
| Motion | `cubic-bezier(0.22, 1, 0.36, 1)`, 0.98 press scale | Spring easing for floating layers and direct manipulation |
| Copy | Sentence case, plain, verifiable | The exact command beside the control |

Parcel must not be mistaken for Shipyard, its sibling for CI/CD.

| | Shipyard | Parcel |
| --- | --- | --- |
| Ground | Neutral graphite, near black in dark mode | White, or plum `#302333` with clear layer steps |
| Accent | Blue, with dock orange | Berry `#BA1D64` |
| Type | IBM Plex Sans and Mono | Archivo, Inter, JetBrains Mono |
| Icons | Tabler | Iconsax |
| Shell | Top bar and sidebar | Sidebar only; the page header carries breadcrumb and actions |
| Radius | 6 and 8 px | 8, 12 and 16 px |
| Identity device | Pipeline graph | Two-tone tiles and the storage-to-delivery route |

### 2.4 Reference patterns

Borrow the pattern named, inside Parcel's own look. Do not copy any product's skin.

| Product | Borrow | Leave |
| --- | --- | --- |
| Linear | Row density, keyboard-first lists, quiet sidebar, type discipline | Its purple and its issue-tracker layout |
| Vercel | Hairline borders, surfaces that differ by one step, deployment-style detail headers | Black-and-white minimalism as an identity |
| Cloudflare | Zone-scoped navigation, inline statistics with a time range, rule builders | The orange and the marketing banners |
| Sentry | Severity that reads at a glance, issue detail with the action beside the evidence | Stack-trace chrome |
| Raycast | Command palette structure, visible shortcuts, action panel | Translucent window styling |
| GitHub and Cloudsmith | Package pages with install commands first, release pages with assets and checksums | Social features |

---

## 3. Brand

### 3.1 Marks

The brand is final. The symbol is **Folio**, a folder in two pieces, and the palette is **Berry**. All artwork is supplied by `packages/brand/` (owned by the branding thread) and is read-only for product work. This page does not define, redraw or restyle it. `packages/brand/BRAND.md` governs clear space, minimum sizes and misuse.

| Place | Artwork in `packages/brand/` | Size |
| --- | --- | --- |
| Sidebar header, expanded | `logo/small/` | 96 px wide. Never below 80 px |
| Sidebar rail | `logo/mark/` | 24 px high |
| Any place from 16 to 23 px | `logo/mark/micro.svg`, in one colour | As needed |
| Onboarding welcome screen | `logo/mark/` | 96 px high |
| Sign-in, and the header of each onboarding step | `logo/mark/` | 48 px high |
| Public download, share and report pages, and the closed-link notices | `logo/horizontal/`, or the instance's own logo if one is set | At least 112 px wide |
| About dialog, instance settings | `logo/horizontal/` | At least 112 px wide |
| Browser tab | `web/favicon.svg`, with `web/favicon.ico` as fallback | As supplied |
| Web app manifest | The entries in `web/manifest-icons.json` | As supplied |
| Installed app, launchers | `icons/app/` | As supplied |
| Link previews | `banners/og.png` | As supplied |

Each logo folder holds the same variants:

| File | Use |
| --- | --- |
| `primary.svg` | Light themes: Light, Lamplight, High contrast light |
| `reverse.svg` | Dark themes: Dark, OLED, Lunar, High contrast dark |
| `black.svg`, `white.svg` | One-colour output |
| `currentColor.svg` | Inline, where the logo must follow the text colour, such as forced-colours mode |

Rules:

- Leave a quarter of the mark's height clear on every side.
- A logo that is a link has the accessible name "Parcel". A logo beside the written name is decorative and hidden from assistive technology.
- The brand gradient belongs to the artwork. It never fills a button, a header, a chart or a background in the product.
- Folio is never used as a file, folder or feature icon. Folder rows use the Iconsax `folder-2`, so the two are never confused.
- Motion on stage screens uses the two pieces named `tab` and `pocket` in `logo/mark/parts.svg`. The pieces move together and the seam between them stays open.
- An instance may replace the logo on its public pages. The workspace always shows Parcel's.

### 3.2 Brand colour

Berry is defined once, in `packages/brand/design/colors.json`. The token source does not copy its values. `packages/tokens/tokens.json` refers to them by path, such as `@palette.600`, `@dark.accent` or `@neutral.900`, and the token build reads the brand file.

| Role | Light themes | Dark themes |
| --- | --- | --- |
| Filled button | `#BA1D64`, white label | `#D3327C`, white label |
| Links, accent text and small marks | `#BA1D64` | `#FF95C6` |
| Focus ring | `#94134F` | `#FF95C6` |
| Canvas | `#FFFFFF` | `#302333` |
| Sidebar and wells | `#FAF5F8` | `#241B28` |
| Surface | `#FFFFFF` | `#352638` |
| Menus and dialogs | `#FFFFFF` | `#3C2F40` |
| Text | `#241B28` | `#FFFAFC` |
| Secondary text | `#68596A` | `#D7C9D3` |
| Destructive button | `#681D0D`, white label | `#FFB264`, `#381B09` label |

The dark column applies to Dark, and its accent, focus and destructive values also apply to OLED and Lunar. Lamplight takes the light column's accent, focus and destructive values on its own warm ground. The two high contrast themes derive their own values from the same hues at 7:1, because the fixed brand values were chosen for 4.5:1.

Components never use these values directly. They use the semantic tokens in [section 6](#6-colour), which resolve to them.

When the brand package changes:

1. Run `bun run build` in `packages/tokens`. It reads `colors.json` again and regenerates `tokens.css`, `accent.json` and [contrast.md](contrast.md). It stops with an error if a referenced colour is missing or any pair misses its ratio.
2. Read the "Hue separation" note at the end of the contrast report.
3. Capture the approval screenshots again ([section 17](#17-review-and-approval)).

### 3.3 Voice

- Sentence case everywhere, including buttons, titles and menu items.
- Buttons are verb plus object: "Create bucket", "Purge cache", "Copy link". Never "Submit", "OK" or "Confirm".
- Say what happened and what to do: "Upload failed: the bucket is over its 50 GiB quota. Raise the quota or delete objects."
- Use the product's nouns exactly: organization, project, bucket, object, asset, zone, rule, repository, package, release, share link, credential.
- A file is something on a person's device. Once Parcel stores it, it is an object: "3 objects already exist", not "3 files already exist".
- No "Welcome back", no "Oops", no "seamless", no "powerful", no exclamation marks.
- Numbers carry units. Sizes use binary units (KiB, MiB, GiB) from one shared formatter, with the exact byte count in the tooltip and on copy.
- Times are relative in lists ("2 min ago") with the absolute ISO 8601 time in a tooltip and in the `datetime` attribute. Audit views show absolute time with the UTC offset.
- An absolute date reads `26 Jan 2027`, and with a time `26 Jan 2027, 14:02 UTC`. Never a locale's numeric form (`1/26/2027`) and never a raw timestamp with fractions of a second; the ISO 8601 value is what Copy gives.

---

## 4. Information architecture

### 4.1 Model

```text
Instance                      one Parcel deployment: sign-in providers, the quota of each organization
└─ Organization               tenant: members, teams, roles, service accounts, credentials, audit log
   └─ Project                 working context: everything below belongs to one project
      ├─ Buckets → Objects    object storage. A bucket is managed by Parcel, or attached from an S3 bucket that already exists
      ├─ Assets               media view over objects, with variants
      ├─ Zones → Rules        CDN delivery
      ├─ Repositories → Packages → Versions
      ├─ Releases → Files
      └─ Share links          each opens one object
```

Three kinds of actor work in an organization: a person, a service account and a team. A team is never signed in; it only carries grants for the people in it. They are told apart by shape everywhere: a person is a round avatar, a service account is a square tile with `cpu`, a team is a square tile with `profile-2user`. **0.22.** Versions before gave a team `people`, which the sidebar rows Members and People carry.

The API names these `orgs` and `projects`. The interface says "organization" and "project". The screen that older notes call workspace selection is the organization chooser ([section 15.3](#153-organization-chooser)).

Every person has one personal organization, which cannot be shared or deleted. It is listed first in the switcher with a "Personal" tag. Its settings leave out Members and deletion and say why.

### 4.2 Scopes

There are four scopes. Each has its own sidebar content inside the same shell, and the scope is always readable from the sidebar header and the breadcrumb root.

| Scope | Entered from | Sidebar header shows | Sidebar content |
| --- | --- | --- | --- |
| Project | Default after sign-in | Organization tile, `organization / project` | The eleven project areas below |
| Organization | Switcher, "Organization settings" | Organization tile and name, "Back to project" row | Projects, Members, Teams, Roles, Service accounts, API credentials, Sharing, Security, Usage and quotas, Audit log, General, in that order. Teams, Service accounts, Security and Usage and quotas each join when the server has them. Sharing is there for a person with `shares.settings.manage`. **0.28.** "Usage and quotas" has the icon `driver` and is there for a person whose organization role has `bucket:read` ([section 15.36](#1536-usage-and-quotas)). **0.22.** Members, Teams, Roles and Service accounts are there for a person with `member:read`, with the icons `people`, `profile-2user`, `user-tag` and `cpu`. A personal organization has no Members and no Teams ([section 15.33](#1533-roles), rule 11). A lead of a team who lacks `member:read` has Teams alone, with the teams they lead ([section 15.34](#1534-teams-and-project-access)). "Service accounts" carries the count of the notices about keys that the person has not seen ([section 15.35](#1535-service-accounts)) |
| Account | Account menu | The person's avatar and name, "Back" row | Profile, Sign-in and security, Sessions, Appearance, Accessibility, Notifications |
| Instance | Account menu, instance admins only | Instance host name, "Exit admin" row | See [section 15.18](#1518-instance-administration) |

Instance administration is deliberately unlike organization administration. See the scope bar and its other markers in section 15.18.

### 4.3 Project navigation

Order is fixed. It is never reordered by usage or role.

| # | Label | Icon (Iconsax) | Holds |
| --- | --- | --- | --- |
| 1 | Overview | `home-2` | Health, attention list, recent activity for the project |
| 2 | Object storage | `folder-2` | Buckets and the object browser |
| 3 | Assets | `gallery` | Media library with previews and variants |
| 4 | CDN | `global` | Zones, hostnames, cache rules, purge, edge regions |
| 5 | Registries | `box` | Package repositories and packages |
| 6 | Releases | `tag` | Versions, release files, download pages |
| 7 | Sharing | `link-2` | Share links, quick shares, upload tools and the project's sharing settings |
| | *8 px gap* | | |
| 8 | Analytics | `chart-2` | Traffic, storage and download measurements |
| 9 | Activity | `activity` | Audit trail for the project |
| | *8 px gap* | | |
| 10 | Access | `key` | The people, teams and service accounts that reach the project, API credentials, publishing tokens |
| 11 | Settings | `setting-2` | Project name, defaults, quotas, deletion |

The gaps are space, not labelled groups. An area a person's role can never open is hidden; the order of the rest does not change. A direct link to a hidden area shows the permission-denied state. An area with no page yet is absent, not a placeholder: Settings appears when project settings exist, and it never holds appearance, which belongs to the account ([section 15.17](#1517-account)).

### 4.4 Switcher

The sidebar header is one button showing the organization tile and `organization / project`. It opens a popover:

```text
┌──────────────────────────────────────────┐
│ Search organizations and projects…       │
├──────────────────────────────────────────┤
│ acme                                     │
│   web-assets                          ✓  │
│   mobile-builds                          │
│   internal-packages                      │
│   + Create project                       │
│ nightfall-labs                           │
│   launcher                               │
├──────────────────────────────────────────┤
│ Organization settings                    │
│ All organizations                        │
└──────────────────────────────────────────┘
```

- Type to filter. Arrow keys move, Enter switches, the current project carries a tick.
- Switching project keeps the current area: from Registries in one project to Registries in the next.
- Organization tiles are square two-tone tiles with the organization's initials. People are round avatars. Things are square, people are round, everywhere.

### 4.5 Command palette

`Ctrl K` or `⌘ K` opens it from anywhere. It is the fastest route to any object and the only global search.

- Width `--pc-layout-palette` (640 px), top third of the viewport, `--pc-shadow-3`, 16 px radius.
- Sections in order: actions for the current page, jump to (areas, buckets, zones, repositories, releases), recent, appearance.
- Each row: 24 px tile in the area's colour, title, context path in secondary text, shortcut at the right.
- Inside a bucket, typed text also offers "Find objects starting with …" for the current prefix.
- A destructive command never runs from the palette. It opens the same confirmation the button would.
- The footer shows the keys: `↵` open, `Ctrl ↵` open in a new tab, `Esc` close.

### 4.6 Routes

Proposed map. The router becomes the source of truth once it exists; keep this table in step with it.

| Route | Screen |
| --- | --- |
| `/login`, `/register`, `/recover`, `/invite#<token>` | Authentication. The invitation token travels in the URL fragment, so it never reaches a server log |
| `/welcome` | Onboarding |
| `/orgs` | Organization chooser |
| `/:org/:project` | Project overview |
| `/:org/:project/storage/:bucket/*key` | Bucket browser and object details |
| `/:org/:project/assets`, `/cdn/:zone`, `/registries/:repository/:package/:version`, `/releases/:release`, `/sharing`, `/analytics`, `/activity`, `/access`, `/settings` | Project areas |
| `/:org/:project/sharing`, `/sharing/links/:link`, `/sharing/tools`, `/sharing/settings` | Sharing: the links, one link, upload tools ([sections 15.25](#1525-sharing) to [15.27](#1527-upload-tools)) and the project's sharing settings ([section 15.37](#1537-sharing-policy-and-settings)). `:link` is the link's id, never its public address |
| `/:org/:project/storage/-/attach` | Attach a bucket ([section 15.29](#1529-attached-buckets)) |
| `/:org/-/…` | Organization scope: `members`, `teams/:team`, `roles/:role`, `service-accounts/:account`, `credentials`, `sharing`, `security`, `usage`, `audit`, `general`. **0.22.** `:team` and `:account` are the server's IDs. `:role` is the role's key: `owner`, `admin`, `developer`, `viewer`, or `custom-` and the ID. No key is `create`, so `roles/create` is the page that makes a role |
| `/:org/:project/access`, `/access/create`, `/access/people` | **0.22.** Access of a project: the keys, the page that creates one, and who has access ([section 15.34](#1534-teams-and-project-access)) |
| `/account/…` | Account scope. `/account/security` is Sign-in and security ([section 15.31](#1531-sign-in-and-security)). **0.35.** `/account/sessions` is Sessions ([section 15.40](#1540-ending-sessions)) **0.36.** The page is not built with issue #62. It is issue #69 |
| `/login/continue` | Where a person lands after a sign-in provider: the same stage, at the step the server names ([section 15.1](#151-authentication)). Proposed; question 33 |
| `/admin/authentication`, `/admin/organizations` | Sign-in providers and the quotas of organizations ([sections 15.30](#1530-single-sign-on) and [15.36](#1536-usage-and-quotas)) |
| `/admin/people` | **0.19.** Find one account by its email address and reset its two-step sign-in ([section 15.38](#1538-people)). The address is never part of the route. **0.33.** And create a recovery link for it ([section 15.39](#1539-recovery-link)) |
| `/admin/audit` | **0.37.** The audit log of the instance ([section 15.41](#1541-instance-audit-log)). The route has no parameter and no query: no filter, no cursor and no event is ever part of the address |
| `/recover`, `/recover#<token>` | **0.33.** The recovery page ([section 15.39](#1539-recovery-link)). The token of a recovery link travels in the fragment, as an invitation's does. Without one the page says who can help. No organization can take the slug `recover` |
| `/s/{link}`, on the content address | The public page of a share link, with `/raw`, `/download` and `/oembed` under it ([section 15.11](#1511-public-share-page)). The server renders it and the router never draws it |
| `/:org/:project/storage/-/restricted` | Restricted objects of a project ([section 15.24](#1524-restricted-objects-of-a-project)). A bucket name has at least three characters and starts with a letter or digit, so `-` is never a bucket |
| `/admin/…` | Instance scope. Every page needs a sign-in from the last hour ([section 15.23](#1523-sign-in-again-for-instance-administration)) |
| `/admin/moderation`, `/admin/moderation/cases/:case`, `/admin/moderation/suspensions`, `/admin/moderation/scanners`, `/admin/moderation/policy` | Moderation ([section 15.19](#1519-moderation)) |
| `/report`, on the app's address | The report page ([section 15.20](#1520-report-a-file)). The server renders it. The app opens it with an ordinary link and a full page load, never through the router, and the development proxy sends it to the server. No organization can take the slug `report` |
| `/c/{bucket ID}/{key}`, on the content address | A file. A browser that asks for a closed one gets a notice ([section 15.22](#1522-closed-links)) |
| Public, outside the app shell | Download page and share page |

List state lives in the URL: prefix, filters, sort, view mode, selected object. A copied URL reopens the same view. **0.37.** One exception: `/admin/audit` keeps nothing in the address, because reading that list is recorded with its filters ([section 15.41](#1541-instance-audit-log)).

### 4.7 Who decides what

Phase 2 adds settings at three levels. Each lives at exactly one, and the other levels read it without a control. A person who cannot change a setting is told who can, by role and never by a guess at a name.

| Setting | Decided by | Where | What everyone else sees |
| --- | --- | --- | --- |
| Whether public buckets and signed links are served. Share links follow signed links | Instance administrator | Instance, Moderation, Policy ([section 15.19](#1519-moderation)) | The reason beside the disabled control ([sections 15.21](#1521-moderation-states-in-the-workspace) and [15.25](#1525-sharing)) |
| Sign-in providers, and whether passwords and passkeys are offered | Instance administrator | Instance, Authentication ([section 15.30](#1530-single-sign-on)) | The buttons on the sign-in screen |
| What an organization is allowed to store, as a storage quota and an object quota | Instance administrator | Instance, Organizations ([section 15.36](#1536-usage-and-quotas)) | Organization, Usage and quotas, read only, in the block "Quotas of acme" with the operator's host |
| **0.28.** The organization's own quotas and those of its projects and buckets, never above what the operator allows | Members with `quota:manage`: Owner, Admin, and a custom role that was given it | Organization, Usage and quotas | The same page, read only, for a member whose organization role has `bucket:read`. The block marks the quota that is in effect |
| **0.28.** What organizations and personal organizations are allowed by default, how many organizations one person can create, and the marks of the notices | Instance administrator | The server's configuration: the six settings named in section 15.36 | Instance, Organizations shows the values, with no control. An organization follows the default unless the administrator set a value for it. Nobody in an organization is told which of the two it has |
| **0.28.** How many organizations one person can create, where it differs from the instance's number | Instance administrator | Instance, People | The person reads the number only when they are refused |
| **0.28.** Whether registration is open | Instance administrator | The server's configuration, `PARCEL_REGISTRATION`. It stays closed until new organizations get both quotas | Instance, Authentication says so and names what is missing. The sign-in screen gives no reason |
| Which endpoints a bucket may be attached from, and whether its objects may leave the organization | Instance administrator | The server's configuration | The refusal in the attach form, and "Members only" on the bucket's page ([section 15.29](#1529-attached-buckets)) |
| Whether the S3 endpoint is on, and its address | Instance administrator | The server's configuration | The connection details of a bucket ([section 15.28](#1528-s3-access)) |
| Requiring two-step sign-in in an organization | Owners of the organization | Organization, Security ([section 15.32](#1532-requiring-two-step-sign-in)) | A member without it gets the set-up state for that organization only |
| **0.22.** The longest life of a key of a service account | Owners of the organization | Organization, Security (section 15.32) | The limit under "Key expires", where a key is made or rotated ([section 15.35](#1535-service-accounts)) |
| **0.22.** Who is in one team, and its name and description | Members with `team:manage`, and the leads of that team | The team's page ([section 15.34](#1534-teams-and-project-access)) | The team, read only, with `member:read` |
| Custom roles, teams, service accounts and project access | Members with `role:manage`, `team:manage`, `service_account:manage` and `project:grant`. **0.22.** The last one can also be held in one project alone | Organization scope ([sections 15.33](#1533-roles) to [15.35](#1535-service-accounts)), and Access in a project | Read-only pages with `member:read`, or none without it |
| The quota of a bucket | Members with `bucket:update`. **0.28.** With `quota:manage`: `bucket:update` alone reads the quotas and cannot change them ([section 15.36](#1536-usage-and-quotas)) | The bucket | The bar in the bucket list |
| The sharing policy: how long links live, who can open them, how uploads are named, and whether projects and members may choose differently | Members with `shares.settings.manage` in the organization | Organization, Sharing ([section 15.37](#1537-sharing-policy-and-settings)) | The value and "Set by" the organization, in the project's settings and beside each control it fixes |
| A project's sharing settings: its bucket for quick shares, its own values where the organization allows, and stricter limits | Members with `shares.settings.manage` on the project | Project, Sharing, Settings (section 15.37) | Everyone who creates links reads the tab, and each dialog starts from it |
| How long the links of one key live | The key's creator, or a member with `shares.settings.manage` | The key ([section 15.13](#1513-api-credentials)) | The column "Links expire" of the upload keys |
| What a device uploads: the bucket, and file names, folder and whether a link is made where they differ from the project's settings | Whoever sets the device up, with `api_key:create` and `shares.create`, inside the settings above | Project, Sharing, Upload tools. A choice that differs is written into the device's set-up file | The key in the list of credentials, with its bucket |
| A person's password, passkeys, authenticator app and connected providers | That person | Account, Sign-in and security | An owner sees only whether two-step sign-in is on. **0.19.** An instance administrator can reset a person's two-step sign-in and nothing more, on the page People ([section 15.38](#1538-people)), and the person is told. **0.33.** The administrator can also create a recovery link, with which the person sets a new password themselves ([section 15.39](#1539-recovery-link)). The administrator never sets or reads a password. **0.35.** The administrator can also sign a person out everywhere, which changes none of these, and the person is told ([section 15.40](#1540-ending-sessions)) |

Rules:

- **No setting has two homes.** An organization page never shows a control for something the instance decides, and the instance scope never edits a team or a role.
- **Sharing is the one setting with levels**, since version 0.9: the organization, the project, the key and the link. Each level has its own control for its own value. A level never shows a control for a value another level fixed: it shows the value, a lock and the name of that level. Section 15.37 has the rules.
- **Instance pages keep the five markers** of [section 15.18](#1518-instance-administration), ink buttons and the recent sign-in included. A page that an owner uses has none of them.
- **A value from the server's configuration is shown and cannot be changed.** It reads "Set in the server's configuration", and names the variable when the server reports it.
- An administrator of the instance who is also an owner of an organization meets the same setting in two places with two looks. That is intended: the look says which hat is on.

---

## 5. Layout

### 5.1 Shell

```text
┌──────────────┬───────────────────────────────────────────────┬──────────────┐
│ Parcel    «  │ Breadcrumb                Actions   Primary   │              │
│ Switcher     ├───────────────────────────────────────────────┤  Inspector   │
│ Search  ⌘K   │ Toolbar: filters · view · density             │  (optional)  │
│              ├───────────────────────────────────────────────┤              │
│ Overview     │                                               │              │
│ Object stor… │ Work area                                     │              │
│ Assets       │                                               │              │
│ …            │                                               │              │
│              ├───────────────────────────────────────────────┤              │
│ Transfers    │ Status line: selection · loaded count         │              │
│ Account      │                                               │              │
└──────────────┴───────────────────────────────────────────────┴──────────────┘
```

| Part | Token | Value | Notes |
| --- | --- | --- | --- |
| Sidebar | `--pc-layout-sidebar` | 248 px | On `--pc-bg-sunken`, with a `--pc-border-subtle` hairline on its inner edge in every theme. The shell always draws it, so the themes where the two grounds are equal (OLED, high contrast) need no special case |
| Sidebar header | `--pc-toolbar` | 48 / 40 / 56 px | The compact logo at the left, linking to the project overview, and the collapse control at the right. Below it the switcher, then search |
| Sidebar rail | `--pc-layout-sidebar-rail` | 56 px | The mark at 24 px, then icons only, with tooltips on the right. The resting state from `md` up to `xl`, where `[` opens the full sidebar over the page as the phone's drawer does. At `xl` and wider `[` switches between the full sidebar and the rail |
| Page header | `--pc-toolbar` | 48 / 40 / 56 px | Breadcrumb left, actions right. Sticky |
| Toolbar | `--pc-toolbar` | 48 / 40 / 56 px | Only on list pages. Sticky under the header |
| Inspector | `--pc-layout-inspector` | 360 px, 320 to 480 | Resizable. `--pc-border-default` on its left edge. Toggle with `]` |
| Status line | `--pc-row-header` | 32 / 28 / 40 px | Only on list pages. Selection count and loaded count |
| Page gutter | `--pc-gutter` | 24 / 16 / 16 px | Left and right of the work area |

Values read comfortable / compact / coarse pointer. Sizes on this page are CSS pixels at the browser's default font size of 16 px; [section 16.2](#162-styling) says which of them ship in `rem`.

There is no global top bar. The breadcrumb, not a title bar, says where you are; the page title sits in the work area on detail pages and is the last breadcrumb on list pages.

### 5.2 Page templates

Choose one. Do not invent a seventh without a design review.

| Template | Use | Structure |
| --- | --- | --- |
| List | Buckets, zones, repositories, releases, share links, credentials, members | Header, toolbar, full-width table, status line |
| List with inspector | Object browser, assets, activity | List plus the inspector for the focused row |
| Detail | Object, zone, package version, release | Title block, tabs, main column, 320 px facts rail at the right |
| Form | Settings, create flows longer than a dialog | Single column capped at `--pc-layout-content-form` (720 px), left aligned |
| Overview | Project overview, analytics, instance health | Stacked sections separated by space and one hairline, no card grid |
| Stage | Authentication, onboarding, organization chooser | One centred column of 360 px on a full-bleed ground |
| Public | Download page, share page, report page, closed-link notices | One centred column capped at `--pc-layout-content-public` (960 px). A form or a notice takes 560 px |

### 5.3 Grid and breakpoints

- Base unit 4 px. Vertical rhythm is the row height; every line height is a multiple of 4.
- Tables are fluid and fill the work area. Text columns in forms and prose are capped (720 and 680 px) and left aligned, never centred in the workspace.
- Detail pages use a fluid main column and a fixed 320 px facts rail with a 32 px gap.

| Name | Min width | Shell behaviour |
| --- | --- | --- |
| Phone | 0 | Sidebar becomes a drawer opened from the header. Inspector becomes its own full-width route. Tables keep identity, status and one measure; the rest moves into the row's expansion |
| `sm` | 640 px | As phone, with two measures in tables |
| `md` | 768 px | Sidebar rail. Inspector opens as a sheet from the right over a scrim |
| `lg` | 1024 px | Sidebar rail, with the full sidebar over the page on `[`. Inspector docks beside the list, which keeps at least 608 px |
| `xl` | 1280 px | Full sidebar. Facts rail appears on detail pages |
| `2xl` | 1536 px | No change in structure. Tables gain optional columns |

Media queries write the breakpoints in `rem` (40, 48, 64, 80 and 96), because a custom property cannot be used there. A person who raises the browser's font size gets the narrower layout sooner.

The information architecture is the same at every width. Nothing is available on desktop and missing on a phone except multi-file drag and drop and column resizing, which have the alternatives in [section 14.3](#143-pointer-and-drag).

### 5.4 Spacing

| Token | Value | Typical use |
| --- | --- | --- |
| `--pc-space-half` | 2 px | Optical nudge inside a component only |
| `--pc-space-1` | 4 px | Icon to label in dense rows, menu padding |
| `--pc-space-2` | 8 px | Icon to label, gap between buttons, cell padding (compact) |
| `--pc-space-3` | 12 px | Cell padding (comfortable), field to help text |
| `--pc-space-4` | 16 px | Between fields, popover padding |
| `--pc-space-6` | 24 px | Page gutter, dialog padding, between groups in a form |
| `--pc-space-8` | 32 px | Between sections on a page |
| `--pc-space-12` | 48 px | Between major sections on overview pages |
| `--pc-space-16` to `--pc-space-24` | 64 to 96 px | Stage and public pages only |

`--pc-space-5` (20 px) and `--pc-space-10` (40 px) exist for the rare in-between. No other value is allowed.

### 5.5 Density

A person chooses Comfortable or Compact in Account, Appearance. It sets `data-density` on the root element and applies everywhere. A coarse pointer overrides both.

| Token | Comfortable | Compact | Coarse pointer |
| --- | --- | --- | --- |
| `--pc-control-sm` | 28 | 24 | 44 |
| `--pc-control-md` | 32 | 28 | 44 |
| `--pc-control-lg` | 40 | 36 | 48 |
| `--pc-row` | 36 | 28 | 48 |
| `--pc-row-header` | 32 | 28 | 40 |
| `--pc-nav-item` | 32 | 28 | 44 |
| `--pc-cell-x` | 12 | 8 | 12 |
| `--pc-toolbar` | 48 | 40 | 56 |
| `--pc-gutter` | 24 | 16 | 16 |

Heights ship in `rem`; `--pc-cell-x` and `--pc-gutter` are spacing and stay in `px`. Density changes heights and padding only. Type sizes do not change. No page defines a third density.

---

## 6. Colour

### 6.1 How the tokens are built

```text
packages/brand/design/colors.json   the Berry palette. Read-only source of brand colour
packages/tokens/
  tokens.json        the only file people edit. Refers to brand colours as @palette.600, @dark.canvas and so on
  src/color.ts       OKLCH maths, contrast, tone derivation. Also used at runtime for custom accents
  scripts/build.ts   resolves every theme, writes the three generated files, fails on a missed ratio
  tokens.css         generated. Import once at the app root
  accent.json        generated. Accent presets and, per theme, the context a custom accent is derived in
docs/design/contrast.md             generated. The measured ratios
```

- Neutrals are written per theme in one of three ways: a reference to a brand colour, an OKLCH lightness and chroma on that theme's hue, or a fixed hex where a parent colour is pinned.
- Light and Dark take their grounds, text and borders from the brand's neutral ramp. Values the ramp does not have, such as tertiary text, are written in OKLCH on the same plum hue.
- The accent and danger tones are **pinned** to the brand's values in the standard themes. Their hover, pressed, subtle and border colours are derived from the pinned fill.
- Success, caution and info are **derived**. Each starts from one seed colour, and the builder moves lightness until every required ratio holds on every ground of that theme.
- Hover and active fills are translucent so they work on any ground. The builder composites them over each ground before checking contrast.
- Product code reads `tokens.css` and `accent.json`. It never reads `tokens.json`, whose brand references are unresolved.

### 6.2 Neutral roles

| Token | Role |
| --- | --- |
| `--pc-bg-canvas` | Page ground |
| `--pc-bg-sunken` | Sidebar, table header band, code and value wells |
| `--pc-bg-surface` | A panel that sits in the page and needs its own ground. Rare |
| `--pc-bg-raised` | Popovers, menus, dialogs, the transfers dock |
| `--pc-bg-hover`, `--pc-bg-active` | Translucent fills for hover and for pressed or current |
| `--pc-bg-inverse`, `--pc-text-inverse` | Tooltips and toasts |
| `--pc-bg-disabled`, `--pc-text-disabled` | Disabled controls |
| `--pc-border-subtle` | Row dividers and other hairlines that only organise |
| `--pc-border-default` | Edges of floating layers and of the inspector |
| `--pc-border-strong` | Edges that identify a control: inputs, checkboxes, secondary buttons. At least 3:1 on every ground |
| `--pc-text-primary` | Names, values, headings |
| `--pc-text-secondary` | Labels, supporting values |
| `--pc-text-tertiary` | Metadata, placeholders, timestamps. Still at least 4.5:1 on every ground |
| `--pc-scrim` | Behind dialogs and sheets |

### 6.3 Tone roles

The same eight roles exist for `accent`, `success`, `caution`, `danger` and `info`.

| Token | Role |
| --- | --- |
| `--pc-{tone}-solid` | Filled control or indicator |
| `--pc-{tone}-solid-hover`, `--pc-{tone}-solid-active` | Its states |
| `--pc-{tone}-on-solid` | Label or glyph on the fill |
| `--pc-{tone}-text` | Text and icons in that tone on any ground |
| `--pc-{tone}-subtle`, `--pc-{tone}-subtle-hover` | Tinted ground: selected row, status badge, callout |
| `--pc-{tone}-border` | Outlines, and marks that carry no label, in that tone. At least 3:1 on every ground |

`--pc-focus` is the focus ring colour.

How fills behave:

- **A filled control always carries a label or a glyph**, and that label measures at least 4.5:1 on the fill. In every standard theme the accent fill is a mid tone with a white label: `#BA1D64` on light grounds, `#D3327C` on dark ones.
- **In dark themes the label identifies the control, not the edge of the fill.** `#D3327C` measures 3.19:1 on the Dark canvas and 3.04:1 on its surface, but 2.70:1 on the raised ground of menus and dialogs. A button there is still found by its white label at 4.65:1.
- **A mark with nothing on it never uses `solid`.** The tab line, a progress bar, a range fill, a drop outline and a chart highlight use `--pc-{tone}-border`, which holds 3:1 on every ground. In dark themes that is `#FF95C6` for the accent.
- **Danger differs from the accent in lightness, not only in hue.** It is oxblood `#681D0D` with a white label in light themes and amber `#FFB264` with a dark `#381B09` label in dark themes, so the two fills stay apart for people who cannot tell the hues apart.
- **High contrast dark** uses a light tint with a dark label for every tone, at 7:1.

### 6.4 Accent and status never share a shape

Hue alone cannot be trusted to separate the accent from a status: the brand colour may change, and many people cannot tell some hues apart. Shape carries the difference.

| | Accent | Status |
| --- | --- | --- |
| Appears on | Buttons, links, selection, focus, progress of an action the person started | A state Parcel reports |
| Form | Fills, underlines, rings | An 8 px dot or a 16 px icon followed by a word |
| Solid fill | Primary button, checked control | Never on a row. A solid danger button exists only in the footer of a destructive confirmation |
| Text alone | Links | Never. A status word always has its icon |

Severity uses one fixed set of icons and words:

| Level | Tone | Icon (bold style) | Example words |
| --- | --- | --- | --- |
| Healthy, done | `success` | `tick-circle` | Active, Healthy, Published, Synced |
| In progress | `info` | `refresh-circle` | Replicating, Deploying, Scanning, Issuing certificate |
| Needs attention | `caution` | `warning` | Expiring, Degraded, 83% of quota, Unsigned |
| Failed, blocked | `danger` | `danger` | Failed, Offline, Quota reached, Revoked |
| Inactive | neutral (`--pc-text-secondary`) | `minus-circle` | Paused, Disabled, Draft, Archived |

Moderation adds words to this set and no icon: the states an owner sees are in [section 15.21](#1521-moderation-states-in-the-workspace), and the severity and case words of the queue are in [section 15.19](#1519-moderation).

### 6.5 Tiles and chart series

**Tiles** are Parcel's identity device: a square with a tinted ground and a two-tone (bulk style) icon in a deeper tone of the same hue. Tokens: `--pc-tile-{blue|cyan|green|amber|coral|rose|neutral}-bg` and `-fg`. A glyph on its tile measures at least 4.5:1.

| Tile colour | Area | File kinds |
| --- | --- | --- |
| blue | Object storage | Code, text, data |
| rose | Assets | Images |
| cyan | CDN | Web pages, style sheets |
| amber | Registries | Archives and packages |
| green | Releases | Installers, executables |
| coral | Sharing | Video, audio |
| neutral | Analytics, Activity, Access, Settings, organizations | Folders, unknown |

Tiles appear where identity helps: object and asset rows, the command palette, the switcher, overview section headings, empty states. The sidebar uses plain icons, not tiles, so it stays quiet. A tile never carries a status.

**Chart series** use `--pc-series-1` to `--pc-series-6`, each at least 3:1 on every ground. A chart shows at most six series; a seventh is grouped as "Other". Series are told apart by direct labels and by marker shape or dash as well as hue. Status tones are never used as series colours.

### 6.6 Themes

| Id | Name | Scheme | Level | Ground |
| --- | --- | --- | --- | --- |
| `light` | Light | light | AA | White. Sidebar `#FAF5F8`, text `#241B28`, from the brand's neutral ramp |
| `dark` | Dark | dark | AA | Plum `#302333`, with the sidebar at `#241B28`, surfaces at `#352638` and menus and dialogs at `#3C2F40` |
| `oled` | OLED | dark | AA | Pure black canvas for emissive screens. Surfaces above it are plum-tinted at OKLCH lightness 0.18 and 0.225 |
| `contrast-light` | High contrast light | light | AAA | White, 7:1 text, 4.5:1 control edges |
| `contrast-dark` | High contrast dark | dark | AAA | Black, 7:1 text, 4.5:1 control edges |
| `lunar` | Lunar | dark | AA | The LunarLabs night ground `#11163A` with its layer steps |
| `lamplight` | Lamplight | light | AA | Warm paper at hue 80°, for long sessions and bright rooms |

Dark themes are never near black, with one exception. OLED exists so that emissive panels can switch pixels off; even there, every surface above the canvas is tinted and stepped.

**Selection model**

- The root element always carries a concrete `data-theme`. A small inline script in the document head sets it before first paint from the stored preference.
- "System" is a preference, not a theme. It maps the operating system's light and dark setting to a day theme and a night theme the person chose (defaults `light` and `dark`). When the system asks for more contrast, it maps to the two high contrast themes.
- Without JavaScript, `tokens.css` falls back through `prefers-color-scheme` and `prefers-contrast` media queries, so public pages are themed correctly.
- `data-theme` also works on any element. The theme picker previews each theme by setting it on a small sample, with no extra CSS.

### 6.7 Custom accent

A person may replace the accent in Account, Appearance, with one of the presets (`lunar`, `teal`, `green`, `amber`, `ink`) or any colour. Berry is the default.

- `@parcel/tokens/accent.json` holds the presets and, for each theme, the context a tone is derived in: its grounds, label colour and required ratios.
- The app calls `deriveTone(colour, contexts[theme])` from `@parcel/tokens/color` for each theme and writes the eight `--pc-accent-*` properties and `--pc-focus` as inline custom properties on the root element. `--pc-focus` takes the derived `text` value.
- The derived values for every theme are cached with the preference, so the inline head script applies them before first paint.
- Choosing Berry removes the inline properties, and the theme's own values apply again.
- The function moves lightness until the ratios hold, so no choice can produce unreadable text. The build proves this for all 360 hues on every theme ([contrast report](contrast.md#custom-accent)).
- A derived accent follows the same model as Berry: a mid-tone fill with a white label, and a lighter tone for text and marks in dark themes.
- A custom accent changes interactive colour only. Status tones, tiles, chart series and the supplied brand artwork do not change. High contrast themes accept a custom accent and still hold 7:1.

### 6.8 Rules

- No gradient in product chrome. The only gradients in the product are inside supplied brand artwork.
- No colour is used for decoration. If a coloured thing is not a control, a status, a tile or a series, make it neutral.
- A tinted row or badge uses `subtle` with `text`; never coloured text on a coloured fill of another tone.
- Never place text on a tile ground or on a fold plane.

---

## 7. Typography

### 7.1 Families

| Role | Family | Licence | Source |
| --- | --- | --- | --- |
| Headings and the tagline | Archivo, variable | SIL Open Font License 1.1 | `packages/brand/design/fonts` |
| Text and controls | Inter, variable | SIL Open Font License 1.1 | `packages/brand/design/fonts` |
| Machine values | JetBrains Mono, variable | SIL Open Font License 1.1 | To be added to the repository with its licence file |

Headings are Archivo Bold and the tagline is Archivo Medium. Text is Inter Regular and controls are Inter Semibold.

Fonts are self-hosted as WOFF2 with `font-display: swap`. Inter is preloaded. No font is fetched from a third party. One written exception: the closed-link notices of [section 15.22](#1522-closed-links) use the system fallback of each stack, because the content address loads nothing but the file it was asked for. The supplied Archivo and Inter files are Latin subsets, so other scripts fall back to the system font until wider subsets are supplied.

### 7.2 Ramp

Each style is one `font` shorthand token plus a tracking token: `font: var(--pc-text-body); letter-spacing: var(--pc-tracking-body);`. Sizes and line heights below are pixels at a 16 px root and ship in `rem` (`body` is `0.875rem/1.25rem`), so text follows the font size set in the browser as well as zoom.

| Token | Family | Size / line | Weight | Tracking | Use |
| --- | --- | --- | --- | --- | --- |
| `--pc-text-display` | Archivo | 32 / 40 | 700 | -0.025em | Stage and public pages only |
| `--pc-text-tagline` | Archivo | 16 / 24 | 500 | 0 | The line under a display heading on stage and public pages |
| `--pc-text-title-1` | Archivo | 24 / 32 | 700 | -0.02em | Page title on detail pages. One per page |
| `--pc-text-title-2` | Archivo | 18 / 24 | 700 | -0.015em | Section title, dialog title |
| `--pc-text-title-3` | Archivo | 15 / 20 | 700 | -0.01em | Group heading, inspector title, empty state title |
| `--pc-text-body` | Inter | 14 / 20 | 400 | 0 | Default text, forms, menus |
| `--pc-text-small` | Inter | 13 / 20 | 400 | 0 | Table cells, sidebar, buttons, secondary text |
| `--pc-text-caption` | Inter | 12 / 16 | 500 | 0 | Table headers, field labels, badges, timestamps |
| `--pc-text-micro` | Inter | 11 / 16 | 600 | 0.02em | Key hints, chart axes. Never a sentence |
| `--pc-text-code` | JetBrains Mono | 13 / 20 | 400 | 0 | Commands, code blocks, key fields |
| `--pc-text-code-small` | JetBrains Mono | 12 / 16 | 400 | 0 | Object keys, digests and versions in tables |

Emphasis inside a style uses `--pc-weight-medium` (500) or `--pc-weight-semibold` (600). Buttons and the name column of a table are `small` at 600.

### 7.3 Rules

- Nothing in the workspace is larger than 24 px. `display` is for the stage and public pages.
- Sentence case. Capitals only for acronyms and units (CDN, TLS, SHA-256, GiB).
- Numbers that can change or be compared use `font-variant-numeric: tabular-nums` and align right.
- Mono is for values a machine reads: keys, paths, digests, versions, hostnames, commands, tokens. It is not decoration.
- Long keys and digests truncate in the middle so the start and the end stay visible: `builds/parcel-1.4.2-…-amd64.tar.gz`, `sha256:9f2c…e41a`. There is one ellipsis, and the end keeps the whole extension. The full value is in the tooltip, on focus and on copy.
- Body text measures at most 72 characters per line. Secondary text under a control is at most two lines.
- Links are `--pc-accent-text` with an underline inside sentences, and without one in tables and navigation where the whole cell is the target.
- No text is set in a status colour without its icon.
- **0.18.** Interface text uses typographic apostrophes and quotation marks: U+2019 in "the provider's", U+201C and U+201D around a name. Mono values keep the straight ones, because a person copies them. This document writes both straight, so a line taken from it gets the typographic marks in the interface.
- **0.20.** No line breaks inside "two-step" or "sign-in". Each stays whole in a title, a label, a button and a sentence, at every width down to 320 px, so "two-step sign-in" wraps at its space alone. Text that is copied keeps the plain hyphen.

---

## 8. Shape, borders and elevation

### 8.1 Radius

| Token | Value | Use |
| --- | --- | --- |
| `--pc-radius-xs` | 2 px | Focus ring inner corner on tiny targets |
| `--pc-radius-sm` | 4 px | Checkboxes, badges, tags, key hints, tooltips, tiles of 20 and 24 px |
| `--pc-radius-md` | 8 px | Buttons, inputs, menu items, callouts, tiles of 32 and 40 px |
| `--pc-radius-lg` | 12 px | Popovers, menus, the transfers dock, tiles of 56 px, thumbnails |
| `--pc-radius-xl` | 16 px | Dialogs, sheets, the command palette |
| `--pc-radius-full` | 9999 px | Avatars of people, switch tracks, progress bars. Never buttons, badges or tags |

A nested corner is the outer radius minus the padding between them: an 8 px menu item inside a 12 px menu with 4 px padding.

### 8.2 Borders

- Hairlines are 1 px (`--pc-border-hairline`). There is no 2 px border except the focus ring.
- Rows are separated by `--pc-border-subtle`. Columns are not separated.
- A section is separated from the next by 32 px of space. Add a `--pc-border-subtle` rule only between unlike things, such as a table and a form.
- Controls that must be found without their label (inputs, checkboxes, switches off) use `--pc-border-strong`.

### 8.3 Elevation

Borders before shadows. Only a layer that floats has a shadow.

| Level | Ground | Edge | Shadow | Used by |
| --- | --- | --- | --- | --- |
| 0 | `canvas` or `sunken` | none | none | Page, sidebar, tables |
| 1 | `surface` | `border-subtle` | none | The rare in-page panel |
| 2 | `raised` | `border-default` | `--pc-shadow-1` | Menus, popovers, select lists, tooltips |
| 3 | `raised` | `border-default` | `--pc-shadow-2` | Dialogs, sheets, the transfers dock |
| 4 | `raised` | `border-default` | `--pc-shadow-3` | Command palette, an item being dragged |

In dark themes the border does most of the work; the shadow only separates overlapping layers.

---

## 9. Iconography

### 9.1 System

Parcel uses **Iconsax** and nothing else for interface icons. Icons are taken through the team's Iconsax MCP server (`search_icons`, `get_icon`, `get_icon_as_code`).

Facts checked against that server in December 2026:

- Icons are drawn on a 24 × 24 grid.
- Linear icons use a 1.5 px stroke with round caps and round joins.
- Bulk icons are filled shapes whose secondary layers are drawn at reduced opacity: 0.4 or 0.6 in the icons checked.
- The server is the team's licensed Iconsax source. It returns 1,210 icons in six styles and labels that set "Iconsax Free". Every icon named on this page exists in it. An icon the server does not return is not used.
- Some icons arrive wrapped in a `clip-path` group with a generated id and a full-size clipping rectangle. Remove that wrapper when adding an icon, so repeated icons on a page do not share ids.

### 9.2 Styles

Three of the six styles are used. Outline, broken and two-tone stroke are not.

| Style | Role | Where |
| --- | --- | --- |
| **Linear** | The default | Navigation, buttons, menus, table cells, form fields |
| **Bold** | Selected or asserted | The current navigation item, status icons, a checked toggle button |
| **Bulk** | Identity | Inside tiles only |

A control does not mix styles. A navigation item moves from linear to bold when it becomes current, and that is the only style change that carries meaning.

### 9.3 Sizes and stroke

| Token | Size | Stroke at that size | Use |
| --- | --- | --- | --- |
| `--pc-icon-sm` | 16 px | 1 px | Table cells, small and medium buttons, menus, badges |
| `--pc-icon-md` | 20 px | 1.25 px | Navigation, large buttons, page header actions |
| `--pc-icon-lg` | 24 px | 1.5 px | Empty states without a tile, stage screens |

- Render only at 16, 20 and 24 px. The stroke scales with the icon; never set `stroke-width` or apply `vector-effect` to change it.
- Bulk icons render at 16 px in 20 and 24 px tiles, 20 px in a 32 px tile, 24 px in a 40 px tile and 32 px in a 56 px tile.
- Icons take `currentColor`. Default colour is `--pc-text-secondary`; the current navigation item and hovered controls use `--pc-text-primary`.
- An icon beside a label is decorative and hidden from assistive technology. An icon without a label is a button with an accessible name and a tooltip.
- Icon to label gap is 8 px, or 4 px in compact rows.

### 9.4 Registry

All icons live in one module, `packages/ui/src/icons`, exposed as `<Icon name="folder-2" variant="linear" size="sm" />`. Feature code never embeds SVG or imports another icon package. A new icon is added to the registry from the MCP server, in the three styles used.

Names below were confirmed to exist in the set. Confirm each glyph by eye when adding it.

| Meaning | Icon | Meaning | Icon |
| --- | --- | --- | --- |
| Upload | `export-arrow` | Download | `import-arrow` |
| Copy, copied | `copy`, `copy-success` | Link | `link-2` |
| Delete | `trash` | Edit, rename | `edit-2` |
| Search | `search-normal` | Filter | `filter` |
| Sort | `sort` | More actions | `3-dots-more` |
| Add | `add` | Remove | `minus` |
| Disclosure and menus | `arrow-down4`, `arrow-up3`, `arrow-left3`, `arrow-right4` | Go to | `arrow-right3` |
| Refresh, retry | `refresh-arrow` | Purge cache | `flash` |
| Folder, open folder | `folder-2`, `folder-open` | New folder | `folder-add` |
| Document | `document-text` | Code | `code` |
| Image | `image` | Video | `video-square` |
| Versions | `layer` | Package | `box` |
| Release | `tag` | Region | `location` |
| Route | `routing-2` | Hostname | `global` |
| Lock, unlock | `lock`, `unlock` | Visible, hidden | `eye`, `eye-slash` |
| Credential | `key` | Verified | `shield-tick` |
| Passkey | `finger-scan` | Person, people | `user`, `people` |
| Time | `clock` | Date | `calendar` |
| Sidebar, inspector | `sidebar-left`, `sidebar-right` | Command | `command` |
| List view, grid view | `row-vertical`, `grid-2` | Offline | `cloud-cross` |
| Information | `info-circle` | Sign out | `logout` |
| Instance scope, an operator's decision | `shield-security` | Moderation, report a file | `flag` |
| Scanner | `scan` | Abuse report | `message-text` |
| Legal hold | `judge` | Quarantine | `shield-cross` |
| Release, dismiss | `shield-tick` | Suspend | `slash` |
| Paste from the clipboard | `clipboard-text` | Screenshot tool | `monitor` |
| Attached bucket | `cloud-connection` | Audio | `audio-square` |
| Single sign-on | `security-user` | Two-step sign-in | `password-check` |
| Role | `user-tag` | Service account | `cpu` |
| Opens in a new tab | `export-arrow2` | Sign-in and security | `lock` |
| Team | `profile-2user` | Usage and quotas | `driver` |
| The organizations of an instance | `buildings` | Activity, audit log | `activity` |

The eight from `shield-security` to `slash` were confirmed against the server for version 0.3. The eight after them were confirmed for version 0.8, each in linear, bold and bulk. A team is `people` and a passkey is `finger-scan`, which the table already had. `flag` is the area and the act of reporting. It is never the status of an object: an object under review takes the `warning` icon of section 6.4. Version 0.9 adds no icon. A rule that a level above fixed takes `lock`, the link of an upload key takes `key`, and the callout on someone else's link takes `info-circle`. The three were looked up on the server again, each in linear, bold and bulk. Version 0.11 corrects the chevrons. In the set they do not share a number: the four are `arrow-down4`, `arrow-up3`, `arrow-left3` and `arrow-right4`. `arrow-up4` is an arrow in a circle and `arrow-left4` an arrow in a square, and neither is a chevron. The four were looked up on the server in the linear style. Version 0.11 also adds `export-arrow2`, a box with an arrow leaving it, for a link that opens in a new tab. It is never `export-arrow`, which is Upload. It was looked up on the server in the linear style. Version 0.15 adds no icon. "Sign-in and security" in the account scope takes `lock`, which the table had. "Authentication" in the instance scope is single sign-on and takes `security-user`. Version 0.22 gives a team `profile-2user`, two heads, where the sentence above says `people`. `people` stays the icon of the sidebar rows Members and People, which would otherwise stand beside Teams with the same icon. It was looked up on the server in linear, bold and bulk.

**0.28.** `driver` and `buildings` were confirmed against the server for version 0.28, each in linear, bold and bulk. Their glyphs are still to be checked by eye.

**0.33.** Version 0.33 adds no icon. A recovery link that waits takes `refresh-circle`, the icon of "In progress" in [section 6.4](#64-accent-and-status-never-share-a-shape), and its sheet takes `copy` and `copy-success`. No button of [section 15.39](#1539-recovery-link) has an icon of its own. These three, with `tick-circle`, `warning`, `danger`, `shield-security` and `arrow-right3`, were looked up on the server again on 29 Dec 2026.

**0.35.** Version 0.35 adds no icon. "Sign out all other sessions" on the page Sessions takes `logout`, as the same button of [section 15.31](#1531-sign-in-and-security) does, and no other button that [section 15.40](#1540-ending-sessions) adds has an icon. Its callouts take `tick-circle`, `warning` and `info-circle`. These four and `danger` were looked up on the server again on 30 Dec 2026, `logout` in linear and the others in bold.

**0.37.** Version 0.37 adds no icon to the module and one row to the table. `activity`, a line that rises in a rounded square, is the icon that Activity uses in the build, and the table did not name it. The sidebar row "Audit log" of the instance scope takes it ([section 15.41](#1541-instance-audit-log)), and "Load newest events" takes `refresh-arrow`. `activity` was looked up on the server on 30 Dec 2026 in linear, bold and bulk, and `refresh-arrow` in linear.

Status icons are listed in [section 6.4](#64-accent-and-status-never-share-a-shape).

### 9.5 System glyphs

The set has no plain tick and no plain cross. Two glyphs are drawn to Iconsax geometry (24 grid, 1.5 px stroke, round caps and joins, no fill) and live in the same registry:

| Name | Path |
| --- | --- |
| `tick` | `M5.5 12.5 9.75 16.75 18.5 7.5` |
| `close` | `M6.5 6.5 17.5 17.5M17.5 6.5 6.5 17.5` |

No other glyph is drawn in-house without a design review.

### 9.6 Ecosystem marks

Registry formats and operating systems (npm, PyPI, Maven, OCI, Windows, macOS, Linux and so on) are trademarks, not icons. They are a separate asset class:

- Taken from each project's official artwork, after its brand terms have been read and recorded beside the file.
- Shown in one colour (`currentColor`) at 16 or 20 px in tables, and in their own colours only in the title block of a repository or package page.
- Always accompanied by the format name in text.
- Where no mark can be used, show the `box` icon and the format name.

### 9.7 Never

- No emoji as icons.
- No sparkle, wand or brain for automation. Automated things say what they do.
- No icon in a coloured circle. Identity uses a square tile.
- No icon used only to fill a gap.

---

## 10. Motion

### 10.1 Tokens

| Token | Value | Use |
| --- | --- | --- |
| `--pc-duration-press` | 120 ms | Hover, press, colour change |
| `--pc-duration-quick` | 160 ms | Tooltip, small disclosure |
| `--pc-duration-base` | 200 ms | Menu, popover, select list |
| `--pc-duration-slow` | 320 ms | Dialog, sheet, inspector, sidebar collapse |
| `--pc-duration-spring` | 420 ms | Anything using a spring curve |
| `--pc-duration-stage` | 480 ms | Stage screens only |
| `--pc-duration-fade` | 120 ms | Opacity. The only duration that survives reduced motion |
| `--pc-ease-out` | `cubic-bezier(0.22, 1, 0.36, 1)` | Entrances. The LunarLabs curve |
| `--pc-ease-in` | `cubic-bezier(0.64, 0, 0.78, 0)` | Exits |
| `--pc-ease-in-out` | `cubic-bezier(0.65, 0, 0.35, 1)` | Moves between two visible positions |
| `--pc-ease-spring` | `linear()` curve, damping 0.82 | Floating layers and panels. About 1% overshoot |
| `--pc-ease-spring-lively` | `linear()` curve, damping 0.62 | Small objects only: a tick landing, a tile arriving, a dropped item settling. About 8% overshoot |
| `--pc-distance-sm`, `-md`, `-lg` | 4, 8, 16 px | Travel of an entering layer |
| `--pc-press-scale` | 0.98 | Pressed buttons and tiles |

The spring curves are sampled from a damped spring by the token build. Where `linear()` easing is not supported, fall back to `--pc-ease-out` with `@supports`.

### 10.2 What moves

| Element | Motion |
| --- | --- |
| Button, row, menu item | Colour over `press`. Buttons scale to `press-scale` while pressed |
| Menu, popover | Fade and rise `distance-sm` over `base`, `ease-out`. Exit is a fade over `fade` |
| Dialog | Fade and scale from 0.98 over `spring`, `ease-spring`. Scrim fades over `base` |
| Inspector, sheet, sidebar | Slide over `spring`, `ease-spring` |
| Tab indicator, segmented control thumb | Slides between positions over `spring`, `ease-spring` |
| Transfers dock | Expands and collapses over `spring`, `ease-spring`. A finished row's tick uses `ease-spring-lively` |
| Drag and drop | The dragged item lifts to level 4. On drop it settles with `ease-spring-lively` |
| Skeleton to content | Cross-fade over `fade` |
| Stage screens | See [section 15.1](#151-authentication) and [15.2](#152-onboarding) |

### 10.3 What never moves

- Table rows when data refreshes. New rows appear in place; a "3 new" control at the top brings them in on request.
- Numbers. They do not count up.
- Page content on navigation in the workspace. A route change is immediate; only the skeleton cross-fades.
- Anything behind text a person must read, copy or keep.
- Nothing loops except a progress indicator for work in progress.
- No parallax, glow, shimmer sweep or ambient gradient.

Animate only `transform` and `opacity`. An animation never blocks input: a click during a transition counts.

### 10.4 Reduced motion

The motion preference is System, On or Reduced. Reduced sets `data-motion="reduced"` on the root; On sets `data-motion="full"`; System follows `prefers-reduced-motion`.

In reduced motion the tokens change, not the components: every duration except `fade` becomes 0 ms, every distance becomes 0 and the press scale becomes 1. Components that follow the tokens then cross-fade in place, in the same order, with nothing lost. Progress indicators stay but do not sweep.

---

## 11. Components

Every component is built on the matching React Aria Components primitive and styled through its state data attributes (`data-hovered`, `data-pressed`, `data-focus-visible`, `data-selected`, `data-disabled`, `data-invalid`, `data-entering`, `data-exiting`). Components live in `packages/ui`. A feature never restyles a native element to look like one.

Sizes below are comfortable density; the density tokens resolve the rest.

### 11.1 Button

| Variant | Rest | Hover | Use |
| --- | --- | --- | --- |
| Primary | `accent-solid`, label `accent-on-solid` | `accent-solid-hover` | The one main action of a page or dialog |
| Secondary | Transparent, 1 px `border-strong`, label `text-primary` | `bg-hover` | Other actions |
| Quiet | Transparent, no border | `bg-hover` | Toolbars, rows, icon buttons |
| Danger | As secondary with label `danger-text` | `danger-subtle` | Starts a destructive flow |
| Danger solid | `danger-solid`, label `danger-on-solid` | `danger-solid-hover` | Only the confirming button inside a destructive dialog |
| Link | `accent-text`, no ground | Underline | Inline navigation |

- Heights `--pc-control-sm`, `-md`, `-lg`. Horizontal padding 8, 12, 16 px. Radius `md`.
- Label `small` at 600, or `body` at 600 on large. Icon `sm`, or `md` on large, 8 px from the label.
- One primary button per page region and per dialog.
- Pending: the button keeps its width, shows a 16 px spinner in place of its icon, ignores further presses and stays focusable. A status message announces the work.
- Without an icon, the spinner sits over the centre of the label. The label stays in place, invisible but still available to screen readers.
- Disabled buttons use `bg-disabled` and `text-disabled`, and explain why in a tooltip or adjacent text. Prefer leaving a button enabled and explaining on press.
- Icon-only buttons are square, have an accessible name and a tooltip.

### 11.2 Fields

- Label above the field in `caption`, `text-secondary`. Never a floating label, never a placeholder as a label.
- Field height `--pc-control-md`, padding `--pc-cell-x`, radius `md`, 1 px `border-strong` on `bg-canvas`.
- On a coarse pointer a text input is never set smaller than 16 px, so a phone does not zoom the page on focus.
- Help text below in `caption`, `text-secondary`. An error replaces it: `danger` icon, `danger-text`, the cause and the fix.
- Invalid fields take `danger-border`. Validation runs on blur and on submit, never on each keystroke.
- Fields for keys, paths, hostnames, patterns and tokens use `code`.
- A value Parcel generated (endpoint, digest, command) is a read-only field on `bg-sunken` with a copy button. Copy shows `copy-success` for 1.5 s and announces "Copied".
- Select and combo box: type to filter. Use a combo box when there are more than eight options or the options load from the server.
- Checkbox 16 px, radius `sm`. Switch 32 × 20 px, for settings that apply at once. Radio for one of up to five; a select beyond that. A checked box and a switch that is on are `accent-solid` with an `accent-on-solid` tick or thumb.
- A segmented control (list or grid, time range) is a radio group styled as joined buttons.

### 11.3 Menus and popovers

- Ground `bg-raised`, 1 px `border-default`, radius `lg`, `--pc-shadow-1`, 4 px padding.
- Items: height `--pc-control-md`, radius `md`, 8 px padding, icon `sm`, label `small`, shortcut in `micro` at the right in `text-tertiary`.
- Focused or hovered item `bg-hover`. The chosen item shows the `tick` glyph at the right.
- Destructive items come last, after a separator, in `danger-text` with their icon.
- Width 180 to 320 px. Height at most 320 px, then scroll.
- A row's context menu is the same menu as its `3-dots-more` button, opened at the pointer or with `Shift F10`. Every item is also reachable without a context menu.

### 11.4 Dialog and sheet

- Ground `bg-raised`, radius `xl`, `--pc-shadow-2`, 24 px padding, over `--pc-scrim`.
- Widths `--pc-layout-dialog-sm` (400), `-md` (560), `-lg` (800).
- Title in `title-2`. Actions right aligned at the bottom, main action last. `Esc` and the scrim close it unless work would be lost.
- On a phone a dialog is a sheet from the bottom edge, full width, with its actions pinned above the safe area.
- A dialog is for one decision or one short form. Anything with more than six fields or more than one step is a page.

**Destructive confirmation**

```text
Delete bucket "release-artifacts"?

The bucket is empty. Deleting it cannot be undone.
2 CDN zones and 1 release read from this bucket and will stop serving.

                            Cancel   [ Delete bucket ]
```

- The title names the action, the kind of thing and its name in quotes: `Delete bucket "release-artifacts"?`, `Revoke API key "Media exporter"?`. The body gives counts, sizes and what else breaks.
- A bucket, project or organization that still holds something cannot be deleted; the server refuses. The dialog then says what is still inside, links to it and has no destructive button: `Bucket "artwork" is not empty`.
- Typing the name is required only when one confirmation removes a container and everything in it and cannot be undone: a repository, or every credential at once. It is never asked for deleting selected objects; that dialog states the count and total size, and its button repeats them: "Delete 2 objects".
- Typing is also required for a moderation decision that cannot be taken back from the interface, that closes a whole organization, or that lets kept evidence be deleted: removing an object, suspending an organization, releasing a legal hold, and dismissing a case whose object Parcel holds only as a kept copy ([section 15.19](#1519-moderation)). The person types the organization's slug or the short reference of the case. Nobody is asked to type an object's key: a reported key can be long, and it can be something no one should have to type.
- Once the action has run, a result replaces the question: the title says what happened ("Deleted 2 objects"), each row carries its status icon and word, and the warning is gone.
- The confirming button repeats the verb and noun. It is the only place `danger-solid` appears.
- Where undo is possible (revoking one's own share link, deleting one object in a versioned bucket, removing a member from a team), act at once and offer Undo in a toast instead of asking. A revoked share link can be restored for ten minutes ([section 15.25](#1525-sharing)). Revoking someone else's share link asks first, although it can be undone: the question is where the person reads whose link it is and that the audit log records the act.

### 11.5 Inspector

- Docked at `lg` and wider; a sheet from the right over a scrim at `md`; its own full-width route below that.
- Header `--pc-toolbar` high: tile, name in `title-3`, close button. Tabs below when needed.
- The divider is a keyboard-operable separator: arrow keys resize in 16 px steps, `Home` and `End` jump to the limits.
- Selecting another row swaps the content with a cross-fade. The inspector never steals focus from the list.

### 11.6 Tabs

- Height `--pc-control-md`, label `small` at 500, `text-secondary`; the current tab is `text-primary` with a 2 px `accent-border` line that slides between tabs.
- A count beside a label is `caption`, `text-tertiary`, no badge.
- More tabs than fit scroll horizontally with a fade at the edge; they do not wrap.

### 11.7 Status, badge and tag

| Component | Form | Use |
| --- | --- | --- |
| Status label | 8 px dot or 16 px bold icon, then the word in `small` 500, tone `text` | In tables. No container |
| Status badge | 20 px high, radius `sm`, tone `subtle` ground, tone `border`, icon and word in `caption` | In title blocks and detail headers |
| Tag | 20 px high, radius `sm`, 1 px `border-default`, `caption`, optional mono | Versions, labels, content types, regions |
| Count | `caption` in `text-tertiary` after its label | Tab counts, section counts |

Not every value is a tag. Plain text is the default; a tag is for a value people filter by.

### 11.8 Tile and avatar

- Tile sizes 20, 24, 32, 40 and 56 px (`--pc-tile-size-*`), radius per [section 8.1](#81-radius), bulk icon per [section 9.3](#93-sizes-and-stroke).
- An organization or project without an image is a neutral or assigned-colour tile with one or two initials in `caption` 600.
- A thumbnail of an image object replaces its tile at the same size and radius, with a 1 px `border-subtle` so light images keep their edge.
- People are round avatars of 20, 24 or 32 px. Initials on `bg-active` when there is no picture. No random gradient.

### 11.9 Callout

- A full-width strip in a tone: `subtle` ground, 1 px tone `border`, radius `md`, 12 px padding, 16 px bold status icon, text in `text-primary`, at most one action at the right.
- Page-level callouts sit under the page header. Section-level callouts sit above the content they describe.
- No coloured side stripe.

### 11.10 Toast

- **0.22.** Bottom centre at every width. Width `--pc-layout-toast` (360 px), or the window less its margins where that is narrower. `bg-raised`, 1 px `border-default`, `text-primary` in `small`, radius `md`, `--pc-shadow-2`. On a phone it moves to the top edge while a sheet is open, so that it never covers the buttons of the sheet. Versions before asked for the bottom right on `bg-inverse`. Every toast is built as written here, as the [second visual review of two-step sign-in](reviews/fable-two-step-visual-review-2.md) recorded (N29), and the page now follows the build.
- Confirms a finished action or offers Undo. Closes after 5 s; stays while hovered or focused.
- At most three stacked; older ones collapse.
- A failure is never reported only by a toast. The failed thing shows its own error in place.

### 11.11 Tooltip

- `bg-inverse`, `text-inverse`, `caption`, radius `sm`, padding 4 by 8 px. Opens after 600 ms of hover or at once on keyboard focus.
- Holds a name, a shortcut or a full value. Never the only place a fact appears, never interactive.
- Stays open while the pointer is over it and closes on `Esc`.

### 11.12 Progress, skeleton, spinner

- Progress bar: 4 px high, radius `full`, `accent-border` on `bg-active`. Determinate whenever the total is known. A label gives the figures: "412 of 1,284 MiB · 6.1 MiB/s · 2 min left".
- Skeleton: `bg-hover` blocks at the size and position of the content, radius `sm`, with a slow opacity pulse that stops in reduced motion. Shown only if loading passes 400 ms.
- Spinner: 16 px, inside buttons and beside inline work. Never centred alone on a page.

### 11.13 Code and commands

- Blocks on `bg-sunken`, radius `md`, 12 px padding, `code`, with a copy button at the top right and a tab row when there are variants (CLI, cURL, a package manager).
- Commands are complete and correct for the object on screen, with the real host, bucket and key filled in. Secrets are shown as a named placeholder, never a real value.
- Key hints: 20 px high, radius `sm`, 1 px `border-default` on `bg-sunken`, `micro`.

### 11.14 Empty state

- Left aligned at the top of the work area on list pages; centred only on stage pages.
- A 56 px tile in the area's colour, a `title-3` line naming what is missing, one sentence saying what it is for, one primary button, and the equivalent command where one exists.
- No illustration, no secondary marketing copy.

### 11.15 Route line

The identity pattern for how a stored thing is delivered. It appears on object details, zone pages and release pages.

```text
▣ release-artifacts   →   ◎ cdn.acme.dev   →   ⌖ 6 regions   →   public
  bucket · private          zone · Active        5 healthy          cached 1 day
```

- Steps left to right, each a 24 px tile, a name in `small` 600 and one line of state in `caption`.
- Connected by `arrow-right3` in `text-tertiary`.
- Each step is a link to its page. A failing step shows its status label.
- On a phone the line stacks top to bottom.
- **0.13.** A line that does not fit never scrolls sideways. The names of the earlier steps end in an ellipsis, and the last step stays whole. Stacked, no step is wider than the line.
- It is a list for assistive technology: an ordered list of links.

---

## 12. Tables and lists

Tables are the main surface of the product.

### 12.1 Anatomy

```text
[ Filter…          ] [Type ▾] [Modified ▾]             [List|Grid] [Columns] [Upload]
────────────────────────────────────────────────────────────────────────────────────
☐  Name                                   Size      Type            Modified      ⋯
☐  ▣ builds/                                 —      —               —
☑  ▣ parcel-1.4.2-linux-amd64.tar.gz   48.1 MiB     gzip archive    2 min ago     ⋯
☐  ▣ parcel-1.4.2-darwin-arm64.zip     46.7 MiB     zip archive     2 min ago     ⋯
────────────────────────────────────────────────────────────────────────────────────
1 selected · 48.1 MiB                                          200 loaded · more available
```

| Part | Spec |
| --- | --- |
| Header row | `--pc-row-header` high, `bg-sunken`, labels in `caption` `text-secondary`, sticky |
| Row | `--pc-row` high, `--pc-cell-x` padding, 1 px `border-subtle` below, text `small` |
| Name column | First after the checkbox. Tile or thumbnail, then the name at 600. Sticky when the table scrolls sideways |
| Numbers | Right aligned, tabular figures, units in the cell |
| Hover | `bg-hover`. Row actions appear on hover and are always present for keyboard and touch |
| Selected | `accent-subtle` ground and a checked box |
| Focused row | Focus ring inside the row edge |
| Row actions | A `3-dots-more` button at the right end, plus at most two quiet icon buttons on hover |

### 12.2 Behaviour

- **Semantic table or grid.** Real column headers, row headers on the name cell, a caption for assistive technology.
- **Sort** by pressing a header. The sorted column shows its direction; sorting is announced. Only a fully loaded list can be sorted. A paged list keeps the server's order, and its headers are not sort controls.
- **Filters** are visible above the table as fields and menus, never hidden behind one icon. Active filters show as removable tags with a "Clear" control. Below `md` the fields collapse into one labelled "Filters" button that carries the count of active filters and opens them in a sheet; the tags stay on the page.
- **Columns** can be shown, hidden and reordered from the Columns menu, and resized by dragging or from that menu. The choice is kept per table per person.
- **Selection** exists only where a bulk action exists. Click selects one, `Ctrl` or `⌘` click toggles, `Shift` click selects a range, and the header box selects all loaded rows. The status line says how many are loaded, so that is never mistaken for everything.
- **Bulk bar.** With a selection, the toolbar is replaced by the bulk actions and the count. `Esc` clears the selection.
- **Paging** is by cursor. Rows load as the list scrolls and the status line says how many are loaded and whether more exist. Where a total is known it is shown.
- **Virtualised** above 200 rows, with the keyboard, selection and screen reader behaviour unchanged.
- **Opening.** `Enter` or a double click opens the row: its page where it has one, otherwise its details in the inspector. A single click focuses the row and fills the inspector where the template has one.
- **Live data.** New rows do not push the list while someone is reading. A "3 new" control at the top inserts them.
- **Long values** truncate in the middle for keys and digests and at the end for prose, with the full value in a tooltip.
- **0.22. A row's reason.** A sentence that belongs to one row, such as why one of its controls is disabled or why the server refused a change to it, runs under the whole row at the full width of the table, in `caption`, and is tied to the control for assistive technology. It never stands inside a column. Version 0.20 said this for the table of passkeys, and it holds for every table.

### 12.3 Keyboard

| Key | Action |
| --- | --- |
| `↑` `↓` | Move focus between rows |
| `Shift ↑` `Shift ↓` | Extend the selection |
| `Space` | Select the focused row |
| `Ctrl Space` | Add the focused row to the selection, or remove it |
| `Ctrl A` / `⌘ A` | Select all loaded rows |
| `Enter` | Open the row's page, or its details in the inspector |
| `→` `←` | In a folder tree, expand and collapse. In a grid, move between cells |
| `Delete` / `⌘ ⌫` | Start the delete flow |
| `Shift F10` | Row menu |
| `/` | Focus the filter field |
| `Esc` | Clear selection, then close the inspector |

Letters typed in a table search its rows, so the single-key shortcuts in [section 14.4](#144-global-shortcuts) do nothing while focus is inside one. There is no quick look; the inspector holds the preview. There is no rename key, because the API cannot rename an object.

### 12.4 Small screens

In order: keep the name and the status; keep one measure; move the rest into a row expansion; offer the Columns menu to people who want something else; scroll sideways only where comparing across columns is the task. Never turn each row into a tall card.

### 12.5 When not to use a table

- Pictures: the grid view of assets and of image-heavy buckets.
- A sequence in time: the activity feed and release history use a dated list.
- Fewer than three properties per item: a simple list.

---

## 13. States

No feature is complete until each of these exists and has been captured in a screenshot.

| State | When | Design |
| --- | --- | --- |
| **Loading** | First fetch slower than 400 ms | Skeleton in the final layout: header, toolbar and eight rows. The shell and breadcrumb are already real |
| **Refreshing** | Data is on screen and a newer copy is loading | Content stays. One 2 px indeterminate bar under the page header, never a second one under the toolbar |
| **Empty, first use** | The collection has never had anything | Empty state per [section 11.14](#1114-empty-state) with the create action and its command |
| **Empty, no results** | Filters exclude everything | One line: "No objects match these filters." and a "Clear filters" control. The toolbar stays |
| **Error** | The request failed | In place of the content: what failed in plain words, the request id in mono with a copy button, and "Try again". The rest of the page stays usable |
| **Partial** | Some of the page loaded | Loaded parts render. The failed part shows its own compact error with "Try again" |
| **Permission denied** | The person may not see or do this | On `403`: says which permission is missing and who can grant it (the organization's owners, by name), and offers a way back. On `404` the server does not say whether the thing exists, so the page uses the neutral not-found text of the [feasibility review, section 3.6](reviews/opus-feasibility.md#36-errors) and names no permission. Both are neutral states in the page's own layout with a status icon and word, never a danger callout on a blank page |
| **Not configured** | The feature needs setup that has not been done | Says what is missing and links to where it is set: "No edge nodes are connected. Add one in Instance, Edge." Never sample data |
| **Offline** | The browser is offline or the API cannot be reached | A caution callout under the page header: "Connection lost. Showing data from 14:02. Reconnecting…" Loaded data stays readable and is marked as stale. Controls that write are disabled with that reason. Transfers pause and resume on their own |
| **Session expired** | The session ended | A dialog over the current page asks to sign in again and then returns to the same place with unsent form input kept. The page underneath keeps what it showed and adds no error of its own; the dialog is the only message, with the email address filled in. **0.20.** Its title is "Sign in again" and its sentence is "Your session ended. Sign in to continue." That is true of a session that ran out and of one that was ended from another place, where "expired" was true of the first alone. The dialog follows [section 15.23](#1523-sign-in-again-for-instance-administration) in its order, its second step and its passkey link, and it never opens another page. **0.35.** Under its field the dialog has the box "Sign out all other sessions" of [section 15.40](#1540-ending-sessions): a person whose session keeps ending reads this dialog and no other page |
| **Sign-in too old** | A page of the instance scope answers `403` `recent_sign_in_required`, because the sign-in is older than one hour | A dialog over the page asks for the password again and then continues in the same place, with typed input kept. See [section 15.23](#1523-sign-in-again-for-instance-administration) |
| **Read only** | The instance or bucket is in read-only mode, or the quota is exhausted | A callout states it. Write actions are disabled with the reason |
| **Pending** | A change was sent and is not yet confirmed | The row shows the new value with a spinner. On failure it reverts and shows the error on the row |
| **Suspended** | The operator of the instance has suspended the organization, and the API answers `403` `organization_suspended` | One state fills the work area of every page of that organization, with the operator's message. See [section 15.21](#1521-moderation-states-in-the-workspace) |
| **Set-up needed** | The organization requires two-step sign-in and the person has none | One state fills the work area of every page of that organization, with the way to set it up. The person's other organizations work. See [section 15.32](#1532-requiring-two-step-sign-in) |

Rules:

- An error names the thing and the cause when Parcel knows it. "Something went wrong" is not an error message.
- A quota, a limit or a policy that blocks an action is explained beside the action before the person tries it.
- Counts and measurements that are unknown show an en dash, not zero.
- Charts with no data say "No requests in this period". They never draw a flat line as if it were data.

---

## 14. Accessibility

Target: **WCAG 2.2 level AA** for every theme, and level AAA contrast for the two high contrast themes.

### 14.1 Criteria and how Parcel meets them

| Criterion | Rule in Parcel |
| --- | --- |
| 1.3.1 Info and relationships | Real headings in order, one `h1` per page. Landmarks: navigation, main, complementary for the inspector. Tables have headers and captions |
| 1.4.1 Use of colour | Status has an icon and a word. Links in text are underlined. Selection has a checked box. Chart series have labels and marker shapes |
| 1.4.3 Contrast | Text at least 4.5:1 on every ground it can sit on, proved by the token build |
| 1.4.4 Resize text | Every layout holds at 200% browser zoom with no loss of content or function. Type, line heights, control heights, icons and layout widths are in `rem`, so text also follows the font size set in the browser |
| 1.4.10 Reflow | No sideways scrolling of the page at 320 CSS px wide. Data tables may scroll inside their own region |
| 1.4.11 Non-text contrast | Control edges, focus rings, checked states and chart series at least 3:1 |
| 1.4.12 Text spacing | Nothing clips when line height, paragraph, letter and word spacing are raised to the criterion's values. No fixed heights on text containers |
| 1.4.13 Content on hover or focus | Tooltips can be hovered, dismissed with `Esc` and stay until dismissed |
| 2.1.1, 2.1.2 Keyboard | Everything works from the keyboard. Focus is never trapped except inside an open dialog, which `Esc` closes |
| 2.1.4 Character key shortcuts | Single-key shortcuts are off while typing and can be turned off in Account, Accessibility |
| 2.4.1 Bypass blocks | "Skip to content" is the first focusable element |
| 2.4.3 Focus order | Sidebar, page header, toolbar, content, inspector. Closing a layer returns focus to what opened it |
| 2.4.7 Focus visible | A 2 px `--pc-focus` outline, 2 px away from the element, on keyboard focus |
| 2.4.11 Focus not obscured | Sticky headers, the status line and the transfers dock never cover the focused element. Scroll padding matches their heights |
| 2.5.7 Dragging movements | Every drag has a button or menu path. See 14.3 |
| 2.5.8 Target size | Every target is at least 24 by 24 CSS px, and 44 px on a coarse pointer |
| 3.2.6 Consistent help | Help and documentation links sit in the account menu on every page |
| 3.3.1, 3.3.3 Errors | Errors are text beside the field, linked to it, and say how to fix the value |
| 3.3.7 Redundant entry | Create flows never ask twice for something already entered |
| 3.3.8 Accessible authentication | Paste and password managers work in every field. Passkeys are offered. No puzzle or memory test |
| 4.1.2 Name, role, value | From React Aria Components. Icon-only buttons have names |
| 4.1.3 Status messages | Copy, save, upload progress and results are announced through polite status regions. Failures that need action are alerts |

### 14.2 Focus

```css
:where([data-focus-visible]) {
  outline: var(--pc-border-focus) solid var(--pc-focus);
  outline-offset: var(--pc-border-focus-offset);
}
```

The ring is an outline, not a shadow, so it survives forced-colours mode. Rows and menu items draw it inside their edge with a negative offset. The ring is never removed.

### 14.3 Pointer and drag

| Drag | Other path |
| --- | --- |
| Drop files from the desktop to upload | "Upload" button and the file picker; paste from the clipboard |
| Drag to reorder cache rules | "Move up" and "Move down" in the rule's menu; `Alt ↑` and `Alt ↓` |
| Drag the inspector edge or a column edge | Arrow keys on the separator; a width field in the Columns menu |

Rows are not dragged into folders and there is no rectangle selection: the API cannot move an object, and `Shift` with a click or the arrows covers a range.

### 14.4 Global shortcuts

| Keys | Action |
| --- | --- |
| `Ctrl K` / `⌘ K` | Command palette |
| `?` | List of shortcuts |
| `[` | Collapse or expand the sidebar |
| `]` | Open or close the inspector |
| `g` then `o` `s` `a` `c` `r` `l` `h` | Go to Overview, Object storage, Assets, CDN, Registries, Releases, Sharing |
| `u` | Upload, where the page accepts files |
| `c` | Create, on list pages |
| `j` `k` | Next and previous case, on a moderation case page |

Every shortcut appears in its control's tooltip and in the command palette. Single-key shortcuts do nothing while focus is in a text field or inside a table or grid; `Ctrl K` works everywhere. A key hint shows the modifier of the person's own platform, never both.

### 14.5 More than the minimum

- Forced-colours mode is supported: borders and outlines carry structure, icons use `currentColor`, tiles keep a border.
- Text can be selected everywhere except table rows, where the row menu and the inspector offer Copy for each value.
- Nothing flashes.
- Language and direction are set on the root. Layout uses logical properties (`inline`, `block`) so a right-to-left language needs no second stylesheet.
- Automated checks are the floor. Each screen is also walked with the keyboard alone and with a screen reader before approval.

---

## 15. Screen briefs

Each brief gives the question the screen answers, its template, its content, its actions and anything specific about its states. Section 13 applies to all of them.

Mock-ups show layout and tone. The names, hosts, figures and commands in them are examples. A running screen shows only real values.

The briefs describe the whole product. `packages/contracts/openapi.yaml` decides what exists today, and `docs/readiness.md` records how far each feature has come. An element of a brief with no API behind it is left out of the interface. It is not shown disabled and it is not filled with sample data.

| In the contract on 2026-12-27 | Not in the contract yet |
| --- | --- |
| Email and password sign-in; registration that is open, by invitation only, or first-run setup with a setup token; invitations; sessions | Passkeys, a second factor, account recovery. The list of single sign-on providers exists and is empty |
| Organizations, personal and team; members; built-in roles; API keys with rotation; the audit log | Custom roles, organization quotas, project-level membership |
| Projects; buckets with visibility and quota; objects with metadata, checksums and cache control; signed URLs; multipart uploads | Object versions |
| Moderation: cases with findings, reports and history, and with a severity and a reach from the server; the six decisions; legal hold; policy; scanner status; suspensions. A queue that puts the most severe cases first, with filters for several categories, legal hold and a reference. Abuse reports without an account, as an API and as the server's page at `/report`. The moderation state and the operator's notice on objects and organizations. A list of a project's flagged and quarantined objects. A sign-in from the last hour before the instance scope. `account_disabled` with the operator's notice at sign-in. Notices for closed links on the content address. Public sharing: the policy's `public_exposure`, its limit from the configuration, the state the server reports in `exposure`, the attestation and whether one is permitted, the number of public buckets, a dry run of a change to the policy, the refusal `403` `public_exposure_blocked`, and `public_sharing` in `GET /auth/config`. Changes that name the version they were made on: `expected_updated_at` on a decision, on a change of the policy and on its dry run, `expected_created_at` on lifting a suspension, the refusals `409` `case_changed`, `policy_changed` and `suspension_changed` with the current state, and an `Idempotency-Key` on all three | Reading a reported object as an administrator, an appeal form, email to reporters and owners, a contact address of the operator |
| Sharing: share links with expiry, password, download limit, sender and link preview; revoking, and restoring for ten minutes; one request that uploads a file or text and returns a link; a ShareX configuration with its key; API keys limited to one bucket; the eight `shares.*` permissions, with a person's own links apart from everyone's; `owner`, `revoked_by` and `reach` on a link; a search and filters for the list; sharing settings of the organization and the project with `effective` and `sources`; the lifetime of a key's links; the refusal `422` `share_policy_violation`; the pages of a link on the content address | An address of the owner's choice, a filter for the owner of a link, a setting that deletes an object when its link expires, a link's history for a person without `audit:read` |
| | Assets, CDN, registries, releases, analytics, and the rest of instance administration |

Public sharing is briefed since version 0.5: the Policy page of [section 15.19](#1519-moderation) holds the setting, and [section 15.21](#1521-moderation-states-in-the-workspace) holds what an owner reads when the instance refuses to share. Since version 0.6 no part of it waits for the server: the review reads a dry run, "Give attestation" follows `attestation_permitted`, and the workspace reads `public_sharing` before anyone tries. Since version 0.7 a decision, a save of the policy and the lifting of a suspension are refused when they were made on an outdated page, and each can be sent again without being applied twice.

**Phase 2 is briefed since version 0.8, ahead of its API.** Sharing, quick shares, upload tools, the public pages of a share link, S3 access, attached buckets, single sign-on, two-step sign-in and passkeys, custom roles, teams, service accounts and organization quotas are in [sections 15.25](#1525-sharing) to [15.36](#1536-usage-and-quotas) and in the phase 2 parts of sections 15.1, 15.10 and 15.11. Sharing reached the contract while this version was written: share links, the request that uploads and returns a link, the ShareX configuration, and a key limited to one bucket. Sections 15.11 and 15.25 to 15.27 follow that contract, field for field. Nothing else of phase 2 is in it, and the rule holds: an element with no API behind it is left out. In sections 15.30 to 15.36 the names of fields, codes and permissions are what the design needs, not what the server has. Each is a question in [section 16.4](#164-questions-for-the-feasibility-review), numbers 19 to 38, and the server's answer wins.

**Version 0.9 follows three decisions of the owner** from 2026-12-27: sharing settings for the organization and the project, a lifetime for every link with 30 days as the start, and permissions that tell a person's own links from everyone's. The server built them the same day, and [section 15.37](#1537-sharing-policy-and-settings) and the changes to sections 15.13, 15.16, 15.25 to 15.27 and 15.33 follow its contract. In sections 15.25 to 15.27 every changed line begins with **0.9**, and a table at the head of section 15.25 lists the changes. What the contract does not answer is in questions 39 to 46.

**Version 0.10 follows the server's answers to questions 31 and 32.** S3 access and attached buckets are built on the branch `feat/s3-endpoint-attached-buckets`, and [sections 15.28](#1528-s3-access) and [15.29](#1529-attached-buckets) follow its contract, field for field. Both sections are rewritten, and each begins with a table of what changed. The branch is not merged: the table above lists what `packages/contracts/openapi.yaml` holds today, and it gains S3 access keys and attached buckets when the branch arrives. That branch has no share links, so what a share link does with an attached object is question 47.

### 15.1 Authentication

**Question:** How do I get in? **Template:** Stage.

Covers sign in, create account, accept an invitation, recover access, sign-in providers, the second step and passkeys. The server's authentication settings decide what appears: registration is open, by invitation only, or in first-run setup. A method the server does not offer is absent, not disabled.

```text
┌─────────────────────────────────────────────────────────────┐
│ ◤ folds                                                     │
│                                                             │
│                         [ Folio 48 ]                        │
│                      Sign in to Parcel                      │
│                      storage.acme.dev                       │
│                                                             │
│                 Email                                       │
│                 [                            ]              │
│                 Password                  Forgot?           │
│                 [                      Show  ]              │
│                 [ Sign in                │ → ]              │
│                 ─────────── or ───────────                  │
│                 [ Continue with <provider>   ]              │
│                                                             │
│                                                     folds ◢ │
└─────────────────────────────────────────────────────────────┘
```

- One column of 360 px. Fields and buttons share one width, a 40 px height and the `md` radius.
- Ground is `bg-canvas`. Two groups of four flat planes in `--pc-brand-fold-1` to `-4`, which are steps of the Berry palette, sit at opposite corners. Each plane is a large shape with one clean curve. Together they cover at most a fifth of the viewport on a screen with fields and up to a quarter on the welcome step, which has none. They never pass behind the column. On a phone only the upper group is drawn.
- **Stage button.** The main button on stage screens is drawn in two pieces, separated by a 2 px gap that follows the curve of Folio's seam. The larger piece holds the label and the smaller holds `arrow-right3`. It is one button with one focus ring and one hit area. It appears on stage screens only; the workspace uses the standard primary button.
- The instance host name is shown under the heading, so a person always knows which Parcel they are signing in to. It is the address in the browser, port included, and as a machine value it is set in `code` and `text-secondary`. Approval captures are taken on a named host, not on a development address.
- Focus starts in the first empty field. `Enter` submits. Paste works in every field. Passwords have show and hide and a Caps Lock notice, and the stated minimum length comes from the server.
- Errors appear beside the field and say the fix. Nothing shakes and nothing is cleared. A wrong sign-in never says which of the two values was wrong.
- The second step of a two-step sign-in is the next step on the same stage: the heading changes and the mark stays where it is. See "Second step" below.
- **0.22. "Signing in".** After the last step of a sign-in the stage stays while the session and the list of projects are read. The heading reads "Signing in", the address stays under it and the mark does not move. It takes the place of the loading state of [section 13](#13-states) on the way into the workspace, so nothing else is drawn between the stage and the workspace. It never stands between the password and the second step: there the stage button is pending and the heading stays until the next step is ready to show.
- **0.22. A change of window size.** The place of the mark follows the window as it is. After the window changed size, a later step takes the place that belongs to the new size and keeps no distance from the old one.
- **Invitation.** The page reads the token from the URL fragment and then clears the fragment. It shows the organization, the role and the invited email address before asking for anything. If an account with that address exists it offers sign-in; otherwise it offers to create the account.
- **First run.** On an instance with no account yet, registration asks for the setup token together with the first account's details, and links to the self-hosting guide for where the operator finds it.
- States: instance unreachable ("Cannot reach storage.acme.dev"), registration by invitation only (says so and offers sign-in), invitation expired or already used, too many attempts (says when to try again).
- **0.33. Recover access.** "Forgot?" beside the password field is a link to `/recover`. Parcel sends no email, so that page asks for no address: it says that the operator can give a recovery link. A person who has such a link sets a new password on the same page and then signs in here. Both are in [section 15.39](#1539-recovery-link).
- **0.35. Sign out all other sessions.** One checkbox stands under the password field and before every button of the form. A sign-in with it ends every other session of the account in the moment it opens its own, whether it finishes with the password, a passkey or a provider. It is unticked on every load. The box, the sentence at the second step, the result and the callout of a stopped sign-in are in [section 15.40](#1540-ending-sessions).
- One quiet link, "Report a file", sits at the foot of the column on the sign-in screen and leads to the report page ([section 15.20](#1520-report-a-file)). It is the way to the operator for someone who has only the instance's address.

**Single sign-on.** Phase 2. The settings are in [section 15.30](#1530-single-sign-on).

- Providers come from `oidc_providers` in `GET /auth/config`, in the server's order. Under the divider "or", each is one secondary button of the column's width: "Continue with Keycloak", with the name as the server gives it. **0.15.** A long name wraps inside its button and is never cut. The same buttons stand under the form of "Create your account" where registration is open, because the connect step offers the new account. **0.16.** A provider button keeps `space-2` above and below its text, so a second line adds its own height and the text never stands against the border.
- A provider button carries no mark and no icon. Provider marks are trademarks ([section 9.6](#96-ecosystem-marks)) and none is committed (open decision 3), and no icon stands in for one.
- With no provider the divider and the buttons are absent. Where the server says that passwords are off, the fields, "Forgot?" and the stage button are absent and the provider buttons are the form. With exactly one provider and no passwords, its button is the stage button. **0.15.** The contract has no value that turns passwords off (question 33), so they are always offered and this case is not built.
- Pressing a button leaves for the provider with a full page load. The button is pending until the page unloads. Parcel never shows the provider's page inside its own.
- The provider sends the browser back to the server, and the server to `/login/continue`. That is the same stage with the mark where it was, at the step the server names: signed in, the second step, the connect step, or the sign-in form with one of the lines below as an `info` callout above the fields.

| Came back because | Line |
| --- | --- |
| The person cancelled at the provider | Sign-in with Keycloak was cancelled. |
| The provider did not answer, or answered with an error | Keycloak did not answer. Try again, or sign in another way. |
| The attempt is older than the server allows, or is not the one this browser started | This sign-in took too long and was stopped. Start again. **0.35.** The callout of [section 15.40](#1540-ending-sessions) takes its place, and names both causes of a stopped sign-in |
| The account is disabled | The disabled state below, as after a password |
| The provider reported no verified email address | **0.15.** Verify your email address at Keycloak and try again. |
| The account is connected to another sign-in at that provider already | **0.15.** This account is already connected to another sign-in at Keycloak. |
| The session ended while the person was at the provider to connect it | **0.15.** Your session ended. Sign in and try again. |
| The invitation the sign-in began with expired or was used | **0.15.** This invitation expired or was already used. Ask the owner for a new link. |
| That invitation was sent to another address than the one that signed in | **0.15.** Open your invitation again and sign in with the invited email address. |
| The person signed in again for a change in the account, and the provider let them through without asking who they are | **0.16.** The page "Sign in again", below |

**0.15.** Every line names the provider as the server gives it, and says "the provider" where the server names none. A signed-in person who connects a provider from the account gets the same answers on the account's page, in the words of [section 15.30](#1530-single-sign-on).

**0.16. Sign in again.** A change in the account can need a recent sign-in ([section 15.31](#1531-sign-in-and-security)), and a person can sign in again through a connected provider. A provider that still holds its own session sends the person back without asking who they are. The server then answers `sign_in_not_recent`, and nothing has changed. The person is still signed in, so the sign-in form would be wrong. They get the stage with the heading "Sign in again", the instance's address in `code` under it, and an `info` callout: "Keycloak did not ask you to sign in again. Sign out of Keycloak, then try again." On an account with a password the callout ends "Or enter your Parcel password." Under it stand the password field and the stage button "Sign in" at the full width of the column, then "or" and one button for each connected provider that is on. An account without a password has those buttons alone. "Cancel" is a link at the foot of the column. It goes to "Sign-in and security", and the change is not made. A pair of small buttons belongs to a dialog and never stands on the stage. After the sign-in the person is back on the page they came from and repeats the change. A person whose session ended in the meantime gets the sign-in form, with the two sentences as the callout above the fields.

**Connect step.** Parcel never joins accounts by email address. A sign-in at a provider that is connected to no account gets this step, whether or not an account with that address exists. The page does not say which.

```text
                     [ Folio 48 ]
              Connect Keycloak to Parcel
                   storage.acme.dev

      Keycloak signed you in as Mira Okafor
      mira@acme.dev

      This sign-in is not connected to a Parcel account.
      Parcel never connects accounts by email address.

      [ Sign in to my Parcel account     │ → ]
      [ Create a new account               ]

      Sign in another way
```

- The name and the address are what the provider reported. Nothing here says that Parcel knows the address. **0.15.** The name follows "signed you in as" and is left out when the provider reports none. The address stands on its own line in semibold, where 0.8 said plain text on one line with the name. It is what the person must check: whoever signs in at the provider with that address will open the account. The two lines stay on both steps that follow, without the name.
- **"Sign in to my Parcel account"** is the stage button. The next step asks for the email address and password of the Parcel account, empty, and then for the second step if that account has one. The address may differ from the provider's. After it the provider is connected, the person is in the workspace, and a toast says "Connected Keycloak to your account". **0.15.** That step has the heading "Sign in to your Parcel account". Under the address it adds one line: "After you sign in, this Keycloak sign-in opens your Parcel account." Its stage button reads "Sign in and connect", as an invitation's reads "Sign in and join". This is the step where the person gives the provider's sign-in the way into the account, so the step says it.
- **"Create a new account"** is a secondary button. It is there when registration is open, or when the person came with an invitation. Its step asks for a name, filled in from the provider and editable, and for nothing else. Where the server refuses because the address already has an account, the line reads "An account with this address exists. Sign in to it to connect Keycloak.", which is what registration says today. **0.15.** The step has the heading "Create your account" and the stage button "Create account". Under the address one line says "Your new account gets this address." The account has no password until the person adds one ([section 15.31](#1531-sign-in-and-security)). In the refusal, "Sign in to it to connect Keycloak" is a link to the password step.
- Where registration is by invitation only and there is no invitation, the second button is absent and one line stands in its place: "New accounts need an invitation on this instance."
- "Sign in another way" is a link back to the empty form. The provider's sign-in is then dropped. **0.15.** The two later steps have two links at the foot of the column. "Back" returns to the choice and keeps the provider's sign-in. "Cancel" drops it. Dropping is a request to the server, and the link is pending while it runs. Signing out in the workspace drops a pending sign-in too.
- An invitation offers the provider buttons too. Its token never travels to the provider: the server keeps the pending invitation while the browser is away (question 33).
- A provider can also be connected from inside the account, which needs no connect step ([section 15.30](#1530-single-sign-on)).

**Second step.** Phase 2. An account with two-step sign-in gets this step after the right password. The settings are in [section 15.31](#1531-sign-in-and-security).

```text
                     [ Folio 48 ]
                   Enter your code
                   storage.acme.dev

      Code from your authenticator app
      [ 123 456                        ]
      [ Continue                 │ → ]

      Use a passkey
      Use a recovery code
      I cannot use any of these
```

- It is the next step on the same stage. The heading changes and the mark stays.
- One field in `code`, six digits, with the numeric keyboard on a phone. Paste works and spaces are ignored. `Enter` or the stage button sends it. The field never sends itself on the sixth digit: a change of step that nobody asked for breaks the predictability of [section 14](#14-accessibility), and a slip would use up an attempt.
- The links under the button are the other methods this account has, and only those. "Use a passkey" changes the step to "Use your passkey", whose stage button starts the browser's own prompt. The prompt never opens by itself. "Use a recovery code" changes the heading to "Enter a recovery code" and the field to one code, with the line "Each code works once."
- An account whose only second step is a passkey lands on "Use your passkey".
- "I cannot use any of these" opens one paragraph on the same stage: "Only the operator of storage.acme.dev can reset your sign-in. Write to them." It gives no address (open decision 11) and offers "Back". **0.20.** Its heading is "Ask the operator". "Enter your code" over a page without a field asks for what the person has just said they do not have. The same heading stands where the step shows this paragraph because no method of the account works here.
- The server checks the second step before it says that an account is disabled, as the threat model requires. The disabled state below therefore comes after this step.

| Answer | Design |
| --- | --- |
| Wrong code | "That code did not work. Codes change every 30 seconds. Enter the one your app shows now." beside the field, which keeps focus with its text selected |
| Wrong recovery code | "That recovery code did not work, or was used before." |
| The passkey prompt was closed or failed | "No passkey was used." The stage button stays |
| Too many attempts | "Too many attempts. Try again at 14:04.", the time from `Retry-After`. **0.19.** Only the codes of the authenticator app wait. "Use a passkey" and "Use a recovery code" stay and work meanwhile |
| The step took longer than the server allows | The sign-in form, with "This sign-in took too long and was stopped. Start again." **0.35.** `409` `sign_in_stopped` is also the answer when another session ended this sign-in. The callout of [section 15.40](#1540-ending-sessions) takes the place of the sentence, and names both causes |

- After a sign-in with a recovery code, Sign-in and security opens with a `caution` callout: "You signed in with a recovery code. 6 of 10 are left." **0.20.** This is the sign-in from the sign-in screen. A recovery code that is used inside a sign-in-again dialog gets a toast in its place ([section 15.23](#1523-sign-in-again-for-instance-administration)).
- **0.19.** Sign-in and security opens in the same way after the sign-in that follows two events the person may not know of: an administrator reset their two-step sign-in, or somebody entered wrong codes until the account had to wait. Both notices, and the rule for showing each one once, are in [section 15.31](#1531-sign-in-and-security). **0.20.** The server keeps that rule now: the page opens only while `notice_pending` is true, so a notice opens it once for the account and not once in each tab or browser.
- "Remember this device" is not offered.

**Passkey as the whole sign-in.** Where the server offers it, a secondary button "Sign in with a passkey", with `finger-scan`, is the first button under the divider. A passkey signs in without a password and without a second step: the device holds the key and checks the person. The button is absent in a browser that cannot use passkeys.

**An organization that requires two-step sign-in** does not change this screen. A member without it signs in as before and gets the set-up state when they open that organization ([section 15.32](#1532-requiring-two-step-sign-in)).

**Disabled account.** After the right password, the server answers `403` `account_disabled` for an account the operator disabled, and creates no session. A wrong password and an unknown address still get the same `401` `invalid_credentials`, so only someone who knows the password sees this state. It replaces the form on the same stage, and the mark stays where it is:

```text
                     [ Folio 48 ]
               This account is disabled
                   storage.acme.dev

      ⛔ Disabled
      The operator of storage.acme.dev has disabled
      mira@example.org. You cannot sign in.

      Message from the operator
      ┌──────────────────────────────────────────────┐
      │ Phishing pages were served from web-assets   │
      │ three times. Write to abuse@acme-host.example│
      └──────────────────────────────────────────────┘

      To contest this, write to the operator of
      storage.acme.dev.

      [ Use another account ]
```

- The heading reads "This account is disabled". Under the host: the status label "Disabled" (`danger` tone, `danger` icon), then one sentence in `body` that names the host and the address that was typed.
- The answer's `notice` follows as the message block of [section 15.21](#1521-moderation-states-in-the-workspace): the `caption` label "Message from the operator", plain text on `bg-sunken`, line breaks kept, never parsed, nothing in it a link. The server sends a notice only when a suspension disabled the account and its administrator wrote one. Without a notice the block is absent and no sentence stands in for it.
- The contest line is the one a suspended organization shows. It gives no address (open decision 11).
- "Use another account" is a secondary button and the only one. It returns to the empty form with focus in Email. The stage button is absent, because nothing continues from here. "Report a file" stays at the foot.
- The password is not kept and the state is not stored. Reloading shows the empty form.
- A long notice lets the column grow and the page scroll. The folds never pass behind it.
- Focus moves to the heading, and the heading and the sentence are announced.
- The same answer inside another sign-in (an invitation, the session-expired dialog of section 13, the dialog of [section 15.23](#1523-sign-in-again-for-instance-administration)) shows the same three parts in that place: the label, the sentence and the message.
- The per-account limit on attempts works as before. When a second factor exists, the server gives this answer only after every factor, and the state appears only then.

### 15.2 Onboarding

**Question:** What do I need before I can store something? **Template:** Stage.

Story: Folio's two pieces arrive and settle on the welcome screen, the mark shrinks to head each step, and at the end it travels into the sidebar header as the workspace opens.

Two entries, the same stage:

| Entry | Steps |
| --- | --- |
| First person on a new instance | Setup token and administrator account → a team organization, which can be skipped because the personal one already exists → first project |
| Person who registered or accepted an invitation | Choose where to work: the organization they were invited to, their personal one, or a new team organization → first project, if that organization has none |

Naming the instance and checking its storage join the first entry when instance administration exists.

Rules:

- One job per step: one heading, one sentence, one main button, one quiet way back, small progress dots.
- The stage never reloads and opens no dialog. A step change takes at most 480 ms; the opening plays once and takes at most 1.6 s.
- The mark never disappears or jumps between steps, and its seam stays open. Text of the old step is leaving or text of the new one is arriving in every frame.
- The folds draw back to the corners whenever there is something to type, and are gone behind anything to read, copy or keep.
- Closing part-way resumes at the same step. Nothing secret is stored to do that.
- The last step ends inside the product, in the new project's empty Object storage page, with "Create bucket" focused and the equivalent CLI command shown. There is no "You're all set" page.
- On a phone the main button sits at the bottom, above the safe area, on a step with nothing to type. On a step with fields it follows the last field, so the keyboard never covers it.
- Reduced motion: short cross-fades in the same order, and the mark changes size in place.
- States: slug already taken (suggests a free one), setup token rejected (says so and keeps the other fields), no permission to create a project (names the missing permission and who can grant it).

### 15.3 Organization chooser

**Question:** Which organization am I working in? **Template:** Stage, without folds.

- Shown after sign-in only when a person belongs to more than one organization and has no last-used one, and at `/orgs` on request. With only the personal organization it is skipped.
- A list, not a card grid: tile, organization name at 600, slug in mono, and the person's role or a "Personal" tag. 48 px rows in a 480 px column, the personal organization first.
- A filter field appears above seven organizations. Arrow keys and `Enter` work from load.
- Below the list: "Create organization" for a new team organization. **0.29.** For a person at their limit of organizations, the button is disabled with the reason, and a refusal in the form has the server's sentence ([section 15.36](#1536-usage-and-quotas)). **0.30.** The limit counts the organizations that the person created and that still exist, whoever owns them now.
- Invitations are accepted from their link, not from this screen.
- States: the list failed to load (error with "Try again"), the last-used organization is no longer available (says so and shows the list).

### 15.4 Project overview

**Question:** Is this project healthy, and what needs me? **Template:** Overview.

```text
web-assets
acme · created 12 Mar 2026

Storage 38.2 of 100 GiB ▇▇▇▁▁▁▁▁   Requests today 1.24 M   Cache hit ratio 94.1%   Egress today 212 GiB
─────────────────────────────────────────────────────────────────────────────────────────────────────
Needs attention                                                                          3
⚠ Certificate for cdn.acme.dev expires in 6 days            CDN · cdn.acme.dev          Renew
⚠ Bucket release-artifacts is at 92% of its quota           Object storage              Open
✕ Publish token "ci-npm" was rejected 14 times today        Registries · npm-internal   Open
─────────────────────────────────────────────────────────────────────────────────────────────────────
Recent activity                                   Recent releases
14:02  mira uploaded 12 objects to builds/        1.4.2   Published    2 h ago    4 files
13:40  ci-npm published @acme/ui 3.1.0            1.4.1   Published    6 d ago    4 files
…                                                 1.5.0   Draft        —          2 files
```

- The first line is inline figures, not cards: a label in `caption`, a value in `title-2` with tabular figures, and for quota a 4 px bar. Each figure links to its analytics view. At most four. A figure appears only when the API reports it: today that is storage used and objects, and requests, cache ratio, egress and project quota join with their APIs. A count that a section heading already states is not repeated here; the buckets section carries its own: "Object storage 4 · 1 public".
- "Needs attention" is the centre of the page: a table of real conditions, ordered by severity, each with its status icon, the affected thing, its area and one action. When nothing needs attention the section says "Nothing needs attention" in one line and takes no more space.
- Below, two lists side by side at `xl`, stacked below that: the last ten audit events and the last five releases. Each has a "View all" link.
- **0.28.** "Storage" and "Objects" are drawn against the project's quotas where it has them, and one line under the figures gives what the organization uses of its quotas, for a person who can open Usage and quotas. A row under "Needs attention" follows the state that the server gives a quota, and no longer a mark that the page holds ([section 15.36](#1536-usage-and-quotas)).
- No welcome message, no chart drawn to fill space. A small chart appears only beside a figure whose trend changes a decision (storage growth against quota).
- States: a new project shows its four areas as rows with what each is for and its create action, in place of the three sections. Figures the instance does not collect show "Not collected" with a link to the setting, never zero.

### 15.5 Bucket browser

**Question:** What is in this bucket, and how do I get things in and out? **Template:** List with inspector. This is the most used screen in the product.

```text
acme / web-assets / Object storage / release-artifacts ● Private / builds /          [Upload ▾]
[ Filter this folder…      ] [Type ▾] [Modified ▾]                 [List|Grid] [Columns]
─────────────────────────────────────────────────────────────────┬──────────────────────────────
☐  Name                               Size      Type   Modified  │ ▣ parcel-1.4.2-linux-amd64…
☐  ▣ nightly/                            —      —      —         │ Details   Access   Activity
☑  ▣ parcel-1.4.2-linux-amd64.tar.gz  48.1 MiB  gzip   2 min ago │
☐  ▣ parcel-1.4.2-darwin-arm64.zip    46.7 MiB  zip    2 min ago │ [ preview ]
☐  ▣ checksums.txt                     1.1 KiB  text   2 min ago │ Key      builds/parcel-1.4.2-…  ⧉
─────────────────────────────────────────────────────────────────│ Size     48.1 MiB
1 selected · 48.1 MiB                     200 loaded · more      │ SHA-256  9f2c…e41a              ⧉
                                                                 │ Modified 2 min ago
                         ┌─ Transfers ─────────── 2 of 5 ▾ ┐     │
                         │ hero@2x.avif  ▇▇▇▇▁ 71% 3 MiB/s │     │ [Download] [Signed URL] [⋯]
                         └─────────────────────────────────┘     │
```

**Bucket list** (the area's landing page). A table of buckets: name, visibility (Private or Public, as a status label with `lock` or `global`), object count, size against quota with a 4 px bar, created. Space reserved by unfinished uploads counts toward the quota and is drawn as a second, lighter segment of the bar, with its figure in the tooltip. Primary action "Create bucket", a dialog: name with live validation of the naming rules, visibility defaulting to Private, and an optional quota. Since phase 2 the button is a menu button whose second item is "Attach a bucket". An attached bucket carries the tag "Attached", shows how old its index is, and in read-only mode keeps its write controls disabled with the reason ([section 15.29](#1529-attached-buckets)). The bucket's menu also holds "Connect with S3" ([section 15.28](#1528-s3-access)).

**Visibility.** Making a bucket public is a confirmation that states the effect in the server's terms: anyone with an object's URL can read it, and listing stays private. The bucket's visibility is a status badge beside the bucket segment of the breadcrumb, always visible. An instance can refuse public buckets and signed download links. The app reads that in advance and says so beside the action; what the browser shows then is in [section 15.21](#1521-moderation-states-in-the-workspace). Previews are not sharing and stay.

**Path.** The breadcrumb ends at the bucket; the path row under the page header is the prefix, each segment a link and a drop target for uploads. An "Edit path" button on that row, also offered in the command palette, turns it into a text field for typing or pasting a prefix. No shortcut is bound to it, because `Ctrl L` belongs to the browser's address bar.

**List view.** Columns: name, size, type, modified, and ETag (off by default, switched on in the Columns menu). The filter field matches names in the loaded prefix; filters by type or date wait for the API. Folders first. Keys in `code-small`; the name column shows only the last segment.

**Grid view.** For folders of images and video. Thumbnails of 160 px with the name and size below; folders and non-media files show a 56 px tile. Selection, keyboard and menus are the same as the list. The choice of view is remembered per bucket.

**Previews.** The inspector previews images, video, audio, text, code, JSON and PDF up to a size limit, read from the content origin through a short-lived URL and never from the app's origin ([feasibility review, section 1.4](reviews/opus-feasibility.md#14-preview-safety)). Anything else shows its tile, type and size. HTML and SVG are never rendered as live documents, only as text or as an image.

**Upload.**

- Drop files or folders anywhere on the list to upload to the current prefix, on a folder row to upload into it, or on a breadcrumb segment. While dragging, the target shows `accent-subtle`, a dashed `accent-border` and a label: "Drop to upload to builds/".
- "Upload" opens a menu: Upload files, Upload folder, and the CLI command for this prefix.
- Name conflicts are settled once per batch before sending: Replace or Skip, with the count affected, counting files dropped onto a folder too.
- A file sent in parts is checked again before it is completed. If an object of that name has appeared meanwhile, the transfer stops and asks, Replace or Skip, on its row. The conflict dialog says in one sentence that a write by someone else at the same moment can still be replaced, because the server has no conditional completion.

**Transfers dock.** A panel 400 px wide at the bottom right of the work area, level 3. It sits above the status line, and on a phone above the fixed Upload button; it covers neither.

- Lists every transfer of this session, across navigation: name, destination, progress bar, speed and time left, and a status of Queued, Uploading, Paused, Done or Failed.
- Per row: pause, resume, cancel, retry. For all: pause all, clear finished.
- Large files upload in parts and resume after a pause or a lost connection.
- Collapses to one line with overall progress, and to an indicator at the foot of the sidebar when the dock is closed.
- Leaving the page with active transfers asks first.
- A failed row says why (quota, permission, connection, name not allowed) and keeps its retry. **0.28.** The quota can be a storage quota or an object quota, of the bucket, of its project or of the organization, and the row says which ([section 15.36](#1536-usage-and-quotas)).
- Progress is announced at start, at each quarter and at the end, not on every tick.
- The bar's fill is the share of bytes sent. A finished row shows its status and no bar.

**Unfinished uploads.** The bucket menu opens a table of multipart uploads that were started and never completed: key and started, each with Abort; parts and size held load when a row is opened. The page says that these hold quota until they are completed or aborted. **0.30.** A request that is arriving now is a running upload, and it is not in this table. The people who set quotas see and end those under "Running uploads" in [section 15.36](#1536-usage-and-quotas).

**Versions.** When the server supports object versions, "Show versions" expands each object into its versions: version id in mono, size, modified, and a "Current" tag, with Download, Restore as current and Delete this version. Until then the control is absent.

**Row menu and context menu.** Open, Download, Copy key, Copy public URL (public buckets only), Create signed URL, Edit metadata, Delete. Folder rows offer Open and Copy prefix; the API has no folder deletion, so a folder is emptied by selecting what is in it. Rename, Move and Copy appear only when the server offers each as one operation; the interface never imitates them with a download and a second upload. "Create share link" opens the create dialog of [section 15.25](#1525-sharing) with the object fixed. It is absent until share links exist in the contract.

**Bulk bar.** With a selection: Delete, and the count and total size. Deleting many objects confirms with the count and size and no typing, covers loaded, selected rows only, and runs as a visible job with a result per row. Download of several objects joins when the API offers it.

**Moderation.** A row whose object is awaiting a scan, under review or quarantined carries that status label after its name, and an object under review or quarantined never shows a thumbnail or a preview. The labels, what each one switches off in the row menu, and the two upload refusals of the instance's policy are in [section 15.21](#1521-moderation-states-in-the-workspace).

**States.** Empty bucket: the empty state with Upload and the CLI command, and the whole work area is a drop target. Empty folder: one line and an Upload control. No results for a filter. Listing denied: the permission-denied state names the missing permission, such as `object:read`. Bucket over quota: a danger callout and uploads disabled with that reason. Offline: listed objects stay, uploads pause.

**Phone.** Name, size and a menu per row. Tapping a row opens its details as a page. Upload is a button fixed above the safe area. Selection begins with a long press or the Select control.

### 15.6 Object details

**Question:** What exactly is this object, who can reach it, and by what URL? **Template:** Detail. Also the content of the inspector, in one column.

- Title block: 40 px tile or thumbnail, file name in `title-1`, the full key in mono below with a copy button, visibility badge. Actions: Download (primary), Signed URL, and a menu with Edit metadata, Replace and Delete.
- Tabs: Details, Access, Activity, drawn as tabs ([section 11.6](#116-tabs)) and never as a segmented control. Versions joins them when the server supports it.
- **Details.** Preview at the top where one exists. Then a facts list of label and value rows: size (binary units, exact bytes on hover), content type, modified, created, ETag, SHA-256, cache control, and custom metadata as a key and value table. Every value has a copy button.
- **Checksums.** SHA-256 is shown in lowercase hex. An object uploaded in parts carries a composite checksum, the SHA-256 of its part digests, which does not equal the SHA-256 of the file. It is labelled "SHA-256, composite of parts" with one line of explanation, and it is never offered as the value to compare with a locally computed hash. The ETag is shown as the server returns it and is never described as a hash of the content.
- **Editing.** Content type, cache control and custom metadata can be changed. The metadata editor shows the whole table and saves it as one change, because a save replaces all custom metadata.
- **Route line** ([section 11.15](#1115-route-line)) under the facts: bucket, the zones that serve it, edge regions, and whether it is public. Before CDN exists the line has two steps: bucket and public or private.
- **URLs.** A block with tabs. Public: the object's public URL in a public bucket; in a private bucket the tab says the bucket is private and points to Signed. Signed: a form for the method (download or upload) and an expiry of up to seven days, and for uploads the exact content type and a maximum size; the result shows when it stops working. A signed URL is a bearer credential: it is shown in the dialog with a copy button and never in a toast, a route, a log or an approval screenshot. CDN: one URL per zone and hostname, when zones exist. Each tab also gives the CLI and cURL command. **0.13.** Who is offered the Signed tab and "Create signed URL", what the sharing settings limit in the form, and its refusals are in [section 15.37](#1537-sharing-policy-and-settings).
- **Access.** Who and what can read or write this object and why: the bucket's visibility and the roles that grant access, each with a link to where it is changed.
- **Activity.** Audit events for this key.
- **Moderation.** The title block carries the object's moderation status beside the visibility badge, a callout under it says in one or two sentences what the operator or the scanner did and what still works, and the facts list has a "Scan" row. See [section 15.21](#1521-moderation-states-in-the-workspace).
- States: preview unavailable or too large (says so and keeps the facts), object deleted since the list loaded (says so and returns to the folder), metadata save rejected (error on the field that caused it).

### 15.7 CDN

**Question:** Is my content being delivered, from where, and under what rules? **Template:** List, then Detail with tabs.

**Zones.** A table: hostname (primary, in mono), origin (a bucket or an external URL), status, certificate status and expiry, requests in the last 24 hours, cache hit ratio, edge regions enabled. Primary action "Create zone", a three-field dialog: origin, hostname, regions.

**Zone detail.** Title block: hostname in `title-1`, status badge, origin as a link. Actions: Purge cache (primary), Pause zone, and a menu. Under it the route line: origin, zone, regions, with live status on each step. Tabs:

- **Overview.** Inline figures for the chosen range: requests, egress, cache hit ratio, error rate, median and 95th-percentile time to first byte. One time-series chart of requests split into hit, miss and error. "Needs attention" rows for this zone.
- **Hostnames.** Table of hostnames with their DNS target, verification status and certificate. Adding a hostname shows the exact DNS record to create, with copy buttons, and a status that moves through Pending DNS, Issuing certificate and Active without a reload. A failure says what was looked up and what was found.
- **Configuration.** A form in groups separated by space: origin (bucket or URL, host header, origin credential stored write-only), caching defaults (edge and browser lifetime, query string handling, stale content rules), compression and image options, access (signed URLs, allowed referrers, allowed countries), headers and CORS. Each group saves on its own and shows when it was last changed and by whom. A setting that makes private content public carries a caution callout beside it.
- **Cache rules.** An ordered table: position, match (path pattern and conditions, in mono), action (cache lifetime, bypass, redirect, header changes), hits in the last 24 hours, enabled switch. Rules are evaluated top to bottom and the first match wins; the page says so in one line. Reorder by dragging the handle or with Move up and Move down. Editing a rule is a sheet with a match builder, the action, and a "Test a URL" field that shows which rule a given URL matches and what would happen. Unsaved order changes show a bar with Save order and Discard.
- **Purge.** Purge by URL, by prefix, by tag, or everything. Purging everything confirms with the zone name and what it costs in origin load. A table below lists recent purges with who, what, when and a completion status per region.
- **Edge regions.** A table first: region name and code, node count, status, requests, cache hit ratio, median latency, enabled switch. A map is an optional second view of the same rows and is never the only one. A region that is degraded shows why (nodes offline, origin unreachable) and since when.
- **Logs.** Recent requests where the instance keeps them: time, status, cache result, path, region, bytes, duration, with filters.

States: no zones (empty state explaining what a zone is in one sentence); no edge nodes connected (not configured, linking to Instance, Edge, with the origin still usable directly); DNS not verified; certificate failed; zone paused; analytics not collected.

### 15.8 Registries

**Question:** What packages do we host, and how does someone install or publish one? **Template:** List, then Detail.

**Repositories.** A table: name, format (ecosystem mark and name), type (hosted, proxy of an upstream, or a group of repositories), visibility, package count, size, last publish. Filters by format and type. Primary action "Create repository": format, name, type, visibility. Only formats the server reports as available are offered; `docs/readiness.md` records which those are.

**Repository detail.** Title block: name, format mark, visibility badge, and a "Set up" block that is the most important thing on the page:

```text
Use this repository                                   [ npm | pnpm | yarn | bun ]
  npm config set @acme:registry https://storage.acme.dev/npm/npm-internal/     ⧉
  npm login --registry https://storage.acme.dev/npm/npm-internal/              ⧉
Publish with a token from Access → Publishing tokens.
```

The commands are complete for this repository and this instance. Tabs: Packages, Settings (retention, immutability of versions, upstream and its cache for a proxy, members for a group), Access (who can read and publish, publishing tokens that reach it), Activity.

**Packages.** A table: name in mono, latest version, versions count, size, downloads in the last 30 days, last published, a status for anything wrong (deprecated, quarantined, failed scan where scanning is configured). Filter and search by name.

**Package detail.** Title block: package name in `title-1` mono, latest version tag, format mark, repository as a link. First on the page, the install command with a tab per client and a copy button. Then tabs:

- **Readme.** Rendered from the package, with scripts and remote embeds removed.
- **Versions.** A table: version, tags or channels (`latest`, `next`), size, published by, published, downloads, status. Selecting a version shows its page.
- **Files.** Files of the selected version with size and digest, each downloadable.
- **Dependencies.** Declared dependencies with their ranges, and whether each resolves inside this instance.
- **Provenance.** Digests, signature status, and the build or token that published it. Unsigned is stated as "Not signed", a neutral fact, not an alarm. Vulnerability findings appear only if a scanner is configured and returned them; otherwise the section says no scanner is configured.
- **Activity.** Publishes, deprecations and deletions.

A version's facts rail: version, digest (copyable), size, licence as declared, published by and when, and the exact pinned install command.

Actions on a version: Copy install command, Download, Deprecate with a message, Delete. Deleting a version says whether the repository allows the same version to be published again, because that decides whether the action is reversible.

States: empty repository (shows the setup block and the publish command); proxy upstream unreachable (cached packages still served, stated); package quarantined; format not enabled on this instance.

### 15.9 Releases

**Question:** What have we shipped, what is in it, and is the next one ready to publish? **Template:** List, then Detail.

**List.** A table, newest first: version in mono at 600, title, status (Draft, Scheduled, Published, Withdrawn), channel (Stable, Beta, Nightly and so on, as a tag), files count, total size, downloads, published. Filters by channel and status. Primary action "Create release".

**Release detail.**

```text
1.4.2                                                    ● Published · Stable
Faster multipart uploads                         [Open download page ↗] [Edit] [⋯]
Published 2 h ago by mira · tag v1.4.2 · 4 files · 141.6 MiB

Files                                                                  [Add files]
  Name                                Platform        Size       SHA-256        Downloads
  parcel-1.4.2-linux-amd64.tar.gz     Linux x86-64    48.1 MiB   9f2c…e41a ⧉        812
  parcel-1.4.2-darwin-arm64.zip       macOS arm64     46.7 MiB   51be…7c03 ⧉        644
  parcel-1.4.2-windows-amd64.zip      Windows x86-64  46.8 MiB   c7a0…19fd ⧉        377
  checksums.txt                       —                1.1 KiB   …                   95

Notes                                              Facts
  ## Changes                                         Channel     Stable
  - Multipart uploads resume after…                  Source      git a82c10f ⧉
                                                     Signature   Signed · key 4A1F…
                                                     Download    https://get.acme.dev/parcel ⧉
```

- Files come first. Each file has a platform and architecture, detected from its name and correctable, a size, a digest with a copy button, and its download count. Files are added by upload, by drop, or by choosing existing objects from a bucket, which links them without copying.
- Notes are Markdown with a preview. Rendering removes scripts and remote embeds.
- The facts rail holds channel, source reference, signature and checksums status, and the public download address.
- The route line shows where the files live and which zone serves the download page.

**Publishing.** A draft shows a checklist of real conditions above the Publish button: at least one file, digests computed, notes present, and a signature if the project requires one. Each line is a status label; a failing line says what to do. "Publish" opens a confirmation that states what becomes public and at which address. Scheduling takes a date and time with its time zone shown.

**After publishing.** Files of a published release cannot be silently replaced. Replacing a file records it in the release's activity and on the download page. "Withdraw" takes the release off the download page, keeps the record, and asks for a reason that visitors will see.

States: no releases (empty state with Create release and the CLI command); draft with no files; digest computing; publishing failed part-way (says which step and offers to retry it); withdrawn (callout with the reason).

### 15.10 Public download page

**Question, from a visitor:** Which file is mine, and can I trust it? **Template:** Public. No app shell, no sign-in.

Two pages carry this name. The download page of a release is described here and ships with releases. The download page of a share link is this page reduced to one file. It ships in phase 2 and is briefed with the share page in [section 15.11](#1511-public-share-page).

```text
[project or instance logo]                                              Parcel 1.4.2 · Stable

Parcel 1.4.2
Faster multipart uploads · Published 27 Dec 2026

[ Download for macOS arm64 · 46.7 MiB ]      Not your system? All downloads ↓

SHA-256  51be9a…7c03  ⧉          Signed with key 4A1F…  How to verify

All downloads
  Linux    x86-64   parcel-1.4.2-linux-amd64.tar.gz     48.1 MiB   sha256 9f2c…  ⧉   Download
  macOS    arm64    parcel-1.4.2-darwin-arm64.zip       46.7 MiB   sha256 51be…  ⧉   Download
  Windows  x86-64   parcel-1.4.2-windows-amd64.zip      46.8 MiB   sha256 c7a0…  ⧉   Download

Install from a terminal        [ curl | Homebrew | winget ]
  curl -fsSL https://get.acme.dev/parcel/install.sh | sh                          ⧉

What changed
  …release notes…

Earlier versions   1.4.1 · 1.4.0 · 1.3.9 · all versions
```

- One column up to 960 px. Heading in `display`. This is one of the few places `display` is used.
- The main button offers the file that matches the visitor's system when it can be detected from the browser, and names the system and size on the button. If detection fails, the table is the page and there is no guessed button.
- Checksums and signature status are beside the download, not at the bottom, with a short "How to verify" disclosure that gives the exact command.
- The table lists every file. Operating system uses its ecosystem mark with its name in text.
- Install commands appear only for methods the release actually provides.
- The page shows the project's or the instance's logo. "Delivered by Parcel" is one line in the footer.
- Works without JavaScript: the table, links, checksums and notes are in the document. System detection and copy buttons are enhancements.
- Follows the visitor's light or dark setting through the token fallbacks. No theme picker.
- Has a real title, description and link-preview image. The title separator is ` · `, never a vertical bar.
- The footer carries "Report this file", with the `flag` icon, beside "Delivered by Parcel". It opens the report page with this page's address filled in ([section 15.20](#1520-report-a-file)).
- States: release withdrawn (says so with the publisher's reason and links to the current version); version not found; a file temporarily unavailable (its row says so, the others work); a file still being checked (its row says "Being checked. Try again in a minute.", with the time from `Retry-After`, in place of its download control); a file the operator has blocked or is reviewing (its row says "Not available" and gives no reason); rate limited (says when to try again).

### 15.11 Public share page

**Question, from a visitor:** What was I sent, and how do I get it? **Template:** Public, on the content address. No app shell, no sign-in, no account, no script. Phase 2.

A share link opens one object. Here Parcel says "file", the visitor's word. The workspace side is [section 15.25](#1525-sharing).

A browser that opens a link gets one of two pages. The server chooses:

| Page | When | It shows |
| --- | --- | --- |
| **Share page** | The file is a type Parcel displays (a picture, video, audio or text), and the link has no download limit | The file itself, its facts and "Download" |
| **Download page** | Every other link: a type Parcel does not display, and every link with a download limit | The facts and "Download". Nothing of the file is sent before the visitor asks |

A link with a download limit never displays its file, because displaying it is a download. A visitor who only looked would use one up, and so would a chat app that fetches a picture for its preview.

```text
[instance logo]

▣  dashboard-error.png
   Image · 1.2 MiB · shared by Mira Okafor
   Expires on 3 Jan 2027, 14:02 UTC

┌──────────────────────────────────────────────────────────────────────────────┐
│                                                                              │
│                                 the picture                                  │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘

[ Download · 1.2 MiB ]     Open original

──────────────────────────────────────────────────────────────────────────────
Delivered by Parcel · Report this file
```

```text
[instance logo]

▣  parcel-1.4.2-linux-amd64.tar.gz
   gzip archive · 48.1 MiB
   Expires on 3 Jan 2027, 14:02 UTC · 2 of 5 downloads used

SHA-256   9f2c41d0c7a05be1…77b0e41a

[ Download · 48.1 MiB ]

──────────────────────────────────────────────────────────
Delivered by Parcel · Report this file
```

**Place**

- The server renders both pages from `backend/internal/publicpage`, at `/s/{link}` on the content address. `/s/{link}/raw` is the file itself, `/s/{link}/download` the file as a download, and `/s/{link}/oembed` its description for chat services. The app's router draws none of them.
- The pages never read a session, so a signed-in member gets the same page as anyone. The one cookie they set is the one that remembers a right password.
- They carry no script. Everything on them works as a plain document: the facts, the picture, the player, the text, the password form and the download.
- The share page uses the 960 px column of the Public template. The download page, the password page and every closed state use 560 px. The logo is that of the report page ([section 15.20](#1520-report-a-file)). Light or dark by the visitor's setting, with no theme picker.
- **Type.** Archivo and Inter, as rule 9 asks. This is the page of Parcel that strangers see most, and the system fallback of [section 15.22](#1522-closed-links) is not enough for it. How the two files reach a page on the content address is question 21.
- The title of the page is the file's name, ` · ` and the host. Search engines are told not to list a share link.

**Title block**

- A 40 px tile from the type, never a thumbnail. Then the name as the page's one `h1`, in `title-1`. It wraps anywhere up to two lines and then truncates in the middle, with the whole name in its `title`.
- The name is not set in `display`. `display` is for a heading that is a sentence. A stored name can be twelve random characters, and at 32 px it would be the loudest thing on the page for no reason.
- First line of facts, in `small` and `text-secondary`: the kind in words, the size in binary units, and "shared by" a name where the owner allowed that. A fact the server does not have is left out.
- Second line: "Expires on" with the absolute date and time, and "2 of 5 downloads used" for a link with a limit. A link with neither has no second line.

**The file, on the share page**

| Kind | Display |
| --- | --- |
| Picture, SVG included | As wide as the column and at most 70% of the window's height, never larger than its own size. A 1 px `border-subtle` and the `lg` radius, on `bg-sunken`, so a transparent picture has a ground. Its text alternative is "Preview of" and the name |
| Video | The browser's own player with its controls. It never starts by itself and never loops. At most 70% of the window's height |
| Audio | The browser's own player, as wide as the column |
| Text, a text snippet, JSON, XML, HTML source | The text in `code` on `bg-sunken` with the `md` radius and 12 px of padding. The block is at most 70% of the window's height and scrolls inside itself in both directions. It can be reached and scrolled by keyboard and is named "Contents of" and the name |
| PDF, and everything else | Not displayed. The link gets the download page. A PDF is asked for in question 21 |

- Text is always shown as text. HTML and Markdown are never rendered, and there are no syntax colours and no line numbers.
- **Long text.** The server shows the start of a long text and says so under the block: "Only the start of the file is shown. Download it to read the rest."
- A text that is not valid text gets the download page.

**Actions**

- "Download", with the size, is the one primary button. It is a plain link to `/download`.
- "Open original" is a link to `/raw`, on the share page only.
- The download page shows the SHA-256 under the facts, in `code`, whole and selectable, on two lines where it has to wrap. The row is absent when the server has no digest.
- Nothing else: no "Copy link" (the visitor has the link), no sign-in prompt, no advertising, no upsell and no counter of other visitors.

**Password**

```text
[instance logo]

This file has a password
Whoever sent you the link has the password.

Password
[                                        ]
[ Open file ]

──────────────────────────────────────────────────────────
Delivered by Parcel · Report this file
```

- Until the right password is given the page says nothing about the file: no name, no kind, no size, no date and no count. The title of the page is "Protected file" and the host.
- The line under the heading reads "Mira Okafor shared it with you." where the owner allowed their name, and otherwise "Whoever sent you the link has the password."
- One field. Paste works. The form is an ordinary form with the field `password`. "Open file" is the primary button.
- After the right password that browser is let in for one hour. A new password, set by the owner, closes the link again for everyone.
- "Report this file" is in the footer before the password is given.

| Answer | Design |
| --- | --- |
| `403` `share_password_wrong` | "That password is wrong. Check it and try again." under the field, with the `danger` icon. The field is empty again and has focus |
| `429` | "Too many attempts. Try again in 2 minutes.", the time from `Retry-After`. The page does not count down |

**What a chat app shows.** The owner sets it on the link's page ([section 15.25](#1525-sharing)): a title, a description and a colour, or nothing.

| Link | Preview |
| --- | --- |
| Open, no limit | The title, which is the file's name unless the owner wrote another, the description, the colour, and the picture or video itself |
| With a download limit | The text only. A preview never uses up a download |
| With a password | None |
| Preview turned off, or a link that does not open | None |

**Footer.** One line: "Delivered by Parcel" and "Report this file", which opens the report page with this link filled in ([section 15.20](#1520-report-a-file)).

**A link that does not open**

Each is one heading and one sentence in the 560 px column, laid out as the notices of [section 15.22](#1522-closed-links). A program gets the problem document with the same code. None shows a name, a kind, a size or a sender. None has "Report this file": a file that is not served gives a visitor nothing to report.

| State | Answer | Heading | Sentence |
| --- | --- | --- | --- |
| Expired | `410` `share_expired` | This link has expired | Ask whoever sent it for a new one. |
| Limit reached | `410` `share_limit_reached` | This link has been used up | Every download it allowed was used. Ask whoever sent it for a new one. |
| Revoked | `410` `share_revoked` | This link was turned off | Whoever shared this file turned the link off. |
| Not available | `404` | This file is not available | Check the link, or ask whoever sent it to you. |
| Being checked | `503` `awaiting_scan` | This file is being checked | Try again in 5 seconds. Followed by the link "Try again" |
| Sharing off | `403` `public_exposure_blocked` | This file is not available | Public sharing is turned off on this server. |
| Too many requests | `429` | Too many requests | Try again in 2 minutes. |

- **"Not available" is one page for five cases**: a link that never existed, a file that was deleted, a file under review, a quarantined file and a suspended organization. It is the same page, byte for byte, and it never says which.
- A link's own end (expired, used up, revoked) is answered before anything about its file. That gives nothing away: the `404` is the same for a blocked file and for a link that never was.
- "Being checked" and "Sharing off" are the notices of section 15.22, word for word.
- A download that starts after the last allowed one was used gets "Limit reached", even when the page that offered it still said "4 of 5".
- A protected link that has ended shows its state without asking for the password.

**Accessibility**

- One `h1`. The facts are paragraphs. The players are the browser's own, with its controls and its keyboard.
- The error of the password form is tied to the field, is announced when the page comes back, and the field has focus.
- Every target is at least 44 px high on a coarse pointer.
- The pages hold at 320 px and at 200% zoom. A picture scales down, and a text block scrolls inside itself, never the page.

**Not in phase 2:** a link to a folder or to several files with "Download all", a link with an address of the owner's choice, displaying a PDF, zooming a picture, syntax colours, comments and a QR code.

### 15.12 Analytics

**Question:** How much is being stored and delivered, to where, and what changed? **Template:** Overview.

- Header controls: time range (last hour, 24 hours, 7 days, 30 days, custom), a comparison toggle against the previous period, and scope filters (bucket, zone, repository, release). All of it in the URL.
- Sections, each a heading, inline figures and one chart with its table:
  - **Traffic.** Requests, egress, cache hit ratio, error rate. A time series split by cache result.
  - **Storage.** Stored bytes and object count over time, split by bucket, against quota.
  - **Top content.** Tables, not charts: top paths by requests and by bytes, top referrers, top status codes.
  - **Regions.** A table of regions with requests, bytes and latency; an optional map view.
  - **Downloads.** Per release and per package, over time.
- Inline figures: label in `caption`, value in `title-2`, change against the previous period as a signed percentage in `caption` with `trend-up` or `trend-down`. The change is neutral in colour; more traffic is not good or bad by itself. Error rate is the exception and takes a status tone when it crosses a threshold.
- Charts: 240 px high, `--pc-series-*` colours, a 1 px `border-subtle` grid, axes in `micro`, direct labels on the lines, a hover and keyboard read-out showing exact values for one moment. Each chart has a "Show as table" toggle and a CSV export.
- No chart is drawn without data. A metric the instance does not collect says "Not collected" and links to the setting.
- States: range with no traffic; data still arriving for the latest interval (the last point is drawn dashed and labelled as partial); collection disabled; some regions not reporting (partial, with which).

### 15.13 API credentials

**Question:** What can talk to Parcel as us, with what rights, and is any of it stale? **Template:** List. Lives in Organization, API credentials. The project's Access page shows every key that can reach that project: those limited to it and those of the whole organization, each row saying which in its "Limited to" column. After a key is created the list returns to the scope it was created in, with the new row in view.

- A table: name, token prefix in mono (the part that is safe to show), scopes as tags, limited to (one project, or "Whole organization"), created by, created, last used, expires, status (Active, Expiring, Expired, Revoked).
- Since phase 2 "Limited to" can also name one bucket. A key limited to a bucket that carries `shares.create` alone is an upload key of [section 15.27](#1527-upload-tools). Version 0.8 named that scope `share:upload`. S3 access keys are a list of their own. The table shows both lists together, newest first, with a column "Kind" and its filter: API key or S3 access key. An S3 access key has no "Rotate" and no link expiry ([section 15.28](#1528-s3-access)). **0.23.** Both lists hold the keys of people alone. A key of a service account is on the page of its account and in no other list, so "Created by" stays as it is. For a person with `member:read` one line stands above the table: "Keys of service accounts are on the page of each service account.", with a link to Service accounts ([section 15.35](#1535-service-accounts)).
- A key not used for 90 days or expiring within 14 days carries a caution status. **0.27.** It reads "Unused" or "Expiring". Both are keys that work. A key that can write or delete across the whole organization carries a "Whole organization" tag in the caution tone.
- **Create.** A page, not a dialog: name; scopes as a checklist grouped by area (organization, members, API keys, audit log, projects, buckets, objects) with read kept apart from write and delete; an optional limit to one project; and expiry, which must be chosen. Presets are 30 days, 90 days and one year, and "No expiry" is a deliberate, labelled choice. The summary at the bottom reads back in a sentence what the key will be able to do, and states that a key never has more rights than the person who made it.
- **Reveal once.** After creation the token is shown one time:

```text
Copy this token now. It cannot be shown again.

Token   ••••••••••••••••••••••••••••••••••••••••    Show    ⧉

[ Download as .env ]

☐ I have stored the token.                              [ Done ]
```

  The sheet cannot be dismissed by the scrim or `Esc`. "Done" is enabled after the box is ticked. Nothing on the page moves or animates.
- **Rotate** replaces the secret. Only the person who created a key can rotate it, because the key acts as them; for anyone else the action is absent and the row names the creator. The dialog asks how long the old secret keeps working: not at all, which is the default, or a period of up to seven days. The confirmation states when the old secret stops working, and the new token is revealed once in the same sheet. **0.24.** While an old secret works, the row says until when under the key's name, from `previous_secret_expires_at`, and a second rotation ends that secret at once, with the callout of [section 15.35](#1535-service-accounts). **0.25.** URLs that the old secret signed stop when it does, which is at once with the default, and the confirmation says so in the words of that section. **0.26.** The row says it only for a key that works. A key that is revoked or expired shows no sentence about an old secret, as that section has it.
- **Revoke** acts after one confirmation that names the key and when it was last used. **0.24.** Signed URLs that the key made stop with it (section 15.35), and the confirmation says so in the same words. **0.26.** "Last used" counts the use of a signed URL that the key made too ([section 15.35](#1535-service-accounts)).
- **0.22. Keys of a service account** follow [section 15.35](#1535-service-accounts). They always expire: 90 days from now unless something else is chosen, and never beyond the longest life the organization allows. A person with `service_account:manage` who holds the key's scopes rotates them, and the old secret keeps working for one day unless something else is chosen.
- **0.22. Leaving the sheet.** Leaving while a key or a token is shown asks once, in a dialog of the kit and never in the browser's own box: "Leave without storing this key?", "It cannot be shown again.", "Cancel" and "Leave". The second sentence is the sheet's own, and no sheet says it in other words. The recovery codes sheet has the same dialog ([section 15.31](#1531-sign-in-and-security)).
- **Link expiry of a key**, since version 0.9. A key that carries `shares.create` has a lifetime for the links it creates, apart from its own expiry ([section 15.37](#1537-sharing-policy-and-settings)).

  | Where | Design |
  | --- | --- |
  | Create | One more field appears once `shares.create` is ticked, in a group of its own under the scopes, headed "Links this key creates": the select "Links from this key expire after". "Follow the project: 30 days now" is chosen and stores nothing. For a key of the whole organization it reads "Follow each project". The other choices are the periods the person may choose, and "Never" where no limit applies. The line under it names the limit and its level. Help: "This is the end of each link. The key's own end is Key expires." |
  | The summary sentence | Gains "Links it creates expire after 7 days." or "… follow the sharing settings of web-assets." |
  | The scope checklist | "Share links" is an area with the seven `shares.*` a key may carry. `shares.settings.manage` is not among them: no key can hold it |
  | The key's page | A fact "Links expire after": the period and where it comes from, as in the table of section 15.27, with "Change" beside it |
  | "Change link expiry" | In the row menu and on the key's page, for the key's creator and for a person with `shares.settings.manage`. A dialog of `--pc-layout-dialog-sm`, sketched in section 15.27: the select, the limit, and the fixed sentence "Counts for links this key creates from now on. Links that exist keep their expiry. No object is deleted." |
  | The key is not theirs | The callout of "Someone else's link" in [section 15.25](#1525-sharing), in its words for a key: "This is Jon Abel's key. The audit log records your change with your name." |
  | `422` `share_policy_violation` | "Longer than web-assets allows now. The longest is 30 days." under the select, with the settings read again |
  | `409` `api_key_revoked` | "This key was revoked and cannot be changed." The dialog closes on "Close", and the row reads again |
  | The settings got stricter later | The key keeps its value, and the limit wins at each upload. The fact and the table keep the key's period, with the `warning` icon and both periods in the tooltip |

- A key's detail page shows its scopes, its limit and its events from the audit log, as a facts list and a table, not as prose.
- Tokens never appear in the table, in a URL, in a toast or in an error.
- Registry publishing tokens join this table as their own kind when the server provides them.
- States: no keys (empty state with what a key is for); creation not permitted for this role (names the missing permission); token already dismissed (explains that a new key or a rotation is needed).

### 15.14 Organization settings

**Question:** Who is in this organization, what may they do, and what are its limits? **Template:** List and Form, in the organization scope.

| Page | Content |
| --- | --- |
| Projects | Table of projects: name, slug, description, created. "Create project" asks for a name, a slug and an optional description |
| Members | Table: person (round avatar, name, email), role, joined. Change role, remove. Invite by email with a role. Pending invitations in a second table: email, role, invited by, sent, expires, with Revoke. Since phase 2: the column "Two-step sign-in" ([section 15.32](#1532-requiring-two-step-sign-in)), and an inspector that lists where a member's access comes from ([section 15.34](#1534-teams-and-project-access)). **0.22.** As built the page has the table and the filter for two-step sign-in, and no control that writes. Changing a role and removing a member come with the inspector, in section 15.34 |
| Teams | Named groups of members, and their grants on projects. [Section 15.34](#1534-teams-and-project-access) |
| Roles | The built-in roles with their permissions, read only. Since phase 2 also custom roles. **0.22.** The permissions are a grouped list, the one of "Create API key", and no longer a matrix. [Section 15.33](#1533-roles) |
| Service accounts | Actors without a password that own keys. [Section 15.35](#1535-service-accounts) |
| API credentials | [Section 15.13](#1513-api-credentials) |
| Sharing | The organization's sharing policy: how long links live, who can open them, how uploads are named, and whether projects and members may choose differently. Since version 0.9. [Section 15.37](#1537-sharing-policy-and-settings) |
| Security | Whether the organization requires two-step sign-in. **0.22.** And the longest life of a key of a service account. [Section 15.32](#1532-requiring-two-step-sign-in) |
| Usage and quotas | What the organization uses of its storage quota and its object quota, project by project and bucket by bucket. A person with `quota:manage` sets lower quotas here for the organization, a project and a bucket, never above what the operator allows. [Section 15.36](#1536-usage-and-quotas) |
| Audit log | Dated list: time with offset, actor, action, resource, project, address. Filters for the fields the API can search. Each event opens its full record. Export |
| General | Name and slug, with what changes when the slug does, and deletion |

- A new invitation's link is shown once, to copy, because its token cannot be read back later. The sheet says whether Parcel also sent it by email.
- Role changes apply on selection and offer Undo. Removing a member says what they will lose and which API keys they created.
- The last owner cannot be removed or demoted; the control is disabled and says why. **0.22.** It is disabled on the server's word alone, and until the server gives it in advance the refusal `409` `last_owner` says why ([section 15.34](#1534-teams-and-project-access)).
- A personal organization cannot be shared or deleted. Its Members page says so in one line in place of the table, and General has no deletion.
- "Danger zone" is not used as a heading. Deletion sits last on General under the plain heading "Delete organization".
- Deleting a team organization is a typed confirmation that lists its projects, buckets, total size and members.
- States: a role without `member:manage` sees Members read only; a role without `audit:read` does not see Audit log in the sidebar.

### 15.15 Assets

**Question:** Which media do we have, and what does each variant look like? **Template:** List with inspector, grid by default.

- A media view over the objects of chosen buckets. Grid of 160 px thumbnails with name, dimensions and size; a list view with the same data and columns for type, dimensions, duration and variants.
- Filters: type, dimensions, bucket, tag, modified. Search by name.
- Inspector: a large preview on a neutral checkerboard for transparency, facts (dimensions, format, size, colour profile where known), tags, and **variants**: the transformed versions served by the CDN (width, format, quality), each with its URL and size beside the original's.
- A "Build URL" panel composes a transformed URL from controls and shows the result and its size once fetched.
- States: no media in the chosen buckets; transformation not configured (not configured, linking to the zone setting); a file that cannot be decoded shows its tile and says so.

### 15.16 Activity

**Question:** Who did what to this project, and when? **Template:** List with inspector.

- A dated list, newest first, grouped by day with sticky day headings: time, actor, action in plain words, resource as a link, address. Plain words means a sentence-case phrase per audit action ("Uploaded object", "Revoked API key"), never the identifier; the identifier stays in mono in the event's details, and an action the interface does not know falls back to its identifier in sentence case.
- Actors are told apart by shape as well as name: a round avatar for a person, `key` for an API key, `link-2` for a signed URL and `setting-2` for the system.
- A decision of the instance's operator arrives as an event of the actor "Instance operator". It shows `shield-security` in place of `setting-2`, and its details show the operator's message when there is one. The plain words: "Object held for review" (`object.flag`), "Object quarantined" (`object.quarantine`), "Object released" (`object.release`), "Object removed by the operator" (`object.remove`), "Organization suspended" (`organization.suspend`), "Suspension lifted" (`organization.unsuspend`). The event never names a scanner, a reporter or an administrator, and the interface adds no guess about the cause.
- **Sharing**, since version 0.9. The resource of a link's event is the object's key, and it leads to the link's page. The details show the owner, the bucket, and one row for each value that differs between `before` and `after`. A password is "Set", "Changed" or "Removed" and nothing more. An address of a link is never in an event.

  | Action | Plain words | When `administrative` is true |
  | --- | --- | --- |
  | `share.create` | "Created share link" | Never: a new link is its creator's |
  | `share.update` | "Edited share link" | "Edited someone else's share link" |
  | `share.revoke` | "Revoked share link" | "Revoked someone else's share link" |
  | `share.restore` | "Restored share link" | "Restored someone else's share link" |
  | `share.limit_reached` | "Download limit reached" | The system is the actor, with `setting-2` |
  | `share.password_limit_reached` | "Too many wrong passwords" | The system is the actor. At most one an hour for a link |
  | `share_settings.update` | "Changed sharing policy" for an organization, "Changed sharing settings" for a project | [Section 15.37](#1537-sharing-policy-and-settings) |
  | `api_key.update` | "Changed link expiry of API key" | The details give the period before and after, and "Follow the project" for none |

  The row of an act on someone else's link names the owner after the resource, "q4-report.pdf · Jon Abel's link", so that it can be read without opening the event. A link that an upload key made has the key as its actor, with `key`. Parcel records nothing about a visitor, and no event names one.
- **0.22. Roles, teams, project access and service accounts.** The actions are those of ADR 0010. The resource is the role, the team, the project or the account, by name, and it leads to its page. The details show one row for each value that differs between `before` and `after`. For a role they are two lists, "Added" and "Removed", with the permissions by group and label as in [section 15.33](#1533-roles).

  | Action | Plain words |
  | --- | --- |
  | `role.create`, `role.update`, `role.delete` | "Created role", "Changed role", "Deleted role" |
  | `team.create`, `team.update`, `team.delete` | "Created team", "Changed team", "Deleted team" |
  | `team.member_add`, `team.member_remove` | "Added member to team", "Removed member from team". The row names both: "Jon Abel · Platform" |
  | `team.lead_add`, `team.lead_remove` | "Made lead of team", "Removed lead of team". The row names both, as above |
  | `project_access.create`, `project_access.update`, `project_access.delete` | "Gave project access", "Changed project access", "Removed project access". The row names who and the role: "Platform · Admin" |
  | `service_account.create`, `service_account.update`, `service_account.delete` | "Created service account", "Changed service account", "Deleted service account" |
  | `service_account.disable`, `service_account.enable` | "Disabled service account", "Enabled service account" |
  | `service_account.settings_update` | "Changed the longest life of service account keys". The details show both numbers of days |
  | `api_key.create`, `api_key.rotate`, `api_key.revoke`, with a service account in the details | The words they have, and the row names the account after the key: "ci-main · key of ci-release" |
  | `s3_key.create`, `s3_key.rotate`, `s3_key.revoke`, with a service account in the details | "Created S3 access key" and "Revoked S3 access key", which exist, and "Rotated S3 access key". The row names the account in the same way |
  | `api_key.expires_soon`, `s3_key.expires_soon` | "API key expires soon", "S3 access key expires soon". The row names the key, its account and which of the two notices it is: "ci-upload · key of ci-release · 14 days". The actor is the system, with `setting-2` |

  An actor of the type `service_account` is the account's square `cpu` tile and its name, and the details name the key that was used. **0.23.** The contract has the two types of actor, `service_account` and `system`, and leaves `metadata` open. **Provisional:** what `metadata` holds for each event, a filter for the type of actor, and the actor of the two events about a key that expires soon (question 52 k).
- **0.26. An upload through a signed URL.** ADR 0010 at the end of its branch: such an upload is `object.upload` by "Signed URL". Its row is the one that exists: `link-2`, "Signed URL", "Uploaded object" and the object's key. Where an API key made the URL, the event carries that key in `used_key`, and the details gain its rows: "Key" with the key's name, "Key prefix" with the start of its token in `code-small`, and "Key ID" in `code-small`. They are text and no link, because the key may be a person's or a service account's and the reader may be allowed to read neither list. An event of a service account has "Key" and "Key ID" in the same place, from the same field. A URL that was made in the web app names no key, and its event has no such rows. No secret is ever in an event.
- **0.26. A download writes no event**, through a signed URL as anywhere else in Parcel. ADR 0010: "anyone with the URL could fill the log." So the list never shows who downloaded a file, and no text of the interface says that a download can be traced. "Download limit reached" is an event of a link, and it names nobody. What can be read is who made a URL: "Created signed URL" (`object.presign`) names the key, the file and the time the URL ends.
- Filters: actor, action, resource type and time range, as far as the API can search them. Each is a picker with human labels; nobody types an action identifier or an actor id.
- The page states its scope as a control, this project or the whole organization, and the request carries it. It never filters one loaded page and presents the result as complete.
- The inspector shows the full event: request id, address, client and the event's recorded details.
- Read only. Export for the chosen filters.
- States: nothing in range; no permission to read the audit log (names `audit:read` and who can grant it).

### 15.17 Account

**Question:** How do I sign in, where am I signed in, and how does Parcel look for me? **Template:** Form, in the account scope.

- **Profile.** Name and email.
- **Sign-in and security.** Change password, two-step sign-in with an authenticator app, passkeys, recovery codes and connected sign-in providers. Each group appears when the server offers it. [Section 15.31](#1531-sign-in-and-security).
- **Sessions.** Table of sessions: device and browser, address, signed in, last active, expires, with "This device" marked. Sign out any other session. **0.35.** Briefed in [section 15.40](#1540-ending-sessions), with the steps for a person who thinks that someone else is signed in. The row of the session that asks reads "This browser". **0.36.** The page is issue #69, and no page links to it before then.
- **Appearance.** Theme with live previews, each a small sample carrying its own `data-theme`; the system pairing of a day and a night theme; accent presets and a custom colour; density; motion. It lives at `/account/appearance`, reached from the account menu at the foot of the sidebar and from the command palette, never under a project's Settings, and it says that these choices are kept in this browser.
- **Accessibility.** Single-key shortcuts on or off, and a link to the shortcut list.

Appearance changes apply at once and need no Save.

### 15.18 Instance administration

**Question:** Is this Parcel installation healthy, and how is it configured for everyone? **Template:** Overview, List and Form, in the instance scope.

Instance administration affects every organization. It must be impossible to mistake for organization settings.

**Markers of the instance scope, all present on every page:**

1. A **scope bar** 32 px high across the top of the window, above the shell: `shield-security` icon, "Instance administration", the instance host name, and "Exit admin" at the right. Ground `caution-subtle`, text `text-primary`, a 1 px `caution-border` below.
2. The sidebar header shows the instance host name and a neutral tile, not an organization switcher.
3. The accent is replaced by the neutral `ink` preset in this scope. No brand-coloured primary button appears; primary buttons are ink.
4. The breadcrumb root is "Instance". Routes begin with `/admin`.
5. Entering requires a recent sign-in. Every route under `/admin/` answers `403` `recent_sign_in_required` when the sign-in is older than one hour, for reading as well as for decisions. The person gives the password again in a dialog and continues in the same place ([section 15.23](#1523-sign-in-again-for-instance-administration)). The hour is fixed by the server and is not a setting. The interface asks only when the server answers so; it keeps no clock of its own.

**Navigation**

| Page | Content |
| --- | --- |
| Health | Components in a table: API, database, storage drivers, cache, edge nodes, background jobs, mail. Each with status, since when, latency or queue depth, and version. Problems first. A "Needs attention" list above |
| Storage | Drivers and their backends: type, endpoint, capacity used and free, object count, status. Credentials are write-only fields. Integrity and garbage-collection jobs with last run and result |
| Edge | Edge nodes: name, region, version, status, last heartbeat, load. Enrolment of a new node shows the exact command with a one-time token |
| Organizations | Every organization: name, owner, projects, storage used against quota, status. Suspend with a reason that members will see. Quota editing. **0.28.** Suspending is built in Moderation, and this page changes what an organization is allowed and counts again, no more. The list, the quotas and the instance's defaults are briefed in [section 15.36](#1536-usage-and-quotas) |
| People | Every account: email, organizations, whether two-step sign-in is on, last sign-in, status. Disable, require password change, grant or remove instance admin. **0.19.** The contract has one part of this: finding one account by its email address and resetting its two-step sign-in. That part is briefed in [section 15.38](#1538-people) and ships alone. The list and the other actions wait for the contract. **0.33.** The contract gains a recovery link for a person who forgot their password or lost their only passkey ([section 15.39](#1539-recovery-link)). **0.28.** The result also says how many organizations the person can create, with an action that changes it ([section 15.36](#1536-usage-and-quotas)). **0.35.** And an action that signs a person out everywhere ([section 15.40](#1540-ending-sessions)) |
| Moderation | Reported and flagged objects, decisions, suspensions, scanners and the policy. [Section 15.19](#1519-moderation). The only page of this scope in the contract today |
| Authentication | Sign-in methods, registration policy, password and session policy, single sign-on providers. Methods and providers are briefed in [section 15.30](#1530-single-sign-on). **0.28.** The registration policy is one line that is read only, with the reason when Parcel keeps registration closed ([section 15.36](#1536-usage-and-quotas)) |
| Mail and notifications | Delivery settings with a "Send test message" that reports the real result |
| Policies | Defaults and limits for every organization: quotas, maximum object size, allowed registry formats, retention. **0.28.** The default quotas are in the server's configuration and are shown on Organizations, not here ([section 15.36](#1536-usage-and-quotas)) |
| Jobs | Background work: type, state, progress, started, duration, with retry for failed ones |
| Audit log | Instance-level events, including every action taken in this scope. **0.37.** Briefed in [section 15.41](#1541-instance-audit-log): the events that belong to no organization, read by an administrator, and each read is an event of its own. It is the last row of the sidebar as built: Moderation, Organizations, People, Authentication, Audit log |
| Updates | Running version of each binary, whether a newer release exists, and its notes |
| Settings | Public address, instance name and logo for public pages, licence and about |

- Health is the landing page. It answers "is it working" before anything else.
- Actions that affect every organization (changing a storage driver, disabling a sign-in method, lowering a limit below current use) confirm with the number of organizations and people affected.
- Suspending an organization or disabling a person takes a reason, which is stored and shown to those affected.
- Nothing in this scope shows the contents of an organization's objects.
- A page of this table appears in the sidebar when it exists. Until Health exists, entering the scope lands on Moderation.
- States: a component whose status cannot be read shows "Unknown" with the error, never "Healthy"; no mail configured; no edge nodes enrolled (the CDN areas of every project then show their not-configured state); update check disabled or unreachable.

### 15.19 Moderation

**Question:** Which reported or flagged objects need a decision from me, and can strangers still reach them? **Template:** List, Detail and Form, in the instance scope.

The decisions behind this area are in [ADR 0007](../adr/0007-content-moderation.md) and in [section 20 of the threat model](../security/threat-model.md#20-illegal-and-harmful-content). Moderation is the first page of the instance scope to be built, so it ships the scope markers of [section 15.18](#1518-instance-administration) with it.

The person here is an administrator of the instance, called by a report or by a scanner. They decide with care, leave a record that another administrator can follow, and must never be shown the material itself. The area reads as a case file: plain facts, a dated trail, no alarm.

**Rules of this area**

1. **Metadata only.** No page in the instance scope shows, previews, embeds, links to or downloads a reported object, and no thumbnail of it appears anywhere. The interface builds no address on the content origin for it. In the layout the object is its tile, chosen from the declared content type.
2. **Outside text stays text.** Object keys, report descriptions, reporters' names, scanner labels, notices, organization names and user agents are set as plain text. They are never parsed as HTML or Markdown, and an address inside them never becomes a link. Line breaks are kept.
3. **No decision is the default.** The case page has no primary button. Its decisions are secondary buttons of equal weight, and emphasis appears only on the confirming button inside a dialog.
4. **Every decision carries a note, and nothing is decided from the queue.** The evidence is in view when the button is pressed.
5. **Severity is an order of work.** It is the `severity` of the case, which the server sets from the category. The interface reads it and never works it out. It is not a judgement about the object.
6. **Quiet rows.** Colour appears only in severity and status labels. A row is never tinted.
7. **Personal data stays on the case page.** The uploader's address and client, and reporters' contact details, appear nowhere else: not in the queue, a toast, an address or a tooltip of another page.
8. **Every decision dialog names the scope.** Above its title it repeats the `shield-security` icon and "Instance administration · storage.acme.dev" in `caption`, so a decision about someone else's organization is never mistaken for one about your own.

**Pages**

| Tab | Route | Template | Count after the label |
| --- | --- | --- | --- |
| Queue | `/admin/moderation` | List | `open_cases` |
| Suspensions | `/admin/moderation/suspensions` | List | `suspended_organizations` |
| Scanners | `/admin/moderation/scanners` | List | None |
| Policy | `/admin/moderation/policy` | Form | None |

- The sidebar item is "Moderation" with the `flag` icon, after People in the list of section 15.18. The number of open cases follows the label as a count ([section 11.7](#117-status-badge-and-tag)).
- The four pages share a tab row directly under the page header. Each tab is a link to its own route. Counts come from `GET /admin/moderation/summary`; a count that has not arrived is absent, never zero.
- A case opens as its own page at `/admin/moderation/cases/:case`, with the breadcrumb "Instance / Moderation / Case 4f9c21d8" and no tab row.
- The way in is "Instance administration" in the account menu and the command palette. Both show it only when `/me` reports `instance_admin`. An old sign-in does not hide them and adds no lock: the dialog of [section 15.23](#1523-sign-in-again-for-instance-administration) appears on entering.
- None of these pages has a create action, so the primary slot at the top right stays empty.

**Words**

The server sets `severity` (`critical`, `high`, `routine`) from the category, as in this table. The interface reads the field and takes only the label, the tone and the icon from the table. The severity label is a status label: bold icon, then the word.

| Category (`category`) | Label | Severity | Tone | Icon |
| --- | --- | --- | --- | --- |
| `child_safety` | Child safety | Critical | `danger` | `danger` |
| `known_hash` | Known hash match | Critical | `danger` | `danger` |
| `malware` | Malware | High | `caution` | `warning` |
| `phishing` | Phishing | High | `caution` | `warning` |
| `illegal` | Illegal content | High | `caution` | `warning` |
| `copyright` | Copyright | Routine | neutral | `minus-circle` |
| `personal_data` | Personal data | Routine | neutral | `minus-circle` |
| `unscannable` | Could not be scanned | Routine | neutral | `minus-circle` |
| `other` | Other | Routine | neutral | `minus-circle` |

- A later report can raise a case. When an object reported as "Other" is reported again for child safety, the case takes that category and moves to the top. A weaker report never lowers it. Each report keeps its own category in the Reports section.
- The API has no filter by severity. To show one severity the interface sends its categories.

| Case (`status`) | Word | Tone | Icon |
| --- | --- | --- | --- |
| `open` | Open | `caution` | `warning` |
| `quarantined` | Quarantined | `danger` | `danger` |
| `removed` | Removed | `danger` | `danger` |
| `dismissed` | Dismissed | neutral | `minus-circle` |

Reach says who can get the object right now. The server returns it with every case as `reach`, from the same function that decides whether to serve the file, so a label and the answer of a link cannot disagree. The interface derives nothing from the file's state, the bucket's visibility, the suspension or the policy. `reach` has three parts, `members`, `public_link` and `signed_links`, and each holds one of five values:

| Value | Meaning | Word for members | Word for the public link | Word for signed links |
| --- | --- | --- | --- | --- |
| `open` | Served | Can download | Works | Work |
| `unchecked` | Served, although no scan has finished | | Served without a scan | Served without a scan |
| `awaiting_scan` | `503` until a scan finishes | | Answers 503 until scanned | Answer 503 until scanned |
| `blocked` | Refused | Blocked | Closed | Closed |
| `none` | A private bucket has no public link | | None | |

- "Closed" names no status code, because a closed link answers `404` for a blocked file and `403` while the operator has turned public sharing off.
- For a suspended organization every part is `blocked`.
- `reach` is null when the object is no longer in its bucket.
- A value without a word in this table is shown as the server wrote it, in mono.
- Copies in browsers and caches are not part of it.

In the queue, reach is one status label. The outside link is `public_link`, or `signed_links` when `public_link` is `none`. The first row that matches:

| Condition | Word | Tone | Icon |
| --- | --- | --- | --- |
| `reach` is null | Not in bucket | neutral | `minus-circle` |
| The outside link and `members` are both `blocked` | Blocked | `danger` | `danger` |
| The outside link is `blocked` | Links closed | `caution` | `warning` |
| The outside link is `awaiting_scan` | Awaiting scan | `info` | `refresh-circle` |
| The outside link is `unchecked` | Served unchecked | `caution` | `warning` |
| `public_link` is `open` | Public | neutral | `global` |
| Otherwise | Private | neutral | `lock` |

Two more marks, neither a status tone:

- **Source.** `scan` and "Scanner", or `message-text` and "Report". Linear icon in `text-secondary`.
- **Legal hold.** `judge` in bold and "On hold", in `text-primary`. A hold is a fact about the evidence, not a severity, so it takes no tone.

The **short reference** of a case is the first eight characters of its id, in `code`: `4f9c21d8`. It names the case in the breadcrumb, in dialogs and in links between pages. Copy always gives the whole id.

**Callouts for the whole area.** One at most, under the tab row of all four pages, the first that applies. It needs the scanner list and the policy; when either has not loaded, no callout is shown.

| Condition | Tone | Text | Action |
| --- | --- | --- | --- |
| `exposure.reasons` holds `hash_scanner_unavailable` | `danger` | A hash scanner is unavailable. Public sharing is closed until it works again. When the reasons also hold `attested`: A hash scanner is unavailable. Signed links are closed until it works again. Public buckets stay open on the attestation. | Open scanners |
| A scanner is `unavailable`, `public_exposure` is `allowed` and `public_without_scan` is `allow` | `danger` | ClamAV is unavailable. Objects are served without a scan. | Open policy |
| A scanner is `unavailable` | `danger` | ClamAV is unavailable. Objects without a scan result answer 503 on public and signed links until it returns. When `exposure` serves neither kind of link: ClamAV is unavailable. Scans wait until it returns. | Open scanners |
| `public_exposure` is `requires_hash_scanner` and `exposure.public_links` is false | `info` with `info-circle` for `hash_scanner_missing`, `caution` for `public_scans_off` | Public sharing is closed. Then the sentence of the first reason, from the table under Public sharing | Open policy |
| Every scanner is `not_configured` or `enrollment_required`, and `exposure.public_links` is true | `caution` | No scanner is configured. Public objects are not checked before they are served. | Open scanners |
| `failing_scans` is above zero | `caution` | 3 scans failed. Parcel tries them again on its own. | Open scanners |

- A callout speaks about serving only when the server says that something is served. `public_without_scan` counts only while `public_exposure` is `allowed`, and an instance that shares nothing is never told that its objects are served unchecked.
- Sharing that is closed because the policy says "Off" gets no callout. It is the setting someone chose, and the Policy page shows it.
- An attestation gets no callout either. It is a standing fact, not a task, and it is written out on the Policy page.

**Queue**

```text
▮ Instance administration · storage.acme.dev                                               Exit admin
Instance / Moderation
Queue 12     Suspensions 1     Scanners     Policy
[Status: Open ▾] [Category ▾] [Legal hold ▾] [Sort: Most severe ▾]   [⌕ Find by reference    ] [↻] [Columns]
──────────────────────────────────────────────────────────────────────────────────────────────────────
Severity     Object                       Category            Source    Reach            State    Hold        Opened
⛔ Critical  ▣ archive/2026/set-04.zip    Known hash match    Scanner   ⛔ Blocked       ⚠ Open   ⚖ On hold   12 min ago
⚠ High      ▣ login/index.html           Phishing            Report    ◎ Public         ⚠ Open               3 h ago
⚠ High      ▣ tools/eicar-sample.zip     Malware             Scanner   ⛔ Blocked       ⚠ Open               1 h ago
− Routine   ▣ images/disk-full.img       Could not be scan…  Scanner   ⚠ Links closed   ⚠ Open               2 d ago
− Routine   ▣ scans/form-0412.pdf        Personal data       Report    ◎ Public         ⚠ Open               1 d ago
──────────────────────────────────────────────────────────────────────────────────────────────────────
12 open · 2 on legal hold                                                                   12 loaded
```

| Column | Content | Shown from |
| --- | --- | --- |
| Severity | Severity label | Phone |
| Object | 20 px tile from the declared type, then the last segment of the key in `code-small` at 600, truncated in the middle. The whole key is in the tooltip, on focus and on copy. Row header | Phone |
| Opened | `opened_at`, relative, with the absolute time in the tooltip | `sm` |
| State | Case status label | `md` |
| Category | Label, plain text | `md` |
| Reach | Reach label | `lg` |
| Hold | Legal hold mark, or empty | `lg` |
| Source | Source mark | `xl` |
| Reports | `report_count`, right aligned, tabular | `2xl` |
| Organization | 20 px tile, name; "Deleted" tag when its slug is null; the status label "Suspended" when it is suspended | `2xl` |

- Severity is the first column, before the name, because it is what the eye sorts by. This is the one table where the name is not first; the Object cell is still the row header.
- There are no checkboxes and no bulk bar, because the API decides one case at a time.
- **Order.** The server returns the most severe cases first, and inside a severity the case that has waited longest. That is the table when nothing else is chosen, so the critical cases are at the top without a filter. The list is paged, so its headers are not sort controls ([section 12.2](#122-behaviour)) and nothing is sorted in the browser.
- **Toolbar.** Four menus at the left. *Status*: Open, Quarantined, Removed, Dismissed, All. It takes one value and Open is the default. *Category*: the nine categories as checkboxes, grouped under Critical, High and Routine. Several can be ticked, and a group heading ticks or clears its categories, which is how one severity is shown. The request repeats `category`. *Legal hold*: Any, On hold, Not on hold. *Sort*, with the `sort` icon: Most severe first, Oldest first, Newest first. They send `sort=severity`, `oldest` and `newest`. At the right: the reference field, Refresh (`refresh-arrow`, quiet) and Columns. Everything lives in the address: `?status=…&category=…&category=…&hold=…&sort=…&organization=…&reference=…`. Active filters show as removable tags with "Clear".
- **A change of order starts the list again from its top.** A cursor belongs to the sort that made it, and the server refuses it with another.
- **Find by reference.** A search field in `code`, 320 px wide, with the `search-normal` icon and the accessible name "Find by reference", which is also its placeholder. It takes the whole reference a reporter quotes, or the whole id of a case, usually pasted. The server matches whole values only, so the short reference is not enough. When the field holds anything else, it says: "Paste the whole reference. It has 36 characters." and sends nothing. A search sets Status to All, because the case a reporter asks about may be closed, and the reference shows as a removable tag. With one result `Enter` opens it. With none: "No case has this reference." and "Clear".
- **Organization filter.** It is set only from a case or a row ("Show this organization's cases") and then shows as a removable tag with the organization's name. Nobody types or pastes an id, and there is no picker until an API lists every organization.
- **Row menu.** Open case, Copy link to case, Copy object key, Show this organization's cases. No decision is in it.
- **Keyboard.** `↑` `↓` move, `Enter` opens the case, `Shift F10` opens the row menu. Returning from a case puts focus back on its row.
- **New cases.** The summary is read again when the window regains focus and every 60 seconds while the page is visible. When `open_cases` has grown, a "3 new cases" control appears above the first row and reads the list again on request, so each new case lands at its place in the order. Rows never move by themselves.
- **Status line.** Left: "12 open · 2 on legal hold", from the summary. Right: the loaded count and whether more exist.
- **Phone.** Severity label, object name and the row menu. The rest is in the row's expansion.

| State | Design |
| --- | --- |
| Loading | Skeleton of the tab row, the toolbar and eight rows |
| No open cases | A 56 px neutral tile with `flag`, "No open cases" in `title-3`, the sentence "Reports and scanner findings appear here.", and a link "Show closed cases" that sets Status to All. No button |
| No results | "No cases match these filters." and "Clear filters" |
| Error | Section 13: what failed, the request id, "Try again". The tab row stays |
| Partial | The summary failed and the list loaded: counts are absent and the status line shows only the loaded count |
| Permission denied | `403` `instance_admin_required`. The page is drawn without the scope bar or any other marker of the instance scope: "Only an administrator of this instance can open Moderation." and a link back to the person's project |
| Sign-in too old | `403` `recent_sign_in_required`. The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration). Loaded rows stay as they are, and the 60 second reading stops while it is open |
| Offline | The caution callout of section 13. Loaded cases stay readable. Refresh is disabled with the reason |
| Not configured | The area's callout about scanners. The queue still lists cases opened by reports |

**Case**

```text
▮ Instance administration · storage.acme.dev                                               Exit admin
Instance / Moderation / Case 4f9c21d8      ‹ ›   [Place legal hold] [Dismiss case] [Confirm quarantine] [⋯]

▣  eicar-sample.zip                                               ⚠ High · Malware     ⚠ Open
   tools/eicar-sample.zip ⧉
   Opened 27 Dec 2026, 14:02 UTC · Scanner · 2 reports
   Metadata only. Parcel never shows or downloads a reported object on this page.

Reach now
▣ downloads            →    Members             →    Public link         →    Signed links
  bucket · Public            ✕ Blocked                ✕ Closed                 ✕ Closed
Copies already in browsers and caches are not affected.
──────────────────────────────────────────────────────────────────┬───────────────────────────────────
Findings                                                       1  │ Case
  Scanner   Label                   Found                         │   Reference      4f9c21d8 ⧉
  ClamAV    Eicar-Test-Signature    27 Dec 2026, 14:02 UTC        │   Opened         27 Dec 2026, 14:02 UTC
                                                                  │   Source         Scanner
Reports                                                        2  │ Object
  27 Dec 2026, 15:10 UTC · Malware · 3f6c1b0e-… ⧉                 │   Key            tools/eicar-sample.zip ⧉
  My antivirus stops this archive when I download it from         │   Bucket         downloads · Public
  the link on the forum.                                          │   Size           68 B
  No contact details. They were not given, or their               │   Declared type  application/zip
  retention time has ended.                                       │   SHA-256        9f2c…e41a ⧉
                                                                  │ Evidence
History                                                           │   Kept           In the bucket
  27 Dec 2026, 15:10 UTC  Abuse report form  Received report      │   Storage key    ab/3f/9c… ⧉
  27 Dec 2026, 14:02 UTC  System             Opened case          │ Uploaded by
                                                                  │   mira · 27 Dec 2026, 13:58 UTC
                                                                  │   203.0.113.24 ⧉
                                                                  │ Organization
                                                                  │   ▣ acme · acme ⧉
```

*Title block*

- A 40 px tile from the declared type. Never a thumbnail.
- The last segment of the key in `title-1`, set in mono. The whole key below it in `code` with a copy button.
- At the right, two status badges: severity with the category ("High · Malware") and the case status. A third, "Legal hold" with `judge`, appears when the case is on hold; it sits on `bg-sunken` with a `border-strong` edge and takes no tone.
- One line of facts in `small`, `text-secondary`: when it was opened, its source and the number of reports.
- A settled case adds its outcome in the same style: "Removed 27 Dec 2026, 16:40 UTC by mira", read from the newest decision in the history and from `resolved_at`.
- The sentence "Metadata only. Parcel never shows or downloads a reported object on this page." is always there, in `small`, `text-secondary`. It is not a callout.

*Callouts*, under the title block, in this order, each at most once:

| Condition | Tone | Text | Action |
| --- | --- | --- | --- |
| Category is `child_safety` or `known_hash` | `caution` | Do not try to open, copy or share this object. Follow your reporting procedure, and place a legal hold when you submit a report. Parcel reports to no authority. | Legal duties, a link to that part of ADR 0007 in the published docs |
| `legal_hold` | `info` | On legal hold since 27 Dec 2026, 16:02 UTC, placed by mira. Parcel keeps the object's bytes until the hold is released, and the case cannot be dismissed. | None |
| `organization.suspended` | `danger` | The organization acme is suspended. Its objects and links are blocked. | Open suspensions |

"Since" and "placed by" come from the newest "Placed legal hold" event in the history. When that event is not among the loaded events, the sentence starts at "Parcel keeps".

*Reach now.* A route line ([section 11.15](#1115-route-line)) with four steps: the bucket with its visibility, then Members, Public link and Signed links. It answers the second half of the page's question before any evidence is read.

- Each of the three steps shows the word for its value in `reach`, from the table under Words. Nothing else decides it: the line does not read the file's state, the suspension or the policy, and it needs no second request.
- In a private bucket `public_link` is `none` and the step reads "None".
- The steps are not links: an administrator has no way into an organization's buckets from here.
- The line carries no status tone. A step that serves (`open`, `unchecked`) is preceded by the `tick` glyph and one that does not (`blocked`, `awaiting_scan`) by the `close` glyph, both in `text-secondary`. "None" has no glyph. In this place "blocked" is not a failure and "works" is not good news, so neither is coloured.
- When `reach` is null, one sentence replaces the line: "This object is not in the bucket."
- The sentence under the line is always shown: "Copies already in browsers and caches are not affected."

*Main column*, three sections separated by 32 px:

- **Findings.** A table: scanner (`clamav` reads "ClamAV", `hash_list` reads "Hash list", an unknown name is shown as it is in mono), label in `code-small`, found as an absolute time. Empty: "No scanner finding. A report opened this case."
- **Reports.** The heading carries `report_count`. When there are more than the 100 the API returns: "Showing the newest 100 of 240." Each report, separated by a hairline:
  - One line: absolute time, category label, and the report's reference, which is its whole id in `code-small` with a copy button. A reporter quotes this reference when they write to the operator.
  - The description as plain text. Above six lines it is clamped, with a "Show whole report" button.
  - Contact: name, and the email address in mono with a copy button. With neither: "No contact details. They were not given, or their retention time has ended."
  - For a copyright report: "Work" and "Signed by".
  - Empty: "No reports. A scanner opened this case."
- **History.** The audit trail of the case as a dated list, newest first, with absolute times and the UTC offset. Each event: time, actor (shape and name as in [section 15.16](#1516-activity)), the action in plain words, and below it the note, and the notice when there was one, each under its own `caption` label ("Note", "Notice to the owner"). An event that disabled accounts adds "Owners' accounts disabled". With 200 events: "Showing the newest 200 events."

| Audit action | Plain words |
| --- | --- |
| `moderation.case_open` | Opened case |
| `moderation.report` | Received report |
| `moderation.dismiss` | Dismissed case |
| `moderation.quarantine` | Quarantined object |
| `moderation.remove` | Removed object |
| `moderation.suspend_owner` | Suspended organization |
| `moderation.place_hold` | Placed legal hold |
| `moderation.release_hold` | Released legal hold |
| `moderation.lift_suspension` | Lifted suspension |
| `moderation.file_changed` | Object changed at its source |

*Facts rail*, 320 px, groups headed in `title-3`. Every value has a copy button. Below `xl` the groups follow Findings in the main column, in the same order.

| Group | Row | From | Notes |
| --- | --- | --- | --- |
| Case | Reference | `id` | Short reference |
| | Opened, Updated, Closed | `opened_at`, `updated_at`, `resolved_at` | Absolute, with UTC. "Closed" is absent while the case is open |
| | Source | `source` | Source mark |
| Object | Key | `key` | In full, wrapping anywhere |
| | Bucket | `file.bucket_name`, `file.visibility` | Plain text and the visibility label. "Bucket deleted" when the visibility is null |
| | Size | `file.size` | Binary units, exact bytes on hover and on copy |
| | Declared type | `file.content_type` | "Declared", because the uploader states it |
| | SHA-256 | `file.checksum_sha256` | In full. Labelled "SHA-256, composite of parts" for a composite checksum, as in [section 15.6](#156-object-details) |
| | Identifiers | `file.id`, `bucket_id`, `file.project_id` | In a closed disclosure, in mono |
| Evidence | Kept | `content`, `retain_until`, `legal_hold` | Words below |
| | Storage key | `storage_key` | Mono. One line under it: "Names the object on the storage backend, for lawful requests." Absent when null |
| Uploaded by | Who, when | `uploaded_by.actor`, `.created_at` | Shape and name, absolute time |
| | Address | `uploaded_by.ip` | Mono. "Not recorded" when null |
| | Client | `uploaded_by.user_agent` | Plain text, truncated at the end, whole on focus |
| Organization | Name, slug | `organization` | 24 px tile, name, slug in mono. Not a link into the organization. "Deleted" tag when the slug is null, status label "Suspended" when suspended. Below: "All cases of this organization", which opens the queue with that filter and Status set to All |

- When `file` is null the Object group holds only the key and one line: "This object did not exist when the report arrived."
- When `uploaded_by` is null the group holds one line: "No upload record."
- When `organization` is null the group holds one line: "The organization is not known."

| `content` | Words in "Kept" |
| --- | --- |
| `in_bucket` | In the bucket. While the case is open, quarantined or on hold, a second line: "If the owner deletes or replaces it, Parcel keeps this version." |
| `retained` | Kept copy. Deleted after 27 Dec 2027. With a hold: "Kept copy. Held until the legal hold is released." |
| `deleted` | Deleted. Parcel holds no copy. |
| `not_found` | Never stored. The report named an object that did not exist. |

*Decisions.* The page header holds them, in this order: "Place legal hold" or "Release legal hold" (`judge`), "Dismiss case" (`shield-tick`), "Quarantine object" (`shield-cross`), and a `3-dots-more` menu with "Remove object" (`trash`) and "Suspend organization" (`slash`) after a separator, in `danger-text`. All are secondary buttons. A decision that cannot apply to the case in its present state is absent.

| Decision | Present when | Dialog asks for | Confirming button |
| --- | --- | --- | --- |
| Dismiss case | Status is `open` or `quarantined` | Note. The short reference, typed, when `content` is `retained` | Primary. Danger solid when `content` is `retained` |
| Quarantine object. Labelled "Confirm quarantine" when `file.state` is already `quarantined` | Status is `open` and `content` is `in_bucket` | Note, notice | Danger solid |
| Remove object | Status is `open` or `quarantined`, and `content` is `in_bucket` or `retained` | Note, notice, the short reference, typed | Danger solid |
| Suspend organization | The organization is known, not deleted and not suspended | Note, notice, whether to disable owners' accounts, the organization's slug, typed | Danger solid |
| Place legal hold | No hold, and `content` is `in_bucket` or `retained` | Note | Primary |
| Release legal hold | The case is on hold | Note, the short reference, typed | Danger solid |

Every dialog is 560 px wide and has the same fields in the same order:

- **Note.** Required, 1 to 2,000 characters, four rows. Help: "Why you decided this. Only administrators of this instance can read it. It goes into the audit log and cannot be changed later."
- **Notice to the owner** (quarantine, remove) or **Notice to members** (suspend). Optional, 1 to 2,000 characters. Help: "Members of the organization see this text. Leave it empty when telling them could harm an investigation."
- **Typed confirmation**, where the table asks for it: "Type 4f9c21d8 to confirm", a field in `code`. The comparison ignores case and surrounding spaces. The confirming button is enabled when it matches, as "Done" is in the token sheet of [section 15.13](#1513-api-credentials).
- A counter appears in a text field from 1,800 characters.
- `Esc` and the scrim close the dialog only while both text fields are empty.

| Decision | Title | Body |
| --- | --- | --- |
| Dismiss case | Dismiss case 4f9c21d8? | Object flagged or quarantined: "The object becomes available again. Members can download it, and its public and signed links work as before." Object not blocked: "The object was not blocked and stays as it is. The case closes." **0.14.** Object changed at its source, flagged or quarantined: "The object changed at its source after the finding. Dismissing closes the case and does not clear the object as it is now. Where the scan policy covers its bucket, it waits for a new scan, and its public and signed links answer 503 until that scan finishes. Elsewhere it is available again, not scanned." Object changed at its source, not blocked: "The object changed at its source after the finding. It was not blocked and stays as it is. The case closes." Kept copy: "The owner already deleted this object. Dismissing ends the keeping of the reported copy, and Parcel deletes it." No object: "The case closes. There is no object to release." |
| Quarantine object | Quarantine object "eicar-sample.zip"? | "Nobody can download, replace, change or delete this object, its owner included. Its public and signed links answer 404. Parcel keeps the bytes. Dismissing the case later releases it." |
| Confirm quarantine | Confirm quarantine of "eicar-sample.zip"? | "A scanner already blocked this object. Confirming closes the review and keeps it blocked." |
| Remove object | Remove object "eicar-sample.zip"? | "The object leaves its bucket and cannot be put back from this interface. Parcel keeps its bytes for 365 days, until 27 Dec 2027, and longer under a legal hold. Then they are deleted." For a kept copy: "The owner already deleted this object. Parcel keeps the reported copy until 27 Dec 2027, and longer under a legal hold." |
| Suspend organization | Suspend organization "acme"? | "No member can open the organization. Its API keys stop working, and its public and signed links are closed. Nothing is deleted. You can lift the suspension under Moderation, Suspensions." |
| Place legal hold | Place a legal hold on case 4f9c21d8? | "Parcel keeps the object's bytes until the hold is released, whatever the retention time says. A case on hold cannot be dismissed." |
| Release legal hold | Release the legal hold on case 4f9c21d8? | "The retention time counts again." Then one of: "The object stays in its bucket." "The kept copy is deleted after 27 Dec 2027." "The kept copy is past its retention time and will be deleted." |

- The number of days and the date in "Remove object" come from the policy's `retention_days`. When the policy cannot be read, the sentence says "for the retention time of the policy" and gives no date.
- An object's name in a title is the last segment of its key, truncated in the middle at 48 characters.
- **0.14. A changed object.** `content_changed` is true when the file of an attached bucket ([section 15.29](#1529-attached-buckets)) changed at its source after the last finding. The finding is then about bytes that are no longer in the bucket, so a dismissal cannot say that the object is clean, and the server does not mark it so. The body says both things that can follow, because the scan policy decides when the decision runs and the dialog works out nothing. The result names the one that happened, from the case the server returns: "The object awaits a new scan." or "The object is available again, not scanned." The other decisions keep their bodies. The value arrives with attached buckets.
- **0.10** A case whose file is `attached` has neither "Remove object" nor "Place legal hold": Parcel does not store that file, and the server answers both with `409` `file_not_stored_here`. The case says why, in the words of [section 15.29](#1529-attached-buckets).
- "Suspend organization" has one checkbox, "Also disable the accounts of its owners". Help: "They cannot sign in to any organization until the suspension is lifted. Administrators of this instance are not disabled. When a disabled owner gives the right password, the sign-in screen says that the account is disabled and shows the notice to members."
- Pressing "Dismiss case" on a case that is on legal hold opens a dialog with no confirming button: the title is "Case 4f9c21d8 is on legal hold" and the body is "Release the legal hold before you dismiss this case."
- **Result.** Once a decision has run, the result replaces the question, as in [section 11.4](#114-dialog-and-sheet): a title in the past tense ("Object quarantined", "Case dismissed", "Legal hold placed"), one or two facts read from the case the server returned, and "Close". After a decision that settles the case (dismiss, quarantine, remove), "Next open case" is the focused button; when no open case is left it reads "Back to queue". No toast is shown.
- **Decided on the case as it is.** Two administrators can work at the same time, and a page can be old. So every decision names the version of the case it was made on, and the server refuses it when that version is not the current one.
  - Pressing a decision reads the case again, and the button is pending until it has. The dialog is built from that answer: its title, its body and its confirming button. It does not change by itself while it is open.
  - When that answer is not the case the page showed, the page behind takes it, and the dialog opens with a `caution` callout above its buttons: "This case changed since this page loaded it.", then the lines of "What is different" below. The callout has no button and the confirming button is enabled, because nothing was sent and the dialog already asks about the case as it is. It never says "Not saved."
  - When the decision is no longer present for that answer, a dialog with no confirming button opens instead, as for a dismissal under a legal hold. Its title is "Case 4f9c21d8 changed". Its body holds the lines of "What is different" below and the sentence "Dismiss case no longer applies.", with the decision's own label. It offers "Close" alone.
  - The request carries `expected_updated_at`: the `updated_at` of the case the dialog was built from, as the server wrote it. It is precise to the microsecond and is never formatted or parsed on the way.
  - The request carries an `Idempotency-Key`. The key belongs to one answer of one dialog: the same decision, note, notice, checkbox and `expected_updated_at`. While none of them changes, a second press sends the same key, and the server applies the decision once at most. A change of any of them makes a new key.
  - An answer `200` with `Idempotency-Replayed: true` says that the decision was applied the first time. It is a success and reads like one: the result, from the case the server returned, which is the case as it is now.
- **Refusals.** The dialog stays open, keeps the note, and says what the server answered. A `409` is a `caution` callout above the buttons, because the server answered correctly and nothing failed. A request that got no answer, or an error of the server, is `danger`, as in section 13:

| Answer | Text | Offer |
| --- | --- | --- |
| `409` `case_changed` | "Not saved. This case changed while this dialog was open." Then the lines of "What is different" below | Review decision again |
| `409` `case_settled` | Another administrator already closed this case. | Reload case |
| `409` `case_on_hold` | This case is on legal hold. | Reload case |
| `409` `case_not_on_hold` | This case has no legal hold. | Reload case |
| `409` `object_gone` | The object is no longer in the bucket, and Parcel holds no copy. | Reload case |
| `409` `no_owner` | The organization of this case no longer exists. | Reload case |
| `409` `already_suspended` | This organization is already suspended. | Open suspensions |
| `422` | The field's own error, beside the field | |
| `401` | The sign-in dialog of section 13. The note and the notice are kept | |
| `403` `recent_sign_in_required` | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration), over this one. The note, the notice and the typed confirmation are kept. After the sign-in the decision is not sent again by itself: the person presses the confirming button | |
| `409` `idempotency_in_progress` | Never shown. The first request with this key is still running, so the interface sends the same request again with the same key, and the confirming button stays pending. After 30 seconds without another answer it is the next row | |
| No response | "Parcel got no answer. The decision may have been saved." The interface sends nothing again by itself. The confirming button stays, and pressing it sends the same decision with the same key, so a decision that was saved is not made twice: the server answers with the case as it is now, and the result is shown. "Reload case" closes the dialog and reads the case | Reload case |

*After `case_changed`.* The answer holds the case as it is now, in `current_case`.

1. The page behind the dialog takes `current_case` at once. Nothing is read a second time.
2. The note, the notice and the checkbox are kept. The typed confirmation is emptied, because it confirmed a case that has changed.
3. The callout stands above the buttons and stays until the decision has run or the dialog closes. It is announced at once.
4. The confirming button is disabled until "Review decision again" in the callout is pressed. Then the title, the body and the confirming button are those of the decision for the case as it is now, so "Quarantine object" can become "Confirm quarantine". The callout keeps its lines and loses its button, and the confirming button sends the `updated_at` of `current_case` with a new key.
5. When the decision is no longer present for `current_case`, the callout ends "Dismiss case no longer applies.", with the decision's own label, in place of "Review decision again". The note stays in its field, read only, so that it can be copied, and the dialog offers "Close" alone.

*What is different.* The lines compare the case the dialog was built from with the case as it is now. Every line that applies is shown, in this order, as plain text in `small`. They say what changed and not only what is: a person who decides must not have to remember what the page said before.

| Difference | Line |
| --- | --- |
| `category` | "Category is now Child safety." When the severity differs too: "Category is now Child safety, and severity is now Critical." |
| `status` | "Status is now Quarantined." |
| `report_count` is higher | "1 new report." or "2 new reports." |
| `findings` holds more | "1 new finding." or "2 new findings." |
| `legal_hold` | "A legal hold was placed." or "The legal hold was released." |
| `organization.suspended` | "The organization was suspended." or "The suspension of the organization was lifted." |
| **0.14.** `content_changed` became true | "The object changed at its source after the finding." |
| `content` | `retained`: "The object left its bucket. Parcel keeps a copy." `deleted`: "The object was deleted. Parcel holds no copy." |
| None of these | "Nothing that this page shows reads differently." |

- The lines name no person. Who decided is in the History of the page behind the dialog.
- A report's text is not repeated in the callout. A person who wants to read a new report first cancels, reads it on the page behind the dialog and opens the decision again.

*Moving between cases.* `‹` and `›` in the page header go to the previous and the next case of the queue the person came from, in its order and with its filters, which travel in the case's address. `k` and `j` do the same. Opened from a link, they walk the open cases. Both controls name their shortcut in the tooltip and are disabled at either end. No decision has a shortcut.

*Phone.* The decisions collapse into one "Decide" button fixed above the safe area. It opens a sheet that lists the decisions present, each with the first sentence of its dialog's body. The facts groups stack under the title block.

| State | Design |
| --- | --- |
| Loading | Skeleton of the title block, the reach line, two sections and the rail |
| Not found | `404`: "This case does not exist." and a link to the queue |
| Error | Section 13, in place of the content |
| Permission denied | As the queue |
| Offline | The caution callout. The case stays readable and the decisions are disabled with the reason |
| Stale | The case changed since the page loaded it. Found when a decision is pressed: the dialog opens on the case as it is now and says what is different. Found when a decision is sent: `409` `case_changed`, in the refusals table above |
| No answer | A decision was sent and no answer came. The dialog says that it may have been saved, and the same decision can be sent again without being made twice |

**Suspensions**

A table of `GET /admin/moderation/suspensions`, newest first:

| Column | Content |
| --- | --- |
| Organization | 24 px tile, name at 600, slug in mono |
| Suspended | `created_at`, absolute |
| Case | The short reference, a link to the case |
| Owners disabled | The number of `disabled_accounts`, right aligned |
| Notice | What members see, plain text, truncated at the end. "None" when null |
| Reason | The administrator's note, plain text, truncated at the end |

- `Enter` opens the case, whose history holds the note and the notice in full.
- The row's one action is "Lift suspension". Its confirmation is titled `Lift the suspension of "acme"?` and says: "Members can open the organization again, its API keys and links work, and the 2 accounts this suspension disabled can sign in, unless another suspension still disables them." The confirming button is the primary "Lift suspension". Nothing is typed and there is no note, because the API takes none.
- **Lifted from the row as it is.** The request carries `expected_created_at`, the `created_at` of the row as the server wrote it, and an `Idempotency-Key` that stays the same while the dialog is open. The tones are those of the decisions: `caution` for a `409`, `danger` for a request that failed.
- Empty: one line, "No organization is suspended." Other states follow section 13.

| Answer to "Lift suspension" | Text | Offer |
| --- | --- | --- |
| `409` `suspension_changed` | "Not lifted. This organization was suspended again after this list was loaded." Then one line from `current_suspension`: "The suspension now in force began 27 Dec 2026, 14:43 UTC, from case 4f9c21d8." The reference is in `code`. The confirming button is absent, because the row this dialog was opened from is gone: "Reload suspensions" closes the dialog and reads the list, and the new suspension is lifted from its own row, with its notice and its reason in view | Reload suspensions |
| `404` | "This suspension was already lifted." The confirming button is absent | Reload suspensions |
| `409` `idempotency_in_progress` | Never shown, as for a decision | |
| No response | "Parcel got no answer. The suspension may have been lifted." The confirming button stays and sends the same request with the same key | Reload suspensions |
| `401`, `403` `recent_sign_in_required` | As for a decision. Nothing is sent again by itself | |

**Scanners**

```text
Awaiting scan  140      Failing scans  3      Quarantined objects  31             Checked 14:02  [Check again]

Scanner                          Finds                                       Status             Detail
ClamAV                           Malware                                     ✓ Ready            ClamAV 1.5.5/27500
SHA-256 hash list                Identical copies of files on your list      − Not configured   Set PARCEL_HASH_LIST_FILE to match…
PhotoDNA                         Altered copies of known images              − Not in Parcel    Microsoft approves each operator…  Provider's page
Cloudflare CSAM Scanning Tool    Files served through Cloudflare's cache     − Not in Parcel    The operator turns this on in…     Provider's page
```

- **Figures.** Three inline figures from the summary, in the form of [section 15.4](#154-project-overview): `waiting_for_scan`, `failing_scans`, `quarantined_objects`. "Failing scans" carries the `warning` icon when it is above zero. A figure that has not loaded shows an en dash.
- **Table.** One row for each scanner the API returns, in its order. "Detail" is the server's `detail`, as plain text. A `url` becomes the link "Provider's page", which opens in a new tab.
- **Check again** (`refresh-arrow`, secondary) reads the list again and shows the time of the last check.

| `status` | Word | Tone | Icon |
| --- | --- | --- | --- |
| `ready` | Ready | `success` | `tick-circle` |
| `unavailable` | Unavailable | `danger` | `danger` |
| `not_configured` | Not configured | neutral | `minus-circle` |
| `enrollment_required` | Not in Parcel | neutral | `minus-circle` |

"Not in Parcel" is deliberate. It does not say "Needs enrollment", because enrolling with the provider would not make Parcel scan with it: there is no client. The interface never suggests a scanner it does not have.

Under the table, a section "What these scanners do not find", three lines of `small` text and a link to ADR 0007 in the published docs. The lines are taken from the ADR and change with it:

- The hash list finds identical files only. A resized or re-saved copy of a known image is not found.
- ClamAV reports a zip as clean when it holds one file above the scan limit, and nothing can look inside an encrypted archive.
- "Nothing found" means that nothing was found. It does not mean that an object is safe.

States: loading (skeleton of the figures and four rows); error (section 13); a scanner that cannot be reached is a row with "Unavailable" and its detail, not a page error; offline (the callout, and Check again disabled).

**Policy**

```text
Policy
Last changed 26 Dec 2026, 09:14 UTC

Public sharing
  Public buckets               ✕ Closed
  Signed links                 ✕ Closed
  Why                          No scanner compares files with known hashes. ClamAV does not count.

  ( ) Off
      Nothing leaves this instance without a sign-in.
  (•) After a hash check
      A file is shared only after a scanner has compared it with known hashes.
  ( ) Without a hash check                                                          🔒 Locked
      Files are shared as the settings below say.
  🔒 Locked by the server's configuration. PARCEL_PUBLIC_EXPOSURE is requires_hash_scanner:
     that is the loosest value this instance allows. This page can only choose something stricter.

  Attestation                  None                                         [ Give attestation ]
                               Your statement that Cloudflare's CSAM Scanning Tool checks this
                               instance's public files. It opens public buckets only.

What is scanned
  ☑ Public objects, and objects behind signed links
    Checked before anyone outside the organization can get them.
  ☐ Private objects
    Every object, including those nobody shared. Tell your users before you turn this on.

Without a result
  While an object has no scan result       (•) Keep its links closed     ( ) Serve it unchecked
  When malware is found                    (•) Quarantine                ( ) Flag for review
  When an object is too large to scan      (•) Flag for review           ( ) Allow
  A match in the hash list always quarantines. No setting changes that.

Uploads
  Allowed types     [ image/* ✕ ] [ application/pdf ✕ ]   [ Add a type…        ] [Add]
  Blocked types     [ application/x-msdownload ✕ ]        [ Add a type…        ] [Add]
  Largest object    [ 5      ] [ GiB ▾ ]   ☐ No limit       5,368,709,120 bytes
  A type check stops mistakes and simple abuse. It does not stop a disguised file.

Retention
  Keep removed objects and reporters' contact details for   [ 365 ] days

──────────────────────────────────────────────────────────────────────────
2 unsaved changes                                   Discard   [ Review changes ]
```

One column of at most 720 px, five groups separated by 32 px. Public sharing is the first, because it decides whether the four below it have anything to act on. Its parts are under "Public sharing" at the end of this brief.

| Group | Control | Field | Options, in order, and the help under each |
| --- | --- | --- | --- |
| Public sharing | Radio, stacked | `public_exposure` | `disabled`: "Off", help "Nothing leaves this instance without a sign-in. Members keep working with their files and their previews, and signed upload links keep working." `requires_hash_scanner`: "After a hash check", help "A file is shared only after a scanner has compared it with known hashes. ClamAV does not count, because it looks for malware." `allowed`: "Without a hash check", help "Files are shared as the settings below say." |
| What is scanned | Checkbox | `scan_public` | "Public objects, and objects behind signed links". Help: "Checked before anyone outside the organization can get them." |
| | Checkbox | `scan_private` | "Private objects". Help: "Every object, including those nobody shared. Tell your users before you turn this on." |
| Without a result | Radio | `public_without_scan` | `block`: "Keep its links closed", help "Public and signed links answer 503 until the object is scanned, also during a scanner outage." `allow`: "Serve it unchecked", help "Anyone with a link gets the object before it is scanned. Meant for the time a large backlog is being scanned." |
| | Radio | `malware_action` | `quarantine`: "Quarantine", help "Nobody can download, replace or delete the object." `flag`: "Flag for review", help "Its links are closed until an administrator decides. Members can still download it." |
| | Radio | `oversize_action` | `flag`: "Flag for review", same help as above. `allow`: "Allow", help "Counts as scanned with nothing found." |
| Uploads | Type list | `allowed_content_types` | Help: "When this list is not empty, an upload must declare one of these types." |
| | Type list | `blocked_content_types` | Help: "Refused when the declared type matches, or when the first 512 bytes look like this type." |
| | Size | `max_object_bytes` | Help: "For every upload on this instance." |
| Retention | Number, in days | `retention_days` | 1 to 3,650. Help: "Counts from the removal or the decision. A legal hold keeps bytes longer." |

- **Checkboxes, not switches.** A switch applies at once ([section 11.2](#112-fields)). Nothing on this page applies before it has been reviewed.
- **No scanner.** When every scanner is `not_configured` or `enrollment_required`, both checkboxes are disabled and one line stands beside them: "Needs a scanner. None is configured." with a link to Scanners. If the server still answers `409` `no_scanner_configured`, the same line appears as the group's error.
- **Type list.** A text field in `code` with an "Add" button, and the entries as removable tags in mono. An entry is a lowercase media type such as `image/png` or `image/*`. Pasting several, separated by commas, spaces or line breaks, adds them all. A wrong entry stays in the field with the error "Use a media type such as image/png or image/*." A repeated entry is ignored. A list holds at most 200; at the limit the field says so. An empty allowed list reads "Any type" in `text-secondary`. A type that is in both lists gets a caution line: "image/png is in both lists. Blocked wins."
- **Largest object.** A number field, a unit select (bytes, KiB, MiB, GiB, TiB) and a "No limit" checkbox, which sends null. The exact byte count is shown beside it. On load the unit is the largest in which the value is a whole number.
- **Saving.** A bar at the foot of the column appears with the first change: the count of unsaved changes, "Discard" and "Review changes". Leaving the page with unsaved changes asks first.
- **Review.** "Review changes" sends the fields this person changed, and the `expected_updated_at` of the policy this page loaded, to the dry run, `POST /admin/moderation/policy/dry-run`, which saves nothing, queues nothing and writes nothing to the audit log. The button is pending until it answers. Then a dialog opens, titled "Change the moderation policy?". It lists each changed setting as its name, the old value, the new value and the consequence from the table below. Under the list stands what the dry run reports for sharing, as "Sharing after this change" below says. The save sends the same fields, and only those.
- **A dry run that is refused opens no dialog.** It takes the same body as the save and gives the same errors, so a wrong value is found before the review: `422` beside its field, every other refusal in the save bar above its buttons, in the words of "Refusals" below. A dry run that fails is not a refusal. The review opens without its numbers and the change can still be saved, so that turning sharing off never waits for a count.
- **A change that weakens protection** is marked with the `warning` icon and the word "Weaker" before its consequence.
- **A review that closes links which work now** is marked with the `warning` icon and the words "Closes links", once, in the heading of "Sharing after this change". The mark belongs to the review and not to one setting, because the dry run answers for the whole change. It is not weaker, and it is never called so: closing is the safe direction, and it still stops every organization's public addresses at once. The server decides it: the mark stands when the dry run reports a stricter state for public buckets or for signed links, or one file or more that closes. On an instance that already shares nothing the dry run reports no difference, and there is no mark.
- When a change is marked "Weaker" or the review is marked "Closes links", the confirming button is "Save policy" in danger solid; otherwise it is the primary "Save policy". Nothing is typed, because every setting can be set back. That holds for closing too: the way to stop sharing is never slower than the way to open it.
- After saving: the toast "Policy saved", and "Last changed" takes the server's `updated_at`. A save whose review held "Sharing after this change" shows a result in the dialog and no toast, as "Public sharing" below says.

The table gives the rule of each setting, and a consequence that depends on public sharing is chosen by the value of `public_exposure` in the form, the unsaved one included. What a rule opens and closes on this instance, with its scanners, its attestation and its buckets, is never worked out from the table. The dry run says it.

| Change | Consequence shown in the review | Mark |
| --- | --- | --- |
| `public_exposure` to `disabled` | Nothing leaves this instance without a sign-in. Public buckets and signed download links answer 403 with the next request, also links that were already sent. Members keep their previews. | |
| `public_exposure` from `allowed` to `requires_hash_scanner` | Only files that a hash scanner has checked are shared. Every other file in a public bucket is queued and closed until it is checked. | |
| `public_exposure` from `disabled` to `requires_hash_scanner` | Files that a hash scanner has checked are shared again. The same public buckets and the links that have not expired work as before. | Weaker |
| `public_exposure` to `allowed` | Files are shared without a comparison with known hashes. The setting for objects without a scan result counts again. | Weaker |
| `scan_public` on | Every object in a public bucket is queued. Until an object is scanned, its public and signed links answer 503. Serving unchecked until the queue is empty is possible only with public sharing set to "Without a hash check". | |
| `scan_public` off, public sharing "Without a hash check" | New public objects are served without a scan. | Weaker |
| `scan_public` off, public sharing "Off" | Objects in public buckets are no longer scanned. Nothing is served while public sharing is off. | Weaker |
| `scan_public` off, public sharing "After a hash check" | Public objects are no longer scanned, so nothing is compared with known hashes and no file passes the hash check. When the dry run reports the attestation as `in_effect` after the change, one more sentence: "The attestation keeps public buckets open, and their files are then served without any scan." | Weaker |
| `scan_private` on | Every object is queued for a scan, including those nobody shared. | |
| `scan_private` off | Private objects are no longer scanned. | Weaker |
| `public_without_scan` to `allow` | Objects without a scan result are served to anyone with a link, also during a scanner outage. With public sharing "After a hash check" or "Off", one more sentence: "No effect until public sharing is set to Without a hash check." | Weaker |
| `public_without_scan` to `block` | Objects without a scan result answer 503 on public and signed links. | |
| `malware_action` to `flag` | Members can still download an object in which malware was found. | Weaker |
| `malware_action` to `quarantine` | Nobody can download an object in which malware was found. | |
| `oversize_action` to `allow` | Objects too large or too deeply nested for the scanner count as scanned with nothing found. | Weaker |
| `oversize_action` to `flag` | Objects too large for the scanner wait for an administrator. | |
| A type list or the largest object | Applies to new uploads. Objects already stored are not checked again. | Weaker when a blocked type is taken away, an allowed list is emptied, or the size limit is raised or removed |
| `retention_days` | Applies to objects removed from now on; copies already kept keep their date. Reporters' contact details follow the new value at once. | Weaker when lowered |

States: loading (skeleton of the five groups); error (section 13); checking (the dry run is out: "Review changes" is pending and the form is read only); saving (the confirming button is pending, the form is read only); `422` (each error beside its field, the dialog closed or never opened); offline (controls disabled with the reason, unsaved changes kept). Those of public sharing and of the review are in the table "States of the group" below.

**Public sharing**

`public_exposure` decides whether any file leaves the instance without a sign-in, so it stands above every other setting of the policy. An administrator reads three things in this group, in this order: what the instance serves right now and why, what can be chosen, and what the server's configuration has locked. The decisions behind it are in [ADR 0007](../adr/0007-content-moderation.md#public-exposure).

*Sharing now.* A facts list of three rows at the top of the group, read from `exposure`. The interface works none of it out, not from the setting, the scanners or the attestation.

| Row | From | Words |
| --- | --- | --- |
| Public buckets | `exposure.public_links`, and the summary | "Open" or "Closed". Then, in `text-secondary`, how many buckets the setting governs: "14 buckets of 6 organizations are set to public." |
| Signed links | `exposure.signed_links` | "Open" or "Closed" |
| Why | `exposure.reasons`, in the server's order | One sentence for each reason, from the table below |

- The numbers are `public_buckets` and `public_bucket_organizations` of `GET /admin/moderation/summary`. They count buckets set to public whether or not sharing is open, without those of suspended organizations. A number that has not arrived is absent, never zero; with no public bucket the sentence is "No bucket is set to public."
- Previews have no row. They are for signed-in members, no value of this setting closes them, and the help under "Off" says that members keep working.
- "Open" is preceded by the `tick` glyph and "Closed" by the `close` glyph, both in `text-secondary`, as in "Reach now" of a case. Neither is a status and neither takes a tone: closed is not a failure here, and open is not good news. When closed sharing needs someone, the area's callout says so.
- The rows show the saved policy. They do not follow an unsaved choice in the form.

| `code` | Sentence |
| --- | --- |
| `allowed_by_policy` | Files are shared without a check against known hashes. |
| `disabled_by_policy` | Public sharing is off. |
| `hash_scanner_ready` | Every file is compared with known hashes before it is shared. |
| `hash_scanner_missing` | No scanner compares files with known hashes. ClamAV does not count. |
| `public_scans_off` | A hash scanner is configured, but public objects are not scanned, so nothing is compared. |
| `hash_scanner_unavailable` | A hash scanner does not work. Then the server's `detail`, as plain text in `code-small` |
| `attested` | Public buckets are open on an attestation, which Parcel cannot verify. Signed links stay closed. |

A code that is not in this table shows the server's `detail` as plain text.

*The setting.* Three radio options, stacked, the strictest first, each with its help under the label. Their three names are the words for the values everywhere: in the review, in consequences and in sentences.

- While the form's value is "After a hash check" or "Off", the row "While an object has no scan result" keeps its control and gains one line in `caption`. Under "After a hash check": "No effect now. This setting counts only while public sharing is set to Without a hash check." Under "Off": "No effect now. Public sharing is off." The value can still be changed, because it counts again under "Without a hash check".
- That line is true with and without an attestation. `public_without_scan` set to `allow` counts only while `public_exposure` is `allowed`, and an attestation never makes it count: under an attestation a public file still waits for its malware scan.
- While the form's value is "After a hash check", the checkbox for public objects gains the line: "Public sharing needs this. With it off, nothing is compared with known hashes." While `exposure.reasons` hold `attested`, a second line follows, marked with the `warning` icon and the word "Weaker": "An attestation is in effect. With this off, files in public buckets are served without any scan."
- Turning the scan of public objects off is never harmless under "After a hash check". Without an attestation it closes public sharing. With one in effect it does the opposite: public buckets stay open and nothing is scanned at all. Which of the two happens on this instance is the dry run's answer, in "Sharing after this change"

*The limit from the configuration.* `public_exposure_limit` is the value of `PARCEL_PUBLIC_EXPOSURE` in the server's environment. It is the loosest value this instance allows. The page can choose that value or a stricter one, and the API refuses a looser one.

| `public_exposure_limit` | Locked options | Line under the options |
| --- | --- | --- |
| null | None | "No limit is set. To lock a value against this page, set `PARCEL_PUBLIC_EXPOSURE` in the server's configuration." |
| `allowed` | None | "`PARCEL_PUBLIC_EXPOSURE` is `allowed`, so nothing is locked." |
| `requires_hash_scanner` | Without a hash check | The lock line |
| `disabled` | After a hash check, Without a hash check | "Locked by the server's configuration. `PARCEL_PUBLIC_EXPOSURE` is `disabled`, so public sharing cannot be turned on from this page. To change that, change the variable and restart Parcel." |

- **A locked option stays in the list**, so that an administrator sees what exists and why it cannot be chosen. Its radio is disabled. Its label and help stay readable in `text-secondary`, and at the right of the label stand the `lock` icon and the word "Locked" in `caption`.
- **The lock line** stands once under the options, with the `lock` icon, in `small`: "Locked by the server's configuration. `PARCEL_PUBLIC_EXPOSURE` is `requires_hash_scanner`: that is the loosest value this instance allows. This page can only choose something stricter. To loosen it, change the variable and restart Parcel." The variable and its value are in `code`.
- A lock is not a status and takes no tone. Nothing went wrong.
- The two lines for a limit that locks nothing are in `caption`, `text-secondary`, without an icon.
- With `disabled` as the limit only "Off" can be chosen, and it is chosen. The group is then a statement and not a choice.

*Review.* Public sharing is saved like every other setting: the save bar, "Review changes", and the dialog with the old value, the new value, the consequence and the mark from the table above. A looser value is "Weaker".

*Sharing after this change.* The block that was "What closes" in version 0.5. It has a new name because the dry run reports what opens as well. It follows the list of changes, and every state and number in it is the answer of the dry run. The interface works none of it out, not from the settings, the scanners, the attestation or `exposure`, and it speaks in no conditions: no "unless" and no "if a scanner works".

```text
Sharing after this change                                             ⚠ Closes links
  Public buckets           ✓ Open  →  ✕ Closed
                           14 public buckets of 6 organizations. 1,204 files close.
  Signed download links    ✓ Open  →  ✕ Closed
                           Parcel keeps no list of signed links, so there is no number.
  Keeps working            Reading, uploads and downloads in the app and with API keys.
                           Previews in the app. Signed upload links.

  Closed links answer 403 with the next request, also links that were already sent.
  Buckets keep their setting: when sharing opens again, the same buckets and the
  links that have not expired work as before.
  Copies already in browsers and caches are not affected.

  Checked 14:02 UTC                                                    [ Check again ]
```

| Row | From | Words |
| --- | --- | --- |
| Public buckets | `public_buckets` | The state before, an arrow and the state after. When both are the same: that state and "No change". Under it, in `small`, the numbers from the second table below |
| Signed download links | `signed_links` | The states in the same form. Under them, always: "Parcel keeps no list of signed links, so there is no number." |
| Attestation | `attestation` | Only when `before` or `after` is not `none`: the effect before, an arrow and the effect after, or one effect and "No change" |
| Previews for members | `previews` | Only when `after` is not `open`, which no policy produces today: the states in the same form, so that a later server is not contradicted |
| Keeps working | | "Reading, uploads and downloads in the app and with API keys. Signed upload links." While `previews.after` is `open`, "Previews in the app." stands between the two sentences |

| Value | Word | Glyph | Meaning |
| --- | --- | --- | --- |
| `open` | Open | `tick` | A file is served without waiting for a check |
| `after_check` | Open after a check | `tick` | A file is served only after it has passed its check. Until then its link answers 503 |
| `closed` | Closed | `close` | Nothing is served. A link answers 403 |
| `none` | None | | Nobody attested |
| `no_effect` | No effect | | There is an attestation, and it decides nothing |
| `in_effect` | In effect | | Public buckets are open because of the attestation |

- "Open after a check" is not the name of a setting. The check is whichever one the policy asks for, a hash check or a malware scan, and the word says only that a file waits for it.
- The glyphs are those of "Sharing now", in `text-secondary`, and neither state is a status. The arrow is `arrow-right3` from the registry, in `text-secondary`, and it is decoration; a screen reader hears "Open, then Closed".
- A value that is in neither table is shown as the server wrote it, in mono.

| Numbers under "Public buckets" | Sentence |
| --- | --- |
| `buckets` is zero | "No bucket is set to public." Nothing follows |
| Otherwise, first | "14 public buckets of 6 organizations." from `buckets` and `organizations`. They are the buckets set to public, without those of suspended organizations |
| `files_closing` above zero and `after` is `after_check` | "1,204 files close until each has passed its check." |
| `files_closing` above zero otherwise | "1,204 files close." |
| `files_opening` above zero | "320 files open." |
| Both are zero | "No file opens or closes." |

- One of something is written as one: "1 public bucket of 1 organization", "1 file closes".
- **Every number comes from the server.** The interface never estimates one, and it cannot count: an administrator of the instance has no list of the organizations' buckets. A file counts as closing when it is served now and would not be, and as opening when it is not served now and would be.
- **When the block is shown.** When the dry run reports a difference: a part whose `before` and `after` differ, or a file that opens or closes. A change of public sharing, of the scan of public objects or of "While an object has no scan result" that makes no difference gets one line in its place: "Sharing does not change. Nothing opens and nothing closes." A review of other settings alone has neither.
- **Lines under the rows**, in `small`. When a part moves to `closed`: "Closed links answer 403 with the next request, also links that were already sent. Buckets keep their setting: when sharing opens again, the same buckets and the links that have not expired work as before." When the review is marked "Closes links": "Copies already in browsers and caches are not affected." When the saved value is `allowed`, one more: "Purge the CDN in front of Parcel after you save. It may hold public files for as long as their owners set."

*A snapshot, and its time.* The dry run describes one moment. A bucket, a scan result or the policy that changes before the save changes the outcome, so the review says how old its answer is and offers a new one.

- The last line of the block, in `caption` and `text-secondary`: "Checked 14:02 UTC". The contract carries no time, so it is the moment the answer arrived. From one minute on its age follows: "Checked 14:02 UTC, 3 min ago". It takes no tone; an old answer is not an error.
- At the right of that line, "Check again" (`refresh-arrow`, secondary), the control of the Scanners page. It sends the same dry run again. Meanwhile it is pending and the rows stay. The answer replaces the rows and the time, and is announced once: "Checked again. No change." or "Checked again. The numbers changed."
- The interface never runs the dry run by itself while the dialog is being read. Numbers do not move under a decision.
- **Saving checks once more.** "Save policy" sends the dry run again and then the change, and stays pending for both. Both carry the `expected_updated_at` of the policy the review describes. The change is sent only when the dry run holds the same states as the review. Numbers alone may differ, because they were a snapshot and said so.
- When a state differs, nothing is saved. The rows take the new answer, and a `caution` callout stands above the list: "Not saved. Sharing changed while this review was open. Read it again, then save." "Save policy" is offered again.
- A dry run that fails does not hold a save back. "Refusals" below says what the dialog offers then.
- Each account may ask 10 times in a row and then once every two seconds. A person who reads does not reach that; the answer `429` is in "Refusals" below.

*Changed since the page was opened.* The dry run and the save both name the policy they were made on, in `expected_updated_at`: the `updated_at` this page loaded, as the server wrote it. When the policy was saved in between, or the server started with other scanners, the server answers `409` `policy_changed` to either of them, saves nothing, and sends the policy as it is now in `current_policy`. The review then describes a policy this person has not seen, so it is rebuilt before anything can be saved:

1. The page takes `current_policy` and compares it with the policy it loaded. It reads nothing a second time.
2. Each setting whose saved value changed is listed apart, under "Changed since you opened this page": its name, the value this page loaded and the value saved now. Where this person changed the same setting to another value, the line ends: "Your change is not sent." Where this person chose the value that is saved now, it ends: "The same as your change."
3. The dry run is sent again without those settings and with the `updated_at` of `current_policy`, so the block describes what a save would do now.
4. A `caution` callout stands above the list: "The policy was changed at 09:31 UTC, after you opened this page. This review uses the policy as it is now." When "Save policy" found it, the callout begins "Not saved."
5. When none of this person's changes is left, the dialog says "Nothing is left to save." and offers "Close" alone.

- The same answer can come to the first dry run, to "Check again", to the dry run before a save and to the save itself. Each is treated in the same way.
- **The save is conditional.** A policy that is saved in the instant between the last dry run and the save is caught as well: the server compares the version in the transaction that makes the change, and of two saves made on one version one counts. No change of this page can overwrite a policy that this person has not seen.
- That holds for a stricter value too. A person who has to close sharing at once and meets `policy_changed` reads the rebuilt review and presses "Save policy" again. The dialog never sends a second save by itself, and it never drops the check to be faster.
- When the policy changes a second time while the review is being rebuilt, the dialog stops: "The policy changed again." with "Reload policy", and nothing is saved.
- The interface names nobody. The policy says when it was saved and not by whom.
- After the dialog closes, the form holds the saved values, with this person's remaining changes on top. A change that was not sent has to be chosen again, with the new value in view.
- The save carries an `Idempotency-Key`, which stays the same while the review holds the same changes on the same version. An answer `200` with `Idempotency-Replayed: true` says that the change was saved the first time. It reads as a save: "Policy saved", from the policy the server returned, which is the policy as it is now.

*Result.* When the review held "Sharing after this change", a result replaces the question, as in [section 11.4](#114-dialog-and-sheet): the title "Policy saved", the three rows of "Sharing now" from the policy the server returned, and "Close". The review says what the dry run counted. The result says what the server serves.

*Attestation.* Parcel cannot ask Cloudflare whether its CSAM Scanning Tool is turned on. An administrator can state it, and while public sharing is set to "After a hash check" that statement opens public buckets and nothing else. It rests on a person's word. So giving it is a decision of its own: its own dialog, its own request, its limits in view, and the statement kept where the next administrator reads it.

The block "Attestation" stands under the options. It shows the first row that applies:

| Condition | Shows | Action |
| --- | --- | --- |
| `hash_scan_attestation` is not null | The record, below | Withdraw attestation |
| `attestation_permitted` is false | "Not permitted on this instance.", then the reason from the table below | None |
| `public_exposure` is not `requires_hash_scanner` | "None. An attestation counts only while public sharing is set to After a hash check." | None |
| `exposure.public_links` is true | "None. Not needed: a hash scanner checks every file." | None |
| Otherwise | "None." Then: "Your statement that Cloudflare's CSAM Scanning Tool checks this instance's public files. It opens public buckets only." and the link "Setup guide", to the [guide](../self-hosting/cloudflare-csam.md) in the published docs | Give attestation |

- **Whether an attestation may be given is the server's word**: `attestation_permitted`, with `attestation_reason`. The operator decides it in `PARCEL_CLOUDFLARE_ATTESTATION`, which is `forbidden` unless it is set, and the owner keeps it `forbidden` on the managed instance of LunarLabs. The interface never guesses it from a host name or from the limit.
- **"Give attestation" is shown when `attestation_permitted` is true** and the last row applies. It is no longer held back. While the value is false there is no button and no dialog, on any instance: the interface does not offer what the configuration forbids, and it does not show a disabled button for an action that no click on this page can enable.
- **The reason is always shown when the value is false**, with the `lock` icon, in `small`, like the lock line of the limit. It takes no tone, because nothing went wrong.

| `attestation_reason.code` | Sentence |
| --- | --- |
| `forbidden_by_configuration` | "`PARCEL_CLOUDFLARE_ATTESTATION` is `forbidden` in the server's configuration, so public sharing opens only with a hash scanner. To permit attestations, set it to `permitted` and restart Parcel." The variable and its values are in `code`. Then the link "Setup guide" |
| `permitted_by_configuration` | Not shown. The button says it |

A code that is not in this table shows the server's `detail` as plain text.

- **An attestation from before stays.** While `attestation_permitted` is false, a record that was given earlier is shown in full and can be withdrawn. It opens nothing, and its "Effect" row says so. Under the record stands the reason from the table above.
- Both actions are secondary buttons. They act on the saved policy, so they are disabled while the form holds an unsaved change of public sharing or of the scan of public objects, with the reason beside them: "Save or discard your changes first."

| Row of the record | From | Notes |
| --- | --- | --- |
| Service | `service` | `cloudflare_csam` reads "Cloudflare CSAM Scanning Tool". Another name is shown as the server wrote it, in mono |
| Statement | `statement` | Plain text on `bg-sunken` with the `md` radius and 12 px of padding, line breaks kept, like the operator's message in [section 15.21](#1521-moderation-states-in-the-workspace). Never parsed, and nothing in it is a link |
| Given by | `attested_by` | Shape and name, as in [section 15.16](#1516-activity) |
| Given | `attested_at` | Absolute, with UTC |
| Effect | `exposure.reasons`, `attestation_permitted`, `public_exposure` | The first row of the next table that applies |

| Condition | Effect |
| --- | --- |
| `exposure.reasons` hold `attested` | "In effect. Public buckets are open on this statement." |
| `attestation_permitted` is false | "No effect. Attestations are not permitted on this instance, so this statement opens nothing. It counts again if the server's configuration permits them. Withdraw it to rule that out." |
| `public_exposure` is `requires_hash_scanner` | "No effect now. A hash scanner checks every file. The statement counts again if that scanner stops working." |
| Otherwise | "No effect now. Public sharing is not set to After a hash check." |

- The second row has no "now". The other two end by themselves, with a scanner or a setting on this page. This one ends only when someone changes the server's configuration, and until then the statement lies ready. That is why the row names the withdrawal.
- "In effect" and "No effect" are plain text in `text-primary`. They are the words of the dry run's `in_effect` and `no_effect`, and neither is a status.
- The server never reports `attested` while `attestation_permitted` is false, so the first two rows cannot both apply.

Under the record, always, in `small` and `text-secondary`: "Parcel cannot verify this statement and does not notice when it stops being true. Withdraw it when the tool is turned off or the address leaves Cloudflare."

*Give attestation.* A dialog of 560 px with the scope line of rule 8. Its title is `Give an attestation for Cloudflare's CSAM Scanning Tool?`. Its parts, in this order:

1. One sentence: "You state, under your name, that the tool is turned on for the address that serves this instance's public files. Parcel cannot check this."
2. "What it opens", two rows. Public buckets: "Open with the next request.", then "14 public buckets of 6 organizations." from `public_buckets` and `public_bucket_organizations` of the summary; a number that has not arrived is absent. Signed download links: "Stay closed. They never pass through Cloudflare's cache, so its tool never sees them. Only a hash scanner opens them."
3. "What it does not cover", three lines of `small` text. They are taken from the guide and change with it:
   - Cloudflare's tool checks images. Videos, archives and documents are not checked.
   - It checks a file after the file is public, when it enters Cloudflare's cache.
   - A file opened at an address that does not pass through Cloudflare is not checked.
4. The `warning` icon and the word "Weaker", then: "Parcel relies on your word in place of a check of its own. If the tool is turned off later, Parcel keeps serving."
5. **Statement.** A text field of four rows, required, 10 to 2,000 characters after surrounding spaces are removed. Help: "What you checked: the zone, and the address that receives Cloudflare's notifications. For example: On for files.example.com. abuse@example.com reads the emails. It goes into the audit log with your name, the time and the address you sent it from, and cannot be changed later." A counter appears from 1,800 characters.
6. One line in `small`, `text-secondary`: "Whether this is enough for your service is a legal question. Confirm it with counsel." and the link "Setup guide".
7. "Cancel" and "Give attestation" in danger solid. The button stays enabled; a statement that is too short gets "Write at least 10 characters: what you checked, and where." beside the field.

- The statement is the typed confirmation. Nothing else is typed and no box is ticked: a tick that the server does not record proves nothing.
- `Esc` and the scrim close the dialog only while the statement is empty.
- The request carries `hash_scan_attestation`, the `expected_updated_at` of the policy this page loaded and an `Idempotency-Key`. It carries no setting.
- This dialog asks for no dry run. The server takes one only with a statement, and the two numbers the dialog needs are in the summary, so they are in view before a word is typed.
- **Result.** The title "Attestation given", the three rows of "Sharing now" from the policy the server returned, and "Close". No toast.

*Withdraw attestation.* The dialog opens on a dry run of the withdrawal, which is `hash_scan_attestation` set to null and nothing else. Its title is "Withdraw the attestation?". Nothing is typed, and there is no note, because the API takes none. The body follows `attestation.before` of the dry run, not a rule in the interface:

| `attestation.before` | Body | Confirming button |
| --- | --- | --- |
| `in_effect` | "Public buckets answer 403 with the next request, until a hash scanner checks their files or someone gives a new attestation." Then "Sharing after this change", with its numbers, its time and "Check again" | "Withdraw attestation" in danger solid |
| `no_effect` | "Nothing closes now. The statement stays in the audit log." No block | The primary "Withdraw attestation" |

- The withdrawal is checked once more before it is sent, as every save is.
- The dry run and the withdrawal carry `expected_updated_at`. When either answers `409` `policy_changed`, the page under the dialog takes `current_policy` and the dry run is sent again. If the attestation is gone, the dialog says "This attestation was already withdrawn." and offers "Close" alone.
- A withdrawal always works, also while `attestation_permitted` is false.

Result: "Attestation withdrawn", the three rows, "Close".

*Refusals.* A dialog that is open stays open, keeps what was typed and says what the server answered. The dry run refuses in the same words as the save. Before the review has opened, its refusal stands in the save bar above the buttons.

| Answer | Text | Offer |
| --- | --- | --- |
| `409` `policy_changed`, in the review or the withdrawal | The review is rebuilt, as "Changed since the page was opened" above says. Its `caution` callout begins "Not saved." when a save met it | |
| `409` `policy_changed`, in "Give attestation" | "Not saved. The policy was changed at 09:31 UTC, after you opened this page." The page under the dialog takes `current_policy`, and the statement is kept. When the last row of the Attestation block still applies, "Give attestation" is offered again and sends the new version. When it does not, the callout ends "An attestation can no longer be given here.", the confirming button is absent, and the statement stays in its field, read only | Reload policy, when the button is absent |
| `409` `idempotency_in_progress` | Never shown. The save is sent again with the same key and the confirming button stays pending, for 30 seconds at most. Then it is the row "No response" | |
| `409` `public_exposure_locked` | The server's sentence, which names the variable and its value. Then: "The configuration changed since this page was loaded." | Reload policy |
| `409` `attestation_forbidden` | The server's sentence, which names the variable. Then: "The configuration changed since this page was loaded." Nothing in the request was saved | Reload policy |
| `422` on `hash_scan_attestation` | "Write 10 to 2,000 characters." beside the Statement field | |
| `429` `rate_limited`, from the dry run | "Too many checks in a row. Try again in 2 seconds.", with the number of `Retry-After`. The rows keep the last answer and its time. When "Save policy" met it: "Not saved." comes first, and nothing was sent | |
| The dry run fails: no answer in time, or an error of the server | A failed count never blocks a save, because closing must not wait for one. Before the review: the dialog opens with the list of changes, and in place of the block a `caution` callout, "Parcel could not check what this change opens and closes. The consequences above are the rule of each setting.", with the request id. On "Check again": the same callout under the rows, which keep the last answer and its time. On "Save policy": "Not saved. Parcel could not check this change again." In each case the confirming button becomes "Save without a check", in danger solid, and sends the change alone. It still carries `expected_updated_at`: a save without a count is never a save on a policy that someone else has changed, and `policy_changed` rebuilds the review as it does everywhere | Try again |
| `401` | The sign-in dialog of section 13. The statement is kept | |
| `403` `recent_sign_in_required` | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration), over this one. The statement is kept, and nothing is sent again by itself. The dry run asks for the same recent sign-in as the save | |
| No response | "Parcel got no answer. The change may have been saved." The interface sends nothing again by itself. "Reload policy" reads the policy under the dialog and rebuilds the review from it: a change that was saved stands under "Changed since you opened this page" with "The same as your change.", and when nothing else is left the dialog says "Nothing is left to save." The confirming button stays too. In "Give attestation" the statement is kept, and after "Reload policy" a record that now exists closes the dialog on the page that shows it | Reload policy |

*States of the group*

| State | Design |
| --- | --- |
| Loading | Skeleton of the three rows, the three options and the attestation block. No option is drawn as chosen before the policy has loaded |
| New instance | Not an empty state. Both rows read "Closed", "Why" gives the reason, and the area's callout leads here |
| Unsaved | The chosen option differs from the saved one. "Sharing now" keeps the saved state, and the save bar counts the change |
| Checking | The first dry run is out. "Review changes" is pending and the form is read only. The dialog opens on the answer, never on a guess |
| Reviewed | The dialog, with "Sharing after this change" and the time of its answer |
| Checking again | "Check again" or "Save policy" is pending. The rows and their time stay until the new answer replaces them |
| Sharing changed meanwhile | The dry run before a save shows other states. Nothing is saved, the rows are new, and the callout says "Not saved." |
| Not checked | The dry run failed. The review holds the list of changes and no block, the callout says what is missing, and the confirming button is "Save without a check" |
| Changed since the page was opened | The dry run or the save answered `409` `policy_changed`. The review is rebuilt from `current_policy`, the settings that changed are listed apart, and a change of this person to one of them is not sent |
| No answer | A save was sent and no answer came. The dialog says that the change may have been saved, and "Reload policy" shows whether it was |
| Attestation not permitted | No "Give attestation". The reason stands in the block, and a record from before reads "No effect" |
| Saving | The confirming button is pending and the form is read only |
| Saved | The result in the dialog |
| Refused | The table above |
| Error | Section 13, for the page. The group never shows a guessed state, and the review never shows a number the server did not give |
| Permission denied, sign-in too old | As the queue |
| Offline | The rows stay and are marked stale. The options, "Review changes", "Check again" and both attestation buttons are disabled with the reason, and a typed statement is kept. An open review keeps its last answer and its time, and cannot be saved |

- **Phone.** The three rows stack, label over value. "Locked" stays on the line of its label, and the lock line wraps under the options. Both dialogs are sheets with their buttons pinned above the safe area. In "Sharing after this change" each row stacks, label over states over numbers, the two states stay on one line with their arrow, and "Check again" takes the full width under the time.
- **Accessibility.** The options are one radio group named "Public sharing", and each option's help is its description. A locked option stays reachable by keyboard and by a screen reader. It is announced as unavailable, with the lock line as its description; it is neither removed nor hidden. "Sharing now" and "Sharing after this change" are description lists, in which the states are words and the glyphs and the arrow are decoration; a pair of states is read as "Open, then Closed". "Weaker", "Closes links" and "Locked" are an icon and a word each. The dialog takes focus only after the dry run has answered. A callout that begins "Not saved." is announced at once, and focus stays on "Save policy". The answer to "Check again" and the result of a save are announced once.

### 15.20 Report a file

**Question, from anyone:** How do I tell the operator about a file, and what happens then? **Template:** Public. No app shell, no sign-in, no account.

It belongs to the public side of the product, with the download and share pages, and never to the workspace. Here Parcel says "file", the visitor's word; "object" is the workspace's.

```text
[instance logo]

Report a file
Tell the operator of storage.acme.dev about a file that breaks the law or its rules.

What happens next
  1. The operator reads every report. A report alone does not take a file down.
  2. You get a reference to quote if you write to the operator.
  3. Parcel sends no email. If you leave an address, the operator may write to you about the decision.
If someone is in immediate danger, call the police first.

Link to the file (required)
[ https://files.acme.dev/c/…                                          ]
The whole address of the file, copied from your browser.

Reason (required)
[ Choose a reason                                                   ▾ ]

What should the operator know? (required)
[                                                                     ]
[                                                                     ]
Say what the file is and why it breaks the law or the rules.
Do not attach or link copies of illegal material.

Your contact details (optional)
Leave both empty to report without giving your name.
Name  [                         ]     Email address  [                         ]

☐ I believe in good faith that this report is accurate and complete. (required)

[ Send report ]

Parcel stores what you write here, and not your IP address or browser.
Contact details are deleted 365 days after the decision.
──────────────────────────────────────────────────────────────────────
Delivered by Parcel
```

**Place and entries**

- Rendered by the server at `/report` on the app's address, from `backend/internal/publicpage`, with the tokens and one small stylesheet inside the page. It is an ordinary document: the app links to it and never draws it through the router. No organization can take the slug `report`, and the content address answers `404` there.
- The page never reads a session. Someone who is signed in gets the same page.
- One column of 560 px in the Public template. The logo at the top left, the heading in `display`, the line under it in `tagline`. Light or dark by the visitor's setting, with no theme picker.
- **Logo.** `logo/horizontal/primary.svg` in light and `reverse.svg` in dark, 24 px high, inline in the page and switched by the visitor's colour scheme. `currentColor.svg` is for forced colours only. The instance's own logo replaces it once an instance can set one.
- **Type.** Archivo and Inter, as everywhere. The page loads them from the app's address as cached files with `font-display: swap`. They are not embedded in the page, so they add nothing to its size. Mono falls back to the system's until open decision 2 is closed. How the files reach this page is open decision 14.
- **Field labels** on this page are `body` at 600 in `text-primary`. Help and errors stay `caption`. The `caption` label of [section 11.2](#112-fields) is made for a dense workspace; on a form that anyone may have to fill in once it is too quiet, and it leaves the legend of the optional group as the loudest thing in the form.
- **Links it accepts.** The address of a file, `/c/{bucket ID}/{key}`, on any host this instance answers: public, signed or preview. The query and the fragment are dropped before anything is stored, so no signature is kept. Since phase 2 also the address of a share link. The address of a release and a package is added before each of those pages ships; the threat model keeps this as a gate.
- The page links the app's favicon, so its tab shows Folio.
- It is reached from the footer link "Report this file" on every download and share page, from "Report a file" on the sign-in screen, and from wherever the operator publishes its address.
- **Filling in the link.** A footer link is `/report#url=` followed by that page's own address, percent-encoded and without its query string. A script on the report page moves the value into the field and clears the fragment, as the invitation page does, so the address is in no server log before the person sends the report. Without JavaScript the field is empty and the person pastes the link.
- The page never requests, previews or embeds the address it is given.

**Fields**

| Label | API field | Control | Needed | Help under the field | Error beside the field |
| --- | --- | --- | --- | --- | --- |
| Link to the file | `url` | Text, `type="url"`, in `code`, at most 8,192 characters | Yes | The whole address of the file, copied from your browser. | Enter the whole address of a file on files.acme.dev. The host is the content address, where files live |
| Reason | `category` | Native select, first option "Choose a reason" | Yes | None | Choose a reason. |
| What should the operator know? | `description` | Text area, six rows, 10 to 5,000 characters | Yes | Say what the file is and why it breaks the law or the rules. Do not attach or link copies of illegal material. | Write at least 10 characters. Or: Shorten this to 5,000 characters. |
| Name | `contact.name` | Text, `autocomplete="name"`, at most 100 characters | For copyright | None | Enter your name. A copyright report needs it. |
| Email address | `contact.email` | `type="email"`, `autocomplete="email"` | For copyright | The operator may write to you about the decision. | Enter an email address such as name@example.org. |
| The work that was copied | `copyright.work` | Text area, three rows, at most 2,000 characters | For copyright | Name the work and say where the original can be found. | Name the work that was copied. |
| I state, under penalty of perjury, that I own this right or may act for its owner. | `copyright.authorized` | Checkbox | For copyright | None | Tick this box to send a copyright report. |
| Signature | `copyright.signature` | Text, at most 100 characters | For copyright | Type your full name. It counts as your signature. | Type your full name as your signature. |
| I believe in good faith that this report is accurate and complete. | `good_faith` | Checkbox | Yes | None | Tick this box to send the report. |

| `category` | Option |
| --- | --- |
| `child_safety` | Sexual abuse or exploitation of a child |
| `malware` | Malware or a virus |
| `phishing` | Phishing or a scam |
| `copyright` | Copyright infringement |
| `personal_data` | Personal data shared without consent |
| `illegal` | Other illegal content |
| `other` | Something else |

- A needed field says "(required)" in words after its label, and the contact group says "(optional)". No asterisk carries that meaning.
- **Contact** is one group with the legend "Your contact details (optional)" and the line "Leave both empty to report without giving your name." With the reason Copyright infringement the legend reads "Your contact details (required for copyright reports)" and both fields are needed.
- **Copyright** is a second group, "For copyright reports", directly under the Reason field. It is shown when that reason is chosen. The stylesheet shows and hides it from the chosen option, so this works without JavaScript as well. The line for child safety below works the same way.
- The form posts these names: `url`, `category`, `description`, `good_faith`, `reporter_name`, `reporter_email`, `copyright_work`, `copyright_authorized` and `copyright_signature`. `POST /api/v1/abuse-reports` stays JSON only and takes the fields of the table above. Page and API share one check, one storage and one rate limit.
- With the reason "Sexual abuse or exploitation of a child", one line appears under the select: "Do not download, copy or forward the file to show it to anyone. The link is enough."
- A counter appears in the description from 4,500 characters.
- **Send report** is the page's one primary button, `--pc-control-lg` high, left aligned. It is the standard primary button, not the stage button.
- The line under the button always says what is stored. The number of days is the policy's `retention_days`, which the server reads for each page. When it cannot be read, the line names no number: "Contact details are deleted some time after the decision. The operator sets how long."
- In the description, the sentence "Do not attach or link copies of illegal material." stays in view in every state. An error replaces only the first sentence of the help.
- Not on this page: a puzzle or any other test of being human, an attachment field, a preview of the reported file, a prompt to sign in, and a way to look a report up later. The API has none of these.

**Receipt**

```text
✓ Report received

Reference    3f6c1b0e-9a41-4c5e-8d27-b1c0a7e45f12   ⧉
Received     27 Dec 2026, 14:02 UTC

Keep this reference. It is shown only here, and Parcel sends no email.
The operator of storage.acme.dev reads every report. A report alone does not take a file down.

[ Copy reference ]     Report another file
```

- The receipt replaces the form on `202`. Focus moves to its heading, which is announced.
- "Report received" carries the `tick-circle` status icon. The reference is in `code`, and one click or tap selects the whole of it.
- "Copy reference" is a secondary button. It appears where the browser allows copying, which needs HTTPS; on a plain HTTP instance the reference is selected and copied by hand. The button keeps its width while it reads "Copied" for 1.5 s, so the link beside it never moves under the pointer, and "Copied" is announced.
- Below `sm` the two facts stack, label above value, so the reference stays on one line.
- The receipt is word for word the same for every accepted report. The page never says whether the file was found, is already known or has been reported before, because the API does not.
- "Report another file" returns to an empty form.

**States**

| State | Design |
| --- | --- |
| Empty | The standalone page: every field empty, focus in "Link to the file" |
| Filled in | Arrived from a public page: the link is in its field and can be edited, focus is in "Reason" |
| Sending | The button is pending: the 16 px spinner stands before its label and the button keeps its width. The fields are read only. "Sending report" is announced |
| Invalid | Checked on blur and on sending. A summary at the top, an alert that receives focus, lists each problem as a link to its field. Each field shows its error beside it, with the `danger` icon. Nothing that was typed is cleared |
| Refused by the server | `422`: its `errors` are placed as above by field: `url`, `category`, `description`, `good_faith`, `reporter_name`, `reporter_email`, `copyright_work`, `copyright_authorized` and `copyright_signature`. The page uses its own sentences; an error for a field it does not know is shown as the server wrote it. A refused form does not use up the rate limit, so someone who forgets a field three times can still send the report |
| Rate limited | `429` `rate_limited`: a caution callout above the button, "Too many reports from your network. You can send this one again at 14:04.", the time from `Retry-After`. Without JavaScript it reads "in 2 minutes". No countdown runs. The form keeps everything and the button stays enabled |
| Offline | No response: a danger callout above the button, "The report was not sent. Check your connection and send it again." The form keeps everything |
| Error | `400`, `413` and `5xx`: "Parcel could not take the report, and nothing was stored. Try again, or write to the operator." with the request id in mono and a copy button |
| Sent from another site | `403` as a problem document. The server checks the origin of the form, so that no other site can send reports through its visitors. The page's own form never meets this |
| Received | The receipt |
| Permission denied | Does not exist here. The form needs no account, and a signed-in person gets the same page |

**Accessibility**

- One `h1`, "Report a file". "What happens next" is an `h2` with an ordered list.
- Every control has a visible label above it, and its help and error are tied to it. The two groups are field sets with legends.
- The error summary is the first thing in the form, and each entry in it is a link that moves focus to its field.
- Text fields are at least 16 px on a coarse pointer, and every target is at least 44 px high there: the fields, both checkboxes with their labels, the buttons, each entry of the error summary, "Report another file" and "Copy".
- The page works without JavaScript as an ordinary form post: the server answers with the receipt or with the form and its errors. The one script adds only checks on blur, sending without a page load, the copy buttons, the counter and the clock time in the rate limit message. The policy allows it by its exact hash and has no `unsafe-inline`.
- There is no time limit. Nothing on the page moves except the spinner of the pending button, which stands still under reduced motion.
- The title is "Report a file · storage.acme.dev", or the instance's name once it has one. The separator is ` · `.

**A link that is closed.** What a browser gets from a public or signed link that does not serve its file is in [section 15.22](#1522-closed-links).

### 15.21 Moderation states in the workspace

**Question:** Is my object being served, and if not, what did the operator decide? No template of its own. These states appear in the bucket browser, in object details, in the transfers dock, in Activity, in the switcher, in the dialogs that create a bucket or change its visibility, and as one state that fills the work area.

**What an owner is told.** The state, its effect, and the operator's notice when there is one. Never the scanner, its label, a reporter or the administrator: the API does not return them. The interface adds no guess of its own. It never says that malware was found or that someone reported the object.

**Object states**

| `moderation_state` | Label | Tone | Icon | Sentence in object details |
| --- | --- | --- | --- | --- |
| `unscanned` | None | | | None |
| `clean` | None | | | None |
| `pending` | Awaiting scan | `info` | `refresh-circle` | This object is waiting for a scan. Its public and signed links may answer 503 until the scan finishes. Members can open it here. |
| `error` | Scan delayed | `caution` | `warning` | The last scan of this object did not finish. Parcel tries again on its own. Its public and signed links may answer 503 until a scan succeeds. |
| `flagged` | Under review | `caution` | `warning` | The operator of this instance is reviewing this object. Its public and signed links are closed until they decide. Members can still download it. |
| `quarantined` | Quarantined | `danger` | `danger` | The operator of this instance has blocked this object. Nobody can download, replace, change or delete it. |

- "May answer 503" is deliberate. Whether such a link is closed depends on the instance's policy, which an owner cannot read.
- A scan that found nothing is never called "Safe" or "Clean" and never gets a green tick. In the facts list it is the plain text "Nothing found", because nothing found is not proof that an object is safe.

**Where a state shows**

| Place | Design |
| --- | --- |
| Row in the bucket browser, list view | The status label follows the name inside the name cell. The name truncates first; the label never does. Rows of `unscanned` and `clean` objects show nothing |
| Grid view | The status label sits under the name. An object under review or quarantined shows its tile, never a thumbnail |
| Phone | The label stays in the row: the name and the status are what a phone keeps |
| Object details and inspector, title block | A status badge beside the visibility badge |
| Under the title block | A callout in the state's tone with the sentence from the table. For a quarantined object it is followed by the operator's message and by the line "To contest this, write to the operator of storage.acme.dev." |
| Facts list | A row "Scan": "Not scanned", "Awaiting scan", "Scan delayed", "Nothing found", "Under review" or "Quarantined". The four that are states carry their status label; the other two are plain text |
| Preview | An object under review or quarantined has none, because the server gives no preview address for it. In its place: "An object under review has no preview. You can still download it." or "A quarantined object has no preview." |
| Route line | Its last step carries the status label and reads "Links closed" for a flagged or quarantined object |
| URLs block | Public tab, `pending` or `error`: the URL stays, with the status label and "This link may answer 503 until the scan finishes." under it. `flagged` or `quarantined`: there is no URL, as `public_url` is null, and the tab says "This object has no public link while it is under review." or "… while it is quarantined." Signed tab, `flagged` or `quarantined`: the form is replaced by the same sentence |

**The operator's message.** `moderation_notice`, and the notice of a suspension, are shown under the `caption` label "Message from the operator", as plain text on `bg-sunken` with the `md` radius and 12 px of padding, line breaks kept. It is never parsed and nothing in it is a link. It has no coloured stripe. When the notice is null the block is absent and no sentence stands in for it.

**What a state switches off.** The control stays and is disabled, with the reason as adjacent text or in its tooltip. The server's refusal is handled as well.

| State | Disabled | Reason shown | The server's answer |
| --- | --- | --- | --- |
| `flagged` | Create signed URL, Copy public URL | This object is under review and cannot be shared until the operator decides. | `409` `object_under_review` |
| `quarantined` | Download, Create signed URL, Copy public URL, Edit metadata, Replace, Delete | A quarantined object cannot be downloaded, changed or deleted. | `403` `object_quarantined` |

- "Copy key" works in every state.
- A bulk deletion that includes quarantined objects runs for the others. Each quarantined row of the result reads "Skipped: quarantined".
- An upload that would replace a quarantined object fails in the transfers dock with "A quarantined object cannot be replaced."

**Uploads the instance refuses.** The policy can refuse a type or a size for the whole instance. The failed row in the transfers dock says which, and offers no retry, because the same upload would fail again:

| Answer | Text on the row |
| --- | --- |
| `415` `content_type_not_allowed` | This instance does not accept this type of file. |
| `413` `object_too_large` | Too large for this instance. Followed by the server's sentence, which gives the limit in bytes |

**Sharing the instance does not allow**

The operator can close public buckets, signed download links or both for the whole instance ([section 15.19](#1519-moderation), Policy). An owner is told what is closed and what still works, before they try. They are never told why: the API gives a member no reason, and the interface adds none. It says nothing of scanners, hash lists or an operator's decision about anyone.

- **Each sentence names the thing that is closed**, never "sharing" as a whole. One instance can close signed links while its public buckets work.
- **How the interface knows.** From `public_sharing` in `GET /auth/config`: `public_links` and `signed_links`, each yes or no, with no reason. The answer needs no sign-in and holds nothing a visitor could not learn from a refused link. Two null addresses say the same for one bucket and one object: a public bucket whose `public_base_url` is null, and an object in a public bucket whose `public_url` is null while it is neither under review nor quarantined.
- **Said before the person tries**, as section 13 asks. While a value is false, the control that would be refused stays where it is and is disabled, with the reason as adjacent text. Nothing is hidden: a member should see that public buckets exist and that this instance has them closed.
- **Fresh enough to disable.** The operator can change the setting at any time, so a value that disables a control is never older than one minute. The app reads `/auth/config` again every minute while the workspace is open, when the window gets focus again, and after every `403` `public_exposure_blocked`. A control is never disabled on a value that could not be read: it stays enabled, and the refusal below explains.
- **No memory beyond the server's word.** A control is disabled only while the last answer says no. When the operator opens sharing, the next answer enables it, without a reload. No "Try again" is offered beside a reason: the same request would be refused again now.
- A reason stands in place, beside the control it explains. It is never a toast and never a danger callout: nobody did anything wrong.
- "At the moment" is the server's phrase and is kept. The interface promises no time.

Known in advance, from `public_sharing`:

| Place | When | What shows |
| --- | --- | --- |
| "Create bucket" dialog | `public_links` is false | The option "Public" of the visibility field is disabled and "Private" is chosen. Under the field: "The operator of this instance does not allow public buckets at the moment. You can make this bucket public later." |
| The control that makes a bucket public | `public_links` is false | Disabled, and its confirmation does not open. Beside it: "The operator of this instance does not allow public buckets at the moment." Making a public bucket private stays enabled |
| Signed tab of the URLs block, and the form of "Create signed URL" | `signed_links` is false | The method "Download" is disabled and "Upload" is chosen. Under the method field: "The operator of this instance does not allow signed download links at the moment. Members can still download this object in Parcel, and signed upload links still work." "Create signed URL" stays in the row menu, because the upload half works |

Still refused, when the setting changed after the last answer. The app then reads `/auth/config` again, and the rows above apply from the next answer:

| Place | When | What shows |
| --- | --- | --- |
| "Create bucket" dialog | `403` after "Public" was chosen | Under the visibility field: "The operator of this instance does not allow public buckets at the moment. Create it as private. You can make it public later." The dialog stays open and keeps the name and the quota |
| Confirmation for making a bucket public | `403` | The body becomes: "Not changed. The operator of this instance does not allow public buckets at the moment. The bucket stays private." The confirming button is gone and "Close" remains |
| Signed tab of the URLs block, and "Create signed URL" | `403` for a download link | **0.14.** A `caution` callout under the method: "Not created. The operator of this instance does not allow signed download links at the moment. Members can still download this object in Parcel, and signed upload links still work." The form keeps its values, and the method is one of them: "Download" stays chosen and is disabled, no upload field appears, and the primary button is disabled until the person chooses "Upload" themselves. A refusal never changes what the primary button does. The row above, with "Upload" chosen, applies the next time the form opens ([section 15.37](#1537-sharing-policy-and-settings), Signed URLs) |

What a bucket and an object show meanwhile, from their null addresses:

| Place | When | What shows |
| --- | --- | --- |
| Bucket list, breadcrumb badge | A public bucket whose `public_base_url` is null | The visibility stays "Public", because the bucket keeps its setting. It is followed by the status label "Links closed", `caution` with `warning` |
| Bucket page | The same | One `caution` callout under the page header: "The public links of this bucket are closed. The operator of this instance does not allow public buckets at the moment. Members can still work with its objects here." No action |
| Public tab of the URLs block | An object in a public bucket with a null `public_url`, neither under review nor quarantined | No URL. "This object has no public link at the moment, because the operator of this instance does not allow public buckets. The link works again when they do." |
| Row menu | The same | "Copy public URL" is disabled, with the reason: "No public link at the moment." |
| Route line | The same | Its last step reads "Links closed" with the status label |

- **Previews are not sharing.** A preview is for the signed-in member who asked for it. No setting of public sharing closes it, and it does not wait for a scan. While public buckets and signed links are closed, the inspector, object details and the grid view show previews and thumbnails as before. The interface never tells a member that the operator does not allow previews.
- A preview that is missing has a cause of its own, which is never the instance's sharing: an object under review or quarantined (the table "Where a state shows" above), or a type or a size the app does not show ([section 15.6](#156-object-details)).
- A signed upload link is never refused for this reason, so the upload half of the Signed tab is unchanged.
- "To ask about this, write to the operator of storage.acme.dev." follows the callout on the bucket page and the sentence of the Public tab, in `small`. It has no address, as open decision 11 says.
- A public or signed link that a visitor opens meanwhile gets the "Sharing off" notice of [section 15.22](#1522-closed-links).
- **States.** Until the first answer of `/auth/config` has arrived, nothing is disabled on a guess: the controls are enabled and a refusal explains. When `public_links` changes between two answers, the app reads the buckets again, so "Links closed" and the null addresses follow without a reload. Offline, the last answer stands and the controls that write are disabled for that reason, as section 13 says.
- **Accessibility.** A disabled option or control stays reachable by keyboard and by a screen reader, is announced as unavailable, and has its reason as its description. The reason is text beside the control, never a tooltip alone.

**Removed.** A removed object is no longer in its bucket, so it has no row and no state. Its owner learns of it in two places:

- Activity shows "Object removed by the operator" with the operator's message in the event's details ([section 15.16](#1516-activity)).
- The page of an object that no longer exists, "This does not exist, or you do not have access to it.", gains one link: "See what the operator removed". It opens Activity for this project with the action filter set to "Object removed by the operator"; the audit log cannot be searched by key. The page itself does not say that the object was removed, because the `404` does not.

**Project overview.** "Needs attention" shows the project's flagged and quarantined objects, and a list holds all of them. See [section 15.24](#1524-restricted-objects-of-a-project). The section never rebuilds a state from the activity feed.

**Suspended organization**

```text
[ sidebar: switcher, account ]    ⛔ Suspended

                                  The operator of storage.acme.dev has suspended acme
                                  Nobody can open this organization's projects, objects or settings.
                                  Its API keys and its links have stopped working. Nothing was deleted.

                                  Message from the operator
                                  ┌──────────────────────────────────────────────────────────┐
                                  │ Phishing pages were served from web-assets three times.  │
                                  │ Write to abuse@acme-host.example to discuss this.        │
                                  └──────────────────────────────────────────────────────────┘

                                  To contest this, write to the operator of storage.acme.dev.

                                  [ Switch organization ]
```

- Members can still read the organization's name, its `suspended` flag and its `suspension_notice`. Every other request for it answers `403` `organization_suspended`. So one state takes the work area of every project and organization page of that organization; no page is drawn half working under a callout.
- It is left aligned at the top of the work area, in a column of at most 680 px: the status label "Suspended" (`danger`), a `title-2` heading that names the host and the organization, two sentences in `body`, the operator's message, the contest line, and "Switch organization" as a secondary button when the person belongs to another organization.
- The sidebar keeps the switcher and the account menu. The project areas are absent, because none can be opened.
- In the switcher and in the organization chooser a suspended organization carries the status label "Suspended" after its name. It can still be chosen, which is how a member reads the message.
- When a request answers `403` `organization_suspended` while someone is working, the app reads the organizations again and changes to this state. Transfers under way fail with "Organization suspended".
- When the suspension is lifted the next load shows the organization as before, and Activity shows "Suspension lifted".
- An owner whose account was disabled with the suspension cannot sign in and never reaches this state. After the right password the sign-in screen says that the account is disabled and shows the notice ([section 15.1](#151-authentication)). The account stays disabled until the last suspension that disabled it is lifted.

**States of these states**

| State | Design |
| --- | --- |
| Loading | Skeletons as on the host page. A status label is never guessed before the object has loaded |
| Empty | Does not apply: an object without a notable state shows no label |
| Error | The host page's error. A failed load of the organizations does not turn a page into the suspended state |
| Permission denied | Unchanged. A `403` `permission_denied` names the missing permission; only `organization_suspended` gives the suspended state and only `object_quarantined` gives the quarantine reason |
| Offline | Labels and callouts stay, marked stale with the rest of the page |

### 15.22 Closed links

**Question, from a visitor:** Why did this link give me no file, and what can I do? **Template:** Public, on the content address. No app shell, no script, no cookie.

A public or signed link is an address on the content address. When it does not serve its file, a program gets the problem document and a browser gets one of four notices. The server decides by `Accept: text/html` and sends `Vary: Accept`. The notices carry the same sandbox policy as all content.

A preview address is on the content address too, but it is not a link to share. It works only in the browser of the signed-in member who asked for it, public sharing never closes it, and it never waits for a scan. So "Sharing off" and "Being checked" are never its answer, and of the four it can meet only "Not available". Its other refusals send the problem document, and the app shows them as a missing preview ([section 15.21](#1521-moderation-states-in-the-workspace)).

```text
[logo]

This file is being checked
Try again in 5 seconds.
Try again

──────────────────────────────────────────────────────────────────────
Delivered by Parcel
```

| Notice | Answer | When | Heading | Sentence | Link |
| --- | --- | --- | --- | --- | --- |
| Not available | `404` | The file is missing, private, under review or quarantined, or its organization is suspended | This file is not available | Check the link, or ask whoever sent it to you. | None |
| Being checked | `503` `awaiting_scan` | The file waits for its scan | This file is being checked | Try again in 5 seconds. | Try again |
| Sharing off | `403` `public_exposure_blocked` | The operator does not allow public sharing at the moment, whether or not the file exists | This file is not available | Public sharing is turned off on this server. | None |
| Stopped | **0.14.** `403` `presigned_links_off`, `unprotected_links_off`, `object_password_protected`, `share_policy_violation`, `signature_expired`, `signature_invalid` or, **0.24**, `signature_revoked` | A signed link for a download that a sharing rule stopped after it was made ([section 15.37](#1537-sharing-policy-and-settings)), or whose signature is expired or wrong, or, **0.24**, whose key was revoked or, **0.25**, rotated, has ended or may no longer open the file ([section 15.35](#1535-service-accounts)) | This link no longer works | Ask whoever sent it for a new one. | None |

- **One page for every closed file.** "Not available" is the same page, byte for byte, for a file that is missing, private, under review or quarantined, and for a suspended organization. It never says which, never names the operator's decision, and shows no key and no name from the address. Its sentence is the same in every case and gives the one thing a visitor can do.
- **Being checked.** The number comes from the same value as `Retry-After`. "Try again" is a plain link to the same address, query included, so a signed link keeps its signature. The page never reloads by itself. Engineering confirms that the sandbox policy lets the link work before it ships.
- **Sharing off** speaks about the server and not about the file, and it is the same for every address. It says "server", because "instance" is the operator's word and a visitor does not know it. The server answers it before it reads a signature, so a signed link with an expired or wrong signature gets this notice too while sharing is off.
- **No way to the report page.** None of the four links to `/report`. A file that is not served gives a visitor nothing to report, and the notice stays the same for every case. "Report this file" belongs to the pages that show a file.
- **0.14. Stopped.** A signed link can stop before its time is over: when signed URLs are no longer allowed in its project, when its project no longer allows a link that opens a file without a password, or when its object gets a share link with a password. The link is not expired and its signature is good, so "Not available" would send the visitor to check an address that is right. This notice gives the one thing that helps: a new link from the sender.
  - The page is the same, byte for byte, for all these codes. It never says which rule applied, that a password exists or what the file is called, and it names no project and no organization.
  - It has no link. "Try again" would get the same answer.
  - A program still gets the problem document with its code, and so does a signed upload, whatever it accepts. A program can say why; a visitor cannot act on it.
  - "Sharing off" comes first: while the operator allows no public sharing, a stopped link gets that notice like every other address.
  - A signed link that has more time left than a shortened limit allows answers `403` `share_policy_violation`. That answer comes with the S3 endpoint and gets this notice too.
- **The fourth notice, built:** "This link no longer works" and "Ask whoever sent it for a new one.", with `403` and no link. A browser gets it, the same byte for byte, for a signed link whose signature is expired or wrong and for one that the sharing rules stopped ([question 49](#164-questions-for-the-feasibility-review)).

**Layout**

- The Public template in one column of 560 px, placed as on the report page: the logo at the top left, the heading in `display` with balanced wrapping, the sentence in `tagline` and `text-secondary`, and "Try again" as a link in `body`, 16 px below the sentence. "Delivered by Parcel" stands at the foot of the window above one hairline.
- Light or dark by the visitor's setting. No theme picker.
- The logo follows [section 15.20](#1520-report-a-file): `primary.svg` in light, `reverse.svg` in dark, inline.
- **Type.** These notices use the system fallback of the heading and text stacks. The content address serves files and nothing else, and its policy loads nothing, fonts included. This is the one written exception to rule 9.
- **Weight.** A notice is one heading and one sentence. It carries the light and dark values it uses, not the token blocks of all seven themes.
- The title of the page is its heading. A notice has no description and no preview image, and it is never cached.
- On the download and share pages the first three conditions are a row or a state in those pages' own words ([sections 15.10](#1510-public-download-page) and [15.11](#1511-public-share-page)). The notices are for a link opened directly.

**Accessibility**

- One `h1`. The sentence is a paragraph. Nothing is announced, because nothing changes after the page has loaded.
- "Try again" is at least 44 px high on a coarse pointer.
- The page holds at 320 px and at 200% zoom, with the heading on two balanced lines.

### 15.23 Sign in again for instance administration

**Question:** Why am I asked for my password again, and do I keep my place? **Template:** a dialog, in the instance scope.

Every route under `/admin/` needs a sign-in from the last hour, reading included: a stolen session cookie must not open reporters' names or suspend an organization. An older session gets `403` `recent_sign_in_required`. Everything outside the instance scope keeps working with it. This is marker 5 of [section 15.18](#1518-instance-administration).

```text
▮ Instance administration · storage.acme.dev

Sign in again
Instance administration needs a sign-in from the last hour.

Account      mira@example.org
Password
[                                        Show ]

                              Exit admin   [ Sign in ]
```

- **When.** On the server's answer only: on entering the scope, or in the middle of work when the hour ends. The interface keeps no clock, shows no countdown and never asks on its own.
- **Where.** A dialog of `--pc-layout-dialog-sm` over the page. On entering, the page behind it is the scope's shell with the skeleton of the page that was asked for. The scope bar is there, because `/me` already says that this person is an administrator. In the middle of work the page keeps what it showed.
- An account without administrator rights never sees this dialog. The server answers `instance_admin_required` first, and the page shows the permission state of [section 15.19](#1519-moderation).
- **Scope line.** Above the title, as in every decision dialog: the `shield-security` icon and "Instance administration · storage.acme.dev" in `caption`.
- **Title** "Sign in again" in `title-2`, and one sentence: "Instance administration needs a sign-in from the last hour."
- **Account.** The email address of the signed-in account, as text and not as a field. Nobody changes accounts inside this dialog, and the request sends that address. The form still carries it, so a password manager offers the right entry.
- **Password.** One field with show and hide and the Caps Lock notice. Focus starts in it and `Enter` submits. Paste works.
- **0.19. Second step.** On an account with two-step sign-in the right password answers `401` `second_step_required` and opens no session. The dialog then shows the second step and stays a dialog: the title "Enter your code", and the field, the links to the account's other methods and the answers of the second step in [section 15.1](#151-authentication), starting with the method the server names first. "I cannot use any of these" is absent: the person is signed in, and nothing here is lost by leaving. The secondary button stays. The old session lasts until the step is passed, so leaving at this point signs nobody out. Passing it ends the old session and starts the new one, as under "After it". This holds for every dialog that follows this section: the account's ([section 15.31](#1531-sign-in-and-security)) and the organization's ([section 15.32](#1532-requiring-two-step-sign-in)).
- **0.19. A passkey instead.** Where the sign-in screen offers "Sign in with a passkey", the dialog has the link "Use a passkey" under the password field. A passkey is the whole sign-in and takes no second step. The browser may offer passkeys of other accounts of this instance, and the server signs in the account that the chosen passkey belongs to. So the interface compares the account of the new session with the one that was signed in. Where they differ, the open decision is dropped and never sent, and the app is loaded again for the account that is now signed in, with the toast "You are now signed in as jon@example.org."
- **0.20. Where "Use a passkey" shows.** While the session is alive the dialog can read the account's methods, and the link shows only where the account has a passkey that can be used. After a session that ended it cannot read them, and the link shows wherever the sign-in screen offers "Sign in with a passkey". Where the methods cannot be read in a live session, the link shows as well: a link that finds no passkey is the smaller fault than a way in that is missing.
- **0.20. Order.** Every sign-in-again dialog has one order, in its first step and in its second: the title, the sentence, the field, the links to the other methods, and the buttons last, as [section 11.4](#114-dialog-and-sheet) puts them. The links stand in one row under the field, left aligned with it, with the dialog's gap between them, and the row wraps where it must. They are never centred and never under the buttons. A dialog that has a close button in its first step keeps it in every step.
- **0.20. The dialog never leaves the page.** A sign-in-again dialog closes onto the page it was opened from, always. An open decision lies under it, and another page would drop that decision. So no sign-in inside a dialog opens Sign-in and security. A notice that is pending ([section 15.31](#1531-sign-in-and-security)) stays pending and opens that page after the next sign-in from the sign-in screen. A recovery code that was used inside the dialog gets a toast when the dialog has closed: "You signed in with a recovery code. 9 of 10 are left." The numbers are `left` and `total` of `recovery_codes`. The callout stands on Sign-in and security as before, with "Create new codes". All of this holds for the session-ended dialog of section 13 too.
- **Buttons.** "Exit admin" is secondary and leaves the scope for the place the person came from. "Sign in" is the primary button, which is ink in this scope. `Esc` and the scrim do nothing, because no page behind the dialog can be used.
- **After it.** The server ends the old session and starts a new one, so a copied cookie stops working and never gains the hour. The dialog closes and focus returns to where it was. Requests for reading that were refused are sent again.
- **A decision is never sent again by itself.** When a decision was refused, its dialog is still open under this one with its note, its notice and its typed confirmation, and the person presses the confirming button again.
- **Typed input is kept:** a decision's fields, the policy's unsaved changes, the filters and the place in the list.
- **Reading stops.** The 60 second reading of the summary stops while the dialog is open.
- **Other tabs** get the new session with their next request. A request that was already on its way can answer `401`. It is repeated once before the session-expired dialog of section 13 is shown.

| Answer | Design |
| --- | --- |
| Pending | The button is pending and keeps its width. The field is read only. "Signing in" is announced |
| `401` `invalid_credentials` | "The password is wrong." beside the field, which keeps focus with its text selected. The account is fixed here, so the message may name the password |
| `401` `second_step_required` | **0.19.** Not an error. The dialog goes on to the second step |
| `403` `account_disabled` | The account was disabled since the last sign-in. The dialog shows the label, the sentence and the message of the disabled state in [section 15.1](#151-authentication), and one button, "Go to sign-in" |
| `429` | "Too many attempts. Try again at 14:04.", the time from `Retry-After`. The button stays enabled |
| No response | "Not sent. Check your connection and try again." |

- **Phone.** A sheet from the bottom edge with its buttons pinned above the safe area.
- **Accessibility.** The dialog is modal. Its title is its name and the sentence is its description. The error is tied to the field and announced.
- **Not here:** a choice to be asked less often, a countdown, a lock on the entry points, a second kind of session. The hour is fixed by the server. **0.35.** And no box "Sign out all other sessions": the person here is signed in and has the page Sessions. The session-ended dialog of section 13 has the box ([section 15.40](#1540-ending-sessions)). **0.36.** Until the page Sessions exists (issue #69), that person has the button "Sign out all other sessions" of [section 15.31](#1531-sign-in-and-security).

### 15.24 Restricted objects of a project

**Question:** Which objects of this project has the operator closed, and what did they say? **Template:** List. **Route:** `/:org/:project/storage/-/restricted`.

`GET /orgs/{org}/projects/{project}/restricted-objects` returns the flagged and quarantined objects of every bucket of one project, the most recently changed first, to everyone with `object:read` on the project. It covers one project and not the organization, because the overview shows one project and permissions work that way. It says nothing about a scanner, a reporter or an administrator, and the interface adds nothing ([section 15.21](#1521-moderation-states-in-the-workspace)).

"Restricted" is the name of the list and nothing else. An object keeps its own label, "Under review" or "Quarantined".

```text
web-assets / Object storage / Restricted objects

Restricted objects
Objects of this project that the operator of storage.acme.dev is reviewing or has quarantined.
──────────────────────────────────────────────────────────────────────────────────────────────────────
Object                  State             Bucket       Changed       Size       Message from the operator
▣ eicar-sample.zip      ⛔ Quarantined    downloads    12 min ago      68 B     This archive holds a known test file. Wri…
▣ index.html            ⚠ Under review   web          3 h ago      4.1 KiB
──────────────────────────────────────────────────────────────────────────────────────────────────────
2 loaded                                                            Removed objects are in Activity
```

| Column | Content | Shown from |
| --- | --- | --- |
| Object | 20 px tile from the type, never a thumbnail. The last segment of the key in `code-small` at 600, truncated in the middle. The whole key is in the tooltip, on focus and on copy. Row header | Phone |
| State | The status label of section 15.21 | Phone |
| Bucket | `bucket_name`, a link to the bucket | `md` |
| Changed | `updated_at`, relative, with the absolute time in the tooltip | `md` |
| Size | Binary units, right aligned, tabular | `lg` |
| Message from the operator | `moderation_notice` as plain text, truncated at the end. Empty when null. Nothing in it is a link | `xl` |

- **Order.** The server's: the most recently changed first. The headers are not sort controls. The list is paged by cursor, and the status line says how many are loaded and whether more exist. The API gives no total, so none is shown.
- There are no filters, no selection, no bulk bar and no create action. The list has two states and nothing can be done to several of these objects at once.
- **Opening.** `Enter` or a double click opens the object's details in its bucket. The callout, the whole message from the operator, the contest line and the disabled controls of section 15.21 are there.
- **Row menu.** Open object, Open bucket, Copy key. Everything else is on the object's page.
- **Status line.** At its right, one link: "Removed objects are in Activity". It opens Activity for this project with the action filter "Object removed by the operator". A removed object is in no bucket and so in no row.
- **Phone.** Tile, name and state. The rest is in the row's expansion.

**Ways in**

- **Project overview.** "Needs attention" gets one row for each restricted object: the status label, a sentence that names the object by the last segment of its key ("eicar-sample.zip is quarantined", "index.html is under review"), the area "Object storage · downloads", and the action "Open". Quarantined rows order with errors and rows under review with cautions. The overview asks for six and shows at most five. When a sixth exists, one more row reads "More objects are restricted" with the action "View all", and the count in the section's heading ends with a plus sign: "7+".
- **Object storage.** When the list is not empty, the bucket list carries one `caution` callout under its page header: "The operator has restricted objects in this project." with the action "View restricted objects". It gives no number.
- **Command palette.** "Restricted objects", inside a project.
- It is not in the sidebar.

| State | Design |
| --- | --- |
| Loading | Skeleton of the header and eight rows. The overview shows no row for a list that has not arrived |
| Empty | One line: "No object of this project is under review or quarantined." No tile and no button. The overview shows no row and Object storage no callout |
| Error | Section 13. In the overview the failed part is one compact error row with "Try again"; the other rows stay |
| Permission denied | `403`: names `object:read` and who can grant it. The overview leaves the rows out and says nothing |
| Offline | The callout of section 13. Loaded rows stay and are marked stale |
| Suspended | The state of section 15.21 takes the work area |

### 15.25 Sharing

**Question:** Which links to our objects are out there, and can each still be opened? **Template:** List, with a Detail page per link. **Route:** `/:org/:project/sharing`. Phase 2.

A share link opens one object for anyone who has the link, until it expires, is used up or is revoked. It is its own grant: it works for an object in a private bucket, and the bucket stays private. The pages a visitor gets are in [section 15.11](#1511-public-share-page).

The area has three tabs under the page header, each with its own route: **Links**, **Upload tools** ([section 15.27](#1527-upload-tools)) and **Settings** ([section 15.37](#1537-sharing-policy-and-settings)).

**What version 0.9 changes in sections 15.25 to 15.27.** Each changed paragraph, row and bullet below begins with **0.9**. Everything without that mark stands as version 0.8 wrote it.

| # | Change | Where |
| --- | --- | --- |
| 1 | A third tab, Settings | This section, and section 15.37 |
| 2 | The permissions are the eight `shares.*`. `share:read`, `share:write` and `share:upload` are gone | Every place in the three sections that names a permission |
| 3 | A member sees their own links. A person with `shares.read.all` sees everyone's, with an "Owner" column and filter | "Whose links" and the table |
| 4 | Changing or revoking someone else's link says whose it is and that the audit log records it. Revoking it asks first | "Someone else's link" and "Revoke" |
| 5 | The status of a link is read from `reach`, and the filters are the server's | "Status" and "Filter" |
| 6 | Expiry starts at the project's setting, 30 days unless someone changed it, and nothing longer than the person may choose is offered. "In 7 days" is no longer the fixed start | "Create link", section 15.26, section 15.27 |
| 7 | A required password, a refusal `422` `share_policy_violation`, and the state "Share links are off" | "Create link" and "Share links are off" |
| 8 | The sentence that expiry deletes nothing | Under every expiry field |
| 9 | Quick share reads its bucket, names and folder from the project's settings. Nothing is remembered in the browser | Section 15.26 |
| 10 | An upload tool follows the project's settings unless its set-up says otherwise. The lifetime of its links is kept with the key and can be changed | Section 15.27 |

```text
acme / web-assets / Sharing                                                                  [ Create link ▾ ]
Links     Upload tools     Settings
[ Search key or address…  ]  [ Owner ▾ ]  [ Status ▾ ]  [ Password ▾ ]
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
☐  Object                    Address         Status            Expires       Downloads  Password  Owner                   Created
☐  ▣ dashboard-error.png     /s/Xk3pQ9…  ⧉   ✓ Active          in 29 days    14         None      ◔ Mira Okafor · you     2 h ago
☐  ▣ q4-report.pdf           /s/b7Tm2a…  ⧉   ✓ Active          in 2 days     2 of 5     🔒 Set    ◔ Jon Abel              1 d ago
☐  ▣ r4vK0pQz81Lm.png        /s/Qw81Zr…  ⧉   ◌ Awaiting scan   in 30 days    0          None      ◔ Jon Abel              3 min ago
                                                                                                    ⚿ ShareX on desk-pc
☐  ▣ teaser.mp4              /s/r9KpLw…  ⧉   ⊖ Expired         24 Dec 2026   31         None      ◔ Mira Okafor · you     9 d ago
☐  ▣ old-notes.txt           /s/m2Xc7d…  ⧉   ⛔ Revoked         —             7          None      —                       3 w ago
─────────────────────────────────────────────────────────────────────────────────────────────────────────────
                                                        All links of web-assets · 200 loaded · more available
```

**Links**

| Column | Content | Shown from |
| --- | --- | --- |
| Object | A 20 px tile from the type, never a thumbnail. The last segment of `key` at 600, truncated in the middle, with the whole key in the tooltip and on copy. Row header | Phone |
| Address | The path of `url` in `code-small`, with a copy button that copies `url` whole. **0.11.** The path is shown whole or not at all: the column is as wide as the path, and Object gives up the width. Below `lg` the cell is the copy button alone, under the header "Link". A path cut to four characters names no link. The interface never builds an address | The path from `lg`. The copy button from a phone up |
| Status | The status label from the table below | Phone |
| Expires | `expires_at`: relative while it is in the future, the absolute date once it has passed, "Never" when null. The absolute time is in the tooltip. **0.12.** Where `reach` is `ended`, the cell is in `text-tertiary`: beside "Revoked", a full-weight "in 30 d" reads as a contradiction | `md` |
| Downloads | `downloads`, or "2 of 5" with `max_downloads`. Right aligned, tabular | `md` |
| Password | `lock` and "Set", or the plain word "None". Never the password | `lg` |
| Owner | **0.9.** In place of "Created by", and only for a person with `shares.read.all`. `owner`: a round avatar and the name, with "you" after it in `text-tertiary` on the person's own rows. When `created_by` is an API key, a second line in `caption` names the key, with the `key` icon. An en dash when `owner` is null: the account is gone | `lg` |
| Created | Relative, with the absolute time in the tooltip | `xl` |

**Status.** **0.9.** The label is read from `reach`, and from `status` when `reach` is `ended`. The interface compares no dates, counts no downloads and reads no moderation state of its own.

| Label | Tone | Icon | Read from |
| --- | --- | --- | --- |
| Active | `success` | `tick-circle` | `reach` is `open` |
| Awaiting scan, Scan delayed, Under review, Quarantined | As in [section 15.21](#1521-moderation-states-in-the-workspace) | | `reach` is `awaiting_scan`, `scan_delayed`, `under_review` or `quarantined` |
| Links closed | `caution` | `warning` | `reach` is `sharing_closed` |
| Members only | neutral | `lock` | **0.13.** `reach` is `members_only` |
| Expired | neutral | `minus-circle` | `reach` is `ended` and `status` is `expired` |
| Limit reached | neutral | `minus-circle` | `reach` is `ended` and `status` is `limit_reached` |
| Object deleted | neutral | `minus-circle` | `reach` is `ended` and `status` is `file_deleted` |
| Revoked | `danger` | `danger` | `reach` is `ended` and `status` is `revoked` |

- **0.13. Members only.** The link points to a file of an attached bucket whose objects may not leave the organization now ([section 15.29](#1529-attached-buckets)). The link has not ended: `status` stays `active`, no download is counted, and it opens again when sharing is allowed again, unless its time ran out meanwhile. A visitor reads "This file is not available". The label is neutral, with the icon and the word of a private bucket, because nothing is broken and nothing is lost. Its tooltip, and the line under the status on the link's page, read: "Only members can open this file now. Objects of its bucket cannot leave the organization." The bucket's page gives the reason. Nothing in the row is disabled: the address can still be copied, and Edit and Revoke work. The value arrives with attached buckets (question 47).
- **Order.** The server's: newest first, ended links included. The headers are not sort controls, because the list is paged.
- **Filter.** **0.9.** The server filters, so a result is complete and not a cut of the loaded rows. A search field for a part of the key or an address (`search`), and menus for Status (`status`) and Password (`password_protected`). A person with `shares.read.all` also has "Owner": "Anyone", "Me", then the members and the upload keys by name. It sends `created_by`, which matches the links a person made by hand or the links of one key. The links of a person's keys are not under the person's name until the list takes an owner (question 39), and the menu says so in one `caption` line: "A person's name lists the links they made by hand."
- **Selection** exists for one bulk action, "Revoke". **0.9.** A row the person may not revoke has no checkbox.
- **Row.** On hover and always for keyboard and touch: "Copy link" and "Open page", which opens the visitor's page in a new tab. The menu adds Open details, Open object, Copy file address, Edit and, last and in `danger-text`, Revoke. **0.9.** Edit and Revoke follow the table under "Whose links".
- **Opening.** `Enter` or a double click opens the link's page.
- **Phone.** Object, status and the copy button. The rest is in the row's expansion. **0.12.** The status label stands under the name, inside the Object cell: the name on the first line, the label with its icon on the second, in `caption`. There is no Status column, and the row is 56 px high. A name is never cut to a letter or two.

**Whose links.** **0.9.** A link belongs to the person who created it: `owner`. A link that an upload key made belongs to the person who made the key. A link whose owner's account is gone belongs to nobody.

| The person holds | The list shows | Owner column and filter | The status line begins |
| --- | --- | --- | --- |
| `shares.read.own` | The links they own. The server sends no others | Absent | "Your links" |
| `shares.read.all` | Every link of the project | Present | "All links of web-assets" |

The status line always says which of the two the list is, so that a member never takes their own links for all of the project's.

| Action | On a link the person owns | On any other link |
| --- | --- | --- |
| Read: the row, the link's page, Copy link | `shares.read.own` or `shares.read.all` | `shares.read.all` |
| Edit, and the link preview | `shares.update.own` or `shares.update.all` | `shares.update.all` |
| Revoke | `shares.revoke.own` or `shares.revoke.all` | `shares.revoke.all` |
| Restore, within ten minutes | The permission to edit it, when the person revoked it themselves. `shares.update.all` when someone else did | `shares.update.all` |

- An action the person may not take is absent from the row, from its menu and from the link's page. It is not shown disabled.
- The interface reads `owner.id` against the signed-in person and applies this table. The server decides again on every request, and its refusal is shown in place.
- By default a Developer creates links and reads, changes and revokes their own. An Admin and an Owner do the same for everyone's and manage the settings. A Viewer has no `shares.*` and no Sharing area. A custom role sets each of the eight on its own ([section 15.33](#1533-roles)).

**Someone else's link.** **0.9.** Whoever changes, revokes or restores a link they do not own is told two things before it happens: whose link it is, and that the audit log records the act with their name.

```text
Edit link

ⓘ This is Jon Abel's link. The audit log records your change with your name.

Object    ▣ q4-report.pdf · 2.4 MiB
Expires   [ On a date                  ▾ ]   [ 2027-01-10 ]  [ 14:00 ]  UTC
…
                                                     Cancel   [ Save changes ]
```

- **Edit** and the dialog of the link preview carry one callout above their fields, in the `info` tone with `info-circle`. It is the first thing in the dialog and the first thing read aloud. The form is the confirmation, and no second dialog follows.
- **Revoke asks first.** Revoking one's own link acts at once and offers Undo. Revoking someone else's opens the confirmation below, with the `danger-solid` button of [section 11.4](#114-dialog-and-sheet).

```text
Revoke link to "q4-report.pdf"?

This is Jon Abel's link. It stops working at once for everyone who has it.
2 of 5 downloads were used. A download that is already running is not cut off.
The audit log records that you revoked it. You can restore it for 10 minutes.

                                                     Cancel   [ Revoke link ]
```

- "You can restore it for 10 minutes." is absent for a person who may not restore the link. The sentence about the audit log always stays.
- A link of nobody: "This link has no owner any more." in place of the first sentence.
- **Several at once.** The dialog of "Revoke" for a selection says how many are the person's own and whose the others are: "5 are yours. 7 belong to Jon Abel, Ana Ruiz and 1 other person. The audit log records each of the 7 with your name." It names up to three people.
- **Restoring a link that someone else revoked** shows the same callout in a confirmation: `Restore link to "q4-report.pdf"?` and "Sam Lee revoked this link 4 minutes ago. The audit log records that you restored it." `revoked_by` names the person.
- **The owner is not told by Parcel.** There is no notification. The link's History and the project's Activity show who did what, and no text promises more.
- **The link's page** of someone else's link has one `caption` line under the address: "Jon Abel's link. The audit log records what you change here." A person who can read it and not change it reads: "Jon Abel's link. You can read it and not change it."

**Create link.** The primary button opens a menu, as "Upload" does in the bucket browser:

| Item | Leads to |
| --- | --- |
| From an object in a bucket | The dialog below, with a field to choose the object |
| Upload files | The file chooser, then a quick share ([section 15.26](#1526-quick-share)) |
| Paste from the clipboard | A quick share that waits for a paste. `Ctrl V` on this page does the same |
| Write a text snippet | The snippet dialog of section 15.26 |

"Create share link" in the row menu of the bucket browser, in the inspector and on object details opens the same dialog with the object fixed. The command palette offers "Create share link", "Share from the clipboard" and "Write a text snippet".

```text
Create link

Object    ▣ builds/parcel-1.4.2-linux-amd64.tar.gz · 48.1 MiB
          release-artifacts · Private. The link opens this object only. The bucket stays private.

Expires                               Download limit (optional)
[ In 30 days                     ▾ ]  [          ]
Stops working on 26 Jan 2027, 14:02 UTC. The object stays in release-artifacts.
web-assets allows at most 90 days.

Password (optional)
[                                  Show ]

☐ Show my name on the page
☑ Let chat apps show a preview

                                                Cancel   [ Create link ]
```

A dialog of `--pc-layout-dialog-md` with six fields. **0.9.** It reads the project's sharing settings when it opens ([section 15.37](#1537-sharing-policy-and-settings)), and they are never older than a minute, as `public_sharing` is.

| Field | Rules |
| --- | --- |
| Object | Opened from an object: a fixed line with tile, key, size, bucket and visibility. Opened from Sharing: a bucket select and a combo box that finds objects by the start of their key. A folder cannot be chosen. An object under review or quarantined cannot be shared, with the reason of section 15.21. An object that waits for its scan can, with the line "The link opens when the scan finishes." |
| Expires | **0.9.** In 1 hour, In 1 day, In 7 days, In 30 days, On a date, Never. The period of "Links expire after" is chosen, and joins the list when it is none of these. A period longer than the person may choose is not in the list, and neither is "Never" while a limit applies. "On a date" shows a date and a time field, names the time zone, and takes no date beyond the limit: "Later than web-assets allows. The latest is 27 Mar 2027, 14:02 UTC." "Never" is a labelled choice, with "This link works until someone revokes it." |
| The lines under Expires | **0.9.** First the absolute time and what happens then: "Stops working on 26 Jan 2027, 14:02 UTC. The object stays in release-artifacts." Then, while a limit applies, the limit and its level: "web-assets allows at most 90 days." or "acme allows at most 90 days." The level is the one `sources` names for the rule that sets the limit |
| Download limit | A whole number from 1. Empty means no limit. Help: "Showing the file counts as a download. A link with a limit opens as a download page, and a chat app gets no picture." |
| Password | Empty means none. At least 8 characters, with show and hide and paste. Help: "Parcel cannot show it again. Send it apart from the link." **0.9.** Where a link must have a password, the label is "Password" without "(optional)", and a line under the help carries the `lock` icon: "Required by acme." The button does not send an empty one. A link must have one where the most open value the person may choose is "Anyone with the link and the password" ([section 15.37](#1537-sharing-policy-and-settings)): the settings require a password, or members have no choice and new links open with one. The level is the one `sources` names for `visibility`. Where "New links open for" is "Anyone with the link and the password" and the person may choose, the label is also "Password", and one checkbox under the field, unticked, reads "Create without a password". The request always names `visibility`: `password` with a password and `public` without, so the server never has to guess which the person meant. **0.13.** While the field holds a password, one more `caption` line stands under the help: "While this link is active, signed URLs that download this object stop working. They would open it without the password." It also stands in Edit when a link gets its first password. No number is given, because the server counts no signed URLs. |
| Show my name on the page | Unticked. Help: "Visitors read: shared by Mira Okafor." |
| Let chat apps show a preview | Ticked. It sends the file's name as the title. Title, description and colour are set on the link's page. With a password it is unticked and disabled: "A link with a password gives chat apps nothing." |

- The address of a link is the server's and cannot be chosen (open decision 22).
- **0.9.** The person needs `shares.create` and `object:read` for the object: everyone with the link can read it.
- **0.9.** The dialog has no field for names or folders: the object exists, and a link moves nothing.

Once the link exists, the result replaces the form in the same dialog and focus moves to "Copy link":

```text
Link created

https://files.acme.dev/s/Xk3pQ9aT2mLd                            [ Copy link ]
Stops working on 26 Jan 2027, 14:02 UTC · no password · no download limit

Open link details                                                        Done
```

**0.11.** "Copy link" is the primary button, because focus lands on it and `Enter` copies. "Done" is a default button.

The password is never repeated. A link whose file waits for its scan shows the status label "Awaiting scan" and "The link opens when the scan finishes."

| Answer | Design |
| --- | --- |
| Pending | The button is pending and keeps its width. "Creating link" is announced |
| `409` `object_under_review`, `403` `object_quarantined` | The reason of section 15.21 under the object line. The button is disabled |
| `403` `public_exposure_blocked` | "Not created. The operator of this instance does not allow share links at the moment." The form keeps its values |
| `422` `share_policy_violation` | **0.9.** The settings changed after the dialog opened. A `caution` callout, "Not created. The sharing settings of web-assets changed.", and under each field the server names in `errors` its sentence from the table below. The dialog reads the settings again, and the form keeps what still fits |
| The object is gone | "This object no longer exists." under the object line |
| `403` `permission_denied` | Names the missing permission and who can grant it |
| No response | "Parcel got no answer. The link may have been created. Check the list before you try again." A repeated request makes a second link, so the dialog never sends one by itself |

**0.9.** The server's refusal names a field and gives a reason. The interface has one sentence for each, and shows the server's own `detail` for a field it does not know.

| `field` in `errors` | Under | Sentence |
| --- | --- | --- |
| `expires_at`, `expires_in_seconds` | Expires | "Longer than web-assets allows now. The longest is 30 days." The period is read from the settings again, never from the refusal |
| `password` | Password | "A password is required now." |
| `visibility` | The button | "Share links are turned off in web-assets." |
| `naming`, `folder`, `date_pattern` | The field of that name, in a quick share and in the set-up of an upload tool | "Names and folders are fixed now." |
| `share_expires_in_seconds` | "Links from this key expire after" | "Longer than web-assets allows now. The longest is 30 days." |

**The link's page**

```text
acme / web-assets / Sharing / dashboard-error.png                       [ Copy link ]  [ Edit ]  [ Revoke ]

▣ dashboard-error.png   ✓ Active
https://files.acme.dev/s/Xk3pQ9aT2mLd  ⧉    Open page ↗

▣ shares           →   ▣ /s/Xk3pQ9…     →   anyone with the link
  bucket · Private       link · Active        until 3 Jan 2027

Downloads  14
Counts every time the file was sent, also for the picture on its page and in a chat app's preview.
──────────────────────────────────────────────────────────────────      Object         2026-12/dashboard-error.png  ⧉
History                                                                 Bucket         shares · Private
27 Dec 2026, 16:40 UTC   ◔ Mira Okafor changed the expiry               Size           1.2 MiB
27 Dec 2026, 14:02 UTC   ◔ Mira Okafor created the link                 Type           image/png
                                                                        Scan           Nothing found
Link preview                                               Edit         File address   https://files.acme.dev/s/…/raw  ⧉
Title         dashboard-error.png                                       Expires        3 Jan 2027, 14:02 UTC
Description   —                                                         Limit          None
Colour        —                                                         Password       None
                                                                        Sender         Hidden
                                                                        Owner          ◔ Mira Okafor · you
                                                                        Created        27 Dec 2026, 14:02 UTC
```

- **Title block.** A 40 px tile, the object's name in `title-1` and the status badge. Under it `url` whole, in `code`, with a copy button, and "Open page", which opens the visitor's page in a new tab.
- **Route line** ([section 11.15](#1115-route-line)): the bucket with its visibility, the link with its status, and who can open it. For a protected link the last step reads "anyone with the link and the password". When the link does not open, the last step carries the status label and reads "Nobody".
- **Access figures come from the server and from nowhere else.** Today that is one figure: `downloads`, as a count or as "2 of 5" with a 4 px bar. It is an inline figure, a label in `caption` and a value in `title-2`, and the `caption` line under it says what the server counts. A figure the server does not report is absent. It is never a zero, a dash or an estimate. **0.9.** "Last download" follows it as a second figure, from `last_downloaded_at`, relative with the absolute time in the tooltip, and absent while it is null. Wrong passwords are not counted: the History line "Too many wrong passwords" says that someone is guessing.
- **No chart.** The server reports no downloads per day. A chart is drawn only when it does, by the rules of [section 15.12](#1512-analytics).
- **Nothing about visitors.** The page shows no address, country, referrer or browser. **0.9.** The server confirmed that it keeps none, so one more `caption` line says so: "Parcel does not record who downloaded."
- **History** is the link's events from the audit log as a dated list, newest first, in plain words: created the link, changed the expiry, set a password, removed the password, changed the download limit, revoked the link, restored the link. **0.9.** An event whose `administrative` is true ends with "· not the owner" in `text-tertiary`: "Sam Lee revoked the link · not the owner". The two events without a person read "Download limit reached" and "Too many wrong passwords". A person who may not read the audit log has no History, and one line says so in the words of [section 15.16](#1516-activity).
- **Facts rail**, 320 px wide at `xl` and under the main column below that. "Object" is a link to the object. "Scan" follows section 15.21. "File address" is `file_url`, the file itself. **0.9.** "Owner" is `owner`, as in the table, and is on the page for everyone. A revoked link adds "Revoked by", from `revoked_by`.
- **Link preview.** What a chat app receives: title, description and colour, or the one word "Off". "Edit" opens a dialog with "Let chat apps show a preview", Title, Description and Colour. An empty title uses the file's name. Colour is a field for a hex value in `code` with a 16 px square of that colour beside it. It is data for the chat app and paints nothing in Parcel.
- **Edit** opens the form of "Create link" without the object, which is shown as text. A link with a password has "Change password" and "Remove password" in place of the field, with the line "A new password closes the link for everyone who opened it with the old one." A later expiry or a higher limit makes an expired or used-up link work again. A revoked link has no Edit. **0.9.** The settings of the moment count for two changes only: a later expiry, and a removed password. The longest lifetime counts from the day the link was created, so the line under Expires reads "The latest is 26 Jan 2027, 14:02 UTC: 30 days after this link was created." Where a password is required, "Remove password" is absent, with the locked line "Required by acme." A link that is older than a rule keeps what it has until someone changes one of these two.
- **A link follows its object.** When the object is replaced, the link opens the new content once it has been checked. When the object is deleted, the link ends, and a new object under the same key does not bring it back. The upload conflict dialog and the delete confirmation of the bucket browser each gain one line where the server reports the number (question 27): "2 share links open this object and will open the new file." and "2 share links open this object and will stop working." **0.9.** Only a person with `shares.read.all` gets the whole number. With `shares.read.own` the list holds their own links, and the lines read "2 of your share links open this object…". Without either the line is absent.

**Revoke**

- Revoking acts at once and offers Undo, as [section 11.4](#114-dialog-and-sheet) asks wherever undo is real. The toast reads `Revoked link to "dashboard-error.png"` with "Undo". **0.9.** That holds for a link the person owns. Someone else's link asks first, as "Someone else's link" describes, and its toast reads `Revoked Jon Abel's link to "q4-report.pdf"`.
- **0.9.** Undo needs the permission to change the link, which a role may lack while it can revoke. Then the toast has no Undo, and revoking asks first, also for the person's own link: `Revoke link to "dashboard-error.png"?` and "It stops working at once. You cannot restore it." Its button is `danger-solid`.
- **Undo works for 10 minutes**, which is longer than a toast stays. While `revoked_at` is less than ten minutes old, the row's menu and the link's page offer "Restore link", and the page carries a neutral callout: "Revoked 2 minutes ago. It can be restored until 14:12." **0.9.** When someone else revoked it, the callout names them, "Revoked 2 minutes ago by Sam Lee.", and "Restore link" is there only for a person with `shares.update.all`.
- A restored link has the limits it had. Someone who entered its password before enters it again.
- After ten minutes the server answers `409` `share_revoked`, and the line reads: "This link was revoked more than 10 minutes ago and cannot be restored. Create a new link." "Restore link" is then gone.
- Several at once ask first, because twelve links are not one slip: `Revoke 12 links?` gives how many of them are active and their downloads in total. Its button reads "Revoke 12 links", the result has a line per link, and the toast's Undo restores all of them. **0.9.** It also says how many are the person's own and whose the others are, as "Someone else's link" describes.
- A download that is already running is not cut off, and the dialog for several says so.

**The instance closes share links.** Share links follow signed links: they are open while `public_sharing.signed_links` is true. While it is false, the Links tab carries one `caution` callout under the tabs: "Share links are closed. The operator of this instance does not allow share links at the moment. Visitors read that the file is not available." "Create link" is disabled, with that reason as its description, and so is "Create a share link" in a quick share. Everything else follows section 15.21: the value is never older than a minute, nothing is disabled on a guess, and the operator is given no motive.

**Share links are off.** **0.9.** An organization or a project can turn share links off for itself: "New links open for" is "Members only" and members have no choice ([section 15.37](#1537-sharing-policy-and-settings)). This is not the instance's closing, and it reads differently.

| | The instance closes share links | The organization or the project turns them off |
| --- | --- | --- |
| Links that exist | Stop opening until the instance allows them again | Keep working. The rule counts for new links |
| Callout under the tabs | `caution`: "Share links are closed. The operator of this instance…" | Neutral, with `info-circle`: "Share links are turned off in web-assets. Uploads stay private, and the links that exist keep working. Set by acme." |
| "Create link", and "Create a share link" in a quick share | Disabled, with the reason | Disabled, with "Share links are turned off in web-assets." The uploads of a quick share work and stay private |
| Who can change it | The operator. No name and no motive is given | The level the callout names. Its name is a link to the settings for a person who may open them |

**Who may do what.** **0.9.** This table replaces the row "Permission denied" of version 0.8. An action a role can never take is absent. An action that a rule or a state blocks is disabled, with the reason beside it.

| Missing | What the person meets |
| --- | --- |
| Every `shares.*` | No Sharing in the sidebar, and no "Create share link" anywhere. A direct address shows the permission-denied state of section 13: it names `shares.read.own` and who can grant it |
| `shares.create` | No "Create link" button, no "Create share link" on an object, no command in the palette, and no Settings tab unless the person manages the settings. A paste or a drop on the page does nothing. The list and the person's own links stay |
| `object:write`, while `shares.create` is held | "Create link" offers "From an object in a bucket" alone. The three ways to upload are absent, and so is the form of Upload tools, with one line that names `object:write` |
| `shares.read.all` | The person's own links, under "Your links". The page of someone else's link answers `404`, and the page shows the neutral not-found text of section 13 and names no permission: the server does not say whether the link exists |
| `shares.read.own` and `shares.read.all`, while `shares.create` is held | "Create link" and the result with its address work. The list is replaced by one line: "You can create links. Reading them afterwards needs `shares.read.own`." with who can grant it |
| `shares.update.own` | No Edit and no "Edit" of the link preview on the person's own links. Revoking asks first, because Undo needs this permission |
| `shares.revoke.own` | No Revoke on the person's own links, and no checkboxes |
| `shares.update.all`, `shares.revoke.all` | The rows of other people have no Edit, or no Revoke and no checkbox. Their page says "You can read it and not change it." |
| `shares.settings.manage` | The Settings tab is read only for a person with `shares.create`, and absent for everyone else ([section 15.37](#1537-sharing-policy-and-settings)) |
| `object:read` for the object | "Create share link" is absent on that object. In the dialog opened from Sharing, the object cannot be found |
| A permission that was taken away while the page was open | The server's `403` `permission_denied`, in place: in the dialog or on the row, with the permission it names and who can grant it. The list reads again |

| State | Design |
| --- | --- |
| Loading | Skeleton of the tabs, the toolbar and eight rows |
| Empty, first use | A 56 px coral tile with `link-2`. "No share links yet". "A share link opens one object for anyone who has it, until it expires or you revoke it." Primary "Create link", and one line that points to Upload tools. **0.9.** For a person who sees only their own, the title is "You have no share links yet" |
| Empty, no results | **0.9.** "No link matches these filters." and "Clear filters" |
| Error, offline, suspended | Section 13 |
| Permission denied | **0.9.** The table "Who may do what" above |
| Pending | A revoked row shows "Revoked" with a spinner until the server confirms, and goes back with its error when it refuses |

### 15.26 Quick share

**Question:** How do I turn what I have in front of me into a link, now? **Template:** a dialog, in the Sharing area. Phase 2.

Three ways in, one dialog. Each sends to one bucket and gets a link back, through the request that ShareX uses too. Nothing is uploaded before the person has seen what it is and pressed the button: a clipboard can hold something its owner forgot.

| Way in | Starts with |
| --- | --- |
| **Paste.** `Ctrl V` or `⌘ V` anywhere on the Sharing page outside a text field | The dialog, holding what was pasted |
| **Drop.** Files dragged onto the Sharing page | The whole work area shows `accent-subtle`, a dashed `accent-border` and the label "Drop to share from shares". Then the dialog, holding the files |
| **Menu.** "Upload files", "Paste from the clipboard" and "Write a text snippet" under "Create link" | The file chooser, the waiting state below, or the snippet dialog |

"Paste from the clipboard" in the menu opens the dialog in a waiting state: one line, "Press Ctrl V to paste a picture, a file or text.", and on a coarse pointer a text field labelled "Paste here". **0.12.** On a coarse pointer the line reads "Paste a picture, a file or text into the field.", because a phone has no key chord. The dialog reads a paste and never asks the browser for the clipboard by itself.

```text
Share from the clipboard

┌────────┐  Pasted picture
│ thumb  │  PNG image · 1.2 MiB
└────────┘
Goes to      shares / screenshots / YYYY-MM · Private           Change
File name    (•) Random    ( ) Keep the name
Expires      [ In 30 days               ▾ ]
             Stops working on 26 Jan 2027, 14:02 UTC. The object stays in shares.
Password (optional)
[                                  Show ]
☑ Create a share link

                                   Cancel   [ Upload and create link ]
```

**0.9.** The dialog reads the project's sharing settings when it opens ([section 15.37](#1537-sharing-policy-and-settings)). Each control starts at the value that applies, and a rule that leaves no choice replaces its control with the locked line of that section:

```text
File name    🔒 Random
             Set by acme.
```

- A dialog of `--pc-layout-dialog-md`, titled "Share from the clipboard" or "Share 3 files".
- **What it holds.** One file: a thumbnail of 96 px drawn from the file in the browser for a picture, otherwise a 56 px tile, with the name, kind and size. Several files: a table of name, kind and size, with a remove button per row and the total under it.
- **Goes to.** **0.9.** The bucket of "Quick shares go to", with its visibility, and after it the folder the settings name, with the letters of "Folder by date" in `code` where one is set. The dialog does not work out today's folder: the server names it, in UTC, and the result shows the key. "Change" opens a select of the buckets the person may upload to, for this upload only. Nothing is remembered in the browser any more: the bucket is the project's setting, and the popover of "Change" says where it is set. While members have no choice of names and folders, the folder is part of the fixed line and only the bucket can change.
- **File name.** **0.9.** The radio starts at the project's "File names". "Random": the server stores the file under twelve random characters and its extension, so the name it had is shown to nobody. "Keep the name" shows the name in a field, editable for one file. Nothing is ever replaced: a kept name that exists is refused, and the row says so. While members have no choice, the radio is the locked line.
- **Expires** and **Password** follow the create dialog of [section 15.25](#1525-sharing), with its limit, its required password and its two lines under Expires. A download limit and the link's preview are set on its page afterwards.
- **"Create a share link"** **0.9.** is ticked unless "New links open for" is "Members only". Unticked, the upload is private: the button reads "Upload", Expires and Password are hidden, and the result says where the object is. Where the settings are "Members only" and the person may choose, the box is unticked and can be ticked. Where share links are off it is unticked and disabled, with the reason of section 15.25.
- **What is sent.** **0.9.** The upload carries what the dialog shows, also where that is the project's own value. When the settings changed in between, the server refuses and the dialog says what changed. A file is never stored under a rule the person did not see.
- **Pasted text** becomes a snippet and opens the snippet dialog, filled in. A pasted address is text like any other: Parcel never fetches an address someone pastes.
- **A project with no bucket chosen yet** gets the select first, with the line "Choose where quick shares go." **0.9.** A person with `shares.settings.manage` also gets the link "Set a bucket for everyone", to the Settings tab.

**Upload.** The files run in the transfers dock like every upload, with the same progress and retry. The dialog shows the rows of its own batch. "Continue in the background" closes the dialog and leaves the rows in the dock. The link of a file exists when its upload finishes, also after the dialog was closed. A file too large for one request uploads in parts, as in the bucket browser, and gets its link when it is complete. Leaving the page asks first, as for any transfer.

```text
Link created

https://files.acme.dev/s/Xk3pQ9aT2mLd                            [ Copy link ]
Stops working on 26 Jan 2027, 14:02 UTC · no password

Open link details                                                        Done
```

- The result replaces the form, and focus moves to "Copy link", so `Enter` copies. The dialog does not write to the clipboard by itself. **0.11.** "Copy link" is the primary button and "Done" is a default button, as in section 15.25.
- Several files: a table of name and address with a copy button per row, and "Copy all links", which copies one address per line. **0.12.** When every file got its link, "Copy all links" is the primary button and "Done" a default button, as for one link.
- **0.12.** The title of a finished batch says how it ended. Every file got its link: "Link created", or "Links created" for several. Some did and some failed: the count, "2 of 3 shared". None did: "Not shared yet".
- A row that finished in the dock after the dialog was closed carries a quiet "Copy link" button, and the Links tab offers its "1 new" control.
- A private upload ends with "Uploaded to shares" and the link "Open in bucket".

**Text snippet**

```text
Write a text snippet

Text
┌──────────────────────────────────────────────────────────────────────┐
│                                                                      │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
1.4 KiB
Name (optional)  [                              ]     Goes to  shares · Private   Change
Expires   [ In 30 days               ▾ ]              Password (optional) [            Show ]
☑ Create a share link

                                   Cancel   [ Save and create link ]
```

- A dialog of `--pc-layout-dialog-lg`. The text field is in `code`, 16 lines high, and scrolls beyond that. Focus starts in it.
- `Tab` moves focus out of the field, as everywhere. The field is not a code editor: no line numbers, no colours, no completion.
- A snippet is an ordinary object, stored as text. Without a name the server gives it a random one. A name decides nothing about how it is shown: a visitor always gets it as text ([section 15.11](#1511-public-share-page)).
- The line under the field gives the size. Above the instance's limit for one upload it takes the `danger` tone, with "Too long by 2.1 KiB.", and the button is disabled.
- Closing a dialog that holds text asks first: "Discard this snippet?"

| State | Design |
| --- | --- |
| Nothing usable was pasted | "The clipboard holds nothing Parcel can share. Paste a picture, a file or text." The dialog stays in its waiting state |
| The browser gave no file for the paste | The same sentence, and "Use Upload files." as a link that opens the file chooser |
| A file of a refused type, or too large for the instance | Its row says so before the upload, in the words of [section 15.21](#1521-moderation-states-in-the-workspace), and is left out. The others go ahead |
| `412` `object_exists` | The row reads "An object with this name exists. Nothing was replaced." with "Use a random name", which sends it again |
| Bucket over its quota | A `danger` callout with the figures. The button is disabled with that reason |
| Share links closed by the instance | "Create a share link" is unticked and disabled, with the reason of section 15.25. The upload itself works |
| Share links turned off by the organization or the project | **0.9.** The same, with the other reason of section 15.25 |
| `422` `share_policy_violation` | **0.9.** Nothing was stored. The row says so with the sentence for the field the server names ([section 15.25](#1525-sharing)), the dialog reads the settings again, and the other rows wait until the person presses the button once more |
| An upload fails | Its row says why and keeps its retry, as in the dock. Finished rows keep their links |
| The link fails after an upload in parts | The row reads "Uploaded. The link was not created." with the server's reason and "Create link", which opens the create dialog for that object |
| No permission to upload here | **0.9.** The dialog names the permission the server names, `shares.create` or `object:write`, and who can grant it |
| Offline | The button is disabled with "Connection lost." What was pasted or typed is kept |

- **Keyboard.** Every way in has a path without a drag and without a paste: the file chooser and the snippet dialog. `Esc` closes a dialog that holds nothing.
- **Announcements.** "Pasted 1 picture", then the progress at the start, at each quarter and at the end, then "Link created".
- **Phone.** A sheet from the bottom edge. Drop is absent, and the menu is the way in.

### 15.27 Upload tools

**Question:** How do I make my screenshot tool send captures here and hand me a link? **Template:** Form, then a List. **Route:** `/:org/:project/sharing/tools`. Phase 2.

A desktop tool uploads with an **upload key**: an API key that is limited to one bucket and carries `shares.create` alone (**0.9**; it was `share:upload`). It can add new files there and gets their links. It cannot list, read, replace or delete anything, and it cannot read, change or revoke a link. Each device gets its own, so one can be revoked without touching the others.

```text
acme / web-assets / Sharing
Links     Upload tools     Settings

Set up a device
Tool           [ ShareX | Flameshot | cURL ]
Key name       [ ShareX on desk-pc                         ]
Bucket         [ shares                                 ▾ ]
Links expire   [ Follow the project: 30 days now        ▾ ]     Kept with the key. It can be changed later.
File names     [ Follow the project: Random now         ▾ ]
Folder         [ Follow the project: screenshots / YYYY-MM ▾ ]
After upload   [ Follow the project: a share link now   ▾ ]     Download limit (optional)  [        ]
Key expires    [ In 1 year                              ▾ ]
This key can add files to shares and gets a link for each. It cannot list, read, replace or delete anything.
"Follow the project" means the sharing settings of web-assets as they are at each upload.

                                                                     [ Create key and set-up file ]

Upload keys of this project
Name                 Key          Bucket    Created by       Links expire          Last used    Expires      Status       ⋯
▣ ShareX on desk-pc  pcl_8fk2…    shares    ◔ Mira Okafor    30 days · project     3 min ago    in 364 d     ✓ Active     ⋯
▣ Flameshot laptop   pcl_x02m…    shares    ◔ Jon Abel       7 days · this key     Never        in 12 d      ⚠ Expiring   ⋯
```

**The form**

| Field | Rules |
| --- | --- |
| Tool | A segmented control of three names: ShareX, Flameshot and cURL. **0.11.** The segments carry no icon, since two segments of three with one would look uneven. The `monitor` icon stays on the tile of a key in the table below. The marks of ShareX and Flameshot are trademarks ([section 9.6](#96-ecosystem-marks)) and are not used |
| Key name | Required. Filled in with the tool's name. It is the name in every list of keys and in the audit log |
| Bucket | A select of the project's buckets. **0.9.** The bucket of "Quick shares go to" is chosen, where the project has one |
| Links expire | **0.9.** A select. "Follow the project: 30 days now" is chosen and stores nothing with the key, so the project's "Links expire after" counts at each upload. The other choices are the periods of the create dialog of [section 15.25](#1525-sharing), up to what the person may choose, and "Never" where no limit applies. A choice is kept with the key as `share_expires_in_seconds` and is not written into the set-up file. The line under the field names the limit, as in the create dialog |
| File names | **0.9.** A select: "Follow the project: Random now", "Random", "Keep the name". With a kept name an upload whose name exists is refused, and the tool shows the server's message |
| Folder | **0.9.** A select: "Follow the project", with the project's folder and the letters of its "Folder by date", "The top of the bucket", and "Another folder", which shows a field in `code` and a second select for "Folder by date" |
| After upload | **0.9.** A select: "Follow the project: a share link now", "A share link" (`public`), "A share link with a password" (`password`), "A private file" (`members`). With a private file the tool gets back the object's address in the web app, which asks for a sign-in, and "Links expire" and "Download limit" are hidden |
| A link that needs a password | **0.9.** No field. A set-up file never holds a link's password, and neither does the script or the command. Where a link needs one (required by the settings, or "After upload" is "A share link with a password"), one line in the `caution` tone with `warning` stands under "After upload": "Links from this device need a password. You add it on the device, and the next step says where." The reveal sheet then has that step: for ShareX, the header `X-Share-Password` in its uploader. For Flameshot and cURL the script and the command read it from `$PARCEL_SHARE_PASSWORD`. Every link from the device opens with that one password. An upload without it is refused, and the tool shows the server's message |
| Download limit | As in the create dialog of section 15.25 |
| Key expires | Must be chosen, as for every key: 30 days, 90 days, 1 year or "No expiry", which is a labelled choice. It is the end of the key. "Links expire" is the end of each link. The two fields never share a row or a label |
| The sentence under the fields | Reads back what the key can do. It always ends with what it cannot do |

- **0.9. Three places hold what a device does**, and the form says which. In place of the 0.8 line that every choice travels in the set-up file, two `caption` lines stand under the form: the sentence about "Follow the project" in the sketch, and "Any other choice is written into the set-up file and stays with the device until it is set up again."

| Choice | Kept | Changed by |
| --- | --- | --- |
| "Follow the project" | Nowhere. The server applies the project's settings at each upload | The Settings tab, for every device at once |
| Links expire | With the key, on the server | "Change link expiry" in the table |
| File names, Folder, After upload and Download limit, when they are not "Follow the project" | In the set-up file on the device | Setting the device up again, and revoking the old key |
| The password of the links | On the device only, added by the person | On the device |

- **0.9. While members have no choice** ([section 15.37](#1537-sharing-policy-and-settings)), "File names" and "Folder" are the locked line, "Set by acme.", and nothing about them is written into the file. "After upload" offers nothing more open than the settings allow.
- **0.9. A set-up outlives the rules it was made under.** When the settings later forbid what a file asks for, the server refuses each upload with `422` `share_policy_violation`, and the tool shows its sentence. A lifetime kept with a key is not refused: the server gives such a link the longest lifetime the settings allow. The review of a change to the settings says both before it is saved.
- **0.9.** The person needs `api_key:create` and `shares.create`, and a role that may write objects: an upload is refused without `object:write`.

**Reveal once.** "Create key and set-up file" opens the sheet of [section 15.13](#1513-api-credentials):

```text
Save this now. It cannot be shown again.

[ Download parcel-web-assets.sxcu ]      This file contains the key. Keep it like a password.

Then
1. Open the file. ShareX offers to add "Parcel · web-assets" as an uploader.
2. Take a screenshot. The link is in your clipboard.

☐ I have stored the file.                                         [ Done ]
```

- The sheet cannot be closed by the scrim or `Esc`. "Done" is enabled after the box is ticked. Nothing on it moves.

| Tool | What the sheet holds |
| --- | --- |
| ShareX | The uploader file, as the server returns it with the key inside. One download button, and no separate key |
| Flameshot | A shell script that passes a capture on to the upload request, built in the browser from the new key. One download button, and the key as a second row for those who want to write their own script |
| cURL | The key, shown once, and the command in a code block with the placeholder `$PARCEL_UPLOAD_KEY`, never the key ([section 11.13](#1113-code-and-commands)) |

- **A file that holds the key says so**, beside its button, in the `caution` tone with the `warning` icon.
- **The steps under "Then"** are written for the tool's current release and tried against it before the page ships. The brief fixes their place and their number, at most three, and not their words. A step that was not tried is not shown.
- The file's name carries the project's slug and never the key.

**The table** lists the keys of this project that are limited to a bucket and carry `shares.create` (**0.9**). They are ordinary API keys and also stand in Organization, API credentials, with the bucket under "Limited to".

- Columns: name with a 20 px tile and `monitor`, the prefix in `code-small`, bucket, created by, links expire, last used, expires, status. The words and the caution rules are those of section 15.13.
- **0.9. Links expire.** The lifetime of the links this key creates, and after it in `text-tertiary` where it comes from: "7 days · this key" for a key with its own, "30 days · project" or "30 days · acme" for a key that follows. A key whose own lifetime is longer than the settings now allow keeps its period in the cell, with the `warning` icon and the tooltip "This key asks for 1 year. web-assets allows 90 days, and the limit wins." A link's own expiry stays in the Links tab, and this column never says when a link ends.
- "Last used" is the only sign that a device works. A new key reads "Never" until its first upload arrives. The page claims no connection it cannot see.
- **Row menu.** **0.9.** "Change link expiry" first, for the key's creator and for a person with `shares.settings.manage`. Then Rotate, which follows section 15.13 and shows the new key once, with the line "Put it into the tool's set-up, or set the device up again." Then Revoke, in `danger-text`, with the confirmation of that section.
- Opening a row leads to the key's page of section 15.13, with its events.

**0.9. Change link expiry** is the dialog of [section 15.13](#1513-api-credentials), the same from this table, from the list of credentials and from the key's page:

```text
Link expiry of "ShareX on desk-pc"

Links from this key expire after
[ 7 days                                   ▾ ]
web-assets allows at most 90 days.
Counts for links this key creates from now on. Links that exist keep their expiry. No object is deleted.

                                              Cancel   [ Save ]
```

| State | Design |
| --- | --- |
| No bucket in the project | In place of the form: "Upload tools need a bucket to send to." and "Create bucket" |
| No permission to create keys | The form is absent. One line names the permission and who can grant it. The table stays for those who can read keys |
| No upload keys | The form, and under it one line: "No device is set up yet." No tile and no second button |
| Share links closed by the instance | The `caution` callout of [section 15.25](#1525-sharing) under the tabs, and under "After upload": "While share links are closed, an upload that asks for a link is refused and stores nothing." |
| Share links turned off by the organization or the project | **0.9.** The neutral callout of section 15.25 under the tabs. "After upload" is the locked line "A private file", with "Set by acme." |
| `422` `share_policy_violation` on "Create key and set-up file" | **0.9.** No key was made. The sentence for the field the server names stands under that field ([section 15.25](#1525-sharing)), and the form reads the settings again |
| A key's bucket was deleted | The row's status is "No bucket", `danger`, and its menu offers only Revoke |
| No answer after "Create key and set-up file" | For all three tools: "Parcel got no answer. A key may have been created. Revoke it in the table, then make a new one." The request carries an `Idempotency-Key`, but a repeat answers `409` `idempotency_secret_not_replayable` and never shows the key again (question 29) |
| Loading, error, offline, suspended | Section 13 |

- **Phone.** The form is one column. The table keeps name and status, and the rest is in the row's expansion.

### 15.28 S3 access

**Question:** How do I point an S3 tool at this bucket? **Template:** none of its own. A dialog on a bucket, and a kind of credential in [section 15.13](#1513-api-credentials). Phase 2.

Parcel answers S3 clients on an endpoint of its own ([S3 compatibility](../storage/s3-compatibility.md#parcel-as-a-server)). An S3 access key is a credential of its own kind, with its own list. It signs requests to the S3 endpoint, and Parcel's API does not accept it. It has two halves: an access key ID, which is an identifier and stays readable, and a secret access key, which is shown once.

Since version 0.10 this section follows the server's answer to question 31. The answer is on the branch `feat/s3-endpoint-attached-buckets` and reaches `packages/contracts/openapi.yaml` when the branch is merged.

**What version 0.10 changes**

| Version 0.8 | Version 0.10 |
| --- | --- |
| Region `parcel` | The server's `region`, today `us-east-1` |
| The entry is absent where the server does not say whether the endpoint is on | `s3` of `GET /auth/config` says it: an object, or `null` while the endpoint is off. The entry is always there |
| An S3 key has the scopes of an API key and its limit to one project | Its own request and its own four scopes, limited to a project or to a bucket |
| S3 keys are rows of the API key list | Two lists, shown as one table with the column "Kind" |
| Rotate gives a new secret or a new pair | There is no Rotate. The key's page says what to do |
| Tabs for AWS CLI, rclone and mc | Five tabs: AWS CLI, rclone, restic, mc and s3cmd |
| State "Not configured" | State "Endpoint off", read from `s3` |

**Requests**

| What | Request | Needs |
| --- | --- | --- |
| Endpoint, region, addressing | `GET /auth/config`, field `s3` | Nothing. `null` while the endpoint is off |
| The keys | `listS3Keys`, `GET /orgs/{org}/s3-keys`, newest first, with a cursor | `api_key:read` |
| Create | `createS3Key`, `POST /orgs/{org}/s3-keys`, with an `Idempotency-Key` | `api_key:create`, in a signed-in session |
| Revoke | `revokeS3Key`, `DELETE /orgs/{org}/s3-keys/{s3_key_id}` | The creator. Someone else's key needs `api_key:revoke` |

**Connection details.** "Connect with S3" is in the bucket's menu and in the row menu of the bucket list. It opens a dialog of `--pc-layout-dialog-md`:

```text
Connect to "release-artifacts" with S3

Endpoint     https://s3.storage.acme.dev            ⧉
Region       us-east-1                              ⧉
Bucket       release-artifacts                      ⧉
Addressing   Path style

[ AWS CLI | rclone | restic | mc | s3cmd ]
  …the tool's configuration for this bucket…                    ⧉

You need an S3 access key.                    [ Create S3 access key ]
```

- Endpoint, Region and Addressing are `s3.endpoint`, `s3.region` and `s3.addressing`. Bucket is the bucket's name. Each is a read-only field on `bg-sunken` with a copy button. The interface builds no endpoint and guesses no region.
- Addressing reads "Path style" for `path`, the only value. It is text with no choice and no copy button. Under it, in `caption`: "Virtual-hosted style also works where the operator has set up a wildcard name. Parcel cannot see whether that is so."
- The tabs are the command-line clients that [S3 compatibility](../storage/s3-compatibility.md#tested-clients) lists as tested, and only those. Each block is complete for this bucket, in path style, with the placeholders `$PARCEL_S3_ACCESS_KEY_ID` and `$PARCEL_S3_SECRET_ACCESS_KEY` in place of the secrets, and is tried against the client before it ships. The two SDKs of that list get no tab: their set-up is code, and the four values above are all it needs.
- On an attached bucket ([section 15.29](#1529-attached-buckets)) one line stands above the tabs: "This bucket is attached. S3 tools can read it and cannot write to it."
- "Create S3 access key" leads to the create page with the kind chosen and "Limited to" set to this bucket. A member without `api_key:create` reads who can in its place.
- **Endpoint off.** While `s3` is `null` the entry stays, and the dialog holds one neutral line in place of the values, the tabs and the button: "The S3 endpoint is not turned on for this instance. Its operator sets it in the server's configuration."

**The key.** The create page of section 15.13 gains a first field, **Kind**, as a radio group with one line under each:

| Kind | Line under it |
| --- | --- |
| API key | "For Parcel's API, the CLI and upload tools." |
| S3 access key | "For S3 tools such as the AWS CLI, rclone and restic. Parcel's API does not accept it." |

While `s3` is `null` the second is disabled with the reason "The S3 endpoint is not turned on for this instance." A create that still meets `409` `s3_endpoint_disabled` shows that sentence in the form's alert.

With "S3 access key" chosen the page holds these fields, and no other:

| Field | Sent as | Design |
| --- | --- | --- |
| Name | `name` | As for an API key |
| What it may do | `scopes` | A checklist of the four S3 scopes, in the server's order: `bucket:read` "List buckets", `object:read` "List and read objects", `object:write` "Upload, replace and copy objects", `object:delete` "Delete objects". At least one |
| Limited to | `project_id` or `bucket_id` | "The whole organization", one project or one bucket |
| Expires | `expires_at` | As for an API key: it must be chosen. "No expiry" is sent as `null` |

- The summary at the foot is built from the checklist and the limit: "S3 tools can list, read, upload and delete objects in release-artifacts." Under it, always: "The key never does more than you may do yourself. When your role changes, the key's rights change with it."
- "Links from this key expire after", the `shares.*` scopes and everything else that belongs to an API key alone are absent.
- The reveal sheet is drawn from the answer `CreatedS3Key`: the key, the secret and `s3`.

```text
Copy the secret now. It cannot be shown again.

Access key ID       PCLAK7Q2M4X6T3B5ZD7F                         ⧉
Secret access key   ••••••••••••••••••••••••••••••••    Show    ⧉
Endpoint            https://s3.storage.acme.dev                  ⧉
Region              us-east-1                                    ⧉

[ Download credentials ]

☐ I have stored the secret.                                      [ Done ]
```

- A repeated create never returns the secret, as for an API key: it answers `409` `idempotency_secret_not_replayable`, and the row "No answer" of [section 15.27](#1527-upload-tools) applies.

**In the credentials table**

- **Two lists, one table.** The page reads `listApiKeys` and `listS3Keys` and shows them in one table, newest first, with the column "Kind" and its filter: API key or S3 access key. Each list is paged on its own. A row is shown only when both lists are loaded as far back as its creation time, so the order never changes when more rows load. With a kind chosen in the filter, only that list is read.
- A row of an S3 key: the kind "S3 access key", the access key ID whole in `code` with a copy button in the column that holds an API key's prefix, "Limited to" with the project or the bucket, and Last used, Expires and Status as for an API key.
- **No Rotate.** The row menu and the key's page have no "Rotate" for an S3 key. It is absent and not disabled, because no request stands behind it. In its place the key's page has one line: "An S3 access key cannot be rotated. Create a new key, then revoke this one." with "Create S3 access key", which opens the create page with this key's scopes and limit filled in.
- **0.22. An S3 access key of a service account** differs in four ways ([section 15.35](#1535-service-accounts)): it is for one bucket and can be for one prefix in it, listing is a scope of its own, it always expires, and it is rotated. It cannot list buckets.
- "Change link expiry" is absent for an S3 key.
- **Revoke.** The confirmation reads: "Requests and presigned URLs signed with this key stop working at once. This cannot be undone." A person revokes their own keys. Someone else's key needs `api_key:revoke`, and without it "Revoke" is absent.
- The caution rules for unused and expiring keys are those of section 15.13.
- **Activity.** `s3_key.create` reads "Created S3 access key" and `s3_key.revoke` "Revoked S3 access key". An upload or a deletion through the S3 endpoint names the key as its actor, drawn as an API key is in [section 15.16](#1516-activity).

| State | Design |
| --- | --- |
| Loading | The dialog opens with skeletons for endpoint, region and addressing. The bucket's name is already there |
| Empty | The filter "S3 access key" with no key: "No S3 access keys." and "Create S3 access key" for a person who may create one |
| Error | "The connection details could not be read.", the request id and "Try again". The tabs are absent, because a block is never drawn around a missing value |
| Endpoint off | The line above in the dialog, and the disabled kind on the create page |
| Permission denied | A member without `bucket:read` never reaches the bucket. A member without `api_key:create` still reads the details. Without `api_key:read` the credentials page is the denied state of section 15.13 |
| Offline | The loaded values stay and are marked stale. "Create S3 access key" is disabled with the reason |
| **0.28.** A tool is refused for a quota | Nothing on this page. The tool is sent `403` `QuotaExceeded` with a sentence that says which quota it was, by its kind and its place ([section 15.36](#1536-usage-and-quotas)) |

### 15.29 Attached buckets

**Question:** Can Parcel show the bucket we already have, and what does it do to it? **Template:** Form, to attach. Afterwards the bucket browser of [section 15.5](#155-bucket-browser). **Route:** `/:org/:project/storage/-/attach`. Phase 2.

An attached bucket is an S3 bucket that exists somewhere else. Parcel keeps a list of its objects and reads them when someone asks. It copies nothing and never writes there: an attached bucket has no mode for writing ([ADR 0002](../adr/0002-storage-abstraction.md#attaching-existing-buckets-without-migration), [S3 compatibility](../storage/s3-compatibility.md#attached-buckets)). The rule of this area is to say exactly what Parcel does with that bucket: it lists and reads, and detaching changes nothing in it.

Since version 0.10 this section follows the server's answer to question 32, on the same branch as section 15.28.

**What version 0.10 changes**

| Version 0.8 | Version 0.10 |
| --- | --- |
| "Read only" and "Read and write", "Change mode", and a test that writes | An attached bucket is always read only. No mode, no tag for one, no write test |
| Five checks | Three: `reach_endpoint`, `list_bucket` and `read_object` |
| "Addressing" as two radio buttons | One checkbox, "Path style", checked |
| SHA-256 "Not calculated" until the first read | An attached object never has a SHA-256 |
| The access key ID among the connection facts | Only its last characters, from `access_key_hint` |
| "Test connection" on a saved bucket | Absent. "Refresh index" tries the connection, and a failure names its reason |
| Index states by guess | `sync_state` and `last_error` |
| The detach dialog counts share links | It counts what `dependents` holds: today the S3 access keys |
| State "Not configured" | Absent. Attaching is always offered. The operator can only narrow which endpoints are allowed |
| Signed URLs, share links and public visibility "as far as the server offers each" | The table "What applies to an attached object" |

**Requests**

| What | Request | Needs |
| --- | --- | --- |
| Test | `testAttachment`, `POST …/attached-buckets/test` | `bucket:create` |
| Attach | `attachBucket`, `POST …/attached-buckets`, with an `Idempotency-Key` | `bucket:create` |
| New credentials | `reconnectAttachedBucket`, `PATCH …/buckets/{bucket}/attachment` | `bucket:update` |
| Refresh index | `syncAttachedBucket`, `POST …/buckets/{bucket}/attachment/sync` | `bucket:update` |
| What a detach ends | `getBucketDependents`, `GET …/buckets/{bucket}/dependents` | `bucket:delete` |
| Detach | `deleteBucket`, `DELETE …/buckets/{bucket}` | `bucket:delete` |

The first four reach the other storage. An organization may send ten of them a minute, together.

**Ways in.** "Create bucket" in Object storage becomes a menu button with two items: "Create bucket" and "Attach a bucket". The command palette offers "Attach a bucket".

```text
acme / web-assets / Object storage / Attach a bucket

Attach a bucket
Parcel lists and reads an S3 bucket you already have. It never writes to it and copies nothing.

Where it is
Endpoint       [ https://s3.eu-central-1.example.com         ]
Region         [ eu-central-1        ]     ☑ Path style
Bucket         [ legacy-media        ]     Prefix (optional)  [ public/            ]

Credentials
Access key ID      [                              ]
Secret access key  [                         Show ]
They need to list the bucket and read its objects. Give them nothing else.
Parcel stores them encrypted and never shows them again.

Name in Parcel
[ legacy-media          ]

Connection test                                                  [ Test connection ]
  ✓ Reach the endpoint         Passed
  ✓ List the bucket            Passed
  ✓ Read one object            Passed

                                                      Cancel   [ Attach bucket ]
```

**The form**

| Field | Sent as | Rules |
| --- | --- | --- |
| Endpoint | `endpoint` | In `code`. An address without a path, such as `https://s3.example.com`, at most 300 characters. Help: "`https` on a public address, unless the operator of storage.acme.dev has listed this endpoint." |
| Region | `region` | In `code`. Starts at `us-east-1`, the server's start value |
| Path style | `path_style` | A checkbox, checked. Help: "Clear it when the storage expects the bucket's name in the host name." |
| Bucket | `bucket` | In `code`, 3 to 255 characters |
| Prefix | `prefix` | In `code`, optional. Help: "Parcel sees only objects under this prefix, and shows their keys without it." |
| Access key ID, Secret access key | `access_key_id`, `secret_access_key` | The secret has show and hide while it is typed and is never returned afterwards. The help names the two rights: `s3:ListBucket` on the bucket and `s3:GetObject` on its objects |
| Name in Parcel | `name` | The bucket's name in this organization, by Parcel's naming rules. Filled in from Bucket until the person changes it. The test does not look at it |

The form has no field for what Parcel may do, and none for visibility. An attached bucket is read only and starts private.

**Connection test**

- "Test connection" sends the form to `testAttachment`, which stores nothing. Parcel lists one object and starts to read it. It never writes.
- The rows are the server's `checks`, in its order. Before the first test each reads "Not run".

| `name` | Row |
| --- | --- |
| `reach_endpoint` | Reach the endpoint |
| `list_bucket` | List the bucket. A pass also says that the credentials were accepted, so they have no row of their own |
| `read_object` | Read one object |

| `result` | Word | Under the row |
| --- | --- | --- |
| `passed` | Passed | Nothing |
| `failed` | Failed | The sentence for `reason` from the table below, then the server's `detail` in `text-secondary` when it has one |
| `not_run` | Not run | The server's `detail` when it has one. A check is not run after a failed one, and `read_object` is not run while the bucket has no object that can be read |

- Each row has a status icon and its word, never the icon alone.
- `detail` is the server's own sentence and never text from the endpoint. The interface shows it as plain text.
- **Reasons.** The same eight values stand in `checks[].reason` of a test and in `errors[0].detail` of a refused attach:

| Reason | Sentence |
| --- | --- |
| `unreachable` | "Parcel could not reach this endpoint over HTTPS with a valid certificate." |
| `private_address` | "This endpoint is on a private network. Only the operator of storage.acme.dev can allow that, in the server's configuration." |
| `endpoint_refused` | "The operator of storage.acme.dev allows only the endpoints on its list, and this one is not on it." |
| `unexpected_answer` | "Something answers at this address, but not as an S3 service does." |
| `access_denied` | "These credentials cannot list the bucket." |
| `bucket_not_found` | "The endpoint has no bucket with this name." |
| `wrong_region` | "The bucket is in another region." |
| `read_refused` | "These credentials can list the bucket but cannot read an object. They need `s3:GetObject`." |

- A reason the interface does not know shows "Parcel could not attach this bucket." and the request id.
- Changing a field under "Where it is" or "Credentials" sets every row back to "Not run".
- **Attach.** "Attach bucket" needs no test first: the server runs the same checks before it stores anything. A refusal is `422` `attachment_refused`. The field is the one `errors[0].field` names, the sentence is the one for `errors[0].detail`, and the field is scrolled into view. The form keeps its values, and the secret stays in its field until the page is left.
- `422` `validation_failed` marks its fields as any form does.
- **No field allows a refused endpoint.** `private_address` and `endpoint_refused` are the operator's to change ([section 4.7](#47-who-decides-what)).
- The test never shows the credentials, and no sentence of it holds them.

**After attaching.** The person lands in the bucket, which lists while they watch.

| Place | Design |
| --- | --- |
| Bucket list | The row carries the tag "Attached" with `cloud-connection` after its name, and the endpoint's host in `code-small` under it. The Size cell holds `used_bytes` and never a quota bar |
| Breadcrumb | The tag follows the visibility badge |
| Status line of the browser | The index state of the table below, and a quiet "Refresh index" button for a person with `bucket:update` |
| Object details, facts | "SHA-256" reads "None. Parcel does not calculate one for attached objects." "Storage" reads "Attached · s3.eu-central-1.example.com". "Type" carries the note "From the file name". Metadata and cache control are absent: Parcel does not read them from the other storage |
| Bucket page, Connection | A facts list: Endpoint, Region, Bucket, Prefix, Addressing ("Path style" or "Virtual-hosted style", from `path_style`), Access key ID ("Ends in 7Q2M", from `access_key_hint`), Sharing (from `shareable`, see below), Last index, Objects found, and "Left out" when `skipped_objects` is above 0. Actions: "Update credentials", "Refresh index" and "Detach bucket" |

**Index states**, from `sync_state`, as a status label in the status line and in the bucket list:

| `sync_state` | Label | Tone | Icon | Design |
| --- | --- | --- | --- | --- |
| `pending` | Waiting to index | none | `refresh-circle` | "Waiting for its turn." An organization indexes one bucket at a time |
| `syncing` | Indexing | `info` | `refresh-circle` | "Indexing · 12,400 objects so far", from `found_objects`. The rows that are listed can be used. The bucket's object count and size change when the index is complete, and no total is shown before |
| `ready` | none | none | | "Indexed 14:02" from `synced_at`, with the absolute time in the tooltip. No green tick: an index is a copy, and a copy can be out of date |
| `failed` | Index failed | `caution` | `warning` | "Index failed at 14:02." from `last_attempt_at`, and the sentence for `last_error`. The objects found before stay listed, with "Indexed 13:47" when `synced_at` has a time. "Try again" is "Refresh index" |

| `last_error` | Sentence | Action beside it |
| --- | --- | --- |
| `unreachable` | "Parcel could not reach s3.eu-central-1.example.com." | Try again |
| `unexpected_answer` | "The endpoint answers, but not as an S3 service does." | Try again |
| `access_denied` | "The storage refused Parcel's credentials." | Update credentials |
| `credentials_unreadable` | "Parcel can no longer read the stored credentials. Enter them again." | Update credentials |
| `bucket_not_found` | "The storage no longer has this bucket." | Detach bucket |
| `wrong_region` | "The bucket is in another region than the one saved here. Detach it and attach it again with the right region." | Detach bucket |
| `private_address` | "The endpoint is on a private network now. Only the operator of storage.acme.dev can allow that." | None |
| `endpoint_refused` | "The operator of storage.acme.dev no longer allows this endpoint." | None |
| `too_many_objects` | "The bucket has more objects than Parcel indexes in one bucket. Detach it and attach it again with a prefix." | Detach bucket |
| `too_slow` | "Listing the bucket took too long. Try again, or attach it again with a prefix." | Try again |

- The limits behind `too_many_objects` and `too_slow` are the server's. No sentence names a number, because the answer carries none.
- **Refresh index** sends `syncAttachedBucket`. The button is disabled while the state is `pending` or `syncing`, with the reason "The index is being refreshed." Parcel also refreshes on its own. While the state is `pending` or `syncing` the bucket is read again every 10 seconds while the page is visible, and when the window regains focus.
- **Left out.** With `skipped_objects` above 0 the bucket page says: "312 objects are left out. Their keys are not valid in Parcel, or the operator of storage.acme.dev does not allow their type or size." The server gives no list, so the interface shows none.
- **Update credentials** is a dialog with the two credential fields and the line "Parcel tries them before it stores them." A refusal is `422` `attachment_refused` with a reason of the form's table, shown in the dialog. A success closes it with the toast "Credentials updated. The index is being refreshed." Endpoint, region, bucket and prefix cannot be changed: the dialog says "To change where the bucket is, detach it and attach it again."

**What applies to an attached object**

| Feature | Attached bucket | In the interface |
| --- | --- | --- |
| Browse, download, ranges, previews | Yes | As for any bucket |
| The S3 endpoint | Reading | "Connect with S3" with the line of section 15.28 |
| Scans, quarantine, reports | Yes | Sections 15.19 to 15.21, unchanged for the owner |
| The operator's "Remove object" and "Place legal hold" | No: `409` `file_not_stored_here` | Both are absent on a case whose file is `attached`, and the case says: "This object is in attached storage. Parcel can quarantine it, but cannot delete it or keep its bytes." |
| Signed URLs | Only while `shareable` is true | Otherwise disabled with the reason below |
| Public visibility | Only while `shareable` is true | Otherwise disabled with the reason below |
| Share links | Only while `shareable` is true (question 47, answered) | **0.13.** Otherwise "Create link" is disabled with the reason below. A link from before stays in the list as "Members only" ([section 15.25](#1525-sharing)) |
| Upload, New folder, Replace, Edit metadata, Delete | Never: `409` `bucket_read_only` | In their places and disabled, each with the reason "Parcel never writes to an attached bucket." A drag over the list shows that sentence in place of the drop label |
| Quota | Never | No quota bar and no quota field. Its size is not part of the organization's usage |
| SHA-256, metadata, cache control | None | As in the table "After attaching" |

- **Members only.** While `shareable` is false, the fact "Sharing" on the bucket page reads "Members only" and, under it: "The operator of storage.acme.dev has not listed this endpoint, so its objects cannot leave the organization." With `shareable` true it reads "Allowed, by the rules for every bucket." **0.13.** `shareable` needs two things: the operator trusts the endpoint (`trusted`), and the rule "Attached storage" allows sharing for this bucket ([section 15.37](#1537-sharing-policy-and-settings)). With `trusted` true and the rule at "Members only", the line under the fact reads: "Sharing files of attached storage is not allowed for this bucket." The fact also holds the bucket's own choice of that rule, which section 15.37 describes.
- The disabled controls carry one reason: "Objects of this bucket cannot leave the organization. Only the operator of storage.acme.dev can allow that for its endpoint." A request that still meets `403` `attachment_not_trusted` shows the same sentence. **0.13.** Where the rule is the reason, and for `403` `attachment_sharing_off`, the sentence is: "Objects of this bucket cannot leave the organization. Sharing files of attached storage is not allowed for it." A person with `shares.settings.manage` gets the link "Change" after it, which leads to the fact "Sharing".
- **Trust withdrawn.** A bucket whose `visibility` is public while `shareable` is false gets a `caution` callout: "This bucket is public, but its objects are not served. The operator of storage.acme.dev no longer trusts its endpoint." with "Make private".
- With `shareable` true, signed URLs and public visibility follow the instance's public sharing as for every bucket ([section 15.21](#1521-moderation-states-in-the-workspace)).

**Reading**

- **Changed behind Parcel's back.** `503` `object_changed`: "This object changed in the storage. Parcel has read it again. Try once more." The row is read again and updates in place.
- **The storage does not answer.** `502` `attachment_unavailable`: "The storage at s3.eu-central-1.example.com did not answer. The object is still listed." with "Try again". A preview shows it as its error state.
- **Gone in the storage.** The row leaves with the next index. An open details page reads "This object is no longer in the storage."
- **Parcel never deletes an attached bucket.** "Delete bucket" is absent from its menu. "Detach bucket" stands in its place.

**Detach**

```text
Detach bucket "legacy-media"?

Nothing in the bucket changes. No object is deleted, moved or rewritten,
and the bucket keeps working for everything else that uses it.

Parcel forgets its list of 48,212 objects, its settings and its credentials
for s3.eu-central-1.example.com.

What stops working in Parcel
  2 S3 access keys limited to this bucket. They are deleted.
  Its public links at files.acme.dev
  Signed URLs to its objects. Parcel does not store them and cannot count them.

You can attach it again later. Parcel then lists it from the start.
Keys, links and settings from before do not come back.

                                                Cancel   [ Detach bucket ]
```

- **The first sentence is the promise, and it comes before anything else.** Then what Parcel forgets. Then what stops working in Parcel, as a list that names only what exists. With nothing in it, the heading and the list are absent.

| Line | Read from | Shown when |
| --- | --- | --- |
| The number of objects | The bucket's `object_count` | Always |
| S3 access keys | `s3_keys` of `getBucketDependents` | Above 0 |
| Public links, with the host | `public_base_url` | It is not `null` |
| Signed URLs, without a number | `shareable` | It is true |

- `dependents` holds the S3 access keys today. Share links and API keys limited to the bucket join it (question 48). The dialog draws a line for every count the answer holds and none for a count it lacks.
- The list loads with the dialog, as one skeleton line. When it cannot be read the dialog says "Parcel could not read what depends on this bucket." with "Try again", and "Detach bucket" stays disabled: a person does not delete keys they were not told about.
- The dialog never says "delete" about the bucket or its objects, and never says "remove" without saying from where.
- No typing: nothing outside Parcel is lost. The button is `danger-solid`, because the keys and settings Parcel forgets cannot be brought back.
- The result replaces the question: `Detached "legacy-media"`, and under it "Nothing in the bucket was changed."

**Activity**

| Event | Plain words |
| --- | --- |
| `bucket.attach` | Attached bucket |
| `bucket.reconnect` | Updated the credentials of attached bucket |
| `bucket.sync` | Refreshed the index of attached bucket |
| `bucket.detach` | Detached bucket |

An entry names the endpoint and the bucket, and never a credential.

| State | Design |
| --- | --- |
| Loading | The form is static and needs none. The connection facts of a bucket and the list of the detach dialog load as skeletons |
| Empty | An index that is `ready` with no objects: "The storage has no objects under public/." The empty state has no Upload |
| Error | A failed attach keeps the form. A failed detach keeps the dialog and says that nothing was detached |
| Too many attempts | `429` `rate_limited` on a test, an attach, new credentials or a refresh: "Too many connection attempts in this organization. Try again in a minute." The form keeps its values |
| Permission denied | "Attach a bucket" is absent without `bucket:create`, and the form's route names the permission. "Update credentials" and "Refresh index" are absent without `bucket:update`, "Detach bucket" without `bucket:delete` |
| Endpoint not allowed | The reasons `private_address` and `endpoint_refused`, in the test and in the form. No instance is without "Attach a bucket" |
| Members only | The fact and the disabled controls above, each with its reason |
| Offline | The test, the attach, the refresh and the detach are disabled with the reason. The form keeps its values, the secret included |
| Suspended | Section 15.21 |

- **Phone.** The form is one column. The test's rows keep the icon, the word and the name of the check. The sentences move under each row.

### 15.30 Single sign-on

**Question:** Which sign-in providers does this instance trust, and which of them are connected to my account? **Template:** List and Form in the instance scope, and one group of the account's Sign-in and security page. Phase 2.

Parcel signs people in through OpenID Connect providers. A provider belongs to the instance and never to an organization ([section 4.7](#47-who-decides-what)). The sign-in screen, the connect step and the rule that accounts are never joined by email address are in [section 15.1](#151-authentication).

**Instance, Authentication** (`/admin/authentication`). All five markers of [section 15.18](#1518-instance-administration) are present, and the buttons are ink. **0.28.** The line "Registration" stands above "Sign-in methods", with a callout while Parcel keeps registration closed ([section 15.36](#1536-usage-and-quotas)).

```text
▮ Instance administration · storage.acme.dev                                           Exit admin

Instance / Authentication                                                         [ Add provider ]

Sign-in methods
Method          Kind        Status        Accounts    Last sign-in
Password        Built in    ✓ On          212         2 min ago
Passkeys        Built in    ✓ On          41          1 h ago
Keycloak        Provider    ✓ On          58          6 min ago        ⋯
Authentik       Provider    ⊖ Off         0           —                ⋯
```

- One table of every way to sign in: the built-in methods and each provider. Columns: method, kind, status (On or Off), the number of accounts that can use it and the last sign-in through it. The two numbers appear when the server reports them, and are otherwise absent as columns. **0.15.** A provider that nobody has signed in through reads "No sign-ins". A provider's name is drawn like "Password", in `text-primary` and semibold, and is underlined on hover and focus only: the whole row opens its page. Every row has one height. While the table has no provider, "Last sign-in" and the menu column stay, empty, so the columns keep their places. **0.16.** A row grows only for a name that needs a second line, where 0.15 said every row has one height: a name is never cut. A header cell stays on one line, here and in the account's table.
- A provider's row opens its page. Its menu has Edit, Turn off or Turn on and, last and in `danger-text`, Remove.

**A provider's form** (a page in the Form template):

| Field | Rules |
| --- | --- |
| Name | What the button says after "Continue with". The sentence under the field shows it in place: `The button reads "Continue with Keycloak".` |
| Kind | **0.15.** A select: "OpenID Connect" or "Google". "Google" fixes the issuer, which is then read only. The kind cannot change after saving. A kind's name is text and never a mark (decision 17) |
| Issuer | The provider's address, in `code`. `https` only. **0.15.** It cannot change after saving, and the sentence under the field says so. **0.17.** Before saving, the sentence under the field is "Use the provider's HTTPS address." With the kind "Google" the field is filled in and fixed, so nobody can follow that sentence, and it reads "Google's address is fixed." |
| Client ID | In `code` |
| Client secret | Write-only. A saved secret reads "Stored. Enter a new one to replace it." and is never returned |
| Redirect address | A value Parcel generated, as a read-only field with a copy button and the line "Enter this address at the provider." |
| Sign-in time | **0.19.** On a saved provider only: a status label and one sentence from `requires_auth_time`, with no control. Nobody sets it in this form. The two wordings are under this table |
| Test | "Test provider" asks the server to try the provider and saves nothing. The checks are the server's, shown as the rows of the connection test in [section 15.29](#1529-attached-buckets): a status icon, a word and the server's sentence when one failed. **0.15.** The three checks are "Read discovery document", "Read signing keys" and "Check client credentials", each "Passed", "Failed" or "Not run". A change to any field removes the result |

- "Save provider" is the primary button. A provider is saved as "Off", and turning it on is a second step from its row, so a half-entered provider never reaches the sign-in screen. **0.15.** The form says it before saving: "New providers start off. Turn this one on from Sign-in methods after saving." Turning a provider on asks nothing.
- **0.19. Sign-in time.** A provider can tell Parcel when it last checked a person, in the claim `auth_time`. Parcel records that a provider has sent it, and from then on a sign-in without it does not count as recent. The fact stands under "Redirect address" as a label "Sign-in time", a status label and one sentence in `small`. It is text and never a disabled field: nothing here can be changed.
  - `requires_auth_time` is true: "Reported" (`success`, `tick-circle`), and "Keycloak tells Parcel when it last checked a person, and Parcel now needs that with every sign-in. A sign-in without it does not count as recent, so keep `auth_time` turned on at Keycloak. Only removing this provider resets this, and that also removes every connection to it."
  - It is false: "Not reported" (neutral, `minus-circle`), and "Keycloak has not told Parcel when it last checked a person. Someone it still remembers can open pages that need a recent sign-in without signing in again. Turn `auth_time` on at Keycloak if it leaves it out."
  - The claim's name is in `code`. The page offers no way to reset the fact, and turning the provider off and on or a new secret does not change it. What a removal costs is in the confirmation of Remove. The fact is not a column of "Sign-in methods": it is about one provider's set-up and not about its state today.
- **Turn off and Remove** confirm with the numbers the server gives. Remove takes typing the provider's name when the second number is above zero. **0.15.** The titles are `Turn off "Keycloak"?` and `Remove "Keycloak"?`. The first paragraph reads "58 accounts are connected to Keycloak. 12 people have no other way to sign in and will be locked out until they get one.", with its second sentence in semibold, or "58 accounts are connected to Keycloak. Everyone has another way to sign in." This replaces the wording of 0.8, "58 accounts sign in with Keycloak. 12 of them…". The second paragraph says what ends: "Sessions started with Keycloak will end, except your current session.", and for Remove also "This also removes every connection to the provider." The confirming button is `danger-solid`.
- **Turning off passwords** is the same confirmation, and it is refused while the administrator who asks has no other way to sign in. **0.15.** The contract cannot turn passwords off (question 33), so the row "Password" has no menu.
- **Set in the server's configuration.** Where the server reads its providers from its configuration and offers no API to change them, the page is the table alone. "Add provider" and the row menus are absent, and a neutral callout says: "Sign-in providers are set in the server's configuration. Change them there." with the variable's name when the server reports it. Question 33 decides which form ships. **0.15.** The server manages providers through the API, so the form above ships and this one is not built.

| State | Design |
| --- | --- |
| Loading, error, offline | Section 13 |
| Empty | The built-in rows are always there. Under the table, one line: "No sign-in provider is set up." |
| Recent sign-in needed | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration) |
| Not an administrator | The permission state of the instance scope |
| A provider that fails its test | Its row keeps the status it had. The test's result is on its page, never a status in the table: a test is one moment and not a state |

**Account, connected providers.** A group of Sign-in and security ([section 15.31](#1531-sign-in-and-security)):

```text
Sign-in providers
Provider     Signed in there as        Connected       Last used
Keycloak     mira@acme.dev             12 Nov 2026     6 min ago       Disconnect
Authentik    Not connected                                             Connect
```

- One row for every provider the instance has turned on. "Signed in there as" is the address the provider reported, as plain text. It can differ from the address of the Parcel account, and that is expected. **0.15.** A connection that was never used reads "Never used". **0.16.** A connected provider that is turned off keeps its row, so the person can still see it and disconnect it. "Off" stands under its name with the status mark of "Authentication", and the row has no "Connect". A provider that is off and not connected has no row. A header cell stays on one line, as in "Authentication".
- **Connect** leaves for the provider and comes back to this page with a `success` callout: "Connected Authentik." The person is signed in already, so no connect step is needed. **0.15.** An answer of the table below is an `info` callout in the same place.
- **Disconnect** asks once: `Disconnect "Keycloak"?` and "You can no longer sign in to this account with Keycloak. The account and its organizations stay." **0.15.** The confirming button is `danger-solid`, and the result is a `success` callout: "Disconnected Keycloak."

| Answer | Design |
| --- | --- |
| That sign-in belongs to another account | "That Authentik sign-in is connected to another Parcel account." The other account is not named |
| The person cancelled at the provider | "Not connected. The sign-in at Authentik was cancelled." |
| The provider did not answer | **0.15.** "Authentik did not answer. Try again." It never says "sign in another way": the person is signed in |
| This account is connected to another sign-in there already | **0.15.** "This account is already connected to another sign-in at Authentik." |
| It is the only way to sign in | "Disconnect" is disabled, with the reason: "This is your only way to sign in. Add a password or a passkey first." **0.15.** The reason stands under the address in "Signed in there as", in `caption`, where 0.8 said beside the button, and is tied to the button for assistive technology. **0.22.** It runs under the whole row and not inside that column, as every reason of a row does ([section 12.2](#122-behaviour)). While passkeys are not offered it ends "Add a password first." **0.16.** Where that provider is turned off, the account has no way to sign in at all, and the reason says it: "Keycloak is turned off, so this account has no way to sign in. Add a password." It ends "Add a password or a passkey." where passkeys are offered. Adding one needs a recent sign-in, and where the sign-in is too old the dialog of [section 15.31](#1531-sign-in-and-security) sends the person to the operator |
| The instance has no providers | The group is absent |

### 15.31 Sign-in and security

**Question:** How do I sign in, and what happens if I lose my phone? **Template:** Form, in the account scope. **Route:** `/account/security`. Phase 2.

This page belongs to the person. No owner and no administrator opens it for someone else. An owner learns only whether a member has two-step sign-in on ([section 15.32](#1532-requiring-two-step-sign-in)).

**Words.** The feature is "two-step sign-in". Its methods are "authenticator app", "passkey" and "recovery codes". The interface never says "2FA", "MFA", "TOTP" or "second factor".

```text
Account / Sign-in and security

Password
Changed 12 Nov 2026                                                       [ Change password ]
──────────────────────────────────────────────────────────────────────────────────────────
Two-step sign-in   ✓ On
You sign in with your password and a code, or with a passkey alone.
acme requires two-step sign-in. You cannot turn it off while you are a member.

Authenticator app      Added 12 Nov 2026 · last used 2 h ago                         Remove
Recovery codes         7 of 10 left · created 12 Nov 2026                  Create new codes
──────────────────────────────────────────────────────────────────────────────────────────
Passkeys                                                                    [ Add passkey ]
Name                   Created         Last used
MacBook · Safari       12 Nov 2026     2 h ago                                            ⋯
YubiKey 5C             3 Dec 2026      Never                                              ⋯
──────────────────────────────────────────────────────────────────────────────────────────
Sign-in providers
…
```

- Groups are separated by space and one hairline. No group is a card.
- **Two-step sign-in** has a status label: "On" (`success`, `tick-circle`) with an authenticator app or a passkey, otherwise "Off" (neutral, `minus-circle`). One sentence under it says how the person signs in now, built from the methods they have.
- **Required by.** When an organization of the person requires it, one line names every such organization. Then no control lets the person remove their last method. The control stays, disabled, with that line as its reason. **0.20.** The line shows once, under the sentence of the group. It is tied to the disabled control as its description and is not repeated under the row.
- A method the server does not offer is absent, with its group.

**Set up an authenticator app.** A dialog of `--pc-layout-dialog-md`:

```text
Set up an authenticator app

1  Scan this with your app                 Or enter the key by hand
   ┌───────────┐                           JBSW Y3DP EHPK 3PXP  ⧉
   │    QR     │                           Account   mira@example.org
   └───────────┘                           Issuer    storage.acme.dev

2  Enter the code the app shows
   [ 123 456            ]

                                                Cancel   [ Turn on ]
```

- **The code to scan is always dark on white**, with its quiet zone, in every theme. A scanner needs that contrast. It is the one place where a theme does not reach, and it sits on a white square with the `md` radius.
- The key is in `code`, in groups of four, with a copy button. It is a secret: it is shown in this dialog only, and never in a toast, a URL or a log.
- The field follows the second step of [section 15.1](#151-authentication). "Turn on" is the primary button.
- A wrong code keeps the dialog and the key: "That code did not work. Check that your phone's clock is right, then enter the next code."
- After the right code the dialog becomes the recovery codes sheet. Two-step sign-in is on from that moment.

**Recovery codes.** Shown once, in the sheet of [section 15.13](#1513-api-credentials):

```text
Save your recovery codes
Each code signs you in once, if you lose your phone or your passkey. They cannot be shown again.

    4f7k-29pd-x8m2-qq41      r0vz-71hc-9dn3-k2ws
    b6ty-0wq3-m4ne-55ja      1hx9-zc27-ufk8-d3mp
    …five rows of two…

[ Copy codes ]   [ Download as .txt ]

☐ I have stored the codes.                                         [ Done ]
```

- The codes are in `code`, in two columns, as a list for assistive technology. The sheet cannot be closed by the scrim or `Esc`. "Done" is enabled after the box is ticked. Nothing moves.
- The page then shows how many are left and never the codes. Three or fewer take the `caution` tone: "2 of 10 left".
- "Create new codes" confirms first: "The 7 codes you have left stop working." Then the sheet.
- **0.19. The form of a code.** Ten codes, each of four groups of four lower-case letters and digits with hyphens, as in the sketch, which showed two groups until this version. Two columns of five where both fit, and one column on a phone. A code is never broken across two lines and never cut. "Copy codes" and the file hold the ten codes alone, one on a line, hyphens included. At sign-in a code is accepted with or without its hyphens.
- **0.19. Order of the first sheet.** The codes come once, in the answer that turns two-step sign-in on, so the sheet is the first thing after it. After the first authenticator app the set-up dialog becomes the sheet, and "Done" returns to the page. After the first passkey the order is: the browser's prompt, the sheet, the dialog that names the passkey, the page. The page then has one `success` callout, "Two-step sign-in is on.", with the sentence about ended sessions. A method added while two-step sign-in is on brings no codes and no sheet.
- **0.19. A sheet that is lost.** The browser's own warning before leaving is on while the sheet is open. If the page is left or loaded again all the same, the codes are gone and nothing can show them. The page then reads "10 of 10 left", and "Create new codes" gives a set the person has seen. **0.22.** Leaving inside the app while the sheet is open asks once, in a dialog of the kit: "Leave without storing these recovery codes?", "They cannot be shown again.", "Cancel" and "Leave". The second sentence is the sheet's own. The build said "You won't be able to see them again." there, and one fact gets one wording.

**Passkeys**

- A table: name, created, last used. The row menu has Rename and Remove.
- "Add passkey" starts the browser's own prompt. Parcel draws nothing over it. Afterwards a dialog asks for a name, filled in with the system and the browser as the browser reports them, and editable. **0.19.** The passkey is saved as soon as the prompt ends, under the suggested name, and the dialog opens only after that: until it is saved, the device holds a passkey that the account does not know. The dialog is "Name this passkey": one field of 1 to 100 characters with the suggestion selected, the line "A name helps you tell your passkeys apart.", "Skip" and the primary button "Save name". "Skip", `Esc` and the scrim close it and keep the suggestion. A rename that fails keeps the dialog with the server's sentence, and the passkey stays under the suggestion. Where the browser reports nothing to build a name from, the suggestion is "Passkey" and the date: "Passkey, 27 Dec 2026". "Rename" in the row menu opens the same dialog with the title "Rename passkey" and "Cancel" in place of "Skip".
- A passkey signs in alone where the server allows that. Otherwise it is a second step. The sentence under "Two-step sign-in" says which.
- **0.19. A passkey that cannot be used.** While `usable` is false the passkey is no way to sign in and no second step, and its row says so: the status label "Cannot be used" (`caution`, `warning`) under the name, and "Last used" as it was. The passkey carries no reason, so the sentence follows `passkeys` in `GET /auth/config`.
  - Passkeys work here, and this one does not: under the label, in `caption`, "Made for another address of this instance. Remove it and add a new one." **0.20.** A row's reason, this one and the one of a removal that is refused, runs under the whole row at the full width of the table. It never stands inside the column "Name", where the build wrapped it in about 160 px.
  - Passkeys do not work here: every passkey is in this state, and one `caution` callout under the heading says it once: "Passkeys do not work on storage.acme.dev at the moment. Only its operator can change that." It gives no address (open decision 11). "Add passkey" is absent. The table stays, so the person can still rename and remove. **0.22.** The callout stands in every case, also after the server refused with a reason. The server's sentence, "Passkeys need https and a host name in the address of this instance.", is written for the operator. It is shown under the callout, in `caption`, to an administrator of the instance alone, who can act on it. Everyone else reads the callout. The build hid the callout while the server's sentence stood, which left a member with a sentence they cannot act on.
  - The sentence under "Two-step sign-in" counts only what can be used. Two-step sign-in can stay on with nothing that can: then the status label is "On" still, and a `caution` callout in that group reads "None of your methods works here at the moment. You can sign in with a recovery code only, and 7 of 10 are left.", with "Set up an authenticator app" as its button. With no code left it ends "and none is left." in the `danger` tone, and names the operator as the second step of section 15.1 does.

**Changing these**

- Adding or removing a method, creating new codes and connecting a provider need a recent sign-in. When the server asks for one, a dialog asks for the password, or for a passkey on an account without a password. It follows [section 15.23](#1523-sign-in-again-for-instance-administration) in every rule, without the scope line. The interface asks only on the server's answer and keeps no clock. **0.15.** The sentence of the dialog is "This change needs a sign-in from the last hour. Sign in again, then retry the change." An account that signs in through a provider only has neither a password nor a passkey. Its dialog has one button for each connected provider, "Continue with Keycloak". The way to the provider is a full page load and loses what was typed, which is why the sentence says to retry. Where no connected provider is on: "No connected provider is available. Contact the operator of storage.acme.dev." **0.17.** That dialog cannot offer a sign-in, so it never asks for one. Its sentence is "This change needs a sign-in from the last hour." alone, without "Sign in again, then retry the change.", and the line about the operator follows.
- **0.19.** On an account with two-step sign-in that dialog goes on to the second step after the password, or takes a passkey as the whole sign-in. Both are briefed once, in section 15.23.
- **Remove** names the method and its effect: `Remove authenticator app?` and "You will sign in with your password alone." or "You will sign in with your passkey or your password alone." The second button is `danger-solid`. **0.19.** A passkey's title names it: `Remove passkey "YubiKey 5C"?`. Every removal adds what else ends: "Other sessions that used it or added it are signed out." Removing the last method adds, in semibold: "This turns two-step sign-in off, and your recovery codes stop working." The results are "Authenticator app removed." and `Passkey "YubiKey 5C" removed.`, and for the last method "Two-step sign-in is off.", each a `success` callout at the top of the page. **0.20.** The sentence about other sessions read "that you opened with it" in 0.19. The server also ends the sessions that added the method: a browser that added a passkey is signed out when that passkey is removed elsewhere. The sentence names both.
- **0.19. Removal that is refused.** While `can_remove` is false, "Remove" is disabled and the reason stands under the row in `caption`, tied to the control. The field gives no reason, and the contract knows two, so the interface tells them apart from the page. Where an organization requires two-step sign-in and this is the person's last method, the reason is the line of "Required by" above. **0.20.** That line is not written a second time under the row: it stands once in the group and is tied to the control from there. The other reason stands under its row. In every other case the passkey is the only way to sign in: "This is your only way to sign in. Add another one first." An authenticator app is never the only way to sign in, so only the first reason applies to it. Where the server refuses a removal that the page allowed, with `409` `last_sign_in_method` or `two_step_required_by_organization`, the confirmation stays open and shows the server's sentence.
- **0.19. Replace the authenticator app.** An account has one. Its row gets a menu in place of the single "Remove": "Replace" and, last and in `danger-text`, "Remove". "Replace" opens the set-up dialog with the title "Replace your authenticator app", the first line "For a new phone or a new app. The app you use now works until you enter a code from the new one.", and "Replace" as its primary button. The right code ends the old app in that moment. No recovery codes sheet follows, because the codes stay as they are. The result is "Authenticator app replaced." with the sentence about ended sessions. "Replace" stays enabled while "Remove" is disabled and while an organization requires two-step sign-in: it is how a person changes phones without being shut out.
- **0.19. A set-up that was stopped.** A key works for 10 minutes and only in the session that asked for it. The dialog shows no countdown. When the code is answered with `409` `setup_stopped`, the two steps give way to a `caution` callout in the same dialog: "This set-up took too long and was stopped. Start again." and, under it, "Nothing was changed. Scan the new code, and delete the old entry in your app." "Start again" is the primary button, and it asks for a new key. When replacing, the second line starts "Your current app still works." The same answer comes after the person had to sign in again in the middle, because the new session does not own the key. For a passkey, whose prompt must be answered within 5 minutes, the line under "Add passkey" reads "This took too long, so no passkey was added. Try again." and, in `caption`, "Your device may have kept a passkey for storage.acme.dev that does not work. You can delete it in the settings of your device."
- **0.15. Password.** "Change password" asks for the current password and the new one, with the server's minimum length under the field. "Add password", on an account without one, asks for the new one only. Under the fields: "This signs you out of every other session." On an account with a connected provider a second sentence names each one: "Keycloak stays connected and still signs in to this account.", or "Keycloak and Authentik stay connected and still sign in to this account." A new password does not close that way in, and a person who changes it after a scare must know which ways stay. The result is a `success` callout at the top of the page: "Password changed." or "Password added." **0.16.** A connected provider that is turned off gets a sentence of its own, after the one for the providers that are on: "Keycloak stays connected and can sign in again if turned on.", or "Keycloak and Authentik stay connected and can sign in again if turned on."
- Where the server ends the person's other sessions after a change, the result says so: "Other sessions were signed out." **0.19.** The answer counts them in `ended_sessions`, and the sentence gives the number, where the one above gave none: "1 other session was signed out." or "3 other sessions were signed out." It is the second sentence of the result's callout. Zero adds nothing, and neither does an answer without the field. The session the person is using is never among them. **0.21.** After a removal zero gets a sentence of its own, in the next point.
- **0.21. After a removal: the other sessions.** A removal ends only the sessions that used the method or added it. Someone who signed in with a stolen code or passkey can pass through two methods so that the session they keep is tied to neither. The owner who then removes the method they do not know gets `ended_sessions` 0, and that session goes on. So 0 never reads as "nobody else was signed in". The result of every removal of a passkey or of the authenticator app, also "Two-step sign-in is off.", gets these sentences and one button:

  ```text
  ✓ Passkey "YubiKey 5C" removed
    1 other session was signed out. Others may still be signed in.
    If you did not add this passkey yourself, sign them out.
    Then change your password and create new recovery codes.        [ Sign out all other sessions ]
  ```

  - With 0, or without the field, the sentence with the number is absent and "Other sessions may still be signed in." stands alone. The second line says "this passkey" or "this authenticator app".
  - **What else to do.** The third line follows the account as it is after the removal. The password is named only on an account that has one, and the codes only while two-step sign-in is on. So it can read "Then change your password." or "Then create new recovery codes.", and it is absent where neither applies. Someone who could add a method may know the password and may hold the other codes.
  - **The button** is secondary and asks nothing first: its label says what happens, and nothing is lost but a sign-in on other devices. It sends one request, `DELETE /me/sessions`, which ends every other session at once and answers with `ended_sessions` (question 51). The request needs a session and no sign-in from the last hour, so no sign-in-again dialog opens over it. It only takes access away, and it is pressed at the moment a person doubts their account, so one press is all it asks.
  - While it works, the button is pending and keeps its width. On success the first two lines and the button give way to the number: "3 other sessions were signed out." or "1 other session was signed out." With 0 it is "No other session was signed in.", which is true here, because this request ends all of them. The third line stays and takes the condition in place of "Then": "If you did not add this passkey yourself, change your password and create new recovery codes." Where the request fails: "The other sessions were not signed out. Try again." under the button, which stays.
  - **Where.** In the result alone. The confirmation is read before the act. It keeps its sentence of 0.20, which stays true, and holds no second act. The number that could mislead comes with the result, so the answer to it stands there.
- **0.19. Notices at the top of the page.** Two events are told to the person here, because nothing else tells them. Each is a `caution` callout above the first group, and neither can be closed.

  ```text
  ⚠ An administrator reset your two-step sign-in
    On 26 Jan 2027, 14:02 UTC. Your authenticator app, passkeys and recovery codes were removed.
    If you did not ask for this, change your password. Then set up two-step sign-in again.

  ⚠ Someone entered wrong codes for your account
    On 24 Jan 2027, 09:31 UTC, from Firefox on Linux at 203.0.113.7.
    They had already entered your password. If this was not you, change your password now.
    If it was you, nothing needs doing.
  ```

  - **Reset**, while `reset_at` is set. On an account without a password the last line is "If you did not ask for this, tell the operator of storage.acme.dev. Then set up two-step sign-in again." It gives no address (open decision 11). The server clears the notice when two-step sign-in is on again, or after 30 days. **0.33.** A recovery link that was used sets `reset_at` too. **0.34.** `reset_by` says which of the two happened. The notice here is for `administrator`. A link that was used has its own notice, "Someone used a recovery link", with the same tone, place and lifetime ([section 15.39](#1539-recovery-link)). **0.21.** It hides the notice only while two-step sign-in is on. If the person turns it off again within the 30 days, `reset_at` is set again and the callout returns with the same date and words. Otherwise whoever signs in first after a reset could add a method, remove it and so take the message away from the owner. A notice that was marked as shown stays marked, so its return does not open the page by itself a second time.
  - **Wrong codes**, while `wrong_codes` is set. The server keeps it for 30 days. The third line follows what the account has: "They had already entered your password.", "They had already signed in at Keycloak.", or "They had already entered your password or signed in at Keycloak.", with "change your password now", "check your account at Keycloak" or both. The address is in `code`, and the words "at" and the address are absent while `ip` is null.
  - **The device is never the text that was sent.** `user_agent` comes from whoever tried, so it could be written to read like a message from Parcel. The interface shows the browser and the system it recognises in it, "Firefox on Linux", and "an unknown browser" for everything else. The raw value is shown nowhere on this page.
  - The order is fixed: the reset, the wrong codes, then the recovery-code notice of section 15.1. **0.21.** The reset and the wrong codes can stand on the page at the same time, each in its own callout. **0.35.** A third notice, "An administrator signed you out everywhere", stands after the wrong codes while `sessions_ended_at` is set. It shows with two-step sign-in on and off, it counts for `notice_pending`, and `through` is the newest of the three times. Its words and its rules are in [section 15.40](#1540-ending-sessions).
  - **After the sign-in.** **0.20.** The server keeps what was shown, and the browser remembers nothing. 0.19 kept that memory in the browser, which showed one notice once in each browser. `GET /me/two-step` carries `notice_pending`: true while a reset or a wait after wrong codes has not been shown to the account. The interface reads it once after each sign-in from the sign-in screen. While it is true, Sign-in and security opens in place of the page that was asked for.
  - **Marking a notice as shown.** When the page has drawn the callouts, the interface tells the server so with one request, and `notice_pending` is false from then on, in every tab and every browser. So a notice opens the page by itself once for the account. The same request is sent when the person opens the page by themselves while a notice is pending: they have read it. If the request fails, nothing is shown, and the page may open once more after the next sign-in. The callouts stay on the page for their 30 days either way. **0.21.** The request is `POST /me/two-step/notices/seen`, and it sends `through`: the time of the newest notice the page drew, the later of `reset_at` and the time of the wrong codes among the callouts on the screen. The server marks the notices up to that time and none after it, so a notice that is saved a moment later stays pending. `through` is the exact string the server gave for that time, sent back as it came: the interface compares the two times only to pick the later one, and never rounds, converts or writes the value anew. Where both notices stand on the page, one request with the later of the two marks both. A page that drew no notice sends nothing.
  - **What needs no such memory.** `used_recovery_code` belongs to the session that began with the code, so the recovery-code notice opens the page after that sign-in and at no other time. A sign-in-again dialog opens the page for none of the three ([section 15.23](#1523-sign-in-again-for-instance-administration)).

| State | Design |
| --- | --- |
| Loading | Skeleton of the groups, in the final layout |
| Error | Each group fails on its own, with "Try again". The others stay usable |
| The browser cannot create passkeys | "Add passkey" is disabled, with "This browser cannot create passkeys." beside it |
| The passkey prompt was closed or failed | A line under the button: "No passkey was added." |
| That passkey is already on the account | The server's sentence, under the button |
| Passkeys stopped working here after the page was read | **0.19.** `409` `passkeys_unavailable`: the server's sentence under the button. The page is read again and shows the passkeys that cannot be used. **0.22.** The page then shows the callout, and the server's sentence only to an administrator of the instance, as written under "Passkeys" |
| Signed in with a recovery code | A `caution` callout at the top of the page, with the number left and "Create new codes" |
| No recovery codes left | The row reads "None left", `danger`, with "Create new codes" as a secondary button |
| An account with a provider and no password | **0.15.** The Password group reads "No password set" and offers "Add password", where 0.8 said "No password. You sign in with Keycloak." and "Set a password". The providers table under it says how the person signs in |
| Locked out of every method | Nothing on this page helps. The second step of section 15.1 names the operator |
| Offline | Every control that writes is disabled with the reason. The dialogs keep what was typed |

- **Accessibility.** The code to scan has the text alternative "Code to scan for an authenticator app", and the key beside it is the same information as text. Every dialog is modal, and an error is tied to its field and announced.
- **Phone.** The groups stack. The two tables keep the name and one date. The code to scan sits above the key.

### 15.32 Requiring two-step sign-in

**Question:** Can someone get into this organization with a password alone, and who would be shut out if I stopped that? **Template:** Form with a List, in the organization scope. **Route:** `/:org/-/security`. Phase 2.

An organization can require two-step sign-in of its members. Its owners decide, and the page has none of the instance's markers ([section 4.7](#47-who-decides-what)). A personal organization has no Security page: it has one member, whose own page is [section 15.31](#1531-sign-in-and-security).

```text
acme / Security

Two-step sign-in   ⊖ Not required
Members can open acme with a password alone.                        [ Require two-step sign-in ]
11 of 14 members use two-step sign-in.

Members without two-step sign-in                                                              3
Person                          Role         Last active
◔ Jon Abel  jon@acme.dev        Developer    2 h ago
◔ Ana Ruiz  ana@acme.dev        Viewer       6 d ago
◔ Sam Lee   sam@acme.dev        Admin        12 min ago
```

- **Status.** "Not required" (neutral, `minus-circle`) or "Required" (`success`, `tick-circle`), with "since 27 Dec 2026, by Mira Okafor" after it. One sentence under it states the effect in the present tense.
- **The table** lists the members who do not use two-step sign-in, from the server: person, role and last activity where the server has it. It is there before and after the requirement, because it is the list of who is or would be shut out. With nobody in it: "Every member uses two-step sign-in." **0.20.** The server sends at most ten of them in `without`, by name. The number in the heading is `total` minus `using`, and never the length of that list. Where it is more than the rows, the link "All 14 in Members" stands under the table and opens Members with the filter "Without two-step sign-in" on.
- The requirement is a button with a review and not a switch. A switch is for a setting that applies at once and harms nobody.

```text
Require two-step sign-in for "acme"?

11 of 14 members use it already.
3 members do not. They keep their accounts and their other organizations,
but they cannot open acme until they set it up:
    Jon Abel · Developer
    Ana Ruiz · Viewer
    Sam Lee · Admin
API keys, upload keys, S3 access keys and service accounts are not affected.

                                   Cancel   [ Require two-step sign-in ]
```

- The numbers and the names are the server's, read when the dialog opens. Above ten names the list shows ten and "and 4 more", with a link to the table. **0.20.** Every number comes from `total` and `using`, and none from the length of `without`, which the server cuts at ten. "11 of 14 members use it already." is `using` of `total`. "3 members do not." is `total` minus `using`. "and 4 more" is that number minus the length of `without`. With `total` 22 and `using` 8 the review reads "8 of 22 members use it already.", "14 members do not.", the ten names the server sent, in its order, and "and 4 more". The build counted the list, so with the server's answer it names ten people to an owner where fourteen would be shut out. "and 4 more" is a link that leaves the review and opens Members with the filter "Without two-step sign-in" on. 0.19 sent it to the table of this page, which holds the same ten. The server keeps its limit of ten: this is a rule for the interface alone.
- **The person who asks must use it themselves.** Otherwise the button on the page is disabled, with the reason and a link beside it: "Set up two-step sign-in for your own account first."
- The result replaces the question: "acme now requires two-step sign-in." The table stays, under the heading "Shut out until they set it up".
- **Stop requiring it** is a secondary button on the page, with one confirmation: `Stop requiring two-step sign-in for "acme"?` and "Members can again open acme with a password alone. Nobody's own two-step sign-in is turned off." Its confirming button is the standard primary one. Nothing is destroyed.
- Both changes are in the audit log, in the plain words "Required two-step sign-in" and "Stopped requiring two-step sign-in".
- Whether a sign-in through a provider meets the requirement is the server's rule (question 34). The first sentence of the dialog says what counts, in one of two fixed wordings, and the interface never works it out. **0.19.** The server's answer is `provider_sign_in_counts`, and it is false: Parcel cannot see whether a provider asked for a second step. The wording for false stands where the instance has a provider that is on, as the first paragraph of the review: "Signing in with Keycloak does not count. Every member needs a passkey or an authenticator app in Parcel, also those who use a second step at Keycloak." With two or more providers it starts "Signing in with a provider does not count." and ends "at their provider." The same paragraph stands under the status on the page, in `small`, so an owner reads it before the review. The state of a member below gains one sentence for the same case: "A second step at Keycloak does not count here." No wording for true is written while the server cannot answer true.
- **0.19. Sign in again.** Requiring it and stopping it need a sign-in from the last hour. On `403` `recent_sign_in_required` the account's dialog of [section 15.31](#1531-sign-in-and-security) opens over the review or the confirmation, with its sentence "This change needs a sign-in from the last hour. Sign in again, then retry the change." It has no scope line, because the decision is the organization's own. Whoever can send this change uses two-step sign-in, so the dialog always goes on to a second step or takes a passkey ([section 15.23](#1523-sign-in-again-for-instance-administration)). "Cancel" returns to the review. After the sign-in the review is still open with the numbers and names the owner read, and the owner presses its button again: a decision is never sent again by itself. Where the way led through a provider, the page was loaded again, and the owner opens the review again. If the members changed meanwhile, the server says so with `members_changed`, as in the table below.

**In Members.** The table of [section 15.14](#1514-organization-settings) gains the column "Two-step sign-in" for those who may manage members: "On" (`success`) or "Off" (neutral), and "Shut out" (`caution`, `warning`) for a member without it while it is required. A filter "Without two-step sign-in" joins the toolbar. Nothing else about a member's sign-in is shown: not the method, not the device and not the date.

**For a member without it.** When the server refuses a request because the organization requires two-step sign-in, one state takes the work area of every page of that organization, laid out as the suspended state of [section 15.21](#1521-moderation-states-in-the-workspace):

```text
[ sidebar: switcher, account ]    ⚠ Set-up needed

                                  acme requires two-step sign-in
                                  Set up a passkey or an authenticator app to open this organization.
                                  Your other organizations are not affected.

                                  [ Set up two-step sign-in ]   Switch organization   Leave organization
```

- The status label "Set-up needed" (`caution`, `warning`), a `title-2` heading that names the organization, two sentences, the primary button and "Switch organization" as a link.
- The button opens Sign-in and security. After the set-up the person returns to the page they asked for.
- In the switcher and in the organization chooser such an organization carries the status label "Set-up needed" after its name. It can still be chosen, which is how a member reads why.
- An invitation to such an organization says so before it is accepted: "acme requires two-step sign-in. You will set it up after you join."
- The sidebar keeps the switcher and the account menu. The project areas are absent, as in the suspended state.
- **0.19. Leaving.** A member who will not set it up can leave, and this state is the one page of the organization that is open to them, so the way out is here: the link "Leave organization" after "Switch organization", in `text-secondary`. The server lets a member remove themselves while it keeps them out. The link asks once: `Leave "acme"?` and "You lose your access to acme and its projects. API keys that you created there stop working. To come back, an owner must invite you again." The confirming button is "Leave organization", `danger-solid`. Afterwards the app opens the person's personal organization with the toast "You left acme." The only owner cannot leave: on `409` `last_owner` the dialog stays, shows the server's sentence "An organization needs at least one owner." and keeps "Cancel" alone. **0.20.** "Leave organization" is the kit's link, in `text-secondary`, with the same underline as "Switch organization" beside it and no style of its own. The build drew it grey and without an underline, which reads as disabled.

**Keys of service accounts. 0.22.** The page has a second setting, under a divider: the longest life of a key of a service account ([section 15.35](#1535-service-accounts)). Owners decide it, because someone who makes keys must not be able to lift the limit on them.

```text
Keys of service accounts
Every key of a service account expires. Whoever makes one chooses when, up to this limit.

Longest life   [ 180 ] days                                                         [ Save ]
               Between 1 and 366. Counts for keys that are made or rotated from now on.
               Keys that exist keep their date.
```

- One number field with the unit "days" after it, from 1 to 366, and "Save", a default button that is disabled until the number differs. An organization that set nothing has 366, and the field shows it.
- A new key starts at 90 days, or at the limit where that is less. The start value is Parcel's and is no setting. The server gives it as `default_key_lifetime_days`.
- Saving needs `org.security.manage` and a sign-in from the last hour, with the dialog under "Sign in again" above. It answers with the toast "Saved". It has no review, because it ends no key and shuts nobody out.
- A number outside 1 to 366 reads "Between 1 and 366 days." beside the field.
- Everyone else with `member:read` reads one sentence in place of the field, "A key of a service account in acme lives 180 days at most.", and the line that owners decide.
- The change is in the audit log ([section 15.16](#1516-activity)).
- **0.23.** The page reads `getServiceAccountSettings` and saves with `setServiceAccountSettings`, which takes `max_key_lifetime_days`, from 1 to 366. The answer does not say who set the limit or when. Activity does.

| State | Design |
| --- | --- |
| Loading | Skeleton of the status and eight rows |
| Error | Section 13. A failed list never reads as "Every member uses two-step sign-in" |
| Permission denied | A member who cannot change the setting reads the status and its sentence. The button and the table are absent, and one line says that owners decide |
| The count changed while the dialog was open | The server's refusal, as a `caution` callout: "Not saved. The members changed while this dialog was open." with the list read again and the button to press once more |
| Recent sign-in needed | **0.19.** The dialog under "Sign in again" above |
| The owner's own two-step sign-in went off while the review was open | **0.19.** `409` `own_two_step_off`: the review closes, and the page shows the disabled button with its reason and link |
| Not configured | An instance that offers no second step has no section for it. **0.22.** Its Security page is "Keys of service accounts" alone |
| Offline | The button is disabled with the reason. The table stays, marked stale |

### 15.33 Roles

**Question:** What may each role do, and can I make one that fits? **Template:** List, and a Form per role. **Route:** `/:org/-/roles`, `/:org/-/roles/:role` and `/:org/-/roles/create`. Phase 2.

**0.23.** Sections 15.33 to 15.35 were written again in version 0.22 for GitHub issue #25. They follow ADR 0010, "Custom roles, teams and service accounts", and its contract, on the branch `feat/roles-teams-service-accounts` at commit `95c8f7d`, which is not merged. The ADR holds the owner's decisions of 28 Dec 2026: notices before a key of a service account expires, a built-in role Project Member, S3 access keys for service accounts, leads of teams, and a way to disable a service account. Since this version every name, field and code in these sections is the contract's. Version 0.8 sketched these pages before that decision. A sentence marked **Provisional** names something the contract does not have, and its part of question 52 ([section 16.4](#164-questions-for-the-feasibility-review)). Where it says "until then", that is what is built now. Where it does not, the element is left out until the answer (open decision 21). **0.24.** The security review of that branch is done, and its fixes changed the contract after `95c8f7d`. These sections follow it as far as `bcefd32`: counts that leave out what the caller cannot reach (rule 12), a second rotation, signed URLs that end with their key, the time until which an old secret works, and a count of the notices a person has not seen ([section 15.35](#1535-service-accounts)). The last two are new fields, `previous_secret_expires_at` and `unseen`. The pages are built on the branch `feat/roles-web`, and this version also follows the [first visual review of them](reviews/fable-roles-visual-review-1.md). **0.25.** The final commit of the branch is `bedb607`. The contract is the same there as at `bcefd32`, so both names are final, and version 0.24's word "provisional" for them is gone.

A role is a named set of permissions. Five are built in: Owner, Admin, Developer, Viewer and Project Member. They come from the code and cannot be changed or deleted. An organization adds its own. The checks treat both kinds the same, and so does every place that offers a role.

**Rules for sections 15.33 to 15.35**

1. **One look.** A list page is laid out as Members is, and a page that is saved is laid out as the sharing policy is ([section 15.37](#1537-sharing-policy-and-settings)): the primary button in the page header, at most one line of filters, one table, and nothing in a card. A page with tabs keeps its title block above them. No page of these sections has a layout of its own.
2. **Built from what exists.** No component is new in the kit. Two parts are lifted out of their page and shared, never copied: the permission list of "Create API key" and the table of Members.

   | Part | Exists as | Used here for |
   | --- | --- | --- |
   | Table with a row menu, sorting and columns that hide by width | `Table` of the kit, as the keys list uses it | Roles, teams, service accounts, project access, the keys of an account |
   | Table of people | `List` in `web/src/organization/Members.tsx` | Members of a team, with its columns chosen by a property |
   | Filter field, "No … match", "Load more" | `Filter`, `Clear`, `ListStatus` | Every list that can pass one screen |
   | Loading, error and permission states | `Result`, `Failure`, `Denied`, `Owners` | Every page and tab |
   | Page header button | `Header` | The one primary button of each page |
   | Dialog and sheet | `Panel` | Create team, create service account, add members, give access, every review |
   | Confirmation, typed where asked | `Confirm` | Delete role, delete team, remove access, delete service account |
   | Inspector | `Inspector` | A member's access |
   | Permission list | The groups of "Create API key" in `web/src/access/Access.tsx` | A role's permissions, and the scopes of a key as today |
   | Review of a save | The dialog of the sharing policy | Saving a role that is in use |
   | Create key page, reveal sheet, revoke, rotate, key status | `Access.tsx`, `Reveal`, `RevokeKey`, `Rotate`, `KeyStatus` | Keys of a service account |
   | Role select and person search | `Choose`, `Combo` | Every place a role or a person is chosen |

3. **Who may do what.** ADR 0010 adds four permissions, and Admin and Owner have them.

   | To | Needs |
   | --- | --- |
   | Read roles, teams, service accounts and who has access to a project | `member:read` |
   | Create, change and delete custom roles | `role:manage` |
   | Create, change and delete teams, add and remove their members, name a team's lead, read a team's project access | `team:manage` |
   | Add and remove the members of one team, change its name and description, and read its project access | Being a lead of that team, signed in ([section 15.34](#1534-teams-and-project-access)). The contract marks these operations with `x-parcel-team-lead` |
   | Give, change and remove access to a project | `project:grant`, in the organization role or in that project |
   | Create, change, disable, enable and delete service accounts, make and rotate their keys, read an account's project access | `service_account:manage` |
   | Read the keys of service accounts | `api_key:read` |
   | Revoke a key of a service account | `service_account:manage` or `api_key:revoke` |
   | Read the notices of keys that expire soon | `service_account:manage`, signed in |
   | Set the longest life of a key of a service account | `org.security.manage`, which owners alone have, and a sign-in from the last hour ([section 15.32](#1532-requiring-two-step-sign-in)) |

   A person who may read and not change sees the same page with its buttons and menus absent. A person without `member:read` has none of these pages in the sidebar, and a direct link shows the permission state of [section 13](#13-states). The lead of a team is the one exception, and section 15.34 has it. Inside a project every control follows the `permissions` the server sends with that project. The membership carries the permissions of the organization role alone, and they decide the organization pages.
4. **Nobody gets more than they have.** ADR 0010 has six rules for this, and the server checks each one again when the change is made. The interface follows them in three ways.
   - **It compares only where the comparison is the whole rule.** That is the set of a role against the person's own set: when a role is chosen for someone, and when a box of a role is ticked. A role the person may not give is disabled in its select and reads "Admin · has permissions you do not have". A box is covered under "A role's page".
   - **Everything else is the server's.** Whether a person may add to a team, remove a member, change a service account or make a key for it depends on everything that team, member or account can do in each of its projects. The interface does not work that out. **Provisional:** each role, team, member, service account, key and project access says what the caller may do with it, as `can_remove` does for a passkey (question 52 c). The contract has one such word, `you_lead` on a team. A control that would be refused is then disabled, with the reason under its row. Until then the control is there for everyone with the permission, and the refusal is shown.
   - **A refusal is the server's sentence.** It stands under the row it belongs to ([section 12.2](#122-behaviour)) or above the buttons of the dialog, in the failure state these pages already have, and "Nothing was changed." follows it. The dialog stays open, what was typed is kept, and the interface ticks or switches nothing by itself.

   | Answer | Where | What the person reads |
   | --- | --- | --- |
   | `403` `role_exceeds_your_own` | A role chosen for a member, an invitation, a service account or a project, and the save of a role | The server's sentence: "The Admin role has permissions you do not have." |
   | `409` `last_owner` | The role of the last owner is changed, or they are removed or leave | "An organization needs at least one owner." and under it "Make someone else an owner first." |
   | `409` `limit_reached` | A create, an add, a give | Rule 6 |
   | `403` `role_exceeds_your_own`, for everything the other side can do | Adding to a team, removing from it, deleting it, changing or deleting a service account, removing a member | The server's sentence |
   | `403` `own_access` | Giving or changing one's own project access | The server's sentence. Nobody is offered access for themselves: the person's own name is not among the choices of "Give access", and a `caption` under the field says "You are not in this list. Nobody gives access to themselves." **0.23.** A person can end their own access, so their own row keeps "Remove access" and has no "Change role" |
   | `409` `access_exists` | Giving access to a team, member or service account that got a role in that project meanwhile | The state table of [section 15.34](#1534-teams-and-project-access) |
   | `403` `scopes_exceed_your_own` | Making or rotating a key of a service account | The server's sentence above the buttons ([section 15.35](#1535-service-accounts)) |
   | `409` `role_in_use` | Deleting a role | "Delete", below |
   | `409` `name_taken` | A name that a role, a team or a service account of the organization has | Beside the field |
   | `409` `service_account_disabled` | Making or rotating a key of a disabled account | Section 15.35. The controls are disabled before the press |
   | `409` `s3_key_revoked`, `409` `api_key_revoked` | Rotating a key that was revoked meanwhile | The server's sentence above the buttons, and the list read again |
   | `409` `s3_endpoint_disabled` | Making an S3 access key while the S3 endpoint is off | The reason of [section 15.28](#1528-s3-access), before the press |
   | `403` `permission_denied` | An act of a lead on a page that was open while they stopped being one | The server's sentence, and the page read again without its buttons |
   | A field the server refuses, in `errors`: `expires_at`, `scopes`, `prefix`, `role_id` | A key life beyond the limit, a scope of an S3 access key that its account lacks in that project, a prefix without its slash, a role that gives nothing in a project | The server's sentence beside that field |

   **0.23.** These are the codes of the contract at `95c8f7d`. `name_taken` is what the server answers, and the contract does not name it yet (question 52 b). An answer the interface does not know is shown in the server's sentence, in the same place.

5. **Read only is text.** A set of permissions that the person cannot change is a list of words with an icon each: `tick` and `text-primary` for what the role has, `minus` and `text-tertiary` for what it lacks. It is never a row of disabled checkboxes, which are too faint for a page that is read more often than it is changed. Assistive technology reads "Objects, Write, held" and "Objects, Delete, not held".
6. **Limits.** ADR 0010 sets them: 50 custom roles, 100 teams and 100 service accounts in an organization, 500 members in a team, 10 working API keys and 10 working S3 access keys of a service account, 200 teams, members and service accounts with access to one project, and 200 projects for one team, member or service account. One more answers `409` `limit_reached`. No page holds these numbers. **Provisional:** each list carries its limit and its count (question 52 i). At the limit the create button is then disabled, and the reason stands beside it: "acme has 50 custom roles, the most Parcel allows. Delete one first." Until then the button stays enabled, as [section 11.1](#111-button) prefers, and the refusal shows the server's sentence in the dialog or on the page, with what was typed kept.
7. **A save that got no answer** reads "Parcel got no answer. The role may have been saved.", with the noun of the page, and the page reads its data again. It never says "Not saved". **0.23.** Every create here takes an `Idempotency-Key`, so a repeat makes nothing twice: a role, a team, a service account, project access, and a key or a rotation. A change takes none and needs none, because sending it twice leaves the same state. **A thing that changed meanwhile.** The save of a role names the version the person saw, as `expected_updated_at`, the `updated_at` of the role as the exact string the server gave. Where the role changed since, nothing is saved, and the answer is `409` `role_changed` with the role as it is now in `current_role`, as the moderation policy answers. The page of a role has that state. A team and a service account have no such check. Their page reads them again when a review or a confirmation opens, as the sharing policy did before question 42.
8. **Sign in again.** The contract asks for a session on the paths of service accounts, of their keys and of the notices, and for invitations, so no API key reaches them. It asks for a sign-in from the last hour in one place, the longest life of a key ([section 15.32](#1532-requiring-two-step-sign-in)). On `403` `recent_sign_in_required` the account's dialog of [section 15.31](#1531-sign-in-and-security) opens over the page, and the request is never sent again by itself.
9. **Offline, suspended and set-up needed** are the states of section 13 as built. Offline, a list stays readable, every control that writes is disabled with that reason, and a role that is being edited keeps its ticks under the line "Your choices are kept. You can save them when Parcel is connected again."
10. **Phone, keyboard and names.** Below `md` a table keeps the name and the status, and the other values move to the row's page or inspector ([section 12.4](#124-small-screens)). A dialog is a sheet. Every checkbox is named by its group and its label, "Objects, Delete". A result is announced in its own words: "Role saved", "3 members added".
11. **A personal organization** has one member and no teams. **Provisional:** whether it has Roles and Service accounts, which are useful for the keys of one person's automation (question 52 l). Until then its sidebar is what it is today.
12. **What a person cannot see is not there.** A project is absent for someone who has no permission in it, from their organization role or from project access: from the sidebar and the project list, from every count, from the command palette, and from every list that names projects. This holds for a member with the role Project Member in every project they were not given, and for everybody else in the same place. The interface draws the names and the numbers the server sent and adds nothing that points at the rest: no "and 3 more", no "2 of 12 projects", no empty row and no disabled row. A link to such a project shows what a project that does not exist shows, "This does not exist, or you do not have access to it.", and never the permission state with the owners by name, which would say that the project exists. ADR 0010 decides this for everybody, and for the S3 endpoint too: `404` for a project that someone was not given, and `403` for someone who was given it and lacks the one permission. The list of projects of someone without a project is empty, and that is no error. **0.23.** The contract cuts the lists: a member's access, a team's projects and a service account's projects leave out every project where the caller has no access. **0.24.** The contract cuts the counts too. `project_count` of a team and of a service account, and `holders` and `assigned` of a role, leave out every project the caller cannot reach. ADR 0010: "Someone whose organization role has a permission that counts in projects reaches all of them." So for an Admin and an Owner every number is whole. A count and its rows agree now, and a tab, a column and a facts line show the number the server sent. Version 0.23 counted the rows that were read. One thing follows for a role, under "Delete" below: the server can refuse to delete a role that reads as unused. **0.26.** Two exceptions, which ADR 0010 makes on purpose after the second security review. `api_key:read` shows every key of the organization with the ID of its project and its bucket and with its prefix, and `audit:read` shows the events of every project, and so its name and the names of its buckets and files, "also in projects that the reader cannot open". The reason is the ADR's: whoever looks after keys has to see all of them to revoke them, and a list that hides some would say that there are no others. Neither permission opens anything there, and no built-in role is affected. The server sends no name with such a key. The interface asks for none, makes none up and prints no ID: "Limited to" reads "A project you cannot open" or "A bucket you cannot open" ([section 15.35](#1535-service-accounts)).

**The list**

```text
acme / Roles                                                                          [ Create role ]
Role                           Permissions   Held by
▣ Owner           Built in     33            2 members
▣ Admin           Built in     31            3 members
▣ Developer       Built in     17            8 members · 1 team · 3 service accounts
▣ Viewer          Built in     5             1 member
▣ Project Member  Built in     1             4 members · 1 service account
▣ Docs editor     Custom       12            2 teams                                                ⋯
▣ Release bot     Custom       4             2 service accounts                                     ⋯
```

- A row is a 20 px neutral tile with `user-tag`, the name at 600, the tag "Built in" or "Custom", and the number of permissions. A description, where the role has one, stands under the name in `caption`, on one line. The built-in roles come first, from the strongest down, then the custom ones by name. The list is at most 55 rows and is never paged. **0.24.** It has the filter field of the other lists, which matches the name and the description. Version 0.23 allowed none, and 55 rows are enough to want one.
- **Held by.** A role says who has it. `holders` counts members, teams and service accounts, each once, whether they have the role in the organization or in a project, and the cell names the kinds that are not zero. `assigned` counts every use, open invitations too. So a role with no holder and an `assigned` above zero reads "Open invitations only", and a role with neither reads "Nobody". The contract has both, with `members`, `teams` and `service_accounts` inside `holders`. A member who has the role through a team alone counts under the team. **0.25.** The page offers to delete a role when `assigned` is 0. That is no promise that the server agrees: the answer can still be `409` `role_in_use`. **0.24.** Both numbers leave out a use in a project the caller cannot reach (rule 12). The cell shows what the server sent, and "Delete", below, has the one case where that is not everything.
- Opening a row leads to the role. The menu of a custom role has "Duplicate" and, last, "Delete". A built-in role has "Duplicate" alone. The menu is absent without `role:manage`.

**Project Member**

**0.22.** The fifth built-in role is for a member who works in some projects and has no business in the others. Such a member finds and opens only the projects they were given, directly or through a team. Every other project is absent for them, as rule 12 says.

- **Its page** is read only, as every built-in role is. Under "Built-in roles cannot be changed." stands one more line: "A member with this role sees only the projects they are given. Give access on a project's Access page, or add the member to a team that has it." It has `org:read` and nothing else, so it reaches a project only through project access. It cannot read members, teams, service accounts, keys or the audit log, because each of them says something about other projects, and it cannot make API keys. An organization that wants one of these for such members makes a custom role.
- **Where a role is chosen**, the hint under the select reads "Sees only the projects they are given." while Project Member is chosen. The role alone opens nothing, so the member's inspector says what is missing and offers "Give access" ([section 15.34](#1534-teams-and-project-access)).
- **A service account** can have it too, since ADR 0010 keeps Owner alone from a service account. It is the role for an account that should reach two projects and no others.
- **What that member sees.** The sidebar, the project list, every count and the command palette hold their projects alone. With none, the work area shows "Nothing to open" (section 15.34). The organization scope has no Members, Teams, Roles or Service accounts for them, by rule 3. A team they lead is the one exception (section 15.34).
- **Changing a member to Project Member** takes every project away that only the old role opened. It applies on selection and offers Undo, as every change of a role does, and the inspector then reads "Only the projects below" on its first line.

**A role's page**

```text
acme / Roles / Release bot                                                    [ Save changes ]

Name           [ Release bot                    ]
Description    [ Publishes release builds       ]
Role ID        3f2a9c1e-8d04-4b7a-9e61-52c0a1f8b771  ⧉
Held by        2 service accounts

Permissions
Organization        Read, every role has it     ☐ Update
Members             ☐ Read    ☐ Manage
Roles               ☐ Manage
Teams               ☐ Manage
Service accounts    ☐ Manage
API keys            ☐ Read    ☐ Create    ☐ Revoke
Audit log           ☐ Read
Projects            ☑ Read    ☐ Create    ☐ Update    ☐ Delete    ☐ Give access
Buckets             ☑ Read    ☐ Create    ☐ Update    ☐ Delete
Objects             ☑ Read    ☑ Write     ☐ Delete
Share links         ☐ Create
                    ☐ Read own    ☐ Update own    ☐ Revoke own
                    ☐ Read all    ☐ Update all    ☐ Revoke all    ☐ Manage settings

In a project, only Projects, Buckets, Objects and Share links count.
```

- **0.22. The matrix of version 0.8 is gone.** The permissions are the list that "Create API key" has: a group for each area, and in it a labelled checkbox for each permission. The permissions do not fit a grid of areas against five actions, because Write, Revoke, Manage and "Give access" are no columns, and a list needs no column that stands for something else. One component draws both pages.
- **Groups and labels.** The table below is the order and the wording. **Provisional:** the server lists every permission with its group, its label and its order (question 52 a), and the interface then draws that list. Until then the interface holds this table, as "Create API key" holds its groups today. A permission it does not know gets a group named after the part before the colon or the first dot, in sentence case, after the known groups, and the rest of its name as its label. So a permission of a later phase appears without a change here.

  | Group | Permissions and labels, in order |
  | --- | --- |
  | Organization | `org:read` Read, `org:update` Update, `org:delete` Delete, `org.security.manage` Manage security |
  | Members | `member:read` Read, `member:manage` Manage |
  | Roles | `role:manage` Manage |
  | Teams | `team:manage` Manage |
  | Service accounts | `service_account:manage` Manage |
  | API keys | `api_key:read` Read, `api_key:create` Create, `api_key:revoke` Revoke |
  | Audit log | `audit:read` Read |
  | Quotas | `quota:manage` Manage. **0.28.** From ADR 0011. Owner and Admin have it. No key can have it, so the list of "Create API key" never shows it ([section 15.36](#1536-usage-and-quotas)) |
  | Projects | `project:read` Read, `project:create` Create, `project:update` Update, `project:delete` Delete, `project:grant` Give access |
  | Buckets | `bucket:read` Read, `bucket:create` Create, `bucket:update` Update, `bucket:delete` Delete |
  | Objects | `object:read` Read, `object:write` Write, `object:delete` Delete |
  | Share links | `shares.create` Create. Then a line for the person's own links: `shares.read.own` Read own, `shares.update.own` Update own, `shares.revoke.own` Revoke own. Then a line for everyone's: `shares.read.all` Read all, `shares.update.all` Update all, `shares.revoke.all` Revoke all, `shares.settings.manage` Manage settings |

- Under "Share links", in `caption`: "'All' includes a person's own links. Every change or revocation of someone else's link is in the audit log." A role with "all" and without "own" still reaches the person's own links, so each box is drawn as it is stored.
- **What a custom role always has, and never.** Every custom role has `org:read`. It is no checkbox: the group reads "Read, every role has it" with `lock`. `org:delete` and `org.security.manage` stay with owners, so a custom role does not show them, and a `caption` under the group says "Deleting the organization and its security setting stay with owners." The page of Owner shows both as held.
- **What counts in a project.** One `caption` line under the list, always: "In a project, only Projects, Buckets, Objects and Share links count." A role is also given for one project ([section 15.34](#1534-teams-and-project-access)), and its other permissions do nothing there.
- **A box the person may not tick.** A permission the person does not hold is a disabled checkbox. One sentence under the list names all of them and is tied to each: "You cannot give what you do not have yourself: Members, Manage." The interface ticks nothing by itself. **0.24.** The box has to read as disabled: its border and its label take `text-disabled`, its ground takes `bg-disabled`, and it shows no pointer. The [first visual review](reviews/fable-roles-visual-review-1.md) found it looking like a box that works (N2). The sentence names the permissions as far as five. Above five it counts them, because a person with a small role got a paragraph of 24 names: "You do not have 24 of these permissions yourself, so you cannot give them." It stays tied to each disabled box.
- **A role the person may not change.** Changing a role needs every permission it has now and every one it has afterwards. A custom role that holds a permission the person lacks is therefore read only for them, in the form of rule 5, under the line "This role has permissions you do not have, so you cannot change it." The same form, under "Built-in roles cannot be changed.", shows a built-in role to everyone. Its header button is "Duplicate role", a default button, for a person with `role:manage`.
- **Name.** Used once in the organization, whatever its case, and never the name of a built-in role. A name that is taken reads "A role with this name exists." beside the field. **0.23.** The server answers `409` `name_taken`, for a role, a team and a service account alike.
- **Description** is optional, one line, at most 500 characters. It says what the role is for, and the list and every role select show it.
- **Role ID** is a read-only value in `code` with a copy button, for people who call the API. The key of a custom role is `custom-` and that ID, so it is the last part of the route and is shown nowhere else. No field of the page asks for a key.
- **Held by** is the cell of the list as a line of text.
- "Save changes" is the primary button in the page header. It is disabled until something differs.

**Create role** is the same page at `/:org/-/roles/create`, empty, with one more field under the name: "Start from", a select of "Nothing" and every role. It fills in the list with that role's set, cut down to what the person may give. Where something was cut, a `caption` under the select says so: "Started from Admin, without 2 permissions you do not have." The primary button is "Create role". It leads to the new role's page, with the toast "Role created". "Duplicate" opens this page with "Start from" set and the name "Release bot copy".

**Saving a role**

- A role nobody uses, and a change of the name alone, are saved at once, with the toast "Role saved".
- A role that is in use opens a review first, in the dialog of the sharing policy:

```text
Save changes to "Release bot"?

2 service accounts get these rights with their next request. Their keys change with them.

Added      Objects, Delete
Removed    Buckets, Update

                                                Cancel   [ Save changes ]
```

- The first sentence names who is touched, by kind, from "Held by": "8 members, the members of 1 team and 3 service accounts get these rights with their next request."
- "Added" and "Removed" list the permissions by group and label. A list with nothing in it is absent.
- **The person's own role.** Where the role is the organization role of the person who edits it, a `caution` callout stands above the buttons: "This is your own role. What you remove, you lose too."
- `403` `role_exceeds_your_own` leaves the review open with the server's sentence and "Nothing was changed."

**Delete.** A role nobody uses is deleted after one confirmation: `Delete role "Release bot"?`, "Nobody has it. Deleting it cannot be undone." and the button "Delete role". A role in use cannot be deleted, and members, open invitations, service accounts and project access all count as use. The dialog then has no destructive button:

```text
Role "Release bot" is in use

2 service accounts have it. Give them another role first.

                                                                 Close
```

The sentence comes from "Held by". A role that open invitations alone use reads "It is in open invitations. Withdraw them, or invite with another role, first." **Provisional:** the holders as a list the dialog can link (question 52 b). Until then the dialog names where to look: "Members, Teams, Service accounts and the Access page of each project show who has it."

**0.24. In use where the person cannot see.** `holders` and `assigned` leave out projects the caller cannot reach, and the server still answers `409` `role_in_use` for a role that is used there. ADR 0010: "That says that the role is used, but not where." This can happen to a person with `role:manage` whose organization role has no permission for projects, buckets, objects or share links. They read "Nobody", confirm, and are refused. The confirmation then stays open and loses its destructive button, so that "Close" is left. **0.25.** Its own sentence, "Nobody has it. Deleting it cannot be undone.", goes with the button, because the answer has just said otherwise. Above "Close" stands the server's sentence with "Nothing was changed.", as rule 4 has it, and one line of the interface: "You cannot see who has it. An owner of acme can." The row keeps what the server sent. This is the one place where a page says that something exists which the person cannot see. It says no more than the server's answer does: no name, no number and no project.

**Choosing a role.** Wherever a role is chosen (Members, invitations, project access, service accounts), custom roles are in the same select, after the built-in ones and a separator. The hint under the select is the description of the role that is chosen. A role the person may not give is disabled there, as rule 4 says. A service account is never offered Owner, which it cannot have, and project access is never Owner either. **0.23.** For project access a role with no permission for projects, buckets, objects or share links is not offered: it would give nothing there, and the server refuses it. Project Member is one of them.

| State | Design |
| --- | --- |
| Loading | The table skeleton for the list. The form skeleton for a role, with the group names of the permission list real |
| Empty | The list always holds the five built-in roles. Under it, when there is no custom role: "No custom roles yet. A custom role gives exactly the permissions you tick." |
| Empty, no results | **0.24.** "No roles match." and "Clear filter" |
| Error | Section 13. A failed save keeps every tick |
| Permission denied | Without `member:read`: the permission state, with `member:read` and the owners by name. Without `role:manage`: every role in the form of rule 5, and no "Create role", no menu and no "Save changes" |
| The role has permissions the person lacks | Read only, with its line |
| Limit reached | Rule 6 |
| The role changed while it was open | Rule 7, `409` `role_changed`. The `caution` callout "Not saved. This role changed while you were editing." above the list, the role of the answer in place of the old one, and the person's own ticks kept as unsaved choices where they still differ |
| The role was deleted meanwhile | "This role no longer exists." in place of the form, with a link to Roles |
| Name taken | Beside the field |
| No answer | Rule 7 |
| Offline | Rule 9 |

### 15.34 Teams and project access

**Question:** Why can this person see that project? **Template:** List, and a Detail page per team. **Route:** `/:org/-/teams` and `/:org/-/teams/:team`, and in a project `/:org/:project/access/people`. Phase 2.

**0.23.** Follows ADR 0010 and its contract at `95c8f7d`. The rules of [section 15.33](#1533-roles) apply.

Every member and every service account has exactly one organization role, and it holds in every project. **Project access** gives a team, a member or a service account one role in one project. It only adds, and there are no deny rules:

```text
permissions in a project = organization role + project access of the actor + project access of the actor's teams
```

A team is a named group of members. It has no rights of its own until it gets access to a project, and it never has a role in the whole organization. Only people are in teams. A team can have leads, who look after who is in it. So every answer to the question above is a short list, and this area exists to show that list.

- **The word is "project access".** The buttons are "Give access", "Change role" and "Remove access". The interface never says "grant", which is the name of the permission in code alone.
- **To keep someone to some projects**, they get the role Project Member ([section 15.33](#1533-roles)), and project access where they should work. The line above a team's tables says so, where the question comes up.

**The list**

```text
acme / Teams                                                                          [ Create team ]
[ Filter teams…              ]
Team                       Members   Project access   Created
▣ Platform   You lead      6         2 projects       12 Mar 2026                                 ⋯
▣ Design                   4         1 project        2 Apr 2026                                  ⋯
▣ Contractors              2         None             19 Nov 2026                                 ⋯
```

- A team is a thing and not a person: a square neutral tile, never a round avatar. **0.22.** Its icon is `profile-2user`. Versions before gave it `people`, which Members and People carry in the sidebar ([section 9.4](#94-registry)).
- Columns: name, number of members, number of projects it has access to, created. The description stands under the name in `caption`, on one line. **0.23.** The contract gives `member_count`, `project_count` and `you_lead` for each team, oldest first. **0.24.** `project_count` is the number of projects the caller can reach (rule 12 of [section 15.33](#1533-roles)), so it agrees with the rows of the tab "Project access". A team the person leads carries the tag "You lead". **Provisional:** the names of each team's leads and of its first projects (question 52 e). The column "Leads" and the projects by name come with them.
- "Create team" is a dialog of `--pc-layout-dialog-sm` with the name and an optional description. It leads to the team's page. A name that is taken reads "A team with this name exists." beside the field.
- The row menu has "Edit details", for a person with `team:manage` and for a lead of that team, and last "Delete", for `team:manage` alone.

**A team's page**

```text
acme / Teams / Platform                                                    [ Add members ]  [ ⋯ ]

▣ Platform
Builds and runs the delivery pipeline
6 members · led by Mira Okafor · access to 2 projects · created 12 Mar 2026

A team only adds access. To keep someone to some projects, give them the role Project Member.

Members 6     Project access 2

Person                                  Organization role    Added
◔ Mira Okafor  mira@acme.dev    Lead    Admin                12 Mar 2026                        ⋯
◔ Jon Abel     jon@acme.dev             Project Member       14 Mar 2026                        ⋯
```

- The title block is a 32 px tile, the name in `title-2`, the description where there is one, and one line of facts. The line under it stands above both tabs, always. The page menu has "Edit details", a dialog with the name and the description, and "Delete team".
- **Members.** The table of Members with the columns person, organization role and the date they were added. **0.23.** A member of a team has the name, the email, the date and `lead`. The tab reads all of them, at most 500, so leads stand first and the line of facts can name them. **Provisional:** a member of a team carries their organization role (question 52 e), and until then that column is absent. The primary button of this tab is "Add members".
- **The row menu** has "Make lead" or "Remove as lead", and last "Remove from team". A person who may only remove has the one action "Remove" in the row, in place of a menu with one entry.
- **Add members** is a dialog: a combo box over the members of the organization that searches as the person types, where each choice joins a list under the field and can be taken out again. Members of the team are not among the choices. The button counts: "Add 3 members". Under the list, where the team has project access: "They get this team's access to 2 projects with their next request." Only members can be added. A line at the foot says "Someone who is not a member of acme is invited first.", with a link to Members.
- Adding someone needs everything the team can do in its projects. A refusal stands above the buttons with "Nobody was added.", and the list of choices stays.
- **Remove from team** acts at once and offers Undo in a toast: `Removed Jon Abel from "Platform"`. It is one of the cases where undo is real. A refusal stands under the row.
- **Project access.** A table of what the team was given: project, role and the date, with "Change role" and "Remove access" in each row menu. The primary button of this tab is "Give access", for a person with `project:grant`. The tab needs `team:manage`, or being a lead of the team, and is absent without both.
- **Give access** is a dialog with two fields. From a team's page they are "Project", a select of the projects the person can see, and "Role". Under the role, in `caption`: "In a project, only the role's permissions for projects, buckets, objects and share links count." A project the team already has access to is not among the choices. Its role is changed in its row.
- **Change role** is the role select in the row. It applies on selection and offers Undo, as a member's role does ([section 15.14](#1514-organization-settings)).
- **Remove access** asks first, because it can stop the work of several people at once:

```text
Remove Platform's access to "web-assets"?

Its 6 members lose the rights of Admin there with their next request. What they have from
their organization role, from another team or directly stays.

                                                    Cancel   [ Remove access ]
```

- **Delete team** confirms with what ends: `Delete team "Platform"?` and "6 members lose the access this team gave them in 2 projects. Their accounts and their organization roles stay." It takes no typing.
- Someone who leaves the organization leaves its teams. The dialog that removes a member says so ("Members", below).

**A team's leads**

**0.22.** A team can have leads. Being a lead is a mark on a person's place in that one team. It is no role and no permission, and it gives nothing in a project. A team can have several leads or none, and a team without one is looked after by the people with `team:manage`.

| A lead of a team can | A lead cannot, without `team:manage` |
| --- | --- |
| Read the team, its members and its project access | Read another team because of it |
| Change its name and description | Create or delete a team |
| Add members of the organization, and remove members | Make anyone a lead, or remove another lead |

- **The mark.** A lead's row in the tab Members carries the tag "Lead" after the name. The line of facts says "led by Mira Okafor", or "led by Mira Okafor and 1 other". In the list of teams the person's own teams carry "You lead". **Provisional:** in a member's inspector the line of a team they lead carries the tag too (question 52 e).
- **Making a lead** is for a person with `team:manage` who has everything the team can do, in the row menu of a member of the team: "Make lead", or "Remove as lead". It sends `setTeamLead` with `lead`, and applies at once, with the toast `Mira Okafor now leads "Platform"` and Undo.
- **Stepping down.** A lead can give up their own mark and nobody else's: the menu of their own row has "Step down as lead". It asks first, because only a person with `team:manage` can give the mark back: `Step down as lead of "Platform"?`, "You stay in the team. Someone who manages teams has to make you a lead again.", and the button "Step down".
- **What a lead has** on the page of a team they lead: "Add members" in the header, "Remove" for every member who is no lead, "Edit details" in the page menu, and the tab "Project access" to read. The dialogs and the confirmations are the ones above.
- **What a lead does not have.** No "Delete team", no "Make lead", no "Remove" on another lead, no "Create team", and nothing on a team they do not lead. These controls are absent and not disabled, as for everyone without the permission. "Give access", "Change role" and "Remove access" follow `project:grant` for a lead as for anybody.
- **A lead passes on only what the team has**, and has all of it as a member of the team. Rule 4 of section 15.33 is checked all the same, and a refusal stands above the buttons with "Nobody was added."
- **A lead who cannot read members.** The list of members needs `member:read`, which a Project Member lacks. Such a lead has Teams in the sidebar, with the teams they lead alone, and no Members. **0.23.** The membership does not say that a person leads a team. For a person without `member:read` the app asks `listTeams` once when the organization opens: a list means Teams is shown, and `403` means it is not. In "Add members" the combo box gives way to a field "Member ID", in `code`, with the help "Your role cannot search the members of acme. Paste the ID of a member. Someone who can read Members finds it in that member's details." Its button is "Add member". **Provisional:** a lead can search the members of the organization by name to add them, and the membership says that the person leads a team (question 52 r). The combo box then stays for every lead, and the sidebar needs no request.
- **Leaving.** Whoever leaves the team, or the organization, is no lead any more. Removing oneself from a team asks first and offers no Undo, for a lead and for everyone else: `Leave "Platform"?`, "You lose the access it gave you in 2 projects, and you stop leading it.", and the button "Leave team". The second half of the sentence is for a lead alone. **0.26.** A team with no project gives nothing to lose, so the sentence is "You stop leading this team." for a lead and "You will no longer be a member of this team." for everyone else. The number of projects is the team's `project_count`, the one the facts line shows.
- Being a lead works only signed in. No API key acts as one.

**Why someone has access**

This is the answer to the question of this section, and it is shown in three places: for one member, for one service account and for one project. In each the list is the server's. The interface adds no line and merges none, and it never works out a set of permissions from roles by itself.

**A member.** In Members a row opens the inspector:

```text
◔ Jon Abel                                                                          ⋯   ✕
jon@acme.dev · joined 14 Mar 2026

Access
From                    Role          Where
Organization role       Developer     Every project               Change role
Team Platform           Admin         web-assets
Team Platform           Developer     mobile-builds
Given directly          Viewer        internal-packages

What Jon can do in   [ web-assets ▾ ]
Developer and Admin together.

Projects     ✓ Read       ✓ Update     ✓ Delete     – Give access
             Developer    Developer    Admin · Team Platform
Buckets      ✓ Read       ✓ Create     ✓ Update     ✓ Delete
             Developer    Developer    Developer    Admin · Team Platform
```

- **Access** is one line for each source: where it comes from, the role and where it holds. A team and a project are links, and so is a role. "Organization role" is always the first line and holds in "Every project". For a role that opens no project by itself, Project Member first of all, it reads "Only the projects below". With nothing below, a `caution` line stands under the list: "No project is open to Jon yet." The other lines are in the server's order, oldest first, and "Load more" stands under the last one while there are more.
- **One request gives the sources of one member:** `getMemberAccess`, which needs `member:read`. Its `role` is the organization role. Each row of `data` is one project access, with its `project`, its `role` and its `team`. A row without a team was given directly and reads "Given directly". The request leaves out every project where the person who asks has no access, and the inspector adds no hint of them (rule 12 of section 15.33). It never shows a list that looks complete and is not.
- **What they can do in a project.** A select of the projects in the list above, and under it the roles that add up, by name. **Provisional:** the server gives the permissions the member has in that project, each with the sources that give it (question 52 f). They are drawn in the form of rule 5 of section 15.33, with the role and the team under each held permission in `caption`. Until then the sentence with the role names is all, and each role is a link to its page.
- **What stops access that is listed.** The list says what was given. Where it does not hold at the moment, a `caution` callout stands above it and says why: "Shut out until they set up two-step sign-in. The access below holds again after that." for a member with `two_step` `shut_out`.
- **The person's own row** carries the tag "You", and its inspector is titled "Your access". **0.23.** The request needs `member:read` for one's own sources too, so a person without it has no such list.
- **Change role** is the role select on the first line, for a person with `member:manage`. It applies on selection and offers Undo.
- **Give access** is a default button beside the heading "Access", for a person with `project:grant`. Its dialog is the one of a team's page, with "Project" and "Role". The person's own inspector does not have it.
- **Member ID** is a read-only value in `code` with a copy button, at the foot of the inspector, for people who call the API and for a lead who adds by ID.
- **The inspector menu** has "Remove from organization", for a person with `member:manage`, or "Leave organization" on the person's own row.

**Members, since 0.22.** The page has its table, its filter for two-step sign-in and no control that writes. With this version a row opens the inspector above, and two acts follow the rules of ADR 0010:

| Act | Design |
| --- | --- |
| Change role | The chosen role shows with a spinner until the server answers. On a refusal the old role returns and the reason stands under the row |
| Remove from organization | A confirmation: `Remove Jon Abel from "acme"?`, then "They lose their organization role, their place in 2 teams and their access to 1 project.", then "Their 3 API keys and 1 S3 access key are revoked at once, and stay revoked if they come back. To keep automation running, make keys for a service account first.", with a link to Service accounts. **Provisional:** the numbers (question 52 f). **0.23.** Until then both sentences stand without them: "They lose their organization role, their place in every team and their project access." and "Their API keys and S3 access keys are revoked at once, and stay revoked if they come back." The button is "Remove member" |
| Leave organization | The confirmation that exists for a member who is shut out ([section 15.32](#1532-requiring-two-step-sign-in)) |
| The last owner | `409` `last_owner`, as rule 4 of section 15.33 words it. **Provisional:** the member says in advance that the role cannot be changed and that they cannot be removed, with the reason (question 52 c). The select and "Remove from organization" are then disabled with the reason under the row. Until then the refusal says it. The interface never counts the owners itself: the list of members is read in pages, and a count from a page is wrong |
| A role or a removal the person may not make | The server's sentence under the row. Removing a member needs everything that member can do in each of their projects |

Invitations are not part of this version. They gain one thing: custom roles in their role select, with rule 4. An invitation cannot name a team. The owner left that out for now.

**A project.** Access, area 10 of the project navigation, gets two tabs. "Keys" is the page that exists, at the same route. "Who has access" is new, at `/:org/:project/access/people`:

```text
acme / web-assets / Access                                                        [ Give access ]

Keys 12     Who has access 4

[ Filter by name…            ]
Who                        Kind               Role          Since
▣ Platform                 Team · 6 members   Admin         12 Mar 2026                          ⋯
▣ Design                   Team · 4 members   Developer     2 Apr 2026                           ⋯
◔ Ada Brandt               Member             Viewer        3 May 2026                           ⋯
▣ ci-release               Service account    Release bot   12 Mar 2026                          ⋯

Members and service accounts whose organization role can read projects reach web-assets too.
They are not in this list.
```

- The table is the project access of this project: who, the kind, the role and the date. A round avatar for a person, a square tile with `profile-2user` for a team and with `cpu` for a service account. It is at most 200 rows, read whole and sorted by a press on a header.
- **The line under the table stands always**, because the table is not everyone who can open the project. **Provisional:** the server names who reaches the project by organization role, or counts them (question 52 g). The line then carries the number and a link to Members with that filter. Until then it is the sentence above.
- "Give access" is the primary button for a person with `project:grant` in this project. Its dialog has "Who", a combo box over members, teams and service accounts, each drawn with its shape, and "Role". A role is compared with what the person can do in this project. Whoever has access already is not among the choices.
- A person with `project:grant` whose organization role cannot read members has nobody to choose. The dialog says so in place of the field: "Your role cannot read the members of acme. Ask an owner for `member:read`."
- **0.23.** The person's own row has "Remove access" alone: nobody changes their own access, and anyone can end it. The role select offers no Owner and no role that gives nothing in a project.
- The row menu has "Change role" and "Remove access", as on a team's page. Removing a member's or a service account's access confirms with one sentence: "Ada Brandt loses the rights of Viewer in web-assets. What they have from their organization role or a team stays."
- The tab needs `member:read` or `project:grant`. Without both it is absent, and Access is the keys alone, as today.

**Nothing to open.** A Project Member who has no project access yet signs in to an organization without a project they can see, and so does anyone else whose role opens none. Their list of projects is empty, and that is no error. The work area shows one neutral state, not the first-run state of a new organization: a 56 px neutral tile with `folder-2`, "No project is open to you in acme", and "Ask Mira Okafor for access to a project.", with the owners by name. There is no "Create project" unless the role has `project:create`. **0.23.** The state is shown when the list of projects is empty and the organization role lacks `project:read`. With `project:read` an empty list means that acme has no project, and the first-run state stands.

| State | Design |
| --- | --- |
| Loading | Skeleton rows in each table. The inspector shows its header at once and skeleton lines under "Access" |
| Empty, no teams | A 56 px neutral tile with `profile-2user`. "No teams yet". "A team gives several members the same access to a project." Primary "Create team" |
| Empty, a team without members | In the tab: "Nobody is in this team yet." and "Add members" |
| Empty, a team without project access | In the tab: "This team has no access yet, so being in it changes nothing." and "Give access" |
| Empty, a project where nothing was given | In the tab: "Nobody was given access to web-assets alone." The line about organization roles stays under it |
| Empty, no results | "No teams match." and "Clear filter" |
| Error | Section 13. A tab that fails shows its own error with "Try again", and the other tab works |
| Permission denied | Rule 3 of section 15.33. A member with `member:read` reads teams and their members without buttons |
| Nobody gets more than they have | Rule 4 of section 15.33 |
| Access was given meanwhile | `409` `access_exists`: "Platform has access to web-assets already." above the buttons, and the table read again |
| A lead without `member:read` | "A team's leads", above: Teams with their teams alone, and "Member ID" in place of the combo box |
| The person stopped being a lead meanwhile | The act is refused in the server's sentence, and the page reads again without its buttons |
| A project the person cannot see | Rule 12 of section 15.33. It is in no list and no count, and no line says that something was left out |
| Limit reached | Rule 6 of section 15.33. The words for a team that is full: "Platform has 500 members, the most Parcel allows." |
| The team was deleted meanwhile | "This team no longer exists." in place of the page, with a link to Teams |
| A member left meanwhile | Their row is gone at the next read. An act on it answers `404`: "Jon Abel is no longer a member of acme.", and the list reads again |
| A personal organization | No Teams page. It has one member |
| Offline | Rule 9 of section 15.33 |

### 15.35 Service accounts

**Question:** Which machines act in this organization, with what rights, and when do their keys expire? **Template:** List, and a Detail page per account. **Route:** `/:org/-/service-accounts` and `/:org/-/service-accounts/:account`. Phase 2.

**0.23.** Follows ADR 0010 and its contract at `95c8f7d`. The rules of [section 15.33](#1533-roles) apply. **0.24.** And the contract after the security review, as far as `bcefd32`: a second rotation, signed URLs that end with their key, `previous_secret_expires_at` on a key and `unseen` on the notices. **0.25.** Both names are final: the last commit of the branch is `bedb607`, and the contract did not change after `bcefd32`. **0.26.** The branch went on after the second security review and ends at `6f8c525`. The contract gained descriptions and no field: who sees where keys belong, the key behind a signed upload, and what counts as the last use of a key.

A service account is an actor that is not a person. It belongs to the organization and stays when people leave, which is the reason it exists. It has one organization role, which is never Owner, and it can have project access. It is in no team. It cannot sign in. It works only through its keys, which are API keys and S3 access keys, and every key expires.

```text
acme / Service accounts                                                  [ Create service account ]

⚠ Keys that expire soon                                                              Mark as seen
nightly · API key of backup-nightly           expires in 2 days, on 30 Dec 2026, 14:02 UTC   Rotate
ci-upload · S3 access key of ci-release       expires in 6 days, on 3 Jan 2027               Rotate

[ Filter service accounts…   ]   ☐ Keys that expire soon
Name               Role             Keys                    Last used     Created         Status
▣ ci-release       Release bot      2 · expires in 6 d      4 min ago     12 Mar 2026     ✓ Active       ⋯
▣ backup-nightly   Project Member   1 · expires in 2 d      9 h ago       2 Apr 2026      ✓ Active       ⋯
▣ old-importer     Developer        1                       94 d ago      19 Jan 2026     ⊖ Disabled     ⋯
```

- A service account is a thing: a square neutral tile with `cpu`. It never gets a round avatar, in any list or in Activity.
- Columns: name, organization role, keys, last use of any key, created, status. There is no "Created by": ADR 0010 keeps who made a thing in the audit log alone, and the account's Activity tab shows it. The description stands under the name in `caption`, on one line. The list is at most 100 rows and is read whole.
- **Keys** is the number of keys of both kinds that are not revoked and not expired: `working_key_count` and `working_s3_key_count` together. An account with none reads "No working key" in `text-tertiary`: it can do nothing. Where one of them expires within 14 days, the cell adds the status label "expires in 6 d" (`caution`, `warning`), for the key that expires first, and the checkbox "Keys that expire soon" keeps the accounts with such a label, as "Without two-step sign-in" does in Members. **Provisional:** the list carries the nearest expiry of each account (question 52 h). Until then the label and the checkbox are absent from the list. The notices above it and the account's page have both.
- **Status** is "Active" (`success`, `tick-circle`) or "Disabled" (neutral, `minus-circle`), from `disabled_at`.
- **Create** is a dialog: a name, an optional description and an organization role. The role select follows [section 15.33](#1533-roles) and does not offer Owner. The result leads to the account's page, where its first key is made. A name that is taken reads "A service account with this name exists." beside the field.

**An account's page**

```text
acme / Service accounts / ci-release                               [ Create key ]  [ ⋯ ]

▣ ci-release   ✓ Active
Publishes release builds · Release bot · created 12 Mar 2026
It cannot sign in. It acts only through its keys, and every key expires.

Keys 2     Access 3     Activity

Name        Kind            Key          Limited to                     Last used   Expires               Status
ci-main     API key         pcl_4kd9…    web-assets                     4 min ago   in 41 d               ✓ Active      ⋯
ci-upload   S3 access key   PCLAK7Q2…    release-artifacts · builds/    1 h ago     in 6 d · 3 Jan 2027   ⚠ Expiring    ⋯
```

- The line "It cannot sign in. It acts only through its keys, and every key expires." is always under the title block.
- **Keys.** The table of [section 15.13](#1513-api-credentials), limited to this account, with the column "Kind" and without "Created by". The two kinds are two lists in one table, as a person's are in [section 15.28](#1528-s3-access). It needs `api_key:read`. The primary button of the tab is "Create key".
- **Last used** is in every row, as a relative time with the absolute one in the tooltip. A key that was never used reads "Never". **0.26.** For an API key the use of a signed URL that the key made counts too: the server moves `last_used_at` then, at most once a minute. ADR 0010: "So a key whose URLs are still in use does not look unused." The dialogs that revoke and disable give this time, and it now covers the URLs as well.
- **Limited to** names the project or the bucket of an API key, and the bucket and the prefix of an S3 access key. **0.26.** A key can be limited to a project or a bucket that the reader cannot open (rule 12 of [section 15.33](#1533-roles)). The server sends the ID and no name. The cell then reads "A project you cannot open" for an API key, and "A bucket you cannot open" for an S3 access key, with the prefix after it as in every other row: "A bucket you cannot open · builds/". The words are in `text-secondary`, and the prefix stays in `code-small`. An ID is never printed in this column, and the cell is no link.
- **The page menu** has "Edit details", for the name and the description, then "Disable" or "Enable", and last "Delete".

**Creating a key.** The create page of section 15.13, with its field "Kind" (section 15.28), and with these differences.

- **It acts as the account.** The summary says so: "This key acts as ci-release. It never has more than ci-release has, and no more than you have now."
- **It always expires.** "Key expires" offers "1 day", "7 days", "30 days", "90 days" and "One year", with "90 days" chosen. It never offers "No expiry". The owner prefers short keys, so the two short choices stand first, and the help under the field says what they cause: "A key for a day gets no notice before it expires. A key for a week gets one, 3 days before." **0.24.** Version 0.23 had "A key for a day or a week causes no notice before it expires.", which is wrong for the week. ADR 0010 gives a key the notice of each point it was made before, so a key for a week skips the notice at 14 days and gets the one at 3.
- **The organization's longest life.** Owners can set a longest life under 366 days ([section 15.32](#1532-requiring-two-step-sign-in)). A choice beyond it is not offered. Where the longest life is none of the five, it is the last choice, in words: "120 days, the longest acme allows". Where it is under 90 days, it is the choice that starts chosen. Under the field, where a limit under 366 days is set: "acme allows 180 days at most." The summary names the date. **0.23.** The limit and the start value are `max_key_lifetime_days` and `default_key_lifetime_days` of `getServiceAccountSettings`, which everyone with `member:read` can read. The page always sends the date it shows, as `expires_at`.
- **Its scopes are the ones the person holds now**, as on the page for a person's key. A scope the account does not have at the moment is offered too and does nothing until the account gets it. **0.24.** Version 0.23 put "ci-release does not have this now." under each such box. On an account with a small role that sentence stood under nearly every box of the page. It is said once now, above the list: "ci-release has 5 of these scopes now. The others are marked "not now" and do nothing until it gets them." A box the account lacks carries the two words "not now" after its label, in `caption` and `text-tertiary`, and is tied to that sentence for assistive technology. The box is not disabled, and the person may tick it. Where the account has every scope that is offered, the sentence and the marks are absent. The page works this out for a key of the whole organization, from the permissions of the account's role. For a key that is limited to one project it does not: what the account has there depends on its project access, which rule 4 of [section 15.33](#1533-roles) leaves to the server. There neither the sentence nor a mark stands.
- **A key that can change access.** An API key of a service account can carry `member:manage`, `role:manage`, `team:manage` and `project:grant`, which no key of a person can. They stand in one group of the scopes, "Who has access", after the others. A key with one of them carries the tag "Changes access" in the caution tone, in the table and on its page, and its summary ends "It can change who has access to acme." No key changes the access of a service account, and none acts as the lead of a team.
- **Reveal once**, in the sheet of section 15.13 or of section 15.28.

**An S3 access key of a service account** is narrower than a person's. A person's is limited to a project or a bucket. This one is for exactly one bucket, for one prefix in it where wanted, and for the operations that are ticked:

```text
Bucket     [ release-artifacts ▾ ]
Prefix     [ builds/                      ]
           Ends with /. Empty means the whole bucket.

What it can do
☑ List objects    ☑ Read objects    ☐ Upload, replace and copy objects    ☐ Delete objects

S3 tools can list and read objects in release-artifacts under builds/.
```

- **Bucket** is a select of the buckets the person can see, with the project of each in secondary text. It has no choice for a project or for several buckets. The help under it says "One key reaches one bucket. A second bucket gets a second key."
- **Prefix** is a field in `code`, empty by default, of at most 1,024 characters. It ends with `/`, so `team-a/` does not also reach `team-abc/`. A prefix without it reads "A prefix ends with /." beside the field, and the interface adds nothing by itself. With a prefix the summary gains one sentence: "A tool has to list with this prefix, or a longer one." **0.26.** It stands only where "List objects" is ticked. A key that cannot list has nothing to list with.
- **What it can do** is four checkboxes for the scopes `object:list`, `object:read`, `object:write` and `object:delete`, and at least one is ticked. Listing is apart from reading here, which it is not in a person's key. Under them, in `caption`: "Copying also needs "Read objects" for the source. A presigned URL for a download also needs "Share links, Create" in the role of ci-release."
- **A key never does more than its account.** Making it needs each scope from the person, and from the account in that project. Afterwards every request counts what the account may do at that moment. **0.23.** A scope the account lacks in that project is refused in the field `scopes`, and the server's sentence stands under "What it can do". **Provisional:** the server says for a bucket which of the four the account has (question 52 p). An operation the account lacks is then disabled with the reason: "ci-release cannot delete objects in release-artifacts."
- **It cannot list buckets.** The reveal sheet and the key's page say so under the endpoint: "This key cannot list buckets. Give the tool the bucket's name, release-artifacts."
- The key's page shows the bucket, the prefix and the operations, read only, in the form of rule 5 of section 15.33.

**Before a key expires**

The owner decided two notices, 14 days and 3 days before a key expires, in the app and in the audit log. Nothing is sent by email. **0.23.** A notice is for everyone with `service_account:manage`, also for a person who is weaker than the account and cannot rotate its key: they can tell someone in time.

| What | For whom | Where | Design |
| --- | --- | --- | --- |
| The flag | Everyone who reads the keys | Every list of keys, and the cell "Keys" in the list of accounts | The status "Expiring" (`caution`, `warning`) for a working key in its last 14 days. In its last 3 days "Expires" gives the date and the time too: "in 2 d · 30 Dec 2026, 14:02 UTC" |
| The notice | Everyone with `service_account:manage` | "Keys that expire soon", above the list of Service accounts | One row for each key: its name, its kind and its account, when it expires, and the one action "Rotate". Keys in their last 3 days stand first |
| The count | The same people | The sidebar item "Service accounts" | The number of notices the person has not seen, after the label, as Moderation carries its open cases ([section 11.7](#117-status-badge-and-tag)) |
| The event | Everyone with `audit:read` | Activity | [Section 15.16](#1516-activity) |

- **0.23. The rows** are `listKeyNotices`, one for each key, newest first: `kind`, `key`, `service_account`, `expires_at`, `noticed_at` and `seen`. The section shows the rows with `seen` false. The days left come from `expires_at`. **0.24.** The answer also carries `unseen`, the number of notices the caller has not marked as seen, on all pages together.
- **"Mark as seen"** is the one action of the heading. It sends `seeKeyNotices` with `through`, the `noticed_at` of the newest row shown, as the exact string the server gave. It takes the rows shown and the count away, for this person alone. The flags stay for everyone. A key that was seen at 14 days comes back at 3.
- A notice goes away when its key is rotated, revoked or expired, and while its account is disabled. A key that was made for less than 14 days has no notice at 14, and one made for less than 3 has none.
- "Rotate" in a row opens the dialog below. For a person who is weaker than the account it is refused there, in the server's sentence.
- With no notice the section is absent. It is never an empty heading.
- **0.24. The count** in the sidebar is `unseen` of `listKeyNotices`. It is the same on every page of the list, so the sidebar reads it from one request. Version 0.23 counted the unseen rows of the first page and added a plus sign where the list had more pages. The plus sign is gone. With `unseen` at 0 the item carries no number. After "Mark as seen" the list is read again and the number comes from the answer.

**Rotate, revoke, disable, delete**

- **Rotate** gives a new secret and a new expiry, for both kinds of key. An S3 access key gets a new access key ID too, and the sheet shows both. Its dialog is the one that exists, with "Key expires" above "Keep the old key working". "Key expires" follows the rules above and starts at "90 days". "Keep the old key working" offers "Not at all", "1 hour", "1 day" and "7 days", and for a key of a service account it starts at "1 day", the default of `grace_period_seconds`. The sentence under it gives the time: "The old key stops working on 29 Dec 2026, 18:40 UTC." The old secret never works past the expiry the key had. Where that is sooner, the sentence names it. **0.25.** The sentence names the URLs too, because a rotation ends them with the old secret: "The old key stops working on 29 Dec 2026, 18:40 UTC, and so does every URL that was signed with it." With "Not at all" it reads "The old key stops working at once, and so does every URL that was signed with it."
- **0.24. A key has at most two secrets.** ADR 0010 after the security review: "a new rotation ends the previous old secret at once, even if its seven days have just begun." So where the key's `previous_secret_expires_at` is set, the dialog carries a `caution` callout above its buttons: "A secret from the last rotation still works, until 29 Dec 2026, 18:40 UTC. Rotating now ends it at once, with every URL that was signed with it." **0.25.** The words about the URLs are new. The person can wait for that time or go on. Where the field is null the callout is absent. A notice names its key and not this time, so "Rotate" from a notice reads the key first, where the person may read keys. **Provisional:** the notice carries the time too (question 52 n). Until then a person who may not read keys gets the dialog without the callout.
- Rotating is for a person with `service_account:manage` who holds the key's scopes, because they see the new secret. `403` `scopes_exceed_your_own` says so. This is the difference from a person's API key, which its creator alone rotates, and from a person's S3 access key, which is not rotated at all.
- While an old secret still works, the key's row says so under its name, in `caption`: "The old secret works until 29 Dec 2026, 18:40 UTC." **0.24.** The key carries that time as `previous_secret_expires_at`, which is null when no old secret works. For an S3 access key it is the time of the previous access key ID with its secret. **0.26.** The row shows the sentence while the field is set and the key works. **0.27.** A key works unless it reads "Stopped", "Revoked" or "Expired". A key that was not used for 90 days reads "Unused" ([section 15.13](#1513-api-credentials)), and it works. A rotation changes the secret and the day the key expires. It changes neither when the key was made nor when it was last used, so such a key still reads "Unused" while its old secret works. It shows the sentence like every key that works: in its row, in the result of the rotation, and in the callout of the dialog when it is rotated again. Version 0.26 named "Active" and "Expiring" as the statuses of a key that works and left out "Unused", so the build said nothing for such a key ([visual review 2, Delta 1](reviews/fable-roles-visual-review-2.md), N54). A key that reads "Stopped", "Revoked" or "Expired" shows none, whatever the field holds: nothing of that key works, its old secret included. On the page Upload tools a key whose bucket was deleted reads "No bucket" and shows none either: its row offers only Revoke ([section 15.27](#1527-upload-tools)). Version 0.24 showed the sentence whenever the field was set, and so a stopped key said that its old secret works (visual review 2, N45). The result of the dialog takes its time from the key in the answer of the rotation and works out nothing itself. Version 0.23 had the sentence in the result alone. A person's keys carry the field too ([section 15.13](#1513-api-credentials)).
- **Revoke** ends a key and its old secret at once. For an S3 access key that covers requests and presigned URLs, also with the pair from before a rotation. **0.24.** For an API key it covers the signed URLs the key made, as the next point says. The confirmation names the key and when it was last used, and says "The key and its old secret stop working at once, and so does every URL that was signed with them. This cannot be undone." It is for a person with `service_account:manage` or `api_key:revoke`. It takes away and shows no secret. Version 0.23 had the sentence without the URLs.
- **0.24. A signed URL ends with the key that made it.** ADR 0010 decides this after the security review, for a key of a person too. A URL that a key made never ends later than the key: where a tool asks for more, `expires_at` of the answer is the end of the key. At each use the server looks the key up. The URL answers `403` `signature_revoked` when the key was revoked or has ended, when its account is disabled or deleted, and when the account may no longer do in that bucket what the URL does. A URL that was made with an old secret works as long as that secret does. **0.25.** So a rotation ends URLs too. The URL names its key in the parameter `signer`, which is the start of the token and no secret, and the signature covers it. A rotation gives the token a new start, and the URLs with the old start stop when the old secret does: at once where the rotation keeps nothing, at the time the person chose where it keeps the secret for a while, and at once where a second rotation ends that secret early. A URL that stopped because its account was disabled, or because a right was taken away, works again when that is undone and the URL has not expired. Presigned S3 URLs behave in the same way. A URL made in the web app, with a session, names no key and works until it expires, so "Create signed URL" is unchanged. The interface says this in five dialogs: rotate and revoke, above, and disable, enable and delete, below. Version 0.24 left out rotate. A visitor of such a URL reads "This link no longer works" ([section 15.22](#1522-closed-links)).
- **Ten keys of each kind.** An account has at most 10 working API keys and 10 working S3 access keys. Rule 6 of section 15.33 has the refusal, and its words here are "ci-release has 10 working API keys, the most Parcel allows. Revoke one first."
- **Disable** stops every key of the account at once and keeps them. It can be taken back.

```text
Disable "ci-release"?

Its 2 keys stop working at once:
ci-main      used 4 min ago
ci-upload    used 1 h ago

Nothing is deleted, and share links it made stay open. URLs that were signed with its keys
stop with them. Enabling it makes these keys and those URLs work again, except what was
revoked or has expired by then. Enabling needs everything ci-release can do.

                                                   Cancel   [ Disable service account ]
```

- Disabling needs `service_account:manage` and nothing more, however strong the account is, because it only takes away. Enabling needs everything the account can do, and the last sentence of the dialog says so to a person who may not be able to take it back.
- The confirming button is `danger-solid`: it stops whatever runs on these keys now. Nothing is typed.
- **0.24.** The sentence about signed URLs is new, and "these keys and those URLs" with it. A share link is a thing of its own and stays open. A URL that a key signed is that key at work, and stops with it.
- **While it is disabled** the title block and the list carry the status badge "Disabled". A neutral callout stands under the title block: "Disabled since 28 Dec 2026. None of its keys works, and no key can be made or rotated.", with "Enable" as its action. A key that would work reads "Stopped" (neutral, `minus-circle`). A revoked or expired key keeps its word. "Create key" and "Rotate" are disabled with the reason "ci-release is disabled." "Revoke" stays, so that a key can be kept from coming back. A page that was open while someone else disabled the account gets `409` `service_account_disabled`, and reads the account again.
- **Enable** asks too, because a key that leaked works again with the others:

```text
Enable "ci-release"?

These keys work again at once, including any that leaked.
ci-main      Expires 7 Feb 2027
ci-upload    Expires 3 Jan 2027

Revoke a key first if it should stay stopped. 1 key that was revoked stays revoked.
URLs that were signed with these keys work again too, until they expire.

                                                    Cancel   [ Enable service account ]
```

- Its button is the primary button. With no key that would work, the list is replaced by "No key of ci-release works, so enabling it changes nothing until a key is made." A refusal, `403` `role_exceeds_your_own`, stands above the buttons with "Nothing was changed." **0.24.** The last line of the dialog is new: a URL that a leaked key signed comes back with the key. **0.26.** The list gives the day each key expires, as a date. Version 0.24 had "expires in 41 d", and the first build read "Expires Just now" for every key, because the part that draws a relative time counts backwards alone (visual review 2, N40). A date cannot go wrong in that way. The first line is the build's, and it says the reason for the dialog at once.
- **Delete** revokes every key with one confirmation, and so it is typed, as [section 11.4](#114-dialog-and-sheet) asks for every credential at once: `Delete service account "ci-release"?`, "Its 2 keys stop working at once and cannot be brought back, and URLs that were signed with them stop for good. Share links it made stay and have no owner then. Its events stay in the audit log.", and the name to type. Under it, for an account that is not disabled: "To stop it and keep it, disable it." **0.24.** The part about signed URLs is new.

**Access and Activity**

- **Access.** The account's organization role with "Change role", and its project access as a table: project, role and date, with "Give access", "Change role" and "Remove access" as on a team's page ([section 15.34](#1534-teams-and-project-access)). It needs `service_account:manage`. A person who has `member:read` alone reads the role in the title block and no tab "Access".
- Above the table of Access, always: "A key never has more than this, and each key is cut down to its own scopes."
- **Activity.** The events of the audit log whose actor is this account, and the events about it, as the dated list of [section 15.16](#1516-activity). It needs `audit:read` and is absent without it.

**Elsewhere**

- **API credentials** ([section 15.13](#1513-api-credentials)). **0.23.** Its two lists hold the keys of people alone. A key of a service account is on the page of its account and nowhere else, and one line above the table of API credentials says so, with a link.
- **Activity.** A service account is one more shape among the actors: its square `cpu` tile and its name. What a key of it did names the account as the actor, with the key's name in the details.
- **Removing a member** ends every key they made, and the dialog offers the way out before it happens ([section 15.34](#1534-teams-and-project-access)).

| State | Design |
| --- | --- |
| Loading | The table skeleton, or the title block and its tabs. The notices load apart from the list and take no room until they are there |
| Empty, first use | A 56 px neutral tile with `cpu`. "No service accounts yet". "A service account holds keys for automation, so they keep working when people leave." Primary "Create service account" |
| Empty, an account without keys | In the Keys tab: "This account has no key and can do nothing yet." and "Create key" |
| Empty, every key expired or was revoked | The rows stay, each with its status. Above them, a `caution` callout: "No key of ci-release works. Whatever used it has stopped." |
| Empty, no results | "No service accounts match." and "Clear filter". With the checkbox on: "No key expires within 14 days." |
| Error | Section 13. A tab that fails shows its own error. Notices that fail show one line above the list, "The keys that expire soon could not be read.", with "Try again", and the list works |
| Permission denied | Rule 3 of section 15.33. With `member:read` alone: the list, and a page with its title block and no tab. With `api_key:read`: the Keys tab, read only. Without `service_account:manage`: no notices and no count |
| Nobody gets more than they have | Rule 4 of section 15.33. Changing an account, enabling it or making its key needs everything the account can do in each of its projects |
| Disabled | The badge, the callout with "Enable", "Stopped" in the rows, and "Create key" and "Rotate" disabled with the reason |
| A key in its last 14 days, and in its last 3 | "Before a key expires", above |
| An expiry beyond the longest life | The choice is not offered. Where the limit got shorter while the page was open: the server's sentence under the field, and the choices read again |
| S3 endpoint off | The kind "S3 access key" is disabled with the reason of section 15.28. The S3 access keys an account has keep their rows. A create that is sent all the same answers `409` `s3_endpoint_disabled` |
| Limit reached | Rule 6 of section 15.33, for 100 accounts and for 10 keys of a kind |
| Name taken | Beside the field |
| The key was made and its secret is lost | **0.23.** Creating and rotating take an `Idempotency-Key`. A repeat answers `409` `idempotency_secret_not_replayable`, as in section 15.13: "This API key was created. Its token cannot be shown again.", with "Find and revoke the key". An S3 access key follows [section 15.28](#1528-s3-access) |
| A key was revoked while its "Rotate" was open | `409` `api_key_revoked` or `s3_key_revoked`: the server's sentence above the buttons, and the list read again |
| The account was deleted meanwhile | "This service account no longer exists." in place of the page, with a link to Service accounts |
| A personal organization | Rule 11 of section 15.33 |
| Offline | Rule 9 of section 15.33 |

### 15.36 Usage and quotas

**Question:** How much room do we have left, who decides how much we get, and what stops when it runs out? **Template:** Overview in the organization scope, and a List in the instance scope. **Routes:** `/:org/-/usage` and `/admin/organizations`, with additions to `/admin/people`, `/admin/authentication`, the organization chooser and the project overview. Phase 2.

**0.28.** This section was written again for GitHub issue #26, organization quotas. **0.29.** It follows ADR 0011, "Organization quotas", and the contract, both at commit `29f325c` of the branch `feat/org-quotas`, which is not merged. The paths, fields, permissions, codes, states, events and names of settings here are the contract's. A security review of that branch is running, and it may change a detail. The owner's decisions of 28 December 2026 are in the table below, and the ADR follows them.

**0.30.** After [visual review 1](reviews/fable-quotas-visual-review-1.md) of the pages as built at `53a0d6c`, and after security review 1 of the backend, `docs/design/reviews/opus-quotas-review-1.md` at `a98dae5` of the same branch, whose verdict is NO-GO. The lead decided four things on that review, and the backend is building them. They are in the second table below. One of them reached the contract while this version was written: the limit of organizations, at `2d59186`. The commit before it, `07068ab`, is the fix of the review's must-fix finding, which changes how long an upload holds its room and adds no page. The other three decisions were not in the contract: the branch had work that was not committed. So every path, field, permission, code and event that 0.30 adds for them is **Provisional**.

**0.31.** After the contract round for those decisions, at `faa580a` of the same branch, which is not merged. A second security review is running, and it may change a detail. The contract has the three decisions that 0.30 marked Provisional, so this version takes its names for "Running uploads", for `409` `quota_changed` inside an organization and for `project_count`. It also briefs what the round brought and no page had: deleted objects that still count (`deleting_bytes`), an upload that the server ends because too little arrives, a replacement that needs room for the whole new object, and an organization that cannot be deleted yet. The branch was written again after 0.30, so the commit that 0.30 cited as `ba20ba9` is `2d59186` now, and this page cites that one. [Visual review 2](reviews/fable-quotas-visual-review-2.md) approved the pages as built at `25e5d08`, which is before this round.

**0.32.** After the backend round for security review 2, at `e182f30` of the same branch, which is not merged. That review is `docs/design/reviews/opus-quotas-review-2.md` on the branch, and a re-check of it is running, which may change a detail. [Visual review 3](reviews/fable-quotas-visual-review-3.md) and its Delta 1 approved the pages as built at `181e259` of the branch `feat/quotas-web`, which is before this round. The round brings one thing to a page: a reader of "Running uploads" with a custom role may get no sender, and a key without its prefix and its owner. The rest is text. The room of a deleted object that someone still downloads is back within an hour and not within minutes. An upload that lost its room ends with `408` `upload_timeout`. A multipart upload takes one part below 5 MiB and no second one. This version also takes what visual review 3 decided.

A sentence marked **Provisional** names something the contract does not have, with its part of question 53 or 54 ([section 16.4](#164-questions-for-the-feasibility-review)). **0.31.** One is left, part (b) of question 53, and question 54 is answered. Where one says "until then", that is what a page does on the contract as it is. Version 0.8 sketched these pages. Nothing here is a new element: the bar, the figures, the callouts, the fields of the bucket's form and the tables are the ones that exist.

**What the owner decided**

| # | Decision | In this section |
| --- | --- | --- |
| 1 | One person can create 5 organizations, unless the instance sets another number. An administrator of the instance can set a number for one person | "How many organizations a person can create" |
| 2 | Owners can set lower quotas for their organization, its projects and its buckets, never above what the administrator allows | "Changing a quota inside the organization" |
| 3 | Storage and the number of objects are two quotas, each on its own, at every place | Everywhere |
| 4 | A personal organization gets quotas of its own, apart from those of an organization | "Instance, Organizations" |
| 5 | Registration cannot be open until organizations get a finite storage quota and a finite object quota | "Open registration" |
| 6 | Notices at marks that can be set: 75%, 90% and 100% unless changed | "The states of a quota" and "Notices near a quota" |
| 7 | Usage and quotas are on the dashboard. Every change of a quota is in Activity. At a quota, uploads are refused, and downloads and deleting go on. Lowering a quota deletes nothing. There is no email | "On the project overview", and throughout |

**0.30. What the lead decided after security review 1**

| Finding | Decision | In this section |
| --- | --- | --- |
| S1 | A person's limit counts the organizations they created that still exist, whoever owns them now. Handing an organization over gives no place back | "How many organizations a person can create" |
| S5 | The usage of an organization lists the projects that the reader can reach. Its total stays that of the whole organization | "Organization, Usage and quotas" |
| S2 | The people who set quotas, and an administrator of the instance, see the uploads that are running and can end them | "Running uploads" |
| The values a person saw | A change of a quota inside the organization names them, and the server answers `409` `quota_changed` where one is another value by now | "Changing a quota inside the organization" |

**Two kinds of quota, four places**

| Kind | What counts against it | How it is written |
| --- | --- | --- |
| Storage quota | Stored bytes plus the bytes that uploads hold. **0.31.** And the bytes of deleted and replaced objects that are still on the disk | A size in binary units: "500 GiB" |
| Object quota | Stored objects plus the objects that uploads hold | A whole number with separators: "2,000,000" |

| Place | Who sets it | What it holds | In the contract |
| --- | --- | --- | --- |
| What the operator allows an organization | An administrator of the instance, for one organization. For all others, the server's configuration | Every bucket of the organization together | `instance_quota_bytes` and `instance_quota_objects` in the usage of the organization. Set with `PUT /admin/organizations/{organization_id}/quota` |
| The organization's own quota | Members with `quota:manage` | The same | `quota_bytes` and `quota_objects` in the usage of the organization. Set with `PATCH /orgs/{org}/quota` |
| A project's quota | Members with `quota:manage` | Every bucket of the project together | `quota_bytes` and `quota_objects` of the project. Set with `PATCH /orgs/{org}/projects/{project}/quota` |
| A bucket's quota | Members with `quota:manage` | One bucket | `quota_bytes` and `quota_objects` of the bucket. The storage quota is built with `bucket:update`, which is no longer enough |

- **The words.** A quota is always named with its kind and its owner: "the storage quota of acme", "the object quota of release-artifacts". The first place is never "the quota of acme": it is "what the operator of storage.acme.dev allows acme". The word "limit" is kept for the number of organizations a person can create. The server's records say "files", and the interface says "objects", as everywhere.
- **An upload has to fit in every quota above it,** of both kinds: its bucket's, its project's, the organization's own, and what the operator allows. A quota that is not set always fits.
- **The two kinds do not depend on each other.** An organization can be out of objects with room in bytes, and the other way round. Each kind has its own figure, bar, state, notice and refusal. An object of no bytes takes one from the object quota.
- **Never above the operator.** ADR 0011: "Nobody inside an organization can set more than the instance allows." Inside the organization nothing else is refused: a bucket's quota may be above its project's, and a project's above the organization's own. The lower one counts.
- **Quotas do not add up.** The quotas of the buckets of a project may add up to more than the project's, and those of the projects to more than the organization's. ADR 0011: "A limit is no promise of room."
- **What uploads hold.** Every upload holds its room from its start: the parts of an unfinished multipart upload, the announced size of an upload or a copy that is under way, and one object for each of them. This section says that a place "stores" what is finished and "uses" both. The figure for the held bytes reads "Held by uploads". The contract has the two as `reserved_bytes` and `reserved_objects`. **0.31.** An upload that replaces an object holds no object, and it holds room for its whole size ("When an upload is refused", below).
- **0.31. Deleted objects count until they are gone.** A deleted or replaced object stays on the disk for some minutes, and its bytes count toward every storage quota above it until it is gone. The contract has them as `deleting_bytes`, for the organization, a project and a bucket: "Files that were deleted or replaced and are still on the disk, usually for about five minutes, for up to an hour while someone downloads them, or until the operator has reviewed them. Counts toward the quota." ADR 0011: "So deleting files makes room after five to six minutes, not at once. Someone at their limit who deletes a file and uploads another one directly gets the same refusal again." And: "The place in the quota of files is free at once." No answer of the server says when the room is back. So the pages say "about five minutes", and none counts down. **0.32.** The contract has a second time since `e182f30`: "The bytes of a deleted or replaced file count until it is gone from the disk: five to six minutes, or up to an hour while someone downloads it." Version 0.31 quoted the description of `deleting_bytes` as it was, without the hour. The pages name both times now, and still none counts down.
- **0.31. So "uses" has three parts for storage:** what a place stores, what its uploads hold and what is deleted and still on the disk, which are `used_bytes`, `reserved_bytes` and `deleting_bytes`. Every figure, bar and share of storage counts the three, as the server's state and its marks do. For objects it stays two parts, `object_count` and `reserved_objects`.
- **0.31. One sentence says it, the same everywhere:** **0.32.** "A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it." Version 0.31 had it without the hour. It stands where a person is told to delete in order to make room for storage: in the callout at a storage quota, in the callout of the owners' view and on a refused row of the dock. The result of a deletion at a storage quota says it of the objects that were deleted. Each is in its place below. It never stands for an object quota. **0.32.** The sentence is about deleted objects in general. No page says of one object that someone is downloading it: no answer of the server says so. Parcel delivers files to the public, so an object that is deleted while a stranger downloads it is an ordinary case, and a person who waits five minutes and is refused again has to find the hour on the page.
- **0.31. The number has no reason.** A file that moderation keeps after it was deleted counts until the operator decides. ADR 0011: "The members see only the sum, and it stays higher for longer than six minutes. That tells them that something is being reviewed, not what." So a page shows the number and never says why it stays. Nothing links from it, and no page of the organization names moderation there. **0.32.** A download that is still running keeps the number up as well, for up to an hour. The page cannot tell the two causes apart and does not try: it shows the number and no reason, as before.
- **0.32. A download of a deleted object ends within the hour.** ADR 0011: "A download that is still running keeps its deleted file, for an hour at most." And: "After 55 minutes the cleanup cuts the file to zero bytes and removes it. The room is free at once, and the downloads that are left break off, all within the hour." The same holds for the old bytes of an object that was replaced. No page of Parcel shows this. The download belongs to the browser or the tool, and it breaks off there. Whoever starts it again gets what is there then: the new object after a replacement, and after a deletion the state that a missing object has today. ADR 0011: "Someone who needs longer for a large file has to start again if it is deleted or replaced meanwhile." The dialogs that delete or replace an object get no new sentence. Whoever deletes an object means its downloads to end, and whoever replaces one means the next download to get the new one. With the S3 driver the hour is not Parcel's. ADR 0011: "What a download holds there is up to the storage."
- **What does not count:** an attached bucket, whose objects Parcel does not store ([section 15.29](#1529-attached-buckets)).
- A number of use is the server's. The pages add up no use.

**The quota that binds**

Of the quotas above an upload, the one with the least room stops it first. The pages name that one, so that nobody raises a quota that changes nothing. "Room" is a quota less what counts against it.

| Where | How it is shown |
| --- | --- |
| The organization | Its two quotas of a kind hold the same objects, so the lower one counts. The usage of the organization gives both, as `quota_*` and `instance_quota_*`, and the one that applies, as `limit_*`. The block "Quotas of acme" marks that one with the tag "In effect", and the figures and bars of the first line are against it |
| A project or a bucket with a quota of that kind | Its figure and its bar are against its own quota. Where a place above has less room than its own quota leaves, a line in `small` and `text-secondary` under the figure names it: "acme has less room: 84.3 GiB" |
| A project or a bucket without one | No bar and no line. Its room is that of the row above it |
| A dialog that changes a quota | Under each field, the most it takes and whose that is |
| A refusal | The place and the kind that the server names |

- **The line is worked out on the page,** from numbers that the server gave it: the quota that applies to the organization and what it uses, the quotas and the use of the project, and those of the bucket. It is a subtraction and a comparison, and no sum. The contract has no field for it.
- Where two places have the same room, the one nearer to the bucket is named, as ADR 0011 has it for a refusal.
- **0.29. Between the organization's two quotas a tie goes to the operator's.** Where `limit_*` has a value and equals `instance_quota_*`, the tag "In effect" stands on the operator's row, also when the organization set the same value. ADR 0011 names the operator at a tie, "because owners cannot raise it".
- The line is for a person who reads the usage of the organization. Nobody else is given a number of the organization, here or in a refusal.

**Who reads what**

| Person | Reads | Changes |
| --- | --- | --- |
| An administrator of the instance | Instance, Organizations: every organization with its name, its owners, how many projects it has, what it uses and what it is allowed, of both kinds, and its state. Never the name of a project, a bucket or an object, and never a quota that an organization set for itself. **0.30.** How many uploads of an organization are running and what they hold, with no name | What one organization is allowed. "Count again". How many organizations one person can create. **0.30.** Ending the running uploads of one organization |
| A member with `quota:manage` | Organization, Usage and quotas. **0.30.** The running uploads of the organization | The organization's own quotas, and the quotas of its projects and its buckets. **0.30.** Ending a running upload |
| Another member whose organization role has `bucket:read` | The same page. **0.30.** Its table lists the projects that they can reach | No quota |
| Every other member, a Project Member among them | The state of the organization and the highest mark it has reached, with no number of its use. The use and the quotas of a project and of a bucket that they can open | No quota |

- **`quota:manage` is a new permission.** Owner and Admin have it, and a custom role can be given it ([section 15.33](#1533-roles)). It belongs to the organization role: access to one project never carries it.
- **No key has it.** ADR 0011: "No key can have it, neither of a person nor of a service account." A quota is changed by a person who is signed in.
- **`bucket:update` is no longer enough for a bucket's quota.** ADR 0011: "a limit that everyone below it can remove is none". So a Developer reads the quotas of a bucket and cannot change them, and the control says who can. **0.29.** The same holds for a quota that is set when a bucket is created.
- **A Project Member has no page.** `GET /orgs/{org}/usage` answers them `403`. ADR 0011: "The sums would tell them about projects that do not exist for them." Rule 12 of [section 15.33](#1533-roles) holds. **0.30.** It does not hold as simply as version 0.28 said. A custom role can have `bucket:read` and not reach every project (S5 of the security review). The table then lists the projects that the reader can reach, and the first line stays the whole organization, as "Projects" below has it.
- **0.29. A project has its own answer.** `GET /orgs/{org}/projects/{project}/usage` gives the use and the quotas of one project to everyone who can open it. The contract: "It says nothing about the quotas of the organization, which can be lower."
- **The administrator reads numbers and no names.** ADR 0011 keeps what ADR 0004 says: an administrator has no access to what tenants store. The names of the owners come without their email addresses.

**Organization, Usage and quotas**

The page joins the sidebar of the organization scope after Security, with the icon `driver`, for a person whose organization role has `bucket:read`. It has none of the instance's markers ([section 4.7](#47-who-decides-what)). A personal organization has the same page.

```text
acme / Usage and quotas                                                            [ Change quotas ]

Storage  415.7 of 500 GiB  ▇▇▇▇▇▇▇▇▁▁  ⚠ 83% of quota     Objects  1,284,031 of 2,000,000  ▇▇▇▇▇▇▁▁▁▁  64%     Held by uploads  3.1 GiB
                                                                                                               Running uploads

Quotas of acme                                 Storage               Objects
Set by acme                                    None                  None
Allowed by the operator of storage.acme.dev    500 GiB  In effect    2,000,000  In effect
──────────────────────────────────────────────────────────────────────────────────────────────────
Projects                                                                                         3
Project                 Storage                                        Objects                 Held by uploads
▾ web-assets            291.7 of 300 GiB  ▇▇▇▇▇▇▇▇▇▇  ⚠ 97% of quota   1,102,400               2.9 GiB          ⋯
    release-artifacts   201.3 of 300 GiB  ▇▇▇▇▇▇▇▁▁▁                   640,112                                  ⋯
                        web-assets has less room: 8.3 GiB
    site                87.5 GiB                                       462,288 of 500,000  ▇▇▇▇▇▇▇▇▇▁           ⋯
    archive  Attached   1.2 TiB  Not counted                                                                    ⋯
▸ mobile-builds         119.9 of 250 GiB  ▇▇▇▇▇▁▁▁▁▁  47%              180,031                 0.2 GiB          ⋯
                        acme has less room: 84.3 GiB
▸ internal-packages     4.1 GiB                                        1,600                   0                ⋯
```

- **First line.** Inline figures and no cards, as on the project overview ([section 15.4](#154-project-overview)): the label in `caption`, the value in `title-2` with tabular figures. "Storage" and "Objects" each read what the organization has of that kind, then the quota that applies, which is `limit_bytes` or `limit_objects`, the bar and the share as a whole number. From a mark on, the share is the status: "83% of quota" (below). The bar is the bar of the bucket list: 4 px, with what uploads hold as a second, lighter segment and the two figures in its tooltip. The share counts both, as the bar does. "Held by uploads" is the third figure, because aborting unfinished uploads is the fastest way to get room back. **0.30.** The value is what the organization uses, stored and held together, so that the number, the bar and the share agree: 412.6 GiB stored and 3.1 GiB held read "415.7 of 500 GiB". **0.31.** What is deleted and still on the disk counts in the same value. For 410.2 GiB stored, 3.1 GiB held and 2.4 GiB deleted the figure reads "415.7 of 500 GiB". The lighter segment of the bar is everything that counts and is not stored, and the tooltip has the three figures: "410.2 GiB stored", "3.1 GiB held by uploads" and "2.4 GiB deleted, still counted". **0.32.** The tooltip of a bar opens under the bar, so that it never lies on the figure it explains (N56 of visual review 3). Where `deleting_bytes` is above zero, a line in `small` and `text-secondary` stands under the figure "Storage": "2.4 GiB of deleted objects still count." A figure has the line, on this page and on the project overview. A cell of a table has the tooltip alone. The share is rounded down, so "100%" never stands before a quota is reached. Under "Held by uploads" stands the link "Running uploads", for a person who can end them (below).
- **"Quotas of acme"** is a small table and no card: one row for each of the two places that hold the whole organization, one column for each kind. The tag "In effect" stands beside the value that applies. The cases are in the table below.
- **"Change quotas"** in the page header is a secondary button, for a person with `quota:manage`. It opens the organization's own quotas.
- **Projects.** A table from `GET /orgs/{org}/usage`, in the server's order, the largest first, read page by page as the list grows. A row has the project, what it stores, how many objects it has, and what its uploads hold. Where the project has a quota of a kind, the cell reads "288.8 of 300 GiB" with the bar and the share. The fields are those of `ProjectUse`. **0.30.** The rows are the projects that the reader can reach, by the rule of every list of projects (rule 12 of [section 15.33](#1533-roles)). For an owner and an admin that is every project. A custom role can have `bucket:read` in the organization and not reach every project. Its table is shorter, and its first line is still the whole organization, so the rows need not add up to the first line. The page says nothing about the difference: no count of the rest, and no line that something was left out. **0.31.** The number beside "Projects" is `project_count`. The contract: "Projects that the caller can read." It counts the same projects as the rows, for every reader, and it is never the number of rows that happen to be loaded. A name in this table breaks between words and never inside one.
- **A row opens to its buckets.** They are read from the project's list of buckets when the row opens. The contract: "The numbers of each bucket are in the list of buckets." Each bucket has the cell of the bucket list for each kind: its use against its own quota, with the bar. **0.30.** The control that opens a row is a chevron, `arrow-right4` closed and `arrow-down4` open, and never an arrow with a tail, which means "go there". A cell has one edge: in a numeric column, as in the bucket list, the status and the line about less room are right aligned with the number.
- **Row menu of a project:** "Change quotas", for a person with `quota:manage`. A person without it has no menu on the row.
- **Row menu of a bucket:** "Open bucket", "Unfinished uploads", which opens that list of the bucket ([section 15.5](#155-bucket-browser)), and "Change quotas" for a person with `quota:manage`.
- **An attached bucket** stands under its project with the tag "Attached" and its size, and "Not counted" in place of the bar.
- The contract warns that a project can be missing or appear twice when sizes change between two pages. The table keeps one row for a project, the newest it was sent.

The block "Quotas of acme":

| Case | "Set by acme" | "Allowed by the operator of storage.acme.dev" |
| --- | --- | --- |
| The operator allows 500 GiB, and acme has set nothing | "None" | "500 GiB" and "In effect" |
| acme has set 400 GiB | "400 GiB" and "In effect" | "500 GiB" |
| The operator has set nothing, and acme has set 400 GiB | "400 GiB" and "In effect" | "No limit" |
| Neither is set | "None" | "No limit". No tag, and the figure of the first line has no bar |
| The operator now allows 300 GiB, below the 400 GiB that acme set | "400 GiB" | "300 GiB" and "In effect". Under the block: "The operator allows less than acme set for itself, so 300 GiB counts. 400 GiB counts again when the operator allows that much." |
| The reader is an administrator of the instance | As above | The link "Open Instance, Organizations" after the label. It asks for a recent sign-in like every page of that scope |

- The fifth case is the ADR's. When the operator lowers what is allowed, nothing inside the organization is changed: "The higher one stays as it is, takes effect again when the operator raises theirs, and can be sent back unchanged." The same holds for a project and a bucket. **0.30.** Each keeps its bar against its own quota, as built, and the line about less room names the place that counts.
- The block does not say whether a value is the instance's default or was set for this organization. Nobody in the organization can act on the difference.
- The last case is for the person who runs Parcel for themselves, on one machine, and is owner and operator at once.
- The page has no "Request more" button and no price: Parcel has neither. Where only the operator can give more, the sentence that is built says so: "To ask about this, write to the operator of storage.acme.dev." It has no address (open decision 11). **0.30.** For a reader who is an administrator of the instance, the link "Open Instance, Organizations" stands in its place, in a dialog and in the callout alike. They are that operator.

**Changing a quota inside the organization**

One dialog with the two fields of the bucket's form, at three places.

| Opened from | Title | It sends |
| --- | --- | --- |
| "Change quotas" in the page header | `Change the quotas of "acme"` | `PATCH /orgs/{org}/quota` |
| The row menu of a project | `Change the quotas of "web-assets"` | `PATCH /orgs/{org}/projects/{project}/quota` |
| The row menu of a bucket on this page | **0.30.** `Change the quotas of "release-artifacts"`, with the two quota fields and nothing else of the bucket's form | The bucket's own request, with its quotas alone |
| The bucket's form in the project ([section 15.5](#155-bucket-browser)) | The bucket's form as built, with the second field | The bucket's own request, as before |

```text
Change the quotas of "acme"

acme uses 415.7 GiB and 1,284,031 objects.

Storage quota (optional)
[ 400          ] [ GiB ▾ ]
At most 500 GiB, which the operator of storage.acme.dev allows acme. Empty means that much.

Object quota (optional)
[              ]
At most 2,000,000, which the operator of storage.acme.dev allows acme. Empty means that many.

⚠ acme uses more than 400 GiB. New uploads are refused at once, until it uses less.
  Uploads that are running may finish. Nothing is deleted, and downloads, links
  and deleting go on.

                                                Cancel   [ Change quotas ]
```

- **The fields** are those of the bucket's form: "Storage quota (optional)", a number with its unit, and "Object quota (optional)", a whole number. An empty field means no quota of its own at that place. **0.30.** A value that is no number above zero is refused under its field: "Enter a size above 0." and "Enter a whole number above 0."
- **The line under a field** says the most it takes and whose that is. Where the operator has set nothing, it reads "The operator of storage.acme.dev has set no limit for acme. Empty means none." For a project and a bucket the line names what the operator allows too, because that is the one number nobody in the organization can pass.
- **The first sentence** is what the place uses now, of both kinds, read when the dialog opens.
- **A value above what the operator allows** is refused under its field, and the form is not sent: "At most 500 GiB. Only the operator of storage.acme.dev can allow acme more.", with the built sentence "To ask about this, write to the operator of storage.acme.dev." The field keeps what was typed. For a reader who is an administrator of the instance, the link "Open Instance, Organizations" stands in place of that sentence.
- **0.29. The server refuses the same** with `422` `quota_above_instance_limit`, at every place, and names the field in `errors`. Where the page did not catch it, because the operator lowered the value meanwhile, the page reads the usage again. **0.30.** It then shows its own refusal under that field, with the new number: "At most 450 GiB. Only the operator of storage.acme.dev can allow acme more." The server's sentence, "A quota cannot be larger than what the operator of this instance allows this organization.", stands only where the new number does not explain the refusal. The page never prints the detail of the field, which is a count of bytes.
- **A value from before, above what the operator allows now,** is no error while it is not changed. ADR 0011: "Only a new value has to be within the limit of the instance." Under the field: "Set when the operator allowed more. It can stay, and 300 GiB counts."
- **A value above a quota inside the organization,** such as a bucket's above its project's, is saved. One sentence above the buttons says what it means: "web-assets has a storage quota of 300 GiB, so this bucket can never hold more than that."
- **A value below what the place uses** is never refused. The `caution` callout of the mock says the effect first, and it names the place: "web-assets uses more than 250 GiB. New uploads to it are refused at once, until it uses less." The button keeps its label.
- **0.29. Only what changed is sent.** A `PATCH` names the quotas it changes, and `null` removes one. ADR 0011: "two people who change storage and files at the same time do not undo each other". The answer is the use of the place with its new quotas, and the page takes its numbers from it.
- **Changed in the meantime. 0.30.** Decided by the lead after security review 1. **0.31.** It is in the contract at `faa580a`: a change names the value that the person saw for each quota it changes, as the operator's change does, and the server answers `409` `quota_changed` where one of them is another value by now. Nothing is saved. The dialog stays open with a `caution` callout that names the quota and what it is now: "Not changed. The storage quota of acme was changed to 450 GiB while this dialog was open." For a quota that is gone: "Not changed. The storage quota of acme was removed while this dialog was open." Where both kinds changed, the callout has both sentences. The fields keep what was typed. The first sentence, the lines under the fields and the row behind the dialog take the new numbers, and the next press sends the change against them.
- A quota that the person did not change is not compared. So two people who change storage and objects at the same moment still do not undo each other, as the ADR asks.
- The callout is `caution` and not `danger`: nothing is lost, and the person decides again with the new number in front of them.
- **0.31. The contract's names.** Three requests take `expected_quota_bytes` with `quota_bytes` and `expected_quota_objects` with `quota_objects`: `PATCH /orgs/{org}/quota`, the project's, and the bucket's own request. The value is the quota that the dialog showed when it opened, and `null` where the place had none of that kind. The `409` holds the place as it is now: `current_usage` for the organization, `current_project` for a project and `current_bucket` for a bucket. The callout, the first sentence, the lines under the fields and the row take their numbers from it, and nothing is read again.
- **0.31.** The server's sentence is "This quota changed after you loaded it, so nothing was saved. Look at it again, then decide." The page writes its own, above, because it can name the quota and its new value.
- **0.31.** A request that names a quota without the value the person saw answers `422`. The page sends the two together always, so no person reads that. The bucket's form in the project names a quota only where the person changed it, so a save of the visibility alone compares nothing.
- **Without `quota:manage`.** The bucket's form is open to a person with `bucket:update`. Its two quota fields are then read only, and under them: "Owners and admins of acme change quotas." **0.30.** Read only means text and no field: the label in `caption` without "(optional)", then the value as the pages write it, "125 GiB" and "50,000", or "None". A field that takes no typing looks like one that does. The form still saves. The contract: "Without it, the values that the bucket already has are accepted." A `403` on a change keeps the dialog open with the `danger` callout of section 13, which names the permission. **0.29.** The form that creates a bucket shows the same sentence in place of its quota fields.
- The dialog has no field for a reason. The server stores none.
- **0.30. The button.** "Change quotas" is enabled when nothing was changed. It then closes the dialog and sends nothing, as the operator's dialog does. Offline it is disabled with the reason "Connection lost."

Every change of a quota is an event, with the values before and after. Its record reads, for each kind: "Storage quota 500 GiB to 400 GiB."

| Change | Event | Reads in Activity | By |
| --- | --- | --- | --- |
| What the operator allows one organization | `organization.quota_update` | "Quotas allowed for acme changed" | "Instance operator", as a decision of moderation is ([section 15.16](#1516-activity)). The instance's own log names the administrator. It has no page yet. **0.37.** It has one: [section 15.41](#1541-instance-audit-log) |
| The organization's own quotas | `organization.own_quota_update` | "Quotas of acme changed" | The member |
| A project's quotas | `project.quota_update` | "Quotas of web-assets changed" | The member |
| A bucket's quotas | `bucket.quota_update` | "Quotas of release-artifacts changed" | The member |
| What the instance allows by default | `instance.quota_update` | "Default quotas of storage.acme.dev changed", in the Activity of every organization that followed the default | "Parcel" |
| **0.31.** A running upload that a member ended | `upload.end`, one for each upload | "Ended upload" and the key of the object | The member |
| **0.31.** The running uploads that the operator ended | `organization.uploads_end`, one for all of them | "Ended 14 running uploads" | "Instance operator". The instance's own log names the administrator |

- **0.29.** The last row is one event for the instance, and the Activity of an organization shows it where the change reached that organization. Its record gives the values before and after, for organizations or for personal organizations. A change of the marks changes no quota and stays in the instance's log.
- A change to the value that is set already writes no event.
- **0.31.** The details of `upload.end` have what the event records: the bucket, the number of a part, what the upload held, what had arrived, when it started, who sent it and the key they used, in the rows "Key" and "Key prefix" of [section 15.16](#1516-activity). The contract: "No secret is ever in here." The details of `organization.uploads_end` have three numbers: how many uploads, and the bytes and the objects that they held. Where nothing was running, the operator's request writes no event.

**The states of a quota**

Each kind of quota is drawn by the highest mark that it has reached, and the server says which that is. The marks are the server's: `PARCEL_QUOTA_NOTICE_PERCENTAGES`, which is 75, 90 and 100 unless changed, and 100 is always one of them. Each answer about use gives the highest mark that is reached, as `bytes_notice_percent` and `objects_notice_percent`, and `null` where none is. The usage of the organization and the instance's list give the marks, as `notice_percents`. ADR 0011: "All of it is worked out when someone reads it, so it is never old." No page holds a mark.

| What the server says of a kind | The figure | Everywhere else |
| --- | --- | --- |
| No quota applies | "Storage 415.7 GiB", with no bar and no share | Nothing |
| No mark is reached | The bar in `accent-border`, and the share as a plain number: "64%" | Nothing |
| A mark that is not the last one before the quota: 75% unless changed | The share becomes the status "78% of quota" (`caution`, `warning`), and the bar is in `caution` | The event in Activity |
| The last mark before the quota: 90% unless changed | The same status and bar | The event, the row under "Needs attention" and the callout of the owners' view |
| 100 | The status "Quota reached" (`danger`) and the bar full, in `danger`. The figure stays true: "415.7 of 400 GiB", "103%" | The read-only state of [section 13](#13-states) for uploads to every bucket under that quota |

- **`quota_state` is one state for both kinds,** and the fuller one decides: `no_limit`, `ok`, `near_limit` from the first mark and `reached` from 100%. The filter of the instance's list uses it. **0.29.** A figure never takes its tone from it, because it does not say which kind it is about. The tone of a kind comes from that kind's mark. **0.32.** The contract now says what the state counts: "For bytes, it adds up `used_bytes`, `reserved_bytes` and `deleting_bytes`, so the state can stay `reached` for some minutes after files were deleted. For files, it adds up what is stored and reserved." That is what 0.31 drew, three parts for storage and two for objects, so no page changes. "Some minutes" is up to an hour for an object that someone downloads.
- **The status is the share.** It names no mark, so it stays true when an operator moves one. The tone and the icon come from the state, and the number from the two figures beside it.
- **"The last mark before the quota"** is the largest mark of `notice_percents` that is below 100. The page compares it with the highest mark that the server says is reached. With one mark below 100, the third and the fourth row of the table are one. With none, both are absent.
- **0.29.** A project and a bucket have the same three fields, about their own quotas alone. So the row that is built for a bucket from 90%, which the page works out, follows the bucket's fields.
- **Provisional:** the marks for a person who reads a project without the usage of the organization. `notice_percents` is in the usage of the organization and in the instance's list, and in no answer that a Project Member reads. Until then such a reader gets the row under "Needs attention" for a project or a bucket from its first mark, and the status as everyone does.
- **Only what needs more room stops.** Downloading, sharing, deleting and every setting keep working at a quota. An upload, a copy, a quick share, a new multipart upload and a new part are refused. **0.32.** The contract, in its words since `e182f30`: "While any quota is exceeded, for example because it was lowered, everything that needs room is refused. An upload that already holds its room can still be finished. Reading, downloading, sharing and deleting never depend on a quota." Version 0.31 quoted "A change that needs neither more bytes nor more files always works.", which the contract no longer has. **0.31.** A replacement needs more room, also with a smaller object. **0.32.** The contract says so itself now: "So replacing a file needs room for the whole new file, also if it is smaller than the old one. It needs no place in the quota of files." ADR 0011: "A replacement is not, also not with a smaller file, because both files are on the disk until the cleanup." So "Replace" is refused at a quota as an upload is.
- **One quota that is passed stops both kinds.** ADR 0011: "Everything else is refused as long as one quota is exceeded, whichever it is." An organization with more objects than its object quota takes no replacement either, although the number of objects would stay the same.
- **An upload can be refused before the quota is reached.** ADR 0011: "At 99% a large file may be refused while a small one still fits." So no page promises room, and "83% of quota" never reads as "uploads work".

**Notices near a quota**

A notice comes at each mark, for each kind and each place, in the app and in Activity.

| What | For whom | Where | Design |
| --- | --- | --- | --- |
| The status | Whoever reads the figure | The first line of Usage and quotas, a row of its table, a bucket's cell, and the instance's list | The share as a status, as above |
| The event | Everyone with `audit:read` | Activity | "acme passed 75% of its storage quota" and "acme reached its object quota", by "Parcel", drawn as every event of the system is. The events are `organization.quota_notice`, `project.quota_notice` and `bucket.quota_notice`, each with its place, its kind and its mark |
| The row | The people who can open Usage and quotas | "Needs attention" on the overview of every project of the organization ([section 15.4](#154-project-overview)) | From the last mark before the quota. The row that a bucket near its quota has: the status "92% of storage quota" (`caution`) or "Storage quota reached" (`danger`), "acme", the area "Organization" and the one action "Open", which opens Usage and quotas |
| The callout of the owners' view | The readers of Usage and quotas | Under the block "Quotas of acme" | From the last mark before the quota, below |
| The callout of a refusal | Every member | Under the page header of the bucket list, of a bucket and of Quick share | Only at a quota. The text is under "When an upload is refused" |
| For the operator | Administrators of the instance | Instance, Organizations | The state of the row, and the filter |

- An event is written once for each mark. **0.31.** It is written when an object is saved and what is stored reaches the mark. ADR 0011: "It starts over when that quota has another value, or when a saved file finds the use below the threshold again."
- **0.29.** An upload that passes several marks at once writes one event, for the highest. The organization's two quotas of a kind never write two: the lower one counts.
- **0.31. An event counts what is stored, and a status counts everything.** ADR 0011: "Room that uploads only reserve gives no notice, and neither do deleted files." And: "`quota_state` in the API has everything that counts, so it can be further than the last notice." So a figure can read "Quota reached" while Activity has no event for 100%, and the numbers in an event can be below those of the figure. The status follows the server's fields, as always. No page works out a status from an event.
- **Parcel sends no email.** ADR 0011: "Parcel sends no email, so there is none here." The notices in the app and in Activity are all there is for now. An organization that only its tools fill has nobody reading them, and its tools read the refusal.
- There is no count in the sidebar and no "Mark as seen". A quota is one fact about a place, and the row under "Needs attention" stays for as long as it is true.
- No toast announces a mark. A person who did nothing gets no message over their work.

**The owners' view**

From the last mark before the quota, a callout under the block says what can be done. **0.30.** It is short paragraphs and no list, as built. It names running uploads first, because ending one gives room back within a minute.

| Part | Text | When |
| --- | --- | --- |
| Title | "acme is at 92% of its storage quota" in `caution`, or "The storage quota of acme is reached" in `danger` | Always. It names its kind, and each kind has its own callout |
| How far over | "acme uses 15.7 GiB more than its storage quota of 400 GiB. New uploads are refused until that much is deleted or the quota is raised. Downloads, links and deleting still work." | Over the quota |
| What gives room | "End running uploads, abort unfinished uploads or delete objects to make room. A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it. Give a project or a bucket a quota of its own so it cannot fill acme." | Always. **0.31.** The second sentence stands in the callout of a storage quota. **0.32.** It has the hour now. The callout of an object quota does not have it: a deleted object frees its place at once. "running uploads" is the link to that page, for a person who can end them. For a reader without `quota:manage` the paragraph goes on: "An owner or an admin of acme can do this." |
| Who gives more | "Raise the quota of acme up to the 500 GiB that the operator allows." with the button "Change quotas" | The quota in effect is acme's own and below what the operator allows, and the reader has `quota:manage` |
| Who gives more | "To ask about this, write to the operator of storage.acme.dev." | What the operator allows is in effect. For a reader who is an administrator of the instance, the link "Open Instance, Organizations" stands in its place |

- The table of projects under the callout says where: the column "Held by uploads" shows which project holds room, the largest project stands first, and a bucket's row menu opens its unfinished uploads.
- Below that mark and without a quota in effect the page gives no advice.

**Running uploads**

**0.30.** Security review 1 found that an upload can hold its room for as long as a little data keeps arriving, and that "Owners cannot see or end such uploads." (S2). One visitor with one signed URL could hold the whole quota of an organization that way, and every other bucket answered `507`. The server gets limits of its own against that. The lead decided that people get a list and a control as well. **0.31.** Both are in the contract at `faa580a`, and this part has its names: `GET /orgs/{org}/running-uploads` and `POST /orgs/{org}/running-uploads/end`, and for an administrator of the instance the same two under `/admin/organizations/{organization_id}`.

- **What a running upload is.** A request that is arriving now and holds room: an upload, a copy, or one part of a multipart upload. It holds what it announced from its start, also while almost nothing arrives. An "unfinished upload" is something else: a multipart upload between two parts, which holds the parts it has and is aborted in its bucket ([section 15.5](#155-bucket-browser)). "Held by uploads" counts both. **0.31.** The contract: "Uploads that no quota applies to hold no room and are not listed, except parts." So the page lists what holds room, and it never says that nothing else is arriving.
- **0.31. What the server ends by itself.** While a quota applies, an upload has to go on. The contract: "it ends with `408` `upload_timeout` if less than 1 MiB arrives in 5 minutes and that is not the rest of it, if nothing arrives for a minute, after 24 hours, or if it lost its room before it was saved. It also ends when the key or session that sent it stops working." One signed URL takes 3 uploads at the same time, and more answer `429` `too_many_uploads`. So an upload that sends nothing leaves the list by itself after a minute. The list is for what those limits let through: many uploads at once, and an upload that is large and slow, which can hold its room for a day. **0.32.** The fourth cause in that sentence is new: "or if it lost its room before it was saved". ADR 0011: "An upload that held room is saved only if it still holds it. Otherwise it answers `408` `upload_timeout`, also if the file would still fit. Someone may have ended it, and the row that said so is gone." Nothing on this page changes. The sentence of the dock for this code is written again, under "An upload that ends after it started".
- **Who.** A member with `quota:manage`, for their organization: they are the people a full quota sends everyone to. And an administrator of the instance, for one organization and without the name of anything, below. Nobody else has the link. **0.31.** The permission is `quota:manage`, and both requests take a session and no key. The lead confirmed this reading of "owners and the admin".
- **The way in** is the link "Running uploads" under the figure "Held by uploads" on Usage and quotas, and the same words in the callout of the owners' view. The page is `/:org/-/usage/uploads`, a List in the organization scope, with the breadcrumb "acme / Usage and quotas / Running uploads". It has no row in the sidebar.
- Nothing here is a new element: the table, the selection with its bulk bar, the confirming dialog and the toast are the ones that exist.

```text
acme / Usage and quotas / Running uploads

14 uploads hold 3.1 GiB and 9 objects, as of 14:32.

☐  Upload                             Holds      Received   Started   Sent with
☐  builds/app-4.2.0.zip               1.0 GiB    24 MiB     13:02     Signed URL of the key "ci-deploy"    ⋯
   web-assets / release-artifacts
☐  video/intro.mp4  Part 7            64 MiB     12 MiB     14:30     The key "backup" of Jon Abel         ⋯
   web-assets / site
☐  Upload                             20 MiB     3 MiB      14:29     The key "sync" of Kai Brandt         ⋯
   Not shown
☐  avatars/7f3a.png                   100 KiB    100 KiB    14:31     Mira Okafor                          ⋯
   mobile-builds / avatars
```

- **The table** is the server's list, the upload that holds the most first, read page by page. A row has the key in mono, cut in the middle as every key is, with the project and the bucket under it in `caption`; what it holds; what has arrived; when it started; and what sent it. A part of a multipart upload carries the tag "Part 7". **0.31.** The fields are those of `RunningUpload`: `key`, `project`, `bucket`, `part_number`, `held_bytes`, `received_bytes`, `started_at`, `sent_by` and `used_key`. An upload is ended by its `id`, which no page shows. The contract warns that an upload "can be missing or appear twice if it grows between two pages". The table keeps one row for an upload, the newest it was sent. **0.32.** The name takes the room that is spare, and the three columns of figures are as wide as their content, so that a key is the last thing to be cut (N54 of visual review 3).
- **0.31. "Holds" and "Received".** `held_bytes` is "The announced size. Without one, a little more than what has arrived." So an upload that announced no size reads almost the same in both columns, and grows in both. `received_bytes` "Can be a few seconds old.", which the time in the line above the table covers.
- **0.31. There is no column "Last data".** Version 0.30 had it, to tell an upload that works from one that only holds room. The server now ends an upload that sends nothing for a minute, so the column would never read more than that, and `last_progress_at` is not shown. What tells the two apart is "Received" beside "Holds", with "Started": 24 MiB of 1.0 GiB since 13:02 is an upload that holds its room and barely moves. The page sets no mark of its own and calls no upload "stalled". The server has its own rule for ending one, and a slow line is no fault.
- **"Sent with"** names what Activity names for an upload ([section 15.16](#1516-activity)): a member, a key with its owner, or a signed URL with the key that made it. No secret and no address of a signed URL is shown. **0.31.** It is written from `sent_by` and `used_key`. Where `sent_by` is of the type `signed_url`, it reads "Signed URL", and `Signed URL of the key "ci-deploy"` where `used_key` names the key that made it. Otherwise, with a `used_key`, it reads `The key "backup" of Jon Abel`, from the name of the key and its `owner`, who is a person or a service account. Without one a session sent the upload, and it reads the name of `sent_by`. **0.32.** A reader with a custom role can get less than these fields. What the cell reads then is under "A sender or a key that the answer does not give", below.
- **The line above the table** gives how many uploads are running and what they hold together, with the time of the read. **0.31.** It is `total` of the answer, which "covers the whole organization on every page": `uploads`, `held_bytes` and `held_objects`. An upload holds one object, and a part or a replacement holds none, so the second number can be below the number of uploads.
- **The list is read when the page opens and with the refresh control,** and never on a timer. A table that moves by itself puts another row under the pointer.
- **Row menu:** "End upload" and "Open bucket". **Selection:** the bulk bar of [section 12](#12-tables-and-lists), with "End uploads", the count and what the selected uploads hold. It covers loaded, selected rows only. **0.31.** One request takes 1 to 200 `ids`. A larger selection is sent as several requests, one after another, and the result adds up their answers.
- **0.31. A row with a name that the answer does not give.** A person can have `quota:manage` and not reach every project. The contract: "`project`, `bucket` and `key` are null where the caller cannot read the project, read its buckets or list its files." A bucket is also `null` when it was deleted while the upload arrives. ADR 0011: "the upload is listed and can be ended: it uses the room of everyone." So the row is there. Decided by the lead: the page must not tell the two cases apart, because that would say whether something exists, and one neutral label stands for both. The label is "Not shown", in `text-secondary`. The first line is the key, and without one it reads "Upload". The second line is the project and the bucket, with "Not shown" in place of the one that the answer does not name: "web-assets / Not shown". Where it names neither, the line is "Not shown" once. Nothing else on the row, in its menu or in its dialog differs between a name that was deleted and one that the reader may not open. What the upload holds, what arrived, when it started and what sent it are on every row. A row without a bucket has "End upload" and no "Open bucket". Version 0.30 wrote "Bucket deleted" on such a row, and "Upload to release-artifacts" as the first line of a row without a key.
- **0.31. An organization that cannot be deleted yet.** ADR 0011: "An organization with a limit cannot be deleted while files are arriving, waiting for the cleanup or being reviewed." The server answers `409` `organization_not_empty` with "Parcel is still receiving or deleting files of this organization. Try again in a few minutes. If this stays, ask the operator of this instance." No page shows that answer now: the app has no dialog that deletes an organization, and issue #26 adds none. A tool reads the server's sentence. When the dialog of [section 15.14](#1514-organization-settings) is built, it stays open with a `danger` callout: "Not deleted." and the server's sentence, whole, with no reason of the page's own. The same code has another sentence where projects are left, "Delete the projects in this organization first.", and the dialog shows whichever the server sent.

**0.32. A sender or a key that the answer does not give**

A custom role can have `quota:manage` without `member:read` or `api_key:read`. Security review 2 found that such a reader saw people and keys (N6). The contract at `e182f30`: "`sent_by` is null without `member:read` in the organization, and `prefix` and `owner` of the key are null without `api_key:read`. Such an upload can still be ended." ADR 0011: "The built-in roles with `quota:manage` have both." So an Owner and an Admin read every row as 0.31 has it, and only a reader with a custom role reads less. The name and the ID of a key are in every answer that has the key.

The cell is written from what the answer gives, part by part:

| `sent_by` | `used_key` | "Sent with" |
| --- | --- | --- |
| `user` | `null` | "Mira Okafor" |
| `signed_url` | `null` | "Signed URL" |
| `signed_url` | A key | `Signed URL of the key "ci-deploy"` |
| `api_key`, `s3_key` or `service_account` | A key with its `owner` | `The key "backup" of Jon Abel` |
| `api_key`, `s3_key` or `service_account` | A key whose `owner` is `null` | `The key "backup"` |
| `null` | A key with its `owner` | `The key "backup" of Jon Abel` |
| `null` | A key whose `owner` is `null` | `The key "backup"` |
| `null` | `null` | "Not shown" |

- The first four rows are those of 0.31. The other four are new.
- **"Not shown" is the label that a project or a bucket has,** in `text-secondary`. Here it stands where the answer gives neither a sender nor a key. The page then cannot say whether a member sent the upload or a signed URL did, and it says neither.
- **A key without its owner is named alone.** Nothing stands in the owner's place, and "of Not shown" is no sentence. The page never takes the owner from another field. For a key of a service account, `sent_by` holds the name that `owner` hides, and the cell still reads `The key "backup"`.
- **Without `sent_by` the cell cannot read "Signed URL of the key".** It reads `The key "ci-deploy"` for an upload that the key sent and for one through a URL that the key signed. Both are true of the key, and revoking it stops both.
- **The sentence about the key in the dialog** names the key, and the prefix follows in `code-small` where the answer gives one. Where `prefix` is `null`, the name stands alone: `revoke the key "ci-deploy" first`. "Not shown" never stands inside a sentence. Among several keys, each has its prefix or none. Where `used_key` is `null` the sentence is absent as before, also where `sent_by` is `null` as well.
- **The opened row on a phone** has the same words after "Sent with ·".
- **Such a row is whole.** It has "End upload", it takes part in a selection, and its dialog and its toast are those of every row. No sentence says why a name is missing, and no icon marks the row. An owner who reads the same list has every name.
- **Activity does not change.** The contract has the details of `upload.end` as they were: "`sent_by` and `sent_with` name who sent the upload and the key they used." Their reader has `audit:read`.

Ending asks first:

```text
End the upload of "builds/app-4.2.0.zip"?

The upload stops within a minute, and the 1.0 GiB it holds are free then. Whoever
sent it gets an error and can send it again. Nothing that is stored is deleted.

To keep it from starting again, revoke the key "ci-deploy" first.

                                                   Cancel   [ End upload ]
```

- **0.32. The title has the whole key,** cut in the middle at 48 characters, as [section 7.3](#73-rules) cuts a long key. Version 0.31 had the last part of the key, `End the upload of "app-4.2.0.zip"?`. Two uploads of "index.html" differ by their folder alone, and the folder is what tells them apart (N55 of visual review 3).
- For several: `End 3 uploads?` and "The 3 uploads stop within a minute, and the 1.2 GiB they hold are free then.", with the same sentences after it. **0.32.** They take the plural as well, as the build has them: "Whoever sent them gets an error and can send them again.", "Multipart uploads keep the parts that are finished. Abort them under "Unfinished uploads"." and "To keep them from starting again, revoke the keys "ci-deploy", "backup" first." One key behind several uploads stays "the key".
- **0.31.** For a row without a key the title is `End the upload to "release-artifacts"?`, or `End this upload?` where the row names no bucket.
- **0.31. "Within a minute"** is the contract's: "Each request is stopped within seconds, or within a minute if its sender sends nothing, and its room is free then." Version 0.30 said "free again", as if at once. The upload leaves the list at once, and its room stays in "Held by uploads" until the request has stopped.
- For a part, one sentence more: "The multipart upload keeps the parts that are finished. Abort it under "Unfinished uploads" of site to free those too." **0.31.** Where the row names no bucket, the sentence ends after "Unfinished uploads".
- **The sentence about the key** stands where a key or a signed URL sent the upload. Ending is no way to block anybody: the same sender can start again at once, for as long as the key works. So the order is the key first and the upload after it. The dialog has no control over the key. It names it, and the key is revoked where keys are ([section 15.13](#1513-api-credentials)). **0.31.** The key is `used_key` of the row, named with its prefix in `code-small`, so that the person finds the right one. **0.32.** Where the answer has no prefix, the name stands alone (above). Where `used_key` is `null`, a session or a signed URL that a session made sent the upload, and the sentence is absent. A key that is revoked also ends the uploads it sent, some minutes later. The contract: "It also ends when the key or session that sent it stops working." Ending them here gets the room back sooner.
- The button is drawn as "Abort" is in the table of unfinished uploads. The dialog has no field to type in: nothing that is stored is lost.
- **Result.** The rows leave, and a toast says what comes back, from `total` of the answer: "Upload ended. Its 1.0 GiB is free within a minute." or "3 uploads ended. Their 1.2 GiB is free within a minute." **0.31.** The page then reads the list again, so the line above the table is the server's. Usage and quotas reads its numbers when it is opened next, and "Held by uploads" can count an ended upload for up to a minute more.
- **An upload that ended by itself meanwhile** is no error. **0.31.** The answer has it in `not_running`, apart from `ended`. Its row leaves, and the toast counts it: "That upload had ended already." or "2 uploads ended. 1 had ended already."
- **Whoever sent it** reads it where they are. In the app, the row in the transfers dock is "Failed" with the sentence of the table under "When an upload is refused", and "Retry" stays. **0.31.** A tool gets `403` `upload_ended` with the server's sentence, "Someone who manages the quotas of the organization ended this upload. Ask an owner before you send the file again.", and an S3 tool gets `403` `AccessDenied`. ADR 0011: "The status is `403`, because S3 clients send a file again by themselves after a `5xx` and some `4xx`, but not after this one."
- **Ending is an event** in the Activity of the organization, with the bucket, the key, what the upload held and who ended it. **0.31.** It is `upload.end`, in the table of events above. A refused upload writes none, because anyone with a key could fill the log. An ended upload is the act of one of a few people.

| State | Running uploads |
| --- | --- |
| Loading | Skeleton of the line above the table and of eight rows |
| Refreshing | Section 13: the content stays, with the 2 px bar under the page header |
| Empty | **0.31.** "No running upload holds room in acme." Version 0.30 had "No upload is running in acme.", which the page cannot know: an upload that no quota applies to is not listed. Where "Held by uploads" is above zero, a second sentence: "What uploads still hold belongs to unfinished multipart uploads, or to uploads that ended a moment ago. The column "Held by uploads" on Usage and quotas shows in which bucket." |
| Error | Section 13 |
| Partial | The loaded rows stand, and the status line says how many are loaded. A selection never reaches a row that is not loaded |
| Permission denied | A person who cannot end uploads has no link. The address shows the permission-denied state of section 13, which names `quota:manage` and the owners. **0.32.** As built, with the name of an owner: "Ask Mira Okafor for `quota:manage` access." |
| Pending | The row shows a spinner in place of its menu and takes no second press. On failure the row stays and says why |
| Failure | **0.32.** One request that fails says so once. For one row from its menu, the box runs under the whole row at the width of the table, as [section 12.2](#122-behaviour) has it for a row's reason. For a selection, the box stands once above the table, beside the count of the selection, and no row has one. The rows stay selected, so "End uploads" is the way to try again. A selection above 200 is several requests and still one box (N53 of visual review 3) |
| Ended already | The row leaves, and the toast says so, above |
| Not available | A server without the request has no link and no page |
| Suspended | The state of [section 15.21](#1521-moderation-states-in-the-workspace) fills the page |
| Offline | The rows stay, marked stale with their time. "End upload" and "End uploads" are disabled with the reason "Connection lost." **0.32.** In a dialog the reason is text beside the disabled button, because the callout of the page is behind the scrim there (N47 of visual review 2). That holds for every dialog of this section |
| Phone | A row keeps the key with its place, and what it holds. The other columns move into the row's details ([section 12.4](#124-small-screens)). The bulk bar stands at the bottom edge, and the dialog is a sheet from it. **0.32.** The key, the tag "Part 7", the place and the lines of the opened row start at one left edge, and the control that opens the row has a column of its own. The column "Holds" is as wide as its number. A key takes two lines at most. It breaks after a slash before it breaks inside a name, and beyond two lines it is cut in the middle, as every key is. A phone has no tooltip, so the opened row shows the whole key, wrapped (N52 of visual review 3). Its lines read "Received · 24 MiB", "Started · 13:02" and "Sent with · " with the words of the cell |

**For an administrator of the instance** the list stays out of reach, and one action is left. ADR 0004 holds: an administrator reads no name of a project, a bucket or an object, and a key is a name too.

- The row menu of Instance, Organizations gets a third action, "End running uploads".
- It opens a dialog with the scope line: `End the running uploads of "acme"?` **0.31.** The dialog reads `GET /admin/organizations/{organization_id}/running-uploads` when it opens, which gives `uploads`, `held_bytes` and `held_objects` and no name. Its text: "14 uploads hold 3.1 GiB and 9 objects of what acme is allowed. They stop within a minute, and that room is free then. Whoever sent them gets an error and can send again. Nothing that is stored is deleted, and unfinished multipart uploads keep their parts." The button is "End uploads", ink. It waits for the numbers, which load behind a skeleton of the first sentence. A read that fails shows the compact error of section 13 with "Try again", in the dialog.
- **It ends all of them.** An administrator has nothing to choose by. The other ways are harder: a restart of the server ends the uploads of everybody, and a suspension closes the organization.
- **0.31.** Where every number is 0, the dialog says "No running upload holds room in acme." and has "Close" alone.
- The answer is a toast and the row with its new numbers: "Ended 14 uploads of acme. Their 3.1 GiB is free within a minute." **0.31.** The numbers are those of the answer, which says what was ended. They can differ from the dialog's, because uploads start and finish in between. Where every number is 0, the toast reads "No upload of acme was running any more."
- The organization reads one event, by "Instance operator". The instance's own log names the administrator. **0.31.** It is `organization.uploads_end`. Where nothing was running, there is none.
- The states are those of the instance's list: the recent sign-in, which loses nothing; a failure, which stands in the dialog; and offline, where the action is disabled with the reason.
- **0.31.** The two requests are `countRunningUploads` and `endAllRunningUploads` of the contract: "Only numbers. Who uploads what is not shown to an administrator of the instance." Whoever sent an upload gets `403` `upload_ended_by_operator`, so the dock and a tool can say that it was the operator.

**When an upload is refused**

The rule of section 13 holds: a quota that blocks an action is explained beside the action before the person tries it. Every member reads three fields of the organization, also in `GET /me`: `quota_state`, `bytes_notice_percent` and `objects_notice_percent`. They hold no number of use. A project and a bucket give the same fields to everyone who can open them.

| Where | While a quota above the bucket is reached |
| --- | --- |
| The bucket list and a bucket | The `danger` callout under the page header, below |
| The upload controls and the drop target | Disabled, with the reason "The storage quota of acme is reached." The work area takes no drop. **0.31.** "Replace" in the menu of an object is one of them |
| Quick share | The callout it has for a bucket over its quota, with the same text. The button is disabled with the reason |
| Several quotas are reached | One callout, for the outermost of them. Raising a quota inside it would let nothing through |

The callout has three parts. The middle one is the same everywhere: "Uploads are refused. Downloads, links and deleting still work. Delete objects or abort unfinished uploads to make room." **0.31.** At a storage quota it goes on, **0.32.** with the hour: "A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it." At an object quota it does not, because a deleted object frees its place at once.

| The quota that is reached | First sentence | Last sentence |
| --- | --- | --- |
| A quota of the organization | "The storage quota of acme is reached." | For a person who can open it, the link "Usage and quotas", where the block says which of the two it is and who can raise it. For everyone else: "Ask an owner or an admin of acme." |
| A project's | "The storage quota of web-assets is reached." | The same |
| A bucket's | "The storage quota of release-artifacts is reached." | "Change quotas", for a person with `quota:manage`. For everyone else: "Ask an owner or an admin of acme." This text replaces the sentence that is built for a full bucket |

- For an object quota the first sentence reads "The object quota of acme is reached.", and the rest is the same.
- **The callout has no number,** because a member who was given one project reads it too.
- **It does not say whose quota of the organization it is,** the organization's own or the operator's. The three fields do not hold that, so the callout sends people to those who can read it. A refusal does say it, below.
- **0.29. The kind is the field that reads 100:** `bytes_notice_percent` for the storage quota, `objects_notice_percent` for the object quota. Where both do, the callout names storage, as a refusal does.
- **0.31. After a deletion at a storage quota** the callout and the disabled controls stay, because the room is not back yet. The page starts no countdown and no timer: the server gives no time. They go when the state is read again and is below the quota, with the refresh control or when the page opens next. The result of the deletion says what to expect, under "Deleted 2 objects" in the dialog of a bulk action and in the toast of one object: **0.32.** "Their room is free after about five minutes, or up to an hour if someone is downloading them." or "Its room is free after about five minutes, or up to an hour if someone is downloading it." Version 0.31 had both without the hour. That sentence stands only while a storage quota above the bucket is reached.

Below a quota an upload can still be too large for the room that is left. Nothing can say that in advance, so the refusal says it. The codes are the contract's.

| The server's answer, `507` | What it means | The row in the transfers dock |
| --- | --- | --- |
| `quota_exceeded`, built | Does not fit in the bucket's storage quota | "Failed", and **0.30.** "This upload does not fit in the storage quota of release-artifacts." |
| `project_quota_exceeded` | Does not fit in the project's storage quota | "Failed", and "This upload does not fit in the storage quota of web-assets." |
| `organization_quota_exceeded` | Does not fit in a storage quota of the organization | "Failed", and "This upload does not fit in the storage quota of acme." |
| `object_quota_exceeded` | The bucket's object quota is reached | "Failed", and "release-artifacts has reached its object quota." |
| `project_object_quota_exceeded` | The project's object quota is reached | "Failed", and "web-assets has reached its object quota." |
| `organization_object_quota_exceeded` | An object quota of the organization is reached | "Failed", and "acme has reached its object quota." |
| `storage_full`, built | The storage of the instance is full. No quota is involved | "Failed", and **0.30.** "The storage of this instance is full." |

- **"Retry" stays** on every one of these rows. The same file goes through after someone made room. The dock retries nothing on its own.
- **The dock names the place and the kind,** because the person in the app is a member and already reads those names on every page. It writes its sentence from the code, as it does for the refusals it knows. A code it does not know shows the server's sentence, as today. **0.30.** It writes the sentence for all seven. Version 0.29 left the first and the last row to the server and quoted a sentence that the server no longer has. The server's sentences say "files", give advice and name no bucket, and for a full instance they say "backend". So the rows read alike, and a fixture sends the server's real sentences. It adds no advice: the callout and the page Usage and quotas have it. **0.31.** One sentence is the exception, about deleted objects, below.
- **An S3 tool is sent `403` `QuotaExceeded` for all six,** with the server's sentence, whole. ADR 0011: "The message names what is full and has no numbers, because someone with an upload key, or only a signed URL, gets it too." An upload tool is sent the same sentence and shows it in its own way. `storage_full` is `507` `StorageFull`, built.
- **0.29. The server's sentence says who can give more.** For storage it reads "This upload does not fit in the storage quota of the organization. Delete files, or ask an owner of the organization for more.", and for objects it begins "The organization has as many files as its quota allows." It names the bucket, the project or the organization. It ends with "the operator of this instance" only where what the operator allows is the quota that is full. The code is the same in both cases.
- The server's sentence says "files". The dock says "objects", as the app does everywhere.
- **The status is `403` and not `5xx` on purpose.** ADR 0011: after a `5xx` S3 clients "would send a large file several times for nothing".
- **Which quota a refusal names.** ADR 0011: "If several limits are too small, the refusal names the one with the least room, and storage before files. If two have the same room, it names the one closest to the file."
- **The three ways in are refused alike:** the app, the API and S3 store through the same code. No control uploads where another is disabled for a quota.
- **A queue is not stopped.** A smaller file may still fit a storage quota, so each row is tried and each refusal stands on its own row.
- **A multipart upload** that is refused part way keeps the parts it has, and they keep holding room. Its row says so under the sentence: "The parts that were sent still count. Cancel the upload to free them." "Cancel" on the row aborts the upload, as it does today.
- A refused upload writes no event. ADR 0011: "Anyone with an upload key could fill the log." So Activity never lists refusals, and no text says that it does.

**0.31. Room that is not back yet**

- **A refusal after a deletion.** A deleted object counts for about five minutes more, so a person who deletes to make room and presses "Retry" at once is refused again. The three rows for a storage quota carry one more sentence, in `small` under the first, **0.32.** with the hour: "A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it." It is the one piece of advice in the dock, because "Retry" stands beside it. The three rows for an object quota do not have it.
- **A replacement.** ADR 0011: "Replacing a file needs room for the whole new file, because the old one stays on the disk until the cleanup." A person who replaces an object of 2 GiB with another of 2 GiB expects that it needs no room. So where the refused row replaces an object, through "Replace" in the menu of the object or "Replace" in the conflict dialog, the sentence under the first reads, **0.32.** with the hour: "A replacement needs room for the whole new object. The old one frees its room about five minutes after it is replaced, or up to an hour if someone is downloading it." The contract says the first of the two itself now: "So replacing a file needs room for the whole new file, also if it is smaller than the old one."
- A replacement takes no place in an object quota. It is still refused while any quota above the bucket is passed ("The states of a quota").

**0.31. An upload that ends after it started**

These answers are not `507`. The dock writes a sentence for each of them too.

| The server's answer | What it means | The row in the transfers dock |
| --- | --- | --- |
| `403` `upload_ended` | A member who sets the quotas of the organization ended it, on "Running uploads" | "Failed", and "An owner or an admin of acme ended this upload. Ask them before you send it again." |
| `403` `upload_ended_by_operator` | The operator ended the running uploads of the organization | "Failed", and "The operator of storage.acme.dev ended this upload. Ask them before you send it again." |
| `408` `upload_timeout` | The upload took too long while a quota applies: less than 1 MiB in 5 minutes, nothing for a minute, one request that ran for 24 hours, **0.32.** or an upload that lost its room before it was saved | "Failed", and **0.32.** "This upload took too long, so Parcel ended it. Check the connection and try again." Version 0.31 had "Too little data arrived, so Parcel ended this upload." |

- **"Retry" stays** on these rows as well. Ending blocks nobody, so the sentence asks the person to talk first. The dock still retries nothing on its own.
- **One sentence stands for the causes of `upload_timeout`,** because the code is one. **0.32.** There are four, and the server has a sentence for each. The newest is "This upload took too long and lost the room that it held. Send it again." The server finds that cause when it saves the upload, so every byte may have arrived by then, and "Too little data arrived" is not true of it. Visual review 3 saw that sentence beside "4 MiB of 4 MiB" on a row. "This upload took too long" is true of all four. The dock never prints the server's sentence for this code. One of the four is "This upload was too slow. At least 1048576 bytes have to arrive every 5 minutes.", which is a count of bytes. A tool reads the server's sentence, and an S3 tool gets `400` `RequestTimeout`.
- **A part that ended** leaves its multipart upload as it was. Its row has the line of a multipart upload that was refused part way: "The parts that were sent still count. Cancel the upload to free them."
- **`429` `too_many_uploads`** is for a signed URL. The contract: "one `PUT` URL can receive 3 uploads at the same time." The dock sends through the API with the person's session and not through a signed URL, so it has no row for this code. A tool reads the server's sentence, "This link is receiving 3 uploads already. Try again when one of them has ended.", and an S3 tool gets `503` `SlowDown`.
- **0.32. A second part below 5 MiB** is refused when it arrives. The contract: "Every part except the last must be at least 5 MiB, so an upload can have one smaller part. A second one answers `422` `validation_failed` when it is sent, before the upload is completed." The dock sends large files in parts and has no row for this answer either, because it never sends such a part: every part but the last has one size, which is at least 5 MiB, and the dock refuses a file whose parts would be smaller. Should the answer come all the same, the row shows what the server sent, as for every answer that has no row here. A tool reads the server's message for the field `part_number`, "must not be a second part below 5 MiB, because only the last part of an upload can be that small", and an S3 tool gets `400` `InvalidArgument`. ADR 0011 has the reason: "So with tiny parts, one upload could store 10,000 files for 7 days and count as one."

**Instance, Organizations** (`/admin/organizations`)

The five markers of [section 15.18](#1518-instance-administration) are present, the buttons are ink, and the sidebar row is "Organizations" with the icon `buildings`. It stands before People, as in the table of that section.

```text
▮ Instance administration · storage.acme.dev                                           Exit admin

Instance / Organizations

Organizations get            50 GiB and 1,000,000 objects
Personal organizations get   5 GiB and 50,000 objects
One person can create        5 organizations
Notices at                   75%, 90% and 100%
Set in the server's configuration. An organization follows these values unless it has its own below.
──────────────────────────────────────────────────────────────────────────────────────────────────
[ Find by name or slug…     ] [State ▾]
Organization              Owners        Projects  Storage                                       Objects
▣ acme                    Mira Okafor   3         415.7 of 500 GiB  ▇▇▇▇▇▇▇▇▁▁  ⚠ 83% of quota  1,284,031 of 2,000,000  ▇▇▇▇▇▇▁▁▁▁  64%   ⋯
▣ Nightfall Labs          Kai Brandt    1         12.0 of 50 GiB default  ▇▇▁▁▁▁▁▁▁▁  24%       12,480 of 1,000,000 default  ▁▁▁▁▁▁▁▁▁▁  1%  ⋯
▣ Mira Okafor  Personal   Mira Okafor   1         0.4 of 5 GiB default  ▁▁▁▁▁▁▁▁▁▁  8%          2,500 of 50,000 default  ▁▁▁▁▁▁▁▁▁▁  5%   ⋯
```

- **The table** is `GET /admin/organizations`, the newest first and read page by page: the tile and the name, with the tag "Personal" where `kind` is `personal`; the names of its owners, the one who joined first at the start; how many projects it has; and for each kind what it uses of what it is allowed, which is `limit_bytes` or `limit_objects`, as the bar with the share and the state. What uploads hold is in the tooltip of the bar. **0.31.** So is what is deleted and still counted, from `deleting_bytes` of the row, and the value counts it. Where `suspended` is true, the tag "Suspended" stands after the name and opens Moderation, Suspensions ([section 15.19](#1519-moderation)). **0.30.** A name breaks between words and never inside one, and the first column keeps the room for a name of 20 letters at every width that shows the table.
- **"default"** follows a value that is the instance's, in `text-secondary`: `quota_bytes` or `quota_objects` of the row is `null`. A value without the word was set for this organization. Where the instance has no default and the organization has no value, the cell reads "12.0 GiB" and "No limit".
- **The state is against what the operator allows,** and never against a quota the organization set for itself. The contract: "What an organization limits for itself is not shown, and `quota_state` does not depend on it." An organization at its own quota can help itself.
- **No name of a project, a bucket or an object is on this page,** in a row, a tooltip or a dialog.
- **The field is the server's search,** for a part of the name or of the slug. "State" filters by the server's state: "Near a quota", "Quota reached", "Below the marks" and "No limit". Both hold over every page of the list, because the server does them.
- **The lines above the table** are the instance's values, and they have no control. They are set in the server's configuration: `PARCEL_ORGANIZATION_QUOTA_BYTES`, `PARCEL_ORGANIZATION_QUOTA_OBJECTS`, `PARCEL_PERSONAL_QUOTA_BYTES`, `PARCEL_PERSONAL_QUOTA_OBJECTS`, `PARCEL_ORGANIZATIONS_PER_ACCOUNT` and `PARCEL_QUOTA_NOTICE_PERCENTAGES`. ADR 0011 keeps them beside the registration setting they belong to: "The page shows them." The list gives them as `defaults`, with one pair for organizations and one for personal organizations, `organizations_per_account` and `notice_percents`. A missing value reads "No limit".
- **An organization follows the default.** ADR 0011: "An organization without a limit of its own follows the default, also when it changes." So a default that is set later holds for the organizations that exist too. Nothing is deleted, and those above it cannot store more. The filter "Quota reached" finds them.
- **A row has three actions,** "Change quotas", "Count again" and, since 0.30, "End running uploads", which is under "Running uploads" above.
- **0.31. The details of a row.** A row opens to its details, as built and accepted in [visual review 2](reviews/fable-quotas-visual-review-2.md) (N51): the marker of the instance, the name with the slug in mono under it, "Owners" with their names, "5 projects", and the two figures with their bars. It is a dialog at desktop width and a sheet on a phone, where it holds the columns that the list does not keep ([section 12.4](#124-small-screens)). It has no name of a project, a bucket or an object. The slug is new in this version.

```text
▮ Instance administration · storage.acme.dev

Change what "acme" is allowed

Uses now        415.7 GiB: 412.6 GiB stored and 3.1 GiB held by uploads
                1,284,031 objects

Storage         ( ) The default of this instance, 50 GiB
                (•) [ 400       ] [ GiB ▾ ]
Objects         ( ) The default of this instance, 1,000,000
                (•) [ 2,000,000 ]

⚠ acme uses more than 400 GiB. New uploads are refused at once, until it uses less.
  Uploads that are running may finish. Nothing is deleted, and downloads, links
  and deleting go on.

                                                Cancel   [ Change quotas ]
```

- The scope line stands above the title, as in every dialog of the instance scope. The primary button is ink. The title differs from the one a member reads, so that a person who is both knows which place they change.
- **Two choices for each kind,** and never an empty field: the default of the instance, or a value for this organization. The default sends `null`. Where the instance has no default, the first choice reads "No limit, as long as this instance has no default".
- **There is no "No limit" for one organization while a default exists.** That is the ADR's: a number larger than the disk does the same and is visible as what it is. The dialog offers no such number.
- "Uses now" is read when the dialog opens. It is what the operator decides on, so it is not hidden behind a bar. **0.31.** Where the organization has deleted objects that still count, the line names the three parts: "415.7 GiB: 410.2 GiB stored, 3.1 GiB held by uploads and 2.4 GiB deleted, still counted".
- Where the new storage quota is above what the organization uses, one sentence above the buttons says what is left: "acme will have 184.3 GiB left." for 600 GiB.
- **The change names what the administrator saw,** as `expected_quota_bytes` and `expected_quota_objects`. Where one is another value by now, the server answers `409` `quota_changed` with the organization as it is, in `current_organization`. Nothing is saved, and the dialog stays open with a `caution` callout: "Not changed. The storage quota of acme was changed to 450 GiB while this dialog was open." "Uses now" and the row take the new numbers, and the fields keep what was typed.
- The event of a change is in the table of events above.

**Count again** is for one case. The contract: "For use after an accident, such as a change by hand in the database."

- It asks first, in a dialog with the scope line: `Count the use of "acme" again?` and "Parcel counts each bucket of acme again. Uploads to a bucket wait while it is counted. This is for numbers that are wrong after a change by hand in the database." The button is "Count again", ink.
- The request answers when the count is done, with `buckets_counted` and `buckets_corrected`. The dialog closes at once, and the row shows a spinner in its numbers while the request runs.
- The answer is a toast and the row with its new numbers: "Counted again. None of the 14 buckets of acme was wrong." or "Counted again. 2 of the 14 buckets of acme were wrong, and their numbers are right now."
- The organization reads one event for each bucket that was wrong, "Bucket counted again" (`bucket.recount`) by "Instance operator", with the numbers before and after. The instance's log has `organization.recount`.

**Open registration**

ADR 0011: `PARCEL_REGISTRATION=open` opens the registration only if organizations have a default for storage and one for objects. Personal organizations fall back to them, so two settings are enough. While one is missing, the server starts, everything else works, and registration behaves as by invitation.

```text
▮ Instance administration · storage.acme.dev                                           Exit admin

Instance / Authentication                                                         [ Add provider ]

Registration    ⚠ Closed until quotas are set
Set in the server's configuration, PARCEL_REGISTRATION.

⚠ Registration is set to open, and Parcel keeps it by invitation only.
  With open registration anyone can create an account. Every account gets a personal
  organization and can create 5 more. Until organizations get a storage quota and an
  object quota, strangers could fill the disk.
  Missing: PARCEL_ORGANIZATION_QUOTA_OBJECTS.
  Set it in the server's configuration and restart Parcel. It will hold for the
  organizations that exist too. How to limit storage

Sign-in methods
```

- **The line "Registration"** is the first of Instance, Authentication ([section 15.30](#1530-single-sign-on)), above "Sign-in methods". It reads "Open", "By invitation only" or "Closed until quotas are set" (`caution`, `warning`), with where it is set in `small` under it. It has no control. `GET /admin/authentication` gives it as `registration`, with `configured`, `effective` and `missing`. The third reading is for `configured` at `open` and `effective` at `invite_only`. **0.30.** As built, "Registration" is a heading of the weight of "Sign-in methods", and its reading stands beside it.
- **The callout** is `caution` and stands under the line, in the third state only. Its first sentence says what Parcel did, the next three say why, "Missing:" names every setting the server lists, and the end says where to set them and what that does to the organizations that exist. "How to limit storage" opens that part of the self-hosting guide.
- **The same callout** stands above the lines of Instance, Organizations, where a missing value reads "Not set" in `caution`.
- **The sign-in screen** is the one of an instance by invitation ([section 15.1](#151-authentication)): "New accounts need an invitation on this instance." It gives no reason, so a stranger learns nothing about the configuration. `GET /auth/config` says `invite_only` in this state.
- Invitations keep working, and no page of the instance scope is closed in this state. The first account of a new instance is not affected: it needs the setup token.
- After the settings are there and Parcel is restarted, the line reads "Open" and the callout is gone. Nothing has to be acknowledged.

**How many organizations a person can create**

ADR 0011 and the contract. The instance has one number for everyone, `PARCEL_ORGANIZATIONS_PER_ACCOUNT`, which is 5 unless changed. An administrator of the instance can set another one for one person.

- **What counts. 0.30.** The organizations that a person created and that still exist, whoever owns them now. Version 0.29 counted the ones the person still owned. Security review 1 showed that two accounts could then create organizations without end, by handing each new one to the other (S1), and the lead decided the change. It is in the contract at `2d59186`: "The organizations that the caller created and that still exist, whoever owns them now. The personal workspace does not count." The reason is the operator's: an organization takes room for as long as it exists, whoever owns it. The contract goes on as before: "Personal workspaces, and organizations that somebody else created, do not count." Joining by invitation never counts. **0.31.** ADR 0011 has the rule too, at `faa580a`.
- So deleting an organization gives a place back, and handing it to another owner does not. A person who gave an organization away keeps it in their count until its owners delete it, or until the operator raises that person's limit.
- The fields keep their names and have the new meaning: `organizations_created` of an account, and `created` in `organization_limit` of `GET /me`.
- **Nothing tells a person which organizations count.** `GET /me` gives two numbers. A person who created five organizations and handed three over reads "5" and finds two in the chooser. So every sentence below says "created" and "still exist", and none says "own". **0.31.** The backend's answer: a membership gets no mark that says who created the organization. So no dialog says that an organization still counts when a person leaves it or gives up the role Owner. The sentence under the disabled button says it for all of them, below.

On Instance, People ([section 15.38](#1538-people)) the result gets a fifth fact and a second action:

```text
Status                 ✓ Active
Two-step sign-in       ✓ On
Instance administrator No
Organizations created  3 of 5
Created                12 Nov 2026

[ Reset two-step sign-in ]   [ Change organization limit ]
```

- **The fact. 0.30.** Its label is "Organizations created" and its value "3 of 5", from `organizations_created` and `organization_limit` of the account. Version 0.29 had "Organizations" and "Created 3 of 5", which put "Created" on two lines for two things. Where `organization_limit_override` holds a number, "Set for this account" follows in `small`.
- **The action** is "Change organization limit", a secondary button beside the first one. It is there for the administrator's own account too: it ends no session. Offline it is disabled with the reason "Connection lost."

```text
▮ Instance administration · storage.acme.dev

Organization limit for jon@acme.dev

Jon Abel created 3 organizations that still exist.

Limit     (•) The default of this instance, 5
          ( ) [ 12     ] organizations

                                          Cancel   [ Change limit ]
```

- A dialog of `--pc-layout-dialog-md` with the scope line, and the ink button "Change limit". Two choices and no empty field: the default of the instance, which sends `null`, or a number from 0 to 10,000 for this account. 0 means that the person can create none.
- **The first sentence. 0.30.** "Jon Abel created 3 organizations that still exist.", for one "Jon Abel created 1 organization that still exists.", and for none "Jon Abel created no organization that still exists." It no longer says that the person owns them.
- **The first choice names its number,** from `organization_limit_default` of the account: "The default of this instance, 5".
- **A number below what the person has created** is not refused. One sentence above the buttons says the effect. **0.30.** "The 3 organizations stay, and Jon Abel can create no more." ADR 0011: "A lower limit takes nothing away."
- **Result.** The answer is the account. The dialog closes, and a `success` callout stands above the form. **0.30.** It reads "The organization limit of jon@acme.dev is now 12.", and for the first choice "jon@acme.dev follows the default of this instance again, which is 5." Version 0.29 had "can now create 12 organizations". That reads as what is left, and it is wrong for everyone who already created one. The fact is set from the answer. The account is not looked up again, as after a reset.
- The person is told nothing. They read the number only when they are refused. The instance's log has `account.organization_limit_update`.
- The states are those of the page: the recent sign-in of [section 15.23](#1523-sign-in-again-for-instance-administration), which keeps what was typed; `404`, where the account was deleted meanwhile; no response, with "Not changed. Try again." in the dialog; and offline, where the button is disabled with the reason.

A person at the limit:

| Where | Design |
| --- | --- |
| The button "Create organization" on the organization chooser ([section 15.3](#153-organization-chooser)) | Disabled where `created` has reached `limit`, in `organization_limit` of `GET /me`. Under it in `small`, **0.30.** "You created 5 organizations that still exist, and your limit is 5. To create another, delete one of them or ask the operator of storage.acme.dev." So the reason stands before the try, as section 13 asks. **0.32.** Where `created` is 1, the advice is in the singular: "You created 1 organization that still exists, and your limit is 1. To create another, delete it or ask the operator of storage.acme.dev." (N57 of visual review 3). **0.31.** One sentence follows it, here and in the next row: "An organization that you created counts for as long as it exists, also after you left it." It is why the number can be above what the chooser lists |
| The same button, where `created` is above `limit` | **0.30.** The operator lowered the limit, or set it to 0. **0.31.** The sentence says how many to delete, as the server's does: "You created 3 organizations that still exist, and your limit is 2. To create another, delete 2 of them or ask the operator of storage.acme.dev." The number is `created` less `limit`, plus 1. With a limit of 0 deleting never helps, and the sentence ends: "To create another, ask the operator of storage.acme.dev." Version 0.30 had that ending for every limit |
| The form, where the server still answers `409` `organization_limit_reached` | The limit was reached after the page was read. A `danger` callout in the panel: "Not created." and the server's sentence, whole. **0.30.** At `2d59186` it reads "You created 5 organizations that still exist, and your limit is 5. Delete one, or ask the operator of this instance for more." For one it says "1 organization that still exists", and with a limit of 0 it ends "Ask the operator of this instance for more." **0.31.** It now says how many to delete where the person is above a limit that is not 0: "Delete 2, or ask the operator of this instance for more." What was typed is kept |

- Both numbers in these sentences are the server's. **0.31.** The number of organizations to delete is worked out from them.
- **0.31. "Delete" in these sentences is plain text and no link.** Decided by the lead: the app has no dialog that deletes an organization, and issue #26 adds none. The sentence in the form is the server's, as it is.
- For one organization the page writes "1 organization that still exists".
- The chooser shows no count before the limit. A person who creates their second organization needs no number.

**On the project overview**

The dashboard of Parcel is the overview of a project ([section 15.4](#154-project-overview)). It gets the quotas in three places, and no new figure.

- **The two figures that are built** take their quotas. Where the project has a storage quota, "Storage" reads "288.8 of 300 GiB" with the bar and the share, as the sketch of section 15.4 has it, and "Objects" does the same with an object quota. The states are those above. **0.29.** The numbers are those of `GET /orgs/{org}/projects/{project}/usage`, for everyone who can open the project. The page no longer adds up its buckets.
- **One line under the figures,** in `small` and `text-secondary`, for a person who can open Usage and quotas: "acme uses 415.7 of 500 GiB and 1,284,031 of 2,000,000 objects." and the link "Usage and quotas". Without a quota in effect it reads "acme uses 415.7 GiB and 1,284,031 objects." The numbers are `total` of the usage of the organization, against `limit_bytes` and `limit_objects`. The line takes no tone: the row below carries a warning.
- **"Needs attention"** has the row of "Notices near a quota" for the organization, and the same row for the project and for a bucket, each with its own name and area.
- A Project Member reads the figures of their project and no line about the organization.

**A quota lowered below what is used**

Whoever sets a quota may want exactly that, so the change is never refused, at any of the four places. Both sides read the effect, before and after.

| Side | When | What is shown |
| --- | --- | --- |
| Whoever lowers it | Before the change | The `caution` callout of their dialog, which names the place. The button keeps its label and its colour: the sentence carries the weight |
| The operator | After | The row reads "415.7 of 400 GiB", the bar full in `danger`, and "Quota reached" |
| The organization | After | The state `reached`, for that place and kind. The figure reads "415.7 of 400 GiB" and "103%". The callout of the owners' view names how much has to go: "acme uses 15.7 GiB more than its storage quota of 400 GiB. New uploads are refused until that much is deleted or the quota is raised. Downloads, links and deleting still work." |
| The organization | In Activity | The event of the change, from 500 GiB to 400 GiB, by the member or by "Instance operator" |
| A member who is uploading | During | Nothing. ADR 0011: "Uploads that have their room may finish." A row that runs in the dock completes, and the next one is refused |

- Nothing is deleted, by the server or by a suggestion of the interface. No page offers "Delete the oldest objects".
- A bar never draws more than full. The number beside it says how far over.
- A project or a bucket that is over its own quota stops its own uploads only. The rest of the organization goes on.
- The owners get no message from the operator with the change. A reason field, as a suspension has, is not part of ADR 0011 and not part of this brief.

**States**

| State | Organization, Usage and quotas | Instance, Organizations |
| --- | --- | --- |
| Loading | Skeleton of the first line, of the block and of eight rows | Skeleton of the lines above the table and of eight rows |
| Refreshing | Section 13: the content stays, with the 2 px bar under the page header | The same |
| Empty | An organization without a project shows its figures and its block, and in place of the table: "acme has no projects yet." **0.30.** For a reader who does not reach every project the sentence is "No projects to show.", which is true whether acme has projects or not. A project without a bucket opens to "No buckets." | Never empty: the administrator's own organization is in it. A search or a filter without a result: "No organizations match these filters." and "Clear filters" |
| Error | Section 13. A figure that could not be read is an en dash with "Try again", never a zero and never a full bar | Section 13 |
| Partial | The first line and the projects stand when the buckets of one project cannot be read. That project opens to the compact error of section 13 with "Try again". The total is the server's and never the sum of what loaded | A row whose numbers the server could not give shows en dashes and keeps its actions |
| Permission denied | The item is absent from the sidebar. A link to the page shows the permission-denied state of section 13, which names `bucket:read` and the owners | The state the instance scope has for a person who is no administrator |
| Cannot change | A reader without `quota:manage` has no "Change quotas", in the page header or in a menu. The block still says who sets each quota | None |
| Not configured | A server without organization quotas has no "Usage and quotas" in the sidebar | No "Organizations" in the sidebar |
| No quota | The figures without bar and share, and the block with "None" and "No limit". No advice | "No limit" in the row, and no bar |
| Recent sign-in needed | None | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration). What was typed in "Change quotas" is kept |
| Pending | A quota that was just changed shows the new value with a spinner. On failure it goes back, and the row says why | The same |
| Changed in the meantime | **0.30.** `409` `quota_changed`, as the callout in the dialog, above | The same |
| Suspended | The state of [section 15.21](#1521-moderation-states-in-the-workspace) fills the page | The tag "Suspended". What it is allowed can still be changed |
| Offline | The figures and rows stay, marked stale with their time. Every "Change quotas" is disabled with the reason. Transfers pause on their own and are not refused | The rows stay, marked stale. "Change quotas" and "Count again" are disabled with the reason |

- A refusal in the transfers dock is no state of a page. It is in "When an upload is refused".
- **0.30.** The page "Running uploads" has its own table of states, in its part above.
- Instance, Authentication and Instance, People keep the states of their sections. What this section adds to them is under "Open registration" and "How many organizations a person can create".
- **Phone.** The first line stacks its figures, and the block keeps its two columns. The table of projects keeps the project and its storage, with the line about less room under it, and a project still opens to its buckets. The other columns move into the row's details ([section 12.4](#124-small-screens)). The instance's list keeps the organization and its storage with the state. A dialog is a sheet from the bottom edge. **0.30.** A row of the projects' table is the name, then the storage figure at full width under it, with the line about less room. Objects and "Held by uploads" open with the row, at the indent of the name. Version 0.29 said this, and the build put the two under the name and left storage a narrow column.

### 15.37 Sharing policy and settings

**Question:** Which rules does a new link of ours follow, where does each rule come from, and who may choose differently? **Template:** Form, with the rules as a table. **Routes:** `/:org/-/sharing` and `/:org/:project/sharing/settings`. Phase 2, briefed in version 0.9.

The organization has a sharing policy. A project has sharing settings under it. A person who creates a link, and a key that an upload tool uses, choose inside both. The server works out what applies and says where each value comes from. The interface shows that answer and works out nothing.

| Level | Decides | Where | Who |
| --- | --- | --- | --- |
| Parcel | The value of a rule that nobody has set | Built into the server | Nobody |
| Organization | A value for every rule, the longest lifetime, and whether projects and members may choose differently | Organization, Sharing | `shares.settings.manage` in the organization |
| Project | Its own values where the organization allows, and four rules it may always make stricter | Project, Sharing, Settings | `shares.settings.manage` on the project |
| Bucket | **0.13.** Whether the files of an attached bucket may be shared, and nothing else | The bucket's page, Connection ([section 15.29](#1529-attached-buckets)) | `shares.settings.manage` on the project |
| API key | The lifetime of the links the key creates | The key ([section 15.13](#1513-api-credentials)) | The key's creator, or `shares.settings.manage` |
| Link | Its expiry and password and, for an upload, its name and folder, inside the rules above | The create dialog, quick share, the set-up of an upload tool | `shares.create` |

`shares.settings.manage` belongs to a signed-in person. No API key can hold it, and the scope list of a key never offers it.

| Request | For |
| --- | --- |
| `getOrganizationShareSettings`, `updateOrganizationShareSettings` | The organization's page. Both need `shares.settings.manage` |
| `getProjectShareSettings` | The project's tab, and every dialog that creates a link. For `shares.create` or `shares.settings.manage` |
| `updateProjectShareSettings` | The project's tab. Needs `shares.settings.manage` |
| `getBucketShareSettings` | **0.13.** The form "Create signed URL", and the fact "Sharing" of an attached bucket. `effective` holds every rule that applies to the bucket. For `shares.create` or `shares.settings.manage` |
| `updateBucketShareSettings` | **0.13.** The bucket's own choice of "Attached storage". It takes that one field, and any other answers `422` `validation_failed`. Needs `shares.settings.manage` |
| `updateApiKey` | The link lifetime of a key |

Each answer has four parts: `settings`, what this level set, with `null` for "not set here"; `effective`, what applies; `sources`, the level that decided each value of `effective`; and `updated_at`. A change sends only the fields that differ, and `null` to go back to the level above.

**The rules.** One list, in this order, on both pages. The labels are fixed. The values are the server's.

| Rule | Field | Values | Until someone sets it |
| --- | --- | --- | --- |
| Links expire after | `default_expires_in_seconds` | 1 hour, 1 day, 7 days, 30 days, 90 days, 1 year, or "Never" (`0`) | 30 days |
| Longest lifetime | `max_expires_in_seconds` | The same periods, or "No limit" (`0`) | 30 days |
| New links open for | `visibility` | "Anyone with the link" (`public`), "Anyone with the link and the password" (`password`), "Members only" (`members`) | Anyone with the link |
| Password | `require_password` | "Optional", "Required" | Optional |
| File names | `naming` | "Random" (`random`), "Original name" (`original`) | Random |
| Folder | `folder` | A path such as `screenshots/desk`, or none | None |
| Folder by date | `date_pattern` | "None", `YYYY-MM`, `YYYY-MM-DD`, `YYYY/MM`, `YYYY/MM/DD` | None |
| Quick shares go to | `default_bucket_id` | One bucket of the project, or none. Project page only | None |
| Signed URLs | `require_revocable_links` | **0.13.** "Allowed" (`false`), "Not allowed" (`true`) | Allowed |
| Attached storage | `share_attached_files` | **0.13.** "Members only" (`false`), "May be shared" (`true`). Project page and the page of an attached bucket only | Members only |
| Projects may set their own values | `projects_may_override` | "Yes", "No". Organization page only | Yes |
| Members may choose | `members_may_override` | "Yes", "No" | Yes |

- **The last column is the server's.** It is printed here so that a reviewer knows what a new organization shows. The pages read it from the answer, where `sources` says `default`, and hold no value of their own.
- **A period that is not in the list** is shown in words, "45 days", and stays in the select as an option of its own. The server takes any period from one minute to ten years.
- **"Never" and "No limit" are labelled choices**, never an empty field. A link never expires only where "Longest lifetime" is "No limit" and somebody chooses "Never".
- **"Members only" makes no link.** An upload is stored, and members open it in Parcel. It is the value `private` had in version 0.8.
- **"Folder by date" is a folder inside "Folder"**, named for the day or the month of the upload in UTC. The select shows the five values as the server spells them, in `code`, and the line under it says "Dates are in UTC." No page works out today's folder.
- **Expiry closes a link and deletes nothing.** The object stays in its bucket. The server has no setting that deletes an object when its link expires, and the interface offers none ([open decision 23](#182-open-decisions)).
- **Public buckets and CDN zones are not share links.** No rule on these pages touches them, and one `caption` line under "Longest lifetime" on the organization's page says so.
- **0.13. "Signed URLs" at "Not allowed"** means that every link must be one that can be revoked alone. A share link can. A signed URL cannot, so none is created, for a download or for an upload, and the ones that exist stop at their next use. The same holds for the presigned URLs of the S3 endpoint ([section 15.28](#1528-s3-access)). Share links, previews and downloads in Parcel are not touched.
- **0.13. A signed URL lives no longer than a share link may.** The limit is the one a person has for a share link ("How long a person may choose", below), and a signed URL never lives longer than seven days. It holds for downloads and uploads, and for the presigned URLs of the S3 endpoint. The `caption` line under "Signed URLs" says so on both pages.
- **0.13. A signed URL never opens what a password protects.** Decided by the owner. A signed URL cannot ask for a password, so one for a download is refused in two cases: where nobody may create a share link without a password ("How open a link may be", below), and while the object has an active share link with a password. One that exists stops at its next use in the same two cases. Uploads are not touched. The same holds for the presigned URLs of the S3 endpoint.
- **0.13. "Attached storage"** says whether the files of attached buckets ([section 15.29](#1529-attached-buckets)) may leave the organization through a share link, a signed URL or a public bucket. It is "Members only" until a person with `shares.settings.manage` allows it, for a project or for one bucket. The bucket's choice wins over its project's, in both directions. The organization has no such rule, so nobody can allow it for every project at once, and the organization's page says where it is set. The operator must also trust the endpoint of the storage. The rule changes nothing for files that Parcel stores.

**Who may choose differently.** Two values of the organization, for the whole policy and not per rule.

| | Yes | No |
| --- | --- | --- |
| Projects may set their own values | A project may set "Links expire after", "New links open for", "File names", "Folder" and "Folder by date" | Those five are the organization's in every project. Values a project set before are kept and not used |
| Members may choose | A person or a key may choose an expiry up to the longest lifetime, create a link without a password where none is required, and choose names and folders for an upload | An expiry may be shorter than "Links expire after" and never longer. A link is never more open than "New links open for". Names and folders are fixed |

**A project can always be stricter, and never looser.** Whatever the organization allows, a project may set a shorter longest lifetime, require a password, and take the choice from its members. It always chooses its own bucket. It can never set a longer longest lifetime than the organization, drop a password the organization requires, or give members a choice the organization took away. The server refuses each of these, and the page offers none of them. **0.13.** "Signed URLs" is the fourth such rule: a project may set "Not allowed", whatever "Projects may set their own values" says, and never "Allowed" where the organization does not allow them.

**The organization's page**

```text
acme / Sharing                                                                          [ Save changes ]

Rule                                  Value
New links
Links expire after                    [ 30 days                                    ▾ ]
Longest lifetime                      [ 90 days                                    ▾ ]
                                      Nobody in acme can make a link that lives longer.
                                      Public buckets and CDN zones are not share links and do not expire.
New links open for                    [ Anyone with the link                       ▾ ]
Password                              [ Optional                                   ▾ ]
Uploads
File names                            [ Parcel's default: Random                   ▾ ]
Folder                                [ screenshots                                  ]
Folder by date                        [ YYYY-MM                                    ▾ ]
                                      Dates are in UTC.
Signed URLs and attached storage
Signed URLs                           [ Parcel's default: Allowed                  ▾ ]
                                      A signed URL cannot be revoked one by one. It lives as long as a share
                                      link may, and seven days at most.
Who may choose differently
Projects may set their own values     [ Yes                                        ▾ ]
Members may choose                    [ Yes                                        ▾ ]

A project can always be stricter: a shorter longest lifetime, a required password, no signed URLs, or no choice for members.
Where quick shares go is set in each project.
Whether files of attached storage may be shared is set in each project, or for one bucket.
```

- **Page.** "Sharing" in the organization's sidebar, after API credentials. One primary button, "Save changes", disabled until something differs. The page has none of the instance's markers ([section 4.7](#47-who-decides-what)).
- **A table of two columns.** The rule is the row header, in `small` at 600. The group lines ("New links", "Uploads", since 0.13 "Signed URLs and attached storage", and "Who may choose differently") are section rows in `caption`, `text-secondary`, on `bg-sunken`. No card and no box around a group.
- **Every rule is a select, and "Folder" is a field in `code`.** [Section 11.2](#112-fields) asks for radio buttons for up to five choices. This table is the exception: one column of equal controls that align, and the same control for a rule on both pages.
- **The first option of every select is "not set here".** On this page it reads "Parcel's default: 30 days". The value is in the label while the rule is not set here, because then it is the one the server reports. Once the organization has its own value the option reads "Parcel's default" alone (question 41). A rule the organization never set shows that option as chosen. An empty "Folder" is "not set here".
- **What cannot be saved is not offered.** A period longer than "Longest lifetime" is disabled in "Links expire after", with "Longer than the longest lifetime." "Never" is offered only with "No limit". With "Password" at "Required", "Anyone with the link" is disabled in "New links open for", with "A password is required." The server refuses the same and has the last word.
- **A personal organization** has the page without the group "Who may choose differently": there is nobody to allow.
- **Phone.** One column: the rule, then its control under it.

**The project's page** is the third tab of Sharing.

```text
acme / web-assets / Sharing                                                             [ Save changes ]
Links     Upload tools     Settings

Rule                  Applies here                           From               In this project
New links
Links expire after    7 days                                 This project       [ acme's value: 30 days           ▾ ]
                                                                                Shortened to this project's longest lifetime, 7 days.
Longest lifetime      7 days                                 This project       [ 7 days                          ▾ ]
                                                                                acme allows at most 90 days.
New links open for    Anyone with the link and the password  ▣ acme             [ acme's value: Anyone with the…  ▾ ]
                                                                                acme requires a password.
Password              Required                               ▣ acme             🔒 Required by acme.
Uploads
Quick shares go to    shares · Private                       This project       [ shares                          ▾ ]
File names            Random                                 Parcel's default   [ Parcel's default: Random        ▾ ]
Folder                screenshots                            ▣ acme             [ acme's value: screenshots       ▾ ]
Folder by date        YYYY-MM                                ▣ acme             [ acme's value: YYYY-MM           ▾ ]
Signed URLs and attached storage
Signed URLs           Not allowed                            ▣ acme             🔒 Not allowed by acme.
Attached storage      Members only                           Parcel's default   [ Parcel's default: Members only  ▾ ]
                                                                                Counts for attached buckets. A bucket can choose for itself.
Who may choose differently
Members may choose    No                                     This project       [ No                              ▾ ]
```

The same tab in an organization that lets no project set its own values:

```text
Links expire after    7 days                                 This project       🔒 acme decides this for every project.
                                                                                Shortened to this project's longest lifetime, 7 days.
Longest lifetime      7 days                                 This project       [ 7 days                          ▾ ]
New links open for    Anyone with the link                   ▣ acme             🔒 acme decides this for every project.
```

| Column | Content |
| --- | --- |
| Rule | The label from the table of rules. Row header |
| Applies here | The value the server applies in this project now: `effective`. Plain text in `small`. It is the saved state and does not follow an unsaved choice |
| From | Where that value comes from: `sources`. The organization's 20 px tile and its name for `organization`, "This project" for `project`, "Parcel's default" for `default`. Plain text, no tag |
| In this project | The project's own choice: a select, or a locked line |

- **The select.** Its first option is "not set here", named for the level the value then comes from: "acme's value: 30 days", or "Parcel's default: 30 days" when the organization has set none. The value is in the label while this project has none of its own, because then it is the one that applies. Once the project has its own value the option reads "acme's value" alone, until the server reports what the level above holds (question 41). **0.14.** The option names the level above and that level's own value, never the value that applies here. The two differ when a rule of this project changed the value (below), and "acme's value: 7 days" would then name a period acme never chose. The page reads the level's value from the organization's answer, `getOrganizationShareSettings`: its `effective` is what a project without settings of its own uses, and its `sources` says whether that is acme's value or Parcel's default. With that answer the option keeps its value once the project has one of its own. A person who may not read the organization's answer gets the value in the label only while this project's `sources` names the level above for the rule. Both sketches above show the rule since 0.14.
- **A locked line** stands where the project has no choice: the `lock` icon at 16 px in `text-secondary`, and one sentence in `small`. It is text, not a disabled control. A disabled select reads as broken, and not everyone can read it.

| Locked because | The line reads | Rows |
| --- | --- | --- |
| `projects_may_override` is false | "acme decides this for every project." | Links expire after, New links open for, File names, Folder, Folder by date |
| The organization requires a password | "Required by acme." | Password |
| The organization gives members no choice | "acme gives members no choice." | Members may choose |
| **0.13.** The organization allows no signed URLs | "Not allowed by acme." | Signed URLs |

- **A rule that can only get stricter** keeps its select. "Longest lifetime" lists every period, and those longer than the organization's are disabled, with the line under the select: "acme allows at most 90 days." "Password" offers "Required". "Members may choose" offers "No". Where the organization requires a password, "New links open for" has "Anyone with the link" disabled, with "acme requires a password." **0.13.** "Signed URLs" offers "Not allowed", and while it is "Allowed" the line under it reads as on the organization's page.
- **0.13. "Attached storage"** is always the project's to set. Its first option is "Parcel's default: Members only", because no organization holds a value for it. The line under it reads: "Counts for attached buckets. A bucket can choose for itself."
- **A value that is kept and not used.** When the project's own value differs from what applies (the organization took the choice away, or allows less), the row adds one `caption` line: "This project's own value, 1 year, is not used." The server keeps it, and it counts again when the organization allows it.
- **0.14. A value that a rule of this project changed.** The server never applies a default that breaks a limit. A project with a shorter "Longest lifetime" and no expiry of its own gets that lifetime for "Links expire after". A project that requires a password and has no value of its own for "New links open for" gets "Anyone with the link and the password" where the level above says "Anyone with the link". In both cases `sources` names the project. The row shows the server's answer, "7 days" and "This project", and one `caption` line under the select or under the locked line says why: "Shortened to this project's longest lifetime, 7 days." or "This project requires a password." The line shows when `sources` says `project` for the rule and the project has no value of its own for it. The organization's page has the same case, where a rule it has not set is changed by its own limit. The first option then reads "Parcel's default" alone, because the page holds no value of Parcel's, and the line reads "Shortened to the longest lifetime, 7 days." or "Anyone with the link and the password, because a password is required."
- **An unsaved choice.** The row's "From" reads "Not saved" in `text-tertiary` until the save is confirmed. "Applies here" keeps the server's last answer: what a changed rule does to the others is the server's to say.
- **Quick shares go to** lists the project's buckets with their visibility, and "None", with which a quick share asks each time. A default bucket that was deleted is "None" again.
- **Without `shares.settings.manage`**, a person with `shares.create` has the tab with its first three columns and no button: they create links under these rules and may read them. One line under the table names the permission and who can grant it. A person with neither has no Settings tab, because the server does not send them the settings.
- **Phone.** A rule is a block: its name, the value that applies with "From" after it in `caption`, then the control. Nothing scrolls sideways.

**An attached bucket's own choice. 0.13.** The fact "Sharing" in Connection, on the page of an attached bucket ([section 15.29](#1529-attached-buckets)), holds the rule "Attached storage" for that bucket alone. It reads `getBucketShareSettings` and changes `share_attached_files` with `updateBucketShareSettings`.

- **The control.** For a person with `shares.settings.manage`, a select of three: "The project's value: Members only" (not set here, `null`), "May be shared" and "Members only". The bucket's choice wins over the project's in both directions, so both values are offered whatever the project says. Everyone else reads the value as text.
- **Where the value comes from** stands after it in `caption`, from `sources`: "This bucket", the project's name, or "Parcel's default".
- **A change asks first**, in a dialog of `--pc-layout-dialog-sm`, because one way lets files leave the organization and the other stops links that exist. It is saved alone, with no review table.

| The value that will apply | Title | Body | Button |
| --- | --- | --- | --- |
| May be shared | `Share files of "archive"?` | "Share links and signed URLs can then open files of this bucket to people outside acme, and the bucket can be made public. The files stay in the storage they are in." While `trusted` is false, also: "Nothing opens until the operator of storage.acme.dev lists the endpoint of this storage." | "Allow sharing", primary |
| Members only | `Keep files of "archive" to members?` | "Share links and signed URLs to files of this bucket stop opening, and its public address is no longer served. The share links are kept, and they open again when sharing is allowed again." | "Keep to members", primary |

- A choice that does not change the value that applies, such as "Members only" on a bucket whose project says the same, is saved without the dialog.
- The result is a toast, "Sharing of archive saved", and the fact reads its value again.

**Saving** opens a review, on both pages, because a stricter rule can stop an upload tool that somebody else set up.

```text
Save the sharing policy of "acme"?

Rule                  Now          After
Longest lifetime      90 days      No limit        ⚠ Looser
Password              Optional     Required        ⚠ Stops links
Members may choose    Yes          No

Signed URLs for downloads that exist stop working at their next use, because a signed URL cannot ask for a password.
Counts for links created from now on, in every project of acme.
Links that exist stay as they are. A later expiry or a removed password on one of them must fit the new rules.
A key that asks for a longer lifetime gets the longest one instead.
An upload tool that asks for more than the new rules allow is refused and shows Parcel's message.

                                                              Cancel   [ Save policy ]
```

- A dialog of `--pc-layout-dialog-md`. The project's title reads `Save the sharing settings of "web-assets"?` and its button "Save settings". The second line then ends "in web-assets".
- **Only the rules that differ** are listed, with the value now and after, and only they are sent.
- **"Looser"** is a status label in the `caution` tone with `warning`, on a row that opens more than before. Nothing else is marked, except by "Stops links" below.

| Marked "Looser" |
| --- |
| A longer "Longest lifetime", or "No limit" |
| "Password" from "Required" to "Optional" |
| "New links open for" to a more open value: from "Members only" upward, or to "Anyone with the link" |
| "Projects may set their own values" or "Members may choose" from "No" to "Yes" |
| **0.13.** "Signed URLs" from "Not allowed" to "Allowed" |
| **0.13.** "Attached storage" from "Members only" to "May be shared" |

- **0.13. "Stops links"** is a second status label, in the `caution` tone with `warning`, on a row that ends something that exists. Every other rule counts for links created from now on. These three changes do not wait for a new link, so each adds its sentence above the four fixed ones, in `text-primary`.

| Marked "Stops links" | Its sentence |
| --- | --- |
| "Signed URLs" to "Not allowed" | "Signed URLs that exist stop working at their next use, for downloads and for uploads. Share links keep working." |
| A change after which nobody may create a link without a password: "How open a link may be", below, read before and after | "Signed URLs for downloads that exist stop working at their next use, because a signed URL cannot ask for a password." The mark stands on the row that was changed |
| "Attached storage" to "Members only" | "Share links and signed URLs to files of attached buckets stop opening, and a public attached bucket is no longer served. The share links are kept, and they open again when this is allowed again." |

- **The four sentences are fixed** and say what the server does as it is built: a rule is checked when a link is created, when its expiry is moved later and when its password is removed. Nothing is counted, because the server reports no number of links, keys or projects that a change touches.
- The button is the standard primary one. Nothing is deleted, and every rule can be set back.
- The result is a toast, "Sharing policy saved" or "Sharing settings saved", and the page reads its values again.

**Where the rules meet a person.** A value from the settings fills a control in. A rule that leaves no choice replaces the control with the locked line and names the level: "Set by acme." or "Set by web-assets." The name is a link to that page for a person who may open it.

| Place | Expiry | Password | Names and folders | Link or no link |
| --- | --- | --- | --- | --- |
| Create link ([section 15.25](#1525-sharing)) | Starts at "Links expire after". Nothing longer than the person may choose is offered, and the line under the field names the limit | "Required" removes "(optional)" and names the level | Not asked: the object exists | Refused while share links are off |
| Quick share ([section 15.26](#1526-quick-share)) | As above | As above | Start at the settings. Locked while members have no choice | "Create a share link" follows "New links open for" |
| Upload tools ([section 15.27](#1527-upload-tools)) | Kept with the key. "Follow the project" is the first choice | Never in the set-up file. The person adds it on the device | "Follow the project" is the first choice. Locked while members have no choice | "After upload" follows "New links open for" |
| API key ([section 15.13](#1513-api-credentials)) | "Links from this key expire after", for a key that carries `shares.create` | Not asked | Not asked | Not asked |

- **How long a person may choose.** With "Members may choose" at "Yes": up to "Longest lifetime". At "No": up to "Links expire after". The limit counts from the moment a link was created, also when it is edited later.
- **How open a link may be.** With "Members may choose" at "Yes": "Anyone with the link", or with the password where one is required. At "No": no more open than "New links open for".
- Both follow from five values of `effective`, and the interface applies these two sentences and nothing more. One value from the server for each would replace them (question 40).
- **Share links are off** where "New links open for" is "Members only" and members have no choice. [Section 15.25](#1525-sharing) has the state. The level it names is the one `sources` gives for `visibility`.

**Signed URLs. 0.13.** A signed URL is not a share link, because nobody can revoke one alone. The sharing settings limit it all the same. This is the form "Create signed URL": in the row menu of the bucket browser ([section 15.5](#155-bucket-browser)) and on the Signed tab of an object's URLs block ([section 15.6](#156-object-details)). It sends `presignObject`, and when it opens it reads `getBucketShareSettings`.

Who is offered what. A download needs `object:read` and `shares.create`. An upload needs `object:write` alone.

| The person has | Offered |
| --- | --- |
| `object:read` with `shares.create`, and `object:write` | The form with both methods |
| `object:read` with `shares.create`, without `object:write` | The form for a download. The method is a line of text, "Download", and not a control with one option |
| `object:write` without `shares.create` | The form for an upload, in the same way |
| Neither | No "Create signed URL" in the row menu and no Signed tab. A viewer is never shown the action |

- A method the role can never use is absent, never disabled.
- A person who may only upload cannot read the sharing settings. For them the form limits nothing in advance, and a refusal says what the settings hold.

What is known before anything is sent. Every row but the fourth is read from `effective`.

| Known in advance | The form |
| --- | --- |
| `require_revocable_links` is true | There is no form. In its place stands the locked line: "Signed URLs are not allowed in web-assets. A signed URL cannot be revoked one by one. Set by acme." A person with `shares.create` gets a default button under it, "Create link", which opens the create dialog of [section 15.25](#1525-sharing) for this object. In the row menu "Create signed URL" is disabled, with "Signed URLs are not allowed in web-assets." |
| What a person may choose is shorter than seven days ("How long a person may choose", above) | "Expires" offers nothing longer, for both methods. The line under it names the limit: "web-assets allows at most 1 day." |
| Nobody may create a link without a password ("How open a link may be", above) | "Download" is disabled and "Upload" is chosen. Under the method: "web-assets allows no link that opens a file without a password, and a signed URL cannot ask for one. Create a share link instead. Signed upload URLs still work." A person who may not upload has the locked line with this sentence in place of the form |
| The object has an active share link with a password: `listShares` with `bucket_id`, `key`, `status=active` and `password_protected=true` returns one | "Download" is disabled and "Upload" is chosen. Under the method: "This object has a share link with a password, and a signed URL would open the file without it. Use the share link." An empty answer proves nothing for a person without `shares.read.all`, whose list holds their own links only. For them nothing is disabled on a guess, and the refusal below still stands |
| `share_attached_files` is false, for an attached bucket | As [section 15.29](#1529-attached-buckets) says for `shareable` |

- The level named is the one `sources` gives for that field: the project, the organization, or neither when the value is Parcel's own. Its name is a link to the settings for a person who may open them.

Still refused, when the settings changed after the form opened. No URL is shown, the form keeps its values, and it reads the settings again, so the rows above apply from then on. **0.14.** The method is one of the values the form keeps, and a refusal never changes what the primary button does. After a refused download "Download" stays chosen and is disabled, no upload field appears, and the primary button is disabled until the person chooses "Upload" themselves. "Upload" is chosen for the person only where the download was closed when the form opened, as the rows above say, and so the next time it opens. A person who may not upload gets the locked line with the sentence in place of the form, and "Close".

| Answer | What shows |
| --- | --- |
| `403` `presigned_links_off` | A `caution` callout above the form: "Not created. Signed URLs are not allowed in web-assets now." The form gives way to the locked line of the first row above |
| `422` `share_policy_violation`, with `expires_in_seconds` in `errors` | Under "Expires": "Longer than web-assets allows now. The longest is 1 day." The period is read from the settings again, never from the refusal. This is the sentence of [section 15.25](#1525-sharing) |
| `403` `unprotected_links_off`, for a download | **0.14.** A `caution` callout under the method: "Not created. web-assets allows no link that opens a file without a password now, and a signed URL cannot ask for one." "Download" is disabled from then on and stays chosen |
| `403` `object_password_protected`, for a download | **0.14.** A `caution` callout under the method: "Not created. This object has a share link with a password, and a signed URL would open the file without it. Use the share link." "Download" is disabled from then on and stays chosen. A person without `shares.read.all` can meet this refusal first, because the link may be someone else's |
| `403` `permission_denied` | Names the missing permission and who can grant it |

- **0.14. Where the sentence about a download stands.** Directly under the method, in every row of both tables, and never at the foot of the form: it explains the disabled "Download". Known in advance, it is plain text in `small`, `text-secondary`. After a refusal it begins "Not created." and is a `caution` callout in the same place. The callout stands in place of the plain sentence, never beside it.
- **What ends later.** A signed URL that was created stops at its next use when "Signed URLs" becomes "Not allowed". One for a download also stops when the settings no longer allow a link without a password, and when the object gets a share link with a password. The result of the form says when the URL expires and adds one `caption` line: "It can stop earlier when the sharing settings change."
- **The instance's rule comes first.** While the operator allows no signed download links, the form reads as [section 15.21](#1521-moderation-states-in-the-workspace) says, and the sentences of this block stand under those.

**In Activity.** A change is one event, `share_settings.update`, with the organization or the project as its resource, or since 0.13 the bucket ([section 15.16](#1516-activity)).

| Resource | Plain words | Details |
| --- | --- | --- |
| Organization | "Changed sharing policy" | One row for each rule that differs between `before` and `after`: the rule's label, the value before, the value after. A rule that did not change is not listed |
| Project | "Changed sharing settings" | The same |
| Bucket | **0.13.** "Changed sharing of attached files" | The one rule, "Attached storage", before and after |

| State | Design |
| --- | --- |
| Loading | Skeleton of the table with its group lines and ten rows |
| Nothing set | Not an empty state: every row shows the value that applies, from "Parcel's default" or the organization, and every select is at "not set here" |
| Error | Section 13. A failed save keeps every choice |
| `422` `share_policy_violation` | The server's sentence beside each field it names, in the words of [section 15.25](#1525-sharing). The review closes and the choices stay |
| Permission denied, organization | "Sharing" is absent from the organization's sidebar without `shares.settings.manage`: the server sends the policy to nobody else. A direct address shows the state of section 13 and names the permission |
| Permission denied, project | The read-only tab described above, or no tab |
| The settings changed while the page was open | Before the review opens, the page reads the settings again. When `updated_at` differs, a `caution` callout stands above the table, "These settings changed while this page was open.", the table shows the current values, and the person's own choices stay in the selects |
| No bucket in the project | "Quick shares go to" reads "This project has no bucket." with "Create bucket" |
| Suspended, set-up needed | Section 13 |
| Offline | The selects are disabled with the reason, and the choices are kept. **0.14.** The selects and "Folder" take `bg-disabled` and `text-disabled`, so that none looks as if it worked. The reason is the shell's callout, "Connection lost…" (section 13), and the page adds no second callout. One line in `small`, `text-secondary`, above the table: "Your choices are kept. You can save them when Parcel is connected again." |

### 15.38 People

**0.19.** **Question:** Someone cannot get past their second step. Which account is theirs, and what does a reset do to it? **Template:** Form, in the instance scope. **Route:** `/admin/people`. Phase 2.

The contract holds one part of the page "People" of [section 15.18](#1518-instance-administration): finding one account by its whole email address, and resetting its two-step sign-in. There is no list of accounts, and the page does not look as if one were missing. All five markers of section 15.18 are present, the buttons are ink, and the sidebar row is "People" with the icon `people`.

```text
▮ Instance administration · storage.acme.dev                                           Exit admin

Instance / People

Find an account
Email address
[ jon@acme.dev                              ]   [ Find account ]
Enter the whole address. Each search is recorded.

Jon Abel
jon@acme.dev

Status                 ✓ Active
Two-step sign-in       ✓ On
Instance administrator No
Created                12 Nov 2026

[ Reset two-step sign-in ]
```

- **Find.** One field and the primary button "Find account". `Enter` sends it. The search is for the whole address and nothing else: no list, no suggestions, no search while typing. Every request is recorded, and a partial search would show which addresses have accounts.
- **One request for one press.** The address is never part of the route, and the page never looks an account up by itself: not when it loads, not on a reload, not when the window gets focus again and not after an error. A reload shows the empty form. The field asks the browser not to save or offer earlier entries, so that it builds no list of the people an administrator looked up. The result is dropped on leaving the page.
- **The result** is the name in `title-3` with the address under it, then four facts: "Status" ("Active", `success`, `tick-circle`, or "Disabled", neutral, `minus-circle`), "Two-step sign-in" ("On", `success`, `tick-circle`, or "Off", neutral, `minus-circle`), "Instance administrator" ("Yes" or "No") and "Created". It shows nothing else about the person's sign-in: not the methods, not the devices, not the number of recovery codes and not the last sign-in. A reset needs none of it.
- **The action** is "Reset two-step sign-in", a secondary button under the facts. It is the only action of the page. **0.28.** A fifth fact and a second action, for how many organizations the person can create, are briefed in [section 15.36](#1536-usage-and-quotas). **0.33.** A sixth fact and a third action, for a recovery link, are briefed in [section 15.39](#1539-recovery-link). **0.35.** A fourth action, "Sign out everywhere", is briefed in [section 15.40](#1540-ending-sessions). It stands first in the row and adds no fact.

```text
▮ Instance administration · storage.acme.dev

Reset two-step sign-in for jon@acme.dev?

This removes Jon Abel's authenticator app, every passkey and the recovery codes, and signs
them out everywhere. They then sign in with their password or provider alone.
Organizations that require two-step sign-in keep them out until they set it up again.

Make sure that Jon Abel asked for this. After the reset, anyone who has their
password, or their sign-in at a provider, gets into the account.

Jon Abel sees a notice about this reset when they next sign in.

                                          Cancel   [ Reset two-step sign-in ]
```

- **Confirmation.** A dialog of `--pc-layout-dialog-md` with the scope line. The title names the address, the first paragraph says what is removed, the second is in semibold, and the third says that the person is told. The confirming button is `danger-solid`. Nothing is typed: the administrator typed the address a moment ago. The dialog has no field for a reason, because the server stores none.
- **Result.** The dialog closes and a `success` callout stands above the form: "Reset two-step sign-in for jon@acme.dev. They are signed out everywhere and sign in with their password or provider alone." The interface does not look the account up again, which would be a second record. It sets the fact to "Off" itself, and the button takes the state of the first row below.

| Answer | Design |
| --- | --- |
| The account does not use two-step sign-in | The button is disabled, and beside it: "This account does not use two-step sign-in." Where the result was older than the truth, `409` `two_step_off` closes the dialog with the same sentence, and the fact reads "Off" |
| `409` `last_sign_in_method` | The dialog stays and shows a `danger` callout with the server's sentence: "A passkey is the only way to sign in to this account, so resetting it would lock the person out." Under it: "Nothing was changed." The confirming button is absent. The result does not say this in advance, because the account does not carry it. **0.33.** The dialog now offers the way that works: the secondary button "Create recovery link" beside "Cancel", which closes this dialog and opens the confirmation of [section 15.39](#1539-recovery-link) |
| The account is the administrator's own | The button is absent. In its place: "This is your account. Change your own two-step sign-in in Sign-in and security.", with the link. A reset would end the session that asks for it. The server also refuses it with `403 self_reset`. **0.33.** "Create recovery link" is absent too, and the sentence names both: "This is your account. Change your own password and two-step sign-in in Sign-in and security." **0.35.** "Sign out everywhere" is absent as well, and the sentence goes on: "and sign out your other sessions in Sessions." ([section 15.40](#1540-ending-sessions)) **0.36.** Not until the page Sessions exists (issue #69). Until then the sentence of 0.33 stays as it is, with its one link |
| Nobody has this address | Under the field, in `small`: "No account has the address jon@acme.dev." The address is the one that was typed, as text. An earlier result is removed |
| `404` at the reset | The account was deleted meanwhile. The dialog closes, the result is removed, and a `caution` callout reads "This account no longer exists." |
| Recent sign-in needed | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration), over the form or over the confirmation. The search and the reset are never sent again by themselves: the administrator presses the button once more |
| Finding | The button is pending and keeps its width, the field is read only, and "Finding account" is announced |
| Error, no response | "The search did not finish. Try again." under the field. It is not repeated by itself |
| Not an administrator | The permission state of the instance scope |
| Offline | Both buttons are disabled with the reason. The result stays |

- **Not here:** the records of searches and resets. The server keeps them, and no request reads them yet (question 50), so the page links to no audit log. **0.37.** A request reads them now, and they are on the page Audit log ([section 15.41](#1541-instance-audit-log)). People still links to none: the link would open the log, and that is a read with an event of its own.
- **Accessibility.** After a search the focus moves to the name of the account, and the result is announced as "Account found". "No account has the address" is tied to the field and announced. The facts are a description list. The confirmation is modal, and its title is its name.
- **Phone.** The button stands under the field at full width. The facts keep label and value on one line. The dialog is a sheet from the bottom edge.

### 15.39 Recovery link

**0.33.** **Question:** Someone lost their passkey or forgot their password. How do they get back in, and who makes sure that it is them? **Templates:** Form, in the instance scope, and Stage. **Routes:** `/admin/people` and `/recover#<token>`. Phase 2. Issue #61.

The owner decided this on 28 Dec 2026, and it answers part (f) of question 50. Until now an account whose only passkey was lost could not be helped, because a reset would have locked it out. An administrator of the instance creates a link on the page People and hands it over themselves. Parcel sends no email. The link works once and for 24 hours. A new link ends the one before, and a link can be revoked. Using it sets a new password, removes the authenticator app, every passkey and the recovery codes, and ends every session of the account. Nobody creates a link for their own account. Each step is in the audit log, and the person reads a notice on Sign-in and security ([section 15.31](#1531-sign-in-and-security)).

Parcel has no other way back in. So the link is also what a person gets who forgot their password, and "Forgot?" on the sign-in screen leads to the page that says so.

**The contract.** This section follows the contract in the working tree of the branch `feat/recovery-link` as it stood on 29 Dec 2026, and the part "A recovery link for a lost way in" that the same tree adds to [ADR 0009](../adr/0009-sign-on.md). Neither was committed then, and both can still change. The contract's names are used as they are: `createRecoveryLink` and `revokeRecoveryLink` on `/admin/accounts/{account_id}/recovery-link`, `checkRecoveryLink` and `useRecoveryLink` under `/auth/recovery-links`, `recovery_link_expires_at` of an account, and the codes `self_recovery`, `account_disabled`, `provider_sign_in` and `recovery_link_invalid`. Question 56 lists what the contract does not say. **0.34.** Read again at `293e556` of the branch `feat/recovery-link-web`, which has the server's fixes merged. Two names are new: `reset_by` of `GET /me/two-step`, and `password_from_recovery_link` of the user.

**Words.** The thing is a "recovery link", always with both words. Parcel also has "recovery codes", which are another thing, and no sentence shortens either one to "recovery". The administrator's actions are "Create recovery link", "Replace recovery link" and "Revoke link". The person "sets a new password". The interface never says "reset link", "magic link" or "token".

**Which of the two actions.** People now has two actions for a person who cannot sign in. Each confirmation says what it does, and the refusal of each one leads to the other.

| The person | Action | What stays of the old sign-in |
| --- | --- | --- |
| Knows the password and lost the second step | Reset two-step sign-in ([section 15.38](#1538-people)) | The password, and a connected provider |
| Forgot the password, or lost a passkey that was the only way to sign in | Create recovery link | A connected provider, and nothing else |
| Signs in with a provider alone and lost the second step | Reset two-step sign-in. The server refuses a link for this account | The provider |

**0.35.** A third action, "Sign out everywhere", is for a person whose session may be in someone else's hands. It takes away no way to sign in ([section 15.40](#1540-ending-sessions)).

**On the page People**

The result of section 15.38 gets one more fact and one more action. Nothing else on the page changes, and all five markers of [section 15.18](#1518-instance-administration) stay.

```text
Jon Abel
jon@acme.dev

Status                 ✓ Active
Two-step sign-in       ✓ On
Recovery link          None
Instance administrator No
Organizations created  3 of 5
Created                12 Nov 2026

[ Reset two-step sign-in ]   [ Create recovery link ]   [ Change organization limit ]
```

```text
Recovery link          ↻ Not used yet · expires 30 Dec 2026, 14:02 UTC          Revoke link

[ Reset two-step sign-in ]   [ Replace recovery link ]   [ Change organization limit ]
```

- **The fact** "Recovery link" stands under "Two-step sign-in" and follows `recovery_link_expires_at`. Null reads "None", as plain text. A time reads as the status label "Not used yet" (`info`, `refresh-circle`), a middle dot, and "expires 30 Dec 2026, 14:02 UTC" in `text-secondary`. The time is absolute, because the administrator passes it on, and the tooltip has the relative one. A link that waits is not a fault, so it is never `caution`.
- The server gives the time only while a link is outstanding, so the page compares no dates. Like every fact of this page it is the state at the moment of the search, and the page never reads it again by itself.
- **The action** "Create recovery link" is a secondary button between the two others. While a link waits it reads "Replace recovery link". No button of the row has an icon.
- **"Revoke link"** is a small button of the danger variant at the end of the fact's row. It is there only while a link waits.

```text
▮ Instance administration · storage.acme.dev

Create a recovery link for jon@acme.dev?

Whoever opens the link sets a new password for this account. That signs Jon Abel
out everywhere and removes their authenticator app, every passkey and the recovery
codes. Their API keys keep working, and a connected sign-in provider stays connected.

Make sure that Jon Abel asked for this, and give the link to them alone.
Anyone who has the link gets into the account.

Parcel sends no email. You copy the link in the next step and hand it over yourself.
It works once and expires, and the next step says when. Until it is used, the account
does not change and Jon Abel is told nothing. After it is used they see a notice when
they sign in. The audit log records that you created the link.

                                          Cancel   [ Create recovery link ]
```

- **Confirmation.** A dialog of `--pc-layout-dialog-md` with the scope line. The title names the address. The first paragraph says what happens to the person, the second is in semibold, and the third says how the link travels. Nothing is typed, and there is no field for a reason, because the server stores none.
- **The confirming button is the primary button**, which is ink in this scope, and not `danger-solid`. The press removes nothing: the account changes when the link is used, and the dialog says so. `danger-solid` stays the mark of a press that destroys.
- **The dialog names no lifetime.** The contract gives the 24 hours in a description and in no field, and no page holds a limit (question 56). The sheet has the time from the answer.
- **Replacing.** While a link waits, the title is `Replace the recovery link for jon@acme.dev?`, the confirming button is "Replace recovery link", and one sentence stands before the first paragraph: "The link that is outstanding stops working at once." The button stays the primary one, because the new link makes good the one that ends.

```text
▮ Instance administration · storage.acme.dev

Recovery link for jon@acme.dev
Copy this link now. It cannot be shown again.

Link      https://storage.acme.dev/recover#••••••••                    Show    ⧉
Expires   30 Dec 2026, 14:02 UTC

Give it to Jon Abel alone, where you know that it is them: in person, on a call
or in a chat that you both use already. It works once.

☐ I have copied the link.                                               [ Done ]
```

- **The link is shown once**, in the sheet of [section 15.13](#1513-api-credentials), with the scope line. The second sentence is that sheet's own, and no sheet says it in other words. The sheet cannot be closed by the scrim or `Esc`, and "Done" is enabled after the box is ticked. Nothing moves. **0.34.** The box starts at the left edge of the sheet's column, under the sentence, and "Done" stands at the right on the same line.
- **The field** is read only, on `bg-sunken`, in `code`. The address up to the `#` is readable, so the administrator sees which instance the link opens. What follows the `#` is hidden until "Show" is pressed, because an administrator's screen is often shared. The copy button always copies the whole link, shows `copy-success` for 1.5 s and announces "Copied". Shown in full, the link wraps at any character and is never cut. **0.34.** The hidden part is one run of eight dots that never breaks. Where it does not fit beside the address, it moves to the next line whole. The count is fixed and says nothing about the link.
- **"Expires"** is `expires_at` of the answer, as an absolute time.
- **How to hand it over** is one sentence, because Parcel cannot do it. The sheet has no button that sends the link, no `mailto:` link, no file and no code to scan.
- **The link is a secret.** It is in no route, no toast, no log and no error report. The page keeps it only while the sheet is open.
- **Leaving** while the sheet is open asks once, in the dialog of section 15.13: "Leave without copying this link?", "It cannot be shown again.", "Cancel" and "Leave". A link that is lost is replaced with one press, which ends it.
- **After "Done"** the sheet closes and focus returns to the action, which now reads "Replace recovery link". "Recovery link created" is announced. The fact takes `expires_at` from the answer, and the page does not look the account up again. No callout follows: the sheet was the result, and the fact holds the state.

```text
▮ Instance administration · storage.acme.dev

Revoke the recovery link for jon@acme.dev?

The link stops working at once. Jon Abel's account does not change.
You can create a new link at any time.

                                                    Cancel   [ Revoke link ]
```

- **Revoking** asks first, in a dialog of `--pc-layout-dialog-sm` with the scope line, because it cannot be undone ([section 11.4](#114-dialog-and-sheet)). The confirming button is `danger-solid`.
- **Result.** The dialog closes, the fact reads "None", the action reads "Create recovery link" again, and a `success` callout stands above the form: "Revoked the recovery link for jon@acme.dev. It no longer works." Focus moves to the action.

| Answer | Design |
| --- | --- |
| The account is the administrator's own | Both "Reset two-step sign-in" and "Create recovery link" are absent. The sentence of section 15.38 names both: "This is your account. Change your own password and two-step sign-in in Sign-in and security.", with the link. "Change organization limit" stays. The server also refuses with `403` `self_recovery` |
| The account is disabled | The button is disabled. The reason stands under the row of buttons in `caption`, tied to the button: "This account is disabled, so a recovery link would not open it." The server's refusal has the same words. Where the result was older than the truth, `409` `account_disabled` shows that sentence in the confirmation as a `danger` callout, with "Nothing was changed." and no confirming button, and "Status" reads "Disabled" |
| `409` `provider_sign_in` | The person signs in with a provider that is on and has no password. The result does not carry that, so the answer comes after the press. The confirmation stays and shows a `danger` callout with the server's sentence: "This person signs in with a provider and has no password. Reset two-step sign-in if they lost the second step." Under it: "Nothing was changed." The confirming button is absent. While "Two-step sign-in" reads "On", the secondary button "Reset two-step sign-in" stands beside "Cancel". It closes this dialog and opens the confirmation of section 15.38 |
| `409` `last_sign_in_method`, at a reset | The dialog of section 15.38. Since this version it has the secondary button "Create recovery link", which closes it and opens the confirmation above |
| `404`, at the create | The account was deleted meanwhile, as in section 15.38: the dialog closes, the result is removed, and a `caution` callout reads "This account no longer exists." |
| `404`, at the revoke | No link waits any more, or the account is gone, and the answer does not say which. The dialog closes, the fact reads "None", and a `caution` callout stands above the form: "No link was revoked. It was used or replaced already, or it had expired. Find the account again to see how it stands." After a link that was used, "Two-step sign-in" reads "Off" there (question 56) |
| `429` | "Too many attempts. Try again at 14:04." in the confirmation, the time from `Retry-After`. The button stays enabled |
| Recent sign-in needed | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration), over the confirmation or over the revoke dialog. Neither request is sent again by itself: the administrator presses the button once more |
| Creating | The confirming button is pending and keeps its width, "Cancel" is disabled, and "Creating recovery link" is announced |
| The create got no answer | A link may exist that nobody has seen. The request carries an `Idempotency-Key`. The confirmation stays with "The request got no answer." and "Try again", which sends the same key. That either opens the sheet, or answers `409` `idempotency_secret_not_replayable`. Then: "A recovery link was created, and it cannot be shown again. Replace it to get one that you can copy.", with "Replace recovery link" as the confirming button, which sends a new key |
| Error | In the confirmation, under its paragraphs: what failed in plain words, the request ID in `code` with a copy button, and the confirming button as "Try again" |
| Not an administrator | The permission state of the instance scope |
| Offline | Every button that writes is disabled with the reason "Connection lost." The result stays. A sheet that is open stays open and whole: it holds the only copy |
| The session ended while the sheet is open | The session-ended dialog of [section 13](#13-states) opens over the sheet, and the sheet is there again when it closes |

- **The search is the loading state.** The page reads nothing of its own, so the pending button and the announcement of section 15.38 are all there is.
- **A link can stop for reasons that the page does not show.** The ADR names three: the administrator who made it is disabled or no administrator any more, the account is disabled, or the person changed the password another way. No page says why a link is gone. **0.34.** The contract names four: the administrator who made it is disabled, is no administrator any more or has a new password; the account is disabled; the account has a new password; or the account has no password and its provider is on again. For as long, `recovery_link_expires_at` is null. So the fact reads "None", and never "Not used yet" for a link that opens nothing, and the recovery page shows the one state of a link that does not work.
- **Accessibility.** Each dialog is modal, with its title as its name. In the sheet "Copy this link now. It cannot be shown again." is the description. The field has the label "Link", and while it is hidden its text for assistive technology is "Hidden". "Show" is a toggle button with a pressed state. The reason of the disabled button is tied to it. The fact is one entry of the description list, and "Revoke link" has the accessible name "Revoke the recovery link for jon@acme.dev".

**The recovery page**

**Template:** Stage. The link opens `/recover#<token>` on the app's address. The page reads the token from the fragment and clears the fragment, as an invitation does ([section 15.1](#151-authentication)), so the token stays out of the address bar and the history. Nothing stores it. It is in no route, no log and no error report.

```text
                     [ Folio 48 ]
                  Set a new password
                   storage.acme.dev

      This signs the account out everywhere and removes
      its authenticator app, passkeys and recovery codes.

      New password
      [                               Show ]
      Use at least 12 characters.

      [ Set password                 │ → ]
```

- One column of 360 px, as every stage screen. The mark stays where it is through every state of this page and on into the sign-in form. The folds are in the corners, and on a phone only the upper group is drawn. **0.34.** The mark also keeps its height between the sign-in screen and this page: "Forgot?" and "Back to sign-in" change the heading and what stands under it, and nothing else. The page takes the height that the sign-in screen has in the same window. A link that is opened cold has no sign-in screen to follow, and there the page sets the height that the sign-in form after it keeps.
- **The page names no account.** `checkRecoveryLink` says only whether the link works, so the page shows no address, no name and no expiry (question 56).
- **The sentence stands above the field**, so the person reads what the press does before they type. It is the same for every account: the page does not know whether two-step sign-in was on. On a phone the stage button follows the hint, so the keyboard never covers it.
- **One field**, "New password", with show and hide, the Caps Lock notice and `autocomplete="new-password"`. There is no second field to type it again: show and hide does that work ([section 14.1](#141-criteria-and-how-parcel-meets-them), 3.3.7). The hint has the minimum from `password_min_length` of `GET /auth/config`, in the words of "Create your account". Focus starts in the field and `Enter` submits. Paste and password managers work.
- **The stage button** reads "Set password". The server signs nobody in, so the label promises no sign-in.

```text
                     [ Folio 48 ]
                   Sign in to Parcel
                   storage.acme.dev

      ✓ Your new password is set. Sign in with it.
        Two-step sign-in is off for this account now.

      Email
      [                                    ]
      Password                      Forgot?
      [                               Show ]
      [ Sign in                      │ → ]
```

- **After `204`** the same stage shows the sign-in form, with a `success` callout above the fields. The heading changes and the mark stays. Both fields are empty, because the page never learned the address, and focus starts in "Email". The callout is announced. It is gone after a reload. **0.34.** The form keeps its pending button until the page knows whether this browser is signed in to another account. Then the stage changes once: the heading enters once, and the callout arrives with its whole sentence. "Two-step" and "sign-in" do not break at their hyphens, here as everywhere.

```text
⚠ Someone used a recovery link
  On 30 Dec 2026, 14:02 UTC, a link from an administrator set a new password
  and signed you out everywhere.
  If this was not you, change your password and check any connected sign-in
  providers. If you do not know the current password, ask the operator of
  storage.acme.dev for a recovery link.
```

- **Then the notice.** After that sign-in `notice_pending` is true, so Sign-in and security opens in place of the workspace. **0.34.** `reset_by` is `recovery_link` there, and the page shows the callout above: `caution`, in the place of the reset notice of section 15.31 and with its lifetime. That notice keeps its words for `administrator`. 0.33 had one notice for both, which told an account without two-step sign-in that its methods were removed.
- **Its words.** "Someone", because whoever used the link may not be the owner. It names no method that was removed: the server does not know whether the account had one, and the sections under the notice show how the account stands. The time is absolute. The last sentence names what to ask the operator for, and gives no address (open decision 11).
- **A password that its owner never typed.** While `password_from_recovery_link` is true, nobody has signed in with the password that the link set, so the reader came in another way. Then the last sentence is "You can change your password without knowing the current one.", and "Change password" has the field "New password" alone. The server asks for a sign-in during the last hour, as for a first password.
- The person can set up two-step sign-in on that page, and the notice goes when it is on. An organization that requires it shows its set-up state until then ([section 15.32](#1532-requiring-two-step-sign-in)).

```text
                     [ Folio 48 ]
            This recovery link does not work
                   storage.acme.dev

      It has expired, was replaced or revoked, or was already
      used. Ask the operator of storage.acme.dev for a new one.

      If you copied the link by hand, check that it is complete.

      [ Go to sign-in ]
```

- **One state** for a link that is unknown, used, expired, replaced or revoked: `404` `recovery_link_invalid`, at the check and at the use. The page never says which: its first sentence names every reason at once, as the server's does. It names no lifetime. "Go to sign-in" is a secondary button and the only one. The stage button is absent, because nothing continues from here. Focus moves to the heading, and the heading and the sentences are announced.
- **Without a token**, at `/recover` alone, the page says who can help. "Forgot?" on the sign-in screen leads here, and so does a reload of the page above, because the fragment was cleared. The heading is "Ask the operator", as on the second step of section 15.1. The paragraph: "Parcel sends no email, so it cannot send you a way back in. The operator of storage.acme.dev can give you a recovery link, which lets you set a new password. Write to them." Then: "If you have a recovery link, open it again." It gives no address (open decision 11). "Back to sign-in" is a link at the foot of the column.

| State | Design |
| --- | --- |
| Checking | The stage with the mark and the address. Where the check takes longer than 400 ms, the heading reads "Checking your link" and nothing stands under the address. No field shows before the link is known to work. **0.34.** The line of the heading is kept while it is empty. The address stands at one height in every state, and nothing moves when the heading arrives |
| Too short | Under the field, on blur and on submit: "This password is too short. Use at least 12 characters.", the number from `password_min_length`. The field keeps its text and takes `danger-border` |
| `422` for `new_password` | The link stays as it was, and the field keeps its text. The page checked the minimum before it sent the password, so the server refused its size: "This password is too long. Use a shorter one." The page holds no upper limit |
| Setting | The stage button is pending and keeps its width, the field is read only, and "Setting password" is announced. **0.34.** The button keeps its place too: nothing under the field moves at the press |
| `404` `recovery_link_invalid` at the use | The link stopped while the form was open. The state above takes the place of the form, and what was typed is dropped |
| `429` | "Too many attempts. Try again at 14:04." under the field, or under the address while checking, with "Try again". The time is from `Retry-After`. The stage button stays enabled |
| The check got no answer | The heading "Cannot reach storage.acme.dev", as on the sign-in screen, and the secondary button "Try again". The token stays in the page, so nobody has to open the link again. **0.34.** The heading is "Cannot reach the server", and the address stands under it as in every state. In the heading the address stood twice, and a long address in display type does not fit one line of the column at 320 px |
| The use got no answer | The password may be set. Under the stage button: "No answer from storage.acme.dev. Your password may be set already." The stage button stays, and "Go to sign-in" stands under it as a link. It never says "Not sent" |
| `recovery_link_invalid` after a use that got no answer | The state above, with one sentence before the others: "Your first try may have set the password. Sign in with it before you ask for a new link." "Go to sign-in" is the stage button here |
| Offline | The stage button is disabled, with "Connection lost." under it. What was typed stays |
| This browser is signed in to another account | Every session of the recovered account has ended, so a session that still lives belongs to another account. Before the use nothing differs. After `204` the stage shows the callout "Your new password is set." and one sentence: "This browser is signed in as mira@example.org. Sign out to sign in to the other account." "Sign out" is the stage button and leads to the sign-in form, and "Stay signed in" is a link to the workspace |

- **Motion.** One stage and no reload. A change of state takes at most 480 ms, and the text of the old state is leaving or the text of the new one is arriving in every frame, as in [section 15.2](#152-onboarding). In reduced motion the states cross-fade in place.
- **Accessibility.** One `h1`, the heading of the state. The sentence above the field is the description of the form. An error is tied to the field and announced. The callout on the sign-in form is a status message. Nothing on the page has a time limit of its own.
- **The page loads nothing from a third party**, so the address with its fragment is sent nowhere.

**Widths and themes**

| | Desktop, 1440 | Tablet, 1024 and 768 | Phone, 390 |
| --- | --- | --- | --- |
| The result on People | The facts in two columns of label and value. "Revoke link" at the end of its row. Three buttons in one row | The same column, capped at `--pc-layout-content-form`. At 768 the buttons wrap to a second row and keep their widths. **0.34.** At 768 the navigation is a rail, so the three buttons fit in one row. Where a row does not hold them, they wrap and keep their widths | Every fact keeps label and value on one line but "Recovery link": its status label stands beside the label, the expiry on the next line, and "Revoke link" under it at the left. The three buttons stack at full width, in their order |
| The confirmation and the revoke dialog | Dialogs of 560 and 400 px | The same | Sheets from the bottom edge, with their buttons pinned above the safe area |
| The sheet with the link | The sheet of section 15.13. Label, field, "Show" and the copy button on one line | The same | Full width. "Show" and the copy button stay on the line of the label, and the field takes the line under it. Shown in full, the link takes three or four lines. **0.34.** "Expires" and its time stand on one line, label first, as on the wider windows |
| The recovery page | The column of 360 px between both groups of folds | The same | The column takes the width less the gutters. Only the upper group of folds is drawn. The stage button follows the hint |

- **Light and dark** differ in tokens alone. On People the buttons are ink and the scope bar is `caution-subtle` in both. The recovery page is outside the instance scope, so its stage button is Berry: `#BA1D64` in Light and `#D3327C` in Dark, with a white label. The field of the link is on `bg-sunken` in both.
- At 320 px and at 200% zoom nothing scrolls sideways. A heading of two lines moves the column down and never the mark.

**Not here:** an email, and a field for an address on the recovery page; a link that a person creates for themselves; a choice of lifetime; a countdown; a list of links or of what became of them (question 56); the address of the account on the recovery page; and a sign-in by the link itself.

### 15.40 Ending sessions

**0.35.** **Question:** Someone else may be signed in as me. How do I get them out, and who can do it when I cannot? **Templates:** Stage, List in the account scope, and Form in the instance scope. **Routes:** `/login`, `/account/sessions`, `/account/security` and `/admin/people`. Phase 2. Issue #62.

A copied session cookie is a whole sign-in for as long as it lives. Whoever holds one can end every other session of the account, again and again, and with them each session that the owner opens. The owner needs a session to end the copied one, so "Sign out all other sessions" never got that person out. The server has two ways that do, and a third thing tells the person afterwards. This section gives each one a place.

| Who acts | What | Where |
| --- | --- | --- |
| The owner of the account | A sign-in that ends every other session in the moment it opens its own | The box "Sign out all other sessions" on the sign-in screen and in the session-ended dialog |
| The owner, while nobody ends their session | Ends one session, or all the others | The page Sessions, with four steps for a person who thinks that someone else is signed in |
| An administrator of the instance | Ends every session of one person | "Sign out everywhere" on the page People |
| Parcel, afterwards | Tells the person that an administrator did so | A notice on Sign-in and security, for 30 days |

**0.39.** Issue #69 adds the page Sessions to the ways of ending sessions in issue #62. The toast after the dialog and the sentence for the administrator's own account on People use the words of 0.35 again. "Sign out all other sessions" stays in the result of a removal on [Sign-in and security](#1531-sign-in-and-security).

**The contract.** This section follows `packages/contracts/openapi.yaml` at `a41257d` of the branch `feat/end-sessions`, the part "Ending a stolen session" of [ADR 0009](../adr/0009-sign-on.md#ending-a-stolen-session), and finding S1 of the security review `docs/design/reviews/opus-end-sessions-review-1.md`. The contract's names are used as they are: `end_other_sessions` on `login`, `startProviderSignIn`, `connectWithPassword` and `finishSignInWithPasskey`; `endAccountSessions` on `/admin/accounts/{account_id}/sessions`; `listSessions`, `endOtherSessions` and `revokeSession` under `/me/sessions`; `sessions_ended_at` and `notice_pending` of `GET /me/two-step`; and the codes `sign_in_stopped`, `self_sessions`, `recent_sign_in_required` and `instance_admin_required`. Question 57 lists what the contract does not say.

**What ends and what stays.** It is the same for all three acts, and every result in this section says it in one sentence.

| Ends | Stays |
| --- | --- |
| Every session of the account, in every browser. The owner's two acts leave the session that asks | The password, every passkey, the authenticator app, the recovery codes and every connected provider |
| A sign-in of the account that waits for its second step. The owner's "Sign out all other sessions" leaves one that began with the box | API keys, S3 access keys, the keys of service accounts and signed URLs. An open recovery link stays open |

So ending sessions gets someone out who holds a copied session. It does not get someone out who knows the password or who added a passkey, and it ends no key that they created. No sentence in the product says that nobody else is signed in, and none says that an account is safe.

**Words.** A person is "signed out", and the things are "sessions". "Sign out all other sessions" is the owner's act: it is the button of [section 15.31](#1531-sign-in-and-security), and the box at sign-in has the same four words. "Sign out everywhere" is the administrator's act, which ends the person's every session. The interface never says "revoke", "terminate", "kill" or "force" for a session, and never "stolen", "hacked", "hijacked" or "compromised". It says what a person can see for themselves: "you keep getting signed out" and "someone else may be signed in as you".

**The choice at sign-in**

```text
                     [ Folio 48 ]
                  Sign in to Parcel
                   storage.acme.dev

      Email
      [                                    ]
      Password                      Forgot?
      [                               Show ]

      ☐ Sign out all other sessions
        Use this if you keep getting signed out, or
        if someone else may be signed in as you.

      [ Sign in                      │ → ]
      ─────────────── or ───────────────
      [ Sign in with a passkey             ]
      [ Continue with Keycloak             ]
```

- **One checkbox** of [section 11.2](#112-fields), under the password field and above the stage button, with `space-4` above it and under its hint. It is unticked on every load. No page ticks it for the person, and nothing keeps it between two visits: people use several devices, and a sign-in must not sign them out elsewhere unasked.
- **The label says what the press does**, in `small` and `text-primary`: "Sign out all other sessions". **The hint says when**, in `caption` and `text-secondary`, under the label and aligned with its text: "Use this if you keep getting signed out, or if someone else may be signed in as you."
- **Two readers.** A person with no such worry reads the hint's first words, finds that they do not apply and leaves the box: it costs them two lines and no decision. A person whose session keeps ending finds their own words first, before the cause, which they may not know. Neither has to guess what the box is for, and neither is told that anything is wrong.
- **It belongs to the sign-in and not to the password.** The box stands before every button of the form in reading order and in tab order, and its value goes with whichever one is pressed. On a form without password fields ([section 15.1](#151-authentication), not built) it is the first control, above the buttons.

| Way in | The choice travels with | What follows |
| --- | --- | --- |
| Password, on an account without a second step | `POST /auth/login` | "Signing in", then the result below |
| Password, then the second step | `POST /auth/login`. The server keeps it with the running sign-in | The second step with the line below. The other sessions end when that step is passed, and not before |
| "Sign in with a passkey" | `POST /auth/attempt/passkey`, with the answer of the device | "Signing in", then the result |
| "Continue with Keycloak" | `POST /auth/providers/{provider_id}/start`, before the browser leaves | Back on `/login/continue`: the connect step or the second step with the line, or the result |
| The password form of the connect step | The start at the provider, or `POST /auth/attempt/connect` | The second step with the line, or the result |

- **Where the box stands:** the sign-in form of the sign-in screen, the form "Sign in to your Parcel account" of the connect step, and the session-ended dialog, below. **Where it does not:** a form that creates an account, the sign-in of an invitation, the recovery page, and every dialog and page that asks a signed-in person to sign in again ([section 15.23](#1523-sign-in-again-for-instance-administration)). Those have one job each, and the person there has the page Sessions.
- **Keyboard.** After the password field come "Show", the box and the stage button. `Space` ticks it. `Enter` in a field sends the form with the box as it is. A password manager that fills and sends the form sends it unticked.
- **A wrong password, a disabled account and a wait after too many attempts end nothing**, and the box keeps its tick, as the fields keep their text.
- **0.36. While the sign-in is sent** the box cannot be changed, and it looks as it did: ticked or unticked, with its label and its hint at full strength. It is read only and never disabled. A tick that fades at the press reads as a choice that was dropped.

**A sign-in that carries the choice**

```text
                     [ Folio 48 ]
                   Enter your code
                   storage.acme.dev

      When you are signed in, all other
      sessions are signed out.

      Code from your authenticator app
      [ 123 456                        ]
      [ Continue                 │ → ]

      Use a passkey
      Use a recovery code
      I cannot use any of these
```

- **One sentence**, in `small` and `text-secondary`, above the field: "When you are signed in, all other sessions are signed out." It stands above the field because it says what the press does, as the sentence of the recovery page does ([section 15.39](#1539-recovery-link)). It is on "Enter your code", "Use your passkey", "Enter a recovery code", the connect step and "Sign in to your Parcel account". It is absent on "Create your account", because a new account has no other session.
- **It is a sentence and never a control.** The server keeps the choice until the sign-in is complete, and nothing takes it back. "Cancel" drops the sign-in and returns to the form, with the box unticked.
- **The second step has no box.** The server would take the choice with a passkey there and with nothing else, and a sign-in that reached this step without it could be stopped on the way. A person who wants it cancels and begins again with the box.
- **Nothing has ended yet.** Only a complete sign-in ends sessions, so the sentence is about what will happen. A wrong code ends nothing.
- **How the page knows.** `GET /auth/attempt` does not say whether a sign-in carries the choice (question 57 (a)). The tab that sent it keeps one word beside the destination, which it already keeps for the way to a provider and back. The word is no secret. It is removed when the sign-in ends, is stopped or is cancelled. A tab that lost it shows no sentence and no result, and the sign-in ends the other sessions all the same.
- **On the connect step**, a sign-in that began with the box shows the sentence on "Sign in to your Parcel account", and no box. One that began without it has the box there. **0.36.** On the first screen of the connect step the sentence stands last, under "This sign-in is not connected to a Parcel account. Parcel never connects accounts by email address." and directly above the buttons. Above that paragraph it reads as part of what the provider did.

**After the sign-in**

```text
✓ All other sessions are signed out
  This sign-in ended every other session of mira@example.org. API keys and S3 access keys
  still work.
  If someone else was signed in as you, remove any passkey, authenticator app or sign-in
  provider on this page that you did not add. Then change your password, and revoke any
  key that you did not create.
```

- **Sign-in and security opens** in place of the page that was asked for, after "Signing in", as it does after a recovery code ([section 15.1](#151-authentication)). A `success` callout stands at the top of the page, above every notice.
- **Why that page.** A person who ticked the box has said that someone else may be signed in. Whoever was signed in could have added a way in, and that way is still there. The page lists every one of them, and it has "Change password". A person who ticked the box for another reason reads one callout and goes on.
- **It names no number.** The answer of a sign-in has none (question 57 (b)), and the sentence is true for no session and for ten.
- **The second paragraph follows the account.** It names the password only on an account that has one, and a kind of method only where the page shows its group. "revoke any key that you did not create" has no link, because a person's keys are in more than one place.
- **It is the result of the person's own act**, and not a notice. It is drawn once, from the tab's word, and is gone after a reload. Nothing is marked on the server.
- **Inside the session-ended dialog** no page opens, as [section 15.23](#1523-sign-in-again-for-instance-administration) rules. When the dialog has closed, a toast says "All other sessions are signed out. Sessions, in your account, says what to check next." It is text alone, as the toast after a recovery code is. The dialog leaves the tab's word as the sign-in screen does. The result callout above is drawn the next time Sign-in and security opens in this tab, and at once where the dialog closed onto that page. It is still drawn once, and it is gone after a reload.

**A sign-in that was stopped**

```text
                     [ Folio 48 ]
                  Sign in to Parcel
                   storage.acme.dev

      ⓘ This sign-in was stopped. Start again.
        It took too long, or someone who is signed in
        to your account stopped it. If you did not take
        long, tick "Sign out all other sessions" below.
        A sign-in with that box cannot be stopped from
        another session, and it signs them all out.

      Email
      [ mira@example.org                   ]
      Password                      Forgot?
      [                               Show ]

      ☐ Sign out all other sessions
        …
```

- **When.** A step answers `409` `sign_in_stopped`, or `GET /auth/attempt` answers `none` on `/login/continue`. The stage returns to the sign-in form with an `info` callout above the fields, where the lines of [section 15.1](#151-authentication) stand.
- **One code, two causes.** The server's sentence is "This sign-in took too long and was stopped. Start again." It is also the answer when another session ended every other session between the password and the second step, which is exactly what a person meets whose session is in someone else's hands. The answer does not say which (question 57 (c)), and the page keeps no clock. So the callout names both causes, and it never reads "took too long" alone.
- **The stopped sign-in had no box:** the five sentences above. The box is unticked, and the callout never ticks it: most stopped sign-ins did take too long, and a tick would then sign a person out on their other devices for nothing.
- **The stopped sign-in had the box:** "This sign-in was stopped. Start again." alone, and the box keeps the person's tick. Another session cannot stop such a sign-in, so the page has nothing to suggest.
- **A tab that lost its word** shows the five sentences. A suggestion too many costs one reading.
- The address stays where the page still has it. The password is never kept. Focus starts in the first empty field, and the callout is announced.
- This takes the place of "This sign-in took too long and was stopped. Start again." in both tables of section 15.1.

**The session-ended dialog**

```text
Sign in again
Your session ended. Sign in to continue.

Account      mira@example.org
Password
[                                        Show ]

☐ Sign out all other sessions
  Use this if you keep getting signed out, or if someone else may be signed in as you.

Use a passkey

                                                              [ Sign in ]
```

- **Why here.** On an account without a second step, a sign-in under attack is complete and ends a second later. That person never reads `sign_in_stopped`. They read this dialog, again and again. So the way out stands in it.
- **Order.** The title, the sentence, the field, the box, the links to the other methods, and the buttons last. The box stands under the field and before the links, because it goes with whichever way finishes the sign-in. This is the order of [section 15.23](#1523-sign-in-again-for-instance-administration) with one line more.
- The label and the hint are those of the sign-in screen, word for word. A second step inside the dialog shows the sentence "When you are signed in, all other sessions are signed out." above its field. A second step that is stopped there returns to the dialog's first step, with the callout of "A sign-in that was stopped" above the field.
- **After it** the dialog closes onto its page, with the toast of "After the sign-in".
- **Not in the other dialogs.** The dialogs that ask a signed-in person for a recent sign-in, in the instance scope, in the account and in the organization, have no box. That person's session is alive, and they have the page Sessions.

**Sessions**

**Question:** Where am I signed in, and how do I get someone else out? **Template:** List, in the account scope. **Route:** `/account/sessions`. [Section 15.17](#1517-account) names this page in one line.

```text
Account / Sessions                                                [ Sign out all other sessions ]

Browser               Address          Signed in             Last active    Expires
Firefox on Linux      203.0.113.7      30 Dec 2026, 09:12    Just now       6 Jan 2027    This browser
Safari on macOS       198.51.100.24    27 Dec 2026, 18:40    2 h ago        3 Jan 2027        Sign out
An unknown browser    –                12 Dec 2026, 07:03    18 days ago    1 Jan 2027        Sign out
──────────────────────────────────────────────────────────────────────────────────────────────────
3 sessions

If someone else may be signed in as you
1. Sign out all other sessions, with the button above.
2. In Sign-in and security, change your password. Remove any passkey, authenticator app or
   sign-in provider that you did not add.
3. Revoke any API key and S3 access key that you did not create. Signing out ends no key.
4. If you are signed out again right away, sign in again and tick "Sign out all other sessions"
   on the sign-in screen. That signs everyone else out in the moment you are signed in. If you
   still cannot stay signed in, ask the operator of storage.acme.dev to sign you out everywhere.
```

- **The table** follows `listSessions`, newest first, in the server's order. Its headers are not sort controls. **0.39.** A long IPv6 address breaks only after a colon.
- **Browser** is the browser and the system that the interface recognises in `user_agent`, or "An unknown browser", by the rule of [section 15.31](#1531-sign-in-and-security): the value comes from whoever signed in, and the raw text is shown nowhere. **Address** is `ip` in `code`, and an en dash while it is null. **Signed in** is `created_at` as an absolute time, because a person compares it with where they were. **Last active** is `last_seen_at`, relative, with the absolute time in the tooltip. **Expires** is `expires_at` as a date.
- **The row of the session that asks** has the tag "This browser" at its end and no button. **0.39.** Its "Last active" reads "Just now". Section 15.17 said "This device": a session belongs to one browser, and a second browser on the same device has a row of its own.
- **"Sign out"** is a quiet button at the end of every other row, and it is always there, not on hover alone. It asks nothing first and sends `revokeSession`. The row leaves, and a toast says "Signed out Safari on macOS." It has no Undo, because a session cannot come back. **0.39.** The columns keep their places. Focus moves to "Sign out" in the next row that has it, or the previous one if there is no next one. With no other row to sign out, focus moves to "Sign out all other sessions".
- **"Sign out all other sessions"** is the primary button of the page, with `logout`, and it stays enabled with one row too: the list can be older than the truth. It asks nothing first, for the reasons of section 15.31: its label says what happens, and nothing is lost but a sign-in elsewhere. It sends `endOtherSessions`. The result is a `success` callout under the page header, in the sentences of section 15.31: "3 other sessions were signed out.", "1 other session was signed out." or "No other session was signed in." A second sentence follows each: "API keys and S3 access keys still work."
- **The four steps** stand under the table, after `space-8` and one hairline, with the heading in `title-3` and an ordered list in `body` of at most 72 characters a line. They are no card and no callout, and they carry no icon. They are always there: a person reads them before they need them, and a person whose session is being ended has this page for a second.
- **0.39. Step 2 follows the account.** The sketch is for an account with a password. Without one, the whole step reads "In Sign-in and security, remove any passkey, authenticator app or sign-in provider that you did not add." In both, "Sign-in and security" is a link. Step 3 has none, because a person's keys are in more than one place. Step 4 gives no address (open decision 11), and its last sentence names the act as the administrator's button does.
- **0.39.** The result of a removal in section 15.31 ends with "Sessions shows where you are signed in.", with "Sessions" as the link. The sentence stays after "Sign out all other sessions".

| State | Design |
| --- | --- |
| Loading | The skeleton of the header row and three rows. The button and the four steps are real |
| One session | The one row, with "This browser". Under it, in `small`: "No other session is signed in." The four steps stay |
| Error | In place of the rows: "The sessions could not be read.", the request ID in `code` with a copy button, and "Try again". The button and the steps stay, because the button needs no list |
| A row that was not signed out | Under the whole row, by the rule of [section 12.2](#122-behaviour): "This session was not signed out. Try again." A session that the server no longer knows had ended already: its row leaves, and nothing reads as failed |
| "Sign out all other sessions" failed | Under the button: "The other sessions were not signed out. Try again.", the sentence of section 15.31. **0.39.** From 768 px up it stands on one line at the right edge below the header's hairline. The title stays in place |
| Signing out | The button is pending and keeps its width, and "Signing out other sessions" is announced |
| This session ends while the page is open | The session-ended dialog of [section 13](#13-states), with its box |
| Permission denied | None. Every signed-in person reads their own sessions, and nobody reads those of someone else |
| More sessions than one page | Rows load as the list scrolls, and the status line says how many are loaded |
| Offline | "Sign out" and "Sign out all other sessions" are disabled with the reason "Connection lost." The rows stay and are marked as stale |

**On the page People**

```text
Jon Abel
jon@acme.dev

Status                 ✓ Active
Two-step sign-in       ✓ On
Recovery link          None
Instance administrator No
Organizations created  3 of 5
Created                12 Nov 2026

[ Sign out everywhere ]   [ Reset two-step sign-in ]   [ Create recovery link ]
[ Change organization limit ]
```

- **The action** "Sign out everywhere" is a secondary button without an icon, the first of the row. It adds no fact: an account's answer says nothing about its sessions (question 57 (d)), so the page shows no number before the press.
- **The row.** The three actions that help a person with their sign-in stand together, the mildest first. Where one row cannot hold all four buttons, "Change organization limit" takes a second row, and the three never part.
- **Which action.** It is for a person who is signed out again and again, or whose session may be in someone else's hands. It leaves everything of the old sign-in: the password, two-step sign-in, the providers and the keys. The two actions of [section 15.39](#1539-recovery-link) are for a second step or a password that is lost, and the table there says which.

```text
▮ Instance administration · storage.acme.dev

Sign out jon@acme.dev everywhere?

This ends every session of Jon Abel, in every browser, and stops a sign-in of theirs
that waits for its second step. They can sign in again at once.

It takes away no way to sign in. Whoever has Jon Abel's password, a passkey of
theirs or their sign-in at a provider gets in again, and their API keys and S3 access
keys keep working.

Jon Abel sees a notice about this when they next sign in. The audit log records
that you did it.

                                              Cancel   [ Sign out everywhere ]
```

- **Confirmation.** A dialog of `--pc-layout-dialog-md` with the scope line. The title names the address. The first paragraph says what ends, the second is in semibold and says what the press does not do, and the third says that the person is told. Nothing is typed, and there is no field for a reason, because the server stores none. The dialog names no number of sessions, because the page has none.
- **The confirming button is `danger-solid`.** The press ends the sessions at once and cannot be taken back, as "Revoke link" cannot. "Create recovery link" has the ink button because its press changes nothing.

```text
✓ Signed out jon@acme.dev everywhere. 3 sessions ended.
  Nothing else about the account changed. Ask Jon Abel to sign in and to look through
  Sign-in and security for anything that they did not add.
```

- **Result.** The dialog closes, and a `success` callout stands above the form. The number is `ended_sessions`: "3 sessions ended." or "1 session ended." The server does not count a session that had expired. The interface does not look the account up again, which would be a second record, and no fact of the result changes. Focus returns to the button, and the callout is announced.
- **Zero** is not printed as a number. The callout is `info`, with `info-circle`: "No session of jon@acme.dev was open, so none ended. A sign-in that waited for its second step was stopped, if there was one. Jon Abel still sees a notice." The last sentence is there because the server writes the notice at every press (question 57 (e)).
- **A second press** is allowed at once. It ends what was opened in between, writes a second record and gives the person's notice a new time.

| Answer | Design |
| --- | --- |
| The account is the administrator's own | The button is absent, with the other two. The sentence of [section 15.38](#1538-people) names all three: "This is your account. Change your own password and two-step sign-in in Sign-in and security, and sign out your other sessions in Sessions.", with both links. "Change organization limit" stays. An administrator whose own session keeps ending has the box at sign-in, as everyone has. |
| `403` `self_sessions` | The page has no button that could send it. If the server answers so all the same, the dialog closes and the sentence above takes the place of the three buttons. The server's own sentence is not shown, because the page already names the place |
| `403` `recent_sign_in_required` | The dialog of [section 15.23](#1523-sign-in-again-for-instance-administration), over the confirmation. The request is never sent again by itself: the administrator presses the button once more |
| `403` `instance_admin_required` | The person is no administrator any more. The dialog closes, the result is dropped, and the page shows the permission state of the instance scope |
| `404` | The account was deleted meanwhile, as in section 15.38: the dialog closes, the result is removed, and a `caution` callout reads "This account no longer exists." A service account has no sessions and answers `404` too, and the page never finds one, because it has no address |
| A disabled account | The button stays enabled. The server does not refuse, and the result says what ended |
| Signing out | The confirming button is pending and keeps its width, "Cancel" is disabled, and "Signing out jon@acme.dev" is announced |
| The request got no answer | The sessions may have ended. The confirmation stays with "The request got no answer, and the sessions may have ended. Try again to be sure. A second try ends what is left." and "Try again". It never says "Not sent" |
| Error | In the confirmation, under its paragraphs: what failed in plain words, the request ID in `code` with a copy button, and the confirming button as "Try again" |
| Loading | The search is the loading state, as in section 15.39. The page reads nothing of its own |
| Not an administrator | The permission state of the instance scope |
| Offline | Every button that writes is disabled with the reason "Connection lost." The result stays |

**The notice on Sign-in and security**

```text
⚠ An administrator signed you out everywhere
  On 30 Dec 2026, 14:02 UTC. That changed none of your ways to sign in and none of your keys.
  If someone else may have been signed in as you, remove any passkey, authenticator app or
  sign-in provider on this page that you did not add. Then change your password.
  If you did not ask for this, ask the operator of storage.acme.dev why.
```

- **When.** While `sessions_ended_at` is set, which is 30 days. It is a `caution` callout above the first group, and it cannot be closed, as the two notices of [section 15.31](#1531-sign-in-and-security). It shows while two-step sign-in is on and while it is off: no way to sign in changed, so nothing that the person does there takes it away.
- **Its words.** The title is the one that the security review proposed. The first line has the time, absolute, and the one fact that a person wants first: nothing of theirs changed. The review's sentence said "did not change", which stops being true the day the person changes something. "That changed none" is about the act, and stays true.
- **The second line is conditional**, because the page does not know why the administrator did it. It follows the account as the result above does: the password is named only where there is one, and a kind of method only where its group shows.
- **The third line** gives no address (open decision 11). A person who asked for the sign-out reads past it.
- **It shows after a press that ended nothing too**, because the server writes it at every press.
- **Beside the other notices.** The order is fixed: the result of the person's own act, then the reset or the recovery link, the wrong codes, this notice, and the recovery-code notice. The order follows how much of the account changed, and this notice changed nothing. Each stands in its own callout, and all can stand at once: an administrator who signs a person out and then resets their two-step sign-in leaves two.
- **After the sign-in.** `sessions_ended_at` counts for `notice_pending`, so Sign-in and security opens once in place of the page that was asked for, after the next sign-in from the sign-in screen. Before this version the page opened at every sign-in for 30 days and showed nothing (finding S1).
- **Marking it as shown.** One request, `POST /me/two-step/notices/seen`, marks every notice that the page drew. `through` is the newest of three times now: `reset_at`, the time of the wrong codes and `sessions_ended_at`, among the callouts on the screen, as the exact string that the server gave. The page takes `notice_pending` as false only while all three times are the ones it drew. Everything else is as section 15.31 has it: the same request when the person opens the page themselves, nothing shown where it fails, and the callout stays for its 30 days either way.
- **Inside the session-ended dialog.** Most people meet this event there: a tab that was open loses its session. No page opens. When the dialog has closed, a toast says "An administrator signed you out everywhere on 30 Dec 2026, 14:02 UTC. Sign-in and security has more." It shows while `notice_pending` is true and `sessions_ended_at` is the newest of the three times, which together mean that this notice was not shown yet. The toast marks nothing, so the page still opens once after the next sign-in from the sign-in screen. **0.36.** The time never breaks inside itself in a toast: "30 Dec 2026, 14:02 UTC" stands on one line, here and where the toast also says that all other sessions are signed out.

**Every sentence, once**

| Where | Words |
| --- | --- |
| The box | Sign out all other sessions |
| Its hint | Use this if you keep getting signed out, or if someone else may be signed in as you. |
| A sign-in that carries the choice | When you are signed in, all other sessions are signed out. |
| The result, title | All other sessions are signed out |
| The result, first paragraph | This sign-in ended every other session of mira@example.org. API keys and S3 access keys still work. |
| The result, second paragraph | If someone else was signed in as you, remove any passkey, authenticator app or sign-in provider on this page that you did not add. Then change your password, and revoke any key that you did not create. |
| The toast after the dialog | All other sessions are signed out. Sessions, in your account, says what to check next. |
| A stopped sign-in | This sign-in was stopped. Start again. |
| The same, without the box | It took too long, or someone who is signed in to your account stopped it. If you did not take long, tick "Sign out all other sessions" below. A sign-in with that box cannot be stopped from another session, and it signs them all out. |
| Sessions, the steps | The heading and the four steps of the sketch, with step 2 for the account |
| Sessions, results | 3 other sessions were signed out. · 1 other session was signed out. · No other session was signed in. · API keys and S3 access keys still work. · Signed out Safari on macOS. · No other session is signed in. |
| Sessions, failures | The sessions could not be read. · This session was not signed out. Try again. · The other sessions were not signed out. Try again. |
| People, the action and its title | Sign out everywhere · `Sign out jon@acme.dev everywhere?` |
| People, the confirmation | The three paragraphs of the sketch |
| People, results | Signed out jon@acme.dev everywhere. 3 sessions ended. · Signed out jon@acme.dev everywhere. 1 session ended. · Nothing else about the account changed. Ask Jon Abel to sign in and to look through Sign-in and security for anything that they did not add. |
| People, zero | No session of jon@acme.dev was open, so none ended. A sign-in that waited for its second step was stopped, if there was one. Jon Abel still sees a notice. |
| People, the administrator's own account | This is your account. Change your own password and two-step sign-in in Sign-in and security, and sign out your other sessions in Sessions. |
| People, no answer | The request got no answer, and the sessions may have ended. Try again to be sure. A second try ends what is left. |
| The notice | The title and the three lines of the sketch |
| The toast for the notice | An administrator signed you out everywhere on 30 Dec 2026, 14:02 UTC. Sign-in and security has more. |
| Announced | Signing out other sessions · Signing out jon@acme.dev |

The words are the same at every width and in both themes. A name, an address, a host, a number and a time in them are examples, and the running page has the real ones.

**Widths and themes**

| | Desktop, 1440 | Tablet, 1024 and 768 | Phone, 390 |
| --- | --- | --- | --- |
| The box on the sign-in screen | The column of 360 px. The label on one line, the hint on two | The same | The column takes the width less the gutters. The whole row of the box is the target, 44 px high. The stage button follows the hint, so the keyboard never covers it |
| The sentence of a sign-in that carries the choice | Two lines above the field. **0.36.** One line: the sentence fits the column of 360 px. Two lines in the session-ended dialog of 400 px | The same | Two lines. **0.36.** One line in the sheet of the session-ended dialog |
| The callout of a stopped sign-in | Above the fields, at the width of the column. The column grows and the page scrolls, and the folds never pass behind it | The same | The same, and only the upper group of folds is drawn |
| The session-ended dialog | A dialog of 400 px. The hint takes two lines | The same | A sheet from the bottom edge, with its buttons pinned above the safe area |
| The result and the notice on Sign-in and security | At the width of the form column, `--pc-layout-content-form`. Neither has a button, so the text has the whole width | The same | The width less the gutters. The time of the notice never breaks inside itself |
| Sessions | All five columns, and "Sign out" at the end of the row. The steps at 72 characters a line | At 768 "Expires" moves into the row's expansion | "Browser" and "Last active". The address and both other times are in the row's expansion, and "Sign out" stays in the row. The primary button stands under the header at full width |
| The actions on People | Three in the first row and "Change organization limit" in the second | The same | The four stack at full width, in their order |
| The confirmation on People | A dialog of 560 px | The same | A sheet from the bottom edge |
| The results on People | Above the form, at its width | The same | The width less the gutters |

- **Light and dark** differ in tokens alone. A ticked box is `accent-solid` with a white tick, `#BA1D64` in Light and `#D3327C` in Dark, and an unticked one has the `border-strong` edge that holds 3:1 on both grounds. In the instance scope the tick is ink, as every accent there. The callouts take the `subtle` ground and the `border` of their tone with a bold icon, and their text is `text-primary` in both themes. On People the buttons are ink, the scope bar is `caution-subtle`, and the confirming button is `danger-solid`: `#681D0D` with a white label in Light and `#FFB264` with a `#381B09` label in Dark.
- At 320 px and at 200% zoom nothing scrolls sideways. The hint can take a third line there, and the stage button moves down with it. "sign-in" and "two-step" never break at their hyphens.

- **Motion.** Nothing new moves. The stage keeps its rules: a change of step takes at most 480 ms, the mark stays, and a callout arrives with the step that it belongs to. The row of a session that was signed out leaves without a slide.
- **Accessibility.** The box is a checkbox with its label, and the hint is its description. The sentence of a sign-in that carries the choice is part of the description of the step and is announced with the heading. The callout of a stopped sign-in and both results are status messages. The table of sessions has the caption "Sessions of mira@example.org", and each "Sign out" has a name that tells the rows apart: "Sign out Safari on macOS, 198.51.100.24, signed in 27 Dec 2026". The steps are an ordered list. The confirmation is modal, with its title as its name, and "Sign out everywhere" on People has the accessible name "Sign out jon@acme.dev everywhere".

**Not here:** a box that is ticked for the person, or one that is remembered; a box at the second step; a number of sessions before a press; a list of a person's sessions for an administrator; a way for an administrator to end one session of a person; a reason field; an email to the person; a count of how often an account was signed out; the words "stolen" or "hacked"; a sentence that says that nobody else is signed in; a button that ends keys together with sessions; and a way to find out who else was signed in.

### 15.41 Instance audit log

**0.37.** **Question:** Who did what to this installation and to people's accounts, and which administrator read about it? **Template:** List with inspector, in the instance scope. **Route:** `/admin/audit`. Phase 2. Issue #59.

The instance keeps the events that belong to no organization: what its administrators do, what people do with their own account, what Parcel does by itself, and each change of the server's configuration. Until this version the server wrote them and no request read them, which was part (d) of question 50. This page reads them. It is the list of Activity ([section 15.16](#1516-activity)) with its rows, its day headings and its inspector, and it differs in one thing that decides most of what follows: **reading it is an event.**

**The contract.** This section follows `packages/contracts/openapi.yaml` at `a73a2fc` of the branch `feat/instance-audit`, the part "The log of the instance" of [ADR 0004](../adr/0004-tenancy-and-authz.md#the-log-of-the-instance), and the [security review](reviews/opus-instance-audit-review-1.md), whose findings S1 and S2 are fixed at that commit. The one request of the list is `GET /admin/audit-events`.

| Fact | What the page does with it |
| --- | --- |
| Only an administrator of the instance with a sign-in from the last hour reads it, and never with a key | The five markers of [section 15.18](#1518-instance-administration), and the dialog of [section 15.23](#1523-sign-in-again-for-instance-administration) |
| Each successful request writes `audit.read` with the administrator and the filters. The next page is a request too, and its event has `older_than` | "One press, one request", below. The page never asks by itself |
| It has 45 actions, and none of an organization | "Words", below, and one sentence where a person looks for an event that is not here |
| The filters are `action`, `action_prefix`, `actor_id`, `resource_type`, `resource_id`, `since` and `until`. `project_id` answers `422` | "Filters", below. The page never sends `project_id` |
| An event has the names of its actor and its target, so nothing else is asked for | A row and its details need no second request |
| Events never expire for now, and the owner has not decided how long they are kept (decision 30) | The page names no age and no limit. "No older events." is the whole end of the list |

**Place and name.** The page is "Audit log", the name that the table of section 15.18 gave it and that an organization uses for its own. The scope bar, the ink buttons and the breadcrumb "Instance / Audit log" keep the two apart. Its sidebar row is the last one, after Authentication, with the icon `activity`, linear, and bold when the page is open: the other rows are places where an administrator works, and this one is where that work is read afterwards. The page title is "Audit log · Instance".

```text
▮ Instance administration · storage.acme.dev                                              Exit admin

Instance / Audit log                                     As of 14:02:11 UTC   [ Load newest events ]

Action                    Account                         From (UTC)           Until (UTC)
[ Sign-ins           v ]  [ Email address ] Find account   [ 2026-12-29 09:00 ] [                ]  [ Apply ]  Clear

Sign-ins ✕   From 29 Dec 2026, 09:00 UTC ✕

Reading this log is recorded. Each time you open it, apply filters or load more events, the log
gets an event with your name and your filters. Every administrator can read it here.

30 Dec 2026
13:58:40 UTC  (M) Mira Chen · You   Signed in     mira@acme.dev · password, then authenticator app   203.0.113.7
13:12:27 UTC  (J) Jon Abel          Signed in     jon@acme.dev · Keycloak                             198.51.100.24
29 Dec 2026
23:10:02 UTC  (Z) Zoe Park          Signed in     zoe@acme.dev · passkey                              2001:db8::4f

3 events loaded                                                              No older events match these filters.
```

**One press, one request, one event.** This is the rule of People ([section 15.38](#1538-people)), for a list.

- **These send one request each, and each adds one event:** opening the page while no list is kept, "Apply", removing the chip of a filter, "Clear", "Load newest events", "Load older events", a "Show only" button of the details, and "Try again".
- **Nothing else sends one.** Not the window getting focus again, not a timer, not the connection coming back, not a return to the tab, not opening or closing the details of an event, and not a change of width. No request is repeated by itself after an error.
- **Pages on screen are never asked for again.** "Load older events" asks for the next page alone. "Load newest events" drops what is loaded and asks for the newest page alone, with the same filters. "Try again" sends the one request that failed.
- **A page is 100 events,** as in Activity. Smaller pages would add events for the same reading.
- **Inside the instance scope the list is kept.** An administrator who opens a case from an event and comes back finds the same rows, filters, place and time, and no request is sent. "Exit admin" and a reload of the browser drop the list, and the next opening is a new read.
- **The list says how old it is,** because it never updates itself: "As of 14:02:11 UTC" in the page header, the time at which the newest page was loaded, with the date when that is not today. "Load newest events" stands beside it as a secondary button with `refresh-arrow`.
- **Nothing of this page is in the address.** No filter, no cursor and no open event. Section 4.6 puts the state of a list in the address, and this page is the exception. A filter in the address would let a link choose what an administrator reads, and the event would carry the administrator's name with the filters of the link. That is finding S1 of the security review again, through the app in place of the API. A link to `/admin/audit` from anywhere opens the newest page without a filter, and its event says exactly that.

**The line about reading.** One paragraph in `small` and `text-secondary` stands between the filters and the list, at every width and in every state that shows the filters:

> Reading this log is recorded. Each time you open it, apply filters or load more events, the log gets an event with your name and your filters. Every administrator can read it here.

- It is text. It has no icon, no tone, no ground and no way to close it. A callout would read as a warning, and this is a fact about the page, as "Each search is recorded." is on People.
- **The list is its proof.** An administrator's own events carry "You" in `text-secondary` after the name, wherever the actor's ID is theirs. So their earlier reads stand in the list as "Mira Chen · You · Read the audit log" with the filters. The read that loaded a page is not in that page: the server answers with the reads before it.
- **The sentence never promises less than is recorded.** A return to a list that is kept sends nothing and adds no event, and the sentence stays as it is.
- **Nothing asks before a read.** No dialog confirms "Load older events", and no button carries a warning. The page never counts an administrator's reads, and never uses the words "monitored", "tracked" or "watched".

**The list.** The row of Activity, with the same five places: the time with seconds and "UTC", the actor, the words, the target, and the address. Days are UTC days with sticky headings.

- **Actor.** A person has the round avatar and their name, and Parcel has `setting-2`, as in Activity. This log has two actors of the type `system`: "Parcel" and "Abuse report form". "Instance operator" never stands here: that is the name an organization reads in its own log. A name is the person's own choice and can read "Parcel" or "Administrator". The shape cannot be chosen, and the target of an account's event is its email address.
- **Target.** The name of `resource`: the email address of an account, the key of a case's object in mono, the name of a provider or an organization. After it, separated by " · ", stands what the table under "Words" gives, as "q4-report.pdf · Jon Abel's link" does in Activity. A case opens its page, and so does a provider that has an ID in an event that did not remove it. An account and an organization are text: People takes no address in its route, and Organizations has no page for one organization.
- **Address and browser.** The address is `ip` in the last place of the row, and the place is empty where the event has none. Where the list is 80 rem wide, which is a window of 1536 px with the details closed, the row has a sixth place: the browser and the system that the interface recognises in `user_agent`, "Firefox on Linux" or "An unknown browser", by the rule of [section 15.31](#1531-sign-in-and-security). At every other width the browser is in the details. The text that was sent is in the details alone. **0.38.** An event that Parcel wrote by itself has no `user_agent`: its place in the row is empty and its details have no "Browser", as with the address. "An unknown browser" is for text that was sent and that the interface does not recognise.
- **No tone and no rank.** A row has no status colour and no icon for its action. A sign-in is not good news and a suspension is not an alarm here, and the page ranks nothing.
- **Current row.** The row whose details are open has the ground `accent-subtle`, which is ink in this scope. **0.38.** Its text keeps `text-primary` and `text-secondary`. The ground alone marks it: ink as `accent-text` on that ground makes the row that is being read look disabled.

**Words.** A sentence-case phrase for each of the 45 actions, in the patterns of Activity: a person's act starts with its verb in the past, and an act of Parcel names the thing first, except where the History of a case already has other words. The words go into `web/src/api/audit.ts` beside the others. An action that the interface does not know falls back to its identifier in sentence case, and a value that it does not know is shown as it was sent, in `code-small`.

*An administrator and a person's account.* The target is the account's email address.

| Action | Plain words | After the target |
| --- | --- | --- |
| `account.look_up` | "Looked up account". With `found` false: "Looked up an address with no account" | Nothing. With `found` false the target reads "Address not recorded" in `text-secondary`, because the server keeps no address that has no account |
| `account.sessions_revoke` | "Signed account out everywhere" | "3 sessions ended", "1 session ended" or "no session was open", from `ended_sessions` |
| `account.two_step_reset` | "Reset two-step sign-in" | What was removed, from `methods`: "authenticator app, passkeys, recovery codes". With none: "nothing was set up" |
| `account.recovery_link_create` | "Created recovery link". With `replaced` true: "Replaced recovery link" | Nothing |
| `account.recovery_link_revoke` | "Revoked recovery link" | Nothing |
| `account.organization_limit_update` | "Changed organization limit" | "5 to 2". A null is the default: "default of 5 to 2", "2 to default of 5" |
| `account.disable` | "Disabled account" | "suspension of olive Org", from `organization`, where the event has one |
| `account.enable` | "Enabled account" | "suspension of olive Org lifted" |

*A person and their own account.* The actor and the target are the same person.

| Action | Plain words | After the target |
| --- | --- | --- |
| `account.register` | "Created account" | "password" or the provider's name, from `method` and `provider`. With `instance_admin` true also, after its own " · ": "first account, administrator of the instance" |
| `account.login` | "Signed in" | The method, and the second step after "then": "password", "password, then authenticator app", "password, then passkey", "password, then recovery code", "passkey", "Keycloak" |
| `account.password_change` | "Changed password" | With `replaced_recovery_link_password` true: "replaced the password from a recovery link" |
| `account.sessions_end` | "Signed out all other sessions" | "2 sessions ended" or "no other session was open". With `at_sign_in` true it starts "at sign-in, " |
| `account.passkey_add`, `account.passkey_remove` | "Added passkey", "Removed passkey" | The passkey's name in quotes: "Laptop" |
| `account.authenticator_app_add`, `account.authenticator_app_remove` | "Added authenticator app", "Removed authenticator app" | Nothing |
| `account.recovery_codes_create` | "Created recovery codes" | Nothing |
| `account.provider_connect`, `account.provider_disconnect` | "Connected sign-in provider", "Disconnected sign-in provider" | "Keycloak, as mira@keycloak.example", from `provider` and `signed_in_as` |
| `account.recovery_link_use` | "Used recovery link" | "created by Mira Chen", from `issued_by_name` |

*Parcel and a person's account.* The actor is "Parcel".

| Action | Plain words | After the target |
| --- | --- | --- |
| `account.two_step_wait` | "Too many wrong codes" | "5 wrong codes", from `wrong_codes` |
| `account.recovery_link_expire` | "Recovery link expired" | "not used" |

*Reads of this log.*

| Action | Plain words | In place of the target |
| --- | --- | --- |
| `audit.read` | "Read the audit log" | The filters in words, joined by " · ", in the order action, "by one person", "about one account" (or case, organization or provider), "from" and "until" with their times, and "older than" with the time of `older_than`. With none of them: "no filter". The name "Audit log of the instance" is not repeated |

*Sign-in providers.* The target is the provider's name, or its issuer in mono for a test before the first save.

| Action | Plain words | After the target |
| --- | --- | --- |
| `identity_provider.create` | "Added sign-in provider" | Nothing |
| `identity_provider.update` | "Changed sign-in provider". Where `enabled` alone differs: "Turned on sign-in provider" or "Turned off sign-in provider" | "was Keycloak" after a new name, and "new client secret" with `client_secret_changed` true |
| `identity_provider.delete` | "Removed sign-in provider" | "2 accounts were connected", "1 account was connected" or "no account was connected", from `accounts` |
| `identity_provider.test` | "Tested sign-in provider" | "passed", or what failed, from `result` |

`result` is "passed" or the reason of the first check that failed. The row says it in a few words, and the provider's page has the server's sentence: "provider did not answer" (`unreachable`), "private address or no HTTPS" (`private_address`), "issuer does not match" (`issuer_mismatch`), "no usable addresses" (`unusable_endpoints`), "no PKCE with S256" (`pkce_unsupported`), "no client authentication that Parcel supports" (`client_auth_unknown`), "no signing keys" (`no_signing_keys`), "client refused" (`client_refused`) and "client not confirmed" (`client_not_checked`).

*Moderation.* The words are those of the History of a case ([section 15.19](#1519-moderation)). The target is the key of the case's object in mono, and for `moderation.lift_suspension` the name of the organization. Both open the case.

| Action | Plain words | After the target |
| --- | --- | --- |
| `moderation.dismiss`, `moderation.quarantine`, `moderation.remove` | "Dismissed case", "Quarantined object", "Removed object" | The organization's name, from `organization` |
| `moderation.suspend_owner` | "Suspended organization" | The organization's name, and with `disable_accounts` true: "owners' accounts disabled" |
| `moderation.lift_suspension` | "Lifted suspension" | "2 accounts enabled", from `enabled_accounts`, where it has any |
| `moderation.place_hold`, `moderation.release_hold` | "Placed legal hold", "Released legal hold" | The organization's name |
| `moderation.policy_update` | By an administrator: "Changed moderation policy". By Parcel: "Moderation policy changed" | By Parcel: "at the start of the server" |
| `moderation.hash_scan_attest`, `moderation.hash_scan_withdraw` | "Gave attestation", "Withdrew attestation" | The service: "Cloudflare's CSAM Scanning Tool" for `cloudflare_csam` |
| `moderation.report` | "Received report". The actor is "Abuse report form" | The category, by its label of section 15.19 |
| `moderation.case_open` | "Opened case" | "from a report" or "from a scanner", then " · " and the category by its label |
| `moderation.file_changed` | "Object changed at its source" | "now 5 B", from `size` |

*Organizations and the configuration.* These are whole sentences that take the place of the words and the target together, as a quota event does in Activity. Each names its organization, because this log has all of them.

| Action | Sentence | After it |
| --- | --- | --- |
| `organization.quota_update` | "Quotas allowed for olive Org changed" | Nothing |
| `organization.uploads_end` | "Ended 14 running uploads of olive Org", "Ended 1 running upload of olive Org" | Nothing |
| `organization.recount` | "Counted the use of olive Org again" | "2 of 14 buckets were wrong" or "none of 14 buckets was wrong". With `finished` false: "stopped after 6 buckets, 1 was wrong" or "stopped after 6 buckets, none was wrong" |
| `instance.quota_update` | By `kind`: "Default quotas for organizations changed" (`team`), "Default quotas for personal organizations changed" (`personal`), "Marks of the quota notices changed" (`notices`) | For the marks: "75%, 90%, 100% to 60%, 95%, 100%" |
| `attachments.endpoints_update` | "Endpoints for attached buckets changed" | Nothing |

The actor of the last two, and of "Moderation policy changed", is "Parcel". The server found another configuration when it started, and it knows nobody who changed it. The details say so in one sentence: "Parcel read this from the server's configuration when it started. No administrator is named, because the change was made outside Parcel." In an organization's Activity `instance.quota_update` keeps its sentence with the host, "Default quotas of storage.acme.dev changed".

**Filters.** The form of Activity: in one row above the list from 73 rem of the list's width, and behind the button "Filters (2)" below that, in a panel. Nothing is sent before "Apply". "Apply" without a change sends nothing.

| Control | It offers | It sends |
| --- | --- | --- |
| Action | A combobox with headed groups, below. Typing narrows it. Nobody types an identifier | `action`, or `action_prefix` for a row that begins with "All" |
| Account | An email address and "Find account", below | `resource_type=account` with `resource_id`, or `actor_id` |
| From (UTC), Until (UTC) | The two fields of Activity. An event at "From" is in, and one at "Until" is out. "Until" before "From" says "Until is before From." beside the field, and nothing is sent | `since`, `until` |

The applied filters stand as chips under the form, each with a `close` that removes it. A chip reads as its control does: "Sign-ins", "All moderation events", "About jon@acme.dev", "By Mira Chen", "From 29 Dec 2026, 09:00 UTC".

*The groups of "Action".* The first row is "All events" and sends nothing. A group whose actions share a start gets a row for all of them, and the server compares that start as text.

| Heading | Row for the group | It sends | Single actions under it |
| --- | --- | --- | --- |
| Accounts | "All account events" | `action_prefix=account.` | The 22 of the three account tables above, by their plain words |
| | "Sign-ins" | `action=account.login` | It is the action "Signed in" under the name of its filter, moved up to the second place so that it is found without typing |
| | "All recovery link events" | `action_prefix=account.recovery_link_` | |
| Sign-in providers | "All provider events" | `action_prefix=identity_provider.` | 4 |
| Moderation | "All moderation events" | `action_prefix=moderation.` | 13 |
| Organizations | "All organization events" | `action_prefix=organization.` | 3 |
| Configuration | None | | "Default quotas changed" (`action=instance.quota_update`) and "Endpoints for attached buckets changed" (`action=attachments.endpoints_update`) |
| Reads of this log | "All reads of this log" | `action_prefix=audit.` | None. It is one action |

- **"Configuration" has no row for all of it.** The request takes one action or one start, and the three events of the configuration begin with `instance.`, `attachments.` and `moderation.`. The page does not load two lists and merge them, and it never filters a loaded page and shows the rest as complete. "Changed moderation policy" stands under Moderation and finds both the administrators' changes and Parcel's. Question 58 (b).
- **A type of target alone is no control.** Each type is one of the groups above.

*A person.* The request wants an ID, and nobody types one. There are two ways to it.

- **From an event.** The details of an event have "Show only events by Mira Chen" where the actor has an ID, and "Show only events about jon@acme.dev" where the target has one. The second names whatever the target is: an account, a case, an organization or a provider. A press is an "Apply": the chip is added to the filters that are set, and one request follows.
- **By email address.** "Account" is the search of People, with its rules: the whole address, no suggestions, no search while typing, and a field that asks the browser to save nothing. "Find account" sends `GET /admin/accounts`, which is recorded as `account.look_up`. Under the field: "Enter the whole address. Finding an account is recorded as well." A found account takes the place of the field, as its address with a `close` in the form of a chip, and under it a choice of two: "About this account", which is chosen, and "Done by this person". "Apply" then sends the list. So the two requests have a press each. "No account has the address jon@acme.dev." stands under the field as on People, and a search that was refused or failed is never sent again by itself.
- **Parcel has no ID.** Its events are found by their action.
- Both chips can be set together, "By Mira Chen" and "About jon@acme.dev": what one administrator did to one account.

**Event details.** The inspector of Activity, titled "Event details". It docks beside the list from `lg`, is a sheet from the right at `md`, and covers the page on a phone. Opening it sends nothing.

1. The words and the target as the heading, in `title-3`, and the time under it with seconds and "UTC".
2. The "Show only" buttons, quiet, where they apply.
3. The facts, each with a copy button: "Actor" with "You" where it applies, "Actor ID", "Target", "Target ID", then the rows of the action from the table below, then "Address", "Browser", "Client", "Request ID", "Action" with the identifier in mono, and "Event ID". A fact without a value is absent.
4. "Recorded details", a closed disclosure with `metadata` as the server sent it, in `code-small`. It is there for every event, so the interface never hides a field, and a field of a newer server is readable at once.

- **"Client" is `user_agent` as it was sent,** in `code-small` under its label, with characters that cannot be seen written out, as in Activity. It comes from whoever sent the request, so it stands nowhere as a sentence and never in the row.
- A note, a notice, a statement and the name of a passkey are also text of a person. Each stands under its own `caption` label as plain text.
- No secret is in an event, and the interface adds none: a client secret reads "Changed" and nothing else.
- **0.38. Words and values.** A value in the interface's own words is `small` text: a method, a browser, a result, a category, a size, "Yes", "Off to On". `code-small` is for what a person copies as it was sent: an ID, an address, an issuer, a client ID, an endpoint, a reference, the identifier of an action and the client text. "Show only" and "Apply these filters" keep the weight of a button's label, so they read as actions and not as lines of text.
- **0.38. A change of a sentence.** "Keycloak to Company" is for short values. Where a value is a sentence, as a reason of the policy or a statement, the row has two lines, "Before" and "After", and no "to". A quota that did not change reads "Object quota none, not changed".

| Events | Rows of the action |
| --- | --- |
| Sign-ins and new accounts | "Method", "Second step", "Provider". "Administrator of the instance: Yes" for the first account |
| `account.sessions_end`, `account.sessions_revoke` | "Sessions ended" |
| `account.two_step_reset`, `account.recovery_link_use` | "Removed", the methods, or "Nothing". For a used link also "Created by", the name and the ID |
| `account.organization_limit_update` | "Before", "After" and "Default of the instance" |
| `account.disable`, `account.enable` | "Organization" and "Case", which opens the case |
| `account.provider_connect`, `account.provider_disconnect` | "Provider", "Provider ID" and "Signed in there as" |
| `identity_provider.create`, `.delete`, `.test` | "Kind" ("OpenID Connect" for `oidc`), "Issuer", "Client ID", "Connected accounts", "Result", each where the event has it |
| `identity_provider.update`, `moderation.policy_update`, `attachments.endpoints_update` | One row for each value that differs between `before` and `after`, as "Keycloak to Company", under the label that the value has on its own page. The endpoints are two lists, "Added" and "Removed". `only_trusted` reads "Listed endpoints only" or "Listed endpoints and every public address with HTTPS". For Parcel's change of the policy also "Scanners" |
| Decisions of moderation | "Organization", "Note", "Notice to the owner", "Status before" and "Owners' accounts disabled", with the labels of section 15.19. For a lifted suspension "Accounts enabled", the IDs |
| `moderation.hash_scan_attest`, `moderation.hash_scan_withdraw` | "Service", "Statement", "Attested by" and "Attested" with its time |
| `moderation.report`, `moderation.case_open`, `moderation.file_changed` | "Category", "Report reference" in `code-small`, "Source", the findings as scanner, label and time, and "Size" |
| `organization.quota_update`, `instance.quota_update` | A line for each kind, as "Storage quota none to 1 TiB" and "Object quota none to 1,000,000". For an organization also "Used then", the figures that the server counted at that moment |
| `organization.uploads_end`, `organization.recount` | "Room held" as a size and a number of objects. "Buckets counted", "Buckets that were wrong" and "Finished" |

- **What the organization reads.** Four events always tell their organization: `organization.quota_update`, `organization.uploads_end`, `moderation.suspend_owner` and `moderation.lift_suspension`. Their details end with two sentences: `olive Org reads this in its own log as "Organization suspended", by "Instance operator". No administrator is named there.` The words are those of Activity. A decision on a file and a recount tell the organization only when something changed for it, and this event does not say whether it did, so they get no such sentence. This log never shows the event of the organization itself.

*A read.* The details of `audit.read` show what was asked for, so that an administrator can tell what another one looked at.

```text
Event details                                                          ✕

Read the audit log
30 Dec 2026, 14:01:52 UTC

Show only events by Mira Chen

Actor        Mira Chen · You
Actor ID     5c1e0f6a-2b7d-4c1e-9a53-0d1f6e2a7b90
Filters
  Action     Signed in · account.login
  About      Account 0b9d44e2-91c7-4a0e-b6f2-7c3d5e8a1f04
  From       29 Dec 2026, 09:00:00 UTC
Page         Events older than 30 Dec 2026, 13:58:40 UTC
Address      203.0.113.7
Browser      Firefox on Linux
Client       Mozilla/5.0 (X11; Linux x86_64; rv:146.0) Gecko/20100101 Firefox/146.0
Request ID   0f3c6a1e9b2d4c7a
Action       audit.read
Event ID     8a0f2c44-6d1b-4e0a-8f37-2b9c5d7e1a66

▸ Recorded details                                   Apply these filters
```

- **Filters.** One row for each key of `filters`, under the labels of the form. **0.38.** "Filters" is a `caption` label and not a second heading, its rows are indented by `space-4`, and "Page" stands at the edge again, so that nothing after the filters reads as one of them. An action reads in its plain words with the identifier after it. A start reads as the name of its group, "All account events", with the start in mono, and a start that is no group is shown in mono alone. "By" and "About" are IDs in `code-small`, with the type of the target before it. With no key: "None. This read had no filter."
- **A name beside an ID** stands there when an event on screen has that ID as its actor or its target. The page asks nobody for it. The server records the IDs of a read and not the names, so without that event the row is an ID. Question 58 (a).
- **Page.** With `older_than`: "Events older than 30 Dec 2026, 13:58:40 UTC", the time to the second, and the whole value in the recorded details. It means that the read was a later page and showed events from that time or before. Without it: "The newest events".
- **"Apply these filters"** is a quiet button. It sets the form to the filters of that read, without `older_than`, and sends one request, which is the reader's own read and is recorded as theirs. It is also the way to the name behind an ID. It is absent on a read without a filter.
- The event does not say how many events were shown. The page states no number.

**States**

| State | Design |
| --- | --- |
| Loading, on opening | The filters and the line about reading are real. Under them eight skeleton rows. The page header has no time and no "Load newest events" yet |
| Loading, after "Apply", "Clear" or a chip | The rows leave at once, because they answer another question, and the skeleton takes their place. The chips show the new filters. The details close |
| Loading the newest events | The rows stay under the 2 px bar of section 13 until the answer is there. Then the list is the newest page alone, and the details close unless their event is on it |
| Loading older events | The button is pending and keeps its width. "Loading older events" is announced, then "100 older events loaded". The place in the list does not move |
| Empty | Only a log that has nothing: a 56 px neutral tile with `activity`, "No events yet" in `title-3`, and "Sign-ins, changes by administrators and changes of the configuration appear here." No button. A running instance has the sign-in of the administrator who reads, so this state is captured from a fixture |
| No results | "No events match these filters." and "Clear filters", which is a read. Under it, in `small`: "Events inside an organization are in that organization's own log." The filters and the chips stay |
| End of the list | "Load older events" is absent. In its place, in `small`: "No older events.", or "No older events match these filters." The count stays: "1,204 events loaded". The page never says "all" of a number it does not have, and names no age |
| Error on the first page | In place of the list, as section 13 says: "The events did not load.", the request ID with a copy button, and "Try again". The filters stay |
| Error on a later page | The rows stay. In the status line: "Older events did not load.", the request ID and "Try again", which asks for that page alone. **0.38.** It is one line of text with a quiet button and not the callout of section 13: the status line keeps its height and the list keeps its rows |
| A refused filter, `422` | The server's sentence with its fields, and "Clear filters". The pickers send only values that the server takes, so this is a fault of the interface |
| Too many requests, `429` | The server's sentence with the time from `Retry-After`. Nothing is sent again by itself |
| Offline | The caution callout of section 13. **0.38.** Here it reads "Connection lost. Reconnecting…" without "Showing data from": that time belongs to other requests and is local, and the list has its own in "As of". Loaded rows stay readable, and the details open. Every control that reads is disabled with the reason "Connection lost.": "Apply", "Clear", the chips, "Find account", both "Load" buttons, "Show only" and "Apply these filters". **When the connection is back nothing is sent:** the callout leaves and the list is the one that was loaded, with its time. A page that was opened offline has, in place of the list, "The events are not loaded." and the button "Load events" |
| Sign-in too old, `403` `recent_sign_in_required` | The dialog of section 15.23, over the skeleton on entering and over the rows in the middle of work. The filters, the loaded rows, the open event and the place in the list are kept. After the sign-in **the one request that was refused is sent again, once, and no other**: the first page on entering, the next page after "Load older events". A refused request wrote no event, so the press still has exactly one. Where the passkey of another account was used, the app is loaded again as that section says |
| Session ended, `401` | The session-ended dialog of section 13, with the same rule for the request that was refused |
| Permission denied, `403` `instance_admin_required` | On entering: the permission state of the instance scope, without its markers: "Only an administrator of this instance can open Audit log." and the way back. In the middle of work, for a person who was an administrator a moment ago: the rows, the filters and the details are removed from the page and from memory, and the same state shows. The next page of a list is refused like the first |
| A link from another site, a key | Nothing to draw. The app sends its requests from its own address with the session, so the server's refusals of other sites and of keys are never an answer to it |

One state is this page's own: "The events are not loaded." with "Load events". It stands wherever the first page was never asked for.

**Widths and themes**

| | Desktop, 1440 | Tablet, 1024 and 768 | Phone, 390 |
| --- | --- | --- | --- |
| Shell | The full sidebar with the row "Audit log" last | The rail, with the row's name as its tooltip | The menu "Instance navigation" in the page header, with "Audit log" last |
| Page header | The breadcrumb, then "As of 14:02:11 UTC" and "Load newest events" at the right | The same | The breadcrumb is "Audit log" alone. The time and the button stand under it, the button at full width |
| Filters | In one row above the list while the list is 73 rem wide. With the details docked the list is narrower, and the row becomes the button "Filters (2)" | The button "Filters (2)", which opens the panel from the right | The button at full width. The panel is a sheet from the bottom edge with "Apply" and "Clear" pinned above the safe area, and every field at full width |
| Chips | One row under the form | They wrap | They wrap, and each is 44 px high |
| The line about reading | One or two lines | Two lines | Four lines at most. It is never cut and never behind a "More" |
| Rows | Five places, also with the details docked. Six, with the browser, where the list is 80 rem wide | Five places at 1024 with the details closed. Below 45 rem of the list's width, which is 768 and 1024 with the details docked, two lines: the time and the actor, then the words and the target. The address is in the details | Two lines, as on the tablet. "You" stays beside the name. A key and an address break anywhere and never push the row wider |
| Event details | Docked beside the list, which keeps 608 px | Docked at 1024, a sheet from the right over a scrim at 768 | It covers the page, with its close button at the top, and the browser's Back closes it without a change of the address. "Show only" and "Apply these filters" are at full width |
| Status line | The count at the left, "Load older events" or the end sentence at the right | The same | The count, and under it the button at full width |
| Skeleton | Eight rows of five places | Eight rows, of two lines below 45 rem | Eight rows of two lines |
| Empty, no results, not loaded, error on the first page | In the place of the list, left aligned at the gutter, in a column of `--pc-layout-content-form` | The same | The width less the gutters, and the button at full width |
| Error on a later page, end of the list | In the status line, at the right of the count | The same | Under the count. "Try again" at full width |
| Offline | The callout under the page header, above the filters | The same | The same. The disabled buttons keep their places |
| Permission denied | The state of the instance scope, which has no scope bar and no sidebar | The same | The same |
| Sign in again | The dialog of section 15.23 | The same | Its sheet from the bottom edge |

- **Light and dark** differ in tokens alone, and the scope keeps ink as its accent in both. The scope bar is `caution-subtle`, the day headings are `bg-sunken`, the hairline under a row is `border-subtle`, the current row is `accent-subtle`, and "You", the times and the line about reading are `text-secondary`, which the [contrast report](contrast.md) holds at 4.5:1 on every ground that a row can sit on. No row has a tone in either theme.
- At 320 px and at 200% zoom nothing scrolls sideways. **0.38.** A date and a time each stay whole: "13:58:40 UTC" and "30 Dec 2026" never break, and a date with its time breaks only after the comma.
- **0.38. One scroll in a small window.** On a phone, and in every window less than 40 rem high, the page scrolls as one: the filters, the chips and the line about reading leave with the rows, the day headings stay sticky, and the status line ends the list. Elsewhere the list scrolls under them. With its own scroll the list was a strip of 96 px at 200% zoom before any chip was set.
- **0.38.** In a row of two lines the words and the target share one line, also where the target is a link. A link gets its 24 px or 44 px from padding that leaves the line as it is. The rows keep the gutter of the day headings at every width.

- **Motion.** Nothing new moves. Rows arrive without a slide, and the details open as in Activity.
- **Accessibility.** The list is a list of buttons under day headings, as in Activity, and a row is named by its whole line: "13:58:40 UTC, Mira Chen, you, Signed in, mira@acme.dev, password, then authenticator app". `Enter` opens the details, focus moves to their heading, and `Esc` closes them and returns it to the row. The line about reading is plain text before the list in the reading order, and it is not announced again after a load. The results of a load are status messages: "100 events loaded", "No events match these filters", "100 older events loaded". The time of the list is text beside its button. "Find account" follows People: the found account is announced, and "No account has the address" is tied to the field. Every target is at least 24 px, and 44 px on a phone.
- **Fixtures.** Invented names, addresses of `example.org` and `acme.dev`, and IP addresses from the documentation ranges, as section 17.1 rules. A capture of this page shows no real person.

**Not here:** an export, whose every page would be a read and whose file would carry every address out of Parcel, and which waits for the decision on how long events are kept; a list that follows new events by itself; a count of all events, which the server does not give; a severity or a colour for an event; a search in free text; a filter by project, which the server refuses; a filter for the events of Parcel alone, which have no ID; a filter in the address, or a link from another page that carries one; rows of an organization's own events; a way to delete or change an event; runs of the same event folded into one row; and a link from People to this log.

---

## 16. Implementation notes

These are the constraints the design needs. Where a mechanism is an engineering choice, it is marked for the feasibility review.

### 16.1 Packages

```text
packages/
  brand/     supplied artwork, fonts and brand colour data. Owned by the branding thread
  tokens/    tokens.json, the builder, the colour functions, and the generated tokens.css and accent.json
  ui/        Icon registry, components, patterns (table, inspector, route line, transfers dock, states)
web/         routes and features. Imports from packages/ui only
```

- `web/` never imports `react-aria-components` directly for a component that `packages/ui` already wraps.
- A new pattern that appears on a second screen moves into `packages/ui`.

### 16.2 Styling

- One stylesheet per component, using only `--pc-*` properties. Proposed: CSS Modules. For the feasibility review.
- Select React Aria state with its data attributes. Do not invent parallel state classes.
- No colour, radius, duration, shadow or z-index literal outside `packages/tokens`. A lint rule should enforce this.
- Layout uses logical properties and `gap`. No margins on a component's own root; the parent sets spacing.
- Global layers in this order: reset, tokens, base elements, components, utilities.
- Units: `rem` for font sizes, line heights, control and row heights, icons, tiles, layout widths and breakpoints, so the interface follows the font size set in the browser. `px` for spacing, radius, borders, the focus ring, shadows and motion distances. `tokens.json` holds plain numbers and `packages/tokens/scripts/build.ts` writes the unit.

### 16.3 Root attributes

| Attribute | Values | Set by |
| --- | --- | --- |
| `data-theme` | `light`, `dark`, `oled`, `contrast-light`, `contrast-dark`, `lunar`, `lamplight` | Head script, then the appearance setting |
| `data-density` | `comfortable`, `compact` | Appearance setting |
| `data-motion` | `full`, `reduced`, or absent for System | Appearance setting |
| `data-scope` | `project`, `organization`, `account`, `instance` | Router |
| inline `--pc-accent-*`, `--pc-focus` | Derived values | Custom accent, and the `ink` preset in the instance scope |

The head script is small, inline, carries the page's nonce and has no dependencies. It reads one stored preference object (`parcel.preferences`) and sets these before first paint. Preferences belong to this browser and are not synced to the account.

### 16.4 Questions for the feasibility review

1. Table engine: how React Aria's collection components and TanStack Table share ownership of selection, sorting and column state, and which one owns virtualisation.
2. Context menus: the mechanism for opening a row's menu at the pointer while keeping one source of menu items.
3. Whether public pages are rendered on the server so they work without JavaScript, as sections 15.10 and 15.11 require.
4. Preview safety: the sandboxing and headers that guarantee stored HTML and SVG are never executed on the workspace origin.
5. Resumable transfers: what survives a page reload, and what the dock can truthfully show.
6. The size and loading strategy of the icon registry.
7. Chart library, given the requirements in section 15.12.
8. Whether type and control-height tokens move from pixels to `rem`, so that the browser's default font size is honoured as well as zoom. Answered: they moved in version 0.2.
9. The technique for the two-piece stage button in section 15.1, with one focus ring and one hit area.
10. The report page of section 15.20. Its address: `/report` if that slug can be reserved, otherwise a one-letter path like `/d` and `/s`. How it is sent without JavaScript, given that `POST /abuse-reports` takes JSON and the server checks the request's origin. How `retention_days` reaches the template. And the forms of link it accepts: today only an object's address on the content origin, while the threat model requires the address of a share link, a release and a package before those pages ship. Answered: `/report` on the app's address, rendered by the server, sent as an ordinary form that gets HTML back, with the origin check kept. The server reads `retention_days` for each page. It accepts `/c/{bucket ID}/{key}` on any host of the instance.
11. The reach line of section 15.19 is derived in the interface from `file.state`, `file.visibility`, `organization.suspended` and `public_without_scan`. Whether the case should carry it from the server, which knows the real answer for every serving path. Answered: yes. Every case has `reach`, and the interface derives nothing.
12. The queue. One category per request and one order, newest first, are what the API offers. Asked for: several categories in one request, an order by age for the oldest open case, a filter for cases on legal hold, and finding a case by the reference a reporter quotes. Answered: all four exist, the default order is most severe first, and the server owns `severity`.
13. A list of an organization's objects by moderation state, so that the project overview can show flagged and quarantined objects under "Needs attention". Answered: `GET /orgs/{org}/projects/{project}/restricted-objects`, for one project. Section 15.24.
14. Whether the content origin answers a browser with a small page for `503` `awaiting_scan` and for `404`, as sketched at the end of section 15.20, or keeps the problem document for every client. Answered: a browser gets a notice, every other client the problem document. Section 15.22.
15. A check of a recent sign-in before the instance scope, and an answer at sign-in that tells a disabled account from a wrong password after the right password was given. Open decisions 8 and 9. Answered: both are built. Sections 15.23 and 15.1.
16. Whether an attestation may be given on this instance. The owner ruled it out on the managed instance of LunarLabs, and only a sentence in ADR 0007 said so: `PATCH /admin/moderation/policy` took an attestation on every instance. Asked for: a setting in the server's configuration that forbids it, a field of `GET /admin/moderation/policy` that says whether one may be given, and a refusal with a stable code. Answered: `PARCEL_CLOUDFLARE_ATTESTATION` is `forbidden` by default or `permitted`. The policy carries `attestation_permitted` and `attestation_reason`, and attesting while it is forbidden answers `409` `attestation_forbidden`. An attestation from before stays readable, opens nothing and can be withdrawn. "Give attestation" follows the field.
17. The number of public buckets and of the organizations that own them, for administrators of the instance, for the "What closes" block of section 15.19. And whether the server can answer a change to the policy without saving it, with the `exposure` it would produce, so that the review need not speak in conditions. Answered: `GET /admin/moderation/summary` has `public_buckets` and `public_bucket_organizations`. `POST /admin/moderation/policy/dry-run` takes the body of the change, saves nothing, and answers with the state before and after for public buckets, signed links, previews and the attestation, with the buckets, organizations and files that open and close, and with the time of the saved policy. The block is now "Sharing after this change".
18. Whether a member can read in advance that public buckets, or signed download links and previews, are closed on the instance: two yes or no values and no reason. A member learned it from the refusal, and section 13 asks that a policy which blocks an action is explained before the person tries. Answered: `GET /auth/config` has `public_sharing` with `public_links` and `signed_links`. The question was wrong about previews: they are for signed-in members and no setting closes them.

The answers to questions 10 to 15 are in the [moderation feasibility review](reviews/opus-feasibility-moderation.md). Those to questions 16 to 18 are in [ADR 0007](../adr/0007-content-moderation.md) and in `packages/contracts/openapi.yaml`; no review document was written for them.

**Phase 2, asked in version 0.8.** The briefs of sections 15.25 to 15.36 were written before their API. Each question says what the design assumes until it is answered.

19. **The share link as a resource.** Answered by the contract for most of it: `url` and `file_url` from the server, `status`, `expires_at`, `max_downloads`, `downloads`, `password_protected`, `show_sender`, `embed`, the object's bucket, key, size, type and moderation state. Still asked: one value that says whether a link is served now, so that the interface stops reading three values in an order of its own, as `reach` did for a case. A search over name and address and filters for status, password and creator in the list, which today takes a cursor and nothing else. The creator as an actor with a kind, so that a link made by an upload key names the key. Until then: the status table of section 15.25, a filter over loaded rows, and a person's name or a dash. Answered: a link carries `reach`, from the rules that serve it: `open`, `awaiting_scan`, `scan_delayed`, `under_review`, `quarantined`, `sharing_closed` or `ended`. `ended` means that `status` says why. The list takes `search` (a part of the key, or the address), `status`, `password_protected`, `created_by`, `bucket_id` and `key`; they combine, and `created_by` is one id. `created_by` is an actor with `type` `user` or `api_key`, so an upload names its key. The visitor's page still names the person. The status table and the filter of section 15.25 can follow.
20. **Which setting closes share links.** Answered: they follow `public_sharing.signed_links`, and a link waits for its scan as a signed link does.
21. **The page of a link.** Answered: `/s/{link}` on the content address, with `/raw`, `/download` and `/oembed`; the form field `password`, a cookie for one hour, `410` with three codes, `404` for an unknown link and a blocked file alike. Still asked: how Archivo and Inter reach a page on the content address, which is open decision 14 once more. Whether a PDF can be displayed. The SHA-256 and the tile on the page, which the server's first template does not have, and its `h1`, which the brief sets in `title-1`. What an instance with no content address does with share links. Answered: the content address serves the two fonts and the favicon itself, under the versioned paths of the report page, and the policy of the page allows fonts from its own address and nothing else new. The notices of section 15.22 keep the system font, as written there. The server's template now has the 40 px tile, the `h1` in `title-1`, the facts in `small`, "Open original", the SHA-256 and the 960 px column. One difference stays: a long name is shown whole, because its lines cannot be counted without a script and a stranger should see the whole name before a download. A PDF is not displayed on the page: that needs a frame, which the policy forbids. It gets the download page, and `/raw` opens it in the browser. Without a content address, links are on the address of the app: the page, its pictures and its players work, and opening `/raw` downloads.
22. **What a download limit counts.** Answered: `downloads` counts every time the content was sent, previews included, and a link with a limit shows no preview. Still asked: whether the ranges of one playback of a video count once. Answered: yes, they count once. A request counts when it asks for the file from its first byte. What a player loads later, after a jump or as it goes on, does not count, and neither does a request for the first two bytes alone, with which Safari starts. Tested, and tried with a player: a video with three jumps counted once in Chromium and Firefox. Safari was not tried. Playing it again later may count again. A link with a limit always sends the whole file, so it cannot be fetched in parts.
23. **Numbers for a link's page.** Asked: the time of the last download, the number of refused passwords, and a count per day or none. And whether Parcel keeps anything about a visitor of a share link. Assumed: counts only, and the line that says so is shown once the server confirms it. Answered: `last_downloaded_at` is the time `downloads` last went up, and null before that. Refused passwords are not counted: the event `share.password_limit_reached` in the link's history says that someone is guessing, at most once an hour, and a number would grow with every typing mistake. There is no count per day; it belongs to analytics in Phase 6. Confirmed: Parcel keeps nothing about a visitor with the link, so the line "Parcel does not record who downloaded." is true. The operator's request log has the address of every client and not which link it opened.
24. **Revocation.** Answered: it works at once and can be undone for ten minutes. The design follows, with Undo in the toast and "Restore link" on the row.
25. **Addresses.** A link's address is the server's and cannot be chosen. Whether an address of the owner's choice is wanted is open decision 22.
26. **Link previews.** Answered: title, description and colour, or none; never for a link with a password, and no picture for a link with a limit. Still asked: what a link gets when `embed` is left out of the request. The dialogs always send it. Answered: a link without `embed` in the request gets a preview with the file's name. `null` turns it off.
27. **A link and its object.** Answered: a link follows its object and ends when the object is deleted. Still asked: the number of links that open an object, for the two confirmations of section 15.25. Answered: the list with `bucket_id`, `key` and `status=active` is the links that open an object, and their number is the length of the list. With `limit=200`, a `next_cursor` means more than 200. The person needs `share:read`; without it the line is absent. Version 0.9: the whole number needs `shares.read.all`. With `shares.read.own` the list holds the person's own links, and the line says "of your share links".
28. **Quick shares and snippets.** Answered: one request uploads a file or text and returns the link, with a random or a kept name, and it never replaces anything. Still asked: a folder for these uploads, which today go to the top of the bucket. Sharing settings of a project, so that the bucket and the defaults are not kept in each browser. A file name from the date and time. Answered: `folder` puts an upload into a folder, also in the ShareX file. It sorts and is no limit for the key. A name from the date is the client's: it sends `naming=original` and `filename`, since only it knows the person's time zone, and a taken name answers `412` `object_exists`. Settings for a project are not built. Until the owner asks for them, the choice stays in the browser and the popover says so. Version 0.9: the owner asked, and they are built for the organization and the project. `date_pattern` is a folder by date in UTC. [Section 15.37](#1537-sharing-policy-and-settings).
29. **Upload keys.** Answered: `bucket_id` on an API key, the scope `share:upload`, and a request that returns the ShareX configuration with its key. The upload options travel in that file and are not kept with the key. Still asked: whether creating an API key accepts an `Idempotency-Key`, as the ShareX request does. An address with which a device can delete its own upload is not offered and not designed. Answered: yes, creating an API key accepts an `Idempotency-Key`, and so does the ShareX request. A repeat makes no second key, but it never returns the first one: it answers `409` `idempotency_secret_not_replayable`, because the secret is not stored. So the row "No answer" of section 15.27 cannot promise the same key. The text for all three tools: the key may have been created, so revoke it in the table and make a new one. Version 0.9: the scope of an upload key is `shares.create`, the lifetime of its links is kept with the key as `share_expires_in_seconds`, and options left out of the set-up follow the project's settings at each upload.
30. **Permissions.** **0.22.** Question 52 (a) takes this up after ADR 0010. `share:read`, `share:write` and `share:upload` exist. Version 0.9: they are replaced by `shares.create`, `shares.read.own`, `shares.read.all`, `shares.update.own`, `shares.update.all`, `shares.revoke.own`, `shares.revoke.all` and `shares.settings.manage`, and the list below must give the two rows of section 15.33 for them. Asked: those for teams, roles, service accounts, attaching a bucket and the organization's security setting. And a list of every permission with its area, its action and its label, so that the matrix of section 15.33 draws the server's list.
31. **S3.** A value a member can read that says whether the endpoint is on, with its address, region and addressing. The S3 access key as a credential: the access key ID readable, the secret once, a kind in the list of credentials, and what Rotate does to the pair. Answered on the branch `feat/s3-endpoint-attached-buckets`, commit `58c8f4c`, not merged: `GET /auth/config` has `s3` with `endpoint`, `region` and `addressing`, or `null` while the endpoint is off. The region is `us-east-1` and the addressing is always `path`. S3 access keys have a list of their own at `/orgs/{org}/s3-keys`. Both lists have the newest first, so the interface shows them as one table with a column "Kind". `access_key_id` is always readable and the secret is shown once. The scopes are `bucket:read`, `object:read`, `object:write` and `object:delete`, and a key can be limited to a project or a bucket. There is no rotation: the interface has no "Rotate" for these keys and says "Create a new key, then revoke this one." Creating a key while the endpoint is off answers `409` `s3_endpoint_disabled`. Section 15.28 follows this.
32. **Attached buckets.** The fields of an attach. A test that saves nothing, with named checks and their results. Whether the write test writes an object, and under which name. The state of the index: its time, its state, its error and the objects listed so far. Refresh now, new credentials, a change of mode. The refusal for a private address. The numbers for the detach confirmation: objects listed, share links, zones. And which of scanning, quotas, previews, signed URLs, share links and public visibility apply to an attached bucket. Answered on the same branch: the fields are `name`, `endpoint`, `region`, `bucket`, `prefix`, `path_style` (true unless sent), `access_key_id` and `secret_access_key`. `POST …/attached-buckets/test` saves nothing and runs three checks, `reach_endpoint`, `list_bucket` (which includes that the credentials were accepted) and `read_object`, each `passed`, `failed` or `not_run`, with a reason. There is no write test, because an attached bucket is read only and has no other mode. The refusal for a private address is the reason `private_address`, in `checks[].reason` of a test and in `errors[0].detail` of `422` `attachment_refused`; `endpoint_refused` is its sibling for an operator who allows listed endpoints only. The index is `sync_state` (`pending`, `syncing`, `ready`, `failed`), `last_error`, `synced_at`, `last_attempt_at`, `found_objects` and `skipped_objects`. Refresh is `POST {bucket}/attachment/sync`, new credentials are `PATCH {bucket}/attachment`, and a saved connection has no test of its own. Only the end of the access key ID is returned. The detach confirmation reads `object_count`, `public_base_url` and `GET {bucket}/dependents`, which counts the S3 access keys that are deleted with the bucket; there are no zones yet. What applies: scans, quarantine, reports and previews always; signed URLs and public visibility only while `shareable` is true, otherwise `403` `attachment_not_trusted`; quotas never; no SHA-256. An operator cannot turn attaching off, only narrow the endpoints. Section 15.29 follows this. Still asked: questions 47 and 48.
33. **Sign-in providers.** Whether providers are managed through the API or only in the server's configuration, which decides the form of section 15.30. Fields, a test, the redirect address. What the server hands the app after the provider, at `/login/continue` or elsewhere: the step to show and the reason for a failure. The requests of the connect step: connect after a password, create an account from a provider's sign-in, and how an invitation survives the way to the provider and back. The list of a person's connected providers, and the refusal for the last way to sign in. Whether passwords can be turned off, as a value in `/auth/config`. Whether an account made through a provider has a password. Answered on the branch `feat/sign-on-web`, commit `b854869`, not merged: providers are managed through the API, with a name, a kind (`oidc` or `google`), an issuer, a client ID and a secret that is never returned. `GET /admin/authentication` gives a new provider its redirect address before it is saved, and a test of values that are not saved runs three checks, `read_discovery`, `read_keys` and `check_client`. `GET /auth/attempt` names the step, `none`, `connect`, `connected`, `refused` or `signed_in`, with the reason of a refusal, and `DELETE /auth/attempt` drops it. The connect step connects after a password, or creates an account that takes the provider's address and has no password. An invitation's token is sent to the server when the sign-in starts. `GET /me/providers` lists a person's providers with `can_disconnect`. `/auth/config` has no value for passwords, so they cannot be turned off. Sections 15.1, 15.30 and 15.31 follow this since 0.15.
34. **Two-step sign-in.** What the sign-in answers when a second step is due, and which methods the account has. Enrolment of an authenticator app, and who draws the code to scan. Recovery codes: how many, the number left, new ones. Passkeys: registration, sign-in, and whether a passkey signs in alone. The recent sign-in before a change, with its code. The requirement of an organization: the code a member without it gets, what happens to sessions that are open when it starts, the field that tells owners whether a member has it on, and whether a provider's sign-in counts. Whether an administrator of the instance can reset a person's methods.
35. **Roles.** **0.22.** Answered in part by ADR 0010, and question 52 (b) holds what is left. Create, change and delete for custom roles. The number of members, teams and service accounts that hold a role. The refusal when a held role is deleted, with its holders. A description. A change that names the version it was made on.
36. **Teams and grants.** **0.22.** Answered in part by ADR 0010, which calls a grant "project access", and questions 52 (e) to (g) hold what is left. An invitation cannot name a team. Teams, their members and grants. For one member, the list of sources of access. For one project, everyone who reaches it with the source. Whether an invitation can name a team.
37. **Service accounts.** **0.22.** Answered in part by ADR 0010, and question 52 (h) holds what is left: there is no way to disable an account. Create, disable and delete. The actor kind in the audit log and in "Created by". Who may rotate and revoke its keys. Whether Delete revokes them.
38. **Quotas.** The organization's quota, its stored and held bytes and its object count, and totals per project. The request with which an administrator of the instance sets a quota, with the version it was made on. The default for new organizations, and whether only the configuration sets it. The code when the quota is used up, and whether the organization then reports itself as read only. **0.29.** The contract at `29f325c` answers it. What is left is question 53.

The answers to questions 19, 21 to 23 and 26 to 29 are from the server as it is built. The reasons are in [ADR 0008](../adr/0008-sharing.md), the fields in `packages/contracts/openapi.yaml`.

The three things version 0.8 left for the owner were decided on 2026-12-27, and the server built them the same day:

| Asked in 0.8 | Decided | Briefed in |
| --- | --- | --- |
| Whether a project needs sharing settings on the server | Yes, for the organization and the project: bucket, lifetime, who can open a link, names, folder and password. The organization sets limits and says whether projects and members may choose differently. A project may be stricter | [Section 15.37](#1537-sharing-policy-and-settings) |
| Whether links from upload tools end by themselves | Yes. A link ends after 30 days unless a setting, a key or the request says otherwise. A permanent link stays possible where the longest lifetime is "No limit". Expiry deletes no object | Sections 15.37, 15.27 and 15.13 |
| Whether every member who may write links may change and revoke the links of others | No. Eight permissions tell a person's own links from everyone's, and every change or revocation of someone else's link is in the audit log | Sections 15.25, 15.33 and 15.16 |

**Sharing settings and ownership, asked in version 0.9.** Sections 15.25 to 15.27 and 15.37 follow the contract as it stood at the end of 2026-12-27. These are what it does not answer.

39. **Links by owner.** The list filters `created_by`, which is one actor: the links a person made by hand, or the links of one key. Asked: a filter for `owner`, so that a person's name also lists what their keys made and "Me" is complete. Until then the menu is "Owner", sends `created_by`, and says in one line what a name lists.
40. **What a person may choose, as values.** The longest lifetime the caller may ask for, the most open visibility, and whether names and folders are fixed follow from five values of `effective`. The interface applies the two sentences of section 15.37. Asked: these as fields of the project's answer, and for a key the lifetime it gets now, so that no screen compares a key's period with a limit.
41. **What the level above holds.** A project's answer has its own values and what applies. Asked: the value each rule falls back to, so that the first option of a select always names it, and "This project's own value is not used" can sit beside the value that is. Until then the option reads "acme's value" without a value once the project has its own.
42. **A change that names what it was made on.** The settings carry `updated_at`. Asked: `expected_updated_at` on both changes with `409` and the current settings, as the moderation policy has, and a dry run with the numbers a review should show: the projects whose own values a change stops using, and the keys whose lifetime is above a new limit. Until then the page reads the settings again before the review, and the review counts nothing.
43. **The history of a link for its owner.** History is read from the audit log, which needs `audit:read`. A Developer owns links and cannot read what happened to them. Asked: the events of one link for a person who may read the link. Until then History needs `audit:read`, and `revoked_by` on the link is what an owner without it sees.
44. **Acts on someone else's link, found.** `administrative` is in the event's details. Asked: a filter for it in the audit log, so that an owner of the organization can list every such act. Until then the plain words differ, and the action filter narrows to edits, revocations and restores.
45. **The bucket of an organization.** `default_bucket_id` can be set on the organization and counts only in the project that holds that bucket. The organization's page has no control for it. Asked: whether it belongs at that level at all.
46. **A lifetime the lists do not hold.** The server takes any period from a minute to ten years. Asked: nothing. Recorded so that nobody adds a free field: the selects offer the periods of section 15.37 and show any other value the server holds in words.
47. **Share links to attached objects.** Asked: whether a share link to an object of an attached bucket follows `shareable` as a signed URL does, which refusal a create gets when it is false, and what the links of a bucket do when the operator withdraws the trust. And for a public bucket whose trust is withdrawn: whether `public_base_url` is `null`. Answered, and built and tested on a trial merge of both branches: it follows `shareable`, which is true while the operator trusts the endpoint and `share_attached_files` of the bucket, or else of its project, allows it. Until somebody with `shares.settings.manage` turns that on it is off, and an organization cannot turn it on for all projects. Otherwise a create gets `403`, with `attachment_not_trusted` or `attachment_sharing_off`. When either ends, the links stop serving but do not end: `status` stays, `reach` is `members_only`, no download is counted, and the same links open again when both hold again, unless their time ran out meanwhile. A visitor gets "Not available", the same `404` as for a missing file, on share links and signed URLs: no visitor can act on the reason. `public_base_url` is `null` while `visibility` stays `public`. An upload with a link and a ShareX configuration for an attached bucket get `409` `bucket_read_only`. `members_only` needs a word in the list of links. Section 15.37 needs two more rules: `share_attached_files` for a project and a bucket, and `require_revocable_links` for an organization, which a project can only turn on. With the second one, creating a signed URL gets `403` `presigned_links_off`, and those from before stop working. A signed URL for a download also needs `shares.create` now, for every bucket, and one for an upload still needs `object:write` alone. Without the right it gets `403` `permission_denied`, so viewers should not be offered "Create signed URL". **0.13.** Briefed: the two rules, the bucket's own choice and the form "Create signed URL" in [section 15.37](#1537-sharing-policy-and-settings), the label "Members only" in [section 15.25](#1525-sharing) and the second reason in [section 15.29](#1529-attached-buckets).
48. **What a detach ends, counted.** Asked: the share links to the bucket's objects and the API keys limited to the bucket, as further counts of `dependents`. Answered, and built and tested on the same trial merge: `getBucketDependents` holds `s3_keys`, `api_keys` and `share_links`. The keys are those that work, neither revoked nor expired. The links are those that have not ended, also while `shareable` is false. A detach deletes all of them. The dialog of section 15.29 draws a line for each count that is there.
49. **What a visitor of a stopped signed URL reads.** The sharing settings can stop a signed URL that exists: `403` with `presigned_links_off`, `unprotected_links_off` or `object_password_protected`. As built on 27 Dec 2026 a browser gets the problem document for these, and not a notice page. Asked: the notice of [section 15.22](#1522-closed-links) for a browser, with a sentence that gives a visitor no reason they cannot act on. Until then no page is briefed for it. Answered, built and tested: yes, a browser gets a fourth notice in the layout of section 15.22, with `403`, the heading "This link no longer works", the sentence "Ask whoever sent it for a new one." and no link. These are the words section 15.22 drafted for decision 15. The page is the same, byte for byte, for all these codes, so it never says which rule applied, that a password exists or what the file is called. A program still gets the problem document with its code, which tells whoever holds a valid signed URL the reason. A signed upload always gets the problem document. A signed URL that has more time left than a shortened limit allows answers `403` `share_policy_violation` and gets the same page. The owner closed decision 15 with yes: an expired or wrong signature gets this page too, because the visitor can do the same thing. A preview address is not a link to share and keeps the problem document.
50. **0.19. What the pages of two-step sign-in still need.** Read against the contract on the branch `feat/sign-on`, commit `addc9f8`, not merged. Asked: (a) the reason beside `can_remove` false, and for a passkey with `usable` false the reason as well, since the interface now reads both from the rest of the page; (b) a way to mark a reset and a wait after wrong codes as shown, or both on `Me`, so that a notice opens the page once for the account and the sign-in needs no second read; (c) a refusal for an administrator who resets their own account, which the server allows today; (d) a request that reads the records of look-ups and resets, which today are in the database only; (e) `ended_sessions` in the answers of the two removals, which answer `204`; (f) a way back for an account whose only passkey is lost, which a reset refuses. Until then: the reasons follow sections 15.31 and 15.38, the browser remembers which notice it showed, the page "People" offers no reset of one's own account and links to no audit log, and a removal names no number. **0.20.** Read again at `f337363`. (c) is answered: the server refuses with `403` `self_reset`, and section 15.38 hides the button. (e) is answered: both removals answer with `ended_sessions`, which also counts the sessions that added the method, so a removal names the number and the sentences of section 15.31 name both kinds of session. (b) is answered and being built: `GET /me/two-step` gains `notice_pending`, and one request marks the reset and the wait after wrong codes as shown. Neither was in the contract when this version was written, so section 15.31 gives the request no path, and the name of the field can still change. Asked with it: a newer reset or wait makes `notice_pending` true again. The browser remembers no notice any more. (a), (d) and (f) stand. **0.21.** Read again at `859beca`, after the final security review of the sign-on fixes (N25, N26, N29). (b) is in the contract: `notice_pending` and `POST /me/two-step/notices/seen`. Two things follow that review and were not in the contract yet: `through` in the body of that request, and `reset_at` that is set again while two-step sign-in is off. **0.33.** (f) is answered by the owner on 28 Dec 2026: a recovery link that an administrator creates ([section 15.39](#1539-recovery-link)). (a) and (d) stand.
51. **0.21. Ending every other session at once.** The contract at `859beca` has `GET /me/sessions` and `DELETE /me/sessions/{session_id}`, and no request for all of them. Asked: one request that ends every session of the account but the one that asks. Answered: yes. The server adds `DELETE /me/sessions`, which ends them in one transaction and answers `200` with `ended_sessions`. It needs a session and no recent sign-in. Section 15.31 is written for it, and it was not in the contract yet. The Sessions group of [section 15.17](#1517-account) is not built, so the result links to no list. **0.35.** The request is in the contract. The page Sessions is briefed in [section 15.40](#1540-ending-sessions), and the result links to it from the day it exists. **0.36.** That day comes with issue #69. Until then no result links to Sessions.
52. **0.22. What the pages of roles, teams and service accounts still need.** **0.23.** Read against ADR 0010 and its contract on the branch `feat/roles-teams-service-accounts` at commit `95c8f7d`, which is not merged. Sections 15.32 to 15.35 use its names. **0.24.** Brought up to date after the security review of that branch, as far as `bcefd32`: parts (f), (h), (n) and (q). **0.25.** The final commit of the branch is `bedb607`, with the same contract. **0.26.** The branch went on after the second security review and ends at `6f8c525`, with new descriptions in the contract and no new field: parts (k) and (q). Each part says what the contract answered and what is still asked of it:
    - **(a) The list of permissions.** Open. The contract has the 33 names and no group, label or order. Asked: each permission with its group, its label and its order, whether a custom role may hold it, and whether it counts in a project. Until then the interface holds the table of section 15.33. Closed: `ServiceAccountScope` and `ServiceAccountS3Scope` say what a key of a service account may carry.
    - **(b) Roles.** Closed: `holders` with `members`, `teams` and `service_accounts`, `assigned`, `description`, `updated_at`, `expected_updated_at`, and the codes `role_changed` with `current_role`, `role_in_use` and `built_in_role`. Open: the holders as a list that the dialog of a role in use can link. The server answers `409` `name_taken` for a role, a team and a service account, and the contract does not name that code.
    - **(c) What the caller may do, said in advance.** Open. The contract has one such word, `you_lead` on a team. Asked on a role, a team, a member, a service account, a key and a project access: whether the caller may change it and remove it, with the reason where not, as `can_remove` and `can_disconnect` do. For a member this covers the last owner. For a service account it covers enabling, which needs more than disabling.
    - **(d) The refusals.** Closed: `role_exceeds_your_own`, `own_access`, `access_exists`, `scopes_exceed_your_own`, `service_account_disabled`, `s3_key_revoked`, `s3_endpoint_disabled` and `limit_reached`. A key life beyond the limit, a scope of an S3 access key that its account lacks, a prefix without its slash and a role that gives nothing in a project are refused as a field in `errors`. An act that a lead may not do is `permission_denied`. Adding oneself to a team is no case of its own: it needs everything the team can do, as every add does.
    - **(e) Teams.** Closed: `member_count`, `project_count` and `you_lead` on a team, and `lead` on its member. Open: the names of each team's leads and of its first projects in the list, the organization role of each member of a team, and in a member's access whether they lead the team of a row.
    - **(f) One member's access.** Closed: `getMemberAccess` gives the organization role and every project access with its team, or none. It needs `member:read`, for one's own sources too. Open: for one project, the permissions that member has, each with its sources. And for the confirmation that removes a member: how many teams, entries of project access and keys of both kinds end. **0.24.** ADR 0010 names the first as a follow-up that is not part of this version.
    - **(g) A project's access.** Closed: `created_at` of each entry. Open: whether its list names or counts who reaches the project by organization role alone.
    - **(h) Service accounts.** Closed: `disableServiceAccount` and `enableServiceAccount`, `disabled_at`, `working_key_count` and `working_s3_key_count`, `last_used_at`, S3 access keys, the start value and the limit of a key's life, `grace_period_seconds` with its default of one day, `expires_soon` on each key, and an `Idempotency-Key` on creating and rotating. No key has the address it was last used from. **0.24.** Closed: `previous_secret_expires_at` on every key, null when no old secret works; a second rotation ends the older secret at once; and a signed URL ends with its key and answers `403` `signature_revoked`. Open: the nearest expiry of each account in the list.
    - **(i) Limits.** Open: the limit and the count in each list, so that a button can say it before the press.
    - **(j) Sending.** Closed: a session on the paths of service accounts, their keys, the notices and invitations, a sign-in from the last hour for the longest life of a key, and an `Idempotency-Key` on every create.
    - **(k) Audit.** Open: what `metadata` holds for each new event, a filter for the type of actor, and the actor of `api_key.expires_soon` and `s3_key.expires_soon`. Closed: the types of actor `service_account` and `system`. **0.26.** Closed: `used_key` in `metadata`, with `id` and `name` for an event of a service account, and with `id`, `name` and `prefix` for an upload through a signed URL that an API key made. The rest stays open.
    - **(l) A personal organization.** Open: whether it has roles and service accounts, and with them a Security page for the longest life of a key. The contract does not speak of it.
    - **(m) No project to read.** Closed: `listProjects` answers an empty list and no refusal, and it holds only projects where the caller has `project:read`. So an empty list under a role without `project:read` is "Nothing to open", and under a role with it the organization has no project.
    - **(n) Notices.** Closed: `listKeyNotices` with `kind`, `key`, `service_account`, `expires_at`, `noticed_at` and `seen`, and `seeKeyNotices` with `through`. A notice goes away when its key is rotated, revoked or expired, and while its account is disabled. Everyone with `service_account:manage` gets it. **0.24.** Closed: `unseen` on the answer of `listKeyNotices`, the notices the caller has not marked as seen, on all pages together. Open: `previous_secret_expires_at` of the key in a notice, so that "Rotate" from a notice can warn without reading the key.
    - **(o) The longest life.** Closed: `getServiceAccountSettings` and `setServiceAccountSettings`, with `max_key_lifetime_days` from 1 to 366 and `default_key_lifetime_days`. The answer does not say who set it and when, and the audit log does.
    - **(p) S3 access keys of a service account.** Closed: one bucket, a `prefix` that ends with a slash, four scopes, and the refusals of (d). Open: for a bucket, which of the four scopes the account has, so that the form can disable the rest, and whether a key says which of its scopes its account lacks at the moment.
    - **(q) What a limited caller is sent.** Closed: the lists leave out every project where the caller has no access. **0.24.** Closed: the counts. `project_count` of a team and of a service account, and `holders` and `assigned` of a role, leave out what the caller cannot reach. A refusal names no project the caller cannot see: `role_in_use` says that a role is used and not where. **0.26.** Two exceptions on purpose, from the second security review: with `api_key:read` the lists of keys send the ID of the project and the bucket and the prefix of every key, and with `audit:read` the audit log sends every event with the names in it. A list of keys sends no name for a place the caller cannot open, and the interface asks for none (rule 12 of [section 15.33](#1533-roles)).
    - **(r) Leads.** Closed: the operations with `x-parcel-team-lead`, `setTeamLead`, a lead who steps down or removes themselves, and no removal of another lead. Open: whether a lead can search the members of the organization by name to add them, since a lead without `member:read` has the ID alone. And a word in the membership that the person leads a team, so that the sidebar needs no request to `listTeams`.
53. **0.28. What the pages of organization quotas still need.** **0.29.** Read against ADR 0011 and the contract at `29f325c` of the branch `feat/org-quotas`, which is not merged. The contract answers what version 0.28 asked: the object quota at every place, the organization's own quotas and a project's, the marks and the highest one that is reached for each kind, the six codes, the values of the instance in its list, registration in `GET /admin/authentication`, the use of one project for a person who can open it, a person's own numbers in `GET /me`, the default in the answer for an account, the field in `422` `quota_above_instance_limit`, a sentence of refusal that says who can give more, and a changed default in the Activity of the organizations it reaches. The contract has no field for the place with the least room, so the page works that out. Two parts are left, and each is a **Provisional** of [section 15.36](#1536-usage-and-quotas).
    - **(a) Changing a quota inside the organization.** Whether the two `PATCH` requests and the bucket's request name the values the person saw, and what they answer when those changed. The backend has it for a later round. **0.30.** The lead decided it after security review 1, and it is being built. It stays open until the contract has it, as part (g) of question 54. **0.31.** Answered there.
    - **(b) The marks for a reader of one project.** `notice_percents` is in the usage of the organization and in the instance's list. A person who reads a project without them cannot tell the last mark before the quota from an earlier one.
54. **0.30. What the changes after security review 1 still need.** Read against the branch `feat/org-quotas` at `2d59186`. Its contract has the new count of organizations and nothing else of the lead's four decisions. More work was in the tree and not committed. Each part is a **Provisional** of [section 15.36](#1536-usage-and-quotas). **0.31.** Every part is answered, by the contract at `faa580a` or by the lead, and section 15.36 has no **Provisional** left from this question.
    - **(a) The list of running uploads.** Its path and its permission. For each upload: something to end it by, the project and the bucket, the key if the server has it, the number of a part, what it holds, what has arrived, when data last arrived, when it started, and what sent it, as Activity names an actor. The order, the one that holds the most first. A total: how many are running and what they hold. And what a row has when its bucket was deleted while the upload arrives. **0.31.** Answered: `GET /orgs/{org}/running-uploads`, with `quota:manage` and a session. It has each of these fields, the order and `total`. A project, a bucket or a key that the reader cannot read is `null`, and so is a bucket that was deleted.
    - **(b) Ending one.** The request, and whether one request ends several. What it answers for an upload that has ended already. What the sender is sent: a code that the dock can tell from a refusal, whether an owner or the operator ended it, and a status after which an S3 tool does not send the file again at once. Whether a part that is ended leaves its multipart upload as it was. **0.31.** Answered: `POST /orgs/{org}/running-uploads/end` with 1 to 200 `ids`. An upload that had ended is in `not_running`. The sender gets `403` `upload_ended` or `403` `upload_ended_by_operator`, and an S3 tool `403` `AccessDenied`. A part that is ended leaves its multipart upload as it was.
    - **(c) The event** of an ended upload: its name and what it records. **0.31.** Answered: `upload.end`, one for each upload, and `organization.uploads_end` where the operator ended them.
    - **(d) For an administrator of the instance:** whether there is a request for one organization, that it gives numbers and no name, and that the numbers can be read before anything is ended. **0.31.** Answered: `GET /admin/organizations/{organization_id}/running-uploads` gives the numbers, and `POST` to the same path with `/end` ends them. Neither has a name.
    - **(e) Who "the admin" is.** The decision says "owners and the admin". This brief reads it as the members with `quota:manage`, who are owners and admins of the organization, and apart from them an administrator of the instance. If it means the role Admin of the organization alone, part (d) and "For an administrator of the instance" go. **0.31.** Answered by the lead: the reading is right. Members with `quota:manage` get the page with names, and an administrator of the instance gets the one action with numbers.
    - **(f) The usage of an organization for a reader who does not reach every project:** that `project_count` counts the projects the reader can reach, as a team's does since 0.24. **0.31.** Answered: `project_count` is "Projects that the caller can read."
    - **(g) The values a person saw:** `expected_quota_bytes` and `expected_quota_objects` in the two `PATCH` requests, whether the bucket's own request takes them, that only a quota that is changed is compared, and the field of the `409` that holds the place as it is now. This is part (a) of question 53. **0.31.** Answered: the three requests take them, a named quota without one answers `422`, only named quotas are compared, and the `409` has `current_usage`, `current_project` or `current_bucket`.
    - **(h) The limit of organizations.** Answered at `2d59186` for the count, for "organization" in the sentence for one, and for a limit of 0. Still asked: no "Delete one" for a person who is above a limit that is not 0, where deleting one changes nothing. And a mark on a membership that says the person created that organization. **0.31.** Answered: above a limit that is not 0 the server's sentence says how many to delete. A membership gets no mark, so the sentence under the disabled button says that an organization counts after the person left it.
    - **(i) Files that are deleted and still on the disk.** The tree had `deleting_bytes` for an organization, a project and a bucket, not committed: "Files that were deleted or replaced and are still on the disk, usually for about five minutes. Counts toward the quota." If it lands, a person who deletes objects to make room gets it some minutes later. Asked: whether it lands, and whether an answer says when that room is back. Section 15.36 names the sentences that then change, and designs nothing yet. **0.31.** Answered: it landed, for an organization, a project, a bucket and the instance's list. No answer says when the room is back, so the pages say "about five minutes". **0.32.** The contract at `e182f30` names a second time, up to an hour while someone downloads the object, and the pages name it too.
55. **0.32. The name of a service account in `sent_by`.** Read against the branch `feat/org-quotas` at `e182f30`, while a re-check of security review 2 runs. Without `api_key:read`, `owner` of `used_key` is `null`. For an upload that a key of a service account sent, `sent_by` is of the type `service_account` and holds the name of that account, for a reader with `member:read`. So that reader gets from one field the name that the other hides. The list of service accounts needs `member:read` as well, so it may be meant. Asked: whether it is. The page prints the owner from `owner` alone ([section 15.36](#1536-usage-and-quotas)), so it is right either way.
56. **0.33. What the recovery link still needs.** Read against the working tree of the branch `feat/recovery-link` on 29 Dec 2026, which was not committed. [Section 15.39](#1539-recovery-link) uses its names. Each part says what the design does until it is answered:
    - **(a) The lifetime as a number.** The contract names the 24 hours in a description and gives no field before the link is made. So the confirmation says that the link expires and names no number, and the sheet has the time from `expires_at`. Asked: the lifetime in an answer that the page reads before the press.
    - **(b) Whose link it is.** `checkRecoveryLink` says nothing about the account, so the recovery page names no address. A person with two accounts cannot tell which one the link opens. A person who was handed the link of someone else sets a password for an account that they cannot name. A password manager stores the new password without an address. Asked: whether that is meant. The page is right either way. **0.34.** Answered: it is meant. The contract says so in the description of `checkRecoveryLink`.
    - **(c) What became of a link.** After a link is used, replaced, revoked or expired, `recovery_link_expires_at` is null and the account says nothing more. An administrator who revokes too late cannot tell a link that was used from one that expired, and the difference is whether somebody set a password. Asked: on the account, when its last link was used, for the 30 days of the notice. And at the revoke, an answer that tells an account that is gone from a link that is gone. Until then the callout after `404` sends the administrator to "Find account", where "Two-step sign-in" reads "Off" after a link was used.
    - **(d) The records.** The events `account.recovery_link_create`, `account.recovery_link_revoke` and `account.recovery_link_use` are written, and no request reads them, as part (d) of question 50 says. The page links to no audit log.
    - **(e) A notice that its reader cannot act on.** `reset_at` is one time for a reset and for a link that was used, so the notice has one wording. Its line "If you did not ask for this, change your password." needs the current password, and that is the one the link set. A person who signs in through a connected provider, after a link that they did not ask for was used, cannot change it, and the password of whoever used the link keeps working. Asked: whether such a person may set a new password after a recent sign-in at the provider, or whether the notice should send them to the operator, as it does on an account without a password. The ADR also sets `reset_at` for an account that had no two-step sign-in, where the notice says that methods were removed and none was. Asked with it: a word in `GET /me/two-step` that tells a link from a reset, so that the notice can say what happened. Until then the notice keeps its words, as the owner decided. **0.34.** Answered, both parts. `reset_by` tells a link from a reset, and a link that was used has its own notice. While `password_from_recovery_link` is true, the person sets a new password without the current one, after a sign-in during the last hour. Once somebody has signed in with the link's password, the notice sends a reader who does not know it to the operator.
    - **(f) The only administrator.** Nobody creates a link for their own account, so an instance with one administrator who is locked out needs the operator of the server. Answered in the same tree: the self-hosting guide has the steps, under "Lost passkey or forgotten password". No page of the app says it, because that administrator cannot open one.
    - **(g) A link that stopped for another reason.** A link also does not work while the administrator who made it is disabled or no administrator, and while the account is disabled. Asked: whether `recovery_link_expires_at` is null for as long, so that the fact never reads "Not used yet" for a link that opens nothing. The fact prints what the field gives and no reason. **0.34.** Answered: the field is null while the link cannot work, for the four reasons that section 15.39 lists.
57. **0.35. What ending sessions still needs.** Read against the contract at `a41257d` of the branch `feat/end-sessions`, which is final for issue #62. [Section 15.40](#1540-ending-sessions) uses its names. Each part says what the design does until it is answered:
    - **(a) Whether a running sign-in carries the choice.** `SignInAttempt` has no field for it, so after a provider and after a reload the page cannot ask the server. The tab keeps one word beside the destination that it already keeps. Asked: `end_other_sessions` in `GET /auth/attempt`. Until then a tab that lost its word shows neither the sentence nor the result, and the sign-in ends the other sessions all the same.
    - **(b) How many sessions a sign-in ended.** The answer of a sign-in is `Me`, which has no number. The audit log has it. Asked: nothing. Recorded so that nobody adds a number that the page does not have: the result reads "All other sessions are signed out", which is true for none and for ten.
    - **(c) Why a sign-in was stopped.** `409` `sign_in_stopped` has one sentence, "took too long", for a sign-in that ran out and for one that another session ended. Asked: a word in the answer that tells the two apart. Until then the callout names both causes, and it suggests the box where the sign-in had none.
    - **(d) Whether a person is signed in.** `Account` says nothing about sessions, so People shows no fact and the confirmation no number. Asked: nothing. A list of a person's sessions for an administrator is not wanted: the page shows nothing else about a person's sign-in either ([section 15.38](#1538-people)).
    - **(e) A notice after a press that ended nothing.** `endAccountSessions` writes its record at every press, so `sessions_ended_at` is set when `ended_sessions` is 0. The person then reads "An administrator signed you out everywhere", and no session of theirs ended. Asked: whether that is meant. Until then the result on People says that the person still sees a notice.
    - **(f) The records.** `account.sessions_end` and `account.sessions_revoke` are written, and no request reads them, as part (d) of question 50 says. No page links to an audit log. **0.37.** Answered with question 58.
    - **(g) Too many wrong passwords.** Finding N5 of the security review: someone who knows an address can use up the sign-in tries of its account, and the box does not help a person whose right password answers `429`. No page can tell that case from the person's own mistakes, so the sign-in screen says nothing new. Step 4 on Sessions names the operator for a person who cannot stay signed in. Asked: nothing here. The limit is a separate issue.
58. **0.37. What the audit log of the instance still needs.** Read against the contract at `a73a2fc` of the branch `feat/instance-audit`, which is final for issue #59. [Section 15.41](#1541-instance-audit-log) uses its names. `GET /admin/audit-events` answers part (d) of question 50, part (d) of question 56 and part (f) of question 57: the records of People are read there. Each part says what the design does until it is answered:
    - **(a) The names in a read.** `audit.read` has the IDs of its filters and no names, so "which administrator looked at whom" reads as an ID. Asked: the names of the actor and the target of a filter in the event, as `account.recovery_link_use` has `issued_by_name`. Until then the details show a name where an event on screen has that ID, and "Apply these filters" leads to it with a read of the reader's own.
    - **(b) The configuration as one group.** The request takes one `action` or one `action_prefix`, and the events of the configuration begin with `instance.`, `attachments.` and `moderation.`. Asked: nothing that has to change. A start that can be given more than once would allow a row "All configuration events". Until then the picker has the two actions singly, and the policy under Moderation.
    - **(c) The events of Parcel alone.** An actor of the type `system` has no ID, and no parameter takes a type of actor. Asked: a filter for the type of actor, which part (k) of question 52 asked of the organization's log as well. Until then these events are found by their action.
    - **(d) How long events are kept.** They never expire, and the owner decides (decision 30). The page names no age. An export waits for the same decision.
    - **(e) One ID for a person.** The design sends the `id` of `Account` as `actor_id` and as `resource_id` of the type `account`. The server uses the same ID for both at `a73a2fc`, in `backend/internal/identity/accounts.go`, and the contract does not say so. Asked: one sentence there.
    - **(f) Requests that the app must not send.** For the feasibility review, because the review of the server warns of it: "An endless list that loads all its pages again also writes one event per page." Three places of the app as built reach a list in the shared cache. After a sign-in in the dialog, `web/src/admin/Admin.tsx` invalidates every query under `/admin/` that had failed. "Try again" in `web/src/api/Feedback.tsx` calls the `refetch` of the list. And `usePaged` in `web/src/api/client.ts` gives a list a stale time of 30 seconds. Asked: whether any of the three makes an endless list ask again for the pages it holds, that this list stays out of each one that does, that it is kept while the instance scope is open and dropped with it, that nothing of it reaches the address, and one test that counts. The test opens the page, applies a filter, loads older events twice, opens and closes an event, takes the focus away and gives it back, cuts the connection and restores it, and signs in again after a refused next page. It then finds five `audit.read` events and no more: one for the opening, one for the filter and three for the three older pages.
    - **(g) Back on a phone.** The details close on the browser's Back without a change of the address. Asked: whether the router can hold that in the state of the history. If not, the close button alone closes them.

---

## 17. Review and approval

Interface work is approved only from screenshots of the running interface. Mock-ups and descriptions do not count.

### 17.1 Required captures

| Width | Viewport | Themes |
| --- | --- | --- |
| Desktop | 1440 × 900 | Light and Dark |
| Tablet | 1024 × 900 and 768 × 1024 | Light and Dark |
| Phone | 390 × 844 | Light and Dark |

**0.24.** The tablet row names the two widths that phase 2 is captured at, since the sharing pages. Version 0.23 still named 834 × 1112, the width of the phase 1 captures, which stand as they are. The inspector stands beside the page from 64 rem, so 1024 shows it there and 768 shows it over the page, and a screen with an inspector needs both.

Also required:

- The bucket browser at desktop width in all seven themes.
- Each state in section 13 that applies to the screen, at desktop width in Light.
- Compact density at desktop width in Light for every list screen.
- One capture at 200% zoom and one at 320 px wide for each template.
- For stage screens, a film at 60 frames per second on desktop and phone, reviewed frame by frame.

Fixture data must be real in shape: at least 100 rows, long keys, full SHA-256 digests, every status, zero results, partial data. No lorem ipsum, no round invented numbers.

For moderation ([sections 15.19 to 15.21](#1519-moderation)), also:

- The queue with every severity, every case status, both sources, a case on legal hold, a suspended organization and a deleted one; once with each of the three orders, once with several categories ticked, and once found by a reference.
- A case in each of these conditions: opened by a scanner and already quarantined; opened by a report with its object still public; on legal hold; held only as a kept copy; naming an object that was never stored; settled.
- Each of the six decision dialogs, one result and one refusal.
- A decision made on an outdated case: the dialog that opens on a changed case, the refusal `case_changed` with its lines of "What is different" before and after "Review decision again", a decision that no longer applies, and a decision that got no answer. The lifting of a suspension refused with `suspension_changed`.
- The policy with unsaved changes, and its review with a change marked "Weaker".
- Public sharing on the Policy page: closed for want of a hash scanner; open by a hash scanner; open on an attestation, with its record; with one locked option and with two; with no limit set. The attestation block with "Give attestation", with "Not permitted on this instance" and its reason, and with a record from before that reads "No effect" while attestations are not permitted. The give dialog and the withdraw dialog, each with its numbers.
- The review of the policy, from fixtures of the dry run: marked "Closes links" with files that close; a "Weaker" change with files that open; public buckets that move to "Open after a check"; one part that opens while another closes; "Sharing does not change"; an attestation that goes from "In effect" to "No effect". Also: the answer older than a minute, "Check again" pending, "Not saved" after sharing changed, "Changed since you opened this page" with a change that is not sent, "Save without a check" after a failed dry run, a save that got no answer, and one result. The Policy page on an instance with an attestation in effect, with the second line under the checkbox for public objects.
- In the workspace, on an instance that refuses to share: "Public" disabled in "Create bucket"; the control that makes a bucket public disabled with its reason; "Download" disabled in the Signed tab; the three refusals that remain when the setting changed in between; a public bucket with "Links closed". Once with public buckets open and signed links closed. And the bucket browser in grid view on an instance that shares nothing, with its thumbnails and a preview in the inspector.
- Scanners with none configured, and with one unavailable.
- The report page empty, invalid, rate limited and as a receipt; once with JavaScript off; once at 320 px wide.
- The three closed-link notices of section 15.22 at 1440 and 390, light and dark.
- The dialog of section 15.23 on entering the scope and over a decision dialog, with a wrong password once.
- The disabled account at sign-in, with and without a message from the operator.
- In the workspace: a row in each object state, the details of a quarantined object with the operator's message, and a suspended organization.
- Restricted objects: the list with both states, the empty list, and the overview with more than five restricted objects.

For phase 2 ([sections 15.25](#1525-sharing) to [15.36](#1536-usage-and-quotas), and the phase 2 parts of sections 15.1 and 15.11), also:

- Share links: the list with every status, a protected link, a link with a limit and a link made by an upload key; the create dialog empty, with a password that disables the preview, and as a result; a link's page with and without a limit, for a protected link, and revoked with "Restore link"; the toast with Undo, the refusal after ten minutes, and the dialog for twelve links; the Links tab while the instance has share links closed.
- Quick share: a pasted picture, three dropped files with one refused, a kept name that exists, the waiting state, the snippet dialog, the result for one file and for several, and a row that finished in the dock after the dialog was closed.
- Upload tools: the form, the reveal sheet for each tool, the table with a key that was never used, and a project without a bucket.
- Sharing policy and settings ([section 15.37](#1537-sharing-policy-and-settings)): the organization's page with nothing set and with every rule set; a personal organization's page; the project's tab with a value from each of the three sources, with each of the three locked lines, with a longest lifetime that can only get shorter, with an own value that is not used and with an unsaved choice; the tab read only; the review with a row marked "Looser" and without one; the refusal `422` under a field; the callout for settings that changed meanwhile.
- Whose links: the list as a member, under "Your links", and as an admin with the Owner column, a link of an upload key and a link without an owner; the edit dialog and the revoke confirmation for someone else's link; the dialog for twelve links of which seven are other people's; a link revoked by someone else, with and without "Restore link"; revoking as a person who cannot restore; the page of someone else's link, read only.
- Rules in the dialogs: the create dialog with a limit under Expires, with a required password, with "Create without a password", and refused after the settings changed; a quick share with a locked file name and with share links off; the Links tab with share links off beside the capture of the instance's closing; the upload tools form with "Follow the project" in every select, with locked names and folders, and with the line for a link that needs a password; the table with a key whose lifetime is above the limit; "Change link expiry" for one's own key and for someone else's.
- Activity: an edit, a revocation and a restore of someone else's link, a change of the sharing policy with its rows of before and after, and a change of a key's link expiry.
- Each row of "Who may do what" in [section 15.25](#1525-sharing), with a custom role made for it.
- The public pages of a link at 1440 and 390, light and dark: a picture, a video, a text snippet with a long line, a text of which only the start is shown, the download page, the password page with a wrong password and after too many, and each of the seven states that do not open. Once at 320 px wide.
- S3: the connection details, the same dialog on an instance whose endpoint is off and on an attached bucket, the create page with the kind "S3 access key", its reveal sheet, the credentials table with both kinds, and the page of an S3 access key with the line that stands in place of "Rotate".
- Attached buckets: the form with three checks passed, with a failed check, with "Read one object" not run in an empty bucket, and with `private_address` and `endpoint_refused`; the bucket list with an attached bucket; the browser while waiting, while indexing and with a failed index; the bucket page with "Members only", with objects left out and with a public bucket whose trust was withdrawn; the disabled write controls with their reason; an object without a SHA-256; "Update credentials" refused; the detach dialog with keys, with public links, with nothing that stops working and while its list cannot be read, and its result.
- Sign-in: two provider buttons, one provider with passwords off, the connect step with and without "Create a new account", each line for a return from the provider, the second step with each method and with a wrong code, and the stage film of [section 17.1](#171-required-captures) through password, second step and workspace. **0.15.** "One provider with passwords off" is not owed while the contract cannot turn passwords off (question 33). Added: a provider's name of about 40 characters; an address of about 50 characters on the connect step; the password step with its line and "Sign in and connect"; the create step with its line and its refusal; the toast after connecting; an invitation with a provider button; the create-account screen with a provider button; and a provider button while the page leaves.
- **0.15.** Single sign-on: Authentication with no provider, with one provider off and one on, and with an open row menu; a provider's form with three checks passed and with a failed check; `Turn off "…"?`; `Remove "…"?` with and without accounts that are locked out; loading, error and offline of the page. In the account: the providers group connected, not connected and as the only way to sign in; each answer of section 15.30; a long address at 390; both sign-in-again dialogs; and "Change password" on an account with a provider.
- **0.16.** Sign-on, after the second review: the page "Sign in again" on an account with a password and on one without, and its two sentences above the sign-in form after the session ended; in the account, a connected provider that is turned off, and the same provider as the only way to sign in, with its reason; the sign-in-again dialog of that account, with "No connected provider is available."; the dialog "Sign in again" after the session ended in the workspace, on an account without a password; a connection that reads "Never used"; and a provider's form with the kind "Google".
- Sign-in and security: two-step sign-in off and on, the set-up dialog in a dark theme with its code on white, the recovery codes sheet, two codes left, a passkey being named, a method that cannot be removed because an organization requires it, and the connected providers with the only way to sign in.
- Requiring two-step sign-in: the page before and after, the review dialog with three and with fourteen members shut out, the set-up state of a member, and the switcher with such an organization.
- **0.19.** Sign-in and security, the states of the contract: the notice of a reset on an account with a password and on one without; the notice of wrong codes with an address, without one and with an unknown browser; both notices together; a passkey that cannot be used, alone and while passkeys do not work on the instance; two-step sign-in on with no method that works; a passkey that is the only way to sign in, with its reason; the menu of the authenticator app; "Replace your authenticator app"; a set-up that was stopped, when setting up and when replacing; a passkey that took too long; "Name this passkey" and "Rename passkey"; the recovery codes sheet with ten codes of four groups at 1440, 390 and 320; the page after the first passkey, with "Two-step sign-in is on." and three ended sessions; the confirmation that removes the last method; and a result with one ended session.
- **0.19.** Sign in again with two-step sign-in: the second step inside the account's dialog and inside the instance's, with a wrong code and while the codes wait; "Use a passkey" in the dialog; the toast after a passkey of another account; and the second step of the sign-in screen while the codes wait, with its two links.
- **0.19.** Single sign-on: a provider's page with "Reported" and with "Not reported".
- **0.19.** Requiring two-step sign-in: the page and the review with the paragraph about providers, with one provider and with two; the set-up state with "Leave organization" and the sentence about the provider; `Leave "acme"?` and its refusal for the only owner; and the sign-in-again dialog over the review.
- **0.19.** People: the empty form; a result with two-step sign-in on, with it off, of a disabled account and of the administrator's own account; nobody has the address; the confirmation; the result of a reset; the refusal `last_sign_in_method`; the sign-in-again dialog over the confirmation; and finding, error and offline.
- **0.20.** Requiring two-step sign-in, after its first visual review: the review with data in the server's shape (`total` 22, `using` 8, ten names in `without`), which reads "14 members do not." and "and 4 more"; the page of the same organization, with 14 in the heading and "All 14 in Members" under ten rows; Members as that link opens it, with the filter on; and the set-up state with "Leave organization" underlined.
- **0.20.** Sign in again: a dialog in its first step and in its second, with the links in one row above the buttons and the close button in both; a dialog on an account without a passkey, where "Use a passkey" is absent; the toast after a recovery code inside a dialog, over the page the dialog was opened from; and the session-ended dialog with "Your session ended. Sign in to continue."
- **0.20.** Sign-in and security: the page as a pending notice opens it, and the page that was asked for after the next sign-in of the same account; the confirmation of a removal with "Other sessions that used it or added it are signed out."; a method that an organization requires, with the line of "Required by" once; a passkey that cannot be used and a refused removal, each with its reason under the whole row, at 1440 and 390; "Ask the operator" on the second step; and a title with "two-step sign-in" at 390 and 320.
- **0.20.** Still owed from the 0.19 list, as the review found: the stage film; the notice of wrong codes that names a provider; the same notice with a known browser and no address; and `409` `two_step_required_by_organization` in the confirmation of a removal.
- **0.21.** Sign-in and security: the result of a removal with one ended session and with none, each with "Sign out all other sessions"; the same result on an account without a password, and after the last method, where the codes are not named; the button while it works; its result with three sessions and with none; its failure; and the notice of a reset that has returned after two-step sign-in was turned off.
- **0.22.** Roles, in place of the list of 0.8: the list with the five built-in roles and custom ones, one of them unused and one in open invitations alone; a built-in role, read only; the page of Project Member with its line; a custom role being edited, with a box the person may not tick and its sentence; a custom role the person may not change; "Create role" started from Admin, with permissions cut; the review of a save with both lists, once with the callout for the person's own role and once refused with `role_exceeds_your_own`; a save answered with `409` `role_changed`, with the person's ticks kept; the delete of an unused role and of a role in use; a name that is taken; and the role's page at 390 and 320.
- **0.22.** Teams, in place of the list of 0.8: the list with "You lead" on a team, empty, and with a filter that matches nothing; a team's two tabs, each empty and each filled, once with more than 100 members; "Add members" with three people chosen and with a refusal; the toast with Undo; "Give access" from a team; "Remove access" for a team; `Delete team "…"?`; a team's page for a person with `member:read` alone; "Make lead" with its toast, and a team with two leads; the page as a lead reads it, with "Edit details" and no "Delete team"; "Step down as lead" and `Leave "…"?`; and Teams and "Add members" for a lead who cannot read members, with the field "Member ID".
- **0.22.** Why someone has access: the inspector of a member with four sources, with "Load more", and with a project chosen as far as question 52 (f) is answered; the inspector of a Project Member with two projects, and with none and its line; "Give access" from the inspector; a member who is shut out; the person's own row; a change of role while it is pending, refused with `role_exceeds_your_own` and refused with `last_owner`; `Remove … from "acme"?`; the tab "Who has access" of a project with a team, a member and a service account, empty, and for a person without `project:grant`; "Give access" in a project with a role that is disabled, for a person who cannot read members, and refused with `access_exists`; "No project is open to you in acme"; and the link to a project that the person was not given, which reads as one that does not exist.
- **0.22.** Service accounts, in place of the list of 0.8: the list with "Keys that expire soon" above it, with a key at 14 days and one at 3, and after "Mark as seen"; the count in the sidebar; the list with a disabled account and with one that has no working key; the create dialog; an account's page with a key of each kind; "Create key" at "90 days", with the organization's limit as its last choice, and with a scope the account does not have; the form of an S3 access key with a prefix, with a prefix that lacks its slash, and refused for a scope its account lacks; its sheet with the line about listing buckets; a key with "Changes access"; "Rotate" for each kind, starting at "1 day", and the row that names its old secret; "Revoke"; `Disable "…"?`, the page of a disabled account, `Enable "…"?` and its refusal; an account with ten API keys and the refusal of an eleventh; the Access tab; the typed delete; and the page for a person with `member:read` alone.
- **0.22.** Organization, Security: the section "Keys of service accounts" as an owner changes it, with "Sign in again", with a number out of range, and as a member reads it.
- **0.23.** After the contract: the table of API credentials with its line about service accounts; a person's own row in "Who has access", with "Remove access" alone; "Give access" without Owner and without Project Member among its roles; a key refused in the field `scopes` and one in `expires_at`; a page that learns of `service_account_disabled`; "Rotate" answered with `s3_key_revoked`; the notices as a person reads them who cannot rotate, with the refusal; and the sidebar count with its plus sign.
- **0.24.** After the [first visual review of roles](reviews/fable-roles-visual-review-1.md) and the security review: "Give access" and the removal of a member from the inspector at 768 and 390; a role's page with five boxes the person may not tick and with more than five, each with its sentence; the roles list with a filter, and with one that finds nothing; the delete of a role that reads "Nobody" and is refused with `role_in_use`; the key form of an account that has few of the scopes, with the sentence above the list and "not now", and of one that has all of them; "Key expires" with its help; a key's row that names its old secret, for each kind; "Rotate" over such a key, with its callout; the revoke, disable, enable and delete dialogs with their words about signed URLs; the notice a visitor reads at a URL whose key was revoked; the sidebar count at 0 and at 3; and the states that the review lists as missing or out of view (N31 to N33).
- **0.25.** "Rotate" with "Not at all" and with "1 day", each with its sentence about signed URLs, for a key of a service account and for a person's key; "Rotate" over a key with an old secret, with the longer callout; and the refused delete of a role that read "Nobody", without the sentence "Nobody has it."
- **0.26.** "Enable" with its keys and the day each expires; the keys of a disabled account, with no sentence about an old secret; an API key that is limited to a project the reader cannot open, and an S3 access key in a bucket the reader cannot open; the summary of an S3 access key with a prefix and "List objects"; `Leave "…"?` for a team with projects and for a team without; and the details of an upload through a signed URL that a key made.
- **0.22.** For all three: `409` `limit_reached` on one create of each kind, a save that got no answer, and each list in compact density.
- **0.22.** From the [second visual review of two-step sign-in](reviews/fable-two-step-visual-review-2.md): the leave dialog of the recovery codes sheet and of a key's sheet, each with "cannot be shown again"; the callout about passkeys as a member reads it and as an administrator of the instance reads it; and the reason of a provider's row under the whole row. The toast, the "Signing in" stage and the place of the mark after a change of window size are in the captures of that review and are not owed again.
- **0.28.** Usage and quotas, in place of the list of 0.8: no quota in effect; below the first mark; past the first mark; past the last mark, with the callout of the owners' view with `quota:manage` and without it; at a storage quota; at an object quota with room in bytes; over a quota after it was lowered, with "103%"; the block "Quotas of acme" in each of its six cases; a project opened to its buckets, one of them attached, with a line about less room on a project and on a bucket; an organization without a project; one project whose buckets could not be read; the page of a personal organization; and the page as a Project Member is refused it. "Change quotas" for the organization, a project and a bucket: empty, with a value above what the operator allows, with an old value above it, with a value below what is used, and changed in the meantime. The bucket's form as a person with `bucket:update` and without `quota:manage` reads it. A bucket and Quick share at a quota of the organization, of the project and of the bucket, each with the callout and the disabled control, as a member with one project and as an owner read them. The transfers dock with a row for each of the six refusals, and a multipart upload refused part way. The project overview with both figures against quotas, the line about the organization, and the row under "Needs attention". Activity with a notice of each kind and a changed quota at each place. Instance, Organizations: the list with each state, a value that is the default and one that is not, a search without a result, the lines above the table with every value and with one missing, "Change quotas" with the default, with values, with a quota below what is used and with `409` `quota_changed`, and "Count again" with both answers. Instance, Authentication with each of the three readings of "Registration" and the callout, and the sign-in screen in that state. Instance, People with the fifth fact, with a number set for the account, and the dialog with a number below what the person created. The form of "Create organization" refused at the limit.
- **0.29.** The block "Quotas of acme" with the same value in both rows. A bucket and Quick share at an object quota of the organization, and at both kinds at once. The form that creates a bucket as a person without `quota:manage` reads it. "Create organization" disabled at the limit, with its reason. Activity of an organization with a changed default. The project overview as a Project Member reads it, with the figures of the project and no line about the organization.
- **0.30.** Running uploads: the list with an upload, a copy and a part, one of them without data for minutes; a selection with the bulk bar; the dialog for one upload, for several, for a part and for one that a key sent; the result, and the result where one had ended already; the empty page, with and without room that is still held; the page as a person without the permission is refused it; each state of its table; and the sender's row in the dock. Instance, Organizations with "End running uploads", and with none running. Usage and quotas as a reader who does not reach every project, with rows that do not add up to the first line and with no row. "Change quotas" for the organization, a project and a bucket refused with `409` `quota_changed` by the real server, for one kind and for both, and not with a patched answer. "Create organization" disabled at the limit, above the limit and with a limit of 0, and the `409` in the form. Instance, People with the fact, the dialog and both results. And the captures that [visual review 1](reviews/fable-quotas-visual-review-1.md) asks for again, N23 to N27.
- **0.31.** On the backend at `faa580a` or later, with the real server and no patched answer. Running uploads: a row with every name, a row without a key, a row whose bucket reads "Not shown" and a row with no name; "Sent with" for a session, a person's key, a key of a service account, a signed URL that a key made and one that a session made; the dialog for a row without a key; a selection above 200; the toast with "within a minute"; and the empty page with room that is still held. The dock with `upload_ended`, `upload_ended_by_operator` and `upload_timeout`, a storage refusal with the sentence about deleted objects, and a refused replacement. Usage and quotas with deleted objects that still count: the line under the figure and the three figures in the tooltip of the bar, and the same numbers in the instance's list and in "Uses now". A bucket at a storage quota after a deletion, with the longer callout, the result of the deletion and the controls still disabled, and a bucket at an object quota without that sentence. "Change quotas" refused with `409` `quota_changed` for the organization, a project and a bucket, each with the numbers of its answer. "Create organization" above a limit with "delete 2 of them", with a limit of 0, and the `409` in the form with each of its three endings. Instance, Organizations with "End running uploads" and its numbers, with none, and the details of a row with the slug. And what [visual review 2](reviews/fable-quotas-visual-review-2.md) asks for: N40, N41 and N47.
- **0.32.** On the backend at `e182f30` or later, with the real server and no patched answer. "Running uploads" read by three members with custom roles: one with `quota:manage` alone, one with `member:read` as well and one with `api_key:read` as well. For each, the uploads of a session, of a person's key, of a key of a service account, of a signed URL that a key made and of one that a session made, with the cells of the table under "A sender or a key that the answer does not give"; the dialog for a key without its prefix, for two keys of which one has a prefix, and for a row that reads "Not shown"; and the opened row on a phone. The same list read by an owner, with every name. The dock with the new sentence for `upload_timeout`, from the real server as `dock-timeout` and from a patched answer as `dock-timeout-fixture`. A storage refusal, a refused replacement, the callout at a storage quota, the owners' callout and the result of a deletion, each with the hour. And what [visual review 3](reviews/fable-quotas-visual-review-3.md) asks for in N64: `running-row-failure` at 1440 and 320, a long key at 320 with its row closed and opened, `running` at 1024, the tooltip under its bar, `creation-at` with "delete it", and `buckets-mixed` at 320.
- **0.33.** Recovery link ([section 15.39](#1539-recovery-link)), on the backend of the branch `feat/recovery-link`, with the real server and no patched answer. People: a result with "None"; the confirmation; the sheet with the link hidden and with it shown, at 1440, 768 and 390; the leave dialog; a result with a link that is not used yet; `Replace the recovery link for …?`; the revoke dialog and its result; a disabled account with its reason; the administrator's own account, with the sentence that names both actions; the refusal `provider_sign_in` with "Reset two-step sign-in"; the refusal `last_sign_in_method` with "Create recovery link"; a create that got no answer, and `idempotency_secret_not_replayable` after it; a revoke answered with `404`; the sign-in-again dialog over the confirmation; and offline with the sheet open. The recovery page at 1440, 1024, 768 and 390, light and dark: checking; the form; a password that is too short; the pending button; the sign-in form with "Your new password is set."; the link that does not work; the same state after a use that got no answer; "Ask the operator" without a token; too many attempts; "Cannot reach storage.acme.dev"; and a browser that is signed in to another account. Once at 320 px wide and once at 200% zoom. Sign-in and security as the sign-in after a used link opens it, with the notice. The stage film from the link through "Set password" and the sign-in into Sign-in and security, on desktop and phone. No capture shows a link that works: each one is used or revoked before its capture is kept.
- **0.34.** Also for the recovery link: Sign-in and security with "Someone used a recovery link" in both wordings of its last sentence; "Change password" with and without "Current password"; the sheet with the link hidden at 1440, 390 and 320; the refusal `provider_sign_in` with its button; "Cannot reach the server"; and a check and a create that got no answer while the browser is online, with "Try again" enabled. The stage film starts before the first frame of the page, and a second film goes from the sign-in screen through "Forgot?" and back.
- **0.35.** Ending sessions ([section 15.40](#1540-ending-sessions)), on the backend of the branch `feat/end-sessions` at `a41257d` or later, with the real server and no patched answer. The sign-in screen at 1440, 1024, 768 and 390, light and dark: the box unticked and ticked, with a passkey button and a provider button under it; a wrong password with the tick kept; the second step with its sentence, for a code, a passkey and a recovery code; the connect step with the sentence, and its password form with the box; the callout of a stopped sign-in without the box and with it, the first one made by a second session that ends all others between the password and the code; and once at 320 px wide and once at 200% zoom. Sign-in and security: the result "All other sessions are signed out" on an account with a password and on one without; the notice "An administrator signed you out everywhere" alone, beside the reset notice and beside the wrong codes, with two-step sign-in on and off; and the page that was asked for after the next sign-in of the same account. The session-ended dialog with the box, its second step with the sentence, and both toasts. Sessions at 1440, 768 and 390: three rows, one row, an unknown browser without an address, the result with three sessions, with one and with none, a row that was not signed out, loading, error and offline. People: the four buttons; the confirmation; the result with three sessions, with one and with none; the administrator's own account; the sign-in-again dialog over the confirmation; a request without an answer; and the page of a person who is no administrator any more. Two films, each on desktop and phone, with a second browser that ends all other sessions once a second: a sign-in without the box that never stays, and the same sign-in with the box that does. **0.36.** The captures of the page Sessions wait for issue #69. One state is added for this issue: the session-ended dialog with the five sentences of a stopped sign-in, which is a second step that was stopped without the box, at 768 and 390.
- **0.37.** Instance audit log ([section 15.41](#1541-instance-audit-log)), on the backend of the branch `feat/instance-audit` at `a73a2fc` or later, with the real server and no patched answer, at 1440, 1024, 768 and 390, light and dark. The list with rows of each table under "Words", among them a person's own events with "You", a read without a filter, a read with filters and a read of a later page, a sign-in with a second step, a look-up of an address with no account, a decision of moderation that disabled accounts, a recount that stopped early, and the three events of the configuration by Parcel. The row with the browser at 1536. The picker "Action" open, and narrowed by typing. "Find account" with a found account and both choices, with no account, and refused. The chips, alone and wrapped. The details of a sign-in, of a changed provider, of a changed policy and of an event that an organization also reads; the details of a read with every filter, with a name beside an ID and without one, and of a read without a filter. Each state: loading on opening; loading after "Apply"; loading the newest and older events; the empty log, as a fixture; no results; the end of the list with and without filters; an error on the first page and on a later page; offline with rows, and a page that was opened offline with "Load events"; the sign-in-again dialog on entering and over the rows, and the list after it; the session-ended dialog; and the permission state, on entering and for a person who lost the right with rows on screen. The sidebar and the rail with "Audit log" last, and the phone's menu. Once at 320 px wide and once at 200% zoom. And one film of the network panel beside the page for question 58 (f): its presses and the requests that they send, with the window losing and getting focus and the connection cut and restored. **0.38.** Also the list with five chips at 390, at 320 and at 200% zoom, a row of a case and of a provider at 768 and at 390 with touch, the current row in both themes, and the details of a changed policy by an administrator and by Parcel.

Phase 2 fixtures follow the same rule as all others: invented names, addresses from the documentation ranges, and keys that open nothing. No capture shows a working key, password, recovery code or authenticator key.

**Moderation fixtures are made up.** They use the EICAR test string, invented keys, invented hashes, invented names and addresses from the documentation ranges (`203.0.113.0/24`, `example.org`). No fixture, capture or test ever holds real abuse material, a real hash of it, or a key or description that depicts it.

### 17.2 Who approves

Major interface decisions need three reviews, as set in `AGENTS.md`: creative direction, interface implementation and visual quality, and engineering feasibility. Each review is written to `docs/design/reviews/` with its date, the reviewer, what was looked at and its limits. A review that did not happen is never claimed.

### 17.3 Checklist

**Fit**

- [ ] The screen's question is answered above the fold.
- [ ] One primary action, at top right, verb plus object.
- [ ] Comparable things are in a table.
- [ ] Every path, digest, URL and command can be copied.
- [ ] The exact command is shown where one exists.
- [ ] Without the logo, the screen still reads as storage and delivery, not a generic admin panel.

**System**

- [ ] Only `--pc-*` tokens.
- [ ] Archivo, Inter and JetBrains Mono only. Nothing over 24 px in the workspace.
- [ ] Iconsax only, in the three styles and three sizes.
- [ ] Accent only on controls. Status always has an icon and a word.
- [ ] Spacing from the scale. Radius 4, 8, 12 or 16. No pills.
- [ ] No gradient, glow, glass or decorative shadow.
- [ ] Borders only where section 8 allows them.

**States**

- [ ] Loading, refreshing, both empties, error, partial, permission denied, not configured, offline, read only, pending.
- [ ] Long names, long keys and a 100-row list.

**Access**

- [ ] Keyboard alone, start to finish.
- [ ] Focus ring visible and never covered.
- [ ] Screen reader names and announcements.
- [ ] Every drag has another path.
- [ ] Contrast report passes. Reduced motion, 200% zoom and 320 px width checked.

**Moderation**

- [ ] No preview, thumbnail, link or download of a reported object anywhere in the instance scope.
- [ ] Every string from outside is plain text, and an address inside it is not a link.
- [ ] Every decision asks for a note, and for a typed confirmation where section 15.19 says so.
- [ ] The scope bar is on every page of the area and the scope line is in every decision dialog.
- [ ] An owner is told the state and the operator's message, and never a scanner, a reporter or an administrator.
- [ ] Severity and reach are read from the case. Nothing in the interface derives them.
- [ ] Every state and number in the review of the policy is from the dry run, with the time of its answer. Nothing is estimated, and the block says what the server answered, never a condition.
- [ ] No text says that previews close with public sharing. A member keeps previews and thumbnails on an instance that shares nothing.
- [ ] A control is disabled for closed sharing only on the server's last answer, with its reason beside it.
- [ ] The instance scope asks for the password only on the server's answer, and a decision is never sent again by itself.
- [ ] A decision, a save of the policy and the lifting of a suspension carry the version they were made on, as the server wrote it. A refusal for an outdated version says what is different and keeps what was typed.
- [ ] No message says "Not sent" for a decision, a save or a lift that may have arrived. A repeated request carries the same key, and nothing is applied twice.
- [ ] Fixtures are made up, as section 17.1 requires.

**Sharing and access**

- [ ] Every address of a link is the server's. The interface builds none and compares no dates.
- [ ] A link's page shows only figures the server reports. No chart without a series, and nothing about who downloaded.
- [ ] A protected link says nothing about its file before the password, on the page and in a preview.
- [ ] A link with a download limit never displays its file.
- [ ] "Not available" is one page for a missing link, a deleted file, a file under review, a quarantined file and a suspended organization.
- [ ] Nothing is uploaded from a paste or a drop before the person has seen it and pressed the button.
- [ ] A key, a secret, a recovery code, a recovery link and the key of an authenticator app are shown once, in a sheet that cannot be closed by accident. A file that holds a key says so.
- [ ] The steps for ShareX and Flameshot were tried against the tool's current release.
- [ ] Every value of a sharing rule, its source and its limit is the server's. No page holds a default of its own, and none works out a date folder.
- [ ] A rule that leaves no choice is a line with `lock` and the name of the level, never a disabled control.
- [ ] Under every expiry field: when the link stops working, and that the object stays.
- [ ] A member's list says "Your links". Nobody takes their own links for all of the project's.
- [ ] Before a change, a revocation or a restore of someone else's link, the person reads whose it is and that the audit log records the act.
- [ ] An action a role can never take is absent. An action a rule blocks is disabled, with the reason and the level beside it.
- [ ] No set-up file, script or command holds the password of a link.
- [ ] The attach form says what Parcel may do to the bucket, and the detach dialog begins with what does not change.
- [ ] No account is joined by email address. The connect step is the same whether or not the address has an account.
- [ ] The words are "two-step sign-in", "authenticator app", "passkey" and "recovery codes".
- [ ] A recovery link is in no route, toast, log or error report, and the page that made it keeps it only while its sheet is open. "Recovery link" and "recovery codes" are each written whole.
- [ ] The recovery page has one state for a link that is unknown, used, expired, replaced or revoked. It names no account and no lifetime, and it never says "Not sent" for a password that may be set.
- [ ] A press that only creates a recovery link is not `danger-solid`, and its dialog says what the link does to the person when it is used.
- [ ] A setting of the instance has no control in an organization, and a page of the instance has its five markers.
- [ ] A person is round, and a team and a service account are square, in every list.
- [ ] A role's permissions are one grouped list, the same as on "Create API key", and no box offers a permission its editor lacks.
- [ ] A set of permissions that cannot be changed is words with an icon each, never disabled checkboxes.
- [ ] The interface compares a role's set with the person's own and nothing more. Every other rule against getting more than one has is the server's answer, shown in its words.
- [ ] A list of someone's access is the server's, and it never looks complete when it is not.
- [ ] The words are "project access" and "Give access", never "grant".
- [ ] Nothing offers "No expiry" for a key of a service account, or a life beyond the organization's limit.
- [ ] A notice about a key is a row on a page. It is never a dialog, and it never opens by itself.
- [ ] A disabled service account offers no new key and no rotation, and enabling it names the keys that work again.
- [ ] An S3 access key of a service account names one bucket, and its prefix ends with a slash.
- [ ] A project that someone was not given is in no list and no count for them, and its link reads as a project that does not exist.
- [ ] A lead has no control for another team, for another lead, or for deleting a team.
- [ ] A key of a service account is on the page of its account and in no list of API credentials.
- [ ] A count of projects or of holders is the number the server sent, and it agrees with the rows under it.
- [ ] A checkbox that cannot be ticked looks disabled.
- [ ] A key that still has an old secret says until when, and a dialog that ends a key or a secret says that its signed URLs end with it.
- [ ] A key that does not work says nothing about an old secret. A key that works and has one says so, whatever its status reads. No time in the future is drawn as a time in the past. No cell prints an ID where the server sent no name.
- [ ] No page holds a limit or a mark. A number in a sentence about a limit is the server's.
- [ ] A figure takes its tone from the mark of its own kind, and never from `quota_state`.
- [ ] At the limit, "Create organization" says why before the try.
- [ ] Each kind of quota has its own figure, state and refusal. A refusal says which quota it was, by its kind and its place, in the dock and in what an S3 tool is sent.
- [ ] No control inside an organization takes a quota above what the operator allows, and the refusal names the operator. The block "Quotas of acme" marks the quota that is in effect.
- [ ] A person without `quota:manage` has no control that changes a quota, and a quota field they can read says who can change it.
- [ ] A callout at a quota says that downloads, links and deleting still work, and who can raise the quota. No dialog that lowers a quota offers to delete anything.
- [ ] While Parcel keeps registration closed, the instance scope names every setting that is missing, and the sign-in screen gives no reason.
- [ ] A member who cannot open Usage and quotas reads no number of the organization, in a callout or anywhere else.
- [ ] An upload is ended only through a dialog that says what stops, what comes back and that nothing stored is deleted.
- [ ] An administrator of the instance reads no key, bucket or project of a running upload.
- [ ] The table of projects on Usage and quotas lists what the reader can reach and says nothing about the rest. Its empty sentence is true for a reader who reaches no project.
- [ ] A sentence about a person's limit of organizations says "created" and "still exist", and never "own".
- [ ] A quota that a person may read and not change is text, and not a field.
- [ ] A figure of storage counts what is stored, what uploads hold and what is deleted and still on the disk. No page says why deleted objects still count, and none counts down.
- [ ] Wherever a person is told to delete in order to make room for storage, the sentence about five minutes stands with it, and it names the hour of a download that is still running. It never stands for an object quota.
- [ ] A row of "Running uploads" has one label, "Not shown", for a name that the answer does not give. Nothing on the page tells a bucket that was deleted from one that the reader may not open.
- [ ] "Sent with" prints what the answer gives and takes nothing from another field. A key without its owner is named alone, and "Not shown" stands where the answer has neither a sender nor a key. The dialog names a key without a prefix by its name.
- [ ] One request that fails shows one error: above the table for a selection, and under the whole row for one row.
- [ ] No sentence of the dock gives a cause for `upload_timeout` that is true of only some of its causes.
- [ ] No page says that no upload is running. It says that none holds room.
- [ ] The instance scope shows no name of a project, a bucket or an object.
- [ ] A bar is never more than full, and a number that could not be read is never a zero.
- [ ] The box "Sign out all other sessions" is unticked on every load. No page ticks it, and nothing remembers it.
- [ ] The box stands before every button of its form, and its value goes with whichever is pressed.
- [ ] A sign-in that carries the choice says so at every step, in a sentence and never in a control.
- [ ] A stopped sign-in never reads "took too long" alone.
- [ ] Every result of ending sessions says that keys still work. No sentence says that nobody else is signed in.
- [ ] A number of ended sessions is the server's. Zero has its own sentence, and a sign-in names none.
- [ ] No page says "stolen", "hacked" or "compromised".
- [ ] The notice of an administrator's sign-out shows with two-step sign-in on and off, and one request marks it with the other notices.
- [ ] People has no button that signs out the administrator's own account, and shows nothing about a person's sessions before the press.
- [ ] The table of sessions never prints a user agent as it was sent.
- [ ] **0.37.** The audit log of the instance sends one request for one press, and none on focus, on a timer, on reconnecting or after an error. It never asks again for a page that is on screen.
- [ ] No filter, cursor or event of that page is in the address.
- [ ] The line about reading is plain text in every state that shows the filters, and nothing asks before a read.
- [ ] Each of the 45 actions reads in its plain words, and an action or a value that the interface does not know is shown as it was sent.
- [ ] The details of a read show every recorded filter and `older_than`, and state no number of events.
- [ ] The end of the list names no age and no total.
- [ ] No row of that page has a tone, and a user agent stands in the details alone, under "Client".

**Not allowed**

- [ ] No grid of statistic cards, no bento layout.
- [ ] No hero or welcome copy in the workspace.
- [ ] No pill around every value.
- [ ] No icon in a coloured circle, no sparkle.
- [ ] No sample data, placeholder chart or control that does nothing.

---

## 18. Governance and open decisions

### 18.1 Changes that need a design review

Font families, the icon system, the brand colour or status seeds, the spacing scale, control heights, the radius scale, the list of themes, the navigation order, the table interaction model, the scope markers of instance administration, and any new page template or in-house glyph. In moderation: the rules of the area in section 15.19, its severity table, which decisions ask for a typed confirmation, the three names of the public sharing values and the three words for a sharing state, which changes to the policy are marked "Weaker", when a review is marked "Closes links", whether a save may go out without a dry run, and what an owner is told when the instance refuses to share. In phase 2: which links get the share page and which the download page, what "Not available" covers, that one revocation has Undo and several are confirmed, the words of two-step sign-in, the wording of the detach dialog, the connect step, the table of [section 4.7](#47-who-decides-what), and the shapes of the three kinds of actor. In roles and access, since version 0.22: the groups and labels of the permission list in [section 15.33](#1533-roles), that a set a person cannot change is text, the words "project access" and "Give access", which removals ask first, what a lead of a team has, where a notice about a key is shown, and that a project someone was not given is absent for them. In sharing, since version 0.9: the labels and the order of the rules in [section 15.37](#1537-sharing-policy-and-settings), which changes a review marks "Looser", that a locked rule is a line and not a disabled control, that someone else's link is revoked only after a question, the two sentences every act on someone else's link shows first, and any control that would delete an object when a link expires. In ending sessions, since version 0.35: the words of the box and of its hint in [section 15.40](#1540-ending-sessions), that no page ticks it, where it stands, and that no sentence says that nobody else is signed in.

A change to `packages/tokens/tokens.json` or to `packages/brand/design/colors.json` must come with the regenerated `tokens.css`, `accent.json` and `contrast.md` in the same change.

### 18.2 Open decisions

| # | Decision | Owner | Until then |
| --- | --- | --- | --- |
| 1 | Whether the Iconsax MCP server can return more than its 1,210 icons. It has no plain tick and no plain close | Owner | Only icons the server returns are used, plus the two system glyphs in section 9.5 |
| 2 | JetBrains Mono files and licence text in the repository | Frontend | The font stack falls back to the system monospace |
| 3 | Licence of this repository, which decides how fonts and ecosystem marks may be redistributed | Owner | No third-party mark is committed |
| 4 | The caution hue. It was moved to yellow (`#746B00`, hue 104°) so that it stays more than 30° from the brand's amber danger colour in dark themes | Creative direction and the branding thread | The value stands; status always carries its icon and word |
| 5 | Rules in section 4 of the [engineering feasibility review](reviews/opus-feasibility.md) that this page does not yet repeat. Its row on audit filters no longer applies: the API now filters by project and resource | Creative direction | Where the two differ, the feasibility review wins |
| 6 | Captures of the bucket browser in OLED, both high contrast themes, Lunar and Lamplight, which [section 17.1](#171-required-captures) requires and the first review did not have | Frontend | Those five themes are approved for Settings only |
| 10 | Which categories are Critical, High and Routine. The table in section 15.19 is a proposal of creative direction, not a legal ranking. The server now holds it, so a change is a server change | Owner, with counsel | The table stands |
| 11 | A contact address of the operator, and an appeal form. The API has neither | Owner and backend | "Write to the operator of" the host, with no address. No appeal control is shown |
| 14 | How Archivo and Inter reach the report page that the server renders ([section 15.20](#1520-report-a-file)) | Backend | The page falls back to the system font, which the [review of the public pages](reviews/fable-public-pages-review.md) lists as a must-fix |
| 17 | Marks of sign-in providers, and of ShareX and Flameshot. They are trademarks, and decision 3 is open | Owner | Names in text. An upload key's tile carries the `monitor` icon. A tool's segment and a provider button carry none |
| 18 | Whether the instance itself can require two-step sign-in, of everyone or of its administrators. The product requirements name organizations only | Owner | Only an organization requires it. The instance scope keeps its recent sign-in |
| 19 | A link to a folder or to several files, which versions before 0.8 sketched in section 15.11 | Owner and backend | One link opens one object |
| 20 | Time for members to set up two-step sign-in before an organization's requirement shuts them out | Owner | It applies at once, and the review dialog names who is shut out |
| 21 | Questions 19 to 58 of [section 16.4](#164-questions-for-the-feasibility-review), as far as each is still asked | Backend | Each brief states what it assumes. An element with no API behind it is left out |
| 22 | A share link with an address of the owner's choice. The contract has none, and no brief designs one | Owner | Every address is the server's |
| 23 | A setting that deletes an object when its link expires. The owner ruled that expiry never deletes unless that is explicitly configured, and the server has nothing to configure | Owner and backend | Expiry deletes nothing, and every expiry field says so. A control for it needs a design review first, because it deletes |
| 24 | The longest lifetime of a link in an organization that has set none. The server's is 30 days, so a new organization has no permanent link until a person with `shares.settings.manage` chooses "No limit". Version 0.8 offered "Never" to everyone | Owner | As the server has it. The create dialog offers nothing beyond the limit and names it |
| 25 | Limits of the instance above an organization's sharing policy, for an operator who hosts several organizations | Owner | The organization is the top level, and "Parcel's default" is the server's built-in value |
| 26 | Telling the owner of a link that someone else changed or revoked it | Owner and backend | Nothing is sent. The link's page, its History and Activity show who did it |
| 30 | How long the events of the instance are kept. They hold the email address, the IP address and the browser of everyone who signed in, and today they never expire | Owner | Nothing expires. The audit log of the instance names no age and no limit, ends with "No older events.", and has no export ([section 15.41](#1541-instance-audit-log)). A limit, once decided, gets a sentence at the end of the list |

Closed:

| # | Decision | Outcome |
| --- | --- | --- |
| 7 | Whether an administrator of the instance may ever open a reported object | Closed by the owner: metadata only. Rule 1 of [section 15.19](#1519-moderation) stands. A change needs an ADR and a design review first |
| 8 | A recent sign-in before the instance scope opens | Built for the whole scope, reading included, with a fixed hour. [Section 15.23](#1523-sign-in-again-for-instance-administration) |
| 9 | What a disabled account is told at sign-in | Built: `403` `account_disabled` after the right password, with the operator's notice. [Section 15.1](#151-authentication) |
| 12 | Questions 10 to 15 of [section 16.4](#164-questions-for-the-feasibility-review) | Answered by the [moderation feasibility review](reviews/opus-feasibility-moderation.md) |
| 13 | A brief for public sharing | Written in version 0.5, and the Policy page is no longer held. The setting, its limit, its state, the attestation and the review are under "Public sharing" in [section 15.19](#1519-moderation); the area's callouts read `exposure`; the refusals an owner meets are in [section 15.21](#1521-moderation-states-in-the-workspace). The three reviews follow from screenshots. The two parts that waited for the server were closed with decision 16 |
| 15 | A notice for a signed link whose signature is expired or wrong | Closed by the owner: yes. A browser gets "This link no longer works", the same page as for a link that the sharing rules stopped. A program keeps the problem document. [Section 15.22](#1522-closed-links) |
| 16 | Questions 16 to 18 of [section 16.4](#164-questions-for-the-feasibility-review): the server's word on whether an attestation may be given, the number of public buckets for the review, and a member's knowledge of closed sharing before a refusal | Answered by the server and briefed in version 0.6. "Give attestation" follows `attestation_permitted`, and its reason is shown when it is false. The review reads the dry run as "Sharing after this change". The workspace reads `public_sharing` and disables what would be refused. Previews never close with sharing. The three reviews of these parts follow from screenshots |
| 27 | The questions about the product that ADR 0010 left open | Closed by the owner on 28 Dec 2026. The two permissions of owners stay out of custom roles. A key of a service account starts at 90 days and lives 366 at most, or less where the organization says so, and never forever, with notices 14 and 3 days before it expires. Project Member is a built-in role. Service accounts get S3 access keys. A team can have leads. [Sections 15.32](#1532-requiring-two-step-sign-in) to [15.35](#1535-service-accounts) |
| 28 | A way to disable a service account and enable it again | Closed by the owner on 28 Dec 2026: yes. Enabling brings back no key that was revoked or has expired. [Section 15.35](#1535-service-accounts) |
| 29 | A way back for a person who lost their only passkey or forgot their password (issue #61) | Closed by the owner on 28 Dec 2026: a recovery link that an administrator of the instance creates and hands over. It works once and for 24 hours, a new one ends the one before, and it can be revoked. Parcel sends no email, and nobody creates one for their own account. [Section 15.39](#1539-recovery-link) |

### 18.3 Change log

| Date | Version | Change |
| --- | --- | --- |
| 2026-12-27 | 0.1 | First version, aligned to the final brand: Folio mark, Berry palette |
| 2026-12-27 | 0.2 | After the feasibility review and the [first visual review](reviews/fable-visual-review.md). Type, control, row, icon, tile and layout tokens ship in `rem`. Full sidebar from `xl`, rail from `md`, inspector docks from `lg`. `Space` selects, `Ctrl Space` toggles, `Enter` opens; quick look, `Ctrl L`, `F2` and dragging rows are gone. The sidebar has a hairline in every theme. Appearance belongs to the account and to this browser. Project Access lists organization keys too. Containers are deleted only when empty; typing a name is not asked for objects. Filters collapse on phones. Previews come from the content origin, `404` stays neutral, and the head script carries a nonce |
| 2026-12-27 | 0.3 | Content moderation, after [ADR 0007](../adr/0007-content-moderation.md). New briefs: Moderation in the instance scope (15.19), the public report page (15.20) and moderation states in the workspace (15.21). Instance administration shows metadata only and never renders a reported object. Severity is derived from the category. The case page has no primary button; every decision takes a note, and removal, suspension and the release of a legal hold are typed. `j` and `k` move between cases. Eight icons join the registry. Public pages gain "Report this file" and neutral wording for files that are being checked or are blocked. A suspended organization is one full state. Marker 5 of the instance scope waits for the server |
| 2026-12-27 | 0.4 | After the [moderation feasibility review](reviews/opus-feasibility-moderation.md) and the [review of the public pages](reviews/fable-public-pages-review.md). Severity and reach are fields of the case, and the interface derives neither. The queue puts the most severe cases first and gains several categories at once, a legal hold filter, a sort menu and a search by reference. A closed link is "Closed", with no status code. The report page is the server's page at `/report`, with brand logo and type, larger field labels, a copy button that keeps its width and 44 px targets on phones. New briefs: closed links (15.22), signing in again for instance administration (15.23), restricted objects of a project (15.24) and the disabled account at sign-in (15.1). The suspend dialog no longer says that a disabled owner cannot read the notice. Decisions 7, 8, 9 and 12 are closed; 13, 14 and 15 are new. The Policy page waits for a brief on public sharing |
| 2026-12-27 | 0.5 | Public sharing. The Policy page is no longer held. It gains "Public sharing" as its first group: what the server serves now and why, read from `exposure`; the values "Off", "After a hash check" and "Without a hash check"; options that `PARCEL_PUBLIC_EXPOSURE` locks, shown and explained; a second mark in the review, "Closes links", with a "What closes" block; a result in the dialog after sharing changed; the attestation as a record, with dialogs to give and to withdraw it. The area's callouts read `exposure` and no longer say that objects are served when nothing is. Section 15.21 gains the wording for `403` `public_exposure_blocked` in the workspace. Decision 13 is closed, 15 is unchanged and 16 is new: "Give attestation" waits for the server's word on whether it is permitted, and "What closes" has no number yet |
| 2026-12-27 | 0.6 | After the server's answers to questions 16 to 18 ([ADR 0007](../adr/0007-content-moderation.md)). The review of the policy opens on a dry run. "What closes" becomes "Sharing after this change": the state before and after for public buckets and signed links in the words "Open", "Open after a check" and "Closed", the buckets, organizations and files that open and close, the time of the answer and "Check again". "Closes links" marks the review once, on the dry run's word, and no longer one setting by a rule. A save checks once more, stops when sharing or the policy changed meanwhile, lists what changed since the page was opened, and can go out without a check when the dry run fails. "Give attestation" is shown when `attestation_permitted` is true; when it is false the block gives the reason, and a record from before reads "No effect". The refusal is `409` `attestation_forbidden`. The workspace reads `public_sharing` from `/auth/config` and disables "Public", making a bucket public and the signed download method before anyone tries. Previews no longer close with signed links anywhere: the row "Signed links and previews" is "Signed links", both preview sentences and the grid line of section 15.21 are gone, and an object under review has no preview. Decision 16 is closed |
| 2026-12-27 | 0.7 | After the server's conditional changes ([ADR 0007](../adr/0007-content-moderation.md#decisions-on-outdated-facts)). A decision, a change of the policy, its dry run and the lifting of a suspension name the version they were made on, and the server refuses an outdated one with `409` `case_changed`, `policy_changed` or `suspension_changed` and the current state. Section 15.19 gains: a decision dialog that reads the case again when it opens; the callout "Not saved. This case changed while this dialog was open." with the lines of "What is different" and "Review decision again"; the refusal of a lift, "Not lifted.", with the suspension now in force; a review of the policy that is rebuilt from `current_policy`, also when the save itself is refused. The sentence that the API has no conditional save is gone. "Not sent. Check your connection and try again." is gone from the refusals of a decision and of the policy: a request without an answer reads "Parcel got no answer. The decision may have been saved.", and it can be sent again with the same `Idempotency-Key` without being applied twice. `409` `idempotency_in_progress` is never shown and is sent again with the same key. A `409` is a `caution` callout, and `danger` is kept for a request that failed. Under "After a hash check" the caption of "While an object has no scan result" reads "No effect now. This setting counts only while public sharing is set to Without a hash check.", with or without an attestation. Turning the scan of public objects off under "After a hash check" is no longer described as closing only: with an attestation in effect it leaves public buckets open without any scan, and the checkbox and its consequence say so |
| 2026-12-27 | 0.8 | Phase 2. Sharing follows the contract that arrived while this version was written; the rest is briefed ahead of its API. New briefs: Sharing with its links, the create dialog, a link's page and revocation with Undo for ten minutes (15.25), quick share by paste, drop and text snippet (15.26), upload tools for ShareX, Flameshot and cURL with a key limited to one bucket (15.27), S3 access (15.28), attached buckets with a connection test and a detach dialog that begins with what does not change (15.29), single sign-on in the instance scope and in the account (15.30), sign-in and security with two-step sign-in, passkeys and recovery codes (15.31), an organization that requires two-step sign-in (15.32), custom roles (15.33), teams and project access (15.34), service accounts (15.35) and usage and quotas for the organization and the instance (15.36). Section 15.11 is rewritten for the pages on the content address: a link gets a share page that displays its file or a download page that does not, a link with a download limit always the second, with the password page and seven states that do not open. A link's status is read from three values of the server. Section 15.1 gains provider buttons, the connect step, the second step and the passkey. Section 15.10 says that two pages carry its name. New section 4.7 says who decides each setting: the instance, the organization, the project's members or the person. The organization's sidebar gains Teams, Service accounts and Security, and section 13 the state "Set-up needed". The feature is called "two-step sign-in" everywhere. Eight icons join the registry. Questions 19 to 38 and decisions 17 to 22 are new. Left out because the contract has no API for them: an address of the owner's choice, sharing settings of a project, and filters for the list of links |
| 2026-12-27 | 0.9 | Sharing settings, link lifetimes and ownership of links, after three decisions of the owner and the contract that followed them. New brief: sharing policy and settings (15.37), with the organization's page, the project's tab as a table of what applies, where it comes from and what the organization fixed, a review of every save with one mark, "Looser", and the locked line that stands wherever a level above left no choice. Section 15.25: the permissions are the eight `shares.*`; a member sees "Your links" and a person with `shares.read.all` sees all, with an Owner column; a change, a revocation or a restore of someone else's link names the owner and says that the audit log records it, and such a revocation asks first; the table "Who may do what" replaces the permission-denied row; the status is read from `reach` and the filters are the server's; the create dialog starts at the project's lifetime, 30 days unless changed, offers nothing beyond the limit, takes a required password and answers `422` `share_policy_violation` field by field; "Share links are off" is a state of its own beside the instance's closing. Every expiry field says that the object stays. Section 15.26: bucket, names and folder come from the settings, and nothing is kept in the browser. Section 15.27: an upload key carries `shares.create`; every choice starts at "Follow the project"; the lifetime of a key's links is kept with the key, shown in the table and changed in a dialog; no set-up file holds a link's password. Section 15.13 gains the link expiry of a key, section 15.16 the plain words for share events and for acts on someone else's link, section 15.33 two rows for share links, section 4.7 the one setting with levels. The organization's sidebar gains Sharing, and Sharing a third tab. No icon is new. Questions 39 to 46 and decisions 23 to 26 are new |
| 2026-12-27 | 0.10 | After the server's answers to questions 31 and 32, on the branch `feat/s3-endpoint-attached-buckets`, which is not merged. Sections 15.28 and 15.29 are rewritten to its contract, each with a table of what changed. S3 access: the values come from `s3` of `GET /auth/config`, the region is the server's, and `null` is the state "Endpoint off"; S3 access keys are a list of their own, shown with API keys in one table with a column "Kind"; four scopes, a limit to a project or a bucket, an expiry the person must choose; no "Rotate", and a line that says what to do; five client tabs. Attached buckets: always read only, with no mode, no "Change mode" and no write test; three checks with Passed, Failed and Not run; eight reasons for a refusal, `private_address` and `endpoint_refused` among them; the index read from `sync_state` and `last_error`; "Refresh index" in place of a test of a saved connection; only the end of the access key ID; no SHA-256; a table of what applies to an attached object, with "Members only" while `shareable` is false; a detach dialog that counts what `dependents` holds; no state "Not configured". Section 15.19: a case about an attached file has no "Remove object" and no "Place legal hold". Section 15.13 says that the credentials table holds two lists, and section 4.7 names what the operator decides for attached buckets. No icon is new. Questions 47 and 48 are new |
| 2026-12-27 | 0.11 | After the [visual review of the sharing screens](reviews/fable-sharing-visual-review-1.md). Six corrections and no new brief. Section 9.4 names the four chevrons, `arrow-down4`, `arrow-up3`, `arrow-left3` and `arrow-right4`, because `arrow-up4` and `arrow-left4` are an arrow in a circle and an arrow in a square, and it gains a row for a link that opens in a new tab, `export-arrow2`. `arrow-up3`, `arrow-left3` and `export-arrow2` are new to its table and were looked up on the server. Section 15.27: the segments of "Tool" carry no icon, and `monitor` stays on the tile of an upload key; decision 17 says the same. Section 15.25: the Address column shows the path whole from `lg` and the copy button alone below that, and in the result of "Create link" the primary button is "Copy link", with "Done" a default button. Section 15.26: the result of a quick share has the same two buttons |
| 2026-12-27 | 0.12 | After the [second visual review of the sharing screens](reviews/fable-sharing-visual-review-2.md). Five lines and no new brief. Section 15.25: the Expires cell of a link that has ended is in `text-tertiary`, and on a phone the status label stands under the name in a row of 56 px, with no Status column. Section 15.26: on a coarse pointer the waiting dialog reads "Paste a picture, a file or text into the field."; when every file of a batch got its link, "Copy all links" is the primary button and "Done" a default button; and the title of a finished batch is "Link created" or "Links created", a count such as "2 of 3 shared", or "Not shared yet". The first and the third were already built |
| 2026-12-27 | 0.13 | After the server's sharing rules for signed URLs and attached storage, and the answer to question 47. No new brief. Section 15.37 gains two rules. "Signed URLs" (`require_revocable_links`), for an organization or a project, where a project can only be stricter: "Not allowed" refuses new signed URLs and stops the ones that exist at their next use. "Attached storage" (`share_attached_files`), "Members only" until somebody allows it, for a project or for one bucket, where the bucket wins; the organization has no such rule. A signed URL lives no longer than a share link may. The bucket's own choice is a select on the fact "Sharing" of an attached bucket, with a dialog each way. The review of a save gains a second mark, "Stops links", with a sentence for each of three changes that end something that exists. The form "Create signed URL" is briefed against the settings: who is offered which method, with nothing for a person who may create neither; what `effective` decides in advance; and the refusals `presigned_links_off`, `share_policy_violation`, `unprotected_links_off` and `object_password_protected`. By a decision of the owner a signed URL never opens what a password protects: a download by signed URL is refused where the settings allow no link without a password, and while the object has an active share link with a password. Section 11.15, after the [third visual review of the sharing screens](reviews/fable-sharing-visual-review-3.md): a route line that does not fit never scrolls sideways, the names of the earlier steps end in an ellipsis and the last step stays whole. Section 15.25: the label "Members only" for `reach` `members_only`, and a line under "Password" in the create dialog that says a password on a link stops the signed URLs that download its object. Section 15.29: share links follow `shareable`, which now has a second reason, `attachment_sharing_off`. Section 15.6 points to the form. A change of a bucket's rule is a third resource of `share_settings.update`. Question 49 is new |
| 2026-12-27 | 0.14 | After the build of the sharing settings and the answer to question 49. No new brief. Section 15.22 gains a fourth notice, "Stopped": a signed link for a download that a sharing rule stopped answers `403` and a browser reads "This link no longer works" and "Ask whoever sent it for a new one.", the same page for every reason, with no link. A program and a signed upload keep the problem document. An expired or wrong signature gets it too, which closes decision 15. Section 15.19 gains the body of "Dismiss case" for an object that changed at its source (`content_changed`), flagged, quarantined or not blocked, the two sentences of its result, and the line "The object changed at its source after the finding." in "What is different". After the first visual review of the sharing settings (S58, S60, S63, S67), section 15.37 gains four rules. A refused signed download keeps "Download" chosen and disabled, with the primary button disabled until the person chooses "Upload": a refusal never changes what the primary button does, and section 15.21 says the same for the operator's refusal. The first option of a select names the level above with that level's own value, read from the organization's answer. A value that a rule of the same level changed gets a `caption` line, "Shortened to this project's longest lifetime, 7 days." or "This project requires a password.", and both sketches of the project's page are corrected. The sentence about a download stands under the method, plain when known in advance and a `caution` callout after a refusal, where 0.13 said "Under the form". Offline, the page adds one line above the table and no second callout. |
| 2026-12-27 | 0.15 | After the [first visual review of the sign-on pages](reviews/fable-signon-visual-review-1.md) and the answer to question 33, on the branch `feat/sign-on-web`, which is not merged. No new brief. Section 15.1, the connect step: the address the provider reported stands on its own line in semibold, where 0.8 said plain text beside the name. The password step says "After you sign in, this Keycloak sign-in opens your Parcel account." and its button reads "Sign in and connect". The create step says "Your new account gets this address." The two later steps have "Back", which keeps the provider's sign-in, and "Cancel", which drops it, and signing out drops it too. Five lines for a return from the provider are added, and the provider buttons also stand under "Create your account". Section 15.30: the field "Kind", the three checks by name, "New providers start off.", the look of a provider's row, new words for "Turn off" and "Remove" with the sessions that end, the reason of a disabled "Disconnect" under the address, and two more answers on the account's page, of which "Authentik did not answer. Try again." never says "sign in another way". Section 15.31: an account without a password reads "No password set" and offers "Add password", the password dialogs name the providers that stay connected, and signing in again on an account with a provider only is "Continue with Keycloak". Section 9.4: "Sign-in and security" takes `lock`, and "Authentication" stays `security-user`. Section 17: the capture with passwords off is not owed, because the contract cannot turn passwords off, and the list of sign-on captures is longer. |
| 2026-12-27 | 0.16 | After the [second visual review of the sign-on pages](reviews/fable-signon-visual-review-2.md), on the branch `feat/sign-on-web`, which is not merged. No new brief. Section 15.1: the answer `sign_in_not_recent` gets a row in the return table and the page "Sign in again", with "Keycloak did not ask you to sign in again. Sign out of Keycloak, then try again.", the stage button "Sign in" on an account with a password, the provider buttons, and "Cancel" as a link at the foot. A provider button keeps `space-2` above and below its text. Section 15.30: a connected provider that is turned off keeps its row in the account, with "Off" under its name and without "Connect", and an account whose only provider is off reads "Keycloak is turned off, so this account has no way to sign in. Add a password." A row of either table grows only for a name that needs a second line, where 0.15 said every row has one height, and a header cell never wraps. Section 15.31: the password dialogs say of a turned-off provider "Keycloak stays connected and can sign in again if turned on." Section 17: the list of sign-on captures is longer. |
| 2026-12-27 | 0.17 | After the addendum to the [second visual review of the sign-on pages](reviews/fable-signon-visual-review-2.md) (N23, N24), on the branch `feat/sign-on-web`, which is not merged. No new brief. Section 15.30: under an issuer that the kind "Google" fixed, the sentence is "Google's address is fixed.", where the build said "Use the provider's HTTPS address." Section 15.31: where no connected provider is on, the sign-in-again dialog says "This change needs a sign-in from the last hour." alone, because it cannot offer a sign-in, and the line about the operator follows. |
| 2026-12-27 | 0.18 | After the second addendum to the [second visual review of the sign-on pages](reviews/fable-signon-visual-review-2.md) (N26). No new brief. Section 7.3 gains one rule: interface text uses typographic apostrophes and quotation marks, mono values keep the straight ones, and this document writes both straight. |
| 2026-12-27 | 0.19 | Before the pages of two-step sign-in and passkeys are built, against the contract on the branch `feat/sign-on`, commit `addc9f8`, which is not merged, and the two security reviews on that branch (OIDC review 3 and two-step review 1). Section 15.30: a provider's page says whether the provider reports the sign-in time (`requires_auth_time`), as "Reported" or "Not reported", read only. Section 15.31: the notices of a reset by an administrator and of wrong codes, which also open the page after the next sign-in; a passkey that cannot be used; removal that is refused, with its two reasons; the number of ended sessions; "Replace" for the authenticator app; a set-up that was stopped; the passkey is saved before it is named; codes of four groups, and the order of the first recovery codes sheet. Sections 15.23 and 15.1: the sign-in-again dialogs go on to the second step or take a passkey, and the codes of the app wait alone. Section 15.32: "Leave organization" for a member who is shut out, the wording for `provider_sign_in_counts` false, and the sign-in-again dialog over the review. New section 15.38, People, at `/admin/people`: find one account by its email address and reset its two-step sign-in. Question 50 lists what the contract cannot support yet. Section 17.1 gains the captures. |
| 2026-12-28 | 0.20 | After the [first visual review of two-step sign-in](reviews/fable-two-step-visual-review-1.md) (N1 to N10), on the branch `feat/sign-on-web` at `e08b47b`, which is not merged. No new page. Section 15.32: every number of the review and of the page comes from `total` and `using`, the names are the ten the server sends, and "and 4 more" and "All 14 in Members" open Members with the filter on; "Leave organization" is the kit's link with its underline. Section 15.31: the server keeps which notice was shown (`notice_pending`, and one request that marks it), so a notice opens the page by itself once for the account; a removal says "Other sessions that used it or added it are signed out."; the line of "Required by" shows once; a row's reason runs under the whole row. Section 15.23: one order inside every sign-in-again dialog, with the links in a row above the buttons; "Use a passkey" only where the account has one that can be used; no dialog opens another page, and a recovery code used in one gets a toast. Section 13: "Your session ended. Sign in to continue." Section 15.1: the heading "Ask the operator". Section 7.3: no line breaks inside "two-step" or "sign-in". Question 50 records what the server answered, and section 17.1 lists the captures. |
| 2026-12-28 | 0.21 | After the final security review of the sign-on fixes (N25, N26, N29), on the branch `feat/sign-on` at `859beca`, which is not merged. No new page. Section 15.31: the result of a removal never lets `ended_sessions` 0 read as "nobody else was signed in". It says "Other sessions may still be signed in." and offers "Sign out all other sessions", which ends them with one request, `DELETE /me/sessions`, and then gives the number. That request needs no recent sign-in, so no sign-in-again dialog opens over it. A sentence advises a new password and new recovery codes, each only where it applies. The confirmation is unchanged. The notice of a reset returns for the rest of its 30 days when two-step sign-in is turned off again, and does not open the page a second time. The request that marks notices as shown sends `through`, the time of the newest notice the page drew, as the exact string the server gave. Both notices can show at the same time. Question 50 is brought up to date, and question 51 records the request that ends every other session. |
| 2026-12-28 | 0.22 | Draft, before the pages of custom roles, teams and service accounts are built (issue #25), after ADR 0010 on the branch `feat/roles-teams-service-accounts`, which is not merged: the record as changed at `27f6287` for the owner's decisions of 28 Dec 2026, and the contract as far as `dae4caa`. [Sections 15.33](#1533-roles) to [15.35](#1535-service-accounts) are written again. Twelve rules stand for all three: the pages take the look and the parts of Members and of the sharing policy, with no new component in the kit; who may do what, by the four new permissions; how the interface follows "nobody gets more than they have", with the refusals the contract has so far; a set of permissions that cannot be changed is text and never disabled checkboxes; limits, a save without an answer, offline and the phone; and a project that someone was not given is absent for them, in every list and count, and its link reads as a project that does not exist. Roles: the matrix of 0.8 gives way to the grouped list of "Create API key", with its groups and labels in a table; five roles are built in, and Project Member, the fifth, has `org:read` alone; a role has a description, and "Held by" from `holders`; a custom role always has `org:read` and never the two permissions of owners; a role with permissions the person lacks is read only; the review of a save names who is touched and warns on the person's own role; a save on a role that changed answers `409` `role_changed`; a role in use is not deleted. Teams and project access: the word is "project access" and the button "Give access"; a team has members and project access in two tabs; a team can have leads, who add and remove its members and change its name and description and nothing more, with "Make lead", "Step down as lead" and a field for a member's ID where a lead cannot read members; removing a member has Undo and removing access asks first; "Why someone has access" is the inspector of a member, the Access tab of a service account and a new tab "Who has access" in a project, each the server's list; Members gains the inspector, a change of role and a removal; a member with no project gets a state of its own. Service accounts: no "Created by"; API keys and S3 access keys, the second kind for one bucket, one prefix and four operations; every key expires, 90 days from now unless something else is chosen and never beyond the organization's longest life, which owners set on the Security page ([section 15.32](#1532-requiring-two-step-sign-in)); notices 14 and 3 days before, as rows above the list, a count in the sidebar and a flag in every list of keys; a rotation keeps the old secret for one day unless something else is chosen, and revoking ends both at once; "Disable" and "Enable", each with a confirmation that names the keys; ten working keys of each kind; and a tag for a key that can change access. A team's icon is `profile-2user`. Section 15.16 has the plain words for the new events. From the [second visual review of two-step sign-in](reviews/fable-two-step-visual-review-2.md): the "Signing in" stage and the place of the mark after a change of window size (15.1), one wording for a sheet that is left (15.13, 15.31), the callout about passkeys for members and the server's sentence for administrators (15.31), a row's reason under the whole row in every table (12.2, 15.30), and the toast as it is built (11.10). Question 52 lists what the contract still has to answer. Decisions 27 and 28 were opened and closed in this version. |
| 2026-12-28 | 0.23 | After the contract for roles, teams and service accounts was written (issue #25), on the branch `feat/roles-teams-service-accounts` at `95c8f7d`, which is not merged and under a security review. Version 0.22 loses its "draft": [sections 15.32](#1532-requiring-two-step-sign-in) to [15.35](#1535-service-accounts) now use the names, fields and codes of the contract, and a sentence marked "Provisional" names only what the contract lacks. Changed with it: a notice about a key is for everyone with `service_account:manage`, also for a person who cannot rotate that key; the notices are `listKeyNotices`, and "Mark as seen" sends `through`; the list of teams has no column of leads, which the contract does not give, and marks the person's own teams with "You lead"; a team's members are read whole, so its leads stand first; a member's access is `getMemberAccess`, in pages; a person can end their own project access and cannot change it; project access offers no role that gives nothing in a project; "Nothing to open" follows `project:read`; the two lists of API credentials hold the keys of people alone, so "Created by" stays and "Acts as" is gone ([section 15.13](#1513-api-credentials)); a tab counts the rows it read, because `project_count` is not cut to what the caller can reach; and the table of refusals gains `name_taken`, `service_account_disabled`, `s3_key_revoked`, `s3_endpoint_disabled`, `permission_denied` and the fields the server refuses. In question 52, parts (d), (j), (m) and (o) are closed, and the others say what is closed and what is still asked. |
| 2026-12-28 | 0.24 | After the [first visual review of roles, teams and service accounts](reviews/fable-roles-visual-review-1.md) and the security review of the branch `feat/roles-teams-service-accounts`, whose fixes changed the contract as far as `bcefd32`. The branch is not merged. No new page. From the visual review: the scopes an account lacks are said once above the list and marked "not now", in place of a sentence under each box; the sentence for boxes a person may not tick counts them above five, and such a box has to look disabled; the roles list has a filter; the help under "Key expires" is corrected, since a key for a week gets the notice at 3 days; and section 17.1 names the two tablet widths that phase 2 is captured at, 1024 and 768. From the contract: counts leave out what the caller cannot reach, so a count and its rows agree, and a role that reads "Nobody" can still be refused with `role_in_use`, with words for that; a second rotation ends the older secret at once, and the rotate dialog warns; a key's row names its old secret from `previous_secret_expires_at`, also for a person's key ([section 15.13](#1513-api-credentials)); a signed URL ends with the key that made it, the revoke, disable, enable and delete dialogs say so, and a visitor of such a URL gets the notice of [section 15.22](#1522-closed-links) for `signature_revoked`; and the sidebar count is `unseen`, without a plus sign. The two field names are provisional until the branch reports its final commit. In question 52, part (q) is closed, and parts (f), (h) and (n) are brought up to date. |
| 2026-12-28 | 0.25 | After the final commit of the branch `feat/roles-teams-service-accounts`, `bedb607`. The contract is the same there as at `bcefd32`, so the names `previous_secret_expires_at` and `unseen` are final and are no longer marked provisional. No new page and no new element. Two things are said that 0.24 left out. A rotation ends signed URLs too: a URL names its key in `signer`, the token has a new start after a rotation, and so the rotate dialog and the callout before a second rotation name the URLs, also for a person's key ([section 15.13](#1513-api-credentials)), and the notice of [section 15.22](#1522-closed-links) counts a rotated key among its causes. And a delete of a role that is refused with `role_in_use` while `assigned` is 0 drops the sentence "Nobody has it." from its confirmation. Section 17.1 lists the captures. |
| 2026-12-28 | 0.26 | After the [second visual review of roles, teams and service accounts](reviews/fable-roles-visual-review-2.md) and the last commits of the branch `feat/roles-teams-service-accounts`, which ends at `6f8c525`. The contract gained descriptions and no field. No new page and no new element. From the review: the enable dialog gives the day each key expires and takes the build's first line (N40); a key that is stopped, revoked or expired shows no sentence about an old secret, which 0.24 had wrong (N45); the sentence about listing with a prefix stands only where the key may list; `Leave "…"?` has its sentences for a team with no project; and "Limited to" reads "A project you cannot open" or "A bucket you cannot open" and never an ID (N44). From the backend: rule 12 of [section 15.33](#1533-roles) gets the two exceptions of ADR 0010, for `api_key:read` and `audit:read`; the details of an upload through a signed URL name the key that made the URL, and a download writes no event ([section 15.16](#1516-activity)); and "Last used" of an API key counts the use of its signed URLs. Question 52 (k) and (q) follow. Section 17.1 lists the captures. |
| 2026-12-28 | 0.27 | After [Delta 1 of the second visual review of roles, teams and service accounts](reviews/fable-roles-visual-review-2.md). One sentence of 0.26 was wrong. It named "Active" and "Expiring" as the statuses of a key that works. A key that was not used for 90 days reads "Unused" and works too, and a rotation does not change that, so such a key said nothing about an old secret that still worked (N54). [Section 15.35](#1535-service-accounts) now says it by what does not work: a key shows the sentence unless it reads "Stopped", "Revoked" or "Expired", or "No bucket" on the page Upload tools. [Section 15.13](#1513-api-credentials) names the two caution statuses. Section 17.3 has the line. No new page, no new element and no new capture: a fixture checks it. |
| 2026-12-28 | 0.28 | Draft, before the pages of organization quotas are built (issue #26). It follows ADR 0011 as revised at `e544c10` for the owner's decisions of 28 December 2026, and the contract at `06b4efc`, both on the branch `feat/org-quotas`, which is not merged. [Section 15.36](#1536-usage-and-quotas) is written again and replaces the sketch of 0.8. No new element: the bar and the cell of the bucket list, the figures of the project overview, the callouts, the fields of the bucket's form, the dialogs of the instance scope and the row under "Needs attention". There are two kinds of quota, storage and objects, each with its own figure, state, notice and refusal, at four places: what the operator allows an organization, the organization's own quota, a project's and a bucket's. Members with `quota:manage` set the last three, never above what the operator allows, and the refusal names the operator. `bucket:update` alone no longer changes a bucket's quota. The pages name the quota with the least room, so that nobody raises one that changes nothing. The organization's page is for a person whose organization role has `bucket:read`. It shows what the organization uses of both quotas, the two places that hold all of it with the one in effect, and its projects, the largest first, each opening to its buckets. The marks are the server's, 75%, 90% and 100% unless changed: the share is the status, every mark writes an event, and the last mark before the quota adds the row under "Needs attention" and what an owner can do. There is no email. At a quota only what needs more room stops, and the callout says that downloads, links and deleting still work and whom to ask, without a number. A refusal names the place and the kind, in the transfers dock and in what an S3 tool is sent, and "Retry" stays. Every change of a quota is an event. A quota below what is used is never refused and deletes nothing, and both sides read the effect before and after. Instance, Organizations lists the organizations with their numbers and no name of what they hold, sets what one is allowed or returns it to the default, counts again, and shows the instance's values, with no control. Instance, Authentication says when Parcel keeps registration closed because a default quota is missing, and names the setting. Instance, People shows how many organizations a person can create and changes it, and a person at that limit reads the server's sentence in the form. The project overview draws its two figures against the project's quotas and gives the organization's use in one line. Sections 4.2, 4.7, 6.3, 9.4, 15.3, 15.4, 15.5, 15.14, 15.18, 15.28, 15.30, 15.33 and 15.38 follow, and sections 17.1 and 17.3 have the captures and the lines. Question 53 lists what neither the ADR nor the contract says, and every such sentence is marked **Provisional**. |
| 2026-12-28 | 0.29 | After the contract of organization quotas, at `29f325c` of the branch `feat/org-quotas`, which is not merged and whose security review is running. [Section 15.36](#1536-usage-and-quotas) takes the contract's names for the fields, the paths, the codes and the events, and loses every "until then" that the contract made true. What changed in the design: a figure takes its tone from the mark of its own kind, `bytes_notice_percent` or `objects_notice_percent`, and never from `quota_state`, which is one state for both. The callout at a quota names its kind from those fields. Between the organization's two quotas a tie shows the operator's as the one in effect. A change inside an organization sends only the quota that changed. The form that creates a bucket has no quota fields without `quota:manage`. "Create organization" is disabled at the limit with its reason, from `GET /me`, and the default of the instance is always named in the dialog of Instance, People. The project overview reads the use of the project and no longer adds up buckets. A changed default is an event in the Activity of the organizations it reaches. The server's sentence of a refusal says who can give more, an owner or the operator. Question 53 is answered but for two parts: the values a person saw in a change inside an organization, which the backend has for a later round, and the marks for a person who reads one project. Sections 4.7, 15.3, 17.1 and 17.3 follow. |
| 2026-12-28 | 0.30 | After [visual review 1 of organization quotas](reviews/fable-quotas-visual-review-1.md), on the pages as built at `53a0d6c`, and after security review 1 of the backend, `docs/design/reviews/opus-quotas-review-1.md` at `a98dae5` of the branch `feat/org-quotas`, which is not merged and whose verdict is NO-GO. The lead decided four things on the security review. One is in the contract at `2d59186`, and what this version adds for the other three is provisional, with question 54. One: a person's limit counts the organizations they created that still exist, whoever owns them now, so handing one over gives no place back. The sentences on the chooser, in the form, on Instance, People and in its dialog say "created" and "still exist". Two: the usage of an organization lists the projects that the reader can reach, and its first line stays the whole organization. The page says nothing about the difference, as rule 12 of section 15.33 asks. Three, and new: "Running uploads", a page under Usage and quotas where the people who set quotas see the requests that are arriving and hold room, and end one or several after a dialog. An administrator of the instance ends the running uploads of one organization without reading a name. No new element. Four: a change of a quota inside an organization names the values the person saw, and `409` `quota_changed` keeps the dialog open with what the quota is now. From the visual review, where the brief was wrong or behind the build: a figure reads what a place uses, stored and held together, with the share rounded down; a project and a bucket keep their bar against their own quota; a bucket's row on the usage page opens a dialog with the quotas alone; after `422` the page shows its own refusal with the new number; the owners' callout is paragraphs and no list, and ends with a link for an administrator of the instance; the transfers dock writes the sentence for all seven refusals; a quota that can be read and not changed is text and no field; the limit sentence has a second ending where the limit is below what the person created; and the callout on People names the limit and not what is left. Sections 15.3, 15.5, 16.4, 17.1 and 17.3 follow. |
| 2026-12-29 | 0.31 | After the contract round for the lead's decisions on security review 1, at `faa580a` of the branch `feat/org-quotas`, which is not merged and whose second security review is running. [Section 15.36](#1536-usage-and-quotas) takes the contract's names and loses every Provisional of question 54. "Running uploads" is `GET /orgs/{org}/running-uploads` and `POST /orgs/{org}/running-uploads/end`, with `quota:manage` and a session, and an administrator of the instance has the same two with numbers alone. What changed in the design there: a row has the one label "Not shown" for a project or a bucket that the answer does not name, whether it was deleted or the reader may not open it; the column "Last data" is gone, because the server ends an upload that sends nothing for a minute; the line above the table counts objects too; ending says "within a minute", as the server frees the room when the request has stopped; and the empty page says that no upload holds room, not that none is running. The sender's rows in the dock follow the codes `upload_ended`, `upload_ended_by_operator` and `upload_timeout`. New: deleted and replaced objects count toward a storage quota until they are gone from the disk (`deleting_bytes`). A figure counts them, the tooltip of its bar names them, and one sentence, "A deleted object frees its room after about five minutes.", stands wherever a person is told to delete in order to make room: the callout at a storage quota, the owners' callout, the result of a deletion and a refused row of the dock. No page counts down or says why the number stays. A replacement needs room for the whole new object, and its refused row says so. `409` `quota_changed` inside an organization has `current_usage`, `current_project` or `current_bucket`, and the dialog takes its numbers from it. `project_count` counts the projects that the reader can read. The app has no dialog that deletes an organization, so `409` `organization_not_empty` has no page yet, and "delete" in the limit sentence is plain text. The limit sentence says how many organizations to delete, and that an organization counts after the person left it. An event of a mark counts what is stored, so a status can be further than the last event. The details of a row of Instance, Organizations are named, with the slug. The citations of `ba20ba9` read `2d59186`. Sections 16.4, 17.1 and 17.3 follow. |
| 2026-12-29 | 0.32 | After the backend round for security review 2, at `e182f30` of the branch `feat/org-quotas`, which is not merged and whose re-check is running, and after [visual review 3](reviews/fable-quotas-visual-review-3.md) with its Delta 1, which approved the pages as built at `181e259` of `feat/quotas-web`. All of it is in [section 15.36](#1536-usage-and-quotas). From the contract: a reader of "Running uploads" with a custom role may get `sent_by` as `null`, and `prefix` and `owner` of `used_key` as `null`. "Sent with" prints what the answer gives, part by part, with a table of the eight cases: a key without its owner is named alone, "Not shown" stands where the answer has neither a sender nor a key, and the dialog names a key without a prefix by its name. The one sentence about deleted objects has the hour: "A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it.", in the two callouts, on a refused row of the dock, in the result of a deletion and on a refused replacement. A download of a deleted or replaced object ends within the hour, and no page shows it. The sentence of the dock for `408` `upload_timeout` is "This upload took too long, so Parcel ended it. Check the connection and try again.", because the code now also covers an upload that lost its room. A second part below 5 MiB answers `422` `validation_failed`, and the dock has no row for it, because it sends none. Three quotes of the contract are replaced by its words since `e182f30`: `deleting_bytes`, what is refused at a quota, and what ends an upload. `quota_state` counts what 0.31 drew. From visual review 3: the phone row of "Running uploads" with one left edge and a key of two lines at most; one error for one failed request, above the table for a selection; the whole key in the title of the dialog, cut at 48 characters; the plural sentences of the dialog; the reason "Connection lost." as text in a dialog; the tooltip under its bar; the name column with the spare room; and "delete it" where one organization was created. Question 55 in section 16.4 is new, and sections 17.1 and 17.3 follow. |
| 2026-12-29 | 0.33 | Draft, before the pages of the recovery link are built (issue #61). It follows the owner's decision of 28 Dec 2026, and the contract and the addition to ADR 0009 in the working tree of the branch `feat/recovery-link` on 29 Dec 2026, which were not committed. New: [section 15.39](#1539-recovery-link). No new element and no new icon. On Instance, People the result gets the fact "Recovery link" and the action "Create recovery link" beside "Reset two-step sign-in", and a table says which of the two fits which loss. The confirmation says what the link does to the person when it is used, and its button is the ink primary and not `danger-solid`, because the press removes nothing. The link is shown once in the sheet of section 15.13, hidden after the `#` until "Show", with its expiry and one sentence about handing it over, and with no way to send it. A link that waits reads "Not used yet" with its expiry and "Revoke link", which asks first, and the action reads "Replace recovery link". The administrator's own account has neither action. A disabled account has the button disabled with the server's sentence. `provider_sign_in` is told after the press and offers "Reset two-step sign-in", and `last_sign_in_method` at a reset now offers "Create recovery link", so each refusal leads to the action that works. A create that got no answer is sent again with its key, and a link that cannot be shown again is replaced. The recovery page is a stage at `/recover#<token>`: one field under the existing minimum length, with what the press does written above it. The server says nothing about the account and signs nobody in, so the page names no address and "Set password" leads to the sign-in form with "Your new password is set. Sign in with it." After that sign-in the person reads the reset notice of section 15.31, word for word. A link that is unknown, used, expired, replaced or revoked is one state with the server's sentence. `/recover` without a token says that the operator can give a link, and "Forgot?" on the sign-in screen leads there. A use that got no answer never reads "Not sent", because the password may be set. Sections 4.6, 4.7, 9.4, 15.1, 15.18, 15.31 and 15.38 follow, sections 17.1 and 17.3 have the captures and the lines, decision 29 is closed, and question 56 lists what the contract does not say: the lifetime as a number, whose link it is, what became of a link, the records, a notice that its reader cannot act on, and a link that waits and opens nothing. |
| 2026-12-30 | 0.34 | After [review 1 of the recovery link](reviews/fable-recovery-link-review-1.md), of the pages as built at `293e556` of the branch `feat/recovery-link-web`, which has the server's fixes merged and is not merged itself. All of it is in [section 15.39](#1539-recovery-link). From the contract: `reset_by` tells a recovery link from a reset, so a link that was used has its own notice, "Someone used a recovery link", and the reset notice of section 15.31 keeps its words for a reset. The new notice names no method that was removed, and its last sentence sends a reader who does not know the password to the operator for a recovery link. While `password_from_recovery_link` is true, that reader changes the password without the current one. A link also stops when its creator has a new password and when a provider alone opens the account, and `recovery_link_expires_at` is null for as long. Parts (b), (e) and (g) of question 56 are answered. From the review: the hidden part of the link is one run of eight dots that never breaks; the box of the sheet stands at the left and "Done" at the right; "Expires" and its time stand on one line on a phone; the three buttons of People fit in one row at 768; the line of the heading is kept while the link is checked, so the address never moves; the stage changes once after the password is set; the stage button keeps its place while it is pending; the mark keeps its height between the sign-in screen and the recovery page; and the heading of a check without an answer is "Cannot reach the server". Section 17.1 follows. |
| 2026-12-30 | 0.35 | Draft, before the pages of ending sessions are built (issue #62). It follows the contract at `a41257d` of the branch `feat/end-sessions`, the part "Ending a stolen session" of ADR 0009, and finding S1 of the security review `docs/design/reviews/opus-end-sessions-review-1.md`. New: [section 15.40](#1540-ending-sessions). No new element and no new icon. The sign-in form gets one checkbox, "Sign out all other sessions", under the password field and before every button, with the hint "Use this if you keep getting signed out, or if someone else may be signed in as you." It is unticked on every load, and its value goes with the password, a passkey or a provider. A sign-in that carries it says so in one sentence at the second step and on the connect step, and never in a control. After it, Sign-in and security opens with the result "All other sessions are signed out", which names no number and says what to check. A stopped sign-in no longer reads "took too long" alone: the callout names both causes, and where the sign-in had no box it suggests the box and never ticks it. The session-ended dialog gets the same box, because a person without a second step whose session keeps ending reads that dialog and no other page. The page Sessions is briefed: the list, "Sign out" for a row, "Sign out all other sessions", and four steps for a person who thinks that someone else is signed in. On Instance, People the result gets a fourth action, "Sign out everywhere", first in the row. Its confirmation says that it takes away no way to sign in, its button is `danger-solid`, its result gives the number of sessions, and zero has its own sentence. The administrator's own account has no such button. The person reads the notice "An administrator signed you out everywhere" on Sign-in and security for 30 days, after the wrong codes in the fixed order and with two-step sign-in on and off. The one request marks it with the others, which ends the redirect at every sign-in that finding S1 describes, and inside the session-ended dialog a toast says it. Sections 4.6, 4.7, 9.4, 13, 15.1, 15.17, 15.18, 15.23, 15.31, 15.38, 15.39 and 18.1 follow, sections 17.1 and 17.3 have the captures and the lines, and question 57 lists what the contract does not say: whether a running sign-in carries the choice, the number that a sign-in ended, why a sign-in was stopped, and a notice after a press that ended nothing. |
| 2026-12-30 | 0.37 | Draft, before the page of the instance's audit log is built (issue #59). It follows the contract at `a73a2fc` of the branch `feat/instance-audit`, which is final and not merged, the part "The log of the instance" of ADR 0004, and the [security review](reviews/opus-instance-audit-review-1.md). New: [section 15.41](#1541-instance-audit-log). No new element and no new icon: the page is the list of Activity with its rows, its day headings and its inspector. It is "Audit log" at `/admin/audit`, the last row of the instance's sidebar, with `activity`. Reading it is an event, so the page sends one request for one press and none by itself: not on focus, on a timer, on reconnecting or after an error, and never again for a page that is on screen. "Load newest events" and "Load older events" are the two ways to more, the list says the time it is from, and it is kept while the instance scope is open. Nothing of the page is in the address, which is the one exception to section 4.6: a filter in a link would be recorded in the name of whoever followed it, as finding S1 of the review describes for the API. One paragraph of plain text says that reading is recorded, and an administrator's own events carry "You", so their reads stand in the list. Each of the 45 actions has its plain words and what follows its target, in the patterns of Activity and with the words that the History of a case already has. The filters are an action or a group of actions, an account found by its whole address or taken from an event, and two times. "Configuration" has no row for all of it, because the request takes one start. The details show every fact of an event and the record as it was sent, and for a read its filters and the page it was. The states include one of this page's own, "The events are not loaded." Sections 4.6, 9.4, 15.18, 15.36 and 15.38 follow, sections 17.1 and 17.3 have the captures and the lines, decision 30 is how long these events are kept, and question 58 lists what the contract does not give and what the feasibility review has to check: names beside the IDs of a read, one filter for the configuration, a filter for Parcel's own events, and the three places of the app that could ask for loaded pages again. |
| 2026-12-30 | 0.38 | After the [visual review of the instance audit log](reviews/fable-instance-audit-review-1.md), on `feat/instance-audit-web` at `90b1e77`. No new brief, and no new element. [Section 15.41](#1541-instance-audit-log) gains what the review found the brief had left open or had wrong. On a phone and in a window less than 40 rem high the page scrolls as one, because the list with its own scroll was a strip of 96 px at 200% zoom. The current row keeps the colours of its text. An event without `user_agent` has no browser. A date and a time each stay whole, and a date with its time breaks only after the comma. In a row of two lines the words and a linked target share one line. In the details a value in the interface's words is text and `code-small` is for what a person copies, a change of a sentence stands as "Before" and "After", "Filters" of a read is a label with its rows indented, and the quiet buttons keep the weight of a label. An error on a later page is one line in the status line. The offline callout has no "Showing data from" on this page. The words gain their cases of none: "nothing was set up", "no account was connected", "none was wrong" and "none, not changed", and " · " stands before "first account" and before the category of an opened case. Section 17.1 gains the captures that show these. |
| 2026-12-30 | 0.39 | After the [visual review of Sessions](reviews/fable-account-sessions-review-1.md), on `feat/account-sessions` at `a76ed4d` (issue #69). In [section 15.40](#1540-ending-sessions), step 2 names the password only on an account that has one. The result of a removal says where the link to Sessions goes. The toast after the dialog and the sentence on People have the words of 0.35 again. The current browser reads "Just now". When a row leaves, the columns stay in place and focus moves to the next button. A failure under the primary button leaves the page title in place. |
