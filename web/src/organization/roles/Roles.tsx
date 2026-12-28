import { useRef, useState } from "react";
import { useBlocker } from "@tanstack/react-router";
import { Button, Choose, Copy, Field, Form, Notice, Panel, Tag } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { api, useSubmission, type Schema, refresh, useOnline } from "../../api/client";
import { Denied, Result, Unavailable } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { Clear, Confirm, Filter } from "../../shell/List";
import { usePage } from "../../shell/location";
import { Identity, problem, refused, toast, useChange } from "../Actions";
import { directory, orgRoot, useRoles, type Scope } from "../data";
import { describe, Permissions } from "./Permissions";
import { holds, fromRole, type Role, type Permission } from "./rights";

function held({ holders: h, assigned }: Role, review = false) {
  const counts = [
    h.members && h.members + " member" + (h.members === 1 ? "" : "s"),
    h.teams && (review ? "the members of " : "") + h.teams + " team" + (h.teams === 1 ? "" : "s"),
    h.service_accounts && h.service_accounts + " service account" + (h.service_accounts === 1 ? "" : "s"),
  ].filter((x): x is string => !!x);
  return counts.length
    ? new Intl.ListFormat("en").format(counts)
    : assigned
      ? "Open invitations only"
      : "Nobody";
}
function holders(role: Role, verb: "have" | "get") {
  const h = role.holders;
  const one = h.members + h.teams + h.service_accounts === 1 && (verb === "have" || !h.teams);
  if (!h.members && !h.teams && !h.service_accounts) return "Only open invitations have this role.";
  return (
    held(role, verb === "get") +
    (verb === "have"
      ? one
        ? " has it."
        : " have it."
      : one
        ? " gets these rights with their next request."
        : " get these rights with their next request.")
  );
}
export default function Roles({ member, id }: { id?: string } & Scope) {
  const org = member.organization.id;
  const root = orgRoot(member) + "/roles";
  const { go, search } = usePage();
  const online = useOnline();
  const [remove, set] = useState<Role>();
  const can = member.permissions.includes("role:manage");
  const read = member.permissions.includes("member:read");
  const query = useRoles(org, read);
  if (!read || (!can && id === "create"))
    return <Denied permission={!read ? "member:read" : "role:manage"} />;
  const duplicate = (r: Role) => go(root + "/create?from=" + r.id);
  const close = () => set(undefined);
  return (
    <>
      <Result query={query} layout={id ? "form" : "table"} permission="member:read">
        {(roles) => {
          const role = roles.find((r) => r.key === id);
          if (id && id !== "create" && !role)
            return (
              <div className="content">
                <Unavailable back={() => go(root)} label="Back to Roles">
                  This role no longer exists.
                </Unavailable>
              </div>
            );
          if (id)
            return <Editor role={role} roles={roles} member={member} duplicate={duplicate} remove={set} />;
          const filter = search.get("q")?.toLowerCase() ?? "";
          const rows = roles.filter((r) => (r.name + " " + r.description).toLowerCase().includes(filter));
          return (
            <>
              {can && (
                <Header>
                  <Button
                    variant="primary"
                    icon="add"
                    isDisabled={!online}
                    onPress={() => go(root + "/create")}
                  >
                    Create role
                  </Button>
                </Header>
              )}
              <div className="toolbar">
                <Filter label="Filter roles" />
              </div>
              <div className="table-scroll">
                {rows.length ? (
                  <Table
                    label="Roles"
                    rows={rows}
                    id={(r) => r.id}
                    rowName={(r) => r.name}
                    open={(r) => go(root + "/" + r.key)}
                    columns={[
                      {
                        label: "Role",
                        render: (r) => <Identity item={r} icon="user-tag" />,
                        sort: (r) => r.name,
                      },
                      {
                        label: "Kind",
                        render: (r) => <Tag>{r.built_in ? "Built-in" : "Custom"}</Tag>,
                        hide: "phone",
                      },
                      { label: "Held by", render: (r) => held(r), sort: (r) => r.assigned },
                      {
                        label: "Permissions",
                        render: (r) => r.permissions.length,
                        numeric: true,
                        hide: "tablet",
                      },
                    ]}
                    actions={
                      can
                        ? (r) => [
                            { label: "Duplicate", icon: "copy", run: () => duplicate(r) },
                            !r.built_in &&
                              holds(member.permissions, r) && {
                                label: "Delete role",
                                icon: "trash",
                                danger: true,
                                disabled: !online,
                                run: () => set(r),
                              },
                          ]
                        : undefined
                    }
                  />
                ) : (
                  <Clear noun="roles" />
                )}
                {!filter && !roles.some((r) => !r.built_in) && (
                  <p className="content muted">
                    No custom roles yet. A custom role gives exactly the permissions you tick.
                  </p>
                )}
              </div>
              <div className="status">{rows.length} roles</div>
            </>
          );
        }}
      </Result>
      {remove &&
        (remove.assigned ? (
          <Panel title={'Role "' + remove.name + '" is in use'} close={close} compact>
            <div className="stack">
              <p>
                {holders(remove, "have")} Give{" "}
                {remove.holders.service_accounts === 1 && !remove.holders.members && !remove.holders.teams
                  ? "it"
                  : "them"}{" "}
                another role first.
              </p>
              <p>Members, Teams, Service accounts and the Access page of each project show who has it.</p>
              <div className="actions">
                <Button onPress={close}>Close</Button>
              </div>
            </div>
          </Panel>
        ) : (
          <Confirm
            title={'Delete role "' + remove.name + '"?'}
            action="Delete role"
            run={async () => {
              await api.DELETE("/orgs/{org}/roles/{role_id}", {
                params: { path: { org, role_id: remove.id } },
              });
              if (id) await go(root, true);
              await refresh(directory(org) + "/roles");
              toast("Role deleted");
            }}
            close={close}
            stop={(e) => problem(e)?.code === "role_in_use"}
            failure={(e) => (
              <>
                {refused(e)}
                {problem(e)?.code === "role_in_use" && (
                  <p>You cannot see who has it. An owner of {member.organization.name} can.</p>
                )}
              </>
            )}
          >
            Nobody has it. Deleting it cannot be undone.
          </Confirm>
        ))}
    </>
  );
}
type EditorProps = Pick<Scope, "member"> & {
  role?: Role;
  roles: Role[];
  duplicate: (r: Role) => void;
  remove: (r: Role) => void;
};
function Editor({ member, role, roles, duplicate, remove }: EditorProps) {
  const { go, search } = usePage();
  const org = member.organization.id,
    root = orgRoot(member) + "/roles";
  const online = useOnline();
  const available = member.permissions;
  const can = available.includes("role:manage");
  const createRequest = useSubmission<Schema["CreateRoleRequest"]>();
  const [base, accept] = useState(role);
  const source = roles.find((r) => r.id === search.get("from"));
  const [start, setStart] = useState(source?.id ?? "none");
  const initial = roles.find((r) => r.id === start);
  const allowed = (r?: Role) => fromRole(r, available);
  const cut = initial ? initial.permissions.length - allowed(initial).length : 0;
  const [name, setName] = useState(base?.name ?? (source ? source.name + " copy" : ""));
  const [description, setDescription] = useState(base?.description ?? source?.description ?? "");
  const [permissions, set] = useState<Permission[]>(() => base?.permissions ?? allowed(source));
  const [review, show] = useState(false);
  const [conflict, warn] = useState(false);

  const leaving = useRef(false);
  const added = permissions.filter((p) => !base?.permissions.includes(p));
  const removed = base?.permissions.filter((p) => !permissions.includes(p)) ?? [];
  const changed = !!(added.length || removed.length);
  const editable = can && !base?.built_in && (!base || holds(available, base));
  const dirty =
    editable &&
    (base
      ? name !== base.name || description !== base.description || changed
      : !!(name || description || permissions.length > 1));
  useBlocker({
    disabled: !dirty,
    shouldBlockFn: () => !leaving.current && !window.confirm("Discard your unsaved role changes?"),
  });
  const job = useChange(
    org,
    async () => {
      const body = { name: name.trim(), description: description.trim(), permissions };
      try {
        return base
          ? (
              await api.PATCH("/orgs/{org}/roles/{role_id}", {
                params: { path: { org, role_id: base.id } },
                body: { ...body, expected_updated_at: base.updated_at },
              })
            ).data!
          : (await api.POST("/orgs/{org}/roles", { params: { path: { org } }, ...createRequest(body) }))
              .data!;
      } catch (error) {
        const p = problem(error as Error);
        if (base && p?.code === "role_changed" && p.current_role) {
          const current = p.current_role;
          if (name === base.name) setName(current.name);
          if (description === base.description) setDescription(current.description);
          set([
            ...current.permissions.filter((p) => !removed.includes(p)),
            ...added.filter((p) => !current.permissions.includes(p)),
          ]);
          accept(current);
          warn(true);
        }
        if (p?.code !== "role_exceeds_your_own") show(false);
        throw error;
      }
    },
    (result) => {
      show(false);
      warn(false);
      toast(base ? "Role saved" : "Role created");
      if (!base) {
        leaving.current = true;

        void go(root + "/" + result.key, true);
      } else {
        accept(result);
        set(result.permissions);
        setName(result.name);
        setDescription(result.description);
      }
    },
  );
  const issue = problem(job.error);
  const code = issue?.code;
  const field = (name: string) => issue?.errors?.find((e) => e.field === name)?.detail;
  const taken = code === "name_taken";
  const action = base ? "Save changes" : "Create role";
  const submit = () => {
    if (base?.assigned && changed) show(true);
    else job.mutate();
  };
  const error =
    taken || code === "role_changed" ? null : refused(job.error, "role", undefined, ["name", "description"]);
  const button = (
    <Button
      variant="primary"
      icon={base ? undefined : "add"}
      isDisabled={!dirty || !online || !name.trim()}
      pending={job.isPending}
      onPress={submit}
    >
      {action}
    </Button>
  );
  return (
    <div className="scroll">
      <div className="content form">
        <Header>
          {editable ? (
            button
          ) : can && base ? (
            <Button isDisabled={!online} icon="copy" onPress={() => duplicate(base)}>
              Duplicate role
            </Button>
          ) : null}
        </Header>
        <Form
          className="stack"
          onSubmit={(e) => {
            e.preventDefault();
            if (dirty && online && name.trim()) submit();
          }}
        >
          {editable ? (
            <>
              <Field
                label="Name"
                isRequired
                maxLength={100}
                value={name}
                onChange={(v) => {
                  setName(v);
                  if (taken) job.reset();
                }}
                error={taken ? "A role with this name exists." : field("name")}
              />
              {!base && (
                <Choose
                  label="Start from"
                  value={start}
                  onChange={(id) => {
                    setStart(id);
                    set(allowed(roles.find((r) => r.id === id)));
                  }}
                  options={[
                    { id: "none", label: "Nothing" },
                    ...roles.map((r) => ({ id: r.id, label: r.name })),
                  ]}
                />
              )}
              {!base && initial && cut > 0 && (
                <small>
                  Started from {initial.name}, without {cut} permissions you cannot give.
                </small>
              )}
              <Field
                label="Description"
                error={field("description")}
                value={description}
                onChange={setDescription}
                maxLength={500}
              />
            </>
          ) : (
            base && (
              <>
                <h2>{base.name}</h2>
                {base.description && <p>{base.description}</p>}
                {base.key === "project-member" && (
                  <p>
                    A member with this role sees only the projects they are given. Give access on a project's
                    Access page, or add the member to a team that has it.
                  </p>
                )}
                <p className="muted">
                  {base.built_in
                    ? "Built-in roles cannot be changed."
                    : can
                      ? "This role has permissions you do not have, so you cannot change it."
                      : "You can read this role."}
                </p>
              </>
            )
          )}
          {base && (
            <div className="stack tight">
              <small>Role ID</small>
              <div className="row">
                <code>{base.id}</code>
                <Copy value={base.id} label="Copy role ID" />
              </div>
              <div>Held by · {held(base)}</div>
            </div>
          )}
          {conflict && base && (
            <Notice tone="caution">
              <div className="stack tight">
                <b>Not saved. This role changed while you were editing.</b>
                <p>
                  Current role · {base.name}
                  {base.description && " · " + base.description}
                </p>
                <small>{base.permissions.map(describe).join(" · ")}</small>
              </div>
            </Notice>
          )}
          {!review && error}
          <Permissions
            value={permissions}
            available={available}
            onChange={editable ? set : undefined}
            builtIn={base?.built_in}
          />
          {base && editable && (
            <div className="row between">
              <Button icon="copy" onPress={() => duplicate(base)}>
                Duplicate role
              </Button>
              <Button icon="trash" isDisabled={!online || dirty} onPress={() => remove(base)}>
                Delete role
              </Button>
            </div>
          )}
        </Form>
        {review && base && (
          <Panel
            title={'Save changes to "' + base.name + '"?'}
            locked={job.isPending}
            close={() => show(false)}
          >
            <div className="stack">
              <p>
                {holders(base, "get")}
                {base.holders.service_accounts > 0 && " Their keys change with them."}
              </p>
              {!!added.length && (
                <p>
                  <strong>Added</strong> {added.map(describe).join(" · ")}
                </p>
              )}
              {!!removed.length && (
                <p>
                  <strong>Removed</strong> {removed.map(describe).join(" · ")}
                </p>
              )}
              {member.role.id === base.id && (
                <Notice tone="caution">This is your own role. What you remove, you lose too.</Notice>
              )}
              {error}
              <div className="actions">
                <Button isDisabled={job.isPending} onPress={() => show(false)}>
                  Cancel
                </Button>
                <Button
                  variant="primary"
                  pending={job.isPending}
                  isDisabled={!online}
                  onPress={() => job.mutate()}
                >
                  Save changes
                </Button>
              </div>
            </div>
          </Panel>
        )}
      </div>
    </div>
  );
}
