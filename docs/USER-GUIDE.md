# User guide

## Install or upgrade

1. Download the Windows x64 executable or portable ZIP from the [latest launcher release](https://github.com/TH3xR34P3R/LarpCity-Launcher-and-Updater/releases/latest). Extract the ZIP into a writable folder.
2. When upgrading, fully exit the previous launcher from the system tray. Keep `LarpcityLauncherUpdater.ini` and your existing backup directory.
3. Run the launcher, select a backup folder outside the game directory and choose your existing Larpcity installation. Close the game before updating or editing its configuration.

## Check for game updates

Choose Stable, RC or Test and click **Check for updates**. Keep **Ask before updating** enabled to review each update. **Skip release** suppresses the offered version. **Remind me later** defers it until the next check.

Use **Select build / downgrade** for a specific full build. The launcher backs up saves and pins that build. Click **Check for updates** to resume automatic checks. Older versions may be unable to read newer saves.
## Downloading from the mirror
GitHub is the primary source. If its catalog fails or is empty, the launcher checks [Forgejo](https://git.larpcity.xyz/larpcity/larp/releases) for the selected channel. If the GitHub ZIP request fails, the launcher retries the same tag and filename on Forgejo and verifies the original SHA-256 before installation.

Both sites share one release history by tag. **Ask before updating** applies to both. If an older installation record cannot be matched to a version, the launcher asks for approval even with automatic updates enabled. If you already have the offered build, choose **Skip release**. Full builds remain available through **Select build / downgrade**.

## Launch and maintenance

- Series S and Series X run the existing game scripts. Review `game-launch.log` in the selected updater data directory if startup fails.
- Settings asks which profile to edit when it finds multiple profile files. Use the configuration controls for settings, controls, options and launch scripts.
- Indexing records cache contents. Cleaning deletes generated files. **Cancel current task** applies to cache work.
- Manage DLSS 5 provides DLL swaps and experimental features. Close DLSS Nexus before replacing it. Launching Nexus requires approval.

See the [storage policy](STORAGE-POLICY.md) for backup and data locations.
