import assert from "node:assert/strict";
import { api, dialog, field, register } from "../../auth/steps/fixture.mjs";
import { hold } from "../../auth/steps/recovery.mjs";
import { fail } from "../../auth/steps/states.mjs";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { action, authorize } from "../instance.mjs";

const path = "/admin/audit-settings";
const endpoint = "**/api/v1" + path;
const route = "/admin/audit/retention";
const events = "**/api/v1/admin/audit-events**";
const change = "Changed how long this log is kept";

export async function run({ page, setup, check, sql }) {
  const p = await page();
  const { pwd } = await register(p, setup);
  const days = field(p, "Keep events for");
  const review = button(p, "Review change");
  const save = button(dialog(p), "Save limit");
  const log = role(p.locator("main"), "link", "Audit log");
  const settings = role(p, "link", "Retention");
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
  await p.goto(route);
  await loading.sent;
  await p.locator('[data-layout="form"]').waitFor();
  await snap("loading");
  loading.release();
  await days.waitFor();
  assert.equal(await days.inputValue(), "365");
  assert.ok(await review.isDisabled());
  await snap("default");
  for (const value of ["", "29", "3651", "30.5", "3e2"]) {
    await days.fill(value);
    await text(p, "Enter a whole number from 30 to 3,650.").waitFor();
    assert.ok(await review.isDisabled());
    if (!value || value === "29") await snap(value ? "invalid" : "empty");
  }
  await days.fill("30");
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
  assert.ok(pending.deletion_starts_at);
  const scheduled = new Date(pending.deletion_starts_at).toLocaleDateString("en-GB", {
    dateStyle: "medium",
    timeZone: "UTC",
  });
  const sentence = (n) => "Events older than " + n + " days will be deleted on " + scheduled + ".";
  await text(p, sentence(30)).waitFor();
  await snap("pending");
  assert.equal(reads.length, 0);
  const opening = await hold(p, events);
  await log.click();
  await opening.sent;
  await p.locator('[data-layout="table"]').waitFor();
  await snap("log-loading");
  opening.release();
  await text(footer, sentence(30)).waitFor();
  await end("log-pending");
  await p.context().setOffline(true);
  await p
    .getByText(/Connection lost\./)
    .first()
    .waitFor();
  await end("log-offline");
  await p.context().setOffline(false);
  await p
    .getByText(/Connection lost\./)
    .first()
    .waitFor({ state: "hidden" });
  if (process.env.PARCEL_SCREENSHOTS) {
    await snap("configuration", async () => {
      const input = role(p, "combobox", "Action");
      if (!(await input.isVisible())) await button(p, "Filters").click();
      await input.fill("kept");
      await role(p, "option", change).waitFor();
      await input.press("Tab");
      await p.getByRole("listbox").waitFor({ state: "hidden" });
      assert.ok(
        await field(p, "Account").evaluate(
          (el) => el === document.activeElement && !el.closest("[aria-hidden=true]"),
        ),
      );
      await input.fill("kept");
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
  await settings.click();
  await days.fill("90");
  await review.click();
  await snap("extend-pending");
  await save.click();
  await text(p, sentence(90)).waitFor();
  await snap("still-pending");
  assert.equal((await api(p, path)).deletion_starts_at, pending.deletion_starts_at);
  await days.fill("60");
  await review.click();
  await text(dialog(p), "The seven-day wait starts again. Deleted events cannot be recovered.").waitFor();
  await snap("shorten-again");
  await button(dialog(p), "Cancel").click();
  await days.fill("365");
  await review.click();
  await save.click();
  await p.getByText(/Scheduled deletion canceled/).waitFor();
  await snap("restored");
  await log.click();
  await text(footer, "This log keeps events for 365 days.").waitFor();
  assert.equal(reads.length, 2);
  await end("log");
  await action(p, "All recovery link events");
  await button(p, "Apply").click();
  await heading(p, "No events match these filters.");
  await end("log-no-results");
  await p.route(
    events,
    (r) =>
      r.fulfill({
        json: {
          data: [],
          next_cursor: null,
          retention_days: 365,
          deletion_starts_at: null,
        },
      }),
    { times: 1 },
  );
  await button(p, "Clear filters").click();
  await heading(p, "No events yet");
  await end("log-empty");
  await settings.click();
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
  await p.getByText(/may have been saved/).waitFor();
  await snap("save-error");
  await fail(p, path, 422, "validation_failed", "Enter 30 to 3,650 days.");
  await save.click();
  await button(dialog(p), "Close").last().waitFor();
  await snap("refused");
  await button(dialog(p), "Close").last().click();
  await review.click();
  await save.click();
  await text(p, "This log now keeps events for 3,650 days.").waitFor();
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
