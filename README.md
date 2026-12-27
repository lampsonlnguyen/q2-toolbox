# Q2 Toolbox

A Go card app for the Shanling Q2 running [Q2 Pod](https://github.com/DiamondBond/q2-pod). One place to browse wallpapers, manage lock screen images, customize fonts, Now Playing and startup artwork.

**Latest beta:** [v0.8.0-beta.5](https://github.com/lampsonlnguyen/q2-toolbox/releases/tag/v0.8.0-beta.5). Physical-device acceptance is pending.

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
│   ├── Font Size (XL / L / Default / S / XS)
│   └── Theme Fonts (On / Off)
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

Download the [latest toolbox.zip](https://github.com/lampsonlnguyen/q2-toolbox/releases/latest) and extract to the microSD root. The ZIP holds only `.toolbox/`, as an App Store install does. Open Library → Apps → Toolbox. Toolbox runs as a normal card app (no root) with Q2 Pod's own Wi-Fi. At each start it writes its apply helper, `.toolbox-apply/`, to the card root; the helper does the root work while Q2 Pod is paused, then Q2 Pod starts again. On Q2 Pod 2.0.1 the helper is the **Apply Toolbox Changes** row in Library → Apps (it appears after Q2 Pod's next card scan: a restart, USB storage or an App Store job): choose **Apply** when you leave Toolbox, then run that row. Toolbox keeps saying so on its home screen while changes are waiting. On Q2 Pod with the `handover` capability ([DiamondBond/q2-pod#750](https://github.com/DiamondBond/q2-pod/pull/750)) the helper is hidden and Apply runs it straight away. If Toolbox is removed, the App Store also removes the helper (`removes=`), or the helper removes itself the next time it runs. Toolbox does not alter the boot target automatically.

**Before upgrading from v0.5.0-beta.1:** if you previously applied a list backdrop, select Stock for that backdrop with the old version while its original native theme is selected, then apply. The new version does not apply or automatically remove persistent native backdrops. Existing files and ownership receipts are preserved; retired icon overlays are detached only when owned by Toolbox. Language and charging selections are no longer applied or imported. Existing files are not deleted.

## Wallpapers and lock screen

- Browse public [q2-wallpapers](https://github.com/lampsonlnguyen/q2-wallpapers) collections, thumbnails and full-screen previews; download verified packs.
- My Wallpapers includes All Wallpapers, Favourites and installed collections; installed artwork works offline. Updates are verified and staged before replacing managed versions. Unexpected user files are preserved.
- Use the wallpaper browser's three-dot menu for storage, catalog refresh and preview-cache cleanup. Shared installed packs and favourites work with compatible apps including Q2 Ambient.
- Lock Screen exports installed pictures as 375×320 PNGs in `lockscreenimage/`. Add/remove only Toolbox-owned exports; up to five custom images including manual files. Select the active picture in native Q2 Pod Lock Screen settings.

## Fonts, Now Playing and startup

| Feature | SD card source | Behavior |
| --- | --- | --- |
| System Font | `.toolbox/fonts/` | TrueType TTF up to 16 MiB (the firmware's own checks; fonts the preview renderer can't read still apply), font preview, temporary overlay of default.ttf and, with Theme Fonts on, bold.ttf and classic-light.ttf; Stock restores |
| CJK Font | `.toolbox/cjk-fonts/` or fonts/ | TTF up to 16 MiB/64 tables, sample glyph coverage, persistent fallback, beside a language pack's own; Stock removes it |
| Now Playing Background | `.toolbox/backgrounds/` | PNG/JPEG, crop to 375×288, legacy overlay primarily for Minimal/Modern |
| Default Album Art | `.toolbox/covers/` | PNG/JPEG, generates seven stock sizes for missing artwork |
| Page Indicator Colors | Built-in presets or existing validated dots.txt palettes | Stock and independent colors; scoped layout patch retains other widgets and alpha |
| Boot Logo | `.toolbox/boot-logos/` | 320×375 JPEG ≤512 KiB published to Q2Pod/boot/boot-logo.jpg; firmware syncs on card mount |
| Boot Animation | `bootanimations/` | Online/local GIFs, 375×320, ≤512 KiB, ≤3 seconds, looping preview before selection |

Font Size offers XL (130%), L (115%), Default (100%), S (90%) and XS (80%). Q2 Pod draws a face at pixel height ÷ (ascent − descent), so a font is sized by its line, not its em: Toolbox gives a custom font the line that puts its capitals at stock's share (183 of 299), so **Default looks the size of stock** whatever the font's own spacing, and the other sizes scale from there. A font with no cap height falls back to stock's line per em. Stock + a size scales stock's own line; Stock + Default removes the overlay. The CJK fallback always gets stock's line per em, as a language pack's cjk.ttf has, and never takes Font Size: it is persistent while the system font overlay is not. Physical sizing and RAM use remain unverified on a Q2.

**Theme Fonts** (on by default): Classic draws its labels in classic-light.ttf, and bold labels (Modern's Now Playing title) use bold.ttf, so replacing default.ttf alone leaves those unchanged. With Theme Fonts on, the system font also replaces both, sized to each face's capitals. What is staged for them is the font cut to the characters Q2 Pod draws from those faces (Latin, Greek, Cyrillic, Vietnamese, punctuation), 50–300 KB of RAM each, so a CJK font of any size works; other characters come from default.ttf. A font without Basic Latin is not used for them. The firmware assumes those faces have their own character sets, so characters your font lacks there draw blank.

**Trimming large fonts:** Desktop CJK fonts are often 10–25 MB, which uses more RAM (System Font) or `/mnt/data` space (CJK Font). To subset a `.ttf`/`.ttc` down to ~2–5 MB locally in your browser (zero upload) with Q2-native sizing, you can use [Q2 Font Trimmer](https://wansimon91-eng.github.io/q2-font-trimmer/) ([source](https://github.com/wansimon91-eng/q2-font-trimmer)).

Customizer's leftover mounts (from opening Customizer, or Boot to → Customizer) are detached before an apply; with Boot to → Customizer they return at the next power-on.

Fonts share their libraries and retain independent selections. CJK fallback is for missing stock glyphs, not replacement of every glyph. On Q2 Pod 2.0.4 and later (the `cjkcustom` capability) the CJK font is a file of its own, /mnt/data/q2-cjk-custom.ttf, which Q2 Pod reads before a language pack's, so the two can be installed together. Older firmware has one file for both, /mnt/data/q2-cjk.ttf: Toolbox backs up what was there, and Q2 Pod puts a language pack's font back over it at the next card mount. Use trusted fonts; structural validation cannot establish safety of every glyph. System font does not replace independent apps' baked fonts.

System fonts, background, artwork and page-dot overlays are temporary: a restart returns them to stock. To keep them, set System settings → Power → Boot to → Apply Toolbox Changes, which reapplies them at every power-on before Q2 Pod starts (hold Play/Pause while powering on to skip it once). CJK uses persistent backups. Choose Stock in the relevant selector to restore. Older Now Playing background overlays without a baseline snapshot must first be restored to Stock before changing page dots. The new release does not activate legacy icon packs; old dot-only palettes can still be selected independently.

For boot GIFs, Centre starts the looping preview, Centre again sets the animation, Back cancels. A supported helper prepares the next startup; on older firmware select it in native Display → Appearance → Startup Screen. Never use the old hidden .q2/bootanimations folder. Boot logo and animation remain separate.

## Controls

Wheel/Previous/Next move the selection. Centre opens or selects. Touch selects and opens rows. Play/Pause performs context-specific refresh, rescan, favorite or export actions. Back returns to the parent; at the root, pending customizations open a review that lists them with two choices: **Apply** (first) and **Don't Apply**, which leaves Toolbox and keeps your choices for later. Back on the review stays in Toolbox. Home rows show what each is set to, an orange dot marking a change not yet applied. While the apply helper runs it shows each change and its result, then Q2 Pod starts again. The hidden engine preserves validation, ownership checks, rollback and pending state. It does not rewrite firmware partitions.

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

1. In Toolbox, choose Stock for each customization, back out and choose Apply. This matters for the CJK font and the boot logo, which stay after a restart.
2. If System settings → Power → Boot to is set to Apply Toolbox Changes, set it back to Q2 Pod.
3. Remove Toolbox in the App Store, or delete `.toolbox/` from the card. On Q2 Pod 2.0.1 and later the App Store's Remove also deletes `.toolbox-apply/` (`removes=` in Toolbox's q2app).
4. Delete `.toolbox-apply/` from the card. If step 2 was skipped, the helper deletes itself at the next power-on instead.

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
