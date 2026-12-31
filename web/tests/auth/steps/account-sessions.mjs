import assert from "node:assert/strict";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { availability, show } from "../states.mjs";
import { api, dialog, field, otherSessions, owner, register, security } from "./fixture.mjs";
import { hold } from "./recovery.mjs";
import { fail } from "./states.mjs";

const path = "/account/sessions";
const endpoint = "/me/sessions";
const label = "Sign out all other sessions";
const alone = "No other session is signed in.";

export async function run({ page, setup, check, sql, captures }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const all = button(p, label);
  const table = role(p, "table", "Sessions of " + owner);
  const safari = table.getByRole("button", {
    name: /^Sign out Safari on macOS, 198\.51\.100\.24, signed in /,
  });
  const unknownBrowser = table.getByRole("button", { name: /^Sign out an unknown browser/ });
  const pageAlerts = p.locator('main [role="alert"]');
  const steps = p.locator("main ol li");
  const shot = (name, sizes) => check(p, "account-sessions-" + name, undefined, { sizes });
  await otherSessions(page, pwd, 2);
  const { data } = await api(p, endpoint);
  const [mac, unknown] = data.filter((s) => !s.current);
  sql(`UPDATE sessions SET user_agent='Macintosh Version/17.0 Safari/604.1', ip='198.51.100.24',
    created_at=now()-interval '3 days', last_seen_at=now()-interval '2 hours' WHERE id='${mac.id}';
    UPDATE sessions SET user_agent='untrusted content', ip=NULL, created_at=now()-interval '5 days',
    last_seen_at=now()-interval '4 days' WHERE id='${unknown.id}'`);
  await availability(
    p,
    path,
    endpoint,
    "account-sessions",
    table,
    async (_, name) => {
      assert.equal(await steps.count(), 4);
      const offline = name.endsWith("-offline");
      assert.equal(await all.isDisabled(), offline);
      if (offline) assert.ok(await safari.isDisabled());
      if (name.endsWith("-error")) {
        await text(p, "request-9384").waitFor();
        await button(p, "Copy request ID").waitFor();
      }
      await check(p, name);
    },
    "The sessions could not be read.",
  );
  await text(p, "3 sessions").waitFor();
  await safari.waitFor();
  assert.equal(await table.locator("tbody button").count(), 2);
  assert.equal(
    await table.getByRole("row").filter({ hasText: "This browser" }).getByRole("button").count(),
    0,
  );
  assert.equal(await table.getByText("untrusted content").count(), 0);
  await text(table, "An unknown browser").waitFor();
  await text(table, "–").waitFor();
  await text(table, "Just now").waitFor();
  assert.equal(await steps.getByRole("link").getAttribute("href"), security);
  assert.match(await steps.nth(1).innerText(), /change your password/);
  await shot(
    "list",
    captures && [...captures.sizes.filter(([w]) => w !== 1024), captures.variants[0], captures.variants[2]],
  );
  await p.setViewportSize({ width: 390, height: 844 });
  await table.getByRole("button", { name: /^Details for Safari/ }).press("Enter");
  await text(table.locator("dl"), "198.51.100.24").waitFor();
  await text(table.locator("dl"), "Expires").waitFor();
  await shot("expanded", captures && captures.sizes.filter(([w]) => w <= 768));
  await p.setViewportSize({ width: 1440, height: 960 });
  const me = await api(p, "/me");
  await show(p, path, "/me", { ...me, user: { ...me.user, password_changed_at: null } });
  await safari.waitFor();
  assert.equal(
    await steps.nth(1).innerText(),
    "In Sign-in and security, remove any passkey, authenticator app or sign-in provider that you did not add.",
  );
  await shot("no-password");
  const ipv6 = "2001:db8:85a3:1d3f:1319:8a2e:3a70:7348";
  sql(`UPDATE sessions SET ip='${ipv6}' WHERE id='${mac.id}'`);
  await p.reload();
  await text(table, ipv6).waitFor();
  await shot("ipv6");
  await p.setViewportSize({ width: 390, height: 844 });
  await table.getByRole("button", { name: /^Details for Safari/ }).press("Enter");
  await text(table.locator("dl"), ipv6).waitFor();
  await shot("ipv6-expanded", captures && captures.sizes.filter(([w]) => w <= 768));
  await p.setViewportSize({ width: 1440, height: 960 });
  sql(`UPDATE sessions SET ip='198.51.100.24' WHERE id='${mac.id}'`);
  await p.reload();
  await fail(p, endpoint + "/" + mac.id, 500, "request_failed");
  await safari.click();
  await text(table, "This session was not signed out. Try again.").waitFor();
  const reason = await pageAlerts.getAttribute("id");
  assert.ok(reason);
  assert.equal(await safari.getAttribute("aria-describedby"), reason);
  await shot("row-error");
  await safari.press("Enter");
  await text(p, "Signed out Safari on macOS.").waitFor();
  await text(p, "2 sessions").waitFor();
  await unknownBrowser.and(p.locator(":focus")).waitFor();
  await shot("row-confirm");
  await api(p, endpoint + "/" + unknown.id, undefined, "DELETE");
  await unknownBrowser.press("Enter");
  await text(p, alone).waitFor();
  await all.and(p.locator(":focus")).waitFor();
  assert.equal(await p.getByRole("alert").count(), 0);
  await p.locator(".toast").waitFor({ state: "hidden" });
  await shot("one");
  await fail(p, endpoint, 500, "request_failed");
  await all.click();
  await text(p, "The other sessions were not signed out. Try again.").waitFor();
  await shot("all-error");
  for (const [n, result] of [
    [3, "3 other sessions were signed out."],
    [1, "1 other session was signed out."],
    [0, "No other session was signed in."],
  ]) {
    await otherSessions(page, pwd, n);
    if (n === 3) {
      await p.reload();
      await text(p, "4 sessions").waitFor();
    }
    const before = await all.boundingBox();
    const pending = await hold(p, "**/api/v1" + endpoint);
    await all.click();
    await pending.sent;
    await text(p, "Signing out other sessions").waitFor();
    assert.equal(
      (await p.locator("button[data-pending]").filter({ hasText: label }).boundingBox()).width,
      before.width,
    );
    if (n === 3) {
      assert.equal(await table.getByRole("button", { disabled: false }).count(), n);
      await shot("pending");
    }
    pending.release();
    await text(p, result).waitFor();
    await p.getByRole("status").filter({ hasText: "API keys and S3 access keys still work." }).waitFor();
    assert.equal((await api(p, endpoint)).data.length, 1);
    await shot("confirm-" + n);
  }
  await show(p, path, endpoint, { data: [], next_cursor: null });
  await text(p, "No sessions to show.").waitFor();
  await shot("empty");
  await fail(p, endpoint, 403, "forbidden");
  await p.goto(path);
  await heading(p, "Permission required");
  assert.ok(await all.isDisabled());
  await shot("denied");
  await p.goto(security);
  await role(p, "link", "Sessions").click();
  await text(p, alone).waitFor();
  await api(p, "/auth/logout", {});
  await all.click();
  await text(dialog(p), "Your session ended. Sign in to continue.").waitFor();
  assert.ok(!(await role(dialog(p), "checkbox", label).isChecked()));
  assert.equal(await pageAlerts.count(), 0);
  await shot("expired");
  await role(dialog(p), "checkbox", label).press("Space");
  await field(dialog(p), "Password").fill(pwd);
  await button(dialog(p), "Sign in").click();
  await dialog(p).waitFor({ state: "detached" });
  await p
    .locator(".toast")
    .filter({ hasText: "Sessions, in your account, says what to check next." })
    .waitFor();
  await text(p, alone).waitFor();
  assert.equal(await pageAlerts.count(), 0);
  await shot("restored");
  await otherSessions(page, pwd, 2);
  await p.reload();
  await text(p, "3 sessions").waitFor();
  const remaining = table.getByRole("button", { name: /^Sign out / });
  await remaining.last().press("Enter");
  await text(p, "2 sessions").waitFor();
  await remaining.and(p.locator(":focus")).waitFor();
  await p.locator(".toast").waitFor({ state: "hidden" });
  await fail(p, endpoint + "/*", 401, "unauthorized");
  await remaining.press("Enter");
  await text(dialog(p), "Your session ended. Sign in to continue.").waitFor();
  assert.equal(await pageAlerts.count(), 0);
  await shot("row-expired");
}
