import { Button, visibleName } from "@parcel/ui/core";
import { api, useOnline, useSingleMutation, type Schema } from "../../api/client";
import { Failure } from "../../api/Feedback";
import { usePage } from "../../shell/location";
import { loginDestination } from "../destination";
import s from "../Stage.module.css";

export function ProviderEmail({ email }: { email: string }) {
  const address = visibleName(email);
  const domain = address.lastIndexOf("@") + 1;
  return (
    <bdi dir="ltr">
      {address.slice(0, domain)}
      <wbr />
      {address.slice(domain)}
    </bdi>
  );
}

export function Providers({
  providers,
  invitation,
  returnTo,
  divider = !returnTo,
}: {
  providers: Schema["SignInProvider"][];
  invitation?: string;
  returnTo?: string;
  divider?: boolean;
}) {
  const online = useOnline();
  const { search } = usePage();
  const start = useSingleMutation({
    mutationFn: async (provider_id: string) => {
      const { data } = await api.POST("/auth/providers/{provider_id}/start", {
        params: { path: { provider_id } },
        body: { invitation_token: invitation },
      });
      const next = returnTo ?? search.get("next");
      sessionStorage.setItem("parcel.sign-in", loginDestination(next, location.origin) ?? "");
      location.assign(data!.authorization_url);
    },
  });
  if (!providers.length) return null;
  const leaving = start.isPending || start.isSuccess;
  return (
    <>
      {divider && <div className={s.or}>or</div>}
      <div className={s.providers}>
        {providers.map(({ id, name }) => (
          <Button
            key={id}
            size="lg"
            pending={leaving && start.variables === id}
            isDisabled={!online || (leaving && start.variables !== id)}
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
