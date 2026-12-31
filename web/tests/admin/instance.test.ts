import { expect, test } from "bun:test";
import { events as records } from "./audit/fixtures.mjs";
import { instanceActions } from "../../src/api/audit";
import { facts, organizationMessage } from "../../src/admin/audit/facts";
import { actionName, browserName, readFilters, removed, words } from "../../src/admin/audit/words";
import { parameters, type Event } from "../../src/admin/audit/log";

const events = records as Event[];
const sample = (action: string) => events.find((e) => e.action === action)!;

test("the instance picker covers every action the server records and every fixture renders", () => {
  expect(new Set(events.map((e) => e.action))).toEqual(new Set(Object.keys(instanceActions)));
  expect(Object.keys(instanceActions)).toHaveLength(50);
  for (const event of events) {
    expect(words(event).label).toBeTruthy();
    expect(JSON.stringify([words(event), facts(event)])).not.toMatch(/undefined|NaN|\[object Object\]/);
  }
  expect(actionName("instance_invitation.")).toBe("All invitation events");
  expect(actionName("account.login")).toBe("Sign-ins");
  expect(actionName("account.recovery_link_")).toBe("All recovery link events");
  expect(words({ ...events[0], action: "account.new_action" }).label).toBe("Account new action");
});
test("a retention change shows both limits in the row and the inspector", () => {
  const event = sample("instance.audit_retention_update");
  expect(words(event)).toMatchObject({
    label: "Changed how long this log is kept",
    sentence: true,
    extra: "365 days to 90 days",
  });
  expect(facts(event)).toEqual({ Before: "365 days", After: "90 days" });
});
test("reads resolve names only from loaded events and replay only supported filters", () => {
  const e = sample("audit.read");
  const metadata = {
    filters: {
      action: "account.login",
      actor_id: "actor",
      resource_type: "account",
      resource_id: "target",
      project_id: "excluded",
      cursor: "excluded",
    },
    older_than: "2026-12-30T13:58:40Z",
  };
  const login = sample("account.login");
  const f = readFilters(metadata, [login]);
  expect(f.by).toBe(login.actor.name);
  expect(f.about).toBe(login.resource.name);
  expect(readFilters(metadata, []).by).toBeUndefined();
  expect(JSON.parse(JSON.stringify(parameters(f)))).toEqual({
    action: "account.login",
    actor_id: "actor",
    resource_type: "account",
    resource_id: "target",
  });
  expect(words({ ...e, metadata }).target).toContain(
    "Sign-ins\u00a0· by one person\u00a0· about one account\u00a0· older than 30\u00a0Dec\u00a02026, 13:58:40\u00a0UTC",
  );
  expect(words({ ...e, metadata: { filters: {} } }).target).toBe("no filter");
  expect(words({ ...e, metadata: { filters: { resource_type: "account" } } }).target).toBe("about accounts");
});
test("account actions distinguish method, actor, target and absent values", () => {
  expect(removed(["authenticator_app", "passkey", "recovery_code"])).toBe(
    "authenticator app, passkeys, recovery codes",
  );
  expect(facts(sample("account.recovery_link_use")).Removed).toBe("Nothing");
  expect(words(sample("account.look_up")).target).toBe("Address not recorded");
  expect(words(sample("account.sessions_end")).extra).toBe("at sign-in, no other session was open");
  expect(words(sample("account.organization_limit_update")).extra).toBe("default of 5 to 2");
  expect(browserName("Firefox/145.0 (Linux)")).toBe("Firefox on Linux");
  expect(browserName("unknown")).toBe("An unknown browser");
  expect(browserName("")).toBe("");
});
test("rows distinguish first accounts, reports and empty results", () => {
  expect(words(sample("account.register")).extra).toBe(
    "password\u00a0· first account, administrator of the instance",
  );
  const metadata = { method: "password", instance_invitation: { invited_by_name: "Mira Okafor" } };
  expect(words({ ...sample("account.register"), metadata }).extra).toBe(
    "password\u00a0· invited by Mira Okafor",
  );
  expect(words({ ...sample("account.login"), metadata }).extra).toBe("password");
  expect(words(sample("moderation.case_open")).extra).toBe("from a report\u00a0· Other");
  expect(words({ ...sample("account.two_step_reset"), metadata: { methods: [] } }).extra).toBe(
    "nothing was set up",
  );
  expect(words({ ...sample("identity_provider.delete"), metadata: { accounts: 0 } }).extra).toBe(
    "no account was connected",
  );
  expect(
    words({
      ...sample("organization.recount"),
      metadata: { buckets_counted: 6, buckets_corrected: 0, finished: false },
    }).extra,
  ).toBe("stopped after 6 buckets, none was wrong");
  expect(facts(sample("organization.quota_update"))["Object quota"]).toBe("none, not changed");
});
test("policy changes separate sentences and use the policy's name for the sharing limit", () => {
  const startup = sample("moderation.policy_update");
  expect(words(startup)).toMatchObject({
    sentence: true,
    label: "Moderation policy changed",
    extra: "at the start of the server",
  });
  const policy = facts(startup);
  expect(policy.Reason).toMatch(/^Before: .*\nAfter: PARCEL_CLOUDFLARE_ATTESTATION is permitted\.$/);
  expect(policy.Sharing).toMatch(/^Before: .*\nAfter: public_exposure is allowed/);
  expect(policy["Public sharing limit"]).toBe("None to Without a hash check");
  const admin = events.find((e) => e.action === "moderation.policy_update" && e.actor.type === "user")!;
  expect(words(admin).sentence).toBe(false);
  expect(facts(admin).Attestation).toBe("Before: Turned on for this zone.\nAfter: None");
});
test("server configuration, issuer tests and administrator changes keep their own words", () => {
  expect(words(sample("identity_provider.test")).extra).toBe("client refused");
  expect(facts(sample("identity_provider.update"))).toEqual({
    Name: "Keycloak to Company",
    "Client secret": "Changed",
  });
  expect(words(events.find((e) => e.metadata.client_secret_changed === false)!).label).toBe(
    "Turned on sign-in provider",
  );
  expect(facts(sample("attachments.endpoints_update")).Added).toBe("https://s3.example.com");
  expect(facts(sample("organization.quota_update"))["Storage quota"]).toBe("none to 1 TiB");
  expect(organizationMessage(sample("moderation.suspend_owner"))).toContain(
    "olive Org reads this in its own log as “Organization suspended”, by “Instance operator”.",
  );
  expect(organizationMessage(sample("organization.recount"))).toBeUndefined();
  expect(organizationMessage(sample("moderation.quarantine"))).toBeUndefined();
});
