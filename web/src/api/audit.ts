export const actions: Record<string, string> = {
  "share_settings.update": "Changed sharing settings",
  "share.create": "Created share link",
  "share.update": "Edited share link",
  "share.revoke": "Revoked share link",
  "share.restore": "Restored share link",
  "share.limit_reached": "Download limit reached",
  "share.password_limit_reached": "Too many wrong passwords",
  "object.upload": "Uploaded object",
  "object.update": "Edited object metadata",
  "object.flag": "Object held for review",
  "object.quarantine": "Object quarantined",
  "object.release": "Object released",
  "object.remove": "Object removed by the operator",
  "organization.suspend": "Organization suspended",
  "organization.unsuspend": "Suspension lifted",
  "object.delete": "Deleted object",
  "object.presign": "Created signed URL",
  "bucket.create": "Created bucket",
  "bucket.update": "Changed bucket settings",
  "bucket.delete": "Deleted bucket",
  "bucket.attach": "Attached bucket",
  "bucket.attach_refused": "Could not attach bucket",
  "bucket.attach_test": "Tested connection to other storage",
  "bucket.reconnect": "Changed credentials of attached bucket",
  "bucket.reconnect_refused": "Could not change credentials of attached bucket",
  "bucket.sync": "Requested sync of attached bucket",
  "bucket.detach": "Detached bucket",
  "api_key.create": "Created API key",
  "api_key.update": "Changed link expiry of API key",
  "api_key.rotate": "Rotated API key",
  "api_key.revoke": "Revoked API key",
  "s3_key.create": "Created S3 access key",
  "s3_key.revoke": "Revoked S3 access key",
  "project.create": "Created project",
  "project.update": "Changed project settings",
  "project.delete": "Deleted project",
  "organization.create": "Created organization",
  "organization.update": "Changed organization settings",
  "organization.delete": "Deleted organization",
  "member.join": "Joined the organization",
  "member.update": "Changed member role",
  "member.remove": "Removed member",
  "invitation.create": "Invited member",
  "invitation.revoke": "Revoked invitation",
};
export function actionLabel(
  action: string,
  event?: { resource: { type: string }; metadata: Record<string, unknown> },
) {
  if (action === "share_settings.update") {
    if (event?.resource.type === "organization") return "Changed sharing policy";
    if (event?.resource.type === "bucket") return "Changed sharing of attached files";
  }
  if (
    event?.metadata.administrative === true &&
    ["share.update", "share.revoke", "share.restore"].includes(action)
  )
    return actions[action].replace("share link", "someone else's share link");
  return actions[action] ?? action.replaceAll(/[._]/g, " ").replace(/^./, (c) => c.toUpperCase());
}
