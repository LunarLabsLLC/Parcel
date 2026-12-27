import {
  Actions,
  Button,
  Choose,
  Copy,
  Empty,
  Icon,
  Loading,
  Notice,
  Status,
  Time,
  copyText,
  useMedia,
  type Action,
} from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { Link } from "@tanstack/react-router";
import { lazy, Suspense, useEffect, useRef, useState, useSyncExternalStore } from "react";
import { api, keys, members, useCollection, useOnline, usePaged } from "../../api/client";
import { Result } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { Filter, ListStatus } from "../../shell/List";
import { usePage, type Workspace } from "../../shell/location";
import { ObjectName } from "../../storage/object/State";
import { useTransfers } from "../../transfers/Transfers";
import {
  pasted,
  type Draft,
  details,
  fileName,
  linkFilter,
  mayEdit,
  mayRevoke,
  mayRestore,
  objectPath,
  projectPath,
  shares,
  statuses,
  type Share,
} from "../model";
import { Owner, downloads, Expiration, Label } from "./Label";
import { useRevoke } from "./Revoke";
import s from "../Sharing.module.css";
import { useRules } from "../rules";
const Summary = lazy(() => import("./Summary"));
const Editor = lazy(() => import("./Editor"));
const Quick = lazy(() => import("../quick/Quick"));
export default function Links({ w, closed }: { w: Workspace; closed: boolean }) {
  const { go, search, update } = usePage();
  const [edit, setEdit] = useState<Share>();
  const [expanded, expand] = useState<Share>();
  const [draft, setDraft] = useState<Draft>();
  const [selected, select] = useState(new Set<string>());
  const [dragging, drag] = useState(false);
  const [copyError, fail] = useState("");
  const picker = useRef<HTMLInputElement>(null);
  const online = useOnline();
  const phone = useMedia("(max-width: 42.5rem)");
  const address = useMedia("(min-width: 64rem)");
  const wide = useMedia("(min-width: 80rem)");
  const create = search.get("create");
  const canCreate = w.can("shares.create") && w.can("object:read");
  const upload = w.can("shares.create") && w.can("object:write");
  const all = w.can("shares.read.all");
  const read = all || w.can("shares.read.own");
  const rules = useRules(w);
  const off = rules.data?.off;
  const revoke = useRevoke(w);
  const status = search.get("status") ?? "";
  const password = search.get("password");
  const creator = all ? search.get("creator") : null;
  const params = {
    search: search.get("q") || undefined,
    ...linkFilter(status),
    password_protected: password ? password === "set" : undefined,
    created_by: creator || undefined,
    bucket_id: search.get("bucket_id") || undefined,
    key: search.get("key") || undefined,
  };
  const filtered = Object.values(params).some((value) => value !== undefined);
  const query = usePaged(
    [w.base + "/shares", params],
    (page, signal) =>
      api.GET(shares, {
        params: { path: projectPath(w), query: { ...params, ...page } },
        signal,
      }),
    read,
    0,
  );
  const users = useCollection(members(w.org), all && w.can("member:read"));
  const credentials = useCollection(keys(w.org), all && w.can("api_key:read"));
  const rows = query.data?.pages.flatMap((p) => p.data) ?? [];
  const creators = new Map([[w.me.user.id, "Me"]]);
  for (const user of users.data ?? [])
    if (user.user_id !== w.me.user.id) creators.set(user.user_id, user.name);
  for (const key of credentials.data ?? [])
    if ((!key.project_id || key.project_id === w.project.id) && key.scopes.includes("shares.create"))
      creators.set(key.id, key.name + " · API key");
  for (const link of rows)
    if (link.created_by?.id && !creators.has(link.created_by.id))
      creators.set(link.created_by.id, link.created_by.name);
  const choices = rows.filter((l) => mayRevoke(w, l) && selected.has(l.id));
  const queue = useTransfers();
  const jobs = useSyncExternalStore(queue.subscribe, queue.snapshot);
  const fresh = jobs.filter((j) => j.path.project === w.project.id && j.link && !j.seen && j.background);
  const open = (link: Share) => void go(details(w, link));
  const clear = () => void go(w.root + "/sharing", true);
  const close = () => {
    setDraft(undefined);
    setEdit(undefined);
    if (create) void update({ create: undefined });
  };
  const pick = () => picker.current?.click();
  useEffect(() => {
    if (!upload || draft || create || edit) return;
    function paste(event: ClipboardEvent) {
      if (
        document.querySelector('[role="dialog"]') ||
        (event.target instanceof HTMLElement && event.target.closest("input,textarea,[contenteditable]"))
      )
        return;
      event.preventDefault();
      setDraft(pasted(event.clipboardData));
    }
    document.addEventListener("paste", paste);
    return () => document.removeEventListener("paste", paste);
  }, [upload, draft, create, edit]);
  const menu = (canCreate || upload) && (
    <Actions
      label="Create link"
      items={[
        canCreate && {
          label: "From an object in a bucket",
          icon: "folder-2",
          run: () => update({ create: "object" }),
        },
        upload && { label: "Upload files", icon: "export-arrow", run: pick },
        upload && {
          label: "Paste from the clipboard",
          icon: "clipboard-text",
          run: () => setDraft({ kind: "paste" }),
        },
        upload && {
          label: "Write a text snippet",
          icon: "document-text",
          run: () => setDraft({ kind: "snippet" }),
        },
      ]}
    >
      <Button
        variant="primary"
        icon="add"
        isDisabled={closed || off || !online}
        aria-describedby={closed ? "sharing-closed" : off ? "sharing-off" : undefined}
      >
        Create link <Icon name="arrow-down4" />
      </Button>
    </Actions>
  );
  function reach(link: Share) {
    return revoke.revoking(link) ? (
      <Status tone="danger" icon="refresh-circle">
        Revoked
      </Status>
    ) : (
      <Label link={link} />
    );
  }
  function actions(l: Share): (Action | false)[] {
    return [
      phone && { label: "Link summary", icon: "info-circle", run: () => expand(l) },
      { label: "Open details", icon: "arrow-right3", run: () => open(l) },
      !!l.file &&
        w.can("object:read") && { label: "Open object", icon: "box", run: () => go(objectPath(w, l)) },
      {
        label: "Open page",
        icon: "export-arrow2",
        run: () => window.open(l.url, "_blank", "noopener,noreferrer"),
      },
      {
        label: "Copy file address",
        icon: "copy",
        run: () =>
          void copyText(l.file_url)
            .then(() => fail("Copied"))
            .catch(() => fail("Copy failed. Open details to select the file address.")),
      },
      mayEdit(w, l) && { label: "Edit", icon: "edit-2", run: () => setEdit(l), disabled: !online },
      mayRestore(w, l) &&
        revoke.restorable(l) && {
          label: "Restore link",
          icon: "refresh-arrow",
          run: () => revoke.restore(l),
          disabled: revoke.busy,
        },
      mayRevoke(w, l) && {
        label: "Revoke",
        icon: "slash",
        run: () => revoke.revoke([l]),
        danger: true,
        disabled: revoke.busy,
      },
    ];
  }
  const blank = query.isSuccess && !rows.length && !filtered;
  return (
    <>
      {!blank && <Header>{menu}</Header>}
      <input
        ref={picker}
        hidden
        type="file"
        multiple
        onChange={(e) => {
          const files = Array.from(e.target.files ?? []);
          if (files.length) setDraft({ kind: "files", files });
          e.target.value = "";
        }}
      />
      {revoke.feedback}
      {copyError && (
        <Notice tone={copyError === "Copied" ? "success" : "danger"}>
          {copyError}{" "}
          <Button size="sm" onPress={() => fail("")}>
            Dismiss
          </Button>
        </Notice>
      )}
      <section
        aria-label="Link workspace"
        className={s.work}
        onDragOver={(e) => {
          if (upload && !draft && !edit && !create && !phone && e.dataTransfer.types.includes("Files")) {
            e.preventDefault();
            drag(true);
          }
        }}
        onDragLeave={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget as Node)) drag(false);
        }}
        onDrop={(e) => {
          e.preventDefault();
          drag(false);
          if (upload && !draft && !edit && !create && !phone && e.dataTransfer.files.length)
            setDraft({ kind: "files", files: [...e.dataTransfer.files] });
        }}
      >
        {dragging && <div className={s.drop}>Drop to share</div>}
        {read && !blank && (
          <div className={"toolbar " + s.filters}>
            <Filter label="Search key or address" debounce />
            <div className={"row " + s.menus}>
              <Choose
                label="Status"
                hiddenLabel
                value={status || "any"}
                options={[{ id: "any", label: phone ? "Status" : "All statuses" }, ...statuses]}
                onChange={(v) => update({ status: v === "any" ? undefined : v })}
              />
              <Choose
                label="Password"
                hiddenLabel
                value={password || "any"}
                options={[
                  { id: "any", label: phone ? "Password" : "Any password" },
                  { id: "set", label: "Password set" },
                  { id: "none", label: "No password" },
                ]}
                onChange={(v) => update({ password: v === "any" ? undefined : v })}
              />
              {all && (
                <Choose
                  label="Owner"
                  hint="A person’s name lists the links they made by hand."
                  hiddenLabel
                  value={creator || "any"}
                  options={[
                    { id: "any", label: phone ? "Owner" : "Anyone" },
                    ...Array.from(creators, ([id, label]) => ({ id, label })),
                  ]}
                  onChange={(v) => update({ creator: v === "any" ? undefined : v })}
                />
              )}
            </div>
            <Button
              size="sm"
              variant="quiet"
              tip="Refresh links"
              icon="refresh-arrow"
              onPress={() => void query.refetch()}
              isDisabled={!online || query.isFetching}
            />
          </div>
        )}
        {fresh.length > 0 && (
          <div className="toolbar">
            <Button
              size="sm"
              onPress={() => {
                for (const j of fresh) j.seen = true;
                queue.publish();
                clear();
                void query.refetch();
              }}
            >
              {fresh.length} new
            </Button>
          </div>
        )}
        {choices.length > 0 && (
          <div className="toolbar">
            {choices.length} selected
            <Button
              variant="danger"
              size="sm"
              isDisabled={revoke.busy}
              onPress={() => revoke.revoke(choices)}
            >
              Revoke
            </Button>
            <Button size="sm" variant="quiet" onPress={() => select(new Set())}>
              Clear selection
            </Button>
          </div>
        )}
        {!read ? (
          <p className="content">
            You can create links. Reading them afterwards needs <code>shares.read.own</code>. Ask an
            organization owner for access.
          </p>
        ) : (
          <Result
            query={query}
            failure="The links could not be loaded."
            layout="table"
            permission="shares.read.own"
            clearFilters={clear}
          >
            {() =>
              blank ? (
                <Empty
                  title={all ? "No share links yet" : "You have no share links yet"}
                  icon="link-2"
                  action={menu}
                >
                  A share link opens one object for anyone who has it, until it expires or you revoke it.
                  <br />
                  Set up a device in <Link to={w.root + "/sharing/tools"}>Upload tools</Link>.
                </Empty>
              ) : (
                <>
                  <div className={"table-scroll " + s.links}>
                    {rows.length ? (
                      <Table
                        label="Share links"
                        rows={rows}
                        id={(l) => l.id}
                        rowName={fileName}
                        open={phone ? expand : open}
                        selection={selected}
                        select={w.can("shares.revoke.own") || w.can("shares.revoke.all") ? select : undefined}
                        disabled={rows.filter((l) => !mayRevoke(w, l)).map((l) => l.id)}
                        actions={actions}
                        columns={[
                          {
                            label: "Object",
                            render: (l) => (
                              <>
                                <ObjectName path={l.key} type={l.file?.content_type} />
                                {phone && <div className={s.reach}>{reach(l)}</div>}
                              </>
                            ),
                          },
                          {
                            label: address ? "Address" : "Link",
                            width: address
                              ? "calc(var(--link-path, 10.5rem) + 2 * var(--pc-control-sm))"
                              : "3.5rem",
                            render: (l) => (
                              <div className="row">
                                {address && <code title={l.url}>{new URL(l.url).pathname}</code>}
                                <Copy value={l.url} label="Copy link" />
                                {address && (
                                  <Button
                                    className={s.open}
                                    variant="quiet"
                                    size="sm"
                                    icon="export-arrow2"
                                    tip="Open page"
                                    onPress={() => window.open(l.url, "_blank", "noopener,noreferrer")}
                                  />
                                )}
                              </div>
                            ),
                          },
                          ...(phone ? [] : [{ label: "Status", width: "7.75rem", render: reach }]),
                          {
                            label: "Expires",
                            width: "6rem",
                            hide: "phone",
                            render: (l) => (
                              <span className={s.expiry} data-ended={l.reach === "ended" || undefined}>
                                <Expiration at={l.expires_at} />
                              </span>
                            ),
                          },
                          {
                            label: "Downloads",
                            width: "5rem",
                            numeric: true,
                            hide: "phone",
                            render: downloads,
                          },
                          {
                            label: "Password",
                            width: "4.75rem",
                            hide: "tablet",
                            render: (l) => (l.password_protected ? <Status icon="lock">Set</Status> : "None"),
                          },
                          ...(all
                            ? [
                                {
                                  label: "Owner",
                                  width: wide ? "11rem" : "8rem",
                                  hide: "tablet" as const,
                                  render: (l: Share) => <Owner link={l} me={w.me.user.id} />,
                                },
                              ]
                            : []),
                          ...(wide
                            ? [
                                {
                                  label: "Created",
                                  width: "4rem",
                                  render: (l: Share) => <Time value={l.created_at} />,
                                },
                              ]
                            : []),
                        ]}
                      />
                    ) : (
                      <div className="content">
                        <div className="row wrap" style={{ font: "var(--pc-text-body)" }}>
                          No link matches these filters.{" "}
                          <Button variant="link" onPress={clear}>
                            Clear filters
                          </Button>
                        </div>
                      </div>
                    )}
                  </div>
                  <ListStatus count={rows.length} query={query}>
                    {all ? "All links of " + w.project.name : "Your links"}
                  </ListStatus>
                </>
              )
            }
          </Result>
        )}
      </section>
      <Suspense fallback={<Loading />}>
        {expanded && <Summary link={expanded} w={w} close={() => expand(undefined)} />}
        {(edit || (create === "object" && canCreate)) && <Editor w={w} link={edit} close={close} />}
        {upload && (draft || create === "paste" || create === "snippet") && (
          <Quick
            w={w}
            draft={draft ?? { kind: create === "snippet" ? "snippet" : "paste" }}
            close={close}
            pick={pick}
            closed={closed}
          />
        )}
      </Suspense>
    </>
  );
}
