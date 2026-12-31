import { Button, Copy, Loading, Notice, Icon, Time, visibleName } from "@parcel/ui/core";
import type { ReactNode, ComponentProps } from "react";
import { adminTitle } from "../admin/access";
import { useLocation } from "@tanstack/react-router";
import { ApiError, members, useCollection, useOnline, client } from "./client";

export function AskOperator() {
  return <small>To ask about this, write to the operator of {location.host}.</small>;
}

export function OperatorMessage({ notice, contest }: { notice?: string | null; contest?: boolean }) {
  return (
    <>
      {notice && (
        <div className="stack tight">
          <small>Message from the operator</small>
          <p className="well" style={{ whiteSpace: "pre-wrap" }}>
            {visibleName(notice)}
          </p>
        </div>
      )}
      {contest && <p>To contest this, write to the operator of {location.host}.</p>}
    </>
  );
}

export function Owners({ permission, organization }: { permission?: string; organization?: string }) {
  const org = useLocation({ select: (location) => organization ?? location.pathname.split("/")[1] });
  const list = useCollection(members(org), !!org);
  const owners = list.data
    ?.filter((m) => m.role.key === "owner")
    .map((m) => m.name)
    .join(", ");
  return (
    <span>
      Ask {owners || "an organization owner"} for{" "}
      {permission ? (
        <>
          <code>{permission}</code> access.
        </>
      ) : (
        "access to a project."
      )}
    </span>
  );
}
export function Unavailable({
  denied,
  children,
  back,
  label = "Go back",
}: {
  denied?: boolean;
  children: ReactNode;
  back: () => void;
  label?: string;
}) {
  return (
    <div className="stack">
      <h2 className="row">
        <Icon name="lock" />
        {denied ? "Permission required" : "Resource unavailable"}
      </h2>
      {children}
      <div>
        <Button size="sm" onPress={back}>
          {label}
        </Button>
      </div>
    </div>
  );
}
export function AdminDenied({ to, project = true }: { to: () => void; project?: boolean }) {
  const path = useLocation({ select: (location) => location.pathname });
  return (
    <div className="content">
      <Unavailable denied back={to} label={project ? "Back to project" : "Back to Parcel"}>
        <p>Only an administrator of this instance can open {adminTitle(path)}.</p>
      </Unavailable>
    </div>
  );
}
export function Failure({
  error,
  retry,
  permission,
  login = false,
  failure,
  clearFilters,
  readDisabled,
}: {
  readDisabled?: boolean;
  login?: boolean;
  failure?: string;
  clearFilters?: () => void;
  error: Error | null;
  retry?: () => void;
  permission?: string;
}) {
  if (!error) return null;
  const p = error instanceof ApiError ? error.problem : undefined;
  if (p?.code === "recent_sign_in_required") return null;
  if (!login && p?.status === 401 && client.getQueryData(["/me"])) return null;
  if (login && p?.code === "account_disabled")
    return (
      <div className="stack">
        <Notice>{error.message}</Notice>
        <OperatorMessage notice={p.notice} contest />
      </div>
    );
  if (p?.code === "awaiting_scan")
    return <Notice tone="caution">This object is being checked. Try again shortly.</Notice>;
  if (
    p?.code === "object_quarantined" ||
    p?.code === "object_under_review" ||
    p?.code === "public_exposure_blocked"
  )
    return <Notice tone="caution">{error.message}</Notice>;
  const refused = clearFilters && (p?.status === 400 || p?.status === 422);
  const denied = p?.status === 403;
  if (denied || p?.status === 404)
    return (
      <Unavailable denied={denied} back={() => history.back()}>
        {denied && permission ? (
          <Owners permission={permission} />
        ) : (
          <p>This does not exist, or you do not have access to it.</p>
        )}
      </Unavailable>
    );
  return (
    <Notice>
      <div className="stack tight">
        <strong>
          {login && p?.status === 401
            ? "Check your email and password and try again."
            : failure && p
              ? failure
              : p && p.status >= 500
                ? "Parcel could not finish this request."
                : error.message}
        </strong>
        {p?.errors?.map(({ field, detail }) => (
          <span key={field}>
            {field.replaceAll("_", " ")} {detail}
          </span>
        ))}
        {p?.request_id && (
          <div className="row">
            <code>{p.request_id}</code>
            <Copy value={p.request_id} label="Copy request ID" />
          </div>
        )}
        <div className="row">
          {refused ? (
            <Button size="sm" isDisabled={readDisabled} onPress={clearFilters}>
              Clear filters
            </Button>
          ) : (
            retry && (
              <Button size="sm" isDisabled={readDisabled} onPress={retry}>
                Try again
              </Button>
            )
          )}
        </div>
      </div>
    </Notice>
  );
}
type Query<T> = {
  data?: T;
  dataUpdatedAt?: number;
  error: Error | null;
  refetch: () => unknown;
  isFetching: boolean;
};
export function Result<T>({
  query,
  children,
  permission,
  inline = false,
  layout,
  lines,
  ...errors
}: {
  query: Query<T>;
  children: (data: T) => ReactNode;
  permission?: string;
  inline?: boolean;
  layout?: ComponentProps<typeof Loading>["layout"];
  lines?: number;
  failure?: string;
  clearFilters?: () => void;
}) {
  const online = useOnline();
  const waiting = query.error instanceof ApiError && query.error.problem.code === "recent_sign_in_required";
  return (
    <>
      {query.error &&
        !waiting &&
        online &&
        !(query.error instanceof ApiError && query.error.problem.status === 401) && (
          <div className={inline ? "stack" : "content"}>
            {!!query.dataUpdatedAt && (
              <small>
                Last updated <Time absolute value={new Date(query.dataUpdatedAt).toISOString()} />
              </small>
            )}
            <Failure error={query.error} retry={query.refetch} permission={permission} {...errors} />
          </div>
        )}
      {query.data != null &&
      (waiting || !(query.error instanceof ApiError && [403, 404].includes(query.error.problem.status)))
        ? children(query.data)
        : (!online || !query.error || waiting) && <Loading layout={layout} lines={lines} />}
    </>
  );
}
export function Offline({ hideTime = false }: { hideTime?: boolean }) {
  const online = useOnline();
  const queries = online || hideTime ? [] : client.getQueryCache().findAll({ type: "active" });
  const last = queries.some((q) => q.state.error && !q.state.dataUpdatedAt)
    ? 0
    : Math.max(0, ...queries.map((q) => q.state.dataUpdatedAt));
  return !online ? (
    <div style={{ margin: "var(--pc-space-2) var(--pc-gutter)" }}>
      <Notice tone="caution">
        Connection lost.{" "}
        {last
          ? "Showing data from " +
            new Date(last).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", hour12: false }) +
            ". "
          : ""}
        Reconnecting…
      </Notice>
    </div>
  ) : null;
}
export function Denied({ permission }: { permission: string }) {
  return (
    <div className="content">
      <Failure
        error={new ApiError({ status: 403, title: "Permission required", code: "forbidden", request_id: "" })}
        permission={permission}
      />
    </div>
  );
}

export function PageFailure() {
  const online = useOnline();
  return (
    <div className="content stack">
      <Notice>
        {online
          ? "This page could not load. Reload to get the latest version."
          : "This page is unavailable offline. Reconnect to reload it."}
      </Notice>
      <div>
        <Button isDisabled={!online} onPress={() => location.reload()}>
          Reload Parcel
        </Button>
      </div>
    </div>
  );
}
