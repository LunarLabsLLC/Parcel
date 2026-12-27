import { api, type Schema } from "../../api/client";
import { type Case, categories, statuses, severity } from "../queue/model";
export type Decision = Schema["ModerationActionRequest"]["action"];
export async function submitDecision(
  id: string,
  request: { body: Schema["ModerationActionRequest"]; headers: { "Idempotency-Key": string } },
) {
  return (
    await api.POST("/admin/moderation/cases/{case_id}/actions", {
      params: { path: { case_id: id } },
      ...request,
    })
  ).data!;
}
export const results = {
  dismiss: "Case dismissed",
  remove: "Object removed",
  suspend_owner: "Organization suspended",
  quarantine: "Object quarantined",
  place_hold: "Legal hold placed",
  release_hold: "Legal hold released",
};
export function confirmation(c: Pick<Case, "content" | "id" | "organization">, action: Decision) {
  if (action === "suspend_owner") return c.organization?.slug;
  if (action === "remove" || action === "release_hold" || (action === "dismiss" && c.content === "retained"))
    return c.id.slice(0, 8);
}
export function matches(expected: string | null | undefined, value: string) {
  return expected === undefined || (!!expected && expected.toLowerCase() === value.trim().toLowerCase());
}
export const isAttached = ({ file }: Case) => file != null && "attached" in file && file.attached === true;
export function available(c: Case) {
  const live = c.content === "in_bucket";
  const kept = !isAttached(c) && (live || c.content === "retained");
  const active = c.status === "open" || c.status === "quarantined";
  const options: Decision[] = [];
  if (c.legal_hold) options.push("release_hold");
  else if (kept) options.push("place_hold");
  if (active) options.push("dismiss");
  if (c.status === "open" && live) options.push("quarantine");
  if (active && kept) options.push("remove");
  if (c.organization?.slug && !c.organization.suspended) options.push("suspend_owner");
  return options;
}

export const changedAtSource = (c: Case) => "content_changed" in c && c.content_changed === true;

export function differences(before: Case, now: Case) {
  const lines: string[] = [];
  if (now.category !== before.category)
    lines.push(
      "Category is now " +
        categories[now.category] +
        (now.severity !== before.severity ? ", and severity is now " + severity[now.severity] : "") +
        ".",
    );
  if (now.status !== before.status) lines.push("Status is now " + statuses[now.status] + ".");
  const reports = now.report_count - before.report_count;
  const findings = now.findings.length - before.findings.length;
  if (reports > 0) lines.push(reports + (reports === 1 ? " new report." : " new reports."));
  if (findings > 0) lines.push(findings + (findings === 1 ? " new finding." : " new findings."));
  if (now.legal_hold !== before.legal_hold)
    lines.push(now.legal_hold ? "A legal hold was placed." : "The legal hold was released.");
  if (!!now.organization?.suspended !== !!before.organization?.suspended)
    lines.push(
      now.organization?.suspended
        ? "The organization was suspended."
        : "The suspension of the organization was lifted.",
    );
  if (changedAtSource(now) && !changedAtSource(before))
    lines.push("The object changed at its source after the finding.");
  if (now.content !== before.content) {
    if (now.content === "retained") lines.push("The object left its bucket. Parcel keeps a copy.");
    if (now.content === "deleted") lines.push("The object was deleted. Parcel holds no copy.");
  }
  return lines.length ? lines : ["Nothing that this page shows reads differently."];
}
