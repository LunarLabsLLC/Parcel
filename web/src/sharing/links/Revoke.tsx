import { Button, Time, Name, Notice, Panel, Status, visibleName } from "@parcel/ui";
import { useEffect, useState } from "react";
import { ApiError, api, refresh, useOnline, useSingleMutation } from "../../api/client";
import type { Workspace } from "../../shell/location";
import { fileName, linkPath, mayUpdate, restoreExpired, restoreUntil, shares, type Share } from "../model";
import s from "../Sharing.module.css";

export function useRevoke(w: Workspace) {
  const [results, setResults] = useState<{ link: Share; error?: string }[]>([]);
  const [pending, setPending] = useState<Share[]>([]);
  const [confirmRestore, ask] = useState<Share>();
  const [undo, offer] = useState<Share[]>([]);
  const [message, notify] = useState("");
  const [now, time] = useState(Date.now);
  const online = useOnline();
  useEffect(() => {
    const timer = setInterval(() => time(Date.now()), 10000);
    return () => clearInterval(timer);
  }, []);
  useEffect(() => {
    if (!undo.length) return;
    const timer = setTimeout(() => offer([]), 10000);
    return () => clearTimeout(timer);
  }, [undo]);
  const job = useSingleMutation({
    mutationFn: async ({ links, restore }: { links: Share[]; restore: boolean }) => {
      notify("");
      offer([]);
      const rows = [];
      for (const link of links) {
        try {
          const params = { path: linkPath(w, link) };
          if (restore) await api.POST(`${shares}/{share_id}/restore`, { params });
          else await api.DELETE(`${shares}/{share_id}`, { params });
          rows.push({ link, error: "" });
        } catch (e) {
          rows.push({
            link,
            error:
              e instanceof ApiError && e.problem.code === "share_revoked"
                ? restoreExpired
                : (e as Error).message,
          });
        }
      }
      await refresh(w.base + "/shares");
      return rows;
    },
    onSuccess: (rows, { restore }) => {
      const ok = rows.filter((r) => !r.error).map((r) => r.link);
      if (rows.length > 1 && !restore) setResults(rows);
      else
        notify(
          rows
            .filter((r) => r.error)
            .map((r) => r.error)
            .join(" "),
        );
      if (!restore) offer(ok);
      if (rows.length === 1) {
        setPending([]);
        ask(undefined);
      }
    },
  });
  const close = () => {
    setPending([]);
    setResults([]);
    ask(undefined);
  };
  const restore = (links: Share[]) => job.mutate({ links, restore: true });
  const own = (l: Share) => l.owner?.id === w.me.user.id;
  const revoke = (links: Share[]) =>
    links.length === 1 && own(links[0]) && mayUpdate(w, links[0])
      ? job.mutate({ links, restore: false })
      : setPending(links);
  const single = pending.length === 1 ? pending[0] : undefined;
  const action = single ? "Revoke link" : "Revoke " + pending.length + " links";
  const others = pending.filter((l) => !own(l));
  const names = Array.from(new Set(others.map((l) => l.owner?.name ?? "No owner")));
  const total = pending.reduce((sum, l) => sum + l.downloads, 0);
  const owners = names.slice(0, 3);
  if (names.length > 3)
    owners.push(names.length === 4 ? "1 other person" : names.length - 3 + " other people");
  const admin = undo.length === 1 && !own(undo[0]) && undo[0].owner;
  const canUndo = undo.every((l) => mayUpdate(w, l));
  const toast = undo.length > 0 && (
    <div className={"row between " + s.toast} role="status">
      {undo.length === 1
        ? "Revoked " + (admin ? admin.name + "’s " : "") + 'link to "' + visibleName(fileName(undo[0])) + '"'
        : "Revoked " + undo.length + " links"}
      {canUndo && (
        <Button
          size="sm"
          onPress={() => {
            close();
            restore(undo);
          }}
          isDisabled={!online}
        >
          Undo
        </Button>
      )}
    </div>
  );
  return {
    revoke,
    restore: (link: Share) =>
      !own(link) || link.revoked_by?.id !== w.me.user.id ? ask(link) : restore([link]),
    restorable: (link: Share) => now < restoreUntil(link) && Date.now() < restoreUntil(link),
    busy: job.isPending || !online,
    revoking: (link: Share) =>
      job.isPending && !job.variables?.restore && job.variables?.links.some((l) => l.id === link.id),
    feedback: (
      <>
        {message && (
          <Notice>
            {message}
            <Button variant="quiet" size="sm" onPress={() => notify("")}>
              Dismiss
            </Button>
          </Notice>
        )}
        {!pending.length && toast}
        {confirmRestore && (
          <Panel
            title={'Restore link to "' + visibleName(fileName(confirmRestore)) + '"?'}
            locked={job.isPending}
            close={close}
          >
            <Notice tone="info">
              {!own(confirmRestore) &&
                (confirmRestore.owner
                  ? "This is " + confirmRestore.owner.name + "’s link. "
                  : "This link has no owner any more. ")}
              {confirmRestore.revoked_by?.name ?? "Someone"} revoked this link{" "}
              {confirmRestore.revoked_at && <Time value={confirmRestore.revoked_at} />}. The audit log records
              that you restored it.
            </Notice>
            <div className="actions">
              <Button isDisabled={job.isPending} onPress={close}>
                Cancel
              </Button>
              <Button
                variant="primary"
                onPress={() => restore([confirmRestore])}
                pending={job.isPending}
                isDisabled={!online}
              >
                Restore link
              </Button>
            </div>
          </Panel>
        )}
        {!!pending.length && (
          <Panel
            title={
              results.length
                ? "Revoke results"
                : single
                  ? 'Revoke link to "' + visibleName(fileName(single)) + '"?'
                  : action + "?"
            }
            locked={job.isPending}
            close={close}
          >
            {results.length ? (
              <>
                {results.map(({ link, error }) => (
                  <div key={link.id} className="row between">
                    <Name value={link.key} />
                    {error ? <span className="error">{error}</span> : <Status tone="success">Revoked</Status>}
                  </div>
                ))}
                {toast}
                <div className="actions">
                  <Button onPress={close}>Done</Button>
                </div>
              </>
            ) : (
              <>
                {single ? (
                  <>
                    {!own(single) && (
                      <Notice tone="info">
                        {single.owner
                          ? "This is " + single.owner.name + "’s link."
                          : "This link has no owner any more."}{" "}
                        It stops working at once for everyone who has it. The audit log records that you
                        revoked it.{" "}
                        {mayUpdate(w, single)
                          ? "You can restore it for 10 minutes."
                          : "You cannot restore it."}
                      </Notice>
                    )}
                    <p>
                      {own(single) &&
                        "It stops working at once for everyone who has it. You cannot restore it. "}
                      {single.downloads}
                      {single.max_downloads ? " of " + single.max_downloads : ""}{" "}
                      {single.max_downloads === 1 || (!single.max_downloads && single.downloads === 1)
                        ? "download was"
                        : "downloads were"}{" "}
                      used. A download that is already running is not cut off.
                    </p>
                  </>
                ) : (
                  <>
                    {!!others.length && (
                      <Notice tone="info">
                        {pending.length - others.length} {pending.length - others.length === 1 ? "is" : "are"}{" "}
                        yours. {others.length} {others.length === 1 ? "belongs" : "belong"} to{" "}
                        {new Intl.ListFormat("en-GB").format(owners)}. The audit log records each of the{" "}
                        {others.length} with your name.
                      </Notice>
                    )}
                    <p>
                      {pending.filter((l) => l.reach === "open").length} active · {total.toLocaleString()}{" "}
                      {total === 1 ? "download" : "downloads"} in total
                    </p>
                    <p>A download that is already running is not cut off.</p>
                  </>
                )}
                <div className="actions">
                  <Button isDisabled={job.isPending} onPress={close}>
                    Cancel
                  </Button>
                  <Button
                    variant="confirm"
                    pending={job.isPending}
                    isDisabled={!online}
                    onPress={() => job.mutate({ links: pending, restore: false })}
                  >
                    {action}
                  </Button>
                </div>
              </>
            )}
          </Panel>
        )}
      </>
    ),
  };
}
