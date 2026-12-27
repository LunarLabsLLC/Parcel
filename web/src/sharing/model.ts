import type { Schema } from "../api/client";
import type { Workspace } from "../shell/location";
import { states } from "../storage/object/State";

export type Share = Schema["Share"];
export type UploadOptions = NonNullable<Schema["CreateShareXConfigRequest"]["upload"]>;
export const shares = "/orgs/{org}/projects/{project}/shares";
export const closedReason = "The operator of this instance does not allow share links at the moment.";
export const restoreExpired =
  "This link was revoked more than 10 minutes ago and cannot be restored. Create a new link.";
export const fileName = (s: Share) => s.key.split("/").at(-1) || s.key;
export const signMethods = (w: Workspace) => ({
  download: w.can("object:read") && w.can("shares.create"),
  upload: w.can("object:write"),
});
export const projectPath = (w: Workspace) => ({ org: w.org, project: w.project.id });
export const linkPath = (w: Workspace, link: Share) => ({ ...projectPath(w), share_id: link.id });
export const details = (w: Workspace, link: Share) => w.root + "/sharing/links/" + link.id;
export const objectPath = (w: Workspace, link: Share) =>
  w.root + "/storage/" + link.bucket_name + "?" + new URLSearchParams({ object: link.key });
export const mayUpdate = (w: Workspace, link: Share) =>
  w.can("shares.update.all") || (link.owner?.id === w.me.user.id && w.can("shares.update.own"));
export const mayEdit = (w: Workspace, link: Share) => mayUpdate(w, link) && !link.revoked_at && !!link.file;
export const mayRevoke = (w: Workspace, link: Share) =>
  !link.revoked_at &&
  (w.can("shares.revoke.all") || (link.owner?.id === w.me.user.id && w.can("shares.revoke.own")));
export const mayRestore = (w: Workspace, link: Share) =>
  w.can("shares.update.all") || (mayUpdate(w, link) && link.revoked_by?.id === w.me.user.id);
export const restoreUntil = (link: Share) => (link.revoked_at ? Date.parse(link.revoked_at) + 600000 : 0);
const reaches = {
  open: { label: "Active", tone: "success", icon: "tick-circle" },
  awaiting_scan: states.pending,
  scan_delayed: states.error,
  under_review: states.flagged,
  quarantined: states.quarantined,
  members_only: { label: "Members only", tone: "neutral", icon: "lock" },
  sharing_closed: { label: "Links closed", tone: "caution", icon: "warning" },
} as const;
const ended = {
  expired: "Expired",
  limit_reached: "Limit reached",
  revoked: "Revoked",
  file_deleted: "Object deleted",
} as const;
export function status(link: Pick<Share, "status" | "reach">) {
  if (link.reach !== "ended") return reaches[link.reach];
  if (link.status === "revoked") return { label: ended.revoked, tone: "danger", icon: "danger" } as const;
  return {
    label: link.status === "active" ? "Ended" : ended[link.status],
    tone: "neutral",
    icon: "minus-circle",
  } as const;
}
export const statuses = [
  ...Object.entries(reaches).map(([id, { label }]) => ({ id, label })),
  ...Object.entries(ended).map(([id, label]) => ({ id, label })),
];
export function linkFilter(value: string) {
  if (Object.hasOwn(reaches, value)) return { reach: [value as keyof typeof reaches] };
  if (Object.hasOwn(ended, value)) return { status: value as keyof typeof ended };
  return {};
}
export function expiry(choice: string, now = Date.now()) {
  if (choice === "never") return null;
  const stamp = /^\d+$/.test(choice) ? now + Number(choice) * 1000 : Date.parse(choice + "Z");
  return Number.isFinite(stamp) ? new Date(stamp).toISOString() : null;
}
export function duration(choice: string, now = Date.now()) {
  const at = expiry(choice, now);
  return at ? Math.ceil((Date.parse(at) - now) / 1000) : null;
}
export function uploadQuery(options: UploadOptions) {
  const params = new URLSearchParams();
  for (const [key, value] of Object.entries(options)) if (value != null) params.set(key, String(value));
  return params;
}

export type Draft = {
  kind: "snippet" | "paste" | "files";
  files?: File[];
  text?: string;
  clipboard?: boolean;
  empty?: boolean;
};
export function pasted(data: DataTransfer | null): Draft {
  const files = Array.from(data?.files ?? []);
  if (files.length) return { kind: "files", files, clipboard: true };
  const text = data?.getData("text/plain");
  return text ? { kind: "snippet", text } : { kind: "paste", empty: true };
}
