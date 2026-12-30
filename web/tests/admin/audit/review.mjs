import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { button, heading, role, text } from "../../sharing/fixture.mjs";
import { api, email, field } from "../../auth/steps/fixture.mjs";
import { events } from "./fixtures.mjs";

function examples(sql, user, provider) {
  const organization = { id: randomUUID(), name: "Olive Studio" };
  const target = { id: randomUUID(), name: "reports/december.pdf" };
  const rows = [
    ["identity_provider.test", { id: provider, name: "Company" }, "user", 1],
    ["moderation.case_open", target, "system"],
    ["moderation.suspend_owner", target],
    ["organization.quota_update", organization],
    ["moderation.policy_update"],
    ["moderation.policy_update", null, "system"],
    ["attachments.endpoints_update", null, "system"],
  ].map(([action, resource, actor = "user", index = 0]) => {
    const e = events.filter((event) => event.action === action && event.actor.type === actor)[index];
    const metadata = structuredClone(e.metadata);
    if (metadata.issuer) metadata.issuer = "https://login.example.org";
    if (metadata.before?.hash_scan_attestation)
      metadata.before.hash_scan_attestation.attested_by = { type: "user", id: user.id, name: user.name };
    if (metadata.organization) metadata.organization = { ...organization, type: "organization" };
    return {
      action,
      actor,
      type: e.resource.type,
      id: resource?.id,
      name: resource?.name ?? e.resource.name,
      metadata,
    };
  });
  sql(`INSERT INTO audit_events (actor_type, actor_id, actor_name, action, resource_type, resource_id, resource_name, metadata, ip, user_agent, request_id, created_at)
    SELECT e.actor, u.id, coalesce(u.name, 'Parcel'), e.action, e.type, e.id, e.name, e.metadata,
      CASE WHEN u.id IS NOT NULL THEN '198.51.100.24'::inet END,
      CASE WHEN u.id IS NOT NULL THEN 'Mozilla/5.0 (Macintosh) Version/17.0 Safari/604.1' ELSE '' END,
      CASE WHEN u.id IS NOT NULL THEN substr(gen_random_uuid()::text,1,8) ELSE '' END,
      now() - row_number() over () * interval '1 second'
    FROM jsonb_to_recordset($data$${JSON.stringify(rows)}$data$)
      AS e(actor text, action text, type text, id uuid, name text, metadata jsonb)
    LEFT JOIN users u ON e.actor='user' AND u.id='${user.id}'`);
}

export async function review({
  p,
  user,
  provider,
  account,
  sql,
  captures,
  ready,
  route,
  path,
  expire,
  pwd,
  authorize,
  check,
}) {
  const { sizes, variants } = captures;
  const standard = sizes.filter(([w]) => w !== 1024);
  const snap = (label, prepare, views = standard) =>
    check(p, "audit-" + label, undefined, { prepare, sizes: views });
  await api(
    p,
    "/admin/authentication/providers/" + provider,
    { name: "Company", client_secret: randomUUID() },
    "PATCH",
  );
  examples(sql, user, provider);
  await p.goto(route);
  await ready(p);
  await snap("events", undefined, [...sizes, [1536, 960]]);
  await snap("linked-touch", async () => {
    const link = role(p, "link", "Company").first();
    await link.waitFor();
    const metrics = await link.evaluate((a) => {
      const text = document.createRange();
      text.selectNodeContents(a);
      const label = a.parentElement.previousElementSibling;
      return {
        height: a.getBoundingClientRect().height,
        offset: text.getBoundingClientRect().top - label.getBoundingClientRect().top,
      };
    });
    assert.ok(metrics.height >= 44 && Math.abs(metrics.offset) < 5, JSON.stringify(metrics));
  }, [
    [768, 1024, 768, true],
    [390, 844],
  ]);
  const open = (name, index = 0) =>
    p.locator("main li").filter({ hasText: name }).nth(index).locator("button").click();
  const detail = async (name, label, focus, views = standard, index = 0) => {
    await open(name, index);
    await heading(p, "Event details");
    await snap(
      label,
      async () => {
        await heading(p, "Event details");
        if (focus)
          await p
            .getByText(focus)
            .first()
            .evaluate((el) => el.scrollIntoView({ block: "center" }));
      },
      views,
    );
    await button(p, "Close details").click();
    await p.getByRole("complementary", { name: "Event details" }).waitFor({ state: "hidden" });
  };
  await detail("Changed sign-in provider", "provider", undefined, sizes);
  await detail("Changed moderation policy", "policy-admin", /Before: Turned on/);
  await detail("Moderation policy changed", "policy-start", /Before: PARCEL_CLOUDFLARE/);
  await detail("Moderation policy changed", "policy-sharing", /Before: No scanner/);
  await detail("Suspended organization", "suspension");
  await detail("Suspended organization", "organization", /reads this in its own log/);
  await detail("Quotas allowed for", "quota", /not changed/);
  await snap("configuration", async () =>
    text(p, "Changed moderation policy")
      .first()
      .evaluate((el) => el.scrollIntoView({ block: "center" })),
  );
  await api(p, path);
  for (const id of [randomUUID(), account.id])
    await api(
      p,
      path +
        "?" +
        new URLSearchParams({
          action: "account.login",
          actor_id: id,
          resource_type: "account",
          resource_id: id,
          since: "2026-11-01T13:00:00Z",
          until: "2026-12-31T12:00:00Z",
        }),
    );
  await button(p, "Load newest events").click();
  const read = "Sign-ins · by one person";
  await p.getByText(read).first().waitFor();
  await detail("no filter", "read-none");
  await detail(read, "read-named", /^About$/);
  await detail(read, "read-ids", /^About$/, standard, 1);
  await open(read);
  await button(p, "Apply these filters").click();
  await ready(p);
  const narrow = [sizes[3], variants[0], variants[2]];
  await snap("five", async () => button(p, "Filters (5)").scrollIntoViewIfNeeded(), narrow);
  await snap(
    "five-scroll",
    async () =>
      p
        .locator("main li")
        .nth(5)
        .evaluate((el) => {
          el.scrollIntoView({ block: "start" });
          el.closest(".scroll").parentElement.scrollBy(
            0,
            -el.closest("section").querySelector("h3").offsetHeight,
          );
        }),
    narrow,
  );
  await button(p, "Clear").click();
  await ready(p);
  for (const side of [false, true]) {
    const views = standard.filter(([width]) => (side ? width < 1440 : width === 1440));
    if (side) {
      await p.setViewportSize({ width: 768, height: 1024 });
      await button(p, "Filters").click();
    }
    const input = role(p, "combobox", "Action");
    await captures.capture(
      p,
      "audit-picker-narrow",
      async () => {
        await input.fill("provider");
        await role(p, "option", "Changed sign-in provider").waitFor();
        const field = await input.locator("..").boundingBox();
        const popup = await p.locator(".popup:has([role=listbox])").boundingBox();
        assert.ok(popup.width >= field.width - 1, JSON.stringify({ field, popup }));
      },
      undefined,
      views,
    );
    await p.keyboard.press("Tab");
    await p.getByRole("listbox").waitFor({ state: "hidden" });
    assert.ok(
      await field(p, "Account").evaluate(
        (el) => el === document.activeElement && !el.closest("[aria-hidden=true]"),
      ),
    );
    await snap("picker-tab", undefined, views);
    expire(true);
    await field(p, "Account").fill(email);
    await button(p, "Find account").click();
    const signIn = role(p, "heading", "Sign in again");
    await snap(
      "lookup-refused",
      async () => {
        await signIn.click({ trial: true });
        assert.ok(
          await signIn.evaluate((el) => {
            const box = el.getBoundingClientRect();
            return el.contains(document.elementFromPoint(box.left + 2, box.top + 2));
          }),
          "Sign in again above Filters at " + p.viewportSize().width,
        );
      },
      views,
    );
    await authorize(p, pwd);
    await field(p, "Account").waitFor();
    await button(p, "Find account").click();
    await role(p, "radio", "About this account").waitFor();
    await snap("found", undefined, views);
    await button(p, "Remove " + email).click();
    if (side) await p.keyboard.press("Escape");
    await p.setViewportSize({ width: 1440, height: 960 });
  }
  await p.route(
    "**/api/v1" + path + "**",
    (r) => {
      const url = new URL(r.request().url());
      url.searchParams.set("since", "invalid");
      return r.continue({ url: url.href });
    },
    { times: 1 },
  );
  await field(p, "From (UTC)").fill("2026-11-01T13:00");
  await button(p, "Apply").click();
  await p.getByText(/since must be an RFC 3339 time/).waitFor();
  await check(p, "audit-refused-fields");
}
