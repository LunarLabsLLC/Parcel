import { afterEach, beforeEach, expect, test } from "bun:test";
import { onlineManager } from "@tanstack/react-query";
import { dropped } from "../../src/transfers/drop";
import { createQueue } from "../../src/transfers/queue";
import { abort, MiB, upload, type Job } from "../../src/transfers/upload";

const original = { fetch, XMLHttpRequest: globalThis.XMLHttpRequest };
const file = new File(["catalog"], "index.txt");
const checksum = new Bun.CryptoHasher("sha256").update("catalog").digest("hex");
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
  stored = false;
  responseCode = 404;
  headers = new Headers();
  Object.assign(globalThis, {
    fetch: async (input: string | Request) => {
      const path = typeof input === "string" ? input : input.url;
      if (path.endsWith("/auth/config")) return Response.json({});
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
        this.onerror();
        this.onloadend();
      }
    },
  });
});
afterEach(() => {
  Object.assign(globalThis, original);
});

test("a browser send failure with a reachable API leaves the job failed and the app online", async () => {
  const queue = createQueue();
  queue.push([job]);
  const failed = new Promise<void>((resolve) => {
    queue.subscribe(() => {
      if (job.state === "Failed") resolve();
    });
  });
  queue.start();
  await failed;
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
