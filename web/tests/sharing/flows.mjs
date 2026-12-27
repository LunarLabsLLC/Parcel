import assert from "node:assert/strict";
import { settingsFlow } from "./settings.mjs";
import fs from "node:fs";
import { chromium, firefox, webkit } from "playwright-core";
import { workspace, button, heading, role, signedRefusals, text } from "./fixture.mjs";
const origin = process.env.PARCEL_TEST_URL;
assert.equal(new URL(origin).hostname, "localhost");
const credentials = { password: process.env.PARCEL_TEST_PASSWORD, setup: process.env.PARCEL_TEST_SETUP };
const { root, base, bucket, store, share, get, api, exposure, http, org } = await workspace(
  origin,
  credentials,
);
const b = await bucket();
const storageState = await http.storageState();
const path = origin + root + "/sharing";
const settings = (changes) => api("PATCH", base + "/share-settings", changes);
const problems = [];
const suite = process.argv[2] ?? "all";
assert.ok(["all", "settings", "links"].includes(suite));
async function audit(page, label) {
  await page.waitForTimeout(300);
  await page
    .locator('[data-live-announcer] [role="img"]')
    .first()
    .waitFor({ state: "detached", timeout: 12000 });
  if (!(await page.evaluate(() => !!globalThis.axe)))
    await page.evaluate(fs.readFileSync(new URL(import.meta.resolve("axe-core")), "utf8"));
  const issues = await page.evaluate(async () => {
    const report = await globalThis.axe.run({
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa"] },
    });
    return report.violations.map((v) => [v.id, v.nodes[0]?.target, v.nodes[0]?.failureSummary]);
  });
  if (issues.length) {
    console.error(label, JSON.stringify(issues));
    problems.push(label);
  }
}
try {
  await store(b, "release-notes.txt");
  await settings({ default_bucket_id: b.id });
  for (const engine of [chromium, firefox, webkit]) {
    if (process.env.ENGINE && engine.name() !== process.env.ENGINE) continue;
    const browser = await engine.launch({
      executablePath: process.env[engine.name().toUpperCase() + "_PATH"],
    });
    const p = await browser.newPage({
      storageState,
      reducedMotion: "reduce",
      viewport: { width: 1440, height: 960 },
    });
    p.setDefaultTimeout(6500);
    p.on("pageerror", (e) => problems.push(e.name));
    p.on("response", (r) => {
      if (r.status() >= 400) console.error(r.status(), new URL(r.url()).pathname.split("/").at(-1));
    });
    const dialog = p.getByRole("dialog");
    try {
      if (suite !== "settings") {
        await p.goto(path);
        await button(p, "Create link").waitFor();
        await audit(p, "Links");
        await button(p, "Create link").press("Enter");
        await role(p, "menuitem", "From an object in a bucket").click();
        const combo = role(p, "combobox", "Object");
        await combo.fill("release");
        await role(p, "option", "release-notes.txt").click();
        await audit(p, "Create");
        await button(dialog, "Create link").click();
        await heading(p, "Link created");
        await audit(p, "Result");
        assert.ok(await button(dialog, "Copy link").evaluate((button) => button === document.activeElement));
        await text(p, "Open link details").click();
        await heading(p, "release-notes.txt");
        await audit(p, "Detail");
        await button(p, "Edit").click();
        await p.getByLabel("Download limit (optional)").fill("5");
        await button(dialog, "Save changes").click();
        await text(p, "0 of 5").waitFor();
        await button(p, "Revoke").click();
        await button(p, "Undo").click();
        await button(p, "Revoke").waitFor();
        await p.keyboard.press("Control+k");
        const search = p.getByPlaceholder("Search pages and projects…");
        await search.fill("write a text snippet");
        await search.press("Enter");
        await dialog.locator("textarea").fill("A snippet to share");
        await audit(p, "Snippet");
        await button(dialog, "Save and create link").click();
        await heading(p, "Link created");
        await button(dialog, "Done").click();
        await p
          .locator('input[type="file"][multiple]')
          .first()
          .setInputFiles([{ name: "draft.txt", mimeType: "text/plain", buffer: Buffer.from("draft") }]);
        await heading(p, "Share 1 file");
        await audit(p, "Quick share");
        await text(p, "Create a share link").click();
        await button(dialog, "Upload").click();
        await text(p, "Open in bucket").waitFor();
        await button(dialog, "Done").click();
        await p.goto(path + "/tools");
        await heading(p, "Set up a device");
        await audit(p, "Tools");
        const keyName = "ShareX " + engine.name();
        await p.getByLabel("Key name").fill(keyName);
        await button(p, "Create key and set-up file").click();
        await heading(p, "Save this now. It cannot be shown again.");
        await audit(p, "Reveal");
        await p.keyboard.press("Escape");
        assert.ok(await dialog.isVisible());
        assert.ok(await button(dialog, "Done").isDisabled());
        const download = p.waitForEvent("download");
        await dialog.getByRole("button", { name: /Download parcel-/ }).click();
        const file = await download;
        const config = JSON.parse(fs.readFileSync(await file.path(), "utf8"));
        assert.ok(config.Headers.Authorization);
        assert.ok(!("expires_in_seconds" in config.Parameters));
        await text(p, "I have stored the file.").click();
        await button(dialog, "Done").click();
        const upload = await p.request.post(config.RequestURL, {
          params: config.Parameters,
          headers: config.Headers,
          multipart: { file: { name: "capture.txt", mimeType: "text/plain", buffer: Buffer.from("test") } },
        });
        assert.equal(upload.status(), 201);
        const menu = async (name) => {
          await button(p, "Actions for " + keyName).click();
          await role(p, "menuitem", name).click();
        };
        await menu("Change link expiry");
        await audit(p, "Change link expiry");
        await dialog.getByRole("button", { name: /Links from this key/ }).click();
        await role(p, "option", "In 7 days").click();
        await button(dialog, "Save").click();
        await dialog.waitFor({ state: "hidden" });
        const saved = (await get("/orgs/" + org.id + "/api-keys")).data.find((k) => k.name === keyName);
        assert.equal(saved.share_expires_in_seconds, 604800);
        await menu("Rotate");
        await button(dialog, "Rotate key").click();
        await text(dialog, "I have stored the key.").click();
        await button(dialog, "Done").click();
        await menu("Revoke");
        await button(dialog, "Revoke key").click();
        await dialog.waitFor({ state: "hidden" });
        await settings({ visibility: "members", members_may_override: false });
        await p.goto(path);
        await p
          .getByText(/Share links are turned off/)
          .first()
          .waitFor();
        assert.ok(await button(p, "Create link").isDisabled());
        await settings({ visibility: null, members_may_override: null });
        await p.goto(path + "?create=snippet");
        await dialog.locator("textarea").fill("Private release");
        await settings({ require_password: true });
        await button(dialog, "Save and create link").click();
        await heading(p, "Not shared yet");
        const retry = button(dialog, "Change and try again");
        assert.equal(await retry.getAttribute("data-variant"), "primary");
        await retry.click();
        assert.equal(await dialog.locator("textarea").inputValue(), "Private release");
        await text(dialog, "A password is required now.").waitFor();
        assert.ok(
          await dialog
            .locator('input[type="password"]')
            .evaluate((field) => field === document.activeElement),
        );
        await dialog.locator('input[type="password"]').fill(credentials.password);
        await button(dialog, "Save and create link").click();
        await heading(p, "Link created");
        assert.ok((await get(base + "/shares")).data[0].password_protected);
        await button(dialog, "Done").click();
        await settings({ require_password: null });
        await p.goto(path);
        await role(p, "grid", "Share links").waitFor();
        await audit(p, "Populated");
        const filtered = p.waitForResponse((r) => {
          const url = new URL(r.url());
          return url.pathname.endsWith("/shares") && url.searchParams.has("reach");
        });
        await p.getByRole("button", { name: /Status/ }).click();
        await role(p, "option", "Active").click();
        const response = await filtered;
        assert.equal(response.status(), 200);
        const query = new URL(response.url()).searchParams;
        assert.deepEqual(query.getAll("reach"), ["open"]);
        assert.ok(!query.has("status"));
        await role(p, "grid", "Share links").waitFor();
        await p.setViewportSize({ width: 390, height: 844 });
        await p.emulateMedia({ colorScheme: "dark" });
        await audit(p, "Phone");
        const grid = role(p, "grid", "Share links");
        assert.equal(await role(grid, "columnheader", "Status").count(), 0);
        assert.ok(await grid.getByRole("rowheader").first().getByText("Active").isVisible());
        await p
          .getByRole("button", { name: /^Actions for / })
          .first()
          .click();
        await role(p, "menuitem", "Link summary").click();
        await button(dialog, "Open details").waitFor();
        await audit(p, "Link summary");
        assert.equal(
          await dialog
            .locator(".avatar")
            .first()
            .evaluate((el) => el.clientWidth),
          20,
        );
        await button(dialog, "Close").click();
        await p.setViewportSize({ width: 1440, height: 960 });
        await p.getByPlaceholder("Search key or address…").fill("nonexistent");
        await p.getByText(/No link matches/).waitFor();
        await p.context().setOffline(true);
        await p.waitForTimeout(300);
        assert.ok(await button(p, "Create link").isDisabled());
        await p.context().setOffline(false);
        await exposure("disabled");
        await p.goto(path);
        await p
          .getByText(/Share links are closed/)
          .first()
          .waitFor();
        assert.ok(await button(p, "Create link").isDisabled());
        await exposure("allowed");
      }
      if (suite !== "links") {
        const object = "release-notes.txt";
        await signedRefusals(
          p,
          origin + root + "/storage/" + b.name + "?object=" + object,
          settings,
          async () => {
            const link = await share(b, object, { visibility: "password", password: credentials.password });
            return () => api("DELETE", base + "/shares/" + link.id);
          },
          (label) => audit(p, label),
        );
        await dialog.getByRole("button", { name: /Expires in/ }).click();
        await role(p, "option", "15 minutes").click();
        assert.equal(await dialog.getByText(/The longest is 15 minutes/).count(), 0);
        await button(dialog, "Create signed URL").click();
        await button(dialog, "Copy signed URL").waitFor();
        await button(dialog, "Done").click();
        await settings({ max_expires_in_seconds: null, default_expires_in_seconds: null });
        await settingsFlow(p, { origin, org, root, base, b, api, get }, (label) => audit(p, label));
      }
      console.log(engine.name(), suite, "completed");
    } catch (e) {
      console.error(engine.name(), "failed");
      throw e;
    } finally {
      await browser.close();
    }
  }
  assert.deepEqual(problems, []);
  const links = (await get(base + "/shares")).data;
  if (suite !== "settings") assert.ok(links.some((l) => l.max_downloads === 5 && l.status === "active"));
} finally {
  await exposure("allowed");
  await http.dispose();
}
