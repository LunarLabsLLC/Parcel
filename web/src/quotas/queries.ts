import type { InfiniteData } from "@tanstack/react-query";
import {
  api,
  client,
  buckets,
  type Bucket,
  type Schema,
  projects,
  useGet,
  usePaged,
  type Membership,
} from "../api/client";
import { orgPath } from "../shell/location";
import { directory } from "../organization/data";
export const canRead = (member: Membership) => member.permissions.includes("bucket:read");
export const canChange = (member: Membership) => member.permissions.includes("quota:manage");
export const bucketPath = (member: Membership, project: string, bucket: string) =>
  "/" + orgPath(member.organization) + "/" + project + "/storage/" + bucket;
export function applyCurrent(
  org: string,
  project: string | undefined,
  { current_bucket: bucket, current_project: row, current_usage: total }: Schema["Problem"],
) {
  if (bucket && project)
    client.setQueryData<Bucket[]>(buckets(org, project).queryKey, (list) =>
      list?.map((b) => (b.id === bucket.id ? bucket : b)),
    );
  if (row) client.setQueryData([projects(org) + "/" + row.id + "/usage"], row);
  if (row || total)
    client.setQueryData<InfiniteData<Schema["OrganizationUsage"]>>(
      [directory(org) + "/usage"],
      (data) =>
        data && {
          ...data,
          pages: data.pages.map((page) => ({
            ...page,
            total: total ?? page.total,
            data: row ? page.data.map((p) => (p.id === row.id ? row : p)) : page.data,
          })),
        },
    );
}
export function useUsage(member: Membership, enabled = true) {
  const org = member.organization.id;
  return usePaged(
    [directory(org) + "/usage"],
    (query, signal) => api.GET("/orgs/{org}/usage", { params: { path: { org }, query }, signal }),
    enabled && canRead(member),
  );
}
export function useProjectUsage(org: string, project: string, enabled = true) {
  return useGet(
    projects(org) + "/" + project + "/usage",
    (signal) =>
      api.GET("/orgs/{org}/projects/{project}/usage", { params: { path: { org, project } }, signal }),
    enabled,
  );
}
