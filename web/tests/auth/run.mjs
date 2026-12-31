import { execFileSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";
import { chromium, firefox, webkit } from "playwright-core";
import { auditPage } from "../browser/audit.mjs";
import { signOn } from "./flows.mjs";

const baseURL = process.env.PARCEL_TEST_URL;
const setup = process.env.PARCEL_TEST_SETUP;
assert.ok(["localhost", "parcel.localhost"].includes(new URL(baseURL).hostname));
assert.ok(setup);
const engine = { chromium, firefox, webkit }[process.env.ENGINE ?? "chromium"];
const screens = process.env.PARCEL_SCREENSHOTS && engine === chromium;
const captures = screens && (await import("../sharing/captures/capture.mjs"));
const stage =
  captures &&
  [...captures.sizes, ...captures.variants].find(
    ([width, , label = width]) => String(label) === (process.env.PARCEL_STAGE_SIZE ?? "1440"),
  );
if (screens) assert.ok(stage);
const compose = fileURLToPath(new URL("../../../deploy/compose/", import.meta.url));
const source = readFileSync(join(compose, "dex/dex.test.yaml"), "utf8");
const docker = (...args) => execFileSync("docker", args, { encoding: "utf8" }).trim();
const services = (...args) => docker("compose", "-f", join(compose, "docker-compose.test.yml"), ...args);
const image = services("config", "--images")
  .split("\n")
  .find((line) => line.startsWith("ghcr.io/dexidp/dex:"));
const directory = mkdtempSync(join(tmpdir(), "parcel-dex-"));
let container;

const dex = {
  issuer: source.match(/issuer: (\S+)/)[1],
  id: source.match(/- id: (\S+)/)[1],
  secret: source.match(/secret: (\S+)/)[1],
  async configure(redirect) {
    assert.ok(redirect.startsWith(baseURL + "/api/v1/auth/providers/"));
    const file = join(directory, "dex.yaml");
    writeFileSync(file, source.replace(/http:\/\/parcel\.test\/api.*callback/, redirect));
    container = docker(
      "run",
      "--rm",
      "-d",
      "-p",
      "127.0.0.1:55556:5556",
      "-v",
      file + ":/config.yaml:ro",
      image,
      "dex",
      "serve",
      "/config.yaml",
    );
    for (let i = 0; i < 50; i++) {
      const res = await fetch(dex.issuer + "/.well-known/openid-configuration").catch(() => null);
      if (res?.ok) return;
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
    throw Error("Dex did not start");
  },
};

function sql(statement) {
  return services("exec", "-T", "postgres", "psql", "-U", "parcel", "-v", "ON_ERROR_STOP=1", "-c", statement);
}
function expire(all = false) {
  const updated = sql(
    "UPDATE sessions SET authenticated_at = now()-interval '2 hours'" +
      (all
        ? ""
        : " WHERE provider_id IS NOT NULL AND user_id IN (SELECT id FROM users WHERE email='kilgore@kilgore.trout')"),
  );
  assert.match(updated, /UPDATE [1-9]/);
}

const browser = await engine.launch({
  executablePath: process.env[engine.name().toUpperCase() + "_PATH"],
  ...(screens && { headless: false, args: ["--hide-scrollbars"] }),
});
const problems = [];
async function page(second = false, options = {}) {
  const [width, height, label] =
    stage && (second || process.env.PARCEL_TEST_TWO_STEP === "instance-invitations") ? stage : [1440, 960];
  const context = await browser.newContext({
    baseURL,
    reducedMotion: "reduce",
    viewport: { width, height },
    hasTouch: width <= 390,
    deviceScaleFactor: label === "zoom-200" ? 2 : 1,
    ...options,
  });
  if (label === "1440-compact")
    await context.addInitScript(() =>
      localStorage.setItem("parcel.preferences", JSON.stringify({ density: "compact" })),
    );
  context.setDefaultTimeout(9000);
  const p = await context.newPage();
  p.on("pageerror", (e) => problems.push(e.name));
  return p;
}
async function prepare(page, name) {
  if (name === "audit-later-error" || name === "audit-older" || name === "audit-end")
    await page.locator(".status").scrollIntoViewIfNeeded();
  if (name === "security-second" || name === "org-second")
    await page
      .getByRole("dialog", { name: "Enter your code" })
      .getByRole("button", { name: "Use a recovery code" })
      .waitFor();
  if (name === "codes-leave")
    await page.getByRole("dialog", { name: "Leave without storing these recovery codes?" }).waitFor();
  if (name === "org-provider")
    assert.ok(
      await page
        .getByRole("heading", { name: /Members without/ })
        .locator("small")
        .evaluate((el) => el.offsetHeight <= Math.ceil(parseFloat(getComputedStyle(el).lineHeight))),
    );
  if (name === "security-offline") {
    const logo = page.getByRole("img", { name: "Parcel", exact: true }).first();
    if (await logo.isVisible()) await logo.evaluate((img) => img.decode());
  }
  if (name === "org-many-page")
    await page.getByRole("link", { name: /All .* in Members/ }).scrollIntoViewIfNeeded();
  if (name === "app-menu" && !(await page.getByRole("menu").isVisible()))
    await page.getByRole("button", { name: "Actions for authenticator app" }).click();
  if (
    name.startsWith("passkey-") &&
    !name.startsWith("passkey-removed") &&
    !(await page.getByRole("dialog").count())
  )
    await page.getByRole("heading", { name: "Passkeys", exact: true }).first().scrollIntoViewIfNeeded();
  if (name === "provider-pending") assert.equal(await page.getByRole("tooltip").isVisible(), false);
  if (name === "test-failed" || name === "edit")
    await page.getByRole("button", { name: "Save provider" }).scrollIntoViewIfNeeded();
  if (name === "provider-menu" && !(await page.getByRole("menu").isVisible())) {
    await page.getByRole("button", { name: "Actions for Dex" }).click();
    await page.getByRole("menu").waitFor();
  }
}
async function check(p, label, session, view) {
  const sessions = process.env.PARCEL_TEST_TWO_STEP === "sessions";
  if (sessions || process.env.PARCEL_TEST_TWO_STEP === "recovery") console.log(label);
  if (screens) {
    const { sizes, variants, capture } = captures;
    const login = process.env.PARCEL_TEST_TWO_STEP === "flows" && label.startsWith("second-");
    const extra = [
      "app-remove-required",
      "blocked",
      "blocked-provider",
      "codes-first",
      "codes-leave",
      "example-recovery",
      "example-setup",
      "members",
      "members-all-without",
      "org-invitation",
      "org-many",
      "org-many-page",
      "org-optional",
      "org-provider",
      "org-recent",
      "org-required",
      "org-review",
      "org-second",
      "org-stop",
      "passkey-remove-other",
      "people",
      "people-confirm",
      "people-result",
      "second-choices",
      "security-all",
      "security-on",
      "security-recent",
      "security-reset",
      "security-second",
      "setup-app",
      "authentication",
      "connect",
      "connect-password",
      "create",
      "edit",
      "login",
      "login-providers",
      "provider-menu",
      "recent-provider",
      "register-providers",
      "security",
    ].includes(label);
    if (process.env.PARCEL_TEST_TWO_STEP === "audit-retention") {
      const views =
        label === "retention-focus"
          ? [...sizes, ...variants.filter(([, , name]) => name === "zoom-200")]
          : sizes;
      return capture(
        p,
        label,
        async () => {
          await view?.prepare?.(p);
          const theme = await p.evaluate(() => document.documentElement.dataset.theme);
          await auditPage(p, label + "-" + p.viewportSize().width + "-" + theme, problems);
        },
        session,
        views,
      );
    }
    if (process.env.PARCEL_TEST_TWO_STEP === "invitations") {
      const views = [...sizes];
      if (label.startsWith("link-") || label.endsWith("-long")) views.push(variants[0]);
      else if (label === "pending") views.push(...variants);
      await capture(p, label, view?.prepare, session, views);
    } else if (process.env.PARCEL_TEST_TWO_STEP === "instance-invitations") {
      const views = [...sizes];
      if (label === "pending") views.push(...variants);
      else if (label === "invite-limited" || label === "pending-long") views.push(variants[0], variants[2]);
      else if (
        label.endsWith("-long") ||
        ["invitation-link", "invitation-link-shown", "grant", "account-person"].includes(label)
      )
        views.push(variants[0]);
      await capture(p, label, view?.prepare, session, views);
      await view?.prepare?.(p, label);
    } else if (label.startsWith("audit-") || label.startsWith("account-sessions-")) {
      await capture(
        p,
        label,
        view?.prepare ?? prepare,
        session,
        view?.sizes ?? sizes.filter(([width]) => width !== 1024),
      );
    } else if (sessions) {
      const views = ["login", "login-checked", "login-provider", "login-provider-checked"].includes(label)
        ? [...sizes, variants[0], variants[2]]
        : sizes.filter(([width]) => width !== 1024);
      await capture(p, label, prepare, session, views);
    } else if (process.env.PARCEL_TEST_TWO_STEP === "recovery")
      await capture(p, label, prepare, session, [...sizes, variants[0], variants[2]]);
    else if (login || !process.env.PARCEL_STAGE_SIZE)
      await capture(p, label, prepare, session, login ? [stage] : extra ? [...sizes, ...variants] : sizes);
  }
  if (label === "connected-toast") assert.ok(await p.getByText("Connected Dex to your account.").isVisible());
  await auditPage(p, label, problems);
}
try {
  const suite = process.env.PARCEL_TEST_TWO_STEP;
  if (suite === "invitations") {
    const { run } = await import("../organization/invitations.mjs");
    await run({ page, setup, check, sql, captures });
  } else if (suite === "instance-invitations") {
    const { run } = await import("../admin/invitations.mjs");
    await run({ page, setup, check, expire, sql, dex });
  } else if (suite === "audit-retention") {
    const { run } = await import("../admin/audit/retention.mjs");
    await run({ page, setup, check, sql });
  } else if (suite === "audit") {
    const { run } = await import("../admin/instance.mjs");
    await run({ page, setup, check, expire, sql, captures });
  } else if (suite) {
    assert.ok(
      [
        "flows",
        "passkeys",
        "states",
        "org",
        "exceptions",
        "enforcement",
        "revoked",
        "recovery",
        "sessions",
        "account-sessions",
      ].includes(suite),
    );
    if (suite === "passkeys" || suite === "revoked") assert.equal(engine.name(), "chromium");
    const { run } = await import("./steps/" + suite + ".mjs");
    await run({ page, setup, check, expire, sql, dex, captures });
  } else await signOn({ page, dex, setup, expire, check });
  assert.deepEqual(problems, []);
  console.log(engine.name(), "sign-on completed");
} finally {
  await browser.close();
  if (container) docker("stop", "-t", "1", container);
  rmSync(directory, { recursive: true });
}
