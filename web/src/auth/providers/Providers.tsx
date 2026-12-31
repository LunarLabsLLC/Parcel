import { Button, visibleName } from "@parcel/ui/core";
import { api, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { loginDestination } from "../destination";
import { PasskeyButton } from "../steps/PasskeyButton";
import { supportsPasskeys } from "../steps/passkey";
import { rememberSignIn } from "../steps/account";
import { useSigningIn } from "../steps/Sessions";
import s from "../Stage.module.css";

export function ProviderEmail({ email, suffix }: { email: string; suffix?: string }) {
  const address = visibleName(email);
  const domain = address.lastIndexOf("@") + 1;
  return (
    <bdi dir="ltr" className={s.email}>
      {address.slice(0, domain)}
      <wbr />
      {address.slice(domain)}
      {suffix}
    </bdi>
  );
}

export function Providers({
  providers,
  invitation,
  returnTo,
  divider = !returnTo,
  passkey,
  endOthers,
  expired,
  onError,
}: {
  providers: Schema["SignInProvider"][];
  invitation?: string;
  returnTo?: string;
  divider?: boolean;
  onError?: (error: Error) => void;
  passkey?: (me: Schema["Me"]) => void | Promise<void>;
  endOthers?: boolean;
  expired?: boolean;
}) {
  const online = useOnline();
  const busy = useSigningIn();
  const { search } = usePage();
  const start = useSingleMutation({
    mutationKey: ["login"],
    onError: (error) => onError?.(error),
    mutationFn: async (provider_id: string) => {
      const { data } = await api.POST("/auth/providers/{provider_id}/start", {
        params: { path: { provider_id } },
        body: { invitation_token: invitation, end_other_sessions: endOthers },
      });
      const next = returnTo ?? search.get("next");
      rememberSignIn(loginDestination(next, location.origin) ?? "", endOthers, expired);
      location.assign(data!.authorization_url);
    },
  });
  const allow = passkey && supportsPasskeys();
  if (!providers.length && !allow) return null;
  const leaving = start.isPending || start.isSuccess;
  return (
    <>
      {divider && <div className={s.or}>or</div>}
      <div className={s.providers}>
        {allow && (
          <PasskeyButton onError={onError} finish={passkey} disabled={leaving} endOthers={endOthers} />
        )}
        {providers.map(({ id, name }) => (
          <Button
            key={id}
            size="lg"
            pending={leaving && start.variables === id}
            isDisabled={!online || (busy && !start.isPending) || (leaving && start.variables !== id)}
            onPress={() => start.mutate(id)}
          >
            Continue with {name}
          </Button>
        ))}
      </div>
      <Failure error={start.error} />
    </>
  );
}
