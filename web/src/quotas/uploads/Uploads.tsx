import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Name, Panel, Tag, bytes, titleName, visibleName } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import {
  api,
  refresh,
  useOnline,
  usePaged,
  useSingleMutation,
  type Membership,
  type Schema,
} from "../../api/client";
import { Denied, Failure, Result } from "../../api/Feedback";
import { amount, directory, orgRoot } from "../../organization/data";
import { toast } from "../../organization/Actions";
import { Header } from "../../shell/Header";
import { ListStatus } from "../../shell/List";
import { usePage } from "../../shell/location";
import { bucketPath, canChange, useUsage } from "../queries";
import s from "./Uploads.module.css";

type Upload = Schema["RunningUpload"];
const held = (rows: Upload[]) => bytes(rows.reduce((n, u) => n + u.held_bytes, 0));
const clock = (value: number | string) =>
  new Date(value).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
const title = (u: Upload) => (u.key ? visibleName(u.key) : "Upload");
const notShown = (
  <span className="muted" style={{ whiteSpace: "nowrap" }}>
    Not shown
  </span>
);
function UploadKey({ value }: { value: string }) {
  const split = value.lastIndexOf("/") + 1;
  if (!split || split === value.length) return <Name code value={value} />;
  return (
    <span className={s.path}>
      <Name code value={value.slice(0, split)} />
      <Name code value={value.slice(split)} />
    </span>
  );
}
function sender({ sent_by, used_key }: Upload) {
  if (!used_key) {
    if (!sent_by) return notShown;
    return sent_by.type === "signed_url" ? "Signed URL" : visibleName(sent_by.name);
  }
  const name = "“" + visibleName(used_key.name) + "”";
  if (sent_by?.type === "signed_url") return "Signed URL of the key " + name;
  return "The key " + name + (used_key.owner ? " of " + visibleName(used_key.owner) : "");
}
function ended({ ended, not_running, total }: Schema["EndedUploads"]) {
  if (!ended.length && not_running.length === 1) return "That upload had ended already.";
  const done =
    ended.length === 1 ? "Upload ended. " : ended.length ? amount(ended.length, "upload") + " ended. " : "";
  return (
    done +
    (not_running.length
      ? not_running.length + " had ended already."
      : (ended.length === 1 ? "Its " : "Their ") + bytes(total.held_bytes) + " is free within a minute.")
  );
}
function End({ rows, close, run }: { rows: Upload[]; close: () => void; run: () => void }) {
  const online = useOnline();
  const single = rows.length === 1 ? rows[0] : null;
  const parts = rows.some((u) => u.part_number);
  const keys = new Map(rows.flatMap((u) => (u.used_key ? [[u.used_key.id, u.used_key] as const] : [])));
  return (
    <Panel
      title={
        single
          ? single.key
            ? "End the upload of “" + titleName(single.key) + "”?"
            : single.bucket
              ? "End the upload to “" + single.bucket.name + "”?"
              : "End this upload?"
          : "End " + rows.length + " uploads?"
      }
      close={close}
    >
      <p>
        {single ? "The upload stops" : "The " + rows.length + " uploads stop"} within a minute, and the{" "}
        {held(rows)} {single ? "it holds" : "they hold"} are free then. Whoever sent {single ? "it" : "them"}{" "}
        gets an error and can send {single ? "it" : "them"} again. Nothing that is stored is deleted.
      </p>
      {parts && (
        <p>
          {single
            ? "The multipart upload keeps the parts that are finished. Abort it"
            : "Multipart uploads keep the parts that are finished. Abort them"}{" "}
          under “Unfinished uploads”{single?.bucket ? " of " + single.bucket.name + " to free those too" : ""}
          .
        </p>
      )}
      {!!keys.size && (
        <p>
          To keep {single ? "it" : "them"} from starting again, revoke{" "}
          {keys.size === 1 ? "the key" : "the keys"}{" "}
          {[...keys.values()].map((key, i) => (
            <span key={key.id}>
              {i ? ", " : ""}“{visibleName(key.name)}”
              {key.prefix && (
                <>
                  {" "}
                  <code>{key.prefix}</code>
                </>
              )}
            </span>
          ))}{" "}
          first.
        </p>
      )}
      {!online && <small>Connection lost.</small>}
      <div className="actions">
        <Button onPress={close}>Cancel</Button>
        <Button variant="primary" isDisabled={!online} onPress={run}>
          {single ? "End upload" : "End uploads"}
        </Button>
      </div>
    </Panel>
  );
}

export default function Uploads({ member }: { member: Membership }) {
  const { id: org, name } = member.organization;
  const manage = canChange(member);
  const online = useOnline();
  const { go } = usePage();
  const query = usePaged(
    [directory(org) + "/running-uploads"],
    (query, signal) => api.GET("/orgs/{org}/running-uploads", { params: { path: { org }, query }, signal }),
    manage,
    0,
  );
  const usage = useUsage(member, manage && query.data?.pages[0].total.uploads === 0);
  const [selected, select] = useState(new Set<string>());
  const [target, confirm] = useState<{ rows: Upload[]; bulk: boolean }>();
  const [detail, toggle] = useState<string>();
  const job = useSingleMutation({
    mutationFn: async ({ ids }: { ids: string[]; bulk: boolean }) => {
      const result: Schema["EndedUploads"] = {
        ended: [],
        not_running: [],
        total: { uploads: 0, held_bytes: 0, held_objects: 0 },
      };
      try {
        for (let i = 0; i < ids.length; i += 200) {
          const { data } = await api.POST("/orgs/{org}/running-uploads/end", {
            params: { path: { org } },
            body: { ids: ids.slice(i, i + 200) },
          });
          result.ended.push(...data!.ended);
          result.not_running.push(...data!.not_running);
          result.total.held_bytes += data!.total.held_bytes;
        }
      } finally {
        const done = new Set([...result.ended, ...result.not_running]);
        if (done.size) {
          select((old) => new Set([...old].filter((id) => !done.has(id))));
          toast(ended(result));
          await refresh(directory(org) + "/", "/me", "/admin/organizations");
        }
      }
    },
  });
  function choose(ids: Set<string>) {
    if (job.isError && job.variables.bulk) job.reset();
    select(ids);
  }
  if (!manage) return <Denied permission="quota:manage" />;
  const offline = online ? undefined : "Connection lost.";
  return (
    <>
      <Header>
        <Button
          icon="refresh-arrow"
          tip={offline ?? "Refresh"}
          aria-label="Refresh"
          isDisabled={!online || query.isFetching || job.isPending}
          onPress={() => {
            void query.refetch();
            void refresh(directory(org) + "/usage");
          }}
        />
      </Header>
      <Result query={query} permission="quota:manage" layout="table">
        {({ pages }) => {
          const rows = Array.from(new Map(pages.flatMap((page) => page.data).map((u) => [u.id, u])).values());
          const chosen = rows.filter((u) => selected.has(u.id));
          const { uploads, held_bytes, held_objects } = pages[0].total;
          const at = query.dataUpdatedAt;
          if (!rows.length)
            return (
              <div className="content">
                <p>No running upload holds room in {name}.</p>
                {!!usage.data?.pages[0].total.reserved_bytes && (
                  <p>
                    What uploads still hold belongs to unfinished multipart uploads, or to uploads that ended
                    a moment ago. The column “Held by uploads” on{" "}
                    <Link to={orgRoot(member) + "/usage"}>Usage and quotas</Link> shows in which bucket.
                  </p>
                )}
              </div>
            );
          return (
            <>
              <div className="toolbar">
                <span>
                  {amount(uploads, "upload")} {uploads === 1 ? "holds" : "hold"} {bytes(held_bytes)} and{" "}
                  {amount(held_objects, "object")}, as of {clock(at)}.
                </span>
              </div>
              {!!chosen.length && (
                <div className={s.selection}>
                  <div className={"toolbar " + s.bulk}>
                    <span>
                      {chosen.length} selected · {held(chosen)}
                    </span>
                    <Button
                      size="sm"
                      onPress={() => confirm({ rows: chosen, bulk: true })}
                      isDisabled={!online || job.isPending}
                      tip={offline}
                    >
                      End uploads
                    </Button>
                    <Button size="sm" variant="quiet" onPress={() => choose(new Set())}>
                      Clear selection
                    </Button>
                  </div>
                  {job.isError && job.variables.bulk && (
                    <div className="toolbar">
                      <Failure error={job.error} permission="quota:manage" />
                    </div>
                  )}
                </div>
              )}
              <div className={"table-scroll " + s.list}>
                <Table
                  label="Running uploads"
                  rows={rows}
                  id={(u) => u.id}
                  rowName={title}
                  selection={selected}
                  select={choose}
                  pending={(u) => job.isPending && job.variables.ids.includes(u.id)}
                  columns={[
                    {
                      label: "Upload",
                      render: (u) => (
                        <>
                          <div className={s.upload}>
                            <Button
                              size="sm"
                              variant="quiet"
                              className={s.expand}
                              aria-expanded={detail === u.id}
                              tip={(detail === u.id ? "Collapse " : "Expand ") + title(u)}
                              icon={detail === u.id ? "arrow-down4" : "arrow-right4"}
                              onPress={() => toggle(detail === u.id ? undefined : u.id)}
                            />
                            {u.key ? <UploadKey value={u.key} /> : <span>{title(u)}</span>}
                            {u.part_number && <Tag>Part {u.part_number}</Tag>}
                            <small>
                              {u.project || u.bucket ? (
                                <>
                                  {u.project?.name ?? notShown} / {u.bucket?.name ?? notShown}
                                </>
                              ) : (
                                notShown
                              )}
                            </small>
                            {detail === u.id && (
                              <div className={s.detail}>
                                <small className={s.phone}>Received · {bytes(u.received_bytes)}</small>
                                <small className={s.phone}>Started · {clock(u.started_at)}</small>
                                <small>Sent with · {sender(u)}</small>
                              </div>
                            )}
                          </div>
                          {job.isError && !job.variables.bulk && job.variables.ids[0] === u.id && (
                            <div className={s.failure}>
                              <Failure error={job.error} permission="quota:manage" />
                            </div>
                          )}
                        </>
                      ),
                    },
                    {
                      label: "Holds",
                      numeric: true,
                      render: (u) => bytes(u.held_bytes),
                    },
                    {
                      label: "Received",
                      hide: "phone",
                      numeric: true,
                      render: (u) => bytes(u.received_bytes),
                    },
                    {
                      label: "Started",
                      hide: "phone",
                      render: (u) => <time title={u.started_at}>{clock(u.started_at)}</time>,
                    },
                    { label: "Sent with", hide: "tablet", render: sender },
                  ]}
                  actions={(u) => [
                    {
                      label: "End upload",
                      icon: "minus-circle",
                      run: () => confirm({ rows: [u], bulk: false }),
                      disabled: !online || job.isPending,
                      reason: offline,
                    },
                    !!u.bucket &&
                      !!u.project && {
                        label: "Open bucket",
                        icon: "folder-open",
                        run: () => go(bucketPath(member, u.project!.slug, u.bucket!.name)),
                      },
                  ]}
                />
              </div>
              <ListStatus query={query} count={rows.length} />
              {target && (
                <End
                  rows={target.rows}
                  close={() => confirm(undefined)}
                  run={() => {
                    confirm(undefined);
                    job.mutate({ ids: target.rows.map((u) => u.id), bulk: target.bulk });
                  }}
                />
              )}
            </>
          );
        }}
      </Result>
    </>
  );
}
