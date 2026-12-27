import { expect, test } from "bun:test";
import type { Schema } from "../../src/api/client";
import type { Workspace } from "../../src/shell/location";
import {
  duration,
  expiry,
  linkFilter,
  mayEdit,
  mayRestore,
  mayRevoke,
  pasted,
  restoreUntil,
  status,
  uploadQuery,
  type Share,
} from "../../src/sharing/model";
import { dated, periods, resolve, policyErrors } from "../../src/sharing/rules";
import { setupFile } from "../../src/sharing/tools/setup";

function workspace(...rights: Schema["Permission"][]) {
  return {
    me: { user: { id: "alex" } },
    project: { name: "Library" },
    member: { organization: { name: "Studio" } },
    can: (scope: Schema["Permission"]) => rights.includes(scope),
  } as Workspace;
}
const own = { owner: { id: "alex" }, file: {} } as Share;
const other = { owner: { id: "sam" }, file: {} } as Share;
test("only the owner may use own permissions, even when someone else created the link with a key", () => {
  const w = workspace("shares.read.all", "shares.update.own", "shares.revoke.own");
  expect(mayEdit(w, own)).toBe(true);
  expect(mayRevoke(w, own)).toBe(true);
  expect(mayEdit(w, other)).toBe(false);
  expect(mayRevoke(w, other)).toBe(false);
  expect(mayEdit(w, { ...other, owner: null })).toBe(false);
  expect(mayRevoke(w, { ...own, revoked_at: "2027-01-01T00:00:00Z" })).toBe(false);
  expect(mayEdit(w, { ...own, file: null })).toBe(false);
  expect(mayRevoke(workspace("shares.revoke.all"), other)).toBe(true);
});
test("undo needs update rights and respects the person who revoked the link", () => {
  const link = { ...own, revoked_at: "2027-01-01T00:00:00Z", revoked_by: { name: "Sam", id: "sam" } };
  expect(mayRestore(workspace("shares.revoke.own"), link)).toBe(false);
  expect(mayRestore(workspace("shares.update.own"), link)).toBe(false);
  expect(mayRestore(workspace("shares.update.all"), link)).toBe(true);
  expect(mayRestore(workspace("shares.update.own"), { ...link, revoked_by: own.owner })).toBe(true);
  expect(restoreUntil(link)).toBe(Date.parse("2027-01-01T00:10:00Z"));
});
test("reach decides the label of live links and ended status comes from the API", () => {
  for (const [reach, label] of Object.entries({
    open: "Active",
    awaiting_scan: "Awaiting scan",
    scan_delayed: "Scan delayed",
    under_review: "Under review",
    quarantined: "Quarantined",
    sharing_closed: "Links closed",
  })) {
    expect(status({ reach: reach as Share["reach"], status: "active" }).label).toBe(label);
    expect(linkFilter(reach)).toEqual({ reach: [reach] });
  }
  expect(status({ reach: "ended", status: "limit_reached" }).label).toBe("Limit reached");
  expect(linkFilter("limit_reached")).toEqual({ status: "limit_reached" });
  expect(linkFilter("all")).toEqual({});
});
test("expiry uses a single UTC instant, including custom dates and month boundaries", () => {
  const now = Date.parse("2026-12-31T23:00:00Z");
  expect(expiry("3600", now)).toBe("2027-01-01T00:00:00.000Z");
  expect(duration("2027-01-01T00:00", now)).toBe(3600);
  expect(expiry("never", now)).toBeNull();
  expect(dated("YYYY/MM/DD", new Date(now))).toBe("2026/12/31");
  expect(dated("YYYY-MM", new Date(now))).toBe("2026-12");
  expect(dated("none")).toBe("");
});
test("project defaults, maximum expiry, and locked fields use the effective policy", () => {
  const w = workspace("shares.create");
  const data = {
    effective: {
      visibility: "password",
      default_expires_in_seconds: 7200,
      max_expires_in_seconds: 86400,
      members_may_override: true,
    },
    sources: { default_expires_in_seconds: "project", max_expires_in_seconds: "organization" },
  } as Schema["ShareSettings"];
  const rules = resolve(w, data);
  expect(rules.initial).toBe("7200");
  expect(rules.level).toBe("Studio");
  expect(rules.required).toBe(false);
  expect(periods(rules).map((p) => p.id)).toEqual(["3600", "7200", "86400"]);
  data.effective.members_may_override = false;
  const locked = resolve(w, data);
  expect(locked.required).toBe(true);
  expect(locked.level).toBe("Library");
  const changed = {
    code: "share_policy_violation",
    status: 422,
    title: "Settings changed",
    request_id: "test",
    errors: ["visibility", "folder", "expires_in_seconds", "new_field"].map((field) => ({
      field,
      detail: "New rule",
    })),
  };
  expect(policyErrors(changed, w, locked)).toEqual({
    password: "A password is required now.",
    settings: "Names and folders are fixed now.",
    expiry: "Longer than Library allows now. The longest is 2 hours.",
    other: "New rule",
  });
  expect(policyErrors({ ...changed, errors: [], detail: "New rule" }, w, locked)).toEqual({
    other: "New rule",
  });
  expect(periods(locked).map((p) => p.id)).toEqual(["3600", "7200"]);
  data.effective.visibility = "members";
  expect(resolve(w, data).off).toBe(true);
});
test("a pasted address is plain text and files win when both are available", () => {
  const data = new DataTransfer();
  data.setData("text/plain", "https://parcel.test/image");
  expect(pasted(data)).toEqual({ kind: "snippet", text: "https://parcel.test/image" });
  data.items.add(new File(["notes"], "notes.txt"));
  expect(pasted(data).files?.[0].name).toBe("notes.txt");
  expect(pasted(null).empty).toBe(true);
});
test("device setup omits inherited choices and keeps passwords on the device", () => {
  const params = uploadQuery({ naming: undefined, folder: "", max_downloads: 2 });
  expect(params.toString()).toBe("folder=&max_downloads=2");
  const curl = setupFile("https://parcel.test", "/orgs/a", {}, undefined, true);
  expect(curl).toContain('"$PARCEL_UPLOAD_KEY"');
  expect(curl).toContain('"$PARCEL_SHARE_PASSWORD"');
  expect(curl).not.toContain("expires_in_seconds");
  expect(curl).not.toContain("shares?");
  const script = setupFile("https://parcel.test", "/orgs/a", { folder: "one's folder" }, "fixture-key", true);
  expect(script).toContain("one%27s+folder");
  expect(script).toContain("flameshot gui --raw");
  expect(script).toContain('"$PARCEL_SHARE_PASSWORD"');
});
