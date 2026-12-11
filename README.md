# Q2 Toolbox

A centralized customization card app for the Shanling Q2 running [Q2 Pod](https://github.com/DiamondBond/q2-pod). Browse downloadable artwork, manage lock screen images, switch system fonts and Now Playing backgrounds, and download startup animations from one application.

**Current beta: [v0.4.0-beta.1](https://github.com/lampsonlnguyen/q2-toolbox/releases/tag/v0.4.0-beta.1)** — automated tests, MIPS build and package checks passed. Physical-device validation of the integrated beta is still required.

See the [development roadmap](ROADMAP.md) for the Go-only consolidation plan, grouped menu design, Customizer v2 feature parity, and release gates. Firmware changes are deferred until app-side implementation is complete. The menu below describes the current/previous beta rather than the planned grouped menu.

## Features

| Menu | Functionality |
| --- | --- |
| Wallpapers | Browse collections, preview images, download verified packs, manage favourites, updates and storage |
| Lock Screen | Preview installed wallpapers and add or remove Toolbox-owned lock screen exports (five custom images total) |
| Fonts | Select local TrueType fonts or restore the stock font |
| Now Playing Backgrounds | Select local PNG/JPEG images, preview them and restore stock backgrounds (Minimal and Modern themes) |
| Default Album Art | Choose a local image for albums without embedded artwork |
| Boot Animations | Download and play a full-screen preview of a startup GIF |

Toolbox uses the firmware's theme, accent, light mode, rounded corners and clickwheel sensitivity. More customization categories can be added independently of the wallpaper store.

## Installation

On firmware advertising `toolboxapply`, selecting a font, background or default cover (including Stock) saves it; Apply Changes requests the existing firmware takeover lifecycle. The main ZIP includes the hidden companion; the separate helper ZIP remains for older installations. Boot persistence is still opt-in through Power → Boot to → Toolbox Apply.

1. Download [toolbox.zip](https://github.com/lampsonlnguyen/q2-toolbox/releases/download/v0.4.0-beta.1/toolbox.zip).
2. Extract it to the root of your microSD card, preserving the hidden `.toolbox/` directory.
3. For default album art, system fonts and Now Playing backgrounds, also download and extract [toolbox-apply.zip](https://github.com/lampsonlnguyen/q2-toolbox/releases/download/v0.4.0-beta.1/toolbox-apply.zip). The helper is optional for wallpapers, lock screens and GIF downloads.
4. Enable Wi-Fi and open **Library → Apps → Toolbox**.

If upgrading from the old Wallpapers card app, remove the old app separately if you no longer need it. Do not delete `lockscreenimage/packs/` or your exported lock screen images: Toolbox reuses that shared library. Old app caches are not migrated automatically.

## Main menu (development branch)

```text
Toolbox
├── Wallpapers
├── Lock Screen
├── Fonts → System Font / CJK Font
├── Now Playing → Background / Default Album Art / Page Indicator Colors
├── Appearance → List Background / Icon Packs
├── Startup Screen → Boot Logo / Boot Animation
├── Languages
├── Charging Animation
└── Settings → Auto-Apply / Apply Changes / Restart / Reset / Storage
```

Apply Changes appears only when changes are pending. Unimplemented activation paths are explicitly marked; preview and preparation do not imply activation. Existing font and background directories are shared by their related selectors, retaining category-local precedence for older selections. The legacy import runs once per successful migration, with Play/Pause to rescan. Validated v2 covers, logos, languages, icon and charging packs are imported without overwriting existing assets. Undocumented state.conf selections and unsupported font formats are left untouched. The pending marker survives app restarts and clears only after the helper succeeds. The unified apply engine stages font/background/cover changes together, checks mount ownership and rolls back previous overlays on failure. The last apply result is recorded in apply-status.json; a reusable persistent-file backup primitive is not yet connected to additional categories. Expanded activation remains a later milestone.

### Controls

| Control | Action |
| --- | --- |
| Clickwheel | Move selection |
| Centre | Open selected category, collection or preview; select font/background |
| Previous / Next | Move between menu entries or images; switch tabs in wallpaper store |
| Play/Pause | Context-dependent: refresh catalog, download/remove pack, toggle favourite or lock screen image, rescan local customization files |
| Back / Return | Return to previous screen or cancel supported downloads |
| Touch | Tap to select; tap selected row to open; swipe in wallpaper previews |

## Wallpapers

The Browse tab downloads a public collection catalog from [q2-wallpapers](https://github.com/lampsonlnguyen/q2-wallpapers). No account or API token is needed. Open a collection to see its six-thumbnail gallery; Centre opens a full-screen preview. Use the bottom action or Play/Pause to install a pack. Pack removal requires confirmation.

Installed collections work offline. Remote detail previews are 188 × 160 pixels, scaled to the display; installed previews use native resolution. My Wallpapers contains All Wallpapers, Favourites and installed collections. Use the heart or Play/Pause in a downloaded full-screen preview to toggle a favourite.

The Updates tab shows installed packs with newer advertised versions. Downloads are bounded, verified against SHA-256 and expected sizes, staged and validated before installation. Older managed versions are retired only after successful installation; folders with unexpected user files are preserved.

Open the three-dot settings menu for catalog refresh, storage usage and preview-cache cleanup. Clearing preview cache does not delete artwork, favourites or the catalog.

Downloaded packs are shared with compatible applications such as [Q2 Ambient](https://github.com/lampsonlnguyen/q2-ambient). Favourites are stored by stable pack/image ID in `lockscreenimage/packs/.favorites.tsv` and survive pack updates.

## Lock Screen

1. Download a wallpaper collection first.
2. Open **Toolbox → Lock Screen**.
3. Highlight a wallpaper and press Play/Pause or choose **Add to Lock Screen**.
4. Open the firmware's Lock Screen settings to select an exported picture.

Toolbox exports full-resolution 375 × 320 PNGs. Selected wallpapers have a check mark; repeat the action to remove a Toolbox-owned export. Up to five custom images are allowed, including manually installed PNG/JPG files. Toolbox does not overwrite manual files or change the firmware's currently selected picture. Exports survive source-pack removal; orphaned exports can be removed manually from the card's `lockscreenimage/` folder.

## Fonts and Now Playing backgrounds

During the first successful migration, Toolbox imports the original Customizer’s complete compatible font and background library and saved selections if no corresponding Toolbox selection exists. Existing Toolbox selections (including Stock) are preserved. The original `.customizer/` installation is left untouched. Conflicting files are reported rather than overwritten. On compatible firmware, Centre saves the selection, Back returns to the menu, and Apply Changes requests application; older firmware keeps the existing boot-helper route.

Install the optional **Toolbox Apply** helper before using these system customization features.

| Type | Place files here (SD card root) | Supported input |
| --- | --- | --- |
| Fonts | `.toolbox/fonts/` | Trusted TrueType `.ttf` files |
| Backgrounds | `.toolbox/backgrounds/` | `.png`, `.jpg`, `.jpeg` |

Folders are created when opening the customization menu. Use Play/Pause to rescan after adding files.

### Change the system font

Open Fonts, select a font with Centre, exit Toolbox, choose **System settings → Power → Boot to → Toolbox Apply**, and restart. The firmware restarts with the saved selection. Select Stock to restore the original font, then run the helper again. Font validation checks the TrueType header and required tables; it is not a guarantee of complete glyph coverage or font safety.

System TrueType files must be no larger than 8 MiB. CJK fallback TTF files may be up to 16 MiB with at most 64 tables. Both selectors share font libraries and display a live Go-rendered sample with glyph coverage. Select a CJK font under Fonts → CJK Font, then Apply Changes; it overrides the persistent fallback only for stock-dropped CJK characters. Stock restores the previous file or its absence, using a verified backup in `/mnt/data/.q2-toolbox-backups/`. A conflicting language pack blocks activation rather than being overwritten. The firmware may resync a subsequently installed language pack; external changes are not overwritten on restore. Use trusted fonts only. Physical validation is pending. OpenType/CFF and font collections are not supported. The selected filename is stored in `.toolbox/active_fonts.txt`; the helper stages the font in `/tmp/q2-toolbox-custom/font.ttf` and bind-mounts it over `/release/assets/default/raw/fonts/default.ttf`. This does not replace independent card apps' baked fonts. The mount is temporary and must be reapplied after reboot.

### Change the Now Playing background

Open Now Playing Backgrounds, browse local images using the live preview and choose one with Centre. Choose Toolbox Apply in Power → Boot to and restart to activate it. Backgrounds are center-cropped and converted to 375 × 288 PNGs. This customization is intended for **Minimal and Modern** themes only. Select Stock and run Toolbox Apply again to restore the original background.

### Apply at every boot

In Q2 Pod, choose **System settings → Power → Boot to → Toolbox Apply**. The helper applies saved customizations before the firmware UI starts and exits back to Q2 Pod. Hold Play/Pause while powering on to bypass the selected boot app for that session; choose Q2 Pod in Boot to to disable automatic application.

The helper is hidden from Library → Apps but remains available in Power → Boot to. On firmware without q2animprep, select a downloaded GIF in System settings → Display → Appearance → Startup Screen. Toolbox uses only the root `bootanimations/` folder; the old hidden GIF directory is ignored.

The helper uses temporary bind mounts rather than rewriting firmware files. It patches only root background properties of the live Now Playing layout, preserving child widgets and translations. It does not write the boot-target setting. The separate helper is necessary because takeover mode disables Wi-Fi, while the ordinary Toolbox app needs Wi-Fi for content downloads.

## Boot Animations

Open **Toolbox → Boot Animations**. Saved GIFs in `/bootanimations/` appear first and work offline. Tap a GIF or press Centre to start its looping preview. Press Back to cancel. Press Centre again or tap the bottom bar to set the animation. With the toolboxapply firmware capability, Toolbox exits to prepare the animation through the hidden helper and the player UI restarts. The animation plays on the next boot. Older builds with q2animprep use that utility. Otherwise use **Display → Appearance → Startup Screen** to finish selection.

The content library validates 375 × 320 GIFs with a maximum 512 KiB file size, 3-second duration and approximately 15 FPS. GIF data is verified against the catalog digest before installation. Downloads are saved to `bootanimations/`.

## Storage layout

```text
SD card/
├── .toolbox/
│   ├── q2app
│   ├── q2-toolbox
│   ├── icon.png / icon-40.png / pane.png
│   ├── cacert.pem
│   ├── ui-glyphs.bin
│   ├── fonts/
│   ├── backgrounds/
│   ├── active_fonts.txt
│   ├── active_backgrounds.txt
│   └── cache/
├── .toolbox-apply/           # optional helper
│   ├── q2app
│   └── q2-toolbox-apply
├── lockscreenimage/
│   ├── exported PNG images
│   └── packs/
│       ├── .favorites.tsv
│       └── <id>-<version>/
└── bootanimations/
    ├── *.gif
    └── *.jpg
```

To uninstall safely, restore Stock for fonts, backgrounds and default album art, run Toolbox Apply, and set Boot to back to Q2 Pod before removing the app/helper directories. Shared artwork, favourites, exported lock screens and downloaded animations remain independent of Toolbox.

## Planned integrated customization (Beta 2)

Beta 1 still uses the separate optional Toolbox Apply card app. This design is proposed, not yet implemented or released. Firmware-side work is tracked in [Q2 Pod PR #724](https://github.com/DiamondBond/q2-pod/pull/724), alongside the startup GIF feature.

The goal is one installation ZIP and one visible Toolbox entry, with two internal execution roles:

- **Toolbox:** normal card-app mode with Wi-Fi for browsing, downloads and previews.
- **Internal apply helper:** firmware-managed takeover mode for local system changes, without a separate user-facing app or installation step.

Users should be able to select and apply fonts, Now Playing backgrounds, lock screens and startup animations directly in Toolbox. The proposed firmware request saves playback state, stops the UI and conflicting services cleanly, runs the helper, and restarts Q2 Pod when it exits. The firmware restores the prior Wi-Fi preference. Changes that do not need a restart should avoid one where supported.

### Firmware integration and security

The existing [takeover mechanism](https://github.com/DiamondBond/q2-pod/blob/main/docs/boot.md#apps-that-take-over-the-device) starts takeover apps through firmware navigation and disables Wi-Fi. Hidden takeover apps still appear in Boot to; hiding the existing helper or launching it as a child process is not a supported handover.

The proposed API must be generic, require explicit user authorization, validate the requesting app and registered helper, reject arbitrary executable paths and shell commands, and preserve watchdog, playback and service lifecycle handling. Toolbox must not forcibly kill demo or bypass firmware handover. Missing helpers, invalid requests and unsupported firmware must fail safely. Exact API syntax and minimum firmware version remain pending upstream implementation.

### Compatibility and migration

Until firmware support is available, follow the Beta 1 instructions above. Existing wallpaper packs, favourites and content endpoints remain unchanged. The integrated package should preserve saved customizations, safely retire the separate helper entry and avoid changing Boot to preferences without consent. Automatic reapplication after cold boot needs a supported firmware lifecycle hook or equivalent; temporary bind mounts alone do not persist across power cycles.

### Acceptance tests

- One visible Toolbox entry and one ZIP; no separate helper in Apps or Boot to.
- Wi-Fi downloads before and after handover; offline application of downloaded assets.
- Direct activation and restoration of all four customization categories; invalid assets leave previous settings intact.
- Safe firmware return, playback recovery, missing-helper and interrupted-operation recovery, and compatibility with existing takeover apps.
- Physical-device validation of cold boot, repeated application and recovery before claiming integrated support.

## Repository architecture

| Repository | Responsibility |
| --- | --- |
| [q2-toolbox](https://github.com/lampsonlnguyen/q2-toolbox) | Card UI, download logic, local management, customization, tests, MIPS packaging and application releases |
| [q2-wallpapers](https://github.com/lampsonlnguyen/q2-wallpapers) | Original wallpaper/GIF assets, catalog generation, thumbnails, immutable pack ZIPs and automatic content publishing |

The content repository has no card app source on main. Adding artwork or GIFs there does not require rebuilding Toolbox. This separation also preserves the shared wallpaper protocol for other apps.

### Content endpoints

- [Current v2 catalog](https://raw.githubusercontent.com/lampsonlnguyen/q2-wallpapers/main/catalog-v2.txt)
- [Legacy v1 catalog](https://raw.githubusercontent.com/lampsonlnguyen/q2-wallpapers/main/catalog.txt)
- [Boot GIF catalog](https://raw.githubusercontent.com/lampsonlnguyen/q2-wallpapers/main/assets/boot_animations/catalog.txt)
- [Content releases](https://github.com/lampsonlnguyen/q2-wallpapers/releases)

Catalogs use seven tab-separated fields: ID, title, version, image count, ZIP size, SHA-256, release tag. V2 (`AMBIENT-PACKS-2`) uses 375 × 320 RGBA8888 images (480,000 bytes), up to 40 per pack and a 16 MiB ZIP limit. Legacy RGB565 packs remain supported. Thumbnails use RGB565. Toolbox includes fallback catalog snapshots and caches the last valid remote catalog.

To contribute artwork, place images in `assets/packs/<collection>/` or GIFs in `assets/boot_animations/` in q2-wallpapers. Its publishing workflow validates content, builds ZIPs and previews, and updates catalogs. See the [content repository README](https://github.com/lampsonlnguyen/q2-wallpapers#readme) for contribution details.

## Theme, language and controls

Toolbox follows the firmware appearance and reads `[Q2POD] WHEELSENSITIVITY` (default 50%) from `/mnt/data/config.ini`. Wheel motion accumulates with a 140 ms idle reset. System language uses `[Q2POD] LANG` and shared label files in `/mnt/data/q2-lang-<code>.tsv`. Missing labels fall back to English; collection names are not translated. Embedded bitmap faces and generated Noto glyphs support Latin, Vietnamese, Greek, Cyrillic and CJK scripts; complex-script shaping is not implemented. The system font selection is separate from Toolbox's own embedded UI fonts.

## Build from source

On Ubuntu 24.04 / WSL with Go 1.22 or later:

```sh
git clone https://github.com/lampsonlnguyen/q2-toolbox.git
cd q2-toolbox
sudo apt-get update
sudo apt-get install -y python3-pil python3-fonttools fonts-noto-core fonts-noto-cjk zip unzip file ca-certificates
go test -race ./...
python3 -m unittest discover -s tools -p 'test_*.py'
sh build.sh
```

Output: `dist/toolbox.zip` and `dist/toolbox-apply.zip`. The build targets Linux MIPS little-endian, static Go with soft-float and the Q2 NaN-2008 ELF flag. GitHub Actions runs tests, cross-compiles, verifies ZIP integrity and ELF metadata, then publishes tagged releases (beta tags are prereleases).

## Beta limitations and testing

- Integrated system font/background changes require the optional takeover helper and physical-device validation.
- Now Playing backgrounds are intended for Minimal and Modern themes.
- Fonts and Now Playing background files are locally supplied; a dedicated online font catalog is not implemented.
- Lock screen and boot animation selection is completed in firmware settings after export/download.
- Existing customizer mounts from another app are not overwritten automatically.
- No exact minimum firmware version or hardware performance measurements have been established for this beta.

Please report issues with firmware version, theme, reproduction steps and relevant logs via [GitHub Issues](https://github.com/lampsonlnguyen/q2-toolbox/issues).

## Attribution

Font and Now Playing customization behavior is adapted from [q2-customizer](https://github.com/wansimon91-eng/q2-customizer), introduced to the Q2 Pod app catalog in [PR #704](https://github.com/DiamondBond/q2-pod/pull/704). See [NOTICE-customizer.txt](NOTICE-customizer.txt) and packaged font notices. Wallpaper content and artwork rights are maintained in q2-wallpapers.

## Default Album Art

Copy trusted PNG or JPEG images (up to 8 MiB) to `.toolbox/covers/`, select one under Default Album Art, then run Toolbox Apply. The helper generates seven square default-cover sizes and temporarily bind-mounts them over existing firmware assets. Select Stock and run the helper again to remove the overlays. Physical-device asset-path verification is pending. Failed mounting may restore stock rather than the previous custom cover.

### Static boot logo and native list backdrop

Choose Startup Screen → Boot Logo or Appearance → List Background, then Settings → Apply Changes. A logo is normalized to 320×375 JPEG (≤512 KiB) and saved to `/Q2Pod/boot/boot-logo.jpg` on the card. Q2 Pod synchronizes this source at card mount; the new logo appears on the following power-on after synchronization. Stock restores the original card source or its absence. The internal logo is firmware-managed, not directly written by Toolbox. Animated GIFs remain independent in the card root `bootanimations/`.

The list backdrop is normalized to 375×320 opaque RGB PNG (≤128 KiB). It requires an already selected installed native theme, and updates only that theme's `backdrop.png` and matching internal copy. Toolbox never changes `THEME_ID`, theme.txt or unrelated theme assets. Stock restores the original backdrop or absence. If the theme has changed, reselect the original theme before restoring. External file changes stop the apply rather than being overwritten. Card and flash updates are separately journaled; partial failures remain pending for retry. Physical device synchronization and rendering are not yet verified.

### Icon packs and page indicator colors

Appearance → Icon Packs selects a folder inside `.toolbox/icons/` (validated legacy packs are imported from `.customizer/icons/`). PNG/GIF names must match regular firmware image targets, with matching dimensions and format. Up to 512 assets and 16 MiB of encoded data per pack; GIFs are fully decoded after frame and pixel bounds checks. Dedicated cover, Now Playing background and charging targets take priority; reserved entries are ignored. Active quick-settings glyphs must be white, and bar.png must be 375×30. Minimal can render icons monochrome. Select Stock to detach Toolbox-owned icon mounts; other apps' mounts are not removed.

Now Playing → Page Indicator Colors offers Stock, Follow Icon Pack (default), built-in color presets, and any imported pack with a two-line dots.txt. The independent selector overrides pack colors when explicitly selected. Only the named slide_indicator1 style color values are patched, retaining alpha and all unrelated widgets. Both known Now Playing layouts and known geometry variants are supported when present. If a pre-M5 background overlay lacks its original layout snapshot, first set Background to Stock and apply before choosing indicator colors. Apply Changes commits temporary overlays together. Hardware rendering remains unverified.
