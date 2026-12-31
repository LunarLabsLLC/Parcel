import { api, refresh, type Membership } from "../../api/client";
import { ProviderEmail } from "../../auth/providers/Providers";
import { ScopedPanel } from "../../admin/Scope";
import { Confirm } from "../../shell/List";
import { problem, refused, toast } from "../Actions";
import { directory } from "../data";
import { instanceRoute, type Invitation } from "./data";

export default function Revoke({
  member,
  row,
  close,
  missing,
}: {
  member?: Membership;
  row: Invitation;
  close: () => void;
  missing: () => void;
}) {
  const org = member?.organization.id;
  return (
    <Confirm
      panel={member ? undefined : ScopedPanel}
      compact
      title={
        <>
          Revoke the invitation for <ProviderEmail email={row.email} suffix="?" />
        </>
      }
      action="Revoke invitation"
      progress="Revoking invitation"
      close={close}
      stop={(error) => problem(error)?.code === "permission_denied"}
      failure={(error) => refused(error, "invitation")}
      run={async () => {
        const current = document.querySelector(`[data-key="${CSS.escape(row.id)}"]`);
        const next = current?.nextElementSibling ?? current?.previousElementSibling;
        try {
          const path = { invitation_id: row.id };
          if (org)
            await api.DELETE("/orgs/{org}/invitations/{invitation_id}", {
              params: { path: { org, ...path } },
            });
          else await api.DELETE("/admin/invitations/{invitation_id}", { params: { path } });
          toast("Revoked the invitation for " + row.email);
        } catch (error) {
          if (!(error instanceof Error) || problem(error)?.status !== 404) throw error;
          missing();
        }
        await refresh(org ? directory(org) + "/" : instanceRoute);
        requestAnimationFrame(() => {
          const target = next?.isConnected ? next.querySelector("button") : null;
          (target ?? document.querySelector<HTMLButtonElement>("#head-actions button"))?.focus();
        });
      }}
    >
      <p>
        The link stops working at once
        {member && (
          <>
            , and <ProviderEmail email={row.email} /> does not join {member.organization.name}
          </>
        )}
        . You can invite them again at any time.
      </p>
    </Confirm>
  );
}
