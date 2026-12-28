import { api } from "../../api/client";

export function supportsPasskeys(create = false) {
  return !!(
    window.isSecureContext &&
    window.PublicKeyCredential &&
    navigator.credentials &&
    typeof PublicKeyCredential.prototype.toJSON === "function" &&
    typeof (create
      ? PublicKeyCredential.parseCreationOptionsFromJSON
      : PublicKeyCredential.parseRequestOptionsFromJSON) === "function"
  );
}

export async function passkey(create: boolean, second = false, signal?: AbortSignal) {
  const { data } = await api.POST(
    create
      ? "/me/passkeys/challenge"
      : second
        ? "/auth/attempt/passkey/challenge"
        : "/auth/passkey/challenge",
    { signal },
  );
  const options = data!.options;
  const credential = create
    ? await navigator.credentials.create({
        signal,
        publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(
          options as unknown as PublicKeyCredentialCreationOptionsJSON,
        ),
      })
    : await navigator.credentials.get({
        signal,
        publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(
          options as unknown as PublicKeyCredentialRequestOptionsJSON,
        ),
      });
  if (!(credential instanceof PublicKeyCredential)) throw new Error("No passkey was used.");
  return { ...credential.toJSON() };
}

export async function signWithPasskey(second: boolean, signal?: AbortSignal) {
  const credential = await passkey(false, second, signal);
  return (await api.POST("/auth/attempt/passkey", { body: { credential }, signal })).data!;
}
