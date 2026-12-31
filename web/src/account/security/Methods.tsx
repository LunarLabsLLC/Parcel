import { useState } from "react";
import { Actions, Button, Field, Form, Notice, Panel, Status, Time, date, visibleName } from "@parcel/ui";
import { ApiError, api, refresh, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { Authenticator } from "./Authenticator";
import { Passkeys } from "./Passkeys";
import { passkey } from "../../auth/steps/passkey";
import { signIn, twoStepSignIn } from "../../auth/steps/Terms";
import Recent from "../../auth/steps/Recent";
import { loginDestination } from "../../auth/destination";
import { usePage } from "../../shell/location";
import { device } from "./device";
import { requiredBy, sessions, signInMethods } from "./description";
import { Codes } from "./Codes";
import type { Removal } from "./Events";
import s from "./Security.module.css";
import table from "../../auth/providers/Methods.module.css";

type Key = Schema["Passkey"];
type Dialog =
  | { kind: "app"; setup: Schema["AuthenticatorAppSetup"] }
  | { kind: "remove"; key?: Key }
  | { kind: "name" | "rename"; key: Key }
  | { kind: "renew" }
  | { kind: "codes"; codes: string[]; key?: Key };
type Change = Exclude<Dialog, { kind: "codes" }> | { kind: "setup" | "add" };

export function Methods({
  state,
  user,
  providers,
  message,
  renew,
  closed,
}: {
  state: Schema["TwoStepSignIn"];
  user: Schema["User"];
  providers: string[];
  message: (value: string | Removal) => void;
  renew: boolean;
  closed: () => void;
}) {
  const { authenticator_app: app, passkeys: keys, recovery_codes: codes } = state;
  const { go, search } = usePage();
  const online = useOnline();
  const usable = keys.some((k) => k.usable);
  const password = !!user.password_changed_at;
  const required = requiredBy(state.required_by);
  const [dialog, set] = useState<Dialog>();
  const [result, remember] = useState("");
  const [turnedOn, mark] = useState(false);
  const [recent, ask] = useState<number>();
  const target = loginDestination(search.get("return"), location.origin);
  const active: Dialog | undefined = dialog ?? (renew ? { kind: "renew" } : undefined);
  const remove = active?.kind === "remove" ? active : undefined;
  const last = !!remove && (remove.key ? !app && keys.length === 1 : !keys.length);
  const after = signInMethods(
    password,
    providers,
    !!remove?.key && !!app,
    keys.some((k) => k.usable && k.id !== remove?.key?.id),
  );
  const removalReason = (key?: Key) => {
    if (key ? key.can_remove : app?.can_remove) return;
    if (required && (key ? !app && !keys.some((k) => k.id !== key.id && k.usable) : !usable))
      return { id: "required-by" };
    return {
      id: "only-method-" + (key?.id ?? "app"),
      text: "This is your only way to sign in. Add another one first.",
    };
  };
  const appReason = app && removalReason();
  function open(next?: Dialog) {
    job.reset();
    set(next);
    closed();
    message("");
  }
  function finish(text: string | Removal) {
    job.reset();
    set(undefined);
    closed();
    message(text);
    mark(false);
    if (target && turnedOn) void go(target, true);
  }
  const job = useSingleMutation({
    mutationFn: async ({ change, value }: { change: Change; value?: string }) => {
      switch (change.kind) {
        case "setup": {
          const setup = (await api.POST("/me/two-step/authenticator-app")).data!;
          set({ kind: "app", setup });
          return;
        }
        case "app":
        case "add": {
          const { browser, system } = device(navigator.userAgent);
          const name =
            [system, browser].filter(Boolean).join(" · ") || "Passkey, " + date(new Date().toISOString());
          const data =
            change.kind === "app"
              ? (await api.POST("/me/two-step/authenticator-app/confirm", { body: { code: value! } })).data!
              : (await api.POST("/me/passkeys", { body: { name, credential: await passkey(true) } })).data!;
          const key = "passkey" in data ? (data as Schema["PasskeyAdded"]).passkey : undefined;
          const text =
            (data.recovery_codes
              ? "Two-step sign-in is on."
              : key
                ? "Passkey added."
                : app
                  ? "Authenticator app replaced."
                  : "Authenticator app added.") + sessions(data.ended_sessions);
          mark(!!data.recovery_codes);
          remember(text);
          if (data.recovery_codes) set({ kind: "codes", codes: data.recovery_codes, key });
          else if (key) set({ kind: "name", key });
          else finish(text);
          break;
        }
        case "renew": {
          const data = (await api.POST("/me/two-step/recovery-codes")).data!;
          remember("New recovery codes created.");
          set({ kind: "codes", codes: data.recovery_codes });
          closed();
          break;
        }
        case "remove": {
          const data = change.key
            ? (
                await api.DELETE("/me/passkeys/{passkey_id}", {
                  params: { path: { passkey_id: change.key.id } },
                })
              ).data!
            : (await api.DELETE("/me/two-step/authenticator-app")).data!;
          finish({
            passkey: change.key && visibleName(change.key.name),
            last,
            ended: data.ended_sessions,
          });
          break;
        }
        case "name":
        case "rename": {
          await api.PATCH("/me/passkeys/{passkey_id}", {
            params: { path: { passkey_id: change.key.id } },
            body: { name: value! },
          });
          finish(change.kind === "name" ? result : "Passkey renamed.");
          break;
        }
      }
      await refresh("/me");
    },
    onError: (error) => {
      const refused = error instanceof ApiError ? error.problem : undefined;
      const code = refused?.code;
      if (code === "recent_sign_in_required") ask(refused?.sign_in_max_age_minutes ?? 60);
      if (code === "passkeys_unavailable") void refresh("/me/two-step");
    },
  });
  const busy = job.isPending;
  const disabled = busy || !online;
  const dismissRecent = () => {
    ask(undefined);
    job.reset();
  };
  const change = (change: Change, value?: string) => {
    message("");
    job.mutate({ change, value });
  };
  const close = () => (active?.kind === "name" ? finish(result) : open());
  const adding = job.variables?.change.kind === "add";
  const how = signInMethods(password, providers, !!app, usable);
  const none = state.on && !usable && !app;
  const setup = (
    <Button isDisabled={disabled} pending={busy && !adding} onPress={() => change({ kind: "setup" })}>
      Set up an authenticator app
    </Button>
  );
  const cancel = (
    <Button isDisabled={busy} onPress={close}>
      Cancel
    </Button>
  );
  const error = <Failure error={job.error} />;
  return (
    <>
      <section className={"stack " + table.group}>
        <div className="stack tight">
          <div className="row wrap">
            <h2>Two-step sign-in</h2>
            {state.on ? <Status tone="success">On</Status> : <Status>Off</Status>}
          </div>
          {how && !none && <p className="small">You sign in with {how}.</p>}
          {required && (
            <p id="required-by" className="small muted">
              {required} {twoStepSignIn}. You cannot turn it off while you are a member.
            </p>
          )}
        </div>
        {none ? (
          <Notice tone={codes?.left ? "caution" : "danger"}>
            <div className="stack">
              <p>
                None of your methods works here at the moment. You can sign in with a recovery code only, and{" "}
                {codes?.left ? (
                  codes.left + " of " + codes.total + " are left."
                ) : (
                  <>
                    none is left. Only the operator of {location.host} can reset your {signIn}. Write to them.
                  </>
                )}
              </p>
              <div>{setup}</div>
            </div>
          </Notice>
        ) : app ? (
          <div className={s.method}>
            <strong>Authenticator app</strong>
            <span>
              Added <Time day value={app.added_at} /> ·{" "}
              {app.last_used_at ? (
                <>
                  last used <Time value={app.last_used_at} inline />
                </>
              ) : (
                "never used"
              )}
            </span>
            <Actions
              label="Actions for authenticator app"
              items={[
                { label: "Replace", icon: "refresh-arrow", disabled, run: () => change({ kind: "setup" }) },
                {
                  label: "Remove",
                  icon: "trash",
                  disabled: disabled || !app.can_remove,
                  descriptionId: appReason?.id,
                  danger: true,
                  run: () => open({ kind: "remove" }),
                },
              ]}
            />
            {appReason?.text && <small id={appReason.id}>{appReason.text}</small>}
          </div>
        ) : (
          <div>{setup}</div>
        )}
        {!active && !adding && error}
        {codes && (
          <div className={s.method}>
            <strong>Recovery codes</strong>
            <span>
              {codes.left === 0 ? (
                <Status tone="danger">None left</Status>
              ) : codes.left <= 3 ? (
                <Status tone="caution">
                  {codes.left} of {codes.total} left
                </Status>
              ) : (
                codes.left + " of " + codes.total + " left"
              )}{" "}
              · created <Time day value={codes.created_at} />
            </span>
            <Button
              size="sm"
              variant={!codes.left ? "secondary" : "link"}
              isDisabled={disabled}
              onPress={() => open({ kind: "renew" })}
            >
              Create new codes
            </Button>
          </div>
        )}
      </section>
      <Passkeys
        admin={user.instance_admin}
        keys={keys}
        disabled={disabled}
        adding={busy && adding}
        error={adding && !recent ? job.error : null}
        add={() => change({ kind: "add" })}
        open={open}
        reason={removalReason}
      />
      {active?.kind === "app" && (
        <Authenticator
          setup={active.setup}
          replace={!!app}
          busy={busy}
          error={job.error}
          clear={job.reset}
          restart={() => change({ kind: "setup" })}
          confirm={(code) => change(active, code)}
          close={close}
        />
      )}
      {active?.kind === "codes" && (
        <Codes
          codes={active.codes}
          done={() => (active.key ? open({ kind: "name", key: active.key }) : finish(result))}
        />
      )}
      {(active?.kind === "name" || active?.kind === "rename") && (
        <Panel
          compact
          title={active.kind === "name" ? "Name this passkey" : "Rename passkey"}
          locked={busy}
          close={close}
        >
          <Form
            className="stack"
            onSubmit={(e) => {
              e.preventDefault();
              change(active, String(new FormData(e.currentTarget).get("name")).trim());
            }}
          >
            <Field
              name="name"
              label="Name"
              autoFocus
              onFocus={(e) => e.target.select()}
              isRequired
              minLength={1}
              maxLength={100}
              defaultValue={active.key.name}
              isReadOnly={busy}
              hint="A name helps you tell your passkeys apart."
            />
            {error}
            <div className="actions">
              <Button isDisabled={busy} onPress={close}>
                {active.kind === "name" ? "Skip" : "Cancel"}
              </Button>
              <Button variant="primary" pending={busy} isDisabled={!online} type="submit">
                Save name
              </Button>
            </div>
          </Form>
        </Panel>
      )}
      {active?.kind === "renew" && codes && (
        <Panel compact title="Create new recovery codes?" locked={busy} close={close}>
          <p>
            {codes.left === 1
              ? "The code you have left stops working."
              : "The " + codes.left + " codes you have left stop working."}
          </p>
          {error}
          <div className="actions">
            {cancel}
            <Button variant="primary" isDisabled={!online} pending={busy} onPress={() => change(active)}>
              Create new codes
            </Button>
          </div>
        </Panel>
      )}
      {remove && (
        <Panel
          compact
          title={
            remove.key
              ? "Remove passkey “" + visibleName(remove.key.name) + "”?"
              : "Remove authenticator app?"
          }
          close={close}
          locked={busy}
        >
          <p>
            {after && "You will sign in with " + after + ". "}Other sessions that used it or added it are
            signed out.
          </p>
          {last && <strong>This turns {twoStepSignIn} off, and your recovery codes stop working.</strong>}
          {error}
          <div className="actions">
            {cancel}
            <Button variant="confirm" isDisabled={!online} pending={busy} onPress={() => change(remove)}>
              Remove
            </Button>
          </div>
        </Panel>
      )}
      {recent && <Recent minutes={recent} user={user} exit={dismissRecent} done={dismissRecent} />}
    </>
  );
}
