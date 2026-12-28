import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import { Status, Time, initials, visibleName } from "@parcel/ui";
import { type Schema } from "../api/client";
import { ProviderEmail } from "../auth/providers/Providers";
import { usePage } from "../shell/location";
import s from "../auth/providers/Methods.module.css";

export function List<T extends Schema["Member"] | Schema["TeamMember"]>({
  rows,
  manage = false,
  joined = true,
  self,
  actions,
  open,
}: {
  rows: T[];
  self?: string;
  actions?: (m: T) => ReactNode;
  open?: boolean;
  manage?: boolean;
  joined?: boolean;
}) {
  const { path, search } = usePage();
  const team = rows.length > 0 && "lead" in rows[0];
  return (
    <table className={s.methods + " " + s.members} aria-label="Members">
      <thead>
        <tr>
          <th>Person</th>
          {!team && <th>Role</th>}
          {manage && <th>Two-step sign-in</th>}
          {joined && <th>{team ? "Added" : "Joined"}</th>}
          {actions && <th aria-label="Actions" />}
        </tr>
      </thead>
      <tbody>
        {rows.map((m) => (
          <tr key={m.user_id}>
            <th scope="row">
              <div className="row">
                <span className="avatar">{initials(m.name)}</span>
                <div className="grow">
                  {open ? (
                    <Link
                      to={path}
                      search={{
                        member: m.user_id,
                        without_two_step: search.get("without_two_step") ?? undefined,
                      }}
                    >
                      {visibleName(m.name)}
                    </Link>
                  ) : (
                    visibleName(m.name)
                  )}{" "}
                  {m.user_id === self && <Status>You</Status>}{" "}
                  {"lead" in m && m.lead && <Status>Lead</Status>}
                  <small>
                    <ProviderEmail email={m.email} />
                  </small>
                </div>
              </div>
            </th>
            {"role" in m && <td>{m.role.name}</td>}
            {manage && "two_step" in m && (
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
                <span className="phone">{team ? "Added " : "Joined "}</span>
                <Time day value={"joined_at" in m ? m.joined_at : m.added_at} />
              </td>
            )}
            {actions && <td>{actions(m)}</td>}
          </tr>
        ))}
      </tbody>
    </table>
  );
}
