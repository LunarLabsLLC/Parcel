import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createRootRoute, createRoute, createRouter, RouterProvider } from "@tanstack/react-router";
import "../../packages/brand/design/parcel.css";
import "@parcel/tokens/tokens.css";
import { client } from "./api/client";
import { PageFailure } from "./api/Feedback";
import { parseQuery, encodeQuery } from "./shell/search";
import { App } from "./shell/App";
import { captureLink } from "./auth/link";
import "./shell/main.css";

captureLink();
window.addEventListener("popstate", captureLink);
window.addEventListener("hashchange", captureLink);
const root = createRootRoute({ component: App, errorComponent: PageFailure });
const routes = [
  "/",
  "/login",
  "/login/continue",
  "/register",
  "/invite",
  "/recover",
  "/account/appearance",
  "/account/security",
  "/account/sessions",
  "/welcome",
  "/orgs",
  "/admin",
  "/admin/organizations",
  "/admin/people",
  "/admin/people/invitations",
  "/admin/audit",
  "/admin/audit/retention",
  "/admin/authentication",
  "/admin/authentication/providers/$provider",
  "/admin/moderation",
  "/admin/moderation/cases/$case",
  "/admin/moderation/suspensions",
  "/admin/moderation/scanners",
  "/admin/moderation/policy",
  "/$org/$project/storage/-/restricted",
  "/$org/$project",
  "/$org/$project/storage",
  "/$org/$project/storage/$bucket",
  "/$org/$project/access",
  "/$org/$project/access/create",
  "/$org/$project/activity",
  "/$org/$project/access/people",
  "/$org/-/members",
  "/$org/-/members/invitations",
  "/$org/-/roles",
  "/$org/-/roles/$role",
  "/$org/-/teams",
  "/$org/-/teams/$team",
  "/$org/-/teams/$team/access",
  "/$org/-/service-accounts",
  "/$org/-/service-accounts/$account",
  "/$org/-/service-accounts/$account/access",
  "/$org/-/service-accounts/$account/activity",
  "/$org/-/service-accounts/$account/keys/create",
  "/$org/-/security",
  "/$org/-/usage",
  "/$org/-/sharing",
  "/$org/$project/sharing",
  "/$org/$project/sharing/tools",
  "/$org/$project/sharing/settings",
  "/$org/$project/sharing/links/$link",
].map((path) => createRoute({ getParentRoute: () => root, path }));
const router = createRouter({
  routeTree: root.addChildren(routes),
  parseSearch: parseQuery,
  stringifySearch: (values) => {
    const query = encodeQuery(values);
    return query ? "?" + query : "";
  },
});
createRoot(document.getElementById("root")!).render(
  <QueryClientProvider client={client}>
    <RouterProvider router={router} />
  </QueryClientProvider>,
);
