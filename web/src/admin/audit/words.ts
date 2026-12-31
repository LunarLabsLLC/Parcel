import { bytes, date, iso } from "@parcel/ui";
import { actionLabel, instanceActions } from "../../api/audit";
import { deviceName } from "../../account/security/device";
import { categories } from "../queue/model";
import { parameters, type Event, type Filters } from "./log";
import { display } from "../policy/model";

export const separator = "\u00a0· ";
export const calendarDate = (value: string, time = false) =>
  date(value, time).replaceAll(" ", "\u00a0").replace(",\u00a0", ", ");
export const duration = (days: number) => display("retention_days", days);
export const deletion = (days: number, at: string, time = false) =>
  "Events older than " + duration(days) + " will be deleted on " + calendarDate(at, time) + ".";
export const groups: Record<string, string> = {
  "account.": "All account events",
  "account.recovery_link_": "All recovery link events",
  "instance_invitation.": "All invitation events",
  "identity_provider.": "All provider events",
  "moderation.": "All moderation events",
  "organization.": "All organization events",
  "audit.": "All reads of this log",
};
const targets: Record<string, string> = {
  account: "account",
  instance_invitation: "instance invitation",
  identity_provider: "provider",
  moderation_case: "case",
  organization: "organization",
};
export function targetType({ resource_type, resource_id }: Filters) {
  if (!resource_type) return;
  const type = targets[resource_type];
  return type ? (resource_id ? type : type + "s") : resource_type;
}
export const methods: Record<string, string> = {
  authenticator_app: "authenticator app",
  passkey: "passkey",
  recovery_code: "recovery code",
  passkeys: "passkeys",
  recovery_codes: "recovery codes",
  provider: "sign-in provider",
  password: "password",
};
export const results: Record<string, string> = {
  passed: "passed",
  unreachable: "provider did not answer",
  private_address: "private address or no HTTPS",
  issuer_mismatch: "issuer does not match",
  unusable_endpoints: "no usable addresses",
  pkce_unsupported: "no PKCE with S256",
  client_auth_unknown: "no client authentication that Parcel supports",
  no_signing_keys: "no signing keys",
  client_refused: "client refused",
  client_not_checked: "client not confirmed",
};
export const service = (name: string) =>
  name === "cloudflare_csam" ? "Cloudflare’s CSAM Scanning Tool" : name;
export const marks = (values: number[]) => values.map((n) => n + "%").join(", ");
export const removed = (names: string[]) =>
  names
    .map((key) =>
      key === "passkey" ? "passkeys" : key === "recovery_code" ? "recovery codes" : (methods[key] ?? key),
    )
    .join(", ") || "Nothing";
export const limit = (value: unknown, fallback: unknown) =>
  value == null ? "default of " + fallback : String(value);
export const stamp = (value: string) => calendarDate(value) + ", " + iso(value).slice(11, 19) + "\u00a0UTC";
export function browserName(agent: string) {
  return agent && deviceName(agent);
}
export function actionName(id: string) {
  if (id === "account.login") return "Sign-ins";
  return groups[id] ?? instanceActions[id] ?? id;
}

export function readFilters(metadata: Event["metadata"], events: Event[]): Filters {
  const filters = parameters((metadata.filters ?? {}) as Filters);
  const actor =
    filters.actor_id &&
    (events.find((e) => e.actor.id === filters.actor_id)?.actor ??
      events.find((e) => e.resource.type === "account" && e.resource.id === filters.actor_id)?.resource);
  const target =
    filters.resource_id &&
    (events.find((e) => e.resource.id === filters.resource_id)?.resource ??
      (filters.resource_type === "account"
        ? events.find((e) => e.actor.id === filters.resource_id)?.actor
        : undefined));
  return { ...filters, by: actor ? actor.name : undefined, about: target ? target.name : undefined };
}
function summary(m: Event["metadata"]) {
  const f = (m.filters ?? {}) as Filters;
  const type = targetType(f);
  return (
    [
      f.action && actionName(f.action),
      f.action_prefix && actionName(f.action_prefix),
      f.actor_id && "by one person",
      type && (f.resource_id ? "about one " : "about ") + type,
      f.since && "from " + stamp(f.since),
      f.until && "until " + stamp(f.until),
      typeof m.older_than === "string" && "older than " + stamp(m.older_than),
    ]
      .filter(Boolean)
      .join(separator) || "no filter"
  );
}
export function words(e: Event) {
  const { action, metadata: m, resource: r } = e;
  let label = instanceActions[action] ?? actionLabel(action);
  let target = r.name;
  let extra = "";
  let sentence = false;
  const organization = (m.organization as Event["resource"] | undefined)?.name;
  const category = categories[m.category as keyof typeof categories] ?? m.category;
  switch (action) {
    case "account.look_up":
      if (m.found === false) {
        label = "Looked up an address with no account";
        target = "Address not recorded";
      }
      break;
    case "account.sessions_end":
    case "account.sessions_revoke":
      extra =
        (m.at_sign_in ? "at sign-in, " : "") +
        (m.ended_sessions === 0
          ? action === "account.sessions_end"
            ? "no other session was open"
            : "no session was open"
          : m.ended_sessions + (m.ended_sessions === 1 ? " session ended" : " sessions ended"));
      break;
    case "account.two_step_reset":
      extra = (m.methods as string[]).length ? removed(m.methods as string[]) : "nothing was set up";
      break;
    case "account.recovery_link_create":
      if (m.replaced) label = "Replaced recovery link";
      break;
    case "account.organization_limit_update":
      extra = limit(m.from, m.default) + " to " + limit(m.to, m.default);
      break;
    case "account.disable":
    case "account.enable":
      if (organization)
        extra = "suspension of " + organization + (action === "account.enable" ? " lifted" : "");
      break;
    case "account.register":
    case "account.login": {
      extra =
        String(m.provider ?? m.method) +
        (m.second_step ? ", then " + (methods[String(m.second_step)] ?? m.second_step) : "") +
        (m.instance_admin ? separator + "first account, administrator of the instance" : "");
      const inviter = (m.instance_invitation as { invited_by_name: string } | undefined)?.invited_by_name;
      if (action === "account.register" && inviter) extra += separator + "invited by " + inviter;
      break;
    }
    case "account.password_change":
      if (m.replaced_recovery_link_password) extra = "replaced the password from a recovery link";
      break;
    case "account.passkey_add":
    case "account.passkey_remove":
      extra = "“" + m.name + "”";
      break;
    case "account.provider_connect":
    case "account.provider_disconnect":
      extra = m.provider + ", as " + m.signed_in_as;
      break;
    case "account.recovery_link_use":
      extra = "created by " + m.issued_by_name;
      break;
    case "account.two_step_wait":
      extra = m.wrong_codes + " wrong codes";
      break;
    case "account.recovery_link_expire":
      extra = "not used";
      break;
    case "audit.read":
      target = summary(m);
      break;
    case "identity_provider.update": {
      const before = m.before as Record<string, unknown>;
      const after = m.after as Record<string, unknown>;
      const renamed = before.name !== after.name;
      if (
        !renamed &&
        !m.client_secret_changed &&
        before.client_id === after.client_id &&
        before.enabled !== after.enabled
      )
        label = (after.enabled ? "Turned on" : "Turned off") + " sign-in provider";
      extra = [renamed && "was " + before.name, m.client_secret_changed && "new client secret"]
        .filter(Boolean)
        .join(separator);
      break;
    }
    case "identity_provider.delete":
      extra =
        m.accounts === 0
          ? "no account was connected"
          : m.accounts + (m.accounts === 1 ? " account was connected" : " accounts were connected");
      break;
    case "identity_provider.test":
      extra = results[String(m.result)] ?? String(m.result);
      break;
    case "moderation.lift_suspension": {
      const n = (m.enabled_accounts as string[] | null)?.length;
      if (n) extra = n + (n === 1 ? " account enabled" : " accounts enabled");
      break;
    }
    case "moderation.policy_update":
      if (e.actor.type === "system") {
        sentence = true;
        label = "Moderation policy changed";
        extra = "at the start of the server";
      }
      target = "";
      break;
    case "moderation.hash_scan_attest":
    case "moderation.hash_scan_withdraw":
      target = service((m.attestation as { service: string }).service);
      break;
    case "moderation.report":
      extra = String(category);
      break;
    case "moderation.case_open":
      extra = "from a " + m.source + separator + category;
      break;
    case "moderation.file_changed":
      extra = "now " + bytes(Number(m.size));
      break;
    case "organization.quota_update":
    case "organization.uploads_end":
      sentence = true;
      label = actionLabel(action, e) + (action === "organization.uploads_end" ? " of " + target : "");
      break;
    case "organization.recount": {
      sentence = true;
      label = "Counted the use of " + target + " again";
      const n = Number(m.buckets_corrected);
      const buckets = m.buckets_counted + (m.buckets_counted === 1 ? " bucket" : " buckets");
      extra =
        (m.finished ? (n || "none") + " of " + buckets : "stopped after " + buckets + ", " + (n || "none")) +
        (n > 1 ? " were wrong" : " was wrong");
      break;
    }
    case "instance.audit_retention_update":
      sentence = true;
      extra = duration(Number(m.from)) + " to " + duration(Number(m.to));
      break;
    case "instance.quota_update":
      sentence = true;
      if (m.kind === "notices") {
        label = "Marks of the quota notices changed";
        extra = marks(m.from as number[]) + " to " + marks(m.to as number[]);
      } else
        label = "Default quotas for " + (m.kind === "personal" ? "personal " : "") + "organizations changed";
      break;
    case "attachments.endpoints_update":
      sentence = true;
      break;
    default:
      if (r.type === "moderation_case" && organization)
        extra = organization + (m.disable_accounts ? separator + "owners’ accounts disabled" : "");
  }
  const mono =
    (r.type === "moderation_case" && action !== "moderation.lift_suspension") ||
    (r.type === "identity_provider" && !r.id);
  return { label, target, extra, sentence, mono };
}
