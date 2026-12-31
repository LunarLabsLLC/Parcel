import { afterEach, expect, test } from "bun:test";
import { captureLink, takeLink } from "../../src/auth/link";
import { orgPath } from "../../src/shell/location";

afterEach(() => {
  takeLink("/recover");
  takeLink("/invite");
  history.replaceState(null, "", "/");
});

test("recovery clears the fragment before routing and hands it to the form once", () => {
  history.replaceState({ index: 3 }, "", "/recover#one-time");
  captureLink();
  expect(location.hash).toBe("");
  expect(location.pathname).toBe("/recover");
  expect(history.state).toEqual({ index: 3 });
  expect(takeLink("/recover")).toBe("one-time");
  expect(takeLink("/recover")).toBe("");
  captureLink();
  expect(takeLink("/recover")).toBe("");
});

test("invitations are cleared before routing and only handed to the invitation page", () => {
  history.replaceState(null, "", "/invite#invitation");
  captureLink();
  expect(location.hash).toBe("");
  expect(takeLink("/recover")).toBe("");
  expect(takeLink("/invite")).toBe("invitation");
  expect(takeLink("/invite")).toBe("");
});

test("an organization called recover stays reachable by its id", () => {
  const group = { slug: "recover", id: "org-id" } as Parameters<typeof orgPath>[0];
  expect(orgPath(group)).toBe(group.id);
  expect(orgPath({ ...group, slug: "recovery" })).toBe("recovery");
});
