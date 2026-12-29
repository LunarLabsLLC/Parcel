import { afterEach, beforeEach, expect, spyOn, test } from "bun:test";
import { onlineManager } from "@tanstack/react-query";
import { quickUpload } from "../../src/sharing/quick/upload";
import { dropped } from "../../src/transfers/drop";
import { createQueue } from "../../src/transfers/queue";
import { abort, MiB, upload, type Job } from "../../src/transfers/upload";

const original = { fetch, XMLHttpRequest: globalThis.XMLHttpRequest };
const file = new File(["catalog"], "index.txt");
const checksum = new Bun.CryptoHasher("sha256").update("catalog").digest("hex");
const part = { number: 1, size: file.size, checksum_sha256: checksum };
const busy = { status: 409, code: "part_in_progress", title: "A part is still being stored." };
const target = {
  base: "/orgs/org/projects/p/buckets/catalog",
  buckets: "/orgs/org/projects/p/buckets",
  path: { org: "org", project: "p", bucket: "catalog" },
  bucket: "catalog",
  prefix: "",
  maxBody: 16 * MiB,
};
const signal = new AbortController().signal;
let job: Job;
let sends = 0;
let busyParts: number;
let busyCompletions: number;
let completions: Request[];
let stored = false;
let responseCode = 404;
let headers: Headers;
beforeEach(() => {
  job = {
    ...target,
    file,
    key: file.name,
    id: "transfer1",
    replace: false,
    parts: [],
    state: "Queued",
    loaded: 0,
    rate: 0,
  };
  sends = 0;
  busyParts = busyCompletions = 0;
  completions = [];
  stored = false;
  responseCode = 404;
  headers = new Headers();
  Object.assign(globalThis, {
    fetch: async (input: string | Request) => {
      const path = typeof input === "string" ? input : input.url;
      if (path.endsWith("/auth/config")) return Response.json({});
      if (typeof input !== "string" && path.endsWith("/complete")) {
        completions.push(input);
        if (completions.length <= busyCompletions) return Response.json(busy, { status: 409 });
        return Response.json({ key: job.key });
      }
      if (stored && path.includes("/objects/metadata"))
        return Response.json({ checksum_sha256: checksum, checksum_type: "full", size: file.size });
      return Response.json({ title: "Unavailable" }, { status: responseCode });
    },
    XMLHttpRequest: class {
      upload = {};
      open() {}
      setRequestHeader = headers.set.bind(headers);
      send() {
        sends++;
        if (job.upload) {
          this.status = sends <= busyParts ? 409 : 200;
          this.response = this.status === 409 ? busy : part;
          this.onload();
        } else this.onerror();
        this.onloadend();
      }
    },
  });
});
afterEach(() => {
  Object.assign(globalThis, original);
});

function run(queue: ReturnType<typeof createQueue>) {
  return new Promise<void>((resolve) => {
    const unsubscribe = queue.subscribe(() => {
      if (job.state !== "Done" && job.state !== "Failed") return;
      unsubscribe();
      resolve();
    });
    queue.start();
  });
}

test("a browser send failure with a reachable API leaves the job failed and the app online", async () => {
  const queue = createQueue();
  queue.push([job]);
  await run(queue);
  expect(job.state).toBe("Failed");
  expect(job.error).toContain("Choose it again");
  expect(onlineManager.isOnline()).toBe(true);
  queue.start();
  expect(sends).toBe(1);
});
test("a dropped directory keeps nested paths across directory batches", async () => {
  const leaf = { isFile: true, name: file.name, file: (accept) => accept(file) };
  const dir = (name, batches) => ({
    name,
    createReader: () => ({ readEntries: (accept) => accept(batches.shift()) }),
  });
  const root = dir("data", [[leaf], [dir("images", [[leaf], []])], []]);
  const result = await dropped({ items: [{ kind: "file", webkitGetAsEntry: () => root }] } as DataTransfer);
  expect(result.map((r) => r.path)).toEqual(["data/index.txt", "data/images/index.txt"]);
});
test("abort accepts a missing upload and keeps other failures actionable", async () => {
  job.upload = "lost";
  responseCode = 409;
  await expect(abort(job)).rejects.toThrow("Unavailable");
  expect(job.upload).toBe("lost");
  responseCode = 404;
  await abort(job);
  expect(job.upload).toBeUndefined();
});
test("concurrent resumes enqueue a single job for an upload ID", async () => {
  const queue = createQueue();
  const detail = { upload: { id: "pending", key: job.key }, parts: [] };
  const results = await Promise.allSettled([
    queue.resume(target, detail, file),
    queue.resume(target, detail, file),
  ]);
  expect(results.map((r) => r.status).sort()).toEqual(["fulfilled", "rejected"]);
  expect(queue.active()).toBe(1);
  await expect(queue.resume(target, detail, file)).rejects.toThrow("already in Transfers");
});
test("a lost reply is reconciled by size and SHA-256 before any retry", async () => {
  await expect(upload(job, signal, () => {})).rejects.toThrow("Choose it again");
  expect(headers.get("X-Checksum-Sha256")).toBe(checksum);
  stored = true;
  await upload(job, signal, () => {});
  expect(sends).toBe(1);
});
test("a matching object after a lost reply completes immediately", async () => {
  stored = true;
  await upload(job, signal, () => {});
  expect(sends).toBe(1);
});

test("busy parts and completion retry independently without repeating a stored part", async () => {
  job.upload = "pending";
  busyParts = busyCompletions = 1;
  await upload(job, signal, () => {});
  expect(sends).toBe(2);
  expect(job.parts).toEqual([part]);
  expect(completions).toHaveLength(2);
  for (const request of completions) {
    expect(request.headers.get("If-None-Match")).toBe("*");
    expect(await request.json()).toEqual({ parts: [{ number: 1, checksum_sha256: checksum }] });
  }
});

test.each(["part", "completion"])("a busy %s leaves Retry available after backoff", async (step) => {
  job.upload = "pending";
  job.quick = { batch: Symbol(), locked: false, options: { visibility: "members" }, root: "" };
  if (step === "part") busyParts = 4;
  else busyCompletions = 4;
  const timeout = spyOn(AbortSignal, "timeout").mockImplementation(() => {
    const timer = new AbortController();
    queueMicrotask(() => timer.abort());
    return timer.signal;
  });
  const queue = createQueue();
  queue.push([job]);
  try {
    await run(queue);
    expect(timeout.mock.calls).toEqual([[250], [500], [1000]]);
  } finally {
    timeout.mockRestore();
  }
  expect(job).toMatchObject({ state: "Failed", error: busy.title, upload: "pending" });
  expect(job.refused).toBeFalsy();
  expect(job.collision).toBeFalsy();
  expect(sends).toBe(step === "part" ? 4 : 1);
  expect(completions).toHaveLength(step === "part" ? 0 : 4);
  job.state = "Queued";
  await run(queue);
  expect(job.state).toBe("Done");
  expect(sends).toBe(step === "part" ? 5 : 1);
});

test("an explicit replacement stops on other completion conflicts", async () => {
  job.upload = "pending";
  job.replace = true;
  job.parts = [part];
  Object.assign(globalThis, {
    fetch: async (request: Request) => {
      completions.push(request);
      return Response.json({ title: "Read only", code: "bucket_read_only" }, { status: 409 });
    },
  });
  await expect(upload(job, signal, () => {})).rejects.toThrow("Read only");
  expect(completions).toHaveLength(1);
  expect(completions[0].headers.has("If-None-Match")).toBe(false);
});

test("cancelling a missing upload removes the last active job", async () => {
  job.state = "Failed";
  job.upload = "gone";
  const queue = createQueue();
  queue.push([job]);
  await queue.cancel(job);
  expect(queue.active()).toBe(0);
  expect(queue.uploadIds()).toBe("");
  expect(job.state).toBe("Cancelled");
});

test("a retry after a failed cancel asks for the same password", async () => {
  const links: unknown[] = [];
  Object.assign(globalThis, {
    fetch: async (request: Request) => {
      if (request.method === "DELETE") return Response.json({ title: "Unavailable" }, { status: 503 });
      if (request.url.includes("/objects/metadata"))
        return Response.json({ title: "Gone", status: 404 }, { status: 404 });
      if (request.url.endsWith("/shares") && request.method === "POST") {
        links.push(await request.json());
        return Response.json({ id: "link" }, { status: 201 });
      }
      return Response.json({ key: job.key });
    },
  });
  const quick = () => ({
    batch: Symbol(),
    locked: true,
    options: { visibility: "password" as const, expires_in_seconds: 3600 },
    password: "correct horse",
    root: "",
  });
  Object.assign(job, {
    upload: "pending",
    partBytes: 8 * MiB,
    parts: [part],
    quick: quick(),
  });
  const queue = createQueue();
  queue.push([job]);
  await queue.cancel(job);
  expect(job).toMatchObject({ state: "Failed", upload: "pending", quick: { password: "correct horse" } });

  job.state = "Queued";
  await run(queue);
  expect(job.state).toBe("Done");
  expect(links).toMatchObject([{ visibility: "password", password: "correct horse" }]);
  expect(job.quick!.password).toBeUndefined();

  Object.assign(job, { state: "Failed", upload: "pending", quick: quick() });
  Object.assign(globalThis, { fetch: async () => new Response(null, { status: 204 }) });
  await queue.cancel(job);
  expect(job.state).toBe("Cancelled");
  expect(job.quick!.password).toBeUndefined();
});

test("a link without its password is never asked for as a public one", async () => {
  const links: { visibility: string }[] = [];
  Object.assign(globalThis, {
    fetch: async (request: Request) => {
      if (request.url.includes("/objects/metadata"))
        return Response.json({ title: "Gone", status: 404 }, { status: 404 });
      if (request.url.endsWith("/shares")) {
        links.push(await request.json());
        return Response.json({ title: "A password is needed." }, { status: 422 });
      }
      return Response.json({ key: job.key });
    },
  });
  Object.assign(job, {
    upload: "pending",
    partBytes: 8 * MiB,
    parts: [part],
    quick: { batch: Symbol(), locked: true, options: { visibility: "password" }, root: "" },
  });
  await quickUpload(job, signal, () => {}, [job]);
  expect(links[0].visibility).toBe("password");
  expect(job).toMatchObject({ linkFailed: true });
  expect(job.link).toBeUndefined();
});

test("a quarantined key cannot be replaced by a new transfer", async () => {
  Object.assign(globalThis, { fetch: async () => Response.json({ moderation_state: "quarantined" }) });
  const queue = createQueue();
  const { batch, keys } = await queue.check(target, [{ file, path: file.name }]);
  expect(keys.size).toBe(0);
  queue.push(batch);
  queue.start();
  expect(batch[0]).toMatchObject({
    state: "Failed",
    error: "A quarantined object cannot be replaced.",
    refused: true,
  });
  expect(queue.active()).toBe(0);
  expect(sends).toBe(0);
});

test("suspension stops only transfers in the affected organization", () => {
  const queue = createQueue();
  const controller = new AbortController();
  job.controller = controller;
  job.state = "Uploading";
  const other = {
    ...job,
    id: "other",
    path: { ...job.path, org: "other" },
    controller: new AbortController(),
  };
  queue.push([job, other]);
  queue.suspend([{ organization: { id: job.path.org, suspended: true } }]);
  expect(controller.signal.aborted).toBe(true);
  expect(job).toMatchObject({ state: "Failed", refused: true, error: "Organization suspended" });
  expect(other.controller.signal.aborted).toBe(false);
  expect(queue.active()).toBe(1);
});
