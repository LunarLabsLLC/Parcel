import { useState, useEffect } from "react";
import { useMutation } from "@tanstack/react-query";
import { Button, Check, Field, Form, Notice, Panel, Segments } from "@parcel/ui";
import {
  ApiError,
  api,
  refresh,
  useSubmission,
  useOnline,
  useSharing,
  type Bucket,
  type Schema,
} from "../../api/client";
import { Failure } from "../../api/Feedback";
import { directory } from "../../organization/data";
import { Fields, useQuota } from "../../quotas/Fields";
import { changes } from "../../quotas/limits";
import { useProjectUsage, useUsage, canChange } from "../../quotas/queries";
import type { Workspace } from "../../shell/location";
export default function BucketForm({
  w,
  bucket: b,
  close,
}: {
  w: Workspace;
  bucket?: Bucket;
  close: () => void;
}) {
  const online = useOnline();
  const closed = useSharing()?.public_links === false && b?.visibility !== "public";
  const [visibility, set] = useState<string>(b?.visibility ?? "private");
  const [acknowledged, ack] = useState(false);
  useEffect(() => {
    if (closed) {
      set("private");
      ack(false);
    }
  }, [closed]);
  const [name, rename] = useState(b?.name ?? "");
  const manage = canChange(w.member) && !b?.attachment;
  const usage = useUsage(w.member, manage);
  const project = useProjectUsage(w.org, w.project.id, manage);
  const draft = useQuota(b, usage.data?.pages[0].total);
  const expose = visibility === "public" && b?.visibility !== "public";
  const invalid = manage && draft.invalid;
  const invalidName = name.length > 0 && !/^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/.test(name);
  const submit = useSubmission<Schema["CreateBucketRequest"]>();
  const mutation = useMutation({
    mutationFn: async () => {
      const path = { org: w.org, project: w.project.id };
      const body = {
        visibility: visibility as Schema["Visibility"],
        ...(manage ? (b ? changes(b, draft.body) : draft.body) : {}),
      };
      if (b)
        await api.PATCH("/orgs/{org}/projects/{project}/buckets/{bucket}", {
          params: { path: { ...path, bucket: b.id } },
          body,
        });
      else
        await api.POST("/orgs/{org}/projects/{project}/buckets", {
          params: { path },
          ...submit({ name, ...body }),
        });
      await refresh(directory(w.org) + "/", "/me");
      close();
    },
    onError: (e) => {
      if (e instanceof ApiError && e.problem.code === "quota_above_instance_limit") void usage.refetch();
    },
  });
  const blocked =
    mutation.error instanceof ApiError && mutation.error.problem.code === "public_exposure_blocked";
  if (b && blocked)
    return (
      <Panel title={`Edit bucket "${b.name}"`} close={close}>
        <p role="status">
          Not changed. The operator of this instance does not allow public buckets at the moment. The bucket
          stays private.
        </p>
        <div className="actions">
          <Button onPress={close}>Close</Button>
        </div>
      </Panel>
    );
  return (
    <Panel title={b ? `Edit bucket "${b.name}"` : "Create bucket"} close={close} locked={mutation.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (!invalid && online) mutation.mutate();
        }}
      >
        {!b && (
          <Field
            label="Bucket name"
            spellCheck="false"
            name="name"
            value={name}
            onChange={rename}
            mono
            isRequired
            autoFocus
            minLength={3}
            maxLength={63}
            hint="Use 3–63 lowercase letters, numbers or hyphens. Start and end with a letter or number."
          />
        )}
        <div className="stack tight">
          <small>Visibility</small>
          <Segments
            label="Visibility"
            value={visibility}
            onChange={(v) => {
              mutation.reset();
              set(v);
              ack(false);
            }}
            options={[
              { id: "private", label: "Private" },
              {
                id: "public",
                label: "Public",
                disabled: closed,
                descriptionId: closed ? "public-reason" : undefined,
              },
            ]}
          />
          {(closed || blocked) && (
            <p role="status" id="public-reason">
              The operator of this instance does not allow public buckets at the moment.
              {!b &&
                (blocked
                  ? " Create it as private. You can make it public later."
                  : " You can make this bucket public later.")}
            </p>
          )}
        </div>
        {expose && !closed && (
          <Notice tone="caution">
            <Check isSelected={acknowledged} onChange={ack}>
              I understand that anyone with an object’s URL can read it.
            </Check>
          </Notice>
        )}
        {(manage || (b && !b.attachment)) && (
          <Fields
            use={b}
            name={name}
            draft={draft}
            readOnly={!manage}
            operator={w.me.user.instance_admin}
            project={project.data}
            org={w.member.organization.name}
            error={mutation.error}
            reset={mutation.reset}
          />
        )}
        {invalidName && (
          <Notice>
            Use a lowercase name with 3–63 characters, beginning and ending with a letter or number.
          </Notice>
        )}
        {!blocked &&
          !(
            mutation.error instanceof ApiError && mutation.error.problem.code === "quota_above_instance_limit"
          ) && <Failure error={mutation.error} permission={b ? "bucket:update" : "bucket:create"} />}
        <div className="actions">
          <Button onPress={close} isDisabled={mutation.isPending}>
            Cancel
          </Button>
          <Button
            variant="primary"
            type="submit"
            isDisabled={!online || invalid || invalidName || (expose && (closed || !acknowledged))}
            pending={mutation.isPending}
          >
            {b ? "Save changes" : "Create bucket"}
          </Button>
        </div>
      </Form>
    </Panel>
  );
}
