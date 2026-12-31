import { lazy, Suspense, useState, type ReactNode } from "react";
import { flushSync } from "react-dom";
import { Link } from "@tanstack/react-router";
import { Button, Loading, Notice } from "@parcel/ui";
import { useCollection, useConfig, useOnline, type Membership } from "../../api/client";
import { Result } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { Header } from "../../shell/Header";
import { orgRoot } from "../data";
import { invitations, type Invitation } from "./data";
import s from "./Pending.module.css";
import nav from "../../admin/Admin.module.css";

const Pending = lazy(() => import("./Pending"));
const Revoke = lazy(() => import("./Revoke"));
const Invite = lazy(() => import("./InviteMember"));

export default function Invitations({
  member,
  count,
  children,
}: {
  member?: Membership;
  count?: number;
  children: (invite: (email: string) => void) => ReactNode;
}) {
  const { path, go } = usePage();
  const base = member ? orgRoot(member) + "/members" : "/admin/people";
  const tab = base + "/invitations";
  const online = useOnline();
  const pending = useCollection(invitations(member?.organization.id), !!member || path === tab);
  const [dialog, open] = useState<string | Invitation>();
  const [missing, warn] = useState(false);
  const [created, announce] = useState<string>();
  const [revoke, ask] = useState<Invitation>();
  function invite(email: string) {
    warn(false);
    announce(undefined);
    open(email);
  }
  const button = (
    <Button
      variant="primary"
      isDisabled={!online}
      tip={online ? undefined : "Connection lost."}
      onPress={() => invite("")}
    >
      {member ? "Invite member" : "Invite person"}
    </Button>
  );
  async function done(id: string) {
    flushSync(() => open(undefined));
    if (path !== tab) await go(tab);
    announce(id);
  }
  return (
    <>
      <Header>{button}</Header>
      <nav aria-label={member ? "Members" : "People"} className={nav.tabs}>
        <Link to={base} activeOptions={{ exact: true, includeSearch: false }}>
          {member ? "Members" : "Accounts"} {count}
        </Link>
        <Link to={tab}>Invitations {!pending.error && pending.data?.length}</Link>
      </nav>
      <span className="sr" role="status">
        {created && "Invitation created"}
      </span>
      {path !== tab ? (
        children(invite)
      ) : (
        <div className={"table-scroll " + s.list}>
          {missing && (
            <div className="content">
              <Notice tone="caution">
                No invitation was revoked.{" "}
                {member
                  ? "It was accepted, replaced or revoked already, or it had expired."
                  : "Its account was created, or it was replaced or revoked already, or it had expired."}
              </Notice>
            </div>
          )}
          {!member && <Registration />}
          <Result
            query={pending}
            layout="table"
            permission={member ? "member:manage" : undefined}
            failure="Could not load pending invitations."
          >
            {(rows) => (
              <Suspense fallback={<Loading layout="table" />}>
                <Pending
                  rows={rows}
                  member={member}
                  button={button}
                  created={created}
                  act={(row, revoke) => {
                    warn(false);
                    announce(undefined);
                    if (revoke) ask(row);
                    else open(row);
                  }}
                />
              </Suspense>
            )}
          </Result>
        </div>
      )}
      {revoke && (
        <Suspense fallback={null}>
          <Revoke member={member} row={revoke} close={() => ask(undefined)} missing={() => warn(true)} />
        </Suspense>
      )}
      {dialog !== undefined && (
        <Suspense fallback={null}>
          <Invite
            member={member}
            pending={pending.data}
            row={typeof dialog === "string" ? undefined : dialog}
            initial={typeof dialog === "string" ? dialog : undefined}
            close={() => open(undefined)}
            done={done}
          />
        </Suspense>
      )}
    </>
  );
}

function Registration() {
  const config = useConfig();
  return config.data?.registration === "open" ? (
    <p className="content">
      Registration is open on this instance. A person needs no invitation to create an account.
    </p>
  ) : null;
}
