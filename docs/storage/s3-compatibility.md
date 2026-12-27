# S3 compatibility

S3 appears in Parcel in two places. Do not mix them up:

1. **Parcel as a client.** Parcel can keep its files in any S3-compatible service. This works today.
2. **Parcel as a server.** Tools such as `aws`, `rclone` and `mc` will be able to talk to Parcel buckets. This is planned for phase 2. No part of it exists yet; use the [REST API](../../packages/contracts/openapi.yaml) until then.

## Parcel as a client

### Operations Parcel sends

| Operation | Used for |
| --- | --- |
| `HeadBucket` | Startup and `/readyz` |
| `PutObject` | Uploads |
| `GetObject` with `Range` | Downloads |
| `HeadObject` | Size of a stored file |
| `DeleteObject` | Cleanup |
| `CreateMultipartUpload`, `UploadPart`, `CompleteMultipartUpload`, `AbortMultipartUpload` | Large files |

The credentials need these rights on one bucket and nothing else. On AWS that is `s3:ListBucket` for `HeadBucket`, and `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject` and `s3:AbortMultipartUpload` on its objects.

### Tested servers

Tested means that the driver suite and the full path through the HTTP API passed on 2026-12-27.

| Server | Version | Result |
| --- | --- | --- |
| RustFS | 1.0.6 | Passed |
| Garage | 2.5.0 | Passed |
| Versity S3 Gateway | 1.11.0 | Passed, part of the regular test run |
| MinIO (Chainguard build) | RELEASE.2026-12-21 | Passed. The upstream project is archived |
| Amazon S3, Cloudflare R2, Ceph RGW, SeaweedFS | | Not tested. Their documentation lists every operation above |

Notes for single services are in [ADR 0002](../adr/0002-storage-abstraction.md#compatibility-notes).

### Rules for the bucket

- Give Parcel its own bucket or its own prefix (`PARCEL_S3_PREFIX`), and let nothing else write there.
- Turn off versioning, or deleted files keep using space.
- Do not add lifecycle rules that delete objects. PostgreSQL would still list them.
- Abort rules for unfinished multipart uploads are safe from eight days up. Parcel ends its own after seven.

### Check another server

```sh
PARCEL_TEST_S3_ENDPOINT=https://s3.example.com \
PARCEL_TEST_S3_ACCESS_KEY_ID=… \
PARCEL_TEST_S3_SECRET_ACCESS_KEY=… \
go test ./backend/internal/storage/s3/
```

The test creates a bucket named `parcel-test` unless `PARCEL_TEST_S3_BUCKET` names one, so use a test account.

## Parcel as a server

Status of every line: **planned, not implemented**.

### Phase 2

| Group | Operations |
| --- | --- |
| Buckets | `ListBuckets`, `HeadBucket`, `GetBucketLocation` |
| Listing | `ListObjectsV2`, `ListObjects` |
| Objects | `PutObject`, `GetObject`, `HeadObject`, `DeleteObject`, `DeleteObjects`, `CopyObject` |
| Multipart | `CreateMultipartUpload`, `UploadPart`, `UploadPartCopy`, `CompleteMultipartUpload`, `AbortMultipartUpload`, `ListParts`, `ListMultipartUploads` |
| Conditions | `If-Match`, `If-None-Match`, `If-Modified-Since`, `If-Unmodified-Since`, `Range` |
| Signing | Signature Version 4 in headers and in presigned URLs, signed and unsigned payloads, `aws-chunked` with trailing checksums |
| Addressing | Path style first, then virtual-hosted style |

### Later, when someone needs it

`CreateBucket` and `DeleteBucket`, object tagging, bucket CORS, `PostObject` forms, versioning, lifecycle rules.

### Not planned

| Feature | Instead |
| --- | --- |
| ACLs and bucket policies | Parcel roles, key scopes and bucket visibility. `PutObjectAcl` will answer `AccessControlListNotSupported` |
| Signature Version 2 | Version 4 |
| Object Lock, replication, S3 Select, Inventory, torrent | Nothing |
| Website hosting | Needs an origin for each bucket, see [ADR 0005](../adr/0005-untrusted-content-origin.md) |

### Design rules

1. A request passes the same authorizer as the REST API. An S3 key is a Parcel API key with the same scopes and project limit.
2. Signature Version 4 needs the secret itself, and Parcel stores only hashes of API keys. S3 secrets will therefore be separate, encrypted with a key derived from `PARCEL_SECRET_KEY`, and shown once.
3. Errors use S3's XML format and codes. A bucket of another organization answers `NoSuchBucket`, the same as a missing one.
4. The `ETag` of a single upload will be the MD5 of the content, because `rclone` and others compare it. Parcel does not calculate MD5 today, so older objects keep another ETag that is not in MD5 form.

### Done when

- `aws s3 sync`, `rclone sync --checksum`, `mc mirror`, `restic` and the AWS SDKs for Go and JavaScript work in automated tests.
- The tests that prove tenant isolation run against the S3 routes too.
- Every operation above has a test for a wrong signature, an expired signature and a missing scope.
