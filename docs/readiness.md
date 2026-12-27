# Feature readiness

This page is the source of truth for what works. A mark needs evidence: code for "implemented", a passing automated test for "tested", a written review for "security-reviewed", and a production installation for "production-ready".

- Last updated: 2026-12-27
- **Nothing is production-ready.** No independent security review and no load test has happened.
- License: LunarLabs Open Source License (LOSL) 1.0. See `LICENSE`.

✅ yes, ◐ in part, – no

## Platform

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Single binary, Postgres 16 and 18, automatic migrations | ✅ | ✅ | – | – | |
| Configuration checks, secrets from files | ✅ | ✅ | – | – | |
| Health, readiness, Prometheus metrics, traces, JSON logs | ✅ | ✅ | – | – | |
| Docker image and Compose file | ✅ | ◐ | – | – | Smoke test by hand; amd64 only |
| Serving the web app from the server | ✅ | ✅ | – | – | |
| CI on GitHub Actions | ✅ | – | – | – | Checked with actionlint. Never ran, nothing has been pushed |
| Signed release images | – | – | – | – | |
| Several server nodes, Valkey | – | – | – | – | Phase 6 |

## Accounts and access

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Registration, sign-in, sessions | ✅ | ✅ | – | – | No email is sent, no password reset by email |
| Organizations, projects, invitations | ✅ | ✅ | – | – | Invitation links are passed on by hand |
| Built-in roles, tenant isolation | ✅ | ✅ | – | – | |
| API keys: scopes, project limit, expiry, rotation | ✅ | ✅ | – | – | |
| Audit log | ✅ | ✅ | – | – | |
| Custom roles, teams, service accounts | – | – | – | – | Phase 2 |
| Single sign-on (OIDC) | – | – | – | – | Phase 2. Only the table for linked identities exists |
| Recent sign-in for instance administration | ✅ | ✅ | – | – | One hour |
| Disabled accounts learn the reason at sign-in | ✅ | ✅ | – | – | After the right password only |
| Second factor, passkeys | – | – | – | – | Phase 2 |

## Storage and sharing

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Buckets, visibility, quotas | ✅ | ✅ | – | – | |
| Upload, download, ranges, metadata, listing | ✅ | ✅ | – | – | |
| Multipart upload | ✅ | ✅ | – | – | An attack with 900 uploads and late parts left no parts behind. Open: when the database connection breaks while a part is accepted, Parcel cannot tell whether it was, and the client may have to send the part again |
| Signed URLs, separate content origin | ✅ | ✅ | – | – | |
| Previews for signed-in members, also while sharing is closed | ✅ | ✅ | – | – | Server and API. The web app does not send the [preview token](adr/0005-untrusted-content-origin.md#previews-in-the-web-app) yet, so it shows none. Checked in Chromium and Firefox, not in Safari |
| Filesystem driver | ✅ | ✅ | – | – | |
| S3 driver | ✅ | ✅ | – | – | Four servers tested, see [S3 compatibility](storage/s3-compatibility.md) |
| S3-compatible endpoint, S3 access keys | ✅ | ✅ | – | – | Seven clients in the test run, see [tested clients](storage/s3-compatibility.md#tested-clients). API only for keys. Off until the operator sets `PARCEL_S3_API_URL`. Two reviews found defects. All are fixed, each with a test that failed before; the third look is open |
| Attached buckets, read-only | ✅ | ✅ | – | – | Tested with Versity S3 Gateway only. API only. Only endpoints from the list of the operator. Two reviews found defects. All are fixed, each with a test that failed before; the third look is open. The four connection tests that can run at once are shared by all organizations |
| Sharing files of attached buckets | ◐ | ◐ | – | – | The rules are built and tested with a stand-in policy. Until the sharing settings are connected, nothing allows it and the files stay private |
| Lifetime limit for signed and presigned URLs | ◐ | ◐ | – | – | The same: built and tested, waiting for the sharing settings |
| Limits for unfinished uploads and parts of an organization, minimum speed of an upload | – | – | – | – | Until then, an organization can keep many uploads open, and a slow one holds a connection. A part that arrives after its upload ended is not counted until it stops |
| Reading the audit log of the instance | – | – | – | – | Entries exist, without an API or page |
| ShareX uploads, short links | – | – | – | – | Phase 2 |

## Moderation

[ADR 0007](adr/0007-content-moderation.md) explains the design and lists the [owner's decisions](adr/0007-content-moderation.md#decisions-of-the-owner) of 2026-12-27.

- **On the managed instance of LunarLabs, public file sharing stays blocked until a real hash list, such as PhotoDNA or IWF, is connected.** It runs with `PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner` and `PARCEL_CLOUDFLARE_ATTESTATION=forbidden`, which refuses attestations. Cloudflare's CSAM tool does not count as the hash source.
- Self-hosted instances bring their own hash source, or set `PARCEL_PUBLIC_EXPOSURE=allowed`. Without either, a new instance shares nothing.

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Scan before public and signed links, outage behaviour | ✅ | ✅ | – | – | Needs a configured scanner |
| ClamAV | ✅ | ✅ | – | – | Tested with the EICAR string on ClamAV 1.5. Misses files above the limit inside a zip |
| Exact SHA-256 hash list from the operator | ✅ | ✅ | – | – | Finds identical files only |
| Matching of altered images (PhotoDNA, PDQ) | – | – | – | – | The source is decided later. The setting exists and refuses to start |
| Working beside Cloudflare's CSAM Scanning Tool | ✅ | ◐ | – | – | The headers are tested, a real Cloudflare zone is not. Images only. [Guide](self-hosting/cloudflare-csam.md) |
| Quarantine, retention, legal hold | ✅ | ✅ | – | – | |
| Media type and size policy | ✅ | ✅ | – | – | |
| Abuse reports, moderation queue, suspension | ✅ | ✅ | – | – | API only. No email is sent |
| Severity, reach, sorting and filters of the queue | ✅ | ✅ | – | – | API only |
| Report page at `/report`, pages for closed links | ✅ | ✅ | – | – | Checked by hand in Chromium and Firefox. The [visual review](design/reviews/fable-public-pages-review.md) did not approve them. Its findings are fixed; the second look and the review by Astra are open |
| Public sharing closed until files are matched against known hashes | ✅ | ✅ | – | – | The default. API and variable; the web app has no page for it. Downloads and previews for members keep working |
| Attestation that Cloudflare checks public files | ✅ | ✅ | – | – | Refused unless the operator sets `PARCEL_CLOUDFLARE_ATTESTATION=permitted`. Forbidden on the managed instance. Not a hash check: opens public buckets, images only, after they are public. Parcel cannot verify it |
| Telling members in advance whether sharing is open | ✅ | ✅ | – | – | Two yes or no values in `/auth/config`, without a reason. API only |
| Count of public buckets and their organizations for instance administrators | ✅ | ✅ | – | – | API only |
| Dry run of a policy change: what opens and closes | ✅ | ✅ | – | – | Saves nothing and is not in the audit log. No number for signed links. API only |
| Outdated decisions, policy changes and liftings are refused, repeated ones are applied once | ✅ | ✅ | – | – | Server and API. Requests without the version are refused. The part of the web app is in progress |
| Moderation pages in the web app | – | – | – | – | Phase 2 |
| Appeals, transparency reports | – | – | – | – | By hand, from the audit log |

## Web app and command line

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Web app | ◐ | – | – | – | In progress |
| `parcel` command line | – | – | – | – | Phase 3 |

## Registries, releases and edge

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| OCI, npm, Maven, generic | – | – | – | – | Phase 3 |
| Cargo, PyPI, NuGet, APT, RPM | – | – | – | – | Phase 3 |
| Shipyard importer | – | – | – | – | Phase 3, [ADR 0006](adr/0006-replace-shipyard-registries.md) |
| Release channels, Tauri and Electron manifests | – | – | – | – | Phase 4 |
| CDN edge, custom domains, invalidation | – | – | – | – | Phase 5, [ADR 0003](adr/0003-edge-architecture.md) |
| Image transforms | – | – | – | – | Phase 6 |

## Evidence

| Check on 2026-12-27 | Result |
| --- | --- |
| Go tests with the race detector, Postgres 18.7, Versity S3 Gateway and ClamAV 1.5 | Pass |
| The same tests on Postgres 16, without the race detector | Pass |
| Storage suite on MinIO, RustFS and Garage | Pass |
| Six S3 clients against the S3 endpoint over HTTP and HTTPS, and the AWS SDK for Go in process | Pass |
| 105 checks in the S3 endpoint, attached buckets, multipart uploads and link rules removed one at a time | A test failed for each |
| golangci-lint, `go vet`, formatting, `go mod tidy -diff` | Clean |
| Trivy on the repository, configuration and image | No high or critical findings |
| Gitleaks | No findings |

The phases are explained in the [roadmap](../ROADMAP.md).
