# Threat model

This page lists what can go wrong in Parcel, what stops it, and which test proves it. It follows STRIDE: spoofing (S), tampering (T), repudiation (R), information disclosure (I), denial of service (D) and elevation of privilege (E).

- Last updated: 2026-12-31
- **Reviewed inside the project, by someone who did not write the code:** sharing ([review 1](../design/reviews/opus-sharing-review-1.md)), the S3 endpoint and attached buckets ([review 1](../design/reviews/opus-s3-review-1.md), [review 2](../design/reviews/opus-s3-review-2.md)), and all of it together at `6b15adf` ([final review](../design/reviews/opus-phase2-final-review.md): go, no must-fix). Its two should-fix findings are fixed, each with a test that failed before. Those fixes have had no review of their own.
- Custom roles, teams, team leads, access to projects, service accounts and their S3 access keys were reviewed twice: at `95c8f7d` ([review 1](../design/reviews/opus-roles-review-1.md): go, no must-fix), and with the fixes at `bedb607` ([review 2](../design/reviews/opus-roles-review-2.md): go, no must-fix). One of these fixes changed signed URLs, and review 2 covers it. Review 2 found two more should-fix points: a deadlock, which is fixed with a test that failed before, and what `api_key:read` and `audit:read` show, which is written down below. That fix and two additions that review 2 suggested, the key behind a signed upload in the audit log and the last use of a key, have had no review of their own.
- Nobody outside the project has reviewed the security yet. See [readiness](../readiness.md) for each feature.

**How to read the status**

| Status | Meaning |
| --- | --- |
| Covered | The feature exists, the controls are in the code and the named tests pass |
| Partly covered | Some controls exist; the gap is written down |
| Gate | The feature does not exist yet. It must not ship before the listed tests exist and pass |

Test names are Go tests under `backend/internal/`.

## What we protect

1. Private files, packages and releases of each organization
2. The integrity of what people download, above all software updates
3. Credentials: passwords, sessions, API keys, signing keys, storage and origin credentials
4. The audit log
5. Availability of public downloads

## Who might attack

| Actor | Can do |
| --- | --- |
| Anonymous visitor | Send any request to the app, content and edge hosts |
| Member of another organization | Has a valid account and knows IDs from elsewhere |
| Member with a small role | Has valid access and wants more |
| Holder of a leaked key or link | Uses it from anywhere until it ends |
| Uploader | Controls file names, types and content |
| Upstream server | Controls the answers an attached bucket receives today, and a proxy or pull zone later |
| Someone who reports files | Sends reports without an account, true or false |
| Someone on an edge machine | Reads that machine's memory and disk |

## Trust boundaries

```text
browser / client ──▶ app origin ──────▶ parcel-server ──▶ PostgreSQL
                                             │      └──▶ ClamAV (optional)
browser ──────────▶ content origin ─────────┤──────────▶ storage backend
S3 client ────────▶ S3 origin ──────────────┘──────────▶ attached buckets, chosen by tenants

visitor ──▶ parcel-edge (planned) ──▶ parcel-server or an external origin
```

The operator, PostgreSQL and the storage backend are trusted. An operator with access to the disk or database can read everything. Parcel does not encrypt files at rest; use disk or backend encryption for that.

## Overview

| # | Threat | STRIDE | Status |
| --- | --- | --- | --- |
| 1 | [Cross-tenant exposure](#1-cross-tenant-exposure) | I, E | Covered |
| 2 | [Unauthorized object access](#2-unauthorized-object-access) | I, E | Covered |
| 3 | [Credential compromise](#3-credential-compromise) | S, E | Partly covered |
| 4 | [Cache poisoning](#4-cache-poisoning) | T | Gate |
| 5 | [Private content leakage](#5-private-content-leakage) | I | Covered for the server, gate for the edge |
| 6 | [Host header injection](#6-host-header-injection) | S, T | Covered |
| 7 | [Server-side request forgery](#7-server-side-request-forgery) | I, E | Covered for attached buckets and sign-in providers, gate for the rest |
| 8 | [Path traversal](#8-path-traversal) | I, T | Covered |
| 9 | [Malicious uploads](#9-malicious-uploads) | T, E | Covered for browsers; malware scan is optional |
| 10 | [Registry compromise](#10-registry-compromise) | T, S | Gate |
| 11 | [Dependency confusion](#11-dependency-confusion) | S, T | Gate |
| 12 | [Update tampering](#12-update-tampering) | T | Gate |
| 13 | [Denial of service](#13-denial-of-service) | D | Partly covered |
| 14 | [Storage exhaustion](#14-storage-exhaustion) | D | Partly covered |
| 15 | [Image transform abuse](#15-image-transform-abuse) | D, E | Gate |
| 16 | [Supply chain](#16-supply-chain) | T | Partly covered |
| 17 | [Compromised edge node](#17-compromised-edge-node) | I, T | Gate |
| 18 | [Domain takeover](#18-domain-takeover) | S | Gate |
| 19 | [Unauthorized invalidation](#19-unauthorized-invalidation) | T, D | Gate |
| 20 | [Illegal and harmful content](#20-illegal-and-harmful-content) | T, D, R | Partly covered; gate for registries and the edge |

Actions nobody can deny later (R) are handled by the [audit log](#audit-log).

## Threats

### 1. Cross-tenant exposure

A member of organization B reads or changes something that belongs to organization A.

**Controls**

- Every tenant route goes through one authorizer that denies by default. The server does not start when a route has no access rule.
- Each part of a path is resolved inside the part before it. Handlers use the verified IDs, not the text in the URL.
- Compound foreign keys stop a row from pointing into another organization.
- One rule decides whether a part of an address is an ID or a name. A name that would count as an ID cannot be created, so a name never leads to something else.
- Resources of other organizations answer `404`, the same as missing ones.
- The S3 endpoint looks up a bucket name only inside the organization of the key, and then asks the same authorizer.

**Proof:** `httpapi`: `TestEveryTenantRouteIsClosedToOutsiders`, `TestOwnOrganizationInThePathDoesNotOpenForeignResources`, `TestListsOnlyShowOwnTenant`, `TestAPIKeyStaysInItsOrganization`. They read the server's route table, so a new route is tested without anyone adding it. After the attacks they compare the victim's rows with a copy made before. `TestS3AccessIsDeniedByDefault` does the same for every S3 operation with a valid key of another organization, project or bucket. `TestANameMadeFromAnIDIsStillAName` creates names that resemble the IDs of others.

### 2. Unauthorized object access

Someone inside the organization goes beyond their role, or a key goes beyond its scopes.

**Controls**

- A key's rights are its scopes, cut down to the current rights of its creator, on every request.
- A key can be limited to one project or one bucket. It never manages other keys, and only a key of a service account can manage members, roles, teams and access to projects. A key for uploads (one bucket and `shares.create` alone) adds new files to its bucket and cannot read, list, replace or delete anything.
- Creating a signed URL that reads needs `shares.create` as well as `object:read`, because everyone with the URL can read the file. S3 access keys cannot have `shares.create`, so for a presigned URL that reads, the role of the person who made the key needs it.
- A signed URL allows one method on one key until it expires, for at most seven days, and never longer than a share link may live. Changing any part breaks the signature. An organization that wants to revoke every link alone turns signed URLs off with `require_revocable_links`, also those that exist.
- **A signed URL that an API key made ends with this key.** The signature covers the public start of the key's token. Every use looks the key up and asks the authorizer again, with the permissions that making the URL needed. So the URL stops at once when the key is revoked, has ended or was replaced and its overlap is over, when the account is disabled or deleted, and when the account, the person or the key loses the right. It never gets a later end than the key had. The [rules](../adr/0010-roles-teams-service-accounts.md#signed-urls-made-with-a-key) are in the ADR.
- **A signed or presigned URL never gets around the password of a share link.** One that reads a file is refused where the sharing settings do not allow a link without a password, and while the file has an active share link with one. The check runs when a REST URL is made and on every use of any URL: `GET`, `HEAD`, presigned S3 reads and lists, and the source of a presigned copy. The [exact rule](../adr/0008-sharing.md#settings-for-new-links) is in the ADR.
- A trusted storage endpoint does not make its files shareable. The bucket or its project has to allow it with `share_attached_files`, which is off until a signed-in administrator turns it on. The change is in the audit log.
- A [share link](../adr/0008-sharing.md) has 80 random bits. It can have an end, a password and a download limit, and it can be revoked. Everything is checked on every request, and nothing is cached.
- The download limit is checked and counted in one SQL statement. Links with a limit ignore range requests, so nobody gets the file in pieces for free.
- Creating a link for an existing file needs `object:read` as well as `shares.create`, and uploading one needs a role with `object:write`. Changing or restoring a link needs `object:read` too, because it can open the file.
- **People reach only the share links they made**, themselves or with an API key. Only administrators and owners see, change and revoke those of others. A hidden link answers like a missing one, and lists leave it out.
- An owner cannot undo what an administrator revoked.
- **New links end after 30 days**, and nobody can make one that lives longer until an administrator allows it. The server applies the limits of the organization and the project to every way to make or change a link, administrators included. Only a signed-in administrator can change them, never a key.
- Nobody can hand out a role stronger than their own. The next part has all rules about this.
- S3 access keys follow the same formula, and can be limited to one bucket. Those of service accounts have tighter limits, which the next part lists. Each S3 request needs a valid Signature Version 4: at most 15 minutes old in a header, at most seven days valid in a URL. The signature covers the method, path, query, host and every `X-Amz-` header; an unsigned one is refused. The body is compared with its signed hash, or each chunk with its signature.
- S3 parameters and headers that Parcel does not know are refused, not ignored.

**Roles, teams, access to projects and service accounts** ([ADR 0010](../adr/0010-roles-teams-service-accounts.md#nobody-gets-more-than-they-have))

- *Giving yourself more.* Giving, changing or removing a role needs every permission in it. Changing a role needs what it had before and what it has afterwards, so nobody can add a permission to their own role that they lack. Nobody gives themselves access to a project.
- *Going through a team or a service account.* Whoever changes the members of a team, or a service account and its keys, needs everything that the team or the account can do, in each of its projects.
- *Going from one project to the rest.* A role that someone has in one project gives only permissions about projects, buckets, objects and share links, and only there. The database refuses a team, a member or a service account of another organization.
- *Finding out about other projects.* A project where someone has nothing answers `404`, like one that does not exist, in the REST API and in the S3 endpoint. It is not in the list of projects, nor in the projects of a team, a service account or another member. There are two exceptions, on purpose: `api_key:read` shows the ID of the project and bucket and the prefix of every key in the organization, and `audit:read` shows the events of every project, and so its name and those of its buckets and files. Whoever looks after keys has to see all of them to revoke them. The numbers of projects of a team or a service account, and how often a role is used, leave out what the caller cannot reach. The role Project Member can only open the organization, and cannot list members, teams, keys or the audit log.
- *Leading a team.* A lead can read and change this one team and its members, and has no permission in the organization or in a project because of it. Only `team:manage` makes a lead or removes another one. No API key acts as a lead. A request that waited while its sender stopped being a lead is refused.
- *Becoming the owner.* Only the built-in role Owner makes an owner. Deleting the organization and requiring two-step sign-in cannot be in a custom role.
- *Saving over someone else's change.* A change of a role names the version that the person saw. If the role is newer, nothing is saved.
- *Two things at the same moment.* Each change locks the organization and then checks the rights of the caller again. A request that waited while its sender lost a permission is refused. The limits are counted under the same lock. Accepting an invitation locks the organization too and then reads the invitation again, so an invitation is not used if it was sent again or withdrawn meanwhile, or if its sender may no longer invite. A share link that a service account makes or changes first locks the account, so the link cannot come after the account is gone. Deleting an account locks the buckets of its links before the links, like deleting a file or a bucket.
- *A leaked key of a service account.* It ends after at most 366 days, and the database refuses one without an end. It can neither make, rotate nor revoke keys, nor change its account, a role that the account has, or what any service account may do in a project. After a rotation, the old secret works for at most seven days, and never longer than the key was made for. The key shows when that is. An owner can set a shorter maximum. Anyone with `service_account:manage` can stop every key of an account at once by disabling it. Enabling it again needs everything that the account can do, and brings back no key that was revoked or has ended.
- *An S3 access key of a service account.* It is for exactly one bucket and, if asked, one prefix in it. Listing, reading, writing and deleting are separate scopes. Every operation checks them, and what the account may do at that moment: also the source of a copy, each part of an upload, each key in `DeleteObjects`, and presigned URLs. A list must stay inside the prefix. A prefix ends with `/`, so `team-a/` does not open `team-abc/`. Such a key cannot list buckets.
- *A key that ends unnoticed, or that nobody replaces.* 14 and 3 days before the end, the audit log gets an event and everyone with `service_account:manage` a notice.
- *Coming back with old keys.* Whoever leaves the organization loses their API keys and S3 access keys for good.
- *Signing in as a service account.* It is no row in the table of people, so no session, password, passkey or provider can belong to it.
- *A key that outlives its maker's rights.* A key of a service account has only scopes that its maker had when they made it. Rotating it needs these scopes again.
- Every change is in the audit log with the state before and after. What a service account does is recorded with its name and the key it used. An upload through a signed URL is recorded with the name and the public start of the key that made the URL.

**Proof:** `s3api/sigv4`: the published AWS examples, `TestRefusesAnyChangeToASignedRequest`, `TestRefusesMalformedAuthentication`, `TestRefusesTamperedChunks`, `TestSignedBodyMustMatchItsHash`. `httpapi`: `TestRolesAreEnforcedOnEveryRoute`, `TestAPIKeyScopesAreEnforcedOnEveryRoute`, `TestProjectKeyStaysInItsProject`, `TestRoleChangesCannotEscalate`, `TestAPIKeyLimits`, `TestSignedDownloads`, `TestSignedUploads`, `TestSignedURLsFollowTheSharingSettings`, `TestSignedURLsCannotAvoidAPassword`, `TestPresignedReadsNeedThePermissionToShare`, `TestPresignedRequestsCannotAvoidAPassword`, `TestShareLinksFollowTheRulesOfTheirBucket`, `TestAttachedFilesNeedAnExplicitPermission`, `TestShareXKeyOnlyAddsFilesToItsBucket`, `TestShareNeedsReadAccess`, `TestShareIsRevokedAtOnce`, `TestShareExpires`, `TestShareDownloadLimitHoldsUnderConcurrency`, `TestShareFollowsItsObject`, `TestShareLinksBelongToTheirOwner`, `TestKeysReachOnlyWhatTheirOwnerCan`, `TestShareSettings`, `TestSharePolicyHoldsForEveryone`, `TestFilesForMembersNeedAPrivateBucket`, `TestUploadLifetimeComesFromTheClosestLevel`, `TestS3AccessIsDeniedByDefault`, `TestS3KeyLifecycle`, `TestS3RefusesWhatItCannotDo`. `signing`: `TestVerifyAcceptsOnlyTheSignedRequest`, `TestFieldsCannotBleedIntoEachOther`. `authz`: `TestOnlyAdministratorsReachLinksOfOthers`. `shares/settings`: `TestResolve`, `TestForKey`, `TestApply`, `TestLinksAgainstTheLimits`.

For roles, teams, access to projects and service accounts, `httpapi`: `TestCustomRoles`, `TestARoleInUseCannotBeDeleted`, `TestNobodyRaisesThemselvesWithARole`, `TestOnlyTheOwnerRoleMakesAnOwner`, `TestLimitsOfAnOrganization`, `TestTeams`, `TestTeamsGiveAccessToTheirProjects`, `TestATeamIsNoWayToMoreAccess`, `TestProjectAccess`, `TestProjectAccessStaysInTheProject`, `TestSomeoneWhoLeadsOneProject`, `TestTheListOfProjectsShowsWhatTheCallerCanRead`, `TestServiceAccounts`, `TestKeysOfServiceAccounts`, `TestAServiceAccountIsNoWayToMoreAccess`, `TestAServiceAccountNeverChangesItsOwnAccess`, `TestServiceAccountScopesAreEnforcedOnEveryRoute`, `TestAServiceAccountCanUseEveryRouteForKeys`. At the same moment: `TestAChangeThatWaitsLosesToADemotion`, `TestAChangeThatWaitsUsesWhatIsLeftOfTheRole`, `TestARoleGrownMeanwhileCannotBeGiven`, `TestLimitsHoldForRequestsAtTheSameMoment`, `TestChangesThatExcludeEachOther`, `TestAcceptingAnInvitationWhileItsRoleGoes`, `TestAKeyStopsWithItsServiceAccount`, `TestTheLastOwnerStaysWhenBothGoAtOnce`, `TestTwoOwnersRemoveEachOther`, `TestAKeyMadeWhileItsMakerGoesDoesNotComeBack`, `TestAChangeThatWaitsLosesToADisabledAccount`. For Project Members, leads, versions of roles and effective access: `TestAProjectMemberSeesOnlyTheirProjects`, `TestTheLeadOfATeam`, `TestLeadingATeamIsNoWayToMoreAccess`, `TestHoldersOfARoleCountOnce`, `TestAStaleRoleIsNotSaved`, `TestWhatAMemberCanReach`. For the keys of service accounts: `TestKeysOfServiceAccountsEnd`, `TestADisabledServiceAccount`, `TestScopesOfS3KeysOfServiceAccounts`, `TestPrefixOfAnS3Key`, `TestS3KeysOfServiceAccounts`, `TestAnS3KeyIsNoWayToMoreAccess`, `TestKeysThatEndSoonGiveANotice`, `TestEveryKeyGetsOneNotice`, `TestKeysEndWithTheMembership`, `TestANewRotationEndsTheOldSecretBeforeIt`, `TestAKeyShowsWhenItsOldSecretEnds`. For the fixes after the first review: `TestAServiceAccountGoesWhileItsKeyMakesLinks`, `TestAcceptingAnInvitationWhileItIsSentAgain`, `TestCountsLeaveOutHiddenProjects`, `TestARoleThatLostItsLastProjectPermission`, `TestASignedURLStopsWithTheKeyThatMadeIt`, `TestASignedURLNeverOutlivesItsKey`, `TestSomethingNewInAProjectThatIsDeleted`, `TestAcceptingAnInvitationWhileItsSenderIsDemoted`. For those after the second: `TestAServiceAccountGoesWithTheFileOfItsLinks`, `TestDeletingAServiceAccountLocksTheBucketsOfItsLinksFirst`, `TestTheAuditLogNamesTheKeyBehindASignedUpload`, `TestASignedURLCountsAsUseOfItsKey`. `authz`: `TestProjectAccessOnlyAddsWhatCountsInAProject`, `TestAccessToOneProjectDoesNotReachTheOthers`, `TestAKeyIsLimitedByItsKind`. `platform/database`: `TestNobodysAccessChangesWithTheRolesMigration`, `TestS3KeysOfFormerMembersAreRevoked`, `TestRolesMadeByHandDoNotStopTheUpgrade`.

**Remaining risk:** a signed URL that someone made in the web app, so with a session, works until it expires, even after they lose access. So does one that a key made before Parcel wrote the key into the URL, for at most seven days after the update. Delete the object, turn on `require_revocable_links` or replace the signing secret to stop it early. A presigned S3 URL is not a share link: nobody can revoke it alone. It ends when it expires, when its access key expires or is revoked, or when the creator loses the right. The sharing policy limits how long it may live, and can refuse all URLs that cannot be revoked one by one. A signed S3 request can be repeated for 15 minutes by whoever reads it, so the endpoint needs HTTPS. With `UNSIGNED-PAYLOAD`, which many clients choose over HTTPS, the signature does not cover the body. A password protects one file at one key: a second share link without a password still opens it where the settings allow one, a member can copy the file under another key, and a presigned list shows the name, size and ETag of a file with a password link. A share link also outlives the access of its creator, and then only an administrator can revoke it. `shares.read.all` shows the addresses of all links of the project, so a key with only this scope can open the shared files without `object:read`. Give it only to keys that may read those files. In a public bucket, a share link protects nothing: everyone can open the file at its public address. The sharing settings do not close public buckets of files that Parcel stores, also not where links need a password: someone with `bucket:update` can still open one. Two people, or two service accounts, who can both give access to projects can give each other what each of them has, but not more than both have together. Someone with `project:grant` can give access to a team that they are in, and it stays when their own role gets smaller. A key of a service account works from every address until it ends or someone revokes it. **Someone who leaves may have kept its secret**, because it belongs to the account and not to them: rotate the keys they made or rotated, with no grace period. The audit log names them. Notices of keys that end appear only in Parcel, and nobody gets an email. Someone with `service_account:manage` can disable an account that is stronger than they are, and so stop a build. Names of projects and buckets are unique in an organization, so someone who can create one can learn that a name is taken by a project they cannot see. Deleting a role that is used only in projects the caller cannot see answers that it is in use, without a number.

### 3. Credential compromise

Passwords are guessed, or a session, key or secret leaks.

**Controls**

- Passwords use Argon2id with 64 MiB and three passes. An unknown email address costs the same time as a wrong password.
- Sign-in, registration and invitation lookups are limited per client address. Sign-in is also limited per account. The second step is limited per running sign-in, not per address. A new password is limited per address and per session, so a stolen session cannot guess the current one from many addresses.
- The limiter keeps a hash of each key, so a long email address takes no more memory than a short one.
- Wrong passwords from elsewhere do not block a browser that signed in to the account before. It has a signed [device cookie](../adr/0009-sign-on.md#known-devices), and its tries count on their own: 10 for each cookie, then 10 an hour. All known devices at one address share 60 a minute, so one address with many accounts cannot keep every password check busy. The cookie opens nothing, works for one account and ends with the password. Ending sessions leaves it, because someone with a stolen session could otherwise make every device of the owner unknown and then use up the tries.
- Sessions, API keys and invitation tokens are stored as hashes only.
- The invitation page removes the fragment from browser history and sends the token in the request body for preview, registration or acceptance. A change of account stops transfers and clears the previous account’s cached data before navigation.
- The session cookie is `HttpOnly` and `SameSite=Lax`, with the `__Host-` prefix on HTTPS. Requests that change something are refused when the browser reports another site. Under `/admin/`, reading is refused too, also from another subdomain: some of these reads are recorded, and a link on another site must not put a read in the name of an administrator. **Plain HTTP is not covered:** browsers report the site only to HTTPS addresses and to `localhost`. Over HTTP a link can still make the browser of an administrator read, and the event looks like a search of their own.
- A password change ends all other sessions. Keys can expire, be rotated and be revoked.
- Everything under `/admin/` needs a sign-in from the last hour, for reading too. Changing who is an administrator and creating a recovery link need one from the last [five minutes](../adr/0009-sign-on.md#changes-that-need-a-fresh-sign-in). Signing in again ends the session it replaces, so a copied cookie never gains the new hour.
- A disabled account is told so, with the operator's notice, only after the right password. A wrong password and an unknown address still get the same answer after the same work. With two-step sign-in, the second step comes first too.
- Secrets in the configuration print as `[redacted]`.
- Passwords of share links use the same Argon2id. Attempts are limited for each client address and link, and for each link in total. Above the limit even the right password is refused without being checked, so the answer does not help a guesser. The page tells nothing about the file before.
- The cookie of a share link with a password is `Secure`, `HttpOnly`, `SameSite=Strict`, for the content host and the path of this link only. The server checks its end and its signature on every request. It lasts one hour and contains neither the password nor its hash. A new password or a revocation ends it. Without HTTPS on the content origin, Parcel refuses passwords for links, except on a loopback address.
- A ShareX file holds a key in readable form. That key can only add files to one bucket. Parcel shows it once and stores a hash.
- S3 secrets and the credentials of attached buckets have to be readable for Parcel. They are encrypted with AES-256-GCM and a key derived from `PARCEL_SECRET_KEY`, bound to their row, and never returned or logged. The secret of an S3 key is shown once, and is deleted when the key is revoked.
- S3 keys are not accepted by the REST API, and API keys not by the S3 endpoint. Only a signed-in session creates S3 keys.
- Parcel uses only the credentials that the tenant entered for an attached bucket, never those of the server or its cloud role.

**Sign-in providers** ([ADR 0009](../adr/0009-sign-on.md))

- *A forged or stolen answer.* The code flow with PKCE. `state`, `nonce` and verifier come from a secret in the cookie of one browser. An answer works once, for 10 minutes, in this browser and at this provider. Starting another sign-in in the same browser ends the one before. The ID token must have the right signature, issuer, client, nonce and expiry. `HS256` and `none` are never accepted.
- *Taking an account through its email address.* An equal address never opens or connects an account. That needs the password of the account, or its own session with a recent sign-in. A provider that does not call the address verified can neither connect nor create an account.
- *Guessing in the connect step.* It has the same limits, the same answers and the same work as signing in with a password.
- *Leaks.* The client secret is encrypted like S3 secrets and never returned. Codes, tokens and `state` are in no log, trace, audit entry or answer. Text from the provider is not shown to anyone. The log of the server names the error code.
- *Leaving.* Turning a provider off, removing it or disconnecting it ends the sessions that began there, and a sign-in that is running at that moment stops, also when the provider is turned on again. Nobody can remove their only way to sign in, also not with two requests at once.
- *A provider of a thief.* Whoever controls a provider can sign in to every account that is connected to it. So adding, changing and removing one needs a sign-in of the administrator from the last five minutes. A copied cookie is not enough after that, neither to put a provider under a name that people know, nor to lock out administrators who sign in only there. Each change is in the audit log.
- *An unlocked computer.* The hour of a recent sign-in starts when the provider last checked the person (`max_age`, `auth_time`). A provider that lets a remembered person through does not give it, also not when that person creates an account or finishes a second step. Deleting the request for the time from the address does not help, once the provider has sent the time before.
- *Look-alikes.* An email address with letters that turn into others, such as the Kelvin sign, or with characters that nobody can see is refused. The names of claims in an ID token must be spelled exactly.
- Sign-ins, connections and every change of a provider are in the audit log.

**Two-step sign-in** ([ADR 0009](../adr/0009-sign-on.md#two-step-sign-in))

- *Going around the second step.* One function opens every session, and it refuses without the second step: after a password, after a provider and in the connect step. An invitation and a new connection to a provider wait for it too.
- *Guessing.* Five wrong codes in a row make the account wait, from 30 seconds up to a day, whatever the address. Each wait is recorded and logged without the code, and shown to the owner, because it means that someone knows the password. Every step is also limited per client address. Recovery codes have 80 random bits.
- *Using a code again.* A code of the app and a recovery code work once, also with several requests at the same moment. A passkey challenge works once, for five minutes, in one browser.
- *A fake page.* A passkey answers only for the host name of this instance. Parcel checks the origin, the host, the signature and that the device checked the person.
- *A copied passkey.* If its counter does not go up, it is refused and the log names it.
- *A lost device.* Removing a passkey or the app, or replacing the app, ends the other sessions that it opened or that added it, and a sign-in with it that is running.
- *Taking the second step away with a stolen session.* On the account of an administrator, beginning to add an app or a passkey, removing one, new recovery codes, and connecting or disconnecting a provider need a sign-in from the last five minutes. So does an administrator who resets the two-step sign-in of another account. For everyone else, changing the own account needs the hour.
- *Shutting the owner out.* Recovery codes and passkeys work while the app has to wait. The only way to sign in cannot be removed. A passkey of an old host name does not count as one.
- *A change during a sign-in.* A new password, a removed passkey, a reset, ending all other sessions and a disabled account stop a sign-in that is running. One that began with the choice to end other sessions goes on when a session ends all others, see below. A session that has ended can no longer add or remove a way to sign in or set a password, even if its request is already running.
- *Going around the requirement of an organization.* The authorizer refuses every session of a member without two-step sign-in, at each request. Such a member cannot make new keys, and previews from before stop. Only owners change the requirement, only with a recent sign-in.
- *Leaks.* Keys of authenticator apps are encrypted like S3 secrets, recovery codes are stored as hashes. Both are shown once and are in no log or audit entry. An owner learns only whether a member uses it.
- *An administrator who resets someone.* The look-up by address and the reset are in the audit log, and the person sees the reset on their security page for 30 days. It hides only while two-step sign-in is on, so nobody can remove it by adding a method and removing it again.
- Every change of a method, a requirement and every reset is in the audit log. A sign-in names its second step there.

**Recovery links** ([ADR 0009](../adr/0009-sign-on.md#a-recovery-link-for-a-lost-way-in))

- *Guessing.* A token has 256 random bits. Checking and using a link are limited per client address. The hash is compared in constant time.
- *Learning something from the answer.* A link that is unknown, used, expired, replaced, revoked, of a disabled account, or stopped because of its creator or a provider, gets the same answer. The check of a link that works does not say whose it is.
- *Using a link twice.* The account is locked, and the link is used up in the same transaction that sets the password.
- *An old link.* It ends after 24 hours, with a new link, when it is revoked, and when the person changes the password. It does not work while the administrator who created it is disabled, and ends for good when that person stops being an administrator.
- *Links made with a stolen session of an administrator.* They end when that administrator changes the password or gets a new one with a recovery link. An administrator who only ends the other sessions, or has no password, keeps them open: the [guide](../self-hosting/single-node.md#lost-passkey-or-forgotten-password) has a command that deletes them.
- *A link from a session that has ended.* The age of the sign-in is checked before the body of the request is read, so a thief could hold the body back until the owner had ended the session, and still get a link. This was reproduced. Creating a link now locks the account of its creator and looks at the session again: `401`.
- *A link created at the same moment as that password change.* Known gap: it can keep working, because both times are those at which the transactions began. The link has to begin after the password change and still get the lock first, between two statements of that change. It also takes a stolen session with a sign-in from the last five minutes. The link still ends after 24 hours, and the command in the guide deletes it. This was found by reading the code and not reproduced.
- *Leaks.* The token is in the fragment of the address and in the body of requests, never in a path. The database has a hash and the first 16 characters. The token is in no log or audit entry, and a repeated request with the same `Idempotency-Key` does not return it.
- *An administrator who helps themselves.* Nobody creates a link for their own account: the server refuses it, and so does the database. Creating a link needs a sign-in from the last five minutes, and API keys cannot do it.
- *A link that comes back.* An administrator can cancel a link that cannot work now, so it does not work again when the account is enabled. A link of a former administrator is deleted with the right, so it does not come back with it.
- *A link that somebody else used.* An owner who still gets in with a provider can replace the password without knowing it, after a sign-in during the last hour, or the last five minutes if they are an administrator. This ends with the first sign-in with that password, or after 7 days, so a stolen session gains nothing on an account whose owner uses the password.
- *A provider that a thief connected.* Using a link disconnects no provider. The thief can still sign in with it, and can replace the new password until the owner has signed in with that password. So the guide tells the person to sign in right away and to look at the connected providers.
- *A thief who is still signed in.* Using a link ends every session, every running sign-in, and every passkey, app and recovery code.
- *Going around a provider.* An account that only a provider opens gets no link. A link that was created while the provider was off does not work while it is on. If the link was used before that, its password stays next to the provider.

**Invitations to the instance and administrators** ([ADR 0004](../adr/0004-tenancy-and-authz.md#invitations-to-the-instance-and-its-administrators))

- *Becoming an administrator with a link.* No invitation makes one. A new account from such a link has a personal workspace and nothing else. Only an administrator makes another one, on an account that exists, with a sign-in from the last five minutes and never with a key.
- *Becoming an administrator with a stolen session.* A copied cookie cannot sign in, so five minutes after the sign-in of its owner it can neither make an administrator nor create a recovery link for a second one. Nor can it add a passkey, a provider or a first password to the account of an administrator, which would open a fresh session. The sign-in providers of the instance and two-step sign-in have the same limit, because they lead to such a session too: the first when the owner connects a provider of the thief, the second when the thief knows the password.
- *Removing the administrators who could stop a thief.* Taking the right away needs the same fresh sign-in. Ending the sessions of an account needs the hour only, so another administrator can stop a thief at once.
- *Guessing.* A token has 256 random bits. Checking and using a link are limited per client address.
- *Learning something from the answer.* A link that is unknown, used, expired, replaced, deleted, for an address that has an account, or from someone who is no administrator any more, gets the same answer.
- *Using a link twice, or while it ends.* The link and the administrator who sent it are locked in the transaction that creates the account. Deleting it, replacing it and taking the right away wait for that, or come first.
- *Leaks.* The token is in the fragment of the address and in the body of requests, never in a path. The database has only a hash. The token is in no list, log or audit entry, and a repeated request with the same `Idempotency-Key` does not return it.
- *Finding out who has an account.* An administrator learns it from `409 account_exists`. That writes `account.look_up`, like the search on People, and an administrator can send 10 invitations a minute.
- *An instance without an administrator.* Nobody takes the right away from themselves, and the last administrator with an enabled account stays, also when two remove each other at the same moment. The server does not check whether that person can still sign in.
- *Links that wait for the right to come back.* Taking the right away deletes the open invitations and recovery links of that person in the same transaction. Only a change by hand in the database leaves them.
- *A former administrator with a request that is already running.* Changing the right, inviting and creating a recovery link look at the right again after they have the lock. Changing the right and creating a recovery link also look at the session again.
- *A disabled administrator.* The right can be taken away while the account is disabled, so it is not there when somebody enables the account.

**Stolen sessions** ([ADR 0009](../adr/0009-sign-on.md#ending-a-stolen-session))

- *Keeping the owner out.* An old stolen session can end the sessions of the owner in a loop. A sign-in with `end_other_sessions` ends it in the transaction that opens the new session, so the loop cannot get between the two. This works for a password, a passkey, a provider and the connect step.
- *Stopping the sign-in of the owner before the second step.* The loop cannot stop a sign-in that began with this choice. A new password, a reset and an administrator can.
- *Signing the owner out with half a sign-in.* The choice counts only after the second step. A wrong password, a wrong code and a disabled account end nothing.
- *Two such sign-ins at the same moment.* They take turns, and one session is left.
- *An owner who cannot sign in at the moment.* An administrator ends every session of the person and every sign-in that waits for its second step. This needs a sign-in from the last hour, is refused for the own account and is in the audit log with the name of the administrator. The person sees it for 30 days.

**Proof:** `httpapi`: `TestCredentialGuessingIsSlowedDown`, `TestCrossSiteRequestsAreRefused`, `TestSecureCookieOnHTTPS`, `TestPasswordChangeEndsOtherSessions`, `TestExpiredAndDisabledAccountsAreSignedOut`, `TestAdministrationNeedsARecentSignIn`, `TestASignInChecksTheAccountAgain`, `TestDisabledAccountIsToldOnlyAfterTheRightPassword`, `TestAPIKeyLifecycle`, `TestFirstAccountNeedsSetupToken`, `TestSharePassword`, `TestSharePasswordCannotBeGuessed`, `TestSharePasswordNeedsHTTPS`, `TestPasswordChangeStopsADownloadThatIsStarting`, `TestShareXUploads`, `TestS3KeyLifecycle`, `TestAttachedCredentialsStaySecret`. `platform/sealing`: the tests of the package. `identity/password`: `TestVerifyWithoutStoredHash`. `platform/config`: `TestSecretsNeverPrint`. `signing`: `TestUnlockToken`.

For providers, `identity/openid`: `TestForgedIDTokensAreRefused`, `TestClaimsAreSpelledExactly`, `TestOnlyTrueMeansVerified`, `TestWhenThePersonSignedInAtTheProvider`, `TestOnlyPublishedSignaturesCount`, `TestAlgorithmsNobodyMayUse`, `TestAnIDTokenWorksForItsOwnSignInOnly`, `TestACodeWorksInItsOwnSignInOnly`, `TestAnswersNameTheirProvider`, `TestKeysAreCachedAndRotate`, `TestDiscoveryIsStrict`, `TestGoogle`. `httpapi`: `TestSignInBelongsToTheBrowserThatBeganIt`, `TestCallbackWorksOnce`, `TestANewSignInEndsTheOldOne`, `TestSignInsExpire`, `TestAnswersOfAnotherProvider`, `TestAnUnverifiedEmailOpensNothing`, `TestAVerifiedEmailNeverTakesAnAccount`, `TestConnectingWhileSignedIn`, `TestConnectionsNeedARecentSession`, `TestTheLastWayToSignInStays`, `TestDisabledAccountAtAProvider`, `TestProviderSecretsStayInside`, `TestProviderSignInIsLimited`, `TestTurningAProviderOff`, `TestAProviderTurnedOffDuringASignIn`, `TestTheConnectStepWhileAProviderCloses`, `TestDisconnectingEndsSignInsThatRun`, `TestSigningInAndDisconnectingDoNotBlockEachOther`, `TestDisconnectingFromAProviderThatIsRemoved`, `TestSignInsAndDisconnectsAtTheSameMoment`, `TestDisconnectingBothProvidersAtOnce`, `TestAnAdministratorCannotCloseBothWaysIn`, `TestTurningAProviderOffStopsItsSignIns`, `TestASignInWaitsForItsProviderFirst`, `TestStartingASignInWhileItsProviderIsRemoved`, `TestNullCharactersFromAProvider`, `TestTheLogSaysWhyAVerifiedAddressWasRefused`, `TestAnAccountFromASilentSignIn`, `TestAnEndedSessionConnectsNoProvider`, `TestConnectedAccountsDoNotNeedAVerifiedAddress`, `TestRegisteringReplacesTheSession`, `TestARecentSignInAtAProvider`, `TestLookAlikeAddresses`, `TestProvidersThatAreOffStayInTheList`, `TestClientSecretsSurviveANewServerKey`, `TestSignInWithDex`. `platform/validate`: `TestEmail`, `TestUUID`.

For two-step sign-in, `httpapi`: `TestTwoStepSignIn`, `TestTheSecondStepCannotBeSkipped`, `TestProvidersAskForTheSecondStep`, `TestASecondStepIsNoRecentSignIn`, `TestInvitationsSurviveTheSecondStep`, `TestADisabledAccountIsToldOnlyAfterTheSecondStep`, `TestAuthenticatorAppSetup`, `TestAuthenticatorCodesWorkOnce`, `TestAuthenticatorCodesCannotBeGuessed`, `TestTheOwnerLearnsAboutWrongCodes`, `TestEveryStepIsLimited`, `TestRecoveryCodesWorkOnce`, `TestTurningItOnEndsOtherSessions`, `TestRemovingAMethodEndsItsSessions`, `TestMethodsNeedARecentSignIn`, `TestAuthenticatorAppsSurviveANewSecretKey`, `TestSignInsCannotOvertakeAChange`, `TestASignInWaitsForTheSetup`, `TestAnEndedSessionChangesNoMethod`, `TestAnEndedSessionSetsNoPassword`, `TestASessionThatIsEndingSavesNoPasskey`, `TestEndingASessionThatConfirmsAnApp`, `TestTurningAProviderOffWhileASessionConfirmsAnApp`, `TestTurningAProviderOffWhileASessionAddsItsFirstMethod`, `TestConnectingAProviderTwiceAtTheSameMoment`, `TestSeveralAccountsAreLockedInOneOrder`, `TestEndingAllOtherSessions`, `TestEndingAllOtherSessionsStopsHalfASignIn`, `TestTheCleanupSkipsSessionsInUse`, `TestASecondStepWhileThingsChange`, `TestHalfASignInEndsWithItsProvider`, `TestPasskeySignIn`, `TestPasskeysOfAnotherOriginAreRefused`, `TestPasskeyRegistrationIsChecked`, `TestPasskeyChallengesWorkOnce`, `TestACopiedPasskeyIsRefused`, `TestAPasskeyAndItsCopyAtTheSameMoment`, `TestThePasskeyOfAnotherAccountIsNoSecondStep`, `TestPasskeysNeedASecureAddress`, `TestADisabledAccountCannotUseItsPasskey`, `TestTheOnlyWayInCannotBeRemoved`, `TestPasskeysOfAnOldHostNameAreNoWayIn`, `TestRequiringTwoStepSignIn`, `TestTheLastPasskeyStaysWhileItIsRequired`, `TestAMemberWhoIsShutOutCanLeave`, `TestOnlyOwnersRequireTwoStepSignIn`, `TestTheRequirementNeedsARecentSignIn`, `TestTheRequirementHasNoWayAround`, `TestMembersShowOnlyWhetherItIsOn`, `TestAnAdministratorResetsTwoStepSignIn`, `TestTheNoticeOfAResetHidesWhileTwoStepSignInIsOn`, `TestNoticesArePendingUntilTheyAreSeen`, `TestOnlyNoticesThatWereDrawnAreSeen`. `identity/twostep`: `TestCodesOfOnePeriodBeforeAndAfter`.

For recovery links, `httpapi`: `TestARecoveryLinkForALostPasskey`, `TestARecoveryLinkForAForgottenPassword`, `TestRecoveryLinksThatDoNotWork`, `TestRecoveryLinksEndWithThePasswordOfTheirCreator`, `TestWhoGetsARecoveryLink`, `TestRecoveryLinksStaySecret`, `TestOneRecoveryLinkAtTheSameMoment`, `TestTwoRecoveryLinksAtTheSameMoment`, `TestARecoveryLinkThatEndsWhileItIsUsed`, `TestAdministratorsRecoverEachOtherAtTheSameMoment`, `TestARecoveryLinkOfASessionThatEnds`, `TestTheCleanupRemovesOldRecoveryLinks`, `TestReplacingThePasswordOfARecoveryLink`, `TestEveryStepIsLimited`, `TestAdministrationNeedsARecentSignIn`.

For invitations to the instance and administrators, `httpapi`: `TestInvitingAPersonToTheInstance`, `TestWhoInvitesToTheInstance`, `TestInstanceInvitationsThatDoNotWork`, `TestInvitingAnAddressThatHasAnAccount`, `TestTheListOfInstanceInvitations`, `TestInstanceInvitationsStaySecret`, `TestInvitingIsLimitedForEachAdministrator`, `TestAnInstanceInvitationAndAProvider`, `TestAnInstanceInvitationWhileRegistrationIsOpen`, `TestUsingAnInstanceInvitationAtTheSameMoment`, `TestTheCleanupRemovesOldInstanceInvitations`, `TestMakingAnInstanceAdministrator`, `TestAFormerAdministratorLeavesNoLink`, `TestWhoCannotBeMadeAnAdministrator`, `TestAdministratorsRemoveEachOtherAtTheSameMoment`, `TestAdministrationNeedsARecentSignIn`, `TestAStolenSessionMakesNoAdministrator`, `TestAStolenSessionOfAnAdministratorAddsNoWayIn`, `TestAStolenSessionOfAnAdministratorKeepsTheSecondStep`, `TestAStolenSessionChangesNoSignInProvider`, `TestAProviderThatDoesNotAskAgain`, `TestAProviderThatDoesNotAskEveryoneElseAgain`.

For stolen sessions, `httpapi`: `TestAStolenSessionCannotKeepTheOwnerOut` runs the loop against every way in, `TestAStolenSessionWaitsBehindTheSignIn`, `TestASignInEndsAllOtherSessions`, `TestTheChoiceToEndOtherSessionsNeedsACompleteSignIn`, `TestTwoSignInsThatEndEachOther`, `TestEveryWayInEndsOthersOneAtATime`, `TestTwoAccountsThatSwapBrowsers`, `TestWhatStopsHalfASignInThatEndsOtherSessions`, `TestAnAdministratorEndsTheSessionsOfAPerson`, `TestWhoEndsTheSessionsOfAPerson`, `TestAnAdministratorEndsASessionThatEndsOthers`, `TestAdministrationNeedsARecentSignIn`.

For known devices, `httpapi`: `TestGuessesFromManyAddressesDoNotKeepAKnownDeviceOut` signs in while 30 addresses send wrong passwords, `TestADeviceIsKnownForItsAccountOnly`, `TestACopiedDeviceCookieIsLockedAlone`, `TestAKnownDeviceDoesNotShareTheLimitOfItsAddress`, `TestKnownDevicesOfOneAddressAreLimitedTogether`, `TestOneAddressCannotTryManyAccounts`, `TestSigningInAgainAndAgainIsLimitedOnAKnownDevice`, `TestEverySignInMakesTheDeviceKnown`, `TestANewPasswordForgetsOtherDevices`, `TestEndingSessionsKeepsDevicesKnown`, `TestTheSecondStepIsLimitedForEachSignIn`, `TestAStolenSessionCannotGuessThePassword`. `signing`: `TestDeviceToken`. `ratelimit`: `TestLongKeysDoNotStayInMemory`.

**Gaps:** **an instance administrator can enter an account with a recovery link**, also the account of another administrator. The audit log has it, and the owner of the account notices that the password and the sessions stopped working. Whoever gets the link before the person does can take the account, so it has to be handed over on a safe way. The person learns about a link when it was used, not when it was created. If somebody else signed in with the new password before the owner replaced it, the owner needs another link. Someone with both the database and `PARCEL_SECRET_KEY` can read S3 secrets, the credentials of attached buckets, the client secrets of providers and the keys of authenticator apps. A code of an authenticator app can still be caught by a fake page that passes it on at once; only passkeys prevent that. A passkey that is copied between devices by Apple, Google or a password manager is as safe as that account. API keys and S3 keys of a member keep working when an organization requires two-step sign-in and the member does not use it. Someone who knows a password can make the authenticator app of its owner wait, so the owner needs a recovery code or a passkey. Whoever controls a provider can sign in to every account that is connected to it. Parcel does not learn when a provider disables a person: their session lives until it ends by itself. A provider that keeps people signed in and has never sent `auth_time` gives a "recent sign-in" without asking for a password. Where registration is open, it reveals that an email address already has an account, and someone can occupy an address that is not theirs. A session cookie stolen within an hour of the sign-in opens the instance scope for reading and for most decisions. On the account of somebody who is no administrator, it can also replace the authenticator app, connect a provider of the thief, set the first password if there is none, or add a passkey. For an administrator, all of that ends five minutes after the sign-in. If that person becomes an administrator later, the thief still has that way in. **An old stolen session can still sign the owner out until they sign in with the choice to end other sessions**, or until an administrator ends the sessions. The web app offers both. A stolen session of an administrator can end the sessions of other people for an hour after its sign-in, or until its owner signs in with that choice. **Someone who knows the email address of an owner can still keep them from signing in with the password in a new browser.** Wrong passwords from many addresses use up the 10 tries a minute of the account, and the right one then gets `429`. A browser that signed in to this account during the last year is not affected, unless another account signed in there since. A browser that signed in before the update to this version is known only after its next sign-in. Passkeys and providers do not use this limit, and a recovery link makes the browser that uses it a known device. Someone who copied the device cookie of a browser can use up its tries, and gets 10 guesses an hour with it until the password changes. Someone with several valid cookies of one account can use up the 30 tries a minute that its known devices share, and a flood then keeps the owner out there too. Such cookies need complete sign-ins, for example with a passkey or a provider that a thief added, and a new password does not stop those. Limits are kept in memory, so a restart gives everyone new tries. **Ending sessions takes nothing back that a thief added with one**, such as a passkey, a provider, an API key, or an open recovery link made with the session of an administrator. **A stolen session of an administrator can make the thief an administrator for good during the first five minutes after its sign-in**, also when the owner signs in again in a browser that the thief can read: it makes another account an administrator, and can invite that account first. It can also put a sign-in provider of the thief into the instance, change the two-step sign-in of the owner, or add a way to sign in. **The five minutes are counted with two clocks**, that of the database and that of the server: a database on another machine that is ahead makes them longer. With that account, the thief can then take the right away from every other administrator, also from the owner of the session, and only the operator gets it back, in the database. A new password ends neither that right nor an open invitation; taking the right away from the owner of the session ends the invitations. The log has `account.instance_admin_grant`, `account.instance_admin_revoke`, `instance_invitation.create` and the events of `identity_provider.` with the name of the owner, and the [guide](../self-hosting/single-node.md#invite-people-and-make-administrators) says what to look at. Nobody is told about a new administrator. Parcel does not check that an invited email address belongs to the person who uses the link. **A provider or a passkey that a thief added still signs in after the owner changes the password**: the owner has to remove it. Someone who floods a share link with wrong passwords from many addresses can lock out people who know the password, until the flood ends. Passwords are not checked against lists of leaked passwords. The server does not redirect HTTP to HTTPS or send `Strict-Transport-Security`; the reverse proxy must.

### 4. Cache poisoning

An attacker makes the edge store a harmful or wrong response and serve it to others.

**Required before the edge ships** ([ADR 0003](../adr/0003-edge-architecture.md))

- The cache key contains organization, zone, generation, path and every request value that may change the response.
- Request headers outside the key are removed before the origin sees them. A `Vary` on any other header prevents storing.
- Only complete responses to `GET` are stored.

**Tests that must exist:** two requests that differ only in a header outside the key get the same response and the origin never sees that header; a response with `Vary: X-Custom`, `Set-Cookie`, `private` or `no-store` is not stored; a truncated origin response is not stored; a fuzz test finds no two different field lists with the same key.

### 5. Private content leakage

A private file ends up in a shared cache, a referrer header, a log or on another page.

**Controls**

- Signed responses and share links carry `Cache-Control: private, no-store`. Downloads through the API are `private, no-cache`.
- Private files without a signature answer `404`.
- Every answer of the S3 endpoint tells CDNs not to store it. Presigned `GET` answers are `private, no-store` and always a download, with a sandbox policy.
- `Referrer-Policy: no-referrer` is sent with every page, file and API answer. The report page alone uses `same-origin`, because browsers otherwise hide the origin of its form.
- Request logs and traces contain the route pattern, not the path or query, so file names, link signatures and the addresses of share links stay out.
- A share link with a password gives chat services nothing, and a link with a download limit gives them no picture. All share pages ask search engines not to list them.
- The content host never sees the session cookie. Its own cookies work only for previews, together with a preview URL, and for share links whose password was given.
- A browser gets the same page, byte for byte, for a file that is missing, private, under review, quarantined or owned by a suspended organization.
- A browser gets one other page, also the same byte for byte, for a signed URL whose signature is expired or wrong, or that the sharing settings, a link with a password or the end of its key stopped. The reason is only in the problem document for programs. Which rule stopped a link is told only for a valid signature.
- Cloudflare is told to store public files and to ask again for each request. Signed links and previews never carry that header.
- A preview URL works for 15 minutes, and only with the cookie of the session that asked. Every request checks that the session exists and that the user may still read the bucket. A copied URL answers `403` without looking up the file.
- The token for that cookie travels in request and response bodies, never in a URL. Only the app origin can hand it in.

**Proof:** `httpapi`: `TestSignedDownloads`, `TestPublicContentIsIsolatedFromTheApp`, `TestPreviews`, `TestPreviewsBelongToOneSession`, `TestPreviewSessionStartsOnlyFromTheApp`, `TestErrorsDoNotLeakInternals`, `TestBrowsersGetAPageInPlaceOfAProblem`, `TestAStoppedSignedURLGivesNoReason`, `TestCloudflareKeepsPublicFilesUnderReview`. `app`: `TestRunServesObservesAndStops` sends a signed link and searches the exported traces for its signature and file name.

**Tests that must exist for the edge:** a private zone never answers from cache without a valid signature; two organizations with the same path never share an entry; a revoked zone key stops working within the configured time.

**Remaining risk:** previews write no audit event, like other reads. Someone who copies both a preview URL and the preview token or cookie from a member's browser can use them for up to 15 minutes, or until the member signs out. A browser can replay a picture or video from its own memory after sign-out. Making a bucket private again does not remove copies other caches already hold.

### 6. Host header injection

A forged `Host` or `X-Forwarded-*` header produces links to an attacker's site or reaches the wrong part of Parcel.

**Controls**

- Only hosts from the configuration are answered, everything else gets `421`. Health checks are the exception and return a fixed text.
- Links are built from `PARCEL_PUBLIC_URL` and `PARCEL_CONTENT_URL`, never from the request. This includes share links and the address in a ShareX file.
- `X-Forwarded-For` counts only when the connection comes from a proxy in `PARCEL_TRUSTED_PROXIES`. `X-Forwarded-Host` is ignored.

**Proof:** `httpapi`: `TestUnknownHostsAreRefused`, `TestForwardedAddressIsOnlyTrustedFromProxies`, `TestWebAppIsServedOnTheAppOriginOnly`.

### 7. Server-side request forgery

A tenant makes Parcel call an internal address, such as a cloud metadata service. Attached buckets are the first feature where a tenant chooses the address. Pull zones, registry proxies and webhooks will follow. An instance administrator chooses the address of a [sign-in provider](../adr/0009-sign-on.md), and its discovery document names more of them.

**Controls**

- One client, `platform/egress`, opens connections to addresses from tenants. It checks the address at the moment of each connection, after DNS, so a name that changes its address in between gains nothing. It refuses private, loopback, link-local, multicast, documentation and other special ranges, IPv4 inside IPv6, and the metadata addresses of the large clouds.
- Redirects are never followed. Proxies from the environment are ignored.
- Endpoints must be `https` origins without path, query or credentials. The certificate is checked.
- Only endpoints that the operator lists in `PARCEL_ATTACH_TRUSTED_ENDPOINTS` can be used. This is the default. `PARCEL_ATTACH_ENDPOINTS=public` also opens public addresses with HTTPS. A private address or plain HTTP always needs an entry in the list, and no API can add one. This applies to every request, also to buckets attached earlier.
- The list is part of the server configuration. At each start, Parcel compares it with the last one it recorded and writes a change to the [audit log of the instance](#audit-log): time, revision, old and new endpoints. The actor is the system, because Parcel cannot know who edited the configuration. An endpoint with a user name or password in it is refused at start and not printed.
- One attached bucket cannot send Parcel elsewhere: a request to another host than the endpoint, or its own bucket name below it, is refused before it is sent.
- Limits: connection and answer time, one minute without data, 64 KiB of headers, 20 minutes for a comparison, 10 attempts per minute and organization, four connection tests at a time on the instance. An answer may be as large as the request needs: 64 KiB, plus 4 KiB for each key asked for. A page with more files than asked for is refused.
- The tenant gets the same answer, `endpoint_unavailable`, for every endpoint that Parcel does not use or that does not answer like S3. The cause, such as `private_address`, is only in the log of the server. Connection tests and refused attempts are in the audit log of the organization, with the general reason.
- Sign-in providers use the same client. A private address or plain HTTP needs an entry in `PARCEL_OIDC_PRIVATE_ORIGINS`, and plain HTTP works on loopback only. This holds for the issuer and for every address in its discovery document. An answer may have 1 MiB and take 15 seconds.

**Proof:** `platform/egress`: `TestPublic` (addresses in every notation), `TestConnectionsToInternalAddressesAreRefused` (also through names, with redirects), `TestANameThatMovesToAnInternalAddressIsRefused` (IPv4 and IPv6), `TestBoundedClientTrustsListedOriginsOnly`, `TestNoOtherCodeOpensConnections`. `identity/openid`: `TestPrivateAddressesNeedTheOperator`. `attached`: `TestRequestsStayAtTheEndpoint`, `TestAListingIsNoLargerThanItsRequest`. `httpapi`: `TestAttachRefusesInternalEndpoints`, `TestConnectionTestStoresNothing`, `TestRedirectsOfAttachedStorageAreNotFollowed`, `TestAListingIsBoundedByWhatWasAsked`, `TestOnlyAFewConnectionTestsRunAtOnce`, `TestChangesOfTheTrustedEndpointsAreRecorded`, `TestUntrustedAttachmentIsForMembersOnly`, `TestStorageThatMisbehavesIsRefused`.

**Remaining risk:** with `PARCEL_ATTACH_ENDPOINTS=public`, the time until an answer can tell a member who may create buckets whether a name exists in the DNS of the server, or whether a public address responds, with 10 attempts per minute and organization. By default, Parcel refuses before it looks up a name. An address that the operator lists as trusted can be reached by every member who may create buckets, but only with S3 requests signed with their own credentials. If your network blocks outgoing traffic, use its firewall as well.

**Required before pull zones, registry proxies and webhooks ship:** they use the same client, and their own hostile answers are tested.

### 8. Path traversal

A crafted name reads or writes outside the storage area.

**Controls**

- An object key is a value in PostgreSQL. The file name on disk is random and made by Parcel.
- Keys with `.` or `..` segments, a leading slash or control characters are refused. New keys with invisible formatting characters are refused too.
- The filesystem driver opens files through `os.Root`, which refuses paths and symbolic links that leave the directory.
- The web app is served from files inside the binary.

**Proof:** `httpapi`: `TestObjectKeysCannotLeaveTheBucket`. `storage/filesystem`: `TestSymlinkCannotEscapeRoot`, `TestConformance`. `webapp`: `TestFilesAndFallback`.

**Tests that must exist for registries:** names and versions with `..`, encoded slashes and Unicode look-alikes for each format; archives are never unpacked to disk paths taken from the archive.

### 9. Malicious uploads

Someone uploads HTML or SVG with a script, or a file that pretends to be another type.

**Controls** ([ADR 0005](../adr/0005-untrusted-content-origin.md))

- Uploaded files are served from their own origin, with a `sandbox` content security policy and `nosniff`. Share links use the same function and the same headers.
- The page of a share link allows no script. Text is escaped, up to 256 KiB, and HTML is never rendered. Titles and descriptions from the sender are escaped too. New file names with invisible formatting characters are refused. Where Parcel shows an older name, a title or a description, it replaces the characters that reverse the direction of text, so a name cannot hide its real ending.
- Only images, audio, video, plain text and PDF are displayed. The rest downloads.
- Without a separate origin everything downloads and previews are refused.
- The web app has a content security policy with a new nonce for each page load and allows no inline scripts without it.

**Proof:** `httpapi`: `TestPublicContentIsIsolatedFromTheApp`, `TestSharedOriginNeverRendersUploads`, `TestPreviews`, `TestSharedFilesAreInert`, `TestSharesOnOneOriginAreDownloads`, `TestNamesCannotHideTheirEnding`, `TestNewNamesHaveNoInvisibleCharacters`. `webapp`: `TestPageGetsAFreshNonce`, `TestContentOriginInPolicy`, `TestMissingBuildAndMissingNonce`. Checked by hand in Chromium and Firefox on 2026-12-27: a script inside an SVG did not run. The same in Chromium for an SVG file behind a share link; an HTML file became a download.

**Gap:** without a configured scanner, Parcel does not look for malware, and a scanner misses things. A public bucket can host a harmful file, so use a content domain you can afford to have blocked. [Section 20](#20-illegal-and-harmful-content) has the details.

### 10. Registry compromise

A package is replaced, or a stolen token publishes a bad version.

**Required before the first registry ships**

- A published version cannot be changed. Deleting it does not free the version number.
- Publishing needs its own scope that is separate from reading, and a key can be limited to one repository.
- Digests are calculated by Parcel and compared with what the client sent.
- An OCI blob is readable only through a repository that references it, and an upload session belongs to one repository.
- Every publish, tag change and deletion is in the audit log with the key that did it.

**Tests that must exist, for each format, with the real client:** publishing the same version twice fails; a read key cannot publish; a wrong digest is refused; a blob digest from another repository answers `404`; an upload ID from another repository answers `404`.

### 11. Dependency confusion

A build asks for an internal package and gets a public one with the same name.

**Required before proxy or group repositories ship**

- A hosted repository never asks an upstream.
- In a group, hosted repositories win. A name that exists in a hosted repository is never looked up elsewhere, even when upstream has a higher version.
- Namespaces such as `@acme/*` can be reserved so that upstreams are never asked for them.
- A package keeps the source it first came from. A change needs approval.

**Tests that must exist:** a public package with the same name and a higher version is never served; a reserved name produces no upstream request; an upstream failure does not change which source wins.

### 12. Update tampering

A user installs a changed update, or an old version with known holes.

**Required before release channels ship**

- Release assets cannot change after publishing. A bad release is withdrawn, not edited.
- The private signing key of an application stays with its publisher. Parcel checks signatures against the public key registered for the project and refuses an asset that does not match.
- Moving a channel to an older version needs its own permission and a reason in the audit log.
- Manifests are generated from the database, never uploaded.

**Tests that must exist:** the Tauri and Electron updaters accept a good update and refuse one changed byte, a wrong key and a swapped signature; changing a published asset fails; a channel does not go backwards without the extra permission.

### 13. Denial of service

Someone uses up processor time, memory or connections.

**Controls**

- Limits per client address, where one IPv6 `/64` counts as one client.
- Only a few password hashes run at the same time; others wait.
- Time limits for headers, bodies and responses, and size limits for headers and JSON.
- Uploads are streamed. Memory use does not grow with the file size.
- Page sizes are capped.

**Proof:** `httpapi`: `TestGeneralRateLimit`, `TestCredentialGuessingIsSlowedDown`, `TestUploadLimit`. `platform/ratelimit`: `TestLimiter`, `TestClientKeyGroupsIPv6Networks`. `identity/password`: `TestHashingWaitsForASlot`.

**Gaps:** no load test has run. Limits are per process. There is no limit on simultaneous transfers for one client, and no protection against floods from many addresses; that needs the network in front of Parcel.

### 14. Storage exhaustion

Someone fills the disk or produces a large bill.

**Controls**

- Buckets, projects and organizations can each have a quota for bytes and one for files. All are checked under a lock, the smallest one counts, and room for unfinished uploads counts too ([ADR 0011](../adr/0011-organization-quotas.md)). Empty files and unfinished multipart uploads count as files. An upload can have one part below 5 MiB, so tiny parts cannot put thousands of files on the disk that count as one.
- **Deleted and replaced files count until they are gone from the disk**, and files that moderation keeps count until the operator decides the case. A file that someone is still downloading is not gone: it stays and counts. It is cut off after the time that a line with 64 KiB in a second needs, and within an hour of its deletion. So neither fast copies nor deleting and uploading again can fill the disk past the quota, also not with slow downloads that are kept open. Each bucket keeps the sum of these files, so the check of a quota takes as long with 200,000 of them as with none. With S3 storage, a download asks for the file in short ranges and ends within a minute after the file is gone.
- Only the operator decides what an organization can store: with defaults for all organizations and for personal workspaces, and with a quota for a single one. Members can only set lower limits inside, which needs `quota:manage`. More buckets or projects give no more room.
- **Registration stays closed until both default quotas are set**, also with `PARCEL_REGISTRATION=open`. The server starts anyway, and says why in the log and to the administrator.
- One person can create five organizations. All that still exist count, whoever owns them now. The operator can change the number for all or for one person. Requests at the same moment cannot pass it.
- Each change of a limit and each quota that is nearly used up is in the audit log.
- Unfinished multipart uploads end after seven days. Files of failed uploads and replaced objects are deleted by a worker. Temporary files of a crash are deleted when the server starts.
- A full disk gives a clear error, and the existing object stays intact.
- Uploads through the S3 endpoint and server-side copies take the same path, with the same quotas.
- An upload in one request reserves its announced length before a byte is stored, where a quota applies. Without a length it reserves room while the bytes arrive. Many uploads at once cannot use the same room. An upload that held room is saved only if it still holds it. A replacement needs room for the whole new file.
- **The room belongs to the request that sends the bytes.** Aborting or completing its multipart upload, or deleting the file it replaces or the bucket, does not free it while bytes can still arrive.
- **An upload cannot hold room by sending almost nothing.** It ends if less than 1 MiB arrives in 5 minutes and that is not the rest of it, if nothing arrives for a minute, after 24 hours, or when its key or session stops working. One signed URL can hold room for 3 uploads at a time.
- Members with `quota:manage` see the uploads that hold room and can end them. The operator can end all of an organization and sees only numbers. Both are in the audit log.
- Notices about a quota count stored files only, so a signed URL cannot write them into the log without storing anything.
- The space of a part is reserved with its announced length before a byte is stored. **A part is accepted or refused before it goes to the storage**, so refused and ended parts are never there, also with S3, which cannot delete a single part. From then on it counts until its upload ends, even if it could not be saved. Two requests cannot store the same part at once, and no part is stored while its upload is being completed, however long the storage takes. For that, the server needs a free database connection within 10 minutes. Parts that the client leaves out are overwritten with a single byte first, because MinIO keeps them inside the finished object. A sender who leaves cannot stop the storage half way: the request to it goes on for up to 10 minutes, and its room is held until it has ended. A replaced part is deleted only after the new one is accepted.
- When an upload ends, its parts go too, also when the server stops in between or a part arrives late. The removal is queued in the transaction that ends the upload.
- An attached bucket stores rows only, at most 1,000,000. One bucket of an organization is compared at a time, also with several servers and after new credentials, and each comparison gives way after a minute. Four comparisons run at once and none waits for another. The organization that was served least recently comes first.

**Proof:** `httpapi`: `TestQuotaHoldsUnderConcurrency`, `TestMultipartQuotaAbortAndExpiry`, `TestInterruptedUploadLeavesNothing`, `TestReplacedContentIsRemovedLater`, `TestPartsAreReservedBeforeTheyAreStored`, `TestParallelPartsStayWithinTheQuota`, `TestAnOrganizationQuotaHoldsAcrossBuckets`, `TestUploadsUnderWayHoldTheirRoom`, `TestReplacingAFileNeedsRoomForBoth`, `TestFailedUploadsGiveTheirRoomBack`, `TestLocksOfQuotasDoNotBlockEachOther`, `TestEmptyFilesDoNotGetAroundTheQuota`, `TestUploadsUnderWayCountAsFiles`, `TestEachQuotaStopsWhatNeedsMore`, `TestNobodyInAnOrganizationGetsAboveTheInstanceLimit`, `TestOnlyQuotaManagersSetQuotas`, `TestOnlyTheOperatorSetsTheQuotaOfAnOrganization`, `TestRegistrationStaysClosedWithoutLimits`, `TestOrganizationsFollowTheDefaultsOfTheInstance`, `TestAPersonCreatesAsManyOrganizationsAsTheLimit`, `TestSimultaneousOrganizationsDoNotPassTheLimit`, `TestOnlyTheOperatorChangesTheOrganizationLimitOfAPerson`, `TestAHelperAccountDoesNotFreeAPlace`, `TestArrivingBytesBelongToTheirRequest`, `TestRoomInADeletedBucketComesBackAfterACrash`, `TestDeletedFilesCountUntilTheyAreGone`, `TestDeletedFilesCountWhileSomeoneDownloadsThem`, `TestADownloadKeepsItsTimeAfterALateCleanup`, `TestLargeDeletedFilesWaitAnHourAtMost`, `TestSumsOfDeletedFilesMatchTheirRows`, `TestSumsOfDeletedFilesHoldUnderLoad`, `TestAFileCountsOnceWhenItsReservationEndsBeforeItsUpload`, `TestQuotasDoNotReadTheRowsOfDeletedFiles`, `TestTheCleanupLocksTheBucketBeforeItsFiles`, `TestAWrongSumOnlyStopsTheCleanupOfItsBucket`, `TestABusyBucketDoesNotStopTheCleanupOfOthers`, `TestTheLogTellsACutDownloadFromADamagedFile`, `TestADeletedFileOnS3StorageEndsItsDownloads`, `TestAVisitorCannotStopAnOwnerFromPublishing`, `TestAQuotaSetDuringAReplacementCountsBothFiles`, `TestAStoredFileCountsWhenItsUploadCannotBeSettled`, `TestReportedFilesCountUntilTheOperatorDecides`, `TestFilesOfDecidedCasesCountWhileSomeoneReadsThem`, `TestAnUploadHasOnePartBelowFiveMebibytes`, `TestASecondSmallPartIsRefusedBeforeItArrives`, `TestOnlyOneOfTwoSmallPartsIsStored`, `TestTemporaryFilesOfACrashGoWithoutHarmToUploads`, `TestOnlySavedFilesGiveNotice`, `TestAnUploadThatOnlyHoldsRoomEnds`, `TestOnlyAClientThatLeavesIsLoggedAsGone`, `TestASlowSenderDoesNotWaitForTheAnswer`, `TestAnUploadEndsWithItsLease`, `TestAnUploadEndsWithTheAccessOfItsSender`, `TestOneLinkHoldsRoomForThreeUploads`, `TestOwnersSeeAndEndRunningUploads`, `TestRunningUploadsNameOnlyWhatTheCallerReads`, `TestTheOperatorEndsRunningUploadsWithoutNames`, `TestAnUploadIsSavedOnlyIfItStillHoldsItsRoom`, `TestPartsOnS3StorageCountUntilTheirUploadEnds`, `TestAnUploadCountsWhenTheAnswerOfTheStorageIsLost`, `TestLatePartsDoNotOutliveTheirUpload`, `TestAnUploadTakesNoPartsWhileItCompletes`, `TestASlowCompletionKeepsPartsAway`, `TestALeaseIsRenewedAsSoonAsTheDatabaseAnswers`, `TestEachCompletionRenewsItsOwnLease`, `TestARefusedCompletionWaitsForItsLastRenewal`, `TestRenewingEndsWithTheUpload`, `TestRenewingGoesOnWhenTheSenderLeaves`, `TestAPanicOfTheStorageEndsTheRenewing`, `TestAFinishedFileHidesNoParts`, `TestTheStorageFinishesWhatASenderLeaves`, `TestAFileThatOutlivesItsUploadIsDeleted`, `TestAFileIsKeptWhenItsUploadExpiresWhileItIsSaved`, `TestAFileIsKeptWhenTheCheckOfItsUploadFails`, `TestAPartOfASenderWhoLeftIsDeletedOnceTheDatabaseAnswers`, `TestACrashWhileCompletingLeavesNoParts`, `TestAReplacementDuringTheCleanupIsCleanedUpToo`. `attached`: `TestClaimsOfOneOrganizationDoNotOverlap`, `TestLongSyncsTakeTurns`, `TestASlowBucketDoesNotStopTheOthers`, `TestOrganizationsTakeTurns`, `TestAReplacedSyncKeepsItsTurn`. `storage/s3`: `TestPartsThatAreLeftOutLoseTheirContent`, `TestARequestOutlivesItsSenderByTenMinutes`, `TestADownloadEndsWithItsObject`, `TestASlowDownloadHoldsNoRequestOpen`, `TestStorageWithoutConditionsDoesNotMixObjects`. `storage/filesystem`: `TestAFileIsDeletedOnceNobodyReadsIt`, `TestOpeningWaitsForADeletion`, `TestFailedWritesLeaveNoTempFiles`, `TestALatePartIsRefused`, `TestARepeatedCompletionRemovesTheParts`, `TestAnInterruptedRemovalIsFinishedLater`.

**Gaps:** without open registration, organizations have no quota unless the operator sets one. **A quota limits an organization and not a person.** One person can fill a personal workspace and five organizations. Someone with several accounts has all of it several times. When the server stops during an upload, its room is given back after 15 minutes. Its temporary file goes at the next start. A part that was stored and not saved yet stays until its upload ends, at most seven days, and counts. On a disk it is there twice if it is sent again, and counts once. The number of attached buckets, and with them the rows in the database, is not limited, and without a quota neither is the number of unfinished uploads and parts. A sender who keeps to the minimum speed holds a connection and the room of an upload for up to a day, and anyone with an API key can open many of them; the owners can end them and revoke the key. A signed URL that was made with a session keeps working until it expires, also for an upload that is running. Evidence of decided moderation cases stays for 365 days and counts for nobody. Someone who downloads a file can keep the room of its owner after it was deleted: for 5 minutes and one second for each 64 KiB, and up to an hour for files above 188 MiB. **They can do that with every version.** So a visitor with a link to a file that is replaced often can stop its owner from publishing, if the quota has no room for all versions that are published while a download holds one. Making the bucket private or revoking the link does not end the download, and the owner cannot see or end it. While a multipart upload is being completed, its parts and the finished file are both on the disk, and only one of them counts. Someone with many organizations can keep the four comparisons busy with slow storage, each for four minutes at most; the others then wait for their turn. The spool directory of the S3 driver can fill up when many large uploads run at once. Some S3 storage keeps a deleted file for up to a minute while a request reads it, without counting. MinIO keeps deleted and replaced files and parts in a trash that it empties every 5 minutes, and nobody's quota counts them. Someone who may upload can fill the disk that way, so set `MINIO_API_DELETE_CLEANUP_INTERVAL=5s` and leave room. Garage keeps the same data for about 10 minutes, so leave room there too. If the server stops right after it stored a file, the file stays for up to 24 hours without counting. Before you open registration, add up what one account can store, and leave room for many accounts.

### 15. Image transform abuse

A small image that unpacks to a huge one, or a flaw in a decoder. Parcel does not transform images yet.

**Required before it ships**

- Decoding runs in a separate process without network or credentials, with memory and time limits.
- Dimensions are read and checked before decoding.
- Only sizes the zone allows, or signed parameters, so nobody can fill the cache with endless variants.

**Tests that must exist:** a decompression bomb is refused within the memory limit; a crash in the decoder does not affect other requests; an unsigned size outside the list is refused; the decoder process cannot open a network connection.

### 16. Supply chain

A dependency, build tool or image used by Parcel is malicious.

**Controls**

- Go modules are verified through `go.sum`. Web packages install from a frozen lockfile without install scripts.
- Base images are pinned by digest, CI actions by commit.
- CI scans dependencies and the image with Trivy and the history with Gitleaks, and writes an SBOM.
- The image has no shell, runs as an unprivileged user and works with a read-only root filesystem.

**Gaps:** the CI workflow has not run yet, because nothing has been pushed. Images are not signed and have no provenance. This is planned with the first release.

### 17. Compromised edge node

Someone gains control of an edge machine.

**Required before the edge ships** ([ADR 0003](../adr/0003-edge-architecture.md))

- An edge has its own key and no database or storage credentials.
- It receives only the zones of its pool. Signing keys are derived per zone.
- An edge can be revoked. Its zone keys are rotated and other edges continue.

**Tests that must exist:** an edge cannot read a zone outside its pool; a revoked edge gets no more data; a key from one zone does not sign for another; an unsigned or older configuration is refused.

**Remaining risk:** a controlled edge can change what it serves for its own zones. Signed release assets still protect updates.

### 18. Domain takeover

Someone claims a hostname they do not own, or one a customer has abandoned.

**Required before custom domains ship**

- Ownership is proven with a DNS TXT record that contains a token bound to the project, and checked again every day.
- A certificate is requested only for verified names.
- After a name is removed, another organization needs a fresh proof to claim it.

**Tests that must exist:** a name without the record gets no certificate and no traffic; a token from another project fails; a hostname in use cannot be added twice; a name that stops verifying is detached.

### 19. Unauthorized invalidation

Someone clears another tenant's cache, or uses purges to overload an origin.

**Required before the edge ships**

- Purging needs `cdn:purge` on the project that owns the zone. The zone comes from the path and is resolved like every other tenant resource.
- Purges are limited per zone and recorded in the audit log.
- Edges accept invalidations only from the signed configuration log.

**Tests that must exist:** the route is covered by the tests in section 1 automatically; a key without the scope gets `403`; a purge sent straight to an edge is refused; a purge of one zone leaves the others in cache.

### 20. Illegal and harmful content

Someone uses Parcel to spread abuse material, malware, phishing pages or copied works. Or someone abuses the moderation tools themselves. The design is in [ADR 0007](../adr/0007-content-moderation.md).

**Controls against the content**

- A new instance shares nothing without a sign-in. `public_exposure` opens it: after a match against known hashes, or because the operator chose `allowed`. The check comes before any lookup, so a closed instance gives the same answer for every file, existing or not.
- Making the policy stricter closes existing public buckets and signed links with the next request. Previews stay, because they show a file only to a signed-in member who can also download it. A hash list that stops working does the same. ClamAV never counts as a hash check.
- With `requires_hash_scanner`, each file needs its own hash check, and Parcel ignores cache times set by owners.
- `PARCEL_PUBLIC_EXPOSURE` limits what the API can choose, so a stolen administrator session cannot choose `allowed` where the variable forbids it. `PARCEL_CLOUDFLARE_ATTESTATION` does the same for attestations, and is `forbidden` by default.
- `/auth/config` tells everyone whether public and signed links are open, and never why. The number of public buckets is for instance administrators only.
- An administrator can see what a policy change opens and closes before saving it. The dry run needs the same recent sign-in, is limited per account and saves nothing.
- With a scanner configured, no file reaches a public or signed link before it is checked. A failed scan counts as not checked, and the link stays closed unless the operator chose otherwise. That choice counts only with `public_exposure: allowed`, never on an attestation.
- Flagged and quarantined files have no preview, also not through a URL from before the decision.
- A quarantined file cannot be read, replaced, relabelled or deleted by anyone. One function guards every path that returns file bytes.
- A result belongs to one version of a file. A file replaced during its scan gets its own scan.
- A suspension blocks an organization, its keys and all its links at once. An account stays disabled until its last suspension is lifted.
- The queue starts with child safety and known hash matches. A more severe report raises a case that waits as something else.
- The operator can refuse media types and sizes for the whole instance.
- The S3 endpoint has no way around these rules: uploads are scanned, a quarantined file is refused, and a presigned URL that reads, lists or copies counts as a signed link. While signed links are closed, it answers `AccessDenied`, also for a list of buckets or of unfinished uploads. Presigned uploads and deletions keep working. A presigned `GET`, `HEAD` or request for tags answers for a flagged or quarantined file as if it did not exist. A presigned copy needs a source in a bucket that may be shared, and a quarantined source is refused. A flagged source can be copied, and the copy is checked like a new upload.
- Slow attached storage cannot stop the scans. Two of the four scans that run at once take only files that Parcel stores, and an organization has one attached file scanned at a time. A source that sends less than 512 KiB per second or pauses for more than 30 seconds is given up, and files above 5 GiB count as too large to scan.
- Files in attached buckets leave the organization only when the operator trusts the endpoint and the sharing policy allows it. Neither is enough alone, and both are off at first. The trust is needed because whoever runs the storage could show the scanner another file. A result belongs to one version, and each read checks that the version is still there. An outage or a wrong answer of the storage never removes a file, its cases or its state from Parcel. Only a valid listing without the file does. When the content changed after a finding, dismissing the case does not release it: the new version is scanned first, and the case shows the change. See [Attached buckets](../adr/0007-content-moderation.md#attached-buckets).

**Controls against abuse of the tools**

- The queue, the policy and suspensions need the session of an instance administrator who signed in within the last hour, and releasing a legal hold one from the last five minutes. API keys never work there, and every action is in the audit log with a note.
- Administrators get metadata only. No operation gives them file contents.
- A decision, a policy change and the lifting of a suspension name the version they were made on. An outdated one is refused with the current state, so an old page cannot release a file that was blocked meanwhile or undo a stop of public sharing. A repeated request is applied once. See [Decisions on outdated facts](../adr/0007-content-moderation.md#decisions-on-outdated-facts).
- A report never blocks a file. The answer does not reveal whether the file or the share link exists. Reports are limited per client address, and Parcel stores no address or browser of the reporter.
- The report form never reads the session, and refuses requests that another site sends through its visitors. Text from reporters is escaped, and the page runs only its own script, allowed by hash.
- Owners see that a file was blocked. They do not see the scanner, the label, the reporter or the administrator.
- Owners cannot destroy evidence: a version with an open case outlives its deletion until the retention time ends, and longer under a legal hold.
- A broken or empty hash list stops the server at startup. If it breaks later, scans fail instead of passing. Errors name the line number and never the hash.

**Proof:** `httpapi`: `TestQuarantineBlocksEveryServingPath`, `TestReportsFollowTheFileNotItsName`, `TestOnlySharingStartsAScan`, `TestScannerOutage`, `TestReplacedFileKeepsItsOwnVerdict`, `TestMultipartUploadsAreScannedByContent`, `TestFlaggedFilesWaitForReview`, `TestEvidenceIsKeptUntilRetentionAndHoldEnd`, `TestOwnerCannotDestroyReportedEvidence`, `TestAbuseReports`, `TestAbuseReportsAreRateLimited`, `TestModerationDataStaysWithInstanceAdmins`, `TestSuspension`, `TestUploadPolicy`, `TestEICAREndToEnd`, `TestReachSaysWhatIsServed`, `TestCaseQueueStartsWithTheMostSevere`, `TestAMoreSevereReportRaisesTheCase`, `TestReportPageRunsOnlyItsOwnCode`, `TestReportFormKeepsWhatWasTyped`, `TestReportFormRefusesOtherSites`, `TestClosedExposureRefusesEveryPublicPath`, `TestFreshInstanceSharesNothing`, `TestHashScannerSharesOnlyCheckedFiles`, `TestAttestationOpensPublicBucketsOnly`, `TestForbiddenAttestationOpensNothing`, `TestConfigurationLimitsThePolicy`, `TestSummaryCountsWhatWouldClose`, `TestPolicyDryRunMatchesTheRealChange`, `TestPolicyDryRunNeverPersists`, `TestPolicyDryRunRefusesLikeTheRealChange`, `TestStaleDecisionIsRefused`, `TestOnlyOneOfSeveralDecisionsCounts`, `TestStaleSuspensionIsNotLifted`, `TestStalePolicyIsRefused`, `TestRepeatedDecisionIsReplayed`, `TestDecisionWithALostAnswerIsReplayed`, `TestServingWithoutAScanNeedsOpenSharing`, `TestShareLinksCanBeReported`, `TestAttachedFilesAreModerated`, `TestAttachedFileThatChangedIsNotServedAsTheOldOne`, `TestOnlyTheIndexedVersionIsServed`, `TestUntrustedAttachmentIsForMembersOnly`, `TestAttachedFilesStayPrivateWithoutASharingPolicy`, `TestPresignedURLsFollowTheSharingPolicy`, `TestAnOutageOfTheStorageLosesNothing`, `TestAChangeAtTheSourceKeepsTheFile`, `TestADismissalDoesNotReleaseContentNobodyScanned`, `TestAFindingOnTheNewVersionCanBeDismissed`, `TestPresignedCopiesRespectTheirSource`, `TestOnlyBucketsThatCanBeSharedCountAsPublic`. `moderation/worker`: `TestSlowAttachedFilesDoNotStopTheOthers`, `TestAnOrganizationScansOneAttachedFileAtATime`, `TestSlowSourcesAreGivenUp`, `TestHugeAttachedFilesAreNotRead`. `moderation/scan`: `TestOutageIsNeverClean`, `TestUnreadableFileIsNeverClean`, `TestRealClamd`, `TestRefusesBrokenLists`. `signing`: `TestPreviewWorksForOneViewer`, `TestViewerToken`.

**Share links** passed this gate on 2026-12-27: all four addresses are in both tests below, and the report form accepts them.

**Required before registries and the edge ship**

- Every new way to read a file goes through the same guard and is added to `TestQuarantineBlocksEveryServingPath`. If it needs no sign-in, also to `TestClosedExposureRefusesEveryPublicPath`.
- An edge stops serving when the policy closes public exposure.
- The edge drops its copies when a file is quarantined or removed, or an organization is suspended.
- The report form accepts the address of a package and a release.

**Gaps**

- Known abuse images are found only as identical files. A resized copy is not found. This needs a provider that must first approve the operator.
- ClamAV reports a zip as clean when it holds a single file above the scan limit, and nobody can look inside encrypted archives.
- With `public_exposure: allowed` and no scanner, public files are not checked at all. The server says so at startup.
- An attestation about Cloudflare rests on a person's word. Where the operator set `PARCEL_CLOUDFLARE_ATTESTATION=permitted`, a stolen administrator session could give one. It opens public buckets only. The managed instance of LunarLabs forbids attestations.
- Any hash list with one entry satisfies the policy. Parcel cannot judge the quality of a list.
- A blocked file closes its share links, but nobody tells the people who already have a copy.
- Signed upload links work while sharing is closed. A stranger with one can put files into a private bucket, but nobody can read them without a sign-in.
- [Cloudflare's CSAM tool](../self-hosting/cloudflare-csam.md) checks images only, after they are public, and reports by email once a day. Its behaviour with Parcel's headers was not tried.
- With `public_exposure: allowed`, a public file whose owner set a cache time stays in the CDN for that time after it is blocked or sharing is closed. The operator has to purge it.
- A download in progress is not stopped, and copies in browsers and other caches remain.
- Members see previews of files that nobody has scanned, as they can download them.
- The connection to ClamAV is not encrypted. Someone on that network could read files or fake results.
- Reports from many addresses can fill the queue. There is no limit for all reporters together.
- Kept evidence is stored next to other files, without encryption of its own.
- Parcel cannot delete or preserve a file in an attached bucket. The owner can also detach the bucket. The case stays, without the file.
- Detaching and attaching a bucket again drops the scan results and quarantines of its files. They are scanned again before they are shared, but a decision that an administrator made by hand is lost. Suspend the organization to stop a repeat.
- With `scan_private: true`, files of untrusted attached storage are scanned as well. Slow storage of many organizations can delay the scans of other attached files, but not those of stored files. This needs `PARCEL_ATTACH_ENDPOINTS=public`, so do not set that when strangers can create buckets.

## Audit log

Every change writes its audit event in the same transaction, so a change without a record cannot exist. For share links this includes the last allowed download and too many wrong passwords, without the address of the visitor. A change to a share link, to the sharing settings or to the link lifetime of a key has the values before and after. If the link belongs to someone else, the event says so and names that person. Events name the actor, the address, the user agent and the request ID. The database refuses updates to events.

**How long.** Events of the instance are deleted after 365 days. An administrator can set 30 to 3,650 days. A shorter time deletes nothing for the first seven days. [ADR 0004](../adr/0004-tenancy-and-authz.md#how-long-events-are-kept) has the reasons. Events of organizations do not expire.

**Two logs.** Events of an organization are for its members with `audit:read`. Events without an organization are the [log of the instance](../adr/0004-tenancy-and-authz.md#the-log-of-the-instance), for instance administrators.

- *An administrator who looks into organizations.* `GET /admin/audit-events` has only events without an organization, and no filter changes that. They name no project, bucket or share link. A file is named only when it has a case, which administrators see anyway.
- *A stolen session, a key or a former administrator.* The log of the instance needs a sign-in from the last hour, refuses every key, and checks the right at each request, also for the next page.
- *An administrator who watches people.* The log of the instance shows when and from where each person signed in, with the email address, the IP address and the browser. Each `GET /admin/audit-events` writes `audit.read` with the administrator, the filters and where the page starts, in the same transaction, so this request never shows events without a record. Other administrators find `audit.read` in the same log. The details of a case, `GET /admin/moderation/cases/{id}`, show the events about that case, and reading them is not recorded.
- *An administrator who denies something.* Every change under `/admin/` is in the log with their name, and so are looking up an account and testing a provider. The organization reads "Instance operator" and not the name.
- *An old log that leaks.* The log of the instance shows who signed in, when and from where. After the time that is set, this is gone from the database, and an administrator who watches people cannot look back further.
- *Somebody who shortens the time to delete evidence.* That needs an administrator who signed in during the last five minutes, so a copied older cookie is not enough. At least the last 30 days stay, in the API and in a rule of the database, and with them the change, the name and both values. The change stays for as many days as were set before it, so it does not expire before the events that it deleted would have. **For seven days a shorter time deletes nothing.** The answer has the date, and another administrator can set the old time again without losing an event.
- *Somebody who ends a case to delete its history.* The history stays while the case is open, on legal hold, has a file or is the reason of a suspension, and for 30 days after its last change. So the record of who suspended an organization does not expire while the suspension lasts. Releasing a legal hold needs a sign-in from the last five minutes, because the kept file can be deleted within a minute after it.
- *Secrets.* No event has a password, a code, a key, a client secret, a session or any part of a recovery link. A test records every action of the instance, searches all events for the secrets it used, and compares their content with a list in the repository. So a new field is noticed in every form of an event that the list has.

**Proof:** `httpapi`: `TestAuditTrail`, `TestTheInstanceAuditLogIsForAdministrators`, `TestSearchingTheInstanceAuditLog`, `TestReadingTheInstanceAuditLogIsRecorded`, `TestEveryEventOfTheInstance`, `TestARecountThatStopsNamesTheAdministrator`, `TestARecountIsRecordedWhenTheAdministratorLeaves`, `TestAProviderTestIsRecordedWhenTheAdministratorLeaves`, `TestDisabledAccountsAreInTheLogOnce`, `TestAnotherSiteCannotReadAsAnAdministrator`, `TestTryingProvidersOverTheAPI`, `TestAdministrationNeedsARecentSignIn`. For the time that events are kept: `TestEventsOfTheInstanceAreKeptForAYear`, `TestChangingHowLongEventsAreKept`, `TestAShorterTimeWaitsSevenDays`, `TestDaysAreAlwaysTwentyFourHours`, `TestTheRecordOfAShorterTimeStaysAsLongAsWhatItDeleted`, `TestTwoChangesAtTheSameMomentAreBothRecorded`, `TestWhoChangesHowLongEventsAreKept`, `TestALargeCleanupLeavesRoomForEveryoneElse`, `TestTheCleanupDoesNotReadEventsThatStay`, `TestALongerTimeStopsARunningCleanup`, `TestTwoCleanupsDoNotWaitForEachOther`, `TestTheHistoryOfARunningCaseStays`, `TestTheHistoryOfASuspensionStays`, `TestAStolenSessionReleasesNoLegalHold`, `TestChangesOfTheTrustedEndpointsAreRecorded`.

**Gaps:** **events of organizations never expire,** with the IP address and the browser of their members, also after the organization is deleted. **An administrator can delete evidence that is older than 30 days** by setting a shorter time and waiting seven days. The change is recorded with its date, but nobody is told, so it helps only if somebody looks. An administrator who sets a shorter time again and again keeps old events from being deleted. **Dismissing a case whose file the owner deleted also deletes the kept file,** and a sign-in from the last hour is enough for that. A legal hold prevents it. Backups keep deleted events. **An instance administrator can read when and from where each person signed in.** The read is recorded, but the person is not told, and with only one administrator nobody else sees the record. Reads of the log of an organization are not recorded, and of the administration only the look-up of an account and `GET /admin/audit-events` are. The details of a case show up to 200 events with the IP addresses of administrators, and the upload of the file with the IP address of the uploader. Reading the list of invitations to the instance is not recorded either. A change by hand in the database, such as making someone an administrator there, is in no log. **Who deleted an organization is only in the database:** `organization.delete` belongs to the log of that organization, which nobody can open any more, and the log of the instance says nothing about it. The web app does not show yet how long events are kept, or from when a shorter time deletes. Someone with full database access can still delete events. Export to an external system is planned.

## Operator checklist

1. Put HTTPS in front of Parcel and send `Strict-Transport-Security`.
2. Use a separate domain for `PARCEL_CONTENT_URL`.
3. List only your proxy in `PARCEL_TRUSTED_PROXIES`.
4. Keep `PARCEL_REGISTRATION=invite_only` unless strangers should have accounts, and [set default quotas](../self-hosting/single-node.md#limit-storage) for storage and files.
5. Back up the database and the storage together, and keep `PARCEL_SECRET_KEY` somewhere safe.
6. If you turn on the S3 endpoint, use HTTPS and let no cache or CDN store its answers.
7. List only storage in `PARCEL_ATTACH_TRUSTED_ENDPOINTS` whose operator you trust. If strangers can create buckets, keep `PARCEL_ATTACH_ENDPOINTS=trusted`, the default.
8. Add only sign-in providers that you trust with every account of the people who use them. List a provider in `PARCEL_OIDC_PRIVATE_ORIGINS` only when it is in your own network.
9. Before strangers can upload or publish: configure a scanner, publish the address of `/report`, name the person who reads the queue, and [clarify your legal duties](../adr/0007-content-moderation.md#legal-duties-of-the-operator) with counsel.

## Keeping this page honest

A change that adds a route, an outgoing request, a file parser or a new kind of credential updates this page in the same pull request. A gate moves to "covered" only when its tests exist and pass.
