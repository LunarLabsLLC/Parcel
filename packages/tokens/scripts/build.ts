import { readFileSync, writeFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import {
  contrast,
  deriveSeries,
  deriveTile,
  deriveTone,
  hexToOklch,
  hexToRgb,
  mix,
  oklch,
  type Scheme,
  type Tone,
  type ToneContext,
  type TonePins,
} from "../src/color.ts";

type Alpha = { of: string; alpha: number };
type NeutralValue = string | [number, number] | Alpha;
type ThemeSource = {
  label: string;
  scheme: Scheme;
  level: "AA" | "AAA";
  hue: number | "brand";
  neutral: Record<string, NeutralValue>;
};
type SchemePins = TonePins & { solid: string; focus?: string };
type ToneSource = string | Record<Scheme, SchemePins>;
type Check = { group: string; pair: string; ratio: number; required: number };
type Resolved = {
  vars: [string, string][];
  checks: Check[];
  ctx: ToneContext;
  base: Record<string, string>;
  accent: Tone;
};

const path = (relative: string) => fileURLToPath(new URL(relative, import.meta.url));
const BRAND_SOURCE = "packages/brand/design/colors.json";
const brandColours = JSON.parse(readFileSync(path(`../../../${BRAND_SOURCE}`), "utf8"));

function withBrandColours(value: unknown): unknown {
  if (typeof value === "string" && value.startsWith("@")) {
    const found = value
      .slice(1)
      .split(".")
      .reduce((node: unknown, key) => (node as Record<string, unknown> | undefined)?.[key], brandColours);
    if (typeof found !== "string") throw new Error(`${value} is not a colour in ${BRAND_SOURCE}`);
    return found;
  }
  if (Array.isArray(value)) return value.map(withBrandColours);
  if (value && typeof value === "object") {
    return Object.fromEntries(Object.entries(value).map(([key, inner]) => [key, withBrandColours(inner)]));
  }
  return value;
}

const tokens = withBrandColours(JSON.parse(readFileSync(path("../tokens.json"), "utf8"))) as any;
const prefix: string = tokens.prefix;
const themes = Object.entries(tokens.themes) as [string, ThemeSource][];
const toneSources = Object.entries(tokens.tones) as [string, ToneSource][];
const brandHue = hexToOklch(tokens.brand.color)[2];
const neutralHue = hexToOklch(tokens.brand.neutral)[2];
const seedOf = (source: ToneSource, scheme: Scheme) => (typeof source === "string" ? source : source[scheme].solid);

const BASE_GROUNDS = ["bg-canvas", "bg-sunken", "bg-surface", "bg-raised"];
const TEXT_ROLES = ["text-primary", "text-secondary", "text-tertiary"];
const TONE_KEYS: [keyof Tone, string][] = [
  ["solid", "solid"],
  ["solidHover", "solid-hover"],
  ["solidActive", "solid-active"],
  ["onSolid", "on-solid"],
  ["text", "text"],
  ["subtle", "subtle"],
  ["subtleHover", "subtle-hover"],
  ["border", "border"],
];

const isAlpha = (value: NeutralValue): value is Alpha => typeof value === "object" && !Array.isArray(value);
const name = (token: string) => `--${prefix}-${token}`;
const px = (value: number) => (value === 0 ? "0" : `${value}px`);
const rem = (value: number) => (value === 0 ? "0" : `${value / 16}rem`);
const REM_GROUPS = new Set(["icon", "tile", "layout"]);
const DENSITY_SPACING = new Set(["cell-x", "gutter"]);

function alphaCss(hex: string, alpha: number): string {
  const [r, g, b] = hexToRgb(hex).map((v) => Math.round(v * 255));
  return `rgb(${r} ${g} ${b} / ${alpha})`;
}

const labelCarriesFill = (tone: Tone, ctx: ToneContext) => ctx.scheme === "dark" && tone.onSolid === "#FFFFFF";

function toneChecks(label: string, tone: Tone, ctx: ToneContext, base: string[]): Check[] {
  const textGrounds = [...ctx.grounds, tone.subtle, tone.subtleHover];
  const fillGrounds = labelCarriesFill(tone, ctx) ? base.slice(0, 3) : base;
  return [
    ...textGrounds.map((g) => ({ group: "Tone text", pair: `${label} text on ${g}`, ratio: contrast(tone.text, g), required: ctx.textRatio })),
    ...[tone.solid, tone.solidHover, tone.solidActive].map((s) => ({
      group: "Label on solid",
      pair: `${label} label ${tone.onSolid} on ${s}`,
      ratio: contrast(tone.onSolid, s),
      required: ctx.solidRatio,
    })),
    ...base.map((g) => ({ group: "Boundaries", pair: `${label} border on ${g}`, ratio: contrast(tone.border, g), required: ctx.borderRatio })),
    ...fillGrounds.map((g) => ({ group: "Boundaries", pair: `${label} solid on ${g}`, ratio: contrast(tone.solid, g), required: 3 })),
  ];
}

function resolveTheme(theme: ThemeSource): Resolved {
  const hue = theme.hue === "brand" ? neutralHue : theme.hue;
  const opaque: Record<string, string> = {};
  for (const [role, value] of Object.entries(theme.neutral)) {
    if (typeof value === "string") opaque[role] = value;
    else if (Array.isArray(value)) opaque[role] = oklch(value[0], value[1], hue);
  }
  const vars: [string, string][] = [];
  const alphas: Record<string, { hex: string; alpha: number }> = {};
  for (const [role, value] of Object.entries(theme.neutral)) {
    if (isAlpha(value)) {
      alphas[role] = { hex: opaque[value.of], alpha: value.alpha };
      vars.push([role, alphaCss(opaque[value.of], value.alpha)]);
    } else vars.push([role, opaque[role]]);
  }

  const base = BASE_GROUNDS.map((role) => opaque[role]);
  const states = base.flatMap((g) => ["bg-hover", "bg-active"].map((role) => mix(alphas[role].hex, alphas[role].alpha, g)));
  const strict = theme.level === "AAA";
  const ctx: ToneContext = {
    scheme: theme.scheme,
    grounds: [...new Set([...base, ...states])],
    canvas: opaque["bg-canvas"],
    onSolid: theme.scheme === "dark" && strict ? opaque["text-inverse"] : "#FFFFFF",
    textRatio: strict ? 7 : 4.5,
    solidRatio: strict ? 7 : 4.5,
    borderRatio: strict ? 4.5 : 3,
  };

  const pinsOf = (source: ToneSource): SchemePins | undefined =>
    typeof source === "string" || strict ? undefined : source[theme.scheme];
  const tones = toneSources.map(([key, source]): [string, Tone] => {
    const { focus: _, ...pins } = pinsOf(source) ?? {};
    return [key, deriveTone(seedOf(source, theme.scheme), ctx, pins)];
  });
  const accent = tones[0][1];
  const focus = pinsOf(tokens.tones.accent)?.focus ?? accent.text;
  const checks: Check[] = [];

  for (const role of TEXT_ROLES) {
    for (const g of [...ctx.grounds, accent.subtle, accent.subtleHover]) {
      checks.push({ group: "Text", pair: `${role} on ${g}`, ratio: contrast(opaque[role], g), required: ctx.textRatio });
    }
  }
  checks.push({
    group: "Text",
    pair: "text-inverse on bg-inverse",
    ratio: contrast(opaque["text-inverse"], opaque["bg-inverse"]),
    required: ctx.textRatio,
  });
  for (const g of base) {
    checks.push({ group: "Boundaries", pair: `border-strong on ${g}`, ratio: contrast(opaque["border-strong"], g), required: ctx.borderRatio });
    checks.push({ group: "Focus ring", pair: `focus on ${g}`, ratio: contrast(focus, g), required: 3 });
  }
  for (const [label, tone] of tones) {
    checks.push(...toneChecks(label, tone, ctx, base));
    for (const [key, suffix] of TONE_KEYS) vars.push([`${label}-${suffix}`, tone[key]]);
  }
  vars.push(["focus", focus]);
  (tokens.folds[theme.scheme] as string[]).forEach((colour, i) => vars.push([`brand-fold-${i + 1}`, colour]));

  for (const [tile, hue] of Object.entries(tokens.tiles) as [string, number][]) {
    const { bg, fg } = deriveTile(hue, theme.scheme);
    vars.push([`tile-${tile}-bg`, bg], [`tile-${tile}-fg`, fg]);
    checks.push({ group: "Tiles", pair: `tile ${tile} glyph on tile`, ratio: contrast(fg, bg), required: 4.5 });
  }
  const neutralTile = deriveTile(hue, theme.scheme, 0.25);
  vars.push(["tile-neutral-bg", neutralTile.bg], ["tile-neutral-fg", neutralTile.fg]);
  checks.push({ group: "Tiles", pair: "tile neutral glyph on tile", ratio: contrast(neutralTile.fg, neutralTile.bg), required: 4.5 });

  (tokens.series as number[]).forEach((hue, i) => {
    const colour = deriveSeries(hue, theme.scheme, base);
    vars.push([`series-${i + 1}`, colour]);
    for (const g of base) checks.push({ group: "Chart series", pair: `series ${i + 1} on ${g}`, ratio: contrast(colour, g), required: 3 });
  });

  for (const [level, value] of Object.entries(tokens.shadow[theme.scheme]) as [string, string][]) vars.push([`shadow-${level}`, value]);
  return { vars, checks, ctx, base: opaque, accent };
}

function spring(zeta: number, points = 20): string {
  const omega = Math.log(1000) / zeta;
  const damped = omega * Math.sqrt(1 - zeta * zeta);
  const values = Array.from({ length: points + 1 }, (_, i) => {
    const t = i / points;
    return 1 - Math.exp(-zeta * omega * t) * (Math.cos(damped * t) + ((zeta * omega) / damped) * Math.sin(damped * t));
  });
  values[points] = 1;
  return `linear(${values.map((v) => Number(v.toFixed(3))).join(", ")})`;
}

function staticVars(): [string, string][] {
  const vars: [string, string][] = [["generated", `"packages/tokens/scripts/build.ts"`]];
  for (const [key, value] of Object.entries(tokens.font) as [string, string][]) vars.push([`font-${key}`, value]);
  for (const [key, value] of Object.entries(tokens.weight) as [string, number][]) vars.push([`weight-${key}`, String(value)]);
  for (const [key, style] of Object.entries(tokens.text) as [string, { font: string; size: number; line: number; weight: number; tracking: string }][]) {
    vars.push([`text-${key}`, `${style.weight} ${rem(style.size)}/${rem(style.line)} var(${name(`font-${style.font}`)})`]);
    vars.push([`tracking-${key}`, style.tracking]);
  }
  for (const group of ["space", "radius", "border", "icon", "tile", "layout"]) {
    for (const [key, value] of Object.entries(tokens[group]) as [string, number][]) {
      vars.push([group === "tile" ? `tile-size-${key}` : `${group}-${key}`, REM_GROUPS.has(group) ? rem(value) : px(value)]);
    }
  }
  for (const [key, value] of Object.entries(tokens.motion.duration) as [string, number][]) vars.push([`duration-${key}`, `${value}ms`]);
  for (const [key, value] of Object.entries(tokens.motion.ease) as [string, string][]) vars.push([`ease-${key}`, value]);
  for (const [key, zeta] of Object.entries(tokens.motion.spring) as [string, number][]) vars.push([`ease-${key}`, spring(zeta)]);
  for (const [key, value] of Object.entries(tokens.motion.distance) as [string, number][]) vars.push([`distance-${key}`, px(value)]);
  vars.push(["press-scale", String(tokens.motion["press-scale"])]);
  for (const [key, value] of Object.entries(tokens.z) as [string, number][]) vars.push([`z-${key}`, String(value)]);
  return vars;
}

const densityVars = (mode: string): [string, string][] =>
  (Object.entries(tokens.density[mode]) as [string, number][]).map(([key, value]) => [key, DENSITY_SPACING.has(key) ? px(value) : rem(value)]);

function reducedMotionVars(): [string, string][] {
  const still: [string, string][] = Object.keys(tokens.motion.duration)
    .filter((key) => key !== "fade")
    .map((key) => [`duration-${key}`, "0ms"]);
  for (const key of Object.keys(tokens.motion.distance)) still.push([`distance-${key}`, "0"]);
  still.push(["press-scale", "1"]);
  return still;
}

function block(selector: string, vars: [string, string][], scheme?: Scheme, indent = ""): string {
  const lines = vars.map(([key, value]) => `${indent}  ${name(key)}: ${value};`);
  if (scheme) lines.unshift(`${indent}  color-scheme: ${scheme};`);
  return `${indent}${selector} {\n${lines.join("\n")}\n${indent}}`;
}

const media = (query: string, inner: string) => `@media ${query} {\n${inner}\n}`;

const resolved = new Map(themes.map(([id, theme]) => [id, resolveTheme(theme)]));
const themeBlock = (id: string, selector: string, indent = "") =>
  block(selector, resolved.get(id)!.vars, tokens.themes[id].scheme, indent);
const unset = ":root:not([data-theme])";

const css = [
  block(":root", [...staticVars(), ...densityVars("comfortable")]),
  themeBlock("light", `:root,\n[data-theme="light"]`),
  media("(prefers-color-scheme: dark)", themeBlock("dark", unset, "  ")),
  media("(prefers-contrast: more)", themeBlock("contrast-light", unset, "  ")),
  media("(prefers-contrast: more) and (prefers-color-scheme: dark)", themeBlock("contrast-dark", unset, "  ")),
  ...themes.filter(([id]) => id !== "light").map(([id]) => themeBlock(id, `[data-theme="${id}"]`)),
  block(`[data-density="compact"]`, densityVars("compact")),
  media("(pointer: coarse)", block(":root,\n  [data-density]", densityVars("coarse"), undefined, "  ")),
  media("(prefers-reduced-motion: reduce)", block(`:root:not([data-motion="full"])`, reducedMotionVars(), undefined, "  ")),
  block(`[data-motion="reduced"]`, reducedMotionVars()),
].join("\n\n");

writeFileSync(path("../tokens.css"), `${css}\n`);
writeFileSync(
  path("../accent.json"),
  `${JSON.stringify({ presets: tokens.accentPresets, contexts: Object.fromEntries(themes.map(([id]) => [id, resolved.get(id)!.ctx])) }, null, 2)}\n`,
);

const fmt = (ratio: number) => `${(Math.floor(ratio * 100) / 100).toFixed(2)}:1`;
const worst = (checks: Check[]) => checks.reduce((a, b) => (b.ratio / b.required < a.ratio / a.required ? b : a));
const groups = ["Text", "Tone text", "Label on solid", "Boundaries", "Focus ring", "Tiles", "Chart series"];
const failures: string[] = [];

const summaryRows = themes.map(([id, theme]) => {
  const { checks } = resolved.get(id)!;
  const cells = groups.map((group) => fmt(worst(checks.filter((c) => c.group === group)).ratio));
  const failed = checks.filter((c) => c.ratio < c.required);
  failures.push(...failed.map((c) => `${id}: ${c.pair} is ${fmt(c.ratio)}, needs ${c.required}:1`));
  return `| ${theme.label} | \`${id}\` | ${theme.level} | ${cells.join(" | ")} | ${failed.length === 0 ? "Pass" : `Fail (${failed.length})`} |`;
});

const detail = themes.map(([id, theme]) => {
  const { checks, base, ctx, accent } = resolved.get(id)!;
  const rows = groups.map((group) => {
    const inGroup = checks.filter((c) => c.group === group);
    const low = worst(inGroup);
    return `| ${group} | ${inGroup.length} | ${low.pair} | ${fmt(low.ratio)} | ${low.required}:1 |`;
  });
  const disabled = fmt(contrast(base["text-disabled"], base["bg-canvas"]));
  const raisedFill = labelCarriesFill(accent, ctx)
    ? ` The accent fill \`${accent.solid}\` measures ${fmt(contrast(accent.solid, base["bg-raised"]))} on the raised ground, where its white label identifies it; this pair is reported for reference only.`
    : "";
  return [
    `### ${theme.label} (\`${id}\`)`,
    "",
    "| Group | Pairs checked | Lowest pair | Ratio | Required |",
    "| --- | ---: | --- | ---: | ---: |",
    ...rows,
    "",
    `Disabled text on the canvas measures ${disabled}. Disabled controls are exempt from 1.4.3 and are reported for reference only.${raisedFill}`,
  ].join("\n");
});

const sweepRows = themes.map(([id, theme]) => {
  const { ctx, base } = resolved.get(id)!;
  const grounds = BASE_GROUNDS.map((role) => base[role]);
  const low: Record<string, Check> = {};
  for (let hue = 0; hue < 360; hue++) {
    const tone = deriveTone(oklch(0.56, 0.16, hue), ctx);
    for (const check of toneChecks(`hue ${hue}`, tone, ctx, grounds)) {
      if (!low[check.group] || check.ratio / check.required < low[check.group].ratio / low[check.group].required) low[check.group] = check;
      if (check.ratio < check.required) failures.push(`${id} custom accent: ${check.pair} is ${fmt(check.ratio)}`);
    }
  }
  return `| ${theme.label} | ${fmt(low["Tone text"].ratio)} | ${fmt(low["Label on solid"].ratio)} | ${fmt(low["Boundaries"].ratio)} |`;
});

const presetRows = (Object.entries(tokens.accentPresets) as [string, string][]).map(([preset, seed]) => {
  const cells = themes.map(([id]) => deriveTone(seed, resolved.get(id)!.ctx).solid);
  return `| \`${preset}\` | \`${seed}\` | ${cells.map((hex) => `\`${hex}\``).join(" | ")} |`;
});

const hueGap = (a: number, b: number) => Math.min(Math.abs(a - b), 360 - Math.abs(a - b));
const adjacent = (["light", "dark"] as Scheme[]).flatMap((scheme) => {
  const hues = toneSources.map(([key, source]) => [key, hexToOklch(seedOf(source, scheme))[2]] as [string, number]);
  return hues.flatMap(([a, hueA], i) =>
    hues
      .slice(i + 1)
      .filter(([, hueB]) => hueGap(hueA, hueB) <= 30)
      .map(([b, hueB]) => `In ${scheme} themes \`${a}\` sits ${hueGap(hueA, hueB).toFixed(0)}° from \`${b}\`.`),
  );
});
const adjacency =
  adjacent.length === 0
    ? "Accent, success, caution, danger and info are more than 30° of hue apart from each other in light and in dark themes."
    : `${adjacent.join(" ")} Hue cannot tell these apart, so the shape rules in DESIGN.md section 6.4 carry the difference: accent appears only on interactive controls, and status always carries its icon and label.`;

const brand = brandColours;
const report = `# Colour contrast report

This page is generated from \`packages/tokens/tokens.json\` by \`bun run build\` in \`packages/tokens\`. Do not edit it by hand. The build exits with an error when any required pair falls below its ratio, so a passing build is the evidence for this page.

Brand colours are read from \`${BRAND_SOURCE}\` at generation: seed \`${tokens.brand.color}\` (OKLCH hue ${brandHue.toFixed(0)}°), filled buttons \`${brand.light.accent}\` on light and \`${brand.dark.accent}\` on dark with a \`${brand.dark["on-accent"]}\` label, links \`${brand.light.link}\` on light and \`${brand.dark.link}\` on dark.

## Method

- Ratios use the WCAG 2.x relative luminance formula on sRGB values.
- Text and tone text are checked against every ground a row or control can sit on: canvas, sunken, surface and raised, each also composited with the hover and active fills, plus the tone's own subtle fills.
- Standard themes require 4.5:1 for text (WCAG 2.2 SC 1.4.3) and 3:1 for control boundaries, focus rings and chart series (SC 1.4.11). High contrast themes require 7:1 for text (SC 1.4.6) and 4.5:1 for control boundaries.
- Filled controls are checked two ways: the label on the fill, and the fill against the grounds. In dark themes with a white label the fill is held to 3:1 on canvas, sunken and surface. On the raised ground of menus and dialogs the white label identifies the control, and marks without a label use the tone's border colour, which is held to 3:1 on every ground.
- High contrast themes do not use the brand's fixed button and link colours, because those were chosen for 4.5:1. They derive their own from the same hue at 7:1.
- Ratios are rounded down to two decimals.

## Summary

| Theme | Id | Level | ${groups.join(" | ")} | Result |
| --- | --- | --- | ${groups.map(() => "---:").join(" | ")} | --- |
${summaryRows.join("\n")}

Each cell is the lowest ratio in that group.

## Themes

${detail.join("\n\n")}

## Custom accent

Any accent colour a person picks runs through \`deriveTone\` in \`packages/tokens/src/color.ts\`, which moves lightness until the ratios hold. The build derives an accent for all 360 hues on every theme and fails if one misses. Lowest ratios found:

| Theme | Accent text | Label on solid | Boundaries |
| --- | ---: | ---: | ---: |
${sweepRows.join("\n")}

## Accent presets

Solid fill each preset resolves to, per theme:

| Preset | Seed | ${themes.map(([, theme]) => theme.label).join(" | ")} |
| --- | --- | ${themes.map(() => "---").join(" | ")} |
${presetRows.join("\n")}

## Hue separation

${adjacency}
`;

writeFileSync(path("../../../docs/design/contrast.md"), report);

if (failures.length > 0) {
  console.error(failures.join("\n"));
  process.exit(1);
}
console.log(`tokens.css and contrast.md written: ${themes.length} themes, ${[...resolved.values()].reduce((n, r) => n + r.checks.length, 0)} pairs checked`);
