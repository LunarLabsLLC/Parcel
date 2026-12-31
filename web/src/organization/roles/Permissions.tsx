import { Check, Choose, Icon } from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import { label } from "../../access/Scopes";
import { uploadsPath, type Scope } from "../data";
import { custom, grantable, holds, type Permission, type Role } from "./rights";
import s from "../../access/Access.module.css";
const groups: Record<string, Permission[]> = {
  Organization: ["org:read", "org:update", "org:delete", "org.security.manage"],
  Members: ["member:read", "member:manage"],
  Roles: ["role:manage"],
  Teams: ["team:manage"],
  "Service accounts": ["service_account:manage"],
  "API keys": ["api_key:read", "api_key:create", "api_key:revoke"],
  "Audit log": ["audit:read"],
  Quotas: ["quota:manage"],
  Projects: ["project:read", "project:create", "project:update", "project:delete", "project:grant"],
  Buckets: ["bucket:read", "bucket:create", "bucket:update", "bucket:delete"],
  Objects: ["object:read", "object:write", "object:delete"],
  "Share links": [
    "shares.create",
    "shares.read.own",
    "shares.update.own",
    "shares.revoke.own",
    "shares.read.all",
    "shares.update.all",
    "shares.revoke.all",
    "shares.settings.manage",
  ],
};
function area(p: Permission) {
  const name = p.split(/[.:]/)[0].replaceAll("_", " ");
  return (
    Object.keys(groups).find((k) => groups[k].includes(p)) ?? name.charAt(0).toUpperCase() + name.slice(1)
  );
}
export const describe = (p: Permission) => area(p) + ", " + label(p);
export const projectMember = "Sees only the projects they are given.";
export function RoleChoice({
  roles,
  permissions,
  value,
  onChange,
  kind,
  disabled,
  error,
  label = "Role",
}: {
  roles: Role[];
  permissions: Permission[];
  value: string;
  onChange: (id: string) => void;
  kind: "member" | "service_account" | "project";
  disabled?: boolean;
  error?: string;
  label?: string;
}) {
  const selected = roles.find((r) => r.id === value);
  const list = roles.filter((r) => grantable(r, kind));
  const options = list.map((r, i) => {
    const disabled = !holds(permissions, r, kind === "project");
    return {
      divider: !r.built_in && !!list[i - 1]?.built_in,
      id: r.id,
      label: r.name,
      detail: disabled
        ? "Has permissions you do not have."
        : r.key === "project-member"
          ? projectMember
          : r.description,
      disabled,
    };
  });
  return (
    <div className="stack tight form">
      <Choose
        label={label}
        error={error}
        value={value}
        onChange={onChange}
        options={options}
        disabled={disabled}
        placeholder="Choose a role"
        hint={options.some((o) => o.disabled) ? "You cannot give permissions you do not have." : undefined}
      />
      {selected?.key === "project-member" ? (
        <small>{projectMember}</small>
      ) : (
        selected?.description && <small>{selected.description}</small>
      )}
    </div>
  );
}
export function Permissions({
  value,
  onChange,
  member,
  builtIn,
}: Pick<Scope, "member"> & {
  value: Permission[];
  onChange?: (p: Permission[]) => void;
  builtIn?: boolean;
}) {
  const available = member.permissions;
  const direct = onChange && value.includes("quota:manage") && !value.includes("bucket:read");
  const known = Object.values(groups).flat();
  const sections = { ...groups };
  for (const p of new Set([...value, ...available]))
    if (!known.includes(p)) sections[area(p)] = [...(sections[area(p)] ?? []), p];
  const blocked = Object.values(sections)
    .flat()
    .filter((p) => custom(p) && !available.includes(p));
  return (
    <section className="stack">
      <h2>Permissions</h2>
      {Object.entries(sections).map(([group, items]) => (
        <div key={group} className={s.group}>
          <b>{group}</b>
          <div className="stack tight">
            {(group === "Share links" ? [items.slice(0, 1), items.slice(1, 4), items.slice(4)] : [items]).map(
              (line) => (
                <div className="row wrap" key={line[0]}>
                  {line
                    .filter((p) => builtIn || custom(p))
                    .map((p) => {
                      const has = value.includes(p),
                        locked = !builtIn && p === "org:read",
                        off = !available.includes(p);
                      return !onChange || locked ? (
                        <span className={has ? "row tight" : "row tight muted"} key={p}>
                          <Icon name={locked ? "lock" : has ? "tick" : "minus"} size="sm" />
                          <span aria-hidden="true">{locked ? "Read, every role has it" : label(p)}</span>
                          <span className="sr">
                            {describe(p)}, {has ? "held" : "not held"}
                          </span>
                        </span>
                      ) : (
                        <Check
                          key={p}
                          aria-label={describe(p)}
                          aria-describedby={off ? "locked-permissions" : undefined}
                          isDisabled={off}
                          isSelected={has}
                          onChange={(v) => onChange(v ? [...value, p] : value.filter((x) => x !== p))}
                        >
                          {label(p)}
                        </Check>
                      );
                    })}
                </div>
              ),
            )}
            {group === "Organization" && !builtIn && (
              <small>Deleting the organization and its security setting stay with owners.</small>
            )}
            {group === "Quotas" && direct && (
              <small role="status">
                Without “{describe("bucket:read")}”, members can open{" "}
                <Link to={uploadsPath(member)} target="_blank" rel="noreferrer">
                  Running uploads
                </Link>{" "}
                only by its address.
              </small>
            )}
            {group === "Share links" && (
              <small>
                “All” includes a person’s own links. Every change or revocation of someone else’s link is in
                the audit log.
              </small>
            )}
          </div>
        </div>
      ))}
      {onChange && blocked.length > 0 && (
        <small id="locked-permissions">
          {blocked.length > 5
            ? `You do not have ${blocked.length} of these permissions yourself, so you cannot give them.`
            : `You cannot give what you do not have yourself: ${blocked.map(describe).join(" · ")}.`}
        </small>
      )}
      <small>In a project, only Projects, Buckets, Objects and Share links count.</small>
    </section>
  );
}
