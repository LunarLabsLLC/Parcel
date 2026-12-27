# Roadmap

Parcel stores files, packages and software releases, and delivers them everywhere.

- Order matters more than dates, so there are none here.
- What works today is in [docs/readiness.md](docs/readiness.md). Requirements and acceptance criteria are in the [product requirements](docs/architecture/prd.md).
- License: pending. The owner decides before the first public release.

| Phase | Goal | State |
| --- | --- | --- |
| 0. Foundations | Decisions, threat model, design system | Written, being refined |
| 1. Core platform | Accounts, tenants, buckets, uploads, signed URLs, API | Server done and tested, not security-reviewed |
| 2. Storage product | Web app, moderation, S3-compatible endpoint, attached buckets, sharing, sign-on | Web app in progress. Moderation done and tested. Share links with their settings, the S3 endpoint and attached buckets done and tested in the API, pages of the web app in progress |
| 3. Registries | OCI, npm, Maven, generic; then Cargo, PyPI, NuGet, APT, RPM; import from Shipyard | Planned |
| 4. Releases | Immutable releases, channels, signatures, Tauri and Electron updates | Planned |
| 5. Edge | CDN nodes, custom domains, certificates, invalidation | Planned |
| 6. Scale and 1.0 | Several nodes, analytics, image transforms, load tests, external security review | Planned |

Phase 2 has a fixed order: moderation first, public file sharing after it. Scanning, quarantine, abuse reports, suspension and the moderation pages in the web app work today. Anyone can report a file at `/report`. Matching of altered copies of known abuse images is missing ([ADR 0007](docs/adr/0007-content-moderation.md)).

Share links with expiry, password and download limit, and uploads from ShareX, work in the API ([ADR 0008](docs/adr/0008-sharing.md)). Organizations and projects set how long links live, whether they need a password and where uploads go. People manage their own links, administrators all of them. Links pass the same checks as every public file, so a new instance keeps them closed until its operator opens sharing.

## Rules for moving on

1. A phase is finished when its acceptance criteria pass in automated tests.
2. A feature marked as a gate in the [threat model](docs/security/threat-model.md) ships only with the tests listed there.
3. Every feature has loading, empty, error, permission-denied and offline states before it counts as done.
