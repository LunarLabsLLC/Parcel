export const moderation = "/admin/moderation";
export const authentication = "/admin/authentication";
export const retention = "/admin/audit/retention";
export const isPeople = (path: string) => path === "/admin/people" || path === "/admin/people/invitations";
export function adminTitle(path: string) {
  if (path.startsWith(authentication)) return "Authentication";
  if (path === "/admin/organizations") return "Organizations";
  if (isPeople(path)) return "People";
  if (path === "/admin/audit") return "Audit log";
  if (path === retention) return "Audit log retention";
  return "Moderation";
}
