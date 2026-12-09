# Q2 Toolbox development roadmap

Target: Shanling Q2, Q2 Pod 2.0.0+ and Q2Emulator. Adapt the Customizer v2 handoff to the existing Go Toolbox architecture. All unchecked items are proposed or awaiting validation; no release dates are committed.

## One-app integration

The user installs one `toolbox.zip` and opens **Toolbox**. Selecting or restoring a customization there should complete the operation, including any required firmware restart. The current release uses a separately installed takeover helper for fonts, backgrounds and default covers.

| Feature | Available on main | Acceptance for the integrated release |
| --- | --- | --- |
| Lock screen | Export or remove owned images, with a five-image limit | Select the active picture through the firmware picker logic. Verify the running lock screen and selection after reboot. Removing the active export must select a valid fallback. |
| System font | Select a validated TTF or Stock and apply through the helper | Apply and restore from Fonts. Verify multilingual text and recovery after an invalid selection. |
| Boot animation | Preview and activate a downloaded GIF on firmware with the compatible q2animprep commands (PR #5) | Verify the selected animation on next power-on, provide an in-app Default action and retain previews on unsupported firmware. |
| Now Playing background | Preview a local image and apply through the helper | Apply or restore from its menu and verify the result in each supported theme. |
| Default album art | Generate seven cover sizes and apply through the helper | Apply or restore from its menu. Verify each firmware view with an album missing artwork and one with embedded art. |
| Wallpapers | Browse, download, update and manage packs and favourites | Preserve installed content, previews and favourites across upgrade and restore. |

### Delivery order

1. Add the firmware operations for selecting an active lock screen and cleanly handing off from Toolbox for changes that require a UI restart. Detect support at runtime. Keep GIF activation on the existing compatible firmware path.
2. Connect the Toolbox controls and internal helper. Show success only after application completes. Surface failures and preserve a usable setting after interruption. Verify playback position and Wi-Fi preference across handoff.
3. Migrate from the two-ZIP beta. Preserve saved selections and user files. Handle an existing helper selected as the boot target before retiring its entry. Keep the existing working apply route on older firmware.
4. Verify opt-in reapplication after a cold boot, the Play/Pause bypass, Stock restoration and startup with the SD card removed. The integrated release requires all four. Record the firmware revision and hardware results before retiring the separate helper.

## P0 — Safety and compatibility
- [ ] Never modify xImage, rootfs.squashfs or the firmware partition. Use validated, owned temporary bind mounts and atomic staging.
- [ ] Verify stock restoration, SD removal, power loss, missing assets, mount conflicts and partial failures. Persistent /mnt/data overrides need explicit backups and restoration; SD removal alone may not restore them.
- [ ] Verify upstream asset paths, theme constraints and firmware versions.
- [ ] Validate on physical Q2 and Q2Emulator; emulator CAP_SYS_ADMIN restrictions require a gated emulator-only fallback or mock with restoration, never direct firmware writes on hardware.

## P1 — Fonts and integrated application (Beta 2)
- [ ] Validate existing default.ttf TrueType selection, 8 MiB limit, stock restore and multilingual rendering on hardware.
- [ ] Add font previews, glyph coverage guidance and actionable validation errors.
- [ ] Investigate global CJK font override (/mnt/data/q2-cjk.ttf), separate from default.ttf; verify TTF/OTF compatibility, memory usage and native theme 128 KiB font limit.
- [ ] Implement one ZIP and one visible app with firmware-managed apply helper, using a supported firmware handoff. PR #724 concerned startup GIFs, a separate capability.
- [ ] Provide explicit Auto-Apply on Boot toggle, preserve bypass and recovery, and reapply saved overlays before demo starts. Measure against the handoff's ~0.1 s overlay target. Do not change boot-target without consent.
- [ ] Preserve Wi-Fi preference, playback state and normal card-app lifecycle; retain beta 1 fallback on unsupported firmware.

## P2 — Backgrounds, boot artwork and languages
- [ ] Reconcile existing 375×288 Now Playing background with native theme support: handoff specifies playing.png up to 375×294, backdrop.png 375×320, each <=131072 bytes; verify upstream and prefer native theme mechanism.
- [ ] Add list backdrop customization and independent stock restoration.
- [ ] Add static boot logo (320×375 RGB JPEG, /mnt/data/boot-logo.jpg if supported), separate from existing startup GIFs.
- [ ] Add custom language TSV import and restore (/mnt/data/q2-lang-*.tsv if supported).
- [ ] Validate Minimal, Modern and Compact themes, light mode and rounded corners; preserve existing assets and settings.

## P3 — Default album art and icon packs
- [x] Generate seven square default cover variants: play_defaultcover 166, default_album_big 98, default_album_flow 160, default_album_home 290, default_album_small 52, default_bigcover 292, default_smallcover 140 pixels.\n- [ ] Verify all seven target filenames and rendered covers on hardware.
- [ ] Import validated PNG/GIF icon packs with matching firmware asset names; stage in RAM and bind-mount only allowlisted destinations.
- [ ] Support Now Playing page dots via two #RRGGBB values in dots.txt; patch verified slide_indicator1 fields only and reject unknown layouts.
- [ ] Account for Minimal monochrome icons, Modern/Compact full color, white active quick-settings icons and 375×30 bar.png.
- [ ] Support at least 512 tracked mounts where resources permit (handoff proposes raising C MAX_MOUNTS from 256 to 512; Go Toolbox need not introduce that constant). Stress-test full packs and cleanup.

## P4 — Charging animation and recovery UI
- [ ] Support big_charge1.png through big_charge12.png, 190×190, after verifying upstream asset paths.
- [ ] Add clean Restart Q2 Pod and confirmed Reset All to Stock actions using supported lifecycle mechanisms.
- [ ] Restore only Toolbox-owned mounts and persistent backups; preserve user artwork, favorites and unrelated app settings.

## P5 — Packaging, documentation and release
- [ ] Remove redundant customization mechanisms where native firmware features suffice.
- [ ] Keep normal Toolbox network access independent of takeover application; preserve shared wallpaper and GIF catalog compatibility.
- [ ] Document SD layout, formats, size limits, installation, recovery, emulator differences and known limitations.
- [ ] Exclude copyrighted fonts and unlicensed artwork; maintain attribution.
- [ ] Run Go tests, MIPS build, ELF/package checks, emulator smoke tests and real-device acceptance tests before stable release. Verify MIPS32r2 little-endian NAN2008 ABI against the supported toolchain; the handoff's Zig C build command is reference only.
- [ ] Publish versioned ZIP assets and release notes after validation.

## Release gates

Beta 1: existing wallpaper, lock screen, boot GIF, font and background functionality; physical-device validation remains outstanding.

Beta 2: integrated application and safe boot lifecycle, contingent on upstream support.

Later milestones: additional customization categories, large icon packs, reset and stable packaging. Mark tasks complete only after implementation and relevant tests; record firmware version and device test evidence.
