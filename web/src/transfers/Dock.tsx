import { useSyncExternalStore } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Copy, Meter, Name, Notice, Panel, Status, bytes } from "@parcel/ui";
import { useOnline } from "../api/client";
import { deletionTime } from "../quotas/limits";
import { multipart, type Job } from "./upload";
import { finished } from "./queue";
import { type DockState, useTransfers } from "./Transfers";
import { retryRandom } from "../sharing/quick/upload";
import Count from "../sharing/links/Count";
import s from "./Transfers.module.css";
function pause(j: Job) {
  j.state = "Paused";
  j.controller?.abort();
}
export default function Dock({
  queue,
  visible,
  small,
  collapse,
  checking,
  conflict,
  setConflict,
  error,
}: DockState) {
  const { show, publish: changed, push } = queue;

  const jobs = useSyncExternalStore(queue.subscribe, queue.snapshot);

  return (
    <>
      {conflict && (
        <Panel
          title={
            conflict.keys.size === 1
              ? "1 object already exists"
              : conflict.keys.size + " objects already exist"
          }
          close={() => setConflict(undefined)}
        >
          <p>
            Replacing permanently overwrites matching objects in {conflict.batch[0].bucket}.
            {conflict.batch.some(multipart) &&
              " A competing upload may finish between the last check and saving an object in parts."}
          </p>
          {conflict.batch
            .filter((j) => j.shareScope && conflict.keys.has(j.key))
            .map((j) => (
              <Count key={j.key} scope={j.shareScope} object={j.key} path={j.path} replace />
            ))}
          <div className="actions">
            <Button onPress={() => setConflict(undefined)}>Cancel</Button>
            <Button
              onPress={() => {
                push(conflict.batch.filter((j) => !conflict.keys.has(j.key)));
                setConflict(undefined);
              }}
            >
              Skip existing
            </Button>
            <Button
              variant="confirm"
              onPress={() => {
                push(conflict.batch.map((j) => ({ ...j, replace: conflict.keys.has(j.key) })));
                setConflict(undefined);
              }}
            >
              Replace existing
            </Button>
          </div>
        </Panel>
      )}
      {visible && (
        <aside className={s.dock} aria-label="Transfers">
          <div className="row">
            <h3 className="grow">Transfers</h3>
            <small>
              {jobs.filter(finished).length} of {jobs.length}
            </small>
            <Button
              tip={small ? "Expand" : "Minimize"}
              icon={small ? "arrow-up3" : "arrow-down4"}
              variant="quiet"
              onPress={() => collapse(!small)}
            />
            <Button tip="Close transfers" icon="close" variant="quiet" onPress={() => show(false)} />
          </div>
          {!small && (
            <>
              {checking && <p role="status">Checking file names…</p>}
              {error && <Notice>{error}</Notice>}
              {!jobs.length && !checking && !error && (
                <p className="muted small">No transfers in this session.</p>
              )}
              <div className="scroll">
                {jobs.map((j) => (
                  <JobRow key={j.id} j={j} />
                ))}
              </div>
              <div className="actions">
                {jobs.some((j) => multipart(j) && j.state === "Uploading") && (
                  <Button
                    size="sm"
                    variant="quiet"
                    onPress={() => {
                      jobs
                        .filter((j) => multipart(j) && ["Queued", "Uploading"].includes(j.state))
                        .forEach(pause);
                      changed();
                    }}
                  >
                    Pause all
                  </Button>
                )}
                {jobs.some(finished) && (
                  <Button size="sm" variant="quiet" onPress={() => changed(jobs.filter((j) => !finished(j)))}>
                    Clear finished
                  </Button>
                )}
              </div>
            </>
          )}
        </aside>
      )}
    </>
  );
}

export function JobRow({ j, policy }: { j: Job; policy?: Record<string, string> }) {
  const queue = useTransfers();
  const changed = queue.publish;
  const jobs = queue.snapshot();
  const online = useOnline();

  const live = j.state === "Uploading";
  const pct = j.file.size ? Math.floor((j.loaded / j.file.size) * 100) : finished(j) ? 100 : 0;
  return (
    <div className={s.job}>
      <div className="row">
        <Name code value={j.key} />
        <Status
          tone={j.state === "Done" ? "success" : j.state === "Failed" ? "danger" : live ? "info" : "neutral"}
        >
          {j.state}
        </Status>
      </div>
      {!j.refused && (
        <small>
          {j.bucket} · {bytes(j.loaded)} of {bytes(j.file.size)}
          {live && j.rate > 0
            ? " · " + bytes(j.rate) + "/s · " + Math.ceil((j.file.size - j.loaded) / j.rate) + "s left"
            : ""}
        </small>
      )}
      {!finished(j) && j.state !== "Failed" && (
        <Meter label={j.key} max={Math.max(1, j.file.size)} value={j.loaded} />
      )}
      <span role="status" className="sr">
        {j.file.name} {j.state} {j.state !== "Failed" && Math.floor(pct / 25) * 25 + "%"}
      </span>
      {j.link && (
        <div className="row">
          <code className="grow">{new URL(j.link.url).pathname}</code>
          <Copy text value={j.link.url} label="Copy link" />
        </div>
      )}
      {j.linkFailed && j.quick && (
        <Link
          to={j.quick.root + "/storage/" + j.bucket}
          search={{ object: j.key, share: "1" }}
          onClick={() => queue.show(false)}
        >
          Create link
        </Link>
      )}
      {j.error &&
        (j.collision || j.quick?.policy ? (
          <span className="error">
            {policy ? "Nothing was stored. " + Object.values(policy).join(" ") : j.error}
          </span>
        ) : (
          <Notice>
            <div className="stack tight">
              {j.error}
              {j.storageQuota && (
                <small>
                  {j.replace
                    ? "A replacement needs room for the whole new object. The old one frees its room about five minutes after it is replaced, or up to an hour if someone is downloading it."
                    : deletionTime}
                </small>
              )}
            </div>
          </Notice>
        ))}
      {j.collision && !j.quick?.locked && (
        <Button
          size="sm"
          isDisabled={!online}
          onPress={async () => {
            try {
              await retryRandom(j);
            } catch (e) {
              j.error = (e as Error).message;
            }
            changed();
          }}
        >
          Use a random name
        </Button>
      )}
      {!finished(j) && j.state !== "Finishing" && (
        <div className="actions">
          {live && multipart(j) && (
            <Button
              size="sm"
              onPress={() => {
                pause(j);
                changed();
              }}
            >
              Pause
            </Button>
          )}
          {!j.refused && ["Paused", "Failed"].includes(j.state) && (
            <Button
              size="sm"
              isDisabled={!online}
              onPress={() => {
                j.state = "Queued";
                changed();
              }}
            >
              {j.state === "Paused" ? "Resume" : "Retry"}
            </Button>
          )}
          {j.state === "Failed" && !j.upload ? (
            <Button size="sm" variant="quiet" onPress={() => changed(jobs.filter((item) => item !== j))}>
              Remove
            </Button>
          ) : (
            <Button size="sm" variant="quiet" onPress={() => queue.cancel(j)}>
              Cancel
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
