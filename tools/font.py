#!/usr/bin/env python3
"""fonts/*.bin: the faces Q2 Pod writes with, at the sizes its pages have them: ASCII, Latin-1 and the
ellipsis. Liberation Sans stands for the system face (the same widths), Liberation Sans Bold is Modern's
title (LIBERATION-LICENSE.txt, both) and Q2PodClassicLight-Bold.ttf, Q2 Pod's cut of TeX Gyre Heros Bold
(GUST-FONT-LICENSE.txt), is Classic's. Unhinted, as the Q2 draws them, an alpha byte a pixel. Each file: the row count, then an
advance a glyph, then each glyph's rows, 2 px wider than its advance and drawn 1 px left of it.
Run when a size changes (needs fonts-liberation); build.sh doesn't."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

HERE = Path(__file__).parent
SANS = Path("/usr/share/fonts/truetype/liberation")
CHARS = [*range(0x20, 0x7f), *range(0xa0, 0x100), 0x2026]
K = 8  # drawn this much larger, then averaged down
for name, ttf, px in (
    ("sans20", SANS / "LiberationSans-Regular.ttf", 20.5),
    ("sans17", SANS / "LiberationSans-Regular.ttf", 17.1),
    ("sans15", SANS / "LiberationSans-Regular.ttf", 15.4),
    ("sans14", SANS / "LiberationSans-Regular.ttf", 13.7),
    ("bold18", SANS / "LiberationSans-Bold.ttf", 18),
    ("classic19", HERE / "Q2PodClassicLight-Bold.ttf", 18.85),
    ("classic16", HERE / "Q2PodClassicLight-Bold.ttf", 16.05),
    ("classic15", HERE / "Q2PodClassicLight-Bold.ttf", 14.75),
):
    font = ImageFont.truetype(str(ttf), px * K, layout_engine=ImageFont.Layout.BASIC)
    h, base = round(px * 1.2), round(px * 0.95)
    adv, data = bytearray(), bytearray()
    for c in map(chr, CHARS):
        w = max(1, round(font.getlength(c) / K))
        im = Image.new("L", ((w + 2) * K, h * K))
        ImageDraw.Draw(im).text((K, base * K), c, font=font, fill=255, anchor="ls")
        adv.append(w)
        data += im.resize((w + 2, h), Image.Resampling.BOX).tobytes()
    (HERE.parent / "fonts" / f"{name}.bin").write_bytes(bytes([h]) + adv + data)
