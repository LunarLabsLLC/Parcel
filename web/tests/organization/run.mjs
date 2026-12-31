import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { chromium, firefox, webkit } from "playwright-core";
import { register, api } from "../auth/steps/fixture.mjs";
import { auditPage } from "../browser/audit.mjs";
import { button, text, role } from "../sharing/fixture.mjs";
const engine = { chromium, firefox, webkit }[process.env.ENGINE ?? "chromium"];
const baseURL = process.env.PARCEL_TEST_URL;
assert.equal(new URL(baseURL).hostname, "localhost");
const captures =
  process.env.PARCEL_SCREENSHOTS && engine === chromium && (await import("../sharing/captures/capture.mjs"));
const browser = await engine.launch({
  executablePath: process.env[engine.name().toUpperCase() + "_PATH"],
  ...(captures && { headless: false, args: ["--hide-scrollbars"] }),
});
const problems = [];
const page = async () => {
  const p = await browser.newPage({
    baseURL,
    reducedMotion: "reduce",
    viewport: { width: 1440, height: 960 },
  });
  p.setDefaultTimeout(12000);
  p.on("pageerror", (err) => problems.push(err.name));
  return p;
};
const p = await page();
const templates = new Set([
  "roles",
  "role-edit",
  "role-viewer",
  "role-project-member",
  "role-box-five",
  "personal-old-secret",
  "account-old-secrets",
  "closed-link-stopped",
  "activity-signed-upload",
  "account-activity-key",
  "role-copy-admin",
  "teams",
  "team-members",
  "team-access",
  "team-add",
  "members",
  "member-projects",
  "member-give",
  "member-remove",
  "project-access",
  "project-give",
  "project-credentials",
  "project-key-create",
  "accounts",
  "account-keys",
  "account-access",
  "account-activity",
  "account-key-create",
  "account-s3-create",
  "account-secret-s3",
  "account-rotate-api",
  "key-lifetime",
  "project-none",
  "account-disable",
  "account-create",
]);
let extended = false;
async function check(label, view = p, audit = view) {
  if (!extended && process.env.EXTENDED === "only") return;
  console.log(label);
  if (process.env.FILTER && !new RegExp(process.env.FILTER).test(label)) return;
  await auditPage(audit, label, problems);
  if (captures) {
    const views = [[1440, 900], ...captures.sizes.slice(1)];
    await captures.capture(
      view,
      label,
      async (page) => {
        const focus = {
          "account-key-limit": /Acme has reached the limit of 10 working/,
          "account-expiry-refused": /A key must expire within/,
          "account-disabled-meanwhile": /This service account is disabled\./,
          "account-s3-create": /A tool has to list with this prefix, or a longer one/,
          "account-s3-refused": /The account cannot delete/,
          "provider-reason": /This is your only way to sign in/,
          "passkeys-member": /Passkeys do not work on/,
          "passkeys-admin": /Passkeys do not work on/,
          "account-lost": /cannot be shown again/,
        }[label];
        if (focus)
          await page
            .getByText(focus)
            .first()
            .evaluate((el) => el.scrollIntoView({ block: "center" }));
        if (label === "account-activity" && page.viewportSize().width <= 390) {
          const row = page.getByRole("button").filter({ hasText: "Uploaded object" });
          assert.ok(
            await row.evaluate(
              (el) =>
                el.scrollWidth <= el.clientWidth &&
                el.querySelector("time").getBoundingClientRect().left >= 0,
            ),
          );
        }
        if (label === "member-give" || label === "member-remove")
          await button(page.getByRole("dialog").last(), "Cancel").click({ trial: true, timeout: 2200 });
        if (
          ["account-keys", "account-old-secrets", "account-ten-keys"].includes(label) &&
          page.viewportSize().width === 1440
        ) {
          assert.equal(
            await page.getByText(/^PCL[A-Z0-9]+$/).evaluate((el) => el.getClientRects().length),
            1,
          );
        }
        if (label.startsWith("account-secret")) await page.mouse.move(0, 0);
        if (label.startsWith("key-lifetime") && label !== "key-lifetime-recent")
          await page
            .getByText("Keys of service accounts", { exact: true })
            .first()
            .evaluate((el) => el.scrollIntoView({ block: "start" }));
        if (label === "account-key-create")
          await page
            .getByText("Who has access", { exact: true })
            .first()
            .evaluate((el) => el.scrollIntoView({ block: "center" }));
        if (label === "role-box-disabled" || label === "role-box-five")
          await page
            .getByText(/You cannot give what|of these permissions yourself/)
            .first()
            .evaluate((el) => el.scrollIntoView({ block: "center" }));
      },
      undefined,
      [...views, ...(templates.has(label) ? [captures.variants[0], captures.variants[2]] : [])],
    );
    if (
      [
        "teams",
        "roles",
        "accounts",
        "members",
        "team-members",
        "team-access",
        "project-access",
        "project-credentials",
        "account-keys",
        "account-old-secrets",
        "account-ten-keys",
        "account-access",
        "account-activity",
      ].includes(label)
    ) {
      const density = await view.evaluate(() => document.documentElement.dataset.density);
      await captures.capture(
        view,
        label + "-compact",
        (page) =>
          page.evaluate(() => {
            document.documentElement.dataset.density = "compact";
          }),
        undefined,
        [views[0]],
      );
      await view.evaluate((density) => {
        document.documentElement.dataset.density = density;
      }, density);
    }
  }
}
const goto = async (path, value) => {
  await p.goto(path);
  if (value) await text(p, value).first().waitFor();
};
const field = (name) => p.getByRole("textbox", { name, exact: true });
const dialog = p.getByRole("dialog");
const option = async (label, value) => {
  const select = p
    .getByText(label, { exact: true })
    .filter({ visible: true })
    .last()
    .locator("..")
    .getByRole("button")
    .first();
  await select.click();
  await role(p, "option", value).click();
};
const menu = async (label, value) => {
  await button(p, label).click();
  await role(p, "menuitem", value).click();
};
const done = async () => {
  await dialog.locator("input[type=checkbox]").press("Space");
  await button(dialog, "Done").click();
  await dialog.waitFor({ state: "hidden" });
};
try {
  const { user } = await register(p, process.env.PARCEL_TEST_SETUP);
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const base = "/orgs/" + org.id;
  const post = (path, data, method) => api(p, base + path, data, method);
  const roles = (await post("/roles")).data;
  const find = (key) => roles.find((r) => r.key === key);
  await post("/api-keys", { name: "Desktop client", scopes: ["org:read"], expires_at: null });
  const project = await post("/projects", { name: "Web assets", slug: "web-assets", description: "" });
  const other = await post("/projects", { name: "Mobile", slug: "mobile", description: "" });
  const bucket = await post("/projects/" + project.id + "/buckets", {
    name: "release-artifacts",
    visibility: "private",
  });
  const roleBody = {
    description: "Publish release artifacts",
    permissions: ["org:read", "project:read", "bucket:read", "object:read", "object:write"],
  };
  const custom = await post("/roles", { ...roleBody, name: "Release bot" });
  const free = await post("/roles", {
    ...roleBody,
    name: "QA engineer",
    description: "Test builds in staging",
  });
  const reserved = await post("/roles", {
    ...roleBody,
    name: "External reviewer",
    description: "Review candidate releases",
  });
  await post("/invitations", { email: "alex@example.test", role_id: reserved.id });
  const people = [];
  for (const [name, key] of [
    ["Jon Abel", "project-member"],
    ["Ada Brandt", "developer"],
    ["Alex Zhang", "viewer"],
    ["Jo Walsh", "developer"],
  ]) {
    const guest = await page();
    const email = name.split(" ")[0].toLowerCase() + "-team@example.test";
    const inv = await post("/invitations", { email, role_id: find(key).id });
    await guest.goto("/login");
    const result = await api(guest, "/auth/register", {
      email,
      name,
      invitation_token: inv.token,
      password: randomUUID(),
    });
    people.push({ guest, id: result.user.id, name });
  }
  const [jon, ada] = people;
  const team = await post("/teams", { name: "Platform", description: "Keep the build tools running" });
  const second = await post("/teams", { name: "Design", description: "Publish design assets" });
  const teamPath = "/teams/" + team.id;
  const account = await post("/service-accounts", {
    name: "ci-release",
    description: "Publish signed releases",
    role_id: custom.id,
  });
  const accountPath = "/service-accounts/" + account.id;
  const stale = await post("/service-accounts", {
    name: "old-importer",
    description: "Import archived builds",
    role_id: find("viewer").id,
  });
  await post("/service-accounts/" + stale.id + "/disable", {});
  await post("/service-accounts", {
    name: "backup-nightly",
    description: "Copy daily snapshots",
    role_id: find("project-member").id,
  });
  const grant = (target, type, id, role_id) =>
    post("/projects/" + target.id + "/access", { holder: { type, id }, role_id });
  const root = "/acme/-",
    rolesPath = root + "/roles",
    teams = root + "/teams",
    accounts = root + "/service-accounts";
  const direct = accounts + "/" + account.id;
  const platform = teams + "/" + team.id;
  const projectPath = "/acme/web-assets/access";
  const ctx = {
    p,
    check,
    page,
    api,
    post,
    org,
    user,
    roles,
    find,
    custom,
    free,
    team,
    second,
    account,
    accountPath,
    people,
    root,
    rolesPath,
    teams,
    accounts,
    direct,
    platform,
    projectPath,
    project,
    other,
    bucket,
    menu,
    option,
    goto,
    field,
    dialog,
  };
  console.log("seeded");
  await goto(rolesPath, "Release bot");
  await check("roles");
  await goto(rolesPath + "/viewer", "Built-in roles cannot be changed.");
  await check("role-viewer");
  await goto(rolesPath + "/project-member", "Built-in roles cannot be changed.");
  await check("role-project-member");
  await goto(rolesPath + "/" + custom.key, "Permissions");
  await check("role-edit");
  const quotas = role(p, "checkbox", "Quotas, Manage");
  const buckets = role(p, "checkbox", "Buckets, Read");
  const uploads = role(p, "link", "Running uploads");
  await buckets.press("Space");
  assert.equal(await uploads.count(), 0);
  await quotas.press("Space");
  assert.equal(await uploads.getAttribute("href"), root + "/usage/uploads");
  await buckets.press("Space");
  assert.equal(await uploads.count(), 0);
  await quotas.press("Space");
  await p.getByRole("checkbox", { name: "Objects, Delete" }).press("Space");
  await p.getByRole("checkbox", { name: "Objects, Write" }).press("Space");
  await button(p, "Save changes").click();
  await dialog.waitFor();
  await check("role-review");
  await post(
    "/roles/" + custom.id,
    { expected_updated_at: custom.updated_at, description: "Publish verified releases" },
    "PATCH",
  );
  await button(dialog, "Save changes").click();
  await text(p, "Not saved. This role changed while you were editing.").waitFor();
  assert(await p.getByRole("checkbox", { name: "Objects, Delete" }).isChecked());
  await check("role-conflict");
  await button(p, "Save changes").click();
  await button(dialog, "Save changes").click();
  await text(p, "Role saved").waitFor();
  await goto(platform, "Nobody is in this team yet.");
  await check("team-empty");
  await button(p, "Add members").click();
  await dialog.getByRole("combobox").click();
  await p.getByRole("option", { name: /Jon Abel/ }).click();
  await button(dialog, "Add member").click();
  await text(p, "Jon Abel").waitFor();
  await check("team-members");
  await menu("Actions for Jon Abel", "Make lead");
  await text(p, "Lead").first().waitFor();
  await check("team-made-lead");
  await goto(platform + "/access", "This team has no access yet, so being in it changes nothing.");
  await check("team-access-empty");
  await button(p, "Give access").click();
  await option("Project", "Web assets");
  await option("Role", "Viewer");
  await check("team-give");
  await button(dialog, "Give access").click();
  await text(p, "Viewer").first().waitFor();
  await check("team-access");
  await grant(other, "member", jon.id, find("viewer").id);
  await grant(project, "member", ada.id, find("viewer").id);
  await grant(project, "service_account", account.id, find("viewer").id);
  await goto(projectPath + "/people", "Platform");
  await check("project-access");
  await goto("/acme/web-assets/activity", "Actor");
  const actor = role(p, "combobox", "Actor");
  await actor.fill("Jon");
  await role(p, "option", "Jon Abel").waitFor();
  await auditPage(p, "activity-actor", problems);
  await p.keyboard.press("Escape");
  await p.getByRole("listbox").waitFor({ state: "hidden" });
  await p.keyboard.press("ArrowDown");
  await p.getByRole("listbox").waitFor();
  await p.keyboard.press("Tab");
  const resource = p.getByRole("button", { name: /Resource type/ });
  assert.ok(await resource.evaluate((el) => el === document.activeElement));
  await goto(root + "/members", "Jon Abel");
  await check("members");
  await role(p, "link", "Jon Abel").click();
  await text(p, "Member ID").waitFor();
  await check("member-projects");
  await goto(teams, "Platform");
  await check("teams");
  await goto(accounts, "ci-release");
  await check("accounts");
  await goto(direct, "This account has no key and can do nothing yet.");
  await check("account-no-keys");
  await button(p, "Create key").click();
  await field("Name").fill("nightly");
  await p.getByRole("checkbox", { name: "Objects, Read", exact: true }).press("Space");
  await p.getByRole("checkbox", { name: "Who has access, Manage teams", exact: true }).press("Space");
  await check("account-key-create");
  await button(p, "Create key").click();
  await button(dialog, "Show").waitFor();
  await check("account-secret-api");
  await p.evaluate(() => history.back());
  await role(p, "heading", "Leave without storing this key?").waitFor();
  await check("account-secret-leave");
  await button(p, "Cancel").click();
  await button(p, "Show").waitFor();
  await done();
  await text(p, "nightly").first().waitFor();
  await button(p, "Create key").click();
  await field("Name").fill("ci-upload");
  await option("Kind", "S3 access key");
  await option("Bucket", "release-artifacts · Web assets");
  await field("Prefix").fill("builds");
  await check("account-s3-prefix");
  await field("Prefix").fill("builds/");
  await p.getByRole("checkbox", { name: "Read objects" }).press("Space");
  assert.equal(await p.getByText(/A tool has to list with this prefix/).count(), 0);
  await p.getByRole("checkbox", { name: "List objects" }).press("Space");
  await p.getByText(/A tool has to list with this prefix, or a longer one/).waitFor();
  await check("account-s3-create");
  await button(p, "Create key").click();
  await button(dialog, "Show").waitFor();
  await check("account-secret-s3");
  await done();
  await text(p, "ci-upload").first().waitFor();
  await check("account-keys");
  await goto(direct + "/access", "Organization role");
  await check("account-access");
  await goto(root + "/security", "Keys of service accounts");
  await check("key-lifetime");
  await field("Longest life").fill("120");
  await button(p, "Save").click();
  await text(p, "Saved").waitFor();
  assert.equal((await post("/service-account-settings")).max_key_lifetime_days, 120);
  extended = true;
  if (process.env.EXTENDED) await (await import("./states.mjs")).states(ctx);
  assert.deepEqual(problems, []);
} catch (e) {
  console.log("failed", new URL(p.url()).pathname, e.message.split("\n").slice(0, 4).join(" ").slice(0, 240));
  console.log(
    e.stack
      .split("\n")
      .filter((line) => line.includes("at ") && line.includes("mjs:"))
      .slice(-3),
  );
  process.exitCode = 1;
} finally {
  await browser.close();
}
