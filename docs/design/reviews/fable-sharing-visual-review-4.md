# Sharing, visual review 4

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. Against `docs/design/DESIGN.md` 0.13. Follows [visual review 3](fable-sharing-visual-review-3.md).

## Verdict

**APPROVED.**

The condition of review 3 holds. The route line of a link's page is whole at every width, also with a password and with a bucket name of 63 characters. S48 to S55 are fixed, and the sweep found no regression.

This is the creative director's approval of the visual design of the Phase 2 sharing screens. It is one of the three approvals a major interface decision needs.

**What the approval covers.** The 65 states of reviews 1 to 3, and `links-rest`, `links-hover`, `links-menu`, `detail-long-bucket` and `key-permissions`.

**What it does not cover.**

| Left out | Why |
| --- | --- |
| The Settings tab of Sharing | Not built (S28) |
| The transfers dock | Its own review (S32, S47) |
| The danger tokens in dark | A question for the brief (S30, S31) |
| The form "Create signed URL": `signed-url-disabled`, `signed-url-expiry` | New in 0.13 and part of object storage, not of the sharing screens. Seen, not reviewed. Two differences from the brief are noted as S56 and S57 |
| The other additions of 0.13 | Not built or not captured: the two rules of section 15.37, the bucket's own choice, the label "Members only", and the line under "Password" in the create dialog |

## What was reviewed

558 files in `docs/design/reviews/screens/phase2-sharing/`, all taken again at 15:58 on 27 Dec 2026: 72 names. Because the whole set is new, the check went beyond the files of S48 to S55.

| Pass | States | How |
| --- | --- | --- |
| S48 | `detail-password`, `detail-long-bucket` | 768, 1024, 1440 and 390, light and dark, the route line at full size |
| S49 to S55 | The files each finding named | Full size, light and dark where a dark file exists |
| 390 light | All 70 that have a 390 file | Every file, at about 77 % |
| 1024 light | All 69 that have a 1024 file | Every file, at about 45 % |
| 390 dark | All 70 | Every file, at about 58 % |
| Upload keys table | `tools-keys` | 768 light, 1024 dark, 1440 light, at full size |

Code read: `web/src/sharing/Sharing.module.css`, `packages/ui/src/controls/Fields.module.css`, `web/src/sharing/quick/Quick.module.css`, `web/src/access/Access.module.css` and `web/tests/sharing/captures/capture.mjs`. Nothing was built or run.

**Limits of the evidence.**

- The sweeps were at reduced size. A label cut by a few letters can pass unseen at that size, as review 3 said of S48.
- 1024 dark, 768 and 1440 were not swept in this round. They were checked for S48 and for the upload keys table. Reviews 2 and 3 swept 1024 dark and 768 light on the set before this one.

## S48 to S55

| Finding | Result | Shown by |
| --- | --- | --- |
| S48 Route line cut at 768 with a password | **Fixed** | `detail-password-768-light.png`, `detail-password-768-dark.png`: "Anyone with the link and the password" is whole, and the bucket name and the address end in an ellipsis. `detail-long-bucket-768-light.png`, `-768-dark.png`, `-1024-light.png`, `-1024-dark.png`: the 63-character name is shortened and the last step is whole. `detail-long-bucket-1440-light.png`, `-1440-dark.png`: all three steps whole. `detail-long-bucket-390-light.png`, `-390-dark.png`: stacked, no step wider than the line |
| S49 Placeholder 13 px beside 16 px values | Fixed | `links-390-light.png`, `create-390-light.png` |
| S50 Files table cuts a name beside empty space | Fixed | `quick-files-390-light.png`, `quick-files-390-dark.png`: no Kind column, "deployment-notes.txt" whole. `quick-files-1024-light.png` keeps Kind |
| S51 The key form scrolls inside itself | Fixed | `key-create-390-light.png`, `key-create-390-dark.png`: one scroll, the heading whole |
| S52 Permissions pair unrelated boxes | Fixed | `key-permissions-390-light.png`, `key-permissions-390-dark.png`: Create alone, then own and all of each verb in one row |
| S53 Last step of the stacked route line starts further left | Fixed | `detail-390-light.png`, `detail-long-bucket-390-light.png`: three names on one left edge |
| S54 Five states show a scrollbar | Gone | `create-policy-changed`, `key-create`, `tools-revoke`, `tools-rotate`, `tools-rotated` at 390 in both themes, and the three `tools-` states at 1024 light |
| S55 No picture of the phone row menu | Fixed | `links-menu-390-light.png`, `links-menu-390-dark.png`: "Link summary" with `info-circle`, "Open details" with `arrow-right3`. S46 is now confirmed by a picture |

The capture script now asserts what review 3 asked for: the route line is measured from side to side as well (`capture.mjs:90-91`), and `.main` may not scroll when it holds a `.scroll` area (`capture.mjs:49`). The fix of S48 is at `Sharing.module.css:107-124`: the line no longer scrolls sideways, the first steps shrink and the last does not.

## Notes, outside the approval

Both are about the form "Create signed URL" (`web/src/storage/object/Details.tsx`), built against 0.13 while this round ran. They do not touch the verdict. They belong to the review of that form.

### S56. After `presigned_links_off` the form stays

`signed-url-disabled-390-light.png`, `signed-url-disabled-1440-dark.png`, `signed-url-disabled-768-light.png`.

The callout reads "Not created. Signed URLs are not allowed in Web assets now. Create a share link instead." Under it the method, "Expires in" and an enabled primary button "Create signed URL" remain. Pressing it again can only be refused again.

Section 15.37 of 0.13 says: the form gives way to the locked line, and a person with `shares.create` gets the default button "Create link", which opens the create dialog for this object.

### S57. The lifetime refusal is a callout, and the refused period stays chosen

`signed-url-expiry-390-light.png`, `signed-url-expiry-1440-light.png`, `signed-url-expiry-768-dark.png`.

"Longer than Web assets allows now. The longest is 15 minutes." stands as a `caution` callout under the field, while "1 hour" is still chosen.

Section 15.37 of 0.13 says: the sentence stands under "Expires" as the field's own message, the form reads the settings again, and "Expires" then offers nothing longer than a person may choose.

## Still open by earlier ruling

- S28: the Settings tab is not built.
- S30, S31: in dark, danger reads as orange, also on solid buttons, and a disabled primary button reads as a quiet one. Still mine to settle in the brief.
- S32, S47: the transfers dock covers the list (`quick-dock-390-light.png`) and stays open when empty (`object-replace-1024-light.png`).

## Icon audit

The registry holds 58 glyphs, unchanged. No code comment in `web/src/sharing`, `web/src/transfers`, `web/src/access`, `web/src/storage`, `packages/ui/src` or `web/tests/sharing/captures`.

## Summary

S48 was the one must-fix of review 3, and it is fixed: the route line holds at 390, 768, 1024 and 1440, in both themes, with a password and with the longest bucket name the contract allows. S49 to S55 are fixed too. Three sweeps of the new set found no regression. The Phase 2 sharing screens are approved, without the Settings tab, the transfers dock, the dark danger tokens and the 0.13 additions. The form "Create signed URL" differs from 0.13 in two places, S56 and S57, and needs its own review.
