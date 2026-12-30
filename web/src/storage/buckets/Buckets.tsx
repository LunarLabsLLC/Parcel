import { useRestricted } from "../restricted/query";
import { Table } from "@parcel/ui/table";
import { lazy, Suspense, useState } from "react";
import { Link } from "@tanstack/react-router";
import { facts } from "../../quotas/limits";
import { Figure } from "../../quotas/Figure";
import { useReached } from "../../quotas/Reached";
import { canChange } from "../../quotas/queries";
import { directory } from "../../organization/data";
import { Actions, Loading, Button, Empty, Name, Notice, Panel, Status, Tile, Time, bytes } from "@parcel/ui";
import {
  api,
  buckets as listBuckets,
  refresh,
  useCollection,
  useOnline,
  type Bucket,
} from "../../api/client";
import { Result } from "../../api/Feedback";
import { usePage, type Workspace } from "../../shell/location";
import { Header } from "../../shell/Header";
import s from "./Buckets.module.css";
import { Filter, Clear, Confirm } from "../../shell/List";

export function LinksClosed() {
  return (
    <Status tone="caution" icon="warning">
      Links closed
    </Status>
  );
}
export function Visibility({ bucket: b, cell }: { bucket: Bucket; cell?: boolean }) {
  return b.visibility === "private" ? (
    <Status icon="lock">Private</Status>
  ) : (
    <span className={cell ? "stack tight " + s.visibility : "row " + s.badges}>
      <Status icon="global" tone="info">
        Public
      </Status>
      {!b.public_base_url && <LinksClosed />}
    </span>
  );
}
const BucketForm = lazy(() => import("./BucketForm"));
export function BucketTable({
  w,
  rows,
  options,
}: {
  w: Workspace;
  rows: Bucket[];
  options?: (b: Bucket, mode: "edit" | "delete") => void;
}) {
  const { go } = usePage();
  const online = useOnline();
  const [expanded, expand] = useState<string>();
  const link = (b: Bucket) => w.root + "/storage/" + b.name;
  return (
    <Table
      label="Buckets"
      rows={rows}
      id={(r) => r.id}
      open={(b) => go(link(b))}
      columns={[
        {
          label: "Name",
          sort: (b) => b.name,
          render: (b) => (
            <div className={s.name}>
              <Link to={link(b)} className="row">
                <span className="wide">
                  <Tile icon="folder-2" tone="blue" />
                </span>
                <Name value={b.name} wrap />
              </Link>
              <span className="phone">
                <Visibility bucket={b} cell />
              </span>
              <Button
                className="phone"
                size="sm"
                variant="quiet"
                aria-expanded={expanded === b.id}
                tip={"Object count for " + b.name}
                icon={expanded === b.id ? "arrow-up3" : "arrow-down4"}
                onPress={() => expand(expanded === b.id ? undefined : b.id)}
              />
              {expanded === b.id && (
                <div className="phone small">
                  Objects{b.attachment ? " · Not counted" : <Figure use={b} kind="objects" />}
                </div>
              )}
            </div>
          ),
        },
        {
          label: "Visibility",
          hide: "phone",
          width: "7rem",
          sort: (b) => b.visibility,
          render: (b) => <Visibility bucket={b} cell />,
        },
        {
          label: "Objects",
          width: "19%",
          numeric: true,
          hide: "phone",
          sort: (b) => b.object_count + b.reserved_objects,
          render: (b) => (b.attachment ? "Not counted" : <Figure use={b} kind="objects" />),
        },
        {
          label: "Storage",
          width: "20%",
          numeric: true,
          sort: (b) => facts(b, "bytes").count,
          render: (b) =>
            b.attachment ? (
              <span>
                {bytes(b.used_bytes)} <span className={s.excluded}>Not counted</span>
              </span>
            ) : (
              <Figure use={b} kind="bytes" />
            ),
        },
        {
          label: "Created",
          width: "13%",
          hide: "tablet",
          sort: (b) => b.created_at,
          render: (b) => <Time day value={b.created_at} />,
        },
        {
          label: "Actions",
          width: "4rem",
          render: (b) =>
            options ? (
              <Actions
                label={"Actions for " + b.name}
                items={[
                  { icon: "folder-open", label: "Open bucket", run: () => go(link(b)) },
                  w.can("bucket:update") && {
                    icon: "edit-2",
                    label: "Edit bucket",
                    run: () => options(b, "edit"),
                    disabled: !online,
                  },
                  w.can("bucket:delete") && {
                    icon: "trash",
                    label: "Delete bucket",
                    run: () => options(b, "delete"),
                    danger: true,
                    disabled: !online,
                  },
                ]}
              />
            ) : (
              <Button
                variant="quiet"
                icon="arrow-right3"
                tip={"Open " + b.name}
                onPress={() => go(link(b))}
              />
            ),
        },
      ]}
    />
  );
}
export function Buckets({ w }: { w: Workspace }) {
  const restrictions = useRestricted(w);
  const query = useCollection(listBuckets(w.org, w.project.id));
  const { search, go } = usePage();
  const full = useReached(w);
  const edit =
    canChange(w.member) && w.can("bucket:update")
      ? query.data?.find((b) => b.id === search.get("edit"))
      : undefined;
  const [dialog, open] = useState<{ mode: "create" | "edit" | "delete"; b?: Bucket } | undefined>(
    search.has("create") && w.can("bucket:create") ? { mode: "create" } : undefined,
  );
  const online = useOnline();
  const q = search.get("q") ?? "";
  const close = () => {
    open(undefined);
    if (search.has("create") || edit) void go(w.root + "/storage", true);
  };
  const b = dialog?.b ?? edit;
  const create = w.can("bucket:create") ? (
    <Button
      variant="primary"
      data-create-bucket
      icon="add"
      onPress={() => open({ mode: "create" })}
      isDisabled={!online}
    >
      Create bucket
    </Button>
  ) : null;
  return (
    <>
      {!!query.data?.length && <Header>{create}</Header>}
      {full && <div style={{ margin: "var(--pc-space-2) var(--pc-gutter)" }}>{full.notice}</div>}
      {!!restrictions.data?.data.length && !restrictions.error && (
        <div style={{ margin: "var(--pc-space-4) var(--pc-gutter) 0" }}>
          <Notice tone="caution">
            The operator has restricted objects in this project.{" "}
            <Link to={w.root + "/storage/-/restricted"}>View restricted objects</Link>
          </Notice>
        </div>
      )}
      <Result query={query} permission="bucket:read">
        {(buckets) => {
          const rows = buckets.filter((b) => b.name.includes(q.toLowerCase()));
          if (!buckets.length)
            return (
              <Empty title="No buckets" icon="folder-2" action={create}>
                Buckets group objects that share an access policy and storage limit.
              </Empty>
            );
          return (
            <>
              <div className="toolbar between">
                <Filter label="Filter buckets" />
                <Button
                  variant="quiet"
                  icon="refresh-arrow"
                  tip="Refresh buckets"
                  onPress={() => query.refetch()}
                />
              </div>
              <div className="table-scroll">
                {rows.length ? (
                  <BucketTable w={w} rows={rows} options={(b, mode) => open({ mode, b })} />
                ) : (
                  <Clear noun="buckets" />
                )}
              </div>
              <div className="status">
                <span>
                  {rows.length} {rows.length === 1 ? "bucket" : "buckets"}
                </span>
                <span>{bytes(rows.reduce((sum, b) => sum + b.used_bytes, 0))} stored</span>
              </div>
            </>
          );
        }}
      </Result>
      {dialog?.mode === "delete" && b ? (
        b.object_count ? (
          <Panel title={`Bucket “${b.name}” is not empty`} close={close}>
            <p>
              Delete the {b.object_count} objects ({bytes(b.used_bytes)}) before deleting this bucket.
            </p>
            <div className="actions">
              <Button variant="primary" onPress={() => go(w.root + "/storage/" + b.name)}>
                Open bucket
              </Button>
            </div>
          </Panel>
        ) : (
          <Confirm
            close={close}
            title={`Delete bucket “${b.name}”?`}
            action="Delete bucket"
            run={async () => {
              await api.DELETE("/orgs/{org}/projects/{project}/buckets/{bucket}", {
                params: { path: { org: w.org, project: w.project.id, bucket: b.id } },
              });
              await refresh(directory(w.org) + "/", "/me");
            }}
          >
            This permanently removes the empty bucket and aborts any unfinished uploads.
          </Confirm>
        )
      ) : (
        (dialog || edit) && (
          <Suspense fallback={<Loading />}>
            <BucketForm w={w} bucket={b} close={close} />
          </Suspense>
        )
      )}
    </>
  );
}
