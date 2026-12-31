import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Button, Field, Form, Loading, Notice, Panel, Time, visibleName } from "@parcel/ui";
import {
  api,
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
import { ProviderEmail } from "../../auth/providers/Providers";
import { twoStepSignIn } from "../../auth/steps/Terms";
import { Reveal } from "../../shell/Reveal";
import { Submit } from "../../shell/Submit";
import { problem, refused } from "../Actions";
import { directory, useRoles } from "../data";
import { RoleChoice } from "../roles/Permissions";
import { holds } from "../roles/rights";
import { invitations, route, type Invitation } from "./data";

export default function InviteMember({
  member,
  row,
  pending,
  done,
  close,
}: {
  member: Membership;
  row?: Invitation;
  pending?: Invitation[];
  done: (id: string) => void;
  close: () => void;
}) {
  const { id: org, name } = member.organization;
  const online = useOnline();
  const [address, edit] = useState(row?.email ?? "");
  const [blurred, check] = useState(false);
  const [role, select] = useState(row?.role.id ?? "");
  const [lost, replace] = useState(0);
  const [link, reveal] = useState<Pick<Schema["CreatedInvitation"], "url" | "invitation">>();
  const email = address.trim();
  const existing = pending?.some(
    (item) => item.email === email.toLowerCase() && Date.parse(item.expires_at) > Date.now(),
  );
  const duplicate = blurred && existing;
  const roles = useRoles(org);
  const selected = roles.data?.find((r) => r.id === role);
  const requirement = useGet(
    directory(org) + "/two-step",
    (signal) => api.GET("/orgs/{org}/two-step", { params: { path: { org } }, signal }),
    !row,
  );
  const list = useQuery({ ...invitations(org), enabled: !!row, refetchOnMount: "always" });
  const submit = useSubmission<Schema["CreateInvitationRequest"]>();
  const save = useSingleMutation({
    mutationFn: async () => {
      const body = { email, role_id: role };
      const { data } = await api.POST(route, { params: { path: { org } }, ...submit(body, [body, lost]) });
      reveal({ invitation: data!.invitation, url: data!.url });
    },
    onSuccess: () => void refresh(directory(org) + "/"),
    onError: (error) => {
      const p = problem(error);
      if (p?.code === "idempotency_secret_not_replayable") replace((key) => key + 1);
      if (p?.code === "already_member" || p?.code === "role_exceeds_your_own" || p?.status === 422)
        void refresh(directory(org) + "/");
    },
  });
  const issue = problem(save.error);
  const field = (key: string) => issue?.errors?.find((e) => e.field === key)?.detail;
  const already = issue?.code === "already_member";
  const denied = issue?.code === "permission_denied";
  const unavailable = issue?.code === "idempotency_secret_not_replayable";
  const uncertain =
    save.error &&
    !(save.error instanceof NotSent) &&
    (!issue || issue.status >= 500 || issue.code === "idempotency_in_progress");
  const stopped = denied || (row && (already || field("role_id") || issue?.code === "role_exceeds_your_own"));
  const disabled = !online || !email || !selected || !!roles.error || !holds(member.permissions, selected);
  if (link) {
    const { invitation } = link;
    return (
      <Reveal
        panel={Panel}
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
            <span>Role</span>
            <bdi>{visibleName(invitation.role.name)}</bdi>
            <span>Expires</span>
            <Time absolute value={invitation.expires_at} />
          </>
        }
        done={() => done(invitation.id)}
      >
        <p>
          Give it to the person alone, where you know that it is them: in person, on a call or in a chat that
          you both use already. Parcel does not check the address. While{" "}
          <ProviderEmail email={invitation.email} /> has no account, whoever opens the link can create it and
          join {name}.
        </p>
        <p>It works once, and for as long as you can invite to {name} with this role.</p>
      </Reveal>
    );
  }
  const title = row ? (
    <>
      Replace the invitation link for <ProviderEmail email={email} suffix="?" />
    </>
  ) : (
    "Invite member"
  );
  const cancel = (
    <div className="actions">
      <Button onPress={close}>Close</Button>
    </div>
  );
  if (row && !save.error && !save.isPending && !lost) {
    if (list.isFetching || list.error)
      return (
        <Panel compact title={title} close={close}>
          {list.isFetching ? <Loading /> : <Failure error={list.error} retry={list.refetch} />}
          {cancel}
        </Panel>
      );
    if (!list.data?.some((item) => item.id === row.id))
      return (
        <Panel compact title={title} close={close}>
          <p>This invitation is no longer pending. It was accepted or revoked, or it expired.</p>
          {cancel}
        </Panel>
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
    <Panel compact={!!row} title={title} close={close} locked={save.isPending}>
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
                The link that is outstanding stops working at once. The new link is for the same address and
                the same role, {visibleName(row.role.name)}. It is your invitation from then on: it works for
                as long as you can invite to {name} with this role.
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
                  already ? save.error?.message : field("email") && "Email address " + field("email") + "."
                }
                hint={
                  duplicate
                    ? email +
                      " has an invitation that is not used yet. A new one replaces it, and the link they have stops working."
                    : "The person joins with this address. Parcel does not check that it is theirs."
                }
              />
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
              {!requirement.error && requirement.data?.required && (
                <Notice tone="info">
                  {name} requires {twoStepSignIn}. The person sets it up after they join, and cannot open{" "}
                  {name} before that.
                </Notice>
              )}
              <p>Parcel sends no email. You copy the link in the next step and hand it over yourself.</p>
            </>
          ))}
        {unavailable ? (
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
    </Panel>
  );
}
