import { useBlocker } from "@tanstack/react-router";
import { Button, Panel } from "@parcel/ui";
export function Submit({
  close,
  action,
  pending,
  disabled,
  tip,
}: {
  close: () => void;
  action: string;
  pending?: boolean;
  disabled?: boolean;
  tip?: string;
}) {
  return (
    <div className="actions">
      {tip && <small id="submit-reason">{tip}</small>}
      <Button isDisabled={pending} onPress={close}>
        Cancel
      </Button>
      <Button
        type="submit"
        variant="primary"
        pending={pending}
        aria-describedby={tip ? "submit-reason" : undefined}
        isDisabled={disabled}
      >
        {action}
      </Button>
    </div>
  );
}
export function LeaveSecret({
  saved,
  codes = false,
  link = false,
}: {
  saved: boolean;
  codes?: boolean;
  link?: boolean;
}) {
  const leave = useBlocker({
    enableBeforeUnload: !saved,
    shouldBlockFn: () => !saved,
    withResolver: true,
  });
  return leave.status === "blocked" ? (
    <Panel
      compact
      title={
        link
          ? "Leave without copying this link?"
          : codes
            ? "Leave without storing these recovery codes?"
            : "Leave without storing this key?"
      }
      close={leave.reset}
    >
      <p>{codes ? "They" : "It"} cannot be shown again.</p>
      <div className="actions">
        <Button autoFocus onPress={leave.reset}>
          Cancel
        </Button>
        <Button variant="confirm" onPress={leave.proceed}>
          Leave
        </Button>
      </div>
    </Panel>
  ) : null;
}
