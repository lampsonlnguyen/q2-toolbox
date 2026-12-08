# Q2 Toolbox

Central customization app: Wallpapers, Lock Screen, Fonts, Now Playing Backgrounds and Boot Animations.


A shared, public wallpaper library for the Shanling Q2 running [Q2 Pod](https://github.com/DiamondBond/q2-pod). These wallpapers are intended for **any Q2 card app**, including [Q2 Ambient](https://github.com/lampsonlnguyen/q2-ambient), music players, clocks, games, screensavers and other applications that support custom backgrounds.

The library is independent of any application. No GitHub account, API token, or additional firmware service is required to download public packs.

## Lock Screen

Open **Lock Screen** from the Toolbox home menu to preview downloaded wallpapers and add or remove them from the firmware lock screen rotation. The five-image limit includes manually installed images; Toolbox only removes its own exports. Back returns to Toolbox.

## Fonts and Now Playing backgrounds

Extract `toolbox.zip` and, for applying system assets, the optional `toolbox-apply.zip` to the SD card root. Put trusted `.ttf` fonts in `.toolbox/fonts/` and `.png` or `.jpg` images in `.toolbox/backgrounds/` (created on first visit). Select a file or Stock in Toolbox, exit, and open **Library → Apps → Toolbox Apply** to restart the firmware with the saved assets. Background previews are available in Toolbox; Now Playing backgrounds support Minimal and Modern themes. Images are converted to 375×288 PNG. To apply automatically at power-on, explicitly choose **System settings → Power → Boot to → Toolbox Apply**. Hold Play/Pause at power-on to bypass it. The optional takeover helper is separate because the firmware disables Wi-Fi for takeover apps; Toolbox itself retains Wi-Fi for downloads. It never changes boot-target or writes to the firmware partition. To restore stock, select Stock for both items and run Toolbox Apply again. Physical-device validation remains required. See NOTICE-customizer.txt for attribution.

## Install the Toolbox card app

Download `toolbox.zip` from the card app release, extract it at the SD card root, then open **Library → Apps → Toolbox**. Enable Wi-Fi before opening the app. The store downloads from GitHub, caches the catalog and thumbnails, and installs verified packs into `/mnt/mmc/lockscreenimage/packs/<id>-<version>/` (the SD card's `/lockscreenimage/packs/` folder). Installed packs remain available offline and independent of the card app's own `.toolbox/` folder.

- Wheel or Previous/Next: browse rows or switch tabs (side buttons switch tabs).
- Centre opens a collection, then opens the highlighted wallpaper in a clean full-screen preview. The gallery displays six thumbnails per page. Play/Pause or the button at the bottom downloads or removes a pack (removal asks first, with Cancel chosen).
- Tap a row to select; tap the selected row to act.
- Play/Pause in the store, or Refresh Catalog in Settings, fetches the catalog; Return backs out or cancels a download. In a full-screen preview, wheel, side buttons or horizontal swipes browse images. Centre shows the temporary name overlay. Installed collections work offline. Remote full-screen previews use 188 × 160 images scaled to the display; installed previews use native resolution. The app looks as Q2 Pod does: it reads the theme, its accent, Light Mode and Rounded Corners, a card theme under Minimal and Modern, and Q2_POPUP for its prompts, in the firmware's typefaces.

Ambient reads completed shared packs automatically at launch and when opening its wallpaper picker. The downloader never modifies native lock-screen images except through the explicit Lock Screen Images export action; Ambient does not modify them. Only the managed `packs/` subtree is used; the ZIP is staged and validated before it becomes visible. Other apps can read the same managed directories without maintaining their own copy.

## Content source

All wallpaper packs, boot GIFs, catalogs and previews are maintained by [q2-wallpapers](https://github.com/lampsonlnguyen/q2-wallpapers). Toolbox alone builds the card application. Content updates require no Toolbox release.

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

Open **Boot Animations** from the Toolbox menu to browse thumbnails and download a selected animation. GIFs and matching JPEG previews are installed into the SD card’s `.q2/bootanimations/` folder. Apply them from Q2 Pod’s Startup Screen setting. GIFs are hosted and automatically validated in [q2-wallpapers](https://github.com/lampsonlnguyen/q2-wallpapers). The installed wallpaper pack path `lockscreenimage/packs/` is unchanged.
