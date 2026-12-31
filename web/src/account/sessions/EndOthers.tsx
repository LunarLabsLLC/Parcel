import { Button } from "@parcel/ui";
import { useEffect } from "react";
import { api, client, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { sessions } from "../security/description";

export const path = "/me/sessions";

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
  primary,
  disabled,
}: {
  action: ReturnType<typeof useEndOthers>;
  primary?: boolean;
  disabled?: boolean;
}) {
  const online = useOnline();
  return (
    <div className="stack tight">
      <Button
        icon="logout"
        variant={primary ? "primary" : "secondary"}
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
      {action.isError && (
        <p className="error" role="alert" style={{ contain: "inline-size" }}>
          The other sessions were not signed out. Try again.
        </p>
      )}
    </div>
  );
}
