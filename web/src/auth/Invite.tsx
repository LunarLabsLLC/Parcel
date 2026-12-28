import { useLayoutEffect, useState } from "react";
import { useMutation, useQuery, type UseQueryResult } from "@tanstack/react-query";
import { Button, Notice } from "@parcel/ui/core";
import { ApiError, api, client, useConfig, useOnline, type Schema } from "../api/client";
import { Failure, Result } from "../api/Feedback";
import { orgPath, usePage } from "../shell/location";
import { Providers } from "./providers/Providers";
import { LoginForm, Stage } from "./Stage";

export function Invite({ session }: { session: UseQueryResult<Schema["Me"] | null> }) {
  const [token] = useState(() => location.hash.slice(1));
  useLayoutEffect(() => {
    history.replaceState(history.state, "", location.pathname);
  }, []);
  const config = useConfig();
  const online = useOnline();
  const { go } = usePage();
  const preview = useQuery({
    queryKey: ["invitation"],
    enabled: !!token,
    gcTime: 0,
    queryFn: async ({ signal }) =>
      (await api.POST("/auth/invitations/preview", { body: { token }, signal })).data!,
  });
  const join = useMutation({
    mutationFn: async () => {
      const { data } = await api.POST("/auth/invitations/accept", { body: { token } });
      await client.invalidateQueries({ queryKey: ["/me"] });
      if (data) await go("/?org=" + orgPath(data), true);
    },
  });
  const invalid =
    !token || (preview.error instanceof ApiError && preview.error.problem.code === "invitation_invalid");
  return (
    <Stage
      title={preview.data ? "Join " + preview.data.organization_name : "Organization invitation"}
      sub={<code>{location.host}</code>}
    >
      {invalid ? (
        <Notice>
          This invitation is missing, expired or already used. Ask the organization owner for a new link.
        </Notice>
      ) : (
        <Result query={preview}>
          {(invite) => (
            <>
              <p>
                {invite.email} has been invited as {invite.role_name}.
              </p>
              <Result query={config}>
                {(cfg) =>
                  session.data?.user.email === invite.email ? (
                    <Button
                      variant="stage"
                      size="lg"
                      isDisabled={!online}
                      pending={join.isPending}
                      onPress={() => join.mutate()}
                    >
                      Accept invitation
                    </Button>
                  ) : (
                    <>
                      <LoginForm
                        email={invite.email}
                        invitation={token}
                        registration={!invite.account_exists}
                        minimum={cfg.password_min_length}
                        resume={async (me) => {
                          client.clear();
                          client.setQueryData(["/me"], me);
                          if (invite.account_exists) join.mutate();
                          else await go("/orgs", true);
                        }}
                      />
                      <Providers providers={cfg.oidc_providers} invitation={token} />
                    </>
                  )
                }
              </Result>
              <Failure error={join.error} />
            </>
          )}
        </Result>
      )}
      <Button variant="quiet" onPress={() => go("/", true)}>
        Back to Parcel
      </Button>
    </Stage>
  );
}
