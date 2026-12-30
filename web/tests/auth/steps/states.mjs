import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { availability, show } from "../states.mjs";
import { security, dialog, field, register, api, enter, email, watchNotices } from "./fixture.mjs";

const now = "2026-12-20T14:02:00Z";
const provider = { id: randomUUID(), name: "Keycloak" };
export const attempt = {
  step: "second_step",
  second_step: { methods: ["authenticator_app", "passkey", "recovery_code"] },
  provider: null,
  reported: null,
  may_register: false,
  notice: null,
  reason: null,
};
const pending = "/auth/attempt";
const path = "/me/two-step";
export const fail = (p, url, status, code, detail = code) =>
  p.route(
    "**/api/v1" + url,
    (r) =>
      r.fulfill({ status, headers: { "Retry-After": "150" }, json: { status, code, detail, title: detail } }),
    { times: 1 },
  );

async function recentCodes(p, check, prefix) {
  const panel = dialog(p);
  await fail(p, pending + "/code", 401, "invalid_code");
  await enter(panel, "123456");
  await panel.getByText(/Codes change every/).waitFor();
  await check(p, prefix + "-second-wrong");
  await fail(p, pending + "/code", 429, "too_many_attempts");
  await enter(panel, "123457");
  await panel.getByText(/Too many attempts/).waitFor();
  await check(p, prefix + "-second-wait");
  await button(panel, "Use a passkey").click();
  await heading(panel, "Use your passkey");
  await check(p, prefix + "-second-passkey");
}

export async function run({ page, setup, check }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const cfg = await api(p, "/auth/config");
  const config = (passkeys = true) =>
    p.route(
      "**/api/v1/auth/config",
      (r) => r.fulfill({ json: { ...cfg, passkeys, oidc_providers: [provider] } }),
      { times: 1 },
    );
  const read = async (url, data, label, ready) => {
    await show(p, security, url, data);
    await p.getByText(ready).first().waitFor();
    await check(p, label);
  };
  const step = async (methods = attempt.second_step.methods) => {
    await show(p, "/login/continue", pending, { ...attempt, second_step: { methods } });
    await heading(
      p,
      !methods.length
        ? "Ask the operator"
        : methods[0] === "passkey"
          ? "Use your passkey"
          : "Enter your code",
    );
  };
  const code = async (status, key) => {
    await fail(p, pending + "/code", status, key);
    await enter(p, "123456");
  };
  await step();
  await check(p, "second-choices");
  await code(429, "too_many_attempts");
  await p.getByText(/Too many attempts/).waitFor();
  await check(p, "second-rate");
  await button(p, "Use a passkey").click();
  await heading(p, "Use your passkey");
  await check(p, "second-key");
  await fail(p, pending + "/passkey/challenge", 401, "passkey_refused");
  if (await button(p, "Use passkey").isEnabled()) await button(p, "Use passkey").click();
  await text(p, "No passkey was used.").waitFor();
  await check(p, "second-key-refused");
  await button(p, "Use a recovery code").click();
  await heading(p, "Enter a recovery code");
  await check(p, "second-recovery-options");
  await button(p, "Use your authenticator app").click();
  await p.getByText(/Too many attempts/).waitFor();
  await step();
  await code(409, "sign_in_stopped");
  await heading(p, "Sign in to Parcel");
  await check(p, "second-stopped");
  await fail(p, "/auth/login", 401, "second_step_required");
  await p.route("**/api/v1/auth/attempt", (r) => r.fulfill({ json: attempt }), { times: 1 });
  await field(p, "Email").fill(email);
  await field(p, "Password").fill(pwd);
  await button(p, "Sign in").click();
  await heading(p, "Enter your code");
  await step();
  await code(403, "account_disabled");
  await heading(p, "This account is disabled");
  await check(p, "second-disabled");
  await step(["passkey"]);
  await check(p, "second-key-only");
  await step([]);
  await p.getByText(/Only the operator/).waitFor();
  await check(p, "second-none");
  const details = await api(p, path);
  const codes = { left: 2, total: 10, created_at: now };
  const key = {
    id: randomUUID(),
    name: "Work phone",
    created_at: now,
    last_used_at: now,
    usable: false,
    can_remove: true,
  };
  const app = { added_at: now, last_used_at: now, can_remove: true };
  const on = { ...details, on: true, recovery_codes: codes, passkeys: [key] };
  const wrong_codes = {
    at: now,
    ip: "203.0.113.7",
    user_agent: "Mozilla/5.0 (X11; Linux x86_64) Firefox/123.0",
  };
  const newest = "2026-12-20T14:02:00.123456Z";
  await watchNotices(p);
  const seen = p.waitForResponse((r) => r.url().endsWith(path + "/notices/seen"));
  await read(
    path,
    {
      ...details,
      reset_at: "2026-12-20T14:02:00.123455Z",
      reset_by: "administrator",
      wrong_codes: { ...wrong_codes, at: newest },
      notice_pending: true,
    },
    "security-notices",
    /Firefox on Linux/,
  );
  assert.equal((await seen).status(), 204);
  assert.deepEqual(await p.evaluate(() => window.receipt), { through: newest });
  const manual = p.waitForResponse((r) => r.url().endsWith(path + "/notices/seen"));
  await fail(p, path + "/notices/seen", 503, "service_unavailable");
  await show(p, security, path, { ...on, notice_pending: true, wrong_codes: { ...wrong_codes, ip: null } });
  const failed = await manual;
  assert.equal(failed.status(), 503);
  assert.deepEqual(await p.evaluate(() => window.receipt), { through: now });
  await p.getByText(/Firefox on Linux\./).waitFor();
  assert.equal(await p.getByText(/Parcel could not finish/).count(), 0);
  await check(p, "security-wrong-no-address");
  const me = await api(p, "/me");
  const connection = { email: me.user.email, connected_at: now, last_used_at: now };
  const data = [{ ...provider, enabled: true, connection, can_disconnect: true }];
  const providers = (r) => r.fulfill({ json: { data, next_cursor: null } });
  await p.route("**/api/v1/me/providers", providers);
  const notice = { ...on, authenticator_app: app, passkeys: [], wrong_codes };
  await read(path, notice, "security-wrong-mixed", /entered your password or signed in at Keycloak/);
  const user = { ...me.user, password_changed_at: null };
  data[0].can_disconnect = false;
  const passwordless = (r) => r.fulfill({ json: { ...me, user } });
  await p.route("**/api/v1/me", passwordless);
  await read(path, notice, "security-wrong-provider", /They had already signed in at Keycloak/);
  const phone = { ...key, usable: true };
  await show(p, security, path, { ...on, authenticator_app: app, passkeys: [phone] });
  const remove = async (name, url, remaining) => {
    await button(p, "Actions for " + name).click();
    await role(p, "menuitem", "Remove").click();
    await p.route("**/api/v1" + url, (r) => r.fulfill({ json: { ended_sessions: 0 } }), { times: 1 });
    await p.route("**/api/v1" + path, (r) => r.fulfill({ json: remaining }), { times: 1 });
    await button(dialog(p), "Remove").click();
    await text(p, "Other sessions may still be signed in.").waitFor();
  };
  await remove("authenticator app", path + "/authenticator-app", { ...on, passkeys: [phone] });
  await text(p, "Then create new recovery codes.").waitFor();
  await check(p, "app-removed-provider");
  await remove(key.name, "/me/passkeys/" + key.id, details);
  await text(p, "Two-step sign-in is off.").waitFor();
  assert.equal(await p.getByText(/^Then /).count(), 0);
  await check(p, "passkey-removed-provider");
  await p.unroute("**/api/v1/me", passwordless);
  await p.unroute("**/api/v1/me/providers", providers);
  await read(
    path,
    { ...on, wrong_codes: { at: now, ip: null, user_agent: "Visit untrusted.example" } },
    "security-limited",
    /an unknown browser/,
  );
  assert.equal(await p.getByText(/untrusted.example/).count(), 0);
  await config(false);
  await read(path, { ...on, recovery_codes: { ...codes, left: 0 } }, "security-none", /none is left/);
  assert.equal(await button(p, "Add passkey").count(), 0);
  await config();
  await read(
    path,
    { ...on, passkeys: [{ ...key, usable: true, can_remove: false }] },
    "passkey-only",
    /only way to sign in/,
  );
  await read(
    path,
    { ...on, authenticator_app: app, passkeys: [{ ...key, usable: true }] },
    "security-all",
    /Work phone/,
  );
  await button(p, "Actions for Work phone").click();
  await role(p, "menuitem", "Remove").click();
  await button(dialog(p), "Remove").waitFor();
  await check(p, "passkey-remove-other");
  await fail(p, "/me/passkeys/*", 409, "last_sign_in_method", "This is your only way to sign in.");
  await button(dialog(p), "Remove").click();
  await text(p, "This is your only way to sign in.").waitFor();
  await check(p, "passkey-remove-refused");
  await button(dialog(p), "Cancel").click();
  await button(p, "Actions for authenticator app").click();
  await role(p, "menuitem", "Replace").click();
  await heading(p, "Replace your authenticator app");
  await fail(p, path + "/authenticator-app/confirm", 409, "setup_stopped");
  await enter(p, "123456");
  await button(p, "Start again").waitFor();
  await p.waitForFunction(() => document.activeElement?.textContent === "Start again");
  await check(p, "replace-stopped");
  await button(p, "Start again").click();
  await p.locator('input[name="code"]').waitFor();
  await button(dialog(p), "Cancel").click();
  await p.goto(security);
  await button(p, "Set up an authenticator app").click();
  await fail(p, path + "/authenticator-app/confirm", 409, "setup_stopped");
  await enter(p, "123456");
  await button(p, "Start again").waitFor();
  await p.waitForFunction(() => document.activeElement?.textContent === "Start again");
  await check(p, "setup-stopped");
  await button(dialog(p), "Cancel").click();
  await fail(p, path + "/authenticator-app", 403, "recent_sign_in_required");
  await button(p, "Set up an authenticator app").click();
  await heading(p, "Sign in again");
  assert.equal(await button(dialog(p), "Use a passkey").count(), 0);
  await check(p, "security-recent");
  await fail(p, "/auth/login", 401, "second_step_required");
  await p.route("**/api/v1/auth/attempt", (r) => r.fulfill({ json: attempt }), { times: 1 });
  await field(dialog(p), "Password").fill(pwd);
  await button(dialog(p), "Sign in").click();
  await button(dialog(p), "Use a recovery code").waitFor();
  await button(dialog(p), "Close").waitFor();
  await check(p, "security-second");
  await recentCodes(p, check, "security");
  await button(dialog(p), "Cancel").click();
  await button(p, "Set up an authenticator app").waitFor();
  await availability(p, security, path, "two-step", button(p, "Set up an authenticator app"), check);
  await p.goto("/admin/people");
  const find = async () => {
    await field(p, "Email address").fill(email);
    await button(p, "Find account").click();
  };
  let searches = 0;
  const search = /\/api\/v1\/admin\/accounts\?email=/;
  const person = {
    id: randomUUID(),
    email,
    name: "Jon Abel",
    instance_admin: false,
    two_step: true,
    disabled: true,
    created_at: now,
  };
  await p.route(search, (route) => {
    searches++;
    return route.fulfill({ json: { data: [person], next_cursor: null } });
  });
  const gate = Promise.withResolvers();
  await p.route(
    search,
    async (r) => {
      searches++;
      await gate.promise;
      await r.fulfill({ status: 503, json: { status: 503, title: "Service unavailable" } });
    },
    { times: 1 },
  );
  await find();
  await text(p, "Finding account").waitFor();
  await check(p, "people-loading");
  gate.resolve();
  await text(p, "The search did not finish. Try again.").waitFor();
  await check(p, "people-error");
  assert.equal(searches, 1);
  await find();
  await heading(p, "Jon Abel");
  await check(p, "people-disabled");
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  await check(p, "people-offline");
  await p.context().setOffline(false);
  const reset = button(p, "Reset two-step sign-in");
  const send = async (status, reason, detail) => {
    await fail(p, "/admin/accounts/*/two-step", status, reason, detail);
    await reset.click();
    await button(dialog(p), "Reset two-step sign-in").click();
  };
  await send(
    409,
    "last_sign_in_method",
    "A passkey is the only way to sign in to this account, so resetting it would lock the person out.",
  );
  await text(p, "Nothing was changed.").waitFor();
  await check(p, "people-last-method");
  await button(dialog(p), "Cancel").click();
  await send(409, "two_step_off");
  await text(p, "This account does not use two-step sign-in.").waitFor();
  await check(p, "people-off");
  await find();
  await send(403, "self_reset");
  await p.getByText(/This is your account/).waitFor();
  await check(p, "people-self-refused");
  assert.equal(await reset.count(), 0);
  await find();
  await send(404, "not_found");
  await text(p, "This account no longer exists.").waitFor();
  await check(p, "people-gone");
  await find();
  await send(403, "recent_sign_in_required");
  await heading(p, "Sign in again");
  await check(p, "people-recent");
  await fail(p, "/auth/login", 401, "second_step_required");
  await p.route("**/api/v1/auth/attempt", (r) => r.fulfill({ json: attempt }), { times: 1 });
  await field(dialog(p), "Password").fill(pwd);
  await button(dialog(p), "Sign in").click();
  await button(dialog(p), "Use a recovery code").waitFor();
  await check(p, "people-second");
  await recentCodes(p, check, "people");
  await button(dialog(p), "Exit admin").click();
  await p.reload();
  assert.equal(searches, 5);
}
