import assert from "node:assert/strict";
import { mkdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const directory =
  process.env.PARCEL_SCREENSHOTS ??
  fileURLToPath(new URL("../../../../docs/design/reviews/screens/phase2-sharing/", import.meta.url));
const sizes = [
  [1440, 960],
  [1024, 900],
  [768, 1024],
  [390, 844],
];
mkdirSync(directory, { recursive: true });

async function frame(page, name) {
  if (["settings-signed", "settings-locked", "policy-signed"].includes(name))
    await page
      .locator("[data-rule=require_revocable_links]")
      .evaluate((el) => el.scrollIntoView({ block: "center" }));
  if (name === "settings-no-bucket")
    await page
      .locator("[data-rule=default_bucket_id]")
      .evaluate((el) => el.scrollIntoView({ block: "center" }));
  if (name === "settings-invalid")
    await page.locator("[data-rule=folder]").evaluate((el) => el.scrollIntoView({ block: "center" }));
  if (name === "tools-error")
    await page.getByRole("button", { name: "Try again" }).first().scrollIntoViewIfNeeded();
  if (name === "tools-keys") await page.getByRole("grid", { name: "Upload keys" }).scrollIntoViewIfNeeded();
  if (name === "quick-policy-retry" || name === "create-policy-changed")
    await page
      .locator("input[type=password]")
      .first()
      .evaluate((el) => el.scrollIntoView({ block: "center" }));
  if (name === "key-create") await page.locator("main .scroll").evaluate((el) => el.scrollTo(0, 0));
  if (name === "key-permissions")
    await page
      .getByText("Share links", { exact: true })
      .first()
      .evaluate((el) => el.scrollIntoView({ block: "center" }));
  await page.evaluate(async () => {
    await document.fonts.ready;
    await new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve)));
  });
}

async function verify(page, name, width) {
  assert.ok(
    await page.evaluate(
      (width) => innerWidth === width && document.documentElement.scrollWidth <= width,
      width,
    ),
    name,
  );
  assert.ok(
    await page
      .locator("main")
      .evaluate((main) => !main.querySelector(".scroll") || main.scrollHeight <= main.clientHeight + 1),
    name + " main scroll at " + width,
  );
  if (name.startsWith("key-"))
    assert.ok(await page.evaluate(() => document.documentElement.scrollHeight <= innerHeight + 1), name);
  if (name === "links-menu") await page.getByRole("menuitem", { name: "Link summary" }).waitFor();
  if (width === 390 && name === "quick-clipboard") await page.getByPlaceholder("Paste here").waitFor();
  if (name === "links") {
    const grid = page.getByRole("grid", { name: "Share links" });
    assert.equal(await grid.getByRole("columnheader", { name: "Status" }).count(), width === 390 ? 0 : 1);
    if (width === 390)
      assert.ok(
        await grid.locator("tbody tr").evaluateAll((rows) => rows.every((r) => r.offsetHeight === 56)),
      );
    if (width === 1440 || width === 390)
      assert.ok(
        await grid
          .locator(".filename")
          .evaluateAll((cells) =>
            cells.every((el) =>
              [...el.querySelectorAll(".truncate,bdi")].every(
                (text) => text.scrollWidth <= text.clientWidth + 1,
              ),
            ),
          ),
      );
  }
  if (
    (name.startsWith("detail") && name !== "detail-error") ||
    name === "revoked-undo" ||
    name === "revoke-other"
  ) {
    assert.ok(
      await page.evaluate(() => document.documentElement.scrollHeight <= innerHeight + 1),
      name + " outer scroll",
    );
    const route = page.locator("small").filter({ hasText: /^link · / });
    assert.ok(
      await route.first().evaluate((el) => {
        const line = el.parentElement.parentElement.parentElement;
        return (
          line.scrollHeight <= line.clientHeight + 1 &&
          line.scrollWidth <= line.clientWidth + 1 &&
          el.clientHeight <= parseFloat(getComputedStyle(el).lineHeight) + 1
        );
      }),
      name + " route at " + width,
    );
  }
}

async function mouse(page, snap) {
  const grid = page.getByRole("grid", { name: "Share links" });
  const buttons = grid.getByRole("button", { name: "Open page" });
  const visible = () =>
    buttons.evaluateAll((nodes) => nodes.filter((el) => Number(getComputedStyle(el).opacity) > 0).length);
  assert.equal(await visible(), 0);
  await snap("links-rest");
  await grid.locator("tbody tr").first().hover();
  assert.equal(await visible(), 1);
  await snap("links-hover");
  await page.mouse.move(0, 0);
}

export async function capture(page, name) {
  const session = await page.context().newCDPSession(page);
  try {
    for (const [width, height] of sizes) {
      const touch = width === 390;
      if (name === "links-menu" && !touch) continue;
      await session.send("Emulation.setTouchEmulationEnabled", { enabled: touch });
      await page.setViewportSize({ width, height });
      await page.waitForFunction(
        (coarse) => matchMedia(coarse ? "(pointer: coarse)" : "(hover: hover) and (pointer: fine)").matches,
        touch,
      );
      if (!touch) await page.mouse.move(0, 0);
      for (const colorScheme of ["light", "dark"]) {
        await page.emulateMedia({ colorScheme });
        await page.waitForFunction((theme) => document.documentElement.dataset.theme === theme, colorScheme);
        await frame(page, name);
        await verify(page, name, width);
        const snap = (label) =>
          page.screenshot({
            path: join(directory, label + "-" + width + "-" + colorScheme + ".png"),
            mask: name === "signed-url-created" ? [page.getByRole("dialog").locator(".well code")] : [],
            maskColor: "#746675",
            animations: "disabled",
            caret: "hide",
          });
        await snap(name);
        if (name === "links" && width === 1440) await mouse(page, snap);
      }
    }
    console.log(name);
  } finally {
    await session.send("Emulation.setTouchEmulationEnabled", { enabled: false });
    await session.detach();
    await page.setViewportSize({ width: sizes[0][0], height: sizes[0][1] });
    await page.emulateMedia({ colorScheme: "light" });
  }
}
