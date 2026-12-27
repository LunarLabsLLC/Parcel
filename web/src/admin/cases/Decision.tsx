import { useState } from "react";
import { Actions, Button, Check, Field, Form, date, visibleName } from "@parcel/ui";
import {
  useSingleMutation,
  ApiError,
  client,
  refresh,
  useOnline,
  useSubmission,
  type Schema,
} from "../../api/client";
import { moderation } from "../access";
import { usePage } from "../../shell/location";
import { ScopedPanel, Refusal, NoteField } from "../Scope";
import { State } from "../queue/Labels";
import { type Case, casePath } from "../queue/model";
import {
  available,
  changedAtSource,
  isAttached,
  differences,
  confirmation,
  matches,
  results,
  submitDecision,
  type Decision,
} from "./decisions";
import s from "./Case.module.css";

const wasBlocked = (c: Case) => c.file?.state === "flagged" || c.file?.state === "quarantined";
function questions(c: Case, days?: number) {
  const ref = <code className="mono">{c.id.slice(0, 8)}</code>;
  const key = Array.from(visibleName(c.key.split("/").at(-1) || c.key));
  const name =
    "“" + (key.length > 48 ? key.slice(0, 23).join("") + "…" + key.slice(-24).join("") : key.join("")) + "”";
  const confirmed = c.file?.state === "quarantined";
  const kept = c.content === "retained";
  const retention = days
    ? "for " + days + " days, until " + date(new Date(Date.now() + days * 86400000).toISOString())
    : "for the retention time of the policy";
  const release =
    c.content === "in_bucket"
      ? "The object stays in its bucket."
      : c.retain_until && Date.parse(c.retain_until) > Date.now()
        ? "The kept copy is deleted after " + date(c.retain_until) + "."
        : "The kept copy is past its retention time and will be deleted.";
  return {
    dismiss: {
      label: "Dismiss case",
      icon: "shield-tick",
      title: <>Dismiss case {ref}?</>,
      body: c.legal_hold
        ? "Release the legal hold before you dismiss this case."
        : kept
          ? "The owner already deleted this object. Dismissing ends the keeping of the reported copy, and Parcel deletes it."
          : c.content !== "in_bucket"
            ? "The case closes. There is no object to release."
            : changedAtSource(c)
              ? wasBlocked(c)
                ? "The object changed at its source after the finding. Dismissing closes the case and does not clear the object as it is now. Where the scan policy covers its bucket, it waits for a new scan, and its public and signed links answer 503 until that scan finishes. Elsewhere it is available again, not scanned."
                : "The object changed at its source after the finding. It was not blocked and stays as it is. The case closes."
              : wasBlocked(c)
                ? "The object becomes available again. Members can download it, and its public and signed links work as before."
                : "The object was not blocked and stays as it is. The case closes.",
    },
    quarantine: {
      label: confirmed ? "Confirm quarantine" : "Quarantine object",
      icon: "shield-cross",
      title: (confirmed ? "Confirm quarantine of " : "Quarantine object ") + name + "?",
      body: confirmed
        ? "A scanner already blocked this object. Confirming closes the review and keeps it blocked."
        : isAttached(c)
          ? "Nobody can download this object through Parcel, its owner included. Its public and signed links answer 404. Dismissing the case later releases it."
          : "Nobody can download, replace, change or delete this object, its owner included. Its public and signed links answer 404. Parcel keeps the bytes. Dismissing the case later releases it.",
    },
    remove: {
      label: "Remove object",
      icon: "trash",
      title: "Remove object " + name + "?",
      body:
        (kept
          ? "The owner already deleted this object. Parcel keeps the reported copy "
          : "The object leaves its bucket and cannot be put back from this interface. Parcel keeps its bytes ") +
        retention +
        ", and longer under a legal hold. Then they are deleted.",
    },
    suspend_owner: {
      label: "Suspend organization",
      icon: "slash",
      title: "Suspend organization “" + visibleName(c.organization?.name ?? "") + "”?",
      body: "No member can open the organization. Its API keys stop working, and its public and signed links are closed. Nothing is deleted. You can lift the suspension under Moderation, Suspensions.",
    },
    place_hold: {
      label: "Place legal hold",
      icon: "judge",
      title: <>Place a legal hold on case {ref}?</>,
      body: "Parcel keeps the object’s bytes until the hold is released, whatever the retention time says. A case on hold cannot be dismissed.",
    },
    release_hold: {
      label: "Release legal hold",
      icon: "judge",
      title: <>Release the legal hold on case {ref}?</>,
      body: "The retention time counts again. " + release,
    },
  } as const;
}
export function Decisions({
  c,
  days,
  next,
  reload,
}: {
  c: Case;
  days?: number;
  next?: string;
  reload: () => Promise<{ data?: Case; error: Error | null }>;
}) {
  const [action, set] = useState<Decision | "choose">();
  const [question, ask] = useState<{ item: Case; text: ReturnType<typeof questions>[Decision] }>();
  const [change, update] = useState<{ latest: Case; lines: string[]; refused: boolean }>();
  const prepare = useSingleMutation({
    mutationFn: async (a: Decision) => {
      const result = await reload();
      if (!result.error && result.data) {
        if (result.data.updated_at !== c.updated_at)
          update({ latest: result.data, lines: differences(c, result.data), refused: false });
        ask({ item: result.data, text: questions(result.data, days)[a] });
        set(a);
      } else set(undefined);
    },
  });
  const [note, write] = useState("");
  const [notice, tell] = useState("");
  const [typed, type] = useState("");
  const [disable, toggle] = useState(false);
  const { go, search } = usePage();
  const online = useOnline();
  const submit = useSubmission<Schema["ModerationActionRequest"]>();
  const job = useSingleMutation({
    mutationFn: (body: Schema["ModerationActionRequest"]) => submitDecision(c.id, submit(body)),
    onError: (error) => {
      if (error instanceof ApiError && error.problem.current_case) {
        const latest = error.problem.current_case;
        client.setQueryData([casePath(c.id)], latest);
        update({ latest, lines: differences(question!.item, latest), refused: true });
        type("");
      }
    },
    onSuccess: (data) => {
      client.setQueryData([casePath(c.id)], data);
      void refresh(moderation + "/summary", moderation + "/suspensions", "/orgs/", "/me");
      void client.invalidateQueries({ queryKey: [moderation + "/cases"], refetchType: "none" });
    },
  });
  function close() {
    set(undefined);
    ask(undefined);
    update(undefined);
    write("");
    tell("");
    type("");
    toggle(false);
    job.reset();
  }
  const all = available(c);
  const q = questions(c, days);
  const danger = (a: Decision) => a === "remove" || a === "suspend_owner";
  const buttons = all.map((a) => ({
    action: a,
    label: q[a].label,
    icon: q[a].icon,
    run: () => prepare.mutate(a),
    danger: danger(a),
    disabled: !online || prepare.isPending,
    reason: !online ? "Reconnect to decide." : undefined,
  }));
  const failure = job.error instanceof ApiError ? job.error.problem : undefined;
  const field = (key: string) => failure?.errors?.find((e) => e.field === key)?.detail;
  const suspended = failure?.code === "already_suspended";
  function dialog(a: Decision) {
    const {
      item,
      text: { title, label, body },
    } = question!;
    const required = confirmation(item, a);
    const settles = a === "dismiss" || a === "quarantine" || a === "remove";
    const latest = change?.latest;
    const obsolete = latest && (!available(latest).includes(a) || (a === "dismiss" && latest.legal_hold));
    const blocked = change?.refused && item !== latest;
    const valid = !obsolete && !blocked && matches(required, typed) && !!note.trim() && online;
    const notify = danger(a) || a === "quarantine";
    if (job.data) {
      const destination = next ? casePath(next) : moderation;
      const released =
        a === "dismiss" &&
        changedAtSource(item) &&
        wasBlocked(item) &&
        item.content === "in_bucket" &&
        job.data.file?.state;
      return (
        <ScopedPanel key="result" title={results[a]} close={close}>
          <div className="row wrap">
            <code>{visibleName(job.data.key)}</code>
            <State status={job.data.status} />
            {job.data.legal_hold && "On legal hold"}
            {job.data.organization?.suspended && "Organization suspended"}
          </div>
          {released === "pending" && <p>The object awaits a new scan.</p>}
          {released === "unscanned" && <p>The object is available again, not scanned.</p>}
          <div className="actions">
            <Button onPress={close}>Close</Button>
            {settles && (
              <Button
                variant="primary"
                autoFocus
                onPress={() => go(destination + (search.size ? "?" + search : ""))}
              >
                {destination === moderation ? "Back to queue" : "Next open case"}
              </Button>
            )}
          </div>
        </ScopedPanel>
      );
    }
    const lines = change && (
      <div className="stack tight small">
        {change.lines.map((line) => (
          <span key={line}>{line}</span>
        ))}
        {obsolete && <span>{label} no longer applies.</span>}
      </div>
    );
    if (obsolete && !change.refused)
      return (
        <ScopedPanel
          title={
            <>
              Case <code className="mono">{item.id.slice(0, 8)}</code> changed
            </>
          }
          close={close}
        >
          {lines}
          <div className="actions">
            <Button onPress={close}>Close</Button>
          </div>
        </ScopedPanel>
      );
    if (a === "dismiss" && item.legal_hold)
      return (
        <ScopedPanel
          title={
            <>
              Case <code className="mono">{c.id.slice(0, 8)}</code> is on legal hold
            </>
          }
          close={close}
        >
          <p>{body}</p>
          <div className="actions">
            <Button onPress={close}>Close</Button>
          </div>
        </ScopedPanel>
      );
    return (
      <ScopedPanel title={title} close={close} locked={!!note || !!notice || job.isPending}>
        <p>{body}</p>
        <Form
          className="stack"
          onSubmit={(e) => {
            e.preventDefault();
            if (valid && !job.isPending)
              job.mutate({
                expected_updated_at: item.updated_at,
                action: a,
                note: note.trim(),
                owner_notice: notify ? notice.trim() || null : undefined,
                disable_accounts: disable,
              });
          }}
        >
          <NoteField
            autoFocus
            label="Note"
            isRequired
            isReadOnly={job.isPending || obsolete}
            hint="Why you decided this. Only administrators of this instance can read it. It goes into the audit log and cannot be changed later."
            value={note}
            onChange={write}
            error={field("note")}
          />
          {notify && (
            <NoteField
              label={a === "suspend_owner" ? "Notice to members" : "Notice to the owner"}
              hint="Members of the organization see this text. Leave it empty when telling them could harm an investigation."
              value={notice}
              isReadOnly={job.isPending || obsolete}
              onChange={tell}
              error={field("owner_notice")}
            />
          )}
          {a === "suspend_owner" && (
            <div className="stack tight">
              <Check isSelected={disable} onChange={toggle} isDisabled={job.isPending || obsolete}>
                Also disable the accounts of its owners
              </Check>
              <small>
                They cannot sign in to any organization until the suspension is lifted. Administrators of this
                instance are not disabled. Owners who enter the right password see the notice to members.
              </small>
            </div>
          )}
          {required && !obsolete && (
            <Field
              mono
              label={
                <>
                  Type <code className="mono">{required}</code> to confirm
                </>
              }
              isRequired
              autoComplete="off"
              value={typed}
              isReadOnly={job.isPending}
              onChange={type}
            />
          )}
          {change && (
            <Refusal
              label="Review decision again"
              reload={
                blocked && !obsolete
                  ? () => {
                      ask({ item: change.latest, text: questions(change.latest, days)[a] });
                      job.reset();
                    }
                  : undefined
              }
            >
              <b>
                {change.refused
                  ? "Not saved. This case changed while this dialog was open."
                  : "This case changed since this page loaded it."}
              </b>
              {lines}
            </Refusal>
          )}
          {!failure?.current_case && failure?.status !== 422 && (
            <Refusal
              error={job.error}
              label={suspended ? "Open suspensions" : "Reload case"}
              reload={() => {
                close();
                if (suspended) void go(moderation + "/suspensions");
                else void refresh(casePath(c.id));
              }}
            >
              {failure?.code === "object_gone" &&
                (a === "quarantine"
                  ? "The object is no longer in the bucket."
                  : "The object is no longer in the bucket, and Parcel holds no copy.")}
            </Refusal>
          )}
          <div className="actions">
            <Button onPress={close} isDisabled={job.isPending}>
              {obsolete ? "Close" : "Cancel"}
            </Button>
            {!obsolete && (
              <Button
                type="submit"
                variant={required || a === "quarantine" ? "confirm" : "primary"}
                isDisabled={!valid}
                pending={job.isPending}
              >
                {label}
              </Button>
            )}
          </div>
        </Form>
      </ScopedPanel>
    );
  }
  return (
    <>
      <div className={"row " + s.desktop}>
        {buttons
          .filter((b) => !b.danger)
          .map((b) => (
            <Button
              key={b.label}
              pending={prepare.isPending && prepare.variables === b.action}
              isDisabled={b.disabled}
              size="sm"
              icon={b.icon}
              onPress={b.run}
            >
              {b.label}
            </Button>
          ))}
        <Actions label="More decisions" items={buttons.filter((b) => b.danger)} />
      </div>
      {!!all.length && (
        <div className={s.mobile}>
          <Button isDisabled={!online} icon="shield-security" onPress={() => set("choose")}>
            Decide
          </Button>
        </div>
      )}
      {action === "choose" ? (
        <ScopedPanel title="Decide" close={close}>
          {buttons.map((b, i) => (
            <div key={b.label} className="stack tight">
              <Button isDisabled={b.disabled} onPress={b.run} icon={b.icon}>
                {b.label}
              </Button>
              <small>{q[all[i]].body.split(". ")[0].replace(/\.?$/, ".")}</small>
            </div>
          ))}
        </ScopedPanel>
      ) : (
        action && dialog(action)
      )}
    </>
  );
}
