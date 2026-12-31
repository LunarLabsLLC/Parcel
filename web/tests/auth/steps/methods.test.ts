import { expect, test } from "bun:test";
import { device, deviceName } from "../../../src/account/security/device";
import {
  newestNotice,
  sessionAdvice,
  sessions,
  signInMethods,
  requiredBy,
} from "../../../src/account/security/description";
import { showSecurity } from "../../../src/auth/steps/account";
import type { Schema } from "../../../src/api/client";

test("only recognized device names reach the security notice", () => {
  expect(device("Firefox/99 (Linux) <unsafe>")).toEqual({ browser: "Firefox", system: "Linux" });
  expect(device("Mozilla/5.0 (Windows NT 10.0) Chrome/111.0 Safari/537.36 Edg/111.0")).toEqual({
    browser: "Edge",
    system: "Windows",
  });
  expect(device("Sign in now at example.org")).toEqual({ browser: undefined, system: undefined });
});
test("session rows only name a recognized browser and system together", () => {
  expect(deviceName("Firefox/99 (Linux) <unsafe>")).toBe("Firefox on Linux");
  for (const agent of ["", "Macintosh", "Chrome/100", "<unsafe>"])
    expect(deviceName(agent)).toBe("An unknown browser");
});
test("session counts and sign-in methods describe the remaining choices", () => {
  expect(sessions(0)).toBe("");
  expect(sessions(1)).toBe(" 1 other session was signed out.");
  expect(sessions(2)).toBe(" 2 other sessions were signed out.");
  expect(signInMethods(false, [], false, true)).toBe("a passkey alone");
  expect(signInMethods(true, [], false, true)).toBe("a passkey alone");
  expect(signInMethods(true, [], true, true)).toBe("your password and a code, or with a passkey alone");
  expect(signInMethods(false, ["Dex"], true, false)).toBe("Dex and a code");
  expect(requiredBy([{ id: "1", name: "Acme", slug: "acme" }])).toStartWith("Acme requires");
});
test("only a pending notice or a recovery sign-in changes the sign-in destination", () => {
  const state: Schema["TwoStepSignIn"] = {
    on: false,
    passkeys: [],
    authenticator_app: null,
    required_by: [],
    recovery_codes: null,
    used_recovery_code: false,
    wrong_codes: null,
    reset_at: "2026-12-26T10:00:00Z",
    reset_by: "administrator",
    sessions_ended_at: null,
    notice_pending: false,
  };
  expect(showSecurity(state)).toBe(false);
  state.notice_pending = true;
  expect(showSecurity(state)).toBe(true);
  state.notice_pending = false;
  state.wrong_codes = { at: "2026-12-26T12:00:00Z", ip: null, user_agent: "" };
  expect(showSecurity(state)).toBe(false);
  state.used_recovery_code = true;
  expect(showSecurity(state)).toBe(true);
});

test("acknowledgements preserve the newest timestamp including fractions of a millisecond", () => {
  const reset = "2026-12-26T12:00:00.123456Z";
  const wrong = "2026-12-26T12:00:00.123457Z";
  expect(newestNotice(null)).toBeUndefined();
  expect(newestNotice(reset)).toBe(reset);
  expect(newestNotice(null, wrong)).toBe(wrong);
  expect(newestNotice(reset, wrong)).toBe(wrong);
  expect(newestNotice(wrong, reset)).toBe(wrong);
  expect(newestNotice(reset, "2026-12-26T12:00:00.123Z")).toBe(reset);
  expect(newestNotice(reset, "2026-12-26T11:00:00-02:00")).toBe("2026-12-26T11:00:00-02:00");
  const ended = "2026-12-26T12:00:00.123458Z";
  expect(newestNotice(null, undefined, ended)).toBe(ended);
  expect(newestNotice(reset, wrong, ended)).toBe(ended);
  expect(newestNotice(ended, wrong, reset)).toBe(ended);
  expect(newestNotice(reset, ended, wrong)).toBe(ended);
  expect(newestNotice(reset, wrong, null)).toBe(wrong);
});

test("sign-out advice names only available sign-in groups", () => {
  const full = sessionAdvice(true, true, true, true);
  expect(full).toContain("passkey, authenticator app or sign-in provider");
  expect(full).toEndWith("Then change your password, and revoke any key that you did not create.");
  expect(sessionAdvice(false, false, false, false)).toBe(
    "If someone else may have been signed in as you, remove any authenticator app on this page that you did not add.",
  );
  expect(sessionAdvice(false, false, true, true)).toEndWith("Then revoke any key that you did not create.");
});
