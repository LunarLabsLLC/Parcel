import { Fragment } from "react";
import { Actions, Button, Notice, Status, Time, visibleName } from "@parcel/ui";
import { ApiError, useConfig, type Schema } from "../../api/client";
import { supportsPasskeys } from "../../auth/steps/passkey";
import table from "../../auth/providers/Methods.module.css";

type Key = Schema["Passkey"];
export function Passkeys({
  keys,
  admin,
  disabled,
  adding,
  error,
  add,
  open,
  reason,
}: {
  keys: Key[];
  admin: boolean;
  disabled: boolean;
  adding: boolean;
  error: Error | null;
  add: () => void;
  open: (action: { kind: "rename" | "remove"; key: Key }) => void;
  reason: (key: Key) => { id: string; text?: string } | undefined;
}) {
  const enabled = useConfig().data?.passkeys;
  const supported = supportsPasskeys(true);
  const issue = error instanceof ApiError ? error.problem : undefined;
  const unavailable = issue?.code === "passkeys_unavailable";
  const expired = issue?.code === "setup_stopped";
  if (!enabled && !keys.length && !error) return null;
  return (
    <section className={"stack " + table.group}>
      <div className="row between wrap">
        <h2>Passkeys</h2>
        {enabled && (
          <Button isDisabled={disabled || !supported} pending={adding} onPress={add}>
            Add passkey
          </Button>
        )}
      </div>
      {enabled && !supported && <small>This browser cannot create passkeys.</small>}
      {((enabled === false && keys.length > 0) || unavailable) && (
        <Notice tone="caution">
          Passkeys do not work on {location.host} at the moment. Only its operator can change that.
        </Notice>
      )}
      {unavailable && admin && <small>{error?.message}</small>}
      {error &&
        !unavailable &&
        (expired ? (
          <div role="alert">
            <p className="error">This took too long, so no passkey was added. Try again.</p>
            <small>
              Your device may have kept a passkey for {location.host} that does not work. You can delete it in
              the settings of your device.
            </small>
          </div>
        ) : (
          <p className="error" role="alert">
            {issue ? error.message : "No passkey was added."}
          </p>
        ))}
      {keys.length ? (
        <table className={table.methods} aria-label="Passkeys">
          <thead>
            <tr>
              <th>Name</th>
              <th>Created</th>
              <th>Last used</th>
              <th>
                <span className="sr">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {keys.map((k) => {
              const refusal = reason(k);
              const elsewhere = enabled && !k.usable;
              return (
                <Fragment key={k.id}>
                  <tr>
                    <th scope="row">
                      {visibleName(k.name)}
                      {!k.usable && (
                        <small>
                          <Status tone="caution">Cannot be used</Status>
                        </small>
                      )}
                    </th>
                    <td className="wide">
                      <Time day value={k.created_at} />
                    </td>
                    <td className={table.lastUsed}>
                      {k.last_used_at ? (
                        <>
                          <span className="phone">Last used </span>
                          <Time inline value={k.last_used_at} />
                        </>
                      ) : (
                        "Never"
                      )}
                    </td>
                    <td>
                      <Actions
                        label={"Actions for " + visibleName(k.name)}
                        items={[
                          {
                            label: "Rename",
                            icon: "edit-2",
                            disabled,
                            run: () => open({ kind: "rename", key: k }),
                          },
                          {
                            label: "Remove",
                            icon: "trash",
                            danger: true,
                            disabled: disabled || !k.can_remove,
                            descriptionId: refusal?.id,
                            run: () => open({ kind: "remove", key: k }),
                          },
                        ]}
                      />
                    </td>
                  </tr>
                  {(elsewhere || refusal?.text) && (
                    <tr className={table.reason}>
                      <td colSpan={4}>
                        {elsewhere && (
                          <small>
                            Made for another address of this instance. Remove it and add a new one.
                          </small>
                        )}
                        {refusal?.text && <small id={refusal.id}>{refusal.text}</small>}
                      </td>
                    </tr>
                  )}
                </Fragment>
              );
            })}
          </tbody>
        </table>
      ) : enabled ? (
        <p className="small muted">No passkeys added.</p>
      ) : null}
    </section>
  );
}
