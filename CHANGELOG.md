# Changelog

## Published releases

- [Larpcity Launcher & Updater v2.6.20 — Forgejo Mirror Fallback](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/tag/v2.6.20)
- [Larpcity Launcher & Updater v2.6.16 — Unified Synthwave Design](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/tag/v2.6.16)
- [Larpcity Launcher & Updater v2.6.15 — Configuration and Synthwave UI](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/tag/v2.6.15)
- [Larpcity Launcher & Updater v2.6.4 — Repository Migration and Game Lifecycle](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/tag/v2.6.4)
- [Larpcity Launcher & Updater v2.6.1 — Initial Public Preview](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/tag/v2.6.1)

## Development history

## v2.6.20 — Shared release tracking
- Track installed and skipped builds by tag across both sources and use the normal approval preference for known versions.
- Retry failed GitHub ZIP requests with the identical mirror tag, filename and original SHA-256.

## v2.6.19 — Forgejo mirror downloads
- Offer verified updates and full builds when the GitHub catalog is unavailable or empty.
- Require approval for mirror updates and provider switches. Use the active provider for release notes.
- Limit each catalog request to 15 seconds and support SHA256SUMS.txt when metadata lacks a checksum.

## v2.6.18 — Launcher lifecycle fix
- Launch scripts in a detached Windows process group; attempt job breakaway with fallback.
- Require three consecutive game-absent checks before resetting launch guard.
- Log launcher PID, script exit and message loop termination.
- Based on v2.6.16; no mod manager.

## v2.6.16 — Synthwave Edition (approved visual baseline)

- Sunset-gradient branding and shared midnight-violet, plum, pink and cyan palette.
- Retain Preview 9 layout, typography, dropdown repaint and task text fixes.
- User confirmed main and secondary window visual consistency. Full Windows functional regression remains pending.
- Repository preparation: updated build instructions, font import helper and third-party notices.

## v2.6.15 — Shared slider gradient

- Reuse the task progress gradient for the sensitivity track and position-coloured thumb; retain pink drag feedback.
- Preserve sensitivity range and numeric input. Windows visual validation pending.

## v2.6.14 — Slider & theme refinement

- Replace native sensitivity trackbar with buffered custom cyan slider, pink drag thumb, and keyboard adjustments.
- Preserve numeric entry and 0.05–10 range. Windows runtime testing pending.

## v2.6.13 — Advanced configuration controls

- Expand documented integer ranges, add sensitivity trackbar and numeric entry, stream budget documented examples and custom entry, outside-click popup dismissal, and rounded borderless edits.
- HDR and weather fix on/off inferred from current values; runtime validation pending.
- Native sensitivity trackbar and paged dropdowns remain.

## v2.6.12 — Configuration value detection

- Recognise multiword and percentage choices, inline and wrapped Values lists.
- Retain free text for open-ended values; widen custom scrollbar and remove native search edit border.
- Windows runtime validation pending.

## v2.6.11 — Custom configuration controls preview
- Replaced configuration value combo boxes with rounded selectors and paged themed option buttons.
- Replaced configuration window scrollbar with a custom cyan track/thumb control supporting dragging.
- Added persistent search labels and clear buttons; retained context-specific cue text.
- Avoid redundant layout at wheel boundaries. Row-based scrolling and native controls outside configuration windows remain.
- Windows x64 cross-compilation and portable tests passed; Windows runtime and visual testing pending.

## v2.6.9 — Rounded UI and description layout preview
- Measure wrapped descriptions with the active UI font; use full row width and variable row heights. Oversized descriptions use a scrollable read-only field.
- Rounded owner-drawn buttons in main, configuration, raw editor and themed dialogs; rounded configuration text fields and search.
- Request dark title bars and Windows 11 rounded window corners.
- Native combo boxes, scrollbar and system dialogs remain native; full rounded styling is not yet implemented. Row-based scrolling retained. Windows visual and DPI validation pending.
- Portable tests and Windows x64 cross-compilation passed.

## v2.6.8 — Configuration presentation preview

Section tabs, readable labels, fixed action bar, themed buttons and discard edits. Native value controls may remain light. Windows runtime validation pending.


## v2.6.8 — configuration interface redesign
- Section tabs and cyan headings, individual dark owner-drawn value selectors, search, scrollbar and mouse-wheel navigation.
- Separate Save, Cancel, Advanced INI, Reset defaults and Discard edits. Reset only applies to documented literal default choices.
- Native Windows chrome and live runtime validation remain pending.

## v2.6.6 — structured configuration preview
- Select existing INI settings by section and key; documented enumerations use dropdowns, undocumented values use text. Advanced raw editor retained.
- Preserve unchanged lines and line endings in structured mode. Native Windows runtime testing pending.
- No key capture, search, sliders or optional commented-out setting activation yet.

## v2.6.5 — profile-aware settings
- Discover existing data/<profile>/settings.ini; prompt when multiple profiles exist; legacy flat path fallback only when no profile settings exist. Profile-specific backups.

## v2.6.4 — game lifecycle preview
- Run Series S/X CMD scripts without an interactive console; capture output and exit code locally.
- Separate game-session guard from managed task shutdown; keep conflicting operations blocked until shell and detected game exit.
- Log main window close and destruction events.
- Live Windows Alt+F4 regression test pending; root cause not confirmed.

## v2.6.3 — repository transparency preview
- Provider labels in build selection, approval, download status and logs.
- Read-only Forgejo catalogue browsing when GitHub fails; no mirror installs.
- Pinned build status identifies recorded provider or Unknown.

## v2.6.2 — repository migration preview
- GitHub primary release catalog and release notes; Forgejo availability fallback only, no mirror installs.
- Provider-specific asset identity and URL checks; manual full-build confirmation required for legacy/unknown installed records.
- Correct close behaviour button width.
- GPL-3.0 documentation.

## v2.6.1 — public preview candidate
- Larpcity branding and product-specific release notes.
- Rounded cyan–violet–magenta progress track.
- Backward-compatible storage pointer migration.
- Adaptive task controls retained; only cache tasks cancellable.
- Repository preparation adds documentation without changing application source.

Earlier development history: [historical README](docs/HISTORY.md). Historical instructions are not current policy.

## v2.6.7
- Dedicated resizable configuration panel with individual value controls, search, paging and separate save/cancel/raw buttons. Native combo dropdown appearance may remain light. Windows runtime validation pending.

## v2.6.10 — Controls and repaint preview
- Batch configuration layout redraws and enable composited painting to reduce flicker.
- Display mouse and keyboard enabled/disabled labels while preserving numeric values.
- Merge missing flat controls entries from the installed controls.example.ini; write only edited entries.
- Context-specific search cue and initial focus outside search.
- Native dropdowns and scrollbars remain; pixel scrolling and custom binding capture are not implemented.
- Windows runtime validation pending.

## v2.6.16 preview
- Theme combo items, improve rounded focus rings and dialog corner painting, refine edit clipping, sensitivity display and task spacing. Windows visual verification pending.

### v2.6.16 preview 2
- Replace the shared modal native combo box with rounded, paginated choice buttons matching the configuration editor. Preserve selection indices and explicit confirmation. Modal height increased to fit nine choice rows; keyboard navigation and Escape supported.

## v2.6.16 Preview 3
- Repaint modal parent and children after dropdown close or page change; clip child windows and suppress underlying description while expanded.
- Increase minimum selection dialog height to fit nine rows.

## v2.6.16 Preview 4
- Share dropdown teardown and immediate parent/child repaint between modal dialogs and configuration editors.
- Clip configuration child controls during parent painting.

## v2.6.16 Preview 5
- Reserve 76 pixels for task status (three explicit lines plus wrapping allowance), instead of 36. Move progress controls and subsequent sections down 40 pixels and increase initial window height accordingly. Preserve all task statistics and Preview 4 dropdown changes.

## v2.6.16 Preview 6
- Added optional private Barlow typography loading and explicit Segoe UI fallback. Font assets not bundled.

### v2.6.16 Preview 7
- Embed supplied Barlow typography assets and OFL notices; register fonts privately in memory with Segoe UI fallback.
- Preserve Preview 6 font sizes and Preview 5 layout fixes.

### v2.6.16 Preview 8
- Use full-width Barlow Bold headings and SemiBold section labels.
- Medium control text, SemiBold launch actions, uppercase main title and subtitle, and header gradient accent.
- Preserve Preview 5 task layout and global dropdown repaint fixes.

## v2.6.16 Preview 9
- Full-width Barlow Black branding, tracked subtitle, 4px gradient, semibold controls, reference-matched surfaces. Utility buttons moved to bottom.

### v2.6.16 Preview 10 (development)
- Combined LarpCity / GTA VI-inspired palette, original sunset-gradient title and pastel subtitle.
- Centralized Win32 theme colors and subtle neutral button borders; existing layout and Barlow fonts retained.
