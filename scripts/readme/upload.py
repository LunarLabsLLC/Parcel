from math import dist

from kit import HEADING, Drawing

STEPS = (
    ("Upload", "From the web app, the API or an S3 client.", "export-arrow", "rose"),
    ("Check", "Permission first, then file size and type.", "shield-tick", "neutral"),
    ("Reserve", "Each part of a large file holds its room in the quota.", "percentage-square", "green"),
    ("Write", "To a disk or to S3, with a SHA-256 checksum.", "driver", "blue"),
    ("Publish", "Object, quota and audit event in one transaction.", "data-2", "green"),
    ("Scan", "With a scanner set up, links wait for the result.", "scan", "amber"),
    ("Deliver", "By public URL, signed URL or share link.", "link-2", "coral"),
    ("Edge", "Planned: a cache close to your visitors.", "global", None),
)
TITLE = "How a file moves through Parcel, from upload to delivery"
CYCLE, ROUNDS, DWELL, HOP, SWEEP = 12, 15, 0.8, 0.5, 1.1
GLIDE = "cubic-bezier(.65,0,.35,1)"


def point(curve, t):
    a, b, c, d = curve
    u = 1 - t
    return tuple(u**3 * a[i] + 3 * u * u * t * b[i] + 3 * u * t * t * c[i] + t**3 * d[i] for i in (0, 1))


def trace(curves, count):
    dense = [point(curve, i / 60) for curve in curves for i in range(61)]
    lengths = [0]
    for a, b in zip(dense, dense[1:]):
        lengths.append(lengths[-1] + dist(a, b))
    marks = []
    for i in range(1, count):
        t = i / count
        eased = 4 * t**3 if t < 0.5 else 1 - (2 - 2 * t) ** 3 / 2
        marks.append((t, next(p for p, length in zip(dense, lengths) if length >= eased * lengths[-1])))
    return marks


def percent(seconds):
    return f"{seconds / CYCLE * 100:.4g}%"


def place(x, y):
    return f"transform:translate({x:.4g}px,{y:.4g}px)"


def animate(art, centers, sweep):
    arrivals = [0]
    for i in range(7):
        arrivals.append(arrivals[-1] + DWELL + (SWEEP if sweep and i == 3 else HOP))
    route = ""
    for i, (time, center) in enumerate(zip(arrivals[:7], centers)):
        leave = time + DWELL
        if i < 6:
            route += f"{percent(time)}{{{place(*center)}}}" if i else ""
            route += f"{percent(leave) if i else '0%,' + percent(leave)}{{{place(*center)};animation-timing-function:{'linear' if sweep and i == 3 else GLIDE}}}"
        else:
            route += f"{percent(time)}{{{place(*center)};opacity:1}}{percent(time + 0.01)},to{{{place(*center)};opacity:0}}"
        if sweep and i == 3:
            route += "".join(f"{percent(leave + t * SWEEP)}{{{place(*p)}}}" for t, p in trace(sweep, 16))
    leave, arrive = arrivals[6] + DWELL, arrivals[7]
    art.rules.append(".packet,.lit{opacity:0}")
    art.motion += [
        f".packet{{opacity:1;animation:route {CYCLE}s {ROUNDS} both}}.later{{animation-name:later}}",
        f".lit{{animation:lit {CYCLE}s {ROUNDS} both}}",
        "".join(f".s{i}{{animation-delay:{time:g}s}}" for i, time in enumerate(arrivals) if i),
        f"@keyframes route{{{route}}}",
        f"@keyframes later{{0%,{percent(leave)}{{{place(*centers[6])};opacity:1;animation-timing-function:{GLIDE}}}"
        f"{percent(arrive)}{{{place(*centers[7])};opacity:1}}{percent(arrive + 0.01)},to{{{place(*centers[7])};opacity:0}}}}",
        f"@keyframes lit{{0%,{percent(1.05)},to{{opacity:0}}{percent(0.15)},{percent(DWELL)}{{opacity:1}}}}",
    ]


def parcels(art, corners, size):
    ghost = art.box(-7, -7, 14, 14, "ground ghost packet later", 4)
    packet = art.box(-8.5, -8.5, 17, 17, "berry ring packet", 5)
    tiles = "".join(art.tile(x, y, icon, color, size) + f'<g class="lit s{i}">{art.lit(x, y, icon, color, size)}</g>'
                    for i, ((x, y), (*_, icon, color)) in enumerate(zip(corners, STEPS)))
    return ghost + packet + tiles


def wide(mode):
    art = Drawing(880, 448, TITLE, mode)
    columns = [40, 250, 460, 670]
    corners = [(x, 120) for x in columns] + [(x, 276) for x in columns]
    centers = [(x + 28, y + 28) for x, y in corners]
    sweep = [((698, 148), (698, 158), (698, 168), (698, 176)), ((698, 176), (690, 212), (622, 224), (520, 226)),
             ((520, 226), (440, 227.5), (360, 224.5), (270, 226)), ((270, 226), (150, 228), (74, 240), (68, 276)),
             ((68, 276), (68, 285), (68, 295), (68, 304))]
    curve = "".join("C" + " ".join(f"{x:g} {y:g}" for x, y in curve[1:]) for curve in sweep)
    art.add(art.box(0, 0, 880, 448, "ground", 20), art.route(f"M68 148H698{curve}H488"), art.route("M520 304H666", True),
            *(art.chevron(x, y) for y in (148, 304) for x in (173, 383, 593)), art.chevron(384, 225.9, 180), parcels(art, corners, 56))
    for i, (name, line, *_) in enumerate(STEPS):
        x, y = columns[i % 4], 58 if i < 4 else 362
        art.add(art.text(name, x, y, 19, "ink", HEADING), art.lines(line, x, y + 23, 14, 19, 180))
    animate(art, centers, sweep)
    return art


def phone():
    art = Drawing(400, 712, TITLE, "auto")
    corners = [(24, 28 + i * 88) for i in range(8)]
    centers = [(x + 20, y + 20) for x, y in corners]
    art.add(art.box(0, 0, 400, 712, "ground", 16), art.route(f"M44 48V{centers[6][1]}"), art.route(f"M44 {centers[6][1] + 26}V{centers[7][1] - 24}", True),
            *(art.chevron(44, y + 45, 90) for _, y in centers[:7]), parcels(art, corners, 40))
    for (_, y), (name, line, *_) in zip(corners, STEPS):
        art.add(art.text(name, 88, y + 14, 19, "ink", HEADING), art.lines(line, 88, y + 37, 15, 20, 288))
    animate(art, centers, None)
    return art


def draw():
    for mode in ("light", "dark"):
        wide(mode).save(f"upload/{mode}", 40_000)
    phone().save("upload/phone", 40_000)
