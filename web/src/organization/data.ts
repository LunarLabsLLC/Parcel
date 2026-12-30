import { api, collection, useGet, usePaged, type Membership, type Schema } from "../api/client";
import { orgPath } from "../shell/location";
export type Scope = { member: Membership; me: Schema["Me"] };
export const orgRoot = (member: Membership) => "/" + orgPath(member.organization) + "/-";
export const uploadsPath = (member: Membership) => orgRoot(member) + "/usage/uploads";
export const amount = (n: number, unit: string) => n + " " + unit + (n === 1 ? "" : "s");
export const directory = (org: string) => "/orgs/" + org;
export const teamList = (org: string) =>
  collection(directory(org) + "/teams", (query, signal) =>
    api.GET("/orgs/{org}/teams", { params: { path: { org }, query }, signal }),
  );
export const accountList = (org: string) =>
  collection(directory(org) + "/service-accounts", (query, signal) =>
    api.GET("/orgs/{org}/service-accounts", { params: { path: { org }, query }, signal }),
  );
export const useNotices = (org: string, enabled: boolean) =>
  usePaged(
    [directory(org) + "/key-notices"],
    (query, signal) => api.GET("/orgs/{org}/key-notices", { params: { path: { org }, query }, signal }),
    enabled,
  );
export function useRoles(org: string, enabled = true) {
  return useGet(
    directory(org) + "/roles",
    async (signal) => {
      const { data } = await api.GET("/orgs/{org}/roles", { params: { path: { org } }, signal });
      const order = ["owner", "admin", "developer", "viewer", "project-member"];
      return {
        data: data!.data.sort(
          (a, b) =>
            Number(b.built_in) - Number(a.built_in) ||
            order.indexOf(a.key) - order.indexOf(b.key) ||
            a.name.localeCompare(b.name),
        ),
      };
    },
    enabled,
  );
}
export const lifetime = (org: string) => ({
  queryKey: [directory(org) + "/service-account-settings"],
  queryFn: async ({ signal }: { signal: AbortSignal }) =>
    (await api.GET("/orgs/{org}/service-account-settings", { params: { path: { org } }, signal })).data!,
});
