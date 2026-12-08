#!/usr/bin/env python3
"""Publish bounded boot GIFs and lightweight store thumbnails."""
import hashlib
import re
import struct
from io import BytesIO
from pathlib import Path
from PIL import Image, ImageOps, ImageSequence

ROOT = Path(__file__).resolve().parents[1] / "assets" / "boot_animations"
MAX = 512 * 1024

def prepare(path):
    data = path.read_bytes()
    if len(data) > MAX:
        raise ValueError(f"{path.name}: exceeds 512 KiB")
    with Image.open(BytesIO(data)) as im:
        if im.format != "GIF" or im.size != (375, 320):
            raise ValueError(f"{path.name}: expected 375x320 GIF")
        frames = []
        elapsed = 0
        for frame in ImageSequence.Iterator(im):
            delay = int(frame.info.get("duration", 100))
            if delay < 20:
                delay = 100
            elapsed += delay
            if delay < 70 or elapsed > 3000 or len(frames) >= 42:
                raise ValueError(f"{path.name}: exceeds supported speed or duration")
            frames.append(frame.convert("RGB"))
        if not frames:
            raise ValueError(f"{path.name}: empty GIF")
    thumb = frames[len(frames)//2].resize((94, 80), Image.Resampling.LANCZOS)
    raw = b"".join(struct.pack("<H", (r>>3)<<11 | (g>>2)<<5 | (b>>3)) for r,g,b in thumb.getdata())
    return data, raw

def main():
    rows, expected = [], set()
    for path in sorted(ROOT.glob("*.gif")):
        if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,59}\.gif", path.name) or ".." in path.name:
            raise ValueError(f"unsafe filename: {path.name}")
        data, raw = prepare(path)
        preview = path.stem + ".rgb565"
        (ROOT / preview).write_bytes(raw)
        expected.update((path.name, preview))
        title = path.stem.removeprefix("boot_").replace("_", " ").replace("-", " ").title()
        rows.append(f"{path.name}\t{title}\t{hashlib.sha256(data).hexdigest()}")
    for path in ROOT.iterdir():
        if path.suffix == ".rgb565" and path.name not in expected:
            path.unlink()
    (ROOT / "catalog.txt").write_text("# Boot animations\n" + "".join(row+"\n" for row in rows))

if __name__ == "__main__":
    main()
