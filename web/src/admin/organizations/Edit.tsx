import { useState } from "react";
import { Form, Notice, bytes } from "@parcel/ui";
import { api, ApiError, useOnline, useSingleMutation } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { Submit } from "../../shell/Submit";
import { QuotaInput, useQuota, Warning } from "../../quotas/Fields";
import {
  facts,
  kinds,
  format,
  noun,
  value,
  type Instance,
  type Kind,
  type Limits,
} from "../../quotas/limits";
import { ScopedPanel } from "../Scope";
import { Option } from "./Option";
export default function Edit({
  initial,
  usage,
  defaults,
  close,
  update,
}: {
  initial: Instance;
  usage: Instance;
  defaults: Limits;
  close: () => void;
  update: (row: Instance) => void;
}) {
  const online = useOnline();
  const [current, set] = useState(initial);
  const draft = useQuota(initial);
  const [custom, change] = useState({
    bytes: initial.quota_bytes !== null,
    objects: initial.quota_objects !== null,
  });
  const body = {
    quota_bytes: custom.bytes ? draft.body.quota_bytes : null,
    quota_objects: custom.objects ? draft.body.quota_objects : null,
    expected_quota_bytes: current.quota_bytes,
    expected_quota_objects: current.quota_objects,
  };
  const limits = {
    quota_bytes: body.quota_bytes ?? defaults.quota_bytes,
    quota_objects: body.quota_objects ?? defaults.quota_objects,
  };
  const invalid = kinds.some((k) => custom[k] && !body[`quota_${k}`]);
  const job = useSingleMutation({
    mutationFn: () =>
      api.PUT("/admin/organizations/{organization_id}/quota", {
        params: { path: { organization_id: current.id } },
        body,
      }),
    onSuccess: ({ data }) => {
      update(data!);
      close();
    },
    onError: (e) => {
      if (e instanceof ApiError && e.problem.current_organization) {
        set(e.problem.current_organization);
        update(e.problem.current_organization);
      }
    },
  });
  const stale = job.error instanceof ApiError && job.error.problem.code === "quota_changed";
  const used = facts(usage, "bytes").count;
  const left = limits.quota_bytes && limits.quota_bytes - used;
  function choice(kind: Kind) {
    const n = defaults[`quota_${kind}`];
    return n === null
      ? "No limit, as long as this instance has no default"
      : "The default of this instance, " + format(kind, n);
  }
  return (
    <ScopedPanel title={'Change what "' + current.name + '" is allowed'} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (online && !invalid) job.mutate();
        }}
      >
        <div className="stack tight">
          <b>Uses now</b>
          <p>
            {bytes(used)}: {bytes(usage.used_bytes)} stored{usage.deleting_bytes ? ", " : " and "}
            {bytes(usage.reserved_bytes)} held by uploads
            {usage.deleting_bytes ? " and " + bytes(usage.deleting_bytes) + " deleted, still counted" : ""}
          </p>
          <p>{value("objects", facts(usage, "objects").count)}</p>
        </div>
        {kinds.map((kind) => (
          <div key={kind} className="stack tight">
            <b>{kind === "bytes" ? "Storage" : "Objects"}</b>
            <Option
              label={kind === "bytes" ? "Storage quota" : "Object quota"}
              choice={choice(kind)}
              override={custom[kind]}
              change={(v) => change({ ...custom, [kind]: v })}
            />
            {custom[kind] && <QuotaInput draft={draft} kind={kind} optional={false} />}
          </div>
        ))}
        {left !== null && left > 0 && limits.quota_bytes !== current.limit_bytes && (
          <p>
            {current.name} will have {bytes(left)} left.
          </p>
        )}
        <Warning name={current.name} use={usage} limits={limits} />
        {stale ? (
          <Notice tone="caution">
            Not changed.{" "}
            {kinds
              .filter((k) => initial[`quota_${k}`] !== current[`quota_${k}`])
              .map((k) => {
                const n = current[`limit_${k}`];
                return (
                  "The " +
                  noun(k) +
                  " quota of " +
                  current.name +
                  " was changed to " +
                  (n === null ? "no limit" : format(k, n)) +
                  " while this dialog was open."
                );
              })
              .join(" ") || "The quotas were changed while this dialog was open."}
          </Notice>
        ) : (
          <Failure error={job.error} />
        )}
        <Submit
          action="Change quotas"
          close={close}
          pending={job.isPending}
          disabled={!online || invalid}
          tip={online ? undefined : "Connection lost."}
        />
      </Form>
    </ScopedPanel>
  );
}
