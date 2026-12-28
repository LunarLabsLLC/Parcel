import { useState } from "react";
import { useBlocker } from "@tanstack/react-router";
import { Button, Check, Copy, Panel } from "@parcel/ui";
import { download } from "../../api/download";
import s from "./Security.module.css";

export function Codes({ codes, done }: { codes: string[]; done: () => void }) {
  const [saved, set] = useState(false);
  const text = codes.join("\n");
  useBlocker({
    enableBeforeUnload: true,
    shouldBlockFn: () =>
      !saved &&
      !window.confirm("Leave without storing these recovery codes? You won’t be able to see them again."),
  });
  return (
    <Panel locked silent title="Save your recovery codes" close={done}>
      <p>Each code signs you in once, if you lose your phone or your passkey. They cannot be shown again.</p>
      <ul className={s.codes}>
        {codes.map((code) => (
          <li key={code}>
            <code>{code}</code>
          </li>
        ))}
      </ul>
      <div className="row wrap">
        <Copy text label="Copy codes" value={text} />
        <Button icon="import-arrow" onPress={() => download("parcel-recovery-codes.txt", text)}>
          Download as .txt
        </Button>
      </div>
      <div className="row wrap between">
        <Check isSelected={saved} onChange={set}>
          I have stored the codes.
        </Check>
        <Button variant="primary" isDisabled={!saved} onPress={done}>
          Done
        </Button>
      </div>
    </Panel>
  );
}
