# ADR 0011: Organization quotas

- Status: accepted. Built on the server and in the API. The pages of the web app are not built yet.
- Date: 2026-12-28

## Context

A bucket can have a quota, and it holds with parallel uploads. But members set it themselves and can make more buckets, so it does not protect the disk of the operator. The [product requirements](../architecture/prd.md) ask for organization quotas that "hold with parallel uploads across buckets".

A second gap showed up while writing this. An upload in one request is checked before it starts and when it is published, but it holds no room in between. The numbers stay right, but a hundred uploads at once can each put as much on the disk as the quota has left, and stay there for as long as they send. A limit that protects a disk has to count them from the start.

## Decision

### What counts

The quota limits **stored bytes plus reserved bytes**, over all buckets of the organization.

| What | Counts |
| --- | --- |
| Files in buckets | Yes, with the size of their current content |
| Parts of unfinished multipart uploads | Yes, as reserved, until the upload is completed, aborted or ends after seven days |
| Uploads in one request and copies that are under way | Yes, as reserved, see [below](#room-for-uploads-that-are-under-way) |
| Files of [attached buckets](0002-storage-abstraction.md#attaching-existing-buckets-without-migration) | No. Parcel stores nothing |
| Replaced and deleted files that wait for the cleanup, about five minutes | No |
| Files that moderation keeps after they were deleted | No. The operator keeps them, not the organization |
| Metadata and database rows | No |
| Old versions, a trash | Neither exists. They have to count when they do |
| Registries and releases | Do not exist yet. They have to count in the same number, so that an organization has one limit |

**The number of files is shown and not limited.** Empty files cost rows in the database, not disk. The rate limit slows someone down who makes millions of them. See the [open questions](#open-questions).

### Who sets it

- **Only an instance administrator**, for one organization at a time, signed in during the last hour and never with a key. `null` means no limit.
- **New organizations** get the value of `PARCEL_NEW_ORGANIZATION_QUOTA_BYTES`. It is copied when the organization is created, so a later change of the variable touches no organization that exists. Without the variable there is no limit. Personal workspaces get the same value.
- **Owners cannot change it** and cannot set a lower one for themselves. They limit their buckets instead.
- The administrator sees names, names of owners without their email addresses, numbers of projects and files, and sizes. They do not see names of projects, buckets or files. This stays as [ADR 0004](0004-tenancy-and-authz.md) says: an administrator has no access to what tenants store.

### How the limits nest

```text
an upload fits  =  it fits in the quota of its bucket  and  in the quota of the organization
```

- Both are checked for every upload. A missing quota always fits.
- The quotas of the buckets may add up to more than the quota of the organization, and one alone may be larger. A bucket quota is a limit and no promise of room.
- Projects have no quota. If they get one, it goes between the two and follows the same rules.

### One number, not two

The quota of an organization is a row in the new table `organization_quotas`. No row means no limit. **The use of an organization is not stored.** It is the sum over its buckets, whose numbers change in the same transaction as the files.

An upload that makes the use grow does this at the end of its transaction:

1. It has locked its bucket already and changed the numbers of the bucket.
2. It locks the row of the organization in `organization_quotas`.
3. It adds up the buckets in a new statement, and stops if the sum is over the quota.

Uploads to different buckets wait for each other at step 2. Whoever comes second sees the numbers of the first one, because the lock is held until the first has committed. Without a quota there is no row and nobody waits.

- **A change that does not make the use grow always passes**, without the lock: a deletion, a smaller or equally large replacement, an abort, and completing an upload whose parts are counted already.
- A second counter would have to be right in every place that stores or removes something, and could drift from the first. A sum cannot.

### Room for uploads that are under way

Every upload reserves its room before its bytes reach the storage. Reserved bytes are part of the use, so parallel uploads cannot promise themselves the same room.

| Upload | Reserves | Gives it back |
| --- | --- | --- |
| Part of a multipart upload, also with `UploadPartCopy` | Its announced length, as before | When the part fails. An accepted part counts until its upload ends |
| Completing a multipart upload | Nothing. The parts become the file, and parts that the client left out are given back | – |
| Upload in one request, copy, upload through a signed or presigned URL, upload as a share link | Its announced length, less the size of the file it replaces | When it fails. When it is published, the reservation becomes the file |
| The same without an announced length | Room ahead of the bytes that arrived: as much again, and at most 16 MiB. Where that does not fit, only the bytes themselves | The same |

- An upload in one request reserves only where a quota applies, in its bucket or its organization. Elsewhere it would cost a transaction and protect nothing.
- **Replacing a file counts the difference.** Only one upload at a time can count on the room of the old file. A second one that replaces the same file meanwhile needs room for all of its bytes. Otherwise a hundred replacements of one file would again put a hundred copies on the disk.
- **A reservation of an upload in one request lasts 15 minutes and is renewed while bytes arrive.** If the server stops in between, a task gives the room back after that. The files left behind are removed by the cleanup of [ADR 0002](0002-storage-abstraction.md#files-are-cleaned-up-through-an-outbox), as before.
- An upload whose client sends nothing for a minute fails, so it cannot outlive its reservation. With the S3 driver, no bytes arrive while Parcel sends the finished file to the storage. If that takes longer than about ten minutes, the reservation can end before it. The upload is then refused at the end if its room is gone.
- A part whose server stops keeps its room until its upload is aborted or ends. This is as before, because the client can go on with that upload.
- The reservation makes sure that there is room. It is not needed for the numbers to be right: publishing checks both quotas again for whatever was not reserved.

### A lower limit

A quota can be set below what is stored. The dialog of the administrator says what happens:

- Nothing is deleted. Downloads, links and deletions go on.
- New uploads and new parts are refused at once, until the use is below the quota again.
- Uploads that have their room may finish. They are counted already, so the use does not grow.

### Refusals

| | Bucket | Organization |
| --- | --- | --- |
| REST | `507` `quota_exceeded`, as before | `507` `organization_quota_exceeded` |
| S3 | `403` `QuotaExceeded`, as before | `403` `QuotaExceeded` with the message about the organization |

- The message: "This upload does not fit in the storage quota of the organization. Delete files, or ask the operator of this instance for more." It has no numbers, because someone with an upload key, or only a signed URL, gets it too.
- Amazon S3 has no error for a full bucket. `QuotaExceeded` is what Parcel sends already, and what Ceph sends for a full bucket. S3 clients do not try again after a `403`. After a `5xx` they would send a large file several times for nothing.
- If both quotas are too small, the refusal names the one with less room. If both have the same room, it names the bucket, because members can change that one.

### Showing the use

| Path | Methods | Who |
| --- | --- | --- |
| `/orgs/{org}/usage` | `GET` | `bucket:read` in the organization role. Also with an API key that is not limited to a project |
| `/admin/organizations` | `GET`, with a search and a filter by state | Instance administrator |
| `/admin/organizations/{organization_id}/quota` | `PUT` | Instance administrator |
| `/admin/organizations/{organization_id}/recount` | `POST` | Instance administrator |

- `GET /orgs/{org}/usage` has the quota, stored and reserved bytes, the number of files and the state, and a list of the projects with their share, the largest first. The buckets of a project with their own numbers are in the list of buckets already.
- Someone with the role Project Member gets `403`. The sums would tell them about projects that do not exist for them.
- `Organization` gets the field `quota_reached`, for every member. The app can then say in each project why uploads are refused. A refused upload says the same.
- A change of the quota names the quota that the administrator saw, as `expected_quota_bytes`. If it is another one by now, nothing is saved and the answer is `409` `quota_changed` with the organization as it is.

**If numbers are wrong.** The numbers of a bucket change only under its lock, so they should never drift. After an accident, such as a change by hand in the database, `POST …/recount` counts the files, parts and reservations of each bucket again. It locks one bucket at a time, and uploads to that one wait. It answers how many buckets it counted and how many were wrong.

### Notices near the limit

| State | When |
| --- | --- |
| `no_limit` | There is no quota |
| `ok` | Below 80% |
| `near_limit` | From 80% |
| `reached` | From 100% |

- The state is worked out when someone reads it. It is in the usage of the organization and in the list of the administrator, so it is never old.
- When an upload brings the organization to 80% or to 100%, the audit log gets `organization.quota_near_limit` or `organization.quota_reached`, once. It comes again only after an upload has found the use below that mark.
- An organization is rarely at exactly 100%, because an upload that does not fit is refused. At 99% a large file may be refused while a small one still fits.
- Parcel sends no email, so there is none here.

### Audit

| Event | In the log of |
| --- | --- |
| `organization.quota_update` with the old and the new quota and the use at that moment | The instance, with the name of the administrator, and the organization, as "Instance operator" like decisions of moderation |
| `organization.quota_near_limit`, `organization.quota_reached` with the quota and what counted | The organization, as "Parcel", without the address of the uploader |
| `bucket.recount` with the numbers before and after, for each bucket that was wrong | The organization, as "Instance operator" |
| `organization.recount` with the number of buckets counted and corrected | The instance, with the name of the administrator |

A refused upload changes nothing and writes no event, as before. Anyone with an upload key could fill the log.

### Order of locks

[ADR 0010](0010-roles-teams-service-accounts.md#order-of-locks) locks the organization before everything inside it. An upload begins with its bucket, so it must never lock the organization itself. That is why the quota has a row of its own, and it is the last lock of an upload:

```text
provider → account → organization → service account → bucket → file, upload, reservation → quota of the organization
```

- Setting a quota locks the organization first and then the quota. It touches no bucket.
- Nobody locks a second bucket while holding the quota.
- Counting again locks one bucket for each transaction and no quota.

### Migration

Migration `0017` adds the tables `organization_quotas` and `upload_reservations`, the view `counted_buckets` that leaves out attached buckets, and two functions: one adds up what counts, the other one names the state. **Organizations that exist get no quota**, whatever the variable says, so no upload that worked before is refused after the update. The administrator sets their quotas by hand.

## Alternatives

| Option | Why not |
| --- | --- |
| A counter for each organization | Every upload would change a second row, also without a quota. It could drift from the numbers of the buckets and would need its own repair |
| The quota as a column of `organizations` | Uploads would lock the organization after the bucket. Deleting a service account locks them the other way around, and PostgreSQL would have to end one of the two |
| Checking only when an upload is published | The numbers are right, but uploads under way are not limited. See the context |
| Refusing uploads without an announced length | Simple, but `curl -T -` and scripts that stream would stop working in an organization with a quota |
| Handing out the quota to the buckets | Uploads to different buckets would not wait for each other, but room would sit unused in the wrong bucket |
| A soft limit that may be passed for some days | It needs someone who acts on it, and a disk has no soft limit |
| Deleting files when the limit is lower than the use | Nobody wants to lose files because of a number |
| The default in a page for administrators | A second place for a value that is set once. Can be added later without a change for organizations |
| `EntityTooLarge` or `SlowDown` in S3 | The first says that the file is too large for any bucket. After the second one clients send the file again |

## Consequences

- In an organization with a quota, uploads to all its buckets take turns for the last step of each transaction, the same way that uploads to one bucket already do. Each one adds up the buckets of the organization, so many buckets make it slower. The sum alone took 0.3 ms for 1,000 buckets and 2 ms for 10,000 on an idle Postgres 16. The way out would be the counter from the alternatives.
- An upload in one request costs one more short transaction where a quota applies.
- The disk needs more room than the sum of the quotas: for replaced and deleted files until the cleanup, for the old file while it is replaced, for files that moderation keeps, and for the spool directory of the S3 driver.
- **The quota limits an organization and not a person.** Everyone who can sign in can create organizations, and each new one gets the quota for new organizations. With `PARCEL_REGISTRATION=open`, quotas alone do not protect the disk.
- Two uploads that replace the same file at the same time can be refused in a nearly full organization, although one after the other would fit.

## Open questions

Each has a default that is built. None of them blocks the work.

| Question | Default |
| --- | --- |
| Should there be a limit for the number of organizations that one person can create? Without it, open registration stays a gap | No limit, as before. The threat model and the self-hosting guide say so |
| Should owners be able to set a lower limit for their own organization? | No. They set quotas for buckets |
| Should the number of files be limited too? | No. It is shown |
| Should personal workspaces get another default than organizations? | The same |
| Should Parcel refuse to start without a default when registration is open? | No. It writes a warning to the log |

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
