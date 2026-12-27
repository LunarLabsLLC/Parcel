export function loginDestination(next: string | null, origin: string) {
  if (!next?.startsWith("/") || /[\r\n\t]/.test(next) || /^\/[\\/]/.test(next)) return;
  const target = new URL(next, origin);
  if (target.origin === origin && !target.pathname.startsWith("//")) return target.pathname + target.search;
}
