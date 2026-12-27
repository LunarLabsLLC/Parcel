from .logos import logo
from .vectors import ART, INK, NIGHT, gradient, group, label, pair, rect, svg

FOLDS = (
    ("M0 378C268 361 224 94 468 94H572Q678 94 748 0V456H0Z", ["#730A48", "#BA1D64", "#F9589D", "#FFA8CC"]),
    ("M28 400C230 400 285 206 435 206H505C621 206 694 127 748 54V456H28Z", ["#5A073C", "#A20D56", "#E12879", "#FF77AE"]),
    ("M125 438C333 421 292 276 515 276H536Q668 276 748 164V456H125Z", ["#FFAFD2", "#F9589D", "#AB125B", "#670D41"]),
    ("M210 456C343 402 406 333 565 333Q685 333 748 253V456Z", ["#F9589D", "#B11460", "#800641", "#43082F"]),
)


def fold(key, transform):
    shapes, defs = "", ""
    for i, (path, colors) in enumerate(FOLDS):
        name = f"{key}{i}"
        defs += gradient(name, colors, (295, 410, 621, 95))
        shapes += f'<path d="{path}" fill="url(#{name})"/>'
    return f'<g transform="{transform}">{shapes}</g>', defs


def banner(w, h, dark, wide):
    art = rect(0, 0, w, h, NIGHT if dark else "#FFF9FC")
    defs = ""
    if wide:
        body, extra = fold("edge", "translate(440 -64) scale(1.21 1.08)")
        art += body
        defs += extra
        x, y, scale = 88, 84, 1.1
    else:
        for key, transform in [("top", "translate(551 255) rotate(180) scale(.8)"),
                               ("bottom", f"translate({w - 551} {h - 246}) scale(.8)")]:
            body, extra = fold(key, transform)
            art += body
            defs += extra
        scale = w / 812
        x, y = (w - scale * 416) / 2, h / 2 - 76 * scale
    _, _, lockup, extra = logo("horizontal", "reverse" if dark else "primary")
    art += group(lockup, x, y, scale)
    ink = "#FFFAFC" if dark else INK
    art += label(ART["tagline"], x + (3 if wide else 208) * scale, y + scale * 135,
                 scale * 24, ink, "Archivo", 500, 0 if wide else .5)
    return svg(w, h, art, defs + extra, "Parcel. " + ART["tagline"])


def export():
    for name, w, h, dark in [("readme-light", 1280, 320, False), ("readme-dark", 1280, 320, True),
                              ("social", 1280, 640, True), ("og", 1200, 630, False)]:
        pair("banners/" + name, banner(w, h, dark, h == 320), w, h, True)
