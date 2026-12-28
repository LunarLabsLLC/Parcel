import { lazy, Suspense, type ReactNode } from "react";
import { glyphs } from "./glyphs";
import type { glyphs as security } from "./security";
import type { glyphs as workspace } from "./workspace";

type Variant = "linear" | "bold" | "bulk";
type Paths = { linear: ReactNode } & Partial<Record<Variant, ReactNode>>;
function draw(paths: Paths, variant: Variant) {
  return paths[variant] ?? paths.linear;
}
function bundle<T extends string>(load: () => Promise<{ glyphs: Record<T, Paths> }>) {
  return lazy(async () => {
    const { glyphs } = await load();
    return { default: ({ name, variant }: { name: T; variant: Variant }) => draw(glyphs[name], variant) };
  });
}
const Security = bundle(() => import("./security"));
const Workspace = bundle(() => import("./workspace"));
const securityNames: Record<keyof typeof security, true> = {
  people: true,
  "password-check": true,
  "security-user": true,
  "shield-security": true,
  flag: true,
  judge: true,
  "message-text": true,
  scan: true,
  "shield-cross": true,
  "shield-tick": true,
  slash: true,
};
function isSecurity(name: Glyph): name is keyof typeof security {
  return name in securityNames;
}

export type Glyph = keyof typeof glyphs | keyof typeof workspace | keyof typeof security | "close" | "tick";
type Size = "sm" | "md" | "lg" | "xl";
export function Icon({
  name,
  variant = "linear",
  size = "sm",
}: {
  name: Glyph;
  variant?: Variant;
  size?: Size;
}) {
  const dimension = size === "xl" ? "var(--pc-space-8)" : `var(--pc-icon-${size})`;
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" width={dimension} height={dimension} fill="none">
      {name === "close" || name === "tick" ? (
        <path
          d={name === "close" ? "M6.5 6.5 17.5 17.5M17.5 6.5 6.5 17.5" : "M5.5 12.5 9.75 16.75 18.5 7.5"}
          stroke="currentColor"
          strokeWidth="1.5"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      ) : name in glyphs ? (
        draw(glyphs[name as keyof typeof glyphs], variant)
      ) : (
        <Suspense fallback={null}>
          {isSecurity(name) ? (
            <Security name={name} variant={variant} />
          ) : (
            <Workspace name={name as keyof typeof workspace} variant={variant} />
          )}
        </Suspense>
      )}
    </svg>
  );
}

export function Tile({
  icon,
  tone = "neutral",
  size = "sm",
}: {
  icon: Glyph;
  tone?: "neutral" | "blue" | "rose" | "amber" | "coral" | "cyan" | "green";
  size?: "xs" | Size;
}) {
  return (
    <span
      className="tile"
      style={{
        background: `var(--pc-tile-${tone}-bg)`,
        color: `var(--pc-tile-${tone}-fg)`,
        inlineSize: `var(--pc-tile-size-${size})`,
        borderRadius: `var(--pc-radius-${size === "xl" ? "lg" : size === "md" || size === "lg" ? "md" : "sm"})`,
      }}
    >
      <Icon name={icon} size={size === "xs" ? "sm" : size} variant="bulk" />
    </span>
  );
}
