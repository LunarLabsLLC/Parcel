import { useState } from "react";
import { Field, Form, Notice } from "@parcel/ui";
import { api, ApiError, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { amount } from "../../organization/data";
import { Submit } from "../../shell/Submit";
import { ScopedPanel } from "../Scope";
import { Option } from "../organizations/Option";
type Account = Schema["Account"];
export default function Limit({
  account,
  close,
  done,
}: {
  account: Account;
  close: () => void;
  done: (value?: Account) => void;
}) {
  const online = useOnline();
  const [override, change] = useState(account.organization_limit_override !== null);
  const [text, set] = useState(String(account.organization_limit));
  const n = override ? Number(text) : account.organization_limit_default;
  const invalid = override && (!/^\d+$/.test(text) || n > 10000);
  const job = useSingleMutation({
    mutationFn: () =>
      api.PUT("/admin/accounts/{account_id}/organization-limit", {
        params: { path: { account_id: account.id } },
        body: { organization_limit: override ? n : null },
      }),
    onSuccess: ({ data }) => {
      done(data);
      void refresh("/me");
    },
    onError: (e) => {
      if (e instanceof ApiError && e.problem.status === 404) done();
    },
  });
  const created = amount(account.organizations_created, "organization");
  return (
    <ScopedPanel title={"Organization limit for " + account.email} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (!invalid && online) job.mutate();
        }}
      >
        <p>
          {account.name} created {account.organizations_created ? created : "no organization"} that still{" "}
          {account.organizations_created > 1 ? "exist" : "exists"}.
        </p>
        <Option
          label="Organization limit"
          choice={"The default of this instance, " + account.organization_limit_default}
          override={override}
          change={change}
        />
        {override && (
          <Field
            label="Organizations"
            name="organization_limit"
            inputMode="numeric"
            value={text}
            onChange={set}
            isRequired
            error={invalid ? "Enter a whole number from 0 to 10,000." : undefined}
          />
        )}
        {!invalid && n < account.organizations_created && (
          <p>
            The {account.organizations_created === 1 ? "organization stays" : created + " stay"}, and{" "}
            {account.name} can create no more.
          </p>
        )}
        {job.error && !(job.error instanceof ApiError) ? (
          <Notice>Not changed. Try again.</Notice>
        ) : (
          <Failure error={job.error} />
        )}
        <Submit
          close={close}
          action="Change limit"
          disabled={!online || invalid}
          tip={online ? undefined : "Connection lost."}
          pending={job.isPending}
        />
      </Form>
    </ScopedPanel>
  );
}
