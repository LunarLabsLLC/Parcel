import { useRef, useEffect } from "react";
import { Button, Copy, Form, Notice, Panel } from "@parcel/ui";
import { ApiError, useOnline, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { Code, codeValue, selectInput } from "../../auth/steps/Code";
import s from "./Security.module.css";

export function Authenticator({
  setup,
  replace,
  busy,
  error,
  clear,
  restart,
  confirm,
  close,
}: {
  setup: Schema["AuthenticatorAppSetup"];
  replace: boolean;
  busy: boolean;
  error: Error | null;
  clear: () => void;
  restart: () => void;
  confirm: (code: string) => void;
  close: () => void;
}) {
  const online = useOnline();
  const form = useRef<HTMLFormElement>(null);
  const issue = error instanceof ApiError ? error.problem : undefined;
  const expired = issue?.code === "setup_stopped";
  const wrong = issue?.status === 422;
  useEffect(() => {
    if (error) selectInput(form.current, "code");
  }, [error]);
  return (
    <Panel
      title={replace ? "Replace your authenticator app" : "Set up an authenticator app"}
      locked={busy}
      close={close}
    >
      {expired ? (
        <>
          <Notice tone="caution">
            <strong>This set-up took too long and was stopped. Start again.</strong>
            <p>
              {replace ? "Your current app still works." : "Nothing was changed."} Scan the new code, and
              delete the old entry in your app.
            </p>
          </Notice>
          <div className="actions">
            <Button isDisabled={busy} onPress={close}>
              Cancel
            </Button>
            <Button autoFocus variant="primary" isDisabled={busy || !online} onPress={restart}>
              Start again
            </Button>
          </div>
        </>
      ) : (
        <>
          {replace && (
            <p>
              For a new phone or a new app. The app you use now works until you enter a code from the new one.
            </p>
          )}
          <div className={s.scan}>
            <div className="stack tight">
              <strong>1. Scan this with your app</strong>
              <img width={256} height={256} src={setup.qr_code} alt="Code to scan for an authenticator app" />
            </div>
            <div className="stack">
              <strong>Or enter the key by hand</strong>
              <div className="row">
                <code>{setup.key.match(/.{1,4}/g)?.join(" ")}</code>
                <Copy label="Copy key" value={setup.key} />
              </div>
              <div className="stack tight">
                <small>Account</small>
                {setup.account}
              </div>
              <div className="stack tight">
                <small>Issuer</small>
                {setup.issuer}
              </div>
            </div>
          </div>
          <Form
            ref={form}
            key={setup.expires_at}
            className="stack"
            onSubmit={(e) => {
              e.preventDefault();
              confirm(codeValue(e.currentTarget));
            }}
          >
            <Code
              setup
              busy={busy}
              error={
                wrong
                  ? "That code did not work. Check that your phone’s clock is right, then enter the next code."
                  : undefined
              }
              clear={() => {
                if (wrong) clear();
              }}
            />
            {!wrong && <Failure error={error} />}
            <div className="actions">
              <Button isDisabled={busy} onPress={close}>
                Cancel
              </Button>
              <Button pending={busy} isDisabled={!online} type="submit" variant="primary">
                {replace ? "Replace" : "Turn on"}
              </Button>
            </div>
          </Form>
        </>
      )}
    </Panel>
  );
}
