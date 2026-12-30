import { createHmac, randomUUID } from "node:crypto";
import { join } from "node:path";
import assert from "node:assert/strict";
import { button, heading } from "../../sharing/fixture.mjs";

export const security = "/account/security";
export const dialog = (p) => p.getByRole("dialog").last();
export const field = (p, label) => p.getByLabel(label, { exact: true });
export const owner = "mira@example.org";
export const email = "jon@example.org";

export async function record({ page, captures }, group, play, suffix = "") {
  const dir = process.env.PARCEL_SCREENSHOTS;
  assert.ok(captures && dir);
  const width = Number(process.env.PARCEL_STAGE_SIZE ?? 1440);
  const [, height] = captures.sizes.find(([w]) => w === width);
  const colorScheme = process.env.PARCEL_STAGE_THEME ?? "light";
  assert.ok(["light", "dark"].includes(colorScheme));
  const name = group + "-" + width + "-" + colorScheme + suffix + ".webm";
  const person = await page(true, {
    colorScheme,
    reducedMotion: "no-preference",
    recordVideo: { dir, size: { width, height } },
  });
  const video = person.video();
  try {
    await play(person);
    assert.equal(await person.evaluate(() => document.documentElement.dataset.theme), colorScheme);
  } finally {
    await person.context().close();
  }
  await video.saveAs(join(dir, name));
  await video.delete();
}

export async function watchNotices(p) {
  await p.addInitScript(() => {
    const send = window.fetch;
    window.fetch = (request, options) => {
      if (request.url?.endsWith("/me/two-step/notices/seen")) window.receipt = request.clone().json();
      return send(request, options);
    };
  });
}

export async function api(p, path, data, method = data ? "POST" : "GET") {
  const r = await p.request.fetch("/api/v1" + path, {
    method,
    data,
    headers: { Origin: new URL(p.url()).origin, "Idempotency-Key": randomUUID() },
  });
  if (!r.ok()) throw Error([path.split("?")[0], r.status(), (await r.json()).code].join(" "));
  if (r.status() !== 204) return r.json();
}

export async function register(p, setup, mail = owner) {
  const pwd = randomUUID();
  await p.goto("/login");
  const result = await api(p, "/auth/register", {
    name: mail === owner ? "Mira Okafor" : "Jon Abel",
    email: mail,
    password: pwd,
    setup_token: setup,
  });
  return { pwd, user: result.user };
}

export function code(key, offset = 0) {
  const bits = Array.from(key, (c) =>
    "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".indexOf(c).toString(2).padStart(5, "0"),
  ).join("");
  const bytes = Buffer.from(bits.match(/.{8}/g).map((b) => Number.parseInt(b, 2)));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30000) + offset));
  const mac = createHmac("sha1", bytes).update(counter).digest();
  return String((mac.readUInt32BE(mac.at(-1) & 15) & 0x7fffffff) % 1000000).padStart(6, "0");
}

export function wrongCode(key) {
  const values = [-1, 0, 1, 2].map((offset) => code(key, offset));
  return ["111111", "222222", "333333", "444444", "555555"].find((n) => !values.includes(n));
}

export async function sheet(p, check, label) {
  await heading(p, "Save your recovery codes");
  const modal = dialog(p);
  const list = await modal.getByRole("listitem").allTextContents();
  assert.equal(list.length, 10);
  assert.ok(list.every((c) => /^[a-z0-9]{4}(-[a-z0-9]{4}){3}$/.test(c)));
  await p.keyboard.press("Escape");
  assert.ok(await button(modal, "Done").isDisabled());
  if (label === "codes-first") {
    const pending = p.waitForEvent("download");
    await button(modal, "Download as .txt").click();
    const file = await pending;
    assert.equal(file.suggestedFilename(), "parcel-recovery-codes.txt");
    const lines = [];
    for await (const chunk of await file.createReadStream()) lines.push(chunk);
    assert.ok(Buffer.concat(lines).toString() === list.join("\n"));
    await file.delete();
    await p.evaluate(() => history.back());
    await heading(p, "Leave without storing these recovery codes?");
    await check(p, "codes-leave");
    await button(dialog(p), "Cancel").click();
    await heading(p, "Save your recovery codes");
    assert.deepEqual(await modal.getByRole("listitem").allTextContents(), list);
  }
  await check(p, label);
  await modal.getByText("I have stored the codes.").click();
  await button(modal, "Done").click();
  return list;
}

export async function otherSessions(page, password, count) {
  for (let i = 0; i < count; i++) {
    const client = await page();
    await client.goto("/login");
    await api(client, "/auth/login", { email: owner, password });
    await client.context().close();
  }
}

export async function signIn(p, mail, password) {
  await p.goto("/login?next=%2Faccount%2Fsecurity");
  await field(p, "Email").fill(mail);
  await field(p, "Password").fill(password);
  await p.evaluate(() => document.fonts.ready);
  const mark = p.getByRole("img", { name: "Parcel", exact: true });
  const before = await mark.boundingBox();
  const headings = await p.evaluateHandle(() => {
    const titles = [];
    const observer = new MutationObserver(() => titles.push(document.querySelector("h1")?.textContent));
    observer.observe(document.body, { subtree: true, childList: true, characterData: true });
    return { observer, titles };
  });
  await button(p, "Sign in").click();
  await heading(p, "Enter your code");
  assert.ok(
    await headings.evaluate(({ observer, titles }) => {
      observer.disconnect();
      return !titles.includes("Signing in");
    }),
  );
  await headings.dispose();
  const after = await mark.boundingBox();
  assert.ok(Math.abs(after.y - before.y) <= 1, `Mark moved from ${before.y} to ${after.y}`);
}

export async function enter(p, value) {
  const input = p.locator('input[name="code"]');
  await input.fill(value);
  await input.press("Enter");
}

export async function setupApp(p, check, wrong = true) {
  await button(p, "Set up an authenticator app").click();
  const modal = dialog(p);
  const key = (await modal.locator("code").first().innerText()).replaceAll(" ", "");
  assert.match(key, /^[A-Z2-7]+$/);
  await check(p, "setup-app");
  if (wrong) {
    await enter(p, wrongCode(key));
    await modal.getByText(/Check that your phone/).waitFor();
    await check(p, "setup-wrong");
  }
  await enter(p, code(key));
  return { key, codes: await sheet(p, check, "codes-first") };
}
