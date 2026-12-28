import { useEffect, useState, type ReactNode } from "react";
import { Button, Field, Form, Notice, Panel, Name, Tile, type Glyph } from "@parcel/ui";
import { ApiError, NotSent, refresh, useOnline, useSingleMutation } from "../api/client";
import { Failure } from "../api/Feedback";
import { Submit } from "../shell/Submit";
import { directory } from "./data";

export function problem(error: Error | null) {
  return error instanceof ApiError ? error.problem : undefined;
}
export function refused(
  error: Error | null,
  noun = "change",
  extra = "Nothing was changed.",
  fields: string[] = [],
) {
  if (!error) return null;
  const p = problem(error);
  if (error instanceof NotSent || p?.status === 401 || p?.code === "recent_sign_in_required")
    return <Failure error={error} />;
  if (!p || p.status >= 500 || p.code === "idempotency_in_progress")
    return (
      <Notice>
        Parcel got no answer.{" "}
        {noun === "key"
          ? "The key may have changed. Check the list and revoke it if you did not receive its secret."
          : "The " + noun + " may have been saved."}
      </Notice>
    );
  if (p.errors?.length)
    return (
      <>
        {p.errors
          .filter((e) => !fields.includes(e.field))
          .map((e) => (
            <Notice key={e.field}>{e.detail}</Notice>
          ))}
      </>
    );
  return (
    <Notice>
      <div className="stack tight">
        <strong>
          {p.code === "last_owner" ? "An organization needs at least one owner." : error.message}
        </strong>
        {p.code === "last_owner" ? "Make someone else an owner first." : extra}
      </div>
    </Notice>
  );
}
export const toast = (detail: string) => window.dispatchEvent(new CustomEvent("parcel-toast", { detail }));
export function useChange<T, V = void>(
  org: string,
  run: (v: V) => Promise<T>,
  done: (result: T, v: V) => void,
) {
  return useSingleMutation({
    mutationFn: run,
    onSuccess: done,
    onSettled: (_result, error) => {
      if (
        !error ||
        !(error instanceof ApiError) ||
        [403, 404, 409].includes(error.problem.status) ||
        error.problem.errors?.some((e) => e.field === "expires_at") ||
        error.problem.status >= 500
      )
        void refresh(directory(org) + "/", "/me");
    },
  });
}
export function useUndo(org: string) {
  const [undo, set] = useState<{ label: string; run: () => Promise<unknown> }>();
  const online = useOnline();
  const job = useChange(
    org,
    async () => undo?.run(),
    () => {
      set(undefined);
      toast("Change undone");
    },
  );
  useEffect(() => {
    if (!undo || job.isPending || job.error) return;
    const t = setTimeout(() => set(undefined), 8000);
    return () => clearTimeout(t);
  }, [undo, job.isPending, job.error]);
  return {
    offer: (label: string, run: () => Promise<unknown>) => {
      job.reset();
      set({ label, run });
    },
    message: undo && (
      <div className="toast row between" role="status">
        {job.error ? refused(job.error) : undo.label}
        {job.error ? (
          <Button size="sm" onPress={() => set(undefined)}>
            Close
          </Button>
        ) : (
          <Button size="sm" isDisabled={!online} pending={job.isPending} onPress={() => job.mutate()}>
            Undo
          </Button>
        )}
      </div>
    ),
  };
}
export function Identity({
  item,
  icon,
  mark,
  children,
}: {
  mark?: ReactNode;
  item: { name: string; description?: string };
  icon: Glyph;
  children?: ReactNode;
}) {
  return (
    <div className="row">
      <Tile icon={icon} size="xs" />
      <div className="grow stack tight">
        <div className="row tight wrap">
          <Name value={item.name} />
          {mark}
        </div>
        {item.description && (
          <small className={children ? "truncate wide" : undefined} title={item.description}>
            {item.description}
          </small>
        )}
        {children}
      </div>
    </div>
  );
}
export function Details({
  org,
  kind,
  item,
  save,
  done,
  close,
  children,
  disabled,
}: {
  org: string;
  kind: string;
  item?: { name: string; description: string };
  save: (body: { name: string; description: string }) => Promise<{ id: string }>;
  done: (id: string) => void;
  close: () => void;
  children?: ReactNode;
  disabled?: boolean;
}) {
  const online = useOnline();
  const [name, set] = useState(item?.name ?? "");
  const [description, describe] = useState(item?.description ?? "");
  const job = useChange(
    org,
    async () => save({ name: name.trim(), description: description.trim() }),
    (r) => done(r.id),
  );
  const p = problem(job.error);
  const taken = p?.code === "name_taken";
  const create = "Create " + kind;
  return (
    <Panel compact title={item ? "Edit details" : create} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        <Field
          label="Name"
          value={name}
          onChange={(v) => {
            set(v);
            if (taken) job.reset();
          }}
          autoFocus
          isRequired
          maxLength={100}
          error={
            taken
              ? "A " + kind + " with this name exists."
              : p?.errors?.find((e) => e.field === "name")?.detail
          }
        />
        <Field
          label="Description"
          value={description}
          error={p?.errors?.find((e) => e.field === "description")?.detail}
          onChange={describe}
          maxLength={500}
        />
        {children}
        {!taken && refused(job.error, kind, undefined, ["name", "description"])}
        <Submit
          action={item ? "Save changes" : create}
          pending={job.isPending}
          close={close}
          disabled={
            !online || !!disabled || !name.trim() || (item?.name === name && item.description === description)
          }
        />
      </Form>
    </Panel>
  );
}
