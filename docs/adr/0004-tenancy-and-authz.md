# ADR 0004: Tenancy and authorization

- Status: accepted and implemented. [ADR 0010](0010-roles-teams-service-accounts.md) adds custom roles, teams, access to single projects and service accounts.
- Date: 2026-12-27. Added on 2026-12-30: [the log of the instance](#the-log-of-the-instance), on the server only. Added on 2026-12-31: [invitations to the instance and its administrators](#invitations-to-the-instance-and-its-administrators) and [how long events are kept](#how-long-events-are-kept), on the server only.

## Context

One Parcel instance serves several organizations that must not see each other. A mistake in one handler must not be enough to break that.

## Decision

### Ownership

```text
organization ── membership ── user
     │               └── role ── permissions
     ├── team ── members
     ├── service account ── role, API keys, S3 access keys
     ├── project ── bucket ── object
     │        ├── access of teams, members and service accounts
     │        └── repositories, zones, releases (later)
     ├── API key
     └── audit event
```

- Everything a tenant owns carries `organization_id`. Child tables use compound foreign keys such as `(bucket_id, organization_id)`, so the database itself refuses a row that points into another organization.
- Every account gets a personal workspace, which is an organization with one member that cannot be shared.
- Paths show the whole chain: `/orgs/{org}/projects/{project}/buckets/{bucket}/…`. Each part is resolved inside the one before it.

### One place decides

A route cannot exist without an access rule. Registration requires one of: public, signed in, instance administrator, or a list of permissions inside an organization. A route without a rule stops the server at startup.

`authz.Authorizer.Authorize` then runs one query that joins membership, role, project access, project and bucket, and returns a grant with verified IDs. Handlers use those IDs, never the text from the URL.

- Not a member, or the resource is in another organization: `404`. The response does not reveal that it exists.
- A member whose role and project access give nothing in a project: `404` for the project and everything in it, and no trace of it in lists.
- Member without the permission: `403` that names the permission.
- Member of a suspended organization: `403 organization_suspended`.

### Permissions and roles

A permission is `area:action`, for example `object:write`. The permissions for share links have a third part and are written with dots, see [below](#share-links). Both are names in one list, checked by one function. Built-in roles contain each other:

| Role | Adds |
| --- | --- |
| Project Member | Open the organization. Everything else comes from [access to single projects](#teams-and-access-to-projects) |
| Viewer | Read the organization, members, projects, buckets and objects |
| Developer | Write and delete objects; create and change projects and buckets; create [share links](0008-sharing.md), and see, change and revoke their own; create API keys |
| Admin | Delete projects and buckets; manage members, roles, teams, service accounts, access to projects and every API key; see, change and revoke every share link; change the sharing settings; read the audit log; rename the organization |
| Owner | Delete the organization; [require two-step sign-in](0009-sign-on.md#requiring-it-in-an-organization) |

Rules that hold for every role:

1. Nobody can give, change or remove a role that has permissions they lack themselves.
2. An organization always keeps at least one owner.
3. Leaving is always allowed, except for the last owner.
4. An invitation works only while the person who sent it could still send it.

Built-in roles come from the code and are synchronized at startup. [Custom roles](0010-roles-teams-service-accounts.md#custom-roles) use the same table with an organization ID, and the checks treat both the same way.

### Share links

| Permission | Allows |
| --- | --- |
| `shares.create` | Create links, upload a file as a link, and read the sharing settings of the project |
| `shares.read.own`, `shares.read.all` | See links with their addresses |
| `shares.update.own`, `shares.update.all` | Change links and undo a revocation |
| `shares.revoke.own`, `shares.revoke.all` | Revoke links |
| `shares.settings.manage` | Change the [sharing settings](0008-sharing.md#settings-for-new-links), and the link lifetime of any API key |

- **Own** means made by the same person, signed in or with one of their API keys. A key therefore reaches the links its creator made in any way, if it has the `.own` permission.
- The route checks that the caller has one of the two permissions. The query then loads the link only if it is visible to the caller, so a hidden link and a missing one give the same `404`.
- A caller who may see a link but not change it gets `403` with the name of the missing `.all` permission.
- **A key never does more than its creator.** The formula below removes an `.all` scope when the creator is no administrator any more. Uploading a file as a link also asks the role for `object:write`, because `shares.create` alone must not become a way to store files.
- **Viewers cannot share**, and do not see links. A link opens a file for people without an account, and its address is all they need.

### API keys

A key looks like `pcl_<prefix>_<secret>`. Parcel stores the prefix and a SHA-256 hash. The secret has 256 random bits, so a slow password hash would add cost and no safety.

A key's rights are recalculated on every request:

```text
scopes of the key ∩ current permissions of its owner ∩ permissions a key may ever have
```

The owner is the person who made the key, or the [service account](#service-accounts) it belongs to. In a project, the permissions include [access to that project](#teams-and-access-to-projects).

- Demoting or removing the creator takes effect at once.
- A key can never delete an organization, create, rotate or revoke keys, manage service accounts, or change sharing settings. Only a key of a service account can manage members, roles, teams and access to projects, and only with these scopes. A leaked key cannot make itself permanent or loosen the limits for its links.
- A key can be limited to one project. It then gets `404` for everything outside that project, including organization settings.
- A key can be limited to one bucket. It then gets `404` for everything outside that bucket, including the project around it, and `403 bucket_key` for the account of its creator. It can have only the scopes `bucket:read`, `object:read`, `object:write`, `object:delete` and `shares.create`, because the others have no effect inside a bucket.
- `shares.create` alone lets a key limited to a bucket add new files and get their links. It cannot read, list, replace or delete anything. This is the key for [ShareX and scripts](../self-hosting/sharex.md).
- Expiry must be chosen when the key is created. "Never" is possible and has to be explicit.
- Rotation gives a new secret. The old one can keep working for up to seven days.

### S3 access keys

The [S3 endpoint](../storage/s3-compatibility.md#parcel-as-a-server) has its own keys, because Signature Version 4 needs the secret itself and Parcel keeps only hashes of API keys.

| | API key | S3 access key |
| --- | --- | --- |
| Accepted by | The REST API | The S3 endpoint |
| Stored | SHA-256 hash | Encrypted with AES-256-GCM, with a key derived from `PARCEL_SECRET_KEY`. The key's ID is part of the encryption, so a secret copied to another row is unreadable |
| Scopes | Everything a key may have | `bucket:read`, `object:read`, `object:write`, `object:delete` |
| Limit | One project or one bucket | One project or one bucket |
| Rotation | Yes, with a grace period | For people no: they make a second key and revoke the first. For service accounts yes, with a grace period |
| Of a service account | Ends after at most 366 days | Ends after at most 366 days. Exactly one bucket, if asked one prefix in it, and `object:list` as a scope of its own |

The formula is the same, and the same authorizer decides. Revoking a key deletes its secret. When a member leaves the organization, their API keys and S3 access keys are revoked, and stay revoked if they come back.

- Someone with the database alone cannot sign requests. Someone with the database and `PARCEL_SECRET_KEY` can.
- A [presigned URL](../storage/s3-compatibility.md#presigned-urls) carries the rights of its key and ends with it. Parcel checks the key, the rights of its creator and the sharing policy each time it is used.
- After a change of `PARCEL_SECRET_KEY`, Parcel encrypts the secrets again at the next start, as long as the old key is in `PARCEL_SECRET_KEY_PREVIOUS`. Without it, S3 access keys and attached buckets stop working and have to be set up again.

### Service accounts

A key of a person stops when the person leaves. A service account is an actor without a password that belongs to the organization, has a role like a member, and owns keys. Each of its keys ends at a date. [ADR 0010](0010-roles-teams-service-accounts.md#service-accounts) has the rules.

### Teams and access to projects

A team is a named group of members. Project access gives a member, a team or a service account a role in one project:

```text
permissions(actor, project) = organization role ∪ project access of the actor ∪ project access of the actor's teams
```

Project access only adds permissions. There are no deny rules, because "why can this person see that?" must have a short answer. Restricting someone means giving them a smaller organization role.

### Sessions

A session is a random 256-bit token in an `HttpOnly`, `SameSite=Lax` cookie, stored as a hash. On HTTPS the cookie has the `__Host-` prefix. Sessions end after 7 days without use or 14 days in total. Changing the password ends every other session. Requests from other sites that change something are refused by checking `Sec-Fetch-Site` and `Origin`. For paths under `/admin`, `Sec-Fetch-Site` is checked for reading too.

### Single sign-on

Sign-in providers belong to the instance, not to an organization. `user_identities` links an account to a person at a provider, and never by email address. [ADR 0009](0009-sign-on.md) has the rules.

### Invitations to the instance and its administrators

Added on 2026-12-31. An administrator can invite a person who belongs to no organization yet, and can make an account an administrator. **These are two separate steps: no invitation ever makes an administrator.** A link is used by whoever has it, and Parcel never checks that the email address belongs to that person. An administrator can enter every account with a recovery link, so this right goes only to an account that exists and that somebody chose.

**Invitations.** `POST /admin/invitations` with an `email` answers with a link that is shown once. `GET /admin/invitations` lists the open ones, and `DELETE /admin/invitations/{invitation_id}` ends one.

- The link opens the same page as an invitation to an organization, and works at the same places: the preview, registration and a new account through a provider. In the preview, `organization_name` and `role_name` are `null`. The new account has its personal workspace, belongs to no organization and is no administrator.
- It works once, for seven days, for this email address only, and not while the administrator who sent it is disabled. It ends for good when that person stops being an administrator, see below.
- Each address has at most one open invitation. A new one replaces it, also when another administrator sent it.
- **An address with an account gets no invitation:** the answer is `409 account_exists`. It tells the administrator that this account exists, so it writes `account.look_up`, like the search on People. An account that is created in any other way, for example with an invitation to an organization, ends the invitation of its address in the same transaction. Creating an account and inviting an address take turns with one lock, so no open invitation is left for an account.
- The limit is 10 invitations a minute for each administrator.
- They are in their own table, `instance_invitations` (migration `0036`), so every invitation to an organization still has an organization and a role in the database. Expired ones are deleted by the cleanup.

**Administrators.** `PUT /admin/accounts/{account_id}/instance-admin` with `{"instance_admin": true}` or `false`.

| Answer | When |
| --- | --- |
| `403 self_instance_admin` | It is the own account. Another administrator has to do it |
| `403 recent_sign_in_required` | The sign-in of the caller is older than five minutes, for giving and for taking away. [ADR 0009](0009-sign-on.md#changes-that-need-a-fresh-sign-in) says why, and what else needs it |
| `409 last_instance_admin` | No other administrator would be left whose account is enabled. The server does not check whether such a person can still sign in: one who lost every way in counts too |
| `409 account_disabled` | The account is disabled and would get the right. Taking the right away works, so the account does not have it when somebody enables it |
| `404 not_found` | There is no such account |

- **The last administrator stays.** Nobody can remove themselves, so this can happen only when two administrators remove each other at the same moment. The change locks all administrators first and then looks again, so one of the two succeeds and the other gets `409 last_instance_admin`.
- The change looks again whether the caller is still an administrator and still signed in, after it has the lock. Someone who lost the right or the session a moment before cannot use it once more.
- A request that changes nothing succeeds and writes no event.
- The right is read at each request, so taking it away works at once. Sessions stay.
- **Taking the right away ends the open invitations and recovery links of that person for good**, in the same transaction. They do not come back with the right: whoever gives it back does not know what is waiting, and taking it away is the first thing to do after a session was stolen. Whoever still needs a link makes a new one. These links have no event of their own, `account.instance_admin_revoke` stands for them. A recovery link that was used stays recorded, because its account can still [replace the password](0009-sign-on.md#a-recovery-link-for-a-lost-way-in) for seven days.
- Inviting, creating a recovery link and changing the right take turns with the lock of registration, and the first two look at the right again after they have it. So a request that was already waiting leaves no link behind.
- When somebody changes the right by hand in the database, no link is deleted. Links of a person without the right do not work, but they work again if the right comes back before they expire.

### Audit

Every change writes an audit event in the same transaction, so there is no change without a record. The database refuses updates to audit events. Parcel deletes events of the instance [when they are too old](#how-long-events-are-kept), and no others.

### The log of the instance

Added on 2026-12-30. An event has an organization or it has none. Those without one are the log of the instance: `GET /admin/audit-events`. It has the filters, pages and answer of `/orgs/{org}/audit-events`, from the same code. Only `project_id` is refused with `422`, because no event of the instance has a project.

**It needs an instance administrator who signed in during the last hour, and never works with a key.** That is the rule of every path under `/admin`, and [some changes](0009-sign-on.md#changes-that-need-a-fresh-sign-in) ask for less than an hour. There is a reason to keep it for reading. The log has the email address of everyone who signed in, with the IP address and the browser. An old copied cookie of an administrator must not be enough to read that. The right is checked at each request, so someone who is no longer an administrator cannot turn to the next page either.

**Events of organizations are not in it.** An instance administrator has no access to tenant content, and those events name projects, buckets, files, share links and members. The administration shows how much an organization stores and leaves these names out on purpose. Nothing is missing about the administrators themselves: when one of them acts on an organization, there are two events. The one of the instance names the administrator. The one of the organization says "Instance operator".

| Events of the instance | Actions |
| --- | --- |
| Administrators and people's accounts | `account.look_up`, `account.sessions_revoke`, `account.two_step_reset`, `account.recovery_link_create`, `account.recovery_link_revoke`, `account.organization_limit_update`, `account.instance_admin_grant`, `account.instance_admin_revoke`, `account.disable`, `account.enable` |
| Invitations to the instance | `instance_invitation.create`, `instance_invitation.revoke` |
| People and their own account | `account.register`, `account.login`, `account.password_change`, `account.sessions_end`, `account.passkey_add`, `account.passkey_remove`, `account.authenticator_app_add`, `account.authenticator_app_remove`, `account.recovery_codes_create`, `account.provider_connect`, `account.provider_disconnect`, `account.recovery_link_use` |
| Parcel and people's accounts | `account.two_step_wait`, `account.recovery_link_expire` |
| Administrators who read this log | `audit.read` |
| Sign-in providers | `identity_provider.create`, `identity_provider.update`, `identity_provider.delete`, `identity_provider.test` |
| Moderation, decisions | `moderation.dismiss`, `moderation.quarantine`, `moderation.remove`, `moderation.suspend_owner`, `moderation.lift_suspension`, `moderation.place_hold`, `moderation.release_hold` |
| Moderation, policy | `moderation.policy_update`, `moderation.hash_scan_attest`, `moderation.hash_scan_withdraw` |
| Moderation, by Parcel | `moderation.report`, `moderation.case_open`, `moderation.file_changed` |
| Organizations | `organization.quota_update`, `organization.uploads_end`, `organization.recount` |
| How long this log is kept | `instance.audit_retention_update` |
| Configuration, at the start of the server | `instance.quota_update`, `attachments.endpoints_update`, `moderation.policy_update` |

These also tell the organization, as "Instance operator" unless the table says otherwise:

| Event of the instance | In the log of the organization |
| --- | --- |
| `organization.quota_update`, `organization.uploads_end` | The same action |
| `instance.quota_update` for `team` or `personal` | The same action in each organization that uses this default, from "Parcel" and without an address. See [ADR 0011](0011-organization-quotas.md#a-changed-default-in-the-activity-of-organizations) |
| `organization.recount` | `bucket.recount` for each bucket that was wrong |
| `moderation.quarantine`, `moderation.remove`, `moderation.dismiss` | `object.quarantine`, `object.remove`, `object.release`, if the state of the file changed |
| `moderation.suspend_owner`, `moderation.lift_suspension` | `organization.suspend`, `organization.unsuspend` |

- **Three actions left no record, or not the right one, until this was added.** Suspending an owner could disable accounts, and only the case said so: now each account has `account.disable` and `account.enable`, when its state really changes. The test of a sign-in provider sends a request to an address that an administrator typed: it has `identity_provider.test` with the result and without the client secret. A recount that stopped halfway had corrected buckets without the name of the administrator: now it is recorded with `finished: false`.
- **An event can be shown without another request.** It has the names of the actor and the target, and an account has its email address. `account.recovery_link_use` has `issued_by_name`, and a decision of moderation has the organization.
- **The first account becomes an administrator**, and its `account.register` says so with `instance_admin: true`. Every later one has `account.instance_admin_grant`. A change by hand in the database has no event.
- **An account from an invitation to the instance says so.** Its `account.register` has `instance_invitation` with the `id`, `invited_by` and `invited_by_name`. An invitation that expires or is replaced has no event of its own: the event of the new one has the same address.
- **`action_prefix`** finds a group, such as `account.recovery_link_`. It is new in both logs. It is compared as text, so `%` and `_` mean themselves.
- **Reading this log is recorded.** Each successful request writes `audit.read` with the administrator and the filters: `action`, `action_prefix`, `actor_id`, `resource_type`, `resource_id`, `since` and `until`. The next page is a request too, and its event has `older_than`, the time in the cursor. A cursor is not signed, so an administrator can write one for any moment. Without `older_than` that would be a filter that nobody sees. The event is written in the transaction of the read, so events that cannot be recorded as read are not shown. It is in this log like any other event, so administrators see who read it. Reading the log of an organization still writes no event.
- The query orders by the organization first, although it is always null here. Without that, PostgreSQL 16 and 18 do not use the index for the order. With 600,000 events, the newest page took 0.05 ms, and 61 to 77 ms without it. A search for a rare action reads all events, and took 60 ms.

### How long events are kept

Added on 2026-12-31, for [issue #75](https://github.com/LunarLabsLLC/Parcel/issues/75). The owner decided that an administrator of the instance sets how long its events are kept, with a default. Until then they never expired.

| | Days | Why |
| --- | --- | --- |
| Default | 365 | An event of a sign-in has the email address, the IP address and the browser of a person. That is a reason to delete it. An intrusion is often noticed months later, and then the log is the only evidence. That is a reason to keep it. The French data protection authority, CNIL, weighs the same two and [recommends six months to one year](https://www.cnil.fr/sites/cnil/files/atoms/files/recommandation_-_journalisation.pdf) for such logs. Parcel takes the end of that range, because a year also shows what happens once a year. Files of moderation cases are kept for 365 days too |
| Shortest | 30 | People see for [30 days](0009-sign-on.md#locked-out) that an administrator reset their two-step sign-in or ended their sessions. These notices are read from this log. It is also the time in which somebody can still find out what a stolen session did |
| Longest | 3,650 | The same limit as for files of moderation cases. Enough for an operator with a legal duty |

- **There is no "forever".** These are personal data, and "forever" is the state that the owner wanted to end. Who needs more than ten years can copy the events from `GET /admin/audit-events`.
- **The setting** is `retention_days` in `GET` and `PUT /admin/audit-settings`. It is in the database and not in the configuration of the server, because the owner wants an administrator to set it, and a change needs a name in the log.
- **Changing it needs a sign-in from the last five minutes,** like the other [changes that need a fresh sign-in](0009-sign-on.md#changes-that-need-a-fresh-sign-in). A shorter time deletes evidence for good, and an old copied cookie must not be enough for that. Reading the setting needs the hour, like everything under `/admin`.
- **A shorter time waits seven days.** Until then the cleanup deletes nothing. Otherwise one request with a stolen session would, within a minute, delete the evidence of how the thief came in, and 30 typed instead of 300 could not be undone. Seven days cover a weekend and a holiday.
  - `deletion_starts_at` says when the wait ends, in the setting and on each page of the log. It is null when nothing waits.
  - Setting at least the days from before ends the wait, and nothing is lost. Several shorter times in a row count as one here: the days from before the first of them.
  - A value between the old and the new one keeps the date. An even shorter one begins the seven days again.
  - The price: personal data stays up to a week longer. An administrator who sets a shorter time again and again stops the cleanup for as long as they do that. Each time is in the log.
- **Each change is an event:** `instance.audit_retention_update` with the days before and after, in the same transaction. It has its own name and does not begin with `audit.`, because that prefix finds the reads of this log. The value that is set already changes nothing and writes no event.
- **Each page of the log says the limit,** as `retention_days`, so a client can explain why there are no older events.
- **A day is 24 hours,** in every time zone of the database. With calendar days, 30 of them can be an hour short when the clocks change, and a [notice](0009-sign-on.md#locked-out) would end early.
- **What still happens to somebody who shortens it to hide something:** the last 30 days stay, with the change and the name. The change stays longer, see below.

**The cleanup** is one more task of the loop that runs once a minute. It deletes at most 1,000 events in one transaction, the oldest first, and goes on until none is left. It locks only the rows that it deletes, so sign-ins, reads and new events do not wait for it. Two servers skip the rows of each other. It reads the setting again for each batch, so a change also reaches a cleanup that is running: a longer time limits it, and a shorter one stops it. Measured once on Postgres 18.7 with 930,000 events, of which 404,000 were too old: 2.1 seconds in 405 batches, the longest 9 ms. New events written at the same time took 0.54 ms (median) and 3.0 ms (99th percentile), against 0.55 and 2.5 ms without the cleanup. That database was in memory, so a disk is slower.

**What is not deleted:**

- **Events of a moderation case that is not over:** while it is open or quarantined, on legal hold, or while Parcel keeps its file. They are the history of the case: who decided, and why. A legal hold that kept the file and lost the history would be worth little.
- **Events of a case for 30 days after its last change.** Otherwise dismissing an old case or releasing a hold would delete its history within a minute, also after a wrong click. The deletion of a kept file is a change too.
- **Events of a case from which an organization is suspended,** for as long as the suspension lasts. They are the only record of who suspended it. Lifting the suspension is a change of the case, so its history stays for 30 more days. The event `account.disable` of an owner is not part of the case and goes when it is too old. `moderation.suspend_owner` says that accounts were disabled.
- **A change of this setting,** for as many days as were set before it. After a change from 365 to 30 days, the change stays for 365. With 30 days, nobody could see a month later who deleted the older events. An event of a change to more days stays for as long as the setting says.
- **Events of organizations.** They are out of scope and still never expire. They belong to the organization, so an administrator of the instance should not decide about them alone, and nobody has asked the organizations. There is one effect on them: `instance.quota_update` is an event of the instance that an organization [also reads](0011-organization-quotas.md#a-changed-default-in-the-activity-of-organizations). It goes when it is too old for the instance.

**The log must not be the memory of the server.** Parcel compared the trusted endpoints for attached buckets with the last event about them. Without that event, each start after its expiry would have recorded a change that nobody made. The last state is now in `attachment_settings`, and the migration takes it from the log.

## Consequences

- Each request costs one or two extra queries. They use primary keys and unique indexes. Caching permissions would delay revocation, so it is not done.
- An organization role reaches every project: a developer can change files in all of them. To limit someone to some projects, give them the role Project Member and [access to these projects](0010-roles-teams-service-accounts.md#how-access-adds-up).
- Instance administrators have no access to tenant content. The flag opens the paths under `/admin`, with a sign-in from the last hour and never with a key. Under `/admin/organizations` they see how much each organization stores and set its quotas, without the names of projects, buckets or files ([ADR 0011](0011-organization-quotas.md)). Under `/admin/moderation` they see the metadata of reported and flagged files, and they can block files and suspend organizations ([ADR 0007](0007-content-moderation.md)). Under `/admin/audit-events` they read [the events of the instance](#the-log-of-the-instance), and none of an organization.

## Evidence

`backend/internal/httpapi/isolation_test.go` calls every tenant route as an anonymous visitor, as a member of another organization, with another organization's key, with foreign IDs under the caller's own organization, with each role and with each single scope. New routes are covered automatically, because the test reads the server's route table. `shares_test.go` covers keys for one bucket: `TestShareXKeyOnlyAddsFilesToItsBucket`. `shareaccess_test.go` covers own and foreign share links, for people, keys and a custom role: `TestShareLinksBelongToTheirOwner`, `TestKeysReachOnlyWhatTheirOwnerCan`. [ADR 0010](0010-roles-teams-service-accounts.md#evidence) lists the tests for roles, teams and service accounts. `audit_retention_test.go` covers how long events are kept, and `TestTheServerRemembersItsTrustedEndpointsAfterTheUpgrade` the migration. `instance_invitations_test.go` and `administrators_test.go` cover the invitations to the instance and its administrators, also two requests at the same moment.
