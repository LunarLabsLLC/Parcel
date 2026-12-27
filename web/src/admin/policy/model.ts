import type { Schema } from "../../api/client";
export type Policy = Schema["ModerationPolicy"];
export type Scanners = Schema["ScannerList"]["data"];
export type Patch = Omit<Schema["UpdateModerationPolicyRequest"], "expected_updated_at">;
export type Setting = Exclude<keyof Patch, "hash_scan_attestation">;
export const titles: Record<Setting, string> = {
  public_exposure: "Public sharing",
  scan_public: "Public objects, and objects behind signed links",
  scan_private: "Private objects",
  public_without_scan: "While an object has no scan result",
  malware_action: "When malware is found",
  oversize_action: "When an object is too large to scan",
  allowed_content_types: "Allowed types",
  blocked_content_types: "Blocked types",
  max_object_bytes: "Largest object",
  retention_days: "Retention",
};
export const settings = Object.keys(titles) as Setting[];
export const values = {
  disabled: "Off",
  requires_hash_scanner: "After a hash check",
  allowed: "Without a hash check",
  block: "Keep its links closed",
  allow: "Allow",
  flag: "Flag for review",
  quarantine: "Quarantine",
};
const rank = { disabled: 0, requires_hash_scanner: 1, allowed: 2 };
export const locked = (key: Policy["public_exposure"], limit: Policy["public_exposure_limit"]) =>
  !!limit && rank[key] > rank[limit];
export const hasScanner = (scanners: Scanners) =>
  scanners.some((s) => s.status === "ready" || s.status === "unavailable");
export const attested = (p: Policy) => p.exposure.reasons.some((r) => r.code === "attested");
export function display(key: Setting, value: Policy[Setting]) {
  if (typeof value === "boolean") return value ? "On" : "Off";
  if (Array.isArray(value))
    return value.join(", ") || (key === "allowed_content_types" ? "Any type" : "None");
  if (value === null) return "No limit";
  if (typeof value === "number")
    return value.toLocaleString() + (key === "retention_days" ? " days" : " bytes");
  if (key === "public_without_scan" && value === "allow") return "Serve it unchecked";
  return values[value];
}
export function changes(before: Policy, after: Policy) {
  return settings.filter((key) => JSON.stringify(before[key]) !== JSON.stringify(after[key]));
}
export function review(before: Policy, draft: Policy, current: Policy) {
  const conflicts = changes(before, current);
  const edited = changes(before, draft).filter((key) => !conflicts.includes(key));
  const patch: Patch = Object.fromEntries(edited.map((key) => [key, draft[key]]));
  const after = { ...current, ...patch, hash_scan_attestation: current.hash_scan_attestation };
  const items = edited.map((key) => ({ key, ...impact(key, current, after) }));
  return { conflicts, items, patch, after };
}
function impact(key: Setting, current: Policy, p: Policy) {
  const sharing = p.public_exposure;
  let weaker = false;
  let message: string;
  switch (key) {
    case "public_exposure":
      weaker = rank[sharing] > rank[current.public_exposure];
      message =
        sharing === "disabled"
          ? "Nothing leaves this instance without a sign-in. Public buckets and signed download links answer 403 with the next request, also links that were already sent. Members keep their previews."
          : sharing === "allowed"
            ? "Files are shared without a comparison with known hashes. The setting for objects without a scan result counts again."
            : weaker
              ? "Files that a hash scanner has checked are shared again. The same public buckets and links that have not expired work as before."
              : "Only files that a hash scanner has checked are shared. Every other file in a public bucket is queued and closed until checked. Without a working hash scanner, sharing closes unless an attestation covers public buckets.";
      break;
    case "scan_public":
      weaker = !p.scan_public;
      message = p.scan_public
        ? "Every object in a public bucket is queued. Until an object is scanned, its public and signed links answer 503 unless the policy permits unchecked files."
        : sharing === "allowed"
          ? "New public objects are served without a scan."
          : sharing === "disabled"
            ? "Objects in public buckets are no longer scanned. Nothing is served while public sharing is off."
            : "Public objects are no longer scanned, so nothing is compared with known hashes and no file passes the hash check.";
      break;
    case "scan_private":
      weaker = !p.scan_private;
      message = weaker
        ? "Private objects are no longer scanned."
        : "Every object is queued for a scan, including those nobody shared.";
      break;
    case "public_without_scan":
      weaker = p.public_without_scan === "allow";
      message =
        (weaker
          ? "Objects without a scan result are served to anyone with a link, also during a scanner outage."
          : "Objects without a scan result answer 503 on public and signed links.") +
        (sharing === "allowed" ? "" : " No effect until public sharing is set to Without a hash check.");
      break;
    case "malware_action":
      weaker = p.malware_action === "flag";
      message = weaker
        ? "Members can still download an object in which malware was found."
        : "Nobody can download an object in which malware was found.";
      break;
    case "oversize_action":
      weaker = p.oversize_action === "allow";
      message = weaker
        ? "Objects too large or too deeply nested for the scanner count as scanned with nothing found."
        : "Objects too large for the scanner wait for an administrator.";
      break;
    case "retention_days":
      weaker = p.retention_days < current.retention_days;
      message =
        "Applies to objects removed from now on. Copies already kept keep their date. Reporters’ contact details follow the new value at once.";
      break;
    default:
      weaker =
        key === "blocked_content_types"
          ? current.blocked_content_types.some((t) => !p.blocked_content_types.includes(t))
          : key === "allowed_content_types"
            ? !p.allowed_content_types.length
            : p.max_object_bytes === null ||
              (current.max_object_bytes !== null && p.max_object_bytes > current.max_object_bytes);
      message = "Applies to new uploads. Objects already stored are not checked again.";
  }
  return { message, weaker };
}
export type DryRun = Schema["ModerationPolicyDryRun"];
export function closesLinks(effect: DryRun) {
  const closes = ({ before, after }: DryRun["signed_links"]) =>
    before !== "closed" && (after === "closed" || (before === "open" && after === "after_check"));
  return (
    closes(effect.public_buckets) || closes(effect.signed_links) || effect.public_buckets.files_closing > 0
  );
}
