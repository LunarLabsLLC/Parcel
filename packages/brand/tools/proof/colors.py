from art.vectors import COLORS, save


def hex_to_rgb(h):
    h = h.lstrip("#")
    return tuple(int(h[i:i+2], 16)/255 for i in (0, 2, 4))


def rgb_to_hex(rgb):
    return "#" + "".join(f"{max(0, min(255, round(c*255))):02X}" for c in rgb)


def lin(c):
    return c/12.92 if c <= 0.04045 else ((c + 0.055)/1.055)**2.4


def delin(c):
    return 12.92*c if c <= 0.0031308 else 1.055*(c**(1/2.4)) - 0.055


def luminance(h):
    r, g, b = (lin(c) for c in hex_to_rgb(h))
    return 0.2126*r + 0.7152*g + 0.0722*b


def contrast(a, b):
    la, lb = luminance(a), luminance(b)
    hi, lo = max(la, lb), min(la, lb)
    return (hi + 0.05)/(lo + 0.05)

CVD = {
    "protan": ((0.152286, 1.052583, -0.204868), (0.114503, 0.786281, 0.099216), (-0.003882, -0.048116, 1.051998)),
    "deutan": ((0.367322, 0.860646, -0.227968), (0.280085, 0.672501, 0.047413), (-0.011820, 0.042940, 0.968881)),
    "tritan": ((1.255528, -0.076749, -0.178779), (-0.078411, 0.930809, 0.147602), (0.004733, 0.691367, 0.303900)),
}


def simulate(h, kind):
    if kind == "grey":
        return rgb_to_hex((delin(luminance(h)),) * 3)
    if not kind:
        return h
    rgb = [lin(v) for v in hex_to_rgb(h)]
    return rgb_to_hex(delin(max(0, min(1, sum(a * b for a, b in zip(row, rgb))))) for row in CVD[kind])


def export():
    css = ""
    for family in ("Archivo", "Inter"):
        css += (f'@font-face {{\n  font-family: "{family}";\n  src: url("./fonts/{family}-Latin.woff2") format("woff2");\n'
                '  font-weight: 100 900;\n  font-display: swap;\n}\n\n')
    css += ':root {\n  --parcel-display: "Archivo", sans-serif;\n  --parcel-body: "Inter", system-ui, sans-serif;\n'
    for scale, name in (("palette", "berry"), ("neutral", "neutral")):
        for level, color in COLORS[scale].items():
            css += f'  --parcel-{name}-{level}: {color};\n'
    for mode in ("light", "dark"):
        if mode == "dark":
            css += '}\n\n@media (prefers-color-scheme: dark) {\n  :root {\n'
        indent = "  " if mode == "light" else "    "
        for role, color in COLORS[mode].items():
            css += f'{indent}--parcel-{role}: {color};\n'
    save("design/parcel.css", css + '  }\n}\n')
    pairs = [("ink", "canvas"), ("ink", "surface"), ("muted", "canvas"), ("muted", "surface"),
             ("link", "canvas"), ("link", "surface"), ("on-accent", "accent"), ("on-danger", "danger"),
             ("accent", "canvas"), ("accent", "surface"), ("focus", "canvas"), ("focus", "surface")]
    rows = ["# Parcel contrast", "", "Relative luminance in sRGB. Ratios use unrounded values for checks.",
            "", "| Pair | Light | Dark | Minimum |", "| --- | ---: | ---: | ---: |"]
    for front, back in pairs:
        minimum = 3 if front in ("focus", "accent") else 4.5
        values = [contrast(COLORS[m][front], COLORS[m][back]) for m in ("light", "dark")]
        assert min(values) >= minimum, (front, back, values)
        rows.append(f"| {front} on {back} | {values[0]:.2f} | {values[1]:.2f} | {minimum} |")
    rows += ["", "## Action and danger fills", "",
             "Paired swatches are listed in action then danger order. Machado matrices approximate full severity in linear RGB. "
             "The numbers compare the fills. They do not measure label contrast or predict individual perception.",
             "", "| Simulation | Light | Ratio | Dark | Ratio |", "| --- | --- | ---: | --- | ---: |"]
    for title, kind in [("Original", None), ("Protanopia", "protan"), ("Deuteranopia", "deutan"),
                        ("Tritanopia", "tritan"), ("Greyscale", "grey")]:
        row = f"| {title} |"
        for theme in ("light", "dark"):
            a, b = [simulate(COLORS[theme][k], kind) for k in ("accent", "danger")]
            row += f" {a} / {b} | {contrast(a, b):.2f} |"
        rows.append(row)
    rows += ["", "Name the action. Pair Delete with a bin icon and object name. Never rely on the fill colour alone."]
    save("design/contrast.md", "\n".join(rows) + "\n")
