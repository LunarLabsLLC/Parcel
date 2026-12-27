import {
  Button,
  Copy,
  Icon,
  Meter,
  Name,
  Notice,
  Tile,
  Time,
  bytes,
  date,
  useMedia,
  visibleName,
} from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { api, buckets, useCollection, useGet, usePages, type Schema } from "../../api/client";
import { actionLabel } from "../../api/audit";
import { Result } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { useTitle, type Workspace } from "../../shell/location";
import { fileTile, states } from "../../storage/object/State";
import {
  fileName,
  mayEdit,
  mayRevoke,
  mayRestore,
  objectPath,
  projectPath,
  restoreExpired,
  restoreUntil,
  shares,
  status,
  type Share,
} from "../model";
import { Creator, Owner, downloads, Label } from "./Label";
import { useRevoke } from "./Revoke";
import Editor, { PreviewEditor } from "./Editor";
import s from "../Sharing.module.css";
import facts from "../../storage/object/Details.module.css";

export default function Detail({ w, id }: { w: Workspace; id: string }) {
  const query = useGet(w.base + "/shares/" + id, (signal) =>
    api.GET(`${shares}/{share_id}`, { params: { path: { ...projectPath(w), share_id: id } }, signal }),
  );
  return (
    <Result query={query} failure="This link could not be loaded." permission="shares.read.own" layout="case">
      {(link) => <Page link={link} w={w} />}
    </Result>
  );
}
type Event = Schema["AuditEvent"];
function describe(event: Event) {
  if (event.action === "share.update" && event.metadata.before && event.metadata.after) {
    const a = event.metadata.after as Event["metadata"],
      b = event.metadata.before as Event["metadata"];
    const changes = [];
    if (a.expires_at !== b.expires_at) changes.push("changed the expiry");
    if (a.max_downloads !== b.max_downloads) changes.push("changed the download limit");
    if (a.password_protected !== b.password_protected)
      changes.push(a.password_protected ? "set a password" : "removed the password");
    if (changes.length) return new Intl.ListFormat("en").format(changes);
  }
  return (
    (
      {
        "share.create": "created the link",
        "share.update": "edited the link",
        "share.revoke": "revoked the link",
        "share.restore": "restored the link",
      } as Record<string, string>
    )[event.action] ?? actionLabel(event.action)
  );
}
function History({ w, id }: { w: Workspace; id: string }) {
  const query = usePages(w.org, { resource_type: "share", resource_id: id });
  const events = query.data?.pages.flatMap((p) => p.data) ?? [];
  return (
    <section className="stack">
      <h3>History</h3>
      <Result query={query} inline permission="audit:read">
        {() => (
          <>
            {!events.length && <small>No events yet.</small>}
            {events.map((e) => (
              <div key={e.id} className={"row wrap " + s.history}>
                <small>
                  <Time absolute value={e.created_at} />
                </small>
                {e.actor.type !== "system" && <Creator by={e.actor} />} {describe(e)}
                {e.metadata.administrative === true && <small> · not the owner</small>}
              </div>
            ))}
            {query.hasNextPage && (
              <Button onPress={() => void query.fetchNextPage()} pending={query.isFetching}>
                Load more
              </Button>
            )}
          </>
        )}
      </Result>
    </section>
  );
}
function Page({ link: l, w }: { link: Share; w: Workspace }) {
  const [edit, show] = useState<"link" | "preview">();
  const revoke = useRevoke(w);
  const list = useCollection(buckets(w.org, w.project.id), w.can("bucket:read"));
  const bucket = list.data?.find((b) => b.id === l.bucket_id);
  const access = bucket?.visibility === "private" ? "Private" : bucket ? "Public" : undefined;
  const name = visibleName(fileName(l));
  const scan = l.file?.moderation_state;
  const phone = useMedia("(max-width:47.9375rem)");
  const until = restoreUntil(l);
  const restore = revoke.restorable(l);
  const close = () => show(undefined);
  useTitle(name + " · Sharing");
  return (
    <>
      <Header besideTitle>
        <span className="wide">/</span>
        <b className="truncate wide">{name}</b>
      </Header>
      <Header>
        <Copy label="Copy link" text={!phone} value={l.url} />
        {mayEdit(w, l) && (
          <Button size="sm" onPress={() => show("link")} isDisabled={revoke.busy}>
            Edit
          </Button>
        )}
        {mayRevoke(w, l) && (
          <Button
            size="sm"
            variant="danger"
            pending={revoke.revoking(l)}
            isDisabled={revoke.busy}
            onPress={() => revoke.revoke([l])}
          >
            Revoke
          </Button>
        )}
        {restore && mayRestore(w, l) && (
          <Button size="sm" onPress={() => revoke.restore(l)} isDisabled={revoke.busy}>
            Restore link
          </Button>
        )}
      </Header>
      <div className="content scroll">
        {revoke.feedback}
        <div className="stack tight">
          <div className="row wrap">
            {fileTile(l.file ?? { content_type: "" }, "lg")}
            <h2 className={s.title}>{name}</h2>
            <Label link={l} />
          </div>
          <div className="row wrap">
            <code>{l.url}</code>
            <Copy label="Copy address" value={l.url} />
            <a className="row" href={l.url} target="_blank" rel="noreferrer">
              Open page <Icon name="export-arrow2" />
            </a>
          </div>
          {l.owner?.id !== w.me.user.id && (
            <small>
              {l.owner ? l.owner.name + "’s link." : "This link has no owner any more."}{" "}
              {mayEdit(w, l) || mayRevoke(w, l) || mayRestore(w, l)
                ? "The audit log records what you change here."
                : "You can read it and not change it."}
            </small>
          )}
        </div>
        {l.revoked_at && (
          <Notice tone="neutral">
            {restore ? (
              <>
                {l.revoked_by && l.revoked_by.id !== w.me.user.id
                  ? l.revoked_by.name + " revoked this link"
                  : "Revoked"}{" "}
                <Time value={l.revoked_at} inline />.{" "}
                {mayRestore(w, l) && (
                  <>It can be restored until {new Date(until).toISOString().slice(11, 16)} UTC.</>
                )}
              </>
            ) : (
              restoreExpired
            )}
          </Notice>
        )}
        <div className={s.route}>
          <div className="row">
            <Tile icon="folder-2" tone="blue" />
            <div className="stack tight">
              <b className="truncate" title={l.bucket_name}>
                {l.bucket_name}
              </b>
              <small>bucket{access && " · " + access}</small>
            </div>
          </div>
          <Icon name="arrow-right3" />
          <div className="row">
            <Tile icon="link-2" tone="coral" />
            <div className="stack tight">
              <code className="truncate">{new URL(l.url).pathname}</code>
              <small>link · {status(l).label}</small>
            </div>
          </div>
          <Icon name="arrow-right3" />
          <div className="stack tight">
            {l.reach === "open" ? (
              <>
                <b>Anyone with the link{l.password_protected && " and the password"}</b>
                <small>{l.expires_at ? "until " + date(l.expires_at) : "No expiry"}</small>
              </>
            ) : (
              <>
                <b>Nobody</b>
                <Label link={l} />
              </>
            )}
          </div>
        </div>
        <div className={s.detail}>
          <div className={"stack " + s.sections}>
            <section className="stack tight">
              <div className={s.figures}>
                <div className="stack tight">
                  <small>Downloads</small>
                  <h3>{downloads(l)}</h3>
                  {l.max_downloads && <Meter value={l.downloads} max={l.max_downloads} label="Downloads" />}
                </div>
                {l.last_downloaded_at && (
                  <div className="stack tight">
                    <small>Last download</small>
                    <h3>
                      <Time value={l.last_downloaded_at} />
                    </h3>
                  </div>
                )}
              </div>
              <small>
                Counts every time the file was sent, also for the picture on its page and in a chat app’s
                preview.
              </small>
              <small>Parcel does not record who downloaded.</small>
            </section>
            {w.can("audit:read") && <History w={w} id={l.id} />}
            <section className="stack">
              <div className="row between">
                <h3>Link preview</h3>
                {mayEdit(w, l) && !l.password_protected && (
                  <Button size="sm" variant="quiet" onPress={() => show("preview")} isDisabled={revoke.busy}>
                    Edit preview
                  </Button>
                )}
              </div>
              {!l.embed || l.password_protected ? (
                <small>Off</small>
              ) : (
                <dl className={s.preview}>
                  <dt>Title</dt>
                  <dd>{l.embed.title || name}</dd>
                  <dt>Description</dt>
                  <dd>{l.embed.description || "–"}</dd>
                  <dt>Colour</dt>
                  <dd>
                    <code>{l.embed.color || "–"}</code>
                  </dd>
                </dl>
              )}
            </section>
          </div>
          <dl className={facts.facts + " " + s.facts}>
            {Object.entries({
              Object: (
                <>
                  {l.file && w.can("object:read") ? (
                    <Link to={objectPath(w, l)}>{visibleName(l.key)}</Link>
                  ) : (
                    visibleName(l.key)
                  )}
                  <Copy value={l.key} label="Copy key" />
                </>
              ),
              Bucket: l.bucket_name + (access ? " · " + access : ""),
              ...(l.file && {
                Size: bytes(l.file.size),
                Type: l.file.content_type,
                Scan: scan && (states[scan]?.label ?? (scan === "clean" ? "Nothing found" : "Not scanned")),
              }),
              "File address": (
                <>
                  <Name code value={l.file_url} />
                  <Copy value={l.file_url} label="Copy file address" />
                </>
              ),
              Expires: l.expires_at ? date(l.expires_at, true) : "Never",
              Limit: l.max_downloads ?? "None",
              Password: l.password_protected ? "Set" : "None",
              Sender: l.show_sender ? (l.owner?.name ?? "Shown") : "Hidden",
              Owner: <Owner link={l} me={w.me.user.id} />,
              ...(l.revoked_by && { "Revoked by": <Creator by={{ ...l.revoked_by, type: "user" }} /> }),
              Created: date(l.created_at, true),
            }).map(([label, value]) => (
              <div key={label}>
                <dt>{label}</dt>
                <dd>{value}</dd>
              </div>
            ))}
          </dl>
        </div>
        {list.error && <Notice>Bucket visibility could not be loaded.</Notice>}
      </div>
      {edit === "link" && <Editor w={w} link={l} close={close} />}
      {edit === "preview" && <PreviewEditor w={w} link={l} close={close} />}
    </>
  );
}
