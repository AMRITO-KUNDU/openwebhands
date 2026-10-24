#!/usr/bin/env python3
"""Draw assets/benchmark.svg in the site's palette.

    python3 scripts/make-benchmark-chart.py

White ground, black text, one orange accent — the same palette as docs/style.css. The
first version was dark teal because that was the site's palette at the time; when the
site moved to white and orange, the chart was the last thing still wearing the old
colours, which made the README and the site look like two different products.

Hand-written SVG, no plotting library: a committed SVG made of rects and text nodes
renders everywhere and needs no build step. GitHub's sanitiser strips <script>,
<animate>, <foreignObject> and <filter> from an embedded SVG, so there are none.

The numbers are pasted from the benchmark, not recomputed — a chart that quietly
regenerates its own inputs can drift from the run it describes.
"""
import os

W, H = 1240, 726
BG = "#ffffff"
CARD = "#ffffff"
BORDER = "#e8e8e8"
INK = "#000000"
MUTED = "#3f3f3f"
FAINT = "#8a8a8a"
ACCENT = "#ED4304"
GRID = "#f0f0f0"

SANS = "ui-sans-serif,-apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif"
MONO = "ui-monospace,SFMono-Regular,Menlo,Consolas,monospace"

# A greyscale ramp plus the one accent. Five series have to be told apart in a
# two-colour design, so the ramp does the work and the accent marks ours.
SERIES = [
    ("OpenWebHands", ACCENT),
    ("browser-use", "#1a1a1a"),
    ("public-browser", "#6b6b6b"),
    ("Chrome DevTools MCP", "#9a9a9a"),
    ("Playwright MCP", "#c4c4c4"),
]

SITES = [
    ("google.com", [1849, 1140, 2832, 3390, 4095]),
    ("bing.com", [1701, 2648, 1940, 2434, 5745]),
    ("wikipedia.org", [2987, 9762, 6912, 108548, 137095]),
    ("github.com", [4769, 3586, 6982, 22280, 48045]),
]

SURFACE = [("OpenWebHands", 5022, ACCENT), ("browser-use", 6008, "#1a1a1a"),
           ("public-browser", 20355, "#6b6b6b"), ("Playwright MCP", 21343, "#9a9a9a"),
           ("Chrome DevTools MCP", 31107, "#c4c4c4")]

out = []
add = out.append


def esc(s):
    return s.replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


def text(x, y, s, size, fill, weight="400", family=SANS, anchor="start"):
    a = f' text-anchor="{anchor}"' if anchor != "start" else ""
    add(f'<text x="{x:.1f}" y="{y:.1f}" font-family="{family}" font-size="{size}" '
        f'font-weight="{weight}" fill="{fill}"{a}>{esc(s)}</text>')


def rect(x, y, w, h, fill, rx=0, stroke=None, sw=1):
    st = f' stroke="{stroke}" stroke-width="{sw}"' if stroke else ""
    add(f'<rect x="{x:.1f}" y="{y:.1f}" width="{max(w,0):.1f}" height="{h:.1f}" rx="{rx}" fill="{fill}"{st}/>')


def fmt(n):
    return f"{n:,}"


add(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" '
    f'aria-label="OpenWebHands against four rivals: payload per look on four sites, and the tool surface each one reads first">')
rect(0, 0, W, H, BG)

# ---- header, inside the card rather than floating above it -------------------
text(44, 44, "Payload per look", 25, INK, "700")
text(44, 66, "Characters handed to the model to describe a page. Lower is better. "
             "Each panel is scaled to its own site.", 12.5, MUTED)

lx = W - 44
for name, colour in reversed(SERIES):
    wpx = 11 + 7 + len(name) * 6.6
    lx -= wpx
    rect(lx, 32, 11, 11, colour, rx=2.5)
    text(lx + 18, 42, name, 11.5, MUTED, "600")
    lx -= 30

# ---- four panels, 2x2 --------------------------------------------------------
PW, PH = 566, 258
PX = [44, 630]
PY = [88, 358]

for i, (site, vals) in enumerate(SITES):
    x0 = PX[i % 2]
    y0 = PY[i // 2]
    rect(x0, y0, PW, PH, CARD, rx=14, stroke=BORDER)
    vmax = max(vals)
    text(x0 + 24, y0 + 34, site, 16, INK, "700")
    # the margin against the largest rival, on the largest rival's bar
    ratio = vmax / vals[0]
    if ratio >= 1.2:
        text(x0 + PW - 24, y0 + 34, f"{ratio:.1f}x ours", 12.5, ACCENT, "700", anchor="end")

    bmax = PW - 24 - 120 - 118
    rowy = y0 + 62
    for j, ((name, colour), v) in enumerate(zip(SERIES, vals)):
        w = max(3.0, bmax * v / vmax)
        rect(x0 + 120, rowy, w, 15, colour, rx=3.5)
        text(x0 + 112, rowy + 12, name, 11.5, MUTED, "600" if j == 0 else "400", anchor="end")
        text(x0 + 120 + w + 9, rowy + 12, fmt(v), 11, INK if j == 0 else MUTED,
             "600" if j == 0 else "400", family=MONO)
        rowy += 36

# ---- the tool surface strip --------------------------------------------------
sy = 628
text(44, sy + 6, "Tool surface", 13.5, INK, "700")
text(140, sy + 6, "what a model reads before it does anything at all, in characters",
     11.5, FAINT)
bx, bmax, smax = 44, 128, 31107
for name, v, colour in SURFACE:
    w = max(3.0, bmax * v / smax)
    text(bx, sy + 28, name, 10, MUTED, "700" if colour == ACCENT else "400")
    rect(bx, sy + 36, w, 12, colour, rx=3)
    text(bx + w + 9, sy + 46, fmt(v), 10.5, INK if colour == ACCENT else MUTED,
         "600" if colour == ACCENT else "400", family=MONO)
    bx += 236

add('</svg>')

svg = "\n".join(out)
for bad in ("<script", "<animate", "<foreignObject", "<filter", "onload", "javascript:"):
    assert bad.lower() not in svg.lower(), f"GitHub strips {bad}"

os.makedirs("assets", exist_ok=True)
open("assets/benchmark.svg", "w", encoding="utf-8").write(svg)
print(f"assets/benchmark.svg written — {len(svg)} bytes, palette matched to docs/style.css")
