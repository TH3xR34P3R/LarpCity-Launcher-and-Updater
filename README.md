# Larpcity Launcher & Updater

**v2.6.20 — Forgejo Mirror Fallback | Public Preview**

An independent, lightweight Windows x64 launcher and updater for Larpcity, written in Go. Designed around user trust, transparency, portability, performance and user control.

[Download the latest release](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/latest) · [Larpcity website](https://larpcity.xyz/) · [Report an issue](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/issues)

## Downloads

| Windows x64 | Choose this for |
| --- | --- |
| [Standalone executable](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/download/v2.6.20/LarpcityLauncherUpdater-v2.6.20.exe) | Updating an existing launcher |
| [Portable ZIP](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/download/v2.6.20/LarpcityLauncherUpdater-v2.6.20-portable.zip) | Setting up a new launcher folder with notices and instructions |
| [Source ZIP](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/download/v2.6.20/LarpcityLauncherUpdater-v2.6.20-source.zip) | Building the released version with its fonts |
| [SHA-256 checksums](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/download/v2.6.20/LarpcityLauncherUpdater-v2.6.20-SHA256.txt) | Verifying the three downloads above |

[Release notes](RELEASE-v2.6.20.md) · [All releases](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases) · [Build from source](docs/BUILD.md)

## Screenshots

[**Explore all 43 screenshots**](docs/SCREENSHOTS.md) · [Updates](docs/SCREENSHOTS.md#launcher-and-updates) · [Configuration](docs/SCREENSHOTS.md#configuration) · [Backups](docs/SCREENSHOTS.md#saves-and-storage) · [DLSS](docs/SCREENSHOTS.md#dlss-and-nexus)

| Main launcher | Settings and controls |
| --- | --- |
| [![Launcher with update, launch, backup and maintenance tools](docs/screenshots/launcher.png)](docs/screenshots/launcher.png) | [![Settings editor with display mode choices](docs/screenshots/settings-list.png)](docs/screenshots/settings-list.png)<br>[![Controls editor with the mouse sensitivity slider](docs/screenshots/controls.png)](docs/screenshots/controls.png) |

*Windows x64 · Synthwave Edition · v2.6.20. Captured with sample profiles and settings.*

## Features

### Launcher and update management
- GitHub primary release provider, with Forgejo mirror downloads when the primary catalogue is unavailable.
- Stable, Release Candidate and Test channels, provider identification and manual full-build selection.
- Build pinning, update approval and installation backups.
- Series S and Series X launch options using the original CMD scripts, with independent game-session tracking.
- System tray integration and configurable close behaviour.

### Configuration editors
- Profile-aware Settings editor discovers `data/<ProfileID>/settings.ini`, with multiple-profile selection and legacy path fallback.
- Structured Settings, Controls and Options windows with section navigation, search, supported-value selectors and wrapped descriptions.
- Human-readable boolean values, documented integer ranges and multiword choices.
- Controls template integration preserves customised bindings and displays bindings even when mouse and keyboard input is disabled.
- Sensitivity slider (0.05–10.00) with precise numeric entry and keyboard adjustments.
- Stream budget presets and custom numeric entry.
- Staged changes, documented defaults, discard, advanced raw INI editing and backups before saving.
- Launch script editing and backup management.

### Synthwave interface
- Dark purple interface, rounded buttons, section tabs and custom configuration dropdowns and scrollbars.
- Cyan–violet–pink gradient shared by task progress and sensitivity slider rendering.
- Dropdown dismissal without changing values, dynamic description sizing and reduced redundant repainting.

### Maintenance and graphics tools
- Save backup and restoration.
- Shader and pipeline cache inventory and cleanup with progress reporting and cooperative cancellation.
- Standard DLSS DLL inspection, swap and restore.
- Experimental DLSS 5 kit management and optional version-aware DLSS Nexus download.

## Getting started

1. Download the executable or portable ZIP from [Releases](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/latest).
2. Extract the portable ZIP to a writable folder if applicable.
3. Run the launcher and select a backup directory outside the game installation.
4. Select your existing Larpcity installation.
5. Review the release channel and update approval preferences.
6. Close the game before modifying its installation or configuration. Keep independent backups of important saves.

No installer or automatic startup registration is required. To upgrade, fully exit the previous launcher, including its tray instance, before replacing the executable. Retain `LarpcityLauncherUpdater.ini` and your selected backup directory.

## Release providers and game lifecycle

GitHub is the primary provider. If its catalog fails or is empty, the launcher uses Forgejo. If a GitHub ZIP request fails, the launcher retries the same tag and filename on Forgejo and verifies the original SHA-256. Both sources share installed and skipped release tags. When an older asset ID cannot be matched to a version, the launcher asks before updating. Manual selection pins the build until Check for updates is clicked.

Series S/X execute the original CMD scripts without an interactive console. Output and exit codes are recorded in `game-launch.log` within the selected updater data directory. Interactive custom scripts are not supported in this mode. Game sessions block conflicting operations but do not schedule launcher shutdown.

## Storage, privacy and user trust

The launcher is designed to keep utility-managed persistent data in the user-selected backup location. The visible `LarpcityLauncherUpdater.ini` beside the executable remembers that location. Configuration backups are separated by profile where applicable. The editor does not create game profiles.

No launcher telemetry or tracking is intended. Third-party utilities have their own storage, network and privacy behaviour. Review the documentation before using experimental components.

## Build and documentation

- [Build instructions](docs/BUILD.md)
- [User guide](docs/USER-GUIDE.md)
- [Storage policy](docs/STORAGE-POLICY.md)
- [Third-party components](docs/THIRD-PARTY.md)
- [Validation](docs/VALIDATION.md)
- [Roadmap](docs/ROADMAP.md)
- [Privacy](PRIVACY.md)
- [Security](SECURITY.md)
- [Changelog](CHANGELOG.md)

## Preview status and known limitations

- Full Windows runtime validation remains ongoing, including the gradient slider, DPI behaviour and game exit lifecycle.
- Configuration scrolling is row-based; longer dropdown lists are paginated. Some system controls and dialogs retain Windows styling. Search integration remains subject to refinement.
- Dedicated key-binding capture is not implemented. HDR and Weather Fix choices require further source verification.
- Build installation overlays files and may leave obsolete files. Downgrades may be incompatible with saves.
- Cache hashes do not establish engine compatibility. Only cache operations support cancellation.
- Experimental graphics components are not official DLSS 5 support.
- Larpcity Neo integration is deferred until a proper stable release is available.

## Licence

Distributed under the GNU General Public License v3.0 (GPL-3.0). See [LICENSE](LICENSE). Third-party components retain their respective licences.

Larpcity Launcher & Updater is an independent community utility, not an official Larpcity or NVIDIA product.

**User Trust · Transparency · Portability · Performance · User Control**
