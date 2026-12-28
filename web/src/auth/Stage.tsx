import { type ReactNode, useRef } from "react";
import { useMutation } from "@tanstack/react-query";
import { Button, Field, Form } from "@parcel/ui/core";
import mark from "../../../packages/brand/logo/mark/primary.svg";
import reverse from "../../../packages/brand/logo/mark/reverse.svg";
import small from "../../../packages/brand/logo/small/primary.svg?no-inline";
import smallDark from "../../../packages/brand/logo/small/reverse.svg?no-inline";
import { contexts } from "@parcel/tokens/accent.json";
import { usePreferences } from "../account/preferences";
import { ApiError, api, client, useConfig, useOnline, type Schema } from "../api/client";
import { Providers } from "./providers/Providers";
import { loginDestination } from "./destination";
import { Failure, Offline, Result } from "../api/Feedback";
import { usePage, useTitle } from "../shell/location";
import s from "./Stage.module.css";

export function Logo({ word = false, large = false }: { word?: boolean; large?: boolean }) {
  usePreferences();
  const dark = contexts[document.documentElement.dataset.theme as keyof typeof contexts]?.scheme === "dark";
  return (
    <img
      className={s.logo}
      alt="Parcel"
      width={word || large ? 96 : 48}
      src={word ? (dark ? smallDark : small) : dark ? reverse : mark}
    />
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
export function Stage({
  title,
  sub,
  children,
  welcome = false,
  plain = false,
}: {
  title: string;
  sub?: ReactNode;
  children: ReactNode;
  welcome?: boolean;
  plain?: boolean;
}) {
  useTitle(title);
  return (
    <main className={s.stage} data-welcome={welcome || undefined}>
      {!plain && (
        <div className={s.folds}>
          <Folds />
          <Folds />
        </div>
      )}
      <section className={s.column} data-plain={plain || undefined}>
        <Logo large={welcome} />
        <div className={s.heading}>
          <h1>{title}</h1>
          {sub && <p>{sub}</p>}
        </div>
        <Offline />
        {children}
      </section>
    </main>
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
  repeat,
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
  onError?: (error: Error) => void;
  repeat?: boolean;
}) {
  const online = useOnline();
  const { go, search } = usePage();
  const verify = !!cancel || repeat;
  const dialog = resume && !invitation && !connect && !repeat;
  const formRef = useRef<HTMLFormElement>(null);
  const auth = useMutation({
    onError: (error) => {
      onError?.(error);
      if (verify)
        requestAnimationFrame(() => {
          const input = formRef.current?.querySelector<HTMLInputElement>('[name="password"]');
          input?.focus();
          input?.select();
        });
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
        : await api.POST(connect ? "/auth/attempt/connect" : "/auth/login", { body: input });
      if (!me) return;
      if (resume) return resume(me);
      client.clear();
      client.setQueryData(["/me"], me);
      const next = loginDestination(search.get("next"), location.origin);
      if (next) {
        await go(next, true);
        return;
      }
      await go(registration ? "/welcome" : "/", true);
    },
  });
  const issue = verify && auth.error instanceof ApiError ? auth.error : undefined;
  const wrong = issue?.problem.status === 401;
  const retryAt = issue?.problem.status === 429 && issue.retryAfter;
  if (issue?.problem.code === "account_disabled")
    return (
      <>
        <Failure login error={issue} />
        <div className="actions">
          <Button variant="primary" onPress={() => location.replace("/login")}>
            Go to sign-in
          </Button>
        </div>
      </>
    );
  return (
    <Form
      ref={formRef}
      className={s.form}
      onSubmit={(e) => {
        e.preventDefault();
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
          isReadOnly={!!invitation}
          autoComplete="username"
          spellCheck="false"
          maxLength={254}
          isRequired
        />
      )}
      <Field
        isReadOnly={auth.isPending}
        error={
          wrong
            ? "The password is wrong."
            : retryAt
              ? "Too many attempts. Try again at " +
                new Date(retryAt).toLocaleTimeString([], {
                  hour: "2-digit",
                  minute: "2-digit",
                  hourCycle: "h23",
                }) +
                "."
              : undefined
        }
        onChange={() => {
          if (wrong || retryAt) auth.reset();
        }}
        label="Password"
        name="password"
        autoFocus={!!email && !registration}
        type="password"
        autoComplete={registration ? "new-password" : "current-password"}
        minLength={registration ? minimum : undefined}
        maxLength={256}
        isRequired
        hint={registration ? `Use at least ${minimum} characters.` : undefined}
      />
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
          isDisabled={!online}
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
export function Auth({ register, notice }: { register: boolean; notice?: ReactNode }) {
  const config = useConfig();
  const { go } = usePage();
  const mode = config.data?.registration;
  const create = register && mode !== "invite_only";
  return (
    <Stage
      title={create ? (mode === "setup" ? "Set up Parcel" : "Create your account") : "Sign in to Parcel"}
      sub={<code>{location.host}</code>}
    >
      <Result query={config}>
        {(cfg) => (
          <>
            {notice}
            {register && mode === "invite_only" && (
              <p>Registration requires an invitation from an organization owner.</p>
            )}
            <LoginForm
              key={String(create)}
              registration={create}
              minimum={cfg.password_min_length}
              setup={create && mode === "setup"}
            />
            {mode !== "setup" && <Providers providers={cfg.oidc_providers} />}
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
