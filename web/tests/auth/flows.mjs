import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../sharing/fixture.mjs";
import { onlyProviderOff, providerStates, repeatSignIn } from "./states.mjs";

const adminPath = "/admin/authentication";
const security = "/account/security";
const label = (page, name) => page.getByLabel(name, { exact: true });
const dialog = (page) => page.getByRole("dialog");
const account = "kilgore@kilgore.trout";
const stopped = "This sign-in was stopped. Start again.";

async function signIn(page, email, password) {
  await label(page, "Email").fill(email);
  await label(page, "Password").fill(password);
  await button(page, "Sign in and connect").click();
}

async function abandon(page, action) {
  const cleared = page.waitForResponse(
    (response) => response.url().endsWith("/api/v1/auth/attempt") && response.request().method() === "DELETE",
  );
  await action.click();
  assert.equal((await cleared).status(), 204);
  await page.waitForURL("**/login");
  const attempt = await page.request.get("/api/v1/auth/attempt");
  assert.equal((await attempt.json()).step, "none");
}

async function replaceSignIn(page) {
  const old = await page.context().newPage();
  await old.goto("/login/continue");
  await button(old, "Create a new account").click();
  const { provider } = await (await page.request.get("/api/v1/auth/attempt")).json();
  const next = await page.request.post("/api/v1/auth/providers/" + provider.id + "/start", {
    headers: { Origin: new URL(page.url()).origin },
    data: {},
  });
  assert.equal(next.status(), 200);
  const refused = old.waitForResponse("**/api/v1/auth/attempt/register");
  await button(old, "Create account").click();
  assert.equal((await refused).status(), 409);
  await text(old, stopped).waitFor();
  await heading(old, "Sign in to Parcel");
  await old.close();
  await page.goto((await next.json()).authorization_url);
}

export async function signOn({ page, dex, setup, expire, check }) {
  const admin = await page();
  let password = randomUUID();
  const name = "Dex";
  const actions = async (action) => {
    await button(admin, "Actions for Dex").click();
    await role(admin, "menuitem", action).click();
  };
  await admin.goto("/register");
  await label(admin, "Name").fill("Mira Okafor");
  await label(admin, "Email").fill("mira@example.org");
  await label(admin, "Password").fill(password);
  await label(admin, "Setup token").fill(setup);
  await button(admin, "Create account").click();
  await heading(admin, "Welcome to Parcel");
  await admin.goto(adminPath);
  await text(admin, "No sign-in provider is set up.").waitFor();
  await check(admin, "empty");
  await button(admin, "Add provider").click();
  const redirect = await label(admin, "Redirect address").inputValue();
  assert.match(redirect, /\/api\/v1\/auth\/providers\/[a-f0-9-]{36}\/callback$/);
  await dex.configure(redirect);
  await label(admin, "Name").fill("Google");
  const kind = admin.getByRole("button", { name: /Kind/ });
  await kind.click();
  await role(admin, "option", "Google").click();
  assert.ok(await label(admin, "Issuer").isEnabled());
  assert.ok(!(await label(admin, "Issuer").isEditable()));
  assert.equal(await label(admin, "Issuer").inputValue(), "https://accounts.google.com");
  await text(admin, "Google’s address is fixed.").waitFor();
  await check(admin, "create-google");
  await kind.click();
  await role(admin, "option", "OpenID Connect").click();
  await text(admin, "Use the provider’s HTTPS address.").waitFor();
  await label(admin, "Name").fill(name);
  await label(admin, "Issuer").fill(dex.issuer);
  await label(admin, "Client ID").fill(dex.id);
  await check(admin, "create");
  await label(admin, "Client secret").fill(randomUUID());
  await button(admin, "Test provider").click();
  await text(admin, "Failed").waitFor();
  await check(admin, "test-failed");
  await label(admin, "Client secret").fill(dex.secret);
  await button(admin, "Test provider").click();
  await text(admin, "Passed").nth(2).waitFor();
  await button(admin, "Save provider").click();
  await text(admin, "Off").waitFor();
  await check(admin, "off");
  const visitor = await page();
  await visitor.goto("/login");
  await label(visitor, "Email").waitFor();
  assert.equal(await button(visitor, "Continue with Dex").count(), 0);
  await role(admin, "link", name).click();
  assert.equal(await label(admin, "Redirect address").inputValue(), redirect);
  assert.equal(await label(admin, "Client secret").inputValue(), "");
  for (const name of ["Kind", "Issuer", "Redirect address"]) {
    assert.ok(await label(admin, name).isEnabled());
    assert.ok(!(await label(admin, name).isEditable()));
  }
  await button(admin, "Test provider").click();
  await text(admin, "Passed").nth(2).waitFor();
  await check(admin, "edit");
  await label(admin, "Name").fill("Dex SSO");
  await button(admin, "Save provider").click();
  await role(admin, "link", "Dex SSO").click();
  await label(admin, "Name").fill(name);
  await button(admin, "Save provider").click();
  await actions("Turn on");
  await text(admin, "On").nth(1).waitFor();
  await visitor.goto("/login/continue");
  await text(visitor, stopped).waitFor();
  await check(visitor, "expired");
  await visitor.goto("/login");
  const start = button(visitor, "Continue with Dex");
  await start.waitFor();
  assert.equal(await start.locator("img,svg").count(), 0);
  await check(visitor, "login");
  const departure = Promise.withResolvers();
  await visitor.route(
    "**/auth/providers/*/start",
    async (route) => {
      await departure.promise;
      await route.continue();
    },
    { times: 1 },
  );
  await visitor.evaluate(() => document.fonts.ready);
  await visitor.mouse.move(0, 0);
  const tip = visitor.getByRole("tooltip");
  await button(visitor, "Show password").hover();
  await tip.waitFor();
  await start.click();
  await visitor.locator("button[data-pending]").waitFor();
  await visitor.mouse.move(0, 0);
  assert.equal(await tip.isVisible(), false);
  assert.ok(await button(visitor, "Sign in").isDisabled());
  await check(visitor, "provider-pending");
  departure.resolve();
  await heading(visitor, "Connect Dex to Parcel");
  await text(visitor, account).waitFor();
  await check(visitor, "connect");
  await abandon(visitor, button(visitor, "Sign in another way"));
  await start.click();
  await button(visitor, "Sign in to my Parcel account").click();
  await text(visitor, account).waitFor();
  await visitor.getByText("After you sign in, this Dex sign-in opens your Parcel account.").waitFor();
  await check(visitor, "connect-password");
  await abandon(visitor, button(visitor, "Cancel"));
  await start.click();
  await button(visitor, "Create a new account").click();
  await text(visitor, account).waitFor();
  await text(visitor, "Your new account gets this address.").waitFor();
  await label(visitor, "Name").fill("Kilgore Trout");
  await check(visitor, "register");
  await button(visitor, "Create account").click();
  await heading(visitor, "Welcome to Parcel");
  await button(visitor, "Set up your first project").click();
  await label(visitor, "Project name").fill("Research");
  await button(visitor, "Create project").click();
  await text(visitor, "No buckets").waitFor();
  await visitor.context().clearCookies();
  await role(visitor, "link", "Activity").click();
  await text(visitor, "Your session ended. Sign in to continue.").waitFor();
  await start.waitFor();
  assert.equal(await label(dialog(visitor), "Password").count(), 0);
  await check(visitor, "workspace-expired-provider");
  await Promise.all([visitor.waitForURL("**/login/continue", { waitUntil: "commit" }), start.click()]);
  await visitor.waitForURL("**/research/activity");
  await visitor.goto(security);
  await text(visitor, account).waitFor();
  assert.ok(await button(visitor, "Disconnect").isDisabled());
  await check(visitor, "only-provider");
  await admin.reload();
  await text(admin, "Dex").waitFor();
  await actions("Remove");
  assert.ok(await button(dialog(admin), "Remove").isDisabled());
  await check(admin, "lockout");
  await dialog(admin).getByRole("textbox").fill("Dex");
  assert.ok(await button(dialog(admin), "Remove").isEnabled());
  await button(dialog(admin), "Cancel").click();
  await admin.goto(security);
  await button(admin, "Connect").click();
  await admin.getByText(/connected to another Parcel account/).waitFor();
  await check(admin, "refused");
  await expire();
  await onlyProviderOff(visitor, check, security);
  await button(visitor, "Add password").click();
  await check(visitor, "add-password");
  await label(visitor, "New password").fill(password);
  await button(dialog(visitor), "Add password").click();
  await heading(visitor, "Sign in again");
  await text(
    visitor,
    "This change needs a sign-in from the last hour. Sign in again, then retry the change.",
  ).waitFor();
  await check(visitor, "recent-provider");
  await repeatSignIn(visitor, check);
  await button(visitor, "Add password").click();
  await label(visitor, "New password").fill(password);
  await button(dialog(visitor), "Add password").click();
  await text(visitor, "Password added.").waitFor();
  await check(visitor, "password-added");
  await button(visitor, "Change password").click();
  await dialog(visitor)
    .getByText(/Dex stays connected and still signs in to this account/)
    .waitFor();
  await check(visitor, "change-password");
  await label(visitor, "Current password").fill(password);
  await label(visitor, "New password").fill(password + "2");
  await button(dialog(visitor), "Change password").click();
  await text(visitor, "Password changed.").waitFor();
  password += "2";
  await admin.goto(adminPath);
  await role(admin, "link", name).waitFor();
  await check(admin, "authentication");
  await admin.goto("/account/appearance");
  await text(admin, "Theme").waitFor();
  await check(admin, "appearance");
  await admin.goto(adminPath);
  const returning = await page();
  await returning.goto("/login?next=%2Faccount%2Fsecurity%3Freturn%3D1");
  await button(returning, "Continue with Dex").click();
  await text(returning, account).waitFor();
  assert.equal(new URL(returning.url()).search, "?return=1");
  await check(returning, "security");
  await expire();
  await button(returning, "Disconnect").click();
  await button(dialog(returning), "Disconnect").click();
  await heading(returning, "Sign in again");
  await check(returning, "recent-password");
  await label(dialog(returning), "Password").fill(password);
  await button(dialog(returning), "Sign in").click();
  await button(dialog(returning), "Disconnect").waitFor();
  await check(returning, "disconnect");
  await button(dialog(returning), "Disconnect").click();
  await text(returning, "Disconnected Dex.").waitFor();
  await button(returning, "Connect").waitFor();
  await check(returning, "disconnected");
  await button(returning, "Connect").click();
  await text(returning, "Connected Dex.").waitFor();
  await check(returning, "connected");
  await button(returning, "Disconnect").click();
  await button(dialog(returning), "Disconnect").click();
  await text(returning, "Disconnected Dex.").waitFor();
  await returning.goto(adminPath);
  await heading(returning, "Permission required");
  await check(returning, "denied");
  await returning.goto(security);
  await button(returning, "Connect").waitFor();
  const otherTab = await returning.context().newPage();
  await otherTab.goto("/login");
  await button(otherTab, "Continue with Dex").click();
  await heading(otherTab, "Connect Dex to Parcel");
  await button(otherTab, "Sign in to my Parcel account").click();
  await button(returning, "Account").click();
  await abandon(returning, role(returning, "menuitem", "Sign out"));
  await signIn(otherTab, account, randomUUID());
  await text(otherTab, stopped).waitFor();
  await heading(otherTab, "Sign in to Parcel");
  assert.equal(await label(otherTab, "Password").inputValue(), "");
  await otherTab.reload();
  await text(otherTab, stopped).waitFor();
  await otherTab.close();
  const existing = await page();
  await existing.goto("/login?next=%2Faccount%2Fsecurity");
  await button(existing, "Continue with Dex").click();
  await heading(existing, "Connect Dex to Parcel");
  await replaceSignIn(existing);
  await button(existing, "Create a new account").click();
  await button(existing, "Create account").click();
  await existing.getByText(/An account with this address exists/).waitFor();
  await check(existing, "email-taken");
  await button(existing, "Sign in to it to connect Dex").click();
  assert.equal(await label(existing, "Email").inputValue(), "");
  await signIn(existing, account, randomUUID());
  await existing.getByText(/Check your email and password/).waitFor();
  await signIn(existing, account, password);
  await text(existing, "Connected Dex to your account.").waitFor();
  await text(existing, account).waitFor();
  await check(existing, "connected-toast");
  await existing.goto("/login?next=%2Faccount%2Fsecurity");
  await repeatSignIn(existing, check, password);
  await providerStates({ page, admin, existing, check, adminPath, security });
  await admin.reload();
  await button(admin, "Actions for Dex").click();
  await role(admin, "menuitem", "Turn off").waitFor();
  await check(admin, "provider-menu");
  await role(admin, "menuitem", "Turn off").click();
  await button(dialog(admin), "Turn off").waitFor();
  await check(admin, "turn-off");
  await button(dialog(admin), "Turn off").click();
  await text(admin, "Off").waitFor();
  await existing.goto(security);
  await text(role(existing, "table", "Sign-in providers"), "Off").waitFor();
  await text(existing, account).waitFor();
  assert.equal(await button(existing, "Connect").count(), 0);
  assert.ok(await button(existing, "Disconnect").isEnabled());
  await check(existing, "security-off");
  await button(existing, "Change password").click();
  await dialog(existing)
    .getByText(/Dex stays connected and can sign in again if turned on/)
    .waitFor();
  await check(existing, "password-off");
  await label(existing, "Current password").fill(password);
  await label(existing, "New password").fill(randomUUID());
  await button(dialog(existing), "Change password").click();
  await text(existing, "Password changed.").waitFor();
  await text(role(existing, "table", "Sign-in providers"), "Off").waitFor();
  await check(existing, "password-changed-off");
  await actions("Remove");
  await button(dialog(admin), "Remove").waitFor();
  await check(admin, "remove");
  await button(existing, "Disconnect").click();
  await button(dialog(existing), "Disconnect").click();
  await text(existing, "Disconnected Dex.").waitFor();
  await button(existing, "Disconnect").waitFor({ state: "hidden" });
  assert.equal(await button(existing, "Connect").count(), 0);
  await button(dialog(admin), "Remove").click();
  await text(admin, "No sign-in provider is set up.").waitFor();
}
