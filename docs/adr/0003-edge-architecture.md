# ADR 0003: Edge architecture

- Status: accepted as design. No edge code exists yet.
- Date: 2026-12-27

## Context

Parcel's CDN runs on machines the operator owns, in several regions, over links that fail. A cache in front of private, multi-tenant content is also the easiest place to leak one customer's file to another. The design puts isolation and behaviour during an outage first.

## Decision

`parcel-edge` is a separate binary. It holds no database credentials. It knows only what the control plane sends it, and it can serve from that when the control plane is unreachable.

### Zones

A zone belongs to one project and has hostnames, an origin and rules. An origin is a Parcel bucket or an external URL (a pull zone). External origins pass the same address checks as attached buckets in [ADR 0002](0002-storage-abstraction.md), on every connection and every redirect.

### Finding the zone

The edge looks up the TLS server name and the `Host` header in its zone table. Both must name the same zone. An unknown host gets `421`. `X-Forwarded-Host`, `X-Original-URL` and similar headers from clients are dropped and never affect the response.

### Cache key

```text
SHA-256 over length-prefixed fields:
  key format version
  organization ID
  zone ID
  zone generation
  path, exactly as it will be sent to the origin
  query parameters the zone lists, sorted
  normalized Accept-Encoding, one of: br, zstd, gzip, identity
  transform parameters, if any
```

- Organization and zone come from the zone table, not from the request, so no request can name another tenant's entry.
- Length prefixes stop two different field lists from producing the same bytes.
- A request header that is not in the key and could change the response is removed before the origin sees it. If the origin answers with a `Vary` that names a header outside the key, the response is not stored.
- The method is not in the key because only `GET` fills the cache; `HEAD` is answered from it.

### What is stored

Only complete responses to `GET` with status 200, 301, 308 or 404, and only when the origin or the zone allows it. Never stored: responses with `Set-Cookie`, `Cache-Control: private` or `no-store`, and responses to requests with `Authorization` unless the response is explicitly `public`. A 404 is kept for at most 60 seconds. Range requests are cut from a full stored object, or fetched from the origin without storing.

Requests for the same missing key wait for one origin fetch.

### Private content and signed URLs

A zone can require signatures. The control plane gives the edge a key per zone, derived for that zone, so a stolen edge key does not sign for other zones. The signed text contains zone, method, path, expiry and optional limits. The edge checks the signature before it looks in the cache, then removes the signature parameters from the cache key, so all valid links share one stored copy.

A valid link works until it expires. To cut access earlier, rotate the zone key or purge and make the content unavailable at the origin.

### Configuration sync

1. An operator creates a single-use enrollment token. The edge generates an Ed25519 key pair and enrolls its public key.
2. The control plane keeps an ordered log per edge pool. Each entry has a sequence number: a zone change, a certificate change or an invalidation.
3. The edge holds a long request open for entries after its last sequence number, applies them in order, writes them to disk, then acknowledges.
4. Every 1,000 entries, and on request, the control plane produces a full snapshot. Snapshots and entries are signed; the edge refuses unsigned or older data.
5. An edge that returns after its last sequence number has been discarded loads a snapshot and drops the cache of every zone in it, because it may have missed an invalidation.

An edge receives only the zones assigned to its pool. Zone keys are encrypted to that edge's public key.

### Invalidation

Invalidations travel in the same ordered log, so a purge can never overtake the rule change before it.

| Kind | How | Cost |
| --- | --- | --- |
| Everything in a zone | Raise the zone generation, which is part of the cache key | Constant |
| One URL | Remove its entries | Small |
| Prefix or tag | Record "older than this sequence number is stale" for the prefix or tag, checked on lookup | Constant to send, small per request |

Publishing needs the `cdn:purge` permission for the zone's project. The API reports a purge as complete when every healthy edge in the pool has acknowledged its sequence number, and names the edges that have not.

A quarantine, a removal and a suspension ([ADR 0007](0007-content-moderation.md)) are published to the same log as a purge of the affected files. The operator's decision does not need the `cdn:purge` permission.

### When the control plane or the origin is down

| Situation | Public zones | Zones that require signatures |
| --- | --- | --- |
| Control plane unreachable | Keep serving with the last configuration | Keep serving for 24 hours (configurable), then answer `503` |
| Origin unreachable, stored copy is stale | Serve stale up to the zone's `stale-if-error` limit | Same |
| Origin unreachable, nothing stored | `502` | `502` |
| Edge restarts while the control plane is down | Load the last configuration from disk | Same, and the 24 hours keep counting |

Zones with signatures stop on purpose. While the edge cannot hear about a revoked key, it must not trust old keys forever.

### Certificates

`certmagic` issues and renews certificates. It supports the HTTP, TLS-ALPN and DNS challenges, shares certificates between instances through a common storage interface, and takes a function that decides which names may get a certificate during a handshake. Parcel supplies both: storage goes through the control plane, encrypted at rest, and the decision function allows only hostnames whose ownership is verified.

A hostname is verified by a TXT record that contains a token bound to the project. The check repeats daily. A name that fails for seven days is detached, and no other organization can claim it for 30 days unless it proves ownership with a fresh token.

### HTTP/3

`quic-go` implements QUIC (RFC 9000) and HTTP/3 (RFC 9114) in Go and is used by Caddy and cloudflared. It is still below version 1.0 and changes often (v0.67.0 on 2026-12-20).

Decision: include it in the edge only, behind a setting that is off by default until a load test on real hardware compares it with HTTP/2. Early data (0-RTT) stays off, because it can be replayed. Go's own server keeps serving HTTP/1.1 and HTTP/2.

## Alternatives

- **Nginx or Varnish with generated configuration.** Mature caches, but purge by tag, signed ordered sync and per-tenant keys would live in templates and scripts that are hard to test.
- **Caddy with plugins.** Shares the certificate library, but Parcel would depend on a general server's configuration model and release cycle.
- **Edges that read the database.** Simple, but it puts tenant-wide credentials on the most exposed machines and ties serving to the database being up.

## Consequences

- Purges are eventually consistent, and the interface shows how far one has got.
- The edge can be tested without a control plane by feeding it a signed log.
- The tests that must exist before this ships are listed in the [threat model](../security/threat-model.md).
