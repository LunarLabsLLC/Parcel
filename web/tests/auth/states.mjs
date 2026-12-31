import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../sharing/fixture.mjs";

const university = { id: randomUUID(), name: "Northbridge University Research Services" };
const email = "alexandra.vandermeer@research.northbridge.example";
const notRecent = "Dex did not ask you to sign in again. Sign out of Dex, then try again.";
const attempt = {
  step: "refused",
  provider: { id: randomUUID(), name: "Dex" },
  reported: null,
  reason: null,
  notice: null,
  may_register: false,
  second_step: null,
};

export async function show(page, path, endpoint, json) {
  await page.route("**/api/v1" + endpoint, (route) => route.fulfill({ json }), { times: 1 });
  await page.goto(path);
}

export async function onlyProviderOff(page, check, security) {
  const providers = await (await page.request.get("/api/v1/me/providers")).json();
  providers.data[0].enabled = false;
  await show(page, security, "/me/providers", providers);
  await text(page, "Dex is turned off, so this account has no way to sign in. Add a password.").waitFor();
  assert.ok(await button(page, "Disconnect").isDisabled());
  assert.equal(await button(page, "Connect").count(), 0);
  await check(page, "only-provider-off");
  await button(page, "Add password").click();
  await page.getByLabel("New password", { exact: true }).fill(randomUUID());
  await button(page.getByRole("dialog"), "Add password").click();
  await text(page, "This change needs a sign-in from the last hour.").waitFor();
  await text(
    page,
    "No connected provider is available. Contact the operator of " + new URL(page.url()).host + ".",
  ).waitFor();
  await check(page, "recent-provider-off");
  await page.goto(security);
  await button(page, "Disconnect").waitFor();
}

export async function repeatSignIn(page, check, password) {
  await page.route(
    "**/api/v1/auth/attempt",
    (route) => route.fulfill({ json: { ...attempt, reason: "sign_in_not_recent" } }),
    { times: 1 },
  );
  const providers = await (await page.request.get("/api/v1/me/providers")).json();
  providers.data.push({ ...providers.data[0], ...university, enabled: false });
  await page.route("**/api/v1/me/providers", (route) => route.fulfill({ json: providers }), { times: 1 });
  const retry = button(page, "Continue with Dex");
  await retry.click();
  await page.waitForURL("**/login/continue");
  await text(page, notRecent + (password ? " Or enter your Parcel password." : "")).waitFor();
  await retry.waitFor();
  assert.equal(await page.getByRole("button", { name: /^Continue with / }).count(), 1);
  const field = page.getByLabel("Password", { exact: true });
  assert.equal(await field.count(), password ? 1 : 0);
  assert.equal(await text(page, "or").count(), password ? 1 : 0);
  assert.equal(await button(page, "Cancel").getAttribute("data-variant"), "link");
  if (password) assert.equal(await button(page, "Sign in").getAttribute("data-variant"), "stage");
  await check(page, password ? "return-not-recent-password" : "return-not-recent-provider");
  if (password) {
    await field.fill(password);
    await button(page, "Sign in").click();
  } else {
    await retry.click();
  }
  await page.waitForURL("**/account/security");
  assert.equal(await text(page, "Connected Dex to your account.").count(), 0);
}

export async function availability(
  page,
  path,
  endpoint,
  name,
  ready,
  check,
  failure = "Parcel could not finish this request.",
) {
  const pattern = "**/api/v1" + endpoint;
  const gate = Promise.withResolvers();
  await page.route(pattern, async (route) => {
    await gate.promise;
    await route.fulfill({
      status: 503,
      json: { title: "Service unavailable", status: 503, request_id: "request-9384" },
    });
  });
  const request = page.waitForRequest(pattern);
  await page.goto(path);
  await request;
  await role(page, "status", "Loading").first().waitFor();
  await check(page, name + "-loading");
  gate.resolve();
  await text(page, failure).waitFor();
  await check(page, name + "-error");
  await page.unroute(pattern);
  await button(page, "Try again").click();
  await ready.waitFor();
  await page.context().setOffline(true);
  await page
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  await check(page, name + "-offline");
  await page.context().setOffline(false);
}

export async function providerStates({ page, admin, existing, check, adminPath, security }) {
  const visitor = await page();
  const config = await (await visitor.request.get("/api/v1/auth/config")).json();
  const start = button(visitor, "Continue with Dex");
  await availability(visitor, "/login", "/auth/config", "login", start, check);
  await availability(visitor, "/login/continue", "/auth/attempt", "continue", start, check);
  await availability(existing, security, "/me/providers", "security", button(existing, "Disconnect"), check);
  await availability(admin, adminPath, adminPath, "authentication", role(admin, "link", "Dex"), check);

  await show(visitor, "/login/continue", "/auth/attempt", { ...attempt, reason: "sign_in_not_recent" });
  await text(visitor, notRecent).waitFor();
  await visitor.getByLabel("Email", { exact: true }).waitFor();
  await start.waitFor();
  await check(visitor, "return-not-recent-expired");

  for (const [reason, line, notice = null] of [
    ["cancelled", "Sign-in with Dex was cancelled."],
    ["provider_failed", "Dex did not answer. Try again, or sign in another way."],
    ["email_unverified", "Verify your email address at Dex and try again."],
    ["already_connected", "This account is already connected to another sign-in at Dex."],
    [
      "invitation_invalid",
      "This invitation does not work. It has expired, was replaced or revoked, or was already used. Ask whoever sent it for a new one.",
    ],
    [
      "invitation_for_another_email",
      "Open your invitation again and sign in with the invited email address.",
    ],
    ["signed_out", "Your session ended. Sign in and try again."],
    ["account_disabled", "This account is disabled"],
    ["account_disabled", "Message from the operator", "Contact the library service desk to restore access."],
  ]) {
    await show(visitor, "/login/continue", "/auth/attempt", { ...attempt, reason, notice });
    await text(visitor, line).waitFor();
    await check(visitor, "return-" + reason.replaceAll("_", "-") + (notice ? "-notice" : ""));
  }
  for (const [reason, line] of [
    ["cancelled", "Not connected. The sign-in at Dex was cancelled."],
    ["provider_failed", "Dex did not answer. Try again."],
    ["already_connected", "This account is already connected to another sign-in at Dex."],
  ]) {
    const account = reason === "already_connected" ? existing : admin;
    await show(account, security, "/auth/attempt", { ...attempt, reason });
    await text(account, line).waitFor();
    await check(account, "security-" + reason.replaceAll("_", "-"));
  }

  const providers = [...config.oidc_providers, university];
  for (const path of ["/login", "/register"]) {
    await show(visitor, path, "/auth/config", { ...config, oidc_providers: providers });
    const buttons = visitor.getByRole("button", { name: /^Continue with / });
    await buttons.nth(1).waitFor();
    assert.deepEqual(
      await buttons.allTextContents(),
      providers.map((p) => "Continue with " + p.name),
    );
    assert.equal(await buttons.locator("img,svg").count(), 0);
    await check(visitor, path.slice(1) + "-providers");
  }
  await show(visitor, "/invite#" + randomUUID(), "/auth/invitations/preview", {
    organization_name: "Northbridge University",
    role_name: "Developer",
    email: "mira@example.org",
    account_exists: false,
    requires_two_step: false,
    expires_at: new Date(Date.now() + 86400000).toISOString(),
  });
  await heading(visitor, "Join Northbridge University");
  await start.waitFor();
  await check(visitor, "invitation");
  await show(visitor, "/login/continue", "/auth/attempt", {
    ...attempt,
    step: "connect",
    provider: university,
    reported: { name: "Alexandra Vandermeer", email },
  });
  await text(visitor, "New accounts need an invitation on this instance.").waitFor();
  assert.equal(await button(visitor, "Create a new account").count(), 0);
  await check(visitor, "connect-invite-only");
  await button(visitor, "Sign in to my Parcel account").click();
  await button(visitor, "Sign in and connect").waitFor();
  await check(visitor, "connect-long");

  const { data } = await (await existing.request.get("/api/v1/me/providers")).json();
  await show(existing, security, "/me/providers", {
    data: [{ ...data[0], connection: { ...data[0].connection, last_used_at: null } }],
  });
  await text(existing, "Never used").waitFor();
  await check(existing, "security-never-used");
  data[0].connection.last_used_at = new Date(Date.now() - 45000).toISOString();
  const connection = { ...data[0].connection, email };
  await show(existing, security, "/me/providers", {
    data: [...data, { ...university, enabled: true, connection, can_disconnect: true }],
  });
  await text(existing, email).waitFor();
  const lines = await role(existing, "columnheader", "Last used").evaluate((header) => {
    const range = document.createRange();
    range.selectNodeContents(header);
    return range.getClientRects().length;
  });
  assert.equal(lines, 1);
  await check(existing, "security-long");
  await button(existing, "Change password").click();
  await existing.getByText(/stay connected and still sign in/).waitFor();
  await check(existing, "password-providers");
  await button(existing, "Cancel").click();
  await button(existing, "Disconnect").last().click();
  await heading(existing, "Disconnect “" + university.name + "”?");
  await check(existing, "disconnect-long");

  const methods = await (await admin.request.get("/api/v1" + adminPath)).json();
  methods.providers.push({
    ...methods.providers[0],
    ...university,
    issuer: "https://research.northbridge.example",
  });
  Object.assign(methods.providers[0], {
    enabled: false,
    accounts: 0,
    last_sign_in_at: null,
  });
  await show(admin, adminPath, adminPath, methods);
  await role(admin, "link", university.name).waitFor();
  await check(admin, "authentication-long");
  await button(admin, "Actions for " + university.name).click();
  await role(admin, "menuitem", "Turn off").click();
  await heading(admin, "Turn off “" + university.name + "”?");
  await check(admin, "turn-off-long");
}
