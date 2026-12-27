# Parcel design system and interface contract

| | |
| --- | --- |
| Status | Normative |
| Version | 0.7 |
| Last reviewed | 2026-12-27 |
| Applies to | `web/`, `packages/ui`, `packages/tokens`, the public download and share pages, the pages the server renders in `backend/internal/publicpage`, and every screenshot used for approval |
| Related | [Colour contrast report](contrast.md), `packages/brand/BRAND.md`, `packages/brand/design/colors.json`, `packages/tokens/tokens.json`, [engineering feasibility review](reviews/opus-feasibility.md), [visual review](reviews/fable-visual-review.md), [ADR 0007: content moderation](../adr/0007-content-moderation.md), [threat model](../security/threat-model.md), [moderation feasibility review](reviews/opus-feasibility-moderation.md), [review of the public pages](reviews/fable-public-pages-review.md), [guide to Cloudflare's CSAM Scanning Tool](../self-hosting/cloudflare-csam.md) |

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
Instance                      one Parcel deployment
└─ Organization               tenant: members, roles, credentials, quotas, audit log
   └─ Project                 working context: everything below belongs to one project
      ├─ Buckets → Objects    object storage
      ├─ Assets               media view over objects, with variants
      ├─ Zones → Rules        CDN delivery
      ├─ Repositories → Packages → Versions
      ├─ Releases → Files
      └─ Share links
```

The API names these `orgs` and `projects`. The interface says "organization" and "project". The screen that older notes call workspace selection is the organization chooser ([section 15.3](#153-organization-chooser)).

Every person has one personal organization, which cannot be shared or deleted. It is listed first in the switcher with a "Personal" tag. Its settings leave out Members and deletion and say why.

### 4.2 Scopes

There are four scopes. Each has its own sidebar content inside the same shell, and the scope is always readable from the sidebar header and the breadcrumb root.

| Scope | Entered from | Sidebar header shows | Sidebar content |
| --- | --- | --- | --- |
| Project | Default after sign-in | Organization tile, `organization / project` | The eleven project areas below |
| Organization | Switcher, "Organization settings" | Organization tile and name, "Back to project" row | Projects, Members, Roles, API credentials, Audit log, General. Usage and quotas joins them when the server reports it |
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
| 7 | Sharing | `link-2` | Share links and their limits |
| | *8 px gap* | | |
| 8 | Analytics | `chart-2` | Traffic, storage and download measurements |
| 9 | Activity | `activity` | Audit trail for the project |
| | *8 px gap* | | |
| 10 | Access | `key` | Members of the project, API credentials, publishing tokens |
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
| `/:org/-/…` | Organization scope |
| `/account/…` | Account scope |
| `/:org/:project/storage/-/restricted` | Restricted objects of a project ([section 15.24](#1524-restricted-objects-of-a-project)). A bucket name has at least three characters and starts with a letter or digit, so `-` is never a bucket |
| `/admin/…` | Instance scope. Every page needs a sign-in from the last hour ([section 15.23](#1523-sign-in-again-for-instance-administration)) |
| `/admin/moderation`, `/admin/moderation/cases/:case`, `/admin/moderation/suspensions`, `/admin/moderation/scanners`, `/admin/moderation/policy` | Moderation ([section 15.19](#1519-moderation)) |
| `/report`, on the app's address | The report page ([section 15.20](#1520-report-a-file)). The server renders it. The app opens it with an ordinary link and a full page load, never through the router, and the development proxy sends it to the server. No organization can take the slug `report` |
| `/c/{bucket ID}/{key}`, on the content address | A file. A browser that asks for a closed one gets a notice ([section 15.22](#1522-closed-links)) |
| Public, outside the app shell | Download page and share page |

List state lives in the URL: prefix, filters, sort, view mode, selected object. A copied URL reopens the same view.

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
| Needs attention | `caution` | `warning` | Expiring, Degraded, Over 80% of quota, Unsigned |
| Failed, blocked | `danger` | `danger` | Failed, Offline, Quota exceeded, Revoked |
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
| Disclosure and menus | `arrow-down4` and its `up`, `left`, `right` siblings | Go to | `arrow-right3` |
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

The eight in the last four rows were confirmed against the server for version 0.3. `flag` is the area and the act of reporting. It is never the status of an object: an object under review takes the `warning` icon of section 6.4.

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
- Where undo is possible (removing a share link, deleting one object in a versioned bucket), act at once and offer Undo in a toast instead of asking.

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

- Bottom right on desktop, bottom centre on a phone. Width `--pc-layout-toast` (360 px). `bg-inverse`, `text-inverse`, radius `md`, `--pc-shadow-2`.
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
| **Session expired** | The session ended | A dialog over the current page asks to sign in again and then returns to the same place with unsent form input kept. The page underneath keeps what it showed and adds no error of its own; the dialog is the only message, with the email address filled in |
| **Sign-in too old** | A page of the instance scope answers `403` `recent_sign_in_required`, because the sign-in is older than one hour | A dialog over the page asks for the password again and then continues in the same place, with typed input kept. See [section 15.23](#1523-sign-in-again-for-instance-administration) |
| **Read only** | The instance or bucket is in read-only mode, or the quota is exhausted | A callout states it. Write actions are disabled with the reason |
| **Pending** | A change was sent and is not yet confirmed | The row shows the new value with a spinner. On failure it reverts and shows the error on the row |
| **Suspended** | The operator of the instance has suspended the organization, and the API answers `403` `organization_suspended` | One state fills the work area of every page of that organization, with the operator's message. See [section 15.21](#1521-moderation-states-in-the-workspace) |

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
| | Assets, CDN, registries, releases, sharing, analytics, and the rest of instance administration |

Public sharing is briefed since version 0.5: the Policy page of [section 15.19](#1519-moderation) holds the setting, and [section 15.21](#1521-moderation-states-in-the-workspace) holds what an owner reads when the instance refuses to share. Since version 0.6 no part of it waits for the server: the review reads a dry run, "Give attestation" follows `attestation_permitted`, and the workspace reads `public_sharing` before anyone tries. Since version 0.7 a decision, a save of the policy and the lifting of a suspension are refused when they were made on an outdated page, and each can be sent again without being applied twice.

### 15.1 Authentication

**Question:** How do I get in? **Template:** Stage.

Covers sign in, create account, accept an invitation, recover access and the second factor. The server's authentication settings decide what appears: registration is open, by invitation only, or in first-run setup. A method the server does not offer is absent, not disabled.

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
- When the server offers a second factor, it is the next step on the same stage: the heading changes and the mark stays where it is.
- **Invitation.** The page reads the token from the URL fragment and then clears the fragment. It shows the organization, the role and the invited email address before asking for anything. If an account with that address exists it offers sign-in; otherwise it offers to create the account.
- **First run.** On an instance with no account yet, registration asks for the setup token together with the first account's details, and links to the self-hosting guide for where the operator finds it.
- States: instance unreachable ("Cannot reach storage.acme.dev"), registration by invitation only (says so and offers sign-in), invitation expired or already used, too many attempts (says when to try again).
- One quiet link, "Report a file", sits at the foot of the column on the sign-in screen and leads to the report page ([section 15.20](#1520-report-a-file)). It is the way to the operator for someone who has only the instance's address.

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
- Below the list: "Create organization" for a new team organization.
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

**Bucket list** (the area's landing page). A table of buckets: name, visibility (Private or Public, as a status label with `lock` or `global`), object count, size against quota with a 4 px bar, created. Space reserved by unfinished uploads counts toward the quota and is drawn as a second, lighter segment of the bar, with its figure in the tooltip. Primary action "Create bucket", a dialog: name with live validation of the naming rules, visibility defaulting to Private, and an optional quota.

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
- A failed row says why (quota, permission, connection, name not allowed) and keeps its retry.
- Progress is announced at start, at each quarter and at the end, not on every tick.
- The bar's fill is the share of bytes sent. A finished row shows its status and no bar.

**Unfinished uploads.** The bucket menu opens a table of multipart uploads that were started and never completed: key and started, each with Abort; parts and size held load when a row is opened. The page says that these hold quota until they are completed or aborted.

**Versions.** When the server supports object versions, "Show versions" expands each object into its versions: version id in mono, size, modified, and a "Current" tag, with Download, Restore as current and Delete this version. Until then the control is absent.

**Row menu and context menu.** Open, Download, Copy key, Copy public URL (public buckets only), Create signed URL, Edit metadata, Delete. Folder rows offer Open and Copy prefix; the API has no folder deletion, so a folder is emptied by selecting what is in it. Rename, Move and Copy appear only when the server offers each as one operation; the interface never imitates them with a download and a second upload. "Create share link" appears when sharing exists.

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
- **URLs.** A block with tabs. Public: the object's public URL in a public bucket; in a private bucket the tab says the bucket is private and points to Signed. Signed: a form for the method (download or upload) and an expiry of up to seven days, and for uploads the exact content type and a maximum size; the result shows when it stops working. A signed URL is a bearer credential: it is shown in the dialog with a copy button and never in a toast, a route, a log or an approval screenshot. CDN: one URL per zone and hostname, when zones exist. Each tab also gives the CLI and cURL command.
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

**Question, from a visitor:** What was I sent, and how do I get it? **Template:** Public.

```text
[instance logo]

▣  quarterly-report.pdf
   2.4 MiB · PDF document · shared by mira@acme.dev
   Expires in 3 days · 2 of 5 downloads used

   [ preview ]

   [ Download ]      Copy link
```

- One column, 560 px for a single file and 960 px for a folder or several files, which show as a table with per-file download and "Download all".
- States the facts a cautious person wants before clicking: file name, size, type, who shared it where the sharer allowed that, when it expires and how many downloads remain.
- Preview for images, video, audio, PDF and text within a size limit. Other types show the tile and facts. Shared HTML and SVG are never rendered as live documents.
- **Password.** A protected link shows the name of the sharer and one password field first. Nothing about the content appears until it is correct. Paste works.
- **Raw and embed.** An image or video link opened directly by a browser or an embedding service returns the file itself where the sharer enabled that; the page is for people.
- No sign-in prompt, no advertising, no upsell. The footer is one line: "Delivered by Parcel" and "Report this file", which opens the report page with this link filled in ([section 15.20](#1520-report-a-file)). On a password-protected link the footer link is there before the password is entered.
- Works without JavaScript for the facts and the download.
- States: expired ("This link expired on 24 Dec 2026"); download limit reached; revoked by the sender; wrong password with the attempts left; file removed; file still being checked ("This file is being checked. Try again in a minute.", with the time from `Retry-After`, and no download button); file not available because the operator blocked it or is reviewing it ("This file is not available." and no reason, because the link itself answers `404`); too many requests.

**Sharing area, in the workspace.** A table of share links: name or file, link in mono with a copy button, status (Active, Expired, Limit reached, Revoked), expires, downloads used of the limit, protected or open, created by. Creating a link is a dialog: what to share, expiry, download limit, password, whether to show the sender. Revoking acts at once and offers Undo.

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
- A key not used for 90 days or expiring within 14 days carries a caution status. A key that can write or delete across the whole organization carries a "Whole organization" tag in the caution tone.
- **Create.** A page, not a dialog: name; scopes as a checklist grouped by area (organization, members, API keys, audit log, projects, buckets, objects) with read kept apart from write and delete; an optional limit to one project; and expiry, which must be chosen. Presets are 30 days, 90 days and one year, and "No expiry" is a deliberate, labelled choice. The summary at the bottom reads back in a sentence what the key will be able to do, and states that a key never has more rights than the person who made it.
- **Reveal once.** After creation the token is shown one time:

```text
Copy this token now. It cannot be shown again.

Token   ••••••••••••••••••••••••••••••••••••••••    Show    ⧉

[ Download as .env ]

☐ I have stored the token.                              [ Done ]
```

  The sheet cannot be dismissed by the scrim or `Esc`. "Done" is enabled after the box is ticked. Nothing on the page moves or animates.
- **Rotate** replaces the secret. Only the person who created a key can rotate it, because the key acts as them; for anyone else the action is absent and the row names the creator. The dialog asks how long the old secret keeps working: not at all, which is the default, or a period of up to seven days. The confirmation states when the old secret stops working, and the new token is revealed once in the same sheet.
- **Revoke** acts after one confirmation that names the key and when it was last used.
- A key's detail page shows its scopes, its limit and its events from the audit log, as a facts list and a table, not as prose.
- Tokens never appear in the table, in a URL, in a toast or in an error.
- Other kinds of credential, such as S3-compatible access keys and registry publishing tokens, join this table as their own kind when the server provides them.
- States: no keys (empty state with what a key is for); creation not permitted for this role (names the missing permission); token already dismissed (explains that a new key or a rotation is needed).

### 15.14 Organization settings

**Question:** Who is in this organization, what may they do, and what are its limits? **Template:** List and Form, in the organization scope.

| Page | Content |
| --- | --- |
| Projects | Table of projects: name, slug, description, created. "Create project" asks for a name, a slug and an optional description |
| Members | Table: person (round avatar, name, email), role, joined. Change role, remove. Invite by email with a role. Pending invitations in a second table: email, role, invited by, sent, expires, with Revoke |
| Roles | The built-in roles with their permissions as a read-only matrix of areas against actions |
| API credentials | [Section 15.13](#1513-api-credentials) |
| Usage and quotas | Storage per project against its bucket quotas. Joins the sidebar when the server reports organization totals |
| Audit log | Dated list: time with offset, actor, action, resource, project, address. Filters for the fields the API can search. Each event opens its full record. Export |
| General | Name and slug, with what changes when the slug does, and deletion |

- A new invitation's link is shown once, to copy, because its token cannot be read back later. The sheet says whether Parcel also sent it by email.
- Role changes apply on selection and offer Undo. Removing a member says what they will lose and which API keys they created.
- The last owner cannot be removed or demoted; the control is disabled and says why.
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
- Filters: actor, action, resource type and time range, as far as the API can search them. Each is a picker with human labels; nobody types an action identifier or an actor id.
- The page states its scope as a control, this project or the whole organization, and the request carries it. It never filters one loaded page and presents the result as complete.
- The inspector shows the full event: request id, address, client and the event's recorded details.
- Read only. Export for the chosen filters.
- States: nothing in range; no permission to read the audit log (names `audit:read` and who can grant it).

### 15.17 Account

**Question:** How do I sign in, where am I signed in, and how does Parcel look for me? **Template:** Form, in the account scope.

- **Profile.** Name and email.
- **Sign-in and security.** Change password. Passkeys (name, created, last used, remove), two-factor methods and recovery codes, shown once as a sheet to save, appear when the server offers them.
- **Sessions.** Table of sessions: device and browser, address, signed in, last active, expires, with "This device" marked. Sign out any other session.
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
| Organizations | Every organization: name, owner, projects, storage used against quota, status. Suspend with a reason that members will see. Quota editing |
| People | Every account: email, organizations, two-factor status, last sign-in, status. Disable, require password change, grant or remove instance admin |
| Moderation | Reported and flagged objects, decisions, suspensions, scanners and the policy. [Section 15.19](#1519-moderation). The only page of this scope in the contract today |
| Authentication | Sign-in methods, registration policy, password and session policy, single sign-on providers |
| Mail and notifications | Delivery settings with a "Send test message" that reports the real result |
| Policies | Defaults and limits for every organization: quotas, maximum object size, allowed registry formats, retention |
| Jobs | Background work: type, state, progress, started, duration, with retry for failed ones |
| Audit log | Instance-level events, including every action taken in this scope |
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
| Dismiss case | Dismiss case 4f9c21d8? | Object flagged or quarantined: "The object becomes available again. Members can download it, and its public and signed links work as before." Object not blocked: "The object was not blocked and stays as it is. The case closes." Kept copy: "The owner already deleted this object. Dismissing ends the keeping of the reported copy, and Parcel deletes it." No object: "The case closes. There is no object to release." |
| Quarantine object | Quarantine object "eicar-sample.zip"? | "Nobody can download, replace, change or delete this object, its owner included. Its public and signed links answer 404. Parcel keeps the bytes. Dismissing the case later releases it." |
| Confirm quarantine | Confirm quarantine of "eicar-sample.zip"? | "A scanner already blocked this object. Confirming closes the review and keeps it blocked." |
| Remove object | Remove object "eicar-sample.zip"? | "The object leaves its bucket and cannot be put back from this interface. Parcel keeps its bytes for 365 days, until 27 Dec 2027, and longer under a legal hold. Then they are deleted." For a kept copy: "The owner already deleted this object. Parcel keeps the reported copy until 27 Dec 2027, and longer under a legal hold." |
| Suspend organization | Suspend organization "acme"? | "No member can open the organization. Its API keys stop working, and its public and signed links are closed. Nothing is deleted. You can lift the suspension under Moderation, Suspensions." |
| Place legal hold | Place a legal hold on case 4f9c21d8? | "Parcel keeps the object's bytes until the hold is released, whatever the retention time says. A case on hold cannot be dismissed." |
| Release legal hold | Release the legal hold on case 4f9c21d8? | "The retention time counts again." Then one of: "The object stays in its bucket." "The kept copy is deleted after 27 Dec 2027." "The kept copy is past its retention time and will be deleted." |

- The number of days and the date in "Remove object" come from the policy's `retention_days`. When the policy cannot be read, the sentence says "for the retention time of the policy" and gives no date.
- An object's name in a title is the last segment of its key, truncated in the middle at 48 characters.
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
- **Links it accepts.** The address of a file, `/c/{bucket ID}/{key}`, on any host this instance answers: public, signed or preview. The query and the fragment are dropped before anything is stored, so no signature is kept. The address of a share link, a release and a package is added before each of those pages ships; the threat model keeps this as a gate.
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
| Signed tab of the URLs block, and "Create signed URL" | `403` for a download link | Under the form: "The operator of this instance does not allow signed download links at the moment. Members can still download this object in Parcel, and signed upload links still work." The form keeps its values |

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

A public or signed link is an address on the content address. When it does not serve its file, a program gets the problem document and a browser gets one of three notices. The server decides by `Accept: text/html` and sends `Vary: Accept`. The notices carry the same sandbox policy as all content.

A preview address is on the content address too, but it is not a link to share. It works only in the browser of the signed-in member who asked for it, public sharing never closes it, and it never waits for a scan. So "Sharing off" and "Being checked" are never its answer, and of the three it can meet only "Not available". Its other refusals send the problem document, and the app shows them as a missing preview ([section 15.21](#1521-moderation-states-in-the-workspace)).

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

- **One page for every closed file.** "Not available" is the same page, byte for byte, for a file that is missing, private, under review or quarantined, and for a suspended organization. It never says which, never names the operator's decision, and shows no key and no name from the address. Its sentence is the same in every case and gives the one thing a visitor can do.
- **Being checked.** The number comes from the same value as `Retry-After`. "Try again" is a plain link to the same address, query included, so a signed link keeps its signature. The page never reloads by itself. Engineering confirms that the sandbox policy lets the link work before it ships.
- **Sharing off** speaks about the server and not about the file, and it is the same for every address. It says "server", because "instance" is the operator's word and a visitor does not know it. The server answers it before it reads a signature, so a signed link with an expired or wrong signature gets this notice too while sharing is off.
- **No way to the report page.** None of the three links to `/report`. A file that is not served gives a visitor nothing to report, and the notice stays the same for every case. "Report this file" belongs to the pages that show a file.
- **Asked for, not built:** a fourth notice for a signed link whose signature is expired or wrong, which today answers `403` with the problem document in a browser as well: "This link no longer works" and "Ask whoever sent it for a new one." Open decision 15.

**Layout**

- The Public template in one column of 560 px, placed as on the report page: the logo at the top left, the heading in `display` with balanced wrapping, the sentence in `tagline` and `text-secondary`, and "Try again" as a link in `body`, 16 px below the sentence. "Delivered by Parcel" stands at the foot of the window above one hairline.
- Light or dark by the visitor's setting. No theme picker.
- The logo follows [section 15.20](#1520-report-a-file): `primary.svg` in light, `reverse.svg` in dark, inline.
- **Type.** These notices use the system fallback of the heading and text stacks. The content address serves files and nothing else, and its policy loads nothing, fonts included. This is the one written exception to rule 9.
- **Weight.** A notice is one heading and one sentence. It carries the light and dark values it uses, not the token blocks of all seven themes.
- The title of the page is its heading. A notice has no description and no preview image, and it is never cached.
- On the download and share pages the same three conditions are a row or a state in those pages' own words ([sections 15.10](#1510-public-download-page) and [15.11](#1511-public-share-page)). The notices are for a link opened directly.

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
| `403` `account_disabled` | The account was disabled since the last sign-in. The dialog shows the label, the sentence and the message of the disabled state in [section 15.1](#151-authentication), and one button, "Go to sign-in" |
| `429` | "Too many attempts. Try again at 14:04.", the time from `Retry-After`. The button stays enabled |
| No response | "Not sent. Check your connection and try again." |

- **Phone.** A sheet from the bottom edge with its buttons pinned above the safe area.
- **Accessibility.** The dialog is modal. Its title is its name and the sentence is its description. The error is tied to the field and announced.
- **Not here:** a choice to be asked less often, a countdown, a lock on the entry points, a second kind of session. The hour is fixed by the server.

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

---

## 17. Review and approval

Interface work is approved only from screenshots of the running interface. Mock-ups and descriptions do not count.

### 17.1 Required captures

| Width | Viewport | Themes |
| --- | --- | --- |
| Desktop | 1440 × 900 | Light and Dark |
| Tablet | 834 × 1112 | Light and Dark |
| Phone | 390 × 844 | Light and Dark |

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

**Not allowed**

- [ ] No grid of statistic cards, no bento layout.
- [ ] No hero or welcome copy in the workspace.
- [ ] No pill around every value.
- [ ] No icon in a coloured circle, no sparkle.
- [ ] No sample data, placeholder chart or control that does nothing.

---

## 18. Governance and open decisions

### 18.1 Changes that need a design review

Font families, the icon system, the brand colour or status seeds, the spacing scale, control heights, the radius scale, the list of themes, the navigation order, the table interaction model, the scope markers of instance administration, and any new page template or in-house glyph. In moderation: the rules of the area in section 15.19, its severity table, which decisions ask for a typed confirmation, the three names of the public sharing values and the three words for a sharing state, which changes to the policy are marked "Weaker", when a review is marked "Closes links", whether a save may go out without a dry run, and what an owner is told when the instance refuses to share.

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
| 15 | A notice for a signed link whose signature is expired or wrong ([section 15.22](#1522-closed-links)). It is not part of public sharing: while sharing is off such a link already gets the "Sharing off" notice, and otherwise the server still sends the problem document | Backend, with creative direction | A browser gets the problem document |

Closed:

| # | Decision | Outcome |
| --- | --- | --- |
| 7 | Whether an administrator of the instance may ever open a reported object | Closed by the owner: metadata only. Rule 1 of [section 15.19](#1519-moderation) stands. A change needs an ADR and a design review first |
| 8 | A recent sign-in before the instance scope opens | Built for the whole scope, reading included, with a fixed hour. [Section 15.23](#1523-sign-in-again-for-instance-administration) |
| 9 | What a disabled account is told at sign-in | Built: `403` `account_disabled` after the right password, with the operator's notice. [Section 15.1](#151-authentication) |
| 12 | Questions 10 to 15 of [section 16.4](#164-questions-for-the-feasibility-review) | Answered by the [moderation feasibility review](reviews/opus-feasibility-moderation.md) |
| 13 | A brief for public sharing | Written in version 0.5, and the Policy page is no longer held. The setting, its limit, its state, the attestation and the review are under "Public sharing" in [section 15.19](#1519-moderation); the area's callouts read `exposure`; the refusals an owner meets are in [section 15.21](#1521-moderation-states-in-the-workspace). The three reviews follow from screenshots. The two parts that waited for the server were closed with decision 16 |
| 16 | Questions 16 to 18 of [section 16.4](#164-questions-for-the-feasibility-review): the server's word on whether an attestation may be given, the number of public buckets for the review, and a member's knowledge of closed sharing before a refusal | Answered by the server and briefed in version 0.6. "Give attestation" follows `attestation_permitted`, and its reason is shown when it is false. The review reads the dry run as "Sharing after this change". The workspace reads `public_sharing` and disables what would be refused. Previews never close with sharing. The three reviews of these parts follow from screenshots |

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
