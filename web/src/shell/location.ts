import { useLocation, useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";
import { parseQuery } from "./search";
import type { Membership, Project, Schema } from "../api/client";

export type Workspace = {
  me: Schema["Me"];
  member: Membership;
  project: Project;
  root: string;
  base: string;
  org: string;
  can: (p: Schema["Permission"]) => boolean;
};
export function orgPath(org: Membership["organization"]) {
  return /^(admin|login|register|recover|api|orgs|account|invite|welcome|setup)$/.test(org.slug)
    ? org.id
    : org.slug;
}
export const projectPath = (w: Workspace) => ({ org: w.org, project: w.project.id });
export const policyPath = (org: Membership["organization"]) => "/" + orgPath(org) + "/-/sharing";
export function usePage() {
  const location = useLocation();
  const navigate = useNavigate();
  const search = new URLSearchParams(location.searchStr);
  const go = (to: string, replace = false) =>
    navigate({
      to: to.split("?")[0],
      search: to.includes("?") ? parseQuery(to.slice(to.indexOf("?") + 1)) : {},
      replace,
      viewTransition: ["/welcome", "/register", "/login", "/login/continue", "/recover"].includes(
        location.pathname,
      ),
    });
  const update = (values: Record<string, string | string[] | undefined>, replace = true) => {
    const next = new URLSearchParams(search);
    for (const [key, value] of Object.entries(values)) {
      next.delete(key);
      if (Array.isArray(value)) for (const entry of value) next.append(key, entry);
      else if (value) next.set(key, value);
    }
    const commit = () => navigate({ to: location.pathname, search: parseQuery(next), replace });
    if (location.pathname !== "/welcome" || !document.startViewTransition) return commit();
    return document.startViewTransition(commit).updateCallbackDone;
  };
  const [, workspace, project, area, bucket] = location.pathname.split("/");
  return {
    search,
    go,
    update,
    path: location.pathname,
    account: ["/account/appearance", "/account/security", "/account/sessions"].includes(location.pathname),
    org: project ? workspace : undefined,
    project,
    bucket: area === "storage" ? bucket : undefined,
  };
}
export function useTitle(title: string) {
  useEffect(() => {
    document.title = title + " · Parcel";
  }, [title]);
}
export function useKeys(keys: Record<string, () => void>, disabled = false) {
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (
        e.defaultPrevented ||
        e.isComposing ||
        e.altKey ||
        document.querySelector('[role="dialog"],[role="menu"]') ||
        (e.target instanceof HTMLElement && e.target.closest("input,textarea,select,[contenteditable]"))
      )
        return;
      const mod = e.ctrlKey || e.metaKey;
      if (!mod && e.key.length === 1 && (disabled || (e.target as HTMLElement)?.closest?.('[role="grid"]')))
        return;
      const action = keys[(mod ? "mod+" : "") + e.key];
      if (action) {
        e.preventDefault();
        action();
      }
    };
    document.addEventListener("keydown", key);
    return () => document.removeEventListener("keydown", key);
  });
}
