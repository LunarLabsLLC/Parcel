import { format } from "../quotas/limits";
import { date } from "@parcel/ui/core";
import type { Schema } from "../api/client";
import { display, labels, type Rule, type Value } from "../sharing/settings/model";

type Event = Schema["AuditEvent"];
export function sharingChanges({ action, metadata, resource }: Event) {
  const fields: Record<string, string> = {};
  const before = (metadata.before ?? metadata.from ?? {}) as Event["metadata"];
  const after = (metadata.after ?? metadata.to ?? {}) as Event["metadata"];
  const change = (key: string, label: string, format: (v: unknown) => string) => {
    if (before[key] === after[key]) return;
    fields[label] = (key in before ? format(before[key]) + " → " : "") + format(after[key]);
  };
  if (action === "upload.end" || action === "organization.uploads_end") {
    if (typeof metadata.uploads === "number") fields.Uploads = String(metadata.uploads);
    if (typeof metadata.bucket === "string") fields.Bucket = metadata.bucket;
    if (typeof metadata.part_number === "number") fields.Part = String(metadata.part_number);
    if (typeof metadata.held_bytes === "number") fields.Held = format("bytes", metadata.held_bytes);
    if (typeof metadata.received_bytes === "number")
      fields.Received = format("bytes", metadata.received_bytes);
    if (typeof metadata.started_at === "string") fields.Started = date(metadata.started_at, true);
    const sender = metadata.sent_by as Schema["AuditActor"] | null;
    if (sender) fields["Sent by"] = sender.name;
    if (typeof metadata.held_objects === "number")
      fields["Objects held"] = format("objects", metadata.held_objects);
  } else if (action.endsWith("quota_update")) {
    if (action === "instance.quota_update")
      fields.For = metadata.kind === "personal" ? "Personal organizations" : "Organizations";
    const empty = action === "organization.quota_update" ? "Instance default" : "No limit";
    change("quota_bytes", "Storage quota", (v) => (v == null ? empty : format("bytes", Number(v))));
    change("quota_objects", "Object quota", (v) => (v == null ? empty : format("objects", Number(v))));
  } else if (action === "bucket.recount") {
    change("used_bytes", "Storage", (v) => format("bytes", Number(v)));
    change("reserved_bytes", "Storage held by uploads", (v) => format("bytes", Number(v)));
    change("deleting_bytes", "Storage of deleted objects", (v) => format("bytes", Number(v)));
    change("object_count", "Objects", (v) => format("objects", Number(v)));
    change("reserved_objects", "Objects held by uploads", (v) => format("objects", Number(v)));
  } else if (action.endsWith(".quota_notice")) {
    const k = metadata.kind === "bytes" ? "bytes" : "objects";
    fields.Quota = format(k, Number(metadata.quota));
    fields.Counted = format(k, Number(metadata.counted));
    fields.Mark = metadata.percent + "%";
  } else if (action === "share_settings.update") {
    for (const key of Object.keys(labels) as Rule[])
      change(key, labels[key], (v) => display(key, v as Value));
  } else if (action === "api_key.update") {
    change("share_expires_in_seconds", "Link expiry", (v) =>
      v == null ? "Follow the project" : display("default_expires_in_seconds", Number(v)),
    );
  } else if (resource.type === "share") {
    const owner = metadata.owner as { name: string } | null;
    fields.Owner = owner?.name ?? "No owner";
    if (typeof metadata.bucket === "string") fields.Bucket = metadata.bucket;
    change("status", "Status", (v) =>
      String(v)
        .replaceAll("_", " ")
        .replace(/^./, (c) => c.toUpperCase()),
    );
    change("expires_at", "Expires", (v) => (v ? date(String(v), true) : "Never"));
    change("max_downloads", "Download limit", (v) => (v == null ? "No limit" : String(v)));
    change("show_sender", "Show sender", (v) => (v ? "Yes" : "No"));
    if (JSON.stringify(before.embed) !== JSON.stringify(after.embed))
      change("embed", "Preview", (v) => {
        if (!v) return "Off";
        const { title, description, color } = v as NonNullable<Schema["Share"]["embed"]>;
        return [title || "File name", description, color].filter(Boolean).join(" · ");
      });
    if (after.password_protected !== before.password_protected) {
      if (after.password_protected || before.password_protected)
        fields.Password = after.password_protected ? "Set" : "Removed";
    } else if (metadata.password_changed) fields.Password = "Changed";
  } else return;
  return fields;
}
