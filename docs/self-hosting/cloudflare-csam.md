# Use Cloudflare's CSAM Scanning Tool

Cloudflare can compare images that pass through its cache with lists of known child sexual abuse material (CSAM). It is a switch in the operator's own Cloudflare account. This page explains what it covers, how to put Parcel behind it, and what to do when a match arrives.

- Cloudflare's documentation was read on 2026-12-27. Follow the links, because it can change.
- **Not tested:** nobody has run Parcel behind a real Cloudflare zone yet. The headers Parcel sends are tested. What Cloudflare does with them is taken from its documentation.
- **It does not replace a hash list.** LunarLabs decided on 2026-12-27 that this tool does not count as the hash source for its managed instance. Public sharing stays closed there until a real hash list is connected, and `PARCEL_CLOUDFLARE_ATTESTATION=forbidden` refuses attestations there. Self-hosted instances decide for themselves, see [step 5](#5-tell-parcel).
- This page is not legal advice. **Operator must confirm legal duties with counsel.**

## What it covers

| File | Checked by Cloudflare |
| --- | --- |
| Image in a public bucket, opened through the Cloudflare domain | Yes, when it enters the cache |
| Video, archive, document | No. Cloudflare says it ["hashes images"](https://developers.cloudflare.com/changelog/post/2025-02-04-easier-onboarding-for-csam-scanning-tool/) |
| Public file that nobody has opened yet | No |
| Signed link, share link, preview, download inside the app | No. Parcel marks these `private, no-store`, so they never enter a cache |
| Private bucket | No |
| Public file opened at an address that does not pass through Cloudflare | No |

The tool checks a file **after** it became public. Parcel's own scanners check before. Use both.

The tool is not a Parcel scanner. Parcel cannot call it, gets no answer from it, and `GET /admin/moderation/scanners` does not list it. `PARCEL_HASH_PROVIDER=cloudflare_csam` stops the server on purpose, so that nobody believes a setting turned it on. What you can do is [tell Parcel](#5-tell-parcel) that you use it.

## Set it up

### 1. Put the content address behind Cloudflare

1. Give files their own domain with `PARCEL_CONTENT_URL`, and proxy that domain through Cloudflare.
2. Let your server accept that domain only from Cloudflare. Otherwise a visitor can go around it. Cloudflare recommends [Authenticated Origin Pulls](https://developers.cloudflare.com/ssl/origin-configuration/authenticated-origin-pull/).
3. Add [Cloudflare's address ranges](https://www.cloudflare.com/ips/) to `PARCEL_TRUSTED_PROXIES`, next to your own proxy. Without them, everyone behind Cloudflare shares one rate limit, also on the report form.

### 2. Let Cloudflare cache public files

By default, Cloudflare [caches by file extension](https://developers.cloudflare.com/cache/concepts/default-cache-behavior/). A file without a known extension is not cached and so not checked.

Create a [Cache Rule](https://developers.cloudflare.com/cache/how-to/cache-rules/settings/) for the content host:

- **Cache eligibility:** "Eligible for cache"
- **Edge TTL:** "Use cache-control header if present, bypass cache if not"

**Never choose "Ignore cache-control header and use this TTL", and set no TTL by status code.** Both would also store signed links, and a stored link is served without asking Parcel, even after it expired.

Files above [512 MB](https://developers.cloudflare.com/cache/concepts/default-cache-behavior/) are not cached on the Free, Pro and Business plans.

What Parcel sends:

| Answer | Header | Result according to Cloudflare |
| --- | --- | --- |
| Public file without a cache setting of its own | `Cloudflare-CDN-Cache-Control: public, no-cache` | Stored, and [checked again with Parcel for every request](https://developers.cloudflare.com/cache/concepts/cache-control/). A blocked file stops at once |
| Public file whose owner set `no-store` or `private` | The same | The same. An owner cannot use this setting to escape the check |
| Public file whose owner set another value, such as `max-age=86400`, with `public_exposure: requires_hash_scanner` | `public, no-cache` for all caches. Parcel ignores the owner's value | The same. A blocked file stops at once |
| Public file whose owner set another value, such as `max-age=86400`, with `public_exposure: allowed` | Only the owner's `Cache-Control` | Stored for that time. A blocked file stays reachable until then, see [step 5](#when-a-match-arrives) |
| Signed link, preview, download in the app | `Cache-Control: private, no-store` | Not stored |

[`Cloudflare-CDN-Cache-Control`](https://developers.cloudflare.com/cache/concepts/cdn-cache-control/) is read by Cloudflare only and is not passed on to visitors.

### 3. Turn the tool on

From [Cloudflare's guide](https://developers.cloudflare.com/cache/reference/csam-scanning/):

1. Open the Cloudflare dashboard and select the account and zone of the content domain.
2. Go to **Caching > Configuration**.
3. At **CSAM Scanning Tool**, select **Configure**.
4. Enter the email address for notifications. Use one that someone reads every day.

By turning it on, you accept Cloudflare's Service-Specific Terms for this tool.

### 4. Check that files are cached

Open a harmless public image twice and look at the `cf-cache-status` header. `REVALIDATED`, `EXPIRED` or `HIT` on the second request means the file is in the cache. `BYPASS` or `DYNAMIC` means it is not, so the tool cannot see it. The words are explained in [Cloudflare cache responses](https://developers.cloudflare.com/cache/concepts/cache-responses/).

### 5. Tell Parcel

**For self-hosted instances only.** The managed instance of LunarLabs forbids it.

A new instance keeps public buckets closed until files are matched against known hashes. The safer way to open them is a [hash list](single-node.md#share-files-publicly), which checks every file before it is shared. If you accept the limits below instead, an administrator can state that the tool is on, because Parcel cannot see your Cloudflare settings.

Set `PARCEL_CLOUDFLARE_ATTESTATION=permitted` and restart. Then send, as an instance administrator, with the `updated_at` that `GET /api/v1/admin/moderation/policy` returns:

```http
PATCH /api/v1/admin/moderation/policy
{"expected_updated_at": "2026-12-27T14:02:11.482913Z", "hash_scan_attestation": {"service": "cloudflare_csam", "statement": "On for files.example.com. abuse@example.com reads the emails."}}
```

- Do this only after steps 1 to 4. Your name, the time and the statement go into the audit log.
- It opens public buckets. Signed links stay closed, because Cloudflare never sees them. Only a hash list or `PARCEL_PUBLIC_EXPOSURE=allowed` opens those. Previews for signed-in members do not depend on it.
- **It is your word, not a check.** No file is marked as checked. Videos, archives and documents in public buckets are never looked at, and images only after the first visitor could open them.
- Without the variable, Parcel answers `409 attestation_forbidden`. That is the default. With it, any instance administrator can attest, and the audit log shows who did.
- If you remove the variable later, public buckets that depend on the attestation close at the restart. The attestation stays visible until someone withdraws it.
- If you turn the tool off or leave Cloudflare, withdraw it with `{"hash_scan_attestation": null}`. Public buckets close with the next request. Parcel does not notice on its own.
- Who decides that this is enough for your service is a legal question. **Operator must confirm with counsel.**

## When a match arrives

Cloudflare sends **one email per day** with the paths of the files it matched in the last 24 hours. If possible, it blocks the address. The email says when a block failed.

Cloudflare's block covers only its own copy of the public address. Signed links and downloads in the app still work until Parcel blocks the file too.

**Do not open, download or forward the file.**

1. **Create a case.** Put the content address before the path from the email: `https://files.example.com` and `/c/…`. Send it through `/report` with the reason "Sexual abuse or exploitation of a child". Write in the description that Cloudflare's tool matched it, and when. Keep the reference.
2. **Find the case** by that reference in the moderation queue.
3. **Place a legal hold.** The bytes stay for as long as the hold lasts.
4. **Quarantine the file.** Now nobody can read it, on any path. Decide too whether to suspend the organization.
5. **Purge the address** in Cloudflare if the owner had set a cache time: **Caching > Configuration > Purge Cache > Custom Purge > URL** ([guide](https://developers.cloudflare.com/cache/how-to/purge-cache/purge-by-single-file/)).
6. **Report it** to the authority for your country, such as the [NCMEC CyberTipline](https://report.cybertip.org/) or a hotline found through [INHOPE](https://www.inhope.org/). Parcel sends no reports. See [legal duties](../adr/0007-content-moderation.md#legal-duties-of-the-operator).
7. **Later**, when the duty to preserve has ended: choose `remove`, release the hold, and tell Cloudflare that the content is gone.

Do not ask Cloudflare to lift a block unless the match was wrong or the file is gone. You must confirm one of the two in the request. The page is **Security Center > Blocked Content**.

## What stays open

- Between the moment a file becomes public and the next email, up to a day can pass. If Cloudflare's block fails, the file is reachable during that time.
- Parcel does not read the email. Someone has to.
- Videos and signed links are not covered by anything except the operator's own hash list, which finds identical files only.
