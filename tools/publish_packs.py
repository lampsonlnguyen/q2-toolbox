#!/usr/bin/env python3
"""Publish changed collections, then write a compatible store catalog."""
import argparse
import hashlib
import json
import os
import subprocess
import tempfile
from pathlib import Path
from build_pack import ROOT, SUFFIXES, build, slug, sources

def gh(*args, capture=False):
    return subprocess.run(["gh", *args], check=True, text=True,
                          capture_output=capture).stdout

def fingerprint(folder):
    h=hashlib.sha256()
    # A schema change intentionally repackages all collections.
    h.update(b"q2-wallpaper-pack-v2-rgba\0")
    for stem,p in sources(folder):
        h.update(stem.encode()+b"\0"+p.name.encode()+b"\0")
        h.update(hashlib.sha256(p.read_bytes()).digest())
    return h.hexdigest()

def collections(root):
    out={}
    for folder in sorted((root/"assets"/"packs").iterdir(),key=lambda p:p.name.casefold()):
        if not folder.is_dir() or folder.name.startswith("."):
            continue
        if not any(p.suffix.lower() in SUFFIXES for p in folder.iterdir()):
            continue
        pack=slug(folder.name)
        if len(pack)>40:
            raise ValueError("Collection ID must be at most 40 characters")
        if pack in out:
            raise ValueError(f"Duplicate collection ID: {pack}")
        out[pack]=folder
    if len(out)>64:
        raise ValueError("At most 64 collections")
    return out

def publish_asset(tag, asset, digest, target):
    # Immutable releases: reuse a previously published asset only if its bytes match.
    probe=subprocess.run(["gh","release","view",tag,"--json","assets,isDraft"],
                         text=True,capture_output=True)
    if probe.returncode:
        gh("release","create",tag,str(asset),"--target",target,
           "--title",tag,"--notes","Q2 wallpaper collection (data only).",
           "--latest=false")
    info=json.loads(gh("release","view",tag,"--json","assets,isDraft",capture=True))
    if info["isDraft"]:
        raise ValueError(f"Release is draft: {tag}")
    if not any(a["name"]==asset.name for a in info["assets"]):
        raise ValueError(f"Missing asset on existing release: {tag}")
    with tempfile.TemporaryDirectory() as tmp:
        gh("release","download",tag,"--pattern",asset.name,"--dir",tmp)
        actual=hashlib.sha256((Path(tmp)/asset.name).read_bytes()).hexdigest()
        if actual!=digest:
            raise ValueError(f"Immutable asset digest mismatch: {tag}")

def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument("--dry-run",action="store_true")
    args=p.parse_args()
    statepath=ROOT/"assets"/"packs"/"published-v2.json"
    old=json.loads(statepath.read_text()) if statepath.exists() else {}
    new={}
    rows=[]
    for pack,folder in collections(ROOT).items():
        fp=fingerprint(folder)
        previous=old.get(pack,{})
        if previous.get("fingerprint")==fp and previous.get("title")==folder.name and subprocess.run(["gh","release","view",previous["row"].split("\t")[6]],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode==0:
            rows.append(previous["row"])
            new[pack]=previous
            print("Unchanged:",folder.name)
            continue
        # Source fingerprint yields stable versions on retries and does not
        # overwrite an older release when a collection changes.
        version="2-"+fp[:16]
        tag="pack-"+pack+"-"+version
        row=build(folder,pack,version,folder.name,tag)
        print("Prepared:",row)
        if not args.dry_run:
            publish_asset(tag,ROOT/"dist"/(pack+".zip"),row.split("\t")[5],os.environ["GITHUB_SHA"])
        rows.append(row)
        new[pack]={"fingerprint":fp,"title":folder.name,"row":row}
    if not args.dry_run:
        (ROOT/"catalog-v2.txt").write_text("AMBIENT-PACKS-2\n# Published packs only.\n"+"".join(r+"\n" for r in rows),encoding="utf-8")
        statepath.write_text(json.dumps(new,indent=2,sort_keys=True)+"\n",encoding="utf-8")

if __name__=="__main__":
    main()
