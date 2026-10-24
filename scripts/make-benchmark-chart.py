#!/usr/bin/env python3
"""Draw assets/benchmark.svg from the measured numbers.

    python3 scripts/make-benchmark-chart.py

Hand-written SVG, no plotting library. Every README chart worth copying does the
same thing, for the same reason: a committed SVG made of rects and text nodes
renders everywhere and needs no build step, while a plotting library drags in a
rasteriser and produces something that looks like a plotting library.

One card, everything inside it. The first version stacked a title band, four
panels, a strip and a footnote as four separate pieces with the title floating
above the artwork — so the graphic read as three things rather than one. There is
no header band now: the title, the legend, the panels, the tool strip and the note
all sit on the same surface, which is what makes it look like a chart instead of a
screenshot of a page.

What GitHub's sanitiser strips from an embedded SVG, and therefore what is not in
this file: <script>, <animate>, <foreignObject>, <filter>, onload, javascript:.
Gradients, rects and text are safe. The file carries its own dark background so it
reads the same on GitHub's light and dark themes.
"""
import html, os

W, H = 1240, 732
INK = "#0B1220"
PANEL = "#0E1726"
LINE = "#233049"
TXT = "#E6EDF3"
MUT = "#8B98A5"
FAINT = "#5B6B86"
OWH = "#2DD4BF"

SITES = ["google.com", "bing.com", "wikipedia.org", "github.com"]
SERIES = [
    ("OpenWebHands", OWH),
    ("browser-use", "#F59E0B"),
    ("public-browser", "#60A5FA"),
    ("Chrome DevTools MCP", "#A78BFA"),
    ("Playwright MCP", "#F472B6"),
]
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
    add(f'<text x="{x:.0f}" y="{y:.0f}" font-size="{size}" fill="{fill}"{w}{a}{f}{sp}{op}>{esc(s)}</text>')


def rect(x, y, w, h, fill, rx=0, stroke=None, sw=1, opacity=None):
    s = f' stroke="{stroke}" stroke-width="{sw}"' if stroke else ""
    o = f' opacity="{opacity}"' if opacity else ""
    add(f'<rect x="{x:.0f}" y="{y:.0f}" width="{max(w, 0):.1f}" height="{h}" rx="{rx}" fill="{fill}"{s}{o}/>')


def fmt(n): return f"{n:,}"


add(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" role="img" '
    f'aria-label="OpenWebHands against four rivals: payload per look on four sites, and the tool surface each one exposes">')
add('<defs>')
add('<linearGradient id="ink" x1="0" y1="0" x2="1" y2="1">'
    '<stop offset="0%" stop-color="#0B1220"/><stop offset="55%" stop-color="#101B2E"/>'
    '<stop offset="100%" stop-color="#0B1220"/></linearGradient>')
add('<linearGradient id="teal" x1="0" y1="0" x2="1" y2="0">'
    '<stop offset="0%" stop-color="#2DD4BF"/><stop offset="100%" stop-color="#38BDF8"/></linearGradient>')
add('</defs>')

rect(0, 0, W, H, "url(#ink)")

# ---- inside the card, top: title on the left, legend on the right ----------
text(40, 40, "OpenWebHands vs the field", 22, TXT, "700", spacing="-0.4")
text(40, 60, "Payload per look, in characters. Lower is better. Each panel is scaled to its own site, so rows compare within a site and the numbers are exact.",
     10.5, MUT)

# legend, laid out from the right edge so it never collides with the title
legend_w = sum(12 + 7 + len(n) * 5.7 + 20 for n, _ in SERIES)
lx = W - 40 - legend_w
for name, colour in SERIES:
    rect(lx, 31, 11, 11, colour, rx=3, opacity="0.95" if name == "OpenWebHands" else "0.8")
    text(lx + 19, 40, name, 10.5, TXT if name == "OpenWebHands" else MUT, "600" if name == "OpenWebHands" else "400")
    lx += 12 + 7 + len(name) * 5.7 + 20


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
        text(x + 138, yy + 13, name, 11, OWH if name == "OpenWebHands" else MUT,
             "600" if name == "OpenWebHands" else "400", anchor="end")
        w = max(4.0, bar_max * v / vmax)
        rect(bar_x, yy + 2, w, 15, colour, rx=4, opacity="0.92" if name == "OpenWebHands" else "0.78")
        text(bar_x + w + 9, yy + 14, fmt(v), 10.5, TXT if name == "OpenWebHands" else MUT, "600", family=MONO)
        # The margin goes on the bar it is a margin against. Putting it on ours
        # read as a comparison with the row below, which on google.com and
        # github.com would have been wrong — browser-use is smaller than us there.
        if v == vmax and v != vals["OpenWebHands"]:
            text(bar_x + w + 64, yy + 14, f"{v / vals['OpenWebHands']:.1f}\u00d7 ours", 9.5, OWH, "700")


PW, PH = 566, 258
panel(40, 84, PW, PH, SITES[0])
panel(634, 84, PW, PH, SITES[1])
panel(40, 356, PW, PH, SITES[2])
panel(634, 356, PW, PH, SITES[3])

# ---- the tool surface, inside the same card --------------------------------
sy = 624
rect(40, sy, W - 80, 72, PANEL, rx=12, stroke=LINE)
rect(40, sy, 4, 72, OWH, rx=2, opacity="0.55")
text(60, sy + 24, "Tool surface a model must read first", 12.5, TXT, "700")
bx = 60
bmax = 150
step_x = 226
smax = max(v for _, v, _ in SURFACE)
for name, v, colour in SURFACE:
    w = max(3.0, bmax * v / smax)
    text(bx, sy + 44, name, 9.5, TXT if name == "OpenWebHands" else MUT,
         "600" if name == "OpenWebHands" else "400")
    rect(bx, sy + 51, w, 9, colour, rx=3, opacity="0.85" if name == "OpenWebHands" else "0.7")
    # The value sits at the end of ITS bar, not at a fixed column. A fixed column
    # left "6,008" floating a hundred pixels from a bar it did not belong to.
    text(bx + w + 7, sy + 59, fmt(v), 9.5, TXT if name == "OpenWebHands" else MUT, "600", family=MONO)
    bx += step_x

text(40, H - 12, "One sample per site; live pages move \u2014 bing.com measured 803 to 1,701 characters across runs of the same build. "
                 "Every server got one warm-up navigation before measuring.", 10, FAINT)
add('</svg>')

os.makedirs("assets", exist_ok=True)
open("assets/benchmark.svg", "w", encoding="utf-8").write("\n".join(out) + "\n")
print("assets/benchmark.svg written")
