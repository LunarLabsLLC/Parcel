from .vectors import ART, COLORS, INK, RAMPS, folio, gradient, group, outline, pair, save, svg

WORD = '<g fill-rule="evenodd">' + "".join(
    f'<path transform="translate({x} 0)" d="{d}"/>' for x, d in ART["wordmark"]
) + '</g>'
SKINS = {"primary": ("mark", INK, COLORS["light"]["muted"]),
         "reverse": ("reverse", "#FFFFFF", COLORS["dark"]["muted"]),
         "black": (None, "#000000", "#000000"), "white": (None, "#FFFFFF", "#FFFFFF"),
         "currentColor": (None, "currentColor", "currentColor")}


def logo(layout, skin, key="berry"):
    ramp, ink, muted = SKINS[skin]
    use_color = ramp and layout != "wordmark"
    defs = gradient(key, RAMPS[ramp]) if use_color else ""
    fill = f"url(#{key})" if use_color else ink
    tag = layout in ("tagline", "stacked-tagline")
    if layout == "mark":
        return 100, 100, group(folio(), fill=fill), defs
    if layout == "wordmark":
        return 300, 80, group(WORD, 3, 3, 1, ink), ""
    if layout.startswith("stacked"):
        w, h = 304, 300 if tag else 264
        mark = group(folio(), 56, -12, 1.92, fill)
        text = group(WORD, 5, 186, 1, ink)
        tx, ty = 5, 278
    elif tag:
        w, h = 438, 124
        mark = group(folio(), 0, 0, 1.24, fill)
        text = group(WORD, 140, 6, 1, ink)
        tx, ty = 140, 94
    elif layout == "small":
        w, h = 424, 96
        solid = COLORS["dark" if skin == "reverse" else "light"]["link"] if ramp else ink
        return w, h, group(folio("micro"), 0, 0, 6, solid) + group(WORD, 120, 10, 1, ink), ""
    else:
        w, h = 416, 88
        mark = group(folio(), 0, -6, 1, fill)
        text = group(WORD, 119, 7, 1, ink)
    if tag:
        line, (l, t, r, _), _ = outline(ART["tagline"])
        scale = 294 / (r - l)
        text += group(line, tx - l * scale, ty - t * scale, scale, muted)
    return w, h, mark + text, defs


def export():
    for layout in ("mark", "wordmark", "horizontal", "stacked", "small", "tagline", "stacked-tagline"):
        for skin in SKINS:
            w, h, body, defs = logo(layout, skin, f"folio-{layout}-{skin}")
            title = "Parcel" + (". " + ART["tagline"] if layout.endswith("tagline") else "")
            factor = 12 if layout == "mark" else 4
            file = f"logo/{layout}/{skin}"
            source = svg(w, h, body, defs, title)
            if skin == "currentColor":
                save(file + ".svg", source)
            else:
                pair(file, source, w * factor, h * factor)
    pair("logo/mark/parts", svg(100, 100, group(folio(ids=True))), 1200)
    pair("logo/mark/micro", svg(16, 16, group(folio("micro"))), 16)
