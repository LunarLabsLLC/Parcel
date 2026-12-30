import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { instanceActions } from "../../src/api/audit";
import { facts, organizationMessage } from "../../src/admin/audit/facts";
import { actionName, browserName, readFilters, removed, words } from "../../src/admin/audit/words";
import { parameters, type Event } from "../../src/admin/audit/log";

const data = readFileSync(
  new URL("../../../backend/internal/httpapi/testdata/instance-audit.txt", import.meta.url),
  "utf8",
);
const events = data
  .split("\n")
  .filter((line) => line.startsWith("instance "))
  .map((line) => {
    const [action, actor, target, json] = line.substring(9).split(" | ");
    const [type, ...name] = target.split(" ");
    return {
      action,
      resource: { type, name: name.join(" "), id: "target" },
      actor: { type: actor.split(" ")[0], name: actor.slice(actor.indexOf(" ") + 1), id: "actor" },
      metadata: JSON.parse(json.replaceAll('"*"', '"2026-12-30T13:58:40Z"')),
    } as Event;
  });
const sample = (action: string) => events.find((e) => e.action === action)!;

test("the instance picker covers every action the server records and every fixture renders", () => {
  expect(new Set(events.map((e) => e.action))).toEqual(new Set(Object.keys(instanceActions)));
  expect(Object.keys(instanceActions)).toHaveLength(45);
  for (const event of events) {
    expect(words(event).label).toBeTruthy();
    expect(JSON.stringify([words(event), facts(event)])).not.toMatch(/undefined|NaN|\[object Object\]/);
  }
  expect(actionName("account.login")).toBe("Sign-ins");
  expect(actionName("account.recovery_link_")).toBe("All recovery link events");
  expect(words({ ...events[0], action: "account.new_action" }).label).toBe("Account new action");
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
    "Sign-ins · by one person · about one account · older than 30 Dec 2026, 13:58:40",
  );
  expect(words({ ...e, metadata: { filters: {} } }).target).toBe("no filter");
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
    'olive Org reads this in its own log as "Organization suspended", by "Instance operator".',
  );
  expect(organizationMessage(sample("organization.recount"))).toBeUndefined();
  expect(organizationMessage(sample("moderation.quarantine"))).toBeUndefined();
});
