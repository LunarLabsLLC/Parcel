import { useState, type ComponentProps, type ReactNode } from "react";
import { Button, Check, Copy, type Panel } from "@parcel/ui";
import { LeaveSecret } from "./Submit";
import s from "./Reveal.module.css";

export function Reveal({
  panel: Sheet,
  title,
  url,
  copy,
  facts,
  children,
  done,
  restoreFocus,
}: {
  panel: typeof Panel;
  restoreFocus?: ComponentProps<typeof Panel>["restoreFocus"];
  title: ReactNode;
  url: string;
  copy: string;
  facts: ReactNode;
  children: ReactNode;
  done: () => void;
}) {
  const [copied, setCopied] = useState(false);
  const [shown, show] = useState(false);
  return (
    <Sheet
      locked
      silent
      restoreFocus={restoreFocus}
      title={title}
      close={done}
      descriptionId="link-description"
    >
      <p id="link-description">Copy this link now. It cannot be shown again.</p>
      <div className={s.secret}>
        <span id="link-label">Link</span>
        <output aria-labelledby="link-label" aria-live="off">
          {shown ? (
            url
          ) : (
            <>
              <span aria-hidden="true">
                {url.split("#")[0]}#<span className="term">••••••••</span>
              </span>
              <span className="sr">Hidden</span>
            </>
          )}
        </output>
        <Button size="sm" variant="quiet" aria-pressed={shown} onPress={() => show(!shown)}>
          {shown ? "Hide" : "Show"}
        </Button>
        <Copy value={url} label={copy} />
        {facts}
      </div>
      {children}
      <div className="actions">
        <Check style={{ marginInlineEnd: "auto" }} isSelected={copied} onChange={setCopied}>
          I have copied the link.
        </Check>
        <Button isDisabled={!copied} variant="primary" onPress={done}>
          Done
        </Button>
      </div>
      <LeaveSecret saved={false} link />
    </Sheet>
  );
}
