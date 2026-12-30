import { Button, Notice, visibleName } from "@parcel/ui";
import { ApiError, api, NotSent, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { ProviderEmail } from "../../auth/providers/Providers";
import { signIn } from "../../auth/steps/Terms";
import { ScopedPanel } from "../Scope";

type Account = Schema["Account"];

export function SignedOut({ account, count }: { account: Account; count: number }) {
  const person = <bdi>{visibleName(account.name)}</bdi>;
  const address = <ProviderEmail email={account.email} />;
  return count ? (
    <Notice tone="success">
      <strong>
        Signed out {address} everywhere. {count}&nbsp;{count === 1 ? "session" : "sessions"} ended.
      </strong>
      <p>
        Nothing else about the account changed. Ask {person} to sign in and to look through Sign-in and
        security for anything that they did not add.
      </p>
    </Notice>
  ) : (
    <Notice tone="info">
      No session of {address} was open, so none ended. A {signIn} that waited for its second step was stopped,
      if there was one. {person} still sees a notice.
    </Notice>
  );
}

export default function SignOut({
  account,
  close,
  done,
}: {
  account: Account;
  close: () => void;
  done: (result: number | "gone" | "self") => void;
}) {
  const online = useOnline();
  const send = useSingleMutation({
    mutationFn: async () =>
      (
        await api.DELETE("/admin/accounts/{account_id}/sessions", {
          params: { path: { account_id: account.id } },
        })
      ).data!.ended_sessions,
    onSuccess: done,
    onError: (error) => {
      if (!(error instanceof ApiError)) return;
      if (error.problem.status === 404) done("gone");
      if (error.problem.code === "self_sessions") done("self");
    },
  });
  const issue = send.error instanceof ApiError ? send.error.problem : undefined;
  const retry = send.error && issue?.code !== "recent_sign_in_required";
  const person = <bdi>{visibleName(account.name)}</bdi>;
  return (
    <ScopedPanel
      title={
        <>
          Sign out <ProviderEmail email={account.email} /> everywhere?
        </>
      }
      close={close}
      locked={send.isPending}
    >
      <p>
        This ends every session of {person}, in every browser, and stops a {signIn} of theirs that waits for
        its second step. They can sign in again at once.
      </p>
      <p>
        <strong>
          It takes away no way to sign in. Whoever has {person}’s password, a passkey of theirs or their{" "}
          {signIn} at a provider gets in again, and their API keys and S3 access keys keep working.
        </strong>
      </p>
      <p>{person} sees a notice about this when they next sign in. The audit log records that you did it.</p>
      {send.error && !issue && !(send.error instanceof NotSent) ? (
        <Notice>
          The request got no answer, and the sessions may have ended. Try again to be sure. A second try ends
          what is left.
        </Notice>
      ) : (
        <Failure error={send.error} failure="The sessions could not be ended. Try again." />
      )}
      {send.isPending && (
        <span role="status" className="sr">
          Signing out {account.email}
        </span>
      )}
      <div className="actions">
        {!online && <small>Connection lost.</small>}
        <Button isDisabled={send.isPending} onPress={close}>
          Cancel
        </Button>
        <Button variant="confirm" isDisabled={!online} pending={send.isPending} onPress={() => send.mutate()}>
          {retry ? "Try again" : "Sign out everywhere"}
        </Button>
      </div>
    </ScopedPanel>
  );
}
