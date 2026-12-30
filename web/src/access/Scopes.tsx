import { useId } from "react";
import { Check } from "@parcel/ui";
import type { Schema } from "../api/client";
import s from "./Access.module.css";
export function label(p: Schema["Permission"]) {
  if (p === "org.security.manage") return "Manage security";
  if (p === "shares.settings.manage") return "Manage settings";
  if (p === "project:grant") return "Give access";
  const value = p.replace(/^[^.:]+[.:]/, "").replaceAll(/[._]/g, " ");
  return value.charAt(0).toUpperCase() + value.slice(1);
}

type Scope = Schema["Scope"];
const groups: Record<string, Scope[]> = {
  Organization: ["org:read", "org:update"],
  Members: ["member:read"],
  "API keys": ["api_key:read"],
  "Audit log": ["audit:read"],
  Projects: ["project:read", "project:create", "project:update", "project:delete"],
  Buckets: ["bucket:read", "bucket:create", "bucket:update", "bucket:delete"],
  Objects: ["object:read", "object:write", "object:delete"],
  "Share links": [
    "shares.create",
    "shares.read.own",
    "shares.read.all",
    "shares.update.own",
    "shares.update.all",
    "shares.revoke.own",
    "shares.revoke.all",
  ],
};

export const accessScopes: Schema["ServiceAccountScope"][] = [
  "member:manage",
  "role:manage",
  "team:manage",
  "project:grant",
];
export function Scopes<T extends Schema["ServiceAccountScope"]>({
  scopes,
  setScopes,
  can,
  service,
  account,
}: {
  scopes: T[];
  setScopes: (v: T[]) => void;
  can: (scope: T) => boolean;
  service?: boolean;
  account?: { name: string; permissions: Schema["Permission"][] };
}) {
  const id = useId();
  const allGroups = service ? { ...groups, "Who has access": accessScopes } : groups;
  const offered = (Object.values(allGroups).flat() as T[]).filter(can);
  const held = account ? offered.filter((s) => account.permissions.includes(s)).length : offered.length;
  return (
    <div className="stack">
      <h3>Permissions</h3>
      {account && held < offered.length && (
        <p className="small" id={id}>
          {account.name} has {held} of these scopes now. The others are marked “not now” and do nothing until
          it gets them.
        </p>
      )}
      {Object.entries(allGroups).map(([area, all]) => {
        const permissions = (all as T[]).filter(can);
        return permissions.length ? (
          <div key={area} className={s.group}>
            <b>{area}</b>
            <div className={service ? s.serviceScopes : area === "Share links" ? s.scopes : "row wrap"}>
              {permissions.map((scope) => {
                const name =
                  area === "Who has access"
                    ? scope === "project:grant"
                      ? "Give project access"
                      : "Manage " + scope.split(":")[0] + "s"
                    : label(scope);
                const hint = account && !account.permissions.includes(scope);
                return (
                  <Check
                    key={scope}
                    aria-label={area + ", " + name}
                    aria-describedby={hint ? `${id} ${id + scope}` : undefined}
                    isSelected={scopes.includes(scope)}
                    onChange={(v) => setScopes(v ? [...scopes, scope] : scopes.filter((s) => s !== scope))}
                  >
                    <span className="row tight wrap">
                      {name}
                      {hint && (
                        <small id={id + scope} className="muted">
                          not now
                        </small>
                      )}
                    </span>
                  </Check>
                );
              })}
            </div>
          </div>
        ) : null;
      })}
    </div>
  );
}
