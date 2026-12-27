import type { Schema } from "../../api/client";
import type { operations } from "../../api/schema";
import { moderation } from "../access";
export type Case = Schema["ModerationCase"];
export const categories: Record<Case["category"], string> = {
  child_safety: "Child safety",
  known_hash: "Known hash match",
  malware: "Malware",
  phishing: "Phishing",
  illegal: "Illegal content",
  copyright: "Copyright",
  personal_data: "Personal data",
  unscannable: "Could not be scanned",
  other: "Other",
};
export const groups: Record<Case["severity"], Case["category"][]> = {
  critical: ["child_safety", "known_hash"],
  high: ["malware", "phishing", "illegal"],
  routine: ["copyright", "personal_data", "unscannable", "other"],
};
export const severity = { critical: "Critical", high: "High", routine: "Routine" };
export const statuses = {
  open: "Open",
  quarantined: "Quarantined",
  removed: "Removed",
  dismissed: "Dismissed",
  all: "All",
};
export const sorts = { severity: "Most severe first", oldest: "Oldest first", newest: "Newest first" };
export const holds = { any: "Any", true: "On hold", false: "Not on hold" };
export const validReference = (value: string) => /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/i.test(value);
export function queueFilters(search: URLSearchParams) {
  const ref = search.get("reference")?.trim();
  const status = search.get("status") as keyof typeof statuses;
  const sort = search.get("sort") as keyof typeof sorts;
  const hold = search.get("hold");
  const category = [
    ...new Set(
      search.getAll("category").filter((key): key is Case["category"] => Object.hasOwn(categories, key)),
    ),
  ];
  return {
    status: ref || status === "all" ? undefined : Object.hasOwn(statuses, status) ? status : "open",
    category: category.length ? category : undefined,
    sort: Object.hasOwn(sorts, sort) ? sort : "severity",
    legal_hold: hold === "true" ? true : hold === "false" ? false : undefined,
    organization_id: search.get("organization") || undefined,
    reference: ref || undefined,
  } satisfies operations["listModerationCases"]["parameters"]["query"];
}
export function neighbours(rows: { id: string }[], id: string) {
  const i = rows.findIndex((row) => row.id === id);
  return { previous: rows[i - 1]?.id, next: rows[i + 1]?.id };
}
export function nextOpen(rows: Pick<Case, "id" | "status">[], id: string) {
  const index = rows.findIndex((row) => row.id === id);
  const open = (row: Pick<Case, "id" | "status">) => row.id !== id && row.status === "open";
  return (rows.find((row, i) => i > index && open(row)) ?? rows.find(open))?.id;
}
export const casePath = (id: string) => moderation + "/cases/" + id;
export const organizationCases = (id: string) =>
  moderation + "?status=all&organization=" + encodeURIComponent(id);
export function caseKeys(
  previous: string | undefined,
  next: string | undefined,
  visit: (id?: string) => void,
) {
  return {
    j: () => {
      if (next) visit(next);
    },
    k: () => {
      if (previous) visit(previous);
    },
  };
}
