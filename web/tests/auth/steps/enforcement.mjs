import assert from "node:assert/strict";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import {
  security,
  dialog,
  field,
  owner,
  email,
  api,
  register,
  code,
  setupApp,
  watchNotices,
} from "./fixture.mjs";

export async function run({ page, setup, check }) {
  const p = await page();
  await register(p, setup);
  const other = await page();
  const jon = await register(other, undefined, email);
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const base = "/orgs/" + org.id;
  const roleId = (await api(p, base + "/roles")).data.find((r) => r.key === "developer").id;
  const invite = await api(p, base + "/invitations", { email, role_id: roleId });
  await api(other, "/auth/invitations/accept", { token: invite.token });
  await p.goto("/acme/-/security");
  await text(p, "Set up two-step sign-in for your own account first.").waitFor();
  await check(p, "org-own-off");
  await p.goto(security);
  const start = await api(p, "/me/two-step/authenticator-app", {});
  await api(p, "/me/two-step/authenticator-app/confirm", { code: code(start.key) });
  const account = await p.context().newPage();
  await account.goto(security);
  await button(account, "Actions for authenticator app").click();
  await role(account, "menuitem", "Remove").click();
  await heading(account, "Remove authenticator app?");
  await p.bringToFront();
  await p.goto("/acme/-/security");
  const require = button(p, "Require two-step sign-in");
  await require.waitFor();
  await check(p, "org-optional");
  await require.click();
  await button(dialog(p), "Require two-step sign-in").waitFor();
  await check(p, "org-review");
  await button(dialog(p), "Require two-step sign-in").click();
  await text(p, "Acme now requires two-step sign-in.").waitFor();
  await check(p, "org-required");
  await account.bringToFront();
  const refusal = account.waitForResponse((r) => r.request().method() === "DELETE" && r.status() === 409);
  await button(dialog(account), "Remove").click();
  assert.equal((await (await refusal).json()).code, "two_step_required_by_organization");
  await dialog(account)
    .getByText(/You cannot turn two-step sign-in off.*Acme/)
    .waitFor();
  await check(account, "app-remove-required");
  await account.close();
  await p.goto("/acme/-/members");
  await text(p, "Shut out").waitFor();
  await check(p, "members");
  await text(p, "Without two-step sign-in").click();
  await text(p, "Shut out").waitFor();
  await p.locator("tbody tr").nth(1).waitFor({ state: "hidden" });
  await text(p, "Shut out").waitFor();
  assert.equal(await p.locator("tbody tr").count(), 1);
  await check(p, "members-without");
  await other.goto("/acme/-/security");
  await heading(other, "Acme requires two-step sign-in");
  await check(other, "blocked");
  await button(other, "Leave organization").click();
  await button(dialog(other), "Leave organization").waitFor();
  await check(other, "blocked-leave");
  await button(dialog(other), "Cancel").click();
  await button(other, "Set up two-step sign-in").click();
  await setupApp(other, async () => {}, false);
  await other.waitForURL("**/acme/-/security");
  await other.getByText(/Only owners can change/).waitFor();
  await check(other, "org-not-owner");
  await other.goto(security);
  await other
    .getByText(/Acme requires two-step/)
    .first()
    .waitFor();
  assert.equal(await other.getByText(/Acme requires two-step/).count(), 1);
  await check(other, "security-required");
  await button(other, "Actions for authenticator app").click();
  const remove = role(other, "menuitem", "Remove");
  assert.ok(await remove.isDisabled());
  assert.match(await remove.getAttribute("aria-describedby"), /required-by/);
  await other.keyboard.press("Escape");
  await p.goto("/acme/-/security");
  await text(p, "Every member uses two-step sign-in.").waitFor();
  await check(p, "org-all");
  await button(p, "Stop requiring two-step sign-in").click();
  await button(dialog(p), "Stop requiring two-step sign-in").waitFor();
  await check(p, "org-stop");
  await button(dialog(p), "Stop requiring two-step sign-in").click();
  await text(p, "Acme no longer requires two-step sign-in.").waitFor();
  await p.goto("/admin/people");
  await heading(p, "Find an account");
  await check(p, "people");
  const find = async (v) => {
    await field(p, "Email address").fill(v);
    await button(p, "Find account").click();
  };
  await find("missing@example.org");
  await p.getByText(/No account has the address/).waitFor();
  await check(p, "people-missing");
  await find(owner);
  await p.getByText(/This is your account/).waitFor();
  assert.equal(await button(p, "Reset two-step sign-in").count(), 0);
  await check(p, "people-self");
  await find(email);
  await heading(p, "Jon Abel");
  await check(p, "people-result");
  await button(p, "Reset two-step sign-in").click();
  await button(dialog(p), "Reset two-step sign-in").waitFor();
  await check(p, "people-confirm");
  await button(dialog(p), "Reset two-step sign-in").click();
  await p.getByText(/They are signed out everywhere/).waitFor();
  await check(p, "people-reset");
  const signIn = async (tab) => {
    await tab.goto("/login?next=%2Facme%2F-%2Fsecurity");
    await field(tab, "Email").fill(email);
    await field(tab, "Password").fill(jon.pwd);
    await button(tab, "Sign in").click();
  };
  await watchNotices(other);
  const seen = other.waitForResponse((r) => r.url().endsWith("/me/two-step/notices/seen"));
  await signIn(other);
  await text(other, "An administrator reset your two-step sign-in").waitFor();
  await other.getByText(/Then set up two-step sign-in again/).waitFor();
  const acknowledged = await seen;
  assert.equal(acknowledged.status(), 204);
  const reset = await api(other, "/me/two-step");
  assert.ok(reset.reset_at);
  assert.equal(reset.reset_by, "administrator");
  assert.deepEqual(await other.evaluate(() => window.receipt), { through: reset.reset_at });
  assert.equal(reset.notice_pending, false);
  await check(other, "security-reset");
  const returning = await page();
  await signIn(returning);
  await returning.waitForURL("**/acme/-/security");
  await returning.getByText(/Only owners can change/).waitFor();
  await check(returning, "notice-seen");
  await returning.context().close();
  const app = await api(other, "/me/two-step/authenticator-app", {});
  await api(other, "/me/two-step/authenticator-app/confirm", { code: code(app.key) });
  const secured = await api(other, "/me/two-step");
  assert.equal(secured.reset_at, null);
  assert.equal(secured.reset_by, null);
  await other.reload();
  await button(other, "Actions for authenticator app").click();
  assert.equal(await text(other, "An administrator reset your two-step sign-in").count(), 0);
  await role(other, "menuitem", "Remove").click();
  await button(dialog(other), "Remove").click();
  await text(other, "An administrator reset your two-step sign-in").waitFor();
  const returned = await api(other, "/me/two-step");
  assert.equal(returned.reset_at, reset.reset_at);
  assert.equal(returned.reset_by, "administrator");
  assert.equal(returned.notice_pending, false);
  await check(other, "security-reset-returned");
  await p.goto("/acme/-/security");
  await require.click();
  await button(dialog(p), "Require two-step sign-in").click();
  await text(p, "Acme now requires two-step sign-in.").waitFor();
  await other.goto("/acme/-/security");
  await button(other, "Leave organization").click();
  await button(dialog(other), "Leave organization").click();
  await text(other, "You left Acme.").waitFor();
  await check(other, "org-left");
  assert.ok(!(await api(other, "/me")).organizations.some((m) => m.organization.id === org.id));
}
