import { useState } from "react";
import { Button, Status, initials, Field, ListBox, ListBoxItem, Panel } from "@parcel/ui";
import { Offline } from "../api/Feedback";
import s from "./Stage.module.css";
import { client, type Schema } from "../api/client";
import { orgPath, usePage } from "../shell/location";
import { LoginForm, ProjectForm, Stage } from "./Stage";

export function Expired({
  me,
  close,
  changeIdentity,
}: {
  changeIdentity: () => void;
  me: Schema["Me"];
  close: () => void;
}) {
  return (
    <Panel locked title="Sign in again" close={close}>
      <p>Your session expired. Sign in to continue.</p>
      <Offline />
      <LoginForm
        email={me.user.email}
        resume={(user) => {
          if (user.user.id !== me.user.id) {
            changeIdentity();
            return;
          }
          client.setQueryData(["/me"], user);
          void client.invalidateQueries();
          close();
        }}
      />
    </Panel>
  );
}
export function Organizations({ me }: { me: Schema["Me"] }) {
  const { go } = usePage();
  const [creating, create] = useState(false);
  const [filter, set] = useState("");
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
        {({ organization: o, role }) => (
          <ListBoxItem className="option" id={orgPath(o)} textValue={o.name}>
            <span className="tile">{initials(o.name)}</span>
            <span className="grow truncate">
              <b>{o.name}</b>
              <br />
              <code>{o.slug}</code>
            </span>
            {o.suspended ? (
              <Status tone="danger">Suspended</Status>
            ) : (
              <small>{o.kind === "personal" ? "Personal" : role.name}</small>
            )}
          </ListBoxItem>
        )}
      </ListBox>
      <Button icon="add" onPress={() => create(true)}>
        Create organization
      </Button>
      {creating && (
        <Panel title="Create organization" close={() => create(false)}>
          <ProjectForm close={() => create(false)} />
        </Panel>
      )}
    </Stage>
  );
}
