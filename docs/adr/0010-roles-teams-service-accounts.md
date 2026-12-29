# ADR 0010: Custom roles, teams and service accounts

- Status: accepted. Implemented on the server. The pages of the web app are not built yet.
- Date: 2026-12-28

## Context

An organization has four fixed roles today, and each of them reaches every project. Automation depends on the person who made its key. [ADR 0004](0004-tenancy-and-authz.md) planned custom roles, teams, access to single projects and service accounts. This record decides how they work.

The danger is the same for all of them: someone uses the new settings to get more access than they were given. So the rules against that come first, and the features are as small as they can be.

## Decision

### How access adds up

```text
permissions(actor, project) = organization role ∪ project access of the actor ∪ project access of the actor's teams
permissions(key, project)   = permissions of its owner in the project ∩ scopes of the key ∩ what this kind of key may ever have
```

- Every member and every service account has exactly one organization role. It holds in every project.
- **Project access** gives a team, a member or a service account one role in one project. It only adds. There are no deny rules.
- In a project, only the permissions about projects, buckets, objects and share links count. Everything else in the role has no effect there, for example `member:manage` or `api_key:create`.
- Outside of a project, only the organization role counts. The list of projects is the one exception: it shows the projects that the caller can read, by role or by project access.
- To limit someone to some projects, give them the role Project Member and add project access.
- **A project that someone was not given does not exist for them.** If neither their organization role nor their project access has any permission that counts in the project, the answer is `404`, the same as for a project that is not there. `403` is for someone who was given the project and lacks this one permission. This holds for everybody and in the S3 endpoint too, not only for one role.
- The list of projects is empty for someone without a project. It is no error.
- **Counts follow the lists.** The number of projects of a team or a service account, and who has a role, leave out projects that the caller cannot reach. Someone whose organization role has a permission that counts in projects reaches all of them.
- The authorizer adds this up in its one query, at every request. Nothing is cached, so a change works with the next request.

### Custom roles

A custom role is a named set of the existing permissions. It belongs to one organization.

- The five built-in roles come from the code, and cannot be changed or deleted.
- **Project Member** is the fifth. It has `org:read` and nothing else, so it reaches a project only through project access. It cannot list members, teams, service accounts, keys or the audit log, because each of them says something about other projects.
- Every custom role has `org:read`, because nobody can open the organization without it.
- `org:delete` and `org.security.manage` cannot be in a custom role. Only owners have them, as [ADR 0009](0009-sign-on.md#requiring-it-in-an-organization) says.
- A name is used once in an organization, whatever its case, and cannot be that of a built-in role. The key of a custom role is `custom-` and its ID, so it never looks like `owner`.
- A role in use cannot be deleted. Members, open invitations, service accounts and project access count as use.
- An owner is only who has the built-in role Owner. A custom role with many permissions does not count for the last owner.
- A change names the version that the person saw, as `expected_updated_at`. If the role changed since, nothing is saved and the answer is `409` `role_changed` with the role as it is now, as in the [moderation policy](0007-content-moderation.md).
- A role says who has it: `holders` counts members, teams and service accounts, each once, whether they have it in the organization or in a project. `assigned` counts every use, also open invitations.
- Deleting a role that is in use only in projects that the caller cannot reach still answers `409` `role_in_use`. That says that the role is used, but not where.

### Teams

A team is a named group of members. It has no rights of its own until it gets access to a project.

- Only people are in teams. A service account gets its project access directly.
- Someone who leaves the organization leaves its teams and loses their project access. The database does this with foreign keys.
- A team cannot have a role in the whole organization. A member has one organization role, so "why can this person do that?" keeps a short answer.
- One request answers that question for a member: their organization role, and every entry of project access with the team that gives it, or no team when it was given directly. It leaves out projects that the caller cannot reach.

**A team can have leads.** Being a lead is a mark on the membership in this team, not a permission and not a role. A team can have several leads or none.

| A lead of a team can | A lead cannot, unless they also have `team:manage` |
| --- | --- |
| Read the team, its members and its projects | Read other teams because of it |
| Change its name and description | Create or delete a team |
| Add members of the organization, and remove members | Make anyone a lead, or remove another lead |
| Step down | – |

- A lead passes on only what the team has, and has all of it as a member of the team. Rule 3 below still checks it.
- Being a lead gives nothing in a project. To give the team access to a project, the lead needs `project:grant` there and every permission of the role, like anybody else.
- It works only signed in. No API key acts as a lead.
- Whoever leaves the team, or the organization, is no lead any more.

### Service accounts

A service account is an actor that is not a person. It belongs to one organization and stays when people leave.

- It has its own table and is no row in `users`. A session, a password, a passkey or a provider needs a row there, so the database itself rules out that a service account signs in.
- It has one organization role, and can have project access. It cannot have the role Owner.
- It works only with keys: API keys, and S3 access keys for one bucket.
- **Each key ends at a date.** The start value is 90 days. The maximum is 366 days, and an organization can set a lower one. "Never" is not possible, and the database refuses a key of a service account without a date. A leaked key that nobody watches is the usual accident with automation.
- A lower maximum counts for new keys and for rotations. Keys that exist keep their date.
- Only owners set the maximum (`org.security.manage`, signed in during the last hour). Someone who makes keys must not be able to lift the limit on them.
- **Rotation** gives a new secret and a new end date. The old secret keeps working for 24 hours, or for the time chosen with this rotation, from none to seven days. It never works longer than it would have without the rotation. A key has at most two secrets, so a new rotation ends the previous old secret at once, even if its seven days have just begun. The key shows the end of the old secret as `previous_secret_expires_at`, or `null` if none works.
- **Revoking** ends a key and its old secret at once.
- A key can be limited to one project or one bucket.
- **Disabling** a service account stops all its keys at once and keeps them. Enabling it lets them work again, but not those that were revoked or have ended. A disabled account gets no new key and no rotation. Disabling is like revoking every key, so `service_account:manage` is enough, however strong the account is. Enabling needs everything that the account can do.
- **A signed URL ends with the key that made it.** This holds for `POST …/presign` with any API key, also with a key of a person. The [section below](#signed-urls-made-with-a-key) has the rules.
- Deleting a service account ends its keys at once. Its share links stay and then have no owner, and those of a disabled account stay too.
- `GET /me` and `GET /orgs` answer `403` `service_account_key`, because they are about a person.
- Prefer short keys. A key made for a week or a day needs no other setting and causes no notice at 14 days. Parcel has no exchange of a CI system's own token for a short key yet. That would remove stored keys, and is a feature of its own.

**Before a key ends,** at 14 and at 3 days, two things happen:

- The audit log gets `api_key.expires_soon` or `s3_key.expires_soon`, with the account and the number of days.
- The key appears in the notices of everyone with `service_account:manage`. This includes people who are weaker than the account and cannot rotate its key. They see the account and its keys in the lists anyway, and can tell someone in time. Each person marks notices as seen for themselves, and the list counts the `unseen` ones of the caller.

A key that was made for less than 14 or 3 days skips that notice. Rotating or revoking the key ends its notice, and a disabled account causes none. The key lists have `expires_soon`, which is true for a working key in its last 14 days.

**S3 access keys of a service account** use the same signature check, secrets and list as those of people, with tighter limits:

- Each is for exactly one bucket.
- It can be for one prefix in it. A prefix ends with `/`, so `team-a/` does not also cover `team-abc/`.
- It has one or more of four scopes: `object:list`, `object:read`, `object:write` and `object:delete`. Listing is separate from reading here. In an S3 key of a person, `object:read` still covers both.
- Its end, the maximum, the notices, rotation, revoking and disabling work as for API keys. Rotation gives a new access key ID too, because S3 clients keep both.
- Making one needs the scopes of the caller, as rule 4 says, and the account must have them in this project. Afterwards each request counts what the account may do at that moment, so the key never does more than its account.

| S3 operation | Scope | Where the prefix is checked |
| --- | --- | --- |
| `ListObjects`, `ListObjectsV2` | `object:list` | The `prefix` of the request must begin with it |
| `ListMultipartUploads` | `object:write` and `object:list` | The `prefix` of the request must begin with it |
| `GetObject`, `HeadObject`, `GetObjectTagging` | `object:read` | Key |
| `PutObject`, and all multipart operations on one key | `object:write` | Key |
| `CopyObject`, `UploadPartCopy` | `object:write`, and `object:read` for the source | Key and source key |
| `DeleteObject` | `object:delete` | Key |
| `DeleteObjects` | `object:delete` | Each key in the body, one by one |
| `HeadBucket`, `GetBucketLocation`, `GetBucketVersioning`, `CreateBucket` for a bucket that exists | Any | They show no key |
| `ListBuckets` | Not possible | |

Presigned URLs pass the same checks when they are used, with the key as it is then. A read also needs `shares.create` in the role of the account, as for people.

### Signed URLs made with a key

Before this record, a signed URL of the REST API worked until it expired, whatever happened to the key that made it. A key that ends in an hour could make a URL for seven days. That does not go together with immediate revocation and a longest lifetime.

- A URL never ends later than the key that made it. If `expires_in_seconds` asks for more, `expires_at` in the answer is the end of the key.
- The URL names the key in the parameter `signer`, and the signature covers it. The value is the public start of the token, as in the list of keys. It is no secret, like the access key ID in a presigned S3 URL.
- At each use, Parcel looks up the key as if it signed in. The URL answers `403` `signature_revoked` when the key was revoked or has ended, when its service account or person is disabled or gone, or when they may no longer do in this bucket what the URL does. `GET` needs `object:read` and `shares.create`, and `PUT` needs `object:write`, in the key and in the role.
- The token has a new start after a rotation. So a URL made with the old secret works as long as the old secret does. Otherwise a leaked secret could still open files after it was replaced. Presigned S3 URLs behave in the same way, because the access key ID changes too.
- An upload through such a URL is in the audit log as `object.upload` by "Signed URL", with the ID, the name and the public start of the key in `used_key`. A download writes no event, like every other download in Parcel: anyone with the URL could fill the log. `object.presign` says which key made the URL, for which file and until when.
- Using such a URL counts as use of the key: `last_used_at` changes, at most once a minute, like for a request with the key itself. So a key whose URLs are still in use does not look unused.
- A URL that stopped because an account was disabled, or because a right was taken away, works again when that is undone and the URL has not expired.
- A URL made in the web app, with a session, does not name anyone and works until it expires. So does a URL that a key made before this version, for at most seven days after the update.

### Who may do what

There are four new permissions. Admin and Owner have them. `object:list` is only a scope of S3 access keys and cannot be in a role.

| Permission | Allows | In a project |
| --- | --- | --- |
| `role:manage` | Create, change and delete custom roles | – |
| `team:manage` | Create, change and delete teams, add and remove their members | – |
| `project:grant` | Give, change and remove access to a project | ✅ |
| `service_account:manage` | Create, change and delete service accounts, make, rotate and revoke their keys | – |

- `member:read` shows roles, teams, service accounts and who has access to a project. `api_key:read` shows the keys of service accounts, never the secrets.
- **`api_key:read` and `audit:read` show where keys and events belong in the whole organization**, also in projects that the reader cannot open: the ID of the project and the bucket and the prefix of an S3 key, and in the audit log the names of projects, buckets and files too. Whoever looks after keys has to see all of them to revoke them, and a list that hides some would make them believe that there are no others. Neither permission opens anything in those projects. No built-in role is affected, because those with one of the two reach all projects anyway. Give them in a custom role only to people who may know these names.
- `api_key:revoke` is enough to revoke a key of a service account.
- `project:grant` works through project access too. So a custom role with it makes someone the lead of one project.

### Nobody gets more than they have

1. **Give, change or take away only what you have yourself.** Giving a role, changing it, or removing it from someone needs every permission in it. For project access, the permissions that count in a project are compared with the caller's own permissions in that project.
2. **Changing a role** needs all permissions that it had before and has afterwards. So nobody can add a permission to their own role that they do not have, and nobody can weaken a stronger role.
3. **Whoever holds project access counts with all of it.** Adding someone to a team, removing them, deleting the team, changing a service account, making a key for it, or removing a member from the organization needs everything that the team, account or member can do, in each of their projects. Leaving the organization is always allowed.
4. **A key has only scopes that its maker has at that moment**, also a key of a service account. If the account gets a stronger role later, an old key does not become stronger than its maker was. Rotating a key needs its scopes again, because the caller sees the new secret.
5. **Nobody gives themselves project access.** They could only give what they have already, and it would stay after their team or role was taken away.
6. **The last owner stays**, as before.
7. **Only `team:manage` makes a lead or removes one.** A lead can step down.

Rules 1 to 5 and 7 are checked again under the lock of the organization, with the rights that the caller has then. So a request that began before a demotion does not finish after it.

**Leaving ends every key.** When a member leaves or is removed, their API keys and their S3 access keys are revoked. Before this, the S3 keys only failed the check of membership and worked again if the person came back ([#63](https://github.com/LunarLabsLLC/Parcel/issues/63)).

**Service accounts** have further limits:

- No key of a person can manage roles, teams, project access or members. A key of a service account can, if both its role and its scopes say so: `member:manage`, `role:manage`, `team:manage` and `project:grant`.
- No key can ever have `service_account:manage`, `api_key:create`, `api_key:revoke`, `shares.settings.manage`, `org:delete`, `org.security.manage` or `quota:manage` ([ADR 0011](0011-organization-quotas.md#who-sets-a-limit)). A leaked key cannot make itself permanent.
- **A service account cannot change its own access:** not its account or keys, no role that it has itself, and no project access of any service account.
- Rule 1 compares with the scopes of the key. Built-in roles from Developer up have `api_key:create`, so a service account can never give one to anybody or take one away.
- Only people send invitations, because an invitation works only as long as the person who sent it could still send it.

### API

Everything is below `/orgs/{org}`.

| Path | Methods | Permission |
| --- | --- | --- |
| `/roles` | `GET`, `POST` | `member:read`, `role:manage` |
| `/roles/{role_id}` | `PATCH`, `DELETE` | `role:manage` |
| `/teams`, `/teams/{team_id}` | `GET`; `POST`, `PATCH`, `DELETE` | `member:read`; `team:manage` |
| `/teams/{team_id}/members`, `…/{user_id}` | `GET`; `PUT`, `DELETE` | `member:read`; `team:manage` |
| `/teams/{team_id}/members/{user_id}` | `PATCH` with `lead` | `team:manage`; a lead only to step down |
| `/teams/{team_id}/projects` | `GET` | `team:manage` |
| `/members/{user_id}/access` | `GET` | `member:read` |
| `/projects/{project}/access`, `…/{access_id}` | `GET`; `POST`, `PATCH`, `DELETE` | `member:read` or `project:grant`; `project:grant` |
| `/service-accounts`, `…/{service_account_id}` | `GET`; `POST`, `PATCH`, `DELETE` | `member:read`; `service_account:manage`, signed in |
| `/service-accounts/{service_account_id}/projects` | `GET` | `service_account:manage`, signed in |
| `/service-accounts/{service_account_id}/keys` | `GET`, `POST` | `api_key:read`; `service_account:manage`, signed in |
| `…/keys/{api_key_id}/rotate` | `POST` | `service_account:manage`, signed in |
| `…/keys/{api_key_id}` | `DELETE` | `service_account:manage` or `api_key:revoke`, signed in |
| `/service-accounts/{service_account_id}/s3-keys`, `…/{s3_key_id}`, `…/rotate` | `GET`, `POST`; `DELETE`; `POST` | The same as for `keys` |
| `/service-accounts/{service_account_id}/disable`, `…/enable` | `POST` | `service_account:manage`, signed in |
| `/service-account-settings` | `GET`; `PUT` | `member:read`; `org.security.manage`, signed in during the last hour |
| `/key-notices`, `/key-notices/seen` | `GET`; `POST` | `service_account:manage`, signed in |

The lead of a team can use these without the permission in the table: `GET /teams`, which then shows only the teams that they lead; `GET` and `PATCH` of the team; `GET` of its members and projects; and `PUT` and `DELETE` of a member. The contract marks them with `x-parcel-team-lead`.

A project in an answer has `permissions`: what the caller can do in it. `GET /me` keeps the permissions of the organization role only, so the web app has to read those of the project inside a project.

`GET /members/{user_id}/access` names the source of each entry: direct, or through a team. The caller puts the permissions of the organization role and the entries together. It does not say for one permission which of them give it. That is a follow-up and not part of this version.

### Audit

Each change writes one event in the same transaction, with the state before and after.

| Subject | Events |
| --- | --- |
| Roles | `role.create`, `role.update`, `role.delete` |
| Teams | `team.create`, `team.update`, `team.delete`, `team.member_add`, `team.member_remove`, `team.lead_add`, `team.lead_remove` |
| Project access | `project_access.create`, `project_access.update`, `project_access.delete` |
| Service accounts | `service_account.create`, `service_account.update`, `service_account.disable`, `service_account.enable`, `service_account.delete`, `service_account.settings_update` |
| Keys | `api_key.create`, `api_key.rotate`, `api_key.revoke`, `api_key.expires_soon`, and the same four for `s3_key`, with the service account in the details |

What a service account does has the new actor type `service_account` with its ID and name. The details name the key.

### Limits

| What | At most |
| --- | --- |
| Custom roles in an organization | 50 |
| Teams in an organization | 100 |
| Members in a team | 500 |
| Service accounts in an organization | 100 |
| Working API keys of a service account | 10 |
| Working S3 access keys of a service account | 10 |
| Teams, members and service accounts with access to one project | 200 |
| Projects of one team, member or service account | 200 |

More answers `409` `limit_reached`. The limits are counted under the lock, so parallel requests cannot pass them. The last two bound the work of the authorizer and of rule 3.

### Order of locks

[ADR 0009](0009-sign-on.md#two-things-at-the-same-moment) locks the provider, then the account, then what belongs to a sign-in. The organization comes after the account, because accepting an invitation adds a member inside a sign-in:

```text
provider → account → organization → everything inside it (keys last)
```

- Every change to roles, members, teams, project access and service accounts, every new key, and every rotated key of a service account, first locks the organization. One change at a time is enough for work that is this rare, and it leaves no order among teams, roles and accounts to get wrong.
- None of the new tables points to `users`. Such a foreign key would lock the account after the organization, which is the wrong order. Who made something is in the audit log.
- A new key of a person takes the lock since #63. Otherwise someone could make a key while they are being removed, and it would work again when they come back.
- A service account that makes, changes or revokes a share link locks its own row first, and then the bucket or the link. If the account is gone by then, the answer is `401`.
- Deleting a service account locks its row, then the buckets of all links that it made or revoked, in the order of their IDs, and only then the links. Whoever deletes a file or a bucket locks the bucket first too. So making, changing and revoking links, and deleting files and buckets, wait for the deletion or the deletion for them, and PostgreSQL has to end none of them.
- The task that writes the notices locks only the keys that are due, and skips those that somebody holds.
- Accepting an invitation takes a shared lock on the organization before it uses the invitation, and then reads the invitation again. So it waits for a change that is running, and the change waits for it. If the invitation was sent again or revoked meanwhile, the old link answers `404` `invitation_invalid`. A role with an open invitation cannot be deleted.

### Migration

Migration `0014` only adds tables, columns and constraints. No member, role, invitation or key changes.

- Members keep their role, and nobody has project access at first. The formula then gives the same result as before.
- Admin and Owner get the four new permissions at the next start, like every change of the built-in roles. No permission is taken away from anyone.
- Existing keys do not get the new permissions, because no key of a person can have them.
- Parcel had no way to make a role before, but someone can have made one by hand in the database. Such a role never stops the update, and its permissions stay. If it has the key of a built-in role, also `project-member`, it gets a new key. If several roles of one organization have the same name, whatever its case, the oldest keeps it and the others get the first eight characters of their ID added. They can be renamed afterwards.
- Migration `0015` revokes the S3 access keys of people who are no longer members. They did not work any more, but would have come back with the person.
- Migration `0016` adds the version of a role, leads, the maximum for keys, the notices, S3 access keys for service accounts and the disabled state. No access changes with it.
- `404` in place of `403` for a project that someone was not given is new. It changes only answers that refuse something.
- `POST /invitations` now needs a session. Keys could not use it before either; only the error changes, from `permission_denied` to `session_required`.

## Alternatives

| Option | Why not |
| --- | --- |
| Service accounts as rows in `users` | Little code, but every sign-in, reset and look-up would have to exclude them. One forgotten place would give a robot a session |
| Service accounts in teams | The rule that they never change their own access would then also have to cover teams |
| Teams with an organization role | Two sources for organization rights, and the last owner would be hard to define |
| Deny rules | "Why can this person see that?" gets no short answer |
| A finer lock for each table | More orders to get right, and nothing to gain for changes that are this rare |
| Checking limits with triggers | Hidden rules in the database, where the lock already does it |
| Permissions of a role copied to each member | Faster to read, but a change could miss someone |
| `team:manage` that counts in one team only | A second kind of place where a role counts, and a lead could then get more through a custom role. A mark on the membership can only mean one thing |
| `object:list` as a permission of roles | Every role that reads files would need it, and existing roles and keys would lose their lists |
| S3 access keys of a service account for a whole project | More than a key needs to reach. A second bucket gets a second key |
| A prefix that may end anywhere | S3 itself allows it, but `team-a` then covers `team-abc/` too. It can be allowed later without breaking a key |
| Notices worked out from the end date, not stored | The audit log needs to know what was announced already, and both should say the same |
| `If-Match` with an ETag for roles | Parcel's other checks of this kind send the time of the version in the body |

## Consequences

- A person can have access through a role, a team and directly. Taking away one does not take away the others.
- Someone with `project:grant` can give access to a team that they are in, and someone with `team:manage` can join a team whose access they have. Both only repeat what they have at that moment, but it stays when their role gets smaller. So look at their teams after a demotion.
- Someone with little access in the organization but project access can make API keys only for these projects, and only if their organization role has `api_key:create`.
- An S3 access key without a project can list all buckets only if the organization role of its creator can read buckets.
- Someone with the role Project Member cannot make API keys, and cannot look up members to give them access. A custom role with `api_key:create` or `member:read` can.
- A lead who cannot read members needs the ID of a person to add them, because the list of members needs `member:read`.
- An S3 client that begins with `ListBuckets` does not work with a key of a service account. It has to name its bucket.
- Names of buckets and projects are unique in an organization. Someone who cannot see a project can learn from a refused name that it is taken.
- Two service accounts, or two people, who can both give project access can give each other what each of them has. They cannot get more than both have together.
- Creating a project gives nobody access to it. Someone whose role has `project:create`, but no permission that counts in a project, creates a project (`201`), does not find it in the list and gets `404` for it. Someone with `project:grant` there can give them access. A custom role with `project:create` should have `project:read` too.
- Changing a role changes it for everyone who has it, at once.

## Decisions of the owner

The first version of this record asked five questions. The owner answered them on 2026-12-28, and the sections above follow the answers.

| Question | Decision |
| --- | --- |
| Should owners be able to put `org:delete` and `org.security.manage` in a custom role? | Unchanged: both "stay Owner-only and can never go in a custom role" |
| Is one year the right longest life for a key of a service account, and should "never" exist? | "Default 90-day expiry, with a configurable maximum of 366 days", an organization setting and no "never". A notice in the app and an audit event 14 and 3 days before the end. "Rotation with overlapping validity", 24 hours by default and at most 7 days. "Immediate revocation" and last use. "Prefer short-lived credentials wherever supported" |
| Should there be a built-in role for members who see only the projects they are given? | "New built-in role, Project Member: these members discover and access only the projects explicitly given to them, plus the resources those grants authorize. Deny by default." No other project in any list, count or search, and `404`, not `403` |
| Should service accounts get S3 access keys? | Yes, scoped "by bucket, by prefix within a bucket, and by operation: read, list, write and delete, as separate scopes", with the same end, notices and rotation, revoking and audit. "The scope can never exceed the service account's own project access" |
| Should a team have a lead who can manage only this team? | "Optional Team Lead role, per team": members and details of their own team. No organization security, no more rights for themselves or anyone, no project access beyond their own, no other teams or projects, and no new leads without `team:manage` |

An invitation cannot name a team yet.

## Evidence

The [threat model](../security/threat-model.md#2-unauthorized-object-access) lists the tests. They run against the API, on Postgres 16 and 18.

- **Every route.** The tests in `isolation_test.go` read the route table of the server, so they call each new route as an outsider, with each role and with each single scope, also with keys of a service account.
- **Every S3 operation.** `TestScopesOfS3KeysOfServiceAccounts` sends each operation with each of the 15 combinations of the four scopes, signed in the header and presigned. `TestPrefixOfAnS3Key` tries to leave a prefix through keys, lists, copy sources, parts of uploads and `DeleteObjects`.
- **At the same moment.** `access_races_test.go` holds the lock of the organization, starts the requests, changes something and lets them go. It covers a demotion during each of 23 changes, a role that grows before it is given, the limits, two owners who go at once, and a role, a member or an account that disappears or is disabled. `TestLeadingATeamIsNoWayToMoreAccess` does the same with someone who stops being a lead.
- **Do the tests notice a missing check?** For the first version, each of 100 changes removed or weakened one check in the code, the database or the routes. The first pass showed five gaps in the tests, among them that nothing covered two owners leaving at once. For the decisions of the owner, 88 more changes did the same with the new checks. They showed three gaps: who has a role in another organization, counted in two ways, and access in another organization. For the fixes after the first review, 53 changes did it again and showed three gaps: an inviter who loses the right while the invitation is accepted, a role in one project that counts as one for all, and the name of what is gone. For the fixes after the second review, 16 changes showed two gaps: the order of the locks when a service account goes, and the use of a key that counts for another one. With the tests added for the gaps, each change makes at least one test fail.
- **Reviews.** [Review 1](../design/reviews/opus-roles-review-1.md) covers this version up to `95c8f7d`: go, no must-fix. [Review 2](../design/reviews/opus-roles-review-2.md) checked the fixes at `bedb607`: go, no must-fix. Each fix in the code has a test that failed before. `TestAServiceAccountGoesWhileItsKeyMakesLinks` and `TestAcceptingAnInvitationWhileItIsSentAgain` repeat the two deadlocks. `TestCountsLeaveOutHiddenProjects` reads the numbers with a custom role and with a key of a service account. `TestASignedURLStopsWithTheKeyThatMadeIt` stops a URL in each way that this record names. Review 2 found one more deadlock, which `TestAServiceAccountGoesWithTheFileOfItsLinks` repeats. Its fix, the key in the audit log of a signed upload and the last use of a key came after review 2.
- **Migration.** `TestNobodysAccessChangesWithTheRolesMigration` upgrades a database with members, roles, invitations and keys, and compares them. `TestS3KeysOfFormerMembersAreRevoked` covers migration `0015`, and `TestRolesMadeByHandDoNotStopTheUpgrade` roles made by hand.
- **Speed.** Measured on one sandbox with 2,000 members, 1,000 projects, 100 teams of 500 and 18,000 entries of project access, for someone in about 40 teams: the part for project access adds 0.3 to 0.7 ms to the query of the authorizer. The list of projects takes 22 to 24 ms. This is no load test, and it was measured before Project Member, leads and S3 access keys for service accounts.
