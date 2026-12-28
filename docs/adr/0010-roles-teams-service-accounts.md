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
- To limit someone to some projects, give them an organization role without `project:read` and add project access.
- The authorizer adds this up in its one query, at every request. Nothing is cached, so a change works with the next request.

### Custom roles

A custom role is a named set of the existing permissions. It belongs to one organization.

- The four built-in roles stay, come from the code, and cannot be changed or deleted.
- Every custom role has `org:read`, because nobody can open the organization without it.
- `org:delete` and `org.security.manage` cannot be in a custom role. Only owners have them, as [ADR 0009](0009-sign-on.md#requiring-it-in-an-organization) says.
- A name is used once in an organization, whatever its case, and cannot be that of a built-in role. The key of a custom role is `custom-` and its ID, so it never looks like `owner`.
- A role in use cannot be deleted. Members, open invitations, service accounts and project access count as use.
- An owner is only who has the built-in role Owner. A custom role with many permissions does not count for the last owner.

### Teams

A team is a named group of members. It has no rights of its own until it gets access to a project.

- Only people are in teams. A service account gets its project access directly.
- Someone who leaves the organization leaves its teams and loses their project access. The database does this with foreign keys.
- A team cannot have a role in the whole organization. A member has one organization role, so "why can this person do that?" keeps a short answer.

### Service accounts

A service account is an actor that is not a person. It belongs to one organization and stays when people leave.

- It has its own table and is no row in `users`. A session, a password, a passkey or a provider needs a row there, so the database itself rules out that a service account signs in.
- It has one organization role, and can have project access. It cannot have the role Owner.
- It works only with API keys. S3 access keys are not offered yet.
- **Each key ends at a date**, at most 366 days ahead. "Never" is not possible, and the database refuses a key of a service account without a date. A leaked key that nobody watches is the usual accident with automation.
- **Rotation** gives a new secret and a new end date. The old secret can keep working for up to seven days, as for other keys. Two keys at the same time work too.
- A key can be limited to one project or one bucket.
- Deleting a service account ends its keys at once. Its share links stay and then have no owner.
- `GET /me` and `GET /orgs` answer `403` `service_account_key`, because they are about a person.

### Who may do what

There are four new permissions. Admin and Owner have them.

| Permission | Allows | In a project |
| --- | --- | --- |
| `role:manage` | Create, change and delete custom roles | – |
| `team:manage` | Create, change and delete teams, add and remove their members | – |
| `project:grant` | Give, change and remove access to a project | ✅ |
| `service_account:manage` | Create, change and delete service accounts, make, rotate and revoke their keys | – |

- `member:read` shows roles, teams, service accounts and who has access to a project. `api_key:read` shows the keys of service accounts, never the secrets.
- `api_key:revoke` is enough to revoke a key of a service account.
- `project:grant` works through project access too. So a custom role with it makes someone the lead of one project.

### Nobody gets more than they have

1. **Give, change or take away only what you have yourself.** Giving a role, changing it, or removing it from someone needs every permission in it. For project access, the permissions that count in a project are compared with the caller's own permissions in that project.
2. **Changing a role** needs all permissions that it had before and has afterwards. So nobody can add a permission to their own role that they do not have, and nobody can weaken a stronger role.
3. **Whoever holds project access counts with all of it.** Adding someone to a team, removing them, deleting the team, changing a service account, making a key for it, or removing a member from the organization needs everything that the team, account or member can do, in each of their projects. Leaving the organization is always allowed.
4. **A key has only scopes that its maker has at that moment**, also a key of a service account. If the account gets a stronger role later, an old key does not become stronger than its maker was. Rotating a key needs its scopes again, because the caller sees the new secret.
5. **Nobody gives themselves project access.** They could only give what they have already, and it would stay after their team or role was taken away.
6. **The last owner stays**, as before.

Rules 1 to 5 are checked again under the lock of the organization, with the rights that the caller has then. So a request that began before a demotion does not finish after it.

**Service accounts** have further limits:

- No key of a person can manage roles, teams, project access or members. A key of a service account can, if both its role and its scopes say so: `member:manage`, `role:manage`, `team:manage` and `project:grant`.
- No key can ever have `service_account:manage`, `api_key:create`, `api_key:revoke`, `shares.settings.manage`, `org:delete` or `org.security.manage`. A leaked key cannot make itself permanent.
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
| `/teams/{team_id}/projects` | `GET` | `team:manage` |
| `/projects/{project}/access`, `…/{access_id}` | `GET`; `POST`, `PATCH`, `DELETE` | `member:read` or `project:grant`; `project:grant` |
| `/service-accounts`, `…/{service_account_id}` | `GET`; `POST`, `PATCH`, `DELETE` | `member:read`; `service_account:manage`, signed in |
| `/service-accounts/{service_account_id}/projects` | `GET` | `service_account:manage`, signed in |
| `/service-accounts/{service_account_id}/keys` | `GET`, `POST` | `api_key:read`; `service_account:manage`, signed in |
| `…/keys/{api_key_id}/rotate` | `POST` | `service_account:manage`, signed in |
| `…/keys/{api_key_id}` | `DELETE` | `service_account:manage` or `api_key:revoke`, signed in |

A project in an answer has `permissions`: what the caller can do in it. `GET /me` keeps the permissions of the organization role only, so the web app has to read those of the project inside a project.

### Audit

Each change writes one event in the same transaction, with the state before and after.

| Subject | Events |
| --- | --- |
| Roles | `role.create`, `role.update`, `role.delete` |
| Teams | `team.create`, `team.update`, `team.delete`, `team.member_add`, `team.member_remove` |
| Project access | `project_access.create`, `project_access.update`, `project_access.delete` |
| Service accounts | `service_account.create`, `service_account.update`, `service_account.delete` |
| Keys | `api_key.create`, `api_key.rotate`, `api_key.revoke`, with the service account in the details |

What a service account does has the new actor type `service_account` with its ID and name. The details name the key.

### Limits

| What | At most |
| --- | --- |
| Custom roles in an organization | 50 |
| Teams in an organization | 100 |
| Members in a team | 500 |
| Service accounts in an organization | 100 |
| Working keys of a service account | 10 |
| Teams, members and service accounts with access to one project | 200 |
| Projects of one team, member or service account | 200 |

More answers `409` `limit_reached`. The limits are counted under the lock, so parallel requests cannot pass them. The last two bound the work of the authorizer and of rule 3.

### Order of locks

[ADR 0009](0009-sign-on.md#two-things-at-the-same-moment) locks the provider, then the account, then what belongs to a sign-in. The organization comes after the account, because accepting an invitation adds a member inside a sign-in:

```text
provider → account → organization → everything inside it (keys last)
```

- Every change to roles, members, teams, project access and service accounts, and every new or rotated key of a service account, first locks the organization. One change at a time is enough for work that is this rare, and it leaves no order among teams, roles and accounts to get wrong.
- None of the new tables points to `users`. Such a foreign key would lock the account after the organization, which is the wrong order. Who made something is in the audit log.
- Accepting an invitation does not take this lock, but its foreign keys wait for it. A role with an open invitation cannot be deleted, so the two never get in each other's way.

### Migration

Migration `0014` only adds tables, columns and constraints. No member, role, invitation or key changes.

- Members keep their role, and nobody has project access at first. The formula then gives the same result as before.
- Admin and Owner get the four new permissions at the next start, like every change of the built-in roles. No permission is taken away from anyone.
- Existing keys do not get the new permissions, because no key of a person can have them.
- If someone made a role by hand in the database with the key of a built-in role, it gets a new key. Its permissions stay.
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

## Consequences

- A person can have access through a role, a team and directly. Taking away one does not take away the others.
- Someone with `project:grant` can give access to a team that they are in, and someone with `team:manage` can join a team whose access they have. Both only repeat what they have at that moment, but it stays when their role gets smaller. So look at their teams after a demotion.
- Someone with little access in the organization but project access can make API keys only for these projects, and only if their organization role has `api_key:create`.
- An S3 access key without a project can list all buckets only if the organization role of its creator can read buckets.
- Names of buckets and projects are unique in an organization. Someone who cannot see a project can learn from a refused name that it is taken.
- Two service accounts, or two people, who can both give project access can give each other what each of them has. They cannot get more than both have together.
- Changing a role changes it for everyone who has it, at once.

## Open questions

These are decisions about the product. The answer on the right is built until someone decides otherwise.

| Question | Built now |
| --- | --- |
| Should owners be able to put `org:delete` and `org.security.manage` in a custom role? | No |
| Is one year the right longest life for a key of a service account, and should "never" exist? | 366 days, no "never" |
| Should there be a built-in role for members who see only the projects they are given? Viewer reads all projects | No. A custom role does it |
| Should service accounts get S3 access keys? | Not yet, only API keys |
| Should a team have a lead who can manage only this team? | No. `team:manage` covers all teams |

## Evidence

The [threat model](../security/threat-model.md#2-unauthorized-object-access) lists the tests. They run against the API, on Postgres 16 and 18.

- **Every route.** The tests in `isolation_test.go` read the route table of the server, so they call each new route as an outsider, with each role and with each single scope, also with keys of a service account.
- **At the same moment.** `access_races_test.go` holds the lock of the organization, starts the requests, changes something and lets them go. It covers a demotion during each of 19 changes, a role that grows before it is given, the limits, two owners who go at once, and a role, a member or an account that disappears.
- **Do the tests notice a missing check?** Each of 100 changes removed or weakened one check in the code, the database or the routes. The first pass showed five gaps in the tests, among them that nothing covered two owners leaving at once. With the tests added for them, each of the 100 changes makes at least one test fail.
- **Migration.** `TestNobodysAccessChangesWithTheRolesMigration` upgrades a database with members, roles, invitations and keys, and compares them.
- **Speed.** Measured on one sandbox with 2,000 members, 1,000 projects, 100 teams of 500 and 18,000 entries of project access, for someone in about 40 teams: the part for project access adds 0.3 to 0.7 ms to the query of the authorizer. The list of projects takes 22 to 24 ms. This is no load test.
