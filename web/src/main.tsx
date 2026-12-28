import { createRoot } from "react-dom/client";
import { QueryClientProvider } from "@tanstack/react-query";
import { createRootRoute, createRoute, createRouter, RouterProvider } from "@tanstack/react-router";
import "../../packages/brand/design/parcel.css";
import "@parcel/tokens/tokens.css";
import { client } from "./api/client";
import { PageFailure } from "./api/Feedback";
import { parseQuery, encodeQuery } from "./shell/search";
import { App } from "./shell/App";
import "./shell/main.css";

const root = createRootRoute({ component: App, errorComponent: PageFailure });
const routes = [
  "/",
  "/login",
  "/login/continue",
  "/register",
  "/invite",
  "/account/appearance",
  "/account/security",
  "/welcome",
  "/orgs",
  "/admin",
  "/admin/people",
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
  "/$org/-/members",
  "/$org/-/security",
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
