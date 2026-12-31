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
export const action = (p, email) => button(p, "Actions for " + email);
export const confirm = (p, label) => button(dialog(p), label);
export const emailField = (p) => field(dialog(p), "Email address");
const picker = (p) => dialog(p).getByRole("button", { name: /Choose a role/ });
export const menu = async (p, email, label) => {
  await action(p, email).click();
  await role(p, "menuitem", label).click();
};
async function form(p, email) {
  await inviteButton(p).click();
  await emailField(p).fill(email);
  await picker(p).click();
  await role(p, "option", "Developer").click();
}
export async function done(p) {
  await dialog(p).getByRole("checkbox").press("Space");
  await confirm(p, "Done").click();
  await dialog(p).waitFor({ state: "hidden" });
  await p.waitForFunction(() => !!document.activeElement?.closest("#head-actions"));
}

async function sheet(p, check, remove, pwd, list) {
  const modal = dialog(p);
  const refresh = await hold(p, list);
  await confirm(p, create).click();
  await refresh.sent;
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
  await confirm(p, "Hide").click();
  await api(p, "/auth/logout", {});
  refresh.release();
  await text(p, "Your session ended. Sign in to continue.").waitFor();
  await check(p, "link-session-ended");
  await field(dialog(p), "Password").fill(pwd);
  await confirm(p, "Sign in").click();
  await confirm(p, "Show").click();
  assert.equal(await output.textContent(), url);
  await check(p, "link-signed-in");
  await done(p);
}

async function firstLoad(p, check, email) {
  async function delayed(chunk, open) {
    const wait = await hold(p, "**/_app/" + chunk + "-*.js");
    try {
      await open();
      await wait.sent;
      await p.waitForTimeout(500);
      assert.ok(await inviteButton(p).isVisible());
      assert.ok(await role(p, "navigation", "Members").isVisible());
      if (chunk === "Pending") await p.locator('[data-layout="table"]').waitFor();
      else await p.getByRole(chunk === "MemberAccess" ? "table" : "grid").waitFor();
      if (chunk === "InviteMember") assert.equal(await role(p, "status", "Loading").count(), 0);
      await check(p, "loading-" + chunk);
    } finally {
      wait.release();
    }
  }
  await delayed("MemberAccess", () => role(p, "link", "Ada Reid").click());
  await button(p, "Member actions").waitFor();
  await p.goBack();
  await delayed("Pending", () => role(p, "link", "Invitations 4").click());
  await action(p, email).waitFor();
  await delayed("Revoke", () => menu(p, email, revoke));
  await confirm(p, "Cancel").click();
  await delayed("InviteMember", () => inviteButton(p).click());
  await confirm(p, "Cancel").click();
}

async function limits({ p, admin, check, base, invite, join, roles }) {
  const custom = await api(p, base + "/roles", {
    name: "International release coordination team",
    description: "Invite and manage members across release teams.",
    permissions: ["org:read", "member:read", "member:manage"],
  });
  roles.push(custom);
  await admin.goto(pending);
  await form(admin, "finley@example.org");
  const { user } = await api(admin, "/me");
  await api(p, base + "/members/" + user.id, { role_id: custom.id }, "PATCH");
  const denied = admin.waitForResponse((r) => r.status() === 403 && r.url().endsWith("/invitations"));
  await confirm(admin, create).click();
  assert.equal((await (await denied).json()).code, "role_exceeds_your_own");
  await text(admin, "The Developer role has permissions you do not have.").waitFor();
  await check(admin, "create-role-exceeded");
  await confirm(admin, "Cancel").click();
  await admin.reload();
  await admin.getByRole("grid").waitFor();
  assert.equal(await role(admin, "link", "Activity has each one.").count(), 0);
  await check(admin, "pending-no-audit");

  const email = "lena@example.org";
  const { token } = await invite(email);
  await p.goto(pending);
  await menu(p, email, replace);
  await confirm(p, replace).waitFor();
  await join(email, "Lena Ortiz", "developer", token);
  const conflict = p.waitForResponse((r) => r.status() === 409 && r.url().endsWith("/invitations"));
  await confirm(p, replace).click();
  assert.equal((await (await conflict).json()).code, "already_member");
  await text(dialog(p), "This person is already a member.").waitFor();
  assert.match(await dialog(p).innerText(), /Nothing was changed\./);
  assert.deepEqual(await dialog(p).locator(".actions button").allTextContents(), ["Close"]);
  await check(p, "replace-already-member");
  await confirm(p, "Close").last().click();
  return custom;
}

async function longValues({ p, check, invite, join, custom }) {
  const sender = await join("ines@example.org", "Inés Martínez de la Cruz Fernández", "admin");
  const email = "alexandra.montgomery-williams@engineering.example.org";
  await invite(email, custom.key, sender);
  await p.goto(pending);
  await action(p, email).waitFor();
  await check(p, "pending-long");
  await inviteButton(p).click();
  await emailField(p).fill(email);
  await picker(p).click();
  const option = role(p, "option", custom.name);
  await option.waitFor();
  assert.ok(await option.getAttribute("data-divider"));
  await check(p, "invite-custom-role", undefined, {
    prepare: async () => {
      if (!(await option.isVisible())) await picker(p).click();
      await option.scrollIntoViewIfNeeded();
    },
  });
  await option.click();
  await text(dialog(p), custom.description).waitFor();
  await confirm(p, "Replace invitation").waitFor();
  await check(p, "invite-duplicate-long");
  await confirm(p, "Replace invitation").click();
  await confirm(p, "Show").waitFor();
  await check(p, "link-long");
  await done(p);
  for (const label of [replace, revoke]) {
    await menu(p, email, label);
    await confirm(p, label).waitFor();
    await check(p, label === replace ? "replace-long" : "revoke-long");
    await confirm(p, "Cancel").click();
  }
  for (let i = 1; i <= 32; i++) await invite("reviewer" + i + "@example.org", "viewer");
  await p.reload();
  await action(p, email).waitFor();
  await check(p, "pending-scrolled", undefined, {
    prepare: async () => {
      await action(p, email).scrollIntoViewIfNeeded();
      assert.ok(await p.locator(".table-scroll").evaluate((el) => el.scrollTop > 0));
    },
  });
}

async function sharedControls(p, check) {
  await p.goto("/acme/-/roles");
  await action(p, "Developer").waitFor();
  await check(p, "roles-menu", undefined, {
    prepare: async () => {
      if (await p.getByRole("menu").isVisible()) await p.keyboard.press("Escape");
      await action(p, "Developer").press("Shift+F10");
      await role(p, "menuitem", "Duplicate").waitFor();
    },
  });
  await p.goto("/admin/organizations");
  const state = p.locator('.toolbar button[aria-haspopup="listbox"]');
  await state.waitFor();
  await check(p, "organizations-state", undefined, {
    prepare: async () => {
      if (!(await p.getByRole("listbox").isVisible())) await state.click();
      await p.getByRole("listbox").waitFor();
    },
  });
  await p.keyboard.press("Escape");
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor();
  await check(p, "organizations-menu", undefined, {
    prepare: async () => {
      if (await p.getByRole("menu").isVisible()) await p.keyboard.press("Escape");
      await action(p, "Acme").press("Shift+F10");
      await text(p.getByRole("menu"), "Connection lost.").first().waitFor();
    },
  });
  await p.context().setOffline(false);
}

export async function run({ page, setup, sql, check, captures }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const base = "/orgs/" + org.id;
  const roles = (await api(p, base + "/roles")).data;
  const invite = (email, key = "developer", sender = p) =>
    api(sender, base + "/invitations", {
      email,
      role_id: roles.find((r) => r.key === key).id,
    });
  const remove = (id) => api(p, base + "/invitations/" + id, undefined, "DELETE");
  const join = async (email, name, key, issued) => {
    const person = await page();
    await person.goto("/login");
    const token = issued ?? (await invite(email, key)).token;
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
    UPDATE invitations SET created_at = now()-interval '7 days', expires_at=now()+interval '30 minutes' WHERE email='${expiring}'`);
  await p.clock.install();
  await p.goto(members);
  await role(p, "link", "Invitations 4").waitFor();
  await check(p, "members");
  if (captures) await firstLoad(p, check, jon);
  else await role(p, "link", "Invitations 4").click();
  await action(p, jon).waitFor();
  await p.clock.fastForward(1805000);
  await text(p, "Expired").waitFor();
  await text(p, "Expires soon").waitFor();
  await check(p, "pending", undefined, {
    prepare: async () => {
      const cell = text(p, "Expires soon").locator("..");
      const fits = await cell.evaluate(
        (el) =>
          el.parentElement.scrollWidth <= el.parentElement.clientWidth &&
          (el.closest("table").clientWidth <= 680 ||
            Math.abs(el.firstChild.offsetTop - el.lastChild.offsetTop) <= 1),
      );
      assert.ok(fits, "Expiry fits at " + p.viewportSize().width);
      if (await role(p, "columnheader", "Role").isVisible()) {
        const email = await role(p, "columnheader", "Email").boundingBox();
        const expires = await role(p, "columnheader", "Expires").boundingBox();
        assert.ok(email.width > expires.width, "Email is wider than Expires at " + p.viewportSize().width);
      }
    },
  });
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
      const list = await admin.locator(".popup:has([role=listbox])").boundingBox();
      assert.ok(list.width >= (await admin.locator("button[aria-haspopup=listbox]").boundingBox()).width - 1);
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
  for (const keyboard of [true, false]) {
    await check(admin, keyboard ? "replace-disabled" : "replace-disabled-button", undefined, {
      prepare: async () => {
        if (await restricted.isVisible()) {
          await admin.keyboard.press("Escape");
          await restricted.waitFor({ state: "hidden" });
        }
        const trigger = action(admin, sam);
        const box = await trigger.boundingBox();
        if (keyboard) await admin.getByRole("row").filter({ has: trigger }).press("Shift+F10");
        else await trigger.click();
        await restricted.waitFor();
        await admin.waitForFunction(
          (right) =>
            Math.abs(
              document.querySelector(".popup:has([role=menu])").getBoundingClientRect().right - right,
            ) <= 1,
          box.x + box.width,
        );
      },
    });
    if (await restricted.isVisible()) await admin.keyboard.press("Escape");
    await admin.getByRole("menu").waitFor({ state: "hidden" });
  }
  await admin.mouse.move(0, 0);
  await admin.keyboard.press("Escape");
  await menu(admin, jon, replace);
  await confirm(admin, replace).waitFor();
  await check(admin, "replace");
  await confirm(admin, replace).click();
  await confirm(admin, "Show").waitFor();
  await done(admin);
  await p.goto(pending);
  await role(p, "link", "Members 3").click();
  await form(p, "kai@example.org");
  await sheet(
    p,
    check,
    async () => {
      const { data } = await api(p, base + "/invitations");
      await remove(data.find((i) => i.email === "kai@example.org").id);
    },
    pwd,
    list,
  );
  await action(p, ana).waitFor();
  const { data } = await api(p, base + "/invitations");
  await remove(data.find((i) => i.email === ana).id);
  await menu(p, ana, replace);
  await heading(p, "This invitation is no longer pending");
  await text(dialog(p), "It was accepted or revoked, or it expired.").waitFor();
  await check(p, "replace-gone");
  await confirm(p, "Close").last().click();
  await menu(p, sam, revoke);
  await confirm(p, revoke).waitFor();
  await check(p, "revoke");
  const revokeWait = await hold(p, "**/api/v1" + base + "/invitations/*");
  const width = (await confirm(p, revoke).boundingBox()).width;
  await confirm(p, revoke).click();
  await revokeWait.sent;
  assert.equal((await dialog(p).locator("button[data-pending]").boundingBox()).width, width);
  assert.ok(await confirm(p, "Cancel").isDisabled());
  await check(p, "revoke-pending");
  revokeWait.release();
  await text(p, "Revoked the invitation for " + sam).waitFor();
  await p.waitForFunction(
    () => document.activeElement.getAttribute("aria-label") === "Actions for lin@example.org",
  );
  await check(p, "revoked", undefined, {
    prepare: async () => {
      await text(p, "Revoked the invitation for " + sam).waitFor();
    },
  });
  await p.clock.fastForward(4000);
  await menu(p, jon, revoke);
  await remove(data.find((i) => i.email === jon).id);
  await confirm(p, revoke).click();
  await p.getByText(/No invitation was revoked/).waitFor();
  await check(p, "revoke-missing");
  await role(p, "link", "Activity has each one.").click();
  await p.waitForURL("**/acme/-/activity?resource_type=invitation");
  for (const event of ["Invited member", "Revoked invitation"])
    await p.getByText(event).filter({ visible: true }).first().waitFor();
  await check(p, "activity");
  await p.goto(pending);
  await form(p, "casey@example.org");
  await p.route("**/api/v1" + base + "/invitations", lose, { times: 1 });
  await confirm(p, create).click();
  await text(p, "The request got no answer.").waitFor();
  await p.clock.fastForward(4000);
  await dialog(p).locator("button[type=submit]:enabled").waitFor();
  assert.ok(await confirm(p, "Try again").isEnabled());
  await check(p, "create-unanswered");
  await confirm(p, "Try again").click();
  await confirm(p, replace).waitFor();
  await check(p, "create-not-replayable");
  await confirm(p, replace).click();
  await confirm(p, "Show").waitFor();
  await done(p);
  const custom = await limits({ p, admin, check, base, invite, join, roles });
  if (captures) {
    await longValues({ p, check, invite, join, custom });
    await sharedControls(p, check);
  }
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
