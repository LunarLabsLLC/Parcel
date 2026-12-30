import { api, ApiError, reachable, disconnected, sessionResponse, url, type Schema } from "../api/client";
export const MiB = 1024 ** 2;
export const uploads = "/orgs/{org}/projects/{project}/buckets/{bucket}/multipart-uploads";
export type Destination = {
  base: string;
  buckets: string;
  path: { org: string; project: string; bucket: string };
  bucket: string;
  project?: string;
  organization?: string;
  prefix: string;
  maxBody: number;
  shareScope?: "own" | "all";
};
export type Job = Destination & {
  id: string;
  file: File;
  key: string;
  replace: boolean;
  state: "Queued" | "Uploading" | "Paused" | "Done" | "Failed" | "Cancelled" | "Waiting" | "Finishing";
  loaded: number;
  rate: number;
  error?: string;
  storageQuota?: boolean;
  refused?: boolean;
  upload?: string;
  parts: Schema["UploadedPart"][];
  controller?: AbortController;
  uncertain?: boolean;
  partBytes?: number;
  quick?: {
    batch: symbol;
    policy?: Schema["Problem"];
    locked: boolean;
    options: import("../sharing/model").UploadOptions;
    password?: string;
    root: string;
  };
  link?: Schema["Share"];
  linkFailed?: boolean;
  background?: boolean;
  collision?: boolean;
  seen?: boolean;
};
export function multipart(job: Pick<Job, "file" | "maxBody" | "upload" | "quick">) {
  return !!job.upload || job.file.size > (job.quick ? job.maxBody : Math.min(16 * MiB, job.maxBody));
}
export function partSize(file: Pick<File, "size">, maxBody: number) {
  const size = Math.min(maxBody, Math.max(8, Math.ceil(file.size / 10000 / MiB)) * MiB);
  if (file.size > size && (size < 5 * MiB || file.size > size * 10000))
    throw new Error(
      "The server’s upload limit is too small for this file. Ask an administrator to raise PARCEL_MAX_UPLOAD_BYTES.",
    );
  return size;
}
export function content(key: string) {
  return "/objects/content?" + new URLSearchParams({ key });
}
export async function existing({ path }: Destination, key: string, signal?: AbortSignal) {
  try {
    const { data } = await api.GET("/orgs/{org}/projects/{project}/buckets/{bucket}/objects/metadata", {
      params: { path, query: { key } },
      signal,
    });
    return data;
  } catch (e) {
    if (e instanceof ApiError && e.problem.status === 404) return null;
    throw e;
  }
}
export async function send<T>(
  j: Job,
  path: string,
  data: Blob,
  offset: number,
  changed: () => void,
  signal: AbortSignal,
) {
  const quick = j.quick && !j.upload;
  const hash = crypto.subtle && !quick ? await digest(await data.arrayBuffer()) : undefined;
  async function stored() {
    if (!hash || j.upload) return false;
    const current = await existing(j, j.key, signal);
    return (
      current?.size === data.size && current.checksum_type === "full" && current.checksum_sha256 === hash
    );
  }
  if (j.uncertain && (await stored())) return;
  let xhrFailed = false;
  return new Promise<T>((resolve, reject) => {
    signal.throwIfAborted();
    const xhr = new XMLHttpRequest();
    const start = performance.now();
    xhr.open(quick ? "POST" : "PUT", url(path));
    if (quick && j.quick?.password)
      xhr.setRequestHeader(
        "X-Share-Password",
        String.fromCharCode(...new TextEncoder().encode(j.quick.password)),
      );
    xhr.responseType = "json";
    if (hash) xhr.setRequestHeader("X-Checksum-Sha256", hash);
    if (!quick && !j.replace && !j.upload) xhr.setRequestHeader("If-None-Match", "*");
    xhr.setRequestHeader("Content-Type", data.type || "application/octet-stream");
    xhr.upload.onprogress = (e) => {
      j.loaded = offset + e.loaded;
      j.rate = e.loaded / Math.max(0.1, (performance.now() - start) / 1000);
      changed();
    };
    const abort = () => xhr.abort();
    signal.addEventListener("abort", abort, { once: true });
    xhr.onloadend = () => signal.removeEventListener("abort", abort);
    xhr.onerror = () => {
      xhrFailed = true;
      if (!j.upload) j.uncertain = true;
      reject(new Error("The browser could not send this file. Choose it again."));
    };
    xhr.onabort = () => reject(signal.reason);
    xhr.onload = () => {
      sessionResponse(xhr.status);
      if (xhr.status >= 200 && xhr.status < 300) resolve(xhr.response);
      else
        reject(
          xhr.response?.title ? new ApiError(xhr.response) : new Error("Upload failed (" + xhr.status + ")."),
        );
    };
    xhr.send(data);
  }).catch(async (error) => {
    signal.throwIfAborted();
    if (xhrFailed) {
      if (!(await reachable())) {
        disconnected();
        throw new Error("Connection lost.");
      }
      if (await stored()) return;
    }
    throw error;
  });
}
export async function abort(j: Job) {
  if (j.upload) {
    try {
      await api.DELETE(`${uploads}/{upload_id}`, { params: { path: { ...j.path, upload_id: j.upload } } });
    } catch (error) {
      if (!(error instanceof ApiError && error.problem.status === 404)) throw error;
    }
  }
  j.upload = undefined;
  j.parts = [];
}
async function digest(data: BufferSource) {
  return Array.from(new Uint8Array(await crypto.subtle.digest("SHA-256", data)), (b) =>
    b.toString(16).padStart(2, "0"),
  ).join("");
}
export async function verify(file: File, parts: Job["parts"], maxBody: number) {
  const size = parts.find((part) => part.number === 1)?.size ?? partSize(file, maxBody);
  if (!size || size > maxBody || file.size > size * 10000 || (size < 5 * MiB && file.size > size))
    throw new Error("These parts belong to a different file or exceed the upload limit.");
  for (const p of parts) {
    const data = file.slice((p.number - 1) * size, p.number * size);
    if (p.size !== data.size || (await digest(await data.arrayBuffer())) !== p.checksum_sha256)
      throw new Error(
        "These parts belong to a different file. Choose the original file or start a new upload.",
      );
  }
  return size;
}
export function ensureAvailable(jobs: Job[], id: string) {
  if (jobs.some((job) => job.upload === id)) throw new Error("This upload is already in Transfers.");
}
async function retryBusyPart<T>(signal: AbortSignal, request: () => Promise<T>) {
  for (let delay = 250; ; delay *= 2) {
    try {
      return await request();
    } catch (error) {
      if (
        delay > 1000 ||
        !(error instanceof ApiError) ||
        error.problem.status !== 409 ||
        error.problem.code !== "part_in_progress"
      )
        throw error;
      signal.throwIfAborted();
      await new Promise((resolve) => {
        AbortSignal.any([signal, AbortSignal.timeout(delay)]).onabort = resolve;
      });
      signal.throwIfAborted();
    }
  }
}
export async function upload(j: Job, signal: AbortSignal, changed: () => void) {
  if (!multipart(j)) {
    await send(j, j.base + content(j.key), j.file, 0, changed, signal);
    return;
  }
  const size = j.partBytes ?? partSize(j.file, j.maxBody);
  const path = j.base + "/multipart-uploads";
  if (!j.upload) {
    if (!j.replace && (await existing(j, j.key, signal))) {
      j.collision = !!j.quick;
      throw new Error("This key already exists. Choose Replace to overwrite it.");
    }
    signal.throwIfAborted();
    const { data } = await api.POST(uploads, {
      params: { path: j.path, header: { "Idempotency-Key": j.id } },
      body: { key: j.key, content_type: j.file.type || "application/octet-stream" },
      signal,
    });
    j.upload = data!.id;
    changed();
  }
  const uploadId = j.upload;
  const route = path + "/" + uploadId;
  for (let i = 0; i * size < j.file.size; i++) {
    signal.throwIfAborted();
    if (j.parts.some((p) => p.number === i + 1)) continue;
    const data = j.file.slice(i * size, (i + 1) * size);
    const part = await retryBusyPart(signal, () =>
      send<Schema["UploadedPart"]>(j, route + "/parts/" + (i + 1), data, i * size, changed, signal),
    );
    j.parts.push(part!);
  }
  signal.throwIfAborted();
  j.state = "Finishing";
  changed();
  j.parts.sort((a, b) => a.number - b.number);
  if (!j.replace || j.uncertain) {
    const current = await existing(j, j.key, signal);
    if (
      current &&
      j.uncertain &&
      current.size === j.file.size &&
      current.checksum_type === "composite" &&
      crypto.subtle
    ) {
      const hashes = Uint8Array.from(
        j.parts.flatMap((p) => p.checksum_sha256.match(/../g)!.map((n) => parseInt(n, 16))),
      );
      if ((await digest(hashes)) === current.checksum_sha256) return;
    }
    if (current && !j.replace) {
      j.collision = !!j.quick;
      throw new Error(
        "Another upload used this name. Cancel this upload or retry after removing the conflict.",
      );
    }
  }
  signal.throwIfAborted();
  j.uncertain = true;
  const parts = j.parts.map(({ number, checksum_sha256 }) => ({ number, checksum_sha256 }));
  await retryBusyPart(signal, () =>
    api.POST(`${uploads}/{upload_id}/complete`, {
      params: {
        path: { ...j.path, upload_id: uploadId },
        header: j.replace ? undefined : { "If-None-Match": "*" },
      },
      body: { parts },
      signal,
    }),
  );
}
