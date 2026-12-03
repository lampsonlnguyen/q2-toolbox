#!/usr/bin/env python3
"""Build deterministic data-only Ambient wallpaper pack and previews."""
import hashlib
import re
import struct
import sys
import zipfile
from pathlib import Path
from PIL import Image, ImageOps

ROOT = Path(__file__).resolve().parents[1]
def token(s):
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,63}", s) or ".." in s:
        raise ValueError("Invalid identifier")
    return s

def rgb565(path, size):
    with Image.open(path) as im:
        if im.format != "PNG" or im.width * im.height > 16000000:
            raise ValueError("Invalid artwork")
        im = ImageOps.fit(im.convert("RGB"), size, Image.Resampling.LANCZOS)
        return b"".join(struct.pack("<H", (r>>3)<<11 | (g>>2)<<5 | (b>>3)) for r,g,b in im.getdata())

def main():
    pack, version, title, tag = sys.argv[1:]
    pack, version, tag = map(token, (pack, version, tag))
    if not title or len(title.encode()) > 120 or any(ord(c)<32 or ord(c)==127 for c in title):
        raise ValueError("Invalid title")
    paths = sorted((ROOT/"packs"/pack).glob("*.png"))
    if not 1 <= len(paths) <= 24:
        raise ValueError("Expected 1–24 PNG files")
    names = [pack+"-"+token(p.stem)+".rgb565" for p in paths]
    if len(set(n.lower() for n in names)) != len(names):
        raise ValueError("Duplicate filenames")
    if any(p.is_symlink() for p in paths):
        raise ValueError("Symlink not allowed")
    out = ROOT/"dist"/(pack+".zip")
    out.parent.mkdir(exist_ok=True)
    with zipfile.ZipFile(out, "w") as z:
        for name,p in zip(names,paths):
            info=zipfile.ZipInfo(name)
            info.compress_type=zipfile.ZIP_DEFLATED
            info.external_attr=0o100644<<16
            z.writestr(info,rgb565(p,(375,320)))
    data=out.read_bytes()
    if len(data)>8*1024*1024:
        raise ValueError("Archive too large")
    previews=ROOT/"previews"
    previews.mkdir(exist_ok=True)
    (previews/(pack+"-"+version+".rgb565")).write_bytes(rgb565(paths[0],(94,80)))
    (previews/(pack+"-"+version+"-detail.rgb565")).write_bytes(rgb565(paths[0],(188,160)))
    print("\t".join((pack,title,version,str(len(paths)),str(len(data)),hashlib.sha256(data).hexdigest(),tag)))

if __name__ == "__main__":
    main()
