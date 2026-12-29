import json
import re
import sys
from functools import cache
from itertools import groupby
from operator import itemgetter
from pathlib import Path

import uharfbuzz as hb
from fontTools.pens.basePen import BasePen
from fontTools.svgLib.path import parse_path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "packages/brand/tools"))

from art.vectors import COLORS, face, gradient

OUT = ROOT / "docs/readme"
ICONS = json.loads(Path(__file__).with_name("icons.json").read_text())
EM, FINE = 160, 10
HEADING, BODY = ("Archivo", 700), ("Inter", 400)
SHAPES = (".route{fill:none;stroke-width:2.5;stroke-linecap:round;stroke-linejoin:round}.dots{stroke-dasharray:1 7}"
          ".dash{stroke-width:2;stroke-dasharray:5 4}.ghost{fill:none;stroke-width:2}")
TILES = {40: (8, 24), 56: (12, 32)}
LIGHT, DARK, NEUTRAL = COLORS["light"], COLORS["dark"], COLORS["neutral"]
PAINTS = {
    "ground": ("fill", "#FFF9FC", DARK["canvas"]),
    "panel": ("fill", LIGHT["canvas"], NEUTRAL["800"]),
    "tab": ("fill", COLORS["palette"]["100"], "#5E2D42"),
    "ink": ("fill", LIGHT["ink"], DARK["ink"]),
    "muted": ("fill", LIGHT["muted"], DARK["muted"]),
    "berry": ("fill", LIGHT["accent"], DARK["accent"]),
    "white": ("fill", "#FFFFFF", "#FFFFFF"),
    "route": ("stroke", NEUTRAL["400"], NEUTRAL["500"]),
    "edge": ("stroke", NEUTRAL["400"], NEUTRAL["500"]),
    "ghost": ("stroke", LIGHT["link"], DARK["link"]),
    "ring": ("stroke", "#FFF9FC", DARK["canvas"]),
}
for name, color in re.findall(r"--pc-tile-(\w+-[bf]g): (#\w+)", (ROOT / "packages/tokens/tokens.css").read_text()):
    PAINTS[name] = (*PAINTS.get(name, ("fill",)), color)[:3]


def number(value, digits=2):
    return re.sub(r"^(-?)0\.", r"\1.", f"{value:.{digits}f}".rstrip("0").rstrip(".")) if value % 1 else str(int(value))


def short(value):
    return number(value, 4)


class CompactPen(BasePen):
    def __init__(self, glyphs, scale, down):
        super().__init__(glyphs)
        self.scale, self.down, self.path, self.at, self.start, self.bend = scale, down, "", (0, 0), (0, 0), None

    def step(self, command, *points):
        x, y = self.at
        grid = [(round(px * self.scale), round(py * self.scale * self.down)) for px, py in points]
        deltas = [value for px, py in grid for value in (px - x, py - y)]
        bend, self.at = self.bend, grid[-1]
        self.bend = None
        if command == "l" and 0 in deltas:
            if not any(deltas):
                return
            command, deltas = ("h", deltas[:1]) if deltas[1] == 0 else ("v", deltas[1:])
        if command == "q":
            smooth = bend and (2 * x - bend[0], 2 * y - bend[1])
            if smooth and max(abs(smooth[0] - grid[0][0]), abs(smooth[1] - grid[0][1])) < 2:
                command, deltas, self.bend = "t", deltas[2:], smooth
            else:
                self.bend = grid[0]
        self.path += command + re.sub(r" -", "-", " ".join(map(str, deltas)))

    def _moveTo(self, point):
        self.step("m", point)
        self.start = self.at

    def _lineTo(self, point):
        self.step("l", point)

    def _qCurveToOne(self, *points):
        self.step("q", *points)

    def _curveToOne(self, *points):
        self.step("c", *points)

    def _closePath(self):
        self.path += "z"
        self.at, self.bend = self.start, None


@cache
def shape(text, font):
    glyphs, order, shaper, units = face(*font)
    buffer = hb.Buffer()
    buffer.add_str(text)
    buffer.guess_segment_properties()
    hb.shape(shaper, buffer)
    placed, cursor = [], 0
    for info, position in zip(buffer.glyph_infos, buffer.glyph_positions):
        placed.append((order[info.codepoint], round(cursor * EM / units)))
        cursor += position.x_advance
    return placed, cursor / units


@cache
def letter(glyph, font):
    glyphs, _, _, units = face(*font)
    pen = CompactPen(glyphs, EM / units, -1)
    glyphs[glyph].draw(pen)
    return pen.path


@cache
def symbol(name):
    markup = ""
    for opacity, paths in groupby(ICONS[name], itemgetter(0)):
        pen = CompactPen(None, FINE, 1)
        for _, path in paths:
            parse_path(path, pen)
        markup += f'<path d="{pen.path}"' + (f' opacity="{short(opacity)}"' if opacity < 1 else "") + "/>"
    return f'<g id="i-{name}">{markup}</g>'


def fill(text, size, width):
    lines = [""]
    for word in text.split():
        longer = f"{lines[-1]} {word}".strip()
        if shape(longer, BODY)[1] * size > width:
            lines.append(word)
        else:
            lines[-1] = longer
    return lines


def wrap(text, size, width):
    lines = fill(text, size, width)
    while len(narrower := fill(text, size, width := width - 4)) == len(lines):
        lines = narrower
    return lines


class Drawing:
    def __init__(self, width, height, title, mode):
        self.width, self.height, self.title, self.mode = width, height, title, mode
        self.body, self.defs, self.rules, self.night, self.motion = [], [], [], [], []
        self.letters, self.icons, self.used = {}, set(), set()

    def add(self, *markup):
        self.body.extend(markup)

    def paint(self, classes):
        self.used.update(PAINTS.keys() & classes.split())
        return f'class="{classes}"'

    def box(self, x, y, width, height, classes, radius=0):
        return (f'<rect {self.paint(classes)} x="{number(x)}" y="{number(y)}" width="{number(width)}" height="{number(height)}"'
                + (f' rx="{number(radius)}"' if radius else "") + "/>")

    def text(self, text, x, y, size, role="ink", font=BODY, width=None):
        placed, length = shape(text, font)
        if width and length * size > width:
            raise ValueError(f"{text!r} is {length * size:.0f} wide, {width} fit")
        uses = ""
        for glyph, offset in placed:
            path = letter(glyph, font)
            if path:
                key = self.letters.setdefault((glyph, font), (self.code(len(self.letters)), path))[0]
                uses += f'<use href="#{key}"' + (f' x="{offset}"' if offset else "") + "/>"
        return (f'<g {self.paint(role)} transform="translate({number(x)} {number(y)}) '
                f'scale({short(size / EM)})">{uses}</g>')

    def lines(self, text, x, y, size, leading, width):
        return "".join(self.text(line, x, y + i * leading, size, "muted") for i, line in enumerate(wrap(text, size, width)))

    @staticmethod
    def code(index):
        alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
        return alphabet[index] if index < 52 else alphabet[index // 52 - 1] + alphabet[index % 52]

    def ramp(self, key, light, dark, coords=(35, 2, 65, 96)):
        self.defs.append(gradient(key, dark if self.mode == "dark" else light, coords))
        if self.mode == "auto" and light != dark:
            self.night += [f"#{key} stop:nth-child({i}){{stop-color:{color}}}" for i, color in enumerate(dark, 1)]

    def icon(self, name, x, y, size, role):
        self.icons.add(name)
        return f'<use {self.paint(role)} href="#i-{name}" transform="translate({number(x)} {number(y)}) scale({short(size / 24 / FINE)})"/>'

    def tile(self, x, y, icon, color, size=56):
        radius, glyph = TILES[size]
        inset = (size - glyph) / 2
        plate = (self.box(x, y, size, size, f"{color}-bg", radius) if color
                 else self.box(x + 1, y + 1, size - 2, size - 2, "ground dash edge", radius - 1))
        return plate + self.icon(icon, x + inset, y + inset, glyph, f"{color}-fg" if color else "muted")

    def lit(self, x, y, icon, color, size):
        radius, glyph = TILES[size]
        inset = (size - glyph) / 2
        if not color:
            return self.box(x + 1, y + 1, size - 2, size - 2, "ghost dash", radius - 1)
        return self.box(x, y, size, size, "berry", radius) + self.icon(icon, x + inset, y + inset, glyph, "white")

    def route(self, path, dotted=False):
        return f'<path {self.paint("route dots" if dotted else "route")} d="{path}"/>'

    def chevron(self, x, y, turn=0):
        return f'<path {self.paint("route")} d="M-3-5 2 0-3 5" transform="translate({number(x)} {number(y)}) rotate({turn})"/>'

    def colours(self, index, changed=False):
        return "".join(f".{role}{{{prop}:{values[index]}}}" for role, (prop, *values) in PAINTS.items()
                       if role in self.used and not (changed and values[0] == values[1]))

    def css(self):
        base = self.colours(self.mode == "dark")
        if self.mode == "auto":
            base += "@media (prefers-color-scheme:dark){" + self.colours(1, True) + "".join(self.night) + "}"
        if self.motion:
            self.rules.append("@media (prefers-reduced-motion:no-preference){" + "".join(self.motion) + "}")
        return SHAPES + base + "".join(self.rules)

    def svg(self):
        icons = "".join(symbol(name) for name in sorted(self.icons))
        letters = "".join(f'<path id="{key}" d="{path}"/>' for key, path in self.letters.values())
        return (f'<svg xmlns="http://www.w3.org/2000/svg" width="{self.width}" height="{self.height}" '
                f'viewBox="0 0 {self.width} {self.height}" role="img"><title>{self.title}</title><style>{self.css()}</style>'
                f'<defs>{"".join(self.defs)}{icons}{letters}</defs>{"".join(self.body)}</svg>\n')

    def save(self, name, limit):
        path = OUT / f"{name}.svg"
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(self.svg())
        size = path.stat().st_size
        if size > limit:
            raise ValueError(f"{name}.svg has {size} bytes, {limit} are allowed")
        print(f"{size:6} {path.relative_to(ROOT)}")
