import { lazy, Suspense, useState } from "react";
import { Button, Loading, Notice, Tag, bytes } from "@parcel/ui";
import { OperatorLink } from "./Fields";
import { AskOperator, Denied, Result } from "../api/Feedback";
import { useOnline } from "../api/client";
import { Link } from "@tanstack/react-router";
import { orgRoot, type Scope } from "../organization/data";
import { Header } from "../shell/Header";
import { ListStatus } from "../shell/List";
import { canRead, canChange, useUsage } from "./queries";
import { deletionTime, facts, kinds, format, noun, value, lastMark, type Total } from "./limits";
import type { ChangeTarget } from "./Change";
import { Figure } from "./Figure";
import { Projects } from "./Projects";
import overview from "../shell/Overview.module.css";
import s from "./Quotas.module.css";

const Change = lazy(() => import("./Change"));
function Quotas({ total, name, operator }: { total: Total; name: string; operator: boolean }) {
  return (
    <>
      <div className={s.matrix}>
        <div>
          <h3>Quotas of {name}</h3>
          <small>Storage</small>
          <small>Objects</small>
        </div>
        {[false, true].map((instance) => (
          <div key={String(instance)}>
            <div>
              {instance ? (
                <>
                  Allowed by the operator of {location.host}
                  {operator && (
                    <div>
                      <OperatorLink />
                    </div>
                  )}
                </>
              ) : (
                "Set by " + name
              )}
            </div>
            {kinds.map((k) => {
              const own = total[`quota_${k}`],
                allowed = total[`instance_quota_${k}`],
                limit = total[`limit_${k}`];
              const n = instance ? allowed : own;
              return (
                <span key={k} className="row wrap">
                  {n ? format(k, n) : instance ? "No limit" : "None"}
                  {limit !== null && (limit === allowed) === instance && <Tag>In effect</Tag>}
                </span>
              );
            })}
          </div>
        ))}
      </div>
      {kinds.map((k) => {
        const own = total[`quota_${k}`],
          allowed = total[`instance_quota_${k}`];
        return (
          own &&
          allowed &&
          own > allowed && (
            <small key={k}>
              The operator allows less than {name} set for itself, so {value(k, allowed)} counts.{" "}
              {value(k, own)} counts again when the operator allows that much.
            </small>
          )
        );
      })}
    </>
  );
}
export default function Usage(scope: Scope) {
  const { member, me } = scope;
  const { name } = member.organization;
  const query = useUsage(member);
  const online = useOnline();
  const [target, edit] = useState<ChangeTarget>();
  if (!canRead(member)) return <Denied permission="bucket:read" />;
  const manage = canChange(member);
  const uploads = orgRoot(member) + "/usage/uploads";
  const change = manage ? (
    <Button
      onPress={() => {
        edit({});
        void query.refetch();
      }}
      isDisabled={!online}
      tip={online ? undefined : "Connection lost."}
    >
      Change quotas
    </Button>
  ) : null;
  return (
    <Result query={query} permission="bucket:read" layout="usage">
      {({ pages }) => {
        const { total, notice_percents, project_count } = pages[0];
        const rows = Array.from(new Map(pages.flatMap((p) => p.data).map((p) => [p.id, p])).values());
        const last = lastMark(notice_percents);
        return (
          <>
            <Header>{change}</Header>
            <div className="scroll">
              <div className="content">
                <dl className={overview.totals + " " + s.summary}>
                  {kinds.map((k) => (
                    <div key={k}>
                      <dt>{k === "bytes" ? "Storage" : "Objects"}</dt>
                      <dd>
                        <Figure summary use={total} kind={k} />
                      </dd>
                    </div>
                  ))}
                  <div>
                    <dt>Held by uploads</dt>
                    <dd>{bytes(total.reserved_bytes)}</dd>
                    {manage && (
                      <dd>
                        <small>
                          <Link to={uploads}>Running uploads</Link>
                        </small>
                      </dd>
                    )}
                  </div>
                </dl>
                <section className="stack">
                  <Quotas total={total} name={name} operator={me.user.instance_admin} />
                  {kinds.map((k) => {
                    const { mark, share, count, max } = facts(total, k);
                    if (!max || !mark || mark < last) return null;
                    const allowed = total[`instance_quota_${k}`];
                    const who = !manage && " An owner or an admin of " + name + " can do this.";
                    return (
                      <Notice key={k} tone={mark === 100 ? "danger" : "caution"}>
                        <div className="stack tight">
                          <b>
                            {mark === 100
                              ? "The " + noun(k) + " quota of " + name + " is reached"
                              : name + " is at " + share + "% of its " + noun(k) + " quota"}
                          </b>
                          {count > max && (
                            <p>
                              {name} uses {value(k, count - max)} more than its {noun(k)} quota of{" "}
                              {value(k, max)}. New uploads are refused until that much is deleted or the quota
                              is raised. Downloads, links and deleting still work.
                            </p>
                          )}
                          <p>
                            End {manage ? <Link to={uploads}>running uploads</Link> : "running uploads"},
                            abort unfinished uploads or delete objects to make room.{" "}
                            {k === "bytes" && deletionTime + " "}Give a project or a bucket a quota of its own
                            so it cannot fill {name}.{who}
                          </p>
                          {max === allowed ? (
                            me.user.instance_admin ? (
                              <OperatorLink />
                            ) : (
                              <AskOperator />
                            )
                          ) : (
                            <div className="row wrap">
                              Raise the quota of {name}
                              {allowed ? " up to the " + value(k, allowed) + " that the operator allows" : ""}
                              .{who || change}
                            </div>
                          )}
                        </div>
                      </Notice>
                    );
                  })}
                </section>
                {rows.length ? (
                  <h3>
                    Projects <small>{project_count.toLocaleString()}</small>
                  </h3>
                ) : (
                  <p>
                    {member.permissions.includes("project:read")
                      ? name + " has no projects yet."
                      : "No projects to show."}
                  </p>
                )}
              </div>
              {!!rows.length && <Projects rows={rows} member={member} total={total} edit={edit} />}
              {query.hasNextPage && <ListStatus query={query} count={rows.length} />}
            </div>
            {target && (
              <Suspense fallback={<Loading />}>
                <Change {...scope} {...target} total={total} close={() => edit(undefined)} />
              </Suspense>
            )}
          </>
        );
      }}
    </Result>
  );
}
