import { signIn } from "../../auth/steps/Terms";
import { useState } from "react";
import { Button, Choose, Copy, Field, Form, Status } from "@parcel/ui";
import { api, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { authentication } from "../access";

const kinds = { oidc: "OpenID Connect", google: "Google" };
const steps = {
  read_discovery: "Read discovery document",
  read_keys: "Read signing keys",
  check_client: "Check client credentials",
};
const outcomes = {
  passed: ["success", "Passed"],
  failed: ["danger", "Failed"],
  not_run: ["neutral", "Not run"],
} as const;

export function ProviderForm({
  initial,
}: {
  initial: Schema["Authentication"]["new_provider"] | Schema["IdentityProvider"];
}) {
  const { go } = usePage();
  const online = useOnline();
  const [provider] = useState(initial);
  const { id, redirect_url } = provider;
  const saved = "client_id" in provider ? provider : undefined;
  const [kind, setKind] = useState<Schema["IdentityProviderKind"]>(saved?.kind ?? "oidc");
  const [name, setName] = useState(saved?.name ?? "");
  const [clientId, setClientId] = useState(saved?.client_id ?? "");
  const [replacing, setReplacing] = useState(false);
  const needsSecret = saved && clientId !== saved.client_id && !replacing;
  const submit = useSingleMutation({
    mutationFn: async ({ form, test }: { form: HTMLFormElement; test: boolean }) => {
      const fields = new FormData(form);
      const connection = {
        kind,
        issuer: kind === "oidc" ? (saved?.issuer ?? String(fields.get("issuer"))) : undefined,
        client_id: clientId,
        client_secret: String(fields.get("client_secret")),
      };
      const params = { path: { provider_id: id } };
      if (test) {
        if (saved && !replacing)
          return (await api.POST("/admin/authentication/providers/{provider_id}/test", { params })).data;
        return (await api.POST("/admin/authentication/providers/test", { body: connection })).data;
      }
      if (saved) {
        await api.PATCH("/admin/authentication/providers/{provider_id}", {
          params,
          body: { name, client_id: clientId, client_secret: connection.client_secret || undefined },
        });
      } else {
        await api.POST("/admin/authentication/providers", { body: { id, name, ...connection } });
      }
      await refresh(authentication, "/me/providers", "/auth/config");
      await go(authentication, true);
    },
  });
  const busy = submit.isPending;
  return (
    <div
      className="content form"
      onInput={() => {
        if (!busy) submit.reset();
      }}
    >
      <Form
        className="stack"
        onSubmit={(event) => {
          event.preventDefault();
          const test = (event.nativeEvent as SubmitEvent).submitter?.getAttribute("name") === "test";
          if (!test || !needsSecret) submit.mutate({ form: event.currentTarget, test });
        }}
      >
        <Field
          label="Name"
          name="name"
          value={name}
          onChange={setName}
          autoFocus
          isRequired
          maxLength={100}
          isReadOnly={busy}
          hint={name ? `The button reads “Continue with ${name}”.` : "Shown on the sign-in button."}
        />
        {saved ? (
          <Field label="Kind" value={kinds[kind]} fixed hint="The kind cannot change after saving." />
        ) : (
          <Choose
            label="Kind"
            value={kind}
            disabled={busy}
            options={Object.entries(kinds).map(([id, label]) => ({ id, label }))}
            onChange={(value) => {
              setKind(value === "google" ? "google" : "oidc");
              submit.reset();
            }}
          />
        )}
        <Field
          key={kind}
          label="Issuer"
          name="issuer"
          type="url"
          mono
          isRequired
          maxLength={300}
          spellCheck="false"
          defaultValue={saved?.issuer ?? (kind === "google" ? "https://accounts.google.com" : "")}
          fixed={!!saved || kind === "google"}
          isReadOnly={busy}
          hint={
            saved
              ? "The issuer cannot change after saving."
              : kind === "google"
                ? "Google’s address is fixed."
                : "Use the provider’s HTTPS address."
          }
        />
        <Field
          label="Client ID"
          name="client_id"
          value={clientId}
          onChange={setClientId}
          mono
          spellCheck="false"
          maxLength={255}
          isRequired
          isReadOnly={busy}
          autoComplete="off"
        />
        <Field
          label="Client secret"
          name="client_secret"
          type="password"
          concealed
          maxLength={1024}
          isRequired={!saved}
          autoComplete="new-password"
          isReadOnly={busy}
          onChange={(value) => setReplacing(!!value)}
          hint={
            needsSecret
              ? "Enter a secret to test this client ID before saving."
              : saved
                ? "Stored. Enter a new one to replace it."
                : undefined
          }
        />
        <Field
          label="Redirect address"
          rows={2}
          value={redirect_url}
          fixed
          mono
          hint="Enter this address at the provider."
        >
          <Copy value={redirect_url} label="Copy redirect address" />
        </Field>
        {saved ? (
          <div className="stack tight small">
            <div className="row wrap">
              <strong>Sign-in time</strong>
              {saved.requires_auth_time ? (
                <Status tone="success">Reported</Status>
              ) : (
                <Status>Not reported</Status>
              )}
            </div>
            <p className="muted">
              {saved.requires_auth_time ? (
                <>
                  <bdi>{saved.name}</bdi> tells Parcel when it last checked a person, and Parcel now needs
                  that with every {signIn}. A {signIn} without it does not count as recent, so keep{" "}
                  <code>auth_time</code> turned on at <bdi>{saved.name}</bdi>. Only removing this provider
                  resets this, and that also removes every connection to it.
                </>
              ) : (
                <>
                  <bdi>{saved.name}</bdi> has not told Parcel when it last checked a person. Someone it still
                  remembers can open pages that need a recent {signIn} without signing in again. Turn{" "}
                  <code>auth_time</code> on at <bdi>{saved.name}</bdi> if it leaves it out.
                </>
              )}
            </p>
          </div>
        ) : (
          <p className="small muted">
            New providers start off. Turn this one on from Sign-in methods after saving.
          </p>
        )}
        {submit.data && (
          <div className="stack small" role="status">
            <h3>Test</h3>
            {submit.data.checks.map(({ name, result, detail }) => (
              <div key={name} className="stack tight">
                <div className="row between">
                  <span>{steps[name]}</span>
                  <Status tone={outcomes[result][0]}>{outcomes[result][1]}</Status>
                </div>
                {detail && <p className="muted">{detail}</p>}
              </div>
            ))}
          </div>
        )}
        <Failure error={submit.error} />
        <div className="actions">
          <Button
            type="submit"
            name="test"
            isDisabled={!online || busy || needsSecret}
            pending={busy && submit.variables.test}
          >
            Test provider
          </Button>
          <Button onPress={() => go(authentication)} isDisabled={busy}>
            Cancel
          </Button>
          <Button
            type="submit"
            variant="primary"
            isDisabled={!online || busy}
            pending={busy && !submit.variables.test}
          >
            Save provider
          </Button>
        </div>
      </Form>
    </div>
  );
}
