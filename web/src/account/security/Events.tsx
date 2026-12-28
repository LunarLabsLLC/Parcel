import { Button, Notice, date } from "@parcel/ui";
import { useEffect } from "react";
import { api, client, type Schema } from "../../api/client";
import { recoveryMessage, twoStep } from "../../auth/steps/account";
import { twoStepSignIn } from "../../auth/steps/Terms";
import { device } from "./device";

export function Events({
  state,
  password,
  providers,
  renew,
  disabled,
}: {
  state: Schema["TwoStepSignIn"];
  password: boolean;
  providers: string[];
  renew: () => void;
  disabled: boolean;
}) {
  const { wrong_codes: wrong, reset_at: reset, used_recovery_code: used, recovery_codes: codes } = state;
  useEffect(() => {
    if (!state.notice_pending || !(wrong || reset)) return;
    void api
      .POST("/me/two-step/notices/seen")
      .then(() => {
        client.setQueryData<Schema["TwoStepSignIn"]>(twoStep.queryKey, (current) =>
          current?.reset_at === reset && current.wrong_codes?.at === wrong?.at
            ? { ...current, notice_pending: false }
            : current,
        );
      })
      .catch(() => {});
  }, [state.notice_pending, wrong, reset]);
  const { browser, system } = device(wrong?.user_agent ?? "");
  const names = providers.length
    ? new Intl.ListFormat("en", { type: "disjunction" }).format(providers)
    : "your provider";
  const provider = !password || providers.length > 0;
  const action = password
    ? provider
      ? "change your password now and check your account at " + names
      : "change your password now"
    : "check your account at " + names;
  return (
    <>
      {reset && (
        <Notice tone="caution">
          <strong>An administrator reset your {twoStepSignIn}</strong>
          <p>On {date(reset, true)}. Your authenticator app, passkeys and recovery codes were removed.</p>
          <p>
            If you did not ask for this,{" "}
            {password ? "change your password" : "tell the operator of " + location.host}. Then set up{" "}
            {twoStepSignIn} again.
          </p>
        </Notice>
      )}
      {wrong && (
        <Notice tone="caution">
          <strong>Someone entered wrong codes for your account</strong>
          <p>
            On {date(wrong.at, true)}, from{" "}
            {browser && system ? browser + " on " + system : "an unknown browser"}
            {wrong.ip && (
              <>
                {" "}
                at <code>{wrong.ip}</code>
              </>
            )}
            .
          </p>
          <p>
            They had already {password && "entered your password"}
            {provider && (password ? " or " : "") + "signed in at " + names}. If this was not you, {action}.
            If it was you, nothing needs doing.
          </p>
        </Notice>
      )}
      {used && codes && (
        <Notice tone="caution">
          <div className="row between wrap">
            <p>{recoveryMessage(codes)}</p>
            <Button size="sm" isDisabled={disabled} onPress={renew}>
              Create new codes
            </Button>
          </div>
        </Notice>
      )}
    </>
  );
}
