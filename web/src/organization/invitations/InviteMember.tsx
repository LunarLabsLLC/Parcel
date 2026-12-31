import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Button, Field, Form, Loading, Notice, Panel, Time, visibleName } from "@parcel/ui";
import {
  api,
  ApiError,
  NotSent,
  refresh,
  useGet,
  useOnline,
  useSingleMutation,
  useSubmission,
  type Membership,
  type Schema,
} from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { ScopedPanel } from "../../admin/Scope";
import { useDefaults } from "../../admin/organizations/Registration";
import { value } from "../../quotas/limits";
import { waitMessage } from "../../auth/steps/Code";
import { ProviderEmail } from "../../auth/providers/Providers";
import { twoStepSignIn } from "../../auth/steps/Terms";
import { Reveal } from "../../shell/Reveal";
import { Submit } from "../../shell/Submit";
import { problem, refused } from "../Actions";
import { amount, directory, useRoles } from "../data";
import { RoleChoice } from "../roles/Permissions";
import { holds } from "../roles/rights";
import { instanceRoute, invitations, route, type Invitation } from "./data";
import s from "./Pending.module.css";

export default function InviteMember({
  member,
  initial,
  row,
  pending,
  done,
  close,
}: {
  member?: Membership;
  initial?: string;
  row?: Invitation;
  pending?: Invitation[];
  done: (id: string) => void;
  close: () => void;
}) {
  const org = member?.organization.id ?? "";
  const name = member?.organization.name;
  const Dialog = member ? Panel : ScopedPanel;
  const scope = member ? directory(org) + "/" : instanceRoute;
  const online = useOnline();
  const [address, edit] = useState(row?.email ?? initial ?? "");
  const [blurred, check] = useState(false);
  const [role, select] = useState(row?.role?.id ?? "");
  const [lost, replace] = useState(0);
  const [link, reveal] = useState<{ url: string; invitation: Invitation }>();
  const email = address.trim();
  const existing = pending?.some(
    (item) => item.email === email.toLowerCase() && Date.parse(item.expires_at) > Date.now(),
  );
  const roles = useRoles(org, !!member);
  const selected = roles.data?.find((r) => r.id === role);
  const requirement = useGet(
    directory(org) + "/two-step",
    (signal) => api.GET("/orgs/{org}/two-step", { params: { path: { org } }, signal }),
    !!member && !row,
  );
  const list = useQuery({ ...invitations(org), enabled: !!row, refetchOnMount: "always" });
  const submit = useSubmission<Schema["CreateInvitationRequest"]>();
  const invite = useSubmission<Schema["CreateInstanceInvitationRequest"]>();
  const save = useSingleMutation({
    mutationFn: async () => {
      const body = { email, role_id: role };
      const { data } = member
        ? await api.POST(route, { params: { path: { org } }, ...submit(body, [body, lost]) })
        : await api.POST(instanceRoute, invite({ email }, [email, lost]));
      reveal({ invitation: data!.invitation, url: data!.url });
    },
    onSuccess: () => void refresh(scope),
    onError: (error) => {
      const p = problem(error);
      if (p?.code === "idempotency_secret_not_replayable") replace((key) => key + 1);
      if (
        p?.code === "account_exists" ||
        p?.code === "already_member" ||
        p?.code === "role_exceeds_your_own" ||
        p?.status === 422
      )
        void refresh(scope);
    },
  });
  const issue = problem(save.error);
  const duplicate = blurred && existing && !save.error && !lost;
  const field = (key: string) => issue?.errors?.find((e) => e.field === key)?.detail;
  const exists = issue?.code === "account_exists";
  const already = exists || issue?.code === "already_member";
  const retryAt = issue?.status === 429 && save.error instanceof ApiError && save.error.retryAfter;
  const denied = issue?.code === "permission_denied";
  const unavailable = issue?.code === "idempotency_secret_not_replayable";
  const uncertain =
    save.error &&
    !(save.error instanceof NotSent) &&
    (!issue || issue.status >= 500 || issue.code === "idempotency_in_progress");
  const stopped = denied || (row && (already || field("role_id") || issue?.code === "role_exceeds_your_own"));
  const disabled =
    !online || !email || (!!member && (!selected || !!roles.error || !holds(member.permissions, selected)));
  if (link) {
    const { invitation } = link;
    return (
      <Reveal
        panel={Dialog}
        restoreFocus={() => document.querySelector<HTMLButtonElement>("#head-actions button")}
        title={
          <>
            Invitation link for <ProviderEmail email={invitation.email} />
          </>
        }
        copy="Copy invitation link"
        url={link.url}
        facts={
          <>
            {invitation.role && (
              <>
                <span>Role</span>
                <bdi>{visibleName(invitation.role.name)}</bdi>
              </>
            )}
            <span>Expires</span>
            <Time absolute value={invitation.expires_at} />
          </>
        }
        done={() => done(invitation.id)}
      >
        <p>
          Give it to the person alone, where you know that it is them: in person, on a call or in a chat that
          you both use already. Parcel does not check the address.{" "}
          {member ? (
            <>
              While <ProviderEmail email={invitation.email} /> has no account, whoever opens the link can
              create it and join {name}.
            </>
          ) : (
            "Whoever opens the link can create the account."
          )}
        </p>
        <p>
          It works once, and for as long as you{" "}
          {member ? <>can invite to {name} with this role</> : "are an administrator of this instance"}.
        </p>
      </Reveal>
    );
  }
  const title = row ? (
    <>
      Replace the invitation link for <ProviderEmail email={email} suffix="?" />
    </>
  ) : member ? (
    "Invite member"
  ) : (
    "Invite person"
  );
  const cancel = (
    <div className="actions">
      <Button onPress={close}>Close</Button>
    </div>
  );
  if (row && !save.error && !save.isPending && !lost) {
    if (list.isFetching || list.error)
      return (
        <Dialog compact title={title} close={close}>
          {list.isFetching ? <Loading lines={member ? 5 : 4} /> : <Failure error={list.error} retry={list.refetch} />}
          {cancel}
        </Dialog>
      );
    if (!list.data?.some((item) => item.id === row.id))
      return (
        <Dialog compact title="This invitation is no longer pending" close={close}>
          <p>
            {member
              ? "It was accepted or revoked, or it expired."
              : "Its account was created, or it was revoked, or it expired."}
          </p>
          {cancel}
        </Dialog>
      );
  }
  const replacing = !!row || lost || duplicate;
  const action = uncertain
    ? "Try again"
    : row || lost
      ? "Replace link"
      : duplicate
        ? "Replace invitation"
        : "Create invitation";
  return (
    <Dialog compact={!!row} title={title} close={close} locked={save.isPending}>
      <Form
        className="stack"
        onSubmit={(event) => {
          event.preventDefault();
          if (stopped || disabled) return;
          if (!blurred && existing && !row) {
            check(true);
            return;
          }
          save.mutate();
        }}
      >
        {!stopped &&
          (row ? (
            <>
              <p>
                The link that is outstanding stops working at once. The new link is for the same address
                {row.role && <> and the same role, {visibleName(row.role.name)}</>}. It is your invitation
                from then on: it works for as long as you{" "}
                {member ? <>can invite to {name} with this role</> : "are an administrator of this instance"}.
              </p>
              <p>You copy the new link in the next step.</p>
            </>
          ) : (
            <>
              <Field
                label="Email address"
                name="email"
                type="email"
                autoFocus
                autoComplete="off"
                spellCheck="false"
                maxLength={254}
                isRequired
                isReadOnly={save.isPending}
                fixed={!!lost}
                value={address}
                onChange={(value) => {
                  edit(value);
                  check(false);
                  save.reset();
                }}
                onBlur={() => check(true)}
                error={
                  exists
                    ? "An account has this address already. Find it under Accounts."
                    : already
                      ? save.error?.message
                      : field("email") && "Email address " + field("email") + "."
                }
                hint={
                  duplicate
                    ? email +
                      " has an invitation that is not used yet. A new one replaces it, and the link they have stops working."
                    : member
                      ? "The person joins with this address. Parcel does not check that it is theirs."
                      : "Enter the whole address. Each invitation is recorded."
                }
              />
              {member ? (
                <Result inline query={roles}>
                  {(items) => (
                    <RoleChoice
                      kind="member"
                      roles={items}
                      value={role}
                      permissions={member.permissions}
                      onChange={(id) => {
                        select(id);
                        save.reset();
                      }}
                      disabled={save.isPending || !!lost}
                      error={field("role_id") && "Role " + field("role_id") + "."}
                    />
                  )}
                </Result>
              ) : (
                <Workspace />
              )}
              {member && !requirement.error && requirement.data?.required && (
                <Notice tone="info">
                  {name} requires {twoStepSignIn}. The person sets it up after they join, and cannot open{" "}
                  {name} before that.
                </Notice>
              )}
              <p className={member ? undefined : s.description}>
                Parcel sends no email. You copy the link in the next step and hand it over yourself.
              </p>
            </>
          ))}
        {retryAt ? (
          <Notice>{waitMessage(retryAt)}</Notice>
        ) : unavailable ? (
          <Notice>
            An invitation was created, and its link cannot be shown again. Replace the link to get one that
            you can copy.
          </Notice>
        ) : uncertain ? (
          <Notice>The request got no answer.</Notice>
        ) : (
          (row || !already) && refused(save.error, "invitation", undefined, row ? [] : ["email", "role_id"])
        )}
        {save.isPending && (
          <span role="status" className="sr">
            {replacing ? "Replacing link" : "Creating invitation"}
          </span>
        )}
        {stopped ? (
          cancel
        ) : (
          <Submit
            close={close}
            action={action}
            disabled={disabled}
            pending={save.isPending}
            tip={online ? undefined : "Connection lost."}
          />
        )}
      </Form>
    </Dialog>
  );
}

function Workspace() {
  const defaults = useDefaults();
  const data = defaults.data;
  if (defaults.isFetching) return <Loading lines={3} />;
  const personal = data?.defaults.personal;
  const bytes = personal?.quota_bytes;
  const objects = personal?.quota_objects;
  const limits =
    bytes == null && objects == null
      ? "without a quota"
      : (bytes == null ? "without a storage quota" : "with " + value("bytes", bytes)) +
        " and " +
        (objects == null ? "without an object quota" : value("objects", objects));
  const summary = (
    <p className={s.description}>
      The person creates an account with this address and joins no organization.{" "}
      {defaults.error || !data ? (
        <>
          They get a personal workspace. See <Link to="/admin/organizations">Organizations</Link> for the
          limits.
        </>
      ) : (
        <>
          They get a personal workspace {limits}, and can create{" "}
          {amount(data.organizations_per_account, "organization")}.
        </>
      )}{" "}
      They are no administrator of this instance.
    </p>
  );
  return !defaults.error && (bytes === null || objects === null) ? (
    <Notice tone="caution">{summary}</Notice>
  ) : (
    summary
  );
}
