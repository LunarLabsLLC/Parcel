import assert from "node:assert/strict";
import { api, dialog, field, register } from "../../auth/steps/fixture.mjs";
import { hold, lose } from "../../auth/steps/recovery.mjs";
import { fail } from "../../auth/steps/states.mjs";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { action, authorize, seed } from "../instance.mjs";

const path = "/admin/audit-settings";
const endpoint = "**/api/v1" + path;
const route = "/admin/audit/retention";
const events = "**/api/v1/admin/audit-events**";
const change = "Changed log retention";

export async function run({ page, setup, check, sql }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const days = field(p, "Keep events for");
  const review = button(p, "Review change");
  const save = button(dialog(p), "Save limit");
  const log = role(p.locator("main"), "link", "Audit log");
  const settings = button(p, "Retention");
  const link = role(p, "link", "Review retention");
  const marked = role(p, "link", "Audit log · Deletion waiting");
  const footer = p.locator(".status");
  const snap = (label, prepare) => check(p, label, undefined, { prepare });
  const end = (label) => snap(label, () => footer.scrollIntoViewIfNeeded());
  const reads = [];
  let writes = 0;
  p.on("request", (request) => {
    const url = new URL(request.url());
    if (url.pathname.endsWith("/admin/audit-events")) reads.push(url.searchParams);
    if (request.method() === "PUT" && url.pathname.endsWith(path)) writes++;
  });
  const loading = await hold(p, endpoint);
  await p.goto(route + "?days=30");
  await loading.sent;
  await p.locator('[data-layout="form"]').waitFor();
  await snap("loading");
  loading.release();
  await days.waitFor();
  assert.equal(await days.inputValue(), "365");
  assert.equal(new URL(p.url()).search, "");
  assert.ok(await review.isDisabled());
  await snap("default");
  for (const value of ["", "29", "3651", "30.5", "3e2"]) {
    await days.fill(value);
    await text(p, "30 to 3,650 days. The default is 365 days.").waitFor();
    assert.equal(await text(p, "Enter a whole number from 30 to 3,650.").count(), 0);
    if (value === "29") await days.press("Enter");
    else await days.blur();
    await text(p, "Enter a whole number from 30 to 3,650.").waitFor();
    assert.ok(await review.isDisabled());
    if (!value || value === "29") await snap(value ? "invalid" : "empty");
  }
  await days.fill("30");
  await days.press("Tab");
  assert.ok(await review.evaluate((el) => el.matches(":focus-visible")));
  await snap("review-focus");
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost\./)
    .first()
    .waitFor();
  assert.ok(await review.isDisabled());
  await snap("offline");
  await p.context().setOffline(false);
  await review.click();
  await dialog(p)
    .getByText(/Events older than 30 days will be deleted on/)
    .waitFor();
  await snap("shorten");
  await button(dialog(p), "Cancel").click();
  assert.equal(writes, 0);
  await review.click();
  sql("UPDATE sessions SET authenticated_at = now() - interval '6 minutes'");
  await save.click();
  await p.getByText(/last 5 minutes/).waitFor();
  await snap("recent");
  await authorize(p, pwd);
  await save.waitFor();
  assert.equal(writes, 1);
  assert.equal((await api(p, path)).retention_days, 365);
  const saving = await hold(p, endpoint);
  await save.click();
  await saving.sent;
  await snap("saving");
  const updated = p.waitForResponse(endpoint);
  saving.release();
  assert.equal((await updated).status(), 200);
  await dialog(p).waitFor({ state: "hidden" });
  const pending = await api(p, path);
  assert.equal(pending.retention_days, 30);
  assert.equal(pending.replaced_days, 365);
  assert.ok(pending.deletion_starts_at);
  const scheduled = new Date(pending.deletion_starts_at).toLocaleDateString("en-GB", {
    dateStyle: "medium",
    timeZone: "UTC",
  });
  const sentence = (n) => "Events older than " + n + " days will be deleted on " + scheduled + ".";
  await text(p, "To cancel the deletion, set 365 days or more.").waitFor();
  await marked.waitFor();
  await snap("pending");
  assert.equal(reads.length, 0);
  const opening = await hold(p, events);
  const reread = p.waitForResponse(endpoint);
  await log.click();
  await opening.sent;
  assert.equal((await reread).status(), 200);
  await link.waitFor();
  await p.locator('[data-layout="table"]').waitFor();
  await snap("log-loading");
  opening.release();
  await text(footer, sentence(30)).waitFor();
  await snap("log-pending");
  await button(p, "Load newest events").press("Tab");
  assert.ok(await settings.evaluate((el) => el.matches(":focus-visible")));
  await snap("retention-focus", async () => {
    if (p.viewportSize().width === 390) assert.ok((await settings.boundingBox()).height >= 44);
  });
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost\./)
    .first()
    .waitFor();
  await link.waitFor();
  await snap("log-offline");
  await p.context().setOffline(false);
  await p
    .getByText(/Connection lost\./)
    .first()
    .waitFor({ state: "hidden" });
  if (process.env.PARCEL_SCREENSHOTS) {
    await snap("configuration", async () => {
      const input = role(p, "combobox", "Action");
      if (!(await input.isVisible())) await button(p, "Filters").click();
      await input.fill("retention");
      await role(p, "option", change).waitFor();
      await input.press("Tab");
      await p.getByRole("listbox").waitFor({ state: "hidden" });
      assert.ok(
        await field(p, "Account").evaluate(
          (el) => el === document.activeElement && !el.closest("[aria-hidden=true]"),
        ),
      );
      await input.fill("retention");
      await role(p, "option", change).waitFor();
    });
  }
  await action(p, change);
  await button(p, "Apply").click();
  await button(p, "Remove " + change).waitFor();
  const row = p.locator("main li").filter({ hasText: "365 days to 30 days" });
  await row.waitFor();
  assert.equal(reads[1].get("action"), "instance.audit_retention_update");
  await end("filtered");
  await row.locator("button").click();
  await heading(p, "Event details");
  await snap("event-details");
  await button(p, "Close details").click();
  sql("UPDATE audit_settings SET deletion_starts_at = deletion_starts_at - interval '2 days'");
  const earlier = await api(p, path);
  const earlierDay = new Date(earlier.deletion_starts_at).toLocaleDateString("en-GB", {
    dateStyle: "medium",
    timeZone: "UTC",
  });
  assert.notEqual(earlierDay, scheduled);
  await link.click();
  await p.getByText("Events older than 30 days will be deleted on " + earlierDay).waitFor();
  await days.fill("90");
  await review.click();
  await snap("extend-pending");
  await save.click();
  await text(p, "The limit is now 90 days. The date did not change.").waitFor();
  await snap("still-pending");
  assert.equal((await api(p, path)).deletion_starts_at, earlier.deletion_starts_at);
  await days.fill("60");
  await review.click();
  await text(dialog(p), sentence(60)).waitFor();
  await dialog(p)
    .getByText(/Setting 365 days or more before then cancels the deletion/)
    .waitFor();
  await snap("shorten-again");
  await button(dialog(p), "Cancel").click();
  await button(p, "Restore 365 days").click();
  assert.equal(await days.inputValue(), "365");
  await text(
    dialog(p),
    "This cancels the deletion scheduled for " + earlierDay + ". No event is deleted.",
  ).waitFor();
  await snap("restore");
  await save.click();
  await p.getByText(/Scheduled deletion cancelled/).waitFor();
  await marked.waitFor({ state: "hidden" });
  await snap("restored");
  await log.click();
  await text(footer, "This log keeps events for 365 days.").waitFor();
  assert.equal(reads.length, 2);
  await end("log");
  await settings.click();
  await days.waitFor();
  const other = await api(p, path, { retention_days: 30 }, "PUT");
  await log.click();
  await link.waitFor();
  assert.equal(reads.length, 2);
  await action(p, "All recovery link events");
  await button(p, "Apply").click();
  await heading(p, "No events match these filters.");
  await link.waitFor();
  await snap("log-no-results");
  await p.route(
    events,
    (r) =>
      r.fulfill({
        json: {
          data: [],
          next_cursor: null,
          ...other,
        },
      }),
    { times: 1 },
  );
  await button(p, "Clear filters").click();
  await heading(p, "No events yet");
  await link.waitFor();
  await snap("log-empty");
  await p.route(events, (r) => r.fulfill({ status: 500, json: { code: "internal_error" } }), { times: 1 });
  await p.reload();
  await button(p, "Try again").waitFor();
  await link.waitFor();
  await snap("log-error");
  seed(sql);
  await button(p, "Try again").click();
  await button(p, "Load older events").waitFor();
  await end("log-more");
  await button(p, "Load older events").click();
  await text(footer, "No older events.").waitFor();
  await end("log-end");
  const before = reads.length;
  await p.goto("/admin/people");
  await heading(p, "Find an account");
  await marked.waitFor();
  await snap("sidebar", async () => {
    if (p.viewportSize().width !== 390) return;
    if (!(await p.getByRole("menu").isVisible())) await button(p, "Instance navigation").click();
    await role(p, "menuitem", "Audit log · Deletion waiting").waitFor();
  });
  assert.equal(reads.length, before);
  await api(p, path, { retention_days: 365 }, "PUT");
  await p.goto(route);
  await days.waitFor();
  assert.equal(await days.inputValue(), "365");
  await days.fill("3650");
  await review.click();
  await snap("extend");
  await fail(p, path, 401, "authentication_required");
  await save.click();
  await p.getByText(/Your session ended/).waitFor();
  await snap("session-ended");
  await authorize(p, pwd);
  await fail(p, path, 429, "rate_limited");
  await save.click();
  await p.getByText(/Try again in 150 seconds/).waitFor();
  await snap("rate-limited");
  await fail(p, path, 500, "internal_error");
  await save.click();
  await text(p, "Parcel got no answer. The limit is still 365 days.").waitFor();
  await snap("save-error");
  await p.route(
    endpoint,
    async (r) => {
      const response = await r.fetch({ postData: { retention_days: 3651 } });
      assert.equal(response.status(), 422);
      await r.fulfill({ response });
    },
    { times: 1 },
  );
  await save.click();
  await button(dialog(p), "Close").last().waitFor();
  await snap("refused");
  await button(dialog(p), "Close").last().click();
  await review.click();
  await p.route(endpoint, lose, { times: 1 });
  await save.click();
  await text(p, "This log now keeps events for 3,650 days.").waitFor();
  await p
    .getByText(/Connection lost\./)
    .first()
    .waitFor({ state: "hidden" });
  await snap("extended");
  await p.route(
    endpoint,
    (r) =>
      r.fulfill({
        status: 500,
        json: { code: "internal_error", request_id: "62d62b77e532d650" },
      }),
    { times: 3 },
  );
  await p.reload();
  await button(p, "Try again").waitFor();
  await snap("load-error");
  await button(p, "Try again").click();
  await days.waitFor();
  assert.equal(await days.inputValue(), "3650");
  sql("UPDATE sessions SET authenticated_at = now() - interval '2 hours'");
  await p.reload();
  await p.getByText(/last hour/).waitFor();
  await snap("recent-entry");
  await authorize(p, pwd);
  await days.fill("365");
  await review.click();
  await fail(p, path, 403, "instance_admin_required");
  await save.click();
  await text(p, "Only an administrator of this instance can open Audit log retention.").waitFor();
  assert.equal(await days.count(), 0);
  await snap("denied");
}
