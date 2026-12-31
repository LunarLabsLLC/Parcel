import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../sharing/fixture.mjs";
import { api, code, dialog, field, owner, register } from "../auth/steps/fixture.mjs";
import { hold, lose } from "../auth/steps/recovery.mjs";
import { acceptance } from "../auth/steps/invitations.mjs";

const members = "/acme/-/members";
const pending = members + "/invitations";
const create = "Create invitation";
const replace = "Replace link";
const revoke = "Revoke invitation";
const inviteButton = (p) => button(p, "Invite member").first();
const action = (p, email) => button(p, "Actions for " + email);
const confirm = (p, label) => button(dialog(p), label);
const emailField = (p) => field(dialog(p), "Email address");
const picker = (p) => dialog(p).getByRole("button", { name: /Choose a role/ });
const menu = async (p, email, label) => {
  await action(p, email).click();
  await role(p, "menuitem", label).click();
};
async function form(p, email) {
  await inviteButton(p).click();
  await emailField(p).fill(email);
  await picker(p).click();
  await role(p, "option", "Developer").click();
}
async function done(p) {
  await dialog(p).getByRole("checkbox").press("Space");
  await confirm(p, "Done").click();
  await dialog(p).waitFor({ state: "hidden" });
  await p.waitForFunction(() => !!document.activeElement?.closest("#head-actions"));
}

async function sheet(p, check, remove) {
  const modal = dialog(p);
  await confirm(p, "Show").waitFor();
  assert.ok(await confirm(p, "Done").isDisabled());
  assert.ok(!(await modal.innerText()).includes("Instance administration"));
  const output = modal.locator("output");
  assert.ok((await output.textContent()).endsWith("#••••••••Hidden"));
  await p.keyboard.press("Escape");
  await check(p, "link-hidden");
  await p.evaluate(() => history.back());
  await heading(p, "Leave without copying this link?");
  await check(p, "link-leave");
  await confirm(p, "Cancel").click();
  await p.context().setOffline(true);
  await p.waitForFunction(() => !navigator.onLine);
  await check(p, "link-offline");
  await confirm(p, "Copy invitation link").click();
  await text(modal, "Copied").waitFor();
  await confirm(p, "Show").click();
  assert.equal(await confirm(p, "Hide").getAttribute("aria-pressed"), "true");
  const url = await output.textContent();
  assert.ok(url.startsWith(process.env.PARCEL_TEST_URL + "/invite#"));
  assert.ok(!p.url().includes("#"));
  await p.context().setOffline(false);
  await remove();
  await check(p, "link-shown");
  await done(p);
}

export async function run({ page, setup, sql, check }) {
  const p = await page();
  await register(p, setup);
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const base = "/orgs/" + org.id;
  const roles = (await api(p, base + "/roles")).data;
  const invite = (email, key = "developer", sender = p) =>
    api(sender, base + "/invitations", {
      email,
      role_id: roles.find((r) => r.key === key).id,
    });
  const remove = (id) => api(p, base + "/invitations/" + id, undefined, "DELETE");
  const join = async (email, name, key) => {
    const person = await page();
    await person.goto("/login");
    const { token } = await invite(email, key);
    await api(person, "/auth/register", { email, name, invitation_token: token, password: randomUUID() });
    return person;
  };
  const admin = await join("ada@example.org", "Ada Reid", "admin");
  const reader = await join("leo@example.org", "Leo Cruz", "viewer");
  await reader.goto(members);
  await reader.getByRole("table").waitFor();
  assert.equal(await inviteButton(reader).count(), 0);
  assert.equal(await role(reader, "navigation", "Members").count(), 0);
  await check(reader, "members-read-only");
  await reader.goto(pending);
  await text(reader, "member:manage").waitFor();
  await check(reader, "denied");
  const list = "**/api/v1" + base + "/invitations?*";
  const wait = await hold(p, list);
  await p.goto(pending);
  await wait.sent;
  await role(p, "link", "Invitations").waitFor();
  await p.waitForTimeout(450);
  await check(p, "loading");
  wait.release();
  await heading(p, "No pending invitations");
  await check(p, "empty");
  await p.route(list, (route) => route.continue({ url: route.request().url() + "&cursor=invalid" }), {
    times: 1,
  });
  await p.reload();
  await button(p, "Copy request ID").waitFor();
  await check(p, "list-error");
  await button(p, "Try again").click();
  await heading(p, "No pending invitations");
  const jon = "jon@acme.dev";
  const ana = "ana@example.org";
  const sam = "sam@example.org";
  const expiring = "lin@example.org";
  await invite(ana, "viewer", admin);
  await invite(sam, "owner");
  await invite(expiring, "admin");
  await invite(jon);
  sql(`UPDATE invitations SET created_at = now()-interval '6 days', expires_at=now()+interval '3 hours' WHERE email='${ana}';
    UPDATE invitations SET created_at = now()-interval '7 days', expires_at=now()+interval '2 minutes' WHERE email='${expiring}'`);
  await p.clock.install();
  await p.goto(members);
  await role(p, "link", "Invitations 4").waitFor();
  await check(p, "members");
  await role(p, "link", "Invitations 4").click();
  await action(p, jon).waitFor();
  await p.clock.fastForward(125000);
  await text(p, "Expired").waitFor();
  await text(p, "Expires soon").waitFor();
  await check(p, "pending");
  const sent = role(p, "columnheader", "Sent");
  assert.equal(await sent.getAttribute("aria-sort"), "descending");
  for (const name of ["Email", "Role", "Invited by", "Expires", "Sent"]) {
    const header = role(p, "columnheader", name);
    await header.click();
    assert.equal(await header.getAttribute("aria-sort"), "ascending");
    await check(p, "sort-" + name.replaceAll(" ", "-").toLowerCase());
  }
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  assert.ok(await inviteButton(p).isDisabled());
  await check(p, "offline");
  await p.context().setOffline(false);
  await role(p, "link", "Activity has each one.").click();
  await p.getByText("Invited member").filter({ visible: true }).first().waitFor();
  await admin.goto(pending);
  await action(admin, sam).waitFor();
  await inviteButton(admin).click();
  await picker(admin).waitFor();
  assert.ok(await confirm(admin, create).isDisabled());
  await check(admin, "invite-empty");
  await emailField(admin).fill("invalid");
  await emailField(admin).blur();
  await admin.locator('input[type="email"][aria-invalid="true"]').waitFor();
  await emailField(admin).fill("ray@example.org");
  await picker(admin).click();
  assert.ok(await role(admin, "option", "Owner").isDisabled());
  await check(admin, "invite-disabled-role", undefined, {
    prepare: async () => {
      if (!(await admin.getByRole("listbox").isVisible())) await picker(admin).click();
    },
  });
  await role(admin, "option", "Developer").click();
  await emailField(admin).fill(jon);
  await emailField(admin).blur();
  await confirm(admin, "Replace invitation").waitFor();
  await check(admin, "invite-duplicate");
  await admin.context().setOffline(true);
  await dialog(admin).getByText("Connection lost.", { exact: true }).waitFor();
  assert.ok(await confirm(admin, "Replace invitation").isDisabled());
  await admin.context().setOffline(false);
  assert.equal(await emailField(admin).inputValue(), jon);
  await emailField(admin).fill(owner);
  await confirm(admin, create).click();
  await text(admin, "This person is already a member.").waitFor();
  await check(admin, "invite-member");
  await confirm(admin, "Cancel").click();
  await admin.locator("tbody tr").first().focus();
  await admin.keyboard.press("ArrowDown");
  await admin.waitForFunction(() =>
    document.activeElement.closest("tr")?.textContent.includes("sam@example.org"),
  );
  await admin.keyboard.press("Shift+F10");
  const restricted = admin.getByRole("menuitem", { name: /Replace link/ });
  await restricted.waitFor();
  assert.ok(await restricted.isDisabled());
  assert.ok(await role(admin, "menuitem", revoke).isEnabled());
  await check(admin, "replace-disabled", undefined, {
    prepare: async () => {
      if (!(await restricted.isVisible())) await action(admin, sam).click();
    },
  });
  await admin.keyboard.press("Escape");
  await admin.getByRole("menu").waitFor({ state: "hidden" });
  await menu(admin, jon, replace);
  await confirm(admin, replace).waitFor();
  await check(admin, "replace");
  await confirm(admin, replace).click();
  await confirm(admin, "Show").waitFor();
  await done(admin);
  await p.goto(pending);
  await role(p, "link", "Members 3").click();
  await form(p, "kai@example.org");
  await confirm(p, create).click();
  await sheet(p, check, async () => {
    const { data } = await api(p, base + "/invitations");
    await remove(data.find((i) => i.email === "kai@example.org").id);
  });
  await action(p, ana).waitFor();
  const { data } = await api(p, base + "/invitations");
  await remove(data.find((i) => i.email === ana).id);
  await menu(p, ana, replace);
  await p.getByText(/This invitation is no longer pending/).waitFor();
  await check(p, "replace-gone");
  await confirm(p, "Close").last().click();
  await menu(p, sam, revoke);
  await confirm(p, revoke).waitFor();
  await check(p, "revoke");
  await confirm(p, revoke).click();
  await text(p, "Revoked the invitation for " + sam).waitFor();
  await p.waitForFunction(
    () => document.activeElement.getAttribute("aria-label") === "Actions for lin@example.org",
  );
  await check(p, "revoked", undefined, {
    prepare: async () => {
      await text(p, "Revoked the invitation for " + sam).waitFor();
    },
  });
  await menu(p, jon, revoke);
  await remove(data.find((i) => i.email === jon).id);
  await confirm(p, revoke).click();
  await p.getByText(/No invitation was revoked/).waitFor();
  await check(p, "revoke-missing");
  await form(p, "casey@example.org");
  await p.route("**/api/v1" + base + "/invitations", lose, { times: 1 });
  await confirm(p, create).click();
  await text(p, "The request got no answer.").waitFor();
  await check(p, "create-unanswered");
  await confirm(p, "Try again").click();
  await confirm(p, replace).waitFor();
  await check(p, "create-not-replayable");
  await confirm(p, replace).click();
  await confirm(p, "Show").waitFor();
  await done(p);
  const app = await api(p, "/me/two-step/authenticator-app", {});
  await api(p, "/me/two-step/authenticator-app/confirm", { code: code(app.key) });
  const requirement = base + "/two-step";
  await api(p, requirement, { required: true, review: (await api(p, requirement)).members.review }, "PUT");
  await p.goto(members);
  await inviteButton(p).click();
  await dialog(p)
    .getByText(/Acme requires/)
    .waitFor();
  await check(p, "invite-two-step");
  await confirm(p, "Cancel").click();
  await api(p, requirement, { required: false }, "PUT");
  await acceptance({ page, check, sql, owner: p, invite, org: org.id });
}
