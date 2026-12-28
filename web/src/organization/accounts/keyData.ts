import { useQueries } from "@tanstack/react-query";
import { buckets, projectList, useCollection, type Schema } from "../../api/client";
import { accessScopes } from "../../access/Scopes";
import type { Scope } from "../data";
export type Key =
  Omit<Schema["ServiceAccountKey"], "share_expires_in_seconds"> | Schema["ServiceAccountS3Key"];
export type KeyProps = { scope: Scope; account: Schema["ServiceAccount"] };
export const changesAccess = (scopes: string[]) => accessScopes.some((s) => scopes.includes(s));
export const kind = (k: Key) => ("access_key_id" in k ? "S3 access key" : "API key");
export function useBuckets(org: string, enabled: boolean) {
  const projects = useCollection(projectList(org), enabled);
  const queries = useQueries({
    queries: (projects.data ?? [])
      .filter((p) => enabled && p.permissions.includes("bucket:read"))
      .map((p) => buckets(org, p.id)),
  });
  return {
    projects: projects.data ?? [],
    items: queries.flatMap((q) => q.data ?? []),
    waiting: projects.isPending || queries.some((q) => q.isPending),
    failure: [projects, ...queries].find((q) => q.error),
  };
}
