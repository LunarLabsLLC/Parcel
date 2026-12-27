import { Button, Check, Choose, Field, Icon, Notice, Segments, date } from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import { useEffect, useId, useState, useRef } from "react";
import type { Bucket, Schema } from "../api/client";
import { closedReason, expiry } from "./model";
import { datePatterns, period, periods, type Rules } from "./rules";
import s from "../access/Access.module.css";
export function Source({ rules, field }: { rules: Rules; field: string }) {
  const to = rules.href(field);
  return to ? <Link to={to}>{rules.source(field)}</Link> : <>{rules.source(field)}</>;
}
type Input = { value: string; onChange: (value: string) => void };
export function Expires({
  value,
  onChange,
  rules,
  bucket,
  link,
  tool = false,
  editingKey,
  organization,
  label = "Expires",
  error,
}: Input & {
  rules?: Rules;
  bucket?: string;
  link?: Schema["Share"];
  tool?: boolean;
  editingKey?: boolean;
  organization?: boolean;
  label?: string;
  error?: string;
}) {
  const custom = value !== "never" && value !== "keep" && value !== "follow" && !/^\d+$/.test(value);
  const now = Date.now();
  const at = value === "keep" ? link?.expires_at : expiry(value, now);
  const latest = (link ? Date.parse(link.created_at) : now) + (rules?.limit ?? 0) * 1000;
  const options = rules ? periods(rules, (latest - now) / 1000) : [];
  const tooLate =
    value !== "keep" &&
    value !== "follow" &&
    !!rules?.limit &&
    (value === "never" || (!!at && Date.parse(at) > latest));
  return (
    <div className="stack tight">
      <div className="stack">
        <Choose
          label={label}
          value={custom ? "date" : value}
          onChange={(v) => onChange(v === "date" ? "" : v)}
          options={[
            ...(tool
              ? [
                  {
                    id: "follow",
                    label: organization
                      ? "Follow each project"
                      : "Follow the project · " +
                        (rules?.default_expires_in_seconds
                          ? period(rules?.default_expires_in_seconds)
                          : "Never") +
                        " now",
                  },
                ]
              : []),
            ...(link ? [{ id: "keep", label: "Keep current expiry" }] : []),
            ...options,
            ...(!tool ? [{ id: "date", label: "On a date" }] : []),
            ...(rules && !rules.limit ? [{ id: "never", label: "Never" }] : []),
          ]}
        />
        {custom && (
          <Field
            label="Date and time (UTC)"
            type="datetime-local"
            isRequired
            value={value}
            onChange={onChange}
            validate={() =>
              !at || Date.parse(at) <= Date.now()
                ? "Choose a future date and time."
                : tooLate
                  ? "Later than " +
                    rules?.level +
                    " allows. The latest is " +
                    date(new Date(latest).toISOString(), true) +
                    "."
                  : null
            }
          />
        )}
      </div>
      {tool ? (
        !editingKey && <small>Expiry does not delete the object.</small>
      ) : at ? (
        <small>
          Stops working on {date(at, true)}. The object stays in {bucket || "its bucket"}.
        </small>
      ) : (
        !custom && <small>This link works until someone revokes it.</small>
      )}
      {!!rules?.limit && (
        <small>
          {link ? (
            <>
              The latest is {date(new Date(latest).toISOString(), true)}: {period(rules.limit)} after this
              link was created.
            </>
          ) : (
            <>
              <Source
                rules={rules}
                field={rules.locked ? "default_expires_in_seconds" : "max_expires_in_seconds"}
              />{" "}
              allows at most {period(rules.limit)}.
            </>
          )}
        </small>
      )}
      {error && <span className="error">{error}</span>}
    </div>
  );
}
export function Limit({ value, onChange }: Input) {
  return (
    <Field
      label="Download limit (optional)"
      value={value}
      onChange={onChange}
      inputMode="numeric"
      pattern="[1-9][0-9]*"
      validate={(v) => (v && !Number.isSafeInteger(Number(v)) ? "Enter a whole number from 1." : null)}
      hint="Showing the file counts as a download. A link with a limit opens as a download page, and a chat app gets no picture."
    />
  );
}
export function Password({
  value,
  onChange,
  rules,
  change,
  error,
}: Input & { rules?: Rules; change?: boolean; error?: string }) {
  const [skip, set] = useState(false);
  const container = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (error) {
      const field = container.current?.querySelector("input");
      field?.focus();
      field?.scrollIntoView({ block: "center" });
    }
  }, [error]);
  const optional = !change && !rules?.required && rules?.visibility === "password";
  const required = change || rules?.required || (optional && !skip);
  return (
    <div className="stack tight" ref={container}>
      <Field
        error={value ? undefined : error}
        type="password"
        autoComplete="new-password"
        label={required ? "Password" : "Password (optional)"}
        isRequired={required}
        value={value}
        isDisabled={optional && skip}
        onChange={onChange}
        validate={(v) =>
          v && Array.from(v).length < 8
            ? "Use at least 8 characters."
            : new TextEncoder().encode(v).length > 256
              ? "Use at most 256 bytes."
              : null
        }
        hint="Parcel cannot show it again. Send it apart from the link."
      />
      {value && !change && (
        <small>
          While this link is active, signed URLs that download this object stop working. They would open it
          without the password.
        </small>
      )}
      {rules?.required && (
        <small className="row">
          <Icon name="lock" />
          <span>
            Required by{" "}
            <Source rules={rules} field={rules.require_password ? "require_password" : "visibility"} />.
          </span>
        </small>
      )}
      {optional && (
        <Check
          isSelected={skip}
          onChange={(v) => {
            set(v);
            if (v) onChange("");
          }}
        >
          Create without a password
        </Check>
      )}
    </div>
  );
}
export function BucketChoice({
  items,
  value,
  onChange,
  label = "Bucket",
}: Input & { items: Bucket[]; label?: string }) {
  return (
    <Choose
      label={label}
      value={value}
      onChange={onChange}
      options={items.map((b) => ({
        id: b.id,
        label: b.name + " · " + (b.visibility === "private" ? "Private" : "Public"),
      }))}
    />
  );
}
function Locked({ label, value, level }: { label: string; value: string; level: React.ReactNode }) {
  return (
    <div className="stack tight">
      <small>{label}</small>
      <div className="row wrap small">
        {value}
        <small className="row">
          <Icon name="lock" />
          <span>Set by {level}.</span>
        </small>
      </div>
    </div>
  );
}
export function useUploadFields(rules: Rules, closed: boolean, tool?: string, snippet = false) {
  const [name, setName] = useState<string>(tool ? "follow" : rules.naming);
  const [folder, setFolder] = useState(rules.folder);
  const [pattern, setPattern] = useState<string>(rules.date_pattern);
  const [destination, setDestination] = useState(tool ? "follow" : "other");
  const [after, setAfter] = useState("follow");

  const [link, setLink] = useState(!closed && rules.visibility !== "members");
  const createLink =
    (tool ? (after === "follow" ? rules.visibility !== "members" : after !== "members") : link) &&
    !closed &&
    !rules.off;
  const inherited = rules.locked || destination === "follow";
  const afterUpload =
    closed || rules.off ? "members" : rules.required && after === "public" ? "password" : after;
  const options = {
    naming: (rules.locked || name === "follow" ? undefined : name) as Schema["ShareNaming"] | undefined,
    folder: inherited ? undefined : destination === "top" ? "" : folder.trim(),
    date_pattern: (inherited ? undefined : destination === "top" ? "none" : pattern) as
      | Schema["ShareDatePattern"]
      | undefined,
  };
  const reason = useId();
  const folderFields = !rules.locked && destination === "other" && (
    <div className={s.pair}>
      <Field label="Folder (optional)" value={folder} onChange={setFolder} mono />
      <Choose
        label="Date folder (UTC)"
        value={pattern}
        onChange={setPattern}
        options={datePatterns.map((id) => ({
          id,
          label: id === "none" ? "None" : id,
        }))}
      />
    </div>
  );
  const fields = (
    <>
      {rules.locked ? (
        <>
          <Locked
            label="File names"
            value={rules.naming === "random" ? "Random" : "Keep the name"}
            level={<Source rules={rules} field="members_may_override" />}
          />
          <Locked
            label="Folder"
            value={[rules.folder || "Top of bucket", rules.date_pattern === "none" ? "" : rules.date_pattern]
              .filter(Boolean)
              .join(" / ")}
            level={<Source rules={rules} field="members_may_override" />}
          />
        </>
      ) : (
        <>
          {tool ? (
            <Choose
              label="File names"
              value={name}
              onChange={setName}
              options={[
                {
                  id: "follow",
                  label:
                    "Follow the project · " +
                    (rules.naming === "random" ? "Random" : "Keep the name") +
                    " now",
                },
                { id: "random", label: "Random" },
                { id: "original", label: "Keep the name" },
              ]}
            />
          ) : (
            !snippet && (
              <div className="row wrap between">
                <span className="small">File names</span>
                <Segments
                  label="File names"
                  value={name}
                  onChange={setName}
                  options={[
                    { id: "random", label: "Random" },
                    { id: "original", label: "Keep the name" },
                  ]}
                />
              </div>
            )
          )}
          {tool && (
            <Choose
              label="Folder"
              value={destination}
              onChange={setDestination}
              options={[
                {
                  id: "follow",
                  label:
                    "Follow the project · " +
                    (rules.folder || "Top of bucket") +
                    (rules.date_pattern === "none" ? "" : " / " + rules.date_pattern),
                },
                { id: "top", label: "The top of the bucket" },
                { id: "other", label: "Another folder" },
              ]}
            />
          )}
          {tool && folderFields}
        </>
      )}
      <div className="stack tight">
        {tool && rules.off ? (
          <Locked
            label="After upload"
            value="A private file"
            level={<Source rules={rules} field="visibility" />}
          />
        ) : tool ? (
          <Choose
            label="After upload"
            disabled={closed}
            value={afterUpload}
            onChange={setAfter}
            options={[
              {
                id: "follow",
                label:
                  "Follow the project · " +
                  (rules.visibility === "members" ? "a private file" : "a share link") +
                  " now",
              },
              ...(!closed
                ? [
                    ...(!rules.required ? [{ id: "public", label: "A share link" }] : []),
                    { id: "password", label: "A share link with a password" },
                  ]
                : []),
              { id: "members", label: "A private file" },
            ]}
          />
        ) : (
          <Check
            isSelected={createLink}
            onChange={setLink}
            isDisabled={closed || rules.off}
            aria-describedby={closed || rules.off ? reason : undefined}
          >
            Create a share link
          </Check>
        )}
        {(closed || (rules.off && !tool)) && (
          <small id={reason}>
            {rules.off
              ? "Share links are turned off by " + rules.source("visibility") + "."
              : tool
                ? "While share links are closed, an upload that asks for a link is refused and stores nothing."
                : closedReason}
          </small>
        )}
      </div>
    </>
  );
  return {
    fields,
    folderFields,
    options,
    afterUpload,
    createLink,
    original: (options.naming ?? rules.naming) === "original",
  };
}
export function ClosedNotice() {
  return (
    <div id="sharing-closed">
      <Notice tone="caution">
        Share links are closed. {closedReason} Visitors read that the file is not available.
      </Notice>
    </div>
  );
}
export function Submit({
  close,
  action,
  pending,
  disabled,
}: {
  close: () => void;
  action: string;
  pending?: boolean;
  disabled?: boolean;
}) {
  return (
    <div className="actions">
      <Button isDisabled={pending} onPress={close}>
        Cancel
      </Button>
      <Button type="submit" variant="primary" pending={pending} isDisabled={disabled}>
        {action}
      </Button>
    </div>
  );
}
