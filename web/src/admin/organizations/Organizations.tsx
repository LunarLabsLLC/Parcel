import { lazy, Suspense, useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Choose, Loading, Name, Status, Tag, initials } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import { api, refresh, useGet, useOnline, usePaged, useSingleMutation, type Schema } from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { Filter, ListStatus } from "../../shell/List";
import { usePage } from "../../shell/location";
import { amount } from "../../organization/data";
import { toast } from "../../organization/Actions";
import { Figure } from "../../quotas/Figure";
import { format, type Instance, type Limits, type Kind } from "../../quotas/limits";
import { ScopedPanel } from "../Scope";
import { authentication, moderation } from "../access";
import { Registration } from "./Registration";
import quota from "../../quotas/Quotas.module.css";
import s from "../people/People.module.css";

const EndUploads = lazy(() => import("./EndUploads"));
const Edit = lazy(() => import("./Edit"));
const base = "/admin/organizations";
const states: Record<Schema["QuotaState"], string> = {
  near_limit: "Near a quota",
  reached: "Quota reached",
  ok: "Below the marks",
  no_limit: "No limit",
};
const options = [
  { id: "any", label: "All states" },
  ...Object.entries(states).map(([id, label]) => ({ id, label })),
];
function Defaults({ values, missing }: { values: Limits; missing: boolean }) {
  function item(kind: Kind) {
    const n = values[`quota_${kind}`];
    return n === null ? (
      missing ? (
        <Status tone="caution">Not set</Status>
      ) : (
        "No limit"
      )
    ) : (
      format(kind, n) + (kind === "objects" ? " objects" : "")
    );
  }
  return (
    <>
      {item("bytes")} and {item("objects")}
    </>
  );
}
type Dialog = { row: Instance; mode: "edit" | "count" | "details" | "uploads" };
export default function Organizations() {
  const online = useOnline();
  const { search, update } = usePage();
  const term = search.get("q")?.trim() || undefined;
  const filter = search.get("state") as Schema["QuotaState"] | null;
  const state = filter && Object.hasOwn(states, filter) ? filter : undefined;
  const query = usePaged([base, term, state], (query, signal) =>
    api.GET("/admin/organizations", { params: { query: { ...query, search: term, state } }, signal }),
  );
  const auth = useGet(authentication, (signal) => api.GET("/admin/authentication", { signal }));
  const registration = auth.data?.registration;
  const [dialog, show] = useState<Dialog>();
  const [latest, set] = useState<Instance>();
  const close = () => show(undefined);
  const changed = (row: Instance) => {
    set(row);
    void refresh(base, "/me", "/orgs/").then(() => set(undefined));
  };
  const recount = useSingleMutation({
    mutationFn: (row: Instance) =>
      api.POST("/admin/organizations/{organization_id}/recount", {
        params: { path: { organization_id: row.id } },
      }),
    onSuccess: ({ data }) => {
      const { organization, buckets_counted: n, buckets_corrected: k } = data!;
      changed(organization);
      if (n === 0) return void toast("Counted again. " + organization.name + " has no buckets.");
      if (n === 1)
        return void toast(
          "Counted again. The bucket of " +
            organization.name +
            (k ? " was wrong, and its numbers are right now." : " was correct."),
        );
      const total = amount(n, "bucket") + " of " + organization.name;
      toast(
        "Counted again. " +
          (k
            ? k +
              " of the " +
              total +
              (k === 1
                ? " was wrong, and its numbers are right now."
                : " were wrong, and their numbers are right now.")
            : "None of the " + total + " was wrong."),
      );
    },
  });
  return (
    <>
      {query.isFetching && query.data && <div role="status" className="refreshing" aria-label="Refreshing" />}
      <Result query={query} layout="usage">
        {({ pages }) => {
          const { defaults, organizations_per_account, notice_percents } = pages[0];
          const rows = Array.from(
            new Map(
              pages.flatMap((p) => p.data).map((o) => [o.id, o.id === latest?.id ? latest : o]),
            ).values(),
          );
          const own = (r: Instance) => (r.kind === "personal" ? defaults.personal : defaults.organization);
          const same =
            defaults.personal.quota_bytes === defaults.organization.quota_bytes &&
            defaults.personal.quota_objects === defaults.organization.quota_objects;
          const cell = (r: Instance, k: Kind) =>
            recount.isPending && recount.variables.id === r.id ? (
              <span role="status">Counting…</span>
            ) : (
              <Figure use={r} kind={k} admin defaults={r[`quota_${k}`] === null} />
            );
          const owners = (r: Instance) => r.owners.map((o) => o.name).join(", ") || "—";
          return (
            <>
              <div className="content">
                {registration && registration.configured !== registration.effective && (
                  <Registration data={registration} limit={organizations_per_account} summary />
                )}
                <Failure error={auth.error} retry={auth.refetch} />
                <div className="stack">
                  <dl className={s.facts}>
                    <dt>Organizations get</dt>
                    <dd>
                      <Defaults values={defaults.organization} missing={!!registration?.missing.length} />
                    </dd>
                    <dt>Personal organizations get</dt>
                    <dd>{same ? "The same" : <Defaults values={defaults.personal} missing={false} />}</dd>
                    <dt>One person can create</dt>
                    <dd>{amount(organizations_per_account, "organization")}</dd>
                    <dt>Notices at</dt>
                    <dd>{new Intl.ListFormat("en-GB").format(notice_percents.map((p) => p + "%"))}</dd>
                  </dl>
                  <small>
                    Set in the server’s configuration. An organization follows these values unless it has its
                    own below.
                  </small>
                </div>
              </div>
              <div className="toolbar">
                <Filter label="Name or slug" debounce />
                <Choose
                  label="State"
                  hiddenLabel
                  value={state ?? "any"}
                  options={options}
                  onChange={(value) => update({ state: value === "any" ? undefined : value })}
                />
              </div>
              {recount.error && (
                <div className="content">
                  <Failure error={recount.error} retry={() => recount.mutate(recount.variables)} />
                </div>
              )}
              {rows.length ? (
                <div className={"table-scroll " + quota.rows}>
                  <Table
                    label="Organizations"
                    rows={rows}
                    id={(o) => o.id}
                    rowName={(o) => o.name}
                    open={(row) => show({ row, mode: "details" })}
                    columns={[
                      {
                        label: "Organization",
                        render: (o) => (
                          <div className="row">
                            <span className="avatar">{initials(o.name)}</span>
                            <div className={quota.identity}>
                              <Name value={o.name} wrap />
                              <code className="truncate">{o.slug}</code>
                              {o.kind === "personal" && (
                                <span>
                                  <Tag>Personal</Tag>
                                </span>
                              )}
                              {o.suspended && (
                                <Link to={moderation + "/suspensions"}>
                                  <Tag tone="caution">Suspended</Tag>
                                </Link>
                              )}
                            </div>
                          </div>
                        ),
                      },
                      { label: "Owners", width: "15%", hide: "phone", render: owners },
                      { label: "Projects", width: "9%", hide: "tablet", render: (o) => o.project_count },
                      { label: "Storage", width: "clamp(8rem, 22%, 22rem)", render: (r) => cell(r, "bytes") },
                      { label: "Objects", width: "21%", hide: "tablet", render: (r) => cell(r, "objects") },
                    ]}
                    actions={(row) => [
                      {
                        label: "Change quotas",
                        icon: "edit-2",
                        disabled: !online,
                        reason: online ? undefined : "Connection lost.",
                        run: () => {
                          show({ row, mode: "edit" });
                          void query.refetch();
                        },
                      },
                      {
                        label: "Count again",
                        icon: "refresh-arrow",
                        disabled: !online || recount.isPending,
                        reason: !online
                          ? "Connection lost."
                          : recount.isPending
                            ? "A count is in progress."
                            : undefined,
                        run: () => show({ row, mode: "count" }),
                      },
                      {
                        label: "End running uploads",
                        icon: "minus-circle",
                        disabled: !online,
                        reason: online ? undefined : "Connection lost.",
                        run: () => show({ row, mode: "uploads" }),
                      },
                    ]}
                  />
                </div>
              ) : (
                <div className="content">
                  <p>No organizations match these filters.</p>
                  <div>
                    <Button onPress={() => update({ q: undefined, state: undefined })}>Clear filters</Button>
                  </div>
                </div>
              )}
              {!!rows.length && <ListStatus query={query} count={rows.length} />}
              {dialog &&
                (dialog.mode === "uploads" ? (
                  <Suspense fallback={<Loading />}>
                    <EndUploads row={dialog.row} close={close} />
                  </Suspense>
                ) : dialog.mode === "edit" ? (
                  <Suspense fallback={<Loading />}>
                    <Edit
                      initial={dialog.row}
                      usage={rows.find((row) => row.id === dialog.row.id) ?? dialog.row}
                      defaults={own(dialog.row)}
                      close={close}
                      update={changed}
                    />
                  </Suspense>
                ) : dialog.mode === "count" ? (
                  <ScopedPanel title={"Count the use of “" + dialog.row.name + "” again?"} close={close}>
                    <p>
                      Parcel counts each bucket of {dialog.row.name} again. Uploads to a bucket wait while it
                      is counted. This is for numbers that are wrong after a change by hand in the database.
                    </p>
                    <div className="actions">
                      <Button onPress={close}>Cancel</Button>
                      <Button
                        variant="primary"
                        isDisabled={!online}
                        tip={online ? undefined : "Connection lost."}
                        onPress={() => {
                          recount.mutate(dialog.row);
                          close();
                        }}
                      >
                        Count again
                      </Button>
                    </div>
                  </ScopedPanel>
                ) : (
                  <ScopedPanel title={dialog.row.name} close={close}>
                    <code>{dialog.row.slug}</code>
                    <p>Owners · {owners(dialog.row)}</p>
                    <p>{amount(dialog.row.project_count, "project")}</p>
                    <div className="stack tight">
                      <h3>Storage</h3>
                      {cell(dialog.row, "bytes")}
                    </div>
                    <div className="stack tight">
                      <h3>Objects</h3>
                      {cell(dialog.row, "objects")}
                    </div>
                  </ScopedPanel>
                ))}
            </>
          );
        }}
      </Result>
    </>
  );
}
