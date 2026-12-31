import {
  QueryClient,
  onlineManager,
  useMutation,
  type UseMutationOptions,
  useQuery,
  useInfiniteQuery,
} from "@tanstack/react-query";
import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { adminAccess } from "./access";
import createClient from "openapi-fetch";
import type { paths, components, operations } from "./schema";

export type Schema = components["schemas"];
export type Membership = Schema["Me"]["organizations"][number];
export type Project = Schema["Project"];
export type Bucket = Schema["Bucket"];
export type Stored = Schema["Object"];
export const client = new QueryClient({
  defaultOptions: {
    queries: { retry: false, staleTime: 30000, refetchOnWindowFocus: false, networkMode: "always" },
    mutations: { retry: false, networkMode: "always", gcTime: 0 },
  },
});

export class ApiError extends Error {
  constructor(
    readonly problem: Schema["Problem"],
    readonly retryAfter?: number,
  ) {
    super(problem.detail || problem.title);
  }
}
export async function reachable() {
  try {
    await fetch("/api/v1/auth/config", { cache: "no-store" });
    return true;
  } catch {
    return false;
  }
}
export function disconnected() {
  onlineManager.setOnline(false);
  if (!timer)
    timer = window.setInterval(async () => {
      if (await reachable()) {
        clearInterval(timer);
        timer = 0;
        onlineManager.setOnline(true);
        void client.invalidateQueries();
      }
    }, 4000);
}
let timer = 0;
export function useOnline() {
  return useSyncExternalStore(
    (fn) => onlineManager.subscribe(fn),
    () => onlineManager.isOnline(),
  );
}

export function url(path: string, params: Record<string, string> = {}) {
  const query = new URLSearchParams(params);
  return "/api/v1" + path + (query.size ? "?" + query : "");
}
export function sessionResponse(status: number) {
  if (status === 401 && client.getQueryData(["/me"])) window.dispatchEvent(new Event("parcel-expired"));
  if (status === 403) void client.invalidateQueries({ queryKey: ["/me"] });
}
export function idempotencyKey() {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, "0")).join(
    "",
  );
}
export class NotSent extends Error {}
async function transport(input: Request, deadline?: AbortSignal): Promise<Response> {
  const path = new URL(input.url).pathname.slice(7);
  const method = input.method;
  const sensitive =
    /^\/orgs\/[^/]+\/(roles|members|invitations|teams|key-notices|service-account-settings|service-accounts|projects\/[^/]+\/access)(\/|$)/.test(
      path,
    ) ||
    path.startsWith("/admin/") ||
    path.startsWith("/me/") ||
    path.endsWith("/two-step");
  if (sensitive && method !== "GET" && !path.endsWith("/dry-run")) {
    const account = client.getQueryData<Schema["Me"]>(["/me"])?.user.id;
    await client
      .refetchQueries({ queryKey: ["/me"], exact: true }, { throwOnError: true, cancelRefetch: false })
      .catch((cause) => {
        if (deadline) throw new Error("No response");
        throw new NotSent("Parcel could not verify your account. Nothing was sent.", { cause });
      });
    deadline?.throwIfAborted();
    if (!account || client.getQueryData<Schema["Me"]>(["/me"])?.user.id !== account)
      throw new NotSent("The signed-in account changed.");
  }
  const changing =
    (method === "POST" || (path.startsWith("/admin/") && method !== "GET")) &&
    !path.endsWith("/dry-run") &&
    !path.startsWith("/auth/") &&
    !path.endsWith("/complete") &&
    !path.endsWith("/presign") &&
    !path.endsWith("/previews");
  if (changing && !input.headers.has("Idempotency-Key"))
    input.headers.set("Idempotency-Key", idempotencyKey());

  const started = Date.now();
  let result: Response;
  try {
    for (let attempt = 0; ; attempt++) {
      result = await fetch(input.clone(), { cache: "no-store", signal: deadline ?? input.signal });
      if (path === "/admin/accounts" || path === "/admin/audit-events") break;
      if (method === "GET" && result.status === 401 && attempt === 0 && client.getQueryData(["/me"]))
        continue;
      if (method !== "GET" || attempt >= 2 || (result.status < 500 && result.status !== 429)) break;
      await new Promise((resolve) =>
        setTimeout(resolve, Math.min(5, Number(result.headers.get("Retry-After")) || 1) * 1000),
      );
    }
  } catch (error) {
    if (input.signal.aborted || deadline?.aborted) throw error;
    disconnected();
    throw new Error("Cannot reach " + location.host + ". Check your connection.");
  }
  if (!path.startsWith("/auth/") && !(result.status === 403 && path === "/me"))
    sessionResponse(result.status);
  if (!result.ok) {
    const p = await result.json().catch(() => null);
    if (
      result.status === 409 &&
      p?.code === "idempotency_in_progress" &&
      changing &&
      path.startsWith("/admin/")
    ) {
      if (deadline) return transport(input, deadline);
      const remaining = 30_000 - (Date.now() - started);
      if (remaining <= 0) throw new Error("No response");
      const limit = AbortSignal.any([input.signal, AbortSignal.timeout(remaining)]);
      return Promise.race([
        transport(input, limit),
        new Promise<never>((_, reject) =>
          limit.addEventListener("abort", () => reject(limit.reason), { once: true }),
        ),
      ]);
    }
    if (result.status === 403 && p?.code === "public_exposure_blocked") void refresh("/auth/config");
    const retry = result.headers.get("Retry-After");
    if (p?.code === "passkeys_unavailable" || p?.code === "s3_endpoint_disabled")
      void refresh("/auth/config");
    const access = path.startsWith("/admin/") && adminAccess(result.status, p?.code);
    if (access && !input.signal.aborted)
      window.dispatchEvent(
        new CustomEvent("parcel-admin-access", {
          detail: { access, minutes: p?.sign_in_max_age_minutes },
        }),
      );
    throw new ApiError(
      {
        title: "Request failed",
        ...p,
        status: result.status,
        ...(retry && result.status === 429
          ? {
              detail:
                (path.endsWith("/dry-run")
                  ? "Too many checks in a row."
                  : path === "/admin/audit-events" && p?.detail
                    ? p.detail
                    : "Too many requests.") +
                " Try again in " +
                retry +
                (retry === "1" ? " second." : " seconds."),
            }
          : {}),
      },
      retry ? Date.now() + Number(retry) * 1000 : undefined,
    );
  }
  if (path.endsWith("/presign")) void refresh();
  return result;
}
export const api = createClient<paths>({ baseUrl: "/api/v1", fetch: (input) => transport(input) });
export function response(path: string, init?: RequestInit) {
  return transport(new Request(url(path), init));
}
export function useSingleMutation<T, V = void>(options: UseMutationOptions<T, Error, V>) {
  const busy = useRef(false);
  const job = useMutation({
    ...options,
    onSettled: (...args) => {
      busy.current = false;
      return options.onSettled?.(...args);
    },
  });
  return {
    ...job,
    mutate(variables: V) {
      if (busy.current) return;
      busy.current = true;
      job.mutate(variables);
    },
  };
}
export function submission<T>() {
  let last: { signature: string; body: T; headers: { "Idempotency-Key": string } } | undefined;
  return (body: T, intent: unknown = body) => {
    const signature = JSON.stringify(intent);
    if (last?.signature !== signature)
      last = { signature, body, headers: { "Idempotency-Key": idempotencyKey() } };
    return { headers: last.headers, body: last.body };
  };
}
export function useSubmission<T>() {
  return useState(submission<T>)[0];
}
type Read<T> = (signal: AbortSignal) => Promise<{ data?: T }>;
export function useGet<T>(key: string, load: Read<T>, enabled = true) {
  return useQuery({
    queryKey: [key],
    enabled,
    queryFn: async ({ signal }) => (await load(signal)).data!,
  });
}
export async function dropAttempt(signal?: AbortSignal) {
  await api.DELETE("/auth/attempt", { signal });
  clearSignIn();
}
export function clearSignIn() {
  client.removeQueries({ queryKey: ["sign-in-email"] });
  sessionStorage.removeItem("parcel.sign-in");
  sessionStorage.removeItem("parcel.end-others");
}

export function useConfig(monitor = false) {
  useEffect(() => {
    if (!monitor) return;
    const check = () => void client.refetchQueries({ queryKey: ["/auth/config"] }, { cancelRefetch: false });
    window.addEventListener("focus", check);
    return () => window.removeEventListener("focus", check);
  }, [monitor]);
  return useQuery({
    queryKey: ["/auth/config"],
    queryFn: async ({ signal }) => {
      const before = client.getQueryData<Schema["AuthConfig"]>(["/auth/config"])?.public_sharing;
      const { data } = await api.GET("/auth/config", { signal });
      if (before && before.public_links !== data?.public_sharing?.public_links && !signal.aborted)
        void client.invalidateQueries({ predicate: (q) => String(q.queryKey[0]).includes("/buckets") });
      if (before && before.signed_links !== data?.public_sharing?.signed_links && !signal.aborted)
        void client.invalidateQueries({ predicate: (q) => String(q.queryKey[0]).includes("/shares") });
      return data!;
    },
    refetchInterval: monitor ? 60000 : false,
    refetchOnWindowFocus: monitor ? "always" : false,
  });
}
export function useSharing() {
  const config = useConfig();
  return config.isError ? undefined : config.data?.public_sharing;
}
export function usePages(
  org: string,
  params: operations["listAuditEvents"]["parameters"]["query"],
  enabled = true,
) {
  return usePaged(
    ["/orgs/" + org + "/audit-events", params],
    (query, signal) =>
      api.GET("/orgs/{org}/audit-events", {
        params: { path: { org }, query: { ...params, ...query } },
        signal,
      }),
    enabled,
  );
}
export function usePaged<T extends { next_cursor: string | null }>(
  queryKey: unknown[],
  load: Page<T>,
  enabled = true,
  staleTime = 30000,
) {
  return useInfiniteQuery({
    queryKey,
    enabled,
    staleTime,
    initialPageParam: "",
    queryFn: async ({ pageParam, signal }) =>
      (await load({ limit: 100, cursor: pageParam || undefined }, signal)).data!,
    getNextPageParam: (page) => page.next_cursor,
  });
}
type Page<T> = (query: { limit: number; cursor?: string }, signal: AbortSignal) => Promise<{ data?: T }>;
export function collection<T>(key: string, load: Page<{ data: T[]; next_cursor: string | null }>) {
  return {
    queryKey: [key],
    queryFn: async ({ signal }: { signal: AbortSignal }) => {
      const entries: T[] = [];
      let cursor: string | undefined;
      do {
        const page = (await load({ limit: 200, cursor }, signal)).data!;
        entries.push(...page.data);
        cursor = page.next_cursor ?? undefined;
      } while (cursor);
      return entries;
    },
  };
}
export function useCollection<T>(options: ReturnType<typeof collection<T>>, enabled = true) {
  return useQuery({ ...options, enabled });
}
export const projects = (org: string) => "/orgs/" + org + "/projects";
export const projectList = (org: string) =>
  collection(projects(org), (query, signal) =>
    api.GET("/orgs/{org}/projects", { params: { path: { org }, query }, signal }),
  );
export const members = (org: string, without = false) =>
  collection("/orgs/" + org + "/members" + (without ? "?without_two_step=true" : ""), (query, signal) =>
    api.GET("/orgs/{org}/members", {
      params: { path: { org }, query: { ...query, without_two_step: without || undefined } },
      signal,
    }),
  );
export const keys = (org: string) =>
  collection("/orgs/" + org + "/api-keys", (query, signal) =>
    api.GET("/orgs/{org}/api-keys", { params: { path: { org }, query }, signal }),
  );
export const buckets = (org: string, project: string) =>
  collection(projects(org) + "/" + project + "/buckets", (query, signal) =>
    api.GET("/orgs/{org}/projects/{project}/buckets", { params: { path: { org, project }, query }, signal }),
  );
export function refresh(...paths: string[]) {
  return client.invalidateQueries({
    predicate: (q) =>
      (!String(q.queryKey[0]).endsWith("/previews") &&
        paths.some((path) => String(q.queryKey[0]).startsWith(path))) ||
      String(q.queryKey[0]).endsWith("/audit-events"),
  });
}
