# Publishing Larpcity Launcher & Updater

1. Run the [Windows build and tests](BUILD.md). Review the source changes, release notes, licence notices and build inputs. Keep private configuration, logs, saves and credentials out of every package.
2. Update the version in the launcher, README download links, release notes, changelog and build example. Record test results and limits in [validation](VALIDATION.md).
3. Commit the source and tag that commit as `vX.Y.Z`. Use the title `Larpcity Launcher & Updater vX.Y.Z — Short Description`. Start the notes with the platform, edition and preview status. Set GitHub’s pre-release flag according to the intended release channel.
4. Attach the following files to a draft GitHub release. Keep generated downloads in Releases so the source tree stays current.

| File | Display label |
| --- | --- |
| `LarpcityLauncherUpdater-vX.Y.Z.exe` | Windows x64 executable (.exe) |
| `LarpcityLauncherUpdater-vX.Y.Z-portable.zip` | Windows x64 portable package (.zip) |
| `LarpcityLauncherUpdater-vX.Y.Z-source.zip` | Launcher source (.zip) |
| `LarpcityLauncherUpdater-vX.Y.Z-SHA256.txt` | SHA-256 checksums (.txt) |

5. Include the executable, notices, licence and upgrade instructions in the portable ZIP. Verify the source ZIP builds with its fonts and icon. Generate SHA-256 checksums for the three packages using their exact filenames.
6. Verify the uploaded hashes before publishing. After publication, check the public downloads and latest release link. Preserve published tags, historical asset URLs and checksums when editing release text.
