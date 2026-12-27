import { useState } from "react";
import {
  byteUnits as units,
  exactUnit,
  Button,
  Check,
  Choose,
  Field,
  Icon,
  Radio,
  RadioGroup,
  Status,
} from "@parcel/ui";
import { display, locked, titles, type Policy, type Setting } from "./model";
import s from "./Policy.module.css";
const flag = "Its links are closed until an administrator decides. Members can still download it.";
const choices = {
  public_exposure: {
    disabled:
      "Nothing leaves this instance without a sign-in. Members keep working with their files and previews in the app. Signed upload links keep working.",
    requires_hash_scanner:
      "A file is shared only after a scanner has compared it with known hashes. ClamAV does not count, because it looks for malware.",
    allowed: "Files are shared as the settings below say.",
  },
  public_without_scan: {
    block: "Public and signed links answer 503 until the object is scanned, also during a scanner outage.",
    allow:
      "Anyone with a link gets the object before it is scanned. Meant for the time a large backlog is being scanned.",
  },
  malware_action: { quarantine: "Nobody can download, replace or delete the object.", flag },
  oversize_action: { flag, allow: "Counts as scanned with nothing found." },
};
export type Change = <K extends Setting>(key: K, value: Policy[K]) => void;
type Inputs = { edit: Change; p: Policy; disabled: boolean; error?: (key: Setting) => string | undefined };
export function Options({ name, edit, p, disabled, error }: { name: keyof typeof choices } & Inputs) {
  const limit = p.public_exposure_limit;
  return (
    <div className="stack tight">
      {name !== "public_exposure" && <b>{titles[name]}</b>}
      <RadioGroup
        aria-label={titles[name]}
        className={s.choice}
        data-public={name === "public_exposure" || undefined}
        isDisabled={disabled}
        value={p[name]}
        onChange={(value) => edit(name, value as Policy[typeof name])}
      >
        {Object.entries(choices[name]).map(([id, hint]) => {
          const blocked = name === "public_exposure" && locked(id as Policy["public_exposure"], limit);
          return (
            <Radio
              value={id}
              key={id}
              isDisabled={blocked}
              aria-label={display(name, id as Policy[typeof name])}
            >
              <span className="stack tight grow">
                <b>{display(name, id as Policy[typeof name])}</b>
                <small>{hint}</small>
              </span>
              {blocked && (
                <small className="row tight">
                  <Icon name="lock" />
                  Locked
                </small>
              )}
            </Radio>
          );
        })}
      </RadioGroup>
      {error?.(name) && (
        <p role="alert" className="error">
          {error(name)}
        </p>
      )}
      {name === "public_exposure" &&
        (limit == null ? (
          <small>
            No limit is set. To lock a value against this page, set <code>PARCEL_PUBLIC_EXPOSURE</code> in the
            server’s configuration.
          </small>
        ) : limit === "allowed" ? (
          <small>
            <code>PARCEL_PUBLIC_EXPOSURE</code> is <code>allowed</code>, so nothing is locked.
          </small>
        ) : (
          <div className={"row small muted " + s.lock}>
            <Icon name="lock" />
            <p>
              Locked by the server’s configuration. <code>PARCEL_PUBLIC_EXPOSURE</code> is{" "}
              <code>{limit}</code>.{" "}
              {limit === "disabled"
                ? "Public sharing cannot be turned on from this page."
                : "That is the loosest value this instance allows. This page can only choose something stricter."}{" "}
              To loosen it, change the variable and restart Parcel.
            </p>
          </div>
        ))}
      {name === "public_without_scan" && p.public_exposure !== "allowed" && (
        <small>
          No effect now.{" "}
          {p.public_exposure === "disabled"
            ? "Public sharing is off."
            : "This setting counts only while public sharing is set to Without a hash check."}
        </small>
      )}
    </div>
  );
}
function Types({
  name,
  p,
  edit,
  disabled,
  error,
}: Inputs & { name: "allowed_content_types" | "blocked_content_types" }) {
  const list = p[name];
  const [text, set] = useState("");
  const [problem, fail] = useState("");
  function add(input: string) {
    const next = new Set(list);
    const invalid = [];
    for (const item of input.split(/[,\s]+/).filter(Boolean)) {
      if (next.has(item)) continue;
      if (
        item.length > 255 ||
        !/^[a-z0-9][a-z0-9!#$&^_.+-]*\/(\*|[a-z0-9][a-z0-9!#$&^_.+-]*)$/.test(item) ||
        next.size >= 200
      )
        invalid.push(item);
      else next.add(item);
    }
    edit(name, [...next]);
    set(invalid.join(", "));
    fail(
      invalid.length
        ? next.size >= 200
          ? "This list holds up to 200 types."
          : "Use a media type such as image/png or image/*."
        : "",
    );
  }
  return (
    <div className="stack tight">
      <b>{titles[name]}</b>
      <div className="row wrap">
        {!list.length && <small>{name === "allowed_content_types" ? "Any type" : "None"}</small>}
        {list.map((t) => (
          <Button
            size="sm"
            key={t}
            isDisabled={disabled}
            aria-label={"Remove " + t}
            onPress={() =>
              edit(
                name,
                list.filter((v) => v !== t),
              )
            }
          >
            <code>{t}</code>
            <Icon name="close" />
          </Button>
        ))}
        <form
          className={"row " + s.addType}
          onSubmit={(e) => {
            e.preventDefault();
            add(text);
          }}
          onPaste={(e) => {
            const input = e.clipboardData.getData("text");
            if (/[,\s]/.test(input)) {
              e.preventDefault();
              add(input);
            }
          }}
        >
          <div className="grow">
            <Field
              mono
              label={titles[name]}
              hiddenLabel
              placeholder="Add a type…"
              value={text}
              onChange={(v) => {
                set(v);
                fail("");
              }}
              isDisabled={disabled}
              error={problem || error?.(name)}
            />
          </div>
          <Button type="submit" isDisabled={disabled || !text.trim()}>
            Add
          </Button>
        </form>
      </div>
      <small>
        {name === "allowed_content_types"
          ? "When this list is not empty, an upload must declare one of these types."
          : "Refused when the declared type matches, or when the first 512 bytes look like this type."}
      </small>
    </div>
  );
}
export function Uploads(props: Inputs) {
  const { edit, p, disabled, error } = props;
  const size = p.max_object_bytes;
  const [unit, setUnit] = useState(() => (size ? exactUnit(size) : 2));
  return (
    <section className="stack">
      <h3>Uploads</h3>
      <Types name="allowed_content_types" {...props} />
      <Types name="blocked_content_types" {...props} />
      {p.allowed_content_types
        .filter((v) => p.blocked_content_types.includes(v))
        .map((v) => (
          <Status key={v} tone="caution">
            {v} is in both lists. Blocked wins.
          </Status>
        ))}
      <div className="stack tight">
        <b>Largest object</b>
        <div className="row wrap">
          <div className={s.number}>
            <Field
              hiddenLabel
              label="Largest object"
              inputMode="numeric"
              value={size ? String(size / 1024 ** unit) : ""}
              isDisabled={disabled || size === null}
              onChange={(v) => {
                const bytes = Number(v) * 1024 ** unit;
                if (/^\d*$/.test(v) && Number.isSafeInteger(bytes)) edit("max_object_bytes", bytes);
              }}
            />
          </div>
          <Choose
            disabled={disabled || size === null}
            hiddenLabel
            label="Unit"
            value={units[unit]}
            options={units.map((id) => ({ id, label: id }))}
            onChange={(v) => {
              if (disabled || size === null) return;
              const next = units.indexOf(v);
              const bytes = size * 1024 ** (next - unit);
              if (!Number.isSafeInteger(bytes)) return;
              edit("max_object_bytes", bytes);
              setUnit(next);
            }}
          />
          {size !== null && <small>{size.toLocaleString()} bytes</small>}
          <Check
            isDisabled={disabled}
            isSelected={size === null}
            onChange={(v) => edit("max_object_bytes", v ? null : 1024 ** unit)}
          >
            No limit
          </Check>
        </div>
        {error?.("max_object_bytes") && (
          <span role="alert" className="error">
            {error("max_object_bytes")}
          </span>
        )}
        <small>For every upload on this instance.</small>
      </div>
      <small>A type check stops mistakes and simple abuse. It does not stop a disguised file.</small>
    </section>
  );
}
