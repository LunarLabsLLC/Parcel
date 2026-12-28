import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Actions, Button, Choose, Copy, Inspector, Notice, Time } from "@parcel/ui";
import { api, projectList, refresh, useCollection, useOnline, usePaged, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import { Confirm, ListStatus } from "../../shell/List";
import { orgPath, usePage } from "../../shell/location";
import { refused, toast, useChange, useUndo } from "../Actions";
import { directory, orgRoot, useRoles, type Scope } from "../data";
import { holds } from "../roles/rights";
import { RoleChoice } from "../roles/Permissions";
import { Give } from "./Grants";
type ChangeProps = { scope: Scope; item: Schema["Member"] | Schema["ServiceAccount"] };
export function ChangeRole(props: ChangeProps) {
  return useRoleEditor(props);
}
function useRoleEditor({ scope, item }: ChangeProps) {
  const { member } = scope;
  const org = member.organization.id;
  const roles = useRoles(org);
  const online = useOnline();
  const undo = useUndo(org);
  const update = async (role_id: string) => {
    const body = { role_id };
    if ("user_id" in item)
      await api.PATCH("/orgs/{org}/members/{user_id}", {
        params: { path: { org, user_id: item.user_id } },
        body,
      });
    else
      await api.PATCH("/orgs/{org}/service-accounts/{service_account_id}", {
        params: { path: { org, service_account_id: item.id } },
        body,
      });
  };
  const job = useChange(org, update, () =>
    undo.offer("Role changed for " + item.name, () => update(item.role.id)),
  );
  return (
    <div className="stack tight">
      <Result query={roles} inline>
        {(rs) => (
          <RoleChoice
            roles={rs}
            permissions={member.permissions}
            kind={"user_id" in item ? "member" : "service_account"}
            label="Organization role"
            value={job.isPending ? job.variables : item.role.id}
            onChange={(id) => job.mutate(id)}
            disabled={
              !online ||
              job.isPending ||
              !rs.some((r) => r.id === item.role.id && holds(member.permissions, r))
            }
          />
        )}
      </Result>
      {job.isPending && (
        <Button variant="quiet" pending>
          Changing role
        </Button>
      )}
      {refused(job.error)}
      {undo.message}
    </div>
  );
}
export function MemberAccess({
  scope,
  person,
  close,
}: {
  scope: Scope;
  person: Schema["Member"];
  close: () => void;
}) {
  const { member, me } = scope;
  const { go } = usePage();
  const org = member.organization.id,
    user_id = person.user_id;
  const self = user_id === me.user.id;
  const online = useOnline();
  const manage = member.permissions.includes("member:manage");
  const editor = useRoleEditor({ scope, item: person });
  const [remove, ask] = useState(false);
  const [give, show] = useState(false);
  const [project, set] = useState("");
  const projects = useCollection(projectList(org));
  const query = usePaged([directory(org) + "/members/" + user_id + "/access"], (query, signal) =>
    api.GET("/orgs/{org}/members/{user_id}/access", { params: { path: { org, user_id }, query }, signal }),
  );
  const root = orgRoot(member);
  const role = (r: Schema["RoleRef"]) => <Link to={root + "/roles/" + r.key}>{r.name}</Link>;
  const action = self ? "Leave organization" : "Remove from organization";
  const name = member.organization.name;
  const rows = query.data?.pages.flatMap((page) => page.data) ?? [];
  return (
    <>
      <Inspector
        covered={give || remove}
        title={self ? "Your access" : person.name}
        close={close}
        actions={
          (self || manage) && (
            <Actions
              label="Member actions"
              items={[
                {
                  label: action,
                  icon: "minus-circle",
                  danger: true,
                  disabled: !online,
                  run: () => ask(true),
                },
              ]}
            />
          )
        }
      >
        <div className="stack">
          <div className="stack tight">
            {self && <h2>{person.name}</h2>}
            <small>
              {person.email} · Joined <Time value={person.joined_at} day />
            </small>
          </div>
          {person.two_step === "shut_out" && (
            <Notice tone="caution">
              Shut out until they set up two-step sign-in. The access below holds again after that.
            </Notice>
          )}
          <Result inline query={query}>
            {(data) => {
              const choices = Array.from(
                new Map(rows.map((r) => [r.project.id, r.project.name])),
                ([id, label]) => ({ id, label }),
              );
              const sources = new Map<string, typeof rows>();
              for (const row of rows) {
                const id = row.team?.id ?? "direct";
                const grants = sources.get(id);
                if (grants) grants.push(row);
                else sources.set(id, [row]);
              }
              const ref = data.pages[0].role;
              const active = [
                ...new Map(
                  [ref, ...rows.filter((r) => r.project.id === project).map((r) => r.role)]
                    .filter((r) => r.key !== "project-member")
                    .map((r) => [r.id, r]),
                ).values(),
              ];
              return (
                <>
                  <div className="row between">
                    <h2>Access</h2>
                    {!self && projects.data?.some((p) => p.permissions.includes("project:grant")) && (
                      <Button isDisabled={!online} onPress={() => show(true)}>
                        Give access
                      </Button>
                    )}
                  </div>
                  {manage ? editor : <strong>Organization role</strong>}
                  <div className="row wrap">
                    {role(ref)}
                    <small>
                      {ref.key === "project-member" ? "Only projects listed below" : "Every project"}
                    </small>
                  </div>
                  {!rows.length && ref.key === "project-member" && (
                    <Notice tone="caution">No project is open to {person.name}.</Notice>
                  )}
                  {Array.from(sources, ([id, grants]) => {
                    const team = grants[0].team;
                    return (
                      <div className="stack tight" key={id}>
                        <strong>
                          {team ? <Link to={root + "/teams/" + team.id}>{team.name}</Link> : "Given directly"}
                        </strong>
                        {grants.map((r) => (
                          <div className="row wrap" key={r.id}>
                            {role(r.role)}
                            <Link to={"/" + orgPath(member.organization) + "/" + r.project.slug}>
                              {r.project.name}
                            </Link>
                          </div>
                        ))}
                      </div>
                    );
                  })}
                  {query.hasNextPage && <ListStatus query={query} count={rows.length} />}
                  {!!choices.length && (
                    <>
                      <Choose
                        label="What they can do in a project"
                        options={choices}
                        value={project}
                        placeholder="Choose a project"
                        onChange={set}
                      />
                      {project && (
                        <p>
                          {active.map((r, i) => (
                            <span key={r.id}>
                              {i > 0 && (i === active.length - 1 ? " and " : ", ")}
                              {role(r)}
                            </span>
                          ))}
                          {active.length > 1 ? " together." : "."}
                        </p>
                      )}
                    </>
                  )}
                </>
              );
            }}
          </Result>
          <div className="stack tight">
            <small>Member ID</small>
            <div className="row wrap">
              <code>{user_id}</code>
              <Copy value={user_id} label="Copy member ID" />
            </div>
          </div>
        </div>
      </Inspector>
      {give && (
        <Give
          scope={scope}
          holder={{ id: user_id, name: person.name, type: "member" }}
          rows={rows}
          close={() => show(false)}
        />
      )}
      {remove && (
        <Confirm
          title={self ? 'Leave "' + name + '"?' : "Remove " + person.name + ' from "' + name + '"?'}
          action={self ? action : "Remove member"}
          close={() => ask(false)}
          failure={(e) => refused(e)}
          run={async () => {
            await api.DELETE("/orgs/{org}/members/{user_id}", { params: { path: { org, user_id } } });
            if (self) {
              const personal = me.organizations.find((m) => m.organization.kind === "personal")?.organization;
              await go(personal ? "/?org=" + orgPath(personal) : "/orgs", true);
            } else close();
            toast(self ? "You left " + name + "." : person.name + " removed");
            await refresh(directory(org) + "/", "/me");
          }}
        >
          <p>
            {self ? "You" : "They"} lose {self ? "your" : "their"} organization role, team memberships and
            project access. All {self ? "your" : "their"} API keys and S3 access keys here are revoked at once
            and stay revoked even after rejoining. To keep automation running, make keys for a{" "}
            <Link to={root + "/service-accounts"}>service account</Link> first.
          </p>
        </Confirm>
      )}
    </>
  );
}
