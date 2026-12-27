export function adminAccess(status: number, code?: string) {
  if (status !== 403) return;
  if (code === "recent_sign_in_required") return "reauthenticate";
  if (code === "instance_admin_required") return "denied";
}
