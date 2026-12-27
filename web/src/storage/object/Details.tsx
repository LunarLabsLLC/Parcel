import { useEffect, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import {
  Button,
  Choose,
  Copy,
  Field,
  Form,
  Icon,
  Inspector,
  Name,
  Notice,
  Panel,
  Actions,
  Segments,
  Tab,
  Tabs,
  TabList,
  TabPanel,
  Time,
  iso,
  visibleName,
  Tile,
  bytes,
} from "@parcel/ui";
import {
  ApiError,
  idempotencyKey,
  api,
  refresh,
  response,
  useOnline,
  useSharing,
  type Schema,
  type Stored,
  type Bucket,
} from "../../api/client";
import { AskOperator, Failure, OperatorMessage } from "../../api/Feedback";
import type { Workspace } from "../../shell/location";
import { content } from "../../transfers/upload";
import type { Destination } from "../../transfers/upload";
import { Media } from "../preview/media";
import { LinksClosed, Visibility } from "../buckets/Buckets";
import { states, fileTile, ObjectState } from "./State";
import s from "./Details.module.css";

export type Target = { w: Workspace; b: Bucket; base: string; item: Stored; close: () => void };
export function download(base: string, item: Stored) {
  const a = document.createElement("a");
  a.href = "/api/v1" + base + content(item.key);
  a.download = item.key.split("/").pop() || "download";
  a.click();
}
const endpoint = "/orgs/{org}/projects/{project}/buckets/{bucket}";
export function restriction(item: Stored) {
  if (item.moderation_state === "quarantined")
    return "A quarantined object cannot be downloaded, changed or deleted.";
  if (item.moderation_state === "flagged")
    return "This object is under review and cannot be shared until the operator decides.";
}
function closedLink(quarantined: boolean) {
  return quarantined
    ? "This object has no public link while it is quarantined."
    : "This object has no public link while it is under review.";
}
export function Details({
  w,
  b,
  base,
  item,
  close,
  edit,
  sign,
  remove,
}: Target & { edit: () => void; sign: () => void; remove: () => void }) {
  const online = useOnline();

  const state = states[item.moderation_state];
  const quarantined = item.moderation_state === "quarantined";
  const reason = restriction(item);
  const share = !reason;
  const unavailable = b.visibility === "public" && !item.public_url;
  const facts = {
    Key: item.key,
    Size: bytes(item.size),
    Type: item.content_type,
    Modified: item.updated_at,
    Created: item.created_at,
    ETag: item.etag,
    [item.checksum_type === "composite" ? "SHA-256, composite of parts" : "SHA-256"]: item.checksum_sha256 ?? "–",
    "Cache control": item.cache_control ?? "–",
  };
  return (
    <Inspector
      title={visibleName(item.key.split("/").at(-1) || item.key)}
      close={close}
      tile={fileTile(item)}
      actions={
        w.can("object:delete") && (
          <Actions
            label="Object actions"
            items={[
              {
                label: "Delete object",
                icon: "trash",
                danger: true,
                disabled: !online || quarantined,
                reason: quarantined ? reason : undefined,
                run: remove,
              },
            ]}
          />
        )
      }
    >
      <div className="row wrap">
        <Visibility bucket={b} />
        <ObjectState item={item} />
      </div>
      {state && (
        <Notice tone={state.tone} icon={state.icon}>
          {state.message}
        </Notice>
      )}
      {(quarantined || item.moderation_state === "flagged") && (
        <OperatorMessage notice={item.moderation_notice} contest />
      )}
      <div className="row wrap">
        <Button
          variant="primary"
          isDisabled={!online || quarantined}
          icon="import-arrow"
          onPress={() => download(base, item)}
        >
          Download
        </Button>
        <Button icon="link-2" isDisabled={!online || !share} onPress={sign}>
          Signed URL
        </Button>
      </div>
      {reason && <small>{reason}</small>}
      <Tabs className={s.tabs}>
        <TabList aria-label="Object details">
          <Tab id="details">Details</Tab>
          <Tab id="access">Access</Tab>
        </TabList>
        <TabPanel id="details" className="stack">
          {quarantined ? (
            <p>A quarantined object has no preview.</p>
          ) : (
            <Preview
              key={item.etag}
              path={{ org: w.org, project: w.project.id, bucket: b.id }}
              base={base}
              item={item}
            />
          )}
          <dl className={s.facts}>
            <div>
              <dt>Scan</dt>
              <dd>
                {state ? (
                  <ObjectState item={item} />
                ) : item.moderation_state === "clean" ? (
                  "Nothing found"
                ) : (
                  "Not scanned"
                )}
              </dd>
            </div>
            {Object.entries(facts).map(([name, value]) => (
              <div
                key={name}
                data-long={name === "Key" || name === "ETag" || name.startsWith("SHA-256") || undefined}
              >
                <dt>{name}</dt>
                <dd
                  title={
                    name === "Size" && item.size >= 1024 ? item.size.toLocaleString() + " bytes" : undefined
                  }
                >
                  {name === "Modified" || name === "Created" ? (
                    <Time absolute value={value} />
                  ) : (
                    <code>{visibleName(value)}</code>
                  )}
                  {value !== "–" && (
                    <Copy
                      label={"Copy " + name}
                      value={
                        name === "Size"
                          ? String(item.size)
                          : name === "Created" || name === "Modified"
                            ? iso(value)
                            : value
                      }
                    />
                  )}
                </dd>
              </div>
            ))}
          </dl>
          {item.checksum_type === "composite" && (
            <small>This digest covers part checksums. It differs from the file’s SHA-256.</small>
          )}
          <div className="row between">
            <h3>Metadata</h3>
            {w.can("object:write") && (
              <Button variant="quiet" icon="edit-2" isDisabled={!online || quarantined} onPress={edit}>
                Edit metadata
              </Button>
            )}
          </div>
          {Object.keys(item.metadata).length ? (
            <dl className={s.facts}>
              {Object.entries(item.metadata).map(([k, v]) => (
                <div key={k}>
                  <dt>{visibleName(k)}</dt>
                  <dd>
                    <code>{visibleName(v)}</code>
                    <Copy value={v} />
                  </dd>
                </div>
              ))}
            </dl>
          ) : (
            <small>No custom metadata.</small>
          )}
        </TabPanel>
        <TabPanel id="access" className="stack">
          <p>
            {!share
              ? closedLink(quarantined)
              : b.visibility === "private"
                ? "Only authorized requests and valid signed URLs can read this object."
                : unavailable
                  ? "This object has no public link at the moment, because the operator of this instance does not allow public buckets. The link works again when they do."
                  : "Anyone with the object URL can read it. Bucket listings stay private."}
          </p>
          {share && unavailable && <AskOperator />}
          {!share && b.visibility === "public" && <Copy text value={null} label="Copy public URL" />}
          {share && item.public_url && (
            <div className="well stack">
              <code>{item.public_url}</code>
              {state && (
                <div className="stack tight">
                  <ObjectState item={item} />
                  <small>This link may answer 503 until the scan finishes.</small>
                </div>
              )}
              <Copy text value={item.public_url} label="Copy public URL" />
            </div>
          )}
        </TabPanel>
      </Tabs>
      <div className="row tight small">
        <Tile icon="folder-2" tone="blue" />
        <Name value={b.name} />
        <Icon name="arrow-right3" />
        <ObjectState item={item} />
        {!share ? <span>Links closed</span> : unavailable ? <LinksClosed /> : <Visibility bucket={b} />}
      </div>
    </Inspector>
  );
}
type PreviewProps = { item: Stored; base: string; path: Destination["path"] };
function Preview(props: PreviewProps) {
  const [ready, setReady] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setReady(true), 300);
    return () => clearTimeout(timer);
  }, []);
  if (!ready) return <small>Loading preview…</small>;
  return <Content {...props} />;
}
function Content({ item, base, path }: PreviewProps) {
  const [text, set] = useState<string>();
  const [error, fail] = useState(false);
  const type = item.content_type.split(";")[0];
  const source = /^(text\/|application\/(json|xml|javascript)|image\/svg)/.test(type);
  useEffect(() => {
    if (!source || !item.size) return;
    const controller = new AbortController();
    response(base + content(item.key), { signal: controller.signal, headers: { Range: "bytes=0-262143" } })
      .then(async (r) => {
        if (r.status !== 206 && item.size > 262144) {
          await r.body?.cancel();
          throw new Error();
        }
        set((await r.text()).slice(0, 262144));
      })
      .catch(() => {
        if (!controller.signal.aborted) fail(true);
      });
    return () => controller.abort();
  }, [item.key, item.size, base, source]);
  if (!item.size) return <small>Empty file</small>;
  if (error) return <small>Preview unavailable. Download the file to inspect it.</small>;
  if (source)
    return (
      <div className={s.preview}>
        <pre>{text ?? "Loading preview…"}</pre>
        {item.size > 262144 && <small>Showing the first 256 KiB.</small>}
      </div>
    );
  if (/^(image|audio|video)\//.test(type) || type === "application/pdf")
    return <Media path={path} item={item} tile={fileTile(item)} />;
  return (
    <div className="row">
      {fileTile(item)}
      <small>Preview unavailable for this file type.</small>
    </div>
  );
}
export function Sign({ w, b, item, close, base }: Target) {
  const downloadsClosed = useSharing()?.signed_links === false;
  const canUpload = w.can("object:write");
  const [method, set] = useState<"GET" | "PUT">(downloadsClosed && canUpload ? "PUT" : "GET");
  const [expiry, time] = useState("3600");
  const [type, mime] = useState(item.content_type);
  const [size, limit] = useState(String(Math.max(1, item.size)));
  const [result, save] = useState<Schema["PresignedUrl"]>();
  useEffect(() => {
    if (downloadsClosed && canUpload && !result) set("PUT");
  }, [downloadsClosed, canUpload, result]);
  const online = useOnline();
  const mutation = useMutation({
    mutationFn: async () => {
      const { data } = await api.POST(`${endpoint}/presign`, {
        params: { path: { org: w.org, project: w.project.id, bucket: b.id } },
        body: {
          key: item.key,
          method,
          expires_in_seconds: Number(expiry),
          ...(method === "PUT" ? { content_type: type, max_size_bytes: Number(size) } : {}),
        },
      });
      save(data);
    },
    onError: (error) => {
      if (
        error instanceof ApiError &&
        ["object_quarantined", "object_under_review"].includes(error.problem.code)
      )
        void refresh(base);
    },
  });
  const code = mutation.error instanceof ApiError ? mutation.error.problem.code : undefined;
  const quarantined = code === "object_quarantined" || item.moderation_state === "quarantined";
  const closed = quarantined || code === "object_under_review" || item.moderation_state === "flagged";
  return (
    <Panel title="Create signed URL" close={close}>
      <code>{visibleName(item.key)}</code>
      {closed ? (
        <p>
          {quarantined
            ? "This object cannot be shared while it is quarantined."
            : "This object cannot be shared while it is under review."}
        </p>
      ) : result ? (
        <>
          <Notice tone="caution">
            Anyone with this link can {method === "GET" ? "download" : "replace"} this object until{" "}
            <Time absolute value={result.expires_at} />.
          </Notice>
          <div className="well stack">
            <code>{result.url}</code>
            <Copy value={result.url} text label="Copy signed URL" />
          </div>
          {Object.entries(result.headers).map(([k, v]) => (
            <code key={k}>
              {k}: {v}
            </code>
          ))}
        </>
      ) : (
        <Form
          className="stack"
          onSubmit={(e) => {
            e.preventDefault();
            mutation.mutate();
          }}
        >
          {canUpload && (
            <Segments
              label="Method"
              value={method}
              onChange={(v) => {
                mutation.reset();
                set(v as "GET" | "PUT");
              }}
              options={[
                {
                  id: "GET",
                  label: "Download",
                  disabled: downloadsClosed,
                  descriptionId: downloadsClosed ? "download-reason" : undefined,
                },
                { id: "PUT", label: "Upload" },
              ]}
            />
          )}
          {(downloadsClosed || code === "public_exposure_blocked") && (
            <p role="status" id="download-reason">
              The operator of this instance does not allow signed download links at the moment. Members can
              still download this object in Parcel, and signed upload links still work.
            </p>
          )}
          {method === "PUT" && (
            <>
              <Notice tone="caution">This URL allows replacing the current object.</Notice>
              <Field label="Required content type" isRequired value={type} onChange={mime} />
              <Field
                label="Maximum size in bytes"
                inputMode="numeric"
                pattern="[1-9][0-9]*"
                isRequired
                value={size}
                onChange={limit}
              />
            </>
          )}
          <Choose
            label="Expires in"
            value={expiry}
            onChange={time}
            options={[
              { id: "900", label: "15 minutes" },
              { id: "3600", label: "1 hour" },
              { id: "86400", label: "24 hours" },
              { id: "604800", label: "7 days" },
            ]}
          />
          {code !== "public_exposure_blocked" && <Failure error={mutation.error} />}
          <div className="actions">
            <Button onPress={close}>Cancel</Button>
            <Button
              type="submit"
              variant="primary"
              pending={mutation.isPending}
              isDisabled={!online || (downloadsClosed && method === "GET")}
            >
              Create signed URL
            </Button>
          </div>
        </Form>
      )}
      {closed ? (
        <div className="actions">
          <Button onPress={close}>Close</Button>
        </div>
      ) : (
        result && (
          <Button variant="primary" onPress={close}>
            Done
          </Button>
        )
      )}
    </Panel>
  );
}
export function Edit({ w, b, item, close }: Target) {
  const [type, mime] = useState(item.content_type);
  const [cache, control] = useState(item.cache_control ?? "");
  const [entries, set] = useState(() =>
    Object.entries(item.metadata).map(([key, value]) => ({ key, value, id: idempotencyKey() })),
  );
  const duplicate = new Set(entries.map((e) => e.key)).size !== entries.length;
  const online = useOnline();
  const job = useMutation({
    mutationFn: async () => {
      await api.PATCH(`${endpoint}/objects/metadata`, {
        params: { path: { org: w.org, project: w.project.id, bucket: b.id }, query: { key: item.key } },
        body: {
          content_type: type,
          cache_control: cache || null,
          metadata: Object.fromEntries(entries.map(({ key, value }) => [key, value])),
        },
      });
      await refresh(w.base + "/buckets");
      close();
    },
  });
  return (
    <Panel title="Edit metadata" close={close} locked={job.isPending}>
      <code>{visibleName(item.key)}</code>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        <Field label="Content type" value={type} onChange={mime} isRequired maxLength={255} />
        <Field label="Cache control" value={cache} onChange={control} maxLength={255} />
        <div className="row between">
          <h3>Custom metadata</h3>
          <Button
            variant="quiet"
            icon="add"
            onPress={() => set([...entries, { key: "", value: "", id: idempotencyKey() }])}
            isDisabled={entries.length >= 32}
          >
            Add field
          </Button>
        </div>
        {entries.map(({ key, value, id }, i) => (
          <div className="row" key={id}>
            <Field
              label="Key"
              isRequired
              maxLength={64}
              pattern="(?:[a-z0-9_]|-)+"
              value={key}
              onChange={(k) => set(entries.with(i, { key: k, value, id }))}
            />
            <Field
              label="Value"
              maxLength={1024}
              value={value}
              onChange={(v) => set(entries.with(i, { key, value: v, id }))}
            />
            <Button
              tip="Remove field"
              icon="minus"
              variant="quiet"
              onPress={() => set(entries.toSpliced(i, 1))}
            />
          </div>
        ))}
        {duplicate && <Notice>Use a different key for each field.</Notice>}
        <Failure error={job.error} />
        <div className="actions">
          <Button onPress={close}>Cancel</Button>
          <Button type="submit" variant="primary" pending={job.isPending} isDisabled={!online || duplicate}>
            Save changes
          </Button>
        </div>
      </Form>
    </Panel>
  );
}
