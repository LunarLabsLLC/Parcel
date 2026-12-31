import { lazy, Suspense } from "react";
import { Check } from "@parcel/ui";
import { members, useCollection } from "../api/client";
import { Denied, Result } from "../api/Feedback";
import { twoStepSignIn } from "../auth/steps/Terms";
import { usePage } from "../shell/location";
import { orgRoot, type Scope } from "./data";
import Invitations from "./invitations/Invitations";
import layout from "../activity/Activity.module.css";
import { List } from "./MemberList";
const MemberAccess = lazy(() => import("./grants/MemberAccess").then((m) => ({ default: m.MemberAccess })));

export default function Members(scope: Scope) {
  const { member } = scope;
  const { path } = usePage();
  const allowed = member.permissions.includes("member:read");
  const manage = allowed && member.permissions.includes("member:manage");
  const people = useCollection(members(member.organization.id), manage);
  if (!allowed) return <Denied permission="member:read" />;
  if (!manage)
    return path === orgRoot(member) + "/members/invitations" ? (
      <Denied permission="member:manage" />
    ) : (
      <Directory {...scope} />
    );
  return (
    <Invitations member={member} count={people.error ? undefined : people.data?.length}>
      {() => <Directory {...scope} />}
    </Invitations>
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
