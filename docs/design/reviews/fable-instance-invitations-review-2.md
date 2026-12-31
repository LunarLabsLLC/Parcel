# Instance invitations and administrators, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 31 Dec 2026. For GitHub issue #74, the web part: invitations to the instance on People, making and removing an instance administrator, the accept page for an instance invitation, and the audit filter. Against `docs/design/DESIGN.md` 0.44, section 15.42 Part B, with sections 15.23, 15.38, 15.41, 17.1 and 17.3, and against [review 1](fable-instance-invitations-review-1.md).

Reviewed: branch `feat/instance-invitations-web` at `f516ce9`, with the four commits since review 1: `97d70ae`, `5a937b0`, `4d1be26` and `f516ce9`. The captures are in the worktree `t3-330d2235-870b6dba5240b9cd`, in `docs/design/reviews/screens/phase2-instance-invitations/`, which git ignores. Its `INDEX.md` maps each finding to its stills. The stills from before the fixes are in `phase2-instance-invitations-before/`, and those of the shared organization dialogs in `phase2-invitations-recheck/invitations/`.

## Summary

**Approved.** Every condition of review 1 is met: C1 to C7 and the six points of C8. All eight nits were taken as well, though none was a condition. The dialogs that issue #65 shares with this one show no regression. The edits D1 to D6 are in DESIGN 0.44, and D5 is made in one of the two sections that need it.

Nothing that is left is a condition. Three new nits came out of the new captures, one point joins the shared list, and two small corrections of DESIGN are proposed. None needs a third review.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 0 | |
| Conditions of review 1 | 13 | All met: C1 to C7, C8 (a) to (f) |
| Nits of review 1 | 8 | All taken: N1 to N8 |
| New nits, not conditions | 3 | N9 to N11 |
| Shared or older, not conditions | 8 | P1 to P7 unchanged, P8 new |
| DESIGN corrections, proposed and not made | 2 | D7, D8 |

| What the lead asked | Answer |
| --- | --- |
| Every condition, against its stills | Met, each one. The table below names the stills and what they show |
| Regressions on #65 | None. Seven states of the organization at four widths in both themes. The organization keeps its own words, its own measure and its crimson buttons |
| The D1 to D6 edits | D1, D2, D3, D4 and D6 are made as proposed. D5 is made in section 15.42 and not in the tables of section 15.41: D7 |
| A rerun of the harness | Not needed. No still is missing and none is doubtful. The sandbox `parcel-web` was not resumed |

**What this covers.** The design review alone, from the captures, the two logs and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

686 stills: 82 states in light and dark at 1440 × 900, 1024 × 900, 768 × 1024 and 390 × 844, which is 656, and 30 more at 320 × 780, in compact density and at 200% zoom. Every file that `INDEX.md` links exists, and the folder has no still that the index does not name.

| Pass | Files | How |
| --- | --- | --- |
| Every still | 686 | Size and spread of each file measured: all have the size of their width, and none is blank. Then as thumbnails, in Astra's thirteen sheets |
| The conditions | About 90 stills | Full size, or crops at full size. The table of conditions names them |
| The 320 stills | All 11 kinds, one theme each | Full size |
| 200% zoom and compact | `pending`, `pending-long` and `invite-limited` at 200%; `pending-1440-compact-light` beside `pending-1440-light` | Full size |
| 1024, the new width | `pending`, `sort-invited-by`, `grant`, `account-person`, `menu` | Full size or crops |
| Dark | `account-missing`, `admin-not-found`, `menu`, `remove`, `invitation-leave`, `invitation-link-shown`, `pending`, `pending-expired`, `pending-invite-only`, `grant`, `accept-other` and nine more | Full size or crops, at 1440, 1024, 768, 390 and 320 |
| Before the fixes | 18 stills of `account-disabled`, `account-disabled-actions` and `account-access-loading` | Thumbnails, and `account-access-loading-1440-light.png` at half size |
| The organization's dialogs | 56 stills of 7 states | Six states as crops at 1440 light, five stills at 390 in both themes |
| Positions | The heights of the invite dialog and of "Replace link" while reading and after, at 768 and 390. The two blocks of the Access skeleton | Read from the pixels |
| Logs | `checks.log`, `run.log`, `zoom-check.log`, and the `run.log` of the organization's recheck | Read |
| Source | The diff `03fc377..f516ce9` of `web/src` and `packages/ui`, the changed steps of the capture scripts, and the diff of `DESIGN.md` | Read |

**What the logs say.** `checks.log`: the lint of 269 files, 121 tests with none failing, the type check and the build with every entry under its size limit. `run.log`: axe with zero violations for each of the 82 states. `zoom-check.log`: zero for the dialog with `429` at 200%. The organization's `run.log`: zero for its seven states.

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. I read the logs and did not reproduce them.
- Axe ran once for each state, at 1440 in light. No dark still and no narrow still has an axe result. I did not compute contrast again: the one colour change since review 1 is an underline.
- The stills at 200% are 720 × 450 pixels. They show the layout that 200% zoom gives, at one pixel for each CSS pixel. That is enough for wrapping and for overflow.
- The link in `invitation-link-shown` is covered by the harness, as the README says. How a shown link wraps cannot be seen. The harness asserts at every width that the page does not scroll sideways.
- About 590 stills were seen as thumbnails alone.
- Hover, tooltips, the order of focus and the announcements of a screen reader cannot be seen in a still.
- N11 and D7 come from the source and from DESIGN. No still shows them.
- The crops were made with ImageMagick on the workstation, in `/tmp`. Nothing was built there.

## The conditions of review 1

| Condition | Result | Stills | What they show |
| --- | --- | --- | --- |
| C1. The link from an empty search | Met | `account-missing-1440-light`, `-390-dark` | "Invite kai@example.org" is underlined from the first letter to the last, with one word space. It reads as a link at rest |
| C2. Dialogs that doubled their height | Met | `invite-loading` and `invite-prefilled`, `replace-reading` and `replace`, at 768 and 390, light | The invite dialog: 416 px while reading and 412 after at 768, 432 and 448 on the phone. Review 1 measured 626 and 392. "Replace link": 352 and 320 at 768, 344 and 312 on the phone. N9 is the 32 px that are left |
| C3. The hint about a link that nobody holds | Met | `invite-duplicate`, `invite-no-answer`, `invite-not-replayable`, at 1440 and 390 | A real duplicate keeps the hint and "Replace invitation". After a request with no answer the dialog says "The request got no answer." with "Try again" and no hint. The state that cannot replay has its callout, "Replace link" and no hint |
| C4. An account that is gone | Met | `admin-not-found-1440-light`, `-390-dark` | No dialog. The result is gone. The `caution` callout "This account no longer exists." stands above "Find an account", as after the other actions of the row |
| C5. A disabled account | Met | `account-disabled`, `account-disabled-admin`, `admin-disabled`, at 1440 and 390 | "Make instance administrator" is disabled, and the sentence under the row says why: "This account is disabled, so a recovery link would not open it. It cannot become an instance administrator." For a disabled administrator "Remove instance administrator" is enabled and the second sentence is absent. A result that went stale still gets the refusal in the dialog. The stills from before show the button enabled |
| C6. The cut label | Met | `audit-invitations-1440-light` | The field reads "All invitation events" in full, and the chip says the same |
| C7. Whose invitation opened an account | Met | `audit-administrators-1440-light` | "Created account" with "kai@example.org · password · invited by Mira Okafor" |
| C8 (a). The row menu on the phone | Met | `menu-390-light`, `-390-dark`, `-768-light`, and crops at 1440 and 1024 | At each width the menu hangs from the button of the row that opened it. The script closes it before each resize and opens it again |
| C8 (b). The widths that the brief names | Met | The 1024 series, and the 30 extra stills | 1024 for every state. At 320: the table, the dialog with `429`, the sheet hidden and shown, the result on Accounts and the grant. At 200%: both tables and the dialog with `429`. Compact: rows of about 29 px for 36. Nothing is cut and nothing scrolls sideways. The address of 53 characters wraps at any character |
| C8 (c). States with no still | Met | `account-disabled`, `account-disabled-admin`, `grant-no-answer`, `accept-other`, `grant-recent-second`, `invite-one-quota` | "Parcel got no answer. The change may have been saved." with both buttons kept. "This browser is signed in as mira@example.org. Continuing below ends that session in this browser." "Enter your code" with the scope line, over the confirmation. "with 1 GiB and without an object quota", in the `caution` callout |
| C8 (d). The audit log of the right | Met | `audit-administrators` | Two grants, two removals and the registration of Kai, in one log filtered to the account |
| C8 (e). The first load of the Access tab | Met | `account-access-loading-1440-light`, the same still from before, `account-access` | Before, the whole page gave way to bars: no heading, no tabs. Now the heading, the facts and the tabs stay, and a skeleton stands where the role is chosen. N10 is its height |
| C8 (f). The table under strain | Met | `pending`, `sort-email`, `sort-invited-by`, `pending-long`, `pending-scrolled`, `invite-duplicate-long`, `link-long`, `replace-long`, `revoke-long` | Two people who invited, 33 rows under a header that stays, and the long address through the table, the hint, the sheet and both confirmations. The script asserts the first row after the sort by "Invited by". P8 is what the long name shows |

## The nits of review 1

All eight were taken.

| Nit | Result | Stills |
| --- | --- | --- |
| N1. "Accepted" on the instance | "Its account was created, or it was revoked, or it expired." and "No invitation was revoked. Its account was created, or it was replaced or revoked already, or it had expired." | `replace-gone-390-light`, `revoke-missing-768-light` |
| N2. Two measures in one dialog | Both paragraphs break at the same edge | `invite-duplicate-1440-light`, `invite-prefilled-768-light`, `invite-limited-zoom-200-light` |
| N3. The offline reason on the phone | "Connection lost." has its own line above the two buttons | `grant-offline-390-light`, `remove-offline-390-dark`, `invite-offline-390-light` |
| N4. The order of callout and sentence | The callout comes first | `revoke-missing-768-light`, `-390-light` |
| N5. The sentence of the error state | "Could not load pending invitations." with the request ID, the copy button and "Try again" | `list-error-1440-light` |
| N6. "Just now" and "Expires soon" | "6 d ago" beside "Expires soon · 15:13 UTC", and "7 d ago" beside "Expired" | `pending-1440-light`, `pending-expired-1440-dark` |
| N7. The last administrator | "Nothing was changed. Make another account an administrator first." | `admin-last-instance-admin-1440-light`, `-390-light` |
| N8. The height of the desktop stills | 1440 × 900, all 164 | Measured |

## Regressions on #65

None found.

The folder `phase2-invitations-recheck/invitations/` has the seven states of the organization that the shared code touches, at 1440, 1024, 768 and 390 in both themes.

- **The duplicate hint.** `invite-duplicate` keeps the hint and "Replace invitation". `create-unanswered` and `create-not-replayable` no longer show it, which is the fix of C3 in the shared dialog, as review 1 asked.
- **"Replace link".** Five bars while it reads, for five lines and one: 308 px and then 296, at 768 and on the phone.
- **The words.** "It was accepted or revoked, or it expired." and "No invitation was revoked. It was accepted, replaced or revoked already, or it had expired." An organization still says "accepted".
- **The measure.** The paragraph of the organization's dialog runs to the edge of the field, as it did. The measure of N2 is on the instance alone.
- **The scope.** No scope line, and the buttons are crimson.

One thing has no still: the organization's invite dialog offline on the phone. The rule of N3 is limited to dialogs with a scope line, so from the source it is unchanged. See N11.

## New nits

Not conditions.

### N9. "Replace link" on the instance has one bar too many

`replace-reading-768-light.png` beside `replace-768-light.png`: 352 px and then 320. On the phone 344 and then 312. Five bars are 148 px high, and the text of the instance is four lines and one, 116 px. Four bars are 116 px. The organization's text has a line more, so five is right there. `web/src/organization/invitations/InviteMember.tsx:172`: `lines={member ? 5 : 4}`. Not run.

### N10. The Access skeleton is three times as high as the field

`account-access-loading-1440-light.png` beside `account-access-1440-light.png`: the skeleton is a bar of 32 px and a block of 120 px. The label and the select that replace them take about 52 px. The sentence under them and "ci-release has no project access." move up by about 113 px when the part arrives. It happens once in a session and it is short. `web/src/organization/accounts/Accounts.tsx:168`: the `form` layout draws a field as high as a text area. Two plain bars, `<Loading lines={2} />`, are 52 px. Not run.

### N11. The fix of N3 stops at the scope line

`packages/ui/src/layout/Layers.module.css:111` gives the reason its own line only where the dialog has a scope line. The same row of the same dialog in an organization keeps the split that N3 described. From the source alone. Dropping `[data-scoped]` from the selector belongs to a pass on the kit, with stills of the organization's dialogs offline.

## Shared or older, not conditions

- **P1 to P7** of review 1 stand as they were. Astra left them alone, which is right. DESIGN 0.44 keeps "Granted" and "Revoked" in the audit log (P7) and gives the leave question no scope line (P5), with its reason.
- **P8. At 768 the name of the person who invited stands in four lines.** `pending-768-dark.png`, `menu-768-light.png`, `pending-long-768-light.png` and `pending-zoom-200-light.png`: "Inés Martínez de la Cruz Fernández" breaks into four lines at 768 and into three at 200%, in a column of about 107 px. The row is 80 px high for 36, and with a short address the column "Email" beside it is half empty. Section 15.42 says since 0.41 that "Invited by" gives way before the address does, so the build follows the brief, and the table is the one of #65. It is the strain that C8 (f) asked for. For a later issue: let the column take the room that the address does not use, or keep the name to two lines with the whole name in a tooltip.

## What passed and needs no change

- **The link "Invite kai@example.org".** One underline, one word space, the tone it had.
- **The invite dialog.** The scope line, one field, the hint, the workspace sentence in three forms (both quotas, one quota in the callout, no numbers with the link to Organizations), `429` with its time, and one measure for both paragraphs.
- **The pending table.** Newest first. "Expires soon" on one line from 768 and stacked below it. "Expired" in the tertiary tone. A header that stays over 33 rows. The line about open registration absent on an instance by invitation.
- **The row menu.** At the row that opened it at every width, with the hairline above "Revoke invitation".
- **Grant and removal.** The words of the brief, the callout only where two-step sign-in is off, ink for the grant and solid danger for the removal. A lost answer keeps the dialog and both buttons.
- **The refusals.** The server's sentence in bold, "Nothing was changed.", "Close" alone. The last administrator gets its next step.
- **The fresh sign-in step.** The second step, "Enter your code", stands over the confirmation with "Use a passkey" and "Use a recovery code".
- **The accept page.** "Create your account", the host, the invited address, and the two sentences for a browser that is signed in as someone else.
- **The audit log.** The filter, its chip, the two invitation rows, the two rows of the right, and the origin of an invited account.
- **The Access tab.** The page keeps its heading and tabs while the role editor loads.
- **Dark.** The same four layers of plum at every width. Nothing near black.
- **320 and 200%.** Nothing is cut and nothing scrolls sideways. The scope bar shortens the host with an ellipsis.
- **Decision 31.** No still carries a role or the administrator right in an invitation.

## DESIGN corrections

| Proposed in review 1 | In 0.44 |
| --- | --- |
| D1. `404` at the grant and the removal | Made. "An account that is gone" in section 15.42: the dialog closes, the result disappears, the callout reads "This account no longer exists." |
| D2. A disabled account | Made. The button is disabled and shares the reason of "Create recovery link", and the removal stays. The sentence itself is not quoted: D8 |
| D3. `409` `last_instance_admin` | Made, in "What the server must do", with the order of the three sentences of the refusal |
| D4. Instance words for an invitation that ended | Made, both sentences, word for word as on screen |
| D5. The audit words | Made in section 15.42: "All invitation events" under "Instance invitations", the two labels of the right, and "· invited by Mira Okafor". Not made in section 15.41: D7 |
| D6. Captures and the leave dialog | Made. Section 17.1 names the four widths, 320 × 780, 200% as 720 × 450 and compact density, and tells the script to open the row menu anew at each width. The leave question has no scope line, with the reason that it changes nothing on the instance. The stills match the list, kind for kind |

The sentence of 0.40 that promised the captures of Part B "when their routes exist" is gone from section 17.1, and the item of 0.44 stands in its place. That is right: the promise is kept.

Proposed and not made:

- **D7. The tables of section 15.41.** The audit log has its words and its groups in section 15.41, and 0.44 wrote the new ones into section 15.42 alone. The table "The groups of Action" has no row for the heading "Instance invitations", with "All invitation events", `action_prefix=instance_invitation.` and its two actions. The tables of words have no rows for `instance_invitation.create`, `instance_invitation.revoke`, `account.instance_admin_grant` and `account.instance_admin_revoke`. The row `account.register` does not say "invited by". The row "All account events" counts 22 actions, and `web/src/api/audit.ts` has 24. Add the rows, or let section 15.41 point to item 7 of section 15.42.
- **D8. The sentence under the row for a disabled account.** Section 15.42 says that the two buttons share a reason. On screen the reason has a second sentence, "It cannot become an instance administrator." Quote it, and say that it is absent for a disabled administrator.

## Verdict

**Approved.** The conditions of review 1 are met, C1 to C7 and C8 (a) to (f), and the dialogs of #65 are as they were.

**Still open, none a condition.**

- N9, N10 and N11: one line each, for this branch or for the next pass on the kit.
- P1 to P8: shared or older, for later issues.
- D7 and D8: two small corrections of DESIGN, best made with the next version.

**What this approval rests on.** The stills, the two logs and the source. I ran nothing. The harness was not run again, and the sandbox `parcel-web` was not resumed.
