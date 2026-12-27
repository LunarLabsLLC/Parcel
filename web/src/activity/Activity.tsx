import { Link } from "@tanstack/react-router";
import {
  Button,
  Copy,
  Empty,
  Field,
  Form,
  Segments,
  Inspector,
  Name,
  Choose,
  Combo,
  Panel,
  Tile,
  Time,
  date,
  iso,
  visibleName,
} from "@parcel/ui";
import { useState } from "react";
import { keys, members, projectList, useCollection, usePages, type Schema } from "../api/client";
import { OperatorMessage, Result } from "../api/Feedback";
import { usePage, type Workspace } from "../shell/location";
import { actionLabel, actions } from "../api/audit";
import { sharingChanges } from "./sharing";
import { actor } from "./Actor";
import s from "./Activity.module.css";

type Event = Schema["AuditEvent"];
function EventRow({
  e,
  open,
  recent,
  current,
}: {
  e: Event;
  open: () => void;
  recent?: boolean;
  current?: boolean;
}) {
  const owner = e.metadata.administrative === true ? (e.metadata.owner as { name: string } | null) : null;
  return (
    <Button className={s.event} aria-current={current || undefined} variant="quiet" onPress={open}>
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
      </span>
      <span>{actionLabel(e.action, e)}</span>
      <Name
        code={e.resource.type === "object" || e.resource.type === "share"}
        value={(e.resource.name || e.resource.type) + (owner ? " · " + owner.name + "’s link" : "")}
      />
      {!recent && (
        <small className="truncate" title={e.ip ?? undefined}>
          {e.ip}
        </small>
      )}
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
const filters = ["action", "actor_id", "resource_type", "since", "until"];
export function Activity({ w }: { w: Workspace }) {
  const { search, update } = usePage();
  const [filtering, showFilters] = useState(false);
  const org = search.get("scope") === "org";
  const people = useCollection(members(w.org), w.can("member:read"));
  const credentials = useCollection(keys(w.org), w.can("api_key:read"));
  const projects = useCollection(projectList(w.org));
  const actors = [
    ...(people.data ?? []).map((m) => ({ id: m.user_id, label: m.name })),
    ...(credentials.data ?? []).map((k) => ({ id: k.id, label: k.name + " · API key" })),
  ];
  const params = Object.fromEntries([...search].filter(([key]) => filters.includes(key)));
  const count = Object.keys(params).length;
  const q = usePages(w.org, org ? params : { ...params, project_id: w.project.id });
  const events = q.data?.pages.flatMap((p) => p.data) ?? [];
  const current = events.find((e) => e.id === search.get("event"));
  const changes = current && sharingChanges(current);
  const linked =
    current?.resource.type === "share" && current.resource.id
      ? projects.data?.find((item) => item.id === current.project_id)
      : undefined;
  const { notice, ...metadata } = current?.metadata ?? {};
  return (
    <div className={s.layout}>
      <div className={s.body}>
        <div className="content" style={{ gap: "var(--pc-space-4)" }}>
          <div className="row between wrap">
            <Segments
              label="Scope"
              value={org ? "org" : "project"}
              options={[
                { id: "project", label: "This project" },
                { id: "org", label: "Organization" },
              ]}
              onChange={(scope) => update({ scope, event: undefined })}
            />
            <Button className={s.trigger} onPress={() => showFilters(true)}>
              {count ? `Filters (${count})` : "Filters"}
            </Button>
          </div>
          <div className={s.inline}>
            <Filters
              key={JSON.stringify(params)}
              params={params}
              actors={actors}
              close={() => showFilters(false)}
            />
          </div>
          {filtering && (
            <Panel title="Filters" close={() => showFilters(false)}>
              <Filters params={params} actors={actors} close={() => showFilters(false)} />
            </Panel>
          )}
          {count > 0 && (
            <div className="row wrap">
              {Object.entries(params).map(([key, value]) => (
                <Button
                  variant="quiet"
                  size="sm"
                  key={key}
                  icon="close"
                  onPress={() => update({ [key]: undefined, event: undefined })}
                >
                  {key === "action"
                    ? actionLabel(value)
                    : key === "resource_type"
                      ? resources[value]
                      : key === "actor_id"
                        ? (actors.find((a) => a.id === value)?.label ?? "Actor")
                        : (key === "since" ? "From " : "Until ") + date(value, true)}
                </Button>
              ))}
            </div>
          )}
        </div>
        <Result query={q} permission="audit:read">
          {() =>
            events.length ? (
              <div className="scroll">
                {events.map((e, i) => {
                  const day = e.created_at.slice(0, 10);
                  return (
                    <div key={e.id}>
                      {events[i - 1]?.created_at.slice(0, 10) !== day && (
                        <h3 className={s.day}>{date(day)}</h3>
                      )}
                      <EventRow e={e} current={current === e} open={() => update({ event: e.id }, false)} />
                    </div>
                  );
                })}
              </div>
            ) : (
              <Empty title="No events found" icon="activity">
                {count ? "Try a different filter or date range." : "Changes will appear here."}
              </Empty>
            )
          }
        </Result>
        <div className="status">
          {events.length} {events.length === 1 ? "event" : "events"} loaded
          {q.hasNextPage && (
            <Button
              variant="quiet"
              size="sm"
              pending={q.isFetchingNextPage}
              onPress={() => q.fetchNextPage()}
            >
              Load more
            </Button>
          )}
        </div>
      </div>
      {current && (
        <Inspector title="Event details" close={() => update({ event: undefined })}>
          {typeof notice === "string" && <OperatorMessage notice={notice} />}
          {projects.data
            ?.filter((project) => project.id === current.project_id)
            .map((project) => (
              <div key={project.id} className="stack tight">
                <small>Project</small>
                <Link to={w.root.slice(0, w.root.lastIndexOf("/")) + "/" + project.slug}>{project.name}</Link>
              </div>
            ))}
          {linked && (
            <Link
              to={
                w.root.slice(0, w.root.lastIndexOf("/")) +
                "/" +
                linked.slug +
                "/sharing/links/" +
                current.resource.id
              }
            >
              {visibleName(current.resource.name)}
            </Link>
          )}
          {Object.entries({
            Action: current.action,
            Time: current.created_at,
            Actor: current.actor.name,
            "Actor ID": current.actor.id,
            Resource: linked ? undefined : current.resource.name,
            ...changes,
            "Resource ID": current.resource.id,
            Address: current.ip,
            Client: current.user_agent,
            "Request ID": current.request_id,
            Details: !changes && Object.keys(metadata).length ? JSON.stringify(metadata, null, 2) : null,
          }).map(
            ([key, value]) =>
              value && (
                <div key={key}>
                  <small>{key}</small>
                  <div className="row">
                    <code className="grow">{key === "Time" ? date(value, true) : visibleName(value)}</code>
                    <Copy label={"Copy " + key} value={key === "Time" ? iso(value) : value} />
                  </div>
                </div>
              ),
          )}
        </Inspector>
      )}
    </div>
  );
}

const resources: Record<string, string> = {
  share: "Share link",
  object: "Object",
  bucket: "Bucket",
  api_key: "API key",
  s3_key: "S3 access key",
  project: "Project",
  organization: "Organization",
  member: "Member",
  invitation: "Invitation",
};
function Filters({
  params,
  actors,
  close,
}: {
  params: Record<string, string>;
  actors: { id: string; label: string }[];
  close: () => void;
}) {
  const { update } = usePage();
  const [action, setAction] = useState(params.action ?? "any");
  const [resource, setResource] = useState(params.resource_type ?? "any");
  return (
    <Form
      key={JSON.stringify(params)}
      className={s.filters}
      onSubmit={(event) => {
        event.preventDefault();
        const values = new FormData(event.currentTarget);
        close();
        update({
          event: undefined,
          ...Object.fromEntries(
            filters.map((key, i) => {
              const value = String(values.get(key) ?? "");
              return [key, value === "any" ? undefined : i >= 3 && value ? value + ":00Z" : value];
            }),
          ),
        });
      }}
    >
      <Choose
        label="Action"
        name="action"
        value={action}
        onChange={setAction}
        options={[
          { id: "any", label: "Any action" },
          ...Object.entries(actions).map(([id, label]) => ({ id, label })),
        ]}
      />
      <Combo name="actor_id" label="Actor" value={params.actor_id} options={actors} />
      <Choose
        label="Resource type"
        name="resource_type"
        value={resource}
        onChange={setResource}
        options={[
          { id: "any", label: "Any type" },
          ...Object.entries(resources).map(([id, label]) => ({ id, label })),
        ]}
      />
      {["since", "until"].map((key) => (
        <Field
          key={key}
          name={key}
          label={key === "since" ? "From (UTC)" : "Until (UTC)"}
          type="datetime-local"
          defaultValue={params[key]?.slice(0, 16)}
        />
      ))}
      <div className="row">
        <Button type="submit">Apply</Button>
        <Button
          variant="quiet"
          type="reset"
          onPress={() => {
            close();
            setAction("any");
            setResource("any");
            update({ event: undefined, ...Object.fromEntries(filters.map((f) => [f, undefined])) });
          }}
        >
          Clear
        </Button>
      </div>
    </Form>
  );
}
