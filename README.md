# Q2 Wallpapers

Public wallpaper packs for Q2 Ambient. The store reads `catalog.txt` from main. Packs are immutable GitHub release ZIP assets. No account or token is needed on the Q2.

## Publish a pack

Place original PNG artwork in `packs/<id>/` (1–24 images, unique ASCII filenames; only artwork you have rights to distribute). Run `python3 tools/build_pack.py <id> <version> "Pack title" <release-tag>` with Pillow installed. The script creates a ZIP of 375x320 little-endian RGB565 images in dist, generates versioned 94x80 and 188x160 previews, and prints a TSV catalog row. Upload the ZIP to the specified GitHub release, then commit previews and the catalog row to main. Never change an existing release asset: use a new version and tag.

Catalog columns: id, title, version, count, bytes, SHA-256, release tag. First line: AMBIENT-PACKS-1. The store can cache the catalog and previews for offline browsing. No packs are listed until their assets have been published.

Artwork is converted offline, so the Q2 does not need to decode or resize images to browse or install.
