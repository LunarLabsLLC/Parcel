import json
import struct

from .vectors import COLORS, RAMPS, folio, gradient, group, pair, png, raster, rect, save, svg

SQUIRCLE = "M350.17 0L673.83 0C774.66 0 825.08 0 879.34 17.16C938.6 38.73 985.27 85.4 1006.84 144.66C1024 198.92 1024 249.34 1024 350.17L1024 673.83C1024 774.66 1024 825.08 1006.84 879.34C985.27 938.6 938.6 985.27 879.34 1006.84C825.08 1024 774.66 1024 673.83 1024L350.17 1024C249.34 1024 198.92 1024 144.66 1006.84C85.4 985.27 38.73 938.6 17.16 879.34C0 825.08 0 774.66 0 673.83L0 350.17C0 249.34 0 198.92 17.16 144.66C38.73 85.4 85.4 38.73 144.66 17.16C198.92 0 249.34 0 350.17 0Z"
ICNS = [("icp4", 16), ("icp5", 32), ("ic07", 128), ("ic08", 256), ("ic09", 512), ("ic10", 1024),
        ("ic11", 32), ("ic12", 64), ("ic13", 256), ("ic14", 512)]
ICO = [16, 20, 24, 32, 40, 48, 64, 128, 256]
TILE = gradient("tile", RAMPS["tile"], (358.4, 0, 614.4, 1024))
WHITE = gradient("face", ["#FFFFFF", "#FFFFFF", "#FFE0F0"], (35, 7, 50, 93), [0, .5, 1])
SHADOWS = [("soft", 18, 20), ("lift", 7, 7)]


def tile(mode="app", micro=False):
    rounded = mode in ("app", "mac")
    tint = mode == "tinted"
    dark = mode == "dark"
    defs = TILE
    if tint or dark:
        colors = ["#484848", "#222222"] if tint else ["#563249", "#281B2D"]
        defs = gradient("tile", colors, (0, 0, 0, 1024), [0, 1])
    surface = f'<path d="{SQUIRCLE}" fill="url(#tile)"/>' if rounded else rect(0, 0, 1024, 1024, "url(#tile)")
    if micro:
        body = surface + group(folio("micro"), 128, 112, 48, "#FFFFFF")
    else:
        if dark:
            defs += gradient("face", RAMPS["reverse"])
        elif tint:
            defs += gradient("face", ["#FFFFFF", "#C9C9C9"], (35, 7, 50, 93), [0, 1])
        else:
            defs += WHITE
        scale = 6.25 if mode == "maskable" else 7.2
        x, y = 512 - 50 * scale, 512 - 50.5 * scale
        body = surface
        for name, sigma, offset in SHADOWS:
            defs += (f'<filter id="{name}" x="-30%" y="-30%" width="160%" height="160%">'
                     f'<feGaussianBlur stdDeviation="{sigma}"/></filter>')
            shadow = "#000000" if tint else "#4D0029"
            body += f'<g filter="url(#{name})" opacity=".28">{group(folio(), x, y + offset, scale, shadow)}</g>'
        body += group(folio(), x, y, scale, "url(#face)")
    if mode == "mac":
        if not micro:
            defs += '<filter id="base" x="-25%" y="-25%" width="150%" height="150%"><feGaussianBlur stdDeviation="16"/></filter>'
            body = f'<path d="{SQUIRCLE}" transform="translate(0 16)" filter="url(#base)" fill="#38142A" opacity=".32"/>' + body
        body = group(body, 100, 100, 824 / 1024)
    return svg(1024, 1024, body, defs, f"Parcel · {mode}")


def ico(filename, frames):
    header = struct.pack("<HHH", 0, 1, len(frames))
    offset = 6 + len(frames) * 16
    for size, data in frames:
        header += struct.pack("<BBBBHHII", size % 256, size % 256, 0, 0, 1, 32, len(data), offset)
        offset += len(data)
    save(filename, header + b"".join(data for _, data in frames))


def web():
    accent, night = COLORS["light"]["link"], COLORS["dark"]["link"]
    style = f'<style>@media (prefers-color-scheme:dark){{path{{fill:{night}}}}}</style>'
    mark = svg(16, 16, group(folio("micro"), fill=accent))
    save("web/favicon.svg", mark.replace("<g ", style + "<g "))
    sizes = [16, 32, 48]
    frames = [(s, png(f"web/favicon-{s}.png", mark, s).read_bytes()) for s in sizes]
    ico("web/favicon.ico", frames)
    png("web/apple-touch-icon.png", tile("light"), 180, opaque=True)
    manifest = []
    for purpose in ("any", "maskable"):
        source = tile("maskable" if purpose == "maskable" else "app")
        for size in (192, 512):
            name = f"icon-{'maskable-' if purpose == 'maskable' else ''}{size}.png"
            png(f"web/{name}", source, size, opaque=purpose == "maskable")
            manifest.append({"src": name, "sizes": f"{size}x{size}", "type": "image/png", "purpose": purpose})
    save("web/icon-maskable.svg", tile("maskable"))
    save("web/manifest-icons.json", json.dumps({"icons": manifest}, indent=2) + "\n")


def apple():
    images = []
    for mode in ("light", "dark", "tinted"):
        source = tile(mode)
        save(f"icons/ios/{mode}.svg", source)
        png(f"icons/ios/AppIcon.appiconset/{mode}.png", source, 1024, opaque=True)
        image = {"filename": f"{mode}.png", "idiom": "universal", "platform": "ios", "size": "1024x1024"}
        if mode != "light":
            image["appearances"] = [{"appearance": "luminosity", "value": mode}]
        images.append(image)
    catalog = {"images": images, "info": {"author": "xcode", "version": 1}}
    save("icons/ios/AppIcon.appiconset/Contents.json", json.dumps(catalog, indent=2) + "\n")
    pair("icons/macos/parcel", tile("mac"), 1024)
    entries = []
    for code, size in ICNS:
        data = raster(tile("mac", size <= 32), size)
        entries.append(code.encode() + struct.pack(">I", len(data) + 8) + data)
    body = b"".join(entries)
    save("icons/macos/Parcel.icns", b"icns" + struct.pack(">I", len(body) + 8) + body)


def android():
    layers = {
        "background": svg(108, 108, rect(0, 0, 108, 108, "url(#tile)"),
                          gradient("tile", RAMPS["tile"], (43, 18, 61, 90))),
        "foreground": svg(108, 108, group(folio(), 29, 28.75, .5, "url(#face)"), WHITE),
        "monochrome": svg(108, 108, group(folio(), 29, 28.75, .5, "#000000"))
    }
    folder = "icons/android"
    for name, source in layers.items():
        save(f"{folder}/{name}.svg", source)
    parts = "".join(f'  <{k} android:drawable="@mipmap/ic_launcher_{k}"/>\n' for k in layers)
    save(f"{folder}/res/mipmap-anydpi-v26/ic_launcher.xml",
         '<adaptive-icon xmlns:android="http://schemas.android.com/apk/res/android">\n' + parts + '</adaptive-icon>\n')
    for label, size in zip(("mdpi", "hdpi", "xhdpi", "xxhdpi", "xxxhdpi"), (108, 162, 216, 324, 432)):
        path = f"{folder}/res/mipmap-{label}/ic_launcher"
        for name, source in layers.items():
            png(f"{path}_{name}.png", source, size, opaque=name == "background")
        png(path + ".png", tile(), size * 4 // 9)


def export():
    pair("icons/app/parcel", tile(), 1024)
    ico("icons/windows/Parcel.ico", [(s, raster(tile(micro=s <= 32), s)) for s in ICO])
    for size in (16, 22, 24, 32, 48, 64, 128, 256, 512):
        png(f"icons/linux/hicolor/{size}x{size}/apps/parcel.png", tile(micro=size <= 32), size)
    save("icons/linux/hicolor/scalable/apps/parcel.svg", tile())
    pair("icons/toolbar/parcel", svg(20, 20, group(folio("micro"), 2, 2)), 20)
    for name, color in (("light", "#241B28"), ("dark", "#FFFFFF")):
        pair(f"icons/tray/{name}", svg(16, 16, group(folio("micro"), fill=color)), 16)
    web()
    apple()
    android()
