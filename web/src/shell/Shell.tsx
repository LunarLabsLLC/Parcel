import { useRef, useEffect, useState, lazy, Suspense, useSyncExternalStore } from "react";
import { CatchBoundary, Link } from "@tanstack/react-router";
import { useIsFetching, useMutation } from "@tanstack/react-query";
import {
  Button,
  Icon,
  Panel,
  Status,
  useMedia,
  initials,
  Actions,
  type Glyph,
  Loading,
  Notice,
  Empty,
} from "@parcel/ui";
import { teamList, useNotices, accountList, useRoles } from "../organization/data";
import {
  useCollection,
  ApiError,
  api,
  client,
  dropAttempt,
  useConfig,
  useOnline,
  type Schema,
} from "../api/client";
import { adminTitle } from "../admin/access";
import { AdminDenied, Denied, Failure, Offline, OperatorMessage, Owners, PageFailure } from "../api/Feedback";
import { Logo } from "../auth/Stage";
import { orgPath, useKeys, usePage, useTitle, type Workspace } from "./location";
import { usePreferences } from "../account/preferences";
import { useTransfers } from "../transfers/Transfers";
import s from "./Shell.module.css";

const ProjectForm = lazy(() => import("../auth/Welcome").then((m) => ({ default: m.ProjectForm })));
const Switcher = lazy(() => import("./Switcher"));
const Policy = lazy(() => import("../sharing/settings/Settings"));
const Sharing = lazy(() => import("../sharing/Sharing"));
const Requirement = lazy(() => import("../organization/Requirement"));
const Teams = lazy(() => import("../organization/teams/Teams"));
const Uploads = lazy(() => import("../quotas/uploads/Uploads"));
const Usage = lazy(() => import("../quotas/Usage"));
const Roles = lazy(() => import("../organization/roles/Roles"));
const ServiceAccounts = lazy(() => import("../organization/accounts/Accounts"));
const Members = lazy(() => import("../organization/Members"));
const Blocked = lazy(() => import("../organization/Blocked"));
const Security = lazy(() => import("../account/security/Security"));
const Settings = lazy(() => import("../account/Settings").then((m) => ({ default: m.Settings })));
const Access = lazy(() => import("../organization/grants/Project"));
const Browser = lazy(() => import("../storage/browser/Browser").then((m) => ({ default: m.Browser })));
const Restricted = lazy(() => import("../storage/restricted/Restricted"));
const Buckets = lazy(() => import("../storage/buckets/Buckets").then((m) => ({ default: m.Buckets })));
const Activity = lazy(() => import("../activity/Activity").then((m) => ({ default: m.Activity })));
const Overview = lazy(() => import("./Overview").then((m) => ({ default: m.Overview })));
export type Area = { id: string; label: string; icon: Glyph; permission?: Schema["Permission"] };
const navigation: Area[] = [
  { id: "", label: "Overview", icon: "home-2" },
  { id: "storage", label: "Object storage", icon: "folder-2", permission: "bucket:read" },
  { id: "sharing", label: "Sharing", icon: "link-2", permission: "shares.read.own" },
  { id: "activity", label: "Activity", icon: "activity", permission: "audit:read" },
  { id: "access", label: "Access", icon: "key", permission: "api_key:read" },
];
const accountPages: Area[] = [
  { id: "security", label: "Sign-in and security", icon: "lock" },
  { id: "appearance", label: "Appearance", icon: "setting-2" },
];
const modifier = /Mac|iPhone|iPad/.test(navigator.platform) ? "⌘" : "Ctrl";
function Refreshing() {
  const fetching = useIsFetching({ predicate: (query) => !!query.state.dataUpdatedAt });
  return fetching ? <div role="status" className="refreshing" aria-label="Refreshing" /> : null;
}
function TransferCount() {
  const queue = useTransfers();
  const count = useSyncExternalStore(queue.subscribe, queue.active);
  return count ? <small>{count}</small> : null;
}

type Dialog = "logout" | "nav" | "switch" | "search" | "shortcuts" | null;
export type OrganizationScope = Pick<Workspace, "member" | "me"> & {
  project?: never;
  root?: never;
  can?: never;
};

export function Shell({ workspace: w }: { workspace: Workspace | OrganizationScope }) {
  const { path, go, bucket } = usePage();
  const { member, project, me, can } = w;
  const blocked = member.two_step_setup_needed && !member.organization.suspended;
  const suspended = member.organization.suspended || blocked;
  const organization = !project && !suspended;
  const root = w.root ?? (organization ? "/" + orgPath(member.organization) + "/-" : "/orgs");
  const switchLabel = !project ? "Switch organization" : "Switch project";
  const security = path === "/account/security";
  const account = security || path === "/account/appearance";
  const adminDenied = path === "/admin" || path.startsWith("/admin/");
  const area =
    organization && !account && !path.startsWith(root + "/")
      ? ""
      : account
        ? path.slice("/account/".length)
        : path.slice(root.length + 1).split("/")[0];
  const restricted = path === root + "/storage/-/restricted";
  const creating = path.endsWith("/access/create");
  const anchor = useRef<HTMLButtonElement | null>(null);
  const [, detail] = path.slice(root.length + 1).split("/");
  const org = member.organization.id;
  const directory = organization && !account && member.organization.kind === "team";
  const read = member.permissions.includes("member:read");
  const teams = useCollection(teamList(org), directory && (!read || area === "teams"));
  const accounts = useCollection(accountList(org), directory && read && area === "service-accounts");
  const roles = useRoles(org, directory && read && area === "roles");
  const alerts = useNotices(org, directory && member.permissions.includes("service_account:manage"));
  const count = alerts.data?.pages[0].unseen;
  const uploads = area === "usage" && detail === "uploads";
  const item = uploads
    ? "Running uploads"
    : area === "roles"
      ? detail === "create"
        ? "Create role"
        : roles.data?.find((r) => r.key === detail)?.name
      : area === "teams"
        ? teams.data?.find((t) => t.id === detail)?.name
        : area === "service-accounts"
          ? path.endsWith("/keys/create")
            ? "Create key"
            : accounts.data?.find((a) => a.id === detail)?.name
          : undefined;
  const orgPages: Area[] = [
    { id: "members", label: "Members", icon: "people", permission: "member:read" },
    { id: "teams", label: "Teams", icon: "profile-2user", permission: "member:read" },
    { id: "roles", label: "Roles", icon: "user-tag", permission: "member:read" },
    { id: "service-accounts", label: "Service accounts", icon: "cpu", permission: "member:read" },
    { id: "sharing", label: "Sharing", icon: "link-2", permission: "shares.settings.manage" },
    { id: "security", label: "Security", icon: "password-check" },
    { id: "usage", label: "Usage and quotas", icon: "driver", permission: "bucket:read" },
  ];
  const page = (account ? accountPages : organization ? orgPages : navigation).find((n) => n.id === area);
  const allowed = (item: Area) =>
    !item.permission ||
    !!can?.(item.permission) ||
    (item.id === "access" && (can?.("project:grant") || can?.("member:read"))) ||
    (item.id === "sharing" &&
      !!(can?.("shares.read.all") || can?.("shares.create") || can?.("shares.settings.manage")));
  const links = account
    ? accountPages
    : suspended
      ? []
      : organization
        ? orgPages.filter(
            (n) =>
              (n.id !== "usage" || !!member.organization.quota_state) &&
              (n.id === "sharing" || n.id === "usage" || member.organization.kind === "team") &&
              (!n.permission ||
                member.permissions.includes(n.permission) ||
                (n.id === "service-accounts" && member.permissions.includes("service_account:manage")) ||
                (n.id === "teams" && teams.data?.some((t) => t.you_lead))),
          )
        : navigation.filter(allowed);
  const [dialog, show] = useState<Dialog>(null);
  const [add, setAdd] = useState<typeof member>();
  const desktop = useMedia("(min-width: 80rem)");
  const [collapsed, collapse] = useState(false);
  const prefs = usePreferences();
  const transfers = useTransfers();
  const online = useOnline();
  useConfig(online);
  const logout = useMutation({
    mutationFn: async () => {
      const prefs = localStorage.getItem("parcel.preferences");
      await transfers.cancelAll();
      await Promise.all([
        dropAttempt(),
        api.POST("/auth/logout").catch((error) => {
          if (!(error instanceof ApiError && error.problem.status === 401)) throw error;
        }),
      ]);
      client.clear();
      for (const key of Object.keys(localStorage))
        if (key.startsWith("parcel.last.") || key.startsWith("parcel.view.")) localStorage.removeItem(key);
      if (prefs) localStorage.setItem("parcel.preferences", prefs);
      location.replace("/login");
    },
  });
  const toggleRail = () => (desktop ? collapse(!collapsed) : show(dialog === "nav" ? null : "nav"));
  const title = adminDenied
    ? adminTitle(path)
    : account
      ? page!.label
      : suspended
        ? member.organization.name
        : creating
          ? "Create API key"
          : restricted
            ? "Restricted objects"
            : (item ?? bucket ?? page?.label ?? (organization && !area ? "Projects" : "Page unavailable"));
  useTitle(title + " · " + (account ? "Account" : (project?.name ?? member.organization.name)));
  useEffect(() => {
    if (project) localStorage.setItem("parcel.last." + me.user.id, root.slice(1));
    document.documentElement.dataset.scope = account ? "account" : organization ? "organization" : "project";
  }, [root, me, account, organization, project]);
  const [previousPath, setPath] = useState(path);
  if (previousPath !== path) {
    setPath(path);
    show(null);
    setAdd(undefined);
  }
  useKeys(
    {
      "mod+k": () => (suspended || account ? go("/orgs") : show("search")),
      "[": toggleRail,
      "?": () => show("shortcuts"),
    },
    !prefs.shortcuts,
  );
  const prefix = useRef(0);
  useKeys(
    {
      g: () => {
        prefix.current = Date.now();
      },
      h: () => {
        if (
          Date.now() - prefix.current < 1200 &&
          (can?.("shares.read.own") || can?.("shares.read.all") || can?.("shares.create"))
        )
          void go(root + "/sharing");
        prefix.current = 0;
      },
    },
    !prefs.shortcuts,
  );
  const close = () => show(null);
  const accountMenu = (mini: boolean) => (
    <Actions
      label="Account"
      items={[
        me.user.instance_admin && {
          label: "Instance administration",
          icon: "shield-security",
          run: () => go("/admin/moderation"),
        },
        ...(account ? [] : accountPages).map(({ label, icon, id }) => ({
          label,
          icon,
          run: () => go("/account/" + id),
        })),
        { label: "Keyboard shortcuts", icon: "command", run: () => show("shortcuts") },
        {
          label: "Sign out",
          icon: "logout",
          run: () => (transfers.active() ? show("logout") : logout.mutate()),
          disabled: !online || logout.isPending,
        },
      ]}
    >
      <Button variant="quiet" aria-label="Account" className={s.foot}>
        <span className="avatar">{account ? initials(me.user.name) : me.user.name[0].toUpperCase()}</span>
        {!mini && (
          <>
            <span className="truncate grow">{me.user.name}</span>
            <Icon name="3-dots-more" />
          </>
        )}
      </Button>
    </Actions>
  );
  const sidebar = (mini: boolean, drawer = false) => (
    <nav
      aria-label={
        account ? "Account navigation" : organization ? "Organization navigation" : "Project navigation"
      }
      className={s.nav}
      data-rail={mini || undefined}
      data-drawer={drawer || undefined}
    >
      {!drawer && (
        <div className="row between">
          <Link to={project ? root : "/orgs"} aria-label="Parcel">
            <Logo word={!mini} />
          </Link>
          {!mini && (
            <Button
              tip="Collapse sidebar"
              icon="sidebar-left"
              variant="quiet"
              onPress={() => collapse(true)}
            />
          )}
        </div>
      )}
      {mini && <Button tip="Expand sidebar" icon="sidebar-left" variant="quiet" onPress={toggleRail} />}
      {account ? (
        <>
          {accountMenu(mini)}
          <Button
            variant="quiet"
            className={s.foot}
            icon="arrow-left3"
            tip={mini ? "Back" : undefined}
            onPress={() => go("/")}
          >
            {!mini && "Back"}
          </Button>
        </>
      ) : (
        <Button
          variant="quiet"
          tip={mini ? switchLabel : undefined}
          aria-label={switchLabel}
          className={s.switcher}
          onPress={(event) => {
            if (suspended) return void go("/orgs");
            anchor.current = event.target as HTMLButtonElement;
            show("switch");
          }}
        >
          <span className="tile">{initials(member.organization.name)}</span>
          {!mini && (
            <>
              <span className="grow stack tight">
                <small className="truncate">{member.organization.name}</small>
                {blocked ? (
                  <Status tone="caution">Set-up needed</Status>
                ) : suspended ? (
                  <Status tone="danger">Suspended</Status>
                ) : (
                  <b className="truncate">{project?.name ?? "Organization"}</b>
                )}
              </span>
              <Icon name="arrow-down4" />
            </>
          )}
        </Button>
      )}
      {!suspended && !account && (
        <Button
          variant="quiet"
          icon="search-normal"
          tip={mini ? "Search" : undefined}
          className={s.search}
          onPress={() => show("search")}
        >
          {!mini && (
            <>
              Search<kbd>{modifier} K</kbd>
            </>
          )}
        </Button>
      )}
      <div className={s.links}>
        {links.map((n) => (
          <Link
            key={n.id}
            to={account ? "/account/" + n.id : root + (n.id ? "/" + n.id : "")}
            onClick={close}
            aria-label={n.label}
            title={mini ? n.label : undefined}
            aria-current={area === n.id ? "page" : undefined}
            data-current={area === n.id || undefined}
            data-area={n.id}
          >
            <Icon name={n.icon} variant={area === n.id ? "bold" : "linear"} size="md" />
            {!mini && n.label}
            {!mini && n.id === "service-accounts" && !!count && <small>{count}</small>}
          </Link>
        ))}
      </div>
      <div className="grow" />
      {!suspended && (
        <Button
          variant="quiet"
          icon="export-arrow"
          tip={mini ? "Transfers" : undefined}
          className={s.foot}
          onPress={() => {
            close();
            transfers.show(true);
          }}
        >
          {!mini && (
            <>
              Transfers
              <TransferCount />
            </>
          )}
        </Button>
      )}
      {!account && accountMenu(mini)}
    </nav>
  );
  const denied = !project
    ? null
    : restricted
      ? can("object:read")
        ? null
        : "object:read"
      : page?.permission && !allowed(page)
        ? page.permission
        : bucket && !can("object:read")
          ? "object:read"
          : null;
  return (
    <div className={s.shell}>
      <a className="skip" href="#main">
        Skip to content
      </a>
      <div className="wide">{sidebar(!desktop || collapsed)}</div>
      <main id="main" tabIndex={-1} className={s.main}>
        <div className={s.head}>
          <Button
            className="phone"
            variant="quiet"
            icon="sidebar-left"
            tip="Open navigation"
            onPress={() => show("nav")}
          />
          <div className={s.breadcrumb}>
            {account ? (
              <>
                <span className="wide">Account</span>
                <span className="wide">/</span>
              </>
            ) : suspended ? null : (
              <>
                <Link className="wide" to="/orgs">
                  {member.organization.name}
                </Link>
                <span className="wide">/</span>
                {project && (
                  <>
                    <Link className="wide" to={root}>
                      {project.name}
                    </Link>
                    <span className="wide">/</span>
                  </>
                )}
                {item && (
                  <>
                    <Link className="wide" to={root + "/" + area}>
                      {page?.label}
                    </Link>
                    <span className="wide">/</span>
                  </>
                )}
                {bucket && (
                  <>
                    <Link className="wide" to={root + "/storage"}>
                      Object storage
                    </Link>
                    <span className="wide">/</span>
                  </>
                )}
                {creating && (
                  <>
                    <Link className="wide" to={root + "/access"}>
                      Access
                    </Link>
                    <span className="wide">/</span>
                  </>
                )}
              </>
            )}
            <h1 className={organization && area === "usage" ? undefined : "truncate"} title={title}>
              {title}
            </h1>
            <span id="head-status" className="row" />
          </div>
          <div id="head-actions" className="row" />
        </div>
        <Refreshing />
        <Offline />
        <Failure error={logout.error} retry={logout.mutate} />
        <CatchBoundary getResetKey={() => path} errorComponent={PageFailure}>
          <Suspense fallback={<Loading />}>
            {security ? (
              <Security user={me.user} />
            ) : account ? (
              <Settings />
            ) : blocked ? (
              <Blocked member={member} me={me} />
            ) : suspended ? (
              <div className={s.suspended + " content"}>
                <Status tone="danger">Suspended</Status>
                <h2>
                  The operator of {location.host} has suspended {member.organization.name}
                </h2>
                <p>
                  Nobody can open this organization's projects, objects or settings. Its API keys and its
                  links have stopped working. Nothing was deleted.
                </p>
                <OperatorMessage notice={member.organization.suspension_notice} contest />
                {me.organizations.length > 1 && (
                  <Button onPress={() => go("/orgs")}>Switch organization</Button>
                )}
              </div>
            ) : !project && member.organization.kind === "team" && area === "members" ? (
              <Members member={member} me={me} />
            ) : directory && area === "teams" ? (
              <Teams member={member} me={me} key={detail} id={detail} />
            ) : directory && area === "roles" ? (
              <Roles member={member} me={me} key={detail} id={detail} />
            ) : directory && area === "service-accounts" ? (
              <ServiceAccounts member={member} me={me} key={detail} id={detail} />
            ) : organization && uploads ? (
              <Uploads member={member} key={org} />
            ) : organization && area === "usage" ? (
              <Usage member={member} me={me} key={org} />
            ) : organization && area === "" ? (
              <Empty
                icon="folder-2"
                neutral
                title={"No project is open to you in " + member.organization.name}
                action={<Button onPress={() => go("/orgs")}>Choose organization</Button>}
              >
                <Owners organization={read ? org : ""} />
              </Empty>
            ) : organization && !page ? (
              <Notice>Page unavailable.</Notice>
            ) : !project && member.organization.kind === "team" && area === "security" ? (
              <Requirement member={member} user={me.user} />
            ) : !project ? (
              <Policy member={member} />
            ) : adminDenied ? (
              <AdminDenied to={() => go(root)} />
            ) : denied ? (
              <Denied permission={denied} />
            ) : restricted ? (
              <Restricted w={w} />
            ) : area === "storage" ? (
              bucket ? (
                <Browser key={bucket} w={w} name={bucket} />
              ) : (
                <Buckets w={w} />
              )
            ) : area === "sharing" ? (
              <Sharing w={w} />
            ) : area === "access" ? (
              <Access w={w} />
            ) : area === "activity" ? (
              <Activity w={w} />
            ) : area === "" ? (
              <Overview w={w} />
            ) : (
              <Notice>Page unavailable.</Notice>
            )}
          </Suspense>
        </CatchBoundary>
      </main>
      {dialog === "logout" && (
        <Panel
          title={`Stop ${transfers.active()} upload${transfers.active() === 1 ? "" : "s"} and sign out?`}
          close={close}
          locked={logout.isPending}
        >
          <p>
            Unfinished files will stop uploading. Parts that cannot be removed will remain in Unfinished
            uploads.
          </p>
          <Failure error={logout.error} />
          <div className="actions">
            <Button isDisabled={logout.isPending} onPress={close}>
              Cancel
            </Button>
            <Button
              variant="confirm"
              pending={logout.isPending}
              isDisabled={!online}
              onPress={() => logout.mutate()}
            >
              Stop and sign out
            </Button>
          </div>
        </Panel>
      )}
      {dialog === "nav" && (
        <Panel title="Parcel" logo={<Logo word />} side="left" close={close}>
          {sidebar(false, true)}
        </Panel>
      )}
      {!suspended && (dialog === "switch" || dialog === "search") && (
        <Suspense fallback={null}>
          <Switcher
            modifier={modifier}
            w={w}
            anchor={anchor}
            close={close}
            links={dialog === "search" ? links : []}
            area={area}
            add={(m) => {
              close();
              setAdd(m);
            }}
          />
        </Suspense>
      )}
      {add && (
        <Panel title={"Create project in " + add.organization.name} close={() => setAdd(undefined)}>
          <Suspense fallback={<Loading />}>
            <ProjectForm member={add} close={() => setAdd(undefined)} />
          </Suspense>
        </Panel>
      )}
      {dialog === "shortcuts" && (
        <Panel title="Keyboard shortcuts" close={close}>
          {[
            [modifier + " K", "Search"],
            ["[", "Toggle sidebar"],
            ["G H", "Go to Sharing"],
            ["/", "Focus filter"],
            ["Space", "Select object"],
            [modifier + " Space", "Toggle selection"],
            ["Enter", "Open item"],
            ["Esc", "Dismiss or clear"],
            ["?", "Keyboard shortcuts"],
          ].map(([key, label]) => (
            <div key={key} className="row between">
              {label}
              <kbd>{key}</kbd>
            </div>
          ))}
        </Panel>
      )}
    </div>
  );
}
