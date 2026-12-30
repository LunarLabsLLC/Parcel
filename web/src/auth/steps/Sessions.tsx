import { useId } from "react";
import { useIsMutating } from "@tanstack/react-query";
import { Check, Notice } from "@parcel/ui/core";
import { signIn } from "./Terms";
import s from "../Stage.module.css";

export type Choice = [boolean, (value: boolean) => void];

const label = "Sign out all other sessions";

export function useSigningIn() {
  return useIsMutating({ mutationKey: ["login"] }) > 0;
}

export function SessionChoice({ choice }: { choice: Choice }) {
  const id = useId();
  const busy = useSigningIn();
  return (
    <div className={s.choice}>
      <Check
        isSelected={choice[0]}
        onChange={choice[1]}
        isReadOnly={busy}
        aria-label={label}
        aria-describedby={id}
      >
        <span>
          {label}
          <small id={id}>
            Use this if you keep getting signed out, or if someone else may be signed in as you.
          </small>
        </span>
      </Check>
    </div>
  );
}

export function EndingSessions() {
  return (
    <p className={"small muted " + s.ending}>When you are signed in, all other sessions are signed out.</p>
  );
}

export function Stopped({ checked }: { checked: boolean }) {
  return (
    <Notice tone="info">
      <strong>This sign-in was stopped. Start again.</strong>
      {!checked && (
        <p>
          It took too long, or someone who is signed in to your account stopped it. If you did not take long,
          tick “{label}” below. A {signIn} with that box cannot be stopped from another session, and it signs
          them all out.
        </p>
      )}
    </Notice>
  );
}
