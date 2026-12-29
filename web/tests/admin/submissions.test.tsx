import { afterEach, beforeEach, expect, test } from "bun:test";
import { QueryClientProvider } from "@tanstack/react-query";
import { renderToStaticMarkup } from "react-dom/server";
import { client, submission, useSingleMutation, useSubmission, type Schema } from "../../src/api/client";
import { submitDecision } from "../../src/admin/cases/decisions";
import { runReview as reviewWithKey, type Snapshot } from "../../src/admin/policy/review";
import type { DryRun, Policy } from "../../src/admin/policy/model";
import { titleName, visibleName } from "../../../packages/ui/src/format";

const runReview = reviewWithKey.bind(null, submission<Schema["UpdateModerationPolicyRequest"]>());
const original = fetch;
const requests: { method: string; body: unknown; key: string | null }[] = [];
const answers: Response[] = [];
const updated_at = "2026-12-27T17:02:08.552189Z";
const saved = { updated_at, public_exposure: "allowed", retention_days: 30 } as Policy;
const draft = { ...saved, public_exposure: "disabled" } as Policy;
const change = { before: "open", after: "closed" };
const effect = {
  policy: draft,
  public_buckets: { ...change, buckets: 2, organizations: 1, files_opening: 0, files_closing: 3 },
  signed_links: change,
  previews: { before: "open", after: "open" },
  attestation: { before: "none", after: "none" },
} as DryRun;
beforeEach(async () => {
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => ({ user: { id: "admin" } }) });
  Object.assign(globalThis, {
    fetch: async (input: Request) => {
      requests.push({
        method: input.method,
        body: await input.json(),
        key: input.headers.get("Idempotency-Key"),
      });
      return answers.shift()!;
    },
  });
});
afterEach(() => {
  Object.assign(globalThis, { fetch: original });
  client.clear();
  requests.length = 0;
  answers.length = 0;
});

const decision = {
  expected_updated_at: updated_at,
  note: "Keep this note",
  action: "quarantine",
  disable_accounts: false,
} as const;
function Form({
  completed,
  onSuccess,
}: {
  completed: PromiseWithResolvers<Schema["ModerationCaseDetail"]>;
  onSuccess?: () => void;
}) {
  const submit = useSubmission<Schema["ModerationActionRequest"]>();
  const job = useSingleMutation({
    mutationFn: () => submitDecision("case-1", submit(decision)),
    onSuccess: (data) => {
      onSuccess?.();
      completed.resolve(data);
    },
    onError: completed.reject,
  });
  job.mutate();
  job.mutate();
  return null;
}
function decideTwice(onSuccess?: () => void) {
  const completed = Promise.withResolvers<Schema["ModerationCaseDetail"]>();
  renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <Form completed={completed} onSuccess={onSuccess} />
    </QueryClientProvider>,
  );
  return completed.promise;
}
test("two same-tick decision submits send one versioned request and settle once", async () => {
  answers.push(Response.json({ status: "quarantined" }));
  expect((await decideTwice()).status).toBe("quarantined");
  expect(requests).toHaveLength(1);
  expect(requests[0].body).toEqual(decision);
  expect(requests[0].key).toBeTruthy();
});
test("a pending decision replays the same key and settles as one success", async () => {
  answers.push(
    Response.json({ code: "idempotency_in_progress" }, { status: 409 }),
    Response.json({ status: "quarantined" }, { headers: { "Idempotency-Replayed": "true" } }),
  );
  let successes = 0;
  expect((await decideTwice(() => successes++)).status).toBe("quarantined");
  expect(successes).toBe(1);
  expect(requests).toHaveLength(2);
  expect(requests[0].key).toBeTruthy();
  expect(requests[1]).toEqual(requests[0]);
});
test("a changed account stops the decision before the write", async () => {
  await client.fetchQuery({
    queryKey: ["/me"],
    staleTime: 0,
    queryFn: async () => ({ user: { id: "other" } }),
  });
  client.setQueryData(["/me"], { user: { id: "admin" } });
  await expect(decideTwice()).rejects.toThrow("account changed");
  expect(requests).toHaveLength(0);
});
test("a stale decision exposes the new case and never resubmits", async () => {
  answers.push(Response.json({ code: "case_changed", current_case: { legal_hold: true } }, { status: 409 }));
  await expect(decideTwice()).rejects.toMatchObject({
    problem: { code: "case_changed", current_case: { legal_hold: true } },
  });
  expect(requests).toHaveLength(1);
});
test("an unreadable decision reply is never followed by an automatic retry", async () => {
  answers.push(new Response("{", { status: 200, headers: { "content-type": "application/json" } }));
  await expect(decideTwice()).rejects.toBeInstanceOf(Error);
  expect(requests).toHaveLength(1);
});
test("save checks twice, allows new counts and patches only the reviewed version and fields", async () => {
  answers.push(
    Response.json(effect),
    Response.json({ ...effect, public_buckets: { ...effect.public_buckets, files_closing: 4 } }),
    Response.json(draft),
  );
  const opened = (await runReview(saved, draft, "review")) as Snapshot;
  expect(await runReview(saved, draft, "save", opened)).toEqual(draft);
  expect(requests.map((r) => r.method)).toEqual(["POST", "POST", "PATCH"]);
  for (const { body } of requests)
    expect(body).toEqual({ expected_updated_at: updated_at, public_exposure: "disabled" });
  expect(requests.at(-1)?.key).toBeTruthy();
});
test("a second policy check after a stale dry run keeps only unrelated edits", async () => {
  const current = { ...saved, updated_at: "2026-12-27T17:04:10.778391Z", retention_days: 45 };
  answers.push(
    Response.json({ code: "policy_changed", current_policy: current }, { status: 409 }),
    Response.json({ ...effect, policy: current }),
  );
  const next = (await runReview(saved, { ...draft, retention_days: 60 }, "review")) as Snapshot;
  expect(next.current).toEqual(current);
  expect(requests.map((r) => r.method)).toEqual(["POST", "POST"]);
  expect(requests[1].body).toEqual({ expected_updated_at: current.updated_at, public_exposure: "disabled" });
});
test("policy retries reuse the key only for the same version and change", async () => {
  const newer = { ...saved, updated_at: "2026-12-27T17:04:10.778391Z" };
  answers.push(Response.json({}, { status: 503 }), Response.json(draft), Response.json(draft));
  await expect(runReview(saved, draft, "unchecked")).rejects.toThrow();
  await runReview(saved, draft, "unchecked");
  await runReview(newer, { ...draft, updated_at: newer.updated_at }, "unchecked");
  expect(requests[1].key).toBeTruthy();
  expect(requests[1].key).toEqual(requests[0].key);
  expect(requests[2].key).not.toEqual(requests[1].key);
});
test("a changed sharing state stops the save and replaces the review", async () => {
  answers.push(Response.json({ ...effect, signed_links: { before: "closed", after: "closed" } }));
  const next = (await runReview(saved, draft, "save", {
    current: saved,
    withdraw: false,
    effect,
  })) as Snapshot;
  expect(next.warning).toStartWith("Not saved.");
  expect(requests.map((r) => r.method)).toEqual(["POST"]);
});
test("a concurrent save rebuilds the review without conflicting edits", async () => {
  const current = { ...saved, updated_at: "2026-12-27T17:04:10Z", public_exposure: "requires_hash_scanner" };
  answers.push(
    Response.json(effect),
    Response.json({ code: "policy_changed", current_policy: current }, { status: 409 }),
    Response.json({ ...effect, policy: current }),
  );
  const next = (await runReview(saved, { ...draft, retention_days: 15 }, "save", {
    current: saved,
    withdraw: false,
    effect,
  })) as Snapshot;
  expect(next.warning).toStartWith("Not saved.");
  expect(requests[2].body).toEqual({ expected_updated_at: current.updated_at, retention_days: 15 });
});
test("a check failure requires an explicit versioned save, a rate limit never offers one", async () => {
  answers.push(
    Response.json({}, { status: 500 }),
    Response.json(draft),
    Response.json({ code: "rate_limited" }, { status: 429, headers: { "Retry-After": "8" } }),
  );
  const failed = (await runReview(saved, draft, "review")) as Snapshot;
  expect(failed.failed).toBeInstanceOf(Error);
  await runReview(saved, draft, "unchecked", failed);
  expect(requests[1].body).toEqual({ expected_updated_at: updated_at, public_exposure: "disabled" });
  await expect(runReview(saved, draft, "review")).rejects.toThrow("8 seconds");
  expect(requests.map((r) => r.method)).toEqual(["POST", "PATCH", "POST"]);
});
test("invisible formatting is marked by code point except within emoji", () => {
  expect(visibleName("a\u200bb\u202e\u{E0001}\u200d\ufe0f")).toBe(
    "a[U+200B]b[U+202E][U+E0001][U+200D][U+FE0F]",
  );
  expect(visibleName("👩🏽‍💻 ❤️")).toBe("👩🏽‍💻 ❤️");
});
test("dialog titles keep both ends of a long key within 48 characters", () => {
  const start = "x".repeat(22) + "🚀";
  const end = "y".repeat(20) + ".zip";
  expect(titleName(start + "/" + end)).toBe(start + "/" + end);
  expect(titleName(start + "/builds/" + end)).toBe(start + "…" + end);
});
