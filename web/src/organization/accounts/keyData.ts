import { useQueries } from "@tanstack/react-query";
import { api, collection, buckets, projectList, useCollection, type Schema } from "../../api/client";
import { accessScopes } from "../../access/Scopes";
import { directory, type Scope } from "../data";
export type Key =
  Omit<Schema["ServiceAccountKey"], "share_expires_in_seconds"> | Schema["ServiceAccountS3Key"];
export type KeyProps = { scope: Scope; account: Schema["ServiceAccount"] };
export const changesAccess = (scopes: string[]) => accessScopes.some((s) => scopes.includes(s));
export const kind = (k: Key) => ("access_key_id" in k ? "S3 access key" : "API key");
export const bucketHint = (name?: string | null) =>
  "This key cannot list buckets. Give the tool the bucket’s name" + (name ? ", " + name : "") + ".";
export function useAccountKeys(
  org: string,
  service_account_id: string,
  enabled: boolean,
  only?: Schema["KeyNotice"]["kind"],
) {
  const path = { org, service_account_id };
  const base = directory(org) + "/service-accounts/" + service_account_id;
  const keys = useCollection(
    collection(base + "/keys", (query, signal) =>
      api.GET("/orgs/{org}/service-accounts/{service_account_id}/keys", { params: { path, query }, signal }),
    ),
    enabled && only !== "s3_key",
  );
  const s3 = useCollection(
    collection(base + "/s3-keys", (query, signal) =>
      api.GET("/orgs/{org}/service-accounts/{service_account_id}/s3-keys", {
        params: { path, query },
        signal,
      }),
    ),
    enabled && only !== "api_key",
  );

  return { keys, s3 };
}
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
