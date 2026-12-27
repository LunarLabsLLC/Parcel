import { createContext, useContext, useEffect, useState, useSyncExternalStore, type ReactNode } from "react";
import { Button, Meter, Name, Notice, Panel, Status, bytes } from "@parcel/ui";
import { useOnline, type Schema } from "../api/client";
import { abort, multipart, type Destination, type Job } from "./upload";
import type { Source } from "./drop";
import { createQueue, finished } from "./queue";
import s from "./Transfers.module.css";

function useDock() {
  const [store] = useState(createQueue);
  const [visible, show] = useState(false);
  const [small, collapse] = useState(false);
  const [checking, check] = useState(false);
  const [conflict, setConflict] = useState<{ batch: Job[]; keys: Set<string> }>();
  const [error, fail] = useState("");
  const [queue] = useState(() => {
    let checking = false;
    function open() {
      show(true);
      collapse(false);
    }
    return {
      ...store,
      show,
      async add(dest: Destination, files: Source[]) {
        if (!files.length) return;
        open();
        if (checking) {
          fail("Another batch is being checked. Add these files once it finishes.");
          return;
        }
        checking = true;
        check(true);
        fail("");
        try {
          const batch = await store.check(dest, files);
          if (batch.keys.size) setConflict(batch);
          else store.push(batch.batch);
        } catch (e) {
          fail((e as Error).message);
        } finally {
          checking = false;
          check(false);
        }
      },
      async resume(dest: Destination, detail: Schema["MultipartUploadDetail"], file: File) {
        await store.resume(dest, detail, file);
        open();
      },
      async cancelAll() {
        const pending = store.stop();
        await Promise.allSettled(pending.map(abort));
      },
    };
  });
  return { queue, visible, small, collapse, checking, conflict, setConflict, error };
}
const Context = createContext<ReturnType<typeof useDock>["queue"]>(null!);
export const useTransfers = () => useContext(Context);
export function Transfers({
  children,
  expired,
  members,
}: {
  children: ReactNode;
  expired: boolean;
  members: Schema["Me"]["organizations"];
}) {
  const dock = useDock();
  const { queue } = dock;
  useEffect(() => queue.suspend(members), [queue, members]);
  useEffect(() => {
    const warn = (event: BeforeUnloadEvent) => {
      if (!queue.active()) return;
      event.preventDefault();
      event.returnValue = true;
    };
    const stop = () => {
      queue.stop();
    };
    window.addEventListener("beforeunload", warn);
    window.addEventListener("parcel-forget", stop);
    return () => {
      window.removeEventListener("beforeunload", warn);
      window.removeEventListener("parcel-forget", stop);
      stop();
    };
  }, [queue]);
  return (
    <Context.Provider value={queue}>
      {children}
      <Dock {...dock} expired={expired} />
    </Context.Provider>
  );
}
function Dock({
  queue,
  visible,
  small,
  collapse,
  checking,
  conflict,
  setConflict,
  error,
  expired,
}: ReturnType<typeof useDock> & { expired: boolean }) {
  const { show, publish: changed, push } = queue;
  const online = useOnline();
  const jobs = useSyncExternalStore(queue.subscribe, queue.snapshot);
  useEffect(() => {
    if (online && !expired && jobs.length) queue.start();
  }, [jobs, online, expired, queue]);
  function pause(j: Job) {
    j.state = "Paused";
    j.controller?.abort();
    changed();
  }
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
              icon={small ? "arrow-up4" : "arrow-down4"}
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
                {jobs.map((j) => {
                  const live = j.state === "Uploading";
                  const pct = j.file.size
                    ? Math.floor((j.loaded / j.file.size) * 100)
                    : finished(j)
                      ? 100
                      : 0;
                  return (
                    <div className={s.job} key={j.id}>
                      <div className="row">
                        <Name code value={j.key} />
                        <Status
                          tone={
                            j.state === "Done"
                              ? "success"
                              : j.state === "Failed"
                                ? "danger"
                                : live
                                  ? "info"
                                  : "neutral"
                          }
                        >
                          {j.state}
                        </Status>
                      </div>
                      <small>
                        {j.bucket} · {bytes(j.loaded)} of {bytes(j.file.size)}
                        {live && j.rate > 0
                          ? " · " +
                            bytes(j.rate) +
                            "/s · " +
                            Math.ceil((j.file.size - j.loaded) / j.rate) +
                            "s left"
                          : ""}
                      </small>
                      {!finished(j) && j.state !== "Failed" && (
                        <Meter label={j.key} max={Math.max(1, j.file.size)} value={j.loaded} />
                      )}
                      <span role="status" className="sr">
                        {j.file.name} {j.state} {j.state !== "Failed" && Math.floor(pct / 25) * 25 + "%"}
                      </span>
                      {j.error && <Notice>{j.error}</Notice>}
                      {!finished(j) && j.state !== "Finishing" && (
                        <div className="actions">
                          {live && multipart(j) && (
                            <Button size="sm" onPress={() => pause(j)}>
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
                          {j.state === "Failed" ? (
                            <Button
                              size="sm"
                              variant="quiet"
                              onPress={() => changed(jobs.filter((item) => item !== j))}
                            >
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
                })}
              </div>
              <div className="actions">
                {jobs.some((j) => multipart(j) && j.state === "Uploading") && (
                  <Button
                    size="sm"
                    variant="quiet"
                    onPress={() =>
                      jobs
                        .filter((j) => multipart(j) && ["Queued", "Uploading"].includes(j.state))
                        .forEach(pause)
                    }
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
