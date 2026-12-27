import { api, collection, projects, useCollection } from "../../api/client";
import { shares } from "../model";
import type { Destination } from "../../transfers/upload";
import type { Workspace } from "../../shell/location";
export function shareScope(w: Workspace): Destination["shareScope"] {
  return w.can("shares.read.all") ? "all" : w.can("shares.read.own") ? "own" : undefined;
}
export default function Count({
  path,
  scope,
  object,
  replace = false,
}: {
  path: { org: string; project: string; bucket: string };
  scope: Destination["shareScope"];
  object: string;
  replace?: boolean;
}) {
  const query = useCollection(
    collection(
      projects(path.org) + "/" + path.project + "/shares/count/" + scope + "/" + path.bucket + "/" + object,
      (page, signal) =>
        api.GET(shares, {
          params: { path, query: { ...page, status: "active", bucket_id: path.bucket, key: object } },
          signal,
        }),
    ),
    !!scope,
  );
  const n = query.data?.length;
  if (!scope || !n || query.error) return null;
  return (
    <p>
      {n} {scope === "own" ? "of your share links" : n === 1 ? "share link" : "share links"}{" "}
      {n === 1 ? "opens" : "open"} this object and will {replace ? "open the new file" : "stop working"}.
    </p>
  );
}
