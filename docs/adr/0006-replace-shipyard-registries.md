# ADR 0006: Replace Shipyard's registries

- Status: accepted. The importer and the registries are not built yet.
- Date: 2026-12-27

## Context

Shipyard, the team's build and deployment tool, has its own artifact store, package repositories (npm, Maven, generic) and OCI registry. Parcel covers the same ground with more formats, quotas, a CDN and release channels. Running both means two permission models and two places to look for a package.

## Decision

Parcel becomes the only registry. Shipyard keeps pipelines and deployments and publishes to Parcel like any other client, over the normal protocols with an API key.

Parcel does not import Shipyard code. Shipyard is a source of requirements: every protocol problem it already met becomes a test in Parcel.

### Requirements taken from Shipyard

| Area | Requirement for Parcel |
| --- | --- |
| Sign-in | An unauthenticated registry request gets `401` with the challenge the client expects, or `docker login` and `npm` never send credentials |
| OCI manifests | Stored and returned byte for byte. Re-encoding JSON changes the digest |
| OCI blobs | Readable only through a repository that references them. Knowing a digest gives no access |
| OCI uploads | Upload sessions belong to one repository and are stored in PostgreSQL, so any server can continue them |
| OCI tokens | Short-lived and limited to the requested repository and action |
| npm | Absolute tarball URLs, scoped names, all dist-tags, `integrity` with SHA-512 |
| npm publish | Streamed to storage. A package does not have to fit in memory |
| Maven | Several files per version, generated `maven-metadata.xml` with checksum files, version-aware ordering, `SNAPSHOT` handling |
| Immutability | A published release version cannot be replaced. Maven snapshots are the exception |
| Errors | In each protocol's own format, so clients print something useful |

### Paths stay the same

Parcel uses the path layout Shipyard's clients already have:

```text
/v2/<org>/<project>/<name>/…
/repository/npm/<org>/<project>/<repository>/…
/repository/maven/<org>/<project>/<repository>/…
/repository/generic/<org>/<project>/<repository>/…
```

If Parcel takes over the registry's hostname, image references, `.npmrc` files, Gradle and Maven settings and the tarball URLs inside lockfiles stay valid. Only credentials change. The layout also suits other formats, which follow the same pattern.

### Migration

The importer is a command, `parcel import shipyard`. It reads Shipyard's database and blob storage with read-only credentials and writes through the same service code that publishing uses, so quotas, checksums and audit records apply.

| Step | What happens | Done when |
| --- | --- | --- |
| 1. Inventory | `--dry-run` lists organizations, projects, repositories, versions, tags, sizes and problems | Someone has read the report |
| 2. Map | A file maps each Shipyard organization and project to a Parcel one | Every source has a target |
| 3. Copy | Blobs are copied and their SHA-256 is recalculated. SHA-512 is added for npm. Manifests are copied byte for byte and linked to their blobs | Zero mismatches |
| 4. Verify | Real clients pull every tag and the newest version of every package from Parcel | All pulls succeed and digests match |
| 5. Freeze | Shipyard's registries become read-only. The importer runs again and copies the difference | The second run reports no difference |
| 6. Switch | The registry hostname points to Parcel; pipelines use new API keys | A pipeline publishes and a client installs through the old hostname |
| 7. Retire | Shipyard's registry code and tables are removed after 30 days without a rollback | Backup verified |

Every step can run again. Items are matched by repository, name, version, file name and digest, so nothing is created twice. An item that exists with different content is reported and never overwritten.

Rolling back before step 7 means pointing the hostname at Shipyard again. Versions published to Parcel in the meantime have to be published to Shipyard by hand; the importer lists them.

### What does not carry over

- **Tokens.** They are hashed differently and have other scopes. New keys are created before the switch.
- **Old image digests.** Shipyard once stored manifests as parsed JSON and later recalculated their digests. An image pushed before that change may have a different digest today than when it was built, so an old `@sha256:` pin or signature can fail. The inventory lists those images. Push them again from their source where the original digest matters.
- **npm dist-tags other than `latest`.** Shipyard did not store them.
- **Unreferenced blobs.** Only blobs that a manifest or package references are copied.
- **Build logs and pipeline artifacts.** They stay in Shipyard with the runs they belong to. Files that belong to a release are imported as release assets.

## Consequences

- OCI, npm, Maven and generic come first among the registry formats, since they block retiring the old ones.
- The importer reads another product's schema, so it is tested against a dump of a known Shipyard version and refuses to run on an unknown one.
- Until the switch, Shipyard's registries remain the place to publish.
