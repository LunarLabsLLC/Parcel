from kit import Drawing

from art.banners import FOLDS
from art.logos import WORD
from art.vectors import ART, RAMPS, folio, group

TITLE = "Parcel. " + ART["tagline"]
EASE, GLIDE = "cubic-bezier(.22,1,.36,1)", "cubic-bezier(.65,0,.35,1)"
SPRING = "linear(0,.122,.375,.638,.849,.988,1.06,1.083,1.076,1.056,1.034,1.015,1.003,.996,.993,.993,.995,.997,.998,1,1)"


def banner(mode, width, height, radius, folds, x, y, scale, tagline):
    art = Drawing(width, height, TITLE, mode)
    art.defs.append(f'<clipPath id="card"><rect width="{width}" height="{height}" rx="{radius}"/></clipPath>')
    art.ramp("mark", RAMPS["mark"], RAMPS["reverse"])
    waves = ""
    for i, (path, colors) in enumerate(FOLDS):
        art.ramp(f"fold{i}", colors, colors, (295, 410, 621, 95))
        waves += f'<g class="rise w{i}"><path class="swell w{i}" d="{path}" fill="url(#fold{i})"/></g>'
    size, line = tagline
    art.add(f'<g clip-path="url(#card)">{art.box(0, 0, width, height, "ground")}<g transform="{folds}">{waves}</g></g>',
            f'<g class="mark">{group(folio(), x, y - 6 * scale, scale, "url(#mark)")}</g>',
            f'<g class="word"><g {art.paint("ink")} transform="translate({x + 119 * scale:g} {y + 7 * scale:g}) scale({scale})">{WORD}</g></g>',
            f'<g class="word late">{art.text(ART["tagline"], x + 3 * scale, line, size, "ink", ("Archivo", 500))}</g>')
    art.motion += [
        f".rise{{animation:rise 1.2s {EASE} both}}.swell{{animation:swell 7s {GLIDE} 1.2s 24 alternate}}",
        "".join(f".w{i}{{animation-delay:{i * .09:.2g}s}}.swell.w{i}{{animation-delay:{1.2 + i * .8:.2g}s}}" for i in range(1, 4)),
        f".mark{{transform-box:fill-box;transform-origin:50% 60%;animation:land .8s {SPRING} .1s both}}",
        f".word{{animation:enter .6s {EASE} .25s both}}.late{{animation-delay:.4s}}",
        "@keyframes rise{from{transform:translateY(260px)}}@keyframes swell{to{transform:translate(-16px,14px)}}",
        "@keyframes land{from{transform:translateY(16px) scale(.8);opacity:0}30%{opacity:1}}",
        "@keyframes enter{from{transform:translateX(-14px);opacity:0}}",
    ]
    return art


def draw():
    for mode in ("light", "dark"):
        banner(mode, 1280, 320, 28, "translate(440 -64) scale(1.21 1.08)", 88, 84, 1.1, (26.4, 232.5)).save(f"hero/{mode}", 30_000)
    banner("auto", 720, 400, 28, "translate(130 212) scale(.92 .56)", 44, 52, 1.16, (30, 218)).save("hero/phone", 30_000)
