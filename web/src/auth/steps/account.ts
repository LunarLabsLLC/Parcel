import { api, client, type Schema } from "../../api/client";

export const twoStep = {
  queryKey: ["/me/two-step"],
  queryFn: async ({ signal }: { signal: AbortSignal }) => (await api.GET("/me/two-step", { signal })).data!,
};

export function showSecurity(state: Schema["TwoStepSignIn"]) {
  return state.notice_pending || state.used_recovery_code;
}

export function recoveryMessage(codes: NonNullable<Schema["TwoStepSignIn"]["recovery_codes"]>) {
  return "You signed in with a recovery code. " + codes.left + " of " + codes.total + " are left.";
}

export async function signedIn(me: Schema["Me"], target: string) {
  client.clear();
  client.setQueryData(["/me"], me);
  const state = await client.fetchQuery(twoStep).catch(() => null);
  return state && showSecurity(state) ? "/account/security" : target;
}

export function switched(me: Schema["Me"]) {
  sessionStorage.setItem("parcel.switched", me.user.id);
  window.dispatchEvent(new Event("parcel-forget"));
  client.clear();
  location.replace("/");
}
