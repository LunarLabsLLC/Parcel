import { Check } from "@parcel/ui";
import type { Schema } from "../api/client";
import s from "./Access.module.css";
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
  missing,
}: {
  scopes: T[];
  setScopes: (v: T[]) => void;
  can: (scope: T) => boolean;
  service?: boolean;
  missing?: (scope: T) => string | undefined;
}) {
  const allGroups = service ? { ...groups, "Who has access": accessScopes } : groups;
  return (
    <div className="stack">
      <h3>Permissions</h3>
      {Object.entries(allGroups).map(([area, all]) => {
        const permissions = (all as T[]).filter(can);
        return permissions.length ? (
          <div key={area} className={s.group}>
            <b>{area}</b>
            <div className={service ? s.serviceScopes : area === "Share links" ? s.scopes : "row wrap"}>
              {permissions.map((scope) => (
                <Check
                  key={scope}
                  aria-label={scope}
                  isSelected={scopes.includes(scope)}
                  onChange={(v) => setScopes(v ? [...scopes, scope] : scopes.filter((s) => s !== scope))}
                >
                  <span className="stack tight">
                    {area === "Who has access"
                      ? scope === "project:grant"
                        ? "Give project access"
                        : "Manage " + scope.split(":")[0] + "s"
                      : (scope.split(":")[1] ?? scope.slice(7).replaceAll(".", " ")).replace(/^./, (c) =>
                          c.toUpperCase(),
                        )}
                    {missing?.(scope) && <small>{missing(scope)}</small>}
                  </span>
                </Check>
              ))}
            </div>
          </div>
        ) : null;
      })}
    </div>
  );
}
