import { facts } from "../../quotas/limits";
import { useReached } from "../../quotas/Reached";
import { Button, Copy, Field, Form, Name, Notice, Panel, bytes, useMedia } from "@parcel/ui";
import { Link, useBlocker } from "@tanstack/react-router";
import { useEffect, useState, useSyncExternalStore } from "react";
import { buckets, useCollection, useConfig, useOnline, type Bucket } from "../../api/client";
import { Result } from "../../api/Feedback";
import type { Workspace } from "../../shell/location";
import { fileTile } from "../../storage/object/State";
import { JobRow } from "../../transfers/Dock";
import { create, finished } from "../../transfers/queue";
import { useTransfers } from "../../transfers/Transfers";
import { MiB, type Job } from "../../transfers/upload";
import { BucketChoice, Expires, Password, Submit, useUploadFields } from "../Fields";
import { Created } from "../links/Created";
import { duration, projectPath, pasted, type Draft, type UploadOptions } from "../model";
import pair from "../../access/Access.module.css";
import { dated, policyErrors, useRules, type Rules } from "../rules";
import { randomName } from "./upload";
import s from "./Quick.module.css";

type Props = { w: Workspace; draft: Draft; close: () => void; pick: () => void; closed: boolean };
export default function Quick(props: Props) {
  const [paste, set] = useState<Draft>();
  const draft = paste ?? props.draft;
  const rules = useRules(props.w);
  const coarse = useMedia("(pointer: coarse)");
  useEffect(() => {
    if (draft.kind !== "paste") return;
    function receive(e: ClipboardEvent) {
      e.preventDefault();
      set(pasted(e.clipboardData));
    }
    document.addEventListener("paste", receive);
    return () => document.removeEventListener("paste", receive);
  }, [draft.kind]);
  if (draft.kind === "paste")
    return (
      <Panel title="Share from the clipboard" close={props.close}>
        {coarse ? (
          <Field label="Paste a picture, a file or text into the field." placeholder="Paste here" autoFocus />
        ) : (
          <p>
            Press {/Mac|iPhone|iPad/.test(navigator.platform) ? "⌘" : "Ctrl"} V to paste a picture, a file or
            text.
          </p>
        )}
        {draft.empty && (
          <Notice tone="caution">
            The clipboard holds nothing Parcel can share. Paste a picture, a file or text.
          </Notice>
        )}
        <div>
          <Button
            variant="link"
            onPress={() => {
              set(undefined);
              props.pick();
            }}
          >
            Use Upload files
          </Button>
        </div>
      </Panel>
    );
  return rules.data ? (
    <Compose {...props} draft={draft} rules={rules.data} />
  ) : (
    <Panel title="Quick share" close={props.close}>
      <Result query={rules} inline permission="shares.create">
        {() => null}
      </Result>
    </Panel>
  );
}
function kind(file: File) {
  const [type, subtype] = file.type.split("/");
  return type === "image"
    ? subtype.split("+")[0].toUpperCase() + " image"
    : file.type === "text/plain"
      ? "Plain text"
      : file.type || "File";
}
function Picture({ file }: { file: File }) {
  const [url, set] = useState("");
  const [broken, fail] = useState(false);
  useEffect(() => {
    const url = URL.createObjectURL(file);
    set(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);
  return !broken && url ? (
    <img alt="" className={s.image} src={url} onError={() => fail(true)} />
  ) : (
    fileTile({ content_type: file.type }, "xl")
  );
}
function Compose({ w, draft, close, closed, rules }: Props & { rules: Rules }) {
  const snippet = draft.kind === "snippet";
  const [files, change] = useState(draft.files ?? []);
  const [text, write] = useState(draft.text ?? "");
  const [name, rename] = useState(files[0]?.name ?? "");
  const {
    fields,
    folderFields,
    original,
    createLink,
    options: settings,
  } = useUploadFields(rules, closed, undefined, snippet);
  const [expires, setExpires] = useState(rules.initial);
  const folder = settings.folder ?? rules.folder;
  const pattern = settings.date_pattern ?? rules.date_pattern;
  const prefix = [folder, dated(pattern)].filter(Boolean).join("/");
  const destinationPath = [folder, pattern === "none" ? "" : pattern].filter(Boolean).join("/");
  const [password, setPassword] = useState("");
  const [bucketId, choose] = useState(rules.default_bucket_id);
  const [changing, setChanging] = useState(false);
  const [refusal, setRefusal] = useState<ReturnType<typeof policyErrors>>();
  const [batch, start] = useState<Job[]>();
  const list = useCollection(buckets(w.org, w.project.id));
  const bucket = list.data?.find((b) => b.id === bucketId);
  const online = useOnline();
  const queue = useTransfers();
  const config = useConfig();
  const max = config.data?.max_upload_bytes ?? 16 * MiB;
  const total = snippet ? new Blob([text]).size : files.reduce((sum, f) => sum + f.size, 0);
  const wrongBucket = !createLink && bucket?.visibility === "public";
  const quota = useReached(w, bucket);
  const used = bucket ? facts(bucket, "bytes").count : 0;
  const over = !!bucket?.quota_bytes && used + total > bucket.quota_bytes;
  const tooLong = snippet && total > max;
  const confirm = () => !snippet || !text || !!batch || window.confirm("Discard this snippet?");
  useBlocker({
    disabled: !snippet || !text || !!batch,
    shouldBlockFn: () => !confirm(),
    enableBeforeUnload: snippet && !!text && !batch,
  });
  const dismiss = () => {
    if (confirm()) close();
  };
  if (batch)
    return (
      <Batch
        w={w}
        batch={batch}
        close={close}
        rules={rules}
        review={(retry) => {
          if (!snippet) {
            change(retry.map((j) => j.file));
            if (files.length !== 1) rename(retry[0].file.name);
          }
          setRefusal(policyErrors(retry.find((j) => j.quick?.policy)?.quick?.policy, w, rules));
          setChanging(false);
          const seconds = duration(expires);
          if (rules.limit && (!seconds || seconds > rules.limit)) setExpires(rules.initial);
          for (const j of retry) if (j.quick) j.quick.password = undefined;
          queue.publish(queue.snapshot().filter((j) => !retry.includes(j)));
          start(undefined);
        }}
      />
    );
  const first = files[0];
  const picture = first?.type.startsWith("image/");
  const title = snippet
    ? "Write a text snippet"
    : draft.clipboard
      ? "Share from the clipboard"
      : files.length === 1
        ? "Share 1 file"
        : "Share " + files.length + " files";
  function submit(bucket: Bucket) {
    const data = snippet ? [new File([text], name || "snippet.txt", { type: "text/plain" })] : files;
    const keep = snippet && !rules.locked ? !!name : original;
    const naming = keep ? "original" : "random";
    const visibility = createLink ? (password ? "password" : "public") : "members";
    const options: UploadOptions = {
      visibility,
      naming,
      folder,
      date_pattern: pattern,
      ...(createLink ? { expires_in_seconds: duration(expires) ?? 0 } : {}),
    };
    const group = Symbol();
    const jobs = data.map((file) => {
      const path = keep ? (data.length === 1 && name ? name : file.name) : randomName(file.name);
      const job = create(
        {
          path: { ...projectPath(w), bucket: bucket.id },
          bucket: bucket.name,
          organization: w.member.organization.name,
          project: w.project.name,
          base: w.base + "/buckets/" + bucket.id,
          buckets: w.base + "/buckets",
          prefix: prefix ? prefix + "/" : "",
          maxBody: max,
        },
        { file, path },
      );
      job.quick = {
        batch: group,
        locked: rules.locked,
        options: { ...options },
        password: createLink ? password : undefined,
        root: w.root,
      };
      return job;
    });
    setPassword("");
    setRefusal(undefined);
    start(jobs);
    queue.push(jobs);
  }
  const destination = (
    <Result inline query={list} permission="bucket:read">
      {(items) =>
        !items.length ? (
          <p>
            Choose where quick shares go.{" "}
            {w.can("bucket:create") && (
              <Link to={w.root + "/storage"} search={{ create: "1" }}>
                Create bucket
              </Link>
            )}
          </p>
        ) : bucket && !changing ? (
          <div className="stack tight">
            <small>Goes to</small>
            <div className={"row between " + s.destination}>
              <span>
                <b>{bucket.name}</b>
                {destinationPath && <code> / {destinationPath}</code>} ·{" "}
                {bucket.visibility === "private" ? "Private" : "Public"}
              </span>
              <Button variant="link" onPress={() => setChanging(true)}>
                Change
              </Button>
            </div>
          </div>
        ) : (
          <div className="stack tight">
            {!bucket && (
              <small>
                Choose where quick shares go.{" "}
                {w.can("shares.settings.manage") && (
                  <Link to={w.root + "/sharing/settings"}>Set a bucket for everyone</Link>
                )}
              </small>
            )}
            <BucketChoice label="Goes to" value={bucket?.id ?? ""} items={items} onChange={choose} />
            {folderFields}
            {bucket && (
              <Button variant="link" onPress={() => setChanging(false)}>
                Done
              </Button>
            )}
            <small>For this upload only. The default bucket is set in the project’s sharing settings.</small>
          </div>
        )
      }
    </Result>
  );
  const keepField = (
    <Field
      label={snippet ? "Name (optional)" : "File name"}
      value={name}
      onChange={rename}
      isRequired={!snippet}
      pattern="[^/]+"
    />
  );
  const durationSeconds = duration(expires);
  const invalidTime =
    createLink &&
    durationSeconds != null &&
    (durationSeconds < 60 || durationSeconds > 315360000 || (!!rules.limit && durationSeconds > rules.limit));
  return (
    <Panel large={snippet} title={title} close={dismiss}>
      <Form
        className={"stack " + s.form}
        onSubmit={(e) => {
          e.preventDefault();
          if (bucket && !quota && !over) submit(bucket);
        }}
      >
        {quota?.notice}
        {snippet ? (
          <>
            <Field
              label="Text"
              rows={16}
              autoFocus={!quota && !refusal?.password}
              isRequired
              value={text}
              onChange={write}
              hint={bytes(total)}
              error={tooLong ? "Too long by " + bytes(total - max) + "." : undefined}
            />
            <div className={pair.pair}>
              {(!rules.locked || original) && keepField}
              {destination}
            </div>
          </>
        ) : (
          <>
            {files.length === 1 ? (
              <div className="row">
                {picture ? <Picture file={first} /> : fileTile({ content_type: first.type }, "xl")}
                <div className="stack tight grow">
                  <b>{draft.clipboard && picture ? "Pasted picture" : first.name}</b>
                  <small>
                    {kind(first)} · {bytes(first.size)}
                  </small>
                </div>
              </div>
            ) : (
              <>
                <table aria-label="Files">
                  <thead>
                    <tr>
                      <th>Name</th>
                      <th>Kind</th>
                      <th>Size</th>
                      <th>
                        <span className="sr">Remove</span>
                      </th>
                    </tr>
                  </thead>
                  <tbody>
                    {files.map((f, i) => (
                      <tr key={f.name + f.size + f.lastModified}>
                        <td>
                          <Name code value={f.name} />
                        </td>
                        <td>{kind(f)}</td>
                        <td>{bytes(f.size)}</td>
                        <td>
                          <Button
                            variant="quiet"
                            tip={"Remove " + f.name}
                            icon="close"
                            onPress={() => {
                              const rest = files.filter((_, index) => index !== i);
                              change(rest);
                              rename(rest[0].name);
                            }}
                          />
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
                <small>
                  {files.length} files · {bytes(total)}
                </small>
              </>
            )}
            {draft.clipboard && (
              <span role="status" className="sr">
                Pasted {files.length} {picture ? "picture" : "file"}
              </span>
            )}
            {destination}
          </>
        )}
        {fields}
        {!snippet && original && files.length === 1 && keepField}
        {createLink && (
          <div className={snippet ? pair.pair : "stack"}>
            <Expires rules={rules} bucket={bucket?.name} value={expires} onChange={setExpires} />
            <Password rules={rules} error={refusal?.password} value={password} onChange={setPassword} />
          </div>
        )}
        {invalidTime && (
          <Notice>Choose an expiry at least a minute from now within the project’s limit.</Notice>
        )}
        {wrongBucket && (
          <Notice>
            Everyone can open the files of a public bucket. Choose a private bucket for a private upload.
          </Notice>
        )}
        {!quota && over && bucket?.quota_bytes && (
          <Notice>
            Bucket quota exceeded. {bytes(used)} of {bytes(bucket.quota_bytes)} used or reserved. This upload
            needs {bytes(total)}.
          </Notice>
        )}
        {!online && <Notice tone="caution">Connection lost.</Notice>}
        <Submit
          action={(snippet ? "Save" : "Upload") + (createLink ? " and create link" : "")}
          close={dismiss}
          tip={quota?.reason}
          disabled={
            !!quota ||
            !bucket ||
            wrongBucket ||
            !online ||
            tooLong ||
            over ||
            invalidTime ||
            (snippet && !text)
          }
        />
      </Form>
    </Panel>
  );
}
function Batch({
  w,
  batch,
  close,
  rules,
  review,
}: {
  w: Workspace;
  batch: Job[];
  close: () => void;
  rules: Rules;
  review: (jobs: Job[]) => void;
}) {
  const queue = useTransfers();
  const jobs = useSyncExternalStore(queue.subscribe, queue.snapshot);
  const rows = batch.filter((j) => jobs.includes(j));
  const links = rows.flatMap((j) => (j.link ? [j.link] : []));
  const complete = rows.every(finished);
  const allShared = links.length > 0 && links.length === rows.length;
  const active = rows.some((j) => ["Queued", "Uploading", "Finishing", "Waiting"].includes(j.state));
  const blocked = rows.find((j) => j.quick?.policy);
  const policy = policyErrors(blocked?.quick?.policy, w, rules);
  const retry = rows.filter((j) => j.quick?.policy || (j.state === "Paused" && !j.upload));
  function done() {
    for (const j of batch) j.seen = true;
    queue.publish();
    close();
  }
  function background() {
    for (const j of rows) if (!finished(j)) j.background = true;
    queue.show(true);
    close();
  }
  if (complete && links.length === 1 && rows.length === 1)
    return <Created w={w} link={links[0]} close={done} uploaded />;
  const saved = rows.filter((j) => j.state === "Done");
  const privateUpload = complete && saved.length > 0 && saved.every((j) => !j.link && !j.linkFailed);
  return (
    <Panel
      title={
        privateUpload
          ? "Uploaded to " + rows[0].bucket
          : active
            ? "Sharing files"
            : allShared
              ? "Links created"
              : links.length
                ? links.length + " of " + rows.length + " shared"
                : "Not shared yet"
      }
      close={complete ? done : active ? background : close}
    >
      {policy && (
        <Notice tone="caution">Not created. The sharing settings of {w.project.name} changed.</Notice>
      )}
      {privateUpload ? (
        <Link
          to={w.root + "/storage/" + rows[0].bucket}
          search={{ object: rows.length === 1 ? rows[0].key : undefined }}
        >
          Open in bucket
        </Link>
      ) : (
        rows.map((j) =>
          j.link ? (
            <div key={j.id} className={s.result}>
              <Name code value={j.key} />
              <code>{new URL(j.link.url).pathname}</code>
              <Copy value={j.link.url} label="Copy link" />
            </div>
          ) : (
            <JobRow key={j.id} j={j} policy={policyErrors(j.quick?.policy, w, rules)} />
          ),
        )
      )}
      <div className="actions">
        {blocked && (
          <Button
            variant={links.length ? "secondary" : "primary"}
            isDisabled={rows.some((j) => !!j.controller)}
            onPress={() => review(retry)}
          >
            Change and try again
          </Button>
        )}
        {links.length > 1 && (
          <Copy
            value={links.map((l) => l.url).join("\n")}
            label="Copy all links"
            primary={allShared}
            text
            autoFocus
          />
        )}
        {complete ? (
          <Button variant={privateUpload ? "primary" : "secondary"} onPress={done}>
            Done
          </Button>
        ) : (
          <Button onPress={active ? background : close}>
            {active ? "Continue in the background" : "Close"}
          </Button>
        )}
      </div>
    </Panel>
  );
}
