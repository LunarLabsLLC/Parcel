import assert from "node:assert/strict";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import {
  api,
  code,
  dialog,
  email,
  enter,
  field,
  owner,
  record,
  register,
  security,
  sheet,
  watchNotices,
} from "./fixture.mjs";
import { enableDex, hold } from "./recovery.mjs";
import { fail } from "./states.mjs";

const action = "Sign out everywhere";
const choice = (p) => role(p, "checkbox", "Sign out all other sessions");
const result = "All other sessions are signed out";
const ended = "An administrator signed you out everywhere";
const line = "When you are signed in, all other sessions are signed out.";
const stopped = "This sign-in was stopped. Start again.";
const target = "/account/appearance";
const login = "/login?next=" + encodeURIComponent(target);
const endpoint = (user) => "/admin/accounts/" + user.id + "/sessions";
const signedOut = async (p) => assert.equal((await p.request.get("/api/v1/me")).status(), 401);
const marker = (p) => p.evaluate(() => sessionStorage.getItem("parcel.end-others"));

async function credentials(p, pwd) {
  await field(p, "Email").fill(email);
  await field(p, "Password").fill(pwd);
}

export async function find(p, mail) {
  await field(p, "Email address").fill(mail);
  await button(p, "Find account").click();
  await text(p.locator("dl"), "Recovery link").waitFor();
}

async function signIn({ p, person, check, pwd, admin, user }) {
  await p.goto(login);
  await choice(p).waitFor();
  assert.ok(!(await choice(p).isChecked()));
  await check(p, "login");
  await credentials(p, pwd + "x");
  await choice(p).press("Space");
  assert.ok(await choice(p).isChecked());
  await check(p, "login-checked");
  await field(p, "Password").press("Enter");
  await text(p, "Check your email and password and try again.").waitFor();
  assert.ok(await choice(p).isChecked());
  await check(p, "login-wrong");
  assert.equal((await api(person, "/me")).user.id, user.id);
  const providers = await hold(p, "**/api/v1/me/providers");
  await field(p, "Password").fill(pwd);
  await field(p, "Password").press("Enter");
  await providers.sent;
  await button(p, "Change password").waitFor();
  assert.equal(await text(p, result).count(), 0);
  providers.release();
  await text(p, result).waitFor();
  assert.equal(new URL(p.url()).pathname, security);
  await signedOut(person);
  await check(p, "security-signed-out");
  await p.reload();
  await button(p, "Change password").waitFor();
  assert.equal(await text(p, result).count(), 0);
  await api(admin, endpoint(user), undefined, "DELETE");
  await signedOut(p);
  await watchNotices(p);
  await p.goto(login);
  await credentials(p, pwd);
  assert.ok(!(await choice(p).isChecked()));
  const receipt = p.waitForResponse("**/me/two-step/notices/seen");
  await button(p, "Sign in").click();
  await text(p, ended).waitFor();
  assert.ok((await receipt).ok());
  const state = await api(p, "/me/two-step");
  assert.equal((await p.evaluate(() => window.receipt)).through, state.sessions_ended_at);
  assert.equal(state.notice_pending, false);
  await check(p, "security-notice");
  await api(p, "/auth/logout", {});
  await p.goto(login);
  await credentials(p, pwd);
  await button(p, "Sign in").click();
  await p.waitForURL("**" + target);
  await p.goto(security);
  await text(p, ended).waitFor();
}

async function steps({ p, person, pwd, check }) {
  const app = await api(person, "/me/two-step/authenticator-app", {});
  const { recovery_codes: codes } = await api(person, "/me/two-step/authenticator-app/confirm", {
    code: code(app.key),
  });
  await p.goto(login);
  await credentials(p, pwd);
  await choice(p).press("Space");
  await button(p, "Sign in").click();
  await text(p, line).waitFor();
  await check(p, "second-checked");
  assert.ok(await marker(p));
  await p.reload();
  await text(p, line).waitFor();
  await button(p, "Cancel").click();
  await p.waitForURL("**/login");
  assert.equal(await marker(p), null);
  assert.ok(!(await choice(p).isChecked()));
  await credentials(p, pwd);
  await button(p, "Sign in").click();
  await heading(p, "Enter your code");
  assert.equal(await text(p, line).count(), 0);
  await fail(p, "/auth/attempt/code", 409, "sign_in_stopped");
  await enter(p, "123456");
  await text(p, stopped).waitFor();
  await p.getByText(/If you did not take long/).waitFor();
  assert.equal(await field(p, "Email").inputValue(), email);
  assert.equal(await field(p, "Password").inputValue(), "");
  assert.ok(!(await choice(p).isChecked()));
  await check(p, "stopped");
  await field(p, "Password").fill(pwd);
  await choice(p).press("Space");
  await button(p, "Sign in").click();
  await text(p, line).waitFor();
  await fail(p, "/auth/attempt/code", 409, "sign_in_stopped");
  await enter(p, "123456");
  await text(p, stopped).waitFor();
  assert.ok(await choice(p).isChecked());
  assert.equal(await marker(p), null);
  assert.equal(await p.getByText(/If you did not take long/).count(), 0);
  await check(p, "stopped-checked");
  await credentials(p, pwd);
  await button(p, "Sign in").click();
  await text(p, line).waitFor();
  await button(p, "Use a recovery code").click();
  await heading(p, "Enter a recovery code");
  await text(p, line).waitFor();
  assert.equal(await choice(p).count(), 0);
  await check(p, "second-recovery");
  await api(person, "/me");
  const response = p.waitForResponse("**/auth/attempt/code");
  await enter(p, codes[0]);
  assert.equal((await response).status(), 200);
  await p.waitForURL("**" + security);
  await text(p, result).waitFor();
  await signedOut(person);
  assert.equal(await marker(p), null);
  await check(p, "security-recovery");
}

async function people({ admin, adminPassword, user, person, check, expire }) {
  const path = endpoint(user);
  const confirm = () => button(dialog(admin), action);
  const start = () => button(admin, action).click();
  await admin.goto("/admin/people");
  await find(admin, owner);
  await admin.getByText(/This is your account/).waitFor();
  assert.equal(await button(admin, action).count(), 0);
  await check(admin, "people-own");
  await find(admin, email);
  await check(admin, "people-actions");
  let searches = 0;
  admin.on("request", (req) => {
    if (new URL(req.url()).pathname.endsWith("/admin/accounts")) searches++;
  });
  await start();
  await confirm().waitFor();
  await check(admin, "people-confirm-sign-out");
  expire(true);
  await confirm().click();
  await heading(admin, "Sign in again");
  assert.equal(await choice(dialog(admin)).count(), 0);
  await check(admin, "people-recent-sign-out");
  await field(dialog(admin), "Password").fill(adminPassword);
  await button(dialog(admin), "Sign in").click();
  await confirm().waitFor();
  assert.equal((await api(person, "/me")).user.id, user.id);
  const wait = await hold(admin, "**/api/v1" + path);
  const bounds = await dialog(admin).boundingBox();
  await confirm().click();
  await wait.sent;
  assert.ok(await button(dialog(admin), "Cancel").isDisabled());
  assert.ok(!(await button(dialog(admin), "Close").isVisible()));
  assert.deepEqual(await dialog(admin).boundingBox(), bounds);
  await check(admin, "people-signing-out");
  wait.release();
  await admin.getByText(/1\u00a0session ended/).waitFor();
  await admin.waitForFunction(() => document.activeElement?.id === "end-sessions");
  await signedOut(person);
  await check(admin, "people-signed-out");
  await start();
  await confirm().click();
  await admin.getByText(/was open, so none ended/).waitFor();
  assert.equal(searches, 0);
  await check(admin, "people-no-sessions");
  await admin.context().setOffline(true);
  await button(admin, action).waitFor();
  await admin.waitForFunction(() => document.getElementById("end-sessions").disabled);
  await check(admin, "people-offline-sign-out");
  await admin.context().setOffline(false);
}

async function refusals({ admin, user, check }) {
  const path = endpoint(user);
  const submit = () => button(dialog(admin), action).click();
  await admin.goto("/admin/people");
  await find(admin, email);
  await button(admin, action).click();
  await admin.route("**/api/v1" + path, (r) => r.abort(), { times: 1 });
  await submit();
  await admin.getByText(/sessions may have ended/).waitFor();
  await check(admin, "people-sign-out-no-answer");
  await admin.route(
    "**/api/v1" + path,
    (r) =>
      r.fulfill({ status: 500, json: { status: 500, request_id: "request-9384", code: "request_failed" } }),
    { times: 1 },
  );
  await button(dialog(admin), "Try again").click();
  await text(admin, "request-9384").waitFor();
  await check(admin, "people-sign-out-error");
  await fail(admin, path, 403, "self_sessions");
  await button(dialog(admin), "Try again").click();
  await admin.getByText(/This is your account/).waitFor();
  assert.equal(await button(admin, action).count(), 0);
  await find(admin, email);
  await button(admin, action).click();
  await fail(admin, path, 404, "not_found");
  await submit();
  await text(admin, "This account no longer exists.").waitFor();
  await check(admin, "people-sign-out-missing");
  await find(admin, email);
  await button(admin, action).click();
  await fail(admin, path, 403, "instance_admin_required");
  await submit();
  await heading(admin, "Permission required");
  await check(admin, "people-sign-out-denied");
}

async function expired({ person, admin, pwd, user, check }) {
  await person.goto(target);
  const securityLink = role(person, "link", "Sign-in and security");
  await securityLink.waitFor();
  await api(admin, endpoint(user), undefined, "DELETE");
  await securityLink.click();
  const panel = dialog(person);
  await text(panel, "Your session ended. Sign in to continue.").waitFor();
  assert.ok(!(await choice(panel).isChecked()));
  await check(person, "expired");
  await choice(panel).press("Space");
  await field(panel, "Password").fill(pwd);
  await check(person, "expired-checked");
  await button(panel, "Sign in").click();
  await panel.waitFor({ state: "detached" });
  const toast = person.locator(".toast");
  await toast.waitFor();
  assert.match(await toast.innerText(), /All other sessions are signed out/);
  assert.match(await toast.innerText(), /An administrator signed you out everywhere on/);
  assert.match(await toast.textContent(), /\d+\u00a0\w+\u00a0\d{4},\u00a0\d\d:\d\d\u00a0UTC/);
  await text(person, result).waitFor();
  await text(person, ended).waitFor();
  await check(person, "expired-result");
  await role(person, "link", "Appearance").click();
  await person.waitForURL("**" + target);
  await securityLink.click();
  await text(person, ended).waitFor();
  assert.equal(await text(person, result).count(), 0);
}

async function provider({ admin, dex, p, person, check, pwd }) {
  await enableDex(admin, dex);
  await p.goto(login);
  const start = button(p, "Continue with Dex");
  await start.waitFor();
  await check(p, "login-provider");
  await choice(p).press("Space");
  await check(p, "login-provider-checked");
  await start.click();
  await heading(p, "Connect Dex to Parcel");
  await text(p, line).waitFor();
  assert.equal(
    await button(p, "Sign in to my Parcel account").evaluate((b) => b.previousElementSibling.textContent),
    line,
  );
  await check(p, "connect-checked");
  await button(p, "Sign in to my Parcel account").click();
  await heading(p, "Sign in to your Parcel account");
  await text(p, line).waitFor();
  assert.equal(await choice(p).count(), 0);
  await check(p, "connect-password-checked");
  await button(p, "Cancel").click();
  await p.waitForURL("**/login");
  assert.equal(await marker(p), null);
  await start.click();
  await button(p, "Sign in to my Parcel account").click();
  await choice(p).press("Space");
  await credentials(p, pwd);
  await check(p, "connect-password-choice");
  await button(p, "Sign in and connect").click();
  await text(p, result).waitFor();
  await signedOut(person);
  await p.locator("table").getByText("Dex").first().waitFor();
  await check(p, "security-signed-out-provider");
  await person.goto(login);
  await choice(person).press("Space");
  await button(person, "Continue with Dex").click();
  await text(person, result).waitFor();
  await signedOut(p);
  assert.equal(await marker(person), null);
}

async function film(context, notice) {
  const { admin, user, pwd } = context;
  if (notice) await api(admin, endpoint(user), undefined, "DELETE");
  await record(context, notice ? "notice" : "sign-in", async (p) => {
    await p.goto(login);
    await credentials(p, pwd);
    await p.waitForTimeout(700);
    if (!notice) await choice(p).press("Space");
    await p.waitForTimeout(800);
    await button(p, "Sign in").click();
    await text(p, notice ? ended : result).waitFor();
    await p.waitForTimeout(1800);
  });
}

async function expiredSecond({ person, pwd, check }) {
  const app = await api(person, "/me/two-step/authenticator-app", {});
  const { recovery_codes: codes } = await api(person, "/me/two-step/authenticator-app/confirm", {
    code: code(app.key),
  });
  await person.goto(target);
  const link = role(person, "link", "Sign-in and security");
  await link.waitFor();
  await api(person, "/auth/logout", {});
  await link.click();
  const panel = dialog(person);
  await field(panel, "Password").fill(pwd);
  await button(panel, "Sign in").click();
  await button(panel, "Use a recovery code").waitFor();
  await fail(person, "/auth/attempt/code", 409, "sign_in_stopped");
  await enter(panel, "123456");
  await text(panel, stopped).waitFor();
  await panel.getByText(/If you did not take long/).waitFor();
  assert.ok(!(await choice(panel).isChecked()));
  await check(person, "expired-second-stopped-unchecked");
  await choice(panel).press("Space");
  await field(panel, "Password").fill(pwd);
  await button(panel, "Sign in").click();
  await text(panel, line).waitFor();
  await check(person, "expired-second");
  await fail(person, "/auth/attempt/code", 409, "sign_in_stopped");
  await enter(panel, "123456");
  await text(panel, stopped).waitFor();
  assert.ok(await choice(panel).isChecked());
  assert.equal(await field(panel, "Password").inputValue(), "");
  await check(person, "expired-second-stopped");
  await field(panel, "Password").fill(pwd);
  await button(panel, "Sign in").click();
  await button(panel, "Use a recovery code").click();
  await enter(panel, codes[0]);
  await person.locator(".toast").filter({ hasText: result }).waitFor();
  await text(person, result).waitFor();
  await check(person, "expired-recovered");
  assert.equal(new URL(person.url()).pathname, security);
}

async function passkey({ p, person, pwd, check }) {
  const { virtualKey } = await import("./passkeys.mjs");
  await person.goto(security);
  const session = await virtualKey(person);
  await button(person, "Add passkey").click();
  const codes = await sheet(person, async () => {}, "codes-passkey");
  await heading(person, "Name this passkey");
  await field(dialog(person), "Name").fill("Work laptop");
  await button(dialog(person), "Save name").click();
  await text(person, "Work laptop").waitFor();
  await p.goto(login);
  await credentials(p, pwd);
  await button(p, "Sign in").click();
  await button(p, "Use a recovery code").click();
  await enter(p, codes[0]);
  await text(p, "Work laptop").waitFor();
  await api(person, "/auth/logout", {});
  await person.goto(login);
  await credentials(person, pwd);
  await choice(person).press("Space");
  await button(person, "Sign in").click();
  await heading(person, "Use your passkey");
  await text(person, line).waitFor();
  await check(person, "second-passkey", session);
  await button(person, "Cancel").click();
  await person.waitForURL("**/login");
  await choice(person).press("Space");
  await button(person, "Sign in with a passkey").click();
  await text(person, result).waitFor();
  await signedOut(p);
  await check(person, "security-signed-out-passkey", session);
}

async function combined({ person, check }) {
  const state = await api(person, "/me/two-step");
  const reset = "2026-12-29T09:15:00.100001Z";
  const wrong = "2026-12-29T09:15:00.100002Z";
  const latest = "2026-12-29T09:15:00.100003Z";
  await watchNotices(person);
  await person.route("**/api/v1/me/two-step", (r) =>
    r.fulfill({
      json: {
        ...state,
        reset_by: "administrator",
        reset_at: reset,
        wrong_codes: { at: wrong, user_agent: "", ip: null },
        sessions_ended_at: latest,
        notice_pending: true,
      },
    }),
  );
  await person.route("**/api/v1/me/two-step/notices/seen", (r) => r.fulfill({ status: 204 }));
  const receipt = person.waitForResponse("**/me/two-step/notices/seen");
  await person.goto(security);
  await receipt;
  assert.equal((await person.evaluate(() => window.receipt)).through, latest);
  const messages = await person.locator('[role="status"] strong').allTextContents();
  assert.deepEqual(messages.slice(0, 3), [
    "An administrator reset your two-step sign-in",
    "Someone entered wrong codes for your account",
    ended,
  ]);
  await check(person, "security-notices");
}

async function pending({ p, pwd, admin, user, check }) {
  await p.goto("/register");
  await field(p, "Name").waitFor();
  assert.equal(await choice(p).count(), 0);
  await p.goto("/login/continue");
  await text(p, stopped).waitFor();
  assert.ok(!(await choice(p).isChecked()));
  await check(p, "stopped-empty");
  await api(admin, endpoint(user), undefined, "DELETE");
  await p.goto(login);
  await credentials(p, pwd);
  await choice(p).press("Space");
  await p.context().setOffline(true);
  await p.getByRole("button", { name: "Sign in", exact: true, disabled: true }).waitFor();
  for (const colorScheme of ["dark", "light"]) {
    await p.emulateMedia({ colorScheme });
    await p.waitForFunction((theme) => document.documentElement.dataset.theme === theme, colorScheme);
    await role(p, "img", "Parcel").evaluate((img) => img.decode());
  }
  await check(p, "login-offline");
  await p.context().setOffline(false);
  const wait = await hold(p, "**/api/v1/auth/login");
  await button(p, "Sign in").click();
  await wait.sent;
  assert.ok(await choice(p).isEnabled());
  const passkey = button(p, "Sign in with a passkey");
  if (await passkey.count()) assert.ok(await passkey.isDisabled());
  await check(p, "login-pending");
  await choice(p).press("Space");
  assert.ok(await choice(p).isChecked());
  wait.release();
  await text(p, result).waitFor();
  await text(p, ended).waitFor();
  await check(p, "security-result-and-notice");
}

async function disabled({ admin, p, pwd, person, sql, check }) {
  await p.goto(login);
  await api(p, "/auth/login", { email, password: pwd });
  await admin.goto("/admin/people");
  await find(admin, email);
  await button(admin, action).click();
  await button(dialog(admin), action).click();
  await admin.getByText(/2\u00a0sessions ended/).waitFor();
  await signedOut(p);
  await signedOut(person);
  await check(admin, "people-signed-out-many");
  sql("UPDATE users SET disabled_at=now() WHERE email='jon@example.org'");
  await find(admin, email);
  await button(admin, "Create recovery link").waitFor();
  assert.ok(await button(admin, "Create recovery link").isDisabled());
  assert.ok(await button(admin, action).isEnabled());
  await check(admin, "people-disabled-sign-out");
  await button(admin, action).click();
  await button(dialog(admin), action).click();
  await admin.getByText(/was open, so none ended/).waitFor();
}

async function passwordless({ p, admin, dex, check }) {
  await enableDex(admin, dex);
  const start = button(p, "Continue with Dex");
  await p.goto("/login");
  await choice(p).press("Space");
  await start.click();
  await button(p, "Create a new account").click();
  await field(p, "Name").fill("Kilgore Trout");
  assert.equal(await choice(p).count(), 0);
  assert.equal(await text(p, line).count(), 0);
  await button(p, "Create account").click();
  await heading(p, "Welcome to Parcel");
  assert.equal(await marker(p), null);
  await button(p, "Set up your first project").click();
  await field(p, "Project name").fill("Research");
  await button(p, "Create project").click();
  await text(p, "No buckets").waitFor();
  const workspace = p.url();
  const { user } = await api(p, "/me");
  await api(admin, endpoint(user), undefined, "DELETE");
  await role(p, "link", "Activity").click();
  await choice(dialog(p)).waitFor();
  await check(p, "expired-provider");
  await start.click();
  await p.waitForURL("**/research/activity");
  await p.locator(".toast").filter({ hasText: ended }).waitFor();
  await check(p, "expired-notice");
  assert.ok((await api(p, "/me/two-step")).notice_pending);
  await p.goto(workspace);
  await text(p, "No buckets").waitFor();
  await api(p, "/auth/logout", {});
  await role(p, "link", "Activity").click();
  await choice(dialog(p)).press("Space");
  await start.click();
  await p.waitForURL("**/research/activity");
  await p.locator(".toast").filter({ hasText: result }).waitFor();
  await check(p, "expired-provider-result");
  await button(p, "Account").click();
  await role(p, "menuitem", "Sign-in and security").click();
  await text(p, result).waitFor();
  await text(p, ended).waitFor();
  await check(p, "expired-provider-security");
  await api(p, "/auth/logout", {});
  await p.goto(login);
  await choice(p).press("Space");
  await start.click();
  await text(p, result).waitFor();
  await text(p, ended).waitFor();
  assert.equal(await p.getByText(/Then change your password/).count(), 0);
  await check(p, "security-no-password");
}

export async function run(context) {
  const { page, setup } = context;
  const admin = await page();
  const { pwd: adminPassword } = await register(admin, setup);
  const person = await page();
  const { pwd, user } = await register(person, undefined, email);
  const cases = {
    signIn,
    steps,
    people,
    refusals,
    expired,
    provider,
    expiredSecond,
    passkey,
    combined,
    pending,
    disabled,
    passwordless,
  };
  const group = process.env.PARCEL_SESSION_CASE ?? "signIn";
  if (group === "film" || group === "notice")
    return film({ ...context, admin, pwd, user }, group === "notice");
  assert.ok(Object.hasOwn(cases, group));
  await cases[group]({ ...context, admin, adminPassword, person, pwd, user, p: await page() });
}
