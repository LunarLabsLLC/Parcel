# ADR 0004: Tenancy and authorization

- Status: accepted and implemented. [ADR 0010](0010-roles-teams-service-accounts.md) adds custom roles, teams, access to single projects and service accounts.
- Date: 2026-12-27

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

A session is a random 256-bit token in an `HttpOnly`, `SameSite=Lax` cookie, stored as a hash. On HTTPS the cookie has the `__Host-` prefix. Sessions end after 7 days without use or 14 days in total. Changing the password ends every other session. Requests from other sites that change something are refused by checking `Sec-Fetch-Site` and `Origin`.

### Single sign-on

Sign-in providers belong to the instance, not to an organization. `user_identities` links an account to a person at a provider, and never by email address. [ADR 0009](0009-sign-on.md) has the rules.

### Audit

Every change writes an audit event in the same transaction, so there is no change without a record. The database refuses updates to audit events.

## Consequences

- Each request costs one or two extra queries. They use primary keys and unique indexes. Caching permissions would delay revocation, so it is not done.
- An organization role reaches every project: a developer can change files in all of them. To limit someone to some projects, give them the role Project Member and [access to these projects](0010-roles-teams-service-accounts.md#how-access-adds-up).
- Instance administrators have no access to tenant content. The flag opens the paths under `/admin`, with a sign-in from the last hour and never with a key. Under `/admin/organizations` they see how much each organization stores and set its quotas, without the names of projects, buckets or files ([ADR 0011](0011-organization-quotas.md)). Under `/admin/moderation` they see the metadata of reported and flagged files, and they can block files and suspend organizations ([ADR 0007](0007-content-moderation.md)).

## Evidence

`backend/internal/httpapi/isolation_test.go` calls every tenant route as an anonymous visitor, as a member of another organization, with another organization's key, with foreign IDs under the caller's own organization, with each role and with each single scope. New routes are covered automatically, because the test reads the server's route table. `shares_test.go` covers keys for one bucket: `TestShareXKeyOnlyAddsFilesToItsBucket`. `shareaccess_test.go` covers own and foreign share links, for people, keys and a custom role: `TestShareLinksBelongToTheirOwner`, `TestKeysReachOnlyWhatTheirOwnerCan`. [ADR 0010](0010-roles-teams-service-accounts.md#evidence) lists the tests for roles, teams and service accounts.
