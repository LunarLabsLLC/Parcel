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
| Storage, `quota_bytes` | Stored bytes, reserved bytes, and deleted files that are still on the disk |
| Files, `quota_objects` | Stored files plus reserved files |

Each one can be set without the other. An upload has to fit in both.

| What | Storage | Files |
| --- | --- | --- |
| Files in buckets | The size of their current content | 1 each, also an empty file |
| Unfinished multipart uploads | Their parts, until the upload is completed, aborted or ends after seven days | 1 each, from the moment they are created |
| Uploads in one request and copies that are under way | Their [reserved room](#room-for-uploads-that-are-under-way) | 1 each, unless they replace a file |
| Old versions | Parcel keeps none. When it does, each version counts with its bytes and as one file | The same |
| Files of [attached buckets](0002-storage-abstraction.md#attaching-existing-buckets-without-migration) | No. Their bytes are in the storage of the customer. Each file is a row in the database of Parcel, at most 1,000,000 for each bucket, and the number of attached buckets has no limit | No |
| [Replaced and deleted files that wait for the cleanup](#deleted-files-count-until-they-are-gone), five to six minutes, or up to an hour while someone downloads them | Yes, `deleting_bytes` | No |
| Files that moderation keeps after they were deleted | Until the operator decides the case, `deleting_bytes`. After that no: the operator keeps them as evidence, not the organization | No |
| Registries and releases | Do not exist yet. They have to count in the same numbers, so that an organization has one limit | The same |

### Deleted files count until they are gone

A replaced or deleted file stays on the disk for five minutes, because someone may still be reading it, and then until the cleanup runs, once a minute. The first version did not count it. A server-side copy sends no body, so 60 copies onto the same key put 61 files on the disk in 0.7 seconds and counted as one. At the speed of the disk, that is far more than any quota.

- The row in `storage_cleanup` that deletes a file has its size, its organization, its project and its bucket. The bytes count until the file is deleted. Each bucket keeps [their sum](#one-number-not-two), and the API shows it as `deleting_bytes`.
- **So deleting files makes room after five to six minutes, not at once.** Someone at their limit who deletes a file and uploads another one directly gets the same refusal again. That is the price of a quota that holds on the disk.
- **A download that is still running keeps its deleted file for as long as a slow line needs, and for an hour at most.** Linux keeps the bytes of a removed file until the last reader closes it. The first version removed the name at once and stopped counting. Someone who read slowly could upload, download, delete and repeat, and fill the disk with a small quota.
  - The filesystem driver takes a shared lock on each file that it reads. The cleanup asks for the exclusive one and does not wait. If someone is reading, the file stays, its bytes count, and the cleanup tries again two minutes later.
  - After 5 minutes and one second for each 64 KiB, the cleanup cuts the file to zero bytes and removes it: 7 minutes for 8 MiB, and never more than 55 minutes, which files of 188 MiB reach. The room is free at once, and the downloads that are left break off, all within the hour. Someone who needs longer has to start again if the file is deleted or replaced meanwhile.
  - The first version always waited 55 minutes. A visitor with a link and one slow download of each version could then keep an owner from publishing: with a quota of 64 MiB and a new version of 8 MiB every six minutes, the ninth was refused.
  - **A visitor with a link can still keep an owner from publishing.** What matters is not the size of a file, but whether the quota has room for all versions that are published while a download holds one: about 32 minutes for a file of 100 MiB, and up to an hour from 188 MiB. With files of 100 MiB, a quota of 512 MiB and a new version every six minutes, 4 of 16 were refused. Making the bucket private or revoking the link does not end a download that is running. This is accepted, and owners have no way to free the room at once.
  - The log says `download of a deleted file ended`, as information. `download stopped early` is an error: the file is damaged or the storage failed.
  - A file that has a second name on the disk, such as a backup made of hard links, is removed and not cut, so the backup stays whole.
  - S3 has no locks. The S3 driver [reads in short ranges](0002-storage-abstraction.md#s3-driver) instead, so a download ends soon after its file is deleted, five to six minutes after someone deleted or replaced it. Storage that keeps a file until its readers have left keeps it for a minute longer at most. The slow line gets less time here than on a disk.
- **A file whose upload fails counts the same way.** Its row is there before the first byte arrives, and gets the size as soon as the storage has the file. While the upload still holds its room, only the room counts. After that the row does, also if the server stopped or could not give the room back. Without a limit an upload holds no room. Then the row gets its size when the upload fails. If the server stops before that, the file counts for nobody until the cleanup deletes it, within 24 hours. The first version wrote the size only when the upload was settled. If that failed, the file stayed for a day and counted for nobody. If S3 storage gets a whole file and its answer is lost, for example because the client leaves, the file may be there. So it counts too, until the cleanup has run.
- The place in the quota of files is free at once. A file that waits is one row, and the bytes limit it.
- A bucket that is deleted leaves its waiting files to the project and the organization. Their sum moves to the table `deleted_buckets`, and its row goes with the last file.
- A file that moderation keeps counts while its case is open. The members see only the sum, and it stays higher for longer than six minutes. That tells them that something is being reviewed, not what. Evidence of a decided case counts for nobody. When it is deleted, it counts again until it is gone, which matters only if someone is still reading it.
- An organization with a limit cannot be deleted while files are arriving, waiting for the cleanup or being reviewed. The answer is `409` `organization_not_empty`.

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
- The values are written to the database when the server starts, so that the checks inside a transaction can read them. If they are different from the last start, that is [an event](#a-changed-default-in-the-activity-of-organizations).
- `GET /admin/organizations` has the defaults in `defaults`. For each organization, `quota_bytes` and `quota_objects` are what was set for it, `null` for the default, and `limit_bytes` and `limit_objects` are what applies.

### Open registration needs limits

Open registration and no limits let anyone fill the disk. So **`PARCEL_REGISTRATION=open` opens the registration only if there is a default for storage and for files**, for organizations and for personal workspaces. Since personal workspaces fall back to the value for organizations, two variables are enough.

If one is missing:

- The server starts, and everything else works, including the administration.
- Registration behaves like `invite_only`, everywhere: with a password, with a provider, and in `GET /auth/config`.
- The log says at every start that registration stays closed and which variables are missing.
- `GET /admin/authentication` has the same in `registration`: what is configured, what applies, and the missing variables.
- The check reads the defaults that are saved in the database, at each registration. Every server saves its own when it starts. So with several servers, registration closes for all of them when one starts without the variables.

After the operator has added the variables, the next start opens the registration. The first account of a new instance is not affected, it needs the setup token.

### Organizations for each person

A person can create a limited number of organizations: `PARCEL_ORGANIZATIONS_PER_ACCOUNT`, 5 by default. An instance administrator can set another number for one person with `PUT /admin/accounts/{account_id}/organization-limit`, and `null` goes back to the default. The log of the instance gets `account.organization_limit_update`.

- **What counts: organizations that the person created and that still exist, whoever owns them now.** The operator pays for an organization as long as it exists. The personal workspace does not count, nobody creates it by hand. An organization that someone joined does not count.
- At the limit, `POST /orgs` answers `409` `organization_limit_reached`. The message says how many organizations to delete, or only to ask the operator if deleting does not help.
- `GET /me` has both numbers in `organization_limit`, `created` and `limit`, so that the app can explain the limit before someone tries. `GET /admin/accounts` has them too, next to `organization_limit_override` and `organization_limit_default`.
- The account is locked first and then counted, so requests at the same moment cannot pass the limit together.
- Who created an organization was only in the audit log until now. The migration takes it from there. Where the log does not have it, the organization counts for nobody.
- A lower limit takes nothing away. The person only cannot create more.
- **Handing an organization to someone else frees no place.** The first version counted only organizations in which the creator was still an Owner. Two people could then take turns: one creates, makes the other an Owner and gets the role Admin back. Neither ever reached the limit. Someone who hands over many organizations can ask the operator for a higher limit.

### One number, not two

The limits of an organization are a row in `organization_quotas`. Every organization has one, from the moment it is created. **The use of an organization or a project is not stored.** It is the sum over its buckets, whose numbers change in the same transaction as the files.

**Deleted files are one of these numbers.** The first version added them up from the rows that wait for the cleanup, for every check. Now `buckets.deleting_bytes` has the sum for each bucket, next to `used_bytes` and `reserved_bytes`, and `deleted_buckets` has it for buckets that were deleted. Whoever adds or removes a row that counts, or decides the case of a kept file, changes the sum in the same transaction and under the lock of the bucket. A row whose upload still holds room does not count yet. The view `deleted_files` has the rows that count. Only a recount reads it, no check does.

The room of uploads to a bucket that was deleted meanwhile is added from their reservations.

An upload that makes the use grow does this at the end of its transaction:

1. It has locked its bucket already and changed the numbers of the bucket.
2. It locks the row of the organization in `organization_quotas`, if the organization or the project has a limit.
3. It adds up bucket, project and organization in a new statement, and stops if one of them is over a limit.

Uploads to different buckets wait for each other at step 2. Whoever comes second sees the numbers of the first one, because the lock is held until the first has committed. Without a limit nobody waits.

- **Above a limit, only two things pass: whatever needs no more room, and uploads that have their room already.** A deletion, an abort and completing a multipart upload are of the first kind. A replacement is not, also not with a smaller file, because both files are on the disk until the cleanup.
- **Everything else is refused as long as one quota is exceeded, whichever it is.** If an organization has more files than its limit allows, replacing a file with a larger one is refused too, although the number of files stays the same.
- A second counter would have to be right in every place that stores or removes something, and could drift from the first. A sum cannot.

### Room for uploads that are under way

Every upload reserves its room before its bytes reach the storage. Reserved room is part of the use, so parallel uploads cannot promise themselves the same room.

| Upload | Reserves | Gives it back |
| --- | --- | --- |
| Creating a multipart upload | One file | When it is completed, aborted or ends |
| Part of a multipart upload, also with `UploadPartCopy` | Its announced length | When its request ends before the whole part has arrived. A part that has arrived counts until its upload ends or a new one takes its place |
| Completing a multipart upload | Nothing. The parts become the file, and parts that the client left out are [overwritten](0002-storage-abstraction.md#s3-driver) and given back | – |
| Upload in one request, copy, upload through a signed or presigned URL, upload as a share link | Its announced length, and one file unless it replaces one | When it fails. When it is published, the reservation becomes the file |
| The same without an announced length | One file, and room ahead of the bytes that arrived: as much again, and at most 16 MiB. Where that does not fit, only the bytes themselves | The same |

- An upload in one request reserves only where a limit applies, in its bucket, its project or its organization. Elsewhere it would cost a transaction and protect nothing. A part always reserves.
- **An empty file reserves one file before it is stored**, like any other. So neither one after the other nor all at once can empty files pass the limit.
- **An upload can have one part below 5 MiB.** A second one is refused when it arrives, with `422` `validation_failed`, in S3 `400` `InvalidArgument`. Each part is a file on the disk and a row in the database, but only the whole upload counts as a file. So with tiny parts, one upload could store 10,000 files for 7 days and count as one. Only the last part of an upload that can be completed is that small, so nobody loses anything. A small part can be replaced, and is not in the way once it is large enough.
  - This is stricter than S3, which refuses small parts only at the end. The first version refused only empty parts, and one byte got around it. None of the [tested clients](../storage/s3-compatibility.md) sends a second small part.
- **A part is checked before it is stored, and counts from then on.** When its last byte has arrived, one transaction checks that the upload is still there, that nobody ended the request, that it is not a second small part, and that no other request is storing the same number. Only then the driver stores it.
  - The first version checked a part after it was stored and deleted it if it was refused. S3 has no request that deletes one part, so with the S3 driver refused parts stayed there, counted for nothing, and replaced the saved part with the same number. With a quota of 64 MiB, one upload left 157 MB in the storage and counted 1 byte.
  - If something fails after the check, the part may be in the storage without being saved: the answer of the storage was lost, the database did not answer, or the server stopped. Then its bytes count in `unsaved_parts` until the upload ends. S3 keeps one part for each number, so a part that is sent again counts once, with the larger of both sizes. The filesystem driver can delete a part, so there this happens only after a crash.
  - **Only one request at a time can store a number.** Another one gets `409` `part_in_progress`, in S3 `503` `SlowDown`, and can try again. Otherwise the storage might keep one of the two parts and Parcel save the other. If the server stops while it stores a part, its number is taken for up to 15 minutes. aws-cli gives up after three tries within two seconds, so its upload fails after a crash and has to be started again, which works at once.
    - A shorter lease does not help a client that waits for two seconds. It would also be less safe: if a server cannot renew it in time, someone could complete the upload while a part is still on its way to the storage.
  - **While an upload is being completed, it takes no parts, and it is not completed while a part is being stored.** Both answer `409` `part_in_progress`. A part that reaches MinIO while it completes the upload can end up inside the finished object, where nothing shows or counts it. `completing_until` in `multipart_uploads` has one entry for each request that is completing the upload. It lasts 15 minutes and is renewed every 5 minutes until the storage has answered. A renewal waits for a free database connection, and is repeated after a second if it fails. **So it needs a free connection within 10 minutes.** If the database does not give one for that long, the entry ends, and the upload can take parts again until the next renewal. The first version did not renew the entry. Then MinIO on a slow disk needed longer than 15 minutes to overwrite thousands of left-out parts, and parts that arrived after that ended up in the finished object. The second version waited only 5 seconds for a connection, and someone who kept all connections busy could stop the renewals. The entry goes when the storage refuses the list of parts. If the storage did not answer, it may still be completing, so the upload takes no parts for another 10 to 15 minutes. It can be completed again at once. If someone aborts it meanwhile, Parcel deletes the file once the storage has answered.
    - If the database does not answer within 5 seconds when a list is refused, the entry stays, and the upload takes no parts for up to 15 minutes. It can still be completed. We accept that, because it never lets a part in too early.
- **Replacing a file needs room for the whole new file**, because the old one stays on the disk until the cleanup. It needs no place in the quota of files. Only one upload at a time can count on the place of the old file. A second one that replaces the same file meanwhile needs a place of its own.
- A multipart upload counts as one file even if it will replace one, because until it is completed there are two.
- The reservation makes sure that there is room. Publishing checks all limits again for whatever was not reserved.
- **An upload that held room is saved only if it still holds it.** Otherwise it answers `408` `upload_timeout`, also if the file would still fit. Someone may have ended it, and the row that said so is gone.

**The room belongs to the request that sends the bytes**, not to the multipart upload or the file it replaces. Each request has its own row in `upload_reservations`, and only the end of that request gives the room back, or the end of its lease after a crash.

- Aborting or completing a multipart upload, or deleting the bucket, gives back the parts that are stored. A part that is still arriving keeps its room until its request has ended and its file is deleted.
- If a file is deleted while another one replaces it, its place in the quota of files goes to the new one in the same transaction. This holds for moderation too.
- The reservation of a deleted bucket has no bucket any more and counts for the project and the organization.
- If the database does not answer within 5 seconds when a request ends, its room comes back only with the end of its lease, after up to 15 minutes. So a member who keeps all database connections busy can hold free room of their own organization for that time. We accept that, because it counts too much and never too little.

### Uploads that only hold room

A reservation lasts 15 minutes and is renewed every 5 minutes while bytes arrive, and while the storage takes them, [also after the sender has left](0002-storage-abstraction.md#s3-driver). Without further rules, a sender could hold a whole quota with one byte now and then. So a renewal has conditions, and an upload that does not meet them ends.

| Condition | Answer in REST | In S3 |
| --- | --- | --- |
| At least 1 MiB arrived since the last renewal, or the whole rest if that is less | `408` `upload_timeout` | `400` `RequestTimeout` |
| Something arrives at least once a minute | `408` `upload_timeout` | `400` `RequestTimeout` |
| The request is not older than 24 hours. Its file on the disk has the same lease | `408` `upload_timeout` | `400` `RequestTimeout` |
| The session or key that sent it still works and may still write to this bucket. For a signed URL, the key that made it | What a new request would get, for example `401` `invalid_api_key` or `403` `signature_revoked` | `403` `InvalidAccessKeyId` or `AccessDenied` |
| Nobody ended it, see below. This is checked every 5 seconds | `403` `upload_ended` or `upload_ended_by_operator` | `403` `AccessDenied` |

- The sender gets the answer within five seconds, also while more bytes arrive slowly. Go reads up to 256 KiB of a body that is left over before it answers, and the server ends that after five seconds. Without the limit, a slow sender waited up to a minute longer.
- `499` in the log means that the client closed the connection. A sender that is silent but still connected gets `408`, also when someone has ended its upload meanwhile.
- 1 MiB in 5 minutes is about 3.5 KB in a second. A slower line can send the file in parts, but each part needs the same speed.
- **One signed URL can hold room for 3 uploads at the same time**, also a presigned S3 URL. More answer `429` `too_many_uploads`, in S3 `503` `SlowDown`. Three allow someone to try again while a broken connection has not ended yet. The database keeps a hash of the URL while an upload is running, never the URL. A request that an API key or S3 access key signs itself has no such limit.
- A signed URL that was made with a session names no account, so nothing is asked again at a renewal. [ADR 0005](0005-untrusted-content-origin.md) accepts that such a URL works until it expires. The other conditions still end the upload.
- With the S3 driver, no bytes arrive while Parcel sends the finished file to the storage. The reservation is renewed during that time too, until the request is 24 hours old. An upload in one request that is ended meanwhile is refused when the storage has the file, and the file is deleted. A part cannot be ended any more then. It has left the list, and its ID is in `not_running`.
- If the server stops, a task gives the room back when the lease of 15 minutes has ended. The temporary file is deleted when the server starts, and files that nobody has written to for 24 hours are deleted by a task. A file in its final place [counts](#deleted-files-count-until-they-are-gone) until the cleanup of [ADR 0002](0002-storage-abstraction.md#files-are-cleaned-up-through-an-outbox) removes it, at the latest after 24 hours. A part that was stored and not saved stays and counts until its upload ends, at most seven days.

**Owners see these uploads and can end them.** `GET /orgs/{org}/running-uploads` lists every request that holds room, the largest first: the key, the bucket, the number of the part, what it holds, what has arrived, when data arrived last, and who sent it with which key. `POST /orgs/{org}/running-uploads/end` takes up to 200 IDs.

- Both need `quota:manage` and a session. A project, a bucket or a key that the caller may not read is `null`, but the upload is listed and can be ended: it uses the room of everyone.
- **People and keys need their own permissions too.** Without `member:read` in the organization, `sent_by` is `null`. Without `api_key:read`, only the name and the ID of the key are shown, and not its prefix, the ID of an S3 access key or its owner. The built-in roles with `quota:manage` have both. Access to one project is not enough, as in the lists of members and keys.
- An upload that is ended leaves the list at once. Its room is free when the request has stopped and its file is deleted, within seconds, or within a minute if the sender sends nothing. An upload that is just being published is either finished or ended, never both.
- IDs that are not running are in `not_running` of the answer, whether the upload has ended or belongs to someone else.
- Ending a part leaves its multipart upload as it was.
- The status is `403`, because S3 clients send a file again by themselves after a `5xx` and some `4xx`, but not after this one. Ending blocks nobody: the same key can start again at once, so revoke it first.

**The operator can end all uploads of an organization**, with `POST /admin/organizations/{organization_id}/running-uploads/end`. `GET` without `/end` gives the number of uploads, bytes and files. Neither has names, as [ADR 0004](0004-tenancy-and-authz.md) wants it, so there is nothing to choose from.

### A lower limit

A limit can be set below what is stored, on every level:

- Nothing is deleted. Downloads, links and deletions go on.
- New uploads, new parts and new multipart uploads are refused at once, until the use is within the limit again.
- Uploads that have their room may finish. They are counted already, so the use does not grow.
- Deleting files makes room when they are gone from the disk, [five to six minutes later](#deleted-files-count-until-they-are-gone), or up to an hour later while someone downloads them.

### Refusals

The web app, the REST API and the S3 endpoint store files through the same code, so the same limits hold everywhere. Only the form of the answer differs.

| Full | REST, `507` | S3 |
| --- | --- | --- |
| Storage of the bucket, the project, the organization | `quota_exceeded`, `project_quota_exceeded`, `organization_quota_exceeded` | `403` `QuotaExceeded` |
| Files of the bucket, the project, the organization | `object_quota_exceeded`, `project_object_quota_exceeded`, `organization_object_quota_exceeded` | `403` `QuotaExceeded` |

- The message names what is full and has no numbers, because someone with an upload key, or only a signed URL, gets it too. In S3 it is the same message.
- Amazon S3 has no error for a full bucket. `QuotaExceeded` is what Parcel sends already, and what Ceph sends for a full bucket. S3 clients do not try again after a `403`. After a `5xx` they would send a large file several times for nothing.
- If several limits are too small, the refusal names the one with the least room, and storage before files. If two have the same room, it names the one closest to the file.
- **The message also says who can give more:** "ask an owner of the organization", or "ask the operator of this instance" when the limit of the instance is the one that is full. If the owners allow exactly as much as the instance, it names the operator, because owners cannot raise it. The code is `organization_quota_exceeded` in both cases.

### Showing the use

| Path | Methods | Who |
| --- | --- | --- |
| `/orgs/{org}/usage` | `GET` | `bucket:read` in the organization role. Also with an API key that is not limited to a project |
| `/orgs/{org}/projects/{project}/usage` | `GET` | `bucket:read` in the project. Also with an API key |
| `/orgs/{org}/quota` | `PATCH` | `quota:manage`, with a session |
| `/orgs/{org}/projects/{project}/quota` | `PATCH` | `quota:manage`, with a session |
| `/orgs/{org}/running-uploads` | `GET` | `quota:manage`, with a session |
| `/orgs/{org}/running-uploads/end` | `POST` | `quota:manage`, with a session |
| `/admin/organizations` | `GET`, with a search and a filter by state | Instance administrator |
| `/admin/organizations/{organization_id}/quota` | `PUT` | Instance administrator |
| `/admin/organizations/{organization_id}/recount` | `POST` | Instance administrator |
| `/admin/organizations/{organization_id}/running-uploads` | `GET`, only numbers | Instance administrator |
| `/admin/organizations/{organization_id}/running-uploads/end` | `POST` | Instance administrator |

- `GET /orgs/{org}/usage` has everything for the overview of an organization. `total` has what the owners set (`quota_*`), what the instance allows (`instance_quota_*`), what applies (`limit_*`), and the stored and reserved bytes and files. `data` lists the projects with their quotas and their share, the largest first. The buckets of a project with their own numbers are in the list of buckets already.
- **`data` and `project_count` have only projects that the caller can read**, the same ones as `GET /orgs/{org}/projects`. `total` is the whole organization, so it can be more than the sum of `data`.
- Organizations, projects and buckets have the same three fields about their quotas: `quota_state`, `bytes_notice_percent` and `objects_notice_percent`. See [notices](#notices-near-the-limit). For a project and a bucket they are about its own quota only.
- Someone with the role Project Member gets `403`. The sums would tell them about projects that do not exist for them. The buckets that they can open have their own numbers, and `/orgs/{org}/projects/{project}/usage` has those of a project that they can open. It says nothing about the limits of the organization.
- `Organization` has the three fields for every member, also in `GET /me`. The app can then say in each project why uploads are refused. A refused upload says the same.
- `PATCH` changes only the quotas that it names, so two people who change storage and files at the same time do not undo each other.
- **Every change names the quota that the person saw**, as `expected_quota_bytes` and `expected_quota_objects`: of an organization, a project and a bucket, by its members and by the administrator. If it is another one by now, nothing is saved. The answer is `409` `quota_changed` with the place as it is, in `current_usage`, `current_project`, `current_bucket` or `current_organization`. Only the quotas that the change names are compared.

**If numbers are wrong.** The numbers of a bucket change only under its lock, so they should never drift. After an accident, such as a change by hand in the database, `POST …/recount` counts the files, parts, uploads, reservations and deleted files of each bucket again. It locks one bucket at a time, and uploads to that one wait. It answers how many buckets it counted and how many were wrong. Deleted buckets whose files still wait are counted too, and are called "Deleted bucket" in the audit log. No number can go below zero. If the sum of deleted files is too low after such an accident, the cleanup still deletes the files, but their rows stay and count until someone counts again.

### Notices near the limit

`PARCEL_QUOTA_NOTICE_PERCENTAGES` has the thresholds, `75,90,100` by default. 100 is always one of them.

| State | When |
| --- | --- |
| `no_limit` | There is no limit |
| `ok` | Below the first threshold |
| `near_limit` | From the first threshold |
| `reached` | From 100% |

- **In the app:** each answer about use has `quota_state` for both quotas together, and the highest threshold that is reached for each one, `null` if none is. `GET /orgs/{org}/usage` and `GET /admin/organizations` have the list of thresholds in `notice_percents`. All of it is worked out when someone reads it, so it is never old.
- **In the audit log:** when a file is saved and the stored files of a bucket, a project or an organization reach a threshold, the log gets `bucket.quota_notice`, `project.quota_notice` or `organization.quota_notice`, once for each threshold and for storage and files apart. It starts over when that quota has another value, or when a saved file finds the use below the threshold again.
- Room that uploads only reserve gives no notice, and neither do deleted files. Otherwise anyone with a signed URL could write "100%" into the log of an organization without storing anything. The numbers in the event are the stored ones. `quota_state` in the API has everything that counts, so it can be further than the last notice.
- For an organization, the lower one of the two limits counts. Two limits never give two notices.
- An upload that passes several thresholds at once gives one notice, for the highest.
- An organization is rarely at exactly 100% of its storage, because an upload that does not fit is refused. At 99% a large file may be refused while a small one still fits.
- Parcel sends no email, so there is none here.

### Audit

Every change of a limit is an event with the values before and after.

| Event | In the log of |
| --- | --- |
| `organization.quota_update`: the instance administrator changed the limit of one organization | The instance, with the name of the administrator, and the organization, as "Instance operator" like decisions of moderation |
| `organization.own_quota_update`, `project.quota_update`, `bucket.quota_update` | The organization, with the name of the member |
| `instance.quota_update`: the server started with other defaults or thresholds. `kind` says which: `team`, `personal` or `notices` | The instance, as "Parcel". The first two also [in the Activity of the organizations](#a-changed-default-in-the-activity-of-organizations) that they reach, until the instance [deletes the event](0004-tenancy-and-authz.md#how-long-events-are-kept) |
| `account.organization_limit_update` | The instance, with the name of the administrator |
| `organization.quota_notice`, `project.quota_notice`, `bucket.quota_notice` | The organization, as "Parcel", without the address of the uploader |
| `upload.end`: a member ended a running upload. It has the key, the bucket, what the upload held, and who sent it with which key | The organization, with the name of the member |
| `organization.uploads_end` with the number of uploads, bytes and files | The instance, with the name of the administrator, and the organization, as "Instance operator" |
| `bucket.recount` with the numbers before and after, for each bucket that was wrong | The organization, as "Instance operator" |
| `organization.recount` with the number of buckets counted and corrected | The instance, with the name of the administrator |

A refused upload changes nothing and writes no event, as before. Anyone with an upload key could fill the log. A change to the value that is set already writes none either.

#### A changed default in the Activity of organizations

A new default changes the limit of every organization that follows it. Their members should see that, but an event for each one could be thousands of rows for one restart.

- **There is one event for the instance, and the Activity of an organization shows it too**, if it reached this organization. Everyone sees the same event with the same `id`.
- It reached an organization if the default is for its kind, the organization existed, and it had no limit of its own for a value that changed. The view `default_quota_events` works this out from the events of the organization itself, so the Activity stays right when a limit is set later.
- With 600,000 events and 200 changes of the default, the page took 0.9 ms. Asking one view for all events took 156 ms, so the query takes a page of each and merges them.
- A change of the thresholds changes no limit and stays in the log of the instance.

### Order of locks

[ADR 0010](0010-roles-teams-service-accounts.md#order-of-locks) locks the organization before everything inside it. An upload begins with its bucket, so it must never lock the organization or the project. That is why the limits of an organization have a row of their own, and it is the last lock of an upload:

```text
provider → account → organization → service account → bucket → file, upload, reservation → quota of the organization
```

- Setting the limit of an organization locks only its quota. Setting the limit of a project locks only the project. Neither touches a bucket.
- An upload reads the limit of its project without a lock. If the limit is lowered at that moment, the upload counts as one from before.
- Which notices were given is in a table of its own, `quota_notices`, that refers to the quota of the organization and not to the project. Marking them on the project would lock it after the bucket, and deleting a project locks them the other way around. A trigger removes the notices of deleted buckets and projects.
- Nobody locks a second bucket while holding the quota.
- Counting again locks one bucket for each transaction and no quota.
- The row of a deleted bucket in `deleted_buckets` takes the place of the bucket in this order.
- The cleanup claims up to 100 files and deletes them from the storage without a lock. Then it takes one transaction for each bucket: it locks the bucket, removes the rows of its files and lowers the sum. It waits one second for a busy bucket and then goes on with the others. The files of the busy one count until the next attempt, at least five minutes later. Evidence that has expired takes the same locks, but waits as long as it takes.
- A decision about a case locks the bucket before the case.
- Ending uploads locks their buckets in the order of their IDs, then the reservations in the same way, and no quota. A request that reports its progress locks only its own reservation.
- Creating an organization locks the account and nothing before it.

### Migration

Migrations `0017` to `0032` add the tables, columns, views and functions. **After the update every organization has the same room as before**: without the new variables there is no limit, and the quotas of buckets stay. Four things change:

- With S3 storage, completing a multipart upload needs the right `s3:ListMultipartUploadParts`. **Add it to the credentials before the update.** Without it, small files keep working and every multipart upload answers `500` when it is completed.
- With `PARCEL_REGISTRATION=open` and no defaults, registration is closed after the update until the operator sets them.
- Once the operator sets a default, it applies to the organizations that exist too. Nothing is deleted, but those above it cannot store more. The self-hosting guide says how to find them.
- Developers, custom roles with `bucket:update` and API keys can no longer change the quota of a bucket. A custom role can get `quota:manage` for that.

Migration `0035` adds the sums of deleted files. It locks the buckets and the files that wait, and adds up the rows that are there, so no number changes. **Stop every server of an older version before the update.** It does not know the sums and would leave them wrong. If one kept running, count the organizations again.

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
| One event for each organization when a default changes | Thousands of rows for one restart, each with the same content |
| Showing the administrator what an organization limits for itself | It is a decision inside the organization, and the administrator cannot act on it |
| Copying the default to each new organization | The first version did. A later change reached only new organizations, and those from before the variable never had a limit |
| The defaults in a page for administrators | A second place for values that sit next to `PARCEL_REGISTRATION`, which they belong to. The page shows them. Can be added later without a change for organizations |
| Stopping the server when registration is open without limits | The administrator could not sign in to see what is wrong, and an update would take the instance down |
| Not counting deleted files and only shortening their five minutes | Fast copies would still fill the disk, and slow downloads of a replaced file would break |
| Ending the downloads of a file when it is deleted | Replacing a file would break every download that is running. An hour is enough for most |
| Letting the downloads of a deleted file finish, however long they take | Anyone who can read a file could keep its room for as long as they like |
| Giving room back at once when an upload is ended or aborted | The bytes are still on the disk, and the request can still write. Repeating it would fill the disk with a small quota |
| Overwriting a refused part in S3 with an empty one | A second request that can fail, and it needs the right to list parts. The refused part has already replaced the saved one by then |
| Ending uploads only through the limits of time | Someone whose quota is held by a mistake or an attack would wait up to a day |
| `EntityTooLarge` or `SlowDown` in S3 for a full quota | The first says that the file is too large for any bucket. After the second one clients send the file again |

## Consequences

- In an organization with a limit, uploads to all its buckets take turns for the last step of each transaction, the same way that uploads to one bucket already do. Each one adds up the buckets of the organization, so many buckets make it slower. With a quota on every level, the check took 1.6 ms for 1,000 buckets and 3.6 ms for 10,000, on an idle Postgres 16 and 18. The way out would be the counter from the alternatives.
- **Many deleted files do not make a check slower**, because it reads one number for each bucket. The first version added up every file that waits. With 200,000 of them in one organization, a quota on every level, 41 buckets and an idle database, the medians were:

  | | Postgres 18, before | after | Postgres 16, before | after |
  | --- | --- | --- | --- | --- |
  | Upload of 1 KiB | 302 ms | 5.8 ms | 298 ms | 6.6 ms |
  | The same in an organization without deleted files | 13 ms | 5.5 ms | 13 ms | 5.4 ms |
  | List of 41 buckets | 1,074 ms | 4.0 ms | 1,235 ms | 2.6 ms |
  | The same in an organization without deleted files | 12 ms | 4.5 ms | 6.0 ms | 2.7 ms |

  Before any file waited, an upload took 4 to 7 ms with both versions of the code. These are medians of 40 uploads and 15 lists.
- The cleanup removes the rows of its files bucket by bucket, so a file counts until the up to 100 files that were claimed with it are deleted. Files from many buckets need more transactions: cleaning up 5,000 rows of 41 buckets took 1.0 second instead of 0.9 on Postgres 18, and 1.4 instead of 0.4 on Postgres 16, measured once.
- If the sum of one bucket is wrong, only the rows of that bucket stay. The cleanup goes on with all others.
- An upload in one request costs one more short transaction where a limit applies. With a default, that is everywhere.
- An upload that holds room also writes one row every 5 seconds, for its progress.
- **The sum of the quotas bounds what is in the storage, with eight things on top:**
  - Multipart uploads that are being completed. The filesystem driver joins the parts into a new file before it deletes them, and only one of both counts.
  - Evidence of decided moderation cases, for 365 days.
  - The spool directory of the S3 driver, for files that are on their way to the storage.
  - Deleted files that S3 storage keeps for its readers, as Versity S3 Gateway does, for up to a minute.
  - The trash of MinIO. It moves files and parts that were deleted or replaced to `.minio.sys/tmp/.trash`, and empties that every 5 minutes. Someone who sends one part again and again fills it as fast as their line allows: 1 GB in 12 seconds, with a quota of 64 MiB. [A setting](../storage/s3-compatibility.md#rules-for-the-bucket) of MinIO empties it every few seconds.
  - What is left of parts that a client left out. The driver overwrites each with one byte, which takes about 9 KB and two files on the disk of MinIO until the finished file is deleted. Each needs 5 MiB of free room first, so with a quota of 64 MiB that is about 110 KB for one file.
  - Blocks that Garage has not deleted yet. Garage deletes them about 10 minutes after files and parts were deleted, replaced or left out. With a quota of 64 MiB, 8 uploads with a left-out part of 50 MiB over REST and 8 over S3 put 839 MB there for these minutes.
  - What a crash leaves behind. A file that was stored in the moment before is deleted within 24 hours. On a disk, a part that was stored and not saved is there twice if it is sent again, until its upload ends. Each crash leaves at most the uploads that were running. MinIO still had the parts among them after half an hour, and restarting it removed them. The same happens if the storage needs longer than 10 minutes after the sender of a part has left.
- Organizations without a limit are not bounded at all.
- Someone at their limit waits five to six minutes after deleting files, longer if someone is downloading them, and up to an hour if they are large.
- **What one person can store at most** is the default for a personal workspace plus the number of organizations they may create, each with the default for organizations. With open registration this is for each account, and someone can register several.
- Replacing a large file needs room for both files, also when the new one is not larger.
- Two uploads that replace the same file at the same time can be refused at the limit of files, although one after the other would fit.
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

The tests run against the API, on Postgres 16 and 18, in the files `*quota*_test.go`, `*_uploads_test.go`, `organization_limit_test.go` and `registration_guard_test.go` of `backend/internal/httpapi`. [Security review 1](../design/reviews/opus-quotas-review-1.md) found bytes that no quota counted and uploads that nobody could end. The sections above have the fixes. [Security review 2](../design/reviews/opus-quotas-review-2.md) found that slow downloads kept deleted files on the disk without counting, that tiny parts got around the quota of files, and six smaller points. They are fixed too. The last one was the speed of the check with many deleted files, see [consequences](#consequences). [Security review 3](../design/reviews/opus-quotas-review-3.md) found that refused and ended parts stayed in S3 storage without counting, [security review 4](../design/reviews/opus-quotas-review-4.md) that MinIO keeps parts inside finished files, [security review 5](../design/reviews/opus-quotas-review-5.md) that it keeps parts whose sender left, [security review 6](../design/reviews/opus-quotas-review-6.md) that an upload took parts again when completing it took longer than 15 minutes, and [security review 7](../design/reviews/opus-quotas-review-7.md) that a busy database could still cause that. All five are fixed. The fixes for review 7 were tested, but not reviewed again.

- **Every way to store a file, for every limit.** `TestEachQuotaStopsWhatNeedsMore` and `TestEmptyFilesDoNotGetAroundTheQuota` use ten ways: with and without a length, with an API key, over a share link and a signed URL, in parts, and four kinds of S3 requests. They cover size and files, for a bucket, a project, the organization by its owners and by the operator, one after the other and at the same moment. Reading and deleting keep working.
- **Parallel uploads across buckets.** `TestAnOrganizationQuotaHoldsAcrossBuckets` sends 40 uploads at once to six buckets in several projects. Exactly as many are stored as fit, and another organization notices nothing.
- **Uploads under way.** `TestUploadsUnderWayHoldTheirRoom` and `TestUploadsUnderWayCountAsFiles` keep uploads open and send more. Without the reservation, which is how Parcel worked before, the first one fails.
- **Replacing and a lower limit.** `TestReplacingAFileNeedsRoomForBoth` covers two replacements of one file at once, and what still works after the quota was set below the use. `TestAQuotaSetDuringAReplacementCountsBothFiles` sets one while the new file is arriving.
- **Bytes that are still arriving.** `TestArrivingBytesBelongToTheirRequest` keeps an upload open over REST and S3 while its multipart upload is aborted or completed, its bucket is deleted, or the file it replaces is deleted, made smaller or removed by the operator. The use never falls below what is on the disk.
- **Deleted files.** `TestDeletedFilesCountUntilTheyAreGone` replaces, copies, deletes and aborts, and compares the use with the disk. `TestDeletedFilesOfADeletedBucketStillCount`, `TestAnUploadThatIsNotPublishedCountsUntilItIsGone`, `TestAStoredFileCountsWhenItsUploadCannotBeSettled` and `TestReportedFilesCountUntilTheOperatorDecides` cover the other places. `TestDeletedFilesCountWhileSomeoneDownloadsThem` keeps slow downloads open over REST, S3 and a signed URL, and also counts the files that the server holds without a name. `TestADownloadKeepsItsHourAfterALateCleanup` covers a file with an older cleanup. `TestAFileIsDeletedOnceNobodyReadsIt` and `TestOpeningWaitsForADeletion` cover the locks in `backend/internal/storage/filesystem`. `TestTemporaryFilesOfACrashGoWithoutHarmToUploads` starts a second server while uploads arrive.
- **The sums of deleted files.** `TestSumsOfDeletedFilesMatchTheirRows` compares them with the rows after each step: replacing in every way, copies, deletions, aborted, completed and failed uploads, reservations that expire, files with a reader, every decision about a case, evidence that expires, and a deleted bucket. It runs with and without a limit, on a disk and on S3 storage. `TestSumsOfDeletedFilesHoldUnderLoad` does these things at the same time, together with the cleanup and recounts that must find nothing wrong. `TestQuotasDoNotReadTheRowsOfDeletedFiles` locks the rows and reads quotas, use and lists meanwhile. `TestAFileCountsOnceWhenItsReservationEndsBeforeItsUpload` ends a reservation while the finished file is being saved. `TestARecountCorrectsSumsOfDeletedFiles` covers wrong sums, also of deleted buckets, and `TestAWrongSumOnlyStopsTheCleanupOfItsBucket` that one with more rows than the cleanup takes at once does not hold up the others. `TestABusyBucketDoesNotStopTheCleanupOfOthers` covers a bucket that something else keeps locked.
- **Small parts.** `TestAnUploadHasOnePartBelowFiveMebibytes`, also with 20 of them at the same moment.
- **Uploads that only hold room.** `TestAnUploadThatOnlyHoldsRoomEnds`, `TestOnlyAClientThatLeavesIsLoggedAsGone`, `TestASlowSenderDoesNotWaitForTheAnswer`, `TestAnUploadEndsWithItsLease`, `TestAnUploadEndsWithTheAccessOfItsSender` and `TestOneLinkHoldsRoomForThreeUploads` use sessions, API keys, signed URLs, parts and S3. `TestOwnersSeeAndEndRunningUploads`, `TestRunningUploadsNameOnlyWhatTheCallerReads` and `TestTheOperatorEndsRunningUploadsWithoutNames` cover the list, ending, other organizations and missing permissions.
- **Giving room back.** `TestFailedUploadsGiveTheirRoomBack` covers wrong checksums, broken connections, aborted and forgotten uploads in parts, reservations that end while the upload goes on, a deleted bucket and a database error. `TestAnUploadIsSavedOnlyIfItStillHoldsItsRoom` takes the room away while the storage has the file, and also uses a slow storage. `TestAReservationIsRenewedWhileBytesArrive` is in `backend/internal/objects`.
- **Nobody raises their own limit.** `TestNobodyInAnOrganizationGetsAboveTheInstanceLimit` tries it on every level, also after the operator lowered the limit. `TestAnOutdatedChangeOfAQuotaIsRefused` covers changes at the same time, on every level. `TestUsageNamesOnlyTheProjectsOfTheCaller` covers custom roles, project access and keys. `TestOnlyQuotaManagersSetQuotas` covers strangers, a developer, a custom role with everything else, project access as an admin, API keys and service accounts. `isolation_test.go` calls every route as an outsider, with each role, with each single scope and with the IDs of another organization.
- **The operator.** `TestOnlyTheOperatorSetsTheQuotaOfAnOrganization`, `TestTheOperatorSeesSizesAndNoContents` and `TestOnlyTheOperatorChangesTheOrganizationLimitOfAPerson` cover the routes of the administrator.
- **Defaults.** `TestOrganizationsFollowTheDefaultsOfTheInstance` changes them for organizations and personal workspaces. `TestAChangedDefaultIsInTheActivityOfThoseItReaches` covers who sees the event. `TestRegistrationStaysClosedWithoutLimits` covers each missing value, and that the administration stays open. `TestRegistrationClosesWhenAnotherServerDropsTheLimits` covers two servers.
- **Organizations for each person.** `TestAPersonCreatesAsManyOrganizationsAsTheLimit`, `TestSimultaneousOrganizationsDoNotPassTheLimit` and `TestAHelperAccountDoesNotFreeAPlace`.
- **Notices.** `TestEachQuotaGivesNoticeOnceAtEachThreshold`, `TestSimultaneousUploadsGiveOneNotice`, `TestTheOperatorChoosesTheThresholds` and `TestOnlySavedFilesGiveNotice`.
- **Locks.** `TestLocksOfQuotasDoNotBlockEachOther` mixes uploads, aborts, deleted service accounts, changes on every level, recounts and the maintenance tasks. PostgreSQL ends none of them, and all numbers are right after it. `TestTheCleanupLocksTheBucketBeforeItsFiles` and `TestADecisionLocksTheBucketBeforeItsCase` cover the order for deleted and kept files.
- **Do the tests notice a missing check?** For the first version, 58 changes each removed or weakened one check, lock, reservation or audit event in the code or a migration. For limits of files, owners, people and defaults, the guard of registration and the notices, there were 72 more. The first pass showed three gaps in the tests: parallel uploads when only a project has a limit, another size for personal workspaces, and who may read the use of a project. They are closed, and a test now fails for 70 of the 72. The other two remove the first of two checks of `quota:manage`; without both, a test fails. For the fixes of review 2 there were 28 more. The first pass showed two gaps, which are closed: asking for more room after it was lost, and the hour of a download when an older cleanup of the same file was still waiting. A test now fails for 26. The other two change nothing, because access to a project never includes members or keys. For the sums of deleted files there were 36 more. The first pass showed two gaps, which are closed: a reservation that ends after the size of its file was written down, and the lock of a deleted bucket. A test now fails for 34. The other two are about a row whose upload still holds room. It begins with 0 bytes, and the cleanup does not take it in the 24 hours that an upload can last.
- **Migrations.** `TestOrganizationsKeepTheirRoomWithTheQuotasMigration` upgrades a database with buckets in use. No organization gets a quota, and no number changes. `TestTheAuditLogTellsWhoCreatedAnOrganization`, `TestUnfinishedUploadsCountAfterTheUpgrade` and `TestWaitingFilesCountAfterTheUpgrade` cover what the later ones derive.
