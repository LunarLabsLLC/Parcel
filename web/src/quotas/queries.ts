import { api, projects, useGet, usePaged, type Membership } from "../api/client";
import { directory } from "../organization/data";
export const canRead = (member: Membership) => member.permissions.includes("bucket:read");
export const canChange = (member: Membership) => member.permissions.includes("quota:manage");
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
