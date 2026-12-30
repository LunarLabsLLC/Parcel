import { useState } from "react";
import { Button, Status, initials, Field, ListBox, ListBoxItem, Panel } from "@parcel/ui";
import Recent from "./steps/Recent";
import s from "./Stage.module.css";
import { client, type Schema } from "../api/client";
import { orgPath, usePage } from "../shell/location";
import { ProjectForm } from "./Welcome";
import { Stage } from "./Stage";

export function Expired({ me, close }: { me: Schema["Me"]; close: () => void }) {
  return (
    <Recent
      user={me.user}
      expired
      exit={() => location.replace("/login")}
      done={() => {
        void client.invalidateQueries();
        window.dispatchEvent(new Event("parcel-session-restored"));
        close();
      }}
    />
  );
}

export function Organizations({ me }: { me: Schema["Me"] }) {
  const { go } = usePage();
  const [creating, create] = useState(false);
  const [filter, set] = useState("");
  const allowance = me.organization_limit;
  const full = !!allowance && allowance.created >= allowance.limit;
  const members = me.organizations
    .filter((m) =>
      (m.organization.name + " " + m.organization.slug).toLowerCase().includes(filter.toLowerCase()),
    )
    .sort((a, b) => a.organization.kind.localeCompare(b.organization.kind));
  return (
    <Stage plain title="Choose an organization">
      {me.organizations.length > 7 && (
        <Field label="Filter organizations" value={filter} onChange={set} icon="search-normal" />
      )}
      <ListBox
        className={s.organizations}
        aria-label="Organizations"
        autoFocus="first"
        items={members}
        renderEmptyState={() => "No organizations match."}
        onAction={(id) => go("/?org=" + id)}
      >
        {({ organization: o, role, two_step_setup_needed }) => (
          <ListBoxItem className="option" id={orgPath(o)} textValue={o.name}>
            <span className="tile">{initials(o.name)}</span>
            <span className="grow truncate">
              <b>{o.name}</b>
              <br />
              <code>{o.slug}</code>
            </span>
            {o.suspended ? (
              <Status tone="danger">Suspended</Status>
            ) : two_step_setup_needed ? (
              <Status tone="caution">Set-up needed</Status>
            ) : (
              <small>{o.kind === "personal" ? "Personal" : role.name}</small>
            )}
          </ListBoxItem>
        )}
      </ListBox>
      <Button
        icon="add"
        isDisabled={full}
        aria-describedby={full ? "creation-limit" : undefined}
        onPress={() => create(true)}
      >
        Create organization
      </Button>
      {full && (
        <small id="creation-limit">
          You created {allowance.created}{" "}
          {allowance.created === 1 ? "organization that still exists" : "organizations that still exist"}, and
          your limit is {allowance.limit}. To create another,{" "}
          {allowance.limit > 0 &&
            (allowance.created === 1
              ? "delete it or "
              : "delete " +
                (allowance.created === allowance.limit ? "one" : allowance.created - allowance.limit + 1) +
                " of them or ")}
          ask the operator of {location.host}. An organization that you created counts for as long as it
          exists, also after you left it.
        </small>
      )}
      {creating && (
        <Panel title="Create organization" close={() => create(false)}>
          <ProjectForm close={() => create(false)} />
        </Panel>
      )}
    </Stage>
  );
}
