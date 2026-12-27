import { Table } from "@parcel/ui/table";
import { useBlocker } from "@tanstack/react-router";
import { useMemo, useState } from "react";
import {
  Button,
  Check,
  Choose,
  Copy,
  Empty,
  Field,
  Form,
  Name,
  Notice,
  Panel,
  Status,
  Tile,
  Time,
  date,
  visibleName,
} from "@parcel/ui";
import {
  ApiError,
  api,
  keys as keyList,
  useSingleMutation,
  useSubmission,
  usePages,
  refresh,
  useCollection,
  useOnline,
  type Schema,
} from "../api/client";
import { Denied, Failure, Result } from "../api/Feedback";
import { usePage, type Workspace } from "../shell/location";
import { actionLabel } from "../api/audit";
import { Header } from "../shell/Header";
import { Clear, Confirm, Filter } from "../shell/List";
import s from "./Access.module.css";

type Key = Schema["ApiKey"];
type Scope = Schema["Scope"];
const day = 86400000;
function Scopes({ item }: { item: Key }) {
  return (
    <div className="row wrap">
      {item.scopes.map((scope) => (
        <code key={scope} className={s.tag}>
          {scope}
        </code>
      ))}
    </div>
  );
}
function KeyStatus({ item: k }: { item: Key }) {
  const remaining = k.expires_at ? (Date.parse(k.expires_at) - Date.now()) / day : Infinity;
  if (k.revoked_at) return <Status>Revoked</Status>;
  if (remaining <= 0) return <Status>Expired</Status>;
  if (remaining <= 14) return <Status tone="caution">Expiring</Status>;
  if (Date.now() - Date.parse(k.last_used_at ?? k.created_at) > 90 * day)
    return <Status tone="caution">Unused</Status>;
  return <Status tone="success">Active</Status>;
}
export function Access({ w }: { w: Workspace }) {
  const { go, path, search, update } = usePage();
  const creating = path.endsWith("/create");
  const endpoint = "/orgs/" + w.org + "/api-keys";
  const query = useCollection(keyList(w.org), !creating);
  const [choice, select] = useState<Key>();
  const selected =
    choice ??
    query.data?.find((k) => k.id === search.get("key") && (!k.project_id || k.project_id === w.project.id));
  const [revoking, revoke] = useState(false);
  const online = useOnline();
  const q = search.get("q")?.toLowerCase() ?? "";
  const close = () => {
    select(undefined);
    if (search.has("key")) void update({ key: undefined });
    revoke(false);
  };
  const canRevoke = (key: Key) =>
    !key.revoked_at && (key.created_by.id === w.me.user.id || w.can("api_key:revoke"));
  if (creating) return w.can("api_key:create") ? <Create w={w} /> : <Denied permission="api_key:create" />;
  const create = w.can("api_key:create") ? (
    <Button icon="add" variant="primary" isDisabled={!online} onPress={() => go(w.root + "/access/create")}>
      Create API key
    </Button>
  ) : null;
  return (
    <>
      <Result query={query} permission="api_key:read">
        {(all) => {
          const keys = all.filter((k) => !k.project_id || k.project_id === w.project.id);
          const rows = keys.filter((k) => (k.name + " " + k.prefix).toLowerCase().includes(q));
          const created = search.get("created");
          if (created) rows.sort((a, b) => Number(b.id === created) - Number(a.id === created));
          if (!keys.length)
            return (
              <Empty title="No API keys" icon="key" action={create}>
                Give a service access to this project with a scoped key.
              </Empty>
            );
          return (
            <>
              <Header>{create}</Header>
              <div className="toolbar">
                <Filter label="Filter keys" />
                <small className={s.note}>Project and organization keys</small>
              </div>
              <div className={"table-scroll " + s.keys}>
                {rows.length ? (
                  <Table
                    label="API keys"
                    rows={rows}
                    id={(k) => k.id}
                    open={select}
                    columns={[
                      {
                        label: "Name",
                        render: (k) => (
                          <div className="row">
                            <Tile icon="key" />
                            <Name value={k.name} />
                          </div>
                        ),
                        sort: (k) => k.name,
                      },
                      {
                        label: "Prefix",
                        width: "9rem",
                        hide: "phone",
                        render: (k) => <code className={s.prefix}>{k.prefix}</code>,
                      },
                      {
                        label: "Scopes",
                        width: "8.5rem",
                        hide: "tablet",
                        render: (k) => <Scopes item={k} />,
                      },
                      {
                        label: "Limited to",
                        width: "10.5rem",
                        hide: "phone",
                        render: (k) =>
                          k.project_id ? (
                            <div className="truncate" title={w.project.name}>
                              {w.project.name}
                            </div>
                          ) : k.scopes.some((scope) => /:(write|delete)$/.test(scope)) ? (
                            <Status tone="caution">Whole organization</Status>
                          ) : (
                            <span className={s.prefix}>Whole organization</span>
                          ),
                      },
                      {
                        label: "Last used",
                        width: "6rem",
                        hide: "tablet",
                        render: (k) => (k.last_used_at ? <Time value={k.last_used_at} /> : "Never"),
                      },
                      {
                        label: "Expires",
                        width: "6.5rem",
                        hide: "tablet",
                        render: (k) => (k.expires_at ? <Time day value={k.expires_at} /> : "No expiry"),
                      },
                      { label: "Status", width: "6.25rem", render: (k) => <KeyStatus item={k} /> },
                      {
                        label: "Actions",
                        width: "3.5rem",
                        render: (k) => (
                          <Button
                            icon="3-dots-more"
                            tip={"Details for " + visibleName(k.name)}
                            variant="quiet"
                            size="sm"
                            onPress={() => select(k)}
                          />
                        ),
                      },
                    ]}
                  />
                ) : (
                  <Clear noun="keys" />
                )}
              </div>
              <div className="status">
                {rows.length} {rows.length === 1 ? "key" : "keys"}
              </div>
            </>
          );
        }}
      </Result>
      {selected &&
        (revoking ? (
          <Confirm
            close={close}
            title={`Revoke API key "${visibleName(selected.name)}"?`}
            action="Revoke key"
            run={async () => {
              await api.DELETE("/orgs/{org}/api-keys/{api_key_id}", {
                params: { path: { org: w.org, api_key_id: selected.id } },
              });
              await refresh(endpoint);
            }}
          >
            <p>
              Services using this key will lose access immediately.{" "}
              {selected.last_used_at
                ? "Last used " + date(selected.last_used_at, true) + "."
                : "This key has never been used."}
            </p>
          </Confirm>
        ) : (
          <Panel title={visibleName(selected.name)} close={close}>
            <div className="row">
              <KeyStatus item={selected} />
              <code>{selected.prefix}</code>
              <Copy value={selected.prefix} label="Copy prefix" />
            </div>
            <dl className={s.facts}>
              {Object.entries({
                "Limited to": selected.project_id ? w.project.name : "Whole organization",
                "Created by": selected.created_by.name,
                Created: date(selected.created_at, true),
                "Last used": selected.last_used_at ? date(selected.last_used_at, true) : "Never",
                Expires: selected.expires_at ? date(selected.expires_at, true) : "No expiry",
                Scopes: <Scopes item={selected} />,
              }).map(([label, value]) => (
                <div key={label}>
                  <dt>{label}</dt>
                  <dd>{value}</dd>
                </div>
              ))}
            </dl>
            {w.can("audit:read") && <KeyEvents org={w.org} id={selected.id} />}
            {canRevoke(selected) && (
              <div className="actions">
                <Button variant="danger" icon="trash" isDisabled={!online} onPress={() => revoke(true)}>
                  Revoke key
                </Button>
              </div>
            )}
          </Panel>
        ))}
    </>
  );
}

function KeyEvents({ org, id }: { org: string; id: string }) {
  const events = usePages(org, { resource_type: "api_key", resource_id: id });
  return (
    <Result query={events} permission="audit:read">
      {(data) => (
        <div className="table-scroll">
          <Table
            label="Key events"
            rows={data.pages.flatMap((page) => page.data)}
            id={(event) => event.id}
            empty="No events yet."
            columns={[
              { label: "Action", width: "44%", render: (event) => actionLabel(event.action) },
              { label: "Actor", render: (event) => event.actor.name },
              { label: "Time", render: (event) => <Time value={event.created_at} /> },
            ]}
          />
        </div>
      )}
    </Result>
  );
}

const groups: Record<string, Scope[]> = {
  Organization: ["org:read", "org:update"],
  Members: ["member:read"],
  "API keys": ["api_key:read"],
  "Audit log": ["audit:read"],
  Projects: ["project:read", "project:create", "project:update", "project:delete"],
  Buckets: ["bucket:read", "bucket:create", "bucket:update", "bucket:delete"],
  Objects: ["object:read", "object:write", "object:delete"],
};
const expiry = [
  { id: "30", label: "30 days" },
  { id: "90", label: "90 days" },
  { id: "365", label: "One year" },
  { id: "none", label: "No expiry" },
];
function Create({ w }: { w: Workspace }) {
  const [name, setName] = useState("");
  const [limit, setLimit] = useState("project");
  const [days, setDays] = useState("30");
  const [scopes, setScopes] = useState<Scope[]>([]);
  const [token, reveal] = useState("");
  const { go } = usePage();
  const online = useOnline();
  const [created, setCreated] = useState("");
  const done = () => go(w.root + "/access" + (created ? "?created=" + created : ""), true);
  const submit = useSubmission<Schema["CreateApiKeyRequest"]>();
  const expires = useMemo(
    () => (!days || days === "none" ? null : new Date(Date.now() + Number(days) * day).toISOString()),
    [days],
  );
  const targets = limit === "project" ? w.project.name : "the whole organization";
  const job = useSingleMutation({
    mutationFn: async () => {
      const { data } = await api.POST("/orgs/{org}/api-keys", {
        params: { path: { org: w.org } },
        ...submit({
          name,
          scopes,
          project_id: limit === "project" ? w.project.id : null,
          expires_at: expires,
        }),
      });
      if (data) {
        setCreated(data.api_key.id);
        reveal(data.token);
        void refresh("/orgs/" + w.org + "/api-keys");
      }
    },
  });
  const lost =
    job.error instanceof ApiError && job.error.problem.code === "idempotency_secret_not_replayable";
  const permissions = scopes.map((scope) => {
    const [kind, verb] = scope.split(":");
    const noun =
      ({ org: "organization", api_key: "API key", audit: "audit event" } as Record<string, string>)[kind] ??
      kind;
    return verb + " " + noun + "s";
  });
  return (
    <div className="scroll">
      <Form
        className="content form"
        onSubmit={(e) => {
          e.preventDefault();
          if (scopes.length && days && !token && !lost) job.mutate();
        }}
      >
        <h2>Create API key</h2>
        <Field
          label="Key name"
          name="name"
          autoFocus
          value={name}
          onChange={setName}
          isRequired
          maxLength={100}
        />
        <div className={s.pair}>
          <Choose
            label="Limit access to"
            value={limit}
            onChange={(v) => {
              setLimit(v);
              setScopes([]);
            }}
            options={[
              { id: "project", label: w.project.name },
              { id: "organization", label: "Whole organization" },
            ]}
          />
          <Choose label="Expiry" options={expiry} value={days} onChange={setDays} />
        </div>
        <div className="stack">
          <h3>Permissions</h3>
          {Object.entries(groups).map(([area, all]) => {
            const permissions = all.filter(
              (scope) =>
                w.can(scope) &&
                (limit === "organization" || /^(bucket|object):|^project:(?!create)/.test(scope)),
            );
            return permissions.length ? (
              <div key={area} className={s.group}>
                <b>{area}</b>
                <div className="row wrap">
                  {permissions.map((scope) => (
                    <Check
                      key={scope}
                      aria-label={scope}
                      isSelected={scopes.includes(scope)}
                      onChange={(v) => setScopes(v ? [...scopes, scope] : scopes.filter((s) => s !== scope))}
                    >
                      {scope.split(":")[1].replace(/^./, (c) => c.toUpperCase())}
                    </Check>
                  ))}
                </div>
              </div>
            ) : null;
          })}
        </div>
        <div className="stack">
          <p className="small">
            {scopes.length
              ? "This key can " + new Intl.ListFormat("en").format(permissions) + " in " + targets + ". "
              : "Choose at least one permission. "}
            {!days
              ? "Choose an expiry. "
              : expires
                ? "It expires on " + date(expires) + ". "
                : "It does not expire. "}
            This key can never exceed your own permissions.
          </p>
          {lost ? (
            <Notice tone="caution">
              <p>This API key was created. Its token cannot be shown again.</p>
              <Button
                variant="link"
                onPress={async () => {
                  await refresh("/orgs/" + w.org + "/api-keys");
                  await go(w.root + "/access?" + new URLSearchParams({ q: name }), true);
                }}
              >
                Find and revoke the key
              </Button>
            </Notice>
          ) : (
            <Failure error={job.error} permission="api_key:create" />
          )}
          <div className="actions">
            <Button onPress={done} isDisabled={job.isPending}>
              Cancel
            </Button>
            <Button
              type="submit"
              variant="primary"
              pending={job.isPending}
              isDisabled={lost || !online || !scopes.length || !days}
            >
              Create API key
            </Button>
          </div>
        </div>
      </Form>
      {token && <Reveal token={token} done={done} />}
    </div>
  );
}
function Reveal({ token, done }: { token: string; done: () => void }) {
  const [visible, show] = useState(false);
  const [saved, set] = useState(false);
  useBlocker({
    disabled: saved,
    shouldBlockFn: () =>
      !window.confirm("Leave without storing this token? You won’t be able to see it again."),
    enableBeforeUnload: !saved,
  });
  return (
    <Panel silent locked title="Copy this token now" close={done}>
      <Notice tone="caution">You won’t be able to see it again.</Notice>
      <div className="row well wrap">
        <code className="grow">{visible ? token : "••••••••••••••••"}</code>
        <Button variant="quiet" onPress={() => show(!visible)}>
          {visible ? "Hide" : "Show"}
        </Button>
        <Copy label="Copy token" value={token} />
      </div>
      <Button
        icon="import-arrow"
        onPress={() => {
          const a = document.createElement("a");
          a.href = URL.createObjectURL(new Blob(["PARCEL_API_KEY=" + token + "\n"], { type: "text/plain" }));
          a.download = "parcel.env";
          a.click();
          setTimeout(() => URL.revokeObjectURL(a.href), 1000);
        }}
      >
        Download as .env
      </Button>
      <Check isSelected={saved} onChange={set}>
        I have stored the token.
      </Check>
      <div className="actions">
        <Button isDisabled={!saved} variant="primary" onPress={done}>
          Done
        </Button>
      </div>
    </Panel>
  );
}
