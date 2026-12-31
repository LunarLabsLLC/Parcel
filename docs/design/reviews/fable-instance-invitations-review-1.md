# Instance invitations and administrators, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 31 Dec 2026. For GitHub issue #74, the web part: invitations to the instance on People, making and removing an instance administrator, the accept page for an instance invitation, and the audit filter. Against `docs/design/DESIGN.md` 0.43, section 15.42 Part B, with sections 15.23, 15.38, 17.1 and 17.3, decision 31 of section 18.2, and the two reviews of issue #65, `fable-invitations-review-1.md` and `-2.md`.

Reviewed: branch `feat/instance-invitations-web` at `df50561`, "feat(web): invite people and manage instance administrators", with `c59faf3` under it, over `6925c41`. The captures are in the worktree `t3-330d2235-870b6dba5240b9cd`, in `docs/design/reviews/screens/phase2-instance-invitations/` and `phase2-instance-invitations-account-check/`.

## Summary

**Approved after fixes.** Nothing must be fixed. Seven things should be, and six kinds of capture are missing or doubtful. None is a redesign. Each has its file and its fix below.

The feature does what the brief asks. People has its two tabs and the ink button "Invite person". The pending table, the invite dialog, the sheet that shows the link once, both confirmations for a link, both confirmations for an administrator and the accept page are there, in the order of section 15.42 Part B. Every sentence that I read on screen is the sentence of the brief, word for word. The accept page reads "Create your account" and no longer "Join null". The fresh sign-in step names 5 minutes in all three places. Decision 31 holds on every surface: one field, no role, no box for an administrator.

What keeps it from a plain approval is finish at the edges of the flow. The link from an empty search does not look like a link. Two dialogs double their height while they read. A hint speaks of a link that nobody holds. Two refusals at "Make instance administrator" are handled differently from the same cases one button further left. The audit field cuts its new label by one letter.

| Severity | Count | Findings |
| --- | --- | --- |
| Must fix | 0 | |
| Should fix | 7 | C1 to C7 |
| Captures | 1 | C8, six points |
| Nits, not conditions | 8 | N1 to N8 |
| Shared or older, not conditions of #74 | 7 | P1 to P7 |

| What the lead asked | Answer |
| --- | --- |
| People with the new parts | Pass, with C1. "Accounts" and "Invitations 3", no count before the list is read, "0" when empty. "Invite person" in the header on both tabs. The action stands last in its row and is absent on the person's own account |
| The invite dialog and the sheet | Pass, with C2 and C3. 560 px with the scope line. The workspace sentence, the caution callout for no quota, the hint for an account that exists, the duplicate hint, `429` with its time. The sheet has Link and Expires and no Role |
| The pending list with Replace and Revoke | Pass, with C2 and C8 (a). Four columns and the menu, no Role. "Expires soon" on one line at 1440 and 768. Both dialogs 400 px, the toast "Revoked the invitation for sam@example.org" |
| Grant and removal | Pass. Both dialogs carry the words of the brief. The fact changes without a second search |
| The refusals | Pass in words, with C4 and C5. Each shows the server's sentence, "Nothing was changed." and "Close" alone. `recent_sign_in_required` reads "This change needs a sign-in from the last 5 minutes. Sign in again, then retry the change." |
| The accept page | Pass, with C8 (c). No organization, no role, no "null". Six states in both themes |
| The audit filter | Pass, with C6, C7 and C8 (d). The group "Instance invitations" and its two events |
| Loading, empty, error, permission denied, offline | All five are there and pass. N5 |
| Phone | Pass. N3, and P2 |
| Dark tint | Pass. Four layers of plum, nothing near black |
| Copy | Pass. N1 |
| Accessibility in the shots | Pass for the contrast of the ink button and of the link, both themes. C1 is a link that nothing but its tone marks. P1 |
| Consistency with #65 and People | The dialog, the sheet, the confirmations, the table and the toast are the shared ones. C4 and C5 are the two places where the new action departs from its neighbours on People |
| Decision 31 | Holds. No invitation carries a role or the administrator right, in the dialog, the sheet, the table or the accept page |
| Missing or doubtful captures | No blank or half-drawn still among 402. One still is doubtful and five kinds are missing: C8 |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

402 stills: 67 states in light and dark at 1440, 768 and 390. The second folder has 14 stills of the Access tab of a service account, taken after `c59faf3`. No film.

| Pass | Files | How |
| --- | --- | --- |
| Every still of the feature | 402 | As thumbnails, in eight sheets. Enough to see a blank, half-drawn or wrong page. Not enough to read text |
| Desktop, 1440, light | All 67 states | Full size, or crops at full size. The four `sort-` stills as crops of the header and the rows |
| Desktop, 1440, dark | `pending`, `grant`, `account-person`, `accept` and six more | The four at full size. Crops of `remove`, `admin-last-instance-admin`, `invite-unlimited`, `invite-limited`, `invite-existing` and `grant-recent` |
| Tablet, 768, light | `pending`, `pending-expired`, `revoke-missing`, `account-person`, `account-missing`, `grant`, `invitation-link`, `invite-loading`, `admin-last-instance-admin`, `audit-invitations`, `menu` | Full size |
| Phone, 390, light | All 67 states | Full size, in sheets of four |
| Phone, 390, dark | Four stills | Full size |
| The Access tab | `account-access-1440-light.png` | Full size. The other 13 were not opened |
| Positions | Dialog heights while reading, the right edge of the row menu, the place of the menu at 768 and 390, the width of the audit field | Read from the pixels |
| Contrast | The ink button and the link "Invite", light and dark | Computed from the pixels of the stills |
| Copy | `People.tsx`, `Administrator.tsx`, `InviteMember.tsx`, `Invitations.tsx`, `Pending.tsx`, `Revoke.tsx`, `auth/Invite.tsx`, `audit/words.ts` and `Filters.tsx` at `df50561` | Read against section 15.42 Part B, sentence by sentence |
| Source | The diff `6925c41..df50561`, with the kit's `Button.module.css`, `States.tsx` and `Table.tsx`, the shell's `List.tsx`, and the capture script `web/tests/admin/invitations.mjs` | Read |

**Limits of this pass.**

- I ran no test and no browser, and I captured nothing again. The sandbox `parcel-web` was not resumed.
- About 240 stills were seen as thumbnails alone. Among them are most of 768 and most of dark.
- Six states are intercepted answers and not Parcel's own: `403` `self_instance_admin`, `404`, `409` `last_instance_admin`, `429`, the failed read of the defaults and the `503` of the accept page. `admin-self-instance-admin` therefore shows "This is your account." over another person's account. The interface never offers the action on one's own account, so this still can be made in no other way.
- The README of the captures says that the harness checks with axe. The run log lists the 67 labels alone. I read no axe result.
- C7, C8 (e) and the point P6 come from the source. No still shows them. Each says so where it stands.
- Hover, tooltips, the order of focus and the announcements of a screen reader cannot be seen in a still.
- The crops and sheets were made with ImageMagick on the workstation. Nothing was built there. They are in `docs/design/reviews/screens/phase2-instance-invitations-review-1/`, which git ignores.

## Must fix

None.

## Should fix

### C1. "Invite kai@example.org" does not read as a link

- **Where:** `account-missing-1440-light.png`, `-768-light`, `-390-light` and their dark twins.
- **What:** after a search that finds nobody, the brief puts the link "Invite kai@example.org" under the error. On screen it reads "Invite  kai@example.org": muted plum, the weight of a button, no underline, and 8 px between the word and the address where a word space is about 4. It looks like a label with its value. On `account-self` the links of the same page are underlined. This is the one way from an empty search to the dialog with the address filled in (`invite-prefilled`), and on the phone it stands between the error and "Find account", where a thumb passes it.
- **Cause:** `web/src/admin/people/People.tsx:163` and `:164`. The button has two children, the word and `ProviderEmail`, and `.button` is a flex row with `gap: var(--pc-space-2)` (`packages/ui/src/controls/Button.module.css:5`). The `link` variant underlines on hover alone (`:57`).
- **Fix:** one `<span>` around the label, `<span>Invite <ProviderEmail email={find.variables} /></span>`, so the gap has nothing to part. And an underline at rest, as the `muted-link` variant has (`Button.module.css:49` to `:55`): either that variant in the accent tone, or `text-decoration: underline` for a `link` button that stands alone on its line. Not run.

### C2. Two dialogs double their height while they read

- **Where:** `invite-loading-1440-light.png`, `-768-light`, `-390-light`; `replace-reading-*`; their dark twins.
- **What:** while the invite dialog reads the defaults of a workspace, it shows eight grey bars where a paragraph of three or four lines will stand. At 768 the dialog is about 626 px high and falls to about 392 when the answer comes. On the phone the sheet starts at y 216 and then at y 392, so the title and the field move by 176 px under the finger. "Replace link" does the same while it reads the list.
- **Cause:** `web/src/organization/invitations/InviteMember.tsx:317`, `if (defaults.isFetching) return <Loading />;`, and `:171` for the replace dialog. The kit's `Loading` draws 8 lines for every layout but `rules` and `methods` (`packages/ui/src/feedback/States.tsx:100`). It is made for a page.
- **Fix:** a skeleton as high as what follows it. The smallest change is a count on the kit's `Loading`, `lines?: number`, and `<Loading lines={3} />` at both places. Or keep the paragraph's box at its final height and draw three bars inside it. Not run.

### C3. The duplicate hint speaks of a link that nobody holds

- **Where:** `invite-no-answer-1440-light.png` and `invite-not-replayable-1440-light.png`, with their phone and dark twins.
- **What:** the request to create an invitation got no answer. The dialog says "The request got no answer." with "Try again". Under the field it also says "taylor@example.org has an invitation that is not used yet. A new one replaces it, and the link they have stops working." Nobody has that link: it was made by the very request whose answer was lost, and no person ever saw it. The two sentences contradict each other, and the second one makes an administrator look for a link that was never handed over. The capture produces exactly this case: its `lose` step lets the server answer and then drops the answer (`web/tests/auth/steps/recovery.mjs:40`).
- **Cause:** `InviteMember.tsx:61`, `const duplicate = blurred && existing;`. The list is read again after the failure, finds the new row, and the hint at `:243` follows it. It does not know that this dialog made the row.
- **Fix:** show the duplicate hint only while no request of this dialog is open: `const duplicate = blurred && existing && !save.error && !lost;`. The button text at `:183` keeps its own rule through `lost`. In the not-replayable state the callout already says what happens next. The dialog is shared, so the organization gets the same fix. Not run.

### C4. An account that is gone stays on the page after "Close"

- **Where:** `admin-not-found-1440-light.png`, `-390-light` and their dark twins.
- **What:** the account was deleted while the confirmation was open. The dialog shows the server's sentence, "Nothing was changed." and "Close". After "Close" the result of the search is still there, with its facts and its five buttons, for an account that does not exist. Every other action of this row treats `404` the other way, as section 15.38 says: "The dialog closes, the result is removed, and a `caution` callout reads 'This account no longer exists.'" (reset, sign out everywhere, recovery link).
- **Cause:** `web/src/admin/people/Administrator.tsx:35`. `404` is in the list of `stop`, with the three refusals. The brief's last line of this part says "each refusal", and its server line names `404` beside them, so the build follows the letter. D1.
- **Fix:** take `404` out of `stop` and handle it as `SignOut.tsx:51` does: close, `setAccount(undefined)` and `report("gone")`, which `People.tsx:116` already turns into the callout. Not run.

### C5. "Make instance administrator" is offered for a disabled account

- **Where:** `admin-disabled-1440-light.png`, `-390-light` and their dark twins. No still shows the result of a disabled account itself: C8 (c).
- **What:** for a disabled account the administrator presses the button, reads the confirmation, confirms, perhaps signs in again for the 5 minutes, and only then reads "This account is disabled." and "Nothing was changed." The page knew it before the first press: the fact "Disabled" is in the result, and "Create recovery link", two buttons to the left, is disabled for this very reason with its sentence under the row.
- **Cause:** `People.tsx:294`, `isDisabled={!online}`. Compare `:273` and `:274`, `isDisabled={account.disabled || !online}` with `aria-describedby="disabled-account"`.
- **Fix:** disable the button where `account.disabled && !account.instance_admin`, and point it to the reason that stands there, `disabled-account` at `:307`. "Remove instance administrator" stays enabled for a disabled account, as the server allows. Keep the refusal in the dialog for a result that went stale. D2. Not run.

### C6. The audit field cuts its new label

- **Where:** `audit-invitations-1440-light.png` and its dark twin.
- **What:** with the filter set, the field "Action" reads "All instance invitation event". The last letter is cut at the button of the field, with no ellipsis. The field is 222 px wide. The chip under it has the whole label.
- **Cause:** `web/src/admin/audit/words.ts:11`, "All instance invitation events". It is the longest label of the list, and the field's input cuts what does not fit.
- **Fix:** a shorter label that keeps the pattern of its neighbours, "All … events": "All invitation events", 21 characters for 30. The section above the item says "Instance invitations", and this log has no other kind of invitation. `text-overflow: ellipsis` on the input of the kit's combo box is the general cure and belongs to the kit. Not run.

### C7. The audit log does not say whose invitation opened an account

- **Where:** the source alone, `web/src/admin/audit/words.ts:141` to `:147`. No still: C8 (d).
- **What:** an account that was created with an instance invitation gets the event `account.register`, and the contract gives it `instance_invitation.invited_by_name` in its metadata. The sentence of the row shows the sign-in method alone. The recovery link, six cases further down, says "created by" and the name (`:159`). An administrator who reads "Created account" cannot tell an invited person from one who registered on an open instance, except by opening the raw metadata.
- **Fix:** in the case `account.register`, add the origin where the metadata has it: `separator + "invited by " + name`. Then one capture of the row. Not run.

### C8. Captures that are missing or doubtful

- **(a) The row menu on the phone is doubtful.** `menu-390-light.png` and its dark twin show the menu over the second row, not under the button that opened it. Its top is at y 289, exactly where `menu-768-*` has it. The script opens the menu once and keeps it open while the window is resized, and the kit keeps the rectangle it read at opening (`packages/ui/src/table/Table.tsx`, `getTargetRect`). So the still shows a 768 menu on a 390 page, which no person produces. Needed: the menu closed before each resize and opened again, at 390, both themes. At 1440 the menu is right: its edge is at x 1415, at the gutter.
- **(b) The widths that the brief names.** The table of widths of section 15.42 has 1024 beside 768 and ends with "At 320 px and at 200% zoom nothing scrolls sideways, and a long address wraps at any character and is never cut." Section 17.1 gives Part B "the same list" as Part A, which had 1024, and the sheet at 320. The folder has 1440, 768 and 390. Needed: `pending`, `invite-limited`, `invitation-link-shown`, `grant` and `account-person` at 1024 and at 320, the first two at 200% zoom, and `pending` once in compact density.
- **(c) States of the brief with no still.** The result of a disabled account with the new action in its row, before and after C5. The grant or the removal when the request got no answer, where the dialog reads "Parcel got no answer. The change may have been saved." The accept page of an instance invitation in a browser that is signed in as another account. The second step, a code or a passkey, inside the 5-minute dialog. The workspace sentence when one of the two quotas is unset, "with 1 GiB and without an object quota".
- **(d) The audit log of the administrator right.** `audit-invitations` shows the two invitation events. Needed: one still with `account.instance_admin_grant`, `account.instance_admin_revoke` and the `account.register` of an invited account, at 1440 and 390, both themes. See C7 and P7.
- **(e) The first load of the Access tab of a service account.** `c59faf3` makes `ChangeRole` lazy (`web/src/organization/accounts/Accounts.tsx:16`) and renders it at `:168` with no boundary of its own. The nearest one is the shell's, `web/src/shell/Shell.tsx:458`. `Keys` and `Activity` stood in the same position before this branch. `account-access-1440-light.png` shows the tab after everything arrived and is right. I have not established what a person sees while the chunk is on its way. Needed: that tab with the chunk held back, at 1440. If the whole page gives way to the shell's fallback, the fix is a `Suspense` with `<Loading layout="form" />` around `ChangeRole`, as the other parts of that file have.
- **(f) The table under strain.** Every row of every still was invited by "Mira Okafor", so `sort-invited-by` shows no change of order. Needed: rows from two administrators, an address of about 50 characters, a long name of the person who invited, and a list long enough to scroll, with the duplicate hint, the title of the sheet and both confirmations for the long address.

## Nits

Not conditions.

### N1. "Accepted" for an invitation that nobody accepts

`replace-gone-1440-light.png` reads "It was accepted or revoked, or it expired." and `revoke-missing-*` reads "It was accepted, replaced or revoked already, or it had expired." Both sentences came with the shared dialogs of #65. On the instance a person accepts nothing: the sentence under this very table says "when its account is created". For the instance: "Its account was created, or it was revoked, or it expired." and "Its account was created, or it was replaced or revoked already, or it had expired." D4.

### N2. Two measures in one dialog

`invite-limited-1440-light.png`: the first paragraph of the invite dialog runs to x 974, the workspace paragraph under it breaks at about 912. Two right edges in a dialog of 560 px read as an accident. One measure for both.

### N3. On the phone the buttons of a dialog that is offline break apart

`grant-offline-390-light.png`: "Connection lost." and "Cancel" share a line, and "Make instance administrator" stands alone under them, disabled. The reason has left the button it explains. Let the reason take a line of its own above the two buttons.

### N4. The result of the person's own press stands under a standing sentence

`revoke-missing-768-light.png`: under the tabs comes "Registration is open on this instance…", and only then the caution callout "No invitation was revoked…". The callout answers what the person just did, and the sentence was there all the time. Callout first (`Invitations.tsx:72` and `:73` change places).

### N5. The error state quotes a sentence that no real failure has

`list-error-1440-light.png` shows "cursor is not a cursor returned by this API", lower case and with no full stop, because the script sends a bad cursor to get an error. The state itself is right: request ID, copy button and "Try again". A held `500` would show the sentence that a person meets.

### N6. A row that was sent "Just now" and "Expires soon"

`pending-1440-light.png`: the first row reads "Just now" under "Sent" and "Expires soon · 14:24 UTC". An invitation lives seven days, so no real row says both. The script moves the expiry in the database. Moving `created_at` with it keeps the still true to the product.

### N7. The last-administrator refusal names no next step

`admin-last-instance-admin-1440-light.png`: "This instance needs at least one administrator." and "Nothing was changed." The same kind of refusal in an organization, `last_owner`, adds what to do. Here: "Make another account an administrator first."

### N8. The desktop stills are 960 px high

Section 17.1 names 1440 × 900. The same remark as N8 of #65. Nothing hides in the 60 px.

## Shared or older, not conditions

- **P1. The browser's own sentence in the address field.** `invite-invalid-*` shows "Please include an '@' in the email address. 'invalid' is missing an '@'." It is the browser's text for `type="email"`, in the browser's language and tone, and every address field of the kit has it. A sentence of Parcel's own belongs to the kit.
- **P2. On the phone the kit table starts 8 px from the edge.** P1 of #65, unchanged. Seen in `pending-390-*`.
- **P3. The link field draws a gap in `http://`.** P3 of #65, unchanged. Seen in `replaced-390-light.png`.
- **P4. The reason stands far from the button it explains.** "This account does not use two-step sign-in." stands under a row that has five buttons now. On the desktop it is a row away from "Reset two-step sign-in", on the phone three buttons away. Each new action makes it worse, and C5 adds a second reason to the same place. The row needs an order of its own in a later issue: the reason directly under its button, or the disabled actions grouped.
- **P5. The leave dialog has no scope line.** `invitation-leave-*`, as in #61. D6.
- **P6. The row menu keeps the rectangle it read when it opened.** From the source of the kit's `Table.tsx`. It is what C8 (a) shows. A person who turns a phone with the menu open would see the same.
- **P7. The audit log says "Granted" and "Revoked", People says "Make" and "Remove".** `web/src/api/audit.ts:87` and `:88`, "Granted instance administrator right" and "Revoked instance administrator right", are older than this branch. "Revoked" is also the word for an invitation one line further down. "Made instance administrator" and "Removed instance administrator" would match the buttons. D5.

## What passed and needs no change

- **The tabs and the button.** "Accounts" and "Invitations" on the shared `nav.tabs`. The count is absent until the list is read, which happens when the tab opens, and reads "0" when the list is empty. "Invite person" is ink, in the header, on both tabs.
- **The action row.** "Make instance administrator" stands last, and reads "Remove instance administrator" where the fact reads "Yes". On the person's own account it is absent and the old sentence stays.
- **The pending table.** Email, Invited by, Sent and Expires, opened by "Sent", newest first. No Role. At 768 "Sent" gives way, on the phone the name of the person who invited stands under the address. "Expires soon · 14:24 UTC" on one line at 1440 and 768, stacked at 390. "Expired" in the tertiary tone. The sentence about open registration is plain text and absent on an instance by invitation.
- **The invite dialog.** 560 px, scope line, one field. "Enter the whole address. Each invitation is recorded." The workspace sentence with "1 GiB and 5,000 objects", "5 organizations" and "no administrator". The caution callout where no quota is set. "An account has this address already. Find it under Accounts." The duplicate hint that turns the button into "Replace invitation". `429` with "Too many attempts. Try again at 11:26."
- **The sheet.** Title with the address, "Copy this link now. It cannot be shown again.", Link and Expires, "Whoever opens the link can create the account.", "It works once, and for as long as you are an administrator of this instance.", the tick and "Done". Offline, the sheet stays whole.
- **Both link confirmations.** 400 px. "Replace link" is primary, "Revoke invitation" is the solid danger button. The dialog for a row that is gone has the title "This invitation is no longer pending" and "Close" alone, as D5 of #65 asked.
- **Grant and removal.** 560 px with the scope line. The second paragraph is semibold. The caution callout is there only where two-step sign-in is off (`grant` against `grant-two-step`). "The audit log records that you did this." The grant is the primary ink button, "Remove administrator" is the solid danger button. The results read "kai@example.org is an instance administrator now." and "kai@example.org is no longer an instance administrator.", and the script counts no second search.
- **The fresh sign-in step.** "This change needs a sign-in from the last 5 minutes. Sign in again, then retry the change." over the grant, the removal and the recovery link (`grant-recent`, `remove-recent`, `recovery-recent`). The invite dialog keeps "the last hour" (`invite-recent`), which is right: an invitation is no change of the five-minute kind. The script asserts that nothing is sent again by itself.
- **The accept page.** "Create your account", the host under it, "kai@example.org has been invited to localhost:8080.", Name, the fixed address, Password, "Create account" and the provider button. Checking, creating, offline, "Cannot reach the server" and "This invitation does not work" with both sentences.
- **The audit filter.** A section "Instance invitations" in the list of actions, the chip, and the rows "Invited person to the instance" and "Revoked invitation to the instance". The script asserts `action_prefix=instance_invitation.` on the request.
- **Loading, empty, error, denied, offline.** The real header, tabs and button over a skeleton with no count. "No pending invitations" with its sentence and its button. The failure with request ID and "Try again". "Permission required", naming an administrator of this instance. The offline banner with the table kept and the buttons disabled.
- **Dark.** Canvas `#302333`, sidebar and table band `#241B28`, dialog `#3C2F40`, scope bar `#473B3E`. Four layers of one plum.
- **Contrast.** White on the ink button: 6.51 to 1 in light, 4.56 to 1 in dark. The link "Invite": 5.85 to 1 in light, 7.3 to 1 in dark.
- **Decision 31.** Nothing in the dialog, the sheet, the table, the accept page or the source of the request carries a role or the administrator right.

## DESIGN corrections, proposed and not made

- **D1. `404` at the grant and the removal.** The part says "Each refusal shows the server's sentence in the dialog" and names `404` in the line before. Say that `404` is no refusal: as in section 15.38, the dialog closes, the result is removed, and the callout reads "This account no longer exists." See C4.
- **D2. A disabled account.** 0.42 says that a disabled account can lose the right and cannot get it. Add what the page does with that: "Make instance administrator" is disabled for a disabled account, with the reason that "Create recovery link" has, and "Remove instance administrator" is not. See C5.
- **D3. `409` `last_instance_admin`.** The server has it with "This instance needs at least one administrator." and the interface handles it. Section 15.42 does not name it. Add it to "What the server must do", with the next step of N7 if the owner agrees.
- **D4. Instance words for an invitation that ended.** The two sentences of N1, for the dialog "This invitation is no longer pending" and for the callout after a revoke that found nothing.
- **D5. The audit words.** Name the labels of `account.instance_admin_grant` and `_revoke` (P7), the origin of an `account.register` that came from an invitation (C7), and the label of the group as it stands after C6.
- **D6. Captures and the leave dialog.** Say in section 17.1 which widths Part B owes, in numbers: today it says "the same list", and section 15.42 adds 320 and 200%. Say whether the dialog "Leave without copying this link?" carries the scope line in the instance scope.

## Verdict

**Approved after fixes.** The conditions are C1 to C7 and the six points of C8. The nits and the points P1 to P7 are not conditions.

**What a re-check needs.**

- `account-missing` at 1440, 768 and 390, both themes, for C1.
- `invite-loading` and `replace-reading` at 768 and 390, each beside the state that follows it, for C2.
- `invite-no-answer` and `invite-not-replayable` at 1440 and 390, for C3.
- `admin-not-found` after "Close", and the result of a disabled account, at 1440 and 390, for C4 and C5.
- `audit-invitations` at 1440, both themes, with the rows of C8 (d), for C6 and C7.
- The six points of C8.
