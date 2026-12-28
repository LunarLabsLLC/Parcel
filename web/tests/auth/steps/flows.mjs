import assert from "node:assert/strict";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { fail } from "./states.mjs";
import {
  security,
  dialog,
  owner,
  api,
  register,
  code,
  wrongCode,
  sheet,
  signIn,
  enter,
  setupApp,
  otherSessions,
} from "./fixture.mjs";

export async function run({ page, setup, check, expire }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  await p.goto("/account/appearance");
  await role(p, "link", "Sign-in and security").click();
  await p.waitForURL("**" + security);
  await button(p, "Set up an authenticator app").waitFor();
  await check(p, "security-off");
  const { key, codes } = await setupApp(p, check);
  await p.getByText(/Two-step sign-in is on/).waitFor();
  await check(p, "security-on");
  const login = await page(true);
  await signIn(login, owner, pwd);
  await check(login, "second-app");
  await button(login, "I cannot use any of these").click();
  await heading(login, "Ask the operator");
  await text(login, "Back").waitFor();
  await check(login, "second-help");
  await button(login, "Back").click();
  await enter(login, wrongCode(key).replace(/(.{3})/, "$1 "));
  await login.getByText(/Codes change every/).waitFor();
  await check(login, "second-wrong");
  await button(login, "Use a recovery code").click();
  await heading(login, "Enter a recovery code");
  await check(login, "second-recovery");
  await enter(login, "1111-1111-1111-1111");
  await login.getByText(/or was used before/).waitFor();
  await check(login, "second-recovery-wrong");
  if (process.env.PARCEL_STAGE_SIZE) return;
  await login.setViewportSize({ width: 390, height: 844 });
  await login.waitForFunction(() => !document.documentElement.style.getPropertyValue("--sign-in-offset"));
  await login.setViewportSize({ width: 1440, height: 960 });
  await enter(login, codes[0].replaceAll("-", ""));
  await login.getByText(/You signed in with a recovery code/).waitFor();
  await check(login, "security-recovery");
  const codeLogin = await page();
  await signIn(codeLogin, owner, pwd);
  await enter(codeLogin, code(key, 1));
  await heading(codeLogin, "Sign-in and security");
  await button(p, "Create new codes").click();
  await heading(p, "Create new recovery codes?");
  await check(p, "codes-renew");
  await button(dialog(p), "Create new codes").click();
  await sheet(p, check, "codes-regenerated");
  await button(p, "Actions for authenticator app").click();
  await check(p, "app-menu");
  await role(p, "menuitem", "Replace").click();
  await heading(p, "Replace your authenticator app");
  const replacement = (await dialog(p).locator("code").first().innerText()).replaceAll(" ", "");
  await check(p, "replace-app");
  await enter(p, code(replacement));
  await p.getByText(/Authenticator app replaced/).waitFor();
  await check(p, "app-replaced");
  await button(p, "Actions for authenticator app").click();
  await role(p, "menuitem", "Remove").click();
  await heading(p, "Remove authenticator app?");
  await check(p, "app-remove-last");
  await button(dialog(p), "Remove").click();
  await text(p, "Two-step sign-in is off.").waitFor();
  await text(p, "Other sessions may still be signed in.").waitFor();
  await text(p, "If you did not add this authenticator app yourself, sign them out.").waitFor();
  await text(p, "Then change your password.").waitFor();
  await check(p, "app-removed");
  const signOut = button(p, "Sign out all other sessions");
  const path = "/me/sessions";
  await otherSessions(page, pwd, 4 - (await api(p, path)).data.length);
  assert.equal((await api(p, path)).data.length, 4);
  expire(true);
  await fail(p, path, 503, "service_unavailable");
  await signOut.click();
  await text(p, "The other sessions were not signed out. Try again.").waitFor();
  await check(p, "sessions-failed");
  const gate = Promise.withResolvers();
  let requests = 0;
  await p.route("**/api/v1" + path, async (route) => {
    assert.equal(route.request().method(), "DELETE");
    requests++;
    await gate.promise;
    await route.continue();
  });
  const width = (await signOut.boundingBox()).width;
  await signOut.click();
  const pending = p.locator("button[data-pending]");
  await pending.locator('[role="status"]').waitFor();
  assert.equal((await pending.boundingBox()).width, width);
  await check(p, "sessions-pending");
  gate.resolve();
  await text(p, "3 other sessions were signed out.").waitFor();
  await text(p, "If you did not add this authenticator app yourself, change your password.").waitFor();
  assert.equal(requests, 1);
  assert.equal(await signOut.count(), 0);
  const active = (await api(p, path)).data;
  assert.equal(active.length, 1);
  assert.ok(active[0].current);
  await check(p, "sessions-three");
}
