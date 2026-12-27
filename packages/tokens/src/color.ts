export type Rgb = [number, number, number];
export type Oklch = [number, number, number];
export type Scheme = "light" | "dark";

export type ToneContext = {
  scheme: Scheme;
  grounds: string[];
  canvas: string;
  onSolid: string;
  textRatio: number;
  solidRatio: number;
  borderRatio: number;
};

export type Tone = {
  solid: string;
  solidHover: string;
  solidActive: string;
  onSolid: string;
  text: string;
  subtle: string;
  subtleHover: string;
  border: string;
};

const MAX_CHROMA = 0.22;
const LIGHTNESS_STEP = 0.004;

const toLinear = (v: number) => (v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4);
const toGamma = (v: number) => (v <= 0.0031308 ? v * 12.92 : 1.055 * v ** (1 / 2.4) - 0.055);
const clamp = (v: number, min: number, max: number) => Math.min(max, Math.max(min, v));

export function hexToRgb(hex: string): Rgb {
  const n = Number.parseInt(hex.slice(1), 16);
  return [((n >> 16) & 255) / 255, ((n >> 8) & 255) / 255, (n & 255) / 255];
}

export function rgbToHex(rgb: Rgb): string {
  const channel = (v: number) => Math.round(clamp(v, 0, 1) * 255).toString(16).padStart(2, "0");
  return `#${rgb.map(channel).join("")}`.toUpperCase();
}

function oklchToLinear([l, c, h]: Oklch): Rgb {
  const a = c * Math.cos((h * Math.PI) / 180);
  const b = c * Math.sin((h * Math.PI) / 180);
  const lp = (l + 0.3963377774 * a + 0.2158037573 * b) ** 3;
  const mp = (l - 0.1055613458 * a - 0.0638541728 * b) ** 3;
  const sp = (l - 0.0894841775 * a - 1.291485548 * b) ** 3;
  return [
    4.0767416621 * lp - 3.3077115913 * mp + 0.2309699292 * sp,
    -1.2684380046 * lp + 2.6097574011 * mp - 0.3413193965 * sp,
    -0.0041960863 * lp - 0.7034186147 * mp + 1.707614701 * sp,
  ];
}

export function hexToOklch(hex: string): Oklch {
  const [r, g, b] = hexToRgb(hex).map(toLinear) as Rgb;
  const lp = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b);
  const mp = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b);
  const sp = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b);
  const l = 0.2104542553 * lp + 0.793617785 * mp - 0.0040720468 * sp;
  const a = 1.9779984951 * lp - 2.428592205 * mp + 0.4505937099 * sp;
  const bb = 0.0259040371 * lp + 0.7827717662 * mp - 0.808675766 * sp;
  const hue = (Math.atan2(bb, a) * 180) / Math.PI;
  return [l, Math.hypot(a, bb), (hue + 360) % 360];
}

const inGamut = (rgb: Rgb) => rgb.every((v) => v >= -0.0001 && v <= 1.0001);

export function oklch(l: number, c: number, h: number): string {
  const lightness = clamp(l, 0, 1);
  let fit = 0;
  let over = c;
  if (inGamut(oklchToLinear([lightness, c, h]))) fit = c;
  else {
    for (let i = 0; i < 24; i++) {
      const mid = (fit + over) / 2;
      if (inGamut(oklchToLinear([lightness, mid, h]))) fit = mid;
      else over = mid;
    }
  }
  return rgbToHex(oklchToLinear([lightness, fit, h]).map(toGamma) as Rgb);
}

export function luminance(hex: string): number {
  const [r, g, b] = hexToRgb(hex).map(toLinear) as Rgb;
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrast(a: string, b: string): number {
  const la = luminance(a);
  const lb = luminance(b);
  return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
}

export function mix(top: string, alpha: number, bottom: string): string {
  const t = hexToRgb(top);
  const b = hexToRgb(bottom);
  return rgbToHex(t.map((v, i) => v * alpha + b[i] * (1 - alpha)) as Rgb);
}

function seek(start: number, direction: 1 | -1, c: number, h: number, accept: (hex: string) => boolean): number {
  let l = start;
  while (l > 0 && l < 1 && !accept(oklch(l, c, h))) l += direction * LIGHTNESS_STEP;
  return clamp(l, 0, 1);
}

const clears = (hex: string, against: string[], ratio: number) => against.every((g) => contrast(hex, g) >= ratio);

export type TonePins = Partial<Pick<Tone, "solid" | "onSolid" | "text" | "border">>;

export function deriveTone(seed: string, ctx: ToneContext, pins: TonePins = {}): Tone {
  const [seedL, seedChroma, h] = hexToOklch(seed);
  const light = ctx.scheme === "light";
  const full = Math.min(seedChroma, MAX_CHROMA);
  const c = full * (light ? 1 : 0.8);
  const away: 1 | -1 = light ? -1 : 1;
  const canvasL = hexToOklch(ctx.canvas)[0];
  const onSolid = pins.onSolid ?? ctx.onSolid;
  const lightLabel = luminance(onSolid) > 0.5;
  const labelled = (hex: string) => contrast(hex, onSolid) >= ctx.solidRatio;

  const tint = oklch(light ? 0.56 : 0.78, c, h);
  const subtle = light ? oklch(canvasL - 0.05, c * 0.3, h) : mix(tint, 0.16, ctx.canvas);
  const subtleHover = light ? oklch(canvasL - 0.075, c * 0.42, h) : mix(tint, 0.22, ctx.canvas);

  const midL = () =>
    seek(light ? clamp(seedL, 0.42, 0.58) : 0.66, -1, full, h, (hex) => labelled(hex) && (!light || clears(hex, ctx.grounds, 3)));
  const tintL = () => seek(0.74, 1, c, h, (hex) => labelled(hex) && clears(hex, ctx.grounds, 3)) + 0.03;
  const solid = pins.solid ?? (lightLabel ? oklch(midL(), full, h) : oklch(tintL(), c, h));
  const [fillL, fillC, fillH] = hexToOklch(solid);

  const textL = seek(light ? 0.54 : 0.78, away, c, h, (hex) =>
    clears(hex, [...ctx.grounds, subtle, subtleHover], ctx.textRatio),
  );
  const borderL = seek(light ? 0.68 : 0.6, away, c, h, (hex) => clears(hex, ctx.grounds, ctx.borderRatio));

  return {
    solid,
    solidHover: oklch(fillL + (lightLabel ? -0.035 : 0.035), fillC, fillH),
    solidActive: oklch(fillL + (lightLabel ? -0.07 : -0.03), fillC, fillH),
    onSolid,
    text: pins.text ?? oklch(textL, c, h),
    subtle,
    subtleHover,
    border: pins.border ?? oklch(borderL, c, h),
  };
}

export function deriveTile(hue: number, scheme: Scheme, chromaScale = 1): { bg: string; fg: string } {
  const light = scheme === "light";
  const fgChroma = (light ? 0.14 : 0.1) * chromaScale;
  const bg = oklch(light ? 0.925 : 0.37, (light ? 0.055 : 0.075) * chromaScale, hue);
  const fgL = seek(light ? 0.5 : 0.84, light ? -1 : 1, fgChroma, hue, (hex) => contrast(hex, bg) >= 4.5);
  return { bg, fg: oklch(fgL, fgChroma, hue) };
}

export function deriveSeries(hue: number, scheme: Scheme, grounds: string[]): string {
  const light = scheme === "light";
  const c = light ? 0.15 : 0.13;
  return oklch(seek(light ? 0.6 : 0.72, light ? -1 : 1, c, hue, (hex) => clears(hex, grounds, 3)), c, hue);
}
