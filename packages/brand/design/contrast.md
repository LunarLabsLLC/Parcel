# Parcel contrast

Relative luminance in sRGB. Ratios use unrounded values for checks.

| Pair | Light | Dark | Minimum |
| --- | ---: | ---: | ---: |
| ink on canvas | 16.63 | 14.38 | 4.5 |
| ink on surface | 15.43 | 13.68 | 4.5 |
| muted on canvas | 6.51 | 9.33 | 4.5 |
| muted on surface | 6.04 | 8.87 | 4.5 |
| link on canvas | 6.09 | 7.33 | 4.5 |
| link on surface | 5.65 | 6.98 | 4.5 |
| on-accent on accent | 6.09 | 4.65 | 4.5 |
| on-danger on danger | 11.86 | 8.88 | 4.5 |
| accent on canvas | 6.09 | 3.19 | 3 |
| accent on surface | 5.65 | 3.04 | 3 |
| focus on canvas | 8.52 | 7.33 | 3 |
| focus on surface | 7.90 | 6.98 | 3 |

## Action and danger fills

Paired swatches are listed in action then danger order. Machado matrices approximate full severity in linear RGB. The numbers compare the fills. They do not measure label contrast or predict individual perception.

| Simulation | Light | Ratio | Dark | Ratio |
| --- | --- | ---: | --- | ---: |
| Original | #BA1D64 / #681D0D | 1.95 | #D3327C / #FFB264 | 2.61 |
| Protanopia | #464F66 / #332D0A | 1.69 | #55617E / #CBB85D | 3.11 |
| Deuteranopia | #706D60 / #463D09 | 2.09 | #817F78 / #DDC965 | 2.41 |
| Tritanopia | #CA003F / #73041A | 2.03 | #E41753 / #FFA1A0 | 2.39 |
| Greyscale | #626262 / #373737 | 1.95 | #747474 / #C2C2C2 | 2.62 |

Name the action. Pair Delete with a bin icon and object name. Never rely on the fill colour alone.
