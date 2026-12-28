import { changesAccess, kind, useBuckets, type Key, type KeyProps } from "./keyData";
import { lazy, Suspense, useState } from "react";
import { Button, Empty, Loading, Name, Notice, Panel, Status, Time, Tile, date } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { api, collection, refresh, useCollection, useConfig, useOnline } from "../../api/client";
import { Result } from "../../api/Feedback";
import { Confirm } from "../../shell/List";
import { Header } from "../../shell/Header";
import { usePage } from "../../shell/location";
import { KeyStatus } from "../../access/Keys";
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
  const base = directory(org) + "/service-accounts/" + account.id;
  const read = member.permissions.includes("api_key:read");
  const manage = member.permissions.includes("service_account:manage");
  const revoke = manage || member.permissions.includes("api_key:revoke");
  const keys = useCollection(
    collection(base + "/keys", (query, signal) =>
      api.GET("/orgs/{org}/service-accounts/{service_account_id}/keys", { params: { path, query }, signal }),
    ),
    read && !creating,
  );
  const s3 = useCollection(
    collection(base + "/s3-keys", (query, signal) =>
      api.GET("/orgs/{org}/service-accounts/{service_account_id}/s3-keys", {
        params: { path, query },
        signal,
      }),
    ),
    read && !creating,
  );
  const endpoint = useConfig().data?.s3;
  const online = useOnline();
  const [remove, ask] = useState<Key>();
  const [inspect, open] = useState<Key>();
  const [key, rotate] = useState<Key>();
  const disabled = !!account.disabled_at;
  const { items, projects } = useBuckets(org, !creating && read);
  const bucket = (id: string) => items.find((b) => b.id === id)?.name ?? id;
  const limit = (k: Key) =>
    k.bucket_id
      ? bucket(k.bucket_id) + ("access_key_id" in k && k.prefix ? "/" + k.prefix : "")
      : k.project_id
        ? (projects.find((p) => p.id === k.project_id)?.name ?? k.project_id)
        : "Whole organization";
  const create = manage ? (
    <Button
      variant="primary"
      icon="add"
      isDisabled={!online || disabled}
      tip={disabled ? "Enable this account first." : undefined}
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
                <div className="table-scroll">
                  {!disabled && !account.working_key_count && !account.working_s3_key_count && (
                    <Notice tone="caution">
                      No key of {account.name} works. Whatever used it has stopped.
                    </Notice>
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
                              {changesAccess(k.scopes) && <Status tone="caution">Changes access</Status>}
                            </div>
                          </div>
                        ),
                        sort: (k) => k.name,
                      },
                      { label: "Kind", render: kind, sort: kind, hide: "phone" },
                      {
                        label: "Limited to",
                        render: (k) => (
                          <div className="truncate" title={limit(k)}>
                            {limit(k)}
                          </div>
                        ),
                        hide: "tablet",
                      },
                      {
                        label: "Last used",
                        render: (k) => (k.last_used_at ? <Time value={k.last_used_at} /> : "Never"),
                        sort: (k) => k.last_used_at ?? "",
                        hide: "tablet",
                      },
                      {
                        label: "Expires",
                        render: (k) => <Time day value={k.expires_at} />,
                        sort: (k) => k.expires_at,
                        hide: "phone",
                      },
                      {
                        label: "Status",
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
                                reason: disabled ? "Enable this account first." : undefined,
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
                    <code>{"access_key_id" in inspect ? inspect.access_key_id : inspect.prefix}</code>
                    <p>Expires {date(inspect.expires_at, true)}</p>
                    <div className="row wrap">
                      {inspect.scopes.map((s) => (
                        <code key={s}>{s}</code>
                      ))}
                    </div>
                    {"access_key_id" in inspect && (
                      <>
                        <code>{endpoint?.endpoint}</code>
                        <p>
                          This key cannot list buckets. Give the tool the bucket’s name,{" "}
                          {bucket(inspect.bucket_id)}.
                        </p>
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
                    title={"Revoke " + kind(remove) + ' "' + remove.name + '"?'}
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
                    The key and its old secret stop working at once.{" "}
                    {"access_key_id" in remove && "This also ends access through presigned URLs."} This cannot
                    be undone.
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
