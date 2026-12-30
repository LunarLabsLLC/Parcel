import { Button, Notice, date } from "@parcel/ui";
import { useEffect, useRef } from "react";
import { api, client, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { recoveryMessage, twoStep } from "../../auth/steps/account";
import { signIn, twoStepSignIn } from "../../auth/steps/Terms";
import { device } from "./device";
import { newestNotice, sessionAdvice, sessions } from "./description";

export function Events({
  state,
  user,
  providers,
  passkeys,
  showProviders,
  endedOthers,
  renew,
  disabled,
}: {
  state: Schema["TwoStepSignIn"];
  user: Schema["User"];
  providers: string[];
  passkeys: boolean;
  showProviders: boolean;
  endedOthers: boolean;
  renew: () => void;
  disabled: boolean;
}) {
  const { wrong_codes: wrong, reset_at: reset, used_recovery_code: used, recovery_codes: codes } = state;
  const ended = state.sessions_ended_at;
  const through = newestNotice(reset, wrong?.at, ended);
  useEffect(() => {
    if (!state.notice_pending || !through) return;
    void api
      .POST("/me/two-step/notices/seen", { body: { through } })
      .then(() => {
        client.setQueryData<Schema["TwoStepSignIn"]>(twoStep.queryKey, (current) =>
          current?.reset_at === reset &&
          current.wrong_codes?.at === wrong?.at &&
          current.sessions_ended_at === ended
            ? { ...current, notice_pending: false }
            : current,
        );
      })
      .catch(() => {});
  }, [state.notice_pending, through, wrong?.at, reset, ended]);
  const { browser, system } = device(wrong?.user_agent ?? "");
  const password = !!user.password_changed_at;
  const names = providers.length
    ? new Intl.ListFormat("en", { type: "disjunction" }).format(providers)
    : "your provider";
  const provider = !password || providers.length > 0;
  function advice(own: boolean) {
    const [before, after] = sessionAdvice(password, passkeys, showProviders, own).split("sign-in");
    return (
      <p>
        {before}
        {after && signIn}
        {after}
      </p>
    );
  }
  const action = password
    ? provider
      ? "change your password now and check your account at " + names
      : "change your password now"
    : "check your account at " + names;
  return (
    <>
      {endedOthers && (
        <Notice tone="success">
          <strong>All other sessions are signed out</strong>
          <p>
            This {signIn} ended every other session of <bdi>{user.email}</bdi>. API keys and S3 access keys
            still work.
          </p>
          {advice(true)}
        </Notice>
      )}
      {reset && state.reset_by === "recovery_link" && (
        <Notice tone="caution">
          <strong>Someone used a recovery link</strong>
          <p>
            On {date(reset, true)}, a link from an administrator set a new password and signed you out
            everywhere.
          </p>
          <p>
            If this was not you, change your password and check any connected {signIn} providers.{" "}
            {user.password_from_recovery_link
              ? "You can change your password without knowing the current one."
              : "If you do not know the current password, ask the operator of " +
                location.host +
                " for a recovery link."}
          </p>
        </Notice>
      )}
      {reset && state.reset_by === "administrator" && (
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
      {ended && (
        <Notice tone="caution">
          <strong>An administrator signed you out everywhere</strong>
          <p>On {date(ended, true)}. That changed none of your ways to sign in and none of your keys.</p>
          {advice(false)}
          <p>If you did not ask for this, ask the operator of {location.host} why.</p>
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

export type Removal = { passkey?: string; last: boolean; ended: number };

export function Removed({ result, password }: { result: Removal; password: boolean }) {
  const { passkey, last, ended } = result;
  const online = useOnline();
  const callout = useRef<HTMLDivElement>(null);
  useEffect(() => {
    callout.current?.scrollIntoView({ block: "nearest" });
  }, []);
  const signOut = useSingleMutation({
    mutationFn: async () => (await api.DELETE("/me/sessions")).data!.ended_sessions,
    onSuccess: () => refresh("/me/sessions"),
  });
  const condition = "If you did not add this " + (passkey ? "passkey" : "authenticator app") + " yourself, ";
  const advice = [password && "change your password", !last && "create new recovery codes"]
    .filter(Boolean)
    .join(" and ");
  return (
    <div className="row between wrap" ref={callout}>
      <div className="grow" style={{ flexBasis: "20rem" }}>
        <strong>
          {last ? (
            "Two-step sign-in is off."
          ) : passkey ? (
            <>
              Passkey “<bdi>{passkey}</bdi>” removed
            </>
          ) : (
            "Authenticator app removed"
          )}
        </strong>
        {signOut.isSuccess ? (
          <>
            <p>{signOut.data ? sessions(signOut.data) : "No other session was signed in."}</p>
            {advice && (
              <p>
                {condition}
                {advice}.
              </p>
            )}
          </>
        ) : (
          <>
            <p>
              {ended
                ? sessions(ended) + " Others may still be signed in."
                : "Other sessions may still be signed in."}
            </p>
            <p>{condition}sign them out.</p>
            {advice && <p>Then {advice}.</p>}
          </>
        )}
      </div>
      {!signOut.isSuccess && (
        <div className="stack tight">
          <Button
            icon="logout"
            pending={signOut.isPending}
            isDisabled={!online}
            onPress={() => signOut.mutate()}
          >
            Sign out all other sessions
          </Button>
          {signOut.isError && (
            <p className="error" role="alert" style={{ contain: "inline-size" }}>
              The other sessions were not signed out. Try again.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
