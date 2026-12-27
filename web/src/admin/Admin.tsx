import { lazy, Suspense, useLayoutEffect, useRef, useState } from "react";
import { Link, Navigate } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Button, Icon, Loading, Tile, useMedia } from "@parcel/ui";
import { api, client, useGet, useOnline, type Schema } from "../api/client";
import { AdminDenied, Offline, Result } from "../api/Feedback";
import { LoginForm } from "../auth/Stage";
import { instanceAppearance } from "../account/preferences";
import { parseQuery } from "../shell/search";
import { usePage, useTitle } from "../shell/location";
import { moderation as root } from "./access";
import { ScopedPanel } from "./Scope";
import { AreaNotice } from "./policy/Exposure";
import s from "../shell/Shell.module.css";
import styles from "./Admin.module.css";

const Queue = lazy(() => import("./queue/Queue"));
const Case = lazy(() => import("./cases/Case"));
const Policy = lazy(() => import("./policy/Policy"));
const Scanners = lazy(() => import("./lists/Scanners"));
const Suspensions = lazy(() => import("./lists/Suspensions"));
const tabs = [
  ["Queue", ""],
  ["Suspensions", "/suspensions"],
  ["Scanners", "/scanners"],
  ["Policy", "/policy"],
];
function Count({ value }: { value?: number }) {
  return value === undefined ? null : <span className={styles.count}>{value.toLocaleString()}</span>;
}

export default function Admin({
  me,
  previous,
  changeIdentity,
}: {
  previous: string;
  me: Schema["Me"];
  changeIdentity: () => void;
}) {
  const { path, go } = usePage();
  const [access, setAccess] = useState<"reauthenticate" | "denied">();
  const denied = !me.user.instance_admin || access === "denied";
  const online = useOnline();
  const desktop = useMedia("(min-width:80rem)");
  const [collapsed, collapse] = useState(false);
  const rail = !desktop || collapsed;
  const id = path.startsWith(root + "/cases/") ? path.split("/")[4] : undefined;
  const lastCase = useRef<string | undefined>(undefined);
  useLayoutEffect(() => {
    if (path !== root) lastCase.current = id;
  }, [path, id]);
  const tab = tabs.find(([, suffix]) => root + suffix === path)?.[0];
  const title = id ? "Case " + id.slice(0, 8) : "Moderation";
  useTitle(denied ? "Permission required" : (tab ? tab + " · Moderation" : title) + " · Instance");
  const enabled = !denied && !access && online;
  const exit = () => go(previous, true);

  useLayoutEffect(() => {
    if (denied) return;
    instanceAppearance(true);
    const show = (e: Event) => setAccess((e as CustomEvent).detail);
    window.addEventListener("parcel-admin-access", show);
    return () => {
      window.removeEventListener("parcel-admin-access", show);
      instanceAppearance(false);
      client.removeQueries({ predicate: (q) => String(q.queryKey[0]).startsWith("/admin/") });
    };
  }, [denied]);
  const summary = useQuery({
    queryKey: [root + "/summary"],
    queryFn: async ({ signal }) => (await api.GET("/admin/moderation/summary", { signal })).data!,
    enabled,
    staleTime: 0,
    refetchOnWindowFocus: true,
    refetchInterval: 60000,
  });
  const policy = useGet(
    root + "/policy",
    (signal) => api.GET("/admin/moderation/policy", { signal }),
    enabled,
  );
  const scanners = useGet(
    root + "/scanners",
    (signal) => api.GET("/admin/moderation/scanners", { signal }),
    enabled && !id,
  );
  const counts = summary.error ? undefined : summary.data;
  if (denied)
    return (
      <main>
        <AdminDenied to={exit} />
      </main>
    );
  if (!id && !tab) return <Navigate to={root} replace />;
  return (
    <div className={styles.instance}>
      <a className="skip" href="#main">
        Skip to content
      </a>
      <div className={styles.bar}>
        <Icon name="shield-security" />
        <strong>Instance administration</strong>
        <span className="truncate grow">{location.host}</span>
        <Button size="sm" variant="link" onPress={exit}>
          Exit admin
        </Button>
      </div>
      <div className={s.shell + " grow"}>
        <div className="wide">
          <nav aria-label="Instance navigation" className={s.nav} data-rail={rail || undefined}>
            <div className="row">
              {(!desktop || !rail) && <Tile icon="shield-security" />}
              {!rail && <b className="grow truncate">{location.host}</b>}
              {desktop && (
                <Button
                  variant="quiet"
                  icon="sidebar-left"
                  tip={rail ? "Expand sidebar" : "Collapse sidebar"}
                  onPress={() => collapse(!collapsed)}
                />
              )}
            </div>
            <div className={s.links}>
              <Link to={root} aria-label="Moderation" data-current>
                <Icon name="flag" variant="bold" size="md" />
                {!rail && (
                  <>
                    <span className="grow">Moderation</span>
                    <Count value={counts?.open_cases} />
                  </>
                )}
              </Link>
            </div>
          </nav>
        </div>
        <main className={s.main} id="main" tabIndex={-1}>
          <div className={s.head}>
            <div className={s.breadcrumb + " " + styles.crumb}>
              <span className={id ? "wide" : ""}>Instance</span>
              <span className={id ? "wide" : ""}>/</span>
              {id && (
                <>
                  <Link to={root} search={parseQuery(location.search)}>
                    Moderation
                  </Link>
                  <span>/</span>
                </>
              )}
              <h1 className="truncate">
                {id ? (
                  <>
                    Case <code className="mono">{id.slice(0, 8)}</code>
                  </>
                ) : (
                  title
                )}
              </h1>
            </div>
            <div id="head-actions" className="row" />
          </div>
          {!id && (
            <nav aria-label="Moderation pages" className={styles.tabs}>
              {tabs.map(([name, suffix]) => (
                <Link
                  key={name}
                  to={root + suffix}
                  activeOptions={{ exact: true }}
                  aria-current={tab === name ? "page" : undefined}
                >
                  {name}
                  <Count
                    value={
                      name === "Queue"
                        ? counts?.open_cases
                        : name === "Suspensions"
                          ? counts?.suspended_organizations
                          : undefined
                    }
                  />
                </Link>
              ))}
            </nav>
          )}
          <Offline />
          <div className="scroll stack" key={path}>
            {!id && policy.data && scanners.data && (
              <AreaNotice policy={policy.data} scanners={scanners.data.data} summary={counts} />
            )}
            <Suspense fallback={<Loading />}>
              {id ? (
                <Case id={id} policy={policy.data} />
              ) : tab === "Queue" ? (
                <Queue summary={counts} lastCase={lastCase} />
              ) : tab === "Suspensions" ? (
                <Suspensions />
              ) : tab === "Scanners" ? (
                <Scanners summary={counts} query={scanners} />
              ) : (
                <Result query={policy} layout="form">
                  {(data) => <Policy saved={data} summary={counts} scanners={scanners.data?.data} />}
                </Result>
              )}
            </Suspense>
          </div>
        </main>
      </div>
      {access === "reauthenticate" && (
        <ScopedPanel compact locked title="Sign in again" close={exit} descriptionId="recent-sign-in">
          <p id="recent-sign-in">Instance administration needs a sign-in from the last hour.</p>
          <Offline />
          <LoginForm
            email={me.user.email}
            exitAdmin={exit}
            resume={(user) => {
              if (user.user.id !== me.user.id) return changeIdentity();
              client.setQueryData(["/me"], user);
              setAccess(undefined);
              void client.invalidateQueries({
                predicate: (q) => String(q.queryKey[0]).startsWith("/admin/") && q.state.status === "error",
              });
            }}
          />
        </ScopedPanel>
      )}
    </div>
  );
}
