import { readFileSync } from "node:fs";

const data = readFileSync(
  new URL("../../../../backend/internal/httpapi/testdata/instance-audit.txt", import.meta.url),
  "utf8",
);
export const events = data
  .split("\n")
  .filter((line) => line.startsWith("instance "))
  .map((line) => {
    const [action, actor, target, json] = line.substring(9).split(" | ");
    const [type, ...name] = target.split(" ");
    return {
      action,
      resource: { type, name: name.join(" "), id: "target" },
      actor: { type: actor.split(" ")[0], name: actor.slice(actor.indexOf(" ") + 1), id: "actor" },
      metadata: JSON.parse(json.replaceAll('"*"', '"2026-12-30T13:58:40Z"')),
    };
  });
