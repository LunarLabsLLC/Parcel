import { lazy, Suspense, type ComponentProps } from "react";
import { Status, Loading } from "@parcel/ui";
import { type Schema } from "../api/client";
import type { Workspace } from "../shell/location";
import { duration } from "../sharing/model";
import { period, type Rules } from "../sharing/rules";
const Dialog = lazy(() => import("./ChangeExpiry"));
export function ChangeExpiry(props: ComponentProps<typeof Dialog>) {
  return (
    <Suspense fallback={<Loading />}>
      <Dialog {...props} />
    </Suspense>
  );
}
type Key = Schema["ApiKey"];
export function mayChange(w: Workspace, k: Key) {
  return (
    !k.revoked_at &&
    k.scopes.includes("shares.create") &&
    (k.created_by.id === w.me.user.id || w.can("shares.settings.manage"))
  );
}
export const keyDuration = (value: string) => (value === "follow" ? null : (duration(value) ?? 0));
export function Lifetime({ rules, item }: { rules?: Rules; item: Key }) {
  const saved = item.share_expires_in_seconds;
  if (saved === null && !item.project_id) return <>Follow each project</>;
  if (saved === null && !rules) return <>–</>;
  const capped = !!rules?.limit && saved !== null && (!saved || saved > rules.limit);
  const value = saved ?? rules?.default_expires_in_seconds;
  return (
    <span
      title={
        capped
          ? "This key asks for " +
            (saved ? period(saved) : "no expiry") +
            ". " +
            rules.level +
            " allows " +
            period(rules.limit) +
            ", and the limit wins."
          : undefined
      }
    >
      {value ? period(value) : "Never"}{" "}
      <small>
        ·{" "}
        {saved === null
          ? rules?.source("default_expires_in_seconds") === "This instance"
            ? "project"
            : rules?.source("default_expires_in_seconds")
          : "this key"}
      </small>
      {capped && (
        <Status icon="warning" tone="caution">
          Limited
        </Status>
      )}
    </span>
  );
}
