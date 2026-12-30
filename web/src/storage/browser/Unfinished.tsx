import { useMutation } from "@tanstack/react-query";
import { useState, useSyncExternalStore } from "react";
import { Button, FileTrigger, Notice, Panel, Time, bytes, visibleName } from "@parcel/ui";
import { Failure, Result } from "../../api/Feedback";
import { api, collection, refresh, useCollection, useGet, useOnline } from "../../api/client";
import { useTransfers } from "../../transfers/Transfers";
import { uploads, type Destination } from "../../transfers/upload";
import { Confirm } from "../../shell/List";
export function Unfinished({ dest, close }: { dest: Destination; close: () => void }) {
  const path = dest.base + "/multipart-uploads";
  const q = useCollection(
    collection(path, (query, signal) => api.GET(uploads, { params: { path: dest.path, query }, signal })),
  );
  const [selected, set] = useState("");
  const [confirm, ask] = useState(false);
  const detail = useGet(
    path + "/" + selected,
    (signal) =>
      api.GET(`${uploads}/{upload_id}`, { params: { path: { ...dest.path, upload_id: selected } }, signal }),
    !!selected,
  );
  const queue = useTransfers();
  const active = useSyncExternalStore(queue.subscribe, queue.uploadIds).split(",");
  const online = useOnline();
  const resume = useMutation({
    mutationFn: async (file: File) => {
      await queue.resume(dest, detail.data!, file);
      close();
    },
  });
  return (
    <Panel title="Unfinished uploads" close={close}>
      <Notice tone="info">Parts use your quota until the upload finishes, expires or is aborted.</Notice>
      <Result query={q}>
        {(rows) =>
          rows.length ? (
            rows.map((u) => (
              <div key={u.id} className="stack">
                <div className="row between">
                  {active.includes(u.id) ? (
                    <>
                      <span className="truncate">{visibleName(u.key)}</span>
                      <small>In progress</small>
                    </>
                  ) : (
                    <Button variant="link" onPress={() => set(u.id)}>
                      {visibleName(u.key)}
                    </Button>
                  )}
                  <Time value={u.created_at} />
                </div>
                {selected === u.id && !active.includes(u.id) && (
                  <Result query={detail}>
                    {(data) => (
                      <>
                        <small>
                          {data.parts.length} {data.parts.length === 1 ? "part" : "parts"} ·{" "}
                          {bytes(data.parts.reduce((n, p) => n + p.size, 0))}
                        </small>
                        <Failure error={resume.error} />
                        <div className="actions">
                          <Button variant="danger" onPress={() => ask(true)} isDisabled={!online}>
                            Abort
                          </Button>
                          {crypto.subtle && (
                            <FileTrigger
                              onSelect={(f) => {
                                if (f?.length) resume.mutate(f[0]);
                              }}
                            >
                              <Button pending={resume.isPending} isDisabled={!online}>
                                Choose original file
                              </Button>
                            </FileTrigger>
                          )}
                        </div>
                        {confirm && (
                          <Confirm
                            title={"Abort upload “" + visibleName(u.key) + "”?"}
                            close={() => ask(false)}
                            action="Abort upload"
                            run={async () => {
                              await api.DELETE(`${uploads}/{upload_id}`, {
                                params: { path: { ...dest.path, upload_id: u.id } },
                              });
                              set("");
                              await refresh("/me", "/orgs/" + dest.path.org + "/");
                            }}
                          >
                            All uploaded parts will be discarded.
                          </Confirm>
                        )}
                      </>
                    )}
                  </Result>
                )}
              </div>
            ))
          ) : (
            <p>No unfinished uploads.</p>
          )
        }
      </Result>
    </Panel>
  );
}
