import { useRestricted } from "../restricted/query";
import { Table } from "@parcel/ui/table";
import { useEffect, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useMutation } from "@tanstack/react-query";
import {
  Actions,
  Button,
  Check,
  Choose,
  Empty,
  Field,
  Form,
  Meter,
  Name,
  Notice,
  Panel,
  Segments,
  Status,
  Tile,
  Time,
  bytes,
  byteUnits,
  exactUnit,
} from "@parcel/ui";
import {
  ApiError,
  api,
  buckets as listBuckets,
  refresh,
  useSubmission,
  useCollection,
  useOnline,
  useSharing,
  type Bucket,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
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
export function Usage({ bucket: b }: { bucket: Bucket }) {
  const label =
    bytes(b.used_bytes) +
    " used, " +
    bytes(b.reserved_bytes) +
    " reserved" +
    (b.quota_bytes ? " of " + bytes(b.quota_bytes) : "");
  return (
    <div className={s.usage} title={label}>
      <span>
        {bytes(b.used_bytes)}
        {b.quota_bytes && <span className="wide"> / {bytes(b.quota_bytes)}</span>}
      </span>
      {b.quota_bytes && (
        <Meter label={label} max={b.quota_bytes} value={b.used_bytes} held={b.reserved_bytes} />
      )}
    </div>
  );
}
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
                <span className="phone truncate" title={b.name}>
                  {b.name}
                </span>
                <span className="wide grow">
                  <Name value={b.name} />
                </span>
              </Link>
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
                <small className="phone">{b.object_count.toLocaleString()} objects</small>
              )}
            </div>
          ),
        },
        {
          label: "Visibility",
          width: "7rem",
          sort: (b) => b.visibility,
          render: (b) => <Visibility bucket={b} cell />,
        },
        {
          label: "Objects",
          width: "13%",
          numeric: true,
          hide: "phone",
          sort: (b) => b.object_count,
          render: (b) => b.object_count.toLocaleString(),
        },
        {
          label: "Storage",
          width: "24%",
          numeric: true,
          sort: (b) => b.used_bytes,
          render: (b) => <Usage bucket={b} />,
        },
        {
          label: "Created",
          width: "15%",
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
  const path = w.base + "/buckets";
  const query = useCollection(listBuckets(w.org, w.project.id));
  const { search, go } = usePage();
  const [dialog, open] = useState<{ mode: "create" | "edit" | "delete"; b?: Bucket } | undefined>(
    search.has("create") && w.can("bucket:create") ? { mode: "create" } : undefined,
  );
  const online = useOnline();
  const q = search.get("q") ?? "";
  const close = () => {
    open(undefined);
    if (search.has("create")) void go(w.root + "/storage", true);
  };
  const b = dialog?.b;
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
          <Panel title={`Bucket "${b.name}" is not empty`} close={close}>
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
            title={`Delete bucket "${b.name}"?`}
            action="Delete bucket"
            run={async () => {
              await api.DELETE("/orgs/{org}/projects/{project}/buckets/{bucket}", {
                params: { path: { org: w.org, project: w.project.id, bucket: b.id } },
              });
              await refresh(path);
            }}
          >
            This permanently removes the empty bucket and aborts any unfinished uploads.
          </Confirm>
        )
      ) : (
        dialog && <BucketForm w={w} bucket={b} close={close} />
      )}
    </>
  );
}
function BucketForm({ w, bucket: b, close }: { w: Workspace; bucket?: Bucket; close: () => void }) {
  const online = useOnline();
  const closed = useSharing()?.public_links === false && b?.visibility !== "public";
  const [visibility, set] = useState<string>(b?.visibility ?? "private");
  const [acknowledged, ack] = useState(false);
  useEffect(() => {
    if (closed) {
      set("private");
      ack(false);
    }
  }, [closed]);
  const [name, rename] = useState(b?.name ?? "");
  const [unit, change] = useState(b?.quota_bytes ? byteUnits[exactUnit(b.quota_bytes)] : "GiB");
  const factor = 1024 ** byteUnits.indexOf(unit);
  const [amount, limit] = useState(b?.quota_bytes ? String(b.quota_bytes / factor) : "");
  const expose = visibility === "public" && b?.visibility !== "public";
  const quota = amount ? Number(amount) * factor : null;
  const invalid = quota !== null && (!Number.isSafeInteger(quota) || quota < 1);
  const invalidName = name.length > 0 && !/^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/.test(name);
  const submit = useSubmission<Schema["CreateBucketRequest"]>();
  const mutation = useMutation({
    mutationFn: async () => {
      const path = { org: w.org, project: w.project.id };
      const body = { visibility: visibility as Schema["Visibility"], quota_bytes: quota };
      if (b)
        await api.PATCH("/orgs/{org}/projects/{project}/buckets/{bucket}", {
          params: { path: { ...path, bucket: b.id } },
          body: { ...body, expected_quota_bytes: b.quota_bytes },
        });
      else
        await api.POST("/orgs/{org}/projects/{project}/buckets", {
          params: { path },
          ...submit({ name, ...body }),
        });
      await refresh(w.base + "/buckets");
      close();
    },
  });
  const blocked =
    mutation.error instanceof ApiError && mutation.error.problem.code === "public_exposure_blocked";
  if (b && blocked)
    return (
      <Panel title={`Edit bucket "${b.name}"`} close={close}>
        <p role="status">
          Not changed. The operator of this instance does not allow public buckets at the moment. The bucket
          stays private.
        </p>
        <div className="actions">
          <Button onPress={close}>Close</Button>
        </div>
      </Panel>
    );
  return (
    <Panel title={b ? `Edit bucket "${b.name}"` : "Create bucket"} close={close} locked={mutation.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          mutation.mutate();
        }}
      >
        {!b && (
          <Field
            label="Bucket name"
            spellCheck="false"
            name="name"
            value={name}
            onChange={rename}
            mono
            isRequired
            autoFocus
            minLength={3}
            maxLength={63}
            hint="Use 3–63 lowercase letters, numbers or hyphens. Start and end with a letter or number."
          />
        )}
        <div className="stack tight">
          <small>Visibility</small>
          <Segments
            label="Visibility"
            value={visibility}
            onChange={(v) => {
              mutation.reset();
              set(v);
              ack(false);
            }}
            options={[
              { id: "private", label: "Private" },
              {
                id: "public",
                label: "Public",
                disabled: closed,
                descriptionId: closed ? "public-reason" : undefined,
              },
            ]}
          />
          {(closed || blocked) && (
            <p role="status" id="public-reason">
              The operator of this instance does not allow public buckets at the moment.
              {!b &&
                (blocked
                  ? " Create it as private. You can make it public later."
                  : " You can make this bucket public later.")}
            </p>
          )}
        </div>
        {expose && !closed && (
          <Notice tone="caution">
            <Check isSelected={acknowledged} onChange={ack}>
              I understand that anyone with an object’s URL can read it.
            </Check>
          </Notice>
        )}
        <div className="row">
          <div className="grow">
            <Field
              label="Storage quota (optional)"
              name="quota_bytes"
              inputMode="decimal"
              value={amount}
              onChange={limit}
              placeholder="Unlimited"
            />
          </div>
          <Choose
            label="Unit"
            options={byteUnits.map((id) => ({ id, label: id }))}
            value={unit}
            onChange={change}
          />
        </div>
        {invalidName && (
          <Notice>
            Use a lowercase name with 3–63 characters, beginning and ending with a letter or number.
          </Notice>
        )}
        {invalid && <Notice>Enter a positive size in whole bytes or leave the quota empty.</Notice>}
        {!blocked && <Failure error={mutation.error} permission={b ? "bucket:update" : "bucket:create"} />}
        <div className="actions">
          <Button onPress={close} isDisabled={mutation.isPending}>
            Cancel
          </Button>
          <Button
            variant="primary"
            type="submit"
            isDisabled={!online || invalid || invalidName || (expose && (closed || !acknowledged))}
            pending={mutation.isPending}
          >
            {b ? "Save changes" : "Create bucket"}
          </Button>
        </div>
      </Form>
    </Panel>
  );
}
