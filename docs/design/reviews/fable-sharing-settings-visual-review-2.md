# Sharing settings, visual review 2

Reviewer: Claude Fable 5.2, creative director. Date: 27 Dec 2026. Against `docs/design/DESIGN.md` 0.14. Follows [sharing settings, visual review 1](fable-sharing-settings-visual-review-1.md).

## Verdict

**CHANGES REQUIRED**, on two points. Both are small.

1. **S78.** The fix for S61 that I prescribed does not do what I said. The settings table now gives its first column a quarter more room than it needs and takes that room from the controls. At 768 seven of eight selects are cut.
2. **S79.** 71 of the 112 states were not captured again. Their files are older than this round's changes to shared code, so they cannot show that nothing else moved.

S58 to S70 are fixed and verified by screenshot, apart from that side effect of S61. Six of the seven missing states are captured. When S78 is fixed and all states are captured again, the next round is a short check.

## What was reviewed

`docs/design/reviews/screens/phase2-sharing/` holds 878 files and 112 names. 328 files, 41 names, were taken at 17:06 to 17:08 on 27 Dec 2026, after the fixes. 550 files, 71 names, are still those of 16:24, from before them. `phase2-moderation-change/` holds 16 files of 17:08. The eight `closed-link-stopped` files in `screens/` are the same files as those in `phase2-sharing/`.

| Pass | States | How |
| --- | --- | --- |
| Signed URL form | The fourteen `signed-url` states | Full size at 1024 light. The three refusals also at 390, `signed-url-menu` at 390 light, `signed-url-disabled` at 390 dark |
| Project settings | `settings-changed`, `-stricter`, `-locked`, `-readonly`, `-offline`, `-invalid`, `-error`, `-save-error`, `settings` | Full size at 1024. `settings-changed` also at 768 and 390, `settings` at 768, the header rows of `settings` and `settings-readonly` at 1440 |
| Organization policy | `policy-set`, `-periods`, `-visibility`, `-personal`, `-error` | Full size at 1024 light. `policy-periods` also at 1440, 768 and 390 |
| Dialogs and upload tools | `edit-first-password`, `create-required`, `tools-off`, `tools-locked` | Full size at 1024 light |
| Stopped link | `closed-link-stopped` | 1440 light and dark, 768 light, 390 light and dark, beside the `404` and `403` notices |
| Dismiss dialog | `moderation-changed`, `moderation-changed-unblocked` | All 16 files: four at full size, twelve at about 50 % |
| Sweep | All 41 recaptured states | 390 light, 390 dark, 1024 dark, 768 dark and 1440 light, every file, at 26 % to 55 % |

Code read: `web/src/storage/object/Sign.tsx`, `web/src/sharing/settings/Settings.tsx`, `model.ts` and `Settings.module.css`, `web/src/sharing/rules.ts`, `web/src/admin/cases/Decision.tsx`, `packages/ui/src/controls/Fields.module.css` and `Choices.tsx`, `web/tests/sharing/captures/capture.mjs`, `settings.mjs` and `fixture.mjs`. Nothing was built or run.

**Limits of the evidence.**

- **The 71 earlier states were not swept.** Their files are from before the fixes. Sweeping them again would test old pictures. See S79.
- The sweeps were at reduced size. A label cut by a few letters can pass unseen at that size.
- Most of the 41 states were not opened at 1440 dark, 1024 light or 768 light.
- The cause I give for S78 is read from measured widths and from the CSS specification. I did not run the page to confirm it.

## S58 to S77

| Finding | State | Seen in |
| --- | --- | --- |
| S58 refused download arms an upload | **Fixed.** "Download" stays chosen and disabled, no upload field, primary button disabled. The capture asserts it (`fixture.mjs:17-20`) | `signed-url-password-object-1024-light.png`, `signed-url-password-policy-390-dark.png`, `signed-url-operator-1024-light.png` |
| S59 "settings changed" out of view | **Fixed.** The callout is at the top, in view, at four widths, with no old toast. The capture asserts both | `settings-changed-1024-light.png`, `settings-changed-768-light.png`, `settings-changed-390-light.png` |
| S60 wrong level in "not set here" | **Fixed.** "Parcel's default: 30 days" beside "7 days, This project", with "Shortened to this project's longest lifetime, 7 days.", also under a locked line. The organization's page reads "Parcel's default" alone with its line | `settings-stricter-1024-light.png`, `settings-offline-1024-dark.png`, `policy-set-1024-light.png` |
| S61 rule names break at 768 | **Fixed, with a side effect: S78** | `settings-768-light.png` |
| S62 text 8 px above its row | **Fixed** | `settings-readonly-1024-light.png`, `settings-stricter-1024-light.png` |
| S63 offline | **Fixed.** Disabled selects read as disabled, one line in place of the second callout, gutter at 390 | `settings-offline-1024-dark.png`, `settings-offline-390-light.png` |
| S64 loading error | **Fixed.** "The sharing settings could not be loaded." and "The sharing policy could not be loaded.", at the gutter | `settings-error-1024-light.png`, `policy-error-1024-light.png` |
| S65 fragment under "Folder" | **Fixed** | `settings-invalid-1024-light.png` |
| S66 "Set by Acme ." | **Fixed** where captured again. `create-policy-changed` is an old file and still shows the gap: S79 | `tools-locked-1024-light.png`, `tools-off-1024-light.png`, `create-required-1024-light.png` |
| S67 where the download sentence stands | **Fixed.** Under the method. A refusal is a `caution` callout | `signed-url-protected-1024-light.png`, `signed-url-password-object-1024-light.png` |
| S68 struck segment | **Fixed** | `signed-url-requires-password-1024-light.png` |
| S69 "Done" as primary | **Fixed.** "Copy signed URL" is primary, "Done" default, both in the action row | `signed-url-created-1024-light.png` |
| S70 dismiss dialog | **Fixed.** Both bodies are those of 0.14. The two result sentences are built (`Decision.tsx:205-206`) and not captured | `moderation-changed-1024-light.png`, `moderation-changed-unblocked-1024-light.png` |
| S71 "From This project" | Open, note | `settings-changed-390-light.png` |
| S72 "None" in `code` | Open, note | `settings-stricter-1024-light.png` |
| S73 lock against three lines | Open, note. The same in the table's locked lines | `signed-url-disabled-390-dark.png`, `settings-locked-1024-light.png` |
| S74 review table at 390 | Open, note. About 10 px between "Attached storage" and "Members only" | `settings-review-390-light.png` |
| S75 chosen option cut | Worse: S78 | `settings-768-light.png` |
| S76 heading on its label | Open, note. `key-create` was not captured again and its code did not change | |
| S77 missing states | **Six of seven captured.** The bucket's own choice waits for the merge, as agreed | `closed-link-stopped-1440-light.png`, `edit-first-password-1024-light.png`, `signed-url-download-only-1024-light.png`, `signed-url-upload-only-1024-light.png`, `signed-url-menu-390-light.png`, `policy-periods-768-light.png`, `policy-set-1024-light.png`, `policy-personal-1024-light.png` |

## Must fix

### S78. The table gives the rule names room the controls need

`settings-768-light.png`, `settings-changed-768-light.png`, `settings-stricter-1024-light.png`, `settings-readonly-1024-light.png`, `settings-1440-light.png`.

This comes from my own advice. For S61 I prescribed `width: max(19%, 9.75rem)` for the first column and did not test it. The build did exactly that (`web/src/sharing/settings/Settings.module.css:39-41`).

What the captures show. The first and the last column are equally wide at every width:

| Width | Rule | Applies here | From | In this project |
| --- | --- | --- | --- | --- |
| 1440 | 326 px | 286 px | 206 px | 326 px |
| 1024 | 262 px | 230 px | 166 px | 262 px |
| 768 | about 205 px | 146 px | 112 px | about 210 px |

The longest rule name, "Members may choose", is about 139 px. By the rule of the round before, a first column of 19 %, the controls had 349 px at 1024. They have 262 px now.

These are the widths two columns without a width would get. The CSS specification lets a browser treat a math function that holds a percentage as `auto` on a table cell, and the measured widths fit that. So the rule has no effect, and the rule names stay on one line only because the column got far more than it asked for.

What it costs:

1. **768.** In `settings-768-light.png` seven of eight selects are cut: "Parcel's default: 30 …", "Acme's value: 90 da…", "Acme's value: Anyo…", "shares-509548ae · …", "Parcel's default: Ra…", "Parcel's default:…" and "Parcel's default: Me…". Only "Parcel's default: Yes" is whole. The option names the level above and its value, and the value is the part that is cut.
2. **1024.** "Parcel's default: Anyone wit…" stands beside "Anyone with the link and the password, This project". A person cannot tell whether Parcel's default asks for a password. That is the case S60 was fixed for. "Parcel's default: Members o…" is cut too.
3. **The read-only tab.** With three columns the first takes all that is left: 524 px at 1024 and 652 px at 1440. "30 days" stands half a screen from "Links expire after", with nothing to lead the eye across.

Fix:

1. Give the first column a plain length: `width: 10.5rem`. That is 139 px of text and 24 px of padding, with 5 px to spare. No math function with a percentage on a table cell.
2. Columns two and three keep their percentages. The controls then get 356 px at 1024 and 242 px at 768.
3. Cap the read-only table at 48rem, as the organization's table is, so a value stands beside its rule.
4. Keep the assertion that no rule name wraps. Add two: the first column is at most 11rem wide at 768 and wider, and the chosen option of "Links expire after" is not cut at 768 (`scrollWidth <= clientWidth`).

After the fix the two longest labels are still cut at 768, "Parcel's default: Members only" and "Parcel's default: Anyone with the link", and "Acme's value: Anyone with the link and the password" at every width. That stays accepted as S75.

### S79. 71 states were not captured again

Two shared files changed at 16:57, after the files of those 71 states were taken at 16:24:

- `packages/ui/src/controls/Fields.module.css`: the look of every disabled field, select and segment.
- `web/src/sharing/Fields.tsx`: the create and edit dialogs and the upload tools form.

One case is certain. `create-policy-changed-1024-light.png` still reads "Required by Web assets ." with the gap of S66, because it is the old file. Every state with one of those dialogs, the upload tools form, a disabled field or a disabled segment may look different now, and no file on disk shows it.

Fix: run the full capture after S78, all 112 states. The directory holds files of two runs, so a run does not remove the files it does not write. Empty the directory first, or say in the hand-over which run made which files.

## Should fix

### S80. "Acme allows at most 30 days." for a limit Acme did not set

`settings-invalid-1024-light.png`, `settings-stricter-1024-light.png`.

The row "Longest lifetime" reads "30 days", "Parcel's default", and under its select "Acme allows at most 30 days." Two names for one level in one row. Acme set no limit in these states.

I missed this in review 1. It is the fault of S60 in another line. Cause: `web/src/sharing/settings/Settings.tsx:256` prints the organization's name whatever `sources` says.

Fix: name the level that the organization's answer gives in `sources.max_expires_in_seconds`. "Acme allows at most 90 days." for `organization`. For `default`, "This instance allows at most 30 days.", which is what the create dialog says (`web/src/sharing/rules.ts:13`, `create-required-1024-light.png`).

## Notes

### S81. The open list at 1024 is not under its control

`policy-periods-1024-light.png`, `policy-visibility-1024-light.png`, and their dark files. The list starts 178 px to the right of the select's left edge. At 1440, 768 and 390 it starts at that edge (`policy-periods-768-light.png`). The capture opens the list once and then changes the width (`web/tests/sharing/captures/capture.mjs:158-162`), so this is most likely the capture and not what a person sees. Close the list and open it again at each width, so the four files show the same thing.

### S82. "Nobody in Mira Okafor can make a link that lives longer."

`policy-personal-1024-light.png`. A personal organization has its owner's name. For it: "No link of yours can live longer. Public buckets and CDN zones are not share links and do not expire."

### S83. A failed save says "Parcel could not finish this request."

`settings-save-error-1024-light.png`. The callout is in view and the choices stay, which is right. It does not say what failed. "The sharing settings were not saved. Your choices are kept." and on the organization's page "The sharing policy was not saved. Your choices are kept."

### S84. Still not captured

| Missing | Why it matters |
| --- | --- |
| The result after a changed object's case is dismissed | "The object awaits a new scan." and "The object is available again, not scanned." are built and not seen |
| "Folder" disabled while offline | The one disabled text field of the page. In `settings-offline` the organization decides it, so it is a locked line there |
| An open select on the project's page | The lines "Longer than the longest lifetime." and "A password is required." are seen on the organization's page only |
| The bucket's own choice, and the label "Members only" | After the merge, as agreed |

## What holds

- **The refusals of "Create signed URL".** All four, at four widths in both themes. A refusal no longer changes what the primary button does.
- **A person with one method.** The method is a line of text, and the form is otherwise the same. `signed-url-download-only-1024-light.png`, `signed-url-upload-only-1024-light.png`.
- **The row menu.** "Create signed URL" is disabled with its reason as text under it, readable on touch. `signed-url-menu-390-light.png`.
- **The stopped link.** "This link no longer works" and "Ask whoever sent it for a new one.", with no link, in the shape of the other three notices. `closed-link-stopped-1440-light.png`, `closed-link-stopped-390-dark.png`.
- **The password line in the Edit dialog.** `edit-first-password-1024-light.png`.
- **The organization's page with its own values**, and the lines for a value its own limit changed. `policy-set-1024-light.png`.
- **Options that cannot be saved** are disabled in the open list, with one line that says why. `policy-periods-768-light.png`.
- **The dismiss dialog** for a changed object, blocked and not blocked, at four widths in both themes.
- **Icons.** The registry holds 58 glyphs, unchanged. No code comment in the directories read.

## DESIGN.md

No change in this round. The brief owes nothing for S78 to S84: they are faults of the build, of the capture, or of my advice in review 1.

## Summary

The round fixed what it set out to fix. Thirteen findings are verified by screenshot, and six of the seven missing states are captured. Two things stop the approval. The column rule I prescribed for S61 has no effect, and the table takes from the controls what it gives to the rule names: at 768 seven of eight selects are cut, and the read-only tab puts a value half a screen from its rule (S78). 71 states still show files from before this round's shared changes, so the sweep for regressions covers the 41 new ones only (S79). One should-fix follows, a wrong level in the line under "Longest lifetime" (S80). Four notes are new and five from review 1 stay open.
