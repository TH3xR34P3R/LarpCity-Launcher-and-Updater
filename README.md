# Larpcity Launcher & Updater

Independent community utility for Larpcity on Windows x64. **v2.6.1 public preview candidate**. Not an official Larpcity or NVIDIA product.

## Features
- Stable/RC/test release checks and manual full-build selection from the official Larpcity Forgejo repository.
- Series S/X launch scripts, raw configuration and launch.ps1 editing, save and script backups.
- Shader cache inventory and cleanup with cooperative cancellation and gradient progress.
- Standard DLSS DLL inspection, swap and restore; experimental DLSS 5 kit management and optional DLSS Nexus download.

## Getting started
Extract the portable release to a writable folder. Run the executable, select a backup directory outside the game installation, and select the existing Larpcity installation. Keep **Ask before updating** enabled if you want individual approval. Close the game before modifications. Keep independent backups of important saves. The launcher remembers the backup location in `LarpcityLauncherUpdater.ini` beside the executable. No installation or automatic startup registration is required.

## Documentation
[Build](docs/BUILD.md) · [User guide](docs/USER-GUIDE.md) · [Storage](docs/STORAGE-POLICY.md) · [Third parties](docs/THIRD-PARTY.md) · [Validation](docs/VALIDATION.md) · [Roadmap](docs/ROADMAP.md) · [Privacy](PRIVACY.md) · [Security](SECURITY.md) · [Changelog](CHANGELOG.md)

## Preview limitations
Build installation overlays files and may leave obsolete files. Downgrades may be incompatible with saves. Cache hashes do not establish engine compatibility. Only cache operations support cancellation. Experimental graphics components are not official DLSS 5 support. Neo is deferred. Windows runtime validation is incomplete. See validation notes before publishing.

## Licence
No licence has been selected by the project owner. Public distribution and reuse terms must be settled before publication; see LICENSE-DECISION.md.
