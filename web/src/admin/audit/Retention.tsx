import { useState } from "react";
import { Button, Field, Form, Notice } from "@parcel/ui";
import { api, ApiError, client, NotSent, useOnline, useSubmission, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import { problem, refused } from "../../organization/Actions";
import { Confirm } from "../../shell/List";
import { ScopedPanel } from "../Scope";
import s from "./Audit.module.css";
import { settings, useRetention } from "./log";
import { calendarDate, deletion, duration } from "./words";

export default function Retention() {
  const query = useRetention(useOnline());
  return (
    <Result query={query} layout="form" lines={2}>
      {(saved) => <Editor saved={saved} disabled={query.isFetching || !!query.error} />}
    </Result>
  );
}

function Editor({ saved, disabled }: { saved: Schema["InstanceAuditSettings"]; disabled: boolean }) {
  const online = useOnline();
  const [draft, edit] = useState<string>();
  const [checked, validate] = useState(false);
  const [review, confirm] = useState(false);
  const [message, report] = useState<string>();
  const [unanswered, explain] = useState<string>();
  const submit = useSubmission<Schema["InstanceAuditSettingsRequest"]>();
  const { retention_days: current, deletion_starts_at: pending, replaced_days: replaced } = saved;
  const text = draft ?? String(current);
  const days = Number(text);
  const invalid = !/^\d+$/.test(text) || days < 30 || days > 3650;
  const blocked = !online || disabled || invalid || days === current;
  const shorter = days < current;
  const cancel = replaced
    ? "To cancel the deletion, set " + duration(replaced) + " or more."
    : "To cancel the deletion, set the earlier limit or a longer one. The audit log has the change under Configuration.";

  async function save() {
    explain(undefined);
    let after: Schema["InstanceAuditSettings"];
    try {
      after = (await api.PUT(settings, submit({ retention_days: days }))).data!;
    } catch (error) {
      if (error instanceof NotSent || (error instanceof ApiError && error.problem.status < 500)) throw error;
      const result = await api.GET(settings).catch(() => undefined);
      if (!result?.data) {
        explain("Parcel got no answer. Check the limit again to see whether a deletion is scheduled.");
        throw error;
      }
      after = result.data;
      if (after.retention_days !== days) {
        client.setQueryData([settings], after);
        explain(
          "Parcel got no answer. The limit is " +
            (after.retention_days === current ? "still " : "now ") +
            duration(after.retention_days) +
            ".",
        );
        throw error;
      }
    }
    client.setQueryData([settings], after);
    edit(undefined);
    report(
      after.deletion_starts_at
        ? after.deletion_starts_at === pending
          ? "The limit is now " + duration(days) + ". The date did not change."
          : undefined
        : (pending ? "Scheduled deletion cancelled. " : "") +
            "This log now keeps events for " +
            duration(days) +
            ".",
    );
  }
  return (
    <div className="content form">
      <Form
        className="stack"
        validationBehavior="aria"
        onSubmit={(event) => {
          event.preventDefault();
          if (!blocked) confirm(true);
        }}
      >
        <div className="stack tight">
          <h2>How long to keep events</h2>
          <p className="small muted">
            This limit is for the audit log of the instance. Events inside an organization are not deleted.
          </p>
        </div>
        {pending && (
          <Notice tone="caution">
            <div className="row between wrap">
              <div>
                <strong>{deletion(current, pending, true)}</strong>
                <p>{cancel}</p>
                {message && <p>{message}</p>}
              </div>
              {replaced && (
                <Button
                  variant="quiet"
                  size="sm"
                  isDisabled={!online || disabled}
                  onPress={() => {
                    edit(String(replaced));
                    report(undefined);
                    confirm(true);
                  }}
                >
                  Restore {duration(replaced)}
                </Button>
              )}
            </div>
          </Notice>
        )}
        {!pending && message && <Notice tone="success">{message}</Notice>}
        <div className={"stack " + s.limit}>
          <Field
            name="retention_days"
            label="Keep events for"
            inputMode="numeric"
            autoComplete="off"
            isRequired
            value={text}
            onBlur={() => validate(true)}
            onKeyDown={(event) => {
              if (event.key === "Enter") validate(true);
            }}
            onChange={(value) => {
              validate(false);
              report(undefined);
              edit(value);
            }}
            hint="30 to 3,650 days. The default is 365 days."
            error={checked && invalid ? "Enter a whole number from 30 to 3,650." : undefined}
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
          failure={(error) => (unanswered ? <Notice>{unanswered}</Notice> : refused(error))}
          run={save}
        >
          {shorter ? (
            <>
              <p>
                <strong>{deletion(days, new Date(Date.now() + 7 * 86400000).toISOString())}</strong>
              </p>
              <p>
                {pending
                  ? "The seven-day wait starts again. " +
                    (replaced
                      ? "Setting " + duration(replaced) + " or more before then cancels the deletion."
                      : cancel)
                  : "You have seven days to restore the current limit of " + duration(current) + "."}{" "}
                Deleted events cannot be recovered.
              </p>
            </>
          ) : !pending ? (
            <p>
              The limit increases from {duration(current)} to {duration(days)}. The longer limit applies
              immediately. It cannot bring back deleted events.
            </p>
          ) : !replaced ? (
            <p>{cancel}</p>
          ) : days >= replaced ? (
            <p>This cancels the deletion scheduled for {calendarDate(pending)}. No event is deleted.</p>
          ) : (
            <>
              <p>
                <strong>{deletion(days, pending)}</strong>
              </p>
              <p>The date does not change. {cancel}</p>
            </>
          )}
          <p>The audit log records this change with your name.</p>
        </Confirm>
      )}
    </div>
  );
}
