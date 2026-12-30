import {
  bucketHint,
  changesAccess,
  kind,
  useAccountKeys,
  useBuckets,
  type Key,
  type KeyProps,
} from "./keyData";
import { lazy, Suspense, useState } from "react";
import { Button, Empty, Loading, Name, Notice, Panel, Status, Time, Tile, Tag, date } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { api, refresh, useConfig, useOnline } from "../../api/client";
import { Result } from "../../api/Feedback";
import { Confirm } from "../../shell/List";
import { Header } from "../../shell/Header";
import { usePage } from "../../shell/location";
import { KeyStatus, PreviousSecret } from "../../access/Keys";
import s from "../../access/Access.module.css";
import { amount, directory, orgRoot } from "../data";
import { refused, toast } from "../Actions";

const KeyForm = lazy(() => import("./KeyForm"));

export default function Keys({ scope, account, creating = false }: KeyProps & { creating?: boolean }) {
  const { member } = scope,
    org = member.organization.id,
    service_account_id = account.id;
  const { go } = usePage();
  const root = orgRoot(member) + "/service-accounts/" + account.id;
  const path = { org, service_account_id };
  const read = member.permissions.includes("api_key:read");
  const manage = member.permissions.includes("service_account:manage");
  const revoke = manage || member.permissions.includes("api_key:revoke");
  const { keys, s3 } = useAccountKeys(org, account.id, read && !creating);
  const endpoint = useConfig().data?.s3;
  const online = useOnline();
  const [remove, ask] = useState<Key>();
  const [inspect, open] = useState<Key>();
  const [key, rotate] = useState<Key>();
  const disabled = !!account.disabled_at;
  const { items, projects, waiting, failure } = useBuckets(org, !creating && read);
  const bucket = (id: string) => items.find((b) => b.id === id)?.name;
  const missing = waiting ? "Loading…" : failure ? "Unavailable" : undefined;
  const limit = (k: Key) => {
    if (!k.project_id && !k.bucket_id) return "Whole organization";
    const name = k.bucket_id ? bucket(k.bucket_id) : projects.find((p) => p.id === k.project_id)?.name;
    const s3 = "access_key_id" in k;
    return (
      <>
        {name ?? (
          <span className="muted">
            {missing ?? (s3 ? "A bucket you cannot open" : "A project you cannot open")}
          </span>
        )}
        {s3 && k.prefix && (
          <>
            {" "}
            · <code>{k.prefix}</code>
          </>
        )}
      </>
    );
  };
  const accessTag = <Tag tone="caution">Changes access</Tag>;
  const create = manage ? (
    <Button
      variant="primary"
      icon="add"
      isDisabled={!online || disabled}
      tip={disabled ? account.name + " is disabled." : undefined}
      onPress={() => go(root + "/keys/create")}
    >
      Create key
    </Button>
  ) : null;
  if (creating) return <KeyForm scope={scope} account={account} close={() => go(root, true)} />;
  if (!read)
    return (
      <div className="content">
        <p>
          {amount(account.working_key_count, "API key")} ·{" "}
          {amount(account.working_s3_key_count, "S3 access key")}
        </p>
        <Header>{create}</Header>
      </div>
    );
  return (
    <Result query={keys} layout="table" permission="api_key:read">
      {(apiKeys) => (
        <Result query={s3} layout="table" permission="api_key:read">
          {(s3Keys) => {
            const all: Key[] = [...apiKeys, ...s3Keys].sort(
              (a, b) => Date.parse(b.created_at) - Date.parse(a.created_at),
            );
            if (!all.length)
              return (
                <Empty icon="key" title="This account has no key and can do nothing yet." action={create}>
                  A key lets a tool act as {account.name}.
                </Empty>
              );
            return (
              <>
                <Header>{create}</Header>
                <div className={"table-scroll " + s.keys}>
                  {!disabled && !account.working_key_count && !account.working_s3_key_count && (
                    <div className="content">
                      <Notice tone="caution">
                        No key of {account.name} works. Whatever used it has stopped.
                      </Notice>
                    </div>
                  )}
                  <Table
                    label="Keys"
                    id={(k) => k.id}
                    rowName={(k) => k.name}
                    rows={all}
                    open={open}
                    columns={[
                      {
                        label: "Name",
                        render: (k) => (
                          <div className="row">
                            <Tile icon="key" />
                            <div className="grow stack tight">
                              <Name value={k.name} />
                              <small className="phone">{kind(k)}</small>
                              {!disabled && <PreviousSecret item={k} />}
                              {changesAccess(k.scopes) && <div>{accessTag}</div>}
                            </div>
                          </div>
                        ),
                        sort: (k) => k.name,
                      },
                      { label: "Kind", width: "6.75rem", render: kind, sort: kind, hide: "phone" },
                      {
                        label: "Key",
                        width: "10.5rem",
                        hide: "phone",
                        render: (k) => <code>{"access_key_id" in k ? k.access_key_id : k.prefix}</code>,
                      },
                      {
                        label: "Limited to",
                        width: "16%",
                        render: (k) => <div>{limit(k)}</div>,
                        hide: "tablet",
                      },
                      {
                        label: "Last used",
                        width: "6rem",
                        render: (k) => (k.last_used_at ? <Time value={k.last_used_at} /> : "Never"),
                        sort: (k) => k.last_used_at ?? "",
                        hide: "tablet",
                      },
                      {
                        label: "Expires",
                        width: "6.5rem",
                        render: (k) => <Time day value={k.expires_at} />,
                        sort: (k) => k.expires_at,
                        hide: "phone",
                      },
                      {
                        label: "Status",
                        width: "6.25rem",
                        render: (k) =>
                          disabled && !k.revoked_at && Date.parse(k.expires_at) > Date.now() ? (
                            <Status>Stopped</Status>
                          ) : (
                            <KeyStatus item={k} />
                          ),
                      },
                    ]}
                    actions={
                      manage || revoke
                        ? (k) => [
                            manage &&
                              !k.revoked_at && {
                                label: "Rotate",
                                icon: "refresh-arrow",
                                disabled: disabled || !online,
                                reason: disabled ? account.name + " is disabled." : undefined,
                                run: () => rotate(k),
                              },
                            revoke &&
                              !k.revoked_at && {
                                label: "Revoke",
                                danger: true,
                                icon: "minus-circle",
                                disabled: !online,
                                run: () => ask(k),
                              },
                          ]
                        : undefined
                    }
                  />
                </div>
                <div className="status">{amount(all.length, "key")}</div>
                {inspect && (
                  <Panel title={inspect.name} close={() => open(undefined)}>
                    <p>
                      {kind(inspect)} · {limit(inspect)}
                    </p>
                    {changesAccess(inspect.scopes) && (
                      <p>
                        {accessTag} It can change who has access to {member.organization.name}.
                      </p>
                    )}
                    <code>{"access_key_id" in inspect ? inspect.access_key_id : inspect.prefix}</code>
                    <p>Expires {date(inspect.expires_at, true)}</p>
                    {!disabled && <PreviousSecret item={inspect} />}
                    <div className="row wrap">
                      {inspect.scopes.map((s) => (
                        <code key={s}>{s}</code>
                      ))}
                    </div>
                    {"access_key_id" in inspect && (
                      <>
                        <code>{endpoint?.endpoint}</code>
                        <p>{bucketHint(bucket(inspect.bucket_id))}</p>
                      </>
                    )}
                  </Panel>
                )}
                {key && manage && (
                  <Suspense fallback={<Loading layout="form" />}>
                    <KeyForm
                      scope={scope}
                      account={account}
                      item={{ ...key, kind: "access_key_id" in key ? "s3_key" : "api_key" }}
                      close={() => rotate(undefined)}
                    />
                  </Suspense>
                )}
                {remove && (
                  <Confirm
                    title={"Revoke " + kind(remove) + " “" + remove.name + "”?"}
                    action="Revoke key"
                    close={() => ask(undefined)}
                    failure={(e) => refused(e, "key")}
                    run={async () => {
                      if ("access_key_id" in remove)
                        await api.DELETE(
                          "/orgs/{org}/service-accounts/{service_account_id}/s3-keys/{s3_key_id}",
                          { params: { path: { ...path, s3_key_id: remove.id } } },
                        );
                      else
                        await api.DELETE(
                          "/orgs/{org}/service-accounts/{service_account_id}/keys/{api_key_id}",
                          { params: { path: { ...path, api_key_id: remove.id } } },
                        );
                      await refresh(directory(org) + "/");
                      toast("Key revoked");
                    }}
                  >
                    <p>
                      Last used{" "}
                      {remove.last_used_at ? <Time value={remove.last_used_at} absolute /> : "never"}.
                    </p>
                    The key and its old secret stop working at once, and so does every URL that was signed
                    with them. This cannot be undone.
                  </Confirm>
                )}
              </>
            );
          }}
        </Result>
      )}
    </Result>
  );
}
