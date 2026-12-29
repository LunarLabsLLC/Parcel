import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { request } from "node:http";
import { setTimeout as delay } from "node:timers/promises";
import { api, dialog } from "../auth/steps/fixture.mjs";
import { availability } from "../auth/states.mjs";
import { fail } from "../auth/steps/states.mjs";
import { button, role } from "../sharing/fixture.mjs";

const GiB = 1024 ** 3;
export async function conflicts(
  p,
  {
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
  },
) {
  for (const [tag, path, name] of [
    ["organization", base + "/quota", null],
    ["project", projectPath + "/quota", projectName],
    ["bucket", bucketPath, bucketName],
    ["bucket-edit", bucketPath, bucketName],
  ]) {
    const edit = tag === "bucket-edit";
    const action = edit ? "Save changes" : "Change quotas";
    const read = async () =>
      edit || tag === "bucket"
        ? api(p, path)
        : tag === "project"
          ? api(p, projectPath + "/usage")
          : (await api(p, base + "/usage")).total;
    const original = await read();
    for (const both of edit ? [false] : [false, true]) {
      await go(edit ? storage : usage, edit ? bucketName : "Quotas of Acme");
      if (edit) await menu(name, "Edit bucket");
      else {
        if (tag === "bucket") await button(p, "Expand " + projectName).click();
        await change(name);
      }
      const before = await read();
      const entered = both ? 160 : 150;
      await quota("bytes").fill(String(entered));
      if (both) await quota("objects").fill("75000");
      await api(
        p,
        path,
        {
          quota_bytes: both ? null : 185 * GiB,
          expected_quota_bytes: before.quota_bytes,
          quota_objects: both ? 85000 : 83000,
          expected_quota_objects: before.quota_objects,
        },
        "PATCH",
      );
      const response = p.waitForResponse((r) => r.request().method() === "PATCH");
      await button(dialog(p), action).click();
      assert.equal((await response).status(), 409);
      await dialog(p)
        .getByText(/Not changed\./)
        .first()
        .waitFor();
      assert.equal(await quota("bytes").inputValue(), String(entered));
      assert.equal(await quota("objects").inputValue(), both ? "75000" : "83000");
      await snap(tag + "-conflict" + (both ? "-both" : ""), true);
      await submit(action);
      const after = await read();
      assert.equal(after.quota_bytes, entered * GiB);
      assert.equal(after.quota_objects, both ? 75000 : 83000);
    }
    const after = await read();
    await api(
      p,
      path,
      {
        quota_bytes: original.quota_bytes,
        quota_objects: original.quota_objects,
        expected_quota_bytes: after.quota_bytes,
        expected_quota_objects: after.quota_objects,
      },
      "PATCH",
    );
  }
}

export async function stream(p, bucketPath, key, { token, signed, total = 1024 ** 2 } = {}) {
  const origin = new URL(p.url()).origin;
  const cookie = (await p.context().cookies()).map((c) => c.name + "=" + c.value).join("; ");
  const source = new URL(
    signed ?? "/api/v1" + bucketPath + "/objects/content?key=" + encodeURIComponent(key),
    process.env.PARCEL_API_ORIGIN ?? origin,
  );
  assert.ok(["localhost", "127.0.0.1"].includes(source.hostname));
  const result = Promise.withResolvers();
  const req = request(
    source,
    {
      method: "PUT",
      headers: {
        ...(signed ? {} : token ? { Authorization: "Bearer " + token } : { Origin: origin, Cookie: cookie }),
        "Content-Type": "application/octet-stream",
        "Content-Length": total,
        "Idempotency-Key": randomUUID(),
      },
    },
    async (res) => {
      let body = "";
      for await (const chunk of res) body += chunk;
      result.resolve([res.statusCode, body]);
    },
  );
  req.on("error", (e) => result.resolve([0, e.code]));
  req.write(Buffer.alloc(4096));
  return { req, answer: result.promise, finish: () => req.end(Buffer.alloc(total - 4096)) };
}
async function hold(p, bucketPath, base, key, consume) {
  const { req, answer, finish } = await stream(p, bucketPath, key);
  try {
    let row;
    for (let i = 0; i < 40 && !row; i++) {
      row = (await api(p, base + "/running-uploads")).data.find((u) => u.key === key);
      if (!row) await delay(100);
    }
    if (!row) {
      finish();
      throw Error("No running upload: " + (await answer)[0]);
    }
    await consume(row);
    finish();
    const [status, body] = await answer;
    assert.equal(status, 403);
    return JSON.parse(body).code;
  } finally {
    req.destroy();
  }
}
export async function running(p, { base, bucketPath, usage, admin, go, menu, wait, submit, snap }) {
  const path = usage + "/uploads";
  const empty = "No running upload holds room in Acme.";
  await go(usage, "Quotas of Acme");
  await role(p, "link", "Running uploads").first().click();
  await wait(empty);
  await snap("running-empty", true);
  const code = await hold(p, bucketPath, base, "builds/client.zip", async () => {
    await button(p, "Refresh").click();
    await button(p, "Actions for builds/client.zip").waitFor();
    await snap("running-live", true);
    await menu("builds/client.zip", "End upload");
    await snap("running-single", true);
    await submit("End upload");
    await wait("Upload ended.");
    await wait(empty);
    await snap("running-ended");
  });
  assert.equal(code, "upload_ended");
  await go(admin, "Organizations get");
  await menu("Acme", "End running uploads");
  await wait(empty);
  await snap("running-admin-empty", true);
  await button(dialog(p), "Close").last().click();
  const operator = await hold(p, bucketPath, base, "builds/owner-only.zip", async () => {
    await menu("Acme", "End running uploads");
    await button(dialog(p), "End uploads").waitFor();
    assert.doesNotMatch(await dialog(p).innerText(), /owner-only|release-artifacts|Web assets/);
    await snap("running-admin", true);
    await submit("End uploads");
    await wait("Ended 1 upload of Acme.");
    await snap("running-admin-ended");
  });
  assert.equal(operator, "upload_ended_by_operator");
  await go(path, empty);
  await go("/acme/web-assets/activity?scope=org", "Ended 1 running upload");
  await wait("Instance operator");
  await p.getByText("Ended upload", { exact: true }).filter({ visible: true }).first().click();
  await wait("release-artifacts");
  await snap("running-activity", true);
}
export async function runningStates(
  p,
  { base, usage, admin, menu, go, snap, configure, pause, check, submit },
) {
  const path = usage + "/uploads";
  const endpoint = base + "/running-uploads";
  const stop = endpoint + "/end";
  const stamp = (seconds) => new Date(Date.now() - seconds * 1000).toISOString();
  const upload = (key, held, received, by, age, extra = {}) => ({
    id: randomUUID(),
    project: { id: randomUUID(), slug: "web-assets", name: "Web assets" },
    bucket: { id: randomUUID(), name: "release-artifacts" },
    key,
    held_bytes: held,
    held_objects: 1,
    received_bytes: received,
    sent_by: { type: "user", id: randomUUID(), name: by },
    used_key: null,
    part_number: null,
    started_at: stamp(1800),
    last_progress_at: stamp(age),
    ...extra,
  });
  const key = (name, owner) => ({ name, owner, id: randomUUID(), prefix: "pcl_" + randomUUID().slice(-12) });
  const rows = [
    upload("builds/app-4.2.0.zip", GiB, 24 * 1024 ** 2, "Signed URL", 12, {
      sent_by: { type: "signed_url", id: null, name: "Signed URL" },
      used_key: key("ci-deploy", null),
    }),
    upload("video/intro.mp4", 64 * 1024 ** 2, 12 * 1024 ** 2, "Jon Abel", 2, {
      part_number: 7,
      held_objects: 0,
      used_key: key("backup", "Jon Abel"),
      bucket: { id: randomUUID(), name: "site" },
    }),
    upload("avatars/7f3a.png", 102400, 102400, "Mira Okafor", 0),
    upload(null, 32768, 16384, "Jon Abel", 60),
    upload(null, 16384, 8000, "Mira Okafor", 20, { project: null, bucket: null }),
  ];
  const total = (items) => ({
    uploads: items.length,
    held_bytes: items.reduce((n, u) => n + u.held_bytes, 0),
    held_objects: items.reduce((n, u) => n + u.held_objects, 0),
  });
  const list = "**/api/v1" + endpoint + "**";
  let show = rows;
  await p.route(list, (route) => {
    if (route.request().method() !== "GET") return route.fallback();
    const more = new URL(route.request().url()).searchParams.has("cursor");
    return route.fulfill({
      json: {
        total: total(show),
        data: more ? show.slice(2) : show.slice(0, 3),
        next_cursor: !more && show.length > 3 ? "more" : null,
      },
    });
  });
  const first = button(p, "Actions for " + rows[0].key);
  await availability(p, path, endpoint + "?*", "running", first, check);
  await p
    .getByText(/Connection lost/)
    .first()
    .waitFor({ state: "hidden" });
  await pause(
    endpoint + "?*",
    () => button(p, "Refresh").click(),
    role(p, "status", "Refreshing"),
    "running-refreshing",
  );
  await button(p, "Load more").waitFor();
  await snap("running-partial");
  await button(p, "Load more").click();
  await p.getByText("5 loaded", { exact: true }).waitFor();
  await snap("running", true);
  await snap("running-details", false, async (page) => {
    const expand = button(page, "Expand " + rows[1].key);
    if ((await expand.isVisible()) && (await expand.getAttribute("aria-expanded")) === "false")
      await expand.click();
  });
  await menu(rows[1].key, "End upload");
  await snap("running-part", true);
  await submit("Cancel");
  await menu(rows[0].key, "End upload");
  await snap("running-key", true);
  await submit("Cancel");
  await button(p, "Actions for Upload").last().click();
  assert.equal(await role(p, "menuitem", "Open bucket").count(), 0);
  await p.keyboard.press("Escape");
  const grid = role(p, "grid", "Running uploads");
  const pick = async (i) => grid.locator("tbody tr").nth(i).getByRole("checkbox").press("Space");
  await pick(0);
  await pick(1);
  await pick(2);
  await p.getByText(/3 selected/).waitFor();
  await snap("running-selected", true);
  await button(p, "End uploads").click();
  await snap("running-many", true);
  await fail(p, stop, 503, "unavailable");
  await submit("End uploads");
  const failure = p.getByText("Parcel could not finish this request.");
  await failure.waitFor();
  assert.equal(await grid.getByRole("alert").count(), 0);
  assert.equal(await grid.locator("tbody tr[data-selected]").count(), 3);
  await check(p, "running-failure");
  await p.route(
    "**/api/v1" + stop,
    (route) => {
      const { ids } = route.request().postDataJSON();
      assert.deepEqual(
        ids,
        rows.slice(0, 3).map((u) => u.id),
      );
      show = rows.slice(3);
      return route.fulfill({
        json: {
          total: { uploads: 2, held_bytes: rows[0].held_bytes + rows[1].held_bytes, held_objects: 1 },
          ended: ids.slice(0, 2),
          not_running: ids.slice(2),
        },
      });
    },
    { times: 1 },
  );
  await button(p, "End uploads").click();
  await pause(
    stop,
    () => submit("End uploads"),
    grid.getByRole("status", { name: "Working" }).first(),
    "running-pending",
  );
  await p.getByText("2 uploads ended. 1 had ended already.").waitFor();
  await failure.waitFor({ state: "hidden" });
  await first.waitFor({ state: "hidden" });
  await check(p, "running-already");
  await button(p, "Actions for Upload").first().click();
  await role(p, "menuitem", "End upload").click();
  await fail(p, stop, 503, "unavailable");
  await submit("End upload");
  const alert = grid.getByRole("alert");
  await alert.waitFor();
  assert.ok((await alert.boundingBox()).width >= (await grid.boundingBox()).width - 64);
  await snap("running-row-failure", true);
  const long = "release-archives/linux-2026-12-29/production-" + "a".repeat(45) + "-linux-x64.tar.gz";
  show = [{ ...rows[0], id: randomUUID(), key: long }];
  const viewport = p.viewportSize();
  await p.setViewportSize({ width: 320, height: 780 });
  await button(p, "Refresh").click();
  const expand = button(p, "Expand " + long);
  await expand.waitFor();
  const names = grid.locator(".filename");
  assert.equal((await names.allTextContents()).join(""), long);
  const height = await names.evaluateAll((nodes) => nodes.reduce((sum, el) => sum + el.clientHeight, 0));
  const line = await names.first().evaluate((el) => parseFloat(getComputedStyle(el).lineHeight));
  assert.ok(height <= 2 * line);
  assert.ok(await grid.evaluate((el) => el.scrollWidth <= el.clientWidth));
  await snap("running-long", true);
  await expand.click();
  assert.ok(await names.evaluateAll((nodes) => nodes.every((el) => el.scrollWidth <= el.clientWidth)));
  assert.ok((await names.last().boundingBox()).height > height);
  await snap("running-long-open", true, undefined, [
    [390, 844],
    [320, 780],
  ]);
  await p.setViewportSize(viewport);
  await menu(long, "End upload");
  await role(
    p,
    "heading",
    'End the upload of "' + long.slice(0, 23) + "…" + long.slice(-24) + '"?',
  ).waitFor();
  await snap("running-long-dialog", true);
  await submit("Cancel");
  show = [rows[0], { ...rows[1], used_key: { ...rows[1].used_key, prefix: null, owner: null } }];
  await go(path);
  await first.waitFor();
  await grid.locator("thead label").click();
  await p.getByText(/2 selected/).waitFor();
  await button(p, "End uploads").click();
  await dialog(p).waitFor();
  assert.deepEqual(await dialog(p).locator("code").allTextContents(), [rows[0].used_key.prefix]);
  assert.match(await dialog(p).innerText(), /, "backup" first\./);
  await snap("running-mixed-prefixes-fixture", true);
  await submit("Cancel");
  await p.unroute(list);
  await go(path, "What uploads still hold");
  await snap("running-empty-held", true);
  configure({ suspended: true });
  await go(path, "has suspended Acme");
  await check(p, "running-suspended");
  configure({});
  const scope = "/admin/organizations/" + base.split("/").at(-1) + "/running-uploads";
  await p.route("**/api/v1" + scope, (route) => route.fulfill({ json: total(rows) }));
  await go(admin, "Organizations get");
  await menu("Acme", "End running uploads");
  await button(dialog(p), "End uploads").waitFor();
  await snap("running-admin-many", true);
  await fail(p, scope + "/end", 503, "unavailable");
  await button(dialog(p), "End uploads").click();
  await dialog(p).getByText("Parcel could not finish this request.").waitFor();
  await check(p, "running-admin-error");
  await p.context().setOffline(true);
  await dialog(p).getByText("Connection lost.").waitFor();
  await check(p, "running-admin-offline");
  await p.context().setOffline(false);
  await submit("Cancel");
  await p.unroute("**/api/v1" + scope);
}
