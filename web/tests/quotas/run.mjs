import { randomUUID } from "node:crypto";
import { running, conflicts } from "./uploads.mjs";
import { fixture } from "./fixtures.mjs";
import { pageStates } from "./states.mjs";
import assert from "node:assert/strict";
import { chromium, firefox, webkit } from "playwright-core";
import { register, api, dialog, field, owner, code } from "../auth/steps/fixture.mjs";
import { auditPage } from "../browser/audit.mjs";
import { button, role, text } from "../sharing/fixture.mjs";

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
    viewport: { width: 1440, height: 900 },
  });
  p.setDefaultTimeout(8000);
  p.on("pageerror", (err) => problems.push([new URL(p.url()).pathname, err.name, err.message.slice(0, 160)]));
  return p;
};
let p = await page();
const wait = async (value) => p.getByText(value).filter({ visible: true }).first().waitFor();
const go = async (path, value) => {
  await p.goto(path);
  if (value) await wait(value);
};
const desktop = [[1440, 900]];
const snap = async (label, inspect = false, prepare, views) => {
  console.log(label);
  if (inspect && engine === chromium) await auditPage(p, label, problems);
  if (captures && (!process.env.CAPTURE || new RegExp(process.env.CAPTURE).test(label)))
    await captures.capture(
      p,
      label,
      prepare,
      undefined,
      views ?? [
        ...desktop,
        ...captures.sizes.slice(1),
        ...captures.variants.filter(
          (v) =>
            v[2] !== "1440-compact" ||
            ["usage-projects", "organizations-states", "buckets-mixed", "running"].includes(label),
        ),
      ],
    );
};
const menu = async (name, action) => {
  await button(p, "Actions for " + name).click();
  await role(p, "menuitem", action).click();
};
const change = async (name) => {
  if (name) await menu(name, "Change quotas");
  else await button(p, "Change quotas").first().click();
  await dialog(p).waitFor();
};
const submit = async (label = "Change quotas") => {
  await button(dialog(p), label).click();
  await dialog(p).waitFor({ state: "hidden" });
};
const countResult = async () => {
  if (await p.getByText(/^Counted again\./).isVisible()) return;
  await menu("Acme", "Count again");
  await submit("Count again");
  await wait("Counted again.");
};
const usage = "/acme/-/usage";
const admin = "/admin/organizations";
const root = "/acme/web-assets";
const storage = root + "/storage";
const bucketName = "release-artifacts";
const projectName = "Web assets";
const quota = (k) => dialog(p).locator('[name="quota_' + k + '"]');
try {
  const { user } = await register(p, process.env.PARCEL_TEST_SETUP);
  const org = await api(p, "/orgs", { name: "Acme", slug: "acme" });
  const base = "/orgs/" + org.id;
  const project = await api(p, base + "/projects", {
    name: projectName,
    slug: "web-assets",
    description: "",
  });
  const projectPath = base + "/projects/" + project.id;
  const bucket = await api(p, projectPath + "/buckets", { name: bucketName, visibility: "private" });
  const bucketPath = projectPath + "/buckets/" + bucket.id;
  await api(p, projectPath + "/share-settings", { default_bucket_id: bucket.id }, "PATCH");
  if (process.env.REAL) {
    const { live } = await import("./live.mjs");
    await live(p, {
      base,
      bucketPath,
      projectPath,
      usage,
      storage,
      admin,
      go,
      menu,
      change,
      submit,
      wait,
      snap,
      page,
      user,
    });
  } else if (!process.env.STATES && !process.env.EXTRA) {
    await go(usage, "Quotas of Acme");
    await snap("usage-below", true);
    await change();
    await snap("organization-empty", true);
    await submit();
    await change();
    await quota("bytes").fill("0");
    await quota("objects").fill("1.5");
    await wait("Enter a size above 0.");
    await wait("Enter a whole number above 0.");
    assert.ok(await button(dialog(p), "Change quotas").isDisabled());
    await snap("organization-invalid", true);
    await quota("objects").clear();
    await quota("bytes").fill("501");
    await wait("At most 500 GiB");
    await snap("organization-above");
    await quota("bytes").fill("400");
    await submit();
    assert.equal((await api(p, base + "/usage")).total.quota_bytes, 400 * 1024 ** 3);
    await change(projectName);
    await snap("project-empty");
    await quota("bytes").fill("501");
    await snap("project-above");
    await quota("bytes").fill("300");
    await quota("objects").fill("120000");
    await submit();
    await button(p, "Expand " + projectName).click();
    await change(bucketName);
    await snap("bucket-empty");
    await quota("bytes").fill("501");
    await snap("bucket-above");
    await quota("bytes").fill("125");
    await quota("objects").fill("50000");
    await submit();
    assert.equal((await api(p, projectPath + "/usage")).quota_objects, 120000);
    assert.equal((await api(p, bucketPath)).quota_objects, 50000);
    await go(root, "Needs attention");
    await snap("overview", true);
    await go(storage + "?create=1", "Bucket name");
    await quota("bytes").fill("400");
    await quota("objects").fill("600");
    await wait("Web assets has a storage quota of 300 GiB");
    await snap("bucket-create", true);
    await go(storage, bucketName);
    await menu(bucketName, "Edit bucket");
    await quota("objects").fill("60000");
    await submit("Save changes");
    assert.equal((await api(p, bucketPath)).quota_objects, 60000);
    await conflicts(p, {
      base,
      projectPath,
      bucketPath,
      usage,
      storage,
      projectName,
      bucketName,
      go,
      change,
      quota,
      menu,
      submit,
      snap,
    });
    await running(p, { base, bucketPath, usage, admin, go, menu, wait, submit, snap });
    await go(admin, "Organizations get");
    await snap("organizations", true);
    await change("Acme");
    await snap("operator-default", true);
    await text(dialog(p), "Set storage quota").click();
    await quota("bytes").fill("450");
    await snap("operator-values");
    await submit();
    assert.equal((await api(p, base + "/usage")).total.instance_quota_bytes, 450 * 1024 ** 3);
    await menu("Acme", "Count again");
    await snap("count-again", true);
    await submit("Count again");
    await wait("Counted again.");
    await snap("count-correct", false, countResult);
    await go("/admin/authentication", "Registration");
    await snap("registration-open", true);
    await go("/admin/people", "Find an account");
    await field(p, "Email address").fill(owner);
    await button(p, "Find account").click();
    await wait("Organizations created");
    await snap("people", true);
    await button(p, "Change organization limit").click();
    await text(dialog(p), "Set organization limit").click();
    await dialog(p).locator('[name="organization_limit"]').fill("0");
    await snap("people-below", true);
    await submit("Change limit");
    await wait("Set for this account");
    await wait("The organization limit of " + owner + " is now 0.");
    await snap("people-override");
    await go("/orgs", "To create another");
    assert.ok(await button(p, "Create organization").isDisabled());
    await snap("creation-disabled", true);
    await go("/admin/people", "Find an account");
    await field(p, "Email address").fill(owner);
    await button(p, "Find account").click();
    await button(p, "Change organization limit").click();
    await dialog(p)
      .getByText(/The default of this instance/)
      .click();
    await submit("Change limit");
    await wait("follows the default of this instance again");
    await snap("people-restored");
  }
  if (!process.env.REAL && !process.env.LIVE && !process.env.EXTRA) {
    const configure = await fixture(p);
    const show = async (values, label) => {
      configure(values);
      await go(usage, "Quotas of Acme");
      await snap(label);
    };
    await show({ allowed: null, capacity: null }, "usage-none");
    await show({ own: 400, allowed: null, used: 212 }, "usage-own-only");
    await show({ used: 181, own: 400, owner: true }, "usage-own");
    await show({ own: 500, owner: true }, "usage-tie");
    await show({}, "usage-first-mark");
    await show({ used: 462 }, "usage-last-mark");
    await show({ used: 462, reader: true }, "usage-last-reader");
    assert.equal(await button(p, "Change quotas").count(), 0);
    await show({ used: 500 }, "usage-storage");
    await show({ objects: 2000000 }, "usage-objects");
    await show({ own: 400, allowed: 300, used: 265, owner: true }, "usage-lowered");
    await show({ own: 400, old: true, allowed: 450, used: 412.6, owner: true }, "usage-over");
    await wait("103%");
    for (const name of [null, projectName, bucketName]) {
      const tag = name === null ? "organization" : name === projectName ? "project" : "bucket";
      configure({ own: 600, old: true, used: 412.6 });
      await go(usage, "Quotas of Acme");
      if (name === bucketName) await button(p, "Expand " + projectName).click();
      await change(name);
      await wait("Set when the operator allowed more");
      assert.equal(
        await dialog(p)
          .getByText(/Acme has a storage quota of/)
          .count(),
        0,
      );
      await snap(tag + "-old");
      await quota("bytes").fill("30");
      await wait(name ? "New uploads to it are refused at once" : "New uploads are refused at once");
      await snap(tag + "-below");
      await quota("bytes").fill("350");
      await p.route(
        "**/api/v1/**/{quota,release-artifacts," + bucket.id + "}",
        async (route) => {
          if (route.request().method() !== "PATCH") return route.fallback();
          configure({ allowed: 325, own: 600, old: true });
          await route.fulfill({
            status: 422,
            json: {
              status: 422,
              title: "Invalid",
              detail: "must be at most 348966092800",
              code: "quota_above_instance_limit",
              errors: [{ field: "quota_bytes", detail: "must be at most 348966092800" }],
            },
          });
        },
        { times: 1 },
      );
      await button(dialog(p), "Change quotas").click();
      await wait("At most 325 GiB");
      assert.equal(await p.getByText(/must be at most/).count(), 0);
      await snap(tag + "-changed");
    }
    configure({ attached: true, used: 499 });
    await go(usage, "Quotas of Acme");
    await button(p, "Expand " + projectName).click();
    await wait("Not counted");
    await snap("usage-buckets", true, async (page) =>
      page
        .getByText(bucketName, { exact: true })
        .filter({ visible: true })
        .first()
        .evaluate((node) => node.scrollIntoView({ block: "center" })),
    );
    await snap("usage-attached", false, (page) =>
      page
        .getByText("Not counted", { exact: true })
        .filter({ visible: true })
        .first()
        .scrollIntoViewIfNeeded(),
    );
    configure({ paged: true, used: 448.8, objects: 255248 });
    await go(usage, "Android builds");
    const heading = p.getByRole("heading", { name: /^Projects/ });
    assert.match(await heading.innerText(), /Projects\s*5/);
    await snap("usage-paged", true, (page) => button(page, "Load more").scrollIntoViewIfNeeded());
    await button(p, "Load more").click();
    await wait("Product design");
    assert.match(await heading.innerText(), /Projects\s*5/);
    await snap("usage-projects", true, (page) =>
      page.getByText("Product design", { exact: true }).scrollIntoViewIfNeeded(),
    );
    await show({ empty: true }, "usage-empty");
    await show({ deleting: true }, "usage-deleting");
    await show({ reader: true, restricted: true }, "usage-restricted");
    assert.equal(await p.getByRole("link", { name: "Running uploads" }).count(), 0);
    await show({ reader: true, restricted: true, empty: true }, "usage-restricted-empty");
    await wait("No projects to show.");
    await go(usage + "/uploads", "quota:manage");
    await snap("running-denied", true);
    configure({ failed: true });
    await go(usage, "Quotas of Acme");
    await button(p, "Expand " + projectName).click();
    const retry = p.getByRole("button", { name: /Try again|Retry/ }).first();
    await retry.waitFor();
    await snap("usage-buckets-error", false, () => retry.scrollIntoViewIfNeeded());
    configure({});
    const personal = (await api(p, "/me")).organizations.find((m) => m.organization.kind === "personal");
    await go("/" + personal.organization.slug + "/-/usage", "Quotas of");
    await snap("usage-personal");
    configure({ activity: true });
    await go(root + "/activity?scope=org", "Default quotas of");
    await wait("Acme passed 75%");
    await snap("activity", true);
    await p.getByText("Default quotas of").first().click();
    await wait("Storage quota");
    await snap("activity-default");
    configure({ used: 468 });
    await go(root, "Needs attention");
    await wait("93% of storage quota");
    await snap("overview-notices", false, (page) =>
      page
        .getByRole("grid", { name: "Buckets" })
        .getByText("Private", { exact: true })
        .filter({ visible: true })
        .waitFor(),
    );
    await p.unrouteAll({ behavior: "wait" });
  }
  if (!process.env.REAL && !process.env.LIVE && !process.env.STATES) {
    const viewer = p;
    const configure = await fixture(p);
    if (!process.env.NOTICES) {
      const settings = "/admin/accounts/" + user.id + "/organization-limit";
      await go("/orgs", "Create organization");
      await button(p, "Create organization").click();
      await field(p, "Organization name").fill("Woodland");
      await field(p, "Organization slug").fill("woodland");
      await api(p, settings, { organization_limit: 1 }, "PUT");
      await button(dialog(p), "Create organization").click();
      await wait("Not created.");
      await wait("You created 1 organization that still exists, and your limit is 1.");
      await snap("creation-limit", true);
      await api(p, settings, { organization_limit: null }, "PUT");

      await go(admin, "Organizations get");
      await change("Acme");
      await api(
        p,
        "/admin/organizations/" + org.id + "/quota",
        {
          quota_bytes: 350 * 1024 ** 3,
          quota_objects: null,
          expected_quota_bytes: process.env.EXTRA ? null : 450 * 1024 ** 3,
          expected_quota_objects: null,
        },
        "PUT",
      );
      if (!(await quota("bytes").isVisible())) await text(dialog(p), "Set storage quota").click();
      await quota("bytes").fill("425");
      await button(dialog(p), "Change quotas").click();
      await wait("while this dialog was open");
      assert.equal(await quota("bytes").inputValue(), "425");
      await snap("operator-changed", true, async (page) =>
        page
          .getByText(/while this dialog was open/)
          .first()
          .evaluate((node) => node.scrollIntoView({ block: "center" })),
      );
      await submit();
      await go(admin + "?q=absent", "No organizations match");
      await snap("organizations-search");

      configure({ used: 441 });
      await go(admin, "Eastwind");
      await wait("Suspended");
      await snap("organizations-states", true, (page) =>
        page.getByText("Suspended", { exact: true }).scrollIntoViewIfNeeded(),
      );
      await text(p, "Acme").first().click();
      await wait("Owners · ");
      await snap("organizations-details", true);
      await p.keyboard.press("Escape");
      await change("Acme");
      await quota("bytes").fill("200");
      await wait("New uploads are refused at once");
      await snap("operator-below");
      await go(admin, "Eastwind");
      await p.route("**/recount", async (route) => {
        const response = await route.fetch();
        await route.fulfill({
          response,
          json: { ...(await response.json()), buckets_counted: 14, buckets_corrected: 2 },
        });
      });
      await menu("Acme", "Count again");
      await submit("Count again");
      await wait("Counted again.");
      await snap("count-corrected", false, countResult);
      configure({ held: true });
      await go(admin, "Missing:");
      await snap("organizations-missing", true);
      await go("/admin/authentication", "Closed until quotas are set");
      await snap("registration-closed", true);
      configure({ invite: true });
      await go("/admin/authentication", "By invitation only");
      await snap("registration-invite");
      p = await page();
      const signedOut = await fixture(p);
      signedOut({ held: true });
      await go("/login", "New accounts need an invitation");
      await snap("login-invitation", true);
      await p.close();
      p = viewer;
    }
    const roles = (await api(p, base + "/roles")).data;
    const id = (key) => roles.find((r) => r.key === key).id;
    const invite = await api(p, base + "/invitations", {
      email: "jon@example.org",
      role_id: id("project-member"),
    });
    const member = await page();
    await member.goto("/login");
    const account = await api(member, "/auth/register", {
      name: "Jon Abel",
      email: "jon@example.org",
      password: randomUUID(),
      invitation_token: invite.token,
    });
    await api(p, projectPath + "/access", {
      holder: { type: "member", id: account.user.id },
      role_id: id("developer"),
    });
    await go("/admin/people", "Find an account");
    await field(p, "Email address").fill("jon@example.org");
    await button(p, "Find account").click();
    await wait("This account does not use");
    await snap("people-other", true);
    const app = await api(member, "/me/two-step/authenticator-app", {});
    await api(member, "/me/two-step/authenticator-app/confirm", { code: code(app.key) });
    await button(p, "Find account").click();
    await p
      .getByRole("button", { name: /Reset two/ })
      .and(p.locator(":enabled"))
      .waitFor();
    await snap("people-other-enabled");
    const limits = "/admin/accounts/" + account.user.id + "/organization-limit";
    p = member;
    for (const [slug, limit, label] of [
      ["woodland", 1, "at"],
      ["northwind", 1, "above"],
    ]) {
      await api(p, "/orgs", { name: slug === "woodland" ? "Woodland" : "Northwind", slug });
      await api(viewer, limits, { organization_limit: limit }, "PUT");
      await go("/orgs", "You created");
      await wait(label === "at" ? "delete it or ask" : "delete 2 of them or ask");
      assert.ok(await button(p, "Create organization").isDisabled());
      await snap("creation-" + label, true);
      await api(viewer, limits, { organization_limit: null }, "PUT");
    }
    p = viewer;
    const restricted = await fixture(member);
    p = member;
    let totals = 0;
    p.on("request", (req) => {
      if (new URL(req.url()).pathname.endsWith(base + "/usage")) totals++;
    });
    await go(usage, "bucket:read");
    await snap("usage-denied", true);
    await go(root, "Needs attention");
    await wait("288.8");
    assert.equal(await p.getByText(/Acme uses/).count(), 0);
    await snap("overview-member", true);
    await go(storage, bucketName);
    await menu(bucketName, "Edit bucket");
    await wait("Owners and admins of Acme change quotas.");
    assert.equal(await dialog(p).locator('input[name^="quota_"]').count(), 0);
    await text(dialog(p), "125 GiB").waitFor();
    await text(dialog(p), "50,000").waitFor();
    await snap("edit-readonly", true);
    const editRequest = p.waitForRequest(
      (req) => req.method() === "PATCH" && req.url().includes("/buckets/"),
    );
    await submit("Save changes");
    assert.deepEqual((await editRequest).postDataJSON(), { visibility: "private" });
    restricted({ list: true });
    await go(storage, "preview-builds");
    await menu("preview-builds", "Edit bucket");
    await text(dialog(p), "None").nth(1).waitFor();
    await snap("edit-readonly-empty");
    await go(storage + "?create=1", "Bucket name");
    assert.equal(await quota("bytes").count(), 0);
    await wait("Owners and admins of Acme change quotas.");
    await snap("create-no-quotas", true);
    for (const key of ["release-notes.txt", "changelog.txt", "checksums.txt"]) {
      const response = await viewer.request.put("/api/v1" + bucketPath + "/objects/content?key=" + key, {
        headers: { Origin: baseURL, "Content-Type": "text/plain", "Idempotency-Key": randomUUID() },
        data: Buffer.from("Release notes"),
      });
      assert.ok(response.ok(), String(response.status()));
    }
    for (const [who, session, apply] of [
      ["member", member, restricted],
      ["owner", viewer, configure],
    ]) {
      p = session;
      for (const [level, kind, title] of [
        ["organization", "bytes", "Acme"],
        ["project", "bytes", projectName],
        ["bucket", "bytes", bucketName],
        ["organization", "objects", "Acme"],
        ["all", "both", "Acme"],
      ]) {
        const reason =
          "The " + (kind === "objects" ? "object" : "storage") + " quota of " + title + " is reached.";
        const suffix = [who, level, kind].join("-");
        apply({ full: level, kind, list: true });
        if (level === "organization" && kind === "bytes") {
          await go(storage, reason);
          await snap("list-" + suffix);
        }
        await go(storage + "/" + bucketName, reason);
        await wait("release-notes.txt");
        assert.ok(await p.locator("[data-upload]").first().isDisabled());
        if (level === "bucket" && who === "owner") {
          await p
            .getByText("release-notes.txt", { exact: true })
            .first()
            .evaluate((area) => {
              const dataTransfer = new DataTransfer();
              dataTransfer.items.add(new File(["Release notes"], "another.txt", { type: "text/plain" }));
              for (const event of ["dragover", "drop"])
                area.dispatchEvent(new DragEvent(event, { bubbles: true, cancelable: true, dataTransfer }));
            });
          assert.equal(await p.locator("[data-drag]").count(), 0);
          assert.equal(await p.getByText("another.txt").count(), 0);
        }
        if (who === "member") await wait("Ask an owner or an admin of Acme.");
        await snap("browser-" + suffix, level === "bucket" && who === "owner");
        await go(root + "/sharing?create=snippet", reason);
        assert.ok(await dialog(p).locator('button[type="submit"]').isDisabled());
        await snap("quick-" + suffix, level === "bucket" && who === "owner", async (page) =>
          page
            .getByText(reason)
            .first()
            .evaluate((node) => node.scrollIntoView({ block: "center" })),
        );
      }
    }
    assert.equal(totals, 0);
    await member.close();
    configure({ list: true });
    await go(storage, "site-images");
    await snap("buckets-mixed", true, async (page) => {
      const bars = page.getByRole("grid", { name: "Buckets" }).getByRole("progressbar");
      assert.ok(await bars.count());
      assert.ok(
        await bars.evaluateAll((meters) =>
          meters.every(
            (meter) =>
              Math.abs(
                meter.firstElementChild.getBoundingClientRect().left - meter.getBoundingClientRect().left,
              ) < 1,
          ),
        ),
      );
      const row = page.getByText("public-documentation-downloads", { exact: true }).first();
      assert.ok(
        await row.evaluate((el) => {
          const cell = el.closest("td").getBoundingClientRect();
          const box = el.getBoundingClientRect();
          return box.width >= 80 && box.right <= cell.right + 1;
        }),
      );
    });
    configure({});
    await go(storage + "/" + bucketName, "Upload");
    const codes = [
      "quota_exceeded",
      "project_quota_exceeded",
      "organization_quota_exceeded",
      "object_quota_exceeded",
      "project_object_quota_exceeded",
      "organization_object_quota_exceeded",
      "storage_full",
      "upload_ended",
      "upload_ended_by_operator",
      "upload_timeout",
      "too_many_uploads",
    ];
    const refuse = (route, code) => {
      const answers = {
        upload_ended: [
          403,
          "Someone who manages the quotas of the organization ended this upload. Ask an owner before you send the file again.",
        ],
        upload_ended_by_operator: [
          403,
          "The operator of this instance ended this upload. Ask them before you send the file again.",
        ],
        upload_timeout: [408, "Nothing arrived for a minute. Check the connection and send it again."],
        too_many_uploads: [
          429,
          "This link is receiving 4 uploads already. Try again when one of them has ended.",
        ],
      };
      if (answers[code]) {
        const [status, detail] = answers[code];
        return route.fulfill({
          status,
          contentType: "application/problem+json",
          json: { status, code, title: "Refused", detail },
        });
      }
      const level = code.startsWith("project_")
        ? "project"
        : code.startsWith("organization_")
          ? "organization"
          : "bucket";
      const message = code.includes("object_quota")
        ? "The " + level + " has as many files as its quota allows."
        : "This upload does not fit in the storage quota of the " + level + ".";
      return route.fulfill({
        status: 507,
        contentType: "application/problem+json",
        json: {
          status: 507,
          title: "Refused",
          code,
          detail:
            code === "storage_full"
              ? "The storage backend is full."
              : message + " Delete files, or ask an owner of the organization for more.",
        },
      });
    };
    const files = [
      "design",
      "website",
      "fonts",
      "report",
      "releases",
      "badges",
      "nightly",
      "archive",
      "source",
      "samples",
      "previews",
    ];
    await p.route("**/objects/content?*", (route) =>
      refuse(
        route,
        codes[files.indexOf(new URL(route.request().url()).searchParams.get("key").split(".")[0])],
      ),
    );
    const upload = p.locator('input[type="file"]').first();
    await upload.setInputFiles(
      files.map((key) => ({
        name: key + ".zip",
        mimeType: "application/zip",
        buffer: Buffer.from("sample"),
      })),
    );
    await button(p, "Retry")
      .nth(codes.length - 1)
      .waitFor();
    await wait("An owner or an admin of Acme ended this upload.");
    await wait("The operator of " + new URL(p.url()).host + " ended this upload.");
    for (const name of [bucketName, projectName, "Acme"]) await wait(name + " has reached its object quota.");
    for (const name of [bucketName, projectName, "Acme"])
      await wait("does not fit in the storage quota of " + name);
    await wait("The storage of this instance is full.");
    await wait("Too little data arrived, so Parcel ended this upload.");
    await wait("Ask them before you send it again.");
    await wait("A deleted object frees its room after about five minutes.");
    assert.equal(await p.getByText(/Delete files, or ask|storage backend/).count(), 0);
    await snap("dock-timeout-fixture", true, (page) =>
      page
        .getByText("Too little data arrived, so Parcel ended this upload.")
        .evaluate((el) => el.scrollIntoView({ block: "center" })),
    );
    for (const index of [0, 2, 4, 6, 8, 10]) {
      await snap(index ? "transfers-refused-" + (index + 1) : "transfers-refused", index === 0, (page) =>
        button(page, "Retry")
          .nth(index)
          .evaluate((el) => el.parentElement.parentElement.scrollIntoView({ block: "start" })),
      );
    }
    await p.unroute("**/objects/content?*");
    await p.route(
      "**/objects/content?*",
      (route) =>
        route.fulfill({
          status: 499,
          json: {
            status: 499,
            code: "client_closed_request",
            title: "",
            detail: "The client closed the connection.",
          },
        }),
      { times: 1 },
    );
    await button(p, "Retry").first().click();
    await wait("Upload failed (499).");
    await button(p, "Retry").first().click();
    await wait("Done");
    await go(storage + "/" + bucketName, "Upload");
    await p.route("**/parts/2", (route) => refuse(route, "organization_quota_exceeded"));
    await upload.setInputFiles({
      name: "textures.tar",
      mimeType: "application/x-tar",
      buffer: Buffer.alloc(17 * 1024 ** 2),
    });
    await wait("The parts that were sent still count");
    await snap("transfers-multipart", true);
    await button(p, "Cancel").last().click();
    await wait("Cancelled");
    assert.equal((await api(p, bucketPath)).reserved_bytes, 0);
  }
  if (
    process.env.PAGES ||
    !(process.env.REAL || process.env.LIVE || process.env.STATES || process.env.EXTRA)
  ) {
    await p.unrouteAll({ behavior: "wait" });
    await pageStates(p, {
      base,
      usage,
      admin,
      change,
      menu,
      submit,
      go,
      snap,
      check: (_, label, prepare) => snap(label, false, prepare),
    });
    await p.unrouteAll({ behavior: "wait" });
  }
  assert.deepEqual(problems, []);
} catch (e) {
  console.error(p.url().split("?")[0], (await p.locator("body").innerText()).slice(-410));
  throw e;
} finally {
  await browser.close();
}
