import { onlineManager } from "@tanstack/react-query";
import { ApiError, idempotencyKey, refresh, type Membership, type Schema } from "../api/client";
import type { Source } from "./drop";
import { abort, ensureAvailable, existing, upload, verify, type Destination, type Job } from "./upload";

export const finished = (j: Job) => j.state === "Done" || j.state === "Cancelled";

const storageCodes = ["quota_exceeded", "project_quota_exceeded", "organization_quota_exceeded"];
function refusal(j: Destination, problem: Schema["Problem"]) {
  const { code = "", detail } = problem;
  const name = code.startsWith("project_")
    ? j.project
    : code.startsWith("organization_")
      ? j.organization
      : j.bucket;
  if (code === "upload_ended" && j.organization)
    return (
      "An owner or an admin of " + j.organization + " ended this upload. Ask them before you send it again."
    );
  if (code === "upload_ended_by_operator")
    return "The operator of " + location.host + " ended this upload. Ask them before you send it again.";
  if (code === "upload_timeout")
    return "Too little data arrived, so Parcel ended this upload. Check the connection and try again.";
  if (code === "storage_full") return "The storage of this instance is full.";
  if (name) {
    if (storageCodes.includes(code)) return "This upload does not fit in the storage quota of " + name + ".";
    if (
      [
        "object_quota_exceeded",
        "project_object_quota_exceeded",
        "organization_object_quota_exceeded",
      ].includes(code)
    )
      return name + " has reached its object quota.";
  }
  return detail || problem.title;
}
function refuse(j: Job, reason: string) {
  j.state = "Failed";
  j.refused = true;
  j.error = reason;
}

export function create(dest: Destination, { file, path }: Source): Job {
  return {
    ...dest,
    file,
    id: idempotencyKey(),
    key: dest.prefix + path,
    replace: false,
    state: "Queued",
    loaded: 0,
    rate: 0,
    parts: [],
  };
}

export function createQueue() {
  const listeners = new Set<() => void>();
  const dirty = new Set<string>();
  let jobs: Job[] = [];
  let scope = new AbortController();
  let lastProgress = 0;
  let lastRefresh = 0;

  function publish(next = [...jobs]) {
    jobs = next;
    for (const notify of listeners) notify();
  }
  function progress() {
    const now = performance.now();
    if (now - lastProgress < 250) return;
    lastProgress = now;
    publish();
  }
  function flush() {
    if (!dirty.size) return;
    if (jobs.some((j) => j.controller || j.state === "Queued") && Date.now() - lastRefresh < 2000) return;
    lastRefresh = Date.now();
    void refresh(...dirty);
    dirty.clear();
  }
  async function run(j: Job, session: AbortSignal) {
    const controller = new AbortController();
    j.controller = controller;
    j.state = "Uploading";
    j.error = undefined;
    j.storageQuota = false;
    try {
      if (j.quick) {
        const { quickUpload } = await import("../sharing/quick/upload");
        await quickUpload(j, controller.signal, progress, jobs);
        j.quick.password = undefined;
      } else await upload(j, controller.signal, progress);
      j.state = "Done";
      j.loaded = j.file.size;
    } catch (error) {
      if (session.aborted || controller.signal.aborted) return;
      const code = error instanceof ApiError ? error.problem.code : undefined;
      if (j.refused) return;
      if (code === "content_type_not_allowed") refuse(j, "This instance does not accept this type of file.");
      else if (code === "object_too_large")
        refuse(j, "Too large for this instance. " + (error as Error).message);
      else if (code === "object_quarantined") refuse(j, "A quarantined object cannot be replaced.");
      else if (code === "organization_suspended") refuse(j, "Organization suspended");
      else if (
        error instanceof ApiError &&
        (error.problem.status === 507 ||
          ["upload_ended", "upload_ended_by_operator", "upload_timeout", "too_many_uploads"].includes(
            code ?? "",
          ))
      ) {
        j.state = "Failed";
        j.storageQuota = storageCodes.includes(code ?? "");
        j.error =
          refusal(j, error.problem) +
          (j.parts.length ? " The parts that were sent still count. Cancel the upload to free them." : "");
      } else {
        j.state = onlineManager.isOnline() ? "Failed" : "Waiting";
        j.error = (error as Error).message;
      }
    } finally {
      j.controller = undefined;
      if (!session.aborted) {
        dirty.add(j.buckets);
        dirty.add("/me");
        dirty.add("/orgs/" + j.path.org + "/usage");
        dirty.add(j.buckets.replace(/\/buckets$/, "/usage"));
        if (j.replace) dirty.add(j.buckets.replace(/\/buckets$/, "/shares"));
        flush();
        publish();
      }
    }
  }
  function start() {
    let slots = 3 - jobs.filter((j) => j.controller).length;
    for (const j of jobs) {
      if (slots <= 0) break;
      if (j.controller || !["Queued", "Waiting"].includes(j.state)) continue;
      slots--;
      void run(j, scope.signal);
    }
  }
  async function resume(dest: Destination, detail: Schema["MultipartUploadDetail"], file: File) {
    const { id, key } = detail.upload;
    ensureAvailable(jobs, id);
    if (!crypto.subtle) throw new Error("Use HTTPS to verify existing parts.");
    const { signal } = scope;
    const partBytes = await verify(file, detail.parts, dest.maxBody);
    if (await existing(dest, key, signal))
      throw new Error("An object with this key exists. Start a new upload to replace it.");
    signal.throwIfAborted();
    ensureAvailable(jobs, id);
    publish([
      ...jobs,
      {
        ...create(dest, { file, path: key }),
        key,
        upload: id,
        partBytes,
        parts: [...detail.parts],
        loaded: detail.parts.reduce((n, p) => n + p.size, 0),
      },
    ]);
  }
  async function check(dest: Destination, files: Source[]) {
    const { signal } = scope;
    const batch = files.map((f) => create(dest, f));
    if (
      new Set(batch.map((j) => j.key)).size !== files.length ||
      batch.some((j) => jobs.some((k) => k.base === j.base && k.key === j.key && !finished(k)))
    )
      throw new Error("Two transfers use the same key. Finish the first transfer or rename a file.");
    const keys = new Set<string>();
    for (const j of batch) {
      const object = await existing(dest, j.key, signal);
      if (object?.moderation_state === "quarantined") refuse(j, "A quarantined object cannot be replaced.");
      else if (object) keys.add(j.key);
    }
    signal.throwIfAborted();
    return { batch, keys };
  }
  function stop() {
    scope.abort();
    scope = new AbortController();
    const pending = jobs.filter((j) => !finished(j));
    for (const j of pending) j.controller?.abort();
    dirty.clear();
    publish([]);
    return pending;
  }
  return {
    subscribe(listener: () => void) {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    suspend(members: Membership[]) {
      const blocked = jobs.filter(
        (j) =>
          !finished(j) &&
          !j.refused &&
          members.some(({ organization: o }) => o.suspended && o.id === j.path.org),
      );
      for (const j of blocked) {
        j.controller?.abort();
        refuse(j, "Organization suspended");
      }
      if (blocked.length) publish();
    },
    snapshot: () => jobs,
    uploadIds: () =>
      jobs
        .map((j) => j.upload)
        .filter(Boolean)
        .join(","),
    active: () => jobs.filter((j) => !finished(j) && !j.refused).length,
    push: (batch: Job[]) => publish([...jobs, ...batch]),
    check,
    publish,
    resume,
    start,
    stop,
    async cancel(j: Job) {
      j.state = "Cancelled";
      j.controller?.abort();
      try {
        await abort(j);
        j.error = undefined;
        if (j.quick) j.quick.password = undefined;
        void refresh("/me", "/orgs/" + j.path.org + "/");
      } catch (error) {
        j.state = "Failed";
        j.error = (error as Error).message;
      }
      publish();
    },
  };
}
