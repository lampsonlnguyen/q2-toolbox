#!/usr/bin/env python3
"""Match the Q2's NaN-2008 ABI for the static soft-float Go executable.

Same ELF flag adjustment as q2-emuhub/tools/package.py.
"""
import argparse
import pathlib
import stat
import struct
import zipfile

NAN2008 = 0x400

def flags(data):
    if len(data) < 52 or data[:7] != b"\x7fELF\x01\x01\x01":
        raise ValueError("Expected 32-bit little-endian ELF")
    if struct.unpack_from("<HH", data, 16) != (2, 8):
        raise ValueError("Expected MIPS ET_EXEC")
    return struct.unpack_from("<I", data, 36)[0]

def patch(data):
    result = bytearray(data)
    struct.pack_into("<I", result, 36, flags(data) | NAN2008)
    return result

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--check", action="store_true")
    parser.add_argument("binary", type=pathlib.Path)
    parser.add_argument("archive", nargs="?", type=pathlib.Path)
    args = parser.parse_args()
    data = args.binary.read_bytes()
    if not args.check:
        args.binary.write_bytes(patch(data))
        return
    if not flags(data) & NAN2008 or not args.binary.stat().st_mode & stat.S_IXUSR:
        raise SystemExit("Q2 ELF ABI or executable permission missing")
    if args.archive:
        with zipfile.ZipFile(args.archive) as z:
            entry = z.getinfo(".wallpapers/q2-wallpapers")
            if z.read(entry) != data or not (entry.external_attr >> 16) & stat.S_IXUSR:
                raise SystemExit("ZIP executable differs or lacks execute permission")
    print("Q2 MIPS NaN-2008 executable and package verified")

if __name__ == "__main__":
    main()
