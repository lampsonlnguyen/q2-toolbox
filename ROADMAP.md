# Q2 Toolbox — Reduced Go scope

Target: Shanling Q2 running Q2 Pod. The owner's scope reduction supersedes the earlier full Customizer-parity plan (M1–M10). Existing v0.5.0-beta.1 releases remain unchanged.

## Product scope

```text
Toolbox
├── Wallpapers (Browse / My Wallpapers / Updates)
├── Lock Screen
├── Fonts (System Font / CJK Font)
├── Now Playing (Background / Default Album Art / Page Indicator Colors)
└── Startup Screen (Boot Logo / Boot Animation)
```

- [x] Remove standalone Appearance, Languages, Charging Animation and Settings from the root menu.
- [x] Stop activation of retired icon packs and native list backdrops; stop importing language and charging packs. Preserve original files and backup records. Detach only owned old icon overlays when applying supported features.
- [x] Retain independent page indicators, stock restoration and existing color palettes. Remove Follow Icon Pack from visible choices; legacy explicit follow selections resolve to the saved color palette if available.
- [x] Use exit confirmation instead of the separate Apply Changes menu. The internal Go apply/rollback engine and hidden helper remain necessary for retained features; no additional exposed customization workflow. Wallpaper browser storage/cache tools remain where they already existed.
- [x] Verify new scoped build ([CI passed](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48715605269)).
- [ ] Verify physical-device behavior.

## Requirements

Go only, CGO_ENABLED=0. One visible Toolbox app. No firmware changes without explicit authorization. Root bootanimations/ only; never scan the old hidden GIF directory. No destructive deletion of user content or modifications to xImage/rootfs. Preserve ownership, backups and recovery. Never change boot-target silently. Native Q2 Pod owns language and theme management.

## Existing implementation and remaining verification

| Feature | Implementation | Remaining verification |
| --- | --- | --- |
| Wallpapers / favourites / updates | Existing, tested | Device browsing, downloads, storage |
| Lock screen exports | Existing, tested | Active lock screen is selected in firmware |
| System and CJK fonts | M3 plus adapted PR #6: streaming reads, 16 MiB fonts, five font sizes and persistent CJK restore | Physical rendering and language pack conflicts |
| Now Playing background and default album art | Legacy overlay and seven artwork sizes | Native layout/theme compatibility, all hardware targets |
| Page indicator colors | M5 scoped layout patch, independent restoration | Actual firmware layout variants |
| Static boot logo | M4 native card source and restore | Card sync and cold boot |
| Boot animations | Verified catalog, looping preview, supported helper | Activation, cold boot, firmware fallback |
| Apply/restore engine | M2 transactional overlays, persistent receipts | Physical mount, flash, recovery |

## v0.8.0-beta.1

- [x] Size custom fonts by cap height (Default = stock's capitals); CJK fallback at stock's line per em, never Font Size.
- [x] Theme Fonts: system font over bold.ttf and classic-light.ttf, each sized to its face.
- [x] Firmware-equivalent font checks; preview parser failures no longer reject a font.
- [x] Detach Customizer's own leftover mounts before an apply.
- [x] Apply from inside Toolbox via firmware `handover`; exit review is Apply / Don't Apply; helper always hidden.
- [ ] Firmware `handover` merged upstream ([DiamondBond/q2-pod#750](https://github.com/DiamondBond/q2-pod/pull/750)).
- [ ] Verify sizing, Theme Fonts and hand-over on a Q2.

## v0.8.0-beta.5

- [x] No root. Without handover the helper is the Apply Toolbox Changes row and Toolbox's home says to run it while changes wait (Diamond's suggestion); with handover it is hidden and Apply runs it.
- [ ] Verify on a Q2 (2.0.1): row after a card scan, message, apply.

## Retired work

M4 list backdrop, M5 general icon packs, M6 custom languages and charging animations, M7 standalone auto-apply/restart/reset/storage settings are out of scope. Do not resume them without the owner explicitly requesting them. The firmware's existing language, theme and boot controls are not replaced. Storage management remains an existing wallpaper-browser action, not a top-level section.

Persistent backdrops applied by older betas are not silently changed. Restore them using the older beta's Stock action with the original theme selected before upgrading. Old saved files and receipts remain intact. Prior icon mounts are removed only when ownership is verified.

## Next steps

- [x] Run Go race tests, MIPS cross-build and ZIP/ELF checks for the reduced scope; all passed.
- [ ] Verify remaining menus, exit confirmation, hidden takeover compatibility, legacy selections, stock restoration and preview performance.
- [ ] Test remaining features on Q2Emulator and physical Q2, including both Now Playing layouts, firmware theme differences and reboot recovery.
- [ ] Measure app size and memory; optimize only retained features.
- [ ] Publish v0.6.0-beta.1 (owner authorized; release workflow pending). Do not label stable before real-device validation.

## Historical validation

M1–M5 were implemented and CI-tested in the larger v0.5.0-beta.1 beta. [Release build](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48707849444) passed; [M5 build](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48706688933) passed. These results do not establish physical-device acceptance or validate this scope-reduction commit.

## PR #6 integration

Font-size options, stream-based font selection/preview/migration and scrollbars are integrated into the current transaction engine. Preserve verified backups, firmware language-pack ownership, and five-category scope. Use the existing audited Go SFNT renderer with ReaderAt instead of the parallel handwritten rasterizer. Full streaming apply and on-device memory/performance validation remain outstanding. No firmware changes.
