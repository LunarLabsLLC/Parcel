import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, text } from "../../sharing/fixture.mjs";
import { show } from "../states.mjs";
import { register, security, api, email, field, owner, code, signIn, enter } from "./fixture.mjs";
import { fail } from "./states.mjs";

export async function run({ page, setup, check }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const me = await api(p, "/me");
  const state = await api(p, "/me/two-step");
  const cfg = await api(p, "/auth/config");
  const now = new Date().toISOString();
  const passwordless = { ...me, user: { ...me.user, password_changed_at: null } };
  await p.route("**/api/v1/me", (r) => r.fulfill({ json: passwordless }), { times: 1 });
  await show(p, security, "/me/two-step", {
    ...state,
    reset_at: now,
    reset_by: "administrator",
    wrong_codes: { at: now, ip: null, user_agent: "Unrecognized" },
  });
  await p.getByText(/tell the operator/).waitFor();
  await check(p, "security-reset-provider");
  await p.goto(security);
  const add = button(p, "Add passkey");
  const canCreate = await p.evaluate(
    () =>
      !!navigator.credentials &&
      typeof window.PublicKeyCredential?.parseCreationOptionsFromJSON === "function" &&
      typeof window.PublicKeyCredential?.prototype.toJSON === "function",
  );
  assert.equal(await add.isEnabled(), canCreate);
  const challenge = "/me/passkeys/challenge";
  if (canCreate) {
    await fail(p, challenge, 409, "setup_stopped");
    await add.click();
    await p.getByText(/This took too long/).waitFor();
    await check(p, "passkey-timeout");
    const duplicate = "This passkey is already on an account.";
    await fail(p, challenge, 409, "passkey_exists", duplicate);
    await add.click();
    await text(p, duplicate).waitFor();
    await check(p, "passkey-exists");
    await p.evaluate(() => {
      navigator.credentials.create = async () => {
        throw new DOMException("Cancelled", "NotAllowedError");
      };
    });
    await add.click();
    await text(p, "No passkey was added.").waitFor();
    await check(p, "passkey-cancelled");
  } else await text(p, "This browser cannot create passkeys.").waitFor();
  const unavailable = {
    name: "Work laptop",
    created_at: now,
    last_used_at: null,
    id: randomUUID(),
    usable: false,
    can_remove: true,
  };
  await p.route("**/api/v1/auth/config", (r) => r.fulfill({ json: { ...cfg, passkeys: false } }), {
    times: 1,
  });
  await p.route(
    "**/api/v1/me/two-step",
    (r) =>
      r.fulfill({
        json: {
          ...state,
          on: true,
          passkeys: [unavailable],
          recovery_codes: { left: 7, total: 10, created_at: now },
        },
      }),
    { times: 1 },
  );
  if (canCreate) {
    await fail(
      p,
      challenge,
      409,
      "passkeys_unavailable",
      "Passkeys need https and a host name in the address of this instance.",
    );
    await add.click();
  } else await p.goto(security);
  await text(p, "Cannot be used").waitFor();
  await add.waitFor({ state: "hidden" });
  await check(p, "passkey-unavailable");
  await p.addInitScript(() => {
    window.PublicKeyCredential = undefined;
  });
  await p.goto(security);
  await text(p, "This browser cannot create passkeys.").waitFor();
  assert.ok(await add.isDisabled());
  await check(p, "passkey-unsupported");
  const provider = randomUUID();
  const path = "/admin/authentication/providers/" + provider;
  await show(p, path, path, {
    id: provider,
    name: "Dex",
    client_id: "parcel",
    kind: "oidc",
    issuer: "https://id.example.org",
    redirect_url: "https://parcel.example.org/api/v1/auth/providers/" + provider + "/callback",
    requires_auth_time: false,
  });
  await text(p, "Not reported").waitFor();
  await check(p, "provider-unreported");
  await p.goto("/login");
  await heading(p, "Sign in to Parcel");
  assert.equal(await button(p, "Sign in with a passkey").count(), 0);
  await check(p, "login-without-passkeys");
  const { key } = await api(p, "/me/two-step/authenticator-app", {});
  await api(p, "/me/two-step/authenticator-app/confirm", { code: code(key) });
  const pending = await page();
  await signIn(pending, owner, pwd);
  const tab = await pending.context().newPage();
  await register(tab, undefined, email);
  await tab.close();
  await pending.bringToFront();
  await enter(pending, code(key, 1));
  await heading(pending, "Sign in to Parcel");
  await text(pending, "This sign-in took too long and was stopped. Start again.").waitFor();
  await check(pending, "second-other-tab");
  await field(pending, "Email").fill(owner);
  await field(pending, "Password").fill(pwd);
  await button(pending, "Sign in").click();
  await heading(pending, "Enter your code");
  await button(pending, "Cancel").click();
  await pending.waitForURL("**/login");
}
