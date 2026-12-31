# Feature readiness

This page is the source of truth for what works. A mark needs evidence: code for "implemented", a passing automated test for "tested", a written security review by someone who did not write the code for "security-reviewed", and a production installation for "production-ready".

- Last updated: 2026-12-31
- **Nothing is production-ready.** Nobody outside the project has reviewed the security, and no load test has happened.
- **Security reviews so far**, all inside the project: moderation ([review](design/reviews/opus-code-review-moderation.md)), sharing ([review 1](design/reviews/opus-sharing-review-1.md)), the S3 endpoint and attached buckets ([review 1](design/reviews/opus-s3-review-1.md), [review 2](design/reviews/opus-s3-review-2.md)), and sharing and S3 together ([final review](design/reviews/opus-phase2-final-review.md): go, no must-fix). Sign-in with providers was reviewed three times: no-go twice ([review 1](design/reviews/opus-signon-oidc-review-1.md), [review 2](design/reviews/opus-signon-oidc-review-2.md)), then go without a must-fix ([review 3](design/reviews/opus-signon-oidc-review-3.md)). Two-step sign-in was reviewed once: go without a must-fix ([review 1](design/reviews/opus-signon-two-step-review-1.md)). A [verification](design/reviews/opus-signon-fix-verification.md) then checked all fixes of both, up to commit `24853b0`: go without a must-fix. A [final delta review](design/reviews/opus-signon-final-delta.md) checked the fixes of that verification and the notices of two-step sign-in, up to commit `1ec1b5a`: go without a must-fix. A [review of the last batch](design/reviews/opus-signon-last-batch.md) checked the fixes of S8 and N25 to N30 and ending all other sessions, up to commit `d61627a`: go without a must-fix. It found that N27 was closed only in part. The fix of S9 closes the rest. N31 to N34 are fixed too, and N35 has a [fix on the server](adr/0009-sign-on.md#ending-a-stolen-session) that nobody has reviewed yet. Roles, teams, project access and service accounts were reviewed twice, both times go without a must-fix: up to commit `95c8f7d` ([review 1](design/reviews/opus-roles-review-1.md)), and with the fixes up to `bedb607` ([review 2](design/reviews/opus-roles-review-2.md)). Recovery links were reviewed once: go without a must-fix ([review 1](design/reviews/opus-recovery-link-review-1.md)). Ending a stolen session (N35) was reviewed once, up to commit `0a63898`: go without a must-fix ([review 1](design/reviews/opus-end-sessions-review-1.md)). Its nits N1 to N5 are fixed, and S1 waits for the web app. Invitations to the instance and making administrators were reviewed once, up to commit `6151bed`: go without a must-fix ([review 1](design/reviews/opus-instance-invitations-review-1.md)). S2 and N1 to N4 are fixed. S1 is open. How long the audit log of the instance is kept was reviewed once, up to commit `523f8b0`: go without a must-fix ([review 1](design/reviews/opus-audit-retention-review-1.md)). F1, S1 to S3, N1 and N2 are fixed, and nobody has reviewed these fixes yet.
- **Changed after the final review, not reviewed again:** what presigned S3 URLs answer while sharing is closed, tags of blocked files, removing an upload whose link cannot be created, and the password of a cancelled quick share. Each has a test that failed before. For sign-on: the fixes of S9, which the reviewer had tried themselves, and of N31, N32 and N34. For roles, teams and service accounts, after review 2: the fix of S5, the key behind a signed upload in the audit log (N7), and that a signed URL counts as use of its key (N8). For recovery links, after review 1: the fixes of S1, S2 and N1. For invitations to the instance and administrators, after review 1: the fixes of S2 and N1 to N3.
- **Not reviewed for security:** the pages of the web app for sign-in with providers, two-step sign-in, roles, teams and service accounts. The reviews above cover their server and API only.
- License: LunarLabs Open Source License (LOSL) 1.0. See `LICENSE`.

✅ yes, ◐ in part, – no

## Platform

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Single binary, Postgres 16 and 18, automatic migrations | ✅ | ✅ | – | – | |
| Configuration checks, secrets from files | ✅ | ✅ | – | – | |
| Health, readiness, Prometheus metrics, traces, JSON logs | ✅ | ✅ | – | – | |
| Docker image and Compose file | ✅ | ◐ | – | – | CI builds and scans the image, but does not start it. Started by hand, on amd64 only |
| Serving the web app from the server | ✅ | ✅ | – | – | |
| CI on GitHub Actions | ✅ | ◐ | – | – | Runs for every push to `main`, with Postgres 16 and 18. The check of commit messages is for pull requests only and has not run yet, because there was none |
| Signed release images | – | – | – | – | |
| Several server nodes, Valkey | – | – | – | – | Phase 6 |

## Accounts and access

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Registration, sign-in, sessions | ✅ | ✅ | – | – | Open registration stays closed until default quotas are set. No email is sent, no password reset by email |
| Organizations, projects, invitations | ✅ | ✅ | – | – | Invitation links are passed on by hand. The web app sends, lists, replaces and revokes them, and opens them. Renaming or deleting an organization or a project is API only |
| Invitations to the instance, for people who belong to no organization | ◐ | ✅ | ◐ | – | Server and API. Security [review 1](design/reviews/opus-instance-invitations-review-1.md) was a go without a must-fix. S2 is fixed: the links of an administrator end for good when that person loses the right. Nobody has reviewed the fixes. The web app has no page to send or list them. Its page for opening a link does not know this kind yet and shows no name of an organization or a role. Links are passed on by hand. See [ADR 0004](adr/0004-tenancy-and-authz.md#invitations-to-the-instance-and-its-administrators) |
| Making an account an instance administrator, and taking that right away | ◐ | ✅ | ◐ | – | Server and API. Security [review 1](design/reviews/opus-instance-invitations-review-1.md) was a go without a must-fix. S1 is fixed: the change needs a sign-in from the last five minutes, and so do the changes that lead around it. [Its review](design/reviews/opus-fresh-sign-in-review-1.md) found a way through a sign-in provider of the thief, which is closed. N1 and N2 are fixed: the change looks at the session again, and a disabled account can lose the right. Nobody has reviewed these two fixes. The web app has no page for it yet. The last administrator stays. See [ADR 0004](adr/0004-tenancy-and-authz.md#invitations-to-the-instance-and-its-administrators) |
| Built-in roles, tenant isolation | ✅ | ✅ | – | – | |
| API keys: scopes, project limit, expiry, rotation | ✅ | ✅ | – | – | |
| API keys for one bucket, upload-only keys | ✅ | ✅ | ✅ | – | The web app makes upload keys under Sharing. The dialog for API keys does not offer one bucket yet |
| Audit log of an organization | ✅ | ✅ | – | – | |
| Custom roles | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)). See [ADR 0010](adr/0010-roles-teams-service-accounts.md#evidence) |
| Project Member: a role that sees only the projects someone is given | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)) |
| Teams and access to single projects | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)) |
| Team leads, and what a member can reach through which team | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)) |
| Service accounts with API keys that end | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)): lifetime set by the organization, rotation with an overlap and its end, disabling |
| S3 access keys for service accounts: one bucket, prefix, four scopes | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)). See [ADR 0010](adr/0010-roles-teams-service-accounts.md#service-accounts) |
| Notices before a key of a service account ends | ✅ | ✅ | ◐ | – | Server, API and web app. Server and API were reviewed ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)), with a count of unseen notices. No email |
| Single sign-on (OIDC) | ✅ | ✅ | ◐ | – | Server, API and web app. Tested with Dex, not with a real Google account. See [ADR 0009](adr/0009-sign-on.md) |
| Recent sign-in for instance administration | ✅ | ✅ | ◐ | – | One hour. Five minutes for changing administrators, the sign-in providers of the instance, a recovery link, the reset of two-step sign-in, and how an administrator signs in to their own account. Security [review 1](design/reviews/opus-fresh-sign-in-review-1.md) was a go without a must-fix. S1, S2, S3 and N1 are fixed, and N2, the clocks of the server and the database, is documented. Nobody has reviewed these fixes. Tested with a provider in software that does not ask again, not with a real Google account. See [ADR 0009](adr/0009-sign-on.md#changes-that-need-a-fresh-sign-in) |
| Disabled accounts learn the reason at sign-in | ✅ | ✅ | – | – | After the right password only |
| Two-step sign-in: authenticator app, recovery codes, passkeys | ✅ | ✅ | ◐ | – | Server, API and web app. Passkeys were tested with a device in software and by hand in Chromium 154, not with a real key or phone. See [ADR 0009](adr/0009-sign-on.md#two-step-sign-in) |
| Requiring two-step sign-in in an organization, reset by an administrator | ✅ | ✅ | ◐ | – | Server, API and web app. API keys of members without it keep working |
| Ending all other sessions at sign-in, and all sessions of a person by an administrator | ✅ | ✅ | ◐ | – | Server, API and web app. The pages passed [visual review 2](design/reviews/fable-end-sessions-review-2.md). Security [review 1](design/reviews/opus-end-sessions-review-1.md) covered the server and API and was a go without a must-fix. The web app now shows the notice of its finding S1, and nobody has reviewed that for security. API keys and S3 keys stay. See [ADR 0009](adr/0009-sign-on.md#ending-a-stolen-session) |
| Known devices: wrong passwords from elsewhere do not block a browser that signed in before | ✅ | ✅ | ◐ | – | Server only, the web app needs nothing for it. Security [review 1](design/reviews/opus-signin-devices-review-1.md) was a go without a must-fix. S1 to S4, N2 and N4 are [fixed](design/reviews/opus-signin-devices-review-1.md#fixes), N1 and N3 are documented, and nobody has reviewed the fixes. A new browser is still refused while such a flood lasts. See [ADR 0009](adr/0009-sign-on.md#known-devices) |
| Recovery link from an administrator, for a lost passkey or a forgotten password | ✅ | ✅ | ◐ | – | Server, API and web app. The pages passed [visual review 4](design/reviews/fable-recovery-link-review-4.md). Security [review 1](design/reviews/opus-recovery-link-review-1.md) was a go without a must-fix. Its findings are fixed, and nobody has reviewed the fixes. See [ADR 0009](adr/0009-sign-on.md#a-recovery-link-for-a-lost-way-in) |

## Storage and sharing

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Buckets, visibility, quotas for size and files | ✅ | ✅ | – | – | |
| Quotas for organizations and projects, for size and number of files, with room reserved for every upload | ◐ | ✅ | – | – | Server and API. The web app has no pages for it yet. The operator sets defaults for organizations and for personal workspaces, and a quota for one of them. Owners and admins set lower ones inside. Deleted files count until they are gone. Security reviews [1](design/reviews/opus-quotas-review-1.md), [2](design/reviews/opus-quotas-review-2.md), [3](design/reviews/opus-quotas-review-3.md), [4](design/reviews/opus-quotas-review-4.md), [5](design/reviews/opus-quotas-review-5.md), [6](design/reviews/opus-quotas-review-6.md) and [7](design/reviews/opus-quotas-review-7.md) said no. The findings are fixed. The last fix keeps the sum of deleted files for each bucket ([issue 64](https://github.com/LunarLabsLLC/Parcel/issues/64)), so they no longer slow uploads down. [Its review](design/reviews/opus-deleting-sums-review-1.md) said yes, with a fix that the reviewer wrote and nobody else has reviewed yet. The fixes for review 7 were tested, but not reviewed again. See [ADR 0011](adr/0011-organization-quotas.md) |
| Uploads that stall end by themselves, and owners and the operator can end them | ◐ | ✅ | – | – | Server and API. The web app has no page for it yet |
| Notices at 75%, 90% and 100% of a quota, configurable | ◐ | ✅ | – | – | In the API and the audit log. The web app does not show them yet. No email |
| Limit of organizations that a person can create | ◐ | ✅ | – | – | Five, configurable, with another number for one person through the API. The web app does not show it yet. Someone with several accounts has it several times |
| Upload, download, ranges, metadata, listing | ✅ | ✅ | – | – | |
| Multipart upload | ✅ | ✅ | ◐ | – | Reviewed: the quota, parts left behind and completing twice. An attack with 900 uploads and late parts left no parts behind. Not reviewed yet: with S3 storage, a part that was not saved counts until its upload ends. Open: when the database connection breaks while a part is accepted, Parcel cannot tell whether it was, and the client may have to send the part again |
| Signed URLs, separate content origin | ✅ | ✅ | ◐ | – | The rules for signed URLs were reviewed, the content origin only for share pages. That a URL ends with the API key that made it came later, and [review 2 of roles](design/reviews/opus-roles-review-2.md) covers it |
| Previews for signed-in members, also while sharing is closed | ✅ | ✅ | – | – | Server, API and web app. The web app sends the [preview token](adr/0005-untrusted-content-origin.md#previews-in-the-web-app) before it loads a file. Checked in Chromium and Firefox, not in Safari |
| Filesystem driver | ✅ | ✅ | – | – | |
| S3 driver | ✅ | ✅ | – | – | Four servers tested, see [S3 compatibility](storage/s3-compatibility.md) |
| S3-compatible endpoint, S3 access keys | ✅ | ✅ | ✅ | – | Seven clients in the test run, see [tested clients](storage/s3-compatibility.md#tested-clients). The web app makes keys for service accounts; keys of people are API only. Off until the operator sets `PARCEL_S3_API_URL`. The scopes and prefixes of keys of service accounts came later and were part of the reviews of roles ([1](design/reviews/opus-roles-review-1.md), [2](design/reviews/opus-roles-review-2.md)). The final review confirmed the fixes of the first two |
| Attached buckets, read-only | ✅ | ✅ | ✅ | – | Tested with Versity S3 Gateway only. API only. Only endpoints from the list of the operator. The final review confirmed the fixes of the first two. The four connection tests that can run at once are shared by all organizations |
| Sharing files of attached buckets | ✅ | ✅ | ✅ | – | Off until a project or a bucket allows it, and only for endpoints the operator trusts |
| Lifetime limit for signed and presigned URLs | ✅ | ✅ | ✅ | – | Holds for new URLs and at every use |
| Limits for unfinished uploads and parts of an organization, minimum speed of an upload | – | – | – | – | Until then, an organization can keep many uploads open, and a slow one holds a connection. A part that arrives after its upload ended is not counted until it stops |
| [Audit log of the instance](adr/0004-tenancy-and-authz.md#the-log-of-the-instance), for instance administrators | ✅ | ✅ | ◐ | – | Server, API and web app. Security [review 1](design/reviews/opus-instance-audit-review-1.md) was a go without a must-fix; its fixes are not reviewed again. The page passed [visual review 2](design/reviews/fable-instance-audit-review-2.md) |
| [How long that log is kept](adr/0004-tenancy-and-authz.md#how-long-events-are-kept): 365 days, or 30 to 3,650 days when an administrator sets it | ◐ | ✅ | ◐ | – | Server and API. A shorter time deletes nothing for seven days. Security [review 1](design/reviews/opus-audit-retention-review-1.md) was a go without a must-fix. All its findings are fixed, and the fixes are not reviewed again. The web app has no page for it yet. Events of organizations never expire |
| [Share links](adr/0008-sharing.md): expiry, password, download limit, revoke, audit | ✅ | ✅ | ✅ | – | API, web app and the public page. Closed on a new instance, like all public sharing. New links end after 30 days. The final review confirmed the fixes of the first |
| Own links and links of others: eight permissions, for roles and API keys | ✅ | ✅ | ✅ | – | API and web app |
| [Sharing settings](adr/0008-sharing.md) of organizations and projects, with limits, also for signed URLs | ✅ | ✅ | ✅ | – | API and web app |
| Signed and presigned URLs refused for files that need a password | ✅ | ✅ | ✅ | – | API and S3 endpoint. By the settings, and while a file has an active link with a password |
| Public page of a share link, text snippets, chat previews | ✅ | ✅ | ✅ | – | Looked at in Chromium at four widths, light and dark. Video played in Chromium and Firefox. **No design review yet.** Not tried in a real chat app or Safari |
| Uploads from [ShareX, Flameshot and the command line](self-hosting/sharex.md) | ✅ | ◐ | ◐ | – | The curl commands of the guide were run. ShareX and Flameshot themselves were not |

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
| Abuse reports, moderation queue, suspension | ✅ | ✅ | – | – | API and web app. Reports accept share links. No email is sent |
| Severity, reach, sorting and filters of the queue | ✅ | ✅ | – | – | API and web app |
| Report page at `/report`, pages for closed links | ✅ | ✅ | – | – | Checked by hand in Chromium and Firefox. The [visual review](design/reviews/fable-public-pages-review.md) did not approve them. Its findings are fixed; the second look and the review by Astra are open |
| Public sharing closed until files are matched against known hashes | ✅ | ✅ | – | – | The default. Variable, API and the policy page of the web app. Downloads and previews for members keep working |
| Attestation that Cloudflare checks public files | ✅ | ✅ | – | – | Refused unless the operator sets `PARCEL_CLOUDFLARE_ATTESTATION=permitted`. Forbidden on the managed instance. Not a hash check: opens public buckets, images only, after they are public. Parcel cannot verify it |
| Telling members in advance whether sharing is open | ✅ | ✅ | – | – | Two yes or no values in `/auth/config`, without a reason. The web app uses them for buckets and signed URLs |
| Count of public buckets and their organizations for instance administrators | ✅ | ✅ | – | – | API and web app |
| Dry run of a policy change: what opens and closes | ✅ | ✅ | – | – | Saves nothing and is not in the audit log. No number for signed links. The web app shows it before a policy is saved |
| Outdated decisions, policy changes and liftings are refused, repeated ones are applied once | ✅ | ✅ | ✅ | – | Server, API and web app. Requests without the version are refused |
| Moderation pages in the web app: queue, cases, suspensions, scanners, policy | ✅ | ✅ | ✅ | – | Fable [approved](design/reviews/fable-visual-review-7.md#11-verdict) them from screenshots. One layout finding is open at 1440 px (N63). A [code and security review](design/reviews/opus-code-review-moderation.md#7-verification) inside the project approved the code |
| Appeals, transparency reports | – | – | – | – | By hand, from the audit log |

## Web app and command line

| Feature | Implemented | Tested | Security-reviewed | Production-ready | Notes |
| --- | --- | --- | --- | --- | --- |
| Web app | ◐ | ◐ | – | – | In progress. Accounts, sign-in with providers, two-step sign-in, organizations, members, invitations to an organization, roles, teams, service accounts, buckets, files, share links, upload keys, API keys, the audit log and moderation have pages. Invitations to the instance, making administrators, S3 access keys of people and attached buckets have none. Automated tests cover moderation, transfers, the rules of sharing, and some rules of roles and sign-in. CI does not run the browser scripts in `web/tests` |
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

| Check from 2026-12-27 to 2026-12-31 | Result |
| --- | --- |
| Go tests with the race detector, Postgres 18.7, Versity S3 Gateway and ClamAV 1.5 | Pass |
| The same tests on Postgres 16.16, also with the race detector | Pass |
| Storage suite on Versity S3 Gateway, MinIO, RustFS and Garage, and the tests of quotas with S3 storage | Pass |
| Six S3 clients against the S3 endpoint over HTTP and HTTPS, with files on a disk, in Versity S3 Gateway and in MinIO, and the AWS SDK for Go in process | Pass |
| 105 checks in the S3 endpoint, attached buckets, multipart uploads and link rules removed one at a time | A test failed for each. Before the sharing settings were added |
| golangci-lint, `go vet`, formatting, `go mod tidy -diff` | Clean |
| Trivy on the repository and configuration | No high or critical findings |
| Trivy on the image | No high or critical findings |
| Gitleaks | No findings |
| Web app: types, lint, 81 tests, build and size limits | Pass |
| CI on `main` up to `8b12852`, 38 runs with Postgres 16 and 18 | 29 passed, the last one included. 8 were cancelled by a newer push. 1 failed on a test of the sign-in limit that depended on timing, fixed in `666c95c` |
| Design of the pages for [sign-in with providers](design/reviews/fable-signon-visual-review-2.md), [two-step sign-in](design/reviews/fable-two-step-visual-review-2.md), and [roles, teams and service accounts](design/reviews/fable-roles-visual-review-2.md), from screenshots | Approved. The last one on a condition (N54), which `1ec1b25` met before the merge |
| 32 security checks of share links and bucket keys removed one at a time | A test failed each time. Before the sharing settings were added |
| The same for 12 rules of the list, the count, the uploads and the page of share links | A test failed each time. Before the sharing settings were added |
| The same for 67 rules of the sharing settings, the permissions, the password cookie and the review fixes | A test failed each time |
| The same for 6 rules of the fixes after the final review | A test failed each time |
| The same for 119 rules of sign-in with providers and the fixes after its three reviews | A test failed for 118. The other rule is a second safeguard: with both removed, a test fails. Before the fixes after the verification |
| The same for 129 rules of two-step sign-in, passkeys, the requirement of an organization and the fixes after the review | A test failed each time. Before the fixes after the verification |
| The same for 19 rules of the fixes after the verification of sign-on | A test failed each time |
| The same for 21 rules of the fixes after the final delta review of sign-on, and of ending all other sessions | A test failed each time |
| The same for 7 rules of the fixes after the review of the last batch | A test failed each time |
| The same for 58 rules of organization quotas, reservations, the recount and their migration | A test failed each time |
| The same for 72 rules of quotas for files, projects and owners, the defaults, the notices, the guard of registration and the limit of organizations for each person | A test failed for 70. The other two are a second safeguard: with both checks removed, a test fails |
| The same for 62 rules of the fixes after the security review 1 of quotas: arriving bytes, deleted and kept files, uploads that only hold room, ending them, names in lists, temporary files and outdated changes | A test failed for 61. The other one changes nothing: it counts uploads of the same link also for requests without a link, and those have none |
| The same for 28 rules of the fixes after the security review 2 of quotas: downloads of deleted files, small parts, uploads that lost their room, sizes of files that were not published, and senders and keys in the list of running uploads | A test failed for 26. The other two change nothing: access to a project never includes members or keys |
| The same for 62 rules of the fixes after the security review 3 of quotas: parts on S3 storage, the time that readers have, downloads in ranges, evidence of decided cases and lost answers | A test failed each time |
| The same for 21 rules of the fixes after the security review 4 of quotas: completing an upload while parts arrive, parts that are left out, small parts, and who is to blame for a broken upload | A test failed each time |
| The same for 16 rules of the fixes after the security review 5 of quotas: requests to the storage whose sender left, completions at the same time, and files that outlive their upload | A test failed each time |
| The same for 12 rules of the fixes after the security review 6 of quotas: the lease of a completion, and uploads that end while they are completed | A test failed each time |
| The same for 22 rules of the fixes after the security review 7 of quotas: renewing that lease with a busy database, and files and parts that arrive late | A test failed for 21. The other one changes no result: the end of a completion would wait for a database connection one step earlier |
| The same for 65 rules of recovery links: who can create one, the token, expiry, the one use, what ends an open link, what the use removes, replacing its password, the audit log and the cleanup | A test failed each time |
| The same for 10 rules of the fixes after the security review 1 of recovery links: the password of the creator, `reset_by`, a provider that is on again, and the three rules that the review found without a test | A test failed each time |
| The same for 35 rules of ending stolen sessions: the choice on every way in, the second step, the locks, half sign-ins, the action of an administrator, the notice and the audit log | A test failed for 34. The other one is the order in which sessions are locked: without it, PostgreSQL still read them in one order here, but does not promise it |
| The same for 62 rules of the audit log of the instance: who can read it, the filters and pages, which log an event is in, and what the events say | A test failed each time |
| The same for 40 rules of the recorded reads of that log: when a read is recorded, by whom and with which filters, and again who can read which log | A test failed each time |
| The same for 28 rules of the fixes after the security review 1 of that log: reads from another site, where a read starts, time zones, senders who left, the first administrator and `project_id` | A test failed each time |
| The same for 74 rules of invitations to the instance and of its administrators: who can use the routes, the limit, the token, expiry, replacing, the account that ends an invitation, the list, the last administrator, the locks, the events and the cleanup | A test failed for 71. The other three had no test and have one now. The tests ran without the race detector, on Postgres 18.7 |
| The same for 19 rules of the fixes after the security review 1 of those invitations: links that end with the right of their sender, requests that were already waiting, the session of the caller, disabled accounts and an address changed by hand | A test failed each time. The tests ran without the race detector, on Postgres 18.7 |
| The same for 50 rules of how long the log of the instance is kept: the default and the limits, who can change it, what a change records, which events are deleted, the batches and the locks, the history of open cases, and the remembered trusted endpoints | A test failed for 49. The other one, that the server remembers whether only trusted endpoints are allowed, had no test before and has one now. The tests ran without the race detector, on Postgres 18.7, for one rule on 16.16 |
| The same for 20 rules of the fixes after the security review 1 of that setting: the seven days before a shorter time deletes, what ends and what repeats them, the date in the answers, days of 24 hours, the history of cases that ended and of suspensions, and the sign-in for releasing a legal hold | A test failed each time. The tests ran without the race detector, on Postgres 18.7 |
| Deleting 404,000 of 930,000 events while others are written, on Postgres 18.7 with its files in memory | 2.1 seconds in 405 batches. New events took 0.54 ms (median) and 3.0 ms (99th percentile), against 0.55 and 2.5 ms before |
| A stolen session that ends all others in a loop, against nine ways to sign in, three rounds each | The owner stayed signed in and the stolen session ended, each time. Without the choice, the owner was out each time |
| 17 right passwords in about 25 seconds while 30 addresses send wrong ones, on Postgres 18.7 and 16.16 | From a known device, all 17 were accepted on both. From new browsers, 1 and 2 were accepted. At most 12 wrong passwords were checked in each round |
| 25 rules of known devices removed one at a time: the limits and their order, what the cookie signs, when it ends, and which sign-ins set it | A test failed for 24. The other one, that capital letters and spaces in an address give no new tries, had no test before and has one now |
| 11 rules of the fixes after the security review 1 of known devices removed: the limits for an address, a running sign-in, a session and the size of a key | A test failed each time, on Postgres 18.7 |
| Each fix of the sharing review undone, 18 checks | The test for it failed each time |
| The reviewer's own attacks against the fixed version | None works. No deadlock in about 10,000 operations |
| Password page of a share link in Chromium and Firefox | The cookie is `Secure`, `HttpOnly` and `SameSite=Strict`, for this link and one hour. A new password locks the page again |
| A video with three jumps on a share page | Counted as one download. MP4 and WebM in Chromium, WebM in Firefox |
| Shell commands of the [ShareX guide](self-hosting/sharex.md) against a running server | Pass, with a stand-in for Flameshot |

Phases and their order are tracked in the team's project tracker.
