# Architecture overview

Parcel stores files, packages and releases for several organizations and delivers them. This page explains the parts and how a request moves through them. The reasons are in the [decision records](../adr/0001-stack.md).

## Parts

| Part | What it does | State |
| --- | --- | --- |
| `parcel-server` | API, permissions, uploads, downloads, web app, background work | Works |
| PostgreSQL | Everything except file content | Required |
| Storage | File content, on a disk or in an S3-compatible service | Required |
| `parcel-edge` | Cache close to visitors | Planned |
| `parcel` | Command line | Planned |
| Valkey | Shared limits for several servers | Planned, optional |

The smallest installation is one server process, PostgreSQL and a disk.

```text
                 app origin                 content origin
browser, CLI, CI ─────┐                    ┌───── anyone with a link
                      ▼                    ▼
                 ┌──────────────────────────────┐
                 │        parcel-server         │
                 │  API · web app · /c/ files   │
                 └──────┬───────────────┬───────┘
                        ▼               ▼
                   PostgreSQL        storage
              who, what, where       the bytes
```

## Resources

```text
organization
├── members and service accounts with a role
├── custom roles
├── teams of members
├── API keys and S3 access keys
├── audit events
└── project
    ├── access for teams, members and service accounts
    ├── bucket
    │   └── object
    └── share link to one object
```

Package repositories, release channels and CDN zones will belong to a project as well.

## What happens in a request

1. **Host.** Unknown hosts get `421`. The content host serves only files under `/c/…`, share links under `/s/…` with their fonts, and the cookie for previews, the S3 host only the [S3 endpoint](../storage/s3-compatibility.md#parcel-as-a-server), the app host everything else, including the report page at `/report`.
2. **Rate limit** for the client address.
3. **Route.** Each API route names its access rule. The server refuses to start without one.
4. **Origin check.** A request with a cookie that changes something must come from the app's own origin.
5. **Identity.** A session cookie or an API key. On the S3 host, a request signed with an S3 access key.
6. **Permission.** Routes under `/admin/` need an instance administrator who signed in within the last hour. For all others, one query resolves organization, project and bucket and returns verified IDs and permissions, or `404`.
7. **Work.** The change and its audit event are saved in one transaction.

## What happens to an upload

1. Permission, key and size are checked. Where a quota applies, the upload [reserves its room](../adr/0011-organization-quotas.md#room-for-uploads-that-are-under-way).
2. A row in `storage_cleanup` says "delete this file in 24 hours", in case the server stops halfway.
3. The bytes go to storage under a random name while SHA-256 is calculated.
4. One transaction locks the bucket, checks the quotas of the bucket, the project and the organization, publishes the object, removes the cleanup row, queues the replaced file for deletion and writes the audit event.
5. If a scanner is configured and the bucket is public, the same transaction queues a scan. Making a bucket public, creating a signed link or a share link queues one too.

Readers see the old file or the new one, never a mix. Files above the single-request limit use multipart uploads, where each part follows steps 2 and 3.

## What happens to a download

| Way | Who may read | Shown in the browser |
| --- | --- | --- |
| API `…/objects/content` | Members and keys with `object:read` | Never, always a download |
| S3 `GetObject` | S3 access keys with `object:read` | Never, for presigned URLs always a download |
| Public URL | Anyone, if the bucket is public | Images, audio, video, text and PDF |
| Signed URL | Anyone with the link until it expires | Same |
| [Share link](../adr/0008-sharing.md) | Anyone with the link, and the password if it has one, until it expires, is used up or is revoked. New links end after 30 days unless the [sharing settings](../adr/0008-sharing.md#settings-for-new-links) say otherwise | Same, on a page of its own |
| Preview URL | Only the session that asked, in its own browser, for 15 minutes | Same |

Public URLs, signed URLs and share links work only while the operator allows [public exposure](../adr/0007-content-moderation.md#public-exposure). A new instance does not. Previews do not depend on it, because only signed-in members see them.

Every way passes the same check first. A quarantined file and the files of a suspended organization are never served, and public, signed and share links wait until the scan is done. See [ADR 0007](../adr/0007-content-moderation.md).

Files are served from a separate origin, so a script in an uploaded file cannot act as the signed-in user. See [ADR 0005](../adr/0005-untrusted-content-origin.md).

## Code

| Path | Content |
| --- | --- |
| `backend/cmd/parcel-server` | Entry point |
| `backend/internal/app` | Start, stop, background work |
| `backend/internal/httpapi` | Routes, hosts, headers, content delivery |
| `backend/internal/authz` | Permissions, roles and the one place that decides |
| `backend/internal/identity`, `apikeys`, `tenancy` | Accounts, keys, organizations and projects |
| `backend/internal/access` | Custom roles, teams and their leads, access to projects, service accounts |
| `backend/internal/buckets`, `objects`, `signing`, `shares` | Storage product |
| `backend/internal/s3api` | S3-compatible endpoint: signatures, operations, XML |
| `backend/internal/attached` | Buckets in other S3-compatible storage: index, reading, credentials |
| `backend/internal/moderation` | Policy, scanners, scan worker, cases, reports and suspensions |
| `backend/internal/storage` | Driver interface, filesystem, S3, shared test suite |
| `backend/internal/webapp` | Serves the built web app with its security policy |
| `backend/internal/audit` | Audit log |
| `backend/internal/platform` | Configuration, database, limits, telemetry, sealed secrets, outgoing connections |
| `packages/contracts/openapi.yaml` | API contract, checked against the server by tests |
| `web`, `packages/ui`, `packages/tokens` | Web app, components, design tokens |
| `deploy` | Docker image and Compose files |

## Background work

Once a minute the server ends old multipart uploads, deletes files that are due, removes expired sessions and idempotency keys, gives notice of keys of service accounts that end soon, and deletes events of the instance that are [too old](../adr/0004-tenancy-and-authz.md#how-long-events-are-kept). It also deletes kept evidence when its retention time is over and no legal hold is set. Scans run in their own loop. Several servers can do this at the same time without conflict, because each takes different rows.

## Watching it

| Signal | Where |
| --- | --- |
| Is it alive | `/healthz` |
| Can it reach the database and storage | `/readyz` |
| Metrics | `/metrics` on `PARCEL_METRICS_ADDR`, not on the public port |
| Traces | OTLP over HTTP when `OTEL_EXPORTER_OTLP_ENDPOINT` is set |
| Logs | JSON on standard output. Every error answer carries the `request_id` found there |

## Where to go next

- Run it: [single node](../self-hosting/single-node.md)
- Send files from your computer: [ShareX, Flameshot and the command line](../self-hosting/sharex.md)
- What works: [readiness](../readiness.md)
- What can go wrong: [threat model](../security/threat-model.md)
