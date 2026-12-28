import { lazy } from "react";
import { Link } from "@tanstack/react-router";
import { Denied, Result } from "../../api/Feedback";
import { api, collection, keys as keyList, useCollection } from "../../api/client";
import { projectPath, usePage, type Workspace } from "../../shell/location";
import nav from "../../admin/Admin.module.css";
import { GrantTable } from "./Grants";
const Keys = lazy(() => import("../../access/Access").then((m) => ({ default: m.Access })));
export default function Project({ w }: { w: Workspace }) {
  const { path } = usePage();
  const base = w.root + "/access";
  const read = w.can("member:read") || w.can("project:grant");
  const keys = w.can("api_key:read");
  const people = path === base + "/people" || (!keys && path === base);
  const credentials = useCollection(keyList(w.org), keys && read && !path.endsWith("/create"));
  const count = credentials.data?.filter((k) => !k.project_id || k.project_id === w.project.id).length;
  const list = useCollection(
    collection(w.base + "/access", (query, signal) =>
      api.GET("/orgs/{org}/projects/{project}/access", { params: { path: projectPath(w), query }, signal }),
    ),
    read && !path.endsWith("/create"),
  );
  return (
    <>
      {read && keys && !path.endsWith("/create") && (
        <nav aria-label="Access" className={nav.tabs}>
          <Link to={base} activeOptions={{ exact: true, includeSearch: false }}>
            Keys {count}
          </Link>
          <Link to={base + "/people"}>Who has access {list.data?.length}</Link>
        </nav>
      )}
      {people ? (
        read ? (
          <Result query={list} layout="table">
            {(rows) => <GrantTable scope={w} project={w.project} rows={rows} />}
          </Result>
        ) : (
          <Denied permission="member:read" />
        )
      ) : (
        <Keys w={w} />
      )}
    </>
  );
}
