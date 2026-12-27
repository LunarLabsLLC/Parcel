import { useState, type ReactNode } from "react";
import { useQuery } from "@tanstack/react-query";
import { useConfig, api, type Stored } from "../../api/client";
import type { Destination } from "../../transfers/upload";
import s from "./media.module.css";

function isolated(url: string, origin: string) {
  try {
    const value = new URL(url);
    return /^https?:$/.test(value.protocol) && value.origin !== location.origin && value.origin === origin;
  } catch {
    return false;
  }
}
export function usePreview(path: Destination["path"], item: Stored, visible = true) {
  const config = useConfig();
  const host = config.data?.content_origin;
  const origin = host && isolated(host, host) ? host : "";
  const link = useQuery({
    queryKey: ["/previews", path, origin, item.key, item.etag, item.moderation_state],
    enabled: visible && !!origin,
    staleTime: 13 * 60000,
    refetchInterval: 14 * 60000,
    gcTime: 15 * 60000,
    queryFn: async ({ signal }) => {
      const { data } = await api.POST("/orgs/{org}/projects/{project}/buckets/{bucket}/previews", {
        params: { path },
        body: { keys: [item.key] },
        signal,
      });
      const url = data?.data[0]?.url;
      if (url === null) return null;
      if (!url || !isolated(url, origin) || data.session.url !== origin + "/preview-session") return "";
      const session = await fetch(data.session.url, {
        method: "POST",
        credentials: "include",
        body: data.session.token,
        redirect: "error",
        signal,
      });
      return session.status === 204 ? url : "";
    },
  });
  return {
    configured: !!origin,
    loading: config.isPending || link.isFetching,
    src: visible && !link.error ? (link.data ?? undefined) : undefined,
  };
}
export function Media({
  path,
  item,
  tile,
  expanded,
}: {
  path: Destination["path"];
  item: Stored;
  tile: ReactNode;
  expanded?: boolean;
}) {
  const [failed, fail] = useState(false);
  const [loaded, ready] = useState(false);
  const { configured, loading, src } = usePreview(path, item);
  if (!src && loading) return <small role="status">Loading preview…</small>;
  if (!configured)
    return (
      <small>
        Media previews need a separate content host. Ask an administrator to configure PARCEL_CONTENT_URL.
      </small>
    );
  if (failed || !src)
    return (
      <div className="row">
        {tile}
        <small>Preview unavailable.</small>
      </div>
    );
  const props = { src, className: s.media, onError: () => fail(true) };
  if (item.content_type.startsWith("image/")) return <img {...props} alt={item.key} />;
  if (item.content_type.startsWith("audio/")) return <audio {...props} controls preload="metadata" />;
  if (item.content_type.startsWith("video/")) return <video {...props} controls preload="metadata" />;
  return (
    <>
      <div className={s.pdf} aria-busy={!loaded} data-expanded={expanded}>
        {!loaded && <small role="status">Loading preview…</small>}
        <iframe
          {...props}
          src={src + (expanded ? "#view=FitH" : "#toolbar=0&view=FitH")}
          title={item.key}
          onLoad={() => ready(true)}
        />
      </div>
      {!expanded && (
        <a
          href={"?" + new URLSearchParams({ object: item.key, preview: "pdf" })}
          target="_blank"
          rel="noreferrer"
        >
          Open PDF in a new tab
        </a>
      )}
    </>
  );
}
