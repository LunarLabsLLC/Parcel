# ADR 0002: Storage abstraction

- Status: accepted. The driver interface, the filesystem driver, the S3 driver and read-only attached buckets are implemented.
- Date: 2026-12-27

## Context

Self-hosters bring different storage: a disk, a NAS, a MinIO or Garage cluster, Cloudflare R2, Amazon S3. Some already have buckets full of files. Parcel must work on all of them, and must not depend on features only some of them have.

## Decision

### PostgreSQL knows, storage holds

PostgreSQL is the source of truth for which objects exist, who owns them, their size, checksum and headers. The storage backend holds bytes under keys that Parcel picks. Listing, quotas, permissions and search never ask the backend.

### A small driver interface

| Method | Meaning |
| --- | --- |
| `Put(key, reader)` | Store all bytes or nothing. Returns size and SHA-256 |
| `Open(key, offset, length)` | Read a range |
| `Size(key)` | Stored size |
| `Delete(key, cutReaders)` | Remove; succeeds when the key is already gone. Refuses with `ErrInUse` while someone reads the file, or ends the reading with `cutReaders` |
| `CreateMultipart`, `PutPart`, `CompleteMultipart`, `AbortMultipart` | Large uploads in parts |
| `Check()` | Is the backend usable? Drives `/readyz` |

Every driver passes the same conformance suite (`storage/storagetest`). Bucket policies, ACLs, object tags, versioning, lifecycle rules, events and conditional writes of the backend are deliberately not used, because support for them varies.

### Managed objects use opaque keys

A stored file is named `v1/<organization>/<bucket>/<xx>/<random>`. The name a user gives an object is only a column in PostgreSQL. This has three effects:

1. A user's key never reaches a filesystem path, so there is nothing to traverse.
2. Replacing an object writes a new file and then switches one row in a transaction. A reader sees the old or the new content, never a mix, and a failed upload changes nothing.
3. Renaming or moving an object is a metadata change.

The cost: someone looking at the raw disk sees random names, and restoring needs the database. Back up both.

### Files are cleaned up through an outbox

An upload first inserts a row in `storage_cleanup` that says "delete this file in 24 hours". The transaction that publishes the object removes the row. If the process dies in between, the row stays and the worker deletes the file. Replaced and deleted files are queued with a five-minute delay so downloads already running can finish. Their rows have the size and the bucket, because these files [count toward the quotas](0011-organization-quotas.md#deleted-files-count-until-they-are-gone) until they are gone. A file that someone is still downloading then is tried again every two minutes, and cut off within an hour.

The parts of a multipart upload end the same way. The transaction that completes, aborts or expires an upload also queues the removal of its parts, so a crash right after it leaves nothing behind. The driver ends an upload before it deletes the parts, and refuses a part that arrives later.

### Filesystem driver

Files are opened through `os.Root`, which refuses paths and symbolic links that leave the storage directory. A write goes to a temporary file, is synced, is renamed into place, and then the directory is synced. The parts of an upload share a directory. To end the upload, the directory is renamed first and deleted after that, so a late part finds no place to go.

Someone who reads a stored file holds a shared lock on it (`flock`), and the driver deletes a file only under the exclusive one. After it has the shared lock, it checks that the file still has a name. So the storage has to support these locks, as local file systems do.

Temporary files are in `tmp/`, and the driver locks each one while it writes. Files there without a lock are from a crash. They are deleted when the server starts, and by a task once nobody has written to them for 24 hours.

### S3 driver

The driver uses nine object operations and one bucket operation, listed in [S3 compatibility](../storage/s3-compatibility.md). It writes each upload to a local spool file first, because the size and the checksum must be known before the object is sent, and because a failed request can then be repeated.

- Ceiling: the spool directory needs room for the largest upload times the number of uploads at once. A single upload is limited to 5 GiB by default (`PARCEL_MAX_UPLOAD_BYTES`); larger files use multipart, which spools one part at a time.
- Way out if that hurts: stream uploads above a threshold as a backend multipart upload.

**Before the driver completes an upload, it reads the list of its parts and overwrites each one that is left out with a single byte.** MinIO keeps parts that are left out inside the finished object until that is deleted, and its API does not show them. With a quota of 64 MiB, 8 uploads left 419 MB there and counted 8 bytes. Other storage deletes them, but the driver does not rely on it. An empty part would leave nothing at all, but Garage refuses those. Large uploads that leave out many parts take longer to complete, one request for each.

**A request that writes to the storage goes on for up to 10 minutes after its sender has left**, and the room of the upload is held until it has ended. The first version cancelled it at once. MinIO then kept what it had so far where its API does not show it, or stored the part after Parcel had stopped counting it: in 70 seconds, 8.7 GB stayed there with a quota of 64 MiB.

**A download is many requests for up to 8 MiB each, and none stays open for longer than a minute.** Versity S3 Gateway keeps a deleted file until its last reader has left. With one request for the whole file, slow readers kept files there that nothing counted. A range of 8 MiB usually fits into the buffers of the connection. Where it does not, the minute ends the request, and the driver asks for the rest when the reader goes on.

- Every request after the first has `If-Match` with the ETag of the first answer. The driver also compares the ETag and the length of each answer, for storage that ignores the condition. So a reader never gets parts of two objects. The download ends with an error.
- If the object is gone, the driver returns `ErrGone`.
- This costs one more round trip for each 8 MiB. Against a local server, one download reached 1,300 to 1,600 MiB in a second, and with a single request at least 2,100.
- The scan for malware and the check of a completed upload read the whole object in one request. Nobody outside can slow them down.

The SDK's automatic CRC checksums are switched to "when required", since older S3-compatible servers reject the extra headers. Parcel verifies SHA-256 itself.

### Attaching existing buckets without migration

A bucket is managed or attached:

| | Managed | Attached |
| --- | --- | --- |
| Backend key | Random, chosen by Parcel | The existing key |
| Where | The instance's storage | An endpoint, bucket and prefix the user names |
| Who may write there | Only Parcel | Anything but Parcel |
| Checksums | SHA-256 always | Unknown |
| Overwrite | Atomic switch | Whatever the backend does |

Rules for attached buckets:

1. Attaching copies nothing. Parcel lists the backend with `ListObjectsV2` into the same `objects` table and repeats this on a schedule. The table is a cache in this mode, and the interface says when it was last refreshed.
2. Every read sends `If-Match` with the ETag Parcel indexed, and compares ETag, size and modification time of the answer. If the object changed behind its back, Parcel refreshes the row instead of serving new bytes with old headers. The row keeps its ID, so cases and links survive. Only a listing of the key changes or removes a row: an outage, an error page or refused credentials change nothing. An ETag is compared as text and never read as an MD5 value. The time matters because a multipart ETag, or a server that ignores `If-Match`, does not prove that the content is the same.
3. Attached buckets are read-only. Writing would need a second, explicit choice and is not built.
4. Detaching removes Parcel's rows and never touches the backend.
5. Credentials are encrypted with a key derived from `PARCEL_SECRET_KEY`, are write-only in the API and never appear in logs.
6. The endpoint is chosen by a tenant, so it is a server-side request forgery risk. Requests go through a dialer that refuses private, loopback and link-local addresses after DNS resolution. Only endpoints in `PARCEL_ATTACH_TRUSTED_ENDPOINTS` can be used, unless the operator opens public ones with `PARCEL_ATTACH_ENDPOINTS=public`. A private endpoint always needs an entry in the list. See the [threat model](../security/threat-model.md#7-server-side-request-forgery).
7. Each version of a file gets an internal key under `attached/`, so scan results, cases and previews treat it like a stored file. The storage driver sends such keys to the attached bucket and everything else to the instance's storage.
8. [ADR 0007](0007-content-moderation.md#attached-buckets) decides how moderation applies.

**Why an index and not a live view.** Permissions, search, paging, quarantine and cases need rows with stable IDs. A live listing would also let a slow or hostile endpoint hold up every page of the app. The cost is that new files appear up to 15 minutes late.

**Why the trust setting is a variable and not a page for administrators.** A private endpoint opens the operator's network. Someone who steals an administrator's session must not be able to open it.

## Compatibility notes

"Tested" means the conformance suite and an upload, range read, multipart and delete through the HTTP API passed on 2026-12-29 against the version named. "By documentation" means the vendor documents every operation the driver uses and nobody has run the suite there yet.

| Backend | Status | Notes |
| --- | --- | --- |
| RustFS 1.0.6 | Tested | |
| Garage 2.5.0 | Tested | Region must match `s3_region` in `garage.toml`. No bucket versioning or ACLs, which Parcel does not use. [Leave free space](../storage/s3-compatibility.md#rules-for-the-bucket): deleted data stays on the disk for about 10 minutes |
| Versity S3 Gateway 1.11.0 | Tested | Used in Parcel's own CI. A deleted file stays while a request reads it, so for a minute at most, and does not count then |
| MinIO RELEASE.2026-12-21 (Chainguard build) | Tested | The upstream `minio/minio` repository is archived and marked "no longer maintained". Prefer another server for a new installation. Its trash [needs a setting](../storage/s3-compatibility.md#rules-for-the-bucket) |
| SeaweedFS | By documentation | |
| Ceph RGW | By documentation | |
| Amazon S3 | By documentation | Use a bucket without versioning, or deleted files stay as old versions. Set `PARCEL_S3_PATH_STYLE=false` |
| Cloudflare R2 | By documentation | Region `auto`. All parts of a multipart upload except the last must have the same size. One request carries at most 4.995 GiB, so lower `PARCEL_MAX_UPLOAD_BYTES` |

## Alternatives

- **User keys as backend keys everywhere.** Readable on disk, but it brings back path handling, non-atomic overwrites and expensive renames. Attached mode accepts this only where the bucket already exists.
- **Content-addressed storage.** Saves space when files repeat. It needs reference counting across tenants, and a shared digest can reveal that another tenant has a file. Registries deduplicate inside one repository's scope instead.
- **A POSIX mount for everything (s3fs and similar).** Hides failures and breaks rename and sync guarantees.
