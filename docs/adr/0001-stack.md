# ADR 0001: Technology stack

- Status: accepted
- Date: 2026-12-27

## Context

Parcel stores files, serves them, speaks package registry protocols and distributes software releases. It has to run on one small server and later spread over several regions. Most of its work is moving bytes between a client, a storage backend and a database while checking who may do what.

## Decision

| Part | Choice |
| --- | --- |
| Control plane | Go, one binary `parcel-server` |
| Edge | Go, one binary `parcel-edge`, deployable without the control plane |
| Command line | Go, one binary `parcel` |
| Web app | React, Vite, TypeScript, React Aria Components, built to static files inside `parcel-server` |
| Metadata | PostgreSQL 16 or newer |
| Shared cache and limits | Valkey, optional; in-process on a single node |
| File content | A storage driver: local disk or any S3-compatible service |
| API contract | OpenAPI 3.1 in `packages/contracts/openapi.yaml` |

All Go code lives in one module. `backend/internal` holds the control plane. Go refuses to compile an import of it from `edge/` or `cli/`, so the edge cannot start depending on the database by accident.

### One modular binary

The control plane is one process with packages per concern (`identity`, `tenancy`, `authz`, `buckets`, `objects`, `storage`, and so on). Uploading a file checks a permission, changes a quota, writes metadata and records an audit event in one database transaction. Separate services would turn that transaction into a distributed one, and would make a self-hoster run several processes for no gain.

The edge is a separate binary because its needs differ: it runs in other places, holds no database credentials and must keep serving while the control plane is down.

A new service needs its own ADR that names what the single binary cannot do.

### Why Go

- The libraries Parcel depends on most are maintained in Go: the official AWS SDK, `certmagic` for certificates, `quic-go` for HTTP/3 and the reference OCI types.
- The standard library covers HTTP, TLS, HMAC, HKDF, CSRF checks and path-safe file access (`os.Root`), which keeps the number of dependencies small.
- A static binary per platform fits the "one binary, Postgres and a disk" requirement.
- The registry protocols Parcel replaces were already implemented once in Go, so lessons and test cases carry over. See [ADR 0006](0006-replace-shipyard-registries.md).

### Why not Rust here

Rust would give tighter control over memory and no garbage collector. Parcel's hot path is waiting for disk, network and Postgres, so this buys little today, and it would cost the library coverage above plus a second language for the team to keep in review.

Look at this again for the edge if a profile of real traffic shows that garbage collection or CPU time, not I/O, limits throughput. Untrusted decoding, such as image transforms, runs in a separate sandboxed process in any case, so its language is a separate choice.

### Why PostgreSQL

Tenant isolation, quotas and audit records rely on transactions, foreign keys, row locks and partial unique indexes. PostgreSQL 16 is the oldest version the test suite runs against. SQLite would be simpler for one node but would mean two dialects to keep correct as soon as someone adds a second node.

### Why Valkey is optional

A single node keeps rate limits in memory. Valkey becomes necessary only when several `parcel-server` processes must share limits. Nothing that must survive a restart is stored there.

## Consequences

- Running Parcel needs one server process, PostgreSQL and a disk.
- Rate limits are per process until Valkey support lands, so two servers allow twice the configured rate.
- The web client generates its types from the contract. A test fails when a route, its permission or its response differs from the contract.
- Schema changes are embedded SQL files applied at startup under a lock. An older binary refuses to start on a newer schema.
