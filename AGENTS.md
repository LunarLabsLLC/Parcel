# Parcel agent instructions

Parcel is a self-hostable platform for object storage, CDN delivery, asset management, file sharing, package registries and software releases. Tagline: Store anything. Deliver everywhere.

Owner: LunarLabs. Canonical remote: `github.com/LunarLabsLLC/Parcel` (GitHub; Forgejo is retired). Brand family: LunarLabs (`~/Projects/lunarlabs-site`). Parcel replaces Shipyard's artifact, package and OCI registries; Shipyard is prior art only, never imported.

License: LunarLabs Open Source License (LOSL) 1.0, in `LICENSE`. Do not change its text.

Brand marks: `packages/brand/` is owned by the branding work; other agents read it, never write it.

Icons: Iconsax only, through the Iconsax MCP (licensed Premium).

Docs: `docs/` is committed and will be published as the Parcel wiki site. Write durable pages, not scratch.

## Precedence

1. Existing code and this file
2. `docs/design/DESIGN.md` for all UI work
3. `docs/adr/` accepted decisions
4. `docs/architecture/`, `docs/security/threat-model.md`

## Stack (ADR-0001)

- `backend/` Go control plane, one modular binary `parcel-server`
- `edge/` Go edge binary `parcel-edge`, deployable alone
- `cli/` Go binary `parcel`
- Single root `go.mod`, module `github.com/LunarLabsLLC/Parcel`
- `web/` React + Vite + TypeScript (TS 7 native compiler), React Aria Components, TanStack Router/Query/Table, Bun
- `packages/` shared contracts (OpenAPI), design tokens, UI kit
- PostgreSQL for metadata; Valkey optional, in-process fallback for single-node
- Storage behind a driver interface: filesystem and S3-compatible first
- Task runner: Maid (`maidfile`)

No new microservices without an ADR. Single-node must run with one server binary, Postgres and a disk.

## Model collaboration

| Area | Model | Effort |
| --- | --- | --- |
| Creative direction, brand, IA, design system, journeys | Claude Fable 5.2 | xhigh |
| High-fidelity UI, frontend implementation, motion, visual QA, a11y | GPT-6.3 Astra (Codex) | xhigh |
| Backend, infra, security, storage, CDN, registries, APIs, tests, CI, frontend architecture, design feasibility review | Claude Opus 5.6 | xhigh |
| Technical docs, architecture guides, API references, migration and deployment guides | Claude Sonnet 5.6 | high |
| README, changelog, release notes, routine docs | Claude Haiku 5.5 | medium |

Major UI decisions need all three of Fable, Astra and Opus. UI is approved only from screenshots of the running interface at desktop, tablet and phone widths, light and dark. Collaboration runs through T3 delegates (`delegate_task`); a delegate never claims another model reviewed something unless that review ran and its output is in `docs/design/reviews/`.

## Engineering rules

- No code comments. Names carry meaning.
- Reuse before writing: search the tree for an existing helper, component or type first.
- Group files into topical subpackages; no flat piles.
- Never build, compile or run heavy tests on the workstation. Use `boat-build '<command>'` (pass the command as one quoted string): it syncs the worktree (minus node_modules, .git, dist, bin) to the Boat sandbox `parcel-build` (Go, Bun, Node, Docker, Chrome preinstalled; `GOTOOLCHAIN=auto` fetches the Go of `go.mod`) and runs the command there with its exit code; `BOAT_BUILD_PULL=<path>` copies a path back. One sandbox per agent: backend uses `parcel-build` (default), web uses `BOAT_BUILD_BOX=parcel-web`. For browser checks run the dev server in the sandbox and use `boat forward <id> <port>`; `boat list` gives the id. InstaBox and `remote-build` are not used.
- Sandboxes are billed while running. Each `boat-build` call sets the sandbox to stop one hour later (`boat extend --ttl 3600`); `boat-build` resumes a stopped one, or creates a missing one. When you finish, stop every dev server, browser, Docker container and background process you started in the sandbox, then run `boat stop <id>`. Never leave a process running in a sandbox after your task ends. The lead deletes sandboxes (`boat delete`) when a phase of work ends; never create extra sandboxes, and never touch sandboxes of other projects.
- Every interface action must actually work. No placeholder buttons, fabricated stats, fake benchmarks or invented vulnerability findings.
- Every feature ships loading, empty, error, permission-denied and offline states.
- Security-sensitive work follows `docs/security/threat-model.md`. Never weaken a control to simplify implementation.
- Never log or return storage credentials, publishing tokens or origin credentials.
- Use proven libraries for crypto, TLS, image decoding and protocol parsing.

## Feature readiness

`docs/readiness.md` is the source of truth: planned, implemented, tested, security-reviewed, production-ready. Never mark a column without evidence.

## Commits and boundaries

- Conventional Commits 1.0.0, header at most 72 characters. Branches `feat/`, `fix/`, `security/`, `refactor/`, `docs/`, `chore/`, `release/`.
- Commit only when asked. No AI attribution or co-author trailers.
- Ask before: irreversible architecture changes, final licensing, paid services, destructive git operations, production deploys.
- Never push, publish, tag or release without explicit authorization.
