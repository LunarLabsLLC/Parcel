import { Notice, visibleName } from "@parcel/ui";
import { api, refresh, type Schema } from "../../api/client";
import { ProviderEmail } from "../../auth/providers/Providers";
import { signIn, twoStepSignIn } from "../../auth/steps/Terms";
import { problem, refused } from "../../organization/Actions";
import { instanceRoute } from "../../organization/invitations/data";
import { Confirm } from "../../shell/List";
import { ScopedPanel } from "../Scope";

export default function Administrator({
  account,
  close,
  done,
}: {
  account: Schema["Account"];
  close: () => void;
  done: (next: Schema["Account"]) => void;
}) {
  const grant = !account.instance_admin;
  const person = <bdi>{visibleName(account.name)}</bdi>;
  const email = <ProviderEmail email={account.email} />;
  return (
    <Confirm
      panel={ScopedPanel}
      title={
        grant ? <>Make {email} an instance administrator?</> : <>Remove {email} as instance administrator?</>
      }
      primary={grant}
      action={grant ? "Make instance administrator" : "Remove administrator"}
      progress={grant ? "Making instance administrator" : "Removing instance administrator"}
      close={close}
      stop={(error) => {
        const issue = problem(error);
        return (
          issue?.status === 404 ||
          issue?.code === "self_instance_admin" ||
          issue?.code === "last_instance_admin" ||
          issue?.code === "account_disabled"
        );
      }}
      failure={refused}
      run={async () => {
        const { data } = await api.PUT("/admin/accounts/{account_id}/instance-admin", {
          params: { path: { account_id: account.id } },
          body: { instance_admin: grant },
        });
        done(data!);
        if (!grant) void refresh(instanceRoute);
      }}
    >
      {grant ? (
        <>
          <p>
            {person} can then open Instance administration of {location.host}: moderation, the quotas of every
            organization, sign-in providers, the audit log and People.
          </p>
          <p>
            <strong>An administrator can create a recovery link for any account, and so get into it.</strong>
          </p>
          {!account.two_step && (
            <Notice tone="caution">
              This account does not use {twoStepSignIn}. Its password alone would open the administration.
            </Notice>
          )}
        </>
      ) : (
        <p>
          {person} can no longer open Instance administration. Their account, their organizations and their{" "}
          {signIn} do not change. Recovery links and invitations that they created stop working.
        </p>
      )}
      <p>The audit log records that you did this.</p>
    </Confirm>
  );
}
