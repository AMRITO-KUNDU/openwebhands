#!/usr/bin/env python3
"""Draw assets/benchmark.svg from the measured numbers.

    python3 scripts/make-benchmark-chart.py

Hand-written SVG, no plotting library. Every README chart worth copying does the
same thing, for the same reason: a committed SVG made of rects and text nodes
renders everywhere and needs no build step, while a plotting library drags in a
rasteriser and produces something that looks like a plotting library.

What GitHub's sanitiser strips from an embedded SVG, and therefore what is not in
this file: <script>, <animate>, <foreignObject>, <filter>, onload, javascript:.
Gradients, rects and text are safe. The file carries its own dark background so it
reads the same on GitHub's light and dark themes.

The numbers are pasted from the benchmark, not recomputed — a chart that quietly
regenerates its own inputs is a chart that can drift from the run it describes.
"""
import html, os

W, H = 1240, 812
INK = "#0B1220"
PANEL = "#0E1726"
LINE = "#233049"
TXT = "#E6EDF3"
MUT = "#8B98A5"
FAINT = "#5B6B86"
OWH = "#2DD4BF"

SITES = ["google.com", "bing.com", "wikipedia.org", "github.com"]
# (label, colour) in the order they are drawn
SERIES = [
    ("OpenWebHands", OWH),
    ("browser-use", "#F59E0B"),
    ("public-browser", "#60A5FA"),
    ("Chrome DevTools MCP", "#A78BFA"),
    ("Playwright MCP", "#F472B6"),
]
# payload per look, characters — measured, not derived
DATA = {
    "google.com":    {"OpenWebHands": 1849, "browser-use": 1140, "public-browser": 2832, "Chrome DevTools MCP": 3390, "Playwright MCP": 4095},
    "bing.com":      {"OpenWebHands": 1701, "browser-use": 2648, "public-browser": 1940, "Chrome DevTools MCP": 2434, "Playwright MCP": 5745},
    "wikipedia.org": {"OpenWebHands": 2987, "browser-use": 9762, "public-browser": 6912, "Chrome DevTools MCP": 108548, "Playwright MCP": 137095},
    "github.com":    {"OpenWebHands": 4769, "browser-use": 3586, "public-browser": 6982, "Chrome DevTools MCP": 22280, "Playwright MCP": 48045},
}
SURFACE = [("OpenWebHands", 5022, OWH), ("browser-use", 6008, "#F59E0B"),
           ("public-browser", 20355, "#60A5FA"), ("Playwright MCP", 21343, "#F472B6"),
           ("Chrome DevTools MCP", 31107, "#A78BFA")]

FONT = "ui-sans-serif,-apple-system,'Segoe UI',Roboto,Helvetica,Arial,sans-serif"
MONO = "ui-monospace,SFMono-Regular,Menlo,Consolas,monospace"

out = []
def add(s): out.append(s)
def esc(s): return html.escape(str(s))


def text(x, y, s, size=12, fill=TXT, weight="400", anchor="start", family=FONT, spacing=None, opacity=None):
    a = f' text-anchor="{anchor}"' if anchor != "start" else ""
    w = f' font-weight="{weight}"' if weight != "400" else ""
    f = f' font-family="{family}"' if family != FONT else ""
    sp = f' letter-spacing="{spacing}"' if spacing else ""
    op = f' opacity="{opacity}"' if opacity else ""
    add(f'<text x="{x}" y="{y}" font-size="{size}" fill="{fill}"{w}{a}{f}{sp}{op}>{esc(s)}</text>')


def rect(x, y, w, h, fill, rx=0, stroke=None, sw=1, opacity=None):
    s = f' stroke="{stroke}" stroke-width="{sw}"' if stroke else ""
    o = f' opacity="{opacity}"' if opacity else ""
    add(f'<rect x="{x}" y="{y}" width="{max(w, 0):.1f}" height="{h}" rx="{rx}" fill="{fill}"{s}{o}/>')


def fmt(n):
    return f"{n:,}"


def panel(x, y, pw, ph, site):
    rect(x, y, pw, ph, PANEL, rx=14, stroke=LINE)
    rect(x, y, 4, ph, OWH, rx=2, opacity="0.55")
    text(x + 22, y + 30, site, 15, TXT, "700")
    vals = DATA[site]
    vmax = max(vals.values())
    bar_x = x + 152
    bar_max = pw - 152 - 104
    row_y = y + 60
    step = 37
    for i, (name, colour) in enumerate(SERIES):
        v = vals[name]
        yy = row_y + i * step
        text(x + 138, yy + 13, name, 11, MUT if name != "OpenWebHands" else OWH, anchor="end")
        w = max(4.0, bar_max * v / vmax)
        rect(bar_x, yy + 2, w, 15, colour, rx=4, opacity="0.92" if name == "OpenWebHands" else "0.78")
        text(bar_x + w + 9, yy + 14, fmt(v), 10.5, TXT if name == "OpenWebHands" else MUT, "600", family=MONO)
        # The margin goes on the bar it is a margin against. Putting it on ours
        # read as a comparison with the row below, which on google.com and
        # github.com would have been wrong — browser-use is smaller than us there.
        if v == vmax and v != vals["OpenWebHands"]:
            text(bar_x + w + 9, yy + 14, fmt(v), 10.5, MUT, "600", family=MONO)
            text(bar_x + w + 64, yy + 14, f"{v / vals['OpenWebHands']:.1f}\u00d7 ours", 9.5, OWH, "700")


add(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" '
    f'aria-label="OpenWebHands against four rivals: payload per look on four sites">')
add('<defs>')
add('<linearGradient id="ink" x1="0" y1="0" x2="1" y2="1">'
    '<stop offset="0%" stop-color="#0B1220"/><stop offset="55%" stop-color="#101B2E"/>'
    '<stop offset="100%" stop-color="#0B1220"/></linearGradient>')
add('<linearGradient id="teal" x1="0" y1="0" x2="1" y2="0">'
    '<stop offset="0%" stop-color="#2DD4BF"/><stop offset="100%" stop-color="#38BDF8"/></linearGradient>')
add('</defs>')

rect(0, 0, W, H, "url(#ink)")

# header
text(44, 62, "OpenWebHands vs the field", 28, TXT, "700", spacing="-0.6")
text(44, 92, "Payload handed to the model to describe a page, in characters. Lower is better. "
             "Bars are scaled within each site, so the shape of every row is comparable and the numbers are exact.",
     12.5, MUT)
rect(44, 108, 116, 4, "url(#teal)", rx=2)

# 2 x 2 panels
PW, PH = 566, 262
panel(44, 138, PW, PH, SITES[0])
panel(630, 138, PW, PH, SITES[1])
panel(44, 420, PW, PH, SITES[2])
panel(630, 420, PW, PH, SITES[3])

# tool surface strip
sy = 706
rect(44, sy, W - 88, 72, PANEL, rx=12, stroke=LINE)
text(64, sy + 25, "Tool surface read before anything at all", 12.5, TXT, "700")
bx = 64
bmax = 150          # five series across 1,152px, so each gets 222
step_x = 222
smax = max(v for _, v, _ in SURFACE)
for name, v, colour in SURFACE:
    w = max(3.0, bmax * v / smax)
    rect(bx, sy + 30, w, 11, colour, rx=3, opacity="0.85" if name == "OpenWebHands" else "0.7")
    text(bx, sy + 53, name, 9, MUT, "600")
    text(bx + bmax + 6, sy + 39, fmt(v), 9.5, TXT if name == "OpenWebHands" else MUT, "600", family=MONO)
    bx += step_x

text(44, H - 16, "One sample per site; live pages move \u2014 bing.com measured 803 to 1,701 characters across runs of the same build. "
                 "Every server got one warm-up navigation before measuring.", 10.5, FAINT)
add('</svg>')

os.makedirs("assets", exist_ok=True)
open("assets/benchmark.svg", "w", encoding="utf-8").write("\n".join(out) + "\n")
print("assets/benchmark.svg written")
