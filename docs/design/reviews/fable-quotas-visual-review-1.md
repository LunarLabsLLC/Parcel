# Organization quotas, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 28 Dec 2026. For GitHub issue #26, organization quotas. Against `docs/design/DESIGN.md` 0.29 (`0374c15`): section 15.36, the sections it touches (12.4, 13, 15.1, 15.3, 15.4, 15.5, 15.30 and 15.38, the transfers dock and Activity) and the capture list of 17.1.

Reviewed: branch `feat/quotas-web` at `53a0d6c`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, built on backend `feat/org-quotas` at `29f325c`. The captures are in that worktree, in `docs/design/reviews/screens/phase2-quotas/`, taken between 22:02:24 and 22:07:45 on 28 Dec 2026. The web branch did not move while I worked. The backend branch did: it was at `a98dae5` when I finished, one commit later. That commit adds `docs/design/reviews/opus-quotas-review-1.md`, security review 1 by Claude Opus 5.6, with the verdict NO-GO, and changes no code. So every line of the server that I cite stands. Three of its findings will change what a page says (N28). The backend branch is not merged.

## Verdict

**CHANGES.**

The feature is there, and it follows the brief closely. Every state that the 0.28 and 0.29 items of section 17.1 name has a file, and two of them show their state only in part (N23, N24). The rules that matter most hold in all of them: a figure never hides that a quota is passed, a refusal says what is full, what still works and who can change it, the outermost quota is named first, a person without `quota:manage` gets no control and no dead button, and the operator's page never shows what an organization set for itself.

One thing stops the approval: in the bucket form, quota fields that a person may not change look like fields they may (N1).

Fourteen more need a round. Four of them are faults of the brief and not of the build: the build did what 0.29 says, and 0.29 is wrong or out of date there (N3, N4, N5, N13). I give the new sentence in each finding, so the build does not have to wait for 0.30.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 1 | N1 |
| Should fix | 14 | N2 to N15 |
| Nits | 7 | N16 to N22 |
| Captures to retake | 5 | N23 to N27 |
| Notes | 5 | N28 to N32 |

**What a later approval will cover.** The interface against 0.29 and the changes this review names, from the captures and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra, and it does not stand for the security review, which is Opus's and says NO-GO for the backend at `29f325c`.

**What this review does not cover.** The server and the contract, which I read only where a sentence on screen depends on them. Loading, refreshing, error, offline, pending, suspended and the recent sign-in on the two new pages, because no capture shows them (N25). Keyboard order and focus, which a still cannot show.

## What was reviewed

1,008 files. 84 states, each at 1440, 1024, 768, 390 and 320 in light and dark, and at 200% zoom in light and dark. All are captures of the window, not of the whole page. The desktop files are 1440 by 960, not 1440 by 900. There is no film.

| Pass | Files | How |
| --- | --- | --- |
| Desktop, light | 74 states at 1440. Not opened: eight of the ten `quick-*` states, `browser-member-project-bytes` and `browser-member-organization-objects` | Full size, or crops at full size |
| Phone, light | 52 states at 390 | Full size, four to a sheet |
| Desktop, dark | 8 states at 1440: `usage-over`, `usage-buckets`, `organizations-missing`, `operator-below`, `transfers-refused`, `overview-notices`, `organization-above`, `edit-readonly` | Full size |
| Phone, dark | 8 states at 390: `usage-over`, `organizations-states`, `browser-owner-bucket-bytes`, `organization-above`, `edit-readonly`, `transfers-refused`, `people-override`, `registration-closed` | Full size |
| Tablet | 8 states at 768 light, 4 states at 1024 light, `usage-buckets` and `organizations-states` at 768 dark | Sheets at 80% and full size |
| 320 and zoom | 10 states at 320 light, 6 states at 200% zoom light | Full size |
| Regression | `buckets`, `edit-bucket`, `create-bucket`, `organizations` and `create-organization` at 1440 light from `docs/design/reviews/screens/` on `main`, `people-result` from `phase2-two-step/` and `authentication` from `phase2-signon/`, each beside the new file | Side by side |
| Source | `web/src/quotas/`, `web/src/admin/organizations/`, `web/src/admin/people/`, `web/src/storage/buckets/`, and the diff of `web/src/shell/`, `web/src/auth/`, `web/src/activity/`, `web/src/transfers/`, `web/src/storage/browser/` and `packages/ui/src/feedback/` | Read at `53a0d6c` |
| Capture script | `web/tests/quotas/run.mjs` and `fixtures.mjs` | Read, to know which states are the real server and which are patched answers |
| Server | `backend/internal/quotas/quotas.go`, `owners.go`, `backend/internal/tenancy/organizations.go`, `backend/internal/audit/audit.go`, `backend/internal/objects/objects.go` | Read at `29f325c` for N3, N4, N6 and N27 |

**Not opened.** Most files in dark at 1024, 768 and 320, and all zoom files in dark. 32 states at 390 light. What I say about dark at tablet widths rests on two files and on the phone and desktop passes.

**Which captures are the real server.** The first block of the script runs against the real backend: the empty and the filled dialogs, the instance list, the defaults, "Count again", open registration, People, and the disabled "Create organization". The rest patch real answers on their way to the page: the numbers of a place at a mark, the three extra organizations, the events, and every refusal in the dock. That is a fair way to show a state that takes 400 GiB to reach. It also means that a sentence in those captures is only as true as the fixture (N3, N24, N27).

## Must fix

### N1. Quota fields that cannot be changed look like fields that can

`edit-readonly`, all widths, light and dark.

Jon has `bucket:update` and not `quota:manage`. He opens "Edit bucket". "125" and "50000" stand in white fields with a border, the same as the fields that Mira types in. Only "Unit" is grey. The labels still read "Storage quota (optional)" and "Object quota (optional)". The sentence "Owners and admins of Acme change quotas." is there, in `small`, under the second field. A person reads it after they clicked into the first field and nothing happened.

The source: `Fields.tsx:56` passes `isReadOnly` and nothing else, `Fields.tsx:54` keeps "(optional)", and the field shows the raw number, so 50,000 reads "50000".

**Fix:** the two values stand as text, not as inputs: the label in `caption`, then "125 GiB" and "50,000", or "None". No "(optional)", no unit picker. The sentence stands directly under them. The rest of the form does not change, and it still saves.

## Should fix

### N2. The form that creates a bucket says nothing about quotas to a person who cannot set them

`create-no-quotas`, all widths.

0.29 asks for "Owners and admins of Acme change quotas." in place of the two fields. The form ends after "Visibility". A person who was told to "create a bucket with a quota of 50 GiB" finds no field and no reason.

The source: `BucketForm.tsx:147` draws the fields for a manager, or for an existing bucket, and nothing else.

**Fix:** the sentence stands where the fields would be, in `small`.

### N3. In the dock, two refusals are the server's sentence, and it does not fit the other five (the brief's fault)

`transfers-refused`, all widths.

The dock writes its own sentence for five of the six codes: "This upload does not fit in the storage quota of Web assets." and "release-artifacts has reached its object quota." For `quota_exceeded`, the bucket's storage quota, it prints what the server sends (`queue.ts:27`). The capture shows "This upload does not fit in the bucket quota." That sentence is the fixture's (`run.mjs:418`). The server at `29f325c` sends "This upload does not fit in the storage quota of the bucket. Delete files, or ask an owner of the organization for more." (`quotas.go:110` to `121`). So the first row of a real dock names no bucket, says "files" where every other row says "objects", and gives advice that no other row gives.

`storage_full` is the same case. The fixture says "The storage of the instance is full." The server says "The storage backend is full." (`objects.go:754`), and "backend" is not a word for a person who uploads.

The build followed 0.29, which quotes an older server sentence for the first row. That row of the brief is mine to change.

**Fix:** the dock writes all seven.

- `quota_exceeded`: "This upload does not fit in the storage quota of release-artifacts."
- `storage_full`: "The storage of this instance is full."

The fixture then sends the server's real sentences, so that a capture cannot pass on a sentence the server does not have.

### N4. Under the disabled "Create organization", the advice cannot work when the limit is below what the person owns (the brief's fault)

`creation-disabled`, all widths.

"You own 1 organization that you created, and your limit is 0. To create another, delete one or ask the operator of localhost:4321." With a limit of 0, deleting one does not help. The same is true for every limit below the number a person owns: with 3 owned and a limit of 2, deleting one leaves 2, which is still the limit.

The sentence is the one 0.29 gives (`Session.tsx:75` to `78`). I wrote it for the case where the two numbers are equal and did not think of the lower limit.

**Fix:** where `created` is above `limit`, the sentence ends "To create another, ask the operator of localhost:4321." Where the two are equal it stays as it is. The server's sentence for the `409` has the same fault (`organizations.go:199`); see N6. The first half of the sentence waits for the owner's answer to S1 of the security review (N28), which changes what is counted.

### N5. "can now create 0 organizations" reads as a count of what is left (the brief's fault)

`people-override`, all widths.

After a change of the limit, the `success` callout reads "mira@example.org can now create 0 organizations." For 0 it is clumsy. For a person who already created some it says too much: with 3 created and a limit of 5, the person can create 2 more, not 5. The fact under it already says it right: "Created 1 of 0".

The sentence is 0.29's (`People.tsx:64`).

**Fix:** "The organization limit of mira@example.org is now 0." For the first choice: "mira@example.org follows the default of this instance again, which is 5."

### N6. "You own 1 organizations"

`creation-limit`, all widths.

The `danger` callout in "Create organization" reads "Not created. You own 1 organizations that you created, and your limit is 1. Delete one, or ask the operator of this instance for more." The sentence is the server's (`organizations.go:199`). The page writes the same fact itself one screen earlier and gets the number right (`Session.tsx:76`).

**Fix, for the backend:** "organization" for one. And with N4: no "Delete one, or" where the person owns more than the limit. S1 of the security review rewrites this sentence anyway (N28), so both go in with that change.

### N7. One help line calls the operator's limit a quota of Acme, and says what the line above it just said

`project-old` and `bucket-old`, all widths.

Acme once set 600 GiB, and the operator now allows 500 GiB. Under the storage field of a project the dialog reads:

"Set when the operator allowed more. It can stay, and 500 GiB counts."
"Acme has a storage quota of 500 GiB, so this project can never hold more than that."

The second line is the first one again. It is also the one thing the words of section 15.36 rule out: what the operator allows is never "the quota of Acme". Acme's own quota here is 600 GiB.

The source: `Fields.tsx:144` to `148` takes the limit in effect as the parent's quota, whoever set it, and `Fields.tsx:183` to `188` prints it under the organization's name.

**Fix:** the second line stands only when the parent's limit is a quota that the organization or the project set for itself and that is below what the operator allows. In every other case the line about the operator carries it alone.

### N8. A closed project has an arrow, an open one has a chevron

`usage-none`, `usage-first-mark` and every usage state with a closed project, beside `usage-buckets`.

The control that opens a project shows an arrow with a tail while the project is closed, and a chevron once it is open. An arrow with a tail means "go there" everywhere else in Parcel: "Open" on the overview, "Open details" on a link. Here it does not leave the page.

The source: `Projects.tsx:96` uses `arrow-right3` and `arrow-down4`. `arrow-right4` is the chevron that belongs to `arrow-down4` (`packages/ui/src/icons/glyphs.tsx`).

**Fix:** `arrow-right4` for a closed project.

### N9. In the bucket list, the number stands at the right and its status at the left

`list-owner-organization-bytes`, `list-member-organization-bytes`, `bucket-create`, `create-no-quotas` and `overview-notices`, at 1440 and 1024.

"42,100 of 50,000" is right aligned over the bar. "84% of quota" starts at the left end of the bar, more than 100 px away from the number it explains. A plain share, "0%", is right aligned. So one column has two edges, and which one a row uses depends on its state. On the usage page the same figure is left aligned as a whole and reads well.

The source: the two columns are `numeric` (`Buckets.tsx:103` to `118`), which aligns the first line, and the status is a row that starts at the left (`Figure.tsx:46` to `50`).

**Fix:** one edge for the cell. In a numeric column the status and the line about less room are right aligned with the number.

### N10. At 1024 the instance's list breaks names inside a word

`organizations-states` at 1024, light.

The first column is too narrow: "Lighthou" and "e" on two lines, "Mira" over "Okafor", and the slug cut to "lighthou...". Storage and Objects take 51% of the table between them, and their bars are longer than they need to be.

The source: `Organizations.tsx:192` to `195` gives Owners 18%, Projects 10%, Storage 29% and Objects 22%, and the name may break anywhere (`Organizations.tsx:176`).

**Fix:** the first column gets a least width that holds a name of 20 letters on one line, and a name breaks between words only. The two figure columns give up the room.

### N11. At 768 and at 200% zoom the projects' table squeezes the name

`usage-buckets` at 768, light and dark, and at 200% zoom.

"Web" over "assets", "release-" over "artifacts", and the heading "Held by" over "uploads". These are short names. A real bucket name has up to 63 letters.

**Fix:** as in N10. "Held by uploads" may leave the table at this width and stand in the row's details, as section 12.4 has it for a column that does not fit.

### N12. On a phone the projects' table gives the main number the least room

`usage-buckets`, `usage-over` and `usage-first-mark` at 390 and at 320.

0.29: "The table of projects keeps the project and its storage, with the line about less room under it ... The other columns move into the row's details." The build keeps Objects and "Held by uploads" on screen, under the name, and leaves Storage a narrow column at the right with a short bar. Three things follow:

- "288.8 of 300" and "GiB" stand on two lines at 320.
- "Acme has less" and "room: 1 GiB" stand on two lines at 390.
- A project's details start 8 px from the edge, and its name starts 60 px from it, after the control. The details look like they belong to the row above.

The source: `Projects.tsx:107` and `Quotas.module.css:22` to `33`.

**Fix:** the phone row is the name, then the storage figure at full width under it, with the line about less room. Objects and "Held by uploads" open with the row, at the indent of the name.

### N13. The callout tells an administrator of the instance to write to the operator (the brief's fault)

`usage-buckets`, and every state where the operator's value is the one in effect, all widths.

Mira is an administrator of this instance. The owners' callout ends "To ask about this, write to the operator of localhost:4321." She is that operator. Higher on the same page, the block "Quotas of Acme" gives her "Open Instance, Organizations", and the dialog swaps the sentence for that link already (`Fields.tsx:154`). The callout does not (`Usage.tsx:148`).

0.29 names the swap for the dialog and forgets the callout.

**Fix:** for an administrator of the instance, the callout ends with the link "Open Instance, Organizations" in place of the sentence.

### N14. "Projects 1" counts the rows that are loaded

All usage states.

The number beside "Projects" is the count of rows on screen (`Usage.tsx:163`). With more projects than one page it is wrong until the last page is read, and 0.29 says of this page: "The total is the server's and never the sum of what loaded." The answer has `project_count`.

**Fix:** the heading shows `project_count`.

### N15. Three disabled buttons give no reason

From the source. No capture shows these (N25).

- "Change organization limit" on Instance, People is disabled offline with no reason (`People.tsx:167`). 0.29: "offline, where the button is disabled with the reason."
- The submit of all three dialogs is disabled offline with no reason (`Change.tsx:72`, `Edit.tsx:132`, `Limit.tsx:80`). `Submit` has a `tip` since this branch, and Quick share uses it.
- "Change quotas" in the organization's, the project's and the bucket's dialog is disabled while nothing was changed (`Change.tsx:72`). It looks broken to a person who opened the dialog to read the numbers. The operator's dialog keeps its button enabled in the same case.

**Fix:** "Connection lost." as the reason on the first two. On the third, the button stays enabled and closes the dialog when nothing changed, as the operator's does.

## Nits

### N16. "New uploads are refused at once" for a project or a bucket

`project-below`, `bucket-below`. 0.29 has "New uploads to it are refused at once, until it uses less." for a place inside the organization. The build has one sentence for all three (`Fields.tsx:86`). "to it" matters here: the organization as a whole still takes uploads.

### N17. A tag takes a line of its own where there is room beside the name

"Attached" under "archive" in `usage-buckets`, and "Personal" as a third line under the slug in the instance's list. Both rows grow by a line. The tag stands after the name on the same line where the column is wide enough.

### N18. The error of a project's buckets sits in the Storage column

`usage-buckets-error`. The compact error and "Try again" start under "Storage". They belong at the indent of the buckets, across the row.

### N19. Short phrases that break

- "Open" and "Instance, Organizations" on two lines at 390, and at 768 the dot before the link starts a line. The link does not break. It moves to the next line whole, and the dot goes when it does.
- "Quota" over "reached" in the instance's list at 390.
- "Set for this" over "account" on People at 390.
- At 320 the page title is cut to "Usage and quo...", and the full stop after `PARCEL_ORGANIZATION_QUOTA_OBJECTS` stands alone on a line.

### N20. "0 loaded" under "No organizations match these filters."

`organizations-search`. The count line goes when the list is empty.

### N21. "3.1 GiB reserved" on the project overview

`overview-notices`. The row is older than this work (`Overview.tsx:161`). Since 0.29 the word is "held by uploads" everywhere else on the same page.

### N22. "Enter a positive size in whole bytes."

`Fields.tsx:48`. Nobody types bytes into a field with a unit beside it. "Enter a size above 0." and "Enter a whole number above 0."

## Captures to retake

No state that section 17.1 names for this work is missing as a file. Two are shown only in part (N23, N24). The rest is missing under the general rules of 17.1.

### N23. The block "Quotas of Acme" for a reader who is not an administrator of the instance

Every usage capture is taken as Mira, who is an owner of Acme and an administrator of the instance. So every one shows the link "Open Instance, Organizations", and none shows the block as an owner of a normal organization reads it. `usage-last-reader` and `usage-denied` are Jon, and show the callout and the permission state, not the block's cases. Retake `usage-own`, `usage-tie`, `usage-lowered` and `usage-over` as an owner who is not an administrator.

### N24. The dock shows three of its seven rows

`transfers-refused`. The dock's list scrolls, and the capture stops in the third row. The three object refusals and `storage_full` are below. The script checks their text, and the capture does not show it. Retake with the list scrolled, or as two files. After N3, with the server's real sentences in the fixture.

### N25. The states of section 13 on the two new pages

No capture of: loading (the page has a skeleton of its own, `layout="usage"`), refreshing, the page's error, offline, a dialog while it is sent, the recent sign-in on the instance's pages, "Counting..." in a row, and the failure of "Count again". Section 17.1 asks for each state of section 13 at desktop width in light. It also asks for compact density on a list screen, which the instance's list is, and for 1440 by 900; these files are 960 high.

### N26. Three things the build has and no capture shows

- Instance, People for another person's account. Every capture is the administrator's own account, so "Reset two-step sign-in" beside "Change organization limit" is never seen. With two-step sign-in off, the line "This account does not use two-step sign-in." stands between the two buttons (`People.tsx`), and I cannot say how that reads.
- The "Suspended" tag in the instance's list.
- The panel that a row of the instance's list opens, with owners, projects and the two figures. 0.29 does not have it. It is a good answer for a phone, where Objects is not in the table. I need to see it before 0.30 names it.

### N27. Fixtures that are not real in shape

Section 17.1: "Fixture data must be real in shape".

- One project and one bucket. No capture shows a second page, a long name, or five projects at different marks. The line "has less room" on a project is shown with 0 B and with 1 GiB only.
- The bucket list has one row. A list of several buckets, with and without quotas, public and private, with an attached one, is the page most people will see, and the regression sweep could not judge it (below).
- The bucket at its quota is empty. "No objects" hides the two cases that matter: the toolbar's upload control, and a drop on a full list.
- `usage-personal` shows Acme's numbers, 412.6 GiB and 1,284,031 objects, over "Mira Okafor has no projects yet."
- `organizations-missing` shows "default" beside a figure whose default is "Not set".
- `activity` gives the rows by "Instance operator" and by "Parcel" an address and a project. The server sends neither for them (`audit.go:104`). The fixture copies them from a real event. The capture then shows the one thing these rows must not show.

## Notes

### N28. The backend is not merged, and security review 1 says NO-GO

Everything here is the page on `29f325c`. Security review 1 is on the backend branch at `a98dae5`, in `docs/design/reviews/opus-quotas-review-1.md`. Its must-fix finding, M1, is in the counting and reaches no page. Three of its should-fix findings do:

- **S1, what counts toward the limit.** It asks for "created and still exist" in place of "created and still own", and for the server's sentence "You created %d organizations that still exist". If the owner takes it, five things on screen change: the sentence under "Create organization" (N4), the `409` callout (N6), the fact on People, the first line of the limit dialog ("has created 1 organization and still owns it"), and "What counts" in section 15.36. Handing an organization to another owner then gives no place back, so "delete one" is the only advice left.
- **S5, who reads the projects on the usage page.** `GET /orgs/{org}/usage` names every project to a reader with `bucket:read` and without `project:read`. The fix is either to ask for `project:read` too, or to send the total and no rows. Either way the page needs a state for it: with the first, the permission state names two permissions; with the second, the first line stands and the table gives way to one sentence. N14 keeps `project_count` in both.
- **S2, an upload that holds its room for ever.** "Owners cannot see or end such uploads." The fix it asks for is in the server. If the owner wants a control as well, that is a new part of the brief, and not of this round.

A change to a refusal, to the events or to `GET /me` needs the captures of that state again.

### N29. "How to limit storage" opens a heading that is not on `main` yet

`registration-closed`. The link goes to `docs/self-hosting/single-node.md#limit-storage` on `main` at GitHub (`Registration.tsx:62`). The heading "Limit storage" is in both branches and not on `main`. The link works on the day the backend merges and is pushed, and not before.

### N30. The `*-changed` states are a patched `422`

`organization-changed`, `project-changed`, `bucket-changed`. The script answers the save with `quota_above_instance_limit` itself. What the page does with it is real: it reads the usage again and writes its own sentence with the new number. That is better than 0.29, which asks for the server's sentence (see "DESIGN.md").

### N31. One change of a bucket writes two rows in Activity

`activity`. A save of the bucket form with a new quota gives "Changed bucket settings" and "Quotas of release-artifacts changed". It is true and a little loud. I leave it: the second row is the one an owner looks for.

### N32. A disabled primary button in dark reads as plain text

`organization-above` in dark. This is the kit's style and older than this work. Not judged here.

## Regression sweep

| Page | Compared | Result |
| --- | --- | --- |
| Bucket list | `buckets-1440-light.png` on `main` beside `list-owner-organization-bytes` and `bucket-create` | Changed on purpose: Objects and Storage are now the figure with a bar and a share. The old cell had the bar beside the number on one line. See N9 for the alignment. A list of several buckets without quotas is not captured (N27), so I cannot say that the common case kept its look |
| Edit bucket | `edit-bucket-1440-light.png` on `main` beside `bucket-empty` and `edit-readonly` | No regression. New: the line of use, the object quota, the help lines. The placeholder reads "No quota" where it read "Unlimited", which fits the help line "Empty means none." |
| Create bucket | `create-bucket-1440-light.png` on `main` beside `bucket-create` and `create-no-quotas` | No regression. N2 for the missing sentence |
| Bucket browser | The diff of `Browser.tsx` and the `browser-*` states. No older capture beside them | No regression in what the diff changes. The old one-line notice is now the callout in three parts, and the disabled "Upload" carries the reason as its tip (`Browser.tsx`) |
| Organization chooser and "Create organization" | `organizations` and `create-organization` on `main` beside `creation-disabled` and `creation-limit` | No regression. New: the disabled button with its sentence, and the callout in the form |
| `/admin/people` | `people-result` of `phase2-two-step/` beside `people` | No regression on the administrator's own account. Another person's account is not captured (N26) |
| `/admin/authentication` | `authentication` of `phase2-signon/` beside `registration-open`, `registration-invite` and `registration-closed` | No regression. "Registration" stands above "Sign-in methods", and "Organizations" is new in the sidebar between Moderation and People |

## What holds

- **The figure tells the truth.** "412.6 of 400 GiB", "Quota reached", "103%", and a bar that is full and no more. The tone of each figure comes from its own mark, so storage at 99% does not colour objects at 64%.
- **The block "Quotas of Acme".** "In effect" stands on the right row in each case, and on the operator's row when the two values are equal. The sentence about a lowered limit is there.
- **"Acme has less room".** With 0 B, with 0 objects and with 1 GiB, and "Web assets has less room: 7,652 objects" on a bucket.
- **The owners' callout.** "Acme uses 12.6 GiB more than its storage quota of 400 GiB", what still works, what to do, and "Raise the quota of Acme up to the 450 GiB that the operator allows." with the button. A reader without `quota:manage` gets "An owner or an admin of Acme can do this." and no button and no row menu.
- **The permission state** names `bucket:read`, and the sidebar does not offer the page.
- **The dialogs.** Every help line of 0.29. A value above what the operator allows is refused under its field and keeps what was typed. The value from before a lowered limit may stay. The `caution` callout says the effect before the save. "Web assets has a storage quota of 300 GiB, so this bucket can never hold more than that." in the create form.
- **The refusal** in the browser and in Quick share: all three parts, both kinds, all three places, the outermost first, "Ask an owner or an admin of Acme." for a member, and "Create bucket" still enabled.
- **The dock.** The five built sentences, and for a multipart upload "The parts that were sent still count. Cancel the upload to free them." with "Retry" and "Cancel".
- **Activity.** A sentence for each of the five changes and the three notices, "Instance operator" and "Parcel" as actors, and the old and the new value in the details.
- **Instance, Organizations.** The four lines, "default", "No limit", "Quota reached 100%", the filter with its four readings, the ink buttons, the scope line in each dialog, "Uses now", two choices for each kind, "Acme will have 450 GiB left.", and the `409`: "Not changed. The storage quota of Acme was changed to 350 GiB while this dialog was open." with 425 still in the field. "Count again" with its dialog and both results. The list does not show the 400 GiB that Acme set for itself.
- **Registration.** "Open", "By invitation only" and "Closed until quotas are set", the callout that names the missing setting, the same callout and "Not set" on Organizations, and a sign-in screen that says "New accounts need an invitation on this instance." and gives no reason.
- **People.** "Created 1 of 5", "Set for this account", and "Mira Okafor keeps the organization and can create no more."
- **The overview.** The figures, the line about the organization with its link, the rows of "Needs attention", and for a member no line about the organization.
- **Dark.** The grounds are plum and layered, not black. `caution` and `danger` differ by icon and by colour.
- **Phone.** Every dialog is a sheet from the bottom, and nothing is cut at 390 in the 52 states I opened.

## DESIGN.md

Mine to change in 0.30. None of these waits for the build, and the build is right in items 1 to 5.

1. **The figure.** The value is what the place uses, stored and held together, and the share is rounded down: "412.6 of 500 GiB", "82%". The mock says 83%.
2. **A quota above what the operator allows.** A project or a bucket keeps its bar against its own quota, and "has less room" carries the truth. The clause "whose bar then stands against what the operator allows" goes.
3. **The bucket's row on the usage page** opens a quotas dialog of its own, `Change the quotas of "release-artifacts"`, and not the whole bucket form.
4. **After a `422`** the page reads the usage again and writes its own sentence with the new number. Not the server's sentence.
5. **The owners' callout** is three short paragraphs, not a list of five items.
6. **The dock.** The rows for `quota_exceeded` and `storage_full` get built sentences (N3).
7. **The limit.** The sentence under "Create organization" for a limit below what the person owns (N4), and the `success` callout on People (N5).
8. **The callout for an administrator of the instance** ends with the link (N13).
9. **The fact on People.** "Organizations: Created 1 of 5" stands over "Created: 29 Dec 2026", the same word for two things. The label becomes "Organizations created" and the value "1 of 5".
10. **"Registration"** is a heading with its reading beside it, as built.
11. **The panel of a row** in the instance's list, after N26 shows it.
12. **The disabled submit** of a dialog where nothing changed (N15).

## Summary

CHANGES. One must-fix finding: read-only quota fields that look like fields to type in (N1). Fourteen should-fix findings: a missing sentence in the create form (N2), four sentences where the brief or the server is wrong (N3 to N6), a help line that repeats itself under the wrong name (N7), a wrong icon (N8), and layout at the bucket list, at 1024, at 768 and on a phone (N9 to N12), with three smaller ones (N13 to N15). Security review 1 of the backend says NO-GO, and three of its findings will change sentences here (N28). Every state that 17.1 names for this work has a file. The captures are thin for section 13, for another person's account and for data of real shape (N23 to N27). The regression sweep found nothing broken on the bucket pages, "Create organization", `/admin/people` and `/admin/authentication`.

Next: fix N1 to N15, retake the captures of N23 to N27 with the states those fixes touch, and send the folder for visual review 2. N6 is for the backend.
