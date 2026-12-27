import { Choose, Form, Notice, Panel, date, visibleName } from "@parcel/ui";
import { useState } from "react";
import { ApiError, api, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { Reveal } from "../../access/Keys";
import type { Workspace } from "../../shell/location";
import { Submit } from "../Fields";
type Key = Schema["ApiKey"];
export default function Rotate({ w, item, close }: { w: Workspace; item: Key; close: () => void }) {
  const [grace, set] = useState("0");
  const [token, reveal] = useState("");
  const online = useOnline();
  const job = useSingleMutation({
    mutationFn: async () => {
      const result = await api.POST("/orgs/{org}/api-keys/{api_key_id}/rotate", {
        params: { path: { org: w.org, api_key_id: item.id } },
        body: { grace_period_seconds: Number(grace) },
      });
      reveal(result.data!.token);
    },
    onSettled: () => void refresh("/orgs/" + w.org + "/api-keys"),
  });
  if (token) return <Reveal rotated token={token} done={close} />;
  return (
    <Panel title={'Rotate key "' + visibleName(item.name) + '"?'} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        <Choose
          label="Keep the old key working"
          value={grace}
          onChange={set}
          options={[
            { id: "0", label: "Not at all" },
            { id: "3600", label: "1 hour" },
            { id: "86400", label: "1 day" },
            { id: "604800", label: "7 days" },
          ]}
        />
        <p>
          The old key stops working{" "}
          {grace === "0"
            ? "immediately"
            : "on " + date(new Date(Date.now() + Number(grace) * 1000).toISOString(), true)}
          .
        </p>
        {job.error &&
        (!(job.error instanceof ApiError) ||
          job.error.problem.code === "idempotency_secret_not_replayable") ? (
          <Notice>
            Parcel got no answer. The key may have changed. Revoke the key and set up the device again.
          </Notice>
        ) : (
          <Failure error={job.error} permission="api_key:create" />
        )}
        <Submit action="Rotate key" close={close} disabled={!online} pending={job.isPending} />
      </Form>
    </Panel>
  );
}
