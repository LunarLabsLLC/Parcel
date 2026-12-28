import { useState } from "react";
import { Actions, Button, Combo, Empty, Field, Form, Panel, type Action } from "@parcel/ui";
import {
  api,
  collection,
  members,
  refresh,
  useCollection,
  useOnline,
  usePaged,
  type Schema,
} from "../../api/client";
import { Result } from "../../api/Feedback";
import { Confirm, ListStatus } from "../../shell/List";
import { Header } from "../../shell/Header";
import { usePage } from "../../shell/location";
import { Submit } from "../../shell/Submit";
import { refused, toast, useChange, useUndo } from "../Actions";
import { amount, directory, orgRoot, type Scope } from "../data";
import { List } from "../MemberList";

type Person = Schema["TeamMember"];
type Props = { team: Schema["Team"]; scope: Scope };
const endpoint = "/orgs/{org}/teams/{team_id}/members/{user_id}";
const teamMembers = "/orgs/{org}/teams/{team_id}/members";
export function People({ team, scope }: Props) {
  const { me, member } = scope,
    org = member.organization.id;
  const path = { org, team_id: team.id };
  const { go } = usePage();
  const online = useOnline();
  const manager = member.permissions.includes("team:manage");
  const edit = manager || team.you_lead;
  const [add, show] = useState(false);
  const [leave, ask] = useState<"lead" | "team">();
  const key = directory(org) + "/teams/" + team.id + "/members";
  const query = usePaged([key], (query, signal) => api.GET(teamMembers, { params: { path, query }, signal }));
  const undo = useUndo(org);
  const params = (user_id: string) => ({ path: { ...path, user_id } });
  const lead = (id: string, value: boolean) =>
    api.PATCH(endpoint, { params: params(id), body: { lead: value } });
  const remove = (id: string) => api.DELETE(endpoint, { params: params(id) });
  const job = useChange(
    org,
    async ({ person, mark }: { person: Person; mark: boolean }) =>
      mark ? lead(person.user_id, !person.lead) : remove(person.user_id),
    (_, { person: m, mark }) => {
      undo.offer(
        mark
          ? m.name + (m.lead ? " no longer leads " : " now leads ") + team.name
          : "Removed " + m.name + ' from "' + team.name + '"',
        async () => {
          if (mark) await lead(m.user_id, m.lead);
          else await api.PUT(endpoint, { params: params(m.user_id) });
        },
      );
    },
  );
  function actions(m: Person) {
    const self = me.user.id === m.user_id;
    const disabled = !online || job.isPending;
    const items: (Action | false)[] = [
      self && m.lead
        ? { label: "Step down as lead", icon: "user-tag", disabled, run: () => ask("lead") }
        : manager && {
            label: m.lead ? "Remove as lead" : "Make lead",
            icon: "user-tag",
            disabled,
            run: () => job.mutate({ person: m, mark: true }),
          },
      self
        ? { label: "Leave team", icon: "logout", danger: true, disabled, run: () => ask("team") }
        : (manager || (team.you_lead && !m.lead)) && {
            label: "Remove from team",
            icon: "minus-circle",
            disabled,
            danger: true,
            run: () => job.mutate({ person: m, mark: false }),
          },
    ];
    return (
      <>
        {items.some(Boolean) && <Actions label={"Actions for " + m.name} items={items} />}
        {job.variables?.person.user_id === m.user_id && refused(job.error)}
      </>
    );
  }
  const button = edit ? (
    <Button variant="primary" icon="add" isDisabled={!online} onPress={() => show(true)}>
      Add members
    </Button>
  ) : null;
  return (
    <>
      <Result query={query} layout="table">
        {(data) => {
          const rows = data.pages.flatMap((p) => p.data);
          const leads = rows.filter((r) => r.lead);
          return rows.length ? (
            <>
              <Header>{button}</Header>
              <div className="scroll">
                <div className="content">
                  {!!leads.length && (
                    <small>
                      Led by {leads[0].name}
                      {leads.length > 1 &&
                        " and " + (leads.length - 1) + (leads.length === 2 ? " other" : " others")}
                    </small>
                  )}
                  <p className="small muted">
                    A team only adds access. To keep someone to some projects, give them the role Project
                    Member.
                  </p>
                  <List
                    rows={rows}
                    self={me.user.id}
                    actions={edit || rows.some((m) => m.user_id === me.user.id) ? actions : undefined}
                  />
                </div>
              </div>
              <ListStatus query={query} count={rows.length} />
            </>
          ) : (
            <Empty icon="people" title="No members yet" action={button}>
              Add people from {member.organization.name} to this team.
            </Empty>
          );
        }}
      </Result>
      {add && <Add team={team} scope={scope} close={() => show(false)} />}
      {leave && (
        <Confirm
          title={(leave === "lead" ? 'Step down as lead of "' : 'Leave "') + team.name + '"?'}
          action={leave === "lead" ? "Step down" : "Leave team"}
          close={() => ask(undefined)}
          failure={(e) => refused(e)}
          run={async () => {
            if (leave === "lead") await lead(me.user.id, false);
            else await remove(me.user.id);
            if (!member.permissions.includes("member:read")) await go(orgRoot(member) + "/teams", true);
            await refresh(directory(org) + "/");
          }}
        >
          {leave === "lead"
            ? "You stay in the team. Someone who manages teams has to make you a lead again."
            : "You lose the access it gave you in " +
              amount(team.project_count, "project") +
              (team.you_lead ? ", and you stop leading it." : ".")}
        </Confirm>
      )}
      {undo.message}
    </>
  );
}
function Add({ scope, team, close }: Props & { close: () => void }) {
  const { member } = scope,
    org = member.organization.id,
    team_id = team.id;
  const read = member.permissions.includes("member:read");
  const all = useCollection(members(org), read);
  const current = useCollection(
    collection(directory(org) + "/teams/" + team.id + "/members/all", (query, signal) =>
      api.GET(teamMembers, { params: { path: { org, team_id }, query }, signal }),
    ),
    read,
  );
  const [ids, set] = useState<string[]>([]);
  const [value, type] = useState("");
  const [added, count] = useState(0);
  const online = useOnline();
  const job = useChange(
    org,
    async () => {
      for (const user_id of read ? ids : [value.trim()]) {
        await api.PUT(endpoint, { params: { path: { org, team_id, user_id } } });
        count((n) => n + 1);
        set((left) => left.filter((id) => id !== user_id));
      }
    },
    () => {
      close();
      toast("Members added to " + team.name);
    },
  );
  const disabled = !online || (read ? !ids.length : !value.trim());
  return (
    <Panel title="Add members" close={close} locked={job.isPending}>
      <Form
        className="stack"
        onSubmit={(e) => {
          e.preventDefault();
          if (!disabled) job.mutate();
        }}
      >
        {read ? (
          <Result query={all} inline>
            {(people) => (
              <Result query={current} inline>
                {(rows) => (
                  <>
                    <Combo
                      name="people"
                      key={ids.length}
                      label="Members"
                      placeholder="Find a member"
                      onInputChange={type}
                      onChange={(id) => {
                        if (id && !ids.includes(id) && !job.isPending) {
                          set([...ids, id]);
                          type("");
                        }
                      }}
                      options={people
                        .filter(
                          (m) =>
                            !ids.includes(m.user_id) &&
                            !rows.some((r) => r.user_id === m.user_id) &&
                            (m.name + " " + m.email).toLowerCase().includes(value.toLowerCase()),
                        )
                        .map((m) => ({ id: m.user_id, label: m.name + " · " + m.email }))}
                    />
                    {ids.map((id) => {
                      const m = people.find((p) => p.user_id === id);
                      return (
                        <div className="row between" key={id}>
                          {m?.name}
                          <Button
                            variant="quiet"
                            icon="close"
                            tip={"Remove " + m?.name}
                            isDisabled={job.isPending}
                            onPress={() => set(ids.filter((i) => i !== id))}
                          />
                        </div>
                      );
                    })}
                  </>
                )}
              </Result>
            )}
          </Result>
        ) : (
          <Field
            label="Member ID"
            value={value}
            onChange={type}
            isRequired
            mono
            hint="Ask someone who can read Members for the member ID."
          />
        )}
        <p className="small muted">
          Each member gets this team’s access to {amount(team.project_count, "project")}.
        </p>
        {refused(
          job.error,
          "membership",
          added ? added + " added. The remaining choices are still here." : "Nobody was added.",
        )}
        <Submit pending={job.isPending} action="Add members" disabled={disabled} close={close} />
      </Form>
    </Panel>
  );
}
