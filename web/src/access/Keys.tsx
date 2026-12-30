import { Button, Choose, Check, Copy, Notice, Panel, Status, date, useMedia, visibleName } from "@parcel/ui";
import { LeaveSecret } from "../shell/Submit";
import { useState, type ReactNode } from "react";
import { download } from "../api/download";
import { api, refresh, type Schema } from "../api/client";
import type { Workspace } from "../shell/location";
import { Confirm } from "../shell/List";
import s from "./Access.module.css";
type Key = Schema["ApiKey"];
const day = 86400000;
type Lifetime = Pick<Key, "expires_at" | "created_at" | "last_used_at" | "revoked_at">;
function keyStatus(k: Partial<Lifetime>) {
  const remaining = k.expires_at ? (Date.parse(k.expires_at) - Date.now()) / day : Infinity;
  if (k.revoked_at) return "Revoked";
  if (remaining <= 0) return "Expired";
  if (remaining <= 14) return "Expiring";
  const used = k.last_used_at ?? k.created_at;
  return used && Date.now() - Date.parse(used) > 90 * day ? "Unused" : "Active";
}
export function PreviousSecret({
  item,
  warning = false,
}: {
  item?: Partial<Lifetime & Pick<Key, "previous_secret_expires_at">>;
  warning?: boolean;
}) {
  const until = item?.previous_secret_expires_at;
  if (!until || Date.parse(until) <= Date.now()) return null;
  const status = keyStatus(item);
  if (status === "Revoked" || status === "Expired") return null;
  const time = date(until, true);
  return warning ? (
    <Notice tone="caution">
      A secret from the last rotation still works, until {time}. Rotating now ends it at once, with every URL
      that was signed with it.
    </Notice>
  ) : (
    <small>The old secret works until {time}.</small>
  );
}
export function KeyStatus({ item }: { item: Lifetime }) {
  const status = keyStatus(item);
  if (status === "Active") return <Status tone="success">{status}</Status>;
  if (status === "Expiring" || status === "Unused") return <Status tone="caution">{status}</Status>;
  return <Status>{status}</Status>;
}
export const expiry = [
  { id: "30", label: "30 days" },
  { id: "90", label: "90 days" },
  { id: "365", label: "One year" },
  { id: "none", label: "No expiry" },
];

export function RevokeKey({ w, selected, close }: { w: Workspace; selected: Key; close: () => void }) {
  const endpoint = "/orgs/" + w.org + "/api-keys";
  return (
    <Confirm
      close={close}
      title={`Revoke API key “${visibleName(selected.name)}”?`}
      action="Revoke key"
      run={async () => {
        await api.DELETE("/orgs/{org}/api-keys/{api_key_id}", {
          params: { path: { org: w.org, api_key_id: selected.id } },
        });
        await refresh(endpoint);
      }}
    >
      <p>
        The key and its old secret stop working at once, and so does every URL that was signed with them. This
        cannot be undone.{" "}
        {selected.last_used_at
          ? "Last used " + date(selected.last_used_at, true) + "."
          : "This key has never been used."}
      </p>
    </Confirm>
  );
}
export function Grace({
  grace,
  set,
  expires,
}: {
  grace: string;
  set: (v: string) => void;
  expires: string | null;
}) {
  const until = Math.min(expires ? Date.parse(expires) : Infinity, Date.now() + Number(grace) * 1000);
  return (
    <>
      <Choose
        label="Keep the old key working"
        value={grace}
        onChange={set}
        options={[
          { id: "0", label: "Not at all" },
          { id: "3600", label: "1 hour" },
          { id: "86400", label: "1 day" },
          { id: "604800", label: "7 days" },
        ]}
      />
      <p>
        The old key stops working{" "}
        {grace === "0" ? "at once" : "on " + date(new Date(until).toISOString(), true)}, and so does every URL
        that was signed with it.
      </p>
    </>
  );
}
export function Reveal({
  token,
  done,
  file,
  command,
  rotated,
  passwordStep,
  children,
  service,
}: {
  children?: ReactNode;
  service?: "API key" | "S3 access key";
  passwordStep?: string;
  token?: string;
  done: () => void;
  file?: { name: string; content: string };
  command?: string;
  rotated?: boolean;
}) {
  const [visible, show] = useState(false);
  const [saved, set] = useState(false);
  const phone = useMedia("(max-width: 39.9375rem)");
  const device = file || command || rotated || service;
  const noun = service ? "secret" : device ? "key" : "token";
  return (
    <Panel
      silent
      locked
      title={device ? "Save this now. It cannot be shown again." : "Copy this token now"}
      close={done}
    >
      {!device && <Notice tone="caution">It cannot be shown again.</Notice>}
      {rotated && <p>Put it into the tool’s set-up, or set the device up again.</p>}
      {file && (
        <div className="stack">
          <Button icon="import-arrow" onPress={() => download(file.name, file.content)}>
            Download {file.name}
          </Button>
          <Notice tone="caution">This file contains the key. Keep it like a password.</Notice>
        </div>
      )}
      {children}
      {token && file && <small>Key, for your own script</small>}
      {token && (
        <div className="row well wrap">
          <code className="grow">{visible ? token : "••••••••••••••••"}</code>
          <Button variant="quiet" onPress={() => show(!visible)}>
            {visible ? "Hide" : "Show"}
          </Button>
          <Copy label={"Copy " + noun} value={token} />
        </div>
      )}
      {command && (
        <div className={"row well " + s.command}>
          <pre>
            <code>{command}</code>
          </pre>
          <Copy text={!phone} label="Copy command" value={command} />
        </div>
      )}
      {passwordStep && (
        <Notice tone="caution">
          {passwordStep} Every link from this device opens with the same password.
        </Notice>
      )}
      {!file && !command && !service && (
        <Button icon="import-arrow" onPress={() => download("parcel.env", "PARCEL_API_KEY=" + token + "\n")}>
          Download as .env
        </Button>
      )}
      <Check isSelected={saved} onChange={set}>
        I have stored the {file ? "file" : noun}.
      </Check>
      <div className="actions">
        <Button isDisabled={!saved} variant="primary" onPress={done}>
          Done
        </Button>
      </div>
      <LeaveSecret saved={saved} />
    </Panel>
  );
}
