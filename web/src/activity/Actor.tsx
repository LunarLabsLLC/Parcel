import { Tile, Icon } from "@parcel/ui";
import type { Schema } from "../api/client";
export function actor(e: Pick<Schema["AuditEvent"], "actor">) {
  if (e.actor.type === "service_account") return <Tile icon="cpu" size="xs" />;
  if (e.actor.type === "system" && e.actor.name === "Instance operator")
    return <Icon name="shield-security" />;
  return e.actor.type === "user" ? (
    <span className="avatar">{e.actor.name[0]?.toUpperCase()}</span>
  ) : (
    <Icon
      name={
        e.actor.type === "api_key" || e.actor.type === "s3_key"
          ? "key"
          : e.actor.type === "signed_url"
            ? "link-2"
            : "setting-2"
      }
    />
  );
}
