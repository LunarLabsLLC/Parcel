import { Status, Time, date } from "@parcel/ui";
import s from "../Sharing.module.css";
import { actor } from "../../activity/Actor";
import { status, type Share } from "../model";
export function Label({ link }: { link: Share }) {
  const { label, icon, tone } = status(link);
  return (
    <Status tone={tone} icon={icon}>
      {label}
    </Status>
  );
}
export function Expiration({ at }: { at: string | null }) {
  if (!at) return <>Never</>;
  const remaining = Math.ceil((Date.parse(at) - Date.now()) / 60000);
  if (remaining <= 0) return <Time day value={at} />;
  return (
    <time dateTime={at} title={date(at, true)}>
      in{" "}
      {remaining >= 1440
        ? Math.ceil(remaining / 1440) + " d"
        : remaining >= 60
          ? Math.ceil(remaining / 60) + " h"
          : remaining + " min"}
    </time>
  );
}
export function Creator({ by, self }: { by: Share["created_by"]; self?: boolean }) {
  return by ? (
    <span className={"row " + s.creator}>
      {actor({ actor: by })}
      <span className="truncate" title={by.name}>
        {by.name}
      </span>
      {self && <span style={{ flex: "none", color: "var(--pc-text-tertiary)" }}>· you</span>}
    </span>
  ) : (
    <>–</>
  );
}
export function Owner({ link, me }: { link: Share; me: string }) {
  const owner = link.owner;
  return (
    <div className="stack tight">
      {owner ? <Creator by={{ ...owner, type: "user" }} self={me === owner.id} /> : <small>–</small>}
      {link.created_by?.type === "api_key" && (
        <small>
          <Creator by={link.created_by} />
        </small>
      )}
    </div>
  );
}
export function downloads(link: Share) {
  return link.max_downloads ? link.downloads + " of " + link.max_downloads : String(link.downloads);
}
