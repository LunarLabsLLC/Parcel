import { Check, Choose, Icon } from "@parcel/ui";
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
function label(p: Permission) {
  if (p === "org.security.manage") return "Manage security";
  if (p === "shares.settings.manage") return "Manage settings";
  if (p === "project:grant") return "Give access";
  const value = p.replace(/^[^.:]+[.:]/, "").replace(".", " ");
  return value.charAt(0).toUpperCase() + value.slice(1);
}
export const describe = (p: Permission) =>
  Object.keys(groups).find((k) => groups[k].includes(p)) + ", " + label(p);
export const projectMember = "Sees only the projects they are given.";
export function RoleChoice({
  roles,
  permissions,
  value,
  onChange,
  kind,
  disabled,
  label = "Role",
}: {
  roles: Role[];
  permissions: Permission[];
  value: string;
  onChange: (id: string) => void;
  kind: "member" | "service_account" | "project";
  disabled?: boolean;
  label?: string;
}) {
  const selected = roles.find((r) => r.id === value);
  const list = roles.filter((r) => grantable(r, kind));
  const options = list.map((r) => ({
    id: r.id,
    label: r.name,
    detail: r.key === "project-member" ? projectMember : r.description,
    disabled: !holds(permissions, r, kind === "project"),
  }));
  return (
    <div className="stack tight">
      <Choose
        label={label}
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
  available,
  builtIn,
}: {
  value: Permission[];
  onChange?: (p: Permission[]) => void;
  available: Permission[];
  builtIn?: boolean;
}) {
  const blocked = Object.values(groups)
    .flat()
    .filter((p) => custom(p) && !available.includes(p));
  return (
    <section className="stack">
      <h2>Permissions</h2>
      {Object.entries(groups).map(([group, items]) => (
        <div key={group} className={s.group}>
          <b>{group}</b>
          <div className="stack tight">
            <div className="row wrap">
              {items
                .filter((p) => builtIn || custom(p))
                .map((p) => {
                  const has = value.includes(p),
                    locked = !builtIn && p === "org:read",
                    off = !available.includes(p);
                  return !onChange || locked ? (
                    <span className={has ? "row tight" : "row tight muted"} key={p}>
                      <Icon name={locked ? "lock" : has ? "tick" : "minus"} size="sm" />
                      {locked ? "Read, every role has it" : label(p)}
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
            {group === "Organization" && !builtIn && (
              <small>Deleting the organization and its security setting stay with owners.</small>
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
          You cannot give what you do not have yourself: {blocked.map(describe).join(" · ")}.
        </small>
      )}
      <small>In a project, only Projects, Buckets, Objects and Share links count.</small>
    </section>
  );
}
