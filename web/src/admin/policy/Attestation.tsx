import { useState } from "react";
import { Button, Form, Icon, Status, Time, visibleName } from "@parcel/ui";
import { actor } from "../../activity/Actor";
import { type Schema, ApiError } from "../../api/client";
import { ScopedPanel, NoteField, Refusal } from "../Scope";
import { attested, type Policy, type Patch } from "./model";
import { policyChanged } from "./review";
import { BucketCount } from "./Exposure";
import s from "./Policy.module.css";
const guide = (
  <a
    href="https://github.com/LunarLabsLLC/Parcel/blob/main/docs/self-hosting/cloudflare-csam.md"
    target="_blank"
    rel="noreferrer"
  >
    Setup guide
  </a>
);
export function Attestation({
  p,
  summary,
  blocked,
  withdraw,
  disabled,
  save,
  error,
  pending,
  reload,
  clear,
}: {
  p: Policy;
  summary?: Schema["ModerationSummary"];
  blocked: boolean;
  withdraw: () => void;
  disabled: boolean;
  save: (patch: Patch) => void;
  error: Error | null;
  pending: boolean;
  reload: () => void;
  clear: () => void;
}) {
  const [open, show] = useState(false);
  const [statement, write] = useState("");
  const [invalid, setInvalid] = useState(false);
  const record = p.hash_scan_attestation;
  const active = attested(p);
  const permit = p.attestation_permitted;
  const check = p.public_exposure === "requires_hash_scanner";
  const give = !record && permit === true && check && !p.exposure.public_links;
  const changed = error instanceof ApiError ? error.problem.current_policy : undefined;
  const close = () => {
    show(false);
    write("");
    clear();
    setInvalid(false);
  };
  const action = record ? "Withdraw attestation" : "Give attestation";
  return (
    <section className={"stack " + s.attestation}>
      <b>Attestation</b>
      {record ? (
        <>
          <dl className={s.facts}>
            <dt>Service</dt>
            <dd>
              {record.service === "cloudflare_csam" ? (
                "Cloudflare CSAM Scanning Tool"
              ) : (
                <code>{record.service}</code>
              )}
            </dd>
            <dt>Statement</dt>
            <dd className="well" style={{ whiteSpace: "pre-wrap" }}>
              {visibleName(record.statement)}
            </dd>
            <dt>Given by</dt>
            <dd className="row">
              {actor({ actor: record.attested_by })} {visibleName(record.attested_by.name)}
            </dd>
            <dt>Given</dt>
            <dd>
              <Time absolute value={record.attested_at} />
            </dd>
            <dt>Effect</dt>
            <dd>
              {active
                ? "In effect. Public buckets are open on this statement."
                : !permit
                  ? "No effect. Attestations are not permitted on this instance, so this statement opens nothing. It counts again if the server’s configuration permits them. Withdraw it to rule that out."
                  : check
                    ? "No effect now. A hash scanner checks every file. The statement counts again if that scanner stops working."
                    : "No effect now. Public sharing is not set to After a hash check."}
            </dd>
          </dl>
          <small>
            Parcel cannot verify this statement and does not notice when it stops being true. Withdraw it when
            the tool is turned off or the address leaves Cloudflare.
          </small>
        </>
      ) : (
        <p>
          {permit === false ? (
            "Not permitted on this instance."
          ) : !check ? (
            "None. An attestation counts only while public sharing is set to After a hash check."
          ) : p.exposure.public_links ? (
            "None. Not needed. A hash scanner checks every file."
          ) : (
            <>
              None. Your statement that Cloudflare’s CSAM Scanning Tool checks this instance’s public files
              opens public buckets only. {guide}
            </>
          )}
        </p>
      )}
      {!permit && (
        <div className={"row small muted " + s.lock}>
          <Icon name="lock" />
          <p>
            {p.attestation_reason.code === "forbidden_by_configuration" ? (
              <>
                <code>PARCEL_CLOUDFLARE_ATTESTATION</code> is <code>forbidden</code> in the server’s
                configuration, so public sharing opens only with a hash scanner. To permit attestations, set
                it to <code>permitted</code> and restart Parcel.
              </>
            ) : (
              p.attestation_reason.detail
            )}{" "}
            {guide}
          </p>
        </div>
      )}
      {(record || give) && (
        <div className="row wrap">
          <Button isDisabled={disabled || blocked} onPress={record ? withdraw : () => show(true)}>
            {action}
          </Button>
          {blocked && <small>Save or discard your changes first.</small>}
        </div>
      )}
      {open && (give || changed) && (
        <ScopedPanel
          title="Give an attestation for Cloudflare’s CSAM Scanning Tool?"
          close={close}
          locked={pending || !!statement}
        >
          <Form
            className="stack"
            onSubmit={(e) => {
              e.preventDefault();
              if (statement.trim().length < 10) {
                setInvalid(true);
                return;
              }
              if (give && !disabled && !blocked)
                save({
                  hash_scan_attestation: { service: "cloudflare_csam", statement: statement.trim() },
                });
            }}
          >
            <p>
              You state, under your name, that the tool is turned on for the address that serves this
              instance’s public files. Parcel cannot check this.
            </p>
            <h3>What it opens</h3>
            <dl className={s.facts}>
              <dt>Public buckets</dt>
              <dd>
                Open with the next request. <BucketCount summary={summary} />
              </dd>
              <dt>Signed download links</dt>
              <dd>
                Stay closed. They never pass through Cloudflare’s cache, so its tool never sees them. Only a
                hash scanner opens them.
              </dd>
            </dl>
            <div className="stack tight">
              <h3>What it does not cover</h3>
              <small>Cloudflare’s tool checks images. Videos, archives and documents are not checked.</small>
              <small>It checks a file after the file is public, when it enters Cloudflare’s cache.</small>
              <small>A file opened at an address that does not pass through Cloudflare is not checked.</small>
            </div>
            <p>
              <Status tone="caution">Weaker</Status> Parcel relies on your word in place of a check of its
              own. If the tool is turned off later, Parcel keeps serving.
            </p>
            <NoteField
              label="Statement"
              isRequired
              fixed={!give}
              isReadOnly={pending}
              value={statement}
              onChange={(v) => {
                write(v);
                setInvalid(false);
              }}
              hint="What you checked: the zone, and the address that receives Cloudflare’s notifications. For example: On for files.example.com. abuse@example.com reads the emails. It goes into the audit log with your name, the time and the address you sent it from, and cannot be changed later."
              error={
                invalid
                  ? "Write at least 10 characters about what you checked and where."
                  : error instanceof ApiError && error.problem.status === 422
                    ? "Write 10 to 2,000 characters."
                    : undefined
              }
            />
            <small>
              Whether this is enough for your service is a legal question. Confirm it with counsel. {guide}
            </small>
            {!(error instanceof ApiError && error.problem.status === 422) && (
              <Refusal
                subject="change"
                error={error}
                reload={changed && give ? undefined : reload}
                label="Reload policy"
              >
                {changed && (
                  <>
                    Not saved. {policyChanged(changed)}
                    {!give && " An attestation can no longer be given here."}
                  </>
                )}
              </Refusal>
            )}
            <div className="actions">
              <Button isDisabled={pending} onPress={close}>
                {give ? "Cancel" : "Close"}
              </Button>
              {give && (
                <Button type="submit" pending={pending} isDisabled={disabled || blocked} variant="confirm">
                  {action}
                </Button>
              )}
            </div>
          </Form>
        </ScopedPanel>
      )}
    </section>
  );
}
