import { useState } from "react";
import { Link, useBlocker } from "@tanstack/react-router";
import { Button, Check, Field, Status, Time } from "@parcel/ui";
import {
  type Schema,
  useSingleMutation,
  useSubmission,
  ApiError,
  client,
  refresh,
  useOnline,
} from "../../api/client";
import { ReviewDialog } from "./ReviewDialog";
import { runReview, sharingChanges, path, type Command, type Snapshot } from "./review";
import { moderation } from "../access";
import { ScopedPanel, Refusal } from "../Scope";
import { SharingNow } from "./Exposure";
import { Attestation } from "./Attestation";
import { Options, Uploads, type Change } from "./Inputs";
import {
  titles,
  hasScanner,
  attested,
  changes,
  review,
  type Policy as Saved,
  type Scanners,
  type Setting,
} from "./model";
import s from "./Policy.module.css";

export default function Policy({
  saved,
  scanners,
  summary,
}: {
  summary?: Schema["ModerationSummary"];
  saved: Saved;
  scanners?: Scanners;
}) {
  const online = useOnline();
  const [editing, set] = useState<{ base: Saved; draft: Saved }>();
  const [result, show] = useState<string>();
  const [toast, notify] = useState(false);
  const [reset, resetForm] = useState(0);
  const p = editing?.draft ?? saved;
  const before = editing?.base ?? saved;
  const unsaved = changes(before, p);
  const dirty = unsaved.length > 0;
  const [snapshot, showReview] = useState<Snapshot>();
  const submit = useSubmission<Schema["UpdateModerationPolicyRequest"]>();
  const job = useSingleMutation({
    mutationFn: (command: Command) =>
      runReview(
        submit,
        typeof command === "object" || command === "withdraw" ? saved : before,
        p,
        command,
        snapshot,
      ),
    onSuccess: (data, command) => {
      if ("current" in data) {
        if (data.current.updated_at !== before.updated_at) client.setQueryData([path], data.current);
        showReview(data);
        return;
      }
      client.setQueryData([path], data);
      const attestation = typeof command === "object" || snapshot?.withdraw;
      if (attestation && dirty) set({ base: data, draft: review(before, p, data).after });
      else set(undefined);
      showReview(undefined);
      resetForm((v) => v + 1);
      if (attestation) show(snapshot?.withdraw ? "Attestation withdrawn" : "Attestation given");
      else if (snapshot?.effect && sharingChanges(snapshot.effect)) show("Policy saved");
      else {
        notify(true);
        setTimeout(() => notify(false), 3500);
      }
      void refresh("/orgs/", moderation + "/summary", "/me", "/auth/config");
    },
    onError: (err, command) => {
      if (typeof command === "object" && err instanceof ApiError && err.problem.current_policy)
        client.setQueryData([path], err.problem.current_policy);
      if (
        typeof command !== "object" &&
        err instanceof ApiError &&
        (err.problem.status === 422 || err.problem.code === "no_scanner_configured")
      )
        showReview(undefined);
    },
  });
  const discard = () => {
    set(undefined);
    resetForm((v) => v + 1);
    job.reset();
  };
  const closeReview = () => {
    if (snapshot && snapshot.current.updated_at !== before.updated_at) {
      const base = snapshot.current;
      client.setQueryData([path], base);
      set({ base, draft: review(before, p, base).after });
      resetForm((v) => v + 1);
    }
    showReview(undefined);
    job.reset();
  };
  const issue = job.error instanceof ApiError ? job.error.problem : undefined;
  const error = (key: Setting) => issue?.errors?.find((e) => e.field === key)?.detail;
  const disabled = !online || job.isPending;
  const edit: Change = (key, value) => {
    if (!disabled) {
      set({ base: before, draft: { ...p, [key]: value } });
      job.reset();
    }
  };
  useBlocker({
    disabled: !dirty,
    shouldBlockFn: () => !window.confirm("Discard your unsaved policy changes?"),
    enableBeforeUnload: dirty,
  });
  const reload = async () => {
    await client.refetchQueries({ queryKey: [path], exact: true });
    const data = client.getQueryData<Saved>([path]);
    if (!data || client.getQueryState([path])?.error) return;
    set({ base: data, draft: review(before, p, data).after });
    if (typeof job.variables !== "object" || data.hash_scan_attestation || issue?.current_policy)
      resetForm((v) => v + 1);
    showReview(undefined);
    job.reset();
  };
  const needsScanner = (scanners && !hasScanner(scanners)) || issue?.code === "no_scanner_configured";
  const props = { p, edit, disabled, error };
  return (
    <>
      <div className={"content " + s.form} key={reset}>
        <small>
          Last changed <Time absolute value={saved.updated_at} />
        </small>
        <section className="stack">
          <h3>Public sharing</h3>
          <SharingNow policy={saved} summary={summary} />
          <Options name="public_exposure" {...props} />
          <Attestation
            summary={summary}
            p={saved}
            blocked={unsaved.some((k) => k === "public_exposure" || k === "scan_public")}
            disabled={disabled}
            pending={job.isPending}
            error={job.error}
            clear={job.reset}
            save={job.mutate}
            withdraw={() => job.mutate("withdraw")}
            reload={reload}
          />
        </section>
        <section className="stack">
          <h3>What is scanned</h3>
          {(["scan_public", "scan_private"] as const).map((name) => (
            <div className={"stack tight " + s.check} key={name}>
              <Check
                isSelected={p[name]}
                isDisabled={disabled || !!needsScanner || !scanners}
                onChange={(v) => edit(name, v)}
              >
                {titles[name]}
              </Check>
              <small>
                {name === "scan_public"
                  ? "Checked before anyone outside the organization can get them."
                  : "Every object, including those nobody shared. Tell your users before you turn this on."}
              </small>
              {name === "scan_public" && p.public_exposure === "requires_hash_scanner" && (
                <>
                  <small>
                    Public sharing needs this. With it off, nothing is compared with known hashes.
                  </small>
                  {attested(saved) && (
                    <small>
                      <Status tone="caution">Weaker</Status> An attestation is in effect. With this off, files
                      in public buckets are served without any scan.
                    </small>
                  )}
                </>
              )}
              {error(name) && <span className="error">{error(name)}</span>}
            </div>
          ))}
          {needsScanner && (
            <p>
              Needs a scanner. None is configured. <Link to={moderation + "/scanners"}>Scanners</Link>
            </p>
          )}
        </section>
        <section className="stack">
          <h3>Without a result</h3>
          <Options name="public_without_scan" {...props} />
          <Options name="malware_action" {...props} />
          <Options name="oversize_action" {...props} />
          <small>A match in the hash list always quarantines. No setting changes that.</small>
        </section>
        <Uploads {...props} />
        <section className="stack">
          <h3>Retention</h3>
          <div className="row wrap">
            Keep removed objects and reporters’ contact details for{" "}
            <div className={s.number}>
              <Field
                label="Retention in days"
                hiddenLabel
                inputMode="numeric"
                value={String(p.retention_days || "")}
                isDisabled={disabled}
                onChange={(v) => {
                  if (/^\d*$/.test(v) && Number.isSafeInteger(Number(v))) edit("retention_days", Number(v));
                }}
                error={error("retention_days") ? "Enter 1 to 3,650 days." : undefined}
              />
            </div>{" "}
            days
          </div>
          <small>Counts from the removal or the decision. A legal hold keeps bytes longer.</small>
        </section>
      </div>
      {dirty && (
        <div className={s.save}>
          {!snapshot && typeof job.variables !== "object" && !error("retention_days") && (
            <Refusal error={job.error} subject="change" reload={reload} label="Reload policy" />
          )}
          <div className="row wrap">
            <span className="grow">
              {unsaved.length} unsaved {unsaved.length === 1 ? "change" : "changes"}
            </span>
            <Button onPress={discard} isDisabled={job.isPending}>
              Discard
            </Button>
            <Button
              variant="primary"
              isDisabled={disabled}
              pending={job.isPending && job.variables === "review"}
              onPress={() => job.mutate("review")}
            >
              Review changes
            </Button>
          </div>
        </div>
      )}
      {toast && (
        <div className={s.save} role="status">
          Policy saved
        </div>
      )}
      {snapshot && (
        <ReviewDialog
          snapshot={snapshot}
          before={before}
          draft={p}
          close={closeReview}
          reload={() => job.mutate("reload")}
          run={job.mutate}
          disabled={disabled}
          pending={job.isPending}
          error={job.error}
          saving={job.variables === "save" || job.variables === "unchecked"}
        />
      )}
      {!dirty && !snapshot && job.variables === "withdraw" && job.error && (
        <div className={s.save}>
          <Refusal error={job.error} subject="change" reload={reload} label="Reload policy" />
        </div>
      )}
      {result && (
        <ScopedPanel title={result} close={() => show(undefined)}>
          <SharingNow policy={saved} summary={summary} />
          <div className="actions">
            <Button autoFocus variant="primary" onPress={() => show(undefined)}>
              Close
            </Button>
          </div>
        </ScopedPanel>
      )}
    </>
  );
}
