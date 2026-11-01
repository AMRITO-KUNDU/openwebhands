#!/usr/bin/env python3
"""Generate the animated CLI-demo visual used by the README.

Run from the repository root:
    python3 scripts/make-demo-gif.py

This is a concise, information-stable summary of `openwebhands demo`, not a
recording of one live run. Timings and page-dependent counts are intentionally
omitted so the animation does not go stale as a site changes.
"""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

W, H = 1000, 640
BG = (255, 255, 255)
CARD = (255, 255, 255)
BORDER = (232, 232, 232)
BAR = (248, 248, 248)
INK = (24, 24, 24)
MUTED = (82, 82, 82)
ACCENT = (237, 67, 4)
DIM = (143, 143, 143)


def font_path(bold=False):
    candidates = (
        [
            "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf",
            "/usr/share/fonts/truetype/liberation2/LiberationMono-Bold.ttf",
            "C:/Windows/Fonts/consolab.ttf",
        ]
        if bold
        else [
            "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf",
            "/usr/share/fonts/truetype/liberation2/LiberationMono-Regular.ttf",
            "C:/Windows/Fonts/consola.ttf",
        ]
    )
    for candidate in candidates:
        if Path(candidate).is_file():
            return candidate
    raise RuntimeError("Install DejaVu Sans Mono or Consolas to render the README GIF")


REG = ImageFont.truetype(font_path(), 15)
BOLD = ImageFont.truetype(font_path(bold=True), 15)
SMALL = ImageFont.truetype(font_path(), 13)

# Each row is a sequence of (text, colour, bold) segments.
LINES = [
    [("$ ", ACCENT, True), ("openwebhands demo", INK, True)],
    [],
    [("OpenWebHands dev — the web, in your agent's hands", INK, True)],
    [("Local browser I/O. Your harness keeps the model and decision loop.", MUTED, False)],
    [("─" * 68, BORDER, False)],
    [],
    [("1. Open a page", ACCENT, True)],
    [("   github.com/torvalds/linux", MUTED, False)],
    [("2. Observe the page", ACCENT, True)],
    [("   page title, readable content, and accessible controls", MUTED, False)],
    [("3. Observe again", ACCENT, True)],
    [("   unchanged content stays compact", MUTED, False)],
    [("4. Act by visible name", ACCENT, True)],
    [("   click \"Homepage\" → return only the page delta", MUTED, False)],
    [("5. Compare context cost", ACCENT, True)],
    [("   ten-step browser MCP comparison on the same page", MUTED, False)],
    [("6. Review the session", ACCENT, True)],
    [("   local live view and replay timeline", MUTED, False)],
    [],
    [("The browser layer does the I/O; your harness decides what happens next.", INK, True)],
    [("Local-first  ·  MCP stdio  ·  your model remains yours", DIM, False)],
]

X0, Y0, LINE_HEIGHT = 60, 110, 22


def make_frame(visible, cursor_on):
    image = Image.new("RGB", (W, H), BG)
    draw = ImageDraw.Draw(image)
    draw.rounded_rectangle(
        [40, 40, W - 40, H - 40],
        radius=14,
        fill=CARD,
        outline=BORDER,
        width=2,
    )
    draw.rounded_rectangle([40, 40, W - 40, 82], radius=14, fill=BAR)
    draw.rectangle([40, 70, W - 40, 82], fill=BAR)
    draw.line([40, 82, W - 40, 82], fill=BORDER)
    for i, color in enumerate([(232, 232, 232), (232, 232, 232), ACCENT]):
        draw.ellipse([62 + i * 22, 55, 74 + i * 22, 67], fill=color)
    draw.text((W // 2, 61), "openwebhands demo", font=SMALL, fill=MUTED, anchor="mm")

    for i, row in enumerate(LINES[:visible]):
        y = Y0 + i * LINE_HEIGHT
        x = X0
        for text, color, bold in row:
            selected_font = BOLD if bold else REG
            draw.text((x, y), text, font=selected_font, fill=color)
            x += draw.textlength(text, font=selected_font)

    if visible < len(LINES) and cursor_on:
        y = Y0 + visible * LINE_HEIGHT
        draw.rectangle([X0, y + 2, X0 + 9, y + 17], fill=ACCENT)
    return image


frames = []
for count in range(len(LINES) + 1):
    frames.append(make_frame(count, True))
    if count < len(LINES):
        frames.append(make_frame(count, False))
# Pause on the complete message so the reader can take in the full flow.
frames.extend([make_frame(len(LINES), False)] * 8)
frames.extend([make_frame(len(LINES), True)] * 4)

output = Path("assets/demo.gif")
output.parent.mkdir(parents=True, exist_ok=True)
frames[0].save(
    output,
    save_all=True,
    append_images=frames[1:],
    duration=[180] * (len(frames) - 12) + [900] + [180] * 11,
    loop=0,
    optimize=True,
    disposal=2,
)
print(f"{output} written — {len(frames)} frames, {output.stat().st_size / 1024:.0f} KB")
