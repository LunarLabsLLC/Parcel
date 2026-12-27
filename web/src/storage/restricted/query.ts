import { api, useGet, type Schema } from "../../api/client";
import type { Workspace } from "../../shell/location";

export type RestrictedItem = Schema["RestrictedObjectList"]["data"][number];
export function restricted(w: Workspace, query: { limit: number; cursor?: string }, signal: AbortSignal) {
  return api.GET("/orgs/{org}/projects/{project}/restricted-objects", {
    params: { path: { org: w.org, project: w.project.id }, query },
    signal,
  });
}
export function useRestricted(w: Workspace) {
  return useGet(
    w.base + "/restricted-objects?limit=6",
    (signal) => restricted(w, { limit: 6 }, signal),
    w.can("object:read"),
  );
}
export function objectSearch({ object: { key } }: RestrictedItem) {
  return { object: key, prefix: key.slice(0, key.lastIndexOf("/") + 1) };
}
