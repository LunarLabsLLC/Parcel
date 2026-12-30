import { useRef, useEffect, useState, lazy, Suspense } from "react";
import { flushSync } from "react-dom";
import { CatchBoundary, Navigate } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Loading } from "@parcel/ui/core";
import {
  client,
  ApiError,
  api,
  projectList,
  useCollection,
  projects,
  type Schema,
  type Membership,
} from "../api/client";
import { AdminDenied, Failure, Offline, Unavailable, Result, PageFailure } from "../api/Feedback";
import { Auth, Stage } from "../auth/Stage";
import { Continue } from "../auth/providers/attempt";
import { orgPath, usePage } from "./location";
const Recover = lazy(() => import("../auth/recovery/Recover"));
const Welcome = lazy(() => import("../auth/Welcome").then((m) => ({ default: m.Welcome })));
const Invite = lazy(() => import("../auth/Invite").then((m) => ({ default: m.Invite })));
const Transfers = lazy(() => import("../transfers/Transfers").then((m) => ({ default: m.Transfers })));
const Organizations = lazy(() => import("../auth/Session").then((m) => ({ default: m.Organizations })));
const Expired = lazy(() => import("../auth/Session").then((m) => ({ default: m.Expired })));

const Admin = lazy(() => import("../admin/Admin"));
const Shell = lazy(() => import("./Shell").then((m) => ({ default: m.Shell })));
function SigningIn() {
  return (
    <Stage title="Signing in" sub={<code>{location.host}</code>}>
      <Loading />
    </Stage>
  );
}

function Opening() {
  return document.documentElement.dataset.scope === "sign-in" ? <SigningIn /> : <Loading />;
}

export function App() {
  const { path, search, org, project } = usePage();
  const [connected, setConnected] = useState("");
  useEffect(() => {
    const toast = (e: Event) => setConnected((e as CustomEvent<string>).detail);
    window.addEventListener("parcel-toast", toast);
    return () => window.removeEventListener("parcel-toast", toast);
  }, []);
  useEffect(() => {
    if (!connected) return;
    const timer = setTimeout(() => setConnected(""), 4000);
    return () => clearTimeout(timer);
  }, [connected]);
  const lastWorkspace = useRef("/");
  const admin = path === "/admin" || path.startsWith("/admin/");
  useEffect(() => {
    if (!admin && !["/login", "/login/continue", "/register", "/invite", "/recover"].includes(path))
      lastWorkspace.current = path + (search.size ? "?" + search : "");
  }, [path, admin, search]);
  const [leaving, leave] = useState(false);
  function changeIdentity() {
    window.dispatchEvent(new Event("parcel-forget"));
    client.clear();
    flushSync(() => leave(true));
    location.replace("/");
  }
  const [expired, setExpired] = useState(false);
  useEffect(() => {
    const show = () => setExpired(true);
    window.addEventListener("parcel-expired", show);
    return () => window.removeEventListener("parcel-expired", show);
  }, []);
  const auth = path === "/login" || path === "/login/continue" || path === "/register" || path === "/recover";
  const [recovered, setRecovered] = useState(false);
  useEffect(() => {
    if (path !== "/login") setRecovered(false);
    if (!auth) return;
    document.documentElement.dataset.scope = "sign-in";
    const reset = () => document.documentElement.style.removeProperty("--sign-in-offset");
    if (path !== "/login/continue") reset();
    window.addEventListener("resize", reset);
    return () => window.removeEventListener("resize", reset);
  }, [auth, path]);
  const session = useQuery<Schema["Me"] | null>({
    queryKey: ["/me"],
    queryFn: async ({ signal }) => {
      try {
        const me = (await api.GET("/me", { signal })).data!;
        const previous = client.getQueryData<Schema["Me"]>(["/me"]);
        if (previous && me.user.id !== previous.user.id) {
          changeIdentity();
          return null;
        }
        return me;
      } catch (error) {
        if (error instanceof ApiError && error.problem.status === 401 && !client.getQueryData(["/me"]))
          return null;
        throw error;
      }
    },
    enabled: !auth && !leaving,
    staleTime: Infinity,
    refetchOnWindowFocus: admin ? "always" : false,
  });
  useEffect(() => {
    if (!admin) return;
    const verify = () => void session.refetch({ cancelRefetch: false });
    window.addEventListener("focus", verify);
    return () => window.removeEventListener("focus", verify);
  }, [admin, session.refetch]);
  useEffect(() => {
    if (!session.data) return;
    const id = sessionStorage.getItem("parcel.switched");
    if (id === session.data.user.id)
      setConnected("You are now signed in as " + session.data.user.email + ".");
    if (id) sessionStorage.removeItem("parcel.switched");
  }, [session.data]);
  if (leaving) return <Loading />;
  if (path === "/recover")
    return (
      <Suspense
        fallback={
          <Stage recovery title="" sub={<code>{location.host}</code>}>
            {null}
          </Stage>
        }
      >
        <Recover complete={() => setRecovered(true)} />
      </Suspense>
    );
  if (path === "/invite")
    return (
      <Suspense fallback={<Loading />}>
        <Invite session={session} />
      </Suspense>
    );
  if (path === "/login/continue")
    return (
      <Suspense fallback={<SigningIn />}>
        <Continue connected={(name) => setConnected("Connected " + name + " to your account.")} />
      </Suspense>
    );
  if (auth) return <Auth register={path === "/register"} recovered={recovered} />;
  if (session.isPending) return <Loading />;
  if (!session.data && session.error)
    return (
      <main className="content">
        <Offline />
        <Failure error={session.error} retry={session.refetch} />
      </main>
    );
  if (!session.data)
    return <Navigate to="/login" search={path === "/" ? {} : { next: path + location.search }} replace />;
  const me = session.data;
  const last = localStorage.getItem("parcel.last." + me.user.id)?.split("/");
  const account = path === "/account/appearance" || path === "/account/security";
  const selected =
    account || admin ? last?.[0] : (org ?? search.get("org") ?? ((path === "/" && last?.[0]) || undefined));
  const member =
    (selected
      ? me.organizations.find((m) => m.organization.slug === selected || m.organization.id === selected)
      : me.organizations.find((m) => m.organization.kind === "personal")) ??
    (account ? me.organizations[0] : undefined);
  let body: React.ReactNode;
  if (admin && (me.user.instance_admin || !member)) body = <Admin previous={lastWorkspace.current} me={me} />;
  else if (!member || path === "/orgs" || (!selected && me.organizations.length > 1 && path === "/"))
    body = <Organizations me={me} />;
  else if (member.organization.kind === "personal" && project === "-" && path.endsWith("/security"))
    body = <Navigate to="/account/security" replace />;
  else if (member.organization.kind === "personal" && project === "-" && path.endsWith("/members"))
    body = <Organizations me={me} />;
  else if (
    account ||
    member.organization.suspended ||
    member.two_step_setup_needed ||
    (project === "-" && /\/-\/(sharing|members|security|usage|teams|roles|service-accounts)(\/|$)/.test(path))
  )
    body = <Shell key={member.organization.id} workspace={{ me, member }} />;
  else if (path === "/welcome") body = <Welcome member={member} />;
  else
    body = (
      <WorkspaceEntry
        me={me}
        member={member}
        project={admin ? undefined : project}
        last={last?.[0] === selected ? last?.[1] : undefined}
      />
    );
  return (
    <Suspense fallback={<Opening />}>
      <Transfers members={me.organizations} key={me.user.id} expired={expired}>
        <CatchBoundary getResetKey={() => path} errorComponent={PageFailure}>
          <Suspense fallback={<Opening />}>{body}</Suspense>
        </CatchBoundary>
        {connected && (
          <div className="toast" role="status">
            {connected}
          </div>
        )}
        {expired && (
          <Suspense fallback={<Loading />}>
            <Expired me={me} close={() => setExpired(false)} />
          </Suspense>
        )}
      </Transfers>
    </Suspense>
  );
}

function WorkspaceEntry({
  me,
  member,
  project,
  last,
}: {
  me: Schema["Me"];
  member: Membership;
  project?: string;
  last?: string;
}) {
  const org = orgPath(member.organization);
  const list = useCollection(projectList(member.organization.id));
  const { go, path } = usePage();
  const entering = document.documentElement.dataset.scope === "sign-in";
  if (entering && list.isPending) return <SigningIn />;
  return (
    <Result query={list} permission="project:read">
      {(items) => {
        const current = project
          ? items.find((p) => p.slug === project)
          : (items.find((p) => p.slug === last) ?? items[0]);
        const admin = path === "/admin" || path.startsWith("/admin/");
        if (!current) {
          if (admin)
            return (
              <main>
                <AdminDenied project={false} to={() => go("/")} />
              </main>
            );
          if (!project && member.permissions.includes("project:create"))
            return <Navigate to="/welcome" search={{ org }} replace />;
          if (!project) return <Shell workspace={{ me, member }} />;
          return (
            <main className="content">
              <Unavailable back={() => go("/orgs")} label="Choose organization">
                <p>This does not exist, or you do not have access to it.</p>
              </Unavailable>
            </main>
          );
        }
        const root = "/" + org + "/" + current.slug;
        if (!admin && !project)
          return (
            <>
              {entering && <SigningIn />}
              <Navigate to={root} replace />
            </>
          );
        return (
          <Suspense fallback={<Opening />}>
            <Shell
              key={root}
              workspace={{
                root,
                org: member.organization.id,
                me,
                member,
                project: current,
                base: projects(member.organization.id) + "/" + current.id,
                can: (p) => current.permissions.includes(p),
              }}
            />
          </Suspense>
        );
      }}
    </Result>
  );
}
