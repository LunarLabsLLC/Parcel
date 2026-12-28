import { expect, test } from "bun:test";
import { fromRole, grantable, holds, project, type Role } from "../../src/organization/roles/rights";
const role: Role = {
  id: "admin",
  key: "admin",
  name: "Admin",
  built_in: true,
  assigned: 0,
  holders: { members: 0, teams: 0, service_accounts: 0 },
  description: "",
  updated_at: "",
  permissions: [
    "org:read",
    "project:create",
    "member:manage",
    "project:grant",
    "object:read",
    "shares.update.all",
  ],
};
test("role comparison for a project uses only permissions that count there", () => {
  const available = role.permissions.filter(project);
  expect(available).toEqual(["project:grant", "object:read", "shares.update.all"]);
  expect(holds(available, role, true)).toBe(true);
  expect(holds(available, role)).toBe(false);
  expect(holds(["project:grant", "object:read"], role, true)).toBe(false);
});
test("only members can be owners and project access must grant something", () => {
  const owner = { ...role, key: "owner" };
  expect(grantable(owner, "member")).toBe(true);
  expect(grantable(owner, "service_account")).toBe(false);
  expect(grantable(owner, "project")).toBe(false);
  expect(grantable({ key: "project-member", permissions: ["org:read"] }, "project")).toBe(false);
  expect(grantable({ key: "custom", permissions: ["project:create"] }, "project")).toBe(false);
});
test("copying a role removes owner-only and unavailable permissions", () => {
  const owner: Role = { ...role, permissions: [...role.permissions, "org:delete", "org.security.manage"] };
  expect(fromRole(owner, ["org:read", "org:delete", "org.security.manage", "object:read"])).toEqual([
    "org:read",
    "object:read",
  ]);
  expect(fromRole(undefined, owner.permissions)).toEqual(["org:read"]);
});
