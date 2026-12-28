import { randomUUID } from "node:crypto";
import assert from "node:assert/strict";
import { heading, button, role, text } from "../../sharing/fixture.mjs";
import { availability, show } from "../states.mjs";
import { register, api, field, dialog, email, enter, code } from "./fixture.mjs";
import { fail, attempt } from "./states.mjs";

export async function run({ page, setup, check }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const me = await api(p, "/me");
  const cfg = await api(p, "/auth/config");
  const base = "/orgs/" + org.id;
  const url = base + "/two-step";
  const path = "/acme/-/security";
  const data = await api(p, url);
  const require = "Require two-step sign-in";
  const provider = { name: "Keycloak", id: randomUUID() };
  const pattern = "**/api/v1" + url;
  const buttonFor = () => button(dialog(p), require);
  const guest = await page();
  await register(guest, undefined, email);
  await guest.goto("/admin/people");
  await heading(guest, "Permission required");
  await check(guest, "people-denied");
  await availability(p, path, url, "requirement", button(p, require), check);
  await p.route("**/api/v1/auth/config", (r) => r.fulfill({ json: { ...cfg, oidc_providers: [provider] } }));
  const names = [
    "Jon Abel",
    "Ana Ruiz",
    "Sam Lee",
    "Mira Patel",
    "Xinyi Li",
    "Mae Duncan",
    "Dana King",
    "Kim Berg",
    "Mel Lin",
    "Dale West",
    "Jules West",
    "Marcos Reis",
    "Freya Holt",
    "Reese Evans",
  ];
  const without = names.sort().map((name, i) => ({
    ...data.members.without[0],
    user_id: randomUUID(),
    name,
    role: { id: randomUUID(), key: i % 2 ? "developer" : "viewer", name: i % 2 ? "Developer" : "Viewer" },
    email: name.toLowerCase().replace(" ", ".") + "@example.org",
  }));
  const requirement = {
    ...data,
    members: { ...data.members, total: 22, using: 8, own_two_step: true, without: without.slice(0, 10) },
  };
  await p.route("**/api/v1" + base + "/members?*", (r) =>
    new URL(r.request().url()).searchParams.get("without_two_step") === "true"
      ? r.fulfill({ json: { data: without, next_cursor: null } })
      : r.fallback(),
  );
  await p.route(pattern, (r) =>
    r.request().method() === "GET" ? r.fulfill({ json: requirement }) : r.fallback(),
  );
  await p.goto(path);
  await p.getByText(/Signing in with Keycloak/).waitFor();
  await heading(p, "Members without two-step sign-in 14");
  assert.equal(await p.locator("tbody tr").count(), 10);
  await check(p, "org-provider");
  const all = role(p, "link", "All 14 in Members");
  const filtered = "/acme/-/members?without_two_step=true";
  assert.equal(await all.getAttribute("href"), filtered);
  await check(p, "org-many-page");
  await button(p, require).click();
  await dialog(p)
    .getByText(/14 members do not/)
    .waitFor();
  const more = role(dialog(p), "link", "and 4 more");
  assert.equal(await more.getAttribute("href"), filtered);
  await check(p, "org-many");
  await more.click();
  await p.waitForURL(filtered);
  await p.locator("tbody tr").nth(13).waitFor();
  assert.ok(await role(p, "checkbox", "Without two-step sign-in").isChecked());
  assert.equal(await p.locator("tbody tr").count(), 14);
  assert.equal(await dialog(p).count(), 0);
  await check(p, "members-all-without");
  requirement.members.without = without.slice(0, 3);
  requirement.members.total = 11;
  await p.route(
    "**/api/v1/auth/config",
    (r) => r.fulfill({ json: { ...cfg, oidc_providers: [provider, { name: "Dex", id: randomUUID() }] } }),
    { times: 1 },
  );
  await p.goto(path);
  await p.getByText(/Signing in with a provider/).waitFor();
  await check(p, "org-two-providers");
  await button(p, require).click();
  await buttonFor().waitFor();
  await check(p, "org-three");
  await button(dialog(p), "Cancel").click();
  await button(p, require).click();
  await fail(p, url, 409, "members_changed");
  await buttonFor().click();
  await p.getByText(/Not saved. The members changed/).waitFor();
  await check(p, "org-changed");
  await fail(p, url, 403, "recent_sign_in_required");
  await buttonFor().click();
  await heading(p, "Sign in again");
  await button(dialog(p), "Close").waitFor();
  await check(p, "org-recent");
  await fail(p, "/auth/login", 401, "second_step_required");
  await p.route("**/api/v1/auth/attempt", (r) => r.fulfill({ json: attempt }), { times: 1 });
  await field(dialog(p), "Password").fill(pwd);
  await button(dialog(p), "Sign in").click();
  await button(dialog(p), "Use a recovery code").waitFor();
  await check(p, "org-second");
  await button(dialog(p), "Cancel").click();
  await buttonFor().waitFor();
  const app = await api(p, "/me/two-step/authenticator-app", {});
  const { recovery_codes } = await api(p, "/me/two-step/authenticator-app/confirm", { code: code(app.key) });
  await fail(p, url, 403, "recent_sign_in_required");
  await buttonFor().click();
  await field(dialog(p), "Password").fill(pwd);
  await button(dialog(p), "Sign in").click();
  await button(dialog(p), "Use a recovery code").click();
  await enter(dialog(p), recovery_codes[0]);
  await text(p, "You signed in with a recovery code. 9 of 10 are left.").waitFor();
  await check(p, "org-recovery-toast");
  await buttonFor().waitFor();
  assert.equal(new URL(p.url()).pathname, path);
  await api(p, "/me/two-step/authenticator-app", undefined, "DELETE");
  await p.unroute(pattern);
  await fail(p, url, 409, "own_two_step_off");
  await buttonFor().click();
  await p.getByText(/Set up two-step sign-in for your own account first/).waitFor();
  await check(p, "org-owner-off");
  const m = me.organizations.find((m) => m.organization.id === org.id);
  m.two_step_setup_needed = true;
  m.organization.requires_two_step = true;
  await p.route("**/api/v1/me", (r) => r.fulfill({ json: me }));
  const personal = me.organizations.find((m) => m.organization.kind === "personal").organization;
  await p.goto("/" + personal.slug + "/-/security");
  await p.waitForURL("**/account/security");
  await p.goto("/" + personal.slug + "/-/sharing");
  await button(p, "Switch organization").click();
  await text(p, "Set-up needed").waitFor();
  await check(p, "org-switcher");
  await p.goto("/orgs");
  await text(p, "Set-up needed").waitFor();
  await check(p, "org-chooser");
  await p.goto(path);
  await p.getByText(/A second step at Keycloak/).waitFor();
  await check(p, "blocked-provider");
  await button(p, "Leave organization").click();
  await fail(p, base + "/members/*", 409, "last_owner", "An organization needs at least one owner.");
  await button(dialog(p), "Leave organization").click();
  await text(p, "An organization needs at least one owner.").waitFor();
  assert.equal(await button(dialog(p), "Leave organization").count(), 0);
  await check(p, "blocked-owner");
  await button(dialog(p), "Cancel").click();
  await show(p, "/invite#invitation", "/auth/invitations/preview", {
    organization_name: "Acme",
    role_name: "Developer",
    email,
    requires_two_step: true,
    account_exists: true,
    expires_at: new Date(Date.now() + 86400000).toISOString(),
  });
  await p.getByText(/You will set it up after you join/).waitFor();
  await check(p, "org-invitation");
  const providerPath = "/admin/authentication/providers/" + provider.id;
  await show(p, providerPath, providerPath, {
    ...provider,
    client_id: "parcel",
    kind: "oidc",
    issuer: "https://id.example.org",
    redirect_url: "https://parcel.example.org/api/v1/auth/providers/" + provider.id + "/callback",
    requires_auth_time: true,
  });
  await text(p, "Reported").waitFor();
  await check(p, "provider-reported");
}
