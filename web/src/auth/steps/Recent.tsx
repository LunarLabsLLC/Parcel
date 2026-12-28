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
import { recoveryMessage, switched, twoStep } from "./account";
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
}: {
  user: Schema["User"];
  exit: () => void;
  done: () => void;
  admin?: boolean;
  expired?: boolean;
}) {
  const [disabled, setDisabled] = useState<ApiError>();
  const [second, setSecond] = useState(false);
  const config = useConfig();
  const password = user.password_changed_at !== null;
  const canUse = !!config.data?.passkeys && supportsPasskeys();
  const methods = useQuery({ ...twoStep, enabled: !expired && canUse });
  const providers = useProviders(!password && !expired);
  const passkey = canUse && (expired || methods.isError || methods.data?.passkeys.some((k) => k.usable));
  const available = password || passkey || providers.data?.data.some((p) => p.enabled && p.connection);
  const Dialog = admin ? ScopedPanel : Panel;
  const cancelLabel = admin ? "Exit admin" : expired ? "Go to sign-in" : "Cancel";
  async function finish(me: Schema["Me"], method?: Schema["SecondStepMethod"]) {
    if (me.user.id !== user.id) return switched(me);
    client.setQueryData(["/me"], me);
    const state = await client.fetchQuery({ ...twoStep, staleTime: 0 }).catch(() => null);
    done();
    if (method === "recovery_code" && state?.recovery_codes)
      window.dispatchEvent(
        new CustomEvent("parcel-toast", { detail: recoveryMessage(state.recovery_codes) }),
      );
  }
  function onError(error: Error) {
    if (error instanceof ApiError && error.problem.code === "account_disabled") setDisabled(error);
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
        finish={finish}
        cancel={exit}
        cancelLabel={cancelLabel}
        dialog={(title, body, dismiss) => (
          <Dialog compact locked={admin || expired} title={title} close={dismiss ?? exit}>
            <Offline />
            {body}
          </Dialog>
        )}
      />
    );
  const link = passkey ? <PasskeyButton onError={onError} link finish={finish} /> : null;
  return (
    <Dialog
      compact
      locked={admin || expired}
      title="Sign in again"
      close={exit}
      descriptionId="recent-sign-in"
    >
      <p id="recent-sign-in">
        {admin ? (
          <>Instance administration needs a {signIn} from the last hour.</>
        ) : expired ? (
          "Your session ended. Sign in to continue."
        ) : (
          <>
            This change needs a {signIn} from the last hour.
            {available && " Sign in again, then retry the change."}
          </>
        )}
      </p>
      <Offline />
      {password ? (
        <LoginForm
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
            <Providers
              onError={onError}
              providers={config.data?.oidc_providers ?? []}
              passkey={canUse ? finish : undefined}
              returnTo={location.pathname + location.search}
            />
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
