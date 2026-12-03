#!/usr/bin/env python3
"""Generate compact multilingual bitmap glyphs; no translations or font files."""
import math
import struct
import sys
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
from fontTools.ttLib import TTFont

FONT_ROOT = Path("/usr/share/fonts")
FONTS = [
    ("truetype/noto/NotoSans-Regular.ttf", 0),
    ("opentype/noto/NotoSansCJK-Regular.ttc", 2),
]
RANGES = [(0x20,0x7f),(0xa0,0x250),(0x370,0x530),(0x1e00,0x2000),
          (0x2000,0x2070),(0x3000,0x3100),(0x3130,0x3190),
          (0x3400,0x4dc0),(0x4e00,0xa000),(0xac00,0xd7a4),(0xff00,0xffef)]

def glyph(font,ch,h):
    box=font.getbbox(ch,anchor="ls")
    left,top,right,bottom=box
    x=max(0,-left)
    baseline=min(h-bottom,max(0,h-2,-top))
    advance=min(16,max(1,math.ceil(font.getlength(ch))+x,right+x))
    im=Image.new("L",(16,h))
    ImageDraw.Draw(im).text((x,baseline),ch,font=font,anchor="ls",fill=255)
    pixels=im.load()
    return bytes([advance])+b"".join(struct.pack("<H",sum(1<<xx for xx in range(advance) if pixels[xx,yy]>=100)) for yy in range(h))

def main():
    sources=[]
    for name,index in FONTS:
        path=FONT_ROOT/name
        with TTFont(path,fontNumber=index,lazy=True) as f:
            cmap=set(f.getBestCmap())
        sources.append((cmap,ImageFont.truetype(str(path),10,index=index),ImageFont.truetype(str(path),16,index=index)))
    records=[]
    for cp in sorted({cp for start,end in RANGES for cp in range(start,end)}):
        for cmap,small,large in sources:
            if cp in cmap:
                records.append(struct.pack("<H",cp)+glyph(small,chr(cp),10)+glyph(large,chr(cp),16))
                break
    Path(sys.argv[1]).write_bytes(b"Q2G1"+struct.pack("<I",len(records))+b"".join(records))
    print(f"{len(records)} bitmap glyphs")
if __name__=="__main__":
    main()
