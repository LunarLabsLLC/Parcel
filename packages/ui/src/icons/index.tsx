import { glyphs } from "./glyphs";

export type Glyph = keyof typeof glyphs | "close" | "tick";
type Size = "sm" | "md" | "lg" | "xl";
export function Icon({
  name,
  variant = "linear",
  size = "sm",
}: {
  name: Glyph;
  variant?: "linear" | "bold" | "bulk";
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
      ) : (
        ((glyphs[name] as Partial<Record<typeof variant, React.ReactNode>>)[variant] ?? glyphs[name].linear)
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
