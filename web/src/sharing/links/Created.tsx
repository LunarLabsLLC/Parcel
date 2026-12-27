import { Button, Copy, Panel, date } from "@parcel/ui";
import { Link } from "@tanstack/react-router";
import type { Workspace } from "../../shell/location";
import { type Share, details } from "../model";
import { Label } from "./Label";
export function Created({
  w,
  link,
  close,
  uploaded,
}: {
  w: Workspace;
  link: Share;
  close: () => void;
  uploaded?: boolean;
}) {
  return (
    <Panel title="Link created" close={close}>
      <div className="row wrap well">
        <code className="grow">{link.url}</code>
        <Copy text primary autoFocus label="Copy link" value={link.url} />
      </div>
      {uploaded && (
        <code>
          {link.bucket_name} / {link.key}
        </code>
      )}
      <small>
        {link.expires_at ? "Stops working on " + date(link.expires_at, true) : "Never expires"} ·{" "}
        {link.password_protected ? "password set" : "no password"} ·{" "}
        {link.max_downloads ? link.max_downloads + " downloads" : "no download limit"}
      </small>
      {link.reach !== "open" && (
        <div className="row wrap">
          <Label link={link} />
          {link.reach === "awaiting_scan" && "The link opens when the scan finishes."}
        </div>
      )}
      <div className="row between">
        {(w.can("shares.read.own") || w.can("shares.read.all")) && (
          <Link to={details(w, link)}>Open link details</Link>
        )}
        <Button onPress={close}>Done</Button>
      </div>
    </Panel>
  );
}
