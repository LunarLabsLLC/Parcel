import base64
import re
import subprocess

from art.vectors import COLORS, INK, NIGHT, ROOT, folio, group, label, png, rect, save, svg

BERRY = COLORS["light"]["accent"]
MUTED = COLORS["light"]["muted"]
WHITE = "#FFFFFF"


def embed(file, x, y, width):
    source = (ROOT / file).read_text()
    w, h = map(float, re.search(r'viewBox="0 0 ([^"]+)"', source).group(1).split())
    inner = re.sub(r"^<svg[^>]+>|</svg>\s*$|<title>.*?</title>", "", source, flags=re.S)
    prefix = f"p{x}-{y}-"
    inner = inner.replace('id="', 'id="' + prefix).replace("url(#", "url(#" + prefix)
    return f'<svg x="{x}" y="{y}" width="{width}" height="{h*width/w}" viewBox="0 0 {w} {h}">{inner}</svg>'


def picture(data, x, y, size):
    encoded = base64.b64encode(data).decode()
    return f'<image href="data:image/png;base64,{encoded}" x="{x}" y="{y}" width="{size}" height="{size}"/>'


def export():
    paper = rect(0, 0, 1200, 1576, WHITE)
    paper += embed("banners/readme-light.svg", 0, 0, 1200)
    paper += rect(0, 300, 600, 396, NIGHT)
    paper += embed("logo/stacked-tagline/reverse.svg", 152, 352, 296)
    paper += rect(600, 300, 600, 396, "#F9F2F6")
    paper += picture((ROOT / "icons/app/parcel.png").read_bytes(), 688, 372, 252)
    for index, mode in enumerate(["dark", "tinted"]):
        name = f"icons/ios/AppIcon.appiconset/{mode}.png"
        cy = 372 + index * 140
        paper += f'<clipPath id="{mode}"><rect x="1000" y="{cy}" width="112" height="112" rx="26"/></clipPath>'
        paper += f'<g clip-path="url(#{mode})">{picture((ROOT / name).read_bytes(), 1000, cy, 112)}</g>'
    paper += rect(600, 696, 600, 204, BERRY)
    paper += embed("logo/horizontal/black.svg", 102, 756, 396)
    paper += embed("logo/horizontal/white.svg", 702, 756, 396)
    swatches = [("Blush", "#FFE0F0"), ("Petal", "#FF95C6"), ("Berry", BERRY),
                ("Mulberry", "#730A48"), ("Plum", NIGHT)]
    for i, (name, color) in enumerate(swatches):
        x = i * 240
        text = INK if i < 2 else WHITE
        paper += rect(x, 900, 240, 144, color)
        paper += label(name, x + 32, 960, 26, text, "Archivo", 700)
        paper += label(color, x + 32, 1004, 22, text)
    paper += label("Archivo", 64, 1148, 68, INK, "Archivo", 700)
    paper += label("Inter", 664, 1148, 64, INK, "Inter", 550)
    paper += label("Bold headings · Medium tagline", 64, 1196, 24, MUTED, "Archivo")
    paper += label("Regular body · Semibold controls", 664, 1196, 24, MUTED)
    paper += rect(64, 1248, 1072, 2, "#EDE4EA")
    paper += label("Folio", 64, 1314, 32, INK, "Archivo", 700)
    paper += label("Using the mark", 664, 1314, 32, INK, "Archivo", 700)
    for x, variant, caption in [(64, "sketch", "Sketch"), (240, "mark", "Final"), (416, "micro", "16 px at 8×")]:
        if variant == "micro":
            pixel = subprocess.check_output(["magick", "web/favicon-16.png", "-scale", "1600%", "png:-"], cwd=ROOT)
            paper += picture(pixel, x, 1354, 128)
        else:
            paper += group(folio(variant), x, 1354, 1.28, BERRY)
        paper += label(caption, x + 64, 1524, 22, MUTED, anchor=.5)
    lines = ["Leave ¼ of the mark’s height clear on", "each side. Use the small cut at 16–23 px.",
             "Keep the gap open and both pieces intact.", "Use the supplied lettering. Never stretch",
             "the logo or add a shadow to the mark."]
    for i, text in enumerate(lines):
        paper += label(text, 664, 1368 + 38 * i, 23, INK, weight=400)
    source = svg(1200, 1576, paper, title="Parcel · Berry identity guide")
    png("Parcel-Preview.png", source, 2400, 3152, True)
    save("Parcel-Brand-Guide.pdf", subprocess.check_output(
        ["rsvg-convert", "-f", "pdf", "--width", "600pt", "--height", "788pt"], input=source.encode()))
