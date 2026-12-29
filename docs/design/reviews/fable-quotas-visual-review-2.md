# Organization quotas, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 28 Dec 2026. For GitHub issue #26, organization quotas. Against `docs/design/DESIGN.md` 0.30 (`804879e`): section 15.36, the sections it touches and the capture list of 17.1, without the parts of 0.30 that wait for the contract (see "Left out on purpose"). Re-check of [review 1](fable-quotas-visual-review-1.md).

Reviewed: branch `feat/quotas-web` at `25e5d08`, one commit after `53a0d6c`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`. It is still built on backend `feat/org-quotas` at `29f325c`. The captures are in that worktree, in `docs/design/reviews/screens/phase2-quotas-review-2/`. The files carry the time of the checkout, 22:52:02 on 28 Dec 2026, so I cannot give the time of the run. The times on the pages run from 03:42 to 03:46 on 29 Dec, in UTC where a page names the zone. The web branch did not move while I worked. The backend branch did: it was at `831bba0` when I started and at `cf5e5df` when I finished, ten commits after the `a98dae5` of review 1. Its last commit, "refuse outdated changes of a quota", changes the contract. No capture is from that backend (N48).

New findings are numbered from N40, so that no number of review 1 is used twice.

## Verdict

**APPROVED, for the build that the files show, on two conditions: N40 and N41 are fixed before the branch merges.**

Of the 24 findings of review 1 that this round had to answer, 22 are closed in the captures. One is half closed (N17) and one was not done (N16, now N41). The must-fix finding, N1, is closed at every width: a quota that a person may not change is text now, and the form that creates a bucket says who changes quotas. The five capture findings are closed in full, with 37 new states. The sweep found no regression in the pages around the work.

The two conditions are one line of text each:

- **N40.** The permission state of Instance, Organizations says "Only an administrator of this instance can open Moderation." It is a new state of this round and the wrong page is named.
- **N41.** The caution in the quotas dialog of a project or a bucket still lacks "to it". This is N16 of review 1.

Neither needs a round of its own. Both go in with the contract round, and the delta review checks them there.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 2 | N40, N41 |
| Nits | 5 | N42 to N46 |
| Captures to retake | 1 | N47 |
| Notes | 4 | N48 to N51 |

**What the approval covers.** The pages of 0.28 and 0.29 with the corrections of review 1, as built at `25e5d08` on backend `29f325c`: Usage and quotas, the three quotas dialogs, the quota parts of the bucket form, the bucket list, the bucket browser and Quick share at a quota, the overview, the transfers dock, Activity, Instance, Organizations with its dialogs, Instance, People with the limit dialog, the registration line of Instance, Authentication, and "Create organization". From the captures, and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**Left out on purpose.** The lead deferred these, and I did not judge them:

- N6 and N4, which wait for the server's new sentence. The pages still show the old ones: "You own 1 organizations that you created" (`creation-limit`), "delete one or ask the operator" with a limit of 0 (`creation-disabled`), and "has created 1 organization and still owns it" in the limit dialog (`people-below`).
- The count of N14, which waits for `project_count`. The heading shows a number only when every page is loaded (`usage-projects` has "Projects 5", `usage-paged` has "Projects" alone). That is a fair stand-in and not the fix.
- Everything new in 0.30: "Running uploads", the `409` `quota_changed`, the table of the projects a reader can reach, the fact "Organizations created", and the numbers of the mock, where used is stored plus held.

They get a delta review after the contract lands.

**What the delta review needs.** The contract round rebased on the backend that merges, the two conditions, and the captures that the rebase changes. The nits N42 to N46 may ride along. I do not ask for a full run for them.

**What this review does not cover.** The server and the contract, which I read only where a sentence on screen depends on them. Keyboard order and focus, which a still cannot show. Tooltips, for the same reason (N47). Dark at most widths (see below).

## What was reviewed

1,215 files. 121 states at 1440 by 900 in light and dark, which is 242. 97 of them also at 1024, 768, 390, 320 and at 200% zoom (720 by 450) in both themes, which is 970. Three lists at compact density at 1440 in light. The 24 states that have 1440 alone are the states of section 13. All are captures of the window. All 84 states of review 1 are there again, and 37 are new.

| Pass | Files | How |
| --- | --- | --- |
| Desktop, light | All 121 states at 1440 | Sheets at 42% to 72%, with full-size crops of the dialogs, the dock, the bucket list and the facts on People |
| Phone, light | All 97 states at 390 | Sheets at 60% to 80%, with full-size crops of the bucket list and of the projects' table |
| Phone, dark | 11 states at 390 | Sheets at 75% to 80% |
| 320 | 13 states in light, 4 in dark | Sheets at 80% to 90% |
| Tablet | 6 states at 768 and 6 at 1024 in light, 1 and 2 in dark | Sheets at 80% to 90% |
| 200% zoom | 5 states in light, 1 in dark | Sheets at 80% to 90% |
| Desktop, dark | 8 states at 1440 | Sheet at 62%, and two crops at full size |
| Compact | All 3 | Sheets at 62% and 90% |
| Review 1's folder | `list-owner-organization-bytes`, `bucket-create` and `usage-buckets` at 390, `list-member-organization-bytes` at 320, `creation-disabled` and `creation-limit` at 1440, from `phase2-quotas/` | Beside the new files |
| Source | The whole diff of `25e5d08` (21 files). Then `web/src/quotas/Fields.tsx`, `Projects.tsx` and `Usage.tsx`, `web/src/api/Feedback.tsx`, `web/src/admin/Admin.tsx`, `web/src/admin/people/People.tsx` and `People.module.css`, `web/src/admin/organizations/Organizations.tsx`, `web/src/storage/buckets/Buckets.tsx`, `packages/ui/src/controls/Button.tsx`, `packages/ui/src/format/index.tsx`, and `web/tests/quotas/run.mjs`, `states.mjs` and `fixtures.mjs` | Read at `25e5d08`, the parts a finding needed |
| Server | `backend/internal/quotas/quotas.go:113` to `124`, `backend/internal/objects/objects.go:751` and `backend/internal/tenancy/organizations.go:75` to `77` at `e38ed2e` | The sentences alone |

**Not opened.** 113 states at 1440 in dark and 86 at 390 in dark. At 1024, 768, 320 and at zoom, every state that no finding and no changed table needed. What I say about dark rests on 27 files. Dark showed nothing that light did not.

## Review 1, finding by finding

| # | Finding of review 1 | Result |
| --- | --- | --- |
| N1 | Quota fields that cannot be changed look like fields that can | Closed. `edit-readonly` and `edit-readonly-empty` at 1440 and 390, light and dark: "Storage quota 125 GiB", "Object quota 50,000", or "None", as text, and under them "Owners and admins of Acme change quotas." |
| N2 | The form that creates a bucket says nothing about quotas | Closed. `create-no-quotas` has the same sentence in place of the fields |
| N3 | Two refusals in the dock are the server's sentence | Closed. All seven rows are the page's own sentences. The fixture now sends what the server sends (`run.mjs:552` to `567`, the same words as `quotas.go:113` to `124` and `objects.go:751` at `e38ed2e`), and the script checks that none of them is on screen (`run.mjs:594`) |
| N4 | The advice under the disabled "Create organization" | Deferred. Not judged |
| N5 | "can now create 0 organizations" | Closed. `people-override`: "The organization limit of mira@example.org is now 0." `people-restored`: "mira@example.org follows the default of this instance again, which is 5." |
| N6 | "You own 1 organizations" | Deferred. Not judged. The backend at `e38ed2e` has the singular already (`organizations.go:75` to `77`) |
| N7 | One help line calls the operator's limit a quota of Acme | Closed. `project-old` and `bucket-old` have the one line "Set when the operator allowed more. It can stay, and 500 GiB counts." The second line still stands where it is true: `bucket-create`, with a typed 400 GiB above the 300 GiB that Web assets set for itself |
| N8 | A closed project has an arrow | Closed. A chevron to the right when closed, a chevron down when open |
| N9 | The number at the right and its status at the left | Closed. In the bucket list and on the overview the status and the bar end at the edge of the number, at 1440, 1024 and 768 |
| N10 | At 1024 the instance's list breaks names inside a word | Closed. `organizations-states` at 1024, light and dark: "Northstar Publishing" and `northstar-publishing` on one line each. At 768 and 390 the name breaks between its words and the slug is cut at its end |
| N11 | At 768 and at zoom the projects' table squeezes the name | Closed. `usage-buckets` at 768 and at zoom: the names are whole, and "Held by uploads 3.1 GiB" stands under the name in place of a fourth column |
| N12 | On a phone the main number has the least room | Closed. At 390 and 320 a row is the name, then "Storage" with the figure and its bar at the width of the row, then the line about less room. Objects and "Held by uploads" open with the row, at the indent of the name. No figure breaks. The one long line, "Web assets has less room: 7,652 objects", takes two lines at 320 |
| N13 | The callout tells an administrator to write to the operator | Closed. For Mira the callout ends with the link "Open Instance, Organizations". For a reader without `quota:manage` it keeps the sentence, after "An owner or an admin of Acme can do this." (`usage-last-reader`) |
| N14 | "Projects 1" counts the rows that are loaded | Deferred. Not judged |
| N15 | Three disabled buttons give no reason | Closed in the source, and in the captures as far as a still can show it. The untouched dialog has its button enabled (`organization-empty`, `project-empty`, `bucket-empty`). Offline, the buttons are disabled under the callout "Connection lost. Showing data from 03:46. Reconnecting..." and carry "Connection lost." as their tip (`Usage.tsx:90`, `Change.tsx:75`, `Edit.tsx:137`, `Limit.tsx:84`, `People.tsx:178`). See N47 |
| N16 | "New uploads are refused at once" for a project or a bucket | **Open.** `project-below` and `bucket-below` read as before. See N41 |
| N17 | A tag on a line of its own | Half closed. "Attached" stands beside "archive". "Personal" and "Suspended" still take a third line in the instance's list. See N42 |
| N18 | The error of a project's buckets sits in the Storage column | Closed for the place: it stands at the indent of the buckets. It does not run across the row. See N43 |
| N19 | Short phrases that break | Closed, all four. The link stands on its own line with no dot before it. "Quota reached 100%" is one line at 390. "Set for this account" is whole (but see N44). The title "Usage and quotas" wraps at 320 and is not cut, and the full stop stays with the last part of the setting's name |
| N20 | "0 loaded" under an empty search | Closed. `organizations-search` |
| N21 | "3.1 GiB reserved" on the overview | Closed. "3.1 GiB held by uploads" |
| N22 | "Enter a positive size in whole bytes." | Closed. `organization-invalid`: "Enter a size above 0." and "Enter a whole number above 0." |
| N23 | "Quotas of Acme" for a reader who is not an administrator | Closed. `usage-own`, `usage-tie`, `usage-lowered` and `usage-over` show the block without the link, at every width. See N50 for how |
| N24 | The dock shows three of its seven rows | Closed. `transfers-refused`, `-3`, `-5` and `-7` show all seven between them, at every width |
| N25 | The states of section 13 on the two new pages | Closed. Loading, the page's error, offline, refreshing, a dialog while it is sent, a dialog offline, the session that ended, the recent sign-in, "Counting..." in a row, the failure of "Count again", a failed part beside loaded rows, permission denied on both pages, the suspended organization and the set-up that is still needed, each at 1440 by 900 in light and dark. People has its offline states and the recent sign-in as well. The three lists are there at compact density |
| N26 | Three things the build has and no capture shows | Closed. `people-other` and `people-other-enabled`, the "Suspended" tag in `organizations-states`, and the panel in `organizations-details`. See N51 |
| N27 | Fixtures that are not real in shape | Closed, all six. Five projects at different marks with a long name (`usage-projects`), a second page (`usage-paged`), five buckets of every kind (`buckets-mixed`), three objects in the full bucket with the upload control disabled and a drop that is refused (`run.mjs:486` to `498`), the numbers of the person's own organization in `usage-personal`, no "default" beside a figure that has none in `organizations-missing`, and no address or project on the rows by "Parcel" and "Instance operator" in `activity` |

## Should fix

### N40. The permission state of Instance, Organizations names Moderation

`organizations-denied`, 1440, light and dark. New in this round.

A person who is no administrator of the instance opens the address of Instance, Organizations. The title of the page is "Organizations". The sentence under "Permission required" reads "Only an administrator of this instance can open Moderation."

The source: `AdminDenied` knows "People" and "Authentication", and every other address is "Moderation" (`web/src/api/Feedback.tsx:78` to `83`). The new page falls through.

Section 15.36 asks here for "the state the instance scope has for a person who is no administrator", and that state names the page it stands for.

**Fix:** "Only an administrator of this instance can open Organizations." Best taken from the same place as the page's title (`Admin.tsx:53` to `65`), so that a fifth page cannot fall through again.

### N41. "to it" is still missing in the caution for a project or a bucket (N16 of review 1)

`project-below` and `bucket-below`, all widths.

"Web assets uses more than 30 GiB. New uploads are refused at once, until it uses less." The brief has "New uploads to it are refused at once, until it uses less." for a place inside the organization. The two words carry the meaning: Acme as a whole still takes uploads, and a reader of the build's sentence may think it does not.

The source: one sentence for all three places (`web/src/quotas/Fields.tsx:79` to `81`). It was a nit in review 1. I raise it, because it was asked once and it is the brief's own sentence.

**Fix:** "to it" for a project and for a bucket. The organization's dialog keeps the sentence it has.

## Nits

### N42. "Personal" and "Suspended" still take a line of their own (the rest of N17)

`organizations-states`, `organizations` and `count-pending` at 1440 and 1024.

The first column holds "Mira Okafor", then `mira`, then the tag on a third line. The rows of Mira Okafor and of Workshop are a line taller than the others. At 1440 the column has room for the tag after the name. At 390 it has not, and the third line is right there.

The source: `Organizations.tsx:180` and `185`.

**Fix:** the tag follows the name on its line where the column is wide enough, and moves under the slug where it is not.

### N43. The error of a project's buckets is a narrow box (the rest of N18)

`usage-buckets-error`, all widths.

The box stands at the right indent now. It is no wider than the first column, so "Parcel could not finish this request." breaks into two lines at every width, with more than 800 px of empty row beside it at 1440.

The source: `Projects.tsx:85`.

**Fix:** the box runs to the right edge of the row, as section 12.2 has it for a sentence that belongs to one row.

### N44. On People the dot has lost its space, and on a phone it starts a line

`people-override`, all widths. Came in with the fix of N19.

At 1440: "Created 1 of 0· Set for this account". At 390 and 320 the second line reads "· Set for this account".

The source: the tag became an inline block whose text begins with a space and the dot (`People.tsx:150`, `People.module.css:16`). The captures show no space before the dot.

**Fix:** the dot stands outside the block with a space on each side, and it goes when the tag moves to its own line.

### N45. Three more phrases that break

- "Links" over "closed" in the phone bucket list at 320 (`buckets-mixed`, `list-member-organization-bytes`).
- "18 GiB · Not" over "counted" in the same list at 320.
- "1,284,031 of" over "2,000,000" in the instance's list at 768 and at zoom (`organizations-states`). At 1024 the tag "default" moves down whole, which is right.

**Fix:** a status label and a figure stay whole. In the instance's list Objects may leave the table at 768, as it does at 390, and stand in the row's panel.

### N46. The bucket list after the phone fix

`buckets-mixed`, `list-owner-organization-bytes`, `list-member-organization-bytes`.

The phone row is far better than in review 1, where a name was cut to "r..." at 320. Two things are left:

- **On a phone the control that opens a row stands on the line of "Private".** It is at the right end of the name cell, beside the visibility. It reads as the arrow of a select for "Private" (`Buckets.tsx:78` to `86`). On the usage page the same control leads the name. Here it belongs on the line of the name as well.
- **At 1024 the name has the narrowest column.** The fix lets a name wrap at every width (`Buckets.tsx:73`). At 1440 that changes nothing. At 1024 "public-documentation-downloads" takes three lines of about 170 px, beside two figure columns with bars of about 180 and 210 px. A name may have 63 letters. The breaks are at the hyphens, which is right. The column is too narrow.

**Fix:** the control moves to the line of the name. At 1024 and 768 the two figure columns give the name their spare room, as they did in the instance's list for N10.

## Captures to retake

### N47. The reason on a button that is disabled offline

`usage-offline`, `usage-offline-dialog`, `organizations-offline-dialog`, `people-offline`, `people-offline-dialog`.

The reason "Connection lost." is a tip of the button (`Button.tsx:63` to `67`). No still shows a tip, and I have not checked that this one opens on a button that is disabled. On the page the callout above says the same, so nothing is missing there. In a dialog the callout is behind the scrim, and the tip is the only reason beside the button.

**Wanted:** one file, `usage-offline-dialog` at 1440 in light with the pointer on "Change quotas". If the tip does not open there, the reason stands as text beside the button, as People does it for "Reset two-step sign-in".

## Notes

### N48. No capture is from the backend that will merge

The web branch is on `29f325c`. The backend is eleven commits further, at `cf5e5df`: security review 1, and then ten fixes. Among them are the counting of arriving bytes (`07068ab`), the new count for the limit of organizations (`2d59186`), files that are being deleted (`42c0728`) and files that are kept (`831bba0`), the projects a reader can reach (`11d2144`), the refusal of an outdated change of a quota (`cf5e5df`), and four more. These change numbers and sentences on the pages that this review approves: what "used" is, the three sentences about the limit, the rows of the projects' table, and what a dialog does when a quota changed under it. The approval is for the build that the files show. The delta review reads the pages again on the new backend.

### N49. DESIGN.md 0.30 cites a commit that is gone

0.30 cites `ba20ba9` for the server's new count and sentence, in six places. The backend rewrote that commit, and it is `2d59186` now. The words that 0.30 quotes are unchanged. I correct the citations in 0.31.

### N50. The owner who is not an administrator, and the reader, are the same account

For N23 the script answers `/me` itself and sets `instance_admin` to false (`run.mjs:197` to `206`, `fixtures.mjs:120`). For `usage-last-reader` it takes `quota:manage` away as well (`fixtures.mjs:129`). The sidebar says "Mira Okafor" in all of them. The page reads those two things for the link, the button and the callout, so the captures show what such a person sees. It is not a second account, and nothing else about the person differs.

### N51. Two things I could not judge in review 1, and can now

- **The panel of a row in the instance's list** (`organizations-details`): the marker of the instance, the name, "Owners · Mira Okafor", "5 projects", and the two figures with their bars. It is a dialog at 1440 and a sheet on a phone. It reads well, and it is where Objects lives on a phone. 0.30 does not have it. 0.31 will name it. One thing to add then: the slug, under the name.
- **People for another account** (`people-other`): the disabled "Reset two-step sign-in", then "This account does not use two-step sign-in.", then "Change organization limit". On one line at 1440 and 768 the sentence stands between two buttons and belongs to the left one. It reads well enough, and at 390 each stands on its own line. No change asked.

Three notes of review 1 stand as they were: the link "How to limit storage" opens a heading that is not on `main` yet (N29), the `*-changed` states are a patched `422` (N30), and a disabled primary button in dark reads as plain text (N32, seen again in `usage-offline-dialog`).

## Regression sweep

| Page | Compared | Result |
| --- | --- | --- |
| Bucket list | `buckets-mixed` and both `list-*` states at 1440, 1024, 768, 390, 320, zoom and compact, beside review 1's files at 390 and 320 | The phone row changed on purpose and is better. The name wraps now where it was cut. N45 and N46 are what is left. No other change |
| Bucket browser and Quick share at a quota | All ten `browser-*` and all ten `quick-*` at 1440 and 390 | No change. The callouts, the disabled "Upload" and the disabled "Save" are as in review 1, now over real objects |
| Bucket form | `bucket-create`, `edit-readonly`, `edit-readonly-empty`, `create-no-quotas` at 1440 and 390 | The read-only form changed on purpose (N1, N2). The form of a person with `quota:manage` is as it was |
| Overview | `overview`, `overview-member`, `overview-notices` at 1440 and 390 | One word changed on purpose (N21). The bucket table follows N9 |
| Transfers dock | The four `transfers-refused` states and `transfers-multipart` at 1440 and 390 | Two sentences changed on purpose (N3). The multipart row is as it was |
| Create organization | `creation-disabled` and `creation-limit` at 1440 and 390, beside review 1's files | No change. The deferred sentences are still the old ones |
| Instance, People | `people`, `people-below` and `people-override` at 1440 and 390, and `people-override` at 320 and at zoom | The callout changed on purpose (N5). N44 came in with the fix of N19. No other change |
| Instance, Authentication | The three `registration-*` states at 1440, 390 and 320 | No change beyond the full stop of N19 |
| Sign-in | `login-invitation` at 1440 and 390 | No change |
| Activity | `activity` and `activity-default` at 1440 and 390 | The fixture changed (N27). The page did not |

## Summary

The round did what it had to. The one finding that stopped review 1 is closed, the tables hold at every width with names and numbers of real length, the seven refusals of the dock are all on screen in the page's own words, and the two new pages have every state of section 13. Two lines of text are left as conditions, one of them new. Five nits may ride along with the contract round. The parts that wait for the contract and for the new backend are not approved here, and they get a delta review of their own.
