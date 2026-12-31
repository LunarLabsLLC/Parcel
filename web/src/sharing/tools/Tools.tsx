import { Button, Choose, Field, Form, Name, Notice, Loading, Segments, Status, Tile, Time } from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import { lazy, Suspense, useState, type ComponentProps } from "react";
import {
  ApiError,
  api,
  buckets,
  keys,
  refresh,
  useCollection,
  useOnline,
  useSingleMutation,
  type Bucket,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { PreviousSecret, KeyStatus, Reveal, RevokeKey, expiry } from "../../access/Keys";
import { usePage, type Workspace } from "../../shell/location";
import { BucketChoice, Expires, Limit, useUploadFields } from "../Fields";
import { Creator, Expiration } from "../links/Label";
import { ChangeExpiry, Lifetime, mayChange, keyDuration } from "../../access/LinkExpiry";
import { policyErrors, useRules, type Rules } from "../rules";
import { projectPath, type UploadOptions } from "../model";
import s from "../../access/Access.module.css";
import styles from "./Tools.module.css";
const Table = lazy(() => import("@parcel/ui/table").then((m) => ({ default: m.Table<Key> })));
const Rotate = lazy(() => import("./Rotate"));
type Key = Schema["ApiKey"];
type Props = { w: Workspace; closed: boolean };
type Secret = Omit<ComponentProps<typeof Reveal>, "done">;
function NoAnswer({ error, permission }: { error: Error | null; permission: string }) {
  return error &&
    (!(error instanceof ApiError) || error.problem.code === "idempotency_secret_not_replayable") ? (
    <Notice>
      Parcel got no answer. A key may have been created. Revoke it in the table, then make a new one.
    </Notice>
  ) : (
    <Failure error={error} permission={permission} />
  );
}
function Setup({ w, closed, items, rules }: Props & { items: Bucket[]; rules: Rules }) {
  const [tool, chooseTool] = useState("ShareX");
  const [name, rename] = useState(tool);
  const [id, choose] = useState(items.find((b) => b.id === rules.default_bucket_id)?.id ?? items[0].id);
  const bucket = items.find((b) => b.id === id);
  const [days, setDays] = useState("365");
  const [expires, setExpires] = useState("follow");
  const [limit, setLimit] = useState("");
  const { fields, options, createLink, afterUpload } = useUploadFields(rules, closed, tool);
  const protectedLink =
    createLink &&
    (afterUpload === "password" || (afterUpload === "follow" && rules.visibility === "password"));
  const [secret, reveal] = useState<Secret>();
  const online = useOnline();
  const wrongBucket = !createLink && bucket?.visibility === "public";
  const lifetime = createLink ? keyDuration(expires) : null;
  const job = useSingleMutation({
    mutationFn: async () => {
      const upload: UploadOptions = {
        ...options,
        ...(afterUpload === "follow"
          ? {}
          : { visibility: createLink ? (protectedLink ? "password" : "public") : "members" }),
        ...(createLink && limit ? { max_downloads: Number(limit) } : {}),
      };
      const common = {
        name: name.trim(),
        expires_at: days === "none" ? null : new Date(Date.now() + Number(days) * 86400000).toISOString(),
      };
      const filename = "parcel-" + w.project.slug;
      if (tool === "ShareX") {
        const config = await api.POST("/orgs/{org}/projects/{project}/buckets/{bucket}/sharex-config", {
          params: { path: { ...projectPath(w), bucket: id } },
          body: {
            ...common,
            upload: { ...upload, ...(lifetime !== null ? { expires_in_seconds: lifetime } : {}) },
          },
        });
        reveal({ file: { name: filename + ".sxcu", content: JSON.stringify(config.data, null, 2) } });
      } else {
        const { setupFile } = await import("./setup");
        const key = await api.POST("/orgs/{org}/api-keys", {
          params: { path: { org: w.org } },
          body: {
            ...common,
            share_expires_in_seconds: lifetime,
            scopes: ["shares.create"],
            project_id: w.project.id,
            bucket_id: id,
          },
        });
        const token = key.data!.token;
        const base = w.base + "/buckets/" + id;
        if (tool === "cURL")
          reveal({ token, command: setupFile(location.origin, base, upload, undefined, protectedLink) });
        else
          reveal({
            token,
            file: {
              name: filename + ".sh",
              content: setupFile(location.origin, base, upload, token, protectedLink),
            },
          });
      }
    },
    onError: (e) => {
      if (e instanceof ApiError && e.problem.code === "share_policy_violation")
        return refresh(w.base + "/share-settings");
    },
    onSettled: () => void refresh("/orgs/" + w.org + "/api-keys"),
  });
  const policy = policyErrors(job.error instanceof ApiError ? job.error.problem : undefined, w, rules);
  return (
    <>
      <Form
        className={"stack form " + styles.form}
        onSubmit={(e) => {
          e.preventDefault();
          if (!secret) job.mutate();
        }}
      >
        <h2>Set up a device</h2>
        <div className="stack tight" style={{ alignItems: "start" }}>
          <small>Tool</small>
          <Segments
            label="Tool"
            value={tool}
            options={["ShareX", "Flameshot", "cURL"].map((id) => ({ id, label: id }))}
            onChange={(value) => {
              if (name === tool) rename(value);
              chooseTool(value);
            }}
          />
        </div>
        <div className={s.pair}>
          <Field label="Key name" isRequired maxLength={100} value={name} onChange={rename} />
          <BucketChoice value={id} items={items} onChange={choose} />
        </div>
        {fields}
        {policy?.settings && <span className="error">{policy.settings}</span>}
        {policy?.password && <span className="error">{policy.password}</span>}
        {protectedLink && (
          <Notice tone="caution">
            Links from this device need a password. You add it on the device, and the next step says where.
          </Notice>
        )}
        {createLink && (
          <div className={s.pair}>
            <Expires
              tool
              rules={rules}
              error={policy?.expiry}
              label="Links expire"
              value={expires}
              onChange={setExpires}
            />
            <Limit value={limit} onChange={setLimit} />
          </div>
        )}

        <Choose label="Key expires" value={days} onChange={setDays} options={expiry} />
        {wrongBucket ? (
          <Notice>Choose a private bucket for a private upload.</Notice>
        ) : bucket ? (
          <p>
            This key can add files to <b>{bucket.name}</b>
            {createLink ? " and gets a link for each" : ""}. It cannot list, read, replace or delete anything.
          </p>
        ) : (
          <Notice>Choose another bucket.</Notice>
        )}
        {policy ? (
          policy.other && <Notice>{policy.other}</Notice>
        ) : (
          <NoAnswer error={job.error} permission="api_key:create and shares.create" />
        )}
        <div className="actions">
          <Button
            type="submit"
            variant="primary"
            pending={job.isPending}
            isDisabled={!online || !bucket || wrongBucket || !name.trim()}
          >
            Create key and set-up file
          </Button>
        </div>
        <small>
          “Follow the project” means the sharing settings of {w.project.name} as they are at each upload. Link
          expiry is kept with the key. Any other choice is written into the set-up file and stays with the
          device until it is set up again.
        </small>
      </Form>
      {secret && (
        <Reveal
          {...secret}
          passwordStep={
            protectedLink
              ? tool === "ShareX"
                ? "Add an X-Share-Password header to this uploader in ShareX."
                : "Set PARCEL_SHARE_PASSWORD on this device before uploading."
              : undefined
          }
          done={() => {
            reveal(undefined);
            job.reset();
          }}
        />
      )}
    </>
  );
}
export default function Tools({ w, closed }: Props) {
  const list = useCollection(buckets(w.org, w.project.id));
  const rules = useRules(w);
  const [change, setChange] = useState<Key>();
  const canRead = w.can("api_key:read");
  const missingPermission = (["api_key:create", "shares.create", "object:write"] as const).find(
    (scope) => !w.can(scope),
  );
  const query = useCollection(keys(w.org), canRead);
  const [rotate, setRotate] = useState<Key>();
  const [revoke, setRevoke] = useState<Key>();
  const { go } = usePage();
  const online = useOnline();
  const open = (k: Key) => go(w.root + "/access?key=" + k.id);
  const holder = (k: Key) => list.data?.find((b) => b.id === k.bucket_id);
  const missing = (k: Key) => list.isSuccess && !holder(k);
  const rows =
    query.data?.filter(
      (k) => k.project_id === w.project.id && k.bucket_id && k.scopes.includes("shares.create"),
    ) ?? [];
  return (
    <div className={"scroll " + styles.area}>
      <div className="content">
        {missingPermission ? (
          <p>
            Ask an organization owner for <code>{missingPermission}</code> access.
          </p>
        ) : (
          <Result query={list} layout="form" permission="bucket:read">
            {(items) =>
              items.length ? (
                <Result query={rules} inline permission="shares.create">
                  {(data) => <Setup w={w} items={items} rules={data} closed={closed} />}
                </Result>
              ) : (
                <p>
                  Upload tools need a bucket to send to.{" "}
                  {w.can("bucket:create") && (
                    <Link to={w.root + "/storage"} search={{ create: "1" }}>
                      Create bucket
                    </Link>
                  )}
                </p>
              )
            }
          </Result>
        )}
        {canRead && <h3>Upload keys of this project</h3>}
      </div>
      {canRead && (
        <Result
          query={query}
          failure="The upload keys could not be loaded."
          permission="api_key:read"
          layout="table"
        >
          {() =>
            !rows.length ? (
              <p className={styles.empty}>No device is set up yet.</p>
            ) : (
              <div className={"table-scroll " + s.keys}>
                <Table
                  label="Upload keys"
                  rows={rows}
                  id={(k) => k.id}
                  rowName={(k) => k.name}
                  open={open}
                  columns={[
                    {
                      label: "Name",
                      render: (k) => (
                        <div className="row">
                          <Tile icon="monitor" size="xs" tone="coral" />
                          <div className="grow stack tight">
                            <Name value={k.name} />
                            {!missing(k) && <PreviousSecret item={k} />}
                          </div>
                        </div>
                      ),
                    },
                    {
                      label: "Key",
                      width: "9rem",
                      hide: "phone",
                      render: (k) => <code className={styles.prefix}>{k.prefix}</code>,
                    },
                    {
                      label: "Bucket",
                      width: "8rem",
                      hide: "phone",
                      render: (k) => <span className="truncate">{holder(k)?.name ?? "–"}</span>,
                    },
                    {
                      label: "Created by",
                      width: "10rem",
                      hide: "tablet",
                      render: (k) => <Creator by={{ ...k.created_by, type: "user" }} />,
                    },
                    {
                      label: "Links expire",
                      width: "9rem",
                      hide: "tablet",
                      render: (k) => <Lifetime rules={rules.data} item={k} />,
                    },
                    {
                      label: "Last used",
                      width: "6rem",
                      hide: "phone",
                      render: (k) => (k.last_used_at ? <Time value={k.last_used_at} /> : "Never"),
                    },
                    {
                      label: "Expires",
                      width: "6rem",
                      hide: "tablet",
                      render: (k) => (k.expires_at ? <Expiration at={k.expires_at} /> : "No expiry"),
                    },
                    {
                      label: "Status",
                      width: "7rem",
                      render: (k) =>
                        missing(k) ? <Status tone="danger">No bucket</Status> : <KeyStatus item={k} />,
                    },
                  ]}
                  actions={(k) => [
                    !!rules.data &&
                      !missing(k) &&
                      mayChange(w, k) && {
                        label: "Change link expiry",
                        icon: "edit-2",
                        run: () => setChange(k),
                        disabled: !online,
                      },
                    !missing(k) && { label: "Open details", icon: "info-circle", run: () => open(k) },
                    w.can("api_key:create") &&
                      !missing(k) &&
                      !k.revoked_at &&
                      k.created_by.id === w.me.user.id && {
                        label: "Rotate",
                        icon: "refresh-arrow",
                        disabled: !online,
                        run: () => setRotate(k),
                      },
                    !k.revoked_at &&
                      (w.can("api_key:revoke") || k.created_by.id === w.me.user.id) && {
                        label: "Revoke",
                        icon: "slash",
                        danger: true,
                        disabled: !online,
                        run: () => setRevoke(k),
                      },
                  ]}
                />
              </div>
            )
          }
        </Result>
      )}
      {change && rules.data && (
        <ChangeExpiry rules={rules.data} item={change} w={w} close={() => setChange(undefined)} />
      )}
      {rotate && (
        <Suspense fallback={<Loading />}>
          <Rotate item={rotate} w={w} close={() => setRotate(undefined)} />
        </Suspense>
      )}
      {revoke && <RevokeKey w={w} selected={revoke} close={() => setRevoke(undefined)} />}
    </div>
  );
}
