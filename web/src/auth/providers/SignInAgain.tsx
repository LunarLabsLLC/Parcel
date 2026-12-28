import { Notice } from "@parcel/ui";
import { Result } from "../../api/Feedback";
import { Providers } from "./Providers";
import { useProviders } from "./attempt";

export function SignInAgain() {
  const list = useProviders();
  return (
    <Result inline query={list}>
      {({ data }) => {
        const connected = data.filter((provider) => provider.connection);
        return connected.length ? (
          <Providers providers={connected} resume />
        ) : (
          <Notice>No connected provider is available. Contact the operator of {location.host}.</Notice>
        );
      }}
    </Result>
  );
}
