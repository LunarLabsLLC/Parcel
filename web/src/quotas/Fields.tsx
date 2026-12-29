import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { byteUnits, exactUnit, Choose, Field, Notice } from "@parcel/ui";
import { ApiError } from "../api/client";
import { AskOperator } from "../api/Feedback";
import {
  facts,
  kinds,
  parseLimit,
  value,
  format,
  type Kind,
  type Limits,
  type Use,
  type Total,
} from "./limits";
export function useQuota(initial?: Limits, top?: Total) {
  const [unit, change] = useState(initial?.quota_bytes ? byteUnits[exactUnit(initial.quota_bytes)] : "GiB");
  const factor = 1024 ** byteUnits.indexOf(unit);
  const [size, setSize] = useState(initial?.quota_bytes ? String(initial.quota_bytes / factor) : "");
  const [objects, setObjects] = useState(initial?.quota_objects?.toString() ?? "");
  const body = { quota_bytes: parseLimit(size, factor), quota_objects: parseLimit(objects) };
  const exceeds = (kind: Kind) => {
    const field = `quota_${kind}` as const;
    const cap = top?.[`instance_${field}`];
    return !!cap && body[field] !== initial?.[field] && (body[field] ?? 0) > cap;
  };
  const invalid = kinds.some((k) => exceeds(k) || Number.isNaN(body[`quota_${k}`]));
  return { unit, change, size, setSize, objects, setObjects, body, exceeds, invalid, top };
}
export type Draft = ReturnType<typeof useQuota>;
export function QuotaInput({
  draft,
  kind,
  error,
  optional = true,
}: {
  draft: Draft;
  kind: Kind;
  error?: string;
  optional?: boolean;
}) {
  const storage = kind === "bytes";
  const invalid = Number.isNaN(draft.body[`quota_${kind}`]);
  const message = storage ? "Enter a size above 0." : "Enter a whole number above 0.";
  return (
    <div className="row" style={{ alignItems: "flex-start" }}>
      <div className="grow">
        <Field
          label={(storage ? "Storage" : "Object") + " quota" + (optional ? " (optional)" : "")}
          name={"quota_" + kind}
          isRequired={!optional}
          inputMode={storage ? "decimal" : "numeric"}
          value={storage ? draft.size : draft.objects}
          onChange={storage ? draft.setSize : draft.setObjects}
          placeholder={optional ? "No quota" : undefined}
          error={invalid ? message : error}
        />
      </div>
      {storage && (
        <Choose
          label="Unit"
          value={draft.unit}
          onChange={draft.change}
          options={byteUnits.map((id) => ({ id, label: id }))}
        />
      )}
    </div>
  );
}
export function Warning({ name, use, limits }: { name: string; use: Use; limits: Limits }) {
  const below = kinds.filter((k) => {
    const n = limits[`quota_${k}`];
    return n && n < facts(use, k).count && n !== use[`quota_${k}`];
  });
  if (!below.length) return null;
  return (
    <Notice tone="caution">
      {name} uses more than {below.map((k) => value(k, limits[`quota_${k}`]!)).join(" and ")}. New uploads are
      refused at once, until it uses less. Uploads that are running may finish. Nothing is deleted, and
      downloads, links and deleting go on.
    </Notice>
  );
}
export function OperatorLink() {
  return <Link to="/admin/organizations">Open Instance, Organizations</Link>;
}
export function Fields({
  draft,
  name,
  org,
  use,
  project,
  operator,
  readOnly,
  error,
  reset,
}: {
  draft: Draft;
  name: string;
  org: string;
  use?: Use;
  project?: Use & { name: string };
  operator: boolean;
  readOnly?: boolean;
  error: Error | null;
  reset: () => void;
}) {
  const { top, body } = draft;
  const fields =
    error instanceof ApiError && error.problem.code === "quota_above_instance_limit"
      ? error.problem.errors
      : undefined;
  return (
    <>
      {use && (
        <p>
          {name} uses {value("bytes", facts(use, "bytes").count)} and{" "}
          {value("objects", facts(use, "objects").count)}.
        </p>
      )}
      {readOnly ? (
        <>
          {use &&
            kinds.map((kind) => {
              const quota = use[`quota_${kind}`];
              return (
                <div className="stack tight" key={kind}>
                  <small>{kind === "bytes" ? "Storage" : "Object"} quota</small>
                  <span>{quota === null ? "None" : format(kind, quota)}</span>
                </div>
              );
            })}
          <small>Owners and admins of {org} change quotas.</small>
        </>
      ) : (
        kinds.map((kind) => {
          const field = `quota_${kind}` as const;
          const max = top?.[`instance_${field}`];
          const n = body[field];
          const server = fields?.some((e) => e.field === field)
            ? "A quota cannot be larger than what the operator of this instance allows this organization."
            : undefined;
          const issue = draft.exceeds(kind)
            ? "At most " +
              format(kind, max!) +
              ". Only the operator of " +
              location.host +
              " can allow " +
              org +
              " more."
            : server;
          const parent =
            project?.[field] && (!top?.[`limit_${kind}`] || project[field] <= top[`limit_${kind}`]!)
              ? project
              : top;
          const cap = parent?.[field];
          return (
            <div key={kind} className="stack tight" onInput={fields ? reset : undefined}>
              <QuotaInput draft={draft} kind={kind} error={issue} />
              {issue ? (
                operator ? (
                  <OperatorLink />
                ) : (
                  <AskOperator />
                )
              ) : (
                top && (
                  <small>
                    {max
                      ? n && n > max
                        ? "Set when the operator allowed more. It can stay, and " +
                          format(kind, max) +
                          " counts."
                        : "At most " +
                          format(kind, max) +
                          ", which the operator of " +
                          location.host +
                          " allows " +
                          org +
                          ". Empty means " +
                          (use === top ? (kind === "bytes" ? "that much." : "that many.") : "none.")
                      : "The operator of " +
                        location.host +
                        " has set no limit for " +
                        org +
                        ". Empty means none."}
                  </small>
                )
              )}
              {!issue && use !== top && parent && !!cap && (!max || cap < max) && !!n && n > cap && (
                <small>
                  {"name" in parent ? parent.name : org} has {kind === "bytes" ? "a storage" : "an object"}{" "}
                  quota of {value(kind, cap)}, so this {project ? "bucket" : "project"} can never hold more
                  than that.
                </small>
              )}
            </div>
          );
        })
      )}
      {!readOnly && use && <Warning name={name} use={use} limits={body} />}
    </>
  );
}
