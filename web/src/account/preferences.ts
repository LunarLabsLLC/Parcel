import { useSyncExternalStore } from "react";
import { deriveTone, type ToneContext } from "@parcel/tokens/color";
import { contexts, presets } from "@parcel/tokens/accent.json";

export const themes = {
  light: "Light",
  dark: "Dark",
  oled: "OLED",
  "contrast-light": "High contrast light",
  "contrast-dark": "High contrast dark",
  lunar: "Lunar",
  lamplight: "Lamplight",
};
export const accents = {
  berry: "Berry",
  lunar: "Lunar",
  teal: "Teal",
  green: "Green",
  amber: "Amber",
  ink: "Ink",
  custom: "Custom",
};
type Preferences = {
  theme: string;
  day: string;
  night: string;
  density: string;
  motion: string;
  accent: keyof typeof accents;
  custom: string;
  shortcuts: boolean;
  tones?: Record<string, Record<string, string>>;
};
declare function applyAppearance(p: Preferences): void;
const key = "parcel.preferences";
let state: Preferences = {
  theme: "system",
  day: "light",
  night: "dark",
  density: "comfortable",
  motion: "system",
  accent: "berry",
  custom: presets.teal,
  shortcuts: true,
};
try {
  state = { ...state, ...JSON.parse(localStorage.getItem(key) || "{}") };
} catch {}
const listeners = new Set<() => void>();
function subscribe(fn: () => void) {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
}
export function usePreferences() {
  return useSyncExternalStore(subscribe, () => state);
}
let instance = false;
export function instanceAppearance(active: boolean) {
  instance = active;
  if (active) document.documentElement.dataset.scope = "instance";
  else delete document.documentElement.dataset.scope;
  apply();
}
function apply() {
  applyAppearance(instance ? { ...state, tones: tonesFor("ink") } : state);
  for (const fn of listeners) fn();
}
for (const query of ["(prefers-color-scheme: dark)", "(prefers-contrast: more)"])
  matchMedia(query).addEventListener("change", () => {
    state = { ...state };
    apply();
  });
function tonesFor(accent: Preferences["accent"]) {
  const seed = accent === "custom" ? state.custom : accent === "berry" ? null : presets[accent];
  return seed
    ? Object.fromEntries(
        Object.entries(contexts).map(([name, context]) => {
          const tone = deriveTone(seed, context as ToneContext);
          return [
            name,
            {
              solid: tone.solid,
              "on-solid": tone.onSolid,
              "solid-hover": tone.solidHover,
              "solid-active": tone.solidActive,
              text: tone.text,
              subtle: tone.subtle,
              "subtle-hover": tone.subtleHover,
              border: tone.border,
              focus: tone.text,
            },
          ];
        }),
      )
    : undefined;
}
export function save(change: Partial<Preferences>) {
  state = { ...state, ...change };
  if (change.accent || change.custom) state.tones = tonesFor(state.accent);
  try {
    localStorage.setItem(key, JSON.stringify(state));
  } catch {}
  apply();
}
