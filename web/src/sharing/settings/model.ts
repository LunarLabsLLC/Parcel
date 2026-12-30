import type { Bucket, Schema } from "../../api/client";
import { datePatterns, period } from "../rules";

export type View = Schema["ShareSettings"];
export type Patch = Schema["UpdateShareSettingsRequest"];
export type Rule = keyof View["settings"];
export type Value = View["settings"][Rule];

export const labels = {
  default_expires_in_seconds: "Links expire after",
  max_expires_in_seconds: "Longest lifetime",
  visibility: "New links open for",
  require_password: "Password",
  default_bucket_id: "Quick shares go to",
  naming: "File names",
  folder: "Folder",
  date_pattern: "Folder by date",
  require_revocable_links: "Signed URLs",
  share_attached_files: "Attached storage",
  projects_may_override: "Projects may set their own values",
  members_may_override: "Members may choose",
} satisfies Record<Rule, string>;

export function groups(project: boolean, personal: boolean): [string, Rule[]][] {
  const uploads: Rule[] = ["naming", "folder", "date_pattern"];
  if (project) uploads.unshift("default_bucket_id");
  const entries: [string, Rule[]][] = [
    ["New links", ["default_expires_in_seconds", "max_expires_in_seconds", "visibility", "require_password"]],
    ["Uploads", uploads],
    [
      "Signed URLs and attached storage",
      project ? ["require_revocable_links", "share_attached_files"] : ["require_revocable_links"],
    ],
  ];
  if (project || !personal)
    entries.push([
      "Who may choose differently",
      project ? ["members_may_override"] : ["projects_may_override", "members_may_override"],
    ]);
  return entries;
}
const openness = ["members", "password", "public"];
export function display(key: Rule, value: Value, items?: Bucket[]): string {
  if (value == null) return key === "default_bucket_id" ? "None" : "Not set here";
  switch (key) {
    case "default_expires_in_seconds":
      return value ? lifetime(Number(value)) : "Never";
    case "max_expires_in_seconds":
      return value ? lifetime(Number(value)) : "No limit";
    case "require_password":
      return value ? "Required" : "Optional";
    case "require_revocable_links":
      return value ? "Not allowed" : "Allowed";
    case "share_attached_files":
      return value ? "May be shared" : "Members only";
    case "visibility":
      return value === "members"
        ? "Members only"
        : value === "password"
          ? "Anyone with the link and the password"
          : "Anyone with the link";
    case "naming":
      return value === "original" ? "Original name" : "Random";
    case "folder":
      return String(value || "None");
    case "date_pattern":
      return value === "none" ? "None" : String(value);
    case "default_bucket_id": {
      const bucket = items?.find((b) => b.id === value);
      return bucket
        ? bucket.name + " · " + (bucket.visibility === "private" ? "Private" : "Public")
        : items
          ? "None"
          : String(value);
    }
    default:
      return value ? "Yes" : "No";
  }
}
const lifetime = (n: number) => (n === 31536000 ? "1 year" : (period(n) ?? String(n)));
export function inheritance(key: Rule, view: View, organization?: string, parent?: View) {
  if (key === "default_bucket_id") return { first: "None" };
  if (key === "share_attached_files") return { first: "Parcel’s default: Members only" };
  const atLevel = organization ? "project" : "organization";
  const inherited = parent ?? (view.sources[key] === atLevel ? undefined : view);
  const source =
    organization && inherited?.sources[key] !== "default" ? organization + "’s value" : "Parcel’s default";
  const first = inherited ? source + ": " + display(key, inherited.effective[key]) : source;
  if (view.settings[key] != null || view.sources[key] !== atLevel) return { first };
  if (key === "default_expires_in_seconds")
    return {
      first,
      reason:
        (organization
          ? "Shortened to this project’s longest lifetime, "
          : "Shortened to the longest lifetime, ") +
        display(key, view.effective[key]) +
        ".",
    };
  if (key === "visibility")
    return {
      first,
      reason: organization
        ? "This project requires a password."
        : "Anyone with the link and the password, because a password is required.",
    };
  return { first };
}
export function locked(key: Rule, parent: View["effective"] | undefined, name: string) {
  if (!parent) return;
  if (
    !parent.projects_may_override &&
    ["default_expires_in_seconds", "visibility", "naming", "folder", "date_pattern"].includes(key)
  )
    return name + " decides this for every project.";
  if (key === "require_password" && parent.require_password) return "Required by " + name + ".";
  if (key === "members_may_override" && !parent.members_may_override)
    return name + " gives members no choice.";
  if (key === "require_revocable_links" && parent.require_revocable_links)
    return "Not allowed by " + name + ".";
}
export function choices(key: Rule, view: View, parent: View | undefined, draft: Patch, items: Bucket[]) {
  const own = view.settings[key];
  const cap =
    key === "max_expires_in_seconds"
      ? parent?.effective.max_expires_in_seconds
      : draft.max_expires_in_seconds === null
        ? parent?.effective.max_expires_in_seconds
        : (draft.max_expires_in_seconds ?? view.effective.max_expires_in_seconds);
  const password =
    draft.require_password === null
      ? parent?.effective.require_password
      : (draft.require_password ?? view.effective.require_password);
  const options = (): readonly Value[] => {
    switch (key) {
      case "default_expires_in_seconds":
      case "max_expires_in_seconds": {
        const values = [
          3600,
          86400,
          604800,
          2592000,
          7776000,
          31536000,
          Number(own),
          Number(view.effective[key]),
          cap ?? 0,
        ];
        const periods = Array.from(new Set(values.filter(Boolean))).sort((a, b) => a - b);
        if (key === "max_expires_in_seconds" || !cap || own === 0) periods.push(0);
        return periods;
      }
      case "default_bucket_id":
        return items.map((b) => b.id);
      case "visibility":
        return [...openness].reverse();
      case "date_pattern":
        return datePatterns;
      case "naming":
        return ["random", "original"];
      case "members_may_override":
        return parent ? [false] : [true, false];
      case "require_password":
      case "require_revocable_links":
        return parent ? [true] : [false, true];
      default:
        return [false, true];
    }
  };
  return options().map((value) => ({
    value,
    id: String(value),
    label: display(key, value, items),
    disabled:
      (typeof value === "number" && !!cap && (!value || value > cap)) ||
      (key === "visibility" && !!password && value === "public"),
  }));
}
export function delta(saved: View["settings"], draft: Patch): Patch {
  return Object.fromEntries(Object.entries(draft).filter(([key, value]) => saved[key as Rule] !== value));
}
export function review(view: View, changes: Patch, parent?: View) {
  const before = view.effective;
  const keys = (Object.keys(labels) as Rule[]).filter((key) => key in changes);
  const after = (k: Rule) =>
    changes[k] === null
      ? k === "share_attached_files"
        ? false
        : parent?.effective[k]
      : (changes[k] ?? before[k]);
  const protectedBy = (password: unknown, override: unknown, visibility: unknown) =>
    password || (override === false && visibility !== "public");
  const stopsDownloads =
    !protectedBy(before.require_password, before.members_may_override, before.visibility) &&
    protectedBy(after("require_password"), after("members_may_override"), after("visibility"));
  const field = changes.require_password
    ? "require_password"
    : changes.visibility
      ? "visibility"
      : "members_may_override";
  return keys.map((key) => {
    const now = before[key],
      next = after(key);
    const looser =
      key === "max_expires_in_seconds"
        ? !!now && (next === 0 || Number(next) > Number(now))
        : key === "visibility"
          ? openness.indexOf(String(next)) > openness.indexOf(String(now))
          : key === "require_password" || key === "require_revocable_links"
            ? now === true && next !== true
            : now === false && next !== false;
    let stops: string | undefined;
    if (key === "require_revocable_links" && !now && next)
      stops =
        "Signed URLs that exist stop working at their next use, for downloads and for uploads. Share links keep working.";
    if (key === "share_attached_files" && now && !next)
      stops =
        "Share links and signed URLs to files of attached buckets stop opening, and a public attached bucket is no longer served. The share links are kept, and they open again when this is allowed again.";
    if (stopsDownloads && key === field)
      stops =
        "Signed URLs for downloads that exist stop working at their next use, because a signed URL cannot ask for a password.";
    return { key, now, next, looser, stops };
  });
}
