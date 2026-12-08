#!/usr/bin/env python3
"""Build deterministic data-only Q2 wallpaper packs and versioned previews."""
import argparse
import hashlib
import json
import re
import struct
import unicodedata
import zipfile
from pathlib import Path
from PIL import Image, ImageOps

ROOT = Path(__file__).resolve().parents[1]
SUFFIXES = {".png", ".jpg", ".jpeg", ".webp"}
MAX_V1_IMAGES = 24
MAX_V2_IMAGES = 40

def token(s):
    if not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,63}", s) or ".." in s:
        raise ValueError(f"Invalid identifier: {s}")
    return s

def slug(s):
    s = unicodedata.normalize("NFKD", s).encode("ascii", "ignore").decode().lower()
    return token(re.sub(r"[^a-z0-9]+", "-", s).strip("-"))

def sources(folder, limit=MAX_V2_IMAGES):
    if folder.is_symlink() or not folder.is_dir():
        raise ValueError(f"Invalid collection folder: {folder}")
    paths = sorted((p for p in folder.iterdir() if p.suffix.lower() in SUFFIXES),
                   key=lambda p: p.name.casefold())
    if not 1 <= len(paths) <= limit:
        raise ValueError(f"{folder}: expected 1–{limit} images")
    if any(p.is_symlink() or not p.is_file() for p in paths):
        raise ValueError("Only regular image files are permitted")
    stems = [slug(p.stem) for p in paths]
    if len(set(stems)) != len(stems):
        raise ValueError(f"Duplicate normalized image names: {folder}")
    return list(zip(stems, paths))

def fitted(path, size):
    with Image.open(path) as source:
        if source.format not in {"PNG", "JPEG", "WEBP"} or source.width * source.height > 16000000:
            raise ValueError(f"Invalid artwork: {path}")
        im = ImageOps.exif_transpose(source).convert("RGBA")
        bg = Image.new("RGBA", im.size, "black")
        bg.alpha_composite(im)
        im = ImageOps.fit(bg.convert("RGB"), size, Image.Resampling.LANCZOS)
        return im

def rgb565(path,size):
    return b"".join(struct.pack("<H",(r>>3)<<11|(g>>2)<<5|(b>>3)) for r,g,b in fitted(path,size).getdata())

def rgba8888(path,size):
    return fitted(path,size).convert("RGBA").tobytes()

def build(folder, pack, version, title, tag, root=ROOT):
    pack, version, tag = map(token, (pack, version, tag))
    if not title or len(title.encode()) > 120 or any(ord(c)<32 or ord(c)==127 for c in title):
        raise ValueError("Invalid title")
    rgba = version.startswith("2-")
    items = sources(folder, MAX_V2_IMAGES if rgba else MAX_V1_IMAGES)
    ext = ".rgba8888" if rgba else ".rgb565"
    out = root/"dist"/(pack+".zip")
    out.parent.mkdir(parents=True, exist_ok=True)
    previews = root/"previews"
    previews.mkdir(parents=True, exist_ok=True)
    detail = previews/pack/version
    detail.mkdir(parents=True, exist_ok=True)
    manifest = {"schema": 1, "id": pack, "version": version, "images": []}
    with zipfile.ZipFile(out, "w") as z:
        for stem,p in items:
            name = pack+"-"+stem+ext
            info = zipfile.ZipInfo(name)
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o100644<<16
            z.writestr(info, (rgba8888 if rgba else rgb565)(p,(375,320)))
            thumb = stem+".rgb565"
            larger = stem+"-detail.rgb565"
            (detail/thumb).write_bytes(rgb565(p,(94,80)))
            (detail/larger).write_bytes(rgb565(p,(188,160)))
            manifest["images"].append({"id":stem,"name":p.stem.replace("-"," ").replace("_"," ").title(),
                                       "file":name,"thumbnail":thumb,"preview":larger})
    data=out.read_bytes()
    if len(data)>(16 if rgba else 8)*1024*1024:
        raise ValueError("Archive too large")
    cover=items[0][0]
    (previews/(pack+"-"+version+".rgb565")).write_bytes((detail/(cover+".rgb565")).read_bytes())
    (previews/(pack+"-"+version+"-detail.rgb565")).write_bytes((detail/(cover+"-detail.rgb565")).read_bytes())
    (detail/"manifest.json").write_text(json.dumps(manifest,ensure_ascii=False,indent=2)+"\n",encoding="utf-8")
    return "\t".join((pack,title,version,str(len(items)),str(len(data)),hashlib.sha256(data).hexdigest(),tag))

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("id")
    p.add_argument("version")
    p.add_argument("title")
    p.add_argument("tag")
    p.add_argument("--source",type=Path,help="Collection directory; defaults to assets/packs/<id>")
    a=p.parse_args()
    print(build(a.source or ROOT/"assets"/"packs"/token(a.id),a.id,a.version,a.title,a.tag))

if __name__ == "__main__":
    main()
