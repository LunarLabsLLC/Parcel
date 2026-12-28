import assert from "node:assert/strict";
import { capture as photograph } from "./capture.mjs";
import { settingsFlow } from "../settings.mjs";
import { chromium, request } from "playwright-core";
import { workspace, button, heading, role, signedRefusals, text } from "../fixture.mjs";
const group = process.argv[2] ?? "links";
assert.ok(["links", "quick", "tools", "settings", "signed"].includes(group));
const origin = process.env.PARCEL_TEST_URL;
assert.equal(new URL(origin).hostname, "localhost");
const credentials = { password: process.env.PARCEL_TEST_PASSWORD, setup: process.env.PARCEL_TEST_SETUP };
const { root, base, bucket, store, share, get, api, exposure, http, org } = await workspace(
  origin,
  credentials,
);

const storageState = await http.storageState();
const path = origin + root + "/sharing";
const settings = (changes) => api("PATCH", base + "/share-settings", changes);
const browser = await chromium.launch({
  executablePath: process.env.CHROMIUM_PATH,
  headless: false,
  args: ["--hide-scrollbars"],
});
const p = await browser.newPage({
  storageState,
  reducedMotion: "reduce",
  viewport: { width: 1440, height: 960 },
});
p.setDefaultTimeout(9000);
const dialog = p.getByRole("dialog");
const capture = (name, page = p) => photograph(page, name);
const links = async () => {
  await p.goto(path);
  await role(p, "grid", "Share links").waitFor();
};
const open = async (l) => {
  await p.goto(path + "/links/" + l.id);
  await heading(p, l.key.split("/").at(-1));
};
const input = () => p.locator('input[type="file"][multiple]').first();
const file = (name) => ({ name, mimeType: "text/plain", buffer: Buffer.from("approved for the next build") });
const wait = (label) => button(dialog, label).waitFor();
const choose = (label) => text(p, label).first().click();
const save = () => button(dialog, "Upload and create link").click();
try {
  if (group === "links") {
    await p.goto(path + "/tools");
    await p.getByText(/Upload tools need a bucket/).waitFor();
    await capture("tools-no-bucket");
    await p.goto(path);
    await text(p, "No share links yet").waitFor();
    await capture("links-empty");
  }
  const b = await bucket();
  await settings({ default_bucket_id: b.id });
  if (group === "settings") {
    await settingsFlow(p, { origin, org, root, base, b, api, get }, capture);
  }
  const key = "deployment-notes.txt";
  const limited = "q4-report.pdf";
  await store(b, key);
  await store(b, limited);
  const expiring = await share(b, key, { expires_at: new Date(Date.now() + 4800).toISOString() });
  const previous = await share(b, key);
  await api("DELETE", base + "/shares/" + previous.id);
  await store(b, "old-notes.txt");
  await share(b, "old-notes.txt");
  await api("DELETE", base + "/buckets/" + b.id + "/objects?key=old-notes.txt");
  const full = await share(b, limited, { max_downloads: 1 });
  const visit = async (link) => {
    const r = await http.get(link.file_url);
    assert.ok(r.ok());
  };
  await visit(full);
  const limitedLink = await share(b, limited, { max_downloads: 5 });
  await visit(limitedLink);
  const secure = await share(b, key, { visibility: "password", password: credentials.password });
  const active = await share(b, key);
  await visit(active);
  const config = await api("POST", base + "/buckets/" + b.id + "/sharex-config", {
    name: "ShareX on desk-pc",
    expires_at: null,
    upload: {},
  });
  const guest = await request.newContext();
  const uploaded = await guest.post(config.RequestURL, {
    params: config.Parameters,
    headers: config.Headers,
    multipart: { file: file("capture.txt") },
  });
  assert.equal(uploaded.status(), 201);
  await guest.dispose();
  if (group === "links") {
    await p.waitForTimeout(Math.max(0, Date.parse(expiring.expires_at) - Date.now() + 50));
    await links();
    await p.getByRole("row").filter({ hasText: "Expired" }).first().waitFor();
    await capture("links");
    await p.setViewportSize({ width: 390, height: 844 });
    await button(p, "Actions for q4-report.pdf").first().click();
    await capture("links-menu");
    await p.keyboard.press("Escape");
    await p.setViewportSize({ width: 390, height: 844 });
    await button(p, "Actions for q4-report.pdf").first().click();
    await role(p, "menuitem", "Link summary").click();
    await wait("Open details");
    await capture("links-summary");
    await button(dialog, "Close").click();
    await p.context().setOffline(true);
    await p
      .getByText(/Connection lost/)
      .first()
      .waitFor();
    await capture("links-offline");
    await p.context().setOffline(false);
    await exposure("disabled");
    await links();
    await p
      .getByText(/Share links are closed/)
      .first()
      .waitFor();
    await capture("links-closed");
    await exposure("allowed");
    await settings({ visibility: "members", members_may_override: false });
    await links();
    await p
      .getByText(/Share links are turned off/)
      .first()
      .waitFor();
    await capture("links-off");
    await settings({ visibility: null, members_may_override: null });
    await open(limitedLink);
    await capture("detail-limit");
    await open(secure);
    await capture("detail-password");
    await open(active);
    await capture("detail");
    await button(p, "Edit").click();
    await wait("Save changes");
    await capture("edit");
    const password = dialog.locator('input[type="password"]');
    await password.fill(crypto.randomUUID());
    await dialog.getByText(/signed URLs that download this object stop working/).waitFor();
    await capture("edit-first-password");
    await password.clear();
    await dialog.getByRole("button", { name: /Expires/ }).click();
    await role(p, "option", "On a date").click();
    await p.getByText(/The latest is/).waitFor();
    await capture("edit-latest");
    await button(dialog, "Cancel").click();
    await button(p, "Edit preview").click();
    await wait("Save changes");
    await capture("edit-preview");
    await button(dialog, "Cancel").click();
    await button(p, "Revoke").click();
    await button(p, "Undo").waitFor();
    await capture("revoked-undo");
    await open(active);
    await button(p, "Restore link").waitFor();
    await capture("detail-revoked");
    await p.goto(path + "?create=object");
    const combo = role(p, "combobox", "Object");
    await combo.waitFor();
    await capture("create");
    await combo.fill("deployment");
    await role(p, "option", key).click();
    await dialog.locator('input[type="password"]').fill(credentials.password);
    await capture("create-password");
    await button(dialog, "Create link").click();
    await heading(p, "Link created");
    await capture("created");
    await button(dialog, "Done").click();
    await p.goto(path + "?create=object");
    await combo.fill("deployment");
    await role(p, "option", key).click();
    await settings({ require_password: true });
    await button(dialog, "Create link").click();
    await text(dialog, "A password is required now.").waitFor();
    await capture("create-policy-changed");
    await p.goto(path + "?create=object");
    await combo.waitFor();
    await capture("create-required");
    await settings({ require_password: null, visibility: "password" });
    await p.reload();
    await text(p, "Create without a password").waitFor();
    await capture("create-no-password");
    await settings({ visibility: null });
    for (let i = 0; i < 8; i++) {
      const name = "build-" + (241 + i) + ".zip";
      await store(b, name);
      await share(b, name);
    }
    await links();
    await p.locator("thead label").first().click();
    const selected = await p.locator("tbody [type=checkbox]:checked").count();
    for (let n = 0; n < selected - 12; n++) await p.locator("tbody label:has(input:checked)").last().click();
    await button(p, "Revoke").click();
    await dialog.waitFor();
    await capture("bulk-revoke");
    const roles = (await get("/orgs/" + org.id + "/roles")).data;
    for (const [roleKey, userName] of [
      ["developer", "Jon Abel"],
      ["developer", "Ana Ruiz"],
      ["developer", "Tara King"],
      ["developer", "Alex Zhang"],
      ["viewer", "Jo Walsh"],
    ]) {
      const email = roleKey + "-" + userName.split(" ")[0] + "-" + b.name + "@example.test";
      const inv = await api("POST", "/orgs/" + org.id + "/invitations", {
        email,
        role_id: roles.find((r) => r.key === roleKey).id,
      });
      const ctx = await request.newContext({ baseURL: origin, extraHTTPHeaders: { Origin: origin } });
      const reg = await ctx.post("/api/v1/auth/register", {
        data: { name: userName, email, invitation_token: inv.token, password: credentials.password },
      });
      assert.ok(reg.ok());
      if (roleKey === "developer") {
        const r = await ctx.post("/api/v1" + base + "/shares", {
          data: { bucket_id: b.id, key, show_sender: false, max_downloads: 5 },
        });
        assert.ok(r.ok());
        const l = await r.json();
        if (userName !== "Jon Abel") {
          await ctx.dispose();
          continue;
        }
        await visit(l);
        await visit(l);
        await open(l);
        await button(p, "Edit").click();
        await dialog.getByText(/The audit log records your change/).waitFor();
        await capture("edit-other");
        await button(dialog, "Cancel").click();
        await button(p, "Revoke").click();
        await dialog.waitFor();
        await capture("revoke-other");
      }
      const alt = await browser.newPage({ storageState: await ctx.storageState(), reducedMotion: "reduce" });
      await alt.goto(path);
      if (roleKey === "developer") await role(alt, "grid", "Share links").waitFor();
      else await heading(alt, "Permission required");
      await capture(roleKey === "developer" ? "links-own" : "denied", alt);
      if (roleKey === "developer") {
        assert.equal(await role(alt, "columnheader", "Owner").count(), 0);
        await alt.goto(path + "/settings");
        await role(alt, "table", "Sharing settings").waitFor();
        assert.equal(await button(alt, "Save changes").count(), 0);
        await capture("settings-readonly", alt);
        await alt.goto(origin + "/" + org.slug + "/-/sharing");
        await heading(alt, "Permission required");
        await capture("policy-denied", alt);
      }
      if (roleKey === "viewer") {
        await alt.goto(origin + root + "/storage/" + b.name);
        await button(alt, "Actions for " + key).click();
        await role(alt, "menuitem", "Open details").waitFor();
        assert.equal(await role(alt, "menuitem", "Create signed URL").count(), 0);
        await role(alt, "menuitem", "Open details").click();
        await button(alt, "Download").waitFor();
        assert.equal(await button(alt, "Signed URL").count(), 0);
      }
      await alt.close();
      await ctx.dispose();
    }
    await links();
    await p.locator("thead label").first().click();
    await button(p, "Revoke").click();
    await dialog.waitFor();
    await capture("bulk-revoke-others");
    const archive = await bucket("design-systems-releases-and-product-screenshots-" + b.name);
    assert.equal(archive.name.length, 63);
    await store(archive, key);
    await open(await share(archive, key, { visibility: "password", password: credentials.password }));
    await capture("detail-long-bucket");
  }
  if (group === "signed") {
    const object = "build-241.zip";
    await store(b, object);
    await signedRefusals(
      p,
      origin + root + "/storage/" + b.name + "?object=" + object,
      settings,
      async () => {
        const link = await share(b, object, { visibility: "password", password: credentials.password });
        return () => api("DELETE", base + "/shares/" + link.id);
      },
      capture,
    );
    const issue = async (method) => {
      const sent = p.waitForResponse((r) => new URL(r.url()).pathname.endsWith("/presign"));
      await button(dialog, "Create signed URL").click();
      const result = await sent;
      assert.ok(result.ok());
      const signed = await result.json();
      assert.equal(signed.method, method);
      await button(dialog, "Copy signed URL").waitFor();
      return signed;
    };
    const download = await issue("GET");
    await capture("signed-url-created");
    const publicClient = await request.newContext();
    try {
      assert.ok((await publicClient.get(download.url)).ok());
      await button(dialog, "Done").click();
      await p.goto(origin + root + "/storage/" + b.name + "?object=" + object);
      await button(p, "Signed URL").click();
      await role(dialog, "radio", "Download").press("ArrowRight");
      assert.ok(await role(dialog, "radio", "Upload").isChecked());
      await capture("signed-url-upload");
      const upload = await issue("PUT");
      const data = Buffer.from("build 241");
      assert.ok((await publicClient.put(upload.url, { headers: upload.headers, data })).ok());
      assert.equal((await publicClient.get(download.url).then((r) => r.body())).equals(data), true);
      await button(dialog, "Done").click();
      await p.goto(origin + root + "/storage/" + b.name + "?object=" + object);
      await button(p, "Signed URL").click();
      await role(dialog, "radio", "Download").waitFor();
      await exposure("disabled");
      await button(dialog, "Create signed URL").click();
      await dialog.getByText(/Not created. The operator/).waitFor();
      assert.ok(await role(dialog, "radio", "Download").isChecked());
      assert.ok(await button(dialog, "Create signed URL").isDisabled());
      assert.equal(await dialog.getByLabel("Maximum size in bytes").count(), 0);
      await capture("signed-url-operator");
      await exposure("allowed");
      await settings({ require_revocable_links: true });
      const visitor = await browser.newPage({ reducedMotion: "reduce" });
      try {
        const stopped = await visitor.goto(download.url);
        assert.equal(stopped.status(), 403);
        await heading(visitor, "This link no longer works");
        await text(visitor, "Ask whoever sent it for a new one.").waitFor();
        assert.equal(await visitor.getByRole("link").count(), 0);
        await capture("closed-link-stopped", visitor);
      } finally {
        await visitor.close();
      }
      await p.goto(origin + root + "/storage/" + b.name);
      await button(p, "Actions for " + object).click();
      const denied = p
        .getByRole("menuitem")
        .filter({ hasText: "Signed URLs are not allowed in Web assets." });
      await denied.waitFor();
      assert.ok(await denied.isDisabled());
      await capture("signed-url-menu");
    } finally {
      await publicClient.dispose();
    }
  }
  if (group === "quick") {
    await p.goto(path + "?create=paste");
    await heading(p, "Share from the clipboard");
    await capture("quick-clipboard");
    await button(dialog, "Close").click();
    await p.goto(path + "?create=snippet");
    await dialog.locator("textarea").fill("Publish the release notes after the new build is available.");
    await capture("snippet");
    p.once("dialog", (d) => d.accept());
    await button(dialog, "Cancel").click();
    await links();
    await p.evaluate(async () => {
      const canvas = document.createElement("canvas");
      canvas.width = 120;
      canvas.height = 100;
      const ctx = canvas.getContext("2d");
      ctx.fillStyle = "#216e8e";
      ctx.fillRect(0, 0, 120, 100);
      ctx.fillStyle = "#b7e3da";
      ctx.fillRect(16, 16, 88, 68);
      ctx.fillStyle = "#216e8e";
      ctx.font = "bold 19px sans-serif";
      ctx.fillText("Parcel", 30, 56);
      const blob = await new Promise((res) => canvas.toBlob(res));
      const clipboardData = new DataTransfer();
      clipboardData.items.add(new File([blob], "clipboard.png", { type: "image/png" }));
      document.dispatchEvent(new ClipboardEvent("paste", { clipboardData, bubbles: true }));
    });
    await heading(p, "Share from the clipboard");
    await capture("quick-paste");
    await save();
    await heading(p, "Link created");
    await capture("quick-created");
    await button(dialog, "Done").click();
    await p.locator('[aria-label="Link workspace"]').evaluate((area, key) => {
      const dataTransfer = new DataTransfer();
      for (const name of ["product.txt", "changelog.txt", key])
        dataTransfer.items.add(new File(["With the next release"], name, { type: "text/plain" }));
      area.dispatchEvent(new DragEvent("drop", { bubbles: true, cancelable: true, dataTransfer }));
    }, key);
    await heading(p, "Share 3 files");
    await capture("quick-files");
    await choose("Keep the name");
    await save();
    await wait("Use a random name");
    await heading(p, "2 of 3 shared");
    assert.equal(await dialog.locator('[data-variant="primary"]').count(), 0);
    await capture("quick-conflict");
    await button(dialog, "Use a random name").click();
    await heading(p, "Links created");
    assert.equal(await button(dialog, "Copy all links").getAttribute("data-variant"), "primary");
    await capture("quick-results");
    await button(dialog, "Done").click();
    await input().setInputFiles([file("document.txt")]);
    await heading(p, "Share 1 file");
    let release;
    const gate = new Promise((resolve) => (release = resolve));
    await p.route("**/shares?**", async (route) => {
      if (route.request().method() === "POST") await gate;
      await route.continue();
    });
    await save();
    await wait("Continue in the background");
    await capture("quick-waiting");
    await button(dialog, "Continue in the background").click();
    release();
    await p.locator("aside").getByText("Done", { exact: true }).last().waitFor();
    await p.waitForTimeout(800);
    await capture("quick-dock");
    await button(p, "Close transfers").click();
    await input().setInputFiles([file("private-note.txt")]);
    await heading(p, "Share 1 file");
    await choose("Create a share link");
    await button(dialog, "Upload").click();
    await text(p, "Open in bucket").waitFor();
    await capture("quick-private");
    await button(dialog, "Done").click();
    await p.goto(path + "?create=snippet");
    await dialog.locator("textarea").fill("Private release");
    await settings({ require_password: true });
    await button(dialog, "Save and create link").click();
    const retry = button(dialog, "Change and try again");
    await heading(p, "Not shared yet");
    assert.equal(await retry.getAttribute("data-variant"), "primary");
    await capture("quick-policy");
    await retry.click();
    await text(dialog, "A password is required now.").waitFor();
    await capture("quick-policy-retry");
  }
  if (group === "tools") {
    await p.goto(path + "/tools");
    await heading(p, "Set up a device");
    await capture("tools");
    for (const tool of ["ShareX", "Flameshot", "cURL"]) {
      if (tool !== "ShareX") await choose(tool);
      await button(p, "Create key and set-up file").click();
      await heading(p, "Save this now. It cannot be shown again.");
      await capture("reveal-" + tool.toLowerCase());
      await dialog.locator("label").filter({ hasText: "I have stored" }).click();
      await button(dialog, "Done").click();
    }
    await role(p, "grid", "Upload keys").scrollIntoViewIfNeeded();
    await capture("tools-keys");
    await button(p, "Actions for ShareX on desk-pc").click();
    await role(p, "menuitem", "Change link expiry").click();
    await wait("Save");
    await capture("tools-expiry");
    await button(dialog, "Cancel").click();
    await button(p, "Actions for ShareX").click();
    await role(p, "menuitem", "Rotate").click();
    await wait("Rotate key");
    await capture("tools-rotate");
    await button(dialog, "Rotate key").click();
    const stored = text(dialog, "I have stored the key.");
    await stored.waitFor();
    await capture("tools-rotated");
    await stored.click();
    await button(dialog, "Done").click();
    await button(p, "Actions for ShareX").click();
    await role(p, "menuitem", "Revoke").click();
    await wait("Revoke key");
    await capture("tools-revoke");
    await button(dialog, "Cancel").click();
    await p.goto(origin + root + "/access/create");
    await text(p, "Share links").waitFor();
    await p
      .locator("label")
      .filter({ has: p.locator('[aria-label="Share links, Create"]') })
      .click();
    await heading(p, "Links this key creates");
    await capture("key-create");
    await capture("key-permissions");
    await settings({ require_password: true });
    await p.goto(path + "/tools");
    await heading(p, "Set up a device");
    await capture("tools-password");
    await settings({ require_password: null, visibility: "members", members_may_override: false });
    await p.reload();
    await heading(p, "Set up a device");
    await capture("tools-off");
  }
} finally {
  await exposure("allowed");
  await http.dispose();
  await browser.close();
}
