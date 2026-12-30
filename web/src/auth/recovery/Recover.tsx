import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { Link, Navigate } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Button, Field, Form, Notice } from "@parcel/ui/core";
import { api, ApiError, client, useConfig, useOnline, useSingleMutation } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { Stage } from "../Stage";
import { waitMessage } from "../steps/Code";
import { signOut } from "../steps/account";
import { takeRecoveryLink } from "./link";
import s from "../Stage.module.css";

export default function Recover({ complete }: { complete: () => void }) {
  const [attempt, restart] = useState(0);
  useLayoutEffect(() => {
    const open = () => restart((number) => number + 1);
    window.addEventListener("parcel-recover", open);
    return () => window.removeEventListener("parcel-recover", open);
  }, []);
  return <RecoveryForm key={attempt} attempt={attempt} complete={complete} />;
}

function RecoveryForm({ complete, attempt }: { complete: () => void; attempt: number }) {
  const [token, setToken] = useState("");
  useLayoutEffect(() => {
    const link = takeRecoveryLink();
    if (link) setToken(link);
  }, []);
  const [slow, show] = useState(false);
  const [used, finish] = useState(false);
  const [uncertain, lost] = useState(false);
  const [short, warn] = useState(false);
  const form = useRef<HTMLFormElement>(null);
  const online = useOnline();
  const config = useConfig();
  const { go } = usePage();
  const check = useQuery({
    queryKey: ["recovery-link", attempt],
    enabled: false,
    gcTime: 0,
    queryFn: async ({ signal }) => {
      await api.POST("/auth/recovery-links/check", { body: { token }, signal });
      return true;
    },
  });
  const { refetch } = check;
  useEffect(() => {
    if (token) void refetch();
  }, [token, refetch]);
  const session = useQuery({
    queryKey: ["after-recovery", attempt],
    enabled: used,
    gcTime: 0,
    queryFn: async ({ signal }) => {
      try {
        return (await api.GET("/me", { signal })).data!.user.email;
      } catch (error) {
        if (!(error instanceof ApiError && error.problem.status === 401)) throw error;
        return null;
      }
    },
  });
  const logout = useSingleMutation({ mutationFn: signOut });
  const save = useSingleMutation({
    mutationFn: async () => {
      const password = String(new FormData(form.current!).get("new_password"));
      await api.POST("/auth/recovery-links/use", { body: { token, new_password: password } });
    },
    onSuccess: () => {
      client.removeQueries({ queryKey: ["/me"] });
      setToken("");
      finish(true);
      complete();
    },
    onError: (error) => {
      if (!(error instanceof ApiError)) lost(true);
    },
  });
  const checking = !!token && (check.isPending || check.isFetching || (!config.data && config.isFetching));
  useEffect(() => {
    if (!checking) return;
    const timer = setTimeout(() => show(true), 400);
    return () => clearTimeout(timer);
  }, [checking]);
  const pending = save.isPending || used;
  const problem = save.error ?? check.error;
  const issue = problem instanceof ApiError ? problem : undefined;
  const limit = issue?.problem.status === 429 && issue.retryAfter ? waitMessage(issue.retryAfter) : undefined;
  const stage = (title: string, children?: ReactNode, focusTitle = false) => (
    <Stage recovery title={title} focusTitle={focusTitle} sub={<code>{location.host}</code>}>
      {children}
    </Stage>
  );
  if (used && (session.data || session.error))
    return stage(
      "Sign in to Parcel",
      <>
        <Notice tone="success">Your new password is set.</Notice>
        {session.data ? (
          <>
            <p>
              This browser is signed in as <bdi>{session.data}</bdi>. Sign out to sign in to the other
              account.
            </p>
            <Failure error={logout.error} />
            <Button
              size="lg"
              variant="stage"
              isDisabled={!online}
              pending={logout.isPending}
              onPress={() => logout.mutate()}
            >
              Sign out
            </Button>
            <div className={s.alternate}>
              <Link to="/">Stay signed in</Link>
            </div>
          </>
        ) : (
          <Failure error={session.error} retry={session.refetch} />
        )}
      </>,
    );
  if (!token && !used)
    return stage(
      "Ask the operator",
      <>
        <p>
          Parcel sends no email, so it cannot send you a way back in. The operator of {location.host} can give
          you a recovery link, which lets you set a new password. Write to them.
        </p>
        <p>If you have a recovery link, open it again.</p>
        <div className={s.alternate}>
          <Link to="/login" viewTransition>
            Back to sign-in
          </Link>
        </div>
      </>,
    );
  if (checking) return stage(slow ? "Checking your link" : "");
  if (issue?.problem.code === "recovery_link_invalid")
    return stage(
      "This recovery link does not work",
      <>
        {uncertain && (
          <p>Your first try may have set the password. Sign in with it before you ask for a new link.</p>
        )}
        <p>
          It has expired, was replaced or revoked, or was already used. Ask the operator of {location.host}{" "}
          for a new one.
        </p>
        <p>If you copied the link by hand, check that it is complete.</p>
        <Button size="lg" variant={uncertain ? "stage" : "secondary"} onPress={() => go("/login", true)}>
          Go to sign-in
        </Button>
      </>,
      true,
    );
  if (check.error || !config.data)
    return stage(
      limit ? "Checking your link" : "Cannot reach the server",
      <>
        {limit && <p role="alert">{limit}</p>}
        <Button
          size="lg"
          isDisabled={!online}
          onPress={() => {
            if (check.error) void check.refetch();
            if (!config.data) void config.refetch();
          }}
        >
          Try again
        </Button>
      </>,
    );
  const minimum = config.data.password_min_length;
  const tooShort = (value: string) => Array.from(value).length < minimum;
  const error = short
    ? `This password is too short. Use at least ${minimum} characters.`
    : issue?.problem.status === 422
      ? "This password is too long. Use a shorter one."
      : limit;
  return stage(
    "Set a new password",
    <>
      <p id="consequences">
        This signs the account out everywhere and removes its authenticator app, passkeys and recovery codes.
      </p>
      <Form
        ref={form}
        aria-describedby="consequences"
        validationBehavior="aria"
        className={s.form}
        onSubmit={(event) => {
          event.preventDefault();
          if (pending) return;
          const input = event.currentTarget.elements.namedItem("new_password") as HTMLInputElement;
          if (tooShort(input.value)) {
            warn(true);
            input.focus();
          } else if (online) save.mutate();
        }}
      >
        <Field
          label="New password"
          name="new_password"
          type="password"
          autoComplete="new-password"
          autoFocus
          isRequired
          isReadOnly={pending}
          hint={`Use at least ${minimum} characters.`}
          onBlur={(e) => warn(tooShort(e.target.value))}
          onChange={() => {
            warn(false);
            if (save.error) save.reset();
          }}
          error={error}
        />
        {error && (
          <span className="sr" role="alert">
            {error}
          </span>
        )}
        <Button type="submit" variant="stage" size="lg" pending={pending} isDisabled={!online}>
          Set password
        </Button>
        {pending && (
          <span className="sr" role="status">
            Setting password
          </span>
        )}
        {save.error && !issue ? (
          <>
            <p role="alert">No answer from {location.host}. Your password may be set already.</p>
            <Link to="/login" viewTransition>
              Go to sign-in
            </Link>
          </>
        ) : (
          !error && <Failure error={save.error} />
        )}
      </Form>
      {session.data === null && <Navigate to="/login" replace viewTransition />}
    </>,
  );
}
