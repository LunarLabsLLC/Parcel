# ADR 0011: Organization quotas

- Status: accepted. The first version limited the bytes of an organization. The [decisions of the owner](#decisions-of-the-owner) widened it, and the sections below follow them.
- Date: 2026-12-28

## Context

A bucket can have a quota, and it holds with parallel uploads. But members set it themselves and can make more buckets, so it does not protect the disk of the operator. The [product requirements](../architecture/prd.md) ask for organization quotas that "hold with parallel uploads across buckets".

A second gap showed up while writing this. An upload in one request is checked before it starts and when it is published, but it holds no room in between. The numbers stay right, but a hundred uploads at once can each put as much on the disk as the quota has left, and stay there for as long as they send. A limit that protects a disk has to count them from the start.

Three more gaps are about people who mean harm. Empty files use no bytes, but each one costs a row in the database and a file in the storage. A person can create organization after organization, each with a fresh quota. And an instance with open registration and no limits lets anyone on the internet fill it.

## Decision

### Two quotas, independent of each other

| Quota | Counts |
| --- | --- |
| Storage, `quota_bytes` | Stored bytes plus reserved bytes |
| Files, `quota_objects` | Stored files plus reserved files |

Each one can be set without the other. An upload has to fit in both.

| What | Storage | Files |
| --- | --- | --- |
| Files in buckets | The size of their current content | 1 each, also an empty file |
| Unfinished multipart uploads | Their parts, until the upload is completed, aborted or ends after seven days | 1 each, from the moment they are created |
| Uploads in one request and copies that are under way | Their [reserved room](#room-for-uploads-that-are-under-way) | 1 each, unless they replace a file |
| Old versions | Parcel keeps none. When it does, each version counts with its bytes and as one file | The same |
| Files of [attached buckets](0002-storage-abstraction.md#attaching-existing-buckets-without-migration) | No. Parcel stores nothing | No |
| Replaced and deleted files that wait for the cleanup, about five minutes | No | No |
| Files that moderation keeps after they were deleted | No. The operator keeps them, not the organization | No |
| Registries and releases | Do not exist yet. They have to count in the same numbers, so that an organization has one limit | The same |

### Who sets a limit

| Limit | Who sets it | Where |
| --- | --- | --- |
| Of the instance, for one organization or personal workspace | An instance administrator, signed in during the last hour and never with a key | `/admin/organizations/{organization_id}/quota` |
| Of the instance, for all others | The operator, in the configuration of the server | See [defaults](#defaults-of-the-instance) |
| Of the organization for itself | `quota:manage` | `/orgs/{org}/quota` |
| Of a project | `quota:manage` | `/orgs/{org}/projects/{project}/quota` |
| Of a bucket | `quota:manage` | The bucket itself, as before |

**`quota:manage` is a new permission. Owner and Admin have it**, and a custom role can have it, under the rules of [ADR 0010](0010-roles-teams-service-accounts.md#nobody-gets-more-than-they-have).

- It belongs to the whole organization and has no effect through project access. Otherwise someone who is Admin of one project could lift the limit that the organization gave this project.
- No key can have it, neither of a person nor of a service account. A stolen key must not be able to raise a limit.
- Until now `bucket:update` was enough for the quota of a bucket, and Developer has that. It is not enough any more: a limit that everyone below it can remove is none. Sending the quota that the bucket already has changes nothing and is still allowed.

The administrator sees names, names of owners without their email addresses, numbers of projects and files, and sizes. They do not see names of projects, buckets or files, and not the limits that an organization sets for itself. This stays as [ADR 0004](0004-tenancy-and-authz.md) says: an administrator has no access to what tenants store.

### How the limits nest

```text
an upload fits  =  it fits in the bucket  and  in the project  and  in the organization

limit of the organization  =  the lower one of: what the instance allows, what its owners set
```

- All levels are checked for every upload, for both quotas. A missing limit always fits. So the lowest limit on the way up decides.
- **Nobody inside an organization can set more than the instance allows.** The answer is `422` `quota_above_instance_limit`, on every level.
- The limits of the buckets may add up to more than the limit of their project, and one alone may be larger than the limit that the owners set for the organization. A limit is no promise of room.
- **If the operator lowers the limit of the instance below a limit inside the organization, nothing inside is changed or refused afterwards.** The lower one applies at once, because all levels are always checked. The higher one stays as it is, takes effect again when the operator raises theirs, and can be sent back unchanged. Only a new value has to be within the limit of the instance.

### Defaults of the instance

| Variable | For | Default |
| --- | --- | --- |
| `PARCEL_ORGANIZATION_QUOTA_BYTES`, `PARCEL_ORGANIZATION_QUOTA_OBJECTS` | Organizations | No limit |
| `PARCEL_PERSONAL_QUOTA_BYTES`, `PARCEL_PERSONAL_QUOTA_OBJECTS` | Personal workspaces | The value for organizations |

- **An organization without a limit of its own follows the default, also when it changes.** The administrator can set another limit for one organization or one personal workspace. `null` goes back to the default.
- There is no "no limit" for one organization while a default exists. A number larger than the disk does the same and is visible as what it is.
- The first version copied the default when an organization was created. Following it is what an operator expects from a default, and it closes the gap for organizations that are older than the variable.
- The values are written to the database when the server starts, so that the checks inside a transaction can read them. If they are different from the last start, the log of the instance gets `instance.quota_update`.

### Open registration needs limits

Open registration and no limits let anyone fill the disk. So **`PARCEL_REGISTRATION=open` opens the registration only if there is a default for storage and for files**, for organizations and for personal workspaces. Since personal workspaces fall back to the value for organizations, two variables are enough.

If one is missing:

- The server starts, and everything else works, including the administration.
- Registration behaves like `invite_only`, everywhere: with a password, with a provider, and in `GET /auth/config`.
- The log says at every start that registration stays closed and which variables are missing.
- `GET /admin/authentication` has the same in `registration`: what is configured, what applies, and the missing variables.

After the operator has added the variables, the next start opens the registration. The first account of a new instance is not affected, it needs the setup token.

### Organizations for each person

A person can create a limited number of organizations: `PARCEL_ORGANIZATIONS_PER_ACCOUNT`, 5 by default. An instance administrator can set another number for one person with `PUT /admin/accounts/{account_id}/organization-limit`, and `null` goes back to the default. The log of the instance gets `account.organization_limit_update`.

- **What counts: organizations that the person created and in which they are still an Owner.** The personal workspace does not count, nobody creates it by hand. An organization that someone joined does not count.
- At the limit, `POST /orgs` answers `409` `organization_limit_reached`.
- The account is locked first and then counted, so requests at the same moment cannot pass the limit together.
- Who created an organization was only in the audit log until now. The migration takes it from there. Where the log does not have it, the organization counts for nobody.
- A lower limit takes nothing away. The person only cannot create more.
- Someone can hand an organization to another person and create a new one. That needs a second account, and with a second account they could create it there.

### One number, not two

The limits of an organization are a row in `organization_quotas`. Every organization has one, from the moment it is created. **The use of an organization or a project is not stored.** It is the sum over its buckets, whose numbers change in the same transaction as the files.

An upload that makes the use grow does this at the end of its transaction:

1. It has locked its bucket already and changed the numbers of the bucket.
2. It locks the row of the organization in `organization_quotas`, if the organization or the project has a limit.
3. It adds up bucket, project and organization in a new statement, and stops if one of them is over a limit.

Uploads to different buckets wait for each other at step 2. Whoever comes second sees the numbers of the first one, because the lock is held until the first has committed. Without a limit nobody waits.

- **A change that needs neither more bytes nor more files always passes**, without the lock: a deletion, a smaller or equally large replacement, an abort, and completing an upload whose room is counted already.
- **Everything else is refused as long as one quota is exceeded, whichever it is.** If an organization has more files than its limit allows, replacing a file with a larger one is refused too, although the number of files stays the same.
- A second counter would have to be right in every place that stores or removes something, and could drift from the first. A sum cannot.

### Room for uploads that are under way

Every upload reserves its room before its bytes reach the storage. Reserved room is part of the use, so parallel uploads cannot promise themselves the same room.

| Upload | Reserves | Gives it back |
| --- | --- | --- |
| Creating a multipart upload | One file | When it is completed, aborted or ends |
| Part of a multipart upload, also with `UploadPartCopy` | Its announced length | When the part fails. An accepted part counts until its upload ends |
| Completing a multipart upload | Nothing. The parts become the file, and parts that the client left out are given back | – |
| Upload in one request, copy, upload through a signed or presigned URL, upload as a share link | Its announced length and one file, less the file it replaces | When it fails. When it is published, the reservation becomes the file |
| The same without an announced length | One file, and room ahead of the bytes that arrived: as much again, and at most 16 MiB. Where that does not fit, only the bytes themselves | The same |

- An upload in one request reserves only where a limit applies, in its bucket, its project or its organization. Elsewhere it would cost a transaction and protect nothing.
- **An empty file reserves one file before it is stored**, like any other. So neither one after the other nor all at once can empty files pass the limit.
- **Replacing a file counts the difference.** Only one upload at a time can count on the room of the old file. A second one that replaces the same file meanwhile needs room for all of its bytes and for one file. Otherwise a hundred replacements of one file would again put a hundred copies on the disk.
- A multipart upload counts as one file even if it will replace one, because until it is completed there are two.
- **A reservation of an upload in one request lasts 15 minutes and is renewed while bytes arrive.** If the server stops in between, a task gives the room back after that. The files left behind are removed by the cleanup of [ADR 0002](0002-storage-abstraction.md#files-are-cleaned-up-through-an-outbox), as before.
- An upload whose client sends nothing for a minute fails, so it cannot outlive its reservation. With the S3 driver, no bytes arrive while Parcel sends the finished file to the storage. If that takes longer than about ten minutes, the reservation can end before it. The upload is then refused at the end if its room is gone.
- A part whose server stops keeps its room until its upload is aborted or ends. This is as before, because the client can go on with that upload.
- The reservation makes sure that there is room. It is not needed for the numbers to be right: publishing checks all limits again for whatever was not reserved.

### A lower limit

A limit can be set below what is stored, on every level:

- Nothing is deleted. Downloads, links and deletions go on.
- New uploads, new parts and new multipart uploads are refused at once, until the use is within the limit again.
- Uploads that have their room may finish. They are counted already, so the use does not grow.

### Refusals

The web app, the REST API and the S3 endpoint store files through the same code, so the same limits hold everywhere. Only the form of the answer differs.

| Full | REST, `507` | S3 |
| --- | --- | --- |
| Storage of the bucket, the project, the organization | `quota_exceeded`, `project_quota_exceeded`, `organization_quota_exceeded` | `403` `QuotaExceeded` |
| Files of the bucket, the project, the organization | `object_quota_exceeded`, `project_object_quota_exceeded`, `organization_object_quota_exceeded` | `403` `QuotaExceeded` |

- The message names what is full and has no numbers, because someone with an upload key, or only a signed URL, gets it too. In S3 it is the same message.
- Amazon S3 has no error for a full bucket. `QuotaExceeded` is what Parcel sends already, and what Ceph sends for a full bucket. S3 clients do not try again after a `403`. After a `5xx` they would send a large file several times for nothing.
- If several limits are too small, the refusal names the one with the least room, and storage before files. If two have the same room, it names the one closest to the file.
- `organization_quota_exceeded` does not say whether the limit is from the owners or from the instance. The use of the organization shows both to those who may read it.

### Showing the use

| Path | Methods | Who |
| --- | --- | --- |
| `/orgs/{org}/usage` | `GET` | `bucket:read` in the organization role. Also with an API key that is not limited to a project |
| `/orgs/{org}/quota` | `PATCH` | `quota:manage`, with a session |
| `/orgs/{org}/projects/{project}/quota` | `PATCH` | `quota:manage`, with a session |
| `/admin/organizations` | `GET`, with a search and a filter by state | Instance administrator |
| `/admin/organizations/{organization_id}/quota` | `PUT` | Instance administrator |
| `/admin/organizations/{organization_id}/recount` | `POST` | Instance administrator |

- `GET /orgs/{org}/usage` has everything for the overview of an organization: what the instance allows, what the owners set, what applies, stored and reserved bytes and files, the state, the thresholds, and a list of the projects with their share and their limits, the largest first. The buckets of a project with their own numbers are in the list of buckets already.
- Someone with the role Project Member gets `403`. The sums would tell them about projects that do not exist for them. The buckets that they can open have their own numbers.
- `Organization` has `quota_state` and `quota_notice_percent`, for every member. The app can then say in each project why uploads are refused. A refused upload says the same.
- A change by the administrator names the quota that they saw, as `expected_quota_bytes` and `expected_quota_objects`. If it is another one by now, nothing is saved and the answer is `409` `quota_changed` with the organization as it is.

**If numbers are wrong.** The numbers of a bucket change only under its lock, so they should never drift. After an accident, such as a change by hand in the database, `POST …/recount` counts the files, parts, uploads and reservations of each bucket again. It locks one bucket at a time, and uploads to that one wait. It answers how many buckets it counted and how many were wrong.

### Notices near the limit

`PARCEL_QUOTA_NOTICE_PERCENTAGES` has the thresholds, `75,90,100` by default. 100 is always one of them.

| State | When |
| --- | --- |
| `no_limit` | There is no limit |
| `ok` | Below the first threshold |
| `near_limit` | From the first threshold |
| `reached` | From 100% |

- **In the app:** each answer about use has the state and the highest threshold that is reached, for storage and for files, and the usage has the list of thresholds. Both are worked out when someone reads them, so they are never old. Every member gets the state of the organization with `GET /me`.
- **In the audit log:** when an upload brings a bucket, a project or an organization to a threshold, the log gets `bucket.quota_notice`, `project.quota_notice` or `organization.quota_notice`, once for each threshold and for storage and files apart. It comes again only after an upload has found the use below that threshold, or after the limit or the thresholds were changed.
- An organization is rarely at exactly 100% of its storage, because an upload that does not fit is refused. At 99% a large file may be refused while a small one still fits.
- Parcel sends no email, so there is none here.

### Audit

Every change of a limit is an event with the values before and after.

| Event | In the log of |
| --- | --- |
| `organization.quota_update`: the instance administrator changed the limit of one organization | The instance, with the name of the administrator, and the organization, as "Instance operator" like decisions of moderation |
| `organization.own_quota_update`, `project.quota_update`, `bucket.quota_update` | The organization, with the name of the member |
| `instance.quota_update`: the server started with other defaults or thresholds | The instance, as "Parcel" |
| `account.organization_limit_update` | The instance, with the name of the administrator |
| `organization.quota_notice`, `project.quota_notice`, `bucket.quota_notice` | The organization, as "Parcel", without the address of the uploader |
| `bucket.recount` with the numbers before and after, for each bucket that was wrong | The organization, as "Instance operator" |
| `organization.recount` with the number of buckets counted and corrected | The instance, with the name of the administrator |

A refused upload changes nothing and writes no event, as before. Anyone with an upload key could fill the log.

### Order of locks

[ADR 0010](0010-roles-teams-service-accounts.md#order-of-locks) locks the organization before everything inside it. An upload begins with its bucket, so it must never lock the organization or the project. That is why the limits of an organization have a row of their own, and it is the last lock of an upload:

```text
provider → account → organization → service account → bucket → file, upload, reservation → quota of the organization
```

- Setting the limit of an organization locks only its quota. Setting the limit of a project locks only the project. Neither touches a bucket.
- An upload reads the limit of its project without a lock. If the limit is lowered at that moment, the upload counts as one from before.
- Which notices were given is in a table of its own, `quota_notices`, that refers to the quota of the organization and not to the project. Marking them on the project would lock it after the bucket, and deleting a project locks them the other way around.
- Nobody locks a second bucket while holding the quota.
- Counting again locks one bucket for each transaction and no quota.
- Creating an organization locks the account and nothing before it.

### Migration

Migrations `0017` to `0021` add the tables, columns, views and functions. **After the update every organization has the same room as before**: without the new variables there is no limit, and the quotas of buckets stay. Two things change:

- With `PARCEL_REGISTRATION=open` and no defaults, registration is closed after the update until the operator sets them.
- Once the operator sets a default, it applies to the organizations that exist too. Nothing is deleted, but those above it cannot store more. The self-hosting guide says how to find them.

## Alternatives

| Option | Why not |
| --- | --- |
| A counter for each organization | Every upload would change a second row, also without a quota. It could drift from the numbers of the buckets and would need its own repair |
| The quota as a column of `organizations` | Uploads would lock the organization after the bucket. Deleting a service account locks them the other way around, and PostgreSQL would have to end one of the two |
| Checking only when an upload is published | The numbers are right, but uploads under way are not limited. See the context |
| Refusing uploads without an announced length | Simple, but `curl -T -` and scripts that stream would stop working in an organization with a quota |
| Handing out the quota to the buckets | Uploads to different buckets would not wait for each other, but room would sit unused in the wrong bucket |
| One quota that charges a minimum size for each file | One number less, but nobody could explain why an empty file uses 4 KiB, and the sizes would not add up |
| Lowering the limits inside an organization when the operator lowers theirs | They would be gone when the operator raises the limit again, and the log would be full of changes that nobody made |
| Refusing a project limit above the limit that the owners set for the organization | Owners would have to change limits in the right order. The lower one applies anyway |
| `quota:manage` in project access | Whoever manages one project could lift the limit that the organization gave it |
| A soft limit that may be passed for some days | It needs someone who acts on it, and a disk has no soft limit |
| Deleting files when the limit is lower than the use | Nobody wants to lose files because of a number |
| Copying the default to each new organization | The first version did. A later change reached only new organizations, and those from before the variable never had a limit |
| The defaults in a page for administrators | A second place for values that sit next to `PARCEL_REGISTRATION`, which they belong to. The page shows them. Can be added later without a change for organizations |
| Stopping the server when registration is open without limits | The administrator could not sign in to see what is wrong, and an update would take the instance down |
| `EntityTooLarge` or `SlowDown` in S3 | The first says that the file is too large for any bucket. After the second one clients send the file again |

## Consequences

- In an organization with a limit, uploads to all its buckets take turns for the last step of each transaction, the same way that uploads to one bucket already do. Each one adds up the buckets of the organization, so many buckets make it slower. The sum alone took 0.3 ms for 1,000 buckets and 2 ms for 10,000 on an idle Postgres 16. The way out would be the counter from the alternatives.
- An upload in one request costs one more short transaction where a limit applies. With a default, that is everywhere.
- The disk needs more room than the sum of the quotas: for replaced and deleted files until the cleanup, for the old file while it is replaced, for files that moderation keeps, and for the spool directory of the S3 driver.
- **What one person can store at most** is the default for a personal workspace plus the number of organizations they may create, each with the default for organizations. With open registration this is for each account, and someone can register several.
- Two uploads that replace the same file at the same time can be refused in a nearly full organization, although one after the other would fit.
- A bucket or project at its limit of files takes no multipart upload, not even one that would replace a file. An upload in one request can replace it.

## Decisions of the owner

The first version of this record asked five questions. The owner answered them on 2026-12-28, and the sections above follow the answers.

| Question | Decision |
| --- | --- |
| Should there be a limit for the number of organizations that one person can create? | Yes, configurable, 5 by default, and an instance administrator can set another one for a person. See [organizations for each person](#organizations-for-each-person) |
| Should owners be able to set a lower limit for their own organization? | Yes, for the organization, its projects and its buckets, and never above what the instance administrator allows. See [who sets a limit](#who-sets-a-limit) |
| Should the number of files be limited too? | Yes, independent of the storage, on every level. Versions, unfinished multipart uploads and uploads at the same time count, and neither races nor empty files get around it. See [two quotas](#two-quotas-independent-of-each-other) |
| Should personal workspaces get another default than organizations? | Yes, set apart from organizations, with the default of the instance where nothing is set. See [defaults](#defaults-of-the-instance) |
| Should Parcel refuse to start without a default when registration is open? | It starts, but registration stays closed until storage and files have a finite default. The administration stays open to repair it. See [open registration](#open-registration-needs-limits) |

The owner also asked for notices at configurable thresholds with 75%, 90% and 100% as the default, for use and limits in the overview, for an audit event for every change of a limit, for downloads and deletions that keep working above a limit, and for the same rules in the web app, the REST API and the S3 endpoint.

## Evidence

The tests run against the API, on Postgres 16 and 18, in `quotas_test.go` and `quota_administration_test.go` of `backend/internal/httpapi`. No security review has run.

- **Parallel uploads across buckets.** `TestAnOrganizationQuotaHoldsAcrossBuckets` sends 40 uploads at once to six buckets in several projects: in one request with and without a length, as share links, as S3 copies and in parts. Exactly as many are stored as fit, and another organization notices nothing.
- **Uploads under way.** `TestUploadsUnderWayHoldTheirRoom` keeps uploads open and sends more, for a bucket quota and for the quota of an organization. Without the reservation, which is how Parcel worked before, it fails for both.
- **Replacing and a lower limit.** `TestReplacingAFileCountsTheDifference` covers two replacements of one file at once, and what still works after the quota was set below the use.
- **Giving room back.** `TestFailedUploadsGiveTheirRoomBack` covers wrong checksums, broken connections, aborted and forgotten uploads in parts, reservations that end while the upload goes on, a deleted bucket and a database error. `TestAReservationIsRenewedWhileBytesArrive` is in `backend/internal/objects`.
- **Locks.** `TestLocksOfQuotasDoNotBlockEachOther` mixes uploads, aborts, deleted service accounts, quota changes, recounts and the maintenance tasks. PostgreSQL ends none of them, and all numbers are right after it.
- **Tenants and roles.** `isolation_test.go` calls the route for the use of an organization as an outsider, with each role and with each single scope. `TestOnlyTheOperatorSetsTheQuotaOfAnOrganization` and `TestTheOperatorSeesSizesAndNoContents` cover the routes of the administrator.
- **Do the tests notice a missing check?** Each of 58 changes removed or weakened one check, lock, reservation or audit event in the code or the migration. The first pass showed four gaps in the tests: changes of the quota at the same moment, a recount during a change, the growing reservation of a stream, and notices on the way down. They are closed, and a test now fails for each of the 58.
- **Migration.** `TestOrganizationsKeepTheirRoomWithTheQuotasMigration` upgrades a database with buckets in use. No organization gets a quota, and no number changes.
