import { useQuery } from "@tanstack/react-query";
import { api, type Schema } from "../api/client";
import { policyPath, type Workspace } from "../shell/location";
import { projectPath } from "./model";

export function resolve(w: Workspace, { effective: e, sources }: Schema["ShareSettings"]) {
  const locked = !e.members_may_override;
  const source = (field: string) =>
    sources[field] === "organization"
      ? w.member.organization.name
      : sources[field] === "project"
        ? w.project.name
        : "This instance";
  return {
    ...e,
    locked,
    source,
    sources,
    href: (field: string) =>
      sources[field] === "organization" && w.can("shares.settings.manage")
        ? policyPath(w.member.organization)
        : sources[field] === "project" && (w.can("shares.create") || w.can("shares.settings.manage"))
          ? w.root + "/sharing/settings"
          : undefined,
    initial: e.default_expires_in_seconds ? String(e.default_expires_in_seconds) : "never",
    limit: locked ? e.default_expires_in_seconds : e.max_expires_in_seconds,
    level: source(locked ? "default_expires_in_seconds" : "max_expires_in_seconds"),
    off: locked && e.visibility === "members",
    required: e.require_password || (locked && e.visibility === "password"),
    passwordLevel: source(e.require_password ? "require_password" : "visibility"),
  };
}
export type Rules = ReturnType<typeof resolve>;
export const datePatterns = ["none", "YYYY-MM", "YYYY-MM-DD", "YYYY/MM", "YYYY/MM/DD"] as const;
export function settingsQuery(org: string, w?: Workspace, bucket?: string) {
  return {
    queryKey: [(w ? w.base + (bucket ? "/buckets/" + bucket : "") : "/orgs/" + org) + "/share-settings"],
    queryFn: async ({ signal }: { signal: AbortSignal }) => {
      if (!w)
        return (await api.GET("/orgs/{org}/share-settings", { params: { path: { org } }, signal })).data!;
      const path = projectPath(w);
      if (bucket)
        return (
          await api.GET("/orgs/{org}/projects/{project}/buckets/{bucket}/share-settings", {
            params: { path: { ...path, bucket } },
            signal,
          })
        ).data!;
      return (await api.GET("/orgs/{org}/projects/{project}/share-settings", { params: { path }, signal }))
        .data!;
    },
    staleTime: 0,
  };
}
export function useRules(w: Workspace, organization = false, enabled = true, bucket?: string) {
  const org = organization && w.can("shares.settings.manage");
  return useQuery({
    ...settingsQuery(w.org, org ? undefined : w, bucket),
    select: (data) => resolve(w, data),
    refetchInterval: 60000,
    refetchOnWindowFocus: "always",
    enabled: enabled && (w.can("shares.create") || w.can("shares.settings.manage")),
  });
}
export function period(seconds: number) {
  for (const [unit, label] of [
    [86400, "day"],
    [3600, "hour"],
    [60, "minute"],
    [1, "second"],
  ] as const) {
    if (seconds % unit === 0) return seconds / unit + " " + label + (seconds === unit ? "" : "s");
  }
}
export function policyErrors(problem: Schema["Problem"] | undefined, w: Workspace, rules?: Rules) {
  if (problem?.code !== "share_policy_violation") return;
  const messages: { expiry?: string; password?: string; settings?: string; other?: string } = {};
  if (!problem.errors?.length) messages.other = problem.detail ?? problem.title;
  for (const { field, detail } of problem.errors ?? []) {
    if (field.includes("expires") && rules?.limit)
      messages.expiry =
        "Longer than " + w.project.name + " allows now. The longest is " + period(rules.limit) + ".";
    else if (field === "password" || (field === "visibility" && rules?.required))
      messages.password = "A password is required now.";
    else if (["naming", "folder", "date_pattern"].includes(field))
      messages.settings = "Names and folders are fixed now.";
    else if (field === "visibility") messages.other = "Share links are turned off in " + w.project.name + ".";
    else messages.other = detail;
  }
  return messages;
}
export function periods(rules: Rules, remaining = rules.limit) {
  const values = [3600, 86400, 604800, 2592000, rules.default_expires_in_seconds, rules.limit];
  return Array.from(new Set(values))
    .filter((v) => v > 0 && (!rules.limit || v <= remaining))
    .sort((a, b) => a - b)
    .map((v) => ({ id: String(v), label: "In " + period(v) }));
}
export function dated(pattern: Schema["ShareDatePattern"], now = new Date()) {
  if (pattern === "none") return "";
  const date = now.toISOString().slice(0, pattern.length);
  return pattern.includes("/") ? date.replaceAll("-", "/") : date;
}
