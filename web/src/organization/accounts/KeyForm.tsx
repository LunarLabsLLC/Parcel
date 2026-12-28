import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Button, Check, Choose, Copy, Field, Form, Loading, Notice, Panel } from "@parcel/ui";
import { api, useConfig, useOnline, useSubmission, type Schema } from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { Grace, PreviousSecret, Reveal } from "../../access/Keys";
import { Scopes } from "../../access/Scopes";
import { Submit } from "../../shell/Submit";
import { problem, refused, useChange } from "../Actions";
import { lifetime, useRoles } from "../data";
import { project } from "../roles/rights";
import { changesAccess, useAccountKeys, useBuckets, type Key, type KeyProps } from "./keyData";

type S3 = Schema["ServiceAccountS3Scope"];
type Type = Schema["ServiceAccountScope"];
type Account = Schema["KeyNotice"]["service_account"] &
  Partial<Pick<Schema["ServiceAccount"], "disabled_at" | "role">>;
type Rotation = Pick<Key, "id" | "name" | "expires_at"> &
  Pick<Schema["KeyNotice"], "kind"> &
  Partial<Pick<Key, "bucket_id" | "revoked_at" | "previous_secret_expires_at">>;
type Secret =
  { token: string; api_key: Pick<Key, "previous_secret_expires_at"> } | Schema["CreatedServiceAccountS3Key"];
const labels: Record<S3, string> = {
  "object:list": "List objects",
  "object:read": "Read objects",
  "object:write": "Upload, replace and copy objects",
  "object:delete": "Delete objects",
};
const day = 86400000;
export default function KeyForm({
  scope,
  account,
  item,
  close,
}: {
  scope: KeyProps["scope"];
  account: Account;
  item?: Rotation;
  close: () => void;
}) {
  const { member } = scope,
    org = member.organization.id;
  const path = { org, service_account_id: account.id };
  const read = member.permissions.includes("member:read");
  const settings = useQuery({ ...lifetime(org), enabled: read });
  const config = useConfig();
  const roles = useRoles(org, !item);
  const buckets = useBuckets(org, !item || item.kind === "s3_key");
  const online = useOnline();
  const [type, change] = useState(item?.kind === "s3_key" ? "s3" : "api");
  const s3 = type === "s3";
  const [name, setName] = useState(item?.name ?? "");
  const [prefix, setPrefix] = useState("");
  const [limit, choose] = useState("org");
  const [scopes, set] = useState<Type[]>([]);
  const [operations, tick] = useState<S3[]>([]);
  const [expires, select] = useState("");
  const [grace, keep] = useState("86400");
  const [secret, reveal] = useState<Secret>();
  const fromNotice =
    !!item && !("previous_secret_expires_at" in item) && member.permissions.includes("api_key:read");
  const query = useAccountKeys(org, account.id, fromNotice, item?.kind);
  const lookup = s3 ? query.s3 : query.keys;
  const currentKey = fromNotice ? lookup.data?.find((k) => k.id === item.id) : item;
  const lifetimeDays = expires || String(settings.data?.default_key_lifetime_days ?? 90);
  const max = settings.data?.max_key_lifetime_days ?? 366;
  const choices = [1, 7, 30, 90, 365].filter((d) => d <= max);
  const periods = choices.map((n) => ({
    id: String(n),
    label: n === 365 ? "One year" : n === 1 ? "1 day" : n + " days",
  }));
  if (!choices.includes(max) && max < 366)
    periods.push({
      id: String(max),
      label: max + " days, the longest " + member.organization.name + " allows",
    });
  const [bucket, setBucket] = useState(item?.bucket_id ?? "");
  const current = buckets.items.find((b) => b.id === bucket);
  const selected = buckets.projects.find((p) => p.id === (s3 ? current?.project_id : limit));
  const permissions = selected?.permissions ?? member.permissions;
  const role = roles.data?.find((r) => r.id === account.role?.id);
  const rotate = useSubmission<Schema["RotateServiceAccountKeyRequest"]>();
  const apiKey = useSubmission<Schema["CreateServiceAccountKeyRequest"]>();
  const s3Key = useSubmission<Schema["CreateServiceAccountS3KeyRequest"]>();
  const job = useChange(
    org,
    async () => {
      const expires_at = new Date(Date.now() + Number(lifetimeDays) * day).toISOString();
      const intent = { type, lifetimeDays, limit, bucket, grace, scopes, operations, prefix, name };
      let result: Secret;
      if (item) {
        const args = rotate(
          { grace_period_seconds: Number(grace), expires_at: read ? expires_at : undefined },
          intent,
        );
        result = s3
          ? (
              await api.POST("/orgs/{org}/service-accounts/{service_account_id}/s3-keys/{s3_key_id}/rotate", {
                params: { path: { ...path, s3_key_id: item.id } },
                ...args,
              })
            ).data!
          : (
              await api.POST("/orgs/{org}/service-accounts/{service_account_id}/keys/{api_key_id}/rotate", {
                params: { path: { ...path, api_key_id: item.id } },
                ...args,
              })
            ).data!;
      } else if (s3) {
        result = (
          await api.POST("/orgs/{org}/service-accounts/{service_account_id}/s3-keys", {
            params: { path },
            ...s3Key(
              {
                name: name.trim(),
                bucket_id: bucket,
                prefix: prefix || null,
                scopes: operations,
                expires_at,
              },
              intent,
            ),
          })
        ).data!;
      } else {
        result = (
          await api.POST("/orgs/{org}/service-accounts/{service_account_id}/keys", {
            params: { path },
            ...apiKey(
              {
                name: name.trim(),
                project_id: selected?.id ?? null,
                bucket_id: bucket || null,
                scopes,
                expires_at,
              },
              intent,
            ),
          })
        ).data!;
      }
      reveal(result);
    },
    () => {},
  );
  const p = problem(job.error);
  const field = (key: string) => p?.errors?.find((e) => e.field === key)?.detail;
  const error =
    p?.code === "idempotency_secret_not_replayable" ? (
      <Notice>
        {s3
          ? "This S3 access key was created. Its secret cannot be shown again."
          : "This API key was created. Its token cannot be shown again."}{" "}
        <Button variant="link" onPress={close}>
          Find and revoke the key
        </Button>
      </Notice>
    ) : (
      refused(
        job.error,
        "key",
        undefined,
        item
          ? ["expires_at"]
          : ["expires_at", "name", "scopes", "bucket_id", ...(s3 ? ["prefix"] : ["project_id"])],
      )
    );
  const invalid = !!prefix && !prefix.endsWith("/");
  const disabled =
    !online ||
    !!account.disabled_at ||
    p?.code === "service_account_disabled" ||
    p?.code === "s3_key_revoked" ||
    p?.code === "api_key_revoked" ||
    p?.code === "idempotency_secret_not_replayable" ||
    Number(lifetimeDays) > max ||
    (read && !settings.data) ||
    (fromNotice && !currentKey) ||
    !!currentKey?.revoked_at ||
    (!item &&
      (!name.trim() ||
        (s3 ? invalid || !current || !operations.length || !config.data?.s3 : !scopes.length)));
  const expiry = (
    <Choose
      label="Key expires"
      options={periods}
      value={lifetimeDays}
      onChange={(v) => {
        select(v);
        job.reset();
      }}
      error={field("expires_at")}
      hint={
        "A key for a day gets no notice before it expires. A key for a week gets one, 3 days before." +
        (max < 366 ? " " + member.organization.name + " allows at most " + max + " days." : "")
      }
    />
  );
  if (secret) {
    const data = "s3_key" in secret ? secret : null;
    const bucketName =
      data && (buckets.items.find((b) => b.id === data.s3_key.bucket_id)?.name ?? data.s3_key.bucket_id);
    return (
      <Reveal
        token={"token" in secret ? secret.token : secret.secret_access_key}
        service={data ? "S3 access key" : "API key"}
        done={() => {
          reveal(undefined);
          close();
        }}
      >
        <PreviousSecret
          until={("s3_key" in secret ? secret.s3_key : secret.api_key).previous_secret_expires_at}
        />
        {data && (
          <>
            <div className="stack tight">
              {[
                ["Endpoint", data.s3.endpoint],
                ["Region", data.s3.region],
                ["Bucket", bucketName],
                ["Prefix", data.s3_key.prefix],
                ["Access key ID", data.s3_key.access_key_id],
              ].map(
                ([label, value]) =>
                  value && (
                    <div className="row wrap" key={label}>
                      <b>{label}</b>
                      <code className="grow">{value}</code>
                      <Copy label={"Copy " + label} value={value} />
                    </div>
                  ),
              )}
            </div>
            <p>This key cannot list buckets. Give the tool the bucket’s name, {bucketName}.</p>
            <strong>Secret access key</strong>
          </>
        )}
      </Reveal>
    );
  }
  const stopped = account.disabled_at && (
    <Notice>Enable {account.name} before making or rotating a key.</Notice>
  );
  const send = () => {
    if (!disabled) job.mutate();
  };
  if (item)
    return (
      <Panel
        title={"Rotate " + (s3 ? "S3 access key" : "API key") + ' "' + item.name + '"?'}
        close={close}
        locked={job.isPending}
      >
        <Form
          className="stack"
          onSubmit={(e) => {
            e.preventDefault();
            send();
          }}
        >
          {read ? (
            <Result inline query={settings}>
              {() => expiry}
            </Result>
          ) : (
            <p>The new key uses the organization’s default lifetime.</p>
          )}
          <Grace grace={grace} set={keep} expires={currentKey?.expires_at ?? item.expires_at} />
          {fromNotice &&
            (lookup.error ? (
              <Failure error={lookup.error} retry={() => void lookup.refetch()} />
            ) : lookup.isPending ? (
              <Loading layout="form" />
            ) : !currentKey ? (
              <Notice>This key no longer exists.</Notice>
            ) : currentKey.revoked_at ? (
              <Notice>A revoked key cannot be rotated.</Notice>
            ) : null)}
          <PreviousSecret until={currentKey?.previous_secret_expires_at} warning />
          {stopped}
          {error}
          <Submit close={close} action="Rotate" disabled={disabled} pending={job.isPending} />
        </Form>
      </Panel>
    );
  return (
    <div className="scroll">
      <div className="content form">
        <Form
          className="stack"
          onSubmit={(e) => {
            e.preventDefault();
            send();
          }}
        >
          <p>
            This key acts as <b>{account.name}</b>. It never has more than {account.name} has, and no more
            than you have now.
          </p>
          {stopped}
          <Choose
            label="Kind"
            value={type}
            onChange={(v) => {
              change(v);
              setBucket("");
              job.reset();
            }}
            options={[
              { id: "api", label: "API key" },
              { id: "s3", label: "S3 access key", disabled: !config.data?.s3 },
            ]}
            hint={config.data && !config.data.s3 ? "S3 access is off on this instance." : undefined}
          />
          <Field
            label="Name"
            value={name}
            onChange={setName}
            isRequired
            maxLength={100}
            error={field("name")}
          />
          <Result inline query={settings}>
            {() => expiry}
          </Result>
          {buckets.failure ? (
            <Failure error={buckets.failure.error} retry={buckets.failure.refetch} />
          ) : buckets.waiting ? (
            <Loading layout="form" />
          ) : null}
          {s3 ? (
            <>
              <Choose
                label="Bucket"
                error={field("bucket_id")}
                value={bucket}
                onChange={(id) => {
                  setBucket(id);
                  tick([]);
                  job.reset();
                }}
                options={buckets.items.map((b) => ({
                  id: b.id,
                  label: b.name + " · " + buckets.projects.find((p) => p.id === b.project_id)?.name,
                }))}
                placeholder="Choose a bucket"
                hint="One key reaches one bucket. A second bucket gets a second key."
              />
              <Field
                label="Prefix"
                value={prefix}
                onChange={setPrefix}
                mono
                maxLength={1024}
                error={invalid ? "A prefix ends with /." : field("prefix")}
                hint="Ends with /. Empty means the whole bucket."
              />
              <h3>What it can do</h3>
              <div className="stack tight">
                {(Object.keys(labels) as S3[]).map((s) => (
                  <Check
                    key={s}
                    isDisabled={!permissions.includes(s === "object:list" ? "object:read" : s)}
                    isSelected={operations.includes(s)}
                    onChange={(on) => tick(on ? [...operations, s] : operations.filter((x) => x !== s))}
                  >
                    {labels[s]}
                  </Check>
                ))}
              </div>
              {field("scopes") && <Notice>{field("scopes")}</Notice>}
              <small>
                Copying needs permission to read the source and write the copy. A presigned URL for a download
                also needs "Share links, Create" in the role of {account.name}. This key cannot list buckets.
              </small>
              {current && operations.length > 0 && (
                <p>
                  S3 tools can {operations.map((o) => labels[o].toLowerCase()).join(", ")} in {current.name}
                  {prefix && " under " + prefix}.
                  {prefix &&
                    operations.includes("object:list") &&
                    " A tool has to list with this prefix, or a longer one."}
                </p>
              )}
            </>
          ) : (
            <>
              <Choose
                label="Limited to"
                error={field("project_id")}
                value={limit}
                onChange={(v) => {
                  choose(v);
                  setBucket("");
                  set([]);
                }}
                options={[
                  { id: "org", label: "Whole organization" },
                  ...buckets.projects.map((p) => ({ id: p.id, label: p.name })),
                ]}
              />
              {selected && (
                <Choose
                  label="Bucket"
                  error={field("bucket_id")}
                  value={bucket || "any"}
                  onChange={(v) => {
                    setBucket(v === "any" ? "" : v);
                    set([]);
                  }}
                  options={[
                    { id: "any", label: "All buckets" },
                    ...buckets.items
                      .filter((b) => b.project_id === selected.id)
                      .map((b) => ({ id: b.id, label: b.name })),
                  ]}
                />
              )}
              <Scopes
                service
                scopes={scopes}
                setScopes={set}
                can={(s) =>
                  permissions.includes(s) &&
                  (!selected || project(s)) &&
                  (!bucket || s.startsWith("object:") || s.startsWith("shares."))
                }
                account={
                  role && !selected ? { name: account.name, permissions: role.permissions } : undefined
                }
              />
              {field("scopes") && <Notice>{field("scopes")}</Notice>}
              {changesAccess(scopes) && (
                <Notice tone="caution">
                  Changes access. It can change who has access to {member.organization.name}.
                </Notice>
              )}
            </>
          )}
          {error}
          <Submit action="Create key" pending={job.isPending} disabled={disabled} close={close} />
        </Form>
      </div>
    </div>
  );
}
