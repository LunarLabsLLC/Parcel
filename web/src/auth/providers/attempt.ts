import { useQuery } from "@tanstack/react-query";
import { lazyRouteComponent } from "@tanstack/react-router";
import { api, dropAttempt, useGet, type Schema } from "../../api/client";

export const Continue = lazyRouteComponent(() => import("./Continue"));

export function useProviders(enabled = true) {
  return useGet("/me/providers", (signal) => api.GET("/me/providers", { signal }), enabled);
}

export function useAttempt(enabled = true) {
  return useQuery({
    queryKey: ["/auth/attempt"],
    enabled,
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const { data } = await api.GET("/auth/attempt", { signal });
      if (data?.step === "refused" || data?.step === "connected") await dropAttempt(signal);
      return data!;
    },
  });
}

export const wrongInvitationEmail = "Open your invitation again and sign in with the invited email address.";
export const deadInvitation =
  "It has expired, was replaced or revoked, or was already used. Ask whoever sent it for a new one.";

export function refusal(attempt: Schema["SignInAttempt"], connecting = false) {
  const name = attempt.provider?.name ?? "the provider";
  if (!attempt.reason) return "This sign-in was stopped. Start again.";
  return {
    cancelled: connecting
      ? `Not connected. The sign-in at ${name} was cancelled.`
      : `Sign-in with ${name} was cancelled.`,
    provider_failed: connecting
      ? `${name} did not answer. Try again.`
      : `${name} did not answer. Try again, or sign in another way.`,
    email_unverified: `Verify your email address at ${name} and try again.`,
    account_disabled: "This account is disabled. You cannot sign in.",
    connected_elsewhere: `That ${name} sign-in is connected to another Parcel account.`,
    already_connected: `This account is already connected to another sign-in at ${name}.`,
    signed_out: "Your session ended. Sign in and try again.",
    sign_in_not_recent: `${name} did not ask you to sign in again. Sign out of ${name}, then try again.`,
    invitation_invalid: "This invitation does not work. " + deadInvitation,
    invitation_for_another_email: wrongInvitationEmail,
  }[attempt.reason];
}
