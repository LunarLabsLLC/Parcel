import { Link } from "@tanstack/react-router";
import { Notice } from "@parcel/ui";
import type { Bucket } from "../api/client";
import { orgRoot } from "../organization/data";
import type { Workspace } from "../shell/location";
import { noun, reached } from "./limits";
import { canRead, canChange, useProjectUsage } from "./queries";

export function useReached(w: Workspace, bucket?: Bucket) {
  const project = useProjectUsage(w.org, w.project.id, w.can("bucket:read"));
  const org = w.member.organization;
  const place = [org, project.data, bucket].find((u) => reached(u));
  if (!place) return;
  const reason = "The " + noun(reached(place)!) + " quota of " + place.name + " is reached.";
  const link =
    place === bucket
      ? canChange(w.member) &&
        w.can("bucket:update") && (
          <Link to={w.root + "/storage"} search={{ edit: bucket.id }}>
            Change quotas
          </Link>
        )
      : canRead(w.member) && <Link to={orgRoot(w.member) + "/usage"}>Usage and quotas</Link>;
  return {
    reason,
    notice: (
      <Notice>
        {reason} Uploads are refused. Downloads, links and deleting still work. Delete objects or abort
        unfinished uploads to make room. {link || "Ask an owner or an admin of " + org.name + "."}
      </Notice>
    ),
  };
}
