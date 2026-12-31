import {
  Dialog,
  Heading,
  Modal,
  ModalOverlay,
  type ModalOverlayProps,
  Menu,
  MenuItem,
  MenuTrigger,
  Popover,
} from "react-aria-components";
import { useEffect, useMemo, useState, useSyncExternalStore, type ReactNode } from "react";
import { Button } from "../controls/Button";
import { Icon, type Glyph } from "../icons";
import s from "./Layers.module.css";

type PanelProps = {
  title: string;
  close: () => void;
  children: ReactNode;
  locked?: boolean;
  eyebrow?: ReactNode;
  descriptionId?: string;
  restoreFocus?: ModalOverlayProps["restoreFocus"];
  compact?: boolean;
  large?: boolean;
  side?: "left" | "right";
  silent?: boolean;
  logo?: ReactNode;
  palette?: boolean;
  actions?: ReactNode;
  tile?: ReactNode;
};
function observeSheet(dialog: HTMLElement | null) {
  const modal = dialog?.parentElement;
  if (!dialog || !modal) return;
  const update = () =>
    dialog.toggleAttribute("data-more", modal.scrollHeight > modal.clientHeight + modal.scrollTop + 1);
  const observer = new ResizeObserver(update);
  observer.observe(dialog);
  observer.observe(modal);
  modal.addEventListener("scroll", update);
  return () => {
    observer.disconnect();
    modal.removeEventListener("scroll", update);
  };
}

export function Panel({
  title,
  close,
  children,
  locked,
  eyebrow,
  compact,
  large,
  descriptionId,
  restoreFocus,
  side,
  silent,
  logo,
  palette,
  actions,
  tile,
}: Omit<PanelProps, "title"> & { title: ReactNode }) {
  const dismiss = {
    onPress: close,
    isDisabled: locked,
    style: locked ? { visibility: "hidden" as const } : undefined,
  };
  useEffect(
    () => () => {
      requestAnimationFrame(() => {
        if (document.activeElement === document.body)
          document.querySelector<HTMLElement>('[role="dialog"]:not([aria-hidden])')?.focus();
      });
    },
    [],
  );
  return (
    <ModalOverlay
      isOpen
      restoreFocus={restoreFocus}
      isDismissable={!locked}
      isKeyboardDismissDisabled={locked}
      onOpenChange={(open) => {
        if (!open && !locked) close();
      }}
      className={s.overlay}
      data-scoped={!!eyebrow || undefined}
      data-side={side}
      data-compact={compact || undefined}
      data-large={large || undefined}
      data-palette={palette || undefined}
      data-silent={silent || undefined}
    >
      <Modal className={s.modal}>
        <Dialog ref={observeSheet} className={s.dialog} aria-describedby={descriptionId}>
          {eyebrow}
          <div className="row between">
            {side === "right" && (
              <Button className="phone" variant="quiet" icon="arrow-left3" tip="Back" {...dismiss} />
            )}
            {tile}
            <Heading className={logo ? "sr" : "grow"} slot="title">
              {title}
            </Heading>
            {logo}
            {actions}
            <Button
              className={side === "right" ? "wide" : undefined}
              variant="quiet"
              icon="close"
              tip="Close"
              {...dismiss}
            />
          </div>
          {children}
        </Dialog>
      </Modal>
    </ModalOverlay>
  );
}

export type Action = {
  label: string;
  icon: Glyph;
  run: () => void;
  danger?: boolean;
  disabled?: boolean;
  reason?: string;
  descriptionId?: string;
};
export function ActionMenu({
  label,
  actions,
  close,
}: {
  label: string;
  actions: Action[];
  close?: () => void;
}) {
  return (
    <Menu aria-label={label} autoFocus="first" items={actions}>
      {(a) => (
        <MenuItem
          className="option"
          id={a.label}
          textValue={a.label}
          data-danger={a.danger || undefined}
          isDisabled={a.disabled}
          aria-describedby={a.descriptionId}
          onAction={() => {
            close?.();
            a.run();
          }}
        >
          <Icon name={a.icon} />
          {a.reason ? (
            <span className="stack">
              {a.label}
              <small>{a.reason}</small>
            </span>
          ) : (
            a.label
          )}
        </MenuItem>
      )}
    </Menu>
  );
}
export function Actions({
  label,
  items,
  children,
}: {
  label: string;
  items: (Action | false)[];
  children?: ReactNode;
}) {
  const [open, set] = useState(false);
  const actions = items.filter((item): item is Action => !!item);
  if (!actions.length) return null;
  return (
    <MenuTrigger isOpen={open} onOpenChange={set}>
      {children ?? <Button size="sm" variant="quiet" icon="3-dots-more" tip={label} aria-label={label} />}
      <Popover placement="bottom end" className="popup">
        <ActionMenu label={label} actions={actions} />
      </Popover>
    </MenuTrigger>
  );
}

export function useMedia(query: string) {
  const media = useMemo(() => matchMedia(query), [query]);
  return useSyncExternalStore(
    (notify) => {
      media.addEventListener("change", notify);
      return () => media.removeEventListener("change", notify);
    },
    () => media.matches,
  );
}

export function Inspector({
  title,
  close,
  children,
  tile,
  actions,
  covered,
}: PanelProps & { covered?: boolean }) {
  const [width, setWidth] = useState(360);
  const dock = useMedia("(min-width: 64rem)");
  const size = (value: number) => setWidth(Math.max(320, Math.min(480, value)));
  if (!dock && covered) return null;
  return dock ? (
    <aside
      className={s.inspector}
      aria-label={title}
      style={{ inlineSize: width, maxInlineSize: "calc(100% - 38rem)" }}
    >
      <hr
        aria-label="Inspector width"
        aria-orientation="vertical"
        aria-valuenow={width}
        aria-valuemin={320}
        aria-valuemax={480}
        tabIndex={0}
        onPointerDown={(e) => e.currentTarget.setPointerCapture(e.pointerId)}
        onPointerMove={(e) => {
          if (e.currentTarget.hasPointerCapture(e.pointerId)) size(innerWidth - e.clientX);
        }}
        onKeyDown={(e) => {
          const sizes: Record<string, number> = {
            ArrowRight: width - 16,
            ArrowLeft: width + 16,
            Home: 320,
            End: 480,
          };
          if (sizes[e.key]) {
            e.preventDefault();
            size(sizes[e.key]);
          }
        }}
      />
      <div className="row between">
        {tile}
        <h2 title={title} className="truncate grow">
          {title}
        </h2>
        {actions}
        <Button variant="quiet" icon="close" tip="Close details" onPress={close} />
      </div>
      {children}
    </aside>
  ) : (
    <Panel title={title} close={close} side="right" actions={actions} tile={tile}>
      {children}
    </Panel>
  );
}
