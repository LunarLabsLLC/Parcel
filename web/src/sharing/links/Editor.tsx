import { Button, Check, Combo, Field, Form, Notice, Panel, bytes, visibleName } from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import {
  ApiError,
  api,
  buckets,
  refresh,
  useCollection,
  useGet,
  useOnline,
  useSharing,
  useSingleMutation,
  type Bucket,
  type Stored,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import type { Workspace } from "../../shell/location";
import { fileTile, states } from "../../storage/object/State";
import { BucketChoice, Expires, Limit, Password, Submit } from "../Fields";
import { closedReason, expiry, fileName, linkPath, projectPath, shares, type Share } from "../model";
import { useRules, policyErrors, type Rules } from "../rules";
import { Created } from "./Created";
import s from "../../access/Access.module.css";

type Target = { bucket: Bucket; object: Stored };
type Dialog = { w: Workspace; close: () => void };
function Picker({ w, onChange }: { w: Workspace; onChange: (t?: Target) => void }) {
  const list = useCollection(buckets(w.org, w.project.id));
  const [id, choose] = useState("");
  const [prefix, search] = useState("");
  const bucket = list.data?.find((b) => b.id === id) ?? list.data?.[0];
  const objects = useGet(
    w.base + "/buckets/" + bucket?.id + "/objects?prefix=" + encodeURIComponent(prefix),
    (signal) =>
      api.GET("/orgs/{org}/projects/{project}/buckets/{bucket}/objects", {
        params: { path: { ...projectPath(w), bucket: bucket!.id }, query: { prefix, limit: 100 } },
        signal,
      }),
    !!bucket,
  );
  return (
    <Result query={list} inline permission="bucket:read">
      {(items) =>
        bucket ? (
          <div className="stack">
            <BucketChoice
              items={items}
              value={bucket.id}
              onChange={(id) => {
                choose(id);
                search("");
                onChange();
              }}
            />
            <Combo
              key={bucket.id}
              name="object"
              label="Object"
              placeholder="Start typing an object key…"
              empty={objects.isFetching ? "Loading…" : "No matching objects."}
              options={(objects.data?.data ?? []).map((o) => ({ id: o.key, label: visibleName(o.key) }))}
              onInputChange={(v) => {
                search(v);
                if (!objects.data?.data.some((o) => o.key === v)) onChange();
              }}
              onChange={(key) => {
                const object = objects.data?.data.find((o) => o.key === key);
                onChange(object ? { bucket, object } : undefined);
              }}
            />
            <Failure error={objects.error} retry={objects.refetch} permission="object:read" />
          </div>
        ) : (
          <p>
            A link needs an object. <Link to={w.root + "/storage"}>Open Object storage</Link>
          </p>
        )
      }
    </Result>
  );
}

type EditProps = Dialog & { fixed?: Target; link?: Share };
export default function Editor(props: EditProps) {
  const query = useRules(props.w);
  return query.data ||
    (props.link && !props.w.can("shares.create") && !props.w.can("shares.settings.manage")) ? (
    <Edit {...props} rules={query.data} />
  ) : (
    <Panel title={props.link ? "Edit link" : "Create link"} close={props.close}>
      <Result inline query={query} permission="shares.create">
        {() => null}
      </Result>
    </Panel>
  );
}
function Ownership({ w, link }: { w: Workspace; link?: Share }) {
  return link && link.owner?.id !== w.me.user.id ? (
    <Notice tone="info">
      {link.owner ? "This is " + link.owner.name + "’s link." : "This link has no owner any more."} The audit
      log records your change with your name.
    </Notice>
  ) : null;
}
function Edit({ w, close, fixed, link, rules }: EditProps & { rules?: Rules }) {
  const [target, select] = useState(fixed);
  const [expires, setExpires] = useState(link ? "keep" : rules!.initial);
  const [limit, setLimit] = useState(String(link?.max_downloads ?? ""));
  const [sender, setSender] = useState(link?.show_sender ?? false);
  const [preview, setPreview] = useState(!link || !!link.embed);
  const [mode, setMode] = useState<"keep" | "change" | "remove">(
    link?.password_protected ? "keep" : "change",
  );
  const [password, setPassword] = useState("");
  const protectedLink = mode === "keep" || !!password;
  const online = useOnline();
  const closed = useSharing()?.signed_links === false && !link;
  const state = target?.object.moderation_state;
  const blocked = state === "flagged" || state === "quarantined";
  const job = useSingleMutation({
    mutationFn: async () => {
      const body: Schema["UpdateShareRequest"] = {
        ...(expires !== "keep" && { expires_at: expiry(expires) }),
        ...(mode === "remove" ? { password: null } : password ? { password } : {}),
        max_downloads: limit ? Number(limit) : null,
        show_sender: sender,
        embed: protectedLink || !preview ? null : (link?.embed ?? {}),
      };
      if (link)
        return (await api.PATCH(`${shares}/{share_id}`, { params: { path: linkPath(w, link) }, body })).data!;
      return (
        await api.POST(shares, {
          params: { path: projectPath(w) },
          body: {
            ...body,
            visibility: password ? "password" : "public",
            show_sender: sender,
            bucket_id: target!.bucket.id,
            key: target!.object.key,
          },
        })
      ).data!;
    },
    onError: (e) => {
      if (e instanceof ApiError && e.problem.code === "share_policy_violation")
        return refresh(w.base + "/share-settings");
    },
    onSuccess: () => {
      void refresh(w.base + "/shares");
      if (link) close();
    },
  });
  if (job.data && !link) return <Created w={w} link={job.data} close={close} />;
  const problem = job.error instanceof ApiError ? job.error.problem : undefined;
  const policy = policyErrors(problem, w, rules);
  const off = rules?.off && !link;
  const objectError =
    problem?.code === "object_under_review" || problem?.code === "object_quarantined"
      ? job.error?.message
      : problem?.status === 404
        ? "This object no longer exists."
        : undefined;
  return (
    <Panel title={link ? "Edit link" : "Create link"} close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        <Ownership w={w} link={link} />
        {policy && (
          <Notice tone="caution">
            {link ? "Not saved." : "Not created."} The sharing settings of {w.project.name} changed.
          </Notice>
        )}
        {!fixed && !link && (
          <Picker
            w={w}
            onChange={(t) => {
              select(t);
              job.reset();
            }}
          />
        )}
        {link && <code>{visibleName(link.key)}</code>}
        {target && (
          <div className="stack tight">
            <div className="row">
              {fileTile(target.object)}
              <code>{visibleName(target.object.key)}</code> · {bytes(target.object.size)}
            </div>
            <small>
              {target.bucket.name} ·{" "}
              {target.bucket.visibility === "private"
                ? "Private. The link opens this object only. The bucket stays private."
                : "Public"}
            </small>
            {blocked ? (
              <Notice tone={states[state].tone}>{states[state].message}</Notice>
            ) : state === "pending" || state === "error" ? (
              <small>The link opens when the scan finishes.</small>
            ) : null}
          </div>
        )}
        {objectError && <Notice>{objectError}</Notice>}
        <div className={s.pair}>
          <Expires
            value={expires}
            onChange={setExpires}
            rules={rules}
            link={link}
            bucket={target?.bucket.name ?? link?.bucket_name}
            error={policy?.expiry}
          />
          <Limit value={limit} onChange={setLimit} />
        </div>
        {link?.password_protected && (
          <div className="stack tight">
            <div className="row wrap">
              Password · {mode === "remove" ? "Will be removed" : "Set"}
              {mode !== "change" && (
                <Button size="sm" onPress={() => setMode("change")}>
                  Change password
                </Button>
              )}
              {mode === "keep" ? (
                !rules?.required && (
                  <Button size="sm" onPress={() => setMode("remove")}>
                    Remove password
                  </Button>
                )
              ) : (
                <Button
                  size="sm"
                  onPress={() => {
                    setMode("keep");
                    setPassword("");
                  }}
                >
                  Keep password
                </Button>
              )}
            </div>
            <small>A new password closes the link for everyone who opened it with the old one.</small>
          </div>
        )}
        {mode === "change" && (
          <Password
            value={password}
            onChange={setPassword}
            rules={rules}
            change={link?.password_protected}
            error={policy?.password}
          />
        )}
        <div className="stack tight">
          <Check isSelected={sender} onChange={setSender} aria-describedby="sender-hint">
            Show my name on the page
          </Check>
          <small id="sender-hint">Visitors read “shared by {link?.owner?.name ?? w.me.user.name}”.</small>
        </div>
        <PreviewCheck value={preview} change={setPreview} locked={protectedLink} />
        {off ? (
          <Notice>Share links are turned off in {w.project.name}.</Notice>
        ) : policy?.other ? (
          <span className="error">{policy.other}</span>
        ) : problem?.code === "public_exposure_blocked" ? (
          <Notice>Not created. {closedReason}</Notice>
        ) : closed ? (
          <Notice tone="caution">{closedReason}</Notice>
        ) : !objectError && job.error && !problem && !link ? (
          <Notice>
            Parcel got no answer. The link may have been created. Check the list before you try again.
          </Notice>
        ) : (
          !objectError &&
          !policy && (
            <Failure
              error={job.error}
              permission={link ? "shares.update.own" : "shares.create and object:read"}
            />
          )
        )}
        {!online && <Notice tone="caution">Connection lost.</Notice>}
        <span role="status" className="sr">
          {job.isPending && (link ? "Saving link" : "Creating link")}
        </span>
        <Submit
          action={link ? "Save changes" : "Create link"}
          close={close}
          disabled={!online || closed || off || blocked || !!objectError || (!link && !target)}
          pending={job.isPending}
        />
      </Form>
    </Panel>
  );
}

function PreviewCheck({
  value,
  change,
  locked,
}: {
  value: boolean;
  change: (v: boolean) => void;
  locked: boolean;
}) {
  return (
    <div className="stack tight">
      <Check
        isSelected={value && !locked}
        onChange={change}
        isDisabled={locked}
        aria-describedby={locked ? "preview-hint" : undefined}
      >
        Let chat apps show a preview
      </Check>
      {locked && <small id="preview-hint">A link with a password gives chat apps nothing.</small>}
    </div>
  );
}
export function PreviewEditor({ w, link, close }: Dialog & { link: Share }) {
  const [enabled, set] = useState(!!link.embed && !link.password_protected);
  const [title, setTitle] = useState(link.embed?.title ?? "");
  const [description, setDescription] = useState(link.embed?.description ?? "");
  const [color, setColor] = useState(link.embed?.color ?? "");
  const online = useOnline();
  const job = useSingleMutation({
    mutationFn: () =>
      api.PATCH(`${shares}/{share_id}`, {
        params: { path: linkPath(w, link) },
        body: {
          embed: enabled
            ? {
                title: title.trim() || null,
                description: description.trim() || null,
                color: color.toLowerCase() || null,
              }
            : null,
        },
      }),
    onSuccess: () => {
      void refresh(w.base + "/shares");
      close();
    },
  });
  return (
    <Panel title="Edit link preview" close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          job.mutate();
        }}
      >
        <Ownership w={w} link={link} />
        <PreviewCheck value={enabled} change={set} locked={link.password_protected} />
        {enabled && (
          <>
            <Field
              label="Title"
              placeholder={fileName(link)}
              maxLength={200}
              value={title}
              onChange={setTitle}
            />
            <Field label="Description" maxLength={500} value={description} onChange={setDescription} />
            <Field
              label="Colour"
              mono
              value={color}
              onChange={setColor}
              pattern="#[0-9a-fA-F]{6}"
              hint="Six hex digits with a leading #."
            >
              {/^#[0-9a-f]{6}$/i.test(color) && (
                <span
                  style={{ backgroundColor: color, width: "var(--pc-space-4)", height: "var(--pc-space-4)" }}
                />
              )}
            </Field>
          </>
        )}
        <Failure error={job.error} permission="shares.update.own" />
        <Submit
          close={close}
          action="Save changes"
          disabled={!online || link.password_protected}
          pending={job.isPending}
        />
      </Form>
    </Panel>
  );
}
