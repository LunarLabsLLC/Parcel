# ADR 0008: Share links

- Status: accepted. The server and the API are implemented. The pages of the web app are in progress.
- Date: 2026-12-27. Ownership, settings and the password cookie changed the same day

## Context

People want to send a file as a short address, straight from a screenshot tool, and take it back when it was a mistake. The [product requirements](../architecture/prd.md) ask for ShareX uploads, short links with expiry, password and download limit, and links that can be revoked at once.

Signed URLs do not fit. They are long, cannot have a password or a limit, and cannot be revoked one by one. Public buckets open everything in them.

Sharing is also the easiest way to spread harmful files, so it had to wait for [moderation](0007-content-moderation.md).

## Decision

A share link is a row in the database that points to one file. Its address is on the [content origin](0005-untrusted-content-origin.md):

| Address | Answer |
| --- | --- |
| `/s/{id}` | A page with the name, size, preview and download button. [Section 15.11 of the design](../design/DESIGN.md#1511-public-share-page) describes it |
| `/s/{id}/raw` | The file, shown in the browser if its type is safe |
| `/s/{id}/download` | The file, always as a download |
| `/s/{id}/oembed` | Data for link previews in chats |

- **The ID** has 16 characters with 80 random bits. It is not derived from anything, so nobody can guess or count links.
- **The link follows the file, not the name.** Replacing the file changes what the link shows. Deleting it ends the link, and a new file with the same name does not bring the link back.
- **Creating a link** needs `shares.create`. For an existing file it also needs `object:read`, so nobody shares a file they cannot open.

### Who a link belongs to

**A link belongs to the person who made it.** For a link that a tool made, that is the person who created the API key. The API names the person as `owner` and the key as `created_by`.

| Permission | Own links | Links of others |
| --- | --- | --- |
| See, with address | `shares.read.own` | `shares.read.all` |
| Change, and undo a revocation | `shares.update.own` | `shares.update.all` |
| Revoke | `shares.revoke.own` | `shares.revoke.all` |

- Developers have the permissions for their own links, administrators and owners have all of them, and viewers have none. [ADR 0004](0004-tenancy-and-authz.md#share-links) has the rules for roles and keys.
- A link you may not see answers `404`, exactly like a link that does not exist. Lists leave it out.
- If the account of the owner is deleted, only the `.all` permissions reach the link. Leaving the organization does not end a link, but its owner can no longer reach it.
- Changing a link returns it, so a change also needs the permission to see it. It needs `object:read` too, as creating does: removing a password or bringing a link back opens the file. Revoking works without both.
- **An owner cannot undo what an administrator revoked.** That needs `shares.update.all`.

### Settings for new links

Organizations and projects can set what a new link gets when nobody chooses, and what it may never exceed. The server applies both. The web app only shows them.

| Setting | Without any setting | A project |
| --- | --- | --- |
| Lifetime of new links | 30 days | Can choose its own |
| Longest lifetime | 30 days | Can only shorten it |
| Who can open them: `public`, `password`, or `members` without a link | `public` | Can choose its own |
| Password required, which also ends signed URLs that read | No | Can only require it |
| File names: random or original | Random | Can choose its own |
| Folder, and a folder for the date in UTC | None | Can choose its own |
| Bucket for uploads | None | Can choose its own |
| Projects may choose their own values | Yes | – |
| Members may choose other values for one link | Yes | Can only forbid it |
| Only links that can be revoked one by one: no signed URLs | No | Can only require it |
| Files of attached storage may be shared | No | Decides, not the organization. A bucket can decide for itself |

- **The closest value wins**, inside the limits: the request, then the API key, the project, the organization, and Parcel.
- **Limits take the strictest value.** They hold for everyone, administrators included. An administrator who needs an exception changes the setting, and that is in the audit log.
- **A default above a limit is lowered** and never an error. So an organization can tighten a limit without looking at every project first.
- **No permanent links until someone allows them.** An administrator sets the longest lifetime to `0`.
- **When members may not choose**, a link can still end earlier or be protected better. It cannot live longer, be more open, or have another name or folder.
- A request outside the limits answers `422 share_policy_violation` and names each field. An upload is refused before the file is stored.
- **When the settings change during an upload**, the new ones count. Parcel reads them again before it stores the file. If the link then cannot be created, Parcel removes the file, also when the client has already left. The audit log shows the upload and the deletion.
- **Existing links keep their terms.** A stricter setting applies when someone changes the expiry or the password. A longer lifetime counts from the day the link was made, so nobody can renew a link again and again.
- Reading the settings of a project or a bucket needs `shares.create`. The answer has the value and the level that decided it. Changing them needs `shares.settings.manage` and a signed-in person.

**Files of attached storage are private until a project or a bucket allows it.** A trusted endpoint says that the operator knows the storage. It does not say that its owner wants to publish it. So a public bucket, a signed URL and a share link need three things: a trusted endpoint, `share_attached_files` on the bucket or its project, and the permission of the person for that action. The bucket wins over the project. An organization cannot allow it for everything at once, and `projects_may_override` does not take the choice away from projects. It changes nothing for files that Parcel stores.

**Signed URLs follow the limits, but they are not share links.** A signed URL is not stored, so nobody can revoke one alone or see who has it. One made with an API key [ends with this key](0010-roles-teams-service-accounts.md#signed-urls-made-with-a-key). Everyone with the URL can read the file, so a `GET` needs `shares.create` and `object:read`, like a share link. The longest lifetime of a share link holds for signed URLs too, for `GET` and `PUT`, when they are made and at every use. A presigned S3 URL carries its lifetime. One of the REST API does not, so Parcel compares the time it has left: after the limit becomes shorter, a URL with more time left answers `403 share_policy_violation`, and works again once less is left. An S3 access key cannot have `shares.create`, so for a URL that reads the role of its creator needs it. Where every link has to be revocable, `require_revocable_links` refuses new signed URLs, and those from before stop working with the next request. Previews for signed-in members are not links and stay.

**A signed URL never opens a file that needs a password.** It cannot ask for one, so it would be a way around it. The rule covers every signed request that reads a file, `GET` and `HEAD`, when the URL is made and again each time it is used:

1. **By the settings:** where a share link without a password is not allowed, the answer is `403 unprotected_links_off`. That is the case with `require_password`, and with `members_may_override: false` when the visibility is `password` or `members`. A visibility of `password` that members may change is only a default and refuses nothing.
2. **By the file:** while a file has an active share link with a password, the answer is `403 object_password_protected`. It does not matter who made the link. So a new password link stops the signed URLs that exist for its file. When the link expires, is used up or revoked, or loses its password, signed URLs work again. Restoring it refuses them again. Moderation is decided first, so a quarantined file keeps its neutral answer.

A signed `PUT` opens nothing, so uploads keep working. An S3 presigned URL follows the same rule, also when it lists a bucket or copies: the source of a presigned copy counts as read, with the settings of its own bucket. While public sharing is closed, a presigned URL cannot read, list or copy at all.

**A browser that opens a stopped signed URL gets a page without the reason:** "This link no longer works. Ask whoever sent it for a new one." It is the same page for every rule, for a signature that is expired or wrong, and for a key that was revoked, because a visitor can do the same thing in every case. A program gets the problem document with the code. Whoever holds the URL can therefore still read the reason there. A signed `PUT` and a preview always get the problem document. The S3 endpoint always answers with an S3 error, because programs use it.

`settings.Store.LinkRules` answers the questions about the settings for one bucket, `buckets.LinkRules` has the two checks, and `shares.Service.CheckUnprotected` looks at the links of a file. Everything that shares a file asks them.

**An expired link never deletes its file.** There is no setting for that. If one is ever added, it has to be separate, off by default, and in the audit log.

### One check for every path

All four addresses open the file through `objects.Service.Content`, the same function that guards public buckets and signed URLs. Sharing has no rules of its own:

1. Is public sharing open? If not, every link answers `403 public_exposure_blocked`, before Parcel looks up whether the link exists.
2. Is the link still valid? If not: `410` with the reason.
3. Is there a password, and does this browser have it?
4. Is the file quarantined, flagged, too large to check, or from a suspended organization? Then `404`. Not checked yet? Then `503`, with a link to try again.

Share links count as signed links, so an [attestation about Cloudflare](0007-content-moderation.md#cloudflare-and-attestation) never opens them. Files carry `Cache-Control: private, no-store` and pages `no-store`. No CDN keeps a copy, so revoking works with the next request.

`410` tells a person with the link why it stopped working. That reveals that the link once existed, but only to someone who has its 80 random bits.

### Password

- Stored with Argon2id, like account passwords. The API answers only whether there is one.
- The page sends it as a form. After the right password the browser gets a cookie for this one link, for one hour.
- **The cookie** is always `Secure`, `HttpOnly` and `SameSite=Strict`. It has no `Domain`, so only the content host gets it, and its path is `/s/{id}`. On HTTPS its name starts with `__Secure-`.
- **What is in it:** the time it ends and a signature over that time, the ID of the link and a random key of the link. The server checks all of it on every request, so a browser that keeps the cookie longer gains nothing. The password and its hash are not in it, and not in the signature either.
- **What ends it:** a new password, removing the password, and revoking the link each give the link a new random key. A link that was restored asks for the password again.
- `Strict` means that someone who opens the link again from another site, such as a chat in the browser, enters the password again.
- **Passwords need HTTPS.** On a content origin with plain HTTP, setting or entering one answers `409 share_password_needs_https`, because the password and the cookie would travel in the clear. A loopback address, such as `http://localhost:8080`, is the exception for development.
- 5 attempts at once for each client address and link, then one a minute. All addresses together get 30 attempts for each link, then one every 30 seconds. Above the limit, the right password is refused as well, without checking it. So the answer says nothing about the password.
- A page behind a password shows no name, no size and no data for chat previews.

### Download limit

One SQL statement checks the limit and counts, so two requests cannot share the last download. The count goes up before the first byte.

- Links with a limit ignore range requests. Otherwise someone could fetch a file in pieces and count once, or fetch everything but the first byte and not count at all. An interrupted download uses up one attempt.
- Their page shows no preview, because a preview hands out the file.
- Without a limit, the count is a statistic. It goes up when a file is requested from its first byte, or when the page shows the text.
- **Playing a video counts once.** A player asks for the beginning and then for parts further on, and those do not count. A request that skips the first byte counts only if the server sends the whole file anyway. A request for only the first two bytes does not count either: [Safari asks for them first](https://bugs.webkit.org/show_bug.cgi?id=232174) to see whether the server can send parts. Playing the video again later may count again.

### Uploads from tools

`POST …/buckets/{bucket}/shares` stores a file and answers with its link. It accepts a form, which ShareX sends, or the file as the body. `Accept: text/plain` returns only the address. See the [guide](../self-hosting/sharex.md).

- **A key for one bucket.** API keys can now have a `bucket_id`. Such a key gets `404` for every other bucket and for the project and organization around it, and `403` for the account of its creator. A key with only `shares.create` can add files to its bucket and nothing else: no reading, listing, replacing or deleting, and no managing links.
- **The role counts too.** The person behind the key must be allowed to write objects. Otherwise a role that may only share could use a key to store files.
- **Lifetime.** It starts when the file is stored, so a slow upload does not use it up. A key can have its own lifetime for the links it makes, kept on the server. `PATCH …/api-keys/{id}` changes it without touching the computer it is on. The limits of the project still win.
- `POST …/buckets/{bucket}/sharex-config` creates such a key and answers with a ready `.sxcu` file. The file has only the options that were chosen. Everything else follows the settings, also when they change later. The key is in the file, so Parcel shows it only once and stores a hash, like for every key.
- **Names.** `naming=random` is the default. `naming=original` keeps the name of the file, and refuses an existing name instead of replacing the file. Random names also keep words out of the address of a private file.
- **Folder.** `folder=screenshots/desk` sorts the files, and `date_pattern=YYYY/MM` adds a folder for the date in UTC. It is no limit of the key, unless members may not choose. A name with the local time is up to the tool: it knows the time zone of the person, and the server does not.
- **For members.** `visibility=members` stores the file without a link. The answer has the address in the web app. A public bucket refuses this with `409 bucket_is_public`, because everyone could open the file. A bucket that becomes public later opens the files in it.
- The password travels in the header `X-Share-Password`, not in the address, because addresses end up in logs. A `.sxcu` file never contains one.
- While public sharing is closed, an upload that asks for a link is refused before the file is stored. If it closes during the upload, the file is removed.

### What members see

- Each link has a `reach`: whether it opens the file now, and if not, why. It comes from the same rules as the answer to a visitor, so the app does not have to work it out from the state of the file, the link and the instance.
- The list can be filtered by key or address, status, one or more values of `reach`, password, creator and file. The server filters before it cuts a page, so every page but the last is full. The filter for a file is also the answer to "how many links open this?" before it is replaced or deleted.
- A link that a tool made names the API key as its creator, like the audit log. The public page names the person behind the key, if the link shows a sender at all.

### The page and link previews

The page has no script. Its policy allows its own style by hash, and fonts, images, media and forms from the content origin. The fonts and the icon of the brand are the same files as on the report page. Text is escaped and never rendered as HTML, up to 256 KiB.

A file called `invoice…fdp.exe` could look like `invoiceexe.pdf` if its name reverses the direction of text. Two rules prevent that:

- **New names cannot contain invisible formatting characters** (Unicode category `Cf`), in any upload. This also refuses joiners, which some emoji and the spelling of some languages, such as Persian, need. Files that already have such a name can still be read, changed and deleted.
- Titles, descriptions and older names show characters that reverse the direction as `�`. The name of the downloaded file has the same replacement.

HTML files are downloads. SVG files are shown as images and in the sandbox of [ADR 0005](0005-untrusted-content-origin.md), where scripts do not run.

Chats read OpenGraph tags and [oEmbed](https://oembed.com/). They get the name of the file unless the sender sets a title, a description and a color, or turns this off. oEmbed uses the type `link`: the types for pictures and videos need a width and height, which Parcel does not know.

Links ask search engines not to list them.

### Files of attached buckets

A link to a file of an [attached bucket](0002-storage-abstraction.md) follows the same rule as a signed URL, `attachment.shareable` in the API. Files leave the organization only while the operator lists the endpoint in `PARCEL_ATTACH_TRUSTED_ENDPOINTS` and [`share_attached_files`](#settings-for-new-links) allows it for the bucket or its project.

- **Otherwise nobody can make a link.** The answer is `403`, with `attachment_not_trusted` or `attachment_sharing_off`, before anything is stored.
- **When either ends, existing links stop serving.** They are not revoked: `status` stays, `reach` is `members_only`, and nothing is counted as a download. When both hold again, the same links work again, unless they ended in the meantime. Their time keeps running.
- **Visitors get the same `404` as for a missing file**, on share links and signed URLs. The reason concerns the operator and the organization, and a visitor cannot do anything about it.
- The file and its link survive a change in the other storage: the link serves the new version after the next sync. A file that was deleted there ends its links, also if a file with the same name comes back.
- An outage of the other storage ends no link and uses up no download. Visitors get `502 attachment_unavailable` until it answers again.
- Uploads with a link and `sharex-config` answer `409 bucket_read_only`.
- `GET …/buckets/{bucket}/dependents` counts the links that have not ended and the working API keys limited to the bucket. Detaching the bucket deletes both.

### Records

The audit log has `share.create`, `share.update`, `share.revoke` and `share.restore` with the person who did it, the owner of the link, and its terms before and after. `administrative` marks a change to a link of someone else. A changed password is recorded as changed, without a value. `share_settings.update` and `api_key.update` have the values before and after as well.

It also has `share.limit_reached` and, at most once an hour for each link, `share.password_limit_reached`. The last two name no person and store no address or browser of the visitor. Passwords, addresses of links and keys are never in the audit log.

Parcel keeps no list of visitors. A link has the number of downloads and the time of the last one, and nothing about who it was. The request log has the address of each client, like for every request, but not which link it opened. Someone who can read both could compare the times.

Wrong passwords are not counted for each link. The event for too many of them is what an owner can act on, and a number would also grow with every typing mistake.

Anyone can [report](0007-content-moderation.md#reports) a share link. The page links to the form with the address filled in. The report is about the file behind the link at that moment. If the file is gone, a new file with the same name is not blamed.

### Undo

A revoked link can come back for 10 minutes. After that it stays closed for good.

## Not chosen

- **Signed URLs with a short name.** The limit, the password and revoking all need a row in the database anyway.
- **Shorter IDs.** 6 or 8 characters look nicer, but then someone can find links by trying.
- **A key for the whole project in ShareX.** A key in a file on a desktop leaks sooner or later. It should open as little as possible.
- **Locking the file before the bucket.** Uploads and deletions lock the bucket first. A link that did it the other way round could block them, and Postgres would end one of the two with an error.
- **Counting only finished downloads.** Parcel cannot know whether the other side received the file, and someone could stop before the last byte.
- **HTML pages for snippets.** Hosting pages needs an origin for each site.
- **Syntax colors.** They need a parser for untrusted text or a script on the page.

## Consequences

- On a new instance share links are closed, like everything public. See [Share files publicly](../self-hosting/single-node.md#share-files-publicly).
- With a scanner, a new link answers `503` until the file is checked. A large file waits for an administrator.
- Every view asks the server and the database. A popular link has no help from a CDN. The edge in Phase 5 may change that, if it can revoke as fast.
- The limits for passwords are counted in one process. Several servers would each count for themselves until shared limits exist.
- Without `PARCEL_CONTENT_URL`, links are on the address of the app. The page works, and every file is a download.
- A project needs an administrator to close a link of someone who is away.
- Without `shares.read.all`, the list cannot answer how many links open a file. It has only the own ones.
- **Four rules reach beyond share links:** the longest lifetime, passwords, `require_revocable_links` and `share_attached_files`. Passwords do not reach public buckets: someone with `bucket:update` can open a whole bucket of files that Parcel stores, also where share links need a password.
- A password protects one file, not its content. Another share link without a password still opens the same file where the settings allow one, and a member can copy the file under another key.

## Not built

- The pages in the web app are being built
- A preview for PDF files on the page. "Download" is there, and `/raw` opens the PDF in the browser. A preview needs a frame, which the policy of the page forbids today
- Downloads for each day. They belong to analytics in Phase 6, with one way to count for the whole product
- Own domains for links
- An album or a folder behind one link

## Evidence

`backend/internal/httpapi/shareaccess_test.go`: `TestShareLinksBelongToTheirOwner`, `TestKeysReachOnlyWhatTheirOwnerCan`.

`backend/internal/httpapi/sharesettings_test.go`: `TestShareSettings`, `TestSharePolicyHoldsForEveryone`, `TestFilesForMembersNeedAPrivateBucket`, `TestUploadLifetimeComesFromTheClosestLevel`, `TestAttachedFilesNeedAnExplicitPermission`, `TestSignedURLsFollowTheSharingSettings`, `TestSignedURLsCannotAvoidAPassword`, `TestLinkLifetimeStartsAfterTheUpload`. The rules alone are in `backend/internal/shares/settings/settings_test.go`.

`backend/internal/httpapi/shares_test.go`:

- Links: `TestShareLinks`, `TestShareReachIsWhatAVisitorGets`, `TestShareListFilters`, `TestShareIsRevokedAtOnce`, `TestShareExpires`, `TestShareFollowsItsObject`, `TestShareNeedsReadAccess`, `TestClosedFilesAnswerAlike`, `TestLinksDoNotDeadlockWithTheirFile`
- Password: `TestSharePassword`, `TestSharePasswordCannotBeGuessed`, `TestSharePasswordNeedsHTTPS`, `TestPasswordChangeStopsADownloadThatIsStarting`. `signing`: `TestUnlockToken`
- Counting: `TestShareDownloadLimitHoldsUnderConcurrency`, `TestPlaybackCountsOnce`. Checked by hand on 2026-12-27: an MP4 and a WebM file played with three jumps counted once in Chromium, and the WebM file in Firefox. Safari was not tried
- Files that try to run: `TestSharedFilesAreInert`, `TestSharesOnOneOriginAreDownloads`, `TestNamesCannotHideTheirEnding`, `TestNewNamesHaveNoInvisibleCharacters`
- Uploads: `TestShareXUploads`, `TestShareXKeyOnlyAddsFilesToItsBucket`. `shareupload_test.go`: `TestAnUploadWithoutItsLinkIsNotKept`, `TestWithdrawingAnUploadSparesWhatReplacedIt`, `TestAnUploadIsWithdrawnWhenTheClientLeaves`
- Attached buckets, in `backend/internal/httpapi/shareattached_test.go`: `TestShareLinksFollowTheRulesOfTheirBucket`, `TestAnOutageEndsNoShareLink`, `TestDependentsOfABucket`
- Reports: `TestShareLinksCanBeReported`, `TestReportsFollowTheFileNotItsName`

The moderation tests cover every share address: `TestQuarantineBlocksEveryServingPath`, `TestClosedExposureRefusesEveryPublicPath`, `TestHashScannerSharesOnlyCheckedFiles`, `TestAttestationOpensPublicBucketsOnly`, `TestSuspension`. The tenant tests read the route table and include the new routes.
