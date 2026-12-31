import { expect, test } from "bun:test";
import { api, client, type Schema } from "../../src/api/client";
import { refusal } from "../../src/auth/providers/attempt";

const attempt: Schema["SignInAttempt"] = {
  step: "refused",
  provider: { id: "provider", name: "Dex" },
  reason: "cancelled",
  reported: null,
  may_register: false,
  notice: null,
  second_step: null,
};

test("a cancelled connection does not tell someone that they signed out", () => {
  expect(refusal(attempt, true)).toBe("Not connected. The sign-in at Dex was cancelled.");
  expect(refusal(attempt)).toBe("Sign-in with Dex was cancelled.");
  expect(refusal({ ...attempt, reason: null, step: "none", provider: null })).toContain("Start again");
});

test("a provider outage only suggests another sign-in method when signed out", () => {
  const failed = { ...attempt, reason: "provider_failed" as const };
  expect(refusal(failed, true)).toBe("Dex did not answer. Try again.");
  expect(refusal(failed)).toBe("Dex did not answer. Try again, or sign in another way.");
});

test("the connect step never identifies a different account", () => {
  const other = { ...attempt, reason: "connected_elsewhere" as const, notice: "private" };
  expect(refusal(other, true)).toBe("That Dex sign-in is connected to another Parcel account.");
});

test("a repeated sign-in explains where to sign out when the provider reused a session", () => {
  expect(refusal({ ...attempt, reason: "sign_in_not_recent" })).toBe(
    "Dex did not ask you to sign in again. Sign out of Dex, then try again.",
  );
});

test("changing account in another tab stops password and connection writes", async () => {
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => ({ user: { id: "new" } }) });
  const params = { path: { provider_id: "provider" } };
  try {
    for (const send of [
      () => api.POST("/me/password", { body: { new_password: "unused" } }),
      () => api.POST("/me/providers/{provider_id}/connect", { params }),
      () => api.DELETE("/me/providers/{provider_id}", { params }),
    ]) {
      client.setQueryData(["/me"], { user: { id: "previous" } });
      await expect(send()).rejects.toThrow("account changed");
    }
  } finally {
    client.clear();
  }
});

test("provider returns explain replaced links and signing in as the invited address", () => {
  expect(refusal({ ...attempt, reason: "invitation_invalid" })).toContain("was replaced or revoked");
  expect(refusal({ ...attempt, reason: "invitation_for_another_email" })).toBe(
    "Open your invitation again and sign in with the invited email address.",
  );
});
