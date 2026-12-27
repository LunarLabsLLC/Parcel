import { useLayoutEffect, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
export function Header({ children, besideTitle }: { children: ReactNode; besideTitle?: boolean }) {
  const [el, set] = useState<HTMLElement | null>(null);
  useLayoutEffect(
    () => set(document.getElementById(besideTitle ? "head-status" : "head-actions")),
    [besideTitle],
  );
  return el ? createPortal(children, el) : null;
}
