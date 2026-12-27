# Colour contrast report

This page is generated from `packages/tokens/tokens.json` by `bun run build` in `packages/tokens`. Do not edit it by hand. The build exits with an error when any required pair falls below its ratio, so a passing build is the evidence for this page.

Brand colours are read from `packages/brand/design/colors.json` at generation: seed `#BA1D64` (OKLCH hue 0°), filled buttons `#BA1D64` on light and `#D3327C` on dark with a `#FFFFFF` label, links `#BA1D64` on light and `#FF95C6` on dark.

## Method

- Ratios use the WCAG 2.x relative luminance formula on sRGB values.
- Text and tone text are checked against every ground a row or control can sit on: canvas, sunken, surface and raised, each also composited with the hover and active fills, plus the tone's own subtle fills.
- Standard themes require 4.5:1 for text (WCAG 2.2 SC 1.4.3) and 3:1 for control boundaries, focus rings and chart series (SC 1.4.11). High contrast themes require 7:1 for text (SC 1.4.6) and 4.5:1 for control boundaries.
- Filled controls are checked two ways: the label on the fill, and the fill against the grounds. In dark themes with a white label the fill is held to 3:1 on canvas, sunken and surface. On the raised ground of menus and dialogs the white label identifies the control, and marks without a label use the tone's border colour, which is held to 3:1 on every ground.
- High contrast themes do not use the brand's fixed button and link colours, because those were chosen for 4.5:1. They derive their own from the same hue at 7:1.
- Ratios are rounded down to two decimals.

## Summary

| Theme | Id | Level | Text | Tone text | Label on solid | Boundaries | Focus ring | Tiles | Chart series | Result |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| Light | `light` | AA | 4.63:1 | 4.55:1 | 4.90:1 | 3.59:1 | 7.90:1 | 4.62:1 | 3.42:1 | Pass |
| Dark | `dark` | AA | 4.90:1 | 4.56:1 | 4.53:1 | 3.04:1 | 6.19:1 | 6.32:1 | 4.73:1 | Pass |
| OLED | `oled` | AA | 4.73:1 | 5.86:1 | 4.53:1 | 3.98:1 | 8.52:1 | 6.32:1 | 6.51:1 | Pass |
| High contrast light | `contrast-light` | AAA | 9.04:1 | 7.00:1 | 7.04:1 | 6.15:1 | 9.60:1 | 4.62:1 | 3.68:1 | Pass |
| High contrast dark | `contrast-dark` | AAA | 8.22:1 | 7.04:1 | 8.47:1 | 7.36:1 | 11.48:1 | 6.32:1 | 6.85:1 | Pass |
| Lunar | `lunar` | AA | 4.60:1 | 5.21:1 | 4.53:1 | 3.47:1 | 7.19:1 | 6.36:1 | 5.49:1 | Pass |
| Lamplight | `lamplight` | AA | 4.70:1 | 4.51:1 | 4.90:1 | 3.54:1 | 7.61:1 | 4.62:1 | 3.29:1 | Pass |

Each cell is the lowest ratio in that group.

## Themes

### Light (`light`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 25 | text-tertiary on #E7E1E5 | 4.63:1 | 4.5:1 |
| Tone text | 40 | caution text on #E7E1E5 | 4.55:1 | 4.5:1 |
| Label on solid | 15 | info label #FFFFFF on #3F63F2 | 4.90:1 | 4.5:1 |
| Boundaries | 44 | info border on #FAF5F8 | 3.59:1 | 3:1 |
| Focus ring | 4 | focus on #FAF5F8 | 7.90:1 | 3:1 |
| Tiles | 7 | tile green glyph on tile | 4.62:1 | 4.5:1 |
| Chart series | 24 | series 5 on #FAF5F8 | 3.42:1 | 3:1 |

Disabled text on the canvas measures 2.18:1. Disabled controls are exempt from 1.4.3 and are reported for reference only.

### Dark (`dark`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 43 | text-tertiary on #504353 | 4.90:1 | 4.5:1 |
| Tone text | 70 | accent text on #504353 | 4.56:1 | 4.5:1 |
| Label on solid | 15 | caution label #FFFFFF on #81781A | 4.53:1 | 4.5:1 |
| Boundaries | 40 | accent solid on #352638 | 3.04:1 | 3:1 |
| Focus ring | 4 | focus on #3C2F40 | 6.19:1 | 3:1 |
| Tiles | 7 | tile neutral glyph on tile | 6.32:1 | 4.5:1 |
| Chart series | 24 | series 3 on #3C2F40 | 4.73:1 | 3:1 |

Disabled text on the canvas measures 3.67:1. Disabled controls are exempt from 1.4.3 and are reported for reference only. The accent fill `#D3327C` measures 2.70:1 on the raised ground, where its white label identifies it; this pair is reported for reference only.

### OLED (`oled`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 34 | text-tertiary on #3E343F | 4.73:1 | 4.5:1 |
| Tone text | 55 | accent text on #3E343F | 5.86:1 | 4.5:1 |
| Label on solid | 15 | caution label #FFFFFF on #81781A | 4.53:1 | 4.5:1 |
| Boundaries | 40 | border-strong on #221724 | 3.98:1 | 3:1 |
| Focus ring | 4 | focus on #221724 | 8.52:1 | 3:1 |
| Tiles | 7 | tile neutral glyph on tile | 6.32:1 | 4.5:1 |
| Chart series | 24 | series 3 on #221724 | 6.51:1 | 3:1 |

Disabled text on the canvas measures 2.90:1. Disabled controls are exempt from 1.4.3 and are reported for reference only. The accent fill `#D3327C` measures 3.71:1 on the raised ground, where its white label identifies it; this pair is reported for reference only.

### High contrast light (`contrast-light`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 16 | text-secondary on #DDDCDE | 9.04:1 | 7:1 |
| Tone text | 25 | success text on #DDDCDE | 7.00:1 | 7:1 |
| Label on solid | 15 | caution label #FFFFFF on #625A00 | 7.04:1 | 7:1 |
| Boundaries | 44 | success border on #FFFFFF | 6.15:1 | 4.5:1 |
| Focus ring | 4 | focus on #FFFFFF | 9.60:1 | 3:1 |
| Tiles | 7 | tile green glyph on tile | 4.62:1 | 4.5:1 |
| Chart series | 24 | series 5 on #FFFFFF | 3.68:1 | 3:1 |

Disabled text on the canvas measures 5.52:1. Disabled controls are exempt from 1.4.3 and are reported for reference only.

### High contrast dark (`contrast-dark`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 34 | text-secondary on #3E3A3F | 8.22:1 | 7:1 |
| Tone text | 55 | caution text on #3E3A3F | 7.04:1 | 7:1 |
| Label on solid | 15 | accent label #000000 on #F47FAB | 8.47:1 | 7:1 |
| Boundaries | 44 | success border on #19141A | 7.36:1 | 4.5:1 |
| Focus ring | 4 | focus on #19141A | 11.48:1 | 3:1 |
| Tiles | 7 | tile neutral glyph on tile | 6.32:1 | 4.5:1 |
| Chart series | 24 | series 3 on #19141A | 6.85:1 | 3:1 |

Disabled text on the canvas measures 5.73:1. Disabled controls are exempt from 1.4.3 and are reported for reference only.

### Lunar (`lunar`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 43 | text-tertiary on #353C66 | 4.60:1 | 4.5:1 |
| Tone text | 70 | accent text on #353C66 | 5.21:1 | 4.5:1 |
| Label on solid | 15 | caution label #FFFFFF on #81781A | 4.53:1 | 4.5:1 |
| Boundaries | 40 | accent solid on #161D46 | 3.47:1 | 3:1 |
| Focus ring | 4 | focus on #1D2553 | 7.19:1 | 3:1 |
| Tiles | 7 | tile amber glyph on tile | 6.36:1 | 4.5:1 |
| Chart series | 24 | series 3 on #1D2553 | 5.49:1 | 3:1 |

Disabled text on the canvas measures 2.89:1. Disabled controls are exempt from 1.4.3 and are reported for reference only. The accent fill `#D3327C` measures 3.13:1 on the raised ground, where its white label identifies it; this pair is reported for reference only.

### Lamplight (`lamplight`)

| Group | Pairs checked | Lowest pair | Ratio | Required |
| --- | ---: | --- | ---: | ---: |
| Text | 43 | text-tertiary on #FFD4DF | 4.70:1 | 4.5:1 |
| Tone text | 70 | caution text on #E8DFD1 | 4.51:1 | 4.5:1 |
| Label on solid | 15 | info label #FFFFFF on #3F63F2 | 4.90:1 | 4.5:1 |
| Boundaries | 44 | danger border on #FAF1E4 | 3.54:1 | 3:1 |
| Focus ring | 4 | focus on #FAF1E4 | 7.61:1 | 3:1 |
| Tiles | 7 | tile green glyph on tile | 4.62:1 | 4.5:1 |
| Chart series | 24 | series 5 on #FAF1E4 | 3.29:1 | 3:1 |

Disabled text on the canvas measures 2.64:1. Disabled controls are exempt from 1.4.3 and are reported for reference only.

## Custom accent

Any accent colour a person picks runs through `deriveTone` in `packages/tokens/src/color.ts`, which moves lightness until the ratios hold. The build derives an accent for all 360 hues on every theme and fails if one misses. Lowest ratios found:

| Theme | Accent text | Label on solid | Boundaries |
| --- | ---: | ---: | ---: |
| Light | 4.50:1 | 4.50:1 | 3.58:1 |
| Dark | 4.50:1 | 4.50:1 | 3.05:1 |
| OLED | 5.57:1 | 4.50:1 | 4.08:1 |
| High contrast light | 7.00:1 | 7.00:1 | 6.15:1 |
| High contrast dark | 7.00:1 | 8.56:1 | 7.32:1 |
| Lunar | 4.95:1 | 4.50:1 | 3.49:1 |
| Lamplight | 4.50:1 | 4.50:1 | 3.53:1 |

## Accent presets

Solid fill each preset resolves to, per theme:

| Preset | Seed | Light | Dark | OLED | High contrast light | High contrast dark | Lunar | Lamplight |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `lunar` | `#3F63F2` | `#3F63F2` | `#4469F9` | `#4469F9` | `#2B47D5` | `#94B1FF` | `#4469F9` | `#3F63F2` |
| `teal` | `#0E7C93` | `#0E7C93` | `#198199` | `#198199` | `#006174` | `#7BC0D4` | `#198199` | `#0E7C93` |
| `green` | `#0E8A55` | `#068853` | `#078853` | `#078853` | `#00653C` | `#79C89A` | `#078853` | `#068853` |
| `amber` | `#B45F06` | `#B45F06` | `#B45F07` | `#B45F07` | `#8B4700` | `#EAA26D` | `#B45F07` | `#B45F06` |
| `ink` | `#68596A` | `#68596A` | `#807182` | `#807182` | `#625364` | `#BCAFBE` | `#807182` | `#68596A` |

## Hue separation

Accent, success, caution, danger and info are more than 30° of hue apart from each other in light and in dark themes.
