# Historical development notes

These snapshots describe earlier versions. For current instructions see the [user guide](USER-GUIDE.md) and [build guide](BUILD.md).

## Larp Auto Updater v2.3.4 — migration preview
Uses the new repository announced in issue 5667. Assumes a Gitea/Forgejo-compatible release API at https://git.larpcity.xyz/api/v1/repos/larpcity/larp/releases?limit=30 and the same Windows update ZIP naming and published SHA-256 convention as before. Live API and asset format could not be verified. Existing settings and save backup logic retained. Release IDs are namespaced to avoid collisions with old GitHub IDs; first check may offer an already installed release. Review before approving. No fallback to old GitHub. Missing checksum or unexpected asset URL refuses installation. Build: GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags '-H windowsgui -s -w' -o LarpUpdater.exe *.go (build in directory containing icon.syso; explicit Go file build may omit icon). Windows runtime not tested.

## v2.3.5
Build channel button cycles Stable / RC / Test. Stable is default. RC includes stable; Test includes both. Unknown tags are excluded. Classification uses tag naming and prerelease metadata; live naming has not been verified. Switching channels can select an older release: keep update approval enabled and review the tag before installation. Existing updater applies update ZIPs, not full downgrade packages. Windows runtime untested.

## v2.3.6
Manual Select build / downgrade browses up to 30 releases, newest first, across channels. Requires full Windows ZIP, confirmation, save backup and checksum. Overlays files; does not remove obsolete files. Pins selected build until Check for updates. Live API and Windows runtime untested.

## v2.3.7
Shader cleanup cycles Ask (default), After every install, Manual build installs, Off. Manual build installs includes upgrades selected manually, not just downgrades. Scan and Clean buttons report counts and size in logs. Only installation/cache/shaders and installation/cache/pipelines are targeted, based on supplied launch.ps1 and Larp source snapshot. Custom cache paths and global GPU caches are not handled. No cache backup; generated files are deleted, directories retained. Reparse points skipped; game must be closed. Do not launch game during cleanup. Windows runtime not tested.

## v2.3.8 — Intelligent cache inventory preview
New default for fresh preferences: Intelligent (preserve + index). Existing saved modes are retained; cycle the shader cleanup button to Intelligent. Indexes standard shader/pipeline directories before and after installation and on manual Index shader caches. SHA256, size, build marker and timestamp stored per installation under LOCALAPPDATA/LarpUpdater/shader-index-*.json. Logs unchanged, changed, new and missing counts. Index errors do not stop installation. No automatic selective purge or quarantine: file fingerprints do not prove engine compatibility. Larp itself chooses cache hits using its own keys. Run manual index after gameplay with Larp closed to observe newly compiled entries. Full cleanup remains available. Windows runtime and live repository untested. Build from directory with GO111MODULE=off GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags '-H windowsgui -s -w' .

## v2.3.9
Live cache discovery, file/byte progress, elapsed time, approximate ETA, current file, removed/error counts and cancel button. Index cancellation preserves previous index; cleanup cancellation cannot undo deletions. Cancellation affects current cache stage only, not installation or subsequent stages. Discovery uses unknown-total text and zero bar. Final results in update.log. Windows UI untested. Intelligent mode remains observational, not selective purging. Cleanup discovery aborts on unsafe entries rather than deleting around them.

## v2.3.10 — Context-aware exit
Close while busy shows the current operation, with a queued exit after all work finishes or a stay-open choice. Standalone cache indexing/cleanup additionally offers cooperative cancellation and exit; cleanup cannot undo deletions. During an update, cache stages do not offer cancel-and-exit because cancellation of a cache stage alone does not cancel the installation. Downloads, verification, extraction, backup, installation, rollback and restoration are allowed to finish; download cancellation is not implemented. Pending approval dialogs still require a response. Queued exit suppresses new automatic checks and commands until completion. Normal saved close preference applies when idle. Windows runtime not tested. Forced OS termination is not covered.

## v2.3.11 — cache performance hotfix
Replaces external tasklist execution with native Windows Toolhelp process enumeration, throttled to 250 ms during cache processing. Up to four workers (limited by logical CPU count), bounded 16-entry work queue, reusable 256 KiB buffers per worker. Cleanup does not hash files. ETA uses completed file count and excludes discovery time. Existing path checks, cancellation, prior-index retention and exit handling remain. Do not start Larp during cache operations: polling cannot prevent a concurrent launch. Full inventory and discovery list still reside in memory; incremental fingerprint reuse, storage detection, adaptive memory budgets and selectable profiles are deferred. No automatic selective purge. Windows x64 cross-build and portable unit tests passed; Windows runtime and performance not benchmarked.

## v2.4.0 — Larp Launcher & Updater

Renamed application; existing LocalAppData/LarpUpdater preferences, mutex and registry startup key are retained. Close the old executable before opening this one. If startup was enabled, click Enable startup again to register the new executable path.

- Launch Series S / X runs the installed `series-s.cmd` / `series-x.cmd` in the installation directory. The updater remains busy until the command window exits (stock scripts pause after game exit). No launch while another updater operation is active or larp.exe is detected.
- Settings opens `data/settings.ini`; Controls opens `controls.ini` (uses installed `controls.example.ini` if absent); Options opens `options.ini`. These are raw UTF-8 INI editors, not a structured validated settings UI. Existing files receive timestamped `.bak` copies before replacement. Cancel leaves files untouched. External modifications and running Larp are checked again before saving. Settings must exist (launch Larp first). Newlines may be normalised to CRLF by the Windows edit control.
- Custom launchers, persistent preferred profile, tray quick launch, structured validation and key capture are not included in this build. No Neo integration.
- Existing v2.3.11 cache engine retained. Windows runtime testing remains pending.

## v2.4.1 — LarpCity-inspired theme
Screenshot-derived purple backgrounds, pink primary actions, cyan Series X and progress, yellow warnings, matching INI editor buttons and original synthwave sunset icon. Native Windows title bars, scrollbars and system fallback dialogs may retain OS styling. Existing behavior and preferences unchanged. Unofficial community utility; no Neo integration. Windows visual/runtime testing pending.

## v2.4.2 — Synthwave layout
Update management and release channel first, full-width paired launch buttons, dedicated configuration and cache sections, followed by saves, paths and preferences. Literal ampersands in labels are preserved. Existing configuration and operation logic unchanged. Native Windows visual testing remains pending.

## v2.4.3 — Background notifications
- Hidden or minimised windows no longer open update approval or build selection dialogs; requests wait until the window is restored. Approval remains mandatory when enabled.
- Clicking a Windows shell notification restores the main window. Notifications use Shell_NotifyIcon; Windows controls whether a banner is displayed.
- Background save results use shell notifications when enabled. Background optional cache cleanup is deferred rather than prompting or deleting automatically.
- Windows runtime testing remains required.

## v2.4.4 — Build dropdown
Manual build selection lists eligible full Windows builds from the existing 30-release API response, newest first, with channel and archive name. Selecting Install selected build explicitly approves the chosen release; Cancel or closing the dialog installs nothing. Existing backup, checksum and pinning logic retained. Native combo box may use Windows styling. Windows runtime not tested.

## v2.4.5 — Launch script management
Edit bin/launch.ps1 in Game Configuration. Manual backups and automatic pre-edit, pre-restore and pre-build snapshots are stored under %LOCALAPPDATA%/LarpUpdater/launch-script-backups, separated by installation path. Restore selects a timestamped backup and opens it for review/editing before saving. Full script restoration is explicit; no automatic merge or syntax validation. Review upstream changes before restoring. Windows runtime testing pending.

## v2.4.6 — User-selected launch script backup location
All new script backups and restore lookups use the selected backup folder/LaunchScriptBackups/<installation hash>. No new script backups in AppData. Existing v2.4.5 backups are not migrated automatically; copy the installation hash folder from the old launch-script-backups directory into LaunchScriptBackups to retain access. Backup folder must be outside the installation. Windows runtime testing pending.

## v2.4.7 — Strict portable storage
Supersedes historical AppData instructions above. Select the backup folder at every startup, or supply `--backup-folder "H:\LarpUpdater\backups"` explicitly. All updater persistent state is in UpdaterData under that folder; save and launch script backups remain under the selected folder. Configuration backups are in UpdaterData/ConfigurationBackups. No automatic migration or deletion of old state. Switching backup folder restarts the application; old data stays in place. Automatic Windows startup registration is disabled; Remove old startup explicitly removes the previous registry entry. Game files and transient atomic-write/update staging remain in the installation as required. Windows itself may retain shell history. Runtime testing pending.

## v2.5.0 integrated DLSS management
Manage DLSS in the header opens the integrated module. Signed NVIDIA SR/FG/RR swaps and restores, version/hash inspection, experimental kit deployment/removal and ReShade diagnostics are available. Backups and deployment journal are under selected backup root/DLSSBackups/<installation hash>. Nexus downloads go to Tools/DLSSNexus; no automatic execution. Third-party runtime storage is not audited. No automatic reapplication after updates. Operations currently run synchronously in the UI; downloads may temporarily block it. Windows runtime testing pending. Existing standalone backups/journals are not migrated automatically. Windows signature verification may contact certificate infrastructure. Game updates retain their existing backup behavior.

## v2.5.1
Nexus download, checksum verification and extraction run on a background worker. The shared busy guard remains held until completion; the GUI timer presents results when visible. Completion paths are split at directory separators. No automatic execution. Windows runtime testing pending; no byte-level progress or cancellation yet.

### v2.5.2
Successful background Nexus downloads now offer Run DLSS Nexus / Not now when the launcher is visible. Explicit consent is required; third-party storage and network behaviour is unaudited. Launch uses the extracted executable directly with its own directory as working directory. Failed downloads never offer launch. Windows runtime testing pending.

### v2.5.3
Nexus checks latest release metadata and reuses the managed current folder when release identity matches. Changed releases are staged and verified before replacement; close Nexus first. Replacement removes the previous managed folder including local third-party settings, as disclosed in the confirmation. Existing random nexus-* folders are not migrated or deleted. Windows runtime testing pending.

### v2.5.4
Renamed Manage DLSS to Manage DLSS 5 and clarified experimental kit labels. Standard SR, FG and RR library operations remain available. No changes to component compatibility, storage or download behavior.

## v2.5.5
Startup storage probe retries Windows sharing/lock violations for up to two seconds after closing the probe. Persistent errors still block startup; no fallback storage. Retry unit tests passed; Windows runtime untested.

### v2.5.6 — Full exit hardening
Stops GUI timers, removes tray icon, closes idle HTTP connections and blocks new release checks during full exit. Queued exit declines pending optional approvals and waits for managed work. Explicit process exit follows mutex release; COM apartment cleanup is left to Windows process teardown to avoid a potentially blocking shell cleanup. No new storage locations. Windows runtime exit behavior remains to be verified.

## v2.5.7
The only persistent storage exception is storage.ini beside the executable, containing the selected backup folder path. Command-line --backup-folder overrides it and saves the validated selection. Missing or unavailable storage prompts for selection; no AppData fallback. A failed pointer write is reported and the session can continue. Existing data is not migrated. Windows runtime testing pending.

## v2.5.8
Launcher-specific pointer LarpLauncherUpdater.ini replaces storage.ini. If the new file is absent, the old pointer is read and the validated selection saved under the new name. The old file is left untouched for user review. No other storage changes. Windows runtime testing pending.

## v2.5.9
Renamed Cancel cache task to Cancel current task and generalized the idle progress label. Other active operations display their phase without enabling cancellation; cache cancellation remains cooperative. No new cancellation support or storage changes. Windows runtime testing pending.

## v2.6.0
Dedicated Task Management section, owner-drawn solid cyan progress track and adaptive task button. Cache indexing and cleaning remain cancellable; other operations show disabled phase-specific labels. No new cancellation or transfer percentage support for other operations. Windows visual/runtime testing pending. Window height increased by 24 pixels.

## v2.6.1 — Larpcity Launcher & Updater
Renamed visible application branding and release notes button. Release notes open the official Larpcity repository in the browser; Neo is not enabled. The new LarpcityLauncherUpdater.ini takes precedence, with LarpLauncherUpdater.ini and storage.ini as read-only migration fallbacks. Existing data directories and mutex remain compatible. Rounded GDI progress track reveals a fixed cyan–violet–magenta gradient according to existing cache percentage. Other tasks still have phase-only status; no indeterminate animation or completed-fill retention yet. Windows runtime testing pending.
