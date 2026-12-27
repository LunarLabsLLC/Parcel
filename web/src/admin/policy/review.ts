import { api, ApiError, type Schema, type submission } from "../../api/client";
import { review, type DryRun, type Patch, type Policy } from "./model";

export const path = "/admin/moderation/policy";
export type Snapshot = {
  current: Policy;
  withdraw: boolean;
  effect?: DryRun;
  checked?: number;
  failed?: Error;
  warning?: string;
  announcement?: string;
};
export type Command = "reload" | "review" | "withdraw" | "check" | "save" | "unchecked" | Patch;

export function policyChanged(current: Policy) {
  return (
    "The policy was changed at " +
    new Date(current.updated_at).toISOString().slice(11, 16) +
    " UTC, after you opened this page."
  );
}

const parts = ["public_buckets", "signed_links", "attestation", "previews"] as const;
export function sharingChanges(effect: DryRun) {
  const b = effect.public_buckets;
  return !!(b.files_opening || b.files_closing || parts.some((k) => effect[k].before !== effect[k].after));
}

export async function runReview(
  submit: ReturnType<typeof submission<Schema["UpdateModerationPolicyRequest"]>>,
  before: Policy,
  draft: Policy,
  command: Command,
  previous?: Snapshot,
): Promise<Snapshot | Policy> {
  const writePolicy = (current: Policy, patch: Patch) =>
    api.PATCH(path, submit({ ...patch, expected_updated_at: current.updated_at }));
  if (typeof command === "object") return (await writePolicy(before, command)).data!;
  const withdraw = previous?.withdraw ?? command === "withdraw";
  let current = command === "reload" ? (await api.GET(path)).data! : (previous?.current ?? before);
  const saving = command === "save" || command === "unchecked";
  for (let attempt = 0; ; attempt++) {
    const patch = withdraw ? { hash_scan_attestation: null } : review(before, draft, current).patch;
    const snapshot: Snapshot = { current, withdraw };
    if (current.updated_at !== before.updated_at)
      snapshot.warning =
        (saving ? "Not saved. " : "") + policyChanged(current) + " This review uses the policy as it is now.";
    if (withdraw ? !current.hash_scan_attestation : !Object.keys(patch).length) return snapshot;
    try {
      if (command !== "unchecked" || attempt) {
        let effect: DryRun;
        try {
          effect = (
            await api.POST("/admin/moderation/policy/dry-run", {
              body: { ...patch, expected_updated_at: current.updated_at },
            })
          ).data!;
        } catch (error) {
          if (error instanceof ApiError && error.problem.status < 500) throw error;
          return {
            ...snapshot,
            ...(!attempt && command !== "reload" && previous),
            failed: error as Error,
            warning: saving ? "Not saved. Parcel could not check this change again." : snapshot.warning,
          };
        }
        if (effect.policy.updated_at !== current.updated_at) {
          if (attempt) throw new Error("The policy changed again. Reload policy.");
          current = (await api.GET(path)).data!;
          continue;
        }
        snapshot.effect = effect;
        snapshot.checked = Date.now();
        const last = previous?.effect;
        const changed =
          !last ||
          parts.some((k) => last[k].before !== effect[k].before || last[k].after !== effect[k].after);
        if (command === "check")
          snapshot.announcement =
            "Checked again. " +
            (changed
              ? "Sharing changed."
              : JSON.stringify(last.public_buckets) === JSON.stringify(effect.public_buckets)
                ? "No change."
                : "The numbers changed.");
        if (!saving || attempt) return snapshot;
        if (changed)
          return {
            ...snapshot,
            warning: "Not saved. Sharing changed while this review was open. Read it again, then save.",
          };
      }
      return (await writePolicy(current, patch)).data!;
    } catch (error) {
      if (attempt || !(error instanceof ApiError) || error.problem.code !== "policy_changed") throw error;
      current = error.problem.current_policy ?? (await api.GET(path)).data!;
    }
  }
}
