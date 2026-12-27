import assert from "node:assert/strict";
import { button, role, text } from "./fixture.mjs";

export async function settingsFlow(p, { origin, org, root, base, b, api, get }, check) {
  const policy = origin + "/" + org.slug + "/-/sharing";
  const project = origin + root + "/sharing/settings";
  const upper = "/orgs/" + org.id + "/share-settings";
  const lower = base + "/share-settings";
  const row = (key) => p.locator('[data-rule="' + key + '"]');
  const choose = async (key, label) => {
    await row(key).getByRole("button").click();
    await role(p, "option", label).click();
  };
  const save = button(p, "Save changes");
  const dialog = p.getByRole("dialog");
  const review = async () => {
    await save.click();
    await dialog.waitFor();
  };
  const commit = async (kind, expected) => {
    const resource = kind === "policy" ? upper : lower;
    const previous = (await get(resource)).settings;
    const sent = p.waitForResponse(
      (r) => r.request().method() === "PATCH" && new URL(r.url()).pathname.endsWith(resource),
    );
    await button(dialog, "Save " + kind).click();
    assert.equal((await sent).status(), 200);
    assert.deepEqual((await get(resource)).settings, { ...previous, ...expected });
    await dialog.waitFor({ state: "hidden" });
    await text(p, "Sharing " + kind + " saved").waitFor();
  };
  await p.goto(policy);
  await role(p, "table", "Sharing policy").waitFor();
  assert.ok(await save.isDisabled());
  await check("policy");
  await check("policy-signed");
  await choose("max_expires_in_seconds", "90 days");
  await choose("require_password", "Required");
  await choose("require_revocable_links", "Not allowed");
  await row("folder").getByRole("textbox").fill("screenshots");
  await review();
  await text(dialog, "Looser").waitFor();
  assert.equal(await text(dialog, "Stops links").count(), 2);
  await check("policy-review");
  await commit("policy", {
    max_expires_in_seconds: 7776000,
    require_password: true,
    require_revocable_links: true,
    folder: "screenshots",
  });
  assert.ok((await get(upper)).effective.require_revocable_links);
  await p.goto(project);
  await text(p, "Required by Acme.").waitFor();
  await text(p, "Acme allows at most 90 days.").waitFor();
  await text(p, "Not allowed by Acme.").waitFor();
  await check("settings");
  await check("settings-signed");
  await row("visibility").getByRole("button").click();
  const inherited = p.getByRole("option").first();
  await inherited.waitFor();
  assert.equal(await inherited.textContent(), "Acme's value: Anyone with the link and the password");
  await check("settings-visibility-inherited");
  await p.keyboard.press("Escape");
  await choose("max_expires_in_seconds", "7 days");
  await choose("share_attached_files", "May be shared");
  await choose("members_may_override", "No");
  await text(row("max_expires_in_seconds"), "Not saved").waitFor();
  await review();
  await text(dialog, "Looser").waitFor();
  await check("settings-review");
  await commit("settings", {
    max_expires_in_seconds: 604800,
    share_attached_files: true,
    members_may_override: false,
  });
  assert.equal((await get(lower)).effective.max_expires_in_seconds, 604800);
  await choose("share_attached_files", "Members only");
  await api("PATCH", lower, { date_pattern: "YYYY-MM" });
  await save.click();
  const changed = text(p, "These settings changed while this page was open.");
  await changed.waitFor();
  await p.waitForFunction(
    () => document.activeElement?.textContent === "These settings changed while this page was open.",
  );
  assert.equal(await text(p, "Sharing settings saved").count(), 0);
  await text(
    row("default_expires_in_seconds"),
    "Shortened to this project's longest lifetime, 7 days.",
  ).waitFor();
  assert.ok(
    (await row("default_expires_in_seconds").getByRole("button").textContent()).includes(
      "Parcel's default: 30 days",
    ),
  );
  await check("settings-changed");
  await review();
  await text(dialog, "Stops links").waitFor();
  await commit("settings", { share_attached_files: false });
  await api("PATCH", lower, { folder: "desktop", default_bucket_id: b.id });
  await api("PATCH", upper, { projects_may_override: false, members_may_override: false });
  await p.reload();
  await p
    .getByText(/Acme decides this for every project/)
    .first()
    .waitFor();
  await p.getByText(/desktop, is not used/).waitFor();
  await check("settings-locked");
  await p.goto(origin + root + "/sharing/tools");
  await p
    .getByText(/Set by Acme/)
    .first()
    .waitFor();
  await check("tools-locked");
  await p.goto(project);
  await role(p, "table", "Sharing settings").waitFor();
  await p.context().setOffline(true);
  await p.getByText(/Your choices are kept. You can save them when Parcel is connected again/).waitFor();
  assert.ok(await row("max_expires_in_seconds").getByRole("button").isDisabled());
  await check("settings-offline");
  await p.context().setOffline(false);
  const checkOptions = async (level) => {
    for (const [key, state, label, message] of [
      ["default_expires_in_seconds", "periods", "30 days", "Longer than the longest lifetime."],
      ["visibility", "visibility", "Anyone with the link", "A password is required."],
    ]) {
      await row(key).getByRole("button").click();
      const option = role(p, "option", label);
      await option.waitFor();
      assert.ok(await option.isDisabled());
      await text(p.locator(".popup"), message).waitFor();
      await check(level + "-" + state);
      await p.keyboard.press("Escape");
    }
  };
  const personal = (await get("/me")).organizations.find(
    (m) => m.organization.kind === "personal",
  ).organization;
  await p.goto(origin + "/" + personal.slug + "/-/sharing");
  await p.getByText(/No link of yours can live longer/).waitFor();
  assert.equal(await row("members_may_override").count(), 0);
  await check("policy-personal");
  await api("PATCH", upper, { max_expires_in_seconds: 604800 });
  await p.goto(policy);
  await text(p, "Shortened to the longest lifetime, 7 days.").waitFor();
  await text(p, "Anyone with the link and the password, because a password is required.").waitFor();
  await check("policy-set");
  await checkOptions("policy");
  await api("PATCH", upper, {
    projects_may_override: null,
    members_may_override: null,
    require_password: null,
    require_revocable_links: null,
    max_expires_in_seconds: null,
    folder: null,
  });
  await api("PATCH", lower, { require_password: true });
  await p.goto(project);
  await text(p, "This instance allows at most 30 days.").waitFor();
  await text(p, "This project requires a password.").waitFor();
  await text(p, "Shortened to this project's longest lifetime, 7 days.").waitFor();
  await check("settings-stricter");
  await checkOptions("settings");
  await p.context().setOffline(true);
  await p.getByText(/Your choices are kept. You can save them when Parcel is connected again/).waitFor();
  assert.ok(await row("folder").getByRole("textbox").isDisabled());
  await check("settings-offline-folder");
  await p.context().setOffline(false);
  await api("PATCH", lower, {
    require_password: null,
    default_bucket_id: b.id,
    folder: null,
    members_may_override: null,
    max_expires_in_seconds: null,
    date_pattern: null,
    share_attached_files: null,
  });
}
