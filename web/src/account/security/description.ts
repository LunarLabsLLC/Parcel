import type { Schema } from "../../api/client";

export function newestNotice(reset: string | null, wrong?: string) {
  if (!reset || !wrong) return reset ?? wrong;
  const difference = Date.parse(reset) - Date.parse(wrong);
  if (difference) return difference > 0 ? reset : wrong;
  const fraction = (time: string) => (time.match(/\.(\d+)/)?.[1] ?? "").padEnd(9, "0");
  return fraction(reset) > fraction(wrong) ? reset : wrong;
}

export function sessions(n: number) {
  return n
    ? n === 1
      ? " 1 other session was signed out."
      : " " + n + " other sessions were signed out."
    : "";
}

export function signInMethods(password: boolean, providers: string[], app: boolean, keys: boolean) {
  const first = [...(password ? ["your password"] : []), ...providers];
  const list = new Intl.ListFormat("en", { type: "disjunction" }).format(first);
  const usual = list ? list + (app ? " and a code" : " alone") : "";
  if (keys) return app && usual ? usual + ", or with a passkey alone" : "a passkey alone";
  return usual;
}

export function requiredBy(orgs: Schema["TwoStepSignIn"]["required_by"]) {
  if (!orgs.length) return "";
  return (
    new Intl.ListFormat("en").format(orgs.map((o) => o.name)) + (orgs.length === 1 ? " requires" : " require")
  );
}
