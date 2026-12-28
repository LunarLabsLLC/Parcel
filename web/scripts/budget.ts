import { gzipSync } from "node:zlib";
import { readFileSync } from "node:fs";
import type { Manifest } from "vite";

const icons = ["glyphs", "workspace", "security"].reduce(
  (bytes, group) => bytes + gzipSync(readFileSync("../packages/ui/src/icons/" + group + ".tsx")).length,
  0,
);
console.log(`Icons ${(icons / 1000).toFixed(1)} / 20 KB gzip`);
if (icons > 20000) process.exitCode = 1;

const manifest: Manifest = JSON.parse(readFileSync("dist/.vite/manifest.json", "utf8"));
const routes = Object.entries(manifest).filter(([, item]) => item.isDynamicEntry);
const entry = Object.keys(manifest).find((name) => manifest[name].isEntry);
if (!entry) throw new Error("Missing entry point");
const shell = routes.filter(([name]) => /\/(Shell|Transfers)\.tsx$/.test(name)).map(([name]) => name);
if (shell.length !== 2) throw new Error("Missing workspace chunks");
function check(label: string, names: string[], budget: number) {
  const files = new Set<string>();
  function visit(name: string) {
    const chunk = manifest[name];
    if (files.has(chunk.file)) return;
    files.add(chunk.file);
    for (const child of chunk.imports ?? []) visit(child);
  }
  for (const name of names) visit(name);
  const size = [...files].reduce((sum, file) => sum + gzipSync(readFileSync("dist/" + file)).length, 0);
  console.log(`${label} ${(size / 1000).toFixed(1)} / ${budget} KB gzip`);
  if (size > budget * 1000) process.exitCode = 1;
}
check("Sign in", [entry], 160);
check("Workspace", [entry, ...shell], 230);
for (const [name] of routes) {
  if (shell.includes(name)) continue;
  const stage = name.endsWith("/Invite.tsx");
  check(
    name,
    stage ? [entry, name] : [entry, ...shell, name],
    stage ? 160 : name.endsWith("/Browser.tsx") ? 320 : 270,
  );
}
