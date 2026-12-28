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

function expire() {
  const updated = services(
    "exec",
    "-T",
    "postgres",
    "psql",
    "-U",
    "parcel",
    "-c",
    "UPDATE sessions SET created_at = now()-interval '2 hours' WHERE user_id IN (SELECT id FROM users WHERE email='kilgore@kilgore.trout')",
  );
  assert.match(updated, /UPDATE [1-9]/);
}

const browser = await engine.launch({
  executablePath: process.env[engine.name().toUpperCase() + "_PATH"],
  ...(screens && { headless: false, args: ["--hide-scrollbars"] }),
});
const problems = [];
async function page() {
  const context = await browser.newContext({
    baseURL,
    reducedMotion: "reduce",
    viewport: { width: 1440, height: 960 },
  });
  context.setDefaultTimeout(9000);
  const p = await context.newPage();
  p.on("pageerror", (e) => problems.push(e.name));
  return p;
}
async function check(p, label) {
  await auditPage(p, label, problems);
  if (screens) await (await import("../sharing/captures/capture.mjs")).capture(p, label);
}
try {
  await signOn({ page, dex, setup, expire, check });
  assert.deepEqual(problems, []);
  console.log(engine.name(), "sign-on completed");
} finally {
  await browser.close();
  if (container) docker("stop", "-t", "1", container);
  rmSync(directory, { recursive: true });
}
