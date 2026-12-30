import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { setTimeout as delay } from "node:timers/promises";
import { api, dialog, field } from "../auth/steps/fixture.mjs";
import { button, role } from "../sharing/fixture.mjs";
import { stream } from "./uploads.mjs";

const MiB = 1024 ** 2;
async function available(p, base, count) {
  for (let i = 0; i < 80; i++) {
    const result = await api(p, base + "/running-uploads");
    if (result.total.uploads === count) return result;
    await delay(100);
  }
  throw Error("Expected " + count + " uploads");
}

function keepAlive(requests) {
  return setInterval(() => {
    for (const { req } of requests) req.write(Buffer.alloc(8192));
  }, 10000);
}
async function longKey(p, { base, bucketPath, usage, go, snap, wait, menu, submit, views }, presign) {
  const key = "release-archives/linux-2026-12-29/production-" + "a".repeat(45) + "-linux-x64.tar.gz";
  const upload = await stream(p, bucketPath, key, { signed: await presign(key), total: 1024 * MiB });
  const beat = keepAlive([upload]);
  try {
    const { data } = await available(p, base, 1);
    await go(usage + "/uploads", "Signed URL of the key “ci-deploy”");
    const grid = role(p, "grid", "Running uploads");
    const names = grid.locator(".filename");
    assert.equal((await names.allTextContents()).join(""), key);
    await snap("running-long", true, undefined, views);
    const viewport = p.viewportSize();
    await p.setViewportSize({ width: 320, height: 780 });
    const expand = button(p, "Expand " + key);
    await expand.waitFor();
    const height = await names.evaluateAll((nodes) => nodes.reduce((sum, el) => sum + el.clientHeight, 0));
    const line = await names.first().evaluate((el) => parseFloat(getComputedStyle(el).lineHeight));
    assert.ok(height <= 2 * line);
    assert.ok(await grid.evaluate((el) => el.scrollWidth <= el.clientWidth));
    await expand.click();
    assert.ok(await names.evaluateAll((nodes) => nodes.every((el) => el.scrollWidth <= el.clientWidth)));
    assert.ok((await names.last().boundingBox()).height > height);
    await snap("running-long-open", true, undefined, views.slice(2));
    await p.setViewportSize(viewport);
    await menu(key, "End upload");
    await role(
      p,
      "heading",
      "End the upload of “" + key.slice(0, 23) + "…" + key.slice(-24) + "”?",
    ).waitFor();
    assert.deepEqual(await dialog(p).locator("code").allTextContents(), [data[0].used_key.prefix]);
    await snap("running-long-dialog", true, undefined, views);
    await submit("End upload");
    await wait("Upload ended.");
    await available(p, base, 0);
  } finally {
    clearInterval(beat);
    upload.req.destroy();
  }
}
async function senders(p, options) {
  const { base, bucketPath, usage, admin, page, go, snap, wait, menu, submit } = options;
  const path = usage + "/uploads";
  const list = base + "/running-uploads";
  const scopes = ["object:write", "object:read"];
  const person = await api(p, base + "/api-keys", { name: "ci-deploy", scopes, expires_at: null });
  const roles = await api(p, base + "/roles");
  const role_id = roles.data.find((r) => r.key === "developer").id;
  const robot = await api(p, base + "/service-accounts", {
    name: "archive",
    description: "Store release archives",
    role_id,
  });
  const service = await api(p, base + "/service-accounts/" + robot.id + "/keys", { name: "backup", scopes });
  const sign = (key) => ({ key, method: "PUT", expires_in_seconds: 900 });
  const signed = await api(p, bucketPath + "/presign", sign("photos/park.jpg"));
  const keyed = async (key) => {
    const response = await p.request.post("/api/v1" + bucketPath + "/presign", {
      data: sign(key),
      headers: { Authorization: "Bearer " + person.token },
    });
    assert.ok(response.ok(), "Signed upload");
    return (await response.json()).url;
  };
  await longKey(p, options, keyed);
  const reader = await page();
  const roleFor = async (name, permissions) =>
    (
      await api(p, base + "/roles", {
        name,
        permissions: ["org:read", "quota:manage", ...permissions],
        description: "Manage quotas",
      })
    ).id;
  const limited = await roleFor("Project quotas", ["project:read"]);
  const hidden = await roleFor("Organization quotas", []);
  const join = async (name, email, role_id) => {
    const invite = await api(p, base + "/invitations", { email, role_id });
    await reader.context().clearCookies();
    await reader.goto("/login");
    const { user } = await api(reader, "/auth/register", {
      name,
      email,
      password: randomUUID(),
      invitation_token: invite.token,
    });
    return { id: user.id, cookies: await reader.context().cookies() };
  };
  const members = await join("Imani Bell", "imani@example.org", await roleFor("Members", ["member:read"]));
  const keys = await join("Alex Kim", "alex@example.org", await roleFor("Keys", ["api_key:read"]));
  const member = await join(
    "Lee Morgan",
    "lee@example.org",
    await roleFor("Storage quotas", ["project:read", "bucket:read"]),
  );
  const rows = role(p, "grid", "Running uploads").locator("tbody tr");
  const checkSenders = async (people, prefixes) => {
    const deploy = "The key “ci-deploy”";
    const backup = "The key “backup”";
    assert.deepEqual(await rows.locator("td:nth-last-child(2)").allTextContents(), [
      people ? "Signed URL of the key “ci-deploy”" : deploy,
      prefixes ? deploy + " of Mira Okafor" : deploy,
      prefixes ? backup + " of archive" : backup,
      people ? "Signed URL" : "Not shown",
      people ? "Mira Okafor" : "Not shown",
    ]);
  };
  const requests = [];
  let beat;
  try {
    for (const [key, options] of [
      ["builds/release.zip", { signed: await keyed("builds/release.zip") }],
      ["video/intro.mp4", { token: person.token }],
      ["archive/export.tar", { token: service.token }],
      ["photos/park.jpg", { signed: signed.url }],
      ["avatars/mira.png", {}],
    ])
      requests.push(await stream(p, bucketPath, key, { ...options, total: (5 - requests.length) * MiB }));
    beat = keepAlive(requests);
    const result = await available(p, base, 5);
    await go(path, "Signed URL of the key");
    await wait("The key “backup” of archive");
    await checkSenders(true, true);
    await snap("running-senders", true, async () => {
      const expand = button(p, "Expand builds/release.zip");
      if ((await expand.isVisible()) && (await expand.getAttribute("aria-expanded")) === "false")
        await expand.click();
    });
    await menu("builds/release.zip", "End upload");
    await snap("running-signed-key");
    await submit("Cancel");
    await go(admin, "Organizations get");
    await menu("Acme", "End running uploads");
    await wait("5 uploads hold 15 MiB");
    assert.doesNotMatch(await dialog(p).innerText(), /release.zip|ci-deploy|release-artifacts|Web assets/);
    await snap("running-admin-many", true);
    await submit("Cancel");
    await p.getByText("Acme", { exact: true }).first().click();
    await wait("Owners · ");
    await dialog(p).getByText("acme", { exact: true }).waitFor();
    await snap("organizations-details", true);
    await p.keyboard.press("Escape");
    const original = await p.context().cookies();
    await p.goto("about:blank");
    await p.context().clearCookies();
    await p.context().addCookies(member.cookies);
    await reader.context().clearCookies();
    await reader.context().addCookies(original);
    try {
      for (const [label, id, account] of [
        ["no-key"],
        ["no-bucket", limited],
        ["no-place", hidden],
        ["members", null, members],
        ["keys", null, keys],
      ]) {
        if (id) await api(reader, base + "/members/" + member.id, { role_id: id }, "PATCH");
        if (account) {
          await p.goto("about:blank");
          await p.context().clearCookies();
          await p.context().addCookies(account.cookies);
        }
        await go(path, "5 uploads hold");
        await checkSenders(account === members, account === keys);
        assert.equal(await p.getByText(/release.zip/).count(), 0);
        await snap("running-" + label, true, async () => {
          const expand = button(rows.nth(account === keys ? 1 : 0), "Expand Upload");
          if (await expand.isVisible()) await expand.click();
        });
        await button(p, "Actions for Upload").first().click();
        assert.equal(await role(p, "menuitem", "Open bucket").count(), label === "no-key" ? 1 : 0);
        await role(p, "menuitem", "End upload").click();
        await dialog(p).waitFor();
        assert.equal(await dialog(p).locator("code").count(), account === keys ? 1 : 0);
        if (account !== keys) assert.match(await dialog(p).innerText(), /revoke the key “ci-deploy” first\./);
        assert.doesNotMatch(await dialog(p).innerText(), /Not shown/);
        await snap("running-" + label + "-dialog");
        await submit("Cancel");
        if (id === hidden) {
          await snap("running-hidden-sender", true, async () => {
            const expand = button(rows.last(), "Expand Upload");
            if (await expand.isVisible()) await expand.click();
          });
          await button(p, "Actions for Upload").last().click();
          await role(p, "menuitem", "End upload").click();
          assert.doesNotMatch(await dialog(p).innerText(), /Not shown|revoke/);
          await snap("running-hidden-sender-dialog", true);
          await submit("Cancel");
        }
        if (id === hidden || account === keys) {
          for (const index of [1, 2]) await rows.nth(index).getByRole("checkbox").press("Space");
          await button(p, "End uploads").click();
          await dialog(p).waitFor();
          assert.equal(await dialog(p).locator("code").count(), account === keys ? 2 : 0);
          assert.doesNotMatch(await dialog(p).innerText(), /Not shown/);
          await snap("running-" + label + "-many", true);
          await submit("Cancel");
        }
      }
    } finally {
      await p.goto("about:blank");
      await p.context().clearCookies();
      await p.context().addCookies(original);
      await go(path, "5 uploads hold");
    }
    await api(p, list + "/end", { ids: result.data.map((u) => u.id) });
  } finally {
    clearInterval(beat);
    for (const r of requests) r.req.destroy();
    await reader.close();
  }
}

async function batch(p, { base, bucketPath, usage, go, snap, submit, wait }) {
  const requests = [];
  const beat = keepAlive(requests);
  try {
    for (let i = 0; i < 201; i++) {
      requests.push(await stream(p, bucketPath, "frames/render-" + String(i + 1).padStart(3, "0") + ".png"));
      if (i % 10 === 9) await delay(150);
    }
    await available(p, base, 201);
    await go(usage + "/uploads", "201 uploads hold");
    for (const count of [200, 201]) {
      await button(p, "Load more").click();
      await wait(count + " loaded");
    }
    await role(p, "grid", "Running uploads").getByRole("checkbox").first().press("Space");
    await wait("201 selected");
    await snap("running-batch");
    await button(p, "End uploads").click();
    await snap("running-batch-dialog");
    await submit("End uploads");
    await wait("201 uploads ended.");
    await snap("running-batch-result");
    await available(p, base, 0);
  } finally {
    clearInterval(beat);
    for (const r of requests) r.req.destroy();
  }
}

async function unfinished(p, { bucketPath, go, usage, snap }) {
  const uploads = bucketPath + "/multipart-uploads";
  const { id } = await api(p, uploads, { key: "archive.zip", content_type: "application/zip" });
  const route = uploads + "/" + id;
  try {
    const part = await p.request.put("/api/v1" + route + "/parts/1", {
      data: Buffer.alloc(MiB),
      headers: { Origin: new URL(p.url()).origin },
    });
    assert.ok(part.ok(), "Store one part");
    await go(usage + "/uploads", "What uploads still hold belongs to unfinished multipart uploads");
    await snap("running-empty-held", true);
  } finally {
    await api(p, route, undefined, "DELETE");
  }
}
async function interrupted(p, { base, storage, go, wait, snap }) {
  if (p.context().browser().browserType().name() !== "chromium") return;
  const cdp = await p.context().newCDPSession(p);
  const rate = (uploadThroughput) =>
    cdp.send("Network.emulateNetworkConditions", {
      offline: false,
      latency: 0,
      downloadThroughput: -1,
      uploadThroughput,
    });
  try {
    await cdp.send("Network.enable");
    for (const [name, code, message] of [
      ["owner", "upload_ended", "An owner or an admin of Acme ended this upload."],
      ["operator", "upload_ended_by_operator", "The operator of localhost:"],
      ...(process.env.PARCEL_STALLED_UPLOAD
        ? [
            [
              "slow",
              "upload_timeout",
              "This upload took too long, so Parcel ended it. Check the connection and try again.",
            ],
          ]
        : []),
    ]) {
      await go(storage + "/release-artifacts", "Upload");
      const file = name + ".zip";
      await rate(name === "slow" ? -1 : 64 * 1024);
      const response = p.waitForResponse(
        (r) => r.request().method() === "PUT" && r.url().endsWith("?key=" + file),
        { timeout: name === "slow" ? 345000 : 15000 },
      );
      await p
        .locator('input[type="file"]')
        .first()
        .setInputFiles({ name: file, mimeType: "application/zip", buffer: Buffer.alloc(4 * MiB) });
      const { data } = await available(p, base, 1);
      if (name === "owner") await api(p, base + "/running-uploads/end", { ids: [data[0].id] });
      if (name === "operator")
        await api(
          p,
          base.replace("/orgs/", "/admin/organizations/") + "/running-uploads/end",
          undefined,
          "POST",
        );
      await rate(-1);
      const result = await response;
      assert.equal((await result.json()).code, code);
      await wait(message);
      await snap(name === "slow" ? "dock-timeout" : "dock-" + name, true);
    }
  } finally {
    await cdp.detach();
  }
}
async function storageLimit(
  p,
  { base, bucketPath, storage, usage, admin, go, wait, menu, snap, submit, change },
) {
  const path = storage + "/release-artifacts";
  const bytes = 8192;
  const set = (body) => api(p, bucketPath, body, "PATCH");
  const put = async (name, size) => {
    const response = await p.request.put("/api/v1" + bucketPath + "/objects/content?key=" + name, {
      data: Buffer.alloc(size),
      headers: { Origin: new URL(p.url()).origin },
    });
    assert.ok(response.ok(), "Store " + name + " returned " + response.status());
  };
  await set({ quota_bytes: bytes, expected_quota_bytes: null });
  await put("release.zip", 4096);
  await go(path, "release.zip");
  const upload = p.locator('input[type="file"]').first();
  const file = (name) => ({ name, mimeType: "application/zip", buffer: Buffer.alloc(bytes) });
  await upload.setInputFiles(file("archive.zip"));
  await wait("does not fit in the storage quota");
  await wait("or up to an hour if someone is downloading it.");
  await snap("dock-storage", true);
  await upload.setInputFiles(file("release.zip"));
  await button(p, "Replace existing").click();
  await wait("after it is replaced, or up to an hour if someone is downloading it.");
  await snap("dock-replacement", true, () =>
    p.getByText("A replacement needs room").scrollIntoViewIfNeeded(),
  );
  await put("readme.txt", 4096);
  await go(path, "The storage quota of release-artifacts is reached.");
  const delayNotice =
    "A deleted object frees its room after about five minutes, or up to an hour if someone is downloading it.";
  await wait(delayNotice);
  await snap("storage-full", true);
  await menu("readme.txt", "Delete object");
  await submit("Delete object");
  const released =
    "Its room is free after about five minutes, or up to an hour if someone is downloading it.";
  await wait(released);
  assert.ok(await button(p, "Upload").first().isDisabled());
  await snap("deleted-full", false, () => wait(released));
  await go(usage, "4 KiB of deleted objects still count.");
  await snap("usage-deleted", true);
  const bar = p.getByRole("progressbar", { name: /4 KiB deleted, still counted/ }).first();
  await bar.waitFor();
  await snap("usage-deleted-tooltip", false, async () => {
    await bar.focus();
    await p.keyboard.press("Shift+Tab");
    await p.keyboard.press("Tab");
    await p.getByRole("tooltip").filter({ hasText: "4 KiB deleted, still counted" }).waitFor();
  });
  await go(admin, "Organizations get");
  await snap("organizations-deleted");
  await change("Acme");
  await wait("4 KiB deleted, still counted");
  await snap("operator-deleted", true);
  await submit("Cancel");
  await set({
    quota_bytes: null,
    expected_quota_bytes: bytes,
    quota_objects: 1,
    expected_quota_objects: null,
  });
  await go(path, "The object quota of release-artifacts is reached.");
  assert.equal(await p.getByText(/five minutes/).count(), 0);
  await snap("object-full", true);
  await set({ quota_objects: null, expected_quota_objects: 1 });
  await put("cover.png", 4096);
  const limit = 3 * 4096;
  const quota = (quota_bytes, expected_quota_bytes) =>
    api(p, base + "/quota", { quota_bytes, expected_quota_bytes }, "PATCH");
  await quota(limit, null);
  await go(usage, "The storage quota of Acme is reached");
  await wait(delayNotice);
  await snap("usage-owner-full", true, () =>
    p.getByText(delayNotice).evaluate((el) => el.scrollIntoView({ block: "center" })),
  );
  await go(path, "The storage quota of Acme is reached.");
  await role(p, "grid", "Objects").getByRole("row").filter({ hasText: "cover.png" }).press("Control+a");
  await wait("2 selected");
  await button(p, "Delete").click();
  await button(dialog(p), "Delete 2 objects").click();
  await wait("Their room is free after about five minutes, or up to an hour if someone is downloading them.");
  await snap("deleted-many", true);
  await submit("Done");
  await quota(null, limit);
}
async function limits(p, { user, go, snap, wait }) {
  const endpoint = "/admin/accounts/" + user.id + "/organization-limit";
  await api(p, "/orgs", { name: "Woodland", slug: "woodland" });
  for (const n of [2, 1, 0]) {
    await api(p, endpoint, { organization_limit: null }, "PUT");
    await go("/orgs", "Create organization");
    await button(p, "Create organization").click();
    await field(p, "Organization name").fill("Northwind");
    await field(p, "Organization slug").fill("northwind");
    await api(p, endpoint, { organization_limit: n }, "PUT");
    await button(dialog(p), "Create organization").click();
    await wait("Not created.");
    await wait(
      n === 2 ? "Delete one, or ask" : n ? "Delete 2, or ask" : "Ask the operator of this instance for more.",
    );
    await snap("creation-refused-" + n);
  }
}
export async function live(p, options) {
  for (const [name, run] of Object.entries({
    storageLimit,
    senders,
    unfinished,
    interrupted,
    batch,
    limits,
  })) {
    if (!process.env.CASES || process.env.CASES.split(",").includes(name)) await run(p, options);
  }
}
