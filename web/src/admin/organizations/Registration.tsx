import { Notice, Status } from "@parcel/ui";
import { useQuery } from "@tanstack/react-query";
import { api, type Schema } from "../../api/client";
export function useDefaults(enabled = true) {
  return useQuery({
    queryKey: ["/admin/organizations/defaults"],
    queryFn: async ({ signal }) =>
      (await api.GET("/admin/organizations", { params: { query: { limit: 1 } }, signal })).data!,
    enabled,
    staleTime: 0,
  });
}
export function Registration({
  data,
  limit,
  summary = false,
}: {
  data: Schema["Authentication"]["registration"];
  summary?: boolean;
  limit?: number;
}) {
  const held = data?.configured === "open" && data.effective === "invite_only";
  const defaults = useDefaults(held && limit === undefined);
  const count = limit ?? defaults.data?.organizations_per_account;
  if (!data) return null;
  return (
    <section className="stack">
      {!summary && (
        <div className="stack tight">
          <div className="row wrap">
            <h2>Registration</h2>
            {held ? (
              <Status tone="caution">Closed until quotas are set</Status>
            ) : data.effective === "open" ? (
              "Open"
            ) : (
              "By invitation only"
            )}
          </div>
          <small>
            Set in the server’s configuration, <code>PARCEL_REGISTRATION</code>.
          </small>
        </div>
      )}
      {held && (
        <Notice tone="caution">
          <div className="stack tight">
            <b>Registration is set to open, and Parcel keeps it by invitation only.</b>
            <p>
              With open registration anyone can create an account. Every account gets a personal organization
              and can create {count === 0 ? "no" : count} more. Until organizations get a storage quota and an
              object quota, strangers could fill the disk.
            </p>
            <p>
              Missing:{" "}
              {data.missing.map((key, i) => {
                const split = key.lastIndexOf("_") + 1;
                return (
                  <span key={key}>
                    {i > 0 && ", "}
                    <code>
                      {key.slice(0, split)}
                      <wbr />
                      {key.slice(split)}
                    </code>
                  </span>
                );
              })}
              .
            </p>
            <p>
              Set {data.missing.length === 1 ? "it" : "them"} in the server’s configuration and restart
              Parcel. The quotas will hold for the organizations that exist too.{" "}
              <a
                href="https://github.com/LunarLabsLLC/Parcel/blob/main/docs/self-hosting/single-node.md#limit-storage"
                target="_blank"
                rel="noreferrer"
              >
                How to limit storage
              </a>
            </p>
          </div>
        </Notice>
      )}
    </section>
  );
}
