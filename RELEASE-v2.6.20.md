# Larpcity Launcher & Updater v2.6.20 — Forgejo Mirror Fallback

**Windows x64 · Synthwave Edition · Public Preview**

The launcher can keep checking for updates and downloading builds while GitHub is unavailable. GitHub remains the primary source.

## Changes since v2.6.18

- Fall back to the [Larpcity Forgejo mirror](https://git.larpcity.xyz/larpcity/larp/releases) when the GitHub release catalog fails or returns no releases.
- Allow both channel updates and manual full builds from the mirror.
- Retry a failed GitHub ZIP request on Forgejo using the same release tag and filename. The original SHA-256 must match before installation.
- Track installed and skipped releases by version tag across both sources. Keep the existing channel and approval preferences for known builds.
- Limit each release catalog request to 15 seconds and support SHA256SUMS.txt.

## Upgrading

Fully exit the launcher, including the tray icon. Put LarpcityLauncherUpdater-v2.6.20.exe in the existing launcher folder, keep your INI and data files, and run the new executable. No game reinstall is required.

An older launcher may have recorded only a GitHub asset ID. If the installed version cannot be identified, the launcher asks for confirmation. Choose **Skip release** if you already have the offered version.

## Verification

Windows x64 build and automated tests passed. A simulated GitHub outage retrieved the live v1.4-rc.1 Windows update from Forgejo, verified its SHA-256 and confirmed the expected executable path inside the archive. Interactive GUI testing and installation over a live game were not performed.
