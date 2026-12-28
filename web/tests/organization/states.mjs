import { randomUUID } from "node:crypto";
import assert from "node:assert/strict";
import { security, setupApp } from "../auth/steps/fixture.mjs";
import { fail } from "../auth/steps/states.mjs";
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
  const team = await post("/teams/" + ctx.team.id);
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
  for (const [name, url, endpoint, ready] of [
    ["roles", rolesPath, "/roles", "Release bot"],
    ["teams", teams, "/teams", "Platform"],
    ["accounts", accounts, "/service-accounts", "ci-release"],
  ]) {
    await section(name + "-network", async () => {
      let release;
      const hold = new Promise((r) => {
        release = r;
      });
      await p.route("**/api/v1" + base + endpoint + "*", async (r) => {
        await hold;
        await r.continue();
      });
      try {
        await goto(url);
        await p.getByRole("status", { name: "Loading" }).first().waitFor();
        await check(name + "-loading");
      } finally {
        release();
      }
      await wait(ready);
      await p.context().setOffline(true);
      try {
        await p
          .getByText(/Connection lost/)
          .first()
          .waitFor();
        await check(name + "-offline");
      } finally {
        await p.context().setOffline(false);
      }
    });
    for (const [status, state] of [
      [500, "error"],
      [403, "denied"],
    ]) {
      await section(name + "-" + state, async () => {
        await p.route("**/api/v1" + base + endpoint + "*", (r) =>
          r.fulfill({
            status,
            json: {
              status,
              title: "Request refused",
              detail: "Request refused",
              code: status === 403 ? "permission_denied" : "internal_error",
              request_id: randomUUID(),
            },
          }),
        );
        await goto(url, status === 403 ? "Permission required" : "Parcel could not finish this request.");
        await check(name + "-" + state);
      });
    }
  }
  await section("roles-list", async () => {
    await goto(rolesPath + "?q=Release", "Release bot");
    await check("roles-filter");
    await goto(rolesPath + "?q=Support", "Clear filter");
    await check("roles-filter-empty");
    await answer("/roles", list(ctx.roles));
    await goto(rolesPath, "No custom roles yet. A custom role gives exactly the permissions you tick.");
    await check("roles-built-in");
    await goto(roleUrl, "Back to Roles");
    await check("role-deleted");
  });
  await section("role-team", async () => {
    const assigned = { ...free, assigned: 1, holders: { ...free.holders, teams: 1 } };
    await answer("/roles", list([...ctx.roles, assigned]));
    await goto(rolesPath + "/" + free.key, "Permissions");
    await click("Delete role");
    await wait("1 team has it. Give them another role first.");
  });
  await section("roles-hidden", async () => {
    await as([...limited, "role:manage"]);
    await answer("/roles", list([...ctx.roles, { ...free, permissions: ["org:read"] }]));
    await refuse("/roles/" + free.id, "role_in_use", "This role is in use.", 409);
    await goto(rolesPath + "/" + free.key, "Permissions");
    await click("Delete role");
    await click("Delete role", dialog);
    await wait("You cannot see who has it. An owner of Acme can.");
    assert.equal(await button(dialog, "Delete role").count(), 0);
    assert.equal(await dialog.getByText(/Nobody has it/).count(), 0);
    await check("role-hidden-holder");
  });
  await section("roles-five", async () => {
    await as(
      all.filter(
        (perm) =>
          !["object:delete", "project:delete", "bucket:delete", "project:create", "object:write"].includes(
            perm,
          ),
      ),
    );
    await goto(rolesPath + "/create", "Permissions");
    await p.getByText(/You cannot give what/).waitFor();
    await check("role-box-five");
  });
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
      if (label === "in-use") await wait("1 service account has it. Give it another role first.");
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
  const readError = (path, status = 500) =>
    p.route("**/api/v1" + base + path + "*", (r) =>
      r.fulfill({
        status,
        json: {
          status,
          title: "Request failed",
          code: status === 404 ? "not_found" : "internal_error",
          request_id: randomUUID(),
        },
      }),
    );
  for (const [kind, path, url, name] of [
    ["team", "/teams", teams, team.name],
    ["service account", "/service-accounts", accounts, account.name],
  ]) {
    const label = kind === "team" ? "team" : "account";
    await section(label + "-taken", async () => {
      await goto(url, name);
      await click("Create " + kind);
      await fill("Name", name);
      if (kind === "service account") await option("Organization role", "Viewer");
      await click("Create " + kind, dialog);
      await wait("A " + kind + " with this name exists.");
      await check(label + "-taken");
    });
    await section(label + "-deleted", async () => {
      const t = kind === "team";
      await readError(path + "/" + (t ? team.id : account.id), 404);
      await goto(t ? platform : direct, "Resource unavailable");
      await check(label + "-deleted");
    });
  }
  const teamPath = "/teams/" + team.id;
  await section("team-tab-error", async () => {
    await readError(teamPath + "/members");
    await goto(platform, "Parcel could not finish this request.");
    await check("team-tab-error");
  });
  await section("team-full", async () => {
    const message = "Platform has 500 members, the most Parcel allows.";
    await refuse(teamPath + "/members/*", "limit_reached", message, 409);
    await goto(platform, "Lead");
    await click("Add members");
    await select(ada.name);
    await click("Add member", dialog);
    await wait(message);
    await check("team-full");
  });
  await section("team-gone", async () => {
    await refuse(teamPath + "/members/*", "not_found", "Member not found.", 404);
    await goto(platform, "Lead");
    await answer(teamPath + "/members", list([]));
    await menu("Actions for " + jon.name, "Remove from team");
    await wait(jon.name + " is no longer a member of Acme.");
    await wait("Nobody is in this team yet.");
    await check("team-member-gone");
  });
  await section("team-stopped", async () => {
    const message = "You no longer lead this team.";
    const mine = { ...team, you_lead: true, member_count: 2 };
    await as(limited);
    await answer(teamPath, mine);
    const people = [
      { user_id: user.id, name: user.name, email: user.email, lead: true, added_at: now },
      { ...teamMembers[0], lead: false },
    ];
    await answer(teamPath + "/members", list(people));
    await goto(platform, "Lead");
    await refuse(teamPath + "/members/*", "permission_denied", message);
    mine.you_lead = false;
    people[0].lead = false;
    await menu("Actions for " + jon.name, "Remove from team");
    await wait(message);
    await button(p, "Add members").waitFor({ state: "hidden" });
    await check("team-stopped");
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
    await click("Add 3 members", dialog);
    await wait("The Admin role has permissions you do not have.");
    await check("team-add-refused");
  });
  await section("team-access", async () => {
    await goto(platform + "/access", "Web assets");
    await rowMenu("Web assets", "Remove access");
    await role(p, "heading", 'Remove Platform\'s access to "Web assets"?').waitFor();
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
    const first = "Robin Cam Lou Max Evelyn Nadia Leo Emil Sky Noah Rowan Asa".split(" ");
    const last = "Everett Martin Wu Lee Torres Smith Gold Jones Simon Hay".split(" ");
    const more = Array.from({ length: 112 - teamMembers.length }, (_, i) => ({
      user_id: randomUUID(),
      name: first[i % first.length] + " " + last[Math.floor(i / first.length)],
      email: "team" + i + "@example.test",
      lead: i === 109,
      added_at: now,
    }));
    await answer("/teams/" + team.id, { ...team, member_count: 112 });
    const rows = [...teamMembers, ...more];
    await p.route("**/api/v1" + base + "/teams/" + team.id + "/members*", (r) =>
      r.fulfill({
        json: new URL(r.request().url()).searchParams.has("cursor")
          ? list(rows.slice(100))
          : { data: rows.slice(0, 100), next_cursor: "next" },
      }),
    );
    await goto(platform);
    await p.getByRole("row").filter({ hasText: more[109].name }).first().waitFor();
    assert.equal(await p.getByRole("table", { name: "Members" }).getByRole("row").count(), 113);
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
    await p
      .getByText(/access to 1 project/)
      .first()
      .waitFor();
    await click("Team actions");
    await role(p, "menuitem", "Edit details").waitFor();
    await check("team-lead");
    await p.keyboard.press("Escape");
    await menu("Actions for " + user.name, "Step down as lead");
    await modal("team-step-down");
    await click("Cancel", dialog);
    await menu("Actions for " + user.name, "Leave team");
    await dialog
      .getByText(/You lose the access it gave you in 1 project, and you stop leading it\./)
      .waitFor();
    await modal("team-leave");
  });
  await section("team-leave-empty", async () => {
    await as(limited);
    const path = "/teams/" + second.id;
    for (const lead of [true, false]) {
      await answer(path, { ...second, member_count: 1, you_lead: lead });
      await answer(
        path + "/members",
        list([{ user_id: user.id, name: user.name, email: user.email, lead, added_at: now }]),
      );
      await goto(teams + "/" + second.id, user.name);
      await menu("Actions for " + user.name, "Leave team");
      await dialog
        .getByText(lead ? /You stop leading this team\./ : /You will no longer be a member of this team\./)
        .waitFor();
      await modal(lead ? "team-leave-empty-lead" : "team-leave-empty-member");
    }
  });
  await section("team-lead-id", async () => {
    await as(["org:read"]);
    await answer("/teams", list([{ ...team, member_count: teamMembers.length, you_lead: true }]));
    await answer("/teams/" + team.id, { ...team, member_count: teamMembers.length, you_lead: true });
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
    assert.equal(await role(p, "link", "Platform").count(), 1);
    await check("member-sources");
    await click("Give access");
    await modal("member-give");
    await button(p.getByRole("dialog").last(), "Cancel").click();
    await wait("Member ID");
  });
  await section("member-empty", async () => {
    await answer("/members/" + jon.id + "/access", { role: find("project-member"), ...list([]) });
    await person(jon.id);
    await check("member-no-projects");
    await menu("Member actions", "Remove from organization");
    await modal("member-remove");
    await button(p.getByRole("dialog").last(), "Cancel").click();
    await wait("Member ID");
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
    await click("Create API key");
    await field("Key name").waitFor();
    await check("project-key-create");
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
    await wait("Ask an organization owner for access to a project.");
    await check("project-none");
    await as(limited);
    await goto("/?org=acme", "Ask Mira Okafor for access to a project.");
    await goto("/acme/missing", "This does not exist, or you do not have access to it.");
    await check("project-missing");
  });
  await section("account-lists", async () => {
    await goto(accounts + "?q=delivery", "Clear filter");
    await check("accounts-filter");
    await answer("/service-accounts", list([]));
    await goto(accounts, "No service accounts yet");
    await check("accounts-empty");
  });
  await section("account-notices-error", async () => {
    await readError("/key-notices");
    await goto(accounts, "ci-release");
    await p
      .getByText(/The keys that expire soon could not be read/)
      .first()
      .waitFor();
    await check("account-notices-error");
  });
  await section("account-hidden", async () => {
    const project_id = randomUUID();
    const bucket_id = randomUUID();
    await answer(accountPath + "/keys", list([{ ...key, project_id }]));
    await answer(accountPath + "/s3-keys", list([{ ...s3, project_id, bucket_id }]));
    await goto(direct, "ci-upload");
    await wait("A project you cannot open");
    await wait("A bucket you cannot open");
    await wait("builds/");
    for (const id of [project_id, bucket_id]) assert.equal(await p.getByText(id).count(), 0);
    await check("account-hidden");
  });
  await section("account-stopped", async () => {
    await answer(accountPath, { ...account, working_key_count: 0, working_s3_key_count: 0 });
    await answer(
      accountPath + "/keys",
      list([{ ...key, revoked_at: now, previous_secret_expires_at: later(1) }]),
    );
    await answer(
      accountPath + "/s3-keys",
      list([{ ...s3, expires_at: later(-2), previous_secret_expires_at: later(1) }]),
    );
    await goto(direct, "No key of ci-release works. Whatever used it has stopped.");
    assert.equal(await p.getByText(/The old secret works until/).count(), 0);
    await check("account-none-working");
  });
  await section("account-activity", async () => {
    const events = await post("/audit-events?resource_id=" + account.id);
    const upload = {
      ...events.data[0],
      id: randomUUID(),
      actor: { type: "service_account", id: account.id, name: account.name },
      created_at: now,
      action: "object.upload",
      resource: { type: "object", id: randomUUID(), name: "builds/desktop-1.2.1.zip" },
      metadata: { used_key: { id: key.id, name: key.name } },
    };
    await p.route("**/api/v1" + base + "/audit-events?*actor_id=*", (r) =>
      r.fulfill({ json: list([upload]) }),
    );
    await goto(direct + "/activity", "Uploaded object");
    await check("account-activity");
    await text(p, "Uploaded object").first().click();
    await wait(key.name);
    await wait(key.id);
    assert.equal(await text(p, "Key prefix").count(), 0);
    await check("account-activity-key");
  });
  await section("account-form", async () => {
    const cfg = await api(p, "/auth/config");
    await p.route("**/api/v1/auth/config", (r) => r.fulfill({ json: { ...cfg, s3: null } }));
    await answer(accountPath, { ...account, role: find("admin") });
    await goto(direct + "/keys/create", "S3 access is off on this instance.");
    await checked("Objects, Read");
    await fill("Name", "deploy-agent");
    assert.equal(await text(p, "not now").count(), 0);
    await check("account-all-scopes");
    await refuse(accountPath + "/keys", "idempotency_secret_not_replayable", "This key already exists.", 409);
    await click("Create key");
    await wait("Find and revoke the key");
    await check("account-lost");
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
  await section("personal-rotation", async () => {
    const name = "Desktop uploads";
    const tools = "/acme/web-assets/sharing/tools";
    const { api_key } = await post("/api-keys", {
      name,
      scopes: ["object:write", "shares.create"],
      project_id: project.id,
      bucket_id: ctx.bucket.id,
      expires_at: later(30),
    });
    const rotated = await post("/api-keys/" + api_key.id + "/rotate", { grace_period_seconds: 3600 });
    assert.ok(rotated.api_key.previous_secret_expires_at);
    await goto(projectPath, name);
    await p
      .getByText(/The old secret works until/)
      .first()
      .waitFor();
    await check("personal-old-secret");
    await goto(tools, name);
    await rowMenu(name, "Rotate");
    await role(p, "heading", 'Rotate API key "Desktop uploads"?').waitFor();
    await dialog.getByText(/Rotating now ends it at once/).waitFor();
    await dialog.getByText(/The old key stops working at once, and so does every URL/).waitFor();
    await check("personal-rotate-again");
    await option("Keep the old key working", "1 day");
    await dialog.getByText(/The old key stops working on .* and so does every URL/).waitFor();
    await check("personal-rotate-day");
    await click("Cancel", dialog);
    await rowMenu(name, "Revoke");
    await modal("personal-revoke");
    const expired = { ...rotated.api_key, expires_at: later(-1) };
    const revoked = {
      ...rotated.api_key,
      id: randomUUID(),
      prefix: "pcl_" + randomUUID().slice(0, 8) + "ab",
      name: "Release uploads",
      revoked_at: now,
    };
    await answer("/api-keys", list([expired, revoked]));
    await goto(projectPath, "Expired");
    await wait("Revoked");
    assert.equal(await p.getByText(/The old secret works until/).count(), 0);
    await check("personal-stopped");
    const unused = { ...rotated.api_key, created_at: later(-100), last_used_at: null };
    await answer("/api-keys", list([unused]));
    await goto(tools, "Unused");
    await p.getByText(/The old secret works until/).waitFor();
    await rowMenu(name, "Rotate");
    await dialog.getByText(/Rotating now ends it at once/).waitFor();
  });
  await section("signed-link", async () => {
    const policy = "/admin/moderation/policy";
    const rules = await api(p, policy);
    if (rules.public_exposure !== "allowed")
      await api(p, policy, { public_exposure: "allowed", expected_updated_at: rules.updated_at }, "PATCH");
    const visitor = await ctx.page();
    try {
      const path = "/api/v1" + base + "/projects/" + project.id + "/buckets/" + ctx.bucket.id;
      const file = "builds/receipt.txt";
      const expires_at = new Date(Date.now() + 1800000).toISOString();
      const { api_key, token } = await post("/api-keys", {
        name: "Release uploads",
        scopes: ["object:read", "object:write", "shares.create"],
        project_id: project.id,
        bucket_id: ctx.bucket.id,
        expires_at,
      });
      const presign = async (method) => {
        const response = await visitor.request.post(path + "/presign", {
          headers: { Authorization: "Bearer " + token, "Idempotency-Key": randomUUID() },
          data: { method, key: file, expires_in_seconds: 3600 },
        });
        if (!response.ok()) throw Error("Presign " + response.status() + " " + (await response.json()).code);
        const signed = await response.json();
        assert.equal(new URL(signed.url).searchParams.get("signer"), api_key.prefix);
        assert.ok(Date.parse(signed.expires_at) <= Date.parse(expires_at));
        return signed;
      };
      const write = await presign("PUT");
      const saved = await visitor.request.put(write.url, { data: Buffer.from("Receipt") });
      assert.ok(saved.ok(), "Signed upload status " + saved.status());
      const [event] = (await post("/audit-events?action=object.upload&limit=1")).data;
      assert.equal(event.actor.type, "signed_url");
      assert.deepEqual(event.metadata.used_key, {
        id: api_key.id,
        name: api_key.name,
        prefix: api_key.prefix,
      });
      await goto("/acme/web-assets/activity?event=" + event.id, "Event details");
      await wait(api_key.name);
      await wait(api_key.prefix);
      await wait(api_key.id);
      await check("activity-signed-upload");
      const signed = await presign("GET");
      assert.equal((await visitor.request.get(signed.url)).status(), 200);
      await post("/api-keys/" + api_key.id, undefined, "DELETE");
      const error = await visitor.request.get(signed.url);
      assert.equal(error.status(), 403);
      assert.equal((await error.json()).code, "signature_revoked");
      assert.equal((await visitor.goto(signed.url)).status(), 403);
      await text(visitor, "This link no longer works").waitFor();
      await text(visitor, "Ask whoever sent it for a new one.").waitFor();
      const notice = await ctx.page();
      try {
        await notice.setContent(await visitor.content());
        await check("closed-link-stopped", visitor, notice);
      } finally {
        await notice.close();
      }
    } finally {
      await visitor.close();
    }
  });
  await section("account-rotate", async () => {
    for (const [k, label] of [
      [key, "api"],
      [s3, "s3"],
    ]) {
      await goto(direct, k.name);
      await rowMenu(k.name, "Rotate");
      await modal("account-rotate-" + label);
      if (k === key) {
        await option("Keep the old key working", "Not at all");
        await dialog.getByText(/The old key stops working at once, and so does every URL/).waitFor();
        await check("account-rotate-now");
        await option("Keep the old key working", "1 day");
      }
      await dialog.getByText(/The old key stops working on .* and so does every URL/).waitFor();
      await click("Rotate key", dialog);
      await button(dialog, "Show").waitFor();
      await dialog.getByText(/The old secret works until/).waitFor();
      await check("account-secret-rotate-" + label);
      await dialog.locator("input[type=checkbox]").press("Space");
      await click("Done", dialog);
      await dialog.waitFor({ state: "hidden" });
    }
    await goto(direct, "ci-upload");
    await p
      .getByText(/The old secret works until/)
      .nth(1)
      .waitFor();
    await check("account-old-secrets");
    for (const k of [key, s3]) {
      await rowMenu(k.name, "Rotate");
      await dialog.getByText(/Rotating now ends it at once/).waitFor();
      await check(k === key ? "account-rotate-again" : "account-s3-rotate-again");
      await click("Cancel", dialog);
    }
    await rowMenu(key.name, "Revoke");
    await modal("account-revoke");
  });
  await section("account-disabled", async () => {
    await goto(direct, "ci-upload");
    await menu("Service account actions", "Disable");
    await modal("account-disable");
    await click("Disable service account", dialog);
    await dialog.waitFor({ state: "hidden" });
    await wait("Stopped");
    assert.equal(await p.getByText(/The old secret works until/).count(), 0);
    await check("account-disabled");
    await menu("Service account actions", "Enable");
    await dialog
      .getByText(/^Expires \d+ \w+ \d{4}$/)
      .first()
      .waitFor();
    assert.equal(await dialog.getByText(/^Expires \d+ \w+ \d{4}$/).count(), 2);
    await modal("account-enable");
    await exceeds(accountPath + "/enable");
    await click("Enable service account", dialog);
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
    await ada.guest.goto(root + "/security");
    await text(ada.guest, "Keys of service accounts").waitFor();
    await check("key-lifetime-reader", ada.guest);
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
        json: {
          unseen: through ? 0 : 3,
          data: notices.map((n) => ({ ...n, seen: !!through })),
          next_cursor: through ? null : "next",
        },
      }),
    );
    await p.route("**/api/v1" + base + "/key-notices/seen", (r) => {
      through = r.request().postDataJSON().through;
      return r.fulfill({ status: 204 });
    });
    await goto(accounts, "Mark as seen");
    const badge = p.locator('[data-area="service-accounts"] small').first();
    await badge.waitFor();
    assert.equal(await badge.innerText(), "3");
    await check("account-notices");
    await button(p, "Rotate").first().click();
    await dialog.getByText(/Rotating now ends it at once/).waitFor();
    await check("account-notice-again");
    await click("Cancel", dialog);
    await click("Mark as seen");
    await wait("Marked as seen");
    assert.equal(through, notices[0].noticed_at);
    await button(p, "Mark as seen").waitFor({ state: "hidden" });
    await badge.waitFor({ state: "hidden" });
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
      await as([...limited, "service_account:manage"]);
      await answer("/key-notices", {
        unseen: 1,
        ...list([
          {
            kind: k === s3 ? "s3_key" : "api_key",
            key: { id: k.id, name: k.name },
            service_account: { id: account.id, name: account.name },
            expires_at: later(3),
            noticed_at: now,
            seen: false,
          },
        ]),
      });
      await goto(accounts, "Mark as seen");
      await click("Rotate");
      await click("Rotate key", dialog);
      await wait(detail);
      await check("account-" + label);
    }
  });
  await section("account-keys-limit", async () => {
    await answer(
      accountPath + "/keys",
      list([
        key,
        ...Array.from({ length: 9 }, (_, i) => ({
          ...key,
          id: randomUUID(),
          name: "release-" + (i + 1),
          prefix: "pcl_" + randomUUID().slice(0, 8) + "ab",
        })),
      ]),
    );
    await goto(direct, "release-7");
    await check("account-ten-keys");
    await limit(accountPath + "/keys", "10 working API keys");
    await click("Create key");
    await fill("Name", "nightly-upload");
    await checked("Objects, Read");
    await click("Create key");
    await wait("Acme has reached the limit of 10 working API keys.");
    await check("account-key-limit");
  });
  await section("account-key-errors", async () => {
    const createPath = direct + "/keys/create";
    await goto(createPath, "Key expires");
    await fill("Name", "release-tool");
    await checked("Objects, Read");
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
    assert.equal(await p.getByText(/A key must expire within/).count(), 1);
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
    assert.equal(await p.getByText(/The account cannot delete/).count(), 1);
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
  await section("provider", async () => {
    const connection = { email: me.user.email, connected_at: now, last_used_at: now };
    await p.route("**/api/v1/me/providers", (r) =>
      r.fulfill({
        json: list([
          { id: randomUUID(), name: "Keycloak", enabled: true, connection, can_disconnect: false },
        ]),
      }),
    );
    await p.route("**/api/v1/me", (r) =>
      r.fulfill({ json: { ...me, user: { ...me.user, password_changed_at: null } } }),
    );
    await goto(security);
    await p
      .getByText(/This is your only way to sign in/)
      .first()
      .waitFor();
    await check("provider-reason");
  });
  for (const admin of [false, true]) {
    const label = admin ? "passkeys-admin" : "passkeys-member";
    await section(label, async () => {
      const cfg = await api(p, "/auth/config");
      const message = "Passkeys need https and a host name in the address of this instance.";
      await p.route("**/api/v1/me", (r) =>
        r.fulfill({ json: { ...me, user: { ...me.user, instance_admin: admin } } }),
      );
      await p.route("**/api/v1/auth/config", (r) => r.fulfill({ json: { ...cfg, passkeys: true } }));
      await goto(security);
      const add = button(p, "Add passkey");
      await add.waitFor();
      if (await add.isDisabled()) {
        await wait("This browser cannot create passkeys.");
        return;
      }
      await p.route("**/api/v1/auth/config", (r) => r.fulfill({ json: { ...cfg, passkeys: false } }));
      await fail(p, "/me/passkeys/challenge", 409, "passkeys_unavailable", message);
      await add.click();
      await p
        .getByText(/Passkeys do not work on/)
        .first()
        .waitFor();
      assert.equal(await text(p, message).count(), Number(admin));
      await check(label);
    });
  }
  await section("codes", async () => {
    await jon.guest.goto("/account/appearance");
    await role(jon.guest, "link", "Sign-in and security").click();
    await jon.guest.waitForURL("**" + security);
    await setupApp(
      jon.guest,
      (view, label) => (label === "codes-leave" ? check(label, view) : undefined),
      false,
    );
  });
  assert.deepEqual(errors, []);
}
