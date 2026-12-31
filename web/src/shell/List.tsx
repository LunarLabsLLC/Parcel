import { Button, Field, Form, Panel } from "@parcel/ui";
import { useEffect, useEffectEvent, useState, type ReactNode } from "react";
import { useSingleMutation, useOnline } from "../api/client";
import { Failure } from "../api/Feedback";
import { useKeys, usePage } from "./location";
import { usePreferences } from "../account/preferences";
export function Filter({
  label,
  param = "q",
  debounce = false,
}: {
  label: string;
  param?: string;
  debounce?: boolean;
}) {
  const { search, update } = usePage();
  const { shortcuts } = usePreferences();
  const [draft, setDraft] = useState<string>();
  const commit = (value: string) => update({ [param]: value, cursor: undefined, object: undefined });
  const submit = useEffectEvent((value: string) => {
    void commit(value).then(() => setDraft((current) => (current === value ? undefined : current)));
  });
  useEffect(() => {
    if (draft === undefined) return;
    const timer = setTimeout(() => submit(draft), 250);
    return () => clearTimeout(timer);
  }, [draft]);
  useKeys({ "/": () => document.querySelector<HTMLInputElement>("#filter input")?.focus() }, !shortcuts);
  return (
    <div id="filter" className="grow" style={{ maxWidth: "var(--pc-layout-toast)" }}>
      <Field
        label={label}
        hiddenLabel
        icon="search-normal"
        placeholder={label + "…"}
        value={draft ?? search.get(param) ?? ""}
        onChange={debounce ? setDraft : commit}
      />
    </div>
  );
}
export function Clear({ noun, param = "q" }: { noun: string; param?: string }) {
  const { update } = usePage();
  return (
    <div className="content">
      <div className="row wrap">
        No {noun} match.
        <Button
          variant="link"
          onPress={() => update({ [param]: undefined, cursor: undefined, object: undefined })}
        >
          Clear filter
        </Button>
      </div>
    </div>
  );
}
export function Confirm({
  panel: Dialog = Panel,
  title,
  action,
  run,
  close,
  children,
  match,
  failure,
  primary,
  plain,
  disabled,
  stop,
  progress,
  compact,
}: {
  panel?: typeof Panel;
  title: ReactNode;
  progress?: string;
  compact?: boolean;
  action: string;
  run: () => Promise<unknown>;
  close: () => void;
  children: ReactNode;
  match?: string;
  failure?: (error: Error) => ReactNode;
  primary?: boolean;
  plain?: boolean;
  disabled?: boolean;
  stop?: (error: Error) => boolean;
}) {
  const online = useOnline();
  const [value, set] = useState("");
  const job = useSingleMutation({ mutationFn: run, onSuccess: close });
  const stopped = job.error && stop?.(job.error);
  const blocked = !online || disabled || (!!match && value !== match);
  return (
    <Dialog title={title} compact={compact} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (!stopped && !blocked) job.mutate();
        }}
      >
        {!stopped && children}
        {match && <Field label={"Type " + match + " to confirm"} value={value} onChange={set} isRequired />}
        {failure && job.error ? failure(job.error) : <Failure error={job.error} />}
        {job.isPending && progress && (
          <span className="sr" role="status">
            {progress}
          </span>
        )}
        <div className="actions">
          {!online && <small>Connection lost.</small>}
          <Button onPress={close} isDisabled={job.isPending}>
            {stopped ? "Close" : "Cancel"}
          </Button>
          {!stopped && (
            <Button
              type="submit"
              variant={primary ? "primary" : plain ? "secondary" : "confirm"}
              icon={action.startsWith("Delete") ? "trash" : undefined}
              pending={job.isPending}
              isDisabled={blocked}
            >
              {action}
            </Button>
          )}
        </div>
      </Form>
    </Dialog>
  );
}
export function ListStatus({
  count,
  query,
  children,
  end,
}: {
  count: number;
  query: { hasNextPage: boolean; isFetching: boolean; fetchNextPage: () => unknown };
  children?: ReactNode;
  end?: ReactNode;
}) {
  const online = useOnline();
  return (
    <div className="status">
      {children}
      <span className="row">
        {count.toLocaleString()} loaded
        {query.hasNextPage && (
          <Button
            size="sm"
            isDisabled={!online}
            pending={query.isFetching}
            onPress={() => void query.fetchNextPage()}
          >
            Load more
          </Button>
        )}
      </span>
      {end}
    </div>
  );
}
