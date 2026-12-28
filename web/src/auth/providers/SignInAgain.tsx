import { Notice } from "@parcel/ui/core";
import { Result } from "../../api/Feedback";
import { Providers } from "./Providers";
import { useProviders } from "./attempt";

export function SignInAgain({
  returnTo = location.pathname + location.search,
  hasPassword = false,
}: {
  returnTo?: string;
  hasPassword?: boolean;
}) {
  const list = useProviders();
  return (
    <Result inline query={list}>
      {({ data }) => {
        const connected = data.filter((provider) => provider.enabled && provider.connection);
        return connected.length ? (
          <Providers providers={connected} returnTo={returnTo} divider={hasPassword} />
        ) : hasPassword ? null : (
          <Notice>No connected provider is available. Contact the operator of {location.host}.</Notice>
        );
      }}
    </Result>
  );
}
