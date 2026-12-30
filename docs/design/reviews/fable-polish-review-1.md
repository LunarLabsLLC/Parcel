# Web polish pass, visual review 1

Reviewer: Claude Fable 5.2, creative director. Date: 30 Dec 2026. For GitHub issues #58, #60, #66, #67 and #70. Against `docs/design/DESIGN.md` 0.36, sections 7.3, 11.1, 11.2, 11.4, 11.10, 15.30, 15.33 and 15.40.

Reviewed: branch `fix/web-polish` at `b483ae0`, "test(web): find the sharing field hint outside the popup", based on `a2ea20c`. The captures are in the worktree `t3-1be00801-e9e3ad87d8828415`, in `docs/design/reviews/screens/phase2-polish/`, as `before/` and `after/`.

## Verdict

**APPROVE.** Each of the five fixes does what its issue asks, and the captures show it in light and dark at 1440, 768 and 390. Four small things are left as follow-up nits. None is a condition.

| Issue | Commit | State | Seen in | Left over |
| --- | --- | --- | --- | --- |
| #58. Read-only fields fail contrast | `f1737cf` | Fixed | Captures, source and tokens | N1, N2 |
| #60. Typographic quotes and apostrophes | `28d508b` | Fixed | Captures and a grep of the source | Nothing |
| #66. A note for `quota:manage` without `bucket:read` | `611124b` | Done | Captures and source | Nothing |
| #67. Pending buttons, the seam, the two focus rings | `ee465b4` | Fixed, all four | Captures and source | N4 |
| #70. Locked dialogs, addresses, the mark, the toast | `969ce25` | Fixed, all four | Captures and source | N3, which is older than this branch |

**What this covers.** The design review alone, from the captures and the source of the branch. It does not stand for a review by Astra or by Opus.

## What was reviewed

| Pass | Files | How |
| --- | --- | --- |
| Every state after the change | All 96 stills of `after/`, on the six sheets `after-<width>-<theme>.png` | Six sheets, at sheet size |
| The detail of each fix | 25 stills of `after/` and 9 of `before/` | Each still at full size |
| Before, as a whole | `before-1440-light.png` | One sheet |
| Source | The diff from `a2ea20c` to `b483ae0` in `packages/ui`, `web/src`, `web/tests` and `DESIGN.md` | Read |
| #60 | `web/src` and `packages/ui/src` at `b483ae0` | Grep, eight patterns |
| #58 | `packages/tokens/tokens.css` at `b483ae0` | The contrast of each theme, computed |

Not done: I ran no build, no test and no browser. The tests of the branch are read and not run by me. Both sandboxes were suspended when I looked and I did not start one.

## Each issue

### #58. Read-only fields

`after/58-create-google-*`, `after/58-edit-*`, against `before/58-edit-1440-light.png`.

- The kit has one rule, `.field[data-readonly] .input` on `bg-sunken`, and the text stays `text-primary`. "Issuer" is read only and no longer disabled, on the Google form and on a saved provider. "Kind" on a saved provider is a read-only field with "OpenID Connect" in place of a disabled select.
- Contrast, computed from the tokens: 15.43:1 in Light and 16.11:1 in Dark, which are Astra's figures. The lowest of the seven themes is Lamplight at 13.46:1.
- "Redirect address" takes the same ground now. Section 11.2 asks for that, and before the change no rule gave it, so the field stood on `bg-canvas`. A gain that the issue did not ask for.
- **Disabled still looks disabled.** The rule for `[data-disabled]` is not touched and stands after the new one, so a field that is both takes the disabled look. `text-disabled` on `bg-disabled` is 1.76:1 in Light and 3.29:1 in Dark, as before. In the captures the disabled buttons are as they were: "Sign in" and "Sign in with a passkey" offline (`after/70-offline-mark-*`), "Reset two-step sign-in" (`after/67-expiry-*`) and "Done" (`after/67-checkbox-*`). No still of `after/` holds a disabled field, so for fields this rests on the source.
- **Other read-only fields.** The issue asks to check them. Three fields in `web/src` are still disabled: "Largest object" and "Retention in days" in the policy, and "Folder" in the sharing settings. Each is disabled while offline or while saving, and the first also while no limit is set. That is a control that is off and not a value to read. None is the case of #58.

### #60. Quotes and apostrophes

`after/60-delete-role-*`, `after/60-sign-on-*`, `after/60-project-member-*`, against `before/60-delete-role-390-light.png`.

- The titles read `Delete role “Release bot”?` and `Turn off “Dex”?`, and the sentences read "a project’s Access page" and "the server’s configuration".
- **Missed straight marks: none found.** In `web/src` and `packages/ui/src` no string and no line of text holds an apostrophe inside a word, an escaped quote, an HTML entity for a quote, or a straight quote around a word. The single-quoted strings that hold a `"` are 15, and all are selectors or shell commands.
- **Wrongly curled mono values: none found.** 112 lines hold a typographic mark. None stands inside `code`, a command, a value that is copied or a value that is sent. The commands of `sharing/tools/setup.ts` keep their straight quotes, and `PARCEL_REGISTRATION` and its like stand in `code` beside curled text.
- The templates of `backend/internal/publicpage` hold no apostrophe and no quote in their text, so nothing is owed there.

### #66. The note in the role form

`after/66-role-quota-*`.

- With "Quotas, Manage" ticked and "Buckets, Read" not, one line stands under the group: "Without “Buckets, Read”, members can open Running uploads only by its address." It is the `caption` of the two lines the form has already, under "Organization" and under "Share links", it names the permission as the sentence about disabled boxes does, and it has `role="status"`. It takes one line at 1440 and 768 and two at 390.
- "Running uploads" is a link to the page in a new tab, so the form keeps what was ticked. The app's links to the guides are built the same way, as text with no glyph.
- It is the fix that N69 of quotas visual review 4 recommended, and no row was added to the sidebar.

### #67. Pending buttons and focus rings

| Item | Before | After | Captures |
| --- | --- | --- | --- |
| A pending button without an icon | "Sign out everywhere" grew by about 24 px and "Cancel" moved left | The button and "Cancel" keep their place. The spinner stands over the centre and the label is not drawn | `70-locked-67-pending-*` against `70-address-67-ready-*` |
| A pending button with an icon | Kept its width | Keeps its width | `67-icon-pending-*` against `67-icon-*` |
| K1. The seam of the stage button | Moved about 4 px to the right while pending | Holds. The spinner stands where the arrow stood | `67-stage-pending-*` against `67-stage-*` |
| K2. The ring of the check box | Square corners | Radius `sm` | `67-checkbox-*` |
| F1. The ring of the expiry time | Touched the "s" of "expires", and the tooltip touched the ring | A step of room on the left, and the tooltip 8 px under the ring | `67-expiry-*` |

The new line of section 11.1 says what the build does: "Without an icon, the spinner sits over the centre of the label." The label stays in the button for assistive technology.

### #70. Dialogs, addresses, the mark and the toast

| Item | Before | After | Captures |
| --- | --- | --- | --- |
| P2. A locked panel loses its × | The dialog shrank while it sent | The dialog has one size and one place in both stills. The × is hidden and takes no press | `70-locked-67-pending-*` against `70-address-67-ready-*` |
| P3. An address breaks after @ | "Sign out jon@" / "example.org everywhere?" at 390 | "Sign out jon@example.org" / "everywhere?" | `70-address-67-ready-390-*` |
| P4. The mark after a theme change while offline | A broken image with the word "Parcel" | The mark of the new theme | `70-offline-mark-*` |
| F1. One word alone in a toast | "…Sign-in and security has" / "more." | Three lines of like length | `70-toast-*` |

P4 draws both marks and hides one. The hidden one has `hidden`, so it is read once and one element alone carries the name of the view transition.

## Follow-up nits

None is a condition. N1 and N2 come from this branch, N3 is on `main`, and N4 asks for nothing.

| Nit | Capture | Severity | Fix |
| --- | --- | --- | --- |
| N1. A field that is read only while its form sends takes the ground of a fixed value | `after/67-stage-pending-*`: "Password" is on `bg-sunken` and "Email" is not. `before/` has both on `bg-canvas` | Low | Key the ground on a fixed value and not on every read-only field |
| N2. "Kind" on a saved provider does not say that it is fixed | `after/58-edit-*` | Low | One sentence under the field |
| N3. "theirsign-in" in the sign-out dialog | `after/70-address-67-ready-*` and `after/70-locked-67-pending-*`, and the same in `before/` | Low, and it is a word in bold in a security dialog | One space |
| N4. At 390 the tooltip of the expiry time lies on the label of "Revoke link" | `after/67-expiry-390-*` | Trivial | None |

**N1.** The new rule follows `data-readonly`, and about a dozen fields are read only for the length of a request alone: the password of sign-in, the code step, the recovery form, "Find an account", the fields of the provider form and others (`isReadOnly={busy}` and its like). Each now changes its ground at the press and back at the answer. On sign-in one of the two fields does it. The contrast is not touched, so it is a matter of look alone. My decision for the design: `bg-sunken` on a field means a value that is fixed or that Parcel made, and a field that waits for an answer keeps `bg-canvas`, because the button's spinner already says that the form is sending. A way to build it: `Field` takes one more word, say `fixed`, which sets read only and the attribute the rule follows. It is wanted for "Kind", "Issuer" when saved or Google, "Redirect address", the email of an invitation (`auth/Stage.tsx:273`), and the two notes that stay for copying (`admin/cases/Decision.tsx`, `admin/policy/Attestation.tsx`). It is small enough for this branch if the lead wants it there, and an issue otherwise.

**N2.** In Light and Dark the sunken ground differs from the canvas by 1.08:1 and 1.12:1, and in OLED and both high-contrast themes the two are equal. So a fixed field is told by its sentence. "Issuer" has one, "The issuer cannot change after saving.", and "Kind" has none. Add `hint="The kind cannot change after saving."`, which is the wording of section 15.30.

**N3.** `web/src/admin/people/SignOut.tsx:74` ends a line of text with "their" and starts the next with `{signIn}`, and JSX drops the space between them. Section 15.40 writes "their sign-in". Put `{" "}` after "their". I searched `web/src` for the same pattern, a word at the end of a line before an expression and an expression at the end of a line before a word, and this is the one place. It came with #62 and is on `main`. My two reviews of #62 did not catch it.

**N4.** With 8 px under the ring the tooltip reaches the button below on a phone. It shows on hover and on keyboard focus, and it closes when the pointer or the focus moves on to that button, so nothing is asked.

## DESIGN.md

For version 0.37, which is mine to write. None of it holds the branch.

- **Section 11.2.** One line for a value that is fixed and that Parcel did not make: a read-only field on `bg-sunken` with `text-primary`, no copy button, and the sentence that says why under it. And the decision of N1: a field that is read only while its form sends keeps `bg-canvas`.
- **Section 15.30.** "Kind" on a saved provider is a read-only field with its sentence, where the page still says a select.
- **Section 15.33.** The sentence under "Quotas", with its link and when it shows.
- **Section 15.20.** The table of the report page says that the spinner "stands before its label". With the new line of 11.1 that is true of a button with an icon alone. The page is rendered by the server, outside the kit, so the brief decides whether it follows 11.1 or stays as it is.
