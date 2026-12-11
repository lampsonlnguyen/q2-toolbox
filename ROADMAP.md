# Q2 Toolbox — Go consolidation and Customizer parity roadmap

Target: Shanling Q2, Q2 Pod 2.0.0+ and Q2Emulator. This supersedes the earlier firmware-first and C-port plans. No release dates are committed.

## Non-negotiable requirements

- Develop on `main` in Go with `CGO_ENABLED=0`. Port all Customizer functionality to Go; use its C source and v2 handoff as references only. Do not resume the C port or add a C/CGo customization daemon. Host-side build tools may remain Python/shell.
- One visible Toolbox app, one primary installation ZIP, one customization engine. The hidden takeover companion may invoke the same Go executable; keep the existing supported fallback until a replacement is verified.
- Finish app-side implementation and tests before proposing additional firmware changes. Use existing supported firmware capabilities; never fake activation when a capability is absent.
- Preserve all existing wallpaper browsing, previews, downloads, favourites, updates, storage management, lock screen exports and customization features.
- Download, browse and preview startup GIFs exclusively in `/mnt/mmc/bootanimations/`. Ignore `.q2/bootanimations/` completely: no scan, fallback, import, migration or deletion.
- Never modify xImage, rootfs.squashfs or firmware partitions. Preserve unrelated user files, firmware preferences and other apps' customizations. No unconditional unmounts or forced demo termination.

## Target menu and interaction design

```text
Toolbox
├── Wallpapers
│   ├── Browse / My Wallpapers / Updates
│   └── All Wallpapers / Favourites (inside My Wallpapers)
├── Lock Screen
├── Fonts
│   ├── System Font
│   └── CJK Font
├── Now Playing
│   ├── Background
│   ├── Default Album Art
│   └── Page Indicator Colors
├── Appearance
│   ├── List Background
│   └── Icon Packs
├── Startup Screen
│   ├── Boot Logo
│   └── Boot Animation
├── Languages
├── Charging Animation
└── Settings
    ├── Auto-Apply on Boot
    ├── Apply Changes (when pending)
    ├── Restart Q2 Pod
    ├── Reset All to Stock
    └── Storage Management
```

- Keep wallpaper and lock screen purposes distinct, backed by the same installed library. Retain the existing wallpaper tabs and gallery behavior; route any existing storage shortcut to the same Settings screen rather than implementing a second one.
- Use data-driven menu identifiers and a navigation stack, not numeric index routing. Back returns to the parent category; wheel, button and touch navigation remain consistent. Display current selections and pending status.
- Centre previews or selects as appropriate; selecting saves the desired state. Batch changes through a single conditional Apply Changes action, with an explicit apply/discard-or-keep-pending choice on exit when necessary. Avoid redundant Save & Return entries, unnecessary restarts and silent application.
- Keep unfinished categories hidden or clearly marked unavailable until their apply/restore path is implemented. A prepared file is not an active customization.

## Baseline and status

Status refers to implementation on Go main, not physical-device acceptance.

| Feature | Current baseline | Remaining acceptance |
| --- | --- | --- |
| Wallpapers | Browse, preview, verified downloads, favourites, updates, storage | Regression tests after consolidation |
| Lock screen | Owned exports/removal, five-image limit | Native active selection/fallback when supported |
| System font | TTF selection and temporary bind mount | Font preview, apply/restore hardware tests |
| Now Playing background | Image preview, legacy 375×288 overlay | Resolve overlap with native theme backgrounds; preserve theme/layout behavior |
| Default album art | Seven generated cover sizes and bind mounts | Hardware target and rendering checks |
| Boot GIF | Catalog, root-folder download, preview, existing apply/fallback paths | Verify actual activation, Default and recovery |
| Legacy Customizer import | Font/background library and selections | Versioned migration implemented for documented asset libraries; state.conf selections remain unverified |
| Batch selection | Saved selections and conditional Apply Changes (persistent pending marker) | Unified pending/apply lifecycle |
| CJK font | Selection and TTF validation | Actual safe apply/restore and preview |
| Boot logo | 320×375 JPEG preparation | Actual safe apply/restore |
| List backdrop | 375×320 PNG and selected native theme apply/restore | Physical device and theme-switch checks |
| Languages | Basic TSV validation | Full format validation, activation and restore |
| Icon packs | Pack validation | Target resolution, bounded mounts and restore |
| Page indicator colors | dots.txt validation within icon packs | Independent control and safe combined layout patch |
| Charging animation | Twelve-frame validation | Actual safe apply/restore |
| Auto-apply / restart / reset | Existing boot helper route; incomplete lifecycle | Complete app-side controls and safe recovery |

## Phase 1 — Remove redundancy and establish regression coverage (first)

**Progress:** grouped UI, asset registry, shared libraries, pending marker, original/v2 asset migration and storage consolidation are implemented. The initial M1 revision [`8d8f729`](https://github.com/lampsonlnguyen/q2-toolbox/commit/8d8f729c76828eace8435ed33a9715297ac1712b) passed [Go race tests, cross-build and package checks](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48639969098). The subsequent v2 migration and [wheel/touch regression build](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48640636127) also passed. Physical-device validation remains outstanding. The undocumented v2 state.conf grammar is the only known source-format blocker for automatic legacy selection migration.

- [x] Replace the flat, hardcoded menu in `toolbox_ui.go` with the grouped model above. Add tests for parent/back navigation, scroll pagination, touch and wheel behavior, selection indicators and conditional apply controls.
- [x] Consolidate `saveSelection`, `validateExtra`, `prepareExtra` and related validation into a shared asset registry/pipeline (kind, source, validation, preview, preparation, target and restore policy). Unknown kinds fail closed.
- [x] Decode each image once per preparation operation; centralize bounded decoding, crop/scale, orientation, RGB conversion, PNG/JPEG encoding and previews. Fix missing backdrop/logo preview rendering. Retain only the current preview; additional caching is deferred.
- [x] Use a shared background library for Now Playing and list backgrounds with independent selections; reuse font files for system/CJK selections where compatible. Preserve existing paths and marker compatibility through a non-destructive migration, not duplicate asset copies.
- [x] Replace repeated original font/background imports with a versioned migration and explicit rescan; preserve stock markers and legacy files.
- [x] Extend migration to documented v2 cover, boot-logo, language, icon and charging asset libraries; fonts/backgrounds already share libraries. Preserve existing files and report conflicts.
- [ ] Migrate v2 state.conf selections only after its actual grammar is available; the handoff does not specify keys or values. Unsupported OTF/CFF files remain untouched.
- [x] Route the Settings storage entry and wallpaper shortcut to the same cache/storage screen; update menu documentation. Preserve shared `lockscreenimage/packs/` data and favourites. Keep GIFs strictly in the root bootanimations directory.
- [x] Run existing and new Go regression tests and confirm pure-Go MIPS build and package compatibility. M1 CI passed; device validation remains separate.

## Phase 2 — Unified Go apply/restore engine

**Progress:** the current font/background/cover paths now use one transaction with preflight, bounded staging, mount ownership checks, rollback to previous overlays and recovery of interrupted transactions. The card records desired/prepared/last-applied/failed state. A separate reusable persistent-file backup/restore primitive is implemented with content/mode receipts, but not yet connected to feature-specific firmware operations. Pack planning reserves dedicated image targets; pack application and combined page-dot patching remain Phase 3 work. Transaction locking and a 32 MiB staged-plan limit are included. **Verified:** [`ab0c695`](https://github.com/lampsonlnguyen/q2-toolbox/commit/ab0c695c8b334e5194af960ac27a154f05f6211d) passed [Go race tests, MIPS build, ZIP and ELF validation](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48693470949). The M2 engine foundation is ready for M3 feature wiring. Physical mount/flash verification, the combined page-dot patch and activation of the new categories remain outstanding; no firmware changes have been made.

- [x] Define desired, prepared, applied and failed states with durable pending selections, structured errors and an explicit apply plan. Preflight all assets/targets and stage atomically before mutation; record ownership and recover interrupted operations.
- [x] Centralize existing font, cover and background bind mounts in a locked transaction engine with allowlisted targets, preflight, bounded staging and rollback.
- [ ] Wire icon/charging and persistent override features to the shared engine after firmware-specific checks.
- [x] Implement reusable persistent-file backup/restore primitive with original bytes/mode/absence, verified receipts and interrupted-write reconciliation; refuse external changes. SD removal alone does not restore persistent /mnt/data changes.
- [ ] Connect that primitive to feature-specific firmware operations and verify on hardware.
- [x] Share one layout patching pipeline between Now Playing background and page indicator colors; use original layout snapshots and reject unknown widget structures.
- [x] Add pack planning with reserved background/cover/charging destinations, duplicate-target rejection and capacity for 512 icon assets alongside dedicated targets.
- [ ] Validate the full pack lifecycle and memory/cleanup on the Q2; integrate the planner with actual icon/charging apply operations.
- [x] Reuse one Go executable for the app and internal apply mode. Keep Wi-Fi downloads separate from privileged takeover work. No new firmware changes in this phase.

## Phase 3 — Finish every Customizer feature in Go

**M3 source progress:** global CJK fallback selection and stock restoration use the persistent engine, with the firmware's 16 MiB font / 64-table limit, storage reserve and language-pack conflict detection. System/CJK live previews use the pinned pure-Go x/image TrueType renderer and report sample glyph coverage. **Verified:** the initial M3 revision [`490d00c`](https://github.com/lampsonlnguyen/q2-toolbox/commit/490d00c6a7ad552e653adab3b6253c2f1d0f68cb) passed [Go race tests, cross-build and packaging](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48702344931). Follow-up [`f19952d`](https://github.com/lampsonlnguyen/q2-toolbox/commit/f19952d3172c0bc7244c0618713ad1cd7fb2b5c8) checks existing backup receipts and restoration space before modifying overlays; [Follow-up CI](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48702485429) also passed. Actual device rendering, language sync and internal storage behavior remain unverified. Overlay and persistent changes commit separately; a persistent failure reports the already-applied overlay state. Use trusted fonts; sample coverage and structural checks do not guarantee every glyph is safe for firmware rendering. Next implementation milestone after M3: M4 (boot logo and list background).

### Fonts
- [x] System and CJK font previews, sample glyph coverage and validation errors. System TTF limit currently 8 MiB; CJK fallback uses `/mnt/data/q2-cjk.ttf` (16 MiB/64 tables; reserve at least 16 MiB internal space), not the native theme's 128 KiB limit; reject conflicting language packs. Do not accept unsupported OTF/CFF/TTC merely by extension.
- [x] Implement independent system-font overlay and global CJK fallback apply/restore through the shared engine.
- [ ] Verify multilingual rendering, language-pack sync behavior, flash space and rollback on hardware.

**M4 source progress:** static boot logo selection publishes the native card source and restores its prior contents or absence; firmware performs the internal synchronization at card mount. Native list backdrop activation updates only an already-selected installed theme's card file and internal picture copy, with content ownership receipts and theme scoping. No configuration or firmware modifications. A native theme must already be selected; creating/selecting a new theme and native Now Playing background integration remain deferred. Card and internal commits are separate; failed operations remain pending. **Verified:** [`e509c54`](https://github.com/lampsonlnguyen/q2-toolbox/commit/e509c54c725c5126d2b12d25cf4a98e62197375a) passed [Go race tests, MIPS cross-build, ZIP and ELF checks](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48703425951). Host tests cover logo/backdrop apply and restore, native Minimal/Modern/Compact theme bases, external changes and interrupted card receipts. Physical synchronization and rendering remain unverified. Next implementation milestone: M5 — icon packs and page indicator colors.

**M5 source progress:** icon packs and independent page-indicator colors are wired into the transactional Go overlay engine. Known Now Playing layouts are parsed as AWTK widget trees for scoped dot edits; original layout snapshots allow independent background/dot restoration. Existing pre-M5 background overlays without snapshots must first be restored to Stock before applying custom dots. Native Now Playing theme-picture migration remains outstanding. **Verified:** [`f4b056d`](https://github.com/lampsonlnguyen/q2-toolbox/commit/f4b056de206ec9ea8dd565742c37162d560c22e5) passed [Go race tests, MIPS cross-build, ZIP and ELF validation](https://github.com/lampsonlnguyen/q2-toolbox/actions/runs/48706688933). Host tests cover icon pack switching, stock restoration, mismatched icon targets, active glyph contrast, full GIF validation, scoped dot edits, preserved alpha and independent background/dot restore. Actual firmware layouts and rendering, mount capacity and theme variants remain unverified on hardware. Next implementation milestone: M6 — languages and charging animations.

### Now Playing and Appearance
- [ ] Prefer supported native theme mechanism for playing.png (up to 375×294) and backdrop.png (375×320), RGB PNG <=131072 bytes; avoid parallel native/legacy background engines. Retain legacy fallback only when necessary, with explicit ownership and compatibility detection.
- [x] Implement native list backdrop apply/restore for an already-selected installed theme; preserve active theme and unrelated assets without changing THEME_ID or theme rules.
- [ ] Validate native backdrop on physical Q2 and test theme-switch/recovery behavior.
- [ ] Generate and verify all seven stock cover targets: play_defaultcover 166, default_album_big 98, default_album_flow 160, default_album_home 290, default_album_small 52, default_bigcover 292, default_smallcover 140 pixels.
- [x] Implement independent page indicator presets, Stock, Follow Icon Pack and imported dots.txt choices. Patch only named slide_indicator1 style fields, preserve alpha, combine with background changes in one layout.
- [x] Apply icon packs to matching PNG/GIF targets using shared overlays, target format/dimension checks, full bounded GIF decoding, white active quick-settings glyph checks and 375×30 bar.png constraint. Restore stale owned overlays and clean detached sources.
- [ ] Verify Minimal monochrome and Modern/Compact color, actual hardware mount capacity and all Now Playing geometry variants.
- [ ] Validate Minimal, Modern and Compact, light mode, rounded corners and both Now Playing layouts.

### Startup Screen
- [x] Boot logo: crop/rotate to 320×375 RGB JPEG <=512 KiB; publish/restore native card source at Q2Pod/boot/boot-logo.jpg. Firmware owns internal synchronization.
- [ ] Verify card mount synchronization and subsequent cold boot on hardware.
- [ ] Boot animation: preserve 375×320 GIF, <=512 KiB, <=3 seconds, bounded frame count/delay; SHA-256 verification for remote assets. Root-only storage, responsive looping preview before selection, Default restoration, offline browsing and clear unsupported-firmware fallback.
- [ ] Verify static logo and GIF remain independent and survive reboot as intended.

### Languages and Charging
- [ ] Parse actual firmware TSV format and language codes, validate UTF-8/row limits, use supported language pack/persistent mechanism, and restore previous language and unrelated packs without clobbering config.ini.
- [ ] Apply and restore all twelve big_charge1.png–big_charge12.png 190×190 frames as one group after verifying paths. Validate missing/corrupt frame and rollback behavior.

### Settings and recovery
- [ ] Implement confirmed Reset All to Stock for Toolbox-owned settings only; preserve downloads, favourites, exports and user files. Restore persistent backups and owned overlays. Report partial failures accurately.
- [ ] Implement Restart Q2 Pod and opt-in Auto-Apply on Boot using existing supported lifecycle where possible. Never change boot-target without explicit consent; retain boot bypass and recovery. If unavailable, show a clear capability limitation rather than claiming completion.
- [ ] Verify performance of reapplying overlays, targeting the handoff's approximately 0.1 s where realistic; measure actual device timings.

## Phase 4 — App-side verification and packaging

- [ ] Unit/integration tests for migration, validation, preview bounds, navigation, pending state, apply/restore, target conflicts, failed mounts, persistent backups, interruption and reset. Mock privileged operations on host; emulator-only fallback must be explicitly gated and never write firmware files on hardware.
- [ ] Run go test -race ./..., packaging tests, static CGO_ENABLED=0 MIPS32r2 little-endian soft-float NAN2008 build and ZIP checks. Verify exactly one visible Toolbox entry, hidden helper using same Go executable, no native C binaries and no accidental legacy GIF path references in runtime code.
- [ ] Document SD layout, shared libraries, migration, formats, limits, capabilities and recovery. Retain licenses, exclude unlicensed artwork/fonts. Keep old releases unchanged.
- [ ] Measure package size, memory and preview responsiveness against prior Go builds. Test Q2Emulator and physical Q2, including multilingual text, playback/Wi-Fi recovery, SD removal and cold boot.

## Phase 5 — Deferred firmware integration

Only after app-side parity is implemented and tested, inventory any genuine firmware gaps (direct lock screen selection, restart handoff, boot lifecycle, native theme/language sync). Reuse existing capabilities first. Propose minimal firmware changes separately for approval. No arbitrary root command API, direct killing of demo, or unapproved boot-target edits. Maintain older-firmware fallbacks until validated.

## Release gates

- **Consolidation milestone:** grouped menu, unified validation, migration and regression checks.
- **Go feature-parity beta:** all Customizer categories have actual Go apply/restore implementations, not preparation-only screens; unsupported firmware capabilities are explicitly reported. Native C port remains inactive.
- **Integrated beta:** one primary ZIP/visible app, supported apply/restart and opt-in boot behavior, verified recovery.
- **Stable release:** all relevant tests, packaging checks, emulator and physical-device acceptance pass. Record firmware revision, test results and known limitations; publish versioned artifacts only after validation.

Update this document as work progresses. Distinguish source implementation, passing automated tests and physical-device verification. Do not mark a feature complete solely because a menu, validator or staged file exists.
