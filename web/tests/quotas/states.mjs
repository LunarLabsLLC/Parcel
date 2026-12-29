import assert from "node:assert/strict";
import { availability } from "../auth/states.mjs";
import { dialog, owner, field } from "../auth/steps/fixture.mjs";
import { fail } from "../auth/steps/states.mjs";
import { button, role, text } from "../sharing/fixture.mjs";
import { runningStates } from "./uploads.mjs";
import { fixture } from "./fixtures.mjs";

export async function pageStates(p, { base, usage, admin, change, menu, submit, go, check, snap }) {
  const configure = await fixture(p);
  const operator = "/admin/organizations/" + base.split("/").at(-1);
  const pause = async (path, trigger, ready, label) => {
    const gate = Promise.withResolvers();
    const pattern = "**/api/v1" + path;
    await p.route(
      pattern,
      async (route) => {
        await gate.promise;
        await route.fallback();
      },
      { times: 1 },
    );
    const response = p.waitForResponse(pattern);
    try {
      await trigger();
      await ready.waitFor();
      await check(p, label);
    } finally {
      gate.resolve();
    }
    await response;
  };
  await runningStates(p, { base, usage, admin, go, menu, snap, configure, pause, check, submit });
  configure({ live: true });
  for (const [name, path, source, label, target] of [
    ["usage", usage, base + "/usage?*", "Quotas of Acme", base + "/quota"],
    ["organizations", admin, admin + "?*", "Organizations get", operator + "/quota"],
  ]) {
    const instance = path === admin;
    const edit = () => change(instance ? "Acme" : undefined);
    await availability(p, path, source, name, text(p, label), check);
    await p
      .getByText(/Connection lost/)
      .first()
      .waitFor({ state: "hidden" });
    await pause(
      source,
      async () => {
        await edit();
        await button(dialog(p), "Cancel").click();
      },
      role(p, "status", "Refreshing"),
      name + "-refreshing",
    );
    await edit();
    const bytes = dialog(p).locator('[name="quota_bytes"]');
    if (instance && !(await bytes.count())) await text(dialog(p), "Set storage quota").click();
    await bytes.fill(instance ? "410" : "325");
    await p.context().setOffline(true);
    await p
      .getByText(/Connection lost/)
      .first()
      .waitFor();
    assert.ok(await button(dialog(p), "Change quotas").isDisabled());
    const reason = async () => {
      await button(dialog(p), "Change quotas").hover({ force: true });
      await p
        .getByText("Connection lost.", { exact: true })
        .filter({ visible: true })
        .first()
        .waitFor({ timeout: 1600 });
    };
    await reason();
    await check(p, name + "-offline-dialog", reason);
    await p.context().setOffline(false);
    await pause(
      target,
      () => button(dialog(p), "Change quotas").click(),
      role(dialog(p), "status", "Working"),
      name + "-pending",
    );
    await dialog(p).waitFor({ state: "hidden" });
    await edit();
    await bytes.fill("310");
    await fail(p, target, 401, "unauthorized");
    await button(dialog(p), "Change quotas").click();
    await role(p, "heading", "Sign in again").waitFor();
    await check(p, name + "-expired");
  }
  const authentication = "**/api/v1/admin/authentication";
  await p.route(authentication, (route) =>
    route.fulfill({ status: 503, json: { status: 503, title: "Service unavailable" } }),
  );
  await go(admin, "Organizations get");
  await button(p, "Try again").waitFor();
  await check(p, "organizations-partial");
  await p.unroute(authentication);
  await button(p, "Try again").click();
  await button(p, "Try again").waitFor({ state: "hidden" });
  const count = async () => {
    await menu("Acme", "Count again");
    await submit("Count again");
  };
  await pause(operator + "/recount", count, text(p, "Counting…").first(), "count-pending");
  await p.getByText(/^Counted again\./).waitFor();
  await go(admin, "Organizations get");
  await fail(p, operator + "/recount", 503, "unavailable");
  await count();
  await button(p, "Try again").waitFor();
  await check(p, "count-failed");
  await button(p, "Try again").click();
  await p.getByText(/^Counted again\./).waitFor();
  await go("/admin/people", "Find an account");
  await field(p, "Email address").fill(owner);
  await button(p, "Find account").click();
  await button(p, "Change organization limit").waitFor();
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  assert.ok(await button(p, "Change organization limit").isDisabled());
  await check(p, "people-offline");
  await p.context().setOffline(false);
  await button(p, "Change organization limit").click();
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  assert.ok(await button(dialog(p), "Change limit").isDisabled());
  await check(p, "people-offline-dialog");
  await p.context().setOffline(false);
  for (const [name, path] of [
    ["organizations", admin],
    ["people", "/admin/people"],
  ]) {
    await fail(p, path === admin ? admin + "?*" : "/admin/accounts?*", 403, "recent_sign_in_required");
    await go(path);
    if (path !== admin) {
      await field(p, "Email address").fill(owner);
      await button(p, "Find account").click();
    }
    await role(p, "heading", "Sign in again").waitFor();
    await check(p, name + "-recent");
  }
  configure({ owner: true });
  await go(admin, "Permission required");
  await p.getByText(/Only an administrator of this instance can open Organizations/).waitFor();
  await check(p, "organizations-denied");
  configure({ suspended: true });
  await go(usage, "has suspended Acme");
  await check(p, "usage-suspended");
  configure({ setup: true });
  await go(usage, "Set-up needed");
  await check(p, "usage-setup");
}
