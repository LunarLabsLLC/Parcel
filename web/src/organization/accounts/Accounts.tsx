import { lazy, Suspense, useState } from "react";
import { Link } from "@tanstack/react-router";
import { Actions, Button, Icon, Empty, Loading, Notice, Status, Tile, Time, type Action } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { api, useSubmission, useCollection, useGet, useOnline, type Schema } from "../../api/client";
import { Denied, Result, Unavailable } from "../../api/Feedback";
import { Header } from "../../shell/Header";
import { Clear, Filter, ListStatus } from "../../shell/List";
import { usePage } from "../../shell/location";
import { Details, Identity, problem, refused, toast, useChange } from "../Actions";
import { accountList, amount, directory, orgRoot, useNotices, useRoles, type Scope } from "../data";
import { HolderProjects } from "../grants/Grants";
import { RoleChoice } from "../roles/Permissions";

import nav from "../../admin/Admin.module.css";
const ChangeRole = lazy(() => import("../grants/MemberAccess").then((m) => ({ default: m.ChangeRole })));
const AccountAction = lazy(() => import("./AccountAction"));
const KeyForm = lazy(() => import("./KeyForm"));
const Keys = lazy(() => import("./Keys"));
const Activity = lazy(() => import("./Activity"));
type Account = Schema["ServiceAccount"];
const total = (a: Account) => a.working_key_count + a.working_s3_key_count;
const status = (a: Account) =>
  a.disabled_at ? <Status>Disabled</Status> : <Status tone="success">Active</Status>;
const days = (n: Schema["KeyNotice"]) =>
  Math.max(1, Math.ceil((Date.parse(n.expires_at) - Date.now()) / 86400000));
export default function Accounts({ id, ...scope }: Scope & { id?: string }) {
  const { member } = scope,
    org = member.organization.id;
  const root = orgRoot(member) + "/service-accounts";
  const { go, search, path } = usePage();
  const read = member.permissions.includes("member:read");
  const manage = member.permissions.includes("service_account:manage");
  const audit = member.permissions.includes("audit:read");
  const list = useCollection(accountList(org), read && !id);
  const notices = useNotices(org, manage && !id);
  const [rotation, rotate] = useState<Schema["KeyNotice"]>();
  const alerts = notices.data?.pages.flatMap((p) => p.data) ?? [];
  const unseen = alerts.filter((n) => !n.seen);
  const seen = useChange(
    org,
    async () =>
      api.POST("/orgs/{org}/key-notices/seen", {
        params: { path: { org } },
        body: { through: unseen[0].noticed_at },
      }),
    () => toast("Marked as seen"),
  );
  const query = useGet(
    directory(org) + "/service-accounts/" + id,
    (signal) =>
      api.GET("/orgs/{org}/service-accounts/{service_account_id}", {
        params: { path: { org, service_account_id: id! } },
        signal,
      }),
    read && !!id,
  );
  const online = useOnline();
  const createRequest = useSubmission<Schema["CreateServiceAccountRequest"]>();
  const [edit, set] = useState<Account | "new">();
  const [role, select] = useState("");
  const roles = useRoles(org, edit === "new");
  const [pending, ask] = useState<{ a: Account; action: "Delete" | "Enable" | "Disable" }>();
  const menu = (a: Account): Action[] => [
    { label: "Edit details", icon: "edit-2", disabled: !online, run: () => set(a) },
    {
      label: a.disabled_at ? "Enable" : "Disable",
      icon: a.disabled_at ? "tick-circle" : "minus-circle",
      disabled: !online,
      run: () => ask({ a, action: a.disabled_at ? "Enable" : "Disable" }),
    },
    {
      label: "Delete",
      icon: "trash",
      danger: true,
      disabled: !online,
      run: () => ask({ a, action: "Delete" }),
    },
  ];
  const create = manage ? (
    <Button
      icon="add"
      aria-label="Create service account"
      variant="primary"
      isDisabled={!online}
      onPress={() => {
        select("");
        set("new");
      }}
    >
      Create<span className="wide"> service account</span>
    </Button>
  ) : null;
  const close = () => set(undefined);
  const item = edit !== "new" ? edit : undefined;
  if (!read && (id || !manage)) return <Denied permission="member:read" />;
  if (id && problem(query.error)?.status === 404)
    return (
      <div className="content">
        <Unavailable back={() => go(root)} label="Service accounts">
          This service account no longer exists.
        </Unavailable>
      </div>
    );
  return (
    <>
      {id ? (
        <Result query={query} layout="table">
          {(a) => {
            const base = root + "/" + id;
            const access = path === base + "/access";
            const activity = path === base + "/activity";
            if (path === base + "/keys/create")
              return manage ? (
                <Keys scope={scope} account={a} creating />
              ) : (
                <Denied permission="service_account:manage" />
              );
            return (
              <>
                <div className="toolbar">
                  <Tile icon="cpu" size="md" />
                  <div className="stack tight grow">
                    <div className="row wrap">
                      <h2>{a.name}</h2>
                      {status(a)}
                    </div>
                    <small>
                      {a.role.name} · Created <Time day value={a.created_at} />
                    </small>
                    {a.description && <p>{a.description}</p>}
                    <p className="small muted">
                      It cannot sign in. It acts only through its keys, and every key expires.
                    </p>
                  </div>
                  {manage && <Actions label="Service account actions" items={menu(a)} />}
                </div>
                {a.disabled_at && (
                  <div className={nav.inset}>
                    <Notice tone="neutral">
                      <div className="row wrap between">
                        <span>
                          Disabled since <Time day value={a.disabled_at} />. None of its keys works, and no
                          key can be made or rotated.
                        </span>
                        {manage && (
                          <Button isDisabled={!online} onPress={() => ask({ a, action: "Enable" })}>
                            Enable
                          </Button>
                        )}
                      </div>
                    </Notice>
                  </div>
                )}
                {(manage || audit) && (
                  <nav aria-label="Service account" className={nav.tabs}>
                    <Link to={base} activeOptions={{ exact: true, includeSearch: false }}>
                      Keys
                    </Link>
                    {manage && <Link to={base + "/access"}>Access</Link>}
                    {audit && <Link to={base + "/activity"}>Activity</Link>}
                  </nav>
                )}
                {access ? (
                  manage ? (
                    <>
                      <div className="content">
                        <Suspense fallback={<Loading layout="form" lines={2} />}>
                          <ChangeRole scope={scope} item={a} />
                        </Suspense>
                        <small>
                          A key never has more than this, and each key is cut down to its own scopes.
                        </small>
                      </div>
                      <HolderProjects scope={scope} holder={{ type: "service_account", id, name: a.name }} />
                    </>
                  ) : (
                    <Denied permission="service_account:manage" />
                  )
                ) : activity ? (
                  audit ? (
                    <Activity org={org} id={id} />
                  ) : (
                    <Denied permission="audit:read" />
                  )
                ) : (
                  <Keys scope={scope} account={a} />
                )}
              </>
            );
          }}
        </Result>
      ) : (
        <>
          <div className="scroll">
            {manage &&
              (notices.error ? (
                <div className={nav.inset}>
                  <Notice>
                    The keys that expire soon could not be read.{" "}
                    <Button variant="link" onPress={() => notices.refetch()}>
                      Try again
                    </Button>
                  </Notice>
                </div>
              ) : (
                <Result query={notices} inline>
                  {() =>
                    unseen.length ? (
                      <div className={nav.inset}>
                        <section className="stack tight form">
                          <div className="row wrap between">
                            <h2 className="row">
                              <Icon name="warning" />
                              Keys that expire soon
                            </h2>
                            <Button
                              pending={seen.isPending}
                              isDisabled={!online}
                              onPress={() => seen.mutate()}
                            >
                              Mark as seen
                            </Button>
                          </div>
                          {unseen
                            .toSorted((a, b) => days(a) - days(b))
                            .map((n) => (
                              <div key={n.key.id} className="row between wrap">
                                <div className="stack tight">
                                  <strong>
                                    {n.key.name} · {n.kind === "api_key" ? "API key" : "S3 access key"} of{" "}
                                    {n.service_account.name}
                                  </strong>
                                  <small>
                                    Expires in {amount(days(n), "day")}, on{" "}
                                    <Time value={n.expires_at} absolute day={days(n) > 3} />
                                  </small>
                                </div>
                                <Button isDisabled={!online} onPress={() => rotate(n)}>
                                  Rotate
                                </Button>
                              </div>
                            ))}
                          {refused(seen.error)}
                          {notices.hasNextPage && <ListStatus query={notices} count={alerts.length} />}
                        </section>
                      </div>
                    ) : null
                  }
                </Result>
              ))}
            {rotation && manage && (
              <Suspense fallback={<Loading layout="form" />}>
                <KeyForm
                  scope={scope}
                  account={rotation.service_account}
                  item={{ ...rotation.key, kind: rotation.kind, expires_at: rotation.expires_at }}
                  close={() => rotate(undefined)}
                />
              </Suspense>
            )}
            {read ? (
              <Result query={list} layout="table" permission="member:read">
                {(accounts) => {
                  const filter = search.get("q")?.toLowerCase() ?? "";
                  const rows = accounts.filter((a) =>
                    (a.name + " " + a.description).toLowerCase().includes(filter),
                  );
                  return !accounts.length ? (
                    <Empty icon="cpu" title="No service accounts yet" action={create}>
                      A service account holds keys for automation, so they keep working when people leave.
                    </Empty>
                  ) : (
                    <>
                      <Header>{create}</Header>
                      <div className="toolbar">
                        <div className="grow" style={{ flexBasis: "16rem" }}>
                          <Filter label="Filter service accounts" />
                        </div>
                      </div>
                      <div className="table-scroll">
                        {!rows.length ? (
                          <Clear noun="service accounts" />
                        ) : (
                          <Table
                            label="Service accounts"
                            rows={rows}
                            id={(a) => a.id}
                            rowName={(a) => a.name}
                            open={(a) => go(root + "/" + a.id)}
                            columns={[
                              {
                                label: "Name",
                                render: (a) => (
                                  <Identity item={a} icon="cpu">
                                    <small className="phone">
                                      {total(a) ? amount(total(a), "key") : "No working key"}
                                    </small>
                                  </Identity>
                                ),
                                sort: (a) => a.name,
                              },
                              {
                                label: "Role",
                                render: (a) => a.role.name,
                                sort: (a) => a.role.name,
                                hide: "phone",
                              },
                              {
                                label: "Keys",
                                hide: "phone",
                                render: (a) => (total(a) ? total(a) : <small>No working key</small>),
                                sort: total,
                              },
                              {
                                label: "Last used",
                                render: (a) => (a.last_used_at ? <Time value={a.last_used_at} /> : "Never"),
                                sort: (a) => a.last_used_at ?? "",
                                hide: "tablet",
                              },
                              {
                                label: "Created",
                                render: (a) => <Time day value={a.created_at} />,
                                sort: (a) => a.created_at,
                                hide: "desktop",
                              },
                              { label: "Status", render: status, sort: (a) => Number(!!a.disabled_at) },
                            ]}
                            actions={manage ? menu : undefined}
                          />
                        )}
                      </div>
                      <div className="status">{amount(rows.length, "service account")}</div>
                    </>
                  );
                }}
              </Result>
            ) : (
              <Denied permission="member:read" />
            )}
          </div>
        </>
      )}
      {edit && (
        <Details
          org={org}
          item={item}
          kind="service account"
          close={close}
          disabled={!item && !role}
          save={async (body) =>
            item
              ? (
                  await api.PATCH("/orgs/{org}/service-accounts/{service_account_id}", {
                    params: { path: { org, service_account_id: item.id } },
                    body,
                  })
                ).data!
              : (
                  await api.POST("/orgs/{org}/service-accounts", {
                    params: { path: { org } },
                    ...createRequest({ ...body, role_id: role }),
                  })
                ).data!
          }
          done={(id) => {
            close();
            if (!item) void go(root + "/" + id);
            toast(item ? "Service account saved" : "Service account created");
          }}
        >
          {!item && (
            <Result inline query={roles}>
              {(rs) => (
                <RoleChoice
                  roles={rs}
                  permissions={member.permissions}
                  value={role}
                  kind="service_account"
                  label="Organization role"
                  onChange={select}
                />
              )}
            </Result>
          )}
        </Details>
      )}
      {pending && (
        <Suspense fallback={<Loading layout="form" />}>
          <AccountAction
            {...pending}
            read={member.permissions.includes("api_key:read")}
            org={org}
            close={() => ask(undefined)}
            deleted={() => {
              if (id) void go(root, true);
            }}
          />
        </Suspense>
      )}
    </>
  );
}
