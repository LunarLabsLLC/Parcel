import { useEffect, useRef, useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Field, Form, Notice, Status, Time, visibleName } from "@parcel/ui";
import { ApiError, api, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { signIn, twoStepSignIn } from "../../auth/steps/Terms";
import { ProviderEmail } from "../../auth/providers/Providers";
import { ScopedPanel } from "../Scope";
import s from "./People.module.css";
import Limit from "./Limit";

export default function People({ own }: { own: string }) {
  const online = useOnline();
  const [account, setAccount] = useState<Schema["Account"]>();
  const [limit, change] = useState(false);
  const [result, report] = useState<"gone" | "saved">();
  const [open, show] = useState(false);
  const [email, setEmail] = useState("");
  const [self, setSelf] = useState(false);
  const name = useRef<HTMLHeadingElement>(null);
  const find = useSingleMutation({
    mutationFn: async (email: string): Promise<Schema["Account"] | null> =>
      (await api.GET("/admin/accounts", { params: { query: { email } } })).data!.data[0] ?? null,
    onSuccess: (value) => {
      if (value) setAccount(value);
    },
  });
  const reset = useSingleMutation({
    mutationFn: async (account_id: string) =>
      api.DELETE("/admin/accounts/{account_id}/two-step", { params: { path: { account_id } } }),
    onSuccess: () => {
      show(false);
      setAccount({ ...account!, two_step: false });
    },
    onError: (error) => {
      if (!(error instanceof ApiError)) return;
      if (error.problem.status === 404) setAccount(undefined);
      else if (error.problem.code === "self_reset") setSelf(true);
      else if (error.problem.code === "two_step_off") setAccount({ ...account!, two_step: false });
      else return;
      show(false);
    },
  });
  useEffect(() => {
    if (find.data) name.current?.focus();
  }, [find.data]);
  const issue = reset.error instanceof ApiError ? reset.error.problem : undefined;
  const locked = issue?.code === "last_sign_in_method";
  const error =
    find.data === null
      ? "No account has the address " + find.variables + "."
      : find.error && !(find.error instanceof ApiError && find.error.problem.status === 403)
        ? "The search did not finish. Try again."
        : undefined;
  const close = () => {
    show(false);
    reset.reset();
  };
  return (
    <div className="content form">
      {result === "saved" && account && (
        <Notice tone="success">
          {account.organization_limit_override === null ? (
            <>
              {account.email} follows the default of this instance again, which is{" "}
              {account.organization_limit}.
            </>
          ) : (
            <>
              The organization limit of {account.email} is now {account.organization_limit}.
            </>
          )}
        </Notice>
      )}
      {(result === "gone" || issue?.status === 404) && (
        <Notice tone="caution">This account no longer exists.</Notice>
      )}
      {reset.isSuccess && account && (
        <Notice tone="success">
          Reset {twoStepSignIn} for <ProviderEmail email={account.email} />. They are signed out everywhere
          and sign in with their password or provider alone.
        </Notice>
      )}
      <section className="stack">
        <h2>Find an account</h2>
        <Form
          className={s.search}
          onSubmit={(e) => {
            e.preventDefault();
            setAccount(undefined);
            report(undefined);
            setSelf(false);
            reset.reset();
            find.mutate(email.trim());
          }}
        >
          <div className="stack tight">
            <Field
              name="email"
              label="Email address"
              type="email"
              value={email}
              onChange={(v) => {
                setEmail(v);
                if (error) find.reset();
              }}
              aria-describedby={error ? "search-error" : undefined}
              isRequired
              maxLength={254}
              isReadOnly={find.isPending}
              autoComplete="off"
              spellCheck="false"
              hint="Enter the whole address. Each search is recorded."
            />
            {error && (
              <small className="error" id="search-error" role="alert">
                {error}
              </small>
            )}
          </div>
          <Button pending={find.isPending} isDisabled={!online} type="submit" variant="primary">
            Find account
          </Button>
        </Form>
        <span className="sr" role="status">
          {find.isPending ? "Finding account" : account ? "Account found" : ""}
        </span>
      </section>
      {account && (
        <section className="stack">
          <div className="stack tight">
            <h2 ref={name} tabIndex={-1}>
              {visibleName(account.name)}
            </h2>
            <p>
              <ProviderEmail email={account.email} />
            </p>
          </div>
          <dl className={s.facts}>
            <dt>Status</dt>
            <dd>{account.disabled ? <Status>Disabled</Status> : <Status tone="success">Active</Status>}</dd>
            <dt>Two-step sign-in</dt>
            <dd>{account.two_step ? <Status tone="success">On</Status> : <Status>Off</Status>}</dd>
            <dt>Instance administrator</dt>
            <dd>{account.instance_admin ? "Yes" : "No"}</dd>
            <dt>Organizations</dt>
            <dd>
              Created {account.organizations_created} of {account.organization_limit}
              {account.organization_limit_override != null && (
                <small className={s.override}> · Set for this account</small>
              )}
            </dd>
            <dt>Created</dt>
            <dd>
              <Time value={account.created_at} day />
            </dd>
          </dl>
          <div className="row wrap">
            {account.id === own || self ? (
              <p>
                This is your account. Change your own {twoStepSignIn} in{" "}
                <Link to="/account/security">Sign-in and security</Link>.
              </p>
            ) : (
              <div className="row wrap">
                <Button
                  isDisabled={!account.two_step || !online}
                  aria-describedby={account.two_step ? undefined : "off"}
                  onPress={() => show(true)}
                >
                  <span>Reset {twoStepSignIn}</span>
                </Button>
                {!account.two_step && <small id="off">This account does not use {twoStepSignIn}.</small>}
              </div>
            )}
            <Button
              isDisabled={!online}
              tip={online ? undefined : "Connection lost."}
              onPress={() => {
                reset.reset();
                report(undefined);
                change(true);
              }}
            >
              Change organization limit
            </Button>
          </div>
        </section>
      )}
      {limit && account && (
        <Limit
          account={account}
          close={() => change(false)}
          done={(newAccount) => {
            change(false);
            setAccount(newAccount);
            report(newAccount ? "saved" : "gone");
          }}
        />
      )}
      {open && account && (
        <ScopedPanel
          title={
            <>
              Reset {twoStepSignIn} for <ProviderEmail email={account.email} />?
            </>
          }
          close={close}
          locked={reset.isPending}
        >
          <p>
            This removes <bdi>{visibleName(account.name)}</bdi>’s authenticator app, every passkey and the
            recovery codes, and signs them out everywhere. They then sign in with their password or provider
            alone. Organizations that require {twoStepSignIn} keep them out until they set it up again.
          </p>
          <p>
            <strong>
              Make sure that <bdi>{visibleName(account.name)}</bdi> asked for this. After the reset, anyone
              who has their password, or their {signIn} at a provider, gets into the account.
            </strong>
          </p>
          <p>
            <bdi>{visibleName(account.name)}</bdi> sees a notice about this reset when they next sign in.
          </p>
          {locked ? (
            <Notice>
              {reset.error?.message}
              <p>Nothing was changed.</p>
            </Notice>
          ) : (
            <Failure error={reset.error} />
          )}
          <div className="actions">
            <Button isDisabled={reset.isPending} onPress={close}>
              Cancel
            </Button>
            {!locked && (
              <Button
                variant="confirm"
                isDisabled={!online}
                pending={reset.isPending}
                onPress={() => reset.mutate(account.id)}
              >
                <span>Reset {twoStepSignIn}</span>
              </Button>
            )}
          </div>
        </ScopedPanel>
      )}
    </div>
  );
}
