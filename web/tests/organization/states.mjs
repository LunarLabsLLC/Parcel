import { randomUUID } from "node:crypto";
import assert from "node:assert/strict";
import { button, role, text } from "../sharing/fixture.mjs";
export async function states(ctx) {
  const {
    p,
    check,
    api,
    post,
    org,
    user,
    find,
    custom,
    free,
    team,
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
    menu,
    option,
    goto,
    field,
    dialog,
  } = ctx;
  const errors = [];
  const me = await api(p, "/me");
  const membership = me.organizations.find((m) => m.organization.id === org.id);
  const all = membership.permissions;
  const members = (await post("/members")).data;
  const teamMembers = (await post("/teams/" + team.id + "/members")).data;
  const projectAccess = await post("/projects/" + project.id + "/access");
  const serviceKeys = await post(accountPath + "/keys");
  const s3Keys = await post(accountPath + "/s3-keys");
  const [key] = serviceKeys.data,
    [s3] = s3Keys.data;
  const [jon, ada] = people;
  const base = "/orgs/" + org.id;
  const now = new Date().toISOString();
  const later = (n) => new Date(Date.now() + n * 86400000).toISOString();
  const limited = ["org:read", "member:read"];
  const list = (data) => ({ data, next_cursor: null });
  const answer = (path, json) =>
    p.route("**/api/v1" + base + path + "*", (r) =>
      r.request().method() === "GET" ? r.fulfill({ json }) : r.fallback(),
    );
  const as = (permissions, role = membership.role) =>
    p.route("**/api/v1/me", (r) =>
      r.fulfill({
        json: {
          ...me,
          organizations: me.organizations.map((m) => (m === membership ? { ...m, permissions, role } : m)),
        },
      }),
    );
  const refuse = (path, code, detail, status = 403, errors = undefined) =>
    p.route("**/api/v1" + base + path, (r) =>
      r.request().method() === "GET"
        ? r.fallback()
        : r.fulfill({
            status,
            json: { code, title: "Request refused", detail, status, request_id: randomUUID(), errors },
          }),
    );
  const exceeds = (path) =>
    refuse(path, "role_exceeds_your_own", "The Admin role has permissions you do not have.");
  const limit = (path, what) =>
    refuse(path, "limit_reached", "Acme has reached the limit of " + what + ".", 409);
  const fill = async (fieldName, value) => field(fieldName).fill(value);
  const click = async (name, where = p) => button(where, name).click();
  const modal = async (name) => {
    await dialog.waitFor();
    await check(name);
  };
  const wait = async (t) => text(p, t).first().waitFor();
  const select = async (name) => {
    await dialog.getByRole("combobox").click();
    await p
      .getByRole("option", { name: new RegExp(name) })
      .first()
      .click();
  };
  const rowMenu = async (name, action) => {
    await p
      .getByRole("row")
      .filter({ hasText: name })
      .first()
      .getByRole("button", { name: /Actions for/ })
      .click();
    await role(p, "menuitem", action).click();
  };
  const person = async (id) => goto(root + "/members?member=" + id, "Member ID");
  const access = "/projects/" + project.id + "/access";
  const own = async () => as(all, custom);
  const roleUrl = rolesPath + "/" + custom.key;
  const checked = async (name) => p.getByRole("checkbox", { name, exact: true }).press("Space");
  const section = async (label, run) => {
    if (process.env.SECTION && !new RegExp(process.env.SECTION).test(label)) return;
    await p.unrouteAll({ behavior: "wait" });
    console.log("case", label);
    try {
      await run();
    } catch (e) {
      console.log(
        "FAIL",
        label,
        e.message.split("\n").slice(0, 3).join(" ").slice(0, 220),
        e.stack
          .split("\n")
          .filter((l) => l.includes("states.mjs:"))
          .slice(0, 2),
      );
      errors.push(label);
    }
  };
  await section("roles-limited", async () => {
    await as([...limited, "role:manage", "project:read", "bucket:read", "object:read", "object:write"]);
    await goto(rolesPath + "/" + free.key, "Permissions");
    await check("role-box-disabled");
    await goto(roleUrl, "This role has permissions you do not have, so you cannot change it.");
    await check("role-read-only");
    await goto(rolesPath + "/create?from=" + find("admin").id, "Permissions");
    await check("role-copy-admin");
  });
  await section("roles-review", async () => {
    await own();
    await exceeds("/roles/" + custom.id);
    await goto(roleUrl, "Permissions");
    await checked("Objects, Delete");
    await checked("Buckets, Update");
    await click("Save changes");
    await modal("role-review-own");
    await click("Save changes", dialog);
    await wait("The Admin role has permissions you do not have.");
    await check("role-review-refused");
  });
  await section("roles-delete", async () => {
    for (const [r, label] of [
      [free, "unused"],
      [custom, "in-use"],
    ]) {
      await goto(rolesPath + "/" + r.key, "Permissions");
      await click("Delete role");
      await modal("role-delete-" + label);
    }
  });
  await section("roles-errors", async () => {
    await goto(rolesPath + "/create", "Permissions");
    await fill("Name", custom.name);
    await click("Create role");
    await wait("A role with this name exists.");
    await check("role-taken");
    await limit("/roles", "50 custom roles");
    await fill("Name", "Support");
    await click("Create role");
    await wait("Acme has reached the limit of 50 custom roles.");
    await check("role-limit");
    await refuse("/roles", "unavailable", "Request timed out.", 503);
    await click("Create role");
    await p.getByText(/Parcel got no answer/).waitFor();
    await check("role-no-answer");
  });
  await section("team-lists", async () => {
    await goto(teams + "?q=Archive", "Clear filter");
    await check("teams-filter");
    await answer("/teams", list([]));
    await goto(teams, "No teams yet");
    await check("teams-empty");
    await limit("/teams", "100 teams");
    await click("Create team");
    await fill("Name", "Release engineering");
    await click("Create team", dialog);
    await wait("Acme has reached the limit of 100 teams.");
    await check("team-limit");
  });
  await section("team-add", async () => {
    await exceeds("/teams/" + team.id + "/members/*");
    await goto(platform, "Lead");
    await click("Add members");
    for (const m of people.slice(1)) await select(m.name);
    await modal("team-add");
    await click("Add members", dialog);
    await wait("The Admin role has permissions you do not have.");
    await check("team-add-refused");
  });
  await section("team-access", async () => {
    await goto(platform + "/access", "Web assets");
    await rowMenu("Web assets", "Remove access");
    await modal("team-remove-access");
    await goto(platform, "Lead");
    await menu("Team actions", "Delete team");
    await modal("team-delete");
  });
  await section("team-reader", async () => {
    await as(limited);
    await goto(platform, "Lead");
    await check("team-read-only");
  });
  await section("team-large", async () => {
    const more = Array.from({ length: 99 }, (_, i) => ({
      user_id: randomUUID(),
      name: i ? "Team member " + i : "Ada Brandt",
      email: "team" + i + "@example.test",
      lead: i === 0,
      added_at: now,
    }));
    await answer("/teams/" + team.id, { ...team, member_count: 112 });
    await answer("/teams/" + team.id + "/members", { data: [...teamMembers, ...more], next_cursor: "next" });
    await goto(platform, "Load more");
    await check("team-two-leads");
  });
  await section("team-lead", async () => {
    const mine = { ...team, you_lead: true, member_count: 2 };
    await as(limited);
    await answer("/teams/" + team.id, mine);
    await answer(
      "/teams/" + team.id + "/members",
      list([
        { user_id: user.id, name: user.name, email: user.email, lead: true, added_at: now },
        ...teamMembers,
      ]),
    );
    await goto(platform, "Lead");
    await click("Team actions");
    await role(p, "menuitem", "Edit details").waitFor();
    await check("team-lead");
    await p.keyboard.press("Escape");
    await menu("Actions for " + user.name, "Step down as lead");
    await modal("team-step-down");
    await click("Cancel", dialog);
    await menu("Actions for " + user.name, "Leave team");
    await modal("team-leave");
  });
  await section("team-lead-id", async () => {
    await as(["org:read"]);
    await answer("/teams", list([{ ...team, you_lead: true }]));
    await answer("/teams/" + team.id, { ...team, you_lead: true });
    await goto(teams, "You lead");
    await check("teams-lead");
    await goto(platform, "Lead");
    await click("Add members");
    await fill("Member ID", ada.id);
    await modal("team-member-id");
  });
  await section("team-undo", async () => {
    await post("/teams/" + team.id + "/members/" + ada.id, undefined, "PUT");
    await goto(platform, "Lead");
    await menu("Actions for Ada Brandt", "Remove from team");
    await wait("Undo");
    await check("team-removed");
    await click("Undo");
    await wait("Change undone");
  });
  await section("member-sources", async () => {
    const accessRows = [project, other, project].map((proj, i) => ({
      id: randomUUID(),
      project: proj,
      team: i === 2 ? null : { id: team.id, name: "Platform" },
      role: find(i === 2 ? "developer" : "viewer"),
      created_at: now,
    }));
    await answer("/members/" + ada.id + "/access", {
      role: find("developer"),
      data: accessRows,
      next_cursor: "next",
    });
    await person(ada.id);
    await option("What they can do in a project", "Web assets");
    await check("member-sources");
    await click("Give access");
    await modal("member-give");
  });
  await section("member-empty", async () => {
    await answer("/members/" + jon.id + "/access", { role: find("project-member"), ...list([]) });
    await person(jon.id);
    await check("member-no-projects");
    await click("Remove from organization");
    await modal("member-remove");
  });
  await section("member-shut", async () => {
    await answer(
      "/members",
      list(members.map((m) => (m.user_id === ada.id ? { ...m, two_step: "shut_out" } : m))),
    );
    await person(ada.id);
    await check("member-shut-out");
  });
  await section("member-own", async () => {
    await person(user.id);
    await check("member-self");
    await option("Organization role", "Developer");
    await wait("An organization needs at least one owner.");
    await check("member-last-owner");
  });
  await section("member-change", async () => {
    let release;
    const gate = new Promise((resolve) => {
      release = resolve;
    });
    await p.route("**/api/v1" + base + "/members/" + ada.id, async (r) => {
      await gate;
      await r.fulfill({
        status: 403,
        json: {
          title: "The Admin role has permissions you do not have.",
          code: "role_exceeds_your_own",
          status: 403,
        },
      });
    });
    await person(ada.id);
    await option("Organization role", "Admin");
    try {
      await wait("Changing role");
      await check("member-pending");
    } finally {
      release();
    }
    await wait("The Admin role has permissions you do not have.");
    await check("member-refused");
  });
  await section("project-keys", async () => {
    await goto(projectPath);
    await p.getByText(/on each account’s page/).waitFor();
    await check("project-credentials");
  });
  await section("project-self", async () => {
    await answer(
      access,
      list([
        ...projectAccess.data,
        {
          id: randomUUID(),
          holder: { type: "member", id: user.id, name: user.name },
          role: find("developer"),
          created_at: now,
        },
      ]),
    );
    await goto(projectPath + "/people", user.name);
    await p
      .getByRole("row")
      .filter({ hasText: user.name })
      .first()
      .getByRole("button", { name: /Actions for/ })
      .click();
    await role(p, "menuitem", "Remove access").waitFor();
    assert.equal(await role(p, "menuitem", "Change role").count(), 0);
    await check("project-self");
  });
  await section("project-empty", async () => {
    await answer(access, list([]));
    await goto(projectPath + "/people", "Nobody was given access to Web assets alone.");
    await check("project-empty");
  });
  const projectAs = async (permissions) => answer("/projects", list([{ ...project, permissions }]));
  await section("project-read", async () => {
    await projectAs(["project:read", "member:read"]);
    await goto(projectPath + "/people", "Platform");
    await check("project-reader");
  });
  await section("project-no-directory", async () => {
    await as(["org:read", "project:read"]);
    await projectAs(["project:read", "project:grant"]);
    await goto(projectPath + "/people", "Platform");
    await click("Give access");
    await modal("project-give-no-directory");
  });
  await section("project-give", async () => {
    await projectAs([...find("viewer").permissions, "project:grant", "member:read"]);
    await refuse(access, "access_exists", "This team already has access to this project.", 409);
    await goto(projectPath + "/people", "Platform");
    await click("Give access");
    await select("Design");
    await text(dialog, "Choose a role").first().click();
    await role(p, "option", "Viewer").waitFor();
    assert.equal(await role(p, "option", "Owner").count(), 0);
    assert.equal(await role(p, "option", "Project Member").count(), 0);
    await check("project-give");
    await role(p, "option", "Viewer").click();
    await click("Give access", dialog);
    await wait("This team already has access to this project.");
    await check("project-access-exists");
  });
  await section("project-missing", async () => {
    await as(["org:read"], find("project-member"));
    await answer("/projects", list([]));
    await goto("/?org=acme", "No project is open to you in Acme");
    await check("project-none");
    await goto("/acme/missing", "This does not exist, or you do not have access to it.");
    await check("project-missing");
  });
  await section("account-create", async () => {
    await limit("/service-accounts", "100 service accounts");
    await goto(accounts, "ci-release");
    await click("Create service account");
    await fill("Name", "archive-uploader");
    await option("Organization role", "Viewer");
    await modal("account-create");
    await click("Create service account", dialog);
    await wait("Acme has reached the limit of 100 service accounts.");
    await check("account-limit");
  });
  await section("account-rotate", async () => {
    for (const [k, label] of [
      [key, "api"],
      [s3, "s3"],
    ]) {
      await goto(direct, k.name);
      await rowMenu(k.name, "Rotate");
      await modal("account-rotate-" + label);
      await click("Rotate", dialog);
      await button(dialog, "Show").waitFor();
      await check("account-secret-rotate-" + label);
      await dialog.locator("input[type=checkbox]").press("Space");
      await click("Done", dialog);
      await dialog.waitFor({ state: "hidden" });
    }
    await rowMenu(key.name, "Revoke");
    await modal("account-revoke");
  });
  await section("account-disabled", async () => {
    await goto(direct, "ci-upload");
    await menu("Service account actions", "Disable");
    await modal("account-disable");
    await click("Disable", dialog);
    await dialog.waitFor({ state: "hidden" });
    await wait("Stopped");
    await check("account-disabled");
    await menu("Service account actions", "Enable");
    await modal("account-enable");
    await exceeds(accountPath + "/enable");
    await click("Enable", dialog);
    await wait("The Admin role has permissions you do not have.");
    await check("account-enable-refused");
    await post(accountPath + "/enable", {});
    await goto(direct, "ci-upload");
    await menu("Service account actions", "Delete");
    await fill("Type ci-release to confirm", account.name);
    await modal("account-delete");
  });
  await section("account-reader", async () => {
    await as(limited);
    await goto(direct, "ci-release");
    await check("account-read-only");
    await goto(root + "/security", "Keys of service accounts");
    await check("key-lifetime-reader");
  });
  await section("account-notices", async () => {
    let through = "";
    const notices = [key, s3].map((k, i) => ({
      kind: i ? "s3_key" : "api_key",
      key: { id: k.id, name: k.name },
      service_account: { id: account.id, name: account.name },
      expires_at: later(i ? 3 : 14),
      noticed_at: now.replace("Z", i ? "123Z" : "456Z"),
      seen: false,
    }));
    await p.route("**/api/v1" + base + "/key-notices*", (r) =>
      r.fulfill({
        json: { data: notices.map((n) => ({ ...n, seen: !!through })), next_cursor: through ? null : "next" },
      }),
    );
    await p.route("**/api/v1" + base + "/key-notices/seen", (r) => {
      through = r.request().postDataJSON().through;
      return r.fulfill({ status: 204 });
    });
    await goto(accounts, "Mark as seen");
    await check("account-notices");
    await click("Mark as seen");
    await wait("Marked as seen");
    assert.equal(through, notices[0].noticed_at);
    await button(p, "Mark as seen").waitFor({ state: "hidden" });
    await check("account-notices-seen");
  });
  await section("account-rotate-refused", async () => {
    for (const [k, c, detail, label] of [
      [
        key,
        "scopes_exceed_your_own",
        "This key has scopes that you do not have yourself. Make a new key.",
        "notice-refused",
      ],
      [s3, "s3_key_revoked", "A revoked key cannot be rotated.", "s3-revoked"],
    ]) {
      await refuse(accountPath + "/*/" + k.id + "/rotate", c, detail, k === s3 ? 409 : 403);
      await as(k === s3 ? ["org:read", "service_account:manage"] : [...limited, "service_account:manage"]);
      await answer(
        "/key-notices",
        list([
          {
            kind: k === s3 ? "s3_key" : "api_key",
            key: { id: k.id, name: k.name },
            service_account: { id: account.id, name: account.name },
            expires_at: later(3),
            noticed_at: now,
            seen: false,
          },
        ]),
      );
      await goto(accounts, "Mark as seen");
      await click("Rotate");
      await click("Rotate", dialog);
      await wait(detail);
      await check("account-" + label);
    }
  });
  await section("account-keys-limit", async () => {
    await answer(
      accountPath + "/keys",
      list([
        key,
        ...Array.from({ length: 9 }, (_, i) => ({ ...key, id: randomUUID(), name: "release-" + (i + 1) })),
      ]),
    );
    await goto(direct, "release-7");
    await check("account-ten-keys");
    await limit(accountPath + "/keys", "10 working API keys");
    await click("Create key");
    await fill("Name", "nightly-upload");
    await checked("object:read");
    await click("Create key");
    await wait("Acme has reached the limit of 10 working API keys.");
    await check("account-key-limit");
  });
  await section("account-key-errors", async () => {
    const createPath = direct + "/keys/create";
    await goto(createPath, "Key expires");
    await fill("Name", "release-tool");
    await checked("object:read");
    await text(p, "90 days").first().click();
    await p.getByRole("option", { name: /120 days/ }).waitFor();
    await check("account-key-life");
    await p.keyboard.press("Escape");
    await refuse(accountPath + "/keys", "validation_failed", "Check the key life.", 422, [
      { field: "expires_at", detail: "A key must expire within 60 days." },
    ]);
    await click("Create key");
    await p
      .getByText(/A key must expire within/)
      .first()
      .waitFor();
    await check("account-expiry-refused");
    await refuse(accountPath + "/keys", "service_account_disabled", "This service account is disabled.", 409);
    await option("Key expires", "30 days");
    await click("Create key");
    await wait("This service account is disabled.");
    await check("account-disabled-meanwhile");
    await goto(createPath, "Key expires");
    await fill("Name", "ci-upload");
    await option("Kind", "S3 access key");
    await option("Bucket", "release-artifacts · Web assets");
    await fill("Prefix", "builds/");
    await checked("Delete objects");
    await refuse(accountPath + "/s3-keys", "validation_failed", "Check the scopes.", 422, [
      { field: "scopes", detail: "The account cannot delete objects in this project." },
    ]);
    await click("Create key");
    await p
      .getByText(/The account cannot delete/)
      .first()
      .waitFor();
    await check("account-s3-refused");
  });
  await section("key-lifetime", async () => {
    await goto(root + "/security", "Keys of service accounts");
    await fill("Longest life", "367");
    await check("key-lifetime-invalid");
    await fill("Longest life", "180");
    await check("key-lifetime-edit");
    await refuse("/service-account-settings", "recent_sign_in_required", "Sign in again.");
    await click("Save");
    await modal("key-lifetime-recent");
  });
  assert.deepEqual(errors, []);
}
