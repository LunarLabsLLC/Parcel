import { useState } from "react";
import { useQueries } from "@tanstack/react-query";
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
  initials,
  ListBoxItem,
  type Glyph,
  Loading,
} from "@parcel/ui";
import { teamList } from "../organization/data";
import { projectList } from "../api/client";
import { Failure } from "../api/Feedback";
import { orgPath, policyPath, usePage, type Workspace } from "./location";
import type { Area, OrganizationScope } from "./Shell";
import s from "./Shell.module.css";
export default function Switcher({
  modifier,
  w,
  anchor,
  close,
  links,
  area,
  add,
}: {
  modifier: string;
  w: Workspace | OrganizationScope;
  anchor: React.RefObject<HTMLButtonElement | null>;
  close: () => void;
  links: Area[];
  area: string;
  add: (m: Workspace["member"]) => void;
}) {
  const { go, bucket, update } = usePage();
  const [filter, set] = useState("");
  const members = [...w.me.organizations].sort((a, b) =>
    a.organization.kind.localeCompare(b.organization.kind),
  );
  const results = useQueries({
    queries: members.map((m) => ({
      ...projectList(m.organization.id),
      enabled: !m.organization.suspended && !m.two_step_setup_needed,
    })),
  });
  const led = useQueries({
    queries: members.map((m) => ({
      ...teamList(m.organization.id),
      enabled:
        m.organization.kind === "team" &&
        !m.organization.suspended &&
        !m.two_step_setup_needed &&
        !m.permissions.includes("member:read"),
    })),
  });
  const palette = !!links.length;
  type Option = {
    label: string;
    detail: string;
    icon: Glyph;
    id: string;
    href?: string;
    run?: () => void;
    current?: boolean;
    suspended?: boolean;
    setup?: boolean;
  };
  const sections: { title: string; options: Option[] }[] = [];
  if (palette && w.project) {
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
    if (w.can("shares.read.own") || w.can("shares.read.all") || w.can("shares.create")) {
      const options: Option[] = [];
      if (w.can("shares.create") && w.can("object:read"))
        options.push({
          id: "share",
          label: "Create share link",
          icon: "link-2",
          detail: w.project.name,
          href: w.root + "/sharing?create=object",
        });
      if (w.can("shares.create") && w.can("object:write"))
        options.push(
          {
            id: "paste",
            label: "Share from the clipboard",
            icon: "clipboard-text",
            detail: w.project.name,
            href: w.root + "/sharing?create=paste",
          },
          {
            id: "snippet",
            label: "Write a text snippet",
            icon: "document-text",
            detail: w.project.name,
            href: w.root + "/sharing?create=snippet",
          },
        );
      if (options.length) sections.push({ title: "Sharing", options });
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
    if (o.suspended || m.two_step_setup_needed) {
      sections.push({
        title: o.name,
        options: [
          {
            id: o.id,
            label: o.name,
            detail: o.slug,
            icon: o.suspended ? "danger" : "warning",
            suspended: o.suspended,
            setup: !o.suspended,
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
        current: p.id === w.project?.id,
        id,
        href: id + (w.project && area && area !== "appearance" ? "/" + area : ""),
      };
    });
    if (o.kind === "team") {
      for (const [id, label, icon] of [
        ["members", "Members", "people"],
        ["teams", "Teams", "profile-2user"],
        ["roles", "Roles", "user-tag"],
        ["service-accounts", "Service accounts", "cpu"],
      ] as const) {
        if (
          !m.permissions.includes("member:read") &&
          !(id === "service-accounts" && m.permissions.includes("service_account:manage")) &&
          !(id === "teams" && led[i].data?.some((t) => t.you_lead))
        )
          continue;
        const href = "/" + orgPath(o) + "/-/" + id;
        options.push({ id: href, href, label, icon, detail: o.name, current: location.pathname === href });
      }
      const href = "/" + orgPath(o) + "/-/security";
      options.push({
        id: href,
        href,
        label: "Security",
        icon: "password-check",
        detail: o.name,
        current: location.pathname === href,
      });
    }
    if (o.quota_state && m.permissions.includes("bucket:read")) {
      const href = "/" + orgPath(o) + "/-/usage";
      options.push({
        id: href,
        href,
        label: "Usage and quotas",
        icon: "driver",
        detail: o.name,
        current: location.pathname === href,
      });
    }
    if (m.permissions.includes("shares.settings.manage"))
      options.push({
        id: policyPath(o),
        label: "Sharing policy",
        detail: o.name,
        icon: "link-2",
        href: policyPath(o),
        current: location.pathname === policyPath(o),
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
                {r.setup && <Status tone="caution">Set-up needed</Status>}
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
    <Panel
      title={palette ? "Search" : w.project ? "Switch project" : "Switch organization"}
      palette={palette}
      close={close}
    >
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
