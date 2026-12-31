import { useState } from "react";
import { Button, Field, Form, Notice } from "@parcel/ui";
import { api, client, useOnline, useSubmission, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import { problem, refused } from "../../organization/Actions";
import { Confirm } from "../../shell/List";
import { ScopedPanel } from "../Scope";
import s from "../people/People.module.css";
import { settings, useRetention } from "./log";
import { deletion, duration } from "./words";

export default function Retention() {
  const query = useRetention(useOnline());
  return (
    <Result query={query} layout="form">
      {(saved) => <Editor saved={saved} disabled={query.isFetching || !!query.error} />}
    </Result>
  );
}

function Editor({ saved, disabled }: { saved: Schema["InstanceAuditSettings"]; disabled: boolean }) {
  const online = useOnline();
  const [draft, edit] = useState<string>();
  const [review, confirm] = useState(false);
  const [message, report] = useState<string>();
  const submit = useSubmission<Schema["InstanceAuditSettingsRequest"]>();
  const { retention_days: current, deletion_starts_at: pending } = saved;
  const text = draft ?? String(current);
  const days = Number(text);
  const invalid = !/^\d+$/.test(text) || days < 30 || days > 3650;
  const blocked = !online || disabled || invalid || days === current;
  const shorter = days < current;
  return (
    <div className="content form">
      <Form
        className="stack"
        onSubmit={(event) => {
          event.preventDefault();
          if (!blocked) confirm(true);
        }}
      >
        <div className="stack tight">
          <h2>How long to keep events</h2>
          <p className="small muted">
            This limit applies to the instance audit log. Organizations keep their own events.
          </p>
        </div>
        {pending ? (
          <Notice tone="caution">
            <strong>{deletion(current, pending)}</strong>
            <p>To cancel the deletion, restore the limit from before the first reduction.</p>
          </Notice>
        ) : (
          message && <Notice tone="success">{message}</Notice>
        )}
        <div className={s.search} style={{ maxWidth: "var(--pc-layout-dialog-sm)" }}>
          <Field
            name="retention_days"
            label="Keep events for"
            inputMode="numeric"
            autoComplete="off"
            isRequired
            value={text}
            onChange={(value) => {
              report(undefined);
              edit(value);
            }}
            hint="30 to 3,650 days. The default is 365 days."
            error={invalid ? "Enter a whole number from 30 to 3,650." : undefined}
          >
            <span className="muted">days</span>
          </Field>
          <Button
            type="submit"
            variant="primary"
            isDisabled={blocked}
            tip={!online ? "Connection lost." : undefined}
          >
            Review change
          </Button>
        </div>
        <small>
          If you shorten the limit, Parcel waits seven days before deleting older events. Some moderation
          records and changes to this limit stay longer.
        </small>
      </Form>
      {review && (
        <Confirm
          panel={ScopedPanel}
          compact
          title={"Keep events for " + duration(days) + "?"}
          action="Save limit"
          progress="Saving limit"
          primary={!shorter}
          disabled={blocked}
          close={() => confirm(false)}
          stop={(error) => problem(error)?.status === 422}
          failure={(error) => refused(error)}
          run={async () => {
            const { data } = await api.PUT(settings, submit({ retention_days: days }));
            client.setQueryData([settings], data);
            edit(undefined);
            report(
              data!.deletion_starts_at
                ? undefined
                : (pending ? "Scheduled deletion canceled. " : "") +
                    "This log now keeps events for " +
                    duration(data!.retention_days) +
                    ".",
            );
          }}
        >
          {shorter ? (
            <>
              <p>
                <strong>{deletion(days, new Date(Date.now() + 7 * 86400000).toISOString())}</strong>
              </p>
              <p>
                {pending
                  ? "The seven-day wait starts again."
                  : "You have seven days to restore the current limit of " + duration(current) + "."}{" "}
                Deleted events cannot be recovered.
              </p>
            </>
          ) : (
            <p>
              {pending
                ? "Restoring the original limit or a longer one cancels the scheduled deletion. Otherwise the date stays the same."
                : "The longer limit applies immediately. It cannot bring back deleted events."}
            </p>
          )}
          <p>The audit log records this change with your name.</p>
        </Confirm>
      )}
    </div>
  );
}
