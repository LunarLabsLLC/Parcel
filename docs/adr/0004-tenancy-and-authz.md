# ADR 0004: Tenancy and authorization

- Status: accepted. The core is implemented. Teams, custom role editing, project-level membership and service accounts are designed here and not built yet.
- Date: 2026-12-27

## Context

One Parcel instance serves several organizations that must not see each other. A mistake in one handler must not be enough to break that.

## Decision

### Ownership

```text
organization ── membership ── user
     │               └── role ── permissions
     ├── project ── bucket ── object
     │        └── repositories, zones, releases (later)
     ├── API key
     └── audit event
```

- Everything a tenant owns carries `organization_id`. Child tables use compound foreign keys such as `(bucket_id, organization_id)`, so the database itself refuses a row that points into another organization.
- Every account gets a personal workspace, which is an organization with one member that cannot be shared.
- Paths show the whole chain: `/orgs/{org}/projects/{project}/buckets/{bucket}/…`. Each part is resolved inside the one before it.

### One place decides

A route cannot exist without an access rule. Registration requires one of: public, signed in, instance administrator, or a list of permissions inside an organization. A route without a rule stops the server at startup.

`authz.Authorizer.Authorize` then runs one query that joins membership, role, project and bucket, and returns a grant with verified IDs. Handlers use those IDs, never the text from the URL.

- Not a member, or the resource is in another organization: `404`. The response does not reveal that it exists.
- Member without the permission: `403` that names the permission.
- Member of a suspended organization: `403 organization_suspended`.

### Permissions and roles

A permission is `area:action`, for example `object:write`. Built-in roles contain each other:

| Role | Adds |
| --- | --- |
| Viewer | Read the organization, members, projects, buckets and objects |
| Developer | Write and delete objects; create and change projects and buckets; create API keys |
| Admin | Delete projects and buckets; manage members and every API key; read the audit log; rename the organization |
| Owner | Delete the organization |

Rules that hold for every role:

1. Nobody can give, change or remove a role that has permissions they lack themselves.
2. An organization always keeps at least one owner.
3. Leaving is always allowed, except for the last owner.
4. An invitation works only while the person who sent it could still send it.

Built-in roles come from the code and are synchronized at startup. Custom roles use the same table with an organization ID. The checks already treat both the same way; what is missing is the API to edit them.

### API keys

A key looks like `pcl_<prefix>_<secret>`. Parcel stores the prefix and a SHA-256 hash. The secret has 256 random bits, so a slow password hash would add cost and no safety.

A key's rights are recalculated on every request:

```text
scopes of the key ∩ current permissions of its creator ∩ permissions a key may ever have
```

- Demoting or removing the creator takes effect at once.
- A key can never delete an organization, manage members, or create, rotate or revoke keys. A leaked key cannot make itself permanent.
- A key can be limited to one project. It then gets `404` for everything outside that project, including organization settings.
- Expiry must be chosen when the key is created. "Never" is possible and has to be explicit.
- Rotation gives a new secret. The old one can keep working for up to seven days.

### S3 access keys

The [S3 endpoint](../storage/s3-compatibility.md#parcel-as-a-server) has its own keys, because Signature Version 4 needs the secret itself and Parcel keeps only hashes of API keys.

| | API key | S3 access key |
| --- | --- | --- |
| Accepted by | The REST API | The S3 endpoint |
| Stored | SHA-256 hash | Encrypted with AES-256-GCM, with a key derived from `PARCEL_SECRET_KEY`. The key's ID is part of the encryption, so a secret copied to another row is unreadable |
| Scopes | Everything a key may have | `bucket:read`, `object:read`, `object:write`, `object:delete` |
| Limit | One project | One project or one bucket |
| Rotation | Yes, with a grace period | No. Clients hold two keys at once more easily than one key has two secrets |

The formula is the same, and the same authorizer decides. Revoking a key deletes its secret.

- Someone with the database alone cannot sign requests. Someone with the database and `PARCEL_SECRET_KEY` can.
- A [presigned URL](../storage/s3-compatibility.md#presigned-urls) carries the rights of its key and ends with it. Parcel checks the key, the rights of its creator and the sharing policy each time it is used.
- After a change of `PARCEL_SECRET_KEY`, Parcel encrypts the secrets again at the next start, as long as the old key is in `PARCEL_SECRET_KEY_PREVIOUS`. Without it, S3 access keys and attached buckets stop working and have to be set up again.

### Service accounts (planned)

Today a key depends on a person. A service account will be an actor without a password that belongs to the organization, has a role like a member, and owns keys. The formula above stays the same with the service account as the creator. Until then, use a dedicated user for automation that must outlive staff changes.

### Teams and project membership (planned)

A team is a named group of members. A grant will connect a member, team or service account to a role on the organization or on one project:

```text
permissions(actor, project) = organization role ∪ project grants of the actor ∪ project grants of the actor's teams
```

Grants only add permissions. There are no deny rules, because "why can this person see that?" must have a short answer. Restricting someone means giving them a smaller organization role.

### Sessions

A session is a random 256-bit token in an `HttpOnly`, `SameSite=Lax` cookie, stored as a hash. On HTTPS the cookie has the `__Host-` prefix. Sessions end after 7 days without use or 14 days in total. Changing the password ends every other session. Requests from other sites that change something are refused by checking `Sec-Fetch-Site` and `Origin`.

### Single sign-on (planned)

`user_identities` links an account to an issuer and subject. Sign-in will use the authorization code flow with PKCE, match only on issuer and subject, and never join an existing account by email address alone.

### Audit

Every change writes an audit event in the same transaction, so there is no change without a record. The database refuses updates to audit events.

## Consequences

- Each request costs one or two extra queries. They use primary keys and unique indexes. Caching permissions would delay revocation, so it is not done.
- Role checks happen per organization until project grants exist: a developer can reach every project in the organization.
- Instance administrators have no access to tenant content. The flag grants one thing: the moderation API under `/admin/moderation`, with a sign-in from the last hour and never with a key. There they see the metadata of reported and flagged files, and they can block files and suspend organizations ([ADR 0007](0007-content-moderation.md)).

## Evidence

`backend/internal/httpapi/isolation_test.go` calls every tenant route as an anonymous visitor, as a member of another organization, with another organization's key, with foreign IDs under the caller's own organization, with each role and with each single scope. New routes are covered automatically, because the test reads the server's route table.
