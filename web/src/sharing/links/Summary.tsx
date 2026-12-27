import { Button, Copy, Panel, Time, visibleName } from "@parcel/ui";
import { usePage, type Workspace } from "../../shell/location";
import { details, fileName, type Share } from "../model";
import { downloads, Expiration, Label, Owner } from "./Label";

export default function Summary({ link, w, close }: { link: Share; w: Workspace; close: () => void }) {
  const { go } = usePage();
  return (
    <Panel title={visibleName(fileName(link))} close={close}>
      <code>{visibleName(link.key)}</code>
      <div className="row between">
        <code className="grow">{link.url}</code>
        <Copy value={link.url} label="Copy link" />
      </div>
      <div className="row between">
        <small>Status</small>
        <Label link={link} />
      </div>
      <div className="row between">
        <small>Expires</small>
        <Expiration at={link.expires_at} />
      </div>
      <div className="row between">
        <small>Downloads</small>
        {downloads(link)}
      </div>
      <div className="row between">
        <small>Password</small>
        {link.password_protected ? "Set" : "None"}
      </div>
      {w.can("shares.read.all") && (
        <div className="row between">
          <small>Owner</small>
          <Owner link={link} me={w.me.user.id} />
        </div>
      )}
      <div className="row between">
        <small>Created</small>
        <Time absolute value={link.created_at} />
      </div>
      <Button onPress={() => go(details(w, link))}>Open details</Button>
    </Panel>
  );
}
