export const actions: Record<string, string> = {
  "organization.quota_update": "Changed quotas allowed for an organization",
  "organization.own_quota_update": "Changed organization quotas",
  "project.quota_update": "Changed project quotas",
  "bucket.quota_update": "Changed bucket quotas",
  "instance.quota_update": "Changed default quotas",
  "organization.quota_notice": "Organization quota notice",
  "project.quota_notice": "Project quota notice",
  "bucket.quota_notice": "Bucket quota notice",
  "bucket.recount": "Bucket counted again",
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
  "upload.end": "Ended upload",
  "organization.uploads_end": "Running uploads ended",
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
  "s3_key.rotate": "Rotated S3 access key",
  "project_access.create": "Gave project access",
  "project_access.update": "Changed project role",
  "project_access.delete": "Removed project access",
  "role.create": "Created role",
  "role.update": "Changed role",
  "role.delete": "Deleted role",
  "team.create": "Created team",
  "team.update": "Changed team",
  "team.delete": "Deleted team",
  "team.member_add": "Added team member",
  "team.member_remove": "Removed team member",
  "team.lead_add": "Made team lead",
  "team.lead_remove": "Removed team lead",
  "service_account.create": "Created service account",
  "service_account.update": "Changed service account",
  "service_account.delete": "Deleted service account",
  "service_account.disable": "Disabled service account",
  "service_account.enable": "Enabled service account",
  "service_account.settings_update": "Changed the lifetime limit for service account keys",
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
  event?: { resource: { type: string; name?: string | null }; metadata: Record<string, unknown> },
) {
  if (event && action === "organization.uploads_end" && typeof event.metadata.uploads === "number")
    return "Ended " + event.metadata.uploads + " running upload" + (event.metadata.uploads === 1 ? "" : "s");
  if (event && action.endsWith("quota_update")) {
    if (action === "instance.quota_update") return "Default quotas of " + location.host + " changed";
    return (
      (action === "organization.quota_update" ? "Quotas allowed for " : "Quotas of ") +
      (event.resource.name || event.resource.type) +
      " changed"
    );
  }
  if (event && action.endsWith(".quota_notice")) {
    const { kind, percent } = event.metadata;
    return (
      (event.resource.name || event.resource.type) +
      (percent === 100 ? " reached its " : " passed " + percent + "% of its ") +
      (kind === "bytes" ? "storage" : "object") +
      " quota"
    );
  }
  if (action === "share_settings.update") {
    if (event?.resource.type === "organization") return "Changed sharing policy";
    if (event?.resource.type === "bucket") return "Changed sharing of attached files";
  }
  if (
    event?.metadata.administrative === true &&
    ["share.update", "share.revoke", "share.restore"].includes(action)
  )
    return actions[action].replace("share link", "someone else’s share link");
  return actions[action] ?? action.replaceAll(/[._]/g, " ").replace(/^./, (c) => c.toUpperCase());
}
