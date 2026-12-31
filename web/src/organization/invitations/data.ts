import { api, collection, type Schema } from "../../api/client";
import { directory } from "../data";

export type Invitation = Schema["InstanceInvitation"] & { role?: Schema["RoleRef"] };
export const instanceRoute = "/admin/invitations";
export const route = "/orgs/{org}/invitations";
export const invitations = (org?: string) =>
  org
    ? collection<Invitation>(directory(org) + "/invitations", (query, signal) =>
        api.GET(route, { params: { path: { org }, query }, signal }),
      )
    : {
        ...collection<Invitation>(instanceRoute, (query, signal) =>
          api.GET(instanceRoute, { params: { query }, signal }),
        ),
        staleTime: 0,
      };
