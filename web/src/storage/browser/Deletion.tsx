import { toast } from "../../organization/Actions";
import Count, { shareScope } from "../../sharing/links/Count";
import { useState } from "react";
import { Button, Name, Panel, Status, bytes } from "@parcel/ui";
import { ApiError, api, refresh, useOnline, type Bucket, type Stored } from "../../api/client";
import type { Workspace } from "../../shell/location";

function releaseTime(count: number) {
  return count === 1
    ? "Its room is free after about five minutes, or up to an hour if someone is downloading it."
    : "Their room is free after about five minutes, or up to an hour if someone is downloading them.";
}

export function Deletion({
  w,
  bucket,
  targets,
  storageFull,
  close,
  done,
}: {
  w: Workspace;
  bucket: Bucket;
  targets: Stored[];
  storageFull?: boolean;
  close: () => void;
  done: () => void;
}) {
  const [running, set] = useState(false);
  const skipped = "Skipped: quarantined";
  const [results, report] = useState<Record<string, string>>(() =>
    Object.fromEntries(
      targets.filter((item) => item.moderation_state === "quarantined").map((item) => [item.id, skipped]),
    ),
  );
  const deletable = targets.filter((item) => item.moderation_state !== "quarantined");
  const many = targets.length > 1,
    online = useOnline();
  const deleted = targets.filter((t) => results[t.id] === "Deleted").length;
  const finished = !running && Object.keys(results).length === targets.length;
  const action = many
    ? `Delete ${deletable.length} object${deletable.length === 1 ? "" : "s"}`
    : "Delete object";
  const title = finished
    ? `Deleted ${deleted === targets.length ? deleted : deleted + " of " + targets.length} object${many ? "s" : ""}`
    : action + "?";
  async function run() {
    set(true);
    let success = true;
    for (const t of deletable) {
      let message = "Deleted";
      try {
        await api.DELETE("/orgs/{org}/projects/{project}/buckets/{bucket}/objects", {
          params: { path: { org: w.org, project: w.project.id, bucket: bucket.id }, query: { key: t.key } },
        });
      } catch (e) {
        if (!(e instanceof ApiError && e.problem.status === 404)) {
          success = false;
          message =
            e instanceof ApiError && e.problem.code === "object_quarantined" ? skipped : (e as Error).message;
        }
      }
      report((previous) => ({ ...previous, [t.id]: message }));
    }
    await refresh("/me", "/orgs/" + w.org + "/");
    set(false);
    done();
    if (!many && success) {
      if (storageFull) toast("Deleted 1 object. " + releaseTime(1));
      close();
    }
  }
  return (
    <Panel title={title} close={close} locked={running}>
      {finished && many && storageFull && deleted > 0 && <p>{releaseTime(deleted)}</p>}
      {!finished && (
        <p>
          This permanently removes {bytes(deletable.reduce((n, t) => n + t.size, 0))} from {bucket.name}. This
          cannot be undone.
        </p>
      )}
      {!finished &&
        shareScope(w) &&
        deletable.map((t) => (
          <Count
            key={t.id}
            scope={shareScope(w)}
            path={{ org: w.org, project: w.project.id, bucket: bucket.id }}
            object={t.key}
          />
        ))}
      <div aria-live="polite" className="stack tight">
        {targets.map((t) => (
          <div className="row between" key={t.id}>
            <Name code value={t.key} />
            {results[t.id] &&
              (results[t.id] === "Deleted" ? (
                <Status tone="success">Deleted</Status>
              ) : results[t.id] === skipped ? (
                <Status tone="caution">{skipped}</Status>
              ) : (
                <span>
                  <Status tone="danger">Failed</Status> {results[t.id]}
                </span>
              ))}
          </div>
        ))}
      </div>
      <div className="actions">
        <Button isDisabled={running} onPress={close}>
          {finished ? "Done" : "Cancel"}
        </Button>
        {!finished && (
          <Button variant="confirm" icon="trash" onPress={run} pending={running} isDisabled={!online}>
            {action}
          </Button>
        )}
      </div>
    </Panel>
  );
}
