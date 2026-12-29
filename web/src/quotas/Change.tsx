import { useState } from "react";
import { Form, Panel } from "@parcel/ui";
import { api, ApiError, refresh, useOnline, useSingleMutation, type Bucket } from "../api/client";
import { Failure } from "../api/Feedback";
import { directory, type Scope } from "../organization/data";
import { Submit } from "../shell/Submit";
import { Fields, useQuota } from "./Fields";
import { changes, type Project, type Total } from "./limits";
export type ChangeTarget = { project?: Project; bucket?: Bucket };
export default function Change({
  member,
  me,
  total,
  project,
  bucket,
  close,
}: Scope & ChangeTarget & { total: Total; close: () => void }) {
  const { id: org, name: organization } = member.organization;
  const name = bucket?.name ?? project?.name ?? organization;
  const use = bucket ?? project ?? total;
  const [initial] = useState(use);
  const draft = useQuota(initial, total);
  const online = useOnline();
  const body = changes(initial, draft.body);
  const job = useSingleMutation({
    mutationFn: async () => {
      if (project && bucket)
        await api.PATCH("/orgs/{org}/projects/{project}/buckets/{bucket}", {
          params: { path: { org, project: project.id, bucket: bucket.id } },
          body,
        });
      else if (project)
        await api.PATCH("/orgs/{org}/projects/{project}/quota", {
          params: { path: { org, project: project.id } },
          body,
        });
      else await api.PATCH("/orgs/{org}/quota", { params: { path: { org } }, body });
      await refresh(directory(org) + "/", "/me");
      close();
    },
    onError: (e) => {
      if (e instanceof ApiError && e.problem.code === "quota_above_instance_limit")
        void refresh(directory(org) + "/usage");
    },
  });
  return (
    <Panel title={'Change the quotas of "' + name + '"'} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (!online || draft.invalid) return;
          if (Object.keys(body).length) job.mutate();
          else close();
        }}
      >
        <Fields
          draft={draft}
          name={name}
          org={organization}
          use={use}
          project={bucket ? project : undefined}
          operator={me.user.instance_admin}
          error={job.error}
          reset={job.reset}
        />
        {!(job.error instanceof ApiError && job.error.problem.code === "quota_above_instance_limit") && (
          <Failure error={job.error} permission="quota:manage" />
        )}
        <Submit
          action="Change quotas"
          close={close}
          pending={job.isPending}
          disabled={!online || draft.invalid}
          tip={online ? undefined : "Connection lost."}
        />
      </Form>
    </Panel>
  );
}
