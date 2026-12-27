import assert from "node:assert/strict";
import { randomUUID } from "node:crypto";
import { request } from "playwright-core";

export const role = (p, r, name) => p.getByRole(r, { name, exact: true });
export const button = (p, name) => role(p, "button", name);
export const heading = (p, name) => role(p, "heading", name).waitFor();
export const text = (p, name) => p.getByText(name, { exact: true });

export async function signedRefusals(p, url, settings, protect, check) {
  const dialog = p.getByRole("dialog");
  const sign = button(dialog, "Create signed URL");
  const download = role(dialog, "radio", "Download");
  const upload = role(dialog, "radio", "Upload");
  const expires = dialog.getByRole("button", { name: /Expires/ });
  const verifyRefusedDownload = async () => {
    assert.ok(await sign.isDisabled(), "A refused download must not arm an upload");
    assert.ok(await download.isChecked());
    assert.ok(await download.isDisabled());
    assert.equal(await dialog.getByLabel("Maximum size in bytes").count(), 0);
  };
  const verifyUploadOnly = async () => {
    assert.ok(await download.isDisabled());
    assert.ok(await upload.isChecked());
  };
  const open = async () => {
    await p.goto(url);
    await button(p, "Signed URL").click();
    await sign.waitFor();
    await download.waitFor();
  };
  await open();
  await check("signed-url");
  await settings({ require_revocable_links: true });
  await sign.click();
  await dialog.getByText(/Signed URLs are not allowed in Web assets now/).waitFor();
  await button(dialog, "Create link").waitFor();
  assert.equal(await sign.count(), 0);
  assert.equal(await expires.count(), 0);
  assert.equal(await download.count(), 0);
  await check("signed-url-disabled");
  await button(dialog, "Create link").press("Enter");
  await heading(dialog, "Create link");
  await text(dialog, new URL(url).searchParams.get("object")).waitFor();
  await button(dialog, "Create link").waitFor();
  await check("signed-url-fallback");
  await settings({ require_revocable_links: null });
  await open();
  await settings({ require_password: true });
  await sign.click();
  await dialog.getByText(/Not created. Web assets allows no link/).waitFor();
  await verifyRefusedDownload();
  await check("signed-url-password-policy");
  await open();
  await verifyUploadOnly();
  await check("signed-url-requires-password");
  await settings({ require_password: null });
  await open();
  const remove = await protect();
  await sign.click();
  await dialog.getByText(/Not created. This object has a share link/).waitFor();
  await verifyRefusedDownload();
  await check("signed-url-password-object");
  await expires.click();
  await role(p, "option", "15 minutes").click();
  await verifyRefusedDownload();
  await upload.press("Space");
  await verifyUploadOnly();
  assert.ok(await sign.isEnabled());
  await dialog.getByLabel("Maximum size in bytes").waitFor();
  await open();
  await verifyUploadOnly();
  await check("signed-url-protected");
  await remove();
  await open();
  await settings({ max_expires_in_seconds: 900, default_expires_in_seconds: 900 });
  await sign.click();
  const problem = dialog.getByRole("alert").filter({ hasText: /The longest is 15 minutes/ });
  await problem.waitFor();
  assert.ok(await sign.isDisabled());
  assert.ok((await expires.textContent()).includes("Choose a lifetime"));
  assert.ok(
    (await expires.getAttribute("aria-describedby"))
      ?.split(" ")
      .includes(await problem.evaluate((el) => el.parentElement.id)),
  );
  await check("signed-url-expiry");
  await expires.click();
  await role(p, "option", "15 minutes").waitFor();
  assert.deepEqual(await p.getByRole("option").allTextContents(), ["15 minutes"]);
  await role(p, "option", "15 minutes").click();
  assert.equal(await problem.count(), 0);
  assert.ok(await sign.isEnabled());
}

export async function workspace(origin, credentials) {
  const http = await request.newContext({ baseURL: origin, extraHTTPHeaders: { Origin: origin } });
  async function api(method, path, data, headers = {}) {
    const response = await http.fetch("/api/v1" + path, {
      method,
      data,
      headers: { "Idempotency-Key": randomUUID(), ...headers },
    });
    if (!response.ok()) {
      const error = await response.json().catch(() => ({}));
      throw new Error(
        [
          method,
          path.split("?")[0],
          response.status(),
          error.code,
          error.errors?.map((e) => e.field + " " + e.detail),
        ].join(" "),
      );
    }
    if (response.status() !== 204) return response.json();
  }
  const get = (path) => api("GET", path);
  const post = (path, body) => api("POST", path, body);
  const config = await get("/auth/config");
  const account = { email: "sharing@example.org", password: credentials.password };
  if (config.registration === "setup")
    await post("/auth/register", { ...account, name: "Mira Okafor", setup_token: credentials.setup });
  else await post("/auth/login", account);
  const org = await post("/orgs", { name: "Acme", slug: "acme-" + randomUUID().slice(0, 8) });
  const projects = "/orgs/" + org.id + "/projects";
  const policy = "/admin/moderation/policy";
  async function exposure(value) {
    const current = await get(policy);
    if (current.public_exposure !== value)
      await api("PATCH", policy, { public_exposure: value, expected_updated_at: current.updated_at });
  }
  await exposure("allowed");
  const slug = "library-" + randomUUID().slice(0, 8);
  const project = await post(projects, { name: "Web assets", slug, description: "" });
  const root = "/" + (org.slug || org.id) + "/" + slug;
  const base = projects + "/" + project.id;
  const bucket = async (name = "shares-" + slug.slice(-8)) =>
    post(base + "/buckets", { name, visibility: "private" });
  const store = async (b, key, text = "Parcel preview") =>
    api(
      "PUT",
      base + "/buckets/" + b.id + "/objects/content?" + new URLSearchParams({ key }),
      Buffer.from(text),
      { "Content-Type": "text/plain" },
    );
  const share = (b, key, options = {}) =>
    post(base + "/shares", { bucket_id: b.id, key, show_sender: false, ...options });
  return { root, base, org, project, get, post, api, bucket, store, share, exposure, http };
}
