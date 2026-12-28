import { useState } from "react";
import { Link } from "@tanstack/react-router";
import { Button, Notice, Panel, Status } from "@parcel/ui";
import {
  ApiError,
  api,
  refresh,
  useConfig,
  useOnline,
  useSingleMutation,
  type Membership,
  type Schema,
} from "../api/client";
import { Failure } from "../api/Feedback";
import { orgPath, usePage } from "../shell/location";
import s from "../shell/Shell.module.css";

export default function Blocked({ member, me }: { member: Membership; me: Schema["Me"] }) {
  const { go } = usePage();
  const { name, id } = member.organization;
  const [open, set] = useState(false);
  const online = useOnline();
  const providers = useConfig().data?.oidc_providers ?? [];
  const leave = useSingleMutation({
    mutationFn: async () => {
      await api.DELETE("/orgs/{org}/members/{user_id}", {
        params: { path: { org: id, user_id: me.user.id } },
      });
      const personal = me.organizations.find((m) => m.organization.kind === "personal")?.organization;
      window.dispatchEvent(new CustomEvent("parcel-toast", { detail: "You left " + name + "." }));
      await go(personal ? "/?org=" + orgPath(personal) : "/orgs", true);
      await refresh("/me");
    },
  });
  const owner = leave.error instanceof ApiError && leave.error.problem.code === "last_owner";
  const close = () => {
    leave.reset();
    set(false);
  };
  return (
    <div className={s.suspended + " content"}>
      <Status tone="caution">Set-up needed</Status>
      <h2>{name} requires two-step sign-in</h2>
      <p>
        Set up a passkey or an authenticator app to open this organization. Your other organizations are not
        affected.
      </p>
      {providers.length > 0 && (
        <p>
          A second step at {providers.length === 1 ? providers[0].name : "your provider"} does not count here.
        </p>
      )}
      <div className="row wrap">
        <Button
          variant="primary"
          onPress={() =>
            go("/account/security?return=" + encodeURIComponent(location.pathname + location.search))
          }
        >
          Set up two-step sign-in
        </Button>
        <Link to="/orgs">Switch organization</Link>
        <Button
          variant="link"
          style={{ color: "var(--pc-text-secondary)" }}
          isDisabled={!online}
          onPress={() => set(true)}
        >
          Leave organization
        </Button>
      </div>
      {open && (
        <Panel title={"Leave “" + name + "”?"} locked={leave.isPending} close={close}>
          <p>
            You lose your access to {name} and its projects. API keys that you created there stop working. To
            come back, an owner must invite you again.
          </p>
          {owner ? <Notice>{leave.error?.message}</Notice> : <Failure error={leave.error} />}
          <div className="actions">
            <Button isDisabled={leave.isPending} onPress={close}>
              Cancel
            </Button>
            {!owner && (
              <Button
                variant="confirm"
                pending={leave.isPending}
                isDisabled={!online}
                onPress={() => leave.mutate()}
              >
                Leave organization
              </Button>
            )}
          </div>
        </Panel>
      )}
    </div>
  );
}
