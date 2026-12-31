import { lazy, Suspense, useState } from "react";
import { flushSync } from "react-dom";
import { Link } from "@tanstack/react-router";
import { Button, Check, Loading, Notice } from "@parcel/ui";
import { members, useCollection, useOnline } from "../api/client";
import { Denied, Result } from "../api/Feedback";
import { twoStepSignIn } from "../auth/steps/Terms";
import { usePage } from "../shell/location";
import { Header } from "../shell/Header";
import { orgRoot, type Scope } from "./data";
import { invitations, type Invitation } from "./invitations/data";
import s from "./invitations/Pending.module.css";
import nav from "../admin/Admin.module.css";

import layout from "../activity/Activity.module.css";
import { List } from "./MemberList";
const MemberAccess = lazy(() => import("./grants/MemberAccess").then((m) => ({ default: m.MemberAccess })));
const Pending = lazy(() => import("./invitations/Pending"));
const Revoke = lazy(() => import("./invitations/Revoke"));
const Invite = lazy(() => import("./invitations/InviteMember"));

export default function Members(scope: Scope) {
  const { member } = scope;
  const { path, go } = usePage();
  const base = orgRoot(member) + "/members";
  const tab = base + "/invitations";
  const org = member.organization.id;
  const allowed = member.permissions.includes("member:read");
  const manage = allowed && member.permissions.includes("member:manage");
  const online = useOnline();
  const people = useCollection(members(org), manage);
  const pending = useCollection(invitations(org), manage);
  const [dialog, open] = useState<"new" | Invitation>();
  const [missing, warn] = useState(false);
  const [created, announce] = useState<string>();
  const [revoke, ask] = useState<Invitation>();
  const button = (
    <Button
      variant="primary"
      isDisabled={!online}
      onPress={() => {
        warn(false);
        announce(undefined);
        open("new");
      }}
    >
      Invite member
    </Button>
  );
  async function done(id: string) {
    flushSync(() => open(undefined));
    if (path !== tab) await go(tab);
    announce(id);
  }
  return (
    <>
      {manage && (
        <>
          <Header>{button}</Header>
          <nav aria-label="Members" className={nav.tabs}>
            <Link to={base} activeOptions={{ exact: true, includeSearch: false }}>
              Members {!people.error && people.data?.length}
            </Link>
            <Link to={tab}>Invitations {!pending.error && pending.data?.length}</Link>
          </nav>
          <span className="sr" role="status">
            {created && "Invitation created"}
          </span>
        </>
      )}
      {!allowed ? (
        <Denied permission="member:read" />
      ) : path !== tab ? (
        <Directory {...scope} />
      ) : !manage ? (
        <Denied permission="member:manage" />
      ) : (
        <div className={"table-scroll " + s.list}>
          {missing && (
            <div className="content">
              <Notice tone="caution">
                No invitation was revoked. It was accepted, replaced or revoked already, or it had expired.
              </Notice>
            </div>
          )}
          <Result
            query={pending}
            layout="table"
            permission="member:manage"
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
      {dialog && (
        <Suspense fallback={<Loading />}>
          <Invite
            member={member}
            pending={pending.data}
            row={dialog === "new" ? undefined : dialog}
            close={() => open(undefined)}
            done={done}
          />
        </Suspense>
      )}
    </>
  );
}

function Directory(scope: Scope) {
  const { member, me } = scope;
  const { search, update } = usePage();
  const manage = member.permissions.includes("member:manage");
  const filter = manage && search.get("without_two_step") === "true";
  const list = useCollection(members(member.organization.id, filter));
  const selected = list.data?.find((m) => m.user_id === search.get("member"));
  return (
    <div className={layout.layout}>
      <div className="scroll grow">
        <div className="content">
          {manage && (
            <div>
              <Check
                isSelected={filter}
                onChange={(on) => update({ without_two_step: on ? "true" : undefined })}
              >
                <span>Without {twoStepSignIn}</span>
              </Check>
            </div>
          )}
          <Result inline query={list} layout="table">
            {(rows) =>
              rows.length ? (
                <List rows={rows} manage={manage} self={me.user.id} open />
              ) : (
                <p>{filter ? <>Every member uses {twoStepSignIn}.</> : "No members."}</p>
              )
            }
          </Result>
        </div>
      </div>
      {selected && (
        <Suspense fallback={null}>
          <MemberAccess
            key={selected.user_id}
            scope={scope}
            person={selected}
            close={() => update({ member: undefined })}
          />
        </Suspense>
      )}
    </div>
  );
}
