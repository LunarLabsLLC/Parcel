import { type ReactNode, useRef, useState } from "react";
import { Link } from "@tanstack/react-router";
import { useMutation } from "@tanstack/react-query";
import { Button, Field, Form, Notice, Status } from "@parcel/ui/core";
import mark from "../../../packages/brand/logo/mark/primary.svg?no-inline";
import reverse from "../../../packages/brand/logo/mark/reverse.svg?no-inline";
import small from "../../../packages/brand/logo/small/primary.svg?no-inline";
import smallDark from "../../../packages/brand/logo/small/reverse.svg?no-inline";
import { contexts } from "@parcel/tokens/accent.json";
import { usePreferences } from "../account/preferences";
import { ApiError, api, clearSignIn, client, useConfig, useOnline, type Schema } from "../api/client";
import { waitMessage, selectInput } from "./steps/Code";
import { rememberSignIn, signedIn } from "./steps/account";
import { SessionChoice, Stopped, useSigningIn, type Choice } from "./steps/Sessions";
import { signIn } from "./steps/Terms";
import { Providers } from "./providers/Providers";
import { Continue, useAttempt } from "./providers/attempt";
import { loginDestination } from "./destination";
import { Failure, Offline, Result, OperatorMessage } from "../api/Feedback";
import { usePage, useTitle } from "../shell/location";
import s from "./Stage.module.css";

export function Logo({ word = false, large = false }: { word?: boolean; large?: boolean }) {
  usePreferences();
  const dark = contexts[document.documentElement.dataset.theme as keyof typeof contexts]?.scheme === "dark";
  const image = {
    className: s.logo,
    decoding: "sync",
    width: word || large ? 96 : 48,
    style: { aspectRatio: word ? "424 / 96" : "1" },
  } as const;
  return (
    <>
      <img {...image} alt="Parcel" hidden={dark} src={word ? small : mark} />
      <img {...image} alt="Parcel" hidden={!dark} src={word ? smallDark : reverse} />
    </>
  );
}
function Folds() {
  return (
    <svg aria-hidden="true" viewBox="0 0 640 380" preserveAspectRatio="none">
      {[
        "M0 380 C142 88 416 284 640 0",
        "M0 296 C152 59 396 244 566 0",
        "M0 222 C145 42 365 181 478 0",
        "M0 154 C140 10 312 139 381 0",
      ].map((d, i) => (
        <path key={d} fill={`var(--pc-brand-fold-${i + 1})`} d={d + " H0Z"} />
      ))}
    </svg>
  );
}
function focusHeading(heading: HTMLHeadingElement | null) {
  heading?.focus();
}
export function StageHeading({ title, sub, focus }: { title: string; sub?: ReactNode; focus?: boolean }) {
  useTitle(title || (location.pathname === "/invite" ? "Invitation" : "Recovery link"));
  return (
    <div className={s.heading}>
      <h1 key={title} tabIndex={focus ? -1 : undefined} ref={focus ? focusHeading : undefined}>
        {title || <span className="sr">Checking your link</span>}
      </h1>
      {sub && <p>{sub}</p>}
    </div>
  );
}
export function Stage({
  title,
  sub,
  children,
  footer,
  welcome = false,
  recovery = false,
  login = false,
  plain = false,
}: {
  title?: string;
  sub?: ReactNode;
  children: ReactNode;
  footer?: ReactNode;
  welcome?: boolean;
  recovery?: boolean;
  login?: boolean;
  plain?: boolean;
}) {
  const online = useOnline();
  return (
    <main className={s.stage} data-welcome={welcome || undefined} data-recovery={recovery || undefined}>
      {!plain && (
        <div className={s.folds}>
          <Folds />
          <Folds />
        </div>
      )}
      <section
        className={s.column}
        data-plain={plain || undefined}
        data-login={login || recovery || undefined}
      >
        <Logo large={welcome} />
        {title !== undefined && <StageHeading title={title} sub={sub} />}
        {!recovery && <Offline />}
        {children}
        {recovery && !online && (
          <p className="error" role="status">
            Connection lost.
          </p>
        )}
        {footer}
      </section>
    </main>
  );
}

export function DisabledAccount({
  notice,
  email,
  dialog = false,
}: {
  notice?: string | null;
  email?: string;
  dialog?: boolean;
}) {
  const body = (
    <>
      <Status tone="danger">Disabled</Status>
      <p>
        The operator of {location.host} has disabled {email ? <bdi>{email}</bdi> : "this account"}. You cannot
        sign in.
      </p>
      <OperatorMessage notice={notice} contest />
      <Button
        size={dialog ? "md" : "lg"}
        variant={dialog ? "primary" : "secondary"}
        onPress={() => location.replace("/login")}
      >
        {dialog ? "Go to sign-in" : "Use another account"}
      </Button>
    </>
  );
  return dialog ? (
    body
  ) : (
    <Stage title="This account is disabled" sub={<code>{location.host}</code>}>
      {body}
    </Stage>
  );
}

export function LoginForm({
  registration,
  minimum,
  setup,
  resume,
  email,
  invitation,
  cancel,
  cancelLabel = "Cancel",
  connect,
  onError,
  nextStep,
  alternative,
  repeat,
  choice,
}: {
  registration?: boolean;
  minimum?: number;
  setup?: boolean;
  resume?: (me: Schema["Me"]) => void | Promise<void>;
  email?: string;
  invitation?: string;
  cancel?: () => void;
  cancelLabel?: string;
  connect?: boolean;
  onError?: (error: Error, email?: string) => void;
  nextStep?: (email: string) => void;
  alternative?: ReactNode;
  repeat?: boolean;
  choice?: Choice;
}) {
  const online = useOnline();
  const { go, search, path } = usePage();
  const busy = useSigningIn();
  const verify = !!cancel || repeat;
  const dialog = resume && !invitation && !connect && !repeat;
  const formRef = useRef<HTMLFormElement>(null);
  const attempt = useAttempt(false);
  const auth = useMutation({
    mutationKey: ["login"],
    onError: async (error, form) => {
      onError?.(error, String(form.get("email") ?? ""));
      if (error instanceof ApiError && error.problem.code === "second_step_required") {
        if (nextStep) nextStep(String(form.get("email")));
        else {
          if (!connect && !repeat)
            rememberSignIn(loginDestination(search.get("next"), location.origin) ?? "", choice?.[0]);
          if (!verify && !invitation) client.setQueryData(["sign-in-email"], form.get("email"));
          if (path === "/login/continue") await client.invalidateQueries({ queryKey: ["/auth/attempt"] });
          else {
            await Promise.all([Continue.preload?.(), attempt.refetch()]);
            if (formRef.current) await go("/login/continue", true);
          }
        }
        return;
      }
      if (verify) selectInput(formRef.current, "password");
    },
    mutationFn: async (form: FormData) => {
      const input = {
        email: verify && email ? email : String(form.get("email")),
        password: String(form.get("password")),
      };
      const { data: me } = registration
        ? await api.POST("/auth/register", {
            body: {
              ...input,
              name: String(form.get("name")),
              setup_token: setup ? String(form.get("setup_token")) : undefined,
              invitation_token: invitation,
            },
          })
        : await api.POST(connect ? "/auth/attempt/connect" : "/auth/login", {
            body: { ...input, end_other_sessions: choice?.[0] },
          });
      if (!me) return;
      if (resume) return resume(me);
      const next = loginDestination(search.get("next"), location.origin) ?? (registration ? "/welcome" : "/");
      await go(await signedIn(me, next, choice?.[0]), true);
    },
  });
  const issue = verify && auth.error instanceof ApiError ? auth.error : undefined;
  const wrong = issue?.problem.status === 401;
  const retryAt = issue?.problem.status === 429 && issue.retryAfter;
  if (issue?.problem.code === "account_disabled")
    return <DisabledAccount dialog notice={issue.problem.notice} email={email} />;
  return (
    <Form
      ref={formRef}
      className={s.form}
      onSubmit={(e) => {
        e.preventDefault();
        if (busy) return;
        const column = e.currentTarget.closest("section");
        if (column?.parentElement && !registration && !dialog) {
          const padding = parseFloat(getComputedStyle(column.parentElement).paddingBlockStart);
          document.documentElement.style.setProperty("--sign-in-offset", column.offsetTop - padding + "px");
        }
        auth.mutate(new FormData(e.currentTarget));
      }}
    >
      {registration && (
        <Field label="Name" name="name" autoComplete="name" autoFocus isRequired maxLength={100} />
      )}
      {verify ? (
        <div className={repeat ? "sr" : "row wrap"}>
          <small>Account</small>
          <span>{email}</span>
          <input
            className="sr"
            name="email"
            aria-label="Account email"
            type="email"
            autoComplete="username"
            readOnly
            tabIndex={-1}
            value={email}
          />
        </div>
      ) : (
        <Field
          label="Email"
          name="email"
          type="email"
          autoFocus={!registration && !email}
          defaultValue={email}
          fixed={!!invitation}
          autoComplete="username"
          spellCheck="false"
          maxLength={254}
          isRequired
        />
      )}
      <Field
        isReadOnly={auth.isPending}
        error={wrong ? "The password is wrong." : retryAt ? waitMessage(retryAt) : undefined}
        onChange={() => {
          if (wrong || retryAt) auth.reset();
        }}
        label="Password"
        labelAction={
          !registration &&
          !invitation &&
          !connect &&
          !verify &&
          !resume && (
            <Link to="/recover" viewTransition>
              Forgot?
            </Link>
          )
        }
        name="password"
        autoFocus={!!email && !registration}
        type="password"
        autoComplete={registration ? "new-password" : "current-password"}
        minLength={registration ? minimum : undefined}
        maxLength={256}
        isRequired
        hint={registration ? `Use at least ${minimum} characters.` : undefined}
      />
      {choice && <SessionChoice choice={choice} />}
      {alternative}
      {setup && (
        <Field
          label="Setup token"
          type="password"
          name="setup_token"
          autoComplete="off"
          hint="Use the token from the server configuration or startup log."
          isRequired
        />
      )}
      {verify && auth.isPending && (
        <span className="sr" role="status">
          Signing in
        </span>
      )}
      {verify && auth.error && !issue ? (
        <p className="error">Not sent. Check your connection and try again.</p>
      ) : (
        !wrong && !retryAt && <Failure login error={auth.error} />
      )}
      <div className={dialog ? "actions" : s.submit}>
        {cancel && (
          <Button isDisabled={auth.isPending} onPress={cancel}>
            {cancelLabel}
          </Button>
        )}
        <Button
          type="submit"
          size={cancel ? "md" : "lg"}
          variant={dialog ? "primary" : "stage"}
          isDisabled={!online || (busy && !auth.isPending)}
          pending={auth.isPending}
        >
          {connect
            ? "Sign in and connect"
            : invitation
              ? registration
                ? "Create account and join"
                : "Sign in and join"
              : registration
                ? "Create account"
                : "Sign in"}
        </Button>
      </div>
    </Form>
  );
}
export function Auth({
  register,
  notice,
  recovery,
  recovered,
  stopped,
}: {
  register: boolean;
  notice?: ReactNode;
  recovery?: ReactNode;
  recovered?: boolean;
  stopped?: { checked: boolean; email?: string };
}) {
  const config = useConfig();
  const { go, search } = usePage();
  const mode = config.data?.registration;
  const create = register && mode !== "invite_only";
  const [disabled, setDisabled] = useState<{ notice?: string | null; email?: string }>();
  const choice = useState(stopped?.checked ?? false);
  const [restart, setRestart] = useState(stopped);
  const [attempt, retry] = useState(0);
  if (create || recovery) {
    if (choice[0]) choice[1](false);
    if (restart) setRestart(undefined);
  }
  function onError(error: Error, email?: string) {
    if (error instanceof ApiError && error.problem.code === "sign_in_stopped") {
      clearSignIn();
      setRestart({ checked: choice[0], email: email ?? restart?.email });
      retry((n) => n + 1);
    }
    if (error instanceof ApiError && error.problem.code === "account_disabled")
      setDisabled({ notice: error.problem.notice, email });
  }
  if (recovery) return <Stage recovery>{recovery}</Stage>;
  if (disabled) return <DisabledAccount {...disabled} />;
  return (
    <Stage
      title={create ? (mode === "setup" ? "Set up Parcel" : "Create your account") : "Sign in to Parcel"}
      recovery={recovered}
      login={!create}
      sub={<code>{location.host}</code>}
    >
      <Result query={config}>
        {(cfg) => (
          <>
            {restart && !create ? <Stopped checked={restart.checked} /> : notice}
            {recovered && (
              <Notice tone="success">
                Your new password is set. Sign in with it. <span className="term">Two-step</span> {signIn} is
                off for this account now.
              </Notice>
            )}
            {mode === "invite_only" && <p>New accounts need an invitation on this instance.</p>}
            <LoginForm
              key={String(create) + attempt}
              email={create ? undefined : restart?.email}
              choice={create ? undefined : choice}
              onError={onError}
              registration={create}
              minimum={cfg.password_min_length}
              setup={create && mode === "setup"}
            />
            {mode !== "setup" && (
              <Providers
                key={attempt}
                endOthers={create ? undefined : choice[0]}
                providers={cfg.oidc_providers}
                onError={onError}
                passkey={
                  !create && cfg.passkeys
                    ? async (me) => {
                        await go(
                          await signedIn(
                            me,
                            loginDestination(search.get("next"), location.origin) ?? "/",
                            choice[0],
                          ),
                          true,
                        );
                      }
                    : undefined
                }
              />
            )}
            {mode !== "invite_only" && !(create && mode === "setup") && (
              <div className={s.alternate}>
                {create
                  ? "Already have an account?"
                  : mode === "setup"
                    ? "First time here?"
                    : "New to Parcel?"}{" "}
                <Button variant="link" onPress={() => go(create ? "/login" : "/register")}>
                  {create ? "Sign in" : mode === "setup" ? "Set up Parcel" : "Create account"}
                </Button>
              </div>
            )}
          </>
        )}
      </Result>
    </Stage>
  );
}
