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
};

test("a cancelled connection does not tell someone that they signed out", () => {
  expect(refusal(attempt, true)).toBe("Not connected. The sign-in at Dex was cancelled.");
  expect(refusal(attempt)).toBe("Sign-in with Dex was cancelled.");
  expect(refusal({ ...attempt, reason: null, step: "none", provider: null })).toContain("Start again");
});

test("the connect step never identifies a different account", () => {
  const other = { ...attempt, reason: "connected_elsewhere" as const, notice: "private" };
  expect(refusal(other, true)).toBe("That Dex sign-in is connected to another Parcel account.");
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
