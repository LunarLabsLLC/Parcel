# S3 compatibility

S3 appears in Parcel in three places. Do not mix them up:

1. **[Parcel as a client](#parcel-as-a-client).** Parcel can keep its files in any S3-compatible service.
2. **[Attached buckets](#attached-buckets).** Parcel shows the files of a bucket that already exists somewhere else, without copying them.
3. **[Parcel as a server](#parcel-as-a-server).** Tools such as `aws`, `rclone` and `mc` talk to Parcel buckets.

## Parcel as a client

### Operations Parcel sends

| Operation | Used for |
| --- | --- |
| `HeadBucket` | Startup and `/readyz` |
| `PutObject` | Uploads |
| `GetObject` with `Range` and `If-Match` | Downloads, in ranges of up to 8 MiB |
| `HeadObject` | Size of a stored file |
| `DeleteObject` | Cleanup |
| `CreateMultipartUpload`, `UploadPart`, `ListParts`, `CompleteMultipartUpload`, `AbortMultipartUpload` | Large files. `ListParts` finds parts that the client left out, and Parcel overwrites them with a single byte |

One download gets at most 8 MiB for each answer time of the storage: 219 MiB/s were measured when it answers after 20 ms, and 102 MiB/s after 60 ms. That matters only for a fast line to distant storage.

The credentials need these rights on one bucket and nothing else. On AWS that is `s3:ListBucket` for `HeadBucket`, and `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject`, `s3:AbortMultipartUpload` and `s3:ListMultipartUploadParts` on its objects.

### Tested servers

Tested means that the driver suite and the full path through the HTTP API passed on 2026-12-29.

| Server | Version | Result |
| --- | --- | --- |
| RustFS | 1.0.6 | Passed |
| Garage | 2.5.0 | Passed. Deleted data [stays for about 10 minutes](#rules-for-the-bucket) |
| Versity S3 Gateway | 1.11.0 | Passed, part of the regular test run |
| MinIO (Chainguard build) | RELEASE.2026-12-21 | Passed. The upstream project is archived |
| Amazon S3, Cloudflare R2, Ceph RGW, SeaweedFS | | Not tested. Their documentation lists every operation above |

Notes for single services are in [ADR 0002](../adr/0002-storage-abstraction.md#compatibility-notes).

### Rules for the bucket

- Give Parcel its own bucket or its own prefix (`PARCEL_S3_PREFIX`), and let nothing else write there.
- Turn off versioning, or deleted files keep using space.
- Do not add lifecycle rules that delete objects. PostgreSQL would still list them.
- With MinIO, set `MINIO_API_DELETE_CLEANUP_INTERVAL=5s` on its server and leave free space on its disk. MinIO moves deleted and replaced files and parts to a trash, and quotas do not count it. By default it empties the trash every 5 minutes, and sending one part again and again put 1 GB there in 12 seconds. With the setting, the same took up to 500 MB and was gone 3 seconds later. MinIO follows it from its sixth minute on.
- With Garage, leave free space on its disk. It deletes the blocks of deleted and replaced files and parts about 10 minutes later, and quotas do not count them. 16 uploads that each left out a part of 50 MiB put 839 MB there for these minutes.
- Abort rules for unfinished multipart uploads are safe from eight days up. Parcel ends its own after seven.

### Check another server

```sh
PARCEL_TEST_S3_ENDPOINT=https://s3.example.com \
PARCEL_TEST_S3_ACCESS_KEY_ID=… \
PARCEL_TEST_S3_SECRET_ACCESS_KEY=… \
go test ./backend/internal/storage/s3/
```

The test creates a bucket named `parcel-test` unless `PARCEL_TEST_S3_BUCKET` names one, so use a test account.

A server may keep data that its API does not show. If you can read its disk, set `PARCEL_TEST_S3_DISK` to the directory that has the buckets, and run `go test ./backend/internal/httpapi/ -run TestAFinishedFileHidesNoParts` too. This one also needs a PostgreSQL in `PARCEL_TEST_DATABASE_URL`.

## Attached buckets

An attached bucket shows an existing bucket at MinIO, Garage, R2, AWS or another S3-compatible service. Parcel copies nothing and never writes there. It keeps an index in PostgreSQL and reads the files on demand.

### Operations Parcel sends

`ListObjectsV2`, `HeadObject` and `GetObject`, each with the header `Parcel-Attached: 1`. The credentials need `s3:ListBucket` on the bucket and `s3:GetObject` on its files. Give them nothing else.

### Attach

```http
POST /api/v1/orgs/acme/projects/web/attached-buckets
{
  "name": "archive",
  "endpoint": "https://s3.eu-central-1.amazonaws.com",
  "region": "eu-central-1",
  "bucket": "acme-archive",
  "prefix": "2026/",
  "path_style": false,
  "access_key_id": "…",
  "secret_access_key": "…"
}
```

- Before it stores anything, Parcel lists one file and starts to read it. If that fails, `422 attachment_refused` names the field and the reason.
- `POST …/attached-buckets/test` takes the same body, runs the same checks and stores nothing. It answers `200` with the result of `reach_endpoint`, `list_bucket` and `read_object`.
- The credentials are encrypted in the database and never returned. The API shows the last characters of the access key ID.
- Replace the credentials with `PATCH …/buckets/{bucket}/attachment`.
- `DELETE …/buckets/{bucket}` detaches. Parcel forgets the index and the credentials, and deletes S3 access keys that are limited to the bucket. Nothing changes in the other storage. `GET …/buckets/{bucket}/dependents` counts those keys beforehand.

| Reason | Meaning |
| --- | --- |
| `endpoint_unavailable` | Parcel does not use this endpoint, it does not answer over HTTPS with a valid certificate, or it does not answer like an S3 service. The answer does not say which. The [operator](../self-hosting/single-node.md#attach-existing-buckets) decides which endpoints can be attached and finds the cause in the log |
| `access_denied` | The credentials cannot list the bucket |
| `read_refused` | The credentials can list the bucket but not read a file |
| `bucket_not_found`, `wrong_region` | As they say |

### What works

| Action | Attached bucket |
| --- | --- |
| List, read, ranges, previews, through the REST API and S3 endpoint | Yes |
| Public bucket, signed links, presigned S3 URLs | Only when the operator [trusts the endpoint](../self-hosting/single-node.md#attach-existing-buckets) and the sharing policy allows sharing attached files. Private until then |
| Copy a file out of it with S3 `CopyObject` | Yes |
| Scans, quarantine, reports | Yes, by [the rules for attached files](../adr/0007-content-moderation.md#attached-buckets) |
| Upload, change metadata, delete | `409 bucket_read_only`. There is no mode for writing |
| Quota | Not available. Parcel stores nothing |

### How fresh the index is

Parcel compares the bucket every 15 minutes, and at once with `POST …/buckets/{bucket}/attachment/sync`. `attachment.synced_at` is the end of the last complete comparison.

Between two comparisons, Parcel never serves other bytes than the index describes. Before each read it checks ETag, size and modification time, and it reads with `If-Match`. When something differs, Parcel asks for the key with `ListObjectsV2`:

- The listing shows a new version: the request gets `503 object_changed`, and the next request gets the new file. The file keeps its ID, its cases and its links.
- The listing no longer has the key: the request gets the same answer, and the file is gone from Parcel too. A quarantined file stays until an administrator decides.
- Anything else, such as an error page, an outage or refused credentials: `502 attachment_unavailable`, and nothing changes in Parcel.

New files appear with the next comparison.

A failed comparison keeps the files it found before. `attachment.last_error` says why it failed and `attachment.last_attempt_at` when. While a comparison runs, `attachment.found_objects` counts up.

### Limits

- 1,000,000 files and 20 minutes of work for one comparison. Use `prefix` to split a larger bucket.
- One comparison at a time for each organization, and four on the instance. After a minute, another bucket gets its turn, and the first one goes on later where it stopped. New credentials wait until the running comparison has ended. The buckets of a suspended organization wait.
- One file at a time is scanned for each organization. The other storage has to send at least 512 KiB per second, without a pause of more than 30 seconds. A slower scan fails and is tried again later. Files above 5 GiB count as too large to scan, and the policy of the operator decides what happens to them.
- 10 requests per minute and organization to test, attach, reconnect or sync, and four connections being tested at a time on the instance.
- The media type is guessed from the file name, because a listing does not contain it. Metadata and cache headers of the other storage are not shown.
- Files have no SHA-256: `checksum_type` is `unknown`. Their ETag is the one of the other storage, unchanged. It is not always an MD5 value, so Parcel only compares it.
- `skipped_objects` counts files that Parcel left out, because the key is [not valid in Parcel](../../packages/contracts/openapi.yaml), the operator does not allow the type or size, or the listing says that the file is larger than 5 TiB.
- The endpoint is an origin such as `https://s3.example.com`. Services with a path in their endpoint, such as Supabase, do not work.
- An attached bucket cannot be attached again by another Parcel. Attach the storage behind it.

### Tested servers

Versity S3 Gateway 1.11.0, in the regular test run. The operations are a part of those that the [storage driver](#tested-servers) uses, but nobody has attached a bucket at another service yet.

## Parcel as a server

The operator turns the endpoint on with [`PARCEL_S3_API_URL`](../self-hosting/single-node.md#s3-endpoint). It needs its own host name.

### Connect

Create an access key while signed in. The secret is shown once:

```http
POST /api/v1/orgs/acme/s3-keys
{ "name": "backup", "scopes": ["bucket:read", "object:read", "object:write", "object:delete"], "bucket_id": "…", "expires_at": null }
```

| Setting | Value |
| --- | --- |
| Endpoint | The value of `PARCEL_S3_API_URL`. `GET /auth/config` has it in `s3`, with region and addressing. `s3` is null while the endpoint is off |
| Region | `us-east-1` |
| Bucket | The name of the Parcel bucket |
| Addressing | Path style, or virtual-hosted style when the operator has a wildcard name |

- Scopes are `bucket:read`, `object:read`, `object:write` and `object:delete`. A key can be limited to a project or a bucket.
- The rights are cut down to the current rights of the person who created the key, on every request.
- There is no rotation. Create a second key, move the clients, then revoke the first.

For builds and other automation, use a key of a [service account](../adr/0010-roles-teams-service-accounts.md#service-accounts). It does not depend on a person:

```http
POST /api/v1/orgs/acme/service-accounts/{service_account_id}/s3-keys
{ "name": "nightly", "scopes": ["object:list", "object:write"], "bucket_id": "…", "prefix": "backups/" }
```

- The key is for this bucket and, with `prefix`, only for keys that begin with it. The prefix ends with `/`. Clients must then list with a prefix that begins with it.
- Scopes are `object:list`, `object:read`, `object:write` and `object:delete`. `CopyObject` needs reading and writing, `ListMultipartUploads` needs listing and writing.
- It cannot use `ListBuckets`. Give the client the name of the bucket.
- It ends after 90 days, or at `expires_at`. `POST …/s3-keys/{s3_key_id}/rotate` gives a new access key ID and secret. The old pair works for 24 more hours, or for `grace_period_seconds`, at most seven days.

### Operations

| Group | Implemented |
| --- | --- |
| Buckets | `ListBuckets`, `HeadBucket`, `GetBucketLocation` |
| Listing | `ListObjectsV2`, `ListObjects` |
| Objects | `PutObject`, `GetObject`, `HeadObject`, `DeleteObject`, `DeleteObjects`, `CopyObject` |
| Multipart | `CreateMultipartUpload`, `UploadPart`, `UploadPartCopy`, `CompleteMultipartUpload`, `AbortMultipartUpload`, `ListParts`, `ListMultipartUploads` |
| Conditions for reading | `If-Match`, `If-None-Match`, `If-Modified-Since`, `If-Unmodified-Since`, `If-Range`, `Range` |
| Conditions for writing | `If-None-Match: *`, `If-Match` with one ETag |
| Signing | Signature Version 4 in headers and in presigned URLs up to seven days, signed and unsigned payloads, signed and unsigned `aws-chunked` with trailing checksums |
| Checksums | `Content-MD5`, and `x-amz-checksum-…` with CRC32, CRC32C, CRC64NVME, SHA-1, SHA-256, SHA-512, MD5, XXHash64, XXHash3 and XXHash128. See [Checksums and ETags](#checksums-and-etags) |
| Addressing | Path style and virtual-hosted style |

Three more operations answer only what clients ask at the start:

| Operation | Answer |
| --- | --- |
| `CreateBucket` | `BucketAlreadyOwnedByYou` for an existing bucket. It never creates one |
| `GetBucketVersioning` | Versioning is off |
| `GetObjectTagging` | No tags |

Everything else answers `501 NotImplemented`. So do parameters and headers that Parcel would have to ignore, such as `Content-Encoding`, object tags and server-side encryption keys, because a client would think they were stored.

### Rules that differ from Amazon S3

- **Moderation and sharing apply.** A quarantined file answers `AccessDenied`. A presigned URL that reads, lists or copies counts as a signed link: it works only while the instance [allows signed links](../self-hosting/single-node.md#share-files-publicly). That includes `ListBuckets`, `ListMultipartUploads` and questions about a bucket, such as `HeadBucket`. For one file, `GET`, `HEAD` and the tags answer `503` until a waiting scan is done, and `NoSuchKey` when the file is blocked or under review. Presigned uploads, with `ListParts`, and deletions keep working. Requests signed in the header are reads by a member.
- **A bucket of another organization answers `NoSuchBucket`,** the same as a missing one.
- **One range for each request.** A `GET` with several ranges answers `200` with the whole file.
- **An upload needs room before it arrives.** The announced length of a part, an object or a copy counts against the quotas of the bucket, the project and the organization from the start, and so does the file itself. Replacing a part or an object needs room for both. Deleted and replaced objects count until they are gone from the disk, five to six minutes later, or up to an hour while someone downloads them.
- **A full bucket, project or organization answers `403 QuotaExceeded`.** The message says which one is full, and whether it is the size or the number of files. A multipart upload counts as one file from its start. Amazon S3 has no such error; clients show it and do not try again.
- **An upload has to go on.** A request that sends less than 1 MiB in 5 minutes, or nothing for a minute, or that takes longer than 24 hours, answers `400 RequestTimeout`. This does not count for the rest of a body that is smaller, and only applies to parts and where a quota holds. If someone who manages the quotas ends the upload, the answer is `403 AccessDenied` with that reason.
- **One presigned URL can receive three uploads at the same time.** More answer `503 SlowDown`. This also applies only to parts and where a quota holds.
- **An upload can have one part below 5 MiB.** A second one answers `400 InvalidArgument` as soon as it is sent. Amazon S3 accepts it and refuses to complete the upload. Uploading the small part again works, also with another size.
- **The same part twice at the same time.** While one request stores a part, another one with the same number answers `503 SlowDown`, and the client tries again. Amazon S3 takes both and keeps the later one. If Parcel stops while it stores a part, its number stays taken for up to 15 minutes. aws-cli tries three times within two seconds and then fails with `AWS_ERROR_S3_SLOW_DOWN`. Start the upload again: a new one works at once.
- **Parts and completing do not overlap.** Completing answers `503 SlowDown` while a part of the upload is being stored, and a part does while the upload is being completed.
- **Completing twice at the same time.** While one request completes an upload, another one with a different list of parts answers `OperationAborted`. The same list gets the same answer, also later, until the file is replaced.
- **Object keys follow Parcel's rules:** no leading `/`, no `.` or `..` as a path segment, no control characters.
- **ACLs:** only `private` and `bucket-owner-full-control` are accepted, and both change nothing. Bucket visibility decides who can read.
- **Large uploads:** one request carries at most `PARCEL_MAX_UPLOAD_BYTES`. Unfinished multipart uploads end after seven days.
- **Audit log:** uploads and deletions name the access key, as they do for API keys.

### Checksums and ETags

They are independent of each other. Compare files with a checksum, not with an ETag.

- **Checksums.** Parcel calculates the algorithm that the client chose and refuses the upload with `BadDigest` when it differs. It keeps the value and returns it for `GetObject` and `HeadObject` with `x-amz-checksum-mode: ENABLED`. A file that was uploaded in one piece without a checksum gets its SHA-256.
- **Multipart uploads.** CRC32 and CRC32C can cover the whole file or be a checksum of the part checksums, CRC64NVME covers the whole file. The others are always a checksum of the part checksums, with `-N` at the end.
- **ETags of files in Parcel.** A single upload has the MD5 of the content. A multipart upload has the MD5 of the MD5 values of its parts, then `-` and the number of parts.
- **ETags of attached files** are passed on as the other storage sends them.
- **Files from before this version** keep the ETag they had, which is not an MD5 value. Parts that were already uploaded when you update get an ETag that is not the MD5 of the part, and so does the file made from them. Clients that compare MD5 values report a difference. To avoid that, let unfinished multipart uploads end before you update, or start them again.

### Presigned URLs

A presigned URL is not a share link. Whoever has it acts with the access key that signed it:

| | Presigned S3 URL | Share link |
| --- | --- | --- |
| Ends early | Only with its key: revoke the key, let it expire, or take the right from its creator. That ends all URLs of the key | Can be revoked alone |
| Longest lifetime | Seven days, or less when the sharing policy says so | Set by the sharing policy |
| List of existing ones | None. Parcel does not know which URLs a key signed | Yes |

- Parcel checks the sharing policy each time the URL is used. A URL that was signed for longer than the policy allows answers `AccessDenied`, also when it was signed before the policy changed.
- A URL that reads or lists works only while the role of the person who made the key, or of its service account, has `shares.create`. Viewers do not have it. Their keys still work for requests signed in the header.
- **Presigned URLs do not get around passwords.** One that reads, lists or copies a file answers `AccessDenied` where the sharing policy does not allow links without a password. One that reads or copies a file also does while that file has an active share link with a password. For a copy, the bucket and the file of the source count. Uploads and requests signed in the header are not affected.
- When the policy allows only links that can be revoked one by one, every presigned URL answers `AccessDenied` with that reason. `POST …/presign` in the REST API answers `403 presigned_links_off`.
- Signed URLs from the REST API follow the same policy, and those made with an API key also [end with their key](../adr/0010-roles-teams-service-accounts.md#signed-urls-made-with-a-key). They do not say when they were made, so Parcel compares the time they have left: after the longest lifetime becomes shorter, a URL with more time left than that answers `403 share_policy_violation`, and works again once less is left.
- A copy (`CopyObject`, `UploadPartCopy`) with a presigned URL also needs a source that may be shared. A source in an attached bucket that only members can read answers `AccessDenied`.
- Give a key only the bucket and the scopes it needs, and an expiry, when you sign URLs for others with it.

### Tested clients

These ran against Parcel on 2026-12-27. They are in the [regular test run](../../backend/internal/httpapi/s3_clients_test.go), over HTTP and HTTPS. The SDK for Go runs inside the API tests, over HTTP only.

| Client | Version | What the test does |
| --- | --- | --- |
| AWS CLI | 2.44.8 | `sync` both ways, `cp`, `mv`, `rm`, streams, presign, conditional write, nine checksum algorithms |
| rclone | 1.76.1 | `sync --checksum`, `check --download`, server-side move, changed times, streams, `purge` |
| restic | 0.20.0 | `init`, `backup`, `restore`, `forget --prune`, `check --read-data` |
| MinIO client `mc` | Chainguard build, pinned by digest | `mirror` both ways, `diff`, `cp`, `rm`. The upstream project is archived |
| s3cmd | 2.4.0 | `sync` both ways, `cp`, `get`, `del`, virtual-hosted style |
| AWS SDK for JavaScript | 3.1197.0, Node 26 | Objects, ranges, multipart, copy, listing, presigned URLs, path and virtual-hosted style |
| AWS SDK for Go v2 | 1.119.0 | Every operation above, in process |

**Presigned uploads with the JavaScript SDK:** create the client with `requestChecksumCalculation: "WHEN_REQUIRED"`. By default the SDK puts the checksum of an empty body into the URL, and Parcel then refuses the real body with `BadDigest`.

### Not implemented

Later, when someone needs it: creating and deleting buckets, object tags, bucket CORS, `PostObject` forms, `GetObjectAttributes`, versioning, lifecycle rules.

Not planned:

| Feature | Instead |
| --- | --- |
| ACLs and bucket policies | Parcel roles, key scopes and bucket visibility |
| Signature Version 2 and 4A | Version 4 |
| Session tokens | Access keys with an expiry |
| Object Lock, replication, S3 Select, Inventory, torrent | Nothing |
| Website hosting | Needs an origin for each bucket, see [ADR 0005](../adr/0005-untrusted-content-origin.md) |

### Design rules

1. A request passes the same authorizer, quota, moderation and audit code as the REST API.
2. Signature Version 4 needs the secret itself, so S3 secrets cannot be stored as hashes. They are separate from API keys and encrypted with a key derived from `PARCEL_SECRET_KEY`. See [ADR 0004](../adr/0004-tenancy-and-authz.md#s3-access-keys).
3. Every operation has a test for a wrong signature, an old signature, an expired URL, a missing scope and a key of another organization, project or bucket: `TestS3AccessIsDeniedByDefault`. It fails when an operation is added without them.
