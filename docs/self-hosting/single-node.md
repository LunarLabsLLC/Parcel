# Run Parcel on one server

Parcel is not production-ready yet. See [readiness](../readiness.md) before you store anything important.

You need Docker with Compose, and two host names for real use: one for the app and one for files.

## Start

1. Create the settings file:

   ```sh
   cd deploy/compose
   cp .env.example .env
   chmod 600 .env
   ```

2. Fill in the secrets in `.env`. Create each value with `openssl rand -hex 32`:
   - `POSTGRES_PASSWORD`
   - `PARCEL_SECRET_KEY`
   - `PARCEL_SETUP_TOKEN`

3. Build and start:

   ```sh
   docker compose up --build --detach --wait
   ```

4. Open `http://localhost:8080/register` and create the first account with the setup token.

Without `PARCEL_SETUP_TOKEN`, Parcel creates a token at each start and writes it to the log until the first account exists.

## Go online

Put a reverse proxy that handles HTTPS in front of port 8080 and point both names at it.

```sh
PARCEL_PUBLIC_URL=https://parcel.example.com
PARCEL_CONTENT_URL=https://parcel-content.example
PARCEL_TRUSTED_PROXIES=172.16.0.0/12
```

The proxy must:

- keep the original `Host` header
- set `X-Forwarded-For`
- allow large request bodies and not buffer them
- compress JavaScript and CSS, because Parcel sends them uncompressed
- send `Strict-Transport-Security`

`PARCEL_TRUSTED_PROXIES` must contain only addresses of your proxy. The example is a Docker network range; check yours.

Use a separate domain for files. Without one, Parcel offers uploaded files only as downloads and the web app has no previews. [ADR 0005](../adr/0005-untrusted-content-origin.md) explains why.

Previews use a cookie on the content domain. Safest for every browser is a subdomain next to the app, such as `parcel.example.com` and `files.example.com`. A separate domain isolates files better, and then needs HTTPS and a browser with partitioned cookies. If a browser refuses the cookie, previews stay empty and downloads work. The [table in ADR 0005](../adr/0005-untrusted-content-origin.md#previews-in-the-web-app) has the details.

## Settings

Every secret can also come from a file: add `_FILE` to the name and set the path, for example `PARCEL_SECRET_KEY_FILE=/run/secrets/key`. Parcel reports all configuration mistakes at once and does not start with any.

### General

| Variable | Default | Meaning |
| --- | --- | --- |
| `PARCEL_DATABASE_URL` | required | PostgreSQL 16 or newer |
| `PARCEL_SECRET_KEY` | required | At least 32 characters. Signs links and encrypts S3 secrets, the credentials of attached buckets, the client secrets of sign-in providers and the keys of authenticator apps |
| `PARCEL_SECRET_KEY_PREVIOUS` | | Old key, see [Change the secret key](#change-the-secret-key) |
| `PARCEL_PUBLIC_URL` | `http://localhost:8080` | Address of the app and API |
| `PARCEL_CONTENT_URL` | same as the app | Address of uploaded files |
| `PARCEL_S3_API_URL` | | Turns on the [S3 endpoint](#s3-endpoint) at this address |
| `PARCEL_ALLOWED_HOSTS` | | More host names to answer, separated by commas |
| `PARCEL_TRUSTED_PROXIES` | | Addresses or ranges of your proxy |
| `PARCEL_REGISTRATION` | `invite_only` | `open` lets anyone create an account. It needs [default quotas](#limit-storage) |
| `PARCEL_SETUP_TOKEN` | generated | Needed for the first account |
| `PARCEL_SESSION_TTL` | `336h` | Longest time a sign-in lasts |
| `PARCEL_OIDC_PRIVATE_ORIGINS` | | Sign-in providers in your own network, separated by commas. See [Sign-in providers](#sign-in-providers) |

### Limits and logs

| Variable | Default | Meaning |
| --- | --- | --- |
| `PARCEL_MAX_UPLOAD_BYTES` | `5368709120` | Largest single request. Larger files use multipart |
| `PARCEL_ORGANIZATION_QUOTA_BYTES`, `PARCEL_ORGANIZATION_QUOTA_OBJECTS` | no limit | How many bytes and files an organization can store when you set nothing else for it. See [Limit storage](#limit-storage) |
| `PARCEL_PERSONAL_QUOTA_BYTES`, `PARCEL_PERSONAL_QUOTA_OBJECTS` | as for organizations | The same for personal workspaces |
| `PARCEL_QUOTA_NOTICE_PERCENTAGES` | `75,90,100` | From which use on Parcel shows that a quota is near. 100 is always included |
| `PARCEL_ORGANIZATIONS_PER_ACCOUNT` | `5` | How many organizations one person can create, from 0 to 10000 |
| `PARCEL_RATE_LIMIT_PER_SECOND` | `100` | For each client address |
| `PARCEL_DATABASE_MAX_CONNS` | `20` | |
| `PARCEL_HTTP_ADDR` | `:8080` | |
| `PARCEL_METRICS_ADDR` | `127.0.0.1:9090` | Do not make it public |
| `PARCEL_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `PARCEL_LOG_FORMAT` | `json` | or `text` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | | Turns traces on |

### Storage

| Variable | Default | Meaning |
| --- | --- | --- |
| `PARCEL_STORAGE_DRIVER` | `filesystem` | or `s3` |
| `PARCEL_STORAGE_PATH` | set in the image | Absolute directory for the filesystem driver |
| `PARCEL_SPOOL_DIR` | set in the image | Temporary space for uploads to S3 |
| `PARCEL_S3_ENDPOINT` | AWS | Address of the service |
| `PARCEL_S3_REGION` | `us-east-1` | `auto` for Cloudflare R2 |
| `PARCEL_S3_BUCKET` | | Must exist |
| `PARCEL_S3_PREFIX` | | Folder inside the bucket |
| `PARCEL_S3_ACCESS_KEY_ID`, `PARCEL_S3_SECRET_ACCESS_KEY` | | Set both, or neither to use the AWS default sources |
| `PARCEL_S3_PATH_STYLE` | `false` | `true` for most self-hosted services |
| `PARCEL_ATTACH_TRUSTED_ENDPOINTS` | | Storage that members can attach, also on your own network. See [Attach existing buckets](#attach-existing-buckets) |
| `PARCEL_ATTACH_ENDPOINTS` | `trusted` | Only the endpoints in the list above. `public` allows every public address with HTTPS as well |

The `PARCEL_S3_…` settings in this table say where Parcel keeps its files. They have nothing to do with `PARCEL_S3_API_URL`.

### Moderation

| Variable | Default | Meaning |
| --- | --- | --- |
| `PARCEL_PUBLIC_EXPOSURE` | `requires_hash_scanner` | Who can get files without a sign-in. `allowed`, `requires_hash_scanner` or `disabled`, see [Share files publicly](#share-files-publicly) |
| `PARCEL_CLOUDFLARE_ATTESTATION` | `forbidden` | `permitted` lets an instance administrator [state that Cloudflare's CSAM tool is on](cloudflare-csam.md#5-tell-parcel), which opens public buckets |
| `PARCEL_CLAMAV_ADDR` | | Host and port of ClamAV, for example `clamav:3310` |
| `PARCEL_CLAMAV_MAX_BYTES` | `104857600` | Largest file to scan. Must not be above `StreamMaxLength` and `MaxFileSize` in `clamd.conf` |
| `PARCEL_HASH_LIST_FILE` | | File with one SHA-256 hash per line. Parcel reads it again when it changes |
| `PARCEL_HASH_PROVIDER` | `none` | `photodna` and `cloudflare_csam` stop the server and explain why. Parcel has no client for PhotoDNA, and Cloudflare's tool is [set up at Cloudflare](cloudflare-csam.md) |

The Compose file passes on the settings listed in `.env.example`. Add others under `environment`.

## Invite people and make administrators

With `PARCEL_REGISTRATION=invite_only`, a new account needs an invitation. Members of an organization can invite people to it. An instance administrator can also invite someone who belongs to no organization yet. The web app has no page for that yet. Everything here needs a sign-in from the last hour, and changing who is an administrator needs one from the last five minutes. Nothing here works with an API key.

**Invite a person:**

1. Send the address to `POST /api/v1/admin/invitations`, with a new `Idempotency-Key` of 8 to 128 characters:

   ```json
   { "email": "mira@example.com" }
   ```

2. The answer has `url` once. Parcel sends no email, so hand the link over yourself, in a way that only this person can read. **Whoever has the link can create the account.**

The link works once, for seven days. The new account has a personal workspace and belongs to no organization. It is never an administrator.

- A new invitation for the same address replaces the one before.
- `GET /api/v1/admin/invitations` lists the open ones, without the links. `DELETE /api/v1/admin/invitations/{id}` ends one.
- A link ends for good when the administrator who sent it stops being one. It does not work while that person is disabled.
- `409 account_exists`: this person has an account already. Nothing was created. The audit log has it as `account.look_up`.

**Make an account an administrator, or take the right away:**

1. Find the account: `GET /api/v1/admin/accounts?email=mira@example.com`
2. Send `{ "instance_admin": true }` or `{ "instance_admin": false }` to `PUT /api/v1/admin/accounts/{id}/instance-admin`

`403 recent_sign_in_required` means that your sign-in is older than five minutes. Sign in again and repeat the request. If your provider does not ask who you are, see [below](#when-a-sign-in-does-not-count).

**An administrator can get into every account** with a [recovery link](#lost-passkey-or-forgotten-password), so give this right only to people you trust with that. It does not work for your own account, you cannot give it to a disabled account, and the last administrator keeps it. Have two administrators, so that one can help the other.

**If somebody else had the session of an administrator**, end it first. Then look for what they left:

1. The owner of the session [ends all other sessions](#a-stolen-session) and sets a new password. Until then, the other person can go on. Then the owner removes every passkey, authenticator app and connected provider of their account that is not theirs: a new password does not end those.
2. **Check the sign-in providers:** `GET /api/v1/admin/audit-events?action_prefix=identity_provider.` shows who added, changed or removed one. Whoever controls a provider can sign in to every account that is connected to it. Remove a provider that nobody can explain, and one whose settings somebody else changed. That also ends every connection to it. Do this **before** anyone connects their account again, also when the name on the button is the one you know.
3. `GET /api/v1/admin/audit-events?action_prefix=account.instance_admin_` shows who became an administrator or stopped being one. Correct what should not be there. If no administrator of yours is left, use the [command for the database](#lost-passkey-or-forgotten-password).
4. `GET /api/v1/admin/invitations` shows the open invitations. Delete those that nobody can explain: a new password does not end them.
5. `GET /api/v1/admin/audit-events?action_prefix=instance_invitation.` shows every invitation that was made, also those that were used and are no longer in the list. Look for the account of each address that nobody can explain: `GET /api/v1/admin/accounts?email={address}`. That account stays when the invitation is gone.
6. Do the same for [recovery links](#lost-passkey-or-forgotten-password).

Taking the right away from an administrator ends their open invitations and recovery links for good, also when they get the right back later.

## Sign-in providers

People can sign in with an account at Google, Keycloak, Authentik or another OpenID Connect provider. An instance administrator adds the provider in the web app, under **Instance administration**, **Authentication**. The same with the API:

1. Read `GET /api/v1/admin/authentication`. `new_provider` has an `id` and a `redirect_url`.
2. Create a client at your provider: type "web" or "confidential", with exactly this redirect address. Parcel asks for the scopes `openid`, `email` and `profile`.
3. Send the `id`, a `name` for the button, the `kind` (`oidc` or `google`), the `issuer`, the `client_id` and the `client_secret` to `POST /api/v1/admin/authentication/providers`. Leave out the issuer for Google. The issuer is the address before `/.well-known/openid-configuration`, for Keycloak `https://id.example.com/realms/main`.
4. Test it with `POST /api/v1/admin/authentication/providers/{id}/test`.
5. Turn it on: `PATCH /api/v1/admin/authentication/providers/{id}` with `{"enabled": true}`.

Things to know:

- Adding, changing and removing a provider needs a sign-in from the last five minutes. Reading and testing one needs a sign-in from the last hour.
- **The provider must report the email address as verified**, with `email_verified: true` in the ID token. Without it nobody can connect an account.
- **Accounts are not joined by email address.** The first time, a person proves an existing account with its password, or creates a new one. With `PARCEL_REGISTRATION=invite_only`, a new account needs an invitation.
- **A provider in your own network** is refused at first. List its origin, then restart:

  ```sh
  PARCEL_OIDC_PRIVATE_ORIGINS=https://id.example.internal
  ```

  It needs HTTPS with a certificate that the server trusts. Plain HTTP works on a loopback address only.
- When a sign-in fails at the provider, the person sees a general message. The log of the server has the cause: look for `sign-in at a provider failed`. When Parcel does not accept a verified email address, look for `reported a verified address`: it has the reason, not the address.
- Sensitive pages need a sign-in from the last hour, and a few changes of an administrator one from the [last five minutes](#when-a-sign-in-does-not-count). Parcel asks the provider with `max_age` and reads `auth_time` from the ID token. Turn that claim on if your provider leaves it out: without it, a provider that remembers people opens these pages with one click. Once Parcel has seen the claim, a sign-in without it no longer opens them, so leave it on. `requires_auth_time` of the provider in `GET /api/v1/admin/authentication` says whether that is so, and the log says it once.
- **If a provider stopped sending `auth_time`, turn it on again there.** The only other way back is to remove the provider and add it again, and that costs every connection to it: people have to connect it again with their password, and those who had no other way to sign in cannot enter their account any more. `accounts_without_another_way` says how many that are. Turning the provider off and on or changing its secret resets nothing.
- Keep a password for at least one instance administrator, for the day the provider is down or its settings have to change.

### When a sign-in does not count

An administrator needs a sign-in from the last five minutes for these changes:

- who is an administrator
- a recovery link for a person, and resetting their two-step sign-in
- the sign-in providers of the instance
- how long the audit log of the instance is kept
- releasing a legal hold
- how they sign in to their own account: passkeys, the authenticator app, recovery codes, connected providers and a first password

Some providers let a person through without asking again, and Google is one of them. Parcel then says that the provider did not ask, and nothing changes. Do one of these:

1. Sign in with your password or a passkey instead.
2. If you have neither, sign out at the provider, then sign in to Parcel again. After that, add a passkey within five minutes, so you do not need this the next time.
3. If the provider still reports an old time, ask another administrator to make the change.

**If Parcel asks again right after every sign-in**, also with a password, look at the clocks. When PostgreSQL runs on another machine, both machines need the same time, for example with NTP. A database that is more than five minutes behind makes every sign-in too old. One that is ahead makes the five minutes longer, and nobody notices.

[ADR 0009](../adr/0009-sign-on.md) explains the rules.

## Two-step sign-in

Everyone can add an authenticator app or a passkey to their own account, in the web app under **Sign-in and security**. Nothing has to be configured.

- **Passkeys need `https` and a host name** in `PARCEL_PUBLIC_URL`, or `localhost`. With an IP address or plain HTTP, only authenticator apps are offered.
- **Choose the host name before people add passkeys.** They stop working when it changes. People then need their password or provider, and a code. Those who have only a passkey cannot sign in, and those who have used all recovery codes need a reset, see below. A person with only a passkey can get a recovery link. With the old host name the passkeys work again.
- The clock of the server must be right. A code is accepted for at most 30 seconds before and after its time.
- After five wrong codes an account has to wait, longer each time. Recovery codes and passkeys still work.

**When someone is locked out**, make sure that the person is who they say. Then find the account and reset it, as an instance administrator. In the web app, this is under **Instance administration**, **People**. With the API:

1. `GET /api/v1/admin/accounts?email=mira@example.com`
2. `DELETE /api/v1/admin/accounts/{id}/two-step`. It needs a sign-in from the last five minutes.

The person signs in with the password or provider alone and sets it up again. Both steps are in the [audit log of the instance](#the-audit-log-of-the-instance), and `reset_at` in `GET /api/v1/me/two-step` tells the person. If you are the only administrator, use the database:

```sh
docker compose exec -T postgres psql -U parcel parcel \
  -c "SELECT reset_two_step(id) FROM users WHERE email = 'mira@example.com'"
```

This is not in the audit log. Do not use it for an account without a password and without a provider: a passkey is then its only way in. It needs a recovery link.

### A stolen session

If someone else is signed in to an account, for example with a copied cookie, the owner signs in with the choice to end all other sessions. In the web app, this is **Sign out all other sessions** on the sign-in page. With the API it is `end_other_sessions`:

```json
{ "email": "mira@example.com", "password": "...", "end_other_sessions": true }
```

Send this to `POST /api/v1/auth/login`. The other sessions end at the same moment as the new one begins, so the other person cannot be faster.

With two-step sign-in, the answer is `401 second_step_required`, and **no session has ended yet**. Send a code to `POST /api/v1/auth/attempt/code` within 10 minutes, with the cookie from the first answer:

```json
{ "method": "authenticator_app", "code": "123456" }
```

For a recovery code, the method is `recovery_code`. The other sessions end when the code is accepted.

If the owner cannot sign in at the moment, end every session as an instance administrator. In the web app, this is **Sign out everywhere** under **Instance administration**, **People**. With the API:

1. `GET /api/v1/admin/accounts?email=mira@example.com`
2. `DELETE /api/v1/admin/accounts/{id}/sessions`

This signs the person out everywhere, and `sessions_ended_at` in `GET /api/v1/me/two-step` tells them. It does not work for your own account.

Their browsers stay [known devices](../adr/0009-sign-on.md#known-devices), so wrong passwords from elsewhere cannot keep the person from signing in again. That opens nothing without the password. A new password ends it for every browser except the one that set it.

**Neither of the two removes what the other person added.** The owner should then change the password, and look at the passkeys, the connected providers and the API keys of the account.

### Lost passkey or forgotten password

The reset answers `409 last_sign_in_method` when a passkey is the only way in. If that passkey is lost, or if someone forgot their password, create a recovery link. In the web app, an administrator does this on the person's row in People. The API steps are below.

1. Make sure that the person is who they say. **Whoever has the link can take the account.**
2. Find the account: `GET /api/v1/admin/accounts?email=mira@example.com`
3. Create the link: `POST /api/v1/admin/accounts/{id}/recovery-link`. It needs a sign-in from the last five minutes. The answer has `url` once. Parcel does not send it.
4. Hand it over in a way that only this person can read. The link works once, for 24 hours.

The person sets a new password with it. This also removes their authenticator app, passkeys and recovery codes, and signs them out everywhere. API keys and connected providers stay. Tell the person to do this **right away**:

1. Sign in with the new password. Until then, anyone who can sign in with a connected provider can replace it.
2. Look at the connected providers in the settings of the account, and disconnect those they do not know. Whoever connected one can still sign in with it.
3. Set two-step sign-in up again.

- A new link cancels the one before. To cancel one without a new one: `DELETE /api/v1/admin/accounts/{id}/recovery-link`.
- `recovery_link_expires_at` of the account says whether a link is outstanding. It is null while the link cannot work, for example because the account is disabled. The link itself is never shown again.
- The audit log says what became of a link, see below.
- If somebody else used the link and the owner can still sign in with a provider, the owner sets a new password with `POST /api/v1/me/password`. For 7 days this works without the current password, unless somebody has signed in with it. After that, create a new link.
- `409 provider_sign_in`: this person signs in with a provider and has no password. The provider has to give the sign-in back. If they lost only the second step, reset two-step sign-in.

The events of recovery links are in the [audit log of the instance](#the-audit-log-of-the-instance), the newest first: `GET /api/v1/admin/audit-events?action_prefix=account.recovery_link_`

| `action` | What happened |
| --- | --- |
| `account.recovery_link_create` | `actor` created the link |
| `account.recovery_link_use` | It was used from `ip`. `issued_by_name` in `metadata` is the administrator who created it |
| `account.recovery_link_revoke` | An administrator cancelled it, or the person changed the password |
| `account.recovery_link_expire` | Nobody used it in time |

Until the page exists, the person sends `token`, the part of `url` after `#`, and `new_password` to `POST /api/v1/auth/recovery-links/use`.

You cannot create a link for your own account: another administrator does it. If you are the only administrator and cannot sign in, make a second person administrator in the database for a moment. This is not in the audit log:

```sh
docker compose exec -T postgres psql -U parcel parcel \
  -c "UPDATE users SET instance_admin = true WHERE email = 'zoe@example.com'"
```

They create the link for you. Use it first, then [take the right away again](#invite-people-and-make-administrators): the link stops working when its creator is no longer an administrator.

**If somebody else had the session of an administrator**, they may have created links with it. These stop when that administrator changes the password. Signing out the other sessions does not stop them, and an administrator who signs in with a provider only has no password to change. Then delete the open links of that administrator:

```sh
docker compose exec -T postgres psql -U parcel parcel \
  -c "DELETE FROM recovery_links WHERE used_at IS NULL AND issued_by = (SELECT id FROM users WHERE email = 'zoe@example.com')"
```

This is not in the audit log.

### The audit log of the instance

What administrators do, and what people do with their own accounts, belongs to no organization. Instance administrators read it in the web app under **Audit log**, or with `GET /api/v1/admin/audit-events`. It needs a sign-in from the last hour and does not work with an API key.

| To find | Add |
| --- | --- |
| Everything about one account | `?resource_type=account&resource_id={id}` |
| Everything that one administrator did | `?actor_id={id}` |
| Who became an administrator, or stopped being one | `?action_prefix=account.instance_admin_` |
| Invitations to the instance | `?action_prefix=instance_invitation.` |
| Accounts that were disabled or enabled | `?action=account.disable`, `?action=account.enable` |
| Who read this log, and what they searched for | `?action=audit.read` |
| Decisions, reports and the policy of moderation | `?action_prefix=moderation.` |
| Changes of the sign-in providers | `?action_prefix=identity_provider.` |
| Changes of your configuration | `?action=instance.quota_update`, `?action=attachments.endpoints_update` |
| Who changed how long events are kept | `?action=instance.audit_retention_update` |
| A period | `?since=2026-12-01T00:00:00Z&until=2027-01-01T00:00:00Z` |

`limit` goes up to 200, and `cursor` takes `next_cursor` from the page before. [ADR 0004](../adr/0004-tenancy-and-authz.md#the-log-of-the-instance) lists every action.

- **It has personal data:** the email address, IP address and browser of everyone who signs in. Tell the people who use your instance.
- **Events are deleted after 365 days,** or after the time that you set, see [below](#how-long-events-are-kept).
- **Reading it is recorded.** Each request writes an event with the administrator and the filters, also for the next page. `older_than` in the event says where that page started.
- Events of an organization are not in it. Its own members read those under **Activity**.
- What you change by hand in the database is in no log.
- **When an organization is deleted, its log cannot be opened any more**, and this log does not mention it. The events are still in the database. To see who deleted organizations:

  ```sh
  docker compose exec -T postgres psql -U parcel parcel \
    -c "SELECT created_at, actor_name, resource_name AS organization, ip FROM audit_events WHERE action = 'organization.delete' ORDER BY created_at DESC LIMIT 50"
  ```

#### How long events are kept

| Events | Kept for |
| --- | --- |
| Of the instance: sign-ins, changes of accounts, what administrators do, changes of the configuration | 365 days, or 30 to 3,650 days when you set it |
| Of a moderation case | The same, but at least while the case is open or quarantined, on legal hold, while Parcel keeps its file, while an organization is suspended from it, and for 30 days after its last change |
| Of organizations | Forever. There is no setting for them. They have IP addresses too, for example of members who upload files |

Read the time with `GET /api/v1/admin/audit-settings`, and change it with a sign-in from the last five minutes:

```http
PUT /api/v1/admin/audit-settings
Content-Type: application/json

{ "retention_days": 180 }
```

- **A shorter time deletes nothing for seven days.** `deletion_starts_at` in the answer says when Parcel begins to delete the older events. After that they are gone for good. Copy what you still need first.
- **To undo it, set the old time again within the seven days.** Then nothing is lost. Look at this date if you did not make the change yourself.
- A longer time counts at once, but does not bring deleted events back.
- Choose it with your data protection rules in mind. The French authority CNIL [recommends six months to one year](https://www.cnil.fr/sites/cnil/files/atoms/files/recommandation_-_journalisation.pdf) for logs of access. If you need them for longer, write down why.
- **Your backups keep the events for as long as you keep the backups.** After you restore one, Parcel deletes what is too old within about a minute. **If you restore a backup to find deleted events, read the database before you start Parcel with it.**
- The change is in the log with the name of the administrator and both values. After a shorter time it stays for as many days as you kept events before.
- Organizations see a change of the default quotas in their Activity. That event belongs to the instance and disappears there at the same time.

## S3 endpoint

With this, tools such as `aws`, `rclone` and `restic` work with Parcel buckets. [S3 compatibility](../storage/s3-compatibility.md#parcel-as-a-server) lists what they can do.

1. Choose a host name of its own, for example `s3.example.com`. It must differ from the app and the content address.
2. Set `PARCEL_S3_API_URL=https://s3.example.com` and restart.
3. Point the name at the same port 8080 through your proxy.
4. Create an access key while signed in: [`POST /api/v1/orgs/{org}/s3-keys`](../storage/s3-compatibility.md#connect). The web app has no page for your own keys yet. It can create one for a service account, under **Service accounts**.

The proxy must follow the [rules above](#go-online), and for this name also:

- pass the path and the query on unchanged. A proxy that decodes `%2F` or joins `//` breaks signatures
- not store anything. Parcel sends `CDN-Cache-Control: no-store`, but an authenticated answer in a cache would be open to everyone
- keep the address simple: `https://s3.example.com`, without a path

Clients use path style, `https://s3.example.com/bucket/key`. For virtual-hosted style, `https://bucket.s3.example.com/key`, add a wildcard DNS name and a wildcard certificate for `*.s3.example.com`. Parcel answers both without a setting.

The clock of the server and the clients may differ by 15 minutes at most.

## Attach existing buckets

A member who may create buckets can [attach a bucket](../storage/s3-compatibility.md#attached-buckets) at another S3-compatible service. Parcel shows its files and never changes them.

| Endpoint | Can be attached | Files can be shared |
| --- | --- | --- |
| Listed in `PARCEL_ATTACH_TRUSTED_ENDPOINTS` | Yes | When the sharing policy allows sharing attached files. Then by the same rules as other files |
| Another public address with HTTPS | Only with `PARCEL_ATTACH_ENDPOINTS=public` | No, members only |
| Another private address, or plain HTTP | No | No |

```sh
PARCEL_ATTACH_TRUSTED_ENDPOINTS=http://minio.internal:9000,https://s3.eu-central-1.amazonaws.com
```

This is also how you allow storage on your own network. Parcel refuses every private address that is not in the list, whatever name points to it.

List an endpoint only when you trust its operator not to help a member of your instance to cheat the scanner. [ADR 0007](../adr/0007-content-moderation.md#attached-buckets) explains why. Each entry has to match what members enter: scheme, host and port, without a path.

An entry includes the names below it: Parcel also connects to `<bucket>.<host>`, and the member chooses the bucket name. For an entry on your own network, use a host name that serves only storage, such as `minio.internal`, and never a parent domain such as `internal` or `example.com`.

If you remove an entry, its public buckets and signed links stop at the next start. Members keep reading only with `PARCEL_ATTACH_ENDPOINTS=public`, and not when the address is private or plain HTTP.

**Changes are recorded.** Parcel reads these settings when it starts, so a change needs a restart. When the list or `PARCEL_ATTACH_ENDPOINTS` differs from the last start, Parcel logs `trusted endpoints changed` and writes the entry `attachments.endpoints_update` to the audit log of the instance, with the time, a revision, the old and the new endpoints. The revision is a hash: the same settings always have the same one. The entry does not name a person, because Parcel cannot know who edited the configuration. Give all servers of an instance the same settings, or each start records a change. Read it with `GET /api/v1/admin/audit-events?action=attachments.endpoints_update`, see [the audit log of the instance](#the-audit-log-of-the-instance).

**When a member cannot attach a bucket,** the answer says only `endpoint_unavailable`. Look for `attached storage was refused` in the log. It has the endpoint and the cause:

| Cause in the log | What to do |
| --- | --- |
| `endpoint_refused` | Add the endpoint to `PARCEL_ATTACH_TRUSTED_ENDPOINTS` |
| `private_address` | The same, if you want Parcel to use this address of your network |
| `unreachable` | Check the address, the certificate and your firewall |
| `unexpected_answer` | Something answers, but not like an S3 service |

Behind a firewall that blocks outgoing connections, allow the services you want to attach.

## Limit storage

Without a limit, one organization can fill the disk. You can limit the bytes and the number of files of every organization. An upload has to fit in both.

**All organizations.** Set both values and restart, for example 50 GiB and a million files, and less for personal workspaces:

```text
PARCEL_ORGANIZATION_QUOTA_BYTES=53687091200
PARCEL_ORGANIZATION_QUOTA_OBJECTS=1000000
PARCEL_PERSONAL_QUOTA_BYTES=5368709120
PARCEL_PERSONAL_QUOTA_OBJECTS=100000
```

This holds for organizations that exist too, and follows every later change. Nothing is deleted, but an organization above the limit cannot store more. So look first who would be above it: `GET /api/v1/admin/organizations` shows the use of each one. After the restart, `?state=reached` lists those that are full.

**One organization.** There is no page for this in the web app yet. Use the API as an instance administrator who signed in during the last hour. API keys do not work here.

1. `GET /api/v1/admin/organizations?search=acme` shows what the organization stores, its `id`, its `quota_bytes` and its `quota_objects`. `null` means that it follows the default. `limit_bytes` and `limit_objects` are what applies.
2. Send the new quotas together with the ones you saw:

   ```text
   PUT /api/v1/admin/organizations/{id}/quota
   {"quota_bytes": 107374182400, "quota_objects": null,
    "expected_quota_bytes": null, "expected_quota_objects": null}
   ```

   `null` goes back to the default. If someone else changed a quota in the meantime, the answer is `409 quota_changed` and nothing is saved.

**Inside an organization.** Owners and admins can set lower quotas for their organization, a project or a bucket. They cannot go above what you allow.

**Open registration.** `PARCEL_REGISTRATION=open` works only when `PARCEL_ORGANIZATION_QUOTA_BYTES` and `PARCEL_ORGANIZATION_QUOTA_OBJECTS` are set. Otherwise anyone on the internet could fill the disk. Without them the server starts and works as with `invite_only`. The log says at every start which variables are missing, and `GET /api/v1/admin/authentication` shows them in `registration.missing`.

**Organizations for each person.** Everyone can create five organizations, and each one gets its own quota. All that still exist count, also those that someone else owns by now. Change this for all with `PARCEL_ORGANIZATIONS_PER_ACCOUNT`. For one person, find the `id` with `GET /api/v1/admin/accounts?email=…` and send `{"organization_limit": 20}` to `PUT /api/v1/admin/accounts/{id}/organization-limit`. `null` goes back to the default. Someone who is above the limit keeps their organizations.

Good to know:

- **A quota below the current use deletes nothing.** New uploads are refused until enough is deleted. Uploads that are under way may finish. Downloads and deletions always work.
- **Deleting makes room after five to six minutes.** Deleted and replaced files count until they are gone from the disk, as `deleting_bytes`. While someone is still downloading one, that takes up to an hour, and then the download breaks off. So replacing a file needs room for both. Files that you have to review because of a report count until you decide the case.
- **Leave room on the disk.** The sum of all quotas has to be smaller than the disk. Four things come on top: the finished file of a multipart upload while its parts are still there, evidence of decided moderation cases for 365 days, `PARCEL_SPOOL_DIR` for uploads on their way to S3, and deleted data that [MinIO and Garage](../storage/s3-compatibility.md#rules-for-the-bucket) keep for some minutes. Organizations without a limit have no bound.
- **An upload has to go on.** It ends if less than 1 MiB arrives in 5 minutes, if nothing arrives for a minute, or after 24 hours. Otherwise it could hold room that others need.
- **If uploads hold the whole quota of an organization,** its owners can list and end them: `GET /api/v1/orgs/{org}/running-uploads`, then `POST /api/v1/orgs/{org}/running-uploads/end` with the `ids`. As an instance administrator you can end all of them, without seeing what they are: `POST /api/v1/admin/organizations/{id}/running-uploads/end`. Revoke the key first, or the same sender starts again.
- **An organization with a limit cannot be deleted right after its files.** While files arrive, wait to be deleted or are under review, the answer is `409 organization_not_empty`.
- **What one person can store** is the quota of a personal workspace plus five times the quota of an organization, with the defaults of this guide. With open registration, someone can also create several accounts.
- Members see the use at `GET /api/v1/orgs/{org}/usage`. The audit log of the organization says when a quota reaches 75%, 90% and 100%, and when you change what it can store. Parcel sends no email.
- If the numbers are wrong after an accident, such as a change by hand in the database, `POST /api/v1/admin/organizations/{id}/recount` counts everything again.

## Change the secret key

1. Put the old value in `PARCEL_SECRET_KEY_PREVIOUS` and the new one in `PARCEL_SECRET_KEY`.
2. Restart. Parcel encrypts the stored secrets with the new key and logs `resealed stored credentials`.
3. Keep the old key as long as existing links should work, at most seven days, then remove it.

If you change the key without step 1, links, S3 access keys, attached buckets, sign-in providers and authenticator apps stop working. Create new keys, and enter the credentials of attached buckets and the client secrets of providers again. People sign in with a recovery code or a passkey and set their app up again.

## Share files publicly

**A new instance shares nothing.** Public buckets, signed download links and [share links](sharex.md) answer `403 public_exposure_blocked`. Uploads and downloads in the app and with API keys work, and members see previews of their own files. Choose one:

| Your instance | Set |
| --- | --- |
| You trust everyone who can upload | `PARCEL_PUBLIC_EXPOSURE=allowed` |
| Strangers can upload, and you have a list of known hashes | `PARCEL_HASH_LIST_FILE`, and leave `PARCEL_PUBLIC_EXPOSURE` empty |
| Strangers can upload, and Cloudflare's CSAM tool checks your public files | A hash list as well, because the tool sees images only and only after they are public. If you accept that, `PARCEL_CLOUDFLARE_ATTESTATION=permitted` and an [attestation](cloudflare-csam.md#5-tell-parcel) open public buckets |
| Nothing may be public | `PARCEL_PUBLIC_EXPOSURE=disabled` |

- ClamAV alone does not open sharing. It finds malware, not known abuse material.
- With a hash list, each file is shared only after it was checked. Replace the list with `mv`, so Parcel never reads half a file: a broken list closes sharing until it is repaired.
- `/api/v1/admin/moderation/policy` shows under `exposure` what is open right now, and why.
- An administrator can close sharing at once, without a restart. `expected_updated_at` is the `updated_at` that the policy shows:

  ```http
  PATCH /api/v1/admin/moderation/policy
  {"expected_updated_at": "2026-12-27T14:02:11.482913Z", "public_exposure": "disabled"}
  ```

  Existing links stop with the next request. The API cannot go below the variable: with `requires_hash_scanner` set, it refuses `allowed`.
- If you used `allowed` behind a CDN, purge the CDN after you close sharing.

To send screenshots and files from your computer, see [Share from ShareX, Flameshot and the command line](sharex.md).

## Check public files

Do this before strangers can upload or see files. [ADR 0007](../adr/0007-content-moderation.md) has the reasons, the limits and the legal questions to clarify.

1. Add ClamAV. It used about 1 GB of memory in our check and [needs 3 to 4 GB](https://docs.clamav.net/manual/Installing/Docker.html) when it updates its signatures. Set in `.env`:

   ```sh
   COMPOSE_PROFILES=clamav
   PARCEL_CLAMAV_ADDR=clamav:3310
   ```

2. Run `docker compose up --detach --wait`.
3. Sign in as the first account, which is an instance administrator, and open `/api/v1/admin/moderation/scanners`. ClamAV must be `ready`.

From then on:

- A new public file answers `503 awaiting_scan` until it is checked. That usually takes less than a second for a small file.
- Existing public files are closed too, until the scanner has seen them. To keep them online meanwhile, first set `public_without_scan` to `allow` in the moderation policy. This works only with `PARCEL_PUBLIC_EXPOSURE=allowed`.
- Public files above 100 MiB wait for your decision. Set `oversize_action` to `allow` if you accept the risk, or raise the limits here and in `clamav/clamd.conf`.
- Someone has to read the queue. It is in the web app under **Moderation** for instance administrators, and in the API at `/api/v1/admin/moderation/cases`. The most severe cases come first.
- Anyone can report a file at `/report` on your app address, without an account. Publish that address, for example in your terms.
- Administration asks you to sign in again when your last sign-in is older than one hour. [A few changes](#when-a-sign-in-does-not-count) ask after five minutes.

To use a hash list, mount the file into the `parcel` container and set its path in `PARCEL_HASH_LIST_FILE`. Keep it out of images, backups and repositories that others can read. Never use a list without the permission of its provider.

If you use Cloudflare, it can also compare public images with lists of known abuse material. [Set up the CSAM Scanning Tool](cloudflare-csam.md).

## Back up

You need three things, and one without the others is useless:

1. The database: `docker compose exec -T postgres pg_dump -U parcel -Fc parcel > parcel.dump`
2. The files: the `data` volume, or your S3 bucket
3. `.env`, stored somewhere else

Take the database dump first and the files after it. Deleted files stay on disk for only a few minutes, so a file deleted between the two steps is missing from the copy. To avoid that, stop the `parcel` service during the backup.

Try a restore before you rely on it.

## Upgrade

1. Back up.
2. Get the new version and run `docker compose up --build --detach --wait`.

The database is changed automatically at startup. An older version refuses to start on a newer database, so going back means restoring the backup.

The version with sign-in providers stops at startup when the table `user_identities` has rows, and changes nothing. Parcel never wrote to it before, so this only happens when someone entered rows by hand. They never signed anybody in: empty the table and start again.

**Before the version with quotas for organizations**, if Parcel keeps its files in S3 storage: add the right `s3:ListMultipartUploadParts` to its credentials. Without it, small files keep working, and every multipart upload answers `500` when it is completed. The log then says `ListParts` and `AccessDenied`. [S3 compatibility](../storage/s3-compatibility.md#operations-parcel-sends) lists all rights.

**After the version with quotas for organizations.**

- With `PARCEL_REGISTRATION=open`, registration is closed after the upgrade until you set [default quotas](#limit-storage). Everyone who has an account can still sign in.
- Only owners and admins can change the quota of a bucket now. Developers, custom roles with `bucket:update` and API keys no longer can. A custom role can get `quota:manage`.
- Everyone can create five organizations. Those who have more keep them.

**If several servers share the database,** stop all of them before the upgrade. An older one that keeps running leaves wrong numbers for deleted files. If that happened, stop it and [count the organizations again](#limit-storage).

**Signed URLs after the version with service accounts.** From this version on, a signed URL that an API key makes stops when the key is revoked, ends or loses access. URLs that keys made before the upgrade do not know their key. They keep working until they expire, for up to 7 days after the upgrade, **also after you revoke the key**. If a key leaked, or you revoke one in that week, set **Signed URLs** to **Not allowed** in the sharing settings of the organization or the project (`require_revocable_links` in the API). That stops every signed and presigned URL there at once, also the ones you want to keep. Share links keep working. You can allow signed URLs again 7 days after the upgrade.

## Problems

| You see | Reason |
| --- | --- |
| `421 unknown_host` | The host name is not in `PARCEL_PUBLIC_URL`, `PARCEL_CONTENT_URL` or `PARCEL_ALLOWED_HOSTS`, or the proxy changes `Host` |
| `403 cross_origin_request` | The address in the browser is not `PARCEL_PUBLIC_URL` |
| Everyone shares one rate limit | `PARCEL_TRUSTED_PROXIES` is missing |
| `429 rate_limited` at sign-in, although the password is right | Wrong passwords for this account from elsewhere used up its 10 tries a minute. Sign in with a browser that signed in to the account during the last year, with a passkey or with a provider. A browser knows only the last account that signed in there, and one from before the update to this version is known only after its next sign-in. If none is left, an administrator can create a [recovery link](#lost-passkey-or-forgotten-password). These limits cannot be configured |
| `403 preview_session_required` | A preview URL was opened by someone else, in another browser, or after sign-out. If all previews fail, the browser refused the cookie, or the address in the browser is not `PARCEL_PUBLIC_URL` |
| Files download and never display | `PARCEL_CONTENT_URL` is missing or equal to the app address |
| Uploads answer `507` with a code that ends in `quota_exceeded`, or `403 QuotaExceeded` over S3 | The bucket, the project or the organization has used up its quota. The message says which one, and who can raise it. Delete files or [change the limit](#limit-storage) |
| Registration is closed although `PARCEL_REGISTRATION=open` is set | The default quotas are missing. See [Limit storage](#limit-storage) |
| `409 last_instance_admin` | No other administrator has an enabled account. [Make someone else one](#invite-people-and-make-administrators) first |
| `409 organization_limit_reached` | This person created as many organizations as they may. See [Limit storage](#limit-storage) |
| A public file answers `503 awaiting_scan` for a long time | The scanner is not reachable. Look at `/api/v1/admin/moderation/scanners` |
| `403 public_exposure_blocked` | The instance does not share files publicly. See [Share files publicly](#share-files-publicly) |
| `409 public_exposure_locked` | `PARCEL_PUBLIC_EXPOSURE` does not allow a looser value. Change it and restart |
| `409 policy_changed`, `409 case_changed` | Someone changed the policy or the case after you read it. Nothing was done. The answer contains the current state: look at it, then send the request again with its `updated_at` |
| `409 attestation_forbidden` | `PARCEL_CLOUDFLARE_ATTESTATION` is not `permitted`. See [Tell Parcel](cloudflare-csam.md#5-tell-parcel) |
| `403 object_quarantined` | A scanner or an administrator blocked the file |
| `403 recent_sign_in_required` | The request needs a newer sign-in: `sign_in_max_age_minutes` says how old it can be. Sign in again. If that does not help, see [When a sign-in does not count](#when-a-sign-in-does-not-count) |
| `403 two_step_required` | The organization requires two-step sign-in, and this member does not use it |
| `409 passkeys_unavailable` | `PARCEL_PUBLIC_URL` has an IP address or no `https`. See [Two-step sign-in](#two-step-sign-in) |
| Every code of an authenticator app is wrong | The clock of the server or the phone is wrong, or `PARCEL_SECRET_KEY` changed. The second gives a `500` and an error in the log |
| `sign_in_not_recent` after signing in at a provider | The provider let you through without checking who you are. Sign out there first, or sign in with a password or a passkey, see [above](#when-a-sign-in-does-not-count). If that does not help, the provider stopped sending `auth_time`: turn it on again there |
| S3 clients get `SignatureDoesNotMatch` | The secret is wrong, or the proxy changes the host, path or query |
| S3 clients get `RequestTimeTooSkewed` | A clock is wrong |
| A presigned S3 URL gets `AccessDenied` | The message says why: the instance does not allow signed links, see [Share files publicly](#share-files-publicly), the person who made the key may not share files, or the sharing policy does not allow [this URL](../storage/s3-compatibility.md#presigned-urls) |
| `422 attachment_refused` with `endpoint_unavailable` | The endpoint is not allowed, not reachable or not an S3 service. The log has the cause. See [Attach existing buckets](#attach-existing-buckets) |
| `403 attachment_not_trusted` | Files of this attached bucket are for members only, because its endpoint is not in `PARCEL_ATTACH_TRUSTED_ENDPOINTS` |
| `403 attachment_sharing_off` | The sharing policy does not allow sharing files of attached storage |
| `403 presigned_links_off` | The sharing policy allows only links that can be revoked one by one. Use a share link |
| `422 share_policy_violation`, `403 share_policy_violation` | The link would live, or still lives, longer than the sharing policy allows. Create a new one |
| `403 account_disabled` | The account is disabled. If a suspension did it, the answer contains the notice |
| `403 bucket_key` | The API key is limited to one bucket. It cannot read the account or other places |
| `409 share_password_needs_https` | `PARCEL_CONTENT_URL` has no HTTPS. Share links with a password need it, except on `localhost` |
| `410` on a share link | It has expired, was used up or was revoked. The answer says which |
| `download stopped early` in the log | A stored file is shorter than it was, or the storage failed while someone read it. `object_id` names the file. Compare it with your backup |
| `/readyz` answers `503` | The database or storage is not reachable; the log says which |
