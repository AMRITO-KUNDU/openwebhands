#!/usr/bin/env python3
"""Draw assets/demo.gif — the terminal demo, animated.

    python3 scripts/make-demo-gif.py

browser-use leads its README with a demo GIF, and they are right to: the first
screen of a README is the only one most people read, and a picture of the tool
working beats a paragraph claiming it does. This is the same idea without a
screen recording — the frames are drawn from the real `openwebhands demo` output,
so the numbers in the animation are the numbers the command prints.

Kept deliberately small: a limited palette, no dithering, and one frame per line
rather than per character. A README GIF that takes ten seconds to load is worse
than no GIF.
"""
import os
from PIL import Image, ImageDraw, ImageFont

W, H = 1000, 664
BG = (11, 18, 32)
CARD = (14, 23, 38)
BORDER = (35, 48, 73)
BAR = (17, 27, 45)
TXT = (201, 214, 228)
MUT = (139, 152, 165)
DIM = (91, 107, 134)
TEAL = (45, 212, 191)
BLUE = (56, 189, 248)
WHITE = (230, 237, 243)

MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"

# (segments, colour) per line. A segment is (text, colour) so a line can carry a
# highlighted number without a second layout pass.
L = [
    ([("$ ", TEAL), ("openwebhands demo", WHITE)],),
    ([],),
    ([("openwebhands dev — the web, in your agent's hands", WHITE)],),
    ([("One binary, no runtime, no cloud account, no API key.", MUT)],),
    ([("─" * 62, (30, 42, 64))],),
    ([],),
    ([("1. open a page", TEAL)],),
    ([("   https://github.com/torvalds/linux", MUT)],),
    ([("   in 2.4s", MUT)],),
    ([],),
    ([("2. describe it", TEAL)],),
    ([("   GitHub - torvalds/linux: Linux kernel source tree", MUT)],),
    ([("   ", MUT), ("36,853", TEAL), (" characters (~9,213 tokens), 151 things to act on, in 2.8s", TXT)],),
    ([],),
    ([("3. describe it again — without asking twice", TEAL)],),
    ([("   ", MUT), ("605", TEAL), (" characters in 0.4s", TXT)],),
    ([("   61x smaller than the first look, because nothing had changed.", TEAL)],),
    ([("   This is the whole idea: the page is paid for once, not once per step.", MUT)],),
    ([],),
    ([("4. act on it by name — no ref to remember", TEAL)],),
    ([('   clicked "Homepage" — clicked', MUT)],),
    ([("   and what came back was only the change: ", TXT), ("158 added, 0 gone", TEAL)],),
]

f_reg = ImageFont.truetype(MONO, 15)
f_bold = ImageFont.truetype(MONO_B, 15)
f_small = ImageFont.truetype(MONO, 13)

X0, Y0, LH = 60, 116, 23


def frame(visible, cursor_on):
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img)
    # terminal card
    d.rounded_rectangle([40, 40, W - 40, H - 40], radius=14, fill=CARD, outline=BORDER, width=1)
    # title bar with the three dots every terminal screenshot has
    d.rounded_rectangle([40, 40, W - 40, 82], radius=14, fill=BAR)
    d.rectangle([40, 70, W - 40, 82], fill=BAR)
    d.line([40, 82, W - 40, 82], fill=BORDER)
    for i, c in enumerate([(255, 95, 86), (255, 189, 46), (39, 201, 63)]):
        d.ellipse([62 + i * 22, 55, 74 + i * 22, 67], fill=c)
    d.text((W // 2, 61), "openwebhands demo", font=f_small, fill=MUT, anchor="mm")

    for i in range(min(visible, len(L))):
        y = Y0 + i * LH
        x = X0
        for seg in L[i]:
            for text, colour in seg:
                bold = colour in (TEAL, WHITE) and i > 0
                d.text((x, y), text, font=(f_bold if bold else f_reg), fill=colour)
                x += d.textlength(text, font=(f_bold if bold else f_reg))
    # cursor
    if visible < len(L):
        y = Y0 + min(visible, len(L) - 1) * LH
        x = X0
        for seg in L[min(visible, len(L) - 1)]:
            for text, _ in seg:
                x += d.textlength(text, font=f_reg)
        if cursor_on:
            d.rectangle([x + 1, y + 2, x + 9, y + 17], fill=TEAL)
    return img


frames = []
for i in range(len(L) + 1):
    # two frames per step: cursor on, then off, so it blinks while it waits
    frames.append(frame(i, True))
    if i < len(L):
        frames.append(frame(i, False))
# hold the finished frame, then a long hold so the loop reads
frames += [frame(len(L), False)] * 8
frames += [frame(len(L), True)] * 4

os.makedirs("assets", exist_ok=True)
frames[0].save("assets/demo.gif", save_all=True, append_images=frames[1:],
               duration=[180] * (len(frames) - 12) + [900] + [180] * 11,
               loop=0, optimize=True, disposal=2)
kb = os.path.getsize("assets/demo.gif") / 1024
print(f"assets/demo.gif written — {len(frames)} frames, {kb:.0f} KB")
