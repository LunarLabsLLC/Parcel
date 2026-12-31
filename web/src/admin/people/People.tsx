import { useEffect, useRef, useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, date, Field, Form, Hint, Notice, Status, Time, visibleName } from "@parcel/ui";
import { ApiError, api, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { signIn, twoStepSignIn } from "../../auth/steps/Terms";
import { ProviderEmail } from "../../auth/providers/Providers";
import Invitations from "../../organization/invitations/Invitations";
import Administrator from "./Administrator";
import { ScopedPanel } from "../Scope";
import s from "./People.module.css";
import Limit from "./Limit";
import { useLookup } from "./lookup";
import Recovery, { disabledReason, type RecoveryResult } from "./Recovery";
import SignOut, { SignedOut } from "./SignOut";

export default function People({ own }: { own: string }) {
  return <Invitations>{(invite) => <Accounts own={own} invite={invite} />}</Invitations>;
}

function Accounts({ own, invite }: { own: string; invite: (email: string) => void }) {
  const online = useOnline();
  const [administrator, confirmAdmin] = useState(false);
  const [account, setAccount] = useState<Schema["Account"]>();
  const [limit, change] = useState(false);
  const [result, report] = useState<RecoveryResult | "saved" | "administrator" | number>();
  const [signingOut, setSigningOut] = useState(false);
  const [recovery, openRecovery] = useState<"create" | "revoke">();
  const [open, show] = useState(false);
  const [email, setEmail] = useState("");
  const [self, setSelf] = useState(false);
  const name = useRef<HTMLHeadingElement>(null);
  const { find, error } = useLookup(setAccount);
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
  useEffect(() => {
    const signedOut = typeof result === "number";
    if (!signedOut && result !== "created" && result !== "revoked" && result !== "missing") return;
    const frame = requestAnimationFrame(() =>
      document.getElementById(signedOut ? "end-sessions" : "make-link")?.focus(),
    );
    return () => cancelAnimationFrame(frame);
  }, [result]);
  const issue = reset.error instanceof ApiError ? reset.error.problem : undefined;
  const locked = issue?.code === "last_sign_in_method";
  const close = () => {
    show(false);
    reset.reset();
  };
  const expires = account?.recovery_link_expires_at;
  const minutes = expires ? Math.ceil((Date.parse(expires) - Date.now()) / 60000) : 0;
  const mine = account?.id === own || self;
  const cannotGrant = account?.disabled && !account.instance_admin;
  function begin(action: "create" | "revoke") {
    close();
    report(undefined);
    openRecovery(action);
  }
  return (
    <div className="content form">
      {typeof result === "number" && account && <SignedOut account={account} count={result} />}
      {result === "administrator" && account && (
        <Notice tone="success">
          <ProviderEmail email={account.email} />{" "}
          {account.instance_admin
            ? "is an instance administrator now."
            : "is no longer an instance administrator."}
        </Notice>
      )}
      {result === "created" && (
        <span className="sr" role="status">
          Recovery link created
        </span>
      )}
      {result === "revoked" && account && (
        <Notice tone="success">
          Revoked the recovery link for <ProviderEmail email={account.email} />. It no longer works.
        </Notice>
      )}
      {result === "missing" && (
        <Notice tone="caution">
          No link was revoked. It was used or replaced already, or it had expired. Find the account again to
          see how it stands.
        </Notice>
      )}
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
            {find.data === null && find.variables && (
              <div>
                <Button variant="link" isDisabled={!online} onPress={() => invite(email.trim())}>
                  <span className={s.invite}>
                    Invite <ProviderEmail email={find.variables} />
                  </span>
                </Button>
              </div>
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
            <dt>Recovery link</dt>
            <dd className={s.link}>
              {expires ? (
                <>
                  <Status tone="info" icon="refresh-circle">
                    Not used yet
                  </Status>
                  <span className={s.expiry}>
                    expires{" "}
                    <Hint
                      label={new Intl.RelativeTimeFormat("en").format(
                        minutes >= 60 ? Math.ceil(minutes / 60) : minutes,
                        minutes >= 60 ? "hour" : "minute",
                      )}
                    >
                      <time dateTime={expires}>{date(expires, true)}</time>
                    </Hint>
                  </span>
                  {!mine && (
                    <Button
                      variant="danger"
                      size="sm"
                      aria-label={"Revoke the recovery link for " + account.email}
                      isDisabled={!online}
                      onPress={() => begin("revoke")}
                    >
                      Revoke link
                    </Button>
                  )}
                </>
              ) : (
                "None"
              )}
            </dd>
            <dt>Instance administrator</dt>
            <dd>{account.instance_admin ? "Yes" : "No"}</dd>
            <dt>Organizations created</dt>
            <dd>
              {account.organizations_created} of {account.organization_limit}
              {account.organization_limit_override != null && (
                <small className={s.override}>Set for this account</small>
              )}
            </dd>
            <dt>Created</dt>
            <dd>
              <Time value={account.created_at} day />
            </dd>
          </dl>
          <div className={"row wrap " + s.actions}>
            {mine ? (
              <p>
                This is your account. Change your own password and {twoStepSignIn} in{" "}
                <Link to="/account/security">Sign-in and security</Link>, and sign out your other sessions in{" "}
                <Link to="/account/sessions">Sessions</Link>.
              </p>
            ) : (
              <div className={"row wrap " + s.actions}>
                <Button
                  id="end-sessions"
                  isDisabled={!online}
                  tip={online ? undefined : "Connection lost."}
                  onPress={() => {
                    close();
                    report(undefined);
                    setSigningOut(true);
                  }}
                >
                  Sign out everywhere
                </Button>
                <Button
                  isDisabled={!account.two_step || !online}
                  aria-describedby={account.two_step ? undefined : "off"}
                  onPress={() => {
                    report(undefined);
                    show(true);
                  }}
                >
                  <span>Reset {twoStepSignIn}</span>
                </Button>
                <Button
                  id="make-link"
                  isDisabled={account.disabled || !online}
                  aria-describedby={account.disabled ? "disabled-account" : undefined}
                  onPress={() => begin("create")}
                >
                  {expires ? "Replace recovery link" : "Create recovery link"}
                </Button>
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
            {!mine && (
              <Button
                isDisabled={!online || cannotGrant}
                aria-describedby={cannotGrant ? "disabled-account" : undefined}
                tip={online ? undefined : "Connection lost."}
                onPress={() => {
                  close();
                  report(undefined);
                  confirmAdmin(true);
                }}
              >
                {account.instance_admin ? "Remove instance administrator" : "Make instance administrator"}
              </Button>
            )}
          </div>
          {!mine && !account.two_step && <small id="off">This account does not use {twoStepSignIn}.</small>}
          {!mine && account.disabled && (
            <small id="disabled-account">
              {disabledReason}
              {cannotGrant && " It cannot become an instance administrator."}
            </small>
          )}
        </section>
      )}
      {administrator && account && (
        <Administrator
          account={account}
          close={() => confirmAdmin(false)}
          done={(next) => {
            setAccount(next);
            report(next ? "administrator" : "gone");
          }}
        />
      )}
      {signingOut && account && (
        <SignOut
          account={account}
          close={() => setSigningOut(false)}
          done={(status) => {
            setSigningOut(false);
            if (status === "self") setSelf(true);
            else {
              if (status === "gone") setAccount(undefined);
              report(status);
            }
          }}
        />
      )}
      {recovery && account && (
        <Recovery
          account={account}
          revoke={recovery === "revoke"}
          self={() => {
            setSelf(true);
            openRecovery(undefined);
          }}
          close={() => openRecovery(undefined)}
          reset={() => {
            openRecovery(undefined);
            show(true);
          }}
          update={(next, status) => {
            setAccount(next);
            if (!status) return;
            report(status);
            openRecovery(undefined);
          }}
        />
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
            {locked ? (
              <Button isDisabled={!online || account.disabled} onPress={() => begin("create")}>
                {expires ? "Replace recovery link" : "Create recovery link"}
              </Button>
            ) : (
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
