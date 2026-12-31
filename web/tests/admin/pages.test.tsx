import { App } from "../../src/shell/App";
import Suspensions from "../../src/admin/lists/Suspensions";
import Policy from "../../src/admin/policy/Policy";
import type { Policy as Saved } from "../../src/admin/policy/model";
import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import { QueryClientProvider, onlineManager } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterContextProvider,
} from "@tanstack/react-router";
import { createRoot, type Root } from "react-dom/client";
import type { ReactNode } from "react";
import { client, type Schema } from "../../src/api/client";
import People from "../../src/admin/people/People";
import Administrator from "../../src/admin/people/Administrator";
import InviteMember from "../../src/organization/invitations/InviteMember";
import CasePage from "../../src/admin/cases/Case";
import { Decisions } from "../../src/admin/cases/Decision";
import { available } from "../../src/admin/cases/decisions";
import { casePath, type Case } from "../../src/admin/queue/model";
import { moderation, retention } from "../../src/admin/access";
import Retention from "../../src/admin/audit/Retention";
import { createLog, settings } from "../../src/admin/audit/log";

const version = "2026-12-27T17:02:08.552189Z";
const updated = "2026-12-27T17:02:08.552190Z";
const item = {
  id: "4f9c21d8",
  updated_at: version,
  key: "notes.txt",
  content: "in_bucket",
  status: "open",
  category: "phishing",
  severity: "high",
  legal_hold: false,
  findings: [],
  report_count: 1,
} as Case;
const me = { user: { id: "admin", instance_admin: true }, organizations: [] };
const original = fetch;
const requests: Request[] = [];
const answers: Response[] = [];
let root: Root;
let reads = 0;
beforeEach(async () => {
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => me });
  Object.assign(globalThis, {
    fetch: async (request: Request) => {
      requests.push(request);
      return answers.shift()!;
    },
  });
  root = createRoot(document.body.appendChild(document.createElement("div")));
  reads = 0;
});
afterEach(() => {
  root.unmount();
  document.body.replaceChildren();
  Object.assign(globalThis, { fetch: original });
  client.clear();
  onlineManager.setOnline(true);
  requests.length = answers.length = 0;
});
async function mount(content: ReactNode, path = moderation) {
  const router = createRouter({
    routeTree: createRootRoute(),
    history: createMemoryHistory({ initialEntries: [path] }),
  });
  await router.load();
  root.render(
    <QueryClientProvider client={client}>
      <RouterContextProvider router={router}>{content}</RouterContextProvider>
    </QueryClientProvider>,
  );
}
async function until<T>(read: () => T | undefined | null | false) {
  for (let i = 0; i < 100; i++) {
    const found = read();
    if (found) return found;
    await Bun.sleep(10);
  }
  throw Error("Missing control in " + document.body.textContent?.slice(-400));
}
const dialog = () => document.querySelector<HTMLElement>('[role="dialog"]');
const button = (name: string, scope: ParentNode = document) =>
  Array.from(scope.querySelectorAll("button")).find((b) => b.textContent === name);
const press = async (name: string) => (await until(() => button(name, dialog() ?? document))).click();
const shows = (text: string) => until(() => document.body.textContent?.includes(text));
async function note() {
  const field = await until(() => dialog()?.querySelector("textarea"));
  Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, "value")!.set!.call(
    field,
    "Checked the report",
  );
  field.dispatchEvent(new Event("input", { bubbles: true }));
  await until(() => dialog()?.querySelector("button[type=submit]:not([disabled])"));
}
function decision(live = item, answer = item) {
  return mount(
    <Decisions
      c={live}
      reload={async () => {
        reads++;
        return { data: answer, error: null };
      }}
    />,
    casePath(item.id),
  );
}
async function mountFileCase(checksum: string | null) {
  const file = {
    id: "a6bd1",
    bucket_name: "media",
    project_id: "project",
    content_type: "text/plain",
    size: 37,
    visibility: "private",
    state: "clean",
    checksum_sha256: checksum,
    checksum_type: checksum === null ? "unknown" : "full",
    attached: checksum === null,
  } as const;
  const c = {
    ...item,
    file,
    opened_at: version,
    events: [],
    reports: [],
    category: "known_hash",
  } as const;
  const path = casePath(c.id);
  client.setQueryData([path], c);
  answers.push(Response.json({ data: [c], next_cursor: null }));
  await mount(<CasePage id={c.id} />, path);
  await shows("SHA-256");
  return c;
}

test("opening Accounts does not look up accounts or load invitations", async () => {
  await mount(<People own="admin" />, "/admin/people");
  await shows("Find an account");
  expect(requests).toHaveLength(0);
  expect(document.querySelector('a[href="/admin/people/invitations"]')?.textContent?.trim()).toBe(
    "Invitations",
  );
});

const person = {
  id: "kai",
  email: "kai@example.org",
  name: "Kai Brandt",
  instance_admin: false,
  created_at: version,
} as Schema["Account"];

async function fill(name: string, value: string) {
  const field = await until(() => document.querySelector<HTMLInputElement>('input[name="' + name + '"]'));
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(field, value);
  field.dispatchEvent(new Event("input", { bubbles: true }));
}

async function lookup(account: Schema["Account"]) {
  await mount(<People own="admin" />, "/admin/people");
  await fill("email", account.email);
  answers.push(Response.json({ data: [account] }));
  await press("Find account");
  await shows(account.name);
}

test.each([false, true])("a missing account clears the confirmation and result (admin %s)", async (admin) => {
  await lookup({ ...person, instance_admin: admin });
  await press(admin ? "Remove instance administrator" : "Make instance administrator");
  await until(dialog);
  answers.push(Response.json({ status: 404, code: "not_found" }, { status: 404 }));
  await press(admin ? "Remove administrator" : "Make instance administrator");
  await shows("This account no longer exists.");
  expect(dialog()).toBeNull();
  expect(document.body.textContent).not.toContain(person.name);
  expect(button("Sign out everywhere")).toBeUndefined();
});

test.each([false, true])("a disabled account can only lose administrator access (admin %s)", async (admin) => {
  await lookup({ ...person, disabled: true, instance_admin: admin });
  const action = button(admin ? "Remove instance administrator" : "Make instance administrator")!;
  expect(action.disabled).toBe(!admin);
  const reason = action.getAttribute("aria-describedby");
  if (admin) expect(reason).toBeNull();
  else {
    expect(reason).toBe(button("Create recovery link")!.getAttribute("aria-describedby"));
    expect(document.getElementById(reason!)?.textContent).toContain("This account is disabled");
  }
});

test("an unanswered invitation and its unreplayable retry never claim someone has the link", async () => {
  const row = {
    id: "pending",
    email: person.email,
    invited_by: "Mira Okafor",
    created_at: version,
    expires_at: new Date(Date.now() + 60000).toISOString(),
  };
  answers.push(Response.json({ defaults: { personal: {} }, organizations_per_account: 5 }));
  await mount(<InviteMember initial={row.email} pending={[row]} close={() => {}} done={() => {}} />);
  await shows("personal workspace");
  await press("Create invitation");
  await shows("Replace invitation");
  const hint = "the link they have stops working";
  expect(dialog()?.textContent).toContain(hint);
  answers.push(Response.json({ code: "internal_error" }, { status: 500 }));
  await press("Replace invitation");
  await shows("The request got no answer.");
  expect(dialog()?.textContent).not.toContain(hint);
  answers.push(Response.json({ code: "idempotency_secret_not_replayable" }, { status: 409 }));
  await press("Try again");
  await shows("Replace link");
  expect(dialog()?.textContent).not.toContain(hint);
});

test.each([
  [403, "self_instance_admin"],
  [409, "account_disabled"],
  [409, "last_instance_admin"],
] as const)("a %i %s refusal leaves only Close", async (status, code) => {
  const remove = code === "last_instance_admin";
  const account = { ...person, instance_admin: remove };
  const action = remove ? "Remove administrator" : "Make instance administrator";
  await mount(<Administrator account={account} close={() => {}} done={() => {}} />);
  await shows(action);
  expect(dialog()?.textContent?.includes("password alone")).toBe(!remove);
  answers.push(Response.json({ status, code, detail: "Refused by the server." }, { status }));
  await press(action);
  await shows("Nothing was changed.");
  if (remove) expect(dialog()?.textContent).toContain("Make another account an administrator first.");
  expect(dialog()?.textContent).toContain("Refused by the server.");
  expect(button(action, dialog()!)).toBeUndefined();
  expect(requests).toHaveLength(1);
  expect(requests[0].method).toBe("PUT");
  expect(new URL(requests[0].url).pathname).toBe("/api/v1/admin/accounts/kai/instance-admin");
  expect(await requests[0].json()).toEqual({ instance_admin: !remove });
});

test("making an administrator with two-step sign-in omits the password warning", async () => {
  const account = { ...person, two_step: true };
  const updated = { ...account, instance_admin: true };
  let result: Schema["Account"] | undefined;
  await mount(
    <Administrator
      account={account}
      close={() => {}}
      done={(next) => {
        result = next;
      }}
    />,
  );
  await shows("Make instance administrator");
  expect(dialog()?.textContent).not.toContain("password alone");
  answers.push(Response.json(updated));
  await press("Make instance administrator");
  await until(() => result);
  expect(result).toEqual(updated);
  expect(requests).toHaveLength(1);
});

test("a missing checksum is shown as a dash without a copy button", async () => {
  await mountFileCase(null);
  const field = Array.from(document.querySelectorAll("dt")).find((dt) => dt.textContent === "SHA-256");
  expect(field?.nextElementSibling?.textContent).toBe("–");
  expect(field?.nextElementSibling?.querySelectorAll("button").length).toBe(0);
});

test("a stored checksum can be copied", async () => {
  const checksum = "a".repeat(64);
  await mountFileCase(checksum);
  expect(document.body.textContent).toContain(checksum);
  expect(document.querySelector('button[aria-label="Copy SHA-256"]')).not.toBeNull();
});

test("attached cases explain the storage limit and offer only supported decisions", async () => {
  const c = await mountFileCase(null);
  expect(available(c)).toEqual(["dismiss", "quarantine"]);
  await shows(
    "This object is in attached storage. Parcel can quarantine it, but cannot delete it or keep its bytes.",
  );
  expect(document.body.textContent).not.toContain("Parcel keeps this version");
  expect(document.body.textContent).not.toContain("place a legal hold");
});

test("quarantine of an attached file makes no retention promise", async () => {
  const file = { ...item.file, attached: true, state: "clean" } as const;
  const attached = { ...item, file: file as Case["file"] };
  await decision(attached, attached);
  await press("Quarantine object");
  await shows("answer 404");
  expect(dialog()?.textContent).not.toContain("keeps the bytes");
});

test("managed cases keep retention actions with or without the new flag", () => {
  for (const file of [{ state: "clean" }, { state: "clean", attached: false }] as const)
    expect(available({ ...item, file: file as Case["file"] })).toEqual([
      "place_hold",
      "dismiss",
      "quarantine",
      "remove",
    ]);
  expect(available({ ...item, file: null, content: "not_found" })).toEqual(["dismiss"]);
});

test("dismissal uses the refreshed file state when the source changed after a finding", async () => {
  const live = { ...item, file: { state: "quarantined" } as Case["file"] };
  const changed = { ...live, updated_at: updated, content_changed: true };
  await decision(live, changed);
  await press("Dismiss case");
  await shows("The object changed at its source after the finding.");
  expect(dialog()?.textContent).toContain("public and signed links answer 503 until that scan finishes.");
  expect(dialog()?.textContent).not.toContain("work as before");
  await note();
  answers.push(Response.json({ ...changed, status: "dismissed", file: { state: "pending" } }));
  await press("Dismiss case");
  await shows("The object awaits a new scan.");
});

test("dismissal reports a changed object as unscanned when the policy skips its bucket", async () => {
  const changed = { ...item, file: { state: "flagged" } as Case["file"], content_changed: true };
  await decision(changed, changed);
  await press("Dismiss case");
  await note();
  answers.push(Response.json({ ...changed, status: "dismissed", file: { state: "unscanned" } }));
  await press("Dismiss case");
  await shows("The object is available again, not scanned.");
});

test("a changed object that was never blocked stays available", async () => {
  const changed = { ...item, file: { state: "clean" } as Case["file"], content_changed: true };
  await decision(changed, changed);
  await press("Dismiss case");
  await shows("It was not blocked and stays as it is. The case closes.");
  expect(dialog()?.textContent).not.toContain("new scan");
});

test("dismissal still explains release when a flagged file has no change marker", async () => {
  const flagged = { ...item, file: { state: "flagged" } as Case["file"] };
  await decision(flagged, flagged);
  await press("Dismiss case");
  await shows("its public and signed links work as before.");
});

test("a decision refreshes on open and sends the reviewed version even if the case changes again", async () => {
  await decision(item, { ...item, report_count: 2, updated_at: updated });
  await press("Dismiss case");
  await shows("1 new report.");
  expect(reads).toBe(1);
  expect(dialog()?.textContent).not.toContain("Not saved.");
  await note();
  await decision({ ...item, updated_at: "2026-12-27T19:00:00Z" });
  answers.push(Response.json({ ...item, status: "dismissed" }));
  await press("Dismiss case");
  await shows("Case dismissed");
  expect(requests).toHaveLength(1);
  expect(requests[0].headers.get("Idempotency-Key")).toBeTruthy();
  expect(await requests[0].json()).toMatchObject({
    action: "dismiss",
    expected_updated_at: updated,
    note: "Checked the report",
  });
});

test("a refusal locks the reviewed case until the administrator reviews the new version", async () => {
  await decision();
  await press("Dismiss case");
  await note();
  answers.push(
    Response.json(
      { code: "case_changed", current_case: { ...item, report_count: 3, updated_at: updated } },
      { status: 409 },
    ),
  );
  await press("Dismiss case");
  await shows("Review decision again");
  expect(button("Dismiss case", dialog()!)?.disabled).toBe(true);
  expect(dialog()?.textContent).toContain("2 new reports.");
  expect(client.getQueryData([casePath(item.id)])).toMatchObject({ updated_at: updated });
  expect(dialog()?.querySelector("textarea")?.value).toBe("Checked the report");
  await press("Review decision again");
  await until(() => !button("Review decision again"));
  expect(dialog()?.textContent).toContain("2 new reports.");
  answers.push(Response.json({ ...item, status: "dismissed" }));
  await press("Dismiss case");
  await shows("Case dismissed");
  expect(requests).toHaveLength(2);
  expect(requests[1].headers.get("Idempotency-Key")).not.toBe(requests[0].headers.get("Idempotency-Key"));
  expect(await requests[1].json()).toMatchObject({ expected_updated_at: updated });
});
test("a lost decision answer keeps the draft and replays the same request on demand", async () => {
  await decision();
  await press("Quarantine object");
  await note();
  answers.push(
    new Response("{"),
    Response.json({ ...item, status: "quarantined" }, { headers: { "Idempotency-Replayed": "true" } }),
  );
  await press("Quarantine object");
  await shows("Parcel got no answer. The decision may have been saved.");
  expect(requests).toHaveLength(1);
  await press("Quarantine object");
  await shows("Object quarantined");
  expect(requests[1].headers.get("Idempotency-Key")).toEqual(requests[0].headers.get("Idempotency-Key"));
  expect(await requests[1].json()).toEqual(await requests[0].json());
});
test("same-tick submissions from the decision form send only one action", async () => {
  await decision();
  await press("Dismiss case");
  await note();
  answers.push(
    Response.json({ ...item, status: "dismissed" }),
    Response.json({ ...item, status: "dismissed" }),
  );
  const form = dialog()!.querySelector("form")!;
  form.requestSubmit();
  form.requestSubmit();
  await shows("Case dismissed");
  expect(requests).toHaveLength(1);
});

test("a dismissal that becomes impossible keeps its note read-only and cannot be confirmed", async () => {
  await decision();
  await press("Dismiss case");
  await note();
  answers.push(
    Response.json(
      { code: "case_changed", current_case: { ...item, legal_hold: true, updated_at: updated } },
      { status: 409 },
    ),
  );
  await press("Dismiss case");
  await shows("Dismiss case no longer applies.");
  expect(dialog()?.querySelector("textarea")?.readOnly).toBe(true);
  expect(dialog()?.querySelector("button[type=submit]")).toBeNull();
  expect(button("Review decision again")).toBeUndefined();
});

test("a lift retries the same key and exact suspension time, then stops on a new suspension", async () => {
  const suspension = {
    organization_name: "North Studios",
    organization_slug: "north",
    organization_id: "north-id",
    created_at: version,
    case_id: item.id,
    disabled_accounts: [],
    reason: "Review distribution",
  };
  answers.push(
    Response.json({ data: [suspension] }),
    new Response("{"),
    Response.json(
      { code: "suspension_changed", current_suspension: { ...suspension, created_at: updated } },
      { status: 409 },
    ),
  );
  await mount(<Suspensions />, moderation + "/suspensions");
  await press("Lift suspension");
  await shows("Members can open");
  await press("Lift suspension");
  await shows("Parcel got no answer. The suspension may have been lifted.");
  await press("Lift suspension");
  await shows("Not lifted.");
  const writes = requests.filter((r) => r.method === "DELETE");
  expect(writes).toHaveLength(2);
  expect(new URL(writes[0].url).searchParams.get("expected_created_at")).toBe(version);
  expect(writes[0].headers.get("Idempotency-Key")).toBeTruthy();
  expect(writes[1].headers.get("Idempotency-Key")).toBe(writes[0].headers.get("Idempotency-Key"));
  expect(button("Lift suspension", dialog()!)).toBeUndefined();
});

const policy = {
  updated_at: version,
  retention_days: 30,
  public_exposure: "allowed",
  allowed_content_types: [],
  blocked_content_types: [],
  max_object_bytes: null,
  attestation_permitted: true,
  exposure: { public_links: true, signed_links: true, reasons: [] },
} as Saved;
const noChange = { before: "open", after: "open" };
const effect = {
  policy,
  public_buckets: noChange,
  signed_links: noChange,
  previews: noChange,
  attestation: { before: "none", after: "none" },
};
async function lostSave() {
  answers.push(Response.json(effect), Response.json(effect), new Response("{"));
  await mount(<Policy saved={policy} />, moderation + "/policy");
  const days = await until(() => document.querySelector<HTMLInputElement>('input[value="30"]'));
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(days, "90");
  days.dispatchEvent(new Event("input", { bubbles: true }));
  await press("Review changes");
  await press("Save policy");
  await shows("Parcel got no answer. The change may have been saved.");
  expect(requests.map((r) => r.method)).toEqual(["POST", "POST", "PATCH"]);
}
const saved = { ...policy, retention_days: 90, updated_at: updated };
test("Save policy replays a lost PATCH before any further dry run", async () => {
  await lostSave();
  answers.push(Response.json(saved, { headers: { "Idempotency-Replayed": "true" } }));
  await press("Save policy");
  await shows("Policy saved");
  expect(requests.map((r) => r.method)).toEqual(["POST", "POST", "PATCH", "PATCH"]);
  const key = requests[2].headers.get("Idempotency-Key");
  expect(key).toBeTruthy();
  expect(requests[3].headers.get("Idempotency-Key")).toBe(key);
  for (const r of requests)
    expect(await r.json()).toEqual({ expected_updated_at: version, retention_days: 90 });
});
test("Reload policy reconciles a saved draft without issuing another write", async () => {
  await lostSave();
  answers.push(Response.json(saved));
  await press("Reload policy");
  await shows("Nothing is left to save.");
  expect(dialog()?.textContent).toContain("The same as your change.");
  expect(dialog()?.textContent).not.toContain("Not saved.");
  expect(button("Save policy")).toBeUndefined();
  expect(requests.map((r) => r.method)).toEqual(["POST", "POST", "PATCH", "GET"]);
});

const annual = { retention_days: 365, deletion_starts_at: null, replaced_days: null };
const reduction = { retention_days: 30, deletion_starts_at: "2027-01-07T00:03:00Z", replaced_days: 365 };

test("audit retention accepts only changed whole days in range and requires confirmation", async () => {
  answers.push(Response.json(annual));
  await mount(<Retention />, retention);
  const review = await until(() => button("Review change"));
  expect(review.disabled).toBe(true);
  for (const value of ["", "29", "3651", "90.5", "1e2"]) {
    const input = document.querySelector<HTMLInputElement>('input[name="retention_days"]')!;
    input.focus();
    await fill("retention_days", value);
    await until(() => !document.body.textContent?.includes("Enter a whole number"));
    input.blur();
    await shows("Enter a whole number from 30 to 3,650.");
    expect(review.disabled).toBe(true);
  }
  await fill("retention_days", "30");
  await until(() => !review.disabled);
  await press("Review change");
  await shows("Events older than 30 days will be deleted on");
  await press("Cancel");
  await until(() => !dialog());
  expect(requests.map((r) => r.method)).toEqual(["GET"]);
  await fill("retention_days", "3650");
  await press("Review change");
  await shows("The longer limit applies immediately.");
  answers.push(Response.json({ ...annual, retention_days: 3650 }));
  await press("Save limit");
  await shows("This log now keeps events for 3,650 days.");
  expect(await requests[1].json()).toEqual({ retention_days: 3650 });
  expect(requests[1].method).toBe("PUT");
});

test("an intermediate limit keeps the server date until a save cancels deletion", async () => {
  const log = createLog();
  answers.push(
    Response.json({ ...annual, data: [], next_cursor: "more" }),
    Response.json({ ...reduction, data: [], next_cursor: null }),
  );
  await log.read("first");
  await log.read("older");
  expect(client.getQueryData([settings])).toEqual(reduction);
  answers.push(Response.json(reduction));
  await mount(<Retention />, retention);
  await shows("Events older than 30 days will be deleted on 7\u00a0Jan\u00a02027, 00:03\u00a0UTC.");
  await fill("retention_days", "90");
  await until(() => !button("Review change")?.disabled);
  await press("Review change");
  await shows("The date does not change. To cancel the deletion, set 365 days or more.");
  answers.push(Response.json({ ...reduction, retention_days: 90 }));
  await press("Save limit");
  await shows("The limit is now 90 days. The date did not change.");
  await press("Restore 365 days");
  await shows("This cancels the deletion scheduled for 7\u00a0Jan\u00a02027. No event is deleted.");
  answers.push(Response.json(annual));
  await press("Save limit");
  await shows("Scheduled deletion cancelled.");
  expect(document.body.textContent).not.toContain("7\u00a0Jan\u00a02027");
  expect(requests.map((r) => r.method)).toEqual(["GET", "GET", "GET", "PUT", "PUT"]);
});

test.each([true, false])("an unanswered limit change reads the setting once (saved %s)", async (saved) => {
  answers.push(
    Response.json(annual),
    new Response(null, { status: 500 }),
    Response.json(saved ? reduction : annual),
  );
  await mount(<Retention />, retention);
  await fill("retention_days", "30");
  await until(() => !button("Review change")?.disabled);
  await press("Review change");
  await press("Save limit");
  if (saved) {
    await shows("To cancel the deletion, set 365 days or more.");
    await until(() => !dialog());
  } else {
    await shows("Parcel got no answer. The limit is still 365 days.");
    expect(button("Save limit")?.disabled).toBe(false);
  }
  expect(requests.map((r) => r.method)).toEqual(["GET", "PUT", "GET"]);
  expect(requests.every((r) => r.url.endsWith(settings))).toBe(true);
});

test("focus checks /me in admin and a changed identity clears the session", async () => {
  client.setQueryData(["/me"], { ...me, user: { id: "admin", instance_admin: false } });
  answers.push(Response.json({ ...me, user: { id: "second", instance_admin: false } }));
  await mount(<App />);
  await shows("Permission required");
  expect(requests).toHaveLength(0);
  window.dispatchEvent(new Event("focus"));
  await until(() => requests.length);
  expect(new URL(requests[0].url).pathname).toBe("/api/v1/me");
  await until(() => !client.getQueryData(["/me"]));
});

test("the 30-second deadline ends pending replays even when a retry hangs", async () => {
  const timer = new AbortController();
  const timeout = spyOn(AbortSignal, "timeout").mockReturnValue(timer.signal);
  try {
    await decision();
    await press("Dismiss case");
    await note();
    Object.assign(globalThis, {
      fetch: async (request: Request, init: RequestInit) => {
        requests.push(request);
        if (requests.length === 1) return Response.json({ code: "idempotency_in_progress" }, { status: 409 });
        return new Promise((_, reject) =>
          init.signal!.addEventListener("abort", () => reject(init.signal!.reason)),
        );
      },
    });
    await press("Dismiss case");
    await until(() => requests.length === 2);
    expect(timeout.mock.calls[0][0]).toBeGreaterThan(29_000);
    expect(timeout.mock.calls[0][0]).toBeLessThanOrEqual(30_000);
    await until(() => button("Dismiss case", dialog()!)?.querySelector('[aria-label="Working"]'));
    timer.abort();
    await shows("Parcel got no answer. The decision may have been saved.");
    expect(button("Dismiss case", dialog()!)?.disabled).toBe(false);
    expect(requests).toHaveLength(2);
    expect(requests[1].headers.get("Idempotency-Key")).toBe(requests[0].headers.get("Idempotency-Key"));
  } finally {
    timeout.mockRestore();
  }
});
