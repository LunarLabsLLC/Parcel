import { useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import {
  Button,
  Choose,
  Copy,
  Field,
  Form,
  Icon,
  Notice,
  Panel,
  Segments,
  Time,
  visibleName,
} from "@parcel/ui";
import { api, ApiError, refresh, useOnline, useSharing } from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { projectPath, shares, signMethods } from "../../sharing/model";
import { period, policyErrors, useRules, type Rules } from "../../sharing/rules";
import { Source } from "../../sharing/Fields";
import type { Target } from "./Details";

type Props = Target & { createShare: () => void };
export default function Sign(props: Props) {
  const { w, b, close, item } = props;
  const { download } = signMethods(w);
  const rules = useRules(w, false, download, b.id);
  const check = download && (w.can("shares.read.own") || w.can("shares.read.all"));
  const protectedLinks = useQuery({
    queryKey: [w.base + "/shares/password", b.id, item.key],
    enabled: check,
    staleTime: 0,
    queryFn: async ({ signal }) =>
      (
        await api.GET(shares, {
          params: {
            path: projectPath(w),
            query: { bucket_id: b.id, key: item.key, status: "active", password_protected: true, limit: 1 },
          },
          signal,
        })
      ).data!.data.length > 0,
  });
  const content = (policy?: Rules) =>
    check ? (
      <Result inline query={protectedLinks} permission="shares.read.own">
        {(protectedFile) => <Method {...props} policy={policy} protectedFile={protectedFile} />}
      </Result>
    ) : (
      <Method {...props} policy={policy} />
    );
  return (
    <Panel title="Create signed URL" close={close}>
      <code>{visibleName(item.key)}</code>
      {download ? (
        <Result inline query={rules} permission="shares.create">
          {content}
        </Result>
      ) : (
        content()
      )}
    </Panel>
  );
}
function Method({
  w,
  b,
  item,
  base,
  close,
  createShare,
  policy,
  protectedFile,
}: Props & { policy?: Rules; protectedFile?: boolean }) {
  const { download, upload } = signMethods(w);
  const online = useOnline();
  const closed = useSharing()?.signed_links === false;
  const [denied, block] = useState<
    "object_password_protected" | "unprotected_links_off" | "public_exposure_blocked"
  >();
  const protectedObject = protectedFile || denied === "object_password_protected";
  const password = policy?.required || policy?.off || denied === "unprotected_links_off";
  const operator = closed || denied === "public_exposure_blocked";
  const disabled = !!(operator || password || protectedObject);
  const [choice, set] = useState<"GET" | "PUT">(download && !disabled ? "GET" : "PUT");
  const [expiry, time] = useState<number>();
  const [type, mime] = useState(item.content_type);
  const [size, limit] = useState(String(Math.max(1, item.size)));
  const longest = Math.min(604800, policy?.limit || 604800);
  const selected = expiry ?? Math.min(longest, 3600);
  const mutation = useMutation({
    mutationFn: async (method: "GET" | "PUT") =>
      (
        await api.POST("/orgs/{org}/projects/{project}/buckets/{bucket}/presign", {
          params: { path: { ...projectPath(w), bucket: b.id } },
          body: {
            key: item.key,
            method,
            expires_in_seconds: selected,
            ...(method === "PUT" ? { content_type: type, max_size_bytes: Number(size) } : {}),
          },
        })
      ).data!,
    onError: (error) => {
      if (!(error instanceof ApiError)) return;
      const code = error.problem.code;
      if (
        code === "object_password_protected" ||
        code === "unprotected_links_off" ||
        code === "public_exposure_blocked"
      )
        block(code);
      return refresh(base, w.base + "/shares", "/auth/config");
    },
  });
  const problem = mutation.error instanceof ApiError ? mutation.error.problem : undefined;
  const code = problem?.code;
  const off = policy?.require_revocable_links || code === "presigned_links_off";
  const method = mutation.data ? mutation.variables : choice;
  const result = mutation.data;
  const closedReason =
    "The operator of this instance does not allow signed download links at the moment. Members can still download this object in Parcel, and signed upload links still work.";
  const protection =
    "This object has a share link with a password, and a signed URL would open the file without it. Use the share link.";
  const message = (
    <div className="stack tight small muted" id="download-reason">
      {operator &&
        (code === "public_exposure_blocked" ? (
          <Notice tone="caution">Not created. {closedReason}</Notice>
        ) : (
          <p>{closedReason}</p>
        ))}
      {code === "unprotected_links_off" ? (
        <Notice tone="caution">
          Not created. {w.project.name} allows no link that opens a file without a password now, and a signed
          URL cannot ask for one.
        </Notice>
      ) : (
        password && (
          <p>
            {w.project.name} allows no link that opens a file without a password, and a signed URL cannot ask
            for one. Create a share link instead. Signed upload URLs still work.
          </p>
        )
      )}
      {protectedObject &&
        (code === "object_password_protected" ? (
          <Notice tone="caution">Not created. {protection}</Notice>
        ) : (
          <p>{protection}</p>
        ))}
    </div>
  );
  if (result)
    return (
      <>
        <Notice tone="caution">
          Anyone with this link can {method === "GET" ? "download" : "replace"} this object until{" "}
          <Time absolute value={result.expires_at} />.
        </Notice>
        <div className="well stack">
          <code>{result.url}</code>
        </div>
        {Object.entries(result.headers).map(([k, v]) => (
          <code key={k}>
            {k}: {v}
          </code>
        ))}

        <small>It can stop earlier when the sharing settings change.</small>
        <div className="actions">
          <Button onPress={close}>Done</Button>
          <Copy value={result.url} text primary autoFocus label="Copy signed URL" />
        </div>
      </>
    );
  if (off || (disabled && !upload) || code === "object_quarantined" || code === "object_under_review")
    return (
      <>
        {code === "presigned_links_off" && (
          <Notice tone="caution">Not created. Signed URLs are not allowed in {w.project.name} now.</Notice>
        )}
        {off ? (
          <div className="row small" style={{ alignItems: "start" }}>
            <Icon name="lock" />
            <p>
              Signed URLs are not allowed in {w.project.name}. A signed URL cannot be revoked one by one.{" "}
              {policy && (
                <>
                  Set by <Source rules={policy} field="require_revocable_links" />.
                </>
              )}
            </p>
          </div>
        ) : disabled ? (
          message
        ) : (
          <Failure error={mutation.error} />
        )}
        <div className="actions">
          <Button onPress={close}>Close</Button>
          {off && download && !policy?.off && !operator && <Button onPress={createShare}>Create link</Button>}
        </div>
      </>
    );
  const rejected = code === "share_policy_violation";
  const invalid = selected > longest;
  const expiryError = rejected
    ? (policyErrors(problem, w, policy)?.expiry ?? problem?.detail ?? "Choose a shorter expiry.")
    : undefined;
  const unavailable = !online || invalid || (method === "GET" ? disabled || !download : !upload);
  return (
    <Form
      className="stack"
      onSubmit={(e) => {
        e.preventDefault();
        if (!unavailable && !mutation.isPending) {
          time(selected);
          mutation.mutate(method);
        }
      }}
    >
      {download && upload ? (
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
              disabled,
              descriptionId: disabled ? "download-reason" : undefined,
            },
            { id: "PUT", label: "Upload" },
          ]}
        />
      ) : (
        <b>{download ? "Download" : "Upload"}</b>
      )}
      {disabled && message}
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

      <div className="stack tight">
        <Choose
          label="Expires"
          placeholder="Choose a lifetime"
          error={expiryError}
          value={invalid ? "" : String(selected)}
          onChange={(v) => {
            mutation.reset();
            time(Number(v));
          }}
          options={[...new Set([900, 3600, 86400, longest])]
            .filter((v) => v <= longest)
            .map((v) => ({
              id: String(v),
              label: v === 86400 ? "24 hours" : period(v)!,
            }))}
        />
        {!rejected && longest < 604800 && (
          <small>
            {w.project.name} allows at most {period(longest)}.
          </small>
        )}
      </div>
      {!rejected &&
        !["object_password_protected", "unprotected_links_off", "public_exposure_blocked"].includes(
          code ?? "",
        ) && (
          <Failure error={mutation.error} permission={method === "PUT" ? "object:write" : "shares.create"} />
        )}
      <div className="actions">
        <Button onPress={close}>Cancel</Button>
        <Button type="submit" variant="primary" pending={mutation.isPending} isDisabled={unavailable}>
          Create signed URL
        </Button>
      </div>
    </Form>
  );
}
