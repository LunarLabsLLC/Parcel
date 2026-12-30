import { afterEach, expect, test } from "bun:test";
import { captureRecoveryLink, takeRecoveryLink } from "../../src/auth/recovery/link";
import { orgPath } from "../../src/shell/location";

afterEach(() => {
  takeRecoveryLink();
  history.replaceState(null, "", "/");
});

test("recovery clears the fragment before routing and hands it to the form once", () => {
  history.replaceState({ index: 3 }, "", "/recover#one-time");
  captureRecoveryLink();
  expect(location.hash).toBe("");
  expect(location.pathname).toBe("/recover");
  expect(history.state).toEqual({ index: 3 });
  expect(takeRecoveryLink()).toBe("one-time");
  expect(takeRecoveryLink()).toBe("");
  captureRecoveryLink();
  expect(takeRecoveryLink()).toBe("");
});

test("recovery leaves invitation fragments for the invitation page", () => {
  history.replaceState(null, "", "/invite#invitation");
  captureRecoveryLink();
  expect(location.hash).toBe("#invitation");
  expect(takeRecoveryLink()).toBe("");
});

test("an organization called recover stays reachable by its id", () => {
  const group = { slug: "recover", id: "org-id" } as Parameters<typeof orgPath>[0];
  expect(orgPath(group)).toBe(group.id);
  expect(orgPath({ ...group, slug: "recovery" })).toBe("recovery");
});
