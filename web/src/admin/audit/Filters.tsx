import { useState } from "react";
import { Button, Combo, date, Field, Form, Panel, Segments, useMedia, visibleName } from "@parcel/ui";
import { instanceActions } from "../../api/audit";
import { useOnline } from "../../api/client";
import { useLookup } from "../people/lookup";
import { parameters, type Filters } from "./log";
import { actionName, groups, targetType } from "./words";
import a from "../../activity/Activity.module.css";
import s from "./Audit.module.css";

const choice = (id: string) => ({ id, label: actionName(id) });
function group(prefix: string) {
  return [prefix, ...Object.keys(instanceActions).filter((id) => id.startsWith(prefix))].map(choice);
}
const accounts = group("account.");
accounts.splice(2, 0, choice("account.recovery_link_"));
const sections = {
  Accounts: accounts,
  "Instance invitations": group("instance_invitation."),
  "Sign-in providers": group("identity_provider."),
  Moderation: group("moderation."),
  Organizations: group("organization."),
  Configuration: [
    choice("instance.audit_retention_update"),
    choice("instance.quota_update"),
    choice("attachments.endpoints_update"),
  ],
  "Reads of this log": [choice("audit.")],
};

type Props = {
  filters: Filters;
  apply: (filters: Filters) => void;
  busy: boolean;
};
export function chips(f: Filters) {
  const type = targetType(f);
  const action = f.action || f.action_prefix;
  return [
    { label: action && actionName(action), clear: { action: undefined, action_prefix: undefined } },
    { label: f.actor_id && "By " + (f.by || f.actor_id), clear: { actor_id: undefined, by: undefined } },
    {
      label: type && "About " + (f.about || type + (f.resource_id ? " " + f.resource_id : "")),
      clear: { resource_type: undefined, resource_id: undefined, about: undefined },
    },
    { label: f.since && "From " + date(f.since, true), clear: { since: undefined } },
    { label: f.until && "Until " + date(f.until, true), clear: { until: undefined } },
  ].filter((chip) => chip.label);
}

function FormFields({ filters, apply, busy, close }: Props & { close: () => void }) {
  const online = useOnline();
  const [email, setEmail] = useState("");
  const [who, setWho] = useState("about");
  const [action, setAction] = useState(filters.action || filters.action_prefix || "any");
  const [since, setSince] = useState(filters.since);
  const [until, setUntil] = useState(filters.until);
  const [invalid, setInvalid] = useState(false);
  const { find, error } = useLookup(() => setWho("about"));
  const account = find.data;
  const disabled = busy || find.isPending || !online;
  const reason = online ? undefined : "Connection lost.";
  const prefix = Object.hasOwn(groups, action) || (action === filters.action_prefix && !filters.action);
  const next = {
    ...filters,
    action: action === "any" || prefix ? undefined : action,
    action_prefix: prefix ? action : undefined,
    since,
    until,
    ...(account &&
      (who === "about"
        ? { resource_type: "account", resource_id: account.id, about: account.email }
        : { actor_id: account.id, by: account.name })),
  };
  const changed = JSON.stringify(parameters(next)) !== JSON.stringify(parameters(filters));
  function submit(value: Filters) {
    if (value.until && value.since && Date.parse(value.until) < Date.parse(value.since)) {
      setInvalid(true);
      return;
    }
    close();
    apply(value);
  }
  return (
    <div className={s.form}>
      <Combo
        name="action"
        label="Action"
        placeholder="All events"
        options={[
          { id: "any", label: "All events" },
          ...(action !== "any" && !instanceActions[action] && !groups[action] ? [choice(action)] : []),
        ]}
        groups={sections}
        value={action}
        onChange={(id) => setAction(id || "any")}
      />
      <div className="stack tight">
        {account ? (
          <>
            <small>Account</small>
            <div className={"row wrap " + s.chips}>
              <Button
                variant="quiet"
                size="sm"
                icon="close"
                aria-label={"Remove " + account.email}
                onPress={() => {
                  find.reset();
                  setEmail("");
                }}
              >
                {visibleName(account.email)}
              </Button>
            </div>
            <Segments
              label="Account filter"
              value={who}
              onChange={setWho}
              options={[
                { id: "about", label: "About this account" },
                { id: "by", label: "Done by this person" },
              ]}
            />
          </>
        ) : (
          <>
            <Form
              className={s.lookup}
              onSubmit={(e) => {
                e.preventDefault();
                if (!disabled) find.mutate(email.trim());
              }}
            >
              <Field
                label="Account"
                name="email"
                placeholder="Email address"
                type="email"
                autoComplete="off"
                spellCheck="false"
                maxLength={254}
                isRequired
                value={email}
                isReadOnly={find.isPending}
                aria-describedby={error ? "lookup-error" : "lookup-hint"}
                onChange={(value) => {
                  setEmail(value);
                  if (error) find.reset();
                }}
              />
              <Button type="submit" pending={find.isPending} isDisabled={busy || !online} tip={reason}>
                Find account
              </Button>
            </Form>
            <small id="lookup-hint">Enter the whole address. Finding an account is recorded as well.</small>
            {error && (
              <small id="lookup-error" role="alert" className="error">
                {error}
              </small>
            )}
          </>
        )}
        <span className="sr" role="status">
          {find.isPending ? "Finding account" : account ? "Account found. " + account.email : ""}
        </span>
      </div>
      <Form
        className={s.range}
        onSubmit={(e) => {
          e.preventDefault();
          if (!disabled && changed) submit(next);
        }}
      >
        {(["since", "until"] as const).map((key) => (
          <Field
            key={key}
            name={key}
            type="datetime-local"
            label={key === "since" ? "From (UTC)" : "Until (UTC)"}
            defaultValue={filters[key]?.slice(0, 16)}
            error={invalid && key === "until" ? "Until is before From." : undefined}
            onChange={(value) => {
              setInvalid(false);
              (key === "since" ? setSince : setUntil)(
                value ? value + (value.length === 16 ? ":00Z" : "Z") : undefined,
              );
            }}
          />
        ))}
        <div className={"actions " + s.actions}>
          <Button type="submit" isDisabled={disabled || !changed} tip={reason}>
            Apply
          </Button>
          <Button
            variant="quiet"
            isDisabled={disabled || !chips(filters).length}
            tip={reason}
            onPress={() => submit({})}
          >
            Clear
          </Button>
        </div>
      </Form>
    </div>
  );
}

export function FilterBar(props: Props) {
  const [open, show] = useState(false);
  const side = useMedia("(min-width:48rem)");
  const online = useOnline();
  const applied = chips(props.filters);
  const close = () => show(false);
  const fields = <FormFields key={JSON.stringify(props.filters)} {...props} close={close} />;
  return (
    <div className={s.filters}>
      <Button className={a.trigger} onPress={() => show(true)}>
        {applied.length ? "Filters (" + applied.length + ")" : "Filters"}
      </Button>
      <div className={a.inline}>{!open && fields}</div>
      {open && (
        <Panel title="Filters" side={side ? "right" : undefined} close={close}>
          {fields}
        </Panel>
      )}
      {!!applied.length && (
        <div className={"row wrap " + s.chips}>
          {applied.map(({ label, clear }) => (
            <Button
              key={label}
              icon="close"
              variant="quiet"
              size="sm"
              aria-label={"Remove " + label}
              tip={online ? undefined : "Connection lost."}
              isDisabled={props.busy || !online}
              onPress={() => props.apply({ ...props.filters, ...clear })}
            >
              {visibleName(label!)}
            </Button>
          ))}
        </div>
      )}
      <p className="small muted">
        Reading this log is recorded. Each time you open it, apply filters or load more events, the log gets
        an event with your name and your filters. Every administrator can read it here.
      </p>
    </div>
  );
}
