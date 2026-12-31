import { lazy, Suspense, useEffect, useState } from "react";
import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import { Button, Loading, Notice } from "@parcel/ui/core";
import { ApiError, api, client, useConfig, useOnline, useSingleMutation, type Schema } from "../api/client";
import { Failure, Result } from "../api/Feedback";
import { orgPath, usePage } from "../shell/location";
import { wrongInvitationEmail, deadInvitation } from "./providers/attempt";
import { ProviderEmail, Providers } from "./providers/Providers";
import { twoStepSignIn } from "./steps/Terms";
import { signedIn } from "./steps/account";
import { LoginForm, Stage } from "./Stage";
import { useOneTimeLink } from "./link";

const Challenge = lazy(() => import("./steps/Second").then((m) => ({ default: m.Challenge })));
type Props = { session: UseQueryResult<Schema["Me"] | null> };
export function Invite({ session }: Props) {
  const { attempt, token } = useOneTimeLink("/invite");
  return <Accept key={attempt} session={session} attempt={attempt} token={token} />;
}
function Accept({ session, attempt, token }: Props & { attempt: number; token: string }) {
  const [slow, show] = useState(false);
  const [refusal, refuse] = useState<string>();
  const [second, setSecond] = useState(false);
  const config = useConfig();
  const online = useOnline();
  const { go } = usePage();
  const preview = useQuery({
    queryKey: ["invitation", attempt],
    enabled: !!token,
    gcTime: 0,
    queryFn: async ({ signal }) =>
      (await api.POST("/auth/invitations/preview", { body: { token }, signal })).data!,
  });
  const checking = !!token && !preview.data && preview.isFetching;
  useEffect(() => {
    if (!checking) {
      show(false);
      return;
    }
    const timer = setTimeout(() => show(true), 400);
    return () => clearTimeout(timer);
  }, [checking]);
  const join = useSingleMutation({
    onError: handle,
    mutationFn: async (destination: string) => {
      const { data } = await api.POST("/auth/invitations/accept", { body: { token } });
      await client.invalidateQueries({ queryKey: ["/me"] });
      if (data) await go(destination || "/?org=" + orgPath(data), true);
    },
  });
  function handle(error: Error) {
    if (!(error instanceof ApiError)) return;
    const code = error.problem.code;
    if (code === "invitation_invalid" || code === "invitation_for_another_email" || code === "already_member")
      refuse(code);
    if (code === "already_member") void session.refetch();
  }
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
  const invite = preview.data;
  const issue = preview.error instanceof ApiError ? preview.error.problem : undefined;
  const invalid = !token || issue?.code === "invitation_invalid" || refusal === "invitation_invalid";
  const instance = invite?.organization_name === null;
  const already = refusal === "already_member";
  const title = invalid
    ? "This invitation does not work"
    : instance
      ? "Create your account"
      : invite
        ? already
          ? "You are a member of " + invite.organization_name + " already"
          : "Join " + invite.organization_name
        : checking
          ? slow
            ? "Checking your invitation"
            : ""
          : "Cannot reach the server";
  const account = session.data?.user.email;
  const matches = session.data?.organizations.filter(
    (m) => m.organization.name === invite?.organization_name,
  );
  return (
    <Stage
      recovery
      title={title}
      sub={<code>{location.host}</code>}
      footer={
        !checking && (
          <Button variant="quiet" onPress={() => go("/", true)}>
            Back to Parcel
          </Button>
        )
      }
    >
      {invalid ? (
        <>
          <p>{deadInvitation}</p>
          <p style={{ textWrap: "balance" }}>If you copied the link by hand, check that it is complete.</p>
        </>
      ) : checking ? null : !invite ? (
        <>
          {issue?.status === 429 && <Notice>{preview.error?.message}</Notice>}
          <Button size="lg" variant="stage" isDisabled={!online} onPress={() => void preview.refetch()}>
            Try again
          </Button>
        </>
      ) : already ? (
        <Button
          size="lg"
          variant="stage"
          isDisabled={!online}
          pending={session.isFetching}
          onPress={() =>
            go(matches?.length === 1 ? "/?org=" + orgPath(matches[0].organization) : "/orgs", true)
          }
        >
          Open {invite.organization_name}
        </Button>
      ) : refusal === "invitation_for_another_email" ? (
        <Notice>{wrongInvitationEmail}</Notice>
      ) : (
        <>
          <p>
            <ProviderEmail email={invite.email} /> has been invited{" "}
            {instance ? "to " + location.host : "as " + invite.role_name}.
          </p>
          {invite.requires_two_step && (
            <Notice tone="info">
              {invite.organization_name} requires {twoStepSignIn}. You will set it up after you join.
            </Notice>
          )}
          {account === invite.email ? (
            <Button
              variant="stage"
              size="lg"
              isDisabled={!online}
              pending={join.isPending}
              onPress={() => join.mutate("")}
            >
              Accept invitation
            </Button>
          ) : session.isPending ? (
            <Loading />
          ) : session.error && !session.data ? (
            <Failure error={session.error} retry={session.refetch} />
          ) : (
            <Result inline query={config}>
              {(cfg) => (
                <>
                  {account && (
                    <p>
                      This browser is signed in as <ProviderEmail email={account} />. Continuing below ends
                      that session in this browser.
                    </p>
                  )}
                  <LoginForm
                    email={invite.email}
                    invitation={token}
                    submitLabel={
                      instance
                        ? undefined
                        : invite.account_exists
                          ? "Sign in and join"
                          : "Create account and join"
                    }
                    registration={!invite.account_exists}
                    minimum={cfg.password_min_length}
                    nextStep={() => setSecond(true)}
                    onError={handle}
                    resume={resume}
                  />
                  <Providers providers={cfg.oidc_providers} invitation={token} onError={handle} />
                </>
              )}
            </Result>
          )}
          <Failure error={join.error} />
        </>
      )}
    </Stage>
  );
}
