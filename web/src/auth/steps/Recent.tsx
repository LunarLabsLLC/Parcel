import { useState } from "react";
import { Button, Panel } from "@parcel/ui";
import { ApiError, client, useConfig, type Schema } from "../../api/client";
import { Providers } from "../providers/Providers";
import { Offline } from "../../api/Feedback";
import { ScopedPanel } from "../../admin/Scope";
import { DisabledAccount, LoginForm } from "../Stage";
import { SignInAgain } from "../providers/SignInAgain";
import { useProviders } from "../providers/attempt";
import { PasskeyButton } from "./PasskeyButton";
import { supportsPasskeys } from "./passkey";
import { endedOthers, switched, twoStep } from "./account";
import { sessionToast } from "./sessionToast";
import { SessionChoice, Stopped } from "./Sessions";
import { signIn } from "./Terms";
import { Challenge } from "./Second";
import { useQuery } from "@tanstack/react-query";
import s from "../Stage.module.css";

export default function Recent({
  user,
  exit,
  done,
  admin = false,
  expired = false,
  minutes = 60,
}: {
  user: Schema["User"];
  exit: () => void;
  done: () => void;
  admin?: boolean;
  expired?: boolean;
  minutes?: number;
}) {
  const [disabled, setDisabled] = useState<ApiError>();
  const [second, setSecond] = useState(false);
  const choice = useState(false);
  const [stopped, setStopped] = useState<boolean>();
  function restart() {
    setSecond(false);
    setStopped(choice[0]);
  }
  const config = useConfig();
  const password = user.password_changed_at !== null;
  const canUse = !!config.data?.passkeys && supportsPasskeys();
  const methods = useQuery({ ...twoStep, enabled: !expired && canUse });
  const providers = useProviders(!password && !expired);
  const passkey = canUse && (expired || methods.isError || methods.data?.passkeys.some((k) => k.usable));
  const available = password || passkey || providers.data?.data.some((p) => p.enabled && p.connection);
  const Dialog = admin ? ScopedPanel : Panel;
  const limit = minutes < 60 ? `last ${minutes} minutes` : "last hour";
  const entry = admin && minutes >= 60;
  const cancelLabel = entry ? "Exit admin" : expired ? "Go to sign-in" : "Cancel";
  async function finish(me: Schema["Me"], method?: Schema["SecondStepMethod"]) {
    if (me.user.id !== user.id) return switched(me);
    client.setQueryData(["/me"], me);
    const state = await client.fetchQuery({ ...twoStep, staleTime: 0 }).catch(() => null);
    if (choice[0]) client.setQueryData(endedOthers, me.user.id);
    done();
    sessionToast(state, choice[0], method === "recovery_code", expired);
  }
  function onError(error: Error) {
    if (error instanceof ApiError && error.problem.code === "account_disabled") setDisabled(error);
    if (expired && error instanceof ApiError && error.problem.code === "sign_in_stopped") restart();
  }
  if (disabled)
    return (
      <Dialog compact locked title="This account is disabled" close={exit}>
        <DisabledAccount dialog notice={disabled.problem.notice} />
      </Dialog>
    );
  if (second)
    return (
      <Challenge
        endOthers={choice[0]}
        stopped={expired ? restart : undefined}
        finish={finish}
        cancel={exit}
        cancelLabel={cancelLabel}
        dialog={(title, body, dismiss) => (
          <Dialog compact locked={entry || expired} title={title} close={dismiss ?? exit}>
            <Offline />
            {body}
          </Dialog>
        )}
      />
    );
  const link = passkey ? (
    <PasskeyButton onError={onError} link finish={finish} endOthers={expired ? choice[0] : undefined} />
  ) : null;
  return (
    <Dialog
      compact
      locked={entry || expired}
      title="Sign in again"
      close={exit}
      descriptionId="recent-sign-in"
    >
      <p id="recent-sign-in">
        {entry ? (
          <>Instance administration needs a {signIn} from the last hour.</>
        ) : expired ? (
          "Your session ended. Sign in to continue."
        ) : (
          <>
            This change needs a {signIn} from the {limit}.
            {available && " Sign in again, then retry the change."}
          </>
        )}
      </p>
      <Offline />
      {stopped !== undefined && <Stopped checked={stopped} />}
      {password ? (
        <LoginForm
          key={String(stopped)}
          choice={expired ? choice : undefined}
          onError={expired ? onError : undefined}
          email={user.email}
          cancel={exit}
          cancelLabel={cancelLabel}
          resume={finish}
          alternative={link && <div className={s.methods}>{link}</div>}
          nextStep={() => setSecond(true)}
        />
      ) : (
        <>
          {expired ? (
            <>
              <SessionChoice choice={choice} />
              <Providers
                expired
                endOthers={choice[0]}
                onError={onError}
                providers={config.data?.oidc_providers ?? []}
                passkey={canUse ? finish : undefined}
                returnTo={location.pathname + location.search}
              />
            </>
          ) : passkey ? (
            <PasskeyButton onError={onError} finish={finish} />
          ) : (
            <SignInAgain />
          )}
          <div className="actions">
            <Button onPress={exit}>{cancelLabel}</Button>
          </div>
        </>
      )}
    </Dialog>
  );
}
