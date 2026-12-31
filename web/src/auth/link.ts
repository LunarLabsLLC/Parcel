import { useLayoutEffect, useState } from "react";

type Path = "/recover" | "/invite";
let fragment: { path: Path; token: string } | undefined;

export function captureLink() {
  const path = location.pathname;
  if ((path !== "/recover" && path !== "/invite") || !location.hash) return;
  fragment = { path, token: location.hash.slice(1) };
  history.replaceState(history.state, "", path);
  window.dispatchEvent(new Event("parcel-link"));
}

export function takeLink(path: Path) {
  if (fragment?.path !== path) return "";
  const { token } = fragment;
  fragment = undefined;
  return token;
}

export function useOneTimeLink(path: Path) {
  const [attempt, restart] = useState(0);
  const [token, setToken] = useState("");
  useLayoutEffect(() => {
    const open = () => {
      const link = takeLink(path);
      if (!link) return;
      setToken(link);
      restart((number) => number + 1);
    };
    open();
    window.addEventListener("parcel-link", open);
    return () => window.removeEventListener("parcel-link", open);
  }, [path]);
  return { attempt, token, clear: () => setToken("") };
}
