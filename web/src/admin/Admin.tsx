import { lazy, Suspense, useLayoutEffect, useRef, useState } from "react";
import { Link, Navigate } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Actions, Button, Icon, Loading, Status, Tile, useMedia } from "@parcel/ui";
import { api, client, useGet, useOnline, type Schema } from "../api/client";
import { AdminDenied, Offline, Result } from "../api/Feedback";
import { instanceAppearance } from "../account/preferences";
import { parseQuery } from "../shell/search";
import { usePage, useTitle } from "../shell/location";
import { adminTitle, authentication, isPeople, moderation as root, retention } from "./access";
import { AreaNotice } from "./policy/Exposure";
import { createLog, useRetention } from "./audit/log";
import s from "../shell/Shell.module.css";
import styles from "./Admin.module.css";

const Recent = lazy(() => import("../auth/steps/Recent"));
const Organizations = lazy(() => import("./organizations/Organizations"));
const People = lazy(() => import("./people/People"));
const Audit = lazy(() => import("./audit/Audit"));
const Retention = lazy(() => import("./audit/Retention"));
const Authentication = lazy(() => import("./authentication/Authentication"));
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

export default function Admin({ me, previous }: { previous: string; me: Schema["Me"] }) {
  const { path, go, search } = usePage();
  const [{ access, minutes }, setAccess] = useState<{
    access?: "reauthenticate" | "denied";
    minutes?: number;
  }>({});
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
  const auth = path === authentication || path.startsWith(authentication + "/providers/");
  const provider = auth ? path.split("/")[4] : undefined;
  const people = isPeople(path);
  const settings = path === retention;
  const audit = path === "/admin/audit" || settings;
  const { data: limit } = useRetention(!denied && !access && online && !audit);
  const waiting = limit?.deletion_starts_at;
  const auditLabel = waiting ? "Audit log · Deletion waiting" : "Audit log";
  const [log] = useState(createLog);
  const organizations = path === "/admin/organizations";
  const moderation = !auth && !people && !organizations && !audit;
  const title = provider
    ? provider === "new"
      ? "Add provider"
      : "Edit provider"
    : id
      ? "Case " + id.slice(0, 8)
      : adminTitle(path);
  useTitle(denied ? "Permission required" : (tab ? tab + " · Moderation" : title) + " · Instance");
  const enabled = !denied && !access && online && moderation;
  const exit = () => go(previous, true);

  useLayoutEffect(() => {
    if (denied) return;
    instanceAppearance(true);
    const show = (e: Event) => setAccess((e as CustomEvent).detail);
    window.addEventListener("parcel-admin-access", show);
    window.addEventListener("parcel-session-restored", log.resume);
    return () => {
      window.removeEventListener("parcel-session-restored", log.resume);
      log.clear();
      window.removeEventListener("parcel-admin-access", show);
      instanceAppearance(false);
      client.removeQueries({ predicate: (q) => String(q.queryKey[0]).startsWith("/admin/") });
    };
  }, [denied, log]);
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
  if (moderation && !id && !tab) return <Navigate to={root} replace />;
  if (audit && search.size) return <Navigate to={path} search={{}} replace />;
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
              <Link
                to={root}
                aria-label="Moderation"
                data-current={moderation || undefined}
                title={rail ? "Moderation" : undefined}
              >
                <Icon name="flag" variant={moderation ? "bold" : "linear"} size="md" />
                {!rail && (
                  <>
                    <span className="grow">Moderation</span>
                    <Count value={counts?.open_cases} />
                  </>
                )}
              </Link>
              {me.organization_limit && (
                <Link
                  to="/admin/organizations"
                  aria-label="Organizations"
                  data-current={organizations || undefined}
                  title={rail ? "Organizations" : undefined}
                >
                  <Icon name="buildings" variant={organizations ? "bold" : "linear"} size="md" />
                  {!rail && "Organizations"}
                </Link>
              )}
              <Link
                to="/admin/people"
                aria-label="People"
                data-current={people || undefined}
                title={rail ? "People" : undefined}
              >
                <Icon name="people" variant={people ? "bold" : "linear"} size="md" />
                {!rail && "People"}
              </Link>
              <Link
                to={authentication}
                aria-label="Authentication"
                data-current={auth || undefined}
                title={rail ? "Authentication" : undefined}
              >
                <Icon name="security-user" variant={auth ? "bold" : "linear"} size="md" />
                {!rail && "Authentication"}
              </Link>
              <Link
                to="/admin/audit"
                aria-label={auditLabel}
                data-current={audit || undefined}
                title={rail || waiting ? auditLabel : undefined}
                className={rail ? styles.auditRail : undefined}
              >
                <Icon name="activity" variant={audit ? "bold" : "linear"} size="md" />
                {!rail && <span className="grow">Audit log</span>}
                {waiting && (
                  <Status tone="caution">
                    <span className="sr">Deletion waiting</span>
                  </Status>
                )}
              </Link>
            </div>
          </nav>
        </div>
        <main className={s.main} id="main" tabIndex={-1}>
          <div className={s.head} data-audit={audit || undefined}>
            <div className="phone">
              <Actions
                label="Instance navigation"
                items={[
                  { label: "Moderation", icon: "flag", run: () => go(root) },
                  !!me.organization_limit && {
                    label: "Organizations",
                    icon: "buildings",
                    run: () => go("/admin/organizations"),
                  },
                  { label: "People", icon: "people", run: () => go("/admin/people") },
                  { label: "Authentication", icon: "security-user", run: () => go(authentication) },
                  { label: auditLabel, icon: "activity", run: () => go("/admin/audit") },
                ]}
              >
                <Button variant="quiet" icon="sidebar-left" tip="Instance navigation" />
              </Actions>
            </div>
            <div className={s.breadcrumb + " " + styles.crumb}>
              <span className="wide">Instance</span>
              <span className="wide">/</span>
              {settings && (
                <>
                  <Link to="/admin/audit">Audit log</Link>
                  <span>/</span>
                </>
              )}
              {provider && (
                <>
                  <Link to={authentication}>Authentication</Link>
                  <span>/</span>
                </>
              )}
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
                ) : settings ? (
                  "Retention"
                ) : (
                  title
                )}
              </h1>
            </div>
            <div id="head-actions" className="row" />
          </div>
          {moderation && !id && (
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
          <Offline hideTime={audit} />
          <div className="scroll stack" key={people ? "people" : path}>
            {moderation && !id && policy.data && scanners.data && (
              <AreaNotice policy={policy.data} scanners={scanners.data.data} summary={counts} />
            )}
            <Suspense fallback={<Loading />}>
              {settings ? (
                <Retention />
              ) : audit ? (
                <Audit own={me.user.id} log={log} />
              ) : organizations ? (
                <Organizations />
              ) : people ? (
                <People own={me.user.id} />
              ) : auth ? (
                <Authentication id={provider} />
              ) : id ? (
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
        <Suspense fallback={<Loading />}>
          <Recent
            admin
            minutes={minutes}
            user={me.user}
            exit={minutes === undefined || minutes >= 60 ? exit : () => setAccess({})}
            done={() => {
              setAccess({});
              log.resume();
              void client.invalidateQueries({
                predicate: (q) => String(q.queryKey[0]).startsWith("/admin/") && q.state.status === "error",
              });
            }}
          />
        </Suspense>
      )}
    </div>
  );
}
