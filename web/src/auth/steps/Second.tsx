import { useEffect, useRef, useState, type ReactNode } from "react";
import { Button, Form, Notice } from "@parcel/ui/core";
import {
  ApiError,
  api,
  clearSignIn,
  client,
  dropAttempt,
  useOnline,
  useSingleMutation,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { Auth, Stage, DisabledAccount } from "../Stage";
import { useQuery } from "@tanstack/react-query";
import { Code, codeValue, selectInput, waitMessage } from "./Code";
import { signIn } from "./Terms";
import { EndingSessions } from "./Sessions";
import { signWithPasskey, supportsPasskeys } from "./passkey";
import s from "../Stage.module.css";

type Method = Schema["SecondStepMethod"];
type Props = {
  finish: (me: Schema["Me"], method: Method) => void | Promise<void>;
  dialog?: (title: string, body: ReactNode, dismiss?: () => void) => ReactNode;
  cancel?: () => void;
  cancelLabel?: string;
  endOthers?: boolean;
  stopped?: () => void;
};

export function Challenge(props: Props) {
  const attempt = useQuery({
    queryKey: ["/auth/attempt", "second"],
    gcTime: 0,
    queryFn: async ({ signal }) => (await api.GET("/auth/attempt", { signal })).data!,
  });
  const methods = attempt.data?.second_step?.methods;
  useEffect(() => {
    if (attempt.data && !methods && props.stopped) props.stopped();
  }, [attempt.data, methods, props.stopped]);
  if (methods) return <Second {...props} methods={methods} />;
  if (attempt.data && props.stopped) return null;
  const body = (
    <>
      <Result inline query={attempt}>
        {() => <Notice>This {signIn} took too long and was stopped. Start again.</Notice>}
      </Result>
      <Button onPress={props.cancel}>{props.cancelLabel ?? "Cancel"}</Button>
    </>
  );
  return props.dialog ? (
    props.dialog("Enter your code", body)
  ) : (
    <Stage title="Enter your code" sub={<code>{location.host}</code>}>
      {body}
    </Stage>
  );
}

export function Second({
  methods,
  finish,
  dialog,
  cancel,
  cancelLabel = "Cancel",
  endOthers = false,
  stopped: restart,
}: Props & { methods: Method[] }) {
  const { go } = usePage();
  const online = useOnline();
  const form = useRef<HTMLFormElement>(null);
  const [method, set] = useState<Method | undefined>(methods[0]);
  const [email] = useState(() => client.getQueryData<string>(["sign-in-email"]));
  const [checked] = useState(endOthers);
  const [help, show] = useState(false);
  const [until, wait] = useState(0);
  useEffect(() => {
    if (!until) return;
    const timeout = setTimeout(() => wait(0), Math.max(0, until - Date.now()));
    return () => clearTimeout(timeout);
  }, [until]);
  const key = method === "passkey";
  const recovery = method === "recovery_code";
  const end = useSingleMutation({
    mutationFn: async () => {
      await dropAttempt();
      if (cancel) cancel();
      else await go("/login", true);
    },
  });
  const submit = useSingleMutation({
    mutationFn: async (value: string) => {
      if (!method) return;
      const me =
        method === "passkey"
          ? await signWithPasskey(true)
          : (await api.POST("/auth/attempt/code", { body: { method, code: value } })).data!;
      await finish(me, method);
    },
    onError: (error) => {
      if (error instanceof ApiError && error.problem.code === "sign_in_stopped") {
        clearSignIn();
        restart?.();
        return;
      }
      if (error instanceof ApiError && error.problem.status === 429 && method === "authenticator_app")
        wait(error.retryAfter ?? 0);
      if (!key) selectInput(form.current, "code");
    },
  });
  const busy = submit.isPending || end.isPending;
  const issue = submit.error instanceof ApiError ? submit.error.problem : undefined;
  const stopped = issue?.code === "sign_in_stopped";
  const error =
    issue?.code === "invalid_code"
      ? recovery
        ? "That recovery code did not work, or was used before."
        : "That code did not work. Codes change every 30 seconds. Enter the one your app shows now."
      : method === "authenticator_app" && until > 0
        ? waitMessage(until)
        : undefined;
  const title =
    help || !method
      ? "Ask the operator"
      : key
        ? "Use your passkey"
        : recovery
          ? "Enter a recovery code"
          : "Enter your code";
  const alternatives = methods
    .filter((m) => m !== method)
    .map((m) => (
      <Button
        key={m}
        isDisabled={busy}
        variant="link"
        onPress={() => {
          submit.reset();
          set(m);
        }}
      >
        {m === "passkey"
          ? "Use a passkey"
          : m === "recovery_code"
            ? "Use a recovery code"
            : "Use your authenticator app"}
      </Button>
    ));
  const cancelButton = (
    <Button
      variant={dialog ? "secondary" : "link"}
      pending={end.isPending}
      isDisabled={busy || !online}
      onPress={() => end.mutate()}
    >
      {cancelLabel}
    </Button>
  );
  if (stopped && !dialog) return <Auth register={false} stopped={{ checked, email }} />;
  if (issue?.code === "account_disabled")
    return dialog ? (
      dialog("This account is disabled", <DisabledAccount dialog notice={issue.notice} />)
    ) : (
      <DisabledAccount notice={issue.notice} />
    );
  const fatal = stopped || issue?.code?.startsWith("invitation_");
  const body = (
    <>
      {fatal ? (
        <>
          <Notice>{submit.error?.message}</Notice>
          {issue?.notice && <p>{issue.notice}</p>}
          <Button onPress={() => (cancel ? cancel() : go("/login", true))}>
            {cancel ? cancelLabel : "Use another account"}
          </Button>
        </>
      ) : help || !method ? (
        <>
          <p>
            Only the operator of {location.host} can reset your {signIn}. Write to them.
          </p>
          {method ? (
            <Button variant="link" onPress={() => show(false)}>
              Back
            </Button>
          ) : (
            cancelButton
          )}
        </>
      ) : (
        <>
          <Form
            ref={form}
            key={method}
            className={dialog ? "stack" : s.form}
            onSubmit={(e) => {
              e.preventDefault();
              submit.mutate(codeValue(e.currentTarget));
            }}
          >
            {endOthers && <EndingSessions />}
            {!key && (
              <Code
                busy={busy}
                recovery={recovery}
                error={error}
                clear={() => {
                  if (submit.error) submit.reset();
                }}
              />
            )}
            {key &&
            (!supportsPasskeys() || (submit.error && (!issue || issue.code === "passkey_refused"))) ? (
              <Notice>No passkey was used.</Notice>
            ) : !error &&
              submit.error &&
              !(
                issue?.status === 429 &&
                method === "authenticator_app" &&
                submit.error instanceof ApiError &&
                submit.error.retryAfter
              ) ? (
              <Notice>{submit.error.message}</Notice>
            ) : null}
            {dialog && alternatives.length > 0 && <div className={s.methods}>{alternatives}</div>}
            <div className={dialog ? "actions" : s.submit}>
              {dialog && cancelButton}
              <Button
                variant={dialog ? "primary" : "stage"}
                size={dialog ? "md" : "lg"}
                type="submit"
                pending={submit.isPending}
                isDisabled={
                  !online ||
                  end.isPending ||
                  (key && !supportsPasskeys()) ||
                  (method === "authenticator_app" && until > 0)
                }
              >
                {key ? "Use passkey" : "Continue"}
              </Button>
            </div>
          </Form>
          {!dialog && alternatives}
          {!dialog && (
            <>
              <Button isDisabled={busy} variant="link" onPress={() => show(true)}>
                I cannot use any of these
              </Button>
              {cancelButton}
            </>
          )}
        </>
      )}
      <Failure error={end.error} />
    </>
  );
  return dialog ? (
    dialog(title, body, () => {
      if (!busy) end.mutate();
    })
  ) : (
    <Stage title={title} sub={<code>{location.host}</code>}>
      {body}
    </Stage>
  );
}
