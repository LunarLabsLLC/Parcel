import { useQuery } from "@tanstack/react-query";
import { api, ApiError, client, type Schema } from "../../api/client";
import type { operations } from "../../api/schema";

export const settings = "/admin/audit-settings";
export function useRetention(enabled: boolean) {
  return useQuery({
    queryKey: [settings],
    queryFn: async ({ signal }) => (await api.GET(settings, { signal })).data!,
    enabled,
    staleTime: 0,
    gcTime: Infinity,
  });
}

export type Event = Schema["AuditEvent"];
type Query = NonNullable<operations["listInstanceAuditEvents"]["parameters"]["query"]>;
export type Filters = Omit<Query, "cursor" | "limit"> & { by?: string; about?: string };
export function parameters({
  action,
  action_prefix,
  actor_id,
  resource_type,
  resource_id,
  since,
  until,
}: Filters) {
  return { action, action_prefix, actor_id, resource_type, resource_id, since, until };
}

type Page = "first" | "older" | "newest";
type Snapshot = {
  filters: Filters;
  events: Event[];
  cursor?: string | null;
  asOf?: string;
  pending?: Page;
  failed?: Page;
  error?: Error;
  announcement?: string;
};

export function count(n: number, older = false) {
  return n.toLocaleString() + (older ? " older " : " ") + (n === 1 ? "event" : "events") + " loaded";
}

export function createLog() {
  const empty: Snapshot = { filters: {}, events: [] };
  let state = empty;
  let opened = false;
  let request: AbortController | undefined;
  let refused: Page | undefined;
  const listeners = new Set<() => void>();
  const set = (value: Snapshot) => {
    state = value;
    for (const listener of listeners) listener();
  };
  async function read(page: Page, filters = state.filters, resumed = false) {
    if (request || (page === "older" && !state.cursor)) return;
    request = new AbortController();
    const { signal } = request;
    const older = page === "older";
    const cursor = older ? state.cursor! : undefined;
    if (page === "first") log.position = 0;
    set({
      ...(page === "first" ? empty : state),
      filters,
      pending: page,
      failed: undefined,
      error: undefined,
      announcement: older ? "Loading older events" : undefined,
    });
    try {
      const { data } = await api.GET("/admin/audit-events", {
        params: { query: { ...parameters(filters), limit: 100, cursor } },
        signal,
      });
      if (signal.aborted) return;
      if (!older) log.position = 0;
      const { retention_days, deletion_starts_at, replaced_days } = data!;
      client.setQueryData<Schema["InstanceAuditSettings"]>([settings], {
        retention_days,
        deletion_starts_at,
        replaced_days,
      });
      const events = older ? state.events.concat(data!.data) : data!.data;
      set({
        events,
        filters,
        cursor: data!.next_cursor,
        asOf: older ? state.asOf : new Date().toISOString(),
        announcement: events.length
          ? count(data!.data.length, older)
          : Object.values(parameters(filters)).some(Boolean)
            ? "No events match these filters."
            : "No events yet",
      });
    } catch (error) {
      if (signal.aborted) return;
      if (
        !resumed &&
        error instanceof ApiError &&
        (error.problem.status === 401 || error.problem.code === "recent_sign_in_required")
      ) {
        refused = page;
        return;
      }
      set({ ...state, pending: undefined, failed: page, error: error as Error, announcement: undefined });
    } finally {
      if (!signal.aborted) request = undefined;
    }
  }
  const log = {
    position: 0,
    snapshot: () => state,
    subscribe(listener: () => void) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    open(online: boolean) {
      if (opened) return;
      opened = true;
      if (online) void read("first");
    },
    read,
    resume() {
      const page = refused;
      refused = undefined;
      if (page) void read(page, state.filters, true);
    },
    clear() {
      request?.abort();
      request = undefined;
      refused = undefined;
      opened = false;
      state = empty;
      log.position = 0;
    },
  };
  return log;
}
export type Log = ReturnType<typeof createLog>;
