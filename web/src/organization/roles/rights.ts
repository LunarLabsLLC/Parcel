import type { Schema } from "../../api/client";
export type Permission = Schema["Permission"];
export type Role = Schema["Role"];
export const custom = (p: Permission) => p !== "org:delete" && p !== "org.security.manage";
export const project = (p: Permission) =>
  p !== "project:create" && /^(project:|bucket:|object:|shares\.)/.test(p);
export const holds = (permissions: Permission[], role: Pick<Role, "permissions">, inProject = false) =>
  role.permissions.every((p) => (inProject && !project(p)) || permissions.includes(p)) &&
  (!inProject || role.permissions.some(project));

export const grantable = (
  role: Pick<Role, "permissions" | "key">,
  kind: "member" | "project" | "service_account",
) => kind === "member" || (role.key !== "owner" && (kind !== "project" || role.permissions.some(project)));
export function fromRole(role: Role | undefined, available: Permission[]): Permission[] {
  return role ? role.permissions.filter((p) => custom(p) && available.includes(p)) : ["org:read"];
}
