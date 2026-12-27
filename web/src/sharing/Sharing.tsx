import { Link } from "@tanstack/react-router";
import { lazy } from "react";
import { useRules } from "./rules";
import { Notice } from "@parcel/ui";
import { usePage, type Workspace } from "../shell/location";
import { useSharing } from "../api/client";
import { ClosedNotice, Source } from "./Fields";
import nav from "../admin/Admin.module.css";
const Settings = lazy(() => import("./settings/Settings"));
const Links = lazy(() => import("./links/Links"));
const Tools = lazy(() => import("./tools/Tools"));
const Detail = lazy(() => import("./links/Detail"));
export default function Sharing({ w }: { w: Workspace }) {
  const { path } = usePage();
  const closed = useSharing()?.signed_links === false;
  const rules = useRules(w);
  const base = w.root + "/sharing";
  const tools = path === base + "/tools";
  const settings = path === base + "/settings";
  const canRead = w.can("shares.create") || w.can("shares.settings.manage");
  if (path.startsWith(base + "/links/")) return <Detail w={w} id={path.slice(base.length + 7)} key={path} />;
  if (!tools && !settings && path !== base) return <Notice>Page unavailable.</Notice>;
  return (
    <>
      <nav aria-label="Sharing" className={nav.tabs}>
        <Link to={base} activeOptions={{ exact: true, includeSearch: false }}>
          Links
        </Link>
        <Link to={base + "/tools"}>Upload tools</Link>
        {canRead && <Link to={base + "/settings"}>Settings</Link>}
      </nav>
      {closed && (
        <div className={nav.inset}>
          <ClosedNotice />
        </div>
      )}
      {!closed && rules.data?.off && (
        <div id="sharing-off" className={nav.inset}>
          <Notice tone="info">
            {" "}
            Share links are turned off in {w.project.name}. Uploads stay private, and the links that exist
            keep working. Set by <Source rules={rules.data} field="visibility" />.
          </Notice>
        </div>
      )}
      {settings ? (
        <Settings member={w.member} w={w} />
      ) : tools ? (
        <Tools w={w} closed={closed} />
      ) : (
        <Links w={w} closed={closed} />
      )}
    </>
  );
}
