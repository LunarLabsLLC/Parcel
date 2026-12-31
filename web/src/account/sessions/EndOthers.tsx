import { Button } from "@parcel/ui";
import { useEffect } from "react";
import {
  api,
  ApiError,
  client,
  NotSent,
  refresh,
  useOnline,
  useSingleMutation,
  type Schema,
} from "../../api/client";
import { Header } from "../../shell/Header";
import { sessions } from "../security/description";
import s from "./Sessions.module.css";

export const path = "/me/sessions";

export function sessionFailure(error: Error | null) {
  const reason = error instanceof NotSent ? error.cause : error;
  return !!error && !(reason instanceof ApiError && reason.problem.status === 401);
}

export async function removeSessions(id?: string) {
  await client.cancelQueries({ queryKey: [path] });
  client.setQueryData<Schema["SessionList"]>([path], (list) =>
    list ? { ...list, data: list.data.filter((s) => (id ? s.id !== id : s.current)) } : undefined,
  );
  void refresh(path);
}

export function useEndOthers() {
  const action = useSingleMutation({
    mutationFn: async () => {
      const count = (await api.DELETE(path)).data!.ended_sessions;
      return sessions(count).trim() || "No other session was signed in.";
    },
    onSuccess: () => removeSessions(),
  });
  const { reset } = action;
  useEffect(() => {
    window.addEventListener("parcel-session-restored", reset);
    return () => window.removeEventListener("parcel-session-restored", reset);
  }, [reset]);
  return action;
}

export function EndOthers({
  action,
  placement,
  disabled,
}: {
  action: ReturnType<typeof useEndOthers>;
  placement?: "header" | "page";
  disabled?: boolean;
}) {
  const online = useOnline();
  const controls = (
    <>
      <Button
        data-session-action
        icon="logout"
        variant={placement ? "primary" : "secondary"}
        pending={action.isPending}
        isDisabled={!online || disabled}
        tip={!online ? "Connection lost." : undefined}
        onPress={() => action.mutate()}
      >
        Sign out all other sessions
      </Button>
      {action.isPending && (
        <span className="sr" role="status">
          Signing out other sessions
        </span>
      )}
    </>
  );
  const failure = sessionFailure(action.error) && (
    <p
      className={placement === "header" ? "error " + s.failure : "error"}
      role="alert"
      style={{ contain: "inline-size" }}
    >
      The other sessions were not signed out. Try again.
    </p>
  );
  return placement === "header" ? (
    <>
      <Header>{controls}</Header>
      {failure}
    </>
  ) : (
    <div className={placement === "page" ? "content " + s.action : "stack tight"}>
      {controls}
      {failure}
    </div>
  );
}
