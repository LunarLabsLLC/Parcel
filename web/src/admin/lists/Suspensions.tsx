import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Name, Time, initials, useMedia, visibleName } from "@parcel/ui";
import { Table } from "@parcel/ui/table";
import {
  useSingleMutation,
  useSubmission,
  ApiError,
  api,
  usePaged,
  useOnline,
  refresh,
  type Schema,
} from "../../api/client";
import { Result } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { ListStatus } from "../../shell/List";
import { ScopedPanel, Refusal } from "../Scope";
import { moderation } from "../access";
import { casePath } from "../queue/model";
type Suspension = Schema["Suspension"];
export default function Suspensions() {
  const { go } = usePage();
  const query = usePaged([moderation + "/suspensions"], (query, signal) =>
    api.GET("/admin/moderation/suspensions", { params: { query }, signal }),
  );
  const [details, expand] = useState<Suspension>();
  const [item, select] = useState<Suspension>();
  const online = useOnline();
  const phone = useMedia("(max-width:47.9375rem)");
  const hide = phone ? "tablet" : "phone";
  const close = () => {
    select(undefined);
    job.reset();
  };
  const submit = useSubmission<Suspension>();
  const job = useSingleMutation({
    mutationFn: async () =>
      api.DELETE("/admin/moderation/suspensions/{organization_id}", {
        headers: submit(item!).headers,
        params: {
          path: { organization_id: item!.organization_id },
          query: { expected_created_at: item!.created_at },
        },
      }),
    onSuccess: () => {
      close();
      void refresh(moderation, "/me", "/orgs/");
    },
  });
  const problem = job.error instanceof ApiError ? job.error.problem : undefined;
  const current = problem?.current_suspension;
  const stale = problem?.code === "suspension_changed" || problem?.status === 404;
  return (
    <Result query={query}>
      {(data) => {
        const rows = data.pages.flatMap((p) => p.data);
        if (!rows.length) return <p className="content muted">No organization is suspended.</p>;
        return (
          <>
            <div className="table-scroll">
              <Table
                label="Suspended organizations"
                rows={rows}
                id={(o) => o.organization_id}
                rowName={(o) => visibleName(o.organization_name)}
                open={(o) => go(casePath(o.case_id))}
                actions={
                  phone
                    ? (o) => [
                        { label: "Suspension details", icon: "info-circle", run: () => expand(o) },
                        { label: "Open case", icon: "flag", run: () => go(casePath(o.case_id)) },
                        { label: "Lift suspension", icon: "slash", disabled: !online, run: () => select(o) },
                      ]
                    : undefined
                }
                columns={[
                  {
                    label: "Organization",
                    render: (o) => (
                      <div className="row">
                        <span className="avatar">{initials(o.organization_name)}</span>
                        <div className="grow stack tight">
                          <b>{visibleName(o.organization_name)}</b>
                          {phone ? (
                            <small>
                              <Time absolute value={o.created_at} />
                            </small>
                          ) : (
                            <code className="truncate">{o.organization_slug}</code>
                          )}
                        </div>
                      </div>
                    ),
                  },
                  {
                    label: "Suspended",
                    width: "11rem",
                    hide,
                    render: (o) => <Time absolute value={o.created_at} />,
                  },
                  {
                    label: "Case",
                    hide,
                    width: "6rem",
                    render: (o) => (
                      <Link className="resource" to={casePath(o.case_id)}>
                        <code className="mono">{o.case_id.slice(0, 8)}</code>
                      </Link>
                    ),
                  },
                  {
                    label: "Owners disabled",
                    width: "9rem",
                    numeric: true,
                    hide,
                    render: (o) => o.disabled_accounts.length,
                  },
                  {
                    label: "Notice",
                    hide: "tablet",
                    render: (o) => (
                      <div className="row">
                        <Name value={o.notice ?? "None"} />
                      </div>
                    ),
                  },
                  {
                    label: "Reason",
                    hide: "desktop",
                    render: (o) => (
                      <div className="row">
                        <Name value={o.reason} />
                      </div>
                    ),
                  },
                  {
                    label: "Actions",
                    width: "10rem",
                    hide,
                    render: (o) => (
                      <Button size="sm" tip="Lift suspension" isDisabled={!online} onPress={() => select(o)}>
                        Lift suspension
                      </Button>
                    ),
                  },
                ]}
              />
            </div>
            <ListStatus query={query} count={rows.length} />
            {details && (
              <ScopedPanel title={visibleName(details.organization_name)} close={() => expand(undefined)}>
                <p>
                  Slug · <code>{details.organization_slug}</code>
                </p>
                <p>
                  Suspended · <Time absolute value={details.created_at} />
                </p>
                <Link to={casePath(details.case_id)}>
                  Case <code className="mono">{details.case_id.slice(0, 8)}</code>
                </Link>
                <p>Owners disabled · {details.disabled_accounts.length}</p>
                <div className="stack tight">
                  <small>Notice</small>
                  <p>{visibleName(details.notice ?? "None")}</p>
                </div>
                <div className="stack tight">
                  <small>Reason</small>
                  <p>{visibleName(details.reason)}</p>
                </div>
                <div className="actions">
                  <Button
                    isDisabled={!online}
                    onPress={() => {
                      expand(undefined);
                      select(details);
                    }}
                  >
                    Lift suspension
                  </Button>
                </div>
              </ScopedPanel>
            )}
            {item && (
              <ScopedPanel
                title={"Lift the suspension of “" + visibleName(item.organization_name) + "”?"}
                close={close}
                locked={job.isPending}
              >
                <p>
                  Members can open the organization again. Its API keys and links work, and{" "}
                  {item.disabled_accounts.length ? (
                    <>
                      the {item.disabled_accounts.length}{" "}
                      {item.disabled_accounts.length === 1 ? "account" : "accounts"} this suspension disabled
                      can sign in, unless another suspension still disables them.
                    </>
                  ) : (
                    "no accounts need to be re-enabled."
                  )}
                </p>
                <Refusal
                  subject="suspension"
                  error={job.error}
                  label="Reload suspensions"
                  reload={() => {
                    close();
                    void query.refetch();
                  }}
                >
                  {problem?.status === 404
                    ? "This suspension was already lifted."
                    : current && (
                        <div className="stack tight">
                          <b>Not lifted. This organization was suspended again after this list was loaded.</b>
                          <p>
                            The suspension now in force began <Time absolute value={current.created_at} />,
                            from case <code>{current.case_id.slice(0, 8)}</code>.
                          </p>
                        </div>
                      )}
                </Refusal>
                <div className="actions">
                  <Button isDisabled={job.isPending} onPress={close}>
                    {stale ? "Close" : "Cancel"}
                  </Button>
                  {!stale && (
                    <Button
                      variant="primary"
                      pending={job.isPending}
                      isDisabled={!online}
                      onPress={() => job.mutate()}
                    >
                      Lift suspension
                    </Button>
                  )}
                </div>
              </ScopedPanel>
            )}
          </>
        );
      }}
    </Result>
  );
}
