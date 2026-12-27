# Product requirements

**Store anything. Deliver everywhere.** Parcel is one self-hosted place for files, packages and releases, with one set of accounts, permissions and links.

- State of each feature: [readiness](../readiness.md)
- Phases 2 to 6 are a proposal and can change until work on them starts.
- License: LunarLabs Open Source License (LOSL) 1.0. See [`LICENSE`](../../LICENSE).

## Who it is for

| Person | Wants to |
| --- | --- |
| Self-hoster | Replace several small tools with one that runs on a single server |
| Developer in a team | Publish and install packages, share builds, use S3 tools |
| Release manager | Ship signed updates to users and undo a bad one |
| Administrator | See who can do what, and who did what |

## Principles

1. One server binary, PostgreSQL and a disk are enough.
2. Real protocols. Existing clients work without a Parcel plugin.
3. Organizations never see each other.
4. A published version never changes.
5. The interface never shows a number, state or button that is not real.

## Not planned

Building software (CI), a general web host, end-to-end encrypted file sync, a public package index.

## Phase 0: Foundations

Decisions, threat model, design system.

**Done when** every decision with lasting effect has a record, each threat names its controls and tests, and the design system covers all states of a component.

## Phase 1: Core platform

| Requirement | Accepted when |
| --- | --- |
| Accounts and sessions | The first account needs the setup token; guessing passwords is slowed down; a password change ends other sessions |
| Organizations, projects, roles, invitations | An organization always has an owner; nobody can grant more than they have |
| Tenant isolation | Every tenant route refuses outsiders in an automatic test that includes new routes |
| API keys | Scopes, project limit, expiry, rotation; rights follow the creator's current role |
| Buckets and objects | Upload, download, ranges, listing by prefix, metadata, quotas that hold with parallel uploads |
| Large files | Multipart upload that continues after a lost connection with the parts already sent |
| Signed URLs | One method, one key, at most seven days |
| Storage | Filesystem and S3 drivers pass the same suite |
| Operation | Health, metrics, traces, automatic migrations, Compose file, clean stop |

## Phase 2: Storage product

| Requirement | Accepted when |
| --- | --- |
| Web app | All phase 1 functions work in it, on desktop, tablet and phone, in light and dark, by keyboard and with a screen reader |
| S3-compatible endpoint | The clients listed in [S3 compatibility](../storage/s3-compatibility.md#tested-clients) pass |
| Attached buckets | An existing bucket can be browsed and served without copying; detaching changes nothing in it |
| Moderation before sharing | The scanner, quarantine, report and suspension tests in the [threat model](../security/threat-model.md#20-illegal-and-harmful-content) pass, every sharing path is in them, and the queue and the report form work in the web app. **Public sharing does not ship before this** |
| Sharing | ShareX uploads with a key limited to one bucket; short links with expiry, password and download limit; a link can be revoked at once |
| Single sign-on | OIDC with PKCE against two different providers; accounts are never joined by email address alone |
| Second factor and passkeys | An organization can require them |
| Custom roles, teams, service accounts | The isolation and role tests cover them |
| Organization quotas | Hold with parallel uploads across buckets |

## Phase 3: Registries

OCI, npm, Maven and generic come first, because they let Shipyard's registries retire ([ADR 0006](../adr/0006-replace-shipyard-registries.md)). Then Cargo, PyPI, NuGet, APT and RPM.

| Requirement | Accepted when |
| --- | --- |
| Real protocols | Tests publish and install with the real client of each format, at its current version |
| OCI | The OCI distribution conformance suite passes for pull, push, content discovery and content management |
| Immutability | The same version cannot be published twice, except Maven snapshots |
| Proxies and groups | The dependency confusion tests in the [threat model](../security/threat-model.md#11-dependency-confusion) pass |
| Import from Shipyard | A second run reports no difference; clients work through the old hostname |
| Command line | `parcel` signs in, uploads, downloads and publishes |

## Phase 4: Releases

| Requirement | Accepted when |
| --- | --- |
| Releases | A release has a version, notes and assets per platform; it cannot change after publishing |
| Signatures | An asset whose signature does not match the project's key is refused |
| Channels | Moving a channel is one step, recorded, and can be undone |
| Tauri and Electron | The real updaters install a good update and refuse a changed one |
| Staged rollout | A share of installations gets the update, and the same installation always gets the same answer |
| Download pages | Public, work without scripts, and offer the right file for the visitor's system |

## Phase 5: Edge

| Requirement | Accepted when |
| --- | --- |
| Cache | The poisoning and private content tests in the threat model pass |
| Several regions | A new node joins with a single-use token and serves without database access |
| Outage | Public zones keep serving while the control plane is down |
| Custom domains | Certificates come automatically, only for verified names |
| Invalidation | By URL, prefix, tag or zone; the interface shows which nodes have confirmed |

## Phase 6: Scale and 1.0

| Requirement | Accepted when |
| --- | --- |
| Several servers | Two servers share limits, and one can stop without failed requests |
| Analytics | Requests, traffic and cache hit rate per zone and bucket, without storing full visitor addresses |
| Image transforms | The abuse tests in the threat model pass |
| Performance | Limits are measured on named hardware and published with the method |
| Security | An external review is finished and its findings are fixed |
| Upgrade path | An upgrade from every 1.0 release candidate is tested with data |

## Needed in every phase

- Loading, empty, error, permission-denied and offline states
- Tests for tenant isolation of every new route and protocol
- Documentation in the same change
- An updated threat model
