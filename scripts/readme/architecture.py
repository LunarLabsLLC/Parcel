from kit import HEADING, Drawing

from art.vectors import RAMPS, folio, group

CLIENTS = (
    ("Browser", "The web app", "monitor", "rose"),
    ("Scripts, CI", "REST API with a key", "code", "rose"),
    ("parcel CLI", "Planned", "command", None),
    ("S3 clients", "AWS CLI, rclone, restic", "folder-cloud", "rose"),
    ("Visitors", "Share links, public files", "people", "coral"),
    ("parcel-edge", "Planned: a cache near visitors", "global", None),
)
ORIGINS = (("App origin", 0, 3), ("S3 origin", 3, 4), ("Content origin", 4, 6))
MODULES = ("Accounts, keys", "Organizations, roles", "Audit log", "Buckets, objects", "Links, signed URLs", "Scans, moderation")
LATER = ("Planned: registries", "Planned: releases", "Planned: CDN zones")
STORES = (
    ("PostgreSQL", "Everything except the file content.", "data-2", "green"),
    ("Storage", "File content, on a disk or in S3.", "driver", "blue"),
    ("ClamAV", "Optional: checks files for malware.", "scan", "amber"),
    ("Valkey", "Planned: shares limits between servers.", "flash", None),
)
TITLE = "Architecture of Parcel"
WAVE = ["#730A48", "#A20D56", "#C71E6E", "#EA3884"]


def link(art, x, top, bottom, planned):
    path = f"M{x} {top + 10}V{bottom - 6}" if planned else f"M{x} {top}V{bottom}"
    return art.route(path, planned) + art.chevron(x, (top + bottom) / 2 + 1, 90)


def tab(art, left, right, top, bottom, foot=0):
    return (f'<path {art.paint("tab")} d="M{left} {bottom - foot}V{top + 12}Q{left} {top} {left + 12} {top}H{right - 14}L{right} {top + 14}'
            f'V{bottom - foot}Q{right} {bottom} {right - foot} {bottom}H{left + foot}Q{left} {bottom} {left} {bottom - foot}Z"/>')


def server(art, left, right, top, bottom, corner=0):
    span = right - left
    a, b, c, d, e, f = (round(left + span * part) for part in (.0875, .2, .3625, .75, .87, .95))
    art.ramp("wave", WAVE, WAVE, (left, top + 60, right, top))
    upper = (f"M{left} {top + corner}Q{left} {top} {left + corner} {top}H{right}C{f} {top + 26} {e} {top + 36} {d} {top + 36}H{c}"
             f"C{b} {top + 36} {a} {top + 44} {left} {top + 62}Z")
    lower = (f"M{left} {top + 73}C{a} {top + 55} {b} {top + 47} {c} {top + 47}H{d}C{e + 8} {top + 47} {f + 6} {top + 38} {right} {top + 11}"
             f"V{bottom - 20}Q{right} {bottom} {right - 20} {bottom}H{left + 20}Q{left} {bottom} {left} {bottom - 20}Z")
    return (f'<path fill="url(#wave)" d="{upper}"/><path {art.paint("panel")} d="{lower}"/>' + art.icon("shield-tick", left + 22, top + 7, 24, "white")
            + art.text("Every request is checked first", left + 56, top + 25, 16, "white", HEADING))


def name(art, x, y):
    art.ramp("mark", RAMPS["mark"], RAMPS["reverse"])
    return (group(folio(), x, y, .46, "url(#mark)") + art.text("parcel-server", x + 58, y + 25, 21, "ink", HEADING)
            + art.text("One Go program", x + 58, y + 46, 14, "muted"))


def modules(art, x, y, columns, pitch, leading, size):
    return "".join(art.box(x + i % columns * pitch, y - 9 + i // columns * leading, 8, 8, "berry" if item in MODULES else "ghost", 2)
                   + art.text(item, x + 18 + i % columns * pitch, y + i // columns * leading, size, "ink" if item in MODULES else "muted", width=pitch - 24)
                   for i, item in enumerate(MODULES + LATER))


def wide(mode):
    art = Drawing(880, 688, TITLE, mode)
    art.add(art.box(0, 0, 880, 688, "ground", 20))
    for i, (title, line, icon, color) in enumerate(CLIENTS):
        x = 40 + i * 134
        art.add(art.text(title, x, 56, 17, "ink", HEADING), art.lines(line, x, 78, 14, 18, 122),
                link(art, x + 28, 170, 224, not color), art.tile(x, 114, icon, color))
    art.add(art.route("M642 142H700", True), art.chevron(672, 142))
    for title, first, last in ORIGINS:
        left, right = 40 + first * 134, 28 + last * 134 if last < 6 else 840
        art.add(tab(art, left, right, 224, 266), art.text(title, left + 22, 251, 16, "ink", HEADING))
    art.add(server(art, 40, 840, 266, 470), name(art, 62, 350), modules(art, 300, 372, 3, 182, 33, 14.5))
    for i, (title, line, icon, color) in enumerate(STORES):
        x = 40 + i * 210
        art.add(link(art, x + 28, 470, 522, not color), art.tile(x, 522, icon, color),
                art.text(title, x, 608, 19, "ink", HEADING), art.lines(line, x, 631, 14, 19, 180))
    return art


def row(art, y, title, line, icon, color):
    return (art.tile(24, y, icon, color, 40) + art.text(title, 80, y + 15, 18, "ink", HEADING)
            + art.lines(line, 80, y + 36, 15, 20, 296))


def phone():
    art = Drawing(400, 1160, TITLE, "auto")
    art.add(art.box(0, 0, 400, 1160, "ground", 16))
    y = 24
    for title, first, last in ORIGINS:
        art.add(tab(art, 24, 376, y, y + 34, 10), art.text(title, 38, y + 23, 16, "ink", HEADING))
        y += 48
        for client in CLIENTS[first:last]:
            art.add(row(art, y, *client))
            y += 54
        y += 10
    art.add(link(art, 44, y - 8, y + 36, False), server(art, 24, 376, y + 36, y + 340, 12), name(art, 42, y + 120), modules(art, 42, y + 204, 2, 167, 28, 14.5))
    y += 340
    art.add(link(art, 44, y, y + 44, False))
    for i, store in enumerate(STORES):
        art.add(row(art, y + 44 + i * 58, *store))
    return art


def draw():
    for mode in ("light", "dark"):
        wide(mode).save(f"architecture/{mode}", 40_000)
    phone().save("architecture/phone", 40_000)
