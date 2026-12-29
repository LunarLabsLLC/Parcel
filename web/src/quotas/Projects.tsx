import { useState } from "react";
import { useQueries } from "@tanstack/react-query";
import { Button, Tag, bytes, Name } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { buckets, useOnline, projectList, useCollection, type Membership, type Bucket } from "../api/client";
import { orgPath, usePage } from "../shell/location";
import { Result } from "../api/Feedback";
import { directory } from "../organization/data";
import { refresh } from "../api/client";
import { canChange } from "./queries";
import { Figure } from "./Figure";
import type { ChangeTarget } from "./Change";
import type { Project, Total, Kind } from "./limits";
import s from "./Quotas.module.css";

type Row = { project: Project; bucket?: Bucket; detail?: number };
export function Projects({
  member,
  total,
  rows,
  edit,
}: {
  member: Membership;
  total: Total;
  rows: Project[];
  edit: (target: ChangeTarget) => void;
}) {
  const org = member.organization.id;
  const [expanded, toggle] = useState<string[]>([]);
  const { go } = usePage();
  const online = useOnline();
  const children = useQueries({ queries: expanded.map((id) => buckets(org, id)) });
  const access = useCollection(projectList(org));
  const path = ({ project, bucket }: Row) =>
    "/" + orgPath(member.organization) + "/" + project.slug + "/storage/" + bucket!.name;
  const open = (row: Row) => {
    const id = row.project.id;
    if (row.bucket) void go(path(row));
    else if (row.detail === undefined)
      toggle(expanded.includes(id) ? expanded.filter((i) => i !== id) : [...expanded, id]);
  };
  const all: Row[] = rows.flatMap((project) => {
    const detail = expanded.indexOf(project.id);
    const list: Row[] = [{ project }];
    if (detail >= 0) {
      const query = children[detail];
      if (query.error || !query.data?.length) list.push({ project, detail });
      else list.push(...query.data.map((bucket) => ({ project, bucket })));
    }
    return list;
  });
  function figure({ bucket, project, detail }: Row, kind: Kind) {
    if (detail !== undefined) return null;
    if (bucket?.attachment)
      return kind === "bytes" ? (
        <div className="stack tight">
          {bytes(bucket.used_bytes)}
          <small>Not counted</small>
        </div>
      ) : null;
    const above = [{ name: member.organization.name, use: total }];
    return (
      <Figure
        use={bucket ?? project}
        kind={kind}
        parents={bucket ? [{ name: project.name, use: project }, ...above] : above}
      />
    );
  }
  return (
    <div className={"table-scroll " + s.rows}>
      <Table
        label="Projects"
        rows={all}
        id={(r) => r.bucket?.id ?? r.project.id + (r.detail === undefined ? "" : "-detail")}
        rowName={(r) => r.bucket?.name ?? r.project.name}
        open={open}
        columns={[
          {
            label: "Project",
            render: (r) => {
              const { project, bucket, detail } = r;
              if (detail !== undefined)
                return (
                  <div className={s.nested}>
                    <Result query={children[detail]} inline permission="bucket:read">
                      {() => <small>No buckets.</small>}
                    </Result>
                  </div>
                );
              const shown = expanded.includes(project.id);
              return (
                <div className={"stack tight " + (bucket ? s.nested : "")}>
                  <div className="row">
                    {!bucket && (
                      <Button
                        size="sm"
                        variant="quiet"
                        tip={(shown ? "Collapse " : "Expand ") + project.name}
                        aria-expanded={shown}
                        icon={shown ? "arrow-down4" : "arrow-right4"}
                        onPress={() => open(r)}
                      />
                    )}
                    <div className="row wrap">
                      <Name wrap value={bucket?.name ?? project.name} />
                      {bucket?.attachment && <Tag>Attached</Tag>}
                    </div>
                  </div>
                  <div className={bucket ? s.details : s.indented}>
                    <div className={s.mobile}>Storage{figure(r, "bytes")}</div>
                    {shown && !bucket?.attachment && (
                      <>
                        <div className={s.mobile}>Objects{figure(r, "objects")}</div>
                        <small>Held by uploads {bytes((bucket ?? project).reserved_bytes)}</small>
                      </>
                    )}
                  </div>
                </div>
              );
            },
          },
          { label: "Storage", width: "28%", hide: "phone", render: (r) => figure(r, "bytes") },
          { label: "Objects", width: "25%", hide: "phone", render: (r) => figure(r, "objects") },
          {
            label: "Held by uploads",
            hide: "tablet",
            width: "16%",
            render: (r) =>
              r.detail === undefined && !r.bucket?.attachment
                ? bytes((r.bucket ?? r.project).reserved_bytes)
                : null,
          },
        ]}
        actions={(r) => {
          if (r.detail !== undefined) return [];
          const perms = access.data?.find((p) => p.id === r.project.id)?.permissions ?? member.permissions;
          return [
            !!r.bucket && { label: "Open bucket", icon: "folder-open", run: () => open(r) },
            !!r.bucket &&
              !r.bucket.attachment &&
              perms.includes("object:write") && {
                label: "Unfinished uploads",
                icon: "clock",
                run: () => go(path(r) + "?uploads=1"),
              },
            canChange(member) &&
              !r.bucket?.attachment &&
              (!r.bucket || perms.includes("bucket:update")) && {
                label: "Change quotas",
                icon: "edit-2",
                disabled: !online,
                reason: online ? undefined : "Connection lost.",
                run: () => {
                  void refresh(directory(org) + "/usage");
                  edit(r);
                },
              },
          ];
        }}
      />
    </div>
  );
}
