import { Time } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { actionLabel } from "../api/audit";
import { usePages } from "../api/client";
import { Result } from "../api/Feedback";

export default function KeyEvents({ org, id }: { org: string; id: string }) {
  const events = usePages(org, { resource_type: "api_key", resource_id: id });
  return (
    <Result query={events} permission="audit:read">
      {(data) => (
        <div className="table-scroll">
          <Table
            label="Key events"
            rows={data.pages.flatMap((page) => page.data)}
            id={(event) => event.id}
            empty="No events yet."
            columns={[
              { label: "Action", width: "44%", render: (event) => actionLabel(event.action) },
              { label: "Actor", render: (event) => event.actor.name },
              { label: "Time", render: (event) => <Time value={event.created_at} /> },
            ]}
          />
        </div>
      )}
    </Result>
  );
}
