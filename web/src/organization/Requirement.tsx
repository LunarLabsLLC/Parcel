import { useState, type ReactNode } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Loading, Notice, Panel, Status, Time, visibleName } from "@parcel/ui";
import {
  api,
  ApiError,
  client,
  refresh,
  useConfig,
  useGet,
  useOnline,
  useSingleMutation,
  type Membership,
  type Schema,
} from "../api/client";
import { Failure, Result } from "../api/Feedback";
import { twoStepSignIn } from "../auth/steps/Terms";
import { KeyLifetime } from "./accounts/KeyLifetime";
import Recent from "../auth/steps/Recent";
import { orgPath } from "../shell/location";
import { List } from "./MemberList";

type Requirement = Schema["TwoStepRequirement"];
function count(m: Schema["TwoStepMembers"]) {
  return m.using + " of " + m.total + (m.total === 1 ? " member uses" : " members use");
}
function without(m: Schema["TwoStepMembers"]) {
  return m.total - m.using;
}

export default function RequirementPage({ member, user }: { member: Membership; user: Schema["User"] }) {
  const { name, id: org } = member.organization;
  const online = useOnline();
  const providers = useConfig().data?.oidc_providers ?? [];
  const via = providers.length === 1 ? providers[0].name : "a provider";
  const path = "/orgs/" + org + "/two-step";
  const params = { path: { org } };
  const query = useGet(path, (signal) => api.GET("/orgs/{org}/two-step", { params, signal }));
  const [open, set] = useState(false);
  const [review, show] = useState<Requirement>();
  const [changed, warn] = useState(false);
  const [recent, ask] = useState(false);
  const [notice, tell] = useState<ReactNode>();
  const members = {
    to: "/" + orgPath(member.organization) + "/-/members",
    search: { without_two_step: "true" },
  };
  function close() {
    set(false);
    warn(false);
    show(undefined);
    save.reset();
    read.reset();
  }
  const read = useSingleMutation({
    mutationFn: async () => (await api.GET("/orgs/{org}/two-step", { params })).data!,
    onSuccess: (data) => {
      client.setQueryData([path], data);
      if (!data.members || (!data.required && !data.members.own_two_step)) close();
      else show(data);
    },
  });
  const save = useSingleMutation({
    mutationFn: async () => {
      const required = !review!.required;
      return (
        await api.PUT("/orgs/{org}/two-step", {
          params,
          body: { required, review: required ? review!.members!.review : undefined },
        })
      ).data!;
    },
    onSuccess: (data) => {
      client.setQueryData([path], data);
      tell(
        <>
          {name} {data.required ? "now requires" : "no longer requires"} {twoStepSignIn}.
        </>,
      );
      close();
      void refresh("/me", "/orgs/" + org + "/members");
    },
    onError: (error) => {
      if (!(error instanceof ApiError)) return;
      switch (error.problem.code) {
        case "recent_sign_in_required":
          ask(true);
          break;
        case "members_changed":
          warn(true);
          show(undefined);
          read.mutate();
          break;
        case "own_two_step_off":
          close();
          void query.refetch();
          break;
      }
    },
  });
  const info = (r: Requirement) =>
    providers.length > 0 &&
    !r.provider_sign_in_counts && (
      <p className="muted">
        Signing in with {via} does not count. Every member needs a passkey or an authenticator app in Parcel,
        also those who use a second step at {providers.length === 1 ? via : "their provider"}.
      </p>
    );
  const m = review?.members;
  const blocked = m ? without(m) : 0;
  const busy = save.isPending || read.isPending;
  const action = (required: boolean) => (
    <span>
      {required ? "Stop requiring" : "Require"} {twoStepSignIn}
    </span>
  );
  const back = () => {
    ask(false);
    save.reset();
  };
  return (
    <div className="scroll">
      <div className="content form">
        {notice && <Notice tone="success">{notice}</Notice>}
        <Result inline query={query} layout="table">
          {(r) => (
            <>
              <section className="stack">
                <div className="row wrap">
                  <h2>Two-step sign-in</h2>
                  {r.required ? <Status tone="success">Required</Status> : <Status>Not required</Status>}
                  {r.required && r.since && (
                    <small>
                      since <Time day value={r.since} />
                      {r.required_by && " by " + visibleName(r.required_by.name)}
                    </small>
                  )}
                </div>
                <div className="row wrap between">
                  <div className="grow stack tight" style={{ flexBasis: "16rem" }}>
                    <p>
                      {r.required ? (
                        <>
                          Members need {twoStepSignIn} to open {name}.
                        </>
                      ) : (
                        "Members can open " + name + " with a password alone."
                      )}
                    </p>
                    {r.members && (
                      <p className="small muted">
                        {count(r.members)} {twoStepSignIn}.
                      </p>
                    )}
                  </div>
                  {r.members && (
                    <Button
                      variant={r.required ? "secondary" : "primary"}
                      isDisabled={!online || (!r.required && !r.members.own_two_step)}
                      onPress={() => {
                        tell("");
                        set(true);
                        if (r.required) show(r);
                        else read.mutate();
                      }}
                    >
                      {action(r.required)}
                    </Button>
                  )}
                </div>
                {!r.members ? (
                  <small>Only owners can change this setting.</small>
                ) : (
                  !r.required &&
                  !r.members.own_two_step && (
                    <p>
                      <Link to="/account/security">Set up {twoStepSignIn} for your own account first.</Link>
                    </p>
                  )
                )}
                {info(r)}
              </section>
              {r.members && (
                <section className="stack">
                  <h2 className="row between">
                    <span>
                      {r.required ? "Shut out until they set it up" : <>Members without {twoStepSignIn}</>}
                    </span>
                    <small style={{ whiteSpace: "nowrap" }}>{without(r.members)}</small>
                  </h2>
                  {without(r.members) ? (
                    <List rows={r.members.without} joined={false} />
                  ) : (
                    <p>Every member uses {twoStepSignIn}.</p>
                  )}
                  {without(r.members) > r.members.without.length && (
                    <p>
                      <Link {...members}>All {without(r.members)} in Members</Link>
                    </p>
                  )}
                </section>
              )}
            </>
          )}
        </Result>
        {member.permissions.includes("member:read") && <KeyLifetime member={member} user={user} />}
        {open && (
          <Panel
            title={
              <>
                {action(!!review?.required)} for “{name}”?
              </>
            }
            close={close}
            locked={busy}
          >
            {changed && (
              <Notice tone="caution">Not saved. The members changed while this dialog was open.</Notice>
            )}
            {read.isPending ? (
              <Loading layout="form" />
            ) : read.error ? (
              <Failure error={read.error} retry={() => read.mutate()} />
            ) : (
              review &&
              m &&
              (review.required ? (
                <p>
                  Members can again open {name} with a password alone. Nobody’s own {twoStepSignIn} is turned
                  off.
                </p>
              ) : (
                <>
                  {info(review)}
                  <p>{count(m)} it already.</p>
                  {blocked > 0 && (
                    <>
                      <p>
                        {blocked} {blocked === 1 ? "member does" : "members do"} not. They keep their accounts
                        and their other organizations, but they cannot open {name} until they set it up.
                      </p>
                      <div className="stack tight">
                        {m.without.map((row) => (
                          <span key={row.user_id}>
                            {visibleName(row.name)} · {row.role.name}
                          </span>
                        ))}
                        {blocked > m.without.length && (
                          <Link {...members}>and {blocked - m.without.length} more</Link>
                        )}
                      </div>
                    </>
                  )}
                  <p>API keys, upload keys, S3 access keys and service accounts are not affected.</p>
                </>
              ))
            )}
            {!(save.error instanceof ApiError && save.error.problem.code === "members_changed") && (
              <Failure error={save.error} />
            )}
            <div className="actions">
              <Button isDisabled={save.isPending} onPress={close}>
                Cancel
              </Button>
              {review && (
                <Button
                  variant="primary"
                  pending={save.isPending}
                  isDisabled={!online || read.isPending}
                  onPress={() => save.mutate()}
                >
                  {action(review.required)}
                </Button>
              )}
            </div>
          </Panel>
        )}
        {recent && <Recent user={user} exit={back} done={back} />}
      </div>
    </div>
  );
}
