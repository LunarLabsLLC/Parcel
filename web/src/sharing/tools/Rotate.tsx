import { Form, Notice, Panel, visibleName } from "@parcel/ui";
import { useState } from "react";
import { ApiError, api, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { Reveal, PreviousSecret, Grace } from "../../access/Keys";
import type { Workspace } from "../../shell/location";
import { Submit } from "../Fields";
type Key = Schema["ApiKey"];
export default function Rotate({ w, item, close }: { w: Workspace; item: Key; close: () => void }) {
  const [grace, set] = useState("0");
  const [secret, reveal] = useState<Schema["CreatedApiKey"]>();
  const online = useOnline();
  const job = useSingleMutation({
    mutationFn: async () => {
      const result = await api.POST("/orgs/{org}/api-keys/{api_key_id}/rotate", {
        params: { path: { org: w.org, api_key_id: item.id } },
        body: { grace_period_seconds: Number(grace) },
      });
      reveal(result.data);
    },
    onSettled: () => void refresh("/orgs/" + w.org + "/api-keys"),
  });
  if (secret)
    return (
      <Reveal rotated token={secret.token} done={close}>
        <PreviousSecret until={secret.api_key.previous_secret_expires_at} />
      </Reveal>
    );
  return (
    <Panel title={'Rotate key "' + visibleName(item.name) + '"?'} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        <Grace grace={grace} set={set} expires={item.expires_at} />
        {job.error &&
        (!(job.error instanceof ApiError) ||
          job.error.problem.code === "idempotency_secret_not_replayable") ? (
          <Notice>
            Parcel got no answer. The key may have changed. Revoke the key and set up the device again.
          </Notice>
        ) : (
          <Failure error={job.error} permission="api_key:create" />
        )}
        <PreviousSecret until={item.previous_secret_expires_at} warning />
        <Submit action="Rotate key" close={close} disabled={!online} pending={job.isPending} />
      </Form>
    </Panel>
  );
}
