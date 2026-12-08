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
    with Image.open(path) as im:
        frames, times = [], []
        elapsed = 0
        for frame in ImageSequence.Iterator(im):
            if elapsed >= 3000:
                break
            frames.append(ImageOps.fit(frame.convert("RGB"), (375, 320)))
            elapsed += max(20, int(frame.info.get("duration", 100)))
            times.append(elapsed)
    if not frames:
        raise ValueError("empty GIF")
    # Sample at 10 fps, limit to three seconds. Preserve the original files.
    sample = []
    idx = 0
    for t in range(0, min(3000, elapsed), 100):
        while idx + 1 < len(times) and times[idx] <= t:
            idx += 1
        sample.append(frames[idx])
    for colors in (64, 32, 16, 8, 4):
        # A shared palette avoids per-frame color flicker.
        sheet = Image.new("RGB", (375, 320 * len(sample)))
        for i, frame in enumerate(sample):
            sheet.paste(frame, (0, i * 320))
        palette = sheet.quantize(colors=colors)
        indexed = [f.quantize(palette=palette, dither=Image.Dither.NONE) for f in sample]
        out = BytesIO()
        indexed[0].save(out, format="GIF", save_all=True, append_images=indexed[1:],
                        duration=100, loop=0, optimize=True, disposal=1)
        data = out.getvalue()
        if len(data) <= MAX:
            break
    else:
        raise ValueError(f"cannot fit {path.name} in 512 KiB")
    # Midpoint avoids black fade-in frames.
    thumb = sample[len(sample)//2].resize((94, 80), Image.Resampling.LANCZOS)
    raw = b"".join(struct.pack("<H", (r>>3)<<11 | (g>>2)<<5 | (b>>3)) for r,g,b in thumb.getdata())
    return data, raw

def main():
    ready = ROOT / "ready"
    ready.mkdir(exist_ok=True)
    rows, expected = [], set()
    for path in sorted(ROOT.glob("*.gif")):
        if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,59}\.gif", path.name) or ".." in path.name:
            raise ValueError(f"unsafe filename: {path.name}")
        data, raw = prepare(path)
        preview = path.stem + ".rgb565"
        (ready / path.name).write_bytes(data)
        (ready / preview).write_bytes(raw)
        expected.update((path.name, preview))
        title = path.stem.removeprefix("boot_").replace("_", " ").replace("-", " ").title()
        rows.append(f"{path.name}\t{title}\t{hashlib.sha256(data).hexdigest()}")
    for path in ready.iterdir():
        if path.suffix in (".gif", ".rgb565") and path.name not in expected:
            path.unlink()
    (ready / "catalog.txt").write_text("# Boot animations\n" + "".join(row+"\n" for row in rows))

if __name__ == "__main__":
    main()
