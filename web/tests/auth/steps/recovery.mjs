import { randomUUID } from "node:crypto";
import assert from "node:assert/strict";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { api, dialog, email, field, owner, record, register, security } from "./fixture.mjs";

const create = "Create recovery link";
const replace = "Replace recovery link";
const revoke = "Revoke link";
const reset = "Reset two-step sign-in";
const checkPath = "**/api/v1/auth/recovery-links/check";
const usePath = "**/api/v1/auth/recovery-links/use";
const makePath = "**/api/v1/admin/accounts/*/recovery-link";
const problem = "This recovery link does not work";
const ready = "Set a new password";
const recovered = "Someone used a recovery link";
const logo = (p) => role(p, "img", "Parcel").elementHandle();
const newPassword = (p) => field(p, "New password");
const confirm = (p, name) => button(dialog(p), name);
const byName = (p, name) => p.getByText(name).first().waitFor();
const find = async (p, mail = email) => {
  await field(p, "Email address").fill(mail);
  await button(p, "Find account").click();
  await p.locator("dl").getByText("Recovery link", { exact: true }).waitFor();
};

export async function hold(p, url) {
  const pending = Promise.withResolvers();
  const sent = p.waitForRequest(url);
  await p.route(
    url,
    async (route) => {
      await pending.promise;
      await route.continue();
    },
    { times: 1 },
  );
  return { release: pending.resolve, sent };
}

export async function lose(route) {
  const response = await route.fetch();
  assert.ok(response.ok());
  await response.dispose();
  await route.abort();
}

async function forgot(person, check) {
  await person.goto("/login");
  await role(person, "link", "Forgot?").waitFor();
  const mark = await logo(person);
  const top = (await mark.boundingBox()).y;
  await check(person, "sign-in-forgot");
  await role(person, "link", "Forgot?").click();
  await heading(person, "Ask the operator");
  assert.equal((await mark.boundingBox()).y, top);
  await check(person, "ask-operator");
  await role(person, "link", "Back to sign-in").click();
  await heading(person, "Sign in to Parcel");
  assert.equal((await mark.boundingBox()).y, top);
}

async function film(context, group) {
  const { issue } = context;
  const take = Number(process.env.PARCEL_RECOVERY_TAKE ?? 1);
  const slow = group === "set-password" && take >= 9;
  const suffix = group === "set-password" ? "-" + take + (slow ? "-4x" : "") : "";
  const play = async (person) => {
    if (slow) {
      const session = await person.context().newCDPSession(person);
      await session.send("Emulation.setCPUThrottlingRate", { rate: 4 });
    }
    await person.waitForTimeout(300);
    if (group === "forgot-and-back") {
      await forgot(person, () => person.waitForTimeout(1000));
    } else {
      await person.goto(await issue());
      await newPassword(person).fill(randomUUID());
      await person.waitForTimeout(800);
      const pending = await hold(person, usePath);
      await button(person, "Set password").click();
      await pending.sent;
      await person.waitForTimeout(500);
      pending.release();
      await field(person, "Email").waitFor();
      await byName(person, "Sign in with it.");
    }
    await person.waitForTimeout(1000);
  };
  await record(context, group, play, suffix);
}

async function stage({ p, person, check, issue }) {
  await forgot(person, check);
  const url = await issue();
  const wait = await hold(person, checkPath);
  await person.goto(url, { waitUntil: "commit" });
  await wait.sent;
  assert.equal(new URL(person.url()).hash, "");
  assert.equal(await newPassword(person).count(), 0);
  await person.locator("h1:not(:has(.sr))").filter({ hasText: "Checking your link" }).waitFor();
  await check(person, "checking");
  wait.release();
  await heading(person, ready);
  await person.waitForFunction(() => document.activeElement?.name === "new_password");
  await check(person, "set-password");
  const input = newPassword(person);
  const set = button(person, "Set password");
  await input.fill("short");
  await input.press("Tab");
  await byName(person, "This password is too short.");
  await check(person, "too-short");
  await input.fill("x".repeat(257));
  await set.click();
  await byName(person, "This password is too long.");
  await check(person, "too-long");
  const password = randomUUID();
  await input.fill(password);
  await person.context().setOffline(true);
  await text(person, "Connection lost.").waitFor();
  assert.ok(await set.isDisabled());
  await check(person, "offline");
  await person.context().setOffline(false);
  assert.ok((await input.inputValue()) === password);
  const pending = await hold(person, usePath);
  const mark = await logo(person);
  const buttonTop = (await set.boundingBox()).y;
  const seam = person.locator("form [data-variant=stage] svg").first();
  const seamLeft = (await seam.boundingBox()).x;
  await input.press("Enter");
  await pending.sent;
  assert.ok(await input.evaluate((el) => el.readOnly));
  assert.equal((await person.locator("form [data-variant=stage]").boundingBox()).y, buttonTop);
  assert.equal((await seam.boundingBox()).x, seamLeft);
  await check(person, "setting-password");
  const session = await hold(person, "**/api/v1/me");
  pending.release();
  await session.sent;
  await heading(person, ready);
  await text(person, "Setting password").waitFor();
  assert.ok(await input.evaluate((el) => el.readOnly));
  session.release();
  await heading(person, "Sign in to Parcel");
  await byName(person, "Sign in with it.");
  assert.ok(await mark.evaluate((el) => el.isConnected));
  await person.waitForFunction(() => document.activeElement?.name === "email");
  await check(person, "new-password-set");
  await field(person, "Email").fill(email);
  await field(person, "Password").fill(password);
  await button(person, "Sign in").click();
  await text(person, recovered).waitFor();
  await byName(person, "check any connected sign-in providers");
  await byName(person, "ask the operator of " + new URL(url).host + " for a recovery link.");
  assert.equal((await api(person, "/me/two-step")).reset_by, "recovery_link");
  assert.equal((await api(person, "/me")).user.password_from_recovery_link, false);
  assert.equal(await person.getByText(/passkeys and recovery codes were removed/).count(), 0);
  assert.equal(new URL(person.url()).pathname, security);
  await check(person, "security-reset-after-link");
  await button(person, "Change password").click();
  await field(person, "Current password").waitFor();
  await check(person, "security-current-password");
  await person.goto(url);
  await heading(person, problem);
  await check(person, "used-link");
  await person.reload();
  await heading(person, "Ask the operator");
  await p.goto("/admin/people");
  await find(p);
  await text(p, "None").waitFor();
}

async function manage({ p, person, check, pwd, route, expire, focus, captures }) {
  await p.goto("/admin/organizations");
  await role(p, "link", "People").click();
  await find(p, owner);
  await byName(p, /This is your account/);
  assert.equal(await button(p, create).count(), 0);
  await check(p, "people-self");
  await find(p);
  await check(p, "people-none");
  await focus("people-focus-create", button(p, create));
  await focus("people-focus-limit", button(p, "Change organization limit"));
  await button(p, create).click();
  await check(p, "create-link");
  expire(true);
  await confirm(p, create).click();
  await heading(p, "Sign in again");
  await check(p, "people-recent");
  await field(dialog(p), "Password").fill(pwd);
  await confirm(p, "Sign in").click();
  await confirm(p, create).waitFor();
  const wait = await hold(p, makePath);
  const width = (await confirm(p, create).boundingBox()).width;
  await confirm(p, create).click();
  await wait.sent;
  assert.equal((await dialog(p).locator("button[data-pending]").boundingBox()).width, width);
  await check(p, "creating-link");
  wait.release();
  await confirm(p, "Show").waitFor();
  assert.ok(await confirm(p, "Done").isDisabled());
  await p.keyboard.press("Escape");
  const sheet = dialog(p);
  assert.equal(await sheet.getAttribute("aria-describedby"), "link-description");
  assert.equal(await sheet.locator("output").getAttribute("aria-labelledby"), "link-label");
  assert.equal(await sheet.locator("output").getByText("Hidden").count(), 1);
  assert.ok((await sheet.innerText()).includes("Instance administration"));
  assert.equal(await confirm(p, "Show").getAttribute("aria-pressed"), "false");
  await check(p, "link-hidden");
  await focus("link-focus-show", confirm(p, "Show"));
  await focus("link-focus-copy", confirm(p, "Copy recovery link"), true);
  await focus("link-focus-acknowledge", dialog(p).getByRole("checkbox"));
  await confirm(p, "Show").click();
  assert.equal(await confirm(p, "Hide").getAttribute("aria-pressed"), "true");
  const link = await dialog(p).locator("output").textContent();
  assert.ok(link.startsWith(process.env.PARCEL_TEST_URL + "/recover#"));
  await api(p, route, undefined, "DELETE");
  const revoked = await p.request.post("/api/v1/auth/recovery-links/check", {
    data: { token: new URL(link).hash.slice(1) },
    headers: { Origin: new URL(link).origin },
  });
  assert.equal(revoked.status(), 404);
  assert.equal((await revoked.json()).code, "recovery_link_invalid");
  await check(p, "link-shown");
  await confirm(p, "Hide").click();
  const copy = async () => {
    const copied = text(dialog(p), "Copied");
    await copied.waitFor({ state: "hidden" });
    await confirm(p, "Copy recovery link").click();
    await copied.waitFor();
  };
  if (captures) await captures.capture(p, "link-copied", copy);
  else await copy();
  await p.context().setOffline(true);
  await p.waitForFunction(() => !navigator.onLine);
  await check(p, "sheet-offline");
  await p.context().setOffline(false);
  await api(p, "/auth/logout", {});
  await p.evaluate(() => window.dispatchEvent(new Event("focus")));
  await byName(p, "Your session ended.");
  await check(p, "sheet-session-ended");
  await field(dialog(p), "Password").fill(pwd);
  await confirm(p, "Sign in").click();
  await confirm(p, "Show").click();
  assert.ok((await dialog(p).locator("output").textContent()) === link);
  await confirm(p, "Hide").click();
  await p.evaluate(() => history.back());
  await heading(p, "Leave without copying this link?");
  await check(p, "link-leave");
  await confirm(p, "Cancel").click();
  await dialog(p).getByRole("checkbox").press("Space");
  await confirm(p, "Done").click();
  await button(p, replace).waitFor();
  await p.waitForFunction(() => document.activeElement?.id === "make-link");
  await check(p, "people-waiting");
  const revokeButton = button(p, "Revoke the recovery link for " + email);
  await focus("people-focus-replace", button(p, replace));
  await focus("people-focus-revoke", revokeButton);
  await focus("people-expiry-tooltip", p.locator("dl time[tabindex]"), true);
  await button(p, replace).click();
  await check(p, "replace-link");
  await confirm(p, replace).click();
  await dialog(p).getByRole("checkbox").press("Space");
  await confirm(p, "Done").click();
  await revokeButton.click();
  await check(p, "revoke-link");
  await confirm(p, revoke).click();
  await byName(p, "It no longer works.");
  await p.waitForFunction(() => document.activeElement?.id === "make-link");
  await check(p, "revoked");
  await api(p, route, undefined, "POST");
  await find(p);
  await api(p, route, undefined, "DELETE");
  await revokeButton.click();
  await confirm(p, revoke).click();
  await byName(p, "No link was revoked.");
  await check(p, "revoke-missing");
  await person.goto("/admin/people");
  await heading(person, "Permission required");
  await check(person, "people-denied");
}

async function refusals({ p, sql, check, focus }) {
  const change = (set) => sql("UPDATE users SET " + set + " WHERE email='jon@example.org'");
  await p.goto("/admin/people");
  await find(p);
  change("disabled_at=now()");
  await button(p, create).click();
  await confirm(p, create).click();
  await byName(dialog(p), "Nothing was changed.");
  await check(p, "disabled-refused");
  await confirm(p, "Cancel").click();
  assert.ok(await button(p, create).isDisabled());
  await check(p, "disabled");
  change("disabled_at=NULL, password_hash=NULL, password_changed_at=NULL");
  sql(`INSERT INTO passkeys (user_id, host, credential_id, public_key, flags, sign_count, transports, name)
    SELECT id, 'localhost', 'device', 'public', 0, 0, '{}', 'Office' FROM users WHERE email='jon@example.org'`);
  await find(p);
  await check(p, "people-with-passkey");
  await focus("people-focus-reset", button(p, reset));
  await button(p, reset).click();
  await confirm(p, reset).click();
  await confirm(p, create).waitFor();
  await check(p, "passkey-only");
  await confirm(p, create).click();
  await confirm(p, create).waitFor();
  sql(`WITH provider AS (
    INSERT INTO identity_providers (id,kind,name,issuer,client_id,sealed_client_secret,enabled)
    VALUES (gen_random_uuid(),'oidc','Office','https://id.example.org','parcel','unused',true) RETURNING id
  )
  INSERT INTO user_identities (user_id,provider_id,subject,email)
    SELECT users.id, provider.id, 'jon', users.email FROM provider, users WHERE users.email='jon@example.org'`);
  await confirm(p, create).click();
  await confirm(p, reset).waitFor();
  await check(p, "provider-only");
  await confirm(p, reset).click();
  await confirm(p, reset).waitFor();
  await confirm(p, "Cancel").click();
  sql("INSERT INTO users (email, name) VALUES ('gone@example.org', 'Lee North')");
  await find(p, "gone@example.org");
  await button(p, create).click();
  sql("DELETE FROM users WHERE email='gone@example.org'");
  await confirm(p, create).click();
  await text(p, "This account no longer exists.").waitFor();
  await check(p, "person-gone");
}

async function lostReplies({ p, person, issue, route, check }) {
  await p.goto("/admin/people");
  await find(p);
  const keys = [];
  p.on("request", (r) => {
    if (r.url().endsWith("/recovery-link") && r.method() === "POST")
      keys.push(r.headers()["idempotency-key"]);
  });
  await button(p, create).click();
  await p.route(makePath, lose, { times: 1 });
  await confirm(p, create).click();
  await byName(dialog(p), "The request got no answer.");
  await dialog(p).getByRole("button", { name: "Try again", disabled: false }).waitFor();
  await check(p, "create-unanswered");
  await confirm(p, "Try again").click();
  await byName(dialog(p), "A recovery link was created");
  assert.ok(keys[0] && keys[0] === keys[1]);
  await check(p, "create-already-issued");
  await confirm(p, replace).click();
  await confirm(p, "Show").waitFor();
  assert.notEqual(keys[1], keys[2]);
  await dialog(p).getByRole("checkbox").press("Space");
  await confirm(p, "Done").click();
  const link = await issue();
  await person.route(checkPath, (r) => r.abort(), { times: 1 });
  await person.goto(link);
  await heading(person, "Cannot reach the server");
  await person.getByRole("button", { name: "Try again", disabled: false }).waitFor();
  await check(person, "cannot-reach");
  await button(person, "Try again").click();
  await heading(person, ready);
  await api(p, route, undefined, "DELETE");
  await newPassword(person).fill(randomUUID());
  await button(person, "Set password").click();
  await heading(person, problem);
  await check(person, "stopped-before-use");
  await person.goto(await issue());
  await newPassword(person).fill(randomUUID());
  await person.route(usePath, lose, { times: 1 });
  await button(person, "Set password").click();
  await byName(person, "Your password may be set already.");
  await person.getByRole("button", { name: "Set password", disabled: false }).waitFor();
  await check(person, "use-unanswered");
  await button(person, "Set password").click();
  await byName(person, "Your first try may have set the password.");
  await check(person, "used-after-lost-answer");
}

async function otherSession({ p, person, issue, check }) {
  await p.goto(await issue());
  await newPassword(p).fill(randomUUID());
  await button(p, "Set password").click();
  await byName(p, "This browser is signed in as");
  await check(p, "another-account");
  await role(p, "link", "Stay signed in").click();
  await p.waitForURL((url) => url.pathname !== "/recover");
  await p.goto(await issue());
  await newPassword(p).fill(randomUUID());
  await button(p, "Set password").click();
  await button(p, "Sign out").click();
  await heading(p, "Sign in to Parcel");
  assert.equal((await person.request.get("/api/v1/me")).status(), 401);
  assert.equal((await p.request.get("/api/v1/me")).status(), 401);
}

async function limited({ p, person, issue, check }) {
  const url = await issue();
  await person.goto(url);
  await heading(person, ready);
  const data = { token: new URL(url).hash.slice(1) };
  const reachLimit = async () => {
    for (let i = 0; i < 15; i++) {
      const res = await p.request.post("/api/v1/auth/recovery-links/check", {
        data,
        headers: { Origin: new URL(url).origin },
      });
      if (res.status() === 429) return;
      assert.equal(res.status(), 204);
    }
    assert.fail("Expected the sign-in limit");
  };
  await reachLimit();
  await newPassword(person).fill(randomUUID());
  await button(person, "Set password").click();
  await byName(person, "Too many attempts.");
  await check(person, "use-limited");
  await reachLimit();
  await person.goto(url);
  await heading(person, "Checking your link");
  await byName(person, "Too many attempts.");
  await check(person, "check-limited");
  await p.goto("/admin/people");
  await find(p);
  await button(p, replace).click();
  await reachLimit();
  await confirm(p, replace).click();
  await byName(p, "Too many attempts.");
  await check(p, "create-limited");
}

export async function enableDex(p, dex) {
  const { new_provider: provider } = await api(p, "/admin/authentication");
  await dex.configure(provider.redirect_url);
  const providers = "/admin/authentication/providers";
  await api(p, providers, {
    id: provider.id,
    name: "Dex",
    kind: "oidc",
    issuer: dex.issuer,
    client_id: dex.id,
    client_secret: dex.secret,
  });
  const path = providers + "/" + provider.id;
  await api(p, path, { enabled: true }, "PATCH");
  return path;
}

async function inactive({ p, person, page, pwd, issue, dex }) {
  const inactiveLink = async (link, mail) => {
    const checked = person.waitForResponse(checkPath);
    await person.goto(link);
    const response = await checked;
    assert.equal(response.status(), 404);
    assert.equal((await response.json()).code, "recovery_link_invalid");
    await heading(person, problem);
    assert.equal(await newPassword(person).count(), 0);
    await p.goto("/admin/people");
    const search = p.waitForResponse("**/api/v1/admin/accounts?*");
    await find(p, mail);
    const { data } = await (await search).json();
    assert.equal(data[0].recovery_link_expires_at, null);
    await p
      .locator("dt:has-text('Recovery link') + dd")
      .filter({ hasText: /^None$/ })
      .waitFor();
    await button(p, create).waitFor();
    assert.equal(await button(p, replace).count(), 0);
  };
  const link = await issue();
  await api(p, "/me/password", { current_password: pwd, new_password: randomUUID() });
  await inactiveLink(link, email);
  const path = await enableDex(p, dex);
  const visitor = await page();
  await visitor.goto("/login");
  await button(visitor, "Continue with Dex").click();
  await button(visitor, "Create a new account").click();
  await field(visitor, "Name").fill("Kilgore Trout");
  await button(visitor, "Create account").click();
  await heading(visitor, "Welcome to Parcel");
  const { user } = await api(visitor, "/me");
  assert.equal(user.password_changed_at, null);
  await api(p, path, { enabled: false }, "PATCH");
  const second = await issue(user.id);
  await api(p, path, { enabled: true }, "PATCH");
  await inactiveLink(second, user.email);
}

async function provider({ p, person, page, check, issue, dex }) {
  await enableDex(p, dex);
  await person.goto(security);
  await button(person, "Connect").click();
  await text(person, "Connected Dex.").waitFor();
  const guest = await page();
  await guest.goto(await issue());
  await newPassword(guest).fill(randomUUID());
  await button(guest, "Set password").click();
  await byName(guest, "Sign in with it.");
  await button(guest, "Continue with Dex").click();
  await text(guest, recovered).waitFor();
  await byName(guest, "signed you out everywhere");
  await byName(guest, "without knowing the current one");
  await check(guest, "security-recovered-provider");
  assert.equal((await api(guest, "/me")).user.password_from_recovery_link, true);
  await button(guest, "Change password").click();
  await newPassword(guest).waitFor();
  assert.equal(await field(guest, "Current password").count(), 0);
  await check(guest, "security-replace-password");
  await newPassword(guest).fill(randomUUID());
  await confirm(guest, "Change password").click();
  await text(guest, "Password changed.").waitFor();
  assert.equal((await api(guest, "/me")).user.password_from_recovery_link, false);
  await button(guest, "Change password").click();
  await field(guest, "Current password").waitFor();
}

export async function run(context) {
  const { page, setup, captures } = context;
  const group = process.env.PARCEL_RECOVERY_CASE ?? "stage";
  const cases = { stage, manage, refusals, lostReplies, otherSession, limited, provider, inactive };
  const p = await page();
  const { pwd } = await register(p, setup);
  const person = await page();
  const { user } = await register(person, undefined, group === "provider" ? "kilgore@kilgore.trout" : email);
  const route = (id) => "/admin/accounts/" + id + "/recovery-link";
  const issue = async (id = user.id) => (await api(p, route(id), undefined, "POST")).url;
  if (group === "set-password" || group === "forgot-and-back") return film({ page, issue, captures }, group);
  assert.ok(Object.hasOwn(cases, group));
  const focus = async (name, control, tooltip = false) => {
    if (!captures) return;
    await captures.capture(p, name, async () => {
      await control.press("Shift+Tab");
      await p.keyboard.press("Tab");
      assert.ok(await control.evaluate((el) => el === document.activeElement));
      if (tooltip) await p.getByRole("tooltip").waitFor();
    });
  };
  await cases[group]({ ...context, p, person, issue, route: route(user.id), pwd, focus });
}
