import { type ReactNode, useState, useRef } from "react";
import { useMutation } from "@tanstack/react-query";
import { Button, Field, Form } from "@parcel/ui/core";
import mark from "../../../packages/brand/logo/mark/primary.svg";
import reverse from "../../../packages/brand/logo/mark/reverse.svg";
import small from "../../../packages/brand/logo/small/primary.svg";
import smallDark from "../../../packages/brand/logo/small/reverse.svg";
import { contexts } from "@parcel/tokens/accent.json";
import { usePreferences } from "../account/preferences";
import {
  ApiError,
  api,
  client,
  projects,
  useSubmission,
  useConfig,
  useOnline,
  type Membership,
  type Schema,
} from "../api/client";
import { loginDestination } from "./destination";
import { Failure, Offline, Result } from "../api/Feedback";
import { orgPath, usePage, useTitle } from "../shell/location";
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
  exitAdmin,
}: {
  registration?: boolean;
  minimum?: number;
  setup?: boolean;
  resume?: (me: Schema["Me"]) => void | Promise<void>;
  email?: string;
  invitation?: string;
  exitAdmin?: () => void;
}) {
  const online = useOnline();
  const { go, search } = usePage();
  const formRef = useRef<HTMLFormElement>(null);
  const auth = useMutation({
    onError: () => {
      if (exitAdmin)
        requestAnimationFrame(() => {
          const input = formRef.current?.querySelector<HTMLInputElement>('[name="password"]');
          input?.focus();
          input?.select();
        });
    },
    mutationFn: async (form: FormData) => {
      const input = {
        email: exitAdmin && email ? email : String(form.get("email")),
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
        : await api.POST("/auth/login", { body: input });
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
  const issue = exitAdmin && auth.error instanceof ApiError ? auth.error : undefined;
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
      {exitAdmin ? (
        <div className="row wrap">
          <small>Account</small>
          <span>{email}</span>
          <input
            className="sr"
            name="email"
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
      {exitAdmin && auth.isPending && (
        <span className="sr" role="status">
          Signing in
        </span>
      )}
      {exitAdmin && auth.error && !issue ? (
        <p className="error">Not sent. Check your connection and try again.</p>
      ) : (
        !wrong && !retryAt && <Failure login error={auth.error} />
      )}
      <div className={resume && !invitation ? "actions" : s.submit}>
        {exitAdmin && (
          <Button isDisabled={auth.isPending} onPress={exitAdmin}>
            Exit admin
          </Button>
        )}
        <Button
          type="submit"
          size={exitAdmin ? "md" : "lg"}
          variant={resume && !invitation ? "primary" : "stage"}
          isDisabled={!online}
          pending={auth.isPending}
        >
          {invitation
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
export function Auth({ register }: { register: boolean }) {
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
            {register && mode === "invite_only" && (
              <p>Registration requires an invitation from an organization owner.</p>
            )}
            <LoginForm
              key={String(create)}
              registration={create}
              minimum={cfg.password_min_length}
              setup={create && mode === "setup"}
            />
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
export function ProjectForm({
  member,
  close,
  stage = false,
}: {
  member?: Membership;
  close: () => void;
  stage?: boolean;
}) {
  const online = useOnline();
  const { go } = usePage();
  const submit = useSubmission<Schema["CreateProjectRequest"]>();
  const organization = useSubmission<Schema["CreateOrganizationRequest"]>();
  const kind = member ? "project" : "organization";
  const [name, setName] = useState("");
  const [slug, setSlug] = useState<string>();
  const address =
    slug ??
    name
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "")
      .slice(0, 48);
  const create = useMutation({
    mutationFn: async () => {
      const body = { name: name.trim(), slug: address };
      if (!member) {
        const { data } = await api.POST("/orgs", organization(body));
        if (!data) return;
        await client.invalidateQueries({ queryKey: ["/me"] });
        close();
        await go("/welcome?step=project&org=" + orgPath(data));
        return;
      }
      const org = orgPath(member.organization);
      const path = projects(member.organization.id);
      const { data: project } = await api.POST("/orgs/{org}/projects", {
        params: { path: { org: member.organization.id } },
        ...submit({ ...body, description: "" }),
      });
      if (!project) return;
      await client.invalidateQueries({ queryKey: [path] });
      await go("/" + org + "/" + project.slug + "/storage", true);
      document.querySelector<HTMLButtonElement>("[data-create-bucket]")?.focus();
    },
  });
  return (
    <Form
      className={s.form}
      data-stage={stage || undefined}
      onSubmit={(e) => {
        e.preventDefault();
        create.mutate();
      }}
    >
      <Field
        value={name}
        onChange={setName}
        label={member ? "Project name" : "Organization name"}
        name="name"
        autoFocus
        maxLength={100}
        isRequired
      />
      <Field
        label={member ? "Project slug" : "Organization slug"}
        spellCheck="false"
        name="slug"
        value={address}
        onChange={setSlug}
        mono
        isRequired
        maxLength={48}
        minLength={2}
        pattern="[a-z0-9](?:[a-z0-9]|-)*[a-z0-9]"
        hint={"Use 2–48 lowercase letters, numbers or hyphens."}
      />
      <Failure error={create.error} permission={member ? "project:create" : undefined} />
      <div className={stage ? "stack" : "actions"}>
        {!stage && <Button onPress={close}>Cancel</Button>}
        <Button
          variant={stage ? "stage" : "primary"}
          size={stage ? "lg" : "md"}
          type="submit"
          isDisabled={!online}
          pending={create.isPending}
        >
          Create {kind}
        </Button>
        {stage && (
          <Button variant="quiet" onPress={close}>
            Back
          </Button>
        )}
      </div>
    </Form>
  );
}
export function Welcome({ member }: { member: Membership }) {
  const { search, update, go } = usePage();
  const step = search.get("step") === "project";

  return (
    <Stage
      welcome={!step}
      title={step ? "Create a project" : "Welcome to Parcel"}
      sub={step ? "A project groups buckets and their objects." : "Your personal organization is ready."}
    >
      {step ? (
        <ProjectForm member={member} stage close={() => update({ step: undefined })} />
      ) : (
        <>
          <Button
            size="lg"
            variant="stage"
            onPress={() => update({ step: "project", org: member.organization.slug }, false)}
          >
            Set up your first project
          </Button>
          <Button variant="quiet" onPress={() => go("/orgs")}>
            Choose organization
          </Button>
        </>
      )}
      <div className={s.steps}>
        <span className="sr">{step ? "Step 2 of 2" : "Step 1 of 2"}</span>
        <span data-current={!step} />
        <span data-current={step} />
      </div>
    </Stage>
  );
}
