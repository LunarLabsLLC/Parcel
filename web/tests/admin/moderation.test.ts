import { expect, test } from "bun:test";
import { adminAccess } from "../../src/api/access";
import { loginDestination } from "../../src/auth/destination";
import { caseKeys, neighbours, nextOpen, queueFilters, validReference } from "../../src/admin/queue/model";
import { confirmation, matches } from "../../src/admin/cases/decisions";
import { review, locked, closesLinks, type DryRun, type Policy } from "../../src/admin/policy/model";
import { encodeQuery, parseQuery } from "../../src/shell/search";

test("j and k follow server order and stop at either boundary", () => {
  const rows = [{ id: "c" }, { id: "a" }, { id: "b" }];
  const visited: string[] = [];
  function keys(id: string) {
    const { previous, next } = neighbours(rows, id);
    return caseKeys(previous, next, (target) => visited.push(target!));
  }
  keys("c").k();
  keys("c").j();
  keys("a").j();
  keys("b").j();
  keys("b").k();
  keys("a").k();
  expect(visited).toEqual(["a", "b", "a", "c"]);
  expect(neighbours(rows, "closed")).toEqual({ previous: undefined, next: "c" });
});
test("the case address preserves every category, legal hold and order", () => {
  const query = "category=malware&category=phishing&hold=false&sort=oldest";
  const params = new URLSearchParams(encodeQuery(parseQuery(query)));
  expect(queueFilters(params)).toMatchObject({
    status: "open",
    legal_hold: false,
    category: ["malware", "phishing"],
    sort: "oldest",
  });
  expect(queueFilters(new URLSearchParams()).sort).toBe("severity");
  const id = "abcd1234-0000-4000-abcd-000000001234";
  expect(validReference(id)).toBe(true);
  expect(validReference(id.slice(0, 8))).toBe(false);
  expect(queueFilters(new URLSearchParams({ reference: id })).status).toBeUndefined();
});
test("typed decisions use the short case reference or organization slug", () => {
  const c = {
    content: "in_bucket",
    id: "abcd1234-0000-4000-abcd-000000001234",
    organization: { id: "one", name: "Studio", slug: "north-studios", suspended: false },
  } as const;
  for (const action of ["remove", "release_hold"] as const) {
    const expected = confirmation(c, action);
    expect(matches(expected, "  ABCD1234 ")).toBe(true);
    expect(matches(expected, c.id)).toBe(false);
    expect(matches(expected, "")).toBe(false);
  }
  expect(confirmation(c, "dismiss")).toBeUndefined();
  expect(confirmation({ ...c, content: "retained" }, "dismiss")).toBe("abcd1234");
  expect(confirmation(c, "place_hold")).toBeUndefined();
  expect(confirmation(c, "quarantine")).toBeUndefined();
  expect(matches(confirmation(c, "suspend_owner"), " north-STUDIOS ")).toBe(true);
  expect(matches(confirmation(c, "suspend_owner"), "abcd1234")).toBe(false);
});
test("only the server’s recent sign-in refusal steps up the session", () => {
  expect(adminAccess(403, "recent_sign_in_required")).toBe("reauthenticate");
  expect(adminAccess(403, "instance_admin_required")).toBe("denied");
  expect(adminAccess(401, "recent_sign_in_required")).toBeUndefined();
  expect(adminAccess(403, "organization_suspended")).toBeUndefined();
});
test("after sign-in a local admin deep link survives and external redirects are dropped", () => {
  const origin = "https://parcel.example.org";
  const next = "/admin/moderation/cases/abc?category=other&category=phishing&hold=true";
  expect(loginDestination(next, origin)).toBe(next);
  for (const target of [
    "/\t/[",
    "/..//example.org",
    "//example.org",
    "/\\example.org",
    "https://example.org",
    "/\t/example.org",
  ])
    expect(loginDestination(target, origin)).toBeUndefined();
});
test("policy review skips concurrent edits and marks weaker settings", () => {
  const saved = {
    public_exposure: "allowed",
    exposure: { public_links: true, signed_links: true },
    retention_days: 365,
    scan_public: true,
  } as Policy;
  const draft = { ...saved, retention_days: 30, public_exposure: "disabled" } as Policy;
  const result = review(saved, draft, { ...saved, retention_days: 90 });
  expect(result.conflicts).toEqual(["retention_days"]);
  expect(result.patch).toEqual({ public_exposure: "disabled" });
  expect(result.items[0].weaker).toBe(false);
  expect(review(draft, saved, draft).items[0].weaker).toBe(true);
  expect(locked("allowed", "requires_hash_scanner")).toBe(true);
  expect(locked("requires_hash_scanner", "disabled")).toBe(true);
  expect(locked("allowed", null)).toBe(false);
});

test("closure marks use the server’s dry run, including a file held back for a check", () => {
  const effect = {
    public_buckets: { before: "closed", after: "closed", files_closing: 0 },
    signed_links: { before: "closed", after: "closed" },
  } as DryRun;
  expect(closesLinks(effect)).toBe(false);
  expect(closesLinks({ ...effect, signed_links: { before: "open", after: "after_check" } })).toBe(true);
  expect(
    closesLinks({
      ...effect,
      public_buckets: {
        ...effect.public_buckets,
        before: "after_check",
        after: "after_check",
        files_closing: 1,
      },
    }),
  ).toBe(true);
  expect(closesLinks({ ...effect, signed_links: { before: "after_check", after: "open" } })).toBe(false);
});

test("after a decision the next open case skips settled rows and falls back to the first remaining case", () => {
  const rows = [
    { id: "first", status: "open" },
    { id: "gone", status: "removed" },
    { id: "last", status: "open" },
  ] as const;
  expect(nextOpen([...rows], "first")).toBe("last");
  expect(nextOpen([...rows], "last")).toBe("first");
  expect(nextOpen(rows.slice(0, 2), "first")).toBeUndefined();
});
