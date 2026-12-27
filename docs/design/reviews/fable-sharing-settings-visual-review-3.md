# Sharing settings, visual review 3

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. Against `docs/design/DESIGN.md` 0.14. Follows [sharing settings, visual review 2](fable-sharing-settings-visual-review-2.md).

## Verdict

**APPROVED**, for the build that the files show.

S78 to S83 are fixed and verified by screenshot. Three of the four states of S84 are captured, and the fourth waits for the merge, as agreed. The five open notes of review 1, S71 to S74 and S76, are fixed too. The sweep of all 116 states found no regression.

**What the approval covers.** The sharing settings work of DESIGN.md 0.9 to 0.14:

- the organization's policy and the project's settings, with inheritance, locked lines and the save review,
- the defaults and locks in the create-link dialog and the upload tools,
- the link expiry of one credential,
- the "Create signed URL" form with its refusals,
- the password line of §15.25, the stopped-link notice of §15.22 and the dismiss dialog for a changed object of §15.19.

**One thing to do before the merge: S86.** Three files in `web/src/admin/cases/` changed at 17:37, four minutes after the run that made the files. The code as it stands still renders what the files show. Capture the four moderation states again and check that they read the same.

**What it does not cover.**

- The bucket's own choice for attached storage and the label "Members only" in the Links list. Both land with the merge of the S3 branch.
- The transfers dock (S47) and the dark danger tokens, as in [visual review 4](fable-sharing-visual-review-4.md).

This is the creative director's review. It does not stand for the feasibility review.

## The two cut selects at 768: accepted

`settings-768-light.png` cuts two labels: "Acme's value: Anyone wit…" and "Parcel's default: Member…". This is a note, not a must-fix. Reasons:

1. **Nothing is lost in the row.** The option says the level and its value. Columns two and three say the same in full: "Anyone with the link and the password" and "Acme", "Members only" and "Parcel's default".
2. **The open list shows every option in full at 768.** `settings-visibility-768-light.png`: the list is wider than its control, moves left to stay on the screen, and reads "Parcel's default: Anyone with the link".
3. **The control cannot be wide enough at 768.** The shorter of the cut labels needs a control of about 280 px. The longer one is still cut in the 332 px control at 1024. The control at 768 has 221 px, and each pixel more comes out of the two columns that hold the full text.
4. **1024 and 1440 are right.** At 1024 only "Acme's value: Anyone with the link and the …" is cut. At 1440 nothing is.

One case is weaker, and I accept it too. In `settings-stricter-768-light.png` the select reads "Parcel's default: Anyone …" beside "Anyone with the link and the password, This project". There the cut part, the default's own value, stands nowhere else in the closed row. The line under the select, "This project requires a password.", says where the password comes from, and the open list has the option in full. This is the case S60 was fixed for. It reads in full at 1024, 1440 and 390 (`settings-stricter-1024-light.png`, `settings-stricter-390-light.png`).

The assertion that "Links expire after" is never cut at 768 stays (`web/tests/sharing/captures/capture.mjs:102`). No assertion for the two long labels: it would fail by design.

## What was reviewed

`docs/design/reviews/screens/phase2-sharing/` holds 910 files and 116 states: 113 states with eight files, and `links-hover`, `links-rest` and `links-menu` with two. `phase2-moderation-change/` holds 32 files and four states. `screens/closed-link-stopped-*` holds eight.

All files carry one time, 17:33:47, so the time says when they were copied and not when they were taken. The pages date the run themselves: "Showing data from 22:26", "Stops working on 26 Jan 2027, 22:27 UTC" and case times of 22:32 and 22:33 UTC. That is 17:26 to 17:33 local time, after the last change to the settings code at 17:24. The old files of S79 are gone: `create-policy-changed-1024-light.png` reads "Required by Web assets." without the gap.

| Pass | States | How |
| --- | --- | --- |
| S78 | `settings`, `settings-stricter`, `settings-readonly`, `settings-visibility` | Full size: `settings` at 1440, 1024 and 768 light, `settings-stricter` at 1024 and 768 light, `settings-readonly` at 1440 and 1024 light, `settings-visibility` at 768 light. Column widths measured in the files |
| S80 to S84 | `settings-invalid`, `settings-offline-folder`, `settings-periods`, `policy-visibility`, `policy-personal`, `settings-save-error`, `policy-save-error`, `moderation-dismissed-pending`, `moderation-dismissed-unscanned` | Full size at 1024 light. The two moderation states also at 1440, 768 and 390, ten of their sixteen files |
| Notes of review 1 | `settings-changed`, `settings-review`, `settings-offline` at 390 light, `signed-url-disabled` at 390 dark, `settings-locked` and `key-create` at 1024 light | Full size |
| Sweep, desktop | All 113 states with a 1024 file | 1024 light, every file, at 66 % |
| Sweep, phone | All 114 states with a 390 file | 390 dark, every file, at full size |
| Sweep, tablet | All 113 states with a 768 file | The 28 `settings` and `policy` states at 768 light at 66 %. The other 85 at 768 dark at 50 % |
| Sweep, wide | 17 `settings` states, `links-hover`, `links-rest` | 1440 dark at 47 % |
| Phone, light | `settings-stricter`, `settings-locked`, `settings-offline-folder`, `settings-visibility`, `policy-save-error` | 390 light at full size |
| Dismiss dialog | `moderation-changed`, `moderation-changed-unblocked` | 390 light and dark at full size |
| Stopped link | `closed-link-stopped` | All eight files. 390 at full size, the others reduced |

Code read: `web/src/sharing/settings/Settings.tsx` and `Settings.module.css`, `web/src/storage/object/Sign.tsx`, `web/src/access/Access.tsx`, `web/src/admin/cases/Decision.tsx` and `decisions.ts`, `packages/ui/src/base.css`, `packages/ui/src/controls/Choices.tsx`, `web/tests/sharing/captures/capture.mjs` and `run.mjs`. Nothing was built or run.

**Limits of the evidence.**

- Every state was seen at desktop, tablet and phone width, and in both themes over those passes. Not every state was seen in each of its eight files.
- In `phase2-sharing/` no file was opened at 1024 dark, and 1440 was opened for the settings states and two Links states only. So the policy, signed URL, dialog and upload tool states were not seen at 1440 in this round. Review 2 swept 1024 dark and 1440 light for the 41 states it had new files for. Since then four source files changed: `Settings.tsx`, `Settings.module.css`, `Sign.tsx` and `Access.tsx`.
- The tablet pass of the 85 other states was at 50 %. It shows layout, not single letters.
- Of the 32 moderation files, 14 were opened in this round: ten of the sixteen `moderation-dismissed` files and the four `moderation-changed` files at 390. Review 2 saw all sixteen `moderation-changed` files.- The cause I give for the row with a visible "Open page" button, in "What holds", is read from code and from the order of the run. I did not run the page.

## S78 to S84

| Finding | State | Seen in |
| --- | --- | --- |
| S78 the table gives the rule names room the controls need | **Fixed.** The first column is 168 px at 1440, 1024 and 768 (`Settings.module.css:39-41`, `width: 10.5rem`). The controls are 460, 332 and 221 px wide. At 768 two labels are cut, where seven were. The read-only table is capped at 48rem, and its values stand beside their rules. The capture asserts the three points (`capture.mjs:100-102`) | `settings-768-light.png`, `settings-1024-light.png`, `settings-1440-light.png`, `settings-stricter-1024-light.png`, `settings-readonly-1440-light.png`, `settings-readonly-1024-light.png` |
| S79 71 states not captured again | **Fixed.** One set, taken after the last change to the settings code. See S86 for the moderation code | `create-policy-changed-1024-light.png` |
| S80 "Acme allows at most 30 days." | **Fixed.** "This instance allows at most 30 days." where no organization set a limit, "Acme allows at most 90 days." where Acme did (`Settings.tsx:262`) | `settings-stricter-1024-light.png`, `settings-invalid-1024-light.png`, `settings-1024-light.png` |
| S81 the open list at 1024 | **Fixed.** The list opens under its own control at 1024, 768 and 390. The capture closes and opens the list at each width and asserts the position (`capture.mjs:209-215`) | `policy-visibility-1024-light.png`, `policy-periods-768-light.png`, `settings-periods-1024-light.png` |
| S82 "Nobody in Mira Okafor…" | **Fixed.** "No link of yours can live longer. Public buckets and CDN zones are not share links and do not expire." | `policy-personal-1024-light.png` |
| S83 a failed save says nothing | **Fixed.** "The sharing settings were not saved. Your choices are kept." and "The sharing policy was not saved. Your choices are kept.", with the request reference, in view | `settings-save-error-1024-light.png`, `policy-save-error-1024-light.png` |
| S84 still not captured | **Three of four captured.** The result of a dismissed case, "Folder" disabled offline, and an open select on the project's page with its lines "Longer than the longest lifetime." and "A password is required." The bucket's own choice waits for the merge | `moderation-dismissed-pending-1024-light.png`, `moderation-dismissed-unscanned-1024-light.png`, `settings-offline-folder-1024-light.png`, `settings-periods-1024-light.png`, `settings-visibility-768-light.png` |

## The notes of review 1

| Note | State | Seen in |
| --- | --- | --- |
| S71 "From This project" | **Fixed.** "From this project" | `settings-changed-390-light.png` |
| S72 "None" in `code` | **Fixed.** Plain text | `settings-readonly-1440-light.png` |
| S73 lock against three lines | **Fixed in the dialog.** The lock stands on the first line. In the table at 768 it does not: S85 | `signed-url-disabled-390-dark.png` |
| S74 review table at 390 | **Fixed.** There is clear room between "Attached storage" and "Members only" | `settings-review-390-light.png` |
| S75 chosen option cut | **Accepted**, see above | `settings-768-light.png` |
| S76 heading on its label | **Fixed.** "Links this key creates" stands clear of "Links from this key expire after" | `key-create-1024-light.png` |

## Notes

None of these stops the approval.

### S85. In the table at 768 the lock stands between two lines

`settings-locked-768-light.png`, `settings-offline-768-dark.png`.

At 768 the locked lines break in two: "Acme decides this for every / project." and "Acme gives members no / choice." The lock is centred against both lines. It is the fault of S73 in a second place. At 1024 and wider the line is one line and the lock is right.

Fix: put the lock on the first line of a locked line in the table, as `web/src/storage/object/Sign.tsx:184` does for the dialog. The table's rule is `.lock` in `web/src/sharing/settings/Settings.module.css:75-81`.

### S86. The moderation code changed after the capture

`phase2-moderation-change/`, all 32 files.

`web/src/admin/cases/Decision.tsx`, `decisions.ts` and `Case.tsx` carry a time of 17:37:32. The files were taken by 17:33. So the four moderation states show the code of a few minutes before.

What I checked: the code as it stands renders the two dialog bodies and the two result sentences that the files show (`Decision.tsx:60-61`, `:208-209`), with "Close" and "Next open case". I could not see what the change was.

Fix: capture `moderation-changed`, `moderation-changed-unblocked`, `moderation-dismissed-pending` and `moderation-dismissed-unscanned` again, and check that they read the same. If they do, nothing more is owed to this review.

### S87. Still not captured

| Missing | Why it matters |
| --- | --- |
| The open list whose first option is the longest label, "Acme's value: Anyone with the link and the password" | The list is at most 320 px wide (`packages/ui/src/base.css:244`). The files do not show whether that option breaks in two lines or is cut. The row gives the value in full either way |
| The bucket's own choice, and the label "Members only" | After the merge, as agreed |

## What holds

- **The settings table.** Rule names on one line, values beside their rules, controls with room, at 1440, 1024 and 768. The phone layout is as it was.
- **A value that a rule of the project changed.** "Shortened to this project's longest lifetime, 7 days." and "This project requires a password.", also under a locked line. `settings-stricter-1024-light.png`, `settings-offline-390-light.png`.
- **The refusals of "Create signed URL".** Seen at 1024, 768 and 390. "Download" stays chosen and disabled, "Upload" stays open, no upload field appears, and the primary button stays disabled. `signed-url-password-object-1024-light.png`, `signed-url-operator-1024-light.png`.
- **Offline.** Disabled selects and the one disabled text field read as disabled, in both themes. `settings-offline-folder-1024-light.png`.
- **The 71 states that review 2 could not check.** The create and edit dialogs, the quick-share dialogs, the upload tools and their key dialogs, the Links list and the link detail show no fault from the changes to the shared field styles.
- **The stopped link.** "This link no longer works", "Ask whoever sent it for a new one.", at four widths in both themes.
- **The dismiss dialog and its result.** Both dialog bodies at 390 in both themes. The result at four widths in both themes.
- **One row with a visible "Open page" button** in `links-offline-1024-light.png` is not a fault. The button shows while focus is in its row (`web/src/sharing/Sharing.module.css:84`), and the run takes `links-summary` of that row just before (`web/tests/sharing/captures/run.mjs:106-113`).
- **Icons.** The registry holds 58 glyphs, unchanged. No code comment in the files read.

## DESIGN.md

No change in this round. The brief owes nothing for S85 to S87.

## Summary

The round fixed everything review 2 asked for. The column rule now does what it says: the rule names take 168 px and the controls get the rest, so at 768 two labels are cut where seven were, and both stand in full in the same row. I accept those two. The whole set of 910 files is from one run after the settings fixes, and the sweep of all 116 states at desktop, tablet and phone width found no regression. Three notes are left: the lock in the table at 768 (S85), a recapture of the four moderation states because their code changed four minutes after the run (S86), and two states that are not captured (S87). The sharing settings work is approved as captured. The bucket's own choice, the transfers dock and the dark danger tokens stay outside this approval.
