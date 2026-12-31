import { date } from "@parcel/ui/core";
import { newestNotice } from "../../account/security/description";
import type { Schema } from "../../api/client";
import { recoveryMessage } from "./account";

export function sessionToast(
  state: Schema["TwoStepSignIn"] | null | undefined,
  endOthers: boolean,
  recovery = false,
  expired = true,
) {
  const messages = [];
  if (endOthers) messages.push("All other sessions are signed out.");
  const ended = state?.sessions_ended_at;
  if (
    expired &&
    state?.notice_pending &&
    ended &&
    ended === newestNotice(state.reset_at, state.wrong_codes?.at, ended)
  )
    messages.push(
      "An administrator signed you out everywhere on " +
        date(ended, true).replaceAll(" ", "\u00a0") +
        ". Sign-in and security has more.",
    );
  else if (endOthers) messages.push("Sessions, in your account, says what to check next.");
  if (recovery && state?.recovery_codes) messages.push(recoveryMessage(state.recovery_codes));
  if (messages.length) window.dispatchEvent(new CustomEvent("parcel-toast", { detail: messages.join(" ") }));
}
