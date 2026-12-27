import {
  Button,
  Copy,
  Icon,
  Name,
  Notice,
  Time,
  bytes,
  date,
  visibleName,
  Status,
  initials,
} from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import { Fragment, useEffect, useRef, useState, type ReactNode } from "react";
import { api, ApiError, useGet, type Schema } from "../../api/client";
import { Result, Unavailable } from "../../api/Feedback";
import { actor } from "../../activity/Actor";
import { Header } from "../../shell/Header";
import { useKeys, usePage } from "../../shell/location";
import { usePreferences } from "../../account/preferences";
import { fileTile } from "../../storage/object/State";
import { moderation } from "../access";
import { useQueue } from "../queue/useQueue";
import { categories, casePath, caseKeys, neighbours, nextOpen, statuses } from "../queue/model";
import { Severity, Source, State } from "../queue/Labels";
import { Decisions } from "./Decision";
import { isAttached } from "./decisions";
import s from "./Case.module.css";

type Detail = Schema["ModerationCaseDetail"];
const names: Record<string, string> = {
  "moderation.case_open": "Opened case",
  "moderation.report": "Received report",
  "moderation.dismiss": "Dismissed case",
  "moderation.quarantine": "Quarantined object",
  "moderation.remove": "Removed object",
  "moderation.suspend_owner": "Suspended organization",
  "moderation.place_hold": "Placed legal hold",
  "moderation.release_hold": "Released legal hold",
  "moderation.lift_suspension": "Lifted suspension",
  "moderation.file_changed": "Object changed at its source",
};
function breakable(value: string, parts: RegExp) {
  return Array.from(visibleName(value).matchAll(parts), (part) => (
    <Fragment key={part.index}>
      {part[0]}
      <wbr />
    </Fragment>
  ));
}
function Fact({ name, value, children }: { name: string; value?: string | null; children?: ReactNode }) {
  return (
    <div className={s.fact}>
      <dt>{name}</dt>
      <dd className="row">
        <div className="grow">{children ?? (value && <code>{visibleName(value)}</code>)}</div>
        {value != null && <Copy label={"Copy " + name} value={value} />}
      </dd>
    </div>
  );
}
function Facts({ c }: { c: Detail }) {
  const { file: f, organization: o, uploaded_by: u } = c;
  const kept =
    c.content === "in_bucket"
      ? "In the bucket." +
        (!isAttached(c) && (c.legal_hold || c.status === "open" || c.status === "quarantined")
          ? " If the owner deletes or replaces it, Parcel keeps this version."
          : "")
      : c.content === "retained"
        ? "Kept copy. " +
          (c.legal_hold
            ? "Held until the legal hold is released."
            : c.retain_until
              ? "Deleted after " + date(c.retain_until) + "."
              : "")
        : c.content === "deleted"
          ? "Deleted. Parcel holds no copy."
          : "Never stored. The report named an object that did not exist.";
  return (
    <aside className={s.rail}>
      <section>
        <h3>Case</h3>
        <dl>
          <Fact name="Reference" value={c.id}>
            <code className="mono">{c.id.slice(0, 8)}</code>
          </Fact>
          <Fact name="Opened" value={c.opened_at}>
            <Time absolute value={c.opened_at} />
          </Fact>
          <Fact name="Updated" value={c.updated_at}>
            <Time absolute value={c.updated_at} />
          </Fact>
          {c.resolved_at && (
            <Fact name="Closed" value={c.resolved_at}>
              <Time absolute value={c.resolved_at} />
            </Fact>
          )}
          <Fact name="Source" value={c.source}>
            <Source source={c.source} />
          </Fact>
        </dl>
      </section>
      <section>
        <h3>Object</h3>
        <dl>
          <Fact name="Key" value={c.key} />
          {f && (
            <>
              <Fact name="Bucket" value={f.bucket_name}>
                {f.bucket_name} ·{" "}
                {f.visibility === null ? "Bucket deleted" : f.visibility === "public" ? "Public" : "Private"}
              </Fact>
              <Fact name="Size" value={String(f.size)}>
                <span title={f.size.toLocaleString() + " bytes"}>{bytes(f.size)}</span>
              </Fact>
              <Fact name="Declared type" value={f.content_type} />
              <Fact
                name={f.checksum_type === "composite" ? "SHA-256, composite of parts" : "SHA-256"}
                value={f.checksum_sha256 ?? "–"}
              />
            </>
          )}
        </dl>
        {f ? (
          <details>
            <summary>Identifiers</summary>
            <dl>
              <Fact name="Object" value={f.id} />
              <Fact name="Bucket ID" value={c.bucket_id} />
              <Fact name="Project ID" value={f.project_id} />
            </dl>
          </details>
        ) : (
          <p>This object did not exist when the report arrived.</p>
        )}
      </section>
      <section>
        <h3>Evidence</h3>
        <dl>
          <Fact name="Kept" value={kept}>
            {kept}
          </Fact>
          {c.storage_key && (
            <Fact name="Storage key" value={c.storage_key}>
              <code className={s.key}>{breakable(c.storage_key, /[^/]+\/?|\//g)}</code>
            </Fact>
          )}
        </dl>
        {c.storage_key && <small>Names the object on the storage backend, for lawful requests.</small>}
      </section>
      <section>
        <h3>Uploaded by</h3>
        {u ? (
          <dl>
            <Fact name="Who" value={u.actor.name}>
              <span className="row">
                {actor(u)}
                {visibleName(u.actor.name)}
              </span>
            </Fact>
            <Fact name="When" value={u.created_at}>
              <Time absolute value={u.created_at} />
            </Fact>
            <Fact name="Address" value={u.ip}>
              {!u.ip ? "Not recorded" : undefined}
            </Fact>
            <Fact name="Client" value={u.user_agent}>
              <div className="row">
                <Name value={u.user_agent} />
              </div>
            </Fact>
          </dl>
        ) : (
          <p>No upload record.</p>
        )}
      </section>
      <section>
        <h3>Organization</h3>
        {o ? (
          <>
            <div className="row wrap">
              <span className="tile">{initials(o.name)}</span>
              {visibleName(o.name)} {o.slug ? <code>{o.slug}</code> : <small>Deleted</small>}
              <Copy value={o.slug || o.id} />
              {o.suspended && <Status tone="danger">Suspended</Status>}
            </div>
            <Link className="resource" to={moderation} search={{ status: "all", organization: o.id }}>
              All cases of this organization
            </Link>
          </>
        ) : (
          <p>The organization is not known.</p>
        )}
      </section>
    </aside>
  );
}
function ReachLine({ c }: { c: Detail }) {
  const words = {
    members: { open: "Can download", blocked: "Blocked" },
    public_link: {
      open: "Works",
      blocked: "Closed",
      none: "None",
      awaiting_scan: "Answers 503 until scanned",
      unchecked: "Served without a scan",
    },
    signed_links: {
      open: "Work",
      blocked: "Closed",
      awaiting_scan: "Answer 503 until scanned",
      unchecked: "Served without a scan",
    },
  };
  const steps = { members: "Members", public_link: "Public link", signed_links: "Signed links" };
  const r = c.reach;
  return (
    <section className={"stack " + s.reach}>
      <h3>Reach now</h3>
      {r ? (
        <div className={s.steps}>
          <div className="stack tight">
            <b className="row">
              <Icon name="folder-2" />
              {c.file?.bucket_name}
            </b>
            <small>
              Bucket ·{" "}
              {c.file?.visibility === "public"
                ? "Public"
                : c.file?.visibility === "private"
                  ? "Private"
                  : "Deleted"}
            </small>
          </div>
          {(Object.keys(steps) as (keyof typeof steps)[]).map((key) => {
            const state = r[key];
            const word = (words[key] as Record<string, string>)[state];
            return (
              <div key={key} className="stack tight">
                <Icon name="arrow-right3" />
                <b>{steps[key]}</b>
                <span className="row tight muted">
                  {state !== "none" && (
                    <Icon name={state === "open" || state === "unchecked" ? "tick" : "close"} />
                  )}
                  {word ?? <code>{state}</code>}
                </span>
              </div>
            );
          })}
        </div>
      ) : (
        <p>This object is not in the bucket.</p>
      )}
      <small>Copies already in browsers and caches are not affected.</small>
    </section>
  );
}
function Report({ r }: { r: Schema["AbuseReport"] }) {
  const [full, expand] = useState(false);
  const [long, setLong] = useState(false);
  const el = useRef<HTMLParagraphElement>(null);
  useEffect(() => {
    const element = el.current!;
    const observer = new ResizeObserver(() => {
      if (!full) setLong(element.scrollHeight > element.clientHeight + 1);
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, [full]);
  return (
    <article className="stack">
      <div className="row wrap small">
        <Time absolute value={r.created_at} /> · <b>{categories[r.category]}</b>
        <span className="row">
          <code>{r.id}</code>
          <Copy label="Copy report reference" value={r.id} />
        </span>
      </div>
      <p ref={el} className={full ? "well" : "well " + s.clamp}>
        {visibleName(r.description)}
      </p>
      {long && !full && (
        <div>
          <Button variant="link" onPress={() => expand(true)}>
            Show whole report
          </Button>
        </div>
      )}
      {r.reporter_name || r.reporter_email ? (
        <div className="row wrap">
          {r.reporter_name && visibleName(r.reporter_name)}
          {r.reporter_email && (
            <>
              <code>{visibleName(r.reporter_email)}</code>
              <Copy value={r.reporter_email} />
            </>
          )}
        </div>
      ) : (
        <small>No contact details. They were not given, or their retention time has ended.</small>
      )}
      {r.copyright_work && (
        <p>
          <small>Work</small> {visibleName(r.copyright_work)}
        </p>
      )}
      {r.copyright_signature && (
        <p>
          <small>Signed by</small> {visibleName(r.copyright_signature)}
        </p>
      )}
    </article>
  );
}
function Evidence({ c }: { c: Detail }) {
  return (
    <div className={s.body}>
      <section className="stack">
        <h3>
          Findings <small>{c.findings.length}</small>
        </h3>
        {c.findings.length ? (
          <table className={s.findings}>
            <thead>
              <tr>
                <th>Scanner</th>
                <th>Label</th>
                <th>Found</th>
              </tr>
            </thead>
            <tbody>
              {c.findings.map((f) => (
                <tr key={f.scanner + f.label + f.found_at}>
                  <td>
                    {f.scanner === "clamav" ? (
                      "ClamAV"
                    ) : f.scanner === "hash_list" ? (
                      "Hash list"
                    ) : (
                      <code>{f.scanner}</code>
                    )}
                  </td>
                  <td>
                    <code>{breakable(f.label, /[^.]+\.?|\./g)}</code>
                  </td>
                  <td>
                    <Time absolute value={f.found_at} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <p className="muted">No scanner finding. A report opened this case.</p>
        )}
      </section>
      <Facts c={c} />
      <section>
        <h3>
          Reports <small>{c.report_count}</small>
        </h3>
        {c.report_count > c.reports.length && (
          <small>
            Showing the newest {c.reports.length} of {c.report_count}.
          </small>
        )}
        {c.reports.length ? (
          c.reports.map((r) => <Report key={r.id} r={r} />)
        ) : (
          <p className="muted">No reports. A scanner opened this case.</p>
        )}
      </section>
      <section>
        <h3>History</h3>
        {c.events.length === 200 && <small>Showing the newest 200 events.</small>}
        {c.events.map((e) => (
          <article className="stack" key={e.id}>
            <div className={s.event}>
              <Time absolute value={e.created_at} />
              <span className="row">
                {actor(e)} {visibleName(e.actor.name)}
              </span>
              <b>{names[e.action] ?? e.action}</b>
            </div>
            {typeof e.metadata.note === "string" && (
              <p>
                <small>Note</small>
                {visibleName(e.metadata.note)}
              </p>
            )}
            {typeof e.metadata.owner_notice === "string" && (
              <p>
                <small>Notice to the owner</small>
                {visibleName(e.metadata.owner_notice)}
              </p>
            )}
            {e.metadata.disable_accounts === true && <small>Owners’ accounts disabled</small>}
          </article>
        ))}
      </section>
    </div>
  );
}

export default function Case({ id, policy }: { id: string; policy?: Schema["ModerationPolicy"] }) {
  const query = useGet(casePath(id), (signal) =>
    api.GET("/admin/moderation/cases/{case_id}", { params: { path: { case_id: id } }, signal }),
  );
  const { go } = usePage();
  const { rows, open, query: list } = useQueue();
  const { previous, next } = neighbours(rows, id);
  const { shortcuts } = usePreferences();
  const visit = (target?: string) => {
    if (target) open(casePath(target));
  };
  useKeys(caseKeys(previous, next, visit), !shortcuts || !query.data);
  useEffect(() => {
    if (!next && list.hasNextPage && !list.isFetching && !list.error) void list.fetchNextPage();
  }, [list, next]);
  if (query.error instanceof ApiError && query.error.problem.status === 404)
    return (
      <div className="content">
        <Unavailable back={() => go(moderation)} label="Back to queue">
          <p>This case does not exist.</p>
        </Unavailable>
      </div>
    );
  return (
    <Result query={query} layout="case" failure="This case could not be read.">
      {(c) => {
        const attached = isAttached(c);
        const hold = c.events.find((e) => e.action === "moderation.place_hold");
        const decision = c.events.find((e) =>
          ["moderation.dismiss", "moderation.quarantine", "moderation.remove"].includes(e.action),
        );
        return (
          <>
            <Header>
              <Button
                size="sm"
                variant="quiet"
                icon="arrow-right4"
                className={s.previous}
                tip="Previous case (k)"
                isDisabled={!previous}
                onPress={() => visit(previous)}
              />
              <Button
                size="sm"
                variant="quiet"
                icon="arrow-right4"
                tip="Next case (j)"
                isDisabled={!next}
                onPress={() => visit(next)}
              />
              <Decisions
                c={c}
                reload={query.refetch}
                days={policy?.retention_days}
                next={nextOpen(rows, id)}
              />
            </Header>
            <div className={"content " + s.page}>
              <section className={s.title}>
                {fileTile(c.file ?? { content_type: "" }, "lg")}
                <div className="stack tight grow">
                  <h2>{visibleName(c.key.split("/").at(-1) || c.key)}</h2>
                  {c.key
                    .split(/[^\p{Letter}]+/u)
                    .some(
                      (part) =>
                        /\p{Script=Latin}/u.test(part) && /[\p{Script=Cyrillic}\p{Script=Greek}]/u.test(part),
                    ) && <Status icon="info-circle">Mixed alphabets</Status>}
                  <div className="row">
                    <code>{visibleName(c.key)}</code>
                    <Copy value={c.key} label="Copy object key" />
                  </div>
                  <div className={"row wrap muted " + s.meta}>
                    <span>
                      Opened <Time absolute value={c.opened_at} />
                    </span>
                    <Source source={c.source} reports={c.report_count} />
                  </div>
                  {c.resolved_at && (
                    <p className="muted">
                      {statuses[c.status]} <Time absolute value={c.resolved_at} />
                      {decision && " by " + visibleName(decision.actor.name)}
                    </p>
                  )}
                  <p className="muted">
                    Metadata only. Parcel never shows or downloads a reported object on this page.
                  </p>
                  {attached && (
                    <p>
                      This object is in attached storage. Parcel can quarantine it, but cannot delete it or
                      keep its bytes.
                    </p>
                  )}
                </div>
                <div className={"row wrap " + s.badges}>
                  <Severity item={c} category />
                  <State status={c.status} />
                  {c.legal_hold && (
                    <span className={"row tight " + s.hold}>
                      <Icon name="judge" variant="bold" />
                      Legal hold
                    </span>
                  )}
                </div>
              </section>
              {(c.category === "child_safety" || c.category === "known_hash") && (
                <Notice tone="caution">
                  Do not try to open, copy or share this object. Follow your reporting procedure
                  {!attached && ", and place a legal hold when you submit a report"}. Parcel reports to no
                  authority.{" "}
                  <a
                    href="https://github.com/LunarLabsLLC/Parcel/blob/main/docs/adr/0007-content-moderation.md#legal-duties-of-the-operator"
                    rel="noreferrer"
                    target="_blank"
                  >
                    Legal duties
                  </a>
                </Notice>
              )}
              {c.legal_hold && (
                <Notice tone="info">
                  {hold && (
                    <>
                      On legal hold since <Time absolute value={hold.created_at} />, placed by{" "}
                      {visibleName(hold.actor.name)}.{" "}
                    </>
                  )}
                  Parcel keeps the object’s bytes until the hold is released, and the case cannot be
                  dismissed.
                </Notice>
              )}
              {c.organization?.suspended && (
                <Notice>
                  The organization {visibleName(c.organization.name)} is suspended. Its objects and links are
                  blocked. <Link to={moderation + "/suspensions"}>Open suspensions</Link>
                </Notice>
              )}
              <ReachLine c={c} />
              <Evidence c={c} />
            </div>
          </>
        );
      }}
    </Result>
  );
}
