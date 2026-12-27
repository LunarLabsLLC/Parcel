import json
import subprocess
from functools import cache
from pathlib import Path

import uharfbuzz as hb
from fontTools.pens.boundsPen import BoundsPen
from fontTools.pens.svgPathPen import SVGPathPen
from fontTools.pens.transformPen import TransformPen
from fontTools.ttLib import TTFont

ROOT = Path(__file__).resolve().parents[2]
ART = json.loads(Path(__file__).with_name("folio.json").read_text())
COLORS = json.loads((ROOT / "design/colors.json").read_text())
RAMPS = COLORS["gradients"]
INK = COLORS["light"]["ink"]
NIGHT = COLORS["dark"]["canvas"]
SIZES = {}


def save(name, data):
    path = ROOT / name
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(data if isinstance(data, bytes) else data.encode())
    return path


def svg(width, height, body, defs="", title="Parcel"):
    return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" role="img">'
            f'<title>{title}</title>' + (f'<defs>{defs}</defs>' if defs else "") + body + '</svg>\n')


def gradient(key, colors, coords=(35, 2, 65, 96), stops=None):
    x1, y1, x2, y2 = coords
    entries = "".join(f'<stop offset="{u}" stop-color="{c}"/>' for u, c in zip(stops or RAMPS["offsets"], colors, strict=True))
    return (f'<linearGradient id="{key}" gradientUnits="userSpaceOnUse" x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}">'
            f'{entries}</linearGradient>')


def group(body, x=0, y=0, scale=1, fill="currentColor"):
    return f'<g transform="translate({x:g} {y:g}) scale({scale:.8g})" fill="{fill}">{body}</g>'


def rect(x, y, w, h, color, radius=0):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{radius}" fill="{color}"/>'


def folio(shape="mark", ids=False):
    return "".join(f'<path{key if ids else ""} d="{d}"/>' for key, d in
                   zip((' id="tab"', ' id="pocket"'), ART[shape], strict=True))


def raster(source, width, opaque=False):
    png = subprocess.check_output(["rsvg-convert", "-w", str(width)], input=source.encode())
    if opaque:
        png = subprocess.check_output(["magick", "png:-", "-alpha", "off", "-strip",
                                       "-define", "png:exclude-chunks=date,time", "png24:-"], input=png)
    return png


def png(name, source, width, height=None, opaque=False):
    SIZES[name] = (width, height or width, opaque)
    return save(name, raster(source, width, opaque))


def pair(name, source, width, height=None, opaque=False):
    save(f"{name}.svg", source)
    return png(f"{name}.png", source, width, height, opaque)


@cache
def face(family, weight):
    path = ROOT / f"design/fonts/{family}-Latin.ttf"
    font = TTFont(path)
    loc = {"wght": weight}
    shaper = hb.Font(hb.Face(path.read_bytes()))
    shaper.set_variations(loc)
    return font.getGlyphSet(location=loc), font.getGlyphOrder(), shaper, font["head"].unitsPerEm


@cache
def outline(text, family="Archivo", weight=500):
    glyphs, order, shaper, units = face(family, weight)
    buf = hb.Buffer()
    buf.add_str(text)
    buf.guess_segment_properties()
    hb.shape(shaper, buf)
    pen = SVGPathPen(glyphs, ntos=lambda v: f"{v:.2f}".rstrip("0").rstrip("."))
    bounds = BoundsPen(glyphs)
    cursor = 0
    for info, pos in zip(buf.glyph_infos, buf.glyph_positions):
        matrix = (1, 0, 0, -1, cursor + pos.x_offset, -pos.y_offset)
        for target in (pen, bounds):
            glyphs[order[info.codepoint]].draw(TransformPen(target, matrix))
        cursor += pos.x_advance
    return f'<path d="{pen.getCommands()}"/>', bounds.bounds, units


def label(text, x, y, size, color=INK, family="Inter", weight=500, anchor=0):
    letters, (l, _, r, _), units = outline(text, family, weight)
    scale = size / units
    return group(letters, x - (l + (r - l) * anchor) * scale, y, scale, color)
