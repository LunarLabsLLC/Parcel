import { useState } from "react";
import { Check, Status, Time, initials, visibleName } from "@parcel/ui";
import { members, useCollection, type Membership, type Schema } from "../api/client";
import { Denied, Result } from "../api/Feedback";
import { ProviderEmail } from "../auth/providers/Providers";
import s from "../auth/providers/Methods.module.css";

export function List({
  rows,
  manage = false,
  joined = true,
}: {
  rows: Schema["Member"][];
  manage?: boolean;
  joined?: boolean;
}) {
  return (
    <table className={s.methods + " " + s.members} aria-label="Members">
      <thead>
        <tr>
          <th>Person</th>
          <th>Role</th>
          {manage && <th>Two-step sign-in</th>}
          {joined && <th>Joined</th>}
        </tr>
      </thead>
      <tbody>
        {rows.map((m) => (
          <tr key={m.user_id}>
            <th scope="row">
              <div className="row">
                <span className="avatar">{initials(m.name)}</span>
                <div className="grow">
                  {visibleName(m.name)}
                  <small>
                    <ProviderEmail email={m.email} />
                  </small>
                </div>
              </div>
            </th>
            <td>{m.role.name}</td>
            {manage && (
              <td>
                {m.two_step === "on" ? (
                  <Status tone="success">On</Status>
                ) : m.two_step === "shut_out" ? (
                  <Status tone="caution">Shut out</Status>
                ) : m.two_step === "off" ? (
                  <Status>Off</Status>
                ) : null}
              </td>
            )}
            {joined && (
              <td>
                <span className="phone">Joined </span>
                <Time day value={m.joined_at} />
              </td>
            )}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
export default function Members({ member }: { member: Membership }) {
  const [filter, set] = useState(false);
  const manage = member.permissions.includes("member:manage");
  const allowed = member.permissions.includes("member:read");
  const list = useCollection(members(member.organization.id, manage && filter), allowed);
  if (!allowed) return <Denied permission="member:read" />;
  return (
    <div className="scroll">
      <div className="content">
        {manage && (
          <div>
            <Check isSelected={filter} onChange={set}>
              Without two-step sign-in
            </Check>
          </div>
        )}
        <Result inline query={list} layout="table">
          {(rows) =>
            rows.length ? (
              <List rows={rows} manage={manage} />
            ) : (
              <p>{filter ? "Every member uses two-step sign-in." : "No members."}</p>
            )
          }
        </Result>
      </div>
    </div>
  );
}
