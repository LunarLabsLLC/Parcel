<p>
<picture>
  <source media="(max-width: 640px)" srcset="docs/readme/hero/phone.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/readme/hero/dark.svg">
  <img src="docs/readme/hero/light.svg" alt="Parcel. Store anything. Deliver everywhere." width="100%">
</picture>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#features">Features</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#documentation">Documentation</a> ·
  <a href="#security">Security</a> ·
  <a href="#license">License</a>
</p>

Parcel is a self-hosted platform for storing and sharing files. One server gives your organizations S3-compatible buckets, links in the style of ShareX, roles for people and keys, and an admin area for whoever runs it. A CDN edge, package registries and software releases are planned.

> [!IMPORTANT]
> Parcel is not production-ready. Nobody outside the project has reviewed its security, and no load test has happened. [Readiness](docs/readiness.md) lists the state of every feature.

## Features

<picture><img src="docs/readme/state/works.svg" alt="" align="absmiddle"></picture>&nbsp;works, with passing tests · <picture><img src="docs/readme/state/api.svg" alt="" align="absmiddle"></picture>&nbsp;API only, without a page in the web app yet · <picture><img src="docs/readme/state/planned.svg" alt="" align="absmiddle"></picture>&nbsp;planned

<table>
<tr>
<th scope="row" align="left" valign="top">Storage</th>
<td width="960">

<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Buckets with visibility, and quotas for buckets, projects and organizations\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Uploads of large files that continue after a lost connection\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> File content on a disk or in S3-compatible storage\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> An S3-compatible endpoint, tested with [seven clients](docs/storage/s3-compatibility.md#tested-clients)\
<picture><img src="docs/readme/state/api.svg" alt="API only:" align="absmiddle"></picture> Personal S3 access keys\
<picture><img src="docs/readme/state/api.svg" alt="API only:" align="absmiddle"></picture> Buckets you already have elsewhere, read-only, tested with Versity S3 Gateway

</td>
</tr>
<tr>
<th scope="row" align="left" valign="top">Sharing</th>
<td>

<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Share links with an end date, a password and a download limit\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Signed URLs for a download or an upload\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Upload-only keys for curl and [ShareX](docs/self-hosting/sharex.md), tested with curl only\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Sharing limits for an organization or a project

</td>
</tr>
<tr>
<th scope="row" align="left" valign="top">Access</th>
<td>

<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Organizations, projects and teams\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Built-in and custom roles, API keys with scopes, and an audit log\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Service accounts with API keys and S3 access keys that expire\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Single sign-on with OpenID Connect, tested with Dex\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Two-step sign-in with an authenticator app or a passkey\
<picture><img src="docs/readme/state/api.svg" alt="API only:" align="absmiddle"></picture> Sending invitations

</td>
</tr>
<tr>
<th scope="row" align="left" valign="top">Admin</th>
<td>

<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Policy, abuse reports, review queue and suspensions\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Malware scans with ClamAV, and exact matches against your own hash list\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Quarantine, retention and legal hold\
<picture><img src="docs/readme/state/works.svg" alt="Works:" align="absmiddle"></picture> Health checks, Prometheus metrics, traces and JSON logs

</td>
</tr>
<tr>
<th scope="row" align="left" valign="top">Planned</th>
<td>

<picture><img src="docs/readme/state/planned.svg" alt="Planned:" align="absmiddle"></picture> Registries for OCI, npm, Maven, Cargo, PyPI, NuGet, APT, RPM and generic files ([phase&nbsp;3](https://github.com/LunarLabsLLC/Parcel/milestone/4))\
<picture><img src="docs/readme/state/planned.svg" alt="Planned:" align="absmiddle"></picture> The `parcel` command line ([phase&nbsp;3](https://github.com/LunarLabsLLC/Parcel/milestone/4))\
<picture><img src="docs/readme/state/planned.svg" alt="Planned:" align="absmiddle"></picture> Release channels, with updates for Tauri and Electron apps ([phase&nbsp;4](https://github.com/LunarLabsLLC/Parcel/milestone/5))\
<picture><img src="docs/readme/state/planned.svg" alt="Planned:" align="absmiddle"></picture> CDN edge with your own domains ([phase&nbsp;5](https://github.com/LunarLabsLLC/Parcel/milestone/6))\
<picture><img src="docs/readme/state/planned.svg" alt="Planned:" align="absmiddle"></picture> Image transforms, and several servers with Valkey ([phase&nbsp;6](https://github.com/LunarLabsLLC/Parcel/milestone/7))

</td>
</tr>
</table>

## Architecture

<p>
<picture>
  <source media="(max-width: 640px)" srcset="docs/readme/architecture/phone.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/readme/architecture/dark.svg">
  <img src="docs/readme/architecture/light.svg" alt="Clients reach parcel-server through three addresses. The browser and scripts use the app origin, S3 clients the S3 origin, and visitors the content origin. Every request is checked first. The server holds accounts, organizations, the audit log, buckets, links and moderation. It keeps file content on a disk or in S3, everything else in PostgreSQL, and can use ClamAV to check files. The parcel command line, parcel-edge, Valkey, registries, releases and CDN zones are planned." width="100%">
</picture>
</p>

`parcel-server` is one Go program. With PostgreSQL and a disk, it is a complete installation.

- **App origin:** the web app and the REST API.
- **S3 origin:** the S3-compatible endpoint. It is off until you set its address.
- **Content origin:** uploaded files and share pages. Give it its own host name, so a script in an uploaded file cannot act as the signed-in user ([ADR 0005](docs/adr/0005-untrusted-content-origin.md)).

### From upload to delivery

<p>
<picture>
  <source media="(max-width: 640px)" srcset="docs/readme/upload/phone.svg">
  <source media="(prefers-color-scheme: dark)" srcset="docs/readme/upload/dark.svg">
  <img src="docs/readme/upload/light.svg" alt="A file goes through seven steps. Upload from the web app, the API or an S3 client. Check permission, size and type. Reserve room in the bucket, project and organization quotas. Write to a disk or S3 with a SHA-256 checksum. Publish the object, quota and audit event in one transaction. Scan, if a scanner is set up. Deliver by public URL, signed URL or share link. An eighth step, a cache at the edge, is planned." width="100%">
</picture>
</p>

Someone who downloads a file while it is being replaced gets the old version or the new one, never a mix.

## Quick start

You need Docker with Compose. There is no published image yet, so Compose builds Parcel from source. So far this was tested on amd64 only.

1. Get the code and create the settings file:

   ```sh
   git clone https://github.com/LunarLabsLLC/Parcel.git
   cd Parcel/deploy/compose
   cp .env.example .env
   chmod 600 .env
   ```

2. Fill in `POSTGRES_PASSWORD`, `PARCEL_SECRET_KEY` and `PARCEL_SETUP_TOKEN` in `.env`. Create each value with `openssl rand -hex 32`.

3. Build and start:

   ```sh
   docker compose up --build --detach --wait
   ```

4. Open <http://localhost:8080/register> and create the first account with the setup token.

A new instance shares nothing publicly until you [allow it](docs/self-hosting/single-node.md#share-files-publicly). Before you put it on the internet, read [Go online](docs/self-hosting/single-node.md#go-online).

## Documentation

- **Run it:** [One server](docs/self-hosting/single-node.md) · [ShareX, Flameshot and curl](docs/self-hosting/sharex.md) · [Cloudflare's CSAM tool](docs/self-hosting/cloudflare-csam.md)
- **Connect to it:** [S3 compatibility](docs/storage/s3-compatibility.md) · [REST API contract](packages/contracts/openapi.yaml)
- **Understand it:** [Architecture](docs/architecture/overview.md) · [Decision records](docs/adr) · [Threat model](docs/security/threat-model.md)
- **Follow it:** [Readiness](docs/readiness.md) · [Product requirements](docs/architecture/prd.md) · [Milestones](https://github.com/LunarLabsLLC/Parcel/milestones)

## Security

Report a vulnerability to [hello@lunarlabs.dev](mailto:hello@lunarlabs.dev), not in a public issue. The [security policy](SECURITY.md) says what to include. The [threat model](docs/security/threat-model.md) lists what Parcel defends against and what is still open.

## Contributing

Bug reports and ideas belong in [issues](https://github.com/LunarLabsLLC/Parcel/issues). For code:

1. Start a branch such as `feat/<name>` or `fix/<name>`.
2. Run `maid format-check`, `maid vet` and `maid test`. The [maidfile](maidfile) lists these tasks for [Maid](https://github.com/theMackabu/maid).
3. Write commit messages as [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/), with a header of at most 72 characters.

Contributions are licensed under the terms of the [license](LICENSE).

## License

Parcel uses the [LunarLabs Open Source License (LOSL) 1.0](LICENSE). You may use, change, sell and host it. Keep the copyright notice and the license text. The names and logos are not part of the license.

Made by [LunarLabs](https://lunarlabs.dev).
