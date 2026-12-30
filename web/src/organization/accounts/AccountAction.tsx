import { Time } from "@parcel/ui";
import { api, refresh, type Schema } from "../../api/client";
import { Result } from "../../api/Feedback";
import { Confirm } from "../../shell/List";
import { refused, toast } from "../Actions";
import { amount, directory } from "../data";
import { kind, useAccountKeys } from "./keyData";
export default function AccountAction({
  read,
  org,
  a,
  action,
  close,
  deleted,
}: {
  org: string;
  read: boolean;
  a: Schema["ServiceAccount"];
  action: string;
  close: () => void;
  deleted: () => void;
}) {
  const count = a.working_key_count + a.working_s3_key_count;
  const params = { path: { org, service_account_id: a.id } };
  const remove = action === "Delete",
    enable = action === "Enable";
  const { keys, s3 } = useAccountKeys(org, a.id, read && !remove);
  const all = [...(keys.data ?? []), ...(s3.data ?? [])];
  const working = all.filter((k) => !k.revoked_at && Date.parse(k.expires_at) > Date.now());
  const revoked = all.filter((k) => k.revoked_at).length;
  return (
    <Confirm
      title={(remove ? "Delete service account" : action) + " “" + a.name + "”?"}
      action={action + " service account"}
      close={close}
      primary={enable}
      disabled={read && !remove && (!keys.data || !s3.data)}
      match={remove ? a.name : undefined}
      failure={(e) => refused(e, "service account")}
      run={async () => {
        if (remove) {
          await api.DELETE("/orgs/{org}/service-accounts/{service_account_id}", { params });
          deleted();
        } else if (enable)
          await api.POST("/orgs/{org}/service-accounts/{service_account_id}/enable", { params });
        else await api.POST("/orgs/{org}/service-accounts/{service_account_id}/disable", { params });
        await refresh(directory(org) + "/");
        toast("Service account " + action.toLowerCase() + "d");
      }}
    >
      {remove ? (
        <>
          <p>
            Its {amount(count, "key")} {count === 1 ? "stops" : "stop"} working at once and cannot be brought
            back, and URLs that were signed with them stop for good. Share links it made stay and have no
            owner then. Its events stay in the audit log.
          </p>
          {!a.disabled_at && <p>To stop it and keep it, disable it.</p>}
        </>
      ) : (
        <>
          {read ? (
            <Result query={keys} inline>
              {() => (
                <Result query={s3} inline>
                  {() => (
                    <>
                      {!!working.length ? (
                        <>
                          <p>
                            {enable
                              ? "These keys work again at once, including any that leaked."
                              : "Its " +
                                amount(working.length, "key") +
                                (working.length === 1 ? " stops" : " stop") +
                                " working at once."}
                          </p>
                          {working.map((k) => (
                            <div key={k.id} className="row between wrap">
                              <strong>
                                {k.name} · {kind(k)}
                              </strong>
                              <small>
                                {enable ? (
                                  <>
                                    Expires <Time day value={k.expires_at} />
                                  </>
                                ) : (
                                  <>Last used {k.last_used_at ? <Time value={k.last_used_at} /> : "never"}</>
                                )}
                              </small>
                            </div>
                          ))}
                        </>
                      ) : (
                        <p>
                          No key of {a.name} works
                          {enable ? ", so enabling it changes nothing until a key is made." : "."}
                        </p>
                      )}
                      {enable && !!revoked && (
                        <p>
                          {amount(revoked, "key")} {revoked === 1 ? "stays" : "stay"} revoked.
                        </p>
                      )}
                    </>
                  )}
                </Result>
              )}
            </Result>
          ) : (
            <p>
              {amount(a.working_key_count, "API key")} and {amount(a.working_s3_key_count, "S3 access key")}{" "}
              {enable ? "work again at once, including any that leaked." : "stop working at once."}
            </p>
          )}
          {enable ? (
            <p>
              Revoke a key first if it should stay stopped. URLs that were signed with these keys work again
              too, until they expire.
            </p>
          ) : (
            <p>
              Nothing is deleted, and share links it made stay open. URLs that were signed with its keys stop
              with them. Enabling it makes these keys and those URLs work again, except what was revoked or
              has expired by then. Enabling needs everything {a.name} can do.
            </p>
          )}
        </>
      )}
    </Confirm>
  );
}
