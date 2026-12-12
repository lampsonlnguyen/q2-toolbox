# Q2 Toolbox

A Go card app for the Shanling Q2 running [Q2 Pod](https://github.com/DiamondBond/q2-pod). One place to browse wallpapers, manage lock screen images, customize fonts, Now Playing and startup artwork.

**Published beta:** [v0.5.0-beta.1](https://github.com/lampsonlnguyen/q2-toolbox/releases/tag/v0.5.0-beta.1). The simplified scope below describes the development branch after that release. Physical-device acceptance is pending.

<!-- q2-readme-screenshots:start -->
## Screenshots

Actual app renderer output captured in the desktop host test environment.

<p align="center">
  <img src="docs/screenshots/home.png" alt="Home" width="240">
  <img src="docs/screenshots/fonts.png" alt="Fonts" width="240">
  <img src="docs/screenshots/now-playing.png" alt="Now Playing" width="240">
</p>

<p align="center">
  <img src="docs/screenshots/startup.png" alt="Startup" width="240">
</p>
<!-- q2-readme-screenshots:end -->

## Main menu

```text
Toolbox
├── Wallpapers
├── Lock Screen
├── Fonts
│   ├── System Font
│   ├── CJK Font
│   └── Font Size (XL / L / Default / S / XS)
├── Now Playing
│   ├── Background
│   ├── Default Album Art
│   └── Page Indicator Colors
└── Startup Screen
    ├── Boot Logo
    └── Boot Animation
```

The separate Appearance, Languages, Charging Animation and Settings menus have been retired. Native Q2 Pod owns system language and themes. Existing wallpaper storage/cache tools remain in the wallpaper browser. No separate user-facing apply/settings workflow is required; select changes and press Back out of Toolbox to confirm application when needed.

## Installation and compatibility

Download the [latest toolbox.zip](https://github.com/lampsonlnguyen/q2-toolbox/releases/latest) and extract to the microSD root. The ZIP holds only `.toolbox/`, as an App Store install does. Open Library → Apps → Toolbox. At each start Toolbox writes its apply helper, `.toolbox-apply/`, to the card root. Firmware advertising `toolboxapply` hides this helper from Library → Apps and launches it when you confirm Apply inside Toolbox. It uses the existing Go binary, applies your selections as root, and restarts Q2 Pod. On older firmware the helper remains visible as **Apply Toolbox Changes** after the next card scan (restart, USB storage, or App Store install/removal), so customizations can still be applied. Upgrading or downgrading firmware updates the manifest on the next Toolbox launch. If Toolbox is removed, the helper removes itself the next time it runs. Toolbox does not alter the boot target automatically.

**Before upgrading from v0.5.0-beta.1:** if you previously applied a list backdrop, select Stock for that backdrop with the old version while its original native theme is selected, then apply. The new version does not apply or automatically remove persistent native backdrops. Existing files and ownership receipts are preserved; retired icon overlays are detached only when owned by Toolbox. Language and charging selections are no longer applied or imported. Existing files are not deleted.

## Wallpapers and lock screen

- Browse public [q2-wallpapers](https://github.com/lampsonlnguyen/q2-wallpapers) collections, thumbnails and full-screen previews; download verified packs.
- My Wallpapers includes All Wallpapers, Favourites and installed collections; installed artwork works offline. Updates are verified and staged before replacing managed versions. Unexpected user files are preserved.
- Use the wallpaper browser's three-dot menu for storage, catalog refresh and preview-cache cleanup. Shared installed packs and favourites work with compatible apps including Q2 Ambient.
- Lock Screen exports installed pictures as 375×320 PNGs in `lockscreenimage/`. Add/remove only Toolbox-owned exports; up to five custom images including manual files. Select the active picture in native Q2 Pod Lock Screen settings.

## Fonts, Now Playing and startup

| Feature | SD card source | Behavior |
| --- | --- | --- |
| System Font | `.toolbox/fonts/` | Trusted TTF up to 16 MiB, actual font preview, temporary system font overlay, Stock restores |
| CJK Font | `.toolbox/cjk-fonts/` or fonts/ | TTF up to 16 MiB/64 tables, sample glyph coverage, persistent fallback at /mnt/data/q2-cjk.ttf, verified original backup and restore |
| Now Playing Background | `.toolbox/backgrounds/` | PNG/JPEG, crop to 375×288, legacy overlay primarily for Minimal/Modern |
| Default Album Art | `.toolbox/covers/` | PNG/JPEG, generates seven stock sizes for missing artwork |
| Page Indicator Colors | Built-in presets or existing validated dots.txt palettes | Stock and independent colors; scoped layout patch retains other widgets and alpha |
| Boot Logo | `.toolbox/boot-logos/` | 320×375 JPEG ≤512 KiB published to Q2Pod/boot/boot-logo.jpg; firmware syncs on card mount |
| Boot Animation | `bootanimations/` | Online/local GIFs, 375×320, ≤512 KiB, ≤3 seconds, looping preview before selection |

Font Size offers XL (130%), L (115%), Default (100% Q2-normalized metrics), S (90%) and XS (80%). Selecting a size adjusts private staged TTF copies; originals are unchanged. Without a saved size, custom font metrics are preserved. Stock + Default removes the system font overlay. Stock CJK restores the original owned fallback or leaves unmanaged fonts alone. A legacy mounted system font without a stock snapshot may require Stock + Default and apply before choosing a stock size. Font selection, previews and migration use bounded random-access/streamed file reads; apply retains existing bounded transactional byte buffers. Physical sizing and RAM usage remain unverified.

Fonts share their libraries and retain independent selections. CJK fallback is for missing stock glyphs, not replacement of every glyph. Conflicting language packs block CJK activation. Use trusted fonts; structural validation cannot establish safety of every glyph. System font does not replace independent apps' baked fonts.

System fonts, background, artwork and page-dot overlays are temporary: a restart returns them to stock. To keep them, set System settings → Power → Boot to → Apply Toolbox Changes, which reapplies them at every power-on before Q2 Pod starts (hold Play/Pause while powering on to skip it once). CJK uses persistent backups. Choose Stock in the relevant selector to restore. Older Now Playing background overlays without a baseline snapshot must first be restored to Stock before changing page dots. The new release does not activate legacy icon packs; old dot-only palettes can still be selected independently.

For boot GIFs, Centre starts the looping preview, Centre again sets the animation, Back cancels. A supported helper prepares the next startup; on older firmware select it in native Display → Appearance → Startup Screen. Never use the old hidden .q2/bootanimations folder. Boot logo and animation remain separate.

## Controls

Wheel/Previous/Next move the selection. Centre opens or selects. Touch selects and opens rows. Play/Pause performs context-specific refresh, rescan, favorite or export actions. Back returns to the parent; at the root, pending customizations open a review that lists them, with Keep Pending first and Apply under it. Home rows show what each is set to, an orange dot marking a change not yet applied. While the apply helper runs it shows each change and its result. On compatible firmware Apply restarts Q2 Pod automatically; otherwise open Library → Apps → Apply Toolbox Changes. The hidden engine preserves validation, ownership checks, rollback and pending state. It does not rewrite firmware partitions or forcibly kill the UI.

## Storage and migration

The app creates its local asset directories when needed. Existing compatible Customizer fonts, backgrounds, covers and logos are imported non-destructively; dots.txt colors can be imported without copying the rest of a retired icon pack. Existing selections and user files are preserved. Undocumented legacy state.conf is not interpreted. No new language or charging packs are imported.

```text
SD/
  .toolbox/        app, assets, selections, cache, receipts
  .toolbox-apply/  apply helper (written by Toolbox)
  lockscreenimage/ exported images and shared packs
  bootanimations/  downloaded/local GIFs
  Q2Pod/boot/      firmware-owned boot logo source
```

To uninstall:

1. In Toolbox, choose Stock for each customization, back out and choose Apply, then on older firmware only open Library → Apps → Apply Toolbox Changes. This matters for the CJK font and the boot logo, which stay after a restart.
2. If System settings → Power → Boot to is set to Apply Toolbox Changes, set it back to Q2 Pod.
3. Remove Toolbox in the App Store, or delete `.toolbox/` from the card. App Store removal deletes only `.toolbox/`.
4. On older firmware tap Apply Toolbox Changes once more to remove the orphaned helper; on compatible firmware delete `.toolbox-apply/` from the card manually. If step 2 was skipped, the helper deletes itself at the next power-on instead.

Shared artwork and backups are kept. For a previously applied retired native backdrop use the previous beta to restore it before removing the old app.

## Development

[ROADMAP.md](ROADMAP.md) records the current reduced scope. Build with Go 1.22+ on Ubuntu 24.04 / WSL:
```sh
sudo apt-get install -y python3-pil python3-fonttools fonts-noto-core fonts-noto-cjk zip unzip file ca-certificates
go test -race ./...
python3 -m unittest discover -s tools -p 'test_*.py'
sh build.sh
```

Outputs dist/toolbox.zip, holding only .toolbox/ (the apply helper is written by the app, apply_helper.go). The binary is static Go (CGO_ENABLED=0), Linux MIPS little-endian soft-float with the NaN-2008 ELF flag. GitHub Actions verifies the build and packages. Actual rendering and reboot behavior still require physical Q2 testing.

## Attribution

Font and background behavior adapted from [q2-customizer](https://github.com/wansimon91-eng/q2-customizer); see NOTICE-customizer.txt and packaged font/rendering notices. Wallpaper and animation content is maintained independently in q2-wallpapers.
