import { writeFile } from "node:fs/promises";
import { execFileSync } from "node:child_process";

const output = execFileSync(
  "bun",
  ["../node_modules/.bin/openapi-typescript", "../packages/contracts/openapi.yaml"],
  { encoding: "utf8" },
);
const source = output.replace(/^\s*\/\*\*[\s\S]*?\*\/\s*\n/gm, "");
await writeFile(new URL("../src/api/schema.ts", import.meta.url), source);
