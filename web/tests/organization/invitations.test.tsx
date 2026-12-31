import { expect, test } from "bun:test";
import { renderToStaticMarkup } from "react-dom/server";
import { client } from "../../src/api/client";
import { Expiry } from "../../src/organization/invitations/Pending";
import { invitations } from "../../src/organization/invitations/data";

test("expiry switches from date to UTC warning to expired exactly at each boundary", () => {
  const value = "2027-01-06T15:02:00+01:00";
  const render = (left: number) =>
    renderToStaticMarkup(<Expiry value={value} now={Date.parse(value) - left} />);
  expect(render(86400001)).toContain("6 Jan 2027");
  expect(render(86400000)).toContain("Expires soon");
  expect(render(1)).toContain("14:02 UTC");
  expect(render(0)).toContain("Expired");
});

test.each(["acme", undefined])("the invitation count covers all cursors for %s", async (org) => {
  const original = fetch;
  const cursors: (string | null)[] = [];
  try {
    Object.assign(globalThis, {
      fetch: async (request: Request) => {
        const url = new URL(request.url);
        expect(url.pathname).toBe("/api/v1/" + (org ? "orgs/" + org : "admin") + "/invitations");
        const cursor = url.searchParams.get("cursor");
        cursors.push(cursor);
        return Response.json({
          data: [{ id: cursor ? "older" : "newest" }],
          next_cursor: cursor ? null : "next",
        });
      },
    });
    expect((await client.fetchQuery(invitations(org))).map((row) => row.id)).toEqual(["newest", "older"]);
    expect(cursors).toEqual([null, "next"]);
  } finally {
    Object.assign(globalThis, { fetch: original });
    client.clear();
  }
});
