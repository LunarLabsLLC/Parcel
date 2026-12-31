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
export const instanceActions: Record<string, string> = {
  "account.login": "Signed in",
  "account.register": "Created account",
  "account.look_up": "Looked up account",
  "account.sessions_revoke": "Signed account out everywhere",
  "account.two_step_reset": "Reset two-step sign-in",
  "account.recovery_link_create": "Created recovery link",
  "account.recovery_link_revoke": "Revoked recovery link",
  "account.organization_limit_update": "Changed organization limit",
  "account.instance_admin_grant": "Granted instance administrator right",
  "account.instance_admin_revoke": "Revoked instance administrator right",
  "account.disable": "Disabled account",
  "account.enable": "Enabled account",
  "account.password_change": "Changed password",
  "account.sessions_end": "Signed out all other sessions",
  "account.passkey_add": "Added passkey",
  "account.passkey_remove": "Removed passkey",
  "account.authenticator_app_add": "Added authenticator app",
  "account.authenticator_app_remove": "Removed authenticator app",
  "account.recovery_codes_create": "Created recovery codes",
  "account.provider_connect": "Connected sign-in provider",
  "account.provider_disconnect": "Disconnected sign-in provider",
  "account.recovery_link_use": "Used recovery link",
  "account.two_step_wait": "Too many wrong codes",
  "account.recovery_link_expire": "Recovery link expired",
  "instance_invitation.create": "Invited person to the instance",
  "instance_invitation.revoke": "Revoked invitation to the instance",
  "identity_provider.create": "Added sign-in provider",
  "identity_provider.update": "Changed sign-in provider",
  "identity_provider.test": "Tested sign-in provider",
  "identity_provider.delete": "Removed sign-in provider",
  "moderation.case_open": "Opened case",
  "moderation.report": "Received report",
  "moderation.dismiss": "Dismissed case",
  "moderation.quarantine": "Quarantined object",
  "moderation.remove": "Removed object",
  "moderation.suspend_owner": "Suspended organization",
  "moderation.place_hold": "Placed legal hold",
  "moderation.release_hold": "Released legal hold",
  "moderation.lift_suspension": "Lifted suspension",
  "moderation.file_changed": "Object changed at its source",
  "moderation.policy_update": "Changed moderation policy",
  "moderation.hash_scan_attest": "Gave attestation",
  "moderation.hash_scan_withdraw": "Withdrew attestation",
  "organization.quota_update": actions["organization.quota_update"],
  "organization.uploads_end": "Ended running uploads",
  "organization.recount": "Counted organization use again",
  "instance.quota_update": "Default quotas changed",
  "instance.audit_retention_update": "Changed how long this log is kept",
  "attachments.endpoints_update": "Endpoints for attached buckets changed",
  "audit.read": "Read the audit log",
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
