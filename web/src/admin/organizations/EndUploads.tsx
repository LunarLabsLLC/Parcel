import { useQuery } from "@tanstack/react-query";
import { Button, bytes } from "@parcel/ui";
import { api, refresh, useOnline, useSingleMutation } from "../../api/client";
import { Failure, Result } from "../../api/Feedback";
import { toast } from "../../organization/Actions";
import { amount } from "../../organization/data";
import type { Instance } from "../../quotas/limits";
import { ScopedPanel } from "../Scope";

export default function EndUploads({ row, close }: { row: Instance; close: () => void }) {
  const online = useOnline();
  const params = { path: { organization_id: row.id } };
  const query = useQuery({
    queryKey: ["/admin/organizations/" + row.id + "/running-uploads"],
    gcTime: 0,
    queryFn: async ({ signal }) =>
      (await api.GET("/admin/organizations/{organization_id}/running-uploads", { params, signal })).data!,
  });
  const job = useSingleMutation({
    mutationFn: () => api.POST("/admin/organizations/{organization_id}/running-uploads/end", { params }),
    onSuccess: ({ data }) => {
      const { uploads, held_bytes } = data!;
      close();
      void refresh("/admin/organizations", "/me", "/orgs/");
      toast(
        uploads
          ? "Ended " +
              amount(uploads, "upload") +
              " of " +
              row.name +
              (uploads === 1 ? ". Its " : ". Their ") +
              bytes(held_bytes) +
              " is free within a minute."
          : "No upload of " + row.name + " was running any more.",
      );
    },
  });
  return (
    <ScopedPanel
      title={"End the running uploads of “" + row.name + "”?"}
      close={close}
      locked={job.isPending}
    >
      <Result query={query} inline>
        {({ uploads, held_bytes, held_objects }) =>
          uploads ? (
            <>
              <p>
                {amount(uploads, "upload")} {uploads === 1 ? "holds" : "hold"} {bytes(held_bytes)} and{" "}
                {amount(held_objects, "object")} of what {row.name} is allowed.{" "}
                {uploads === 1 ? "It stops" : "They stop"} within a minute, and that room is free then.
                Whoever sent {uploads === 1 ? "it" : "them"} gets an error and can send again. Nothing that is
                stored is deleted, and unfinished multipart uploads keep their parts.
              </p>
              <Failure error={job.error} />
              {!online && <small>Connection lost.</small>}
              <div className="actions">
                <Button isDisabled={job.isPending} onPress={close}>
                  Cancel
                </Button>
                <Button
                  variant="primary"
                  isDisabled={!online}
                  pending={job.isPending}
                  onPress={() => job.mutate()}
                >
                  End uploads
                </Button>
              </div>
            </>
          ) : (
            <>
              <p>No running upload holds room in {row.name}.</p>
              <div className="actions">
                <Button onPress={close}>Close</Button>
              </div>
            </>
          )
        }
      </Result>
    </ScopedPanel>
  );
}
