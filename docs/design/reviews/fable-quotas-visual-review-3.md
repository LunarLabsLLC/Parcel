# Organization quotas, visual review 3

Reviewer: Claude Fable 5.2, creative director. Date: 29 Dec 2026. For GitHub issue #26, organization quotas. Against `docs/design/DESIGN.md` 0.31 (`675e24e`): section 15.36, the sections it touches and the capture list of 17.1. This is the delta review that [review 2](fable-quotas-visual-review-2.md) promised for everything it left out on purpose.

Reviewed: branch `feat/quotas-web` at `a4f8ecf`, in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`, with 0.31 and the backend's `faa580a` merged. The captures are in that worktree, in `docs/design/reviews/screens/phase2-quotas-review-3/`. The two files whose time I read were written at 05:29 and 05:40 UTC on 29 Dec 2026, and the times on the pages agree ("as of 05:29", "as of 05:39").

Both branches moved once while I worked. The backend went from `faa580a` to `c80355f`, and the web branch took that commit in and is at `20a3516`. The merge changes no file under `web/`. The 12 `dock-timeout` files were then replaced, at 05:58 UTC, with captures from the real server (N59). Every other file is from `a4f8ecf` on `faa580a` (N61).

New findings are numbered from N52, so that no number of review 1 or 2 is used twice.

## Verdict

**APPROVED, for the build that the files show, on two conditions: N52 and N53 are fixed before the branch merges, and I see ten captures of them again.**

Everything that 0.31 names is built, and all of it is on screen: Running uploads with its list, its dialogs and its states, the operator's "End running uploads", the two events, the deleted objects that still count, the three new refusals of the dock, the `409` in all three quotas dialogs and in the bucket form, the count of projects, and the sentences about the limit of organizations. Most of it is captured from the real server and not from a patched answer (N62). The two conditions of review 2 are closed, and so are its five nits. The sweep found no regression.

The two conditions are both on the new page, and both are about a narrow name column:

- **N52.** On a phone the key of a running upload breaks inside itself: into two lines at 390 and into as many as four at 320.
- **N53.** When "End uploads" fails, every selected row gets its own error box inside the name column. With 201 rows selected that is 201 boxes, and at 320 the box breaks "request" inside the word.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 2 | N52, N53 |
| Nits | 5 | N54 to N58 |
| Captures | 2 | N59, which closed while I worked, and N60 |
| Notes | 3 | N61 to N63 |

**What the approval covers.** The pages of 0.28 to 0.31 as built at `a4f8ecf` on backend `faa580a`, and at `20a3516`, which has the same web app (N61): Usage and quotas, Running uploads, the three quotas dialogs, the quota parts of the bucket form, the bucket list, the bucket browser and Quick share at a quota, the overview, the transfers dock, Activity, Instance, Organizations with its dialogs, Instance, People with the limit dialog, the registration line of Instance, Authentication, and "Create organization". From the captures, and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra or by Opus.

**What the delta check needs.** No full run. Ten files: `running`, `running-senders` and `running-failure` at 1440, 390 and 320 in light, and `running-failure` at 390 in dark. The nits may ride along.

## What was reviewed

2,260 files. 188 states at 1440 by 900, 1024, 768, 390, 320 and at 200% zoom (720 by 450), each in light and dark, which is 2,256. Four lists at compact density at 1440 in light. All are captures of the window. All 121 states of review 2 are there again, and 67 are new.

| Pass | Files | How |
| --- | --- | --- |
| Desktop, light | All 188 states at 1440 | Sheets at 44% to 62% of the content without the sidebar, and crops at full size of the dialogs, the dock, the tooltip, the failed rows and the permission states |
| Phone, light | All 67 new states at 390, and the states of review 2's findings | Sheets at 62% to 80%, and the list at 130% |
| 320 | 8 states in light at 140% to 150%, 12 in dark at 90%, and the states of review 2's findings | Sheets |
| Tablet | 8 new states at 768 in light, `running` and `buckets-mixed` at 1024 in light, and the instance's list at both | Sheets at 60% to 85% |
| 200% zoom | 3 states of Running uploads in light, and the instance's list | Sheet at 85% |
| Desktop, dark | 12 new states at 1440, and the tooltip | Sheet at 50% |
| Compact | All 4 | Sheet at 62% |
| The new `dock-timeout` | 7 of the 12 files: 1440, 1024 and 768 in light, 390 and 320 in light and dark | Sheets at 60% to 100% |
| Source | `web/src/quotas/uploads/Uploads.tsx` and `Uploads.module.css` in full. The parts a finding needed of `web/src/quotas/Figure.tsx`, `Fields.tsx`, `Usage.tsx` and `limits.ts`, `web/src/transfers/queue.ts` and `Dock.tsx`, `web/src/auth/Session.tsx`, `web/src/api/Feedback.tsx`, `web/src/admin/organizations/EndUploads.tsx`, `web/src/storage/browser/Deletion.tsx` and `packages/ui/src/format/index.tsx` | Read at `a4f8ecf` |
| Capture script | `web/tests/quotas/uploads.mjs` and `live.mjs` in full, and the parts of `run.mjs` that take the new states | Read, to know which states are the real server and which are patched answers |

**Not opened.** At 1440 in dark, 175 states. At 390 in dark, all but the few that a finding needed. At 1024, 768, 320 and at zoom, every state that no finding and no new table needed. What I say about dark rests on about 30 files. Dark showed nothing that light did not.

## Review 2, finding by finding

| # | Finding of review 2 | Result |
| --- | --- | --- |
| N40 | The permission state of Instance, Organizations names Moderation | Closed. `organizations-denied`: "Only an administrator of this instance can open Organizations." The name comes from one place for every page of the instance (`Feedback.tsx:78`), as asked |
| N41 | "to it" is missing in the caution for a project or a bucket | Closed. `project-below` and `bucket-below`: "New uploads to it are refused at once, until it uses less." `organization-below` keeps the sentence without the two words (`Fields.tsx:138`) |
| N42 | "Personal" and "Suspended" take a line of their own | Closed at 1440 and 1024, where the tag stands on the line of the name. At 768, 390, 320 and at zoom it stands under the slug, which is right for a column that narrow |
| N43 | The error of a project's buckets is a narrow box | Closed. `usage-buckets-error` at 1440 and 320: the box runs across the row |
| N44 | On People the dot has lost its space | Closed. `people-override`: "1 of 0 · Set for this account" |
| N45 | Three more phrases that break | Closed. "Links closed" is whole at 320, "18 GiB" and "Not counted" stand on two clean lines, and the instance's list at 768 and at zoom has no Objects column, so no number breaks there |
| N46 | The bucket list after the phone fix | Closed. On a phone the control that opens a row leads the name, with "Private" under it. At 1024 "public-documentation-downloads" stands on one line. One rest at 320, see N58 |
| N47 | The reason on a button that is disabled offline | Answered, and better than asked. In a dialog the reason is text beside the button: "Connection lost." (`usage-offline-dialog`, `organizations-offline-dialog`, `people-offline-dialog`, `running-admin-offline`, and `Uploads.tsx:89` for the new dialog). No tip is needed |
| N48 | No capture is from the backend that will merge | Closed for `faa580a`. One commit came after it, see N61 |
| N49 | DESIGN.md 0.30 cites a commit that is gone | Closed in 0.31 |
| N50 | The owner who is not an administrator, and the reader, are the same account | Half closed. The limit of organizations is shown by a second account, Jon Abel, and the rows without names by a third, Lee Morgan, with three real roles (`live.mjs:44` to `57`). `usage-restricted`, `usage-restricted-empty` and `running-denied` are still Mira Okafor with a patched `/me`, see N60 |
| N51 | The panel of a row in the instance's list | Closed. `organizations-details` has the slug in mono under the name, from the real server |

The three things that review 2 did not judge are judged below: N4 and N6 (the limit of organizations), N14 (the count of projects), and everything new in 0.30 and 0.31.

## What 0.31 asks, part by part

| Part | Seen in | Result |
| --- | --- | --- |
| Running uploads, the list | `running`, `running-live`, `running-senders`, `running-partial` | As briefed. "5 uploads hold 1.06 GiB and 4 objects, as of 05:29." above the table. Upload, Holds, Received, Started, Sent with, and no "Last data". The key in mono with the project and the bucket under it, the tag "Part 7", the largest first, "Load more". At 1024 see N54 |
| A name that the answer does not give | `running-no-key`, `running-no-bucket`, `running-no-place`, from a second account with three roles | As briefed. "Upload" over "Web assets / release-artifacts", "Upload" over "Web assets / Not shown", and "Upload" over "Not shown" once. The menu has "Open bucket" only where the project and the bucket are both named (`Uploads.tsx:277` to `282`). Nothing on the row, in its menu or in its dialog tells a deleted bucket from one that the reader may not open |
| "Sent with" | `running-senders`, five real uploads | As briefed, all five: `Signed URL of the key "ci-deploy"`, `The key "ci-deploy" of Mira Okafor`, `The key "backup" of archive`, "Signed URL", and "Mira Okafor" |
| Ending one upload | `running-single`, `running-key`, `running-part`, `running-signed-key` and the three `-dialog` states | As briefed. `End the upload to "release-artifacts"?` and "End this upload?" where the key or the bucket is not named. The sentence about the parts, and "To keep it from starting again, revoke the key "ci-deploy" first." with the prefix in mono, absent where no key sent it. The title takes the whole key, see N55 |
| Ending several | `running-selected`, `running-many`, `running-batch`, `running-batch-dialog`, `running-batch-result`, with 201 real uploads | As briefed. "3 selected · 1.06 GiB", "End 3 uploads?", and 201 ids sent as 200 and 1 (`Uploads.tsx:123` to `131`). On a phone the bar stands at the bottom |
| The results | `running-ended`, `running-batch-result`, `running-already` | As briefed. "Upload ended. Its 1 MiB is free within a minute.", "201 uploads ended. Their 201 MiB is free within a minute." and "2 uploads ended. 1 had ended already." The fourth, "That upload had ended already.", is in the source (`Uploads.tsx:35`) and in no capture |
| The states of section 13 | `running-loading`, `-refreshing`, `-error`, `-partial`, `-denied`, `-pending`, `-suspended`, `-offline`, `-empty`, `-empty-held` | As briefed. The empty page has both sentences where room is still held, from a real unfinished part. Permission denied names `quota:manage`. The failure of "End uploads" is N53 |
| The phone | The Running uploads states at 390 and 320 | The parts are right: the key with its place and Holds, the rest in the opened row, the bar at the bottom, the dialog as a sheet. The key itself is N52 |
| The operator's "End running uploads" | `running-admin`, `-many`, `-empty`, `-ended`, `-error`, `-offline` | As briefed. The marker of the instance, `End the running uploads of "Acme"?`, "5 uploads hold 15 MiB and 5 objects of what Acme is allowed.", "Close" alone where there is none, and "Ended 1 upload of Acme. Its 1 MiB is free within a minute." No name of a project, a bucket or a key, and the script checks that (`uploads.mjs:174`, `live.mjs:91`). "No upload of Acme was running any more." is in the source (`EndUploads.tsx:34`) and in no capture |
| The two events | `running-activity` | As briefed. "Ended upload" with the key by Mira Okafor, and "Ended 1 running upload" by "Instance operator". The details have the bucket, what was held, what arrived and when it started |
| Deleted objects that still count | `usage-deleted`, `usage-deleted-tooltip`, `organizations-deleted`, `operator-deleted` from the real server, and `usage-deleting` | As briefed. "8 KiB of 500 GiB" with 4 KiB stored and 4 KiB deleted, the line "4 KiB of deleted objects still count.", three figures in the tooltip, and "8 KiB: 4 KiB stored, 0 B held by uploads and 4 KiB deleted, still counted" under "Uses now". The lighter part of the bar is too small to see with these numbers. The source gives it held plus deleted (`Figure.tsx:38`). The tooltip is N56 |
| "A deleted object frees its room after about five minutes." | The `browser-`, `quick-` and `list-` states, `usage-storage`, `usage-last-mark`, `dock-storage`, `deleted-full`, `object-full` | As briefed. It stands at a storage quota in the callout, in the owners' callout, in the dock and after a deletion ("Deleted 1 object. Its room is free after about five minutes."), and never at an object quota. One sentence in one place (`limits.ts:19`) |
| The dock | `dock-owner`, `dock-operator`, `dock-timeout`, `dock-storage` and `dock-replacement`, all from the real server | As briefed, all five sentences, and "Retry" stays. The first three come from a real answer whose code the script reads (`live.mjs:219` to `220`). See N59 |
| `409` `quota_changed` | The seven `-conflict` states and `operator-changed`, all from the real server | As briefed. "Not changed. The storage quota of Acme was changed to 185 GiB while this dialog was open.", and for both kinds "was removed" and "was changed to 85,000 objects", one sentence each. The fields keep what was typed, and the second try goes through (`uploads.mjs:73` to `79`) |
| `project_count` | `usage-paged`, `usage-projects`, `usage-restricted`, `usage-restricted-empty` | As briefed. "Projects 5" over three loaded rows, and "No projects to show." for a reader who reaches none. N14 of review 1 is closed |
| The limit of organizations | `creation-at`, `creation-above`, `creation-disabled`, `creation-limit`, the three `creation-refused` states, `people-below` | As briefed. "delete 2 of them" above the limit, "ask the operator of localhost:4321" alone at a limit of 0, the sentence about an organization that counts after you left it, and the server's three endings in the form. "delete" is plain text. N4 and N6 of review 1 are closed. One word is N57 |

## Should fix

### N52. On a phone the key of a running upload breaks inside itself

`running`, `running-senders`, `running-batch`, `running-details` at 390 and 320, light and dark.

At 390 a key takes two lines and breaks where the line ends: "builds/app-" over "4.2.0.zip", "video/intro" over ".mp4", "avatars/7f3" over "a.png". At 320 it takes three or four lines of five to seven letters: "builds", "/app-", "4.2.0.", "zip", and "frames", "/rende", "r-060.", "png". A row is about 115 px tall, and the list of 201 uploads is 201 such rows.

There are three causes, and the first two are the ones to fix:

- **The key gets about 45 px at 320.** The control that opens the row takes 48 px before the key. After the key there are about 60 px with nothing in them before the number, because the Holds column is far wider than "100 KiB".
- **The name cell has two left edges.** The key starts 48 px to the right of the caption, the tag and the details under it. It shows at 390, at 768 and at zoom as well. On Usage and quotas the lines under a name start at the indent of the name.
- **Below 400 px the key wraps anywhere on purpose** (`Uploads.module.css:49` to `56`). Section 9 has "Long keys and digests truncate in the middle", and 0.31 has "the key in mono, cut in the middle as every key is".

**Fix:** room first. The lines under the key take the indent of the key, so the cell has one edge. The Holds column takes what its number needs. That gives the key about 110 px at 320 and about 180 px at 390. Then the key takes at most two lines, breaks after a slash before it breaks inside a name, and is cut in the middle beyond that, as the name on an object's page is. A phone has no tooltip, so the opened row shows the whole key as its first line.

### N53. A failed "End uploads" writes its error into every selected row

`running-failure`, all widths, light and dark.

Three uploads are selected, the request fails, and each of the three rows gets a box "Parcel could not finish this request." inside the name column, under the caption (`Uploads.tsx:242` to `244`). The box is about 205 px wide at 1440 and wraps to two lines. At 390 it wraps to three. At 320 it is seven lines: "Parcel", "could", "not", "finish", "this", "reques", "t."

One request failed, and the page says so once for each row. The page sends up to 200 ids at a time. With 201 rows selected and a first request that fails, 201 rows get the box.

Section 12.2 has the rule since 0.22: a row's reason "runs under the whole row at the full width of the table" and "never stands inside a column". This is N43 of review 2 again, on the new page. It was fixed there for the buckets of a project.

**Fix:** one error for one request. For a selection, the box stands once above the table, beside "3 selected". The selection stays, as it does now, so "End uploads" is the way to try again. For one row from its menu, the box runs under the whole row at the width of the table.

## Nits

### N54. At 1024 the name has the narrowest column

`running` at 1024, light.

"video...ntro.mp4" is cut in the middle beside the tag "Part 7", and "Web assets / release-artifacts" breaks after "release-". To the right, Holds, Received and "Sent with" have more room than their longest value needs: "Sent with" has 26% of the table for `Signed URL of the key "ci-deploy"` (`Uploads.tsx:248` to `267`). It is N10 and N46 once more.

**Fix:** the spare room of the figure columns goes to the name at 1024.

### N55. The title of the dialog has the whole key and no limit

`running-key`, `running-single`, `running-part`, `running-signed-key`.

0.31 has `End the upload of "app-4.2.0.zip"?`, the last part of the key. The build has `End the upload of "builds/app-4.2.0.zip"?` (`Uploads.tsx:53` to `59`). The whole key is the better title here. Two uploads of "index.html" differ by their folder alone, and the folder is what tells them apart. I take it into the brief.

What is missing is the limit. A key may be 1,024 bytes long, and the title takes all of it.

**Fix:** the whole key, cut in the middle at 48 characters, as section 9 does it for a name in a title.

### N56. The tooltip of a bar covers the figure it explains

`usage-deleted-tooltip` at 1440 and 390, light and dark.

The tooltip opens above the bar. It lies on "8 KiB of 500 GiB" and reaches over the label of the next figure. So the three parts are on screen and their sum is not.

**Fix:** it opens under the bar, or beside it at desktop width.

### N57. "delete one of them" for a person who created one organization

`creation-at`.

"You created 1 organization that still exists, and your limit is 1. To create another, delete one of them or ask the operator of localhost:4325." (`Session.tsx:76` to `82`.) The brief wrote the sentence for five organizations and gave no singular. The build has the singular for "organization that still exists" and not for the advice.

**Fix:** "delete it" where `created` is 1. 0.32 will say so.

### N58. At 320 a bucket's name still breaks inside a word

`buckets-mixed` at 320.

"public-documentation-downloads" stands on four lines: "public-", "documentati", "on-", "downloads". The breaks at the hyphens are right. The one inside "documentation" comes from a name column of about 110 px. It is the rest of N46 and the same cause as N52: the control before the name, and a figure column that keeps more room than its number needs.

**Fix:** with N52, the same two steps for this table.

## Captures

### N59. `dock-timeout` was a patched answer, and is the real server now

`dock-timeout`, all widths. Closed while I worked.

The first 12 files showed the patched dock with eleven rows. The lead replaced them after the backend's fix was merged. The new files show one row on an empty bucket: "slow.zip", "Failed", "release-artifacts · 4 MiB of 4 MiB", then "Too little data arrived, so Parcel ended this upload. Check the connection and try again.", then "Retry" and "Remove". It is the brief's sentence, it holds at 1440, 1024, 768, 390 and 320, and in dark the callout keeps its contrast.

What tells me it is the real server: "slow.zip" exists only in the real case of the script, which reads the code `upload_timeout` from the answer before it takes the picture (`live.mjs:193` to `222`). That the status is `408` and comes after about a minute I have from the lead and from the message of `c80355f`. No picture can show it.

Two things are left, and neither needs a capture from me:

- **The script still takes `dock-timeout` from the patched dock** (`run.mjs:696`) and saves the real case as `dock-slow` (`live.mjs:222`). The next full run would put the patched picture back under this name. The two names should swap, or the patched one should go.
- **"4 MiB of 4 MiB" stands beside "Too little data arrived".** The number is what the browser handed over (`Dock.tsx:149`), not what the server received. How the run makes the upload stall I did not read, because it is outside the web app. On a real slow line the number may also run ahead of what arrived. I ask for no change in #26. The line of a failed row gets a look in the dock's next brief.

### N60. Five things in the patched states that the real server would not send

None of them changes a judgement. They are for the next run.

- **The prefix of a key is "build"** (`uploads.mjs:211`). In `running-key`, `running-part` and `running-many` the sentence reads `revoke the key "backup" build first`, and the prefix looks like a word of the sentence. The real states have `pcl_kpf2jlsb5nb7`, and there the mono reads as a value.
- **The first row could not exist.** It has received 6 KiB of 1 GiB since 04:58, and the page is "as of 05:29" (`uploads.mjs:207`, `:213`). The server ends an upload that sends less than 1 MiB in 5 minutes.
- **The line above the table does not follow the rows.** In `running-already` it still reads "5 uploads hold 1.06 GiB and 4 objects" over the two rows that are left, because the patched total never changes (`uploads.mjs:227` to `239`).
- **The dock has a row for `too_many_uploads`,** in `transfers-refused-11`, with "This link is receiving 4 uploads already." (`run.mjs:621` to `624`). The server's limit is 3. 0.31 says the dock has no row for this code, because it sends with the session and not through a signed URL. The build lets the server's sentence through if the code ever comes (`queue.ts:109`), which is a fair net and needs no change. The patched row should go, or say 3.
- **`running-denied` tells Mira Okafor to ask Mira Okafor.** It is N50 of review 2: the reader is the owner's account with a patched `/me`. Lee Morgan exists in the live run now and can take this state and the two `usage-restricted` states.

## Notes

### N61. Both branches moved by one commit, and the approval stands

All captures but `dock-timeout` are from `a4f8ecf` on `faa580a`. While I worked, `feat/org-quotas` went to `c80355f`, "fix(quotas): answer silent and slow senders in time", and `feat/quotas-web` merged it as `20a3516`.

I read the commit outside its tests. It changes when the server answers a sender and with which status: a sender that is silent but still connected gets `408` where it got `499`, or `500` over S3, and a sender that is slow or was ended gets its answer within five seconds. It changes no field of the contract, no code and no sentence that a page shows. The merge changes ten files, none of them under `web/`. So the pages of `20a3516` are the pages of the captures.

### N62. What is the real server, and what is a patched answer

| From the real server | Patched |
| --- | --- |
| `running-empty`, `running-live`, `running-single`, `running-ended`, `running-activity` (`uploads.mjs:147` to `187`) | `running`, `running-partial`, `running-refreshing`, `running-details`, `running-part`, `running-key`, `running-selected`, `running-many`, `running-failure`, `running-pending`, `running-already` (`uploads.mjs:188` to `318`) |
| `running-senders`, `running-signed-key`, the three states without names and their dialogs (`live.mjs:23` to `134`) | `running-loading`, `running-error`, `running-offline`, `running-suspended`, `running-denied` |
| `running-batch`, `running-batch-dialog`, `running-batch-result`, with 201 uploads (`live.mjs:136` to `163`) | `running-admin-error`, `running-admin-offline` |
| `running-empty-held`, with a real unfinished part (`live.mjs:165` to `180`) | `usage-deleting`, `usage-restricted`, `usage-restricted-empty` |
| `running-admin`, `running-admin-many`, `running-admin-empty`, `running-admin-ended`, `organizations-details` | The six `transfers-refused` states (`run.mjs:597` to `702`) |
| `dock-owner`, `dock-operator`, `dock-timeout`, `dock-storage`, `dock-replacement` (`live.mjs:181` to `252`) | |
| `deleted-full`, `usage-deleted`, `usage-deleted-tooltip`, `organizations-deleted`, `operator-deleted`, `object-full` (`live.mjs:253` to `286`) | |
| The seven `-conflict` states and `operator-changed` (`uploads.mjs:29` to `80`, `run.mjs:366` to `384`) | |
| `creation-at`, `creation-above`, `creation-limit`, `creation-disabled`, the three `creation-refused` states | |

The capture list of 17.1 asks for the real server for every part of 0.31. All of it is there. The patched states of Running uploads are the states of section 13 and the dialogs over a list with more shapes, and each of their sentences is also in a real state.

### N63. What the build has and the brief does not, and I take as it is

- The plural of the dialog: "The 3 uploads stop within a minute, and the 1.06 GiB they hold are free then.", "Multipart uploads keep the parts that are finished. Abort them under "Unfinished uploads".", and `revoke the keys "ci-deploy", "backup" first`.
- "Connection lost." as text beside a disabled button in a dialog (N47).
- "Ask Mira Okafor for `quota:manage` access." on the permission state, with the owner's name.
- "1 GiB" where the brief's mock has "1.0 GiB". The page uses the one formatter of the app, which is right.
- The whole key in the title of the dialog (N55).

Three notes of review 1 stand as they were: the link "How to limit storage" (N29), the `*-changed` states are a patched `422` (N30), and a disabled primary button in dark reads as plain text (N32).

## Regression sweep

| Page | Compared | Result |
| --- | --- | --- |
| Usage and quotas | All 29 states of review 2 at 1440, and the states of its findings at 390 and 320 | Three changes on purpose: the link "Running uploads" under "Held by uploads" for a person with `quota:manage`, "End running uploads" and the sentence about deleted objects in the owners' callout, and the count beside "Projects". A reader has the words without the link (`usage-last-reader`). No other change |
| The three quotas dialogs | The `-above`, `-below`, `-changed`, `-empty`, `-old` and `-invalid` states at 1440 | "to it" came in (N41). No other change |
| Bucket list | `buckets-mixed` and both `list-` states at 1440, 1024, 390, 320 and compact | The callout has the new sentence at a storage quota. N58 is what is left of N46 |
| Bucket browser and Quick share at a quota | All ten `browser-` and all ten `quick-` states at 1440 | The new sentence stands where the quota is storage and is absent where it is objects. No other change |
| Bucket form | `bucket-create`, `edit-readonly`, `edit-readonly-empty`, `create-no-quotas` at 1440 | No change |
| Overview | `overview`, `overview-member`, `overview-notices` at 1440 | No change |
| Transfers dock | The six `transfers-refused` states and `transfers-multipart` at 1440, two of them at 390 | The storage rows have the small sentence under them. Eleven rows now, of which seven are those of review 2 |
| Create organization | `creation-disabled` and `creation-limit` at 1440 | The sentences changed on purpose (N4, N6) |
| Instance, Organizations | All 24 states of review 2 at 1440, the list at 1024, 768, 390, 320 and compact | The menu has "End running uploads". The tags moved (N42). "Uses now" names its parts. No other change |
| Instance, People | The nine `people` states at 1440 | The dot has its space (N44), and the dialog says "created 1 organization that still exists". No other change |
| Instance, Authentication | The three `registration-` states at 1440 | No change |
| Sign-in | `login-invitation` at 1440 | No change |
| Activity | `activity` and `activity-default` at 1440 | No change. The two new events are in `running-activity` |

## DESIGN.md

0.32 takes what this review decided:

- The phone row of Running uploads: one left edge, a key of at most two lines that breaks after a slash and is then cut in the middle, and the whole key in the opened row (N52).
- A request that fails for a selection says so once above the table (N53).
- The title of the dialog has the whole key, cut in the middle at 48 characters (N55).
- "delete it" where one organization was created (N57).
- The plural sentences of the dialog, and the reason of a button that is disabled offline as text in a dialog (N63, N47).

## Summary

The contract round is built as briefed, and most of it is proven against the real server: five kinds of sender, rows that hide their names from a real second account, 201 uploads ended in two requests, a quota changed under an open dialog, and deleted objects that still count. Review 2's conditions and nits are closed. Two things on the new page are left as conditions, both about the name column where it is narrow: a key that breaks inside itself on a phone, and an error that is repeated in every selected row. Five nits and the capture notes may ride along. The dock's timeout came from the real server while I worked. I need ten files to close the conditions.

## Delta 1

29 Dec 2026. A check of the two conditions, from ten new captures and from the source.

### Verdict

**APPROVED. N52 and N53 are closed, and the approval has no condition left.**

On a phone no key breaks inside a name any more, the name cell has one left edge, and the number has no empty room before it. A failed "End uploads" says so once, above the table, and the rows stay selected.

The five nits are changed in the source as well. No new capture shows them, and I did not ask for one. Two states that the fix added are in the script and in no file (N64). They come with the next full run and do not hold the merge.

This is the design review only. It does not stand for a review by Astra or by Opus.

### What was reviewed

- **Captures.** The ten files I asked for, in `docs/design/reviews/screens/phase2-quotas-review-3/` of the web worktree: `running`, `running-senders` and `running-failure` at 1440, 390 and 320 in light, and `running-failure` at 390 in dark. They were written at 06:19 UTC on 29 Dec 2026, and the pages say "as of 06:17". I opened all ten, at 100% to 150%. The other 2,250 files are those of the review above, and I did not open them again.
- **Source.** `feat/quotas-web` at `181e259`, "fix(web): fit upload keys and show one error per failed action", one commit after `20a3516`, 12 files. I read the whole change. The backend branch is at `4ebcb92`, one commit after `c80355f`. That commit adds a review document and no code.
- **Not seen.** `running` at 1024, the tooltip, `creation-at`, the bucket list at 320, the failure of one row, a long key, and the patched dock under its new name. The folder has 2,260 files as before, with no new name among them.

### The two conditions

| Finding | Result | What shows it |
| --- | --- | --- |
| N52. On a phone the key breaks inside itself | Closed | At 390 all eight keys of the two lists stand on one line: "builds/app-4.2.0.zip", "video/intro.mp4", "archive/export.tar". At 320 a key takes two lines at most and breaks after the slash: "builds/" over "app-4.2.0.zip", "avatars/" over "7f3a.png", "archive/" over "export.tar". "video/intro.mp4" and "photos/park.jpg" fit on one. The key, the tag "Part 7", the place and the lines of an opened row start at one edge, and the control that opens the row has a column of its own. "100 KiB" stands right beside the name cell. A row at 320 is about 85 px tall where it was about 115 |
| N53. A failed "End uploads" writes its error into every selected row | Closed | At 1440 one box, "Parcel could not finish this request.", stands beside "3 selected · 1.06 GiB", "End uploads" and "Clear selection". No row has a box, and the three rows are still selected. At 390 and 320 the box is one line above the table, in light and in dark. The script now fails if a box is inside the table or if the selection is lost (`uploads.mjs:289` to `290`) |

Three remarks, none of which asks for a change:

- **The cut of a long key is in the source and not in a file.** The keys of the captures are short. The folder and the name are two parts, and each is cut in the middle by the component that cuts every key (`Uploads.tsx:28` to `37`). An opened row shows the whole key on as many lines as it needs (`Uploads.module.css:88` to `92`). The script tries a key of more than 100 characters at 320 and checks that it takes two lines at most, that the table does not scroll sideways, and that the opened row cuts nothing (`uploads.mjs:330` to `345`). It takes no picture of it. See N64.
- **On a phone the box is at the top of the screen and "End uploads" at the bottom.** Both are in view in the captures. It reads well enough.
- **The first row of `running` is still the upload that could not exist:** 6 KiB of 1 GiB since 05:47, as of 06:17. It is N60, and N60 was not part of this fix.

### The nits and the capture notes

| Finding | Result | What shows it |
| --- | --- | --- |
| N54. At 1024 the name has the narrowest column | Changed, not seen at 1024 | The name takes the free room, the three figure columns are as wide as their content, and "Sent with" keeps 26% (`Uploads.module.css:1` to `4`). At 1440 the table reads as before, with "video/intro.mp4" whole beside "Part 7" |
| N55. The title has no limit | Changed, not seen | The title takes the whole key, cut in the middle at 48 characters (`Uploads.tsx:65`, `packages/ui/src/format/index.tsx:63` to `66`). The dialog of a moderation case uses the same function now, which is the right place for it |
| N56. The tooltip covers its figure | Changed, not seen | It opens under the bar (`packages/ui/src/feedback/States.tsx:151`) |
| N57. "delete one of them" | Changed, not seen | "delete it or ask the operator" where one organization was created (`Session.tsx:80` to `84`). The script waits for the sentence (`run.mjs:476`) |
| N58. A bucket's name at 320 | Changed, not seen | The figure column takes 35% where it took 38%, and the two cells lose the padding between them (`packages/ui/src/table/Table.module.css:162`, `:186` to `:191`) |
| N59. The names of the two dock captures | Closed in the script | The real case writes `dock-timeout` (`live.mjs:222`) and the patched dock writes `dock-timeout-fixture` (`run.mjs:697`). The folder has no `dock-timeout-fixture` file yet |
| N60. Five things in the patched states | Open, as it was | The prefix is still "build" (`uploads.mjs:211`). Fixtures only. They do not block |

### N64. Two states of the fix are in the script and in no file

- **The failure of one row.** When "End upload" from a row's menu fails, the box runs under the whole row (`Uploads.tsx:263` to `267`, `Uploads.module.css:27` to `41`). The script has the state, `running-row-failure`, and checks that the box is nearly as wide as the table (`uploads.mjs:322` to `329`). No file of that name is in the folder.
- **A long key at 320,** closed and opened. The script builds it and checks it, and takes no picture.

**Wanted:** with the next full run, `running-row-failure` at 1440 and 320 in light, and two pictures of the long key at 320, one closed and one opened. That run also writes `running` at 1024, the tooltip, `creation-at`, `buckets-mixed` at 320 and `dock-timeout-fixture`, and I look at those then. None of it holds the merge.

### What this delta does not cover

The lead tells me that security review 2 will make the server leave out the sender and the details of the key for a custom role that cannot read members or keys. Those fields will then be null for such a reader. The page as approved here shows them for everyone with `quota:manage`. When the contract lands, "Sent with" and the sentence about the key in the dialog need the same "Not shown" as a project or a bucket has. 0.32 takes it, and the pages get a look of their own then.
