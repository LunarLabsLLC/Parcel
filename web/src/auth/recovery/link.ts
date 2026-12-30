let fragment = "";

export function captureRecoveryLink() {
  if (location.pathname !== "/recover" || !location.hash) return;
  fragment = location.hash.slice(1);
  history.replaceState(history.state, "", location.pathname);
  window.dispatchEvent(new Event("parcel-recover"));
}

export function takeRecoveryLink() {
  const token = fragment;
  fragment = "";
  return token;
}
