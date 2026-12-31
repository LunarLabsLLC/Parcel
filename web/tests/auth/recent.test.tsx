import { afterEach, beforeEach, expect, test } from "bun:test";
import { QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterContextProvider,
} from "@tanstack/react-router";
import type { ReactNode } from "react";
import { createRoot, type Root } from "react-dom/client";
import Security from "../../src/account/security/Security";
import Admin from "../../src/admin/Admin";
import { api, ApiError, client, type Schema } from "../../src/api/client";
import Continue from "../../src/auth/providers/Continue";
import Recent from "../../src/auth/steps/Recent";

const user = {
  id: "admin",
  email: "ada@example.test",
  password_changed_at: "2026-12-27T17:02:08Z",
} as Schema["User"];
const passkeys = { passkeys: [{ id: "key", usable: true }] };
const original = fetch;
let answers: Record<string, () => Response>;
let root: Root;

beforeEach(() => {
  answers = {
    "/me": () => Response.json({ user, organizations: [] }),
    "/me/providers": () => Response.json({ data: [], next_cursor: null }),
    "/me/two-step": () => Response.json({ passkeys: [] }),
    "/auth/config": () => Response.json({ passkeys: true, oidc_providers: [] }),
  };
  Object.assign(globalThis, {
    fetch: async (request: Request) =>
      answers[new URL(request.url).pathname.slice(7)]?.() ??
      Response.json({ title: "Not Found", status: 404, code: "not_found" }, { status: 404 }),
  });
  Object.defineProperty(window, "isSecureContext", { value: true, configurable: true });
  Object.assign(window, {
    PublicKeyCredential: class {
      static parseCreationOptionsFromJSON() {}
      static parseRequestOptionsFromJSON() {}
      toJSON() {}
    },
  });
  Object.assign(globalThis, {
    PublicKeyCredential: window.PublicKeyCredential,
    applyAppearance() {},
  });
  Object.defineProperty(navigator, "credentials", { value: {}, configurable: true });
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(() => {
  root.unmount();
  document.body.replaceChildren();
  Object.assign(globalThis, { fetch: original });
  client.clear();
});

async function mount(content: ReactNode, at = "/admin/people") {
  const router = createRouter({
    routeTree: createRootRoute(),
    history: createMemoryHistory({ initialEntries: [at] }),
  });
  await router.load();
  root.render(
    <QueryClientProvider client={client}>
      <RouterContextProvider router={router}>{content}</RouterContextProvider>
    </QueryClientProvider>,
  );
}
async function until<T>(what: string, read: () => T | undefined | null | false) {
  for (let i = 0; i < 200; i++) {
    const found = read();
    if (found) return found;
    await Bun.sleep(10);
  }
  throw Error("Missing " + what + " in " + document.body.textContent);
}
const shows = (text: string) => until(text, () => document.body.textContent?.includes(text));
const buttons = () => Array.from(document.querySelectorAll("button")).map((b) => b.textContent);
const press = async (name: string) =>
  (
    await until(name, () =>
      Array.from(document.querySelectorAll("button")).find((b) => b.textContent === name && !b.disabled),
    )
  ).click();
const refused = () =>
  Response.json(
    { title: "Forbidden", status: 403, code: "recent_sign_in_required", sign_in_max_age_minutes: 5 },
    { status: 403 },
  );
const recent = (props: { admin?: boolean; minutes?: number }) =>
  mount(<Recent user={user} exit={() => {}} done={() => {}} {...props} />);

test("the dialog names the limit of the action", async () => {
  await recent({ admin: true });
  await shows("Instance administration needs a sign-in from the last hour.");
  expect(buttons()).toContain("Exit admin");
  await recent({ admin: true, minutes: 60 });
  await shows("Instance administration needs a sign-in from the last hour.");
  await recent({ admin: true, minutes: 5 });
  await shows("This change needs a sign-in from the last 5 minutes. Sign in again, then retry the change.");
  expect(buttons()).toContain("Cancel");
  expect(buttons()).not.toContain("Exit admin");
  await recent({});
  await shows("This change needs a sign-in from the last hour.");
  await recent({ minutes: 5 });
  await shows("This change needs a sign-in from the last 5 minutes.");
});

test("a refused administrator change tells the page which limit counts", async () => {
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => ({ user }) });
  const heard: unknown[] = [];
  const listen = (e: Event) => heard.push((e as CustomEvent).detail);
  window.addEventListener("parcel-admin-access", listen);
  answers["/admin/accounts/zoe/instance-admin"] = refused;
  const failure = await api
    .PUT("/admin/accounts/{account_id}/instance-admin", {
      params: { path: { account_id: "zoe" } },
      body: { instance_admin: true },
    })
    .catch((error: unknown) => error);
  window.removeEventListener("parcel-admin-access", listen);
  expect((failure as ApiError).problem.code).toBe("recent_sign_in_required");
  expect(heard).toEqual([{ access: "reauthenticate", minutes: 5 }]);
});

test("cancelling a change that needs five minutes stays in the administration", async () => {
  const me = { user: { ...user, instance_admin: true }, organizations: [] } as unknown as Schema["Me"];
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => me });
  await mount(<Admin me={me} previous="/" />);
  const asks = (minutes?: number) =>
    window.dispatchEvent(
      new CustomEvent("parcel-admin-access", { detail: { access: "reauthenticate", minutes } }),
    );
  await until("the page", () => document.querySelector("nav"));
  asks(5);
  await shows("This change needs a sign-in from the last 5 minutes.");
  await press("Cancel");
  await until("a closed dialog", () => !document.querySelector('[role="dialog"]'));
  expect(document.querySelector("nav")).not.toBeNull();
  asks(60);
  await shows("Instance administration needs a sign-in from the last hour.");
});

test("a provider that needs a newer sign-in keeps what was typed", async () => {
  const me = { user: { ...user, instance_admin: true }, organizations: [] } as unknown as Schema["Me"];
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => me });
  const provider = { id: "dex", name: "Dex", kind: "oidc", issuer: "https://dex.test", client_id: "parcel" };
  const saved = { ...provider, enabled: true, accounts: 0, redirect_url: "https://parcel.test/callback" };
  let sent = 0;
  answers["/admin/authentication/providers/dex"] = () => (sent++ ? refused() : Response.json(saved));
  await mount(<Admin me={me} previous="/" />, "/admin/authentication/providers/dex");
  const name = await until("the form", () =>
    Array.from(document.querySelectorAll("input")).find((i) => i.value === "Dex"),
  );
  Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")?.set?.call(name, "Dex at work");
  name.dispatchEvent(new Event("input", { bubbles: true }));
  await press("Save provider");
  await shows("This change needs a sign-in from the last 5 minutes.");
  Array.from(document.querySelectorAll<HTMLElement>('[role="dialog"] button'))
    .find((b) => b.textContent === "Cancel")
    ?.click();
  await until("a closed dialog", () => !document.querySelector('[role="dialog"]'));
  expect(sent).toBe(2);
  expect(name.isConnected).toBe(true);
  expect(name.value).toBe("Dex at work");
});

test("a new way to sign in names the limit that the server asks for", async () => {
  const says = "This change needs a sign-in from the last 5 minutes.";
  answers["/me/two-step"] = () =>
    Response.json({ passkeys: [], authenticator_app: null, required_by: [], recovery_codes: null });
  answers["/me/providers"] = () =>
    Response.json({
      data: [{ id: "dex", name: "Dex", enabled: true, connection: null, can_disconnect: false }],
      next_cursor: null,
    });
  answers["/auth/attempt"] = () => Response.json({ step: "none", reason: null, provider: null });
  await client.fetchQuery({ queryKey: ["/me"], queryFn: async () => ({ user, organizations: [] }) });
  for (const [name, path] of [
    ["Connect", "/me/providers/dex/connect"],
    ["Add passkey", "/me/passkeys/challenge"],
  ] as const) {
    answers[path] = refused;
    await mount(<Security user={user} />);
    await press(name);
    await shows(says);
    await press("Cancel");
    await until("a closed dialog", () => !document.body.textContent?.includes(says));
  }
});

test("someone whose provider did not ask again learns what else they can use", async () => {
  const says = "Dex did not ask you to sign in again. Sign out of Dex, then try again.";
  const returns = async (password: boolean, held: object) => {
    root.unmount();
    client.clear();
    root = createRoot(document.body.appendChild(document.createElement("div")));
    answers["/auth/attempt"] = () =>
      Response.json({
        step: "refused",
        reason: "sign_in_not_recent",
        provider: { id: "dex", name: "Dex" },
        notice: null,
        reported: null,
        may_register: false,
        second_step: null,
      });
    answers["/me/two-step"] = () => Response.json(held);
    answers["/me"] = () =>
      Response.json({
        user: { ...user, password_changed_at: password ? user.password_changed_at : null },
        organizations: [],
      });
    await mount(<Continue connected={() => {}} />);
  };
  await returns(true, passkeys);
  await shows(says + " Or use your Parcel password or a passkey.");
  expect(buttons()).toContain("Sign in with a passkey");
  await returns(false, passkeys);
  await shows(says + " Or use a passkey.");
  await returns(true, { passkeys: [] });
  await shows(says + " Or enter your Parcel password.");
  expect(buttons()).not.toContain("Sign in with a passkey");
  await returns(false, { passkeys: [{ id: "old", usable: false }] });
  await shows(says);
  expect(document.body.textContent).not.toContain("Or ");
});
