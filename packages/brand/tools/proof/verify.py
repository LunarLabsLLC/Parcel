import json
import re
import struct
import subprocess
import xml.etree.ElementTree as ET

from art.icons import ICNS, ICO
from art.vectors import ROOT, SIZES


def check_pngs():
    paths = sorted(SIZES)
    rows = subprocess.check_output(
        ["magick", "identify", "-format", "%w %h %[channels] %[opaque]\n", *paths], cwd=ROOT, text=True)
    for path, row in zip(paths, rows.splitlines(), strict=True):
        w, h, channels, *_, opaque = row.split()
        width, height, flat = SIZES[path]
        assert (int(w), int(h)) == (width, height), (path, row)
        assert (opaque.lower() == "true") == flat, (path, row)
        assert channels.endswith("a") != flat, (path, row)
    for name in ("web/favicon-16.png", "logo/mark/micro.png"):
        pixels = subprocess.check_output(["magick", name, "-alpha", "extract", "-depth", "8", "gray:-"], cwd=ROOT)
        for x in range(16):
            column = pixels[x::16]
            solid = [p >= 128 for p in column]
            assert sum(v and not solid[i - 1] for i, v in enumerate(solid)) == 2, (name, x)


def check_icons():
    for file, expected in [("web/favicon.ico", [16, 32, 48]), ("icons/windows/Parcel.ico", ICO)]:
        data = (ROOT / file).read_bytes()
        assert struct.unpack_from("<HHH", data) == (0, 1, len(expected))
        for i, size in enumerate(expected):
            w, h, *_, length, start = struct.unpack_from("<BBBBHHII", data, 6 + 16 * i)
            assert start + length <= len(data) and (w or 256, h or 256) == (size, size)
            assert struct.unpack_from(">II", data, start + 16) == (size, size)
    data = (ROOT / "icons/macos/Parcel.icns").read_bytes()
    assert struct.unpack_from(">4sI", data) == (b"icns", len(data))
    start = 8
    for code, size in ICNS:
        kind, length = struct.unpack_from(">4sI", data, start)
        assert kind.decode() == code and struct.unpack_from(">II", data, start + 24) == (size, size)
        start += length
    assert start == len(data)


def check():
    check_pngs()
    check_icons()
    files = list(ROOT.rglob("*.svg"))
    for file in files:
        source = file.read_text()
        tree = ET.fromstring(source)
        ids = [n.attrib["id"] for n in tree.iter() if "id" in n.attrib]
        assert len(ids) == len(set(ids)) and set(re.findall(r"url\(#(.+?)\)", source)) <= set(ids), file
        assert tree.find(".//{*}text") is None and tree.find(".//{*}image") is None, file
    for file in ROOT.rglob("*.xml"):
        ET.parse(file)
    for file in ROOT.rglob("*.json"):
        json.loads(file.read_text())
    for file in ROOT.rglob("*.md"):
        for link in re.findall(r"\]\(([^)]+)\)", file.read_text()):
            assert (file.parent / link).exists(), (file, link)
    print(f"Verified {len(files)} SVGs, {len(SIZES)} PNGs, both ICOs, ICNS, XML, JSON and local links.")
