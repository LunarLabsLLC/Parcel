import { useReached } from "../../quotas/Reached";
import { Link } from "@tanstack/react-router";
import { fileTile, hasStatus, ObjectState } from "../object/State";
import { Table } from "@parcel/ui/table";
import { lazy, Suspense, useEffect, useState, type DragEvent } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Actions,
  Button,
  Segments,
  Empty,
  Field,
  FileTrigger,
  Form,
  Icon,
  Inspector,
  Name,
  Notice,
  Tile,
  Time,
  bytes,
  copyText,
  visibleName,
  type Action,
} from "@parcel/ui";
import { ApiError, api, useConfig, useGet, useOnline, type Bucket, type Stored } from "../../api/client";
import { AskOperator, Result } from "../../api/Feedback";
import { useKeys, usePage, type Workspace } from "../../shell/location";
import { Header } from "../../shell/Header";
import { Clear, Filter } from "../../shell/List";
import { usePreferences } from "../../account/preferences";
import { dropped as readDrop } from "../../transfers/drop";
import { useTransfers } from "../../transfers/Transfers";
import { shareScope } from "../../sharing/links/Count";
import { signMethods } from "../../sharing/model";
import { useRules } from "../../sharing/rules";
import { Details, Edit, download, restriction } from "../object/Details";
import { Visibility } from "../buckets/Buckets";
import { Media } from "../preview/media";
import { Deletion } from "./Deletion";
import { Unfinished } from "./Unfinished";
import s from "./Browser.module.css";
import { Grid, type Row } from "./Grid";
const Sign = lazy(() => import("../object/Sign"));
const ShareEditor = lazy(() => import("../../sharing/links/Editor"));
export function Browser({ w, name }: { w: Workspace; name: string }) {
  const query = useGet(w.base + "/buckets/" + encodeURIComponent(name), (signal) =>
    api.GET("/orgs/{org}/projects/{project}/buckets/{bucket}", {
      params: { path: { org: w.org, project: w.project.id, bucket: name } },
      signal,
    }),
  );
  return (
    <Result query={query} permission="bucket:read">
      {(b) => <Folder w={w} b={b} />}
    </Result>
  );
}
async function list(
  path: { org: string; project: string; bucket: string },
  prefix: string,
  cursor: string,
  signal: AbortSignal,
) {
  const firstPage = !cursor;
  const rows: Row[] = [];
  const page = (
    await api.GET("/orgs/{org}/projects/{project}/buckets/{bucket}/objects", {
      params: { path, query: { prefix, delimiter: "/", limit: 1000, cursor: cursor || undefined } },
      signal,
    })
  ).data!;
  rows.push(...page.prefixes.map((key) => ({ key })), ...page.data.map((item) => ({ key: item.key, item })));
  cursor = page.next_cursor ?? "";
  if (firstPage && !cursor) {
    rows.sort((a, b) => Number(!!a.item) - Number(!!b.item));
  } else {
    rows.sort((a, b) => {
      let i = 0;
      for (const character of a.key) {
        const delta = character.codePointAt(0)! - (b.key.codePointAt(i) ?? -1);
        if (delta) return delta;
        i += character.length;
      }
      return i - b.key.length;
    });
  }
  return { rows, cursor };
}
export function Folder({ w, b }: { w: Workspace; b: Bucket }) {
  const { search, update } = usePage();
  const base = w.base + "/buckets/" + b.id;
  const prefix = search.get("prefix") ?? "";
  const filter = search.get("q") ?? "";
  const cursor = search.get("cursor") ?? "";
  const object = search.get("object");
  const [editing, pathEdit] = useState(search.has("edit"));
  const [selected, select] = useState(new Set<string>());
  const [mode, set] = useState<"edit" | "sign" | "share" | "uploads" | undefined>(
    search.has("uploads") ? "uploads" : search.has("share") && w.can("shares.create") ? "share" : undefined,
  );
  const [targets, remove] = useState<Stored[]>();
  const [dropped, highlight] = useState<string>();
  const [copied, announce] = useState("");
  const [failure, fail] = useState("");
  const viewKey = "parcel.view." + b.id;
  const grid = (search.get("view") ?? localStorage.getItem(viewKey)) === "grid";
  const [showETag, toggle] = useState(false);
  const prefs = usePreferences();
  const transfers = useTransfers();
  const online = useOnline();
  const quota = useReached(w, b);
  const full = !!quota;
  const { download: canSign, upload: canUpload } = signMethods(w);
  const rules = useRules(w, false, canSign, b.id);
  const signedOff = rules.data?.require_revocable_links;
  const canDelete = w.can("object:delete");
  const path = { org: w.org, project: w.project.id, bucket: b.id };
  const first = useQuery({
    queryKey: [base + "/objects", prefix, "", ""],
    queryFn: ({ signal }) => list(path, prefix, "", signal),
  });
  const large = !!(cursor || first.data?.cursor);
  const start = large ? filter : "";
  const page = useQuery({
    queryKey: [base + "/objects", prefix, start, cursor],
    queryFn: ({ signal }) => list(path, prefix + start, cursor, signal),
    enabled: !!(start || cursor),
  });
  const query = start || cursor ? page : first;
  const empty = !cursor && !filter && !start && first.data?.rows.length === 0;
  const rows = (query.data?.rows ?? []).filter(
    (r) => large || r.key.slice(prefix.length).toLowerCase().includes(filter.toLowerCase()),
  );
  const moderated = rows.some((r) => r.item && hasStatus(r.item));
  const chosen = rows.flatMap((r) => (r.item && selected.has(r.key) ? [r.item] : []));
  const blocked = chosen.every((item) => item.moderation_state === "quarantined");
  const listed = rows.find((r) => r.key === object)?.item;
  const detail = useGet(
    base + "/objects/metadata?" + object,
    (signal) =>
      api.GET("/orgs/{org}/projects/{project}/buckets/{bucket}/objects/metadata", {
        params: { path, query: { key: object! } },
        signal,
      }),
    !!object && !listed && query.isSuccess,
  );
  const current = listed ?? (object && query.isSuccess && !detail.error ? detail.data : undefined);
  const config = useConfig();
  const destination = {
    base,
    buckets: w.base + "/buckets",
    organization: w.member.organization.name,
    project: w.project.name,
    path,
    bucket: b.name,
    prefix,
    shareScope: shareScope(w),
    maxBody: config.data?.max_upload_bytes ?? 16 * 1024 ** 2,
  };
  function move(next: string) {
    select(new Set());
    pathEdit(false);
    void update({ prefix: next, object: undefined, q: undefined, edit: undefined, cursor: undefined }, false);
  }
  function inspect(key?: string) {
    void update(
      { object: key, preview: undefined },
      !key || !!object || matchMedia("(min-width: 48rem)").matches,
    );
  }
  function choose(keys: Set<string>) {
    select(keys);
    if (matchMedia("(min-width: 64rem)").matches) inspect(keys.size === 1 ? [...keys][0] : undefined);
  }
  function add(files: File[], dest = prefix) {
    if (canUpload && online && !full)
      transfers.add(
        { ...destination, prefix: dest },
        files.map((file) => ({ file, path: file.webkitRelativePath || file.name })),
      );
  }
  async function drop(e: DragEvent, dest = prefix) {
    e.preventDefault();
    e.stopPropagation();
    highlight(undefined);
    if (!canUpload || !online || full) return;
    fail("");
    try {
      const files = await readDrop(e.dataTransfer);
      await transfers.add({ ...destination, prefix: dest }, files);
    } catch (error) {
      fail((error as Error).message);
    }
  }
  function drag(e: DragEvent, dest = prefix) {
    e.preventDefault();
    e.stopPropagation();
    if (!canUpload || !online || full || !e.dataTransfer.types.includes("Files")) return;
    highlight(dest);
  }
  function dropTarget(key: string) {
    return {
      onDrop: (event: DragEvent) => drop(event, key),
      onDragOver: (event: DragEvent) => drag(event, key),
      onDragLeave: (event: DragEvent) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node)) highlight(undefined);
      },
    };
  }
  async function copy(value: string) {
    try {
      await copyText(value);
      announce("Copied");
      setTimeout(() => announce(""), 1500);
    } catch {
      fail("Copy failed. Open details to select the value.");
    }
  }
  const scope = JSON.stringify([prefix, filter, cursor]);
  const [lastScope, setScope] = useState(scope);
  if (lastScope !== scope) {
    setScope(scope);
    select(new Set());
  }
  useEffect(() => {
    const paste = (e: ClipboardEvent) => {
      if (
        e.clipboardData?.files.length &&
        !document.querySelector('[role="dialog"]') &&
        !(e.target instanceof HTMLInputElement)
      )
        add([...e.clipboardData.files]);
    };
    document.addEventListener("paste", paste);
    return () => document.removeEventListener("paste", paste);
  });
  useKeys(
    {
      Escape: () => (selected.size ? choose(new Set()) : inspect()),
      Delete: () => {
        if (chosen.length && canDelete && !blocked && online) remove(chosen);
      },
      u: () => document.querySelector<HTMLButtonElement>("[data-upload]")?.click(),
      "]": () => inspect(object ? undefined : chosen[0]?.key),
    },
    !prefs.shortcuts,
  );
  const close = () => {
    set(undefined);
    if (search.has("uploads") || search.has("share")) void update({ uploads: undefined, share: undefined });
  };
  const action = (item: Stored, value: "sign" | "edit" | "share") => {
    inspect(item.key);
    set(value);
  };
  function rowActions({ key, item }: Row): (Action | false)[] {
    if (item && selected.has(key) && chosen.length > 1)
      return [
        { label: "Clear selection", icon: "minus-circle", run: () => choose(new Set()) },
        canDelete && {
          label: "Delete selected",
          icon: "trash",
          danger: true,
          disabled: !online || blocked,
          run: () => remove(chosen),
        },
      ];
    if (!item)
      return [
        { label: "Open folder", icon: "folder-open", run: () => move(key) },
        { label: "Copy prefix", icon: "copy", run: () => copy(key) },
      ];
    const quarantined = item.moderation_state === "quarantined";
    const reason = restriction(item);
    return [
      { label: "Open details", icon: "info-circle", run: () => inspect(key) },
      {
        label: "Download",
        icon: "import-arrow",
        run: () => download(base, item),
        disabled: !online || quarantined,
        reason: quarantined ? reason : undefined,
      },
      { label: "Copy key", icon: "copy", run: () => copy(key) },
      (b.visibility === "public" || !!item.public_url) && {
        label: "Copy public URL",
        icon: "link-2",
        disabled: !!reason || !item.public_url,
        reason: reason ?? (!item.public_url ? "No public link at the moment." : undefined),
        run: () => copy(item.public_url!),
      },
      canSign && {
        label: "Create share link",
        icon: "link-2",
        run: () => action(item, "share"),
        disabled:
          !online || !!reason || rules.data?.off || config.data?.public_sharing.signed_links === false,
        reason:
          reason ??
          (config.data?.public_sharing.signed_links === false
            ? "Share links are closed."
            : rules.data?.off
              ? "Share links are turned off in " + w.project.name + "."
              : undefined),
      },
      (canSign || canUpload) && {
        label: "Create signed URL",
        icon: "link-2",
        run: () => action(item, "sign"),
        disabled: !online || !!reason || signedOff,
        reason: reason ?? (signedOff ? "Signed URLs are not allowed in " + w.project.name + "." : undefined),
      },
      canUpload && {
        label: "Edit metadata",
        icon: "edit-2",
        run: () => action(item, "edit"),
        disabled: !online || quarantined,
        reason: quarantined ? reason : undefined,
      },
      canDelete && {
        label: "Delete object",
        icon: "trash",
        run: () => remove([item]),
        danger: true,
        disabled: !online || quarantined,
        reason: quarantined ? reason : undefined,
      },
    ];
  }
  const open = (r: Row) => (r.item ? inspect(r.key) : move(r.key));
  const upload = canUpload && (
    <FileTrigger allowsMultiple onSelect={(f) => f && add(Array.from(f))}>
      <Button
        variant="primary"
        data-upload
        tip={quota?.reason}
        icon="export-arrow"
        isDisabled={!online || full}
      >
        Upload
      </Button>
    </FileTrigger>
  );
  const target = current && { w, b, base, item: current, close };
  const sort = <T,>(f: (r: Row) => T) => (large ? undefined : f);
  if (
    search.get("preview") === "pdf" &&
    current?.content_type.split(";")[0] === "application/pdf" &&
    current.moderation_state !== "quarantined"
  )
    return (
      <>
        <div className="toolbar">
          <Name code value={current.key} />
          <Button onPress={() => update({ preview: undefined })}>Object details</Button>
        </div>
        <Media path={path} item={current} tile={fileTile(current)} expanded />
      </>
    );
  return (
    <>
      <Header besideTitle>
        <Visibility bucket={b} />
      </Header>
      <Header>
        {!empty && <div className="wide">{upload}</div>}
        {canUpload && (
          <Actions
            label="Bucket actions"
            items={[{ label: "Unfinished uploads", icon: "clock", run: () => set("uploads") }]}
          />
        )}
      </Header>
      {b.visibility === "public" && !b.public_base_url && (
        <div style={{ margin: "var(--pc-space-2) var(--pc-gutter)" }}>
          <Notice tone="caution">
            <div className="stack tight">
              <p>
                The public links of this bucket are closed. The operator of this instance does not allow
                public buckets at the moment. Members can still work with its objects here.
              </p>
              <AskOperator />
            </div>
          </Notice>
        </div>
      )}
      {quota && <div style={{ margin: "var(--pc-space-2) var(--pc-gutter)" }}>{quota.notice}</div>}
      {failure && <Notice>{failure}</Notice>}
      <div className={s.layout}>
        <div className={s.list} {...dropTarget(prefix)} data-drag={dropped !== undefined || undefined}>
          {dropped !== undefined && (
            <div className={s.drop}>
              <Notice tone="info">
                Drop to upload to {b.name}/{visibleName(dropped)}
              </Notice>
            </div>
          )}
          <div className={s.path}>
            {editing ? (
              <Form
                className="row grow"
                onSubmit={(e) => {
                  e.preventDefault();
                  const key = String(new FormData(e.currentTarget).get("prefix") || "");
                  move(key && !key.endsWith("/") ? key + "/" : key);
                }}
              >
                <div className="grow">
                  <Field
                    label="Prefix"
                    hiddenLabel
                    name="prefix"
                    placeholder="Folder path…"
                    mono
                    autoFocus
                    defaultValue={prefix}
                  />
                </div>
                <Button type="submit">Go</Button>
                <Button variant="quiet" onPress={() => pathEdit(false)}>
                  Cancel
                </Button>
              </Form>
            ) : (
              <>
                <div className={s.crumbs}>
                  <span {...dropTarget("")}>
                    <Button variant="quiet" size="sm" icon="folder-2" onPress={() => move("")}>
                      {b.name}
                    </Button>
                  </span>
                  {prefix
                    .split("/")
                    .slice(0, -1)
                    .map((segment, i, all) => {
                      const dest = all.slice(0, i + 1).join("/") + "/";
                      return (
                        <span className="row tight" key={dest} {...dropTarget(dest)}>
                          <Icon name="arrow-right4" />
                          <Button variant="quiet" size="sm" onPress={() => move(dest)}>
                            {visibleName(segment) || "/"}
                          </Button>
                        </span>
                      );
                    })}
                </div>
                <Button
                  icon="edit-2"
                  data-edit-path
                  tip="Edit path"
                  variant="quiet"
                  size="sm"
                  onPress={() => pathEdit(true)}
                />
              </>
            )}
          </div>
          {!empty &&
            (chosen.length ? (
              <div className="toolbar">
                <b>{chosen.length} selected</b>
                <small className="grow">{bytes(chosen.reduce((sum, r) => sum + r.size, 0))}</small>
                <Button variant="quiet" onPress={() => choose(new Set())}>
                  Clear
                </Button>
                {canDelete && (
                  <Button
                    variant="danger"
                    isDisabled={!online || blocked}
                    onPress={() => remove(chosen)}
                    icon="trash"
                  >
                    Delete
                  </Button>
                )}
              </div>
            ) : (
              <div className="toolbar">
                <Filter
                  key={prefix}
                  debounce={large || first.isPending}
                  label={large ? "Names starting with" : "Filter this folder"}
                />
                <span className="grow wide" />
                {!grid && (
                  <div className="wide">
                    <Actions
                      label="Columns"
                      items={[
                        {
                          label: showETag ? "Hide ETag" : "Show ETag",
                          icon: showETag ? "tick" : "add",
                          run: () => toggle(!showETag),
                        },
                      ]}
                    >
                      <Button size="sm" variant="quiet" icon="row-vertical">
                        Columns
                      </Button>
                    </Actions>
                  </div>
                )}
                <Segments
                  label="View"
                  value={grid ? "grid" : "list"}
                  options={[
                    { id: "list", label: "List view", icon: "row-vertical" },
                    { id: "grid", label: "Grid view", icon: "grid-2" },
                  ]}
                  onChange={(value) => {
                    localStorage.setItem(viewKey, value);
                    update({ view: value });
                  }}
                />
                <Button
                  tip="Refresh objects"
                  icon="refresh-arrow"
                  variant="quiet"
                  onPress={() => query.refetch()}
                />
              </div>
            ))}
          <Result query={query} permission="object:read">
            {(data) => (
              <>
                <div className="table-scroll" data-moderated={moderated || undefined}>
                  {rows.length ? (
                    grid ? (
                      <Grid
                        moderated={moderated}
                        rows={rows}
                        path={path}
                        prefix={prefix}
                        selected={selected}
                        choose={canDelete ? choose : undefined}
                        open={open}
                        actions={rowActions}
                        dropTarget={dropTarget}
                      />
                    ) : (
                      <Table
                        label="Objects"
                        virtual
                        rows={rows}
                        id={(r) => r.key}
                        open={open}
                        selection={canDelete ? selected : undefined}
                        select={canDelete ? choose : undefined}
                        disabled={rows.filter((r) => !r.item).map((r) => r.key)}
                        actions={rowActions}
                        columns={[
                          {
                            label: "Name",
                            sort: sort((r) => (r.item ? "1" : "0") + r.key),
                            render: (r) => (
                              <div className="row" {...(!r.item && dropTarget(r.key))}>
                                {r.item ? fileTile(r.item) : <Tile icon="folder-2" />}
                                <Button
                                  size="sm"
                                  className={s.name}
                                  aria-label={visibleName(r.key.slice(prefix.length) || r.key)}
                                  variant="quiet"
                                  onPress={() => open(r)}
                                >
                                  <Name code value={r.key.slice(prefix.length) || r.key} />
                                </Button>
                                {r.item && <ObjectState item={r.item} />}
                              </div>
                            ),
                          },
                          {
                            label: "Size",
                            hide: moderated ? "phone" : undefined,
                            numeric: true,
                            width: "6.25rem",
                            sort: sort((r) => r.item?.size ?? -1),
                            render: (r) =>
                              r.item ? <span title={r.item.size + " bytes"}>{bytes(r.item.size)}</span> : "–",
                          },
                          {
                            label: "Type",
                            width: "11.0rem",
                            hide: "phone",
                            sort: sort((r) => r.item?.content_type ?? ""),
                            render: (r) => (
                              <div className="truncate" title={r.item?.content_type}>
                                {r.item?.content_type ?? "Folder"}
                              </div>
                            ),
                          },
                          {
                            label: "Modified",
                            width: "7.0rem",
                            hide: "phone",
                            sort: sort((r) => r.item?.updated_at ?? ""),
                            render: (r) => (r.item ? <Time value={r.item.updated_at} /> : "–"),
                          },
                          ...(showETag
                            ? [
                                {
                                  label: "ETag",
                                  hide: "tablet" as const,
                                  width: "8.75rem",
                                  render: (r: Row) => <Name code value={r.item?.etag ?? "–"} />,
                                },
                              ]
                            : []),
                        ]}
                      />
                    )
                  ) : filter || start ? (
                    <Clear noun="objects" />
                  ) : (
                    <Empty icon="folder-2" title="No objects" action={upload}>
                      {canUpload && !full
                        ? "Drop files here or choose files to upload."
                        : "Uploaded objects will appear here."}
                    </Empty>
                  )}
                </div>
                {!empty && (
                  <div className="status">
                    <span>{copied || rows.length + " loaded"}</span>
                    <span className="sr" role="status">
                      {copied}
                    </span>
                    {cursor && (
                      <Button
                        size="sm"
                        variant="quiet"
                        onPress={() => update({ cursor: undefined, object: undefined })}
                      >
                        First page
                      </Button>
                    )}
                    {data.cursor && (
                      <Button
                        size="sm"
                        variant="quiet"
                        onPress={() => update({ cursor: data.cursor, object: undefined }, false)}
                      >
                        Load next page
                      </Button>
                    )}
                    <div className="phone">{upload}</div>
                  </div>
                )}
              </>
            )}
          </Result>
        </div>
        {object && !listed && query.isSuccess && !targets && !current && (
          <Inspector title={visibleName(object)} close={() => inspect()}>
            <Result query={detail} permission="object:read" inline>
              {() => null}
            </Result>
            {detail.error instanceof ApiError &&
              detail.error.problem.status === 404 &&
              w.can("audit:read") && (
                <Link to={w.root + "/activity"} search={{ action: "object.remove" }}>
                  See what the operator removed
                </Link>
              )}
          </Inspector>
        )}
        {!mode && !targets && current && target && (
          <Details
            key={current.id}
            {...target}
            close={() => {
              select(new Set());
              inspect();
            }}
            edit={() => set("edit")}
            createShare={() => set("share")}
            sign={() => set("sign")}
            remove={() => remove([current])}
          />
        )}
      </div>
      {mode === "share" && target && (
        <Suspense fallback={null}>
          <ShareEditor w={w} fixed={{ bucket: b, object: target.item }} close={close} />
        </Suspense>
      )}
      {mode === "edit" && target && <Edit {...target} />}
      {mode === "sign" && (canSign || canUpload) && target && (
        <Suspense fallback={null}>
          <Sign {...target} createShare={() => set("share")} />
        </Suspense>
      )}
      {mode === "uploads" && <Unfinished dest={destination} close={close} />}
      {targets && (
        <Deletion
          storageFull={quota?.storage}
          w={w}
          bucket={b}
          targets={targets}
          close={() => remove(undefined)}
          done={() => {
            select(new Set());
            inspect();
          }}
        />
      )}
    </>
  );
}
