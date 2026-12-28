import { api, client, type Schema } from "../../api/client";

export const twoStep = {
  queryKey: ["/me/two-step"],
  queryFn: async ({ signal }: { signal: AbortSignal }) => (await api.GET("/me/two-step", { signal })).data!,
};

const shown = new Map<string, number>();

export function showSecurity(id: string, state: Schema["TwoStepSignIn"]) {
  const latest = Math.max(
    Date.parse(state.wrong_codes?.at ?? "") || 0,
    Date.parse(state.reset_at ?? "") || 0,
  );
  const previous = shown.get(id) ?? 0;
  if (latest > previous) shown.set(id, latest);
  return state.used_recovery_code || latest > previous;
}

export async function signedIn(me: Schema["Me"], target: string) {
  client.clear();
  client.setQueryData(["/me"], me);
  const state = await client.fetchQuery(twoStep).catch(() => null);
  return state && showSecurity(me.user.id, state) ? "/account/security" : target;
}

export function switched(me: Schema["Me"]) {
  sessionStorage.setItem("parcel.switched", me.user.id);
  window.dispatchEvent(new Event("parcel-forget"));
  client.clear();
  location.replace("/");
}
