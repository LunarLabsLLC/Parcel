import { Button, Notice } from "@parcel/ui/core";
import { ApiError, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { signWithPasskey } from "./passkey";
import { useSigningIn } from "./Sessions";

export function PasskeyButton({
  finish,
  link = false,
  disabled = false,
  endOthers,
  onError,
}: {
  onError?: (error: Error) => void;
  finish: (me: Schema["Me"]) => void | Promise<void>;
  link?: boolean;
  disabled?: boolean;
  endOthers?: boolean;
}) {
  const online = useOnline();
  const busy = useSigningIn();
  const job = useSingleMutation({
    mutationKey: ["login"],
    onError: (error) => onError?.(error),
    mutationFn: async () => finish(await signWithPasskey(false, endOthers)),
  });
  const issue = job.error instanceof ApiError ? job.error.problem : undefined;
  return (
    <>
      <Button
        size={link ? "md" : "lg"}
        icon={link ? undefined : "finger-scan"}
        variant={link ? "link" : "secondary"}
        isDisabled={disabled || !online || (busy && !job.isPending)}
        pending={job.isPending}
        onPress={() => job.mutate()}
      >
        {link ? "Use a passkey" : "Sign in with a passkey"}
      </Button>
      {job.error && (
        <Notice>
          {issue && issue.code !== "passkey_refused" ? job.error.message : "No passkey was used."}
          {issue?.notice && <p>{issue.notice}</p>}
        </Notice>
      )}
    </>
  );
}
