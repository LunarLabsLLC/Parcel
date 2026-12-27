import { api, usePaged } from "../../api/client";
import { usePage } from "../../shell/location";
import { moderation } from "../access";
import { queueFilters, validReference } from "./model";
export function useQueue() {
  const { search, go } = usePage();
  const filter = queueFilters(search);
  const valid = !filter.reference || validReference(filter.reference);
  const query = usePaged(
    [moderation + "/cases", filter],
    (page, signal) =>
      api.GET("/admin/moderation/cases", { params: { query: { ...filter, ...page } }, signal }),
    valid,
    Infinity,
  );
  const rows = query.data?.pages.flatMap((page) => page.data) ?? [];
  function open(path: string) {
    void go(path + (search.size ? "?" + search : ""));
  }
  return { query, rows, filter, open, valid };
}
