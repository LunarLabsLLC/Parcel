# Share from ShareX, Flameshot and the command line

Take a screenshot, get a link. This page sets up a key that can only add files to one bucket, and the tools that use it. [ADR 0008](../adr/0008-sharing.md) explains how share links work.

**Before you start**

- Links work only while your instance [shares files publicly](single-node.md#share-files-publicly). A new instance does not, and then refuses an upload that asks for a link with `403 public_exposure_blocked`.
- You need a project, a bucket, and at least the role Developer.
- `curl` and `jq`. The web app can make the key too, under **Sharing**, **Upload tools**. This page uses the API.
- The curl commands on this page were run against a Parcel server on 2026-12-27. **ShareX and Flameshot themselves were not.** The ShareX file follows its [documentation](https://getsharex.com/docs/custom-uploader).

## 1. Create the key

1. Sign in, in `bash`. The password is not shown while you type:

   ```sh
   umask 077
   API=https://parcel.example.com/api/v1
   read -r -p 'Email: ' EMAIL
   read -r -s -p 'Password: ' PASSWORD; echo
   printf '%s' "$PASSWORD" | jq -Rs --arg email "$EMAIL" '{email: $email, password: .}' |
     curl -fsS -c cookies -H 'Content-Type: application/json' --data-binary @- -o /dev/null "$API/auth/login"
   unset PASSWORD
   ```

2. Find the IDs of the organization, the project and the bucket:

   ```sh
   curl -fsS -b cookies "$API/orgs" | jq -r '.data[] | .id + "  " + .name'
   ORG=…
   curl -fsS -b cookies "$API/orgs/$ORG/projects" | jq -r '.data[] | .id + "  " + .name'
   PROJECT=…
   curl -fsS -b cookies "$API/orgs/$ORG/projects/$PROJECT/buckets" | jq -r '.data[] | .id + "  " + .name'
   BUCKET=…
   ```

3. Create the file. `expires_at` is the end of the key, and `null` means never:

   ```sh
   curl -fsS -OJ -b cookies -H 'Content-Type: application/json' \
     -d '{"name": "Laptop", "expires_at": "2027-12-31T00:00:00Z"}' \
     "$API/orgs/$ORG/projects/$PROJECT/buckets/$BUCKET/sharex-config"
   ```

   You get `parcel-<bucket>.sxcu`. **It contains the key, and Parcel cannot show it again.** Keep the file like a password.

4. Sign out, which makes the cookie file useless, and delete it:

   ```sh
   curl -fsS -b cookies -X POST "$API/auth/logout" && rm cookies
   ```

Make one key for each device. If a laptop is lost, revoke its key and the others keep working.

**What the key can do:** add new files to this bucket and get their links. It cannot read, list, replace or delete anything, and it does not work on any other bucket.

### Choose what happens to uploads

Add `upload` to the request in step 3:

```json
{
  "name": "Laptop",
  "expires_at": null,
  "upload": { "visibility": "public", "naming": "random", "folder": "screenshots", "date_pattern": "YYYY-MM", "expires_in_seconds": 604800, "max_downloads": 10 }
}
```

**Leave out what you do not need.** It then follows the [sharing settings](../adr/0008-sharing.md#settings-for-new-links) of the project, also when those change later.

| Field | Values |
| --- | --- |
| `visibility` | `public` creates a share link. `password` does too, and needs a [password](#a-password-for-every-link). `members` stores the file without a link and returns its address in the web app. This needs a private bucket. **If the bucket becomes public later, everyone can open these files too** |
| `naming` | `random` gives the file 12 random characters. `original` keeps the name and refuses a name that exists |
| `folder` | Where the files go in the bucket, such as `screenshots/laptop`. It is not a limit: the key can still add files anywhere in the bucket |
| `date_pattern` | `none`, `YYYY-MM`, `YYYY-MM-DD`, `YYYY/MM` or `YYYY/MM/DD`. A folder with the date in UTC, inside `folder` |
| `expires_in_seconds` | How long each link lives, from 60 to 315360000, or `0` for a permanent link |
| `max_downloads` | From 1. The page then shows no preview, and chats show no picture |

The lifetime is kept with the key on the server. The other choices are in the file. To change those, edit `Parameters` in the file.

### How long links live

**Links end after 30 days**, unless a setting says otherwise. The closest value wins:

1. `expires_in_seconds` in the address of the upload
2. The lifetime of the key
3. The project
4. The organization

None of them can go above the longest lifetime that the organization allows, which is also 30 days at first. An administrator changes it, signed in as in step 1. `0` allows permanent links:

```sh
curl -fsS -b cookies -X PATCH -H 'Content-Type: application/json' \
  -d '{"max_expires_in_seconds": 7776000, "default_expires_in_seconds": 604800}' "$API/orgs/$ORG/share-settings"
```

Change the lifetime of a key without touching the computer it is on. `null` follows the project again:

```sh
curl -fsS -b cookies "$API/orgs/$ORG/api-keys" | jq -r '.data[] | .id + "  " + .name'
KEY=…
curl -fsS -b cookies -X PATCH -H 'Content-Type: application/json' \
  -d '{"share_expires_in_seconds": 86400}' "$API/orgs/$ORG/api-keys/$KEY"
```

**When a link ends, the file stays in the bucket.** Delete it there if you do not need it any more. Links that exist keep their time when a setting changes.

### A password for every link

Add the header `X-Share-Password` to the uploader, next to `Authorization`. Parcel never writes a password into the file. Every link of this uploader then has the same password. This needs HTTPS on the content address.

**A password does not protect a file in a public bucket:** the link asks for it, but the public address of the file opens without it, so use a private bucket.

## 2. ShareX

1. Open the `.sxcu` file on the Windows computer. ShareX offers to add the uploader.
2. In ShareX, choose it under **Destinations** for images, text and files.

ShareX copies the link after each upload. Copied text becomes a text file with its own page.

## 3. Flameshot and other screenshot tools

Flameshot has no setting for your own server, but [`flameshot gui --raw`](https://flameshot.org/docs/advanced/commandline-options) writes the picture to its output, and `curl` can upload it.

1. Move the key and the address out of the `.sxcu` file, so that the key never appears in a command:

   ```sh
   mkdir -p ~/.config/parcel && chmod 700 ~/.config/parcel
   jq -r '"Authorization: " + .Headers.Authorization' parcel-*.sxcu > ~/.config/parcel/header
   jq -r '.RequestURL' parcel-*.sxcu > ~/.config/parcel/url
   chmod 600 ~/.config/parcel/header
   rm parcel-*.sxcu
   ```

2. Save this as `~/.local/bin/parcel-shot`, make it executable with `chmod +x`, and give it a key combination in your desktop:

   ```sh
   #!/bin/sh
   set -e
   shot=$(mktemp)
   trap 'rm -f "$shot"' EXIT
   flameshot gui --raw > "$shot"
   [ -s "$shot" ] || exit 0
   curl -fsS -H "@$HOME/.config/parcel/header" -H 'Accept: text/plain' \
     -F "file=@$shot;filename=screenshot.png;type=image/png" \
     "$(cat "$HOME/.config/parcel/url")" | wl-copy
   ```

`wl-copy` is for Wayland. On X11 use `xclip -selection clipboard`, on macOS `pbcopy`. Any tool that writes a picture to a file or its output works the same way.

## 4. Command line

After step 1 of the Flameshot section:

```sh
parcel_share() {
  curl -fsS -H "@$HOME/.config/parcel/header" -H 'Accept: text/plain' "$@"
}
URL=$(cat ~/.config/parcel/url)
```

| You want | Command |
| --- | --- |
| Share a file | `parcel_share -F 'file=@report.pdf' "$URL"` |
| Keep its name | `parcel_share -F 'file=@report.pdf' "$URL?naming=original"` |
| Sort by month | `parcel_share -F 'file=@shot.png' "$URL?date_pattern=YYYY-MM"` |
| Name it by date and time | `parcel_share -F 'file=@shot.png' "$URL?naming=original&filename=$(date +%F-%H%M%S).png"` |
| Share text from a command | `journalctl -b \| parcel_share --data-binary @- "$URL"` |
| Share the copied text | `wl-paste \| parcel_share --data-binary @- "$URL"` |
| A link for one day and one download | `parcel_share -F 'file=@report.pdf' "$URL?expires_in_seconds=86400&max_downloads=1"` |
| Store it for members only | `parcel_share -F 'file=@report.pdf' "$URL?visibility=members"` |
| Set a password | Put `X-Share-Password: …` in a file and add `-H @that-file` |

- Without `Accept: text/plain` you get JSON with the link and the file.
- Text is always shown as text. HTML and Markdown are never rendered.
- One request can be as large as `PARCEL_MAX_UPLOAD_BYTES`.

Someone without a browser can open a link with a password like this. It works for one hour:

```sh
read -r -s -p 'Password: ' PASSWORD; echo
printf '%s' "$PASSWORD" | curl -c jar --data-urlencode 'password@-' https://files.example.com/s/…
curl -b jar -OJ https://files.example.com/s/…/download
```

## Take something back

- **A link:** `DELETE /api/v1/orgs/{org}/projects/{project}/shares/{share_id}`. It stops with the next request. `POST …/restore` brings it back within 10 minutes.
- Anyone can take back their own links. An administrator can take back every link, and only an administrator can then bring it back.
- **A key:** revoke it in the web app under API credentials. Links that it created keep working.
- A download that has started is not stopped, and nobody can take back a copy.

## Problems

| You see | Reason |
| --- | --- |
| `401` | The key was revoked, has expired, or was cut off when it was copied |
| `403 public_exposure_blocked` | The instance does not share files publicly. Nothing was stored |
| `403 bucket_key` or `404` | The key works on one bucket only |
| `403 permission_denied` | Your role may not write files or create links |
| `409 bucket_is_public` | Files for members need a private bucket. Nothing was stored |
| `409 share_password_needs_https` | The content address has no HTTPS, so a link cannot have a password |
| `422 share_policy_violation` | The sharing settings do not allow this lifetime, folder, name or visibility, or want a password. Nothing was stored. The answer names the field |
| `412 object_exists` | With `naming=original`, a file with this name exists. Nothing was replaced |
| `413` | The file is larger than one request may be |
| The link answers `503 awaiting_scan` | The file is still being checked. Try again in a few seconds. Files above the scan limit wait for an administrator |
| The link answers `410` | It has expired, was used up or was revoked. The answer says which |
| Chats show no preview | The link has a password, or previews are turned off. With a download limit they show the name only |
