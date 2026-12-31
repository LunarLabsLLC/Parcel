import { Focusable, Tooltip, TooltipTrigger } from "react-aria-components";
import button from "../controls/Button.module.css";
import type { ComponentProps, ReactNode } from "react";
import { Icon, Tile, type Glyph } from "../icons";
import s from "./States.module.css";

const symbols = {
  danger: "danger",
  success: "tick-circle",
  caution: "warning",
  info: "info-circle",
  neutral: "minus-circle",
} as const;
type Tone = keyof typeof symbols;
export function Notice({
  tone = "danger",
  icon,
  children,
}: {
  tone?: Tone;
  icon?: Glyph;
  children: ReactNode;
}) {
  const neutral = tone === "neutral";
  return (
    <div
      className={s.notice}
      style={{
        background: neutral ? "var(--pc-bg-sunken)" : `var(--pc-${tone}-subtle)`,
        borderColor: neutral ? "var(--pc-border-default)" : `var(--pc-${tone}-border)`,
      }}
      role={tone === "danger" ? "alert" : "status"}
    >
      <span style={{ color: neutral ? "var(--pc-text-secondary)" : `var(--pc-${tone}-text)` }}>
        <Icon name={icon ?? (neutral ? "info-circle" : symbols[tone])} variant="bold" />
      </span>
      <div className="grow">{children}</div>
    </div>
  );
}
export function Tag({ children, tone }: { children: ReactNode; tone?: "caution" }) {
  return (
    <span className={s.tag} data-tone={tone}>
      {children}
    </span>
  );
}
export function Status({
  tone = "neutral",
  icon,
  children,
}: {
  tone?: Tone;
  icon?: Glyph;
  children: ReactNode;
}) {
  return (
    <span
      data-tone={tone}
      className={s.state}
      style={{ color: tone === "neutral" ? "var(--pc-text-secondary)" : `var(--pc-${tone}-text)` }}
    >
      <Icon name={icon ?? symbols[tone]} variant="bold" />
      {children}
    </span>
  );
}
export function Empty({
  title,
  icon,
  children,
  action,
  neutral,
}: {
  neutral?: boolean;
  title: string;
  icon: Glyph;
  children: ReactNode;
  action?: ReactNode;
}) {
  return (
    <div className={s.empty}>
      <Tile
        icon={icon}
        tone={neutral ? "neutral" : icon === "folder-2" ? "blue" : icon === "link-2" ? "coral" : "neutral"}
        size="xl"
      />
      <div className="stack tight">
        <h3>{title}</h3>
        <p className="muted small">{children}</p>
      </div>
      {action}
    </div>
  );
}
export function Loading({
  layout,
  lines,
}: {
  layout?: "case" | "form" | "table" | "rules" | "methods" | "usage";
  lines?: number;
}) {
  return (
    <div role="status" aria-label="Loading" className={s.loading} data-layout={layout} data-lines={lines}>
      {["a", "b", "c", "d", "e", "f", "g", "h", "i", "j"]
        .slice(0, lines ?? (layout === "rules" ? 10 : layout === "methods" ? 6 : 8))
        .map((line) => (
          <div key={line}>
            {(layout === "table" || layout === "rules" || layout === "usage") && (
              <>
                <span />
                <span />
                <span />
                <span />
                <span />
              </>
            )}
          </div>
        ))}
    </div>
  );
}
export function Meter({
  value,
  max,
  held = 0,
  tooltip = false,
  tone,
  label,
}: {
  value: number;
  max: number;
  held?: number;
  tooltip?: boolean;
  tone?: "caution" | "danger";
  label: string;
}) {
  const pct = (n: number) =>
    n ? `max(var(--pc-space-half), ${Math.min(100, (100 * n) / Math.max(1, max))}%)` : "0";
  const meter = (
    <div
      className={s.meter}
      data-tone={tone}
      role="progressbar"
      aria-label={label}
      aria-valuenow={Math.min(value + held, max)}
      aria-valuemax={max}
      title={tooltip ? undefined : label}
    >
      <span style={{ width: pct(value) }} />
      <span style={{ width: pct(held) }} />
    </div>
  );
  return tooltip ? <Hint label={label}>{meter}</Hint> : meter;
}
export function Hint({ label, children }: ComponentProps<typeof Focusable> & { label: string }) {
  return (
    <TooltipTrigger delay={600}>
      <Focusable>{children}</Focusable>
      <Tooltip placement="bottom start" offset={8} className={button.tip}>
        {label}
      </Tooltip>
    </TooltipTrigger>
  );
}
