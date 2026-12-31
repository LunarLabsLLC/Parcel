import assert from "node:assert/strict";
import { mkdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const directory =
  process.env.PARCEL_SCREENSHOTS ??
  fileURLToPath(new URL("../../../../docs/design/reviews/screens/phase2-sharing/", import.meta.url));
const suite = process.env.PARCEL_TEST_TWO_STEP;
const invitationReview =
  suite === "invitations" ||
  suite === "instance-invitations" ||
  (suite === "recovery" && process.env.PARCEL_RECOVERY_CASE === "manage");
export const sizes = [
  [1440, invitationReview ? 900 : 960],
  [1024, 900],
  [768, 1024],
  [390, 844],
];
export const variants = [
  [320, 780],
  [1440, 900, "1440-compact"],
  [720, 450, "zoom-200"],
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
  if (name === "settings-invalid" || name === "settings-offline-folder")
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
  if (name === "settings-changed") {
    const notice = page.getByText("These settings changed while this page was open.", { exact: true });
    assert.ok(
      await notice.evaluate((el) => {
        const box = el.getBoundingClientRect();
        return (
          box.top >= 0 &&
          box.bottom <= innerHeight &&
          el.contains(document.elementFromPoint(box.left + 2, box.top + 2))
        );
      }),
      "Changed settings warning visible at " + width,
    );
    assert.equal(await page.getByText("Sharing settings saved", { exact: true }).count(), 0);
  }
  if (width >= 768) {
    const wrapped = await page.locator("tr[data-rule] > th").evaluateAll((headings) =>
      headings
        .filter((h) => {
          const range = document.createRange();
          range.selectNodeContents(h);
          return range.getClientRects().length > 1;
        })
        .map((h) => h.textContent),
    );
    assert.deepEqual(wrapped, [], "Wrapped rule at " + width);
    const project = page.locator("table[data-project]");
    if (await project.count()) {
      const sizes = await project.evaluate((table) => {
        const expiry = table.querySelector("[data-rule=default_expires_in_seconds] button .truncate");
        const rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
        return {
          first: table.querySelector("thead th").getBoundingClientRect().width / rem,
          readOnly: table.querySelectorAll("thead th").length === 3,
          table: table.getBoundingClientRect().width / rem,
          clipped: expiry && expiry.scrollWidth > expiry.clientWidth,
        };
      });
      assert.ok(sizes.first <= 11, name + " Rule width at " + width);
      if (sizes.readOnly) assert.ok(sizes.table <= 48, name + " read-only width at " + width);
      assert.ok(!sizes.clipped, name + " clipped lifetime at " + width);
    }
  }
  if (name.startsWith("key-"))
    assert.ok(await page.evaluate(() => document.documentElement.scrollHeight <= innerHeight + 1), name);
  if (name === "signed-url-menu")
    await page
      .getByRole("menuitem")
      .filter({ hasText: "Signed URLs are not allowed in Web assets." })
      .waitFor();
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

export async function capture(page, name, prepare, activeSession, views = sizes) {
  const original = page.viewportSize();
  const session = activeSession ?? (await page.context().newCDPSession(page));
  const expanded = page.locator('tr[data-rule]:has(button[aria-expanded="true"])');
  const field = (await expanded.count()) ? await expanded.getAttribute("data-rule") : null;
  const trigger = field ? page.locator('[data-rule="' + field + '"] button') : null;
  try {
    for (const [width, height, label = width, touch = width <= 390] of views) {
      const compact = label === "1440-compact";
      const zoom = label === "zoom-200";
      if (name === "links-menu" && !touch) continue;
      if (trigger) {
        await page.keyboard.press("Escape");
        await page.getByRole("listbox").waitFor({ state: "hidden" });
      }
      await session.send("Emulation.setTouchEmulationEnabled", { enabled: touch });
      await page.setViewportSize({ width, height });
      if (zoom)
        await session.send("Emulation.setDeviceMetricsOverride", {
          width,
          height,
          mobile: false,
          deviceScaleFactor: 2,
        });
      await page.waitForFunction(
        (coarse) => matchMedia(coarse ? "(pointer: coarse)" : "(hover: hover) and (pointer: fine)").matches,
        touch,
      );
      if (!touch) await page.mouse.move(0, 0);
      if (trigger) {
        await trigger.click();
        await page.getByRole("listbox").waitFor();
      }
      for (const colorScheme of compact && !invitationReview ? ["light"] : ["light", "dark"]) {
        await page.emulateMedia({ colorScheme });
        if (name === "closed-link-stopped")
          await page.waitForFunction(
            (theme) => matchMedia("(prefers-color-scheme: " + theme + ")").matches,
            colorScheme,
          );
        else
          await page.waitForFunction(
            (theme) => document.documentElement.dataset.theme === theme,
            colorScheme,
          );
        if (compact)
          await page.evaluate(() => {
            document.documentElement.dataset.density = "compact";
          });
        await prepare?.(page, name);
        if (name !== "closed-link-stopped") await frame(page, name);
        await verify(page, name, width);
        if (trigger) {
          const control = await trigger.boundingBox();
          const menu = await page.locator(".popup:has([role=listbox])").boundingBox();
          assert.ok(
            Math.abs(control.x - menu.x) <= Math.max(1, menu.width - control.width),
            name + " list position at " + width,
          );
        }
        const snap = (state) =>
          page.screenshot({
            path: join(directory, state + "-" + label + "-" + colorScheme + ".png"),
            scale: "css",
            style:
              name === "codes-leave" || name === "account-secret-leave"
                ? '[role="dialog"] code { visibility: hidden !important }'
                : undefined,
            mask:
              name === "invitation-link-shown"
                ? [page.getByRole("dialog").locator("output")]
                : name.startsWith("account-secret-") && name !== "account-secret-leave"
                  ? [page.getByRole("dialog").locator("code")]
                  : name === "signed-url-created"
                    ? [page.getByRole("dialog").locator(".well code")]
                    : name !== "codes-leave" && /^(setup-|codes-|replace-|app-)/.test(name)
                      ? [
                          page
                            .locator('[role="dialog"]')
                            .locator(
                              'img[alt="Code to scan for an authenticator app"],li code,div:has(> button[aria-label="Copy key"]) > code',
                            ),
                        ]
                      : [],
            maskColor: "#746675",
            animations: "disabled",
            caret: "hide",
          });
        await snap(name);
        if (name === "links" && width === 1440) await mouse(page, snap);
      }
      if (suite === "instance-invitations" && name === "menu") {
        await page.keyboard.press("Escape");
        await page.getByRole("menu").waitFor({ state: "hidden" });
      }
      if (compact)
        await page.evaluate(() => {
          document.documentElement.dataset.density = "comfortable";
        });
      if (zoom) await session.send("Emulation.clearDeviceMetricsOverride");
    }
    console.log(name);
  } finally {
    await session.send("Emulation.setTouchEmulationEnabled", { enabled: false });
    if (!activeSession) await session.detach();
    await page.setViewportSize(original);
    await page.emulateMedia({ colorScheme: "light" });
  }
}
