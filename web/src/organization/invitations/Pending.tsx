import { useEffect, useState, type ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { Empty, Status, Time, visibleName } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { useOnline, type Membership } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { ProviderEmail } from "../../auth/providers/Providers";
import { orgRoot, useRoles } from "../data";
import { holds } from "../roles/rights";
import type { Invitation } from "./data";
import s from "./Pending.module.css";

const day = 86400000;

export function Expiry({ value, now }: { value: string; now: number }) {
  const remaining = Date.parse(value) - now;
  if (remaining <= 0) return <span className={s.expired}>Expired</span>;
  if (remaining > day) return <Time day value={value} />;
  return (
    <span className={s.soon}>
      <Status tone="caution">Expires soon</Status>
      <time dateTime={value} title={value}>
        {new Date(value).toISOString().slice(11, 16)} UTC
      </time>
    </span>
  );
}

export default function Pending({
  member,
  rows,
  button,
  act,
  created,
}: {
  member?: Membership;
  rows: Invitation[];
  button: ReactNode;
  act: (row: Invitation, revoke: boolean) => void;
  created?: string;
}) {
  const online = useOnline();
  const roles = useRoles(member?.organization.id ?? "", !!member && !!rows.length);
  const [now, tick] = useState(Date.now);
  useEffect(() => {
    if (!rows.length) return;
    const next = rows.reduce((delay, row) => {
      const left = Date.parse(row.expires_at) - now;
      return Math.min(delay, left > day ? left - day : left > 0 ? left : Infinity);
    }, 60000);
    const timer = setTimeout(() => tick(Date.now()), Math.max(0, now + next - Date.now()));
    return () => clearTimeout(timer);
  }, [rows, now]);
  const added = created && rows.find((row) => row.id === created);
  useEffect(() => {
    if (added)
      document.querySelector(`[data-key="${CSS.escape(added.id)}"]`)?.scrollIntoView({ block: "nearest" });
  }, [added]);
  if (!rows.length)
    return (
      <Empty icon="people" title="No pending invitations" action={button}>
        An invitation is a link that lets one email address{" "}
        {member ? <>join {member.organization.name} with a role</> : "create an account"}. Parcel sends no
        email, so you hand the link over yourself.
      </Empty>
    );
  return (
    <>
      {member && <Failure error={roles.error} retry={roles.refetch} failure="Could not check roles." />}
      <Table
        label="Pending invitations"
        rows={rows}
        id={(row) => row.id}
        rowName={(row) => row.email}
        initialSort={[{ id: "Sent", desc: true }]}
        columns={[
          {
            label: "Email",
            sort: (row) => row.email,
            render: (row) => (
              <div className={s.address}>
                <ProviderEmail email={row.email} />
                <small>
                  {row.role ? (
                    <>
                      <bdi>{visibleName(row.role.name)}</bdi> · invited by
                    </>
                  ) : (
                    "Invited by"
                  )}{" "}
                  <bdi>{visibleName(row.invited_by)}</bdi>
                </small>
              </div>
            ),
          },
          ...(member
            ? [
                {
                  label: "Role",
                  hide: "phone" as const,
                  width: "15%",
                  sort: (row: Invitation) => row.role!.name,
                  render: (row: Invitation) => <bdi>{visibleName(row.role!.name)}</bdi>,
                },
              ]
            : []),
          {
            label: "Invited by",
            hide: "phone",
            width: "15%",
            sort: (row) => row.invited_by,
            render: (row) => <bdi>{visibleName(row.invited_by)}</bdi>,
          },
          {
            label: "Sent",
            hide: "tablet",
            width: "8rem",
            sort: (row) => Date.parse(row.created_at),
            render: (row) => <Time value={row.created_at} />,
          },
          {
            label: "Expires",
            width: "clamp(7.5rem, 30cqi, 15rem)",
            sort: (row) => Date.parse(row.expires_at),
            render: (row) => <Expiry value={row.expires_at} now={now} />,
          },
        ]}
        actions={(row) => {
          const role = roles.data?.find((r) => r.id === row.role?.id);
          const offline = online ? undefined : "Connection lost.";
          const reason =
            offline ??
            (!member
              ? undefined
              : !role || roles.error
                ? "Role permissions unavailable."
                : !holds(member.permissions, role)
                  ? "The " + visibleName(role.name) + " role has permissions you do not have."
                  : undefined);
          return [
            {
              label: "Replace link",
              icon: "refresh-arrow",
              disabled: !!reason,
              reason,
              run: () => act(row, false),
            },
            {
              label: "Revoke invitation",
              icon: "minus-circle",
              danger: true,
              disabled: !online,
              reason: offline,
              run: () => act(row, true),
            },
          ];
        }}
      />
      <div className="content">
        <small className="muted">
          {member ? (
            <>
              An invitation leaves this list when it is accepted, revoked or expired.{" "}
              {member.permissions.includes("audit:read") && (
                <>
                  <Link to={orgRoot(member) + "/activity"} search={{ resource_type: "invitation" }}>
                    Activity has each one.
                  </Link>{" "}
                </>
              )}
              Its link works only while the person who invited can still invite with that role.
            </>
          ) : (
            <>
              An invitation leaves this list when its account is created, or when it is revoked or expired.
              Its link works only while the administrator who invited is one.
            </>
          )}
        </small>
      </div>
    </>
  );
}
