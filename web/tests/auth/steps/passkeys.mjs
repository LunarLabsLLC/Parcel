import assert from "node:assert/strict";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { fail } from "./states.mjs";
import { register, security, dialog, field, api, sheet, owner, email, otherSessions } from "./fixture.mjs";

export async function virtualKey(p) {
  await p.bringToFront();
  const session = await p.context().newCDPSession(p);
  await session.send("WebAuthn.enable");
  await session.send("WebAuthn.addVirtualAuthenticator", {
    options: {
      protocol: "ctap2",
      transport: "internal",
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  });
  return session;
}

export async function run({ page, setup, check: audit }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  await otherSessions(page, pwd, 3);
  await p.goto(security);
  const session = await virtualKey(p);
  const check = (p, label) => audit(p, label, session);
  await button(p, "Add passkey").click();
  await sheet(p, check, "codes-passkey");
  await heading(p, "Name this passkey");
  await check(p, "passkey-name");
  await field(dialog(p), "Name").fill("Work laptop");
  await button(dialog(p), "Save name").click();
  await text(p, "Work laptop").waitFor();
  await text(p, "Two-step sign-in is on. 3 other sessions were signed out.").waitFor();
  await check(p, "passkey-added");
  await button(p, "Actions for Work laptop").click();
  await role(p, "menuitem", "Rename").click();
  await heading(p, "Rename passkey");
  await check(p, "passkey-rename");
  await field(dialog(p), "Name").fill("Desk key");
  await fail(p, "/me/passkeys/*", 422, "validation_failed", "Choose another name.");
  await button(dialog(p), "Save name").click();
  await text(dialog(p), "Choose another name.").waitFor();
  await check(p, "passkey-rename-failed");
  await button(dialog(p), "Save name").click();
  await text(p, "Desk key").waitFor();
  await p.context().clearCookies();
  await p.goto("/login?next=%2Faccount%2Fsecurity");
  await button(p, "Sign in with a passkey").click();
  await text(p, "Desk key").waitFor();
  await check(p, "passkey-used");
  const methods = await api(p, "/me/two-step");
  await api(p, "/auth/logout", {});
  await register(p, undefined, email);
  await p.goto(security);
  await fail(p, "/me/two-step/authenticator-app", 403, "recent_sign_in_required");
  await button(p, "Set up an authenticator app").click();
  await heading(p, "Sign in again");
  assert.equal(await button(dialog(p), "Use a passkey").count(), 0);
  await button(dialog(p), "Cancel").click();
  await p.route("**/api/v1/me/two-step", (r) => r.fulfill({ json: methods }), { times: 1 });
  await p.goto(security);
  await text(p, "Desk key").waitFor();
  await fail(p, "/me/two-step/authenticator-app", 403, "recent_sign_in_required");
  await button(p, "Set up an authenticator app").click();
  await button(dialog(p), "Use a passkey").waitFor();
  await check(p, "recent-with-passkey");
  await button(dialog(p), "Use a passkey").click();
  await text(p, "You are now signed in as " + owner + ".").waitFor();
  await check(p, "account-switched");
  await api(p, "/auth/logout", {});
  await p.goto("/login?next=%2Faccount%2Fsecurity");
  await field(p, "Email").fill(owner);
  await field(p, "Password").fill(pwd);
  await button(p, "Sign in").click();
  await heading(p, "Use your passkey");
  await check(p, "second-existing-key");
  await button(p, "Use passkey").click();
  await text(p, "Desk key").waitFor();
  await button(p, "Actions for Desk key").click();
  await role(p, "menuitem", "Remove").click();
  await button(dialog(p), "Remove").waitFor();
  await check(p, "passkey-remove");
  await button(dialog(p), "Remove").click();
  await text(p, "Two-step sign-in is off.").waitFor();
  await text(p, "1 other session was signed out. Others may still be signed in.").waitFor();
  await text(p, "Then change your password.").waitFor();
  await check(p, "passkey-removed");
  await button(p, "Sign out all other sessions").click();
  await text(p, "No other session was signed in.").waitFor();
  await text(p, "If you did not add this passkey yourself, change your password.").waitFor();
  await check(p, "sessions-none");
  await session.detach();
}
