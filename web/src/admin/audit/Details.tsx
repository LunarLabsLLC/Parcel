import { useEffect, useRef, type ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Inspector, visibleName } from "@parcel/ui";
import { EventFields } from "../../activity/Events";
import { instanceActions } from "../../api/audit";
import { useOnline } from "../../api/client";
import { authentication } from "../access";
import { casePath } from "../queue/model";
import type { Event, Filters } from "./log";
import { facts, organizationMessage } from "./facts";
import { browserName, groups, readFilters, separator, stamp, targetType, words } from "./words";
import a from "../../activity/Activity.module.css";
import s from "./Audit.module.css";

export function targetPath({ resource: target, action }: Event) {
  return (
    target.id &&
    (target.type === "moderation_case"
      ? casePath(target.id)
      : target.type === "identity_provider" && action !== "identity_provider.delete"
        ? authentication + "/providers/" + target.id
        : undefined)
  );
}
export function line(event: Event, heading = false) {
  const { label, target, extra, sentence, mono } = words(event);
  if (heading && event.action === "audit.read") return label;
  const text = visibleName(target);
  const link = !heading && targetPath(event);
  const name = mono ? <code>{text}</code> : text;
  const qualifier = extra && separator + visibleName(extra);
  if (sentence)
    return (
      <span className={a.sentence}>
        {visibleName(label)}
        {qualifier}
      </span>
    );
  return (
    <>
      <span>{visibleName(label)}</span>
      {heading && target && separator}
      <span className={event.metadata.found === false ? "muted" : undefined}>
        {link ? <Link to={link}>{name}</Link> : name}
        {qualifier}
      </span>
    </>
  );
}

function Read({ event, filters }: { event: Event; filters: Filters }) {
  const { action, action_prefix, actor_id, resource_id, since, until, by, about } = filters;
  const id = action || action_prefix;
  const name = id && (instanceActions[id] ?? groups[id]);
  const type = targetType(filters);
  const older = event.metadata.older_than;
  const fields = {
    Action: id && (name ? name + separator : "") + id,
    By: actor_id && (by ? by + separator : "") + actor_id,
    About:
      type &&
      (about ? about + separator : "") +
        type[0].toUpperCase() +
        type.slice(1) +
        (resource_id ? " " + resource_id : ""),
    From: since && stamp(since),
    Until: until && stamp(until),
  };
  const identifiers: Record<string, string | undefined> = { Action: id, By: actor_id, About: resource_id };
  function render(key: string, value: string) {
    const identifier = identifiers[key];
    return (
      <span className="grow">
        {visibleName(identifier ? value.slice(0, -identifier.length) : value)}
        {identifier && <code>{visibleName(identifier)}</code>}
      </span>
    );
  }
  return (
    <>
      <small>Filters</small>
      <div className={"stack " + s.criteria}>
        {Object.values(fields).some(Boolean) ? (
          <EventFields fields={fields} render={render} />
        ) : (
          <p>None. This read had no filter.</p>
        )}
      </div>
      <EventFields
        render={render}
        fields={{
          Page: typeof older === "string" ? "Events older than " + stamp(older) : "The newest events",
        }}
      />
    </>
  );
}

export default function Details({
  event,
  own,
  close,
  apply,
  events,
  filters,
  busy,
}: {
  event: Event;
  own: boolean;
  close: () => void;
  apply: (filters: Filters) => void;
  events: Event[];
  filters: Filters;
  busy: boolean;
}) {
  const title = useRef<HTMLHeadingElement>(null);
  const online = useOnline();
  useEffect(() => {
    const frame = requestAnimationFrame(() => title.current?.focus());
    return () => cancelAnimationFrame(frame);
  }, []);
  const { actor, resource: target, metadata, action } = event;
  const read = action === "audit.read";
  const replay = read && readFilters(metadata, events);
  const startup =
    actor.type === "system" &&
    ["instance.quota_update", "attachments.endpoints_update", "moderation.policy_update"].includes(action);
  const message = organizationMessage(event);
  const link = targetPath(event);
  const mono = words(event).mono;
  const render = (key: string, value: string) => {
    const to = key === "Case" ? casePath(value) : key === "Target" && link;
    const code =
      key.endsWith(" ID") ||
      ["Issuer", "Report reference", "Accounts enabled", "Address", "Client", "Action"].includes(key) ||
      (key === "Target" && mono) ||
      (action === "attachments.endpoints_update" && (key === "Added" || key === "Removed"));
    if (to)
      return (
        <Link className="grow" to={to}>
          {code ? <code>{visibleName(value)}</code> : visibleName(value)}
        </Link>
      );
    if (!code)
      return (
        <span className="grow">
          {visibleName(value)}
          {key === "Actor" && own && <span className="muted">{separator}You</span>}
        </span>
      );
  };
  function show(value: Filters, label: ReactNode) {
    return (
      <Button
        variant="quiet"
        className={s.show}
        isDisabled={busy || !online}
        tip={online ? undefined : "Connection lost."}
        onPress={() => apply(value)}
      >
        {label}
      </Button>
    );
  }
  return (
    <Inspector title="Event details" close={close}>
      <div className="stack tight">
        <h3 tabIndex={-1} ref={title} className={s.title}>
          {line(event, true)}
        </h3>
        <small>
          <time dateTime={event.created_at}>{stamp(event.created_at)}</time>
        </small>
      </div>
      {startup && (
        <p>
          Parcel read this from the server’s configuration when it started. No administrator is named, because
          the change was made outside Parcel.
        </p>
      )}
      {(actor.id || target.id) && (
        <div className="stack tight">
          {actor.id &&
            show(
              { ...filters, actor_id: actor.id, by: actor.name },
              "Show only events by " + visibleName(actor.name),
            )}
          {target.id &&
            show(
              { ...filters, resource_id: target.id, resource_type: target.type, about: target.name },
              "Show only events about " + visibleName(target.name),
            )}
        </div>
      )}
      <div className={"stack " + s.facts}>
        <EventFields
          render={render}
          fields={{
            Actor: actor.name,
            "Actor ID": actor.id,
            Target: read ? undefined : target.name,
            "Target ID": target.id,
            ...facts(event),
          }}
        />
        {replay && <Read event={event} filters={replay} />}
        <EventFields
          render={render}
          fields={{
            Address: event.ip,
            Browser: browserName(event.user_agent),
            Client: event.user_agent,
            "Request ID": event.request_id,
            Action: action,
            "Event ID": event.id,
          }}
        />
      </div>
      <details className={s.recorded}>
        <summary>Recorded details</summary>
        <pre>
          <code>{visibleName(JSON.stringify(metadata, null, 2))}</code>
        </pre>
      </details>
      {replay && Object.values(replay).some(Boolean) && show(replay, "Apply these filters")}
      {message && <p className="small muted">{visibleName(message)}</p>}
    </Inspector>
  );
}
