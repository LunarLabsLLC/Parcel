import { useEffect, useState } from "react";
import { Button, Icon, Status } from "@parcel/ui";
import { ApiError, NotSent } from "../../api/client";
import { ScopedPanel, Refusal } from "../Scope";
import { closesLinks, display, review, titles, type Policy } from "./model";
import { sharingChanges, type Command, type Snapshot } from "./review";
import { SharingAfter } from "./Exposure";

function Checked({ time }: { time: number }) {
  const [now, tick] = useState(Date.now);
  useEffect(() => {
    const interval = setInterval(() => tick(Date.now()), 10000);
    return () => clearInterval(interval);
  }, []);
  const minutes = Math.floor((now - time) / 60000);
  return (
    <small>
      Checked {new Date(time).toISOString().slice(11, 16)} UTC{minutes > 0 && ", " + minutes + " min ago"}
    </small>
  );
}

export function ReviewDialog({
  snapshot,
  before,
  draft,
  close,
  run,
  pending,
  disabled,
  error,
  saving,
  reload,
}: {
  snapshot: Snapshot;
  before: Policy;
  draft: Policy;
  close: () => void;
  run: (command: Command) => void;
  pending: boolean;
  disabled: boolean;
  error: Error | null;
  saving: boolean;
  reload: () => void;
}) {
  const { current, withdraw, effect, failed, checked, warning, announcement } = snapshot;
  const { conflicts, items, after } = review(before, draft, current);
  const empty = withdraw ? !current.hash_scan_attestation : !items.length;
  const marked = failed || (effect && closesLinks(effect)) || (!withdraw && items.some((i) => i.weaker));
  const changed = effect && (withdraw ? effect.attestation.before === "in_effect" : sharingChanges(effect));
  const unanswered = saving && error && !(error instanceof ApiError || error instanceof NotSent);
  const refused = error instanceof ApiError && error.problem.status === 429;
  return (
    <ScopedPanel
      title={withdraw ? "Withdraw the attestation?" : "Change the moderation policy?"}
      close={close}
      locked={pending}
    >
      {warning && <Refusal>{warning}</Refusal>}
      {withdraw ? (
        !empty &&
        effect && (
          <p>
            {changed
              ? "Public buckets answer 403 with the next request, until a hash scanner checks their files or someone gives a new attestation."
              : "Nothing closes now. The statement stays in the audit log."}
          </p>
        )
      ) : (
        <>
          {items.map(({ key, weaker, message }) => (
            <section className="stack tight small" key={key}>
              <b>{titles[key]}</b>
              <div className="row wrap">
                <span className="muted">{display(key, current[key])}</span>
                <Icon name="arrow-right3" />
                <span className="sr">then</span>
                {display(key, after[key])}
              </div>
              <p>
                {weaker && <Status tone="caution">Weaker</Status>} {message}
                {key === "scan_public" &&
                  !after.scan_public &&
                  after.public_exposure === "requires_hash_scanner" &&
                  effect?.attestation.after === "in_effect" &&
                  " The attestation keeps public buckets open, and their files are then served without any scan."}
              </p>
            </section>
          ))}
          {!!conflicts.length && (
            <section className="stack tight small">
              <h3>Changed since you opened this page</h3>
              {conflicts.map((key) => (
                <p key={key}>
                  {titles[key]} · {display(key, before[key])} → {display(key, current[key])}
                  {JSON.stringify(before[key]) !== JSON.stringify(draft[key]) &&
                    (JSON.stringify(current[key]) === JSON.stringify(draft[key])
                      ? ". The same as your change."
                      : ". Your change is not sent.")}
                </p>
              ))}
            </section>
          )}
        </>
      )}
      {empty && <p>{withdraw ? "This attestation was already withdrawn." : "Nothing is left to save."}</p>}
      {changed && <SharingAfter effect={effect} purge={current.public_exposure === "allowed"} />}
      {effect &&
        !changed &&
        !withdraw &&
        items.some(({ key }) => ["public_exposure", "scan_public", "public_without_scan"].includes(key)) && (
          <p>Sharing does not change. Nothing opens and nothing closes.</p>
        )}
      {checked && (!withdraw || changed) && (
        <div className="row between wrap">
          <Checked time={checked} />
          {!failed && (
            <Button
              size="sm"
              icon="refresh-arrow"
              pending={pending && !saving}
              isDisabled={disabled}
              onPress={() => run("check")}
            >
              Check again
            </Button>
          )}
        </div>
      )}
      {announcement && (
        <span className="sr" role="status" key={checked}>
          {announcement}
        </span>
      )}
      {failed && (
        <Refusal>
          <div className="stack tight">
            Parcel could not check what this change opens and closes. The consequences above are the rule of
            each setting.
            {failed instanceof ApiError && <code>{failed.problem.request_id}</code>}
            <div>
              <Button
                size="sm"
                isDisabled={disabled}
                pending={pending && !saving}
                onPress={() => run("check")}
              >
                Try again
              </Button>
            </div>
          </div>
        </Refusal>
      )}
      {refused ? (
        <Refusal>
          {saving && "Not saved. "}
          {error.message}
        </Refusal>
      ) : (
        <Refusal error={error} subject="change" reload={reload} label="Reload policy" />
      )}
      <div className="actions">
        <Button onPress={close} isDisabled={pending}>
          {empty ? "Close" : "Cancel"}
        </Button>
        {!empty && (
          <Button
            variant={marked ? "confirm" : "primary"}
            onPress={() => run(failed || unanswered ? "unchecked" : "save")}
            pending={pending && saving}
            isDisabled={disabled}
          >
            {failed ? "Save without a check" : withdraw ? "Withdraw attestation" : "Save policy"}
          </Button>
        )}
      </div>
    </ScopedPanel>
  );
}
