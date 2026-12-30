export const moderation = "/admin/moderation";
export const authentication = "/admin/authentication";
export function adminTitle(path: string) {
  if (path.startsWith(authentication)) return "Authentication";
  if (path === "/admin/organizations") return "Organizations";
  if (path === "/admin/people") return "People";
  if (path === "/admin/audit") return "Audit log";
  return "Moderation";
}
