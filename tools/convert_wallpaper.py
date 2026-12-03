#!/usr/bin/env python3
"""Prepare Q2-sized wallpapers, optionally with palette grading and pixelation."""
import argparse
import struct
from pathlib import Path
from PIL import Image, ImageColor, ImageOps, ImageEnhance

PALETTES = {
    "midnight": "#080b12,#161e30,#34465e,#7b93a9,#c1d0da",
    "saturn": "#080808,#29231f,#594334,#a08356,#dbc6a0",
    "ocean": "#06151e,#123440,#28606a,#569d9b,#b6dcd2",
    "forest": "#101710,#26392b,#47604a,#82916a,#d7d4a3",
    "sunset": "#21172c,#60364b,#a85854,#df986c,#f5d9a1",
    "astra": "#100c21,#33234e,#64518c,#a58bc2,#e0cce9",
    "grayscale": "#080808,#404040,#808080,#bfbfbf,#eeeeee",
}

def palette_colors(value):
    value = PALETTES.get(value.lower(), value)
    colors = [ImageColor.getrgb(c.strip()) for c in value.split(",")]
    if not 2 <= len(colors) <= 256 or any(len(c) != 3 for c in colors):
        raise ValueError("Palette needs 2–256 opaque colors")
    return colors

def convert(path, size=(375, 320), fit="crop", pixel_size=1,
            palette=None, colors=None, dither=False, brightness=1.0,
            saturation=1.0, background="#000000"):
    with Image.open(path) as source:
        source = ImageOps.exif_transpose(source).convert("RGBA")
        bg = Image.new("RGBA", source.size, ImageColor.getrgb(background)+(255,))
        bg.alpha_composite(source)
        im = bg.convert("RGB")
    if fit == "crop":
        im = ImageOps.fit(im, size, Image.Resampling.LANCZOS)
    elif fit == "contain":
        im = ImageOps.pad(im, size, Image.Resampling.LANCZOS, color=background)
    else:
        im = im.resize(size, Image.Resampling.LANCZOS)
    im = ImageEnhance.Brightness(im).enhance(brightness)
    im = ImageEnhance.Color(im).enhance(saturation)
    if pixel_size > 1:
        im = im.resize(tuple(max(1, (n + pixel_size - 1)//pixel_size) for n in size),
                       Image.Resampling.BOX)
    dith = Image.Dither.FLOYDSTEINBERG if dither else Image.Dither.NONE
    if palette:
        p = Image.new("P", (1, 1))
        flat = [channel for color in palette for channel in color]
        p.putpalette(flat + list(palette[-1]) * (256-len(palette)))
        im = im.quantize(palette=p, dither=dith).convert("RGB")
    elif colors:
        # Train an adaptive palette, then apply the requested dithering.
        p = im.quantize(colors=colors, method=Image.Quantize.MEDIANCUT)
        flat = p.getpalette()[:colors*3]
        p.putpalette(flat + flat[-3:] * (256-colors))
        im = im.quantize(palette=p, dither=dith).convert("RGB")
    if im.size != size:
        im = im.resize(size, Image.Resampling.NEAREST)
    return im

def save(im, output):
    output.parent.mkdir(parents=True, exist_ok=True)
    if output.suffix.lower() == ".png":
        im.save(output, optimize=True)
    elif output.suffix.lower() == ".rgb565":
        output.write_bytes(b"".join(struct.pack("<H", (r>>3)<<11 | (g>>2)<<5 | (b>>3))
                                    for r,g,b in im.getdata()))
    elif output.suffix.lower() == ".rgba8888":
        output.write_bytes(im.convert("RGBA").tobytes())
    else:
        raise ValueError("Output must end in .png, .rgb565 or .rgba8888")

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("input", type=Path, nargs="?")
    p.add_argument("output", type=Path, nargs="?")
    p.add_argument("--portrait", action="store_true", help="320x375 instead of 375x320")
    p.add_argument("--fit", choices=("crop","contain","stretch"), default="crop")
    p.add_argument("--pixel-art", action="store_true", help="Use 4px blocks and 32 colors by default")
    p.add_argument("--pixel-size", type=int, help="Block size in output pixels (1–32)")
    group = p.add_mutually_exclusive_group()
    group.add_argument("--palette", help="Named palette or comma-separated hex colors")
    group.add_argument("--colors", type=int, help="Adaptive palette size (2–256)")
    p.add_argument("--list-palettes", action="store_true")
    p.add_argument("--dither", action="store_true")
    p.add_argument("--brightness", type=float, default=1.0)
    p.add_argument("--saturation", type=float, default=1.0)
    p.add_argument("--background", default="#000000")
    args = p.parse_args()
    if args.list_palettes:
        for name, value in PALETTES.items():
            print(name, value)
        return
    if not args.input or not args.output:
        p.error("input and output are required")
    pixel = args.pixel_size if args.pixel_size is not None else (4 if args.pixel_art else 1)
    colors = args.colors if args.colors is not None else (32 if args.pixel_art and not args.palette else None)
    if not 1 <= pixel <= 32 or (colors is not None and not 2 <= colors <= 256):
        p.error("pixel-size must be 1–32 and colors 2–256")
    if not 0 <= args.brightness <= 3 or not 0 <= args.saturation <= 3:
        p.error("brightness and saturation must be 0–3")
    try:
        if args.input.resolve() == args.output.resolve():
            raise ValueError("Choose a different output file to preserve the original")
        palette = palette_colors(args.palette) if args.palette else None
        im = convert(args.input, (320,375) if args.portrait else (375,320),
                     args.fit, pixel, palette, colors, args.dither,
                     args.brightness, args.saturation, args.background)
        save(im, args.output)
    except (OSError, ValueError) as exc:
        p.error(str(exc))
    print(f"{args.output}: {im.width}x{im.height}")

if __name__ == "__main__":
    main()
