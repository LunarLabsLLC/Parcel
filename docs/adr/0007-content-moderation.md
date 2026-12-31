# ADR 0007: Content moderation

- Status: accepted. The core is implemented. What is missing is listed under [Not built](#not-built).
- Date: 2026-12-27

This page is a technical decision, not legal advice. **Every legal point below: operator must confirm with counsel.**

## Context

Parcel stores files and gives them public addresses. People will try to use it for malware, phishing, copied works and child sexual abuse material (CSAM). Sharing, a CDN and registries will make this worse.

Whoever runs an instance is the service provider: a company with its own server, or LunarLabs for a managed instance. Parcel cannot decide for them. It must give them the tools, safe defaults and honest limits.

## Decision

1. Files are checked before strangers can get them. When a check cannot run, the file stays closed.
2. A blocked file is **quarantined**: nobody can read, replace or delete it, and its bytes are kept.
3. Anyone can report a file. Reports never take a file down by themselves; a person decides.
4. Instance administrators work with metadata. No API call gives them the bytes of a reported file.
5. Parcel never includes hash lists, and never pretends to have a provider it does not have.
6. A new instance shares nothing with strangers until files are matched against known hashes, or its operator decides otherwise. See [Public exposure](#public-exposure).

### Decisions of the owner

Made by LunarLabs on 2026-12-27.

| Topic | Decision |
| --- | --- |
| Source of hashes | Decided later. No enrollment with NCMEC, PhotoDNA or IWF yet |
| Cloudflare | LunarLabs uses Cloudflare's CSAM Scanning Tool for files served through Cloudflare. [How to set it up](../self-hosting/cloudflare-csam.md). **It does not count as the hash source** |
| Managed instance of LunarLabs | **Public file sharing stays blocked until a real hash list, such as PhotoDNA or IWF, is connected.** It runs with `PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner` and `PARCEL_CLOUDFLARE_ATTESTATION=forbidden` |
| Self-hosted instances | Operators bring their own hash source |
| What administrators see | Metadata only. They never open a reported file |
| Public files above 100 MiB | Wait for an administrator. `oversize_action` stays `flag` |
| Private buckets | Not scanned |
| Evidence | Kept for 365 days |
| Attached storage | Only endpoints that the operator lists, by default. Members get a general error, the cause is in the server log. Changes of the list are recorded in the audit log of the instance |
| Sharing attached files | Private by default. Needs a listed endpoint, a sharing policy that allows it, and a member with the permission |
| Evidence copy of attached files | None. Parcel does not copy them |
| Presigned S3 URLs | Not share links. The sharing policy limits their lifetime, and can refuse them because they cannot be revoked one by one |

**How the block holds on the managed instance.** Two variables, and neither can be changed through the API:

- `PARCEL_PUBLIC_EXPOSURE=requires_hash_scanner`: nobody can choose `allowed`.
- `PARCEL_CLOUDFLARE_ATTESTATION=forbidden`: nobody can [attest](#cloudflare-and-attestation), and an attestation from an earlier time opens nothing. `forbidden` is the default. The managed instance sets it anyway, so that a different default in a later version changes nothing there.

When a real hash list is connected, sharing opens and both variables stay as they are.

### Public exposure

`public_exposure` decides whether files leave the instance without a sign-in. Downloads and [previews](0005-untrusted-content-origin.md#previews-in-the-web-app) for signed-in members are not public, so it does not touch them.

| Value | Public buckets | Signed links |
| --- | --- | --- |
| `allowed` | Open, as the other settings say | Open |
| `requires_hash_scanner` **(default)** | Only files that a hash scanner checked | Same |
| `disabled` | Closed | Closed |

**What satisfies `requires_hash_scanner`:** every configured hash scanner works, and `scan_public` is on. Today that means the operator's SHA-256 list. A PhotoDNA client would count too, once it exists. **ClamAV does not count**, because it looks for malware. If the list becomes unreadable, sharing closes with the next request and opens again when the list is repaired.

It is a rule for each file, not only for the instance:

- A file that only ClamAV checked is checked again before it is shared.
- `public_without_scan: allow` has no effect, with or without an [attestation](#cloudflare-and-attestation). It counts only with `allowed`.
- Previews do not need the check and do not start one, because looking at your own file is not sharing.
- Parcel ignores cache times set by owners and tells every cache to ask again, so a copy in a CDN does not outlive a decision.

**While sharing is closed:**

| Action | Answer |
| --- | --- |
| Make a bucket public, or create a public one | `403 public_exposure_blocked` |
| Create a signed download link | Same |
| Open any public or signed link, also an old one | Same, whether or not the file exists. Browsers get a page |
| Read, upload, replace or delete in the app or with an API key | Works |
| Previews in the app | Work, for the member who asked and only while signed in |
| Signed **upload** links | Work. They bring files in and show nothing |

- Buckets keep their setting. If sharing opens again, the same buckets and unexpired links work again.
- `public_url` and `public_base_url` are `null` meanwhile.
- `GET /auth/config` says whether public links and signed links are open, as two yes or no values, so the app can disable an action before someone tries it. It needs no sign-in and gives no reason. It reveals nothing new: anyone who opens a content URL sees the same from the `403`.
- Administrators see the reason in `exposure` of `GET /admin/moderation/policy`. `GET /admin/moderation/summary` counts the public buckets and the organizations that own them, so an administrator knows what a stricter policy closes. Buckets of suspended organizations are not counted, because they are closed already. The answer holds two numbers and no names, and only instance administrators get it.

**Where it is set.** `PARCEL_PUBLIC_EXPOSURE` is the start value and the loosest value allowed. Administrators can choose something stricter in the API, and a restart does not undo that. A looser value answers `409 public_exposure_locked`. Without the variable, the default applies and the API can choose any value. Every change is in the audit log, including a changed variable, which Parcel records at startup.

**Why this default.** The two possible mistakes are not equal:

- If the default were `allowed`, an operator who forgets the setting shares unchecked files with everyone. Nobody notices until harm is done.
- With `requires_hash_scanner`, an operator who forgets it gets a clear error on the first public bucket, and a warning at startup.

Nobody needs a hash list to run Parcel. Storage, uploads, the app and API keys work without one. An operator who trusts all users sets `PARCEL_PUBLIC_EXPOSURE=allowed`: one line, chosen on purpose.

#### Cloudflare and attestation

This is for self-hosted instances. **An attestation is not a hash check, and the managed instance of LunarLabs forbids it.** It lets an operator who accepts the limits below open public buckets without a hash list.

Parcel cannot ask Cloudflare whether its tool is on, so it does not count as a scanner. With `PARCEL_CLOUDFLARE_ATTESTATION=permitted`, an administrator can state it instead:

```json
{ "hash_scan_attestation": { "service": "cloudflare_csam", "statement": "On for files.example.com. abuse@example.com reads the emails." } }
```

- The audit log records who said it, when, from where and in which words (`moderation.hash_scan_attest`), and also the withdrawal (`moderation.hash_scan_withdraw`).
- It opens **public buckets only**. Signed links never enter Cloudflare's cache, so its tool never sees them.
- It has an effect only with `requires_hash_scanner`.
- It replaces the hash check and nothing else. If ClamAV is configured and `scan_public` is on, a public file still waits for ClamAV, also during an outage and also with `public_without_scan: allow`. To serve files without a scan result, an administrator has to choose `public_exposure: allowed` or turn `scan_public` off.

**Who may attest.** `PARCEL_CLOUDFLARE_ATTESTATION` is `forbidden` (default) or `permitted`. `attestation_permitted` and `attestation_reason` in `GET /admin/moderation/policy` say which. While it is `forbidden`:

| Action | Answer |
| --- | --- |
| Attest | `409 attestation_forbidden`. Nothing else in the same request is saved |
| Read an earlier attestation | Still there, with who gave it and when |
| Open a public bucket on an earlier attestation | Closed. The attestation counts again if the operator sets `permitted` |
| Withdraw an earlier attestation | Works, and is in the audit log |

Parcel stores the setting at startup and records a change in the audit log, as it does for `PARCEL_PUBLIC_EXPOSURE`.

**Why `forbidden` is the default.** The reasoning is the same as for [public exposure](#public-exposure):

- An operator who forgets the setting gets a clear refusal that names the variable. With `permitted` as the default, an operator who wants no attestations would learn that it was missing only after public buckets had opened.
- An attestation is one person's word and opens files to everyone. Whether that is enough is a decision for whoever runs the server, not for every administrator account. A stolen administrator session cannot attest, because it cannot change the variable.
- It costs a self-hosted operator one line, once.

**What an attestation does not give you:**

| Limit | Consequence |
| --- | --- |
| It is a person's word | If the tool is turned off, or visitors reach the server around Cloudflare, Parcel does not notice |
| The tool looks at images only | Videos, archives and documents are never checked |
| It looks after the file is public | The first visitors can get the file. Cloudflare reports once a day by email |
| Parcel gets no result | No file is marked as checked, and nothing is quarantined until a person does it |

A hash list checks every type of file before it is shared, but finds identical files only. Using both is better than either.

### When a file is checked

| Event | What happens with the default policy |
| --- | --- |
| Upload to a public bucket | Queued for a scan. Public and signed links answer `503 awaiting_scan` until it is clean |
| Private bucket becomes public | Every unscanned file in it is queued |
| Someone creates or opens a signed download link | The file is queued |
| Upload to a private bucket | Nothing, unless the operator turns on `scan_private` |
| A scanner is configured for the first time | Every file in a public bucket is queued |
| A hash list is added while `requires_hash_scanner` applies | Every file in a public bucket that no hash list has checked is queued |

Scans run in the background, inside `parcel-server`. A public file is therefore unavailable for a moment after its upload.

### States

| State | Members | Public and signed links |
| --- | --- | --- |
| `unscanned` | Yes | Yes when public scans are off. Otherwise queued |
| `pending`, `error` | Yes | `503`, or served when `public_exposure` is `allowed` and `public_without_scan` is `allow` |
| `clean` | Yes | Yes. With `requires_hash_scanner`, only after a hash check |
| `flagged` | Download yes, preview no | `404` until an administrator decides |
| `quarantined` | `403 object_quarantined` | `404` |

This table applies while sharing is open. While it is [closed](#public-exposure), links answer `403`.

`error` means a scanner failed. Parcel tries again after 1 minute, then 2, up to every 10 minutes.

One function, `objects.Service.Content`, returns file bytes to a client, and it needs to know who is asking. The API, public links, signed links and previews all use it, so no path skips the check for quarantined files. [Share links](0008-sharing.md) use it for all four of their addresses. Registries and the edge must use it too.

### Attached buckets

An [attached bucket](../storage/s3-compatibility.md#attached-buckets) shows files that Parcel does not store. The owner can change them at any time, without Parcel. The same rules apply as far as that allows:

| Topic | Rule |
| --- | --- |
| Scans, states, quarantine, reports, suspension | Same as for stored files. The scanner reads the file from the attached storage |
| Media type and size policy | Files that break it are left out of the index. The type is guessed from the file name, and the content is not compared with it |
| What a result belongs to | One version: key, ETag, size and modification time. A changed file keeps its ID, cases and links, and needs a new scan. A flagged one stays flagged, and the history of its case shows the change |
| `dismiss` after the content changed | The finding was about the earlier content, so the new content is not released. It is scanned like any new version |
| Slow or large files | Two of the four scans that run at once are only for stored files, and an organization has one attached file scanned at a time. The source must send 512 KiB per second and may pause for 30 seconds. Files above 5 GiB count as too large to scan |
| Public and signed links | Only when the operator trusts the endpoint and the sharing policy allows sharing attached files. Private by default |
| A quarantined file changes or disappears | It stays quarantined and listed until an administrator decides |
| `remove`, `place_hold` | `409 file_not_stored_here`. Parcel cannot delete the file or keep evidence |
| The bucket is detached or attached again | Open cases stay, with `content: deleted`. Files that are attached again are new files without earlier results |

**Why sharing needs a trusted endpoint.** A scan result says something about the bytes that the scanner received. Whoever runs the storage can answer the scanner with one file and a visitor with another, with the same ETag and date. Parcel cannot notice that. For a service that the tenant runs, a scan therefore proves nothing. The operator lists the services that do not cooperate with a tenant in this way, such as their own MinIO or a large provider. All other attached buckets can be read by members only, as if they had opened the storage themselves.

**Why a trusted endpoint is not enough.** The operator says with the list that a scan result can be believed. Whether files should leave the organization is another question, and the sharing policy answers it.

**An operator who must preserve evidence** has to secure an attached file at its source. The case shows the bucket and the key, and the audit log has the endpoint.

### Policy

Instance administrators change it with `PATCH /admin/moderation/policy`. Every change is in the audit log with the old and the new policy.

**Try a change first.** `POST /admin/moderation/policy/dry-run` takes the same body, gives the same errors and saves nothing. It answers with the policy as it would be, and with the state before and after for:

| Part | States | Numbers |
| --- | --- | --- |
| Public buckets | `open`, `after_check`, `closed` | Buckets, their organizations, files that open and files that close |
| Signed download links | Same | None, because Parcel keeps no list of them |
| Previews for members | Always `open` | None |
| Attestation | `none`, `no_effect`, `in_effect` | None |

- It runs the real change in a transaction and rolls it back, so both follow the same rules. The files are counted with the function that decides about every download.
- It does not queue scans. The real change does, and that rewrites a row for each file. Doing it only to roll it back would hold up uploads.
- The answer describes this moment. If a bucket or a scan result changes before the administrator saves, the numbers change too. If the policy changes, the save is refused. See [Decisions on outdated facts](#decisions-on-outdated-facts).
- It is not in the audit log, because nothing changed. It needs the same recent sign-in as the change. Each account can ask 10 times in a row and then once every two seconds.
- It is a path of its own and not `PATCH …?dry_run=true`. A server that does not know a parameter ignores it, and would save the change.

| Field | Default | Meaning |
| --- | --- | --- |
| `public_exposure` | `requires_hash_scanner` | See [Public exposure](#public-exposure) |
| `hash_scan_attestation` | None | Needs `PARCEL_CLOUDFLARE_ATTESTATION=permitted`. See [Cloudflare and attestation](#cloudflare-and-attestation) |
| `scan_public` | On when a scanner is configured | Files in public buckets and behind signed links |
| `scan_private` | `false` | Every file |
| `public_without_scan` | `block` | `allow` serves files that have no scan result, for example during a scanner outage. Counts only with `public_exposure: allowed` |
| `malware_action` | `quarantine` | `flag` leaves the file readable for members |
| `oversize_action` | `flag` | For files a scanner cannot finish. `allow` treats them as clean |
| `allowed_content_types`, `blocked_content_types` | Empty | Checked against the declared type. Blocked types are also compared with the first 512 bytes |
| `max_object_bytes` | None | For every upload on the instance |
| `retention_days` | `365` | How long removed files of a case, and contact details of reporters, are kept |

A match in the hash list always quarantines. There is no setting for that.

A type check stops mistakes and simple abuse. It does not stop someone who disguises a file.

## Finding known abuse material

Known CSAM is found by comparing hashes. The lists are handed only to approved organizations, so a public repository can contain the code that compares and never the list.

| Option | Access | Finds | In Parcel |
| --- | --- | --- | --- |
| Exact SHA-256 against the operator's own file | Whoever supplies the list sets the terms | Identical files only. One changed byte escapes | **Built** |
| [IWF Hash List](https://www.iwf.org.uk/our-technology/our-services/image-hash-list/) | IWF members, under licence | PhotoDNA, MD5, SHA-1 and SHA-256 hashes | The SHA-256 part works with the file above |
| [NCMEC](https://www.missingkids.org/cybertiplinedata) hash sharing | Electronic service providers registered with NCMEC | Hashes shared by NCMEC | Works if the operator receives SHA-256 values. We could not check the formats |
| [PhotoDNA Cloud Service](https://www.microsoft.com/en-us/photodna/cloudservice) | Free for qualified organizations, after vetting | Altered copies of known images | Not built. Setting it stops the server with "requires operator enrollment" |
| [Cloudflare CSAM Scanning Tool](https://developers.cloudflare.com/cache/reference/csam-scanning/) | A switch in the operator's Cloudflare dashboard | Known images that enter Cloudflare's cache. [Cloudflare says](https://blog.cloudflare.com/the-csam-scanning-tool/) it uses fuzzy hashes, which also find altered copies | Nothing to call. Counts only through an [attestation](#cloudflare-and-attestation). Works beside Parcel, see [the guide](../self-hosting/cloudflare-csam.md). Parcel's part is below |
| [Thorn Safer](https://safer.io/) | Commercial contract | Known and new CSAM | Not built |
| [PDQ](https://github.com/facebook/ThreatExchange/tree/main/pdq) (Meta, BSD) | Free code, but the operator still needs a list | Altered copies of known images | Not built, see below |
| [TMK+PDQF](https://github.com/facebook/ThreatExchange/tree/main/tmk) (Meta, BSD) | Same | Altered copies of known videos | Not built. Its README calls the code "single-machine-only" |

**Parcel's part with Cloudflare.** Cloudflare's tool sees only files in its cache. Parcel therefore tells Cloudflare, and nobody else, that it may store public files and must ask again for each request (`Cloudflare-CDN-Cache-Control: public, no-cache`). It does this too when the owner of a file set `no-store` or `private`, because otherwise an uploader could switch the check off. Signed links and previews are never stored. This follows Cloudflare's documentation and was not tried with a real zone.

**Why no PDQ.** Meta publishes C++, PHP, Python, Java and WASM versions and no Go version. The Go ports we found are new, have few users and no audit, and some differ from Meta's reference results. A wrong hash here means a missed match or an innocent person accused. PDQ also has to decode untrusted images, which must not happen inside the server ([threat model, section 15](../security/threat-model.md#15-image-transform-abuse)). It can return as a separate, isolated scanner.

**What this means:** with the SHA-256 list alone, Parcel does not find a known image that was resized or saved again. An operator with public uploads needs perceptual matching from one of the providers above.

## Finding malware

[ClamAV](https://docs.clamav.net/manual/Usage/ClamdProtocol.html) runs as an optional service of its own. Parcel sends each file over TCP and reads the answer. ClamAV is GPL-2.0; Parcel only talks to it and does not contain it.

- The connection has no encryption and no password. Keep it on a private network. The Compose file does.
- Files above the limit (100 MiB by default) are not sent. `oversize_action` decides about them.
- The service sets `AlertExceedsMax yes`. Without it, ClamAV does not report that it stopped at a limit.

**Known holes, measured with ClamAV 1.5.5 on 2026-12-27:**

| File | Answer |
| --- | --- |
| Zip files nested 25 deep | Limit reported, so Parcel flags it |
| Gzip with 150 MiB inside | Limit reported, so Parcel flags it |
| Zip with one 150 MiB file inside | `OK`. ClamAV skips the large file and does not say so |
| Zip with a 150 MiB file and an EICAR test file | EICAR found |

An encrypted archive cannot be inspected either. A clean result means "nothing found", not "safe".

## Cases and decisions

A finding or a report opens a case. Everything about the same version of a file lands in one case. The queue shows `open` cases, including those where a scanner already quarantined the file, because a person still has to look.

The most severe cases come first, and inside a severity the one that waits longest.

| Severity | Categories |
| --- | --- |
| `critical` | `child_safety`, `known_hash` |
| `high` | `malware`, `phishing`, `illegal` |
| `routine` | `copyright`, `personal_data`, `unscannable`, `other` |

- Severity is an order of work, not a legal ranking. **Operator must confirm with counsel.**
- A later, more severe report raises a case. A weaker one never lowers it.
- Each case says in `reach` what members, the public link and signed links get right now. The value comes from the same function that serves files.
- An administrator needs a sign-in from the last hour, for reading too. `release_hold` needs one from the [last five minutes](0009-sign-on.md#changes-that-need-a-fresh-sign-in). Signing in again ends the old session.

| Action | Effect |
| --- | --- |
| `dismiss` | Closes the case and releases the file. Content of an attached file that [changed after the finding](#attached-buckets) is scanned first |
| `quarantine` | Blocks the file, or confirms the scanner's quarantine |
| `remove` | Takes the file out of the bucket and keeps the bytes for the retention time |
| `suspend_owner` | Blocks the organization, its keys and all its links. Can also disable its owners' accounts |
| `place_hold`, `release_hold` | Keeps the bytes for as long as the hold lasts |

- Each action needs a note, which only administrators see. `owner_notice` is the text for the owner. Members of a suspended organization see it with the organization, because everything else answers `403`.
- The owner's audit log says that a file was flagged, quarantined, removed or released. It never says which scanner matched, who reported it, or who decided.

### Decisions on outdated facts

Two administrators can work at the same time, and a page can be old. A decision therefore names the version it was made on, and Parcel refuses it if that version is not the current one.

| Request | Names the version with | Refusal | The answer contains |
| --- | --- | --- | --- |
| Decide a case | `expected_updated_at` | `409 case_changed` | `current_case` |
| Change the policy, or try a change | `expected_updated_at` | `409 policy_changed` | `current_policy` |
| Lift a suspension | `expected_created_at` in the query | `409 suspension_changed` | `current_suspension` |

- The value is required. Without it the answer is `422`.
- It is compared after the row is locked, in the transaction that makes the change. Of several decisions made at once on the same version, one counts.
- It applies to every decision, also to stricter ones. Whoever has to close sharing at once sends the change again with the `updated_at` from the answer.
- A database trigger moves `updated_at` forward with every write to a case or to the policy, by at least a microsecond. New code cannot forget it.

**What gives a case a new version:** a decision, a report, a finding, a legal hold, a suspension from this case, and the file leaving the bucket. When a suspension is lifted, the case that it came from gets one, and so does every open or quarantined case of the organization whose file is still in its bucket. Otherwise a page that says "closed, because the organization is suspended" could release a file to everyone.

**What does not:** the visibility of the bucket and the policy. A dismissal says that the file is acceptable, not who may see it, and the owner can publish the bucket a minute later.

**Why a loosening change is not compared with its dry run again.** What a change opens depends on the policy, on which scanners the server started with, and on whether they work.

- The first two are covered by the version. Parcel stores the names of its scanners at startup, and a different set gives the policy a new version and an audit event.
- A hash scanner that fails or recovers moves sharing only between closed and "after a check". It never serves a file that the review said would wait.
- The numbers of files can differ, because owners keep working.

**Sending a decision twice.** All three requests accept an `Idempotency-Key`. A repeat with the same key is not applied again, also when it arrives while the first one is running or after the first answer was lost. Parcel finishes a request with a key even if the client is gone. A repeated decision answers with the case as it is now. Parcel stores no copy of the first answer, because that copy would hold the contact details of reporters and could show an old state.

**Known limit:** someone who sends many reports about one file can make an administrator confirm a decision again. The rate limit for reports slows this down.

### Quarantine, not deletion

Deleting at once would destroy evidence and make mistakes permanent.

- If the owner deletes or replaces a file with an open case, the reported version is kept for the retention time. It counts toward the [quotas of the organization](0011-organization-quotas.md#deleted-files-count-until-they-are-gone) until the case is decided, and for nobody after that.
- After that, Parcel deletes it. A legal hold stops this.
- Kept files stay in the same storage as all others. They are not encrypted separately, and they are part of backups.

### Reports

Anyone can report a file at `/report`, without an account and without JavaScript. `POST /abuse-reports` does the same for programs. Both follow the same rules.

- The page loads three things, all from the app's address: the fonts Archivo and Inter, and the favicon. They are in the server binary under `/report/{version}/…` and cached for a year, so the page works without the web app. Its policy allows them with `font-src 'self'` and `img-src 'self'`. The script and the styles are allowed by their exact hash only.
- The link must be the address of a file on this instance, or a [share link](0008-sharing.md). The page of a share link opens the form with the address filled in.
- One client address can send 5 reports at once and then one every 2 minutes.
- The answer is the same whether or not the file exists.
- Parcel stores no address, browser or link signature of the reporter. A name and an email address are optional, except for copyright.
- Contact details are deleted when the retention time after the decision ends.

### The history of a case

The history is made of events of the instance, and those [expire](0004-tenancy-and-authz.md#how-long-events-are-kept). Added on 2026-12-31: the events of a case stay while it is open or quarantined, while it is on legal hold, while Parcel keeps its file, while an organization is suspended from it, and for 30 days after its last change. After that they are deleted when they are as old as the setting says. The case itself stays, with its status and its reports.

### Appeals and transparency

An account that a suspension disabled is told so at sign-in, with the operator's notice, but only after the right password.

There is no appeals form yet. An owner sees the state and the notice and contacts the operator; `dismiss` restores the file and is recorded. The audit log has every report, finding and decision with its time, so an operator can count them for a transparency report. Parcel does not create that report.

## Privacy

- **Private files are not scanned by default.** Scanning them finds abuse earlier, but it means checking content nobody shared. The operator can choose it and should tell users.
- Scanning happens on the operator's own machines. Parcel sends nothing to an outside service.
- Results contain the scanner, a label and a time, never a part of the file.
- Parcel does not encrypt files at rest or end to end, so an operator with disk access can read them. If a user encrypts a file before uploading, no scanner can check it.

## Legal duties of the operator

Read on 2026-12-27. **Operator must confirm with counsel** which of these apply, and what else does. Parcel does not send reports to any authority.

### United States

| Topic | What the source says | Parcel |
| --- | --- | --- |
| Reporting CSAM, [18 U.S.C. 2258A](https://www.law.cornell.edu/uscode/text/18/2258A)(a) | A provider with actual knowledge reports to the NCMEC CyberTipline "as soon as reasonably possible". [2258E(6)](https://www.law.cornell.edu/uscode/text/18/2258E) defines "provider" | The case shows the facts. The operator reports by hand |
| No duty to search, 2258A(f) | The section does not require a provider to "affirmatively search, screen, or scan" | Scanning is a choice of the operator |
| Preservation, 2258A(h) | The contents of a report are kept for 1 year after it is submitted, in a secure place with limited access | **Place a legal hold when you submit a report.** `retention_days` counts from the removal, not from the report |
| Penalties, 2258A(e) | Fines for knowing and willful failure to report | |
| Copyright, [17 U.S.C. 512](https://www.law.cornell.edu/uscode/text/17/512) | Among the conditions for protection: a designated agent, quick removal after a valid notice, counter-notices, and a policy for repeat infringers | The report form asks for work, contact, good faith, authority and signature. Counter-notices are handled by email |

The agent is registered in the [Copyright Office directory](https://www.copyright.gov/dmca-directory/), and the registration expires after three years.

### European Union

The [Digital Services Act, Regulation (EU) 2022/2065](https://eur-lex.europa.eu/eli/reg/2022/2065/oj/eng). EUR-Lex refused our automated download, so most of the text was read on an [unofficial copy](https://www.eu-digital-services-act.com/). Check the official text.

| Article | Topic | Parcel |
| --- | --- | --- |
| 6, 8 | Liability of hosts; no general duty to monitor | |
| 11, 12, 14 | Contact points; terms that explain moderation | The operator publishes these |
| 16 | A notice needs reasons, the exact address, a name and email (not for certain child abuse offences) and a statement of good faith. The host confirms receipt and tells the reporter its decision | The form has all of these and returns a reference. **The operator writes to the reporter; Parcel sends no email** |
| 17 | Reasons for the affected user | `owner_notice`. The operator writes the content |
| 18 | Tell the authorities about suspected crimes that threaten life or safety | By hand |
| 15, 20, 23 | Transparency reports, complaints, misuse. Articles 15 and 19 exempt micro and small enterprises from some of them | Not built |

### United Kingdom

The [Online Safety Act 2023](https://www.legislation.gov.uk/ukpga/2023/50/contents) covers services where users can encounter what other users upload ([section 3](https://www.legislation.gov.uk/ukpga/2023/50/section/3)).

- [Section 10](https://www.legislation.gov.uk/ukpga/2023/50/section/10): duties about illegal content. [Sections 20](https://www.legislation.gov.uk/ukpga/2023/50/section/20) and [21](https://www.legislation.gov.uk/ukpga/2023/50/section/21): reporting and complaints.
- [Section 66](https://www.legislation.gov.uk/ukpga/2023/50/section/66): reporting detected child abuse content to the National Crime Agency. Subsections 1 and 2 are in force since 7 April 2026.
- Ofcom's codes recommend perceptual hash matching for file-sharing services at high risk, whatever their size. We saw this only in search results for [Ofcom's guide](https://www.ofcom.org.uk/online-safety/file-sharing-and-file-storage-know-the-online-safety-risks-the-rules-and-how-to-comply), because the page refused our download.

**Exact SHA-256 matching is not perceptual hash matching.** A service in this group cannot rely on what Parcel has built in.

## Alternatives

- **Scan during the upload.** The client would know the result at once, but a scanner outage would stop all uploads, including private ones.
- **Delete on a match.** Simple, but it destroys evidence and cannot be undone.
- **Take a file down after a number of reports.** Easy to abuse against anyone.
- **Let administrators open reported files.** Useful for some decisions, dangerous for others, and it would end the rule that administrators do not read tenant content. If it comes, it needs its own decision.
- **Include a PhotoDNA client without access to test it.** Nobody could show that it works.

## Consequences

- Turning on a scanner closes every public file until it is checked. On a large instance, set `public_without_scan` to `allow` until the queue is empty. This works only with `public_exposure: allowed`.
- A large public file, such as a disk image, needs a decision by an administrator or `oversize_action: allow`.
- A new instance cannot share files until its operator sets up a hash list or chooses `allowed`.
- A download that has started is not stopped. Copies in browsers and caches stay until they expire. With `public_exposure: allowed`, that includes the CDN in front of Parcel if the owner of a public file set a cache time. **Purge the CDN after you change `allowed` to something stricter.**
- Any list with at least one hash satisfies `requires_hash_scanner`. Parcel cannot judge whether a list is good.
- A new signature or hash does not trigger a new scan of files that are already clean.
- A member can always download a file and send it to someone. No setting prevents that.
- Instance administrators now have one real power over tenants. [ADR 0004](0004-tenancy-and-authz.md) says so.

## Not built

- Perceptual matching: PhotoDNA, PDQ, TMK+PDQF, Safer
- Reports to NCMEC or the National Crime Agency
- Email to reporters and owners, an appeals form, transparency reports
- Scheduled scans of files that were already checked
- Reading Cloudflare's notification. It is an email to a person

## Evidence

- `httpapi`: `TestQuarantineBlocksEveryServingPath`, `TestOnlySharingStartsAScan`, `TestScannerOutage`, `TestReplacedFileKeepsItsOwnVerdict`, `TestMultipartUploadsAreScannedByContent`, `TestFlaggedFilesWaitForReview`, `TestEvidenceIsKeptUntilRetentionAndHoldEnd`, `TestOwnerCannotDestroyReportedEvidence`, `TestAbuseReports`, `TestAbuseReportsAreRateLimited`, `TestModerationDataStaysWithInstanceAdmins`, `TestSuspension`, `TestUploadPolicy`, `TestEICAREndToEnd`
- Previews while sharing is closed: `TestPreviews`, `TestPreviewsBelongToOneSession`, `TestPreviewSessionStartsOnlyFromTheApp`, `TestClosedExposureRefusesEveryPublicPath`
- Public exposure: `TestClosedExposureRefusesEveryPublicPath`, `TestFreshInstanceSharesNothing`, `TestHashScannerSharesOnlyCheckedFiles`, `TestAttestationOpensPublicBucketsOnly`, `TestForbiddenAttestationOpensNothing`, `TestConfigurationLimitsThePolicy`, `TestSummaryCountsWhatWouldClose`
- Dry run of a policy change: `TestPolicyDryRunMatchesTheRealChange`, `TestPolicyDryRunNeverPersists`, `TestPolicyDryRunRefusesLikeTheRealChange`
- Outdated facts and repeated requests: `TestStaleDecisionIsRefused`, `TestOnlyOneOfSeveralDecisionsCounts`, `TestStaleSuspensionIsNotLifted`, `TestStalePolicyIsRefused`, `TestRepeatedDecisionIsReplayed`, `TestDecisionWithALostAnswerIsReplayed`
- No file without a scan result on an attestation: `TestServingWithoutAScanNeedsOpenSharing`
- Queue and reach: `TestReachSaysWhatIsServed`, `TestCaseQueueStartsWithTheMostSevere`, `TestAMoreSevereReportRaisesTheCase`, `TestRestrictedObjectsOfAProject`
- Share links: `TestShareLinksCanBeReported`, and every share address in `TestQuarantineBlocksEveryServingPath`, `TestClosedExposureRefusesEveryPublicPath`, `TestHashScannerSharesOnlyCheckedFiles`, `TestAttestationOpensPublicBucketsOnly` and `TestSuspension`
- The pages in the web app: `web/tests/admin/`, and the [visual review](../design/reviews/fable-visual-review-7.md) that approved them
- Pages for people: `TestReportPageRunsOnlyItsOwnCode`, `TestReportFormWithoutJavaScript`, `TestReportFormKeepsWhatWasTyped`, `TestReportFormRefusesOtherSites`, `TestBrowsersGetAPageInPlaceOfAProblem`. `publicpage`: `TestPagesServeTheirFilesUnchanged`, `TestBrandFilesAreTheBrandFiles`
- Sign-in and headers: `TestAdministrationNeedsARecentSignIn`, `TestDisabledAccountIsToldOnlyAfterTheRightPassword`, `TestCloudflareKeepsPublicFilesUnderReview`
- `moderation/scan`: `TestVerdicts`, `TestOutageIsNeverClean`, `TestUnreadableFileIsNeverClean`, `TestRealClamd`, `TestMatchesAndReloads`, `TestRefusesBrokenLists`, `TestProvidersNeverReportAResult`
- The tests use the EICAR test string, made-up files and made-up hashes only.
- By hand on 2026-12-27, in Chromium over plain HTTP: the report form with and without JavaScript, offline, rate limited, light and dark, desktop and phone, with forced colours and with more contrast. The copy buttons over HTTPS. The "Try again" link of a file that is being checked, for a public and a signed address. In Firefox 142: the form, its fonts and the "Try again" link. Safari and a screen reader have not been checked.
