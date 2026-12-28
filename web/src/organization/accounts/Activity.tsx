import { useState } from "react";
import { Empty, Panel, Time } from "@parcel/ui";
import { usePages, type Schema } from "../../api/client";
import { actionLabel } from "../../api/audit";
import { Result } from "../../api/Feedback";
import s from "../../activity/Activity.module.css";
import { EventFields, EventRow, keyFields } from "../../activity/Events";
import { ListStatus } from "../../shell/List";
export default function Activity({ org, id }: { org: string; id: string }) {
  const by = usePages(org, { actor_id: id }),
    about = usePages(org, { resource_id: id });
  const [selected, show] = useState<Schema["AuditEvent"]>();
  return (
    <Result query={by}>
      {(first) => (
        <Result query={about}>
          {(second) => {
            const events = Array.from(
              new Map(
                [...first.pages, ...second.pages].flatMap((p) => p.data).map((e) => [e.id, e]),
              ).values(),
            ).sort((a, b) => Date.parse(b.created_at) - Date.parse(a.created_at));
            return (
              <>
                <div className={s.body}>
                  {events.length ? (
                    events.map((e) => <EventRow key={e.id} e={e} recent open={() => show(e)} />)
                  ) : (
                    <Empty icon="activity" title="No activity yet">
                      Actions by this account and changes to it appear here.
                    </Empty>
                  )}
                </div>
                {[by, about].map(
                  (q, i) =>
                    q.hasNextPage && (
                      <ListStatus
                        key={q === by ? "by" : "about"}
                        count={q.data?.pages.flatMap((p) => p.data).length ?? 0}
                        query={q}
                      >
                        {i ? "Changes to this account" : "Actions by this account"}
                      </ListStatus>
                    ),
                )}
                {selected && (
                  <Panel title="Event details" close={() => show(undefined)}>
                    <h2>{actionLabel(selected.action, selected)}</h2>
                    <p>
                      {selected.actor.name} · {selected.resource.name}
                    </p>
                    <Time value={selected.created_at} absolute />
                    <EventFields fields={keyFields(selected.metadata.used_key)} />
                  </Panel>
                )}
              </>
            );
          }}
        </Result>
      )}
    </Result>
  );
}
