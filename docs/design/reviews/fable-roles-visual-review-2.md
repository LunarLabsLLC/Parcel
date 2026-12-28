# Roles, teams and service accounts, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 28 Dec 2026. For GitHub issue #25, roles, teams and service accounts. Against `docs/design/DESIGN.md` 0.25: sections 15.31 to 15.35 and the capture list of 17.1. Re-check of [review 1](fable-roles-visual-review-1.md).

Reviewed: branch `feat/roles-web` at `796e348`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`. Backend `bedb607` and `main` at `060eb5e` (0.25) are both in its history. The captures are in that worktree, in `docs/design/reviews/screens/phase2-roles-review-2/`, taken between 16:33 and 16:44 on 28 Dec 2026 in one run. The web branch did not move while I worked. The backend branch did: it was at `be19a8b` when I finished, five commits after `bedb607`, with more edits to its documents not yet committed. They add the second security review, fix its two findings and change the contract in descriptions alone (N51). No capture is from that backend.

New findings are numbered from N40, so that no number of review 1 is used twice.

## Verdict

**CHANGES.**

It is close. Every must-fix finding of review 1 is closed, and so are its should-fix findings, its nits and its capture findings, with one follow-up at 1440 (N43). All states of 0.24 and 0.25 are captured and read word for word as the brief has them. The three items owed from two-step review 2 are closed. Members and Access show no regression.

Two new things stop the approval. Both are small in the code:

- The dialog that enables an account says of every key "Expires Just now". That is false, and it stands in the one dialog where a person decides whether a leaked key may come back.
- The Activity tab of a service account cannot be read on a phone.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 2 | N40, N41 |
| Should fix | 4 | N42 to N45 |
| Nits | 2 | N46, N47 |
| Captures to retake | 3 | N48 to N50 |
| Notes | 3 | N51 to N53 |

**What a later approval will cover.** The interface against 0.25, from the captures and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**What the next round needs.** Not a full run. The fixes of N40 to N44 and the captures listed under N48 and N49, at 1440, 768 and 390 in light and dark, and the Activity tab at 320 as well. I will check those files and the diff, and nothing else has to be captured again.

**What this review does not cover.** The server and the contract, which I read only where a sentence on screen depends on them. Keyboard order and focus, which a still cannot show. Dark at tablet widths, which I did not open (see below).

## What was reviewed

1,314 files. 145 states, each at 1440, 1024, 768 and 390 in light and dark, which is 1,160. 33 of them also at 320 and at 200 % zoom (720 by 450) in both themes, which is 132. 11 lists also at compact density at 1440 in both themes, which is 22. All are captures of the window.

| Pass | Files | How |
| --- | --- | --- |
| Phone, light | All 145 states at 390 | Full size, eight to a sheet |
| Desktop, light | All 145 states at 1440 | Sheets at 54 %, with full-size crops of the keys table, the accounts list and two team pages |
| Phone, dark | 144 states at 390. `team-two-leads` was not opened at this width in dark | Sheets at 50 % |
| Tablet, light | 62 states at 768, 32 states at 1024 | Sheets at 50 % |
| Desktop, dark | 24 states at 1440 | Sheets at 50 % |
| 320 | All 33 states that have the width, light | Full size |
| 200 % zoom | All 33 states that have it, light | Sheets at 66 % |
| Compact | All 11 lists, light | Sheet at 50 % |
| Single files | `account-secret-leave` at 390, 768 and 1440 light and at 1440 dark, `account-activity` at 390, 320 and zoom, `team-leave` at 768, `account-secret-s3` at zoom, and crops of `account-enable`, `team-remove-access`, `role-delete-in-use`, `personal-rotate-day` and `account-rotate-api` | Full size |
| Regression | `members-1440-light.png` of the two-step folder and `project-credentials-1440-light.png` of review 1's folder, beside the new files | Side by side at 1440 |
| Source | `web/src/organization/` (roles, teams, accounts, grants), `web/src/access/Scopes.tsx` and `Keys.tsx`, `web/src/activity/Events.tsx` and `Activity.module.css`, `web/src/api/Feedback.tsx`, `web/src/account/security/Passkeys.tsx`, `packages/ui/src/format/index.tsx`, `packages/ui/src/layout/Layers.module.css`, `web/tests/organization/` and `web/tests/sharing/captures/capture.mjs` | Read at `796e348`, the parts a finding needed |
| Other reviews | `docs/design/reviews/opus-roles-review-2.md` at `974bea8` on the backend branch | Verdict, S5 and S6 |

**Not opened.** Dark at 768, 1024, 320, zoom and compact. 83 states at 768 light and 113 states at 1024 light. 121 states at 1440 dark. What I say about dark rests on the phone pass and on 24 desktop files. Dark showed nothing that light did not.

## Review 1, finding by finding

| # | Finding of review 1 | Result |
| --- | --- | --- |
| N1 | A dialog from the member inspector is behind it | Closed. `member-give` and `member-remove` stand on top at 320, 390, 768, 1024 and at zoom |
| N2 | A box the person may not tick looks like one they may | Closed. `role-box-disabled`, `role-box-five`, `role-copy-admin`: lighter border and label, and the sentence counts 24 or names five |
| N3 | A refusal prints a field name, and the sentence stands twice | Closed. `account-s3-refused` and `account-expiry-refused`: once, in words, beside the field, in view |
| N4 | A screen reader cannot tell what is held | Closed, from the source. A mark of a built-in role carries "Projects, Read, held" or "not held" as hidden text (`roles/Permissions.tsx:126`). A box is named "Objects, Read" and never by its scope (`Permissions.tsx:132`, `access/Scopes.tsx:82`). A locked box is described by the sentence under the list, and a "not now" box by its line and its mark. The capture run finds the boxes by these names |
| N5 | Disabling promises that it can be enabled again | Closed. `account-disable` has the text of 0.24, the keys with "Last used never", and no trash icon |
| N6 | Marks drawn as status labels | Closed. "You", "Lead", "You lead", "Built-in" and "Custom" are plain tags |
| N7 | The help of a select is inside its list | Closed. It stands under Kind, Bucket, Key expires and Role |
| N8 | The role select | Closed. The description stands once, the select keeps its width, and a role the person may not give is disabled with its reason |
| N9 | A trash icon on acts that delete nothing | Closed |
| N10 | The page of a disabled account | Closed. Neutral callout with "Enable", "Create key" disabled |
| N11 | Enable, delete and revoke leave out sentences | Closed for the sentences. The list in the enable dialog is N40 |
| N12 | Removing a member does not point to service accounts | Closed, with the link |
| N13 | Fragments and counts of zero | Closed |
| N14 | The page of Project Member | Closed |
| N15 | A team's page | Closed. "112 members · led by Jon Abel and Cam Hay · access to 1 project · created 28 Dec 2026", the leads first, counts on both tabs |
| N16 | Empty states of a team | Closed |
| N17 | "Add members" | Closed. "Add 3 members", the line about their next request, and "invited first" with its link |
| N18 | Marks of expiring keys in the list | Closed. The list has neither the label nor the checkbox, and the notices carry it |
| N19 | The keys of an account | Closed at 768 and 1024: the Key column is there, the tag stands under the name, "Limited to" wraps. At 1440 the widths are N43 |
| N20 | The key forms leave out four sentences | Closed. The sentence about listing with a prefix is in the source with one condition more than the brief has (see DESIGN.md), and no capture shows it (N49) |
| N21 | Five states without words | Closed, all five |
| N22 | "No project is open to you" | Closed. Neutral tile, and "Ask an organization owner for access to a project." for a person who cannot read the owners' names. The lead accepted this fallback and so do I |
| N23 | The permission list of a role | Closed. Share links stand in three rows. A permission the page does not know gets a group of its own (`Permissions.tsx:101`), from the source |
| N24 | The inspector of a member | Closed. The removal is in the menu (`grants/MemberAccess.tsx:109`) |
| N25 | "Who has access" in a project | Closed. "Keys 1", "Who has access 3", "Team · 1 member", and the line about organization roles |
| N26 to N30 | Nits | Closed, all five |
| N31 | Listed states that were missing | Closed. Members alone at 390 and 768, the person's "Create API key", the rows with an old secret, and the three owed items below |
| N32 | Captures that did not show their state | Closed. The refusals are in view |
| N33 | Variants | Closed. Loading, empty, error, offline, denied and a filter for Roles, Teams and Service accounts. 320 and 200 % zoom for 33 states. Compact for 11 lists |
| N34 | Fixtures | Closed. One run, invented names. Three small remarks are in N50 |

## The states of 0.24 and 0.25

All are captured, and all read as the brief has them.

- **0.24.** `role-box-five` and `role-box-disabled`. `roles-filter` and `roles-filter-empty` with "No roles match." `account-key-create` with "ci-release has 5 of these scopes now. The others are marked "not now" and do nothing until it gets them.", and `account-all-scopes` without the line and without marks. `account-key-life` with "A key for a day gets no notice before it expires. A key for a week gets one, 3 days before. Acme allows at most 120 days." `account-old-secrets` and `personal-old-secret` with "The old secret works until …". The callout in `account-rotate-again`, `account-s3-rotate-again` and `account-notice-again`. The dialogs that revoke, disable, enable and delete, with their sentences about signed URLs. `closed-link-stopped`: "This link no longer works" and "Ask whoever sent it for a new one." The count in the sidebar: 3 in `account-notices` with "2 loaded" and "Load more", then 1, then none after "Mark as seen".
- **0.25.** `account-rotate-now`: "The old key stops working at once, and so does every URL that was signed with it." `account-rotate-api` and `account-rotate-s3` with the time. `personal-rotate-again` and `personal-rotate-day`. The callout ends "… Rotating now ends it at once, with every URL that was signed with it." `role-hidden-holder` without "Nobody has it.", with "Nothing was changed.", "You cannot see who has it. An owner of Acme can." and "Close" alone.

## The three items owed from two-step review 2

1. **Leaving a sheet that holds a secret.** Closed. `codes-leave`: "Leave without storing these recovery codes?" and "They cannot be shown again." `account-secret-leave`: "Leave without storing this key?" and "It cannot be shown again." Both are dialogs of the kit with "Cancel" and "Leave". The capture of the second has a flaw of its own (N48).
2. **Passkeys that do not work here.** Closed. `passkeys-member` has the callout alone: "Passkeys do not work on localhost:4314 at the moment. Only its operator can change that." `passkeys-admin` has the server's sentence under it in caption. The source shows it to an administrator of the instance alone (`Passkeys.tsx:49`), as section 15.31 asks.
3. **The reason of a provider's row.** Closed. `provider-reason`: "This is your only way to sign in. Add a password first." stands under the whole row at 1440, 1024 and 768.

## Must fix

### N40. Enabling an account says that every key expires "Just now"

`account-enable`, `account-enable-refused`, every width, light and dark.

The dialog lists the keys that work again. Beside each it reads "Expires Just now". The same keys expire on 28 Mar 2027 in the table behind the dialog. A person who reads the dialog thinks the keys are as good as gone, and enables the account without revoking the one that leaked. That is the mistake this dialog exists to prevent.

The source shows that it is always wrong, not only in this fixture. `AccountAction.tsx:86` gives the expiry to the kit's `Time`. `Time` counts the seconds since a moment and never goes below zero (`packages/ui/src/format/index.tsx:34`), so every moment in the future reads "Just now". A key in this list always expires in the future, because the list holds only keys that are neither revoked nor expired.

This is the only place in these pages where `Time` gets a future moment without `day` or `absolute`.

**Fix:** the date, as the keys table has it: "Expires 28 Mar 2027". The brief has "expires in 41 d"; I accept the date and change the brief (see DESIGN.md). Capture `account-enable` again.

### N41. The Activity tab of a service account cannot be read on a phone

`account-activity` at 390 and 320, light and dark. It is right at 720 (zoom), 768, 1024 and 1440.

At 390 the time is gone, the avatar of the actor is cut at the left edge, and the name of the object stands at the right edge with one character to a line: ".", "2", ".", "1", ".", "z", "i", "p". At 320 the actor's name is cut at the left ("i-release") and the object is not there.

The source shows why. The row of an event has a grid for wide lists, and a second layout for narrow ones that is tied to a container named `audit` (`web/src/activity/Activity.module.css:56` and `:82`). Two classes in that file are this container. The account's tab draws its rows in a plain `div` (`organization/accounts/Activity.tsx:24`), so the narrow layout is never used there.

**Fix:** the tab uses the list of section 15.16 as the project's Activity does, with its narrow layout. Capture `account-activity` again at 390 and 320.

## Should fix

### N42. Five states stand outside the page's padding

All widths, light and dark.

- `account-deleted` and `team-deleted`: "Resource unavailable", its sentence and its button touch the left edge of the content area. `role-deleted` has the padding. The source differs in one wrapper: `roles/Roles.tsx:62` puts the state in the page's content block, `accounts/Accounts.tsx:99` and `teams/Teams.tsx:59` do not.
- `account-none-working`: the callout "No key of ci-release works. Whatever used it has stopped." runs from edge to edge with no margin. The callout of a disabled account, one state over, has its margin (`Accounts.tsx:137`). This one is drawn inside the table's block (`accounts/Keys.tsx:84`).
- `team-stopped`: the callout "You no longer lead this team." with "Nothing was changed." runs from edge to edge in the same way.
- `team-member-gone`: "Jon Abel is no longer a member of Acme." is small red text at the left edge, with no callout, no icon and no padding (`teams/People.tsx:91`). It is a refusal like the one in `team-stopped` and should look like it.

**Fix:** all five inside the page's padding, and the fifth as a callout.

### N43. The keys of an account at 1440

`account-keys`, `account-old-secrets`, `account-ten-keys`, at 1440 in comfortable and compact density. Follow-up of N19.

The seven columns have the same width, and about 170 px stay empty before the menu. So:

- The access key ID breaks before its last character: "PCLZOVOB5GRAHKLJ52E" and "5" under it. It is the value a person compares with a leaked one, and it should stand on one line at this width.
- "Limited to" breaks "release-" and "artifacts/builds/".
- "The old secret works until 29 Dec 2026, 21:40 UTC." takes three lines under the name.

**Fix:** Name and Key get the room they need at 1440, from the columns with a date or a status, which need little.

### N44. "Limited to" prints an ID for a place the reader cannot reach

No capture. From the source, `organization/accounts/Keys.tsx:35` to `:41`.

The column looks the bucket or the project up in the lists the reader may see. When it is not there, the row prints the ID. This happens to a person who manages service accounts and has no permission in that project. Rule 12 of section 15.33 says that what a person cannot see is not there, and an ID tells the reader nothing.

The second security review has the same case from the server's side (S6 of `opus-roles-review-2.md`), and the backend has decided it at `af759ab`: such a key stays in the list. ADR 0010 now says that `api_key:read` shows the ID of the project and the bucket and the prefix of every key, "also in projects that the reader cannot open", because whoever looks after keys has to see all of them. The server sends no name for such a place.

**Fix:** the cell says so in words and never prints an ID. For a key that is limited to a project: "A project you cannot open". For an S3 key: "A bucket you cannot open", and its prefix after it as the other rows have it. I put both into 0.26. One capture of such a row.

### N45. A stopped key says that its old secret works

`account-disabled`, every width.

Both rows read "The old secret works until 29 Dec 2026, 21:40 UTC." beside the status "Stopped". Nothing of a disabled account works, the old secret included.

The build follows the brief here: 0.24 says the row shows the sentence while the field is set. The brief is wrong, and I change it in 0.26 (see DESIGN.md). After that: a key that is stopped, revoked or expired shows no such sentence.

## Nits

### N46. Words

- `team-remove-access`: the title names the project by its slug, `Remove Platform's access to "web-assets"?`, and the sentence under it by its name, "Web assets". The name in both.
- `role-delete-in-use`: "1 service account has it. Give them another role first." For one service account: "Give it another role first."
- A person's key asks `Rotate key "Desktop uploads"?` with the button "Rotate key". A service account's key asks `Rotate API key "nightly"?` with "Rotate". One form for both: the title with the kind, and the button "Rotate key".

### N47. Layout

- `accounts` at 1440: the description under the name is cut ("Publish signed rele…") beside free space. The teams list wraps it now (N29); the same here.
- `teams-lead` at 1440: the tag "You lead" stands about 130 px to the right of the name. It belongs beside it.
- `member-sources`: the heading "Platform" stands twice, once for each project. One heading with both projects under it.
- `roles` at 320: "Project Me…" and "External rev…" are cut while the description under them wraps to three lines. The name should wrap first.
- `personal-old-secret` at 1024: the name is cut ("Desktop uplo…") above a sentence of four lines.

## Captures to retake

### N48. The mask of the capture run lies over the leave dialog

`account-secret-leave` at 768 and 1440, light and dark.

A bar crosses the title "Leave without storing this key?". It is not in the product: the sheet shows dots until "Show" is pressed. The capture run paints a mask over the secret for every state whose name starts with `account-secret-` (`web/tests/sharing/captures/capture.mjs:245`), and the mask is painted over the dialog too. `codes-leave` hides its codes with a style rule and is clean. The same rule for this state.

### N49. States that no file shows

- The summary of an S3 key with a prefix and "List objects" ticked: "A tool has to list with this prefix, or a longer one." `account-s3-create` has "Read objects" alone.
- `Leave "Platform"?` with the brief's sentence, "You lose the access it gave you in 1 project, and you stop leading it." `team-leave` reads "You stop leading this team." while the line above says "access to 1 project". The source has both sentences (`teams/People.tsx:136` to `:143`). In the capture the team's own count says no project and the list of its projects has one. The page takes "access to 1 project" from the list and the dialog takes it from the count (`teams/Teams.tsx:81`); one source for both would keep them together.
- `account-enable` after N40, `account-activity` at 390 and 320 after N41, the five states of N42, `account-keys` at 1440 after N43, a row of N44, and `account-disabled` after N45.

### N50. Fixtures

- `accounts-denied`, `roles-denied` and `teams-denied` are made on the owner's session. So the page says "Ask Mira Okafor for `member:read` access." to Mira Okafor, with the full sidebar. A session without the permission would show the state as a person meets it.
- `account-ten-keys`: nine rows are copies of one key, so nine API keys show the same prefix.
- `role-hidden-holder` uses the sentence "This role is in use." The server's sentence is longer: "Members, invitations, service accounts or project access still use this role. Give them another one first." The capture should show the real one, because it stands right above "You cannot see who has it."

## Notes

### N51. The backend branch after the captures

`feat/roles-teams-service-accounts` moved three times while I worked, and stood at `be19a8b` at the end. I read the diffs and not the code around them.

- `974bea8` adds `docs/design/reviews/opus-roles-review-2.md`. I read its verdict and its two findings and nothing else of it. It says GO with no must-fix, and two should-fix items: S5, deleting a service account can still fail with `500`, and S6, the lists of keys name places the caller cannot reach.
- `98eed25` changes the order of locks when an account is deleted, which is the fix that S5 asks for. Nothing on screen changes.
- `af759ab` decides S6 by writing it down, in ADR 0010, the threat model and the contract. It meets the interface in N44.
- `2062ad4`: an upload through a signed URL is in the audit log by "Signed URL", and its details now name the key that made the URL, with its name and its public start. The brief does not have this yet (see DESIGN.md).
- `be19a8b`: "Last used" of a key also counts the use of a URL that the key signed.

The contract changed in descriptions alone, so the web branch on `bedb607` reads the same shapes, and the captures stay valid for what they show.

### N52. Seen on the way, older than this branch or outside it

- Leaving the role editor with unsaved changes still asks with the browser's own dialog (`roles/Roles.tsx:224`), as Sharing settings and the policy page do. Review 1 noted it. The sheets that hold a secret no longer do.
- The destructive button is orange in dark. Review 1 noted it (N38).
- `account-secret-s3` at 200 % zoom: the box "I have stored the secret." is below the fold, under the bar with "Done". The style of the dialog lets its content scroll and keeps the buttons in view (`packages/ui/src/layout/Layers.module.css`), so the box can be reached. A still cannot show that.

### N53. Accepted as built

- The fallback of N22, as above.
- "Give access" from the member inspector does not name the member in the dialog. Section 15.34 does not ask for it, and the inspector behind it carries the name at 1024 and wider. On a phone the dialog covers the inspector. I leave it.
- The first line of the enable dialog, "These keys work again at once, including any that leaked.", says more than the brief's line and is better.

## Regression sweep of Members and Access

**Members.** `members-1440-light.png` of the two-step folder beside `members` of this run, and `members` at 1024, 768, 390, 320, zoom and compact.

- The table is the same: Person, Role, Two-step sign-in, Joined, with the checkbox "Without two-step sign-in" above it.
- New, as in review 1: the tag "You", names that open the inspector, and Teams, Roles and Service accounts in the sidebar.
- Members alone at 390 and 768 is captured now and holds: one row to a person, with role and two-step state under the name.
- The security page keeps "Members without two-step sign-in" above the new "Keys of service accounts" (`key-lifetime`).

**Access.** `project-credentials-1440-light.png` of review 1's folder beside the same state of this run, and the state at 1024, 768, 390, 320, zoom and compact. Review 1 compared that file with `keys-1440-light.png` of `main`.

- The same columns: Name, Prefix, Scopes, Limited to, Last used, Expires, Status.
- Changed on purpose (N25): the tabs read "Keys 1" and "Who has access 3", where they read "API credentials" and "Who has access".
- The person's "Create API key" is captured now (`project-key-create`) and is the form it was: Key name, Limit access to, Key expires, the four groups, and "This key can never exceed your own permissions."
- A person's key with an old secret shows the sentence under its name (`personal-old-secret`), new in 0.24.

**Result.** No regression.

## What holds

- **Roles.** The boxes a person may not tick, in light and dark. The count or the five names under the list. The filter with its empty state. The conflict with "Current role · Release bot · Publish verified releases". A refused deletion that keeps "Close" alone.
- **Teams.** The facts line with the leads. The leads first in a team of 112. "Step down as lead" as a plain dialog. The lead's menu with "Edit details" alone. "Add 3 members" with the invited-first line.
- **Why someone has access.** Dialogs on top of the inspector at every width. The sources with "Given directly" and "Load more". "Developer and Viewer together." with links. The last owner with both sentences.
- **Service accounts.** The key forms with help under each field, "not now" marks, and the refusal beside its field. The rotate dialog with the time in a sentence and the callout for a second rotation. The notices with "Mark as seen". The disable dialog, which no longer promises what it cannot keep.
- **Signed URLs.** Every dialog that ends a key or a secret says that its URLs end with it, and the closed page tells a stranger what to do.
- **Everywhere.** 320 and 200 % zoom hold for every state but one (N41). Compact density for 11 lists. Loading, empty, error, offline and denied for the three lists. Dark grounds in the theme's plum, not black. No capture shows a working secret.

## DESIGN.md

Seven things are mine to change, in 0.26. None of them blocks the fixes above.

1. **The enable dialog (N40).** The list reads "Expires 28 Mar 2027", a date, in place of "expires in 41 d". The first line takes the build's words.
2. **The old-secret sentence (N45).** A row shows it only for a key that works. A key that is stopped, revoked or expired shows none.
3. **The prefix sentence (N20).** "A tool has to list with this prefix, or a longer one." stands only when the key may list. The build has it so, and it is right: without "List objects" the sentence is about nothing.
4. **Leaving a team that has no project.** The brief has one sentence, for a team with projects. The build adds "You stop leading this team." and "You will no longer be a member of this team." I take both.
5. **"Limited to" for a place the reader cannot reach (N44).** "A project you cannot open" and "A bucket you cannot open". Rule 12 gets the two exceptions that ADR 0010 now has, for `api_key:read` and `audit:read`.
6. **The key behind a signed upload (N51).** The details of such an event in Activity name the key that made the URL.
7. **"Last used" (N51).** The use of a URL that a key signed counts as use of the key. The revoke and disable dialogs read "Last used never" as a reason to feel safe, so the brief has to say what the word covers.

## Summary

CHANGES, with a short list. Review 1 is closed: N1 to N34, with one follow-up at 1440. The states of 0.24 and 0.25 and the three owed items are right. Members and Access show no regression.

Two must-fix findings: the enable dialog says every key expires "Just now" (N40), and the Activity tab of a service account cannot be read at 390 and 320 (N41). Four should-fix findings: five states outside the page's padding (N42), the keys table at 1440 (N43), a raw ID in "Limited to" (N44), and the old-secret sentence on a stopped key, which is the brief's fault (N45).

Next: fix N40 to N44, capture the states of N48 and N49, and send those files. I write 0.26 in the meantime.

## Delta 1

28 Dec 2026. A check of the fixes for this review and of DESIGN.md 0.26, from new captures and from the source.

### Verdict

**APPROVED, on one condition: N54 is fixed before the branch merges.**

Every finding of this review that asked for a change is closed in the captures: N40 to N49 and the nits. Every item of 0.26 is built as written. The regression sweep found nothing.

N54 is new and comes from reading the source. No capture shows it. A key that reads "Unused" says nothing about an old secret that still works. The fault is the brief's: 0.26 names two statuses of a working key and forgot the third. The fix is one condition. I ask for no new captures for it, and I check it by reading the change.

This is the design review only. It does not stand for a review by Astra or by Opus. Astra's browser and axe checks were still running when I read the captures, and this delta does not cover their result.

### What was reviewed

- **Captures.** 556 files, 57 states, in `docs/design/reviews/screens/phase2-roles-review-3/` of the web worktree, taken on 28 Dec 2026 between 17:25 and 17:37 from one production build. The folder is ignored by git, so the files on disk are what I read. They did not change while I worked.
- **Source.** `feat/roles-web` at `e65db57`, on `e4f0051`, on backend `6f8c525`. I read the change while it was staged. The commit holds the same 22 files with the same line counts, and the lines of N54 are the same in it.
- **Opened at full size or at half size.** All 57 states at 390 light and at 1440 light. The 12 changed states at 768 light, at 390 dark and at 1440 dark. 8 changed states at 1024 light. All 19 states that have files at 320 and at 200 % zoom, in light. Three compact files in part.
- **Not opened.** The other files in dark, at 768 and at 1024, and the dark files at 320 and at zoom. The pixel comparison below covers them for regression where review 2 has the same file.
- **Six states are new in this run:** `account-hidden`, `account-activity-key`, `activity-signed-upload`, `personal-stopped`, `team-leave-empty-lead` and `team-leave-empty-member`.
- **Not in this run:** `accounts-denied`, `roles-denied`, `teams-denied` and `role-hidden-holder` (N50).

### The findings of this review

| Finding | Result | What shows it |
| --- | --- | --- |
| N40. Enable dialog, "Expires Just now" | Closed | `account-enable` and `account-enable-refused` read "These keys work again at once, including any that leaked." and "Expires 28 Mar 2027" for each key. `AccountAction.tsx:86` now asks for the date. No other place gives a time in the future to the relative form: I searched every use of `Time` |
| N41. Activity tab on a phone | Closed | `account-activity` at 390 and at 320: time, actor, action and object can be read, in rows of two lines. At 320 a long object name is cut in the middle, which is right. The run now fails when the row is wider than the page |
| N42. Five states outside the padding | Closed | `account-deleted`, `team-deleted`, `account-none-working`, `team-stopped` and `team-member-gone`, at 390, 768 and 1440. `team-member-gone` is a callout with its icon now |
| N43. Keys table at 1440 | Closed | `account-keys`, `account-old-secrets` and `account-ten-keys`: the access key ID, "release-artifacts · builds/" and the old-secret sentence stand on one line each. The run now fails when the ID breaks |
| N44. An ID in "Limited to" | Closed | `account-hidden`: "A bucket you cannot open · builds/" and "A project you cannot open", in the secondary colour, the prefix as code. In the source no path prints an ID: the cell reads "Loading…" while the lists load and "Unavailable" when they fail, and the bucket hint leaves the name out |
| N45. A stopped key says its old secret works | Closed for "Stopped", "Revoked" and "Expired" | `account-disabled`, `account-none-working` and `personal-stopped` show no sentence. `account-old-secrets` and `personal-old-secret` keep it. See N54 for the status the brief forgot |
| N46. Words | Closed | `Remove Platform's access to "Web assets"?`. "1 service account has it. Give it another role first." The rotate dialogs name the kind for a person and for an account, and the button reads "Rotate key" in both |
| N47. Layout | Closed | The description in `accounts` wraps and is whole. "You lead" stands beside the name. `member-sources` has the team's name once. Role names are whole at 320. The key's name in `personal-old-secret` is whole at 1024 |
| N48. The mask over the leave dialog | Closed | `account-secret-leave`: the dialog is free at 390, 768 and 1440. The run hides the secret behind it instead of masking it, and no secret can be read in the files |
| N49. States that no file showed | Closed | `account-s3-create` with "List objects" ticked shows the prefix sentence, and the run checks that it is absent before the tick. `team-leave`: the facts line and the dialog both say 1 project. The states after the fixes are all there |
| N50. Fixtures | b closed, a and c open | `account-ten-keys` has a different prefix in each row. The three denied states and `role-hidden-holder` are not in this run, and the fixture of `role-hidden-holder` still answers "This role is in use." in place of the server's sentence. Fixtures only. They do not block |

N51 went into 0.26. N52 is as it was: `window.confirm` is still in `roles/Roles.tsx:230`, and the danger button and the danger callout are orange in dark (`account-secret-leave`, `team-leave-empty-lead`, `team-member-gone`). Both are older than this branch and outside this round.

### DESIGN.md 0.26, item by item

1. **Enable dialog.** Built. Sentence and dates as in N40.
2. **The old-secret sentence only for a key that works.** Built as written, and the words were wrong. See N54.
3. **The prefix sentence.** Built. "S3 tools can read objects, list objects in release-artifacts under builds/. A tool has to list with this prefix, or a longer one." It is absent until "List objects" is ticked.
4. **Leaving a team with no project.** Built. `team-leave-empty-lead`: "You stop leading this team." `team-leave-empty-member`: "You will no longer be a member of this team." The facts line and the tab take the number from `project_count` (`teams/Teams.tsx:77` and `:93`), so they agree with the dialog.
5. **"Limited to" for a place the reader cannot open.** Built, as in N44. No link, no ID.
6. **Activity.** Built. `activity-signed-upload`: the row has the link icon, "Signed URL", "Uploaded object" and "builds/receipt.txt". The details have "Key" with "Release uploads", "Key prefix" and "Key ID", as text. The row "Created signed URL" names the key and the file. No download is in the list. `account-activity-key`: an event of a service account has "Key" and "Key ID".
7. **"Last used" counts the use of a signed URL.** Nothing new to draw. The pages print the server's `last_used_at` and add nothing. No capture shows a key after one of its URLs was used, so I can say no more than that from the files.

### N54. A key that reads "Unused" says nothing about its old secret

New. Should fix before the merge. The brief's fault.

- **What happens.** `PreviousSecret` draws nothing unless the status is "Active" or "Expiring" (`web/src/access/Keys.tsx:29-30`). A key that was not used for 90 days reads "Unused", and it works. A rotation changes the secret and the expiry and nothing else (`backend/internal/apikeys/apikeys.go:315`, for a person's API key and for a service account's), so the key still reads "Unused" after it. Its old secret works for the time that was chosen. For a key of a service account that is one day unless the person chooses something else.
- **Three places go silent.** The row of the key. The result of the rotation. And the callout of the rotate dialog: "A secret from the last rotation still works, until … Rotating now ends it at once, with every URL that was signed with it."
- **Why it matters.** A key that nobody used for months is the one a careful person rotates because it may have leaked. That is the moment the sentence is for.
- **Whose fault.** 0.26 names the statuses of a key that works as "Active" or "Expiring" (section 15.35). A key that reads "Unused" works too. The build follows the words exactly.
- **Fix.** Draw nothing only for "Revoked" and "Expired". The pages of a service account already leave the sentence out while the account is disabled (`accounts/Keys.tsx:128` and `:210`, `accounts/KeyForm.tsx:277`). I did not read the rotation of an S3 access key in the backend. The page uses the same component for it, so the same fix covers it.
- **Check.** One fixture in `web/tests/organization/states.mjs`: a key that was made 100 days ago, was never used and has an old secret reads "Unused" and shows the sentence. No capture is needed.
- **DESIGN.md.** Section 15.35 needs the right words: the sentence shows while the field is set and the key reads none of "Stopped", "Revoked" and "Expired". The line of 0.26 in section 15.13 is right as it stands. I can write the change as 0.27.

### Small remarks

None of these blocks.

1. `account-hidden` at 1440 and at 1024: the cell breaks after the dot, and "builds/" stands alone on the second line. The dot belongs to the prefix.
2. The details of an event draw the key's name in mono with a copy button, as they draw every value. 0.26 asks for code only for the prefix and the ID. Change it for all plain values together or leave it.
3. `accounts` at 1440: the Name column is narrow, so a short description takes two lines while the row has room.
4. The summary of an S3 key joins two acts with a comma: "S3 tools can read objects, list objects in …". It is older than this round.

### Regression sweep

- 496 files have the same name in the captures of review 2. I compared each pair pixel by pixel. 140 are equal. Ten states are equal in every file: `roles-built-in`, `roles-filter`, `teams`, `team-members`, `team-access`, `team-lead`, `team-step-down`, `project-access`, `account-access` and `account-secret-s3`.
- `roles` differs only at 320, where the names now wrap (N47).
- The other pairs differ by the data of the run, which is new each time (prefixes, IDs and times), and by the fixes above.
- Side by side at 1440 light: `accounts`, `roles`, `teams`, `team-members`, `team-access`, `project-access`, `project-credentials`, `member-projects`, `account-access` and `account-keys`. Nothing moved that should not have.
- Members and Access: `member-projects`, `member-sources`, `project-access`, `project-credentials` and the five `personal-` states read as in review 2, with the fixes.

### Summary

APPROVED, on the condition of N54. N40 to N49 and the nits are closed, the seven items of 0.26 are built, and nothing regressed. N50 a and c stay open as fixture notes.

Next: Astra changes the one condition of N54 and adds the fixture. I read that change and write the corrected sentence into DESIGN.md as 0.27.
