import { api, ApiError, useSingleMutation, type Schema } from "../../api/client";

export function useLookup(found: (account: Schema["Account"]) => void) {
  const find = useSingleMutation({
    mutationFn: async (email: string): Promise<Schema["Account"] | null> =>
      (await api.GET("/admin/accounts", { params: { query: { email } } })).data!.data[0] ?? null,
    onSuccess: (value) => {
      if (value) found(value);
    },
  });
  const error =
    find.data === null
      ? "No account has the address " + find.variables + "."
      : find.error && !(find.error instanceof ApiError && find.error.problem.status === 403)
        ? "The search did not finish. Try again."
        : undefined;
  return { find, error };
}
