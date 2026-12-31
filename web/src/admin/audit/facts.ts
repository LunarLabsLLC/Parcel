import { bytes } from "@parcel/ui";
import { actionLabel } from "../../api/audit";
import { categories, statuses } from "../queue/model";
import { display, titles, values, type Policy, type Setting } from "../policy/model";
import type { Event } from "./log";
import { duration, marks, limit, methods, removed, results, separator, service, stamp } from "./words";

const names: Record<string, string> = {
  ...titles,
  name: "Name",
  enabled: "Enabled",
  client_id: "Client ID",
  only_trusted: "Allowed endpoints",
  attestation_permitted: "Cloudflare attestation",
  attestation_reason: "Reason",
  exposure: "Sharing",
  public_exposure_limit: "Public sharing limit",
  hash_scan_attestation: "Attestation",
};
function value(key: string, item: unknown) {
  if (key === "only_trusted")
    return item ? "Listed endpoints only" : "Listed endpoints and every public address with HTTPS";
  if (Object.hasOwn(titles, key)) return display(key as Setting, item as Policy[Setting]) ?? String(item);
  if (typeof item === "boolean") return item ? "On" : "Off";
  if (item == null) return "None";
  if (key === "public_exposure_limit") return values[item as keyof typeof values] ?? String(item);
  if (typeof item !== "object") return String(item);
  if ("detail" in item) return String(item.detail);
  if ("statement" in item) return String(item.statement);
  if ("reasons" in item && Array.isArray(item.reasons))
    return item.reasons.map((reason) => reason.detail).join(" ");
  return JSON.stringify(item);
}

function changes(m: Event["metadata"]) {
  const before = m.before as Record<string, unknown>;
  const after = m.after as Record<string, unknown>;
  const fields: Record<string, string> = {};
  for (const key of new Set([...Object.keys(before), ...Object.keys(after)])) {
    if (key === "updated_at" || JSON.stringify(before[key]) === JSON.stringify(after[key])) continue;
    if (key === "endpoints") {
      const previous = before.endpoints as string[];
      const current = after.endpoints as string[];
      fields.Added = current.filter((item) => !previous.includes(item)).join("\n");
      fields.Removed = previous.filter((item) => !current.includes(item)).join("\n");
    } else {
      const from = value(key, before[key]);
      const to = value(key, after[key]);
      const sentence = [before[key], after[key]].some(
        (item) => item && typeof item === "object" && !Array.isArray(item),
      );
      fields[names[key] ?? key] = sentence ? "Before: " + from + "\nAfter: " + to : from + " to " + to;
    }
  }
  if (m.client_secret_changed) fields["Client secret"] = "Changed";
  if (Array.isArray(m.scanners)) fields.Scanners = m.scanners.map(scanner).join(", ") || "None";
  return fields;
}
function scanner(id: string) {
  return id === "clamav" ? "ClamAV" : id === "hash_list" ? "Hash list" : id;
}
function amounts(size: number, objects: number) {
  return bytes(size) + separator + objects.toLocaleString() + (objects === 1 ? " object" : " objects");
}
function quotas(m: Event["metadata"]) {
  if (m.kind === "notices")
    return { "Marks of the quota notices": marks(m.from as number[]) + " to " + marks(m.to as number[]) };
  const from = m.from as Record<string, number | null>;
  const to = m.to as typeof from;
  const size = (n: number | null) => (n === null ? "none" : bytes(n));
  const count = (n: number | null) => n?.toLocaleString() ?? "none";
  const counted = m.counted as Record<string, number> | undefined;
  const change = (key: string, format: (n: number | null) => string) =>
    format(from[key]) + (from[key] === to[key] ? ", not changed" : " to " + format(to[key]));
  return {
    "Storage quota": change("quota_bytes", size),
    "Object quota": change("quota_objects", count),
    "Used then": counted && amounts(counted.used_bytes, counted.object_count),
  };
}
export function facts({ action, metadata: m }: Event): Record<string, string | undefined> {
  const t = (key: string) => (typeof m[key] === "string" ? m[key] : undefined);
  const n = (key: string) => (typeof m[key] === "number" ? m[key].toLocaleString() : undefined);
  const organization = (m.organization as Event["resource"] | undefined)?.name;
  switch (action) {
    case "account.login":
    case "account.register":
      return {
        Method: methods[String(m.method)] ?? t("method"),
        "Second step": methods[String(m.second_step)] ?? t("second_step"),
        Provider: t("provider"),
        "Administrator of the instance": m.instance_admin ? "Yes" : undefined,
      };
    case "account.passkey_add":
    case "account.passkey_remove":
      return { "Passkey name": t("name") };
    case "account.sessions_end":
    case "account.sessions_revoke":
      return { "Sessions ended": n("ended_sessions") };
    case "account.recovery_link_use":
    case "account.two_step_reset":
      return {
        Removed: removed(m.methods as string[]),
        "Created by": t("issued_by_name"),
        "Creator ID": t("issued_by"),
      };
    case "account.organization_limit_update":
      return {
        Before: limit(m.from, m.default),
        After: limit(m.to, m.default),
        "Default of the instance": n("default"),
      };
    case "account.disable":
    case "account.enable":
      return { Organization: organization, Case: t("case_id") };
    case "account.provider_connect":
    case "account.provider_disconnect":
      return {
        Provider: t("provider"),
        "Provider ID": t("provider_id"),
        "Signed in there as": t("signed_in_as"),
      };
    case "identity_provider.create":
    case "identity_provider.delete":
    case "identity_provider.test":
      return {
        Kind: m.kind === "oidc" ? "OpenID Connect" : t("kind"),
        Issuer: t("issuer"),
        "Client ID": t("client_id"),
        "Connected accounts": n("accounts"),
        Result: results[String(m.result)] ?? t("result"),
      };
    case "identity_provider.update":
    case "moderation.policy_update":
    case "attachments.endpoints_update":
      return changes(m);
    case "moderation.hash_scan_attest":
    case "moderation.hash_scan_withdraw": {
      const info = m.attestation as {
        service: string;
        statement: string;
        attested_at: string;
        attested_by: Event["actor"];
      };
      return {
        Service: service(info.service),
        Statement: info.statement,
        "Attested by": info.attested_by.name,
        Attested: stamp(info.attested_at),
      };
    }
    case "moderation.report":
    case "moderation.case_open":
    case "moderation.file_changed":
      return {
        Category: categories[m.category as keyof typeof categories] ?? t("category"),
        "Report reference": t("report_id"),
        Source: t("source"),
        Findings: Array.isArray(m.findings)
          ? m.findings.map((f) => [scanner(f.scanner), f.label, stamp(f.found_at)].join(separator)).join("\n")
          : undefined,
        Size: typeof m.size === "number" ? bytes(m.size) : undefined,
      };
    case "instance.audit_retention_update":
      return { Before: duration(Number(m.from)), After: duration(Number(m.to)) };
    case "organization.quota_update":
    case "instance.quota_update":
      return quotas(m);
    case "organization.uploads_end":
      return { "Room held": amounts(Number(m.held_bytes), Number(m.held_objects)) };
    case "organization.recount":
      return {
        "Buckets counted": n("buckets_counted"),
        "Buckets that were wrong": n("buckets_corrected"),
        Finished: m.finished ? "Yes" : "No",
      };
    default:
      return {
        Organization: organization,
        Note: t("note"),
        "Notice to the owner": t("owner_notice"),
        "Status before": statuses[m.previous_status as keyof typeof statuses] ?? t("previous_status"),
        "Owners’ accounts disabled":
          typeof m.disable_accounts === "boolean" ? (m.disable_accounts ? "Yes" : "No") : undefined,
        "Accounts enabled": Array.isArray(m.enabled_accounts) ? m.enabled_accounts.join("\n") : undefined,
      };
  }
}
export function organizationMessage(e: Event) {
  const action =
    e.action === "moderation.suspend_owner"
      ? "organization.suspend"
      : e.action === "moderation.lift_suspension"
        ? "organization.unsuspend"
        : e.action;
  if (
    ![
      "organization.suspend",
      "organization.unsuspend",
      "organization.quota_update",
      "organization.uploads_end",
    ].includes(action)
  )
    return;
  const name = (e.metadata.organization as Event["resource"] | undefined)?.name ?? e.resource.name;
  return (
    name +
    " reads this in its own log as “" +
    actionLabel(action, e) +
    "”, by “Instance operator”. No administrator is named there."
  );
}
