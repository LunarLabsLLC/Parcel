# Organization quotas, visual review 4

Reviewer: Claude Fable 5.2, creative director. Date: 29 Dec 2026. For GitHub issue #26, organization quotas. Against `docs/design/DESIGN.md` 0.32 (`5b7ac93`): section 15.36 and the capture list of 17.1. This is a delta review. [Review 3](fable-quotas-visual-review-3.md) and its Delta 1 approved the pages as built at `181e259`, and this one covers what changed since.

Reviewed: branch `feat/quotas-web` at `3b23ef9`, "fix(web): respect upload visibility and explain quota delays", in the worktree `t3-5e2ee9f8-e30f816ed5cbf91a`. It has 0.32 and the backend's `e182f30` merged. The captures are in that worktree, in `docs/design/reviews/screens/phase2-quotas-review-4/`. They were written between 11:26 and 11:32 UTC on 29 Dec 2026, and the pages say "as of 11:20", "11:21", "11:27" and "11:31". The commit is from 11:38 UTC, so the files show the working tree that became it. Every sentence that I checked on a capture is the commit's.

New findings are numbered from N65, so that no number of reviews 1 to 3 is used twice.

## Verdict

**APPROVED. No condition.**

0.32 is built as written, and the part that matters most is on screen from the real server: four readers of "Running uploads" with four sets of permissions, each with the cells that the table of 0.32 gives them. A reader who may not read members gets no name of a person. A reader who may not read keys gets a key by its name alone, in the cell and in the dialog. "Not shown" stands only where the answer has neither. The sentences with the hour and the new sentence for an upload that took too long are in every place that 0.32 names. What review 3 left unseen is seen now, and N54 to N58 and N64 are closed.

Three nits are new, and none is on the path of a task. One thing about captures needs your decision and not mine: this run has no tablet width (N68).

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 0 | |
| Nits | 3 | N65 to N67 |
| Captures | 1 | N68 |
| Notes | 3 | N69 to N71 |

**What the approval covers.** The changes of 0.32 as built at `3b23ef9` on backend `e182f30`: "Running uploads" for a reader who gets no sender or a key without its prefix and its owner, the dialog's sentence about the key, the sentence about deleted objects with the hour in the two callouts, the dock, the result of a deletion and a refused replacement, and the dock's sentence for `408` `upload_timeout`. And the fixes of N52 to N58 of review 3. From the captures, and from the source where a capture cannot show a thing. It is the design review only. It does not stand for a review by Astra or by Opus, and security re-check 3 of the backend is still running.

## What was reviewed

510 files, 85 states. Each state is at 1440 by 900, 390 by 844 and 320 by 780, in light and dark. `running` is also at 1024 in both, and `running-long-open` is at the two phone widths only. All are captures of the window. 68 states were in review 3's folder under the same name, and 17 are new.

| Pass | Files | How |
| --- | --- | --- |
| The readers of "Running uploads", light | Owner, members only, keys only, neither with three reaches of projects, and the row without sender and key: 7 lists at 1440, 6 at 390, 4 at 320 | Full size |
| Their dialogs, light | 6 for one upload, 2 for a selection, the patched one with one prefix of two, and the long title, at 1440 | Crops at full size |
| What review 3 left unseen | `running` at 1024, `running-row-failure` and `running-failure` at 1440 and 320, `running-long` at 1440, 390 and 320, `running-long-open` at 390 and 320, the tooltip at 1440, 390 and 320, `creation-at` at 1440 and 320, `buckets-mixed` at 320 | Full size, and the long key at 300% |
| The new sentences, light | `dock-timeout`, `dock-timeout-fixture`, `dock-storage`, `dock-replacement`, `storage-full`, `deleted-full`, `deleted-many`, `usage-owner-full`, `object-full` at 1440 and at one or both phone widths | Full size |
| Dark | 8 files at 1440, 9 at 390 and 4 at 320, of the lists, the dialogs, the dock, the callouts and the tooltip | Full size |
| Sweep | The other 50 states at 1440 in light | Sheets at 60% |
| Compare | All 410 files that review 3's folder has under the same name | By pixel, with the share and the rows that differ |
| Source | The whole change from `181e259` to `3b23ef9` under `web/src`: 7 files | Read |
| Capture script | The changes to `web/tests/quotas/live.mjs`, `run.mjs` and `uploads.mjs` | Read, to know which states are the real server |

By my count I opened 96 files at full size, of which 21 are dark, and 50 more at 60%.

**Not opened.** At 1440 in dark, 76 states. At 390 and 320, every state of the sweep that no new sentence needed. For those the compare stands in: where a file differs from review 3's, it differs in the same rows in dark as in light. The two exceptions are `running` and `running-failure` in dark, where review 3's folder still had the files from before Delta 1.

**The real server and patched answers.** From the real server: every reader's list and dialog, `running-senders`, `running-signed-key`, the three `running-batch` states, `running-empty-held`, `dock-owner`, `dock-operator`, `dock-timeout`, `dock-storage`, `dock-replacement`, `storage-full`, `deleted-full`, `deleted-many`, `object-full`, `usage-deleted`, `usage-deleted-tooltip`, `usage-owner-full` and `creation-at` (`live.mjs`). Patched answers on the real app, as N62 of review 3 has them: the 13 other `running` states, the 13 other `usage` states, the `browser`, `quick`, `list` and `transfers` states, `buckets-mixed` and `dock-timeout-fixture`. Among the readers' states only `running-mixed-prefixes-fixture` is patched. The server hides the prefix of every key or of none, so one dialog with a prefix beside a key without one cannot come from it.

## What 0.32 asks, part by part

| Part of 0.32 | Result | What shows it |
| --- | --- | --- |
| A reader with every permission | As 0.31 | `running-senders`: `Signed URL of the key "ci-deploy"`, `The key "ci-deploy" of Mira Okafor`, `The key "backup" of archive`, "Signed URL", "Mira Okafor" |
| `member:read` without `api_key:read` | Built | `running-members`: `Signed URL of the key "ci-deploy"`, `The key "ci-deploy"`, `The key "backup"`, "Signed URL", "Mira Okafor". No owner, and no "of" |
| `api_key:read` without `member:read` | Built | `running-keys`: `The key "ci-deploy"`, `The key "ci-deploy" of Mira Okafor`, `The key "backup" of archive`, "Not shown", "Not shown" |
| Neither | Built | `running-no-key`, `running-no-bucket`, `running-no-place`: `The key "ci-deploy"` twice, `The key "backup"`, "Not shown" twice |
| "Not shown" in `text-secondary` | Built | It is lighter than a key beside it, in light and in dark, and the same tone as "Not shown" under "Upload" |
| The page takes no owner from another field | Built | In `running-members` the third upload is sent with a key of the service account "archive". By the server's code at `e182f30`, `sent_by` has that name for this reader. The cell reads `The key "backup"`. This is question 55 of section 16.4 on screen: whatever the re-check decides, the page needs no change |
| Without `sent_by`, no "Signed URL of the key" | Built | The first row of `running-keys` and of the three states without both |
| The dialog names a key without a prefix by its name | Built | `running-members-dialog` and the three dialogs without both: `revoke the key "ci-deploy" first.` `running-keys-dialog` has the prefix in mono after the name |
| Several keys, each with its prefix or none | Built | `running-keys-many`: two names, two prefixes. `running-no-place-many`: `revoke the keys "ci-deploy", "backup" first.` The patched state has one prefix of two |
| No sentence about a key without a key | Built | `running-hidden-sender-dialog`: the first paragraph and the buttons. The script fails on "Not shown" or "revoke" in it (`live.mjs:163`) |
| The opened row on a phone | Built | "Sent with · The key "ci-deploy" of Mira Okafor" and "Sent with · Not shown", at 390 and 320 |
| Such a row is whole | Built | "End upload" in the menu, a selection of two and its dialog, for the reader with the least |
| The sentence about deleted objects, with the hour | Built | The callout of a bucket (`storage-full`, the `browser`, `list` and `quick` states), the owners' callout in `caution` and in `danger` (`usage-attached`, `usage-owner-full`, `usage-over`), a refused row of the dock (`dock-storage`, `transfers-multipart`). An object quota has none (`object-full`, `usage-objects`, the object rows of `transfers-refused-3` and `transfers-refused-5`) |
| The result of a deletion | Built | The toast "Deleted 1 object. Its room is free after about five minutes, or up to an hour if someone is downloading it." and the dialog "Deleted 2 objects" with "Their room ... downloading them." |
| A refused replacement | Built | `dock-replacement`: the two sentences, the second with the hour |
| `408` `upload_timeout` | Built | `dock-timeout`, from the real server: "This upload took too long, so Parcel ended it. Check the connection and try again." The row no longer argues with "4 MiB of 4 MiB" above it |
| A second part below 5 MiB | Nothing to build | The dock has no row for it (`web/src/transfers/queue.ts`), as 0.32 says |
| The title with the whole key, cut at 48 | Built | `running-long-dialog`: `End the upload of "release-archives/linux-...aaaaaaa-linux-x64.tar.gz"?` on two lines |
| The plural sentences | Built | `running-many`, `running-keys-many`, `running-batch-dialog` |
| One error for one failed request | Built | `running-failure`: one box beside "3 selected", and the rows stay selected. `running-row-failure`: one box under the whole row, at the width of the table, at 1440, 390 and 320 |
| The phone row | Built | One left edge, the control in a column of its own, "Holds" as wide as its number, a key of two lines at most, and the whole key in the opened row |
| The tooltip under its bar | Built, with N65 | `usage-deleted-tooltip`: "8 KiB of 500 GiB" stays in view at all three widths |
| The name column with the spare room | Built | `running` at 1024: "video/intro.mp4" whole beside "Part 7", and "Web assets / release-artifacts" on one line |
| "delete it" | Built | `creation-at`: "You created 1 organization that still exists, and your limit is 1. To create another, delete it or ask the operator of localhost:4323." |

Not in this run, and unchanged in the source since review 3: the permission state with "Ask Mira Okafor for `quota:manage` access.", and "Connection lost." as text in a dialog.

## Review 3, finding by finding

| Finding | Result | What shows it |
| --- | --- | --- |
| N54. At 1024 the name has the narrowest column | Closed | `running` at 1024, light |
| N55. The title has no limit | Closed | `running-long-dialog`, light and dark |
| N56. The tooltip covers its figure | Closed | The figure is free at 1440, 390 and 320. What is left is N65 |
| N57. "delete one of them" | Closed | `creation-at` at 1440 in light and dark, and at 320 in light |
| N58. A bucket's name at 320 | Closed | `buckets-mixed` at 320: "public-", "documentation-", "downloads". Every break is at a hyphen |
| N59. The names of the two dock captures | Closed | `dock-timeout` has one row from the real server, and `dock-timeout-fixture` has the ten patched rows |
| N60. Five things in the patched states | Four closed | The prefix reads `pcl_7bd785f9326a`. The first row has received 24 MiB. The line above the table follows the rows. The row for `too_many_uploads` is gone. `running-denied` is not in this run |
| N64. Two states in the script and in no file | Closed | `running-row-failure` in six files, and `running-long` closed and opened |

## Nits

### N65. At 1440 the tooltip of the bar lies on the sidebar

`usage-deleted-tooltip` at 1440, light and dark.

The tooltip opens under the bar, as 0.32 asks. It is centred on the bar and wider than it, so its left end reaches about 56 px over the sidebar and covers "Ctrl K" of the search row. At 390 and 320 it starts at the left edge of the bar and stays in the page.

**Fix:** it starts at the left edge of the bar at every width.

### N66. "Not shown" breaks between its two words

`running-hidden-sender` at 320, light and dark.

The opened row reads "Sent with · Not" and "shown" on the next line. At 390 it is on one line.

**Fix:** the label does not wrap inside itself. It moves to the next line whole.

### N67. A gap after the ellipsis of a cut key

`running-long` at 390, light.

"release-archives/linu... -29/" and "production-aaa... -x64.tar.gz" have a gap of about one letter between the ellipsis and the end. At 320 there is none: "release-arch...-29/". The page draws one ellipsis character where I write three dots.

**Fix:** the end follows the ellipsis directly at every width.

## Captures

### N68. This run has no tablet width

The files are at 1440, 390 and 320. One state, `running`, is at 1024 as well, in light and dark. Nothing is at 768.

`AGENTS.md` asks for desktop, tablet and phone widths. Review 3 saw these pages at 1024 and 768 at `181e259`. Since then seven source files changed, and I read all of the change: it puts other words into cells and sentences that were there, and it adds no element and no rule of layout. The new cells are shorter than the longest that review 3 saw at 768. The longer sentences stand in callouts, in the dock and in a toast, which wrap freely, and they hold at 1440 and at 320. So I see no way for 768 to break where both ends hold, and I approve.

That is a judgement and not a capture. If you read the rule by its letter, six files close it: `running-keys`, `storage-full` and `dock-replacement` at 768, in light and dark.

## Notes

### N69. A role with `quota:manage` and without `bucket:read` has no way to the page

`running-members`, `running-keys`, `running-no-place`, `running-hidden-sender`.

The sidebar of these readers has no row "Usage and quotas": Alex Kim has "Security" alone. The row needs `bucket:read` (`web/src/shell/Shell.tsx:136`), and so does `GET /orgs/{org}/usage` in the contract. The way in of 0.31 is the link under "Held by uploads" on that page. So such a reader opens "Running uploads" by its address only, nothing in the sidebar is marked, and the breadcrumb "Usage and quotas" leads to a page that they may not read.

The build follows the brief, and the roles are those of the test, with `org:read`, `quota:manage` and one more permission. No built-in role is like that. It is a gap of the brief, which wrote the way in for owners and admins. It does not hold #26. See "DESIGN.md" below.

### N70. A quick share at 320 shows the focus ring beside its reason

`quick-member-bucket-bytes` and `quick-owner-bucket-bytes` at 320.

The ring of the text field runs down both sides of "The storage quota of release-artifacts is reached.", so the reason reads as if it stood inside the field. The file of review 3 shows the same, so it is not from this round. The callout above is two lines longer now, which moves the field and changes nothing else. It belongs to the sheet of Quick share and can go with its next change.

### N71. What the build has and the brief does not, and I take as it is

- **A key of two lines is cut once in each line.** At 320, "release-arch...-29/" over "produ...-x64.tar.gz". Section 7.3 has one ellipsis for a key. Here each line keeps its start and its end, the folder and the name, and that tells more than one cut would.
- **The toast after a deletion is three lines** at 1440 and at 390, with "it." alone on the third. It is the price of a true sentence, and I ask for no change.
- **The callout of a bucket is nine lines at 320,** where it was seven. It stands only at a quota that is reached.

## Regression sweep

| Page | Compared | Result |
| --- | --- | --- |
| Running uploads | The 20 states that review 3 also had, at 1440 and by pixel at all widths | The prefix in the dialogs is `pcl_...` and no longer "build". The fixes of N52 to N55. No other change |
| Usage and quotas | The 13 `usage` states of the sweep at 1440, and by pixel | The owners' callout has the hour. `usage-attached`, `usage-buckets` and `usage-projects` are the same picture at both phone widths. No other change |
| Bucket list | `buckets-mixed` and both `list` states | The callout has the hour, and N58 is closed. `buckets-mixed` at 1440 is the same picture |
| Bucket browser and Quick share at a quota | All eight `browser` and all eight `quick` states at 1440, three at 320 | The callout has the hour where the quota is storage. No other change, and N70 is as it was |
| Transfers dock | `transfers-multipart`, the five `transfers-refused` states and the five `dock` states of review 3 | The storage rows and the replacement have the hour, the timeout row has its new sentence, and the patched dock has ten rows where it had eleven. `dock-owner` and `dock-operator` are the same picture in all six files |
| Create organization | `creation-at` | "delete it" |

42 of the 410 compared files are the same picture as in review 3. The others differ where a sentence, a time or a fix of review 3 is, and nowhere else that I found.

## DESIGN.md

0.33 takes three things, and none of them waits for #26:

- **The way in for a role with `quota:manage` and without `bucket:read` (N69).** I recommend that the form of a role says it, in [section 15.33](../DESIGN.md#1533-roles): `quota:manage` beside a note that the role also wants `bucket:read` to open "Usage and quotas". The other way is a sidebar row for that reader alone, which adds a page for a role that few will build. The lead or the owner decides.
- **A key of two lines is cut once in each line (N71).**
- **The tooltip of a bar starts at the left edge of the bar (N65).**

## Summary

0.32 is built, and the readers who must not see a name do not see it: I read the four lists and their dialogs from the real server at desktop and phone widths, in light and dark. The sentences are true of the server now, where two of them were not. Review 3's nits and its missing captures are closed. Three small nits may ride along with any later change. For the design, this is the last gate of #26, with one thing for the lead to weigh: no file of this run is at 768.
