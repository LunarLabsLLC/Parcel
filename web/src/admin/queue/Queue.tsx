import { useEffect, useRef, useState } from "react";
import {
  Button,
  Check,
  Choose,
  Empty,
  Field,
  Icon,
  Name,
  Panel,
  Popover,
  Status,
  Time,
  copyText,
  useMedia,
  initials,
  visibleName,
  type Glyph,
} from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { Link } from "@tanstack/react-router";
import { useOnline, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import { useKeys, usePage } from "../../shell/location";
import { ListStatus } from "../../shell/List";
import { usePreferences } from "../../account/preferences";
import { ObjectName } from "../../storage/object/State";
import { moderation } from "../access";
import {
  categories,
  casePath,
  groups,
  severity,
  statuses,
  holds,
  sorts,
  organizationCases,
  type Case,
} from "./model";
import { useQueue } from "./useQueue";
import { Severity, Reach, Source, State } from "./Labels";
import s from "./Queue.module.css";

function Checklist({ label, icon, children }: { label: string; icon?: Glyph; children: React.ReactNode }) {
  const anchor = useRef<HTMLButtonElement | null>(null);
  const [open, set] = useState(false);
  return (
    <>
      <Button
        className={icon ? undefined : s.choice}
        icon={icon}
        aria-expanded={open}
        onPress={(e) => {
          anchor.current = e.target as HTMLButtonElement;
          set(!open);
        }}
      >
        {label}
        <Icon name="arrow-down4" />
      </Button>
      {open && (
        <Popover isOpen onOpenChange={set} triggerRef={anchor} placement="bottom start" className="popup">
          <div className={s.checks}>{children}</div>
        </Popover>
      )}
    </>
  );
}
const options = (values: Record<string, string>, prefix = "") =>
  Object.entries(values).map(([id, label]) => ({ id, label: prefix + label }));
const extra = ["Category", "Source", "Reach", "State", "Hold", "Opened", "Reports", "Organization"];

export default function Queue({
  summary,
  lastCase,
}: {
  summary?: Schema["ModerationSummary"];
  lastCase: React.RefObject<string | undefined>;
}) {
  const { query, rows, filter, open, valid } = useQueue();
  const online = useOnline();
  const { go, update, search } = usePage();
  const [baseline, remember] = useState(summary?.open_cases);
  const [expanded, show] = useState<Case>();
  const [copy, setCopy] = useState("");
  const [columns, setColumns] = useState<Record<string, boolean>>({});
  const xl = useMedia("(min-width:80rem)"),
    lg = useMedia("(min-width:64rem)"),
    md = useMedia("(min-width:48rem)"),
    sm = useMedia("(min-width:40rem)"),
    wide = useMedia("(min-width:100rem)");
  const defaults: Record<string, boolean> = {
    Category: md,
    Source: xl,
    Reach: lg,
    State: md,
    Hold: lg,
    Opened: sm,
    Reports: wide,
    Organization: wide,
  };
  const visible = (label: string) => columns[label] ?? defaults[label];
  const [org, setOrg] = useState<Case["organization"]>();
  const [filters, openFilters] = useState(false);
  const count = summary?.open_cases;
  useEffect(() => {
    if (count !== undefined && (baseline === undefined || baseline > count)) remember(count);
  }, [count, baseline]);
  useEffect(() => {
    const id = lastCase.current;
    if (!id || !query.data) return;
    const frame = requestAnimationFrame(() => {
      document.querySelector<HTMLElement>('[role="row"][data-key="' + CSS.escape(id) + '"]')?.focus();
      lastCase.current = undefined;
    });
    return () => cancelAnimationFrame(frame);
  }, [query.data, lastCase]);
  useEffect(() => {
    if (filter.organization_id && rows[0]?.organization) setOrg(rows[0].organization);
  }, [filter.organization_id, rows[0]?.organization]);
  const newer = (count ?? 0) - (baseline ?? 0);
  const refresh = () => {
    remember(count);
    void query.refetch();
  };
  const selected = filter.category ?? [];
  const toggle = (keys: Case["category"][], v: boolean) =>
    update({
      category: v ? [...new Set([...selected, ...keys])] : selected.filter((key) => !keys.includes(key)),
    });
  const visit = (c: Case) => open(casePath(c.id));
  const { shortcuts } = usePreferences();
  useKeys({ "/": () => document.querySelector<HTMLInputElement>("#filter input")?.focus() }, !shortcuts);
  const clear = () => go(moderation, true);
  const clean = !search.size;
  const tags = [
    ...selected.map((key) => ({ id: key, name: categories[key], remove: () => toggle([key], false) })),
    ...(filter.status !== "open" && !filter.reference
      ? [
          {
            id: "status",
            name: "Status: " + statuses[filter.status ?? "all"],
            remove: () => update({ status: undefined }),
          },
        ]
      : []),
    ...(filter.legal_hold !== undefined
      ? [
          {
            id: "hold",
            name: filter.legal_hold ? "On hold" : "Not on hold",
            remove: () => update({ hold: undefined }),
          },
        ]
      : []),
    ...(filter.organization_id && org?.id === filter.organization_id && org.name.trim()
      ? [
          {
            id: "organization",
            name: visibleName(org.name),
            remove: () => update({ organization: undefined }),
          },
        ]
      : []),
    ...(filter.reference && valid
      ? [
          {
            id: "reference",
            name: filter.reference,
            remove: () => update({ reference: undefined, status: undefined }),
          },
        ]
      : []),
  ];
  const filterCount = tags.filter((t) => t.id !== "reference").length;
  const details = [
    {
      label: "Category",
      width: "8.25rem",
      render: (c: Case) => (
        <div className="truncate" title={categories[c.category]}>
          {categories[c.category]}
        </div>
      ),
    },
    { label: "Source", width: "6.5rem", render: (c: Case) => <Source source={c.source} /> },
    { label: "Reach", width: "9.75rem", render: (c: Case) => <Reach reach={c.reach} /> },
    { label: "State", width: "8rem", render: (c: Case) => <State status={c.status} /> },
    {
      label: "Hold",
      width: "6rem",
      render: (c: Case) =>
        c.legal_hold && (
          <span className="row tight">
            <Icon name="judge" variant="bold" />
            On hold
          </span>
        ),
    },
    { label: "Opened", width: "6rem", render: (c: Case) => <Time value={c.opened_at} /> },
    { label: "Reports", width: "5.5rem", numeric: true, render: (c: Case) => c.report_count },
    {
      label: "Organization",
      width: "12rem",
      render: (c: Case) =>
        c.organization && (
          <div className="row">
            <span className="tile">{initials(c.organization.name)}</span>
            <Name value={c.organization.name} />
            {!c.organization.slug && <small>Deleted</small>}
            {c.organization.suspended && <Status tone="danger">Suspended</Status>}
          </div>
        ),
    },
  ];
  const fields = details.filter((c) => visible(c.label));
  const copyValue = async (value: string) => {
    try {
      await copyText(value);
      setCopy("Copied");
    } catch {
      setCopy("Could not copy. Check clipboard access.");
    }
    setTimeout(() => setCopy(""), 2500);
  };
  const filtersContent = (
    <>
      <Choose
        hiddenLabel
        label="Status"
        options={options(statuses, "Status · ")}
        value={filter.status ?? "all"}
        onChange={(v) => update({ status: v === "open" ? undefined : v, reference: undefined })}
      />
      <Checklist label={"Category · " + (selected.length || "All")}>
        {(Object.keys(groups) as Case["severity"][]).map((key) => {
          const keys = groups[key],
            all = keys.every((k) => selected.includes(k));
          return (
            <div key={key}>
              <Check
                isSelected={all}
                isIndeterminate={!all && keys.some((k) => selected.includes(k))}
                onChange={(v) => toggle(keys, v)}
              >
                <b>{severity[key]}</b>
              </Check>
              <div className={s.nested}>
                {keys.map((k) => (
                  <Check key={k} isSelected={selected.includes(k)} onChange={(v) => toggle([k], v)}>
                    {categories[k]}
                  </Check>
                ))}
              </div>
            </div>
          );
        })}
      </Checklist>
      <Choose
        hiddenLabel
        label="Legal hold"
        options={options(holds, "Legal hold · ")}
        value={filter.legal_hold === undefined ? "any" : filter.legal_hold ? "true" : "false"}
        onChange={(v) => update({ hold: v === "any" ? undefined : v })}
      />
    </>
  );
  return (
    <>
      <div className={"toolbar " + s.toolbar}>
        {md ? (
          filtersContent
        ) : (
          <>
            <Button className={s.choice} onPress={() => openFilters(true)}>
              Filters{filterCount > 0 && " · " + filterCount}
            </Button>
            {filters && (
              <Panel title="Filters" close={() => openFilters(false)}>
                {filtersContent}
                <div className="actions">
                  <Button onPress={clear}>Clear filters</Button>
                  <Button variant="primary" onPress={() => openFilters(false)}>
                    Done
                  </Button>
                </div>
              </Panel>
            )}
          </>
        )}
        <Choose
          hiddenLabel
          label="Sort"
          options={options(sorts, "Sort · ")}
          value={filter.sort}
          onChange={(v) => update({ sort: v === "severity" ? undefined : v })}
        />
        <div className={"row " + s.tools}>
          <form
            id="filter"
            className={s.find}
            onSubmit={(e) => {
              e.preventDefault();
              if (valid && rows.length === 1) visit(rows[0]);
            }}
          >
            <Field
              hiddenLabel
              label="Find by reference"
              mono
              placeholder="Find by reference"
              icon="search-normal"
              value={search.get("reference") ?? ""}
              error={valid ? undefined : "Paste the whole reference. It has 36 characters."}
              onChange={(value) =>
                update({ reference: value.trim() || undefined, status: value.trim() ? "all" : undefined })
              }
            />
          </form>
          {newer > 0 && (
            <Button isDisabled={!online} onPress={refresh}>
              {newer} new {newer === 1 ? "case" : "cases"}
            </Button>
          )}
          <Button
            icon="refresh-arrow"
            tip="Refresh"
            variant="quiet"
            isDisabled={!online || !valid}
            onPress={refresh}
          />
          <div className="wide">
            <Checklist icon="row-vertical" label="Columns">
              {extra.map((key) => (
                <Check
                  key={key}
                  isSelected={visible(key)}
                  onChange={(v) => setColumns({ ...columns, [key]: v })}
                >
                  {key}
                </Check>
              ))}
            </Checklist>
          </div>
        </div>
      </div>
      {!!tags.length && (
        <div className={"row wrap " + s.filters}>
          {tags.map((t) => (
            <Button key={t.id} size="sm" onPress={t.remove} aria-label={"Remove " + t.name}>
              <span className="truncate">{t.name}</span>
              <Icon name="close" />
            </Button>
          ))}
          <Button variant="link" size="sm" onPress={clear}>
            Clear
          </Button>
        </div>
      )}
      {valid && (
        <Result query={query} clearFilters={clean ? undefined : clear}>
          {() =>
            rows.length ? (
              <>
                <div className={"table-scroll " + s.grid} key={search.toString()}>
                  <div
                    style={{
                      minWidth: (sm ? 21 + fields.reduce((n, c) => n + parseFloat(c.width), 0) : 0) + "rem",
                    }}
                  >
                    <Table
                      label="Moderation queue"
                      rowHeader="Object"
                      rowName={(c) => visibleName(c.key)}
                      id={(c) => c.id}
                      rows={rows}
                      open={visit}
                      columns={[
                        {
                          label: "Severity",
                          width: md ? "7rem" : "6rem",
                          render: (c) => <Severity item={c} />,
                        },
                        {
                          label: "Object",
                          render: (c) => <ObjectName path={c.key} type={c.file?.content_type} />,
                        },
                        ...fields,
                      ]}
                      actions={(c) => [
                        { label: "Open case", icon: "flag", run: () => visit(c) },
                        !md && { label: "Case details", icon: "info-circle", run: () => show(c) },
                        {
                          label: "Copy link to case",
                          icon: "link-2",
                          run: () => copyValue(location.origin + casePath(c.id)),
                        },
                        { label: "Copy object key", icon: "copy", run: () => copyValue(c.key) },
                        !!c.organization && {
                          label: "Show this organization’s cases",
                          icon: "folder-2",
                          run: () => go(organizationCases(c.organization!.id)),
                        },
                      ]}
                    />
                  </div>
                </div>
                <ListStatus count={rows.length} query={query}>
                  <span role="status">
                    {copy ||
                      (summary && summary.open_cases + " open · " + summary.held_cases + " on legal hold")}
                  </span>
                </ListStatus>
              </>
            ) : clean ? (
              <Empty
                title="No open cases"
                icon="flag"
                action={
                  <Link to={moderation} search={{ status: "all" }}>
                    Show closed cases
                  </Link>
                }
              >
                Reports and scanner findings appear here.
              </Empty>
            ) : (
              <div className="content">
                <div>
                  {filter.reference ? "No case has this reference." : "No cases match these filters."}{" "}
                  <Button variant="link" onPress={clear}>
                    {filter.reference ? "Clear" : "Clear filters"}
                  </Button>
                </div>
              </div>
            )
          }
        </Result>
      )}
      {expanded && (
        <Panel
          title={
            <>
              Case <code className="mono">{expanded.id.slice(0, 8)}</code>
            </>
          }
          close={() => show(undefined)}
        >
          <code>{visibleName(expanded.key)}</code>
          {details.map((c) => (
            <div className="row between" key={c.label}>
              <small>{c.label}</small>
              {c.render(expanded) || "—"}
            </div>
          ))}
          <Button onPress={() => visit(expanded)}>Open case</Button>
        </Panel>
      )}
    </>
  );
}
