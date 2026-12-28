import { useState } from "react";
import { Button, Combo, Choose, Empty, Form, Panel, Time, initials, Name } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import {
  api,
  useSubmission,
  collection,
  members,
  projectList,
  refresh,
  useCollection,
  useOnline,
  type Project,
  type Schema,
} from "../../api/client";
import { Result } from "../../api/Feedback";
import { Confirm, Filter, Clear } from "../../shell/List";
import { usePage } from "../../shell/location";
import { Header } from "../../shell/Header";
import { Submit } from "../../shell/Submit";
import { accountList, amount, directory, teamList, useRoles, type Scope } from "../data";
import { Identity, refused, toast, useChange, useUndo } from "../Actions";
import { RoleChoice } from "../roles/Permissions";

type Holder = Schema["ProjectAccess"]["holder"];
type Grant = Schema["HolderAccess"] | Schema["ProjectAccess"];
const kinds = { member: "Member", team: "Team", service_account: "Service account" };
type Props = { scope: Scope; holder?: Holder; project?: Project; rows: Grant[] };
const grantPath = (org: string, project: string, access_id: string) => ({
  path: { org, project, access_id },
});
export function useHolderProjects(org: string, type: Holder["type"], id: string, enabled = true) {
  return useCollection(
    collection<Schema["HolderAccess"]>(
      directory(org) + (type === "team" ? "/teams/" : "/service-accounts/") + id + "/projects",
      (query, signal) =>
        type === "team"
          ? api.GET("/orgs/{org}/teams/{team_id}/projects", {
              params: { path: { org, team_id: id }, query },
              signal,
            })
          : api.GET("/orgs/{org}/service-accounts/{service_account_id}/projects", {
              params: { path: { org, service_account_id: id }, query },
              signal,
            }),
    ),
    enabled,
  );
}
export function HolderProjects({ scope, holder }: { scope: Scope; holder: Holder }) {
  const list = useHolderProjects(scope.member.organization.id, holder.type, holder.id);
  return (
    <Result query={list} layout="table">
      {(rows) => <GrantTable scope={scope} holder={holder} rows={rows} />}
    </Result>
  );
}
export function GrantTable(props: Props) {
  const { scope, holder, project, rows } = props;
  const org = scope.member.organization.id;
  const projects = useCollection(projectList(org), !project);
  const all = project ? [project] : (projects.data ?? []);
  const grantable = all.filter((p) => p.permissions.includes("project:grant"));
  const read = scope.member.permissions.includes("member:read");
  const teams = useCollection(
    teamList(org),
    !!project && read && rows.some((r) => "holder" in r && r.holder.type === "team"),
  );
  const { search } = usePage();
  const filter = project ? search.get("q")?.toLowerCase() : "";
  const roles = useRoles(org, read);
  const online = useOnline();
  const [change, edit] = useState<string>();
  const [remove, ask] = useState<Grant>();
  const [give, show] = useState(false);
  const undo = useUndo(org);
  const target = (r: Grant) => ("holder" in r ? r.holder : holder!);
  const at = (r: Grant) => ("project" in r ? r.project : project!);
  const kind = (r: Grant) => {
    const h = target(r);
    const team = h.type === "team" && teams.data?.find((t) => t.id === h.id);
    return team ? "Team · " + amount(team.member_count, "member") : kinds[h.type];
  };
  const visible = filter
    ? rows.filter((r) => [target(r).name, kind(r), r.role.name].join(" ").toLowerCase().includes(filter))
    : rows;
  const allowed = (r: Grant) => grantable.find((p) => p.id === at(r).id);
  const self = (r: Grant) => target(r).type === "member" && target(r).id === scope.me.user.id;
  const update = (r: Grant, role_id: string) =>
    api.PATCH("/orgs/{org}/projects/{project}/access/{access_id}", {
      params: grantPath(org, at(r).id, r.id),
      body: { role_id },
    });
  const job = useChange(
    org,
    async ({ row, id }: { row: Grant; id: string }) => update(row, id),
    (_, { row }) => {
      edit(undefined);
      undo.offer("Role changed for " + target(row).name, () => update(row, row.role.id));
    },
  );
  return (
    <>
      {!!grantable.length && (
        <Header>
          <Button variant="primary" icon="add" isDisabled={!online} onPress={() => show(true)}>
            Give access
          </Button>
        </Header>
      )}
      {project && !!rows.length && (
        <div className="toolbar">
          <Filter label="Filter access" />
        </div>
      )}
      <div className="table-scroll">
        {rows.length && !visible.length ? (
          <Clear noun="entries" />
        ) : visible.length ? (
          <Table
            label="Project access"
            rows={visible}
            id={(r) => r.id}
            rowName={(r) => (project ? target(r).name : at(r).name)}
            columns={[
              {
                label: project ? "Who" : "Project",
                sort: (r) => ("holder" in r ? r.holder.name : r.project.name),
                render: (r) =>
                  "holder" in r ? (
                    r.holder.type === "member" ? (
                      <div className="row">
                        <span className="avatar">{initials(r.holder.name)}</span>
                        <Name value={r.holder.name} />
                      </div>
                    ) : (
                      <Identity icon={r.holder.type === "team" ? "profile-2user" : "cpu"} item={r.holder} />
                    )
                  ) : (
                    <Identity icon="folder-2" item={r.project} />
                  ),
              },
              ...(project ? [{ label: "Kind", render: kind, hide: "phone" as const }] : []),
              {
                label: "Role",
                sort: (r) => r.role.name,
                render: (r) =>
                  change === r.id ? (
                    <div className="stack tight">
                      <Result inline query={roles}>
                        {(rs) => (
                          <RoleChoice
                            roles={rs}
                            kind="project"
                            permissions={allowed(r)?.permissions ?? []}
                            value={job.isPending ? job.variables.id : r.role.id}
                            onChange={(id) => job.mutate({ row: r, id })}
                            disabled={job.isPending || !online}
                          />
                        )}
                      </Result>
                      {refused(job.error)}
                      <Button
                        size="sm"
                        variant="link"
                        isDisabled={job.isPending}
                        onPress={() => edit(undefined)}
                      >
                        Cancel
                      </Button>
                    </div>
                  ) : (
                    r.role.name
                  ),
              },
              {
                label: "Given",
                render: (r) => <Time day value={r.created_at} />,
                sort: (r) => r.created_at,
                hide: "phone",
              },
            ]}
            actions={
              grantable.length || rows.some(self)
                ? (r) => [
                    !!allowed(r) &&
                      read &&
                      !self(r) && {
                        label: "Change role",
                        icon: "edit-2",
                        disabled: !online,
                        run: () => {
                          job.reset();
                          edit(r.id);
                        },
                      },
                    (!!allowed(r) || self(r)) && {
                      label: "Remove access",
                      icon: "minus-circle",
                      danger: true,
                      disabled: !online,
                      run: () => ask(r),
                    },
                  ]
                : undefined
            }
          />
        ) : (
          <Empty
            icon="lock"
            title={
              project
                ? "Nobody was given access to " + project.name + " alone."
                : holder?.type === "team"
                  ? "This team has no access yet, so being in it changes nothing."
                  : holder!.name + " has no project access."
            }
          >
            {project && grantable.length ? "Give access to add a role for this project." : null}
          </Empty>
        )}
        {project && (
          <p className="content small muted">
            People and service accounts can also reach this project through their organization role. They are
            not in this list.
          </p>
        )}
      </div>
      {!project && (
        <div className="status">
          {rows.length} {rows.length === 1 ? "project" : "projects"}
        </div>
      )}
      {remove && (
        <Confirm
          title={"Remove " + target(remove).name + "'s access to \"" + at(remove).slug + '"?'}
          action="Remove access"
          close={() => ask(undefined)}
          failure={(e) => refused(e)}
          run={async () => {
            await api.DELETE("/orgs/{org}/projects/{project}/access/{access_id}", {
              params: grantPath(org, at(remove).id, remove.id),
            });
            await refresh(directory(org) + "/");
            toast("Access removed");
          }}
        >
          {target(remove).type === "team" ? "Members of " + target(remove).name : target(remove).name} lose
          {target(remove).type === "team" ? "" : "s"} the rights of {remove.role.name} in {at(remove).name}.
          What they have from their organization role or another team stays.
        </Confirm>
      )}
      {give && <Give {...props} close={() => show(false)} />}
      {undo.message}
    </>
  );
}
export function Give({ scope, holder, project, rows, close }: Props & { close: () => void }) {
  const org = scope.member.organization.id;
  const read = scope.member.permissions.includes("member:read");
  const projects = useCollection(projectList(org), !project);
  const roles = useRoles(org, read);
  const people = useCollection(members(org), !!project && read);
  const teams = useCollection(teamList(org), !!project && read);
  const accounts = useCollection(accountList(org), !!project && read);
  const createRequest = useSubmission<Schema["GiveProjectAccessRequest"]>();
  const [who, choose] = useState("");
  const [filter, setFilter] = useState("");
  const [where, setProject] = useState("");
  const [role_id, setRole] = useState("");
  const all: Holder[] = [
    ...(people.data?.map((m) => ({ type: "member" as const, id: m.user_id, name: m.name })) ?? []),
    ...(teams.data?.map((t) => ({ ...t, type: "team" as const })) ?? []),
    ...(accounts.data?.map((a) => ({ ...a, type: "service_account" as const })) ?? []),
  ];
  const current = project ?? projects.data?.find((p) => p.id === where);
  const target = holder ?? all.find((h) => h.id === who);
  const online = useOnline();
  const job = useChange(
    org,
    async () => {
      if (!target || !current) return;
      await api.POST("/orgs/{org}/projects/{project}/access", {
        params: { path: { org, project: current.id } },
        ...createRequest({ holder: { type: target.type, id: target.id }, role_id }),
      });
    },
    () => {
      close();
      toast("Access given");
    },
  );
  const enabled = online && target && current && role_id;
  return (
    <Panel compact title="Give access" locked={job.isPending} close={close}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (enabled) job.mutate();
        }}
      >
        {!read ? (
          <p>
            Your role cannot read the members of {scope.member.organization.name}. Ask an owner for{" "}
            <code>member:read</code>.
          </p>
        ) : (
          <>
            {project ? (
              <Result inline query={people}>
                {() => (
                  <Result inline query={teams}>
                    {() => (
                      <Result inline query={accounts}>
                        {() => (
                          <Combo
                            name="holder"
                            label="Who"
                            placeholder="Find a person, team or service account"
                            onInputChange={setFilter}
                            onChange={choose}
                            options={all
                              .filter(
                                (h) =>
                                  h.id !== scope.me.user.id &&
                                  !rows.some((r) => "holder" in r && r.holder.id === h.id) &&
                                  h.name.toLowerCase().includes(filter.toLowerCase()),
                              )
                              .map((h) => ({
                                id: h.id,
                                label: h.name + " · " + kinds[h.type],
                                icon: (
                                  { member: "people", team: "profile-2user", service_account: "cpu" } as const
                                )[h.type],
                              }))}
                          />
                        )}
                      </Result>
                    )}
                  </Result>
                )}
              </Result>
            ) : (
              <Result query={projects} inline>
                {(list) => (
                  <Choose
                    label="Project"
                    value={where}
                    placeholder="Choose a project"
                    onChange={(p) => {
                      setProject(p);
                      setRole("");
                    }}
                    options={list
                      .filter(
                        (p) =>
                          p.permissions.includes("project:grant") &&
                          !rows.some((r) => "project" in r && !r.team && r.project.id === p.id),
                      )
                      .map((p) => ({ id: p.id, label: p.name }))}
                  />
                )}
              </Result>
            )}
            <Result inline query={roles}>
              {(rs) => (
                <RoleChoice
                  roles={rs}
                  permissions={current?.permissions ?? scope.member.permissions}
                  kind="project"
                  value={role_id}
                  onChange={setRole}
                  disabled={!current}
                />
              )}
            </Result>
            <small>In a project, only Projects, Buckets, Objects and Share links count.</small>
            {refused(job.error, "project access")}
          </>
        )}
        <Submit action="Give access" pending={job.isPending} close={close} disabled={!enabled} />
      </Form>
    </Panel>
  );
}
