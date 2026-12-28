import { Check } from "@parcel/ui";
import { members, useCollection } from "../api/client";
import { Denied, Result } from "../api/Feedback";
import { twoStepSignIn } from "../auth/steps/Terms";
import { usePage } from "../shell/location";
import type { Scope } from "./data";
import { MemberAccess } from "./grants/MemberAccess";
import layout from "../activity/Activity.module.css";
import { List } from "./MemberList";
export default function Members(scope: Scope) {
  const { member, me } = scope;
  const { search, update } = usePage();
  const manage = member.permissions.includes("member:manage");
  const allowed = member.permissions.includes("member:read");
  const filter = manage && search.get("without_two_step") === "true";
  const list = useCollection(members(member.organization.id, filter), allowed);
  const selected = list.data?.find((m) => m.user_id === search.get("member"));
  if (!allowed) return <Denied permission="member:read" />;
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
        <MemberAccess
          key={selected.user_id}
          scope={scope}
          person={selected}
          close={() => update({ member: undefined })}
        />
      )}
    </div>
  );
}
