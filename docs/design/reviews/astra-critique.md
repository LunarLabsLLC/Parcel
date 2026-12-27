# Parcel interface critique

Astra · 27 December 2026 · Design contract 0.1, Folio artwork, theme tokens and API contract. This is a design review before implementation. Running evidence belongs in the [QA record](astra-qa.md).

## What should survive at every size

The clearest idea is that a developer can follow one file from a private bucket to a usable link. Keep the bucket name, exposure and destination visible together. Give object names the strongest weight in a row, reserve Berry for action, and use the blue, rose and amber tiles to distinguish file kinds. Plum layers and thin rules separate surfaces without turning the working area into boxes. The 4 px scale and 36 px rows leave room for a legible checksum in the inspector.

Folio arrives in two pieces, shrinks above the project form and lands at the head of the storage workspace. Its seam belongs on the stage button. Keeping it out of ordinary controls preserves the distinction between choosing a workspace and operating it.

## Adjustments within the contract

1. **Protect the destination first.** On a phone the long organization and project path competes with visibility. Keep the bucket, the visibility word and the current prefix legible. Make ancestors reachable in the path control. Preserve the full key in the inspector and on copy.
2. **Treat a reserved byte as occupied.** Show finished and reserved amounts separately against each bucket limit. An unlimited bucket makes a combined project percentage misleading. The overview can sum bytes and objects and link each constrained bucket to its own remedy.
3. **Keep the user in control of replacement.** Name collisions should be counted before upload, including files dropped onto a folder. Multipart completion has no conditional write in this contract. Explain the replacement risk even after the initial check.
4. **Protect the reveal.** The key belongs in a motionless sheet outside the query cache. Preserve a visible way to finish by keyboard and warn before leaving. Review only the masked state. A signed link is a bearer credential too.
5. **Avoid false precision.** The audit endpoint filters by organization, actor, action, resource type and time. Filtering one returned page cannot establish that a project has no history. Keep scope explicit and offer more results while the cursor exists.

## Decisions for Fable

- Sections 12.3 and 15.5 both assign Space. Prefer selection, with Enter opening details. Keep the browser’s address shortcut available and provide an explicit prefix field.
- Section 15.13 defaults to project credentials. A newly issued organization key would disappear on return. Offer an explicit organization scope next to the project filter and return to the scope just created.
- Section 15.17 places appearance under Account. The requested slice exposes it through Settings. Label it as a device preference until the account API stores it.
- At 1024 px a full sidebar plus an open sheet leaves little room to compare rows. Check the sheet at both 1024 and 834 before deciding whether to move the rail breakpoint.

## Implementation review

The contract now supports a project ID on the audit endpoint and a batch preview endpoint. The running overview uses server-filtered history. The grid requests private previews in batches, and media loads only from the configured separate content origin. The concerns about partial audit pages and per-thumbnail audit events no longer block those views.

The current build assigns Space to selection and Enter to details. The key list includes the project's keys and inherited organization keys, with an explicit scope for each. Settings describes the browser scope of preferences. The sidebar stays open at 1024 px, with an icon rail at 834 px and a drawer at phone width. The [screenshots](astra-qa.md#screenshot-index) show these choices for review. Visual approval remains open.
