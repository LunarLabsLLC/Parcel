import { Button, Form, Notice, Panel, visibleName } from "@parcel/ui";
import { useState } from "react";
import { ApiError, api, refresh, useSingleMutation, useOnline, type Schema } from "../api/client";
import { Failure } from "../api/Feedback";
import type { Workspace } from "../shell/location";
import { Expires, Submit } from "../sharing/Fields";
import { period, type Rules } from "../sharing/rules";
import { keyDuration } from "./LinkExpiry";
type Key = Schema["ApiKey"];
export default function ChangeExpiry({
  rules,
  item,
  w,
  close,
}: {
  rules: Rules;
  item: Key;
  w: Workspace;
  close: () => void;
}) {
  const [value, set] = useState(
    item.share_expires_in_seconds === null
      ? "follow"
      : item.share_expires_in_seconds
        ? String(item.share_expires_in_seconds)
        : "never",
  );
  const online = useOnline();
  const job = useSingleMutation({
    mutationFn: () =>
      api.PATCH("/orgs/{org}/api-keys/{api_key_id}", {
        params: { path: { org: w.org, api_key_id: item.id } },
        body: { share_expires_in_seconds: keyDuration(value) },
      }),
    onError: (error) => {
      if (error instanceof ApiError && error.problem.code === "share_policy_violation")
        void refresh(w.base + "/share-settings", "/orgs/" + w.org + "/share-settings");
    },
    onSuccess: () => {
      void refresh("/orgs/" + w.org + "/api-keys");
      close();
    },
  });
  const code = job.error instanceof ApiError ? job.error.problem.code : null;
  return (
    <Panel
      compact
      title={"Link expiry of “" + visibleName(item.name) + "”"}
      locked={job.isPending}
      close={close}
    >
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        {item.created_by.id !== w.me.user.id && (
          <Notice tone="info">
            This is {item.created_by.name}’s key. The audit log records your change with your name.
          </Notice>
        )}
        <Expires
          rules={rules}
          tool
          editingKey
          organization={!item.project_id}
          error={
            code === "share_policy_violation"
              ? "Longer than " + rules.level + " allows now. The longest is " + period(rules.limit) + "."
              : undefined
          }
          value={value}
          onChange={set}
          label="Links from this key expire after"
        />
        <small>
          Counts for links this key creates from now on. Links that exist keep their expiry. No object is
          deleted.
        </small>
        {code === "api_key_revoked" ? (
          <>
            <Notice>This key was revoked and cannot be changed.</Notice>
            <Button
              onPress={() => {
                void refresh("/orgs/" + w.org + "/api-keys");
                close();
              }}
            >
              Close
            </Button>
          </>
        ) : (
          <>
            {code !== "share_policy_violation" && (
              <Failure error={job.error} permission="shares.settings.manage" />
            )}
            <Submit close={close} action="Save" disabled={!online} pending={job.isPending} />
          </>
        )}
      </Form>
    </Panel>
  );
}
