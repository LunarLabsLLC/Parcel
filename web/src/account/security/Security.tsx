import { Fragment, useEffect, useState } from "react";
import { Button, Field, Form, Notice, Panel, Status, Time } from "@parcel/ui";
import {
  ApiError,
  api,
  client,
  refresh,
  useConfig,
  useOnline,
  useSingleMutation,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { skipToken, useQuery } from "@tanstack/react-query";
import { endedOthers, twoStep } from "../../auth/steps/account";
import Recent from "../../auth/steps/Recent";
import { Events, Removed, type Removal } from "./Events";
import { Methods } from "./Methods";
import { refusal, useAttempt, useProviders } from "../../auth/providers/attempt";
import { ProviderEmail } from "../../auth/providers/Providers";
import s from "../../auth/providers/Methods.module.css";

type Provider = Schema["MyProvider"];
type Action = "password" | Provider;

export default function Security({ user }: { user: Schema["User"] }) {
  const online = useOnline();
  const list = useProviders();
  const connected = list.data?.data.filter((provider) => provider.connection) ?? [];
  const enabled = connected.filter((provider) => provider.enabled).map((provider) => provider.name);
  const off = connected.filter((provider) => !provider.enabled).map((provider) => provider.name);
  const config = useConfig();
  const attempt = useAttempt();
  const methods = useQuery(twoStep);
  const endedFor = useQuery<string>({ queryKey: endedOthers, queryFn: skipToken });
  useEffect(() => () => client.removeQueries({ queryKey: endedOthers }), []);
  const [renew, setRenew] = useState(false);
  const [dialog, setDialog] = useState<Action>();
  const [message, setMessage] = useState<string | Removal>();
  const changed = user.password_changed_at;
  const needsCurrent = !!changed && !user.password_from_recovery_link;
  const label = changed ? "Change password" : "Add password";
  const save = useSingleMutation({
    mutationFn: async (action: Provider | FormData) => {
      if (action instanceof FormData) {
        await api.POST("/me/password", {
          body: {
            current_password: needsCurrent ? String(action.get("current_password")) : undefined,
            new_password: String(action.get("new_password")),
          },
        });
        setMessage(changed ? "Password changed." : "Password added.");
      } else {
        const params = { path: { provider_id: action.id } };
        if (!action.connection) {
          const { data } = await api.POST("/me/providers/{provider_id}/connect", { params });
          location.assign(data!.authorization_url);
          return action.id;
        }
        await api.DELETE("/me/providers/{provider_id}", { params });
        setMessage(`Disconnected ${action.name}.`);
      }
      setDialog(undefined);
      await refresh("/me");
    },
  });
  const refused = save.error instanceof ApiError ? save.error.problem : undefined;
  const recent = refused?.code === "recent_sign_in_required";
  function open(action?: Action) {
    save.reset();
    setDialog(action);
    setMessage("");
  }
  const busy = save.isPending || !!save.data;
  return (
    <div className="scroll">
      <div className="content form">
        {message !== undefined ? (
          message && (
            <Notice tone="success">
              {typeof message === "string" ? message : <Removed result={message} password={!!changed} />}
            </Notice>
          )
        ) : (
          <Result inline query={attempt}>
            {(result) =>
              result.step === "connected" ? (
                <Notice tone="success">Connected {result.provider?.name}.</Notice>
              ) : (
                result.step === "refused" && <Notice tone="info">{refusal(result, true)}</Notice>
              )
            }
          </Result>
        )}
        {methods.data && !config.isPending && !list.isPending && (
          <Events
            state={methods.data}
            user={user}
            providers={enabled}
            passkeys={!!config.data?.passkeys || methods.data.passkeys.length > 0}
            showProviders={!!list.data?.data.length}
            endedOthers={endedFor.data === user.id}
            renew={() => setRenew(true)}
            disabled={busy || !online}
          />
        )}
        <section className="row between wrap">
          <div className="stack tight">
            <h2>Password</h2>
            <p className="small muted">
              {changed ? (
                <>
                  Changed <Time value={changed} day />
                </>
              ) : (
                "No password set"
              )}
            </p>
          </div>
          <Button isDisabled={!online || busy} onPress={() => open("password")}>
            {label}
          </Button>
        </section>
        <Result inline query={methods} layout="methods">
          {(state) => (
            <Methods
              state={state}
              user={user}
              providers={enabled}
              message={setMessage}
              renew={renew}
              closed={() => setRenew(false)}
            />
          )}
        </Result>
        <Result inline query={list} layout="table">
          {({ data }) =>
            data.length > 0 && (
              <section className={"stack " + s.group}>
                <h2>Sign-in providers</h2>
                {!dialog && <Failure error={save.error} />}
                <table className={s.methods} aria-label="Sign-in providers">
                  <thead>
                    <tr>
                      <th>Provider</th>
                      <th>Signed in there as</th>
                      <th>Connected</th>
                      <th>Last used</th>
                      <th>
                        <span className="sr">Actions</span>
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {data.map((item) => {
                      const c = item.connection;
                      if (!c && !item.enabled) return null;
                      const only = c && !item.can_disconnect;
                      const active = save.variables === item && busy;
                      return (
                        <Fragment key={item.id}>
                          <tr>
                            <th scope="row">
                              {item.name}
                              {!item.enabled && (
                                <small>
                                  <Status>Off</Status>
                                </small>
                              )}
                            </th>
                            <td>{c ? <ProviderEmail email={c.email} /> : "Not connected"}</td>
                            <td>
                              {c && (
                                <>
                                  <span className="phone">Connected </span>
                                  <Time value={c.connected_at} day />
                                </>
                              )}
                            </td>
                            <td className={s.lastUsed}>
                              {c &&
                                (c.last_used_at ? (
                                  <>
                                    <span className="phone">Last used </span>
                                    <Time value={c.last_used_at} inline />
                                  </>
                                ) : (
                                  "Never used"
                                ))}
                            </td>
                            <td>
                              <Button
                                size="sm"
                                aria-describedby={only ? item.id : undefined}
                                isDisabled={!online || !!only || busy}
                                pending={active && !c}
                                onPress={() => {
                                  open(c ? item : undefined);
                                  if (!c) save.mutate(item);
                                }}
                              >
                                {c ? "Disconnect" : "Connect"}
                              </Button>
                            </td>
                          </tr>
                          {only && (
                            <tr className={s.reason}>
                              <td colSpan={5}>
                                <small id={item.id}>
                                  {item.enabled
                                    ? "This is your only way to sign in. Add a password first."
                                    : `${item.name} is turned off, so this account has no way to sign in. Add a password.`}
                                </small>
                              </td>
                            </tr>
                          )}
                        </Fragment>
                      );
                    })}
                  </tbody>
                </table>
              </section>
            )
          }
        </Result>
      </div>
      {dialog && (
        <Panel
          compact
          title={dialog === "password" ? label : `Disconnect “${dialog.name}”?`}
          locked={busy}
          close={() => open()}
        >
          <Form
            className="stack"
            onSubmit={(e) => {
              e.preventDefault();
              save.mutate(dialog === "password" ? new FormData(e.currentTarget) : dialog);
            }}
          >
            {dialog === "password" ? (
              <Result query={config} inline layout="form">
                {({ password_min_length }) => (
                  <>
                    <PasswordFields current={needsCurrent} minimum={password_min_length} />
                    <p className="small muted">
                      This signs you out of every other session.
                      {enabled.length
                        ? ` ${new Intl.ListFormat("en").format(enabled)} ${enabled.length === 1 ? "stays connected and still signs" : "stay connected and still sign"} in to this account.`
                        : null}
                      {off.length
                        ? ` ${new Intl.ListFormat("en").format(off)} ${off.length === 1 ? "stays" : "stay"} connected and can sign in again if turned on.`
                        : null}
                    </p>
                  </>
                )}
              </Result>
            ) : (
              <p>
                You can no longer sign in to this account with {dialog.name}. The account and its
                organizations stay.
              </p>
            )}
            <Failure error={save.error} />
            <div className="actions">
              <Button isDisabled={busy} onPress={() => open()}>
                Cancel
              </Button>
              <Button
                type="submit"
                variant={dialog === "password" ? "primary" : "confirm"}
                pending={busy}
                isDisabled={!online || (dialog === "password" && !config.data)}
              >
                {dialog === "password" ? label : "Disconnect"}
              </Button>
            </div>
          </Form>
        </Panel>
      )}
      {recent && (
        <Recent
          minutes={refused.sign_in_max_age_minutes}
          user={user}
          exit={() => save.reset()}
          done={() => {
            save.reset();
            void refresh("/me/providers");
          }}
        />
      )}
    </div>
  );
}

function PasswordFields({ current, minimum }: { current: boolean; minimum: number }) {
  return (
    <>
      {current && (
        <Field
          label="Current password"
          name="current_password"
          type="password"
          autoFocus
          autoComplete="current-password"
          isRequired
        />
      )}
      <Field
        label="New password"
        name="new_password"
        type="password"
        autoComplete="new-password"
        autoFocus={!current}
        minLength={minimum}
        maxLength={256}
        hint={`Use at least ${minimum} characters.`}
        isRequired
      />
    </>
  );
}
