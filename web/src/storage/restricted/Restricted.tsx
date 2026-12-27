import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Name, Panel, Time, bytes, copyText, useMedia, visibleName } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { usePaged } from "../../api/client";
import { OperatorMessage, Result } from "../../api/Feedback";
import { ListStatus } from "../../shell/List";
import { type Workspace, usePage } from "../../shell/location";
import { ObjectName, ObjectState } from "../object/State";
import { restricted, objectSearch, type RestrictedItem } from "./query";

export default function Restricted({ w }: { w: Workspace }) {
  const { go } = usePage();
  const query = usePaged([w.base + "/restricted-objects"], (page, signal) => restricted(w, page, signal));
  const [details, show] = useState<RestrictedItem>();
  const phone = useMedia("(max-width:47.9375rem)");
  const [feedback, say] = useState("");
  const path = (item: RestrictedItem) => w.root + "/storage/" + item.bucket_name;
  const open = (item: RestrictedItem) => go(path(item) + "?" + new URLSearchParams(objectSearch(item)));
  return (
    <Result
      query={query}
      permission="object:read"
      layout="table"
      failure="Restricted objects could not be read."
    >
      {(data) => {
        const rows = data.pages.flatMap((p) => p.data);
        if (!rows.length)
          return <p className="content muted">No object of this project is under review or quarantined.</p>;
        return (
          <>
            <div className="stack tight" style={{ padding: "var(--pc-space-4) var(--pc-gutter)" }}>
              <h2>Restricted objects</h2>
              <p className="small muted">
                Objects of this project that the operator of {location.host} is reviewing or has quarantined.
              </p>
            </div>
            <div className="table-scroll">
              <Table
                label="Restricted objects"
                rows={rows}
                id={(r) => r.object.id}
                rowName={(r) => visibleName(r.object.key)}
                open={open}
                columns={[
                  {
                    label: "Object",
                    render: (r) => <ObjectName path={r.object.key} type={r.object.content_type} />,
                  },
                  {
                    label: "State",
                    width: phone ? "8.25rem" : "10rem",
                    render: (r) => <ObjectState item={r.object} />,
                  },
                  {
                    label: "Bucket",
                    hide: "phone",
                    width: "10rem",
                    render: (r) => (
                      <Link className="resource" to={path(r)}>
                        {r.bucket_name}
                      </Link>
                    ),
                  },
                  {
                    label: "Changed",
                    hide: "phone",
                    width: "8rem",
                    render: (r) => <Time value={r.object.updated_at} />,
                  },
                  {
                    label: "Size",
                    hide: "tablet",
                    width: "7rem",
                    numeric: true,
                    render: (r) => bytes(r.object.size),
                  },
                  {
                    label: "Message from the operator",
                    hide: "desktop",
                    render: (r) => (
                      <div className="row">
                        <Name value={r.object.moderation_notice ?? ""} />
                      </div>
                    ),
                  },
                ]}
                actions={(r) => [
                  { label: "Open object", icon: "document-text", run: () => open(r) },
                  { label: "Open bucket", icon: "folder-2", run: () => go(path(r)) },
                  phone && { label: "Object details", icon: "info-circle", run: () => show(r) },
                  {
                    label: "Copy key",
                    icon: "copy",
                    run: async () => {
                      try {
                        await copyText(r.object.key);
                        say("Key copied");
                      } catch {
                        say("Could not copy the key.");
                      }
                      setTimeout(() => say(""), 2500);
                    },
                  },
                ]}
              />
            </div>
            <ListStatus
              query={query}
              count={rows.length}
              end={
                <Link to={w.root + "/activity"} search={{ action: "object.remove" }}>
                  Removed objects are in Activity
                </Link>
              }
            >
              {feedback && <span role="status">{feedback}</span>}
            </ListStatus>
            {details && (
              <Panel title="Object details" close={() => show(undefined)}>
                <code>{visibleName(details.object.key)}</code>
                <ObjectState item={details.object} />
                <Link to={path(details)}>{details.bucket_name}</Link>
                <p>
                  {bytes(details.object.size)} · <Time absolute value={details.object.updated_at} />
                </p>
                <OperatorMessage notice={details.object.moderation_notice} />
                <Button onPress={() => open(details)}>Open object</Button>
              </Panel>
            )}
          </>
        );
      }}
    </Result>
  );
}
