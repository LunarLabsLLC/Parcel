import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Actions, Button, Field, Form, Status, Time } from "@parcel/ui";
import { api, refresh, useGet, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { usePage } from "../../shell/location";
import { authentication } from "../access";
import { ScopedPanel } from "../Scope";
import { Registration } from "../organizations/Registration";
import { ProviderForm } from "./ProviderForm";
import s from "../../auth/providers/Methods.module.css";

const providers = authentication + "/providers/";
type Provider = Schema["IdentityProvider"];
type Choice = { provider: Provider; action: "Turn off" | "Remove" | "Turn on" };

export default function Authentication({ id }: { id?: string }) {
  const edit = !!id && id !== "new";
  const list = useGet(authentication, (signal) => api.GET("/admin/authentication", { signal }), !edit);
  const provider = useGet(
    providers + id,
    (signal) =>
      api.GET("/admin/authentication/providers/{provider_id}", {
        params: { path: { provider_id: id! } },
        signal,
      }),
    edit,
  );
  if (edit)
    return (
      <Result query={provider} layout="form">
        {(saved) => <ProviderForm initial={saved} />}
      </Result>
    );
  return (
    <Result query={list} layout={id ? "form" : "table"}>
      {(data) => (id ? <ProviderForm initial={data.new_provider} /> : <Methods data={data} />)}
    </Result>
  );
}

function Methods({ data }: { data: Schema["Authentication"] }) {
  const { go } = usePage();
  const online = useOnline();
  const [confirm, setConfirm] = useState<Choice>();
  const [typed, setTyped] = useState("");
  const change = useSingleMutation({
    mutationFn: async ({ provider, action }: Choice) => {
      const params = { path: { provider_id: provider.id } };
      if (action === "Remove") await api.DELETE("/admin/authentication/providers/{provider_id}", { params });
      else
        await api.PATCH("/admin/authentication/providers/{provider_id}", {
          params,
          body: { enabled: action === "Turn on" },
        });
      await refresh(authentication, "/auth/config", "/me/providers");
      setConfirm(undefined);
    },
  });
  const choose = (choice?: Choice) => {
    change.reset();
    setTyped("");
    setConfirm(choice);
  };
  const p = confirm?.provider;
  const verify = confirm?.action === "Remove" && !!p?.accounts_without_another_way;
  const busy = change.isPending;
  const disabled = !online || busy;
  return (
    <div className="content">
      <Header>
        <Button variant="primary" icon="add" isDisabled={disabled} onPress={() => go(providers + "new")}>
          Add provider
        </Button>
      </Header>
      <Registration data={data.registration} />
      <section className="stack">
        <h2>Sign-in methods</h2>
        {!confirm && <Failure error={change.error} />}
        <table className={s.methods + " " + s.admin} aria-label="Sign-in methods">
          <thead>
            <tr>
              <th>Method</th>
              <th>Kind</th>
              <th>Status</th>
              <th className={s.number}>Accounts</th>
              <th>Last sign-in</th>
              <th>
                <span className="sr">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {[null, ...data.providers].map((item) => {
              const enabled = item?.enabled ?? true;
              const count = item?.accounts ?? data.password.accounts;
              return (
                <tr key={item?.id ?? "password"}>
                  <th scope="row">{item ? <Link to={providers + item.id}>{item.name}</Link> : "Password"}</th>
                  <td>{item ? "Provider" : "Built in"}</td>
                  <td>
                    <Status tone={enabled ? "success" : "neutral"}>{enabled ? "On" : "Off"}</Status>
                  </td>
                  <td className={s.number}>
                    {count.toLocaleString()}
                    <span className="phone">{count === 1 ? " account" : " accounts"}</span>
                  </td>
                  <td>
                    {item &&
                      (item.last_sign_in_at ? (
                        <>
                          <span className="phone">Last sign-in </span>
                          <Time value={item.last_sign_in_at} inline />
                        </>
                      ) : (
                        "No sign-ins"
                      ))}
                  </td>
                  <td>
                    {item && (
                      <Actions
                        label={"Actions for " + item.name}
                        items={[
                          { label: "Edit", icon: "edit-2", run: () => go(providers + item.id) },
                          enabled
                            ? {
                                label: "Turn off",
                                icon: "minus-circle",
                                disabled,
                                run: () => choose({ provider: item, action: "Turn off" }),
                              }
                            : {
                                label: "Turn on",
                                icon: "tick-circle",
                                disabled,
                                run: () => change.mutate({ provider: item, action: "Turn on" }),
                              },
                          {
                            label: "Remove",
                            icon: "trash",
                            disabled,
                            danger: true,
                            run: () => choose({ provider: item, action: "Remove" }),
                          },
                        ]}
                      >
                        <Button
                          variant="quiet"
                          size="sm"
                          icon="3-dots-more"
                          tip={"Actions for " + item.name}
                          pending={busy && change.variables.provider.id === item.id}
                        />
                      </Actions>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {!data.providers.length && <p className="muted small">No sign-in provider is set up.</p>}
      </section>
      {confirm && p && (
        <ScopedPanel title={`${confirm.action} “${p.name}”?`} close={() => choose()} locked={busy}>
          <Form
            className="stack"
            onSubmit={(event) => {
              event.preventDefault();
              if (!verify || typed === p.name) change.mutate(confirm);
            }}
          >
            <p>
              {p.accounts.toLocaleString()} {p.accounts === 1 ? "account is" : "accounts are"} connected to{" "}
              {p.name}.{" "}
              {p.accounts_without_another_way > 0 ? (
                <strong>
                  {p.accounts_without_another_way.toLocaleString()}{" "}
                  {p.accounts_without_another_way === 1 ? "person has" : "people have"} no other way to sign
                  in and will be locked out until they get one.
                </strong>
              ) : (
                p.accounts > 0 && "Everyone has another way to sign in."
              )}
            </p>
            <p>
              Sessions started with {p.name} will end, except your current session.
              {confirm.action === "Remove" && " This also removes every connection to the provider."}
            </p>
            {verify && (
              <Field
                label={`Type “${p.name}” to confirm`}
                value={typed}
                onChange={setTyped}
                autoComplete="off"
                autoFocus
                isRequired
              />
            )}
            <Failure error={change.error} />
            <div className="actions">
              <Button isDisabled={busy} onPress={() => choose()}>
                Cancel
              </Button>
              <Button
                type="submit"
                variant="confirm"
                pending={busy}
                isDisabled={!online || (verify && typed !== p.name)}
              >
                {confirm.action}
              </Button>
            </div>
          </Form>
        </ScopedPanel>
      )}
    </div>
  );
}
