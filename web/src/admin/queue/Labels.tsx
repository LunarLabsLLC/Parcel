import { Icon, Status } from "@parcel/ui";
import { type Case, severity, statuses, categories } from "./model";
export function Severity({ item, category }: { item: Case; category?: boolean }) {
  const tone = { critical: "danger", high: "caution", routine: "neutral" } as const;
  return (
    <Status tone={tone[item.severity]}>
      {severity[item.severity]}
      {category && " · " + categories[item.category]}
    </Status>
  );
}
export function State({ status }: { status: Case["status"] }) {
  return (
    <Status tone={status === "open" ? "caution" : status === "dismissed" ? "neutral" : "danger"}>
      {statuses[status]}
    </Status>
  );
}
export function Source({ source, reports }: { source: Case["source"]; reports?: number }) {
  const count = reports === undefined ? "Report" : reports + (reports === 1 ? " report" : " reports");
  return (
    <span className="row tight muted">
      <Icon name={source === "scanner" ? "scan" : "message-text"} />
      {source === "scanner" ? "Scanner" : count}
      {source === "scanner" && !!reports && <span> · {count}</span>}
    </span>
  );
}
export function Reach({ reach: r }: { reach: Case["reach"] }) {
  if (!r) return <Status>Not in bucket</Status>;
  const outside = r.public_link === "none" ? r.signed_links : r.public_link;
  if (outside === "blocked")
    return r.members === "blocked" ? (
      <Status tone="danger">Blocked</Status>
    ) : (
      <Status tone="caution">Links closed</Status>
    );
  if (outside === "awaiting_scan")
    return (
      <Status tone="info" icon="refresh-circle">
        Awaiting scan
      </Status>
    );
  if (outside === "unchecked") return <Status tone="caution">Served unchecked</Status>;
  return r.public_link === "open" ? (
    <Status icon="global">Public</Status>
  ) : (
    <Status icon="lock">Private</Status>
  );
}
