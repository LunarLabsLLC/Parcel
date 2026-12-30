import { useState } from "react";
import { Button, Check, Copy, Notice, Time, visibleName } from "@parcel/ui";
import {
  api,
  ApiError,
  idempotencyKey,
  NotSent,
  useOnline,
  useSingleMutation,
  type Schema,
} from "../../api/client";
import { Failure } from "../../api/Feedback";
import { ProviderEmail } from "../../auth/providers/Providers";
import { waitMessage } from "../../auth/steps/Code";
import { signIn, twoStepSignIn } from "../../auth/steps/Terms";
import { LeaveSecret } from "../../shell/Submit";
import { ScopedPanel } from "../Scope";
import s from "./People.module.css";

const route = "/admin/accounts/{account_id}/recovery-link";
export const disabledReason = "This account is disabled, so a recovery link would not open it.";
export type RecoveryResult = "created" | "revoked" | "missing" | "gone";

export default function Recovery({
  account,
  revoke,
  update,
  reset,
  close,
  self,
}: {
  account: Schema["Account"];
  revoke: boolean;
  update: (account: Schema["Account"] | undefined, result?: RecoveryResult) => void;
  reset: () => void;
  close: () => void;
  self: () => void;
}) {
  const online = useOnline();
  const [key, rotate] = useState(idempotencyKey);
  const [lost, replace] = useState(false);
  const [link, reveal] = useState<Schema["CreatedRecoveryLink"]>();
  const replacing = !!account.recovery_link_expires_at || lost;
  const action = revoke ? "Revoke link" : replacing ? "Replace recovery link" : "Create recovery link";
  const send = useSingleMutation({
    mutationFn: async () => {
      const path = { account_id: account.id };
      if (revoke) {
        await api.DELETE(route, { params: { path } });
        update({ ...account, recovery_link_expires_at: null }, "revoked");
      } else {
        const { data } = await api.POST(route, { params: { path, header: { "Idempotency-Key": key } } });
        reveal(data!);
      }
    },
    onError: (error) => {
      if (!(error instanceof ApiError)) return;
      const { status, code } = error.problem;
      if (status === 404) {
        if (revoke) update({ ...account, recovery_link_expires_at: null }, "missing");
        else update(undefined, "gone");
      } else if (code === "self_recovery") self();
      else if (code === "account_disabled")
        update({ ...account, disabled: true, recovery_link_expires_at: null });
      else if (code === "idempotency_secret_not_replayable") {
        replace(true);
        rotate(idempotencyKey());
      }
    },
  });
  if (link)
    return (
      <Reveal
        account={account}
        link={link}
        done={() => update({ ...account, recovery_link_expires_at: link.expires_at }, "created")}
      />
    );
  const issue = send.error instanceof ApiError ? send.error : undefined;
  const code = issue?.problem.code;
  const refused = code === "account_disabled" || code === "provider_sign_in";
  const timeout = send.error && !issue && !(send.error instanceof NotSent);
  const retry =
    send.error &&
    code !== "recent_sign_in_required" &&
    code !== "idempotency_secret_not_replayable" &&
    issue?.problem.status !== 429;
  const person = <bdi>{visibleName(account.name)}</bdi>;
  return (
    <ScopedPanel
      compact={revoke}
      title={
        <>
          {revoke ? "Revoke the" : replacing ? "Replace the" : "Create a"} recovery link for{" "}
          <ProviderEmail email={account.email} />?
        </>
      }
      locked={send.isPending}
      close={close}
    >
      {revoke ? (
        <p>
          The link stops working at once. {person}’s account does not change. You can create a new link at any
          time.
        </p>
      ) : (
        <>
          {replacing && <p>The link that is outstanding stops working at once.</p>}
          <p>
            Whoever opens the link sets a new password for this account. That signs {person} out everywhere
            and removes their authenticator app, every passkey and the recovery codes. Their API keys keep
            working, and a connected {signIn} provider stays connected.
          </p>
          <p>
            <strong>
              Make sure that {person} asked for this, and give the link to them alone. Anyone who has the link
              gets into the account.
            </strong>
          </p>
          <p>
            Parcel sends no email. You copy the link in the next step and hand it over yourself. It works once
            and expires, and the next step says when. Until it is used, the account does not change and{" "}
            {person} is told nothing. After it is used they see a notice when they sign in. The audit log
            records that you created the link.
          </p>
        </>
      )}
      {refused ? (
        <Notice>
          {issue?.message}
          <p>Nothing was changed.</p>
        </Notice>
      ) : code === "idempotency_secret_not_replayable" ? (
        <Notice>
          A recovery link was created, and it cannot be shown again. Replace it to get one that you can copy.
        </Notice>
      ) : issue?.problem.status === 429 && issue.retryAfter ? (
        <Notice>{waitMessage(issue.retryAfter)}</Notice>
      ) : timeout ? (
        <Notice>The request got no answer.</Notice>
      ) : (
        <Failure error={send.error} />
      )}
      {send.isPending && (
        <span role="status" className="sr">
          {revoke ? "Revoking recovery link" : "Creating recovery link"}
        </span>
      )}
      <div className="actions">
        {!online && <small>Connection lost.</small>}
        <Button isDisabled={send.isPending} onPress={close}>
          Cancel
        </Button>
        {code === "provider_sign_in" && account.two_step && (
          <Button onPress={reset}>
            <span>Reset {twoStepSignIn}</span>
          </Button>
        )}
        {!refused && (
          <Button
            variant={revoke ? "confirm" : "primary"}
            isDisabled={!online}
            pending={send.isPending}
            onPress={() => send.mutate()}
          >
            {retry ? "Try again" : action}
          </Button>
        )}
      </div>
    </ScopedPanel>
  );
}

function Reveal({
  account,
  link,
  done,
}: {
  account: Schema["Account"];
  link: Schema["CreatedRecoveryLink"];
  done: () => void;
}) {
  const [copied, setCopied] = useState(false);
  const [shown, show] = useState(false);
  return (
    <ScopedPanel
      locked
      silent
      title={
        <>
          Recovery link for <ProviderEmail email={account.email} />
        </>
      }
      close={done}
      descriptionId="link-description"
    >
      <p id="link-description">Copy this link now. It cannot be shown again.</p>
      <div className={s.secret}>
        <span id="link-label">Link</span>
        <output aria-labelledby="link-label" aria-live="off">
          {shown ? (
            link.url
          ) : (
            <>
              <span aria-hidden="true">
                {link.url.split("#")[0]}#<span className="term">••••••••</span>
              </span>
              <span className="sr">Hidden</span>
            </>
          )}
        </output>
        <Button size="sm" variant="quiet" aria-pressed={shown} onPress={() => show(!shown)}>
          {shown ? "Hide" : "Show"}
        </Button>
        <Copy value={link.url} label="Copy recovery link" />
        <span>Expires</span>
        <Time absolute value={link.expires_at} />
      </div>
      <p>
        Give it to <bdi>{visibleName(account.name)}</bdi> alone, where you know that it is them: in person, on
        a call or in a chat that you both use already. It works once.
      </p>
      <div className="actions">
        <Check style={{ marginInlineEnd: "auto" }} isSelected={copied} onChange={setCopied}>
          I have copied the link.
        </Check>
        <Button isDisabled={!copied} variant="primary" onPress={done}>
          Done
        </Button>
      </div>
      <LeaveSecret saved={false} link />
    </ScopedPanel>
  );
}
