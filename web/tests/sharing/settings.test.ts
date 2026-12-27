import { expect, test } from "bun:test";
import { sharingChanges } from "../../src/activity/sharing";
import { actionLabel } from "../../src/api/audit";
import type { Schema } from "../../src/api/client";
import type { Workspace } from "../../src/shell/location";
import { signMethods } from "../../src/sharing/model";
import {
  choices,
  delta,
  display,
  groups,
  inheritance,
  locked,
  review,
  type View,
} from "../../src/sharing/settings/model";
const base = {
  settings: { folder: "personal", require_password: null },
  effective: {
    max_expires_in_seconds: 2592000,
    default_expires_in_seconds: 86400,
    visibility: "public",
    members_may_override: true,
    projects_may_override: true,
    require_password: false,
    require_revocable_links: false,
    share_attached_files: false,
  },
} as View;

test("a level's limit never becomes the inherited option", () => {
  const parent: View = {
    ...base,
    sources: { default_expires_in_seconds: "default", visibility: "organization" },
  };
  const project: View = {
    ...parent,
    sources: { default_expires_in_seconds: "project", visibility: "project" },
    effective: { ...base.effective, default_expires_in_seconds: 604800, visibility: "password" },
  };
  expect(inheritance("default_expires_in_seconds", project, "Acme", parent)).toEqual({
    first: "Parcel's default: 1 day",
    reason: "Shortened to this project's longest lifetime, 7 days.",
  });
  expect(inheritance("visibility", project, "Acme", parent)).toEqual({
    first: "Acme's value: Anyone with the link",
    reason: "This project requires a password.",
  });
  expect(inheritance("default_expires_in_seconds", project, "Acme").first).toBe("Acme's value");
  const org = {
    ...project,
    sources: { default_expires_in_seconds: "organization", visibility: "organization" } as const,
  };
  expect(inheritance("default_expires_in_seconds", org)).toEqual({
    first: "Parcel's default",
    reason: "Shortened to the longest lifetime, 7 days.",
  });
  expect(inheritance("visibility", org).reason).toBe(
    "Anyone with the link and the password, because a password is required.",
  );
});

test("a settings patch keeps resets, false and zero and omits unchanged rules", () => {
  expect(
    delta(base.settings, {
      folder: null,
      require_password: null,
      members_may_override: false,
      max_expires_in_seconds: 0,
    }),
  ).toEqual({ folder: null, members_may_override: false, max_expires_in_seconds: 0 });
  expect(delta(base.settings, { folder: "personal" })).toEqual({});
});
test("a personal organization omits delegation and only projects offer a bucket", () => {
  const fields = (project: boolean, personal: boolean) =>
    groups(project, personal).flatMap(([, rules]) => rules);
  expect(fields(false, true)).not.toContain("members_may_override");
  expect(fields(false, false)).not.toContain("default_bucket_id");
  expect(fields(true, false)).not.toContain("projects_may_override");
  expect(fields(true, false)).toContain("share_attached_files");
});
test("project controls cannot lower an organization's protections", () => {
  const parent = {
    ...base,
    effective: {
      ...base.effective,
      projects_may_override: false,
      require_password: true,
      require_revocable_links: true,
      members_may_override: false,
    },
  };
  expect(locked("naming", parent.effective, "Studio")).toContain("Studio decides");
  expect(locked("require_password", parent.effective, "Studio")).toBe("Required by Studio.");
  expect(locked("require_revocable_links", parent.effective, "Studio")).toBe("Not allowed by Studio.");
  expect(locked("share_attached_files", parent.effective, "Studio")).toBeUndefined();
  const times = choices("max_expires_in_seconds", base, parent, {}, []);
  expect(times.filter((v) => v.disabled).map((v) => v.value)).toEqual([7776000, 31536000, 0]);
  expect(choices("default_expires_in_seconds", base, parent, {}, []).map((v) => v.label)).not.toContain(
    "Never",
  );
  expect(display("max_expires_in_seconds", 3888000)).toBe("45 days");
});
test("save review distinguishes loosening a rule from stopping links", () => {
  const rows = review(base, {
    max_expires_in_seconds: 0,
    share_attached_files: true,
    require_revocable_links: true,
    members_may_override: false,
    visibility: "password",
  });
  expect(rows.filter((r) => r.looser).map((r) => r.key)).toEqual([
    "max_expires_in_seconds",
    "share_attached_files",
  ]);
  expect(rows.filter((r) => r.stops).map((r) => r.key)).toEqual(["visibility", "require_revocable_links"]);
  expect(review(base, { visibility: "password" })[0].stops).toBeUndefined();
  expect(review(base, { require_password: true })[0].stops).toContain("downloads");
  expect(
    review(
      { ...base, effective: { ...base.effective, share_attached_files: true } },
      { share_attached_files: false },
    )[0].stops,
  ).toContain("attached buckets");
});
test("a signed download needs read and create, and an upload needs write alone", () => {
  const methods = (...rights: string[]) =>
    signMethods({ can: (p: string) => rights.includes(p) } as Workspace);
  expect(methods("object:read")).toEqual({ download: false, upload: false });
  expect(methods("object:write")).toEqual({ download: false, upload: true });
  expect(methods("shares.create", "object:read")).toEqual({ download: true, upload: false });
  expect(methods("shares.create", "object:write", "object:read")).toEqual({ download: true, upload: true });
});

test("Activity names administrative actions and reports only the rules that changed", () => {
  const policy = {
    action: "share_settings.update",
    resource: { type: "organization" },
    metadata: {
      before: { folder: "desk", require_revocable_links: null },
      after: { folder: "desk", require_revocable_links: true },
    },
  } as unknown as Schema["AuditEvent"];
  expect(actionLabel(policy.action, policy)).toBe("Changed sharing policy");
  expect(sharingChanges(policy)).toEqual({ "Signed URLs": "Not set here → Not allowed" });
  const event = {
    ...policy,
    action: "share.update",
    resource: { ...policy.resource, type: "share" },
    metadata: {
      administrative: true,
      owner: { name: "Jon" },
      bucket: "design",
      password_changed: true,
      before: { password_protected: true },
      after: { password_protected: true },
    },
  };
  expect(actionLabel(event.action, event)).toBe("Edited someone else's share link");
  expect(sharingChanges(event)).toEqual({ Owner: "Jon", Bucket: "design", Password: "Changed" });
});
