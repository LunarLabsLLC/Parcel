import { api, collection, type Schema } from "../../api/client";
import { directory } from "../data";

export type Invitation = Schema["Invitation"];
export const route = "/orgs/{org}/invitations";
export const invitations = (org: string) =>
  collection(directory(org) + "/invitations", (query, signal) =>
    api.GET(route, { params: { path: { org }, query }, signal }),
  );
