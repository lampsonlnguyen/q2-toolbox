# Q2 Toolbox

Central customization app: Wallpapers, Lock Screen, Fonts, Now Playing Backgrounds and Boot Animations.


A shared, public wallpaper library for the Shanling Q2 running [Q2 Pod](https://github.com/DiamondBond/q2-pod). These wallpapers are intended for **any Q2 card app**, including [Q2 Ambient](https://github.com/lampsonlnguyen/q2-ambient), music players, clocks, games, screensavers and other applications that support custom backgrounds.

The library is independent of any application. No GitHub account, API token, or additional firmware service is required to download public packs.

## Lock Screen

Open **Lock Screen** from the Toolbox home menu to preview downloaded wallpapers and add or remove them from the firmware lock screen rotation. The five-image limit includes manually installed images; Toolbox only removes its own exports. Back returns to Toolbox.

## Fonts and Now Playing backgrounds

Extract `toolbox.zip` and, for applying system assets, the optional `toolbox-apply.zip` to the SD card root. Put trusted `.ttf` fonts in `.toolbox/fonts/` and `.png` or `.jpg` images in `.toolbox/backgrounds/` (created on first visit). Select a file or Stock in Toolbox, exit, and open **Library → Apps → Toolbox Apply** to restart the firmware with the saved assets. Background previews are available in Toolbox; Now Playing backgrounds support Minimal and Modern themes. Images are converted to 375×288 PNG. To apply automatically at power-on, explicitly choose **System settings → Power → Boot to → Toolbox Apply**. Hold Play/Pause at power-on to bypass it. The optional takeover helper is separate because the firmware disables Wi-Fi for takeover apps; Toolbox itself retains Wi-Fi for downloads. It never changes boot-target or writes to the firmware partition. To restore stock, select Stock for both items and run Toolbox Apply again. Physical-device validation remains required. See NOTICE-customizer.txt for attribution.

### Custom system fonts

Toolbox can replace Q2 Pod's default system typeface with a user-supplied TrueType font.

1. Install both `toolbox.zip` and `toolbox-apply.zip` from the card app release.
2. Copy a trusted `.ttf` file (up to 8 MiB) into `/.toolbox/fonts/` on the SD card.
3. Open Toolbox → Fonts and select your font.
4. Exit Toolbox and launch **Library → Apps → Toolbox Apply** to restart Q2 Pod with the selected font.
5. To restore the original typeface, select **Stock** in Fonts and run Toolbox Apply again.

For automatic application at startup, select **System settings → Power → Boot to → Toolbox Apply**. Hold Play/Pause during power-on to bypass the takeover.

Only TrueType fonts with the required glyph and metrics tables are accepted; OpenType/CFF fonts and font collections are not supported. Choose a font with glyph coverage appropriate to your language. This replaces the firmware's `default.ttf` asset, not every font or the baked typefaces used by independent card apps.

The selected filename is saved on the SD card in `.toolbox/active_fonts.txt`. Toolbox Apply stages the font in `/tmp/q2-toolbox-custom/font.ttf` and temporarily bind-mounts it over `/release/assets/default/raw/fonts/default.ttf`. The original firmware file is not overwritten. The mount disappears on reboot and is reapplied only when Toolbox Apply runs. Physical-device validation is still required.


## Install the Toolbox card app

Download `toolbox.zip` from the card app release, extract it at the SD card root, then open **Library → Apps → Toolbox**. Enable Wi-Fi before opening the app. The store downloads from GitHub, caches the catalog and thumbnails, and installs verified packs into `/mnt/mmc/lockscreenimage/packs/<id>-<version>/` (the SD card's `/lockscreenimage/packs/` folder). Installed packs remain available offline and independent of the card app's own `.toolbox/` folder.

- Wheel or Previous/Next: browse rows or switch tabs (side buttons switch tabs).
- Centre opens a collection, then opens the highlighted wallpaper in a clean full-screen preview. The gallery displays six thumbnails per page. Play/Pause or the button at the bottom downloads or removes a pack (removal asks first, with Cancel chosen).
- Tap a row to select; tap the selected row to act.
- Play/Pause in the store, or Refresh Catalog in Settings, fetches the catalog; Return backs out or cancels a download. In a full-screen preview, wheel, side buttons or horizontal swipes browse images. Centre shows the temporary name overlay. Installed collections work offline. Remote full-screen previews use 188 × 160 images scaled to the display; installed previews use native resolution. The app looks as Q2 Pod does: it reads the theme, its accent, Light Mode and Rounded Corners, a card theme under Minimal and Modern, and Q2_POPUP for its prompts, in the firmware's typefaces.

Ambient reads completed shared packs automatically at launch and when opening its wallpaper picker. The downloader never modifies native lock-screen images except through the explicit Lock Screen Images export action; Ambient does not modify them. Only the managed `packs/` subtree is used; the ZIP is staged and validated before it becomes visible. Other apps can read the same managed directories without maintaining their own copy.

## Download wallpapers

1. Browse [Releases](https://github.com/lampsonlnguyen/q2-toolbox/releases) or read the [pack catalog](https://raw.githubusercontent.com/lampsonlnguyen/q2-toolbox/main/catalog.txt).
2. Download a pack's ZIP asset and extract it.
3. Copy the desired wallpaper files into the destination documented by your card app. Apps that support the shared library can read the managed `lockscreenimage/packs/` subtree. Other apps may still require their own destination or image format.

Apps that accept PNG rather than RGB565 can use the original artwork in [assets/packs/](assets/packs/) or convert the downloaded files as described below. Only published packs appear in the catalog. A store integration is not required for manual downloads.

## Integrate the library into another card app

### 1. Fetch the shared catalog

```sh
curl --fail --silent --show-error \
  https://raw.githubusercontent.com/lampsonlnguyen/q2-toolbox/main/catalog.txt \
  -o catalog.txt
```

The catalog is UTF-8, tab-separated text. Its first line is `AMBIENT-PACKS-1` (a protocol identifier retained for compatibility, not an application restriction). Ignore blank lines and lines beginning with `#`. Each data row has seven fields:

| Field | Meaning |
| --- | --- |
| id | Stable pack identifier |
| title | Human-readable collection name |
| version | Pack version |
| count | Number of wallpapers, 1–24 |
| bytes | Exact ZIP asset size in bytes |
| sha256 | Lowercase SHA-256 hex digest of the ZIP |
| tag | Immutable release tag |

Construct download URLs from the catalog fields using the following fixed endpoints. The angle-bracket placeholders below are substituted by the client:

| Resource | URL |
| --- | --- |
| Pack ZIP | `https://github.com/lampsonlnguyen/q2-toolbox/releases/download/<tag>/<id>.zip` |
| Thumbnail | `https://raw.githubusercontent.com/lampsonlnguyen/q2-toolbox/main/previews/<id>-<version>.rgb565` |
| Detail preview | `https://raw.githubusercontent.com/lampsonlnguyen/q2-toolbox/main/previews/<id>-<version>-detail.rgb565` |

IDs, versions and tags must match ASCII `[A-Za-z0-9][A-Za-z0-9._-]{0,63}` and must not contain `..`. Do not interpret titles as paths. Cap catalog size at 64 KiB and reject invalid or duplicate entries. Cache the last valid catalog for offline use. New packs and versions can be discovered without rebuilding your app.

### 2. Download and validate a pack

Example for a Linux development machine (replace the example values with those from a published catalog row):

```sh
ID='your-pack-id'
TAG='your-release-tag'
SHA256='digest-from-catalog'
BYTES='size-from-catalog'

curl --fail --location --proto '=https' --proto-redir '=https' \
  --max-filesize 8388608 \
  "https://github.com/lampsonlnguyen/q2-toolbox/releases/download/$TAG/$ID.zip" \
  -o "$ID.zip.part"
test "$(wc -c < "$ID.zip.part")" -eq "$BYTES" &&
  printf '%s  %s\n' "$SHA256" "$ID.zip.part" | sha256sum -c - &&
  mv "$ID.zip.part" "$ID.zip"
```

For on-device integration, use the Q2's existing libcurl with verified HTTPS; follow only expected GitHub HTTPS asset redirects. Stream directly to a temporary file on the SD card, enforce the 8 MiB archive limit independently of Content-Length, verify size and SHA-256, and provide cancellation and reasonable connection/stall timeouts. Do network work outside the audio/render callbacks.

Before extracting, validate every ZIP entry: only flat regular files named `<id>-<image>.rgb565`, each exactly 240,000 bytes; no symlinks, absolute paths, traversal, nested archives, executables or duplicate names (including case-insensitive collisions). Verify entry count against the catalog, limit expanded data to 24 images (5,760,000 bytes), check free space and stage the entire installation before making it visible. Never overwrite user artwork. Record installed pack ID/version so updates and uninstall affect only files owned by your app.

### 3. Render the images

| Asset | Width × height | Exact bytes |
| --- | --- | ---: |
| Full wallpaper | 375 × 320 | 240,000 |
| Store thumbnail | 94 × 80 | 15,040 |
| Detail preview | 188 × 160 | 60,160 |

All assets are raw **RGB565 little-endian**, row-major, top-left origin, two bytes per pixel, with no header or alpha channel. For a landscape canvas, pixel (x,y) begins at byte offset `2 * (y * width + x)`. Decode the channels using:

```c
unsigned v = (unsigned)data[offset] | ((unsigned)data[offset + 1] << 8);
unsigned r = ((v >> 11) & 31) * 255 / 31;
unsigned g = ((v >> 5) & 63) * 255 / 63;
unsigned b = (v & 31) * 255 / 31;
```

Validate file length before accessing pixels. Apps with a native RGB565 landscape buffer may copy directly if their stride and byte order match. The Q2's physical panel is portrait (320 × 375); use your app's existing framebuffer rotation rather than assuming that the file is portrait. Scale or crop for different layouts.

For apps requiring PNG, this offline Python example converts a downloaded full wallpaper using Pillow:

```python
import struct
from pathlib import Path
from PIL import Image

raw = Path("wallpaper.rgb565").read_bytes()
assert len(raw) == 375 * 320 * 2
pixels = [(((v >> 11) & 31) * 255 // 31,
           ((v >> 5) & 63) * 255 // 63,
           (v & 31) * 255 // 31)
          for (v,) in struct.iter_unpack("<H", raw)]
image = Image.new("RGB", (375, 320))
image.putdata(pixels)
image.save("wallpaper.png")
```

### 4. Keep the store lightweight

Download thumbnails only for visible entries, cache them using the pack ID and version, and validate their exact length. Use a placeholder while unavailable. Load full-resolution images only for playback or preview when necessary. Refresh the catalog when the user opens the store or explicitly requests it, not continuously in the background.

Useful Q2 implementation references: [Q2-iPodGames](https://github.com/Carbon-66/Q2-iPodGames) for remote catalogs and C store UI, [Q2 Books](https://github.com/lampsonlnguyen/q2-books) for HTTPS and cancellable downloads, and [Emu Hub](https://github.com/lampsonlnguyen/q2-emuhub) for SHA-256 verification and staged installation. These are reference implementations, not required dependencies.

## Prepare your own wallpapers

Install Pillow (`python3 -m pip install Pillow`). The converter accepts ordinary image files supported by Pillow (PNG, JPEG, WebP, etc.) and writes either PNG or raw RGB565, depending on the output extension.

```sh
# Resize and center-crop to 375x320
python3 tools/convert_wallpaper.py photo.jpg wallpaper.png

# Dark bronze pixel-art effect
python3 tools/convert_wallpaper.py space.jpg saturn.png --pixel-art --palette saturn --brightness 0.75

# Custom palette, finer pixel blocks
python3 tools/convert_wallpaper.py photo.jpg custom.png --pixel-size 2 --palette '#101010,#39465a,#839ba8,#d8e0e6'

# Adaptive 16-color pixel art
python3 tools/convert_wallpaper.py photo.jpg pixel.png --pixel-art --colors 16 --pixel-size 5

# Portrait and raw RGB565 output
python3 tools/convert_wallpaper.py photo.jpg portrait.rgb565 --portrait --fit contain

python3 tools/convert_wallpaper.py --list-palettes
```

Options: `--fit crop|contain|stretch`, `--portrait`, `--pixel-art`, `--pixel-size 1–32`, `--colors 2–256`, `--palette` (named or custom), `--dither`, `--brightness`, `--saturation`, and `--background`. Palette presets include midnight, saturn, ocean, forest, sunset, astra and grayscale. Pixel art is a raster stylization (downsample, quantize, nearest-neighbor upscale), not AI redrawing. The default resize preserves colors; the original input is never overwritten.

Run converter tests with `python3 -m unittest discover -s tools -p 'test_convert_wallpaper.py'`.

## Automatically publish collections

Add PNG, JPEG or WebP images to a collection folder under `assets/packs/` (for example `assets/packs/World Travel/`) and push to main. The **Publish wallpaper collections** workflow builds changed collections, generates individual and cover previews, publishes immutable data-only GitHub releases and verifies their ZIP digests before committing the catalog and previews. Existing unchanged packs are reused. Folder names remain display titles; normalized IDs such as `world-travel` are used in URLs. Each v2 collection may contain 1–40 images; names must be unique after normalization. Use the Actions workflow's manual Run workflow button to retry a failed publication. A non-fast-forward catalog push fails safely; rerun against the latest main.

Content releases use `pack-<id>-<version>` tags and do not replace the latest card app release. Versions are derived from the source fingerprint. Old released packs and previews remain available, but removed source collections disappear from the current catalog on successful publication.

Individual image previews are available under `previews/<id>/<version>/manifest.json`. Manifest schema 1 contains the pack ID, version and an array of images with id, name, file, thumbnail and preview fields. Thumbnail and preview paths are relative to that manifest directory. Sizes remain 94 × 80 and 188 × 160 RGB565. The card app uses the manifest for remote collection galleries and individual previews.

## Publish a pack manually

Place original PNG artwork in `assets/packs/<id>/` (1–24 images, unique ASCII filenames; only artwork you have rights to distribute). With Python 3 and Pillow installed, run:

```sh
python3 tools/build_pack.py <id> <version> "Pack title" <release-tag>
```

The script creates `dist/<id>.zip` of 375 × 320 RGB565 images, generates both versioned previews, and prints a catalog row. The first PNG in sorted filename order supplies the previews. Upload the ZIP to the specified GitHub release, then commit the previews and catalog row to main. Never change an existing release asset; use a new version and tag. Artwork is converted offline, so clients do not need PNG decoding or resizing to browse or install.

## Artwork rights

Check the artwork's associated license or attribution before redistributing it in another app or bundle. Public repository access alone does not establish a license for every image. Contributors should provide the source, author and redistribution terms for their artwork.

## Current status

The standalone downloader, catalog, pack builder and converter are available in source. The content publishing workflow maintains the live catalog independently of app releases; support in other apps depends on their shared-folder integration.

### Shared favorites

My Wallpapers includes All Wallpapers and Favourites. In a downloaded full-screen preview press Play/Pause to toggle a favourite, or tap the heart on the visible overlay. The shared file `lockscreenimage/packs/.favorites.tsv` stores one `pack-id/image-id` per line (ASCII, no version, sorted). Other clients may read it without copying artwork. Favorites survive pack updates; missing images are ignored. The store does not delete a favorite reference when a pack is removed so it can return after reinstall.

### Updates and storage

The Updates tab lists installed collections whose advertised version differs. Installing the current version validates and commits it before retiring older managed versions of the same collection; failed downloads retain the existing pack. Old folders containing unexpected user files are preserved. Favorites are version-independent. Settings (the dots, top right) shows installed image bytes, preview-cache bytes and free SD space, with a confirmed Clear Preview Cache action that preserves catalog, favorites and all artwork. Play/Pause on the home screen refreshes the catalog.

### System language

Wallpapers reads `[Q2POD] LANG` from `/mnt/data/config.ini` and loads exact shared label rows (`key == English`) from `/mnt/data/q2-lang-<code>.tsv`. There are no app-specific translation files. Missing labels and unsupported glyphs fall back to English. Collection and image names are content metadata and are not translated. English and Western European text is drawn in the faces of `fonts/`, baked by `tools/font.py` from Liberation Sans and TeX Gyre Heros at the sizes the app uses. A text with any other letter is drawn in the compact glyphs the build generates from Noto Sans (Latin, Vietnamese, Greek, Cyrillic, Japanese, Korean and Chinese), at one size; source font files are not packaged. Complex script shaping is not implemented. Building locally requires Pillow, fontTools, fonts-noto-core and fonts-noto-cjk.

## RGBA8888 packs (protocol v2)

New clients fetch `catalog-v2.txt` (`AMBIENT-PACKS-2`), with the same seven TSV fields. Versions begin `2-` and full images end `.rgba8888`: 375 × 320, 480,000 bytes, row-major R,G,B,A bytes, opaque alpha 255. A v2 pack can contain up to 40 images and its ZIP can be at most 16 MiB. A full 40-image pack expands to 19,200,000 bytes. Collection covers and individual previews stay RGB565. The old `catalog.txt` remains frozen for v1 clients. Existing installed v1 packs remain readable; installing a v2 update retires safe older versions and preserves stable favorites. Native custom lock-screen picker expects image files, not a guaranteed raw-file interface; export PNG for firmware selection. Converter accepts `.rgba8888` output.

### Clickwheel sensitivity

The app reads Q2 Pod's `[Q2POD] WHEELSENSITIVITY` at launch (default 50%, 28 raw units per step). Raw travel is accumulated using the same 140 ms idle reset as Ambient, discarding partial travel on reversal or button/touch input. Timing uses datagram arrival, not rendering time; partial movement does not trigger a redraw. No extra acceleration is applied to menus or wallpaper galleries.

### Lock Screen Images

Open My Wallpapers → Lock Screen Images to browse downloaded artwork. Highlight an image and press Play/Pause or tap Add to Lock Screen to export a full-resolution 375 × 320 PNG. Selected images have a check mark; repeat to remove the app-owned export. Centre opens a full-screen preview, where Play/Pause also toggles the selection. Select up to five custom pictures total, including any existing manual PNG/JPG files. The app never overwrites manual files or changes the currently selected firmware lock screen. After exporting, open Q2 Pod's Lock Screen settings and choose a picture. Exports remain independent of downloaded packs; removing a pack does not delete its exported lock-screen image. Exports whose source is no longer installed can be removed manually from the card's lockscreenimage folder.

## Boot animations

Open **Boot Animations** from the Toolbox menu to browse thumbnails and download a selected animation. GIFs and matching JPEG previews are installed into the SD card’s `.q2/bootanimations/` folder. Apply them from Q2 Pod’s Startup Screen setting. Add GIFs directly to `assets/boot_animations/`. The publishing workflow validates compatible GIFs (375×320, at most 512 KiB and 3 seconds, maximum 15 FPS), generates RGB565 store previews and updates the catalog in the same directory. GIFs are not recompressed. The installed wallpaper pack path `lockscreenimage/packs/` is unchanged.
