import { Name, Tile, Status } from "@parcel/ui";
import type { Stored } from "../../api/client";
export function fileTile(item: Pick<Stored, "content_type">, size: "xs" | "sm" | "lg" | "xl" = "sm") {
  const type = item.content_type;
  if (type.startsWith("image/")) return <Tile size={size} icon="image" tone="rose" />;
  if (/^(audio|video)\//.test(type)) return <Tile size={size} icon="video-square" tone="coral" />;
  if (/zip|gzip|tar|compressed/.test(type)) return <Tile size={size} icon="box" tone="amber" />;
  if (/json|javascript|xml/.test(type)) return <Tile size={size} icon="code" tone="blue" />;
  return <Tile size={size} icon="document-text" tone={type.startsWith("text/") ? "blue" : "neutral"} />;
}
export function ObjectName({ path, type = "" }: { path: string; type?: string }) {
  return (
    <div className="row">
      {fileTile({ content_type: type }, "xs")}
      <Name code title={path} value={path.split("/").at(-1) || path} />
    </div>
  );
}
export const states = {
  pending: {
    label: "Awaiting scan",
    tone: "info",
    icon: "refresh-circle",
    message:
      "This object is waiting for a scan. Its public and signed links may answer 503 until the scan finishes. Members can open it here.",
  },
  error: {
    label: "Scan delayed",
    tone: "caution",
    icon: "warning",
    message:
      "The last scan of this object did not finish. Parcel tries again on its own. Its public and signed links may answer 503 until a scan succeeds.",
  },
  flagged: {
    label: "Under review",
    tone: "caution",
    icon: "warning",
    message:
      "The operator of this instance is reviewing this object. Its public and signed links are closed until they decide. Members can still download it.",
  },
  quarantined: {
    label: "Quarantined",
    tone: "danger",
    icon: "danger",
    message:
      "The operator of this instance has blocked this object. Nobody can download, replace, change or delete it.",
  },
  clean: null,
  unscanned: null,
} as const;
export function hasStatus(item: Stored) {
  return !!states[item.moderation_state];
}
export function ObjectState({ item }: { item: Stored }) {
  const state = states[item.moderation_state];
  return (
    state && (
      <Status tone={state.tone} icon={state.icon}>
        {state.label}
      </Status>
    )
  );
}
