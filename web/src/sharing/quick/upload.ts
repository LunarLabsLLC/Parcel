import { api, ApiError, idempotencyKey, refresh, type Schema } from "../../api/client";
import { abort, multipart, send, upload, type Job } from "../../transfers/upload";
import { shares, uploadQuery } from "../model";
export function randomName(name: string) {
  return idempotencyKey().slice(0, 12) + (name.match(/\.[a-z0-9]{1,10}$/i)?.[0] ?? "");
}
export async function retryRandom(job: Job) {
  await abort(job);
  job.id = idempotencyKey();
  job.quick!.options.naming = "random";
  job.key = job.prefix + randomName(job.file.name);
  job.error = undefined;
  job.loaded = 0;
  job.collision = job.refused = job.uncertain = false;
  job.state = "Queued";
}
async function transfer(j: Job, signal: AbortSignal, changed: () => void) {
  const { options, password } = j.quick!;
  if (!multipart(j)) {
    const params = uploadQuery(options);
    params.set("filename", j.key.slice(j.prefix.length));
    const response = await send<Schema["UploadedShare"]>(
      j,
      j.base + "/shares?" + params,
      j.file,
      0,
      changed,
      signal,
    );
    if (!response) throw new Error("No answer from Parcel.");
    j.link = response.share ?? undefined;
    j.key = response.object.key;
  } else {
    await upload(j, signal, changed);
    if (options.visibility !== "members") {
      try {
        j.link = (
          await api.POST(shares, {
            params: { path: j.path },
            body: {
              bucket_id: j.path.bucket,
              key: j.key,
              visibility: password ? "password" : "public",
              password: password || null,
              show_sender: false,
              embed: password ? null : {},
              expires_at: options.expires_in_seconds
                ? new Date(Date.now() + options.expires_in_seconds * 1000).toISOString()
                : null,
            },
            signal,
          })
        ).data!;
      } catch (error) {
        signal.throwIfAborted();
        j.linkFailed = true;
        j.error = "Uploaded. The link was not created. " + (error as Error).message;
      }
    }
  }
}

export async function quickUpload(j: Job, signal: AbortSignal, changed: () => void, jobs: Job[]) {
  function reject(message: string) {
    j.error = message;
    j.refused = true;
    j.state = "Failed";
    if (j.quick && (!j.collision || j.quick.locked)) j.quick.password = undefined;
  }
  try {
    await transfer(j, signal, changed);
    if (j.link && !j.background) void refresh(j.buckets.replace(/\/buckets$/, "/shares"));
  } catch (error) {
    signal.throwIfAborted();
    const code = error instanceof ApiError ? error.problem.code : undefined;
    if (j.collision || code === "object_exists") {
      j.collision = true;
      reject("An object with this name exists. Nothing was replaced.");
    } else if (error instanceof ApiError && code === "share_policy_violation") {
      j.quick!.policy = error.problem;
      reject("Nothing was stored. " + error.message);
      for (const next of jobs)
        if (next.quick?.batch === j.quick!.batch && next.state === "Queued") next.state = "Paused";
      await refresh(j.buckets.replace(/\/buckets$/, "/share-settings"));
    } else if (code === "public_exposure_blocked") {
      reject("Nothing was stored. The operator of this instance does not allow share links at the moment.");
      void refresh("/auth/config");
    } else if (code === "permission_denied")
      reject(
        "Ask an organization owner for " +
          ((error as Error).message.includes("object:write") ? "object:write" : "shares.create") +
          " access to this bucket.",
      );
    else if (j.uncertain && !j.upload)
      reject("Parcel got no answer. Check the bucket and links before uploading again.");

    throw error;
  }
}
