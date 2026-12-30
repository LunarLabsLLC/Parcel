import { Link } from "@tanstack/react-router";
import { Icon, Status, Tile, Time, bytes, visibleName } from "@parcel/ui";
import { ObjectState } from "../storage/object/State";
import { useRestricted, objectSearch } from "../storage/restricted/query";
import { ApiError, buckets, keys, useCollection } from "../api/client";
import { Failure, Result } from "../api/Feedback";
import type { Workspace } from "./location";
import { orgRoot } from "../organization/data";
import { Figure } from "../quotas/Figure";
import { comparison, facts, kinds, lastMark, noun, type Use } from "../quotas/limits";
import { canRead, useProjectUsage, useUsage } from "../quotas/queries";
import { BucketTable } from "../storage/buckets/Buckets";
import { Recent } from "../activity/Events";
import s from "./Overview.module.css";

export function Overview({ w }: { w: Workspace }) {
  const restrictions = useRestricted(w);
  const denied = restrictions.error instanceof ApiError && restrictions.error.problem.status === 403;
  const flagged = denied ? [] : (restrictions.data?.data ?? []);
  const attention = flagged.slice(0, 5);
  const more = flagged.length > 5;
  const error = denied ? null : restrictions.error;
  const q = useCollection(buckets(w.org, w.project.id), w.can("bucket:read"));
  const usage = useUsage(w.member);
  const project = useProjectUsage(w.org, w.project.id, w.can("bucket:read"));
  const organization = canRead(w.member) && !usage.error ? usage.data?.pages[0] : undefined;
  const target = orgRoot(w.member) + "/usage";
  const threshold = organization ? lastMark(organization.notice_percents) : 1;
  function warnings(use: Use | undefined, name: string, area: string, href: string) {
    if (!use) return [];
    return kinds.flatMap((k) => {
      const { mark, share } = facts(use, k);
      if (!mark || mark < threshold) return [];
      const status =
        mark === 100
          ? (k === "bytes" ? "Storage" : "Object") + " quota reached"
          : share + "% of " + noun(k) + " quota";
      return (
        <div className="row wrap" key={area + name + k}>
          <Status tone={mark === 100 ? "danger" : "caution"}>{status}</Status>
          <span>{name}</span>
          <small>{area}</small>
          <Link className={s.end} to={href}>
            Open
          </Link>
        </div>
      );
    });
  }
  const credentials = useCollection(keys(w.org), w.can("api_key:read"));
  const expiring =
    credentials.data?.filter(
      (key) =>
        !key.revoked_at &&
        (!key.project_id || key.project_id === w.project.id) &&
        key.expires_at &&
        Date.parse(key.expires_at) > Date.now() &&
        Date.parse(key.expires_at) <= Date.now() + 14 * 86400000,
    ) ?? [];
  return (
    <div className="scroll">
      <div className="content">
        <div className="stack tight">
          <h2 className={s.title}>{w.project.name}</h2>
          <p className="muted small">
            {w.member.organization.name} · Created <Time day value={w.project.created_at} />
          </p>
          {w.project.description && <p>{w.project.description}</p>}
        </div>
        {w.can("bucket:read") && (
          <Result query={q} permission="bucket:read">
            {(items) => {
              const full = [
                ...warnings(organization?.total, w.member.organization.name, "Organization", target),
                ...warnings(
                  project.data,
                  w.project.name,
                  "Project",
                  organization ? target : w.root + "/storage",
                ),
                ...items.flatMap((b) =>
                  b.attachment ? [] : warnings(b, b.name, "Object storage", w.root + "/storage/" + b.name),
                ),
              ];
              const count =
                full.length +
                items.filter((b) => b.reserved_bytes > 0).length +
                expiring.length +
                attention.length;
              const objects = (quarantine: boolean) =>
                attention
                  .filter((r) => (r.object.moderation_state === "quarantined") === quarantine)
                  .map((r) => (
                    <div className="row wrap" key={r.object.id}>
                      <ObjectState item={r.object} />
                      <span>
                        {visibleName(r.object.key.split("/").at(-1) || r.object.key)} is{" "}
                        {quarantine ? "quarantined" : "under review"}
                      </span>
                      <small>Object storage · {r.bucket_name}</small>
                      <Link
                        className={s.end}
                        to={w.root + "/storage/" + r.bucket_name}
                        search={objectSearch(r)}
                      >
                        Open
                      </Link>
                    </div>
                  ));
              return items.length ? (
                <>
                  <Result query={project} permission="bucket:read">
                    {(data) => (
                      <dl className={s.totals}>
                        {kinds.map((kind) => (
                          <div key={kind}>
                            <dt>{kind === "bytes" ? "Storage" : "Objects"}</dt>
                            <dd>
                              <Figure summary use={data} kind={kind} />
                            </dd>
                          </div>
                        ))}
                      </dl>
                    )}
                  </Result>
                  {organization && (
                    <small>
                      {w.member.organization.name} uses {comparison(organization.total, "bytes")} and{" "}
                      {comparison(organization.total, "objects")} objects.{" "}
                      <Link to={target}>Usage and quotas</Link>
                    </small>
                  )}
                  {canRead(w.member) && <Failure error={usage.error} retry={usage.refetch} />}

                  <section className="stack">
                    <h3>
                      Needs attention{" "}
                      {count > 0 && (
                        <small>
                          {count}
                          {more && "+"}
                        </small>
                      )}
                    </h3>
                    {objects(true)}
                    {full}
                    {objects(false)}
                    {more && (
                      <div className="row wrap">
                        More objects are restricted
                        <Link className={s.end} to={w.root + "/storage/-/restricted"}>
                          View all
                        </Link>
                      </div>
                    )}
                    <Failure error={error} retry={restrictions.refetch} />
                    {items
                      .filter((b) => b.reserved_bytes > 0)
                      .map((b) => (
                        <div className="row wrap" key={b.id}>
                          <Status tone="caution">{bytes(b.reserved_bytes)} held by uploads</Status>
                          <Link to={w.root + "/storage/" + b.name}>{b.name}</Link>
                          {w.can("object:write") && (
                            <Link
                              className={s.end}
                              to={w.root + "/storage/" + b.name}
                              search={{ uploads: "1" }}
                            >
                              Review uploads
                            </Link>
                          )}
                        </div>
                      ))}
                    {expiring.map((key) => (
                      <div className="row wrap" key={key.id}>
                        <Status tone="caution">
                          Expires <Time day value={key.expires_at!} />
                        </Status>
                        <Link to={w.root + "/access"} search={{ key: key.id }}>
                          {visibleName(key.name)}
                        </Link>
                        <Link className={s.end} to={w.root + "/access"} search={{ key: key.id }}>
                          Review key
                        </Link>
                      </div>
                    ))}
                    <Failure error={credentials.error} retry={credentials.refetch} />
                    {!attention.length &&
                      !error &&
                      !restrictions.isFetching &&
                      !full.length &&
                      !expiring.length &&
                      !items.some((b) => b.reserved_bytes) &&
                      !credentials.isFetching &&
                      !credentials.error && <p className="muted small">Nothing needs attention</p>}
                  </section>
                  <section className="stack">
                    <h3 className="row wrap">
                      <Tile icon="folder-2" tone="blue" />
                      Object storage{" "}
                      <small>
                        {items.length} · {items.filter((b) => b.visibility === "public").length} public
                      </small>
                      <Link className={s.end} to={w.root + "/storage"}>
                        Manage buckets
                      </Link>
                    </h3>
                    <div className={"table-scroll " + s.buckets}>
                      <BucketTable rows={items} w={w} />
                    </div>
                  </section>
                </>
              ) : (
                <section className="stack">
                  <h3>Set up this project</h3>
                  <Link className={s.setup} to={w.root + "/storage"}>
                    <Tile icon="folder-2" tone="blue" size="lg" />
                    <span className="grow stack tight">
                      <b>Object storage</b>
                      <small>Create a bucket to store your first objects.</small>
                    </span>
                    <Icon name="arrow-right3" />
                  </Link>
                  {w.can("api_key:read") && (
                    <Link className={s.setup} to={w.root + "/access"}>
                      <Tile icon="key" size="lg" />
                      <span className="grow stack tight">
                        <b>API keys</b>
                        <small>Give a service access to this project.</small>
                      </span>
                      <Icon name="arrow-right3" />
                    </Link>
                  )}
                </section>
              );
            }}
          </Result>
        )}
        {w.can("audit:read") && <Recent w={w} />}
      </div>
    </div>
  );
}
