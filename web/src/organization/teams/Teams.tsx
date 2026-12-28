import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Actions, Button, Empty, Tag, Tile, Time, type Action } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { api, useSubmission, refresh, useCollection, useGet, useOnline, type Schema } from "../../api/client";
import { Denied, Result, Unavailable } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { Clear, Confirm, Filter } from "../../shell/List";
import { usePage } from "../../shell/location";
import { Details, Identity, problem, refused, toast } from "../Actions";
import { amount, directory, orgRoot, teamList, type Scope } from "../data";
import { HolderProjects, useHolderProjects } from "../grants/Grants";
import { People, usePeople } from "./People";
import nav from "../../admin/Admin.module.css";

type Team = Schema["Team"];
export default function Teams({ id, ...scope }: Scope & { id?: string }) {
  const { member } = scope,
    org = member.organization.id;
  const root = orgRoot(member) + "/teams";
  const { go, search, path } = usePage();
  const list = useCollection(teamList(org));
  const current = useGet(
    directory(org) + "/teams/" + id,
    (signal) => api.GET("/orgs/{org}/teams/{team_id}", { params: { path: { org, team_id: id! } }, signal }),
    !!id,
  );
  const manager = member.permissions.includes("team:manage");
  const people = usePeople(org, id ?? "", !!id && !!current.data);
  const leads = people.data?.filter((p) => p.lead) ?? [];
  const projects = useHolderProjects(
    org,
    "team",
    id ?? "",
    !!id && !!current.data && (manager || !!current.data?.you_lead),
  );
  const online = useOnline();
  const createRequest = useSubmission<Schema["CreateTeamRequest"]>();
  const [edit, set] = useState<Team | "new">();
  const [remove, ask] = useState<Team>();
  const close = () => set(undefined);
  const item = edit !== "new" ? edit : undefined;
  const menu = (team: Team): (Action | false)[] => [
    (manager || team.you_lead) && {
      label: "Edit details",
      icon: "edit-2",
      disabled: !online,
      run: () => set(team),
    },
    manager && { label: "Delete team", icon: "trash", danger: true, disabled: !online, run: () => ask(team) },
  ];
  const create = manager ? (
    <Button variant="primary" icon="add" isDisabled={!online} onPress={() => set("new")}>
      Create team
    </Button>
  ) : null;
  if (id && problem(current.error)?.status === 404)
    return (
      <Unavailable back={() => go(root)} label="Teams">
        This team no longer exists.
      </Unavailable>
    );
  return (
    <>
      {id ? (
        <Result query={current} permission="member:read">
          {(team) => {
            const edit = manager || team.you_lead;
            const access = path.endsWith("/access");
            const base = root + "/" + team.id;
            return (
              <>
                <div className="toolbar">
                  <Tile icon="profile-2user" size="md" />
                  <div className="grow stack tight">
                    <h2>{team.name}</h2>
                    <small>
                      {amount(people.data?.length ?? team.member_count, "member")}
                      {!!leads.length &&
                        " · led by " + new Intl.ListFormat("en").format(leads.map((m) => m.name))}
                      {!!projects.data?.length && " · access to " + amount(projects.data.length, "project")} ·
                      created <Time day value={team.created_at} />
                    </small>
                    {team.description && <p className="small">{team.description}</p>}
                    <p className="small muted">
                      A team only adds access. To keep someone to some projects, give them the role Project
                      Member.
                    </p>
                  </div>
                  {edit && <Actions label="Team actions" items={menu(team)} />}
                </div>
                {edit && (
                  <nav aria-label="Team" className={nav.tabs}>
                    <Link to={base} activeOptions={{ exact: true, includeSearch: false }}>
                      Members {people.data?.length ?? team.member_count}
                    </Link>
                    <Link to={base + "/access"}>Project access {projects.data?.length}</Link>
                  </nav>
                )}
                {access ? (
                  edit ? (
                    <HolderProjects scope={scope} holder={{ type: "team", id, name: team.name }} />
                  ) : (
                    <Denied permission="team:manage" />
                  )
                ) : (
                  <People scope={scope} team={team} />
                )}
              </>
            );
          }}
        </Result>
      ) : (
        <Result query={list} layout="table" permission="member:read">
          {(teams) => {
            const filter = search.get("q")?.toLowerCase() ?? "";
            const rows = teams.filter((t) => (t.name + " " + t.description).toLowerCase().includes(filter));
            return !teams.length ? (
              <Empty icon="profile-2user" title="No teams yet" action={create}>
                A team gives several members the same access to a project.
              </Empty>
            ) : (
              <>
                <Header>{create}</Header>
                <div className="toolbar">
                  <Filter label="Filter teams" />
                </div>
                <div className="table-scroll">
                  {!rows.length ? (
                    <Clear noun="teams" />
                  ) : (
                    <Table
                      label="Teams"
                      rows={rows}
                      id={(t) => t.id}
                      rowName={(t) => t.name}
                      open={(t) => go(root + "/" + t.id)}
                      columns={[
                        {
                          label: "Team",
                          render: (t) => (
                            <Identity
                              item={t}
                              icon="profile-2user"
                              mark={t.you_lead && <Tag>You lead</Tag>}
                            />
                          ),
                          sort: (t) => t.name,
                        },
                        {
                          label: "Members",
                          numeric: true,
                          render: (t) => t.member_count,
                          sort: (t) => t.member_count,
                        },
                        {
                          label: "Project access",
                          render: (t) => (t.project_count ? amount(t.project_count, "project") : "None"),
                          sort: (t) => t.project_count,
                          hide: "phone",
                        },
                        {
                          label: "Created",
                          render: (t) => <Time day value={t.created_at} />,
                          sort: (t) => t.created_at,
                          hide: "tablet",
                        },
                      ]}
                      actions={manager || teams.some((t) => t.you_lead) ? menu : undefined}
                    />
                  )}
                </div>
                <div className="status">{amount(rows.length, "team")}</div>
              </>
            );
          }}
        </Result>
      )}
      {edit && (
        <Details
          org={org}
          item={item}
          kind="team"
          close={close}
          save={async (body) =>
            item
              ? (
                  await api.PATCH("/orgs/{org}/teams/{team_id}", {
                    params: { path: { org, team_id: item.id } },
                    body,
                  })
                ).data!
              : (await api.POST("/orgs/{org}/teams", { params: { path: { org } }, ...createRequest(body) }))
                  .data!
          }
          done={(team) => {
            close();
            if (!item) void go(root + "/" + team);
            toast(item ? "Team saved" : "Team created");
          }}
        />
      )}
      {remove && (
        <Confirm
          title={'Delete team "' + remove.name + '"?'}
          action="Delete team"
          close={() => ask(undefined)}
          failure={(e) => refused(e, "team")}
          run={async () => {
            await api.DELETE("/orgs/{org}/teams/{team_id}", {
              params: { path: { org, team_id: remove.id } },
            });
            if (id) await go(root, true);
            await refresh(directory(org) + "/");
            toast("Team deleted");
          }}
        >
          {amount(remove.member_count, "member")} {remove.member_count === 1 ? "loses" : "lose"} the access
          this team gave them in {amount(remove.project_count, "project")}. Their accounts and their
          organization roles stay.
        </Confirm>
      )}
    </>
  );
}
