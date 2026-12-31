import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../sharing/fixture.mjs";
import { api, dialog, field, owner, register } from "../auth/steps/fixture.mjs";
import { enableDex, hold, lose } from "../auth/steps/recovery.mjs";
import { find } from "../auth/steps/sessions.mjs";
import { attempt, fail } from "../auth/steps/states.mjs";
import { action, confirm, done, emailField, menu } from "../organization/invitations.mjs";
import { action as filter, authorize } from "./instance.mjs";

const accounts = "/admin/people";
const pending = accounts + "/invitations";
const base = "/admin/invitations";
const endpoint = "**/api/v1" + base;
const list = endpoint + "?*";
const create = "Create invitation";
const replace = "Replace link";
const revoke = "Revoke invitation";
const make = "Make instance administrator";
const remove = "Remove instance administrator";
const email = "kai@example.org";
const invite = (p) => button(p, "Invite person").first();

async function openList(p, check) {
  const loading = await hold(p, list);
  await role(p, "link", "Invitations").click();
  await loading.sent;
  await p.locator('[data-layout="table"]').waitFor();
  await check(p, "loading");
  loading.release();
  await heading(p, "No pending invitations");
  await check(p, "empty");
  await p.route(
    list,
    (route) =>
      route.fulfill({
        status: 500,
        json: { status: 500, code: "internal_error", request_id: "62d62b77e532d650" },
      }),
    { times: 3 },
  );
  await p.reload();
  await button(p, "Copy request ID").waitFor();
  await text(p, "Could not load pending invitations.").waitFor();
  await check(p, "list-error");
  await button(p, "Try again").click();
  await heading(p, "No pending invitations");
  await role(p, "link", "Accounts").click();
}

async function createLink({ p, check, pwd, expire }) {
  await field(p, "Email address").fill(email);
  await button(p, "Find account").click();
  const prefill = button(p, "Invite " + email);
  await prefill.waitFor();
  assert.equal(new URL(p.url()).search, "");
  await check(p, "account-missing");
  const loading = await hold(p, "**/api/v1/admin/organizations?*");
  await prefill.click();
  await loading.sent;
  assert.equal(await emailField(p).inputValue(), email);
  assert.equal(await dialog(p).getByRole("combobox").count(), 0);
  await check(p, "invite-loading");
  loading.release();
  await dialog(p)
    .getByText(/personal workspace/)
    .waitFor();
  await check(p, "invite-prefilled");
  await emailField(p).fill("");
  assert.ok(await confirm(p, create).isDisabled());
  await check(p, "invite-empty");
  await emailField(p).fill("invalid");
  await emailField(p).blur();
  await dialog(p).locator('input[aria-invalid="true"]').waitFor();
  await check(p, "invite-invalid");
  await emailField(p).fill(owner);
  await confirm(p, create).click();
  await text(p, "An account has this address already. Find it under Accounts.").waitFor();
  await check(p, "invite-existing");
  await emailField(p).fill(email);
  await p.context().setOffline(true);
  await text(dialog(p), "Connection lost.").waitFor();
  assert.ok(await confirm(p, create).isDisabled());
  await check(p, "invite-offline");
  await p.context().setOffline(false);
  assert.equal(await emailField(p).inputValue(), email);
  await fail(p, base, 429, "rate_limited");
  await confirm(p, create).click();
  const limited = dialog(p).getByText(/Too many attempts. Try again at/);
  await limited.waitFor();
  await check(p, "invite-limited", undefined, { prepare: () => limited.scrollIntoViewIfNeeded() });
  expire(true);
  await confirm(p, create).click();
  await heading(p, "Sign in again");
  await dialog(p)
    .getByText(/last hour/)
    .waitFor();
  await check(p, "invite-recent");
  await authorize(p, pwd);
  assert.equal(await emailField(p).inputValue(), email);
  assert.equal((await api(p, base)).data.length, 0);
  const wait = await hold(p, endpoint);
  await confirm(p, create).click();
  const request = await wait.sent;
  assert.deepEqual(request.postDataJSON(), { email });
  assert.ok(request.headers()["idempotency-key"]);
  assert.ok(await confirm(p, "Cancel").isDisabled());
  await check(p, "invite-creating");
  wait.release();
  await confirm(p, "Show").waitFor();
  const output = dialog(p).locator("output");
  assert.ok((await output.textContent()).endsWith("#••••••••Hidden"));
  assert.equal(await text(dialog(p), "Role").count(), 0);
  assert.ok(await confirm(p, "Done").isDisabled());
  await check(p, "invitation-link");
  await p.evaluate(() => history.back());
  await heading(p, "Leave without copying this link?");
  await check(p, "invitation-leave");
  await confirm(p, "Cancel").click();
  await p.context().setOffline(true);
  await p.waitForFunction(() => !navigator.onLine);
  await check(p, "invitation-link-offline");
  await confirm(p, "Copy invitation link").click();
  await text(dialog(p), "Copied").waitFor();
  await confirm(p, "Show").click();
  const url = await output.textContent();
  assert.ok(url.startsWith(process.env.PARCEL_TEST_URL + "/invite#"));
  await check(p, "invitation-link-shown");
  await p.context().setOffline(false);
  await done(p);
  await p.waitForURL("**" + pending);
  await action(p, email).waitFor();
  assert.equal(await role(p, "columnheader", "Role").count(), 0);
  return url;
}

async function table({ p, sql, check, sender }) {
  const ana = "ana@example.org";
  const sam = "sam@example.org";
  const { invitation } = await api(p, base, { email: ana });
  const other = await api(sender, base, { email: sam });
  sql(
    "UPDATE instance_invitations SET created_at=now()-interval '6 days 21 hours', expires_at=now()+interval '3 hours' WHERE email='ana@example.org'",
  );
  await p.reload();
  await text(p, "Expires soon").waitFor();
  await role(p, "link", "Invitations 3").waitFor();
  await text(p, "6 d ago").waitFor();
  await check(p, "pending");
  for (const name of ["Email", "Invited by", "Expires", "Sent"]) {
    const header = role(p, "columnheader", name);
    await header.click();
    assert.equal(await header.getAttribute("aria-sort"), "ascending");
    if (name === "Invited by") assert.ok((await p.locator("tbody tr").first().innerText()).includes(sam));
    await check(p, "sort-" + name.replaceAll(" ", "-").toLowerCase());
  }
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  assert.ok(await invite(p).isDisabled());
  await check(p, "pending-offline");
  await p.context().setOffline(false);
  await invite(p).click();
  await emailField(p).fill(email);
  await emailField(p).blur();
  await confirm(p, "Replace invitation").waitFor();
  await check(p, "invite-duplicate");
  await confirm(p, "Cancel").click();
  await check(p, "menu", undefined, {
    prepare: async () => {
      if (!(await p.getByRole("menu").isVisible())) await action(p, email).click();
      await role(p, "menuitem", replace).waitFor();
    },
  });
  await p.keyboard.press("Escape");
  const reading = await hold(p, list);
  await menu(p, email, replace);
  await reading.sent;
  await check(p, "replace-reading");
  reading.release();
  await confirm(p, replace).waitFor();
  await check(p, "replace");
  const replacing = await hold(p, endpoint);
  await confirm(p, replace).click();
  assert.deepEqual((await replacing.sent).postDataJSON(), { email });
  await check(p, "replacing");
  replacing.release();
  await confirm(p, "Show").click();
  const url = await dialog(p).locator("output").textContent();
  await confirm(p, "Hide").click();
  await check(p, "replaced");
  await done(p);
  await api(p, base + "/" + invitation.id, undefined, "DELETE");
  await menu(p, ana, replace);
  await heading(p, "This invitation is no longer pending");
  await check(p, "replace-gone");
  await confirm(p, "Close").last().click();
  await menu(p, sam, revoke);
  await confirm(p, revoke).waitFor();
  await check(p, "revoke");
  const revoking = await hold(p, endpoint + "/*");
  await confirm(p, revoke).click();
  const request = await revoking.sent;
  assert.ok(request.url().endsWith("/" + other.invitation.id));
  await check(p, "revoking");
  revoking.release();
  await text(p, "Revoked the invitation for " + sam).waitFor();
  await check(p, "revoked");
  return url;
}

export async function run(context) {
  const { page, setup, check } = context;
  const p = await page();
  const { pwd } = await register(p, setup);
  const queries = [];
  p.on("request", (req) => {
    if (new URL(req.url()).pathname.endsWith(base)) queries.push(req.method());
  });
  await p.goto(accounts);
  await invite(p).waitFor();
  await check(p, "accounts");
  assert.deepEqual(queries, []);
  await openList(p, check);
  const first = await createLink({ ...context, p, pwd });
  const sender = await page();
  await sender.goto("/login");
  const { user: second } = await api(sender, "/auth/register", {
    email: "ines@example.org",
    name: "Inés Martínez de la Cruz Fernández",
    password: randomUUID(),
  });
  await api(p, "/admin/accounts/" + second.id + "/instance-admin", { instance_admin: true }, "PUT");
  const state = { ...context, p, pwd, sender };
  const url = await table(state);
  assert.ok(first !== url);
  const user = await accept(state, first, url);
  await changes(state, user);
  await moreInvitations(state);
  await audit(state);
  await access(state);
  await strain(state);
  await variants(state);
}

async function accept({ p, page, check, dex }, first, url) {
  await enableDex(p, dex);
  await p.goto(url);
  await p.getByText(/This browser is signed in as/).waitFor();
  assert.equal(await p.locator("input[type=email]").isEditable(), false);
  await check(p, "accept-other");
  const guest = await page();
  await guest.goto(first);
  await heading(guest, "This invitation does not work");
  await check(guest, "accept-replaced");
  const preview = "**/api/v1/auth/invitations/preview";
  await fail(guest, "/auth/invitations/preview", 503, "unavailable");
  await guest.goto(url);
  await heading(guest, "Cannot reach the server");
  await check(guest, "accept-error");
  const wait = await hold(guest, preview);
  await button(guest, "Try again").click();
  await wait.sent;
  await heading(guest, "Checking your invitation");
  assert.equal(new URL(guest.url()).hash, "");
  await check(guest, "accept-checking");
  wait.release();
  await heading(guest, "Create your account");
  await button(guest, "Continue with Dex").waitFor();
  const label = email + " has been invited to " + new URL(url).host + ".";
  assert.ok((await guest.locator("main").textContent()).includes(label));
  assert.equal(await guest.locator("input[type=email]").isEditable(), false);
  await check(guest, "accept");
  await guest.context().setOffline(true);
  await text(guest, "Connection lost.").waitFor();
  assert.ok(await button(guest, "Create account").isDisabled());
  await check(guest, "accept-offline");
  await guest.context().setOffline(false);
  await guest.locator("input[name=name]").fill("Kai Brandt");
  await guest.locator("input[name=password]").fill(randomUUID());
  const creating = await hold(guest, "**/api/v1/auth/register");
  await button(guest, "Create account").click();
  await creating.sent;
  await check(guest, "accept-creating");
  creating.release();
  await guest.waitForURL("**/orgs");
  const me = await api(guest, "/me");
  assert.equal(me.user.email, email);
  assert.equal(me.user.instance_admin, false);
  assert.deepEqual(
    me.organizations.map((m) => m.organization.kind),
    ["personal"],
  );
  await guest.goto(pending);
  await heading(guest, "Permission required");
  await check(guest, "denied");
  return me.user;
}

async function changes({ p, pwd, sql, check }, user) {
  await p.goto(accounts);
  await find(p, owner);
  await p.getByText(/This is your account/).waitFor();
  assert.equal(await button(p, remove).count(), 0);
  await check(p, "account-self");
  await find(p, email);
  await button(p, make).waitFor();
  await check(p, "account-person", undefined, {
    prepare: () => button(p, make).scrollIntoViewIfNeeded(),
  });
  const path = "/admin/accounts/" + user.id + "/instance-admin";
  const writes = [];
  let searches = 0;
  p.on("request", (request) => {
    if (new URL(request.url()).pathname.endsWith("/admin/accounts")) searches++;
    if (request.url().endsWith(path)) writes.push(request.postDataJSON());
  });
  const stale = () => sql("UPDATE sessions SET authenticated_at=now()-interval '6 minutes'");
  const fresh = async (action, label) => {
    stale();
    await confirm(p, action).click();
    await heading(p, "Sign in again");
    await dialog(p)
      .getByText(/last 5 minutes/)
      .waitFor();
    await check(p, label + "-recent");
    const count = writes.length;
    await authorize(p, pwd);
    await confirm(p, action).waitFor();
    assert.equal(writes.length, count);
  };
  const recovery = "Create recovery link";
  await button(p, recovery).click();
  await fresh(recovery, "recovery");
  await confirm(p, "Cancel").click();
  const refusal = async (action, status, code, detail) => {
    await fail(p, path, status, code, detail);
    await confirm(p, action).click();
    await text(dialog(p), detail).waitFor();
    await dialog(p)
      .getByText(/Nothing was changed/)
      .waitFor();
    if (code === "last_instance_admin")
      await dialog(p).getByText(/Make another account an administrator first/).waitFor();
    assert.equal(await confirm(p, action).count(), 0);
    await check(p, "admin-" + code.replaceAll("_", "-"));
    await confirm(p, "Close").last().click();
  };
  await button(p, make).click();
  await refusal(
    make,
    403,
    "self_instance_admin",
    "This is your account. Another administrator has to change this.",
  );
  for (const [action, submit, label] of [
    [make, make, "grant"],
    [remove, "Remove administrator", "remove"],
  ]) {
    const grant = action === make;
    await button(p, action).click();
    if (!grant) {
      await refusal(submit, 409, "last_instance_admin", "This instance needs at least one administrator.");
      await button(p, action).click();
    }
    await check(p, label);
    await p.context().setOffline(true);
    await text(dialog(p), "Connection lost.").waitFor();
    assert.ok(await confirm(p, submit).isDisabled());
    await check(p, label + "-offline");
    await p.context().setOffline(false);
    await fresh(submit, label);
    const wait = await hold(p, "**/api/v1" + path);
    await confirm(p, submit).click();
    const sent = await wait.sent;
    assert.equal(sent.method(), "PUT");
    assert.deepEqual(sent.postDataJSON(), { instance_admin: grant });
    await check(p, label + "-pending");
    wait.release();
    await button(p, grant ? remove : make).waitFor();
    await p
      .getByText(grant ? /is an instance administrator now/ : /is no longer an instance administrator/)
      .waitFor();
    assert.equal(
      await p.locator("dt", { hasText: "Instance administrator" }).locator("+ dd").textContent(),
      grant ? "Yes" : "No",
    );
    await check(p, label + "-success");
  }
  assert.equal(searches, 0);
  await button(p, make).click();
  await fail(p, path, 404, "not_found");
  await confirm(p, make).click();
  await text(p, "This account no longer exists.").waitFor();
  assert.equal(await dialog(p).count(), 0);
  assert.equal(await button(p, make).count(), 0);
  await check(p, "admin-not-found");
  await find(p, email);
  await button(p, make).click();
  sql("UPDATE users SET disabled_at=now() WHERE email='kai@example.org'");
  await confirm(p, make).click();
  await text(dialog(p), "This account is disabled.").waitFor();
  assert.equal(await confirm(p, make).count(), 0);
  await check(p, "admin-disabled");
  await confirm(p, "Close").last().click();
  const disabled = async (admin) => {
    await find(p, email);
    await text(p, "Disabled").waitFor();
    const action = button(p, admin ? remove : make);
    assert.equal(await action.isDisabled(), !admin);
    assert.equal(await action.getAttribute("aria-describedby"), admin ? null : "disabled-account");
    await check(p, admin ? "account-disabled-admin" : "account-disabled", undefined, {
      prepare: () => p.locator("#disabled-account").scrollIntoViewIfNeeded(),
    });
  };
  await disabled(false);
  sql("UPDATE users SET disabled_at=NULL WHERE email='kai@example.org'");
  await find(p, email);
  await button(p, make).click();
  await p.route("**/api/v1" + path, lose, { times: 1 });
  await confirm(p, make).click();
  await text(dialog(p), "Parcel got no answer. The change may have been saved.").waitFor();
  await confirm(p, make).and(p.locator(":enabled")).waitFor();
  await check(p, "grant-no-answer");
  await confirm(p, "Cancel").click();
  sql("UPDATE users SET disabled_at=now() WHERE email='kai@example.org'");
  await disabled(true);
  await button(p, remove).click();
  await confirm(p, "Remove administrator").click();
  await button(p, make).waitFor();
  assert.ok(await button(p, make).isDisabled());
  sql("UPDATE users SET disabled_at=NULL WHERE email='kai@example.org'");
  await find(p, email);
  stale();
  await button(p, make).click();
  await confirm(p, make).click();
  await dialog(p).getByText(/last 5 minutes/).waitFor();
  await fail(p, "/auth/login", 401, "second_step_required");
  await p.route("**/api/v1/auth/attempt", (r) => r.fulfill({ json: attempt }), { times: 1 });
  await authorize(p, pwd);
  await confirm(p, "Use a recovery code").waitFor();
  await check(p, "grant-recent-second");
  await confirm(p, "Cancel").click();
  await confirm(p, make).click();
  await authorize(p, pwd);
  await confirm(p, "Cancel").click();
}

async function moreInvitations({ p, check }) {
  const extra = "taylor@example.org";
  await p.goto(pending);
  await heading(p, "No pending invitations");
  await invite(p).click();
  await emailField(p).fill(extra);
  await p.route(endpoint, lose, { times: 1 });
  const sent = p.waitForRequest(endpoint);
  await confirm(p, create).click();
  await text(p, "The request got no answer.").waitFor();
  await dialog(p).locator("button[type=submit]:enabled").waitFor();
  assert.equal(await dialog(p).getByText(/the link they have/).count(), 0);
  await check(p, "invite-no-answer");
  const retry = p.waitForRequest(endpoint);
  await confirm(p, "Try again").click();
  await confirm(p, replace).waitFor();
  const key = (await sent).headers()["idempotency-key"];
  assert.equal(await dialog(p).getByText(/the link they have/).count(), 0);
  assert.equal((await retry).headers()["idempotency-key"], key);
  await check(p, "invite-not-replayable");
  const again = p.waitForRequest(endpoint);
  await confirm(p, replace).click();
  assert.notEqual((await again).headers()["idempotency-key"], key);
  await confirm(p, "Show").waitFor();
  await done(p);
  await menu(p, extra, revoke);
  const { data } = await api(p, base);
  await api(p, base + "/" + data[0].id, undefined, "DELETE");
  await confirm(p, revoke).click();
  await p.getByText(/No invitation was revoked/).waitFor();
  await check(p, "revoke-missing");
  const defaults = "**/api/v1/admin/organizations?*";
  for (const [bytes, label, message] of [
    [null, "invite-unlimited", /without a quota/],
    [1073741824, "invite-one-quota", /with 1 GiB and without an object quota/],
  ]) {
    await p.reload();
    await p.route(
      defaults,
      async (route) => {
        const response = await route.fetch();
        const json = await response.json();
        json.defaults.personal = { quota_bytes: bytes, quota_objects: null };
        await route.fulfill({ response, json });
      },
      { times: 1 },
    );
    await invite(p).click();
    await dialog(p).getByText(message).waitFor();
    await check(p, label);
    await confirm(p, "Cancel").click();
  }
  await p.reload();
  await fail(p, "/admin/organizations?*", 400, "invalid_request");
  await invite(p).click();
  await role(dialog(p), "link", "Organizations").waitFor();
  await check(p, "invite-defaults-unavailable");
  await confirm(p, "Cancel").click();
}

async function audit({ p, check }) {
  await p.goto("/admin/audit");
  await p.locator("main li button").first().waitFor();
  await filter(p, "All invitation events");
  const applied = p.waitForRequest("**/api/v1/admin/audit-events?*");
  await button(p, "Apply").click();
  const query = new URL((await applied).url()).searchParams;
  assert.equal(query.get("action_prefix"), "instance_invitation.");
  assert.ok(!query.has("action"));
  await text(p, "Invited person to the instance").first().waitFor();
  await text(p, "Revoked invitation to the instance").first().waitFor();
  await check(p, "audit-invitations");
  await p.reload();
  await field(p, "Account").fill(email);
  await button(p, "Find account").click();
  await role(p, "radio", "About this account").waitFor();
  await button(p, "Apply").click();
  await button(p, "Remove About " + email).waitFor();
  await text(p, "Granted instance administrator right").first().waitFor();
  await text(p, "Revoked instance administrator right").first().waitFor();
  const registration = p.locator("main li").filter({ hasText: /invited by Mira Okafor/ });
  await registration.waitFor();
  await check(p, "audit-administrators", undefined, {
    prepare: () => registration.scrollIntoViewIfNeeded(),
  });
}

async function access({ p, check }) {
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const root = "/orgs/" + org.id;
  const roles = await api(p, root + "/roles");
  const account = await api(p, root + "/service-accounts", {
    name: "ci-release",
    description: "Publish signed releases",
    role_id: roles.data.find((r) => r.key === "viewer").id,
  });
  const wait = await hold(p, "**/_app/MemberAccess-*.js");
  try {
    await p.goto("/acme/-/service-accounts/" + account.id + "/access");
    await wait.sent;
    await p.locator('[data-layout="form"]').waitFor();
    await role(p, "navigation", "Service account").waitFor();
    await p.locator("h2").filter({ hasText: "ci-release" }).waitFor();
    await check(p, "account-access-loading");
  } finally {
    wait.release();
  }
  await text(p, "Organization role").waitFor();
  await check(p, "account-access");
}

async function strain({ p, check, sender, sql }) {
  const address = "alexandra.montgomery-williams@engineering.example.org";
  await api(sender, base, { email: address });
  await p.goto(pending);
  await action(p, address).waitFor();
  await check(p, "pending-long");
  await invite(p).click();
  await emailField(p).fill(address);
  await emailField(p).blur();
  await confirm(p, "Replace invitation").waitFor();
  await check(p, "invite-duplicate-long");
  await confirm(p, "Replace invitation").click();
  await confirm(p, "Show").waitFor();
  await check(p, "link-long");
  await done(p);
  for (const label of [replace, revoke]) {
    await menu(p, address, label);
    await confirm(p, label).waitFor();
    await check(p, label === replace ? "replace-long" : "revoke-long");
    await confirm(p, "Cancel").click();
  }
  sql(`INSERT INTO instance_invitations (email, token_hash, invited_by, created_at, expires_at)
    SELECT 'reviewer' || n || '@example.org', sha256(gen_random_uuid()::text::bytea), u.id,
      now() - n * interval '1 hour', now() + interval '7 days' - n * interval '1 hour'
    FROM generate_series(1,32) n JOIN users u ON u.email = CASE WHEN n % 4 = 0 THEN 'ines@example.org' ELSE '${owner}' END`);
  await p.reload();
  await role(p, "link", "Invitations 33").waitFor();
  await check(p, "pending-scrolled", undefined, {
    prepare: async () => {
      await action(p, "reviewer32@example.org").scrollIntoViewIfNeeded();
      assert.ok(await p.locator(".table-scroll").evaluate((el) => el.scrollTop > 0));
    },
  });
}

async function variants({ p, sql, check }) {
  await p.goto(accounts);
  await p.route(
    "**/api/v1/admin/accounts?*",
    async (route) => {
      const response = await route.fetch();
      const json = await response.json();
      json.data[0].two_step = true;
      await route.fulfill({ response, json });
    },
    { times: 1 },
  );
  await find(p, email);
  await button(p, make).click();
  await confirm(p, make).waitFor();
  assert.ok(!(await dialog(p).innerText()).includes("password alone"));
  await check(p, "grant-two-step");
  await confirm(p, "Cancel").click();
  await api(p, base, { email: "casey@example.org" });
  sql(
    "UPDATE instance_invitations SET created_at=now()-interval '6 days 23 hours 58 minutes', expires_at=now()+interval '2 minutes' WHERE email='casey@example.org'",
  );
  await p.route("**/api/v1/auth/config", async (route) => {
    const response = await route.fetch();
    await route.fulfill({ response, json: { ...(await response.json()), registration: "invite_only" } });
  });
  await p.clock.install();
  await p.goto(pending);
  await text(p, "Expires soon").waitFor();
  const view = { prepare: () => action(p, "casey@example.org").scrollIntoViewIfNeeded() };
  await check(p, "pending-invite-only", undefined, view);
  await p.clock.fastForward(125000);
  await text(p, "Expired").waitFor();
  await check(p, "pending-expired", undefined, view);
}
