# Roles, teams and service accounts, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 28 Dec 2026. For GitHub issue #25, roles, teams and service accounts. Against `docs/design/DESIGN.md` 0.23: sections 15.32 to 15.35 and the capture list of 17.1, with sections 11.7 and 13 where a finding needs them.

Reviewed: branch `feat/roles-web` at `f5a586c`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, built on backend `95c8f7d`. The captures are in that worktree, in `docs/design/reviews/screens/phase2-roles/`, taken between 15:14 and 15:31 on 28 Dec 2026 in three runs. The web branch did not move while I worked. The backend branch did: it was at `aced973` when I finished, eleven commits later, with more edits not yet committed. Four of those commits change the contract (N36). No capture is from that backend.

## Verdict

**CHANGES.**

The feature is there and most of it follows the brief. All but four of the states that section 17.1 lists for this work are captured, and those four are one contract gap and three items of another screen. The rules that protect people hold where I could see them: nobody is offered Owner or Project Member in a project, a refusal keeps what was typed, the last owner is kept, the person's own row has "Remove access" alone, and a lead sees their teams and nothing else.

Five things stop the approval. Two dialogs cannot be used on a phone or a tablet. A box the person may not tick looks like one they may. A refusal prints the name of a field of the API. A screen reader cannot tell a permission that is held from one that is not. And the dialog that disables an account makes a promise that is false for some people.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 5 | N1 to N5 |
| Should fix | 20 | N6 to N25 |
| Nits | 5 | N26 to N30 |
| Captures to retake | 4 | N31 to N34 |
| Notes | 5 | N35 to N39 |

**What a later approval will cover.** The interface against 0.23, from the captures and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**What this review does not cover.** The server and the contract, which I read only where a sentence on screen depends on them. Loading, error, offline and the page-level permission state of the three new pages, because no capture shows them (N33). Keyboard order and focus, which a still cannot show.

## What was reviewed

778 files. 97 states, each at 1440, 1024, 768 and 390 in light and dark, which is 776. `role-edit` also at 320 in both themes. All are captures of the window, not of the whole page. There is no film, no capture at 200 % zoom and no capture at 1440 by 900.

| Pass | Files | How |
| --- | --- | --- |
| Phone, light | All 97 states at 390 | Full size, eight to a sheet |
| Desktop, light | 96 states at 1440. `team-two-leads` was not opened at this width | Sheets at 54 % |
| Phone, dark | All 97 states at 390 | Sheets at 50 % |
| Tablet, light | 48 states at 768, 16 states at 1024 | Sheets at 50 % |
| Desktop, dark | 18 states at 1440 | Sheets |
| 320 | `role-edit` in both themes | Full size |
| Single files | `member-give` at 1024 light and 768 dark, `member-remove` at 1024 dark, and crops for N1, N2, N3, N6, N8, N9 and N19 | Full size |
| Regression | `members-1440-light.png` of the two-step folder and `keys-1440-light.png` of `main`, beside the new files | Side by side at 1440 |
| Source | `web/src/organization/`, `web/src/access/Scopes.tsx`, the diff of `web/src/access/`, `web/src/shell/Shell.tsx` and `web/src/shell/List.tsx`, `packages/ui/src/controls/Choices.tsx`, `packages/ui/src/layout/Layers.tsx`, `web/tests/organization/` | Read at `f5a586c` |
| Contract | `packages/contracts/openapi.yaml` at `f5a586c`, and its diff from `95c8f7d` to `aced973` in the backend worktree. ADR 0010 for the notices | Read for N15, N18, N36 and N37 |

**Not opened.** The 1024 and 768 files in dark, except the three named above. 49 states at 768 light and 81 states at 1024 light. 79 states at 1440 dark. What I say about dark at tablet widths rests on those three files and on the phone and desktop passes.

## Must fix

### N1. A dialog that opens from the member inspector is behind it

`member-give` and `member-remove`, at 768 and at 390, in light and dark.

At 1024 and 1440 the inspector stands beside the list and the dialog is on top of both. That is right. At 768 the inspector lies over the page, and the dialog opens under it: half of "Give access" is covered, and its buttons are hidden. At 390 the inspector fills the window and the dialog cannot be seen at all. The page is dimmed, nothing seems to happen, and the person cannot give access or remove a member on a phone.

The source shows why. `MemberAccess.tsx` draws "Give access" and the removal dialog inside `<Inspector>`. Below 64 rem the inspector is an overlay (`Layers.tsx:200`).

**Fix:** the dialog stands above the inspector at every width. After the fix, capture both states again at 768 and 390.

### N2. A box the person may not tick looks like one they may

`role-box-disabled`, all widths.

The person has few permissions and opens "QA engineer". Most boxes are disabled. They look exactly like the ones that are not: the same border, the same label colour, the same pointer. The only sign is the sentence at the foot, which lists 24 permissions in one paragraph. The person has to match that paragraph against the boxes by reading.

The kit has no style for a disabled checkbox (`Fields.module.css`, `.check`). The S3 access key form uses the same control for an operation the person lacks.

**Fix:** a disabled box reads as disabled: the border and the label in `text-disabled`, and no pointer. Section 15.33 asks for "a disabled checkbox", and it has to be seen.

### N3. A refused field prints its API name, and the sentence stands twice

`account-s3-refused` and `account-expiry-refused`.

`account-s3-refused` at 1440 shows the server's sentence under "What it can do", as the brief asks. Then the same sentence stands again in a callout above the buttons:

> Check the scopes.
> scopes The account cannot delete objects in this project.
> Nothing was changed.

`account-expiry-refused` at 768 shows "expires at A key must expire within 60 days." in the same place. "scopes" and "expires at" are the names of fields in the request. `refused()` in `Actions.tsx` prints every entry of `errors` as its field name and its detail.

**Fix:** rule 4 of section 15.33: a field that the server refuses shows the server's sentence beside that field, and only there. The callout above the buttons keeps the title and "Nothing was changed." for a refusal that has no field. No field name is printed anywhere.

### N4. A screen reader cannot tell what is held

`role-viewer`, `role-project-member`, `role-read-only`, `account-key-create`.

A role that cannot be changed is drawn as text with `tick` or `minus`, as rule 5 asks. But the icon is hidden from assistive technology (`Icon` renders `aria-hidden`), and the span has no other word. A screen reader hears "Read, Update, Delete, Manage security" for a role that holds one of the four. Rule 5 names what it should hear: "Objects, Write, held" and "Objects, Delete, not held".

In the key form the name of every box for assistive technology is the raw scope, such as `member:manage` (`Scopes.tsx`, `aria-label={scope}`). That is older than this branch. New is that it now replaces the caption "ci-release does not have this now.", so that caption is never heard either.

**Fix:** the read-only form says "held" or "not held" in text for assistive technology. The boxes of the key form are named by their group and label, "Members, Manage", and the caption is their description.

### N5. Disabling an account promises that it can be enabled again

`account-disable`.

The dialog reads: "1 API key and 1 S3 access key stop working at once. You can enable the account again." Enabling needs every permission the account has. A person who has `service_account:manage` and less than the account can disable it and cannot enable it. For that person the second sentence is false, and they learn it after CI has stopped.

The brief has the words: the list of the keys with their last use, then "Nothing is deleted, and share links it made stay open. Enabling it makes these keys work again, except those that were revoked or have expired by then. Enabling needs everything ci-release can do." The button reads "Disable service account". The build has a count in place of the list, and the button reads "Disable" beside a trash icon (N9).

**Fix:** the text of section 15.35, with the list of keys.

## Should fix

### N6. Marks are drawn as status labels with a "minus" icon

`member-sources`, `member-self`, `team-lead`, `team-two-leads`, `teams-lead`, `roles`, and Members.

"You", "Lead", "You lead" and "Built-in" are drawn with `<Status>`, which always carries an icon. For a neutral one that is `minus-circle`, the icon of "Off" and "Disabled". So Members reads "Mira Okafor ⊖ You" in the same row as "⊖ Off", and a team reads "Mira Okafor ⊖ You ⊖ Lead". Section 11.7: these are tags, 20 px high with a border, and no icon.

Three more things in the same places:

- In the inspector, "What they can do in a project" answers with three such labels, "⊖ Developer ⊖ Viewer ⊖ Developer". One role stands twice, and the minus reads as "not held". The brief asks for a sentence with links: "Developer and Viewer together."
- `teams-lead`: "You lead" stands on a third line under the description. It belongs after the name.
- In the roles list "Built-in" has the icon and "Custom" is plain text. Both are tags.

### N7. The help of a select is inside its list

`account-s3-create`, `account-key-life`, `project-give`.

`Choose` in the kit draws its `hint` as the last line of the open list. The pages use it for help that the brief puts under the field. So "One key reaches one bucket. A second bucket gets a second key." is not on the S3 form until the list of buckets is open. "Acme allows at most 120 days." is not under "Key expires". "S3 access is off on this instance." would be seen only by someone who opens "Kind". "You cannot give permissions you do not have." is the last line of the list of roles.

The kit did this before the branch. The branch is the first to put needed help there.

**Fix:** help stands under the field, as it does for a text field.

### N8. The role select shows the description twice and stretches

`account-access`, `member-no-projects`, `member-projects`, `project-give`.

- The chosen role's description stands inside the field, under its name, and again as the hint below the field: "Sees only the projects they are given." twice, one under the other. Inside the field the name is centred and the description is left-aligned. The field shows the name alone, and the description stays under it.
- `account-access` at 1440: the select runs over the whole content width, about 1,240 px, for the two words "Release bot". The form width of section 15.33 applies.
- In the open list, a role that cannot be given has its name in the disabled colour and its description in the full colour. The emphasis is upside down. Both are disabled.
- There is no separator between built-in and custom roles, and no reason on a disabled role. The brief asks for both.

### N9. A trash icon on acts that delete nothing

`account-disable`, `team-step-down`, `team-leave`, `team-remove-access`, `member-remove`.

`Confirm` gives every button that is not primary the danger colour and a trash icon (`List.tsx`). That was right while it confirmed deletions. This branch uses it for "Disable", "Step down", "Leave team", "Remove access" and "Remove from organization". Stepping down as lead is not a deletion and not dangerous: the brief has it as a plain confirmation. Disabling deletes nothing, and the dialog should say so.

**Fix:** the trash icon for "Delete …" alone. "Step down" is a default button.

### N10. The page of a disabled account

`account-disabled`.

- The callout is the blue `info` one. The brief has a neutral callout.
- It reads "Disabled since 28 Dec 2026. Its keys do not work. Enabling it restores the keys that have not expired or been revoked." The brief: "Disabled since 28 Dec 2026. None of its keys works, and no key can be made or rotated."
- It has no "Enable" action. Enabling is two steps away, in the page menu.
- "Create key" is disabled and no capture shows why. The source gives the reason "Enable this account first." The brief has "ci-release is disabled."

### N11. Enable, delete and revoke leave out what the brief says

- `account-enable`: "1 API key and 1 S3 access key work again, including any that leaked." The warning is good. Missing are the list of keys, "Revoke a key first if it should stay stopped." and the count of revoked keys that stay revoked. The button reads "Enable"; the brief has "Enable service account".
- `account-delete`: the title is `Delete "ci-release"?`; the brief has `Delete service account "ci-release"?`. The text is "1 API key and 1 S3 access key are permanently revoked. This cannot be undone." Missing: that share links it made stay and have no owner then, that its events stay in the audit log, and "To stop it and keep it, disable it."
- `account-revoke`: the dialog names the key and not when it was last used. That date is how a person sees that they picked the right key.

### N12. Removing a member does not point to service accounts

`member-remove`.

The dialog says that the person's keys are revoked at once and stay revoked. It does not say what to do about automation that runs on those keys. The brief adds "To keep automation running, make keys for a service account first." with a link. This sentence is the reason service accounts exist. The button reads "Remove from organization"; the brief has "Remove member".

### N13. Sentences that are fragments, and counts of zero

- `role-review`: "1 service account. The new permissions apply on the next request. Keys change with their accounts." The first part is not a sentence. The brief: "2 service accounts get these rights with their next request. Their keys change with them."
- `role-delete-in-use`: "1 service account. Give them another role first." The brief: "2 service accounts have it. Give them another role first." The line that says where to find them, "Members, Teams, Service accounts and the Access page of each project show who has it.", is missing.
- `team-leave`: "You lose the access it gave you in 0 projects, and you stop leading it." With no project the first half goes.
- `team-member-id`: "Each member gets this team's access to 0 projects." The brief shows this line only where the team has access.

### N14. The page of Project Member lacks its line

`role-project-member`.

The page reads "Sees only the projects they are given." and "Built-in roles cannot be changed." The brief's line tells an admin what to do next: "A member with this role sees only the projects they are given. Give access on a project's Access page, or add the member to a team that has it." Without it the role reads as one that gives nothing.

### N15. A team's page: where its lines stand, and who leads it

`team-members`, `team-access`, `team-empty`, `team-two-leads`.

- "Led by …" and "A team only adds access. To keep someone to some projects, give them the role Project Member." are inside the Members tab. On "Project access" and on an empty team they are gone. The brief has the second line "above both tabs, always", and the leads in the facts line.
- The facts line reads "1 member · Created 28 Dec 2026". The brief: "6 members · led by … · access to 2 projects · created …".
- The tabs have no counts.
- The members are read 100 at a time ("100 loaded", "Load more"), and "Led by" is counted from the rows that are loaded (`People.tsx:98`). The contract gives members "in the order they were added". In a team of 112, a lead who was added last is not in the first 100, so the page names one lead where there are two, or none. The capture hides this because its two leads were added first. Section 15.34 reads all members, 500 at most, so that leads stand first and can be named.

### N16. Empty states of a team

- `team-access-empty`: "Platform has no project access." and "Give access to add a role for this project." There is no "this project" on a team's page; the sentence belongs to the project's tab. The brief: "This team has no access yet, so being in it changes nothing."
- `team-empty`: "No members yet" and "Add people from Acme to this team." The brief: "Nobody is in this team yet."
- `teams-empty`: "Give a group of people access to a project together." The brief: "A team gives several members the same access to a project."

The first is wrong. The other two are different words for the same thing, and I would take the brief's.

### N17. "Add members"

`team-add`, `team-member-id`.

- The button reads "Add members" with three people chosen. The brief counts: "Add 3 members".
- The line at the foot, "Someone who is not a member of acme is invited first." with its link, is missing. Without it a person who cannot find a name has no next step.
- For a lead who types one member ID the button still reads "Add members". The brief: "Add member".

### N18. The list marks expiring keys from data that is not complete

`accounts`, `account-notices`, `account-notices-seen`.

The list shows "Expires in 3 d" beside an account's keys and the checkbox "Keys that expire soon". Section 15.35 keeps both out of the list until the server gives the nearest expiry of each account (question 52 h): "Until then the label and the checkbox are absent from the list."

The build fills them from the notices (`Accounts.tsx:227`). Two kinds of key are not there. ADR 0010: "A key that was made for less than 14 or 3 days skips that notice." So a key made for a week has no notice until its last 3 days, and a key made for a day never has one. And notices come in pages, so a notice past the first page is not counted until someone presses "Load more". With the checkbox on, an account whose key ends tomorrow can be filtered out of a list named "Keys that expire soon". A filter that leaves out what it names is worse than none.

**Fix:** take both out, as 0.23 says. They come back with 52 (h).

### N19. The keys of an account

`account-keys`, `account-ten-keys`, `account-disabled`.

- There is no "Key" column. A person's keys have "Prefix"; an account's keys show neither prefix nor access key ID outside the inspector. Someone who holds a leaked token has nothing to match it against. The brief's columns are Name, Kind, Key, Limited to, Last used, Expires, Status.
- At 768 and 1024 the tag "Changes access" runs out of the Name column and over "Kind".
- At 1024 "Limited to" cuts the prefix: "release-artifacts/b…". The prefix is the part that tells two keys apart. It should cut in the middle or wrap.

### N20. The key forms leave out four sentences

`account-key-life`, `account-s3-create`, `account-key-create`.

- The help under "Key expires" about short keys is not in the source. My sentence for it in 0.23 is not exact, and 0.24 corrects it (see DESIGN.md below). The build should take the corrected one.
- The S3 caption reads "Copying needs permission to read the source and write the copy. This key cannot list buckets." The sentence about presigned URLs is missing: 'A presigned URL for a download also needs "Share links, Create" in the role of ci-release.'
- The summary of an S3 key with a prefix has no "A tool has to list with this prefix, or a longer one."
- The callout for a key that changes access ends "… who has access to ci-release's organization." The brief names it: "It can change who has access to acme."
- The four boxes under "What it can do" stand so close that "List objects" and the box of "Read objects" read as one item at 390.
- A lost secret offers "Find the key". The brief and the person's key form have "Find and revoke the key".

### N21. Five states have no words in the build

I searched the source for the sentences of the state tables. These are not there:

| State | Brief | Build |
| --- | --- | --- |
| A team was deleted meanwhile | "This team no longer exists." with a link to Teams | The general state of a missing page |
| An account was deleted meanwhile | "This service account no longer exists." with a link | The same |
| A member left meanwhile | "Jon Abel is no longer a member of acme." | The server's sentence |
| The notices cannot be read | "The keys that expire soon could not be read." with "Try again" | The general inline error |
| The checkbox finds nothing | "No key expires within 14 days." | "No service accounts match." |

Roles has its sentence, "This role no longer exists." The other two pages should match it.

### N22. "No project is open to you"

`project-none`.

The tile is the blue one. The brief has a neutral 56 px tile with `folder-2`. The line reads "Ask an organization owner for access to a project."; the brief names the owners, "Ask Mira Okafor for access to a project.", and the permission state already names them. The button "Choose organization" is not in the brief. It helps a person with two organizations and I would keep it.

### N23. The permission list of a role

`role-edit`, `role-box-disabled`, `role-copy-admin`.

- A permission that the app does not know is not drawn: the groups are a fixed list in `Permissions.tsx`. The brief gives it a fallback group, so that a role made by a newer server shows all it holds. A role editor that hides a permission can save it away, or leave it unseen.
- "Share links" is one row that wraps where the window ends: "Create, Read own, Update own / Revoke own, Read all, Update all / Revoke all, Manage settings" at 390, and another break at 1440. The brief has three lines: Create, then own, then all. That order is what makes "own" and "all" readable.

### N24. The inspector of a member

`member-sources`, `member-no-projects`, `member-self`.

- The name stands twice, as the panel's title and as the first line under it.
- "No project is open to Jon Abel." is plain text. The brief has it as a caution line: a member who can open nothing is a thing to fix.
- "Remove from organization" is a button over the full width at the foot of the panel. The brief has it in the inspector's menu, away from "Give access".
- The block has the address and not "joined …".

### N25. "Who has access" in a project

`project-access`, `project-empty`, `project-credentials`.

- The tabs read "API credentials" and "Who has access", without counts. The brief: "Keys 12" and "Who has access 4".
- There is no filter field.
- "Kind" says "Team" without the number of members. For a team that number is how much the row gives away.
- The line under the table reads "People and service accounts can also reach this project through their organization role." The brief adds what the person needs to know: "They are not in this list."

## Nits

### N26. "Between 1 and 366 days." breaks into two lines

`key-lifetime-invalid`, every width. The message takes the width of the number field, which is narrow. It should run under the whole row.

### N27. Two small differences in words

- `team-remove-access`: the title is `Remove access to "Web assets"?`. The brief names whose: `Remove Platform's access to "web-assets"?`.
- `team-made-lead`: the toast reads `Jon Abel now leads Platform`. The removal toast quotes the team, `Removed Ada Brandt from "Platform"`. Both should.

### N28. The notices

`account-notices`. The heading has no warning icon. The row at 14 days shows a time of day; the brief keeps the time for the last 3 days. At 1440 "Rotate" stands at the far right, about 1,200 px from the key it belongs to. The block scrolls inside itself at 35 % of the window's height (`Accounts.tsx:179`); on a phone that is a small box to scroll in.

### N29. The teams list cuts the description beside free space

`teams` at 390: "Keep the build tools…" is cut although the row has room.

### N30. The role in a conflict runs name and description together

`role-conflict`: "Current role · Release bot Publish verified releases". A separator or a line break between the two.

## Captures to retake

### N31. Listed states that are missing

Every state of the 0.22 and 0.23 lists for Roles, Teams, "Why someone has access" and Organization Security is there. Four listed items are not:

| Listed in 17.1 | State |
| --- | --- |
| The row that names its old secret | Missing. The contract does not store the deadline (N35), so this is allowed for now |
| The leave dialog of the recovery codes sheet and of a key's sheet, with "cannot be shown again" | Not in this folder. For the key's sheet the build asks with the browser's own dialog (N38), which a capture cannot show |
| The callout about passkeys as a member and as an administrator of the instance | Not in this folder |
| The reason of a provider's row under the whole row | Not in this folder |

States of the three state tables that no capture shows. The source has all of them unless N21 says otherwise:

- Roles: loading; the line "No custom roles yet. A custom role gives exactly the permissions you tick."; a failed save; the page without `member:read`; the role deleted meanwhile; offline.
- Teams: loading; a tab that fails; the person stopped being a lead meanwhile; a team that is full; the team deleted meanwhile; a member who left meanwhile; a name that is taken; offline.
- Service accounts: loading; the first use; an account without keys; "No key of ci-release works."; a filter that finds nothing; notices that fail; S3 access off; a name that is taken; the lost secret; the account deleted meanwhile; offline; and the Activity tab, with a service account drawn as a square tile.
- Members and Access: Members alone, without the inspector, at any width; and "Create API key" for a person.

### N32. Captures that do not show their state

| File | What it shows |
| --- | --- |
| `account-expiry-refused`, `account-key-limit`, `account-disabled-meanwhile` at 390 | The middle of the scope list. The refusal is out of view |
| The same three at 1440 | The refusal at the lower edge, cut by the window |
| `account-expiry-refused`, every width | The field "Key expires" is out of view, so N3 cannot be checked for it |
| `member-give`, `member-remove` at 768 and 390 | N1 |
| `key-lifetime-reader` | The two-step part with its button and table. The fixture changes the permissions of `/me` alone, and the server still treats the person as an owner. A real member sees neither |
| `account-s3-revoked` | "Ask Mira Okafor for `member:read` access." on Mira Okafor's own screen, for the same reason |

### N33. Variants

Section 17.1 asks for one capture at 200 % zoom and one at 320 for each template, and for the states of section 13. There is no zoom file. 320 exists for `role-edit` alone: a team's page, an account's page, the key form and the inspector have none. There is no loading, error, offline or page-level permission state for Roles, Teams or Service accounts.

### N34. Fixtures

- `team-two-leads`: 99 members are named "Team member 1" to "Team member 99". Section 17.1 asks for invented names.
- `team-member-id` and `teams-lead`: the facts line says "0 members" over a list with one row.
- The files come from three runs with different fixtures. In `project-give` the roles "QA engineer" and "External reviewer" carry the description "Publish release artifacts"; in `roles` they have their own. One run for the whole folder.
- `account-secret-rotate-s3` has the tooltip "Copy secret" open.

## Notes

### N35. The three gaps in the contract

Astra reported three, and each page uses the fallback that 0.23 gives. I confirm them as notes, not findings.

| Gap | Question | What the page does |
| --- | --- | --- |
| Access is not attributed per permission | 52 (f) | The inspector names the roles that count in a project, not the permissions (N6 is about how it names them) |
| The old secret's deadline is not stored | 52 (h) | The sheet computes "The old secret works until …" from the choice and shows it once. No row names it afterwards |
| No count of unseen notices | 52 (n) | The sidebar counts the unseen notices of the first page and adds a plus sign where there are more: "2+" |

### N36. The backend moved after the captures

The backend was at `aced973` when I finished, and files of the rotation were still being edited. Since `95c8f7d`: security review 1 (`opus-roles-review-1.md`, verdict GO with four findings), its fixes, and four changes to the contract.

- **Hidden projects are left out of every count.** `project_count`, and `holders` and `assigned` of a role, count only what the caller can reach. The contract adds: "deleting the role still answers `409` `role_in_use` because of them." So a person who cannot reach every project can read "Nobody" in the list, open the dialog "Nobody has it. Deleting it cannot be undone.", and get a refusal. The brief has no words for that yet (see DESIGN.md below).
- **A signed URL ends with the key that made it,** and answers `403` `signature_revoked` after the key is revoked or its account is disabled or deleted. The dialogs of N5 and N11 can say so.
- **A second rotation ends the secret of the first at once,** "because a key has at most two". The rotate dialog offers "Keep the old key working" and cannot know that an older secret is still in use, since the deadline is not stored (N35). A person who rotates twice in a week stops a tool without a word of warning.
- **`404` when the project or bucket is gone** while access is given or a key is made. The pages show the server's sentence, which is enough.

Review 2 should be captured on the backend as it stands after these fixes.

### N37. Managing service accounts without reading members

`account-s3-revoked` shows it by accident. A person with `service_account:manage` and without `member:read` gets "Service accounts" in the sidebar with its count, the notices with "Rotate", and under them "Permission required" in place of the list. The contract asks `member:read` for the list, so the page is right. The key form reads the organization's longest life with `member:read` too (`KeyForm.tsx:44`). Without it the form offers "One year" in an organization that allows 120 days, and the rotate dialog says "The new key uses the organization's default lifetime." A question for Opus: should `service_account:manage` read the list and the limit?

### N38. Seen on the way, older than this branch

- Leaving a form with unsaved changes asks with the browser's own dialog (`window.confirm`), in Roles as in Sharing settings, the policy page and a key's sheet on `main`. It is not in the kit's style and cannot be captured.
- The danger button is orange in dark.
- The permission state prints the raw permission, `member:read`. My own sentence for "Give access" does the same (section 15.34).

None of this is a finding against #25.

### N39. Widths

The captures are at 1440, 1024, 768 and 390. Section 17.1 names 834 for the tablet. Earlier reviews accepted the two tablet widths, and so do I. The table in 17.1 should say what is captured.

## Regression sweep of Members and Access

**Members.** I compared `members-1440-light.png` of the two-step folder with the Members page behind the new `member-*` states at 1440 and 1024.

- The table is the same: Person, Role, Two-step sign-in, Joined, with "On", "Off" and "Shut out".
- New: the mark "You" after the person's own name (N6), names that open the inspector, and Teams, Roles and Service accounts in the sidebar.
- The checkbox "Without two-step sign-in" is in the source as before.
- `Members.tsx` gave its table to the new `MemberList.tsx`, which a team's page uses too. A team's list has the same rows without the two columns it does not need.
- Not seen: Members at 390 and 768 without the inspector over it. No file shows it (N31).

**Access.** I compared `keys-1440-light.png` of `main` (27 Dec) with `project-credentials` at 1440.

- The same columns: Name, Prefix, Scopes, Limited to, Last used, Expires, Status. No "Created by" before or after.
- New: the two tabs, and the line "Keys of service accounts are on each account's page." with its link, in place of "Project and organization keys". A personal organization and a person without `member:read` keep the old line (source).
- The Access entry of a project now shows with `project:grant` or `member:read` as well.
- "Create API key" for a person: the boxes moved to `Scopes.tsx`, which the key form of a service account shares. For a person's key the groups, the labels and the layout class are the same in the source. The group "Who has access" and the captions are added for service accounts alone. No file shows the person's form (N31).
- The sheet of a new key gained a variant for service accounts. A person's sheet takes the old path.

**Result.** No regression in what the captures show. Two screens were checked from the source alone, and each should get one capture in the next round.

## What holds

- **Roles.** The list with 33, 31, 17, 5 and 1 permissions, and "Held by" with "Open invitations only" and "Nobody". A built-in role as text with tick and minus. "Started from Admin, without 24 permissions you cannot give." The review with "Added" and "Removed", and "This is your own role. What you remove, you lose too." A conflict that keeps the person's ticks and shows the server's role. A taken name beside the field, the limit of 50 with what was typed kept, and "Parcel got no answer. The role may have been saved."
- **Teams.** The toast `Removed Ada Brandt from "Platform"` with "Undo". A lead's page with "Edit details" alone, no menu on another lead, and "Led by Mira Okafor and 1 other". The words of "Step down as lead". The field "Member ID" for a lead who cannot read members, whose sidebar has Teams and Security and nothing else. "Nobody was added." under a refusal.
- **Why someone has access.** The sources with "Given directly", "Only projects listed below" and "Load more". The callout for a member who is shut out. "Changing role" with its spinner. Each refusal under the select with "Nothing was changed.", and the select back at the old role. The last owner with both sentences.
- **Projects.** The person's own row with "Remove access" alone. "Give access" without Owner and without Project Member. The dialog for a person who cannot read members. `access_exists` above the buttons. A project that was not given reads as one that does not exist.
- **Service accounts.** "It cannot sign in. It acts only through its keys, and every key expires." The sidebar count "2+", "1", and gone after "Mark as seen". Rotate that starts at "90 days" and "1 day" with the time in a sentence, and the sheet with "The old secret works until 29 Dec 2026, 20:27 UTC." The S3 sheet with "This key cannot list buckets. Give the tool the bucket's name, release-artifacts." "A prefix ends with /." "120 days, the longest Acme allows". "Stopped" in the rows of a disabled account. The page for a person with `member:read` alone. Refusals above the buttons for a revoked key and for scopes the person lacks.
- **Security.** "Keys of service accounts" with its help, "Between 1 and 366 days.", the sentence a member reads, and "Sign in again".
- **Everywhere.** Compact density for the three lists. Tables that fit at 1024 and 768. Dark grounds in the theme's plum, not black. No capture shows a working key.

## DESIGN.md

Six things are mine to change, in 0.24:

1. **The caption under a scope.** "ci-release does not have this now." stands under nearly every box of the key form (`account-key-create`, `account-expiry-refused`). I asked for it and it is noise. One line above the list, and a mark on the few boxes the account does have.
2. **The sentence of rule 4 in a role.** "You cannot give what you do not have yourself: …" names 24 permissions for a person with few. Above five it becomes a count, and the boxes show which (after N2).
3. **The roles list may have a filter.** The brief says it is never filtered. The build has one, and 55 rows are enough to want it.
4. **A role in use where the person cannot see by whom** (N36): words for `role_in_use` after "Nobody has it."
5. **Signed URLs and a second rotation** (N36): the disable, delete and revoke dialogs say that URLs made with the key stop too, and the rotate dialog says that an older secret from an earlier rotation ends at once.
6. **The help about short keys.** 0.23 has "A key for a day or a week causes no notice before it expires." ADR 0010 says a key made for a week skips the notice at 14 days and still gets the one at 3 days. The sentence has to say that.

And the tablet width of 17.1 (N39).

## Summary

CHANGES. Five must-fix findings: dialogs behind the inspector on phone and tablet (N1), disabled boxes that look enabled (N2), raw field names in a refusal (N3), permission lists that a screen reader cannot read (N4), and a false promise in the disable dialog (N5). Twenty should-fix findings, most of them sentences of 0.23 that are missing or changed. The captures are complete for the listed states, and thin for section 13 and the variants.

Next: fix N1 to N5 and the should-fix list, build on the backend after its security fixes, capture in one run with the states of N31 to N33, and send the folder for review 2.
