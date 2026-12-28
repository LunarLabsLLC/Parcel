import { lazy, Suspense, useLayoutEffect, useState } from "react";
import { useMutation, useQuery, type UseQueryResult } from "@tanstack/react-query";
import { Button, Loading, Notice } from "@parcel/ui/core";
import { ApiError, api, client, useConfig, useOnline, type Schema } from "../api/client";
import { Failure, Result } from "../api/Feedback";
import { orgPath, usePage } from "../shell/location";
import { Providers } from "./providers/Providers";
import { twoStepSignIn } from "./steps/Terms";
import { signedIn } from "./steps/account";
import { LoginForm, Stage } from "./Stage";

const Challenge = lazy(() => import("./steps/Second").then((m) => ({ default: m.Challenge })));
export function Invite({ session }: { session: UseQueryResult<Schema["Me"] | null> }) {
  const [second, setSecond] = useState(false);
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
    mutationFn: async (destination: string) => {
      const { data } = await api.POST("/auth/invitations/accept", { body: { token } });
      await client.invalidateQueries({ queryKey: ["/me"] });
      if (data) await go(destination || "/?org=" + orgPath(data), true);
    },
  });
  async function resume(me: Schema["Me"]) {
    const next = await signedIn(me, "");
    if (preview.data?.account_exists) {
      setSecond(false);
      join.mutate(next);
    } else await go(next || "/orgs", true);
  }
  if (second)
    return (
      <Suspense fallback={<Loading />}>
        <Challenge finish={resume} cancel={() => setSecond(false)} />
      </Suspense>
    );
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
              {invite.requires_two_step && (
                <Notice tone="info">
                  {invite.organization_name} requires {twoStepSignIn}. You will set it up after you join.
                </Notice>
              )}
              <Result query={config}>
                {(cfg) =>
                  session.data?.user.email === invite.email ? (
                    <Button
                      variant="stage"
                      size="lg"
                      isDisabled={!online}
                      pending={join.isPending}
                      onPress={() => join.mutate("")}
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
                        nextStep={() => setSecond(true)}
                        resume={resume}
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
