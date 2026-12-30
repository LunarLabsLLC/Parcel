import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Button, Copy, Name, Tile, Time, date, iso, visibleName } from "@parcel/ui";
import { usePages, type Schema } from "../api/client";
import { Result } from "../api/Feedback";
import { usePage, type Workspace } from "../shell/location";
import { actionLabel } from "../api/audit";
import { actor } from "./Actor";
import s from "./Activity.module.css";

type Event = Schema["AuditEvent"];
export function keyFields(key: unknown) {
  if (!key || typeof key !== "object") return;
  return {
    Key: "name" in key && typeof key.name === "string" ? key.name : null,
    "Key prefix": "prefix" in key && typeof key.prefix === "string" ? key.prefix : null,
    "Key ID": "id" in key && typeof key.id === "string" ? key.id : null,
  };
}
export function EventFields({
  fields,
  render,
}: {
  fields?: Record<string, string | null | undefined>;
  render?: (key: string, value: string) => ReactNode;
}) {
  if (!fields) return null;
  return Object.entries(fields).map(
    ([key, value]) =>
      value && (
        <div key={key}>
          <small>{key}</small>
          <div className="row">
            {render?.(key, value) ?? (
              <code className="grow">{key === "Time" ? date(value, true) : visibleName(value)}</code>
            )}
            <Copy label={"Copy " + key} value={key === "Time" ? iso(value) : value} />
          </div>
        </div>
      ),
  );
}
export function EventRow({
  e,
  open,
  recent,
  current,
  instance,
}: {
  e: Event;
  open: () => void;
  recent?: boolean;
  current?: boolean;
  instance?: { own: boolean; words: ReactNode; browser: string; linked: boolean };
}) {
  const quota =
    e.action.endsWith("quota_update") ||
    e.action.endsWith(".quota_notice") ||
    e.action === "organization.uploads_end";
  const owner = e.metadata.administrative === true ? (e.metadata.owner as { name: string } | null) : null;
  const content = (
    <>
      {recent ? (
        <Time value={e.created_at} />
      ) : (
        <time dateTime={e.created_at} title={e.created_at}>
          {iso(e.created_at).slice(11, 19)} UTC
        </time>
      )}
      <span className={"row truncate " + s.actor}>
        {actor(e)}
        <b className="truncate">{visibleName(e.actor.name)}</b>
        {instance?.own && <span className={s.you}>· You</span>}
      </span>
      {instance ? (
        instance.words
      ) : (
        <span className={quota ? s.sentence : undefined}>{actionLabel(e.action, e)}</span>
      )}
      {!instance && !quota && (
        <Name
          code={e.resource.type === "object" || e.resource.type === "share"}
          value={(e.resource.name || e.resource.type) + (owner ? " · " + owner.name + "’s link" : "")}
        />
      )}
      {!recent && (
        <small className={instance ? undefined : "truncate"} title={e.ip ?? undefined}>
          {e.ip}
        </small>
      )}
      {instance && <small className={s.browser}>{instance.browser}</small>}
    </>
  );
  if (instance?.linked)
    return (
      <div className={s.linked}>
        <Button
          className={s.hit}
          aria-current={current || undefined}
          variant="quiet"
          onPress={open}
          aria-labelledby={"line-" + e.id}
        />
        <div id={"line-" + e.id} className={s.event} data-instance>
          {content}
        </div>
      </div>
    );
  return (
    <Button
      className={s.event}
      data-instance={!!instance || undefined}
      aria-current={current || undefined}
      variant="quiet"
      onPress={open}
    >
      {content}
    </Button>
  );
}
export function Recent({ w }: { w: Workspace }) {
  const { go } = usePage();
  const query = usePages(w.org, {
    project_id: w.project.id,
    limit: 10,
  });
  return (
    <section className={s.recent}>
      <h3 className="row">
        <Tile icon="activity" tone="green" />
        Recent activity
        <Link className={s.end} to={w.root + "/activity"}>
          View audit log
        </Link>
      </h3>
      <Result query={query} permission="audit:read">
        {(result) =>
          result.pages[0].data.length ? (
            result.pages[0].data.map((e) => (
              <EventRow recent key={e.id} e={e} open={() => go(w.root + "/activity?event=" + e.id)} />
            ))
          ) : (
            <small>No project activity yet.</small>
          )
        }
      </Result>
    </section>
  );
}
