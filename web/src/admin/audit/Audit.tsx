import { useCallback, useEffect, useLayoutEffect, useRef, useState, useSyncExternalStore } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { Button, Copy, date, Empty, Loading, Notice, useMedia } from "@parcel/ui";
import { EventRow } from "../../activity/Events";
import { ApiError, useOnline } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { retention } from "../access";
import { chips, FilterBar } from "./Filters";
import Details, { line, targetPath } from "./Details";
import { count, type Event, type Filters, type Log, useRetention } from "./log";
import { browserName, deletion, duration, stamp } from "./words";
import a from "../../activity/Activity.module.css";
import admin from "../Admin.module.css";
import s from "./Audit.module.css";

function days(events: Event[]) {
  const groups = new Map<string, Event[]>();
  for (const e of events) {
    const day = e.created_at.slice(0, 10);
    if (!groups.has(day)) groups.set(day, []);
    groups.get(day)!.push(e);
  }
  return Array.from(groups);
}

export default function Audit({ log, own }: { log: Log; own: string }) {
  const { events, asOf, filters, cursor, pending, failed, error, announcement } = useSyncExternalStore(
    log.subscribe,
    log.snapshot,
  );
  const online = useOnline();
  const { data: settings } = useRetention(online);
  const warning =
    settings?.deletion_starts_at && deletion(settings.retention_days, settings.deletion_starts_at);
  const phone = useMedia("(max-width:47.9375rem)");
  const short = useMedia("(height < 40rem)");
  const single = phone || short;
  const [id, select] = useState<string>();
  const body = useRef<HTMLDivElement>(null);
  const list = useRef<HTMLDivElement>(null);
  const row = useRef<HTMLElement | null>(null);
  const navigate = useNavigate();
  const current = events.find((e) => e.id === id);
  const filtered = !!chips(filters).length;
  const busy = !!pending;
  const disabled = busy || !online;
  const reason = online ? undefined : "Connection lost.";
  useLayoutEffect(() => {
    log.open(online);
  }, [log, online]);
  useLayoutEffect(() => {
    const scroller = single ? body.current : list.current;
    if (scroller) scroller.scrollTop = asOf ? log.position : 0;
  }, [log, asOf, single]);
  function remember() {
    log.position = (single ? body.current : list.current)?.scrollTop ?? 0;
  }
  function open(event: Event) {
    row.current = document.getElementById(event.id)?.querySelector("button") ?? null;
    select(event.id);
    if (phone && !history.state?.auditDetails)
      void navigate({
        to: "/admin/audit",
        state: (previous) => ({ ...previous, auditDetails: true }),
        resetScroll: false,
      });
  }
  const close = useCallback(() => {
    if (history.state?.auditDetails) history.back();
    select(undefined);
    requestAnimationFrame(() => row.current?.focus({ preventScroll: true }));
  }, []);
  useEffect(() => {
    if (!id) return;
    const back = () => {
      select(undefined);
      requestAnimationFrame(() => row.current?.focus({ preventScroll: true }));
    };
    const dismiss = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !document.querySelector('[role="dialog"]')) close();
    };
    window.addEventListener("popstate", back);
    window.addEventListener("keydown", dismiss);
    return () => {
      window.removeEventListener("popstate", back);
      window.removeEventListener("keydown", dismiss);
    };
  }, [id, close]);
  useEffect(() => {
    if (id && !current) close();
  }, [id, current, close]);
  const apply = (next: Filters) => {
    if (id) close();
    void log.read("first", next);
  };
  const clear = () => apply({});
  const { status, request_id } = error instanceof ApiError ? error.problem : {};
  const refused = status === 422 || status === 429;
  const problem =
    error &&
    (failed === "older" && !refused ? (
      <div role="alert" className="row wrap">
        <span className="error">Older events did not load.</span>
        {request_id && (
          <span className="row">
            <code>{request_id}</code>
            <Copy value={request_id} label="Copy request ID" />
          </span>
        )}
        <Button
          variant="quiet"
          size="sm"
          tip={reason}
          isDisabled={disabled}
          onPress={() => void log.read("older")}
        >
          Try again
        </Button>
      </div>
    ) : (
      <Failure
        failure={refused ? undefined : "The events did not load."}
        error={error}
        retry={failed && (() => void log.read(failed))}
        clearFilters={clear}
        readDisabled={!online}
      />
    ));
  return (
    <div className={a.layout}>
      <Header>
        {asOf && (
          <>
            <small className="term">
              As of{" "}
              <time dateTime={asOf}>
                {asOf.slice(0, 10) === new Date().toISOString().slice(0, 10)
                  ? asOf.slice(11, 19) + " UTC"
                  : stamp(asOf)}
              </time>
            </small>
            <Button
              icon="refresh-arrow"
              tip={reason}
              isDisabled={disabled}
              onPress={() => void log.read("newest")}
            >
              Load newest events
            </Button>
          </>
        )}
        <Button variant="quiet" size="sm" onPress={() => void navigate({ to: retention })}>
          Retention
        </Button>
      </Header>
      <div className={a.body} ref={body} onScroll={single ? remember : undefined}>
        {warning && (
          <div className={admin.inset}>
            <Notice tone="caution">
              <div className="row between wrap">
                <strong>{warning}</strong>
                <Link className={s.review} to={retention}>
                  Review retention
                </Link>
              </div>
            </Notice>
          </div>
        )}
        <FilterBar filters={filters} apply={apply} busy={busy} />
        <span className="sr" role="status">
          {announcement}
        </span>
        {pending === "newest" && <div className="refreshing" />}
        {pending === "first" ? (
          <div className={"scroll " + s.list + " " + s.skeleton}>
            <Loading layout="table" />
          </div>
        ) : !events.length ? (
          <div className={"content form " + s.blank}>
            {problem ||
              (!asOf ? (
                <>
                  <h3>The events are not loaded.</h3>
                  <Button tip={reason} isDisabled={disabled} onPress={() => void log.read("first")}>
                    Load events
                  </Button>
                </>
              ) : filtered ? (
                <>
                  <h3>No events match these filters.</h3>
                  <Button isDisabled={disabled} tip={reason} onPress={clear}>
                    Clear filters
                  </Button>
                  <small>Events inside an organization are in that organization’s own log.</small>
                </>
              ) : (
                <Empty neutral icon="activity" title="No events yet">
                  Sign-ins, changes by administrators and changes of the configuration appear here.
                </Empty>
              ))}
          </div>
        ) : (
          <div className={"scroll " + s.list} ref={list} onScroll={single ? undefined : remember}>
            {days(events).map(([day, rows]) => (
              <section key={day}>
                <h3 className={a.day}>{date(day)}</h3>
                <ul className={s.rows}>
                  {rows.map((e) => (
                    <li key={e.id} id={e.id}>
                      <EventRow
                        e={e}
                        current={current === e}
                        open={() => open(e)}
                        instance={{
                          own: e.actor.id === own,
                          browser: browserName(e.user_agent),
                          words: line(e),
                          linked: !!targetPath(e),
                        }}
                      />
                    </li>
                  ))}
                </ul>
              </section>
            ))}
          </div>
        )}
        {asOf && (
          <div className={"status " + s.status}>
            {!!events.length && (
              <>
                <span>{count(events.length)}</span>
                {problem ||
                  (cursor ? (
                    <Button
                      variant="quiet"
                      size="sm"
                      pending={pending === "older"}
                      tip={reason}
                      isDisabled={!online || pending === "newest"}
                      onPress={() => void log.read("older")}
                    >
                      Load older events
                    </Button>
                  ) : (
                    <small>{filtered ? "No older events match these filters." : "No older events."}</small>
                  ))}
              </>
            )}
            {settings && (
              <small>
                {warning || "This log keeps events for " + duration(settings.retention_days) + "."}
              </small>
            )}
          </div>
        )}
      </div>
      {current && (
        <Details
          key={current.id}
          event={current}
          events={events}
          own={current.actor.id === own}
          filters={filters}
          apply={apply}
          busy={busy}
          close={close}
        />
      )}
    </div>
  );
}
