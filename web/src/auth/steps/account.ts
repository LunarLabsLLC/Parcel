import { api, ApiError, clearSignIn, client, dropAttempt, type Schema } from "../../api/client";

export async function signOut() {
  const prefs = localStorage.getItem("parcel.preferences");
  await Promise.all([
    dropAttempt(),
    api.POST("/auth/logout").catch((error) => {
      if (!(error instanceof ApiError && error.problem.status === 401)) throw error;
    }),
  ]);
  client.clear();
  for (const key of Object.keys(localStorage))
    if (key.startsWith("parcel.last.") || key.startsWith("parcel.view.")) localStorage.removeItem(key);
  if (prefs) localStorage.setItem("parcel.preferences", prefs);
  location.replace("/login");
}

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

export function rememberSignIn(next: string, endOthers?: boolean, expired?: boolean) {
  clearSignIn();
  sessionStorage.setItem("parcel.sign-in", next);
  if (endOthers || expired)
    sessionStorage.setItem("parcel.end-others", expired ? (endOthers ? "end-and-return" : "return") : "end");
}

export const endedOthers = ["ended-others"];
client.setQueryDefaults(endedOthers, { gcTime: Infinity });

export async function signedIn(me: Schema["Me"], target: string, endOthers = false) {
  clearSignIn();
  client.clear();
  client.setQueryData(["/me"], me);
  if (endOthers) client.setQueryData(endedOthers, me.user.id);
  const state = await client.fetchQuery(twoStep).catch(() => null);
  return endOthers || (state && showSecurity(state)) ? "/account/security" : target;
}

export function switched(me: Schema["Me"]) {
  sessionStorage.setItem("parcel.switched", me.user.id);
  window.dispatchEvent(new Event("parcel-forget"));
  client.clear();
  location.replace("/");
}
