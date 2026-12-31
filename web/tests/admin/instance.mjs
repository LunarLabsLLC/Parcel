import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../sharing/fixture.mjs";
import { api, dialog, email, field, owner, record, register } from "../auth/steps/fixture.mjs";
import { hold } from "../auth/steps/recovery.mjs";
import { fail } from "../auth/steps/states.mjs";

const route = "/admin/audit";
const path = "/admin/audit-events";
const endpoint = "**/api/v1" + path + "**";
const older = "Load older events";
const newest = "Load newest events";
const count = (p, n) => text(p.locator(".status"), n + " events loaded").waitFor();
const first = (p) => p.locator("main li button").first();
const ready = (p) => count(p, 100);
const disconnected = (p) => p.getByText(/Connection lost\./).first();

export async function action(p, name) {
  const input = role(p, "combobox", "Action");
  await input.fill(name);
  await role(p, "option", name).click();
}

export async function authorize(p, pwd) {
  await heading(p, "Sign in again");
  await field(dialog(p), "Password").fill(pwd);
  await button(dialog(p), "Sign in").click();
  await role(p, "heading", "Sign in again").waitFor({ state: "hidden" });
}

export function seed(sql) {
  sql(`INSERT INTO audit_events (actor_type, actor_id, actor_name, action, resource_type, resource_id, resource_name, metadata, ip, user_agent, request_id, created_at)
    SELECT 'user', u.id, u.name, 'account.login', 'account', u.id, u.email,
      (ARRAY['{"method":"password"}','{"method":"password","second_step":"authenticator_app"}','{"method":"passkey"}','{"method":"provider","provider":"Keycloak"}'])[1+i%4]::jsonb,
      (ARRAY['203.0.113.7','198.51.100.24','2001:db8::4f'])[1+i%3]::inet,
      (ARRAY['Mozilla/5.0 (X11; Linux x86_64; rv:146.0) Gecko/20100101 Firefox/146.0','Mozilla/5.0 (Macintosh) Version/17.0 Safari/604.1'])[1+i%2],
      lpad(i::text,16,'0'),timestamptz '2026-12-30 14:00:00+00'-i*interval '164 minutes'
    FROM generate_series(1,340) AS i JOIN users u ON u.email = CASE WHEN i%3=0 THEN '${owner}' ELSE '${email}' END`);
}

async function requests({ p, check, pwd, sql, expire }) {
  const sent = [];
  p.on("request", (r) => {
    const url = new URL(r.url());
    if (url.pathname.endsWith(path)) {
      assert.equal(r.method(), "GET");
      sent.push(Object.fromEntries(url.searchParams));
    }
  });
  const reads = (expected) => {
    assert.equal(sent.length, expected);
    assert.equal(new URL(p.url()).pathname + new URL(p.url()).search + new URL(p.url()).hash, route);
  };
  const opening = await hold(p, endpoint);
  await p.goto(route + "?action=account.login&project_id=ignored&cursor=ignored");
  await opening.sent;
  await p.locator('[data-layout="table"]').waitFor();
  await check(p, "audit-opening");
  opening.release();
  await ready(p);
  reads(1);
  assert.deepEqual(sent[0], { limit: "100" });
  await check(p, "audit-events");
  const picker = role(p, "combobox", "Action");
  await picker.fill("provider");
  await role(p, "option", "Changed sign-in provider").waitFor();
  await picker.press("ArrowDown");
  await check(p, "audit-picker-filtered", undefined, { sizes: [[1440, 960]] });
  assert.ok(
    await picker.evaluate((input) => {
      const option = document.getElementById(input.getAttribute("aria-activedescendant"));
      return input === document.activeElement && option?.matches('[role="option"]');
    }),
  );
  await p.keyboard.press("Escape");
  await p.getByRole("listbox").waitFor({ state: "hidden" });
  assert.ok(await picker.evaluate((input) => input === document.activeElement));
  await picker.fill("provider");
  await role(p, "option", "Changed sign-in provider").waitFor();
  const focus = await p.evaluateHandle(() => {
    const path = [];
    const record = (event) => path.push(!event.target.closest("[aria-hidden=true]"));
    document.addEventListener("focusin", record);
    return () => {
      document.removeEventListener("focusin", record);
      return path;
    };
  });
  for (const key of ["Tab", "Shift+Tab", "Shift+Tab"]) await p.keyboard.press(key);
  await p.getByRole("listbox").waitFor({ state: "hidden" });
  assert.deepEqual(await focus.evaluate((stop) => stop()), [true, true, true]);
  await focus.dispose();
  reads(1);
  await role(p, "link", "Keycloak").click();
  await heading(p, "Edit provider");
  await p.goBack();
  await ready(p);
  reads(1);
  await action(p, "Sign-ins");
  reads(1);
  const filter = await hold(p, endpoint);
  await button(p, "Apply").click();
  await filter.sent;
  await check(p, "audit-applying");
  filter.release();
  await ready(p);
  reads(2);
  assert.deepEqual(sent[1], { action: "account.login", limit: "100" });
  assert.ok(await button(p, "Apply").isDisabled());
  await check(p, "audit-filtered");
  const more = await hold(p, endpoint);
  await button(p, older).click();
  await more.sent;
  await check(p, "audit-older");
  more.release();
  await count(p, 200);
  await button(p, older).click();
  await count(p, 300);
  reads(4);
  assert.notEqual(sent[2].cursor, sent[3].cursor);
  await first(p).focus();
  await p.keyboard.press("Enter");
  await heading(p, "Event details");
  await check(p, "audit-detail");
  await p.keyboard.press("Escape");
  await p.getByRole("complementary").waitFor({ state: "hidden" });
  await p.waitForFunction(() => document.activeElement === document.querySelector("main li button"));
  await p.setViewportSize({ width: 390, height: 844 });
  await first(p).click();
  await heading(p, "Event details");
  reads(4);
  await p.goBack();
  await dialog(p).waitFor({ state: "hidden" });
  reads(4);
  await p.setViewportSize({ width: 1440, height: 960 });
  await p.evaluate(() => {
    window.dispatchEvent(new Event("blur"));
    window.dispatchEvent(new Event("focus"));
  });
  await p.context().setOffline(true);
  await disconnected(p).waitFor();
  assert.equal(await p.getByText(/Showing data from/).count(), 0);
  assert.ok(await button(p, older).isDisabled());
  await first(p).click();
  await heading(p, "Event details");
  const by = p.getByRole("button", { name: /Show only events by/ });
  assert.ok(await by.isDisabled());
  await button(p, "Close details").click();
  await check(p, "audit-offline");
  await p.context().setOffline(false);
  await disconnected(p).waitFor({ state: "hidden" });
  await p
    .locator(".scroll:has(>section)")
    .last()
    .evaluate((el) => (el.scrollTop = 600));
  const time = await p.locator("#head-actions time").textContent();
  await role(p, "link", "People").click();
  await heading(p, "Find an account");
  expire(true);
  await field(p, "Email address").fill(email);
  await button(p, "Find account").click();
  await authorize(p, pwd);
  await role(p, "link", "Audit log").click();
  await count(p, 300);
  assert.equal(await p.locator("#head-actions time").textContent(), time);
  assert.equal(
    await p
      .locator(".scroll:has(>section)")
      .last()
      .evaluate((el) => el.scrollTop),
    600,
  );
  reads(4);
  console.log("Checking 60 seconds without a read");
  await p.waitForTimeout(61000);
  reads(4);
  expire(true);
  await button(p, older).click();
  await heading(p, "Sign in again");
  reads(5);
  await check(p, "audit-recent");
  await authorize(p, pwd);
  await count(p, 340);
  reads(6);
  assert.deepEqual(sent[4], sent[5]);
  assert.match(sql("SELECT count(*) FROM audit_events WHERE action='audit.read'"), /\s5\s/);
  await check(p, "audit-end");
  const refresh = await hold(p, endpoint);
  await button(p, newest).click();
  await refresh.sent;
  await check(p, "audit-newest");
  refresh.release();
  await ready(p);
  reads(7);
  assert.deepEqual(sent[6], sent[1]);
  await action(p, "All reads of this log");
  await button(p, "Apply").click();
  await count(p, 6);
  await check(p, "audit-reads");
  await p.locator("li button").filter({ hasText: "older than" }).first().click();
  await p.getByText(/Events older than/).waitFor();
  await text(p, "Signed in · account.login").waitFor();
  await p
    .locator("code")
    .filter({ hasText: /^account\.login$/ })
    .waitFor();
  await check(p, "audit-read-filters");
  await text(p, "Recorded details").click();
  await p.locator("details code").filter({ hasText: "older_than" }).waitFor();
  await button(p, "Apply these filters").click();
  await ready(p);
  reads(9);
  assert.deepEqual(sent[8], sent[1]);
  await p.route(
    endpoint,
    (r) =>
      r.fulfill({ status: 503, json: { status: 503, title: "Unavailable", request_id: "0f3c6a1e9b2d4c7a" } }),
    { times: 1 },
  );
  await button(p, older).click();
  await text(p, "Older events did not load.").waitFor();
  await button(p.locator(".status"), "Copy request ID").waitFor();
  assert.ok((await p.locator(".status").boundingBox()).height <= 44);
  await check(p, "audit-later-error");
  reads(10);
  await button(p, "Try again").click();
  await count(p, 200);
  reads(11);
  assert.deepEqual(sent[9], sent[10]);
}

async function lookup(p, save) {
  const address = field(p, "Account");
  const find = button(p, "Find account");
  await address.fill("noor@example.org");
  await find.click();
  await text(p, "No account has the address noor@example.org.").waitFor();
  await save("missing");
  await address.fill(email);
  await find.click();
  await role(p, "radio", "About this account").waitFor();
  await save("found");
  await text(p, "Done by this person").click();
  await button(p, "Apply").click();
  await button(p, "Remove By Jon Abel").waitFor();
  await ready(p);
}

async function invalidPeriod(p) {
  await field(p, "From (UTC)").fill("2026-11-30T15:00");
  await field(p, "Until (UTC)").fill("2026-11-29T13:00");
  await button(p, "Apply").click();
  await text(p, "Until is before From.").waitFor();
}

async function interactions({ p, pwd, check, captures, expire }) {
  if (captures) {
    for (const side of [false, true]) {
      const views = captures.sizes.filter(([width]) =>
        side ? width === 768 || width === 390 : width === 1440,
      );
      if (side) {
        await p.setViewportSize({ width: 768, height: 1024 });
        await p.getByRole("button", { name: /^Filters/ }).click();
      }
      const save = (state) => captures.capture(p, "audit-account-" + state, undefined, undefined, views);
      await captures.capture(
        p,
        "audit-picker",
        async () => {
          if (!(await role(p, "option", "Sign-ins").isVisible())) await role(p, "combobox", "Action").click();
          await role(p, "option", "Sign-ins").waitFor();
        },
        undefined,
        views,
      );
      await p.keyboard.press("Escape");
      await invalidPeriod(p);
      await captures.capture(p, "audit-until-before-from", undefined, undefined, views);
      await field(p, "From (UTC)").clear();
      await field(p, "Until (UTC)").clear();
      await lookup(p, save);
      await button(p, "Remove By Jon Abel").click();
      await ready(p);
      await p.setViewportSize({ width: 1440, height: 960 });
    }
  } else {
    await lookup(p, async () => {});
    await button(p, "Remove By Jon Abel").click();
    await ready(p);
  }
  await invalidPeriod(p);
  await field(p, "Until (UTC)").fill("2026-12-31T12:00");
  await button(p, "Apply").click();
  await button(p, "Remove From 30 Nov 2026, 15:00 UTC").waitFor();
  await ready(p);
  await check(p, "audit-period");
  await p.locator("li button").filter({ hasText: "Jon Abel" }).first().click();
  await p.getByRole("button", { name: /Show only events by/ }).click();
  await ready(p);
  await first(p).click();
  await p.getByRole("button", { name: /Show only events about/ }).click();
  await ready(p);
  await check(p, "audit-by-about");
  for (const [width, height] of [
    [390, 844],
    [320, 780],
    [720, 450],
    [1152, 600],
  ]) {
    await p.setViewportSize({ width, height });
    await p.getByRole("button", { name: "Filters (5)" }).waitFor();
    await p.waitForFunction(() => {
      const list = document.querySelector("main li [data-instance]")?.closest(".scroll");
      return (
        list &&
        getComputedStyle(list).overflowY === "visible" &&
        list.parentElement.scrollHeight > list.parentElement.clientHeight
      );
    });
    await first(p).scrollIntoViewIfNeeded();
    await button(p, older).scrollIntoViewIfNeeded();
    assert.ok(await button(p, older).evaluate((el) => el.getBoundingClientRect().bottom <= innerHeight + 1));
  }
  await p.setViewportSize({ width: 1440, height: 960 });
  await button(p, "Clear").click();
  await ready(p);
  await action(p, "All recovery link events");
  await button(p, "Apply").click();
  await text(p, "No events match these filters.").first().waitFor();
  await check(p, "audit-no-results");
  await p.route(
    endpoint,
    (r) =>
      r.fulfill({ json: { data: [], next_cursor: null, retention_days: 365, deletion_starts_at: null } }),
    { times: 1 },
  );
  await button(p, "Clear filters").click();
  await heading(p, "No events yet");
  await check(p, "audit-empty");
  await fail(p, path + "**", 422, "invalid_filter", "The filter is invalid.");
  await action(p, "All moderation events");
  await button(p, "Apply").click();
  await text(p, "The filter is invalid.").waitFor();
  await check(p, "audit-refused-filter");
  await fail(p, path + "**", 429, "rate_limited", "Too many requests.");
  await button(p, "Clear filters").click();
  await p.getByText(/Try again in 150 seconds/).waitFor();
  await check(p, "audit-limit");
  await p.route(
    endpoint,
    (r) =>
      r.fulfill({
        status: 500,
        json: { status: 500, title: "Request failed", request_id: "62d62b77e532d650" },
      }),
    { times: 1 },
  );
  await button(p, "Try again").click();
  await text(p, "The events did not load.").waitFor();
  await check(p, "audit-error");
  await fail(p, path + "**", 401, "authentication_required");
  await button(p, "Try again").click();
  await heading(p, "Sign in again");
  await check(p, "audit-session-ended");
  await authorize(p, pwd);
  await ready(p);
  await p.setViewportSize({ width: 1536, height: 960 });
  await first(p).locator("small").last().waitFor();
  if (captures)
    await captures.capture(p, "audit-wide", undefined, undefined, [
      [1536, 960],
      captures.variants[0],
      captures.variants[2],
    ]);
  await p.setViewportSize({ width: 1440, height: 960 });
  await fail(p, path + "**", 403, "instance_admin_required");
  await first(p).click();
  await heading(p, "Event details");
  await button(p, older).click();
  await text(p, "Only an administrator of this instance can open Audit log.").waitFor();
  assert.equal(await p.locator("li button").count(), 0);
  assert.equal(await p.getByRole("complementary").count(), 0);
  assert.equal(await p.locator("[data-audit]").count(), 0);
  await p.goto("/admin/people");
  await heading(p, "Find an account");
  await p.evaluate(() => window.dispatchEvent(new Event("offline")));
  await disconnected(p).waitFor();
  await role(p, "link", "Audit log").click();
  await text(p, "The events are not loaded.").waitFor();
  await check(p, "audit-not-loaded");
  await p.evaluate(() => window.dispatchEvent(new Event("online")));
  await disconnected(p).waitFor({ state: "hidden" });
  await check(p, "audit-load");
  await button(p, "Load events").click();
  await ready(p);
  expire(true);
  await p.reload();
  await heading(p, "Sign in again");
  await check(p, "audit-recent-enter");
  await authorize(p, pwd);
  await ready(p);
}

async function film(context, pwd) {
  await record(context, "audit", async (p) => {
    await p.goto("/login");
    await api(p, "/auth/login", { email: owner, password: pwd });
    await p.goto(route);
    await ready(p);
    await p.waitForTimeout(1100);
    await role(p, "combobox", "Action").click();
    await role(p, "option", "Sign-ins").waitFor();
    await p.waitForTimeout(900);
    await role(p, "option", "Sign-ins").click();
    await p.waitForTimeout(700);
    await button(p, "Apply").click();
    await button(p, "Remove Sign-ins").waitFor();
    await ready(p);
    await p.waitForTimeout(900);
    await p
      .locator("main li button")
      .last()
      .evaluate((el) => el.scrollIntoView({ behavior: "smooth", block: "end" }));
    await p.waitForTimeout(1500);
    await button(p, older).click();
    await count(p, 200);
    await p.waitForTimeout(700);
    await p
      .locator("main li button")
      .nth(107)
      .evaluate((el) => el.scrollIntoView({ behavior: "smooth", block: "end" }));
    await p.waitForTimeout(1500);
  });
}

export async function run(context) {
  const { page, setup, sql, check, captures } = context;
  const p = await page();
  const { pwd, user } = await register(p, setup);
  const person = await page();
  const jon = await register(person, undefined, email);
  seed(sql);
  const { new_provider } = await api(p, "/admin/authentication");
  await api(p, "/admin/authentication/providers", {
    id: new_provider.id,
    name: "Keycloak",
    kind: "oidc",
    client_id: "parcel",
    client_secret: randomUUID(),
    issuer: "https://login.example.org",
  });
  if (process.env.PARCEL_AUDIT_CASE === "film") return film(context, pwd);
  if (process.env.PARCEL_AUDIT_CASE === "review") {
    const { review } = await import("./audit/review.mjs");
    return review({
      ...context,
      p,
      user,
      account: jon.user,
      provider: new_provider.id,
      pwd,
      authorize,
      ready,
      path,
      route,
    });
  }
  if (process.env.PARCEL_AUDIT_CASE === "states") {
    await p.goto(route);
    await ready(p);
    await action(p, "Sign-ins");
    await button(p, "Apply").click();
    await button(p, "Remove Sign-ins").waitFor();
    await ready(p);
  } else await requests({ ...context, p, pwd });
  await person.goto(route);
  await text(person, "Only an administrator of this instance can open Audit log.").waitFor();
  await check(person, "audit-permission");
  await interactions({ p, pwd, check, captures, expire: context.expire });
}
