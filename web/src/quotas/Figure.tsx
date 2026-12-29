import { Meter, Status } from "@parcel/ui";
import { comparison, facts, format, lessRoom, type Use, type Kind } from "./limits";
import s from "./Quotas.module.css";
export function Figure({
  use,
  kind,
  parents,
  defaults = false,
  admin = false,
  summary = false,
}: {
  use: Use;
  kind: Kind;
  parents?: { name: string; use: Use }[];
  defaults?: boolean;
  admin?: boolean;
  summary?: boolean;
}) {
  if (
    !Number.isFinite(kind === "bytes" ? use.used_bytes : use.object_count) ||
    !Number.isFinite(use[`reserved_${kind}`])
  )
    return <span>–</span>;
  const { stored, held, deleting, max, mark, share } = facts(use, kind);
  const less = parents && lessRoom(use, kind, parents);
  const tone = mark === 100 ? "danger" : mark ? "caution" : undefined;
  return (
    <div className={s.figure}>
      <span>
        {comparison(use, kind)}
        {defaults && max && <small> default</small>}
      </span>
      {max ? (
        <>
          <Meter
            tooltip={!!deleting}
            value={stored}
            held={held + deleting}
            max={max}
            tone={tone}
            label={
              format(kind, stored) +
              " stored, " +
              format(kind, held) +
              " held by uploads" +
              (deleting ? ", " + format(kind, deleting) + " deleted, still counted" : "") +
              ", of " +
              format(kind, max)
            }
          />
          {tone ? (
            <div className="row tight wrap">
              <Status tone={tone}>{mark === 100 ? "Quota reached" : share + "% of quota"}</Status>
              {mark === 100 && <small>{share}%</small>}
            </div>
          ) : (
            <small>{share}%</small>
          )}
          {less && <small>{less}</small>}
        </>
      ) : (
        admin && <small>No limit</small>
      )}
      {summary && !!deleting && <small>{format(kind, deleting)} of deleted objects still count.</small>}
    </div>
  );
}
