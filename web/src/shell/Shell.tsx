import { useRef, useEffect, useState, lazy, Suspense, useSyncExternalStore } from "react";
import { CatchBoundary, Link } from "@tanstack/react-router";
import { useIsFetching, useMutation, useQueries } from "@tanstack/react-query";
import {
  Button,
  Icon,
  Panel,
  Field,
  ListBox,
  ListBoxSection,
  Header,
  Tile,
  Status,
  Popover,
  useMedia,
  initials,
  ListBoxItem,
  Actions,
  type Glyph,
  Loading,
  Notice,
} from "@parcel/ui";
import { ApiError, api, client, projectList, useConfig, useOnline, type Schema } from "../api/client";
import { AdminDenied, Denied, Failure, Offline, OperatorMessage, PageFailure } from "../api/Feedback";
import { Logo, ProjectForm } from "../auth/Stage";
import { orgPath, useKeys, usePage, useTitle, type Workspace } from "./location";
import { usePreferences } from "../account/preferences";
import { useTransfers } from "../transfers/Transfers";
import s from "./Shell.module.css";

const Settings = lazy(() => import("../account/Settings").then((m) => ({ default: m.Settings })));
const Access = lazy(() => import("../access/Access").then((m) => ({ default: m.Access })));
const Browser = lazy(() => import("../storage/browser/Browser").then((m) => ({ default: m.Browser })));
const Restricted = lazy(() => import("../storage/restricted/Restricted"));
const Buckets = lazy(() => import("../storage/buckets/Buckets").then((m) => ({ default: m.Buckets })));
const Activity = lazy(() => import("../activity/Activity").then((m) => ({ default: m.Activity })));
const Overview = lazy(() => import("./Overview").then((m) => ({ default: m.Overview })));
type Area = { id: string; label: string; icon: Glyph; permission?: Schema["Permission"] };
const navigation: Area[] = [
  { id: "", label: "Overview", icon: "home-2" },
  { id: "storage", label: "Object storage", icon: "folder-2", permission: "bucket:read" },
  { id: "activity", label: "Activity", icon: "activity", permission: "audit:read" },
  { id: "access", label: "Access", icon: "key", permission: "api_key:read" },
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
type Suspended = Pick<Workspace, "member" | "me"> & { project?: never; root?: never; can?: never };

export function Shell({ workspace: w }: { workspace: Workspace | Suspended }) {
  const { path, go, bucket } = usePage();
  const { member, project, root = "/orgs", me, can } = w;
  const suspended = !project;
  const switchLabel = suspended ? "Switch organization" : "Switch project";
  const appearance = path === "/account/appearance";
  const adminDenied = path === "/admin" || path.startsWith("/admin/");
  const area = appearance ? "appearance" : path.slice(root.length + 1).split("/")[0];
  const restricted = path === root + "/storage/-/restricted";
  const creating = path.endsWith("/access/create");
  const anchor = useRef<HTMLButtonElement | null>(null);
  const page = navigation.find((n) => n.id === area);
  const links = suspended ? [] : navigation.filter((n) => !n.permission || can(n.permission));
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
      try {
        await api.POST("/auth/logout");
      } catch (error) {
        if (!(error instanceof ApiError && error.problem.status === 401)) throw error;
      }
      client.clear();
      for (const key of Object.keys(localStorage))
        if (key.startsWith("parcel.last.") || key.startsWith("parcel.view.")) localStorage.removeItem(key);
      if (prefs) localStorage.setItem("parcel.preferences", prefs);
      location.replace("/login");
    },
  });
  const toggleRail = () => (desktop ? collapse(!collapsed) : show(dialog === "nav" ? null : "nav"));
  const title = adminDenied
    ? "Moderation"
    : appearance
      ? "Appearance"
      : suspended
        ? member.organization.name
        : creating
          ? "Create API key"
          : restricted
            ? "Restricted objects"
            : (bucket ?? page?.label ?? "Page unavailable");
  useTitle(title + " · " + (appearance ? "Account" : (project?.name ?? "Suspended")));
  useEffect(() => {
    if (!suspended) localStorage.setItem("parcel.last." + me.user.id, root.slice(1));
    document.documentElement.dataset.scope = appearance ? "account" : "project";
  }, [root, me, appearance, suspended]);
  const [previousPath, setPath] = useState(path);
  if (previousPath !== path) {
    setPath(path);
    show(null);
    setAdd(undefined);
  }
  useKeys(
    {
      "mod+k": () => (suspended ? go("/orgs") : show("search")),
      "[": toggleRail,
      "?": () => show("shortcuts"),
    },
    !prefs.shortcuts,
  );
  const close = () => show(null);
  const sidebar = (mini: boolean, drawer = false) => (
    <nav
      aria-label="Project navigation"
      className={s.nav}
      data-rail={mini || undefined}
      data-drawer={drawer || undefined}
    >
      {!drawer && (
        <div className="row between">
          <Link to={root} aria-label="Parcel">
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
              {suspended ? (
                <Status tone="danger">Suspended</Status>
              ) : (
                <b className="truncate">{project.name}</b>
              )}
            </span>
            <Icon name="arrow-down4" />
          </>
        )}
      </Button>
      {!suspended && (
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
            to={root + (n.id ? "/" + n.id : "")}
            onClick={close}
            aria-label={n.label}
            title={mini ? n.label : undefined}
            aria-current={area === n.id ? "page" : undefined}
            data-current={area === n.id || undefined}
            data-area={n.id}
          >
            <Icon name={n.icon} variant={area === n.id ? "bold" : "linear"} size="md" />
            {!mini && n.label}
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
      <Actions
        label="Account"
        items={[
          me.user.instance_admin && {
            label: "Instance administration",
            icon: "shield-security",
            run: () => go("/admin/moderation"),
          },
          { label: "Appearance", icon: "setting-2", run: () => go("/account/appearance") },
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
          <span className="avatar">{me.user.name[0].toUpperCase()}</span>
          {!mini && (
            <>
              <span className="truncate grow">{me.user.name}</span>
              <Icon name="3-dots-more" />
            </>
          )}
        </Button>
      </Actions>
    </nav>
  );
  const denied = suspended
    ? null
    : restricted
      ? can("object:read")
        ? null
        : "object:read"
      : page?.permission && !can(page.permission)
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
            {appearance ? (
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
                <Link className="wide" to={root}>
                  {project.name}
                </Link>
                <span className="wide">/</span>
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
            <h1 className="truncate" title={title}>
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
            {appearance ? (
              <Settings />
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
        <Switcher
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
      )}
      {add && (
        <Panel title={"Create project in " + add.organization.name} close={() => setAdd(undefined)}>
          <ProjectForm member={add} close={() => setAdd(undefined)} />
        </Panel>
      )}
      {dialog === "shortcuts" && (
        <Panel title="Keyboard shortcuts" close={close}>
          {[
            [modifier + " K", "Search"],
            ["[", "Toggle sidebar"],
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

function Switcher({
  w,
  anchor,
  close,
  links,
  area,
  add,
}: {
  w: Workspace;
  anchor: React.RefObject<HTMLButtonElement | null>;
  close: () => void;
  links: Area[];
  area: string;
  add: (m: Workspace["member"]) => void;
}) {
  const { go } = usePage();
  const [filter, set] = useState("");
  const members = [...w.me.organizations].sort((a, b) =>
    a.organization.kind.localeCompare(b.organization.kind),
  );
  const results = useQueries({
    queries: members.map((m) => ({ ...projectList(m.organization.id), enabled: !m.organization.suspended })),
  });
  const palette = !!links.length;
  const { bucket, update } = usePage();
  type Option = {
    label: string;
    detail: string;
    icon: Glyph;
    id: string;
    href?: string;
    run?: () => void;
    current?: boolean;
    suspended?: boolean;
  };
  const sections: { title: string; options: Option[] }[] = [];
  if (palette) {
    if (bucket && bucket !== "-") {
      const actions: Option[] = [
        {
          label: "Edit path",
          detail: bucket,
          id: "path",
          icon: "edit-2",
          run: () => document.querySelector<HTMLButtonElement>("[data-edit-path]")?.click(),
        },
      ];
      if (filter)
        actions.push({
          label: "Find objects starting with " + filter,
          detail: bucket,
          id: "find",
          icon: "search-normal",
          run: () => update({ q: filter, cursor: undefined, object: undefined }),
        });
      sections.push({ title: "Actions", options: actions });
    }
    if (w.me.user.instance_admin)
      sections.push({
        title: "Instance",
        options: [
          {
            label: "Instance administration",
            icon: "shield-security",
            id: "admin",
            detail: location.host,
            href: "/admin/moderation",
          },
        ],
      });
    if (w.can("object:read"))
      links = [...links, { label: "Restricted objects", id: "storage/-/restricted", icon: "shield-cross" }];
    sections.push({
      title: "Jump to",
      options: links.map((l) => ({
        label: l.label,
        detail: w.project.name,
        icon: l.icon,
        id: "page:" + l.id,
        href: w.root + (l.id ? "/" + l.id : ""),
      })),
    });
  }
  for (const [i, m] of members.entries()) {
    const o = m.organization;
    if (o.suspended) {
      sections.push({
        title: o.name,
        options: [
          {
            id: o.id,
            label: o.name,
            detail: o.slug,
            icon: "danger",
            suspended: true,
            href: "/?org=" + orgPath(o),
          },
        ],
      });
      continue;
    }
    const options: Option[] = (results[i].data ?? []).map((p) => {
      const id = "/" + orgPath(o) + "/" + p.slug;
      return {
        label: p.name,
        detail: o.name,
        icon: "folder-2",
        current: p.id === w.project.id,
        id,
        href: id + (area && area !== "appearance" ? "/" + area : ""),
      };
    });
    if (m.permissions.includes("project:create"))
      options.push({ id: o.id, label: "Create project", detail: o.name, icon: "add", run: () => add(m) });
    sections.push({ title: o.name, options });
  }
  if (palette)
    sections.push({
      title: "Account",
      options: [
        {
          label: "Appearance",
          icon: "setting-2",
          detail: "This browser",
          id: "appearance",
          href: "/account/appearance",
        },
      ],
    });
  const groups = sections
    .map((group) => ({
      ...group,
      options: group.options.filter((o) =>
        (o.label + " " + o.detail).toLowerCase().includes(filter.toLowerCase()),
      ),
    }))
    .filter((group) => group.options.length);
  const rows = groups.flatMap((group) => group.options);
  function run(option: Option, tab = false) {
    close();
    if (option.href) {
      if (tab) window.open(option.href, "_blank", "noopener");
      else void go(option.href);
    } else option.run?.();
  }
  const body = (
    <search
      className="stack"
      onKeyDownCapture={(event) => {
        if (event.key !== "Enter" || !(event.ctrlKey || event.metaKey)) return;
        const id = (event.target as HTMLElement).closest<HTMLElement>('[role="option"]')?.dataset.key;
        const option = rows.find((row) => row.id === id);
        if (option?.href) {
          event.preventDefault();
          event.stopPropagation();
          run(option, true);
        }
      }}
    >
      <Field
        label="Find an organization or project"
        hiddenLabel
        placeholder={palette ? "Search pages and projects…" : "Find an organization or project…"}
        autoFocus
        value={filter}
        onChange={set}
        icon="search-normal"
        onKeyDown={(event) => {
          if (event.key === "ArrowDown") {
            event.preventDefault();
            (event.target as HTMLElement)
              .closest("search")
              ?.querySelector<HTMLElement>('[role="option"]')
              ?.focus();
          }
          if (event.key === "Enter" && rows.length) {
            event.preventDefault();
            run(rows[0], event.ctrlKey || event.metaKey);
          }
        }}
      />
      {results.some((r) => r.isLoading) && <Loading />}
      {results.map((r, i) => (
        <Failure key={members[i].organization.id} error={r.error} retry={r.refetch} />
      ))}
      <ListBox
        aria-label="Results"
        className={s.results}
        renderEmptyState={() => "No results."}
        onAction={(id) => {
          const option = rows.find((row) => row.id === id);
          if (option) run(option);
        }}
      >
        {groups.map((group) => (
          <ListBoxSection key={group.options[0].id}>
            <Header className={s.group}>{group.title}</Header>
            {group.options.map((r) => (
              <ListBoxItem key={r.id} id={r.id} className="option" textValue={r.label}>
                {palette || r.icon === "add" ? (
                  <Tile size="sm" icon={r.icon} tone={r.icon === "key" ? "amber" : "blue"} />
                ) : (
                  <span className="tile">{initials(r.label)}</span>
                )}
                <b className="grow truncate">{r.label}</b>
                {palette && <small className="truncate">{r.detail}</small>}
                {r.suspended && <Status tone="danger">Suspended</Status>}
                {r.current && <Icon name="tick" />}
              </ListBoxItem>
            ))}
          </ListBoxSection>
        ))}
      </ListBox>
      {palette ? (
        <div className="row wrap small muted">
          <kbd>↵</kbd> Open <kbd>{modifier} ↵</kbd> New tab <kbd>Esc</kbd> Close
        </div>
      ) : (
        <Button variant="quiet" onPress={() => go("/orgs")}>
          All organizations
        </Button>
      )}
    </search>
  );
  return palette || !anchor.current?.isConnected ? (
    <Panel title={palette ? "Search" : "Switch project"} palette={palette} close={close}>
      {body}
    </Panel>
  ) : (
    <Popover
      isOpen
      triggerRef={anchor}
      placement="bottom start"
      className={s.popover}
      onOpenChange={(value) => {
        if (!value) close();
      }}
    >
      {body}
    </Popover>
  );
}
