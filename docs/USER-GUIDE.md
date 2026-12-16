# User guide
Choose a backup folder outside the game directory and select the installed game. Use the release channel selector and Check for updates or Select build; review the selected release. Manual selection requires approval; automatic checks can install without individual approval if Ask before updating is disabled. Launch Series S/X uses installed command scripts. Edit settings, controls, options or launch.ps1 through the configuration controls; script restoration replaces the full script after review. Cache indexing is observational; cleaning deletes generated cache files and cannot undo deletions. Cancel current cache work cooperatively. Manage DLSS 5 exposes standard DLL swaps and experimental kit operations; Nexus is launched only after approval. Close Nexus before replacing it; managed replacement may remove its local settings. Full Exit is intended to terminate the process; verify on Windows. Keep the launcher INI when upgrading.

Settings now discovers profile-specific settings files and asks which profile to edit when multiple exist.

## Downloading from the mirror
GitHub is the primary source. If its catalog fails or is empty, the launcher checks [Forgejo](https://git.larpcity.xyz/larpcity/larp/releases) for the selected channel. If the GitHub ZIP request fails, the launcher retries the same tag and filename on Forgejo and verifies the original SHA-256 before installation.

Both sites share one release history by tag. **Ask before updating** applies to both. If an older installation record cannot be matched to a version, the launcher asks for approval even with automatic updates enabled. If you already have the offered build, choose **Skip release**. Full builds remain available through **Select build / downgrade**.
