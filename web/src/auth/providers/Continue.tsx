import { useEffect, useEffectEvent, useState } from "react";
import { useIsMutating, useQuery } from "@tanstack/react-query";
import { Button, Field, Form, Notice } from "@parcel/ui/core";
import {
  ApiError,
  api,
  clearSignIn,
  client,
  dropAttempt,
  useConfig,
  useGet,
  useOnline,
  useSingleMutation,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { Auth, DisabledAccount, LoginForm, Stage } from "../Stage";
import { signIn } from "../steps/Terms";
import { PasskeyButton } from "../steps/PasskeyButton";
import { supportsPasskeys } from "../steps/passkey";
import { Second } from "../steps/Second";
import { rememberSignIn, signedIn, twoStep } from "../steps/account";
import { EndingSessions } from "../steps/Sessions";
import { sessionToast } from "../steps/sessionToast";
import { loginDestination } from "../destination";
import { refusal, useAttempt } from "./attempt";
import { ProviderEmail } from "./Providers";
import { SignInAgain } from "./SignInAgain";
import s from "../Stage.module.css";

export default function Continue({ connected }: { connected: (name: string) => void }) {
  const [finishing, setFinishing] = useState(false);
  const attempt = useAttempt(!finishing);
  const { go } = usePage();
  const [next] = useState(() => loginDestination(sessionStorage.getItem("parcel.sign-in"), location.origin));
  const [initial] = useState(() => sessionStorage.getItem("parcel.end-others"));
  const second = attempt.data?.step === "second_step";
  const saved = second ? sessionStorage.getItem("parcel.end-others") : initial;
  const returning = saved === "end-and-return" || saved === "return";
  const carried = saved === "end" || saved === "end-and-return";
  const choice = useState(carried);
  const endOthers = second ? carried : choice[0];
  const [address, setAddress] = useState<string>();
  const [linking, link] = useState(false);
  const [step, set] = useState<"choose" | "login" | "register" | "stopped">("choose");
  const online = useOnline();
  const busy = useIsMutating() > 0;
  const cancel = useSingleMutation({
    mutationFn: async () => {
      await dropAttempt();
      await go("/login", true);
    },
  });
  function onError(error: Error, email?: string) {
    if (error instanceof ApiError && error.problem.code === "sign_in_stopped") {
      clearSignIn();
      setAddress(email);
      set("stopped");
    }
  }
  const register = useSingleMutation({
    onError: (error) => onError(error),
    mutationFn: async (name: string) => {
      const { data } = await api.POST("/auth/attempt/register", { body: { name } });
      await finish(data!, true);
    },
  });
  const result = attempt.data;
  const provider = result?.provider?.name;
  const navigate = useEffectEvent((to: string) => go(to, true));
  const complete = useEffectEvent((me: Schema["Me"]) => finish(me));
  useEffect(() => {
    if (finishing || !result || result.step === "connect") return;
    if (result.step === "signed_in" || result.step === "none") clearSignIn();
    if (result.step === "signed_in") {
      const controller = new AbortController();
      void api
        .GET("/me", { signal: controller.signal })
        .then(async ({ data }) => {
          if (controller.signal.aborted) return;
          await complete(data!);
        })
        .catch(() => {
          if (!controller.signal.aborted) void navigate(next ?? "/");
        });
      return () => controller.abort();
    }
    if (result.step === "connected") void navigate("/account/security");
  }, [result, next, finishing]);
  async function finish(me: Schema["Me"], created = false) {
    setFinishing(true);
    const target = next?.split("?")[0] === "/login/continue" ? "/" : (next ?? (created ? "/welcome" : "/"));
    const end = !created && endOthers;
    const destination = await signedIn(me, target, end);
    if (!created && (linking || result?.step === "connect") && provider) connected(provider);
    await go(returning ? target : destination, true);
    if (returning) sessionToast(client.getQueryData(twoStep.queryKey), end);
  }
  if (finishing || !result || result.step === "signed_in" || result.step === "connected")
    return (
      <Stage title="Signing in" sub={<code>{location.host}</code>}>
        <Result inline query={attempt}>
          {() => null}
        </Result>
      </Stage>
    );
  if (result.step === "second_step" && result.second_step)
    return (
      <Second
        key={attempt.dataUpdatedAt}
        methods={result.second_step.methods}
        finish={(me) => finish(me)}
        endOthers={endOthers}
      />
    );
  if (result.reason === "sign_in_not_recent")
    return <RepeatSignIn message={refusal(result)} returnTo={next ?? "/"} finish={finish} />;
  if (result.reason === "account_disabled") return <DisabledAccount notice={result.notice} />;
  if (step === "stopped" || result.step === "none")
    return <Auth register={false} stopped={{ checked: choice[0], email: address }} />;
  if (result.step !== "connect" || !result.reported || !provider)
    return <Auth register={false} notice={<Notice tone="info">{refusal(result)}</Notice>} />;
  const { name, email } = result.reported;
  return (
    <Stage
      title={
        step === "choose"
          ? `Connect ${provider} to Parcel`
          : step === "login"
            ? "Sign in to your Parcel account"
            : "Create your account"
      }
      sub={<code>{location.host}</code>}
    >
      <p>
        <bdi>{provider}</bdi> signed you in as
        {step === "choose" && name && (
          <>
            {" "}
            <bdi>{name}</bdi>
          </>
        )}
        <br />
        <strong>
          <ProviderEmail email={email} />
        </strong>
      </p>
      {step === "login" && (
        <p>
          After you sign in, this <bdi>{provider}</bdi> {signIn} opens your Parcel account.
        </p>
      )}
      {step === "register" && <p>Your new account gets this address.</p>}
      {step === "choose" && (
        <p>
          This {signIn} is not connected to a Parcel account. Parcel never connects accounts by email address.
        </p>
      )}
      {carried && step !== "register" && <EndingSessions />}
      {step === "choose" ? (
        <>
          <Button size="lg" variant="stage" onPress={() => set("login")}>
            Sign in to my Parcel account
          </Button>
          {result.may_register ? (
            <Button size="lg" onPress={() => set("register")}>
              Create a new account
            </Button>
          ) : (
            <p>New accounts need an invitation on this instance.</p>
          )}
        </>
      ) : step === "login" ? (
        <LoginForm
          connect
          choice={carried ? undefined : choice}
          resume={finish}
          onError={onError}
          nextStep={(email) => {
            rememberSignIn(next ?? "", choice[0], returning);
            client.setQueryData(["sign-in-email"], email);
            link(true);
            void attempt.refetch();
          }}
        />
      ) : (
        <Form
          className={s.form}
          onSubmit={(e) => {
            e.preventDefault();
            register.mutate(String(new FormData(e.currentTarget).get("name")).trim());
          }}
        >
          <Field
            label="Name"
            name="name"
            autoComplete="name"
            defaultValue={name}
            autoFocus
            isRequired
            maxLength={100}
          />
          {register.error instanceof ApiError && register.error.problem.code === "email_taken" ? (
            <Notice>
              An account with this address exists.{" "}
              <Button variant="link" onPress={() => set("login")}>
                Sign in to it to connect {provider}
              </Button>
              .
            </Notice>
          ) : (
            <Failure login error={register.error} />
          )}
          <Button type="submit" size="lg" variant="stage" pending={register.isPending} isDisabled={!online}>
            Create account
          </Button>
        </Form>
      )}
      <Failure error={cancel.error} />
      <div className={step === "choose" ? s.alternate : "row between"}>
        {step !== "choose" && (
          <Button variant="link" isDisabled={busy} onPress={() => set("choose")}>
            Back
          </Button>
        )}
        <Button
          variant="link"
          pending={cancel.isPending}
          isDisabled={!online || busy}
          onPress={() => cancel.mutate()}
        >
          {step === "choose" ? "Sign in another way" : "Cancel"}
        </Button>
      </div>
    </Stage>
  );
}

function RepeatSignIn({
  message,
  returnTo,
  finish,
}: {
  message: string;
  returnTo: string;
  finish: (me: Schema["Me"]) => Promise<void>;
}) {
  const { go } = usePage();
  const session = useGet("/me", (signal) => api.GET("/me", { signal }));
  const config = useConfig();
  const canUse = !!config.data?.passkeys && supportsPasskeys();
  const methods = useQuery({ ...twoStep, enabled: canUse });
  const passkey = canUse && !!methods.data?.passkeys.some((k) => k.usable);
  const busy = useIsMutating() > 0;
  const cancel = () => go("/account/security", true);
  if (session.error instanceof ApiError && session.error.problem.status === 401)
    return <Auth register={false} notice={<Notice tone="info">{message}</Notice>} />;
  return (
    <Stage title="Sign in again" sub={<code>{location.host}</code>}>
      <Result inline query={session}>
        {({ user }) => (
          <>
            <Notice tone="info">
              {message}
              {user.password_changed_at
                ? passkey
                  ? " Or use your Parcel password or a passkey."
                  : " Or enter your Parcel password."
                : passkey && " Or use a passkey."}
            </Notice>
            {user.password_changed_at && (
              <LoginForm
                repeat
                email={user.email}
                resume={finish}
                nextStep={() => void client.invalidateQueries({ queryKey: ["/auth/attempt"] })}
              />
            )}
            {passkey && <PasskeyButton finish={finish} />}
            <SignInAgain returnTo={returnTo} hasPassword={!!user.password_changed_at} />
            <Button variant="link" isDisabled={busy} onPress={cancel}>
              Cancel
            </Button>
          </>
        )}
      </Result>
    </Stage>
  );
}
